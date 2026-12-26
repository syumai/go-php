package p58

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p52"
	"unsafe"
)

func Fn42(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, c, d, e, k, f, g, l int32
	var n int64
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if 0 <= h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(c) < 2147483639 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10405(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.StepsLeft = b
	return l0
d:
	m.StepsLeft = b
	return l0
c:
	if uint32(c) <= 10 {
		goto e
	}
	d = c & 2147483640
	m.StepsLeft = b - 1
	e = Fn10408(m, d+8)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d - 2147483640
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	f = e
f:
	g = c + 1
	if g != 0 {
		goto g
	}
h:
	goto d
e:
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(c)
	f = l0
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, f, j, g)
	goto h
}
func Fn111(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, P, ak, Q, al, R, am, an, S, ao, c, x, f, g, y, ap int32
	var T, o, z, aq, ar, p, A, as, at, h, B, C, U, au, av, D int32
	var E, V, aw, ax, F, q, i, G, ay, W, r, H, az, aA, s, I int32
	var aB, aC, t, aD, X, aE, aF, Y, Z, aa, aG, aH, k, aI, d, ab int32
	var e, l, ac, J, K, aJ, ad, aK, ae, aL, aM, aN, u, af, aO, ag int32
	var aP, j, ah, n, aQ, v, L, aR, aS, w, N, aT, aU, ai, O, aV int32
	var aW, aX int32
	var aY int64
	m.StepsLeft = b - 1
	Fn4647(m, l0+128)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = P
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if ak == P {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = al - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn4646(m, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto e
	}
f:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = S
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	if ao == S {
		goto q
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if aH != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	e = ab + k*12
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == d {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k != ac {
		goto r
	}
	u = l
s:
	if 4294967293 < uint32(u-1) {
		goto g
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	if af == 255 {
		goto g
	}
	aO = af - 1
	*(*uint8)(unsafe.Add(a, uint32(u)+10)) = uint8(aO)
g:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ag != 255 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	j = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ah) < uint32(j) {
		goto v
	}
	n = ah
w:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aQ&4 != 0 {
		goto x
	}
	w = j
	N = j*24 + 8
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == n {
		O = n
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+N))))
	if aU != 0 {
		ai = w
		goto h
	}
	w = w + 1
	N = N + 24
	goto y
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	x = c + 32
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(g) < uint32(f) {
		goto z
	}
	y = g
A:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = ap & 4
	if T != 0 {
		goto B
	}
	p = g
	A = g*24 + 8
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == y {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+A))))
	if at != 0 {
		h = p
		goto i
	}
	p = p + 1
	A = A + 24
	goto C
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(i) < uint32(q) {
		goto D
	}
	G = i
E:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = ay & 4
	if W == 0 {
		goto F
	}
	s = i
	I = i<<4 | 8
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == G {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+I))))
	if aC != 0 {
		t = s
		goto l
	}
	s = s + 1
	I = I + 16
	goto G
z:
	y = f
	goto A
d:
	goto j
i:
	if uint32(f) <= uint32(h) {
		goto d
	}
	if T != 0 {
		goto H
	}
	D = h
	E = h*24 + 32
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == f-1 {
		goto m
	}
	V = D + 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+E))))
	if ax == 0 {
		D = V
		E = E + 24
		goto I
	}
	F = V
n:
	*(*int32)(unsafe.Add(a, uint32(x))) = F
	goto j
B:
	o = g
	z = g<<4 | 8
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == y {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+z))))
	if ar != 0 {
		h = o
		goto i
	}
	o = o + 1
	z = z + 16
	goto J
m:
	F = f
	goto n
H:
	B = h
	C = h<<4 + 24
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == f-1 {
		goto m
	}
	U = B + 1
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+C))))
	if av == 0 {
		B = U
		C = C + 16
		goto K
	}
	F = U
	goto n
o:
	if aa != 3 {
		goto a
	}
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+73)) = uint8(aG)
	m.StepsLeft = b
	return
D:
	G = q
	goto E
k:
	aa = 3
	goto o
l:
	aD = base.B2i32(uint32(q) <= uint32(t))
	if uint32(q) <= uint32(t) {
		goto L
	}
	X = 2
M:
	if aD|W != 0 {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+t*24)+20))
	if aF != 0 {
		goto O
	}
	Y = 2
P:
	Z = Y
Q:
	aa = Z
	goto o
F:
	r = i
	H = i*24 + 8
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == G {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+H))))
	if aA != 0 {
		t = r
		goto l
	}
	r = r + 1
	H = H + 24
	goto R
L:
	X = 3
	goto M
N:
	Z = X
	goto Q
O:
	Y = 1
	goto P
S:
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(aW+aX*12)+4)) = aV + 1
	goto a
b:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	goto S
r:
	J = ac
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == J {
		m.StepsLeft = b - 1
		Fn4531(m, k)
		a = m.M
		b = m.StepsLeft
		aN = *(*int32)(unsafe.Add(a, uint32(e)))
		u = aN
		goto s
	}
	K = ab + J*12
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if d != aJ {
		aM = *(*int32)(unsafe.Add(a, uint32(K)+8))
		J = aM
		goto T
	}
	if 4294967293 < uint32(l-1) {
		goto p
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+10)))
	if ad == 255 {
		goto p
	}
	aK = ad - 1
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(aK)
p:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if ae != 255 {
		goto U
	}
V:
	aY = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aY
	m.StepsLeft = b - 1
	Fn4531(m, k)
	a = m.M
	b = m.StepsLeft
	goto b
U:
	aL = ae + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aL)
	goto V
t:
	aP = ag + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aP)
	goto u
v:
	n = j
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	goto b
h:
	O = ai
	goto c
x:
	v = j
	L = j<<4 | 8
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == n {
		O = n
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+L))))
	if aS != 0 {
		ai = v
		goto h
	}
	v = v + 1
	L = L + 16
	goto W
}
func Fn124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, d, n, f, e, g, o, p, q, r, s, h, i int32
	_ = p
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = a - 1
	k = Fn718(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn4978(m, l3&-8+24)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	f = d + 16
	if l3 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(l3+f))) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(g)+16))
	m.StepsLeft = a - 1
	p = Fn114(m, g, o, e, 8532469, 11, e, 1, c, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	if s != 0 {
		goto e
	}
	h = 0
f:
	i = h
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
b:
	i = -1
	goto g
c:
	base.MemoryCopy(m, f, l2, l3)
	goto d
e:
	h = -1
	goto f
}
func Fn127(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, o, p, q, g, r, s, c, t, h, i, j, u, f int32
	var k, v, d, w int32
	var x int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn128(m, l0+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn129(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+48))
	r = *(*int32)(unsafe.Add(a, uint32(g)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	c = m.T0[s].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h&65280 == 0 {
		d = c
		goto c
	}
	if h&255 == 10 {
		goto e
	}
	f = c
f:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	d = f
c:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if u == 0 {
		d = j
		goto c
	}
	f = j
	goto f
}
func Fn147(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, q, r, d, s, e, t, i, u, j, k, l, f, n, g int32
	var v, o, p int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if c&1 != 0 {
		goto b
	}
	d = c
c:
	s = *(*int32)(unsafe.Add(b, _consts[2]))
	e = s << 2
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if t == 1 {
		goto d
	}
	i = 12620864
e:
	u = *(*int32)(unsafe.Add(b, uint32(i)))
	j = u << 2
	k = *(*int32)(unsafe.Add(b, uint32(e+(d+j))))
	switch k {
	case 0, 2:
		goto a
	default:
	}
	l = 4
	f = e - l
	n = k
	g = j + e + d + l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto g
	}
	if f == 0 {
		goto a
	}
	o = 4
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	if p != 0 {
		f = f - o
		n = p
		g = g + o
		goto f
	}
a:
	m.StepsLeft = a
	return
b:
	q = *(*int32)(unsafe.Add(b, _consts[3]))
	r = *(*int32)(unsafe.Add(b, uint32(q+c)))
	d = r
	goto c
d:
	i = 12620868
	goto e
g:
	m.StepsLeft = a
	return
}
func Fn206(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, c, j, k, h, l, n, o, e, d, p, q, r, s, t int32
	var f int32
	_ = j
	g = 1
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if i == g {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	j = Fn4562(m, c, l1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h != 2 {
		f = h
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+8))
	n = *(*int32)(unsafe.Add(b, uint32(c)+16))
	o = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = o
	d = n
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn4563(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = t
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f - 1
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	f = g
	goto b
a:
	m.StepsLeft = a
	return
g:
	e = e - 1
	d = d + (l<<1&8 ^ 24)
	goto d
e:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if p == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = q
	goto f
}
func Fn208(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, j, k, d, e, l, f, g, n, o, p int32
	_ = k
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if h&1 != 0 {
		goto c
	}
	k = 12716208
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, _consts[4])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d
	if l1 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if n == 149 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = g
	*(*int32)(unsafe.Add(a, uint32(f))) = 12716576
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if o != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[4])) = d
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4647(m, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = b - 1
	Fn4470(m, c, 8464858, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn529(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	Fn4647(m, l0+112)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto f
}
func Fn224(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, e, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	m.StepsLeft = a - 1
	Fn198(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+192))
	if c == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+6)))
	if g&64 == 0 {
		goto b
	}
	d = c - 48
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = h - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(c-44)))
	if j&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4630(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4647(m, l0+56)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, l0+72)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+96)))
	if o != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	if 2 <= uint32(q) {
		goto g
	}
c:
	m.StepsLeft = a - 1
	Fn4360(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4369(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn4647(m, l0+88)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
g:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	Fn4563(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	Fn4930(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, c, k, f, g, h, l, n, i, o, p, q, r, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(j) <= uint32(l2) {
		d = -1
		goto a
	}
	e = l1 + l2*24
	c = *(*int32)(unsafe.Add(a, uint32(e)+40))
	k = *(*int32)(unsafe.Add(a, uint32(e)+44))
	f = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if f&65280 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&15 != 8 {
		goto d
	}
	h = 0
e:
	if h == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4651(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
c:
	i = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o != 11 {
		d = i
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn3201(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		d = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = -1
a:
	m.StepsLeft = b
	return d
d:
	h = g & 128
	goto e
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn235(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, g, h, i, r, d, s, t, j, u, v, k, l, n int32
	var o, w, x, e, p int32
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 127
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto c
	}
	if g == 0 {
		e = f
		goto a
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 4 {
		goto d
	}
	j = 1
	m.StepsLeft = a - 1
	u = Fn696(m, d, c+12, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto e
	}
	k = 9
	l = d
	n = j
f:
	o = 0
	m.StepsLeft = a - 1
	Fn672(m, k, n, o, o, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(p)+40)) = 4
	*(*int32)(unsafe.Add(b, uint32(p)+32)) = e
	goto g
e:
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = x
	goto a
c:
	h = 1
	i = 0
	m.StepsLeft = a - 1
	Fn671(m, i, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = h
		l = 0
		n = i
		goto f
	}
b:
	m.StepsLeft = a
	return
d:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	e = t
	goto a
}
func Fn311(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, k, l, g, c, h, n, i, o, d, p, q, j int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if k&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	g = l - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h&64 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	i = n - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto a
	}
	if h&128 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if d == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	j = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	m.StepsLeft = b
	return
}
func Fn320(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, d, e, f, j, k, l, g, n, h, o int32
	_ = k
	m.StepsLeft = a - 1
	c = Fn4978(m, 24)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 22
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	f = 16
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(j)
	*(*uint8)(unsafe.Add(b, uint32(c+17))) = uint8(e)
	m.StepsLeft = a - 1
	k = Fn319(m, l0, c, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	h = n - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto b
	}
	if g&128 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn385(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, h, f, i, j, g, c, l, b, k, n int32
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 160 <= uint32(h-f) {
		goto a
	}
	i = 176
	j = h - e
	if uint32(j) <= uint32(i) {
		goto b
	}
	g = j
c:
	m.StepsLeft = d - 1
	c = Fn4978(m, g)
	a = m.M
	d = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[6])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + g
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 176
	b = c + 16
e:
	base.MemoryCopy(m, b, l0, int32(156))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n & -129
	m.StepsLeft = d
	return b
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 160
	b = f
	goto e
b:
	g = i
	goto c
d:
	m.StepsLeft = d
	return 0
}
func Fn459(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, l, B, C, D, E, e, n, o, F, G, f, g, H, p int32
	var h, q, c, d, I, r, J, K, s, i, t, j, k, u, L, N int32
	var O, v, w, P, Q, R, S, x, y int32
	_ = F
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch z - 6 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 34, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	n = e + 88
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto i
	}
	f = o
j:
	g = *(*int32)(unsafe.Add(a, uint32(n)+16))
	H = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(g+(H|f)<<2)))
	if p == -1 {
		goto c
	}
	h = p + g
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q == l2 {
		j = h
		goto d
	}
	c = h
	d = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(I != f) != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if r != J {
		goto e
	}
	m.StepsLeft = b - 1
	K = Fn10583(m, d+16, l2+16, r)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		j = c
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == -1 {
		goto c
	}
	i = s + g
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t != l2 {
		c = i
		d = t
		goto k
	}
	j = i
d:
	k = j
l:
	if k == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if L&4 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	m.StepsLeft = b
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e = E
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	l = Fn3210(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if O == 8 {
		goto o
	}
	y = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	F = Fn4485(m, l2)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = G
	goto j
c:
	k = 0
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if N != e {
		goto f
	}
	goto n
o:
	v = 2
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(w)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+40))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, l2, v, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto q
	}
	x = v
r:
	y = x
	goto p
q:
	x = 3
	goto r
}
func Fn460(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, b, d, l, f, n, o, p, h, q, i, r, s, e, g, t int32
	var j, u int32
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l == 6 {
		e = l2
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if f&65280 != 0 {
		goto c
	}
	h = f
d:
	if h&255 == 6 {
		goto e
	}
	m.StepsLeft = c - 1
	i = Fn702(m, b, 2)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i != 0 {
		e = b
		g = i
		goto b
	}
	m.StepsLeft = c - 1
	Fn677(m, 2, 4, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = b
f:
	m.StepsLeft = c - 1
	Fn4647(m, j)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c - 1
	Fn459(m, l0, l1, g)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != b {
		goto g
	}
	j = e
	goto f
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	h = p
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	e = b
	g = q
	goto b
a:
	m.StepsLeft = c
	return
}
func Fn468(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, r, g, s, d, t, u, h, i, v, j, k, l, n, w int32
	var c, o, x, y, z, A, B, C, p, q int32
	e = 0
	f = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != f {
		goto c
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn689(m, d, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto b
	}
	j = d
	k = 9
	l = h
	n = 4
e:
	m.StepsLeft = a - 1
	Fn672(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	o = *(*int32)(unsafe.Add(b, _consts[7]))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if x == 92 {
		goto f
	}
	m.StepsLeft = a - 1
	B = Fn4502(m, o, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = B
g:
	if p != 0 {
		goto h
	}
	q = 2
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	c = u
	goto b
f:
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	z = Fn4500(m, o, c+17, y-1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = z
	goto g
h:
	q = 3
	goto i
}
func Fn484(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, r, g, s, t, f, d, e, u, h int32
	var v, w, x, i, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn709(m, l, 8477598, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	g = Fn4575(m, 12620148, r)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	f = t
e:
	if f != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+44))
	i = x
	j = 6
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto c
d:
	f = 0
	goto e
f:
	m.StepsLeft = b - 1
	d = Fn10596(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto h
	}
i:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(v)
	i = e
	j = 262
	goto g
h:
	base.MemoryCopy(m, h, f, d)
	goto i
}
func Fn506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, j, f, k, c, g, l, h, n, i, o int32
	if l1 != 0 {
		goto c
	}
	c = 0
d:
	m.StepsLeft = a - 1
	g = Fn507(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if h&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	i = n - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return g
c:
	m.StepsLeft = a - 1
	d = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4978(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	f = e + 16
	if d != 0 {
		goto f
	}
g:
	k = 0
	*(*uint8)(unsafe.Add(b, uint32(d+f))) = uint8(k)
	c = e
	goto d
a:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, f, l1, d)
	goto g
e:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return g
}
func Fn516(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, h, f, t, i, u, j, v, w, x, c, y int32
	var k, l, n, z, g, o, A, d, B int32
	var C int64
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+108))
	m.StepsLeft = b - 1
	c = Fn793(m, j, v, x, 0, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k&65280 == 0 {
		d = c
		goto a
	}
	if k&255 == 10 {
		goto f
	}
	g = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	d = g
a:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto h
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	t = Fn4717(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 12621812
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 12621688
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = l + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if z == 0 {
		d = n
		goto a
	}
	g = n
	goto g
}
func Fn517(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, h, f, t, i, u, j, v, w, x, c, y int32
	var k, l, n, z, g, o, A, d, B int32
	var C int64
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+124))
	m.StepsLeft = b - 1
	c = Fn793(m, j, v, x, 0, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k&65280 == 0 {
		d = c
		goto a
	}
	if k&255 == 10 {
		goto f
	}
	g = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	d = g
a:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto h
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	t = Fn4717(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 12621812
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 12621688
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = l + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if z == 0 {
		d = n
		goto a
	}
	g = n
	goto g
}
func Fn518(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, h, f, t, i, u, j, v, w, x, c, y int32
	var k, l, n, z, g, o, A, d, B int32
	var C int64
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+116))
	m.StepsLeft = b - 1
	c = Fn793(m, j, v, x, 0, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k&65280 == 0 {
		d = c
		goto a
	}
	if k&255 == 10 {
		goto f
	}
	g = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	d = g
a:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto h
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	t = Fn4717(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 12621812
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 12621688
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = l + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if z == 0 {
		d = n
		goto a
	}
	g = n
	goto g
}
func Fn523(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, h, f, t, i, u, j, v, w, x, c, y int32
	var k, l, n, z, g, o, A, d, B int32
	var C int64
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+104))
	m.StepsLeft = b - 1
	c = Fn793(m, j, v, x, 1, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k&65280 == 0 {
		d = c
		goto a
	}
	if k&255 == 10 {
		goto f
	}
	g = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	d = g
a:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto h
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	t = Fn4717(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 12621812
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 12621688
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = l + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if z == 0 {
		d = n
		goto a
	}
	g = n
	goto g
}
func Fn554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, d, h, l, n, o, p, q, c, r, s, t, u, f int32
	var i, v, g int32
	j = m.G0
	e = j - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if k != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, r, l1, l2)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return g
c:
	if i != 10 {
		g = f
		goto b
	}
	v = 10
	*(*uint8)(unsafe.Add(b, uint32(l1+f))) = uint8(v)
	g = f + 1
	goto b
d:
	d = 0
	h = 42
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l2 == d {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l, e+15, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(b, uint32(e)+15)))
	if o != 0 {
		goto g
	}
	c = -1
h:
	if base.B2i32(c == -1)|base.B2i32(c == 10) != 0 {
		f = d
		i = c
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(l1+d))) = uint8(c)
	d = d + 1
	h = c
	goto e
f:
	f = l2
	i = h
	goto c
a:
	m.StepsLeft = a
	return 0
g:
	c = q
	goto h
}
func Fn564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, f, k, c, d, l, g, h, n, o, p, q, r, s, t int32
	var e int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i == 2 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if o&4 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	q = Fn799(m, l0, p+l2*20)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		e = 0
		goto c
	}
a:
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn681(m, s, l1, l2+1, 8483357)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = -1
c:
	m.StepsLeft = b
	return e
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	f = j + l2*28
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if k != 64 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	h = 0
	if g&65280 == h {
		e = h
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
}
func Fn592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, o, p, q, e, f, g, h, r, i, j, k, l, s, d int32
	n = l0
	m.StepsLeft = c - 1
	b = Fn576(m, 28)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(p)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(n)
	if l1 != 0 {
		q = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
		if q&65534 == 64 {
			e = 20
		} else {
			e = 4
		}
		f = *(*int32)(unsafe.Add(a, uint32(l1+e)))
		g = *(*int32)(unsafe.Add(a, _consts[11]))
		if uint32(f) < uint32(g) {
			h = f
		} else {
			h = g
		}
		d = h
	} else {
		if l2 != 0 {
			r = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
			if r&65534 == 64 {
				i = 20
			} else {
				i = 4
			}
			j = *(*int32)(unsafe.Add(a, uint32(l2+i)))
			k = *(*int32)(unsafe.Add(a, _consts[11]))
			if uint32(j) < uint32(k) {
				l = j
			} else {
				l = k
			}
			d = l
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
			s = *(*int32)(unsafe.Add(a, _consts[11]))
			d = s
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	m.StepsLeft = c
	return b
}
func Fn622(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	o := m.M
	var f, c, i, j, g, d, k, l, a, h, n, e int32
	f = 0
	if l1 == f {
		e = f
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(o, uint32(l0))))
	i = 255
	if base.B2i32(base.B2i32(c == 95)|base.B2i32(126 < uint32(c))|base.B2i32(229 < uint32((c-91)&i)) == 0)&base.B2i32(uint32((c-123)&i) < 230) != 0 {
		e = f
		goto a
	}
	j = 1
	g = l0 + j
	d = l1 - j
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = base.B2i32(d == 0)
	if d == 0 {
		e = k
		goto a
	}
	l = 1
	a = int32(*(*uint8)(unsafe.Add(o, uint32(g))))
	h = 255
	n = 229
	if base.B2i32(126 < uint32(a))|base.B2i32(245 < uint32((a-58)&h))|base.B2i32(a == 95)|(base.B2i32(uint32(n) < uint32((a-91)&h))|base.B2i32(uint32(n) < uint32((a-123)&h))) != 0 {
		g = g + l
		d = d - l
		goto b
	}
	e = k
a:
	m.StepsLeft = b
	return e
}
func Fn663(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, f, d, h, i, j, k, e, l, n, o, p, q int32
	_, _ = l, p
	g = m.G0
	b = g - 304
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+32)) = l0
	f = b + 48
	m.StepsLeft = a - 1
	d = Fn10564(m, f, 256, 8707027, b+32)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(c, _consts[11]))
	if i != l1 {
		goto c
	}
	e = d
d:
	if l2 != 0 {
		goto e
	}
b:
	o = *(*int32)(unsafe.Add(c, _consts[12]))
	m.StepsLeft = a - 1
	p = Fn506(m, o, b+48, 0)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.G0 = b + 304
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = l1
	m.StepsLeft = a - 1
	j = Fn10564(m, d+f, 256-d, 8604057, b+16)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = j + d
	goto d
e:
	*(*int32)(unsafe.Add(c, uint32(b))) = l2
	m.StepsLeft = a - 1
	l = Fn10564(m, b+48+e, 256-e, 8706948, b)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn669(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, c, y, z, d, e, A, B, f int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch g - 1 {
	case 0:
		goto a
	case 1, 2:
		goto b
	case 3:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	default:
		f = 0
	}
i:
	m.StepsLeft = b
	return f
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	c = Fn4575(m, 12620148, x)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d = z
k:
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	if d != 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+192))
	f = B
	goto i
g:
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.StepsLeft = b
	return v
f:
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+184))
	m.StepsLeft = b
	return t
e:
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+120))
	m.StepsLeft = b
	return r
d:
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+180))
	m.StepsLeft = b
	return p
c:
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+176))
	m.StepsLeft = b
	return n
b:
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+172))
	m.StepsLeft = b
	return k
a:
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+168))
	m.StepsLeft = b
	return i
j:
	d = 0
	goto k
l:
	A = *(*int32)(unsafe.Add(a, uint32(e)+188))
	m.StepsLeft = b
	return A
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, f, o, p, g, q, r, h, i, s, j, e, t, u int32
	var v, w, k, d, x, y int32
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if n != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l1&-2 == 16 {
		goto f
	}
	if base.B2i32(f != 6)|base.B2i32(3 < uint32(l1-30)) != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p + g
	q = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	m.StepsLeft = b - 1
	Fn678(m, l0, 8500660, c+g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto d
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if h == 10 {
		goto g
	}
	j = l2
	e = h
h:
	switch e {
	case 0:
		k = 8510066
		goto e
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 8:
		goto k
	}
	m.StepsLeft = b - 1
	w = Fn667(m, e)
	a = m.M
	b = m.StepsLeft
	d = w
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	x = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	m.StepsLeft = b - 1
	Fn678(m, l0, 8498578, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	goto a
f:
	if f != 6 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn679(m, l0, 8447528, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	e = s
	goto h
e:
	d = k
	goto b
j:
	k = 8535465
	goto e
i:
	d = 8542427
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = v + 16
	goto b
}
func Fn712(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, h, f, i, j, g, b, l, d, n, o, p int32
	var k int64
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 16 <= uint32(h-f) {
		goto a
	}
	i = 32
	j = h - e
	if uint32(j) <= uint32(i) {
		goto b
	}
	g = j
c:
	m.StepsLeft = c - 1
	b = Fn4978(m, g)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[6])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	d = b + 16
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(o+p))) = d
	m.StepsLeft = c
	return d
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 16
	d = f
	goto e
b:
	g = i
	goto c
d:
	m.StepsLeft = c
	return 0
}
func Fn715(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, f, i, d, j, k, l, n, o, p, q, r, s, t int32
	var u, v, e int32
	var w int64
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h&33554431 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	t = Fn3201(m, l0, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = -1
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if f&65280 != 0 {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	l = Fn3201(m, c, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn3237(m, l1, c, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	e = 0
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	goto f
a:
	m.StepsLeft = b
	return 0
}
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, b, h, e, f, i, j, k, l, n, o int32
	var p int64
	d = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	e = h + l0*20
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if base.B2i32(f&33554431 == d)|l4&f == d {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	m.StepsLeft = c - 1
	l = Fn4765(m, b+32)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	m.StepsLeft = c - 1
	Fn4464(m, l3, 8589561, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return
}
func Fn785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, d, e, j, k, l, n, o, p, f, q int32
	_, _ = g, l
	g = 12716212
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = l0
	m.StepsLeft = b - 1
	c = Fn4978(m, l3&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if l3 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+d))) = uint8(e)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, c, l4, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[14])) = h
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, d, e, j, k, l, n, o, f, p int32
	_ = g
	g = 12716212
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = l0
	m.StepsLeft = b - 1
	c = Fn4978(m, l3&-8+24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if l3 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+d))) = uint8(e)
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+44))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, l1, c, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[14])) = h
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, f, h, p, z, e, j, A, q, c, r, B, k, l, C int32
	var D, E, s, t, u, F, v, w, G, H, i, x, y, I, n, J int32
	var K, L, N, g int32
	var O, P int64
	_, _ = D, F
	o = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		g = o
		goto a
	}
	switch l1 {
	case 0:
		goto d
	case 1, 2, 3, 5:
		goto e
	case 4:
		goto f
	default:
		g = o
	}
a:
	m.StepsLeft = b
	return g
f:
	n = 0
	if l2 == n {
		g = n
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = P
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	N = K | L&254
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(N)
	g = n
	goto a
e:
	y = 0
	if l2 == y {
		g = y
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	m.StepsLeft = b
	return 0
d:
	if l2 == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	h = l0 + 66
	p = 0
	z = m.G0
	e = z - 32
	m.G0 = e
	j = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	m.StepsLeft = b - 1
	A = Fn10582(m, 8608688, j, 4)
	a = m.M
	b = m.StepsLeft
	if A == p {
		goto h
	}
	q = 0
	m.StepsLeft = b - 1
	c = Fn10607(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == q {
		i = q
		goto b
	}
	r = 0
	base.MemoryFill(m, c, r, int32(112))
	m.StepsLeft = b - 1
	B = Fn10587(m, h, 43)
	a = m.M
	b = m.StepsLeft
	if B == r {
		goto i
	}
	l = p
j:
	m.StepsLeft = b - 1
	C = Fn10587(m, h, 101)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto k
	}
	s = j
l:
	if s&255 == 97 {
		goto m
	}
	w = l
n:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if w&8 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	G = Fn10445(m, f)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
c:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 6085
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 6086
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 6087
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6088
	m.StepsLeft = b - 1
	H = Fn10562(m, c)
	a = m.M
	b = m.StepsLeft
	i = H
b:
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	if i != 0 {
		goto o
	}
	x = -1
p:
	m.StepsLeft = b
	return x
g:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, _consts[15])) = 28
	i = 0
	goto b
i:
	if j == 114 {
		goto q
	}
	k = 4
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	l = k
	goto j
q:
	k = 8
	goto r
k:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	m.StepsLeft = b - 1
	D = Fn10411(m, f, 2, e+16)
	a = m.M
	b = m.StepsLeft
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = E
	goto l
m:
	t = 0
	m.StepsLeft = b - 1
	u = Fn10411(m, f, 3, t)
	a = m.M
	b = m.StepsLeft
	if u&1 == t {
		goto s
	}
t:
	v = l | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = v
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = u | 1
	m.StepsLeft = b - 1
	F = Fn10411(m, f, 4, e)
	a = m.M
	b = m.StepsLeft
	goto t
o:
	x = 0
	goto p
}
func Fn845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, p, k, l, n, q, r, s, t, u, i int32
	var j, o, v int32
	c = l1
	d = l2
	e = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = l0 + e
	if d == 0 {
		goto d
	}
	g = d - 1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if h == 43 {
		goto e
	}
	if base.B2i32(h != 37)|base.B2i32(uint32(g) < 2) != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if base.B2i32(uint32(k-48) < 10)|base.B2i32(uint32(k|32-97) < 6) == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if base.B2i32(uint32(l-48) < 10)|base.B2i32(uint32(l|32-97) < 6) == 0 {
		goto a
	}
	n = c + 1
	q = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	r = Fn847(m, q)
	b = m.M
	a = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(b, uint32(n)+1)))
	m.StepsLeft = a - 1
	t = Fn847(m, s)
	b = m.M
	a = m.StepsLeft
	u = t + r<<4
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(u)
	i = c + 2
	j = d - 3
b:
	o = 1
	c = i + o
	d = j
	e = e + o
	goto c
d:
	v = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(v)
	m.StepsLeft = a
	return e
e:
	p = 32
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(p)
	i = c
	j = g
	goto b
a:
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(h)
	i = c
	j = g
	goto b
}
func Fn857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, i, f, j, k, l, n, e, o, g, p int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if 2 <= uint32(l2) {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	n = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[16])))
	e = n
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&64 != 0 {
		goto e
	}
	g = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	m.StepsLeft = b - 1
	Fn858(m, l0, c, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	d = Fn4981(m, l2, 1, 24)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if l2 != 0 {
		goto g
	}
h:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+f))) = uint8(j)
	e = d
	goto a
b:
	m.StepsLeft = b
	return
g:
	base.MemoryCopy(m, f, l1, l2)
	goto h
d:
	k = *(*int32)(unsafe.Add(a, _consts[17]))
	e = k
	goto a
e:
	g = 6
	goto f
}
func Fn872(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, u, g, h, o, j, v, k, p, l, n, w, q, x, r int32
	var d, i, y, z, e, f, A, s, B, C, D int32
	_, _ = y, C
	t = m.G0
	c = t - 16
	m.G0 = c
	m.StepsLeft = a - 1
	u = Fn4501(m, l0, 8614477, 10)
	b = m.M
	a = m.StepsLeft
	if u == 0 {
		goto b
	}
	g = 8614477
	h = 0
	m.StepsLeft = a - 1
	Fn10441(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn10588(m, g, 61)
	b = m.M
	a = m.StepsLeft
	if g == o {
		goto d
	}
	j = o - g
	v = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[18]))))
	if v != 0 {
		d = h
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[19]))
	if k == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(k)))
	if p == 0 {
		d = h
		goto a
	}
	l = p
	n = k + 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	w = Fn10598(m, g, l, j)
	b = m.M
	a = m.StepsLeft
	if w == 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(b, uint32(n)))
	if r != 0 {
		l = r
		n = n + 4
		goto e
	}
	d = h
a:
	i = d
h:
	if i == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	e = Fn10596(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	f = Fn4978(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	s = f + 16
	if e != 0 {
		goto j
	}
k:
	B = 0
	*(*uint8)(unsafe.Add(b, uint32(e+s))) = uint8(B)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	C = Fn4544(m, l0, 8614477, 10, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	i = 0
	goto h
l:
	d = q + 1
	goto a
f:
	q = l + j
	x = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if x == 61 {
		goto l
	}
	goto g
i:
	m.StepsLeft = a - 1
	y = Fn4561(m, l0, 8614477, 10)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
j:
	base.MemoryCopy(m, s, i, e)
	goto k
}
func Fn991(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, d, h, e, g, k, l int32
	var f, i, n int64
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = j
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 246 <= uint32((d-58)&255) {
		goto a
	}
	switch d - 43 {
	case 0, 2:
		goto a
	case 1:
		goto c
	default:
	}
	if d == 0 {
		goto d
	}
c:
	h = c + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	c = h
	goto b
a:
	e = c + 1
	g = d
	f = 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch g - 43 {
	case 0, 2:
		goto f
	default:
	}
	m.StepsLeft = a - 1
	n = Fn992(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto g
	}
	m.StepsLeft = a
	return n * f
d:
	m.StepsLeft = a
	return -9999999
f:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	if g == 45 {
		goto h
	}
	i = f
i:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	e = e + 1
	g = k
	f = i
	goto e
h:
	i = 0 - f
	goto i
g:
	m.StepsLeft = a
	return 0
}
func Fn992(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, e, c, g, h, l, i, f, n, j, o, p int32
	var q int64
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if 246 <= uint32((e-58)&255) {
		goto c
	}
	if e != 0 {
		goto d
	}
	m.StepsLeft = a
	return -9999999
e:
	m.StepsLeft = a - 1
	f = Fn4986(m, 1, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	j = c - 1
	if j != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	q = Fn10578(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return q
c:
	c = 1
	g = e
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(9 < uint32((g-48)&255))|base.B2i32(uint32(l1) <= uint32(c-1)) != 0 {
		goto e
	}
	h = c + d
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	l = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	c = c + 1
	g = l
	goto h
d:
	i = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	d = i
	goto b
a:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, f, d, j)
	goto g
}
func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, e, o, p, q, r, h, s, f, i, d, t, j, u, k int32
	var l, v, n, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 16 {
		goto b
	}
	f = c
	i = g
c:
	if i <= 15 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	e = Fn993(m, c, c+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(e))) = -4294966529
	m.StepsLeft = b - 1
	q = Fn4987(m, 8589930)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
		h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		s = *(*int32)(unsafe.Add(a, uint32(h)+8))
		f = h
		i = s
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	d = Fn993(m, f, f+8)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto f
	}
	k = 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto h
	}
	n = 0
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(n)
	m.StepsLeft = b - 1
	w = Fn4987(m, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = j - u
	goto g
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = v
	goto i
}
func Fn1035(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, e, o, p, q, r, h, s, f, i, d, t, j, u, k int32
	var l, v, n, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 16 {
		goto b
	}
	f = c
	i = g
c:
	if i <= 15 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	e = Fn993(m, c+4, c+12)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(e))) = -4294966785
	m.StepsLeft = b - 1
	q = Fn4987(m, 8589984)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
		h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		s = *(*int32)(unsafe.Add(a, uint32(h)+12))
		f = h
		i = s
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	d = Fn993(m, f+4, f+12)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto f
	}
	k = 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l != 0 {
		goto h
	}
	n = 0
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(n)
	m.StepsLeft = b - 1
	w = Fn4987(m, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = j - u
	goto g
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = v
	goto i
}
func Fn1047(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, g, r, s, t, u, v, d, A, e, f, h, i, w int32
	var j, k, l, n, B, C, x, y, o, z, D int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = c + p
	g = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	r = g - 32
	if int32(1)<<(uint(r)%32)&201388801 != 0 {
		goto e
	}
	s = 0
f:
	t = 0
	if s|(base.B2i32(g == t)|base.B2i32(g == 9)) == t {
		goto g
	}
	v = 1
	m.StepsLeft = a - 1
	d = Fn4986(m, v, c+v)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
i:
	e = 9213360
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	h = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	if d == f {
		goto l
	}
	if uint32(h) < uint32(i) {
		goto m
	}
	w = i
n:
	j = d
	k = f
	l = w
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto p
	}
	n = 1
	B = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[20]))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[20]))))
	if x == y {
		j = j + n
		k = k + n
		l = l - n
		goto o
	}
	o = x - y
b:
	if o == 0 {
		z = e
		goto c
	}
	e = e + 12
	goto j
e:
	s = base.B2i32(uint32(r) <= 27)
	goto f
g:
	u = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = q + u
	c = c + u
	goto d
a:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, d, p, c)
	goto i
q:
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return z
c:
	goto q
k:
	z = 0
	goto c
l:
	o = 0
	goto b
m:
	w = h
	goto n
p:
	o = h - i
	goto b
}
func Fn1071(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, d, e, f, g, q, h, i, j, r, k, s int32
	var t, u int32
	var v, w int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn1069(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4364(m, c, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0-24))))
	if p != 1 {
		goto b
	}
	d = 20
	e = *(*int32)(unsafe.Add(a, uint32(l0-d)))
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c-24))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c-d))) = e
	switch e - f {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	i = 16
	w = *(*int64)(unsafe.Add(a, uint32(l0-i)))
	*(*int64)(unsafe.Add(a, uint32(c-i))) = w
	j = 4
	r = *(*int32)(unsafe.Add(a, uint32(l0-j)))
	*(*int32)(unsafe.Add(a, uint32(c-j))) = r
	k = 8
	s = *(*int32)(unsafe.Add(a, uint32(l0-k)))
	m.StepsLeft = b - 1
	t = Fn4987(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-k))) = t
	goto b
c:
	h = 16
	v = *(*int64)(unsafe.Add(a, uint32(l0-h)))
	*(*int64)(unsafe.Add(a, uint32(c-h))) = v
	m.StepsLeft = b
	return c
e:
	g = 16
	q = *(*int32)(unsafe.Add(a, uint32(l0-g)))
	*(*int32)(unsafe.Add(a, uint32(c-g))) = q
	m.StepsLeft = b
	return c
}
func Fn1154(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, c, g, s, h, t, d, u, v, i, j, w, k, l, n int32
	var o, x, e, y, p, q, z, A, B, C int32
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	g = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != g {
		goto c
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn689(m, d, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto b
	}
	k = d
	l = 9
	n = i
	o = 4
e:
	m.StepsLeft = a - 1
	Fn672(m, l, n, 0, o, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	y = *(*int32)(unsafe.Add(b, uint32(e)+12))
	p = *(*int32)(unsafe.Add(b, _consts[21]))
	if p != 0 {
		goto g
	}
	q = 9192484
h:
	m.StepsLeft = a - 1
	z = Fn1033(m, e+16, y, c+12, q)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1155(m, l1, z, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
c:
	h = 1
	m.StepsLeft = a - 1
	Fn671(m, h, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		k = f
		l = g
		n = f
		o = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	e = v
	goto b
g:
	q = p
	goto h
}
func Fn1158(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, e, k, l, n, o, p, q, r, s, d, t int32
	var f int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	if i == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn710(m, h, e, 8454009, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto d
	}
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	e = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.StepsLeft = c - 1
	q = Fn1159(m, n, o, p, 0)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
	f = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	f = 776
	goto g
}
func Fn1160(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, r, h, s, c, t, u, i, j, v, k, l, n, o, w int32
	var d, p, q, x, y, z, e, A int32
	f = 0
	g = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != g {
		goto d
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn689(m, c, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto b
	}
	k = 9
	l = c
	n = i
	o = 4
f:
	m.StepsLeft = a - 1
	Fn672(m, k, n, 0, o, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
b:
	p = 16
	q = l0 + p
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	y = Fn1159(m, q, d+p, x, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(q)))
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = A + 1
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	goto c
d:
	h = 1
	m.StepsLeft = a - 1
	Fn671(m, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = g
		l = f
		n = f
		o = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	d = u
	goto b
}
func Fn1162(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, e, k, l, n, o, p, q, d, r int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn710(m, g, e, 8632732, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto d
	}
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	e = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1163(m, n, o)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn1169(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, j, k, l, e, n, o, p, f, g, h, q, r, s int32
	var t, u, v, w, x, y int32
	_ = u
	i = m.G0
	d = 16
	c = i - d
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	n = Fn710(m, j, e, 8633190, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	g = f - 8
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+212))
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = l0 + d
	goto d
a:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn1133(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	u = Fn718(m, l1, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn1170(m, w-24, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1171(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, e, k, l, n, o, p, q, d, r int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn710(m, g, e, 8632732, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto d
	}
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	e = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1172(m, n, o)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn1178(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, o, p, q, r, s, d int32
	var t int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b+e))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if i == 8 {
		goto b
	}
	f = 0
c:
	m.StepsLeft = c - 1
	k = Fn710(m, h, f, 8510179, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto d
	}
e:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	f = l0 + e
	goto c
a:
	m.StepsLeft = c
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn1179(m, n, o, p, q)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn1186(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, o, c, f, p, g, q, d, r, s, h, t, u, i, j, k int32
	var l, v, w, n, x, y, z int32
	e = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	f = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != f {
		goto c
	}
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 4 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	t = Fn696(m, d, c+12, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	i = d
	j = 9
	k = h
e:
	l = 0
	m.StepsLeft = a - 1
	Fn672(m, j, k, l, l, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	n = Fn1066(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1185(m, c+16, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	goto f
c:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = e
		j = f
		k = e
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
	goto b
}
func Fn1195(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, o, e, p, f, g, q, h, i, j, k, r, s, t int32
	var u, v, w, x, y, l, z int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	d = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != d {
		goto c
	}
	g = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 7 {
		goto d
	}
	h = 6
	i = 9
	j = g
	k = 1
e:
	m.StepsLeft = a - 1
	Fn672(m, i, k, 0, h, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	t = *(*int32)(unsafe.Add(b, _consts[25]))
	m.StepsLeft = a - 1
	u = Fn718(m, l1, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w - 24
	m.StepsLeft = a - 1
	x = Fn1196(m, c+12, s)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn4470(m, l, 8425527, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		f = 0
		h = f
		i = d
		j = 0
		k = f
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn1250(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e, d, l, n, o, p, c, h, q, r, s, f, i, t, j int32
	var u, v, w, k, x int32
	_ = q
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = *(*int32)(unsafe.Add(a, uint32(g-24)))
	d = l0 + 72
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g-28)))
	o = *(*int32)(unsafe.Add(a, _consts[26]))
	p = *(*int32)(unsafe.Add(a, _consts[22]))
	c = n
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(c == p)|base.B2i32(c == o) == 0 {
		goto c
	}
d:
	m.StepsLeft = b - 1
	q = Fn718(m, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	f = s - 8
	m.StepsLeft = b - 1
	i = Fn972(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	base.MemoryCopy(m, i, e, int32(224))
	j = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if j != 0 {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if k != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		c = h
		goto b
	}
	goto d
e:
	m.StepsLeft = b - 1
	u = Fn4987(m, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = u
	goto f
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = k
	goto h
}
func Fn1303(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, y, z, j, k, f, g, A, B, l, n, o, p int32
	var c, h, C, d, D, E, F, G, q, i, H, r, s, t, e, I int32
	var J, K, L, N, O, P int32
	_ = O
	u = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[28]))
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if w != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	if base.B2i32(z != 0) == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[30]))
	if j != 0 {
		goto i
	}
	k = 12716208
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	if f == 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto l
	}
m:
	k = f + 32
	goto j
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	K = Fn1364(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto n
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if base.B2i32(K != -1)&(N^1) != 0 {
		goto b
	}
	O = 12623552
	P = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = P | 2
	goto b
d:
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	if e == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if I&64 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[33])) = t
	goto d
h:
	x = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[28])) = x
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	t = y
	goto e
f:
	*(*int32)(unsafe.Add(a, _consts[28])) = n
	o = *(*int32)(unsafe.Add(a, _consts[35]))
	if o == -1 {
		goto o
	}
	r = o
p:
	s = r
q:
	t = s
	goto e
i:
	l = j
r:
	n = l
	goto f
s:
	B = *(*int32)(unsafe.Add(a, uint32(g)+104))
	l = B
	goto r
k:
	n = 0
	goto f
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 1 {
		goto s
	}
	goto m
o:
	p = 12716208
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == 0 {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto v
	}
w:
	p = c + 32
	goto t
x:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if F != 149 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if G != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	if q != 0 {
		i = q
		goto g
	}
c:
	i = d
g:
	H = *(*int32)(unsafe.Add(a, uint32(i)+20))
	r = H
	goto p
u:
	s = 0
	goto q
v:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C != 1 {
		goto x
	}
	goto w
y:
	D = *(*int32)(unsafe.Add(a, uint32(h)+68))
	i = D
	goto g
n:
	m.StepsLeft = b
	return
}
func Fn1331(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, i, a, j, k, l, e, f, g, n, o, p, q, r, h int32
	d = 0
	i = m.G0
	a = i - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 112
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 28
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 24
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 20
	m.StepsLeft = c - 1
	k = Fn709(m, j, 8509533, a)
	b = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto b
	}
c:
	m.G0 = a + 32
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	e = *(*int32)(unsafe.Add(b, uint32(a)+24))
	if e < 0 {
		goto d
	}
	g = e
e:
	n = *(*int32)(unsafe.Add(b, uint32(a)+28))
	o = *(*int32)(unsafe.Add(b, uint32(a)+20))
	m.StepsLeft = c - 1
	p = Fn1323(m, n, g, o)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	goto c
d:
	f = 0
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = f
	g = f
	goto e
f:
	m.StepsLeft = c - 1
	Fn10345(m, 8508911, 8, 8473424, 0)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 2
	goto g
}
func Fn1345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u int32
	m.StepsLeft = a - 1
	d = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if f&64 == 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	Fn725(m, l1, 8553823, 4, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn721(m, l1, 8548588, 4, i&15)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn721(m, l1, 8446207, 5, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn721(m, l1, 8511524, 5, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn721(m, l1, 8532286, 10, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn721(m, l1, 8532263, 11, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn721(m, l1, 8587093, 11, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return l1
	}
a:
	m.StepsLeft = a
	return 0
b:
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = g + 1
	goto c
}
func Fn1371(m *base.Module) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, f, o, p, q, d, r, s int32
	var g, t, h, e float64
	var i, j, k, l, u, v int64
	_ = r
	n = m.G0
	b = n - 16
	m.G0 = b
	g = *(*float64)(unsafe.Add(a, _consts[36]))
	if base.F64_ne(g, float64(0)) != 0 {
		e = g
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[37]))
	if f == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	o = m.T0[f].(func(*base.Module, int32) int32)(m, 12624144)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == -1 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, _consts[36]))
	e = t
a:
	m.G0 = b + 16
	m.StepsLeft = c
	return e
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	q = m.G0
	d = q - 16
	m.G0 = d
	if b != 0 {
		goto d
	}
e:
	m.G0 = d + 16
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	h = base.F64_add(base.F64_div(base.F64_convert_i64_s(u), float64(1e+06)), base.F64_convert_i64_s(v))
	*(*float64)(unsafe.Add(a, _consts[36])) = h
	e = h
	goto a
c:
	m.StepsLeft = c
	return float64(0)
d:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = c - 1
	r = Fn10427(m, 0, 1000, d+8)
	a = m.M
	c = m.StepsLeft
	j = *(*int64)(unsafe.Add(a, uint32(d)+8))
	k = 1000000000
	l = base.I64_div_u_s(j, k)
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	s = base.I32_div_u_s(base.I32_wrap_i64(j-l*k), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(s)
	goto e
}
func Fn1409(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, g, h, i, r, d, s, j, k, t, u, l, n, o int32
	var p, v, w, e, x int32
	q = m.G0
	c = q - 16
	m.G0 = c
	f = -1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto c
	}
	if g == 0 {
		e = f
		goto a
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 4 {
		goto d
	}
	k = 1
	m.StepsLeft = a - 1
	t = Fn696(m, d, c+12, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 0 {
		goto e
	}
	l = k
	n = 9
	o = d
f:
	p = 0
	m.StepsLeft = a - 1
	Fn672(m, n, l, p, p, o)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
g:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn1390(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto g
e:
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = w
	goto a
c:
	h = 1
	i = 0
	m.StepsLeft = a - 1
	Fn671(m, i, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		l = i
		n = h
		o = 0
		goto f
	}
b:
	m.StepsLeft = a
	return
d:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	e = j
	goto a
}
func Fn1476(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, E, s, F, j, G, t, H, k, I, u, J, v, w, x, y int32
	var z, A, K, l, B, C, h, f, i int32
	var L, n, d, N, o, e, O, P, Q, g, R, p, c float64
	var D, q int64
	r = 0
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if E != 2 {
		goto e
	}
	j = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if G == 5 {
		goto f
	}
	t = 1
	m.StepsLeft = a - 1
	n = Fn699(m, j, t)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if base.F64_ne(n, n) != 0 {
		v = j
		w = t
		goto g
	}
	d = n
h:
	k = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if I == 5 {
		goto i
	}
	u = 2
	m.StepsLeft = a - 1
	o = Fn699(m, k, u)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if base.F64_eq(o, o) != 0 {
		e = o
		goto c
	}
	v = k
	w = u
g:
	x = 20
	y = v
	z = w
	A = 9
j:
	m.StepsLeft = a - 1
	Fn672(m, A, z, 0, x, y)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	if base.F64_eq(e, e)&base.F64_eq(d, d) == 0 {
		goto k
	}
	D = base.I64_reinterpret_f64(e)
	l = base.I32_wrap_i64(int64(uint64(D) >> 32))
	B = base.I32_wrap_i64(D)
	if l-1072693248|B == 0 {
		goto l
	}
	C = int32(uint32(l)>>30) & 2
	q = base.I64_reinterpret_f64(d)
	h = C | base.I32_wrap_i64(int64(uint64(q)>>63))
	f = base.I32_wrap_i64(int64(uint64(q)>>32)) & 2147483647
	if f|base.I32_wrap_i64(q) == 0 {
		goto m
	}
	i = l & 2147483647
	if i|B == 0 {
		goto n
	}
	if i == 2146435072 {
		goto o
	}
	if base.B2i32(f != 2146435072)&base.B2i32(uint32(f) <= uint32(i+67108864)) == 0 {
		goto p
	}
	if C != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	Q = Fn10506(m, base.F64_abs(base.F64_div(d, e)))
	b = m.M
	a = m.StepsLeft
	g = Q
s:
	switch h - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
		p = g
	}
d:
	c = p
a:
	*(*float64)(unsafe.Add(b, uint32(l1))) = c
	m.StepsLeft = a
	return
e:
	s = 2
	m.StepsLeft = a - 1
	Fn671(m, s, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		x = 0
		y = r
		z = r
		A = 1
		goto j
	}
b:
	m.StepsLeft = a
	return
f:
	L = *(*float64)(unsafe.Add(b, uint32(j)))
	d = L
	goto h
i:
	N = *(*float64)(unsafe.Add(b, uint32(k)))
	e = N
	goto c
k:
	c = base.F64_add(d, e)
	goto a
l:
	m.StepsLeft = a - 1
	O = Fn10506(m, d)
	b = m.M
	a = m.StepsLeft
	c = O
	goto a
m:
	switch h - 2 {
	case 0:
		goto w
	case 1:
	default:
		p = d
		goto d
	}
	c = float64(-3.141592653589793)
	goto a
w:
	c = float64(3.141592653589793)
	goto a
n:
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
x:
	R = *(*float64)(unsafe.Add(b, uint32(h<<3)+uint32(_consts[38])))
	p = R
	goto d
o:
	if f != 2146435072 {
		goto x
	}
	P = *(*float64)(unsafe.Add(b, uint32(h<<3)+uint32(_consts[39])))
	c = P
	goto a
p:
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
q:
	if uint32(f+67108864) < uint32(i) {
		g = float64(0)
		goto s
	}
	goto r
v:
	c = base.F64_add(base.F64_add(g, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
u:
	c = base.F64_sub(float64(3.141592653589793), base.F64_add(g, float64(-1.2246467991473532e-16)))
	goto a
t:
	c = base.F64_neg(g)
	goto a
}
func Fn1508(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, an, E, ao, l, ap, F, aq, n, ar, G, as, H, I, J, K int32
	var L, N, at, O, o, P, Q, R, S, p, h, T, U, V, q, i int32
	var W, X, r, Y, Z, j int32
	var au, s, c, av, t, e, aa, ab, f float64
	var g, u, d, ac, ad, ae, af, v, ag, ah, ai, w, x, y, aj, ak int64
	var z, A, k, B, al, C, am int64
	D = 0
	an = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if an != 2 {
		goto f
	}
	l = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ap == 5 {
		goto g
	}
	F = 1
	m.StepsLeft = a - 1
	s = Fn699(m, l, F)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if base.F64_ne(s, s) != 0 {
		H = l
		I = F
		goto h
	}
	c = s
i:
	n = l0 - -64
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if ar == 5 {
		goto j
	}
	G = 2
	m.StepsLeft = a - 1
	t = Fn699(m, n, G)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if base.F64_eq(t, t) != 0 {
		e = t
		goto c
	}
	H = n
	I = G
h:
	J = 20
	K = H
	L = I
	N = 9
k:
	m.StepsLeft = a - 1
	Fn672(m, N, L, 0, J, K)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	g = base.I64_reinterpret_f64(e)
	u = g << 1
	if base.B2i32(u == 0)|base.F64_ne(e, e) == 0 {
		goto l
	}
m:
	aa = base.F64_mul(c, e)
	f = base.F64_div(aa, aa)
a:
	*(*float64)(unsafe.Add(b, uint32(l1))) = f
	m.StepsLeft = a
	return
f:
	E = 2
	m.StepsLeft = a - 1
	Fn671(m, E, E)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		J = 0
		K = D
		L = D
		N = 1
		goto k
	}
b:
	m.StepsLeft = a
	return
g:
	au = *(*float64)(unsafe.Add(b, uint32(l)))
	c = au
	goto i
j:
	av = *(*float64)(unsafe.Add(b, uint32(n)))
	e = av
	goto c
n:
	ac = d << 1
	if uint64(ac) <= uint64(u) {
		goto o
	}
	P = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if o == 0 {
		goto p
	}
	h = o
	v = d&4503599627370495 | 4503599627370496
q:
	if P == 0 {
		goto r
	}
	i = P
	w = g&4503599627370495 | 4503599627370496
s:
	if i < h {
		goto t
	}
	z = v
	r = h
u:
	A = z - w
	if A < 0 {
		k = z
		goto d
	}
	if A != 0 {
		k = A
		goto d
	}
	f = base.F64_mul(c, float64(0))
	goto a
l:
	d = base.I64_reinterpret_f64(c)
	O = 2047
	o = base.I32_wrap_i64(int64(uint64(d)>>52)) & O
	if o != O {
		goto n
	}
	goto m
o:
	if ac == u {
		goto v
	}
	ab = c
w:
	f = ab
	goto a
v:
	ab = base.F64_mul(c, float64(0))
	goto w
p:
	Q = 0
	ad = d << 12
	if 0 <= ad {
		goto x
	}
	p = Q
y:
	h = p
	v = d << (uint(base.I64_extend_i32_u(1-p)) % 64)
	goto q
x:
	ae = ad
	R = Q
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = R - 1
	af = ae << 1
	if 0 <= af {
		ae = af
		R = S
		goto z
	}
	p = S
	goto y
r:
	T = 0
	ag = g << 12
	if 0 <= ag {
		goto A
	}
	q = T
B:
	i = q
	w = g << (uint(base.I64_extend_i32_u(1-q)) % 64)
	goto s
A:
	ah = ag
	U = T
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = U - 1
	ai = ah << 1
	if 0 <= ai {
		ah = ai
		U = V
		goto C
	}
	q = V
	goto B
t:
	x = v
	W = h
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = x - w
	if y < 0 {
		aj = x
		goto e
	}
	if y != 0 {
		aj = y
		goto e
	}
	f = base.F64_mul(c, float64(0))
	goto a
E:
	z = ak
	r = i
	goto u
e:
	ak = aj << 1
	X = W - 1
	if i < X {
		x = ak
		W = X
		goto D
	}
	goto E
d:
	if uint64(k) <= 4503599627370495 {
		goto F
	}
	C = k
	j = r
G:
	if 0 < j {
		goto H
	}
	am = int64(uint64(C) >> (uint(base.I64_extend_i32_u(1-j)) % 64))
I:
	f = base.F64_reinterpret_i64(d&int64(-9223372036854775807-1) | am)
	goto a
F:
	B = k
	Y = r
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = Y - 1
	al = B << 1
	if uint64(B) < 2251799813685248 {
		B = al
		Y = Z
		goto J
	}
	C = al
	j = Z
	goto G
H:
	am = C - 4503599627370496 | base.I64_extend_i32_u(j)<<52
	goto I
}
func Fn1509(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, t, h, u, c, v, i, w, d, x, j, y, k, l, n, o int32
	var p, q, z int32
	var A, e, r, B, f, s float64
	g = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 2 {
		goto c
	}
	c = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 5 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	e = Fn699(m, c, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if base.F64_ne(e, e) != 0 {
		k = c
		l = i
		goto e
	}
	r = e
f:
	d = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if x == 5 {
		goto g
	}
	j = 2
	m.StepsLeft = a - 1
	f = Fn699(m, d, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if base.F64_eq(f, f) != 0 {
		s = f
		goto b
	}
	k = d
	l = j
e:
	n = 20
	o = k
	p = l
	q = 9
h:
	m.StepsLeft = a - 1
	Fn672(m, q, p, 0, n, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(b, uint32(l1))) = base.F64_div(r, s)
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn671(m, h, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		n = 0
		o = g
		p = g
		q = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	A = *(*float64)(unsafe.Add(b, uint32(c)))
	r = A
	goto f
g:
	B = *(*float64)(unsafe.Add(b, uint32(d)))
	s = B
	goto b
}
func Fn1510(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, t, h, u, c, v, i, w, d, x, j, y, k, l, n, o int32
	var p, q, z int32
	var A, e, r, B, f, s, C float64
	g = 0
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 2 {
		goto c
	}
	c = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 5 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	e = Fn699(m, c, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if base.F64_ne(e, e) != 0 {
		k = c
		l = i
		goto e
	}
	r = e
f:
	d = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if x == 5 {
		goto g
	}
	j = 2
	m.StepsLeft = a - 1
	f = Fn699(m, d, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if base.F64_eq(f, f) != 0 {
		s = f
		goto b
	}
	k = d
	l = j
e:
	n = 20
	o = k
	p = l
	q = 9
h:
	m.StepsLeft = a - 1
	Fn672(m, q, p, 0, n, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	m.StepsLeft = a - 1
	C = Fn10526(m, r, s)
	b = m.M
	a = m.StepsLeft
	*(*float64)(unsafe.Add(b, uint32(l1))) = C
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn671(m, h, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		n = 0
		o = g
		p = g
		q = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	A = *(*float64)(unsafe.Add(b, uint32(c)))
	r = A
	goto f
g:
	B = *(*float64)(unsafe.Add(b, uint32(d)))
	s = B
	goto b
}
func Fn1514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var j, b, k, l, d, n, e, o, p, h, q, r, i, s, f, g int32
	j = m.G0
	b = j - 16
	m.G0 = b
	if l0 == l1 {
		f = l0
		goto a
	}
	m.StepsLeft = a - 1
	k = Fn1513(m, b+12, 4, 1)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		g = -1
		goto c
	}
	d = l1 - l0
	if d == -1 {
		goto e
	}
	e = d + 1
	if d&e == 0 {
		goto f
	}
	p = base.I32_rem_u_s(int32(-1), e)
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if uint32(h) <= uint32(-2-p) {
		i = h
		goto d
	}
	m.StepsLeft = a - 1
	q = Fn1513(m, b+12, 4, 1)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != -1 {
		goto g
	}
	g = -1
c:
	m.G0 = b + 16
	m.StepsLeft = a
	return g
a:
	*(*int32)(unsafe.Add(c, uint32(l2))) = f
	g = 0
	goto c
b:
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(c, uint32(b)+12))
	f = n
	goto a
d:
	s = base.I32_rem_u_s(i, e)
	f = s + l0
	goto a
f:
	o = *(*int32)(unsafe.Add(c, uint32(b)+12))
	i = o
	goto d
}
func Fn1524(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, d, e, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, f, y, z int32
	_, _, _ = k, q, y
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	e = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10397548
	m.StepsLeft = b - 1
	k = Fn4551(m, e, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	q = Fn4551(m, p, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d-4)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(d-8)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, s, t)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	y = Fn506(m, f, 8592613, f)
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
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn1565(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, u, f, v, c, w, x, g, h, y, i, d, z, A, j, k int32
	var B, l, n, o, p, q, r, C, s, t, D, E int32
	e = 0
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != 2 {
		goto c
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto d
	}
	g = 1
	m.StepsLeft = a - 1
	h = Fn689(m, c, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		l = c
		n = g
		goto e
	}
	i = h
f:
	d = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if z == 6 {
		goto g
	}
	j = 2
	m.StepsLeft = a - 1
	k = Fn689(m, d, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		s = k
		goto b
	}
	l = d
	n = j
e:
	o = 4
	p = l
	q = n
	r = 9
h:
	m.StepsLeft = a - 1
	Fn672(m, r, q, 0, o, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	t = 16
	D = *(*int32)(unsafe.Add(b, _consts[40]))
	if D == 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	E = Fn10589(m, i+t, s+t)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
	m.StepsLeft = a
	return
c:
	f = 2
	m.StepsLeft = a - 1
	Fn671(m, f, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		o = 0
		p = e
		q = e
		r = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	i = x
	goto f
g:
	A = *(*int32)(unsafe.Add(b, uint32(d)))
	s = A
	goto b
i:
	*(*int32)(unsafe.Add(b, _consts[40])) = 29503808
	goto j
}
func Fn1597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, c, d, h, l, n, f, e, i, o, p, q, j, g int32
	k = m.G0
	c = k - 256
	m.G0 = c
	if l3-l1 == 1 {
		d = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = l0 + d
			if uint32(l2) <= uint32(h) {
				g = d
				break
			}
			l = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
			n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
			if l4 == base.B2i32(l != n) {
				g = d
				break
			}
			d = d + 1
			continue
			break
		}
	} else {
		base.MemoryFill(m, c, int32(0), int32(256))
		f = l1
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l3) <= uint32(f) {
				break
			}
			q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
			j = 1
			*(*uint8)(unsafe.Add(b, uint32(c+q))) = uint8(j)
			f = f + j
			continue
			break
		}
		e = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = l0 + e
			if uint32(l2) <= uint32(i) {
				g = e
				break
			}
			o = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
			p = int32(*(*uint8)(unsafe.Add(b, uint32(c+o))))
			if p != l4 {
				g = e
				break
			}
			e = e + 1
			continue
			break
		}
	}
	m.G0 = c + 256
	m.StepsLeft = a
	return g
}
func Fn1622(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, q, g, r, c, s, t, h, i, u, j, k, l, n, v int32
	var d, w, o, p, x, y int32
	e = 0
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != f {
		goto c
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn689(m, c, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	j = c
	k = 9
	l = h
	n = 4
e:
	m.StepsLeft = a - 1
	Fn672(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	w = *(*int32)(unsafe.Add(b, uint32(d)+12))
	switch w {
	case 0:
		o = 8585702
		goto f
	case 1:
		goto g
	default:
	}
	o = 8600418
f:
	p = 0
	m.StepsLeft = a - 1
	Fn10345(m, p, 8192, o, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = y
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	d = t
	goto b
}
func Fn1640(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, q, g, r, c, s, t, h, i, u, j, k, l, n, v int32
	var d, w, x, o, y, z, p int32
	e = 0
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != f {
		goto c
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 6 {
		goto d
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn689(m, c, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto b
	}
	j = c
	k = 9
	l = h
	n = 4
e:
	m.StepsLeft = a - 1
	Fn672(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	w = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if w == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	o = Fn1641(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = o
	z = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if z&64 != 0 {
		goto g
	}
	p = 262
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = p
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	d = t
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	x = *(*int32)(unsafe.Add(b, _consts[17]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	m.StepsLeft = a
	return
g:
	p = 6
	goto h
}
func Fn1667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	f := m.M
	var g, a, l, d, i, b, j, k, e, n, h int32
	g = *(*int32)(unsafe.Add(f, uint32(l0)+12))
	a = l0 + g + 16
	if l3 == 1 {
		if l1 == 0 {
			h = g
		} else {
			l = int32(*(*uint8)(unsafe.Add(f, uint32(l2))))
			base.MemoryFill(m, a, l, l1)
			h = g
		}
	} else {
		if uint32(l3) < uint32(l1) {
			d = l3
		} else {
			d = l1
		}
		if d != 0 {
			base.MemoryCopy(m, a, l2, d)
		} else {
		}
		i = l1 + a
		b = d + a
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			if uint32(b) < uint32(i) {
				j = b - a
				k = i - b
				if j < k {
					e = j
				} else {
					e = k
				}
				if e != 0 {
					base.MemoryCopy(m, b, a, e)
				} else {
				}
				b = b + e
				continue
			}
			break
			break
		}
		n = *(*int32)(unsafe.Add(f, uint32(l0)+12))
		h = n
	}
	*(*int32)(unsafe.Add(f, uint32(l0)+12)) = l1 + h
	m.StepsLeft = c
	return
}
func Fn1686(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, d, n, e, o, f, g, p, h, i, j, k, q, r, s int32
	var t, u, v int32
	var w int64
	l = m.G0
	c = l - 16
	m.G0 = c
	d = 1
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != d {
		goto b
	}
	g = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p == 7 {
		goto c
	}
	h = 6
	i = 9
	j = g
	k = 1
d:
	m.StepsLeft = a - 1
	Fn672(m, i, k, 0, h, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	t = Fn4533(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	w = *(*int64)(unsafe.Add(b, uint32(r-16)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = w
	m.StepsLeft = a - 1
	Fn1800(m, c+8, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
b:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		f = 0
		h = f
		i = d
		j = 0
		k = f
		goto d
	}
a:
	m.StepsLeft = a
	return
}
func Fn1726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, o, h, p, c, e, q, r, i, s, d, f, j, t, u int32
	var v, w, x, k, y, z, A, l, B int32
	g = 0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn4671(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = h
	e = h
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	i = Fn4671(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = i
	f = i
g:
	j = 16
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	v = Fn1555(m, e+j, t, f+j, u, l2)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if w&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return v
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = g
	e = o
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = g
	f = r
	goto g
}
func Fn1844(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, g, h, t, i, j, d, u, v, k, l, w, n, o, p int32
	var e, x, y, q, r, c int32
	m.StepsLeft = b - 1
	f = Fn4702(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		m.StepsLeft = b
		return 0
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 10 {
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
		i = h + 8
		j = t
	} else {
		i = l1
		j = g
	}
	if base.B2i32(j != 8)|base.B2i32(f != 1) != 0 {
		c = f
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(i)))
		u = *(*int32)(unsafe.Add(a, uint32(d)+16))
		v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+19)))
		if v&16 == 0 {
			c = 1
		} else {
			k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
			if k == 10 {
				l = *(*int32)(unsafe.Add(a, uint32(l0)))
				w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
				n = l + 8
				o = w
			} else {
				n = l0
				o = k
			}
			p = -1
			if o != 8 {
				c = p
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(n)))
				x = *(*int32)(unsafe.Add(a, uint32(e)+16))
				y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+19)))
				if y&16 == 0 {
					c = p
				} else {
					if uint32(e) < uint32(d) {
						q = -1
					} else {
						q = 1
					}
					if e != d {
						r = q
					} else {
						r = 0
					}
					c = r
				}
			}
		}
	}
	m.StepsLeft = b
	return c
}
func Fn1847(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, d, e int32
	var q, r int64
	_ = i
	f = m.G0
	b = f - 48
	m.G0 = b
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[41])) = 2
	*(*int32)(unsafe.Add(a, _consts[42])) = b
	*(*int32)(unsafe.Add(a, _consts[43])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	m.StepsLeft = c - 1
	i = Fn3203(m, 12711528, 12711576)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k == 4 {
		goto b
	}
	m.StepsLeft = c - 1
	n = Fn4660(m, b, 0)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = n
c:
	m.G0 = b + 48
	e = 0
	m.StepsLeft = c
	return base.B2i32(e < d) - base.B2i32(d < e)
a:
	m.StepsLeft = c
	return 0
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = l
	goto c
}
func Fn1887(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, e, b, k, f, l, n, o, g, h, i int32
	var d int64
	j = *(*int32)(unsafe.Add(a, _consts[44]))
	if j == 0 {
		goto a
	}
b:
	m.StepsLeft = c - 1
	b = Fn4970(m, 4112)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	l = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int32)(unsafe.Add(a, _consts[44]))
	if n != 0 {
		i = b
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = b
	g = b
	h = 1
e:
	*(*int32)(unsafe.Add(a, _consts[45])) = h
	i = g
d:
	m.StepsLeft = c
	return i
f:
	o = *(*int32)(unsafe.Add(a, _consts[46]))
	g = o
	h = e + 1
	goto e
a:
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	if e != 0 {
		goto f
	}
	goto b
c:
	m.StepsLeft = c
	return 0
}
func Fn1916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, g, t, F, G, k, l, H, u, n, v, h, i, I, w, J int32
	var K, x, o, y, p, c, L, d, N, e, O, P, Q, R, z, S int32
	var q, r, T, A, B, j, U, V, C, W, s, X, D, Y, f int32
	_ = F
	E = m.G0
	g = E - 16
	m.G0 = g
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto g
	}
	k = t
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l+(H|k)<<2)))
	if u == -1 {
		goto b
	}
	n = u + l
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if v == l2 {
		p = n
		goto c
	}
	h = n
	i = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(I != k) != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if w != J {
		goto d
	}
	m.StepsLeft = b - 1
	K = Fn10583(m, i+16, l2+16, w)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		p = h
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x == -1 {
		goto b
	}
	o = x + l
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != l2 {
		h = o
		i = y
		goto i
	}
	p = o
c:
	c = p
j:
	if c == 0 {
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if L != 12 {
		j = c
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N != 0 {
		j = d
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if O&64 != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+184))
	z = *(*int32)(unsafe.Add(a, uint32(R+(d-e-32)>>2)))
	if z != 0 {
		r = z
		goto m
	}
	m.StepsLeft = b - 1
	S = Fn4370(m, e, d)
	a = m.M
	b = m.StepsLeft
	q = S
n:
	if q == 0 {
		goto o
	}
	r = q
m:
	T = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if T&33554431 != 0 {
		A = r
		goto p
	}
o:
	A = 0
p:
	if A != 0 {
		goto q
	}
	B = -1
r:
	f = B
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
g:
	m.StepsLeft = b - 1
	F = Fn4485(m, l2)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = G
	goto h
b:
	c = 0
	goto j
k:
	f = -1
	goto a
e:
	m.StepsLeft = b - 1
	U = Fn4536(m, l0, l2, j)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if U == 0 {
		goto s
	}
	s = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if X == s {
		f = s
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
	f = s
	goto a
l:
	m.StepsLeft = b - 1
	P = Fn4382(m, e, d)
	a = m.M
	b = m.StepsLeft
	q = P
	goto n
q:
	B = 0
	goto r
f:
	m.StepsLeft = b
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = l3
	C = 0
	m.StepsLeft = b - 1
	Fn10345(m, C, 2, 8449761, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	f = C
	goto a
}
func Fn1923(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, q, r, h, i, j, s, k, l, n, o, t, c int32
	var u, p, v int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto c
	}
	if e == 0 {
		c = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch r - 2 {
	case 0:
		goto d
	case 1:
		c = 1
		goto a
	default:
	}
	h = 1
	i = l0 + 48
	m.StepsLeft = a - 1
	j = Fn693(m, i, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if j != 2 {
		goto e
	}
	k = i
	l = 9
	n = 2
	o = h
f:
	m.StepsLeft = a - 1
	Fn672(m, l, o, 0, n, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	u = *(*int32)(unsafe.Add(b, _consts[48]))
	if c != 0 {
		goto g
	}
	p = 12
h:
	v = *(*int32)(unsafe.Add(b, uint32(u+p)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	m.StepsLeft = a
	return
e:
	c = base.B2i32(j != 0)
	goto a
d:
	c = 0
	goto a
c:
	f = 1
	g = 0
	m.StepsLeft = a - 1
	Fn671(m, g, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		k = g
		l = f
		n = d
		o = 0
		goto f
	}
b:
	m.StepsLeft = a
	return
g:
	p = 144
	goto h
}
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, k, l, g, n, c, f, o, p, q, h, i, r, s, t int32
	var j, u int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	m.StepsLeft = b - 1
	e = Fn4501(m, l0, 8440508, 16)
	a = m.M
	b = m.StepsLeft
	if e == d {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k == 6 {
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn4671(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	c = g
	f = g
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	p = Fn4978(m, o+1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	i = h + 1
	if i != 0 {
		goto e
	}
f:
	if c == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	c = d
	f = l
	goto d
b:
	m.StepsLeft = b
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, r, f+16, i)
	goto f
}
func Fn1994(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 {
	case 0:
		a = l0
		goto b
	case 1, 3, 4, 5, 7:
		goto a
	case 2:
		goto c
	case 6:
		goto g
	case 8:
		goto d
	default:
	}
	switch l0 - 27 {
	case 0:
		goto h
	case 1:
		goto d
	case 2, 3, 4, 5:
		goto a
	case 6:
		goto e
	default:
	}
	switch l0 - 41 {
	case 0:
		goto e
	case 1, 2:
		goto a
	case 3:
		goto i
	default:
	}
	switch l0 - 48 {
	case 0:
		goto j
	case 1, 2, 3:
		goto a
	case 4:
		goto f
	default:
	}
	if l0 == 20 {
		goto k
	}
	if l0 == 58 {
		goto f
	}
	if l0 == 63 {
		goto c
	}
	if l0 != 73 {
		goto a
	}
	return 6
b:
	return a
a:
	a = 1
	goto b
f:
	return 11
g:
	return 10
e:
	return 9
c:
	return 8
h:
	return 7
i:
	return 5
k:
	return 4
d:
	return 3
j:
	return 2
}
func Fn2022(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var z, i, A, B, C, c, j, e, n, o, p, f, d, D, q, r int32
	var k, l, s, t, E, F, u, g, v, h, w, G, x, H, y int32
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if z != 7 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	B = *(*int32)(unsafe.Add(a, uint32(i)+16))
	C = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c = B
	j = C
	e = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto d
	}
	n = 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+n))))
	if o != n {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d = *(*int32)(unsafe.Add(a, _consts[49]))
	if f != d {
		goto f
	}
	x = p
g:
	H = *(*int32)(unsafe.Add(a, uint32(x-8)))
	y = int32(int64(e) | int64(int32(1)<<(uint(H-1)%32)))
h:
	c = c + (A<<1&8 ^ 24)
	j = j - 1
	e = y
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return e
e:
	if o == 0 {
		y = e
		goto h
	}
	goto a
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if D&1 != 0 {
		goto i
	}
	u = f
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == d)
	if g == d {
		h = v
		goto b
	}
	if g != 0 {
		u = g
		goto j
	}
	h = v
b:
	w = h
k:
	if w == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	x = G
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto l
	}
	r = q + 1
	k = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = r - 1
	s = 0
	t = base.B2i32(l != s)
	if l == s {
		h = t
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+288))
	F = *(*int32)(unsafe.Add(a, uint32(E+k)))
	if F != d {
		r = l
		k = k + 4
		goto m
	}
	h = t
	goto b
l:
	w = 0
	goto k
}
func Fn2040(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, j, k, l, d, f, n, g, o, p, h, q, i, r, s int32
	var t, u int32
	e = l0 - 12
	c = *(*int32)(unsafe.Add(b, uint32(e)))
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+8))
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	d = k
	f = l
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if n != 0 {
		goto e
	}
f:
	d = d + (j<<1&8 ^ 24)
	f = f - 1
	goto d
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	if h != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(b, uint32(e)))
	if i != 0 {
		goto i
	}
c:
	m.StepsLeft = a - 1
	Fn4360(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn2005(m, g-56)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int64)(unsafe.Add(b, uint32(g-16))) = -4294967296
		p = 0
		*(*uint8)(unsafe.Add(b, uint32(g-24))) = uint8(p)
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn1995(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn4563(m, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn4930(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bF, bG, g, bH, t, bI, h, i, bJ, u, v, V, W, X, w int32
	var Y, Z, aa, ab, ac, x, d, bK, ad, bL, ae, bM, af, bN, ag, bO int32
	var ah, bP, ai, bQ, aj, bR, ak, bS, al, bT, am, bU, an, bV, ao, bW int32
	var ap, bX, aq, bY, ar, bZ, y, as, at, au, p, q, av, z, j, aw int32
	var ax, ay, az, c, aA, aB, aC, b0, aD, b1, aE, b2, aF, b3, aG, b4 int32
	var aH, b5, aI, b6, aJ, b7, aK, b8, aL, b9, aM, ca, aN, cb, aO, cc int32
	var aP, cd, aQ, ce, aR, aS, cf, r, A, aT, aU, s, B, n, C, D int32
	var aV, aW, aX, E, aY, aZ, a0, F, a1, a2, cg, G, a3, a4, a5, a6 int32
	var H, I, a7, k, a8, a9, ch, ba, ci, bb, cj, bc, ck, J, bd, be int32
	var bf, o, K, bg, cl, bh, bi, L, bj, bk, bl, N, bm, bn, cm, O int32
	var bo, bp, bq, br, P, Q, bs, l, bt, bu, cn, bv, co, bw, cp, bx int32
	var cq, R, by, bz, bA, S, T, bB, cr, cs, bC, bD, bE, U, ct, cu int32
	var cv, e int32
	f = -2
	if l0 == 0 {
		e = f
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bF == 0 {
		e = f
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bG == 0 {
		e = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		e = f
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(l1 == 0)|base.B2i32(bH != l0) != 0 {
		e = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(t-16212) < 4294967264 {
		e = f
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bI != 0 {
		goto g
	}
	if t != 16190 {
		goto h
	}
i:
	h = 1
	i = 0
	if l2 == h {
		goto j
	}
	if l1 != 0 {
		goto k
	}
	bE = 1
l:
	U = bE
c:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if U != ct {
		e = -3
		goto a
	}
h:
	m.StepsLeft = b - 1
	cu = Fn2094(m, l0, l1+l2, l2)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto m
	}
	if cu != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 1
	e = 0
a:
	m.StepsLeft = b
	return e
g:
	if t == 16190 {
		goto i
	}
	e = f
	goto a
j:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = h + bJ
	if 65520 < uint32(u) {
		goto o
	}
	v = u
p:
	V = v + i
	W = V << 16
	if 65520 < uint32(V) {
		goto q
	}
	X = W
r:
	U = X | v
	goto c
o:
	v = u - 65521
	goto p
q:
	X = W + 983040
	goto r
k:
	if 16 <= uint32(l2) {
		goto s
	}
	if l2 == 0 {
		o = h
		K = i
		goto d
	}
	aW = l2 & 3
	if aW == 0 {
		goto t
	}
	aX = l2
	E = l1
	aY = h
	aZ = i
	a0 = aW
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	a1 = E + F
	a2 = aX - F
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	G = aY + cg
	a3 = G + aZ
	a4 = a0 - F
	if a4 != 0 {
		aX = a2
		E = a1
		aY = G
		aZ = a3
		a0 = a4
		goto u
	}
	a5 = a2
	a6 = a1
	H = G
	I = a3
v:
	if uint32(l2) < 4 {
		o = H
		K = I
		goto d
	}
	a7 = a5
	k = a6
	a8 = H
	a9 = I
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ba = a8 + ch
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	bb = ba + ci
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	bc = bb + cj
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	J = bc + ck
	bd = J + (bc + (bb + (ba + a9)))
	be = 4
	bf = a7 - be
	if bf != 0 {
		a7 = bf
		k = k + be
		a8 = J
		a9 = bd
		goto w
	}
	o = J
	K = bd
d:
	bg = 65521
	cl = base.I32_rem_u_s(K, bg)
	if 65520 < uint32(o) {
		goto x
	}
	bh = o
y:
	U = cl<<16 | bh
	goto c
e:
	bE = bD<<16 | bC
	goto l
b:
	bB = 65521
	cr = base.I32_rem_u_s(T, bB)
	cs = base.I32_rem_u_s(S, bB)
	bC = cs
	bD = cr
	goto e
f:
	if uint32(n) < 4 {
		S = P
		T = Q
		goto b
	}
	bs = bq
	l = br
	bt = P
	bu = Q
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bv = bt + cn
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	bw = bv + co
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	bx = bw + cp
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	R = bx + cq
	by = R + (bx + (bw + (bv + bu)))
	bz = 4
	bA = bs - bz
	if bA != 0 {
		bs = bA
		l = l + bz
		bt = R
		bu = by
		goto z
	}
	S = R
	T = by
	goto b
A:
	bi = n
	L = B
	bj = C
	bk = D
	bl = aV
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 1
	bm = L + N
	bn = bi - N
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	O = bj + cm
	bo = O + bk
	bp = bl - N
	if bp != 0 {
		bi = bn
		L = bm
		bj = O
		bk = bo
		bl = bp
		goto B
	}
	bq = bn
	br = bm
	P = O
	Q = bo
	goto f
s:
	if 5552 <= uint32(l2) {
		goto C
	}
	aw = l1
	ax = l2
	ay = h
	az = i
D:
	c = aw
	aA = ax
	aB = ay
	aC = az
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aD = aB + b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	aE = aD + b1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aF = aE + b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	aG = aF + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aH = aG + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aI = aH + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	aJ = aI + b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	aK = aJ + b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	aL = aK + b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	aM = aL + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	aN = aM + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aO = aN + cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	aP = aO + cc
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aQ = aP + cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aR = aQ + ce
	aS = 15
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c+aS))))
	r = aR + cf
	A = aD + aC + aE + aF + aG + aH + aI + aJ + aK + aL + aM + aN + aO + aP + aQ + aR + r
	aT = 16
	aU = c + aT
	s = aA - aT
	if uint32(aS) < uint32(s) {
		c = aU
		aA = s
		aB = r
		aC = A
		goto E
	}
	if s == 0 {
		S = r
		T = A
		goto b
	}
	B = aU
	n = s
	C = r
	D = A
F:
	aV = n & 3
	if aV != 0 {
		goto A
	}
	bq = n
	br = B
	P = C
	Q = D
	goto f
C:
	w = l1
	Y = l2
	Z = h
	aa = i
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = Z
	ac = aa
	x = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = w + x
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ad = ab + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ae = ad + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	af = ae + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	ag = af + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ah = ag + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	ai = ah + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aj = ai + bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	ak = aj + bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	al = ak + bS
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	am = al + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	an = am + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	ao = an + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	ap = ao + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	aq = ap + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	ar = aq + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	y = ar + bZ
	as = ad + ac + ae + af + ag + ah + ai + aj + ak + al + am + an + ao + ap + aq + ar + y
	at = x + 16
	if at != 5552 {
		ab = y
		ac = as
		x = at
		goto H
	}
	au = 65521
	p = base.I32_rem_u_s(as, au)
	q = base.I32_rem_u_s(y, au)
	av = 5552
	z = w + av
	j = Y - av
	if 5551 < uint32(j) {
		w = z
		Y = j
		Z = q
		aa = p
		goto G
	}
	if j == 0 {
		bC = q
		bD = p
		goto e
	}
	if uint32(j) < 16 {
		B = z
		n = j
		C = q
		D = p
		goto F
	}
	aw = z
	ax = j
	ay = q
	az = p
	goto D
t:
	a5 = l2
	a6 = l1
	H = h
	I = i
	goto v
x:
	bh = o - bg
	goto y
m:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16210
	m.StepsLeft = b
	return -4
}
func Fn2124(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, j, k, c, d, l, n, o, h, e, f, i, p, q int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if g != 0 {
		j = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		k = *(*int32)(unsafe.Add(b, uint32(l0)))
		c = g + j<<2
		d = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if d != 0 {
				l = *(*int32)(unsafe.Add(b, uint32(c)))
				m.StepsLeft = a - 1
				Fn10608(m, l)
				b = m.M
				a = m.StepsLeft
				c = c + 4
				d = d - 1
				continue
			}
			break
			break
		}
		n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		m.StepsLeft = a - 1
		Fn10608(m, n)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 0
	} else {
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if o != 0 {
		h = 0
		e = h
		f = h
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
			p = *(*int32)(unsafe.Add(b, uint32(l0)))
			if uint32(p) <= uint32(f) {
				break
			}
			q = *(*int32)(unsafe.Add(b, uint32(e+i)))
			m.StepsLeft = a - 1
			Fn10608(m, q)
			b = m.M
			a = m.StepsLeft
			e = e + 4
			f = f + 1
			continue
			break
		}
		m.StepsLeft = a - 1
		Fn10608(m, i)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn2138(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, l, g, n, f, o, p, c, d, q, h, r, i int32
	j = m.G0
	e = j - 4112
	m.G0 = e
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn2134(m, l0+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	f = e + 15
	m.StepsLeft = a - 1
	o = Fn3159(m, g, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto d
	}
	i = 2
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
b:
	m.G0 = e + 4112
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	c = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(c+h))) = uint8(r)
	i = 262
	goto e
f:
	base.MemoryCopy(m, h, f, c)
	goto g
}
func Fn2159(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, B, C, q, h, d, r, D, E, i, j, F, s, k int32
	var t, e, f, G, u, H, I, v, l, w, n, o, J, g, K, L int32
	var N, O, x, P, y, Q, R, S, p int32
	_ = D
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	B = Fn709(m, A, 8627875, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != -1 {
		goto f
	}
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	q = *(*int32)(unsafe.Add(a, _consts[50]))
	if q != 0 {
		goto h
	}
	h = 12712460
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		goto j
	}
	i = r
k:
	j = *(*int32)(unsafe.Add(a, uint32(h)+16))
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = *(*int32)(unsafe.Add(a, uint32(j+(F|i)<<2)))
	if s == -1 {
		goto b
	}
	k = s + j
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if t == d {
		n = k
		goto c
	}
	e = k
	f = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(G != i) != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != H {
		goto d
	}
	m.StepsLeft = b - 1
	I = Fn10583(m, f+16, d+16, u)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		n = e
		goto c
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto b
	}
	l = v + j
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w != d {
		e = l
		f = w
		goto l
	}
	n = l
c:
	o = n
m:
	if o != 0 {
		goto n
	}
	g = 0
o:
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	L = Fn3154(m, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto p
	}
	y = 3
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q != 9406028 {
		p = y
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn78(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = y
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	goto g
h:
	h = q
	goto i
j:
	m.StepsLeft = b - 1
	D = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = E
	goto k
b:
	o = 0
	goto m
n:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	g = J
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 16
	x = 2
	m.StepsLeft = b - 1
	Fn3057(m, g, 0, 8, x, 1, 46, 8682304, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = x
	goto e
}
func Fn2187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, f, k, l, n, o, p, q, r, e, s, t, u, v int32
	var w, g, d, x, h, y, z, A int32
	var B int64
	_, _, _ = n, q, u
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if i != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, _consts[52]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.I64_extend_i32_u(j+l2) <= B {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn1352(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	n = Fn3139(m, l, 0, 2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	q = Fn3130(m, p, l1, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	u = Fn3139(m, e, t, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	g = w
d:
	m.StepsLeft = b - 1
	d = Fn3126(m, g, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 1
	if uint32(d+h) <= uint32(h) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A + d
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
c:
	g = e
	goto d
e:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	z = y | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(z)
	m.StepsLeft = b
	return d
}
func Fn2244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, o, i, j, c, p, q, r, s, k, l, t, e, n int32
	var u, v, d int32
	if uint32(l2) <= uint32(l1) {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if f != 63 {
		goto d
	}
	i = l1 + 1
	j = 0
	m.StepsLeft = a - 1
	c = Fn2257(m, l0, i, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		d = j
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(q)+56)) = i
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(r)+60)) = c
	if uint32(l2) <= uint32(c) {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if s != 35 {
		goto e
	}
	k = c + 1
	m.StepsLeft = a - 1
	l = Fn2257(m, l0, k, l2)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l == 0 {
		d = j
		goto b
	}
	e = l
	n = k
f:
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(u)+64)) = n
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(v)+68)) = e
	d = e
b:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return l2
d:
	if f != 35 {
		d = l1
		goto b
	}
	g = l1 + 1
	m.StepsLeft = a - 1
	h = Fn2257(m, l0, g, l2)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h != 0 {
		e = h
		n = g
		goto f
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return c
}
func Fn2252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	if uint32(l2) <= uint32(l1) {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch d - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto c
	default:
	case 4:
		goto d
	}
	m.StepsLeft = a - 1
	Fn2248(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn2248(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l1 + 1
d:
	m.StepsLeft = a - 1
	e = Fn2239(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
}
func Fn2257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e := m.M
	var b, f, c, g, d int32
	b = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(b) {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	switch f - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto c
	default:
		d = b
	case 14, 30:
		goto d
	}
e:
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return l2
d:
	b = b + 1
	goto a
c:
	m.StepsLeft = a - 1
	c = Fn2258(m, l0, b, l2)
	e = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto f
	}
	if c != 0 {
		b = c
		goto a
	}
	d = 0
	goto e
f:
	m.StepsLeft = a
	return 0
}
func Fn2258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g int32
	if uint32(l2) <= uint32(l1) {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch d - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto c
	default:
	case 4:
		goto d
	}
	m.StepsLeft = a - 1
	Fn2248(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn2248(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	c = m.ExcPending
	if c == 0 {
		goto e
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l1 + 1
d:
	m.StepsLeft = a - 1
	e = Fn2239(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
}
func Fn2275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, s, t, u, v, w, e, p, x, y, z, j, g, A, h int32
	var B, f, C, k, D, q, r, l, n, o, E, F, c int32
	i = 0
	if base.B2i32(l0 == i)|base.B2i32(base.B2i32(l1 == i) == base.B2i32(l2 != i)) != 0 {
		c = 2
		goto a
	}
	d = 0
	s = *(*int32)(unsafe.Add(b, _consts[53]))
	if s == d {
		e = d
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[54]))
	if t == 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(b, _consts[55]))
	if u == 0 {
		e = d
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[56]))
	if v == 0 {
		e = d
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[57]))
	e = base.B2i32(w != 0)
b:
	if e != 1 {
		c = 10
		goto a
	}
	if uint32(l1) < uint32(l2) {
		goto d
	}
	p = 0
e:
	if p == 0 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if z == 91 {
		goto g
	}
	f = 0
	C = m.G0
	k = C - 16
	m.G0 = k
	if base.B2i32(l1 == f)|base.B2i32(l2 == f) == f {
		goto h
	}
	q = f
i:
	m.G0 = k + 16
	if q != 0 {
		goto j
	}
	r = 3
k:
	l = l1
	n = l2
	o = r
c:
	m.StepsLeft = a - 1
	E = Fn2266(m, l0, o, l, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto l
	}
	c = E
a:
	m.StepsLeft = a
	return c
d:
	p = l1
	goto e
f:
	m.StepsLeft = a - 1
	x = Fn2266(m, l0, 3, l1, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = a
		return x
	}
l:
	m.StepsLeft = a
	return 0
g:
	j = 1
	if l2-l1 < 2 {
		c = j
		goto a
	}
	g = l2 - 1
	A = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if A != 93 {
		c = j
		goto a
	}
	h = l1 + 1
	if uint32(g) <= uint32(h) {
		c = j
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if B|32 == 118 {
		l = h
		n = g
		o = 2
		goto c
	}
	l = h
	n = g
	o = 1
	goto c
h:
	m.StepsLeft = a - 1
	D = Fn2235(m, k+12, l1, l2)
	b = m.M
	a = m.StepsLeft
	q = base.B2i32(D == 0)
	goto i
j:
	r = f
	goto k
}
func Fn2293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, h, l, n, i, j, o, p, q, c, f, r, s, d, e, t int32
	var u, v, g int32
	_ = u
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if k == 1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = i + 16
	o = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	p = Fn2275(m, l0, j, j+o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
e:
	f = 12710952
	switch c {
	case 0:
		g = c
		goto c
	case 1:
		goto f
	default:
	}
	switch c - 14 {
	case 0:
		goto g
	case 1:
		d = f
		e = 8409466
		goto b
	default:
	}
	m.StepsLeft = a - 1
	r = Fn2281(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		g = -1
		goto c
	}
	d = 12710928
	e = 8404794
b:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	u = Fn506(m, t, e, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = -1
c:
	m.StepsLeft = a
	return g
d:
	h = 0
	m.StepsLeft = a - 1
	l = Fn2275(m, l0, h, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = l
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	d = f
	e = 8591132
	goto b
g:
	d = f
	e = 8482303
	goto b
}
func Fn2319(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, q, c, g, r, h, s, d, t, u, i, j, v, k, l, n int32
	var o, w, e, x, p, y int32
	f = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	g = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != g {
		goto c
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn689(m, d, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto b
	}
	k = 9
	l = d
	n = i
	o = 4
e:
	m.StepsLeft = a - 1
	Fn672(m, k, n, 0, o, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	x = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if x&64 != 0 {
		goto g
	}
	p = 262
h:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = p
	m.StepsLeft = a - 1
	Fn2320(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
c:
	h = 1
	m.StepsLeft = a - 1
	Fn671(m, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = g
		l = f
		n = f
		o = 0
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	e = u
	goto b
g:
	p = 6
	goto h
}
func Fn2353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, e, c, f, g, n, h, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	d = Fn2345(m, j)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		goto e
	}
	c = e
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f == l2 {
		goto f
	}
	if uint32(f) < uint32(l2) {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
h:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	goto j
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	goto h
}
func Fn2418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a, k, l, d, e, r, c, g, h, n, o, p, q, s, i, j int32
	var t, u, f int32
	a = l3
	if uint32(a) <= 127 {
		goto d
	}
	if 194727 < uint32(a) {
		c = 65535
		goto a
	}
	if uint32(a) <= 65517 {
		goto e
	}
	if uint32(a) < 131210 {
		c = 65535
		goto a
	}
	if uint32(a) < 172369 {
		goto f
	}
	if uint32(a) < 194708 {
		c = 65535
		goto a
	}
	if a == 194727 {
		c = 65535
		goto a
	}
	d = 12256704
	e = -389416
b:
	r = int32(*(*uint16)(unsafe.Add(b, uint32(e+(d+a<<1)))))
	c = r
a:
	g = c & 65535
	if g == 65535 {
		f = 255
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(l2) < uint32(h+2) {
		f = 254
		goto c
	}
	n = 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = h + n
	o = 65535
	p = 157
	q = base.I32_div_u_s(g&o, p)
	s = q - 127
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(s)
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = i + n
	j = g - q*p
	if uint32(j&o) <= 62 {
		goto g
	}
	u = j + 98
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(u)
h:
	f = 2
c:
	return base.I32_extend8_s(f)
d:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = k + l
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(a)
	f = l
	goto c
e:
	if uint32(a-167) < 939 {
		goto i
	}
	if uint32(a) < 8211 {
		c = 65535
		goto a
	}
	if uint32(a) < 40882 {
		goto j
	}
	if uint32(a) <= 64011 {
		c = 65535
		goto a
	}
	d = 12171360
	e = -128024
	goto b
i:
	d = 12104128
	e = -334
	goto b
j:
	d = 12106016
	e = -16422
	goto b
f:
	d = 12174384
	e = -262420
	goto b
g:
	t = j | 64
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(t)
	goto h
}
func Fn2548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var k, d, l, n, e, b, h, i, j, o, f, p, q, g int32
	k = m.G0
	d = k - 16384
	m.G0 = d
	l = *(*int32)(unsafe.Add(c, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	e = n
	b = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(e) < uint32(l) {
		goto e
	}
	if b == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, d, b>>2, l2)
	c = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = p
b:
	m.G0 = d + 16384
	m.StepsLeft = a
	return g
e:
	h = *(*int32)(unsafe.Add(c, uint32(e)))
	if h == 2097151 {
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b+d))) = h
	i = b + 4
	if b < 16380 {
		goto g
	}
	m.StepsLeft = a - 1
	j = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, d, int32(uint32(i)>>2), l2)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if j != 0 {
		g = j
		goto b
	}
	f = 0
c:
	e = e + 8
	b = f
	goto d
g:
	f = i
	goto c
a:
	m.StepsLeft = a
	return 0
f:
	g = 0
	goto b
}
func Fn2551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, f, d, k, g, h, c, l, n, i, o int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(j) <= uint32(e+l3<<3) {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 3
	h = l3 + (k-d)>>(uint(g)%32) + 1024
	m.StepsLeft = b - 1
	c = Fn2323(m, d, h<<(uint(g)%32))
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + h<<3
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - d + c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	goto b
c:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b
	return
e:
	if f != 0 {
		goto g
	}
	i = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + i<<3
	goto f
g:
	i = (f - d) >> 3
	goto h
}
func Fn2574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, o, e, p, q, k, l, n, f, g, h, r, s, i int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(-2-l3) < uint32(c) {
		goto a
	}
	j = l3 + c + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if uint32(o) < uint32(j) {
		goto b
	}
	k = c
	l = d
c:
	n = k + l
	f = l3
	g = l2
	h = n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto e
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+n))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + l3
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	e = Fn2360(m, l1, d, j)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = q
	l = e
	goto c
f:
	m.StepsLeft = b
	return
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(s)
	i = 1
	f = f - i
	g = g + i
	h = h + i
	goto d
}
func Fn2610(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var j, f, k, h, l, n, g, c, o, d, e, p, q, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if base.B2i32(j != 7)|base.B2i32(f != 1) == 0 {
		goto d
	}
	if f == 0 {
		goto a
	}
	g = f
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g - 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = c + o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) <= uint32(c) {
		i = d
		goto f
	}
	e = d - 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if p != 47 {
		d = e
		goto e
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	i = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i - c
a:
	m.StepsLeft = b
	return
c:
	g = 1
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if uint32(k) < 3 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 25 < uint32((l&223-65)&255) {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if n != 58 {
		g = 1
		goto b
	}
	goto a
	goto a
}
func Fn2619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aO, h, c, ac, d, t, aP, u, aQ, aR, v, w, x, aS, ad, y int32
	var ae, aT, s, i, af, e, z, aU, A, aV, aW, B, C, D, aX, ag int32
	var ah, ai, aj, aY, j, E, k, ak, f, F, aZ, G, a0, a1, H, I int32
	var J, a2, al, am, an, ao, a3, l, n, ap, g, K, a4, L, a5, a6 int32
	var N, O, P, a7, aq, ar, as, at, a8, a9, ba int32
	var o, Q, bb, au, av, R, bc, aw, S, ax, ay, p, T, bd, az, aA int64
	var U, be, aB, V, aC, aD, q, W, bf, aE, aF, X, bg, aG, Y, aH int64
	var aI, r, Z, bh, aJ, aK, aa, bi, aL, ab, aM, aN int64
	aO = m.G0
	h = 128
	c = aO - h
	m.G0 = c
	o = base.I64_extend_i32_u(int32(uint32(l0) >> 24))
	if base.B2i32(o == 0) == 0 {
		goto h
	}
	aP = 48
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aP)
	y = 1
i:
	ae = c + y
	aT = 46
	*(*uint8)(unsafe.Add(b, uint32(ae))) = uint8(aT)
	p = base.I64_extend_i32_u(int32(uint32(l0)>>16) & 255)
	s = ae + 1
	i = 127 - y
	if base.B2i32(p == 0) == 0 {
		goto j
	}
	if i != 0 {
		goto k
	}
	ai = 0
l:
	aj = ai + s
	aY = 46
	*(*uint8)(unsafe.Add(b, uint32(aj))) = uint8(aY)
	q = base.I64_extend_i32_u(int32(uint32(l0)>>8) & 255)
	j = aj + 1
	E = c + 128
	k = E - j
	if base.B2i32(q == 0) == 0 {
		goto m
	}
	if k != 0 {
		goto n
	}
	an = 0
o:
	ao = an + j
	a3 = 46
	*(*uint8)(unsafe.Add(b, uint32(ao))) = uint8(a3)
	r = base.I64_extend_i32_u(l0 & 255)
	l = ao + 1
	n = E - l
	if base.B2i32(r == 0) == 0 {
		goto p
	}
	if n != 0 {
		goto q
	}
	as = 0
r:
	at = as + l
	a8 = 0
	*(*uint8)(unsafe.Add(b, uint32(at))) = uint8(a8)
	m.StepsLeft = a - 1
	a9 = Fn2649(m, c, at-c, l1)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto s
	}
	m.G0 = E
	m.StepsLeft = a
	return a9
a:
	if o < 0 {
		goto t
	}
u:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(c+u))) = uint8(aR)
	if uint32(h) < uint32(d) {
		goto v
	}
	v = d
w:
	S = aw
	w = ac - v
	x = c + v - 1
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == 0 {
		y = u
		goto i
	}
	ax = 10
	ay = base.I64_div_u_s(S, ax)
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(S-ay*ax))+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(aS)
	ad = 1
	S = ay
	w = w + ad
	x = x - ad
	goto x
y:
	au = o >> 63
	av = o ^ au - au
	if uint32(d) <= uint32(h) {
		goto z
	}
	R = av
	t = h
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == t {
		goto B
	}
	bc = base.I64_div_u_s(R, int64(10))
	R = bc
	t = t + 1
	goto A
h:
	ac = base.I32_wrap_i64(int64(uint64(o) >> 63))
	Q = o
	d = ac
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q == 0 {
		goto y
	}
	bb = base.I64_div_s(Q, int64(10))
	Q = bb
	d = d + 1
	goto C
z:
	aw = av
	u = d
	goto a
B:
	aw = R
	u = h
	goto a
t:
	aQ = 45
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aQ)
	goto u
v:
	v = h
	goto w
b:
	ai = ah
	goto l
c:
	if p < 0 {
		goto D
	}
E:
	aW = 0
	*(*uint8)(unsafe.Add(b, uint32(s+A))) = uint8(aW)
	if uint32(i) < uint32(e) {
		goto F
	}
	B = e
G:
	V = aB
	C = af - B
	D = s + B - 1
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C == 0 {
		ah = A
		goto b
	}
	aC = 10
	aD = base.I64_div_u_s(V, aC)
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(V-aD*aC))+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(aX)
	ag = 1
	V = aD
	C = C + ag
	D = D - ag
	goto H
k:
	aU = 48
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(aU)
	ah = 1
	goto b
I:
	az = p >> 63
	aA = p ^ az - az
	if uint32(e) <= uint32(i) {
		goto J
	}
	U = aA
	z = i
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == z {
		goto L
	}
	be = base.I64_div_u_s(U, int64(10))
	U = be
	z = z + 1
	goto K
j:
	af = base.I32_wrap_i64(int64(uint64(p) >> 63))
	T = p
	e = af
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T == 0 {
		goto I
	}
	bd = base.I64_div_s(T, int64(10))
	T = bd
	e = e + 1
	goto M
J:
	aB = aA
	A = e
	goto c
L:
	aB = U
	A = i
	goto c
D:
	aV = 45
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(aV)
	goto E
F:
	B = i
	goto G
d:
	an = am
	goto o
e:
	if q < 0 {
		goto N
	}
O:
	a1 = 0
	*(*uint8)(unsafe.Add(b, uint32(j+G))) = uint8(a1)
	if uint32(k) < uint32(f) {
		goto P
	}
	H = f
Q:
	Y = aG
	I = ak - H
	J = j + H - 1
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I == 0 {
		am = G
		goto d
	}
	aH = 10
	aI = base.I64_div_u_s(Y, aH)
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(Y-aI*aH))+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(b, uint32(J))) = uint8(a2)
	al = 1
	Y = aI
	I = I + al
	J = J - al
	goto R
n:
	aZ = 48
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(aZ)
	am = 1
	goto d
S:
	aE = q >> 63
	aF = q ^ aE - aE
	if uint32(f) <= uint32(k) {
		goto T
	}
	X = aF
	F = k
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == F {
		goto V
	}
	bg = base.I64_div_u_s(X, int64(10))
	X = bg
	F = F + 1
	goto U
m:
	ak = base.I32_wrap_i64(int64(uint64(q) >> 63))
	W = q
	f = ak
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W == 0 {
		goto S
	}
	bf = base.I64_div_s(W, int64(10))
	W = bf
	f = f + 1
	goto W
T:
	aG = aF
	G = f
	goto e
V:
	aG = X
	G = k
	goto e
N:
	a0 = 45
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(a0)
	goto O
P:
	H = k
	goto Q
f:
	as = ar
	goto r
g:
	if r < 0 {
		goto X
	}
Y:
	a6 = 0
	*(*uint8)(unsafe.Add(b, uint32(l+L))) = uint8(a6)
	if uint32(n) < uint32(g) {
		goto Z
	}
	N = g
aa:
	ab = aL
	O = ap - N
	P = l + N - 1
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O == 0 {
		ar = L
		goto f
	}
	aM = 10
	aN = base.I64_div_u_s(ab, aM)
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(ab-aN*aM))+uint32(_consts[59]))))
	*(*uint8)(unsafe.Add(b, uint32(P))) = uint8(a7)
	aq = 1
	ab = aN
	O = O + aq
	P = P - aq
	goto ab
q:
	a4 = 48
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(a4)
	ar = 1
	goto f
ac:
	aJ = r >> 63
	aK = r ^ aJ - aJ
	if uint32(g) <= uint32(n) {
		goto ad
	}
	aa = aK
	K = n
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == K {
		goto af
	}
	bi = base.I64_div_u_s(aa, int64(10))
	aa = bi
	K = K + 1
	goto ae
p:
	ap = base.I32_wrap_i64(int64(uint64(r) >> 63))
	Z = r
	g = ap
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Z == 0 {
		goto ac
	}
	bh = base.I64_div_s(Z, int64(10))
	Z = bh
	g = g + 1
	goto ag
ad:
	aL = aK
	L = g
	goto g
af:
	aL = aa
	L = n
	goto g
X:
	a5 = 45
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(a5)
	goto Y
Z:
	N = n
	goto aa
s:
	m.StepsLeft = a
	return 0
}
func Fn2626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, d, e, n, f, o, g, p, q int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	j = Fn2599(m, l0, l0+l1, c+8, i, 12710560, l2, l3)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	g = 0
c:
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	Fn2570(m, c+8, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return g
	}
a:
	m.StepsLeft = b
	return 0
b:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	f = e + 16
	if d != 0 {
		goto d
	}
e:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(o)
	g = e
	goto c
d:
	base.MemoryCopy(m, f, l, d)
	goto e
}
func Fn2646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, f, g, h, d, i, q, j, r, c, s, k, l, n, t, u int32
	var e, v, o int32
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if p == 6 {
		goto c
	}
	d = 8762000
	i = 0
d:
	m.StepsLeft = a - 1
	Fn2586(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(j)
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if s != 0 {
		e = j
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+56)) = 0
	if d != 0 {
		goto e
	}
	k = c + 11
f:
	if d != 0 {
		goto g
	}
	l = 0
h:
	m.StepsLeft = a - 1
	n = Fn2594(m, l0, 0, k, l, 17, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 12710528 {
		e = n
		goto b
	}
	m.StepsLeft = a - 1
	Fn2587(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = n
b:
	m.G0 = c + 32
	if e != 0 {
		goto i
	}
	o = 0
j:
	m.StepsLeft = a
	return o
c:
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g != 0 {
		goto k
	}
	h = 8762000
l:
	d = h
	i = g
	goto d
k:
	h = f + 16
	goto l
a:
	m.StepsLeft = a
	return 0
e:
	k = d
	goto f
g:
	l = i
	goto h
i:
	m.StepsLeft = a - 1
	Fn2636(m, l2, 8519440)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = -1
	goto j
}
func Fn2652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, f, d, k, g, l, n, o, p, e, q, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b|j != 0 {
		goto b
	}
	i = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = i
	m.StepsLeft = c
	return 0
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 2 <= uint32(b) {
		goto d
	}
	if b == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	p = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[16])))
	e = p
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&64 != 0 {
		goto f
	}
	h = 262
g:
	i = h
	goto c
d:
	m.StepsLeft = c - 1
	d = Fn4981(m, b, 1, 24)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if b != 0 {
		goto i
	}
j:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(l)
	e = d
	goto a
h:
	m.StepsLeft = c
	return 0
i:
	base.MemoryCopy(m, g, f, b)
	goto j
e:
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	e = n
	goto a
f:
	h = 6
	goto g
}
func Fn2683(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, d, i, j, k, l, n, o, p, q, r, s, e, t int32
	var u, v, w, x, c, y int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(h-4)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	l = Fn270(m, k, 4)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	r = Fn270(m, q, 3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto b
d:
	e = *(*int32)(unsafe.Add(a, _consts[61]))
	t = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	w = Fn270(m, e, 2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto b
f:
	m.StepsLeft = b - 1
	u = Fn270(m, e, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
	goto b
}
func Fn2728(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, n, c, e, o, g, h, p, f, i, q, r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	c = d + 32
	e = n << 4
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = 6
	p = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(h)+96)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if i&65280 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4358(m, d, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	g = 16
	c = c + g
	e = e - g
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	goto e
}
func Fn2778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, c, e, h, p, i, q, j, f, r, k, s, l, t, g int32
	var u, v, w, x, n int32
	_, _ = u, w
	d = 0
	o = m.G0
	c = o - 528
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if e != 0 {
		goto c
	}
	n = d
d:
	m.G0 = c + 528
	m.StepsLeft = a
	return n
c:
	h = l1 + 66
	m.StepsLeft = a - 1
	p = Fn10591(m, h, 8686483)
	b = m.M
	a = m.StepsLeft
	i = p + h
	q = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if q != 0 {
		goto e
	}
	j = 0
f:
	if j == 0 {
		g = d
		goto b
	}
	m.StepsLeft = a - 1
	f = Fn2774(m, e, c+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if base.B2i32(f == 226)|base.B2i32(f == 250) != 0 {
		g = d
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+100))
	if k != 0 {
		goto g
	}
	l = d
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 16
	m.StepsLeft = a - 1
	Fn3057(m, l0, l, 8, 2, 1, 60, 8454813, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = -1
b:
	m.StepsLeft = a - 1
	u = Fn3130(m, e, 8761719, 6)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn3120(m, e, 3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+44)) = 0
	n = g
	goto d
e:
	j = i
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	s = *(*int32)(unsafe.Add(b, uint32(k)+16))
	l = s
	goto h
}
func Fn2836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, e, g, h, l, i, n, o, p, f, q, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = e + 1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e+k))))
	if uint32((h-48)&255) < 10 {
		e = g
		goto c
	}
	if h != 36 {
		d = -1
		goto a
	}
	if g == 1 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn2837(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if i <= 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = p + f
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = q - f
	d = i - f
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn4474(m, 8390077, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		d = -2
		goto a
	}
b:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(c))) = 2147483647
	m.StepsLeft = a - 1
	Fn4474(m, 8603733, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = -2
	goto a
}
func Fn2897(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, p, f, q, g, h, i, r, j, k, l, n, s, c, t, u int32
	var d, v, o, w int32
	e = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != e {
		goto b
	}
	h = l0 + 48
	i = 9
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == i {
		goto c
	}
	j = 1
	k = i
	l = h
	n = 14
d:
	m.StepsLeft = a - 1
	Fn672(m, k, j, 0, n, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	c = Fn2898(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = v
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	if o&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return
b:
	f = 1
	m.StepsLeft = a - 1
	Fn671(m, f, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		g = 0
		j = g
		k = e
		l = 0
		n = g
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn678(m, 1, 8402572, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = w + 1
	goto g
}
func Fn2901(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, h, o, i, j, c, p, k, q, d, e, f, g, r, s, l int32
	var t, u, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 2 {
		goto c
	}
	j = l0 + 48
	c = 9
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p != c {
		goto d
	}
	k = l0 - -64
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if q == 7 {
		goto e
	}
	d = 2
	e = k
	f = c
	g = 6
b:
	m.StepsLeft = a - 1
	Fn672(m, f, d, 0, g, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	l = Fn2898(m, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	v = Fn2900(m, l, s)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto g
	}
h:
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn671(m, h, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		i = 0
		d = i
		e = 0
		f = 1
		g = i
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	d = 1
	e = j
	f = c
	g = 14
	goto b
f:
	m.StepsLeft = a - 1
	Fn678(m, 1, 8402572, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto h
}
func Fn2902(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, h, o, i, j, c, p, k, q, d, e, f, g, r, s, l int32
	var t, u, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 2 {
		goto c
	}
	j = l0 + 48
	c = 9
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if p != c {
		goto d
	}
	k = l0 - -64
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if q == 7 {
		goto e
	}
	d = 2
	e = k
	f = c
	g = 6
b:
	m.StepsLeft = a - 1
	Fn672(m, f, d, 0, g, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	l = Fn2898(m, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	v = Fn2903(m, l, s)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto g
	}
h:
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn671(m, h, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		i = 0
		d = i
		e = 0
		f = 1
		g = i
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	d = 1
	e = j
	f = c
	g = 14
	goto b
f:
	m.StepsLeft = a - 1
	Fn678(m, 1, 8402572, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto h
}
func Fn2905(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, i, f, j, k, l, n, e, o, g, p, q, r, s, t int32
	var h int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	f = i - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn708(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	if g == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4930(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4369(m, d)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2972(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, E, o, F, p, f, G, H, q, r, I, s, t, u, v, J int32
	var c, w, x, K, L, g, h, N, y, i, z, d, e, O, A, P int32
	var Q, B, j, C, k, l, D, R, S, T, U, V, W, X int32
	_, _ = K, W
	n = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != n {
		goto g
	}
	f = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto h
	}
	q = 1
	m.StepsLeft = b - 1
	r = Fn689(m, f, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if r != 0 {
		c = r
		goto c
	}
	s = f
	t = 9
	u = q
	v = 4
i:
	m.StepsLeft = b - 1
	Fn672(m, t, u, 0, v, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	w = *(*int32)(unsafe.Add(a, _consts[62]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == 0 {
		goto j
	}
	g = x
k:
	h = *(*int32)(unsafe.Add(a, uint32(w)+16))
	N = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(h+(N|g)<<2)))
	if y == -1 {
		goto d
	}
	i = y + h
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if z == c {
		k = i
		goto e
	}
	d = i
	e = z
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(O != g) != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A != P {
		goto f
	}
	m.StepsLeft = b - 1
	Q = Fn10583(m, e+16, c+16, A)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		k = d
		goto e
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == -1 {
		goto d
	}
	j = B + h
	C = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if C != c {
		d = j
		e = C
		goto l
	}
	k = j
e:
	l = k
m:
	if l == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(D)+36)))
	if R&1 == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[63]))
	if S != 0 {
		goto n
	}
a:
	m.StepsLeft = b
	return
g:
	o = 1
	m.StepsLeft = b - 1
	Fn671(m, o, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		p = 0
		s = p
		t = n
		u = 0
		v = p
		goto i
	}
b:
	m.StepsLeft = b
	return
h:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	c = H
	goto c
j:
	m.StepsLeft = b - 1
	K = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = L
	goto k
d:
	l = 0
	goto m
n:
	m.StepsLeft = b - 1
	T = Fn312(m, D, 16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	W = Fn4559(m, V, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2975(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, n, f, o, g, h, p, i, q, r, j, s, c, k, l int32
	var t int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(d-3) <= 4294967293 {
		goto d
	}
	f = l0 + 48
	if d == 1 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch o - 2 {
	case 0:
		goto b
	case 1:
		goto e
	default:
	}
	g = l0 - -64
	m.StepsLeft = a - 1
	h = Fn693(m, g, 2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	switch h {
	case 0:
		goto b
	default:
	case 2:
		c = h
		k = 9
		l = g
		goto c
	}
e:
	m.StepsLeft = a - 1
	i = Fn4448(m, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	r = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if r&64 != 0 {
		goto f
	}
	j = 262
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = j
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn672(m, k, c, 0, c, l)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, 2)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		c = 0
		k = e
		l = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4451(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
f:
	j = 6
	goto g
}
func Fn2985(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, H, u, I, d, J, v, w, K, x, e, y, L, N, i int32
	var j, k, l, O, c, n, z, P, Q, o, p, R, A, q, B, f int32
	var g, S, C, T, U, D, r, E, s, F, G int32
	_ = P
	h = 0
	t = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != t {
		goto g
	}
	d = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J != 6 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x != 0 {
		e = x
		goto b
	}
	c = 0
i:
	n = *(*int32)(unsafe.Add(a, _consts[64]))
	if n == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto k
	}
	o = z
l:
	p = *(*int32)(unsafe.Add(a, uint32(n)+16))
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	A = *(*int32)(unsafe.Add(a, uint32(p+(R|o)<<2)))
	if A == -1 {
		goto c
	}
	q = A + p
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B == c {
		s = q
		goto d
	}
	f = q
	g = B
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(S != o) != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != T {
		goto e
	}
	m.StepsLeft = b - 1
	U = Fn10583(m, g+16, c+16, C)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		s = f
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D == -1 {
		goto c
	}
	r = D + p
	E = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if E != c {
		f = r
		g = E
		goto m
	}
	s = r
d:
	F = s
n:
	if F != 0 {
		goto o
	}
	G = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn672(m, i, k, 0, l, j)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	m.StepsLeft = b
	return
g:
	u = 1
	m.StepsLeft = b - 1
	Fn671(m, u, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		i = t
		j = h
		k = h
		l = h
		goto a
	}
f:
	m.StepsLeft = b
	return
b:
	y = 16
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	N = Fn10596(m, e+y)
	a = m.M
	b = m.StepsLeft
	if L == N {
		c = e
		goto i
	}
	i = 9
	j = d
	k = 1
	l = y
	goto a
h:
	v = 1
	m.StepsLeft = b - 1
	w = Fn689(m, d, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if w != 0 {
		e = w
		goto b
	}
	i = 9
	j = d
	k = v
	l = 16
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	P = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = Q
	goto l
c:
	F = 0
	goto n
o:
	G = 3
	goto p
}
func Fn3021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, d, j, k, l, s, n, e, o, p, t, q, r int32
	var f int32
	g = -1
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch h - 114 {
	case 0:
		i = 1
		d = 0
		goto b
	case 1, 2, 3, 4:
		f = g
		goto c
	case 5:
		goto d
	case 6:
		goto e
	default:
	}
	switch h - 97 {
	case 0:
		goto f
	default:
		f = g
	case 2:
		goto g
	}
c:
	m.StepsLeft = a
	return f
b:
	if i != 0 {
		goto h
	}
	j = d | 268435456
i:
	k = 43
	m.StepsLeft = a - 1
	l = Fn10588(m, l0, k)
	b = m.M
	a = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if s == k {
		goto j
	}
	n = 0
k:
	if n != 0 {
		goto l
	}
	e = j
m:
	o = 110
	m.StepsLeft = a - 1
	p = Fn10588(m, l0, o)
	b = m.M
	a = m.StepsLeft
	t = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if t == o {
		goto n
	}
	q = 0
o:
	if q != 0 {
		goto p
	}
	r = e
q:
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	f = 0
	goto c
a:
	i = 0
	d = c
	goto b
g:
	c = 4096
	goto a
e:
	c = 20480
	goto a
f:
	c = 4097
	goto a
d:
	c = 36864
	goto a
h:
	j = 67108864
	goto i
j:
	n = l
	goto k
l:
	e = d | 335544320
	goto m
n:
	q = p
	goto o
p:
	r = e | 4
	goto q
}
func Fn3022(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, k, c, e, l, d, n, h, i, o, p, q, r, s, j, t int32
	var f int32
	_ = s
	g = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	m.StepsLeft = a - 1
	e = Fn10385(m, l0, 8480241, c+12, 8)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == -1 {
		f = g
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn3023(m, e, 8608576, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn10426(m, e)
	b = m.M
	a = m.StepsLeft
	j = 0
	m.StepsLeft = a - 1
	Fn10345(m, j, 2, 8507763, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = 12485824
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	o = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	p = Fn4988(m, i+16, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+96)) = p
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = 8
	f = d
	goto b
}
func Fn3035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, h, i, s, t, u, v, j, k, l, w, e, x, f, n int32
	var o, y, g, p, q, c int32
	r = m.G0
	d = r - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = -1
	m.StepsLeft = a - 1
	s = Fn903(m, l0, 0, d+12, 8)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == -1 {
		c = i
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn3030(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		c = i
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(h)))
	if j != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(h)+4))
	e = w
d:
	if l1 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	y = m.Wasi_snapshot_preview1.Fd_sync(m, e)
	b = m.M
	a = m.StepsLeft
	g = y & 65535
	if g != 0 {
		goto f
	}
	q = 0
g:
	c = q
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
c:
	k = *(*int32)(unsafe.Add(b, uint32(j)+56))
	if k < 0 {
		goto h
	}
	l = k
i:
	e = l
	goto d
h:
	*(*int32)(unsafe.Add(b, _consts[15])) = 8
	l = -1
	goto i
e:
	m.StepsLeft = a - 1
	x = m.Wasi_snapshot_preview1.Fd_datasync(m, e)
	b = m.M
	a = m.StepsLeft
	f = x & 65535
	if f != 0 {
		goto j
	}
	o = 0
k:
	c = o
	goto a
j:
	if f == 76 {
		goto l
	}
	n = f
m:
	*(*int32)(unsafe.Add(b, _consts[15])) = n
	o = -1
	goto k
l:
	n = 8
	goto m
f:
	if g == 76 {
		goto n
	}
	p = g
o:
	*(*int32)(unsafe.Add(b, _consts[15])) = p
	q = -1
	goto g
n:
	p = 28
	goto o
}
func Fn3098(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, e, r, f, g, s, t, c, u, v, w, x, h, i, j int32
	var k, l, n, o, y, p, z, A, B int32
	d = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != d {
		goto c
	}
	g = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[1]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn672(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3097(m, p, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3053(m, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	t = *(*int32)(unsafe.Add(b, _consts[65]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[66]))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == w {
		goto b
	}
	m.StepsLeft = a - 1
	Fn678(m, 1, 8565644, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
}
func Fn3198(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var g, h, c, e, k, d, l, n, o, p, i, f, q, j int32
	g = *(*int32)(unsafe.Add(a, _consts[35]))
	if g == -1 {
		goto c
	}
	j = g
d:
	m.StepsLeft = b
	return j
c:
	h = 12716208
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto g
	}
h:
	h = c + 32
	goto e
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if n == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if o != 149 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	if i != 0 {
		f = i
		goto b
	}
a:
	f = d
b:
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	j = q
	goto d
f:
	m.StepsLeft = b
	return 0
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k != 1 {
		goto i
	}
	goto h
j:
	l = *(*int32)(unsafe.Add(a, uint32(e)+68))
	f = l
	goto b
}
func Fn3226(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, d, o, f, p, q, g, r, e, h, i, j, s, k, t int32
	var l, u int32
	n = m.G0
	c = n - 32
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn3193(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) != 0 {
		e = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(p) < uint32(l1) {
		e = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = 20
	r = *(*int32)(unsafe.Add(a, uint32(q+l1*g-g)))
	e = r + 16
c:
	if e != 0 {
		goto d
	}
	h = 8762000
e:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if e != 0 {
		goto f
	}
	i = 8762000
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if e != 0 {
		goto h
	}
	j = 8762000
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8567035, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	l = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	h = 8702443
	goto e
f:
	i = e
	goto g
h:
	j = 8708048
	goto i
j:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, d, x, e, y, z, l, A, n, o, B, p, C, c, D int32
	var q, r, i, j, s, t, E, F, u, f, v, g, w int32
	h = l0 + 4
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = base.B2i32(uint32(h+k<<3) <= uint32(d))
	if uint32(h+k<<3) <= uint32(d) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if y&32 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	p = Fn3216(m, e, 388)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if p == 0 {
		goto a
	}
	c = p
d:
	if c != l1 {
		goto g
	}
h:
	d = d + 8
	goto e
i:
	m.StepsLeft = a
	return x
a:
	goto i
f:
	z = *(*int32)(unsafe.Add(b, _consts[67]))
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(int32(uint32(l-1)>>2)) < uint32(z) {
		goto j
	}
k:
	m.StepsLeft = a - 1
	o = Fn3209(m, e, 0, 128)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	if o != 0 {
		c = o
		goto d
	}
	goto a
j:
	A = *(*int32)(unsafe.Add(b, _consts[3]))
	n = *(*int32)(unsafe.Add(b, uint32(A+l)))
	if n != 0 {
		c = n
		goto d
	}
	goto k
c:
	m.StepsLeft = a
	return 0
g:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if D&1 != 0 {
		goto l
	}
	u = l1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(u)+8))
	v = base.B2i32(f == c)
	if f == c {
		g = v
		goto b
	}
	if f != 0 {
		u = f
		goto m
	}
	g = v
b:
	w = g
n:
	if w == 0 {
		goto a
	}
	goto h
l:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+272))
	if q == 0 {
		goto o
	}
	r = q + 1
	i = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = r - 1
	s = 0
	t = base.B2i32(j != s)
	if j == s {
		g = t
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)+288))
	F = *(*int32)(unsafe.Add(b, uint32(E+i)))
	if F != c {
		r = j
		i = i + 4
		goto p
	}
	g = t
	goto b
o:
	w = 0
	goto n
}
func Fn3259(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, o, b, p, q, f, r, d, g, h, s, i, j, t, k, l int32
	var n, u int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		d = e
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if uint32(p) < uint32(l1) {
			d = e
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			f = 20
			r = *(*int32)(unsafe.Add(a, uint32(q+l1*f-f)))
			d = r + 16
		}
	}
	g = 8762000
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(h)+4))
		i = 8665129
		j = s + 16
	} else {
		i = g
		j = g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		k = 8702443
	} else {
		k = 8762000
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	if d != 0 {
		l = d
	} else {
		l = 8762000
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l
	if d != 0 {
		n = 8708048
	} else {
		n = 8762000
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	m.StepsLeft = c - 1
	Fn4464(m, 2, 8499856, b)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		m.StepsLeft = c
		return
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return
}
func Fn3551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, f, k, l, n, d, o, p, q, r, s, g, t, e int32
	var u, c, v int32
	var w int64
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8567196, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if i != 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if j != 0 {
		goto d
	}
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if l == 0 {
		c = l0
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if n == 10 {
		goto f
	}
	e = l0
g:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	c = e
b:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 12715888
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o != 0 {
		goto h
	}
	g = d + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if t == 0 {
		c = g
		goto b
	}
	e = g
	goto g
h:
	p = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	r = Fn3273(m, l0, l1, 2, int32(uint32(q)>>31), l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return r
}
func Fn3559(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, c, o, p, q, g, h, i, r, f, j, s, d, t int32
	var k int32
	var u int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g&65280 == 0 {
		d = c
		goto a
	}
	if g&255 == 10 {
		goto c
	}
	f = c
d:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s + 1
	d = f
a:
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	k = l1
e:
	m.StepsLeft = b
	return k + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = q
		goto e
	}
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if r == 0 {
		d = i
		goto a
	}
	f = i
	goto d
}
func Fn3567(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, f, g, h, p, q, i, r, d, s, t, u, e int32
	var v, j, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 12 {
		goto c
	}
	f = c
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + g
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if p == 0 {
		goto e
	}
	i = h
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn3564(m, f, i, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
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
	Fn4646(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 56
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o
	goto d
e:
	m.StepsLeft = b - 1
	Fn3270(m, g, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = 12715888
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto h
}
func Fn3571(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, c, n, o, f, p, q, d, r, g, s, h, t, u, v int32
	var e, w, i, x, j, y, z, A int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if n == 12 {
		goto d
	}
	f = c
e:
	m.StepsLeft = b - 1
	Fn3572(m, l0+16, l0+k, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if r == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if w == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 56
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	f = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, o, p, f, q, r, d, s, g, t, h, u, v int32
	var w, e, x, i, y, j, z, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 12 {
		goto d
	}
	f = c
e:
	m.StepsLeft = b - 1
	Fn3564(m, l0+k, l0+l, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if s == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if x == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 56
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	f = p
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3587(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, g, h, q, c, i, j, e, k, r, s, l, n, o, t int32
	var f, u, v int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g == 12 {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
		c = h
		i = q
	} else {
		c = d
		i = g
	}
	if i&255 == 4 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		e = j + 1
		if e < j {
			k = 5
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
			*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
			l = 0
			n = 1105199104
			o = k
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			r = *(*int32)(unsafe.Add(a, uint32(c)+4))
			s = *(*int32)(unsafe.Add(a, uint32(c)+8))
			l = e
			n = r
			o = s
		}
		t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + t
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
		*(*int32)(unsafe.Add(a, uint32(f))) = l
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	u = Fn3586(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return u
}
func Fn3593(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, g, h, q, c, i, j, e, k, r, s, l, n, o, t int32
	var f, u, v int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g == 12 {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
		c = h
		i = q
	} else {
		c = d
		i = g
	}
	if i&255 == 4 {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		e = j - 1
		if j <= e {
			k = 5
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
			*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
			l = 2097152
			n = -1042284544
			o = k
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			r = *(*int32)(unsafe.Add(a, uint32(c)+4))
			s = *(*int32)(unsafe.Add(a, uint32(c)+8))
			l = e
			n = r
			o = s
		}
		t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		f = l0 + t
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
		*(*int32)(unsafe.Add(a, uint32(f))) = l
		m.StepsLeft = b
		return l1 + 28
	}
	m.StepsLeft = b - 1
	u = Fn3592(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		m.StepsLeft = b
		return 0
	}
	m.StepsLeft = b
	return u
}
func Fn3668(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, d, p, q, e, r, f, s, g, t, u int32
	var v, w, h, x, i int32
	var y int64
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn3289(m, l0+4, l, c+12, n+o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + w
	y = *(*int64)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(d))) = y
	i = l1 + 28
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if r == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = v
	goto d
}
func Fn3679(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, j, k, b, e, d, l, n, f, o, p, g, h int32
	var q int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + k
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e != 10 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	g = p
b:
	h = i + j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	m.StepsLeft = c
	return l1 + 28
a:
	if e == 0 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	d = Fn4954(m)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	g = d
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto d
e:
	m.StepsLeft = c
	return 0
}
func Fn3740(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, h, n, o, d, i, p, e, q, c, j, k, r, s, t int32
	var u, v, l, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + f
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if h == 0 {
		goto c
	}
	d = g
	i = h
d:
	if i&255 == 6 {
		goto e
	}
	m.StepsLeft = b - 1
	e = Fn4668(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	c = e
	j = e
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(k)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+44))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, k, j, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	l = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 28
c:
	m.StepsLeft = b - 1
	Fn3270(m, f, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
		d = 12715888
		i = o
		goto d
	}
b:
	m.StepsLeft = b
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	j = p
	goto f
}
func Fn3921(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, f, p, q, d, r, g, s, h, t, i, u, v, w int32
	var e, x, j, y, k, l, z, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 8 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn529(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if x == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto a
	}
	l = e
f:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8434591, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if r == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		l = d
		goto f
	}
	goto a
b:
	m.StepsLeft = b
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u + 1
	goto e
}
func Fn3924(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, o, p, q, r, e, s, t, d, u int32
	var f, v, g, w, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch i - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8526221, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	g = v - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y + 28
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	p = Fn3216(m, n, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r))) = p
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = l
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn3926(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, k, l, n, o, p, q, r, s, e int32
	var t, u int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + f
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch (d<<7 | int32(uint32(d)>>1)) & 255 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	}
h:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8526221, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u + 28
d:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if r == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	c = p + 8
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	l = Fn3216(m, j, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o))) = l
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = i
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn3934(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, i, c, j, f, k, g, l, n, d, o, p, q, r, s int32
	var t int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8567139, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + i
	if e == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = d
b:
	m.StepsLeft = b - 1
	Fn3932(m, l0, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn3659(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return r
	}
a:
	m.StepsLeft = b
	return 0
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if j == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	g = k - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3979(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, c, h, i, d, j, o, k, p, q, r, s, e, f, t int32
	var l, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = g + n
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = h - 1
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(j) <= uint32(i) {
		goto b
	}
	k = i
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+k*20)+11)))
	if q&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn3978(m, l0, l1, h, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	m.StepsLeft = b
	return r
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if l&65280 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return l1 + 28
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if o&64 == 0 {
		goto a
	}
	k = j
	goto c
d:
	m.StepsLeft = b
	return 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
	goto f
}
func Fn3987(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, o, c, f, p, q, h, i, r, g, j, s, d, t int32
	var k int32
	var u int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l + n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		goto b
	}
	if f&65280 == 0 {
		d = c
		goto a
	}
	if f&255 == 10 {
		goto c
	}
	g = c
d:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s + 1
	d = g
a:
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	k = l1
e:
	m.StepsLeft = b
	return k + 28
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = q
		goto e
	}
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if r == 0 {
		d = i
		goto a
	}
	g = i
	goto d
}
func Fn4032(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, g, k, l, d, n, o, e, p, q, r, s, f, t, h int32
	var i, u, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = k + l
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)+36))
	m.StepsLeft = b - 1
	e = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, g, 2, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4029(m, c, g, d, l1, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return w + 28
a:
	m.StepsLeft = b
	return 0
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 15 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto e
	}
	i = 0
f:
	m.StepsLeft = b - 1
	Fn3602(m, e, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 1
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if t&33554431 != 0 {
		goto g
	}
	h = 0
h:
	i = h
	goto f
g:
	h = f
	goto h
}
func Fn4050(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, e, f, k, l, n, c, o, g, p, q, r, s, t int32
	var u, v, h, w, x int32
	_, _ = l, q
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn4671(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 28
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, e+16, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
e:
	p = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c+16, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, e, k, f, l, g, n, d, h, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	if i != 0 {
		d = l1
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	c = j & 1
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if e != 18 {
		goto b
	}
	if c != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	l = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	if l != 1 {
		d = f
		goto a
	}
	h = f
d:
	m.StepsLeft = a - 1
	o = Fn3293(m, l0, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	m.StepsLeft = a
	return o
a:
	m.StepsLeft = a
	return d
f:
	if c == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	n = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	if n == 1 {
		h = g
		goto d
	}
	d = g
	goto a
b:
	if e == 34 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+k)+8)) = c | 2
	m.StepsLeft = a
	return l1 + 28
c:
	m.StepsLeft = a
	return l1 + 56
g:
	m.StepsLeft = a
	return l1 + 56
e:
	m.StepsLeft = a
	return 0
}
func Fn4081(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, j, c, k, l, n, o, p, q, r, s, t, u, v int32
	var e, w, x, y, z, A, B, C, f, D, E, F, G, H, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	i = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[71])))
	m.StepsLeft = b - 1
	d = m.T0[i].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch d {
	case 0:
		g = c
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	default:
	}
	B = *(*int32)(unsafe.Add(a, _consts[72]))
	C = *(*int32)(unsafe.Add(a, _consts[73]))
	f = 2
	D = *(*int32)(unsafe.Add(a, uint32(C+d&255<<(uint(f)%32))))
	m.StepsLeft = b - 1
	E = Fn4348(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = *(*int32)(unsafe.Add(a, uint32(B+E<<(uint(f)%32))))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = G
b:
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[72]))
	v = *(*int32)(unsafe.Add(a, _consts[73]))
	e = 2
	w = *(*int32)(unsafe.Add(a, uint32(v+t<<(uint(e)%32))))
	m.StepsLeft = b - 1
	x = Fn4348(m, w, c)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(u+x<<(uint(e)%32))))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return z
f:
	m.StepsLeft = b
	return c | 1
e:
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b
	return s | 1
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if k&1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn3659(m, l0, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return p
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[4])) = n
	m.StepsLeft = b - 1
	Fn198(m, l, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
}
func Fn4101(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, l, c, n, f, o, g, p, q, r, s, d, t, h int32
	var u, i, v, w, x, y, z int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4470(m, e, 8464957, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if k&6 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if r&6 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if t == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x&6 != 0 {
		goto d
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
a:
	m.StepsLeft = b
	return 0
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 0
	goto e
}
func Fn4124(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, e, i, c, j, k, f, l, n, g, o, p, q, r int32
	var s, t int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i == 10 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = t
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[4])) = q
	m.StepsLeft = b - 1
	Fn198(m, d, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	m.StepsLeft = b
	return 1
b:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int64)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = s
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if n == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	goto a
d:
	m.StepsLeft = b - 1
	Fn4974(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
}
func Fn4125(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, g, h, n, o, c, i, j, k, p, f, l, q, d, r, s int32
	var t int32
	var u int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + g
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if n == 0 {
		goto b
	}
	c = h
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i&65280 == 0 {
		d = c
		goto a
	}
	if i&255 == 10 {
		goto d
	}
	f = c
e:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
	d = f
a:
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = u
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[4])) = s
	m.StepsLeft = b - 1
	Fn198(m, e, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b - 1
	Fn3270(m, g, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = 12715888
		goto c
	}
f:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if p == 0 {
		d = k
		goto a
	}
	f = k
	goto e
}
func Fn4137(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, g, h, o, c, i, e, p, q, f, j, r, k, s, t int32
	var u, l int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if g == 10 {
		goto a
	}
	c = d
	i = g
b:
	if 2 <= uint32(i) {
		goto c
	}
	l = l1 + 28
d:
	m.StepsLeft = b
	return l
a:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	c = h + 8
	i = o
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + q
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	if j&65280 != 0 {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if s != 1 {
		l = k
		goto d
	}
	m.StepsLeft = b - 1
	t = Fn3293(m, l0, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	m.StepsLeft = b
	return t
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn4173(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, o, p, E, q, r, s, F, t, c, u, G, H, g, h int32
	var I, v, i, w, e, f, J, x, K, L, y, j, z, k, l, N int32
	var A, O, P, B, Q, C, R, S, n int32
	_ = G
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + D
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch o - 6 {
	case 0:
		s = d
		goto a
	default:
		q = d
		r = o
	case 4:
		goto f
	}
g:
	if r == 6 {
		s = q
		goto a
	}
	m.StepsLeft = b
	return l1 + 28
a:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(F)))
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 0 {
		goto h
	}
	g = u
i:
	h = *(*int32)(unsafe.Add(a, uint32(t)+16))
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(h+(I|g)<<2)))
	if v == -1 {
		goto b
	}
	i = v + h
	w = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if w == c {
		k = i
		goto c
	}
	e = i
	f = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(J != g) != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != K {
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn10583(m, f+16, c+16, x)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		k = e
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == -1 {
		goto b
	}
	j = y + h
	z = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if z != c {
		e = j
		f = z
		goto j
	}
	k = j
c:
	l = k
k:
	if l != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = l1 + P
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if Q != 1 {
		n = B
		goto e
	}
	C = B
m:
	m.StepsLeft = b - 1
	R = Fn3293(m, l0, C)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto n
	}
	n = R
e:
	m.StepsLeft = b
	return n
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	q = p + 8
	r = E
	goto g
h:
	m.StepsLeft = b - 1
	G = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = H
	goto i
b:
	l = 0
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	A = l1 + N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if O == 1 {
		C = A
		goto m
	}
	n = A
	goto e
n:
	m.StepsLeft = b
	return 0
}
func Fn4186(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, f, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, g, G, H, h, c, I, i, d, J, K, L, j, k int32
	var N, e, O, l, P, n, Q, R, S int32
	var T int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch p - 1 {
	case 0:
		goto d
	case 1, 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	default:
		h = 0
	}
l:
	c = h
a:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + I
	if c != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(K)
	T = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = T
	L = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	j = d
	k = 262
n:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if O == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	n = P - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return S + 28
k:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	F = Fn94(m, E)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	if F != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+192))
	h = H
	goto l
j:
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	c = D
	goto a
i:
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+184))
	c = B
	goto a
h:
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+120))
	c = z
	goto a
g:
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+180))
	c = x
	goto a
f:
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+176))
	c = v
	goto a
e:
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+172))
	c = t
	goto a
d:
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+168))
	c = r
	goto a
o:
	G = *(*int32)(unsafe.Add(a, uint32(g)+188))
	c = G
	goto a
m:
	j = c
	k = 6
	goto n
b:
	m.StepsLeft = b
	return 0
}
func Fn4199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, c, d, H, e, j, r, I, s, k, t, f, g, J, u int32
	var K, L, v, l, w, n, x, N, h, O, P, Q, y, R, z, S int32
	var A, B, i, T, U, o, p, V, C, W, X, D, Y, E, Z, aa int32
	var q int32
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	d = F
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch H - 4 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 6:
		goto k
	}
l:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = l1 + X
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if Y != 1 {
		q = D
		goto c
	}
	E = D
m:
	m.StepsLeft = b - 1
	Z = Fn3293(m, l0, E)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto n
	}
	q = Z
c:
	m.StepsLeft = b
	return q
d:
	if p == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	C = l1 + V
	W = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if W != 0 {
		E = C
		goto m
	}
	q = C
	goto c
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O&4 != 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = z + (S|h)<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto a
	}
	i = B + z
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if h == T {
		goto q
	}
r:
	A = i + 12
	goto p
k:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	d = N + 8
	goto h
j:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(j+(r|I)<<2)))
	if s == -1 {
		goto e
	}
	k = s + j
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if t == e {
		n = k
		goto f
	}
	f = k
	g = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(J != r) != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u != K {
		goto g
	}
	m.StepsLeft = b - 1
	L = Fn10583(m, g+16, e+16, u)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		n = f
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v == -1 {
		goto e
	}
	l = v + j
	w = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if w != e {
		f = l
		g = w
		goto s
	}
	n = l
f:
	x = n
t:
	p = x
	goto d
e:
	x = 0
	goto t
u:
	p = o
	goto d
b:
	goto u
a:
	o = 0
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(P) <= uint32(h) {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = Q + h<<4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if R != 0 {
		o = y
		goto b
	}
	goto a
q:
	U = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if U == 0 {
		o = i
		goto b
	}
	goto r
n:
	m.StepsLeft = b
	return 0
}
func Fn4215(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, f, g, c, l, n, h, o, i, p, q, r, s int32
	var t, u, v, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + j
	e = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	k = *(*int32)(unsafe.Add(a, _consts[76]))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = *(*int32)(unsafe.Add(a, uint32(k+f<<2)))
	c = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if c&e != 0 {
		goto c
	}
	h = c
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if o == 1 {
		goto e
	}
	i = 12620864
f:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(h+p<<2)))
	if q != 3 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[77]))
	t = *(*int32)(unsafe.Add(a, uint32(s+f<<2)))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if v == 1 {
		goto i
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 28
c:
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(l+c)))
	h = n
	goto d
e:
	i = 12620868
	goto f
g:
	m.StepsLeft = b - 1
	Fn3243(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn3279(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, l, d, w, e, x, y, n, z, o, A, B, C, D, i, c int32
	var E, p, q, j, k, r, s, F, G, t, f, u, g, v int32
	h = l1 + 4
	l = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = base.B2i32(uint32(h+l<<3) <= uint32(d))
	if uint32(h+l<<3) <= uint32(d) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if x&32 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	C = Fn4350(m, e, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	i = C
f:
	if i == 0 {
		goto a
	}
	c = i
g:
	if c != l2 {
		goto h
	}
i:
	d = d + 8
	goto d
j:
	m.StepsLeft = a
	return w
a:
	goto j
e:
	y = *(*int32)(unsafe.Add(b, _consts[67]))
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(int32(uint32(n-1)>>2)) < uint32(y) {
		goto k
	}
l:
	m.StepsLeft = a - 1
	A = Fn3209(m, e, 0, 128)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	i = A
	goto f
k:
	z = *(*int32)(unsafe.Add(b, _consts[3]))
	o = *(*int32)(unsafe.Add(b, uint32(z+n)))
	if o != 0 {
		c = o
		goto g
	}
	goto l
c:
	m.StepsLeft = a
	return 0
h:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if E&1 != 0 {
		goto m
	}
	t = l2
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(t)+8))
	u = base.B2i32(f == c)
	if f == c {
		g = u
		goto b
	}
	if f != 0 {
		t = f
		goto n
	}
	g = u
b:
	v = g
o:
	if v == 0 {
		goto a
	}
	goto i
m:
	p = *(*int32)(unsafe.Add(b, uint32(l2)+272))
	if p == 0 {
		goto p
	}
	q = p + 1
	j = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = q - 1
	r = 0
	s = base.B2i32(k != r)
	if k == r {
		g = s
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l2)+288))
	G = *(*int32)(unsafe.Add(b, uint32(F+j)))
	if G != c {
		q = k
		j = j + 4
		goto q
	}
	g = s
	goto b
p:
	v = 0
	goto o
}
func Fn4355(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, h, i, d, j, e, k, l, f, n int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = l2 + g
	switch l0 - 1 {
	case 0, 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+24)))
	if h != 8 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	n = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(f))) = n + 1
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8444964, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	Fn4470(m, e, 8444922, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	Fn4470(m, d, 8444941, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+24)))
	if i == 8 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 1
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
}
func Fn4358(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, e, r, d, s, t, u, v, c, w, f int32
	var x, g, y, h, z, i, j, A int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if k == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 10 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+184))
	e = *(*int32)(unsafe.Add(a, uint32(q+(l1-l0-32)>>2)))
	if e != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	r = Fn4370(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = r
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if s&33554431 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn3277(m, t+24, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if v == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	f = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g == 26 {
		goto g
	}
	i = c
	j = g
h:
	if j&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	d = e
	goto e
c:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn4646(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	m.StepsLeft = b
	return
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if y&2 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = h
	j = z
	goto h
}
func Fn4442(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, f, j, k, l, e, n, o, p, q, r, s, t int32
	var g int32
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[78]))
	d = l0
	f = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		m.G0 = c + 32
		m.StepsLeft = a
		return
	}
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(d+4)))
	l = *(*int32)(unsafe.Add(b, _consts[79]))
	m.StepsLeft = a - 1
	e = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, k, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a - 1
	o = Fn4536(m, 12713896, e, c+16)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
b:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if s&64 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)))
	g = t - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
c:
	d = d + 16
	f = f - 1
	goto d
a:
	m.StepsLeft = a
	return
e:
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	m.StepsLeft = a - 1
	Fn10554(m, i, 8759469, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4476(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, o, g, d, p, h, q, i, j, k, l, n, r, s int32
	var t int32
	_ = r
	e = *(*int32)(unsafe.Add(a, _consts[80]))
	f = *(*int32)(unsafe.Add(a, _consts[81]))
	c = *(*int32)(unsafe.Add(a, _consts[67]))
	o = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(o) <= uint32(c) {
		goto a
	}
	i = f
	j = c
	k = e
b:
	l = 2
	n = i + k<<(uint(l)%32) + j<<(uint(l)%32)
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	r = 12715776
	s = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = s + 1
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b
	return n - t
a:
	g = c&-4096 + 4096
	*(*int32)(unsafe.Add(a, _consts[82])) = g
	m.StepsLeft = b - 1
	d = Fn4985(m, f, (g+e)<<2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, _consts[81])) = d
		h = *(*int32)(unsafe.Add(a, _consts[80]))
		*(*int32)(unsafe.Add(a, _consts[3])) = d + h<<2 - 1
		q = *(*int32)(unsafe.Add(a, _consts[67]))
		i = d
		j = q
		k = h
		goto b
	}
	m.StepsLeft = b
	return 0
}
func Fn4503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, z, A, B, e, f, C, r, g, s, c, d, D, h, E, i int32
	var j, k, t, u, v, l, w, n, x, o, y, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto e
	}
	e = q
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(f+(C|e)<<2)))
	if r == -1 {
		goto a
	}
	g = r + f
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if s == l1 {
		p = g
		goto b
	}
	c = g
	d = s
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(d == 0)|base.B2i32(D != e) != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != E {
		goto c
	}
	i = 0
	if h == i {
		n = i
		goto d
	}
	j = d + 16
	k = l1 + 16
	t = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u == v {
		goto i
	}
	n = u - v
d:
	if n == 0 {
		p = c
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x == -1 {
		goto a
	}
	o = x + f
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != l1 {
		c = o
		d = y
		goto g
	}
	p = o
b:
	m.StepsLeft = b
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	A = Fn4486(m, l1+16, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = B
	goto f
a:
	m.StepsLeft = b
	return 0
i:
	l = 1
	w = t - l
	if w != 0 {
		j = j + l
		k = k + l
		t = w
		goto h
	}
	n = i
	goto d
}
func Fn4504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, e, f, h, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 10397548
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -8589934584
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if l3 != 0 {
		goto b
	}
	e = 7
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	if uint32(l1) < 9 {
		d = 8
		goto a
	}
	if 33554433 <= uint32(l1) {
		goto d
	}
	d = int32(2) << (uint(base.I32_clz(l1-1)^31) % 32)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	e = 151
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	f = 0
	m.StepsLeft = b - 1
	Fn4925(m, f, 8688086, c)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		d = f
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn4508(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, h, f, i, e int32
	g = m.G0
	d = g - 16
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 131
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10397548
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(c))) = 30064771073
	if uint32(l0) < 9 {
		e = 8
		goto b
	}
	if 33554433 <= uint32(l0) {
		goto c
	}
	e = int32(2) << (uint(base.I32_clz(l0-1)^31) % 32)
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	m.G0 = d + 16
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	f = 0
	m.StepsLeft = b - 1
	Fn4925(m, f, 8688086, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn4516(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, i, j, k, e, l, n, o, p, f, g, d, h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if i&128 != 0 {
		goto b
	}
	if c == 8 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn4978(m, c<<5)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = o
d:
	g = 0 - c<<1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	d = c << 3
	h = f + d
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = h
	if d != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	j = Fn4928(m, c<<5)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		f = j
		goto d
	}
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	e = Fn4966(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = -16
	n = 16
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(n)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e - -64
	base.MemoryFill(m, e, int32(255), int32(64))
	m.StepsLeft = a
	return
e:
	base.MemoryFill(m, h+g<<2, int32(255), d)
	goto f
}
func Fn4596(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, p, q, h, r, i, s, j, k, e, t, u, f, v int32
	var g, d, l, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	_, _, _, _ = n, w, A, G
	n = 12717064
	c = int32(uint32(l0) >> 3)
	o = int32(*(*uint8)(unsafe.Add(b, _consts[83])))
	if o&4 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, _consts[84]))
	s = *(*int32)(unsafe.Add(b, _consts[85]))
	j = i + (s|c)<<2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k == -1 {
		goto b
	}
	e = k + i
	t = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if c == t {
		goto h
	}
i:
	j = e + 12
	goto g
j:
	if f != 0 {
		goto k
	}
	g = 0
l:
	d = g & -4
	l = g & 3
	if l != 2 {
		goto m
	}
	m.StepsLeft = a - 1
	A = Fn4562(m, d, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if C == 0 {
		goto n
	}
d:
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4597(m, l1&-4, l1&3, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return
c:
	goto j
b:
	f = 0
	goto c
f:
	p = *(*int32)(unsafe.Add(b, _consts[86]))
	if uint32(p) <= uint32(c) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[84]))
	h = q + c<<4
	r = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if r != 0 {
		f = h
		goto c
	}
	goto b
h:
	u = *(*int32)(unsafe.Add(b, uint32(e)+20))
	if u == 0 {
		f = e
		goto c
	}
	goto i
k:
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	g = v
	goto l
m:
	m.StepsLeft = a - 1
	w = Fn4562(m, 12717064, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = y & -129
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4597(m, d, l, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
n:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = D & -129
	m.StepsLeft = a - 1
	Fn4563(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4975(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn4562(m, 12717064, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4605(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, d, r, g, h, i, s, f, j, t int32
	var e, u int32
	var v int64
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn709(m, l, 8389199, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn4606(m, p, q, 0, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g&65280 == 0 {
		e = d
		goto c
	}
	if g&255 == 10 {
		goto d
	}
	f = d
e:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	e = f
c:
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = h + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if s == 0 {
		e = i
		goto c
	}
	f = i
	goto e
}
func Fn4666(m *base.Module, l0 float64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, f, g, h, l, n, e, c, o, i, p, q, r, j int32
	_ = l
	k = m.G0
	d = k - 1088
	m.G0 = d
	f = 1
	g = *(*int32)(unsafe.Add(b, _consts[87]))
	if uint32(g) <= uint32(f) {
		goto b
	}
	h = g
c:
	m.StepsLeft = a - 1
	l = Fn310(m, l0, h, 46, 69, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn4978(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	i = c + 16
	if e != 0 {
		goto d
	}
e:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(e+i))) = uint8(p)
	if base.F64_ne(l0, l0) != 0 {
		goto f
	}
	j = 534
g:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = j
	m.G0 = d + 1088
	m.StepsLeft = a
	return c
b:
	h = f
	goto c
a:
	m.StepsLeft = a
	return 0
d:
	base.MemoryCopy(m, i, d, e)
	goto e
f:
	m.StepsLeft = a - 1
	Fn4663(m, 6)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	j = r | 512
	goto g
}
func Fn4699(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, o, c, f, p, q, g, r, d, h, i, s, t, u int32
	var v, j, w, x, y, k, z int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn4671(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = e
	f = e
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn4671(m, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = g
	h = g
g:
	i = 16
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	if s == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	t = Fn10589(m, f+i, h+i)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return t
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 0
	f = n
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 0
	h = q
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[40])) = 29503808
	goto i
}
func Fn4708(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, v, d, e, f, g, w, o, h, i, j, p, q, r, k, s int32
	var l, t, u, x, y, c, z, A int32
	var B, C float64
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if n != v {
		c = 0
		goto a
	}
	d = 1
	switch n - d {
	case 0, 1, 2:
		c = d
		goto a
	case 3, 7, 8:
		goto c
	case 4:
		goto d
	case 5:
		goto e
	case 6:
		goto f
	default:
	}
	c = 0
a:
	m.StepsLeft = a
	return c
c:
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a
	return base.B2i32(z == A)
f:
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == u {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn4591(m, t, u, 2808, 1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	m.StepsLeft = a
	return base.B2i32(x == 0)
e:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if e == f {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(e)+12))
	w = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if g != w {
		c = 0
		goto a
	}
	o = 16
	h = 0
	if g == h {
		l = h
		goto b
	}
	i = e + o
	j = f + o
	p = g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if q == r {
		goto i
	}
	l = q - r
b:
	m.StepsLeft = a
	return base.B2i32(l == 0)
d:
	B = *(*float64)(unsafe.Add(b, uint32(l0)))
	C = *(*float64)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a
	return base.F64_eq(B, C)
i:
	k = 1
	s = p - k
	if s != 0 {
		i = i + k
		j = j + k
		p = s
		goto h
	}
	l = h
	goto b
g:
	m.StepsLeft = a
	return 0
}
func Fn4748(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, l, d, n, o, p, e, q, r, s int32
	m.StepsLeft = a - 1
	Fn4749(m, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn419(m, 12715448)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn419(m, 12715740)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn419(m, 12715808)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[88]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[89]))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(b, _consts[90]))
	if e != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, _consts[91])) = 0
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4563(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[88]))
	m.StepsLeft = a - 1
	Fn4975(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[88])) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn4563(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	Fn4975(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[89])) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn4563(m, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, _consts[90]))
	m.StepsLeft = a - 1
	Fn4975(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[90])) = 0
	goto g
}
func Fn4768(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, x, y, e, z, A, B, f, g, h, i, T, U, C, D, j int32
	var V, W, c, k, E, X, F, G, H, l, n, o, p, Y, Z, I int32
	var J, q, aa, ab, d, K, L, ac, N, O, P, r, s, t, u, ad int32
	var ae, Q, R, v, S int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+260))
	e = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if w == e {
		goto d
	}
	c = w
	k = x
e:
	E = *(*int32)(unsafe.Add(a, uint32(k)+264))
	X = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if X == c {
		goto f
	}
	d = c
	K = k
g:
	L = *(*int32)(unsafe.Add(a, uint32(K)+84))
	ac = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if ac != d {
		goto h
	}
	N = 16
	O = l0 + N
	P = L + N
	if O == P {
		goto i
	}
	r = O
	s = P
	t = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto k
	}
	u = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[92]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[92]))))
	if Q == R {
		r = r + u
		s = s + u
		t = t - u
		goto j
	}
	v = Q - R
a:
	if v != 0 {
		goto l
	}
	S = 3
m:
	m.StepsLeft = b
	return S
d:
	z = 16
	A = l0 + z
	B = y + z
	if A == B {
		goto n
	}
	f = A
	g = B
	h = e
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto p
	}
	i = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[92]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[92]))))
	if C == D {
		f = f + i
		g = g + i
		h = h - i
		goto o
	}
	j = C - D
b:
	if j == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = W
	k = V
	goto e
n:
	j = 0
	goto b
p:
	j = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto b
q:
	m.StepsLeft = b
	return 1
f:
	F = 16
	G = l0 + F
	H = E + F
	if G == H {
		goto r
	}
	l = G
	n = H
	o = c
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto t
	}
	p = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[92]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[92]))))
	if I == J {
		l = l + p
		n = n + p
		o = o - p
		goto s
	}
	q = I - J
c:
	if q == 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = ab
	K = aa
	goto g
r:
	q = 0
	goto c
t:
	q = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto c
u:
	m.StepsLeft = b
	return 2
h:
	m.StepsLeft = b
	return 0
i:
	v = 0
	goto a
k:
	v = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto a
l:
	S = 0
	goto m
}
func Fn4797(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, h, i, d, r, s, g, j, k, t, u, e, f, l, n int32
	var o, p, v, w int32
	q = m.G0
	b = q - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	i = 8762000
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if s&64 != 0 {
		e = i
		f = d
		goto a
	}
	g = 8701806
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		e = g
		f = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		e = g
		f = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+28))
	l = k
	n = u
	o = g
	p = d
c:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	v = Fn4447(m, 0, 8388692, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	m.G0 = b + 32
	m.StepsLeft = c
	return v
a:
	l = h
	n = h
	o = e
	p = f
	goto c
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e = i
	f = r
	goto a
d:
	m.StepsLeft = c
	return 0
}
func Fn4799(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, x, c, y, j, k, l, g, n, z, A, B, d, h, o, C int32
	var p, D, E, F, f, q, r, G, s, H, t, e, I, u, J, v int32
	var K, L, N, O, w, P, Q int32
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if i != 64 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn4794(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+260))
	g = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if j == g {
		goto e
	}
	d = j
	h = k
f:
	o = *(*int32)(unsafe.Add(a, uint32(h)+264))
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if C == d {
		goto g
	}
	f = d
	q = h
h:
	r = *(*int32)(unsafe.Add(a, uint32(q)+84))
	G = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if G != f {
		goto i
	}
	s = 16
	m.StepsLeft = b - 1
	H = Fn4695(m, c+s, f, r+s, f)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto j
	}
	t = 3
k:
	e = t
b:
	if e == 3 {
		goto l
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if I == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	v = J - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4646(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = e << 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(O)
	if N&64 != 0 {
		goto m
	}
	w = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8433224, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8492960, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if i == 71 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8493059, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
e:
	n = 16
	m.StepsLeft = b - 1
	z = Fn4695(m, c+n, g, l+n, g)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		A = *(*int32)(unsafe.Add(a, _consts[8]))
		B = *(*int32)(unsafe.Add(a, uint32(c)+12))
		d = B
		h = A
		goto f
	}
	e = 1
	goto b
g:
	p = 16
	m.StepsLeft = b - 1
	D = Fn4695(m, c+p, d, o+p, d)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		E = *(*int32)(unsafe.Add(a, _consts[8]))
		F = *(*int32)(unsafe.Add(a, uint32(c)+12))
		f = F
		q = E
		goto h
	}
	e = 2
	goto b
i:
	e = 0
	goto b
j:
	t = 0
	goto k
m:
	w = 6
	goto n
}
func Fn4937(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, k, l, f, g, A, B, n, o, p, q, d, h, C int32
	var e, D, E, F, G, r, i, H, s, t, I, J, K, j, u, L int32
	var N, v, w, O, P, Q, x, R int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	if z != 0 {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if I == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[34]))
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	j = J
	u = K
h:
	if j != 0 {
		v = j
		w = u
		goto i
	}
g:
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+44))
	v = N
	w = 0
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	P = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	Fn10554(m, P, 8745042, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[93]))
	if x != 0 {
		goto j
	}
c:
	m.StepsLeft = b - 1
	Fn10413(m, 137)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = *(*int32)(unsafe.Add(a, _consts[30]))
	if k != 0 {
		goto k
	}
	l = 12716208
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f == 0 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != 0 {
		goto n
	}
o:
	l = f + 32
	goto l
d:
	p = *(*int32)(unsafe.Add(a, _consts[35]))
	if p == -1 {
		goto p
	}
	s = p
q:
	t = s
r:
	j = o
	u = t
	goto h
k:
	n = k
s:
	o = n
	goto d
t:
	B = *(*int32)(unsafe.Add(a, uint32(g)+104))
	n = B
	goto s
m:
	o = 0
	goto d
n:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 1 {
		goto t
	}
	goto o
p:
	q = 12716208
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
		goto v
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		goto w
	}
x:
	q = d + 32
	goto u
y:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E == 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if F != 149 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if G != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	if r != 0 {
		i = r
		goto e
	}
a:
	i = e
e:
	H = *(*int32)(unsafe.Add(a, uint32(i)+20))
	s = H
	goto q
v:
	t = 0
	goto r
w:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C != 1 {
		goto y
	}
	goto x
z:
	D = *(*int32)(unsafe.Add(a, uint32(h)+68))
	i = D
	goto e
b:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	m.T0[x].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4951(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = q ^ (r ^ (d + 4))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4952(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = q ^ (r ^ (d + 12))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4953(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = q ^ (r ^ (d + 20))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4954(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i = q ^ (r ^ (d + 28))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4955(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 40
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 4)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+36))
	i = q ^ (r ^ (d + 36))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4956(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 48
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 5)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+44))
	i = q ^ (r ^ (d + 44))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4957(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 6)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+52))
	i = q ^ (r ^ (d + 52))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4958(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p - -64
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 7)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+60))
	i = q ^ (r ^ (d + 60))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4959(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 80
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 8)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+76))
	i = q ^ (r ^ (d + 76))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4960(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 96
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 9)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 96)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+92))
	i = q ^ (r ^ (d + 92))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4961(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 112
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 10)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 112)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+108))
	i = q ^ (r ^ (d + 108))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4962(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 128
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 11)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+124))
	i = q ^ (r ^ (d + 124))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4964(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 192
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 13)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 192)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+188))
	i = q ^ (r ^ (d + 188))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4965(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 224
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 14)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 224)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+220))
	i = q ^ (r ^ (d + 220))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4966(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 256
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 15)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 256)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+252))
	i = q ^ (r ^ (d + 252))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4967(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 320
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 320)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+316))
	i = q ^ (r ^ (d + 316))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4968(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 384
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 17)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 384)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+380))
	i = q ^ (r ^ (d + 380))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn4969(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[48]))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = p + 1024
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(g) {
		goto d
	}
	h = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	d = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if d != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn4940(m, c, 23)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return s
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+208))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32) int32)(m, 1024)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return n
	}
a:
	m.StepsLeft = b
	return 0
d:
	h = g
	goto e
g:
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto h
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = f
	m.StepsLeft = b
	return d
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+1020))
	i = q ^ (r ^ (d + 1020))
	j = 16711935
	if f != base.I32_rotr(i&j, int32(8))|base.I32_rotr(i, int32(24))&j {
		goto g
	}
	goto b
	goto b
}
func Fn5015(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, j, f, g, k, l, n, o, d, h, p, q, c, r int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(d^-1) < uint32(l1) {
		goto d
	}
	h = l1 + d
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = h | 4095
	m.StepsLeft = a - 1
	p = Fn4980(m, e, h&-4096+4096, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4466(m, 1, 8400700, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = 0
	if uint32(l1) <= 255 {
		goto e
	}
	f = l1 | 4095
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = f
	g = l1&-4096 + 4096
	if uint32(f) <= 2097150 {
		goto f
	}
	m.StepsLeft = a - 1
	n = Fn4978(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
	goto b
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 255
	m.StepsLeft = a - 1
	i = Fn4966(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = i
		goto b
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	k = Fn4970(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
	goto b
}
func Fn5031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, e, g, h, i, n, b, j, d, k, o, l int32
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn10596(m, l1)
	c = m.M
	a = m.StepsLeft
	if e <= 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if g == 0 {
		goto a
	}
	h = 0
	if h < e {
		goto d
	}
	i = h
e:
	n = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	b = l0
	j = g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j&255 != n {
		goto b
	}
	if b == l1 {
		goto g
	}
	d = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(b+d))))
	o = int32(*(*uint8)(unsafe.Add(c, uint32(l1+d))))
	if k != o {
		goto b
	}
	if d == i-1 {
		goto i
	}
	if k != 0 {
		d = d + 1
		goto h
	}
	m.StepsLeft = a
	return b
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return l0
d:
	i = e
	goto e
b:
	l = int32(*(*uint8)(unsafe.Add(c, uint32(b)+1)))
	if l != 0 {
		b = b + 1
		j = l
		goto f
	}
	goto a
g:
	m.StepsLeft = a
	return b
i:
	m.StepsLeft = a
	return b
}
func Fn5266(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, k, f, l, n, o, p, q, g, h, r, s int32
	var d int64
	_ = p
	i = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	c = m.T0[i].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b
	return h
b:
	r = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	e = Fn5123(m, 4000)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	if l0 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
f:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	h = c
	goto d
e:
	m.StepsLeft = b - 1
	f = Fn5123(m, 4000)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	if f == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn5244(m, c, 1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn5126(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5293(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, P, d, u, f, g, h, Q, R, v, S, w, i, x, y, z int32
	var j, k, l, T, U, A, V, B, n, C, D, E, o, p, q, W int32
	var X, F, Y, G, r, H, I, s, J, Z, e, K, aa, ab, ac, ad int32
	var L, N, O, t int32
	c = 0
	P = m.G0
	d = P - 144
	m.G0 = d
	if l0 == c {
		t = c
		goto a
	}
	u = 8680763
	if base.B2i32(l0 == u)|0 != 0 {
		goto b
	}
	if l0 == 0 {
		goto g
	}
	f = l0
	g = u
	h = 16
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(Q)+uint32(_consts[96]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[96]))))
	w = R - S
	if w != 0 {
		x = w
		goto i
	}
	if h == 0 {
		goto b
	}
	i = 1
	if v != 0 {
		f = f + i
		g = g + i
		h = h - i
		goto h
	}
b:
	x = 0
i:
	y = x
j:
	if y == 0 {
		s = 16
		goto c
	}
	z = 8683442
	if base.B2i32(l0 == z)|0 != 0 {
		goto d
	}
	if l0 == 0 {
		goto k
	}
	j = l0
	k = z
	l = 7
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[96]))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(A)+uint32(_consts[96]))))
	B = U - V
	if B != 0 {
		C = B
		goto m
	}
	if l == 0 {
		goto d
	}
	n = 1
	if A != 0 {
		j = j + n
		k = k + n
		l = l - n
		goto l
	}
d:
	C = 0
m:
	D = C
n:
	if D == 0 {
		s = 7
		goto c
	}
	E = 8680984
	if base.B2i32(l0 == E)|0 != 0 {
		goto e
	}
	if l0 == 0 {
		goto o
	}
	o = l0
	p = E
	q = 5
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(W)+uint32(_consts[96]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(F)+uint32(_consts[96]))))
	G = X - Y
	if G != 0 {
		H = G
		goto q
	}
	if q == 0 {
		goto e
	}
	r = 1
	if F != 0 {
		o = o + r
		p = p + r
		q = q - r
		goto p
	}
e:
	H = 0
q:
	I = H
r:
	if I != 0 {
		e = c
		goto s
	}
	s = 5
c:
	m.StepsLeft = a - 1
	J = Fn5160(m, s+l0, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	if J == 0 {
		t = c
		goto a
	}
	e = J
s:
	if e != 0 {
		goto t
	}
	K = l0
u:
	m.StepsLeft = a - 1
	aa = Fn10672(m, K, d, 0)
	b = m.M
	a = m.StepsLeft
	ab = *(*int32)(unsafe.Add(b, uint32(d)+24))
	ac = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	if ab&61440 == 16384 {
		goto v
	}
	L = 1
w:
	N = 0
	if N <= aa {
		goto x
	}
	O = N
y:
	t = O
a:
	m.G0 = d + 144
	m.StepsLeft = a
	return t
g:
	y = -1
	goto j
k:
	D = -1
	goto n
o:
	I = -1
	goto r
f:
	m.StepsLeft = a
	return 0
t:
	K = e
	goto u
v:
	L = 2
	goto w
x:
	O = L
	goto y
}
func Fn5300(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, f, c, k, l, h, n, o, p, i, q, r, s, g, t int32
	var u, v, w, x, e int32
	_ = w
	j = m.G0
	d = j - 16
	m.G0 = d
	f = -1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		e = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l != 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn5240(m, l1, 1, d+12)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	w = Fn5244(m, c, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn5296(m, c, h, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = f
	goto b
d:
	m.StepsLeft = b - 1
	i = Fn5123(m, 4000)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if i != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
		v = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn5245(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	g = 0
	m.StepsLeft = b - 1
	Fn5484(m, g, g, g, 7, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn5376(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, d, c, k, l, n, f, o, h, i, p, q, r, s, g int32
	_ = k
	e = 0
	j = m.G0
	d = j - 16
	m.G0 = d
	if l0 == e {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if n&2 != 0 {
		goto d
	}
	h = e
	i = e
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	m.StepsLeft = b - 1
	Fn5115(m, p, 2897, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if r&2 != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = s
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
b:
	g = 0
	goto a
c:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	k = Fn5330(m, l0, c, 521, 2, c, c, c, c, 8746086, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		g = c
		goto a
	}
f:
	m.StepsLeft = b
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	h = f
	i = o
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = i
	goto h
}
func Fn5381(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, l, aJ, c, n, L, h, f, N, O, P, Q, R, S, T, o int32
	var U, p, V, W, q, X, Y, Z, aa, r, s, t, u, ab, ac, v int32
	var ad, ae, af, d, w, ag, aK, ah, aL, aM, aN, aO, aP, ai, x, y int32
	var aj, aQ, i, ak, j, g, al, am, an, ao, ap, aq, ar, z, as, A int32
	var at, au, B, av, aw, ax, ay, C, D, E, F, az, aA, G, aB, aC int32
	var aD, e, H, aE, aR, aF, aS, aT, aU, aV, aW, aG, I, J, aH, aX int32
	var k, K, aY, aZ int32
	_ = aY
	aI = m.G0
	l = aI - 16
	m.G0 = l
	if l0 == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aJ != 3 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if L == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if h != 0 {
		goto l
	}
m:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if ak == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(ak)+36))
	if j == 0 {
		goto g
	}
	g = 0
	if base.B2i32(j == g)|base.B2i32(c == g) != 0 {
		k = g
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if al == 0 {
		k = g
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)+16))
	an = base.I32_rotl(am, int32(15))
	ao = am ^ 15104
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ap != 0 {
		goto n
	}
	B = ao
	av = an
o:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = B * 81
	ay = 7
	C = 5
	D = base.I32_rotl(ax+base.I32_rotl(av+B*9, ay)*C, ay) * C
	E = D ^ ax + base.I32_rotl(D, int32(14))
	F = E ^ D + base.I32_rotl(E, int32(26))
	az = F ^ E + base.I32_rotl(F, C)
	aA = az ^ F + base.I32_rotl(az, int32(24))
	G = al - 1
	aB = aA & G
	aC = aw + aB*20
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		k = g
		goto b
	}
	e = aC
	H = 0
	aE = aD
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE != aA|-2147483648 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(aR == 0)|base.B2i32(aF != c) != 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aS != 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aT == 0 {
		goto i
	}
h:
	m.StepsLeft = b - 1
	aU = Fn10589(m, aF, c)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aV != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aW == 0 {
		goto i
	}
d:
	aG = H + (aB + 1)
	if aG&G != 0 {
		goto q
	}
	I = aw
r:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		k = g
		goto b
	}
	aH = H + 1
	if uint32(aH) <= uint32((aG-J)&G) {
		e = I
		H = aH
		aE = J
		goto p
	}
	k = g
b:
	if k != 0 {
		goto a
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	K = 0
	m.StepsLeft = b - 1
	aY = Fn5330(m, l1, n, 537, 2, c, K, K, K, 8744107, l)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto s
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return
l:
	f = 0
	if base.B2i32(h == f)|base.B2i32(c == f) != 0 {
		i = f
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N == 0 {
		i = f
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	P = base.I32_rotl(O, int32(15))
	Q = O ^ 15104
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if R != 0 {
		goto t
	}
	q = Q
	X = P
u:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = q * 81
	aa = 7
	r = 5
	s = base.I32_rotl(Z+base.I32_rotl(X+q*9, aa)*r, aa) * r
	t = s ^ Z + base.I32_rotl(s, int32(14))
	u = t ^ s + base.I32_rotl(t, int32(26))
	ab = u ^ t + base.I32_rotl(u, r)
	ac = ab ^ u + base.I32_rotl(ab, int32(24))
	v = N - 1
	ad = ac & v
	ae = Y + ad*20
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		i = f
		goto c
	}
	d = ae
	w = 0
	ag = af
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag != ac|-2147483648 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(aK == 0)|base.B2i32(ah != c) != 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aL != 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aM == 0 {
		goto k
	}
j:
	m.StepsLeft = b - 1
	aN = Fn10589(m, ah, c)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aO != 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aP == 0 {
		goto k
	}
e:
	ai = w + (ad + 1)
	if ai&v != 0 {
		goto w
	}
	x = Y
x:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		i = f
		goto c
	}
	aj = w + 1
	if uint32(aj) <= uint32((ai-y)&v) {
		d = x
		w = aj
		ag = y
		goto v
	}
	i = f
c:
	if i != 0 {
		goto a
	}
	goto m
t:
	S = R
	T = Q
	o = c + 1
	U = P
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = (T + S&255) * 9
	V = base.I32_rotl(p+U, int32(7)) * 5
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if W != 0 {
		S = W
		T = p
		o = o + 1
		U = V
		goto y
	}
	q = p
	X = V
	goto u
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = aQ
	goto c
k:
	goto z
w:
	x = d + 20
	goto x
n:
	aq = ap
	ar = ao
	z = c + 1
	as = an
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = (ar + aq&255) * 9
	at = base.I32_rotl(A+as, int32(7)) * 5
	au = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if au != 0 {
		aq = au
		ar = A
		z = z + 1
		as = at
		goto A
	}
	B = A
	av = at
	goto o
B:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = aX
	goto b
i:
	goto B
q:
	I = e + 20
	goto r
s:
	m.StepsLeft = b
	return
}
func Fn5421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, b, l, f, g, n, o, p, h, i, q, r, j int32
	var d int64
	e = 0
	k = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = c - 1
	b = m.T0[k].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	j = e
d:
	m.StepsLeft = c
	return j
a:
	m.StepsLeft = c
	return 0
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	if l1 == f {
		goto b
	}
	m.StepsLeft = c - 1
	g = Fn5021(m, l1, l2)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if g != 0 {
		goto b
	}
	h = e
	i = 12486676
e:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = h
	goto d
b:
	o = *(*int32)(unsafe.Add(a, _consts[97]))
	if o == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[98]))
	if p == 0 {
		goto g
	}
	h = b
	i = 12717928
	goto e
f:
	m.StepsLeft = c
	return b
g:
	m.StepsLeft = c
	return b
}
func Fn5446(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, e, k, f, l, g, n, o, h, p, q, r, s int32
	var d int64
	i = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	c = m.T0[i].(func(*base.Module, int32) int32)(m, 24)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 18
	m.StepsLeft = a - 1
	e = Fn5022(m, 8568525)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	if e != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	f = Fn5022(m, 8509289)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a
	return c
}
func Fn5504(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	k := m.M
	var l, e, f, c, n, o, d, g, p, q, a, h, i, j, r int32
	l = *(*int32)(unsafe.Add(k, uint32(l0)+24))
	e = base.I32_rotl(l, int32(15))
	f = l ^ 15104
	c = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		n = l1 + c
		o = int32(*(*uint8)(unsafe.Add(k, uint32(n))))
		if o == 0 {
			a = e
			h = f
			break
		}
		d = (f + o) * 9
		g = base.I32_rotl(d+e, int32(7)) * 5
		if c == -2 {
			a = g
			h = d
			break
		}
		p = int32(*(*uint8)(unsafe.Add(k, uint32(n+1))))
		if p == 0 {
			a = g
			h = d
			break
		}
		q = (d + p) * 9
		e = base.I32_rotl(q+g, int32(7)) * 5
		f = q
		c = c + 2
		continue
		break
	}
	i = a ^ h + base.I32_rotl(a, int32(14))
	j = a ^ i + base.I32_rotl(i, int32(26))
	r = j ^ i + base.I32_rotl(j, int32(5))
	m.StepsLeft = b
	return r ^ j + base.I32_rotl(r, int32(24)) | -2147483648
}
func Fn5652(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var b, e, l, i, j, f, n, d, g, o, h, k int32
	if l0 == 0 {
		goto b
	}
	b = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(c, uint32(b)+16))
	l = *(*int32)(unsafe.Add(c, uint32(b)+28))
	if e == l {
		goto d
	}
e:
	if e == 0 {
		goto f
	}
	i = e - 1
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = i
	j = i
g:
	f = *(*int32)(unsafe.Add(c, uint32(b)+8))
	if f <= 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(c, uint32(b)+20))
	d = f - 1
	g = n + f<<3 - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(c, uint32(g)))
	if o <= j {
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = d
	h = 1
	if uint32(h) < uint32(d+h) {
		d = d - h
		g = g - 8
		goto h
	}
a:
	k = *(*int32)(unsafe.Add(c, uint32(b)))
	if k != 0 {
		b = k
		goto c
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return -1
d:
	*(*int32)(unsafe.Add(c, uint32(b)+28)) = -1
	goto e
f:
	j = 0
	goto g
}
func Fn5653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, l, i, d, n, o, e, p, q, j, f, g, k int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h < c {
		goto b
	}
	if c <= 0 {
		goto c
	}
	if 178956970 < uint32(c) {
		goto a
	}
	i = 1
	d = int32(uint32(c+i)>>(uint(i)%32)) + c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	o = *(*int32)(unsafe.Add(a, _consts[99]))
	m.StepsLeft = b - 1
	e = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, d*12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = e
	f = q
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f + 1
	g = j + f*12
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	m.StepsLeft = b
	return 0
a:
	k = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	m.StepsLeft = b
	return k
b:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j = l
	f = h
	goto f
c:
	d = 10
	goto d
e:
	m.StepsLeft = b
	return 0
}
func Fn5670(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, n, f, o, c, g, p, h, q, d, i, r, s, t, j int32
	var u, v, k, w, x, y, z, A, B int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e != 0 {
		goto b
	}
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if c != 0 {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[A].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	l = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn5402(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
f:
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if g != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if h != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = a - 1
	Fn5402(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
j:
	q = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if 0 < q {
		goto l
	}
	k = h
m:
	w = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto k
l:
	d = 0
	i = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+36))
	s = *(*int32)(unsafe.Add(b, uint32(r+d)))
	m.StepsLeft = a - 1
	Fn5671(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = i + 1
	u = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if j < u {
		d = d + 4
		i = j
		goto n
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+36))
	k = v
	goto m
}
func Fn5714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, f, c, k, l, t, n, g, u, o, e, v, w, x, y int32
	var p, z, h, i, q, A, B, C, D, r, s int32
	j = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f == j {
		goto c
	}
	if f != 0 {
		goto g
	}
h:
	e = 0
b:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = e
	if e == 0 {
		goto c
	}
	if l1 == 0 {
		s = -1
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+8))
	x = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	Fn5706(m, l0, 26, w, x, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a
	return s
c:
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if 0 < p {
		goto i
	}
j:
	s = 0
	goto d
g:
	c = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if 20 < uint32(k) {
		e = c
		goto b
	}
	l = int32(1) << (uint(k) % 32)
	if l&1573248 != 0 {
		goto a
	}
	if l&24 == 0 {
		e = c
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+28)))
	if t&4 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if n == 0 {
		goto a
	}
	g = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch u {
	case 0:
		goto a
	default:
		e = c
		goto b
	case 9, 10, 13, 32:
		goto m
	}
n:
	goto h
a:
	o = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if o != 0 {
		c = o
		goto k
	}
	goto n
m:
	g = g + 1
	goto l
e:
	m.StepsLeft = a
	return 0
i:
	z = *(*int32)(unsafe.Add(b, uint32(d)+28))
	h = z
	i = j
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	if q != 0 {
		goto p
	}
	r = i + 1
	if p != r {
		h = h + 4
		i = r
		goto o
	}
	goto j
p:
	if l1 != 0 {
		goto q
	}
f:
	m.StepsLeft = a
	return i ^ -1
q:
	A = *(*int32)(unsafe.Add(b, uint32(q)+8))
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	C = *(*int32)(unsafe.Add(b, uint32(B)+8))
	m.StepsLeft = a - 1
	Fn5706(m, l0, 27, A, C, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	goto f
	goto f
}
func Fn5731(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var T, t, U, V, W, X, Y, f, d, u, v, w, x, y, z, A int32
	var g, B, h, C, D, i, E, F, G, H, j, k, l, n, I, J int32
	var o, K, L, N, c, p, O, Z, P, aa, ab, ac, ad, ae, Q, q int32
	var r, R, af, e, s, S, ag, ah, ai, aj int32
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+51)))
	if T&1 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if t == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if W != 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(b, uint32(t)+24))
	if f != 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5687(m, l1, ai, 1101, 8737394, l2, 0)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return
g:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5687(m, l1, U, 1, 8734987, l2, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
h:
	X = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5687(m, l1, X, 1, 8734927, l2, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	m.StepsLeft = a
	return
i:
	d = 0
	if base.B2i32(f == d)|base.B2i32(l2 == d) != 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if u == 0 {
		e = d
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)+16))
	w = base.I32_rotl(v, int32(15))
	x = v ^ 15104
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if y != 0 {
		goto j
	}
	i = x
	E = w
k:
	F = *(*int32)(unsafe.Add(b, uint32(f)))
	G = i * 81
	H = 7
	j = 5
	k = base.I32_rotl(G+base.I32_rotl(E+i*9, H)*j, H) * j
	l = k ^ G + base.I32_rotl(k, int32(14))
	n = l ^ k + base.I32_rotl(l, int32(26))
	I = n ^ l + base.I32_rotl(n, j)
	J = I ^ n + base.I32_rotl(I, int32(24))
	o = u - 1
	K = J & o
	L = F + K*20
	N = *(*int32)(unsafe.Add(b, uint32(L)))
	if N == 0 {
		e = d
		goto a
	}
	c = L
	p = 0
	O = N
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O != J|-2147483648 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(b, uint32(f)+12))
	P = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if base.B2i32(Z == 0)|base.B2i32(P != l2) != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if aa != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if ab == 0 {
		goto f
	}
e:
	m.StepsLeft = a - 1
	ac = Fn10589(m, P, l2)
	b = m.M
	a = m.StepsLeft
	if ac != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if ad != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if ae == 0 {
		goto f
	}
d:
	Q = p + (K + 1)
	if Q&o != 0 {
		goto m
	}
	q = F
n:
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r == 0 {
		e = d
		goto a
	}
	R = p + 1
	if uint32(R) <= uint32((Q-r)&o) {
		c = q
		p = R
		O = r
		goto l
	}
	e = d
a:
	if e != 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5687(m, l1, ag, 1101, 8737394, l2, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	m.StepsLeft = a
	return
j:
	z = y
	A = x
	g = l2 + 1
	B = w
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = (A + z&255) * 9
	C = base.I32_rotl(h+B, int32(7)) * 5
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D != 0 {
		z = D
		A = h
		g = g + 1
		B = C
		goto p
	}
	i = h
	E = C
	goto k
q:
	af = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = af
	goto a
f:
	goto q
m:
	q = c + 20
	goto n
o:
	s = l0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(s)+24)) = e
	S = *(*int32)(unsafe.Add(b, uint32(s)+44))
	if S != 0 {
		s = S
		goto r
	}
	goto b
	goto b
}
func Fn5781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, e, h, p, q, i, r, f, s, j, k, l, t, n, u int32
	var g, v, c int32
	d = 0
	o = m.G0
	e = o - 16
	m.G0 = e
	if l0 == d {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if h == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn5438(m, h, l1, e+12)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if j == 0 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if k == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn5022(m, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if n != 0 {
		goto e
	}
	g = 0
	m.StepsLeft = a - 1
	Fn5484(m, g, g, g, 1, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	c = 0
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if i != 0 {
		goto f
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5484(m, f, f, f, 1, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = a - 1
	Fn6013(m, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = a - 1
	Fn6013(m, n)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5788(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, d, l, i, n, j, o, k, p, e, q, r, s, t int32
	var c int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if g == 0 {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if h != 0 {
		goto d
	}
	d = g
e:
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch l - 1 {
	case 0, 1:
		goto f
	default:
	case 17:
		goto g
	}
	m.StepsLeft = a - 1
	r = Fn5789(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a
	return r
a:
	m.StepsLeft = a
	return c
f:
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	c = t
	goto a
g:
	i = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if i != 0 {
		c = i
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	j = Fn5506(m, n, 8443007, -1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if j != 0 {
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if k != 0 {
		goto h
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5484(m, e, e, e, 1, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return 0
d:
	d = h
	goto e
b:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn6013(m, k)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5813(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, k, e, l, f, n, o, p, g, q, r, s int32
	if l0 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, 140)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	base.MemoryFill(m, c+4, int32(0), int32(136))
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	k = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	e = m.T0[k].(func(*base.Module, int32) int32)(m, 12)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = e
	m.StepsLeft = a - 1
	g = Fn5499(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = g
	m.StepsLeft = a - 1
	r = Fn5506(m, g, l0, -1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = r
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	d = 0
	m.StepsLeft = a - 1
	Fn5484(m, d, d, d, 16, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	f = 0
	m.StepsLeft = a - 1
	Fn5484(m, f, f, f, 16, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+128)) = 0
	o = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5816(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, l, n, o, p, d, g, q, r, s, t, h, u, i, e int32
	var j, v, w, k, x, y, z int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if h != 0 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if k != 0 {
		goto k
	}
b:
	y = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f != 0 {
		goto l
	}
m:
	o = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[o].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
l:
	l = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[l].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto m
	}
a:
	m.StepsLeft = a
	return
e:
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	if g != 0 {
		goto n
	}
o:
	s = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
n:
	q = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto o
g:
	m.StepsLeft = a - 1
	Fn5102(m, h, 2980)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
i:
	e = i
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	v = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto p
	}
	goto j
k:
	m.StepsLeft = a - 1
	Fn5501(m, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5864(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var p, d, q, e, r, f, g, a, h, i, s, j, t, u, v, k int32
	var w, l, x, n, y, z, A, o int32
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(c, uint32(d)+12)) = 0
	q = *(*int32)(unsafe.Add(c, uint32(l0)))
	e = *(*int32)(unsafe.Add(c, uint32(l1)))
	if e == 1 {
		goto c
	}
	switch e - 1 {
	case 0, 3:
		g = 8487532
		goto d
	case 1:
		goto e
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 13:
		goto k
	case 14:
		goto l
	case 15:
		goto m
	case 16:
		goto n
	case 17:
		goto o
	case 21:
		goto p
	case 22:
		goto q
	case 23:
		goto r
	case 24:
		goto s
	case 25:
		goto t
	default:
	}
	switch e - 2000 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
f:
	g = 8414850
d:
	a = g
a:
	h = a
w:
	m.StepsLeft = b - 1
	i = Fn5036(m, q, h)
	c = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l0))) = i
	m.StepsLeft = b - 1
	j = Fn5036(m, i, 8707930)
	c = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l0))) = j
	m.StepsLeft = b - 1
	u = Fn5874(m, d+12, l1)
	c = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn5036(m, j, u)
	c = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l0))) = k
	m.StepsLeft = b - 1
	l = Fn5036(m, k, 8707931)
	c = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(l0))) = l
	n = *(*int32)(unsafe.Add(c, uint32(d)+12))
	if n != 0 {
		goto x
	}
	o = l
y:
	m.G0 = d + 16
	m.StepsLeft = b
	return o
c:
	r = *(*int32)(unsafe.Add(c, uint32(l1)+88))
	if r == 45 {
		goto z
	}
	f = 8487532
A:
	h = f
	goto w
z:
	f = 8487246
	goto A
v:
	a = 8488396
	goto a
u:
	a = 8567403
	goto a
e:
	a = 8687351
	goto a
r:
	a = 8412006
	goto a
q:
	a = 8411982
	goto a
p:
	a = 8412033
	goto a
s:
	a = 8556792
	goto a
j:
	a = 8691244
	goto a
i:
	a = 8692077
	goto a
h:
	a = 8692054
	goto a
o:
	a = 8491537
	goto a
m:
	a = 8487219
	goto a
n:
	a = 8487196
	goto a
l:
	a = 8491558
	goto a
t:
	a = 8541725
	goto a
k:
	a = 8491517
	goto a
g:
	a = 8487246
	goto a
b:
	m.StepsLeft = b
	return 0
x:
	y = *(*int32)(unsafe.Add(c, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, n)
	c = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(c, uint32(l0)))
	o = A
	goto y
}
func Fn5872(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, F, o, p, q, g, d, G, r, s, t, H, u, I, J int32
	var v, w, i, j, K, x, h, e, L, y, z, A, N, B, O, P int32
	var C, D, k, l, E, n int32
	if l1 != 0 {
		goto g
	}
h:
	n = 0
d:
	m.StepsLeft = b
	return n
g:
	f = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	switch F - 6 {
	case 0, 1, 2:
		goto j
	default:
	case 11:
		goto k
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E != 0 {
		f = E
		goto i
	}
	goto h
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != 0 {
		goto l
	}
m:
	k = 0
e:
	l = k
n:
	if l != 0 {
		n = l
		goto d
	}
	goto a
k:
	if l0 == c {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o&1 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o | 1
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q != 0 {
		goto p
	}
q:
	i = 0
f:
	j = i
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K ^ 1
	if j == 0 {
		goto a
	}
	n = j
	goto d
o:
	m.StepsLeft = b
	return f
p:
	g = q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	switch G - 6 {
	case 0, 1, 2:
		goto t
	default:
	case 11:
		goto u
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w != 0 {
		g = w
		goto s
	}
	goto q
t:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	v = Fn5872(m, l0, J)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		i = v
		goto f
	}
	goto b
u:
	if l0 == d {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if r&1 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == 0 {
		goto b
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r | t
	H = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	u = Fn5872(m, l0, H)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I ^ t
	if u == 0 {
		goto b
	}
	i = u
	goto f
v:
	j = g
	goto r
l:
	h = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	switch L - 6 {
	case 0, 1, 2:
		goto x
	default:
	case 11:
		goto y
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if D != 0 {
		h = D
		goto w
	}
	goto m
x:
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	C = Fn5872(m, l0, P)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		k = C
		goto e
	}
	goto c
y:
	if l0 == e {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if y&1 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == 0 {
		goto c
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y | A
	N = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	B = Fn5872(m, l0, N)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = O ^ A
	if B == 0 {
		goto c
	}
	k = B
	goto e
z:
	l = h
	goto n
}
func Fn5881(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, d, j, g, k, l, n, e, o, f, p, q int32
	h = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	c = m.T0[h].(func(*base.Module, int32) int32)(m, 204)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	base.MemoryFill(m, c+4, int32(0), int32(200))
	*(*int32)(unsafe.Add(b, uint32(c))) = 2
	m.StepsLeft = a - 1
	g = Fn5499(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+156)) = g
	if g == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	e = m.T0[n].(func(*base.Module, int32) int32)(m, 12)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+180)) = e
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
b:
	d = 0
	m.StepsLeft = a - 1
	Fn5484(m, d, d, d, 17, d)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn5815(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	f = 0
	m.StepsLeft = a - 1
	Fn5484(m, f, f, f, 16, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+180)) = 0
	m.StepsLeft = a - 1
	Fn5815(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn5980(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, l, f, c, d, g, n, o, p, q, r, s, t, h, u int32
	var v, w, x, y, i, j, z, A int32
	e = *(*int32)(unsafe.Add(a, _consts[100]))
	if e != 0 {
		goto b
	}
c:
	z = *(*int32)(unsafe.Add(a, _consts[101]))
	m.StepsLeft = b - 1
	Fn5102(m, z, 3017)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(e)+84))
	m.StepsLeft = b - 1
	Fn5806(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[100]))
	c = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if c != 0 {
		goto d
	}
	i = f
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = j
	*(*int32)(unsafe.Add(a, _consts[100])) = j
	goto c
a:
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[100]))
	i = y
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto h
	}
	h = d
i:
	u = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn5806(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = t
	goto i
}
func Fn5997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, G, H, d, x, i, y, j, k, l, e, z, n, o, I int32
	var p, A, q, B, C, D, r, E, s, t, u, f, F, v, w, g int32
	h = m.G0
	c = h + -64
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	G = Fn10564(m, h+-48, 43, 8679201, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = d + 1
	i = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	y = int32(*(*uint8)(unsafe.Add(b, _consts[102])))
	if base.B2i32(i == 0)|base.B2i32(i != y) != 0 {
		n = i
		o = y
		goto b
	}
	j = d + 2
	k = 8679801
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if e == 0 {
		n = e
		o = l
		goto b
	}
	z = 1
	if e == l {
		j = j + z
		k = k + z
		goto f
	}
	n = e
	o = l
b:
	if n-o != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+17))
	if I != 3157552 {
		goto c
	}
	g = 0
a:
	m.G0 = c - -64
	m.StepsLeft = a
	return g
e:
	m.StepsLeft = a
	return 0
c:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if p != A {
		goto g
	}
	if p == 45 {
		goto h
	}
	q = 1
i:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	C = G - 3
	if B != C {
		goto j
	}
	D = h + -48 | 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if base.B2i32(r == 0)|base.B2i32(r != E) != 0 {
		v = r
		w = E
		goto d
	}
	s = d + 2
	t = D + 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if f == 0 {
		v = f
		w = u
		goto d
	}
	F = 1
	if f == u {
		s = s + F
		t = t + F
		goto k
	}
	v = f
	w = u
d:
	g = (v - w) * q
	goto a
g:
	g = A - p
	goto a
h:
	q = -1
	goto i
j:
	g = (B - C) * q
	goto a
}
func Fn5999(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var h, c, b, p, i, j, q, g, k, d, r, l, n, o, e, s int32
	var t int32
	h = 0
	if l0 == h {
		goto b
	}
	c = h
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = l0 + c
	p = int32(*(*uint8)(unsafe.Add(f, uint32(b))))
	i = p - 9
	if int32(1)<<(uint(i)%32)&8388627 != 0 {
		goto d
	}
	j = 0
e:
	if j != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	q = Fn10596(m, b)
	f = m.M
	a = m.StepsLeft
	g = q + b
	k = g - 1
	if uint32(k) <= uint32(b) {
		e = g
		goto a
	}
	d = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	l = r - 9
	n = 0
	if base.B2i32(23 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&8388627 == n) == n {
		goto h
	}
	e = d + 1
a:
	if c|base.B2i32(e != g) == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	s = Fn5021(m, b, e-l0-c)
	f = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto j
	}
	m.StepsLeft = a
	return s
b:
	m.StepsLeft = a
	return 0
d:
	j = base.B2i32(uint32(i) <= 23)
	goto e
f:
	c = c + 1
	goto c
h:
	o = d - 1
	if uint32(b) < uint32(o) {
		d = o
		goto g
	}
	e = b + 1
	goto a
i:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return 0
}
func Fn6028(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var j, e, k, c, l, n, h, g, i, a, f, o int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(d, uint32(l0)+36))
	m.StepsLeft = b - 1
	c = Fn6027(m, k, l1)
	d = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	switch c - 1524 {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto d
	case 19:
		g = 2
		goto e
	default:
	}
	if c == 0 {
		goto b
	}
	if c != 1500 {
		goto d
	}
g:
	n = *(*int32)(unsafe.Add(d, uint32(l0)+104))
	if n != 0 {
		goto h
	}
	h = 1
i:
	g = h
e:
	switch c - 1 {
	case 0:
		goto j
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		i = 8536861
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	case 20:
		goto u
	case 22:
		goto v
	case 23:
		goto w
	case 24:
		goto x
	case 31:
		goto y
	case 32:
		goto z
	case 33:
		goto A
	case 35, 36:
		goto B
	case 37:
		goto C
	case 38:
		goto D
	case 42:
		goto E
	case 43:
		goto F
	case 45:
		goto G
	case 47:
		goto H
	case 48:
		goto I
	case 49:
		goto J
	case 50:
		goto K
	case 51:
		goto L
	case 53:
		goto M
	case 54:
		goto N
	case 55:
		goto O
	case 56:
		goto P
	case 58:
		goto Q
	case 59:
		goto R
	case 60:
		goto S
	case 61:
		goto T
	case 63:
		goto U
	case 66:
		goto V
	case 68:
		goto W
	case 69:
		goto X
	case 70:
		goto Y
	case 72:
		goto Z
	case 73:
		goto aa
	case 74:
		goto ab
	case 77:
		goto ac
	case 78:
		goto ad
	case 79:
		goto ae
	case 80:
		goto af
	case 81:
		goto ag
	case 82:
		goto ah
	case 83:
		goto ai
	case 84:
		goto aj
	case 85:
		goto ak
	case 87:
		goto al
	case 88:
		goto am
	case 91:
		goto an
	case 94:
		goto ao
	case 95:
		goto ap
	case 109:
		goto aq
	case 113:
		goto ar
	case 114:
		goto f
	case 115:
		goto as
	case 116:
		goto at
	case 117:
		goto au
	default:
	}
	switch c - 1500 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	case 4:
		goto az
	case 5:
		goto aA
	case 6:
		goto aB
	case 7:
		goto aC
	case 8:
		goto aD
	case 9:
		goto aE
	case 10:
		goto aF
	case 11:
		goto aG
	case 12:
		goto aH
	case 13:
		goto aI
	case 14:
		goto aJ
	case 15:
		goto f
	case 16:
		goto aK
	case 17:
		goto aL
	case 18:
		goto aM
	case 19:
		goto aN
	case 20:
		goto aO
	case 21:
		goto aP
	case 22:
		goto aQ
	case 23:
		goto aR
	case 24:
		goto aS
	case 25:
		goto aT
	case 26:
		goto aU
	case 27:
		goto aV
	case 28:
		goto aW
	case 29:
		goto aX
	case 30:
		goto aY
	case 31:
		goto aZ
	case 32:
		goto a0
	case 33:
		goto a1
	case 34:
		goto a2
	case 35:
		goto a3
	case 36:
		goto a4
	case 37:
		goto a5
	case 38:
		goto a6
	case 39:
		goto a7
	case 40:
		goto a8
	case 41:
		goto a9
	case 42:
		goto ba
	case 43:
		goto bb
	case 44:
		goto bc
	case 45:
		goto bd
	case 46:
		goto be
	case 47:
		goto bf
	case 48:
		goto bg
	case 49:
		goto bh
	case 50:
		goto bi
	case 51:
		goto bj
	case 52:
		goto bk
	case 53:
		goto bl
	case 54:
		goto bm
	case 55:
		goto bn
	case 56:
		goto bo
	case 57:
		goto bp
	default:
	}
k:
	i = 8561202
n:
	a = i
a:
	f = 0
	*(*int32)(unsafe.Add(d, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(d, uint32(e))) = a
	m.StepsLeft = b - 1
	Fn6015(m, l0, 8, c, g, f, f, f, f, 8736387, e)
	d = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
d:
	g = 3
	goto e
c:
	m.StepsLeft = b
	return
h:
	h = 2
	goto i
bp:
	a = 8509094
	goto a
bo:
	a = 8395357
	goto a
bn:
	a = 8541695
	goto a
bm:
	a = 8541710
	goto a
bl:
	a = 8513568
	goto a
bk:
	a = 8587074
	goto a
bj:
	a = 8582616
	goto a
bi:
	a = 8423195
	goto a
bh:
	a = 8466188
	goto a
bg:
	a = 8510071
	goto a
bf:
	a = 8404284
	goto a
be:
	a = 8466202
	goto a
bd:
	a = 8466161
	goto a
bc:
	a = 8465729
	goto a
bb:
	a = 8390632
	goto a
ba:
	a = 8514525
	goto a
a9:
	a = 8404418
	goto a
a8:
	a = 8435876
	goto a
a7:
	a = 8514844
	goto a
a6:
	a = 8506699
	goto a
a5:
	a = 8560064
	goto a
a4:
	a = 8549817
	goto a
a3:
	a = 8578995
	goto a
a2:
	a = 8435398
	goto a
a1:
	a = 8491011
	goto a
a0:
	a = 8580056
	goto a
aZ:
	a = 8389756
	goto a
aY:
	a = 8392452
	goto a
aX:
	a = 8581155
	goto a
aW:
	a = 8568055
	goto a
aV:
	a = 8569219
	goto a
aU:
	a = 8558029
	goto a
aT:
	a = 8465648
	goto a
aS:
	a = 8392282
	goto a
aR:
	a = 8568079
	goto a
aQ:
	a = 8506626
	goto a
aP:
	a = 8523187
	goto a
aO:
	a = 8518534
	goto a
aN:
	a = 8444569
	goto a
aM:
	a = 8450232
	goto a
aL:
	a = 8392578
	goto a
aK:
	a = 8465629
	goto a
aJ:
	a = 8510521
	goto a
aI:
	a = 8435376
	goto a
aH:
	a = 8560187
	goto a
aG:
	a = 8435474
	goto a
aF:
	a = 8431040
	goto a
aE:
	a = 8465987
	goto a
aD:
	a = 8596379
	goto a
aC:
	a = 8448591
	goto a
aB:
	a = 8593569
	goto a
aA:
	a = 8391779
	goto a
az:
	a = 8561251
	goto a
ay:
	a = 8462345
	goto a
ax:
	a = 8557857
	goto a
aw:
	a = 8594437
	goto a
av:
	a = 8466413
	goto a
q:
	a = 8470357
	goto a
y:
	a = 8529055
	goto a
at:
	a = 8390663
	goto a
as:
	a = 8451822
	goto a
f:
	a = 8415225
	goto a
ar:
	a = 8596455
	goto a
af:
	a = 8528733
	goto a
aq:
	a = 8523205
	goto a
ap:
	a = 8494748
	goto a
ak:
	a = 8514176
	goto a
aj:
	a = 8596998
	goto a
m:
	a = 8415494
	goto a
l:
	a = 8389776
	goto a
ac:
	a = 8704950
	goto a
ad:
	a = 8553600
	goto a
z:
	a = 8718239
	goto a
A:
	a = 8707803
	goto a
ab:
	a = 8707440
	goto a
aa:
	a = 8572085
	goto a
S:
	a = 8582693
	goto a
v:
	a = 8707457
	goto a
ag:
	a = 8550141
	goto a
P:
	a = 8582332
	goto a
O:
	a = 8589205
	goto a
Q:
	a = 8588367
	goto a
ao:
	a = 8581964
	goto a
R:
	a = 8422340
	goto a
au:
	a = 8422480
	goto a
ah:
	a = 8582257
	goto a
Z:
	a = 8707427
	goto a
u:
	a = 8422419
	goto a
N:
	a = 8582411
	goto a
M:
	a = 8582449
	goto a
W:
	a = 8582294
	goto a
L:
	a = 8582371
	goto a
K:
	a = 8491178
	goto a
V:
	a = 8491138
	goto a
J:
	a = 8491096
	goto a
an:
	a = 8577371
	goto a
ai:
	a = 8589123
	goto a
I:
	a = 8491580
	goto a
H:
	a = 8544582
	goto a
U:
	a = 8553812
	goto a
G:
	a = 8553188
	goto a
ae:
	a = 8690984
	goto a
Y:
	a = 8524269
	goto a
X:
	a = 8524420
	goto a
T:
	a = 8412874
	goto a
F:
	a = 8582514
	goto a
E:
	a = 8582484
	goto a
C:
	a = 8447071
	goto a
D:
	a = 8582590
	goto a
al:
	a = 8422377
	goto a
B:
	a = 8582561
	goto a
am:
	a = 8478844
	goto a
x:
	a = 8707482
	goto a
w:
	a = 8553465
	goto a
t:
	a = 8522376
	goto a
s:
	a = 8522346
	goto a
r:
	a = 8415439
	goto a
j:
	a = 8466106
	goto a
p:
	a = 8537388
	goto a
o:
	a = 8536896
	goto a
}
func Fn6040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var u, e, f, v, d, w, o, h, i, j, x, y, p, z, q, k int32
	var r, s, t, a, g, A, B, C, l, D, E, n int32
	u = m.G0
	e = u - 16
	m.G0 = e
	if l0 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	f = Fn6035(m, l2, l0, l1)
	c = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if f != 0 {
		goto h
	}
	d = l0
i:
	if l2 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(c, uint32(l2)+361)))
	if w&8 == 0 {
		goto c
	}
	o = 8682348
	if base.B2i32(d == o)|0 != 0 {
		goto d
	}
	if d == 0 {
		goto j
	}
	h = d
	i = o
	j = 6
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	y = int32(*(*uint8)(unsafe.Add(c, uint32(x)+uint32(_consts[96]))))
	p = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	z = int32(*(*uint8)(unsafe.Add(c, uint32(p)+uint32(_consts[96]))))
	q = y - z
	if q != 0 {
		r = q
		goto l
	}
	if j == 0 {
		goto d
	}
	k = 1
	if p != 0 {
		h = h + k
		i = i + k
		j = j - k
		goto k
	}
d:
	r = 0
l:
	s = r
m:
	if s != 0 {
		goto c
	}
	switch int32(1542) {
	case 0:
		goto n
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		t = 8536861
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 17:
		goto v
	case 18:
		goto w
	case 19:
		goto x
	case 20:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 31:
		goto C
	case 32:
		goto D
	case 33:
		goto E
	case 35, 36:
		goto F
	case 37:
		goto G
	case 38:
		goto H
	case 42:
		goto I
	case 43:
		goto J
	case 45:
		goto K
	case 47:
		goto L
	case 48:
		goto M
	case 49:
		goto N
	case 50:
		goto O
	case 51:
		goto P
	case 53:
		goto Q
	case 54:
		goto R
	case 55:
		goto S
	case 56:
		goto T
	case 58:
		goto U
	case 59:
		goto V
	case 60:
		goto W
	case 61:
		goto X
	case 63:
		goto Y
	case 66:
		goto Z
	case 68:
		goto aa
	case 69:
		goto ab
	case 70:
		goto ac
	case 72:
		goto ad
	case 73:
		goto ae
	case 74:
		goto af
	case 77:
		goto ag
	case 78:
		goto ah
	case 79:
		goto ai
	case 80:
		goto aj
	case 81:
		goto ak
	case 82:
		goto al
	case 83:
		goto am
	case 84:
		goto an
	case 85:
		goto ao
	case 87:
		goto ap
	case 88:
		goto aq
	case 91:
		goto ar
	case 94:
		goto as
	case 95:
		goto at
	case 109:
		goto au
	case 113:
		goto av
	case 114:
		goto e
	case 115:
		goto aw
	case 116:
		goto ax
	case 117:
		goto ay
	default:
	}
	switch int32(43) {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto aE
	case 6:
		goto aF
	case 7:
		goto aG
	case 8:
		goto aH
	case 9:
		goto aI
	case 10:
		goto aJ
	case 11:
		goto aK
	case 12:
		goto aL
	case 13:
		goto aM
	case 14:
		goto aN
	case 15:
		goto e
	case 16:
		goto aO
	case 17:
		goto aP
	case 18:
		goto aQ
	case 19:
		goto aR
	case 20:
		goto aS
	case 21:
		goto aT
	case 22:
		goto aU
	case 23:
		goto aV
	case 24:
		goto aW
	case 25:
		goto aX
	case 26:
		goto aY
	case 27:
		goto aZ
	case 28:
		goto a0
	case 29:
		goto a1
	case 30:
		goto a2
	case 31:
		goto a3
	case 32:
		goto a4
	case 33:
		goto a5
	case 34:
		goto a6
	case 35:
		goto a7
	case 36:
		goto a8
	case 37:
		goto a9
	case 38:
		goto ba
	case 39:
		goto bb
	case 40:
		goto bc
	case 41:
		goto bd
	case 42:
		goto be
	case 43:
		goto bf
	case 44:
		goto bg
	case 45:
		goto bh
	case 46:
		goto bi
	case 47:
		goto bj
	case 48:
		goto bk
	case 49:
		goto bl
	case 50:
		goto bm
	case 51:
		goto bn
	case 52:
		goto bo
	case 53:
		goto bp
	case 54:
		goto bq
	case 55:
		goto br
	case 56:
		goto bs
	case 57:
		goto bt
	default:
	}
o:
	t = 8561202
r:
	a = t
a:
	*(*int32)(unsafe.Add(c, uint32(e)+4)) = a
	*(*int32)(unsafe.Add(c, uint32(e))) = d
	g = 0
	m.StepsLeft = b - 1
	Fn6015(m, l2, 8, 1543, 2, d, g, g, g, 8735943, e)
	c = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	l = g
bu:
	if f == 0 {
		n = l
		goto f
	}
	D = *(*int32)(unsafe.Add(c, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, f)
	c = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	n = l
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return n
g:
	n = 0
	goto f
b:
	m.StepsLeft = b
	return 0
h:
	d = f
	goto i
c:
	m.StepsLeft = b - 1
	B = Fn6039(m, l2, d)
	c = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	l = B
	goto bu
j:
	s = -1
	goto m
bt:
	a = 8509094
	goto a
bs:
	a = 8395357
	goto a
br:
	a = 8541695
	goto a
bq:
	a = 8541710
	goto a
bp:
	a = 8513568
	goto a
bo:
	a = 8587074
	goto a
bn:
	a = 8582616
	goto a
bm:
	a = 8423195
	goto a
bl:
	a = 8466188
	goto a
bk:
	a = 8510071
	goto a
bj:
	a = 8404284
	goto a
bi:
	a = 8466202
	goto a
bh:
	a = 8466161
	goto a
bg:
	a = 8465729
	goto a
bf:
	a = 8390632
	goto a
be:
	a = 8514525
	goto a
bd:
	a = 8404418
	goto a
bc:
	a = 8435876
	goto a
bb:
	a = 8514844
	goto a
ba:
	a = 8506699
	goto a
a9:
	a = 8560064
	goto a
a8:
	a = 8549817
	goto a
a7:
	a = 8578995
	goto a
a6:
	a = 8435398
	goto a
a5:
	a = 8491011
	goto a
a4:
	a = 8580056
	goto a
a3:
	a = 8389756
	goto a
a2:
	a = 8392452
	goto a
a1:
	a = 8581155
	goto a
a0:
	a = 8568055
	goto a
aZ:
	a = 8569219
	goto a
aY:
	a = 8558029
	goto a
aX:
	a = 8465648
	goto a
aW:
	a = 8392282
	goto a
aV:
	a = 8568079
	goto a
aU:
	a = 8506626
	goto a
aT:
	a = 8523187
	goto a
aS:
	a = 8518534
	goto a
aR:
	a = 8444569
	goto a
aQ:
	a = 8450232
	goto a
aP:
	a = 8392578
	goto a
aO:
	a = 8465629
	goto a
aN:
	a = 8510521
	goto a
aM:
	a = 8435376
	goto a
aL:
	a = 8560187
	goto a
aK:
	a = 8435474
	goto a
aJ:
	a = 8431040
	goto a
aI:
	a = 8465987
	goto a
aH:
	a = 8596379
	goto a
aG:
	a = 8448591
	goto a
aF:
	a = 8593569
	goto a
aE:
	a = 8391779
	goto a
aD:
	a = 8561251
	goto a
aC:
	a = 8462345
	goto a
aB:
	a = 8557857
	goto a
aA:
	a = 8594437
	goto a
az:
	a = 8466413
	goto a
u:
	a = 8470357
	goto a
C:
	a = 8529055
	goto a
ax:
	a = 8390663
	goto a
aw:
	a = 8451822
	goto a
e:
	a = 8415225
	goto a
av:
	a = 8596455
	goto a
aj:
	a = 8528733
	goto a
au:
	a = 8523205
	goto a
at:
	a = 8494748
	goto a
ao:
	a = 8514176
	goto a
an:
	a = 8596998
	goto a
q:
	a = 8415494
	goto a
p:
	a = 8389776
	goto a
ag:
	a = 8704950
	goto a
ah:
	a = 8553600
	goto a
D:
	a = 8718239
	goto a
E:
	a = 8707803
	goto a
af:
	a = 8707440
	goto a
ae:
	a = 8572085
	goto a
W:
	a = 8582693
	goto a
z:
	a = 8707457
	goto a
ak:
	a = 8550141
	goto a
T:
	a = 8582332
	goto a
S:
	a = 8589205
	goto a
U:
	a = 8588367
	goto a
as:
	a = 8581964
	goto a
V:
	a = 8422340
	goto a
ay:
	a = 8422480
	goto a
al:
	a = 8582257
	goto a
ad:
	a = 8707427
	goto a
y:
	a = 8422419
	goto a
R:
	a = 8582411
	goto a
Q:
	a = 8582449
	goto a
aa:
	a = 8582294
	goto a
P:
	a = 8582371
	goto a
O:
	a = 8491178
	goto a
Z:
	a = 8491138
	goto a
N:
	a = 8491096
	goto a
ar:
	a = 8577371
	goto a
am:
	a = 8589123
	goto a
M:
	a = 8491580
	goto a
L:
	a = 8544582
	goto a
Y:
	a = 8553812
	goto a
K:
	a = 8553188
	goto a
ai:
	a = 8690984
	goto a
ac:
	a = 8524269
	goto a
ab:
	a = 8524420
	goto a
X:
	a = 8412874
	goto a
J:
	a = 8582514
	goto a
I:
	a = 8582484
	goto a
G:
	a = 8447071
	goto a
H:
	a = 8582590
	goto a
ap:
	a = 8422377
	goto a
F:
	a = 8582561
	goto a
aq:
	a = 8478844
	goto a
B:
	a = 8707482
	goto a
A:
	a = 8553465
	goto a
x:
	a = 8522376
	goto a
w:
	a = 8522346
	goto a
v:
	a = 8415439
	goto a
n:
	a = 8466106
	goto a
t:
	a = 8537388
	goto a
s:
	a = 8536896
	goto a
}
func Fn6125(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, e, c, f, l, g, h int32
	if l0 == 0 {
		m.StepsLeft = b
		return
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		if l0 == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
			d = l1 & 256
			*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(d)>>8) == 0)
			j = *(*int32)(unsafe.Add(a, uint32(l0)+360))
			*(*int32)(unsafe.Add(a, uint32(l0)+360)) = j&6889572 | l1&74000869
			if d != 0 {
				k = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*int32)(unsafe.Add(a, uint32(k)+72)) = 2855
			} else {
			}
			if l1&524288 == 0 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+296))
				if e == 0 {
				} else {
					m.StepsLeft = b - 1
					Fn5503(m, e, 0)
					a = m.M
					b = m.StepsLeft
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
		}
		m.StepsLeft = b
		return
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = l1 & c
	f = int32(uint32(l1) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f & c
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = int32(uint32(l1)>>7) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = int32(uint32(l1)>>4) & c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l&8087648 | l1&133921791
	g = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = f&6 | int32(uint32(l1)>>24)&g
	h = l1 ^ -1
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = int32(uint32(h)>>12) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = int32(uint32(h)>>(uint(g)%32)) & c
	m.StepsLeft = b
	return
}
func Fn6147(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, e, j, k, l, n, d, o, f, p, q, r int32
	var g int64
	h = *(*int32)(unsafe.Add(a, _consts[103]))
	if h != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return 0
d:
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	e = i - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn708(m, 12718412)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[105]))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, _consts[106])) = g
	*(*int64)(unsafe.Add(a, _consts[103])) = g
	*(*int32)(unsafe.Add(a, _consts[105])) = 0
	goto e
f:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn4369(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6150(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, c, h, i, e, j, f, k, l, n, o int32
	g = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if g == 0 {
		goto c
	}
d:
	d = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = d
	*(*int32)(unsafe.Add(a, _consts[113])) = d
	*(*int32)(unsafe.Add(a, _consts[114])) = 0
	c = *(*int32)(unsafe.Add(a, _consts[115]))
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[116])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[117]))
	if f != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn5485(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, _consts[108])) = 0
	*(*int32)(unsafe.Add(a, _consts[109])) = 2901
	*(*int32)(unsafe.Add(a, _consts[110])) = 0
	*(*int32)(unsafe.Add(a, _consts[111])) = 0
	goto d
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if h&64 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	e = i - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[115])) = 0
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn72(m, f)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	Fn4930(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 0
	goto h
}
func Fn6176(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, g, r, s, t, h, d, i, e, u, v, w, x int32
	var y, z, j, k, f, l, n int32
	_ = x
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[117]))
	if g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	s = Fn4508(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	h = *(*int32)(unsafe.Add(a, _consts[117]))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = d
	if d != 0 {
		goto e
	}
	i = 0
f:
	e = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[118]))
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6175(m, c, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	x = Fn4551(m, w, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[117]))
	j = z + 24
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	if f != 0 {
		goto i
	}
	l = 0
j:
	n = l
k:
	e = n
	goto g
e:
	i = d + 8
	goto f
h:
	n = 0
	goto k
i:
	l = f + 8
	goto j
}
func Fn6178(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, p, d, q, h, i, r, j, k, l, n, s, c, t int32
	var u, o int32
	_ = t
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto c
	}
	d = 1
	if e == 0 {
		c = d
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch q - 2 {
	case 0:
		goto d
	case 1:
		c = d
		goto a
	default:
	}
	h = l0 + 48
	m.StepsLeft = a - 1
	i = Fn693(m, h, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if i != 2 {
		goto e
	}
	j = h
	k = 9
	l = 2
	n = d
f:
	m.StepsLeft = a - 1
	Fn672(m, k, n, 0, l, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	t = 12718432
	u = int32(*(*uint8)(unsafe.Add(b, _consts[119])))
	*(*uint8)(unsafe.Add(b, _consts[119])) = uint8(c)
	if u != 0 {
		goto g
	}
	o = 2
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	m.StepsLeft = a
	return
e:
	c = base.B2i32(i != 0)
	goto a
d:
	c = 0
	goto a
c:
	f = 1
	g = 0
	m.StepsLeft = a - 1
	Fn671(m, g, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		j = g
		k = f
		l = 0
		n = 0
		goto f
	}
b:
	m.StepsLeft = a
	return
g:
	o = 3
	goto h
}
func Fn6186(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, d, h, i, j, k, l, n, o, p, q, r int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch c - 9 {
	case 0, 4:
		goto b
	case 1, 2, 3:
		goto d
	default:
	}
	if c != 5 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6155(m, l0)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f != 0 {
		goto b
	}
f:
	m.StepsLeft = a - 1
	Fn6156(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	if c != 18 {
		goto g
	}
h:
	if c != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if h != 2 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5353(m, d, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn6153(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l == 1 {
		goto i
	}
e:
	m.StepsLeft = a - 1
	Fn6155(m, l0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	Fn6155(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g != 0 {
		goto j
	}
	goto h
i:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	m.StepsLeft = a - 1
	Fn6153(m, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, h, l, i, b, n, g, j, e, o, k, f int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if h == c {
		f = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = base.B2i32(h != 123) | base.B2i32(l != 36)
	if i != 0 {
		goto b
	}
	b = d + 1
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	g = (n - 48) & 255
	if 9 < uint32(g) {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 9 < uint32((j-48)&255) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g*10 + j - 48
	e = b + 3
e:
	if i != 0 {
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != 125 {
		f = c
		goto a
	}
	k = e + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	f = 1
a:
	return f
b:
	b = d
	goto c
d:
	e = b + 2
	goto e
f:
	k = e
	goto g
}
func Fn6299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, d, k, e, g, l, n, h, o, p, q, r, f int32
	i = *(*int32)(unsafe.Add(b, _consts[120]))
	j = *(*int32)(unsafe.Add(b, _consts[121]))
	c = j
	d = i * 24
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, _consts[122]))
	m.StepsLeft = a - 1
	Fn6200(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[122])) = 0
	m.StepsLeft = a - 1
	Fn4647(m, 12718560)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, 12718576)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, _consts[123])) = f
	*(*int32)(unsafe.Add(b, _consts[124])) = f
	m.StepsLeft = a
	return f
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if k == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	g = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if g == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	Fn6300(m, g, l+1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 0
b:
	h = 24
	c = c + h
	d = d - h
	goto c
a:
	m.StepsLeft = a
	return 0
}
func Fn6301(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, i, k, e, l, f, j, n, g, o, h, p, q, r, s int32
	var t, u, v int32
	d = m.G0
	c = d + -64
	m.G0 = c
	i = 11
	m.StepsLeft = a - 1
	k = Fn6256(m, i, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn10607(m, k+1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn6256(m, i, e)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	f = 0
c:
	j = 10
	m.StepsLeft = a - 1
	n = Fn6256(m, j, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn10607(m, n+1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn6256(m, j, g)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn10608(m, g)
	b = m.M
	a = m.StepsLeft
	h = 0
e:
	m.StepsLeft = a - 1
	Fn1393(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8594288
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8409232
	m.StepsLeft = a - 1
	Fn1396(m, 2, d+-16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8494946
	m.StepsLeft = a - 1
	Fn1396(m, 2, d+-32)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10608(m, f)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8495016
	m.StepsLeft = a - 1
	Fn1396(m, 2, d+-48)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10608(m, h)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8496773
	*(*int32)(unsafe.Add(b, uint32(c))) = 8409062
	m.StepsLeft = a - 1
	Fn1396(m, 2, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1395(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1449(m, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.G0 = c - -64
	m.StepsLeft = a
	return
b:
	f = e
	goto c
d:
	h = g
	goto e
a:
	m.StepsLeft = a
	return
}
func Fn6311(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, i, j, e, k, l, f, g, n, o, p, q, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	if b == 16 {
		goto a
	}
	if b < 8 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(g+n))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125])))
	h = q - 8
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = h
b:
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))))
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(l)
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))) = uint16(f)
	h = f
	goto c
}
func Fn6326(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, f, h, d, i, j, e, k, l, n, o int32
	_ = n
	g = m.G0
	c = g - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	if f != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+104)) = l1
	if base.B2i32(l2 == 0)|base.B2i32(l1 == -4) != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	i = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	j = Fn10596(m, l2)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn10607(m, i+j+3)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = e
	if e == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn10596(m, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8723688
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	n = Fn10564(m, e, k+l+3, 8454543, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto e
	}
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	if h != -4 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = 0
	goto c
f:
	m.StepsLeft = a - 1
	Fn10608(m, f)
	b = m.M
	a = m.StepsLeft
	goto g
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+104)) = -4
	goto a
e:
	m.StepsLeft = a
	return
}
func Fn6353(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, n, o, c, p, q, r, d, s, t, e int32
	var u, f int32
	g = *(*int32)(unsafe.Add(b, _consts[128]))
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, _consts[129])))
	if h != 1 {
		f = 0
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[130])))
	if i != 7 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(b, _consts[131]))
	m.StepsLeft = a - 1
	c = Fn4501(m, o, 8639740, 20)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if p != 6 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	d = r + 16
	m.StepsLeft = a - 1
	s = Fn10604(m, d, 8479315)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	t = Fn10604(m, d, 8540593)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto a
	}
	e = 15
i:
	*(*int32)(unsafe.Add(b, _consts[128])) = e
a:
	u = *(*int32)(unsafe.Add(b, _consts[128]))
	f = u
c:
	m.StepsLeft = a
	return f
d:
	j = *(*int32)(unsafe.Add(b, _consts[8]))
	k = *(*int32)(unsafe.Add(b, uint32(j)+292))
	m.StepsLeft = a - 1
	l = Fn4769(m, k)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto a
	}
	goto e
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn4664(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto g
h:
	e = 31
	goto i
}
func Fn6449(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, n, f, g, o, p, h, q, d, r, s, i int32
	var t, u, v, w, x, y, z int32
	_, _ = v, y
	j = m.G0
	c = j - 16
	m.G0 = c
	m.StepsLeft = b - 1
	k = Fn4385(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn4533(m, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = l0 - 16
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto b
	}
	d = g
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if r&64 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	i = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+92))
	m.StepsLeft = b - 1
	v = Fn4537(m, e, u, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	x = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	m.StepsLeft = b - 1
	y = Fn4544(m, e, 8559478, 5, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.G0 = c + 16
		m.StepsLeft = b
		return e
	}
a:
	m.StepsLeft = b
	return 0
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	p = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	m.StepsLeft = b - 1
	h = Fn6416(m, o, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	d = h
	goto c
d:
	i = 6
	goto e
}
func Fn6492(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, e, f, o, g, h, p, q, i, r, d, s, t int32
	var j, u, v, w, x int32
	_ = w
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	f = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = e - 16
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto c
	}
	d = h
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	j = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+92))
	m.StepsLeft = b - 1
	w = Fn4537(m, f, v, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(e-8)))
	q = *(*int32)(unsafe.Add(a, uint32(e-12)))
	m.StepsLeft = b - 1
	i = Fn6416(m, p, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	d = i
	goto d
e:
	j = 6
	goto f
}
func Fn6494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, d, c, u, k, l, g, h, n, o, v, w, p, e, q int32
	var f, r, x, s, y, t, z, A, B, C int32
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if i == 8 {
		goto b
	}
	t = i
c:
	switch t&255 - 1 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 5:
		goto f
	}
	m.StepsLeft = a - 1
	B = Fn696(m, l0, l3, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	m.StepsLeft = a
	return B - 1
d:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	m.StepsLeft = a
	return -1
f:
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = A
	m.StepsLeft = a
	return 0
e:
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l3))) = z
	m.StepsLeft = a
	return 0
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(j)+16))
	c = *(*int32)(unsafe.Add(b, _consts[132]))
	if d != c {
		goto h
	}
	s = j
i:
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	m.StepsLeft = a
	return 0
j:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	t = y
	goto c
h:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if u&1 != 0 {
		goto k
	}
	p = d
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(p)+8))
	q = base.B2i32(e == c)
	if e == c {
		f = q
		goto a
	}
	if e != 0 {
		p = e
		goto l
	}
	f = q
a:
	r = f
m:
	if r == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = x
	goto i
k:
	k = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if k == 0 {
		goto n
	}
	l = k + 1
	g = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = l - 1
	n = 0
	o = base.B2i32(h != n)
	if h == n {
		f = o
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+288))
	w = *(*int32)(unsafe.Add(b, uint32(v+g)))
	if w != c {
		l = h
		g = g + 4
		goto o
	}
	f = o
	goto a
n:
	r = 0
	goto m
g:
	m.StepsLeft = a
	return 0
}
func Fn6497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, g, h, p, i, e, q, r, s, t, f, u, v, c, w int32
	var x, j, y, z, k, l, n int32
	o = m.G0
	d = o - 16
	m.G0 = d
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g == 10 {
		goto d
	}
	i = l0
	e = g
e:
	if e == 0 {
		goto f
	}
	if e == 8 {
		goto g
	}
	m.StepsLeft = b - 1
	t = Fn667(m, e)
	a = m.M
	b = m.StepsLeft
	f = t
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn10345(m, 0, 8192, 8543163, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v == 4 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	e = p
	goto e
f:
	f = 8510066
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = s + 16
	goto c
b:
	m.StepsLeft = b
	return
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(c) <= 255 {
		goto i
	}
	if 4294967168 <= uint32(c) {
		goto j
	}
	if 0 <= c {
		goto k
	}
	if l4 != 0 {
		goto l
	}
	n = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto a
i:
	m.StepsLeft = b - 1
	w = m.T0[l2].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto n
	}
	j = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto a
n:
	j = 3
	goto o
j:
	m.StepsLeft = b - 1
	y = m.T0[l2].(func(*base.Module, int32) int32)(m, c+256)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto p
	}
	k = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto a
p:
	k = 3
	goto q
k:
	if l3 != 0 {
		goto r
	}
	l = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto a
r:
	l = 3
	goto s
l:
	n = 3
	goto m
}
func Fn6498(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, e, l, c, n, f, o, g, h, i, d, p, j, q int32
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 1 {
		goto b
	}
	f = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if o == 6 {
		goto c
	}
	j = 0
	m.StepsLeft = a - 1
	Fn6497(m, f, l1, 736, j, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn672(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((p|32-97)&255) < 26 {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
func Fn6505(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, o, c, p, f, q, g, h, i, d, r, j, k, l, s int32
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if n != 1 {
		goto b
	}
	f = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 6 {
		goto c
	}
	l = 0
	m.StepsLeft = a - 1
	Fn6497(m, f, l1, 744, l, l)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn672(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = r - 9
	k = 0
	if base.B2i32(23 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&8388639 == k) == k {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
g:
	d = d + 1
	goto e
}
func Fn6577(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, c, S, T, H, h, U, s, i, V, W, t, j, X, Y, k int32
	var u, I, d, e, v, Z, J, l, w, aa, ab, n, x, ac, ad, f int32
	var y, z, K, ae, af, A, B, L, ag, ah, C, ai, D, g, E, aj int32
	var N, o, F, ak, al, p, G, am, an, q, ao, O, P, ap, r, aq int32
	var ar, Q int32
	_ = ai
	R = m.G0
	c = R - 16
	m.G0 = c
	m.StepsLeft = a - 1
	Fn6578(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto l
	}
	if l2 < 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if uint32(T) <= uint32(l2) {
		goto e
	}
	H = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if U&4 != 0 {
		goto m
	}
	t = 8
	j = H
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == h {
		k = h
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X+t))))
	if Y != 0 {
		goto o
	}
	t = t + 24
	j = j + 1
	goto n
l:
	m.StepsLeft = a
	return
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	goto f
p:
	u = l2
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < u {
		goto r
	}
	ai = 0
	D = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(b, uint32(c+12)))
	if uint32(g) < uint32(D) {
		goto s
	}
	E = g
t:
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	N = aj & 4
	if N != 0 {
		goto u
	}
	p = g
	G = g*24 + 8
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == E {
		goto b
	}
	am = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(am+G))))
	if an != 0 {
		q = p
		goto g
	}
	p = p + 1
	G = G + 24
	goto v
a:
	*(*int32)(unsafe.Add(b, uint32(c+12))) = k
	goto p
m:
	s = 8
	i = H
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == h {
		k = h
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V+s))))
	if W == 0 {
		s = s + 16
		i = i + 1
		goto w
	}
	k = i
	goto a
o:
	k = j
	goto a
r:
	I = c + 12
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(b, uint32(I)))
	if uint32(e) < uint32(d) {
		goto x
	}
	v = e
y:
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	J = Z & 4
	if J != 0 {
		goto z
	}
	n = e
	x = e*24 + 8
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == v {
		goto c
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac+x))))
	if ad != 0 {
		f = n
		goto h
	}
	n = n + 1
	x = x + 24
	goto A
i:
	u = u - 1
	goto q
x:
	v = d
	goto y
c:
	goto i
h:
	if uint32(d) <= uint32(f) {
		goto c
	}
	if J != 0 {
		goto B
	}
	A = f
	B = f*24 + 32
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == d-1 {
		goto j
	}
	L = A + 1
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(ag+B))))
	if ah == 0 {
		A = L
		B = B + 24
		goto C
	}
	C = L
k:
	*(*int32)(unsafe.Add(b, uint32(I))) = C
	goto i
z:
	l = e
	w = e<<4 | 8
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == v {
		goto c
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa+w))))
	if ab != 0 {
		f = l
		goto h
	}
	l = l + 1
	w = w + 16
	goto D
j:
	C = d
	goto k
B:
	y = f
	z = f<<4 + 24
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == d-1 {
		goto j
	}
	K = y + 1
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae+z))))
	if af == 0 {
		y = K
		z = z + 16
		goto E
	}
	C = K
	goto k
d:
	r = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(r)+4)))
	if aq&64 != 0 {
		goto F
	}
	ar = *(*int32)(unsafe.Add(b, uint32(r)))
	*(*int32)(unsafe.Add(b, uint32(r))) = ar + 1
	Q = 262
G:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = Q
	goto f
s:
	E = D
	goto t
b:
	goto d
g:
	if uint32(D) <= uint32(q) {
		goto b
	}
	if N != 0 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	O = ao + q*24
	P = *(*int32)(unsafe.Add(b, uint32(O)+20))
	if P != 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(b, uint32(O)+16))
	*(*int32)(unsafe.Add(b, 0)) = ap
J:
	goto d
u:
	o = g
	F = g<<4 | 8
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == E {
		goto b
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(ak+F))))
	if al != 0 {
		q = o
		goto g
	}
	o = o + 1
	F = F + 16
	goto K
H:
	*(*int32)(unsafe.Add(b, 0)) = q
	goto J
I:
	*(*int32)(unsafe.Add(b, uint32(c+8))) = P
	goto d
F:
	Q = 6
	goto G
}
func Fn6579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, e, n, o, p, q, r, g, h, s, f, t, u, i, v int32
	var j, w, x, y, k, z, d int32
	l = m.G0
	c = l - 32
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn6576(m, l1, c+31)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+31)))
	if o == 1 {
		goto c
	}
	g = l0 - 72
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6578(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	if e < k {
		d = k
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0-48)))
	d = base.B2i32(uint32(e) < uint32(z))
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(b, uint32(p)+4))
	m.StepsLeft = a - 1
	Fn4471(m, q, l1, 3)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	goto b
d:
	h = c + 8
	m.StepsLeft = a - 1
	Fn6577(m, g, h, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn4685(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if u == 0 {
		d = f
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	v = *(*int32)(unsafe.Add(b, uint32(i)))
	j = v - 1
	*(*int32)(unsafe.Add(b, uint32(i))) = j
	if j != 0 {
		d = f
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn4646(m, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn6581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, e, j, k, l, n, f, o, g, c, d, p, h, q, r, s int32
	var t int32
	i = m.G0
	e = i - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	l = Fn5469(m, k, 8437280, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn6573(m, l, e+15)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	g = 8762000
d:
	m.StepsLeft = a - 1
	c = Fn10596(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(c+h))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+15)))
	if r == 1 {
		goto g
	}
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	g = f
	goto d
e:
	base.MemoryCopy(m, h, g, c)
	goto f
g:
	s = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[s].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6584(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, t, H, u, I, d, J, v, w, K, x, e, y, L, N, i int32
	var j, k, l, O, c, P, n, Q, z, R, S, o, p, T, A, q int32
	var B, f, g, U, C, V, W, D, r, E, s, F, G int32
	_ = R
	h = 0
	t = 1
	H = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if H != t {
		goto g
	}
	d = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if J != 6 {
		goto h
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	if x != 0 {
		e = x
		goto c
	}
	c = 0
i:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = P - 72
	m.StepsLeft = a - 1
	Fn6578(m, n)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if z == 0 {
		goto j
	}
	o = z
k:
	p = *(*int32)(unsafe.Add(b, uint32(n)+16))
	T = *(*int32)(unsafe.Add(b, uint32(n)+12))
	A = *(*int32)(unsafe.Add(b, uint32(p+(T|o)<<2)))
	if A == -1 {
		goto d
	}
	q = A + p
	B = *(*int32)(unsafe.Add(b, uint32(q)+20))
	if B == c {
		s = q
		goto e
	}
	f = q
	g = B
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(U != o) != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(b, uint32(g)+12))
	V = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if C != V {
		goto f
	}
	m.StepsLeft = a - 1
	W = Fn10583(m, g+16, c+16, C)
	b = m.M
	a = m.StepsLeft
	if W == 0 {
		s = f
		goto e
	}
f:
	D = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if D == -1 {
		goto d
	}
	r = D + p
	E = *(*int32)(unsafe.Add(b, uint32(r)+20))
	if E != c {
		f = r
		g = E
		goto l
	}
	s = r
e:
	F = s
m:
	if F != 0 {
		goto n
	}
	G = 2
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = G
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn672(m, i, k, 0, l, j)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	u = 1
	m.StepsLeft = a - 1
	Fn671(m, u, u)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		i = t
		j = h
		k = h
		l = h
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	y = 16
	L = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	N = Fn10596(m, e+y)
	b = m.M
	a = m.StepsLeft
	if L == N {
		c = e
		goto i
	}
	i = 9
	j = d
	k = 1
	l = y
	goto b
h:
	v = 1
	m.StepsLeft = a - 1
	w = Fn689(m, d, v)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w != 0 {
		e = w
		goto c
	}
	i = 9
	j = d
	k = v
	l = 16
	goto b
j:
	m.StepsLeft = a - 1
	R = Fn4485(m, c)
	b = m.M
	a = m.StepsLeft
	S = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = S
	goto k
d:
	F = 0
	goto m
n:
	G = 3
	goto o
}
func Fn6585(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, o, e, p, j, k, q, r, s, f, t, g, h, u int32
	var i, v, l, w, x int32
	_ = w
	n = m.G0
	c = n - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if o&8 != 0 {
		goto c
	}
	j = l0 + 48
	if d != 0 {
		goto d
	}
	k = 0
e:
	m.StepsLeft = a - 1
	q = Fn6586(m, k, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = s - 72
	m.StepsLeft = a - 1
	Fn6578(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = d
	h = j
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	v = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if v&64 != 0 {
		goto h
	}
	l = 262
i:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	m.StepsLeft = a - 1
	w = Fn4536(m, f, i, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = g - 1
	h = h + 16
	goto f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	e = 0
	m.StepsLeft = a - 1
	Fn672(m, 10, d, e, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	k = j
	goto e
g:
	m.StepsLeft = a - 1
	Fn6587(m, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	l = 6
	goto i
}
func Fn6610(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, d, j, k, r, c, h, s, l, t, n, f, u, o, p int32
	var v, i, w, x, y, z, A, B, g, C, D int32
	e = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == e {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		c = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	c = r
b:
	h = 0
	if base.B2i32(c == h)|base.B2i32(l1 < h) == h {
		goto f
	}
	g = e
g:
	m.StepsLeft = b - 1
	Fn6606(m, l0, g, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	Fn6611(m, d+4, l0, c, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != 0 {
		i = l
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch t - 9 {
	case 0, 4:
		goto i
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = v
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	A = Fn7630(m, c, i, w, x, y, d+12, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		g = A
		goto g
	}
a:
	m.StepsLeft = b
	return
i:
	if c == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto e
	}
	f = n
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if u == 1 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o != 0 {
		f = o
		goto j
	}
e:
	p = 0
l:
	i = p
	goto d
k:
	p = f
	goto l
h:
	m.StepsLeft = b - 1
	Fn6612(m, l0, g, l1, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6614(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, n, v, d, w, o, g, x, p, q, y, r, c, e, z int32
	var A, h, B, s, i, t, j, k, C, u int32
	f = 0
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l == f {
		d = f
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n == 0 {
		d = f
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	d = v
b:
	if d == 0 {
		u = f
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch w - 9 {
	case 0, 4:
		goto f
	default:
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	r = y
g:
	c = r
	e = f
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		u = e
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn6615(m, l0, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	h = z + e
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if B == 1 {
		goto h
	}
i:
	i = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if t != 0 {
		c = t
		e = h
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+20))
	if d == j {
		goto k
	}
	if j != 0 {
		i = j
		goto j
	}
	k = 0
	m.StepsLeft = a - 1
	Fn4470(m, k, 8686027, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	c = k
	e = h
	goto a
c:
	m.StepsLeft = a
	return u
f:
	if d == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if o == 0 {
		goto e
	}
	g = o
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if x == 1 {
		goto m
	}
	p = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if p != 0 {
		g = p
		goto l
	}
e:
	q = 0
n:
	r = q
	goto g
m:
	q = g
	goto n
d:
	m.StepsLeft = a
	return 0
h:
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if s != 0 {
		c = s
		e = h
		goto a
	}
	goto i
k:
	c = 0
	e = h
	goto a
}
func Fn6644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, j, k, g, l, n, h, i, o, f, e, p, q, r, s int32
	_ = r
	d = m.G0
	c = d + -64
	m.G0 = c
	j = 29550
	*(*uint16)(unsafe.Add(b, uint32(c)+16)) = uint16(j)
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(l4)))
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	m.StepsLeft = a - 1
	g = Fn880(m, d+-48|2, 30, 8402459, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l4)))
	*(*int32)(unsafe.Add(b, uint32(l4))) = n + 1
	h = d + -48
	i = g + 2
	m.StepsLeft = a - 1
	o = Fn4501(m, l1, h, i)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		goto b
	}
	f = g + 3
	m.StepsLeft = a - 1
	e = Fn4978(m, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
d:
	m.StepsLeft = a - 1
	Fn6638(m, l0, e, 1, l2, l3)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l2
	m.StepsLeft = a - 1
	r = Fn4543(m, l1, e, i, d+-16)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.G0 = c - -64
		m.StepsLeft = a
		return e
	}
a:
	m.StepsLeft = a
	return 0
c:
	base.MemoryCopy(m, e, h, f)
	goto d
}
func Fn6657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, n, o, p, d, q, e, c, f, r, g, s, t, u, h int32
	var v, i, w, x, j, y, z int32
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	p = base.I32_rem_u_s(l, o)
	d = p << 2
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(b, uint32(d+q)))
	if e != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	j = Fn6658(m, l0, x, l2, l3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		*(*int32)(unsafe.Add(b, uint32(z+d))) = j
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
d:
	c = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if 17 <= uint32(f) {
		goto f
	}
	g = c
g:
	if l3 != f {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, g, l2, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	m.StepsLeft = a
	return c
c:
	v = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	i = Fn6658(m, l0, v, l2, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = i
	m.StepsLeft = a
	return i
f:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	g = r
	goto g
b:
	h = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if h != 0 {
		c = h
		goto e
	}
	goto c
	goto c
}
func Fn6666(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, i, e, j, k, l, n, d, f, g int32
	_ = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+80))
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e != 0 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if l0 == l {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if n != l0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if d != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	j = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = d
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = g
	goto h
}
func Fn6673(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, c, i, j, k, d, l, n, o, p, f, q, g, r, s int32
	_, _, _ = j, n, r
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e != 5 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l1
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = l0
	q = *(*int32)(unsafe.Add(a, uint32(h)+80))
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	if g != 0 {
		goto i
	}
c:
	m.StepsLeft = b
	return
d:
	if e != 18 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l1
	goto b
j:
	m.StepsLeft = b - 1
	Fn6666(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn6663(m, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn6666(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn6663(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l1
	goto h
i:
	m.StepsLeft = b - 1
	r = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, o, p, q, r, e, f, d, s, g, t, h, i, u, j int32
	var k, v, w, x, l, y, z, A, B, C int32
	_ = B
	m.StepsLeft = a - 1
	c = Fn6685(m, l0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn6699(m, c, l1, 0)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if q == l0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	if e != 37 {
		goto e
	}
	f = 0
f:
	if 36 < uint32(e) {
		goto g
	}
	d = e*40 + 10613120
h:
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	g = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if 17 <= uint32(g) {
		goto i
	}
	h = d
j:
	m.StepsLeft = a - 1
	i = Fn6662(m, s, h, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	j = i
k:
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = j
	k = 56
	v = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	w = Fn2575(m, c+k, l1+k, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	l = -64
	y = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	z = Fn2575(m, c-l, l1-l, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	B = Fn6687(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	r = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	j = r
	goto k
e:
	f = e
	goto f
g:
	d = f
	goto h
i:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	h = t
	goto j
}
func Fn6905(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, A, B, f, C, e, l, D, g, h, n, o, p, E, q, r int32
	var s, F, t, u, G, i, j, v, w, x, H, y, z, k, c int32
	d = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch A - 3 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	c = 0
a:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 1
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(k == 46)|base.B2i32(k == 86)|base.B2i32(k == 188) != 0 {
		c = 1
		goto a
	}
	goto b
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 16 {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn6674(m, l0, 8529183, 8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	if f == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if e == 0 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if l == 9 {
		goto g
	}
	t = e
	u = l
h:
	if u != 21 {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	i = G
	j = 8509257
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[58]))))
	x = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[58]))))
	if base.B2i32(v == x)|base.B2i32(w != y) == x {
		goto j
	}
	if y == w {
		goto c
	}
	c = d
	goto a
f:
	m.StepsLeft = b
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	g = D
	h = 8509392
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[58]))))
	p = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[58]))))
	if base.B2i32(n == p)|base.B2i32(o != q) == p {
		goto l
	}
	if q == o {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+60))
	F = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = s
	u = F
	goto h
l:
	r = 1
	g = g + r
	h = h + r
	goto k
j:
	z = 1
	i = i + z
	j = j + z
	goto i
}
func Fn6922(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var f, g, h, d, e, p, q, a, i, j, k, l, n, o int32
	f = 0
	g = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(c, uint32(g)+8))
	d = f
	e = f
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if d == h {
			break
		}
		p = *(*int32)(unsafe.Add(c, uint32(g)))
		q = *(*int32)(unsafe.Add(c, uint32(p+e)))
		a = *(*int32)(unsafe.Add(c, uint32(q)+4))
		i = a - 142
		if int32(1)<<(uint(i)%32)&61451 != 0 {
			j = base.B2i32(uint32(i) <= 15)
		} else {
			j = 0
		}
		if j != 0 {
			break
		}
		k = a - 179
		if int32(1)<<(uint(k)%32)&1251 != 0 {
			l = base.B2i32(uint32(k) <= 10)
		} else {
			l = 0
		}
		if l != 0 {
			break
		}
		n = a - 31
		if int32(1)<<(uint(n)%32)&4202497 != 0 {
			o = base.B2i32(uint32(n) <= 22)
		} else {
			o = 0
		}
		if base.B2i32(a == 101)|base.B2i32(a == 113)|o != 0 {
			break
		}
		d = d + 1
		e = e + 4
		continue
		break
	}
	m.StepsLeft = b
	return base.B2i32(uint32(d) < uint32(h))
}
func Fn6926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t, d, j, e, c, f, u, v, k, w, g, h, i, l, n int32
	var o, x, p, y, z, q, A, B, r int32
	s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(b, uint32(s)+96))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if d != 37 {
		goto d
	}
	j = 0
e:
	if 36 < uint32(d) {
		goto f
	}
	e = d*40 + 10613120
g:
	c = -696
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+20))
	u = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[133])))
	if f != u {
		goto b
	}
	if 17 <= uint32(f) {
		goto i
	}
	k = e
j:
	w = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[134])))
	g = k
	h = w
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	l = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(i == l)|base.B2i32(i != n) == l {
		goto l
	}
	if base.B2i32(i == n) == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[135])))
	m.StepsLeft = a - 1
	p = Fn6662(m, t, x, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if p != 0 {
		goto m
	}
	q = 1
n:
	if q != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	A = Fn6912(m, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	r = A
p:
	m.StepsLeft = a
	return r
d:
	j = d
	goto e
f:
	e = j
	goto g
a:
	q = 0
	goto n
m:
	z = *(*int32)(unsafe.Add(b, uint32(p)+28))
	*(*int32)(unsafe.Add(b, uint32(l1)+56)) = z
	goto a
b:
	c = c + 12
	goto h
i:
	v = *(*int32)(unsafe.Add(b, uint32(e)))
	k = v
	goto j
l:
	o = 1
	g = g + o
	h = h + o
	goto k
c:
	m.StepsLeft = a
	return 0
o:
	r = 1
	goto p
}
func Fn6931(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, k, g, l, d, n, o, p, h, q, e, r, s, t, u, v int32
	var w, i, x, j, f int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k == 0 {
		goto c
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p == 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	i = Fn2345(m, w)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i != 0 {
		goto i
	}
	j = 2
j:
	f = j
b:
	m.StepsLeft = c
	return f
c:
	m.StepsLeft = c - 1
	g = Fn6653(m)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	m.StepsLeft = c - 1
	d = Fn6654(m, g, 256)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if d != 0 {
		f = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o | 1
	goto d
a:
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c - 1
	h = Fn6653(m)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	m.StepsLeft = c - 1
	e = Fn6654(m, h, 256)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if e != 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s | 2
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v | 4
	goto h
i:
	j = 0
	goto j
}
func Fn6954(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, h, d, i, n, b, o, f, j, p, g, q, r, k, l int32
	var s int64
	e = 0
	h = m.G0
	d = h + -64
	m.G0 = d
	if l0 == e {
		b = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		b = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	b = n
a:
	if b == 0 {
		goto b
	}
	f = h + -60
	j = 0
	base.MemoryFill(m, f, j, int32(60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = p
	s = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 11
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	m.StepsLeft = c - 1
	g = Fn6947(m, l0, f)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = s
	if g != 0 {
		goto d
	}
e:
	l = -1
f:
	m.G0 = d - -64
	m.StepsLeft = c
	return l
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	l = e
	goto f
b:
	m.StepsLeft = c - 1
	Fn6548(m, 11, 1)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto e
	}
c:
	m.StepsLeft = c
	return 0
g:
	k = 6
	goto h
}
func Fn6964(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, k, l, n, c, f, o, g, p, q, r, s, t int32
	var d, u, v int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+48))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		k = *(*int32)(unsafe.Add(a, uint32(e)+20))
		if k == 0 {
			m.StepsLeft = b
			return 0
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = l
		n = *(*int32)(unsafe.Add(a, uint32(e)))
		m.StepsLeft = b
		return n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3546
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
		g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(c))) = g
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
		p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		m.StepsLeft = b
		return p
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+48))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.StepsLeft = b - 1
	d = Fn6957(m, l0, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		m.StepsLeft = b
		return 0
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	m.StepsLeft = b
	return d
}
func Fn7031(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, f, n, h, o, i, j, p, c, q, r, k, e, l, s int32
	var t, u, v, w, x, y, z int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(g)+24))
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 0 {
		goto b
	}
	j = f&133955584 + 262144 | f&-133955585
c:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = j
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn7037(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if e != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	x = Fn6994(m, l1, c+8, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return x
b:
	if f&133955584 != 0 {
		goto d
	}
	h = 262144
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o != 1 {
		goto h
	}
	i = f | h
i:
	j = i
	goto c
h:
	i = h
	goto i
a:
	m.StepsLeft = b
	return 0
e:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if l != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	s = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = c
	goto k
}
func Fn7056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, e, f, l, n, g, b, h, o, d, i int32
	var j int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) <= uint32(e+52) {
		goto a
	}
	g = e
b:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = b + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 3603
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 3604
	i = h
c:
	m.StepsLeft = c
	return i
a:
	m.StepsLeft = c - 1
	f = Fn7063(m, l0)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = f
	if f != 0 {
		i = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = n
	goto b
d:
	m.StepsLeft = c
	return 0
}
func Fn7107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, i, e, n, f, o, g, c, h, p int32
	j = l4
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = k + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l) <= uint32(d) {
		goto b
	}
	c = d
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	h = c
d:
	if h != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	h = 0
	goto d
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = d - i
	n = base.I32_div_s(e, int32(12))
	if 4294966271 < uint32(n) {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn2323(m, i, e+12288)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	g = e + f
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g + 12288
	c = g
	goto c
g:
	m.StepsLeft = b
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l1
	goto f
}
func Fn7125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, j, e, k, f, l, n, c, d, o, i, p, q, r int32
	g = 0
	if l0 == g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 0 {
		e = g
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(h)))
	e = j
b:
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	f = Fn5471(m, e, l2)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(c+i))) = uint8(p)
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	q = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	n = *(*int32)(unsafe.Add(b, _consts[17]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a
	return 0
e:
	base.MemoryCopy(m, i, f, c)
	goto f
}
func Fn7129(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, j, k, l, n, o, c, e, p, h, i, q, r, d, s, t int32
	var f, u int32
	_ = l
	g = l0 - -64
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if j == 0 {
		goto b
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b
	return 0
b:
	k = *(*int32)(unsafe.Add(a, _consts[136]))
	m.StepsLeft = b - 1
	l = Fn718(m, g, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = o - 72
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p + h
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q + h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = r
	m.StepsLeft = b - 1
	Fn4504(m, c, d, d, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6572(m, c, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn7142(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, d, e, f, n, o, p, g, q, r, h, s int32
	var t, u, v int32
	_ = u
	i = m.G0
	c = i - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	k = Fn709(m, j, 8461380, c+16)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	h = Fn7135(m, e, g, q, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d-12)))
	m.StepsLeft = b - 1
	u = Fn7141(m, g, h, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7150(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, n, d, e, o, p, q, r, s, t int32
	var u, f, v, w int32
	_ = s
	g = m.G0
	c = g - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	i = Fn709(m, h, 8632701, c+16)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn718(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn6601(m, e, u-16, f, v, f, 10610776)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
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
	m.StepsLeft = b - 1
	Fn679(m, 1, 8523107, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7180(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, z, d, j, k, A, B, f, l, C, D, g int32
	var n, E, F, o, p, q, G, e, h, i, H, I, J, K, r, s int32
	var t, u, L, N, O, P, Q int32
	v = m.G0
	c = v - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 36
	m.StepsLeft = b - 1
	y = Fn709(m, w, 8632729, c+16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 11 {
		goto f
	}
	f = j
g:
	if f == 10 {
		goto h
	}
	g = f
i:
	if g == 9 {
		goto j
	}
	o = g
k:
	p = -1
	if o != 8 {
		h = p
		goto d
	}
	q = 8
	m.StepsLeft = b - 1
	G = Fn4695(m, d+16, q, 8574005, q)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		h = p
		goto d
	}
	e = 4
c:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = e
	h = 0
d:
	if h != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn7182(m, l0, l1, O, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	k = 11
	m.StepsLeft = b - 1
	A = Fn4695(m, d+16, k, 8496105, k)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		e = 1
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = B
	goto g
h:
	l = 10
	m.StepsLeft = b - 1
	C = Fn4695(m, d+16, l, 8496094, l)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		e = 2
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = D
	goto i
j:
	n = 9
	m.StepsLeft = b - 1
	E = Fn4695(m, d+16, n, 8574302, n)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		e = 3
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = F
	goto k
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if H == 0 {
		goto m
	}
	r = 12
	s = *(*int32)(unsafe.Add(a, uint32(i-r)))
	if s != 0 {
		goto n
	}
e:
	u = 10786296
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, r, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(i)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		u = t
		goto o
	}
	goto e
	goto e
}
func Fn7181(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var B, C, D, d, e, f, g, V, W, E, F, h, X, i, G, H int32
	var j, k, l, n, Y, Z, I, J, o, aa, p, K, L, q, r, s int32
	var t, ab, ac, N, O, u, ad, P, Q, R, S, v, w, x, y, ae int32
	var af, T, U, z, c, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if B == 11 {
		goto g
	}
	i = B
h:
	if i == 10 {
		goto i
	}
	p = i
j:
	if p == 9 {
		goto k
	}
	P = p
l:
	Q = -1
	if P != 8 {
		A = Q
		goto b
	}
	R = l1 + 16
	S = 8574005
	if R == S {
		goto m
	}
	v = R
	w = S
	x = 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto o
	}
	y = 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[92]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[92]))))
	if T == U {
		v = v + y
		w = w + y
		x = x - y
		goto n
	}
	z = T - U
c:
	if z != 0 {
		A = Q
		goto b
	}
	c = 4
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	A = 0
b:
	m.StepsLeft = b
	return A
g:
	C = l1 + 16
	D = 8496105
	if C == D {
		goto p
	}
	d = C
	e = D
	f = 11
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto r
	}
	g = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[92]))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[92]))))
	if E == F {
		d = d + g
		e = e + g
		f = f - g
		goto q
	}
	h = E - F
d:
	if h == 0 {
		c = 1
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = X
	goto h
p:
	h = 0
	goto d
r:
	h = 0
	goto d
i:
	G = l1 + 16
	H = 8496094
	if G == H {
		goto s
	}
	j = G
	k = H
	l = 10
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto u
	}
	n = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[92]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[92]))))
	if I == J {
		j = j + n
		k = k + n
		l = l - n
		goto t
	}
	o = I - J
e:
	if o == 0 {
		c = 2
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = aa
	goto j
s:
	o = 0
	goto e
u:
	o = 0
	goto e
k:
	K = l1 + 16
	L = 8574302
	if K == L {
		goto v
	}
	q = K
	r = L
	s = 9
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto x
	}
	t = 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[92]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[92]))))
	if N == O {
		q = q + t
		r = r + t
		s = s - t
		goto w
	}
	u = N - O
f:
	if u == 0 {
		c = 3
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = ad
	goto l
v:
	u = 0
	goto f
x:
	u = 0
	goto f
m:
	z = 0
	goto c
o:
	z = 0
	goto c
}
func Fn7182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, d, e, f, n, o, p, g, h, i, q, r, s, t, j int32
	var k, u, v int32
	l = m.G0
	c = l - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = g - 16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	k = Fn7183(m, l2, t, e, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if k == 0 {
		goto e
	}
	if 4294967293 < uint32(k) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7586(m, j, l1, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c+16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn7185(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, d, j, k, z, A, f, l, B, C, g, n int32
	var D, E, o, p, q, F, e, h, i, G, H, I, J, r, s, t int32
	var u, K, L, N, O, P int32
	v = m.G0
	c = v - 48
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	x = Fn709(m, w, 8626356, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 11 {
		goto f
	}
	f = j
g:
	if f == 10 {
		goto h
	}
	g = f
i:
	if g == 9 {
		goto j
	}
	o = g
k:
	p = -1
	if o != 8 {
		h = p
		goto d
	}
	q = 8
	m.StepsLeft = b - 1
	F = Fn4695(m, d+16, q, 8574005, q)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		h = p
		goto d
	}
	e = 4
c:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = e
	h = 0
d:
	if h != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn7186(m, l0, N, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	k = 11
	m.StepsLeft = b - 1
	z = Fn4695(m, d+16, k, 8496105, k)
	a = m.M
	b = m.StepsLeft
	if z == 0 {
		e = 1
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = A
	goto g
h:
	l = 10
	m.StepsLeft = b - 1
	B = Fn4695(m, d+16, l, 8496094, l)
	a = m.M
	b = m.StepsLeft
	if B == 0 {
		e = 2
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = C
	goto i
j:
	n = 9
	m.StepsLeft = b - 1
	D = Fn4695(m, d+16, n, 8574302, n)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		e = 3
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = E
	goto k
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if G == 0 {
		goto m
	}
	r = 12
	s = *(*int32)(unsafe.Add(a, uint32(i-r)))
	if s != 0 {
		goto n
	}
e:
	u = 10786296
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, r, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
m:
	H = *(*int32)(unsafe.Add(a, uint32(i)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		u = t
		goto o
	}
	goto e
	goto e
}
func Fn7226(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, i, f, j, k, l, g, n, h, o, p, q, r, s, t int32
	var u int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto b
	}
c:
	t = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto f
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	r = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = i << 2
	if f != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
h:
	base.MemoryFill(m, e, int32(0), f)
	goto i
a:
	m.StepsLeft = b
	return
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = n << 2
	if h != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = *(*int32)(unsafe.Add(a, _consts[95]))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
j:
	base.MemoryFill(m, g, int32(0), h)
	goto k
}
func Fn7259(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, n, c, o, i, j, g, d, e, p, k, l int32
	f = 0
	if l0 == f {
		c = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		c = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	c = n
b:
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(18 < uint32(i))|base.B2i32(int32(1)<<(uint(i)%32)&262150 == 0) != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if j == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(l)
	m.StepsLeft = b
	return l
c:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return -1
	}
d:
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, k, g, d)
	goto f
}
func Fn7267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, n, c, o, e, p, h, q, i, r, f, j, k, l, s int32
	var t, u, v, w, x, y int32
	_ = w
	d = 0
	if l0 == d {
		c = d
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g == 0 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	c = n
b:
	if c == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+8))
	h = p + 1
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = h
c:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if q == 1 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	r = *(*int32)(unsafe.Add(b, uint32(i)+12))
	f = i + 16
	j = r
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = 0
	if base.B2i32(11 < uint32(k))|base.B2i32(int32(1)<<(uint(k)%32)&2054 == l) == l {
		goto h
	}
	m.StepsLeft = a - 1
	Fn5458(m, c, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
f:
	f = 8762000
	j = 0
	goto g
h:
	m.StepsLeft = a - 1
	Fn7646(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	u = Fn5420(m, t, f, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn5432(m, c, u)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7290(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, r, C, s, D, t, d, c, E, F, e, G, u, v, i, j int32
	var w, x, H, I, y, f, z, g, A, J, k, B, K, l, n, o int32
	var p, q, L, N int32
	h = 0
	r = 1
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if C != r {
		goto e
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[138]))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if E == 8 {
		goto f
	}
	k = c
g:
	B = 1
	if k == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(b, uint32(k)+4))
	l = B
	n = 3
	o = d
	p = K + 16
	q = 0
c:
	m.StepsLeft = a - 1
	Fn672(m, n, l, p, q, o)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn7291(m, l0, l1, d)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	m.StepsLeft = a
	return
e:
	s = 1
	m.StepsLeft = a - 1
	Fn671(m, s, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		t = 0
		l = t
		n = r
		o = h
		p = h
		q = t
		goto c
	}
d:
	m.StepsLeft = a
	return
f:
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(F)+16))
	if e == c {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if G&1 != 0 {
		goto i
	}
	y = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(f == c)
	if f == c {
		g = z
		goto b
	}
	if f != 0 {
		y = f
		goto j
	}
	g = z
b:
	A = g
k:
	if A != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, _consts[138]))
	k = J
	goto g
i:
	u = *(*int32)(unsafe.Add(b, uint32(e)+272))
	if u == 0 {
		goto l
	}
	v = u + 1
	i = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = v - 1
	w = 0
	x = base.B2i32(j != w)
	if j == w {
		g = x
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)+288))
	I = *(*int32)(unsafe.Add(b, uint32(H+i)))
	if I != c {
		v = j
		i = i + 4
		goto m
	}
	g = x
	goto b
l:
	A = 0
	goto k
h:
	l = B
	n = 9
	o = d
	p = h
	q = 18
	goto c
}
func Fn7328(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, p, g, q, r, s, t, h, u, v, d int32
	var e, i, w, f, x, y int32
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 28
	m.StepsLeft = a - 1
	l = Fn709(m, k, 8428236, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	g = 0
	m.StepsLeft = a - 1
	q = Fn10729(m, p, g, g)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+28))
	t = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	h = Fn5408(m, 0, s, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	d = o - 16
	e = 0
	if d == e {
		f = e
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if i == 0 {
		f = e
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	f = w
c:
	if f != 0 {
		goto g
	}
d:
	m.StepsLeft = a - 1
	Fn6183(m, d, h, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn6548(m, 5, 1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn6187(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, B, c, C, D, n, e, o, E, F, p, f, g, q, r int32
	var s, h, t, u, i, j, v, w, x, k, y, z, G, A, H, I int32
	var J, K int32
	d = 0
	if l0 == d {
		c = d
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l == 0 {
		c = d
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(l)))
	c = B
c:
	if c == 0 {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if D == 1 {
		goto f
	}
	n = l1
g:
	e = *(*int32)(unsafe.Add(b, uint32(n)))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if o == 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(o)+24)))
	if E != 2 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if F == 3 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn4474(m, 8494876, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
e:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.StepsLeft = a
		return -1
	}
b:
	m.StepsLeft = a
	return 0
f:
	n = 12714048
	goto g
a:
	A = *(*int32)(unsafe.Add(b, uint32(c)+56))
	if A != 0 {
		goto j
	}
d:
	m.StepsLeft = a - 1
	J = Fn5022(m, e+16)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = J
	m.StepsLeft = a
	return 0
h:
	p = e + 16
	f = p
	g = 8679787
	q = 3
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if r == s {
		goto l
	}
	u = r - s
m:
	if u == 0 {
		goto a
	}
	i = p
	j = 8677787
	v = 3
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if w == x {
		goto o
	}
	z = w - x
p:
	if z == 0 {
		goto a
	}
	goto i
l:
	h = 1
	t = q - h
	if t != 0 {
		f = f + h
		g = g + h
		q = t
		goto k
	}
	u = 0
	goto m
o:
	k = 1
	y = v - k
	if y != 0 {
		i = i + k
		j = j + k
		v = y
		goto n
	}
	z = 0
	goto p
j:
	H = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[H].(func(*base.Module, int32))(m, A)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn7393(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, d, n, e, o, f, p, q, g, r, h, s int32
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 20
	m.StepsLeft = a - 1
	k = Fn709(m, j, 8508345, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if d == 0 {
		goto c
	}
	if d < 0 {
		goto d
	}
	f = l0 + 16
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	q = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	g = Fn7391(m, f, l2, p, d, q, 0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != -1 {
		goto e
	}
	h = 0
f:
	m.StepsLeft = a - 1
	Fn7394(m, f, l1, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn684(m, 1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	e = 0
	m.StepsLeft = a - 1
	Fn10345(m, e, 2, 8522985, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
e:
	h = g
	goto f
}
func Fn7400(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, f, l, n, o, p, q, g, r int32
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	j = Fn709(m, i, 8508390, c+16)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	g = Fn7401(m, p, e, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
}
func Fn7403(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, f, l, n, o, p, q, g, r, s int32
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	j = Fn709(m, i, 8508390, c+16)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	g = Fn7401(m, p, e, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	Fn6548(m, 13, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, i, j, e, k, l, n, c, o, f, p, q, r, s int32
	var t, u, v, w int32
	d = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn4387(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return v
c:
	h = 12717112
	i = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, _consts[140])) = i
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, _consts[140]))
	k = *(*int32)(unsafe.Add(a, _consts[141]))
	if e == k {
		goto d
	}
	c = e
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 16
	o = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = o + 16
	f = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	p = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (p - f) >> 4
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if s != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn4643(m, h)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[140]))
		c = n
		goto e
	}
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	t = Fn4385(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return t
}
func Fn7475(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, q, r, j, s, e, g, t, h, f, k, l, n, u, o, p int32
	var v, d, i, w, x, y, z, A, B, C, D, E, F, G, H int32
	m.StepsLeft = a - 1
	c = Fn7476(m, l0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	e = l1 - 1
	m.StepsLeft = a - 1
	g = Fn7450(m, l0, e, l2, c+24)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	if l0 == h {
		d = h
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if f <= 0 {
		d = h
		goto c
	}
	k = 1
	l = f - k
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = l
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f != k {
		goto f
	}
	o = 0
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = o
	p = n + l<<2
	v = *(*int32)(unsafe.Add(b, uint32(p)))
	*(*int32)(unsafe.Add(b, uint32(p))) = 0
	d = v
c:
	i = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if i == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	A = Fn10596(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	B = Fn7452(m, c, z, l0, g, e, i, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5523(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7451(m, c, g, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if B == 0 {
		goto i
	}
b:
	m.StepsLeft = a - 1
	F = Fn5543(m, 8762000)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5525(m, l0, F)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn7444(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	j = 0
	m.StepsLeft = a - 1
	Fn4470(m, j, 8414873, j)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
f:
	u = *(*int32)(unsafe.Add(b, uint32(n+f<<2-8)))
	o = u
	goto g
h:
	m.StepsLeft = a - 1
	Fn4472(m, 8526424, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5523(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7451(m, c, g, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7483(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, k, d, l, e, f, n, o, p, q int32
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	m.StepsLeft = c - 1
	i = Fn709(m, h, 8627863, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if i == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if n != 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn6603(m, d, o, p, l1)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
}
func Fn7559(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, k, c, l, n, g, o, d, e, p, i, j int32
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		c = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	c = k
a:
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if n != 3 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(j)
	m.StepsLeft = b
	return j
b:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return -1
	}
e:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, i, g, d)
	goto g
}
func Fn7563(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, o, g, p, q, r, s, h, t, u, v, d int32
	var e, i, w, f, x, y int32
	j = m.G0
	c = j - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 20
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 28
	m.StepsLeft = a - 1
	l = Fn709(m, k, 8428236, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+28))
	g = 0
	m.StepsLeft = a - 1
	p = Fn10729(m, o, g, g)
	b = m.M
	a = m.StepsLeft
	if p != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+28))
	s = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	h = Fn5413(m, 0, r, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = v - 16
	e = 0
	if d == e {
		f = e
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if i == 0 {
		f = e
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	f = w
c:
	if f != 0 {
		goto g
	}
d:
	m.StepsLeft = a - 1
	Fn6183(m, d, h, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn6548(m, 5, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn6187(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7592(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, e, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	_, _, _ = j, y, A
	m.StepsLeft = a - 1
	Fn4360(m, l0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = l0 - 16
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(e)))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch g - 9 {
	case 0, 4:
		goto d
	default:
	case 3:
		goto e
	}
	m.StepsLeft = a - 1
	Fn6187(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	y = Fn6157(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn6158(m, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	h = Fn6157(m, c)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn6158(m, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+8))
	n = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[n].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+52))
	q = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+56))
	t = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32))(m, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, e, h, i, j int32
	var d int64
	_ = i
	f = m.G0
	a = f - 256
	m.G0 = a
	base.MemoryFill(m, a+32, int32(0), int32(224))
	m.StepsLeft = c - 1
	Fn7656(m, l0, l1)
	b = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	e = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+62)) = uint8(e)
	h = 257
	*(*uint16)(unsafe.Add(b, uint32(a)+38)) = uint16(h)
	*(*uint8)(unsafe.Add(b, uint32(a)+60)) = uint8(e)
	*(*uint8)(unsafe.Add(b, uint32(a)+34)) = uint8(e)
	d = 72340172838076673
	*(*int64)(unsafe.Add(b, uint32(a))) = d
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	if l1&32 != 0 {
		goto b
	}
c:
	m.StepsLeft = c - 1
	i = Fn7657(m, l0, a)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 256
		m.StepsLeft = c
		return 0
	}
a:
	m.StepsLeft = c
	return 0
b:
	base.MemoryFill(m, a+127, int32(1), int32(129))
	goto c
}
func Fn7664(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, d, n, g, h, i, o, p, e, c, j, q, k, r, s int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	d = Fn4978(m, l&-8+24)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = 16
	i = d + h
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	e = g
	c = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(p) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e+(f+h)))))
	q = *(*int32)(unsafe.Add(a, uint32(l1+j<<2)))
	if q != 0 {
		goto d
	}
	k = c
e:
	e = e + 1
	c = k
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	k = c + 1
	goto e
}
func Fn7678(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, n, c, h, F, o, d, p, q, r, s, G, e, i, H, t int32
	var u, v, w, j, x, k, y, z, f, A, I, B, C, D, J, E int32
	var l int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	n = l0 + 16
	c = n
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = c - n
	F = base.B2i32(uint32(g) <= uint32(h))
	if uint32(g) <= uint32(h) {
		goto a
	}
	o = 1
	d = int32(*(*int8)(unsafe.Add(b, uint32(c))))
	p = 255
	if base.B2i32(uint32((d-48)&p) < 10)|base.B2i32(uint32((d|32-97)&p) < 26) != 0 {
		l = o
		goto b
	}
	q = 8665112
	r = 17
	s = d & 255
	G = int32(*(*uint8)(unsafe.Add(b, _consts[142])))
	if base.B2i32(s == G)|0 == 0 {
		goto d
	}
	x = q
	k = r
e:
	if k == 0 {
		goto f
	}
	y = x
	z = k
g:
	f = y
	A = z
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if d&255 == I {
		goto i
	}
	B = 1
	C = A - B
	if C != 0 {
		f = f + B
		A = C
		goto h
	}
f:
	D = 0
j:
	if D != 0 {
		l = o
		goto b
	}
	if base.B2i32(d != 37)|base.B2i32(uint32(g-3) < uint32(h)) != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if 9 < uint32((J-48)&255) {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if base.B2i32(uint32(E-48) < 10)|base.B2i32(uint32(E|32-97) < 6) == 0 {
		goto a
	}
	l = 3
b:
	c = c + l
	goto c
k:
	m.StepsLeft = a
	return F
a:
	goto k
d:
	e = q
	i = r
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)))
	t = H ^ s*16843009
	u = -2139062144
	if (16843008-t|t)&u != u {
		y = e
		z = i
		goto g
	}
	v = 4
	w = e + v
	j = i - v
	if 3 < uint32(j) {
		e = w
		i = j
		goto l
	}
	x = w
	k = j
	goto e
i:
	D = f
	goto j
}
func Fn7691(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, i, j, k, l, n, o, p, q, r, e, s, c, t int32
	var f int32
	_, _ = j, p
	switch l0 {
	case 0:
		goto c
	case 1:
		c = 12721968
		goto a
	case 2:
		goto d
	default:
	case 4:
		goto e
	case 5:
		goto f
	}
	m.StepsLeft = a - 1
	Fn679(m, 1, 8418867, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if t == 7 {
		goto g
	}
	f = 0
h:
	m.StepsLeft = a
	return f
c:
	c = 12721952
	goto a
e:
	l = int32(*(*uint8)(unsafe.Add(b, _consts[143])))
	if l == 1 {
		goto i
	}
j:
	r = int32(*(*uint8)(unsafe.Add(b, _consts[144])))
	if r != 0 {
		goto k
	}
	e = 12726016
l:
	c = e
	goto a
f:
	d = 12722016
	g = int32(*(*uint8)(unsafe.Add(b, _consts[143])))
	if g != 1 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[8]))
	i = *(*int32)(unsafe.Add(b, uint32(h)+292))
	m.StepsLeft = a - 1
	j = Fn4769(m, i)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = d
	goto a
d:
	c = 12721984
	goto a
b:
	m.StepsLeft = a
	return 0
i:
	n = *(*int32)(unsafe.Add(b, _consts[8]))
	o = *(*int32)(unsafe.Add(b, uint32(n)+296))
	m.StepsLeft = a - 1
	p = Fn4769(m, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto j
k:
	e = 12722000
	goto l
g:
	f = c
	goto h
}
func Fn7713(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, n, c, d, h, o, p, q, r, s, i, e, f, j, t, u int32
	var v, w, k, x, l, y, z int32
	g = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n != 0 {
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[145])))
	if s != 0 {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[146])))
	if k != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[147])))
	if l != 0 {
		goto i
	}
b:
	m.StepsLeft = a - 1
	Fn4930(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	c = g
	d = g
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if o <= c {
		goto k
	}
	p = *(*int32)(unsafe.Add(b, uint32(d+h)))
	m.StepsLeft = a - 1
	Fn4930(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = c + 1
	d = d + 4
	goto j
k:
	m.StepsLeft = a - 1
	Fn4930(m, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	i = 0
	e = i
	f = i
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[145])))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if t <= e {
		goto m
	}
	u = *(*int32)(unsafe.Add(b, uint32(f+j)))
	m.StepsLeft = a - 1
	Fn4930(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = e + 1
	f = f + 4
	goto l
m:
	m.StepsLeft = a - 1
	Fn4930(m, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = a - 1
	Fn4930(m, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn4930(m, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var e, j, f, g, h, a, d, k, l, n, o, p, i int32
	e = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[148])))
	if j == e {
		goto b
	}
	i = l2<<8 + l1<<16 + l3 + l4<<24
c:
	m.StepsLeft = c
	return i
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = 0
	if g < f {
		goto d
	}
	h = g
e:
	a = l0 + 6200
	d = e
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d == h {
		goto g
	}
	k = *(*int32)(unsafe.Add(b, uint32(a-3112)))
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(a-6184)))
	if l != l1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(a-5160)))
	if n != l2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a-4136)))
	if o != l3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(a)))
	if p == l4 {
		i = d
		goto c
	}
a:
	a = a + 4
	d = d + 1
	goto f
d:
	h = f
	goto e
g:
	m.StepsLeft = c
	return -1
}
func Fn7736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, q, c, r, h, j, d, k, l, e, f, n, o, g, p int32
	_ = r
	i = *(*int32)(unsafe.Add(b, uint32(l4)))
	q = *(*int32)(unsafe.Add(b, uint32(l5)))
	c = q + 1
	r = base.B2i32(c == 4)
	if c == 4 {
		h = base.B2i32(i == 0)
	} else {
		h = i
	}
	if h == 0 {
	} else {
		j = base.I32_div_s(l6, int32(-2))
		if l7 != 0 {
			d = l2 + j
			k = l6 + d
			if d < k {
				l = k
			} else {
				l = d
			}
			e = d
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if l == e {
					break
				}
				m.StepsLeft = a - 1
				Fn7725(m, l0, l1, e, l3)
				b = m.M
				a = m.StepsLeft
				e = e + 1
				continue
				break
			}
		} else {
			f = l1 + j
			n = l6 + f
			if f < n {
				o = n
			} else {
				o = f
			}
			g = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if o == g {
					break
				}
				m.StepsLeft = a - 1
				Fn7725(m, l0, g, l2, l3)
				b = m.M
				a = m.StepsLeft
				g = g + 1
				continue
				break
			}
		}
	}
	if c == 4 {
		p = 0
	} else {
		p = c
	}
	*(*int32)(unsafe.Add(b, uint32(l5))) = p
	*(*int32)(unsafe.Add(b, uint32(l4))) = h
	m.StepsLeft = a
	return
}
func Fn7789(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, K, v, L, N, d, j, O, P, Q, w, g, p, x, k int32
	var R, S, y, T, U, h, q, z, l, V, W, A, X, Y, i, B int32
	var n, Z, aa, C, ab, D, ac, f, r, ad, ae, e, s, E, t, F int32
	var G, u, o, af, H, ag, I, ah, ai, aj, ak, al, am int32
	J = m.G0
	c = J - 224
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	v = K & 32768
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+222)))
	if L&16 != 0 {
		goto f
	}
	if v != 0 {
		goto g
	}
d:
	m.StepsLeft = b - 1
	Fn7785(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn7791(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 224
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn7788(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
f:
	if v == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if N == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	j = int32(uint32(d) >> 24)
	if base.B2i32(4294967238 <= uint32(j-123))&base.B2i32(5 < uint32(j-91)) == 0 {
		goto j
	}
	w = j
	g = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	p = int32(uint32(d) >> 16)
	x = p & 255
	if base.B2i32(uint32(x-123) < 4294967238)|base.B2i32(uint32(x-91) < 6) == 0 {
		goto l
	}
	k = c + g
	R = 91
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(R)
	S = 93
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(S)
	y = 15
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p&y)+uint32(_consts[149]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>20)&y)+uint32(_consts[149]))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(U)
	h = g + 4
m:
	q = int32(uint32(d) >> 8)
	z = q & 255
	if base.B2i32(uint32(z-123) < 4294967238)|base.B2i32(uint32(z-91) < 6) == 0 {
		goto n
	}
	l = h + c
	V = 91
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(V)
	W = 93
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(W)
	A = 15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q&A)+uint32(_consts[149]))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&A)+uint32(_consts[149]))))
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(Y)
	i = h + 4
o:
	B = d & 255
	if base.B2i32(uint32(B-123) < 4294967238)|base.B2i32(uint32(B-91) < 6) == 0 {
		goto p
	}
	n = i + c
	Z = 91
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Z)
	aa = 93
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(aa)
	C = 15
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d&C)+uint32(_consts[149]))))
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(ab)
	D = 4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(D)%32))&C)+uint32(_consts[149]))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(ac)
	f = i + D
q:
	r = f + c
	if l1 == 0 {
		goto r
	}
	ae = 8250
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ae)
	e = -195
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = e + l1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s+195))))
	if E == 0 {
		goto t
	}
	t = e + r
	*(*uint8)(unsafe.Add(a, uint32(t+197))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s+196))))
	if F == 0 {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(t+198))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s+197))))
	if G == 0 {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(t+199))) = uint8(G)
	u = e + 3
	if u != 0 {
		e = u
		goto s
	}
	o = u + f + 197
c:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(o+c))) = uint8(af)
w:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if H == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if I != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn7788(m, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
j:
	O = 93
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[149]))))
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>28))+uint32(_consts[149]))))
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(Q)
	w = 91
	g = 4
	goto k
l:
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(p)
	h = g + 1
	goto m
n:
	*(*uint8)(unsafe.Add(a, uint32(h+c))) = uint8(q)
	i = h + 1
	goto o
p:
	*(*uint8)(unsafe.Add(a, uint32(i+c))) = uint8(d)
	f = i + 1
	goto q
r:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ad)
	goto w
t:
	o = e + f + 197
	goto c
v:
	o = e + f + 199
	goto c
u:
	o = e + f + 198
	goto c
a:
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if aj != 0 {
		goto h
	}
	goto d
	goto d
}
func Fn7859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, f, n, g, h, o, i, p, q, d, r, s, t, u, j int32
	var v, e, w, x, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
d:
	d = 0
	m.StepsLeft = b - 1
	r = Fn7840(m, l0, d, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	k = d
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
c:
	f = c + 12
	m.StepsLeft = b - 1
	Fn7833(m, l0, f, 4)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	h = 768
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if o&32 != 0 {
		goto g
	}
	i = base.B2i32(g&2048 == 0)
h:
	if i == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	q = Fn2088(m, p, f, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = q
i:
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	i = base.B2i32(g&h != h)
	goto h
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto j
	}
k:
	k = 3
	goto f
j:
	*(*uint8)(unsafe.Add(a, uint32(l1)+43)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(l1)+42)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l1)+41)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(t)
	if j != 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x | 131072
b:
	goto k
l:
	m.StepsLeft = b - 1
	Fn7787(m, l0, 8433078)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, g, n, h, i, o, j, p, q, d, r, s, k, t, f int32
	var u, v, w, e int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 != 0 {
		goto d
	}
e:
	d = 0
	m.StepsLeft = b - 1
	r = Fn7840(m, l0, d, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = d
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if 4 <= uint32(k) {
		goto f
	}
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) == f {
		goto g
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+356)))
	if v&128 != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 45455
	e = 3
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
d:
	g = c + 15
	m.StepsLeft = b - 1
	Fn7833(m, l0, g, 1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	i = 768
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if o&32 != 0 {
		goto j
	}
	j = base.B2i32(h&2048 == 0)
k:
	if j == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	q = Fn2088(m, p, g, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = q
l:
	goto e
a:
	m.StepsLeft = b
	return 0
j:
	j = base.B2i32(h&i != i)
	goto k
f:
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8575918)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = d
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+272)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u | 2048
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if w != 0 {
		e = 3
		goto b
	}
	goto c
	goto c
}
func Fn7903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, h, e, b int32
	var f, i, g, j float64
	d = l1 - 1
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+440)))
	if h == 8 {
		if uint32(d) <= 253 {
			f = float64(255)
			m.StepsLeft = a - 1
			i = Fn10526(m, base.F64_div(base.F64_convert_i32_u(l1), f), base.F64_mul(base.F64_convert_i32_s(l2), float64(1e-05)))
			c = m.M
			a = m.StepsLeft
			e = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(i, f), float64(0.5))))
		} else {
			e = l1
		}
		b = e & 255
	} else {
		if 65533 < uint32(d) {
			b = l1
		} else {
			g = float64(65535)
			m.StepsLeft = a - 1
			j = Fn10526(m, base.F64_div(base.F64_convert_i32_u(l1), g), base.F64_mul(base.F64_convert_i32_s(l2), float64(1e-05)))
			c = m.M
			a = m.StepsLeft
			b = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(j, g), float64(0.5))))
		}
	}
	m.StepsLeft = a
	return b & 65535
}
func Fn7928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, i, j, k, c, l, n, e, f, o, g, p int32
	if l3 == 0 {
		m.StepsLeft = b
		return -6
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0+h))) = base.I32_rotr(l4, int32(24))&d | base.I32_rotr(l4&d, int32(8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0+i)+4)) = j
	if l4 != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		base.MemoryCopy(m, l0+k+8, l3, l4)
	} else {
	}
	c = 0
	m.StepsLeft = b - 1
	l = Fn2087(m, c, c, c)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 4
	m.StepsLeft = b - 1
	f = Fn2087(m, l, l0+n+e, l4+e)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 16711935
	*(*int32)(unsafe.Add(a, uint32(l0+o+l4)+8)) = base.I32_rotr(f, int32(24))&g | base.I32_rotr(f&g, int32(8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l4 + p + 12
	m.StepsLeft = b
	return 0
}
func Fn7948(m *base.Module, l0 int32, l1 float64, l2 float64, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, e, f, j, g, k, l, n, h, i, c int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_ge(l1, base.F64_add(base.F64_convert_i32_s(f), float64(-2))) == b {
		c = b
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(e)+8))
		if base.F64_le(l1, base.F64_add(base.F64_convert_i32_s(f+j-1), float64(2))) == 0 {
			c = b
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(e)+4))
			if base.F64_ge(l2, base.F64_add(base.F64_convert_i32_s(g), float64(-2))) == 0 {
				c = b
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(e)+12))
				if base.F64_le(l2, base.F64_add(base.F64_convert_i32_s(g+k-1), float64(2))) == 0 {
					c = b
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(l0)))
					n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					m.StepsLeft = d - 1
					h = Fn7946(m, l, l1, l2, n, e)
					a = m.M
					d = m.StepsLeft
					i = 2130706432
					if h&i == i {
						c = b
					} else {
						*(*int32)(unsafe.Add(a, uint32(l3))) = h
						c = 1
					}
				}
			}
		}
	}
	m.StepsLeft = d
	return c
}
func Fn8100(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, r, C, s, D, t, h, c, E, F, d, G, u, v, i, j int32
	var w, x, H, I, y, e, z, f, A, J, k, B, K, l, n, o int32
	var p, q, L int32
	g = 0
	r = 1
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if C != r {
		goto d
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(b, _consts[150]))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if E == 8 {
		goto e
	}
	k = c
f:
	B = 1
	if k == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(k)+4))
	l = B
	n = 3
	o = h
	p = K + 16
	q = 0
c:
	m.StepsLeft = a - 1
	Fn672(m, n, l, p, q, o)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	m.StepsLeft = a
	return
a:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
d:
	s = 1
	m.StepsLeft = a - 1
	Fn671(m, s, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		t = 0
		l = t
		n = r
		o = g
		p = g
		q = t
		goto c
	}
h:
	m.StepsLeft = a
	return
e:
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(h)))
	d = *(*int32)(unsafe.Add(b, uint32(F)+16))
	if d == c {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if G&1 != 0 {
		goto i
	}
	y = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(y)+8))
	z = base.B2i32(e == c)
	if e == c {
		f = z
		goto b
	}
	if e != 0 {
		y = e
		goto j
	}
	f = z
b:
	A = f
k:
	if A != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, _consts[150]))
	k = J
	goto f
i:
	u = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if u == 0 {
		goto l
	}
	v = u + 1
	i = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = v - 1
	w = 0
	x = base.B2i32(j != w)
	if j == w {
		f = x
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+288))
	I = *(*int32)(unsafe.Add(b, uint32(H+i)))
	if I != c {
		v = j
		i = i + 4
		goto m
	}
	f = x
	goto b
l:
	A = 0
	goto k
g:
	l = B
	n = 9
	o = h
	p = g
	q = 18
	goto c
}
func Fn8152(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, h, i, j, k, l, n, o, b, p, q, f int32
	var e int64
	g = m.G0
	d = g - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	i = Fn709(m, 1, 8633190, d)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l-40)))
	o = m.G0
	b = o - 48
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1077936128
	*(*int32)(unsafe.Add(a, uint32(b))) = 1069547520
	m.StepsLeft = c - 1
	p = Fn8034(m, n, b, float32(1), float32(127))
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = b + 48
	if p == 1 {
		goto d
	}
	f = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto c
d:
	f = 3
	goto e
}
func Fn8283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, c, d, e, f, g, h, i, j, k, n, o, p, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = c & 3
	if d != 0 {
		e = int32(uint32(c) >> (uint(32-d<<3) % 32))
		f = b ^ (int32(uint32(e*-862048943)>>17)|e*380141568)*461845907
	} else {
		f = b
	}
	g = f ^ l
	h = 16
	i = (int32(uint32(g)>>(uint(h)%32)) ^ g) * -2048144789
	j = (int32(uint32(i)>>13) ^ i) * -1028477387
	k = int32(uint32(j)>>(uint(h)%32)) ^ j
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	n = int32(uint32(k) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(uint32(p) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(r)
	return
}
func Fn8289(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, o, f, g, h, p int32
	var i, j, k, l, n int64
	if l1 != 0 {
		goto b
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	c = Fn4501(m, l1, 8595691, 4)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		k = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if d == 10 {
		goto c
	}
	f = c
	g = d
d:
	if g == 4 {
		goto e
	}
	h = 0
	m.StepsLeft = b - 1
	Fn10345(m, h, 8192, 8680515, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	f = e + 8
	g = o
	goto d
e:
	i = int64(*(*int32)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto a
f:
	m.StepsLeft = b
	return
}
func Fn8373(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, j, k, l, d, n, o, p, q, e, r, s, f int32
	var t int32
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	j = Fn709(m, h, 8633190, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if n == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	e = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	s = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if s != 0 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8520145, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn678(m, 1, 8403590, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8375(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, i, j, k, l, c, e, n, o, p, d, q, r, s, f int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	i = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = i
	k = *(*int32)(unsafe.Add(b, _consts[152]))
	l = *(*int32)(unsafe.Add(b, _consts[153]))
	c = l
	e = k * 24
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o)+44)))
	if p&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(c+20)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if q&64 == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	Fn734(m, l1, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	f = 24
	c = c + f
	e = e - f
	goto e
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
f:
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = r + 1
	goto g
}
func Fn8383(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, n, o, f, d, e, p, g, q, r, s int32
	var t int32
	_ = s
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	l = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	o = *(*int32)(unsafe.Add(a, uint32(k-16)))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	d = Fn10596(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	g = e + 16
	if d != 0 {
		goto c
	}
d:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn4544(m, r, 8482167, 4, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, g, f, d)
	goto d
}
func Fn8412(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, g, n, f, o, p, d, e, q, h, r, i int32
	var j, k int64
	l = m.G0
	c = l - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(g) <= 11 {
		goto c
	}
	f = 8465799
d:
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c+16))) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	o = Fn4447(m, 0, 8401840, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	i = o
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
c:
	n = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[154])))
	f = n
	goto d
a:
	m.StepsLeft = b - 1
	d = Fn10596(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if d != 0 {
		goto f
	}
g:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h))) = uint8(r)
	i = e
	goto e
b:
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, h, f, d)
	goto g
}
func Fn8457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var J, K, t, u, v, w, x, L, N, y, z, A, O, B, i, e int32
	var c, j, P, Q, C, k, D, R, g, l, n, S, E, F, T, G int32
	var o, f, d, p, U, H, q, I, V, h, r, s, W int32
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch J - 1 {
	case 0:
		goto e
	case 1:
		goto a
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(K) < 2 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = t + 2
	v = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	w = 8
	x = (v<<(uint(w)%32) | int32(uint32(v)>>(uint(w)%32))) & 65535
	if x == 65534 {
		goto f
	}
	if x != 65279 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L - 2
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
e:
	z = l2 + l3<<2
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = O & -2
	i = A + B
	e = A
	c = l2
	j = B
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(z) <= uint32(c))|base.B2i32(uint32(i) <= uint32(e)) == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 0 {
		g = e
		l = c
		n = k
		goto c
	}
	D = 0
	if base.B2i32(k&1 == D)|base.B2i32(uint32(z) <= uint32(c)) == D {
		goto i
	}
	g = i
	l = c
	n = k
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S - g + n
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.StepsLeft = b
	return (l - l2) >> 2
a:
	E = l2 + l3<<2
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = T & -2
	o = F + G
	f = F
	d = l2
	p = G
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(E) <= uint32(d))|base.B2i32(uint32(o) <= uint32(f)) == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p != 0 {
		h = f
		r = d
		s = q
		goto d
	}
	I = 0
	if base.B2i32(q&1 == I)|base.B2i32(uint32(E) <= uint32(d)) == I {
		goto l
	}
	h = o
	r = d
	s = q
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W - h + s
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.StepsLeft = b
	return (r - l2) >> 2
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = N - y
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	goto a
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(c))) = P | Q<<8
	C = 2
	e = e + C
	c = c + 4
	j = j - C
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = i + 1
	l = c + 4
	n = R
	goto c
k:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	H = 2
	f = f + H
	d = d + 4
	p = p - H
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = o + 1
	r = d + 4
	s = V
	goto d
}
func Fn8467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	a := m.M
	var Q, R, r, s, t, u, v, S, T, w, x, y, U, g, d, b int32
	var z, V, A, B, C, W, D, E, k, F, X, i, l, n, Y, G int32
	var H, Z, h, e, c, I, aa, J, K, L, ab, N, O, o, P, ac int32
	var j, p, q, ad int32
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch Q - 1 {
	case 0:
		goto k
	case 1:
		goto e
	default:
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(R) < 2 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = r + 2
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	u = 8
	v = (t<<(uint(u)%32) | int32(uint32(t)>>(uint(u)%32))) & 65535
	if v == 65534 {
		goto l
	}
	if v != 65279 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S - 2
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
k:
	x = l2 + l3<<2 - 4
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = y + U&-2
	d = y
	b = l2
a:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if base.B2i32(uint32(x) <= uint32(b))|base.B2i32(uint32(g) <= uint32(d)) == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != g {
		i = d
		l = k
		n = b
		goto g
	}
	F = 0
	if base.B2i32(k&1 == F)|base.B2i32(uint32(x) <= uint32(b)) == F {
		goto n
	}
	i = g
	l = k
	n = b
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y - i + l
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.StepsLeft = f
	return (n - l2) >> 2
e:
	G = l2 + l3<<2 - 4
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = H + Z&-2
	e = H
	c = l2
b:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if base.B2i32(uint32(G) <= uint32(c))|base.B2i32(uint32(h) <= uint32(e)) == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != h {
		j = e
		p = o
		q = c
		goto h
	}
	P = 0
	if base.B2i32(o&1 == P)|base.B2i32(uint32(G) <= uint32(c)) == P {
		goto p
	}
	j = h
	p = o
	q = c
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad - j + p
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = f
	return (q - l2) >> 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = T - w
	*(*int32)(unsafe.Add(a, uint32(l4))) = w
	goto e
i:
	d = z
	b = b + 4
	goto a
m:
	z = d + 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = V | A<<8
	switch A&252 - 216 {
	case 0:
		goto q
	default:
	case 4:
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	d = C
	b = b + 8
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = B<<10&1047552 | E&1023 + 65536
	d = C
	b = b + 4
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto i
q:
	if uint32(g) <= uint32(z) {
		goto c
	}
	C = d + 4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	E = W | D<<8
	switch D&252 - 216 {
	case 0:
		goto c
	default:
		goto r
	case 4:
		goto s
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = g + 1
	l = X
	n = b + 4
	goto g
j:
	e = I
	c = c + 4
	goto b
o:
	I = e + 2
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	K = aa | J<<8
	switch J&252 - 216 {
	case 0:
		goto t
	default:
	case 4:
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	e = L
	c = c + 8
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = K<<10&1047552 | O&1023 + 65536
	e = L
	c = c + 4
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	goto j
t:
	if uint32(h) <= uint32(I) {
		goto d
	}
	L = e + 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	O = ab | N<<8
	switch N&252 - 216 {
	case 0:
		goto d
	default:
		goto u
	case 4:
		goto v
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = h + 1
	p = ac
	q = c + 4
	goto h
}
func Fn8590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var d, f, e, a, g, i, h, j int32
	d = l0
	f = int32(*(*uint16)(unsafe.Add(c, uint32(l2))))
	e = d & 64512
	a = l1
	g = base.B2i32(f == 0)
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	if e != 56320 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	m.StepsLeft = b
	return a + 4
b:
	if e == 56320 {
		h = 1023
		*(*int32)(unsafe.Add(c, uint32(l1))) = d&h | f&h<<10 + 65536
		j = 0
		*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(j)
		m.StepsLeft = b
		return l1 + 4
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	i = 0
	*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(i)
	a = a + 4
	g = 1
	goto a
d:
	*(*int32)(unsafe.Add(c, uint32(a))) = d
	m.StepsLeft = b
	return a + 4
c:
	if e != 55296 {
		goto d
	}
	*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(d)
	m.StepsLeft = b
	return a
}
func Fn8683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, n, u, v, w, o, i, p, f, x, y, d, e, q, j int32
	var z, A, r, B, C, g, h, s, k, D, E, l, F int32
	t = m.G0
	c = t - 272
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+264)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+268)) = l0
	*(*int32)(unsafe.Add(b, uint32(c)+260)) = l2
	n = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+268, c+264, c, 64, c+260)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	o = v + 1
	i = c
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = o - 1
	if p == 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(b, uint32(i)))
	x = int32(*(*uint16)(unsafe.Add(b, _consts[155])))
	y = int32(*(*uint16)(unsafe.Add(b, _consts[156])))
	d = x - 1
	e = y
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d < e {
		goto c
	}
	q = int32(uint32(d+e) >> 1)
	j = q & 2147483646
	z = *(*int32)(unsafe.Add(b, uint32(q<<2|4)+uint32(_consts[157])))
	if uint32(z) < uint32(f) {
		goto k
	}
	A = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[157])))
	if uint32(A) <= uint32(f) {
		goto c
	}
	d = j - 2
	goto b
j:
	F = *(*int32)(unsafe.Add(b, uint32(c)+264))
	n = F
	goto f
a:
	m.G0 = c + 272
	m.StepsLeft = a
	return l
g:
	l = 0
	goto a
h:
	m.StepsLeft = a
	return 0
l:
	l = r
	goto a
m:
	if e <= d {
		l = r
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(b, _consts[158])))
	C = int32(*(*uint16)(unsafe.Add(b, _consts[155])))
	g = B - 1
	h = C
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g < h {
		goto e
	}
	s = int32(uint32(g+h) >> 1)
	k = s & 2147483646
	D = *(*int32)(unsafe.Add(b, uint32(s<<2|4)+uint32(_consts[157])))
	if uint32(D) < uint32(f) {
		goto n
	}
	E = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[157])))
	if uint32(E) <= uint32(f) {
		goto e
	}
	g = k - 2
	goto d
o:
	r = base.B2i32(e <= d)
	goto m
c:
	goto o
k:
	e = j + 2
	goto b
p:
	if h <= g {
		o = p
		i = i + 4
		goto i
	}
	goto l
e:
	goto p
n:
	h = k + 2
	goto d
}
func Fn8704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, j, k, e, d, f, g, l, n, h, o, p, q, r, s int32
	var t, B, u, v, C, w, D, E, x, F, y, z, G, H, i int32
	_ = G
	A = m.G0
	c = A - 16
	m.G0 = c
	if l1 != 4 {
		goto a
	}
	j = 8436074
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if k == 0 {
		goto d
	}
	e = l0 + 1
	d = j
	f = 3
	g = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(f == l)|(base.B2i32(g != n)|base.B2i32(n == l)) != 0 {
		q = d
		r = g
		goto f
	}
	h = 1
	o = d + h
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if p != 0 {
		e = e + h
		d = o
		f = f - h
		g = p
		goto e
	}
	q = o
	r = 0
f:
	s = q
	t = r
g:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if t-B != 0 {
		goto a
	}
	u = 1
	m.StepsLeft = a - 1
	v = Fn5008(m, u, 4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(v))) = 11569280
	y = v
	z = u
h:
	G = 12722496
	H = *(*int32)(unsafe.Add(b, _consts[159]))
	m.StepsLeft = a - 1
	Fn10608(m, H)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[160])) = z
	*(*int32)(unsafe.Add(b, _consts[159])) = y
	i = 0
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
a:
	w = -1
	m.StepsLeft = a - 1
	D = Fn8715(m, l0, l1, c+12, c+8, 1, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == -1 {
		i = w
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if x == 0 {
		i = w
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	y = F
	z = x
	goto h
d:
	s = j
	t = 0
	goto g
b:
	m.StepsLeft = a
	return 0
}
func Fn8707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, c, e, h, p, D, E, q, r, s, i, f, F, t, d, j int32
	var g, u, v, G, H, w, x, y, k, l, z, A, B, C, n int32
	o = 0
	if l2 != -1 {
		goto g
	}
	d = l0
	j = 0
	g = o
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if u == 0 {
		n = g
		goto a
	}
	if j == 0 {
		goto i
	}
	A = j
	B = g
j:
	C = 1
	d = d + C
	j = A - C
	g = B
	goto h
a:
	m.StepsLeft = b
	return n
b:
	n = 0
	goto a
g:
	c = l0
	e = l2
	h = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		n = h
		goto a
	}
	if l3 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if p != 0 {
		goto l
	}
	q = 2
	r = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if r&q != 0 {
		i = q
		goto d
	}
	s = 4
	if r&s != 0 {
		i = s
		goto d
	}
c:
	i = 1
d:
	f = i
m:
	if uint32(e) < uint32(f) {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if F == l1&255 {
		goto n
	}
	t = h
o:
	c = c + f
	e = e - f
	h = t
	goto k
l:
	if c == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p+D))))
	f = E
	goto m
n:
	t = c
	goto o
i:
	if l3 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if v != 0 {
		goto p
	}
	w = 2
	x = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if x&w != 0 {
		k = w
		goto f
	}
	y = 4
	if x&y != 0 {
		k = y
		goto f
	}
e:
	k = 1
f:
	l = k
q:
	if l == 0 {
		goto b
	}
	if l1&255 == u {
		goto r
	}
	z = g
s:
	A = l
	B = z
	goto j
p:
	if d == 0 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(v+G))))
	l = H
	goto q
r:
	z = d
	goto s
}
func Fn8746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var l, s, b, n, o, d, t, p, u, e, f, g, h, i, j, k int32
	var q, v, w, r, x int32
	l = 0
	s = m.G0
	b = s - 528
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l0 + 16
	n = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = l
	o = n
	d = l
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != 0 {
		goto e
	}
	m.G0 = b + 528
	m.StepsLeft = a
	return d
f:
	x = *(*int32)(unsafe.Add(c, uint32(b)+8))
	o = x
	d = g
	goto d
e:
	t = *(*int32)(unsafe.Add(c, uint32(l1)+32))
	m.StepsLeft = a - 1
	p = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+12, b+8, b+16, 128, b+4)
	c = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	e = p
	f = b + 12 + p<<2
	g = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(c, uint32(f)))
	if uint32(h) < 4352 {
		goto a
	}
	i = 126
	j = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) <= uint32(j) {
		goto a
	}
	k = int32(uint32(i+j) >> 1)
	q = k << 3
	v = *(*int32)(unsafe.Add(c, uint32(q)+uint32(_consts[161])))
	if uint32(h) < uint32(v) {
		i = k
		goto b
	}
	w = *(*int32)(unsafe.Add(c, uint32(q)+uint32(_consts[162])))
	if uint32(h) <= uint32(w) {
		goto i
	}
	j = k + 1
	goto b
g:
	m.StepsLeft = a
	return 0
c:
	e = e - 1
	f = f - 4
	g = r + g
	goto h
a:
	r = 1
	goto c
i:
	r = 2
	goto c
}
func Fn8772(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, s, g, t, c, u, v, h, i, w, j, k, l, n, x int32
	var o, p, y, z, A, q, d, r, B int32
	e = 0
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != f {
		goto d
	}
	c = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn689(m, c, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i != 0 {
		o = i
		goto c
	}
	j = c
	k = 9
	l = h
	n = 4
f:
	m.StepsLeft = a - 1
	Fn672(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	p = Fn8721(m, o, 1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	z = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = z
	q = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if q == 0 {
		goto b
	}
	d = q
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	if r == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn735(m, l1, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = d + 4
	goto g
d:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	o = v
	goto c
}
func Fn8820(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, g, q, r, d, s, h, i, j, t, f, k int32
	var u, e, v int32
	var w int64
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	o = Fn709(m, n, 8389199, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	g = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn8816(m, g, q, r, g, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == l1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h&65280 == 0 {
		e = d
		goto c
	}
	if h&255 == 10 {
		goto d
	}
	f = d
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
	e = f
c:
	w = *(*int64)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = i + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if t == 0 {
		e = j
		goto c
	}
	f = j
	goto e
}
func Fn8906(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, g, h, q, r, i, d, j, k, l, s, e, n, t int32
	var c, u int32
	var v int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-88)))
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f-84)))
	i = g + r*40
	d = i + 8
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if j&65280 == 0 {
		c = d
		goto a
	}
	if j&255 == 10 {
		goto d
	}
	e = d
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	c = e
a:
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8591515, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = k + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if s == 0 {
		c = l
		goto a
	}
	e = l
	goto e
}
func Fn8915(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, f, d, g, o, h, p, e, q, r int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	l = Fn709(m, k, 8627875, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	f = j - 8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&64 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&64 == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto d
e:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	goto g
}
func Fn8932(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, g, q, h, r, e, i, j, k, s, f, l, t int32
	var c, u int32
	var v int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if p == -1 {
		goto c
	}
	h = d + -64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8591515, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	m.StepsLeft = b
	return
d:
	e = d - 72
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&65280 == 0 {
		c = e
		goto a
	}
	if i&255 == 10 {
		goto f
	}
	f = e
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
	c = f
a:
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if s == 0 {
		c = k
		goto a
	}
	f = k
	goto g
}
func Fn8943(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, j, d, k, f, l, n, o, e, p, q, r, g, s int32
	var t, u, v, w, x, y int32
	_, _ = p, v
	h = m.G0
	c = h - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(b, uint32(d-48)))
	if k == -1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(d-120)))
	o = *(*int32)(unsafe.Add(b, uint32(d-104)))
	e = 0
	m.StepsLeft = a - 1
	p = Fn114(m, n, o, e, 8501437, 11, c, e, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if r == 0 {
		goto b
	}
	g = c + 16
	m.StepsLeft = a - 1
	Fn770(m, d-40, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(b, uint32(t)+16))
	m.StepsLeft = a - 1
	v = Fn719(m, l1, u, 2, c, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
d:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8591515, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8986(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, f, p, g, q, h, r, s, c, t, i, j, k, u, e int32
	var l, v, d, w int32
	var x int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(f-48)))
	if p == -1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(f-96)))
	r = *(*int32)(unsafe.Add(a, uint32(h)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	c = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8591515, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i&65280 == 0 {
		d = c
		goto b
	}
	if i&255 == 10 {
		goto g
	}
	e = c
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	d = e
b:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if u == 0 {
		d = k
		goto b
	}
	e = k
	goto h
}
func Fn8993(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, f, l, n, o, p, q, r, g, s, e, t int32
	var u, h, v, w, x int32
	_, _ = q, t
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = d - 48
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	g = d - 40
	s = *(*int32)(unsafe.Add(a, _consts[165]))
	e = 0
	m.StepsLeft = b - 1
	t = Fn719(m, g, s, e, e, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[165]))
	v = *(*int32)(unsafe.Add(a, uint32(h)+256))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, h, g, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-24))) = w
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[163]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = *(*int32)(unsafe.Add(a, _consts[164]))
	m.StepsLeft = b - 1
	q = Fn527(m, p, 0, 8567870, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9006(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, d, f, r, g, s, c, t, u, v, w, x, h, i, j int32
	var k, l, n, y, z, A, o, B, C, p, D int32
	e = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	f = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != f {
		goto c
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch t - 7 {
	case 0:
		h = 1
		goto d
	case 1:
		goto e
	default:
	}
	h = 0
d:
	i = h
f:
	if i != 0 {
		goto g
	}
	j = c
	k = 9
	l = 1
	n = 10
h:
	m.StepsLeft = b - 1
	Fn672(m, k, l, 0, n, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 7 {
		goto i
	}
	o = d + 12
	m.StepsLeft = b - 1
	B = Fn9002(m, c, 4842, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	p = o
j:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto b
c:
	g = 1
	m.StepsLeft = b - 1
	Fn671(m, g, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = *(*int32)(unsafe.Add(a, _consts[166]))
	m.StepsLeft = b - 1
	x = Fn4716(m, v, w)
	a = m.M
	b = m.StepsLeft
	i = x
	goto f
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	p = A + 24
	goto j
}
func Fn9045(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, c, e, k, l, n, o, f, p, g, q, r, s, h, t int32
	var u, i int32
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	l = Fn709(m, k, 8428243, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e-4128)))
	if o == 0 {
		goto c
	}
	g = e - 4104
	m.StepsLeft = b - 1
	q = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	h = Fn1590(m, g, q, r, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u&64 != 0 {
		goto d
	}
	i = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8576671, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
d:
	i = 6
	goto e
}
func Fn9114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, d, e, i, q, j, r, s, t, f, g, u, k, l int32
	var v, w, x, y, z, n, A, B, C, c, D, E int32
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 1
	m.StepsLeft = b - 1
	o = Fn9115(m, l0, h, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == d {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = 9
	if q&j != j {
		f = d
		goto b
	}
	switch i - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		f = d
	}
b:
	g = f
c:
	if g != 0 {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	v = Fn4988(m, k+16, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if x != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	n = Fn3106(m, z, l1, l2, l3, l, v)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n == 0 {
		goto m
	}
	c = n
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	if l4 != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return -1
f:
	g = 1
	goto c
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if s != 13 {
		f = d
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	f = base.B2i32(t == 10)
	goto b
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	g = base.B2i32(r == 10)
	goto c
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if u&4 != 0 {
		goto d
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn4647(m, l0+56)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto l
m:
	m.StepsLeft = b - 1
	B = Fn3107(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto n
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	goto p
}
func Fn9118(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, d, k, l, n, e, o, f, p, g, q, r, s int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	k = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d-4060))))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d-4059))))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(o)
	f = *(*int32)(unsafe.Add(a, uint32(d-4056)))
	if f != -1 {
		goto c
	}
	g = 0
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(g)
	m.StepsLeft = b - 1
	Fn735(m, l1, c+14)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn735(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn735(m, l1, c+10)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(p)
	g = f
	goto d
}
func Fn9127(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, e, f, o, g, p, d, q, r, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	l = Fn709(m, k, 8513353, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(j-4128)))
	if e == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g <= 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn3127(m, e, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&64 != 0 {
		goto f
	}
	h = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8576671, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8680676, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	h = 6
	goto g
}
func Fn9131(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, e, d, k, f, l, g, h, n, o, p, c, q, r, s int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	e = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(d-4128)))
	if k == 0 {
		goto c
	}
	g = d - 4096
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto d
	}
	c = h
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8576671, f)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	n = Fn9097(m, e, d-4168)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	c = p
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9144(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, i, d, k, l, n, e, o, p, f, q, r, s, g, t int32
	var h int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	j = *(*int32)(unsafe.Add(b, uint32(c)+24))
	i = j & 240
	if i != 0 {
		goto d
	}
	f = l0 + 72
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if q != 0 {
		h = f
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn9048(m, c)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto c
	}
	g = 0
	m.StepsLeft = a - 1
	Fn9051(m, g, c, g, g, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return h
e:
	h = l0 + 48
	goto a
d:
	if i != 32 {
		goto e
	}
	d = l0 + 72
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if k != 0 {
		h = d
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn9048(m, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	o = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if o&64 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = p + 1
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 262
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = 6
	m.StepsLeft = a
	return d
}
func Fn9146(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, e, l, n, g, o, p, q, r, f, h, d, i, s, j int32
	var t, u, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	k = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k + 1
	e = c - -64
	l = *(*int32)(unsafe.Add(a, uint32(c)+24))
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn9032(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l&4096 == 0 {
		goto e
	}
	g = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != 46 {
		f = g
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if p == 0 {
		goto f
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if q != 46 {
		f = g
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	f = base.B2i32(r == 0)
c:
	h = f
g:
	if h != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d != 0 {
		goto h
	}
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if u != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	h = 1
	goto g
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto i
l:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	m.StepsLeft = b - 1
	Fn4647(m, l0+72)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto k
}
func Fn9211(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, c, p, q, r, s, e, g, h, i, t, f, j int32
	var u, d, v int32
	var w int64
	_ = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n-24)))
	c = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if c != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[167]))
	m.StepsLeft = b - 1
	r = Fn506(m, q, 8543237, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
f:
	e = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&65280 == 0 {
		d = e
		goto a
	}
	if g&255 == 10 {
		goto g
	}
	f = e
h:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	d = f
a:
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
c:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if p != 0 {
		goto f
	}
	goto d
g:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = h + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if t == 0 {
		d = i
		goto a
	}
	f = i
	goto h
}
func Fn9212(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, c, p, q, r, s, e, g, h, i, t, f, j int32
	var u, d, v int32
	var w int64
	_ = r
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n-24)))
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[167]))
	m.StepsLeft = b - 1
	r = Fn506(m, q, 8543237, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
f:
	e = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g&65280 == 0 {
		d = e
		goto a
	}
	if g&255 == 10 {
		goto g
	}
	f = e
h:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	d = f
a:
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
c:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if p != 0 {
		goto f
	}
	goto d
g:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = h + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if t == 0 {
		d = i
		goto a
	}
	f = i
	goto h
}
func Fn9268(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, e, n, o, p, q, r, c, s, d, f, t int32
	var g, u, v, w int32
	_ = p
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 4 {
		goto c
	}
	m.StepsLeft = b - 1
	j = Fn9262(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if l != 0 {
		goto b
	}
	e = j
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(n) <= uint32(e) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = r + e<<4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if s != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
b:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = i
	goto d
a:
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, _consts[168]))
	m.StepsLeft = b - 1
	p = Fn506(m, o, 8560567, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g == f {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn4646(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn9307(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, f, p, q, g, r, c, s, t, u, h, i, j, v int32
	var e, k, w, d, x int32
	var y int64
	_ = t
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = o - 16
	m.StepsLeft = b - 1
	p = Fn9289(m, f, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if r != 0 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, _consts[167]))
	m.StepsLeft = b - 1
	t = Fn506(m, s, 8480498, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h&65280 == 0 {
		d = c
		goto b
	}
	if h&255 == 10 {
		goto i
	}
	e = c
j:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	d = e
b:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l1))) = y
	goto e
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != 0 {
		goto h
	}
	goto g
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = i + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if v == 0 {
		d = j
		goto b
	}
	e = j
	goto j
}
func Fn9353(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, c, f, p, g, q, h, r, s, d, e, t, u, v int32
	var w, x, i, j, k int32
	_ = w
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	o = m.G0
	c = o - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, _consts[169]))
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)+24))
	m.StepsLeft = a - 1
	g = Fn4508(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[169]))
	r = *(*int32)(unsafe.Add(b, uint32(h)+20))
	s = *(*int32)(unsafe.Add(b, uint32(h)+16))
	d = s
	e = r * 24
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if t != 0 {
		goto h
	}
b:
	i = 24
	d = d + i
	e = e - i
	goto f
d:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	m.G0 = c + 16
	m.StepsLeft = a
	return
e:
	j = 7
	k = 10397548
	goto c
g:
	j = 775
	k = g
	goto c
h:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn770(m, u, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn4551(m, g, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, c, f, g, h, j, d, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	_, _, _, _, _ = l, o, q, s, u
	e = 0
	i = m.G0
	c = i - 16
	m.G0 = c
	if base.B2i32(l0 == e)|base.B2i32(l2 == e) != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if f == 0 {
		goto b
	}
	g = l2 + 16
	m.StepsLeft = a - 1
	h = Fn9379(m, l0, g, f, 0, 1)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	d = 0
	k = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	m.StepsLeft = a - 1
	l = Fn9430(m, l0, h, 8509392, d, g, k, l1, d, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 1735166787606
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8573869
	m.StepsLeft = a - 1
	o = Fn1360(m, 0, c+4)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn1364(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn1306(m, 8721707, 81)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn1306(m, 8648981, 31)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return
}
func Fn9433(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, f, b, g, h, i, j, k, l, n, e, o, p, q, r, s int32
	_ = p
	d = 0
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	m.StepsLeft = c - 1
	h = Fn709(m, g, 8719278, b+16)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	l = Fn9567(m, j, k, b+36)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	o = *(*int32)(unsafe.Add(a, _consts[170]))
	m.StepsLeft = c - 1
	p = Fn527(m, o, 0, 8461360, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	Fn4930(m, r)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9434(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, g, b, h, i, j, k, l, n, o, e, f, p, q, r, s int32
	var t int32
	_ = q
	d = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	m.StepsLeft = c - 1
	i = Fn709(m, h, 8513338, b+16)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn9559(m)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	n = Fn9565(m, l, b+40)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	e = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = *(*int32)(unsafe.Add(a, _consts[170]))
	m.StepsLeft = c - 1
	q = Fn527(m, p, 0, 8461360, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	Fn4930(m, s)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	e = 2
	goto d
}
func Fn9435(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, j, k, d, l, n, o, p, e, f, q, r, s int32
	var t, u int32
	_ = r
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	m.StepsLeft = c - 1
	i = Fn709(m, h, 8719257, b+16)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn9559(m)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	o = Fn9537(m, d+16, l, n, 8, 0, b+36)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	e = 3
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	q = *(*int32)(unsafe.Add(a, _consts[170]))
	m.StepsLeft = c - 1
	r = Fn527(m, q, 0, 8461360, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	Fn4930(m, t)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	e = 2
	goto d
}
func Fn9454(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, e, o, p, f, d, q, g, r, s, t, u, h int32
	var v, w, x, y, i, z, j int32
	_ = r
	k = m.G0
	c = k - 144
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	f = e - p
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+236)))
	if t&4 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	h = 0
	m.StepsLeft = b - 1
	v = Fn3157(m, u+16, h, c, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z&146 != 0 {
		goto g
	}
	j = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
a:
	m.G0 = c + 144
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, _consts[164]))
	g = 0
	m.StepsLeft = b - 1
	r = Fn527(m, q, g, 8424986, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x)+236)))
	if y&8 != 0 {
		goto i
	}
	i = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto a
i:
	i = 3
	goto j
g:
	j = 3
	goto h
}
func Fn9456(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, f, l, n, e, o, g, p, q, h, c, d, r, i, s int32
	_ = p
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	e = *(*int32)(unsafe.Add(a, uint32(f-n)))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if h != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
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
c:
	o = *(*int32)(unsafe.Add(a, _consts[164]))
	g = 0
	m.StepsLeft = b - 1
	p = Fn527(m, o, g, 8424986, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	c = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(s)
	goto e
f:
	base.MemoryCopy(m, i, h, c)
	goto g
}
func Fn9459(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, e, l, n, f, o, g, p, q, h, c, d, r, i, s int32
	_ = p
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	f = *(*int32)(unsafe.Add(a, uint32(e-n)))
	if f == 0 {
		goto c
	}
	h = f + 20
	m.StepsLeft = b - 1
	c = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(s)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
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
c:
	o = *(*int32)(unsafe.Add(a, _consts[164]))
	g = 0
	m.StepsLeft = b - 1
	p = Fn527(m, o, g, 8424986, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	base.MemoryCopy(m, i, h, c)
	goto e
}
func Fn9497(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, f, k, l, e, c, g, d, n, o, h, p, q, r, s int32
	var t int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	e = f - l
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto b
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+106)))
	if g&32 != 0 {
		goto e
	}
	if g&256 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = r - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn9540(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if d != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b
	return
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	goto g
}
func Fn9518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var R, h, F, c, G, q, r, d, s, S, H, i, t, T, U, j int32
	var u, V, W, k, X, I, J, Y, v, e, f, w, Z, K, l, x int32
	var aa, ab, n, y, ac, ad, g, z, A, L, ae, af, B, C, N, ag int32
	var ah, D, E, ai, O, P, Q, o, aj, p int32
	R = m.G0
	h = R - 16
	m.G0 = h
	if l2 != 4097 {
		p = -1
		goto a
	}
	F = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = h + 8
	q = c + 32
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(d) < uint32(r) {
		goto j
	}
	s = d
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = S & 4
	if H != 0 {
		goto l
	}
	j = d
	u = d*24 + 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == s {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+u))))
	if W != 0 {
		k = j
		goto e
	}
	j = j + 1
	u = u + 24
	goto m
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return p
c:
	if v == 3 {
		p = F
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(f) < uint32(e) {
		goto n
	}
	w = f
o:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = Z & 4
	if K != 0 {
		goto p
	}
	n = f
	y = f*24 + 8
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == w {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+y))))
	if ad != 0 {
		g = n
		goto f
	}
	n = n + 1
	y = y + 24
	goto q
j:
	s = r
	goto k
b:
	v = 3
	goto c
e:
	if uint32(r) <= uint32(k) {
		goto b
	}
	if H != 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = X + k*24
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if J != 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
t:
	v = 2
	goto c
l:
	i = d
	t = d<<4 | 8
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == s {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+t))))
	if U != 0 {
		k = i
		goto e
	}
	i = i + 1
	t = t + 16
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	goto t
s:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = J
	v = 1
	goto c
g:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if 4095 < uint32(ai) {
		p = F
		goto a
	}
	O = 4097
	base.MemoryFill(m, l1, int32(0), O)
	P = 4095
	Q = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(P) <= uint32(Q) {
		goto v
	}
	o = Q
w:
	if o != 0 {
		goto x
	}
y:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+o))) = uint8(aj)
	p = O
	goto a
n:
	w = e
	goto o
d:
	goto g
f:
	if uint32(e) <= uint32(g) {
		goto d
	}
	if K != 0 {
		goto z
	}
	B = g
	C = g*24 + 32
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == e-1 {
		goto h
	}
	N = B + 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+C))))
	if ah == 0 {
		B = N
		C = C + 24
		goto A
	}
	D = N
i:
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	goto g
p:
	l = f
	x = f<<4 | 8
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == w {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+x))))
	if ab != 0 {
		g = l
		goto f
	}
	l = l + 1
	x = x + 16
	goto B
h:
	D = e
	goto i
z:
	z = g
	A = g<<4 + 24
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == e-1 {
		goto h
	}
	L = z + 1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+A))))
	if af == 0 {
		z = L
		A = A + 16
		goto C
	}
	D = L
	goto i
v:
	o = P
	goto w
x:
	base.MemoryCopy(m, l1, E+16, o)
	goto y
}
func Fn9528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, j, k, l, d, n, o, p, q, r, s, t, u, v, w int32
	var x, f, g, y, z, A, B, C, h, D, E, i, F int32
	_ = t
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if j != 0 {
		goto b
	}
	d = e
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+106)))
	if n&4 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	t = Fn3139(m, q, r+s, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = w - x
	if uint32(l2) < uint32(f) {
		goto e
	}
	g = f
f:
	m.StepsLeft = b - 1
	y = Fn3126(m, v, l1, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+104))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = B - C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == E {
		goto g
	}
	i = 0
h:
	F = D&65527 | i
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(F)
	m.StepsLeft = b
	return y
b:
	m.StepsLeft = b - 1
	k = Fn9363(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		d = k
		goto c
	}
a:
	m.StepsLeft = b
	return 0
d:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	p = o | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(p)
	m.StepsLeft = b
	return -1
e:
	g = l2
	goto f
g:
	i = 8
	goto h
}
func Fn9531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, k, l, n, g, e, o, p, d, i, q, r, s, t, u int32
	var v, w, j, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if k != 0 {
		goto c
	}
	g = f
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		d = 0
	}
a:
	i = -1
	if d < e {
		h = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q+e < d {
		h = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	s = Fn3139(m, r, d, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+104))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = v - w
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	h = s
b:
	m.StepsLeft = b
	return h
c:
	m.StepsLeft = b - 1
	l = Fn9363(m, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		g = l
		goto d
	}
h:
	m.StepsLeft = b
	return 0
e:
	d = l1 + e
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = p + (l1 + e)
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	d = o + (l1 + e)
	goto a
}
func Fn9604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, c, l, n, o, f, g, d, p, q, h int32
	_ = j
	i = *(*int32)(unsafe.Add(a, _consts[171]))
	m.StepsLeft = b - 1
	j = Fn718(m, l0, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l5 == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if n&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = o + 1
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	f = 8
	*(*int32)(unsafe.Add(a, uint32(e-f))) = f
	*(*int32)(unsafe.Add(a, uint32(e-16))) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	h = 262
d:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = h
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	h = 6
	goto d
}
func Fn9616(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, k, l, f, g, n, o, p, e, q, r int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	k = Fn709(m, i, 8633190, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	f = d - 32
	g = d - 12
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n != 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 2
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(d-24))) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	r = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	goto d
e:
	m.StepsLeft = b - 1
	Fn4647(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9659(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, d, e, o, p, f, q, r, g, s, t, h int32
	var i, u int64
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if d == 0 {
		goto d
	}
	i = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 1 {
		goto e
	}
f:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	m.StepsLeft = b - 1
	g = Fn9658(m, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t&64 != 0 {
		goto g
	}
	h = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto i
	}
j:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = *(*int32)(unsafe.Add(a, _consts[173]))
	if o == p {
		goto a
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(int64(uint64(i)>>32)) & -3
	goto f
g:
	h = 6
	goto h
}
func Fn9686(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, l, n, f, o, p, g, q, r int32
	var s int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if d == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if p&32 != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[173]))
	if l == n {
		goto a
	}
	goto h
i:
	s = *(*int64)(unsafe.Add(a, uint32(g-16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b - 1
	Fn9640(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g-9))))
	if q&32 == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn9688(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, d, e, l, n, f, o, p, g, q, r int32
	var s int64
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if d == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if p&32 != 0 {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8425164, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[173]))
	if l == n {
		goto a
	}
	goto h
i:
	s = *(*int64)(unsafe.Add(a, uint32(g-16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b - 1
	Fn9640(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(d)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g-9))))
	if q&32 != 0 {
		goto i
	}
	goto b
	goto b
}
func Fn9694(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, f, d, g, l, n, h, o, e, p, q, r, s int32
	var t, u, v, w int32
	_ = t
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if d == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn9622(m, v, e, 0, l1)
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
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = *(*int32)(unsafe.Add(a, _consts[173]))
	if l == n {
		goto a
	}
	goto g
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f-12)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	s = *(*int32)(unsafe.Add(a, _consts[173]))
	m.StepsLeft = b - 1
	t = Fn527(m, s, 0, 8544849, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9734(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, d, g, t, u, h, v, w, x, y, i int32
	var z, A, j, e, B, k, C, f, l, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	q = Fn709(m, p, 8627875, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if d == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	x = Fn4502(m, d+44, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, _consts[174]))
	if d != z {
		f = 0
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(A)+100))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if e != B {
		f = 0
		goto c
	}
	k = 16
	m.StepsLeft = b - 1
	C = Fn4695(m, i+k, e, j+k, e)
	a = m.M
	b = m.StepsLeft
	f = base.B2i32(C == 0)
c:
	if f != 0 {
		goto f
	}
	l = 2
g:
	n = l
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	u = *(*int32)(unsafe.Add(a, _consts[173]))
	if t == u {
		goto b
	}
	goto j
e:
	n = 3
	goto h
f:
	l = 3
	goto g
}
func Fn9745(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, d, l, e, n, o, f, g, p, c, q, r, h int32
	_ = j
	i = *(*int32)(unsafe.Add(a, _consts[175]))
	m.StepsLeft = b - 1
	j = Fn718(m, l2, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = b
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(d-16))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d-12))) = l
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if n&64 != 0 {
		f = 6
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
		f = 262
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		h = 6
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
		h = 262
	}
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = h
	m.StepsLeft = b
	return
}
func Fn9757(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, x, y, d, j, z, A, k, B, C, D, e, E int32
	var l, n, h, i, o, p, F, G, q, f, r, g, s, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	w = Fn709(m, v, 8483211, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w == -1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(y-16)))
	if d == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	e = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if d != e {
		goto e
	}
f:
	t = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j != 0 {
		goto h
	}
i:
	k = 0
	m.StepsLeft = b - 1
	Fn4470(m, k, 8425164, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	A = *(*int32)(unsafe.Add(a, _consts[173]))
	if z == A {
		goto a
	}
	goto i
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if E&1 != 0 {
		goto j
	}
	q = e
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(q)+8))
	r = base.B2i32(f == d)
	if f == d {
		g = r
		goto b
	}
	if f != 0 {
		q = f
		goto k
	}
	g = r
b:
	s = g
l:
	if s == 0 {
		t = 2
		goto g
	}
	goto f
j:
	l = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if l == 0 {
		goto m
	}
	n = l + 1
	h = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = n - 1
	o = 0
	p = base.B2i32(i != o)
	if i == o {
		g = p
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+288))
	G = *(*int32)(unsafe.Add(a, uint32(F+h)))
	if G != d {
		n = i
		h = h + 4
		goto n
	}
	g = p
	goto b
m:
	s = 0
	goto l
}
func Fn9759(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, d, i, c, f, j, k, g, l, n, o, p, q, r, s int32
	var t, u, v, w, x int32
	_, _ = u, w
	h = m.G0
	e = 16
	d = h - e
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(i-e)))
	if c == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p != 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+252))
	if q == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if r&32 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	t = *(*int32)(unsafe.Add(a, _consts[173]))
	m.StepsLeft = b - 1
	u = Fn527(m, t, 0, 8462948, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8425164, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, _consts[173]))
	if j == k {
		goto a
	}
	goto g
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
c:
	m.StepsLeft = b - 1
	w = Fn718(m, l1, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9778(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, w, x, c, j, y, z, k, A, B, l, n, d, C, o, p int32
	var g, h, q, r, D, E, s, e, t, f, u, i int32
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(x-16)))
	if c == 0 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if B&83 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+256))
	if l != 26 {
		goto f
	}
	n = 0
g:
	if n != 0 {
		i = 3
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[166]))
	if d != c {
		goto h
	}
i:
	i = 3
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
j:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return
	}
k:
	m.StepsLeft = a
	return
d:
	j = *(*int32)(unsafe.Add(b, _consts[1]))
	if j != 0 {
		goto l
	}
m:
	k = 0
	m.StepsLeft = a - 1
	Fn4470(m, k, 8425164, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto k
	}
	m.StepsLeft = a
	return
l:
	y = *(*int32)(unsafe.Add(b, uint32(j)+16))
	z = *(*int32)(unsafe.Add(b, _consts[173]))
	if y == z {
		goto j
	}
	goto m
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	n = l
	goto g
h:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if C&1 != 0 {
		goto n
	}
	s = c
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(s)+8))
	t = base.B2i32(e == d)
	if e == d {
		f = t
		goto a
	}
	if e != 0 {
		s = e
		goto o
	}
	f = t
a:
	u = f
p:
	if u == 0 {
		i = 2
		goto b
	}
	goto i
n:
	o = *(*int32)(unsafe.Add(b, uint32(c)+272))
	if o == 0 {
		goto q
	}
	p = o + 1
	g = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = p - 1
	q = 0
	r = base.B2i32(h != q)
	if h == q {
		f = r
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+288))
	E = *(*int32)(unsafe.Add(b, uint32(D+g)))
	if E != d {
		p = h
		g = g + 4
		goto r
	}
	f = r
	goto a
q:
	u = 0
	goto p
}
func Fn9835(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, e, f, n, o, g, p, h, c, d, q, i, r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	c = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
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
c:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8425164, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = *(*int32)(unsafe.Add(a, _consts[173]))
	if n == o {
		goto f
	}
	goto h
d:
	base.MemoryCopy(m, i, h, c)
	goto e
}
func Fn9848(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, e, f, n, o, g, p, h, c, d, q, i, r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	c = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(r)
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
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
c:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8425164, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = *(*int32)(unsafe.Add(a, _consts[173]))
	if n == o {
		goto f
	}
	goto h
d:
	base.MemoryCopy(m, i, h, c)
	goto e
}
func Fn9867(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, z, A, B, C, n, o, D, E, p, F, q, c, r, G int32
	var H, g, h, I, s, i, t, e, f, J, u, K, L, v, j, w int32
	var k, l, N, O, x int32
	_ = G
	y = m.G0
	d = y - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	A = Fn709(m, z, 8627875, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if n == 0 {
		goto f
	}
	q = n + 132
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == 0 {
		goto g
	}
	g = r
h:
	h = *(*int32)(unsafe.Add(a, uint32(q)+16))
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(h+(I|g)<<2)))
	if s == -1 {
		goto c
	}
	i = s + h
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == c {
		k = i
		goto d
	}
	e = i
	f = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(J != g) != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != K {
		goto e
	}
	m.StepsLeft = b - 1
	L = Fn10583(m, f+16, c+16, u)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		k = e
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto c
	}
	j = v + h
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if w != c {
		e = j
		f = w
		goto i
	}
	k = j
d:
	l = k
j:
	if l == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O&64 != 0 {
		goto l
	}
	x = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
f:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto n
	}
o:
	p = 0
	m.StepsLeft = b - 1
	Fn4470(m, p, 8425164, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
n:
	D = *(*int32)(unsafe.Add(a, uint32(o)+16))
	E = *(*int32)(unsafe.Add(a, _consts[173]))
	if D == E {
		goto a
	}
	goto o
g:
	m.StepsLeft = b - 1
	G = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = H
	goto h
c:
	l = 0
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
l:
	x = 3
	goto m
}
func Fn9869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, k, l, n, d, o, f, p, q, g, h, r, c, s, t int32
	var i int32
	_ = l
	j = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if j != 0 {
		e = 12724692
	} else {
		e = 12724688
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	l = Fn718(m, l3, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = b
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(d-16))) = l2
	o = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(d-12))) = o
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = l1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if p&64 != 0 {
		g = 6
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
		g = 262
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	c = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		i = 6
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
		i = 262
	}
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = i
	m.StepsLeft = b
	return
}
func Fn9930(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, d, o, e, f, p, q, g, r, s, t int32
	var u, v, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	k = Fn709(m, j, 8627875, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[176]))
	if n != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, _consts[177]))
	if e == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, _consts[178])))
	if q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 12724756, s)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8532919, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8471724, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	g = 0
	m.StepsLeft = a - 1
	Fn10345(m, g, 2, 8501832, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
f:
	h = 2
	goto g
}
func Fn9933(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, k, l, n, d, o, e, f, p, q, g, r, s, t int32
	var u, v, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	k = Fn709(m, j, 8627875, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[176]))
	if n != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, _consts[177]))
	if e == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, _consts[178])))
	if q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	t = *(*int32)(unsafe.Add(b, uint32(e)+32))
	m.StepsLeft = a - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 12724756, s)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	d = 0
	m.StepsLeft = a - 1
	Fn4470(m, d, 8532919, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8471724, f)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	g = 0
	m.StepsLeft = a - 1
	Fn10345(m, g, 2, 8491989, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
f:
	h = 2
	goto g
}
func Fn9969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, i, f, j, k, l, d, n, o, g, p, q, r, e int32
	_, _ = j, p
	h = m.G0
	c = h - 288
	m.G0 = c
	i = *(*int32)(unsafe.Add(b, _consts[176]))
	if i == 2 {
		goto d
	}
	d = 1
	n = int32(*(*uint8)(unsafe.Add(b, _consts[27])))
	if n != d {
		e = d
		goto b
	}
	if l1 != 0 {
		goto e
	}
c:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l0
	g = c + 32
	m.StepsLeft = a - 1
	p = Fn880(m, g, 256, 8414116, c+16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9954(m, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	e = 0
b:
	m.G0 = c + 288
	m.StepsLeft = a
	return e
d:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	f = c + 32
	m.StepsLeft = a - 1
	j = Fn880(m, f, 256, 8533074, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn9956(m, 2, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	m.StepsLeft = a
	return 0
e:
	o = int32(*(*uint8)(unsafe.Add(b, _consts[179])))
	if o&1 == 0 {
		e = d
		goto b
	}
	goto c
	goto c
}
func Fn9973(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, f, b, g, h, i, j, k, l, n, o, p, d, q int32
	var r, s int64
	_ = k
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+140))
	m.StepsLeft = c - 1
	b = Fn4955(m)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	i = 1
	*(*uint8)(unsafe.Add(a, _consts[180])) = uint8(i)
	r = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	j = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	m.StepsLeft = c - 1
	k = Fn318(m, b, f)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, _consts[180])) = uint8(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	d = p - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn4930(m, b)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
}
func Fn9985(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, d, k, c, l, f, n, o, p, q, e, r int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[176]))
	if i != 2 {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[184])))
	if j != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[185]))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if k != 7 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(l) < 2 {
		goto f
	}
	m.StepsLeft = b - 1
	f = Fn4533(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		e = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p - 1
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = q
c:
	m.StepsLeft = b - 1
	Fn4566(m, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
f:
	e = c
	goto c
}
func Fn10001(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, g, f, o, e, p, q, r, s, d, t, u, h, v, w int32
	var x, y, z, A, i, B, C, D int32
	var j, k, l, E, F int64
	_, _, _, _ = p, v, y, B
	n = m.G0
	c = n - 560
	m.G0 = c
	g = 16
	f = c + g
	o = m.G0
	e = o - g
	m.G0 = e
	if f != 0 {
		goto b
	}
c:
	m.G0 = e + 16
	E = *(*int64)(unsafe.Add(b, _consts[186]))
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = E
	r = int32(*(*uint8)(unsafe.Add(b, _consts[187])))
	*(*uint8)(unsafe.Add(b, uint32(c)+40)) = uint8(r)
	F = *(*int64)(unsafe.Add(b, uint32(c)+16))
	s = *(*int32)(unsafe.Add(b, _consts[188]))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = F + base.I64_extend_i32_s(s*60)
	d = c + 32
	m.StepsLeft = a - 1
	Fn10002(m, d|9, c+8)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	h = 1
	m.StepsLeft = a - 1
	v = Fn1359(m, d, u, h, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, _consts[188]))
	*(*int32)(unsafe.Add(b, uint32(c))) = x * 60
	m.StepsLeft = a - 1
	y = Fn880(m, d, 513, 8603066, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	i = 1
	m.StepsLeft = a - 1
	B = Fn1359(m, d, A, i, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10003(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = c + 560
	m.StepsLeft = a
	return
b:
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = 0
	m.StepsLeft = a - 1
	p = Fn10427(m, 0, 1000, e+8)
	b = m.M
	a = m.StepsLeft
	j = *(*int64)(unsafe.Add(b, uint32(e)+8))
	k = 1000000000
	l = base.I64_div_u_s(j, k)
	*(*int64)(unsafe.Add(b, uint32(f))) = l
	q = base.I32_div_u_s(base.I32_wrap_i64(j-l*k), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = base.I64_extend_i32_u(q)
	goto c
a:
	m.StepsLeft = a
	return
}
func Fn10007(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, C, r, c, s, D, E, j, k, F, t, l, u, f, g int32
	var G, v, H, I, w, n, x, o, d, J, K, y, z, A, L, p int32
	var B, N, h, O, i int32
	var P int64
	_ = D
	e = 0
	q = l1 << 4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[189]))))
	if C == e {
		i = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[190])))
	c = *(*int32)(unsafe.Add(a, _consts[191]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == 0 {
		goto f
	}
	j = s
g:
	k = *(*int32)(unsafe.Add(a, uint32(r)+16))
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = *(*int32)(unsafe.Add(a, uint32(k+(F|j)<<2)))
	if t == -1 {
		goto b
	}
	l = t + k
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u == c {
		o = l
		goto c
	}
	f = l
	g = u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(G != j) != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v != H {
		goto d
	}
	m.StepsLeft = b - 1
	I = Fn10583(m, g+16, c+16, v)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		o = f
		goto c
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w == -1 {
		goto b
	}
	n = w + k
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != c {
		f = n
		g = x
		goto h
	}
	o = n
c:
	d = o
i:
	if d == 0 {
		i = e
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J != 6 {
		i = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y&65280 == 0 {
		h = d
		goto e
	}
	if y&255 == 10 {
		goto k
	}
	p = d
l:
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
	h = p
e:
	P = *(*int64)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	i = 1
a:
	m.StepsLeft = b
	return i
f:
	m.StepsLeft = b - 1
	D = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = E
	goto g
b:
	d = 0
	goto i
j:
	m.StepsLeft = b
	return 0
k:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if L == 0 {
		h = A
		goto e
	}
	p = A
	goto l
}
func Fn10020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, n, o, p, q, r, s, f, g, t, u, c, h, v, w int32
	var i, j, x, d, k, y int32
	if l5 != 16 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(b, _consts[192])))
	if l&1 == 0 {
		goto c
	}
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8503201, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
c:
	o = *(*int32)(unsafe.Add(b, _consts[176]))
	if o == 2 {
		goto g
	}
	if l5 == 8 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, _consts[27])))
	if q&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9954(m, 8414040)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn9956(m, 2, 8533010)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	if l1 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if s == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if f == 6 {
		goto h
	}
	c = f
i:
	if c == 3 {
		goto j
	}
	i = c
k:
	if i != 4 {
		goto l
	}
	j = 4
	m.StepsLeft = a - 1
	x = Fn4695(m, l1+16, j, 8550229, j)
	b = m.M
	a = m.StepsLeft
	d = base.B2i32(x == 0)
e:
	if d != 0 {
		goto b
	}
	k = 0
	m.StepsLeft = a - 1
	Fn10345(m, k, 2, 8718152, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = l1
	m.StepsLeft = a
	return 0
f:
	d = 1
	goto e
h:
	g = 6
	m.StepsLeft = a - 1
	t = Fn4695(m, l1+16, g, 8424125, g)
	b = m.M
	a = m.StepsLeft
	if t == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = u
	goto i
j:
	h = 3
	m.StepsLeft = a - 1
	v = Fn4695(m, l1+16, h, 8399441, h)
	b = m.M
	a = m.StepsLeft
	if v == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = w
	goto k
l:
	d = 0
	goto e
}
func Fn10037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, d, h, i, j, k, l, n, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	c = Fn10034(m, e, f)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	if l4 != 0 {
		goto c
	}
d:
	if l5 == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	if k == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if l&64 == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l5
a:
	m.StepsLeft = b - 1
	Fn6183(m, c, l1, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 776
		*(*int32)(unsafe.Add(a, uint32(l2))) = c + 72
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if i&64 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	goto d
g:
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
	goto h
e:
	n = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = n + 1
	goto f
}
func Fn10047(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, c, n, o, p, g, q, d, h, i, e, r, j, k, s int32
	var t, u, v int32
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(f)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	o = Fn709(m, n, 8608584, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(g-44)))
	if q == 3 {
		goto b
	}
	d = g - 72
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto d
	}
c:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8576524, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = e
e:
	m.StepsLeft = b - 1
	k = Fn10029(m, d, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	Fn10037(m, d, k, l1, 2, 0, t, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		j = i
		goto e
	}
	goto c
	goto c
}
func Fn10049(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, c, n, o, p, g, d, h, i, e, q, j, k, r, s int32
	var t, u, v int32
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(f)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	o = Fn709(m, n, 8608584, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = g - 72
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto d
	}
c:
	e = 0
	m.StepsLeft = b - 1
	Fn4470(m, e, 8576524, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = e
e:
	m.StepsLeft = b - 1
	k = Fn10029(m, d, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g-44)))
	if s == 3 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	Fn10037(m, d, k, l1, 3, 0, t, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		j = i
		goto e
	}
	goto c
	goto c
}
func Fn10063(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, d, l, n, o, f, g, e, p, q, h, c, r, i, s int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(d-32))))
	if l != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return
	}
d:
	m.StepsLeft = a
	return
e:
	o = *(*int32)(unsafe.Add(b, uint32(d-40)))
	f = *(*int32)(unsafe.Add(b, uint32(o-72)))
	if f != 0 {
		goto f
	}
g:
	e = 0
	m.StepsLeft = a - 1
	Fn4470(m, e, 8576524, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	h = e
h:
	c = h
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto j
	}
	i = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = i
	m.StepsLeft = a
	return
b:
	n = *(*int32)(unsafe.Add(b, uint32(d-44)))
	if n != 3 {
		goto e
	}
	goto c
l:
	q = *(*int32)(unsafe.Add(b, uint32(g)+12))
	h = q
	goto h
f:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if g != 0 {
		goto l
	}
	goto g
m:
	s = *(*int32)(unsafe.Add(b, uint32(c)+24))
	c = s
	goto i
j:
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if r != 1 {
		goto m
	}
	i = 3
	goto k
}
func Fn10075(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, o, p, f, q, r, s, t, h, g, i, d, j, k int32
	var u, v, c int32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l != 8 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if n != 8 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if p == r {
		goto c
	}
b:
	m.StepsLeft = b - 1
	s = Fn4434(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	m.StepsLeft = b
	return s
c:
	h = 72
	g = *(*int32)(unsafe.Add(a, uint32(f-h)))
	i = *(*int32)(unsafe.Add(a, uint32(e-h)))
	if i != 0 {
		goto e
	}
	d = 1
	if g != 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e-68)))
	if j == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f-68)))
	if k == 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if u != v {
		c = d
		goto a
	}
	c = 0
a:
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b
	return 0
e:
	if g != 0 {
		m.StepsLeft = b
		return base.B2i32(g != i)
	}
	m.StepsLeft = b
	return 1
}
func Fn10104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, y, d, c, k, z, l, A, g, t, B, u, C, v, D, h int32
	var E, n, F, o, p, q, w, G, x, e, f, H, i, r, s int32
	j = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto g
	}
	if l1 != 0 {
		s = j
		goto d
	}
	i = l2
	r = j
e:
	if l3 == 0 {
		s = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	s = i
d:
	m.StepsLeft = b
	return s
g:
	d = l2
	c = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = 0
	if base.B2i32(d == k)|base.B2i32(base.B2i32(l1 < k)|base.B2i32(c <= l1) == k) != 0 {
		i = d
		r = c
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z != 1 {
		f = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l == 0 {
		goto i
	}
	if g == 0 {
		goto j
	}
k:
	if A != 0 {
		goto l
	}
	u = 8
m:
	C = *(*int32)(unsafe.Add(a, uint32(g+u)))
	if l != 0 {
		goto n
	}
	v = 0
o:
	m.StepsLeft = b - 1
	D = Fn5025(m, C, v)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		h = 1
		goto c
	}
j:
	h = 0
c:
	if h == 0 {
		f = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch E - 1 {
	case 0:
		goto p
	case 1:
		goto f
	default:
		f = c
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d = H
	c = f
	goto h
i:
	t = 1
	if g == 0 {
		h = t
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B != 0 {
		goto k
	}
	h = t
	goto c
l:
	u = 12
	goto m
n:
	v = l + 16
	goto o
f:
	if l1 == c {
		goto q
	}
	f = c + 1
	goto a
p:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = F + 16
	if n == o {
		goto r
	}
	if n == 0 {
		goto s
	}
	if o == 0 {
		goto t
	}
	p = n
	q = o
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if w != G {
		goto v
	}
	x = 1
	if w != 0 {
		p = p + x
		q = q + x
		goto u
	}
	e = 1
b:
	if e == 0 {
		f = c
		goto a
	}
	goto f
r:
	e = 1
	goto b
s:
	e = 0
	goto b
t:
	e = 0
	goto b
v:
	e = 0
	goto b
q:
	i = d
	r = l1
	goto e
}
func Fn10128(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, j, g, k, h, c, d, l, n, e, o, p, q, r, s, t int32
	var u, v, i int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(b, uint32(j)+36))
	k = *(*int32)(unsafe.Add(b, uint32(g)+12))
	h = *(*int32)(unsafe.Add(b, uint32(g)+16))
	c = h
	d = 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) < uint32(c) {
		goto d
	}
e:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if n == 47 {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	m.T0[f].(func(*base.Module, int32, int32, int32))(m, u, c, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
g:
	i = 1
	c = c - i
	d = d + i
	goto c
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if l != 60 {
		goto g
	}
	goto e
f:
	m.StepsLeft = a - 1
	e = Fn4988(m, c, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 62
	*(*uint8)(unsafe.Add(b, uint32(e+d-1))) = uint8(p)
	q = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, q, e, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn10135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, h, i, j, k, l, d, n, o, p, q, r, s, e int32
	var t, u, v, w, x int32
	f = m.G0
	c = f - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	e = Fn10134(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, u, e)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if h == 0 {
		goto b
	}
	if l2 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	k = Fn4445(m, c+28, 0, 8648804, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
e:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(b, uint32(c)+28))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	m.T0[p].(func(*base.Module, int32, int32, int32))(m, n, o, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn4930(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l2
	m.StepsLeft = a - 1
	i = Fn4445(m, c+28, 0, 8648795, c+16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		d = i
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn10150(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, g, c, h, i, j, k, l, n, o, e, p, q, r, s int32
	var t, u, v int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+240)))
	if f == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if g != 7 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(h) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	i = Fn4533(m, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l - 1
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	e = Fn4542(m, o, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if q == 1 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	m.StepsLeft = b - 1
	Fn733(m, e, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = v + 1
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	r = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	goto e
}
func Fn10181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, o, g, h, p, q, i, j, r, k, s, t, u, c, v int32
	var l, d, w, e, x int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f)+360))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+271)))
	if g != 0 {
		h = 524288
	} else {
		h = 0
	}
	*(*int32)(unsafe.Add(a, uint32(f)+360)) = o&-524289 | h
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = *(*int32)(unsafe.Add(a, uint32(q)+296))
	if g != 0 {
		j = 0
	} else {
		j = 100000000
	}
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i)+28)) = j
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+270)) = uint8(r)
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	t = Fn6116(m, s, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		m.StepsLeft = b
		return 0
	}
	if t != 0 {
		e = 0
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(k)+12))
		if c != 0 {
			v = *(*int32)(unsafe.Add(a, uint32(c)+388))
			if v != 0 {
				l = c + 384
			} else {
				l = 0
			}
			d = l
		} else {
			d = 0
		}
		if d == 0 {
			e = 1
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(d)+12))
			e = base.B2i32(uint32(w) < 2)
		}
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+270)) = uint8(x)
	m.StepsLeft = b
	return e
}
func Fn10252(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var f, j, e, g, k, c, l, n, h, o, b, p, q, r, s, i int32
	_, _, _ = l, p, r
	f = 0
	j = m.G0
	e = j - 32
	m.G0 = e
	m.StepsLeft = a - 1
	g = Fn5275(m, l0, f, f)
	d = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn10246(m, g)
	d = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(d, uint32(h)+16)) = 0
	i = h
b:
	m.G0 = e + 32
	m.StepsLeft = a
	return i
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(d, uint32(e))) = 8738847
	c = 0
	m.StepsLeft = a - 1
	l = Fn5494(m, c, c, c, c, c, 25, 1516, 3, c, c, c, c, c, 8461360, e)
	d = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	i = f
	goto b
d:
	*(*int32)(unsafe.Add(d, uint32(e)+16)) = 8760109
	b = 0
	m.StepsLeft = a - 1
	p = Fn5494(m, b, b, b, b, b, 25, 2, 3, b, b, b, b, b, 8461360, e+16)
	d = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn5267(m, g)
	d = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = b
	goto b
}
func Fn10253(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, n, f, o, g, p, c, h, q, r, i, d, s, j, t int32
	var k, u, v, w, x int32
	_ = l
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if g != 0 {
		goto j
	}
k:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if c != 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if j != 0 {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if k != 0 {
		goto p
	}
b:
	w = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	l = Fn5267(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn5318(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn5318(m, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto k
l:
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h == 0 {
		d = c
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if q != 0 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn5402(m, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 0
	d = i
c:
	m.StepsLeft = a - 1
	Fn6044(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn5402(m, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto o
p:
	u = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10263(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, h, p, q, e, r, f, s, t, i, u, j, v, k, w int32
	var l, x, y, n, z, o, A, B, c int32
	g = 0
	d = -1
	if l0 == g {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = q
e:
	if e == 0 {
		c = d
		goto a
	}
	if e == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = r
g:
	if f == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch s - 13 {
	case 0, 2:
		j = g
		goto c
	case 1:
		goto h
	default:
		c = d
	}
a:
	m.StepsLeft = b
	return c
d:
	e = 0
	goto e
f:
	f = 0
	goto g
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn5291(m, v, 8664280)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if k < 0 {
		c = d
		goto a
	}
	l = k + j
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x != 0 {
		goto i
	}
	o = l
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5322(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = o
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	i = Fn5260(m, t, 1, l0+28)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if i < 0 {
		c = d
		goto a
	}
	j = i
	goto c
b:
	m.StepsLeft = b
	return 0
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	n = Fn5291(m, y, 8761975)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if n < 0 {
		c = d
		goto a
	}
	o = l + n
	goto j
}
func Fn10330(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, h, n, d, e, o, i, p, q, r, f, s, t int32
	var g int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if h == 8 {
		goto e
	}
	d = 0
f:
	m.StepsLeft = b - 1
	e = Fn10331(m, c+12)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		g = 2
		goto b
	}
	if h == 8 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[193]))
	m.StepsLeft = b - 1
	f = Fn1063(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f-8))) = e
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f-4))) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = 776
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto h
	}
a:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = n - 8
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	g = 3
	goto b
i:
	m.StepsLeft = b - 1
	Fn10253(m, i)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10347(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, h, c, f, d, l, e, n, i, o, p, q, r, j int32
	_ = q
	g = 0
	k = m.G0
	h = 16
	c = k - h
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	m.StepsLeft = b - 1
	d = Fn3160(m, f+h, 8608286, l1|65536, c+12, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 6022
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6023
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6024
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	p = o | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(p)
	m.StepsLeft = b - 1
	q = Fn3129(m, d, i, e, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = g
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
b:
	j = -1
	goto c
}
func Fn10360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, h, e, g, k, l, n, o, p, f, q, r, i, s, t int32
	var d int32
	_ = o
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = l0
	j = m.G0
	h = 16
	e = j - h
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	m.StepsLeft = a - 1
	g = Fn3160(m, l0+h, 8608286, 65705, l1, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if g == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn903(m, g, -1073741824, e+12, 8)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	d = t
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	o = Fn3120(m, g, 3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if l1 == 0 {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f == 0 {
		d = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if q&64 != 0 {
		d = c
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	i = r - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = i
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = c
	goto a
}
func Fn10385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, i, j, k, g, l, h, n, f, d, o, p, q, r, s, t int32
	var c int32
	if l2 != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
	e = 8684049
h:
	if l0 == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if i == 0 {
		goto c
	}
	if l3&4 != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	g = Fn10386(m, l0, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g != -1 {
		c = g
		goto b
	}
	if l3&2 != 0 {
		goto c
	}
	h = 0
	m.StepsLeft = a - 1
	Fn10345(m, h, 8, 8392233, h)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	f = -1
	m.StepsLeft = a - 1
	d = Fn10384(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		c = f
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if p == 0 {
		c = f
		goto b
	}
	if l3&1 != 0 {
		goto k
	}
d:
	m.StepsLeft = a - 1
	s = Fn10386(m, d, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
b:
	m.StepsLeft = a
	return c
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	goto f
g:
	e = l1
	goto h
i:
	m.StepsLeft = a - 1
	j = Fn1424(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		c = -1
		goto b
	}
	goto j
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	q = Fn1424(m, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = f
		goto b
	}
	goto d
	goto d
}
func Fn10442(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, d, r, h, f, s, g, i, j, k, l, e, c, t, n, u int32
	var o int32
	var p int64
	q = m.G0
	d = q - 16
	m.G0 = d
	m.StepsLeft = a - 1
	r = m.Wasi_snapshot_preview1.Environ_sizes_get(m, d+12, d+8)
	b = m.M
	a = m.StepsLeft
	if r&65535 == 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn10413(m, 71)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(b, _consts[19])) = o
	m.G0 = d + 16
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h == 0 {
		goto g
	}
	f = h + 1
	if f == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	g = Fn10607(m, s)
	b = m.M
	a = m.StepsLeft
	if g == 0 {
		goto b
	}
	i = 4
	j = 0
	if f == j {
		e = j
		goto c
	}
	p = base.I64_extend_i32_u(f) * base.I64_extend_i32_u(i)
	k = base.I32_wrap_i64(p)
	if uint32(f|i) < 65536 {
		e = k
		goto c
	}
	if base.I32_wrap_i64(int64(uint64(p)>>32)) != 0 {
		goto h
	}
	l = k
i:
	e = l
c:
	m.StepsLeft = a - 1
	c = Fn10607(m, e)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c-4))))
	n = 0
	if base.B2i32(t&3 == n)|base.B2i32(e == n) != 0 {
		goto d
	}
	base.MemoryFill(m, c, int32(0), e)
d:
	if c != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn10608(m, g)
	b = m.M
	a = m.StepsLeft
b:
	m.StepsLeft = a - 1
	Fn10413(m, 70)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = 29503492
	goto a
j:
	m.StepsLeft = a - 1
	u = m.Wasi_snapshot_preview1.Environ_get(m, c, g)
	b = m.M
	a = m.StepsLeft
	if u&65535 == 0 {
		o = c
		goto a
	}
	m.StepsLeft = a - 1
	Fn10608(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto f
h:
	l = -1
	goto i
}
func Fn10448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, e, f, g, l, c, n, o, h, p, i, j int32
	k = m.G0
	d = k - 16
	m.G0 = d
	m.StepsLeft = a - 1
	e = Fn10440(m, l0, d+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	f = -1
	if e == f {
		*(*int32)(unsafe.Add(b, _consts[15])) = 44
		j = f
	} else {
		g = *(*int32)(unsafe.Add(b, _consts[194]))
		l = m.G0
		c = l - 16
		m.G0 = c
		m.StepsLeft = a - 1
		n = Fn10596(m, g)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		o = m.Wasi_snapshot_preview1.Path_readlink(m, e, g, n, l1, l2, c+12)
		b = m.M
		a = m.StepsLeft
		h = o & 65535
		if h != 0 {
			*(*int32)(unsafe.Add(b, _consts[15])) = h
			i = -1
		} else {
			p = *(*int32)(unsafe.Add(b, uint32(c)+12))
			i = p
		}
		m.G0 = c + 16
		j = i
	}
	m.G0 = d + 16
	m.StepsLeft = a
	return j
}
func Fn10455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, d, e, f, g, h, n, o, p, i, j, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn10440(m, l0, c+8, 29503508, 29503512, 1)
	b = m.M
	a = m.StepsLeft
	if d == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[195]))
	m.StepsLeft = a - 1
	f = Fn10440(m, l1, c+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	if f == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[194]))
	h = 0
	m.StepsLeft = a - 1
	n = Fn10596(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn10596(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	p = m.Wasi_snapshot_preview1.Path_rename(m, d, e, n, f, g, o)
	b = m.M
	a = m.StepsLeft
	i = p & 65535
	if i == h {
		j = h
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[15])) = i
	j = -1
b:
	k = j
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return k
a:
	*(*int32)(unsafe.Add(b, _consts[15])) = 44
	k = -1
	goto c
}
func Fn10463(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, g, C, h, D, E, i, F, c, q, G, r, H, I, J, s int32
	var t, K, u, L, j, N, d, k, l, ab, ac, n, O, e, v, f int32
	var P, Q, w, o, x, y, R, S, z, T, U, V, W, X, Y, ad int32
	var Z, ae, p, A, aa int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if B == 0 {
		goto g
	}
	if B != 61 {
		goto h
	}
	k = l0
d:
	if l0 != k {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, _consts[15])) = 28
	m.StepsLeft = a
	return -1
k:
	ac = *(*int32)(unsafe.Add(b, _consts[19]))
	if ac == -1 {
		goto l
	}
m:
	n = *(*int32)(unsafe.Add(b, _consts[19]))
	if n == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(b, uint32(n)))
	if O == 0 {
		goto c
	}
	e = n
	v = n
	f = O
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto o
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if P == 0 {
		goto p
	}
	Q = 1
	w = l0 + Q
	o = f
	x = l - Q
	y = P
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 0
	S = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if base.B2i32(x == R)|(base.B2i32(y != S)|base.B2i32(S == R)) != 0 {
		V = o
		W = y
		goto r
	}
	z = 1
	T = o + z
	U = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if U != 0 {
		w = w + z
		o = T
		x = x - z
		y = U
		goto q
	}
	V = T
	W = 0
r:
	X = V
	Y = W
s:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	Z = Y - ad
t:
	if Z != 0 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(f+l))))
	if ae != 61 {
		goto e
	}
	p = e
u:
	A = v + 4
	aa = *(*int32)(unsafe.Add(b, uint32(A)))
	if aa != 0 {
		e = p
		v = A
		f = aa
		goto n
	}
	if p == A {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = 0
c:
	m.StepsLeft = a
	return 0
b:
	k = d
	goto d
a:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	G = -2139062144
	if (16843008-q|q)&G != G {
		u = c
		goto f
	}
	r = c
	H = q
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = H ^ 1027423549
	J = -2139062144
	if (16843008-I|I)&J != J {
		u = r
		goto f
	}
	s = r + 4
	t = *(*int32)(unsafe.Add(b, uint32(s)))
	K = -2139062144
	if (16843008-t|t)&K == K {
		r = s
		H = t
		goto v
	}
	u = s
f:
	L = u - 1
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = L + 1
	N = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if N == 0 {
		d = j
		goto b
	}
	if N != 61 {
		L = j
		goto w
	}
	d = j
	goto b
h:
	g = l0 + 1
	if g&3 == 0 {
		goto x
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(C == 0)|base.B2i32(C == 61) != 0 {
		d = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		goto y
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(D == 0)|base.B2i32(D == 61) != 0 {
		d = h
		goto b
	}
	E = 3
	i = l0 + E
	if i&E == 0 {
		goto z
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(F == 0)|base.B2i32(F == 61) != 0 {
		d = i
		goto b
	}
	c = l0 + 4
	goto a
g:
	k = l0
	goto d
x:
	c = g
	goto a
y:
	c = h
	goto a
z:
	c = i
	goto a
i:
	l = k - l0
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l0+l))))
	if ab == 0 {
		goto k
	}
	goto j
l:
	m.StepsLeft = a - 1
	Fn10442(m)
	b = m.M
	a = m.StepsLeft
	goto m
e:
	if e != v {
		goto A
	}
B:
	p = e + 4
	goto u
o:
	Z = 0
	goto t
p:
	X = f
	Y = 0
	goto s
A:
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	goto B
}
func Fn10528(m *base.Module, l0 float64, l1 int32) float64 {
	var c, d, a float64
	var e, f, g, h, b int32
	if 1024 <= l1 {
		c = base.F64_mul(l0, float64(8.98846567431158e+307))
		if uint32(l1) < 2047 {
			a = c
			b = l1 - 1023
		} else {
			e = 3069
			if uint32(e) <= uint32(l1) {
				f = e
			} else {
				f = l1
			}
			a = base.F64_mul(c, float64(8.98846567431158e+307))
			b = f - 2046
		}
	} else {
		if -1023 < l1 {
			a = l0
			b = l1
		} else {
			d = base.F64_mul(l0, float64(2.004168360008973e-292))
			if 4294965304 < uint32(l1) {
				a = d
				b = l1 + 969
			} else {
				g = -2960
				if uint32(l1) <= uint32(g) {
					h = g
				} else {
					h = l1
				}
				a = base.F64_mul(d, float64(2.004168360008973e-292))
				b = h + 1938
			}
		}
	}
	return base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52))
}
func Fn10555(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, o, e, p, q, d, i, j, k, f, r, l, s, n, g int32
	var t, u, v, w int32
	h = l0
	c = h & 255
	o = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if c == o {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e != p {
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = e + 1
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
		m.StepsLeft = b
		return
	}
c:
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(c)
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = j - 1 | j
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k&8 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f + r
	l = 0
f:
	if l != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = s
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if n == g {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if c == t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c)
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+15, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	if v != 1 {
		goto a
	}
	goto a
d:
	n = i
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k | 32
	l = -1
	goto f
h:
	m.StepsLeft = b
	return
}
func Fn10557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, k, c, l, f, g, e, o, p, q, h, r, n int32
	i = *(*int32)(unsafe.Add(b, uint32(l2)+60))
	*(*int32)(unsafe.Add(b, uint32(l2)+60)) = i - 1 | i
	d = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if d == j {
		goto c
	}
	k = j - d
	if uint32(k) < uint32(l1) {
		goto d
	}
	c = l1
e:
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = c + d
	l = l0 + c
	f = l1 - c
h:
	if f != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return l1
c:
	l = l0
	f = l1
	goto h
d:
	c = k
	goto e
f:
	base.MemoryCopy(m, l0, d, c)
	goto g
i:
	g = l
	e = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	o = Fn10543(m, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto l
	}
b:
	m.StepsLeft = a
	return l1 - e
m:
	n = e - h
	if n != 0 {
		g = g + h
		e = n
		goto k
	}
	goto j
a:
	m.StepsLeft = a
	return 0
l:
	q = *(*int32)(unsafe.Add(b, uint32(l2)+28))
	m.StepsLeft = a - 1
	h = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l2, g, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		goto m
	}
	goto b
	goto b
}
func Fn10558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g int64
	var e, h, i, j, f, k, l, n, o, p, q, r int32
	_ = l
	if 3 <= uint32(l2) {
		goto d
	}
	c = base.I64_extend_i32_s(l1)
	if l2 != 1 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = c - base.I64_extend_i32_s(e-h)
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == j {
		goto b
	}
	f = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
d:
	*(*int32)(unsafe.Add(a, _consts[15])) = 28
	m.StepsLeft = b
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	g = m.T0[p].(func(*base.Module, int32, int64, int32) int64)(m, l0, d, l2)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if g < 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r & -17
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return -1
}
func Fn10572(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var c, b, d, h, i, j, w, k, l, n, o, p, e, q, r, s int32
	var t, x, u, f, v int32
	c = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = c + 1
	d = int32(*(*int8)(unsafe.Add(g, uint32(c))))
	h = d & 255
	if base.B2i32(h == 32)|base.B2i32(4294967290 < uint32(d-14)) != 0 {
		c = b
		goto b
	}
	i = 1
	switch h - 43 {
	case 0:
		j = i
		goto a
	default:
	case 2:
		goto c
	}
	k = b - 1
	l = d
	n = i
d:
	o = 0
	p = l - 48
	if uint32(p) <= 9 {
		goto e
	}
	f = o
f:
	if n != 0 {
		goto g
	}
	v = f
h:
	m.StepsLeft = a
	return v
a:
	w = int32(*(*int8)(unsafe.Add(g, uint32(b))))
	k = b
	l = w
	n = j
	goto d
c:
	j = 0
	goto a
e:
	e = k + 1
	q = p
	r = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 10
	t = r*s - q
	x = int32(*(*int8)(unsafe.Add(g, uint32(e))))
	u = x - 48
	if uint32(u) < uint32(s) {
		e = e + 1
		q = u
		r = t
		goto i
	}
	f = t
	goto f
g:
	v = 0 - f
	goto h
}
func Fn10634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, l, e, f, n, g, h, o, p, q, i, r, j, s, t int32
	var u, v, w, x, k, y int32
	_ = w
	c = *(*int32)(unsafe.Add(a, _consts[196]))
	if c == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn10588(m, c, l6)
	a = m.M
	b = m.StepsLeft
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l == l6&255 {
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto f
	}
g:
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[197]))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32, int32))(m, l4, h, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	w = Fn4537(m, 12716056, l0, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	m.StepsLeft = b
	return 0
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if q == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4646(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	u = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto h
d:
	e = d
	goto e
f:
	m.StepsLeft = b - 1
	f = Fn10588(m, c, l5)
	a = m.M
	b = m.StepsLeft
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n == l5&255 {
		goto i
	}
	g = 0
j:
	if g == 0 {
		goto b
	}
	goto g
i:
	g = f
	goto j
a:
	m.StepsLeft = b
	return 0
}
func Fn10647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, g, q, h, r, e, i, j, k, s, f, l, t int32
	var c, u int32
	var v int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if p == -1 {
		goto c
	}
	h = d - l3
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
e:
	m.StepsLeft = b
	return
c:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8591515, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	m.StepsLeft = b
	return
d:
	e = d - l2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&65280 == 0 {
		c = e
		goto a
	}
	if i&255 == 10 {
		goto f
	}
	f = e
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t + 1
	c = f
a:
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if s == 0 {
		c = k
		goto a
	}
	f = k
	goto g
}
func Fn10678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, d, o, e, p, f, g, q, h, i, j, k, r, s, t int32
	var u, v, w, x, y, l, z int32
	_ = u
	n = m.G0
	c = n - 16
	m.G0 = c
	d = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != d {
		goto c
	}
	g = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 7 {
		goto d
	}
	h = 6
	i = 9
	j = g
	k = 1
e:
	m.StepsLeft = a - 1
	Fn672(m, i, k, 0, h, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	t = *(*int32)(unsafe.Add(b, uint32(l3)))
	m.StepsLeft = a - 1
	u = Fn718(m, l1, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w - 8
	m.StepsLeft = a - 1
	x = Fn1140(m, c+12, s)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	l = 0
	m.StepsLeft = a - 1
	Fn4470(m, l, l2, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		f = 0
		h = f
		i = d
		j = 0
		k = f
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn10680(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, g, h, i, j, e, k, l, n, o, p, q, d, r int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	i = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn710(m, g, e, 8632732, b)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != -1 {
		goto d
	}
e:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	e = l0 + 16
	goto c
a:
	m.StepsLeft = c
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.StepsLeft = c - 1
	Fn1166(m, n, o, l2)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
}
func Fn10692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, e, c, i, f, j, k, l, n, o, p, g, q, r, s int32
	var t int32
	var u int64
	_ = l
	h = m.G0
	d = h - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(f)
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	l = Fn3207(m, k, c, d, f, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if o&64 != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = p - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, e+8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.G0 = d + 16
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn10718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, l, c, n, f, o, g, p, q, r, s, d, t, h int32
	var u, i, v, w, x, y int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn4470(m, e, l2, e)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if k&6 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if r&6 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if t == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
a:
	m.StepsLeft = b
	return 0
}
func Fn10730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, e, i, j, k, l, n, f, o int32
	var d int64
	g = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = c - 1
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	f = 0
e:
	m.StepsLeft = c
	return f
f:
	m.StepsLeft = c - 1
	Fn5395(m, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = c
		return 0
	}
a:
	m.StepsLeft = c
	return 0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	if l1 != 0 {
		goto g
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[97]))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[98]))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = c - 1
	m.T0[l].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	f = b
	goto e
g:
	m.StepsLeft = c - 1
	e = Fn5022(m, l1)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	if e == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn10732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, D, i, e, r, s, E, d, t, u, v, w, k, x, l, F int32
	var G, n, f, o, y, z, A, B, H, p, c, I, q, C, J, j int32
	var K, L, N, h int32
	g = 0
	D = m.G0
	i = D - 16
	m.G0 = i
	if l0 == g {
		h = g
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e == 0 {
		h = g
		goto b
	}
	r = 50000
	s = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	t = (s - l1&1) & 58
	u = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if u < s {
		goto f
	}
	w = u & 255
	if t == w {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	k = w
g:
	x = 2
	l = int32(uint32(l1)>>(uint(x)%32)) & 1
	if l1&x != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	G = Fn6069(m, k, l)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		c = e
		goto a
	}
i:
	n = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(r) < uint32(n) {
		goto c
	}
	f = e + n
	o = r - n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if 0 <= y {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	A = Fn5039(m, f, d+12)
	b = m.M
	a = m.StepsLeft
	if A < 0 {
		c = f
		goto a
	}
	B = A
l:
	m.StepsLeft = a - 1
	H = Fn6068(m, B, l)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		c = f
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if uint32(o) < uint32(p) {
		goto c
	}
	f = f + p
	o = o - p
	goto j
b:
	m.G0 = i + 16
	m.StepsLeft = a
	return h
m:
	if c == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == q {
		h = g
		goto b
	}
	m.StepsLeft = a - 1
	C = Fn5021(m, q, c-q)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if C != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 15
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(b, uint32(j)+132))
	L = *(*int32)(unsafe.Add(b, uint32(j)+128))
	m.StepsLeft = a - 1
	Fn5484(m, K, 0, L, 12, j+136)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	h = C
	goto b
a:
	m.G0 = d + 16
	goto m
f:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 4
	m.StepsLeft = a - 1
	v = Fn5039(m, e, d+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= v {
		k = v
		goto g
	}
	c = e
	goto a
h:
	m.StepsLeft = a - 1
	F = Fn6068(m, k, l)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		goto i
	}
	c = e
	goto a
c:
	c = 0
	goto a
k:
	z = y & 255
	if t == z {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = 1
	B = z
	goto l
n:
	*(*int32)(unsafe.Add(b, uint32(i))) = 8493566
	m.StepsLeft = a - 1
	Fn5521(m, l0, 7, 8736387, i)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		h = g
		goto b
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn10741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, c, l, f, n, g, h, i, d, o, p int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if j != 1 {
		goto b
	}
	f = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n == 6 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6497(m, f, l1, l4, l3, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn672(m, 1, c, c, c, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == 0 {
		goto d
	}
	i = g + 16
	d = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+h) <= uint32(d) {
		goto f
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((o-l6)&255) < uint32(l5) {
		d = d + 1
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
}
