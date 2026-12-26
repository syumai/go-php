package p34

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p28"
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
	Fn6238(m)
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
	e = Fn6245(m, d+8)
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
func Fn86(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, h, i, d, j, k, l, n, o, e, p, g, q, r int32
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f <= h {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c&-2097152)))
	if d == n {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4829(m, 8503311)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn80(m, c)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+212))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	Fn4829(m, 8571787)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o - 24
	e = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if c == e {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p ^ (c + 20 ^ (base.I32_rotr(e, int32(24))&g | base.I32_rotr(e&g, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	goto b
}
func Fn109(m *base.Module, l0 int32) {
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
	Fn4552(m, l0+128)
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
	Fn4551(m, am)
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
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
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
		Fn4436(m, k)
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
	Fn4436(m, k)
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
func Fn116(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, g, n, o, p, c, h, q, r, e, f, s, i int32
	var t int32
	var u int64
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = *(*int32)(unsafe.Add(a, uint32(j)+244))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn3112(m, l, g, n, l1, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p != 10 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h - 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if i&65280 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	m.StepsLeft = b - 1
	Fn4874(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, o, c, h, i, j, e, p, q, k, r, s, t, u, v, l int32
	var w, f, x, y, n, z, A, g int32
	_ = z
	d = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	h = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	e = Fn112(m, i, j, d, 8476476, 9, c+16, d, d, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q {
	case 0:
		f = h
		goto c
	case 1:
		g = h
		goto b
	default:
		l = h
	case 6:
		goto d
	}
e:
	m.StepsLeft = b - 1
	Fn4552(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = l
c:
	if f != -1 {
		g = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	if x != 0 {
		g = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	n = 0
	m.StepsLeft = b - 1
	z = Fn519(m, n, n, 8537909, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	s = Fn4887(m, k+16, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = s
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		v = *(*int32)(unsafe.Add(a, uint32(u)+12))
		*(*int32)(unsafe.Add(a, uint32(l2))) = v
		l = 0
		goto e
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn125(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn126(m, l0+16)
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
	p = Fn127(m, e)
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
	Fn659(m)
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
func Fn145(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(b, _consts[3]))
	e = s << 2
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if t == 1 {
		goto d
	}
	i = 11204096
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
	q = *(*int32)(unsafe.Add(b, _consts[4]))
	r = *(*int32)(unsafe.Add(b, uint32(q+c)))
	d = r
	goto c
d:
	i = 11204100
	goto e
g:
	m.StepsLeft = a
	return
}
func Fn185(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, e, k, l, n, d, f, o, g, p, c, q, h, r, s int32
	var t int32
	m.StepsLeft = a - 1
	Fn4266(m, l0)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+48)))
	switch j - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+204))
	if c == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	h = q - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4535(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	f = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if f&64 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)))
	g = o - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4832(m, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	e = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+54)))
	if k&128 == 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn152(m, e)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn157(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto i
g:
	m.StepsLeft = a - 1
	Fn6435(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	Fn4275(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, f, p, q, r, d, s, g, t, h, i, j, u int32
	var v, e, w, x, c int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if k != 0 {
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	i = h
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	j = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if u != 2 {
		c = j
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	if v&128 != 0 {
		c = j
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if e&1 == 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(w+e)))
	c = x
a:
	m.StepsLeft = b
	return c
b:
	l = 11300312
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[6])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if f == p {
		goto d
	}
	d = f
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = s + 16
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	i = (t - g) >> 4
	goto c
d:
	m.StepsLeft = b - 1
	Fn4548(m, l)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, _consts[6]))
		d = r
		goto e
	}
	m.StepsLeft = b
	return 0
}
func Fn204(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn4467(m, c, l1)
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
	Fn4468(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4832(m, c)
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
func Fn206(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = 11299408
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, _consts[8])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d
	if l1 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if n == 149 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = g
	*(*int32)(unsafe.Add(a, uint32(f))) = 11299776
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if o != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[8])) = d
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4552(m, l1)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = b - 1
	Fn4376(m, c, 8436005, c)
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
	Fn521(m, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	Fn4552(m, l0+112)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto f
}
func Fn222(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, d, h, e, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	m.StepsLeft = a - 1
	Fn196(m, l0, 0)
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
	Fn4535(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4552(m, l0+56)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4552(m, l0+72)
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
	Fn4266(m, l0)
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
	Fn4275(m, d)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn4552(m, l0+88)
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
	Fn4468(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+136))
	m.StepsLeft = a - 1
	Fn4832(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn228(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, u, j, v, d, k, l, n, g, w, x, y, e, z, h int32
	var o, p, q, A, i, r, B, f, C, s int32
	var D int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.StepsLeft = b - 1
	Fn209(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if u == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if j == 0 {
		goto e
	}
	g = j
f:
	w = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if w != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn203(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	if z == 0 {
		goto g
	}
	h = e + 72
	o = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if o&65280 == 0 {
		f = h
		goto c
	}
	if o&255 == 10 {
		goto h
	}
	i = h
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
	f = i
c:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	s = C
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	e = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if k != 0 {
		d = k
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if l != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	g = d
	goto f
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = n
	goto m
g:
	s = 1
	goto j
h:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = p + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if A == 0 {
		f = q
		goto c
	}
	i = q
	goto i
}
func Fn233(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn685(m, d, c+12, j)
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
	Fn661(m, k, n, o, o, l)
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
	Fn660(m, i, h)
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
func Fn291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, y, z, A, f, l, n, o, B, p, q, r, s, g, h, c int32
	var i, d, C, D, t, u, E, e, j, v, w, F, x int32
	k = l1 & 3
	if k != 0 {
		goto e
	}
	f = l0
f:
	l = int32(uint32(l1) >> 2)
	if l == 0 {
		x = f
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[10]))
	if n == 0 {
		goto g
	}
	p = n
	q = 1
h:
	r = f
	s = l
	g = p
	h = q
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto i
	}
	c = r
	i = s
	d = g
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i&1 != 0 {
		goto k
	}
	e = c
l:
	j = int32(uint32(i) >> 1)
	if j == 0 {
		x = e
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)))
	if v != 0 {
		c = e
		i = j
		d = v
		goto j
	}
	m.StepsLeft = a - 1
	w = Fn292(m, d, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = w
	r = e
	s = j
	g = w
	h = 0
	goto c
e:
	y = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[11])))
	m.StepsLeft = a - 1
	z = Fn288(m, l0, y, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		f = z
		goto f
	}
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return x
g:
	m.StepsLeft = a - 1
	o = Fn290(m, 625)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[10])) = o
	p = o
	q = 0
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(g))) = 0
	h = 1
	goto c
k:
	m.StepsLeft = a - 1
	C = Fn292(m, c, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
d:
	e = C
	goto l
m:
	t = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if !(8 <= t) {
		u = t << 2
		E = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[12])))
		*(*int32)(unsafe.Add(b, uint32(c))) = E
		*(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[12]))) = c
		goto d
	}
	m.StepsLeft = a - 1
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	goto d
}
func Fn309(m *base.Module, l0 int32) {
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
	Fn6435(m, f)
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
	Fn4832(m, c)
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
	Fn6435(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn6435(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn6435(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	m.StepsLeft = b
	return
}
func Fn380(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, h, f, i, j, g, c, l, b, k, n int32
	e = *(*int32)(unsafe.Add(a, _consts[13]))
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
	c = Fn4878(m, g)
	a = m.M
	d = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[13])) = c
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
func Fn429(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, C, j, D, e, E, F, k, l, G, f, g, H, I, n, o int32
	var J, p, q, r, s, t, u, K, h, v, w, c, x, d, L, y int32
	var z, A, B int32
	i = 0
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if C != 2 {
		goto c
	}
	e = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if E == 6 {
		goto d
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn678(m, e, k)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l == 0 {
		p = e
		q = k
		goto e
	}
	f = l
f:
	g = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if H == 6 {
		goto g
	}
	n = 2
	m.StepsLeft = a - 1
	o = Fn678(m, g, n)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o != 0 {
		h = o
		goto b
	}
	p = g
	q = n
e:
	r = 4
	s = p
	t = q
	u = 9
h:
	m.StepsLeft = a - 1
	Fn661(m, u, t, 0, r, s)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	v = 16
	w = f + v
	c = *(*int32)(unsafe.Add(b, uint32(f)+12))
	x = h + v
	d = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if w == x {
		goto i
	}
	L = base.B2i32(uint32(c) < uint32(d))
	if uint32(c) < uint32(d) {
		goto j
	}
	y = d
k:
	m.StepsLeft = a - 1
	z = Fn6410(m, w, x, y)
	b = m.M
	a = m.StepsLeft
	if z != 0 {
		goto l
	}
	A = base.B2i32(uint32(d) < uint32(c)) - L
m:
	B = A
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = B
	m.StepsLeft = a
	return
c:
	j = 2
	m.StepsLeft = a - 1
	Fn660(m, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		r = 0
		s = i
		t = i
		u = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	F = *(*int32)(unsafe.Add(b, uint32(e)))
	f = F
	goto f
g:
	I = *(*int32)(unsafe.Add(b, uint32(g)))
	h = I
	goto b
i:
	B = 0
	goto n
j:
	y = c
	goto k
l:
	A = z
	goto m
}
func Fn431(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, G, p, H, e, I, J, q, r, K, f, g, L, N, s, t int32
	var O, u, v, w, x, y, z, P, h, A, B, c, C, d, Q, D int32
	var i, j, k, l, R, S, E, F, n int32
	o = 0
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if G != 2 {
		goto d
	}
	e = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if I == 6 {
		goto e
	}
	q = 1
	m.StepsLeft = a - 1
	r = Fn678(m, e, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r == 0 {
		u = e
		v = q
		goto f
	}
	f = r
g:
	g = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if L == 6 {
		goto h
	}
	s = 2
	m.StepsLeft = a - 1
	t = Fn678(m, g, s)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t != 0 {
		h = t
		goto b
	}
	u = g
	v = s
f:
	w = 4
	x = u
	y = v
	z = 9
i:
	m.StepsLeft = a - 1
	Fn661(m, z, y, 0, w, x)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	A = 16
	B = f + A
	c = *(*int32)(unsafe.Add(b, uint32(f)+12))
	C = h + A
	d = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if B == C {
		goto j
	}
	Q = base.B2i32(uint32(c) < uint32(d))
	if uint32(c) < uint32(d) {
		goto k
	}
	D = d
l:
	i = B
	j = C
	k = D
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto n
	}
	l = 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(S)+uint32(_consts[14]))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(R)+uint32(_consts[14]))))
	if E == F {
		i = i + l
		j = j + l
		k = k - l
		goto m
	}
	n = E - F
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.StepsLeft = a
	return
d:
	p = 2
	m.StepsLeft = a - 1
	Fn660(m, p, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		w = 0
		x = o
		y = o
		z = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	J = *(*int32)(unsafe.Add(b, uint32(e)))
	f = J
	goto g
h:
	N = *(*int32)(unsafe.Add(b, uint32(g)))
	h = N
	goto b
j:
	n = 0
	goto c
k:
	D = c
	goto l
n:
	n = base.B2i32(uint32(d) < uint32(c)) - Q
	goto c
}
func Fn447(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, g, p, h, i, q, j, k, l, n, r, d, e, s, t int32
	var u, v, w, f, x, y int32
	c = 1
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != c {
		goto c
	}
	i = l0 + 48
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if q == 8 {
		goto d
	}
	j = 18
	k = i
	l = 9
	n = 1
e:
	m.StepsLeft = a - 1
	Fn661(m, l, n, 0, j, k)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	d = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	e = Fn4292(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+16))
	u = *(*int32)(unsafe.Add(b, uint32(t)+24))
	if u != 0 {
		f = c
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if v != 10208420 {
		f = c
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	f = int32(uint32(w&32) >> 5)
b:
	m.StepsLeft = a - 1
	x = Fn4499(m, e, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	m.StepsLeft = a
	return
c:
	g = 1
	m.StepsLeft = a - 1
	Fn660(m, g, g)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		h = 0
		j = h
		k = 0
		l = c
		n = h
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(l1))) = 10217628
	m.StepsLeft = a
	return
}
func Fn451(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn666(m, 1, 34, l1)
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
	K = Fn6410(m, d+16, l2+16, r)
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
	l = Fn3117(m, A)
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
	F = Fn4391(m, l2)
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
func Fn452(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = Fn691(m, b, 2)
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
	Fn666(m, 2, 4, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = b
f:
	m.StepsLeft = c - 1
	Fn4552(m, j)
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
	Fn451(m, l0, l1, g)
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
func Fn460(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn678(m, d, h)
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
	Fn661(m, k, l, 0, n, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	o = *(*int32)(unsafe.Add(b, _consts[15]))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if x == 92 {
		goto f
	}
	m.StepsLeft = a - 1
	B = Fn4408(m, o, c)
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
	Fn660(m, g, g)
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
	z = Fn4406(m, o, c+17, y-1)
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
func Fn463(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, y, f, z, A, B, k, l, n, g, h, C, D int32
	var o, p, q, r, d, i, E, e, F, G, H, I, s, j, J, t int32
	var u, K, L, N int32
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1024
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	x = Fn698(m, w, 8462208, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.I32_popcnt(f) != 1 {
		goto g
	}
	switch base.I32_ctz(f) - 8 {
	case 0:
		goto h
	case 1, 2, 6:
		k = f
		goto d
	default:
	}
g:
	m.StepsLeft = b - 1
	Fn668(m, 2, 8543288, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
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
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	if l != 0 {
		goto i
	}
	n = 11299408
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if g == 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto l
	}
m:
	n = g + 32
	goto j
h:
	m.StepsLeft = b - 1
	Fn4370(m, 8192, 8514067, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = B
	goto d
e:
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	if q == -1 {
		goto n
	}
	t = q
o:
	u = t
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4365(m, k, p, u, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	o = l
q:
	p = o
	goto e
r:
	D = *(*int32)(unsafe.Add(a, uint32(h)+104))
	o = D
	goto q
k:
	p = 0
	goto e
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C != 1 {
		goto r
	}
	goto m
n:
	r = 11299408
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == 0 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i != 0 {
		goto u
	}
v:
	r = d + 32
	goto s
w:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto x
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if G == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if H != 149 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if I != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	if s != 0 {
		j = s
		goto f
	}
c:
	j = e
f:
	J = *(*int32)(unsafe.Add(a, uint32(j)+20))
	t = J
	goto o
t:
	u = 0
	goto p
u:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if E != 1 {
		goto w
	}
	goto v
x:
	F = *(*int32)(unsafe.Add(a, uint32(i)+68))
	j = F
	goto f
}
func Fn476(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, E, F, G, H, I, J, p, K, L, c, N, i, O, j int32
	var P, q, k, Q, l, e, r, s, t, u, n, v, w, x, o, y int32
	var z, R, g, f, h, S, A, T, U, V, B, C int32
	D = m.G0
	d = D - 16
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	F = Fn698(m, E, 8444203, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != -1 {
		goto d
	}
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.StepsLeft = b - 1
	p = Fn4480(m, 11203380, J)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c = L
g:
	if c != 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, _consts[18]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+44))
	B = V
	C = 6
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto e
f:
	c = 0
	goto g
h:
	if c&3 == 0 {
		e = c
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N == 0 {
		goto j
	}
	i = c + 1
	if i&3 == 0 {
		e = i
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if O == 0 {
		g = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		e = j
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if P == 0 {
		g = j
		goto b
	}
	q = 3
	k = c + q
	if k&q == 0 {
		e = k
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Q == 0 {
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
	r = e - 5
	s = e - 4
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if R != 0 {
		x = z
		o = o + y
		goto l
	}
	g = z
b:
	f = g - c
m:
	m.StepsLeft = b - 1
	h = Fn4878(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	A = h + 16
	if f != 0 {
		goto n
	}
o:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(f+A))) = uint8(T)
	B = h
	C = 262
	goto i
j:
	f = 0
	goto m
n:
	base.MemoryCopy(m, A, c, f)
	goto o
}
func Fn479(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, k, l, n, o, p, q, r, d, e, s, t int32
	var u, v, f int32
	g = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(g)
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 15
	m.StepsLeft = a - 1
	j = Fn698(m, i, 8519592, c)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn4411(m)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if o == 1 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, _consts[19]))
	r = *(*int32)(unsafe.Add(b, _consts[20]))
	d = r
	e = q * 24
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if s != 0 {
		goto f
	}
c:
	f = 24
	d = d + f
	e = e - f
	goto e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn74(m, 11295916, 160, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	u = *(*int32)(unsafe.Add(b, uint32(t)+20))
	m.StepsLeft = a - 1
	Fn723(m, l1, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn488(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, c, s, i, j, g, h, k, l, t, u, n, e, o, f, p int32
	var q, v, r int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, _consts[21]))
	if d != c {
		goto b
	}
	r = c
c:
	m.StepsLeft = a
	return r
b:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if s&1 != 0 {
		goto d
	}
	n = d
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(n)+8))
	o = base.B2i32(e == c)
	if e == c {
		f = o
		goto a
	}
	if e != 0 {
		n = e
		goto e
	}
	f = o
a:
	p = f
f:
	if p&1 != 0 {
		goto g
	}
	q = 11205044
h:
	v = *(*int32)(unsafe.Add(b, uint32(q)))
	r = v
	goto c
d:
	i = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if i == 0 {
		goto i
	}
	j = i + 1
	g = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = j - 1
	k = 0
	l = base.B2i32(h != k)
	if h == k {
		f = l
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+288))
	u = *(*int32)(unsafe.Add(b, uint32(t+g)))
	if u != c {
		j = h
		g = g + 4
		goto j
	}
	f = l
	goto a
i:
	p = 0
	goto f
g:
	q = 11204920
	goto h
}
func Fn498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, h, D, i, E, o, j, F, k, d, p, q, r, s, l, t int32
	var u, v, n, w, x, G, f, e, g, H, y, I, c, z, J, A int32
	var K, B, L int32
	if l1 != 0 {
		goto e
	}
	c = 0
f:
	m.StepsLeft = a - 1
	z = Fn499(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if A&64 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)))
	B = K - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = B
	if B != 0 {
		goto d
	}
	if A&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return z
e:
	if l1&3 == 0 {
		d = l1
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if C == 0 {
		goto h
	}
	h = l1 + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		f = h
		goto b
	}
	i = l1 + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if E == 0 {
		f = i
		goto b
	}
	o = 3
	j = l1 + o
	if j&o == 0 {
		d = j
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if F == 0 {
		f = j
		goto b
	}
	k = l1 + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
a:
	p = d - 5
	q = d - 4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto i
	}
	v = s
	n = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	G = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if G != 0 {
		v = x
		n = n + w
		goto j
	}
	f = x
b:
	e = f - l1
k:
	m.StepsLeft = a - 1
	g = Fn4878(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	y = g + 16
	if e != 0 {
		goto l
	}
m:
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(e+y))) = uint8(I)
	c = g
	goto f
h:
	e = 0
	goto k
c:
	m.StepsLeft = a
	return 0
l:
	base.MemoryCopy(m, y, l1, e)
	goto m
g:
	m.StepsLeft = a - 1
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return z
}
func Fn508(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[21]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+108))
	m.StepsLeft = b - 1
	c = Fn777(m, j, v, x, 0, e)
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
	Fn659(m)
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
	t = Fn4621(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 11205044
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 11204920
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
func Fn509(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[21]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+124))
	m.StepsLeft = b - 1
	c = Fn777(m, j, v, x, 0, e)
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
	Fn659(m)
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
	t = Fn4621(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 11205044
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 11204920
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
func Fn510(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[21]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+116))
	m.StepsLeft = b - 1
	c = Fn777(m, j, v, x, 0, e)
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
	Fn659(m)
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
	t = Fn4621(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 11205044
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 11204920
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
func Fn515(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(a, _consts[21]))
	if h != f {
		goto c
	}
	j = f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+104))
	m.StepsLeft = b - 1
	c = Fn777(m, j, v, x, 1, e)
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
	Fn659(m)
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
	t = Fn4621(m, h, f)
	a = m.M
	b = m.StepsLeft
	if t&1 != 0 {
		goto i
	}
	i = 11205044
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	j = u
	goto d
i:
	i = 11204920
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
func Fn517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, c, f, o, g, B, h, i, p, q, r, j, s, t, k, l int32
	var u, v, w, n, x, y, d, e, C, D, z, E int32
	A = m.G0
	c = A - 16
	m.G0 = c
	f = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if o != 0 {
		f = o
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	B = *(*int32)(unsafe.Add(b, uint32(g)+12))
	switch B - 5 {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
b:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if d&2 != 0 {
		goto g
	}
	if d&1 != 0 {
		goto h
	}
	if d&268435456 != 0 {
		goto i
	}
	e = 8418074
a:
	C = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if d&268435456 != 0 {
		goto j
	}
	z = 8513631
k:
	m.StepsLeft = a - 1
	Fn4372(m, 1, z, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return 0
f:
	k = g + 16
	l = 8450751
	u = 9
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if v == w {
		goto n
	}
	y = v - w
o:
	if y == 0 {
		goto c
	}
	goto b
e:
	h = g + 16
	i = 8437321
	p = 5
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if q == r {
		goto q
	}
	t = q - r
r:
	if t != 0 {
		goto b
	}
	goto c
q:
	j = 1
	s = p - j
	if s != 0 {
		h = h + j
		i = i + j
		p = s
		goto p
	}
	t = 0
	goto r
n:
	n = 1
	x = u - n
	if x != 0 {
		k = k + n
		l = l + n
		u = x
		goto m
	}
	y = 0
	goto o
g:
	e = 8407571
	goto a
h:
	e = 8496753
	goto a
i:
	e = 8460384
	goto a
j:
	z = 8531883
	goto k
l:
	m.StepsLeft = a
	return 0
}
func Fn525(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, j, k, l, h, e, f, n, i, o, p, q int32
	g = *(*int32)(unsafe.Add(b, _consts[22]))
	c = g
	d = g<<2 - 4
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < c {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[22]))
	e = h
	f = h<<2 - 4
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < e {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[22])) = 0
	q = *(*int32)(unsafe.Add(b, _consts[23]))
	*(*int32)(unsafe.Add(b, _consts[24])) = q
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, _consts[23]))
	k = *(*int32)(unsafe.Add(b, uint32(j+d)))
	m.StepsLeft = a - 1
	Fn389(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = c - 1
		d = d - 4
		goto a
	}
e:
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, _consts[23]))
	i = *(*int32)(unsafe.Add(b, uint32(n+f)))
	o = int32(*(*uint8)(unsafe.Add(b, _consts[25])))
	if o == 1 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4832(m, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto e
	}
g:
	e = e - 1
	f = f - 4
	goto c
f:
	m.StepsLeft = a - 1
	Fn6435(m, i)
	b = m.M
	a = m.StepsLeft
	goto g
}
func Fn544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = Fn783(m, l0, p+l2*20)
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
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn670(m, s, l1, l2+1, 8447780)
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
func Fn612(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn614(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, T, U, k, V, W, h, e, y, z, A, l, B, X, Y int32
	var Z, f, n, C, aa, D, ab, ac, ad, i, E, F, ae, G, af, H int32
	var j, ag, ah, ai, aj, I, ak, J, K, o, p, q, r, al, am, L int32
	var N, s, O, an, P, Q, t, u, v, w, ao, ap, R, S, x, c int32
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if T != 515 {
		c = d
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if U&1 != 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if V != 64 {
		c = d
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if W != 6 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+260))
	l = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if y == l {
		goto e
	}
	f = y
	n = z
f:
	C = *(*int32)(unsafe.Add(a, uint32(n)+264))
	aa = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aa == f {
		goto g
	}
	i = f
	E = n
h:
	F = *(*int32)(unsafe.Add(a, uint32(E)+84))
	ae = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if ae != i {
		goto i
	}
	G = 16
	m.StepsLeft = b - 1
	af = Fn4599(m, e+G, i, F+G, i)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		goto j
	}
	H = 3
k:
	j = H
b:
	if j != 2 {
		c = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if ah != 64 {
		c = d
		goto a
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if ai != 64 {
		c = d
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aj != 6 {
		c = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ak != 3 {
		c = d
		goto a
	}
	J = I + 16
	K = 8409163
	if J == K {
		goto l
	}
	o = J
	p = K
	q = 3
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto n
	}
	r = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[14]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[14]))))
	if L == N {
		o = o + r
		p = p + r
		q = q - r
		goto m
	}
	s = L - N
c:
	if s == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if an != 3 {
		c = d
		goto a
	}
	P = O + 16
	Q = 8408574
	if P == Q {
		goto p
	}
	t = P
	u = Q
	v = 3
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto r
	}
	w = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[14]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[14]))))
	if R == S {
		t = t + w
		u = u + w
		v = v - w
		goto q
	}
	x = R - S
d:
	c = base.B2i32(x == 0)
a:
	m.StepsLeft = b
	return c
e:
	B = 16
	m.StepsLeft = b - 1
	X = Fn4599(m, e+B, l, A+B, l)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		Y = *(*int32)(unsafe.Add(a, _consts[18]))
		Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
		f = Z
		n = Y
		goto f
	}
	j = 1
	goto b
g:
	D = 16
	m.StepsLeft = b - 1
	ab = Fn4599(m, e+D, f, C+D, f)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[18]))
		ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
		i = ad
		E = ac
		goto h
	}
	j = 2
	goto b
i:
	j = 0
	goto b
j:
	H = 0
	goto k
l:
	s = 0
	goto c
n:
	s = 0
	goto c
o:
	m.StepsLeft = b
	return 1
p:
	x = 0
	goto d
r:
	x = 0
	goto d
}
func Fn652(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn6392(m, f, 256, 8575970, b+32)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(c, _consts[27]))
	if i != l1 {
		goto c
	}
	e = d
d:
	if l2 != 0 {
		goto e
	}
b:
	o = *(*int32)(unsafe.Add(c, _consts[28]))
	m.StepsLeft = a - 1
	p = Fn498(m, o, b+48, 0)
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
	j = Fn6392(m, d+f, 256-d, 8517556, b+16)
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
	l = Fn6392(m, b+48+e, 256-e, 8575891, b)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn658(m *base.Module, l0 int32) int32 {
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
	c = Fn4480(m, 11203380, x)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d = z
k:
	e = *(*int32)(unsafe.Add(a, _consts[18]))
	if d != 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+192))
	f = B
	goto i
g:
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.StepsLeft = b
	return v
f:
	s = *(*int32)(unsafe.Add(a, _consts[18]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+184))
	m.StepsLeft = b
	return t
e:
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+120))
	m.StepsLeft = b
	return r
d:
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+180))
	m.StepsLeft = b
	return p
c:
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+176))
	m.StepsLeft = b
	return n
b:
	j = *(*int32)(unsafe.Add(a, _consts[18]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+172))
	m.StepsLeft = b
	return k
a:
	h = *(*int32)(unsafe.Add(a, _consts[18]))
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
func Fn660(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, e, d, o, p, g, h, f, i, q, j, r, k, s int32
	_ = p
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.StepsLeft = b - 1
	d = Fn3099(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	p = base.B2i32(uint32(e) < uint32(l0))
	if uint32(e) < uint32(l0) {
		goto c
	}
	g = 8399281
d:
	if l0 == l1 {
		goto e
	}
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if uint32(e) < uint32(l0) {
		goto g
	}
	f = l1
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if f == 1 {
		goto i
	}
	i = 8432920
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	m.StepsLeft = b - 1
	Fn4379(m, 8458184, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	k = r - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4832(m, d)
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
a:
	m.StepsLeft = b
	return
c:
	g = 8401744
	goto d
e:
	h = 8391812
	goto f
g:
	f = l0
	goto h
i:
	i = 8595730
	goto j
k:
	m.StepsLeft = b - 1
	Fn6435(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn666(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[2]))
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
	q = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	m.StepsLeft = b - 1
	Fn667(m, l0, 8458644, c+g)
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
		k = 8463491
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
	w = Fn656(m, e)
	a = m.M
	b = m.StepsLeft
	d = w
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	x = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	m.StepsLeft = b - 1
	Fn667(m, l0, 8457023, c)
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
	Fn668(m, l0, 8424114, 0)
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
	k = 8477641
	goto e
i:
	d = 8481743
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = v + 16
	goto b
}
func Fn701(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, h, f, i, j, g, b, l, d, n, o, p int32
	var k int64
	e = *(*int32)(unsafe.Add(a, _consts[13]))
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
	b = Fn4878(m, g)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[13])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	d = b + 16
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	o = *(*int32)(unsafe.Add(a, _consts[4]))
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
func Fn704(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn3108(m, l0, s)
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
	Fn4552(m, c)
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
	l = Fn3108(m, c, k)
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
	o = Fn3143(m, l1, c, 1)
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
	Fn4552(m, l0)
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
func Fn740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	l = Fn4667(m, b+32)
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
	Fn4370(m, l3, 8508319, b)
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
func Fn769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, d, e, j, k, l, n, o, p, f, q int32
	_, _ = g, l
	g = 11299412
	h = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = l0
	m.StepsLeft = b - 1
	c = Fn4878(m, l3&-8+24)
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
	Fn4832(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[30])) = h
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, c, i, d, e, j, k, l, n, o, f, p int32
	_ = g
	g = 11299412
	h = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = l0
	m.StepsLeft = b - 1
	c = Fn4878(m, l3&-8+24)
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
	Fn4832(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[30])) = h
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn798(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, B, p, C, q, i, D, E, r, s, F, t, u, v, w, G int32
	var e, x, d, H, y, z, I, c, f, g, h, j, k, J, K, L int32
	var N, O, P, l, n, A, Q int32
	o = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != o {
		goto e
	}
	i = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto f
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn678(m, i, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if s != 0 {
		e = s
		goto c
	}
	t = r
	u = 9
	v = i
	w = 4
g:
	m.StepsLeft = b - 1
	Fn661(m, u, t, 0, w, v)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	d = Fn4878(m, x&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	z = 16
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = e + z
	f = I
	g = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = d + z + g
	if f == 0 {
		goto i
	}
	j = f - 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k == 43 {
		goto j
	}
	if base.B2i32(k != 37)|base.B2i32(uint32(j) < 2) != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	m.StepsLeft = b - 1
	L = Fn6327(m, K)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	m.StepsLeft = b - 1
	O = Fn6327(m, N)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn800(m, c+1)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(P)
	l = c + 2
	n = f - 3
d:
	A = 1
	c = l + A
	f = n
	g = g + A
	goto h
e:
	p = 1
	m.StepsLeft = b - 1
	Fn660(m, p, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		q = 0
		t = q
		u = o
		v = 0
		w = q
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	e = E
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	m.StepsLeft = b
	return
i:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(Q)
	goto k
j:
	J = 32
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(J)
	l = c
	n = j
	goto d
b:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(k)
	l = c
	n = j
	goto d
}
func Fn799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn801(m, q)
	b = m.M
	a = m.StepsLeft
	s = int32(*(*uint8)(unsafe.Add(b, uint32(n)+1)))
	m.StepsLeft = a - 1
	t = Fn801(m, s)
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
func Fn806(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, B, k, C, l, h, D, E, n, o, F, p, q, r, s, G int32
	var e, t, d, H, u, v, I, c, f, g, i, w, x, J, K, L int32
	var N, O, y, z, A, P int32
	j = 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B != j {
		goto d
	}
	h = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if D == 6 {
		goto e
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn678(m, h, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto c
	}
	p = n
	q = 9
	r = h
	s = 4
f:
	m.StepsLeft = a - 1
	Fn661(m, q, p, 0, s, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	d = Fn4878(m, t&-8+24)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = t
	u = 0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	v = 16
	I = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = e + v
	f = I
	g = u
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = d + v + g
	if f == 0 {
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	x = f - 1
	if base.B2i32(w != 37)|base.B2i32(uint32(x) < 2) != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	m.StepsLeft = a - 1
	K = Fn6327(m, J)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	m.StepsLeft = a - 1
	N = Fn6327(m, L)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn800(m, c+1)
	b = m.M
	a = m.StepsLeft
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(O)
	y = c + 2
	z = f - 3
i:
	A = 1
	c = y + A
	f = z
	g = g + A
	goto g
d:
	k = 1
	m.StepsLeft = a - 1
	Fn660(m, k, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		l = 0
		p = l
		q = j
		r = 0
		s = l
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	E = *(*int32)(unsafe.Add(b, uint32(h)))
	e = E
	goto c
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	m.StepsLeft = a
	return
h:
	P = 0
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(P)
	goto j
b:
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(w)
	y = c
	z = x
	goto i
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	n = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[31])))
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
	Fn812(m, l0, c, l3)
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
	d = Fn4881(m, l2, 1, 24)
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
	k = *(*int32)(unsafe.Add(a, _consts[32]))
	e = k
	goto a
e:
	g = 6
	goto f
}
func Fn826(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, ap, j, v, w, e, c, k, N, aq, ar, as, at, au, av, aw int32
	var ax, f, O, g, ay, P, x, az, Q, y, aA, R, z, aB, S, A int32
	var aC, T, B, aD, U, V, aE, C, W, aF, X, Y, p, aG, D, aH int32
	var aI, Z, q, r, aa, E, aJ, F, ab, G, H, aK, ac, aL, ad, l int32
	var d, aM, aN, s, aO, t, aP, ae, u, aQ, I, h, af, ag, ah, ai int32
	var J, aj, ak, al, K, am, an, aR, n, i, o, aS, ao, aT, aU, aV int32
	_ = aU
	L = 0
	ap = m.G0
	j = ap - 16
	m.G0 = j
	v = 8523331
	w = 10
	e = 5381
	c = L
	k = L
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = w + k
	if 8 <= uint32(N) {
		goto o
	}
	g = v - k
	switch N - 1 {
	case 0:
		goto p
	case 1:
		T = e
		B = g
		goto f
	case 2:
		goto q
	case 3:
		R = e
		z = g
		goto g
	case 4:
		goto r
	case 5:
		P = e
		x = g
		goto h
	case 6:
		goto s
	default:
		C = e
	}
t:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = W + (aF|C)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == -1 {
		goto v
	}
	p = Y + W
	aG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aG != C|-2147483648 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aH != w {
		goto d
	}
	m.StepsLeft = b - 1
	aI = Fn6410(m, D+16, v, w)
	a = m.M
	b = m.StepsLeft
	if aI == 0 {
		Z = p
		goto i
	}
d:
	X = p + 12
	goto u
e:
	m.G0 = j + 16
	m.StepsLeft = b
	return
w:
	if Z == 0 {
		goto e
	}
	q = 8523331
	r = 0
	m.StepsLeft = b - 1
	Fn6275(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aa = Fn6415(m, q, 61)
	a = m.M
	b = m.StepsLeft
	if q == aa {
		goto x
	}
	E = aa - q
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[33]))))
	if aJ != 0 {
		l = r
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[34]))
	if F == 0 {
		l = r
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab == 0 {
		l = r
		goto a
	}
	G = ab
	H = F + 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aK = Fn6425(m, q, G, E)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		goto z
	}
A:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if ad != 0 {
		G = ad
		H = H + 4
		goto y
	}
	l = r
a:
	d = l
B:
	if d == 0 {
		goto C
	}
	if d&3 == 0 {
		h = d
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aN == 0 {
		goto D
	}
	s = d + 1
	if s&3 == 0 {
		h = s
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aO == 0 {
		n = s
		goto c
	}
	t = d + 2
	if t&3 == 0 {
		h = t
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aP == 0 {
		n = t
		goto c
	}
	ae = 3
	u = d + ae
	if u&ae == 0 {
		h = u
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aQ == 0 {
		n = u
		goto c
	}
	I = d + 4
	if I&3 != 0 {
		n = I
		goto c
	}
	h = I
b:
	af = h - 5
	ag = h - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 4
	ai = af + ah
	J = ag + ah
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = J
		goto E
	}
	al = ai
	K = J
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	an = al + am
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aR != 0 {
		al = an
		K = K + am
		goto F
	}
	n = an
c:
	i = n - d
G:
	m.StepsLeft = b - 1
	o = Fn4878(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ao = o + 16
	if i != 0 {
		goto H
	}
I:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(i+ao))) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	m.StepsLeft = b - 1
	aU = Fn4449(m, l0, 8523331, 10, j)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto j
	}
	goto e
o:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	at = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	au = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))))
	av = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	f = 33
	O = 8
	e = aq + (ar+(as+(at+(au+(av+(aw+(ax+e*f)*f)*f)*f)*f)*f)*f)*f
	c = c + O
	k = k - O
	goto n
k:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	C = aE + U*33
	goto t
f:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	U = aD + T*33
	V = B + 1
	goto k
l:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	T = aC + S*33
	B = A + 1
	goto f
g:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	S = aB + R*33
	A = z + 1
	goto l
m:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	R = aA + Q*33
	z = y + 1
	goto g
h:
	az = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	Q = az + P*33
	y = x + 1
	goto m
s:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	P = ay + e*33
	x = v - k + 1
	goto h
p:
	U = e
	V = g
	goto k
q:
	S = e
	A = g
	goto l
r:
	Q = e
	y = g
	goto m
i:
	goto w
v:
	Z = 0
	goto i
x:
	d = 0
	goto B
J:
	l = ac + 1
	goto a
z:
	ac = G + E
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if aL == 61 {
		goto J
	}
	goto A
C:
	m.StepsLeft = b - 1
	Fn4466(m, l0, 8523331, 10)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM == 0 {
		goto e
	}
j:
	m.StepsLeft = b
	return
D:
	i = 0
	goto G
H:
	base.MemoryCopy(m, ao, d, i)
	goto I
}
func Fn840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, p, h, q, r, s, t, u, v, H, I, J, e, K, i int32
	var L, j, N, k, O, l, d, w, x, y, z, n, A, B, C, o int32
	var D, E, P, f, F, Q, R, S, T, G int32
	c = l1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	p = base.I32_extend8_s(g)
	switch g {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto d
	case 9, 10, 11, 12, 13:
		goto e
	default:
	}
	switch g - 32 {
	case 0:
		goto e
	case 1:
		goto d
	case 2:
		goto f
	default:
	}
	if g == 39 {
		goto f
	}
d:
	h = 0
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = q & 255
	s = r - 9
	if int32(1)<<(uint(s)%32)&8388639 != 0 {
		goto j
	}
	t = 0
k:
	u = 0
	if t|base.B2i32(r == u) == u {
		goto l
	}
	m.StepsLeft = a - 1
	I = Fn850(m, c, h, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	m.StepsLeft = a
	return I
e:
	c = c + 1
	goto g
h:
	m.StepsLeft = a - 1
	S = Fn4886(m, 8595730)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	m.StepsLeft = a
	return S
f:
	e = c + 1
	if e&3 == 0 {
		d = e
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if K == 0 {
		goto m
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if L == 0 {
		f = i
		goto b
	}
	G = 3
	j = c + G
	if j&G == 0 {
		d = j
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if N == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 == 0 {
		d = k
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if O == 0 {
		f = k
		goto b
	}
	l = c + 5
	if l&3 != 0 {
		f = l
		goto b
	}
	d = l
a:
	w = d - 5
	x = d - 4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 4
	z = w + y
	n = x + y
	A = *(*int32)(unsafe.Add(b, uint32(n)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = n
		goto n
	}
	C = z
	o = n
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 1
	E = C + D
	P = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if P != 0 {
		C = E
		o = o + D
		goto o
	}
	f = E
b:
	F = f - e
p:
	m.StepsLeft = a - 1
	Q = Fn850(m, e, F, p)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	m.StepsLeft = a
	return Q
j:
	t = base.B2i32(uint32(s) <= 23)
	goto k
l:
	v = 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(h+c+v))))
	h = h + v
	q = H
	goto i
c:
	m.StepsLeft = a
	return 0
m:
	F = 0
	goto p
}
func Fn856(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var j, k, l, n, o, c, d, e, g, q, f, r, p, s, h, i int32
	j = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+66)))
	l = k - 97
	if base.B2i32(22 < uint32(l))|base.B2i32(int32(1)<<(uint(l)%32)&4325377 == j) != 0 {
		goto b
	}
	n = k
c:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	o = 0
	c = o
	d = o
	e = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != 3 {
		goto e
	}
f:
	if d != 0 {
		goto g
	}
	f = 1
h:
	if e != 0 {
		goto i
	}
	p = f
j:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(p+l1))) = uint8(s)
	m.StepsLeft = b
	return
b:
	n = 119
	goto c
a:
	c = c + 1
	d = h
	e = i
	goto d
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c+(l0+67)))))
	if g != 43 {
		goto k
	}
	h = d
	i = 1
	goto a
l:
	if g != 0 {
		h = d
		i = e
		goto a
	}
	goto f
k:
	if g != 98 {
		goto l
	}
	h = 1
	i = e
	goto a
g:
	q = 98
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(q)
	f = 2
	goto h
