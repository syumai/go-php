package p31

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p25"
	"math"
	"unsafe"
)

func Fn95(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn93(m, 1)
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
func Fn150(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, c, i, j, u, k, f, l, n, v, w, x, g, y, d int32
	var z, o, h, A, B, C, D, E, p, q, r, s, F int32
	e = 0
	t = m.G0
	c = t - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(i) {
		goto d
	}
	k = 1
	if i == 0 {
		h = k
		goto b
	}
	f = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l != 6 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	g = x
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	d = g
g:
	if d == 0 {
		h = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto h
	}
	o = 262
i:
	h = o
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+108))
	m.StepsLeft = b - 1
	Fn2907(m, A, B, D, c+8)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2807(m, p, s, 0, q, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto j
d:
	j = 1
	m.StepsLeft = b - 1
	Fn2806(m, 0, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		p = j
		q = 0
		r = e
		s = e
		goto c
	}
a:
	m.StepsLeft = b
	return
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = y
	goto g
e:
	n = 1
	if l == n {
		g = 0
		goto f
	}
	m.StepsLeft = b - 1
	v = Fn2829(m, f, c+28, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto k
	}
	p = 9
	q = 5
	r = f
	s = n
	goto c
h:
	o = 6
	goto i
}
func Fn172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	var b int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l1 == 4 {
		goto d
	}
	e = 0
	if c|32 != 102 {
		b = e
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if o|32 != 97 {
		b = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if p|32 != 108 {
		b = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if q|32 != 115 {
		b = e
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r|32 != 101 {
		b = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	b = s
a:
	return b
d:
	d = 0
	if c != 78 {
		goto e
	}
f:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if f|32 != 117 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g|32 != 108 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if h|32 != 108 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	return i
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if j|32 != 114 {
		b = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if k|32 != 117 {
		b = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if l|32 != 101 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	return n
e:
	if base.B2i32(c == 84)|base.B2i32(c == 116) != 0 {
		goto c
	}
	if c != 110 {
		b = d
		goto a
	}
	goto f
b:
	if c != 84 {
		b = d
		goto a
	}
	goto c
	goto c
}
func Fn185(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, u, v, T, j, k, w, U, V, x, l, y, n, z, W int32
	var X, A, o, Y, Z, aa, f, ab, g, ac, B, h, ad, p, d, C int32
	var D, E, F, q, G, H, I, r, J, K, ae, e, L, N, af, O int32
	var s, ag, ah, ai, aj, P, Q, R, i, ak, al, am, t int32
	S = m.G0
	c = S - 4112
	m.G0 = c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u == 47 {
		goto d
	}
	if u == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	if c == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	W = Fn6144(m, n)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(W+1) {
		goto k
	}
	m.StepsLeft = b - 1
	X = Fn6138(m, c, n)
	a = m.M
	b = m.StepsLeft
	A = X
l:
	o = A
e:
	if o == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn4619(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = Y
	if c&3 == 0 {
		d = c
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aa == 0 {
		goto m
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ab == 0 {
		e = f
		goto c
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ac == 0 {
		e = g
		goto c
	}
	B = 3
	h = c + B
	if h&B == 0 {
		d = h
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ad == 0 {
		e = h
		goto c
	}
	p = c + 4
	if p&3 != 0 {
		e = p
		goto c
	}
	d = p
b:
	C = d - 5
	D = d - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 4
	F = C + E
	q = D + E
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = q
		goto n
	}
	I = F
	r = q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	K = I + J
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ae != 0 {
		I = K
		r = r + J
		goto o
	}
	e = K
c:
	L = e - c
p:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = L
	s = l0
f:
	m.StepsLeft = b - 1
	ag = Fn183(m, c+4104, s, 2)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto q
	}
	if l1 != 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	t = am
g:
	m.G0 = c + 4112
	m.StepsLeft = b
	return t
d:
	m.StepsLeft = b - 1
	N = Fn4585(m)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = O
	s = l0
	goto f
i:
	m.StepsLeft = b - 1
	v = Fn4585(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = j
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	if c == j {
		goto s
	}
	m.StepsLeft = b - 1
	U = Fn6144(m, k)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(U+1) {
		goto t
	}
	m.StepsLeft = b - 1
	V = Fn6138(m, c, k)
	a = m.M
	b = m.StepsLeft
	x = V
u:
	l = x
h:
	if l != 0 {
		goto v
	}
	y = l0
w:
	s = y
	goto f
a:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	w = Fn6140(m, k)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		x = w
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 48
	l = 0
	goto h
t:
	*(*int32)(unsafe.Add(a, _consts[8])) = 68
	l = 0
	goto h
v:
	y = c
	goto w
j:
	m.StepsLeft = b - 1
	z = Fn6140(m, n)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		A = z
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 48
	o = 0
	goto e
k:
	*(*int32)(unsafe.Add(a, _consts[8])) = 68
	o = 0
	goto e
m:
	L = 0
	goto p
q:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	Fn4610(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	t = 0
	goto g
r:
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	Q = 4095
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	if uint32(Q) <= uint32(R) {
		goto x
	}
	i = R
y:
	if i != 0 {
		goto z
	}
A:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+i))) = uint8(ak)
	m.StepsLeft = b - 1
	Fn4610(m, P)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = l1
	goto g
x:
	i = Q
	goto y
z:
	base.MemoryCopy(m, l1, P, i)
	goto A
}
func Fn194(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, o, E, p, F, q, i, G, r, s, H, I, t, u, v int32
	var w, J, K, x, y, e, L, z, A, B, N, c, f, g, h, j int32
	var k, O, P, Q, R, S, T, l, n, C, U int32
	D = m.G0
	d = D - 16
	m.G0 = d
	o = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != o {
		goto e
	}
	i = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto f
	}
	s = 1
	m.StepsLeft = b - 1
	H = Fn2829(m, i, d+12, s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto g
	}
	t = s
	u = i
	v = 9
	w = 4
h:
	m.StepsLeft = b - 1
	Fn2807(m, v, t, 0, w, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	e = Fn4609(m, y&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	A = 16
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c = B + A
	f = N
	g = z
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = e + A + g
	if f == 0 {
		goto k
	}
	j = f - 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k == 43 {
		goto l
	}
	if base.B2i32(k != 37)|base.B2i32(uint32(j) < 2) != 0 {
		goto b
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	m.StepsLeft = b - 1
	Q = Fn6048(m, P)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto b
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	S = Fn6048(m, R)
	a = m.M
	b = m.StepsLeft
	if S == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	T = Fn196(m, c+1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(T)
	l = c + 2
	n = f - 3
d:
	C = 1
	c = l + C
	f = n
	g = g + C
	goto j
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = K
	goto c
e:
	p = 1
	m.StepsLeft = b - 1
	Fn2806(m, p, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		q = 0
		t = q
		u = 0
		v = o
		w = q
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	x = r
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	goto i
k:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(U)
	goto m
l:
	O = 32
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(O)
	l = c
	n = j
	goto d
b:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(k)
	l = c
	n = j
	goto d
}
func Fn202(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, j, E, k, F, l, h, G, n, o, H, I, p, q, r int32
	var s, J, K, t, u, e, L, v, w, x, N, c, f, g, i, y int32
	var z, O, P, Q, R, S, A, B, C, T int32
	D = m.G0
	d = D - 16
	m.G0 = d
	j = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != j {
		goto d
	}
	h = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto e
	}
	o = 1
	m.StepsLeft = b - 1
	H = Fn2829(m, h, d+12, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto f
	}
	p = o
	q = h
	r = 9
	s = 4
g:
	m.StepsLeft = b - 1
	Fn2807(m, r, p, 0, s, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
h:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	m.StepsLeft = b - 1
	e = Fn4609(m, u&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = 16
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c = x + w
	f = N
	g = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = e + w + g
	if f == 0 {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	z = f - 1
	if base.B2i32(y != 37)|base.B2i32(uint32(z) < 2) != 0 {
		goto b
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	m.StepsLeft = b - 1
	P = Fn6048(m, O)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto b
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	R = Fn6048(m, Q)
	a = m.M
	b = m.StepsLeft
	if R == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	S = Fn196(m, c+1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	A = c + 2
	B = f - 3
k:
	C = 1
	c = A + C
	f = B
	g = g + C
	goto i
f:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = K
	goto c
d:
	k = 1
	m.StepsLeft = b - 1
	Fn2806(m, k, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		l = 0
		p = l
		q = 0
		r = j
		s = l
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	t = n
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	goto h
j:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(T)
	goto l
b:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(y)
	A = c
	B = z
	goto k
}
func Fn217(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, B, p, q, r, C, s, D, E, h, t, i, u, j int32
	var c, d, k, F, G, v, w, x, e, f, H, I, J, l, K, L int32
	var N, y, O, z, P, Q, R, S, T, U, A, V int32
	_ = T
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	if g == 0 {
		goto a
	}
	n = 80
	m.StepsLeft = b - 1
	o = Fn6136(m, g, n)
	a = m.M
	b = m.StepsLeft
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == n {
		goto f
	}
	p = 0
g:
	if p == 0 {
		goto h
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if E != 0 {
		goto a
	}
i:
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	if h == 0 {
		goto a
	}
	t = 8520319
	i = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u == i {
		e = t
		f = i
		goto c
	}
	j = h + 1
	c = t
	d = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k == 0 {
		goto k
	}
	if d == k {
		goto d
	}
	m.StepsLeft = b - 1
	F = Fn6049(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	G = Fn6049(m, k)
	a = m.M
	b = m.StepsLeft
	if F == G {
		goto d
	}
	e = c
	f = d
c:
	m.StepsLeft = b - 1
	H = Fn6049(m, f)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	m.StepsLeft = b - 1
	J = Fn6049(m, I)
	a = m.M
	b = m.StepsLeft
	if H-J != 0 {
		goto a
	}
	l = 0
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32, int32))(m, l, l, l)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
l:
	m.StepsLeft = b - 1
	T = Fn4453(m, 11252608, l0, 11257232)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[13]))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
	m.StepsLeft = b
	return 0
a:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if N == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	z = O - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	Fn4336(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
e:
	m.StepsLeft = b - 1
	R = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = 775
	*(*int32)(unsafe.Add(a, _consts[13])) = R
	goto l
f:
	p = o
	goto g
h:
	q = 112
	m.StepsLeft = b - 1
	r = Fn6136(m, g, q)
	a = m.M
	b = m.StepsLeft
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if C == q {
		goto m
	}
	s = 0
n:
	if s == 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if D == 0 {
		goto i
	}
	goto a
m:
	s = r
	goto n
o:
	e = w
	f = i
	goto c
k:
	e = c
	f = d
	goto c
d:
	v = 1
	w = c + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if x != 0 {
		j = j + v
		c = w
		d = x
		goto j
	}
	goto o
b:
	m.StepsLeft = b
	return 0
}
func Fn221(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var q, x, i, r, y, s, z, t, b, k, c, d, j, A, B, u int32
	var v, w, l, n, o, p, C, D, f, g, h int32
	_ = A
	q = 0
	x = m.G0
	i = x - 16
	m.G0 = i
	m.StepsLeft = a - 1
	r = Fn4430(m)
	e = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(e, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(e, uint32(i))) = r
	s = *(*int32)(unsafe.Add(e, _consts[16]))
	z = *(*int32)(unsafe.Add(e, _consts[9]))
	if s != 0 {
		goto g
	}
	t = z
h:
	b = 0
	k = t
	c = q
	d = q
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != 0 {
		goto j
	}
d:
	m.StepsLeft = a - 1
	A = Fn4453(m, 11252608, l0, i)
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
	b = f
	k = k + 1
	c = g
	d = h
	goto i
b:
	C = *(*int32)(unsafe.Add(e, uint32(n)))
	m.StepsLeft = a - 1
	Fn224(m, r, C)
	e = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	f = l
	g = o
	h = p
	goto a
e:
	w = 1
	if b != 0 {
		f = w
		g = c
		h = d
		goto a
	}
	l = w
	n = 11257264
	o = c
	p = d
	goto b
k:
	v = 1
	if d == 0 {
		l = b
		n = 11257232
		o = c
		p = v
		goto b
	}
	f = b
	g = c
	h = v
	goto a
f:
	u = 1
	if c == 0 {
		l = b
		n = 11257248
		o = u
		p = d
		goto b
	}
	f = b
	g = u
	h = d
	goto a
j:
	j = int32(*(*uint8)(unsafe.Add(e, uint32(k))))
	switch j - 67 {
	case 0:
		goto e
	case 1, 2, 3:
		f = b
		g = c
		h = d
		goto a
	case 4:
		goto f
	default:
	}
	switch j - 99 {
	case 0:
		goto e
	case 1, 2, 3:
		f = b
		g = c
		h = d
		goto a
	case 4:
		goto f
	default:
	}
	if base.B2i32(j == 80)|base.B2i32(j == 112) != 0 {
		goto k
	}
	if j != 0 {
		f = b
		g = c
		h = d
		goto a
	}
	goto d
	goto d
}
func Fn238(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, f, g, p, d, q, r, h, s, i, t, c, j int32
	var u, k, v int32
	_ = n
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	switch l - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		goto j
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	n = Fn6095(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if q&64 != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto i
j:
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto k
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	k = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto m
n:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, k, u, d, c, v, w, x, g, l, n, y, z, o, A int32
	var B, h, C, D, E, F, i, j, e, p, q, r, G, H, s int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(t) < 1073741824 {
		d = f
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn75(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto b
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	c = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn240(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x + g
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(base.B2i32(l2 != l))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8582652
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	m.StepsLeft = b - 1
	n = Fn246(m, d, g, g, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = n
	z = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*uint8)(unsafe.Add(a, uint32(c)+73)) = uint8(base.B2i32(z == 0))
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	A = *(*int32)(unsafe.Add(a, uint32(o)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+56))
	m.StepsLeft = b - 1
	h = m.T0[B].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(h)+20))
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = E * 24
	j = F
	e = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if p != 0 {
		goto e
	}
	q = e
f:
	r = 24
	i = i - r
	j = j + r
	e = q
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = e
	m.StepsLeft = b - 1
	G = Fn4445(m, h, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = G
	m.StepsLeft = b
	return c
c:
	goto g
e:
	if p != 12 {
		goto c
	}
	q = e + 1
	goto f
}
func Fn255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, g, n, o, p, d, q, r, s, h, t, u, v, e int32
	var w, x, y, i, z, A, B, f, C, D, j, E int32
	var F, G, H int64
	c = 11253624
	k = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[18])) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if l != 0 {
		goto b
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if s != 0 {
		goto d
	}
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+137)))
	if y != 0 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (E - j) >> 4
	m.StepsLeft = b
	return 0
b:
	g = *(*int32)(unsafe.Add(a, _consts[18]))
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	if g == n {
		goto h
	}
	d = g
i:
	F = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = r + 16
	goto c
h:
	m.StepsLeft = b - 1
	Fn4333(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[18]))
		d = p
		goto i
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, _consts[18]))
	t = *(*int32)(unsafe.Add(a, _consts[19]))
	if h == t {
		goto j
	}
	e = h
k:
	G = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(e))) = G
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = x + 16
	goto e
j:
	m.StepsLeft = b - 1
	Fn4333(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	e = v
	goto k
f:
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	z = *(*int32)(unsafe.Add(a, _consts[19]))
	if i == z {
		goto l
	}
	f = i
m:
	H = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = D + 16
	goto g
l:
	m.StepsLeft = b - 1
	Fn4333(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	f = B
	goto m
}
func Fn256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, n, o, p, d, h, i, q, r, j, s, k, t, e, g int32
	var u, l, v, w int32
	var x, y int64
	f = m.G0
	c = f + -64
	m.G0 = c
	if l6 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	x = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = x
	if l6 == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	y = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = y
b:
	if l1 != 0 {
		d = l1
		goto c
	}
	if l0 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = p
c:
	if l2 != 0 {
		goto f
	}
g:
	if d != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	k = Fn2974(m, l3, l4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k == 0 {
		goto i
	}
	e = k
j:
	if l2 == 0 {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	g = e
d:
	if l0 != 0 {
		goto k
	}
	l = d
l:
	m.StepsLeft = b - 1
	Fn4111(m, g, l0, l, l5, l6, f+-32, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return l5
e:
	d = 0
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	m.StepsLeft = b - 1
	Fn4547(m, 16, 8430792, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h != 0 {
		g = h
		goto d
	}
	goto g
h:
	m.StepsLeft = b - 1
	i = Fn4425(m, d+40, l3, l4)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	j = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r + j
	m.StepsLeft = b - 1
	Fn4547(m, j, 8427359, f+-48)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = u
	goto l
}
func Fn276(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, h, o, p, q, f, i, j, k, g, e, r, s, t int32
	var u, v, d, w, x, y int32
	l = m.G0
	c = l - 32
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if n&64 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if h == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	f = q
	i = h + 1
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = i - 1
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == p {
		goto b
	}
	if o != k {
		f = f + 4
		i = j
		goto d
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g&2 != 0 {
		goto e
	}
	if g&1 != 0 {
		goto f
	}
	if g&268435456 != 0 {
		goto g
	}
	e = 8416206
a:
	r = *(*int32)(unsafe.Add(a, _consts[20]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = 16
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c+d))) = x + d
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v + d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u + d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + d
	m.StepsLeft = b - 1
	Fn4547(m, d, 8430444, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = 8406510
	goto a
f:
	e = 8495796
	goto a
g:
	e = 8461127
	goto a
h:
	m.StepsLeft = b
	return 0
}
func Fn280(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bt, bu, bv, w, aw, F, ax, ay, G, q, bw, r, k, H, I, az int32
	var g, c, x, aA, bx, by, bz, bA, bB, bC, bD, bE, l, aB, s, bF int32
	var aC, J, bG, aD, K, bH, aE, L, bI, aF, N, bJ, aG, O, bK, aH int32
	var aI, bL, P, aJ, bM, aK, aL, B, bN, Q, bO, bP, R, bQ, aM, S int32
	var T, aN, h, d, y, aO, bR, bS, bT, bU, bV, bW, bX, bY, n, aP int32
	var t, bZ, aQ, U, b0, aR, V, b1, aS, W, b2, aT, X, b3, aU, Y int32
	var b4, aV, aW, b5, Z, aX, b6, aY, aZ, C, b7, aa, b8, b9, ab, ca int32
	var a0, ac, ad, a1, i, e, z, a2, cb, cc, cd, ce, cf, cg, ch, ci int32
	var o, a3, u, cj, a4, ae, ck, a5, af, cl, a6, ag, cm, a7, ah, cn int32
	var a8, ai, co, a9, ba, cp, aj, bb, cq, bc, bd, D, cr, ak, cs, ct int32
	var al, cu, be, am, an, bf, j, f, A, bg, cv, cw, cx, cy, cz, cA int32
	var cB, cC, p, bh, v, cD, bi, ao, cE, bj, ap, cF, bk, aq, cG, bl int32
	var ar, cH, bm, as, cI, bn, bo, cJ, at, bp, cK, bq, br, E, cL, au int32
	var cM, cN, av, cO, bs int32
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bt == 1 {
		goto H
	}
	w = *(*int32)(unsafe.Add(a, _consts[23]))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 16 <= uint32(aw-F) {
		goto I
	}
	ax = 32
	ay = aw - w
	if uint32(ay) <= uint32(ax) {
		goto J
	}
	G = ay
K:
	m.StepsLeft = b - 1
	q = Fn4609(m, G)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = w
	*(*int32)(unsafe.Add(a, _consts[23])) = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + G
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 32
	r = q + 16
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+244)) = r
	k = l1 + 40
	H = 8407841
	I = 9
	az = 0
	g = 5381
	c = az
	x = az
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = I + x
	if 8 <= uint32(aA) {
		goto N
	}
	s = H - x
	switch aA - 1 {
	case 0:
		goto O
	case 1:
		aG = g
		O = s
		goto f
	case 2:
		goto P
	case 3:
		aE = g
		L = s
		goto g
	case 4:
		goto Q
	case 5:
		aC = g
		J = s
		goto h
	case 6:
		goto R
	default:
		P = g
	}
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = aJ + (bM|P)<<2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL == -1 {
		goto U
	}
	B = aL + aJ
	bN = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bN != P|-2147483648 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Q == 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bO != I {
		goto a
	}
	m.StepsLeft = b - 1
	bP = Fn6131(m, Q+16, H, I)
	a = m.M
	b = m.StepsLeft
	if bP == 0 {
		R = B
		goto i
	}
a:
	aK = B + 12
	goto T
H:
	m.StepsLeft = b - 1
	bu = Fn4614(m, 16)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv == 0 {
		r = bu
		goto e
	}
L:
	m.StepsLeft = b
	return 0
I:
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 16
	r = F
	goto e
J:
	G = ax
	goto K
V:
	if R != 0 {
		goto W
	}
	aM = 0
X:
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	S = 8412316
	T = 12
	aN = 0
	h = 5381
	d = aN
	y = aN
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = T + y
	if 8 <= uint32(aO) {
		goto Z
	}
	t = S - y
	switch aO - 1 {
	case 0:
		goto aa
	case 1:
		aU = h
		Y = t
		goto j
	case 2:
		goto ab
	case 3:
		aS = h
		W = t
		goto k
	case 4:
		goto ac
	case 5:
		aQ = h
		U = t
		goto l
	case 6:
		goto ad
	default:
		Z = h
	}
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aY = aX + (b6|Z)<<2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if aZ == -1 {
		goto ag
	}
	C = aZ + aX
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if b7 != Z|-2147483648 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aa == 0 {
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if b8 != T {
		goto b
	}
	m.StepsLeft = b - 1
	b9 = Fn6131(m, aa+16, S, T)
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		ab = C
		goto m
	}
b:
	aY = C + 12
	goto af
N:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	by = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	bz = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	bA = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	bB = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	bE = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	l = 33
	aB = 8
	g = bx + (by+(bz+(bA+(bB+(bC+(bD+(bE+g*l)*l)*l)*l)*l)*l)*l)*l
	c = c + aB
	x = x - aB
	goto M
n:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	P = bL + aH*33
	goto S
f:
	bK = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aH = bK + aG*33
	aI = O + 1
	goto n
o:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aG = bJ + aF*33
	O = N + 1
	goto f
g:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	aF = bI + aE*33
	N = L + 1
	goto o
p:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aE = bH + aD*33
	L = K + 1
	goto g
h:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	aD = bG + aC*33
	K = J + 1
	goto p
R:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	aC = bF + g*33
	J = H - x + 1
	goto h
O:
	aH = g
	aI = s
	goto n
P:
	aF = g
	N = s
	goto o
Q:
	aD = g
	K = s
	goto p
i:
	goto V
U:
	R = 0
	goto i
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	aM = bQ
	goto X
ah:
	if ab != 0 {
		goto ai
	}
	a0 = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a0
	ac = 8406978
	ad = 9
	a1 = 0
	i = 5381
	e = a1
	z = a1
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = ad + z
	if 8 <= uint32(a2) {
		goto al
	}
	u = ac - z
	switch a2 - 1 {
	case 0:
		goto am
	case 1:
		a8 = i
		ai = u
		goto q
	case 2:
		goto an
	case 3:
		a6 = i
		ag = u
		goto r
	case 4:
		goto ao
	case 5:
		a4 = i
		ae = u
		goto s
	case 6:
		goto ap
	default:
		aj = i
	}
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bc = bb + (cq|aj)<<2
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd == -1 {
		goto as
	}
	D = bd + bb
	cr = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cr != aj|-2147483648 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ak == 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if cs != ad {
		goto c
	}
	m.StepsLeft = b - 1
	ct = Fn6131(m, ak+16, ac, ad)
	a = m.M
	b = m.StepsLeft
	if ct == 0 {
		al = D
		goto t
	}
c:
	bc = D + 12
	goto ar
Z:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))))
	bS = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))))
	bT = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))))
	bU = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	bV = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))))
	bW = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))))
	bX = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))))
	bY = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))))
	n = 33
	aP = 8
	h = bR + (bS+(bT+(bU+(bV+(bW+(bX+(bY+h*n)*n)*n)*n)*n)*n)*n)*n
	d = d + aP
	y = y - aP
	goto Y
u:
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	Z = b5 + aV*33
	goto ae
j:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aV = b4 + aU*33
	aW = Y + 1
	goto u
v:
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aU = b3 + aT*33
	Y = X + 1
	goto j
k:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aT = b2 + aS*33
	X = W + 1
	goto v
w:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aS = b1 + aR*33
	W = V + 1
	goto k
l:
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aR = b0 + aQ*33
	V = U + 1
	goto w
ad:
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))))
	aQ = bZ + h*33
	U = S - y + 1
	goto l
aa:
	aV = h
	aW = t
	goto u
ab:
	aT = h
	X = t
	goto v
ac:
	aR = h
	V = t
	goto w
m:
	goto ah
ag:
	ab = 0
	goto m
ai:
	ca = *(*int32)(unsafe.Add(a, uint32(ab)))
	a0 = ca
	goto aj
at:
	if al != 0 {
		goto au
	}
	be = 0
av:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = be
	am = 8407085
	an = 11
	bf = 0
	j = 5381
	f = bf
	A = bf
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = an + A
	if 8 <= uint32(bg) {
		goto ax
	}
	v = am - A
	switch bg - 1 {
	case 0:
		goto ay
	case 1:
		bm = j
		as = v
		goto x
	case 2:
		goto az
	case 3:
		bk = j
		aq = v
		goto y
	case 4:
		goto aA
	case 5:
		bi = j
		ao = v
		goto z
	case 6:
		goto aB
	default:
		at = j
	}
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bq = bp + (cK|at)<<2
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br == -1 {
		goto aE
	}
	E = br + bp
	cL = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if cL != at|-2147483648 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if au == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if cM != an {
		goto d
	}
	m.StepsLeft = b - 1
	cN = Fn6131(m, au+16, am, an)
	a = m.M
	b = m.StepsLeft
	if cN == 0 {
		av = E
		goto A
	}
d:
	bq = E + 12
	goto aD
al:
	cb = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))))
	cc = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))))
	cd = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))))
	ce = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))))
	cf = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))))
	cg = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[45]))))
	ch = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))))
	o = 33
	a3 = 8
	i = cb + (cc+(cd+(ce+(cf+(cg+(ch+(ci+i*o)*o)*o)*o)*o)*o)*o)*o
	e = e + a3
	z = z - a3
	goto ak
B:
	cp = int32(*(*int8)(unsafe.Add(a, uint32(ba))))
	aj = cp + a9*33
	goto aq
q:
	co = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	a9 = co + a8*33
	ba = ai + 1
	goto B
C:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	a8 = cn + a7*33
	ai = ah + 1
	goto q
r:
	cm = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	a7 = cm + a6*33
	ah = ag + 1
	goto C
D:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	a6 = cl + a5*33
	ag = af + 1
	goto r
s:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	a5 = ck + a4*33
	af = ae + 1
	goto D
ap:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))))
	a4 = cj + i*33
	ae = ac - z + 1
	goto s
am:
	a9 = i
	ba = u
	goto B
an:
	a7 = i
	ah = u
	goto C
ao:
	a5 = i
	af = u
	goto D
t:
	goto at
as:
	al = 0
	goto t
au:
	cu = *(*int32)(unsafe.Add(a, uint32(al)))
	be = cu
	goto av
aF:
	if av != 0 {
		goto aG
	}
	bs = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bs
	m.StepsLeft = b
	return 0
ax:
	cv = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))))
	cw = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[49]))))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))))
	cy = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[51]))))
	cz = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))))
	cA = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[53]))))
	cB = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))))
	cC = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))))
	p = 33
	bh = 8
	j = cv + (cw+(cx+(cy+(cz+(cA+(cB+(cC+j*p)*p)*p)*p)*p)*p)*p)*p
	f = f + bh
	A = A - bh
	goto aw
E:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	at = cJ + bn*33
	goto aC
x:
	cI = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bn = cI + bm*33
	bo = as + 1
	goto E
F:
	cH = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bm = cH + bl*33
	as = ar + 1
	goto x
y:
	cG = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bl = cG + bk*33
	ar = aq + 1
	goto F
G:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	bk = cF + bj*33
	aq = ap + 1
	goto y
z:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	bj = cE + bi*33
	ap = ao + 1
	goto G
aB:
	cD = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))))
	bi = cD + j*33
	ao = am - A + 1
	goto z
ay:
	bn = j
	bo = v
	goto E
az:
	bl = j
	ar = v
	goto F
aA:
	bj = j
	ap = v
	goto G
A:
	goto aF
aE:
	av = 0
	goto A
aG:
	cO = *(*int32)(unsafe.Add(a, uint32(av)))
	bs = cO
	goto aH
}
func Fn295(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, d, q, r, s, h, t, i, j, u, v, e, w, x int32
	var f, g, y, c, z, A, B, C, D, k, E, F, G, H, l int32
	_ = G
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	q = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if s&1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if h == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[56]))
	i = *(*int32)(unsafe.Add(a, uint32(t+h)))
	if i != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	u = Fn2839(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = x
	g = w * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if y == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if z&64 == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A == 11 {
		goto k
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	G = Fn4466(m, F, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	l = 24
	f = f + l
	g = g - l
	goto j
b:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	e = d + 128
	goto d
h:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j != 0 {
		e = j
		goto d
	}
	goto i
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	C = Fn4107(m, c, B)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
	goto f
	goto f
}
func Fn314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b := m.M
	var e, c, f, g, h, i, j, k, a, l int32
	e = l0
	m.StepsLeft = d - 1
	c = Fn304(m, 24)
	b = m.M
	d = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = d
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	g = 0
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(g)
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(e)
	if l1 != 0 {
		h = int32(*(*uint16)(unsafe.Add(b, uint32(l1))))
		switch h + -64 {
		case 0:
			a = l1 + 20
		case 1:
			a = l1 + 20
		default:
			a = l1 + 4
		}
	} else {
		if l2 != 0 {
			i = int32(*(*uint16)(unsafe.Add(b, uint32(l2))))
			switch i + -64 {
			case 0:
				a = l2 + 20
			case 1:
				a = l2 + 20
			default:
				a = l2 + 4
			}
		} else {
			if l3 != 0 {
				j = int32(*(*uint16)(unsafe.Add(b, uint32(l3))))
				switch j + -64 {
				case 0:
					a = l3 + 20
				case 1:
					a = l3 + 20
				default:
					a = l3 + 4
				}
			} else {
				if l4 == 0 {
					a = 11252084
				} else {
					k = int32(*(*uint16)(unsafe.Add(b, uint32(l4))))
					switch k + -64 {
					case 0:
						a = l4 + 20
					case 1:
						a = l4 + 20
					default:
						a = l4 + 4
					}
				}
			}
		}
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l
	m.StepsLeft = d
	return c
}
func Fn347(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, q, c, g, r, h, s, i, t, u, p, j, v, w, k, x int32
	var l, y, z, n, A, e, B, C, o, f, D int32
	d = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(d) < uint32(q) {
		goto f
	}
	m.StepsLeft = b
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(o+f+15))) = uint8(g)
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = f
	d = d + 1
	goto e
b:
	m.StepsLeft = b - 1
	Fn4634(m, l0, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = C
	f = e
	goto a
d:
	e = 1
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d+(l1+16)))))
	if base.B2i32(g != 92)&base.B2i32(g != 39) == 0 {
		goto g
	}
	if c == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(A) {
		o = c
		f = n
		goto a
	}
	e = n
	goto b
g:
	if c == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(s) {
		p = c
		j = h
		goto i
	}
	i = h
j:
	m.StepsLeft = b - 1
	Fn4634(m, l0, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = u
	j = i
i:
	v = 92
	*(*uint8)(unsafe.Add(a, uint32(p+j+15))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) <= uint32(l) {
		e = l
		goto b
	}
	o = k
	f = l
	goto a
h:
	i = 1
	goto j
c:
	m.StepsLeft = b
	return
}
func Fn378(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, q, r, s, t, d, e, u, f, j, k, g, v, l, w int32
	var x, y, z, A, h, n, o, i int32
	var B, C int64
	_ = v
	m.StepsLeft = b - 1
	c = Fn4586(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	s = Fn4620(m, q, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	d = *(*int32)(unsafe.Add(a, _consts[57]))
	e = *(*int32)(unsafe.Add(a, _consts[58]))
	if d < e {
		goto b
	}
	f = e - -64
	j = d + 1
	if j < f {
		goto c
	}
	k = j
d:
	g = f + (e^-1+k)&-64
	*(*int32)(unsafe.Add(a, _consts[58])) = g
	v = 11164604
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if w == 1 {
		goto e
	}
	m.StepsLeft = b - 1
	z = Fn4615(m, l, 4, g, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
f:
	*(*int32)(unsafe.Add(a, _consts[59])) = h
	n = *(*int32)(unsafe.Add(a, _consts[57]))
	o = n
	i = h + n<<2
g:
	*(*int32)(unsafe.Add(a, _consts[61])) = i + 4
	*(*int32)(unsafe.Add(a, _consts[57])) = o + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	u = *(*int32)(unsafe.Add(a, _consts[61]))
	o = d
	i = u
	goto g
c:
	k = f
	goto d
e:
	m.StepsLeft = b - 1
	x = Fn4616(m, l, 4, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x
	goto f
}
func Fn472(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aF, c, D, aG, aH, aI, aJ, E, aK, aL, e, n, F, G, aM int32
	var aN, aO, d, H, I, J, o, h, K, L, N, aP, aQ, O, aR, P int32
	var Q, R, aS, S, aT, T, U, V, W, p, i, X, Y, Z, aU, aV int32
	var aa, aW, ab, ac, ad, aX, ae, aY, af, ag, ah, ai, q, j, aj, ak int32
	var al, aZ, a0, am, a1, an, ao, ap, a2, aq, a3, ar, as, at, au, g int32
	var r, av, a4, a5, s int32
	var a6, aw, ax, ay, az, f, aA, k, t, a7, a8, a9, aB, ba, bb, bc int64
	var u, bd, be, bf, v, bg, bh, bi, bj, w, bk, bl, bm, aC, bn, bo int64
	var bp, x, bq, br, bs, y, bt, bu, bv, bw, aD, l, z, bx, by, bz int64
	var aE, bA, bB, bC, A, bD, bE, bF, B, bG, bH, bI, bJ, bK, bL int64
	C = 0
	aF = m.G0
	c = aF - 336
	m.G0 = c
	base.MemoryFill(m, c+8, C, int32(104))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if aG == C {
		goto b
	}
	e = c + 112
	n = 0
	m.StepsLeft = b - 1
	Fn459(m, l1, e, c+120, c+128)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(e)+176)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = n
	aw = 86400
	ax = base.I64_rem_s(l1, aw)
	ay = ax>>63&aw + ax
	F = base.I32_wrap_i64(ay)
	G = 60
	aM = base.I32_rem_u_s(F, G)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(aM)
	aN = base.I32_div_u_s(F, int32(3600))
	az = base.I64_extend_i32_u(aN)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = az
	aO = base.I32_div_s(base.I32_wrap_i64(az*4294963696+ay), G)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = base.I64_extend_i32_s(aO)
	f = *(*int64)(unsafe.Add(a, uint32(c)+112))
	aA = 1
	k = f - aA
	d = c + 8
	H = c + 16
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = I << 3
	o = H + J
	t = k - aA
	a7 = base.I64_div_s(t, int64(4))
	a8 = base.I64_div_s(t, int64(-100))
	a9 = base.I64_div_s(t, int64(400))
	aB = (k*365+a7+a8+a9)*86400 - 62167132800
	h = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	K = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	ba = Fn471(m, K, k)
	a = m.M
	b = m.StepsLeft
	bb = int64(*(*int32)(unsafe.Add(a, uint32(K)+16)))
	bc = *(*int64)(unsafe.Add(a, uint32(h)+8))
	u = aB + ba + bb - bc
	L = *(*int32)(unsafe.Add(a, uint32(h)+36))
	m.StepsLeft = b - 1
	bd = Fn471(m, L, k)
	a = m.M
	b = m.StepsLeft
	be = int64(*(*int32)(unsafe.Add(a, uint32(L)+16)))
	bf = *(*int64)(unsafe.Add(a, uint32(h)+24))
	v = bd + aB + be - bf
	if u < v {
		goto c
	}
	O = 8
	*(*int64)(unsafe.Add(a, uint32(o+O))) = u
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	P = 3
	Q = aR << (uint(P) % 32)
	*(*int64)(unsafe.Add(a, uint32(H+Q))) = v
	R = c + 64
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bi = int64(*(*int32)(unsafe.Add(a, uint32(aS)+44)))
	*(*int64)(unsafe.Add(a, uint32(Q+R+O))) = bi
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bj = int64(*(*int32)(unsafe.Add(a, uint32(aT)+40)))
	*(*int64)(unsafe.Add(a, uint32(R+S<<(uint(P)%32)))) = bj
	T = S
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 2
	U = c + 16
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = V << 3
	p = U + W
	w = f - 1
	bk = base.I64_div_s(w, int64(4))
	bl = base.I64_div_s(w, int64(-100))
	bm = base.I64_div_s(w, int64(400))
	aC = (f*365+bk+bl+bm)*86400 - 62167132800
	i = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	X = *(*int32)(unsafe.Add(a, uint32(i)+32))
	m.StepsLeft = b - 1
	bn = Fn471(m, X, f)
	a = m.M
	b = m.StepsLeft
	bo = int64(*(*int32)(unsafe.Add(a, uint32(X)+16)))
	bp = *(*int64)(unsafe.Add(a, uint32(i)+8))
	x = aC + bn + bo - bp
	Y = *(*int32)(unsafe.Add(a, uint32(i)+36))
	m.StepsLeft = b - 1
	bq = Fn471(m, Y, f)
	a = m.M
	b = m.StepsLeft
	br = int64(*(*int32)(unsafe.Add(a, uint32(Y)+16)))
	bs = *(*int64)(unsafe.Add(a, uint32(i)+24))
	y = bq + aC + br - bs
	if x < y {
		goto e
	}
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(p+aa))) = x
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = 3
	ac = aW << (uint(ab) % 32)
	*(*int64)(unsafe.Add(a, uint32(U+ac))) = y
	ad = c + 64
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bv = int64(*(*int32)(unsafe.Add(a, uint32(aX)+44)))
	*(*int64)(unsafe.Add(a, uint32(ac+ad+aa))) = bv
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bw = int64(*(*int32)(unsafe.Add(a, uint32(aY)+40)))
	*(*int64)(unsafe.Add(a, uint32(ad+ae<<(uint(ab)%32)))) = bw
	af = ae
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 2
	aD = 1
	l = f + aD
	ag = c + 16
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = ah << 3
	q = ag + ai
	z = l - aD
	bx = base.I64_div_s(z, int64(4))
	by = base.I64_div_s(z, int64(-100))
	bz = base.I64_div_s(z, int64(400))
	aE = (l*365+bx+by+bz)*86400 - 62167132800
	j = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+32))
	m.StepsLeft = b - 1
	bA = Fn471(m, aj, l)
	a = m.M
	b = m.StepsLeft
	bB = int64(*(*int32)(unsafe.Add(a, uint32(aj)+16)))
	bC = *(*int64)(unsafe.Add(a, uint32(j)+8))
	A = aE + bA + bB - bC
	ak = *(*int32)(unsafe.Add(a, uint32(j)+36))
	m.StepsLeft = b - 1
	bD = Fn471(m, ak, l)
	a = m.M
	b = m.StepsLeft
	bE = int64(*(*int32)(unsafe.Add(a, uint32(ak)+16)))
	bF = *(*int64)(unsafe.Add(a, uint32(j)+24))
	B = bD + aE + bE - bF
	if A < B {
		goto g
	}
	am = 8
	*(*int64)(unsafe.Add(a, uint32(q+am))) = A
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	an = 3
	ao = a1 << (uint(an) % 32)
	*(*int64)(unsafe.Add(a, uint32(ag+ao))) = B
	ap = c + 64
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bI = int64(*(*int32)(unsafe.Add(a, uint32(a2)+44)))
	*(*int64)(unsafe.Add(a, uint32(ao+ap+am))) = bI
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bJ = int64(*(*int32)(unsafe.Add(a, uint32(a3)+40)))
	*(*int64)(unsafe.Add(a, uint32(ap+aq<<(uint(an)%32)))) = bJ
	ar = aq
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 2
	as = 1
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(at) <= uint32(as) {
		goto i
	}
	au = at
j:
	g = c - -64
	r = au - 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 0
	if r == av {
		s = av
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(g-40)))
	if l1 < bK {
		goto l
	}
	g = g + 8
	r = r - 1
	goto k
a:
	m.G0 = c + 336
	m.StepsLeft = b
	return s
b:
	if l2 != 0 {
		goto m
	}
	E = D
n:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aL = *(*int32)(unsafe.Add(a, uint32(E)+40))
	s = aK + aL*20
	goto a
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int64)(unsafe.Add(a, uint32(aH+aI<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = a6
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	E = aJ
	goto n
c:
	*(*int64)(unsafe.Add(a, uint32(o))) = u
	*(*int64)(unsafe.Add(a, uint32(o+8))) = v
	N = d + J
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bg = int64(*(*int32)(unsafe.Add(a, uint32(aP)+44)))
	*(*int64)(unsafe.Add(a, uint32(N)+56)) = bg
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bh = int64(*(*int32)(unsafe.Add(a, uint32(aQ)+40)))
	*(*int64)(unsafe.Add(a, uint32(N - -64))) = bh
	T = I
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(p))) = x
	*(*int64)(unsafe.Add(a, uint32(p+8))) = y
	Z = d + W
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bt = int64(*(*int32)(unsafe.Add(a, uint32(aU)+44)))
	*(*int64)(unsafe.Add(a, uint32(Z)+56)) = bt
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bu = int64(*(*int32)(unsafe.Add(a, uint32(aV)+40)))
	*(*int64)(unsafe.Add(a, uint32(Z - -64))) = bu
	af = V
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(q))) = A
	*(*int64)(unsafe.Add(a, uint32(q+8))) = B
	al = d + ai
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bG = int64(*(*int32)(unsafe.Add(a, uint32(aZ)+44)))
	*(*int64)(unsafe.Add(a, uint32(al)+56)) = bG
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bH = int64(*(*int32)(unsafe.Add(a, uint32(a0)+40)))
	*(*int64)(unsafe.Add(a, uint32(al - -64))) = bH
	ar = ah
	goto h
i:
	au = as
	goto j
o:
	s = a4 + a5*20
	goto a
l:
	if l2 != 0 {
		goto p
	}
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	goto o
p:
	bL = *(*int64)(unsafe.Add(a, uint32(g-48)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bL
	goto q
}
func Fn480(m *base.Module, l0 int64, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, h, d, I, f, q, g, J, K, r, e, i, k, L, s, t int32
	var N, O, P, Q, R, S, T, U, V, u, W, c, X, Y, Z, aa int32
	var ab, v, l, w, n, x, y, o, z, A, B, ac, j, C, ad, ae int32
	var D, af, ag, E, p, ah, ai, F, G, aj int64
	_ = L
	H = m.G0
	h = H - 16
	m.G0 = h
	m.StepsLeft = b - 1
	d = Fn495(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	f = h + 8
	q = 0
	D = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	if base.B2i32(D == 0) == q {
		goto e
	}
f:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if J != 0 {
		goto g
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	if af != 1 {
		u = 0
		goto c
	}
h:
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(-9223372036854775807 - 1)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	c = W
a:
	if c != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	v = 0
	l = ab
	F = 0
	w = 0
j:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	n = 0
	G = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if G == 0 {
		j = n
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if x == 0 {
		j = n
		goto b
	}
	y = base.I32_wrap_i64(G)
	o = y<<4 + x + 8
	z = y
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = z - 1
	if A <= 0 {
		j = n
		goto b
	}
	B = o - 16
	aj = *(*int64)(unsafe.Add(a, uint32(o-24)))
	if l0 <= aj {
		o = B
		z = A
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	j = 0 - ac
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if l != 0 {
		goto l
	}
	C = 8521336
m:
	m.StepsLeft = b - 1
	ad = Fn4619(m, C)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
		m.G0 = h + 16
		m.StepsLeft = b
		return d
	}
d:
	m.StepsLeft = b
	return 0
c:
	c = u
	goto a
n:
	ag = *(*int64)(unsafe.Add(a, uint32(g)))
	if l0 < ag {
		goto h
	}
	r = base.I32_wrap_i64(D) - 1
	E = *(*int64)(unsafe.Add(a, uint32(g+r<<3)))
	if l0 < E {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if N != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = E
	P = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(Q+R-1))))
	c = P + S*20
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if g != 0 {
		goto n
	}
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(-9223372036854775807 - 1)
	m.StepsLeft = b - 1
	K = Fn472(m, l1, l0, 0)
	a = m.M
	b = m.StepsLeft
	c = K
	goto a
q:
	ah = *(*int64)(unsafe.Add(a, uint32(g+e<<3)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	T = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+e))))
	u = T + V*20
	goto c
o:
	e = q
	i = r
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i-e) < 2 {
		goto q
	}
	k = int32(uint32(e+i) >> 1)
	p = *(*int64)(unsafe.Add(a, uint32(g+k<<3)))
	L = base.B2i32(l0 < p)
	if l0 < p {
		goto s
	}
	s = i
t:
	if l0 < p {
		goto u
	}
	t = k
v:
	e = t
	i = s
	goto r
s:
	s = k
	goto t
u:
	t = e
	goto v
p:
	m.StepsLeft = b - 1
	O = Fn472(m, l1, l0, f)
	a = m.M
	b = m.StepsLeft
	c = O
	goto a
i:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	v = Z
	l = X + Y
	F = ai
	w = aa
	goto j
l:
	C = l
	goto m
}
func Fn558(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, c, h, i, y, d, z, A, j, B, C, e, D, k, l int32
	var E, F, n, o, p, q, r, s, t, G, H, f, I, u, v, J int32
	var K, w int32
	g = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 11
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto d
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	B = Fn2829(m, d, c+12, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	n = d
	o = j
	p = 4
f:
	q = 9
	r = p
	s = n
	t = o
g:
	m.StepsLeft = b - 1
	Fn2807(m, q, t, 0, r, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = 0
	m.StepsLeft = b - 1
	v = Fn547(m, I, u, f, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	K = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if K&64 != 0 {
		goto i
	}
	w = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto h
k:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = H
	goto b
d:
	i = 1
	m.StepsLeft = b - 1
	Fn2806(m, i, 2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		q = i
		r = 0
		s = g
		t = g
		goto g
	}
a:
	m.StepsLeft = b
	return
c:
	if h == 1 {
		goto l
	}
	e = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto m
	}
	l = 2
	m.StepsLeft = b - 1
	E = Fn2822(m, e, c+8, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto k
	}
	n = e
	o = l
	p = 0
	goto f
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto c
l:
	f = 11
	goto b
m:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	f = k
	goto b
i:
	w = 6
	goto j
}
func Fn567(m *base.Module, l0 int32, l1 int32) {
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
	Y = *(*int32)(unsafe.Add(b, _consts[62]))
	if Y == 0 {
		goto h
	}
i:
	q = 0
	if q < l0 {
		goto j
	}
	y = q
k:
	i = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != y {
		goto m
	}
	az = *(*int32)(unsafe.Add(b, _consts[62]))
	if az == 0 {
		goto n
	}
f:
	m.G0 = f + 16
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Z = Fn2229(m, 8549942, 14)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		goto i
	}
a:
	m.StepsLeft = a
	return
j:
	y = l0
	goto k
m:
	z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = z + 4
	r = *(*int32)(unsafe.Add(b, uint32(z)))
	if r != 0 {
		goto o
	}
p:
	c = 8570557
q:
	ac = *(*int32)(unsafe.Add(b, _consts[62]))
	if ac == 0 {
		goto r
	}
	if c&3 == 0 {
		e = c
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ao == 0 {
		goto s
	}
	n = c + 1
	if n&3 == 0 {
		e = n
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ap == 0 {
		h = n
		goto c
	}
	o = c + 2
	if o&3 == 0 {
		e = o
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aq == 0 {
		h = o
		goto c
	}
	L = 3
	p = c + L
	if p&L == 0 {
		e = p
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ar == 0 {
		h = p
		goto c
	}
	v = c + 4
	if v&3 != 0 {
		h = v
		goto c
	}
	e = v
b:
	N = e - 5
	O = e - 4
t:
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
		goto t
	}
	T = Q
	x = w
u:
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
		goto u
	}
	h = V
c:
	W = h - c
v:
	m.StepsLeft = a - 1
	at = Fn2229(m, c, W)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if i < l0-1 {
		goto w
	}
	m.StepsLeft = a - 1
	ax = Fn2229(m, 8581385, 1)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
g:
	i = i + 1
	goto l
o:
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ab != 0 {
		c = r
		goto q
	}
	goto p
r:
	m.StepsLeft = a - 1
	ad = Fn2229(m, 8534813, 4)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c&3 == 0 {
		d = c
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if af == 0 {
		goto x
	}
	j = c + 1
	if j&3 == 0 {
		d = j
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ag == 0 {
		g = j
		goto e
	}
	k = c + 2
	if k&3 == 0 {
		d = k
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ah == 0 {
		g = k
		goto e
	}
	A = 3
	l = c + A
	if l&A == 0 {
		d = l
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ai == 0 {
		g = l
		goto e
	}
	s = c + 4
	if s&3 != 0 {
		g = s
		goto e
	}
	d = s
d:
	B = d - 5
	C = d - 4
y:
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
		goto y
	}
	H = E
	u = t
z:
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
		goto z
	}
	g = J
e:
	K = g - c
A:
	m.StepsLeft = a - 1
	ak = Fn2229(m, c, K)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn2229(m, 8534818, 5)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto g
x:
	K = 0
	goto A
s:
	W = 0
	goto v
w:
	m.StepsLeft = a - 1
	av = Fn2229(m, 8570093, 4)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
n:
	m.StepsLeft = a - 1
	aA = Fn2229(m, 8573431, 6)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn584(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, e, f, x, g, d, y, h, i, z, A, j, k, l, n int32
	var B, o, p, C, D, q, r, s, t, E, u, F, G, v int32
	w = m.G0
	c = w - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto e
	}
	if e == 0 {
		goto f
	}
	d = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 6 {
		goto g
	}
	h = 1
	i = c + 12
	m.StepsLeft = a - 1
	z = Fn2829(m, d, i, h)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		o = i
		goto c
	}
	j = 9
	k = d
	l = h
	n = 4
h:
	m.StepsLeft = a - 1
	Fn2807(m, j, l, 0, n, k)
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
d:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	s = r - 97
	if int32(1)<<(uint(s)%32)&2502657 != 0 {
		goto i
	}
	t = 0
j:
	if t == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	u = Fn570(m, base.I32_extend8_s(r))
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	G = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if G&64 != 0 {
		goto l
	}
	v = 262
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = v
	goto b
c:
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	C = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if C == 1 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn2810(m, 1, 8441848, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	f = 1
	m.StepsLeft = a - 1
	Fn2806(m, 0, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		g = 0
		j = f
		k = g
		l = 0
		n = g
		goto h
	}
a:
	m.StepsLeft = a
	return
f:
	q = 8518471
	goto d
g:
	o = d
	goto c
n:
	q = p + 16
	goto d
i:
	t = base.B2i32(uint32(s) <= 21)
	goto j
k:
	m.StepsLeft = a - 1
	Fn2810(m, 1, 8565011, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	v = 6
	goto m
}
func Fn649(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, c, K, L, d, N, O, P, Q, R, S, T, U, t, u int32
	var V, W, X, v, w, x, y, g, z, A, h, i, j, e, B, k int32
	var l, C, Y, D, Z, E, n, F, G, o, p, q, f, H, r, s int32
	var aa, ab int64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if I != 8 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J != 8 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+96))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+96))
	if L == O {
		goto e
	}
a:
	m.StepsLeft = b - 1
	P = Fn2583(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.StepsLeft = b
	return P
e:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c-24))))
	if R == 1 {
		goto f
	}
g:
	T = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	Fn4551(m, T, 8414983, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.StepsLeft = b
		return 1
	}
b:
	m.StepsLeft = b
	return 0
h:
	t = 20
	u = *(*int32)(unsafe.Add(a, uint32(c-t)))
	V = *(*int32)(unsafe.Add(a, uint32(d-t)))
	if u != V {
		goto i
	}
	switch u - 2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	v = 16
	aa = *(*int64)(unsafe.Add(a, uint32(c-v)))
	ab = *(*int64)(unsafe.Add(a, uint32(d-v)))
	m.StepsLeft = b
	return base.B2i32(aa != ab)
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if S != 0 {
		goto h
	}
	goto g
i:
	W = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	Fn4551(m, W, 8414924, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b
	return 1
k:
	C = 16
	Y = *(*int32)(unsafe.Add(a, uint32(c-C)))
	D = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(d-C)))
	E = *(*int32)(unsafe.Add(a, uint32(Z)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(n == 0)|base.B2i32(n != F) != 0 {
		r = n
		s = F
		goto c
	}
	G = 1
	o = D + G
	p = E + G
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if f == 0 {
		r = f
		s = q
		goto c
	}
	H = 1
	if f == q {
		o = o + H
		p = p + H
		goto l
	}
	r = f
	s = q
c:
	m.StepsLeft = b
	return base.B2i32(r-s != 0)
j:
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(c-w)))
	y = *(*int32)(unsafe.Add(a, uint32(d-w)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(g == 0)|base.B2i32(g != z) != 0 {
		k = g
		l = z
		goto d
	}
	A = 1
	h = x + A
	i = y + A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if e == 0 {
		k = e
		l = j
		goto d
	}
	B = 1
	if e == j {
		h = h + B
		i = i + B
		goto m
	}
	k = e
	l = j
d:
	m.StepsLeft = b
	return base.B2i32(k-l != 0)
}
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, p, E, F, G, d, H, I, i, J, j, K, q, k, L int32
	var l, f, r, s, t, u, n, v, w, x, o, y, z, N, h, g int32
	var e, O, A, P, B, Q, R, S, T, U, V, C, W, X, Y, Z int32
	var aa, ab, ac int32
	D = m.G0
	c = D - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p == 0 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if E != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	F = Fn4173(m, l1, c+12, c+8, c+4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H != 42 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn2908(m, X, l0, Y, Z, l2)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn2908(m, ab, l0, l1+16, p, l2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	if d&3 == 0 {
		f = d
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if I == 0 {
		goto h
	}
	i = d + 1
	if i&3 == 0 {
		f = i
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if J == 0 {
		h = i
		goto d
	}
	j = d + 2
	if j&3 == 0 {
		f = j
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if K == 0 {
		h = j
		goto d
	}
	q = 3
	k = d + q
	if k&q == 0 {
		f = k
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L == 0 {
		h = k
		goto d
	}
	l = d + 4
	if l&3 != 0 {
		h = l
		goto d
	}
	f = l
c:
	r = f - 5
	s = f - 4
i:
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
		goto i
	}
	x = u
	o = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if N != 0 {
		x = z
		o = o + y
		goto j
	}
	h = z
d:
	g = h - d
k:
	m.StepsLeft = b - 1
	e = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	A = e + 16
	if g != 0 {
		goto l
	}
m:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(g+A))) = uint8(P)
	m.StepsLeft = b - 1
	B = Fn4116(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if B != 0 {
		goto n
	}
f:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if U&64 != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	C = V - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
h:
	g = 0
	goto k
l:
	base.MemoryCopy(m, A, d, g)
	goto m
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn2908(m, B, l0, R, S, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn721(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, d, e, q, r, h, s, t, u, v int32
	var w, x, y, z, A, f, g, B, C, i, D, E, F, G int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Fn2849(m, l0, 8402745, 13, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	o = Fn4431(m, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	d = 0
	e = 12
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d < q {
		goto c
	}
	m.StepsLeft = a - 1
	Fn2856(m, l0, 8421279, 8, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn2849(m, l0, 8402733, 11, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	z = Fn4431(m, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = z
	f = 0
	g = 12
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if f < B {
		goto e
	}
	m.StepsLeft = a - 1
	Fn2856(m, l0, 8416593, 6, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = r + e
	s = *(*int32)(unsafe.Add(b, uint32(h-8)))
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn2858(m, c, s, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = d + 1
	e = e + 16
	goto b
e:
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = C + g
	D = *(*int32)(unsafe.Add(b, uint32(i-8)))
	E = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn2858(m, c, D, E)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = f + 1
	g = g + 16
	goto d
}
func Fn729(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, c, g, v, h, w, e, x, i, j, y, z, k, l, n int32
	var o, A, p, q, B, C, D, E, F, d, G, H, r, s, I, J int32
	var K, L, N, t, O, P, Q int32
	f = 0
	u = m.G0
	c = u - 32
	m.G0 = c
	g = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != g {
		goto d
	}
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	i = 1
	j = c + 16
	m.StepsLeft = b - 1
	y = Fn2829(m, e, j, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		p = j
		goto c
	}
	k = 9
	l = e
	n = i
	o = 4
f:
	m.StepsLeft = b - 1
	Fn2807(m, k, n, 0, o, l)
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
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	B = *(*int32)(unsafe.Add(a, uint32(q)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	D = Fn642(m, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	F = *(*int32)(unsafe.Add(a, _consts[65]))
	d = c + 8
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[66])) = F
	*(*int32)(unsafe.Add(a, _consts[67])) = 1
	r = 16
	s = c + r
	m.StepsLeft = b - 1
	I = Fn727(m, s, q+r, B)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto i
	}
	t = c + 8
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, _consts[67])) = O
	P = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, _consts[66])) = P
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	goto b
d:
	h = 1
	m.StepsLeft = b - 1
	Fn2806(m, h, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		k = g
		l = f
		n = f
		o = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	p = e
	goto c
g:
	G = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	H = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	goto h
i:
	m.StepsLeft = b - 1
	Fn4337(m, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[67])) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, _consts[66])) = N
	goto b
	goto b
}
func Fn736(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, F, d, t, G, u, H, v, f, c, I, J, g, K, w, x int32
	var k, l, y, z, L, N, A, h, B, i, C, O, n, D, P, o int32
	var p, q, r, s, Q, R, E, S, T, e, U, V, W, X, Y int32
	j = 0
	F = m.G0
	d = F - 32
	m.G0 = d
	t = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != t {
		goto e
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[68]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto f
	}
	n = c
g:
	D = 1
	if n == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = D
	p = 3
	q = f
	r = P + 16
	s = 0
d:
	m.StepsLeft = b - 1
	Fn2807(m, p, o, r, s, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	m.G0 = d + 32
	m.StepsLeft = b
	return
b:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	E = Fn642(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	T = *(*int32)(unsafe.Add(a, _consts[69]))
	e = d + 8
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[66])) = T
	*(*int32)(unsafe.Add(a, _consts[67])) = 1
	m.StepsLeft = b - 1
	Fn734(m, d+16, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[67])) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, _consts[66])) = Y
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto i
e:
	u = 1
	m.StepsLeft = b - 1
	Fn2806(m, u, u)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		v = 0
		o = v
		p = t
		q = j
		r = j
		s = v
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	if c == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if g == c {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 != 0 {
		goto l
	}
	A = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(h == c)
	if h == c {
		i = B
		goto c
	}
	if h != 0 {
		A = h
		goto m
	}
	i = B
c:
	C = i
n:
	if C != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[68]))
	n = O
	goto g
l:
	w = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if w == 0 {
		goto o
	}
	x = w + 1
	k = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = x - 1
	y = 0
	z = base.B2i32(l != y)
	if l == y {
		i = z
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+284))
	N = *(*int32)(unsafe.Add(a, uint32(L+k)))
	if N != c {
		x = l
		k = k + 4
		goto p
	}
	i = z
	goto c
o:
	C = 0
	goto n
h:
	o = D
	p = 9
	q = f
	r = j
	s = 18
	goto d
j:
	U = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	V = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = V
	goto k
}
func Fn755(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, r, c, h, s, i, t, d, u, j, k, v, w, l, n, o int32
	var p, x, y, e, z, A, f, B, C, D, q, E, F int32
	var G int64
	g = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	h = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != h {
		goto d
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 4 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	v = Fn2822(m, d, c+12, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	l = d
	n = 9
	o = k
g:
	p = 0
	m.StepsLeft = b - 1
	Fn2807(m, n, o, p, p, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	if 1000000 <= uint32(e) {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if B == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	q = Fn642(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(q-8)))
	G = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = y
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn2806(m, i, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		l = g
		n = h
		o = g
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = j
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	z = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	Fn2812(m, z, 1, 8459517, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn702(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn756(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, s, c, h, t, i, u, e, v, j, k, w, x, l, n, o int32
	var p, y, z, d, A, B, q, r, C, D, f, E int32
	g = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	h = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != h {
		goto d
	}
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	w = Fn2822(m, e, c+12, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	l = e
	n = 9
	o = k
g:
	p = 0
	m.StepsLeft = b - 1
	Fn2807(m, n, o, p, p, l)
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
	if 1000000 <= uint32(d) {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if r == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = base.I64_extend_i32_u(d)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = z
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn2806(m, i, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		l = g
		n = h
		o = g
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	d = j
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	A = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	Fn2812(m, A, 1, 8459517, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn702(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn760(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, J, c, u, K, v, L, g, N, w, x, O, P, Q, d, y int32
	var R, h, S, i, T, j, U, k, V, l, e, z, A, B, C, n int32
	var D, E, F, o, G, H, W, f, I, p, q, r, s, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	_ = Z
	t = 0
	J = m.G0
	c = J - 16
	m.G0 = c
	u = 1
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if K != u {
		goto g
	}
	g = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if N == 6 {
		goto h
	}
	x = 1
	m.StepsLeft = a - 1
	O = Fn2829(m, g, c+12, x)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = Q
j:
	if d == 0 {
		goto d
	}
	y = 16
	R = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = d + y
	if h&3 == 0 {
		e = h
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if S == 0 {
		goto k
	}
	i = d + 17
	if i&3 == 0 {
		e = i
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if T == 0 {
		f = i
		goto c
	}
	j = d + 18
	if j&3 == 0 {
		e = j
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if U == 0 {
		f = j
		goto c
	}
	k = d + 19
	if k&3 == 0 {
		e = k
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if V == 0 {
		f = k
		goto c
	}
	l = d + 20
	if l&3 != 0 {
		f = l
		goto c
	}
	e = l
b:
	z = e - 5
	A = e - 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	n = A + B
	D = *(*int32)(unsafe.Add(b, uint32(n)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = n
		goto l
	}
	F = C
	o = n
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	W = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if W != 0 {
		F = H
		o = o + G
		goto m
	}
	f = H
c:
	I = f - h
n:
	if R == I {
		goto d
	}
	p = 1
	q = 9
	r = g
	s = y
e:
	m.StepsLeft = a - 1
	Fn2807(m, q, p, 0, s, r)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	Y = *(*int32)(unsafe.Add(b, _consts[71]))
	m.StepsLeft = a - 1
	Z = Fn2846(m, l1, Y)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)))
	ac = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	ad = Fn761(m, ab-24, ac, c+8)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c))) = af
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8435481, c)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn4610(m, ah)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4337(m, l1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto f
g:
	v = 1
	m.StepsLeft = a - 1
	Fn2806(m, v, v)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		p = 0
		q = u
		r = t
		s = t
		goto e
	}
a:
	m.StepsLeft = a
	return
h:
	w = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w
	d = w
	goto j
i:
	p = x
	q = 9
	r = g
	s = 16
	goto e
k:
	I = 0
	goto n
}
func Fn762(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, J, c, u, K, v, L, g, N, w, x, O, P, Q, d, y int32
	var R, h, S, i, T, j, U, k, V, n, e, z, A, B, C, o int32
	var D, E, F, p, G, H, W, f, I, q, r, s, t, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag int32
	_ = ad
	l = 0
	J = m.G0
	c = J - 16
	m.G0 = c
	u = 1
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if K != u {
		goto g
	}
	g = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if N == 6 {
		goto h
	}
	x = 1
	m.StepsLeft = a - 1
	O = Fn2829(m, g, c+12, x)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = Q
j:
	if d == 0 {
		goto d
	}
	y = 16
	R = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = d + y
	if h&3 == 0 {
		e = h
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if S == 0 {
		goto k
	}
	i = d + 17
	if i&3 == 0 {
		e = i
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if T == 0 {
		f = i
		goto c
	}
	j = d + 18
	if j&3 == 0 {
		e = j
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if U == 0 {
		f = j
		goto c
	}
	k = d + 19
	if k&3 == 0 {
		e = k
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if V == 0 {
		f = k
		goto c
	}
	n = d + 20
	if n&3 != 0 {
		f = n
		goto c
	}
	e = n
b:
	z = e - 5
	A = e - 4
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
	f = H
c:
	I = f - h
n:
	if R == I {
		goto d
	}
	q = 9
	r = g
	s = 1
	t = y
e:
	m.StepsLeft = a - 1
	Fn2807(m, q, s, 0, t, r)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Z = Fn761(m, Y-24, d, c+8)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c))) = ab
	ac = *(*int32)(unsafe.Add(b, _consts[72]))
	m.StepsLeft = a - 1
	ad = Fn2795(m, ac, 0, 8434877, c)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn4610(m, af)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto f
g:
	v = 1
	m.StepsLeft = a - 1
	Fn2806(m, v, v)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		q = u
		r = l
		s = l
		t = l
		goto e
	}
a:
	m.StepsLeft = a
	return
h:
	w = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w
	d = w
	goto j
i:
	q = 9
	r = g
	s = x
	t = 16
	goto e
k:
	I = 0
	goto n
}
func Fn774(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, c, i, j, k, g, l, n, o, d, p, q, r, s, t int32
	var u, e, v, w, x, y, z, A, B, C, D int32
	var E, F float64
	h = m.G0
	f = 16
	c = h - f
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if j == 8 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b - 1
	l = Fn2838(m, i, g, 8526769, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if p == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d-20)))
	if s != 3 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	e = d - 16
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn2854(m, l1, 8492475, 12, v+104)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*float64)(unsafe.Add(a, uint32(x)+112))
	m.StepsLeft = b - 1
	Fn2852(m, l1, 8491570, 8, E)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*float64)(unsafe.Add(a, uint32(z)+120))
	m.StepsLeft = b - 1
	Fn2852(m, l1, 8491592, 9, F)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+128))
	m.StepsLeft = b - 1
	Fn2854(m, l1, 8413883, 8, C)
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
c:
	g = l0 + f
	goto d
a:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn702(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn798(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, w, c, h, x, i, y, d, z, j, k, A, B, l, n, o int32
	var p, C, q, r, e, D, s, t, E, u, f, F, G, v, H, I int32
	var J int32
	g = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	h = 1
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != h {
		goto d
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	j = 1
	k = c + 12
	m.StepsLeft = a - 1
	A = Fn2829(m, d, k, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		q = k
		goto b
	}
	l = d
	n = 9
	o = j
	p = 4
f:
	m.StepsLeft = a - 1
	Fn2807(m, n, o, 0, p, l)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	e = r + 16
	D = *(*int32)(unsafe.Add(b, uint32(r)+12))
	s = *(*int32)(unsafe.Add(b, _consts[73]))
	if s != 0 {
		goto g
	}
	t = 9004296
h:
	E = m.G0
	u = 16
	f = E - u
	m.G0 = f
	m.StepsLeft = a - 1
	F = Fn474(m, f+12, e, t)
	b = m.M
	a = m.StepsLeft
	m.G0 = f + u
	if F == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(b, _consts[74]))
	if v != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	I = Fn4620(m, e, D)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	*(*int32)(unsafe.Add(b, _consts[74])) = I
	goto c
d:
	i = 1
	m.StepsLeft = a - 1
	Fn2806(m, i, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		l = g
		n = h
		o = g
		p = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	q = d
	goto b
g:
	t = s
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	Fn5906(m, 0, 8, 8498992, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
j:
	m.StepsLeft = a - 1
	Fn4610(m, v)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[74])) = 0
	goto k
}
func Fn851(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, g, r, h, s, i, d, t, j, u, v, k, l, n, o int32
	var w, x, e, y, f, p int32
	var z float64
	q = m.G0
	c = q - 16
	m.G0 = c
	g = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != g {
		goto d
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t&254 == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	u = Fn2826(m, d, c+12, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto f
	}
	k = j
	l = d
	n = 9
	o = 22
g:
	m.StepsLeft = b - 1
	Fn2807(m, n, k, 0, o, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if y == 4 {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_abs(z)
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = x
	goto c
d:
	h = 1
	m.StepsLeft = b - 1
	Fn2806(m, h, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		i = 0
		k = i
		l = 0
		n = g
		o = i
		goto g
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = d
	goto c
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != -2147483648 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		p = f >> 31
		*(*int32)(unsafe.Add(a, uint32(l1))) = f ^ p - p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4746794007248502784
	goto a
}
func Fn866(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var N, i, r, O, s, P, t, n, Q, u, R, S, v, w, x, y int32
	var T, z, A, j int32
	var d, g, b, B, C, k, D, E, F, e, G, H, o, I, p, f float64
	var J, l, K, U, V, q float64
	var h, L int64
	N = m.G0
	i = N - 16
	m.G0 = i
	r = 1
	O = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if O != r {
		goto h
	}
	n = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if Q == 5 {
		z = n
		goto b
	}
	u = 1
	m.StepsLeft = a - 1
	R = Fn2825(m, n, i+8, u)
	c = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if R != 0 {
		goto i
	}
	v = u
	w = 9
	x = n
	y = 20
j:
	m.StepsLeft = a - 1
	Fn2807(m, w, v, 0, y, x)
	c = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
k:
	m.G0 = i + 16
	m.StepsLeft = a
	return
b:
	d = *(*float64)(unsafe.Add(c, uint32(z)))
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	A = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>52)) & 2047
	if uint32(A) <= 1023 {
		goto l
	}
	if uint32(A) <= 1048 {
		goto m
	}
	m.StepsLeft = a - 1
	V = Fn6074(m, d)
	c = m.M
	a = m.StepsLeft
	q = base.F64_add(V, float64(0.6931471805599453))
d:
	*(*float64)(unsafe.Add(c, uint32(l1))) = q
	goto k
i:
	z = i + 8
	goto b
h:
	s = 1
	m.StepsLeft = a - 1
	Fn2806(m, s, s)
	c = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		t = 0
		v = t
		w = r
		x = 0
		y = t
		goto j
	}
c:
	m.StepsLeft = a
	return
l:
	g = base.F64_add(d, float64(-1))
	b = base.F64_add(g, base.F64_sqrt(base.F64_add(base.F64_mul(g, g), base.F64_add(g, g))))
	B = float64(0)
	h = base.I64_reinterpret_f64(b)
	if h <= 4601133429810003967 {
		goto n
	}
	if uint64(h) <= 9218868437227405311 {
		goto e
	}
	l = b
a:
	q = l
	goto d
f:
	l = J
	goto a
g:
	o = base.F64_div(e, base.F64_add(e, float64(2)))
	I = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	p = base.F64_mul(o, o)
	f = base.F64_mul(p, p)
	J = base.F64_add(base.F64_mul(G, float64(0.6931471803691238)), base.F64_add(e, base.F64_sub(base.F64_add(base.F64_mul(o, base.F64_add(I, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(p, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), H), I)))
	goto f
e:
	C = float64(1)
	k = base.F64_add(b, C)
	L = base.I64_reinterpret_f64(k)
	j = base.I32_wrap_i64(int64(uint64(L)>>32)) + 614242
	if 1074790399 < uint32(j) {
		goto o
	}
	D = base.F64_sub(b, base.F64_add(k, float64(-1)))
p:
	if uint32(j) <= 1129316351 {
		goto q
	}
	E = float64(0)
r:
	F = base.F64_convert_i32_s(int32(uint32(j)>>20) - 1023)
	e = base.F64_add(base.F64_reinterpret_i64(L&4294967295|base.I64_extend_i32_u(j&1048575+1072079006)<<32), float64(-1))
	G = F
	H = base.F64_add(base.F64_mul(F, float64(1.9082149292705877e-10)), E)
	goto g
n:
	if 13830554455654793216 <= uint64(h) {
		goto s
	}
	if uint32(base.I32_wrap_i64(int64(uint64(h)>>31))) < 2034237440 {
		goto t
	}
	if 13822319959671308288 <= uint64(h) {
		goto e
	}
	e = b
	G = B
	H = B
	goto g
s:
	if base.F64_eq(b, float64(-1)) != 0 {
		J = math.Float64frombits(uint64(0xfff0000000000000))
		goto f
	}
	l = base.F64_div(base.F64_sub(b, b), float64(0))
	goto a
t:
	l = b
	goto a
o:
	D = base.F64_add(base.F64_sub(b, k), C)
	goto p
q:
	E = base.F64_div(D, k)
	goto r
m:
	K = float64(-1)
	m.StepsLeft = a - 1
	U = Fn6074(m, base.F64_add(base.F64_add(d, d), base.F64_div(K, base.F64_add(d, base.F64_sqrt(base.F64_add(base.F64_mul(d, d), K))))))
	c = m.M
	a = m.StepsLeft
	q = U
	goto d
}
func Fn867(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var Q, h, q, R, r, S, s, l, T, t, U, V, u, v, w, x int32
	var W, y, z, i int32
	var A, d, B, C, a, D, E, j, F, G, H, e, I, J, n, K float64
	var o, f, L, k, p, N float64
	var O, g, P int64
	Q = m.G0
	h = Q - 16
	m.G0 = h
	q = 1
	R = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if R != q {
		goto g
	}
	l = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if T == 5 {
		y = l
		goto b
	}
	t = 1
	m.StepsLeft = b - 1
	U = Fn2825(m, l, h+8, t)
	c = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U != 0 {
		goto h
	}
	u = t
	v = 9
	w = l
	x = 20
i:
	m.StepsLeft = b - 1
	Fn2807(m, v, u, 0, x, w)
	c = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
j:
	m.G0 = h + 16
	m.StepsLeft = b
	return
b:
	A = *(*float64)(unsafe.Add(c, uint32(y)))
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	d = base.F64_abs(A)
	O = base.I64_reinterpret_f64(A)
	z = base.I32_wrap_i64(int64(uint64(O)>>52)) & 2047
	if uint32(z) <= 1021 {
		goto k
	}
	C = base.F64_div(d, base.F64_sub(float64(1), d))
	a = base.F64_add(C, C)
l:
	D = float64(0)
	g = base.I64_reinterpret_f64(a)
	if g <= 4601133429810003967 {
		goto m
	}
	if uint64(g) <= 9218868437227405311 {
		goto d
	}
	k = a
a:
	p = base.F64_mul(k, float64(0.5))
n:
	if O < 0 {
		goto o
	}
	N = p
p:
	*(*float64)(unsafe.Add(c, uint32(l1))) = N
	goto j
h:
	y = h + 8
	goto b
g:
	r = 1
	m.StepsLeft = b - 1
	Fn2806(m, r, r)
	c = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		s = 0
		u = s
		v = q
		w = 0
		x = s
		goto i
	}
c:
	m.StepsLeft = b
	return
k:
	if uint32(z) < 991 {
		p = d
		goto n
	}
	B = base.F64_add(d, d)
	a = base.F64_add(B, base.F64_div(base.F64_mul(d, B), base.F64_sub(float64(1), d)))
	goto l
e:
	k = L
	goto a
f:
	n = base.F64_div(e, base.F64_add(e, float64(2)))
	K = base.F64_mul(e, base.F64_mul(e, float64(0.5)))
	o = base.F64_mul(n, n)
	f = base.F64_mul(o, o)
	L = base.F64_add(base.F64_mul(I, float64(0.6931471803691238)), base.F64_add(e, base.F64_sub(base.F64_add(base.F64_mul(n, base.F64_add(K, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(o, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), J), K)))
	goto e
d:
	E = float64(1)
	j = base.F64_add(a, E)
	P = base.I64_reinterpret_f64(j)
	i = base.I32_wrap_i64(int64(uint64(P)>>32)) + 614242
	if 1074790399 < uint32(i) {
		goto q
	}
	F = base.F64_sub(a, base.F64_add(j, float64(-1)))
r:
	if uint32(i) <= 1129316351 {
		goto s
	}
	G = float64(0)
t:
	H = base.F64_convert_i32_s(int32(uint32(i)>>20) - 1023)
	e = base.F64_add(base.F64_reinterpret_i64(P&4294967295|base.I64_extend_i32_u(i&1048575+1072079006)<<32), float64(-1))
	I = H
	J = base.F64_add(base.F64_mul(H, float64(1.9082149292705877e-10)), G)
	goto f
m:
	if 13830554455654793216 <= uint64(g) {
		goto u
	}
	if uint32(base.I32_wrap_i64(int64(uint64(g)>>31))) < 2034237440 {
		goto v
	}
	if 13822319959671308288 <= uint64(g) {
		goto d
	}
	e = a
	I = D
	J = D
	goto f
u:
	if base.F64_eq(a, float64(-1)) != 0 {
		L = math.Float64frombits(uint64(0xfff0000000000000))
		goto e
	}
	k = base.F64_div(base.F64_sub(a, a), float64(0))
	goto a
v:
	k = a
	goto a
q:
	F = base.F64_add(base.F64_sub(a, j), E)
	goto r
s:
	G = base.F64_div(F, j)
	goto t
o:
	N = base.F64_neg(p)
	goto p
}
func Fn886(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, d, k, w, l, x, g, y, n, o, z, A, p, q, r, s int32
	var B, C, f, e, c, D, t, h, i, j, E, u int32
	v = m.G0
	d = v - 16
	m.G0 = d
	k = 1
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if w != k {
		goto c
	}
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 4 {
		goto d
	}
	o = 1
	m.StepsLeft = a - 1
	z = Fn2822(m, g, d+12, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	p = o
	q = g
	r = 9
f:
	s = 0
	m.StepsLeft = a - 1
	Fn2807(m, r, p, s, s, q)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	if f != 0 {
		goto h
	}
	e = 1
i:
	m.StepsLeft = a - 1
	c = Fn4609(m, e&56+24)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	t = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*uint8)(unsafe.Add(b, uint32(e+c)+16)) = uint8(t)
	h = f
	i = e + 15
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = 1
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h&j)+uint32(_consts[75]))))
	*(*uint8)(unsafe.Add(b, uint32(i+c))) = uint8(E)
	u = int32(uint32(h) >> (uint(j) % 32))
	if u != 0 {
		h = u
		i = i - j
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	goto g
e:
	C = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = C
	goto b
c:
	l = 1
	m.StepsLeft = a - 1
	Fn2806(m, l, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		p = 0
		q = 0
		r = k
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = n
	f = n
	goto b
h:
	e = 32 - base.I32_clz(f)
	goto i
}
func Fn887(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, j, v, k, w, g, x, l, n, y, z, o, p, q, r int32
	var A, B, f, C, e, c, D, s, h, i, E, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	j = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != j {
		goto c
	}
	g = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 4 {
		goto d
	}
	n = 1
	m.StepsLeft = a - 1
	y = Fn2822(m, g, d+12, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	o = n
	p = g
	q = 9
f:
	r = 0
	m.StepsLeft = a - 1
	Fn2807(m, q, o, r, r, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	C = base.I32_div_u_s((34-base.I32_clz(f))&255, int32(3))
	if f != 0 {
		goto h
	}
	e = 1
i:
	m.StepsLeft = a - 1
	c = Fn4609(m, e&120+24)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	s = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*uint8)(unsafe.Add(b, uint32(e+c)+16)) = uint8(s)
	h = f
	i = e + 15
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h&7)+uint32(_consts[75]))))
	*(*uint8)(unsafe.Add(b, uint32(i+c))) = uint8(E)
	t = int32(uint32(h) >> 3)
	if t != 0 {
		h = t
		i = i - 1
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	goto g
e:
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = B
	goto b
c:
	k = 1
	m.StepsLeft = a - 1
	Fn2806(m, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		o = 0
		p = 0
		q = j
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	f = l
	goto b
h:
	e = C
	goto i
}
func Fn888(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, d, j, v, k, w, g, x, l, n, y, z, o, p, q, r int32
	var A, B, f, e, c, C, s, h, i, D, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	j = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != j {
		goto c
	}
	g = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 4 {
		goto d
	}
	n = 1
	m.StepsLeft = a - 1
	y = Fn2822(m, g, d+12, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	o = n
	p = g
	q = 9
f:
	r = 0
	m.StepsLeft = a - 1
	Fn2807(m, q, o, r, r, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	if f != 0 {
		goto h
	}
	e = 1
i:
	m.StepsLeft = a - 1
	c = Fn4609(m, e&8+24)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	s = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*uint8)(unsafe.Add(b, uint32(e+c+16))) = uint8(s)
	h = f
	i = e + 15
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h&15)+uint32(_consts[75]))))
	*(*uint8)(unsafe.Add(b, uint32(i+c))) = uint8(D)
	t = int32(uint32(h) >> 4)
	if t != 0 {
		h = t
		i = i - 1
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	goto g
e:
	B = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = B
	goto b
c:
	k = 1
	m.StepsLeft = a - 1
	Fn2806(m, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		o = 0
		p = 0
		q = j
		goto f
	}
a:
	m.StepsLeft = a
	return
d:
	l = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	f = l
	goto b
h:
	e = int32(uint32(35-base.I32_clz(f)) >> 2)
	goto i
}
func Fn992(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, J, r, K, s, t, L, N, c, u, e, O, P, Q, R, S int32
	var v, w, x, y, z, A, T, d, U, V, f, W, i, j, B, X int32
	var Y, k, l, C, Z, aa, n, o, ab, ac, ad, ae, D, g, E, F int32
	var G, af, p, H, ag, h, ah, I int32
	var ai int64
	q = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != q {
		goto g
	}
	t = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 10 {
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
	Fn2807(m, z, x, 0, A, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	d = Fn993(m, c, 1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if V == 0 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if W&4 != 0 {
		goto n
	}
	k = f
	l = f*24 - 16
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto c
	}
	C = k - 1
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+l))))
	if aa == 0 {
		k = C
		l = l - 24
		goto o
	}
	n = C
d:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == 1 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+27)))
	if ae == 0 {
		goto p
	}
e:
	D = 0
	m.StepsLeft = b - 1
	g = Fn995(m, d, D)
	a = m.M
	b = m.StepsLeft
	if g == D {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E&65280 == 0 {
		h = g
		goto f
	}
	if E&255 == 10 {
		goto r
	}
	p = g
s:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
	h = p
f:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ai
	I = ah
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
p:
	m.StepsLeft = b
	return
g:
	r = 1
	m.StepsLeft = b - 1
	Fn2806(m, r, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	c = N + 8
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(O) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn4449(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if R&64 != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = S - 1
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
c:
	n = f
	goto d
n:
	i = f
	j = f<<4 - 8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	B = i - 1
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+j))))
	if Y == 0 {
		i = B
		j = j - 16
		goto u
	}
	n = B
	goto d
q:
	I = 2
	goto t
r:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = F + 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if af == 0 {
		h = G
		goto f
	}
	p = G
	goto s
}
func Fn998(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, H, r, I, s, t, J, K, c, u, e, L, N, O, P, Q int32
	var v, w, x, y, z, A, R, d, S, T, B, g, U, l, h, V int32
	var W, n, i, X, Y, j, o, Z, aa, ab, ac, f, C, D, E, ad int32
	var p, F, ae, k, af, G int32
	var ag int64
	q = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != q {
		goto f
	}
	t = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 10 {
		goto g
	}
	c = t
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 7 {
		goto i
	}
	w = u
j:
	if w == 8 {
		goto a
	}
	x = 1
	y = c
	z = 9
	A = 6
k:
	m.StepsLeft = b - 1
	Fn2807(m, z, x, 0, A, y)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	d = Fn993(m, c, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if T == 0 {
		goto l
	}
	B = 0
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U&4 != 0 {
		goto m
	}
	n = 8
	i = B
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == g {
		j = g
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+n))))
	if Y != 0 {
		goto o
	}
	n = n + 24
	i = i + 1
	goto n
f:
	r = 1
	m.StepsLeft = b - 1
	Fn2806(m, r, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		s = 0
		x = s
		y = 0
		z = q
		A = s
		goto k
	}
c:
	m.StepsLeft = b
	return
g:
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	c = K + 8
	goto h
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(L) < 2 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn4449(m, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if P&64 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 7 {
		goto a
	}
	w = v
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aa == 1 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+27)))
	if ac == 0 {
		goto q
	}
d:
	m.StepsLeft = b - 1
	f = Fn995(m, d, 1)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if C&65280 == 0 {
		k = f
		goto e
	}
	if C&255 == 10 {
		goto s
	}
	p = f
t:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
	k = p
e:
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ag
	G = af
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
q:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = j
	goto p
m:
	l = 8
	h = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == g {
		j = g
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+l))))
	if W == 0 {
		l = l + 16
		h = h + 1
		goto v
	}
	j = h
	goto b
o:
	j = i
	goto b
r:
	G = 2
	goto u
s:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = D + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ad == 0 {
		k = E
		goto e
	}
	p = E
	goto t
}
func Fn1003(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, q, d, r, e, s, f, t, u, c, g, v, k, w int32
	var h, x int32
	var y, z, A, i int64
	var l, n, B float64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch o - 4 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	m.StepsLeft = b - 1
	t = Fn4392(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	if t < 0 {
		goto g
	}
	c = l2
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if k&65280 != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return
k:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(l, base.F64_convert_i32_s(s)) != 0 {
		goto l
	}
	f = l2
m:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	h = f
	i = A
	goto a
c:
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(n, B) != 0 {
		goto n
	}
	e = l2
o:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	h = e
	i = z
	goto a
p:
	n = base.F64_convert_i32_s(j)
	goto c
e:
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch r - 4 {
	case 0:
		goto k
	case 1:
		n = l
		goto c
	default:
		goto b
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch p - 4 {
	case 0:
	case 1:
		goto p
	default:
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < q {
		goto q
	}
	d = l2
r:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	h = d
	i = y
	goto a
q:
	d = l1
	goto r
n:
	e = l1
	goto o
l:
	f = l1
	goto m
f:
	m.StepsLeft = b
	return
g:
	c = l1
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	goto j
}
func Fn1005(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, q, d, r, e, s, f, t, u, c, g, v, k, w int32
	var h, x int32
	var y, z, A, i int64
	var l, n, B float64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch o - 4 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	m.StepsLeft = b - 1
	t = Fn4392(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto f
	}
	if t < 0 {
		goto g
	}
	c = l1
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if k&65280 != 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return
a:
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = b
	return
k:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(l, base.F64_convert_i32_s(s)) != 0 {
		goto l
	}
	f = l2
m:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	h = f
	i = A
	goto a
c:
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(n, B) != 0 {
		goto n
	}
	e = l2
o:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	h = e
	i = z
	goto a
p:
	n = base.F64_convert_i32_s(j)
	goto c
e:
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch r - 4 {
	case 0:
		goto k
	case 1:
		n = l
		goto c
	default:
		goto b
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch p - 4 {
	case 0:
	case 1:
		goto p
	default:
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j < q {
		goto q
	}
	d = l1
r:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	h = d
	i = y
	goto a
q:
	d = l2
	goto r
n:
	e = l1
	goto o
l:
	f = l1
	goto m
f:
	m.StepsLeft = b
	return
g:
	c = l2
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	goto j
}
func Fn1041(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, i, w, j, k, x, l, n, o, p, y, e, z, A, B int32
	var c, f, q, C, r, s, t, D, g, u, E, d, F int32
	var G int64
	h = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != h {
		goto b
	}
	k = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 7 {
		goto c
	}
	l = 6
	n = k
	o = 9
	p = 1
d:
	m.StepsLeft = b - 1
	Fn2807(m, o, p, 0, l, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = A
	f = B
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
b:
	i = 1
	m.StepsLeft = b - 1
	Fn2806(m, i, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		j = 0
		l = j
		n = 0
		o = h
		p = j
		goto d
	}
e:
	m.StepsLeft = b
	return
i:
	c = c + (z<<1&8 ^ 24)
	f = f - 1
	goto f
g:
	q = c + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if C == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r&65280 == 0 {
		d = c
		goto a
	}
	if r&255 == 10 {
		goto j
	}
	g = c
k:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
	d = g
a:
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l1))) = G
	goto h
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = s + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if D == 0 {
		d = t
		goto a
	}
	g = t
	goto k
}
func Fn1043(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, f, p, g, h, q, i, j, k, l, r, c, d, s, t int32
	var u, v, n, w, x, y int32
	e = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != e {
		goto d
	}
	h = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if q == 7 {
		goto e
	}
	i = 1
	j = 9
	k = h
	l = 6
f:
	m.StepsLeft = b - 1
	Fn2807(m, j, i, 0, l, k)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = b
	return
e:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto g
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s&4 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t != d {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if u != d {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if n&65280 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	m.StepsLeft = b
	return
d:
	f = 1
	m.StepsLeft = b - 1
	Fn2806(m, f, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		g = 0
		i = g
		j = e
		k = 0
		l = g
		goto f
	}
b:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	x = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto c
}
func Fn1104(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, v, c, w, l, x, n, y, z, o, A, B, p, e, q, r int32
	var f, g, h, i, j, C, s, D, t, k, E, F, u int32
	d = 0
	v = m.G0
	c = v - 128
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = d
	if w != 2 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y != 7 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	o = l0 - -64
	m.StepsLeft = a - 1
	A = Fn2832(m, o, c+80, c+60, 0, c+56)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	p = 2
	e = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if e != 0 {
		goto f
	}
	q = 9
g:
	if e != 0 {
		goto h
	}
	r = 12
i:
	f = o
	g = q
	h = p
	i = e
	j = r
b:
	m.StepsLeft = a - 1
	Fn2807(m, g, h, i, j, f)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
j:
	m.G0 = c + 128
	m.StepsLeft = a
	return
e:
	s = c + 60
	m.StepsLeft = a - 1
	Fn2833(m, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = c + 8
	base.MemoryCopy(m, t, c+80, int32(48))
	k = 0
	m.StepsLeft = a - 1
	E = Fn1102(m, z, t, s, k, k, k)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 1 {
		goto k
	}
	u = 2
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = u
	goto j
c:
	l = 2
	m.StepsLeft = a - 1
	Fn2806(m, l, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		n = 0
		f = n
		g = 1
		h = d
		i = d
		j = n
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	f = l0 + 48
	g = 9
	h = 1
	i = d
	j = 6
	goto b
f:
	q = p
	goto g
h:
	r = 0
	goto i
k:
	u = 3
	goto l
}
func Fn1105(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, v, c, w, k, x, l, y, z, n, A, B, o, e, p, q int32
	var f, g, h, i, j, C, r, D, s, t, E, F, u int32
	d = 0
	v = m.G0
	c = v - 128
	m.G0 = c
	w = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = d
	if w != 2 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y != 7 {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	n = l0 - -64
	m.StepsLeft = a - 1
	A = Fn2832(m, n, c+80, c+60, 0, c+56)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
	o = 2
	e = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if e != 0 {
		goto f
	}
	p = 9
g:
	if e != 0 {
		goto h
	}
	q = 12
i:
	f = n
	g = p
	h = o
	i = e
	j = q
b:
	m.StepsLeft = a - 1
	Fn2807(m, g, h, i, j, f)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
j:
	m.G0 = c + 128
	m.StepsLeft = a
	return
e:
	r = c + 60
	m.StepsLeft = a - 1
	Fn2833(m, r)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = c + 8
	base.MemoryCopy(m, s, c+80, int32(48))
	t = 0
	m.StepsLeft = a - 1
	E = Fn1102(m, z, s, r, t, t, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto k
	}
	u = 3
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = u
	goto j
c:
	k = 2
	m.StepsLeft = a - 1
	Fn2806(m, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		l = 0
		f = l
		g = 1
		h = d
		i = d
		j = l
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	f = l0 + 48
	g = 9
	h = 1
	i = d
	j = 6
	goto b
f:
	p = o
	goto g
h:
	q = 0
	goto i
k:
	u = 2
	goto l
}
func Fn1121(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, i, t, j, k, l, u, v, d, w, n, o, x, y int32
	var e, f, g, h, z, A, p, B, C, D, E, q, F, G, H int32
	var I, J int64
	_ = G
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 2 {
		goto e
	}
	k = l0 + 48
	l = 9
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u != 7 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 4 {
		goto g
	}
	o = 2
	m.StepsLeft = b - 1
	x = Fn2822(m, d, c+12, o)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto h
	}
	e = o
	f = d
	g = l
	h = 0
c:
	m.StepsLeft = b - 1
	Fn2807(m, g, e, 0, h, f)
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
	I = *(*int64)(unsafe.Add(a, uint32(v-16)))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	B = Fn1093(m, c, k, p, l1)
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
	q = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	m.StepsLeft = b - 1
	G = Fn4465(m, q, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = A
	goto d
e:
	i = 2
	m.StepsLeft = b - 1
	Fn2806(m, i, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		j = 0
		e = j
		f = 0
		g = 1
		h = j
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	e = 1
	f = k
	g = l
	h = 6
	goto c
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	p = n
	goto d
}
func Fn1124(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, N, q, O, r, s, P, t, u, v, w, Q, c, R, f, k int32
	var S, T, U, x, V, y, W, z, A, g, X, Y, d, Z, aa, ab int32
	var ac, ad, l, ae, af, B, h, e, ag, C, D, n, o, E, F, ah int32
	var ai, G, i, H, j, I, aj, J, ak, K, al, L, am int32
	p = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != p {
		goto g
	}
	s = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 7 {
		goto h
	}
	t = s
	u = 9
	v = 6
	w = 1
i:
	m.StepsLeft = b - 1
	Fn2807(m, u, w, 0, v, t)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if R != 1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S&4 != 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = y + (W|k)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == -1 {
		goto c
	}
	g = A + y
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if k == X {
		goto l
	}
m:
	z = g + 12
	goto k
g:
	q = 1
	m.StepsLeft = b - 1
	Fn2806(m, q, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		r = 0
		t = r
		u = p
		v = 0
		w = r
		goto i
	}
a:
	m.StepsLeft = b
	return
b:
	L = 0
	m.StepsLeft = b - 1
	Fn2776(m, L, 8408852, L)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn2845(m, f, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[76]))
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	l = Fn2913(m, ad, f, 8485304, 6, 1, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if af != 8 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	h = *(*int32)(unsafe.Add(a, uint32(B)+16))
	e = *(*int32)(unsafe.Add(a, _consts[77]))
	if h != e {
		goto o
	}
	J = B
p:
	m.StepsLeft = b - 1
	Fn1113(m, f-16, J)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b
	return
q:
	if d != 0 {
		goto r
	}
s:
	goto b
d:
	goto q
c:
	d = 0
	goto d
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(T) <= uint32(k) {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = U + 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if V != 0 {
		d = x
		goto d
	}
	goto c
l:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if Y == 0 {
		d = g
		goto d
	}
	goto m
r:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Z == 7 {
		goto n
	}
	goto s
f:
	K = 0
	m.StepsLeft = b - 1
	Fn2776(m, K, 8408852, K)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b
	return
o:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ag&1 != 0 {
		goto t
	}
	G = h
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(i == e)
	if i == e {
		j = H
		goto e
	}
	if i != 0 {
		G = i
		goto u
	}
	j = H
e:
	I = j
v:
	if I == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	J = aj
	goto p
t:
	C = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if C == 0 {
		goto w
	}
	D = C + 1
	n = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = D - 1
	E = 0
	F = base.B2i32(o != E)
	if o == E {
		j = F
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+284))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+n)))
	if ai != e {
		D = o
		n = n + 4
		goto x
	}
	j = F
	goto e
w:
	I = 0
	goto v
}
func Fn1143(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, c, u, h, v, d, w, x, i, y, z, e, A, j, k int32
	var B, C, D, f, l, E, F, G, H, n, o, p, q, r, s, I int32
	g = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 2 {
		goto e
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto f
	}
	i = 1
	m.StepsLeft = b - 1
	y = Fn2822(m, d, c+12, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		n = d
		o = i
		goto c
	}
g:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto h
	}
	k = 2
	m.StepsLeft = b - 1
	B = Fn2822(m, e, c+8, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		n = e
		o = k
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = D
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f < l {
		goto j
	}
	m.StepsLeft = b - 1
	F = Fn902(m, l, f, c+4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	s = 0
	m.StepsLeft = b - 1
	Fn2807(m, r, q, s, s, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
e:
	h = 2
	m.StepsLeft = b - 1
	Fn2806(m, h, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		p = g
		q = g
		r = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	p = n
	q = o
	r = 9
	goto d
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	f = j
	goto i
j:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8558410, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1173(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, d, x, f, y, z, A, l, B, n, o, e, C, D, E int32
	var g, p, F, h, i, q, G, j, H, r, s, t, I, k, u, J int32
	var K, L, N, v, O int32
	w = m.G0
	c = w - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x != 6 {
		goto e
	}
	n = l1
	o = d
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	g = n
g:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if p != 7 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn1170(m, K, L, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	if g != c+16 {
		goto i
	}
	v = g
j:
	m.StepsLeft = b - 1
	Fn4337(m, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
i:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	e = c + 16
	m.StepsLeft = b - 1
	C = Fn2830(m, e, c+12, 1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		g = e
		goto g
	}
	m.StepsLeft = b - 1
	Fn2808(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	v = e
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	if f&65280 != 0 {
		goto l
	}
	l = f
m:
	if l&255 != 6 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = c + 16
	o = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	l = A
	goto m
a:
	m.StepsLeft = b
	return
h:
	if p != 1 {
		goto n
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[78]))
	if i == h {
		k = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if G == 1 {
		t = q
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn4095(m, i)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch H - 1 {
	case 0:
		t = j
		goto d
	case 1:
		goto o
	default:
		k = h
	}
c:
	u = k
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	m.StepsLeft = b - 1
	Fn4553(m, 8458913, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn2808(m, 2, 7, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
d:
	I = *(*int32)(unsafe.Add(a, uint32(t)+8))
	k = I + 16
	goto c
o:
	r = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if r != 0 {
		goto q
	}
	s = 8456567
r:
	u = s
	goto p
q:
	s = r + 16
	goto r
}
func Fn1180(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, C, c, g, h, D, d, E, i, j, F, G, k, l, H, n int32
	var e, I, o, p, J, K, q, r, L, s, t, u, N, O, v, w int32
	var x, y, z, A, B, P int32
	f = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(g-3) <= 4294967293 {
		goto d
	}
	d = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if E == 6 {
		goto e
	}
	i = 1
	j = c + 12
	m.StepsLeft = a - 1
	F = Fn2829(m, d, j, i)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		w = d
		x = i
		goto b
	}
	k = j
f:
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	H = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if g == 1 {
		goto g
	}
	e = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if I == 6 {
		goto h
	}
	o = 2
	p = c + 8
	m.StepsLeft = a - 1
	J = Fn2829(m, e, p, o)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		w = e
		x = o
		goto b
	}
	q = p
i:
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	L = *(*int32)(unsafe.Add(b, uint32(r)+12))
	s = r + 16
	t = L
j:
	m.StepsLeft = a - 1
	u = Fn1179(m, l+16, H, s, t)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	O = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if O&64 != 0 {
		goto k
	}
	v = 262
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = v
m:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn2807(m, y, A, 0, B, z)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto m
d:
	h = 1
	m.StepsLeft = a - 1
	Fn2806(m, h, 2)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		y = h
		z = f
		A = f
		B = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	y = 9
	z = w
	A = x
	B = 4
	goto c
e:
	k = d
	goto f
g:
	n = 0
	s = n
	t = n
	goto j
h:
	q = e
	goto i
k:
	v = 6
	goto l
}
func Fn1181(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, v, c, h, i, w, d, x, y, j, z, A, k, e, B, l int32
	var n, C, D, o, p, q, r, s, t, u, E, F, f, G, H int32
	g = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	h = 1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = h
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto d
	}
	d = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = a - 1
	z = Fn2829(m, d, c+12, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	o = d
	p = j
	q = 4
f:
	r = q
	s = o
	t = 9
	u = p
g:
	m.StepsLeft = a - 1
	Fn2807(m, t, u, 0, r, s)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1182(m, l1, G, f)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
i:
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	f = F
	goto b
d:
	m.StepsLeft = a - 1
	Fn2806(m, 1, 2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		r = 0
		s = g
		t = h
		u = g
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	k = 1
	if i == k {
		f = k
		goto b
	}
	e = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if B == 4 {
		goto j
	}
	n = 2
	m.StepsLeft = a - 1
	C = Fn2822(m, e, c+8, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto i
	}
	o = e
	p = n
	q = 0
	goto f
e:
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = y
	goto c
j:
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	f = l
	goto b
}
func Fn1184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, p, f, q, r, s, h, t, i, j, e, u, v, w int32
	var g, x, k, y, z, A, l, B, C, D, n, E int32
	o = m.G0
	c = o - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 6 {
		goto b
	}
	i = l1
	j = d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	g = i
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if x == 4 {
		goto e
	}
	m.StepsLeft = b - 1
	y = Fn2823(m, l2, c+8, 2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = A
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1182(m, l0, B, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	if g != c+16 {
		goto i
	}
	n = g
j:
	m.StepsLeft = b - 1
	Fn4337(m, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	e = c + 16
	m.StepsLeft = b - 1
	u = Fn2830(m, e, c+12, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		g = e
		goto d
	}
	m.StepsLeft = b - 1
	Fn2808(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = e
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	if f&65280 != 0 {
		goto l
	}
	h = f
m:
	if h&255 != 6 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = c + 16
	j = t
	goto c
l:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	h = s
	goto m
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2808(m, 2, 0, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
e:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	l = k
	goto g
}
func Fn1196(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, G, c, H, o, I, e, J, K, p, L, N, f, O, q, r int32
	var P, Q, R, g, d, s, t, u, h, i, j, v, w, x, k, y int32
	var l, z, A, B, C, D, E, F, S int32
	n = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != 2 {
		goto f
	}
	e = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 6 {
		goto g
	}
	p = 1
	m.StepsLeft = b - 1
	L = Fn2829(m, e, c+12, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		A = e
		B = p
		goto b
	}
h:
	f = l0 - -64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O == 6 {
		goto i
	}
	r = 2
	m.StepsLeft = b - 1
	P = Fn2829(m, f, c+8, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		A = f
		B = r
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = R
j:
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(t) < uint32(d) {
		goto k
	}
	u = 16
	h = 0
	if d == h {
		l = h
		goto c
	}
	i = s + t - d + u
	j = g + u
	v = d
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w == x {
		goto m
	}
	l = w - x
c:
	if l != 0 {
		goto n
	}
	z = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2807(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
f:
	o = 2
	m.StepsLeft = b - 1
	Fn2806(m, o, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		C = 0
		D = n
		E = n
		F = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
b:
	C = 4
	D = A
	E = B
	F = 9
	goto e
g:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	g = q
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
m:
	k = 1
	y = v - k
	if y != 0 {
		i = i + k
		j = j + k
		v = y
		goto l
	}
	l = h
	goto c
n:
	z = 2
	goto o
}
func Fn1208(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, p, f, q, r, s, h, t, i, j, e, u, v, w int32
	var g, x, k, y, z, A, l, B, C, D, n, E int32
	o = m.G0
	c = o - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 6 {
		goto b
	}
	i = l1
	j = d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	g = i
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if x == 4 {
		goto e
	}
	m.StepsLeft = b - 1
	y = Fn2823(m, l2, c+8, 2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = A
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1207(m, l0, B, l, 1, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	if g != c+16 {
		goto i
	}
	n = g
j:
	m.StepsLeft = b - 1
	Fn4337(m, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	e = c + 16
	m.StepsLeft = b - 1
	u = Fn2830(m, e, c+12, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		g = e
		goto d
	}
	m.StepsLeft = b - 1
	Fn2808(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = e
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	if f&65280 != 0 {
		goto l
	}
	h = f
m:
	if h&255 != 6 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = c + 16
	j = t
	goto c
l:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	h = s
	goto m
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2808(m, 2, 0, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
e:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	l = k
	goto g
}
func Fn1223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, f, p, q, r, h, s, i, j, e, t, u, v int32
	var g, w, x, k, y, z, A, B, l, C int32
	n = m.G0
	c = n - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o != 6 {
		goto c
	}
	i = l1
	j = d
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	g = i
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if w != 7 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if y == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn1219(m, l0, k, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	if g != c+16 {
		goto h
	}
	l = g
i:
	m.StepsLeft = b - 1
	Fn4337(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return
j:
	e = c + 16
	m.StepsLeft = b - 1
	t = Fn2830(m, e, c+12, 1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		g = e
		goto e
	}
	m.StepsLeft = b - 1
	Fn2808(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = e
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	if f&65280 != 0 {
		goto k
	}
	h = f
l:
	if h&255 != 6 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = c + 16
	j = s
	goto d
k:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	h = r
	goto l
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2808(m, 2, 6, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	z = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	goto b
}
func Fn1246(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, u, e, v, h, w, f, x, i, j, y, z, k, l, n, A int32
	var o, B, C, d, D, c, E, F, G, p, H, I, J, K, q, r int32
	var s, t, L int32
	g = 0
	u = m.G0
	e = u - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != 2 {
		goto d
	}
	f = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	i = 1
	j = e + 12
	m.StepsLeft = a - 1
	y = Fn2829(m, f, j, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		k = j
		goto b
	}
	q = 9
	r = f
	s = 4
	t = i
f:
	m.StepsLeft = a - 1
	Fn2807(m, q, t, 0, s, r)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	h = 2
	m.StepsLeft = a - 1
	Fn2806(m, h, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		q = 1
		r = 0
		s = g
		t = g
		goto f
	}
a:
	m.StepsLeft = a
	return
b:
	l = l0 - -64
	n = *(*int32)(unsafe.Add(b, uint32(k)))
	A = *(*int32)(unsafe.Add(b, uint32(n)+12))
	m.StepsLeft = a - 1
	o = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C == 10 {
		goto g
	}
	c = l
h:
	m.StepsLeft = a - 1
	Fn4338(m, c)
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
	H = Fn4620(m, n+16, A)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32, int32, int32))(m, 3, H, p)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
e:
	k = f
	goto b
j:
	m.StepsLeft = a - 1
	F = Fn2903(m, d, o)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto c
	}
	p = d + 8
	goto i
g:
	d = *(*int32)(unsafe.Add(b, uint32(l)))
	D = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if D != 0 {
		goto j
	}
	c = d + 8
	goto h
}
func Fn1251(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, u, c, v, h, w, d, x, y, i, z, A, e, B, j, k int32
	var C, D, E, f, l, n, F, G, H, o, p, q, r, s, t, I int32
	g = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 2 {
		goto d
	}
	d = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	z = Fn2829(m, d, c+12, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		o = d
		p = i
		goto b
	}
f:
	e = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B == 6 {
		goto g
	}
	k = 2
	m.StepsLeft = b - 1
	C = Fn2829(m, e, c+8, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		o = e
		p = k
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = E
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = 16
	F = *(*int32)(unsafe.Add(a, uint32(l)+12))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	H = Fn897(m, l+n, F, f+n, G, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2807(m, t, s, 0, q, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
d:
	h = 2
	m.StepsLeft = b - 1
	Fn2806(m, h, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		q = 0
		r = g
		s = g
		t = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
b:
	q = 4
	r = o
	s = p
	t = 9
	goto c
e:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	f = j
	goto h
}
func Fn1256(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, z, c, n, e, A, f, B, o, p, C, D, q, E, d, F int32
	var r, s, G, H, t, g, I, u, v, w, h, i, j, k, J, x int32
	var K, y, L, N, O int32
	l = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	n = 1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(e) <= uint32(n) {
		goto e
	}
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if B == 6 {
		goto f
	}
	o = 1
	p = c + 12
	m.StepsLeft = a - 1
	C = Fn2829(m, f, p, o)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		v = o
		w = f
		goto b
	}
	q = p
g:
	E = *(*int32)(unsafe.Add(b, uint32(q)))
	d = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if F != 6 {
		goto h
	}
	t = d
i:
	g = e - 2
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if I&8 == 0 {
		goto j
	}
	if g != 0 {
		goto k
	}
	u = 2
l:
	h = 11
	i = u
	j = d
	k = 0
c:
	m.StepsLeft = a - 1
	Fn2807(m, h, i, 0, k, j)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
j:
	x = 16
	K = *(*int32)(unsafe.Add(b, uint32(t)))
	if g != 0 {
		goto m
	}
	y = 0
n:
	m.StepsLeft = a - 1
	L = Fn898(m, E+x, K+x, g, y, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != -3 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6207(m, 8562791)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn2806(m, 2, -1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		h = n
		i = l
		j = l
		k = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	h = 9
	i = v
	j = w
	k = 4
	goto c
f:
	q = f
	goto g
h:
	r = 2
	s = c + 8
	m.StepsLeft = a - 1
	G = Fn2829(m, d, s, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		v = r
		w = d
		goto b
	}
	t = s
	goto i
k:
	u = e
	goto l
m:
	y = l0 + 80
	goto n
}
func Fn1280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var f, n, h, g, o, e, p, b, i, c, j, k, l, q, u, v int32
	var r, w, s, t int32
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if f == 45 {
		goto d
	}
	n = 2147483647
	if f != 43 {
		h = l0
		g = n
		goto a
	}
	h = l0 + 1
	g = n
a:
	o = h - 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = o + 1
	p = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if p == 48 {
		o = e
		goto e
	}
	i = 0
	j = 0
	l = p
	b = i
	c = j
	k = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32((k-48)&255) <= 9 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
i:
	if 10 < b {
		goto b
	}
	if b == 10 {
		goto j
	}
	if uint32(c) <= uint32(g) {
		goto c
	}
b:
	r = 0
	m.StepsLeft = a - 1
	Fn5906(m, r, 2, 8490860, r)
	d = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto k
	}
	if f == 45 {
		goto l
	}
	s = 2147483647
m:
	m.StepsLeft = a
	return s
d:
	h = l0 + 1
	g = -2147483648
	goto a
g:
	q = 1
	u = int32(*(*uint8)(unsafe.Add(d, uint32(b+e+q))))
	i = b + q
	j = c*10 + k - 48
	l = u
	b = i
	c = j
	k = l
	goto f
h:
	*(*int32)(unsafe.Add(d, uint32(l1))) = b + e
	goto i
c:
	if f == 45 {
		goto n
	}
	t = c
o:
	m.StepsLeft = a
	return t
j:
	v = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	if base.B2i32(uint32(g) < uint32(c))|base.B2i32(50 < uint32(v)) != 0 {
		goto b
	}
	goto c
k:
	m.StepsLeft = a
	return 0
l:
	s = -2147483648
	goto m
n:
	t = 0 - c
	goto o
}
func Fn1305(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, p, i, q, j, e, f, g, r, c, k, s, l, t, u, d int32
	var n, v, o, w, x, y int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h != 0 {
		goto d
	}
e:
	y = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+16)) = uint8(y)
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4476(m, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l1 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4610(m, i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
g:
	j = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	e = j
	f = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(r) <= uint32(f) {
		goto i
	}
	c = *(*int32)(unsafe.Add(b, uint32(g+e)))
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if k&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	l = s - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(b, uint32(u+e+4)))
	n = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if n&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	o = v - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = o
	if o != 0 {
		goto c
	}
	if n&128 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	e = e + 8
	f = f + 1
	goto h
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn6156(m, i)
	b = m.M
	a = m.StepsLeft
	goto g
i:
	if l1 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4610(m, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	goto e
j:
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
k:
	m.StepsLeft = a - 1
	Fn6156(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
l:
	m.StepsLeft = a - 1
	Fn6156(m, g)
	b = m.M
	a = m.StepsLeft
	goto m
}
func Fn1363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var h, A, c, p, e, f, i, j, g, d, k, l, n, q, r, B int32
	var s, t, u, v, C, w, x, o, y, D, E, z int32
	h = 0
	A = m.G0
	c = A - 16
	p = l0
	e = h
	f = h
	i = h
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 18 {
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
			j = 0
			g = j
			d = p
			k = j
			l = j
			n = i
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g != 4 {
					q = 8
					r = l << (uint(q) % 32)
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
					B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					s = r | B
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
					t = k << (uint(q) % 32)
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
					u = int32(*(*int8)(unsafe.Add(a, uint32(d))))
					v = t | u
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
					C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
					if C != 0 {
						w = d + 1
					} else {
						w = l0
					}
					if g != 0 {
						x = u & 128
					} else {
						x = 0
					}
					g = g + 1
					d = w
					k = v
					l = s
					n = x | n
					continue
				}
				break
				break
			}
			o = e << 2
			y = *(*int32)(unsafe.Add(a, uint32(c+8+l3&1<<2)))
			*(*int32)(unsafe.Add(a, uint32(l1+o))) = y
			D = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
			*(*int32)(unsafe.Add(a, uint32(l2+o))) = y ^ D
			p = d
			e = e + 1
			f = k ^ l | f
			i = n
			continue
		}
		break
		break
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = 65536
	*(*int32)(unsafe.Add(a, uint32(l2))) = E ^ (z-(f&65535|int32(uint32(f)>>16)))&(l3<<15&(i<<9))&z
	m.StepsLeft = b
	return
}
func Fn1379(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, w, c, x, h, y, d, z, A, i, B, C, e, D, j, k int32
	var E, F, G, l, n, H, o, I, J, K, L, p, f, q, r, s int32
	var t, u, v, N int32
	g = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto e
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	i = 1
	m.StepsLeft = b - 1
	B = Fn2829(m, d, c+12, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		q = d
		r = i
		goto b
	}
g:
	e = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 6 {
		goto h
	}
	k = 2
	m.StepsLeft = b - 1
	E = Fn2829(m, e, c+8, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		q = e
		r = k
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = G
i:
	m.StepsLeft = b - 1
	n = Fn1375(m, l, 9205040)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if n == 0 {
		f = 2
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o == 0 {
		f = 3
		goto c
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
		goto j
	}
	p = 2
k:
	f = p
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2807(m, v, u, 0, s, t)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
e:
	h = 2
	m.StepsLeft = b - 1
	Fn2806(m, h, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		s = 0
		t = g
		u = g
		v = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	s = 4
	t = q
	u = r
	v = 9
	goto d
f:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	l = j
	goto i
j:
	p = 3
	goto k
}
func Fn1419(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, w, i, c, j, k, x, d, y, z, A, B, C, l int32
	var n, o, p, q, r, s, t, D, e, u, E, v, F, G, H int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto f
	}
	c = 0
	if f == c {
		e = c
		goto c
	}
	j = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if k != 9 {
		goto g
	}
	x = *(*int32)(unsafe.Add(b, _consts[81]))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if x != y {
		goto h
	}
i:
	B = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = B
c:
	m.StepsLeft = a - 1
	u = Fn1420(m, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(u)+80))
	m.StepsLeft = a - 1
	Fn4131(m, v)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, _consts[82]))
	if v != G {
		goto b
	}
	m.StepsLeft = a - 1
	Fn1417(m, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2807(m, q, r, 0, t, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
f:
	g = 1
	h = 0
	m.StepsLeft = a - 1
	Fn2806(m, h, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		i = 0
		q = g
		r = h
		s = i
		t = i
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	l = 1
	n = *(*int32)(unsafe.Add(b, _consts[76]))
	if n != 0 {
		goto j
	}
	o = 9
k:
	if n != 0 {
		goto l
	}
	p = 15
m:
	q = o
	r = l
	s = j
	t = p
	goto d
g:
	if k != 1 {
		goto e
	}
	e = c
	goto c
n:
	m.StepsLeft = a - 1
	Fn2809(m, 1, 8493292, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
h:
	z = *(*int32)(unsafe.Add(b, _consts[83]))
	A = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if z != A {
		goto n
	}
	goto i
j:
	o = l
	goto k
l:
	p = 0
	goto m
}
func Fn1439(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Q, e, q, R, r, S, k, T, s, t, U, V, W, c, X int32
	var u, v, g, Y, h, Z, i, aa, j, ab, l, d, w, x, y, z int32
	var n, A, B, C, o, D, E, ac, f, F, G, H, I, J, K, L int32
	var ad, N, O, ae, af, P, ag int32
	p = 0
	Q = m.G0
	e = Q - 16
	m.G0 = e
	q = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != q {
		goto f
	}
	k = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto g
	}
	t = 1
	m.StepsLeft = b - 1
	U = Fn2829(m, k, e+12, t)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = W
i:
	if c == 0 {
		goto j
	}
	u = 16
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = c + u
	if g&3 == 0 {
		d = g
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Y == 0 {
		goto k
	}
	h = c + 17
	if h&3 == 0 {
		d = h
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Z == 0 {
		f = h
		goto b
	}
	i = c + 18
	if i&3 == 0 {
		d = i
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aa == 0 {
		f = i
		goto b
	}
	j = c + 19
	if j&3 == 0 {
		d = j
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ab == 0 {
		f = j
		goto b
	}
	l = c + 20
	if l&3 != 0 {
		f = l
		goto b
	}
	d = l
a:
	w = d - 5
	x = d - 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	n = x + y
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = n
		goto l
	}
	C = z
	o = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ac != 0 {
		C = E
		o = o + D
		goto m
	}
	f = E
b:
	F = f - g
n:
	if v == F {
		N = v
		goto d
	}
	G = 1
	H = u
o:
	I = G
	J = 9
	K = k
	L = H
p:
	m.StepsLeft = b - 1
	Fn2807(m, J, I, 0, L, K)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	if N != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ag = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	goto e
f:
	r = 1
	m.StepsLeft = b - 1
	Fn2806(m, r, r)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		I = 0
		J = q
		K = p
		L = p
		goto p
	}
c:
	m.StepsLeft = b
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	c = s
	goto i
h:
	G = t
	H = 16
	goto o
j:
	X = *(*int32)(unsafe.Add(a, 12))
	N = X
	goto d
k:
	F = 0
	goto n
q:
	m.StepsLeft = b - 1
	O = Fn1438(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	af = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if af&64 != 0 {
		goto r
	}
	P = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	goto e
r:
	P = 6
	goto s
}
func Fn1445(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, Q, R, S, T, d, z, U, V, n, o, W, A, p, B int32
	var g, h, X, C, Y, Z, D, q, E, r, s, aa, F, ab, G, H int32
	var i, e, I, ac, ad, t, u, ae, J, v, K, j, k, af, L, ag int32
	var ah, N, w, O, x, y, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var P, as, l int32
	_, _, _, _ = T, U, ac, am
	f = m.G0
	c = f + -64
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f + -4
	m.StepsLeft = b - 1
	R = Fn2837(m, Q, 8523688, f+-16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != -1 {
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
	T = 11249224
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z == 0 {
		goto l
	}
	n = z
m:
	o = *(*int32)(unsafe.Add(a, _consts[84]))
	W = *(*int32)(unsafe.Add(a, _consts[85]))
	A = *(*int32)(unsafe.Add(a, uint32(o+(W|n)<<2)))
	if A == -1 {
		goto c
	}
	p = A + o
	B = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if B == d {
		r = p
		goto d
	}
	g = p
	h = B
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(X != n) != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C != Y {
		goto e
	}
	m.StepsLeft = b - 1
	Z = Fn6131(m, h+16, d+16, C)
	a = m.M
	b = m.StepsLeft
	if Z == 0 {
		r = g
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == -1 {
		goto c
	}
	q = D + o
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if E != d {
		g = q
		h = E
		goto n
	}
	r = q
d:
	s = r
o:
	if s == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, _consts[86]))
	if H != 0 {
		goto q
	}
	i = 11249224
r:
	if i != 11249224 {
		goto s
	}
t:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj + 16
	m.StepsLeft = b - 1
	Fn5906(m, 0, 8, 8482604, f+-48)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = 3
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto k
l:
	m.StepsLeft = b - 1
	U = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = V
	goto m
c:
	s = 0
	goto o
p:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 16
	F = 2
	m.StepsLeft = b - 1
	Fn5906(m, 0, F, 8482564, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	l = F
	goto b
f:
	al = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	am = Fn2408(m, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	ap = Fn2406(m, ao, G)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != -1 {
		l = 3
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ar + 16
	P = 2
	m.StepsLeft = b - 1
	Fn5906(m, 0, P, 8442132, f+-32)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = P
	goto b
q:
	i = H
	goto r
s:
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I == 0 {
		goto u
	}
	t = I
v:
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	J = *(*int32)(unsafe.Add(a, uint32(u+(ae|t)<<2)))
	if J == -1 {
		goto g
	}
	v = J + u
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K == e {
		x = v
		goto h
	}
	j = v
	k = K
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(af != t) != 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L != ag {
		goto i
	}
	m.StepsLeft = b - 1
	ah = Fn6131(m, k+16, e+16, L)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		x = j
		goto h
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N == -1 {
		goto g
	}
	w = N + u
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if O != e {
		j = w
		k = O
		goto w
	}
	x = w
h:
	y = x
x:
	if y == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if ai != G {
		goto f
	}
	goto t
u:
	m.StepsLeft = b - 1
	ac = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = ad
	goto v
g:
	y = 0
	goto x
}
func Fn1452(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, h, c, n, f, o, p, q, r, s, t, i, u, e, v int32
	var w, x, y, j, z, A, k, B, g int32
	var C int64
	l = m.G0
	d = l - 32
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(f)
	C = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	o = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = o
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	q = Fn4113(m, p, c, d+16, f, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	e = -1
	if q == e {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if j != 7 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn1453(m, z, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
f:
	m.StepsLeft = b - 1
	Fn4337(m, d+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = k
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 16
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8568319, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = e
	goto c
e:
	if j != 0 {
		k = e
		goto f
	}
	g = e
	goto c
}
func Fn1495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, h, i, c, o, t, u, v, N, w, x, O, y, P, Q, R int32
	var S, d, T, j, U, k, V, z, l, W, p, e, A, B, C, D int32
	var q, E, F, G, r, H, I, X, f, s, n, J, K, Y, g int32
	L = m.G0
	h = L - 16
	m.G0 = h
	i = -1
	if l2 != 4097 {
		g = i
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		g = i
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if t != 0 {
		goto e
	}
	u = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(c+u)))
	if uint32(o) < uint32(v) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = v
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if K == 0 {
		g = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, K)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	g = i
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
e:
	u = 76
	goto f
g:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t != 0 {
		goto h
	}
	y = o
i:
	P = *(*int32)(unsafe.Add(a, uint32(N+y<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1496(m, c, P, Q&1, h+12)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = S + 1
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d&3 == 0 {
		e = d
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if T == 0 {
		goto j
	}
	j = d + 1
	if j&3 == 0 {
		e = j
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if U == 0 {
		f = j
		goto c
	}
	k = d + 2
	if k&3 == 0 {
		e = k
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if V == 0 {
		f = k
		goto c
	}
	z = 3
	l = d + z
	if l&z == 0 {
		e = l
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if W == 0 {
		f = l
		goto c
	}
	p = d + 4
	if p&3 != 0 {
		f = p
		goto c
	}
	e = p
b:
	A = e - 5
	B = e - 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 4
	D = A + C
	q = B + C
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = q
		goto k
	}
	G = D
	r = q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 1
	I = G + H
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if X != 0 {
		G = I
		r = r + H
		goto l
	}
	f = I
c:
	s = f - d
m:
	if 4095 <= uint32(s) {
		goto n
	}
	n = s
o:
	if n != 0 {
		goto p
	}
q:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[89]))) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(n+l1))) = uint8(J)
	g = 4097
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if w != 0 {
		goto r
	}
	x = c + 48
s:
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	y = O
	goto i
r:
	x = w + o<<2
	goto s
d:
	m.StepsLeft = b
	return 0
j:
	s = 0
	goto m
n:
	n = 4095
	goto o
p:
	base.MemoryCopy(m, l1, d, n)
	goto q
}
func Fn1504(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, N, d, r, O, s, P, k, t, u, Q, R, S, T, l, c int32
	var U, g, V, h, W, i, X, j, Y, n, e, v, w, x, y, o int32
	var z, A, B, p, C, D, Z, f, E, F, G, H, I, J, aa, ab int32
	var K, L, ac int32
	q = 0
	N = m.G0
	d = N - 32
	m.G0 = d
	r = 1
	O = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if O != r {
		goto e
	}
	k = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t != 6 {
		goto f
	}
	T = *(*int32)(unsafe.Add(b, uint32(k)))
	l = T
g:
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = l
	c = l
h:
	if c == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = c + 16
	if g&3 == 0 {
		e = g
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if V == 0 {
		goto j
	}
	h = c + 17
	if h&3 == 0 {
		e = h
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if W == 0 {
		f = h
		goto b
	}
	i = c + 18
	if i&3 == 0 {
		e = i
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if X == 0 {
		f = i
		goto b
	}
	j = c + 19
	if j&3 == 0 {
		e = j
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Y == 0 {
		f = j
		goto b
	}
	n = c + 20
	if n&3 != 0 {
		f = n
		goto b
	}
	e = n
a:
	v = e - 5
	w = e - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 4
	y = v + x
	o = w + x
	z = *(*int32)(unsafe.Add(b, uint32(o)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = o
		goto k
	}
	B = y
	p = o
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 1
	D = B + C
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if Z != 0 {
		B = D
		p = p + C
		goto l
	}
	f = D
b:
	E = f - g
m:
	if U == E {
		goto n
	}
	F = 1
o:
	G = 9
	H = k
	I = F
	J = 17
p:
	m.StepsLeft = a - 1
	Fn2807(m, G, I, 0, J, H)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
q:
	m.G0 = d + 32
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = L
	m.StepsLeft = a - 1
	Fn1503(m, l0, l1, l2, d+8)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	goto q
n:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = c
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if ab&64 != 0 {
		goto r
	}
	K = 262
s:
	L = K
	goto d
i:
	L = 1
	goto d
e:
	s = 1
	m.StepsLeft = a - 1
	Fn2806(m, s, s)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		G = r
		H = q
		I = q
		J = 0
		goto p
	}
c:
	m.StepsLeft = a
	return
f:
	u = 1
	if t == u {
		l = 0
		goto g
	}
	m.StepsLeft = a - 1
	Q = Fn2829(m, k, d+28, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q == 0 {
		F = u
		goto o
	}
	S = *(*int32)(unsafe.Add(b, uint32(d)+28))
	c = S
	goto h
j:
	E = 0
	goto m
r:
	K = 6
	goto s
}
func Fn1562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, c, u, v, w, i, x, y, z, A, j, d, B, g, C int32
	var D, k, l, n, o, e, E, F, G, p, f, H, h, I, J, q int32
	var r, K int32
	if uint32(l2) <= uint32(l1) {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if t != 91 {
		goto e
	}
	o = l1 + 1
	m.StepsLeft = a - 1
	e = Fn1557(m, l0, o, l2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(F)+16)) = o
	if uint32(l2) <= uint32(e) {
		q = l2
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if G != 58 {
		goto g
	}
	p = e + 1
	f = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) < uint32(l2) {
		goto i
	}
	h = l2
j:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(I)+40)) = p
	J = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(J)+44)) = h
	q = h
f:
	r = q
k:
	m.StepsLeft = a
	return r
d:
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(s)+20)) = l2
	m.StepsLeft = a
	return l2
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn1552(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
e:
	c = l1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(c) {
		goto m
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch w - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto n
	default:
	}
	m.StepsLeft = a - 1
	y = Fn1566(m, l0, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	if uint32(l2) <= uint32(c) {
		k = l2
		goto o
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if A != 58 {
		goto p
	}
	j = c + 1
	d = j
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l2) {
		goto r
	}
	g = l2
s:
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(C)+40)) = j
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(D)+44)) = g
	k = g
o:
	l = k
t:
	n = l
u:
	m.StepsLeft = a
	return n
m:
	m.StepsLeft = a - 1
	u = Fn1566(m, l0, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		n = l2
		goto u
	}
	goto c
a:
	m.StepsLeft = a
	return 0
n:
	m.StepsLeft = a - 1
	i = Fn1558(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto l
	}
	goto b
p:
	l = c
	goto t
v:
	d = d + 1
	goto q
r:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((B-48)&255) <= 9 {
		goto v
	}
	g = d
	goto s
g:
	r = e
	goto k
w:
	f = f + 1
	goto h
i:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if uint32((H-48)&255) <= 9 {
		goto w
	}
	h = f
	goto j
}
func Fn1570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, n, b, e, o, p, q, r, s, f, t, j, u, v, g, k int32
	var w, h, x, l, y, d int32
	var z, A int64
	i = 0
	n = m.G0
	b = n - 144
	m.G0 = b
	if base.B2i32(l1 == i)|base.B2i32(l2 == i) != 0 {
		d = 2
		goto a
	}
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[90]))
	if o == e {
		f = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[91]))
	if p == 0 {
		f = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[92]))
	if q == 0 {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[93]))
	if r == 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[94]))
	f = base.B2i32(s != 0)
b:
	if f != 1 {
		goto e
	}
	if uint32(l2) <= uint32(l1) {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t|32 != 118 {
		goto c
	}
	d = 1
a:
	m.G0 = b + 144
	m.StepsLeft = c
	return d
e:
	d = 10
	goto a
c:
	j = b + 96
	base.MemoryFill(m, j, int32(0), int32(44))
	u = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(u)
	v = 12079
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(v)
	g = l2 - l1
	if 39 < uint32(g) {
		d = 1
		goto a
	}
	k = j | 3
	if g != 0 {
		goto f
	}
g:
	w = 93
	*(*uint16)(unsafe.Add(a, uint32(g+k))) = uint16(w)
	m.StepsLeft = c - 1
	h = Fn1555(m, b+12, b+96, g+b+100)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if h != 0 {
		d = h
		goto a
	}
	if l0 != 0 {
		goto h
	}
i:
	m.StepsLeft = c - 1
	Fn1556(m, b+12)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	d = h
	goto a
f:
	base.MemoryCopy(m, k, l1, g)
	goto g
d:
	m.StepsLeft = c
	return 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	goto i
}
func Fn1573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, d, e, s, t, u, v, w, f, k, x, y, z, i, l int32
	var j, g, A, n, B, o, C, D, E, F, p, G, H, I, q, c int32
	h = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	if base.B2i32(l0 == h)|base.B2i32(base.B2i32(l1 == h) == base.B2i32(l2 != h)) != 0 {
		c = 2
		goto a
	}
	e = 0
	s = *(*int32)(unsafe.Add(a, _consts[90]))
	if s == e {
		f = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[91]))
	if t == 0 {
		f = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[92]))
	if u == 0 {
		f = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[93]))
	if v == 0 {
		f = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[94]))
	f = base.B2i32(w != 0)
b:
	if f != 1 {
		goto g
	}
	if l1 == 0 {
		goto d
	}
	if l0 == 0 {
		goto h
	}
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x != 0 {
		i = k
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y != 0 {
		i = k
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = base.B2i32(z != 0)
e:
	l = i
i:
	if l == 0 {
		goto j
	}
	j = 0
	if base.B2i32(l1 == j)|base.B2i32(l2 == j) == j {
		goto k
	}
l:
	n = 0
m:
	if n != 0 {
		goto d
	}
	c = 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
g:
	c = 10
	goto a
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if B != 1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if o == C {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, 9206484, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	if l1 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if F == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	H = Fn1514(m, l0+40, d+8)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if H != 0 {
		goto q
	}
	q = 3
r:
	c = q
	goto a
h:
	l = 0
	goto i
j:
	c = 13
	goto a
k:
	g = l1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(g) {
		n = 1
		goto m
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((A-48)&255) < 10 {
		g = g + 1
		goto s
	}
	goto l
c:
	m.StepsLeft = b
	return 0
n:
	c = 0
	goto a
o:
	m.StepsLeft = b - 1
	p = Fn1533(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if p != 0 {
		c = p
		goto a
	}
	goto p
q:
	q = 0
	goto r
}
func Fn1590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, Z, c, x, d, n, aa, K, o, y, p, ab, L, q, z int32
	var r, ac, A, s, B, t, ad, N, O, e, f, j, ae, u, C, af int32
	var P, Q, R, S, D, T, E, g, h, v, U, ag, V, W, w, k int32
	var ah, X, ai, i, l, aj, Y, ak, al, F, G, H int32
	I = 1
	m.StepsLeft = b - 1
	J = Fn1579(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if c == 0 {
		H = I
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if x == 0 {
		H = I
		goto d
	}
	d = x - c
	n = 0
	if base.B2i32(c&3 == n)|base.B2i32(d == n) == n {
		goto h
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
		goto i
	}
	T = e
	E = f
j:
	if E == 0 {
		goto e
	}
	g = T
	h = E
a:
	v = g
	U = h
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 58 == ag {
		goto l
	}
	V = 1
	W = U - V
	if W != 0 {
		v = v + V
		U = W
		goto k
	}
e:
	w = 0
m:
	if w|base.B2i32(x == c) == 0 {
		goto n
	}
	if w == 0 {
		goto f
	}
	i = w - c
	if i <= 0 {
		goto f
	}
	m.StepsLeft = b - 1
	l = Fn4609(m, i&2147483640+24)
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
		goto o
	}
p:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(i+Y))) = uint8(ak)
	F = l
	G = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	H = G
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = H
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aa == 58 {
		goto q
	}
	K = 1
	o = d - K
	y = 0
	p = c + K
	if base.B2i32(p&3 == y)|base.B2i32(o == y) != 0 {
		e = p
		f = o
		j = base.B2i32(o != y)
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
	z = 0
	r = c + L
	if base.B2i32(r&3 == z)|base.B2i32(q == z) != 0 {
		e = r
		f = q
		j = base.B2i32(q != z)
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ac == 58 {
		g = r
		h = q
		goto a
	}
	A = 3
	s = d - A
	B = 0
	t = c + A
	if base.B2i32(t&A == B)|base.B2i32(s == B) != 0 {
		e = t
		f = s
		j = base.B2i32(s != B)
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
q:
	g = c
	h = d
	goto a
i:
	u = e
	C = f
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	P = af ^ 976894522
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		g = u
		h = C
		goto a
	}
	R = 4
	S = u + R
	D = C - R
	if 3 < uint32(D) {
		u = S
		C = D
		goto r
	}
	T = S
	E = D
	goto j
l:
	w = v
	goto m
n:
	m.StepsLeft = b - 1
	k = Fn4609(m, d&-8+24)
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
		goto s
	}
t:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(d+X))) = uint8(ai)
	F = k
	G = 262
	goto g
s:
	base.MemoryCopy(m, X, c, d)
	goto t
f:
	al = *(*int32)(unsafe.Add(a, _consts[79]))
	F = al
	G = 6
	goto g
o:
	base.MemoryCopy(m, Y, c, i)
	goto p
}
func Fn1618(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var l, b, d, u, e, v, w, f, g, h, x, n, o int32
	var i, y, p, q, j, z, r, k, s, t int64
	if base.B2i32(l0 == 0) == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return o
b:
	if l0 < 0 {
		goto e
	}
f:
	w = 0
	*(*uint8)(unsafe.Add(c, uint32(l1+e))) = uint8(w)
	if uint32(l2) < uint32(b) {
		goto g
	}
	f = b
h:
	k = r
	g = l - f
	h = l1 + f - 1
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		o = e
		goto a
	}
	s = 10
	t = base.I64_div_u_s(k, s)
	x = int32(*(*uint8)(unsafe.Add(c, uint32(base.I32_wrap_i64(k-t*s))+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(c, uint32(h))) = uint8(x)
	n = 1
	k = t
	g = g + n
	h = h - n
	goto i
d:
	u = 48
	*(*uint8)(unsafe.Add(c, uint32(l1))) = uint8(u)
	o = 1
	goto a
j:
	p = l0 >> 63
	q = l0 ^ p - p
	if uint32(b) <= uint32(l2) {
		goto k
	}
	j = q
	d = l2
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == d {
		goto m
	}
	z = base.I64_div_u_s(j, int64(10))
	j = z
	d = d + 1
	goto l
c:
	l = base.I32_wrap_i64(int64(uint64(l0) >> 63))
	i = l0
	b = l
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto j
	}
	y = base.I64_div_s(i, int64(10))
	i = y
	b = b + 1
	goto n
k:
	r = q
	e = b
	goto b
m:
	r = j
	e = l2
	goto b
e:
	v = 45
	*(*uint8)(unsafe.Add(c, uint32(l1))) = uint8(v)
	goto f
g:
	f = l2
	goto h
}
func Fn1674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var k, d, c, e, l, n, f, o, p, h, q, g, i, r, s, t int32
	var u, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = k
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(d) {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(c) <= 127 {
		goto e
	}
	if c&-128 == 63360 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(q) < uint32(g+i) {
		goto a
	}
	if g != 0 {
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s + t
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = u + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	d = j
	goto c
j:
	m.StepsLeft = b
	return 15
d:
	m.StepsLeft = b
	return 0
a:
	goto j
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(n+e))) = uint8(c)
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(p+f))) = uint8(c)
	goto b
g:
	m.StepsLeft = b
	return 1
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, r+i, h, g)
	goto i
}
func Fn1681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, u, e, f, v, d, g, h, q, r, s int32
	var t, w, i, j, x, y, c int32
	b = l3
	if uint32(b) <= 127 {
		goto d
	}
	n = 255
	if b == 58853 {
		c = n
		goto a
	}
	if b == 8364 {
		goto e
	}
	if 65510 < uint32(b) {
		d = 65535
		goto b
	}
	if uint32(b) <= 40891 {
		goto f
	}
	if uint32(b) < 57344 {
		d = 65535
		goto b
	}
	if b == 65510 {
		d = 65535
		goto b
	}
	e = 11083792
	f = -114688
c:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(f+(e+b<<1)))))
	d = v
b:
	g = d & 65535
	if g == 65535 {
		c = n
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(h+2) {
		c = 254
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + q
	r = 65535
	s = 190
	t = base.I32_div_u_s(g&r, s)
	w = t - 127
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(w)
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + q
	j = g - t*s
	if uint32(j&r) <= 62 {
		goto g
	}
	y = j + 65
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(y)
h:
	c = 2
a:
	return base.I32_extend8_s(c)
d:
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + k
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(b)
	c = k
	goto a
e:
	o = 1
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + o
	u = 128
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(u)
	c = o
	goto a
f:
	if uint32(b-164) < 942 {
		goto i
	}
	if uint32(b) <= 7742 {
		d = 65535
		goto b
	}
	e = 11017488
	f = -15486
	goto c
i:
	e = 11015600
	f = -328
	goto c
g:
	x = j | 64
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(x)
	goto h
}
func Fn1698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, e, l, f, n, o, p, q, v, r, s, t, c int32
	var d, u, g int32
	if uint32(l3) <= 128 {
		t = l3
		goto b
	}
	if uint32(l3-65377) <= 62 {
		goto d
	}
	h = 1
	if l3 == 165 {
		goto e
	}
	if l3 != 8722 {
		goto f
	}
	i = 65293
g:
	m.StepsLeft = b - 1
	j = Fn1632(m, i)
	a = m.M
	b = m.StepsLeft
	if 8835 < uint32(j) {
		goto h
	}
	k = j
i:
	e = k & 65535
	if e == 65535 {
		goto j
	}
	l = 2
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+l) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	n = e & 65535
	if uint32(n) < 5828 {
		goto l
	}
	o = 193
m:
	p = 188
	q = base.I32_div_u_s(n, p)
	v = o + q
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	r = e - q*p
	if uint32(r&65535) < 63 {
		goto n
	}
	s = 65
o:
	c = l
	d = s + r
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(d)
	g = c
c:
	m.StepsLeft = b
	return base.I32_extend8_s(g)
b:
	c = 1
	d = t
	goto a
d:
	t = l3 - -64
	goto b
e:
	c = h
	d = 92
	goto a
f:
	if l3 != 8254 {
		i = l3
		goto g
	}
	c = h
	d = 126
	goto a
h:
	k = -1
	goto i
j:
	g = 255
	goto c
k:
	g = 254
	goto c
l:
	o = 129
	goto m
n:
	s = 64
	goto o
}
func Fn1764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, o, j, c, d, e, f, k, l, n, g, h, p, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = j + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	d = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = base.I32_extend8_s(d)
	if 0 <= e {
		goto e
	}
	if uint32((e+1)&255) < 130 {
		b = 2097151
		goto a
	}
	if l2 != c {
		f = c
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
	b = 3145727
a:
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	n = l - 65
	if 189 < uint32(n) {
		goto c
	}
	g = k&255*190 + n - 24510
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	if 23749 < uint32(g) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	if h != 2097151 {
		b = h
		goto a
	}
c:
	if base.I32_extend8_s(l) < 0 {
		b = 2097151
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p - 1
	return 2097151
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = o
	k = i
	goto b
e:
	return d
}
func Fn1822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, e, l, n, o, p, q, r, s, t, f, g, h, u, i int32
	var v, j, w, c int32
	d = 0
	k = m.G0
	e = k - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	if l2&4 != 0 {
		goto d
	}
	if uint32(l1) < 4 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q|32 != 120 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r|32 != 110 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 45 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t != 45 {
		goto b
	}
	c = d
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
b:
	f = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = base.B2i32(uint32(l0+l1<<2) <= uint32(f))
	if uint32(l0+l1<<2) <= uint32(f) {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f + 4
	if h == 46 {
		c = g
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn1809(m, h)
	a = m.M
	b = m.StepsLeft
	i = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if i != 0 {
		goto f
	}
	j = 2
g:
	switch j&255 - 1 {
	case 0:
		goto h
	default:
		c = g
		goto a
	case 4:
		goto c
	}
d:
	if 5 <= uint32(l1) {
		goto i
	}
	if l1 == 0 {
		goto b
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 45 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2-4)))
	if p == 45 {
		c = d
		goto a
	}
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 45 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n != 45 {
		goto j
	}
	c = d
	goto a
c:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = w
	goto e
h:
	if l2&32 != 0 {
		c = g
		goto a
	}
	goto c
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[97]))))
	j = v
	goto g
}
func Fn1839(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, d, c int32
	if uint32(l0-160) <= 2096991 {
		goto a
	}
	b = 255
	d = int32(*(*uint8)(unsafe.Add(e, uint32(l0&b)+uint32(_consts[98]))))
	c = base.B2i32(d != b)
b:
	return c
a:
	a = 2
	if base.B2i32(l0&2095104 == 55296)|base.B2i32(1114111 < uint32(l0))|(base.B2i32(uint32(l0-64976) < 32)|base.B2i32(uint32(l0-65534) < uint32(a)))|(base.B2i32(uint32(l0-131070) < uint32(a))|base.B2i32(uint32(l0-196606) < uint32(a))|(base.B2i32(uint32(l0-262142) < uint32(a))|base.B2i32(uint32(l0-327678) < uint32(a))))|(base.B2i32(uint32(l0-393214) < uint32(a))|base.B2i32(uint32(l0-458750) < uint32(a))|(base.B2i32(uint32(l0-524286) < uint32(a))|base.B2i32(uint32(l0-589822) < uint32(a)))|(base.B2i32(uint32(l0-655358) < uint32(a))|base.B2i32(uint32(l0-720894) < uint32(a))|(base.B2i32(uint32(l0-786430) < uint32(a))|base.B2i32(uint32(l0-851966) < uint32(a)))))|(base.B2i32(uint32(l0-917502) < uint32(a))|base.B2i32(uint32(l0-983038) < uint32(a))|(base.B2i32(uint32(l0-1048574) < uint32(a))|base.B2i32(uint32(l0-1114110) < uint32(a)))) != 0 {
		c = 0
		goto b
	}
	return 1
}
func Fn1903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, r, g, s, t, u, h, v, w, x, e int32
	var i, y, z, j, k, l, A, f, B, C, D, E, F, G, H, I int32
	var J int32
	_ = v
	n = m.G0
	c = n - 32
	m.G0 = c
	if l5 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if t&16 != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = u
e:
	m.StepsLeft = b - 1
	v = Fn2846(m, l1, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = x
f:
	i = *(*int32)(unsafe.Add(a, uint32(e-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l3 != 0 {
		goto g
	}
	j = 0
h:
	k = c + 16
	if l6 != 0 {
		goto i
	}
	l = 0
j:
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	f = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2+16, y, j, l, l4^1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	G = Fn1904(m, l6, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e-4))) = f
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if o == 0 {
		e = d
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 16
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8429888, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	h = g
	goto e
g:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	j = z
	goto h
i:
	l = k
	goto j
k:
	if l4 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	D = Fn1904(m, l6, c+16)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4337(m, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
m:
	m.StepsLeft = b - 1
	Fn4337(m, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2013(m *base.Module, l0 int32, l1 int32) {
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
	if h != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	j = Fn4430(m)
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
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	d = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto g
	}
	e = e + 4
	goto e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	n = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = n
	f = *(*int32)(unsafe.Add(b, uint32(d)))
	if 0 <= f {
		goto h
	}
	m.StepsLeft = a - 1
	Fn2852(m, c, 8392762, 3, base.F64_convert_i32_u(f))
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d)+28)))
	m.StepsLeft = a - 1
	Fn2851(m, c, 8439950, 6, r&1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	u = int32(*(*uint16)(unsafe.Add(b, uint32(d)+26)))
	m.StepsLeft = a - 1
	Fn2855(m, c, 8469330, 8, t, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	Fn2849(m, c, 8423074, 7, w)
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
	B = Fn4459(m, y, z, A, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	d = D
	goto f
h:
	m.StepsLeft = a - 1
	Fn2849(m, c, 8392762, 3, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2014(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, c, g, u, h, v, e, w, i, j, x, y, k, l, n int32
	var o, z, p, A, q, B, r, C, D, E, s, d, F int32
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	g = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != g {
		goto d
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	i = 1
	j = c + 12
	m.StepsLeft = a - 1
	x = Fn2829(m, e, j, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		p = j
		goto c
	}
	k = e
	l = 9
	n = i
	o = 4
f:
	m.StepsLeft = a - 1
	Fn2807(m, l, n, 0, o, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	A = int32(*(*uint8)(unsafe.Add(b, _consts[99])))
	if A == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(p)))
	C = *(*int32)(unsafe.Add(b, uint32(r)+12))
	if 4096 <= uint32(C) {
		goto h
	}
	E = m.G0
	s = 16
	d = E - s
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d))) = r + s
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8501366, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.G0 = d + 16
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
d:
	h = 1
	m.StepsLeft = a - 1
	Fn2806(m, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		k = f
		l = g
		n = f
		o = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	p = e
	goto c
g:
	q = 0
	m.StepsLeft = a - 1
	Fn5906(m, q, 2, 8507578, q)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = 4096
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8417109, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
}
func Fn2065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, k, d, q, r, f, s, t, e, u, v, l, n int32
	var w, x, g, y, o, p, z int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = h + l3
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(i) < uint32(j) {
		goto d
	}
	k = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = k << 1
	if uint32(d) <= uint32(i) {
		k = d
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 1 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn4611(m, c, d&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t & -513
	g = f
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = g
	p = y
f:
	if l3 != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + l3
	m.StepsLeft = b
	return
d:
	o = c
	p = h
	goto f
a:
	m.StepsLeft = b - 1
	e = Fn4609(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = v + 1
	if l != 0 {
		goto i
	}
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 != 0 {
		g = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x - 1
	g = e
	goto c
b:
	m.StepsLeft = b
	return
i:
	n = 16
	base.MemoryCopy(m, e+n, c+n, l)
	goto j
g:
	base.MemoryCopy(m, o+p+16, l2, l3)
	goto h
}
func Fn2066(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, h, i, b, j, f, s, t, e, u, v, d, w, x, k, l int32
	var y, z, g, n, o, p, q int32
	r = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = h + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) < uint32(j) {
		goto d
	}
	f = j << 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != 1 {
		goto a
	}
	m.StepsLeft = c - 1
	e = Fn4611(m, b, f&-8+24)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v & -513
	g = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = g
	p = n + 1
	q = n
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*uint8)(unsafe.Add(a, uint32(o+q)+16)) = uint8(r)
	m.StepsLeft = c
	return
d:
	o = b
	p = i
	q = h
	goto e
a:
	m.StepsLeft = c - 1
	d = Fn4609(m, f&-8+24)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = x + 1
	if k != 0 {
		goto f
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&64 != 0 {
		g = d
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z - 1
	g = d
	goto c
b:
	m.StepsLeft = c
	return
f:
	l = 16
	base.MemoryCopy(m, d+l, b+l, k)
	goto g
}
func Fn2072(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, t, c, u, k, v, f, l, w, n, o, x, y, p, q, z int32
	var g, h, i, j, A, r, B, C, s, D, E, d, F, G, H, I int32
	var J, K int32
	e = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != 2 {
		goto e
	}
	f = l0 + 48
	l = 6
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == l {
		goto f
	}
	n = 1
	o = c + 12
	m.StepsLeft = a - 1
	x = Fn2829(m, f, o, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		p = o
		goto b
	}
	g = f
	h = 4
	i = n
	j = 9
c:
	m.StepsLeft = a - 1
	Fn2807(m, j, i, 0, h, g)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	r = *(*int32)(unsafe.Add(b, uint32(p)))
	B = *(*int32)(unsafe.Add(b, uint32(r)+12))
	C = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	s = Fn2070(m, C, c+8)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	d = Fn2064(m, r+16, B, s, E, -1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, s)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	I = Fn2229(m, d+16, H)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = I
	goto d
e:
	k = 2
	m.StepsLeft = a - 1
	Fn2806(m, k, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		g = e
		h = e
		i = e
		j = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	q = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if z == 7 {
		goto g
	}
	g = q
	h = l
	i = 2
	j = 9
	goto c
f:
	p = f
	goto b
}
func Fn2129(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, f, s, g, t, h, i, j, u, k, l, n, o, v, d int32
	var w, x, y, z, e, A, B, C, D, p, E, q, F, G int32
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != f {
		goto d
	}
	i = l0 + 48
	j = 9
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == j {
		goto e
	}
	k = 1
	l = j
	n = i
	o = 14
f:
	m.StepsLeft = a - 1
	Fn2807(m, l, k, 0, o, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	d = Fn2121(m, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	y = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	if e == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	if A != 845 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	Fn2893(m, B, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2856(m, l1, 8454426, 12, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	p = d + 8
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d)+17)))
	if E != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn2856(m, l1, 8418981, 7, p)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	g = 1
	m.StepsLeft = a - 1
	Fn2806(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = 0
		k = h
		l = f
		n = 0
		o = h
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn2809(m, 1, 8397493, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	F = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(q))) = F + 1
	goto i
}
func Fn2144(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, L, e, v, N, w, O, g, P, x, y, Q, R, S, c, z int32
	var T, h, U, i, V, j, W, k, X, l, d, A, B, C, D, n int32
	var E, F, G, o, H, I, Y, f, J, p, q, r, s, Z, aa, t int32
	var ab, ac, K int32
	u = 0
	L = m.G0
	e = L - 16
	m.G0 = e
	v = 1
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N != v {
		goto g
	}
	g = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if P == 6 {
		goto h
	}
	y = 1
	m.StepsLeft = a - 1
	Q = Fn2829(m, g, e+12, y)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = S
j:
	if c == 0 {
		goto d
	}
	z = 16
	T = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = c + z
	if h&3 == 0 {
		d = h
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if U == 0 {
		goto k
	}
	i = c + 17
	if i&3 == 0 {
		d = i
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if V == 0 {
		f = i
		goto b
	}
	j = c + 18
	if j&3 == 0 {
		d = j
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if W == 0 {
		f = j
		goto b
	}
	k = c + 19
	if k&3 == 0 {
		d = k
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
		f = k
		goto b
	}
	l = c + 20
	if l&3 != 0 {
		f = l
		goto b
	}
	d = l
a:
	A = d - 5
	B = d - 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4
	D = A + C
	n = B + C
	E = *(*int32)(unsafe.Add(b, uint32(n)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = n
		goto l
	}
	G = D
	o = n
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if Y != 0 {
		G = I
		o = o + H
		goto m
	}
	f = I
b:
	J = f - h
n:
	if T == J {
		goto d
	}
	p = 1
	q = 9
	r = g
	s = z
e:
	m.StepsLeft = a - 1
	Fn2807(m, q, p, 0, s, r)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
f:
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	aa = *(*int32)(unsafe.Add(b, _consts[100]))
	m.StepsLeft = a - 1
	t = m.T0[aa].(func(*base.Module, int32) int32)(m, c)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if t != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto f
g:
	w = 1
	m.StepsLeft = a - 1
	Fn2806(m, w, w)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		p = 0
		q = v
		r = u
		s = u
		goto e
	}
c:
	m.StepsLeft = a
	return
h:
	x = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = x
	c = x
	goto j
i:
	p = y
	q = 9
	r = g
	s = 16
	goto e
k:
	J = 0
	goto n
o:
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	ac = *(*int32)(unsafe.Add(b, uint32(t)+4))
	if ac&64 != 0 {
		goto p
	}
	K = 262
q:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = K
	goto f
p:
	K = 6
	goto q
}
func Fn2154(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, b int32
	var e, g, f int64
	d = 0
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(d)
	e = 0
	*(*int64)(unsafe.Add(a, _consts[102])) = e
	base.MemoryFill(m, int32(11247404), d, int32(260))
	*(*int32)(unsafe.Add(a, _consts[103])) = d
	*(*int64)(unsafe.Add(a, _consts[104])) = e
	*(*int64)(unsafe.Add(a, _consts[105])) = e
	base.MemoryFill(m, int32(11247672), d, int32(48))
	*(*int32)(unsafe.Add(a, _consts[106])) = d
	*(*int64)(unsafe.Add(a, _consts[107])) = e
	*(*int64)(unsafe.Add(a, _consts[108])) = e
	g = -1
	*(*int64)(unsafe.Add(a, _consts[109])) = g
	*(*int32)(unsafe.Add(a, _consts[110])) = -1
	*(*int64)(unsafe.Add(a, _consts[111])) = g
	m.StepsLeft = c - 1
	Fn4429(m, 11247348, 1, 847, d)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		m.StepsLeft = c
		return 0
	}
	b = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = b
	f = 0
	*(*int64)(unsafe.Add(a, _consts[113])) = f
	*(*int32)(unsafe.Add(a, _consts[82])) = b
	*(*int64)(unsafe.Add(a, _consts[114])) = f
	*(*int32)(unsafe.Add(a, _consts[115])) = b
	*(*int64)(unsafe.Add(a, _consts[116])) = f
	*(*int32)(unsafe.Add(a, _consts[117])) = b
	*(*int32)(unsafe.Add(a, _consts[118])) = b
	*(*int64)(unsafe.Add(a, _consts[119])) = f
	*(*int32)(unsafe.Add(a, _consts[120])) = b
	m.StepsLeft = c
	return b
}
func Fn2158(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, j, y, k, z, l, f, A, B, n, C, D, o, p, q int32
	var r, E, s, g, h, t, F, i, G, d, H, e, I, u, v, w int32
	var J, K, L, N, O int32
	_ = N
	x = m.G0
	c = x - 16
	m.G0 = c
	j = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != j {
		goto f
	}
	f = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto g
	}
	n = 1
	m.StepsLeft = b - 1
	C = Fn2829(m, f, c+12, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	o = n
	p = f
	q = 9
	r = 4
h:
	m.StepsLeft = b - 1
	Fn2807(m, q, o, 0, r, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	s = 11252760
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	if g == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto k
	}
l:
	s = g + 32
	goto i
f:
	k = 1
	m.StepsLeft = b - 1
	Fn2806(m, k, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		l = 0
		o = l
		p = 0
		q = j
		r = l
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	goto c
m:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn179(m, G, i, 512)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if u&65280 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&15 != 8 {
		goto n
	}
	w = 0
o:
	if w == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4341(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L != 11 {
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn4107(m, l1, i)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
e:
	goto m
j:
	i = 0
	goto e
k:
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t|base.B2i32(F != 1) != 0 {
		i = t
		goto e
	}
	goto l
n:
	w = v & 128
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
	goto d
}
func Fn2162(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, c, q, N, r, O, k, P, s, t, Q, R, u, v, w, x int32
	var S, T, l, y, z, U, V, W, h, X, i, Y, A, j, Z, n int32
	var d, B, C, D, E, o, F, G, H, p, I, J, aa, f, e, g int32
	var ab, K, ac int32
	_ = U
	L = m.G0
	c = L - 48
	m.G0 = c
	q = 1
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N != q {
		goto e
	}
	k = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if P == 4 {
		goto f
	}
	t = 1
	m.StepsLeft = a - 1
	Q = Fn2822(m, k, c+44, t)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto g
	}
	u = t
	v = k
	w = 9
h:
	x = 0
	m.StepsLeft = a - 1
	Fn2807(m, w, u, x, x, v)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	m.G0 = c + 48
	m.StepsLeft = a
	return
d:
	y = 16711935
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = base.I32_rotr(l, int32(24))&y | base.I32_rotr(l&y, int32(8))
	z = 40
	m.StepsLeft = a - 1
	U = Fn6025(m, 1, c+z, c, z)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c&3 == 0 {
		d = c
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if W == 0 {
		goto j
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if X == 0 {
		f = h
		goto c
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if Y == 0 {
		f = i
		goto c
	}
	A = 3
	j = c + A
	if j&A == 0 {
		d = j
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Z == 0 {
		f = j
		goto c
	}
	n = c + 4
	if n&3 != 0 {
		f = n
		goto c
	}
	d = n
b:
	B = d - 5
	C = d - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 4
	E = B + D
	o = C + D
	F = *(*int32)(unsafe.Add(b, uint32(o)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = o
		goto k
	}
	H = E
	p = o
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	J = H + I
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aa != 0 {
		H = J
		p = p + I
		goto l
	}
	f = J
c:
	e = f - c
m:
	m.StepsLeft = a - 1
	g = Fn4609(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	K = g + 16
	if e != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	ac = 0
	*(*uint8)(unsafe.Add(b, uint32(e+K))) = uint8(ac)
	goto i
g:
	T = *(*int32)(unsafe.Add(b, uint32(c)+44))
	l = T
	goto d
e:
	r = 1
	m.StepsLeft = a - 1
	Fn2806(m, r, r)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		u = 0
		v = 0
		w = q
		goto h
	}
a:
	m.StepsLeft = a
	return
f:
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = s
	l = s
	goto d
j:
	e = 0
	goto m
n:
	base.MemoryCopy(m, K, c, e)
	goto o
}
func Fn2168(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var K, f, n, L, o, N, h, O, p, q, P, Q, r, s, t, u int32
	var R, S, g, T, U, d, v, w, x, V, b, W, y, X, Y, Z int32
	var z, i int32
	var e, A, j, B, k, C, D, E, F, G, H, I, J, l int64
	K = m.G0
	f = K - 16
	m.G0 = f
	n = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != n {
		goto e
	}
	h = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 4 {
		goto f
	}
	q = 1
	m.StepsLeft = c - 1
	P = Fn2822(m, h, f+12, q)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto g
	}
	r = q
	s = h
	t = 9
h:
	u = 0
	m.StepsLeft = c - 1
	Fn2807(m, t, r, u, u, s)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = c
	return
c:
	if g < 0 {
		goto i
	}
	U = m.G0
	d = U - 16
	m.G0 = d
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	w = 1000000
	x = base.I32_div_u_s(g, w)
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(x)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = (g - x*w) * 1000
	e = 0
	V = m.G0
	b = V - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(v)
	W = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 999999999 < uint32(y) {
		i = 28
		goto j
	}
	A = *(*int64)(unsafe.Add(a, uint32(d)))
	if A < 0 {
		l = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	m.StepsLeft = c - 1
	Fn5971(m, b, A, b+20)
	a = m.M
	c = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = 0
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	k = j - B&1
	if X|base.B2i32(k^B != j)|base.B2i32(k < j) != 0 {
		l = -1
		goto d
	}
	C = -1
	D = *(*int64)(unsafe.Add(a, uint32(b)))
	E = D + base.I64_extend_i32_u(y)
	F = 0
	G = base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(D))) + k
	H = F - G&1
	if H < F {
		goto k
	}
	I = E
l:
	if H^G != 0 {
		goto m
	}
	J = I
n:
	l = J
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	m.StepsLeft = c - 1
	Y = Fn5989(m, b - -64, b+24, 1, b+60)
	a = m.M
	c = m.StepsLeft
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (Y|Z)&65535 != 0 {
		goto o
	}
	z = 0
p:
	i = z
j:
	m.G0 = b + 112
	if i != 0 {
		goto q
	}
r:
	m.G0 = d + 16
	goto b
g:
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = S
	goto c
e:
	o = 1
	m.StepsLeft = c - 1
	Fn2806(m, o, o)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		r = 0
		s = 0
		t = n
		goto h
	}
a:
	m.StepsLeft = c
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	g = p
	goto c
i:
	m.StepsLeft = c - 1
	Fn2810(m, 1, 8555421, 0)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	I = C
	goto l
m:
	J = C
	goto n
o:
	z = 58
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[8])) = i
	goto r
}
func Fn2188(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, f, u, g, v, h, e, w, i, j, x, y, k, l, n int32
	var o, z, A, p, B, C, q, D, d, r, E, s, F int32
	t = m.G0
	c = t - 16
	m.G0 = c
	f = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != f {
		goto d
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	x = Fn2829(m, e, c+12, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	k = j
	l = e
	n = 9
	o = 4
g:
	m.StepsLeft = b - 1
	Fn2807(m, n, k, 0, o, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	B = Fn131(m, p, c+8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	s = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto b
	}
	if r&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = A
	goto c
d:
	g = 1
	m.StepsLeft = b - 1
	Fn2806(m, g, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		h = 0
		k = h
		l = 0
		n = f
		o = h
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	p = i
	goto c
h:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn2220(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, i, l, x, y, p, z, e, q, j, r, n, A, g, B, s int32
	var C, o, D, E, f, d, t, k, u, h, c, F, G, H, I, J int32
	var K, v, L int32
	_ = H
	w = m.G0
	i = w - 16
	m.G0 = i
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = 0
	if l1 != 0 {
		goto e
	}
	l = 11248348
f:
	m.StepsLeft = a - 1
	Fn4479(m, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	p = Fn4620(m, l0+16, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = p
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 8558091
	j = i + 12
	if e != 0 {
		n = e
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(j)))
	if r != 0 {
		n = r
		goto d
	}
	f = 0
c:
	if f != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4610(m, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.G0 = i + 16
	m.StepsLeft = a
	return
e:
	l = 11248212
	goto f
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	A = Fn6151(m, n, q)
	b = m.M
	a = m.StepsLeft
	g = A + n
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	C = Fn6139(m, g, q)
	b = m.M
	a = m.StepsLeft
	o = C + g
	D = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if D != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
	f = g
	goto c
h:
	s = 0
	*(*int32)(unsafe.Add(b, uint32(j))) = s
	f = s
	goto c
i:
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(E)
	*(*int32)(unsafe.Add(b, uint32(j))) = o + 1
	f = g
	goto c
g:
	d = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = d + f
	k = int32(*(*int8)(unsafe.Add(b, uint32(t))))
	if k != 0 {
		goto k
	}
	h = 0
	if d == h {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn4614(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 644245094401
	if d != 0 {
		goto l
	}
m:
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(d+c+16))) = uint8(G)
	m.StepsLeft = a - 1
	H = Fn4463(m, l, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if J&64 != 0 {
		e = h
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)))
	v = K - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	if v != 0 {
		e = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	e = h
	goto b
k:
	if uint32(k-65) < 26 {
		goto n
	}
	u = k
o:
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(u)
	d = d + 1
	goto j
n:
	u = k | 32
	goto o
l:
	base.MemoryCopy(m, c+16, f, d)
	goto m
}
func Fn2242(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, e, l, T, U, V, c, A, W, X, n, o, Y, B, p, C int32
	var f, g, Z, D, aa, ab, E, q, F, r, s, G, ac, ad, ae, af int32
	var ag, d, H, ah, ai, t, u, aj, I, v, J, h, i, ak, K, al int32
	var am, L, w, N, x, y, O, an, ao, j, z, ap, P, aq, ar, as int32
	var at, Q, au, av, R, k int32
	_, _, _, _ = V, W, ag, ah
	S = m.G0
	e = S - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l0
	l = -1
	m.StepsLeft = b - 1
	T = Fn2230(m, 1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T|base.B2i32(l0 == 0) != 0 {
		k = l
		goto b
	}
	V = 11248488
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A == 0 {
		goto k
	}
	n = A
l:
	o = *(*int32)(unsafe.Add(a, _consts[122]))
	Y = *(*int32)(unsafe.Add(a, _consts[123]))
	B = *(*int32)(unsafe.Add(a, uint32(o+(Y|n)<<2)))
	if B == -1 {
		goto c
	}
	p = B + o
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if C == c {
		r = p
		goto d
	}
	f = p
	g = C
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(Z != n) != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D != aa {
		goto e
	}
	m.StepsLeft = b - 1
	ab = Fn6131(m, g+16, c+16, D)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		r = f
		goto d
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E == -1 {
		goto c
	}
	q = E + o
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F != c {
		f = q
		g = F
		goto m
	}
	r = q
d:
	s = r
n:
	if s != 0 {
		goto o
	}
p:
	ag = 11248532
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H == 0 {
		goto q
	}
	t = H
r:
	u = *(*int32)(unsafe.Add(a, _consts[124]))
	aj = *(*int32)(unsafe.Add(a, _consts[125]))
	I = *(*int32)(unsafe.Add(a, uint32(u+(aj|t)<<2)))
	if I == -1 {
		goto f
	}
	v = I + u
	J = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if J == d {
		x = v
		goto g
	}
	h = v
	i = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ak != t) != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if K != al {
		goto h
	}
	m.StepsLeft = b - 1
	am = Fn6131(m, i+16, d+16, K)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		x = h
		goto g
	}
h:
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L == -1 {
		goto f
	}
	w = L + u
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if N != d {
		h = w
		i = N
		goto s
	}
	x = w
g:
	y = x
t:
	if y == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	an = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(O)+16))
	j = ao
	z = an << 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto i
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if ap != 0 {
		goto v
	}
j:
	Q = 16
	j = j + Q
	z = z - Q
	goto u
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	W = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = X
	goto l
c:
	s = 0
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, G+16, ac)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		k = l
		goto b
	}
	goto p
i:
	m.StepsLeft = b - 1
	au = Fn60(m, 11248408, e+12)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = au
	*(*int32)(unsafe.Add(a, _consts[126])) = R
	k = 0
	goto b
q:
	m.StepsLeft = b - 1
	ah = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = ai
	goto r
f:
	y = 0
	goto t
v:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, P+16, aq)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		k = l
		goto b
	}
	goto j
	goto j
}
func Fn2250(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, o, p, q, c, h, f, r, i, s, t, u, g int32
	var j, v, w, x int32
	var e int64
	_ = s
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[126]))
	if o == 0 {
		goto e
	}
	q = m.G0
	c = q - 48
	m.G0 = c
	h = -1
	f = *(*int32)(unsafe.Add(a, _consts[126]))
	if f == 0 {
		g = h
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if r&16 == 0 {
		g = h
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	i = c + 12
	m.StepsLeft = b - 1
	s = Fn2232(m, f, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2233(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
c:
	m.G0 = c + 48
	if g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn5906(m, 8463276, 8, 8480522, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	j = *(*int32)(unsafe.Add(a, _consts[126]))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 16
	m.StepsLeft = b - 1
	Fn5906(m, 8463276, 8, 8561608, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, at, n, au, o, av, L, p, aw, t, f, N, O, P, Q, u int32
	var R, S, T, v, U, V, ax, h, W, i, e, d, ay, q, az, r int32
	var aA, X, s, aB, w, g, Y, Z, aa, ab, x, ac, ad, ae, y, af int32
	var ag, aC, j, ah, z, A, aD, ai, aj, B, k, C, l, D, ak, aE int32
	var aF, E, al, am, an, F, G, aG, aH, aI, ao, H, aJ, ap, I, aK int32
	var aq, ar, J, aL, as, K int32
	var aM int64
	c = *(*int32)(unsafe.Add(b, _consts[127]))
	if c == 0 {
		goto i
	}
	if c&3 == 0 {
		f = c
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if at == 0 {
		goto j
	}
	n = c + 1
	if n&3 == 0 {
		f = n
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if au == 0 {
		h = n
		goto b
	}
	o = c + 2
	if o&3 == 0 {
		f = o
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if av == 0 {
		h = o
		goto b
	}
	L = 3
	p = c + L
	if p&L == 0 {
		f = p
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aw == 0 {
		h = p
		goto b
	}
	t = c + 4
	if t&3 != 0 {
		h = t
		goto b
	}
	f = t
a:
	N = f - 5
	O = f - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 4
	Q = N + P
	u = O + P
	R = *(*int32)(unsafe.Add(b, uint32(u)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = u
		goto k
	}
	T = Q
	v = u
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 1
	V = T + U
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if ax != 0 {
		T = V
		v = v + U
		goto l
	}
	h = V
b:
	W = h - c
m:
	i = c
	e = W
n:
	d = *(*int32)(unsafe.Add(b, _consts[128]))
	if d == 0 {
		goto o
	}
	if d&3 == 0 {
		g = d
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if ay == 0 {
		goto p
	}
	q = d + 1
	if q&3 == 0 {
		g = q
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if az == 0 {
		j = q
		goto d
	}
	r = d + 2
	if r&3 == 0 {
		g = r
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if aA == 0 {
		j = r
		goto d
	}
	X = 3
	s = d + X
	if s&X == 0 {
		g = s
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aB == 0 {
		j = s
		goto d
	}
	w = d + 4
	if w&3 != 0 {
		j = w
		goto d
	}
	g = w
c:
	Y = g - 5
	Z = g - 4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 4
	ab = Y + aa
	x = Z + aa
	ac = *(*int32)(unsafe.Add(b, uint32(x)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = x
		goto q
	}
	ae = ab
	y = x
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = 1
	ag = ae + af
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if aC != 0 {
		ae = ag
		y = y + af
		goto r
	}
	j = ag
d:
	ah = j - d
s:
	z = d
	A = ah
t:
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aD == 0 {
		goto f
	}
	ai = 8556009
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aj != 0 {
		goto u
	}
	an = ai
v:
	F = an
	G = 0
g:
	m.StepsLeft = a - 1
	aG = Fn6049(m, G)
	b = m.M
	a = m.StepsLeft
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	m.StepsLeft = a - 1
	aI = Fn6049(m, aH)
	b = m.M
	a = m.StepsLeft
	if aG-aI != 0 {
		goto f
	}
	ao = l0 + e + A
	*(*int32)(unsafe.Add(b, uint32(l1))) = ao + 10
	m.StepsLeft = a - 1
	H = Fn4609(m, ao+11)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto h
	}
	ap = H + l0
	if e != 0 {
		goto w
	}
x:
	I = ap + e
	aK = int32(*(*uint16)(unsafe.Add(b, _consts[129])))
	*(*uint16)(unsafe.Add(b, uint32(I)+8)) = uint16(aK)
	aM = *(*int64)(unsafe.Add(b, _consts[130]))
	*(*int64)(unsafe.Add(b, uint32(I))) = aM
	aq = A + 1
	if aq == 0 {
		K = H
		goto e
	}
	base.MemoryCopy(m, I+10, z, aq)
	m.StepsLeft = a
	return H
i:
	i = 8463569
	e = 9
	goto n
j:
	W = 0
	goto m
o:
	z = 8551439
	A = 5
	goto t
p:
	ah = 0
	goto s
e:
	m.StepsLeft = a
	return K
f:
	ar = l0 + e
	*(*int32)(unsafe.Add(b, uint32(l1))) = ar
	m.StepsLeft = a - 1
	J = Fn4609(m, ar+1)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto h
	}
	as = e + 1
	if as == 0 {
		K = J
		goto e
	}
	base.MemoryCopy(m, l0+J, i, as)
	K = J
	goto e
u:
	B = i + 1
	k = ai
	C = 4
	l = aj
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	ak = 0
	if base.B2i32(D == ak)|base.B2i32(C == ak) != 0 {
		F = k
		G = l
		goto g
	}
	if l != D {
		goto z
	}
A:
	E = 1
	al = k + E
	am = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if am != 0 {
		B = B + E
		k = al
		C = C - E
		l = am
		goto y
	}
	an = al
	goto v
z:
	m.StepsLeft = a - 1
	aE = Fn6049(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aF = Fn6049(m, D)
	b = m.M
	a = m.StepsLeft
	if aE != aF {
		F = k
		G = l
		goto g
	}
	goto A
h:
	m.StepsLeft = a
	return 0
w:
	base.MemoryCopy(m, ap, i, e)
	goto x
}
func Fn2273(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, q, d, r, e, s, f, t, g, u int32
	var h, v, i, w, x int32
	_ = w
	j = m.G0
	c = j - 16384
	m.G0 = c
	m.StepsLeft = a - 1
	Fn87(m, 11248812)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[131]))
	if l != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, _consts[132]))
	if n == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, _consts[133])))
	if o != 0 {
		goto b
	}
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	p = Fn2269(m, c, 16384)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 16384 {
		goto e
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[134]))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(b, _consts[135]))
	if e != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(b, _consts[136]))
	if f != 0 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(b, _consts[137]))
	if g != 0 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(b, _consts[138]))
	if h != 0 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(b, _consts[139]))
	if i != 0 {
		goto p
	}
c:
	m.G0 = c + 16384
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, _consts[131])) = 0
	goto b
f:
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[134])) = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[135])) = 0
	goto i
j:
	m.StepsLeft = a - 1
	Fn4610(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[136])) = 0
	goto k
l:
	m.StepsLeft = a - 1
	Fn4610(m, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn4610(m, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = a - 1
	w = m.T0[i].(func(*base.Module) int32)(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2305(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, l, n, h, o, p, q, r, i, s, d, j, t, e, u int32
	var v, k, w, f, x, y int32
	_, _ = p, t
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = -4294967296
	f = 0
b:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x&1 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return f
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if l != n {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6156(m, g-24)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto f
i:
	*(*int32)(unsafe.Add(a, _consts[8])) = 28
	goto j
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i == -1 {
		goto l
	}
	m.StepsLeft = b - 1
	s = Fn5982(m, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	d = s
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		f = d
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn6006(m, j+16)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if u&64 != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	f = d
	goto b
k:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o&1 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	q = Fn6095(m, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	d = q
	goto c
m:
	p = 28034696
	*(*int32)(unsafe.Add(a, _consts[8])) = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = 52
	d = -1
	goto c
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return f
}
func Fn2308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, p, d, j, A, f, B, C, D, E, F, k, l, n, q, Z int32
	var o, aa, G, ab, r, s, h, H, ac, g, t, ad, I, c, J, ae int32
	var u, v, af, ag, ah, K, L, N, ai, O, P, aj, ak, i, Q, R int32
	var S, T, al, w, x, U, V, W, am, y, X, an, ao, z, e int32
	_, _, _ = ag, ai, an
	Y = m.G0
	p = Y - 16
	m.G0 = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = -1
	switch l1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		e = j
	case 3:
		goto h
	}
a:
	m.G0 = p + 16
	m.StepsLeft = b
	return e
c:
	e = 0
	goto a
g:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U != 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = am
j:
	if y == -1 {
		e = j
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X != 0 {
		goto k
	}
l:
	z = 0
	if l2 == z {
		e = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	e = z
	goto a
h:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R != 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = al
n:
	if w == -1 {
		e = j
		goto a
	}
	x = 0
	if l2 == x {
		e = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	e = x
	goto a
f:
	if l2 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == 0 {
		goto o
	}
	Q = A
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	goto c
o:
	f = p + 11
	B = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+58)))
	D = C - 97
	if base.B2i32(22 < uint32(D))|base.B2i32(int32(1)<<(uint(D)%32)&4325377 == B) != 0 {
		goto q
	}
	E = C
r:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(E)
	F = 0
	k = F
	l = F
	n = B
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 3 {
		goto t
	}
u:
	if l != 0 {
		goto v
	}
	o = 1
w:
	if n != 0 {
		goto x
	}
	G = o
y:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(G+f))) = uint8(ab)
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = 0
	ac = m.G0
	g = ac - 32
	m.G0 = g
	t = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	ad = Fn6130(m, 8515888, t, 4)
	a = m.M
	b = m.StepsLeft
	if ad == H {
		goto z
	}
	I = 0
	m.StepsLeft = b - 1
	c = Fn6155(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == I {
		i = I
		goto d
	}
	J = 0
	base.MemoryFill(m, c, J, int32(112))
	m.StepsLeft = b - 1
	ae = Fn6135(m, f, 43)
	a = m.M
	b = m.StepsLeft
	if ae == J {
		goto A
	}
	v = H
B:
	m.StepsLeft = b - 1
	af = Fn6135(m, f, 101)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto C
	}
	K = t
D:
	if K&255 == 97 {
		goto E
	}
	P = v
F:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if P&8 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	aj = Fn5999(m, h)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
e:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3800
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3801
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3802
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3803
	m.StepsLeft = b - 1
	ak = Fn6111(m, c)
	a = m.M
	b = m.StepsLeft
	i = ak
d:
	m.G0 = g + 32
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i == 0 {
		e = j
		goto a
	}
	Q = i
	goto p
q:
	E = 119
	goto r
b:
	k = k + 1
	l = r
	n = s
	goto s
t:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k+(l0+59)))))
	if q != 43 {
		goto G
	}
	r = l
	s = 1
	goto b
H:
	if q != 0 {
		r = l
		s = n
		goto b
	}
	goto u
G:
	if q != 98 {
		goto H
	}
	r = 1
	s = n
	goto b
v:
	Z = 98
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(Z)
	o = 2
	goto w
x:
	aa = 43
	*(*uint8)(unsafe.Add(a, uint32(o+f))) = uint8(aa)
	G = o + 1
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[8])) = 28
	i = 0
	goto d
A:
	if t == 114 {
		goto I
	}
	u = 4
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = u
	goto B
I:
	u = 8
	goto J
C:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	m.StepsLeft = b - 1
	ag = Fn5969(m, h, 2, g+16)
	a = m.M
	b = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	K = ah
	goto D
E:
	L = 0
	m.StepsLeft = b - 1
	N = Fn5969(m, h, 3, L)
	a = m.M
	b = m.StepsLeft
	if N&1 == L {
		goto K
	}
L:
	O = v | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	P = O
	goto F
K:
	*(*int32)(unsafe.Add(a, uint32(g))) = N | 1
	m.StepsLeft = b - 1
	ai = Fn5969(m, h, 4, g)
	a = m.M
	b = m.StepsLeft
	goto L
m:
	S = *(*int32)(unsafe.Add(a, uint32(R)+56))
	if S < 0 {
		goto M
	}
	T = S
N:
	w = T
	goto n
M:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8
	T = -1
	goto N
i:
	V = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if V < 0 {
		goto O
	}
	W = V
P:
	y = W
	goto j
O:
	*(*int32)(unsafe.Add(a, _consts[8])) = 8
	W = -1
	goto P
k:
	m.StepsLeft = b - 1
	an = Fn6096(m, X)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		goto l
	}
	m.StepsLeft = b
	return 0
}
func Fn2386(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, g, d, j, k, l, n, o, e, p, q, f, r, h, s int32
	var t int32
	m.StepsLeft = b - 1
	c = Fn4609(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	m.StepsLeft = b - 1
	d = Fn2385(m, l0, g, l1)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(l)
	if uint32(int32(uint32(l1)>>1)) <= uint32(d) {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 1 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn4611(m, c, d&2147483640+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
		q = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = q & -513
		m.StepsLeft = b
		return e
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b - 1
	f = Fn4609(m, d&2147483640+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	h = d + 1
	if h != 0 {
		goto e
	}
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return f
e:
	base.MemoryCopy(m, f+16, g, h)
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t - 1
	goto h
}
func Fn2395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var z, a6, ar, as, t, a7, at, c, l, e, A, a8, au, B, V, C int32
	var a9, av, D, W, E, ba, X, F, Y, G, bb, aw, ax, g, h, u int32
	var ay, bc, H, Z, bd, az, aA, aB, aC, aa, aD, ab, n, o, I, aE int32
	var be, aF, aG, aH, aI, ac, aJ, ad, aK, aL, bf, d, p, f, J, bg int32
	var aM, K, ae, L, bh, aN, N, af, O, bi, ag, P, ah, Q, bj, aO int32
	var aP, i, j, v, aQ, bk, R, ai, bl, aR, aS, aT, aU, aj, aV, ak int32
	var q, r, S, aW, bm, aX, aY, s, bn, al, am, an, aZ, a0, a1, ao int32
	var a2, ap, bo, w, T, U, aq, bp, a3, a4, k, x, bq, br, bs, bt int32
	var a5, y int32
	z = 0
	a6 = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	ar = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	as = a6 - ar
	if uint32(as) < uint32(l1) {
		goto l
	}
	t = l1
m:
	if uint32(t) <= uint32(l2) {
		y = z
		goto a
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	at = a7 + ar
	c = at + l2
	if l4 == 1 {
		goto n
	}
	aI = t - l2
	if uint32(aI) < uint32(l4) {
		y = z
		goto a
	}
	ac = t + at
	if base.B2i32(1023 < uint32(aI))&base.B2i32(9 <= uint32(l4)) == 0 {
		goto o
	}
	bo = m.G0
	w = bo - 1024
	m.G0 = w
	if uint32(ac-c) <= uint32(l4-1) {
		goto f
	}
	T = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T == 1024 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(T+w))) = l4 + 1
	T = T + 4
	goto p
a:
	m.StepsLeft = a
	return y
l:
	t = as
	goto m
n:
	l = int32(*(*int8)(unsafe.Add(b, uint32(l3))))
	e = t - l2
	A = 0
	if base.B2i32(c&3 == A)|base.B2i32(e == A) == A {
		goto r
	}
	g = c
	h = e
	u = base.B2i32(e != A)
d:
	if u == 0 {
		goto g
	}
	ay = l & 255
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(ay == bc)|base.B2i32(uint32(h) < 4) == 0 {
		goto s
	}
	aD = g
	ab = h
t:
	if ab == 0 {
		goto g
	}
	n = aD
	o = ab
b:
	I = n
	aE = o
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if l&255 == be {
		goto v
	}
	aF = 1
	aG = aE - aF
	if aG != 0 {
		I = I + aF
		aE = aG
		goto u
	}
g:
	aH = 0
w:
	m.StepsLeft = a
	return aH
r:
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a8 == l&255 {
		goto x
	}
	au = 1
	B = e - au
	V = 0
	C = c + au
	if base.B2i32(C&3 == V)|base.B2i32(B == V) != 0 {
		g = C
		h = B
		u = base.B2i32(B != V)
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if a9 == l&255 {
		n = C
		o = B
		goto b
	}
	av = 2
	D = e - av
	W = 0
	E = c + av
	if base.B2i32(E&3 == W)|base.B2i32(D == W) != 0 {
		g = E
		h = D
		u = base.B2i32(D != W)
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if ba == l&255 {
		n = E
		o = D
		goto b
	}
	X = 3
	F = e - X
	Y = 0
	G = c + X
	if base.B2i32(G&X == Y)|base.B2i32(F == Y) != 0 {
		g = G
		h = F
		u = base.B2i32(F != Y)
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bb == l&255 {
		n = G
		o = F
		goto b
	}
	aw = 4
	ax = e - aw
	g = c + aw
	h = ax
	u = base.B2i32(ax != 0)
	goto d
x:
	n = c
	o = e
	goto b
s:
	H = g
	Z = h
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = *(*int32)(unsafe.Add(b, uint32(H)))
	az = bd ^ ay*16843009
	aA = -2139062144
	if (16843008-az|az)&aA != aA {
		n = H
		o = Z
		goto b
	}
	aB = 4
	aC = H + aB
	aa = Z - aB
	if 3 < uint32(aa) {
		H = aC
		Z = aa
		goto y
	}
	aD = aC
	ab = aa
	goto t
v:
	aH = I
	goto w
o:
	aJ = l4 - 2
	ad = 1
	aK = ac - l4
	aL = l4 - ad
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(l3+aL))))
	d = c
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aK) < uint32(d) {
		y = z
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(l3))))
	f = aK + ad - d
	J = 0
	if base.B2i32(d&3 == J)|base.B2i32(f == J) == J {
		goto A
	}
	i = d
	j = f
	v = base.B2i32(f != J)
e:
	if v == 0 {
		goto h
	}
	aQ = p & 255
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(aQ == bk)|base.B2i32(uint32(j) < 4) == 0 {
		goto B
	}
	aV = i
	ak = j
C:
	if ak == 0 {
		goto h
	}
	q = aV
	r = ak
c:
	S = q
	aW = r
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if p&255 == bm {
		goto E
	}
	aX = 1
	aY = aW - aX
	if aY != 0 {
		S = S + aX
		aW = aY
		goto D
	}
h:
	s = 0
F:
	if s == 0 {
		y = z
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(s+aL))))
	if bf != bn {
		goto i
	}
	al = 0
	if aJ == al {
		ap = al
		goto j
	}
	am = l3 + ad
	an = s + 1
	aZ = aJ
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if a0 == a1 {
		goto H
	}
	ap = a0 - a1
j:
	if ap != 0 {
		goto i
	}
	m.StepsLeft = a
	return s
A:
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bg == p&255 {
		goto I
	}
	aM = 1
	K = f - aM
	ae = 0
	L = d + aM
	if base.B2i32(L&3 == ae)|base.B2i32(K == ae) != 0 {
		i = L
		j = K
		v = base.B2i32(K != ae)
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bh == p&255 {
		q = L
		r = K
		goto c
	}
	aN = 2
	N = f - aN
	af = 0
	O = d + aN
	if base.B2i32(O&3 == af)|base.B2i32(N == af) != 0 {
		i = O
		j = N
		v = base.B2i32(N != af)
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bi == p&255 {
		q = O
		r = N
		goto c
	}
	ag = 3
	P = f - ag
	ah = 0
	Q = d + ag
	if base.B2i32(Q&ag == ah)|base.B2i32(P == ah) != 0 {
		i = Q
		j = P
		v = base.B2i32(P != ah)
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bj == p&255 {
		q = Q
		r = P
		goto c
	}
	aO = 4
	aP = f - aO
	i = d + aO
	j = aP
	v = base.B2i32(aP != 0)
	goto e
I:
	q = d
	r = f
	goto c
B:
	R = i
	ai = j
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = *(*int32)(unsafe.Add(b, uint32(R)))
	aR = bl ^ aQ*16843009
	aS = -2139062144
	if (16843008-aR|aR)&aS != aS {
		q = R
		r = ai
		goto c
	}
	aT = 4
	aU = R + aT
	aj = ai - aT
	if 3 < uint32(aj) {
		R = aU
		ai = aj
		goto J
	}
	aV = aU
	ak = aj
	goto C
E:
	s = S
	goto F
i:
	d = s + 1
	goto z
H:
	ao = 1
	a2 = aZ - ao
	if a2 != 0 {
		am = am + ao
		an = an + ao
		aZ = a2
		goto G
	}
	ap = al
	goto j
K:
	y = a5
	goto a
k:
	m.G0 = w + 1024
	goto K
f:
	a5 = 0
	goto k
q:
	U = l4
	aq = l3
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if U != 0 {
		goto M
	}
	a4 = ac - l4
	k = c
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(a4) < uint32(k) {
		goto f
	}
	x = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l4 == x {
		a5 = k
		goto k
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(l3+x))))
	br = int32(*(*uint8)(unsafe.Add(b, uint32(k+x))))
	if bq == br {
		x = x + 1
		goto O
	}
	if k == a4 {
		goto f
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(k+l4))))
	bt = *(*int32)(unsafe.Add(b, uint32(w+bs<<2)))
	k = k + bt
	goto N
M:
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	*(*int32)(unsafe.Add(b, uint32(w+bp<<2))) = U
	a3 = 1
	U = U - a3
	aq = aq + a3
	goto L
}
func Fn2436(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, f, l, n, g, o, p, d, q, r, h, s, t, u int32
	var e, v, w, i, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j == 2 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if l&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6156(m, f)
	a = m.M
	b = m.StepsLeft
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2438(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4476(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if t&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if e != 0 {
		goto h
	}
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if x&2 == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2437(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v&64 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto i
j:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto k
}
func Fn2448(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, f, l, c, d, n, k, o, p, g, q, r, s int32
	var t, u, v, w, x int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h < i {
		goto c
	}
	j = h
d:
	e = j
	f = 12
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto f
	}
	m.StepsLeft = b
	return
c:
	j = i
	goto d
g:
	*(*int32)(unsafe.Add(a, _consts[140])) = l0
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = *(*int32)(unsafe.Add(a, uint32(v+l1*28)+20))
	*(*int32)(unsafe.Add(a, _consts[142])) = w
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8500019, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[140])) = l0
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r+l1*28)+20))
	*(*int32)(unsafe.Add(a, _consts[142])) = s
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8499979, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	c = l + f
	d = *(*int32)(unsafe.Add(a, uint32(c-4)))
	n = base.B2i32(uint32(l1) < uint32(d))
	if n == 0 {
		goto i
	}
j:
	if uint32(d) <= uint32(l2) {
		goto k
	}
l:
	if uint32(l1) < uint32(d) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = p
m:
	if uint32(g) < uint32(l1) {
		goto b
	}
	if base.B2i32(uint32(l2) < uint32(d))|base.B2i32(uint32(g) < uint32(l2)) != 0 {
		goto g
	}
b:
	e = e - 1
	f = f + 16
	goto e
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(l1) < uint32(k) {
		g = k
		goto m
	}
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(l2) <= uint32(o) {
		goto h
	}
	goto l
a:
	m.StepsLeft = b
	return
}
func Fn2471(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, e, x, y, f, z, A, B, C, d, D, E, p, F, G int32
	var H, I, J, K, L, N, O, g, h, i, P, q, j, k, l, r int32
	var s, t, n, u, o, c int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v != 8 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if w != 8 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+96))
	if y == A {
		goto d
	}
b:
	m.StepsLeft = b - 1
	B = Fn2583(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	m.StepsLeft = b
	return B
d:
	d = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	if D&128 == 0 {
		c = d
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	if E&128 == 0 {
		c = d
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+208)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+208)))
	if p != F {
		c = d
		goto a
	}
	if p == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(e)+216))
	J = *(*int32)(unsafe.Add(a, uint32(f)+216))
	if I != J {
		c = d
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	if K != L {
		c = d
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+60))
	O = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if N != O {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+56))
	h = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if g != h {
		goto h
	}
i:
	c = 0
a:
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b
	return 0
f:
	G = *(*int32)(unsafe.Add(a, uint32(e)+200))
	H = *(*int32)(unsafe.Add(a, uint32(f)+200))
	if G != H {
		c = d
		goto a
	}
	goto g
h:
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != P {
		c = d
		goto a
	}
	q = 16
	j = 0
	if i == j {
		o = j
		goto c
	}
	k = g + q
	l = h + q
	r = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if s == t {
		goto k
	}
	o = s - t
c:
	if o != 0 {
		c = d
		goto a
	}
	goto i
k:
	n = 1
	u = r - n
	if u != 0 {
		k = k + n
		l = l + n
		r = u
		goto j
	}
	o = j
	goto c
}
func Fn2497(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, s, t, u, v, l, d, w, e, n, o, p, f int32
	var q, x, r, y, g, h, z, A, B, C int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+268))
	i = *(*int32)(unsafe.Add(b, uint32(l1)+268))
	j = (c + i) << 2
	k = *(*int32)(unsafe.Add(b, uint32(l0)+284))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if s == 1 {
		goto c
	}
	m.StepsLeft = a - 1
	u = Fn4611(m, k, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = u
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+284)) = l
	d = i
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = y | 262144
	g = c << 2
	h = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+268))
	if uint32(h) < uint32(z) {
		goto g
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	t = Fn6158(m, k, j)
	b = m.M
	a = m.StepsLeft
	l = t
	goto d
a:
	m.StepsLeft = a
	return
e:
	w = *(*int32)(unsafe.Add(b, uint32(l1)+284))
	e = d - 1
	n = *(*int32)(unsafe.Add(b, uint32(w+e<<2)))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+284))
	p = c + 1
	f = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = p - 1
	if q == 0 {
		r = *(*int32)(unsafe.Add(b, uint32(l0)+268))
		*(*int32)(unsafe.Add(b, uint32(l0)+268)) = r + 1
		*(*int32)(unsafe.Add(b, uint32(o+r<<2))) = n
		d = e
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(f)))
	if n != x {
		p = q
		f = f + 4
		goto h
	}
	d = e
	goto b
g:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+284))
	B = *(*int32)(unsafe.Add(b, uint32(A+g)))
	m.StepsLeft = a - 1
	Fn2504(m, l0, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = g + 4
	h = h + 1
	goto f
}
func Fn2522(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, h, f, i, j, g, c, l, b, k, n int32
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 152 <= uint32(h-f) {
		goto a
	}
	i = 168
	j = h - e
	if uint32(j) <= uint32(i) {
		goto b
	}
	g = j
c:
	m.StepsLeft = d - 1
	c = Fn4609(m, g)
	a = m.M
	d = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[23])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + g
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 168
	b = c + 16
e:
	base.MemoryCopy(m, b, l0, int32(152))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n & -129
	m.StepsLeft = d
	return b
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 152
	b = f
	goto e
b:
	g = i
	goto c
d:
	m.StepsLeft = d
	return 0
}
func Fn2565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, f, g, h, i, j, p, e, k, q, d, r, s, t, l int32
	var u, v, w, x, n, y, z, A, B, C int32
	o = m.G0
	c = o - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+244))
	if g != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2563(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	if l1 != 0 {
		goto f
	}
	l = 1
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn4112(m, v, l0, c, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = x - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&65280 == 0 {
		d = l1
		goto c
	}
	if h&255 == 10 {
		goto i
	}
	e = l1
j:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
	d = e
c:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = t
	goto g
i:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = i + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if p == 0 {
		d = j
		goto c
	}
	e = j
	goto j
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn2636(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2569(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, f, g, h, i, j, q, e, k, r, d, s, t, u, v int32
	var l, w, x, n, y, z, o, A, B, C, D, E int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+244))
	if g != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2563(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h&65280 == 0 {
		d = l1
		goto c
	}
	if h&255 == 10 {
		goto f
	}
	e = l1
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
	d = e
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 0
	m.StepsLeft = b - 1
	Fn4111(m, w, l0, x, n, l, c, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	if o == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = i + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if q == 0 {
		d = j
		goto c
	}
	e = j
	goto g
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn2636(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2573(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, g, p, d, q, h, r, s, t, u, e, v, f, w, i, x int32
	var y, c, j, z, k, A, l, n, B int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)+64))
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.StepsLeft = b - 1
	e = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, s, l0+48, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if i&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	k = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 11253396 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
d:
	g = 1
	m.StepsLeft = b - 1
	Fn2806(m, g, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = b - 1
	Fn2807(m, 1, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	n = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = n
	*(*int32)(unsafe.Add(a, _consts[144])) = n
	goto g
}
func Fn2574(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, p, q, g, r, s, h, t, u, e, v, f, w, i, x int32
	var y, c, j, z, k, A, l, n, B int32
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)+64))
	h = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = b - 1
	e = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, s, h, h, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if base.B2i32(i&65280 == 0)|base.B2i32(e == d) != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	k = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 11253396 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	n = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = n
	*(*int32)(unsafe.Add(a, _consts[144])) = n
	goto g
}
func Fn2582(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, l, n, o, h, i, p, D, q, E, r, e, s, t, F int32
	var j, g, f, u, G, v, H, I, c, w, x, k, J, y, z, K int32
	var L, A, N, B, O, P, Q int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(C)+184))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return d
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&1 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[145]))
	if n == 0 {
		goto e
	}
	r = l
	e = n
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == e {
		goto a
	}
	if r&4 == 0 {
		goto g
	}
h:
	I = m.G0
	c = I - 32
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&4 != 0 {
		goto i
	}
	x = 8502116
j:
	if w&1 != 0 {
		goto k
	}
	k = x
l:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = 16
	z = J + y
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	A = L + y
	if e != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8484601, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto n
	}
o:
	m.G0 = c + 32
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q | 256
	goto d
e:
	o = 11252760
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	if h == 0 {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != 0 {
		goto r
	}
s:
	o = h + 32
	goto p
t:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = E
	e = q
	goto f
b:
	goto t
q:
	q = 0
	goto b
r:
	p = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if p|base.B2i32(D != 1) != 0 {
		q = p
		goto b
	}
	goto s
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if t != 0 {
		goto u
	}
	j = s
v:
	g = j
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto x
	}
	if e != g {
		goto y
	}
	v = 1
z:
	if v != 0 {
		goto a
	}
	goto h
u:
	F = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = F
	goto v
y:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = H
	goto w
x:
	f = e
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 0
	if base.B2i32(f == u)|base.B2i32(j == f) != 0 {
		v = base.B2i32(f != u)
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f = G
	goto A
i:
	x = 8480924
	goto j
k:
	k = 8514846
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	B = 16
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N + B
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8433071, c+B)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto o
	}
n:
	m.StepsLeft = b
	return 0
}
func Fn2603(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, e, h, u, i, j, v, k, l, w, n, f, x, o, y, d int32
	var z, A, B, p, C, q, D, r, s, g, E, F, c, G, H, I int32
	var J, K, L, N, O int32
	var P int64
	_ = N
	t = m.G0
	e = t - 16
	m.G0 = e
	if l1 == 0 {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if i == 10 {
		goto f
	}
	k = l1
	l = i
g:
	if l != 8 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	f = int32(uint32(n) >> 3)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if x != 0 {
		goto i
	}
j:
	d = l0 - 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z&4 != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = q + (D|f)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto c
	}
	g = s + q
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if f == E {
		goto m
	}
n:
	r = g + 12
	goto l
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	h = 0
	m.StepsLeft = b - 1
	Fn4551(m, h, 8447900, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = v
	goto g
h:
	m.StepsLeft = b - 1
	Fn4553(m, 8409258, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	goto j
o:
	if c != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn2590(m, n, d|1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn4464(m, d, f, l2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
d:
	goto o
c:
	c = 0
	goto d
k:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(A) <= uint32(f) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = B + f<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C != 0 {
		c = p
		goto d
	}
	goto c
m:
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if F == 0 {
		c = g
		goto d
	}
	goto n
p:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b - 1
	Fn4337(m, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2636(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, w, x, y, z, A, B, k, C, l, D, d, e, E, F int32
	var G, H, n, I, J, o, p, K, L, f, N, g, q, O, h, P int32
	var Q, r, s, R, S, T, U, V, i, t, W, X, u, Y, Z, aa int32
	var ab, ac, ad, ae, v int32
	_, _, _, _, _, _ = P, R, U, W, Y, ad
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c&15 == 1 {
		goto b
	}
	if c&256 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c | 256
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if w == 2 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	l = k
f:
	if l != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[146]))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(D+d<<2))) = l0 | 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&512 == 0 {
		goto g
	}
	n = e
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1024 <= uint32(n) {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn4610(m, l0-J)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[146]))
	ad = 11253032
	ae = *(*int32)(unsafe.Add(a, _consts[147]))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(ac+d<<2))) = ae<<(uint(v)%32) | v
	*(*int32)(unsafe.Add(a, _consts[147])) = d
b:
	m.StepsLeft = b
	return
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = C
	goto f
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+188))
	if y == 0 {
		goto c
	}
	goto e
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e | 512
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = H
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o & 1023
	p = int32(uint32(o)>>10) & 1048575
	K = *(*int32)(unsafe.Add(a, _consts[148]))
	if 524288 <= uint32(K) {
		goto k
	}
	U = 11253744
	V = *(*int32)(unsafe.Add(a, _consts[149]))
	i = 2
	t = V + p<<(uint(i)%32)
	W = 11253752
	X = *(*int32)(unsafe.Add(a, _consts[150]))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = X<<(uint(i)%32) | u
	Y = 11253768
	Z = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = Z - u
	aa = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[150])) = (t - aa) >> (uint(i) % 32)
l:
	goto j
k:
	L = *(*int32)(unsafe.Add(a, _consts[149]))
	f = L + p<<2
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if N&-4 != l0 {
		goto m
	}
	h = f
n:
	P = 11253752
	Q = *(*int32)(unsafe.Add(a, _consts[150]))
	r = 2
	s = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q<<(uint(r)%32) | s
	R = 11253768
	S = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = S - s
	T = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[150])) = (h - T) >> (uint(r) % 32)
	goto l
m:
	g = f
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = g + 2097152
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	if l0 != O&-4 {
		g = q
		goto o
	}
	h = q
	goto n
}
func Fn2644(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, g, l, n, o, p, e, q, f, r, h, s, t, i int32
	var u, v, w, j, x, y int32
	_, _ = s, u
	k = m.G0
	c = k - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if d == 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	switch o {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	i = p
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	m.StepsLeft = b - 1
	u = Fn4464(m, i, l0, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	j = w + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = j
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	y = x | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(y)
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	e = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn4429(m, e, f, f, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	s = Fn4464(m, e, h, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = e
	i = e
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = l0
	j = 1
	goto f
a:
	m.StepsLeft = b
	return
}
func Fn2685(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, d, r, i, g, j, k, l, s, h, n, t, e int32
	var u, f, v, w int32
	var x int64
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+72))
	switch r {
	case 0:
		f = 8501814
		goto a
	default:
	case 3:
		goto e
	}
	f = 8506201
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	v = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	Fn4551(m, v, 8434289, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto b
	}
f:
	m.StepsLeft = b
	return
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if i&1 != 0 {
		goto g
	}
	if i&2 != 0 {
		goto h
	}
	g = d + 192
	j = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if j&65280 == 0 {
		e = g
		goto c
	}
	if j&255 == 10 {
		goto i
	}
	h = g
j:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	e = h
c:
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	goto b
g:
	f = 8451521
	goto a
h:
	f = 8439169
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = k + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if s == 0 {
		e = l
		goto c
	}
	h = l
	goto j
}
func Fn2706(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, C, c, D, j, E, f, F, G, k, H, I, g, J, l, n int32
	var K, L, N, h, o, p, q, d, r, e, O, s, t, u, v, w int32
	var x, y, z, A, B, P int32
	i = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 2 {
		goto d
	}
	f = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	H = Fn2829(m, f, c+12, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		w = f
		x = k
		goto b
	}
f:
	g = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 6 {
		goto g
	}
	n = 2
	m.StepsLeft = b - 1
	K = Fn2829(m, g, c+8, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		w = g
		x = n
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = N
h:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = 16
	q = o + p
	d = *(*int32)(unsafe.Add(a, uint32(o)+12))
	r = h + p
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if q == r {
		goto i
	}
	O = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto j
	}
	s = e
k:
	m.StepsLeft = b - 1
	t = Fn6131(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto l
	}
	u = base.B2i32(uint32(e) < uint32(d)) - O
m:
	v = u
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
o:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2807(m, B, A, 0, y, z)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto o
d:
	j = 2
	m.StepsLeft = b - 1
	Fn2806(m, j, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		y = 0
		z = i
		A = i
		B = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
b:
	y = 4
	z = w
	A = x
	B = 9
	goto c
e:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	h = l
	goto h
i:
	v = 0
	goto n
j:
	s = d
	goto k
l:
	u = t
	goto m
}
func Fn2708(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, G, c, H, p, I, f, J, K, q, L, N, g, O, r, s int32
	var P, Q, R, h, t, u, v, d, w, e, S, x, i, j, k, l int32
	var T, U, y, z, n, A, B, C, D, E, F, V int32
	o = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != 2 {
		goto e
	}
	f = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 6 {
		goto f
	}
	q = 1
	m.StepsLeft = b - 1
	L = Fn2829(m, f, c+12, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		A = f
		B = q
		goto b
	}
g:
	g = l0 - -64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O == 6 {
		goto h
	}
	s = 2
	m.StepsLeft = b - 1
	P = Fn2829(m, g, c+8, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		A = g
		B = s
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = R
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = 16
	v = t + u
	d = *(*int32)(unsafe.Add(a, uint32(t)+12))
	w = h + u
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v == w {
		goto j
	}
	S = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto k
	}
	x = e
l:
	i = v
	j = w
	k = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto n
	}
	l = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[154]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[154]))))
	if y == z {
		i = i + l
		j = j + l
		k = k - l
		goto m
	}
	n = y - z
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
o:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2807(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto o
e:
	p = 2
	m.StepsLeft = b - 1
	Fn2806(m, p, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		C = 0
		D = o
		E = o
		F = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	C = 4
	D = A
	E = B
	F = 9
	goto d
f:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	h = r
	goto i
j:
	n = 0
	goto c
k:
	x = d
	goto l
n:
	n = base.B2i32(uint32(e) < uint32(d)) - S
	goto c
}
func Fn2713(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, t, u, v, w, g, x, y, c, h, j, e, z, A, B, k int32
	var f, l, n, o, C, d, p, D, E, F, G, q, r, H, I, s int32
	var J int32
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.StepsLeft = b - 1
	v = Fn4431(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = y
	h = x
	j = i
	e = i
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z&4 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = B
	f = A
	l = e
	n = c + 24
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 0 {
		goto a
	}
	if o == 10 {
		goto g
	}
	d = c
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	F = Fn4464(m, p, k, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	q = F
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H == 7 {
		goto k
	}
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
a:
	c = n
	h = h - 1
	j = f
	e = l
	goto c
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
e:
	k = e
	f = j
	l = e + 1
	n = c + 16
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	d = C + 8
	goto h
i:
	m.StepsLeft = b - 1
	D = Fn4455(m, p, f, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	q = D
	goto j
k:
	if r == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2713(m, q, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2715(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, i, j, f, g, k, r, h, s, t, d, u int32
	var v, l, w, x, y, e, z, A int32
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	p = Fn2837(m, o, 8447984, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if z&64 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	j = 11252760
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto h
	}
i:
	j = f + 32
	goto f
j:
	if h != 0 {
		goto k
	}
	l = 0
	m.StepsLeft = b - 1
	Fn4551(m, l, 8415872, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
c:
	goto j
g:
	h = 0
	goto c
h:
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k|base.B2i32(r != 1) != 0 {
		h = k
		goto c
	}
	goto i
k:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8503264, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[76]))
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
}
func Fn2717(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, y, c, q, r, s, z, A, t, B, e, f, g, h int32
	var C, D, u, E, F, v, i, j, w, G, k, l, x, d, H, I int32
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(o) {
		goto h
	}
	if o == 0 {
		goto c
	}
	c = l0 + 48
	q = 30
	r = 9
	s = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch z - 6 {
	case 0:
		goto i
	default:
		e = c
		f = r
		g = q
		h = s
	case 2:
		goto j
	}
d:
	m.StepsLeft = b - 1
	Fn2807(m, f, h, 0, g, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
b:
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if x == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8503205, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[76]))
	if F != 0 {
		goto e
	}
	v = 11252760
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	if i == 0 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j != 0 {
		goto n
	}
o:
	v = i + 32
	goto l
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if u != 0 {
		l = u
		goto b
	}
	goto c
h:
	p = 1
	m.StepsLeft = b - 1
	Fn2806(m, 0, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = 0
		f = p
		g = n
		h = n
		goto d
	}
a:
	m.StepsLeft = b
	return
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	t = Fn4116(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if t != 0 {
		l = t
		goto b
	}
	e = c
	f = r
	g = q
	h = s
	goto d
p:
	if k == 0 {
		goto f
	}
	l = k
	goto b
g:
	goto p
m:
	k = 0
	goto g
n:
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w|base.B2i32(G != 1) != 0 {
		k = w
		goto g
	}
	goto o
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn2731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, s, c, n, o, t, d, u, v, p, w, x, e, y, f, q int32
	var r, z, A, g, h, i, j, B, C, k, D, E int32
	l = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	n = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(n)
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto f
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto g
	}
	p = 1
	m.StepsLeft = a - 1
	w = Fn2829(m, d, c+12, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto c
	}
	g = d
	h = 9
	i = p
	j = 4
d:
	m.StepsLeft = a - 1
	Fn2807(m, h, i, 0, j, g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn2732(m, l1, D, k&1, l2, l3)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+11)))
	k = C
	goto b
f:
	m.StepsLeft = a - 1
	Fn2806(m, 1, 2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = l
		h = n
		i = l
		j = 0
		goto d
	}
a:
	m.StepsLeft = a
	return
c:
	e = 1
	if o == e {
		k = e
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch y - 2 {
	case 0:
		goto j
	case 1:
		f = e
		goto e
	default:
	}
	q = 2
	r = l0 - -64
	m.StepsLeft = a - 1
	z = Fn2819(m, r, c+11, q)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
	g = r
	h = 9
	i = q
	j = 2
	goto d
g:
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = v
	goto c
e:
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(f)
	k = f
	goto b
j:
	f = 0
	goto e
}
func Fn2778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, e, k, l, n, o, p, q, r, s, t, u int32
	var f, v, w, x, y, z, A, B, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if l1 != 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	if l3 != 0 {
		goto h
	}
c:
	g = 0
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
a:
	g = -1
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if i&64 != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	d = 262
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+108))
	m.StepsLeft = b - 1
	Fn2779(m, e, k, e, n, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[76]))
	if p != 0 {
		goto a
	}
	goto e
j:
	d = 6
	goto k
b:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+104))
	m.StepsLeft = b - 1
	Fn2779(m, 0, q, 2, s, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[76]))
	if u != 0 {
		goto a
	}
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	w = *(*int32)(unsafe.Add(a, _consts[155]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+100))
	m.StepsLeft = b - 1
	Fn2779(m, w, x, 6, z, l3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[76]))
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, p, i, j, k, q, f, g, r, s, c, t, u, l, v int32
	var w, n, x, y, z, A, h, e int32
	var B int64
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, _consts[78]))
	i = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		goto e
	}
	k = 0
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if q < k {
		e = k
		goto a
	}
e:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(f) <= 2 {
		goto f
	}
	if f == 3 {
		goto g
	}
	if f != 8 {
		e = 0
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	m.StepsLeft = b - 1
	l = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, c, d, 6)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
i:
	e = base.B2i32(l == 0)
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	e = 1
	goto a
f:
	g = 0
	if f != 1 {
		h = g
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn2818(m, 8410666, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		e = g
		goto a
	}
	h = g
	goto c
b:
	m.StepsLeft = b
	return 0
g:
	h = 1
	goto c
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	n = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	goto i
j:
	m.StepsLeft = b - 1
	Fn2636(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, k, e, h, l, n, o, i, p, q, j, f, r, g, s int32
	var t, u int32
	d = m.G0
	c = d + -64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if l0 == k {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = 16
	f = q + j
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = r + j
	switch l0 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4545(m, l3, 8413343, d+-48)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return
c:
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = e + 2
	if l0<<1+2 == h {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if int32(uint32(l)>>(uint(e)%32))&768 == 0 {
		e = h
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o + i
	*(*int32)(unsafe.Add(a, uint32(c))) = n + i
	m.StepsLeft = b - 1
	Fn4545(m, l3, 8493869, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = g
	m.StepsLeft = b - 1
	Fn4545(m, l3, 8404109, d+-16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	m.StepsLeft = b - 1
	Fn4545(m, l3, 8413674, d+-32)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2893(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, h, j, k, l, g, n, o, p, q, d, r, s, t, u int32
	var e, v, w, x, f, y, z int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if j != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if y&64 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	k = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if r&64 == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn2861(m, l1, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v&64 == 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn2861(m, l1, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn2864(m, l1, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	goto g
i:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn2921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, n, f, o, g, p, q, r, s, h, i, t, u, v, j int32
	var w, e, k, x, l, y int32
	d = m.G0
	c = d + -64
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, _consts[78]))
	f = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	Fn2922(m, l0, l1, l3, d+-4, d+-8, d+-12, d+-16, d+-20)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p == 1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	s = *(*int32)(unsafe.Add(a, uint32(g)+100))
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h + i
	t = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s + i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	m.StepsLeft = b - 1
	Fn2809(m, l2, 8513480, d+-48)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = h
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k&64 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	l = x - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto c
	}
	if k&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	v = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	j = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 16
	m.StepsLeft = b - 1
	Fn2809(m, l2, 8458123, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = j
	goto d
e:
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn2940(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, q, r, e, g, s, t, h, f, u, v, i int32
	var w, d, j, x, k, y int32
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	p = Fn2941(m, n, o, c+28)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if r == 1 {
		goto c
	}
	e = 16384
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 16
	m.StepsLeft = b - 1
	Fn4545(m, e, 8523286, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = i
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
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
	e = 8192
	goto d
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	f = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t + f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s + f
	m.StepsLeft = b - 1
	Fn4545(m, e, 8523254, c+f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = h
	goto f
g:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn2973(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, G, H, j, k, I, v, l, w, f, g, J, x, K, L int32
	var y, n, z, o, p, c, N, q, O, P, Q, h, e, A, r, B int32
	var C, s, d, R, D, i, E, F, S int32
	_ = G
	t = *(*int32)(unsafe.Add(a, _consts[156]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		goto e
	}
	j = u
f:
	k = *(*int32)(unsafe.Add(a, uint32(t)+16))
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(k+(I|j)<<2)))
	if v == -1 {
		goto b
	}
	l = v + k
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w == l0 {
		o = l
		goto c
	}
	f = l
	g = w
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(J != j) != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != K {
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn6131(m, g+16, l0+16, x)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		o = f
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y == -1 {
		goto b
	}
	n = y + k
	z = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if z != l0 {
		f = n
		g = z
		goto g
	}
	o = n
c:
	p = o
h:
	if p == 0 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N != 2 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q&1 == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	P = *(*int32)(unsafe.Add(a, uint32(O+q)))
	if P != 0 {
		goto a
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h = (Q + 7) & -8
	e = *(*int32)(unsafe.Add(a, _consts[23]))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(h) <= uint32(A-r) {
		goto l
	}
	B = h + 16
	C = A - e
	if uint32(C) < uint32(B) {
		goto m
	}
	s = C
n:
	m.StepsLeft = b - 1
	d = Fn4609(m, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[23])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + s
	D = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = D + h
	i = D
p:
	E = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if E != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if F&1 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
a:
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b - 1
	G = Fn4509(m, l0)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = H
	goto f
b:
	p = 0
	goto h
i:
	m.StepsLeft = b
	return 0
j:
	if q == 0 {
		goto k
	}
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = r + h
	i = r
	goto p
m:
	s = B
	goto n
o:
	m.StepsLeft = b
	return 0
q:
	base.MemoryFill(m, i, int32(0), E)
	goto r
s:
	S = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(S+F))) = i
	m.StepsLeft = b
	return c
}
func Fn2974(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, c, o, i, d, C, V, W, X, Y, Z, aa, ab, ac, e int32
	var D, g, ad, E, p, ae, F, q, af, G, r, ag, H, s, ah, I int32
	var t, ai, J, K, aj, u, L, ak, N, O, k, al, v, am, an, w int32
	var f, ao, x, ap, aq, ar, l, j, P, y, Q, R, z, h, as, S int32
	var n, T, U, at int32
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[156]))
	c = 5381
	o = A
	i = A
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + o
	C = l1 + i
	if 8 <= uint32(C) {
		goto k
	}
	g = l0 - i
	switch C - 1 {
	case 0:
		goto l
	case 1:
		I = c
		t = g
		goto c
	case 2:
		goto m
	case 3:
		G = c
		r = g
		goto d
	case 4:
		goto n
	case 5:
		E = c
		p = g
		goto e
	case 6:
		goto o
	default:
		u = c
	}
p:
	L = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(B)+12))
	N = L + (ak|u)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto r
	}
	k = O + L
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if al != u|-2147483648 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if am != l1 {
		goto a
	}
	m.StepsLeft = b - 1
	an = Fn6131(m, v+16, l0, l1)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		w = k
		goto f
	}
a:
	N = k + 12
	goto q
s:
	if w == 0 {
		goto t
	}
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ao != 2 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if x&1 == 0 {
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, _consts[56]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+x)))
	if aq != 0 {
		goto b
	}
v:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+52))
	l = (ar + 7) & -8
	j = *(*int32)(unsafe.Add(a, _consts[23]))
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(l) <= uint32(P-y) {
		goto w
	}
	Q = l + 16
	R = P - j
	if uint32(R) < uint32(Q) {
		goto x
	}
	z = R
y:
	m.StepsLeft = b - 1
	h = Fn4609(m, z)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, _consts[23])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + z
	S = h + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = S + l
	n = S
A:
	T = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if T != 0 {
		goto B
	}
C:
	U = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if U&1 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = n
b:
	m.StepsLeft = b
	return f
k:
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	D = 8
	c = V + (W+(X+(Y+(Z+(aa+(ab+(ac+c*e)*e)*e)*e)*e)*e)*e)*e
	o = o + D
	i = i - D
	goto j
g:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	u = aj + J*33
	goto p
c:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	J = ai + I*33
	K = t + 1
	goto g
h:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	I = ah + H*33
	t = s + 1
	goto c
d:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	H = ag + G*33
	s = r + 1
	goto h
i:
	af = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	G = af + F*33
	r = q + 1
	goto d
e:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	F = ae + E*33
	q = p + 1
	goto i
o:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	E = ad + c*33
	p = l0 - i + 1
	goto e
l:
	J = c
	K = g
	goto g
m:
	H = c
	s = g
	goto h
n:
	F = c
	q = g
	goto i
f:
	goto s
r:
	w = 0
	goto f
t:
	m.StepsLeft = b
	return 0
u:
	if x == 0 {
		goto v
	}
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(j))) = y + l
	n = y
	goto A
x:
	z = Q
	goto y
z:
	m.StepsLeft = b
	return 0
B:
	base.MemoryFill(m, n, int32(0), T)
	goto C
D:
	at = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(at+U))) = n
	m.StepsLeft = b
	return f
}
func Fn2976(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var f, e, c, v, w, h, x, y, i, g, j, z, k, d, l, n int32
	var o, p, q, r, s, t, u, A int32
	var B int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if v&1 == 0 {
		goto b
	}
c:
	h = f << 4
	x = *(*int32)(unsafe.Add(a, uint32(e)+44))
	y = *(*int32)(unsafe.Add(a, uint32(e)+56))
	i = x + y
	if c == i {
		goto d
	}
	d = l0 + h
	l = 0
	n = c - f
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = d + (i-c)<<4
	p = 40
	q = d + p
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(o+p))) = r
	s = 32
	B = *(*int64)(unsafe.Add(a, uint32(d+s)))
	*(*int64)(unsafe.Add(a, uint32(o+s))) = B
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	t = l | r
	u = n + 1
	if u != 0 {
		d = d - 16
		l = t
		n = u
		goto e
	}
	if t&65280 == 0 {
		goto a
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A | 524288
a:
	m.StepsLeft = b
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + c*28
	goto c
d:
	g = l0 + h + 41
	j = c - f
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if z != 0 {
		goto f
	}
	k = j + 1
	if k != 0 {
		g = g - 16
		j = k
		goto g
	}
	goto a
	goto a
}
func Fn2991(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn2990(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + f
	if base.B2i32(f < 0) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn2993(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn2990(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + f
	if base.B2i32(f < 0) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn2994(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, p, q, r, e, f, g, j, k, s, t, u, v int32
	var w, x, l int32
	var y, z, A, B, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch p - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	v = Fn2990(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	m.StepsLeft = b
	return v
a:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch t - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y
	i = base.F64_convert_i32_s(s)
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + r
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g + f
	if base.B2i32(f < 0) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(u)
	i = B
	goto a
g:
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	h = z
	i = A
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn2997(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn2996(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g - f
	if base.B2i32(0 < f) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_sub(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn2998(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, o, p, q, e, f, g, j, k, r, s, t, u, v int32
	var w, l int32
	var x, y, z, A, h, i float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch o - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	u = Fn2996(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	m.StepsLeft = b
	return u
a:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch s - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x
	i = base.F64_convert_i32_s(r)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g - f
	if base.B2i32(0 < f) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_sub(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(t)
	i = A
	goto a
g:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	h = y
	i = z
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn2999(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, p, q, r, e, f, g, j, k, s, t, u, v int32
	var w, x, l int32
	var y, z, A, B, h, i float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch p - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	v = Fn2996(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	m.StepsLeft = b
	return v
a:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_sub(i, h)
	m.StepsLeft = b
	return l1 + 28
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch t - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y
	i = base.F64_convert_i32_s(s)
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + r
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	j = g - f
	if base.B2i32(0 < f) != base.B2i32(j < g) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_sub(base.F64_convert_i32_s(g), base.F64_convert_i32_s(f))
	k = 5
	goto j
f:
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	h = base.F64_convert_i32_s(u)
	i = B
	goto a
g:
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	h = z
	i = A
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3002(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, d, p, q, r, e, h, i, j, k, s, t, u, v, w int32
	var x, l int32
	var n int64
	var y, z, A, B, f, g float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch p - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	v = Fn3001(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	m.StepsLeft = b
	return v
a:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_mul(g, f)
	m.StepsLeft = b
	return l1 + 28
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch t - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	f = y
	g = base.F64_convert_i32_s(s)
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + r
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.I64_extend_i32_s(h) * base.I64_extend_i32_s(i)
	j = base.I32_wrap_i64(n)
	if base.I32_wrap_i64(int64(uint64(n)>>32)) != j>>31 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_mul(base.F64_convert_i32_s(h), base.F64_convert_i32_s(i))
	k = 5
	goto j
f:
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	f = base.F64_convert_i32_s(u)
	g = B
	goto a
g:
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	f = z
	g = A
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3003(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, d, q, r, s, e, h, i, j, k, t, u, v, w int32
	var x, y, l int32
	var n int64
	var z, A, B, C, f, g float64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch q - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	w = Fn3001(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	m.StepsLeft = b
	return w
a:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_mul(g, f)
	m.StepsLeft = b
	return l1 + 28
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch u - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto b
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch r - 4 {
	case 0:
		goto h
	case 1:
	default:
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	f = z
	g = base.F64_convert_i32_s(t)
	goto a
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + s
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.I64_extend_i32_s(h) * base.I64_extend_i32_s(i)
	j = base.I32_wrap_i64(n)
	if base.I32_wrap_i64(int64(uint64(n)>>32)) != j>>31 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	k = 4
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	m.StepsLeft = b
	return l1 + 28
i:
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_mul(base.F64_convert_i32_s(h), base.F64_convert_i32_s(i))
	k = 5
	goto j
f:
	C = *(*float64)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	f = base.F64_convert_i32_s(v)
	g = C
	goto a
g:
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	f = A
	g = B
	goto a
e:
	m.StepsLeft = b
	return 0
}
func Fn3076(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, g, q, r, d, h, i, s, t, u, c, v, w, j, x int32
	var k, l, y, n, z, o, p, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2963(m, f, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 11252440
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != s {
		c = 0
		goto c
	}
	if uint32(h) < 4 {
		c = 1
		goto c
	}
	m.StepsLeft = b - 1
	t = Fn4398(m, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
c:
	v = *(*int32)(unsafe.Add(a, _consts[76]))
	if v != 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if y != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	A = Fn2986(m, l0, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return A
e:
	if g != 10 {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	d = q + 8
	goto b
a:
	m.StepsLeft = b
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w
d:
	m.StepsLeft = b
	return o
j:
	if c == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if z == 1 {
		p = n
		goto i
	}
	o = n
	goto d
g:
	if j == 34 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	k = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = k
	m.StepsLeft = b
	return l1 + 28
l:
	k = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3086(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, e, g, q, r, d, h, i, s, t, u, c, v, w, j, x int32
	var k, l, y, n, z, o, p, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2963(m, f, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 11252440
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != s {
		c = 1
		goto c
	}
	if uint32(h) < 4 {
		c = 0
		goto c
	}
	m.StepsLeft = b - 1
	t = Fn4398(m, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t ^ 1
c:
	v = *(*int32)(unsafe.Add(a, _consts[76]))
	if v != 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if y != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	A = Fn2986(m, l0, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return A
e:
	if g != 10 {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	d = q + 8
	goto b
a:
	m.StepsLeft = b
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w
d:
	m.StepsLeft = b
	return o
j:
	if c == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if z == 1 {
		p = n
		goto i
	}
	o = n
	goto d
g:
	if j == 34 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	k = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = k
	m.StepsLeft = b
	return l1 + 28
l:
	k = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3242(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, e, l, n, u, f, o, g, p, v, w, c, x, y, z int32
	var A, d, B, h, C, D, i, q, E, F, j, G, r, H, s, I int32
	var J, K int32
	_ = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + t
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l == 12 {
		goto e
	}
	f = e
	o = l
f:
	if o != 10 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	p = g + 8
	v = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if v == 0 {
		c = p
		goto b
	}
	m.StepsLeft = b - 1
	Fn3243(m, g, k, l1, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = p
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + D
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if q&65280 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if G == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	s = H - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K + 28
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[158])))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, c, c, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = c
	goto g
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	f = n
	o = u
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3248(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, q, r, f, l, c, n, s, g, o, t, u, d, v, w int32
	var x, y, e, z, h, A, B, i, p, C, D int32
	_ = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + j
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if q == 0 {
		goto d
	}
	f = k
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n != 10 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	o = g + 8
	t = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if t == 0 {
		d = o
		goto a
	}
	m.StepsLeft = b - 1
	Fn3243(m, g, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = o
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + B
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if p&65280 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D + 28
d:
	m.StepsLeft = b - 1
	Fn2963(m, j, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = 11252440
		goto e
	}
b:
	m.StepsLeft = b
	return 0
a:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[158])))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, d, d, f)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = d
	goto g
f:
	if n != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn2963(m, l, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	d = c
	goto a
}
func Fn3252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, g, d, C, D, E, F, G, H, I, J, c, k, r, K, s int32
	var l, t, h, i, L, u, N, O, v, n, w, o, p, P, Q, e int32
	var R, S, T, x, U, y, V, z, A, j, W, X, q, Y, Z, f int32
	B = m.G0
	g = B - 16
	m.G0 = g
	d = l1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch C - 4 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	case 6:
		goto n
	}
	m.StepsLeft = b - 1
	G = Fn2959(m, l0, d, g+8, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	switch G - 4 {
	case 0:
		goto o
	default:
	case 2:
		goto p
	}
	f = 0
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
d:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if R&4 != 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = y + (V|e)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == -1 {
		goto s
	}
	j = A + y
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if e == W {
		goto t
	}
e:
	z = j + 12
	goto r
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(k+(r|K)<<2)))
	if s == -1 {
		goto g
	}
	l = s + k
	t = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if t == c {
		o = l
		goto h
	}
	h = l
	i = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(L != r) != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != N {
		goto i
	}
	m.StepsLeft = b - 1
	O = Fn6131(m, i+16, c+16, u)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		o = h
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v == -1 {
		goto g
	}
	n = v + k
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if w != c {
		h = n
		i = w
		goto u
	}
	o = n
h:
	p = o
v:
	if p != 0 {
		f = p
		goto a
	}
	m.StepsLeft = b - 1
	P = Fn2948(m, l0, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	f = P
	goto a
n:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	d = F + 8
	goto k
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	c = E
	goto f
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	e = D
	goto d
o:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = J
	goto d
p:
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = I
	goto f
b:
	m.StepsLeft = b
	return 0
g:
	p = 0
	goto v
c:
	m.StepsLeft = b - 1
	Y = Fn2946(m, l0, e)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	f = Y
	goto a
q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(S) <= uint32(e) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = T + e<<4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if U == 0 {
		goto c
	}
	f = x
	goto a
w:
	if q != 0 {
		f = q
		goto a
	}
	goto c
j:
	goto w
s:
	q = 0
	goto j
t:
	X = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if X == 0 {
		q = j
		goto j
	}
	goto e
	goto e
}
func Fn3278(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, d, r, f, s, t, e, u, v, g, w, x, h, j, y int32
	var c, z, k, A, l, B, n, C, o, p, D, E int32
	i = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if s == i {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + t
	m.StepsLeft = b - 1
	Fn3275(m, e, f, d+12)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + x
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if j&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	k = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == 26 {
		goto g
	}
	o = c
	p = l
h:
	if p&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return E + 28
d:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn4336(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if B&2 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = n
	p = C
	goto h
}
func Fn3286(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, h, t, u, d, v, w, i, x, y, e, z, j int32
	var A, k, B, C, D, f, E, l, F, n, G, H, I, g, J, o int32
	var K, p, L, N, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 12 {
		goto e
	}
	h = c
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 12 {
		goto g
	}
	i = d
h:
	m.StepsLeft = b - 1
	Fn3287(m, h, l0+t, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if z == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if E == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4336(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if J == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	p = K - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 56
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	i = w
	goto h
a:
	m.StepsLeft = b
	return 0
}
func Fn3309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, c, s, f, k, t, u, g, v, d, w, h, x int32
	var y, i, l, z, A, j, B, n, C, o, D, E, F int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 12 {
		goto e
	}
	c = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 10 {
		g = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = f + 8
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		g = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn4083(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = k
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if w == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + y
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if l&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if B == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	c = r
	goto f
a:
	m.StepsLeft = b - 1
	Fn4409(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = g
		goto g
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3315(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, c, s, f, k, t, u, g, v, d, w, h, x int32
	var y, i, l, z, A, j, B, n, C, o, D, E, F int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 12 {
		goto e
	}
	c = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 10 {
		g = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = f + 8
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		g = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn4083(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = k
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if w == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + y
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if l&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if B == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	c = r
	goto f
a:
	m.StepsLeft = b - 1
	Fn4411(m, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = g
		goto g
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, e, q, r, c, d, s, t, u, f, v, g, w, x, y int32
	var z, h, A, i, j, B, k, C, l, n, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 11252440
e:
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto f
	}
	c = l3
g:
	m.StepsLeft = b - 1
	d = Fn4392(m, e, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if t&6 == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if u == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	g = v - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, _consts[76]))
	if y != 0 {
		goto h
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if h != 18 {
		goto i
	}
	if d == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if B != 1 {
		l = j
		goto c
	}
	n = j
k:
	m.StepsLeft = b - 1
	D = Fn2986(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return D
d:
	e = l2
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 11252440
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
c:
	m.StepsLeft = b
	return l
l:
	if d != 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if C == 1 {
		n = k
		goto k
	}
	l = k
	goto c
i:
	if h == 34 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto n
	}
	i = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = i
	m.StepsLeft = b
	return l1 + 28
n:
	i = 2
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3387(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, e, n, o, g, p, q, r, i, j, s, h, k, t int32
	var f, u, v, w int32
	var x int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto e
	}
	if c == 0 {
		goto a
	}
	if e&65280 == 0 {
		f = d
		goto c
	}
	if e&255 != 10 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if s == 0 {
		f = j
		goto c
	}
	h = j
g:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	f = h
c:
	x = *(*int64)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = x
a:
	m.StepsLeft = b - 1
	v = Fn3383(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	m.StepsLeft = b
	return v
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if o&4097 != 0 {
		h = d
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q&-1008 == 0 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4321(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3402(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, e, g, h, s, c, i, j, t, u, d, v, w, k int32
	var l, x, f, y, n, z, o, A, B int32
	var C int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + r
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 12 {
		goto c
	}
	c = e
	i = g
d:
	if i&255 == 10 {
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	k = d
f:
	l = p + q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4336(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return l1 + 28
c:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	c = h
	i = s
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	k = u
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3451(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, e, s, t, f, u, h, v, i, w, x, y, c int32
	var j, z, A, B, C, D, k, E, F, G, l, H, I, g, J, n int32
	var K, o, L, N, O int32
	_ = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn4358(m, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != 0 {
		c = e
		j = e
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if u == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4336(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if z&10 != 0 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if A&16 == 0 {
		goto i
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = D
j:
	m.StepsLeft = b - 1
	Fn4473(m, k, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	l = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if J == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 28
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	j = r
	goto c
a:
	m.StepsLeft = b
	return 0
h:
	k = 11252608
	goto j
i:
	m.StepsLeft = b - 1
	B = Fn4126(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3467(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, d, s, h, i, j, e, t, u, v, f, w, c, k, l int32
	var x, y, z, A, B, n, C, D, g, E, o, F, p, G, H, I int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch s - 8 {
	case 0:
		j = d
		goto c
	default:
	case 2:
		goto f
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if E == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	p = F - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I + 28
e:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+44))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32, int32))(m, l, k, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	f = Fn4358(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	c = f
	k = f
	goto e
h:
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
c:
	e = l0 + q
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if t != 6 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	k = u
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if i != 8 {
		goto h
	}
	j = h + 8
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn3509(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 12 {
		goto e
	}
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3508(m, i, l0+s, 6, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn4336(m, f)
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
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3530(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 12 {
		goto e
	}
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3529(m, i, l0+s, 6, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn4336(m, f)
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
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3611(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, r, i, s, t, u, e, v, j, w, k, x, y, z int32
	var l, A, f, B, n, C, c, D, g, h, E, o, F, G, H int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 12 {
		goto e
	}
	i = d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3610(m, i, l0+s, 6, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 12 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
d:
	m.StepsLeft = b - 1
	Fn4336(m, f)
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
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	i = r
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn3643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, q, c, r, s, f, t, i, u, j, v, w int32
	var x, y, g, z, A, d, B, C, k, D, E, h int32
	var F, G int64
	l = m.G0
	e = l - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn2982(m, l0+4, o, e+12, p+q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + y
	F = *(*int64)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 10 {
		h = l1 + 28
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	d = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8494179, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = E + 28
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if t == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4336(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = x
	goto b
}
func Fn3655(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, e, h, k, u, l, v, w, x, y, c, n, o, z, f, p int32
	var A, i, g, d, q, B, r, C, D, E, F, G, H, I, J, s int32
	var K, j int32
	t = m.G0
	e = t - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	l = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if l == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&1 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if o == f {
		goto a
	}
	if n&4 == 0 {
		goto e
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn2575(m, c, D, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = G
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return j
d:
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 16
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8429930, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = y
		goto c
	}
b:
	m.StepsLeft = b
	return 0
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	I = m.T0[l].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	s = l0 + H
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = K + 28
	goto c
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p != 0 {
		goto g
	}
	i = o
h:
	g = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto j
	}
	if f != g {
		goto k
	}
	r = 1
l:
	if r != 0 {
		goto a
	}
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = A
	goto h
k:
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = C
	goto i
j:
	d = f
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 0
	if base.B2i32(d == q)|base.B2i32(i == d) != 0 {
		r = base.B2i32(d != q)
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d = B
	goto m
}
func Fn3693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, d, e, w, j, n, x, f, h, k, y, z, g, A, B int32
	var C, o, p, D, E, F, q, G, H, I, J, i, r, s, t, l int32
	var K, c int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u == 0 {
		goto d
	}
	d = l1
e:
	e = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch w - 6 {
	case 0:
		goto f
	default:
		c = e
	case 2:
		goto g
	}
a:
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b - 1
	Fn2956(m, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = 11252440
		goto e
	}
b:
	m.StepsLeft = b
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if i < 0 {
		goto h
	}
	l = i
i:
	if uint32(s) <= uint32(l) {
		c = e
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l+r)+16)))
	m.StepsLeft = b
	return base.B2i32(K == 48)
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+48))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, q, d, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = base.B2i32(I == 0)
	goto a
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j != 4 {
		goto j
	}
	p = d
k:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	i = D
	goto c
l:
	m.StepsLeft = b - 1
	E = Fn4350(m, f, 1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	i = E
	goto c
j:
	if j == 10 {
		goto m
	}
	f = d
	h = j
n:
	if 6 <= uint32(h) {
		goto o
	}
	o = h
p:
	if o != 4 {
		goto l
	}
	p = f
	goto k
m:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	f = n + 8
	h = x
	goto n
o:
	if h != 6 {
		c = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < y {
		c = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = 0
	m.StepsLeft = b - 1
	A = Fn4343(m, k+16, z, g, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 4 {
		c = e
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	o = C
	goto p
h:
	t = s + i
	if t < 0 {
		c = e
		goto a
	}
	l = t
	goto i
}
func Fn3702(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, j, q, r, s, t, c, u, v, w, e, f, x, k, l int32
	var y, n, z, A, B, C, g, h, D, o, E, i int32
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = l0 + 4
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn2982(m, j, r, d+12, s+t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	e = *(*int32)(unsafe.Add(a, uint32(w)+12))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) <= 12 {
		goto e
	}
	k = f - 1
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l) <= uint32(k) {
		goto f
	}
	n = k
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+n<<4)+11)))
	if A&2 == 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	B = Fn3703(m, l0, l1, f, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	i = B
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = v
	goto c
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if o&65280 != 0 {
		goto i
	}
j:
	i = l1 + 28
	goto c
e:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if int32(uint32(x)>>(uint(f<<1)%32))&64 != 0 {
		goto h
	}
	goto a
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if y&64 == 0 {
		goto a
	}
	n = l
	goto g
i:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	goto j
}
func Fn3709(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, o, p, q, r, c, s, t, f, u, h, v, i, w, x int32
	var y, z, g, d, A, B, C, j, D, E, k, F, l int32
	var G, H int64
	n = m.G0
	e = n - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn2982(m, l0+4, p, e+12, q+r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + z
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 10 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = d
a:
	l = l1 + 28
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
b:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if u == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	i = v - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4336(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = y
	goto f
e:
	G = *(*int64)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == 0 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if E == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	goto a
g:
	m.StepsLeft = b - 1
	Fn4605(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3733(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, d, s, t, c, u, i, j, k, v, w, x, y, l, n int32
	var z, o, h, A, B, C, D, p, f, E, F, G, H, I, q, J int32
	var K, L, g int32
	var N int64
	r = m.G0
	e = r - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 7 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l == 10 {
		goto f
	}
	o = d
	h = l
g:
	switch h {
	case 0:
		p = 8464064
		goto d
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 8:
		goto j
	}
	m.StepsLeft = b - 1
	D = Fn2802(m, h)
	a = m.M
	b = m.StepsLeft
	f = D
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8457563, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+12)) = -1
	H = *(*int32)(unsafe.Add(a, _consts[76]))
	if H != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if J != 1 {
		g = q
		goto c
	}
	m.StepsLeft = b - 1
	K = Fn2986(m, l0, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149697
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = N
	j = l0 + t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	m.StepsLeft = b - 1
	k = Fn4449(m, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b - 1
	w = Fn4445(m, k, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+y)+12)) = w
		g = l1 + 28
		goto c
	}
a:
	m.StepsLeft = b
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	h = z
	goto g
d:
	f = p
	goto b
i:
	p = 8477836
	goto d
h:
	f = 8481809
	goto b
j:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = C + 16
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = I
	goto c
}
func Fn3749(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, d, F, G, n, e, H, i, h, f, I, J, o, K, L, p int32
	var j, q, N, r, g, s, t, u, v, w, x, y, z, A, O, P int32
	var B, k, C, D, l, Q, R, E, S int32
	var T int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(H) < uint32(e) {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if P&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + e*28
a:
	B = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(e) < uint32(B) {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l&1 != 0 {
		goto f
	}
	E = l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, _consts[78])) = b
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c
	return S | 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if I&1 == 0 {
		goto h
	}
i:
	o = i << 4
	K = *(*int32)(unsafe.Add(a, uint32(h)+44))
	L = *(*int32)(unsafe.Add(a, uint32(h)+56))
	p = K + L
	if f == p {
		goto j
	}
	g = b + o
	s = 0
	t = f - i
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = g + (p-f)<<4
	v = 40
	w = g + v
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(u+v))) = x
	y = 32
	T = *(*int64)(unsafe.Add(a, uint32(g+y)))
	*(*int64)(unsafe.Add(a, uint32(u+y))) = T
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	z = s | x
	A = t + 1
	if A != 0 {
		g = g - 16
		s = z
		t = A
		goto k
	}
	if z&65280 == 0 {
		goto b
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O | 524288
b:
	goto a
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J + f*28
	goto i
j:
	j = b + o + 41
	q = f - i
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if N != 0 {
		goto l
	}
	r = q + 1
	if r != 0 {
		j = j - 16
		q = r
		goto m
	}
	goto b
d:
	k = e<<4 + b + 56
	C = e - B
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	D = C + 1
	if D != 0 {
		k = k + 16
		C = D
		goto n
	}
	goto e
f:
	Q = *(*int32)(unsafe.Add(a, _consts[56]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	E = R
	goto g
}
func Fn3764(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, d, j, k, t, c, l, n, u, o, e, p, v, w, f int32
	var x, y, g, z, A, B, C, D, E, F, G, h, H, q, I, r int32
	var J, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + s
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 12 {
		goto e
	}
	c = d
	l = j
f:
	switch l - 8 {
	case 0:
		o = c
		goto c
	default:
	case 2:
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn3201(m, c, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if H == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	r = I - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4336(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L + 28
c:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = v + w
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+36))
	m.StepsLeft = b - 1
	g = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, p, 2, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3765(m, e, p, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if u != 8 {
		goto h
	}
	o = n + 8
	goto c
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	c = k
	l = t
	goto f
a:
	m.StepsLeft = b
	return 0
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 15 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn3327(m, g, C, l1, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = 1
	goto b
}
func Fn3781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, e, k, A, c, B, f, C, l, n, i, j, o, p, D, E int32
	var q, g, r, h, s, F, G, d, H, I, t, J, u, v, K, w int32
	var L, x, y, N, O int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = l0 + z
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+8)))
	switch k - 8 {
	case 0:
		goto g
	case 1:
		goto a
	case 2:
		goto h
	default:
	}
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2957(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
a:
	d = 0
d:
	H = *(*int32)(unsafe.Add(b, _consts[76]))
	if H != 0 {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if t != 18 {
		goto j
	}
	if d != 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(b, _consts[157])))
	if K != 1 {
		x = v
		goto e
	}
	y = v
l:
	m.StepsLeft = a - 1
	N = Fn2986(m, l0, y)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	m.StepsLeft = a
	return N
h:
	F = *(*int32)(unsafe.Add(b, uint32(e)))
	e = F + 8
	goto f
g:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(b, uint32(l0+A)))
	if c == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(B)+16))
	if c == f {
		d = 1
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if C&1 != 0 {
		goto m
	}
	q = f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(q)+8))
	r = base.B2i32(g == c)
	if g == c {
		h = r
		goto b
	}
	if g != 0 {
		q = g
		goto n
	}
	h = r
b:
	s = h
o:
	d = s
	goto d
m:
	l = *(*int32)(unsafe.Add(b, uint32(f)+268))
	if l == 0 {
		goto p
	}
	n = l + 1
	i = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = n - 1
	o = 0
	p = base.B2i32(j != o)
	if j == o {
		h = p
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)+284))
	E = *(*int32)(unsafe.Add(b, uint32(D+i)))
	if E != c {
		n = j
		i = i + 4
		goto q
	}
	h = p
	goto b
p:
	s = 0
	goto o
c:
	m.StepsLeft = a
	return 0
i:
	I = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return I
e:
	m.StepsLeft = a
	return x
r:
	if d == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	L = int32(*(*uint8)(unsafe.Add(b, _consts[157])))
	if L == 1 {
		y = w
		goto l
	}
	x = w
	goto e
j:
	if t == 34 {
		goto r
	}
	J = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d != 0 {
		goto t
	}
	u = 2
u:
	*(*int32)(unsafe.Add(b, uint32(l0+J)+8)) = u
	m.StepsLeft = a
	return l1 + 28
t:
	u = 3
	goto u
k:
	m.StepsLeft = a
	return l1 + 56
s:
	m.StepsLeft = a
	return l1 + 56
}
func Fn3788(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, e, f, l, g, n, o, p, q, r, s, t, h, u, i int32
	var v, w, x, d, y, z, A, B, C, j int32
	_ = A
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g&65280 != 0 {
		goto d
	}
e:
	if g&255 != 11 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = c - 1
	r = Fn4107(m, b, q)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if t == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = c - 1
	Fn4336(m, v)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = x
f:
	m.G0 = b + 32
	m.StepsLeft = c
	return j
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2147483392
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	m.StepsLeft = c - 1
	A = Fn171(m, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = C + 28
		goto f
	}
b:
	m.StepsLeft = c
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	goto h
}
func Fn3823(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, d, j, k, l, y, z, h, e, n, A, o, c, p, q, B int32
	var r, i, C, D, E, F, s, f, G, H, I, t, J, u, K, L int32
	var g, N, O, v, P, w int32
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + j
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if l == 0 {
		goto d
	}
	h = l
	e = k
e:
	switch h - 8 {
	case 0:
		t = e
		goto b
	default:
		o = h
		c = e
	case 2:
		goto f
	}
g:
	if o == 8 {
		t = c
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 10 {
		goto h
	}
	r = c
	i = p
i:
	switch i {
	case 0:
		s = 8464064
		goto c
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 8:
		goto l
	}
	m.StepsLeft = b - 1
	F = Fn2802(m, i)
	a = m.M
	b = m.StepsLeft
	f = F
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4553(m, 8431018, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = I
n:
	m.G0 = d + 16
	m.StepsLeft = b
	return w
d:
	m.StepsLeft = b - 1
	Fn2963(m, j, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		z = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
		h = z
		e = 11252440
		goto e
	}
m:
	m.StepsLeft = b
	return 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + J
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	g = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if N&64 != 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O + 1
	v = 262
p:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = v
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = P + 28
	goto n
f:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = A
	c = n + 8
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	r = q + 8
	i = B
	goto i
c:
	f = s
	goto a
k:
	s = 8477836
	goto c
j:
	f = 8481809
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f = E + 16
	goto a
o:
	v = 6
	goto p
}
func Fn3864(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, g, c, q, d, h, i, r, f, s, t, j, u, v, k int32
	var w, l, x, y, z, A, n, B, o int32
	var C int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + p
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 10 {
		goto e
	}
	if uint32(g) < 2 {
		goto a
	}
	d = 0
	h = e
	i = e + 8
f:
	C = *(*int64)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + r
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == 0 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if v == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if x != 1 {
		o = l
		goto c
	}
	m.StepsLeft = b - 1
	y = Fn2986(m, l0, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return o
a:
	o = l1 + 28
	goto c
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	n = A - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4605(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if uint32(q) <= 1 {
		goto h
	}
	d = c
	h = c + 8
	i = c + 16
	goto f
g:
	m.StepsLeft = b - 1
	Fn4605(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto b
	}
d:
	m.StepsLeft = b
	return 0
}
func Fn3881(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, e, s, g, t, u, v, h, w, i, j, x, k, c, l, n int32
	var o, y, f, p, z, d, A, q, B, C int32
	var D int64
	r = m.G0
	e = r - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = s & -4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if t != 1 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch u {
	case 0:
		goto d
	case 1:
		goto b
	default:
	}
a:
	m.StepsLeft = b - 1
	j = Fn2961(m, e+12, g, 3, l1, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	if j != 0 {
		goto f
	}
	k = 11252440
g:
	c = k
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l&65280 == 0 {
		d = c
		goto c
	}
	if l&255 == 10 {
		goto i
	}
	f = c
j:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
	d = f
c:
	D = *(*int64)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(q))) = D
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	m.StepsLeft = b
	return C + 28
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = *(*int32)(unsafe.Add(a, uint32(w+g+4)))
	if i != 0 {
		c = i
		goto h
	}
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = 1
	if uint32(h) < uint32(v&15-h) {
		goto a
	}
	goto b
e:
	m.StepsLeft = b
	return 0
f:
	k = j
	goto g
i:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = n + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if y == 0 {
		d = o
		goto c
	}
	f = o
	goto j
}
func Fn3910(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, t, c, u, v, g, w, x, e, y, z, A, l, n, B int32
	var o, h, C, D, E, F, p, f, G, H, i, j, I, k, J, q int32
	var K, r, L, N, O int32
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + t
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch u - 8 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 10 {
		goto i
	}
	o = c
	h = l
j:
	switch h {
	case 0:
		p = 8464064
		goto b
	default:
	case 2:
		goto k
	case 3:
		goto l
	case 8:
		goto m
	}
	m.StepsLeft = b - 1
	F = Fn2802(m, h)
	a = m.M
	b = m.StepsLeft
	f = F
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4553(m, 8457621, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + H
	j = 0
d:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if J == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	r = K - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return O + 28
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	c = A + 8
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + v
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&64 != 0 {
		i = g
		j = 6
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	i = g
	j = 262
	goto d
i:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	h = B
	goto j
b:
	f = p
	goto a
l:
	p = 8477836
	goto b
k:
	f = 8481809
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f = E + 16
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3922(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, c, r, f, g, s, h, t, i, u, v, w, d, x, y int32
	var j, z, k, l, A, n, B, o, p, C, D int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r - 7 {
	case 0:
		i = c
		goto b
	default:
		h = c
	case 3:
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn3920(m, h, e, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
f:
	x = *(*int32)(unsafe.Add(a, _consts[76]))
	if x != 0 {
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto h
	}
	if d != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if A != 1 {
		o = l
		goto c
	}
	p = l
j:
	m.StepsLeft = b - 1
	C = Fn2986(m, l0, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return C
b:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	v = Fn3919(m, u, e, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if s == 7 {
		i = g
		goto b
	}
	h = g
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return o
k:
	if d == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if B == 1 {
		p = n
		goto j
	}
	o = n
	goto c
h:
	if j == 34 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto m
	}
	k = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = k
	m.StepsLeft = b
	return l1 + 28
m:
	k = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3923(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, d, q, r, s, t, u, c, v, e, w, g, x, h, y int32
	var z, A, B, i, C, j, k, D, l, E, n, o, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + p
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 7 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3920(m, d, f, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if w == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[76]))
	if A != 0 {
		goto f
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if D != 1 {
		n = k
		goto c
	}
	o = k
i:
	m.StepsLeft = b - 1
	F = Fn2986(m, l0, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	s = Fn3919(m, r, f, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		c = s
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
c:
	m.StepsLeft = b
	return n
j:
	if c == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if E == 1 {
		o = l
		goto i
	}
	n = l
	goto c
g:
	if i == 34 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	j = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = j
	m.StepsLeft = b
	return l1 + 28
l:
	j = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3928(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, r, c, s, f, g, t, h, u, i, v, w, x, d, y int32
	var z, j, A, k, l, B, n, C, o, p, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s - 7 {
	case 0:
		i = c
		goto b
	default:
		h = c
	case 3:
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn3920(m, h, e, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
f:
	y = *(*int32)(unsafe.Add(a, _consts[76]))
	if y != 0 {
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto h
	}
	if d != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	B = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if B != 1 {
		o = l
		goto c
	}
	p = l
j:
	m.StepsLeft = b - 1
	D = Fn2986(m, l0, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return D
b:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	w = Fn3919(m, v, e, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if t == 7 {
		i = g
		goto b
	}
	h = g
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
c:
	m.StepsLeft = b
	return o
k:
	if d == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if C == 1 {
		p = n
		goto j
	}
	o = n
	goto c
h:
	if j == 34 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto m
	}
	k = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = k
	m.StepsLeft = b
	return l1 + 28
m:
	k = 3
	goto n
i:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3934(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, f, g, e, h, r, s, d, i, t, u, v, c, w, x, j int32
	var y, k, l, z, n, A, o, p, B, C int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + q
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if h != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2963(m, g, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 11252440
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i != t {
		c = 0
		goto c
	}
	if uint32(i) < 4 {
		c = 1
		goto c
	}
	m.StepsLeft = b - 1
	u = Fn4398(m, f, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
c:
	w = *(*int32)(unsafe.Add(a, _consts[76]))
	if w != 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if z != 1 {
		o = l
		goto d
	}
	p = l
i:
	m.StepsLeft = b - 1
	B = Fn2986(m, l0, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return B
e:
	if h != 10 {
		d = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	d = r + 8
	goto b
a:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x
d:
	m.StepsLeft = b
	return o
j:
	if c == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if A == 1 {
		p = n
		goto i
	}
	o = n
	goto d
g:
	if j == 34 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	k = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = k
	m.StepsLeft = b
	return l1 + 28
l:
	k = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3935(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, e, f, s, g, h, i, j, t, u, v, c, w, x, k int32
	var y, l, n, z, o, A, p, q, B, C int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + r
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e == 10 {
		goto d
	}
	g = d
	h = e
e:
	i = h & 255
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if i != t {
		c = 0
		goto a
	}
	if uint32(i) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn4398(m, g, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = u
a:
	w = *(*int32)(unsafe.Add(a, _consts[76]))
	if w != 0 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k != 18 {
		goto g
	}
	if c != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if z != 1 {
		p = n
		goto c
	}
	q = n
i:
	m.StepsLeft = b - 1
	B = Fn2986(m, l0, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.StepsLeft = b
	return B
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	g = f + 8
	h = s
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x
c:
	m.StepsLeft = b
	return p
j:
	if c == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	A = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if A == 1 {
		q = o
		goto i
	}
	p = o
	goto c
g:
	if k == 34 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto l
	}
	l = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = l
	m.StepsLeft = b
	return l1 + 28
l:
	l = 3
	goto m
h:
	m.StepsLeft = b
	return l1 + 56
k:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4004(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3447(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 11252440
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 0
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v == 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn2986(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4005(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3447(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 11252440
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 0
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v == 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn2986(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4007(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3447(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 11252440
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 1
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v != 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn2986(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4008(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, p, q, f, i, r, s, c, t, u, v, j, w, x int32
	var g, y, k, z, l, A, B, n, C, D, E, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if h&6 != 0 {
		goto d
	}
	f = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3447(m, d, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 11252440
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t == 7 {
		goto f
	}
	j = 1
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	if j == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if C == 1 {
		goto i
	}
	o = n
j:
	m.StepsLeft = b
	return o
d:
	if h == 2 {
		goto k
	}
	e = l0 + d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p != 10 {
		c = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	c = q + 8
	goto a
k:
	c = l0 + d
	goto a
e:
	if i != 10 {
		c = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	c = r + 8
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	j = base.B2i32(v != 0)
	goto g
h:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b - 1
	D = Fn2986(m, l0, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = D
	goto j
}
func Fn4085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, e, h, c, f, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A int32
	g = m.G0
	d = g - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 != 0 {
		goto d
	}
	c = d
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if f&65280 != 0 {
		goto f
	}
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if j&1 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4411(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n != 5 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if p&32 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn4084(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	c = l2
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	goto g
h:
	m.StepsLeft = b - 1
	Fn4409(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	u = Fn2932(m, l0, l1, int32(uint32(t)>>31))
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	if c != d {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4337(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn4337(m, l1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
}
func Fn4111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var j, a, d, k, l, n, e, f, o, g, h, p, i, q, r int32
	j = m.G0
	a = j - 96
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 48
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = l4
	if l3 != 0 {
		goto d
	}
	d = a + 80
e:
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = l6
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l2
	m.StepsLeft = c - 1
	k = Fn4109(m, a+32, a+12)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[76]))
	if n != 0 {
		goto b
	}
	e = 8581403
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if f != 0 {
		goto f
	}
	g = e
	h = e
g:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(a))) = g
	i = 16
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = p + i
	m.StepsLeft = c - 1
	Fn4547(m, i, 8426689, a)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = l3
	goto e
b:
	if l3 == 0 {
		goto h
	}
c:
	m.G0 = a + 96
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
f:
	o = *(*int32)(unsafe.Add(b, uint32(f)+4))
	g = o + 16
	h = 8550478
	goto g
h:
	m.StepsLeft = c - 1
	Fn4337(m, a+80)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, t, h, c, k, l, n, u, v, o, e, w, p, q, f, r int32
	var i, s, x, y, d, z, A, B, C, j int32
	_ = B
	g = 0
	t = m.G0
	h = t - 16
	m.G0 = h
	c = g
	k = l1 + 12
	l = -1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = l + 1
	u = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(u) <= uint32(n) {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(k)))
	o = *(*int32)(unsafe.Add(b, uint32(v)+8))
	m.StepsLeft = a - 1
	e = Fn4158(m, l0, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if e == 0 {
		j = g
		goto d
	}
	p = 7
	if e&p != 0 {
		goto h
	}
	q = 0
i:
	if q != 0 {
		i = 8500524
		goto a
	}
	f = c | e
	r = 96
	if f&r == r {
		goto j
	}
	switch l0 {
	case 0, 3:
		goto e
	default:
		d = f
	}
b:
	if d == 0 {
		j = g
		goto d
	}
	if e&c == 0 {
		c = d
		k = k + 4
		l = n
		goto f
	}
	z = *(*int32)(unsafe.Add(b, _consts[160]))
	A = *(*int32)(unsafe.Add(b, uint32(o<<2)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(b, uint32(h))) = A
	m.StepsLeft = a - 1
	B = Fn2795(m, z, 0, 8500445, h)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	j = g
d:
	m.G0 = h + 16
	m.StepsLeft = a
	return j
g:
	j = c
	goto d
c:
	m.StepsLeft = a
	return 0
a:
	s = 0
	x = *(*int32)(unsafe.Add(b, _consts[160]))
	m.StepsLeft = a - 1
	Fn2776(m, x, i, s)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	d = s
	goto b
h:
	q = c & p
	goto i
e:
	if c&7168 == 0 {
		d = f
		goto b
	}
	if e&7168 == 0 {
		d = f
		goto b
	}
	i = 8500524
	goto a
j:
	switch l0 {
	case 0:
	case 1:
		i = 8496323
		goto a
	default:
		d = f
		goto b
	case 3:
		goto e
	}
	i = 8389212
	goto a
}
func Fn4169(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, B, C, ac, D, E, F, o, p, q, r, ad, ae, G, H, s int32
	var af, ag, e, I, J, ah, K, L, N, t, u, v, w, ai, aj, O int32
	var P, x, Q, R, ak, c, h, al, k, am, l, an, n, ao, y, g int32
	var S, T, U, V, z, W, X, Y, A, Z, aa, ap, i, f, aq, j int32
	var ar, ab, as, at, au int32
	if l1 == 0 {
		c = l0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+256))
	ac = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if d == ac {
		goto f
	}
	e = d
	I = B
g:
	J = *(*int32)(unsafe.Add(a, uint32(I)+260))
	ah = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if e != ah {
		c = l0
		goto a
	}
	K = 16
	L = l0 + K
	N = J + K
	if L == N {
		goto h
	}
	t = L
	u = N
	v = e
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto j
	}
	w = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[154]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[154]))))
	if O == P {
		t = t + w
		u = u + w
		v = v - w
		goto i
	}
	x = O - P
d:
	if x != 0 {
		c = l0
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 0 {
		c = l0
		goto a
	}
	R = Q
k:
	ak = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c = ak
a:
	h = c + 16
	if h&3 == 0 {
		g = h
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if al == 0 {
		goto l
	}
	k = c + 17
	if k&3 == 0 {
		g = k
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if am == 0 {
		i = k
		goto c
	}
	l = c + 18
	if l&3 == 0 {
		g = l
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if an == 0 {
		i = l
		goto c
	}
	n = c + 19
	if n&3 == 0 {
		g = n
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ao == 0 {
		i = n
		goto c
	}
	y = c + 20
	if y&3 != 0 {
		i = y
		goto c
	}
	g = y
b:
	S = g - 5
	T = g - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 4
	V = S + U
	z = T + U
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = z
		goto m
	}
	Y = V
	A = z
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ap != 0 {
		Y = aa
		A = A + Z
		goto n
	}
	i = aa
c:
	f = i - h
o:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != aq {
		goto p
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if at&64 == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return c
f:
	D = 16
	E = l0 + D
	F = C + D
	if E == F {
		goto s
	}
	o = E
	p = F
	q = d
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto u
	}
	r = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[154]))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[154]))))
	if G == H {
		o = o + r
		p = p + r
		q = q - r
		goto t
	}
	s = G - H
e:
	if s == 0 {
		R = l1
		goto k
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = ag
	I = af
	goto g
s:
	s = 0
	goto e
u:
	s = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto e
h:
	x = 0
	goto d
j:
	x = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto d
l:
	f = 0
	goto o
p:
	m.StepsLeft = b - 1
	j = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	ab = j + 16
	if f != 0 {
		goto w
	}
x:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ab))) = uint8(as)
	m.StepsLeft = b
	return j
v:
	m.StepsLeft = b
	return 0
w:
	base.MemoryCopy(m, ab, h, f)
	goto x
q:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
	goto r
}
func Fn4202(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, K, L, e, i, u, v, N, w, O, P, Q, f, n, x, R int32
	var y, S, T, U, j, z, A, V, B, W, g, X, C, o, p, Y int32
	var D, Z, aa, q, E, k, ab, ac, F, h, r, s, ad, G, ae, af int32
	var t, H, ag, ah, I, ai, aj, J, ak, l, c int32
	d = 0
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if K != 64 {
		c = d
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if L == 6 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8487140, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	c = 1
	goto a
e:
	l = 6
	goto b
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+256))
	N = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if i == N {
		goto j
	}
	f = i
	n = u
k:
	x = *(*int32)(unsafe.Add(a, uint32(n)+260))
	R = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if R == f {
		goto l
	}
	j = f
	z = n
m:
	A = *(*int32)(unsafe.Add(a, uint32(z)+80))
	V = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if j != V {
		goto f
	}
	B = 16
	m.StepsLeft = b - 1
	W = Fn4385(m, e+B, j, A+B, j)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto f
	}
	g = 3
d:
	m.StepsLeft = b - 1
	Fn4278(m, g)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	switch g - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		c = d
		goto a
	default:
	}
	m.StepsLeft = b - 1
	I = Fn4200(m, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if aj&64 != 0 {
		goto p
	}
	J = 262
q:
	l = J
	goto b
j:
	w = 16
	m.StepsLeft = b - 1
	O = Fn4385(m, e+w, i, v+w, i)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		P = *(*int32)(unsafe.Add(a, _consts[1]))
		Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
		f = Q
		n = P
		goto k
	}
	g = 1
	goto d
l:
	y = 16
	m.StepsLeft = b - 1
	S = Fn4385(m, e+y, f, x+y, f)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		T = *(*int32)(unsafe.Add(a, _consts[1]))
		U = *(*int32)(unsafe.Add(a, uint32(e)+12))
		j = U
		z = T
		goto m
	}
	g = 2
	goto d
f:
	g = 0
	goto d
c:
	m.StepsLeft = b
	return 0
o:
	F = *(*int32)(unsafe.Add(a, _consts[162]))
	if F == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if h == 0 {
		c = d
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[140]))
	if s == r {
		t = r
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if ad&64 != 0 {
		t = r
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[162]))
	if G == 0 {
		goto r
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	t = base.B2i32(af&2 == 0)
g:
	H = t
s:
	if H == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ag&64 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
	l = 262
	goto b
n:
	C = *(*int32)(unsafe.Add(a, _consts[162]))
	if C == 0 {
		c = d
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[140]))
	if p == o {
		q = o
		goto h
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if Y&64 != 0 {
		q = o
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[162]))
	if D == 0 {
		goto t
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	q = base.B2i32(aa&2 == 0)
h:
	E = q
u:
	if E == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ab&64 != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	l = 262
	goto b
t:
	Z = *(*int32)(unsafe.Add(a, uint32(p)+8))
	E = base.B2i32(Z != 0)
	goto u
r:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	H = base.B2i32(ae != 0)
	goto s
p:
	J = 6
	goto q
}
func Fn4206(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, i, j, k, l, g, n, o, p, q, r, s, t int32
	var h, u, v, w int32
	_ = n
	e = 0
	if l0 == e {
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	switch f - 68 {
	case 0:
		goto e
	case 1, 2:
		goto d
	case 3:
		goto f
	default:
	}
	if f != 132 {
		goto d
	}
	c = l0 + 12
	d = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(i) <= uint32(d) {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4206(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = c + 4
	d = d + 1
	goto g
a:
	m.StepsLeft = a
	return
c:
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	if base.B2i32(h == 281)|base.B2i32(h == 542) != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if u != 1 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, _consts[164])))
	if v&1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4547(m, 64, 8388628, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = a - 1
	Fn4208(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, _consts[142])) = q
	m.StepsLeft = a - 1
	Fn4207(m, 0, l0, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, _consts[142])) = s
	goto c
e:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, _consts[142])) = l
	g = 0
	m.StepsLeft = a - 1
	n = Fn4205(m, g, l0, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		*(*int32)(unsafe.Add(b, _consts[142])) = p
		goto c
	}
b:
	m.StepsLeft = a
	return
}
func Fn4224(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, p, B, q, r, d, s, t, e, h, C, f, D, i, E int32
	var j, k, l, u, v, w, n, x, o, y, z, F, G, H, I, J int32
	var K, A int32
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[140]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == g {
		goto d
	}
	r = p
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+56))
	s = 0
	if s < d {
		goto f
	}
	t = s
g:
	e = g
	h = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != t {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d + 1
	y = *(*int32)(unsafe.Add(a, _consts[165]))
	if y <= d {
		goto j
	}
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if I&64 == 0 {
		goto l
	}
m:
	K = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(K+d<<2))) = l0
	A = d
n:
	m.StepsLeft = b
	return A<<4 + 48
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	q = Fn4510(m, l0+16, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	r = q
	goto e
f:
	t = d
	goto g
a:
	A = e
	goto n
i:
	C = *(*int32)(unsafe.Add(a, uint32(c)+76))
	f = *(*int32)(unsafe.Add(a, uint32(C+h)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if D != r {
		goto b
	}
	if l0 == f {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != E {
		goto b
	}
	j = 0
	if i == j {
		o = j
		goto c
	}
	k = f + 16
	l = l0 + 16
	u = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v == w {
		goto p
	}
	o = v - w
c:
	if o == 0 {
		goto a
	}
b:
	e = e + 1
	h = h + 4
	goto h
p:
	n = 1
	x = u - n
	if x != 0 {
		k = k + n
		l = l + n
		u = x
		goto o
	}
	o = j
	goto c
j:
	z = y + 16
	*(*int32)(unsafe.Add(a, _consts[165])) = z
	F = *(*int32)(unsafe.Add(a, uint32(c)+76))
	m.StepsLeft = b - 1
	G = Fn4611(m, F, z<<2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = G
		goto k
	}
	m.StepsLeft = b
	return 0
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + 1
	goto m
}
func Fn4272(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, k, l, B, n, o, p, q, e, r, d, C, s, f int32
	var g, h, i, D, E, t, u, j, v, F, G, H, I, w, J int32
	var x, y int64
	z = m.G0
	c = z - 32
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if A&64 != 0 {
		goto c
	}
	n = l0
	o = l0 + 8
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = p + 16
	e = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, uint32(r)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if d == C {
		goto f
	}
g:
	v = e + 8
	if uint32(v) < uint32(o) {
		e = v
		goto e
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = k + 4
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	n = l
	o = l + B<<3
	goto d
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x
	m.StepsLeft = b - 1
	F = Fn4167(m, c+16, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	m.StepsLeft = b - 1
	H = Fn4167(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	w = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + w
	*(*int32)(unsafe.Add(a, uint32(c))) = H + w
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8432063, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = r + 16
	if s == q {
		goto i
	}
	f = s
	g = q
	h = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto k
	}
	i = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[154]))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[154]))))
	if t == u {
		f = f + i
		g = g + i
		h = h - i
		goto j
	}
	j = t - u
b:
	if j == 0 {
		goto h
	}
	goto g
i:
	j = 0
	goto b
k:
	j = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn4323(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var g, h, o, p, c, q, d, i, r, e, s, t, j, k, u, v int32
	var w, x, y, f, l, z, A, n, B, C, D int32
	_, _, _, _, _ = s, u, x, z, B
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g & 1023
	h = int32(uint32(g)>>10) & 1048575
	o = *(*int32)(unsafe.Add(a, _consts[148]))
	if 524288 <= uint32(o) {
		p = *(*int32)(unsafe.Add(a, _consts[149]))
		c = p + h<<2
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if q&-4 != l0 {
			d = c
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				i = d + 2097152
				r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
				if l0 != r&-4 {
					d = i
					continue
				}
				break
				break
			}
			e = i
		} else {
			e = c
		}
		s = 11253752
		t = *(*int32)(unsafe.Add(a, _consts[150]))
		j = 2
		k = 1
		*(*int32)(unsafe.Add(a, uint32(e))) = t<<(uint(j)%32) | k
		u = 11253768
		v = *(*int32)(unsafe.Add(a, _consts[151]))
		*(*int32)(unsafe.Add(a, _consts[151])) = v - k
		w = *(*int32)(unsafe.Add(a, _consts[149]))
		*(*int32)(unsafe.Add(a, _consts[150])) = (e - w) >> (uint(j) % 32)
		m.StepsLeft = b
		return
	}
	x = 11253744
	y = *(*int32)(unsafe.Add(a, _consts[149]))
	f = 2
	l = y + h<<(uint(f)%32)
	z = 11253752
	A = *(*int32)(unsafe.Add(a, _consts[150]))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = A<<(uint(f)%32) | n
	B = 11253768
	C = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = C - n
	D = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, _consts[150])) = (l - D) >> (uint(f) % 32)
	m.StepsLeft = b
	return
}
func Fn4364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, l, f, n, o, g, p, q, r, s, h, t, u int32
	var v, w, x, i, c int32
	j = m.G0
	d = j - 16
	m.G0 = d
	e = -1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch k - 3 {
	case 0:
		goto d
	case 1, 2:
		goto e
	case 3:
		goto f
	case 4, 6:
		c = e
		goto a
	case 5:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	c = i
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, h, l1, 19)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[76]))
	c = 0 - (base.B2i32(v == -1) | base.B2i32(x != 0))
	goto a
c:
	c = 0
	goto a
f:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(l)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 58 <= n {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	g = Fn4343(m, f+16, o, l1, l1, 1, 0, d+15)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	if g == 0 {
		c = e
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if q != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8505899, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[76]))
	if s != 0 {
		c = e
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	c = e
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn4374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, i, l, j, n, c, o, w, x, p, y, z, A, B, q, e int32
	var f, k, r, s, g, t, C, D, u, E, F, G, H, h, v int32
	d = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch i - 2 {
	case 0:
		e = l1
		f = d
		goto b
	case 1:
		q = l1
		goto d
	default:
	}
	if i != 10 {
		c = l1
		o = i
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = l + 8
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	switch n - 2 {
	case 0:
		e = j
		f = d
		goto b
	case 1:
		q = j
		goto d
	default:
		c = j
		o = n
	}
i:
	if o != 8 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	p = *(*int32)(unsafe.Add(a, uint32(x)+92))
	if p == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	y = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, 15, l0, c, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
e:
	m.StepsLeft = b - 1
	A = Fn4375(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = c
	f = A
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch k - 2 {
	case 0:
		h = d
		goto c
	case 1:
		goto g
	default:
	}
	if k == 10 {
		goto j
	}
	g = l2
	t = k
k:
	if t != 8 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	u = *(*int32)(unsafe.Add(a, uint32(D)+92))
	if u == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	E = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, 15, l0, e, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
h:
	m.StepsLeft = b - 1
	G = Fn4375(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
c:
	if f == h {
		goto l
	}
	v = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
f:
	m.StepsLeft = b
	return 0
d:
	e = q
	f = 1
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	h = 1
	goto c
j:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	switch s - 2 {
	case 0:
		h = d
		goto c
	case 1:
		goto g
	default:
	}
	g = r + 8
	t = s
	goto k
l:
	v = 2
	goto m
}
func Fn4387(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, e, I, k, o, p, f, q, g, J, r, s, t, u, h, K int32
	var L, v, w, x, N, O, l, c, d, n, y, z, i, A, j, P int32
	var B, C, D, E, Q, R, F, S, T, U, G, V int32
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if H == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn4361(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L == 6 {
		goto e
	}
	v = h
	w = h
f:
	m.StepsLeft = b - 1
	x = Fn4361(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = v
	c = w
	d = x
	n = x
g:
	y = 16
	z = l + y
	i = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = n + y
	j = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if z == A {
		goto h
	}
	P = base.B2i32(uint32(i) < uint32(j))
	if uint32(i) < uint32(j) {
		goto i
	}
	B = j
j:
	m.StepsLeft = b - 1
	C = Fn6131(m, z, A, B)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto k
	}
	D = base.B2i32(uint32(j) < uint32(i)) - P
l:
	E = D
m:
	if c == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	F = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	G = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return E
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = h
	c = h
	d = 0
	n = O
	goto g
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if I != 6 {
		v = e
		w = 0
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == e {
		goto n
	}
	o = 16
	p = e + o
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = k + o
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if p == q {
		goto o
	}
	J = base.B2i32(uint32(f) < uint32(g))
	if uint32(f) < uint32(g) {
		goto p
	}
	r = g
q:
	m.StepsLeft = b - 1
	s = Fn6131(m, p, q, r)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto r
	}
	t = base.B2i32(uint32(g) < uint32(f)) - J
s:
	u = t
t:
	m.StepsLeft = b
	return u
n:
	m.StepsLeft = b
	return 0
o:
	u = 0
	goto t
p:
	r = f
	goto q
r:
	t = s
	goto s
a:
	m.StepsLeft = b
	return 0
h:
	E = 0
	goto m
i:
	B = i
	goto j
k:
	D = C
	goto l
}
func Fn4388(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, e, R, k, y, z, f, A, g, S, B, l, n, o, p, T int32
	var U, C, D, q, h, V, W, E, F, G, X, Y, r, c, d, s int32
	var H, I, i, J, j, Z, K, t, u, v, w, aa, ab, L, N, x int32
	var ac, ad, O, ae, af, ag, P, ah int32
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Q == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	h = Fn4361(m, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if W == 6 {
		goto g
	}
	E = h
	F = h
h:
	m.StepsLeft = b - 1
	G = Fn4361(m, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = E
	c = F
	d = G
	s = G
i:
	H = 16
	I = r + H
	i = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = s + H
	j = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if I == J {
		goto j
	}
	Z = base.B2i32(uint32(i) < uint32(j))
	if uint32(i) < uint32(j) {
		goto k
	}
	K = j
l:
	t = I
	u = J
	v = K
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto n
	}
	w = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[154]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[154]))))
	if L == N {
		t = t + w
		u = u + w
		v = v - w
		goto m
	}
	x = L - N
d:
	if c == 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&64 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	O = ad - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	P = ag - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return x
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = h
	c = h
	d = 0
	s = Y
	goto i
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if R != 6 {
		E = e
		F = 0
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == e {
		goto o
	}
	y = 16
	z = e + y
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = k + y
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if z == A {
		goto p
	}
	S = base.B2i32(uint32(f) < uint32(g))
	if uint32(f) < uint32(g) {
		goto q
	}
	B = g
r:
	l = z
	n = A
	o = B
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto t
	}
	p = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[154]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[154]))))
	if C == D {
		l = l + p
		n = n + p
		o = o - p
		goto s
	}
	q = C - D
e:
	m.StepsLeft = b
	return q
o:
	m.StepsLeft = b
	return 0
p:
	q = 0
	goto e
q:
	B = f
	goto r
t:
	q = base.B2i32(uint32(g) < uint32(f)) - S
	goto e
a:
	m.StepsLeft = b
	return 0
j:
	x = 0
	goto d
k:
	K = i
	goto l
n:
	x = base.B2i32(uint32(j) < uint32(i)) - Z
	goto d
}
func Fn4417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, i, d, j, k, s, l, t, u, v, w, n, c, o int32
	var p, q, f, r, x, y, z, A, B int32
	g = 16
	h = l0 + g
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = h + e
	d = g
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = l0 + d
	if uint32(j) < uint32(i) {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if A&64 == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return l0
b:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k)+uint32(_consts[154]))))
	if k == s {
		d = d + 1
		goto a
	}
	l = e&-8 + 24
	if l1 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	v = Fn4609(m, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	n = 22
	c = v
g:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	o = 16
	p = c + o
	q = d - o
	if q != 0 {
		goto h
	}
i:
	f = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = l0 + f
	if uint32(r) < uint32(i) {
		goto k
	}
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(p+e))) = uint8(z)
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a - 1
	t = Fn4614(m, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		n = 150
		c = t
		goto g
	}
f:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, p, h, q)
	goto i
k:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(y)
	f = f + 1
	goto j
c:
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = B + 1
	goto d
}
func Fn4423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var e, q, d, f, g, n, o, p, c, i, j, k, l, r, s, t int32
	var u, v, h int32
	e = 0
	q = m.G0
	d = q - 1024
	m.G0 = d
	if uint32(l3-l0) <= uint32(l2-1) {
		h = e
		goto a
	}
	f = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 1024 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f+d))) = l2 + 1
	f = f + 4
	goto b
a:
	m.G0 = d + 1024
	m.StepsLeft = a
	return h
c:
	g = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = g - 1
	if !(n < 0) {
		v = int32(*(*uint8)(unsafe.Add(b, uint32(g+(l1-1)))))
		*(*int32)(unsafe.Add(b, uint32(d+v<<2))) = g
		g = n
		goto d
	}
	o = l3
	p = l2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = o - p
	if uint32(c) < uint32(l0) {
		h = e
		goto a
	}
	i = l2
	j = c
	k = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto g
	}
	l = 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if r == s {
		i = i - l
		j = j + l
		k = k + l
		goto f
	}
	if l0 == c {
		h = e
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c-1))))
	u = *(*int32)(unsafe.Add(b, uint32(d+t<<2)))
	o = c
	p = u
	goto e
g:
	h = c
	goto a
}
func Fn4436(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, q, g, r, s, t, u, v, h, i, w, j, k, l, c int32
	var d, e, x, n, y, o, z, A int32
	var B int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = p << 5
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if r&128 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn4609(m, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = u
c:
	i = q<<2 + g
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w & -5
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = h + j<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l - j<<1
	c = k
	d = l
	e = g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(x) {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if z&128 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn4437(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	s = Fn4614(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = s
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	n = 8
	y = *(*int32)(unsafe.Add(a, uint32(e+n)))
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	o = 16
	*(*int32)(unsafe.Add(a, uint32(c+o))) = d
	*(*int32)(unsafe.Add(a, uint32(c+n))) = y
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	c = c + 24
	d = d + 1
	e = e + o
	goto d
f:
	m.StepsLeft = b - 1
	Fn6156(m, i)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn4447(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, o, c, j, k, p, q, e, f, l, r, s, t, u, n int32
	var d, g, v int32
	h = *(*int32)(unsafe.Add(a, _consts[166]))
	i = h + l0*12
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c = o
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if l0 != c {
			j = c * 12
			k = h + j
			p = *(*int32)(unsafe.Add(a, uint32(k)+8))
			*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
			q = *(*int32)(unsafe.Add(a, _consts[166]))
			e = q + j
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 4294967293 < uint32(f-1) {
			} else {
				l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
				if l == 255 {
				} else {
					r = l - 1
					*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(r)
				}
			}
			*(*int32)(unsafe.Add(a, uint32(e))) = 0
			s = *(*int32)(unsafe.Add(a, uint32(e)+8))
			if c != s {
				m.StepsLeft = b - 1
				Fn4447(m, c)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			t = *(*int32)(unsafe.Add(a, _consts[167]))
			if t-1 == c {
				u = *(*int32)(unsafe.Add(a, _consts[166]))
				n = 12
				d = c
				g = u + c*n - n
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if d == 0 {
						break
					}
					v = *(*int32)(unsafe.Add(a, uint32(g)))
					if v != 0 {
						break
					}
					d = d - 1
					g = g - 12
					continue
					break
				}
				*(*int32)(unsafe.Add(a, _consts[167])) = d
			} else {
			}
			c = p
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l0
	m.StepsLeft = b
	return
}
func Fn4451(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, f, h, o, p, i, j, q, c, k, r, s, t, l, d int32
	var g, u int32
	n = *(*int32)(unsafe.Add(a, _consts[166]))
	e = n + l0*12
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 4294967293 < uint32(f-1) {
	} else {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
		if h == 255 {
		} else {
			o = h - 1
			*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(o)
		}
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l0 != p {
		i = *(*int32)(unsafe.Add(a, _consts[166]))
		j = i + l0*12
		q = *(*int32)(unsafe.Add(a, uint32(j)+8))
		c = q
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if l0 != c {
				k = i + c*12
				r = *(*int32)(unsafe.Add(a, uint32(k)+8))
				*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
				m.StepsLeft = b - 1
				Fn4451(m, c)
				a = m.M
				b = m.StepsLeft
				c = r
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0
	} else {
	}
	s = *(*int32)(unsafe.Add(a, _consts[167]))
	if s-1 == l0 {
		t = *(*int32)(unsafe.Add(a, _consts[166]))
		l = 12
		d = l0
		g = t + l0*l - l
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if d == 0 {
				break
			}
			u = *(*int32)(unsafe.Add(a, uint32(g)))
			if u != 0 {
				break
			}
			d = d - 1
			g = g - 12
			continue
			break
		}
		*(*int32)(unsafe.Add(a, _consts[167])) = d
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn4455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, d, o, p, q, r, s, t, u, v, e, f, w, g int32
	var h, c, i, x, j, y, z int32
	var A int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d&12 != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q) < uint32(r) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4456(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if t&64 == 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + f
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w + f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = e * 24
	c = g + h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = g + (i|x)<<2
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b
	return c
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	n = Fn4510(m, l1+16, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto d
e:
	if d&8 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto f
i:
	m.StepsLeft = b - 1
	Fn4435(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v & -17
	goto h
}
func Fn4456(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, e, c, f, p, g, q, r, s, t, u, h, i, v int32
	var j, k, w, l, x, y int32
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(int32(uint32(e)>>5)+e) < uint32(o) {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) <= 33554431 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 103079215132
	l = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = c << (uint(l) % 32)
	m.StepsLeft = b - 1
	Fn4547(m, l, 8558810, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b - 1
	Fn4437(m, l0)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4610(m, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
c:
	f = c << 6
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if q&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	t = Fn4609(m, f)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	h = t
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0 - c<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	i = h + c<<4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = v * 24
	if j != 0 {
		goto g
	}
h:
	k = p<<2 + g
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if w&128 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6156(m, k)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	m.StepsLeft = b - 1
	r = Fn4614(m, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		h = r
		goto f
	}
b:
	m.StepsLeft = b
	return
g:
	base.MemoryCopy(m, i, g, j)
	goto h
}
func Fn4484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, q, c, g, r, s, j, t, u, v, w, d, h, x, k, e int32
	var l, n, y, i, o, z, A, B, C, D, p, E int32
	f = 0
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if q&4 != 0 {
		goto e
	}
	d = f
	h = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if uint32(x) <= uint32(h) {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	e = k + d
	l = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if l != 12 {
		goto g
	}
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(n)+8)))
	if y == 0 {
		goto b
	}
	i = n
h:
	o = *(*int32)(unsafe.Add(b, uint32(e+20)))
	if o != 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(b, uint32(d+k+16)))
	m.StepsLeft = a - 1
	C = Fn4467(m, l0, B, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = C
j:
	if l2 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	d = d + 24
	h = h + 1
	goto f
c:
	m.StepsLeft = a
	return
e:
	c = f
	g = 8
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if uint32(r) <= uint32(c) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	j = s + g
	t = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if t == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	u = Fn4467(m, l0, c, j-8)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32))(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	c = c + 1
	g = g + 16
	goto k
a:
	m.StepsLeft = a
	return
g:
	if l != 0 {
		i = e
		goto h
	}
	goto b
i:
	m.StepsLeft = a - 1
	z = Fn4453(m, l0, o, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = z
	goto j
}
func Fn4485(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, j, u, v, w, d, e, g, h, k, l, x int32
	var f, i, y, z, A, n, o, p, B, C int32
	var D int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	c = Fn4431(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4434(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = j
	e = v
	g = t + j<<4
	h = w
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C + (d - B)
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if k != 10 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x != 1 {
		f = e
		goto b
	}
	f = l + 8
b:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if y != 0 {
		goto f
	}
	n = i
g:
	D = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	o = d + 1
	p = g + 16
h:
	d = o
	e = e + (u<<1&8 ^ 24)
	g = p
	h = h - 1
	goto c
e:
	if k != 0 {
		f = e
		goto b
	}
	o = d
	p = g
	goto h
f:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	n = A
	goto g
}
func Fn4495(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var i, c, j, s, n, o, f, k, t, u, p, g, l, v, w, h int32
	var q, x, r, e, y, z, A, d int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) < uint32(i) {
		goto c
	}
	j = c
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = s & 4
	if n != 0 {
		goto e
	}
	p = 1
	g = c
	l = c*24 + 8
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == j {
		d = p
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+l))))
	if w != 0 {
		h = g
		q = p
		goto b
	}
	g = g + 1
	l = l + 24
	goto f
c:
	j = i
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	m.StepsLeft = b
	return
b:
	if uint32(i) <= uint32(h) {
		d = q
		goto a
	}
	if n != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = x + h*24
	e = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if e != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
i:
	d = 4
	goto a
e:
	o = 1
	f = c
	k = c<<4 | 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == j {
		d = o
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+k))))
	if u != 0 {
		h = f
		q = o
		goto b
	}
	f = f + 1
	k = k + 16
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&64 == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
		d = 262
		goto a
	}
	d = 6
	goto a
}
func Fn4522(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, d, c, v, w, x, y, f, g, h, o, p, z, q, i, j int32
	var e, k, r, A, s, t, l, n int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if u != 0 {
		d = -1073741696
	} else {
		d = -2147483520
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v == 0 {
		n = d | 536870912
	} else {
		w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		if w&4 != 0 {
			x = *(*int32)(unsafe.Add(a, uint32(c)+20))
			y = *(*int32)(unsafe.Add(a, uint32(c)+16))
			f = x << 4
			g = y
			h = d | 2097152
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if f == 0 {
					n = h
					break
				}
				o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
				if o != 0 {
					p = int32(1024) << (uint(o) % 32)
				} else {
					p = 0
				}
				f = f - 16
				g = g + 16
				h = h | p
				continue
				break
			}
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(c)+20))
			q = *(*int32)(unsafe.Add(a, uint32(c)+16))
			i = z * 24
			j = q
			e = d
			k = q + 20
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if i == 0 {
					n = e
					break
				}
				r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
				if r != 0 {
					A = *(*int32)(unsafe.Add(a, uint32(k)))
					if A != 0 {
						s = 8388608
					} else {
						s = 4194304
					}
					t = int32(int64(int32(1024)<<(uint(r)%32))|int64(s)) | e
				} else {
					t = e
				}
				l = 24
				i = i - l
				j = j + l
				e = t
				k = k + l
				continue
				break
			}
		}
	}
	m.StepsLeft = b
	return n
}
func Fn4573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, e, j, f, k, l, s, g, n, o, p, d, h, t, u int32
	var q, r, v, w, x, y, z, A, B int32
	i = 8
	if uint32(l1) <= uint32(i) {
		goto b
	}
	c = l1
c:
	if uint32(l1) <= 3072 {
		goto d
	}
	if uint32(l1) <= 2093056 {
		goto e
	}
	m.StepsLeft = a - 1
	z = Fn4576(m, l0, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return z
b:
	c = i
	goto c
f:
	m.StepsLeft = a - 1
	Fn4566(m, 8501855)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = c - 1
	if uint32(l1) <= 64 {
		goto g
	}
	j = base.I32_clz(e)
	f = int32(uint32(e)>>(uint(29-j)%32)) - j<<2 + 104
h:
	k = f << 2
	l = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[168])))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = l + s
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g
	n = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(g) < uint32(n) {
		goto i
	}
	o = g
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = o
	p = l0 + k + 20
	d = *(*int32)(unsafe.Add(b, uint32(p)))
	if d != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	v = Fn4574(m, l0, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return v
g:
	f = int32(uint32(e) >> 3)
	goto h
i:
	o = n
	goto j
k:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if h != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(b, uint32(p))) = h
	m.StepsLeft = a
	return d
l:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(b, uint32(d+l-4)))
	q = t ^ u
	r = 16711935
	if h != base.I32_rotr(q&r, int32(8))|base.I32_rotr(q, int32(24))&r {
		goto f
	}
	goto m
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	x = Fn4575(m, l0, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return x
}
func Fn4610(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, p, q, g, r, d, s, h, e, t, i, j, k, f, u int32
	var l, v, n, w, x, y int32
	c = *(*int32)(unsafe.Add(a, _consts[169]))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto b
	}
	g = l0 & 2097151
	if g == 0 {
		goto c
	}
	d = l0 & -2097152
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s != c {
		goto d
	}
	h = int32(uint32(g) >> 12)
	e = *(*int32)(unsafe.Add(a, uint32(d|h<<2)+416))
	if e < 0 {
		goto e
	}
	if l0&4095 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = e & 1023
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v - n<<12
	m.StepsLeft = b - 1
	Fn4578(m, c, d, h, n)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+204))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, l0)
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
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l0 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4577(m, c, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = e << 2 & 124
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t - j
	k = c + i
	f = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0+j-4))) = u ^ (base.I32_rotr(f, int32(24))&l | base.I32_rotr(f&l, int32(8)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l0
	m.StepsLeft = b
	return
}
func Fn4636(m *base.Module, l0 int32, l1 float64, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, t, u, U, V, W, g, X, h, Y, v, i, Z, j, d int32
	var w, x, y, z, k, A, B, C, l, D, E, aa, e, f, n, F int32
	var o, ab, p, ac, G, ad, H, I, J, ae, K, L, af, N, q, O int32
	var r, ag, s, ah, P, ai, Q, R, S, aj, ak int32
	_ = U
	T = m.G0
	c = T - 1088
	m.G0 = c
	t = 1
	if uint32(l2) <= uint32(t) {
		goto e
	}
	u = l2
f:
	m.StepsLeft = b - 1
	U = Fn114(m, l1, u, 46, 69, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W == 0 {
		goto g
	}
	g = c + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if X == 0 {
		e = g
		goto b
	}
	h = c + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Y == 0 {
		e = h
		goto b
	}
	v = 3
	i = c + v
	if i&v == 0 {
		d = i
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Z == 0 {
		e = i
		goto b
	}
	j = c + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	d = j
a:
	w = d - 5
	x = d - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 4
	z = w + y
	k = x + y
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = k
		goto h
	}
	C = z
	l = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 1
	E = C + D
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aa != 0 {
		C = E
		l = l + D
		goto i
	}
	e = E
b:
	f = e - c
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto k
	}
	p = f
l:
	m.StepsLeft = b - 1
	Fn4634(m, l0, p)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = p
	I = G
	J = ad
m:
	if f != 0 {
		goto n
	}
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = H
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		goto d
	}
	K = 46
	m.StepsLeft = b - 1
	L = Fn6136(m, c, K)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if af == K {
		goto p
	}
	N = 0
q:
	if N != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = O + 2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(ag) {
		Q = q
		R = r
		S = O
		goto s
	}
	s = r
t:
	m.StepsLeft = b - 1
	Fn4634(m, l0, s)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = P
	R = s
	S = ai
s:
	aj = 12334
	*(*uint16)(unsafe.Add(a, uint32(Q+S)+16)) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = R
d:
	m.G0 = c + 1088
	m.StepsLeft = b
	return
e:
	u = t
	goto f
c:
	m.StepsLeft = b
	return
g:
	f = 0
	goto j
k:
	F = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = F + f
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(ab) {
		H = o
		I = n
		J = F
		goto m
	}
	p = o
	goto l
n:
	base.MemoryCopy(m, I+J+16, c, f)
	goto o
p:
	N = L
	goto q
r:
	s = 2
	goto t
}
func Fn4684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var C, d, c, D, h, i, j, q, r, s, k, t, E, F, G, H int32
	var e, f, I, u, J, K, g, v, L, N, O, w, x, l, n, o int32
	var y, z, A, p, B, P int32
	C = *(*int32)(unsafe.Add(a, uint32(l5)+36))
	d = C
	c = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(D) <= uint32(c) {
		goto b
	}
	h = l0
	i = d + 2
	j = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto g
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != r {
		goto h
	}
	k = 1
	h = h + k
	i = i + k
	j = j - k
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	e = 1
	f = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l5)+136))
	u = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = J | K<<8
	if 32 <= uint32(g) {
		goto k
	}
	v = u << (uint(g) % 32)
l:
	*(*int32)(unsafe.Add(a, uint32(l5)+136)) = I | v
	L = *(*int32)(unsafe.Add(a, uint32(l5)+132))
	if uint32(L) < uint32(g) {
		goto m
	}
n:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(N) <= uint32(e+c) {
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+90)))
	w = f + O
	x = w + 2
	l = l0
	n = x
	o = l1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto p
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != z {
		goto q
	}
	p = 1
	l = l + p
	n = n + p
	o = o - p
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 153
	H = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = l0 - H
	m.StepsLeft = b
	return 0
r:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(c) < uint32(G) {
		goto i
	}
	goto b
c:
	if t == 0 {
		goto s
	}
t:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+90)))
	d = d + F
	c = c + 1
	goto e
u:
	t = s
	goto c
g:
	t = 0
	goto c
h:
	if uint32(r) < uint32(q) {
		goto v
	}
	s = -1
w:
	goto u
v:
	s = 1
	goto w
s:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d+2))))
	if E == 0 {
		goto r
	}
	goto t
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	m.StepsLeft = b
	return 1
k:
	v = u
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l5)+132)) = g
	goto n
a:
	goto x
d:
	if B != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+x))))
	if P == 0 {
		e = e + 1
		f = w
		goto j
	}
	goto a
y:
	B = A
	goto d
p:
	B = 0
	goto d
q:
	if uint32(z) < uint32(y) {
		goto z
	}
	A = -1
A:
	goto y
z:
	A = 1
	goto A
}
func Fn4702(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, c, G, h, H, i, I, q, j, J, l, d, r, s, t, u int32
	var n, v, w, x, o, y, z, K, e, A, L, f, B, C, N, D int32
	var g, E, F, O, k int32
	if l1 == 0 {
		goto f
	}
	switch l0 {
	case 0, 9, 14:
		goto g
	case 1, 8, 13:
		goto h
	default:
		k = -34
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
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 15:
		goto q
	}
d:
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
o:
	g = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = l1 + g
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[171]))))
	if F != 0 {
		goto s
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(O)
	k = g + 1
	goto d
e:
	m.StepsLeft = b
	return D + 1
n:
	L = *(*int32)(unsafe.Add(a, _consts[170]))
	f = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = l1 + f
	C = int32(*(*uint8)(unsafe.Add(a, uint32(L+f))))
	if C != 0 {
		goto u
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(N)
	D = f
	goto e
v:
	c = *(*int32)(unsafe.Add(a, _consts[170]))
	if c&3 == 0 {
		d = c
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if G == 0 {
		goto w
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if H == 0 {
		e = h
		goto c
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I == 0 {
		e = i
		goto c
	}
	q = 3
	j = c + q
	if j&q == 0 {
		d = j
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if J == 0 {
		e = j
		goto c
	}
	l = c + 4
	if l&3 != 0 {
		e = l
		goto c
	}
	d = l
b:
	r = d - 5
	s = d - 4
x:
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
		goto x
	}
	x = u
	o = n
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K != 0 {
		x = z
		o = o + y
		goto y
	}
	e = z
c:
	A = e - c
z:
	D = A
	goto e
f:
	p = -34
	if 15 < uint32(l0) {
		k = p
		goto d
	}
	if int32(1)<<(uint(l0)%32)&62459 != 0 {
		m.StepsLeft = b
		return 4
	}
	if l0 == 10 {
		goto v
	}
	if l0 != 11 {
		k = p
		goto d
	}
	m.StepsLeft = b
	return 17
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1088
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 250
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10000000
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 20000000
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10000000
	goto a
w:
	A = 0
	goto z
u:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(C)
	f = f + 1
	goto t
s:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(F)
	g = g + 1
	goto r
}
func Fn4772(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var c, k, l, g, e, h, f, i, n, t, u, o, v, d, p, q int32
	var w, x, y, r, j, s, z, A int32
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if c == 16 {
			break
		}
		j = l0 + c
		s = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
		*(*uint8)(unsafe.Add(b, uint32(j+16))) = uint8(s)
		z = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
		A = s ^ z
		*(*uint8)(unsafe.Add(b, uint32(j+32))) = uint8(A)
		c = c + 1
		continue
		break
	}
	k = 0
	g = k
	h = k
	l = g
	e = h
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32(e&255) <= 17 {
			f = 0
			i = l
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if f != 48 {
					n = l0 + f
					t = int32(*(*uint8)(unsafe.Add(b, uint32(i&255)+uint32(_consts[172]))))
					u = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
					o = t ^ u
					*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(o)
					f = f + 1
					i = o
					continue
				}
				break
				break
			}
			g = i + e
			h = e + 1
			l = g
			e = h
			continue
		}
		break
		break
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+63)))
	d = 0
	p = v
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if d != 16 {
			q = d + (l0 + 48)
			w = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
			x = int32(*(*uint8)(unsafe.Add(b, uint32(l1+d))))
			y = int32(*(*uint8)(unsafe.Add(b, uint32(x^p&255)+uint32(_consts[172]))))
			r = w ^ y
			*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(r)
			d = d + 1
			p = r
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return
}
func Fn4792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, d, c, C, e, n, o, f, p, q, r, g, s, t, u int32
	var h, v, w, x, y, i, j, k, l, z, A, D int32
	B = m.G0
	b = B - 16
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if l4 != 0 {
		base.MemoryCopy(m, b+8+l3, l2, l4)
	} else {
	}
	d = 3
	c = l0 + l1<<(uint(d)%32)
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = 1
	o = 572662306
	f = (int32(uint32(e)>>(uint(n)%32))^e)&o*d ^ e
	p = 2
	q = 202116108
	r = 5
	g = (int32(uint32(f)>>(uint(p)%32))^f)&q*r ^ f
	s = 4
	t = 15728880
	u = 17
	h = (int32(uint32(g)>>(uint(s)%32))^g)&t*u ^ g
	v = 8
	w = 65280
	x = 257
	y = (int32(uint32(h)>>(uint(v)%32))^h)&w*x ^ h
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = (int32(uint32(i)>>(uint(n)%32))^i)&o*d ^ i
	k = (int32(uint32(j)>>(uint(p)%32))^j)&q*r ^ j
	l = (int32(uint32(k)>>(uint(s)%32))^k)&t*u ^ k
	z = (int32(uint32(l)>>(uint(v)%32))^l)&w*x ^ l
	A = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = C ^ (y&65535 | z<<(uint(A)%32))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D ^ (z&-65536 | int32(uint32(y)>>(uint(A)%32)))
	return
}
func Fn4794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.M
	var D, d, e, f, l, a, b, g, n, o, p, q, r, s, t, u int32
	var h, v, w, x, i, y, z, A, B, C, j, k int32
	D = m.G0
	d = 16
	e = D - d
	f = 3
	l = l0 + l1<<(uint(f)%32)
	a = *(*int32)(unsafe.Add(c, uint32(l)+4))
	b = 8
	g = *(*int32)(unsafe.Add(c, uint32(l)))
	n = int32(uint32(g) >> (uint(d) % 32))
	o = 65280
	p = (int32(uint32(a)>>(uint(b)%32)) ^ n) & o
	q = p<<(uint(b)%32) ^ (a&-65536 | n)
	r = q ^ p
	s = 4
	t = 15728880
	u = 17
	h = (int32(uint32(r)>>(uint(s)%32))^q)&t*u ^ r
	v = 2
	w = 202116108
	x = 5
	i = (int32(uint32(h)>>(uint(v)%32))^h)&w*x ^ h
	y = 1
	z = 572662306
	*(*int32)(unsafe.Add(c, uint32(e)+12)) = (int32(uint32(i)>>(uint(y)%32))^i)&z*f ^ i
	A = (g ^ a<<(uint(b)%32)) & o
	B = g&65535 | a<<(uint(d)%32) ^ A<<(uint(b)%32)
	C = B ^ A
	j = (int32(uint32(C)>>(uint(s)%32))^B)&t*u ^ C
	k = (int32(uint32(j)>>(uint(v)%32))^j)&w*x ^ j
	*(*int32)(unsafe.Add(c, uint32(e)+8)) = (int32(uint32(k)>>(uint(y)%32))^k)&z*f ^ k
	if l4 != 0 {
		base.MemoryCopy(m, l2, e+8+l3, l4)
	} else {
	}
	return
}
func Fn4802(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, X, aM, aN, Y, aO, x, aP, y, z, aQ, A, aR, aS, Z, aT int32
	var aU, aa, aV, B, aW, C, c, e, f, D, E, i, l, ab, n, o int32
	var F, p, G, ac, ad, q, g, ae, af, ag, ah, ai, aj, H, ak, al int32
	var am, I, J, an, ao, ap, aq, ar, K, L, as, j, at, d, au, r int32
	var s, N, t, O, av, aw, u, h, ax, ay, az, aA, aB, aC, P, aD int32
	var aE, aF, Q, R, aG, aH, aI, aJ, aK, S, T, U, V, k, W, aL int32
	var v, aX int32
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+216)))
	X = 1
	if w == 0 {
		z = X
	} else {
		aM = *(*int32)(unsafe.Add(b, uint32(l1)+208))
		if aM != 0 {
			z = X
		} else {
			aN = *(*int32)(unsafe.Add(b, uint32(l1)+200))
			Y = int32(uint32(aN) >> 3)
			aO = *(*int32)(unsafe.Add(b, uint32(l1)+204))
			m.StepsLeft = a - 1
			Fn4791(m, l1, w, aO)
			b = m.M
			a = m.StepsLeft
			if 0 <= base.I32_extend8_s(w) {
				y = Y - 1
			} else {
				x = Y - 1
				aP = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				if x != aP {
					y = x
				} else {
					m.StepsLeft = a - 1
					Fn4796(m, l1)
					b = m.M
					a = m.StepsLeft
					y = x
				}
			}
			m.StepsLeft = a - 1
			Fn4791(m, l1, 128, y)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn4796(m, l1)
			b = m.M
			a = m.StepsLeft
			*(*int64)(unsafe.Add(b, uint32(l1)+204)) = 4294967296
			z = 0
		}
	}
	if z != 0 {
	} else {
		aQ = *(*int32)(unsafe.Add(b, uint32(l1)+212))
		A = int32(uint32(aQ) >> 3)
		aR = *(*int32)(unsafe.Add(b, uint32(l1)+200))
		aS = *(*int32)(unsafe.Add(b, uint32(l1)+208))
		if aS == 0 {
			Z = 1
			aT = *(*int32)(unsafe.Add(b, uint32(l1)+208))
			if aT != 0 {
			} else {
				aU = *(*int32)(unsafe.Add(b, uint32(l1)+200))
				aa = int32(uint32(aU) >> 3)
				aV = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				m.StepsLeft = a - 1
				Fn4791(m, l1, Z, aV)
				b = m.M
				a = m.StepsLeft
				if 0 <= base.I32_extend8_s(Z) {
					C = aa - 1
				} else {
					B = aa - 1
					aW = *(*int32)(unsafe.Add(b, uint32(l1)+204))
					if B != aW {
						C = B
					} else {
						m.StepsLeft = a - 1
						Fn4796(m, l1)
						b = m.M
						a = m.StepsLeft
						C = B
					}
				}
				m.StepsLeft = a - 1
				Fn4791(m, l1, 128, C)
				b = m.M
				a = m.StepsLeft
				m.StepsLeft = a - 1
				Fn4796(m, l1)
				b = m.M
				a = m.StepsLeft
				*(*int64)(unsafe.Add(b, uint32(l1)+204)) = 4294967296
			}
		} else {
		}
		c = int32(uint32(aR) >> 3)
		e = l0
		f = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) < uint32(A) {
				D = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				E = A - f
				if base.B2i32(c != D)|base.B2i32(uint32(E) < uint32(c)) == 0 {
					i = e
					l = 0 - f
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if uint32(c) <= uint32(l+A) {
							m.StepsLeft = a - 1
							Fn4796(m, l1)
							b = m.M
							a = m.StepsLeft
							ab = int32(uint32(c) >> 3)
							n = l1
							o = i
							F = ab - 1
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if 0 <= F {
									p = 4
									G = *(*int32)(unsafe.Add(b, uint32(n)))
									ac = 16
									ad = int32(uint32(G) >> (uint(ac) % 32))
									q = *(*int32)(unsafe.Add(b, uint32(n+p)))
									g = 8
									ae = 65280
									af = (ad ^ int32(uint32(q)>>(uint(g)%32))) & ae
									ag = af<<(uint(g)%32) ^ (q&-65536 | ad)
									ah = ag ^ af
									ai = 15728880
									aj = 17
									H = (int32(uint32(ah)>>(uint(p)%32))^ag)&ai*aj ^ ah
									ak = 2
									al = 202116108
									am = 5
									I = (int32(uint32(H)>>(uint(ak)%32))^H)&al*am ^ H
									J = 1
									an = 572662306
									ao = 3
									*(*int32)(unsafe.Add(b, uint32(o+p))) = (int32(uint32(I)>>(uint(J)%32))^I)&an*ao ^ I
									ap = (G ^ q<<(uint(g)%32)) & ae
									aq = G&65535 | q<<(uint(ac)%32) ^ ap<<(uint(g)%32)
									ar = aq ^ ap
									K = (int32(uint32(ar)>>(uint(p)%32))^aq)&ai*aj ^ ar
									L = (int32(uint32(K)>>(uint(ak)%32))^K)&al*am ^ K
									*(*int32)(unsafe.Add(b, uint32(o))) = (int32(uint32(L)>>(uint(J)%32))^L)&an*ao ^ L
									n = n + g
									o = o + g
									F = F - J
									continue
								}
								break
								break
							}
							m.StepsLeft = a - 1
							Fn4794(m, l1, ab, i+c&-8, 0, c&7)
							b = m.M
							a = m.StepsLeft
							i = i + c
							l = l - c
							continue
						}
						break
						break
					}
					e = i
					f = 0 - l
					continue
				}
				if D == c {
					m.StepsLeft = a - 1
					Fn4796(m, l1)
					b = m.M
					a = m.StepsLeft
					as = 0
					*(*int32)(unsafe.Add(b, uint32(l1)+204)) = as
					j = as
				} else {
					j = D
				}
				at = c - j
				if uint32(E) < uint32(at) {
					d = E
				} else {
					d = at
				}
				if j == 0 {
					au = int32(uint32(d) >> 3)
					r = l1
					s = e
					N = au - 1
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if 0 <= N {
							t = 4
							O = *(*int32)(unsafe.Add(b, uint32(r)))
							av = 16
							aw = int32(uint32(O) >> (uint(av) % 32))
							u = *(*int32)(unsafe.Add(b, uint32(r+t)))
							h = 8
							ax = 65280
							ay = (aw ^ int32(uint32(u)>>(uint(h)%32))) & ax
							az = ay<<(uint(h)%32) ^ (u&-65536 | aw)
							aA = az ^ ay
							aB = 15728880
							aC = 17
							P = (int32(uint32(aA)>>(uint(t)%32))^az)&aB*aC ^ aA
							aD = 2
							aE = 202116108
							aF = 5
							Q = (int32(uint32(P)>>(uint(aD)%32))^P)&aE*aF ^ P
							R = 1
							aG = 572662306
							aH = 3
							*(*int32)(unsafe.Add(b, uint32(s+t))) = (int32(uint32(Q)>>(uint(R)%32))^Q)&aG*aH ^ Q
							aI = (O ^ u<<(uint(h)%32)) & ax
							aJ = O&65535 | u<<(uint(av)%32) ^ aI<<(uint(h)%32)
							aK = aJ ^ aI
							S = (int32(uint32(aK)>>(uint(t)%32))^aJ)&aB*aC ^ aK
							T = (int32(uint32(S)>>(uint(aD)%32))^S)&aE*aF ^ S
							*(*int32)(unsafe.Add(b, uint32(s))) = (int32(uint32(T)>>(uint(R)%32))^T)&aG*aH ^ T
							r = r + h
							s = s + h
							N = N - R
							continue
						}
						break
						break
					}
					m.StepsLeft = a - 1
					Fn4794(m, l1, au, e+d&-8, 0, d&7)
					b = m.M
					a = m.StepsLeft
				} else {
					U = e
					V = int32(uint32(j) >> 3)
					k = d
					W = j & 7
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						if k == 0 {
							break
						}
						aL = 8 - W
						if uint32(aL) < uint32(k) {
							v = aL
						} else {
							v = k
						}
						m.StepsLeft = a - 1
						Fn4794(m, l1, V, U, W, v)
						b = m.M
						a = m.StepsLeft
						U = U + v
						V = V + 1
						k = k - v
						W = 0
						continue
						break
					}
				}
				aX = *(*int32)(unsafe.Add(b, uint32(l1)+204))
				*(*int32)(unsafe.Add(b, uint32(l1)+204)) = aX + d
				e = e + d
				f = f + d
				continue
				continue
			}
			break
			break
		}
	}
	m.StepsLeft = a
	return
}
func Fn4839(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, i, D, q, r, c, g, d, s, j, t, u, v, k, e, h int32
	var l, w, n, f, x, y, z, A, B, C, o int32
	p = l2 << 3
	i = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if uint32(i^-1) < uint32(p) {
		D = *(*int32)(unsafe.Add(b, uint32(l0)+64))
		q = 1
		*(*int32)(unsafe.Add(b, uint32(l0)+64)) = D + q
		r = i + q
	} else {
		r = i
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+68)) = r + p
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	g = l2 + c
	if uint32(g) <= 31 {
		if l2 == 0 {
			o = g
		} else {
			base.MemoryCopy(m, l0+c+73, l1, l2)
			o = g
		}
	} else {
		d = g & 31
		if c == 0 {
			t = 0
			u = 0
			v = 1
		} else {
			s = l0 + 73
			j = 32 - c
			if j != 0 {
				base.MemoryCopy(m, c+s, l1, j)
			} else {
			}
			t = j
			u = s
			v = 0
		}
		e = v
		l = t
		n = u
		k = e
		h = l
		w = n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if k == 0 {
				f = -32
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if f != 0 {
						x = *(*int32)(unsafe.Add(b, uint32(w+f+32)))
						y = 16711935
						*(*int32)(unsafe.Add(b, uint32(l0+f - -64))) = base.I32_rotr(x&y, int32(8)) | base.I32_rotr(x, int32(24))&y
						f = f + 4
						continue
					}
					break
					break
				}
				m.StepsLeft = a - 1
				Fn4841(m, l0)
				b = m.M
				a = m.StepsLeft
				z = 32
				m.StepsLeft = a - 1
				Fn6129(m, l0+z, z)
				b = m.M
				a = m.StepsLeft
				e = 1
				k = e
				continue
			}
			A = h + 32
			if uint32(A) <= uint32(l2) {
				e = 0
				l = A
				n = l1 + h
				k = e
				h = l
				w = n
				continue
			}
			break
			break
		}
		B = l0 + 73
		if d != 0 {
			base.MemoryCopy(m, B, l1+h, d)
		} else {
		}
		C = 32 - d
		if C != 0 {
			base.MemoryFill(m, B+d, int32(0), C)
		} else {
		}
		o = d
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+72)) = uint8(o)
	m.StepsLeft = a
	return
}
func Fn4846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, j, J, t, u, d, g, e, v, k, w, x, y, l, f, h int32
	var n, z, o, K, i, c, p, A, B, C, L, q, D, E, F, G int32
	var H, I, r int32
	s = l2 << 3
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if uint32(j^-1) < uint32(s) {
		J = *(*int32)(unsafe.Add(b, uint32(l0)+68))
		t = 1
		*(*int32)(unsafe.Add(b, uint32(l0)+68)) = J + t
		u = j + t
	} else {
		u = j
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+64)) = u + s
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	g = l2 + d
	if uint32(g) <= 31 {
		if l2 == 0 {
			r = g
		} else {
			base.MemoryCopy(m, l0+d+73, l1, l2)
			r = g
		}
	} else {
		e = g & 31
		if d == 0 {
			w = 0
			x = 0
			y = 1
		} else {
			v = l0 + 73
			k = 32 - d
			if k != 0 {
				base.MemoryCopy(m, d+v, l1, k)
			} else {
			}
			w = k
			x = v
			y = 0
		}
		f = y
		n = w
		o = x
		l = f
		h = n
		z = o
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if l == 0 {
				K = m.G0
				i = K - 32
				m.G0 = i
				c = -32
				p = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if c != 0 {
						A = 32
						B = *(*int32)(unsafe.Add(b, uint32(z+c+A)))
						*(*int32)(unsafe.Add(b, uint32(c+i+A))) = B
						C = l0 + c - -64
						L = *(*int32)(unsafe.Add(b, uint32(C)))
						q = L + p
						D = B + q
						*(*int32)(unsafe.Add(b, uint32(C))) = D
						if q != 0 {
							E = 0
						} else {
							E = p
						}
						if uint32(D) < uint32(q) {
							F = 1
						} else {
							F = E
						}
						c = c + 4
						p = F
						continue
					}
					break
					break
				}
				m.StepsLeft = a - 1
				Fn4848(m, l0, i)
				b = m.M
				a = m.StepsLeft
				m.G0 = i + 32
				f = 1
				l = f
				continue
			}
			G = h + 32
			if uint32(G) <= uint32(l2) {
				f = 0
				n = G
				o = l1 + h
				l = f
				h = n
				z = o
				continue
			}
			break
			break
		}
		H = l0 + 73
		if e != 0 {
			base.MemoryCopy(m, H, l1+h, e)
		} else {
		}
		I = 32 - e
		if I != 0 {
			base.MemoryFill(m, H+e, int32(0), I)
		} else {
		}
		r = e
	}
	*(*uint8)(unsafe.Add(b, uint32(l0)+72)) = uint8(r)
	m.StepsLeft = a
	return
}
func Fn4885(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, k, l, x, d, c, g, y, Q, R, S, T, U, V, W, X int32
	var e, z, f, Y, A, n, Z, B, o, aa, C, p, ab, D, q, ac int32
	var E, r, ad, F, G, ae, s, H, af, I, J, i, ag, t, ah, ai int32
	var h, K, L, aj, N, O, P, ak, j int32
	var u, v int64
	w = 0
	base.MemoryFill(m, l0, w, int32(48))
	if l1 == w {
		goto a
	}
	k = 8508175
	l = 4
	x = 0
	d = 5381
	c = x
	g = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = l + g
	if 8 <= uint32(y) {
		goto k
	}
	f = k - g
	switch y - 1 {
	case 0:
		goto l
	case 1:
		E = d
		r = f
		goto c
	case 2:
		goto m
	case 3:
		C = d
		p = f
		goto d
	case 4:
		goto n
	case 5:
		A = d
		n = f
		goto e
	case 6:
		goto o
	default:
		s = d
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = H + (af|s)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto r
	}
	i = J + H
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ag != s|-2147483648 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ah != l {
		goto b
	}
	m.StepsLeft = b - 1
	ai = Fn6131(m, t+16, k, l)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		h = i
		goto f
	}
b:
	I = i + 12
	goto q
s:
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + 1640531535
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j - 2048144777
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + 606290984
	m.StepsLeft = b
	return
a:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 7046029290881679360
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -8796714834081922008
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	m.StepsLeft = b
	return
t:
	if h == 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 10 {
		goto u
	}
	N = h
	O = K
v:
	if O == 4 {
		goto s
	}
	P = 0
	m.StepsLeft = b - 1
	Fn5906(m, P, 8192, 8555872, P)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto w
	}
	goto a
k:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[174]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[176]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))))
	e = 33
	z = 8
	d = Q + (R+(S+(T+(U+(V+(W+(X+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + z
	g = g - z
	goto j
g:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	s = ae + F*33
	goto p
c:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	F = ad + E*33
	G = r + 1
	goto g
h:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	E = ac + D*33
	r = q + 1
	goto c
d:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	D = ab + C*33
	q = p + 1
	goto h
i:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	C = aa + B*33
	p = o + 1
	goto d
e:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	B = Z + A*33
	o = n + 1
	goto i
o:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))))
	A = Y + d*33
	n = k - g + 1
	goto e
l:
	F = d
	G = f
	goto g
m:
	D = d
	q = f
	goto h
n:
	B = d
	o = f
	goto i
f:
	goto t
r:
	h = 0
	goto f
u:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	O = aj
	goto v
w:
	m.StepsLeft = b
	return
}
func Fn4890(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, u, d, c, g, v, Q, R, S, T, U, V, W, X, e int32
	var w, f, Y, x, n, Z, y, o, aa, z, p, ab, A, q, ac, B int32
	var r, ad, C, D, ae, s, E, af, F, G, i, ag, t, ah, ai, h int32
	var H, I, aj, J, K, L, ak, N, O int32
	var P, j int64
	base.MemoryFill(m, l0, int32(0), int32(88))
	if l1 != 0 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 7046029288634856825
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6983438078262162902
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	N = 40
	base.MemoryFill(m, l0+N, int32(0), N)
	m.StepsLeft = b
	return
k:
	j = int64(*(*int32)(unsafe.Add(a, uint32(J))))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j + 7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j - 4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j + 6983438078262162902
	O = 40
	base.MemoryFill(m, l0+O, int32(0), O)
	m.StepsLeft = b
	return
i:
	k = 8508175
	l = 4
	u = 0
	d = 5381
	c = u
	g = u
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = l + g
	if 8 <= uint32(v) {
		goto m
	}
	f = k - g
	switch v - 1 {
	case 0:
		goto n
	case 1:
		B = d
		r = f
		goto b
	case 2:
		goto o
	case 3:
		z = d
		p = f
		goto c
	case 4:
		goto p
	case 5:
		x = d
		n = f
		goto d
	case 6:
		goto q
	default:
		s = d
	}
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = E + (af|s)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == -1 {
		goto t
	}
	i = G + E
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ag != s|-2147483648 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ah != l {
		goto a
	}
	m.StepsLeft = b - 1
	ai = Fn6131(m, t+16, k, l)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		h = i
		goto e
	}
a:
	F = i + 12
	goto s
u:
	if h != 0 {
		goto v
	}
w:
	L = 0
	m.StepsLeft = b - 1
	Fn5906(m, L, 8192, 8555872, L)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto x
	}
	goto j
m:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[174]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[176]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))))
	e = 33
	w = 8
	d = Q + (R+(S+(T+(U+(V+(W+(X+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + w
	g = g - w
	goto l
f:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	s = ae + C*33
	goto r
b:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	C = ad + B*33
	D = r + 1
	goto f
g:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	B = ac + A*33
	r = q + 1
	goto b
c:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	A = ab + z*33
	q = p + 1
	goto g
h:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	z = aa + y*33
	p = o + 1
	goto c
d:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	y = Z + x*33
	o = n + 1
	goto h
q:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))))
	x = Y + d*33
	n = k - g + 1
	goto d
n:
	C = d
	D = f
	goto f
o:
	A = d
	q = f
	goto g
p:
	y = d
	o = f
	goto h
e:
	goto u
t:
	h = 0
	goto e
v:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if H == 10 {
		goto y
	}
	J = h
	K = H
z:
	if K == 4 {
		goto k
	}
	goto w
y:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	J = I + 8
	K = aj
	goto z
x:
	m.StepsLeft = b
	return
}
func Fn4901(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, l, d, n, f, I, e, o, g, J, K, p, L, N, O, k int32
	var P, Q, i, h, q, r, s, t, u, R int32
	var v, S, j, T, U, w, x, V, W, y, X, z, Y, Z, aa, c int64
	var A, B, C, D, E, F, G int64
	H = m.G0
	l = -64
	d = H + l
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l1)+560))
	if n != 0 {
		f = n
	} else {
		f = l1 - l
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+528))
	if 241 <= uint64(v) {
		I = m.G0
		e = I + -64
		m.G0 = e
		o = 64
		base.MemoryCopy(m, d, l1, o)
		g = *(*int32)(unsafe.Add(a, uint32(l1)+512))
		if uint32(o) <= uint32(g) {
			J = *(*int32)(unsafe.Add(a, uint32(l1)+520))
			*(*int32)(unsafe.Add(a, uint32(e))) = J
			K = *(*int32)(unsafe.Add(a, uint32(l1)+536))
			p = l1 + 256
			L = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			Fn4912(m, d, e, K, p, int32(uint32(g-1)>>6), f, L)
			a = m.M
			b = m.StepsLeft
			N = *(*int32)(unsafe.Add(a, uint32(l1)+512))
			O = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			Fn4915(m, d, p+N+-64, f+O-7)
			a = m.M
			b = m.StepsLeft
		} else {
			k = 64 - g
			if k != 0 {
				base.MemoryCopy(m, e, l1+g+448, k)
			} else {
			}
			if g != 0 {
				base.MemoryCopy(m, e+k, l1+256, g)
			} else {
			}
			P = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			Fn4915(m, d, e, f+P-7)
			a = m.M
			b = m.StepsLeft
		}
		m.G0 = e - -64
		S = *(*int64)(unsafe.Add(a, uint32(l1)+528))
		Q = m.G0
		i = Q - 16
		m.G0 = i
		j = S * -7046029288634856825
		h = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h != 64 {
				q = f + 11 + h
				r = 8
				T = *(*int64)(unsafe.Add(a, uint32(q+r)))
				s = d + h
				U = *(*int64)(unsafe.Add(a, uint32(s+r)))
				w = T ^ U
				x = 0
				V = *(*int64)(unsafe.Add(a, uint32(q)))
				W = *(*int64)(unsafe.Add(a, uint32(s)))
				y = V ^ W
				m.StepsLeft = b - 1
				Fn6173(m, i, w, x, y, x)
				a = m.M
				b = m.StepsLeft
				X = *(*int64)(unsafe.Add(a, uint32(i)+8))
				j = X ^ w*y + j
				h = h + 16
				continue
			}
			break
			break
		}
		m.G0 = i + 16
		z = (int64(uint64(j)>>37) ^ j) * 1609587791953885689
		c = int64(uint64(z)>>32) ^ z
	} else {
		t = l1 + 256
		u = base.I32_wrap_i64(v)
		R = *(*int32)(unsafe.Add(a, uint32(l1)+516))
		if R != 0 {
			Y = *(*int64)(unsafe.Add(a, uint32(l1)+544))
			m.StepsLeft = b - 1
			Z = Fn4904(m, t, u, Y, 10372544)
			a = m.M
			b = m.StepsLeft
			c = Z
		} else {
			m.StepsLeft = b - 1
			aa = Fn4904(m, t, u, 0, f)
			a = m.M
			b = m.StepsLeft
			c = aa
		}
	}
	A = 56
	B = 65280
	C = 40
	D = 16711680
	E = 24
	F = 4278190080
	G = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = c<<(uint(A)%64) | c&B<<(uint(C)%64) | (c&D<<(uint(E)%64) | c&F<<(uint(G)%64)) | (int64(uint64(c)>>(uint(G)%64))&F | int64(uint64(c)>>(uint(E)%64))&D | (int64(uint64(c)>>(uint(C)%64))&B | int64(uint64(c)>>(uint(A)%64))))
	m.G0 = d - -64
	m.StepsLeft = b
	return
}
func Fn4947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, d, l, b, n, o, p, q, r, s, t, u, f, g, h, i int32
	var j, k, v, y, w, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch d - 73 {
	case 0, 3:
		goto c
	case 1, 2:
		goto a
	default:
	}
	l = 2
	switch d - 81 {
	case 0:
		goto d
	case 1:
		goto a
	case 2:
		b = l
		goto b
	default:
	}
	switch d - 105 {
	case 0, 3:
		goto c
	case 1, 2:
		goto a
	default:
	}
	switch d - 113 {
	case 0:
		goto d
	case 1:
		goto a
	case 2:
		b = l
		goto b
	default:
	}
	b = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = o & (b - 1)
	if p != 0 {
		goto f
	}
	q = n
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + o
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(b) < uint32(r) {
		goto h
	}
	s = b
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	t = e + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32((u-48)&255) {
		goto j
	}
	g = n
	i = t
	k = u
	f = g
	h = i
	j = k
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 9 < uint32((j-48)&255) {
		w = f
		x = h
		goto e
	}
	v = h + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	g = f*10 + j - 48
	i = v
	k = y
	f = g
	h = i
	j = k
	goto k
a:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = 8
	goto b
c:
	b = 4
	goto b
f:
	q = b - p
	goto g
h:
	s = r
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	m.StepsLeft = c
	return w
j:
	w = 1
	x = t
	goto e
}
func Fn4979(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, f, r, s, t, u, g, d, h, i, v, e, j, w int32
	var x, y, z, k, A, B, C, D, E, F, G, H, I, l, J, n int32
	var K, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4978(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = l0 - 12
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2631(m, c, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 16
	d = c - g
	h = *(*int32)(unsafe.Add(a, uint32(l0-g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	i = 8
	v = *(*int32)(unsafe.Add(a, uint32(l0-i)))
	*(*int32)(unsafe.Add(a, uint32(c-i))) = v
	e = c - 12
	m.StepsLeft = b - 1
	j = Fn4953(m, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, j, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, k, A, B)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+36))
	m.StepsLeft = b - 1
	l = Fn4618(m, 1, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-4))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if n == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if o == 0 {
		goto b
	}
	base.MemoryCopy(m, l, n, o)
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	s = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	Fn2776(m, s, 8398112, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
d:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4610(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b
	return c
}
func Fn5043(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, h, o, p, i, q, r, s, t, u, e, v, w int32
	var f, x, d, y, j, z, g, A, B int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if c == 0 {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r != 2 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if s == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	t = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	e = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if e&1 != 0 {
		goto g
	}
	f = e
h:
	if f != 0 {
		g = f
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	d = Fn4449(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if j&1 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d
	g = d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4484(m, A, g, 117)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
f:
	h = *(*int32)(unsafe.Add(a, _consts[76]))
	if h != 0 {
		goto j
	}
k:
	i = 0
	m.StepsLeft = b - 1
	Fn4551(m, i, 8408976, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	o = *(*int32)(unsafe.Add(a, uint32(h)+16))
	p = *(*int32)(unsafe.Add(a, _consts[182]))
	if o == p {
		goto d
	}
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto d
g:
	v = *(*int32)(unsafe.Add(a, _consts[56]))
	w = *(*int32)(unsafe.Add(a, uint32(v+e)))
	f = w
	goto h
i:
	z = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(z+j))) = d
	g = d
	goto c
}
func Fn5072(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, h, q, H, I, r, J, s, K, L, N, c, O, i int32
	var P, j, Q, t, k, R, n, d, u, v, w, x, o, y, z, A int32
	var p, B, C, S, f, e, g, T, D, U, V, l, W, X int32
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(G-16)))
	if h == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if K != 1 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s)+7)))
	if L&4 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = *(*int32)(unsafe.Add(a, uint32(N)))
	if c&3 == 0 {
		d = c
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if O == 0 {
		goto h
	}
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if P == 0 {
		f = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Q == 0 {
		f = j
		goto b
	}
	t = 3
	k = c + t
	if k&t == 0 {
		d = k
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if R == 0 {
		f = k
		goto b
	}
	n = c + 4
	if n&3 != 0 {
		f = n
		goto b
	}
	d = n
a:
	u = d - 5
	v = d - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 4
	x = u + w
	o = v + w
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = o
		goto i
	}
	A = x
	p = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	C = A + B
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if S != 0 {
		A = C
		p = p + B
		goto j
	}
	f = C
b:
	e = f - c
k:
	m.StepsLeft = b - 1
	g = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	D = g + 16
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(e+D))) = uint8(U)
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		m.StepsLeft = b
		return
	}
d:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b
	return
g:
	q = *(*int32)(unsafe.Add(a, _consts[76]))
	if q != 0 {
		goto n
	}
o:
	r = 0
	m.StepsLeft = b - 1
	Fn4551(m, r, 8408976, r)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	m.StepsLeft = b
	return
n:
	H = *(*int32)(unsafe.Add(a, uint32(q)+16))
	I = *(*int32)(unsafe.Add(a, _consts[182]))
	if H == I {
		goto e
	}
	goto o
c:
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if W&64 != 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto e
h:
	e = 0
	goto k
l:
	base.MemoryCopy(m, D, c, e)
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5120(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, e, i, s, t, j, u, v, w, k, f, x, g, l int32
	var n, y, h, c, d, z, o, A, B int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if e == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&12582912 == 4194304 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = k + 16
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = x
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto f
	}
	l = g - 1
	n = l + f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != 92 {
		g = l
		goto e
	}
	h = n
g:
	if h != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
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
c:
	i = *(*int32)(unsafe.Add(a, _consts[76]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4551(m, j, 8408976, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[182]))
	if s == t {
		goto i
	}
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
f:
	h = 0
	goto g
h:
	c = h - f
	m.StepsLeft = b - 1
	d = Fn4609(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(A)
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, o, f, c)
	goto m
}
func Fn5174(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, C, D, g, h, p, E, F, q, G, r, d, s, H int32
	var I, i, j, J, t, k, u, e, f, K, v, L, N, w, l, x int32
	var n, o, y, O, P, Q, z, R, S, T, U, V int32
	_ = H
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	C = Fn2837(m, B, 8523688, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if h == 0 {
		goto g
	}
	r = h + 84
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s == 0 {
		goto h
	}
	i = s
i:
	j = *(*int32)(unsafe.Add(a, uint32(r)+16))
	J = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j+(J|i)<<2)))
	if t == -1 {
		goto c
	}
	k = t + j
	u = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if u == d {
		n = k
		goto d
	}
	e = k
	f = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(K != i) != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != L {
		goto e
	}
	m.StepsLeft = b - 1
	N = Fn6131(m, f+16, d+16, v)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		n = e
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w == -1 {
		goto c
	}
	l = w + j
	x = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if x != d {
		e = l
		f = x
		goto j
	}
	n = l
d:
	o = n
k:
	if o != 0 {
		goto l
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g-24))))
	if Q == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(g-32)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(z)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+40))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, R, 2, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
g:
	p = *(*int32)(unsafe.Add(a, _consts[76]))
	if p != 0 {
		goto m
	}
n:
	q = 0
	m.StepsLeft = b - 1
	Fn4551(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(p)+16))
	F = *(*int32)(unsafe.Add(a, _consts[182]))
	if E == F {
		goto a
	}
	goto n
h:
	m.StepsLeft = b - 1
	H = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = I
	goto i
c:
	o = 0
	goto k
l:
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if O&4 == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if P != h {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
}
func Fn5185(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, e, d, g, p, q, h, r, s, i, t, u, v int32
	var w, x, j, y, z, f, A, B, C, k, D int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if d == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s&268435539 != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if i != 0 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e-24))))
	if u != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	y = Fn2846(m, c, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A | 256
	B = *(*int32)(unsafe.Add(a, uint32(f)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C != 0 {
		goto h
	}
	k = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[76]))
	if g != 0 {
		goto j
	}
k:
	h = 0
	m.StepsLeft = b - 1
	Fn4551(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	q = *(*int32)(unsafe.Add(a, _consts[182]))
	if p == q {
		goto a
	}
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t&1 | 2
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(e-32)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x != 0 {
		goto l
	}
	j = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto a
l:
	j = 3
	goto m
h:
	k = 3
	goto i
}
func Fn5204(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, E, c, n, F, G, o, H, p, I, q, J, r, i, K, s int32
	var e, L, t, u, j, k, v, w, N, O, x, f, y, g, z, P int32
	var d, Q, R, S, T, U, V, W, h, X, Y, A, B, C, D, Z int32
	_ = R
	l = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if c == l {
		goto f
	}
	p = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != p {
		goto g
	}
	i = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K != 8 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if c != e {
		goto h
	}
	d = s
i:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q < 0 {
		goto j
	}
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if U&64 != 0 {
		goto l
	}
	h = d
m:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, _consts[76]))
	if n != 0 {
		goto n
	}
o:
	o = 0
	m.StepsLeft = b - 1
	Fn4551(m, o, 8408976, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	F = *(*int32)(unsafe.Add(a, uint32(n)+16))
	G = *(*int32)(unsafe.Add(a, _consts[182]))
	if F == G {
		goto b
	}
	goto o
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2807(m, B, D, A, 0, C)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
g:
	q = 1
	m.StepsLeft = b - 1
	Fn2806(m, q, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	A = r
	B = p
	C = l
	D = r
	goto e
d:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = Y + 16
	B = 3
	C = i
	D = 1
	goto e
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if L&1 != 0 {
		goto p
	}
	x = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(f == c)
	if f == c {
		g = y
		goto c
	}
	if f != 0 {
		x = f
		goto q
	}
	g = y
c:
	z = g
r:
	if z == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	d = P
	goto i
p:
	t = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if t == 0 {
		goto s
	}
	u = t + 1
	j = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = u - 1
	v = 0
	w = base.B2i32(k != v)
	if k == v {
		g = w
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+284))
	O = *(*int32)(unsafe.Add(a, uint32(N+j)))
	if O != c {
		u = k
		j = j + 4
		goto t
	}
	g = w
	goto c
s:
	z = 0
	goto r
j:
	m.StepsLeft = b - 1
	R = Fn75(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T < 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = b - 1
	V = Fn69(m, d)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	h = W
	goto m
}
func Fn5209(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, n, c, g, o, p, h, q, r, s, t, e, f int32
	var u, v, i, w, x, y, z, A, B, C, D, E, F int32
	_ = E
	j = m.G0
	d = j - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if c == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if r == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	e = 0
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if uint32(u) <= uint32(f) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+288))
	i = v + e
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(i+4)))
	m.StepsLeft = b - 1
	y = Fn4125(m, w, x, 6)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5018(m, y, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+288))
	D = *(*int32)(unsafe.Add(a, uint32(C+e)))
	m.StepsLeft = b - 1
	E = Fn4453(m, B, D, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = e + 8
	f = f + 1
	goto f
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[76]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4551(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = *(*int32)(unsafe.Add(a, _consts[182]))
	if o == p {
		goto b
	}
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	goto b
}
func Fn5220(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, h, i, t, u, j, v, c, k, l, g, n, o, w int32
	var f, d, e, x, p, y, z, A int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if h == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto e
	}
	n = g - 1
	o = n + k
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if w != 92 {
		g = n
		goto d
	}
	f = o
f:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[76]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4551(m, j, 8408976, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[182]))
	if t == u {
		goto i
	}
	goto k
e:
	f = 0
	goto f
g:
	d = k + l + (f ^ -1)
	m.StepsLeft = b - 1
	e = Fn4609(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(y)
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, p, f+1, d)
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5261(m *base.Module, l0 int32, l1 int32) {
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
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[76]))
	if g != 0 {
		goto g
	}
h:
	h = 0
	m.StepsLeft = b - 1
	Fn4551(m, h, 8408976, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[182]))
	if q == r {
		goto b
	}
	goto h
i:
	m.StepsLeft = b - 1
	u = Fn4430(m)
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
	if e != 0 {
		goto j
	}
	k = j
k:
	f = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if f == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn5061(m, G, f, 0, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+324))
	m.StepsLeft = b - 1
	L = Fn4453(m, I, K, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if t != 0 {
		goto i
	}
	goto f
j:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn5061(m, x, e, 0, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+320))
	m.StepsLeft = b - 1
	C = Fn4453(m, z, B, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+36))
	k = F
	goto k
}
func Fn5279(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, H, I, r, J, s, i, K, L, j, N, O, P, Q int32
	var t, d, R, k, S, l, T, u, n, U, o, e, v, w, x, y int32
	var p, z, A, B, q, C, D, V, g, f, h, W, E, X int32
	_ = P
	F = m.G0
	c = F - 32
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	H = Fn2837(m, G, 8435482, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if H == -1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	s = 11249468
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	if i == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	L = Fn6137(m, K, J)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		s = i
		goto e
	}
	j = i + 8
g:
	if j == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d&3 == 0 {
		e = d
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if R == 0 {
		goto i
	}
	k = d + 1
	if k&3 == 0 {
		e = k
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if S == 0 {
		g = k
		goto b
	}
	l = d + 2
	if l&3 == 0 {
		e = l
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if T == 0 {
		g = l
		goto b
	}
	u = 3
	n = d + u
	if n&u == 0 {
		e = n
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if U == 0 {
		g = n
		goto b
	}
	o = d + 4
	if o&3 != 0 {
		g = o
		goto b
	}
	e = o
a:
	v = e - 5
	w = e - 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 4
	y = v + x
	p = w + x
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = p
		goto j
	}
	B = y
	q = p
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	D = B + C
	V = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if V != 0 {
		B = D
		q = q + C
		goto k
	}
	g = D
b:
	f = g - d
l:
	m.StepsLeft = b - 1
	h = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	E = h + 16
	if f != 0 {
		goto m
	}
n:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(f+E))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(r-16))) = j
	*(*int64)(unsafe.Add(a, uint32(r-12))) = 0
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
f:
	j = 0
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	O = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	P = Fn2795(m, O, 0, 8399564, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto d
i:
	f = 0
	goto l
m:
	base.MemoryCopy(m, E, d, f)
	goto n
}
func Fn5288(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, T, U, A, V, W, X, Y, Z, aa, ab, c, B, p, q int32
	var r, C, ac, s, j, D, f, t, E, F, u, v, w, G, ad, x int32
	var k, H, g, y, I, J, ae, h, z, l, K, L, N, O, P, Q int32
	var R, i, n, o, af, ag, ah, ai, aj, e, ak, al, am int32
	var an, ao int64
	S = m.G0
	d = S - 128
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A-24))))
	if V != 10 {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[183])))
	if Y == 0 {
		goto g
	}
h:
	c = d + 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c))) = -1167088121787636991
	B = 32
	p = A - B
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = r + B
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac + base.B2i32(uint32(C) < uint32(r)) + 0
	s = int32(uint32(r)>>3) & 63
	j = 64 - s
	if uint32(q) < uint32(j) {
		goto i
	}
	D = d + 32
	if j != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn919(m, c, D)
	a = m.M
	b = m.StepsLeft
	f = j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(f+63) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn919(m, c, p+f)
	a = m.M
	b = m.StepsLeft
	f = f - -64
	goto l
a:
	m.G0 = d + 128
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	W = *(*int32)(unsafe.Add(a, _consts[182]))
	m.StepsLeft = b - 1
	Fn2776(m, W, 8409526, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	Z = Fn901(m, 11255445, 16, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == -1 {
		goto a
	}
	ab = 1
	*(*uint8)(unsafe.Add(a, _consts[183])) = uint8(ab)
	goto h
n:
	u = 11255445
	v = 16
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = w + 128
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = G
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad + base.B2i32(uint32(G) < uint32(w)) + 0
	x = int32(uint32(w)>>3) & 63
	k = 64 - x
	if uint32(v) < uint32(k) {
		goto o
	}
	H = d + 32
	if k != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn919(m, c, H)
	a = m.M
	b = m.StepsLeft
	g = k
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(v) <= uint32(g+63) {
		goto s
	}
	m.StepsLeft = b - 1
	Fn919(m, c, u+g)
	a = m.M
	b = m.StepsLeft
	g = g - -64
	goto r
c:
	F = q - t
	if F != 0 {
		goto t
	}
u:
	goto n
i:
	t = 0
	E = s
	goto c
j:
	base.MemoryCopy(m, s+D, p, j)
	goto k
m:
	t = f
	E = 0
	goto c
t:
	base.MemoryCopy(m, c+E+28, p+t, F)
	goto u
v:
	ae = m.G0
	h = ae - 16
	m.G0 = h
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = 16711935
	K = 8
	L = 24
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = base.I32_rotr(z&l, K) | base.I32_rotr(z, L)&l
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = base.I32_rotr(N&l, K) | base.I32_rotr(N, L)&l
	O = 56
	P = int32(uint32(z)>>3) & 63
	if uint32(P) < uint32(O) {
		goto w
	}
	Q = 120
x:
	m.StepsLeft = b - 1
	Fn916(m, c, 9193888, Q-P)
	a = m.M
	b = m.StepsLeft
	R = 8
	m.StepsLeft = b - 1
	Fn916(m, c, h+R, R)
	a = m.M
	b = m.StepsLeft
	i = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 20 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn6129(m, c, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = h + 16
	m.StepsLeft = b - 1
	e = Fn4589(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	an = *(*int64)(unsafe.Add(a, uint32(d)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ao
	am = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
	goto a
d:
	J = v - y
	if J != 0 {
		goto A
	}
B:
	goto v
o:
	y = 0
	I = x
	goto d
p:
	base.MemoryCopy(m, x+H, u, k)
	goto q
s:
	y = g
	I = 0
	goto d
A:
	base.MemoryCopy(m, c+I+28, u+y, J)
	goto B
w:
	Q = O
	goto x
z:
	n = d + 96 + i
	o = c + i
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(af)
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = int32(uint32(ah) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(aj)
	i = i + 4
	goto y
}
func Fn5306(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, F, u, G, e, c, H, f, I, g, J, v, w, j, k int32
	var x, y, K, L, z, h, A, i, B, N, l, C, O, n, o, p int32
	var q, r, P, D, E, Q, R, s, S, T int32
	d = 0
	t = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != t {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[184]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto g
	}
	l = c
h:
	C = 1
	if l == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = 3
	o = e
	p = C
	q = O + 16
	r = 0
c:
	m.StepsLeft = b - 1
	Fn2807(m, n, p, q, r, o)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	D = f - 32
	E = f - 12
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if Q != 0 {
		goto j
	}
e:
	*(*int32)(unsafe.Add(a, uint32(f-8))) = 3
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(f-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	T = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, uint32(E))) = T
	m.StepsLeft = b
	return
f:
	u = 1
	m.StepsLeft = b - 1
	Fn2806(m, u, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		n = t
		o = d
		p = d
		q = d
		r = 0
		goto c
	}
d:
	m.StepsLeft = b
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if g == c {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if J&1 != 0 {
		goto k
	}
	z = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(h == c)
	if h == c {
		i = A
		goto b
	}
	if h != 0 {
		z = h
		goto l
	}
	i = A
b:
	B = i
m:
	if B != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[184]))
	l = N
	goto h
k:
	v = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if v == 0 {
		goto n
	}
	w = v + 1
	j = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		i = y
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+284))
	L = *(*int32)(unsafe.Add(a, uint32(K+j)))
	if L != c {
		w = k
		j = j + 4
		goto o
	}
	i = y
	goto b
n:
	B = 0
	goto m
i:
	n = 9
	o = e
	p = C
	q = d
	r = 18
	goto c
j:
	m.StepsLeft = b - 1
	Fn4337(m, D)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	goto e
	goto e
}
func Fn5315(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, h, i, t, u, j, v, c, k, l, g, n, o, w int32
	var f, d, e, x, p, y, z, A int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if h == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+16))
	k = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto e
	}
	n = g - 1
	o = n + k
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if w != 92 {
		g = n
		goto d
	}
	f = o
f:
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
i:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[76]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4551(m, j, 8408976, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[182]))
	if t == u {
		goto i
	}
	goto k
e:
	f = 0
	goto f
g:
	d = f - k ^ -1 + l
	m.StepsLeft = b - 1
	e = Fn4609(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(y)
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, p, f+1, d)
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5326(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, k, l, n, e, g, o, h, p, q, r, s, d, i, t int32
	var j, u, v, w, x, y int32
	f = l0 - 16
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	switch k - 1 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 7:
		goto i
	}
b:
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	m.StepsLeft = a - 1
	Fn4337(m, l0-32)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2628(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
i:
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if i&64 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	j = t - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j != 0 {
		goto c
	}
	if i&128 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn4610(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn5223(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn5068(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
g:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+7)))
	if n&1 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if g&64 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)))
	h = o - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = h
	if h != 0 {
		goto d
	}
	if g&128 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn5067(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	Fn6156(m, e)
	b = m.M
	a = m.StepsLeft
	goto d
j:
	m.StepsLeft = a - 1
	Fn6156(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn5491(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, j, w, p, x, y, z, A, B, C, D, E, F, G, H int32
	var q, f, k, l, I, h, r, g, J, n, o, s, t, d, i, K int32
	var L, u, e, N, O, P, Q, R int32
	_, _, _ = G, O, Q
	v = m.G0
	c = v - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(j-48)))
	if w == -1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	z = Fn2837(m, y, 8523688, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == -1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j-39))))
	if B&1 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(j-16)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k <= 47 {
		goto g
	}
h:
	h = f + 16
	r = c + 28
	g = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	n = base.B2i32(J == 45)
	o = int32(*(*int8)(unsafe.Add(a, uint32(h+n))))
	if base.B2i32(o == 48)&base.B2i32(2 <= uint32(l)) != 0 {
		e = g
		goto a
	}
	s = l - n
	t = 10
	if base.B2i32(t < s)|base.B2i32(s == t)&base.B2i32(51 <= o) != 0 {
		e = g
		goto a
	}
	d = o - 48
	i = n + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	if l == i {
		goto j
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	u = (L - 48) & 255
	if 9 < uint32(u) {
		e = g
		goto a
	}
	d = d*10 + u
	i = i + 1
	goto i
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	p = 0
	m.StepsLeft = b - 1
	Fn4551(m, p, 8507004, p)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 16
	F = *(*int32)(unsafe.Add(a, _consts[185]))
	m.StepsLeft = b - 1
	G = Fn2795(m, F, 0, 8559127, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto b
d:
	m.StepsLeft = b - 1
	Q = Fn4472(m, q, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto b
g:
	if k != 45 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((I-58)&255) < 246 {
		goto d
	}
	goto h
k:
	if e == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	O = Fn4475(m, q, N)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	goto b
a:
	goto k
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K == 45 {
		goto l
	}
	if d < 0 {
		e = g
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0 - d
	goto m
}
func Fn5492(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, U, V, W, i, X, A, Y, Z, aa, ab, ac, ad, ae, e int32
	var c, q, r, af, j, B, h, ag, s, t, C, D, f, k, ah, ai int32
	var E, g, l, aj, ak, al, F, am, G, an, H, I, n, ao, ap, u int32
	var J, aq, ar, v, w, as, K, x, L, o, p, at, N, au, av, O int32
	var y, P, z, Q, R, S int32
	_, _ = ad, aq
	T = m.G0
	d = T - 32
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 24
	m.StepsLeft = b - 1
	V = Fn2837(m, U, 8523688, d+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	if V == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(i-48)))
	if X == -1 {
		goto k
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i-39))))
	if Z&1 == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(i-16)))
	c = *(*int32)(unsafe.Add(a, uint32(d)+24))
	q = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if 57 < q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q <= 47 {
		goto m
	}
n:
	j = c + 16
	B = d + 28
	h = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = base.B2i32(ag == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(j+s))))
	if base.B2i32(t == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		g = h
		goto a
	}
	C = r - s
	D = 10
	if base.B2i32(D < C)|base.B2i32(C == D)&base.B2i32(51 <= t) != 0 {
		g = h
		goto a
	}
	f = t - 48
	k = s + 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	if r == k {
		goto p
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	E = (ai - 48) & 255
	if 9 < uint32(E) {
		g = h
		goto a
	}
	f = f*10 + E
	k = k + 1
	goto o
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
k:
	A = 0
	m.StepsLeft = b - 1
	Fn4551(m, A, 8507004, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto b
l:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 16
	ac = *(*int32)(unsafe.Add(a, _consts[185]))
	m.StepsLeft = b - 1
	ad = Fn2795(m, ac, 0, 8559127, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	goto b
g:
	if R != 0 {
		goto q
	}
	S = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto b
c:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		goto s
	}
	v = J
t:
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(w+(as|v)<<2)))
	if K == -1 {
		goto h
	}
	x = K + w
	L = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if L == c {
		z = x
		goto i
	}
	o = x
	p = L
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(at != v) != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != au {
		goto j
	}
	m.StepsLeft = b - 1
	av = Fn6131(m, p+16, c+16, N)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		z = o
		goto i
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if O == -1 {
		goto h
	}
	y = O + w
	P = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if P != c {
		o = y
		p = P
		goto u
	}
	z = y
i:
	Q = z
v:
	R = Q
	goto g
m:
	if q != 45 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if uint32((af-58)&255) < 246 {
		goto c
	}
	goto n
w:
	if g == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aj&4 != 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = G + (an|l)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto e
	}
	n = I + G
	ao = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if l == ao {
		goto z
	}
A:
	H = n + 12
	goto y
a:
	goto w
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ah == 45 {
		goto B
	}
	if f < 0 {
		g = h
		goto a
	}
C:
	g = 1
	goto a
B:
	if f-1 < 0 {
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0 - f
	goto C
D:
	R = u
	goto g
f:
	goto D
e:
	u = 0
	goto f
x:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ak) <= uint32(l) {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = al + l<<4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if am != 0 {
		u = F
		goto f
	}
	goto e
z:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ap == 0 {
		u = n
		goto f
	}
	goto A
s:
	m.StepsLeft = b - 1
	aq = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = ar
	goto t
h:
	Q = 0
	goto v
q:
	S = 3
	goto r
}
func Fn5494(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, s, t, u, g, v, i, w, c, e, x, h, f, j, k int32
	var y, z, l, n, A, B, o, C, D, E, F, p, q int32
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	t = Fn2837(m, s, 8466404, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(g-48)))
	if v == -1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = 1
	if uint32(e) < uint32(int32(uint32(c)>>(uint(e)%32))&e+c&e+int32(uint32(c)>>2)&e+int32(uint32(c)>>3)&e) {
		goto d
	}
	h = g - 40
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 1
	k = 0
	if base.B2i32(f&j == k)|c&j == k {
		goto e
	}
	l = 8
	n = 0
	if base.B2i32(f&l == n)|c&l == n {
		goto f
	}
	o = 256
	if base.B2i32(c&o == 0)|f&o != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(g-16)))
	m.StepsLeft = b - 1
	Fn4479(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	p = E
	q = F
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = q&65535 | p&-65536
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	i = 0
	m.StepsLeft = b - 1
	Fn4551(m, i, 8507004, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8525155, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, _consts[186]))
	m.StepsLeft = b - 1
	Fn2776(m, y, 8488753, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, _consts[186]))
	m.StepsLeft = b - 1
	Fn2776(m, A, 8488703, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	p = f
	q = c
	goto h
}
func Fn5564(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, F, k, G, H, s, I, J, d, K, c, L, l, N, n, O int32
	var t, o, P, p, h, u, v, w, x, q, y, z, A, r, B, C int32
	var Q, i, e, j, R, D, S, T, U, V, W, X, E, Y, f int32
	g = 0
	F = m.G0
	k = F - 16
	m.G0 = k
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G != 0 {
		f = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	switch H {
	case 0, 2:
		goto e
	case 1:
		goto f
	default:
		f = g
	}
a:
	m.G0 = k + 16
	m.StepsLeft = b
	return f
f:
	J = 47
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(J)
	m.StepsLeft = b - 1
	d = Fn5543(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	c = l0 - -64
	if c&3 == 0 {
		h = c
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L == 0 {
		goto g
	}
	l = c + 1
	if l&3 == 0 {
		h = l
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if N == 0 {
		i = l
		goto d
	}
	n = c + 2
	if n&3 == 0 {
		h = n
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O == 0 {
		i = n
		goto d
	}
	t = 3
	o = c + t
	if o&t == 0 {
		h = o
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if P == 0 {
		i = o
		goto d
	}
	p = c + 4
	if p&3 != 0 {
		i = p
		goto d
	}
	h = p
c:
	u = h - 5
	v = h - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 4
	x = u + w
	q = v + w
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = q
		goto h
	}
	A = x
	r = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	C = A + B
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Q != 0 {
		A = C
		r = r + B
		goto i
	}
	i = C
d:
	e = i - c
j:
	if d == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	U = Fn4521(m, d+16, T, k+15, 1, c, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = U
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 != 0 {
		f = g
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	E = X - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		f = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	f = g
	goto a
e:
	s = 0
	m.StepsLeft = b - 1
	Fn4551(m, s, 8499515, s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		f = -1
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	e = 0
	goto j
k:
	m.StepsLeft = b - 1
	j = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	D = j + 16
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(e+D))) = uint8(S)
	f = g
	goto a
l:
	base.MemoryCopy(m, D, c, e)
	goto m
}
func Fn5589(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, d, G, H, I, J, K, p, q, r, L, N, O int32
	var i, P, j, Q, s, k, R, l, e, t, u, v, w, n, x, y int32
	var z, o, A, B, S, g, f, h, T, C, U int32
	D = m.G0
	c = D - 4096
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(d-4148)))
	if G != 1 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d-4152)))
	if H != 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d-4104))))
	if I == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	J = Fn5564(m, d-4168)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J == -1 {
		goto e
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(d-4156)))
	if p == 0 {
		goto h
	}
	r = p
i:
	m.StepsLeft = b - 1
	L = Fn185(m, r+16, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L == 0 {
		goto f
	}
	if c&3 == 0 {
		e = c
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if O == 0 {
		goto j
	}
	i = c + 1
	if i&3 == 0 {
		e = i
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if P == 0 {
		g = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		e = j
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Q == 0 {
		g = j
		goto b
	}
	s = 3
	k = c + s
	if k&s == 0 {
		e = k
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if R == 0 {
		g = k
		goto b
	}
	l = c + 4
	if l&3 != 0 {
		g = l
		goto b
	}
	e = l
a:
	t = e - 5
	u = e - 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	n = u + v
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = n
		goto k
	}
	z = w
	o = n
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if S != 0 {
		z = B
		o = o + A
		goto l
	}
	g = B
b:
	f = g - c
m:
	m.StepsLeft = b - 1
	h = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	C = h + 16
	if f != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(f+C))) = uint8(U)
e:
	m.G0 = c + 4096
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto e
	}
d:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(d-4152)))
	if q == 0 {
		goto f
	}
	r = q
	goto i
j:
	f = 0
	goto m
n:
	base.MemoryCopy(m, C, c, f)
	goto o
}
func Fn5678(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, d, t, u, v, o, e, w, x, y, z, A, f, k int32
	var B, p, C, D, E, F, G, H, q, g, I, l, h, J, K, n int32
	var i, L, N, j, O int32
	_ = G
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	u = Fn2837(m, s, 8526769, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != -1 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	o = -64
	e = d + o
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(d-56)))
	z = *(*int32)(unsafe.Add(a, uint32(d-48)))
	A = *(*int32)(unsafe.Add(a, uint32(d-44)))
	f = z
	k = A
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto h
	}
	q = 0
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I&4 != 0 {
		goto i
	}
	n = 8
	i = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == g {
		j = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+n))))
	if N != 0 {
		goto c
	}
	n = n + 24
	i = i + 1
	goto j
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if B == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	D = Fn5679(m, x+o, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	G = Fn5672(m, e, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
d:
	f = f + (y<<1&8 ^ 24)
	k = k - 1
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(d-20))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(d-40)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(d-16))) = j
	goto k
i:
	l = 8
	h = q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == g {
		j = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+l))))
	if K == 0 {
		l = l + 16
		h = h + 1
		goto l
	}
	j = h
	goto a
c:
	j = i
	goto a
	goto c
}
func Fn5704(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, h, Y, Z, i, aa, ab, c, j, N, k, ac, w, l, ad, ae int32
	var x, n, af, ag, o, y, z, d, A, ah, O, p, B, ai, aj, q int32
	var C, ak, al, r, P, s, am, D, an, t, Q, R, ao, ap, aq, S int32
	var ar, T, e, f, E, as, U, u, F, at, au, v, G, av, aw, g int32
	var H, I, V, ax, ay, J, K, W, az, aA, L int32
	X = m.G0
	h = X - 16
	m.G0 = h
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Y != 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(b, uint32(i-40)))
	if aa == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(b, uint32(i-12)))
	c = i + -64
	j = i - 16
	N = 0
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if ac&4 != 0 {
		goto o
	}
	x = 8
	n = N
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == k {
		o = k
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(af+x))))
	if ag != 0 {
		goto q
	}
	x = x + 24
	n = n + 1
	goto p
b:
	m.G0 = h + 16
	m.StepsLeft = a
	return
m:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		goto b
	}
f:
	m.StepsLeft = a
	return
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
r:
	y = ab & 1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(d) < uint32(z) {
		goto t
	}
	A = d
u:
	ah = *(*int32)(unsafe.Add(b, uint32(c)+8))
	O = ah & 4
	if O != 0 {
		goto v
	}
	q = d
	C = d*24 + 8
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == A {
		goto c
	}
	ak = *(*int32)(unsafe.Add(b, uint32(c)+16))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(ak+C))))
	if al != 0 {
		r = q
		goto g
	}
	q = q + 1
	C = C + 24
	goto w
a:
	*(*int32)(unsafe.Add(b, uint32(j))) = o
	goto r
o:
	w = 8
	l = N
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == k {
		o = k
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(ad+w))))
	if ae == 0 {
		w = w + 16
		l = l + 1
		goto x
	}
	o = l
	goto a
q:
	o = n
	goto a
y:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = y | 2
	goto b
h:
	goto y
d:
	if s != 0 {
		goto z
	}
	D = 0
A:
	if D == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(b, _consts[76]))
	if an != 0 {
		goto h
	}
	t = 0
	Q = *(*int32)(unsafe.Add(b, uint32(D)))
	R = *(*int32)(unsafe.Add(b, uint32(Q)+16))
	ao = *(*int32)(unsafe.Add(b, uint32(R)+240))
	ap = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	m.StepsLeft = a - 1
	Fn4111(m, ap, Q, R, h, t, t, t)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if S != 0 {
		goto B
	}
	T = t
C:
	if y != T {
		goto D
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	f = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(f) < uint32(e) {
		goto E
	}
	E = f
F:
	as = *(*int32)(unsafe.Add(b, uint32(c)+8))
	U = as & 4
	if U != 0 {
		goto G
	}
	v = f
	G = f*24 + 8
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == E {
		goto e
	}
	av = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(av+G))))
	if aw != 0 {
		g = v
		goto i
	}
	v = v + 1
	G = G + 24
	goto H
t:
	A = z
	goto u
c:
	s = 0
	goto d
g:
	if uint32(z) <= uint32(r) {
		goto c
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if O != 0 {
		goto I
	}
	s = P + r*24
	goto d
v:
	p = d
	B = d<<4 | 8
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == A {
		goto c
	}
	ai = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(ai+B))))
	if aj != 0 {
		r = p
		goto g
	}
	p = p + 1
	B = B + 16
	goto J
I:
	s = P + r<<4
	goto d
z:
	am = *(*int32)(unsafe.Add(b, uint32(s)))
	D = am
	goto A
B:
	m.StepsLeft = a - 1
	Fn4337(m, h)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto f
	}
	T = base.B2i32(S == 3)
	goto C
D:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = y ^ 3
	goto b
j:
	goto s
E:
	E = e
	goto F
e:
	goto j
i:
	if uint32(e) <= uint32(g) {
		goto e
	}
	if U != 0 {
		goto K
	}
	J = g
	K = g*24 + 32
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if J == e-1 {
		goto k
	}
	W = J + 1
	az = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(az+K))))
	if aA == 0 {
		J = W
		K = K + 24
		goto L
	}
	L = W
l:
	*(*int32)(unsafe.Add(b, uint32(j))) = L
	goto j
G:
	u = f
	F = f<<4 | 8
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == E {
		goto e
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)+16))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at+F))))
	if au != 0 {
		g = u
		goto i
	}
	u = u + 1
	F = F + 16
	goto M
k:
	L = e
	goto l
K:
	H = g
	I = g<<4 + 24
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == e-1 {
		goto k
	}
	V = H + 1
	ax = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ax+I))))
	if ay == 0 {
		H = V
		I = I + 16
		goto N
	}
	L = V
	goto l
}
func Fn5710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, n, o, p, c, e, q, d, r, j, s, t, u, f, v int32
	var g, w, x, y, z, h, A, B, k, C, D, E int32
	var F int64
	i = 11253624
	l = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[18])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	o = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	p = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	c = o
	e = p
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (C - k) >> 4
	m.StepsLeft = b - 1
	D = Fn2535(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return D
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if q == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	s = *(*int32)(unsafe.Add(a, _consts[19]))
	if j == s {
		goto e
	}
	f = j
f:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	g = v + 16
	*(*int32)(unsafe.Add(a, _consts[18])) = g
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[19]))
	if x == g {
		goto g
	}
	h = g
h:
	F = *(*int64)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(h))) = F
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = B + 16
b:
	c = c + (n<<1&8 ^ 24)
	e = e - 1
	goto c
e:
	m.StepsLeft = b - 1
	Fn4333(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, _consts[18]))
		f = u
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn4333(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	h = z
	goto h
}
func Fn5736(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, z, f, j, k, A, B, C, D, l, n, o, p int32
	var q, g, d, r, E, F, h, s, t, u, G, i, v, H, e, I int32
	var J int64
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	y = Fn2837(m, x, 8466404, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 <= f {
		goto d
	}
e:
	B = *(*int32)(unsafe.Add(a, _consts[188]))
	m.StepsLeft = b - 1
	Fn2812(m, B, 1, 8490932, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	D = *(*int32)(unsafe.Add(a, uint32(j-28)))
	l = D & 2
	n = 0
	if l != 0 {
		goto g
	}
	o = 4
h:
	if l != 0 {
		goto i
	}
	p = 0
j:
	q = k + p
	g = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 0
	if base.B2i32(d == r)|base.B2i32(f <= g) == r {
		goto l
	}
	if d == 0 {
		goto m
	}
	h = d + 8
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s&65280 == 0 {
		e = h
		goto c
	}
	if s&255 == 10 {
		goto n
	}
	i = h
o:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
	e = i
c:
	J = *(*int64)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l1))) = J
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j-40)))
	A = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if f < A {
		goto f
	}
	goto e
g:
	o = n
	goto h
i:
	p = 4
	goto j
l:
	q = d + o
	g = g + 1
	goto k
m:
	E = *(*int32)(unsafe.Add(a, _consts[188]))
	m.StepsLeft = b - 1
	Fn2812(m, E, 1, 8407268, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = t + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if G == 0 {
		e = u
		goto c
	}
	i = u
	goto o
}
func Fn5750(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, f, n, o, g, p, q, r, s, t, u, v int32
	var w, d, x, h, y, z, A, i, B, C, D, E, F, G, H, I int32
	var J, K, L, N int32
	_, _, _, _ = r, y, E, L
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = e - 40
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	g = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	q = *(*int32)(unsafe.Add(a, uint32(e-28)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	r = Fn4465(m, g, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	v = Fn4431(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	d = o
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	E = Fn4465(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn2535(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn4508(m, G, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	L = Fn4465(m, K, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	h = d + 8
	m.StepsLeft = b - 1
	y = Fn4465(m, x, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if A != 0 {
		goto f
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d = C
	goto c
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	goto g
}
func Fn5785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, j, k, l, n, o, e, p, q, r, s, c, t, g, u int32
	var v, w, d, x, h, y, z, A, B int32
	var C, D int64
	if l1 == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j == 4 {
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn5781(m, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[76]))
	if o != 0 {
		goto b
	}
	e = l
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(p) <= uint32(e) {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = s + e<<4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if t != 0 {
		goto g
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v != 0 {
		goto i
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(c))) = D
b:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4551(m, f, 8394234, f)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = k
	goto e
f:
	q = *(*int32)(unsafe.Add(a, _consts[189]))
	m.StepsLeft = b - 1
	Fn2776(m, q, 8490948, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = C
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn4336(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn5818(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, l, n, f, o, p, g, q, h, r, s, c, t, i, u int32
	var d, v, j, w int32
	e = 3
	if l2&e == e {
		goto c
	}
	if l2&1 != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if j&65280 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	k = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if n != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn2856(m, l0, 8516785, 4, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = l1 + 16
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn2856(m, l0, 8389803, 8, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	goto f
g:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	goto h
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if i&65280 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	m.StepsLeft = b
	return
}
func Fn5863(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, u, d, v, j, k, w, l, f, x, y, z int32
	var A, n, e, B, C, D, o, E, F, G, g, H, I, h, i, J int32
	var K, p, L, N, O, P, Q int32
	q = m.G0
	c = q - 32
	m.G0 = c
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 27
	m.StepsLeft = b - 1
	t = Fn2837(m, s, 8515522, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch v - 6 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 10 {
		goto h
	}
	l = d
	f = j
i:
	switch f {
	case 0:
		n = 8464064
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
	A = Fn2802(m, f)
	a = m.M
	b = m.StepsLeft
	e = A
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8458630, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	H = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	h = 0
	i = 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if uint32(h) < uint32(J) {
		goto n
	}
	goto b
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	g = G
	goto e
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	m.StepsLeft = b - 1
	o = Fn5861(m, C, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o != 0 {
		g = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	f = w
	goto i
d:
	e = n
	goto c
k:
	n = 8477836
	goto d
j:
	e = 8481809
	goto c
l:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e = z + 16
	goto c
n:
	K = *(*int32)(unsafe.Add(a, uint32(g)+288))
	p = K + i
	L = *(*int32)(unsafe.Add(a, uint32(p-4)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	O = Fn4125(m, L, N, 6)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5328(m, l1, O, 1, 2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = h + 1
	i = i + 8
	goto m
}
func Fn5872(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, f, z, A, d, g, B, h, c, i, C, D, E, F, G, H int32
	var I, J, j, k, K, L, N, O, P, Q, l, R, t, n, o, p int32
	var u, v, w, q, x, r, y, s int32
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[190]))
	if f == e {
		s = e
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d = A
	g = z * 24
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		s = e
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if B == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if C&4 == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if D&4 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E != F {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G != H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != J {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if j != k {
		goto g
	}
d:
	s = d
b:
	m.StepsLeft = b
	return s
a:
	y = 24
	d = d + y
	g = g - y
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != R {
		goto a
	}
	t = 16
	n = 0
	if l == n {
		r = n
		goto e
	}
	o = j + t
	p = k + t
	u = l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if v == w {
		goto i
	}
	r = v - w
e:
	if r == 0 {
		goto d
	}
	goto a
c:
	if h != i {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K != L {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if N != O {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P == Q {
		goto d
	}
	goto a
i:
	q = 1
	x = u - q
	if x != 0 {
		o = o + q
		p = p + q
		u = x
		goto h
	}
	r = n
	goto e
}
func Fn5873(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, g, n, o, p, f, q, e, r, s, h, t, i, j, u int32
	var d, v, k, w, x, y, z int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	g = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4321(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if q&4 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if r&64 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 11253396 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4610(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2636(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	j = 0
	*(*int32)(unsafe.Add(a, _consts[143])) = j
	*(*int32)(unsafe.Add(a, _consts[144])) = j
	goto d
h:
	m.StepsLeft = b - 1
	Fn2636(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5898(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, u, c, h, i, v, e, w, x, j, y, z, f, A, k, l int32
	var B, C, n, o, p, q, r, s, t, D, E, g, F, G int32
	d = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto d
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = a - 1
	y = Fn2829(m, e, c+12, j)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	n = e
	o = j
	p = 4
f:
	q = 9
	r = p
	s = n
	t = o
g:
	m.StepsLeft = a - 1
	Fn2807(m, q, t, 0, r, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn5888(m, l1, F, g, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	E = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g = E
	goto b
d:
	i = 1
	m.StepsLeft = a - 1
	Fn2806(m, i, 2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		q = i
		r = 0
		s = d
		t = d
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	if h == 1 {
		g = 0
		goto b
	}
	f = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if A == 4 {
		goto j
	}
	l = 2
	m.StepsLeft = a - 1
	B = Fn2822(m, f, c+8, l)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto i
	}
	n = f
	o = l
	p = 0
	goto f
e:
	x = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = x
	goto c
j:
	k = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	g = k
	goto b
}
func Fn5899(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, f, r, O, s, P, l, Q, t, u, R, S, v, w, x, y int32
	var T, U, z, A, V, n, c, W, i, X, j, Y, B, k, Z, o int32
	var d, C, D, E, F, p, G, H, I, q, J, K, aa, g, e, h int32
	var ab, L, ac int32
	N = m.G0
	f = N - 16
	m.G0 = f
	r = 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != r {
		goto e
	}
	l = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 4 {
		goto f
	}
	u = 1
	m.StepsLeft = b - 1
	R = Fn2822(m, l, f+12, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if R != 0 {
		goto g
	}
	v = u
	w = l
	x = 9
h:
	y = 0
	m.StepsLeft = b - 1
	Fn2807(m, x, v, y, y, w)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
i:
	m.G0 = f + 16
	m.StepsLeft = b
	return
d:
	A = z - 260
	if uint32(A) <= 151 {
		goto j
	}
	n = 0
k:
	if n != 0 {
		goto l
	}
	c = 8526785
m:
	if c&3 == 0 {
		d = c
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if W == 0 {
		goto n
	}
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if X == 0 {
		g = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Y == 0 {
		g = j
		goto b
	}
	B = 3
	k = c + B
	if k&B == 0 {
		d = k
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Z == 0 {
		g = k
		goto b
	}
	o = c + 4
	if o&3 != 0 {
		g = o
		goto b
	}
	d = o
a:
	C = d - 5
	D = d - 4
o:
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
		goto o
	}
	I = F
	q = p
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	K = I + J
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aa != 0 {
		I = K
		q = q + J
		goto p
	}
	g = K
b:
	e = g - c
q:
	m.StepsLeft = b - 1
	h = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	L = h + 16
	if e != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(e+L))) = uint8(ac)
	goto i
g:
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = U
	goto d
e:
	s = 1
	m.StepsLeft = b - 1
	Fn2806(m, s, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		v = 0
		w = 0
		x = r
		goto h
	}
c:
	m.StepsLeft = b
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t
	z = t
	goto d
j:
	V = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[191])))
	n = V
	goto k
l:
	c = n
	goto m
n:
	e = 0
	goto q
r:
	base.MemoryCopy(m, L, c, e)
	goto s
}
func Fn5900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, h, O, P, x, c, o, i, d, y, Q, R, S, T, U, V int32
	var W, X, e, z, g, Y, A, p, Z, B, q, aa, C, r, ab, D int32
	var s, ac, E, t, ad, F, G, ae, u, H, af, I, J, n, ag, v int32
	var ah, ai, w, j, aj, ak, f, al, K, am, an, ao, k, ap, L, aq int32
	var l int32
	_ = an
	N = m.G0
	h = N - 16
	m.G0 = h
	if l1 == 1 {
		goto k
	}
	if l2 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	k = Fn4609(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	L = k + 16
	if l1 != 0 {
		goto m
	}
n:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+L))) = uint8(aq)
	l = k
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return l
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	P = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[192])))
	l = P
	goto a
l:
	x = 0
	c = 5381
	o = x
	i = x
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + o
	y = l1 + i
	if 8 <= uint32(y) {
		goto p
	}
	g = l0 - i
	switch y - 1 {
	case 0:
		goto q
	case 1:
		E = c
		t = g
		goto d
	case 2:
		goto r
	case 3:
		C = c
		r = g
		goto e
	case 4:
		goto s
	case 5:
		A = c
		p = g
		goto f
	case 6:
		goto t
	default:
		u = c
	}
u:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	I = H + (af|u)<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto w
	}
	n = J + H
	ag = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ag != u|-2147483648 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if v == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ah != l1 {
		goto c
	}
	m.StepsLeft = b - 1
	ai = Fn6131(m, v+16, l0, l1)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		w = n
		goto g
	}
c:
	I = n + 12
	goto v
x:
	if w != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	f = Fn4609(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	K = f + 16
	if l1 != 0 {
		goto z
	}
A:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+K))) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	m.StepsLeft = b - 1
	an = Fn4455(m, l2, f, h)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	l = f
	goto a
p:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	z = 8
	c = Q + (R+(S+(T+(U+(V+(W+(X+c*e)*e)*e)*e)*e)*e)*e)*e
	o = o + z
	i = i - z
	goto o
h:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	u = ae + F*33
	goto u
d:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	F = ad + E*33
	G = t + 1
	goto h
i:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	E = ac + D*33
	t = s + 1
	goto d
e:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	D = ab + C*33
	s = r + 1
	goto i
j:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	C = aa + B*33
	r = q + 1
	goto e
f:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	B = Z + A*33
	q = p + 1
	goto j
t:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	A = Y + c*33
	p = l0 - i + 1
	goto f
q:
	F = c
	G = g
	goto h
r:
	D = c
	s = g
	goto i
s:
	B = c
	q = g
	goto j
g:
	goto x
w:
	w = 0
	goto g
y:
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aj&64 != 0 {
		l = j
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
	l = j
	goto a
b:
	m.StepsLeft = b
	return 0
z:
	base.MemoryCopy(m, K, l0, l1)
	goto A
m:
	base.MemoryCopy(m, L, l0, l1)
	goto n
}
func Fn5909(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, n, e, o, c, p, q, r, s, t, f, u int32
	var v, g, w, x, y, h, z int32
	var A, B int64
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	k = Fn2837(m, j, 8466404, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	e = Fn4355(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4589(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 77309411328
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(q)
	A = *(*int64)(unsafe.Add(a, _consts[193]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int64)(unsafe.Add(a, _consts[194]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	r = int32(*(*uint16)(unsafe.Add(a, _consts[195])))
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(r)
	m.StepsLeft = b - 1
	s = Fn122(m, c, e, 16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
	f = 3
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	g = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	h = y - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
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
a:
	m.StepsLeft = b
	return
d:
	f = 2
	goto e
}
func Fn5969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, d, f, e, k, l, g, b int32
	var h, i int64
	j = m.G0
	d = j - 32
	m.G0 = d
	switch l1 - 1 {
	case 0:
		b = l1
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 28
b:
	b = -1
a:
	m.G0 = d + 32
	m.StepsLeft = c
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2 + 4
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	l = m.Wasi_snapshot_preview1.Fd_fdstat_set_flags(m, l0, k&4095)
	a = m.M
	c = m.StepsLeft
	g = l & 65535
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = g
	goto b
d:
	m.StepsLeft = c - 1
	f = Fn5984(m, l0, d+8)
	a = m.M
	c = m.StepsLeft
	if f != 0 {
		goto g
	}
	h = *(*int64)(unsafe.Add(a, uint32(d)+16))
	i = h & 64
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if base.B2i32(h&16386 == 0) == 0 {
		goto h
	}
	if base.B2i32(i == 0) == 0 {
		goto i
	}
	b = e | 134217728
	goto a
c:
	b = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[8])) = f
	goto b
h:
	if base.B2i32(i == 0) != 0 {
		b = e | 67108864
		goto a
	}
	b = e | 335544320
	goto a
i:
	b = e | 268435456
	goto a
f:
	b = 0
	goto a
}
func Fn6001(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, e, h, q, r, c, i, f, j, s, g, k int32
	var l, n, o, t int64
	p = m.G0
	d = p - 16
	m.G0 = d
	m.StepsLeft = b - 1
	e = Fn5994(m, l0, d+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	h = -1
	if e == h {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[196]))
	r = m.G0
	c = r - 96
	m.G0 = c
	if 7 < uint32(l1) {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn5988(m, e, 1, q, c+32)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto e
	}
	f = 0
	if l1 == f {
		g = f
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn5984(m, e, c+8)
	a = m.M
	b = m.StepsLeft
	if j != 0 {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if s == 3 {
		goto g
	}
	l = 2
h:
	if 4 <= uint32(l1) {
		goto i
	}
	n = 0
j:
	o = base.I64_extend_i32_u(l1<<5&64) | n
	t = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if o&t == o {
		g = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = 2
a:
	g = -1
b:
	m.G0 = c + 96
	k = g
k:
	m.G0 = d + 16
	m.StepsLeft = b
	return k
c:
	*(*int32)(unsafe.Add(a, _consts[8])) = 44
	k = h
	goto k
d:
	*(*int32)(unsafe.Add(a, _consts[8])) = 28
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[8])) = i
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[8])) = j
	goto a
g:
	l = 16384
	goto h
i:
	n = l
	goto j
}
func Fn6052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, t, u, e, h, v, w, f, j, c, x, O, k, P, l, Q int32
	var y, n, R, p, g, z, A, B, C, q, D, E, F, r, G, H int32
	var S, i, I, J, K, L, s, o, T, U, V, d int32
	if l0 == 14 {
		goto f
	}
	u = 65535
	e = l0 & u
	h = l0 >> 16
	if base.B2i32(e != u)|base.B2i32(5 < h) == 0 {
		goto g
	}
	f = 8581403
	switch h - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		d = f
	case 3:
		goto j
	case 4:
		goto k
	}
a:
	m.StepsLeft = a
	return d
f:
	N = *(*int32)(unsafe.Add(b, uint32(l1)))
	if N != 0 {
		goto l
	}
	t = 8529151
m:
	m.StepsLeft = a
	return t
l:
	t = 8551439
	goto m
g:
	v = *(*int32)(unsafe.Add(b, uint32(l1+h<<2)))
	if v != 0 {
		goto n
	}
	w = 8533991
o:
	m.StepsLeft = a
	return w
n:
	w = v + 8
	goto o
e:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if T == 0 {
		d = o
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1+h<<2)))
	m.StepsLeft = a - 1
	V = Fn6051(m, o, U)
	b = m.M
	a = m.StepsLeft
	d = V
	goto a
d:
	if e != 0 {
		goto p
	}
	s = j
q:
	if h == 1 {
		d = s
		goto a
	}
	o = s
	goto e
k:
	if 3 < uint32(e) {
		d = f
		goto a
	}
	j = 10416736
	goto d
j:
	if e == 0 {
		o = f
		goto e
	}
	d = f
	goto a
i:
	if 49 < uint32(e) {
		d = f
		goto a
	}
	j = 10416416
	goto d
h:
	if 1 < uint32(e) {
		d = f
		goto a
	}
	j = 10416400
	goto d
p:
	c = j
	x = e
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if O == 0 {
		goto s
	}
	k = c + 1
	if k&3 == 0 {
		g = k
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if P == 0 {
		i = k
		goto c
	}
	l = c + 2
	if l&3 == 0 {
		g = l
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Q == 0 {
		i = l
		goto c
	}
	y = 3
	n = c + y
	if n&y == 0 {
		g = n
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if R == 0 {
		i = n
		goto c
	}
	p = c + 4
	if p&3 != 0 {
		i = p
		goto c
	}
	g = p
b:
	z = g - 5
	A = g - 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	q = A + B
	D = *(*int32)(unsafe.Add(b, uint32(q)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = q
		goto t
	}
	F = C
	r = q
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	S = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if S != 0 {
		F = H
		r = r + G
		goto u
	}
	i = H
c:
	I = i - c
v:
	J = 1
	K = I + c + J
	L = x - J
	if L != 0 {
		c = K
		x = L
		goto r
	}
	s = K
	goto q
s:
	I = 0
	goto v
}
func Fn6084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, q, k, c, l, n, o, p, r, s, b int32
	var d int32
	e = 0
	if l0 == e {
		d = e
		goto c
	}
	if l1 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	g = base.I32_extend8_s(f)
	if 0 <= g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[197]))
	if h != 0 {
		goto e
	}
	i = 28034768
	*(*int32)(unsafe.Add(a, _consts[197])) = i
	j = i
f:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q == 0 {
		b = 1
		goto b
	}
	k = f - 194
	if 50 < uint32(k) {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[198])))
	l = 6
	if base.B2i32(c<<(uint(l1*l-l)%32) < 0)&base.B2i32(uint32(l1) <= 3) != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	o = int32(uint32(n) >> 3)
	if 7 < uint32(o-16|(o+c>>26)) {
		goto a
	}
	p = n - 128 | c<<6
	if 0 <= p {
		b = 2
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if 63 < uint32(r-128) {
		goto a
	}
	if 0 <= p<<6 {
		b = 3
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if 63 < uint32(s-128) {
		goto a
	}
	b = 4
b:
	d = b
c:
	return d
a:
	*(*int32)(unsafe.Add(a, _consts[8])) = 25
	b = -1
	goto b
d:
	d = base.B2i32(g != 0)
	goto c
e:
	j = h
	goto f
}
func Fn6099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, w, x, y, ad, g, j, ae, z, A, B, C, k, D, l, E int32
	var F, h, G, af, H, I, J, f, ag, K, L, N, ah, O, n, P int32
	var Q, ai, R, o, p, S, aj, q, T, U, ak, al, d, V, am, e int32
	var r, an, W, c, X, ao, s, t, ap, aq, ar, Y, Z, aa, as, ab int32
	var ac, at, au, i, av, u int32
	_, _, _, _ = ag, aq, as, av
	v = 8515888
	w = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	x = 4
	y = w & 255
	ad = int32(*(*uint8)(unsafe.Add(b, _consts[199])))
	if base.B2i32(y == ad)|0 == 0 {
		goto d
	}
	D = v
	l = x
e:
	if l == 0 {
		goto f
	}
	E = D
	F = l
g:
	h = E
	G = F
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if w&255 == af {
		goto i
	}
	H = 1
	I = G - H
	if I != 0 {
		h = h + H
		G = I
		goto h
	}
f:
	J = 0
j:
	if J == 0 {
		goto k
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	ag = base.B2i32(f == 114)
	if f == 114 {
		goto l
	}
	K = 268435456
m:
	L = 43
	m.StepsLeft = a - 1
	N = Fn6136(m, l1, L)
	b = m.M
	a = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if ah == L {
		goto n
	}
	O = 0
o:
	if O != 0 {
		goto p
	}
	n = K
q:
	P = 120
	m.StepsLeft = a - 1
	Q = Fn6136(m, l1, P)
	b = m.M
	a = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if ai == P {
		goto r
	}
	R = 0
s:
	if R != 0 {
		goto t
	}
	o = n
u:
	if f == 114 {
		goto v
	}
	p = o | 4096
w:
	if f == 119 {
		goto x
	}
	S = p
y:
	aj = m.G0
	q = aj - 16
	m.G0 = q
	m.StepsLeft = a - 1
	T = Fn5994(m, l0, q+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	U = -1
	if T == U {
		goto z
	}
	ak = *(*int32)(unsafe.Add(b, _consts[196]))
	m.StepsLeft = a - 1
	al = Fn5990(m, T, ak, S|base.B2i32(f == 97))
	b = m.M
	a = m.StepsLeft
	d = al
A:
	m.G0 = q + 16
	if d < 0 {
		u = 0
		goto a
	}
	V = 0
	am = m.G0
	e = am - 32
	m.G0 = e
	r = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	m.StepsLeft = a - 1
	an = Fn6130(m, 8515888, r, 4)
	b = m.M
	a = m.StepsLeft
	if an == V {
		goto B
	}
	W = 0
	m.StepsLeft = a - 1
	c = Fn6155(m, 1144)
	b = m.M
	a = m.StepsLeft
	if c == W {
		i = W
		goto b
	}
	X = 0
	base.MemoryFill(m, c, X, int32(112))
	m.StepsLeft = a - 1
	ao = Fn6135(m, l1, 43)
	b = m.M
	a = m.StepsLeft
	if ao == X {
		goto C
	}
	t = V
D:
	m.StepsLeft = a - 1
	ap = Fn6135(m, l1, 101)
	b = m.M
	a = m.StepsLeft
	if ap != 0 {
		goto E
	}
	Y = r
F:
	if Y&255 == 97 {
		goto G
	}
	ac = t
H:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = c + 120
	if ac&8 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	at = Fn5999(m, d)
	b = m.M
	a = m.StepsLeft
	if at == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = 10
c:
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 3800
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 3801
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 3802
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 3803
	m.StepsLeft = a - 1
	au = Fn6111(m, c)
	b = m.M
	a = m.StepsLeft
	i = au
b:
	m.G0 = e + 32
	if i != 0 {
		u = i
		goto a
	}
	m.StepsLeft = a - 1
	av = Fn5982(m, d)
	b = m.M
	a = m.StepsLeft
	u = 0
a:
	m.StepsLeft = a
	return u
d:
	g = v
	j = x
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = *(*int32)(unsafe.Add(b, uint32(g)))
	z = ae ^ y*16843009
	A = -2139062144
	if (16843008-z|z)&A != A {
		E = g
		F = j
		goto g
	}
	B = 4
	C = g + B
	k = j - B
	if 3 < uint32(k) {
		g = C
		j = k
		goto I
	}
	D = C
	l = k
	goto e
i:
	J = h
	goto j
k:
	*(*int32)(unsafe.Add(b, _consts[8])) = 28
	m.StepsLeft = a
	return 0
l:
	K = 67108864
	goto m
n:
	O = N
	goto o
p:
	n = 335544320
	goto q
r:
	R = Q
	goto s
t:
	o = n | 16384
	goto u
v:
	p = o
	goto w
x:
	S = p | 32768
	goto y
z:
	*(*int32)(unsafe.Add(b, _consts[8])) = 44
	d = U
	goto A
B:
	*(*int32)(unsafe.Add(b, _consts[8])) = 28
	i = 0
	goto b
C:
	if r == 114 {
		goto J
	}
	s = 4
K:
	*(*int32)(unsafe.Add(b, uint32(c))) = s
	t = s
	goto D
J:
	s = 8
	goto K
E:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = 1
	m.StepsLeft = a - 1
	aq = Fn5969(m, d, 2, e+16)
	b = m.M
	a = m.StepsLeft
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	Y = ar
	goto F
G:
	Z = 0
	m.StepsLeft = a - 1
	aa = Fn5969(m, d, 3, Z)
	b = m.M
	a = m.StepsLeft
	if aa&1 == Z {
		goto L
	}
M:
	ab = t | 128
	*(*int32)(unsafe.Add(b, uint32(c))) = ab
	ac = ab
	goto H
L:
	*(*int32)(unsafe.Add(b, uint32(e))) = aa | 1
	m.StepsLeft = a - 1
	as = Fn5969(m, d, 4, e)
	b = m.M
	a = m.StepsLeft
	goto M
}
func Fn6110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, o, p, q, n, x, r, y, s, g, z, A, B, t, C int32
	var e, D, u, h, E, v, F, G, i, j, k, d, H, f, w, I int32
	l = 0
	c = l1 * l2
	o = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = p - 1 | p
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q&8 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = n
	x = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = n + x
	r = 0
e:
	if r != 0 {
		f = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	s = y
f:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(s-g) < uint32(c) {
		goto g
	}
	if c == 0 {
		i = l0
		j = g
		k = l
		d = c
		goto b
	}
	t = 0
	C = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if C < t {
		i = l0
		j = g
		k = l
		d = c
		goto b
	}
	e = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+(l0+c)-1))))
	if D == 10 {
		goto i
	}
	u = e - 1
	if c+u != 0 {
		e = u
		goto h
	}
	i = l0
	j = g
	k = 0
	d = c
b:
	if d != 0 {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = H + d
	f = d + k
a:
	if c == f {
		goto l
	}
	I = base.I32_div_u_s(f, l1)
	m.StepsLeft = b
	return I
c:
	s = o
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = q | 32
	r = -1
	goto e
g:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = A
		goto a
	}
m:
	m.StepsLeft = b
	return 0
i:
	h = e + c
	E = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	m.StepsLeft = b - 1
	v = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto m
	}
	if uint32(v) < uint32(h) {
		f = v
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	i = l0 + h
	j = G
	k = h
	d = 0 - e
	goto b
j:
	base.MemoryCopy(m, j, i, d)
	goto k
l:
	if l1 != 0 {
		goto n
	}
	w = 0
o:
	m.StepsLeft = b
	return w
n:
	w = l2
	goto o
}
func Fn6187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var p, c, d, f, q, r, s, j, e, t, k, g, l, u, h, n int32
	var v, w, x, i, y, z, A, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = p
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(d) <= 127 {
		goto f
	}
	s = base.I32_rem_u_s(d, l3)
	j = 12
	e = l4 + s*j + j
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t == d {
		g = e
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k != 0 {
		e = l4 + k*12
		goto g
	}
	g = 0
h:
	if g == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(A+i))) = uint8(z)
b:
	c = c + 4
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return o
j:
	o = 15
	goto c
e:
	m.StepsLeft = b
	return 0
a:
	goto j
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(r+f))) = uint8(d)
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		o = 1
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(h+n) {
		goto a
	}
	if h != 0 {
		goto k
	}
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+n, l, h)
	goto l
}
func Fn6189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, b, i, j, k, u, d, e, l, v, n, o, p, w, x, y int32
	var q, z, f, r, g, A, h, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = t
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		s = 0
		goto c
	}
	i = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = i & 255
	if 0 <= i {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(j*12+l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = b + 1
	if d == 2097151 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(z) <= uint32(q) {
		h = e
		goto a
	}
	f = e
	r = d
	g = q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+g<<2))) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = f
	goto b
c:
	m.StepsLeft = c
	return s
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	s = 15
	goto c
a:
	goto g
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(u) <= uint32(k) {
		h = b
		goto a
	}
	f = b + 1
	r = j
	g = k
	goto f
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(v) < uint32(n+o) {
		h = b
		goto a
	}
	p = n << 2
	if p != 0 {
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + y
	b = e
	goto b
h:
	m.StepsLeft = c
	return 1
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+o<<2, l, p)
	goto j
}
func Fn6228(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, e, n, i, x, y, z, o, A, B, C, f, p, D, E, R int32
	var q, j, F, g, r, G, H, k, s, t, I, J, S, u, l, K int32
	var h, v, L, N, c, w, d, T, O, U, V, W, X, P int32
	Q = m.G0
	e = Q - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	i = 16711935
	x = 8
	y = 24
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = base.I32_rotr(n&i, x) | base.I32_rotr(n, y)&i
	z = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = base.I32_rotr(z&i, x) | base.I32_rotr(z, y)&i
	o = 10316720
	A = 56
	B = int32(uint32(n)>>3) & 63
	if uint32(B) < uint32(A) {
		C = A
	} else {
		C = 120
	}
	f = C - B
	p = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	D = 3
	E = p + f<<(uint(D)%32)
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = E
	R = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = R + base.B2i32(uint32(E) < uint32(p)) + int32(uint32(f)>>29)
	q = int32(uint32(p)>>(uint(D)%32)) & 63
	j = 64 - q
	if uint32(f) < uint32(j) {
		r = 0
		G = q
	} else {
		F = l1 + 40
		if j != 0 {
			base.MemoryCopy(m, q+F, o, j)
		} else {
		}
		m.StepsLeft = a - 1
		Fn4777(m, l1, F)
		b = m.M
		a = m.StepsLeft
		g = j
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(f) <= uint32(g+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn4777(m, l1, o+g)
			b = m.M
			a = m.StepsLeft
			g = g - -64
			continue
			break
		}
		r = g
		G = 0
	}
	H = f - r
	if H != 0 {
		base.MemoryCopy(m, l1+G+40, o+r, H)
	} else {
	}
	k = 8
	s = e + k
	t = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	I = 64
	J = t + I
	*(*int32)(unsafe.Add(b, uint32(l1)+32)) = J
	S = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(l1)+36)) = S + base.B2i32(uint32(J) < uint32(t)) + 0
	u = int32(uint32(t)>>3) & 63
	l = I - u
	if uint32(k) < uint32(l) {
		v = 0
		L = u
	} else {
		K = l1 + 40
		if l != 0 {
			base.MemoryCopy(m, u+K, s, l)
		} else {
		}
		m.StepsLeft = a - 1
		Fn4777(m, l1, K)
		b = m.M
		a = m.StepsLeft
		h = l
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(k) <= uint32(h+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn4777(m, l1, s+h)
			b = m.M
			a = m.StepsLeft
			h = h - -64
			continue
			break
		}
		v = h
		L = 0
	}
	N = k - v
	if N != 0 {
		base.MemoryCopy(m, l1+L+40, s+v, N)
	} else {
	}
	c = l0
	w = int32(uint32(l2+3) >> 2)
	d = l1
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if w != 0 {
			T = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
			*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(T)
			O = 1
			U = int32(*(*uint16)(unsafe.Add(b, uint32(d)+2)))
			*(*uint8)(unsafe.Add(b, uint32(c+O))) = uint8(U)
			V = *(*int32)(unsafe.Add(b, uint32(d)))
			W = int32(uint32(V) >> 8)
			*(*uint8)(unsafe.Add(b, uint32(c+2))) = uint8(W)
			X = *(*int32)(unsafe.Add(b, uint32(d)))
			*(*uint8)(unsafe.Add(b, uint32(c+3))) = uint8(X)
			P = 4
			c = c + P
			w = w - O
			d = d + P
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(104))
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