i:
	r = 43
	*(*uint8)(unsafe.Add(a, uint32(f+l1))) = uint8(r)
	p = f + 1
	goto j
}
func Fn887(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, d, h, i, p, j, e, f, k, l, n, q, r, o, s int32
	var t int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if g != 60 {
		goto c
	}
	j = 1
	e = j
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = e + c
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if k == 0 {
		goto a
	}
	if k != 62 {
		goto e
	}
	l = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = f + l
	n = e - l
	if n <= 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn4887(m, c+j, n)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.StepsLeft = a
	return q
a:
	m.StepsLeft = a
	return 0
f:
	o = d - 1
	if o <= 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn4887(m, c, o)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return s
c:
	d = 1
	h = g
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 25 < uint32((h&223-65)&255) {
		goto f
	}
	i = d + c
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	p = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	d = d + 1
	h = p
	goto g
e:
	e = e + 1
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn903(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, e, f, a, r, s, g, t, d, h, u, v, i, j, k, l int64
	var n, o, w, p, q, x int64
	c = l0 + 719468
	if c < 0 {
		e = l0 + 573372
	} else {
		e = c
	}
	f = base.I64_div_s(e, int64(146097))
	a = f*-146097 + c
	r = base.I64_div_u_s(a, int64(36524))
	s = base.I64_div_u_s(a, int64(146096))
	g = 1460
	t = base.I64_div_u_s(a, g)
	d = r + a - (s + t)
	h = base.I64_div_u_s(d, int64(365))
	*(*int64)(unsafe.Add(b, uint32(l1))) = h + f*400
	u = base.I64_div_u_s(d, g)
	v = base.I64_div_u_s(d, int64(36500))
	i = a - u + v + h*-365
	j = 5
	k = 2
	l = i*j + k
	n = 153
	o = base.I64_div_u_s(l, n)
	w = base.I64_div_u_s(o*n+k, j)
	*(*int64)(unsafe.Add(b, uint32(l3))) = i - w + 1
	if uint64(l) < 1530 {
		p = 3
	} else {
		p = -9
	}
	q = p + o
	*(*int64)(unsafe.Add(b, uint32(l2))) = q
	x = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(l1))) = x + base.I64_extend_i32_u(base.B2i32(q < 3))
	return
}
func Fn906(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, k, l, N, n, e, o, p, O, P, Q, q, r, s, R int32
	var f, t, S, g, u, v, T, U, V, h, w, x, W, X, Y, y int32
	var c, i, z, A, B, C, Z, aa, j, D, E, F, G, H, I, J int64
	var K int64
	L = m.G0
	d = L - 16
	m.G0 = d
	c = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch N - 1 {
	case 0, 1:
		n = 3600
		i = base.I64_extend_i32_s(k*n) + (c + base.I64_extend_i32_s(l))
		e = 0
		m.StepsLeft = b - 1
		Fn904(m, i, l0, l0+8, l0+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
		z = 86400
		A = base.I64_rem_s(i, z)
		B = A>>63&z + A
		o = base.I32_wrap_i64(B)
		p = 60
		O = base.I32_rem_u_s(o, p)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(O)
		P = base.I32_div_u_s(o, n)
		C = base.I64_extend_i32_u(P)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
		Q = base.I32_div_s(base.I32_wrap_i64(C*4294963696+B), p)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(Q)
	case 2:
		q = 0
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
		r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		s = d + 12
		R = m.G0
		f = R - 16
		m.G0 = f
		if r == q {
		} else {
			m.StepsLeft = b - 1
			t = Fn900(m, r, c, f+8)
			a = m.M
			b = m.StepsLeft
			if t == 0 {
			} else {
				if s != 0 {
					S = *(*int32)(unsafe.Add(a, uint32(t)))
					*(*int32)(unsafe.Add(a, uint32(s))) = S
				} else {
				}
			}
		}
		m.G0 = f + 16
		Z = *(*int64)(unsafe.Add(a, uint32(l0)+176))
		aa = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
		j = Z + aa
		g = 0
		m.StepsLeft = b - 1
		Fn904(m, j, l0, l0+8, l0+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
		D = 86400
		E = base.I64_rem_s(j, D)
		F = E>>63&D + E
		u = base.I32_wrap_i64(F)
		v = 60
		T = base.I32_rem_u_s(u, v)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(T)
		U = base.I32_div_u_s(u, int32(3600))
		G = base.I64_extend_i32_u(U)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
		V = base.I32_div_s(base.I32_wrap_i64(G*4294963696+F), v)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(V)
	default:
		h = 0
		m.StepsLeft = b - 1
		Fn904(m, c, l0, l0+8, l0+16)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+212)) = h
		*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h
		H = 86400
		I = base.I64_rem_s(c, H)
		J = I>>63&H + I
		w = base.I32_wrap_i64(J)
		x = 60
		W = base.I32_rem_u_s(w, x)
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(W)
		X = base.I32_div_u_s(w, int32(3600))
		K = base.I64_extend_i32_u(X)
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
		Y = base.I32_div_s(base.I32_wrap_i64(K*4294963696+J), x)
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(Y)
	}
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
	m.G0 = d + 16
	m.StepsLeft = b
	return
}
func Fn907(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, i, j, k, d, l, n, A, B, C, o, c, D, e, p, q int32
	var E, F, G, H, I, J, K, L, f int32
	var g, r, s, t, u, N, h, v, w, x, y int64
	z = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch z - 1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		f = 0
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = f
	m.StepsLeft = b
	return
b:
	f = 1
	goto e
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	m.StepsLeft = b - 1
	c = Fn901(m, l1, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	N = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	h = l1 + N
	e = 0
	m.StepsLeft = b - 1
	Fn904(m, h, l0, l0+8, l0+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
	v = 86400
	w = base.I64_rem_s(h, v)
	x = w>>63&v + w
	p = base.I32_wrap_i64(x)
	q = 60
	E = base.I32_rem_u_s(p, q)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(E)
	F = base.I32_div_u_s(p, int32(3600))
	y = base.I64_extend_i32_u(F)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	G = base.I32_div_s(base.I32_wrap_i64(y*4294963696+x), q)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(G)
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn932(m, l0, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn934(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = 3600
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = base.I64_extend_i32_s(i*j) + (l1 + base.I64_extend_i32_s(k))
	d = 0
	m.StepsLeft = b - 1
	Fn904(m, g, l0, l0+8, l0+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	r = 86400
	s = base.I64_rem_s(g, r)
	t = s>>63&r + s
	l = base.I32_wrap_i64(t)
	n = 60
	A = base.I32_rem_u_s(l, n)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(A)
	B = base.I32_div_u_s(l, j)
	u = base.I64_extend_i32_u(B)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u
	C = base.I32_div_s(base.I32_wrap_i64(u*4294963696+t), n)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn944(m *base.Module, l0 int32, l1 int32) int64 {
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
	n = Fn945(m, l0, l1)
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
func Fn945(m *base.Module, l0 int32, l1 int32) int64 {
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
	f = Fn4885(m, 1, c)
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
	q = Fn6405(m, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4832(m, f)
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
func Fn961(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, f, s, g, t, e, u, h, v, w, x, d, i, y, j int32
	var k, l, n, o, z, p, q, A int32
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != f {
		goto b
	}
	e = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 4 {
		goto c
	}
	m.StepsLeft = a - 1
	v = Fn685(m, e, c+12, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		j = 9
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = x
e:
	if 0 <= d {
		goto f
	}
	i = 1
	m.StepsLeft = a - 1
	Fn668(m, i, 8566284, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = i
d:
	k = j
	l = e
	n = 1
g:
	o = 0
	m.StepsLeft = a - 1
	Fn661(m, k, n, o, o, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	p = 1000000000
	q = base.I32_div_u_s(d, p)
	m.StepsLeft = a - 1
	Fn958(m, l1, q, d-q*p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
b:
	g = 1
	m.StepsLeft = a - 1
	Fn660(m, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		k = f
		l = 0
		n = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	d = h
	goto e
}
func Fn982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, h, d, i, e, o, c, p, q, r, s, f, t, g, u int32
	var v, j, w, k int32
	l = l1
	n = m.G0
	h = 16
	d = n - h
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l3
	i = 8
	*(*int32)(unsafe.Add(b, _consts[42])) = d + i
	e = -1
	o = m.G0
	c = o - h
	m.G0 = c
	m.StepsLeft = a - 1
	p = Fn540(m, l0, c+12, c+i)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		g = e
		goto b
	}
	m.StepsLeft = a - 1
	r = Fn978(m, l2, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		g = e
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[44])) = f
	*(*int32)(unsafe.Add(b, _consts[45])) = f
	t = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[46])) = f + t
	g = 0
b:
	m.G0 = c + 16
	if g != -1 {
		goto c
	}
	k = e
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return k
a:
	m.StepsLeft = a
	return 0
c:
	*(*uint8)(unsafe.Add(b, _consts[43])) = uint8(l)
	m.StepsLeft = a - 1
	u = Fn983(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto e
	}
	j = 0
f:
	m.StepsLeft = a - 1
	Fn977(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = j
	goto d
e:
	j = -1
	goto f
}
func Fn994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var E, e, c, f, F, p, G, h, q, r, H, i, I, j, J, s int32
	var k, K, l, d, t, u, v, w, n, x, y, z, o, A, B, L int32
	var g, C, D int32
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if E != 34 {
		goto c
	}
	e = l1
	c = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if f != 92 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	if F != 92 {
		goto c
	}
	p = e + 2
g:
	if l0 != 0 {
		goto h
	}
i:
	e = p
	c = c + 1
	goto e
d:
	m.StepsLeft = a
	return D
c:
	if l0 != 0 {
		goto j
	}
	if l1&3 == 0 {
		d = l1
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if H == 0 {
		goto k
	}
	i = l1 + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if I == 0 {
		g = i
		goto b
	}
	j = l1 + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if J == 0 {
		g = j
		goto b
	}
	s = 3
	k = l1 + s
	if k&s == 0 {
		d = k
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if K == 0 {
		g = k
		goto b
	}
	l = l1 + 4
	if l&3 != 0 {
		g = l
		goto b
	}
	d = l
a:
	t = d - 5
	u = d - 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 4
	w = t + v
	n = u + v
	x = *(*int32)(unsafe.Add(b, uint32(n)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = n
		goto l
	}
	z = w
	o = n
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 1
	B = z + A
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if L != 0 {
		z = B
		o = o + A
		goto m
	}
	g = B
b:
	C = g - l1
n:
	D = C
	goto d
o:
	if l0 == 0 {
		D = c
		goto d
	}
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(l0+c))) = uint8(G)
	m.StepsLeft = a
	return c
f:
	if f == 34 {
		goto o
	}
	if base.B2i32(f == 39)|base.B2i32(f == 44) != 0 {
		goto c
	}
	p = e + 1
	goto g
h:
	*(*uint8)(unsafe.Add(b, uint32(l0+c))) = uint8(f)
	goto i
j:
	h = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l1+h))))
	*(*uint8)(unsafe.Add(b, uint32(l0+h))) = uint8(q)
	r = h + 1
	if q != 0 {
		h = r
		goto p
	}
	m.StepsLeft = a
	return r - 1
k:
	C = 0
	goto n
}
func Fn1007(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, e, i, d, j, k, q, r, s, t, u, v, w, x, c int32
	var y, l, z, A, B, C, D, f, n, E, o, F int32
	var p, G, H int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	d = e
b:
	if d == 0 {
		goto e
	}
	k = d
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r != 1 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if s == 0 {
		goto c
	}
	m.StepsLeft = b
	return l0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	d = h
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto g
	}
	k = j
	goto f
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if t == 1 {
		goto h
	}
	m.StepsLeft = b - 1
	w = Fn4856(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
i:
	p = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	l = base.I32_wrap_i64(p)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if z == 1 {
		goto j
	}
	m.StepsLeft = b - 1
	C = Fn4878(m, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n != 0 {
		goto l
	}
m:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	m.StepsLeft = b - 1
	Fn1009(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return c
h:
	m.StepsLeft = b - 1
	u = Fn4830(m, 28)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		c = u
		goto i
	}
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	A = Fn4830(m, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, f, E, n)
	goto m
}
func Fn1057(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn685(m, d, c+12, k)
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
	Fn661(m, n, l, p, p, o)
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
	Fn1019(m, e)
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
	Fn660(m, i, h)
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
func Fn1072(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = Fn946(m, c, c+8)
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
	q = Fn4886(m, 8508580)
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
	d = Fn946(m, f, f+8)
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
	w = Fn4886(m, l2)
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
func Fn1073(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = Fn946(m, c+4, c+12)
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
	q = Fn4886(m, 8508634)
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
	d = Fn946(m, f+4, f+12)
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
	w = Fn4886(m, l2)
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
func Fn1076(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, e, c, h, i, l, j, f, g, n, o, p int32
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
	f = c - 1
	if l2 != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	g = Fn4885(m, 1, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	q = Fn6405(m, g)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4832(m, g)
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
	h = e
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(9 < uint32((h-48)&255))|base.B2i32(uint32(l1) <= uint32(c-1)) != 0 {
		goto e
	}
	i = c + d
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	l = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	c = c + 1
	h = l
	goto j
d:
	j = d + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = j
	d = j
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, g, d, f)
	goto i
}
func Fn1082(m *base.Module, l0 int32, l1 int64) int64 {
	b := m.StepsLeft
	a := m.M
	var J, c, K, d, L, N, O, p, q, r, P, e, j, Q, s, t int32
	var u, v, k, w, l, f, g, h, x, R, y, z, A, B, n, S int32
	var i, o, C, T, D, E int32
	var F, G, H, I int64
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = J + 1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 8446010
	d = int32(*(*int8)(unsafe.Add(a, uint32(c-1))))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if L == d&255 {
		goto c
	}
	N = 8446011
	O = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if O == d&255 {
		f = N
		g = 4
		goto a
	}
	p = 3
	q = 8446012
	r = d & 255
	P = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if base.B2i32(r == P)|1 == 0 {
		goto d
	}
	w = q
	l = p
e:
	if l == 0 {
		goto f
	}
	f = w
	g = l
a:
	h = f
	x = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d&255 == R {
		goto h
	}
	y = 1
	z = x - y
	if z != 0 {
		h = h + y
		x = z
		goto g
	}
f:
	A = 0
i:
	if A == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if B == 46 {
		goto k
	}
	i = c
	o = B
l:
	if o|32 != 109 {
		goto m
	}
	C = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	D = T
	E = C
n:
	if D == 46 {
		goto o
	}
p:
	if l1 == 12 {
		goto q
	}
	F = 0
r:
	G = 12
	if l1 != G {
		goto s
	}
	H = 0
t:
	if d&255|32 == 97 {
		goto u
	}
	I = H
v:
	m.StepsLeft = b
	return I
c:
	f = K
	g = 5
	goto a
d:
	e = q
	j = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	s = Q ^ r*16843009
	t = -2139062144
	if (16843008-s|s)&t != t {
		f = e
		g = j
		goto a
	}
	u = 4
	v = e + u
	k = j - u
	if 3 < uint32(k) {
		e = v
		j = k
		goto w
	}
	w = v
	l = k
	goto e
h:
	A = h
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	c = c + 1
	goto b
k:
	n = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	i = n
	o = S
	goto l
m:
	D = o
	E = i
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E + 1
	goto p
q:
	F = -12
	goto r
s:
	H = G
	goto t
u:
	I = F
	goto v
}
func Fn1085(m *base.Module, l0 int32) int32 {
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
	d = Fn4885(m, v, c+v)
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
	e = 9206240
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
	h = Fn6423(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	i = Fn6423(m, f)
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
	x = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[50]))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[50]))))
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
	Fn4832(m, d)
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
func Fn1103(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, g, w, x, h, y, z, A, B, i, d, e, j, C, D int32
	var E, F, G, H, c, I, J, K, L, f, k, l, n, o, p int32
	var q, r, s, t int64
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 8 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 8 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+96))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if x == z {
		goto c
	}
b:
	m.StepsLeft = b - 1
	A = Fn4340(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return A
c:
	i = g - 8
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != 0 {
		goto d
	}
e:
	C = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = b - 1
	Fn4376(m, C, 8410687, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return 1
	}
a:
	m.StepsLeft = b
	return 0
f:
	E = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if E == 0 {
		goto g
	}
	c = j
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if I == 0 {
		goto i
	}
	f = c
j:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int64)(unsafe.Add(a, uint32(k)+176))
	r = *(*int64)(unsafe.Add(a, uint32(f)+176))
	if q == r {
		goto k
	}
	if q < r {
		goto l
	}
	n = 1
m:
	o = n
n:
	p = o
o:
	m.StepsLeft = b
	return p
d:
	e = h - 8
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j != 0 {
		goto f
	}
	goto e
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)+64))
	m.StepsLeft = b - 1
	Fn923(m, d, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	c = H
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn923(m, c, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	f = L
	goto j
k:
	s = *(*int64)(unsafe.Add(a, uint32(k)+48))
	t = *(*int64)(unsafe.Add(a, uint32(f)+48))
	if s == t {
		o = 0
		goto n
	}
	if s < t {
		goto p
	}
	l = 1
q:
	p = l
	goto o
p:
	l = -1
	goto q
l:
	n = -1
	goto m
}
func Fn1109(m *base.Module, l0 int32) int32 {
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
	c = Fn1107(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4270(m, c, l0)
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
	t = Fn4886(m, s)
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
func Fn1171(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, j, d, e, f, g, h, k, l, n, o, p, q int32
	i = m.G0
	c = i - 48
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if j != 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	p = *(*int32)(unsafe.Add(b, _consts[51]))
	m.StepsLeft = a - 1
	Fn4376(m, p, 8433977, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
c:
	d = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	f = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if f == 0 {
		goto e
	}
	if e == 2 {
		d = f
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, _consts[51]))
	if e != 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = g
	m.StepsLeft = a - 1
	Fn4376(m, h, 8434083, c+16)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = g
	m.StepsLeft = a - 1
	Fn4376(m, h, 8434206, c+32)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
}
func Fn1192(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn678(m, d, i)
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
	Fn661(m, l, n, 0, o, k)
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
	p = *(*int32)(unsafe.Add(b, _consts[52]))
	if p != 0 {
		goto g
	}
	q = 9026020
h:
	m.StepsLeft = a - 1
	z = Fn1071(m, e+16, y, c+12, q)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn1193(m, l1, z, B)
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
	Fn660(m, h, h)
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
func Fn1196(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[53]))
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
	k = Fn699(m, h, e, 8428737, b)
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
	q = Fn1197(m, n, o, p, 0)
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
func Fn1198(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn678(m, c, i)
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
	Fn661(m, k, n, 0, o, l)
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
	y = Fn1197(m, q, d+p, x, 1)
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
	Fn660(m, h, h)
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
func Fn1207(m *base.Module, l0 int32, l1 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if k == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	n = Fn699(m, j, e, 8536661, c)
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
	Fn1171(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	u = Fn707(m, l1, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn1208(m, w-24, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1216(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[53]))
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
	k = Fn699(m, h, f, 8463591, b)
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
	Fn1217(m, n, o, p, q)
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
func Fn1219(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	j = *(*int32)(unsafe.Add(a, _consts[53]))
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
	k = Fn699(m, h, f, 8462196, b)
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
	Fn1220(m, n, o, p, q)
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
func Fn1224(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn685(m, d, c+12, h)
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
	Fn661(m, j, k, l, l, i)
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
	n = Fn1104(m, w)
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
	Fn1223(m, c+16, y)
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
	Fn660(m, g, g)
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
func Fn1233(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, i, k, 0, h, j)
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
	t = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	u = Fn707(m, l1, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w - 24
	m.StepsLeft = a - 1
	x = Fn1234(m, c+12, s)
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
	Fn4376(m, l, 8410533, l)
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
	Fn660(m, e, e)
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
func Fn1288(m *base.Module, l0 int32) int32 {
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
	Fn4552(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g-28)))
	o = *(*int32)(unsafe.Add(a, _consts[56]))
	p = *(*int32)(unsafe.Add(a, _consts[53]))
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
	q = Fn707(m, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	f = s - 8
	m.StepsLeft = b - 1
	i = Fn925(m)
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
	u = Fn4886(m, j)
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
func Fn1334(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn688(m, j, t)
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
	o = Fn688(m, k, u)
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
	Fn661(m, A, z, 0, x, y)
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
	Q = Fn6337(m, base.F64_abs(base.F64_div(d, e)))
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
	Fn660(m, s, s)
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
	O = Fn6337(m, d)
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
	R = *(*float64)(unsafe.Add(b, uint32(h<<3)+uint32(_consts[57])))
	p = R
	goto d
o:
	if f != 2146435072 {
		goto x
	}
	P = *(*float64)(unsafe.Add(b, uint32(h<<3)+uint32(_consts[58])))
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
func Fn1366(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn688(m, l, F)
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
	t = Fn688(m, n, G)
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
	Fn661(m, N, L, 0, J, K)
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
	Fn660(m, E, E)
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
func Fn1367(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn688(m, c, i)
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
	f = Fn688(m, d, j)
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
	Fn661(m, q, p, 0, n, o)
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
	Fn660(m, h, h)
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
func Fn1368(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn688(m, c, i)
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
	f = Fn688(m, d, j)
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
	Fn661(m, q, p, 0, n, o)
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
	C = Fn6357(m, r, s)
	b = m.M
	a = m.StepsLeft
	*(*float64)(unsafe.Add(b, uint32(l1))) = C
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn660(m, h, h)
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
func Fn1372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn1371(m, b+12, 4, 1)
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
	q = Fn1371(m, b+12, 4, 1)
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
func Fn1378(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, T, e, t, U, V, W, u, X, v, Y, w, x, j, Z, aa int32
	var f, ab, o, ac, y, z, ad, A, g, k, p, B, C, D, E, q int32
	var F, G, H, ae, r, af, ag, I, ah, J, ai, K, L, l, aj, ak int32
	var h, al, N, s, am, an, O, ao, P, ap, Q, R, n, aq, ar, i int32
	var as, S, d int32
	c = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if T != 626 {
		d = c
		goto a
	}
	e = c
	t = l0 + 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 624 {
		goto k
	}
	r = 624
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if af&4 != 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = J + (ai|r)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == -1 {
		goto b
	}
	l = L + J
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if r == aj {
		goto n
	}
o:
	K = l + 12
	goto m
a:
	m.StepsLeft = b
	return d
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if U&4 != 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = v + (Y|e)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == -1 {
		goto c
	}
	j = x + v
	Z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if e == Z {
		goto r
	}
s:
	w = j + 12
	goto q
t:
	if f == 0 {
		d = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ab != 6 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ac != 8 {
		d = c
		goto a
	}
	y = 1
	z = t + 4
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	A = int32(uint32(ad) >> (uint(y) % 32))
	g = 0
	k = o + 17
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == A {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k-1))))
	B = p & 223
	C = B - 65 ^ (B - 71)
	D = 31
	if int32(uint32(C)>>(uint(D)%32))|(p^48-10)>>(uint(D)%32) == 0 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	q = E & 223
	F = q - 65 ^ (q - 71)
	G = 31
	if int32(uint32(F)>>(uint(G)%32))|(E^48-10)>>(uint(G)%32) == 0 {
		goto d
	}
	H = 31
	ae = q + F>>(uint(H)%32)&217 - 16 | (C>>(uint(H)%32)&9+p)<<4
	*(*uint8)(unsafe.Add(a, uint32(g+z))) = uint8(ae)
	g = g + 1
	k = k + 2
	goto u
e:
	goto t
c:
	f = 0
	goto e
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(V) <= uint32(e) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = W + e<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if X != 0 {
		f = u
		goto e
	}
	goto c
r:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aa == 0 {
		f = j
		goto e
	}
	goto s
v:
	if uint32(A) <= uint32(g) {
		e = e + y
		t = z
		goto j
	}
	d = c
	goto a
d:
	goto v
w:
	if h == 0 {
		d = c
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if al != 4 {
		d = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	if 624 < uint32(N) {
		d = c
		goto a
	}
	s = 625
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if am&4 != 0 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = P + (ap|s)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto f
	}
	n = R + P
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if s == aq {
		goto z
	}
i:
	Q = n + 12
	goto y
g:
	goto w
b:
	h = 0
	goto g
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ag) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[59]))))
	if ah != 0 {
		h = I + 9984
		goto g
	}
	goto b
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ak == 0 {
		h = l
		goto g
	}
	goto o
A:
	if i == 0 {
		d = c
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if as != 4 {
		d = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	d = base.B2i32(uint32(S) < 2)
	goto a
h:
	goto A
f:
	i = 0
	goto h
x:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(an) <= uint32(s) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[60]))))
	if ao != 0 {
		i = O + 10000
		goto h
	}
	goto f
z:
	ar = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ar == 0 {
		i = n
		goto h
	}
	goto i
	goto i
}
func Fn1382(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn4411(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10217628
	m.StepsLeft = b - 1
	k = Fn4456(m, e, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn4411(m)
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
	q = Fn4456(m, p, c)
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
	y = Fn498(m, f, 8509687, f)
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
	Fn659(m)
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
func Fn1386(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 28
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn1389(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn1389(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+28, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn1423(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn678(m, c, g)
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
	k = Fn678(m, d, j)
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
	Fn661(m, r, q, 0, o, p)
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
	D = *(*int32)(unsafe.Add(b, _consts[61]))
	if D == 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	E = Fn6416(m, i+t, s+t)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = E
	m.StepsLeft = a
	return
c:
	f = 2
	m.StepsLeft = a - 1
	Fn660(m, f, f)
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
	*(*int32)(unsafe.Add(b, _consts[61])) = 28080380
	goto j
}
func Fn1454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn1461(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, G, o, H, d, I, J, p, q, K, e, f, L, N, r, s int32
	var O, t, u, v, w, x, y, P, g, h, Q, z, i, j, k, A int32
	var B, C, l, D, n, E, F int32
	c = 0
	G = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if G != 2 {
		goto d
	}
	d = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if I == 6 {
		goto e
	}
	p = 1
	m.StepsLeft = a - 1
	q = Fn678(m, d, p)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		t = d
		u = p
		goto f
	}
	e = q
g:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if L == 6 {
		goto h
	}
	r = 2
	m.StepsLeft = a - 1
	s = Fn678(m, f, r)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s != 0 {
		g = s
		goto b
	}
	t = f
	u = r
f:
	v = t
	w = 4
	x = u
	y = 9
i:
	m.StepsLeft = a - 1
	Fn661(m, y, x, 0, w, v)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	Q = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if uint32(h) <= uint32(Q) {
		goto j
	}
	F = 2
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = F
	m.StepsLeft = a
	return
d:
	o = 2
	m.StepsLeft = a - 1
	Fn660(m, o, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		v = c
		w = c
		x = c
		y = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	J = *(*int32)(unsafe.Add(b, uint32(d)))
	e = J
	goto g
h:
	N = *(*int32)(unsafe.Add(b, uint32(f)))
	g = N
	goto b
j:
	z = 16
	i = 0
	if h == i {
		n = i
		goto c
	}
	j = e + z
	k = g + z
	A = h
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if B == C {
		goto m
	}
	n = B - C
c:
	if n != 0 {
		goto n
	}
	E = 3
o:
	F = E
	goto k
m:
	l = 1
	D = A - l
	if D != 0 {
		j = j + l
		k = k + l
		A = D
		goto l
	}
	n = i
	goto c
n:
	E = 2
	goto o
}
func Fn1479(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn678(m, c, h)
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
	Fn661(m, k, l, 0, n, j)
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
		o = 8506215
		goto f
	case 1:
		goto g
	default:
	}
	o = 8514598
f:
	p = 0
	m.StepsLeft = a - 1
	Fn6185(m, p, 8192, o, p)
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
	Fn660(m, g, g)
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
func Fn1497(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn678(m, c, h)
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
	Fn661(m, k, l, 0, n, j)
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
	o = Fn1498(m, d)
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
	Fn660(m, g, g)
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
	x = *(*int32)(unsafe.Add(b, _consts[32]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x
	m.StepsLeft = a
	return
g:
	p = 6
	goto h
}
func Fn1518(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, u, h, v, c, w, x, i, j, y, d, e, z, A, k, l int32
	var B, n, o, p, q, r, s, C, f, t, D, E, F int32
	g = 0
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != 2 {
		goto c
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto d
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn678(m, c, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j == 0 {
		n = c
		o = i
		goto e
	}
	d = j
f:
	e = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if z == 6 {
		goto g
	}
	k = 2
	m.StepsLeft = a - 1
	l = Fn678(m, e, k)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		f = l
		goto b
	}
	n = e
	o = k
e:
	p = 4
	q = n
	r = o
	s = 9
h:
	m.StepsLeft = a - 1
	Fn661(m, s, r, 0, p, q)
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
	D = *(*int32)(unsafe.Add(b, uint32(d)+12))
	E = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	F = Fn1413(m, d+t, D, f+t, E, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	m.StepsLeft = a
	return
c:
	h = 2
	m.StepsLeft = a - 1
	Fn660(m, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		p = 0
		q = g
		r = g
		s = 1
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	d = x
	goto f
g:
	A = *(*int32)(unsafe.Add(b, uint32(e)))
	f = A
	goto b
}
func Fn1523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1542(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, i, k, 0, h, j)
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
	t = Fn4438(m, s)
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
	Fn1655(m, c+8, l1)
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
	Fn660(m, e, e)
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
func Fn1555(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var p, g, a, c, e, h, i, j, k, f, l, n, o, q int32
	p = *(*int32)(unsafe.Add(d, uint32(l0)+12))
	g = int32(uint32(p) >> 1)
	a = 0
	c = l0 + 17
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if a == g {
			break
		}
		e = int32(*(*uint8)(unsafe.Add(d, uint32(c-1))))
		h = e & 223
		i = h - 65 ^ (h - 71)
		j = 31
		if int32(uint32(i)>>(uint(j)%32))|(e^48-10)>>(uint(j)%32) == 0 {
			break
		}
		k = int32(*(*uint8)(unsafe.Add(d, uint32(c))))
		f = k & 223
		l = f - 65 ^ (f - 71)
		n = 31
		if int32(uint32(l)>>(uint(n)%32))|(k^48-10)>>(uint(n)%32) == 0 {
			break
		}
		o = 31
		q = f + l>>(uint(o)%32)&217 - 16 | (i>>(uint(o)%32)&9+e)<<4
		*(*uint8)(unsafe.Add(d, uint32(a+l1))) = uint8(q)
		a = a + 1
		c = c + 2
		continue
		break
	}
	m.StepsLeft = b
	return base.B2i32(uint32(g) <= uint32(a))
}
func Fn1581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn4575(m, l0)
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
	i = Fn4575(m, l1)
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
	v = Fn1413(m, e+j, t, f+j, u, l2)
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
	Fn4832(m, c)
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
	Fn4832(m, d)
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
func Fn1699(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, g, h, t, i, j, d, u, v, k, l, w, n, o, p int32
	var e, x, y, q, r, c int32
	m.StepsLeft = b - 1
	f = Fn4606(m, l0, l1)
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
func Fn1702(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[62])) = 2
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	*(*int32)(unsafe.Add(a, _consts[64])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	m.StepsLeft = c - 1
	i = Fn3110(m, 11293992, 11294040)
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
	n = Fn4564(m, b, 0)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4552(m, b)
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
func Fn1771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	K = Fn6410(m, i+16, l2+16, w)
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
	S = Fn4276(m, e, d)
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
	F = Fn4391(m, l2)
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
	U = Fn4441(m, l0, l2, j)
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
	P = Fn4288(m, e, d)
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
	Fn6185(m, C, 2, 8425596, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	f = C
	goto a
}
func Fn1777(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn682(m, i, h)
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
	Fn661(m, l, o, 0, n, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	u = *(*int32)(unsafe.Add(b, _consts[0]))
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
	Fn660(m, g, f)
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
func Fn1798(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, n, o, d, c, i, w, N, O, P, Q, R, S, T, U, e int32
	var x, f, V, y, p, W, z, q, X, A, r, Y, B, s, Z, C int32
	var t, aa, D, E, ab, u, F, ac, G, H, k, ad, v, ae, af, j int32
	var ag, ah, I, ai, g, l, aj, ak, al, J, K, am, an, ao, L, ap int32
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	n = 8420421
	o = 16
	d = 5381
	c = h
	i = h
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = o + i
	if 8 <= uint32(w) {
		goto l
	}
	f = n - i
	switch w - 1 {
	case 0:
		goto m
	case 1:
		C = d
		t = f
		goto d
	case 2:
		goto n
	case 3:
		A = d
		r = f
		goto e
	case 4:
		goto o
	case 5:
		y = d
		p = f
		goto f
	case 6:
		goto p
	default:
		u = d
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = F + (ac|u)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == -1 {
		goto s
	}
	k = H + F
	ad = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ad != u|-2147483648 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ae != o {
		goto b
	}
	m.StepsLeft = b - 1
	af = Fn6410(m, v+16, n, o)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		j = k
		goto g
	}
b:
	G = k + 12
	goto r
a:
	m.StepsLeft = b
	return
t:
	if j == 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ag == 6 {
		goto u
	}
	m.StepsLeft = b - 1
	I = Fn4575(m, j)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	g = I
	l = I
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	ak = Fn4878(m, aj+1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	K = J + 1
	if K != 0 {
		goto w
	}
x:
	if g == 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if an&64 != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	L = ao - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4832(m, g)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	goto a
l:
	N = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))))
	e = 33
	x = 8
	d = N + (O+(P+(Q+(R+(S+(T+(U+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + x
	i = i - x
	goto k
h:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	u = ab + D*33
	goto q
d:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	D = aa + C*33
	E = t + 1
	goto h
i:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	C = Z + B*33
	t = s + 1
	goto d
e:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	B = Y + A*33
	s = r + 1
	goto i
j:
	X = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	A = X + z*33
	r = q + 1
	goto e
f:
	W = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	z = W + y*33
	q = p + 1
	goto j
p:
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))))
	y = V + d*33
	p = n - i + 1
	goto f
m:
	D = d
	E = f
	goto h
n:
	B = d
	s = f
	goto i
o:
	z = d
	q = f
	goto j
g:
	goto t
s:
	j = 0
	goto g
u:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	g = h
	l = ah
	goto v
c:
	m.StepsLeft = b
	return
w:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, am, l+16, K)
	goto x
}
func Fn1828(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, i, c, o, j, p, q, r, k, e, f, g, s, d, t int32
	var u, v, h int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if l != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, _consts[73]))
	if i != 0 {
		goto f
	}
	c = 11210412
g:
	if c == 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if o&4 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	j = Fn4411(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	m.StepsLeft = a - 1
	Fn4420(m, j)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+20))
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = r * 24
	f = k
	g = k + 20
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if s == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(g)))
	if d == 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if t&64 == 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn722(m, l1, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	h = 24
	e = e - h
	f = f + h
	g = g + h
	goto h
e:
	m.StepsLeft = a - 1
	Fn659(m)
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
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(b, uint32(l1))) = 10217628
	goto c
f:
	c = i
	goto g
i:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = u + 1
	goto j
}
func Fn1835(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, j, k, c, l, e, n, o, f, p, q, r, g, s, h int32
	var t, u, v int32
	_ = q
	i = m.G0
	d = i - 16
	m.G0 = d
	m.StepsLeft = a - 1
	Fn1833(m, l0+48)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if k != 0 {
		goto c
	}
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	c = Fn4855(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 30064771072
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+23)) = uint8(e)
	n = *(*int32)(unsafe.Add(b, _consts[74]))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = n
	o = *(*int32)(unsafe.Add(b, _consts[75]))
	*(*int32)(unsafe.Add(b, uint32(c)+19)) = o
	f = l0 + 8
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	q = Fn3114(m, p, c, d, e, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if g&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	h = s - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = h
	if h != 0 {
		goto b
	}
	if g&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4552(m, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4552(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a - 1
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn1848(m *base.Module, l0 int32) int32 {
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
func Fn1876(m *base.Module, l0 int32) int32 {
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
	d = *(*int32)(unsafe.Add(a, _consts[76]))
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
func Fn1894(m *base.Module, l0 int32) {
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
	Fn4266(m, l0)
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
	Fn1859(m, g-56)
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
	Fn1849(m, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = a - 1
	Fn4468(m, i)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn4832(m, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, o, p, q, r, i, s, j, g, t, e, k, h, u, f, l int32
	var n, v, w, c int32
	b = 0
	m.StepsLeft = a - 1
	o = Fn3047(m, l0, b, b)
	d = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		c = b
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn3040(m, l0)
	d = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		c = b
		goto a
	}
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	i = Fn3040(m, l0)
	d = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if i < 0 {
		c = b
		goto a
	}
	if i&128 != 0 {
		goto c
	}
	j = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn3040(m, l0)
	d = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if g < 0 {
		c = b
		goto a
	}
	e = g&127 | j<<7
	if 2048 < uint32(e) {
		c = b
		goto a
	}
	if g&128 != 0 {
		j = e
		goto d
	}
	k = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	h = Fn3040(m, l0)
	d = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if h < 0 {
		c = b
		goto a
	}
	f = h&127 | k<<7
	if 2048 < uint32(f) {
		c = b
		goto a
	}
	if h&128 != 0 {
		k = f
		goto e
	}
	l = 0
	if base.B2i32(e == l)|base.B2i32(f == l) != 0 {
		c = b
		goto a
	}
	n = 15
	if l2 != 0 {
		c = n
		goto a
	}
	v = *(*int32)(unsafe.Add(d, uint32(l1)))
	*(*int32)(unsafe.Add(d, uint32(v))) = e
	w = *(*int32)(unsafe.Add(d, uint32(l1)))
	*(*int32)(unsafe.Add(d, uint32(w)+4)) = f
	c = n
a:
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
}
func Fn1963(m *base.Module, l0 int32) {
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
				Fn6435(m, l)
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
		Fn6435(m, n)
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
			Fn6435(m, q)
			b = m.M
			a = m.StepsLeft
			e = e + 4
			f = f + 1
			continue
			break
		}
		m.StepsLeft = a - 1
		Fn6435(m, i)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn1977(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, c, C, D, p, E, d, F, G, H, i, I, j, J, k, K int32
	var l, e, q, r, s, t, n, u, v, w, o, x, y, L, g, f int32
	var h, N, z, O, A int32
	B = m.G0
	c = B - 4112
	m.G0 = c
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if C != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	p = Fn1973(m, l0+16)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if p == 0 {
		goto d
	}
	d = c + 15
	m.StepsLeft = a - 1
	F = Fn3066(m, p, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != 0 {
		goto f
	}
	A = 2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = A
d:
	m.G0 = c + 4112
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto d
	}
c:
	m.StepsLeft = a
	return
f:
	if d&3 == 0 {
		e = d
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if H == 0 {
		goto h
	}
	i = c + 16
	if i&3 == 0 {
		e = i
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if I == 0 {
		g = i
		goto b
	}
	j = c + 17
	if j&3 == 0 {
		e = j
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if J == 0 {
		g = j
		goto b
	}
	k = c + 18
	if k&3 == 0 {
		e = k
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if K == 0 {
		g = k
		goto b
	}
	l = c + 19
	if l&3 != 0 {
		g = l
		goto b
	}
	e = l
a:
	q = e - 5
	r = e - 4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 4
	t = q + s
	n = r + s
	u = *(*int32)(unsafe.Add(b, uint32(n)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = n
		goto i
	}
	w = t
	o = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	y = w + x
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if L != 0 {
		w = y
		o = o + x
		goto j
	}
	g = y
b:
	f = g - d
k:
	m.StepsLeft = a - 1
	h = Fn4878(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	z = h + 16
	if f != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	O = 0
	*(*uint8)(unsafe.Add(b, uint32(f+z))) = uint8(O)
	A = 262
	goto g
h:
	f = 0
	goto k
l:
	base.MemoryCopy(m, z, d, f)
	goto m
}
func Fn1993(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, p, O, q, P, k, Q, r, s, R, S, c, t, u, f, T int32
	var g, U, h, V, i, W, l, d, v, w, x, y, n, z, A, B int32
	var o, C, D, X, e, E, F, G, H, I, J, K, Y, L, Z, aa int32
	var N, ab int32
	j = 0
	p = 1
	O = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if O != p {
		goto d
	}
	k = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if Q != 6 {
		goto e
	}
	S = *(*int32)(unsafe.Add(b, uint32(k)))
	c = S
f:
	t = 16
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = c + t
	if f&3 == 0 {
		d = f
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if T == 0 {
		goto g
	}
	g = c + 17
	if g&3 == 0 {
		d = g
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if U == 0 {
		e = g
		goto b
	}
	h = c + 18
	if h&3 == 0 {
		d = h
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if V == 0 {
		e = h
		goto b
	}
	i = c + 19
	if i&3 == 0 {
		d = i
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if W == 0 {
		e = i
		goto b
	}
	l = c + 20
	if l&3 != 0 {
		e = l
		goto b
	}
	d = l
a:
	v = d - 5
	w = d - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 4
	y = v + x
	n = w + x
	z = *(*int32)(unsafe.Add(b, uint32(n)))
	A = -2139062144
	if (16843008-z|z)&A == A {
		v = y
		w = n
		goto h
	}
	B = y
	o = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 1
	D = B + C
	X = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if X != 0 {
		B = D
		o = o + C
		goto i
	}
	e = D
b:
	E = e - f
j:
	if u == E {
		goto k
	}
	F = 1
	G = t
l:
	H = 9
	I = k
	J = F
	K = G
m:
	m.StepsLeft = a - 1
	Fn661(m, H, J, 0, K, I)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	m.StepsLeft = a
	return
k:
	if u != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	ab = *(*int32)(unsafe.Add(b, _consts[32]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = ab
	m.StepsLeft = a
	return
d:
	q = 1
	m.StepsLeft = a - 1
	Fn660(m, q, q)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		H = p
		I = j
		J = j
		K = j
		goto m
	}
c:
	m.StepsLeft = a
	return
e:
	r = 1
	m.StepsLeft = a - 1
	s = Fn678(m, k, r)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if s != 0 {
		c = s
		goto f
	}
	F = r
	G = 16
	goto l
g:
	E = 0
	goto j
n:
	m.StepsLeft = a - 1
	L = Fn1989(m, c)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = L
	aa = *(*int32)(unsafe.Add(b, uint32(L)+4))
	if aa&64 != 0 {
		goto o
	}
	N = 262
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = N
	m.StepsLeft = a
	return
o:
	N = 6
	goto p
}
func Fn1998(m *base.Module, l0 int32, l1 int32) {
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
	B = Fn698(m, A, 8533551, c+16)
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
	q = *(*int32)(unsafe.Add(a, _consts[77]))
	if q != 0 {
		goto h
	}
	h = 11295672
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
	I = Fn6410(m, f+16, d+16, u)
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
	L = Fn3062(m, K)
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
	if Q != 9230716 {
		p = y
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	Fn77(m, R)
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
	D = Fn4391(m, d)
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
	Fn2965(m, g, 0, 8, x, 1, 46, 8567101, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = x
	goto e
}
func Fn2013(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, k, l, n, c, o, p, q, r, s, t, f, g int32
	var u, d, v int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	i = Fn707(m, l2, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn727(m, l2, 8398686, 7)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if r != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(t)+188))
	if f != 0 {
		goto g
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	m.StepsLeft = b - 1
	Fn726(m, l2, 8398686, 7, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4552(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.G0 = c + 16
	goto e
f:
	m.StepsLeft = b - 1
	Fn4552(m, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	m.StepsLeft = b
	return
g:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = 0
	m.StepsLeft = b - 1
	Fn3112(m, f, g, u, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = Fn6409(m, 8519942, j, 4)
	a = m.M
	b = m.StepsLeft
	if A == p {
		goto h
	}
	q = 0
	m.StepsLeft = b - 1
	c = Fn6434(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == q {
		i = q
		goto b
	}
	r = 0
	base.MemoryFill(m, c, r, int32(112))
	m.StepsLeft = b - 1
	B = Fn6414(m, h, 43)
	a = m.M
	b = m.StepsLeft
	if B == r {
		goto i
	}
	l = p
j:
	m.StepsLeft = b - 1
	C = Fn6414(m, h, 101)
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
	G = Fn6278(m, f)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
c:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3895
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3896
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3897
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3898
	m.StepsLeft = b - 1
	H = Fn6390(m, c)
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
	*(*int32)(unsafe.Add(a, _consts[78])) = 28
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
	D = Fn6248(m, f, 2, e+16)
	a = m.M
	b = m.StepsLeft
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	s = E
	goto l
m:
	t = 0
	m.StepsLeft = b - 1
	u = Fn6248(m, f, 3, t)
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
	F = Fn6248(m, f, 4, e)
	a = m.M
	b = m.StepsLeft
	goto t
o:
	x = 0
	goto p
}
func Fn2047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if i != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, _consts[80]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.I64_extend_i32_u(j+l2) <= B {
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn2898(m, l1, l2)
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
	n = Fn3047(m, l, 0, 2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	q = Fn3038(m, p, l1, f)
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
	u = Fn3047(m, e, t, 0)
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
	d = Fn3034(m, g, l1, l2)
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
func Fn2069(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d, e, f, g int32
	switch l0 {
	case 0:
		g = 48
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	default:
	}
	if l1 == 1 {
		goto p
	}
	f = 102
q:
	g = f
a:
	return g
o:
	if l1 == 1 {
		goto r
	}
	e = 101
s:
	return e
n:
	if l1 == 1 {
		goto t
	}
	d = 100
u:
	return d
m:
	if l1 == 1 {
		goto v
	}
	c = 99
w:
	return c
l:
	if l1 == 1 {
		goto x
	}
	b = 98
y:
	return b
k:
	if l1 == 1 {
		goto z
	}
	a = 97
A:
	return a
j:
	return 57
i:
	return 56
h:
	return 55
g:
	return 54
f:
	return 53
e:
	return 52
d:
	return 51
c:
	return 50
b:
	return 49
z:
	a = 65
	goto A
x:
	b = 66
	goto y
v:
	c = 67
	goto w
t:
	d = 68
	goto u
r:
	e = 69
	goto s
p:
	f = 70
	goto q
}
func Fn2105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn2118(m, l0, i, l2)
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
	l = Fn2118(m, l0, k, l2)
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
	h = Fn2118(m, l0, g, l2)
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
func Fn2113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2109(m, l0, l1)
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
	Fn2109(m, l0, l2)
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
	e = Fn2100(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
}
func Fn2118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn2119(m, l0, b, l2)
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
func Fn2119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2109(m, l0, l1)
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
	Fn2109(m, l0, l2)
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
	e = Fn2100(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
}
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = *(*int32)(unsafe.Add(b, _consts[81]))
	if s == d {
		e = d
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[82]))
	if t == 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(b, _consts[83]))
	if u == 0 {
		e = d
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[84]))
	if v == 0 {
		e = d
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[85]))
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
	E = Fn2127(m, l0, o, l, n)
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
	x = Fn2127(m, l0, 3, l1, l2)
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
	D = Fn2096(m, k+12, l1, l2)
	b = m.M
	a = m.StepsLeft
	q = base.B2i32(D == 0)
	goto i
j:
	r = f
	goto k
}
func Fn2140(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, f, g, h, i, j, q, r, s, e, t, u, v, c, w int32
	var x, y, z, A, d, B, C, k, D, l, E, F, n int32
	_ = q
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+172)))
	if o == 0 {
		goto d
	}
e:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+168))
	if F != 0 {
		goto f
	}
	n = 0
g:
	m.StepsLeft = a
	return l0 + n
d:
	p = m.G0
	f = p - 96
	m.G0 = f
	g = 0
	h = l0 + 168
	if base.B2i32(l0 == g)|base.B2i32(h == g) == g {
		goto h
	}
i:
	m.G0 = f + 96
	s = *(*int32)(unsafe.Add(b, uint32(l0)+168))
	if s == 0 {
		goto c
	}
	e = l0 + 84
	m.StepsLeft = a - 1
	t = Fn2161(m, e, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(b, uint32(h)))
	c = 0
	w = *(*int32)(unsafe.Add(b, _consts[81]))
	if w == c {
		d = c
		goto a
	}
	x = *(*int32)(unsafe.Add(b, _consts[82]))
	if x == 0 {
		d = c
		goto a
	}
	y = *(*int32)(unsafe.Add(b, _consts[83]))
	if y == 0 {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(b, _consts[84]))
	if z == 0 {
		d = c
		goto a
	}
	A = *(*int32)(unsafe.Add(b, _consts[85]))
	d = base.B2i32(A != 0)
a:
	if d == 1 {
		goto k
	}
	k = 10
l:
	if k == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn2111(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = 0
	base.MemoryFill(m, e, l, int32(84))
	m.StepsLeft = a
	return l
h:
	i = f + 12
	base.MemoryCopy(m, i, l0, int32(84))
	j = 0
	m.StepsLeft = a - 1
	q = Fn2078(m, i, j, h, j)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto i
	}
b:
	m.StepsLeft = a
	return 0
c:
	E = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+172)) = uint8(E)
	goto e
j:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	B = Fn2078(m, e, v, 0, 9231632)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	k = B
	goto l
f:
	n = 84
	goto g
}
func Fn2148(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, r, j, l, f, g, s, n, t, u, v, w, x, y, k, z int32
	var o, A, p, d, c, B, C, D, q, h, E, F, G, i int32
	_ = F
	e = 0
	r = m.G0
	j = r - 16
	m.G0 = j
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l == e {
		i = e
		goto a
	}
	f = l0 + 16
	g = f + l
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if s == 91 {
		goto g
	}
	k = 0
	z = m.G0
	o = z - 16
	m.G0 = o
	if base.B2i32(f == k)|base.B2i32(g == k) == k {
		goto h
	}
	p = k
i:
	m.G0 = o + 16
	if p == 1 {
		i = e
		goto a
	}
	d = 0
	if base.B2i32(f == d)|base.B2i32(g == d) != 0 {
		h = d
		goto b
	}
	c = f
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) <= uint32(c) {
		goto k
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch B - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		q = c
		goto e
	default:
		h = d
	case 4:
		goto l
	}
b:
	if h == 1 {
		i = e
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(j))) = 8399615
	E = *(*int32)(unsafe.Add(b, _consts[86]))
	m.StepsLeft = a - 1
	F = Fn519(m, E, 0, 8509268, j)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	i = -1
a:
	m.G0 = j + 16
	m.StepsLeft = a
	return i
g:
	n = g - 1
	t = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if t != 93 {
		goto c
	}
	if l == 1 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+17)))
	if u|32 != 118 {
		goto f
	}
	m.StepsLeft = a - 1
	v = Fn2128(m, l0+17, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if v != 0 {
		goto c
	}
	i = e
	goto a
f:
	m.StepsLeft = a - 1
	x = Fn2126(m, l0+17, n)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x != 0 {
		goto c
	}
	i = e
	goto a
d:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	A = Fn2096(m, o+12, f, g)
	b = m.M
	a = m.StepsLeft
	p = base.B2i32(A == 0)
	goto i
k:
	h = 1
	goto b
e:
	c = q + 1
	goto j
l:
	if g-c < 3 {
		h = d
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	switch C - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		h = d
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	switch D - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		q = c + 2
		goto e
	default:
		h = d
		goto b
	}
}
func Fn2154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = Fn2136(m, l0, j, j+o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = p
e:
	f = 11293416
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
		e = 8402326
		goto b
	default:
	}
	m.StepsLeft = a - 1
	r = Fn2142(m)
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
	d = 11293392
	e = 8399439
b:
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	u = Fn498(m, t, e, 0)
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
	l = Fn2136(m, l0, h, h)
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
	e = 8509168
	goto b
g:
	d = f
	e = 8447040
	goto b
}
func Fn2155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, i, o, p, q, c, r, j, s, e, t, u, v, k, w, d int32
	var l, x, y, f, g, z, A, B, h int32
	_ = A
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if n == 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	c = Fn4569(m, q)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = c + 16
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	e = Fn2130(m, l0, j, j+s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if u&64 != 0 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	k = v - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	if k != 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = e
b:
	l = 11293416
	switch d {
	case 0:
		h = d
		goto c
	case 1:
		goto f
	default:
	}
	if d != 13 {
		goto g
	}
	f = l
	g = 8399536
d:
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	A = Fn498(m, z, g, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = -1
c:
	m.StepsLeft = a
	return h
e:
	i = 0
	m.StepsLeft = a - 1
	o = Fn2130(m, l0, i, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		d = o
		goto b
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	x = Fn2142(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		h = -1
		goto c
	}
	f = 11293392
	g = 8402300
	goto d
f:
	f = l
	g = 8509200
	goto d
}
func Fn2180(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = Fn678(m, d, i)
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
	Fn661(m, k, n, 0, o, l)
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
	Fn2181(m, l0, l1, l2, c)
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
	Fn660(m, h, h)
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
func Fn2182(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, t, c, g, u, h, v, d, i, j, k, w, l, n, o, p int32
	var x, q, e, y, r, s, z int32
	f = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	g = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != g {
		goto e
	}
	d = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if i == 6 {
		goto f
	}
	j = 1
	if i == j {
		goto b
	}
	m.StepsLeft = a - 1
	k = Fn678(m, d, 1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	l = 9
	n = d
	o = j
	p = 5
g:
	m.StepsLeft = a - 1
	Fn661(m, l, o, 0, p, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = s
	m.StepsLeft = a - 1
	Fn2181(m, l0, l1, l2, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
b:
	s = 1
	goto d
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if y&64 != 0 {
		goto i
	}
	r = 262
j:
	s = r
	goto d
f:
	q = *(*int32)(unsafe.Add(b, uint32(d)))
	if q == 0 {
		goto b
	}
	e = q
	goto c
e:
	h = 1
	m.StepsLeft = a - 1
	Fn660(m, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		l = g
		n = f
		o = f
		p = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
i:
	r = 6
	goto j
}
func Fn2193(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, f, l, g, h, n, i, d, o, e, p, j, q, r, k, s int32
	if l1 != 0 {
		goto b
	}
c:
	m.StepsLeft = c
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(l) <= uint32(f) {
		goto d
	}
	j = f
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(q+j<<2))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r + 1
	k = 0
f:
	if k == 0 {
		goto g
	}
h:
	goto c
d:
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 4294967167 < uint32(h) {
		e = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	i = h + 128
	m.StepsLeft = c - 1
	d = Fn2184(m, n, i<<2)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto i
	}
	if d == 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = d
a:
	if e == 0 {
		k = 2
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = p
	goto e
i:
	m.StepsLeft = c
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s - 1
	goto h
}
func Fn2255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = 10972528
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
	d = 10887184
	e = -128024
	goto b
i:
	d = 10819952
	e = -334
	goto b
j:
	d = 10821840
	e = -16422
	goto b
f:
	d = 10890208
	e = -262420
	goto b
g:
	t = j | 64
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(t)
	goto h
}
func Fn2385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	e = Fn2200(m, l1, d, j)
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
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[87]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(s)
	i = 1
	f = f - i
	g = g + i
	h = h + i
	goto d
}
func Fn2421(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B int32
	if l0 == 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = 1
	if uint32(g-c) <= uint32(c) {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n != 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if q != 0 {
		goto m
	}
n:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if t != 0 {
		goto o
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2406(m, l0+76, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	A = Fn2201(m, z, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return A
d:
	m.StepsLeft = b
	return 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2406(m, l0, e)
	a = m.M
	b = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2406(m, l0+16, h)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto h
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2406(m, l0+32, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2406(m, l0+40, o)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto l
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2406(m, l0+52, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto n
o:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2406(m, l0+68, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2436(m *base.Module, l0 int32) {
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
func Fn2443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var k, l, n, o, p, q, a, f, r, d, e, g, h, s, t, i int32
	var j, u, v int32
	_ = u
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if 2 <= uint32(k-1) {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	q = m.G0
	a = q - 4112
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[88]))) = 24
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[89]))) = a + 4096
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[90]))) = a
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = a
	m.StepsLeft = c - 1
	f = Fn2396(m, l0, o, p, 807, a)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	i = f
e:
	j = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	if a != j {
		goto f
	}
b:
	m.G0 = a + 4112
	m.StepsLeft = c
	return i
c:
	m.StepsLeft = c - 1
	l = Fn2444(m, l1, l2)
	b = m.M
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
	d = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[91])))
	e = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[90])))
	if uint32(e) < uint32(d) {
		goto g
	}
	h = d
h:
	m.StepsLeft = c - 1
	s = Fn2475(m, e, h-e, l2)
	b = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = s
	goto e
g:
	g = d - 1
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[91]))) = g
	h = g
	goto h
f:
	m.StepsLeft = c - 1
	u = Fn2186(m, j)
	b = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2445(m *base.Module, l0 int32, l1 int32) int32 {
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
	a9 = Fn2475(m, c, at-c, l1)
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
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(S-ay*ax))+uint32(_consts[92]))))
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
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(V-aD*aC))+uint32(_consts[92]))))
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
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(Y-aI*aH))+uint32(_consts[92]))))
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
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(ab-aN*aM))+uint32(_consts[92]))))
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
func Fn2452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	j = Fn2425(m, l0, l0+l1, c+8, i, 11293024, l2, l3)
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
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	Fn2406(m, c+8, p)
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
	e = Fn4878(m, d&-8+24)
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
func Fn2461(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, k, l, n, e, o, p, f, q, r, g, s, t, u, v int32
	var w, x, h, y, z, i, A, B, C, D, j int32
	_ = C
	d = *(*int32)(unsafe.Add(b, _consts[93]))
	m.StepsLeft = a - 1
	c = Fn2199(m, d)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
c:
	j = 0
e:
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = d
	m.StepsLeft = a - 1
	l = Fn2437(m, l0, c, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto b
	}
	e = 32
	m.StepsLeft = a - 1
	o = Fn2434(m, l0+e, c+e, d)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
	f = 40
	m.StepsLeft = a - 1
	q = Fn2434(m, l0+f, c+f, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	g = 12
	m.StepsLeft = a - 1
	s = Fn2430(m, l0+g, c+g, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+48)))
	*(*uint16)(unsafe.Add(b, uint32(c)+48)) = uint16(u)
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+50)))
	*(*uint8)(unsafe.Add(b, uint32(c)+50)) = uint8(v)
	m.StepsLeft = a - 1
	w = Fn2435(m, l0, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	h = 68
	m.StepsLeft = a - 1
	y = Fn2434(m, l0+h, c+h, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	i = 76
	m.StepsLeft = a - 1
	A = Fn2434(m, l0+i, c+i, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		j = c
		goto e
	}
b:
	m.StepsLeft = a - 1
	C = Fn2421(m, c)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2462(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, d, j, k, l, e, f, g, n, h, o, p, q, r, s int32
	var t int32
	var u int64
	i = m.G0
	c = i - 32
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn2450(m, c+16)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[94]))
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	if d != 0 {
		goto d
	}
	e = 8595730
e:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if d != 0 {
		goto f
	}
	f = 8595730
g:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	if d != 0 {
		goto h
	}
	g = 8595730
i:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = g
	n = *(*int32)(unsafe.Add(b, _consts[95]))
	m.StepsLeft = a - 1
	h = Fn519(m, n, 0, 8428855, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(h)+16))
	m.StepsLeft = a - 1
	Fn769(m, p, h, 8418510, 6, c+16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l0 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn4552(m, c+16)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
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
	Fn4906(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
d:
	e = 8575323
	goto e
f:
	f = d
	goto g
h:
	g = 8575217
	goto i
j:
	m.StepsLeft = a - 1
	Fn4552(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = s
	u = *(*int64)(unsafe.Add(b, uint32(c)+16))
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
	goto b
}
func Fn2464(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, r, h, i, j, c, d, s, t, e, k, u, v, l, n, w int32
	var x, y, o, p, z, A, f, B, q int32
	g = 0
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if r == 6 {
		goto c
	}
	c = 8595730
	d = g
d:
	m.StepsLeft = a - 1
	Fn2412(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = m.G0
	e = t - 32
	m.G0 = e
	k = l0 + 68
	u = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn2406(m, k, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = l
	if d != 0 {
		goto e
	}
	n = l
f:
	if n == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = base.B2i32(y == 63)
	m.StepsLeft = a - 1
	p = Fn2420(m, l0, 0, c+o, d-o, 20, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 11292988 {
		f = p
		goto b
	}
	m.StepsLeft = a - 1
	Fn2413(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = p
b:
	m.G0 = e + 32
	if f != 0 {
		goto h
	}
	q = 0
i:
	m.StepsLeft = a
	return q
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if i != 0 {
		goto j
	}
	j = 8595730
k:
	c = j
	d = i
	goto d
j:
	j = h + 16
	goto k
a:
	m.StepsLeft = a
	return 0
e:
	n = c
	goto f
g:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn2406(m, k, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = g
	goto b
h:
	m.StepsLeft = a - 1
	Fn2462(m, l2, 8471534)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = -1
	goto i
}
func Fn2465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, r, h, i, j, c, d, s, t, e, k, u, v, l, n, w int32
	var x, y, o, p, z, A, f, B, q int32
	g = 0
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if r == 6 {
		goto c
	}
	c = 8595730
	d = g
d:
	m.StepsLeft = a - 1
	Fn2412(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = m.G0
	e = t - 32
	m.G0 = e
	k = l0 + 76
	u = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn2406(m, k, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+80)) = l
	if d != 0 {
		goto e
	}
	n = l
f:
	if n == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = base.B2i32(y == 35)
	m.StepsLeft = a - 1
	p = Fn2420(m, l0, 0, c+o, d-o, 21, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e != 11292988 {
		f = p
		goto b
	}
	m.StepsLeft = a - 1
	Fn2413(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = p
b:
	m.G0 = e + 32
	if f != 0 {
		goto h
	}
	q = 0
i:
	m.StepsLeft = a
	return q
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if i != 0 {
		goto j
	}
	j = 8595730
k:
	c = j
	d = i
	goto d
j:
	j = h + 16
	goto k
a:
	m.StepsLeft = a
	return 0
e:
	n = c
	goto f
g:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	m.StepsLeft = a - 1
	Fn2406(m, k, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = g
	goto b
h:
	m.StepsLeft = a - 1
	Fn2462(m, l2, 8405274)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = -1
	goto i
}
func Fn2472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = 8595730
	i = 0
d:
	m.StepsLeft = a - 1
	Fn2412(m)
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
	n = Fn2420(m, l0, 0, k, l, 17, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != 11292988 {
		e = n
		goto b
	}
	m.StepsLeft = a - 1
	Fn2413(m)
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
	h = 8595730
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
	Fn2462(m, l2, 8468956)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = -1
	goto j
}
func Fn2477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, f, d, k, g, l, n, o, p, e, q, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 1 {
		goto c
	}
	m.StepsLeft = c - 1
	d = Fn4881(m, b, 1, 24)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if b != 0 {
		goto e
	}
f:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(l)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if q&64 != 0 {
		goto g
	}
	h = 262
h:
	i = h
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = i
	m.StepsLeft = c
	return 0
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	p = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[31])))
	e = p
	goto a
j:
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	e = n
	goto a
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j != 0 {
		goto j
	}
	i = 1
	goto i
d:
	m.StepsLeft = c
	return 0
e:
	base.MemoryCopy(m, g, f, b)
	goto f
g:
	h = 6
	goto h
}
func Fn2478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[31])))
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
	d = Fn4881(m, b, 1, 24)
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
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	e = n
	goto a
f:
	h = 6
	goto g
}
func Fn2508(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	l = Fn268(m, k, 4)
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
	Fn659(m)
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
	q = *(*int32)(unsafe.Add(a, _consts[96]))
	m.StepsLeft = b - 1
	r = Fn268(m, q, 3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = r
	goto b
d:
	e = *(*int32)(unsafe.Add(a, _consts[96]))
	t = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	w = Fn268(m, e, 2)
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
	u = Fn268(m, e, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
	goto b
}
func Fn2513(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, q, e, r, h, f, i, c, d, s, j, t, g, k int32
	var l, u int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p-4)))
	m.StepsLeft = b - 1
	e = Fn2139(m, q, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	k = -1
f:
	if k == -1 {
		goto g
	}
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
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
e:
	h = 1
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == 0 {
		g = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		g = h
		goto c
	}
	c = i - f
	m.StepsLeft = b - 1
	d = Fn4878(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(t)
	g = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	k = 0
	goto f
h:
	base.MemoryCopy(m, j, f, c)
	goto i
g:
	l = 0
	m.StepsLeft = b - 1
	Fn4376(m, l, 8502069, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2525(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, c, g, q, h, r, d, s, i, j, t, u, k, l, e int32
	var v, w, n, o, x int32
	f = 0
	p = m.G0
	c = p - 32
	m.G0 = c
	g = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != g {
		goto d
	}
	d = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch s - 1 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	}
	j = 1
	m.StepsLeft = a - 1
	t = Fn685(m, d, c+28, j)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto g
	}
	k = d
	l = 9
	e = j
h:
	m.StepsLeft = a - 1
	Fn661(m, l, e, 0, e, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
i:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = o
	m.StepsLeft = a - 1
	Fn2181(m, l0, l1, 4, c+8)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto i
c:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = n
	o = 4
	goto b
g:
	w = *(*int32)(unsafe.Add(b, uint32(c)+28))
	n = w
	goto c
d:
	h = 1
	m.StepsLeft = a - 1
	Fn660(m, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = f
		l = g
		e = f
		goto h
	}
a:
	m.StepsLeft = a
	return
e:
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	o = 1
	goto b
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = i
	n = i
	goto c
}
func Fn2553(m *base.Module, l0 int32, l1 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[32]))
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
	Fn659(m)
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
	Fn4264(m, d, c)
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
func Fn2565(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, d, p, q, c, e, r, g, h, i, j, k, f, l, s int32
	var t int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	c = d + 32
	e = q << 4
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = 6
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = i
	j = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if l&65280 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
f:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4264(m, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	g = 16
	c = c + g
	e = e - g
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
	goto e
}
func Fn2594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var h, b, c, d, g, f, i int32
	h = *(*int32)(unsafe.Add(e, uint32(l1)))
	b = h + l0 - 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	if uint32(b) < uint32(l0) {
		goto e
	}
	switch c - 9 {
	case 0:
		goto a
	case 1, 4:
		goto f
	case 2, 3:
		goto g
	default:
	}
	if c == 32 {
		goto a
	}
g:
	f = b + 1
b:
	i = 0
	*(*uint8)(unsafe.Add(e, uint32(f))) = uint8(i)
	*(*int32)(unsafe.Add(e, uint32(l1))) = f - l0
	m.StepsLeft = a
	return base.B2i32(c == 32) | base.B2i32(c == 9)
a:
	d = b - 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(l0) {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(d))))
	if base.B2i32(g != 32)&base.B2i32(g != 9) != 0 {
		goto c
	}
	d = d - 1
	goto h
e:
	if base.B2i32(c == 9)|base.B2i32(c == 32) != 0 {
		goto a
	}
	f = b + 1
	goto b
f:
	b = b - 1
	goto d
i:
	f = d + 1
	goto b
c:
	goto i
}
func Fn2603(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn6418(m, h, 8568975)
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
	f = Fn2599(m, e, c+16)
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
	Fn2965(m, l0, l, 8, 2, 1, 60, 8429189, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = -1
b:
	m.StepsLeft = a - 1
	u = Fn3038(m, e, 8595462, 6)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn3028(m, e, 3)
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
func Fn2679(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, s, j, t, d, u, v, k, l, w, n, o, p, q, x int32
	var e, y, c, f, g, z, A, r int32
	h = 0
	i = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != i {
		goto c
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 6 {
		goto d
	}
	k = 1
	m.StepsLeft = a - 1
	l = Fn678(m, d, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto b
	}
	n = d
	o = 9
	p = k
	q = 4
e:
	m.StepsLeft = a - 1
	Fn661(m, o, p, 0, q, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	y = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = -1
	f = e + 16
	g = y
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = c ^ -1
	m.StepsLeft = a
	return
c:
	j = 1
	m.StepsLeft = a - 1
	Fn660(m, j, j)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		n = h
		o = i
		p = h
		q = 0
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
	z = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	A = *(*int32)(unsafe.Add(b, uint32((z^c)&255<<2)+uint32(_consts[97])))
	r = 1
	c = A ^ int32(uint32(c)>>8)
	f = f + r
	g = g - r
	goto f
}
func Fn2687(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2688(m, l0, l1)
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
	Fn4380(m, 8389623, 0)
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
	Fn4380(m, 8517232, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = -2
	goto a
}
func Fn2747(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, k, j, 0, n, l)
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
	c = Fn2748(m, h)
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
	Fn660(m, f, f)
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
	Fn667(m, 1, 8398014, 0)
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
func Fn2751(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, f, d, 0, g, e)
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
	l = Fn2748(m, j)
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
	v = Fn2750(m, l, s)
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
	Fn660(m, h, h)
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
	Fn667(m, 1, 8398014, 0)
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
func Fn2752(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, f, d, 0, g, e)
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
	l = Fn2748(m, j)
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
	v = Fn2753(m, l, s)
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
	Fn660(m, h, h)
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
	Fn667(m, 1, 8398014, 0)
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
func Fn2755(m *base.Module, l0 int32) {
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
	Fn4535(m, d)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn697(m, c)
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
	Fn4535(m, e)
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
	Fn4832(m, s)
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
	Fn4275(m, d)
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
	Fn4275(m, e)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2772(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, u, N, v, O, f, P, w, x, Q, y, c, z, R, g, S int32
	var h, T, i, U, j, V, l, d, A, B, C, D, n, E, F, G int32
	var o, H, I, W, e, J, p, q, r, s, X, K, Y, t, Z, aa int32
	var L int32
	k = 0
	u = 1
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N != u {
		goto f
	}
	f = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if P != 6 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(f)))
	if y != 0 {
		c = y
		goto e
	}
	K = 0
h:
	Y = *(*int32)(unsafe.Add(b, _consts[98]))
	m.StepsLeft = a - 1
	t = m.T0[Y].(func(*base.Module, int32) int32)(m, K)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if t != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn661(m, p, r, 0, s, q)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	m.StepsLeft = a
	return
f:
	v = 1
	m.StepsLeft = a - 1
	Fn660(m, v, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		p = u
		q = k
		r = k
		s = k
		goto d
	}
c:
	m.StepsLeft = a
	return
e:
	z = 16
	R = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = c + z
	if g&3 == 0 {
		d = g
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if S == 0 {
		goto j
	}
	h = c + 17
	if h&3 == 0 {
		d = h
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if T == 0 {
		e = h
		goto b
	}
	i = c + 18
	if i&3 == 0 {
		d = i
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if U == 0 {
		e = i
		goto b
	}
	j = c + 19
	if j&3 == 0 {
		d = j
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if V == 0 {
		e = j
		goto b
	}
	l = c + 20
	if l&3 != 0 {
		e = l
		goto b
	}
	d = l
a:
	A = d - 5
	B = d - 4
k:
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
		goto k
	}
	G = D
	o = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	W = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if W != 0 {
		G = I
		o = o + H
		goto l
	}
	e = I
b:
	J = e - g
m:
	if R == J {
		K = c
		goto h
	}
	p = 9
	q = f
	r = 1
	s = z
	goto d
g:
	w = 1
	m.StepsLeft = a - 1
	x = Fn678(m, f, w)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if x != 0 {
		c = x
		goto e
	}
	p = 9
	q = f
	r = w
	s = 16
	goto d
j:
	J = 0
	goto m
i:
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	aa = *(*int32)(unsafe.Add(b, uint32(t)+4))
	if aa&64 != 0 {
		goto n
	}
	L = 262
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = L
	m.StepsLeft = a
	return
n:
	L = 6
	goto o
}
func Fn2774(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, e, s, f, g, t, u, c, v, w, x, y, h, i, j int32
	var k, l, n, o, z, p, A, B, C, q, D int32
	d = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != d {
		goto c
	}
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[2]))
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
	Fn661(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn2958(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn3037(m, p, 6, 0, 1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto k
	}
	q = 3
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	m.StepsLeft = a - 1
	Fn2961(m, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn660(m, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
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
	u = *(*int32)(unsafe.Add(b, _consts[99]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[100]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn667(m, 1, 8494299, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	q = 2
	goto l
}
func Fn2820(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn678(m, f, q)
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
	Fn661(m, t, u, 0, v, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	m.StepsLeft = b
	return
c:
	w = *(*int32)(unsafe.Add(a, _consts[101]))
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
	Q = Fn6410(m, e+16, c+16, A)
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
	S = *(*int32)(unsafe.Add(a, _consts[102]))
	if S != 0 {
		goto n
	}
a:
	m.StepsLeft = b
	return
g:
	o = 1
	m.StepsLeft = b - 1
	Fn660(m, o, o)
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
	K = Fn4391(m, c)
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
	T = Fn310(m, D, 16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	W = Fn4464(m, V, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2823(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn682(m, g, 2)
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
	i = Fn4354(m, f)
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
	Fn661(m, k, c, 0, c, l)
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
	Fn660(m, e, 2)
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
	Fn4357(m, f)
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
func Fn2833(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, C, ab, D, ac, g, ad, E, F, ae, G, c, H, af, h, ag int32
	var i, ah, j, ai, k, aj, p, e, I, J, K, L, q, N, O, P int32
	var r, Q, R, ak, f, S, s, t, u, v, al, d, w, T, am, an int32
	var x, y, ao, U, z, V, l, n, ap, W, aq, ar, X, A, Y, B int32
	var Z, aa int32
	_ = am
	o = 0
	C = 1
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ab != C {
		goto i
	}
	g = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ad != 6 {
		goto j
	}
	G = *(*int32)(unsafe.Add(b, uint32(g)))
	if G != 0 {
		c = G
		goto d
	}
	d = 0
k:
	w = *(*int32)(unsafe.Add(b, _consts[103]))
	if w == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if T == 0 {
		goto m
	}
	x = T
n:
	y = *(*int32)(unsafe.Add(b, uint32(w)+16))
	ao = *(*int32)(unsafe.Add(b, uint32(w)+12))
	U = *(*int32)(unsafe.Add(b, uint32(y+(ao|x)<<2)))
	if U == -1 {
		goto e
	}
	z = U + y
	V = *(*int32)(unsafe.Add(b, uint32(z)+20))
	if V == d {
		B = z
		goto f
	}
	l = z
	n = V
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l)+16))
	if base.B2i32(n == 0)|base.B2i32(ap != x) != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(b, uint32(n)+12))
	aq = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if W != aq {
		goto g
	}
	m.StepsLeft = a - 1
	ar = Fn6410(m, n+16, d+16, W)
	b = m.M
	a = m.StepsLeft
	if ar == 0 {
		B = l
		goto f
	}
g:
	X = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if X == -1 {
		goto e
	}
	A = X + y
	Y = *(*int32)(unsafe.Add(b, uint32(A)+20))
	if Y != d {
		l = A
		n = Y
		goto o
	}
	B = A
f:
	Z = B
p:
	if Z != 0 {
		goto q
	}
	aa = 2
r:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = aa
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn661(m, s, u, 0, v, t)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto h
	}
	m.StepsLeft = a
	return
i:
	D = 1
	m.StepsLeft = a - 1
	Fn660(m, D, D)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		s = C
		t = o
		u = o
		v = o
		goto c
	}
h:
	m.StepsLeft = a
	return
d:
	H = 16
	af = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = c + H
	if h&3 == 0 {
		e = h
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ag == 0 {
		goto s
	}
	i = c + 17
	if i&3 == 0 {
		e = i
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ah == 0 {
		f = i
		goto b
	}
	j = c + 18
	if j&3 == 0 {
		e = j
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ai == 0 {
		f = j
		goto b
	}
	k = c + 19
	if k&3 == 0 {
		e = k
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if aj == 0 {
		f = k
		goto b
	}
	p = c + 20
	if p&3 != 0 {
		f = p
		goto b
	}
	e = p
a:
	I = e - 5
	J = e - 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 4
	L = I + K
	q = J + K
	N = *(*int32)(unsafe.Add(b, uint32(q)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = q
		goto t
	}
	P = L
	r = q
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = 1
	R = P + Q
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ak != 0 {
		P = R
		r = r + Q
		goto u
	}
	f = R
b:
	S = f - h
v:
	if af == S {
		d = c
		goto k
	}
	s = 9
	t = g
	u = 1
	v = H
	goto c
j:
	E = 1
	m.StepsLeft = a - 1
	F = Fn678(m, g, E)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto h
	}
	if F != 0 {
		c = F
		goto d
	}
	s = 9
	t = g
	u = E
	v = 16
	goto c
s:
	S = 0
	goto v
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
m:
	m.StepsLeft = a - 1
	am = Fn4391(m, d)
	b = m.M
	a = m.StepsLeft
	an = *(*int32)(unsafe.Add(b, uint32(d)+8))
	x = an
	goto n
e:
	Z = 0
	goto p
q:
	aa = 3
	goto r
}
func Fn2877(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn698(m, j, 8462995, a)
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
	p = Fn2874(m, n, g, o)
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
	Fn6185(m, 8462653, 8, 8441360, 0)
	b = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 2
	goto g
}
func Fn2891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u int32
	m.StepsLeft = a - 1
	d = Fn4411(m)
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
	Fn714(m, l1, 8488034, 4, c)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn710(m, l1, 8484359, 4, i&15)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn710(m, l1, 8423525, 5, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn710(m, l1, 8464483, 5, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	Fn710(m, l1, 8476217, 10, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn710(m, l1, 8476194, 11, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn710(m, l1, 8506851, 11, t)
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
func Fn2908(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, z, c, d, A, p, g, B, q, r, h, e, i, f, j, s int32
	var C, D, k, t, u, v, l, n, E, F, G, w, x, y, H, I int32
	var J, K int32
	_ = J
	o = 0
	z = *(*int32)(unsafe.Add(b, _consts[104]))
	c = z
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		m.StepsLeft = a
		return
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)))
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if uint32(A) <= uint32(l1) {
		c = d
		goto a
	}
	p = c + 8
	g = *(*int32)(unsafe.Add(b, uint32(p)))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g+l1))))
	if base.B2i32(B != 58)&base.B2i32(base.B2i32(l2 != o)&base.B2i32(uint32(l2) < uint32(l1)) == o) != 0 {
		c = d
		goto a
	}
	if l1 == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if q != 0 {
		goto e
	}
	v = l0
f:
	l = v
	n = 0
b:
	m.StepsLeft = a - 1
	E = Fn6328(m, n)
	b = m.M
	a = m.StepsLeft
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	G = Fn6328(m, F)
	b = m.M
	a = m.StepsLeft
	w = E - G
g:
	if w != 0 {
		c = d
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if x != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, _consts[104])) = d
i:
	y = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, _consts[105])) = y
k:
	m.StepsLeft = a - 1
	Fn389(m, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	J = 11295136
	K = *(*int32)(unsafe.Add(b, _consts[106]))
	*(*int32)(unsafe.Add(b, _consts[106])) = K - 1
	c = d
	goto a
d:
	w = 0
	goto g
e:
	r = 1
	h = g + r
	e = l0
	i = l1 - r
	f = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	s = 0
	if base.B2i32(j == s)|base.B2i32(i == s) != 0 {
		l = e
		n = f
		goto b
	}
	if f != j {
		goto m
	}
n:
	k = 1
	t = e + k
	u = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if u != 0 {
		h = h + k
		e = t
		i = i - k
		f = u
		goto l
	}
	v = t
	goto f
m:
	m.StepsLeft = a - 1
	C = Fn6328(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	D = Fn6328(m, j)
	b = m.M
	a = m.StepsLeft
	if C != D {
		l = e
		n = f
		goto b
	}
	goto n
h:
	*(*int32)(unsafe.Add(b, uint32(x))) = d
	goto i
j:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = y
	goto k
c:
	m.StepsLeft = a
	return
}
func Fn2943(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = Fn857(m, l0, 0, d+12, 8)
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
	u = Fn2938(m, l0)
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
	*(*int32)(unsafe.Add(b, _consts[78])) = 8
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
	*(*int32)(unsafe.Add(b, _consts[78])) = n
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
	*(*int32)(unsafe.Add(b, _consts[78])) = p
	q = -1
	goto g
n:
	p = 28
	goto o
}
func Fn2986(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, e, s, f, g, t, u, c, v, w, x, y, h, i, j int32
	var k, l, n, o, z, p, A, B, C, q, D int32
	d = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != d {
		goto c
	}
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[2]))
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
	Fn661(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn2958(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn3036(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto k
	}
	q = 2
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	m.StepsLeft = a - 1
	Fn2961(m, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn660(m, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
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
	u = *(*int32)(unsafe.Add(b, _consts[99]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[100]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn667(m, 1, 8494299, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	q = 3
	goto l
}
func Fn2991(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, e, s, f, g, t, u, c, v, w, x, y, h, i, j int32
	var k, l, n, o, z, p, A, B, C, D, q int32
	d = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != d {
		goto c
	}
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[2]))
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
	Fn661(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn2958(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn3045(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2961(m, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if B != 0 {
		goto k
	}
	q = 3
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = q
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn660(m, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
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
	u = *(*int32)(unsafe.Add(b, _consts[99]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[100]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn667(m, 1, 8494299, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	q = 2
	goto l
}
func Fn2999(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, e, r, f, g, s, t, c, u, v, w, x, h, i, j int32
	var k, l, n, o, y, p, z, A, B, C int32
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
	h = *(*int32)(unsafe.Add(b, _consts[2]))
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
	Fn661(m, l, o, 0, k, n)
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
	Fn2958(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn3052(m, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2961(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = A
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn660(m, e, e)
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
	t = *(*int32)(unsafe.Add(b, _consts[99]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[100]))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == w {
		goto b
	}
	m.StepsLeft = a - 1
	Fn667(m, 1, 8494299, 0)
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
func Fn3006(m *base.Module, l0 int32, l1 int32) {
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
	h = *(*int32)(unsafe.Add(b, _consts[2]))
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
	Fn661(m, l, o, 0, k, n)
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
	Fn2958(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3005(m, p, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn2961(m, p)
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
	Fn660(m, e, e)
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
	t = *(*int32)(unsafe.Add(b, _consts[99]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[100]))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if v == w {
		goto b
	}
	m.StepsLeft = a - 1
	Fn667(m, 1, 8494299, 0)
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
func Fn3042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var bF, aP, bG, bH, c, d, C, D, bI, aQ, E, an, F, bJ, aR, G int32
	var ao, H, bK, ap, I, aq, J, bL, aS, aT, e, f, w, bM, K, ar int32
	var bN, aU, aV, aW, aX, as, aY, at, n, o, L, aZ, bO, a0, a1, x int32
	var y, bP, a2, N, au, O, bQ, a3, P, av, Q, bR, aw, R, ax, S int32
	var bS, a4, a5, g, h, z, bT, T, ay, bU, a6, a7, a8, a9, az, ba int32
	var aA, p, q, U, bb, bV, bc, bd, r, be, V, bW, bf, W, aB, X int32
	var bX, bg, Y, aC, Z, bY, aD, aa, aE, ab, bZ, bh, bi, i, j, A int32
	var b0, ac, aF, b1, bj, bk, bl, bm, aG, bn, aH, s, t, ad, bo, b2 int32
	var bp, bq, br, ae, b3, bs, af, aI, ag, b4, bt, ah, aJ, ai, b5, aK int32
	var aj, aL, ak, b6, bu, bv, k, l, B, b7, al, aM, b8, bw, bx, by int32
	var bz, aN, bA, aO, u, v, am, bB, b9, bC, bD, bE int32
	if l1 == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	c = bH
	d = l1 + 16
n:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if C&4 != 0 {
		goto o
	}
	if C&8 != 0 {
		goto p
	}
	ae = 0
	if base.B2i32(d&3 == ae)|base.B2i32(c == ae) == ae {
		goto q
	}
	k = d
	l = c
	B = base.B2i32(c != ae)
e:
	if B == 0 {
		goto i
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(10 == b7)|base.B2i32(uint32(l) < 4) == 0 {
		goto r
	}
	bA = k
	aO = l
s:
	if aO == 0 {
		goto i
	}
	u = bA
	v = aO
a:
	am = u
	bB = v
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if 10 == b9 {
		goto u
	}
	bC = 1
	bD = bB - bC
	if bD != 0 {
		am = am + bC
		bB = bD
		goto t
	}
i:
	bE = 0
v:
	m.StepsLeft = a
	return bE
m:
	bF = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	bG = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	c = bF - aP
	d = bG + aP
	goto n
o:
	D = 0
	if base.B2i32(d&3 == D)|base.B2i32(c == D) == D {
		goto w
	}
	e = d
	f = c
	w = base.B2i32(c != D)
f:
	if w == 0 {
		goto j
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(13 == bM)|base.B2i32(uint32(f) < 4) == 0 {
		goto x
	}
	aY = e
	at = f
y:
	if at == 0 {
		goto j
	}
	n = aY
	o = at
b:
	L = n
	aZ = o
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if 13 == bO {
		goto A
	}
	a0 = 1
	a1 = aZ - a0
	if a1 != 0 {
		L = L + a0
		aZ = a1
		goto z
	}
j:
	x = 0
B:
	y = 0
	if base.B2i32(d&3 == y)|base.B2i32(c == y) == y {
		goto C
	}
	g = d
	h = c
	z = base.B2i32(c != y)
g:
	if z == 0 {
		goto k
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(10 == bT)|base.B2i32(uint32(h) < 4) == 0 {
		goto D
	}
	ba = g
	aA = h
E:
	if aA == 0 {
		goto k
	}
	p = ba
	q = aA
c:
	U = p
	bb = q
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if 10 == bV {
		goto G
	}
	bc = 1
	bd = bb - bc
	if bd != 0 {
		U = U + bc
		bb = bd
		goto F
	}
k:
	r = 0
H:
	if base.B2i32(x == y)|base.B2i32(r == x+1) == 0 {
		goto I
	}
	if r == 0 {
		m.StepsLeft = a
		return 0
	}
J:
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = C & -5
	m.StepsLeft = a
	return r
w:
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bI == 13 {
		goto K
	}
	aQ = 1
	E = c - aQ
	an = 0
	F = d + aQ
	if base.B2i32(F&3 == an)|base.B2i32(E == an) != 0 {
		e = F
		f = E
		w = base.B2i32(E != an)
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bJ == 13 {
		n = F
		o = E
		goto b
	}
	aR = 2
	G = c - aR
	ao = 0
	H = d + aR
	if base.B2i32(H&3 == ao)|base.B2i32(G == ao) != 0 {
		e = H
		f = G
		w = base.B2i32(G != ao)
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bK == 13 {
		n = H
		o = G
		goto b
	}
	ap = 3
	I = c - ap
	aq = 0
	J = d + ap
	if base.B2i32(J&ap == aq)|base.B2i32(I == aq) != 0 {
		e = J
		f = I
		w = base.B2i32(I != aq)
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bL == 13 {
		n = J
		o = I
		goto b
	}
	aS = 4
	aT = c - aS
	e = d + aS
	f = aT
	w = base.B2i32(aT != 0)
	goto f
K:
	n = d
	o = c
	goto b
x:
	K = e
	ar = f
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bN = *(*int32)(unsafe.Add(b, uint32(K)))
	aU = bN ^ 218959117
	aV = -2139062144
	if (16843008-aU|aU)&aV != aV {
		n = K
		o = ar
		goto b
	}
	aW = 4
	aX = K + aW
	as = ar - aW
	if 3 < uint32(as) {
		K = aX
		ar = as
		goto L
	}
	aY = aX
	at = as
	goto y
A:
	x = L
	goto B
C:
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bP == 10 {
		goto M
	}
	a2 = 1
	N = c - a2
	au = 0
	O = d + a2
	if base.B2i32(O&3 == au)|base.B2i32(N == au) != 0 {
		g = O
		h = N
		z = base.B2i32(N != au)
		goto g
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bQ == 10 {
		p = O
		q = N
		goto c
	}
	a3 = 2
	P = c - a3
	av = 0
	Q = d + a3
	if base.B2i32(Q&3 == av)|base.B2i32(P == av) != 0 {
		g = Q
		h = P
		z = base.B2i32(P != av)
		goto g
	}
	bR = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bR == 10 {
		p = Q
		q = P
		goto c
	}
	aw = 3
	R = c - aw
	ax = 0
	S = d + aw
	if base.B2i32(S&aw == ax)|base.B2i32(R == ax) != 0 {
		g = S
		h = R
		z = base.B2i32(R != ax)
		goto g
	}
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bS == 10 {
		p = S
		q = R
		goto c
	}
	a4 = 4
	a5 = c - a4
	g = d + a4
	h = a5
	z = base.B2i32(a5 != 0)
	goto g
M:
	p = d
	q = c
	goto c
D:
	T = g
	ay = h
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = *(*int32)(unsafe.Add(b, uint32(T)))
	a6 = bU ^ 168430090
	a7 = -2139062144
	if (16843008-a6|a6)&a7 != a7 {
		p = T
		q = ay
		goto c
	}
	a8 = 4
	a9 = T + a8
	az = ay - a8
	if 3 < uint32(az) {
		T = a9
		ay = az
		goto N
	}
	ba = a9
	aA = az
	goto E
G:
	r = U
	goto H
I:
	if uint32(r) < uint32(x) {
		goto O
	}
	be = 0
P:
	if be != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = C&-13 | 8
	m.StepsLeft = a
	return x
O:
	be = r
	goto P
p:
	V = 0
	if base.B2i32(d&3 == V)|base.B2i32(c == V) == V {
		goto Q
	}
	i = d
	j = c
	A = base.B2i32(c != V)
h:
	if A == 0 {
		goto l
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(13 == b0)|base.B2i32(uint32(j) < 4) == 0 {
		goto R
	}
	bn = i
	aH = j
S:
	if aH == 0 {
		goto l
	}
	s = bn
	t = aH
d:
	ad = s
	bo = t
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(ad))))
	if 13 == b2 {
		goto U
	}
	bp = 1
	bq = bo - bp
	if bq != 0 {
		ad = ad + bp
		bo = bq
		goto T
	}
l:
	br = 0
V:
	m.StepsLeft = a
	return br
Q:
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bW == 13 {
		goto W
	}
	bf = 1
	W = c - bf
	aB = 0
	X = d + bf
	if base.B2i32(X&3 == aB)|base.B2i32(W == aB) != 0 {
		i = X
		j = W
		A = base.B2i32(W != aB)
		goto h
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if bX == 13 {
		s = X
		t = W
		goto d
	}
	bg = 2
	Y = c - bg
	aC = 0
	Z = d + bg
	if base.B2i32(Z&3 == aC)|base.B2i32(Y == aC) != 0 {
		i = Z
		j = Y
		A = base.B2i32(Y != aC)
		goto h
	}
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bY == 13 {
		s = Z
		t = Y
		goto d
	}
	aD = 3
	aa = c - aD
	aE = 0
	ab = d + aD
	if base.B2i32(ab&aD == aE)|base.B2i32(aa == aE) != 0 {
		i = ab
		j = aa
		A = base.B2i32(aa != aE)
		goto h
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if bZ == 13 {
		s = ab
		t = aa
		goto d
	}
	bh = 4
	bi = c - bh
	i = d + bh
	j = bi
	A = base.B2i32(bi != 0)
	goto h
W:
	s = d
	t = c
	goto d
R:
	ac = i
	aF = j
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(ac)))
	bj = b1 ^ 218959117
	bk = -2139062144
	if (16843008-bj|bj)&bk != bk {
		s = ac
		t = aF
		goto d
	}
	bl = 4
	bm = ac + bl
	aG = aF - bl
	if 3 < uint32(aG) {
		ac = bm
		aF = aG
		goto X
	}
	bn = bm
	aH = aG
	goto S
U:
	br = ad
	goto V
q:
	b3 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if b3 == 10 {
		goto Y
	}
	bs = 1
	af = c - bs
	aI = 0
	ag = d + bs
	if base.B2i32(ag&3 == aI)|base.B2i32(af == aI) != 0 {
		k = ag
		l = af
		B = base.B2i32(af != aI)
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if b4 == 10 {
		u = ag
		v = af
		goto a
	}
	bt = 2
	ah = c - bt
	aJ = 0
	ai = d + bt
	if base.B2i32(ai&3 == aJ)|base.B2i32(ah == aJ) != 0 {
		k = ai
		l = ah
		B = base.B2i32(ah != aJ)
		goto e
	}
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if b5 == 10 {
		u = ai
		v = ah
		goto a
	}
	aK = 3
	aj = c - aK
	aL = 0
	ak = d + aK
	if base.B2i32(ak&aK == aL)|base.B2i32(aj == aL) != 0 {
		k = ak
		l = aj
		B = base.B2i32(aj != aL)
		goto e
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if b6 == 10 {
		u = ak
		v = aj
		goto a
	}
	bu = 4
	bv = c - bu
	k = d + bu
	l = bv
	B = base.B2i32(bv != 0)
	goto e
Y:
	u = d
	v = c
	goto a
r:
	al = k
	aM = l
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(al)))
	bw = b8 ^ 168430090
	bx = -2139062144
	if (16843008-bw|bw)&bx != bx {
		u = al
		v = aM
		goto a
	}
	by = 4
	bz = al + by
	aN = aM - by
	if 3 < uint32(aN) {
		al = bz
		aM = aN
		goto Z
	}
	bA = bz
	aO = aN
	goto s
u:
	bE = am
	goto v
}
func Fn3050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, f, l, e, g, c, h, n, o, p, q, r, s, t, i int32
	var j, u int32
	_ = l
	k = m.G0
	d = k - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	l = base.B2i32(l5 == 1)
	if l5 == 1 {
		goto b
	}
	e = 4096
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = f | e
	if l5 == 1 {
		goto d
	}
	g = 36
e:
	c = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto g
	}
	i = 0
h:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = (f^j)&e ^ j
	m.G0 = d + 16
	m.StepsLeft = a
	return i
b:
	e = 2048
	goto c
d:
	g = 32
	goto e
a:
	u = *(*int32)(unsafe.Add(b, uint32(c)+24))
	c = u
	goto f
g:
	h = *(*int32)(unsafe.Add(b, uint32(c+g)))
	if base.B2i32(h != 2)&base.B2i32(l2&base.B2i32(h == 1) == 0) != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	o = *(*int32)(unsafe.Add(b, uint32(n)+4))
	m.StepsLeft = a - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, l4)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto i
	}
	if p != -1 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	s = *(*int32)(unsafe.Add(b, uint32(r)+12))
	*(*int32)(unsafe.Add(b, uint32(d))) = s
	m.StepsLeft = a - 1
	Fn6185(m, 0, 2, 8509574, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		i = -1
		goto h
	}
i:
	m.StepsLeft = a
	return 0
}
func Fn3073(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, k, am, an, ao, ap, aq, C, D, E, F, o, G, H, I, p int32
	var J, K, ar, q, l, L, d, c, i, N, as, at, au, av, aw, ax int32
	var ay, az, e, O, f, aA, P, r, aB, Q, s, aC, R, t, aD, S int32
	var u, aE, T, v, aF, U, V, aG, w, W, aH, X, Y, n, aI, x int32
	var aJ, aK, g, j, aL, aM, aN, aO, aP, h, aQ, Z, aR, aS, aT, aU int32
	var y, aa, aV, aW, aX, ab, ac, ad, ae, z, af, ag, ah, A, ai, aj int32
	var aY, ak, al, aZ int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = 8462421
	am = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if am == 0 {
		goto m
	}
	an = 8462422
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if ao == 0 {
		q = an
		goto b
	}
	ap = 8462423
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aq == 0 {
		q = ap
		goto b
	}
	C = 8462419
	D = 8462420
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 4
	F = C + E
	o = D + E
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = o
		goto n
	}
	I = F
	p = o
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 1
	K = I + J
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ar != 0 {
		I = K
		p = p + J
		goto o
	}
	q = K
b:
	l = q - k
p:
	L = 0
	d = 5381
	c = L
	i = L
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = l + i
	if 8 <= uint32(N) {
		goto r
	}
	f = k - i
	switch N - 1 {
	case 0:
		goto s
	case 1:
		T = d
		v = f
		goto c
	case 2:
		goto t
	case 3:
		R = d
		t = f
		goto d
	case 4:
		goto u
	case 5:
		P = d
		r = f
		goto e
	case 6:
		goto v
	default:
		w = d
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	X = W + (aH|w)<<2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == -1 {
		goto y
	}
	n = Y + W
	aI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aI != w|-2147483648 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aJ != l {
		goto a
	}
	m.StepsLeft = b - 1
	aK = Fn6410(m, x+16, k, l)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		g = n
		goto f
	}
a:
	X = n + 12
	goto x
m:
	l = 0
	goto p
z:
	if g != 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
r:
	as = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))))
	at = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))))
	au = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))))
	av = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))))
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))))
	az = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))))
	e = 33
	O = 8
	d = as + (at+(au+(av+(aw+(ax+(ay+(az+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + O
	i = i - O
	goto q
g:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	w = aG + U*33
	goto w
c:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	U = aF + T*33
	V = v + 1
	goto g
h:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	T = aE + S*33
	v = u + 1
	goto c
d:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	S = aD + R*33
	u = t + 1
	goto h
i:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	R = aC + Q*33
	t = s + 1
	goto d
e:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	Q = aB + P*33
	s = r + 1
	goto i
v:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))))
	P = aA + d*33
	r = k - i + 1
	goto e
s:
	U = d
	V = f
	goto g
t:
	S = d
	u = f
	goto h
u:
	Q = d
	s = f
	goto i
f:
	goto z
y:
	g = 0
	goto f
A:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aL) < 2 {
		goto j
	}
	m.StepsLeft = b - 1
	aM = Fn4438(m, j)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aO&64 != 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aP - 1
j:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aQ) < 2 {
		goto C
	}
	m.StepsLeft = b - 1
	Z = Fn4438(m, h)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aS&64 != 0 {
		y = Z
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aT - 1
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	y = aU
l:
	aa = 8487186
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if aV == 0 {
		goto D
	}
	aW = 8487187
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if aX == 0 {
		ak = aW
		goto E
	}
	ab = 8487183
	ac = 8487184
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 4
	ae = ab + ad
	z = ac + ad
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = -2139062144
	if (16843008-af|af)&ag == ag {
		ab = ae
		ac = z
		goto F
	}
	ah = ae
	A = z
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = ah + ai
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aY != 0 {
		ah = aj
		A = A + ai
		goto G
	}
	ak = aj
E:
	al = ak - aa
H:
	m.StepsLeft = b - 1
	Fn4466(m, y, aa, al)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ == 0 {
		goto B
	}
k:
	m.StepsLeft = b
	return
C:
	y = h
	goto l
D:
	al = 0
	goto H
}
func Fn3123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, v, i, j, w, L, k, N, x, l, n, y, O, g, P, z int32
	var Q, R, S, c, o, T, U, p, V, W, X, q, r, Y, A, B int32
	var C, s, D, Z, aa, ab, d, t, E, ac, F, ad, ae, af, h, G int32
	var H, ag, I, ah, J, e, K, ai, aj, f int32
	u = l1 & 15
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch u - 1 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	}
n:
	m.StepsLeft = a - 1
	K = Fn3116(m, l0, 0, l1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if K != 0 {
		f = K
		goto b
	}
	m.StepsLeft = a - 1
	Fn3125(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = 0
b:
	m.StepsLeft = a
	return f
m:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(b, _consts[18]))
	C = *(*int32)(unsafe.Add(b, uint32(B)+260))
	s = *(*int32)(unsafe.Add(b, uint32(C)+12))
	if A == s {
		goto o
	}
	d = A
	t = B
p:
	E = *(*int32)(unsafe.Add(b, uint32(t)+264))
	ac = *(*int32)(unsafe.Add(b, uint32(E)+12))
	if ac == d {
		goto q
	}
	h = d
	G = t
r:
	H = *(*int32)(unsafe.Add(b, uint32(G)+84))
	ag = *(*int32)(unsafe.Add(b, uint32(H)+12))
	if ag != h {
		goto s
	}
	I = 16
	m.StepsLeft = a - 1
	ah = Fn4599(m, l0+I, h, H+I, h)
	b = m.M
	a = m.StepsLeft
	if ah != 0 {
		goto t
	}
	J = 3
u:
	e = J
c:
	if e != 0 {
		u = e
		goto i
	}
	goto n
l:
	S = *(*int32)(unsafe.Add(b, _consts[8]))
	c = S
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+16))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(c)+24)))
	if T == 8 {
		goto w
	}
	if o != 0 {
		q = o
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if p != 0 {
		goto x
	}
y:
	X = *(*int32)(unsafe.Add(b, uint32(c)+32))
	c = X
	goto v
k:
	x = 11299408
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(x)))
	if l == 0 {
		goto A
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if n != 0 {
		goto B
	}
C:
	x = l + 32
	goto z
j:
	v = 11299408
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(v)))
	if i == 0 {
		goto E
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if j != 0 {
		goto F
	}
G:
	v = i + 32
	goto D
H:
	if k != 0 {
		f = k
		goto b
	}
	m.StepsLeft = a - 1
	Fn3124(m, l1, 8477004, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	goto H
E:
	k = 0
	goto f
F:
	w = *(*int32)(unsafe.Add(b, uint32(j)+12))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if w|base.B2i32(L != 1) != 0 {
		k = w
		goto f
	}
	goto G
a:
	m.StepsLeft = a
	return 0
I:
	if g == 0 {
		goto J
	}
	z = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if z != 0 {
		f = z
		goto b
	}
	m.StepsLeft = a - 1
	Fn3124(m, l1, 8404554, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a
	return R
g:
	goto I
A:
	g = 0
	goto g
B:
	y = *(*int32)(unsafe.Add(b, uint32(n)+12))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if y|base.B2i32(O != 1) != 0 {
		g = y
		goto g
	}
	goto C
J:
	m.StepsLeft = a - 1
	Fn3124(m, l1, 8476804, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	if r != 0 {
		f = r
		goto b
	}
	m.StepsLeft = a - 1
	Fn3124(m, l1, 8477156, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	r = 0
	goto h
K:
	r = q
	goto h
d:
	goto K
w:
	U = *(*int32)(unsafe.Add(b, uint32(o)+16))
	q = U
	goto d
x:
	V = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if V != 1 {
		goto e
	}
	W = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if W != 0 {
		q = 0
		goto d
	}
	goto y
o:
	D = 16
	m.StepsLeft = a - 1
	Z = Fn4599(m, l0+D, s, C+D, s)
	b = m.M
	a = m.StepsLeft
	if Z != 0 {
		aa = *(*int32)(unsafe.Add(b, _consts[18]))
		ab = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		d = ab
		t = aa
		goto p
	}
	e = 1
	goto c
q:
	F = 16
	m.StepsLeft = a - 1
	ad = Fn4599(m, l0+F, d, E+F, d)
	b = m.M
	a = m.StepsLeft
	if ad != 0 {
		ae = *(*int32)(unsafe.Add(b, _consts[18]))
		af = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		h = af
		G = ae
		goto r
	}
	e = 2
	goto c
s:
	e = 0
	goto c
t:
	J = 0
	goto u
}
func Fn3132(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn3100(m, l0)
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
	h = 8595730
e:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if e != 0 {
		goto f
	}
	i = 8595730
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if e != 0 {
		goto h
	}
	j = 8595730
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	m.StepsLeft = b - 1
	Fn4376(m, 0, 8495179, c)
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
	Fn4832(m, d)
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
	h = 8575217
	goto e
f:
	i = e
	goto g
h:
	j = 8576445
	goto i
j:
	m.StepsLeft = b - 1
	Fn6435(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3142(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, i, r, d, f, s, t, g, u, v, w, h, j, e, k int32
	var l, n, x, y, z, o, A, p, B int32
	q = m.G0
	c = q - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[30]))
	if i == 0 {
		goto d
	}
	e = i
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&4096 == 0 {
		goto f
	}
	n = 8570008
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto h
	}
	o = 11297248
i:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = A
	if e != 0 {
		goto j
	}
	p = 8485077
k:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn4376(m, 0, 8526261, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto l
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	d = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if s == 8 {
		goto n
	}
	if f != 0 {
		h = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d = w
	goto m
c:
	e = j
	goto e
b:
	j = 0
	goto c
q:
	j = h
	goto c
a:
	goto q
n:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = t
	goto a
o:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u != 1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if v != 0 {
		h = 0
		goto a
	}
	goto p
f:
	if k&128 != 0 {
		goto r
	}
	l = 8570021
s:
	n = l
	goto g
r:
	l = 8391997
	goto s
h:
	o = e + 4
	goto i
j:
	p = 8581534
	goto k
l:
	m.StepsLeft = b
	return
}
func Fn3145(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, p, g, h, q, i, f, r, s, t, u, j, e int32
	var v, w, x, y, z, A, B, k, C, l, D int32
	var E int64
	_ = y
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if o != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	m.StepsLeft = b - 1
	d = Fn4667(m, c+16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 10 {
		goto e
	}
	i = l1
	f = g
f:
	switch f {
	case 0:
		j = 8463491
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
	u = Fn656(m, f)
	a = m.M
	b = m.StepsLeft
	e = u
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	y = Fn4669(m, x, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	m.StepsLeft = b - 1
	Fn4378(m, 8531037, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	if k&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4832(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	i = h + 8
	f = q
	goto f
d:
	e = j
	goto c
h:
	j = 8477641
	goto d
g:
	e = 8481743
	goto c
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = t + 16
	goto c
j:
	m.StepsLeft = b - 1
	Fn6435(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn3147(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn3123(m, e, 388)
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
	z = *(*int32)(unsafe.Add(b, _consts[117]))
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(int32(uint32(l-1)>>2)) < uint32(z) {
		goto j
	}
k:
	m.StepsLeft = a - 1
	o = Fn3116(m, e, 0, 128)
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
	A = *(*int32)(unsafe.Add(b, _consts[4]))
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
func Fn3165(m *base.Module, l0 int32, l1 int32) {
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
	g = 8595730
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(h)+4))
		i = 8560667
		j = s + 16
	} else {
		i = g
		j = g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		k = 8575217
	} else {
		k = 8595730
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	if d != 0 {
		l = d
	} else {
		l = 8595730
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l
	if d != 0 {
		n = 8576445
	} else {
		n = 8595730
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	m.StepsLeft = c - 1
	Fn4370(m, 2, 8457840, b)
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
func Fn3188(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, d, i, g, j, k, h, c, q, l, f, n, o, r int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = (p + 7) & -8
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e) <= uint32(i-g) {
		goto a
	}
	j = e + 16
	k = i - d
	if uint32(k) < uint32(j) {
		goto b
	}
	h = k
c:
	m.StepsLeft = b - 1
	c = Fn4878(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[13])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + h
	l = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = l + e
	f = l
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = g + e
	f = g
	goto e
b:
	h = j
	goto c
d:
	m.StepsLeft = b
	return
f:
	base.MemoryFill(m, f, int32(0), n)
	goto g
h:
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(r+o))) = f
	m.StepsLeft = b
	return
}
func Fn3190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, g, h, d, e, i, q, j, k, r, s, t, l int32
	var f, u, v, w int32
	var x int64
	_ = r
	n = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	c = Fn3131(m, (n+(l2<<4-l0))&-16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.MemoryCopy(m, c, l0, int32(48))
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p | 262144
	if l1 != 0 {
		goto c
	}
d:
	r = 11299400
	s = *(*int32)(unsafe.Add(a, _consts[119]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = l0
	l = *(*int32)(unsafe.Add(a, _consts[119]))
	f = *(*int32)(unsafe.Add(a, uint32(l)+8))
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == f+16 {
		goto e
	}
b:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	g = 48
	h = l1
	d = c + g
	e = l0 + g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int64)(unsafe.Add(a, uint32(e)))
	i = 8
	q = *(*int32)(unsafe.Add(a, uint32(e+i)))
	*(*int32)(unsafe.Add(a, uint32(d+i))) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	j = 16
	k = h - 1
	if k != 0 {
		h = k
		d = d + j
		e = e + j
		goto f
	}
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	m.StepsLeft = b - 1
	Fn4832(m, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4576(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4551(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4551(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3170(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 11299088
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3169(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11299088
	goto g
}
func Fn3209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4580(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4551(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4551(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3170(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 11299088
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3169(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11299088
	goto g
}
func Fn3214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4581(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4551(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4551(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3170(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 11299088
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3169(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11299088
	goto g
}
func Fn3227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4587(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4551(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4551(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3170(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 11299088
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3169(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11299088
	goto g
}
func Fn3233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4596(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4551(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4551(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3170(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 11299088
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3169(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11299088
	goto g
}
func Fn3238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4597(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4551(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4551(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3170(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 11299088
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3169(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11299088
	goto g
}
func Fn3251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4593(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4551(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4551(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3170(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 11299088
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3169(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11299088
	goto g
}
func Fn3255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4594(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4551(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4551(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3170(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 11299088
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3169(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11299088
	goto g
}
func Fn3259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, l, d, n, o, p, q, r, e, s, f, t, u int32
	var v, w, g, x, h, y, z, A int32
	_ = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == 0 {
		goto d
	}
	c = l2
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k == 0 {
		goto f
	}
	d = l3
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	o = Fn4595(m, l0+n, c, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if q&6 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4551(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if v&6 == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	h = x - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4551(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
d:
	m.StepsLeft = b - 1
	Fn3170(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		c = 11299088
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn3169(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 11299088
	goto g
}
func Fn3457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, f, k, l, n, d, o, p, q, r, s, g, t, e int32
	var u, c, v int32
	var w int64
	m.StepsLeft = b - 1
	Fn4370(m, 8, 8495340, 0)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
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
	return 11299088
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
	r = Fn3179(m, l0, l1, 2, int32(uint32(q)>>31), l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return r
}
func Fn3465(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3170(m, l0)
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
func Fn3466(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, g, q, r, d, s, t, h, u, v, e, w, i int32
	var x, j, y, z, A, f, B, k, C, l, D, E, F int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 12 {
		goto d
	}
	g = c
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 12 {
		goto f
	}
	h = d
g:
	m.StepsLeft = b - 1
	Fn3467(m, g, q, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if w == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4551(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if B == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4551(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F + 56
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	g = p
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	h = t
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3473(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3470(m, f, i, d, l1, l0)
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
	Fn4551(m, x)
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
	Fn3176(m, g, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = 11299088
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto h
}
func Fn3477(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3478(m, l0+16, l0+k, f, l1, l0)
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
	Fn4551(m, t)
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
	Fn4551(m, y)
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
func Fn3484(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3470(m, l0+k, l0+l, f, l1, l0)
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
	Fn4551(m, u)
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
	Fn4551(m, z)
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
func Fn3493(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn3492(m, l0, l1)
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
func Fn3495(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, i, n, f, j, o, p, d, q, e, r, g, s, t, h int32
	var k, u, v int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + l
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	j = f + 8
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o == 0 {
		d = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn4258(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = j
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + t
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if k&65280 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v + 28
a:
	m.StepsLeft = b - 1
	Fn4623(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = d
	goto e
d:
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3170(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3499(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn3498(m, l0, l1)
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
func Fn3501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, i, n, f, j, o, p, d, q, e, r, g, s, t, h int32
	var k, u, v int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + l
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	j = f + 8
	o = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if o == 0 {
		d = j
		goto a
	}
	m.StepsLeft = b - 1
	Fn4258(m, f, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = j
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + t
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if k&65280 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v + 28
a:
	m.StepsLeft = b - 1
	Fn4625(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = d
	goto e
d:
	if i != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3170(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3538(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, e, o, p, q, g, c, r, h, f, s, i, t int32
	var j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = p + q
	m.StepsLeft = b - 1
	c = Fn4878(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		m.StepsLeft = b
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	h = c + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		base.MemoryCopy(m, h, e+16, f)
	} else {
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = s + 1
	if i != 0 {
		base.MemoryCopy(m, h+f, d+16, i)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l&o&512 | 22
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + t
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 262
	m.StepsLeft = b
	return l1 + 28
}
func Fn3574(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn3195(m, l0+4, l, c+12, n+o)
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
	Fn4551(m, t)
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
func Fn3585(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4856(m)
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
func Fn3645(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, e, p, c, g, h, q, r, s, t, u, i, v int32
	var w, f, x, j, y, k, z, A, B int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn4572(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	c = e
	g = e
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32, int32))(m, h, g, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	i = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4832(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + w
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
	Fn4551(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	g = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3646(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4572(m, d)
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
	Fn4832(m, c)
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
	Fn3176(m, f, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
		d = 11299088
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
func Fn3763(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3665(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3687(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4874(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3764(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3667(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3689(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4874(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3766(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3668(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3691(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4874(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3777(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3675(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3696(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4874(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3778(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3676(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3697(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4874(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3779(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, l, n, c, o, d, g, p, q, e, f, r, h, s int32
	var t, u int32
	var v int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j < 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g - 1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b - 1
	t = Fn3677(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return t
c:
	m.StepsLeft = b - 1
	k = Fn3698(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return k
	}
b:
	m.StepsLeft = b
	return 0
d:
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	Fn4874(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3827(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn521(m, c)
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
	Fn4551(m, z)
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
	Fn4376(m, f, 8416607, f)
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
func Fn3830(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4376(m, e, 8472268, e)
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
	Fn4551(m, w)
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
	p = Fn3123(m, n, o)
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
func Fn3832(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4376(m, e, 8472268, e)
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
	Fn3169(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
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
	l = Fn3123(m, j, k)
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
func Fn3840(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4370(m, 8, 8495283, 0)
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
	d = Fn4856(m)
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
	Fn3838(m, l0, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn3565(m, l0, l1)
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
	Fn4551(m, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3885(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn3884(m, l0, l1, h, c)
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
func Fn3893(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3170(m, l0)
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
func Fn3905(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, g, h, q, r, s, i, t, u, j, c, e, k, v, l int32
	var w, n, x, o, p, y, z int32
	d = 1
	f = 2
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if int32(uint32(g)>>(uint(q)%32))&d == 0 {
		c = d
		e = f
		goto a
	}
	if g == 512 {
		goto c
	}
d:
	c = 0
	e = 3
a:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k != 18 {
		goto e
	}
	if c == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if w != 1 {
		o = l
		goto b
	}
	p = l
g:
	m.StepsLeft = b - 1
	y = Fn3199(m, l0, p)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto h
	}
	m.StepsLeft = b
	return y
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	i = Fn4480(m, 11203380, s)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	j = u
j:
	if j == 0 {
		c = d
		e = f
		goto a
	}
	goto d
i:
	j = 0
	goto j
b:
	m.StepsLeft = b
	return o
k:
	if c != 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if x == 1 {
		p = n
		goto g
	}
	o = n
	goto b
e:
	if k == 34 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = e
	m.StepsLeft = b
	return l1 + 28
f:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
h:
	m.StepsLeft = b
	return 0
}
func Fn3938(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3935(m, c, g, d, l1, l0)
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
	Fn3508(m, e, i, l1, l0)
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
func Fn3956(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4575(m, d)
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
	Fn3170(m, l0)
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
	Fn4832(m, c)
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
	k = *(*int32)(unsafe.Add(a, _consts[122]))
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
	p = *(*int32)(unsafe.Add(a, _consts[122]))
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
func Fn3973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, e, k, f, l, g, n, d, h, o, p int32
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(b, _consts[2]))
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
	l = int32(*(*uint8)(unsafe.Add(b, _consts[121])))
	if l != 1 {
		d = f
		goto a
	}
	h = f
d:
	m.StepsLeft = a - 1
	o = Fn3199(m, l0, h)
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
	n = int32(*(*uint8)(unsafe.Add(b, _consts[121])))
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
func Fn3975(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, k, l, n, o, c, e, p, f, q, g, r, h, i, s int32
	var t int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d)+8)))
	if j == 0 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if l != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = o & 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if e != 18 {
		goto e
	}
	if c != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if q != 1 {
		h = f
		goto a
	}
	i = f
g:
	m.StepsLeft = b - 1
	s = Fn3199(m, l0, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto h
	}
	m.StepsLeft = b
	return s
b:
	m.StepsLeft = b - 1
	Fn3176(m, d, l0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
h:
	m.StepsLeft = b
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return h
i:
	if c == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if r == 1 {
		i = g
		goto g
	}
	h = g
	goto a
e:
	if e == 34 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = c | 2
	m.StepsLeft = b
	return l1 + 28
f:
	m.StepsLeft = b
	return l1 + 56
j:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3987(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, j, c, k, l, n, o, p, q, r, s, t, u, v int32
	var e, w, x, y, z, A, B, C, f, D, E, F, G, H, g int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	i = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[123])))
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
	B = *(*int32)(unsafe.Add(a, _consts[124]))
	C = *(*int32)(unsafe.Add(a, _consts[125]))
	f = 2
	D = *(*int32)(unsafe.Add(a, uint32(C+d&255<<(uint(f)%32))))
	m.StepsLeft = b - 1
	E = Fn4254(m, D, c)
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
	u = *(*int32)(unsafe.Add(a, _consts[124]))
	v = *(*int32)(unsafe.Add(a, _consts[125]))
	e = 2
	w = *(*int32)(unsafe.Add(a, uint32(v+t<<(uint(e)%32))))
	m.StepsLeft = b - 1
	x = Fn4254(m, w, c)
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
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b
	return s | 1
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if k&1 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	p = Fn3565(m, l0, c)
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
	*(*int32)(unsafe.Add(a, _consts[8])) = n
	m.StepsLeft = b - 1
	Fn196(m, l, 1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
}
func Fn3997(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, e, p, q, f, r, g, s, t, h, i, j, u, k, v int32
	var d, w, l, x, n, y, z, A int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if e == 12 {
		goto d
	}
	f = l1 + 8
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + r
	if e == 10 {
		h = c
		i = g
		j = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4370(m, 8, 8478957, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3806(m, c, g, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = f
e:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	n = x - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4551(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
b:
	m.StepsLeft = b - 1
	Fn3688(m, h, i, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = j
	goto e
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	h = q
	i = l0 + p
	j = l1 + 8
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4007(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4376(m, e, 8436104, e)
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
	Fn4551(m, p)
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
	Fn4551(m, v)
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
func Fn4030(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[8])) = q
	m.StepsLeft = b - 1
	Fn196(m, d, 1)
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
	Fn4874(m, c)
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
func Fn4031(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[8])) = s
	m.StepsLeft = b - 1
	Fn196(m, e, 1)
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
	Fn3176(m, g, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = 11299088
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
func Fn4043(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if s != 1 {
		l = k
		goto d
	}
	m.StepsLeft = b - 1
	t = Fn3199(m, l0, k)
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
func Fn4079(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = Fn6410(m, f+16, c+16, x)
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
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if Q != 1 {
		n = B
		goto e
	}
	C = B
m:
	m.StepsLeft = b - 1
	R = Fn3199(m, l0, C)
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
	G = Fn4391(m, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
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
func Fn4090(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, c, q, r, d, s, h, t, e, f, u, g, i, v, j int32
	var w, x, y, k, l, n int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if o == 8 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l0 + t
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if u&64 != 0 {
		k = e
		goto a
	}
	g = f
	i = e
d:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	l = i
	n = 262
e:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	m.StepsLeft = b
	return l1 + 28
a:
	l = k
	n = 6
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = 0
	m.StepsLeft = b - 1
	Fn4376(m, j, 8417805, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 == 0 {
		g = d
		i = c
		goto d
	}
	k = c
	goto a
f:
	m.StepsLeft = b
	return 0
}
func Fn4092(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4856(m)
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
	T = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = T
	L = *(*int32)(unsafe.Add(a, _consts[127]))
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
	Fn4551(m, Q)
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
	F = Fn92(m, E)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, _consts[18]))
	if F != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+192))
	h = H
	goto l
j:
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	c = D
	goto a
i:
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+184))
	c = B
	goto a
h:
	y = *(*int32)(unsafe.Add(a, _consts[18]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+120))
	c = z
	goto a
g:
	w = *(*int32)(unsafe.Add(a, _consts[18]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+180))
	c = x
	goto a
f:
	u = *(*int32)(unsafe.Add(a, _consts[18]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+176))
	c = v
	goto a
e:
	s = *(*int32)(unsafe.Add(a, _consts[18]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+172))
	c = t
	goto a
d:
	q = *(*int32)(unsafe.Add(a, _consts[18]))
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
func Fn4093(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, f, h, o, p, e, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, i, H, I, j, c, J, d, K, L int32
	var N, k, l, n, O int32
	var P int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if h != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3176(m, g, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	e = 11299088
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch q - 1 {
	case 0:
		goto e
	case 1, 2:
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
	default:
		j = 0
	}
m:
	c = j
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		goto n
	}
	k = 6
	l = c
o:
	n = l0 + J
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 28
d:
	if h != 10 {
		e = f
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	e = o + 8
	goto c
b:
	m.StepsLeft = b
	return 0
l:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	G = Fn92(m, F)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, _consts[18]))
	if G != 0 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+192))
	j = I
	goto m
k:
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c = E
	goto a
j:
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+184))
	c = C
	goto a
i:
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+120))
	c = A
	goto a
h:
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+180))
	c = y
	goto a
g:
	v = *(*int32)(unsafe.Add(a, _consts[18]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+176))
	c = w
	goto a
f:
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+172))
	c = u
	goto a
e:
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+168))
	c = s
	goto a
p:
	H = *(*int32)(unsafe.Add(a, uint32(i)+188))
	c = H
	goto a
n:
	m.StepsLeft = b - 1
	d = Fn4856(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(L)
	P = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = P
	N = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N
	k = 262
	l = d
	goto o
}
func Fn4105(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if Y != 1 {
		q = D
		goto c
	}
	E = D
m:
	m.StepsLeft = b - 1
	Z = Fn3199(m, l0, E)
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
	W = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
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
	L = Fn6410(m, g+16, e+16, u)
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
func Fn4119(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, d, n, o, e, p, q, f, r, g, s, t, u int32
	var v, h, w, x, y, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if c&1 != 0 {
		goto b
	}
	d = c
c:
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = n + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if p == 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = l0 + q
	m.StepsLeft = b - 1
	Fn4552(m, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if u != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if w == 1 {
		goto g
	}
	i = h
h:
	m.StepsLeft = b
	return i
b:
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(k+c)))
	d = l
	goto c
d:
	m.StepsLeft = b
	return l1 + 28
e:
	m.StepsLeft = b
	return l1 + 28
a:
	m.StepsLeft = b
	return 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return v
g:
	m.StepsLeft = b - 1
	x = Fn3199(m, l0, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = x
	goto h
}
func Fn4121(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[128]))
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
	i = 11204096
f:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(h+p<<2)))
	if q != 3 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[129]))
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
	v = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if v == 1 {
		goto i
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return x + 28
c:
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, uint32(l+c)))
	h = n
	goto d
e:
	i = 11204100
	goto f
g:
	m.StepsLeft = b - 1
	Fn3149(m, l0)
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
	Fn3185(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4136(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, l, n, g, h, o, p, q, r, i, j, s, d, t, e, u int32
	var v, b, k, w int32
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l + n
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == f {
		goto a
	}
	j = h
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, _consts[130]))
	e = *(*int32)(unsafe.Add(a, _consts[118]))
	if uint32(t-e) < uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = e + d
	b = e
	k = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	m.StepsLeft = c
	return l1 + 28
a:
	o = *(*int32)(unsafe.Add(a, _consts[15]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i = *(*int32)(unsafe.Add(a, uint32(p+r*24)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	u = Fn3131(m, d)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		b = u
		k = 262144
		goto d
	}
	m.StepsLeft = c
	return 0
}
func Fn4184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, f, o, p, q, c, g, r, h, i, s, j, t, k int32
	var l, u, v int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e != o {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn4612(m, d, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = p
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if c != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	s = int32(*(*uint8)(unsafe.Add(b, _consts[121])))
	if s != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	u = Fn3199(m, l0, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return u
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
g:
	if c == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[121])))
	if t == 1 {
		l = j
		goto f
	}
	k = j
	goto b
d:
	if g == 34 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 2
j:
	*(*int32)(unsafe.Add(b, uint32(l0+r)+8)) = h
	m.StepsLeft = a
	return l1 + 28
i:
	h = 3
	goto j
e:
	m.StepsLeft = a
	return l1 + 56
h:
	m.StepsLeft = a
	return l1 + 56
}
func Fn4185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, o, f, p, q, r, c, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = l0 + o
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e != p {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn4612(m, d, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = q
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if c != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[121])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	v = Fn3199(m, l0, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return v
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
g:
	if c == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[121])))
	if u == 1 {
		l = j
		goto f
	}
	k = j
	goto b
d:
	if g == 34 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 2
j:
	*(*int32)(unsafe.Add(b, uint32(l0+s)+8)) = h
	m.StepsLeft = a
	return l1 + 28
i:
	h = 3
	goto j
e:
	m.StepsLeft = a
	return l1 + 56
h:
	m.StepsLeft = a
	return l1 + 56
}
func Fn4186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, f, o, p, q, c, g, r, h, i, s, j, t, k int32
	var l, u, v int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e != o {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn4612(m, d, f)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = p
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if c == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	s = int32(*(*uint8)(unsafe.Add(b, _consts[121])))
	if s != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	u = Fn3199(m, l0, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = a
		return u
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
g:
	if c != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[121])))
	if t == 1 {
		l = j
		goto f
	}
	k = j
	goto b
d:
	if g == 34 {
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 3
j:
	*(*int32)(unsafe.Add(b, uint32(l0+r)+8)) = h
	m.StepsLeft = a
	return l1 + 28
i:
	h = 2
	goto j
e:
	m.StepsLeft = a
	return l1 + 56
h:
	m.StepsLeft = a
	return l1 + 56
}
func Fn4187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, d, e, o, f, p, q, r, c, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	f = l0 + o
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if e != p {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn4612(m, d, f)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	c = q
a:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if c == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(b, _consts[121])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
f:
	m.StepsLeft = a - 1
	v = Fn3199(m, l0, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return v
	}
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return k
g:
	if c != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(b, _consts[121])))
	if u == 1 {
		l = j
		goto f
	}
	k = j
	goto b
d:
	if g == 34 {
		goto g
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if c != 0 {
		goto i
	}
	h = 3
j:
	*(*int32)(unsafe.Add(b, uint32(l0+s)+8)) = h
	m.StepsLeft = a
	return l1 + 28
i:
	h = 2
	goto j
e:
	m.StepsLeft = a
	return l1 + 56
h:
	m.StepsLeft = a
	return l1 + 56
}
func Fn4261(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4370(m, 2, 8422784, 0)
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
	Fn4376(m, e, 8422742, e)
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
	Fn4376(m, d, 8422761, d)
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
func Fn4264(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn4276(m, l0, l1)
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
	Fn3183(m, t+24, d)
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
	Fn4535(m, i)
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
	Fn4551(m, c)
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
func Fn4329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, j, b, k, e, l, n, d, f, o, g int32
	h = *(*int32)(unsafe.Add(a, _consts[131]))
	if h != 0 {
		goto a
	}
	b = 11300080
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = 1125899906842625
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l1 != 0 {
		goto c
	}
	e = 8409161
d:
	m.StepsLeft = c - 1
	l = Fn4405(m, 8576479, 1, l2+16, k, e, 5)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	d = 0
	f = base.B2i32(l1 != d)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	if l1 != 0 {
		goto f
	}
	g = 2725
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 11297072
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c - 1
	i = Fn4885(m, 1, 92)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		b = i
		goto b
	}
e:
	m.StepsLeft = c
	return 0
c:
	e = 8408541
	goto d
f:
	g = 2724
	goto g
}
func Fn4348(m *base.Module, l0 int32, l1 int32) {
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
	i = *(*int32)(unsafe.Add(b, _consts[132]))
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
	l = *(*int32)(unsafe.Add(b, _consts[133]))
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
	o = Fn4441(m, 11297096, e, c+16)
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
	Fn6435(m, e)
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
	Fn6383(m, i, 8595160, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4382(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, o, g, d, p, h, q, i, j, k, l, n, r, s int32
	var t int32
	_ = r
	e = *(*int32)(unsafe.Add(a, _consts[134]))
	f = *(*int32)(unsafe.Add(a, _consts[135]))
	c = *(*int32)(unsafe.Add(a, _consts[117]))
	o = *(*int32)(unsafe.Add(a, _consts[136]))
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
	r = 11298976
	s = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, _consts[117])) = s + 1
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b
	return n - t
a:
	g = c&-4096 + 4096
	*(*int32)(unsafe.Add(a, _consts[136])) = g
	m.StepsLeft = b - 1
	d = Fn4884(m, f, (g+e)<<2)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int32)(unsafe.Add(a, _consts[135])) = d
		h = *(*int32)(unsafe.Add(a, _consts[134]))
		*(*int32)(unsafe.Add(a, _consts[4])) = d + h<<2 - 1
		q = *(*int32)(unsafe.Add(a, _consts[117]))
		i = d
		j = q
		k = h
		goto b
	}
	m.StepsLeft = b
	return 0
}
func Fn4383(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, G, q, r, s, d, t, u, v, e, f, g, h, H, I, w int32
	var x, i, J, K, c, y, z, L, A, B, C, j, k, l, n, N int32
	var O, D, E, o, F, P, Q int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p&96 != 64 {
		goto a
	}
	if p&256 != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, _consts[18]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+260))
	d = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if q == d {
		goto g
	}
	c = q
	y = r
h:
	z = *(*int32)(unsafe.Add(a, uint32(y)+264))
	L = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if L == c {
		goto i
	}
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	F = Fn4382(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if uint32(F) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q | 32
a:
	m.StepsLeft = b
	return
e:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if G&1 != 0 {
		goto a
	}
	goto f
g:
	t = 16
	u = l0 + t
	v = s + t
	if u == v {
		goto k
	}
	e = u
	f = v
	g = d
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto m
	}
	h = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[14]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[14]))))
	if w == x {
		e = e + h
		f = f + h
		g = g - h
		goto l
	}
	i = w - x
c:
	if i == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[18]))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = K
	y = J
	goto h
k:
	i = 0
	goto c
m:
	i = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto c
i:
	A = 16
	B = l0 + A
	C = z + A
	if B == C {
		goto n
	}
	j = B
	k = C
	l = c
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto p
	}
	n = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[14]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[14]))))
	if D == E {
		j = j + n
		k = k + n
		l = l - n
		goto o
	}
	o = D - E
d:
	if o == 0 {
		goto a
	}
	goto b
n:
	o = 0
	goto d
p:
	o = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto d
j:
	m.StepsLeft = b
	return
}
func Fn4388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, g, f, q, h, d, r, c, i, s, t, j, u, v int32
	var w, k, l, x, y, e int32
	_, _ = s, x
	n = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if n != 1 {
		goto b
	}
	o = 10476112
	p = *(*int32)(unsafe.Add(a, _consts[139]))
	if p != 0 {
		goto c
	}
	g = 0
d:
	if g == 0 {
		goto e
	}
	if l1 != 0 {
		goto f
	}
	f = 0
g:
	if l1 != 0 {
		goto h
	}
	h = 0
i:
	d = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	if f == d {
		goto j
	}
	j = -1
	u = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, h, c+12, c+8, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto k
	}
	if v == -1 {
		e = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == 0 {
		goto l
	}
	x = 11298920
	y = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = b - 1
	Fn6435(m, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[141])) = l
	*(*int32)(unsafe.Add(a, _consts[140])) = k
	e = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
b:
	m.StepsLeft = b
	return -1
c:
	g = o
	goto d
e:
	m.StepsLeft = b
	return 0
f:
	f = l1 + 16
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = q
	goto i
j:
	i = 0
	s = 11298920
	t = *(*int32)(unsafe.Add(a, _consts[140]))
	m.StepsLeft = b - 1
	Fn6435(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[141])) = i
	*(*int32)(unsafe.Add(a, _consts[140])) = i
	e = d
	goto a
k:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn6435(m, k)
	a = m.M
	b = m.StepsLeft
	e = j
	goto a
}
func Fn4409(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn4392(m, l1+16, z)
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
func Fn4410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 10217628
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
	Fn4827(m, f, 8569734, c)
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
func Fn4414(m *base.Module, l0 int32) int32 {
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
	c = Fn4858(m)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 131
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10217628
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
	Fn4827(m, f, 8569734, d)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn4415(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, d, b, h, e, i, j, f int32
	g = m.G0
	d = g - 16
	m.G0 = d
	m.StepsLeft = c - 1
	b = Fn4889(m, 44)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	f = 0
d:
	m.G0 = d + 16
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 131
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 10217628
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(b))) = 30064771073
	if 9 <= uint32(l0) {
		goto e
	}
	e = 8
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = b
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	m.StepsLeft = c - 1
	Fn4827(m, 1, 8569734, d)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	m.StepsLeft = c - 1
	Fn4832(m, b)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto c
e:
	if 33554432 < uint32(l0) {
		goto g
	}
	e = int32(2) << (uint(base.I32_clz(l0-1)^31) % 32)
	goto f
}
func Fn4489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var g, c, h, n, k, d, i, o, p, e, j, q, r, f, l int32
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(c) < uint32(g) {
		goto c
	}
	h = c
d:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = n & 4
	if k != 0 {
		goto e
	}
	e = c
	j = c*24 + 8
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == h {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q+j))))
	if r != 0 {
		f = e
		goto b
	}
	e = e + 1
	j = j + 24
	goto f
c:
	h = g
	goto d
a:
	m.StepsLeft = a
	return 0
b:
	if uint32(g) <= uint32(f) {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k != 0 {
		goto g
	}
	m.StepsLeft = a
	return l + f*24
e:
	d = c
	i = c<<4 | 8
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == h {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o+i))))
	if p != 0 {
		f = d
		goto b
	}
	d = d + 1
	i = i + 16
	goto h
g:
	m.StepsLeft = a
	return l + f<<4
}
func Fn4497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	c := m.M
	var d, l, g, h, i, j, a, f, n, o, k, b int32
	d = 0
	l = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	g = base.B2i32(l == 45)
	h = int32(*(*int8)(unsafe.Add(c, uint32(l0+g))))
	if base.B2i32(h == 48)&base.B2i32(2 <= uint32(l1)) != 0 {
		b = d
		goto a
	}
	i = l1 - g
	j = 10
	if base.B2i32(j < i)|base.B2i32(i == j)&base.B2i32(51 <= h) != 0 {
		b = d
		goto a
	}
	a = h - 48
	f = g + 1
b:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = a
	if l1 == f {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(c, uint32(l0+f))))
	k = (o - 48) & 255
	if 9 < uint32(k) {
		b = d
		goto a
	}
	a = a*10 + k
	f = f + 1
	goto b
a:
	m.StepsLeft = e
	return b
c:
	n = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if n == 45 {
		goto d
	}
	if a < 0 {
		b = d
		goto a
	}
e:
	b = 1
	goto a
d:
	if a-1 < 0 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = 0 - a
	goto e
}
func Fn4501(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, p, q, h, r, i, s, j, k, e, t, u, f, v int32
	var g, d, l, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	_, _, _, _ = n, w, A, G
	n = 11300264
	c = int32(uint32(l0) >> 3)
	o = int32(*(*uint8)(unsafe.Add(b, _consts[143])))
	if o&4 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(b, _consts[144]))
	s = *(*int32)(unsafe.Add(b, _consts[145]))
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
	A = Fn4467(m, d, l1)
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
	Fn4502(m, l1&-4, l1&3, l0)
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
	p = *(*int32)(unsafe.Add(b, _consts[146]))
	if uint32(p) <= uint32(c) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[144]))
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
	w = Fn4467(m, 11300264, c)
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
	Fn4502(m, d, l, l0)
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
	Fn4468(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4875(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn4467(m, 11300264, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, c, d, f, o, p, g, q, r, s, e, t, u int32
	var h, i, v int32
	var w int64
	j = 11300312
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[6])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	n = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	c = n
	d = l * 24
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		i = *(*int32)(unsafe.Add(a, _consts[5]))
		*(*int32)(unsafe.Add(a, uint32(l1))) = i
		v = *(*int32)(unsafe.Add(a, _consts[6]))
		*(*int32)(unsafe.Add(a, uint32(l2))) = (v - i) >> 4
		m.StepsLeft = b
		return 0
	}
	f = c + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	if g == q {
		goto c
	}
	e = g
d:
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = u + 16
a:
	h = 24
	c = c + h
	d = d - h
	goto b
c:
	m.StepsLeft = b - 1
	Fn4548(m, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, _consts[6]))
		e = s
		goto d
	}
	m.StepsLeft = b
	return 0
}
func Fn4510(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn698(m, l, 8389056, c)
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
	d = Fn4511(m, p, q, 0, c)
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
func Fn4534(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, n, f, o, e, p, g int32
	var d, h, i, j, k, q, r, s int64
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[147]))
	if n != 0 {
		d = 0
		*(*int64)(unsafe.Add(a, _consts[148])) = d
		*(*int64)(unsafe.Add(a, _consts[149])) = d
		*(*int64)(unsafe.Add(a, _consts[150])) = 4294967296
		*(*int64)(unsafe.Add(a, _consts[151])) = d
		*(*int64)(unsafe.Add(a, _consts[152])) = d
		*(*int64)(unsafe.Add(a, _consts[153])) = d
		*(*int32)(unsafe.Add(a, _consts[154])) = 1
		f = 0
		*(*int32)(unsafe.Add(a, _consts[155])) = f
		*(*int32)(unsafe.Add(a, _consts[156])) = f
		*(*uint8)(unsafe.Add(a, _consts[157])) = uint8(f)
	} else {
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	o = m.G0
	e = o - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, _consts[158]))
	m.StepsLeft = c - 1
	g = Fn6263(m, p, 1, e+8)
	a = m.M
	c = m.StepsLeft
	if g != 0 {
		*(*int32)(unsafe.Add(a, _consts[78])) = g
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		i = *(*int64)(unsafe.Add(a, uint32(e)+8))
		j = 1000000000
		k = base.I64_div_u_s(i, j)
		*(*int64)(unsafe.Add(a, uint32(b))) = k
		q = i - k*j
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(q)
	}
	m.G0 = e + 16
	r = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[159])) = r + s*1000000000
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn4570(m *base.Module, l0 float64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, c, o, p, q, E, F, G, h, H, i, I, r, j, J, k int32
	var e, s, t, u, v, l, w, x, y, n, z, A, K, g, f, d int32
	var L, B, N, O, P, C int32
	_ = E
	D = m.G0
	c = D - 1088
	m.G0 = c
	o = 1
	p = *(*int32)(unsafe.Add(b, _consts[160]))
	if uint32(p) <= uint32(o) {
		goto d
	}
	q = p
e:
	m.StepsLeft = a - 1
	E = Fn308(m, l0, q, 46, 69, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if c&3 == 0 {
		e = c
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if G == 0 {
		goto f
	}
	h = c + 1
	if h&3 == 0 {
		e = h
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if H == 0 {
		g = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		e = i
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if I == 0 {
		g = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		e = j
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if J == 0 {
		g = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		g = k
		goto b
	}
	e = k
a:
	s = e - 5
	t = e - 4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 4
	v = s + u
	l = t + u
	w = *(*int32)(unsafe.Add(b, uint32(l)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = l
		goto g
	}
	y = v
	n = l
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 1
	A = y + z
	K = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if K != 0 {
		y = A
		n = n + z
		goto h
	}
	g = A
b:
	f = g - c
i:
	m.StepsLeft = a - 1
	d = Fn4878(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	B = d + 16
	if f != 0 {
		goto j
	}
k:
	N = 0
	*(*uint8)(unsafe.Add(b, uint32(f+B))) = uint8(N)
	if base.F64_ne(l0, l0) != 0 {
		goto l
	}
	C = 534
m:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = C
	m.G0 = c + 1088
	m.StepsLeft = a
	return d
d:
	q = o
	goto e
c:
	m.StepsLeft = a
	return 0
f:
	f = 0
	goto i
j:
	base.MemoryCopy(m, B, c, f)
	goto k
l:
	m.StepsLeft = a - 1
	Fn4567(m, 6)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(b, uint32(d)+4))
	C = P | 512
	goto m
}
func Fn4603(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4575(m, l0)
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
	g = Fn4575(m, l1)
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
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	if s == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	t = Fn6416(m, f+i, h+i)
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
	Fn4832(m, c)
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
	Fn4832(m, d)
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
	*(*int32)(unsafe.Add(a, _consts[61])) = 28080380
	goto i
}
func Fn4612(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn4496(m, t, u, 2806, 1)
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
func Fn4650(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, i, c, j, k, l, d, n, o, p, e, q, r, s int32
	m.StepsLeft = a - 1
	Fn4651(m, 0)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn412(m, 11298648)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn412(m, 11298940)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn412(m, 11299008)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, _consts[161]))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(b, _consts[162]))
	if d != 0 {
		goto d
	}
e:
	e = *(*int32)(unsafe.Add(b, _consts[163]))
	if e != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, _consts[164])) = 0
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn4468(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[161]))
	m.StepsLeft = a - 1
	Fn4875(m, k)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[161])) = 0
	goto c
d:
	m.StepsLeft = a - 1
	Fn4468(m, d)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	Fn4875(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[162])) = 0
	goto e
f:
	m.StepsLeft = a - 1
	Fn4468(m, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, _consts[163]))
	m.StepsLeft = a - 1
	Fn4875(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[163])) = 0
	goto g
}
func Fn4670(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, x, y, e, z, A, B, f, g, h, i, T, U, C, D, j int32
	var V, W, c, k, E, X, F, G, H, l, n, o, p, Y, Z, I int32
	var J, q, aa, ab, d, K, L, ac, N, O, P, r, s, t, u, ad int32
	var ae, Q, R, v, S int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[14]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[14]))))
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[14]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[14]))))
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
	V = *(*int32)(unsafe.Add(a, _consts[18]))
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
	I = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[14]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[14]))))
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
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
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
func Fn4680(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, e, f, g, i, l, j, n, o, k, p, q, r, s, h int32
	var t int64
	_ = q
	c = *(*int32)(unsafe.Add(a, _consts[165]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = d + 1
	e = *(*int32)(unsafe.Add(a, _consts[166]))
	if uint32(e) <= uint32(d) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+124))
	k = o
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if p == 6 {
		goto e
	}
a:
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = k + d<<4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(h))) = t
	m.StepsLeft = b
	return d
c:
	f = e
	g = e << 4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(d) {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+124))
	m.StepsLeft = b - 1
	j = Fn4879(m, l, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = j
	k = j
	goto d
g:
	i = f + 16
	*(*int32)(unsafe.Add(a, _consts[166])) = i
	f = i
	g = g + 256
	goto f
b:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	q = Fn4653(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4699(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = *(*int32)(unsafe.Add(a, _consts[32]))
	i = 8595730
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
	g = 8575113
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
	t = *(*int32)(unsafe.Add(a, _consts[18]))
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
	v = Fn4353(m, 0, 8388692, b)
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
func Fn4701(m *base.Module, l0 int32) {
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
	c = Fn4696(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, _consts[18]))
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
	H = Fn4599(m, c+s, f, r+s, f)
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
	Fn4551(m, K)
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
	Fn4372(m, 64, 8415776, 0)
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
	Fn4372(m, 64, 8453378, 0)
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
	Fn4372(m, 64, 8453477, 0)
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
	z = Fn4599(m, c+n, g, l+n, g)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		A = *(*int32)(unsafe.Add(a, _consts[18]))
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
	D = Fn4599(m, c+p, d, o+p, d)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		E = *(*int32)(unsafe.Add(a, _consts[18]))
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
func Fn4795(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, w, p, g, j, k, x, h, q, e, y, l, n, r, s int32
	var c, i, z, A, t, d, B, C, D, E, F, G, H, o, u, I int32
	var J, K int32
	_, _ = B, E
	v = m.G0
	f = v - 16
	m.G0 = f
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if w != 6 {
		goto a
	}
	p = l1 + 8
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < j {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if j <= 47 {
		goto c
	}
d:
	h = g + 16
	q = f + 12
	e = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = base.B2i32(y == 45)
	n = int32(*(*int8)(unsafe.Add(a, uint32(h+l))))
	if base.B2i32(n == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		d = e
		goto b
	}
	r = k - l
	s = 10
	if base.B2i32(s < r)|base.B2i32(r == s)&base.B2i32(51 <= n) != 0 {
		d = e
		goto b
	}
	c = n - 48
	i = l + 1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	if k == i {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	t = (A - 48) & 255
	if 9 < uint32(t) {
		d = e
		goto b
	}
	c = c*10 + t
	i = i + 1
	goto e
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	if j != 45 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((x-58)&255) < 246 {
		goto a
	}
	goto d
g:
	if d == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn4680(m, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = 11298676
	F = *(*int32)(unsafe.Add(a, _consts[165]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+124))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = 4
	u = G + H<<(uint(o)%32)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	I = *(*int32)(unsafe.Add(a, _consts[165]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+124))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(J+K<<(uint(o)%32))+12)) = 1
	goto a
b:
	goto g
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if z == 45 {
		goto i
	}
	if c < 0 {
		d = e
		goto b
	}
j:
	d = 1
	goto b
i:
	if c-1 < 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - c
	goto j
h:
	m.StepsLeft = b
	return
}
func Fn4797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, x, g, y, z, h, A, i, n, B, o, C, d, p, q, r int32
	var D, s, t, E, f, F, j, G, H, u, I, J, e, v, k, K int32
	var w, L, N, O, P, l int32
	c = 0
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if x != 256 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if y != 64 {
		d = c
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if z != 6 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	i = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if h == i {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n != B {
		d = c
		goto a
	}
	o = 16
	m.StepsLeft = b - 1
	C = Fn6410(m, h+o, i+o, n)
	a = m.M
	b = m.StepsLeft
	d = base.B2i32(C == 0)
a:
	p = d
f:
	if p != 0 {
		goto g
	}
	f = 0
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if F != 256 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if G != 64 {
		e = f
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if H != 6 {
		e = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	I = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if I != 7 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn6410(m, u+16, 8532916, 7)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(J == 0)
b:
	if e != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	L = Fn4718(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != -1 {
		l = c
		goto d
	}
	m.StepsLeft = b - 1
	O = Fn4725(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	l = O
d:
	m.StepsLeft = b
	return l
e:
	p = 1
	goto f
g:
	q = 0
	m.StepsLeft = b - 1
	r = Fn4678(m, l0, 184, q, q)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	switch l2 {
	case 0, 3:
		goto i
	default:
	}
j:
	t = *(*int32)(unsafe.Add(a, _consts[165]))
	E = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E | 131072
	m.StepsLeft = b
	return r
c:
	m.StepsLeft = b
	return 0
i:
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+27)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	goto j
h:
	v = 0
	m.StepsLeft = b - 1
	k = Fn4678(m, l0, 200, v, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	switch l2 {
	case 0, 3:
	default:
		l = k
		goto d
	}
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+27)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	m.StepsLeft = b
	return k
}
func Fn4839(m *base.Module, l0 int32, l1 int32) {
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
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	if z != 0 {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if I == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[168]))
	K = *(*int32)(unsafe.Add(a, _consts[27]))
	j = J
	u = K
h:
	if j != 0 {
		v = j
		w = u
		goto i
	}
g:
	L = *(*int32)(unsafe.Add(a, _consts[18]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+44))
	v = N
	w = 0
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	P = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	Fn6383(m, P, 8586130, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[169]))
	if x != 0 {
		goto j
	}
c:
	m.StepsLeft = b - 1
	Fn6250(m, 137)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	if k != 0 {
		goto k
	}
	l = 11299408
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
	p = *(*int32)(unsafe.Add(a, _consts[17]))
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
	q = 11299408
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
	E = *(*int32)(unsafe.Add(a, _consts[2]))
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
	r = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn4853(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 0)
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
	Fn4829(m, 8503311)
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
func Fn4854(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 1)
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
	Fn4829(m, 8503311)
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
func Fn4855(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 2)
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
	Fn4829(m, 8503311)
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
func Fn4856(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 3)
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
	Fn4829(m, 8503311)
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
func Fn4857(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 4)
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
	Fn4829(m, 8503311)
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
func Fn4858(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 5)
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
	Fn4829(m, 8503311)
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
func Fn4859(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 6)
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
	Fn4829(m, 8503311)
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
func Fn4860(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 7)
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
	Fn4829(m, 8503311)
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
func Fn4861(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 8)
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
	Fn4829(m, 8503311)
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
func Fn4862(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 9)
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
	Fn4829(m, 8503311)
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
func Fn4863(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 11)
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
	Fn4829(m, 8503311)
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
func Fn4865(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 13)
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
	Fn4829(m, 8503311)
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
func Fn4866(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 14)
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
	Fn4829(m, 8503311)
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
func Fn4867(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 15)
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
	Fn4829(m, 8503311)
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
func Fn4868(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 16)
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
	Fn4829(m, 8503311)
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
func Fn4869(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, p, e, g, h, d, f, q, r, i, j, s int32
	var t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = Fn4842(m, c, 17)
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
	Fn4829(m, 8503311)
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
func Fn4896(m *base.Module, l0 int32) {
	g := m.M
	var a, h, i, j, b, d, c, k, l, q, n, o, e, p, f int32
	a = *(*int32)(unsafe.Add(g, uint32(l0)+148))
	h = *(*int32)(unsafe.Add(g, uint32(l0)+156))
	if h != -1 {
		b = h
		goto a
	}
	if uint32(a) < 1073741825 {
		b = 200
		goto a
	}
	i = 1073741824
	if i < a {
		goto c
	}
	j = a + i
d:
	f = j
b:
	*(*int32)(unsafe.Add(g, uint32(l0)+152)) = f
	return
a:
	d = base.I32_div_u_s(a, int32(100))
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(b)*base.I64_extend_i32_u(d))>>32)) != 0 {
		f = 2147483647
		goto b
	}
	c = 100
	k = base.I32_div_u_s(b, c)
	l = a - d*c
	q = base.I32_div_u_s((b-k*c)*l&65535, c)
	n = k*l + q
	o = n + b*d
	if uint32(o) < uint32(n) {
		goto e
	}
	e = o
f:
	if 2147483647 <= uint32(e) {
		goto g
	}
	p = e
h:
	f = p
	goto b
c:
	j = 2147483647
	goto d
e:
	e = -1
	goto f
g:
	p = 2147483647
	goto h
}
func Fn4914(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn4880(m, e, h&-4096+4096, d)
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
	Fn4372(m, 1, 8396490, 0)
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
	n = Fn4878(m, g)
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
	i = Fn4867(m)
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
	k = Fn4870(m, g)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
	goto b
}
func Fn5018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, c, d, k, e, g, l, n, h, o, p, q, r, f int32
	i = *(*int32)(unsafe.Add(b, _consts[170]))
	j = *(*int32)(unsafe.Add(b, _consts[171]))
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
	o = *(*int32)(unsafe.Add(b, _consts[172]))
	m.StepsLeft = a - 1
	Fn4924(m, o)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[172])) = 0
	m.StepsLeft = a - 1
	Fn4552(m, 11300704)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4552(m, 11300720)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, _consts[173])) = f
	*(*int32)(unsafe.Add(b, _consts[174])) = f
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
	Fn5019(m, g, l+1)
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
func Fn5020(m *base.Module, l0 int32) {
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
	k = Fn4978(m, i, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn6434(m, k+1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn4978(m, i, e)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6435(m, e)
	b = m.M
	a = m.StepsLeft
	f = 0
c:
	j = 10
	m.StepsLeft = a - 1
	n = Fn4978(m, j, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn6434(m, n+1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn4978(m, j, g)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn6435(m, g)
	b = m.M
	a = m.StepsLeft
	h = 0
e:
	m.StepsLeft = a - 1
	Fn1041(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 8510697
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 8402183
	m.StepsLeft = a - 1
	Fn1044(m, 2, d+-16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8454371
	m.StepsLeft = a - 1
	Fn1044(m, 2, d+-32)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6435(m, f)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8454426
	m.StepsLeft = a - 1
	Fn1044(m, 2, d+-48)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6435(m, h)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8455709
	*(*int32)(unsafe.Add(b, uint32(c))) = 8402153
	m.StepsLeft = a - 1
	Fn1044(m, 2, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1043(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn995(m, l0)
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
func Fn5030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	t = Fn656(m, e)
	a = m.M
	b = m.StepsLeft
	f = t
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn6185(m, 0, 8192, 8482231, d)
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
	f = 8463491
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
func Fn5031(m *base.Module, l0 int32, l1 int32) {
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
	Fn5030(m, f, l1, 709, j, j)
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
	Fn660(m, e, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn661(m, 1, c, c, c, c)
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
func Fn5038(m *base.Module, l0 int32, l1 int32) {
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
	Fn5030(m, f, l1, 717, l, l)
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
	Fn660(m, e, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn661(m, 1, c, c, c, c)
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
func Fn5042(m *base.Module, l0 int32, l1 int32, l2 int32) {
	h := m.StepsLeft
	a := m.M
	var bi, bX, bY, b8, bj, aF, bZ, b9, b, aG, W, p, b0, X, ca, bk int32
	var bl, bm, bn, bo, i, Y, aH, Z, k, aa, aI, ab, ac, bp, bq, br int32
	var bs, ad, ae, af, ag, bt, bu, bv, bw, ah, ai, aj, ak, bx, by, bz int32
	var al, q, r, d, s, aJ, t, l, u, aK, v, w, x, y, z, A int32
	var B, C, D, E, am, bA, bB, b1, e, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, bC, b2, an, cb, c, aZ, ao, F, b3 int32
	var ap, cc, bD, bE, bF, bG, bH, j, aq, a0, ar, n, as, a1, at, au int32
	var bI, bJ, bK, bL, av, aw, ax, ay, bM, bN, bO, bP, az, aA, aB, aC int32
	var bQ, bR, bS, aD, G, H, f, I, a2, J, o, K, a3, L, N, O int32
	var P, Q, R, S, T, U, V, aE, bT, bU, b4, g, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bV, b5, bW, b6, b7 int32
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bX = 3
	bY = bi + l2<<(uint(bX)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bY
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b8 + base.B2i32(uint32(bY) < uint32(bi)) + int32(uint32(l2)>>29)
	bj = int32(uint32(bi)>>(uint(bX)%32)) & 63
	aF = 64 - bj
	if uint32(l2) < uint32(aF) {
		bW = 0
		b6 = bj
	} else {
		bZ = l0 + 24
		if aF != 0 {
			base.MemoryCopy(m, bj+bZ, l1, aF)
		} else {
		}
		b9 = m.G0
		b = b9 + -64
		aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
		X = 0
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			if X != 64 {
				ca = *(*int32)(unsafe.Add(a, uint32(bZ+X)))
				*(*int32)(unsafe.Add(a, uint32(X+b))) = ca
				X = X + 4
				continue
			}
			break
			break
		}
		bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
		bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
		bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bn = *(*int32)(unsafe.Add(a, uint32(b)))
		bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
		i = 3
		Y = base.I32_rotl(bn+((W^aG)&p^aG+b0), i)
		aH = 7
		Z = base.I32_rotl(aG+bl+(Y&(p^W)^W), aH)
		k = 11
		aa = base.I32_rotl(W+bm+(Z&(Y^p)^p), k)
		aI = 19
		ab = base.I32_rotl(p+bk+(aa&(Y^Z)^Y), aI)
		ac = base.I32_rotl(bo+Y+(ab&(Z^aa)^Z), i)
		bp = *(*int32)(unsafe.Add(a, uint32(b)+32))
		bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
		br = *(*int32)(unsafe.Add(a, uint32(b)+24))
		bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
		ad = base.I32_rotl(Z+bs+(ac&(ab^aa)^aa), aH)
		ae = base.I32_rotl(aa+br+(ad&(ab^ac)^ab), k)
		af = base.I32_rotl(ab+bq+(ae&(ad^ac)^ac), aI)
		ag = base.I32_rotl(ac+bp+(af&(ae^ad)^ad), i)
		bt = *(*int32)(unsafe.Add(a, uint32(b)+48))
		bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
		bv = *(*int32)(unsafe.Add(a, uint32(b)+40))
		bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
		ah = base.I32_rotl(ad+bw+(ag&(ae^af)^ae), aH)
		ai = base.I32_rotl(ae+bv+(ah&(af^ag)^af), k)
		aj = base.I32_rotl(af+bu+(ai&(ah^ag)^ag), aI)
		ak = base.I32_rotl(ag+bt+(aj&(ah^ai)^ah), i)
		bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
		by = *(*int32)(unsafe.Add(a, uint32(b)+56))
		bz = *(*int32)(unsafe.Add(a, uint32(b)+52))
		al = base.I32_rotl(ah+bz+(ak&(ai^aj)^ai), aH)
		q = base.I32_rotl(ai+by+(al&(aj^ak)^aj), k)
		r = base.I32_rotl(aj+bx+(q&(ak^al)^ak), aI)
		d = 1518500249
		s = base.I32_rotl(bn+ak+(r&(q|al)|q&al)+d, i)
		aJ = 5
		t = base.I32_rotl(al+bo+(s&(q|r)|q&r)+d, aJ)
		l = 9
		u = base.I32_rotl(q+bp+(t&(s|r)|s&r)+d, l)
		aK = 13
		v = base.I32_rotl(r+bt+(u&(t|s)|t&s)+d, aK)
		w = base.I32_rotl(bl+s+(v&(t|u)|t&u)+d, i)
		x = base.I32_rotl(t+bs+(w&(v|u)|v&u)+d, aJ)
		y = base.I32_rotl(u+bw+(x&(v|w)|v&w)+d, l)
		z = base.I32_rotl(v+bz+(y&(x|w)|x&w)+d, aK)
		A = base.I32_rotl(bm+w+(z&(x|y)|x&y)+d, i)
		B = base.I32_rotl(x+br+(A&(z|y)|z&y)+d, aJ)
		C = base.I32_rotl(y+bv+(B&(z|A)|z&A)+d, l)
		D = base.I32_rotl(z+by+(C&(B|A)|B&A)+d, aK)
		E = base.I32_rotl(bk+A+(D&(B|C)|B&C)+d, i)
		am = base.I32_rotl(B+bq+(E&(D|C)|D&C)+d, aJ)
		bA = base.I32_rotl(C+bu+(am&(D|E)|D&E)+d, l)
		bB = base.I32_rotl(D+bx+(bA&(am|E)|am&E)+d, aK)
		b1 = bB ^ bA
		e = 1859775393
		aL = base.I32_rotl(bn+E+(b1^am)+e, i)
		aM = base.I32_rotl(am+bp+(aL^b1)+e, l)
		aN = base.I32_rotl(bA+bo+(aM^(aL^bB))+e, k)
		aO = 15
		aP = base.I32_rotl(bB+bt+(aM^aL^aN)+e, aO)
		aQ = base.I32_rotl(bm+aL+(aN^aM^aP)+e, i)
		aR = base.I32_rotl(aM+bv+(aN^aP^aQ)+e, l)
		aS = base.I32_rotl(aN+br+(aR^(aP^aQ))+e, k)
		aT = base.I32_rotl(aP+by+(aR^aQ^aS)+e, aO)
		aU = base.I32_rotl(bl+aQ+(aS^aR^aT)+e, i)
		aV = base.I32_rotl(aR+bw+(aS^aT^aU)+e, l)
		aW = base.I32_rotl(aS+bs+(aV^(aT^aU))+e, k)
		aX = base.I32_rotl(aT+bz+(aV^aU^aW)+e, aO)
		aY = base.I32_rotl(bk+aU+(aW^aV^aX)+e, i)
		*(*int32)(unsafe.Add(a, uint32(l0))) = b0 + aY
		bC = base.I32_rotl(aV+bu+(aW^aX^aY)+e, l)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bC + aG
		b2 = base.I32_rotl(aW+bq+(aX^aY^bC)+e, k)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W + b2
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(aX+bx+(bC^aY^b2)+e, aO) + p
		an = aF
		for {
			h--
			if h < 0 {
				h = base.StepsOut(m, h)
			}
			if uint32(l2) <= uint32(an+63) {
				break
			}
			cb = m.G0
			c = cb + -64
			aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
			ap = 0
			for {
				h--
				if h < 0 {
					h = base.StepsOut(m, h)
				}
				if ap != 64 {
					cc = *(*int32)(unsafe.Add(a, uint32(l1+an+ap)))
					*(*int32)(unsafe.Add(a, uint32(ap+c))) = cc
					ap = ap + 4
					continue
				}
				break
				break
			}
			bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
			bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
			bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
			bG = *(*int32)(unsafe.Add(a, uint32(c)))
			bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
			j = 3
			aq = base.I32_rotl(bG+((ao^aZ)&F^aZ+b3), j)
			a0 = 7
			ar = base.I32_rotl(aZ+bE+(aq&(F^ao)^ao), a0)
			n = 11
			as = base.I32_rotl(ao+bF+(ar&(aq^F)^F), n)
			a1 = 19
			at = base.I32_rotl(F+bD+(as&(aq^ar)^aq), a1)
			au = base.I32_rotl(bH+aq+(at&(ar^as)^ar), j)
			bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
			bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
			bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
			bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
			av = base.I32_rotl(ar+bL+(au&(at^as)^as), a0)
			aw = base.I32_rotl(as+bK+(av&(at^au)^at), n)
			ax = base.I32_rotl(at+bJ+(aw&(av^au)^au), a1)
			ay = base.I32_rotl(au+bI+(ax&(aw^av)^av), j)
			bM = *(*int32)(unsafe.Add(a, uint32(c)+48))
			bN = *(*int32)(unsafe.Add(a, uint32(c)+44))
			bO = *(*int32)(unsafe.Add(a, uint32(c)+40))
			bP = *(*int32)(unsafe.Add(a, uint32(c)+36))
			az = base.I32_rotl(av+bP+(ay&(aw^ax)^aw), a0)
			aA = base.I32_rotl(aw+bO+(az&(ax^ay)^ax), n)
			aB = base.I32_rotl(ax+bN+(aA&(az^ay)^ay), a1)
			aC = base.I32_rotl(ay+bM+(aB&(az^aA)^az), j)
			bQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
			bR = *(*int32)(unsafe.Add(a, uint32(c)+56))
			bS = *(*int32)(unsafe.Add(a, uint32(c)+52))
			aD = base.I32_rotl(az+bS+(aC&(aA^aB)^aA), a0)
			G = base.I32_rotl(aA+bR+(aD&(aB^aC)^aB), n)
			H = base.I32_rotl(aB+bQ+(G&(aC^aD)^aC), a1)
			f = 1518500249
			I = base.I32_rotl(bG+aC+(H&(G|aD)|G&aD)+f, j)
			a2 = 5
			J = base.I32_rotl(aD+bH+(I&(G|H)|G&H)+f, a2)
			o = 9
			K = base.I32_rotl(G+bI+(J&(I|H)|I&H)+f, o)
			a3 = 13
			L = base.I32_rotl(H+bM+(K&(J|I)|J&I)+f, a3)
			N = base.I32_rotl(bE+I+(L&(J|K)|J&K)+f, j)
			O = base.I32_rotl(J+bL+(N&(L|K)|L&K)+f, a2)
			P = base.I32_rotl(K+bP+(O&(L|N)|L&N)+f, o)
			Q = base.I32_rotl(L+bS+(P&(O|N)|O&N)+f, a3)
			R = base.I32_rotl(bF+N+(Q&(O|P)|O&P)+f, j)
			S = base.I32_rotl(O+bK+(R&(Q|P)|Q&P)+f, a2)
			T = base.I32_rotl(P+bO+(S&(Q|R)|Q&R)+f, o)
			U = base.I32_rotl(Q+bR+(T&(S|R)|S&R)+f, a3)
			V = base.I32_rotl(bD+R+(U&(S|T)|S&T)+f, j)
			aE = base.I32_rotl(S+bJ+(V&(U|T)|U&T)+f, a2)
			bT = base.I32_rotl(T+bN+(aE&(U|V)|U&V)+f, o)
			bU = base.I32_rotl(U+bQ+(bT&(aE|V)|aE&V)+f, a3)
			b4 = bU ^ bT
			g = 1859775393
			a4 = base.I32_rotl(bG+V+(b4^aE)+g, j)
			a5 = base.I32_rotl(aE+bI+(a4^b4)+g, o)
			a6 = base.I32_rotl(bT+bH+(a5^(a4^bU))+g, n)
			a7 = 15
			a8 = base.I32_rotl(bU+bM+(a5^a4^a6)+g, a7)
			a9 = base.I32_rotl(bF+a4+(a6^a5^a8)+g, j)
			ba = base.I32_rotl(a5+bO+(a6^a8^a9)+g, o)
			bb = base.I32_rotl(a6+bK+(ba^(a8^a9))+g, n)
			bc = base.I32_rotl(a8+bR+(ba^a9^bb)+g, a7)
			bd = base.I32_rotl(bE+a9+(bb^ba^bc)+g, j)
			be = base.I32_rotl(ba+bP+(bb^bc^bd)+g, o)
			bf = base.I32_rotl(bb+bL+(be^(bc^bd))+g, n)
			bg = base.I32_rotl(bc+bS+(be^bd^bf)+g, a7)
			bh = base.I32_rotl(bD+bd+(bf^be^bg)+g, j)
			*(*int32)(unsafe.Add(a, uint32(l0))) = b3 + bh
			bV = base.I32_rotl(be+bN+(bf^bg^bh)+g, o)
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bV + aZ
			b5 = base.I32_rotl(bf+bJ+(bg^bh^bV)+g, n)
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao + b5
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.I32_rotl(bg+bQ+(bV^bh^b5)+g, a7) + F
			an = an - -64
			continue
			break
		}
		bW = an
		b6 = 0
	}
	b7 = l2 - bW
	if b7 != 0 {
		base.MemoryCopy(m, l0+b6+24, l1+bW, b7)
	} else {
	}
	m.StepsLeft = h
	return
}
func Fn5052(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 40
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn5053(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn5053(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+40, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5058(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, l int64
	var f, d, i, c, g, j, k int32
	e = *(*int64)(unsafe.Add(b, uint32(l0)+64))
	h = e + base.I64_extend_i32_u(l2)<<3
	*(*int64)(unsafe.Add(b, uint32(l0)+64)) = h
	f = int32(uint32(base.I32_wrap_i64(e))>>3) & 127
	if uint64(h) < uint64(e) {
		l = *(*int64)(unsafe.Add(b, uint32(l0)+72))
		*(*int64)(unsafe.Add(b, uint32(l0)+72)) = l + 1
	} else {
	}
	d = 128 - f
	if uint32(l2) < uint32(d) {
		g = 0
		j = f
	} else {
		i = l0 + 80
		if d != 0 {
			base.MemoryCopy(m, f+i, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn5059(m, l0, i)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+127) {
				break
			}
			m.StepsLeft = a - 1
			Fn5059(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c + 128
			continue
			break
		}
		g = c
		j = 0
	}
	k = l2 - g
	if k != 0 {
		base.MemoryCopy(m, l0+j+80, l1+g, k)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5084(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 24
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn5085(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn5085(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+24, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5088(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 28
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn5089(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn5089(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+28, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5092(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 40
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn5093(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn5093(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+40, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5096(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, h, i, n, f, d, j, c, g, k, l int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	h = 3
	i = e + l2<<(uint(h)%32)
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = i
	n = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = n + base.B2i32(uint32(i) < uint32(e)) + int32(uint32(l2)>>29)
	f = int32(uint32(e)>>(uint(h)%32)) & 63
	d = 64 - f
	if uint32(l2) < uint32(d) {
		g = 0
		k = f
	} else {
		j = l0 + 48
		if d != 0 {
			base.MemoryCopy(m, f+j, l1, d)
		} else {
		}
		m.StepsLeft = a - 1
		Fn5097(m, l0, j)
		b = m.M
		a = m.StepsLeft
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(c+63) {
				break
			}
			m.StepsLeft = a - 1
			Fn5097(m, l0, l1+c)
			b = m.M
			a = m.StepsLeft
			c = c - -64
			continue
			break
		}
		g = c
		k = 0
	}
	l = l2 - g
	if l != 0 {
		base.MemoryCopy(m, l0+k+48, l1+g, l)
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5151(m *base.Module, l0 int32, l1 int32) {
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
func Fn5153(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, u, d, c, g, v, R, S, T, U, V, W, X, Y, e int32
	var w, f, Z, x, n, aa, y, o, ab, z, p, ac, A, q, ad, B int32
	var r, ae, C, D, af, s, E, ag, F, G, i, ah, t, ai, aj, h int32
	var H, I, ak, J, K, j, L, al int32
	var N, O, P, Q int64
	if l1 != 0 {
		goto j
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	m.StepsLeft = b
	return
j:
	k = 8511219
	l = 4
	u = 0
	d = 5381
	c = u
	g = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = l + g
	if 8 <= uint32(v) {
		goto l
	}
	f = k - g
	switch v - 1 {
	case 0:
		goto m
	case 1:
		B = d
		r = f
		goto c
	case 2:
		goto n
	case 3:
		z = d
		p = f
		goto d
	case 4:
		goto o
	case 5:
		x = d
		n = f
		goto e
	case 6:
		goto p
	default:
		s = d
	}
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = E + (ag|s)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == -1 {
		goto s
	}
	i = G + E
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ah != s|-2147483648 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ai != l {
		goto b
	}
	m.StepsLeft = b - 1
	aj = Fn6410(m, t+16, k, l)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		h = i
		goto f
	}
b:
	F = i + 12
	goto r
t:
	if h != 0 {
		goto u
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto a
l:
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[176]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[181]))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[182]))))
	e = 33
	w = 8
	d = R + (S+(T+(U+(V+(W+(X+(Y+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + w
	g = g - w
	goto k
g:
	af = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	s = af + C*33
	goto q
c:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	C = ae + B*33
	D = r + 1
	goto g
h:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	B = ad + A*33
	r = q + 1
	goto c
d:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	A = ac + z*33
	q = p + 1
	goto h
i:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	z = ab + y*33
	p = o + 1
	goto d
e:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	y = aa + x*33
	o = n + 1
	goto i
p:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[182]))))
	x = Z + d*33
	n = k - g + 1
	goto e
m:
	C = d
	D = f
	goto g
n:
	A = d
	q = f
	goto h
o:
	y = d
	o = f
	goto i
f:
	goto t
s:
	h = 0
	goto f
u:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if H == 10 {
		goto v
	}
	J = h
	K = H
w:
	if K == 4 {
		goto x
	}
	L = 0
	m.StepsLeft = b - 1
	Fn6185(m, L, 8192, 8566735, L)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto y
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto a
v:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	J = I + 8
	K = ak
	goto w
x:
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto a
y:
	m.StepsLeft = b
	return
}
func Fn5157(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, t, d, c, g, u, R, S, T, U, V, W, X, Y, e int32
	var v, f, Z, w, l, aa, x, n, ab, y, o, ac, z, p, ad, A int32
	var q, ae, B, C, af, r, D, ag, E, F, i, ah, s, ai, aj, h int32
	var G, H, ak, I, J, K, al int32
	var L, N, O, P, Q int64
	if l1 != 0 {
		goto j
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	m.StepsLeft = b
	return
j:
	j = 8511219
	k = 4
	t = 0
	d = 5381
	c = t
	g = t
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = k + g
	if 8 <= uint32(u) {
		goto l
	}
	f = j - g
	switch u - 1 {
	case 0:
		goto m
	case 1:
		A = d
		q = f
		goto c
	case 2:
		goto n
	case 3:
		y = d
		o = f
		goto d
	case 4:
		goto o
	case 5:
		w = d
		l = f
		goto e
	case 6:
		goto p
	default:
		r = d
	}
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = D + (ag|r)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto s
	}
	i = F + D
	ah = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ah != r|-2147483648 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ai != k {
		goto b
	}
	m.StepsLeft = b - 1
	aj = Fn6410(m, s+16, j, k)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		h = i
		goto f
	}
b:
	E = i + 12
	goto r
t:
	if h != 0 {
		goto u
	}
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto a
l:
	R = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[176]))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[181]))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[182]))))
	e = 33
	v = 8
	d = R + (S+(T+(U+(V+(W+(X+(Y+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + v
	g = g - v
	goto k
g:
	af = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	r = af + B*33
	goto q
c:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	B = ae + A*33
	C = q + 1
	goto g
h:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	A = ad + z*33
	q = p + 1
	goto c
d:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	z = ac + y*33
	p = o + 1
	goto h
i:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	y = ab + x*33
	o = n + 1
	goto d
e:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	x = aa + w*33
	n = l + 1
	goto i
p:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[182]))))
	w = Z + d*33
	l = j - g + 1
	goto e
m:
	B = d
	C = f
	goto g
n:
	z = d
	p = f
	goto h
o:
	x = d
	n = f
	goto i
f:
	goto t
s:
	h = 0
	goto f
u:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if G == 10 {
		goto v
	}
	I = h
	J = G
w:
	if J == 4 {
		goto x
	}
	K = 0
	m.StepsLeft = b - 1
	Fn6185(m, K, 8192, 8566735, K)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto y
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto a
v:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	I = H + 8
	J = ak
	goto w
x:
	L = int64(*(*int32)(unsafe.Add(a, uint32(I))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto a
y:
	m.StepsLeft = b
	return
}
func Fn5178(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, c, u, d, f, k, l, n, N, v, w, o, x, y, g, e int32
	var z, A, p, B, C, h, D, E, O, q, F, P, r, s, i, j int32
	var G, H, t int32
	var Q, I, J, R, S, T, K int64
	L = m.G0
	c = L + -64
	m.G0 = c
	u = 64
	base.MemoryCopy(m, l0, l1, u)
	d = *(*int32)(unsafe.Add(b, uint32(l1)+512))
	if uint32(u) <= uint32(d) {
		f = *(*int32)(unsafe.Add(b, uint32(l1)+520))
		*(*int32)(unsafe.Add(b, uint32(c))) = f
		k = *(*int32)(unsafe.Add(b, uint32(l1)+536))
		l = l1 + 256
		n = int32(uint32(d-1) >> 6)
		N = *(*int32)(unsafe.Add(b, uint32(l1)+540))
		v = l2 + f<<3
		w = k - f
		if uint32(n) < uint32(w) {
			C = l
			h = n
			D = v
			E = f
		} else {
			o = l
			x = n
			y = v
			g = w
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				m.StepsLeft = a - 1
				Fn5189(m, l0, o, y, g)
				b = m.M
				a = m.StepsLeft
				e = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if e != 64 {
						z = l0 + e
						Q = *(*int64)(unsafe.Add(b, uint32(l2+N+e)))
						I = *(*int64)(unsafe.Add(b, uint32(z)))
						*(*int64)(unsafe.Add(b, uint32(z))) = (Q ^ int64(uint64(I)>>47) ^ I) * 2654435761
						e = e + 8
						continue
					}
					break
					break
				}
				A = o + g<<6
				p = x - g
				if uint32(k) <= uint32(p) {
					o = A
					x = p
					y = l2
					g = k
					continue
				}
				break
				break
			}
			B = 0
			*(*int32)(unsafe.Add(b, uint32(c))) = B
			C = A
			h = p
			D = l2
			E = B
		}
		if h != 0 {
			m.StepsLeft = a - 1
			Fn5189(m, l0, C, D, h)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(c))) = h + E
		} else {
		}
		O = *(*int32)(unsafe.Add(b, uint32(l1)+512))
		F = l + O + -64
	} else {
		q = 64 - d
		if q != 0 {
			base.MemoryCopy(m, c, l1+d+448, q)
		} else {
		}
		if d != 0 {
			base.MemoryCopy(m, q+c, l1+256, d)
		} else {
		}
		F = c
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)+540))
	r = F
	s = l2 + P - 7
	i = l0
	j = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if j != 8 {
			G = 1
			H = l0 + (j^G)<<3
			J = *(*int64)(unsafe.Add(b, uint32(r)))
			R = *(*int64)(unsafe.Add(b, uint32(H)))
			*(*int64)(unsafe.Add(b, uint32(H))) = J + R
			S = *(*int64)(unsafe.Add(b, uint32(i)))
			T = *(*int64)(unsafe.Add(b, uint32(s)))
			K = J ^ T
			*(*int64)(unsafe.Add(b, uint32(i))) = S + K&4294967295*int64(uint64(K)>>32)
			t = 8
			r = r + t
			s = s + t
			i = i + t
			j = j + G
			continue
		}
		break
		break
	}
	m.G0 = c - -64
	m.StepsLeft = a
	return
}
func Fn5182(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var b int64
	var c int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = base.B2i32(l1 != b)
	c = l3 + -64
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = int32(uint32(c) >> 3)
	return
}
func Fn5251(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, f, B, C, D, E, F, G, c, H, i, I, j, J, p, k int32
	var K, l, d, q, r, s, t, n, u, v, w, o, x, y, L, g int32
	var e, h, N, z, O, P, Q, R int32
	_ = Q
	A = m.G0
	f = A - 16
	m.G0 = f
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	E = Fn4411(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	G = *(*int32)(unsafe.Add(a, uint32(D-16)))
	c = *(*int32)(unsafe.Add(a, uint32(G)))
	if c&3 == 0 {
		d = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if H == 0 {
		goto e
	}
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I == 0 {
		g = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if J == 0 {
		g = j
		goto b
	}
	p = 3
	k = c + p
	if k&p == 0 {
		d = k
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if K == 0 {
		g = k
		goto b
	}
	l = c + 4
	if l&3 != 0 {
		g = l
		goto b
	}
	d = l
a:
	q = d - 5
	r = d - 4
f:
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
		goto f
	}
	w = t
	o = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 1
	y = w + x
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if L != 0 {
		w = y
		o = o + x
		goto g
	}
	g = y
b:
	e = g - c
h:
	m.StepsLeft = b - 1
	h = Fn4878(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	z = h + 16
	if e != 0 {
		goto i
	}
j:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e+z))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Q = Fn4449(m, P, 8446913, 4, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
k:
	m.G0 = f + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		goto k
	}
c:
	m.StepsLeft = b
	return
e:
	e = 0
	goto h
i:
	base.MemoryCopy(m, z, c, e)
	goto j
}
func Fn5263(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, h, r, i, s, j, t, u, c, v, d, k, e, w, f int32
	var x, y, l, z, n, o, p, A int32
	_, _ = t, x
	if l1&128 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = q << 2
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto c
	}
	j = g
d:
	m.StepsLeft = b - 1
	t = Fn4910(m, l0, j, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
e:
	c = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if v <= c {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = k + 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(w) {
		n = d
		o = e
		p = k
		goto h
	}
	f = e
i:
	m.StepsLeft = b - 1
	x = Fn4910(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = l
	o = f
	p = z
h:
	*(*int32)(unsafe.Add(a, uint32(n+p)+16)) = 538976288
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	c = c + 1
	goto f
a:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = r + g
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(s) {
		goto e
	}
	j = i
	goto d
b:
	m.StepsLeft = b
	return
g:
	f = 4
	goto i
}
func Fn5282(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, p, F, c, G, H, I, i, J, j, K, q, k, L, l int32
	var e, r, s, t, u, n, v, w, x, o, y, z, N, g, f, h int32
	var O, A, P, B int32
	var C, D int64
	E = m.G0
	d = E - 32
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(p) <= 11 {
		goto e
	}
	c = 8436718
f:
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if C == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if D == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d+16))) = D
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	G = Fn4353(m, 0, 8397457, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	B = G
g:
	m.G0 = d + 32
	m.StepsLeft = b
	return B
e:
	F = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[183])))
	c = F
	goto f
c:
	if c&3 == 0 {
		e = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I == 0 {
		goto h
	}
	i = c + 1
	if i&3 == 0 {
		e = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if J == 0 {
		g = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		e = j
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if K == 0 {
		g = j
		goto b
	}
	q = 3
	k = c + q
	if k&q == 0 {
		e = k
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L == 0 {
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
	r = e - 5
	s = e - 4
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
	g = z
b:
	f = g - c
k:
	m.StepsLeft = b - 1
	h = Fn4878(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	A = h + 16
	if f != 0 {
		goto l
	}
m:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(f+A))) = uint8(P)
	B = h
	goto g
d:
	m.StepsLeft = b
	return 0
h:
	f = 0
	goto k
l:
	base.MemoryCopy(m, A, c, f)
	goto m
}
func Fn5319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, e, c, l, n, o, f, g, d, p, q, h int32
	_ = j
	i = *(*int32)(unsafe.Add(a, _consts[184]))
	m.StepsLeft = b - 1
	j = Fn707(m, l0, i)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn4855(m)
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
func Fn5331(m *base.Module, l0 int32, l1 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	k = Fn698(m, i, 8536661, c)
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
	r = *(*int32)(unsafe.Add(a, _consts[185]))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	goto d
e:
	m.StepsLeft = b - 1
	Fn4552(m, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5374(m *base.Module, l0 int32, l1 int32) {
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
	g = Fn5373(m, c)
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
	Fn659(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if e != 0 {
		goto i
	}
j:
	f = 0
	m.StepsLeft = b - 1
	Fn4376(m, f, 8410204, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = *(*int32)(unsafe.Add(a, _consts[186]))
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
func Fn5379(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, n, e, f, o, p, g, q, r, s, h, i, t int32
	var d, u int32
	var v int64
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(b, uint32(n-16)))
	if e == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	r = Fn4411(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	i = h + 4
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	d = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i+t<<3) <= uint32(d) {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(d)))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = v
	m.StepsLeft = a - 1
	Fn5377(m, l1, c+8)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	d = d + 8
	goto f
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
e:
	f = *(*int32)(unsafe.Add(b, _consts[2]))
	if f != 0 {
		goto g
	}
c:
	g = 0
	m.StepsLeft = a - 1
	Fn4376(m, g, 8410204, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
g:
	o = *(*int32)(unsafe.Add(b, uint32(f)+16))
	p = *(*int32)(unsafe.Add(b, _consts[186]))
	if o == p {
		goto a
	}
	goto c
	goto c
}
func Fn5401(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4376(m, f, 8410204, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[186]))
	if l == n {
		goto a
	}
	goto h
i:
	s = *(*int64)(unsafe.Add(a, uint32(g-16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b - 1
	Fn5355(m, c+8, l1, 1)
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
func Fn5403(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	m.StepsLeft = b - 1
	Fn4376(m, f, 8410204, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = *(*int32)(unsafe.Add(a, _consts[186]))
	if l == n {
		goto a
	}
	goto h
i:
	s = *(*int64)(unsafe.Add(a, uint32(g-16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	m.StepsLeft = b - 1
	Fn5355(m, c+8, l1, 1)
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
func Fn5409(m *base.Module, l0 int32, l1 int32) {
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
	Fn5337(m, v, e, 0, l1)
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
	Fn659(m)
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
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4376(m, h, 8410204, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = *(*int32)(unsafe.Add(a, _consts[186]))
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
	s = *(*int32)(unsafe.Add(a, _consts[186]))
	m.StepsLeft = b - 1
	t = Fn519(m, s, 0, 8483132, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5460(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, d, l, e, n, o, f, g, p, c, q, r, h int32
	_ = j
	i = *(*int32)(unsafe.Add(a, _consts[187]))
	m.StepsLeft = b - 1
	j = Fn707(m, l2, i)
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
func Fn5472(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn698(m, v, 8447686, c)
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
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if j != 0 {
		goto h
	}
i:
	k = 0
	m.StepsLeft = b - 1
	Fn4376(m, k, 8410204, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	A = *(*int32)(unsafe.Add(a, _consts[186]))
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
func Fn5474(m *base.Module, l0 int32, l1 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[186]))
	m.StepsLeft = b - 1
	u = Fn519(m, t, 0, 8434308, d)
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
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	m.StepsLeft = b - 1
	Fn4376(m, g, 8410204, g)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	k = *(*int32)(unsafe.Add(a, _consts[186]))
	if j == k {
		goto a
	}
	goto g
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
c:
	m.StepsLeft = b - 1
	w = Fn707(m, l1, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5493(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(b, _consts[188]))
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
	Fn659(m)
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
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if j != 0 {
		goto l
	}
m:
	k = 0
	m.StepsLeft = a - 1
	Fn4376(m, k, 8410204, k)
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
	z = *(*int32)(unsafe.Add(b, _consts[186]))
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
func Fn5550(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, o, p, F, G, q, H, c, I, h, J, i, K, r int32
	var j, L, k, d, s, t, u, v, l, w, x, y, n, z, A, N int32
	var f, e, g, O, B, P int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if o == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I == 0 {
		goto f
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
a:
	s = d - 5
	t = d - 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	l = t + u
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = l
		goto g
	}
	y = v
	n = l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 0 {
		y = A
		n = n + z
		goto h
	}
	f = A
b:
	e = f - c
i:
	m.StepsLeft = b - 1
	g = Fn4878(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(P)
l:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if p != 0 {
		goto m
	}
n:
	q = 0
	m.StepsLeft = b - 1
	Fn4376(m, q, 8410204, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = b
	return
m:
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = *(*int32)(unsafe.Add(a, _consts[186]))
	if F == G {
		goto l
	}
	goto n
f:
	e = 0
	goto i
j:
	base.MemoryCopy(m, B, c, e)
	goto k
}
func Fn5551(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, o, p, F, G, q, H, c, I, h, J, i, K, r int32
	var j, L, k, d, s, t, u, v, l, w, x, y, n, z, A, N int32
	var f, e, g, O, B, P int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if o == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if c == 0 {
		goto f
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I == 0 {
		goto g
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
a:
	s = d - 5
	t = d - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	l = t + u
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = l
		goto h
	}
	y = v
	n = l
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 0 {
		y = A
		n = n + z
		goto i
	}
	f = A
b:
	e = f - c
j:
	m.StepsLeft = b - 1
	g = Fn4878(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if e != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(P)
m:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if p != 0 {
		goto n
	}
o:
	q = 0
	m.StepsLeft = b - 1
	Fn4376(m, q, 8410204, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = b
	return
n:
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = *(*int32)(unsafe.Add(a, _consts[186]))
	if F == G {
		goto m
	}
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
g:
	e = 0
	goto j
k:
	base.MemoryCopy(m, B, c, e)
	goto l
}
func Fn5563(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, o, p, F, G, q, H, c, I, h, J, i, K, r int32
	var j, L, k, d, s, t, u, v, l, w, x, y, n, z, A, N int32
	var f, e, g, O, B, P int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if o == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c&3 == 0 {
		d = c
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if I == 0 {
		goto f
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if J == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
		f = j
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		f = k
		goto b
	}
	d = k
a:
	s = d - 5
	t = d - 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	l = t + u
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = l
		goto g
	}
	y = v
	n = l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 0 {
		y = A
		n = n + z
		goto h
	}
	f = A
b:
	e = f - c
i:
	m.StepsLeft = b - 1
	g = Fn4878(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(P)
l:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = b
		return
	}
c:
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if p != 0 {
		goto m
	}
n:
	q = 0
	m.StepsLeft = b - 1
	Fn4376(m, q, 8410204, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	m.StepsLeft = b
	return
m:
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = *(*int32)(unsafe.Add(a, _consts[186]))
	if F == G {
		goto l
	}
	goto n
f:
	e = 0
	goto i
j:
	base.MemoryCopy(m, B, c, e)
	goto k
}
func Fn5582(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn698(m, z, 8533551, d)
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
	L = Fn6410(m, f+16, c+16, u)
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
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if o != 0 {
		goto n
	}
o:
	p = 0
	m.StepsLeft = b - 1
	Fn4376(m, p, 8410204, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
n:
	D = *(*int32)(unsafe.Add(a, uint32(o)+16))
	E = *(*int32)(unsafe.Add(a, _consts[186]))
	if D == E {
		goto a
	}
	goto o
g:
	m.StepsLeft = b - 1
	G = Fn4391(m, c)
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
func Fn5584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		e = 11301224
	} else {
		e = 11301220
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	l = Fn707(m, l3, k)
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
func Fn5595(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, c, n, h, o, p, q, i, f, d, g, r, e, s int32
	var t int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-32)))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+72))
	switch n {
	case 0, 3:
		goto a
	default:
	}
	p = *(*int32)(unsafe.Add(a, _consts[189]))
	if c != p {
		goto d
	}
	i = l0
e:
	f = i
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if d == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		f = d
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if r == 1 {
		f = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
h:
	m.StepsLeft = b
	return
a:
	h = 0
	m.StepsLeft = b - 1
	Fn4376(m, h, 8504186, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+180))
	i = q
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5622(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn698(m, n, 8389056, c)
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
	d = Fn5618(m, g, q, r, g, l1)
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
func Fn5637(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, b, k, e, l, n, f, g, o, p, h, i, q, r int32
	d = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	k = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	m.StepsLeft = c - 1
	l = Fn698(m, e, 8543707, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == -1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto c
	}
	h = g
d:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn5638(m, l0+16, f-56, q, i, base.B2i32(h == 1))
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(f-4))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = p
	goto d
}
func Fn5703(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, g, h, q, r, i, s, t, c, u, j, k, l, v int32
	var e, n, w, d, x int32
	var y int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-88)))
	if g == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f-84)))
	i = *(*int32)(unsafe.Add(a, uint32(g+r*40)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+64))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.StepsLeft = b - 1
	c = m.T0[t].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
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
	Fn659(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	h = 0
	m.StepsLeft = b - 1
	Fn4376(m, h, 8509431, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j&65280 == 0 {
		d = c
		goto b
	}
	if j&255 == 10 {
		goto g
	}
	e = c
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
	d = e
b:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l1))) = y
	goto f
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = k + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if v == 0 {
		d = l
		goto b
	}
	e = l
	goto h
}
func Fn5708(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	Fn4376(m, h, 8509431, h)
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
func Fn5717(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn698(m, k, 8533551, c)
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
	Fn4832(m, d)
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
	Fn6435(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	goto g
}
func Fn5734(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	Fn4376(m, g, 8509431, g)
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
func Fn5745(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn112(m, n, o, e, 8459079, 11, c, e, e, e)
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
	Fn754(m, d-40, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(b, uint32(t)+16))
	m.StepsLeft = a - 1
	v = Fn708(m, l1, u, 2, c, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4552(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4552(m, g)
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
	Fn659(m)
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
	Fn4376(m, f, 8509431, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5788(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	Fn4376(m, g, 8509431, g)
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
func Fn5794(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[190]))
	e = 0
	m.StepsLeft = b - 1
	t = Fn708(m, g, s, e, e, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[190]))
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
	Fn659(m)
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
	n = *(*int32)(unsafe.Add(a, _consts[191]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = *(*int32)(unsafe.Add(a, _consts[192]))
	m.StepsLeft = b - 1
	q = Fn519(m, p, 0, 8495712, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5798(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, c, p, g, q, r, s, h, t, e, i, j, k, u, f int32
	var l, v, d, w int32
	var x int64
	_ = r
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if p == -1 {
		goto d
	}
	m.StepsLeft = b - 1
	r = Fn5731(m, c-120, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = c - 80
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn659(m)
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
	Fn4376(m, g, 8509431, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	e = c - 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&65280 == 0 {
		d = e
		goto b
	}
	if i&255 == 10 {
		goto f
	}
	f = e
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
	d = f
b:
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	k = j + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if u == 0 {
		d = k
		goto b
	}
	f = k
	goto g
}
func Fn5807(m *base.Module, l0 int32, l1 int32) {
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
	Fn661(m, k, l, 0, n, j)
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
	B = Fn5803(m, c, 3416, o)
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
	Fn660(m, g, g)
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
	w = *(*int32)(unsafe.Add(a, _consts[188]))
	m.StepsLeft = b - 1
	x = Fn4620(m, v, w)
	a = m.M
	b = m.StepsLeft
	i = x
	goto f
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	p = A + 24
	goto j
}
func Fn5809(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var f, a, g, d, h, i, j, k, l, n, o, p, q int32
	var e int64
	f = m.G0
	a = f - 112
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 24 | 4
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e
	d = a + 32
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 0
	h = *(*int32)(unsafe.Add(b, _consts[188]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 108
	m.StepsLeft = c - 1
	i = Fn698(m, g, 8580039, a)
	b = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	n = Fn5803(m, l, 3417, a+24)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn697(m, d)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	q = *(*int32)(unsafe.Add(b, uint32(a)+24))
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
b:
	m.G0 = a + 112
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn697(m, d)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, g, p, B, C, q, D, E, r, F, h, G, H, s, t int32
	var I, J, i, j, K, u, k, v, d, e, L, w, N, O, x, l int32
	var y, n, o, z, P, Q, R, S, T, U, f int32
	_ = I
	A = m.G0
	c = A - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(g-88)))
	if p == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(g-84)))
	m.StepsLeft = b - 1
	r = Fn4334(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if r != 0 {
		f = r
		goto a
	}
	h = p + E*40
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	s = H + 44
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto g
	}
	i = t
h:
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	K = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = *(*int32)(unsafe.Add(a, uint32(j+(K|i)<<2)))
	if u == -1 {
		goto c
	}
	k = u + j
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v == l1 {
		n = k
		goto d
	}
	d = k
	e = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(L != i) != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w != N {
		goto e
	}
	m.StepsLeft = b - 1
	O = Fn6410(m, e+16, l1+16, w)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		n = d
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == -1 {
		goto c
	}
	l = x + j
	y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if y != l1 {
		d = l
		e = y
		goto i
	}
	n = l
d:
	o = n
j:
	if o == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	f = T
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
f:
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	q = 0
	m.StepsLeft = b - 1
	Fn4376(m, q, 8391820, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		f = q
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	I = Fn4391(m, l1)
	a = m.M
	b = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = J
	goto h
c:
	o = 0
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	P = *(*int32)(unsafe.Add(a, uint32(z)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+60))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	f = R
	goto a
}
func Fn5815(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, e, c, f, l, g, d, h, n, i, o, p int32
	m.StepsLeft = a - 1
	Fn5696(m, l0-88)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4266(m, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = -32
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == -8 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0+e)))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if h&64 != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	i = n - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn4832(m, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	e = e + 4
	goto d
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
e:
	c = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	if c == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if f&64 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	g = l - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	if g != 0 {
		goto c
	}
	if f&128 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn6435(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn5846(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, D, c, o, E, F, G, H, p, I, d, J, g, K, h, L int32
	var q, i, N, j, e, r, s, t, u, k, v, w, x, l, y, z int32
	var O, f, A, P, Q, B, R, S, C int32
	n = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	F = Fn698(m, E, 8412359, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F == -1 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(o-4128)))
	if H == 0 {
		goto e
	}
	d = o - 4104
	if d&3 == 0 {
		e = d
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if J == 0 {
		goto f
	}
	g = d + 1
	if g&3 == 0 {
		e = g
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if K == 0 {
		f = g
		goto b
	}
	h = d + 2
	if h&3 == 0 {
		e = h
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if L == 0 {
		f = h
		goto b
	}
	q = 3
	i = d + q
	if i&q == 0 {
		e = i
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if N == 0 {
		f = i
		goto b
	}
	j = d + 4
	if j&3 != 0 {
		f = j
		goto b
	}
	e = j
a:
	r = e - 5
	s = e - 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	u = r + t
	k = s + t
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = k
		goto g
	}
	x = u
	l = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if O != 0 {
		x = z
		l = l + y
		goto h
	}
	f = z
b:
	A = f - d
i:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	B = Fn1448(m, d, A, P, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	S = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if S&64 != 0 {
		goto j
	}
	C = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	p = 0
	m.StepsLeft = b - 1
	Fn4376(m, p, 8500850, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	goto d
f:
	A = 0
	goto i
j:
	C = 6
	goto k
}
func Fn5851(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, c, e, j, g, k, l, d, n, o, p, q, f, r, s int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = c - 4168
	j = *(*int32)(unsafe.Add(a, uint32(c-4144)))
	g = j & 240
	if g != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	p = Fn5849(m, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	f = 0
	m.StepsLeft = b - 1
	Fn5852(m, f, e, f, f, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn659(m)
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
b:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
d:
	if g != 32 {
		goto e
	}
	m.StepsLeft = b - 1
	k = Fn5849(m, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-4152)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if n&64 == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn5915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	o = Fn5916(m, l0, h, h)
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
	v = Fn4887(m, k+16, l)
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
	n = Fn3014(m, z, l1, l2, l3, l, v)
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
	Fn4552(m, l0+56)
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
	B = Fn3015(m)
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
func Fn5919(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn4411(m)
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
	Fn723(m, l1, c+14)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn723(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn723(m, l1, c+10)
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
	Fn659(m)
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
func Fn5928(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn698(m, k, 8465849, c)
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
	d = Fn3035(m, e, g)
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
	Fn4376(m, f, 8500850, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	Fn668(m, 1, 8566837, 0)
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
func Fn5932(m *base.Module, l0 int32, l1 int32) {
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
	Fn659(m)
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
	Fn4376(m, f, 8500850, f)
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
	s = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	n = Fn5898(m, e, d-4168)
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
func Fn5946(m *base.Module, l0 int32) int32 {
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
	r = Fn5849(m, c)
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
	Fn5852(m, g, c, g, g, f)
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
	l = Fn5849(m, c)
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
func Fn5947(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, C, c, D, i, E, j, F, q, k, G, n, d, r, s, t int32
	var u, o, v, w, x, p, y, z, H, f, e, g, I, A, J, K int32
	var L, l, N, O, B int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if C&3840 == 256 {
		goto d
	}
	m.StepsLeft = b - 1
	K = Fn5849(m, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if K == -1 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if N&64 != 0 {
		B = 6
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
g:
	B = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
e:
	m.StepsLeft = b
	return
d:
	c = h - -64
	if c&3 == 0 {
		d = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if D == 0 {
		goto h
	}
	i = c + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if E == 0 {
		f = i
		goto b
	}
	j = c + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if F == 0 {
		f = j
		goto b
	}
	q = 3
	k = c + q
	if k&q == 0 {
		d = k
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if G == 0 {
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
	r = d - 5
	s = d - 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 4
	u = r + t
	o = s + t
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = o
		goto i
	}
	x = u
	p = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if H != 0 {
		x = z
		p = p + y
		goto j
	}
	f = z
b:
	e = f - c
k:
	m.StepsLeft = b - 1
	g = Fn4878(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	A = g + 16
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e+A))) = uint8(J)
	goto g
h:
	e = 0
	goto k
c:
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, A, c, e)
	goto m
}
func Fn5948(m *base.Module, l0 int32) {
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
	Fn5833(m, c)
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
	Fn4832(m, d)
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
	Fn6435(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	m.StepsLeft = b - 1
	Fn4552(m, l0+72)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto k
}
func Fn5987(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, V, K, c, j, L, k, W, v, l, X, Y, w, n, Z, aa int32
	var o, x, e, y, ab, N, p, z, ac, ad, q, A, ae, af, r, O int32
	var s, ag, B, ah, d, ai, P, aj, ak, i, al, am, Q, an, ao, ap int32
	var f, g, C, aq, R, t, D, ar, as, u, E, at, au, h, F, G int32
	var S, av, aw, H, I, T, ax, ay, J int32
	U = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if U != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = K + -64
	j = K - 16
	L = 0
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if W&4 != 0 {
		goto o
	}
	w = 8
	n = L
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == k {
		o = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z+w))))
	if aa != 0 {
		goto q
	}
	w = w + 24
	n = n + 1
	goto p
b:
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(e) < uint32(x) {
		goto r
	}
	y = e
s:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+8))
	N = ab & 4
	if N != 0 {
		goto t
	}
	q = e
	A = e*24 + 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == y {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae+A))))
	if af != 0 {
		r = q
		goto h
	}
	q = q + 1
	A = A + 24
	goto u
a:
	*(*int32)(unsafe.Add(b, uint32(j))) = o
	goto g
o:
	v = 8
	l = L
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == k {
		o = k
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X+v))))
	if Y == 0 {
		v = v + 16
		l = l + 1
		goto v
	}
	o = l
	goto a
q:
	o = n
	goto a
e:
	if s != 0 {
		goto w
	}
	B = 0
x:
	if B == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, _consts[2]))
	if ah != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(B)))
	ai = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = ai + 1
	P = *(*int32)(unsafe.Add(b, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(b, uint32(P)+244))
	ak = *(*int32)(unsafe.Add(b, uint32(aj)+20))
	i = 0
	m.StepsLeft = a - 1
	Fn3112(m, ak, d, P, i, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(d)))
	Q = am - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = Q
	if Q == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if ao&-1008 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4535(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
i:
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	g = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(g) < uint32(f) {
		goto z
	}
	C = g
A:
	aq = *(*int32)(unsafe.Add(b, uint32(c)+8))
	R = aq & 4
	if R != 0 {
		goto B
	}
	u = g
	E = g*24 + 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == C {
		goto f
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)+16))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at+E))))
	if au != 0 {
		h = u
		goto j
	}
	u = u + 1
	E = E + 24
	goto C
r:
	y = x
	goto s
d:
	s = 0
	goto e
h:
	if uint32(x) <= uint32(r) {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if N != 0 {
		goto D
	}
	s = O + r*24
	goto e
t:
	p = e
	z = e<<4 | 8
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == y {
		goto d
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac+z))))
	if ad != 0 {
		r = p
		goto h
	}
	p = p + 1
	z = z + 16
	goto E
D:
	s = O + r<<4
	goto e
w:
	ag = *(*int32)(unsafe.Add(b, uint32(s)))
	B = ag
	goto x
y:
	m.StepsLeft = a - 1
	Fn4275(m, d)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	goto i
k:
	goto g
z:
	C = f
	goto A
f:
	goto k
j:
	if uint32(f) <= uint32(h) {
		goto f
	}
	if R != 0 {
		goto F
	}
	H = h
	I = h*24 + 32
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == f-1 {
		goto l
	}
	T = H + 1
	ax = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ax+I))))
	if ay == 0 {
		H = T
		I = I + 24
		goto G
	}
	J = T
m:
	*(*int32)(unsafe.Add(b, uint32(j))) = J
	goto k
B:
	t = g
	D = g<<4 | 8
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == C {
		goto f
	}
	ar = *(*int32)(unsafe.Add(b, uint32(c)+16))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar+D))))
	if as != 0 {
		h = t
		goto j
	}
	t = t + 1
	D = D + 16
	goto H
l:
	J = f
	goto m
F:
	F = h
	G = h<<4 + 24
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == f-1 {
		goto l
	}
	S = F + 1
	av = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(av+G))))
	if aw == 0 {
		F = S
		G = G + 16
		goto I
	}
	J = S
	goto m
}
func Fn5988(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, V, K, c, j, L, k, W, v, l, X, Y, w, n, Z, aa int32
	var o, x, e, y, ab, N, p, z, ac, ad, q, A, ae, af, r, O int32
	var s, ag, B, ah, d, ai, P, aj, ak, i, al, am, Q, an, ao, ap int32
	var f, g, C, aq, R, t, D, ar, as, u, E, at, au, h, F, G int32
	var S, av, aw, H, I, T, ax, ay, J int32
	U = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if U != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = K + -64
	j = K - 16
	L = 0
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if W&4 != 0 {
		goto o
	}
	w = 8
	n = L
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == k {
		o = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z+w))))
	if aa != 0 {
		goto q
	}
	w = w + 24
	n = n + 1
	goto p
b:
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(e) < uint32(x) {
		goto r
	}
	y = e
s:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+8))
	N = ab & 4
	if N != 0 {
		goto t
	}
	q = e
	A = e*24 + 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == y {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae+A))))
	if af != 0 {
		r = q
		goto h
	}
	q = q + 1
	A = A + 24
	goto u
a:
	*(*int32)(unsafe.Add(b, uint32(j))) = o
	goto g
o:
	v = 8
	l = L
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == k {
		o = k
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+16))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X+v))))
	if Y == 0 {
		v = v + 16
		l = l + 1
		goto v
	}
	o = l
	goto a
q:
	o = n
	goto a
e:
	if s != 0 {
		goto w
	}
	B = 0
x:
	if B == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, _consts[2]))
	if ah != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(B)))
	ai = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = ai + 1
	P = *(*int32)(unsafe.Add(b, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(b, uint32(P)+244))
	ak = *(*int32)(unsafe.Add(b, uint32(aj)+16))
	i = 0
	m.StepsLeft = a - 1
	Fn3112(m, ak, d, P, i, i, i, i, i)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(d)))
	Q = am - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = Q
	if Q == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if ao&-1008 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4535(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
i:
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	g = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(g) < uint32(f) {
		goto z
	}
	C = g
A:
	aq = *(*int32)(unsafe.Add(b, uint32(c)+8))
	R = aq & 4
	if R != 0 {
		goto B
	}
	u = g
	E = g*24 + 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == C {
		goto f
	}
	at = *(*int32)(unsafe.Add(b, uint32(c)+16))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at+E))))
	if au != 0 {
		h = u
		goto j
	}
	u = u + 1
	E = E + 24
	goto C
r:
	y = x
	goto s
d:
	s = 0
	goto e
h:
	if uint32(x) <= uint32(r) {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if N != 0 {
		goto D
	}
	s = O + r*24
	goto e
t:
	p = e
	z = e<<4 | 8
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p == y {
		goto d
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac+z))))
	if ad != 0 {
		r = p
		goto h
	}
	p = p + 1
	z = z + 16
	goto E
D:
	s = O + r<<4
	goto e
w:
	ag = *(*int32)(unsafe.Add(b, uint32(s)))
	B = ag
	goto x
y:
	m.StepsLeft = a - 1
	Fn4275(m, d)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	goto i
k:
	goto g
z:
	C = f
	goto A
f:
	goto k
j:
	if uint32(f) <= uint32(h) {
		goto f
	}
	if R != 0 {
		goto F
	}
	H = h
	I = h*24 + 32
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H == f-1 {
		goto l
	}
	T = H + 1
	ax = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ax+I))))
	if ay == 0 {
		H = T
		I = I + 24
		goto G
	}
	J = T
m:
	*(*int32)(unsafe.Add(b, uint32(j))) = J
	goto k
B:
	t = g
	D = g<<4 | 8
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == C {
		goto f
	}
	ar = *(*int32)(unsafe.Add(b, uint32(c)+16))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar+D))))
	if as != 0 {
		h = t
		goto j
	}
	t = t + 1
	D = D + 16
	goto H
l:
	J = f
	goto m
F:
	F = h
	G = h<<4 + 24
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == f-1 {
		goto l
	}
	S = F + 1
	av = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(av+G))))
	if aw == 0 {
		F = S
		G = G + 16
		goto I
	}
	J = S
	goto m
}
func Fn6013(m *base.Module, l0 int32, l1 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[193]))
	m.StepsLeft = b - 1
	r = Fn498(m, q, 8482305, 0)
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
	Fn659(m)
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
func Fn6014(m *base.Module, l0 int32, l1 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[193]))
	m.StepsLeft = b - 1
	r = Fn498(m, q, 8482305, 0)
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
	Fn659(m)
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
func Fn6042(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, o, g, h, d, p, q, r, s, t, c, i, u, v, j int32
	var w, x, k, f, y, l, z, A int32
	n = m.G0
	e = n - 16
	m.G0 = e
	m.StepsLeft = a - 1
	Fn4266(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = l0 - 24
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		goto d
	}
e:
	k = l0 - 20
	f = *(*int32)(unsafe.Add(b, uint32(k)))
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(f)+20))
	l = y - 1
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = l
	if l != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	Fn4832(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	d = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if 0 < p {
		goto g
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	c = t
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4832(m, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
g:
	m.StepsLeft = a - 1
	Fn6010(m, d, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4552(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)))
	d = s
	goto f
h:
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn4552(m, c+8)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = v - 1
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = j
	if j != 0 {
		c = i
		goto c
	}
	m.StepsLeft = a - 1
	Fn4832(m, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = i
	goto c
}
func Fn6070(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn6064(m, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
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
	o = *(*int32)(unsafe.Add(a, _consts[194]))
	m.StepsLeft = b - 1
	p = Fn498(m, o, 8491612, 0)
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
	Fn4535(m, d)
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
	Fn4551(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn6109(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn6091(m, f, 0)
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
	Fn659(m)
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
	s = *(*int32)(unsafe.Add(a, _consts[193]))
	m.StepsLeft = b - 1
	t = Fn498(m, s, 8445767, 0)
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
func Fn6155(m *base.Module, l0 int32, l1 int32) {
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
	f = *(*int32)(unsafe.Add(b, _consts[195]))
	if f == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)+24))
	m.StepsLeft = a - 1
	g = Fn4414(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, _consts[195]))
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
	Fn659(m)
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
	k = 10217628
	goto c
g:
	j = 775
	k = g
	goto c
h:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn754(m, u, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn4456(m, g, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6176(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, D, p, E, k, F, q, G, c, H, h, I, i, J, r, j int32
	var K, l, d, s, t, u, v, n, w, x, y, o, z, A, L, f int32
	var e, g, N, B, O int32
	C = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if C != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	p = Fn6173(m, l0+16)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if p != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn659(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.StepsLeft = a
		return
	}
c:
	m.StepsLeft = a
	return
e:
	k = *(*int32)(unsafe.Add(b, uint32(p)))
	if k <= 255 {
		goto g
	}
	q = k - 260
	if uint32(q) <= 151 {
		goto h
	}
	c = 0
i:
	if c == 0 {
		goto j
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if H == 0 {
		goto k
	}
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if I == 0 {
		f = h
		goto b
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if J == 0 {
		f = i
		goto b
	}
	r = 3
	j = c + r
	if j&r == 0 {
		d = j
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if K == 0 {
		f = j
		goto b
	}
	l = c + 4
	if l&3 != 0 {
		f = l
		goto b
	}
	d = l
a:
	s = d - 5
	t = d - 4
l:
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
		goto l
	}
	y = v
	o = n
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 1
	A = y + z
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if L != 0 {
		y = A
		o = o + z
		goto m
	}
	f = A
b:
	e = f - c
n:
	m.StepsLeft = a - 1
	g = Fn4878(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	B = g + 16
	if e != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	O = 0
	*(*uint8)(unsafe.Add(b, uint32(e+B))) = uint8(O)
	goto f
g:
	F = *(*int32)(unsafe.Add(b, uint32(k&255<<2)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	m.StepsLeft = a
	return
h:
	G = *(*int32)(unsafe.Add(b, uint32(q<<2)+uint32(_consts[196])))
	c = G
	goto i
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 1
	m.StepsLeft = a
	return
k:
	e = 0
	goto n
o:
	base.MemoryCopy(m, B, c, e)
	goto p
}
func Fn6187(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn3067(m, f+h, 8519748, l1|65536, c+12, g)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 3834
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3835
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 3836
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(i)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	p = o | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(p)
	m.StepsLeft = b - 1
	q = Fn3037(m, d, i, e, e)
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
func Fn6207(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, F, c, f, G, H, Y, Z, k, I, aa, ab, l, J, ac, ad int32
	var K, L, ae, af, N, ag, O, P, d, Q, e, n, R, o, p, q int32
	var g, S, r, s, t, T, u, v, w, h, U, x, y, z, V, A int32
	var B, C, i, W, D, E, j, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq int32
	_, _, _, _, _ = ah, aj, al, an, ap
	if l1 == 1 {
		goto h
	}
i:
	F = 20
j:
	c = *(*int32)(unsafe.Add(b, uint32(F+l0)))
	f = 1
	if c == 0 {
		d = f
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if G == 2 {
		goto k
	}
	k = G
l:
	if k == 3 {
		goto m
	}
	l = k
n:
	if l == 4 {
		goto o
	}
	K = l
p:
	if K != 6 {
		goto c
	}
	L = 6
	m.StepsLeft = a - 1
	ae = Fn4599(m, c+16, L, 8433138, L)
	b = m.M
	a = m.StepsLeft
	if ae == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if af != 6 {
		goto c
	}
	N = 6
	m.StepsLeft = a - 1
	ag = Fn4599(m, c+16, N, 8399098, N)
	b = m.M
	a = m.StepsLeft
	if ag == 0 {
		d = f
		goto a
	}
c:
	m.StepsLeft = a - 1
	O = Fn6400(m, c+16)
	b = m.M
	a = m.StepsLeft
	if 2 < uint32(O&255) {
		goto r
	}
	P = O
s:
	d = P
a:
	Q = 1
	e = *(*int32)(unsafe.Add(b, _consts[197]))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	R = int32(*(*uint8)(unsafe.Add(b, _consts[198])))
	if base.B2i32(n == 0)|base.B2i32(n != R) != 0 {
		r = n
		s = R
		goto d
	}
	o = e + 1
	p = 8467628
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if g == 0 {
		r = g
		s = q
		goto d
	}
	S = 1
	if g == q {
		o = o + S
		p = p + S
		goto t
	}
	r = g
	s = q
d:
	if r-s == 0 {
		j = Q
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	T = int32(*(*uint8)(unsafe.Add(b, _consts[199])))
	if base.B2i32(t == 0)|base.B2i32(t != T) != 0 {
		x = t
		y = T
		goto f
	}
	u = e + 1
	v = 8468185
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if h == 0 {
		x = h
		y = w
		goto f
	}
	U = 1
	if h == w {
		u = u + U
		v = v + U
		goto u
	}
	x = h
	y = w
f:
	if x-y == 0 {
		j = Q
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	V = int32(*(*uint8)(unsafe.Add(b, _consts[200])))
	if base.B2i32(z == 0)|base.B2i32(z != V) != 0 {
		D = z
		E = V
		goto g
	}
	A = e + 1
	B = 8474325
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if i == 0 {
		D = i
		E = C
		goto g
	}
	W = 1
	if i == C {
		A = A + W
		B = B + W
		goto v
	}
	D = i
	E = C
g:
	j = base.B2i32(D-E == 0)
e:
	switch d&255 - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	m.StepsLeft = a - 1
	ap = Fn2857(m, 8475928, 3)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	m.StepsLeft = a
	return
h:
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+38)))
	if X != 0 {
		F = 24
		goto j
	}
	goto i
k:
	H = 2
	m.StepsLeft = a - 1
	Y = Fn4599(m, c+16, H, 8454923, H)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		d = f
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = Z
	goto l
m:
	I = 3
	m.StepsLeft = a - 1
	aa = Fn4599(m, c+16, I, 8423668, I)
	b = m.M
	a = m.StepsLeft
	if aa == 0 {
		d = f
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = ab
	goto n
o:
	J = 4
	m.StepsLeft = a - 1
	ac = Fn4599(m, c+16, J, 8477641, J)
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		d = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+12))
	K = ad
	goto p
q:
	d = 2
	goto a
r:
	P = 1
	goto s
w:
	if j != 0 {
		goto y
	}
	m.StepsLeft = a - 1
	an = Fn2857(m, 8460196, 2)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	m.StepsLeft = a
	return
x:
	if j != 0 {
		goto z
	}
	m.StepsLeft = a - 1
	aj = Fn2857(m, 8460196, 2)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	m.StepsLeft = a
	return
z:
	m.StepsLeft = a - 1
	ah = Fn2857(m, 8533773, 6)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
y:
	m.StepsLeft = a - 1
	al = Fn2857(m, 8524358, 6)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn6215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, r, d, e, h, i, j, f, k, l, s, t, u, n, o int32
	var p, v, g int32
	q = m.G0
	c = q - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch r {
	case 0:
		goto a
	default:
	case 2:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	}
b:
	n = -1
	if l5 == 8 {
		g = n
		goto c
	}
	o = 16
	*(*int32)(unsafe.Add(b, uint32(c))) = l1 + o
	if l5 == o {
		goto g
	}
	p = 1
h:
	m.StepsLeft = a - 1
	Fn6185(m, 0, p, 8576777, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto i
	}
	g = n
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return g
a:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = l1
	g = 0
	goto c
e:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if u != 1718383203 {
		goto b
	}
	goto a
d:
	s = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+16)))
	if s == 26220 {
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(b, uint32(l1+16))))
	if t == 29551 {
		goto a
	}
	goto b
f:
	d = l1 + 16
	e = 8501271
	h = 5
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if i == j {
		goto k
	}
	l = i - j
l:
	if l != 0 {
		goto b
	}
	goto a
k:
	f = 1
	k = h - f
	if k != 0 {
		d = d + f
		e = e + f
		h = k
		goto j
	}
	l = 0
	goto l
g:
	p = 2
	goto h
i:
	m.StepsLeft = a
	return 0
}
func Fn6219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, g, z, h, A, q, B, c, d, j, C, D, e, r, s, f int32
	var k, i, t, u, E, v, w, l, x, n, o, F, p int32
	y = m.G0
	g = y - 16
	m.G0 = g
	if l1 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	h = Fn326(m, l1, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 99 < h {
		c = h
		goto b
	}
	q = -1
	if h == q {
		c = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn4370(m, 2, 8565143, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = q
c:
	m.G0 = g + 16
	m.StepsLeft = a
	return p
b:
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	j = -1
	if base.B2i32(c != j)&base.B2i32(c <= 99) != 0 {
		o = j
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+140))
	D = *(*int32)(unsafe.Add(b, uint32(d)+148))
	if uint32(D) < uint32(C) {
		o = j
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(d)+156)) = c
	e = *(*int32)(unsafe.Add(b, uint32(d)+148))
	if c != -1 {
		f = c
		goto e
	}
	if uint32(e) < 1073741825 {
		f = 200
		goto e
	}
	r = 1073741824
	if r < e {
		goto h
	}
	s = e + r
i:
	n = s
f:
	*(*int32)(unsafe.Add(b, uint32(d)+152)) = n
	o = 0
d:
	if base.B2i32(l5 == 8)|base.B2i32(o != -1) != 0 {
		p = 0
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = c
	m.StepsLeft = a - 1
	Fn4370(m, 2, 8517113, g)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = -1
	goto c
g:
	c = -1
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	k = base.I32_div_u_s(e, int32(100))
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(f)*base.I64_extend_i32_u(k))>>32)) != 0 {
		n = 2147483647
		goto f
	}
	i = 100
	t = base.I32_div_u_s(f, i)
	u = e - k*i
	E = base.I32_div_u_s((f-t*i)*u&65535, i)
	v = t*u + E
	w = v + f*k
	if uint32(w) < uint32(v) {
		goto j
	}
	l = w
k:
	if 2147483647 <= uint32(l) {
		goto l
	}
	x = l
m:
	n = x
	goto f
h:
	s = 2147483647
	goto i
j:
	l = -1
	goto k
l:
	x = 2147483647
	goto m
}
func Fn6276(m *base.Module) {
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
	Fn6250(m, 71)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(b, _consts[34])) = o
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
	g = Fn6434(m, s)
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
	c = Fn6434(m, e)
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
	Fn6435(m, g)
	b = m.M
	a = m.StepsLeft
b:
	m.StepsLeft = a - 1
	Fn6250(m, 70)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = 28080332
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
	Fn6435(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn6435(m, c)
	b = m.M
	a = m.StepsLeft
	goto f
h:
	l = -1
	goto i
}
func Fn6281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, j, o, p, c, F, f, G, g, H, h, I, q, i, J, k int32
	var d, r, s, t, u, l, v, w, x, n, y, z, K, e, A, L int32
	var B, N, C, D int32
	E = m.G0
	j = E - 16
	m.G0 = j
	m.StepsLeft = a - 1
	o = Fn6274(m, l0, j+12, 28080340, 28080344, 1)
	b = m.M
	a = m.StepsLeft
	p = -1
	if o == p {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, _consts[201]))
	F = m.G0
	f = F - 16
	m.G0 = f
	if c&3 == 0 {
		d = c
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if G == 0 {
		goto d
	}
	g = c + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if H == 0 {
		e = g
		goto b
	}
	h = c + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if I == 0 {
		e = h
		goto b
	}
	q = 3
	i = c + q
	if i&q == 0 {
		d = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if J == 0 {
		e = i
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		e = k
		goto b
	}
	d = k
a:
	r = d - 5
	s = d - 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 4
	u = r + t
	l = s + t
	v = *(*int32)(unsafe.Add(b, uint32(l)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = l
		goto e
	}
	x = u
	n = l
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	z = x + y
	K = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if K != 0 {
		x = z
		n = n + y
		goto f
	}
	e = z
b:
	A = e - c
g:
	m.StepsLeft = a - 1
	L = m.Wasi_snapshot_preview1.Path_readlink(m, o, c, A, l1, l2, f+12)
	b = m.M
	a = m.StepsLeft
	B = L & 65535
	if B != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(b, uint32(f)+12))
	C = N
i:
	m.G0 = f + 16
	D = C
j:
	m.G0 = j + 16
	m.StepsLeft = a
	return D
c:
	*(*int32)(unsafe.Add(b, _consts[78])) = 44
	D = p
	goto j
d:
	A = 0
	goto g
h:
	*(*int32)(unsafe.Add(b, _consts[78])) = B
	C = -1
	goto i
}
func Fn6288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Z, i, w, c, x, d, y, aa, j, ab, k, ac, z, l, ad, q int32
	var e, A, B, C, D, r, E, F, G, s, H, I, ae, g, J, af int32
	var n, ag, o, ah, K, p, ai, t, f, L, N, O, P, u, Q, R int32
	var S, v, T, U, aj, h, V, ak, W, X, Y int32
	Z = m.G0
	i = Z - 16
	m.G0 = i
	m.StepsLeft = a - 1
	w = Fn6274(m, l0, i+8, 28080348, 28080352, 1)
	b = m.M
	a = m.StepsLeft
	if w == -1 {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, _consts[202]))
	m.StepsLeft = a - 1
	x = Fn6274(m, l1, i+12, 28080340, 28080344, 1)
	b = m.M
	a = m.StepsLeft
	if x == -1 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, _consts[201]))
	y = 0
	if c&3 == y {
		e = c
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aa == 0 {
		goto f
	}
	j = c + 1
	if j&3 == 0 {
		e = j
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ab == 0 {
		g = j
		goto b
	}
	k = c + 2
	if k&3 == 0 {
		e = k
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ac == 0 {
		g = k
		goto b
	}
	z = 3
	l = c + z
	if l&z == 0 {
		e = l
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ad == 0 {
		g = l
		goto b
	}
	q = c + 4
	if q&3 != 0 {
		g = q
		goto b
	}
	e = q
a:
	A = e - 5
	B = e - 4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4
	D = A + C
	r = B + C
	E = *(*int32)(unsafe.Add(b, uint32(r)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = r
		goto g
	}
	G = D
	s = r
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if ae != 0 {
		G = I
		s = s + H
		goto h
	}
	g = I
b:
	J = g - c
i:
	if d&3 == 0 {
		f = d
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if af == 0 {
		goto j
	}
	n = d + 1
	if n&3 == 0 {
		f = n
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ag == 0 {
		h = n
		goto d
	}
	o = d + 2
	if o&3 == 0 {
		f = o
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ah == 0 {
		h = o
		goto d
	}
	K = 3
	p = d + K
	if p&K == 0 {
		f = p
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ai == 0 {
		h = p
		goto d
	}
	t = d + 4
	if t&3 != 0 {
		h = t
		goto d
	}
	f = t
c:
	L = f - 5
	N = f - 4
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = 4
	P = L + O
	u = N + O
	Q = *(*int32)(unsafe.Add(b, uint32(u)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = u
		goto k
	}
	S = P
	v = u
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = 1
	U = S + T
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if aj != 0 {
		S = U
		v = v + T
		goto l
	}
	h = U
d:
	V = h - d
m:
	m.StepsLeft = a - 1
	ak = m.Wasi_snapshot_preview1.Path_rename(m, w, c, J, x, d, V)
	b = m.M
	a = m.StepsLeft
	W = ak & 65535
	if W == 0 {
		X = y
		goto n
	}
	*(*int32)(unsafe.Add(b, _consts[78])) = W
	X = -1
n:
	Y = X
o:
	m.G0 = i + 16
	m.StepsLeft = a
	return Y
e:
	*(*int32)(unsafe.Add(b, _consts[78])) = 44
	Y = -1
	goto o
f:
	J = 0
	goto i
j:
	V = 0
	goto m
}
func Fn6296(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(b, _consts[78])) = 28
	m.StepsLeft = a
	return -1
k:
	ac = *(*int32)(unsafe.Add(b, _consts[34]))
	if ac == -1 {
		goto l
	}
m:
	n = *(*int32)(unsafe.Add(b, _consts[34]))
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
	Fn6276(m)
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
func Fn6359(m *base.Module, l0 float64, l1 int32) float64 {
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
func Fn6385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn6372(m, l2)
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
func Fn6386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[78])) = 28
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
func Fn6397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, q, i, j, c, r, k, s, l, f, g, d, t, n int32
	var u, o, v, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = q - i
	if uint32(e) < uint32(j) {
		c = e
	} else {
		c = j
	}
	if c != 0 {
		if c != 0 {
			base.MemoryCopy(m, h, i, c)
		} else {
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		k = r + c
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = s - c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		f = l
		g = k
	} else {
		f = e
		g = h
	}
	if uint32(f) < uint32(l2) {
		d = f
	} else {
		d = l2
	}
	if d != 0 {
		if d != 0 {
			base.MemoryCopy(m, g, l1, d)
		} else {
		}
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		n = t + d
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - d
		o = n
	} else {
		o = g
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(v)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	return l2
}
func Fn6400(m *base.Module, l0 int32) int32 {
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
func Fn6453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, f, r, g, s, e, t, h, u, v, w, d, i, x, j int32
	var k, l, n, o, y, p, z int32
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != f {
		goto b
	}
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 4 {
		goto c
	}
	m.StepsLeft = a - 1
	u = Fn685(m, e, c+12, 1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		j = 9
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = w
e:
	if 0 <= d {
		goto f
	}
	i = 1
	m.StepsLeft = a - 1
	Fn668(m, i, 8566284, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = i
d:
	k = j
	l = e
	n = 1
g:
	o = 0
	m.StepsLeft = a - 1
	Fn661(m, k, n, o, o, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	p = base.I32_div_u_s(d, l3)
	m.StepsLeft = a - 1
	Fn958(m, l1, p, (d-p*l3)*l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
b:
	g = 1
	m.StepsLeft = a - 1
	Fn660(m, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = f
		l = 0
		n = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	d = h
	goto e
}
func Fn6454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, f, q, g, r, e, s, h, t, u, v, d, i, w, j int32
	var k, l, n, o, x, y, z int32
	p = m.G0
	c = p - 16
	m.G0 = c
	f = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if q != f {
		goto c
	}
	e = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s == 4 {
		goto d
	}
	m.StepsLeft = a - 1
	t = Fn685(m, e, c+12, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		j = 9
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = v
f:
	if 0 <= d {
		goto g
	}
	i = 1
	m.StepsLeft = a - 1
	Fn668(m, i, 8566284, 0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = i
e:
	k = j
	l = e
	n = 1
h:
	o = 0
	m.StepsLeft = a - 1
	Fn661(m, k, n, o, o, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	if uint32(l3) <= uint32(d) {
		goto i
	}
	m.StepsLeft = a - 1
	Fn958(m, l1, d*l2, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	g = 1
	m.StepsLeft = a - 1
	Fn660(m, g, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = f
		l = 0
		n = 0
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = h
	d = h
	goto f
i:
	m.StepsLeft = a - 1
	Fn956(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6462(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, _consts[203]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if h == 8 {
		goto b
	}
	e = 0
c:
	m.StepsLeft = c - 1
	k = Fn699(m, g, e, 8536315, b)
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
	Fn1204(m, n, o, l2)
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
func Fn6473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4856(m)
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
	l = Fn3114(m, k, c, d, f, f)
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
	Fn4832(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4552(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4552(m, e+8)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	m.StepsLeft = b - 1
	Fn4832(m, e)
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
func Fn6498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4376(m, e, l2, e)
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
	Fn4551(m, p)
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
	Fn4551(m, v)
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
func Fn6509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn5030(m, f, l1, l4, l3, l2)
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
	Fn660(m, e, e)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	m.StepsLeft = a - 1
	Fn661(m, 1, c, c, c, c)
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
func Fn6525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn659(m)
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
	Fn4376(m, g, 8509431, g)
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
func Fn6542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, l, e, f, n, g, h, o, p, q, i, r, j, s, t int32
	var u, v, w, x, k, y int32
	_ = w
	c = *(*int32)(unsafe.Add(a, _consts[204]))
	if c == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn6415(m, c, l6)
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
	o = *(*int32)(unsafe.Add(a, _consts[205]))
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
	w = Fn4442(m, 11299256, l0, l1)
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
	Fn4551(m, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	u = Fn4411(m)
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
	f = Fn6415(m, c, l5)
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
