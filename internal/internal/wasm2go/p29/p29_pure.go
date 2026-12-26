package p29

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p23"
	"unsafe"
)

func Fn98(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn93(m, F+base.B2i32(G < c))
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
	if uint32(f) < uint32(o+c<<2) {
		goto g
	}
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
	if uint32(v+s<<(uint(w)%32)) <= uint32(h) {
		goto i
	}
	y = *(*int32)(unsafe.Add(b, uint32(h)))
	if y != 0 {
		goto j
	}
k:
	A = 4
	g = g + A
	h = h + A
	goto h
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
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
	f = f + 4
	goto f
i:
	q = c<<2 + e + 16
	i = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < i {
		goto m
	}
	x = c >> 31 & c
n:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = x
	m.StepsLeft = a
	return e
o:
	q = q - 4
	i = i - 1
	goto l
m:
	I = *(*int32)(unsafe.Add(b, uint32(q)))
	if I == 0 {
		goto o
	}
	x = i
	goto n
j:
	j = 0
	B = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = g + j
	J = int64(*(*uint32)(unsafe.Add(b, uint32(z))))
	K = int64(*(*uint32)(unsafe.Add(b, uint32(j+p))))
	C = B + J + K*base.I64_extend_i32_u(y)
	*(*uint32)(unsafe.Add(b, uint32(z))) = uint32(C)
	D = int64(uint64(C) >> 32)
	r = j + 4
	if uint32(p+r) < uint32(p+t<<(uint(w)%32)) {
		j = r
		B = D
		goto p
	}
	*(*uint32)(unsafe.Add(b, uint32(g+r))) = uint32(D)
	goto k
}
func Fn99(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if !(8 <= c) {
		d = c << 2
		e = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[0])))
		*(*int32)(unsafe.Add(b, uint32(l0))) = e
		*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[0]))) = l0
		goto b
	}
	m.StepsLeft = a - 1
	Fn6156(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn159(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, g, B, C, D, E, h, f, F, r, i, j, k, G int32
	var s, l, n, o, t, u, v, p, w, q, e, H, I, J, c, K int32
	var L, N, x, O, y, P, Q, R int32
	_ = L
	z = m.G0
	d = z - 16
	m.G0 = d
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A == 1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8480191, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	E = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = E
	f = D
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8415767, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
h:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if F == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	j = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if i != j {
		goto i
	}
j:
	m.StepsLeft = b - 1
	e = Fn4614(m, 12)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	I = *(*int32)(unsafe.Add(a, uint32(r)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4417(m, J, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	L = Fn4453(m, 11159452, c, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	y = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto b
	}
	if x&128 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
c:
	h = h - 1
	f = f + (B<<1&8 ^ 24)
	goto f
i:
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != G {
		goto c
	}
	s = 16
	l = 0
	if k == l {
		q = l
		goto d
	}
	n = i + s
	o = j + s
	t = k
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if u == v {
		goto l
	}
	q = u - v
d:
	if q != 0 {
		goto c
	}
	goto j
l:
	p = 1
	w = t - p
	if w != 0 {
		n = n + p
		o = o + p
		t = w
		goto k
	}
	q = l
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn186(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, s, j, t, d, u, v, k, w, e, x, y, l, z, f int32
	var A, B, n, C, g, D, E, o, F, h, G, H, p, I, i, J int32
	var K, q, L, N int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	l = y - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if A&64 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if D&64 != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if G&64 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	if p != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if J&64 != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	q = K - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4610(m, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn4610(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
}
func Fn277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ad, k, ae, F, G, o, p, H, af, ag, I, ah, ai, aj, i int32
	var J, q, K, L, r, f, ak, g, N, s, t, O, d, c, j, P int32
	var al, am, an, ao, ap, aq, ar, as, e, Q, h, at, R, u, au, S int32
	var v, av, T, w, aw, U, x, ax, V, y, ay, W, X, az, z, Y int32
	var aA, Z, aa, l, aB, A, aC, aD, B, aE, C, n, ab, ac, aF, aG int32
	var aH, aI int32
	var D int64
	E = 0
	ad = m.G0
	k = ad - 16
	m.G0 = k
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if F == E {
		goto m
	}
	G = F + 1
	o = E
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = G - 1
	H = 0
	if p == H {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	ag = *(*int32)(unsafe.Add(a, uint32(af+o)))
	if ag != ae {
		G = p
		o = o + 4
		goto n
	}
o:
	I = base.B2i32(p != H)
p:
	if I == 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = aH + 16
	m.StepsLeft = b - 1
	Fn4547(m, 1, 8486084, k)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	I = 0
	goto p
q:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ah == 1 {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 24 <= uint32(J-q) {
		goto s
	}
	K = 40
	L = J - i
	if uint32(L) <= uint32(K) {
		goto t
	}
	r = L
u:
	m.StepsLeft = b - 1
	f = Fn4609(m, r)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, _consts[3])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + r
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 40
	g = f + 16
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = g
	D = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(g))) = D
	N = l1 + 40
	s = 8437376
	t = 11
	O = 0
	d = 5381
	c = O
	j = O
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = t + j
	if 8 <= uint32(P) {
		goto w
	}
	h = s - j
	switch P - 1 {
	case 0:
		goto x
	case 1:
		V = d
		y = h
		goto e
	case 2:
		goto y
	case 3:
		T = d
		w = h
		goto f
	case 4:
		goto z
	case 5:
		R = d
		u = h
		goto g
	case 6:
		goto A
	default:
		z = d
	}
B:
	Y = *(*int32)(unsafe.Add(a, uint32(N)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Z = Y + (aA|z)<<2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == -1 {
		goto D
	}
	l = aa + Y
	aB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aB != z|-2147483648 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aC != t {
		goto a
	}
	m.StepsLeft = b - 1
	aD = Fn6131(m, A+16, s, t)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		B = l
		goto h
	}
a:
	Z = l + 12
	goto C
r:
	m.StepsLeft = b - 1
	ai = Fn4614(m, 24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj == 0 {
		g = ai
		goto d
	}
c:
	m.StepsLeft = b
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 24
	g = q
	goto d
t:
	r = K
	goto u
E:
	if B != 0 {
		goto F
	}
	C = 0
G:
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	n = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	ab = 0
	if base.B2i32(n == 59)|base.B2i32(n == ab)|base.B2i32(n == 51) == ab {
		goto H
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+252)) = 51
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return 0
w:
	al = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	ap = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	e = 33
	Q = 8
	d = al + (am+(an+(ao+(ap+(aq+(ar+(as+d*e)*e)*e)*e)*e)*e)*e)*e
	c = c + Q
	j = j - Q
	goto v
j:
	az = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	z = az + W*33
	goto B
e:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	W = ay + V*33
	X = y + 1
	goto j
k:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	V = ax + U*33
	y = x + 1
	goto e
f:
	aw = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	U = aw + T*33
	x = w + 1
	goto k
l:
	av = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	T = av + S*33
	w = v + 1
	goto f
g:
	au = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	S = au + R*33
	v = u + 1
	goto l
A:
	at = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	R = at + d*33
	u = s - j + 1
	goto g
x:
	W = d
	X = h
	goto j
y:
	U = d
	x = h
	goto k
z:
	S = d
	v = h
	goto l
h:
	goto E
D:
	B = 0
	goto h
F:
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aE
	goto G
H:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ac)+252))
	if aF != n {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aG != l1 {
		goto b
	}
	goto i
	goto i
}
func Fn296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, l, n, v, w, x, y, z, A, h, f, e, o, i int32
	var p, q, j, d, B, r, g, k, C, D, E, s, F int32
	t = m.G0
	c = t - 32
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	l = *(*int32)(unsafe.Add(a, uint32(u+l1<<2)))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(n)
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = v
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = base.B2i32(w != -1)
	x = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if x != n {
		k = 0
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if y&128 != 0 {
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(a, _consts[17]))
	h = A << 2
	f = (h + 7) & -8
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(f) <= uint32(o-i) {
		goto e
	}
	p = f + 16
	q = o - e
	if uint32(q) < uint32(p) {
		goto f
	}
	j = q
g:
	m.StepsLeft = b - 1
	d = Fn4609(m, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[3])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + j
	r = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = r + f
	g = r
h:
	if h == 0 {
		k = g
		goto b
	}
	base.MemoryFill(m, g, int32(0), h)
	k = g
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	m.StepsLeft = b - 1
	C = Fn4452(m, l0+40, l, c+16)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto i
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = z | 1024
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = i + f
	g = i
	goto h
f:
	j = p
	goto g
a:
	m.StepsLeft = b
	return
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l + s
	*(*int32)(unsafe.Add(a, uint32(c))) = E + s
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8562984, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, d, G, e, H, f, I, J, g, o, K, h, p, i int32
	var L, j, N, q, O, r, s, t, u, P, v, Q, w, c, k, x int32
	var l, R, n, S, y, T, z, A, B, C, U, V int32
	var W int64
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if D != 64 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if E != 6 {
		goto b
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	switch F {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto g
	}
	n = c
h:
	m.StepsLeft = b - 1
	Fn4634(m, l0, n)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = n
	A = y
	B = T
i:
	if c != 0 {
		goto j
	}
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = z
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn329(m, l0, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = v
	goto f
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = p + 10
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(L) {
		r = i
		s = h
		t = p
		goto m
	}
	j = i
n:
	m.StepsLeft = b - 1
	Fn4634(m, l0, j)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = j
	s = q
	t = O
m:
	u = s + t
	P = int32(*(*uint16)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(P)
	W = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = W
	v = r
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(H) {
		g = e
		o = d
		goto p
	}
	f = e
q:
	m.StepsLeft = b - 1
	Fn4634(m, l0, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = f
	o = J
p:
	K = 92
	*(*uint8)(unsafe.Add(a, uint32(g+o+15))) = uint8(K)
	v = g
	goto c
o:
	f = 1
	goto q
a:
	m.StepsLeft = b
	return
l:
	j = 10
	goto n
g:
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = x + c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(R) {
		z = l
		A = k
		B = x
		goto i
	}
	n = l
	goto h
j:
	C = 16
	base.MemoryCopy(m, A+B+C, w+C, c)
	goto k
}
func Fn367(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, e, s, t, u, d, v, w, x, i, y, c, z, A, B int32
	var j, C, D, k, E, f, l, F, G, H, n, I, J, K, L, N int32
	var O, o, P, Q, R, g, p, S int32
	var q int64
	_, _ = s, G
	h = 0
	r = m.G0
	e = r - 128
	m.G0 = e
	*(*int32)(unsafe.Add(a, _consts[20])) = h
	s = 11252105
	t = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(u)
	m.StepsLeft = b - 1
	d = Fn4601(m, 32768)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 16
	m.StepsLeft = b - 1
	w = Fn348(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	o = h
c:
	P = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn325(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[22]))
	g = R
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto d
	}
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(t)
	m.G0 = e + 128
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
b:
	i = *(*int32)(unsafe.Add(a, _consts[23]))
	y = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	c = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2434(m, c, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = c
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B | 67108864
	j = *(*int32)(unsafe.Add(a, _consts[25]))
	if j != 0 {
		goto e
	}
f:
	k = e + 60
	m.StepsLeft = b - 1
	Fn4149(m, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = e + 4
	l = 0
	F = 11252160
	base.MemoryCopy(m, f, F, int32(56))
	*(*int64)(unsafe.Add(a, _consts[26])) = -1
	*(*int64)(unsafe.Add(a, _consts[27])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[28])) = 64
	*(*uint16)(unsafe.Add(a, _consts[29])) = uint16(l)
	q = 0
	*(*int64)(unsafe.Add(a, _consts[30])) = q
	*(*int64)(unsafe.Add(a, _consts[31])) = q
	*(*int32)(unsafe.Add(a, _consts[32])) = -1
	G = 11252164
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = c
	if H != 0 {
		goto g
	}
	n = l
h:
	*(*int32)(unsafe.Add(a, _consts[34])) = n
	I = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	Fn4206(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = i
	m.StepsLeft = b - 1
	Fn4180(m, base.B2i32(l0 == 2))
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	m.StepsLeft = b - 1
	Fn2446(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4148(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4150(m, k)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = y
	o = c
	goto c
e:
	C = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
g:
	n = f
	goto h
}
func Fn395(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, e, ac, H, ad, ae, n, aL, af, c, aM, ag, aN, ah, ai, aO int32
	var I, J, aP, K, L, aj, ak, f, d, al, am, aQ, o, r, an, s int32
	var N, ao, O, t, ap, aq, u, P, ar, Q, v, as, w, R, S, T int32
	var x, at, au, av, g, h, p, i, aR, y, U, z, V, aw, W, ax int32
	var ay, X, A, B, C, j, k, l, D, az, E, aA, Y, aB, aC, aD int32
	var F, G, aS, aE, aT, aU, aF, aG, aV, aW, aH, Z, aI, aa, ab, aJ int32
	var aX, aY, q int32
	_ = aT
	aK = m.G0
	e = aK - 16
	m.G0 = e
	ac = l1 >> 31
	H = l1 ^ ac - ac + 1
	if base.F64_eq(l0, float64(0)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c = Fn110(m, l0, l4|2, l1, l2, l3, e+12)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ag == 9999 {
		goto h
	}
	aj = 0
	if l4 != 0 {
		goto i
	}
	ak = aj
j:
	f = ak + H
	m.StepsLeft = b - 1
	d = Fn6155(m, f+1)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto k
	}
	if f == 0 {
		goto l
	}
	o = f - 1
	if (d^c)&3 != 0 {
		goto m
	}
	r = 0
	if base.B2i32(c&3 == r)|base.B2i32(o == r) == r {
		goto n
	}
	g = c
	h = o
	p = base.B2i32(o != r)
	i = d
b:
	if p == 0 {
		F = g
		G = i
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(aR == 0)|base.B2i32(uint32(h) < 4) != 0 {
		A = g
		B = h
		C = i
		goto e
	}
	y = g
	U = h
	z = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	aw = -2139062144
	if (16843008-V|V)&aw != aw {
		j = y
		k = U
		l = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	W = 4
	ax = z + W
	ay = y + W
	X = U - W
	if 3 < uint32(X) {
		y = ay
		U = X
		z = ax
		goto o
	}
	A = ay
	B = X
	C = ax
e:
	if B == 0 {
		F = A
		G = C
		goto d
	}
	j = A
	k = B
	l = C
a:
	D = j
	az = k
	E = l
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aA)
	if aA == 0 {
		F = D
		G = E
		goto d
	}
	Y = 1
	aB = E + Y
	aC = D + Y
	aD = az - Y
	if aD != 0 {
		D = aC
		az = aD
		E = aB
		goto p
	}
	F = aC
	G = aB
d:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aS)
	aE = F
q:
	m.StepsLeft = b - 1
	aT = Fn6144(m, aE)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d + (aU - c)
	aF = c - 4
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(1) << (uint(aG) % 32)
	m.StepsLeft = b - 1
	Fn99(m, aF)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, _consts[35]))
	if aV == c {
		goto r
	}
s:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = aW
	Z = d
	aI = f
t:
	aa = Z + aI + (aH ^ -1)
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa != 0 {
		goto v
	}
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aY)
	q = Z
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l4 ^ 1
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ad)
	if l1 != 0 {
		goto w
	}
	ae = 2
x:
	m.StepsLeft = b - 1
	n = Fn6155(m, ae)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		q = ad
		goto c
	}
	aL = 48
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aL)
	af = n + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	if l1 != 0 {
		aH = af
		Z = n
		aI = H
		goto t
	}
	q = n
	goto c
w:
	ae = H
	goto x
g:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ah = c - 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(1) << (uint(ai) % 32)
	m.StepsLeft = b - 1
	Fn99(m, ah)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, _consts[35]))
	if aO == c {
		goto y
	}
z:
	if aN == 73 {
		goto A
	}
	I = 8527406
B:
	J = 0
	m.StepsLeft = b - 1
	aP = Fn6144(m, I)
	a = m.M
	b = m.StepsLeft
	K = aP + 1
	m.StepsLeft = b - 1
	L = Fn6155(m, K)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(L == J)|base.B2i32(K == J) == J {
		goto C
	}
D:
	q = L
	goto c
y:
	*(*int32)(unsafe.Add(a, _consts[35])) = 0
	goto z
A:
	I = 8530353
	goto B
C:
	base.MemoryCopy(m, L, I, K)
	goto D
i:
	ak = ag
	goto j
k:
	al = c - 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(1) << (uint(am) % 32)
	m.StepsLeft = b - 1
	Fn99(m, al)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, _consts[35]))
	if aQ == c {
		goto E
	}
F:
	q = aj
	goto c
E:
	*(*int32)(unsafe.Add(a, _consts[35])) = 0
	goto F
l:
	aE = c
	goto q
m:
	A = c
	B = o
	C = d
	goto e
n:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(an)
	if an == 0 {
		goto G
	}
	s = f - 2
	N = 0
	ao = 1
	O = d + ao
	t = c + ao
	if base.B2i32(t&3 == N)|base.B2i32(s == N) != 0 {
		g = t
		h = s
		p = base.B2i32(s != N)
		i = O
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ap)
	if ap == 0 {
		j = t
		k = s
		l = O
		goto a
	}
	aq = 3
	u = f - aq
	P = 0
	ar = 2
	Q = d + ar
	v = c + ar
	if base.B2i32(v&aq == P)|base.B2i32(u == P) != 0 {
		g = v
		h = u
		p = base.B2i32(u != P)
		i = Q
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(as)
	if as == 0 {
		j = v
		k = u
		l = Q
		goto a
	}
	w = f - 4
	R = 0
	S = 3
	T = d + S
	x = c + S
	if base.B2i32(x&S == R)|base.B2i32(w == R) != 0 {
		g = x
		h = w
		p = base.B2i32(w != R)
		i = T
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(at)
	if at == 0 {
		j = x
		k = w
		l = T
		goto a
	}
	au = 4
	av = f - 5
	g = c + au
	h = av
	p = base.B2i32(av != 0)
	i = d + au
	goto b
G:
	j = c
	k = o
	l = d
	goto a
r:
	*(*int32)(unsafe.Add(a, _consts[35])) = 0
	goto s
v:
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab + aJ
	aX = 48
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aX)
	aa = aa - aJ
	goto u
}
func Fn417(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, A, aL, d, aM, l, aN, n, aO, Q, o, aP, B, e, R, S int32
	var T, U, C, V, W, X, D, Y, Z, aQ, h, aa, ab, p, q, ac int32
	var ad, ae, aR, E, af, r, i, c, F, aS, ag, ah, ai, aj, ak, aT int32
	var G, aU, s, aV, t, aW, al, u, aX, H, f, am, an, ao, ap, I int32
	var aq, ar, as, J, at, au, aY, j, av, K, aZ, v, a0, w, a1, aw int32
	var x, a2, L, g, ax, ay, az, aA, N, aB, aC, aD, O, aE, aF, a3 int32
	var k, aG, aH, y, aI, P, a4, aJ, aK, a5, a6 int32
	_ = a4
	z = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = z + 1
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(l0+z))))
	if aL == 32 {
		z = A
		goto h
	}
	if A == 1 {
		goto g
	}
	d = l0 + A - 1
	if d&3 == 0 {
		e = d
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aM == 0 {
		goto i
	}
	l = d + 1
	if l&3 == 0 {
		e = l
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if aN == 0 {
		h = l
		goto b
	}
	n = d + 2
	if n&3 == 0 {
		e = n
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aO == 0 {
		h = n
		goto b
	}
	Q = 3
	o = d + Q
	if o&Q == 0 {
		e = o
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aP == 0 {
		h = o
		goto b
	}
	B = d + 4
	if B&3 != 0 {
		h = B
		goto b
	}
	e = B
a:
	R = e - 5
	S = e - 4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = 4
	U = R + T
	C = S + T
	V = *(*int32)(unsafe.Add(b, uint32(C)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = C
		goto j
	}
	X = U
	D = C
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = 1
	Z = X + Y
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aQ != 0 {
		X = Z
		D = D + Y
		goto k
	}
	h = Z
b:
	aa = h - d
l:
	ab = aa + 1
	if ab == 0 {
		goto g
	}
	base.MemoryCopy(m, l0, d, ab)
g:
	p = l0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if base.B2i32(q == 32)|base.B2i32(q == 46) == 0 {
		goto n
	}
	a6 = 95
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(a6)
o:
	p = p + 1
	goto m
i:
	aa = 0
	goto l
n:
	if q != 91 {
		goto p
	}
	ac = 0
q:
	if ac != 0 {
		goto o
	}
	ad = 91
	m.StepsLeft = a - 1
	ae = Fn6136(m, l0, ad)
	b = m.M
	a = m.StepsLeft
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	if aR == ad {
		goto r
	}
	E = 0
s:
	if E != 0 {
		goto t
	}
u:
	m.StepsLeft = a
	return
p:
	ac = q
	goto q
r:
	E = ae
	goto s
t:
	af = E + 1
	r = af
	i = af
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 0 {
		a5 = 0
		*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(a5)
		goto u
	}
	c = r
	F = r
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	ag = aS - 9
	ah = 0
	if base.B2i32(23 < uint32(ag))|base.B2i32(int32(1)<<(uint(ag)%32)&8388627 == ah) == ah {
		goto x
	}
	aj = 93
	m.StepsLeft = a - 1
	ak = Fn6136(m, c, aj)
	b = m.M
	a = m.StepsLeft
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if aT == aj {
		goto y
	}
	G = 0
z:
	if G != 0 {
		goto A
	}
	if c&3 == 0 {
		f = c
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aU == 0 {
		goto B
	}
	s = c + 1
	if s&3 == 0 {
		f = s
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aV == 0 {
		j = s
		goto d
	}
	t = c + 2
	if t&3 == 0 {
		f = t
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aW == 0 {
		j = t
		goto d
	}
	al = 3
	u = c + al
	if u&al == 0 {
		f = u
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if aX == 0 {
		j = u
		goto d
	}
	H = c + 4
	if H&3 != 0 {
		j = H
		goto d
	}
	f = H
c:
	am = f - 5
	an = f - 4
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = 4
	ap = am + ao
	I = an + ao
	aq = *(*int32)(unsafe.Add(b, uint32(I)))
	ar = -2139062144
	if (16843008-aq|aq)&ar == ar {
		am = ap
		an = I
		goto C
	}
	as = ap
	J = I
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = 1
	au = as + at
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if aY != 0 {
		as = au
		J = J + at
		goto D
	}
	j = au
d:
	av = j - c
E:
	K = av + c
F:
	if c != i {
		goto G
	}
	y = K
H:
	aI = y + 1
	P = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	a4 = base.B2i32(P == 91)
	if P == 91 {
		goto I
	}
	aJ = 0
J:
	if P == 91 {
		goto K
	}
	aK = y
L:
	r = aJ
	i = aK
	goto v
x:
	ai = 1
	c = c + ai
	F = F + ai
	goto w
y:
	G = ak
	goto z
A:
	K = G + 1
	goto F
B:
	av = 0
	goto E
G:
	if c&3 == 0 {
		g = c
		goto e
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aZ == 0 {
		goto M
	}
	v = c + 1
	if v&3 == 0 {
		g = v
		goto e
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if a0 == 0 {
		k = v
		goto f
	}
	w = c + 2
	if w&3 == 0 {
		g = w
		goto e
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if a1 == 0 {
		k = w
		goto f
	}
	aw = 3
	x = c + aw
	if x&aw == 0 {
		g = x
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if a2 == 0 {
		k = x
		goto f
	}
	L = c + 4
	if L&3 != 0 {
		k = L
		goto f
	}
	g = L
e:
	ax = g - 5
	ay = g - 4
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = 4
	aA = ax + az
	N = ay + az
	aB = *(*int32)(unsafe.Add(b, uint32(N)))
	aC = -2139062144
	if (16843008-aB|aB)&aC == aC {
		ax = aA
		ay = N
		goto N
	}
	aD = aA
	O = N
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = 1
	aF = aD + aE
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if a3 != 0 {
		aD = aF
		O = O + aE
		goto O
	}
	k = aF
f:
	aG = k - c
P:
	aH = aG + 1
	if aH != 0 {
		goto Q
	}
R:
	y = K + i - F
	goto H
M:
	aG = 0
	goto P
Q:
	base.MemoryCopy(m, i, c, aH)
	goto R
I:
	aJ = aI
	goto J
K:
	aK = aI
	goto L
}
func Fn468(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, ax, c, ay, G, H, f, I, J, o, g, K, L, N, az, O int32
	var p, aA, P, h, Q, R, q, i, S, T, U, aB, V, r, aC, W int32
	var j, X, Y, s, k, Z, aa, ab, aD, ac, ad, aE, ae, af, l, ag int32
	var ah, t, n, ai, aj, ak, aF, al, u, aG, v, aH, am, an, w, aI int32
	var x, aJ, aK, y, ao, aL int32
	var z, A, B, C, D, ap, aq, ar, e, as, at, au, av, E, F, d int64
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	m.StepsLeft = b - 1
	c = Fn4618(m, 1, 20)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7200
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	if ax == 77 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aE == 74 {
		goto h
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = af + l
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ah != 48 {
		goto k
	}
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag + al
	l = l + al
	goto j
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	m.StepsLeft = b
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aG == 47 {
		goto l
	}
m:
	m.StepsLeft = b
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = G + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	f = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = H + f
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J != 48 {
		goto o
	}
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + O
	f = f + O
	goto n
p:
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(z)
	if z == -9999999 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aA != 46 {
		goto a
	}
	P = p + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	h = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = P + h
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if R != 48 {
		goto r
	}
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + V
	h = h + V
	goto q
o:
	o = 0
	g = f
	K = J
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = (K - 48) & 255
	if uint32(L) <= 9 {
		goto t
	}
	if g != 0 {
		goto u
	}
	z = -9999999
v:
	goto p
t:
	N = g + (G + 2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	az = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	o = o*10 + L
	g = g + 1
	K = az
	goto s
u:
	z = base.I64_extend_i32_s(o)
	goto v
w:
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(A)
	if A == -9999999 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aC != 46 {
		goto a
	}
	W = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	j = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W + j
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Y != 48 {
		goto y
	}
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = X + ac
	j = j + ac
	goto x
r:
	q = 0
	i = h
	S = R
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = (S - 48) & 255
	if uint32(T) <= 9 {
		goto A
	}
	if i != 0 {
		goto B
	}
	A = -9999999
C:
	goto w
A:
	U = i + (p + 2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	q = q*10 + T
	i = i + 1
	S = aB
	goto z
B:
	A = base.I64_extend_i32_s(q)
	goto C
D:
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(B)
	if B != -9999999 {
		goto d
	}
	goto a
y:
	s = 0
	k = j
	Z = Y
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = (Z - 48) & 255
	if uint32(aa) <= 9 {
		goto F
	}
	if k != 0 {
		goto G
	}
	B = -9999999
H:
	goto D
F:
	ab = k + (r + 2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	s = s*10 + aa
	k = k + 1
	Z = aD
	goto E
G:
	B = base.I64_extend_i32_s(s)
	goto H
h:
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad + ae
	goto i
I:
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(C)
	if C == -9999999 {
		goto a
	}
	goto d
k:
	t = 0
	n = l
	ai = ah
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = (ai - 48) & 255
	if uint32(aj) <= 9 {
		goto K
	}
	if n != 0 {
		goto L
	}
	C = -9999999
M:
	goto I
K:
	ak = n + (af + 1)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	t = t*10 + aj
	n = n + 1
	ai = aF
	goto J
L:
	C = base.I64_extend_i32_s(t)
	goto M
l:
	v = u + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	D = 0
	ap = 4294967296
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch aH - 43 {
	case 0:
		aq = ap
		goto e
	default:
		an = v
		ar = ap
	case 2:
		goto N
	}
O:
	e = -9999999
	m.StepsLeft = b - 1
	as = Fn469(m, l0)
	a = m.M
	b = m.StepsLeft
	if as == e {
		d = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aI != 58 {
		y = w
		E = D
		F = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	m.StepsLeft = b - 1
	at = Fn469(m, l0)
	a = m.M
	b = m.StepsLeft
	if at == -9999999 {
		d = e
		goto b
	}
	au = at * 4294967236
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aJ != 58 {
		y = x
		E = au
		F = D
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	m.StepsLeft = b - 1
	av = Fn469(m, l0)
	a = m.M
	b = m.StepsLeft
	if av == -9999999 {
		d = e
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = aK
	E = au
	F = av
f:
	if y == an {
		d = e
		goto b
	}
	d = ar * (E + as*4294963696 - F) >> 32
b:
	ao = base.I32_wrap_i64(d)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
	if d == -9999999 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0 - ao
	goto m
e:
	am = u + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	an = am
	ar = aq
	goto O
N:
	aq = -4294967296
	goto e
}
func Fn521(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, p, i, j, q, r, f, e, g, s, c, t, u, v, w int32
	var x, y, z, A, k, B, C, D, E, F, G, H, I, J, K, L int32
	var l, N, O, P, Q, R, S, T, U, V, W, X, h, n, Y int32
	_, _, _, _, _, _, _, _, _, _ = x, z, C, E, H, K, O, Q, T, W
	o = m.G0
	d = o - 16
	m.G0 = d
	if l0 != 0 {
		goto d
	}
	i = 0
e:
	j = *(*int32)(unsafe.Add(b, _consts[36]))
	q = *(*int32)(unsafe.Add(b, uint32(j)+20))
	r = *(*int32)(unsafe.Add(b, uint32(j)+16))
	f = r
	e = 1
	g = q * 24
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto g
	}
	if e == 0 {
		goto h
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
d:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	i = p
	goto e
g:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f+8))))
	if s == 0 {
		h = e
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)))
	t = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if t != i {
		h = e
		goto c
	}
	if e != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(b, _consts[37]))
	if w == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	N = *(*int32)(unsafe.Add(b, uint32(l)+12))
	m.StepsLeft = a - 1
	O = Fn2229(m, l+16, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn2229(m, 8570093, 4)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn522(m, c, 2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn2229(m, 8570093, 4)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn522(m, c, 1)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn2229(m, 8581385, 1)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	h = 0
c:
	n = 24
	f = f + n
	e = h
	g = g - n
	goto f
i:
	m.StepsLeft = a - 1
	Fn566(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 8479631
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 8479644
	*(*int32)(unsafe.Add(b, uint32(d))) = 8476888
	m.StepsLeft = a - 1
	Fn567(m, 3, d)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto j
	}
a:
	m.StepsLeft = a
	return
k:
	m.StepsLeft = a - 1
	x = Fn2229(m, 8534696, 4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn2229(m, 8549957, 14)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	B = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	C = Fn2229(m, k+16, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn2229(m, 8549807, 19)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn522(m, c, 2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn2229(m, 8549807, 19)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn522(m, c, 1)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn2229(m, 8573426, 11)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto l
h:
	m.StepsLeft = a - 1
	Fn568(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn569(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, L, s, k, N, g, O, P, Q, t, u, v, l, d, w, x int32
	var R, c, S, y, T, z, U, V, W, X, Y, h, Z, i, aa, A int32
	var j, ab, n, e, B, C, D, E, o, F, G, H, p, I, J, ac int32
	var f, q, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, K int32
	_, _, _, _, _, _, _, _ = P, U, W, ae, ag, aj, al, an
	r = 0
	L = m.G0
	s = 16
	k = L - s
	m.G0 = k
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = l1
	N = m.G0
	g = N - s
	m.G0 = g
	O = *(*int32)(unsafe.Add(b, _consts[37]))
	if O == r {
		goto g
	}
h:
	t = 0
	if t < l0 {
		goto i
	}
	u = t
j:
	v = l0 - 1
	l = l1
	d = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, _consts[37]))
	if d == u {
		goto l
	}
	if w == 0 {
		goto m
	}
n:
	c = *(*int32)(unsafe.Add(b, uint32(l)))
	if c == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(b, _consts[37]))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if T != 0 {
		goto p
	}
	z = y
q:
	if z == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	W = Fn2229(m, 8570557, 1)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	ai = *(*int32)(unsafe.Add(b, _consts[37]))
	if ai == 0 {
		goto s
	}
	if d != v {
		goto e
	}
	m.StepsLeft = a - 1
	al = Fn2229(m, 8581385, 1)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	l = l + 4
	d = d + 1
	goto k
g:
	m.StepsLeft = a - 1
	P = Fn2229(m, 8534696, 4)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return
i:
	u = l0
	goto j
l:
	if w == 0 {
		goto t
	}
f:
	K = 16
	m.G0 = g + K
	m.G0 = k + K
	m.StepsLeft = a
	return
m:
	if d != 0 {
		goto u
	}
	x = 8495937
v:
	*(*int32)(unsafe.Add(b, uint32(g))) = x
	m.StepsLeft = a - 1
	Fn565(m, 8549827, g)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
u:
	x = 8396825
	goto v
p:
	if c&3 == 0 {
		e = c
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if Y == 0 {
		goto w
	}
	h = c + 1
	if h&3 == 0 {
		e = h
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if Z == 0 {
		f = h
		goto d
	}
	i = c + 2
	if i&3 == 0 {
		e = i
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aa == 0 {
		f = i
		goto d
	}
	A = 3
	j = c + A
	if j&A == 0 {
		e = j
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ab == 0 {
		f = j
		goto d
	}
	n = c + 4
	if n&3 != 0 {
		f = n
		goto d
	}
	e = n
c:
	B = e - 5
	C = e - 4
x:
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
		goto x
	}
	H = E
	p = o
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	J = H + I
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ac != 0 {
		H = J
		p = p + I
		goto y
	}
	f = J
d:
	q = f - c
z:
	if y == 0 {
		goto A
	}
	m.StepsLeft = a - 1
	ae = Fn2229(m, c, q)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if v <= d {
		goto b
	}
	m.StepsLeft = a - 1
	ag = Fn2229(m, 8570093, 4)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
o:
	S = *(*int32)(unsafe.Add(b, _consts[37]))
	z = S
	goto q
r:
	m.StepsLeft = a - 1
	U = Fn2229(m, 8534797, 15)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
w:
	q = 0
	goto z
A:
	m.StepsLeft = a - 1
	Fn578(m, c, q)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = a - 1
	aj = Fn2229(m, 8535146, 6)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
t:
	m.StepsLeft = a - 1
	an = Fn2229(m, 8573431, 6)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn574(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var H, c, I, J, u, K, L, N, v, l, n, h, o, O, d, P int32
	var Q, e, R, S, T, U, i, V, j, W, k, X, p, f, w, x int32
	var y, z, q, A, B, C, r, D, E, Y, g, F, Z, aa, s, t int32
	var ab, ac, ad, G, ae, af, ag, ah int32
	_, _, _, _ = P, Z, ac, ae
	H = m.G0
	c = H - 192
	m.G0 = c
	if l1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8507547
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn569(m, 2, c)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	m.G0 = c + 192
	m.StepsLeft = a
	return
g:
	I = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if I != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l0
	G = c - -64
	m.StepsLeft = a - 1
	ae = Fn399(m, G, 128, 8433774, c+32)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8505883
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = G
	m.StepsLeft = a - 1
	Fn569(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
h:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l0
	J = *(*int32)(unsafe.Add(b, _consts[37]))
	if J != 0 {
		goto i
	}
	u = 8549776
j:
	m.StepsLeft = a - 1
	Fn565(m, u, c+48)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if L&4 != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	v = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	l = N * 24
	n = v
	h = 1
	o = v + 20
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(n)+8)))
	if O == 0 {
		s = h
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(o)))
	if d == 0 {
		s = h
		goto f
	}
	if h == 0 {
		goto l
	}
m:
	e = d + 16
	R = *(*int32)(unsafe.Add(b, _consts[37]))
	if R == 0 {
		goto n
	}
	if e&3 == 0 {
		f = e
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if U == 0 {
		goto o
	}
	i = d + 17
	if i&3 == 0 {
		f = i
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if V == 0 {
		g = i
		goto c
	}
	j = d + 18
	if j&3 == 0 {
		f = j
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if W == 0 {
		g = j
		goto c
	}
	k = d + 19
	if k&3 == 0 {
		f = k
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
		g = k
		goto c
	}
	p = d + 20
	if p&3 != 0 {
		g = p
		goto c
	}
	f = p
b:
	w = f - 5
	x = f - 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 4
	z = w + y
	q = x + y
	A = *(*int32)(unsafe.Add(b, uint32(q)))
	B = -2139062144
	if (16843008-A|A)&B == B {
		w = z
		x = q
		goto p
	}
	C = z
	r = q
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 1
	E = C + D
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if Y != 0 {
		C = E
		r = r + D
		goto q
	}
	g = E
c:
	F = g - e
r:
	m.StepsLeft = a - 1
	Z = Fn2229(m, e, F)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
s:
	s = 0
f:
	t = 24
	l = l - t
	n = n + t
	h = s
	o = o + t
	goto k
i:
	u = 8570067
	goto j
a:
	m.StepsLeft = a
	return
e:
	ab = *(*int32)(unsafe.Add(b, _consts[37]))
	if ab != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	ac = Fn2229(m, 8573426, 11)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
l:
	m.StepsLeft = a - 1
	P = Fn2229(m, 8570457, 2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto m
n:
	S = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn578(m, e, S)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto s
o:
	F = 0
	goto r
}
func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, e, s, t, u, v, w, f, g, i, j, k, h, l int32
	var n, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, N, d, o int64
	var p float64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0-8))))
	if q == 0 {
		goto b
	}
	c = l0 - 16
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch r - 1 {
	case 0:
		goto d
	default:
	case 3:
		goto e
	case 5:
		goto f
	}
b:
	m.StepsLeft = b - 1
	C = Fn2549(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	m.StepsLeft = b
	return C
h:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 2
	m.StepsLeft = b
	return l4
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(o)
	m.StepsLeft = b
	return l4
a:
	if d == -9999999 {
		goto h
	}
	o = d
	goto c
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int64)(unsafe.Add(a, uint32(B)+8))
	d = N
	goto a
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int64)(unsafe.Add(a, uint32(A)+48))
	p = base.F64_div(base.F64_convert_i64_s(L), float64(1e+06))
	if base.F64_eq(p, float64(-1)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l4))) = p
	m.StepsLeft = b
	return l4
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if y != 1937334628 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int64)(unsafe.Add(a, uint32(z)+72))
	d = K
	goto a
f:
	f = l1 + 16
	g = 8401557
	i = 6
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if j == k {
		goto m
	}
	n = j - k
n:
	if n != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	J = int64(*(*int32)(unsafe.Add(a, uint32(x)+68)))
	d = J
	goto a
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	switch e - 100 {
	case 0:
		goto o
	case 1, 3, 6, 7, 8:
		goto b
	case 2:
		goto j
	case 4:
		goto p
	case 5:
		goto q
	case 9:
		goto i
	default:
	}
	if e == 115 {
		goto r
	}
	if e != 121 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int64)(unsafe.Add(a, uint32(s)))
	d = E
	goto a
r:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int64)(unsafe.Add(a, uint32(w)+40))
	d = I
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int64)(unsafe.Add(a, uint32(v)+32))
	d = H
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int64)(unsafe.Add(a, uint32(u)+24))
	d = G
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int64)(unsafe.Add(a, uint32(t)+16))
	d = F
	goto a
m:
	h = 1
	l = i - h
	if l != 0 {
		f = f + h
		g = g + h
		i = l
		goto l
	}
	n = 0
	goto n
k:
	o = -1
	goto c
g:
	m.StepsLeft = b
	return 0
}
func Fn700(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, R, r, s, y, S, z, t, T, A, B, U, V, C, D, u int32
	var v, e, E, c, W, f, X, F, G, w, x, H, I, Y, Z, J int32
	var g, K, h, L, aa, N, O, P, Q, ab, i, j, k, l, n, ac int32
	var o, p, q, ad, ae, af int32
	_ = ae
	d = 0
	R = m.G0
	r = R - 16
	m.G0 = r
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(s) {
		goto g
	}
	if s == 0 {
		o = d
		p = d
		q = d
		goto a
	}
	t = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if T == 6 {
		goto h
	}
	A = 1
	B = r + 12
	m.StepsLeft = a - 1
	U = Fn2829(m, t, B, A)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		C = B
		goto f
	}
	i = 0
	j = t
	k = 9
	l = A
	n = 4
c:
	m.StepsLeft = a - 1
	Fn2807(m, k, l, i, n, j)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
i:
	m.G0 = r + 16
	m.StepsLeft = a
	return
a:
	ad = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	ae = Fn693(m, ad-8, p, q, 0, o, 1)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto i
d:
	o = e
	p = u
	q = v
	goto a
g:
	y = 0
	m.StepsLeft = a - 1
	Fn2806(m, y, 2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		z = 0
		i = z
		j = y
		k = 1
		l = d
		n = z
		goto c
	}
b:
	m.StepsLeft = a
	return
f:
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	u = D + 16
	v = *(*int32)(unsafe.Add(b, uint32(D)+12))
	if s != 2 {
		goto j
	}
	e = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if E == 8 {
		goto k
	}
	N = E
l:
	if N&255 == 1 {
		o = 0
		p = u
		q = v
		goto a
	}
	O = 0
	P = 2
	Q = *(*int32)(unsafe.Add(b, _consts[38]))
	if Q == O {
		goto m
	}
	ab = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	i = ab + 16
	j = e
	k = 4
	l = P
	n = 0
	goto c
h:
	C = t
	goto f
j:
	o = 0
	p = u
	q = v
	goto a
k:
	c = *(*int32)(unsafe.Add(b, _consts[38]))
	if c == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(W)+16))
	if f == c {
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if X&1 != 0 {
		goto n
	}
	J = f
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(J)+8))
	K = base.B2i32(g == c)
	if g == c {
		h = K
		goto e
	}
	if g != 0 {
		J = g
		goto o
	}
	h = K
e:
	L = h
p:
	if L != 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	N = aa
	goto l
n:
	F = *(*int32)(unsafe.Add(b, uint32(f)+268))
	if F == 0 {
		goto q
	}
	G = F + 1
	w = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = G - 1
	H = 0
	I = base.B2i32(x != H)
	if x == H {
		h = I
		goto e
	}
	Y = *(*int32)(unsafe.Add(b, uint32(f)+284))
	Z = *(*int32)(unsafe.Add(b, uint32(Y+w)))
	if Z != c {
		G = x
		w = w + 4
		goto r
	}
	h = I
	goto e
q:
	L = 0
	goto p
m:
	i = O
	j = e
	k = 9
	l = P
	n = 19
	goto c
}
func Fn772(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, e, p, q, r, d, s, t, u, v, f int32
	var g, w, x, y, z, h, A, B, C, D, i, E int32
	var F, G int64
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	o = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	if l == 8 {
		goto c
	}
	e = 0
d:
	m.StepsLeft = b - 1
	p = Fn2838(m, k, e, 8526423, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d-24))))
	if s == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d-20)))
	switch y - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	e = l0 + 16
	goto d
b:
	m.StepsLeft = b
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn702(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	Fn702(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(d-16)))
	i = 4
	E = *(*int32)(unsafe.Add(a, uint32(d-i)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = D + E*3600
	goto a
g:
	G = *(*int64)(unsafe.Add(a, uint32(d-16)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(G)
	goto a
i:
	F = *(*int64)(unsafe.Add(a, uint32(g)+176))
	z = *(*int32)(unsafe.Add(a, uint32(d-16)))
	m.StepsLeft = b - 1
	h = Fn480(m, F, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	m.StepsLeft = b - 1
	Fn496(m, h)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, d, r, s, t, u, g, v, h, w, f, i, j, k int32
	var e, x, l, y, z, A, n, B, o, C, D int32
	_, _ = t, z
	p = m.G0
	c = p - 32
	m.G0 = c
	if 2147483656 < uint32(l2-2147483640) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn4098(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2147483640
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 16
	s = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	t = Fn2795(m, s, 0, 8513270, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g&64 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	f = 1
	i = int32(uint32(l1)>>(uint(f)%32)) & f
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(i)
	j = (l1 ^ -1) & f
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(j)
	k = l2 + i + j
	if 2147483640 <= k {
		goto e
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	goto a
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	m.StepsLeft = b - 1
	e = Fn4098(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2147483640
	l = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + l
	y = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	z = Fn2795(m, y, 0, 8559208, c+l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n&64 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	o = B - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto a
	}
	if n&128 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
f:
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn797(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, c, aD, aE, aF, aG, i, aH, aI, z, aJ, aK, aL, P, aM, aN int32
	var Q, d, aO, r, aP, s, aQ, R, t, aR, A, j, S, T, U, V int32
	var B, W, X, Y, C, Z, aa, aS, n, u, ab, e, D, o, f, ac int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, h, ad, k, a1, ae, E, a2, af int32
	var F, a3, ag, G, a4, ah, H, a5, ai, I, a6, aj, ak, a7, J, al int32
	var a8, am, an, v, a9, K, ba, bb, p, bc, bd, g, be, w, bf, x int32
	var bg, ao, y, bh, L, l, ap, aq, ar, as, N, at, au, av, O, aw int32
	var ax, bi, q, ay, bj, bk, az, bl, bm, aA, bn, bo, aB, bp int32
	var bq float32
	_ = bn
	aC = m.G0
	c = aC - 32
	m.G0 = c
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aD != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	aF = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF
	i = 9164224
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aH = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH
	z = c + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	m.StepsLeft = b - 1
	Fn2851(m, z, 8400760, 3, base.B2i32(aJ != 0))
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bq = *(*float32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn2849(m, z, 8407282, 6, base.I32_trunc_sat_f32_s(bq))
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if P != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn2850(m, c+16, 8499255, 11)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d&3 == 0 {
		j = d
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aO == 0 {
		goto t
	}
	r = d + 1
	if r&3 == 0 {
		j = r
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aP == 0 {
		n = r
		goto c
	}
	s = d + 2
	if s&3 == 0 {
		j = s
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aQ == 0 {
		n = s
		goto c
	}
	R = 3
	t = d + R
	if t&R == 0 {
		j = t
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aR == 0 {
		n = t
		goto c
	}
	A = d + 4
	if A&3 != 0 {
		n = A
		goto c
	}
	j = A
b:
	S = j - 5
	T = j - 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 4
	V = S + U
	B = T + U
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = B
		goto u
	}
	Y = V
	C = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aS != 0 {
		Y = aa
		C = C + Z
		goto v
	}
	n = aa
c:
	u = n - d
w:
	ab = 0
	e = 5381
	D = ab
	o = ab
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = d + D
	ac = u + o
	if 8 <= uint32(ac) {
		goto y
	}
	k = d - o
	switch ac - 1 {
	case 0:
		goto z
	case 1:
		ai = e
		I = k
		goto g
	case 2:
		goto A
	case 3:
		ag = e
		G = k
		goto h
	case 4:
		goto B
	case 5:
		ae = e
		E = k
		goto i
	case 6:
		goto C
	default:
		J = e
	}
D:
	al = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	am = al + (a8|J)<<2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an == -1 {
		goto F
	}
	v = an + al
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a9 != J|-2147483648 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if ba != u {
		goto f
	}
	m.StepsLeft = b - 1
	bb = Fn6131(m, K+16, d, u)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		p = v
		goto j
	}
f:
	am = v + 12
	goto E
k:
	m.G0 = c + 32
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	Fn2854(m, z, 8499255, 11, P)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto s
l:
	m.StepsLeft = b - 1
	bn = Fn4465(m, aA, c+16)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aB = i + 16
	bp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bp != 0 {
		i = aB
		goto q
	}
	goto k
t:
	u = 0
	goto w
G:
	if p == 0 {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	aA = az
	goto l
y:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	aU = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	aV = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	aW = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	h = 33
	ad = 8
	e = aT + (aU+(aV+(aW+(aX+(aY+(aZ+(a0+e*h)*h)*h)*h)*h)*h)*h)*h
	D = D + ad
	o = o - ad
	goto x
m:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	J = a7 + aj*33
	goto D
g:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	aj = a6 + ai*33
	ak = I + 1
	goto m
n:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	ai = a5 + ah*33
	I = H + 1
	goto g
h:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ah = a4 + ag*33
	H = G + 1
	goto n
o:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	ag = a3 + af*33
	G = F + 1
	goto h
i:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	af = a2 + ae*33
	F = E + 1
	goto o
C:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	ae = a1 + e*33
	E = d - o + 1
	goto i
z:
	aj = e
	ak = k
	goto m
A:
	ah = e
	H = k
	goto n
B:
	af = e
	F = k
	goto o
j:
	goto G
F:
	p = 0
	goto j
H:
	m.StepsLeft = b - 1
	bc = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	if g&3 == 0 {
		l = g
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if be == 0 {
		goto I
	}
	w = g + 1
	if w&3 == 0 {
		l = w
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bf == 0 {
		q = w
		goto e
	}
	x = g + 2
	if x&3 == 0 {
		l = x
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bg == 0 {
		q = x
		goto e
	}
	ao = 3
	y = g + ao
	if y&ao == 0 {
		l = y
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bh == 0 {
		q = y
		goto e
	}
	L = g + 4
	if L&3 != 0 {
		q = L
		goto e
	}
	l = L
d:
	ap = l - 5
	aq = l - 4
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 4
	as = ap + ar
	N = aq + ar
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	au = -2139062144
	if (16843008-at|at)&au == au {
		ap = as
		aq = N
		goto J
	}
	av = as
	O = N
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 1
	ax = av + aw
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bi != 0 {
		av = ax
		O = O + aw
		goto K
	}
	q = ax
e:
	ay = q - g
L:
	m.StepsLeft = b - 1
	Fn2856(m, l1, g, ay, c)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bk
	goto l
I:
	ay = 0
	goto L
}
func Fn823(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, A, c, l, d, B, n, e, C, o, p, D, E, q, r, s int32
	var F, G, t, u, v, H, I, f, J, K, w, L, N, x, y, z int32
	var g, h, i, j, O, P, Q, R int32
	_ = Q
	k = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(d-4) <= 4294967292 {
		goto g
	}
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto h
	}
	o = 1
	p = c + 28
	m.StepsLeft = b - 1
	D = Fn2829(m, e, p, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		q = p
		goto c
	}
	x = e
	y = o
	z = 4
i:
	g = z
	h = x
	i = 9
	j = y
d:
	m.StepsLeft = b - 1
	Fn2807(m, i, j, 0, g, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s + 16
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	m.StepsLeft = b - 1
	Q = Fn2276(m, P^1, c+8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto j
g:
	m.StepsLeft = b - 1
	Fn2806(m, 1, 3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		n = 0
		g = n
		h = n
		i = l
		j = k
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	r = 1
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if d == r {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch G - 2 {
	case 0:
		goto k
	case 1:
		t = r
		goto e
	default:
	}
	u = 2
	v = l0 - -64
	m.StepsLeft = b - 1
	H = Fn2819(m, v, c+27, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto f
	}
	g = 2
	h = v
	i = 9
	j = u
	goto d
h:
	q = e
	goto c
f:
	if d != 3 {
		goto b
	}
	f = l0 + 80
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == 4 {
		goto l
	}
	w = 3
	m.StepsLeft = b - 1
	L = Fn2822(m, f, c+16, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto b
	}
	x = f
	y = w
	z = 0
	goto i
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(t)
	goto f
k:
	t = 0
	goto e
l:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	goto b
}
func Fn828(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, I, J, j, K, L, t, u, N, v, o, c, g, O, P, Q int32
	var d, w, R, S, T, k, U, l, V, x, n, W, p, e, y, z int32
	var A, B, q, C, D, E, r, F, G, X, h, f, i, Y, H, Z int32
	var aa, ab, ac, ad int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s) <= 2 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2806(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn2807(m, 1, j, j, j, j)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	switch v - 1 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
b:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if ad != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
j:
	L = *(*int32)(unsafe.Add(a, _consts[43]))
	t = *(*int32)(unsafe.Add(a, _consts[44]))
	if t != 0 {
		goto k
	}
	u = 0
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = N
	o = L
	c = u
	goto f
g:
	I = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if I != 0 {
		goto j
	}
	v = s
	o = 0
	c = 8581403
	goto f
a:
	m.StepsLeft = b
	return
k:
	u = t + 16
	goto l
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c != 0 {
		goto m
	}
	if w != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4338(m, d+8)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 6
	ac = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	O = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if O != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4338(m, g+8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	goto e
o:
	m.StepsLeft = b - 1
	Fn2897(m, g, o)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
m:
	if w != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4338(m, d+8)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c&3 == 0 {
		e = c
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if T == 0 {
		goto q
	}
	k = c + 1
	if k&3 == 0 {
		e = k
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if U == 0 {
		h = k
		goto d
	}
	l = c + 2
	if l&3 == 0 {
		e = l
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if V == 0 {
		h = l
		goto d
	}
	x = 3
	n = c + x
	if n&x == 0 {
		e = n
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if W == 0 {
		h = n
		goto d
	}
	p = c + 4
	if p&3 != 0 {
		h = p
		goto d
	}
	e = p
c:
	y = e - 5
	z = e - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 4
	B = y + A
	q = z + A
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = q
		goto r
	}
	E = B
	r = q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 1
	G = E + F
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if X != 0 {
		E = G
		r = r + F
		goto s
	}
	h = G
d:
	f = h - c
t:
	m.StepsLeft = b - 1
	i = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	H = i + 16
	if f != 0 {
		goto u
	}
v:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(f+H))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	goto b
p:
	m.StepsLeft = b - 1
	Fn2901(m, d, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
q:
	f = 0
	goto t
u:
	base.MemoryCopy(m, H, c, f)
	goto v
n:
	m.StepsLeft = b - 1
	Fn2899(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
}
func Fn1026(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, n, A, o, p, q, r, B, C, c, D, d, E, F, G int32
	var H, I, J, K, s, t, g, h, i, j, L, k, u, v, w, N int32
	var x, O, l, P, Q, R, S, y, T, z, U, V, W int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == e {
		goto d
	}
	o = l0 + 48
	p = 1
	q = 6
	r = 9
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 10 {
		goto e
	}
	c = o
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 7 {
		g = c
		h = r
		i = p
		j = q
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(E) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn4449(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I - 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if J != 7 {
		g = c
		h = r
		i = p
		j = q
		goto b
	}
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if K&8 == 0 {
		goto g
	}
	s = 1
	if f == s {
		goto h
	}
	t = f
i:
	g = c
	h = 11
	i = t
	j = 0
b:
	m.StepsLeft = b - 1
	Fn2807(m, h, i, 0, j, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	k = l0 + 73
	u = f
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u - 1
	if v == 0 {
		goto k
	}
	w = k - 9
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if N != 0 {
		goto l
	}
m:
	l = k + 16
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Q = Fn4465(m, P, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		k = l
		u = v
		goto j
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l-16))))
	if S != 0 {
		goto n
	}
o:
	z = 0
	m.StepsLeft = b - 1
	Fn4551(m, z, 8507751, z)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	n = 1
	m.StepsLeft = b - 1
	Fn2806(m, n, -1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		g = e
		h = n
		i = e
		j = e
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	c = C + 8
	goto f
h:
	t = s
	goto i
k:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	m.StepsLeft = b
	return
l:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(l-25)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = T - 1
	goto o
}
func Fn1120(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, i, t, j, u, k, v, g, w, l, n, x, y, o, p int32
	var q, r, z, A, d, e, B, C, f, D, h, E, F int32
	var G int64
	s = m.G0
	c = s - 16
	m.G0 = c
	i = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != i {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	n = 1
	m.StepsLeft = b - 1
	x = Fn2829(m, g, c+12, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	o = n
	p = g
	q = 9
	r = 4
g:
	m.StepsLeft = b - 1
	Fn2807(m, q, o, 0, r, p)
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
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) <= 1 {
		goto h
	}
	m.StepsLeft = b - 1
	f = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	h = f + 16
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(E)
	G = *(*int64)(unsafe.Add(a, uint32(v-16)))
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	m.StepsLeft = b - 1
	Fn1258(m, c, h, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = A
	goto c
d:
	j = 1
	m.StepsLeft = b - 1
	Fn2806(m, j, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		k = 0
		o = k
		p = 0
		q = i
		r = k
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	d = l
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if B&64 == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
i:
	base.MemoryCopy(m, h, d+16, e)
	goto j
}
func Fn1138(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, c, g, z, h, i, A, B, q, r, s, C, D, j, k int32
	var E, t, u, F, G, l, n, o, p, H, I, v, J, K, L, N int32
	var e, f, w, x, O int32
	d = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(g) {
		goto i
	}
	if g == 0 {
		goto j
	}
	h = l0 + 48
	i = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch A - i {
	case 0:
		q = i
		r = d
		goto c
	default:
	case 3:
		goto k
	}
	s = 1
	m.StepsLeft = b - 1
	C = Fn2822(m, h, c+12, s)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		l = h
		n = i
		o = s
		p = 9
		goto d
	}
	j = 0
l:
	if g != 2 {
		goto e
	}
	k = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto m
	}
	u = 2
	m.StepsLeft = b - 1
	F = Fn2822(m, k, c+8, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto n
	}
	l = k
	n = 0
	o = u
	p = 9
d:
	m.StepsLeft = b - 1
	Fn2807(m, p, o, 0, n, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
o:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	O = 1
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(O)
	goto o
g:
	L = 11165652
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, _consts[47])) = N
	e = 1
	f = 11165664
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 624 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = 624
	m.StepsLeft = b - 1
	Fn904(m, L)
	a = m.M
	b = m.StepsLeft
	goto f
b:
	m.StepsLeft = b - 1
	Fn909(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
r:
	*(*int32)(unsafe.Add(a, _consts[49])) = 1
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8504277, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	if j != 0 {
		goto b
	}
	goto g
h:
	if v == 1 {
		goto r
	}
	goto e
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = I
	goto h
i:
	m.StepsLeft = b - 1
	Fn2806(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		l = d
		n = d
		o = d
		p = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	j = q
	goto l
k:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	q = 0
	r = B
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	v = t
	goto h
q:
	w = 4
	x = *(*int32)(unsafe.Add(a, uint32(f-w)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e + (int32(uint32(x)>>30)^x)*1812433253
	e = e + 1
	f = f + w
	goto p
}
func Fn1206(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, c, o, z, e, A, B, p, C, D, f, E, F, q, G int32
	var H, g, r, I, J, h, s, t, K, L, i, j, k, u, v, w int32
	var x, N, O, l, n, P, Q, R int32
	d = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o&-2 != 2 {
		goto g
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto h
	}
	p = 1
	m.StepsLeft = b - 1
	C = Fn2829(m, e, c+12, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	i = e
	j = p
	k = 4
d:
	u = k
	v = i
	w = j
	x = 9
i:
	m.StepsLeft = b - 1
	Fn2807(m, x, w, 0, u, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1207(m, l1, P, Q, n, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto j
k:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = O
	n = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		u = 0
		v = d
		w = d
		x = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	f = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto l
	}
	q = 2
	m.StepsLeft = b - 1
	G = Fn2822(m, f, c+4, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto e
	}
	i = f
	j = q
	k = 0
	goto d
h:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	goto c
e:
	if o == 2 {
		goto m
	}
	g = l0 + 80
	r = 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch I - r {
	case 0:
		h = 0
		s = r
		goto f
	default:
	case 3:
		goto n
	}
	t = 3
	m.StepsLeft = b - 1
	K = Fn2822(m, g, c+8, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto k
	}
	i = g
	j = t
	k = 1
	goto d
l:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	goto e
m:
	l = 0
	n = 1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	l = h
	n = s
	goto b
n:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	h = J
	s = 0
	goto f
}
func Fn1207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, j, k, l, v, d, e, n, o, p, q, r, b, w, x, s int32
	var f, y, t, z, A, B, C, g, D, u, h int32
	if l2 < 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l2) <= uint32(l) {
		d = l2
		e = l
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	h = 6
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	m.StepsLeft = c
	return
b:
	if l3 == 0 {
		goto f
	}
	b = e - d
c:
	if e == b {
		goto g
	}
	s = l1 + d + 16
	if 2 <= uint32(b) {
		goto h
	}
	if b == 0 {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[50])))
	g = C
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if D&64 != 0 {
		goto j
	}
	u = 262
k:
	h = u
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = 0
	if uint32(j-l2) <= uint32(i) {
		goto l
	}
	k = j
m:
	d = k
	e = i
	goto b
l:
	k = i + l2
	goto m
f:
	if l4 < 0 {
		goto n
	}
	q = e - d
	if uint32(l4) < uint32(q) {
		goto o
	}
	r = q
p:
	b = r
	goto c
n:
	n = e - d
	o = 0
	if uint32(o-l4) <= uint32(n) {
		goto q
	}
	p = o
r:
	b = p
	goto c
q:
	p = n + l4
	goto r
o:
	r = l4
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if w&64 != 0 {
		h = 6
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	h = 262
	goto a
h:
	m.StepsLeft = c - 1
	f = Fn4609(m, b&-8+24)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	t = f + 16
	if b != 0 {
		goto t
	}
u:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b+t))) = uint8(z)
	g = f
	goto d
s:
	m.StepsLeft = c
	return
t:
	base.MemoryCopy(m, t, s, b)
	goto u
i:
	A = *(*int32)(unsafe.Add(a, _consts[45]))
	g = A
	goto d
j:
	u = 6
	goto k
}
func Fn1214(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, f, i, x, j, y, k, g, z, l, n, A, B, o, p, q int32
	var r, C, D, c, d, E, s, t, F, G, e, H, u, I, h, J int32
	var v int32
	w = m.G0
	f = w - 16
	m.G0 = f
	i = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != i {
		goto e
	}
	g = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	n = 1
	m.StepsLeft = b - 1
	A = Fn2829(m, g, f+12, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto g
	}
	o = n
	p = g
	q = 9
	r = 4
h:
	m.StepsLeft = b - 1
	Fn2807(m, q, o, 0, r, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto i
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[51]))))
	if t == s {
		goto j
	}
	m.StepsLeft = b - 1
	e = Fn4609(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	u = e + 16
	if d != 0 {
		goto k
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(t)
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(I)
	h = e
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if J&64 != 0 {
		goto n
	}
	v = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = D
	goto c
e:
	j = 1
	m.StepsLeft = b - 1
	Fn2806(m, j, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		k = 0
		o = k
		p = 0
		q = i
		r = k
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	c = l
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	E = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto b
d:
	h = c
	goto m
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	goto d
k:
	base.MemoryCopy(m, u, c+16, d)
	goto l
n:
	v = 6
	goto o
}
func Fn1215(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, f, i, x, j, y, k, g, z, l, n, A, B, o, p, q int32
	var r, C, D, c, d, E, s, t, F, G, e, H, u, I, h, J int32
	var v int32
	w = m.G0
	f = w - 16
	m.G0 = f
	i = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != i {
		goto e
	}
	g = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	n = 1
	m.StepsLeft = b - 1
	A = Fn2829(m, g, f+12, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto g
	}
	o = n
	p = g
	q = 9
	r = 4
h:
	m.StepsLeft = b - 1
	Fn2807(m, q, o, 0, r, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto i
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s&255)+uint32(_consts[52]))))
	if t == s {
		goto j
	}
	m.StepsLeft = b - 1
	e = Fn4609(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	u = e + 16
	if d != 0 {
		goto k
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(t)
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(I)
	h = e
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if J&64 != 0 {
		goto n
	}
	v = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = D
	goto c
e:
	j = 1
	m.StepsLeft = b - 1
	Fn2806(m, j, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		k = 0
		o = k
		p = 0
		q = i
		r = k
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	c = l
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	E = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto b
d:
	h = c
	goto m
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	goto d
k:
	base.MemoryCopy(m, u, c+16, d)
	goto l
n:
	v = 6
	goto o
}
func Fn1228(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, c, y, h, z, e, A, B, i, C, D, f, E, F, j int32
	var G, H, k, l, n, o, p, q, I, d, r, J, s, t, K, L int32
	var u, v, N, O, w int32
	g = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto d
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	C = Fn2829(m, e, c+12, i)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		k = e
		l = i
		goto f
	}
g:
	f = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 6 {
		goto h
	}
	j = 2
	m.StepsLeft = b - 1
	G = Fn2829(m, f, c+8, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	k = f
	l = j
f:
	n = 4
	o = k
	p = l
	q = 9
i:
	m.StepsLeft = b - 1
	Fn2807(m, q, p, 0, n, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t == 0 {
		goto k
	}
	u = 16
	m.StepsLeft = b - 1
	v = Fn1229(m, d+u, r, s+u, t)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	O = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if O&64 != 0 {
		goto l
	}
	w = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
d:
	h = 2
	m.StepsLeft = b - 1
	Fn2806(m, h, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		n = 0
		o = g
		p = g
		q = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	J = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
l:
	w = 6
	goto m
}
func Fn1295(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, c, p, q, d, g, r, s, G, h, H, I, e, t, i, u int32
	var v, J, j, f, w, k, x, l, K, n, L, y, N, o, z, A int32
	var B, O, C, D, P, E, Q int32
	F = m.G0
	c = F - 32
	m.G0 = c
	p = c + 31
	if l2 < 0 {
		goto a
	}
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(I)
	e = l2
	t = p
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = t - 1
	u = 10
	v = base.I32_div_u_s(e, u)
	J = e - v*u | 48
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(J)
	if 9 < uint32(e) {
		e = v
		t = i
		goto b
	}
	j = i
c:
	f = p - j
	w = l2 + f + 6
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k != 0 {
		goto d
	}
	n = w
e:
	m.StepsLeft = a - 1
	Fn4634(m, l0, n)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	N = *(*int32)(unsafe.Add(b, uint32(y)+12))
	o = y
	z = n
	A = N
g:
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = z
	B = o + A
	O = 14963
	*(*uint16)(unsafe.Add(b, uint32(B)+16)) = uint16(O)
	C = B + 18
	if f != 0 {
		goto h
	}
i:
	D = C + f
	P = 8762
	*(*uint16)(unsafe.Add(b, uint32(D))) = uint16(P)
	E = D + 2
	if l2 != 0 {
		goto j
	}
k:
	Q = 15138
	*(*uint16)(unsafe.Add(b, uint32(E+l2))) = uint16(Q)
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(q)
	d = q - l2
	g = c + 30
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 10
	s = base.I32_div_u_s(d, r)
	G = d - s*r | 48
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(G)
	h = g - 1
	if 9 < uint32(d) {
		d = s
		g = h
		goto l
	}
	H = 45
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(H)
	j = h
	goto c
d:
	x = *(*int32)(unsafe.Add(b, uint32(k)+12))
	l = x + w
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(l) < uint32(K) {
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
j:
	base.MemoryCopy(m, E, l1, l2)
	goto k
}
func Fn1306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, E, c, h, F, i, s, G, H, e, I, t, J, j, K, k int32
	var l, u, L, n, v, w, N, O, f, x, P, o, p, Q, R, S int32
	var T, U, V, y, q, W, X, Y, Z, aa, z, A, B, ab, ac, ad int32
	var d, C, ae, D, af, ag, ah, g int32
	_, _, _ = I, P, ac
	r = 0
	E = m.G0
	c = E - 112
	m.G0 = c
	base.MemoryFill(m, c+28, r, int32(44))
	h = -1
	if l0 == r {
		g = h
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if F == 0 {
		g = h
		goto c
	}
	i = 8446267
	s = 0
	G = int32(*(*int8)(unsafe.Add(b, _consts[53])))
	m.StepsLeft = a - 1
	H = Fn6130(m, 8515888, G, 4)
	b = m.M
	a = m.StepsLeft
	if H == s {
		goto e
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[53])))
	I = base.B2i32(e == 114)
	if e == 114 {
		goto f
	}
	t = 268435456
g:
	m.StepsLeft = a - 1
	J = Fn6135(m, i, 43)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		goto h
	}
	j = t
i:
	m.StepsLeft = a - 1
	K = Fn6135(m, i, 120)
	b = m.M
	a = m.StepsLeft
	if K != 0 {
		goto j
	}
	k = j
k:
	if e == 114 {
		goto l
	}
	l = k | 4096
m:
	if e == 119 {
		goto n
	}
	u = l
o:
	L = m.G0
	n = L - 16
	m.G0 = n
	m.StepsLeft = a - 1
	v = Fn5994(m, l0, n+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	w = -1
	if v == w {
		goto p
	}
	N = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	O = Fn5990(m, v, N, u|base.B2i32(e == 97))
	b = m.M
	a = m.StepsLeft
	f = O
q:
	m.G0 = n + 16
	if f < 0 {
		o = s
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn6086(m, f, i)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		o = x
		goto d
	}
	m.StepsLeft = a - 1
	P = Fn5982(m, f)
	b = m.M
	a = m.StepsLeft
	o = 0
d:
	p = o
r:
	if p == 0 {
		goto s
	}
	m.StepsLeft = a - 1
	Fn228(m, c+72, p, l0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l2 != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	U = Fn4590(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 424
	q = U
u:
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a - 1
	Fn4429(m, q, 0, y, l2)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l1)+8)) = 70368744177664
	if l2 != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	Z = Fn4601(m, 131072)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = Z
w:
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = z
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	A = 0
	B = c + 28
	m.StepsLeft = a - 1
	Fn4429(m, B, 8, A, l2)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn508(m, c+72, l2, 1, 425, c+16)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if C&64 != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(b, uint32(d)))
	D = ae - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = D
	if D != 0 {
		goto b
	}
	if C&128 != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4476(m, B)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn236(m, c+72)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = A
c:
	m.G0 = c + 112
	m.StepsLeft = a
	return g
e:
	*(*int32)(unsafe.Add(b, _consts[55])) = 28
	p = 0
	goto r
f:
	t = 67108864
	goto g
h:
	j = 335544320
	goto i
j:
	k = j | 16384
	goto k
l:
	l = k
	goto m
n:
	u = l | 32768
	goto o
p:
	*(*int32)(unsafe.Add(b, _consts[55])) = 44
	f = w
	goto q
s:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn4545(m, 32, 8474291, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		g = h
		goto c
	}
a:
	m.StepsLeft = a
	return 0
t:
	m.StepsLeft = a - 1
	S = Fn4614(m, 44)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = 423
	q = S
	goto u
v:
	m.StepsLeft = a - 1
	X = Fn4614(m, 131072)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = X
	goto w
x:
	m.StepsLeft = a - 1
	Fn6156(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn1339(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, e, w, f, x, g, h, i, y, j, k, l, n, z, A int32
	var B, o, C, p, d, D, E, F, G, H, I, J, q, K, L, r int32
	var N, s, O, P, Q, R, t, S, T, U, u, V, W, X int32
	_ = I
	v = m.G0
	c = v - 16
	m.G0 = c
	e = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != e {
		goto d
	}
	h = l0 + 48
	i = 9
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == i {
		goto e
	}
	j = 14
	k = i
	l = h
	n = 1
f:
	m.StepsLeft = b - 1
	Fn2807(m, k, n, 0, j, l)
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
e:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	o = Fn4135(m, A, 8493056, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn533(m, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	F = Fn4133(m, d, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	H = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	I = Fn2846(m, l1, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn2908(m, K, q, 8407604, 6, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N - 1
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(s)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn2911(m, O, s, P, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(t)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn2910(m, S, t, 8460325, 7, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(u)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn2910(m, V, u, 8469272, 10, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
d:
	f = 1
	m.StepsLeft = b - 1
	Fn2806(m, f, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		g = 0
		j = g
		k = e
		l = 0
		n = g
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
}
func Fn1425(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, S, c, s, t, T, u, v, w, U, n, V, W, X, Y, Z int32
	var x, y, z, A, B, C, D, E, aa, o, F, ab, d, ac, ad, ae int32
	var i, af, j, ag, k, ah, p, e, G, H, I, J, q, K, L, N int32
	var r, O, P, ai, g, f, h, aj, Q, ak, R int32
	l = 0
	S = m.G0
	c = S - 4112
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(s) {
		goto h
	}
	if s == 0 {
		o = l
		goto d
	}
	v = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w != 9 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, _consts[59]))
	n = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U != V {
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = Y
d:
	m.StepsLeft = b - 1
	F = Fn1420(m, o)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if F == 0 {
		goto e
	}
	d = c + 15
	m.StepsLeft = b - 1
	ac = Fn2414(m, F, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto l
	}
	R = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
e:
	m.G0 = c + 4112
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2807(m, B, D, 0, E, C)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
h:
	t = 1
	m.StepsLeft = b - 1
	Fn2806(m, 0, t)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		u = 0
		B = t
		C = u
		D = l
		E = u
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	x = 1
	y = *(*int32)(unsafe.Add(a, _consts[60]))
	if y != 0 {
		goto n
	}
	z = 9
o:
	if y != 0 {
		goto p
	}
	A = 15
q:
	B = z
	C = v
	D = x
	E = A
	goto f
i:
	if w != 1 {
		goto g
	}
	o = l
	goto d
r:
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto g
j:
	W = *(*int32)(unsafe.Add(a, _consts[61]))
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if W != X {
		goto r
	}
	goto k
n:
	z = x
	goto o
p:
	A = 0
	goto q
l:
	if d&3 == 0 {
		e = d
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ae == 0 {
		goto s
	}
	i = c + 16
	if i&3 == 0 {
		e = i
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if af == 0 {
		g = i
		goto c
	}
	j = c + 17
	if j&3 == 0 {
		e = j
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ag == 0 {
		g = j
		goto c
	}
	k = c + 18
	if k&3 == 0 {
		e = k
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ah == 0 {
		g = k
		goto c
	}
	p = c + 19
	if p&3 != 0 {
		g = p
		goto c
	}
	e = p
b:
	G = e - 5
	H = e - 4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 4
	J = G + I
	q = H + I
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = q
		goto t
	}
	N = J
	r = q
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = N + O
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ai != 0 {
		N = P
		r = r + O
		goto u
	}
	g = P
c:
	f = g - d
v:
	m.StepsLeft = b - 1
	h = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	Q = h + 16
	if f != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(f+Q))) = uint8(ak)
	R = 262
	goto m
s:
	f = 0
	goto v
w:
	base.MemoryCopy(m, Q, d, f)
	goto x
}
func Fn1443(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, c, C, D, E, d, F, G, q, H, I, J, K, L, r int32
	var N, O, P, Q, s, i, e, t, R, S, j, k, T, u, l, v int32
	var g, h, U, w, V, W, x, n, y, o, z, X, Y, Z, aa, ab int32
	var A, ac, ad, B int32
	_ = R
	p = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f + -4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f + -8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f + -12
	m.StepsLeft = b - 1
	D = Fn2837(m, C, 8462898, f+-32)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != -1 {
		goto f
	}
g:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	d = Fn4618(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	q = *(*int32)(unsafe.Add(a, uint32(c)+60))
	H = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	I = Fn4620(m, q+16, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 9205536
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	K = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K & 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d
	L = *(*int32)(unsafe.Add(a, _consts[62]))
	m.StepsLeft = b - 1
	r = Fn4133(m, d, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	P = Fn2406(m, O, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, _consts[63]))
	if s != 0 {
		goto i
	}
	i = 11249224
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if t == 0 {
		goto k
	}
	j = t
l:
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(T|j)<<2)))
	if u == -1 {
		goto b
	}
	l = u + k
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == e {
		o = l
		goto c
	}
	g = l
	h = v
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(U != j) != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w != V {
		goto d
	}
	m.StepsLeft = b - 1
	W = Fn6131(m, h+16, e+16, w)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		o = g
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == -1 {
		goto b
	}
	n = x + k
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != e {
		g = n
		h = y
		goto m
	}
	o = n
c:
	z = o
n:
	if z != 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+60))
	A = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab + A
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + A
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8556158, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn4129(m, r)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	B = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	B = 3
	goto p
i:
	i = s
	goto j
k:
	m.StepsLeft = b - 1
	R = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = S
	goto l
b:
	z = 0
	goto n
o:
	X = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X + 16
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8557778, f+-48)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, i, c, s, h, t, u, v, w, x, y, j, z, f, A int32
	var B, C, D, E, k, F, G, H, l, n, o, g, p, q, I, e int32
	var J int64
	r = m.G0
	d = r - 32
	m.G0 = d
	if l2 != 4097 {
		e = -1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(h)
	J = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	t = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = t
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	v = Fn4113(m, u, c, d+16, h, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	f = -1
	if v == f {
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	switch E {
	case 0:
		e = f
		goto b
	default:
	case 2, 3:
		q = 0
		goto d
	case 6:
		goto e
	}
	k = d + 16
	m.StepsLeft = b - 1
	F = Fn4357(m, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4337(m, k)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = f
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 16
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8568448, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = f
	goto b
d:
	m.StepsLeft = b - 1
	Fn4337(m, d+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = q
	goto b
e:
	l = 4095
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(l) <= uint32(o) {
		goto g
	}
	g = o
h:
	if g != 0 {
		goto i
	}
j:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[66]))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(g+l1))) = uint8(p)
	q = 4097
	goto d
g:
	g = l
	goto h
i:
	base.MemoryCopy(m, l1, n+16, g)
	goto j
}
func Fn1485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, q, K, L, r, N, s, t, O, P, u, Q, v, w, R int32
	var S, f, T, U, i, V, j, W, k, X, l, d, x, y, z, A int32
	var n, B, C, D, o, E, F, Y, g, G, e, h, Z, H, aa, p int32
	var I int32
	J = m.G0
	c = J - 288
	m.G0 = c
	if l3 != 0 {
		goto f
	}
g:
	if l2 == 0 {
		goto b
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch L - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
b:
	m.G0 = c + 288
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	q = Fn4609(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if l1 != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
	goto g
a:
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, q, l0, l1)
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	goto b
j:
	f = l0 + 2
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if T != 0 {
		goto m
	}
	e = l1 - 2
n:
	m.StepsLeft = b - 1
	h = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	H = h + 16
	if e != 0 {
		goto o
	}
p:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(e+H))) = uint8(aa)
	p = h
	goto e
i:
	m.StepsLeft = b - 1
	u = Fn6025(m, 2, l0+8, c+32, 256)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	w = 8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = (v<<(uint(w)%32) | int32(uint32(v)>>(uint(w)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	m.StepsLeft = b - 1
	R = Fn4528(m, 0, 8512719, c+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = R
	goto e
h:
	m.StepsLeft = b - 1
	r = Fn6025(m, 1, l0+4, c+32, 256)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	t = 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = (s<<(uint(t)%32) | int32(uint32(s)>>(uint(t)%32))) & 65535
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	O = Fn4528(m, 0, 8512713, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = O
	goto e
m:
	if f&3 == 0 {
		d = f
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if U == 0 {
		goto q
	}
	I = 3
	i = l0 + I
	if i&I == 0 {
		d = i
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if V == 0 {
		g = i
		goto d
	}
	j = l0 + 4
	if j&3 == 0 {
		d = j
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W == 0 {
		g = j
		goto d
	}
	k = l0 + 5
	if k&3 == 0 {
		d = k
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X == 0 {
		g = k
		goto d
	}
	l = l0 + 6
	if l&3 != 0 {
		g = l
		goto d
	}
	d = l
c:
	x = d - 5
	y = d - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 4
	A = x + z
	n = y + z
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = n
		goto r
	}
	D = A
	o = n
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 1
	F = D + E
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Y != 0 {
		D = F
		o = o + E
		goto s
	}
	g = F
d:
	G = g - f
t:
	e = G
	goto n
q:
	G = 0
	goto t
o:
	base.MemoryCopy(m, H, f, e)
	goto p
}
func Fn1532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, e, A, B, C, D, f, E, h, F, G, H, I, J, g int32
	var K, L, N, O, P, Q, c int32
	var R int64
	d = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	j = Fn1534(m, l1, 1, l0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn1534(m, l1, 2, l0+8)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn1534(m, l1, 16, l0+56)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn1534(m, l1, 32, l0 - -64)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if s&4 != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if t != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if w == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	x = Fn1534(m, l1, 4, l0+16)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		c = d
		goto b
	}
c:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if z&8 == 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	P = Fn1534(m, l1, 0, l0+40)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	u = Fn1534(m, l1, 4, l0+32)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		c = d
		goto b
	}
	R = *(*int64)(unsafe.Add(b, uint32(l0)+32))
	*(*int64)(unsafe.Add(b, uint32(l0)+16)) = R
	goto c
f:
	e = i
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		O = *(*int32)(unsafe.Add(b, uint32(l1)))
		*(*int32)(unsafe.Add(b, uint32(l1))) = O | 8
		goto g
	}
	m.StepsLeft = a - 1
	A = Fn1534(m, l1, 0, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	f = D
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != e {
		goto k
	}
	g = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+48)) = 0
	m.StepsLeft = a
	return 0
i:
	C = *(*int32)(unsafe.Add(b, uint32(e)+8))
	e = C
	goto h
k:
	E = *(*int32)(unsafe.Add(b, uint32(f)+8))
	h = *(*int32)(unsafe.Add(b, uint32(f)))
	if h == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if uint32(F) <= uint32(h) {
		goto d
	}
	G = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, 9206484, h)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	I = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, 9206484, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = E
	goto j
m:
	K = *(*int32)(unsafe.Add(b, uint32(g)+8))
	L = *(*int32)(unsafe.Add(b, _consts[67]))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, 9206484, g)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = K
	goto l
}
func Fn1546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, j, k, l, n, o, p, g, q, r, s, t, u, v, h int32
	var d, w, x, y, z, i, A, B, C, D, E, F, G, H, I, J int32
	var e, K int32
	f = 0
	c = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(c) {
		goto f
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch p - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto g
	default:
	case 4:
		goto h
	case 14:
		goto i
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	m.StepsLeft = a - 1
	F = Fn1548(m, l0, E, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(H))) = 0
	m.StepsLeft = a - 1
	I = Fn1550(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = I
d:
	m.StepsLeft = a
	return e
e:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn1552(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
i:
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	t = Fn1548(m, l0, s, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(v))) = 0
	h = c + 1
	m.StepsLeft = a - 1
	d = Fn1547(m, l0, h, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		e = f
		goto d
	}
	m.StepsLeft = a - 1
	x = Fn1548(m, l0, h, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	i = Fn1549(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i == 0 {
		e = f
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn1550(m, l0, i, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return B
f:
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	l = Fn1548(m, l0, k, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(o))) = 0
	m.StepsLeft = a
	return l2
a:
	m.StepsLeft = a
	return 0
g:
	c = c + 1
	goto c
h:
	m.StepsLeft = a - 1
	g = Fn1545(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		c = g
		goto c
	}
	goto e
j:
	m.StepsLeft = a - 1
	Fn1552(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn1586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, v, j, p, k, c, w, l, h, x, y, n, q, r int32
	var z, o, f, A, B, g, C, D, e, E, s, F, G, i int32
	t = m.G0
	d = t - 16
	m.G0 = d
	if 2 <= uint32(l1) {
		goto e
	}
	j = l0
f:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	m.StepsLeft = b - 1
	Fn1567(m, p, j, 2147483647, d+12)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k + 1
	m.StepsLeft = b - 1
	c = Fn4609(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn1567(m, h, j, x, l)
	a = m.M
	b = m.StepsLeft
	if l2 == l {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = y
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto h
	}
	q = n - 1
	r = q + h
	z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if z != 35 {
		n = q
		goto g
	}
	o = r
i:
	if o == 0 {
		goto c
	}
	f = o - h
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn4611(m, c, f&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D & -513
	i = g
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
e:
	m.StepsLeft = b - 1
	u = Fn1580(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		j = u
		goto f
	}
a:
	m.StepsLeft = b
	return 0
c:
	i = c
	goto b
h:
	o = 0
	goto i
d:
	m.StepsLeft = b - 1
	e = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	s = f + 1
	if s != 0 {
		goto j
	}
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		i = e
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G - 1
	i = e
	goto b
j:
	base.MemoryCopy(m, e+16, h, s)
	goto k
}
func Fn1629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var w, g, b, h, x, y, e, f, z, c, i, n, A, j, o, B int32
	var C, D, E, k, p, F, q, r, s, G, t, H, u, l, I, J int32
	var K, v int32
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = w
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(l2) <= uint32(g) {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(b) <= 127 {
		goto g
	}
	if 194727 < uint32(b) {
		c = 65535
		goto a
	}
	if uint32(b) <= 65517 {
		goto h
	}
	if uint32(b) < 131210 {
		c = 65535
		goto a
	}
	if uint32(b) < 172369 {
		goto i
	}
	if uint32(b) < 194708 {
		c = 65535
		goto a
	}
	if b == 194727 {
		c = 65535
		goto a
	}
	e = 10929488
	f = -389416
b:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(f+(e+b<<1)))))
	c = z
a:
	i = c & 65535
	if i == 65535 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(E) < uint32(k+2) {
		goto c
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k + p
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = 65535
	r = 157
	s = base.I32_div_u_s(i&q, r)
	G = s - 127
	*(*uint8)(unsafe.Add(a, uint32(F+k))) = uint8(G)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + p
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = t + H
	l = i - s*r
	if uint32(l&q) <= 62 {
		goto k
	}
	J = l + 98
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(J)
d:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = K + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	g = v
	goto e
l:
	m.StepsLeft = d
	return 15
f:
	m.StepsLeft = d
	return 0
c:
	goto l
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == x {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(y+h))) = uint8(b)
	goto d
h:
	if uint32(b-167) < 939 {
		goto m
	}
	if uint32(b) < 8211 {
		c = 65535
		goto a
	}
	if uint32(b) < 40882 {
		goto n
	}
	if uint32(b) <= 64011 {
		c = 65535
		goto a
	}
	e = 10844144
	f = -128024
	goto b
m:
	e = 10776912
	f = -334
	goto b
n:
	e = 10778800
	f = -16422
	goto b
i:
	e = 10847168
	f = -262420
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(A) < uint32(j+o) {
		goto c
	}
	if j != 0 {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + D
	goto d
o:
	m.StepsLeft = d
	return 1
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, B+o, n, j)
	goto q
k:
	I = l | 64
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(I)
	goto d
}
func Fn1785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, j, y, k, l, n, o, f, g, d, p, q, h, z, i, A int32
	var r, c, s, t, u, v, w, x int32
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	k = 1
	l = e
	n = j - k
	o = k
e:
	f = o
	g = l
	d = n
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = i
	c = A<<8 + d
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto i
	}
	if c&-2048 != 55296 {
		x = c
		goto b
	}
	v = 56320
	if c&v != v {
		goto j
	}
k:
	m.StepsLeft = b
	return 2097151
d:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = y
	n = e
	o = 0
	goto e
l:
	f = 1
	d = q
	goto a
m:
	f = 0
	g = w
	goto a
b:
	m.StepsLeft = b
	return x
c:
	x = 3145727
	goto b
f:
	p = g + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(p) < uint32(l3) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q + 1
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = h
	c = z | d<<8
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(w) < uint32(l3) {
		goto m
	}
	goto c
i:
	t = c - 56320
	if !(uint32(t) <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = r
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d + 1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	u = s<<10 + t - 56557568
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	m.StepsLeft = b
	return u
}
func Fn1803(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, j, A, B, n, e, f, o, C, p, b, D, E, F, q, G int32
	var H, r, h, g, I, s, J, k, l, K, t, L, u, N, v, i int32
	var O, w, P, Q, R, x, S, y, z, T int32
	var U, V int64
	d = l1
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l0) < uint32(d) {
		goto h
	}
	e = l0 + 8
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) < uint32(l2) {
		goto j
	}
	m.StepsLeft = c
	return
h:
	j = d - 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if uint32(A) <= uint32(B) {
		d = j
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	V = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d))) = V
	*(*int64)(unsafe.Add(a, uint32(j))) = U
	if uint32(d) < uint32(l1) {
		goto k
	}
	n = j
l:
	d = n
	goto e
k:
	n = d + 8
	goto l
b:
	e = e + 8
	goto i
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(z)
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(e+4))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(e))) = 2097151
	goto b
j:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 2097151 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	if o != 0 {
		goto m
	}
n:
	p = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1114110 < uint32(b) {
		h = 9370640
		goto d
	}
	if uint32(b) <= 205743 {
		goto o
	}
	if uint32(b) < 917505 {
		goto a
	}
	if uint32(b) <= 983040 {
		goto p
	}
	if uint32(b) < 1048573 {
		goto a
	}
	r = 9370864
	if uint32(b) < 1048577 {
		h = r
		goto d
	}
	if uint32(b) < 1114109 {
		goto a
	}
	if b != 1114110 {
		h = r
		goto d
	}
a:
	h = 9370640
d:
	g = h
c:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	s = 3
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I<<(uint(s)%32))+uint32(_consts[69]))))
	k = J << (uint(s) % 32)
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	if uint32(f) < uint32(l) {
		i = p
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[71]))))
	if uint32(l+K) <= uint32(f) {
		i = p
		goto g
	}
	t = 3
	L = int32(*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[72]))))
	u = (f-l)<<(uint(t)%32) + L<<(uint(t)%32)
	N = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	if N != 0 {
		goto q
	}
	v = 0
r:
	i = v
g:
	if i != 0 {
		goto s
	}
	if base.B2i32(20 < uint32(f-4449))|base.B2i32(18 < uint32(b-4352)) != 0 {
		goto t
	}
	y = (f+b*21)*28 - 2639516
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	z = 0
	goto f
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if uint32(C) <= uint32(o) {
		goto b
	}
	goto n
o:
	if uint32(b) <= 83526 {
		goto v
	}
	if uint32(b) < 90368 {
		goto a
	}
	if uint32(b) <= 101640 {
		goto w
	}
	if uint32(b) < 110576 {
		goto a
	}
	q = 2
	G = *(*int32)(unsafe.Add(a, uint32(b<<(uint(q)%32))+uint32(_consts[74])))
	g = G<<(uint(q)%32) + 9370640
	goto c
v:
	if uint32(b) <= 57344 {
		goto x
	}
	if uint32(b) < 63743 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[75]))))
	g = E<<2 + 9370640
	goto c
x:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[68]))))
	g = D<<2 + 9370640
	goto c
w:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[76]))))
	g = F<<2 + 9370640
	goto c
p:
	if uint32(b) <= 917999 {
		goto y
	}
	if b != 983040 {
		goto a
	}
	h = 9370864
	goto d
y:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[77]))))
	g = H<<2 + 9370640
	goto c
q:
	v = u + 10063440
	goto r
s:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if O != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	P = Fn1809(m, w)
	a = m.M
	c = m.StepsLeft
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q<<3)+uint32(_consts[78]))))
	z = R
	goto f
t:
	x = b - 44032
	S = base.I32_rem_u_s(x&65535, int32(28))
	if base.B2i32(11171 < uint32(x))|(S|base.B2i32(26 < uint32(f-4520))) != 0 {
		goto b
	}
	y = f + b - 4519
	goto u
}
func Fn1809(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, f, g, c, h, i, d, a int32
	if 1114110 < uint32(l0) {
		a = 9370640
		goto b
	}
	if uint32(l0) <= 205743 {
		goto c
	}
	if uint32(l0) < 917505 {
		goto a
	}
	if uint32(l0) <= 983040 {
		goto d
	}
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
a:
	a = 9370640
b:
	return a
c:
	if uint32(l0) <= 83526 {
		goto e
	}
	if uint32(l0) < 90368 {
		goto a
	}
	if uint32(l0) <= 101640 {
		goto f
	}
	if uint32(l0) < 110576 {
		goto a
	}
	c = 2
	h = *(*int32)(unsafe.Add(b, uint32(l0<<(uint(c)%32))+uint32(_consts[74])))
	return h<<(uint(c)%32) + 9370640
e:
	if uint32(l0) <= 57344 {
		goto g
	}
	if uint32(l0) < 63743 {
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[75]))))
	return f<<2 + 9370640
g:
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[68]))))
	return e<<2 + 9370640
f:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[76]))))
	return g<<2 + 9370640
d:
	if uint32(l0) <= 917999 {
		goto h
	}
	if l0 != 983040 {
		goto a
	}
	a = 9370864
	goto b
h:
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[77]))))
	return i<<2 + 9370640
}
func Fn1823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, f, g, h, u, d, v, H, k, w, l, I, J, K, L, e int32
	var N, O, i, n, c, o, P, p, x, Q, y, z, R, q, r, S int32
	var A, s, B, T, C, U, j, D, E, V, W, F, G int32
	if l3 != 0 {
		goto e
	}
	t = l0 + l1<<2
	f = l0
	g = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(t) {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[79])))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	if uint32(v) < uint32(H+g+2) {
		goto h
	}
i:
	i = l0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < uint32(t) {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66]))) = E + 1
	V = 46
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(F)
	G = F
l:
	m.StepsLeft = b
	return G
e:
	G = l3
	goto l
g:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(h) < 128 {
		d = 1
		goto a
	}
	if uint32(h) < 2048 {
		d = 2
		goto a
	}
	if uint32(h) < 65536 {
		d = 3
		goto a
	}
	if uint32(h) < 1114112 {
		goto m
	}
	u = 0
n:
	d = u
a:
	if d != 0 {
		goto o
	}
	m.StepsLeft = b
	return 12
m:
	u = 4
	goto n
o:
	f = f + 4
	g = g + d
	goto f
h:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[80])))
	w = 2
	l = g + (v-k)<<(uint(w)%32) + w
	if l2 == k {
		goto p
	}
	m.StepsLeft = b - 1
	K = Fn1608(m, k, l)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto q
	}
	e = K
r:
	if e == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[79]))) = l + e
	N = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[80]))) = e
	O = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66]))) = e + (O - N)
	goto i
p:
	m.StepsLeft = b - 1
	I = Fn1607(m, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		e = I
		goto r
	}
q:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b
	return 2
k:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[79])))
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(c) <= 127 {
		goto t
	}
	if uint32(c) <= 2047 {
		goto u
	}
	if uint32(c) <= 65535 {
		goto v
	}
	if 1114111 < uint32(c) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	if uint32(n) < uint32(q+4) {
		goto c
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66]))) = q + r
	S = int32(uint32(c)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(S)
	A = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66]))) = A + r
	s = 63
	B = 128
	T = int32(uint32(c)>>12)&s | B
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(T)
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66]))) = C + r
	U = int32(uint32(c)>>6)&s | B
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	j = c&s | -128
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66]))) = D + 1
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(j)
b:
	i = i + 4
	goto j
c:
	goto b
t:
	j = c
	goto d
u:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	if uint32(n) < uint32(o+2) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66]))) = o + 1
	P = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(P)
	j = c&63 | -128
	goto d
v:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	if uint32(n) < uint32(p+3) {
		goto c
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66]))) = p + x
	Q = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(Q)
	y = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[66]))) = y + x
	z = 63
	R = int32(uint32(c)>>6)&z | 128
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(R)
	j = c&z | -128
	goto d
	goto b
}
func Fn1855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var b, e, d, u, k, v, w, l, n, x, o, y, p, h, z, q int32
	var A, B, i, r, s, C, j, g, D, E, t, f int32
	b = l1
	e = 3
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(b) {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d != 92 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 1 {
		goto b
	}
i:
	if base.B2i32(d == 63)|base.B2i32(d == 35) != 0 {
		goto j
	}
	k = 0
k:
	if k != 0 {
		goto b
	}
	if d != 46 {
		goto l
	}
	l = b
m:
	n = 1
	b = l + n
	e = e - n
	goto g
a:
	m.StepsLeft = c
	return f
n:
	if uint32(0-e) < 4294967294 {
		f = l1
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != 7 {
		goto d
	}
	o = 1
	y = *(*int32)(unsafe.Add(a, uint32(l6)))
	if y != o {
		goto d
	}
	p = 1
	h = l3 + p
	z = *(*int32)(unsafe.Add(a, uint32(l5)))
	q = 0
	if uint32(z-p-h) < 2 {
		i = q
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 25 < uint32((A&223-65)&255) {
		i = q
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	i = base.B2i32(B == 58)
e:
	if i != 0 {
		goto c
	}
	if e == 1 {
		s = o
		goto f
	}
c:
	f = b
	goto a
b:
	goto n
h:
	if d != 47 {
		goto i
	}
	goto b
j:
	k = l7
	goto k
l:
	if base.B2i32(d != 37)|base.B2i32(uint32(l2) < uint32(b+3)) != 0 {
		f = l1
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if v != 50 {
		f = l1
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if w|32 != 101 {
		f = l1
		goto a
	}
	l = b + 2
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(l6))) = s - 1
	C = *(*int32)(unsafe.Add(a, uint32(l5)))
	j = C
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g = j - 1
	if uint32(g) <= uint32(l3) {
		goto p
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j-2))))
	if D != 47 {
		j = g
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	t = g
q:
	*(*int32)(unsafe.Add(a, uint32(l5))) = t
	goto c
d:
	if e != 1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l6)))
	if r == 0 {
		goto c
	}
	s = r
	goto f
p:
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	t = E
	goto q
}
func Fn1869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, s, t, k, l, u, i, j, v, c, e, w, x, y, h int32
	var z, A, f, B, n, o, p, q, C, D, E, g int32
	_ = t
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	switch l1 - 1 {
	case 0, 2:
		goto d
	default:
	}
	m.StepsLeft = b - 1
	Fn1858(m, 0, l0, d+8, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[45]))
	g = E
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
d:
	m.StepsLeft = b - 1
	Fn1858(m, 11246988, l0, d+8, l2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = 11246988
		k = 0
		*(*int32)(unsafe.Add(a, _consts[81])) = k
		*(*uint16)(unsafe.Add(a, _consts[82])) = uint16(k)
		l = *(*int32)(unsafe.Add(a, _consts[83]))
		*(*int32)(unsafe.Add(a, _consts[84])) = l
		*(*int32)(unsafe.Add(a, _consts[85])) = l
		goto e
	}
b:
	m.StepsLeft = b
	return 0
f:
	j = 0
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(i+v)+16)) = uint8(j)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c == j {
		g = j
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(w) <= uint32(e) {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn4611(m, c, e&-8+24)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A & -513
	g = h
	goto a
g:
	g = c
	goto a
c:
	m.StepsLeft = b - 1
	f = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(n) {
		goto h
	}
	o = n
i:
	p = o + 1
	if p != 0 {
		goto j
	}
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		g = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D - 1
	g = f
	goto a
h:
	o = e
	goto i
j:
	q = 16
	base.MemoryCopy(m, f+q, c+q, p)
	goto k
}
func Fn1880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, s, h, i, j, k, e, t, b, u, v, w, l, n, o, p int32
	var x, y, d, z, A, B, C, D, E, F, f, G, q int32
	var H, r, I, J, K, L, N int64
	g = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s == 6 {
		goto c
	}
	k = g
	e = 8581403
d:
	t = m.G0
	b = t - 48
	m.G0 = b
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if v != 0 {
		f = g
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+12))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = r
	I = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = r
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	if e != 0 {
		goto e
	}
	n = b + 3
f:
	if e != 0 {
		goto g
	}
	o = 0
h:
	m.StepsLeft = c - 1
	p = Fn1834(m, l0, l, n, o, 12)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 11246964 {
		goto i
	}
j:
	d = l0 + 12
	if p != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = c - 1
	Fn1857(m, b+24, E)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
m:
	f = 0
b:
	m.G0 = b + 48
	if f != 0 {
		goto n
	}
	q = 0
o:
	m.StepsLeft = c
	return q
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != 0 {
		goto p
	}
	j = 8581403
q:
	k = i
	e = j
	goto d
p:
	j = h + 16
	goto q
e:
	n = e
	goto f
g:
	o = k
	goto h
a:
	m.StepsLeft = c
	return 0
i:
	m.StepsLeft = c - 1
	Fn1833(m)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = c - 1
	Fn1857(m, d, z)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	J = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	f = p
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = N
	goto m
n:
	m.StepsLeft = c - 1
	Fn1874(m, l2, 8398867)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = -1
	goto o
}
func Fn1985(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, p, P, q, Q, r, k, R, s, S, T, U, d, V, g int32
	var W, h, X, i, Y, j, Z, l, e, t, u, v, w, n, x, y int32
	var z, o, A, B, aa, f, C, D, E, F, G, ab, H, ac, ad, ae int32
	var af, I, J, K, L, N, ag, ah, ai, aj int32
	O = m.G0
	c = O - 4208
	m.G0 = c
	p = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != p {
		goto f
	}
	k = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	S = Fn2829(m, k, c+16, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = U
i:
	if d == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = d + 16
	if g&3 == 0 {
		e = g
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if W == 0 {
		goto j
	}
	h = d + 17
	if h&3 == 0 {
		e = h
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if X == 0 {
		f = h
		goto c
	}
	i = d + 18
	if i&3 == 0 {
		e = i
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Y == 0 {
		f = i
		goto c
	}
	j = d + 19
	if j&3 == 0 {
		e = j
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Z == 0 {
		f = j
		goto c
	}
	l = d + 20
	if l&3 != 0 {
		f = l
		goto c
	}
	e = l
b:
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
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aa != 0 {
		z = B
		o = o + A
		goto l
	}
	f = B
c:
	C = f - g
m:
	if V == C {
		goto e
	}
h:
	D = 16
	E = k
	F = 9
	G = 1
n:
	m.StepsLeft = b - 1
	Fn2807(m, F, G, 0, D, E)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 4208
	m.StepsLeft = b
	return
e:
	H = 16
	m.StepsLeft = b - 1
	ac = Fn2284(m, d+H, c+H)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	ae = Fn2287(m, c+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 52
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	J = *(*int32)(unsafe.Add(a, _consts[86]))
	if J == 0 {
		goto q
	}
	L = J
r:
	if uint32(I) <= 76 {
		goto s
	}
	N = 0
t:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[87]))))
	ah = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	ai = Fn6051(m, ag+10414028, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
f:
	q = 1
	m.StepsLeft = b - 1
	Fn2806(m, q, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		r = 0
		D = r
		E = 0
		F = p
		G = r
		goto n
	}
a:
	m.StepsLeft = b
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	d = s
	goto i
j:
	C = 0
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
q:
	K = 28034768
	*(*int32)(unsafe.Add(a, _consts[86])) = K
	L = K
	goto r
s:
	N = I
	goto t
}
func Fn1986(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, p, P, q, Q, r, k, R, s, S, T, U, d, V, g int32
	var W, h, X, i, Y, j, Z, l, e, t, u, v, w, n, x, y int32
	var z, o, A, B, aa, f, C, D, E, F, G, ab, H, ac, ad, ae int32
	var af, I, J, K, L, N, ag, ah, ai, aj int32
	O = m.G0
	c = O - 4208
	m.G0 = c
	p = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != p {
		goto f
	}
	k = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	S = Fn2829(m, k, c+16, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = U
i:
	if d == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = d + 16
	if g&3 == 0 {
		e = g
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if W == 0 {
		goto j
	}
	h = d + 17
	if h&3 == 0 {
		e = h
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if X == 0 {
		f = h
		goto c
	}
	i = d + 18
	if i&3 == 0 {
		e = i
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Y == 0 {
		f = i
		goto c
	}
	j = d + 19
	if j&3 == 0 {
		e = j
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Z == 0 {
		f = j
		goto c
	}
	l = d + 20
	if l&3 != 0 {
		f = l
		goto c
	}
	e = l
b:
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
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aa != 0 {
		z = B
		o = o + A
		goto l
	}
	f = B
c:
	C = f - g
m:
	if V == C {
		goto e
	}
h:
	D = 16
	E = k
	F = 9
	G = 1
n:
	m.StepsLeft = b - 1
	Fn2807(m, F, G, 0, D, E)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 4208
	m.StepsLeft = b
	return
e:
	H = 16
	m.StepsLeft = b - 1
	ac = Fn2284(m, d+H, c+H)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	ae = Fn2287(m, c+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 52
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	J = *(*int32)(unsafe.Add(a, _consts[86]))
	if J == 0 {
		goto q
	}
	L = J
r:
	if uint32(I) <= 76 {
		goto s
	}
	N = 0
t:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[87]))))
	ah = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	ai = Fn6051(m, ag+10414028, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
f:
	q = 1
	m.StepsLeft = b - 1
	Fn2806(m, q, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		r = 0
		D = r
		E = 0
		F = p
		G = r
		goto n
	}
a:
	m.StepsLeft = b
	return
g:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	d = s
	goto i
j:
	C = 0
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
q:
	K = 28034768
	*(*int32)(unsafe.Add(a, _consts[86])) = K
	L = K
	goto r
s:
	N = I
	goto t
}
func Fn1988(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, B, r, C, e, s, D, t, E, f, g, F, j, c, G int32
	var H, I, k, l, n, u, v, w, o, x, p, J, y, K, L, N int32
	var O, P, z, h, A, Q, i, R int32
	d = *(*int32)(unsafe.Add(b, _consts[88]))
	if d != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(b, _consts[89]))
	if e != 0 {
		goto h
	}
i:
	if l0 != 0 {
		goto j
	}
k:
	m.StepsLeft = a
	return
f:
	q = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if q&64 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	r = B - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = r
	if r != 0 {
		goto a
	}
	if q&128 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(b, _consts[88])) = 0
	goto g
l:
	m.StepsLeft = a - 1
	Fn6156(m, d)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a
	return
h:
	s = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if s&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	t = D - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = t
	if t != 0 {
		goto b
	}
	if s&128 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(b, _consts[89])) = 0
	goto i
m:
	m.StepsLeft = a - 1
	Fn6156(m, e)
	b = m.M
	a = m.StepsLeft
	goto b
j:
	if l1 != 0 {
		goto n
	}
	h = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 1024 {
		goto p
	}
	*(*int32)(unsafe.Add(b, _consts[90])) = 0
	goto k
n:
	f = l1
	g = -2128831035
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) < uint32(l1+l2) {
		goto r
	}
	j = g&1023<<2 + 11159660
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(j)))
	if c != 0 {
		goto t
	}
u:
	m.StepsLeft = a
	return
r:
	F = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	f = f + 1
	g = F ^ g*16777619
	goto q
c:
	j = c + 12
	goto s
t:
	G = *(*int32)(unsafe.Add(b, uint32(c)))
	if g != G {
		goto c
	}
	H = int32(*(*uint16)(unsafe.Add(b, uint32(c)+24)))
	if l2 != H {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+4))
	k = 0
	if l2 == k {
		p = k
		goto e
	}
	l = l1
	n = I
	u = l2
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if v == w {
		goto w
	}
	p = v - w
e:
	if p != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(j))) = J
	y = int32(*(*uint16)(unsafe.Add(b, uint32(c)+24)))
	K = *(*int32)(unsafe.Add(b, uint32(c)+4))
	L = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if K == L {
		goto x
	}
	O = *(*int32)(unsafe.Add(b, _consts[90]))
	P = int32(*(*uint16)(unsafe.Add(b, uint32(c)+26)))
	z = O - (y + P) - 34
y:
	*(*int32)(unsafe.Add(b, _consts[90])) = z
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto u
w:
	o = 1
	x = u - o
	if x != 0 {
		l = l + o
		n = n + o
		u = x
		goto v
	}
	p = k
	goto e
x:
	N = *(*int32)(unsafe.Add(b, _consts[90]))
	z = N - y - 33
	goto y
p:
	A = h << 2
	Q = *(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[91])))
	i = Q
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		*(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[91]))) = 0
		h = h + 1
		goto o
	}
	R = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	Fn6156(m, i)
	b = m.M
	a = m.StepsLeft
	i = R
	goto z
}
func Fn2050(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, B, c, g, l, C, n, o, D, h, p, q, E, F, G, H int32
	var r, s, t, i, u, I, d, J, K, L, N, v, O, w, x, e int32
	var P, Q, j, y, k, z, A, R int32
	f = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-4) <= 4294967292 {
		goto f
	}
	n = l0 + 48
	o = 1
	if g == o {
		x = f
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch D - 2 {
	case 0:
		goto g
	case 1:
		h = o
		goto c
	default:
	}
	p = 2
	q = l0 - -64
	m.StepsLeft = b - 1
	E = Fn2819(m, q, c+11, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		k = p
		z = q
		A = 9
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	r = G
	s = H
h:
	t = s & 255
	if uint32(r) < 3 {
		x = t
		goto b
	}
	i = 0
	m.StepsLeft = b - 1
	u = Fn2891(m, n, i, t, c+12, i, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if J != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4338(m, d+8)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	O = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if O&64 != 0 {
		goto j
	}
	w = 262
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	j = u
e:
	if j != 0 {
		goto l
	}
	y = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
n:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2807(m, A, k, 0, k, z)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
f:
	l = 1
	m.StepsLeft = b - 1
	Fn2806(m, l, 3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		k = 0
		z = f
		A = l
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	e = 0
	m.StepsLeft = b - 1
	P = Fn2891(m, n, e, x, e, e, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = P
	goto e
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(h)
	r = g
	s = h
	goto h
g:
	h = 0
	goto c
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn2900(m, d, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = u
	goto e
j:
	w = 6
	goto k
l:
	y = 3
	goto m
}
func Fn2073(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, A, i, o, j, B, p, C, D, k, E, F, G, H, q, r int32
	var s, t, I, d, J, u, v, K, L, w, l, N, x, e, f, g int32
	var h, O, y, P, z, c, Q, R, S, T, U, V int32
	_ = S
	n = 0
	A = m.G0
	i = A - 16
	m.G0 = i
	o = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j) <= uint32(o) {
		goto f
	}
	p = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 9 {
		goto g
	}
h:
	q = 1
	r = *(*int32)(unsafe.Add(a, _consts[60]))
	if r != 0 {
		goto i
	}
	s = 9
j:
	if r != 0 {
		goto k
	}
	t = 14
l:
	e = s
	f = q
	g = p
	h = t
b:
	m.StepsLeft = b - 1
	Fn2807(m, e, f, 0, h, g)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	m.G0 = i + 16
	m.StepsLeft = b
	return
m:
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	P = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if l != 0 {
		goto n
	}
	z = 0
o:
	m.StepsLeft = b - 1
	c = Fn2064(m, y+16, P, z, l, 2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn2389(m, I, c+16, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = b - 1
	Fn2806(m, 2, -1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		e = o
		f = n
		g = n
		h = 0
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	I = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 6 {
		w = d
		goto e
	}
	u = 2
	v = i + 12
	m.StepsLeft = b - 1
	K = Fn2829(m, d, v, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		w = v
		goto e
	}
	e = 9
	f = u
	g = d
	h = 4
	goto b
g:
	D = *(*int32)(unsafe.Add(a, _consts[59]))
	k = *(*int32)(unsafe.Add(a, uint32(p)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if D == E {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[61]))
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if F == G {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
i:
	s = q
	goto j
k:
	t = 0
	goto l
e:
	l = j - 2
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if N&8 == 0 {
		goto m
	}
	if l != 0 {
		goto p
	}
	x = 2
q:
	e = 11
	f = x
	g = d
	h = 0
	goto b
p:
	x = j
	goto q
n:
	z = l0 + 80
	goto o
}
func Fn2092(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, r, T, s, U, t, n, V, u, W, X, Y, d, Z, i int32
	var aa, j, ab, k, ac, l, ad, o, f, v, w, x, y, p, z, A int32
	var B, q, C, D, ae, g, E, F, G, H, I, af, J, ag, ah, e int32
	var K, L, N, O, P, ai, aj, ak, al, Q, am, h, an, R, ao int32
	S = m.G0
	c = S - 4112
	m.G0 = c
	r = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != r {
		goto f
	}
	n = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	W = Fn2829(m, n, c+16, 1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = Y
i:
	if d == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = d + 16
	if i&3 == 0 {
		f = i
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aa == 0 {
		goto j
	}
	j = d + 17
	if j&3 == 0 {
		f = j
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ab == 0 {
		g = j
		goto c
	}
	k = d + 18
	if k&3 == 0 {
		f = k
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ac == 0 {
		g = k
		goto c
	}
	l = d + 19
	if l&3 == 0 {
		f = l
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ad == 0 {
		g = l
		goto c
	}
	o = d + 20
	if o&3 != 0 {
		g = o
		goto c
	}
	f = o
b:
	v = f - 5
	w = f - 4
k:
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
		goto k
	}
	B = y
	q = p
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	D = B + C
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ae != 0 {
		B = D
		q = q + C
		goto l
	}
	g = D
c:
	E = g - i
m:
	if Z == E {
		goto e
	}
h:
	F = 16
	G = n
	H = 9
	I = 1
n:
	m.StepsLeft = b - 1
	Fn2807(m, H, I, 0, F, G)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	m.G0 = c + 4112
	m.StepsLeft = b
	return
e:
	J = d + 16
	m.StepsLeft = b - 1
	ag = Fn2287(m, J)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	e = Fn6002(m, J, c+16, 4095)
	a = m.M
	b = m.StepsLeft
	if e == -1 {
		goto p
	}
	Q = c + 16
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+e))) = uint8(am)
	m.StepsLeft = b - 1
	h = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	R = h + 16
	if e != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(e+R))) = uint8(ao)
	goto d
f:
	s = 1
	m.StepsLeft = b - 1
	Fn2806(m, s, s)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		t = 0
		F = t
		G = 0
		H = r
		I = t
		goto n
	}
a:
	m.StepsLeft = b
	return
g:
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	d = u
	goto i
j:
	E = 0
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
p:
	K = *(*int32)(unsafe.Add(a, _consts[55]))
	L = *(*int32)(unsafe.Add(a, _consts[86]))
	if L == 0 {
		goto s
	}
	O = L
t:
	if uint32(K) <= 76 {
		goto u
	}
	P = 0
v:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[87]))))
	aj = *(*int32)(unsafe.Add(a, uint32(O)+20))
	m.StepsLeft = b - 1
	ak = Fn6051(m, ai+10414028, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
s:
	N = 28034768
	*(*int32)(unsafe.Add(a, _consts[86])) = N
	O = N
	goto t
u:
	P = K
	goto v
q:
	base.MemoryCopy(m, R, Q, e)
	goto r
}
func Fn2093(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, aa, d, w, ab, x, ac, q, ad, y, ae, af, ag, e, ah, z int32
	var i, ai, j, aj, k, ak, l, al, r, f, A, B, C, D, s, E int32
	var F, G, t, H, I, am, g, J, K, L, N, O, an, h, P, c int32
	var ao, Q, u, v, R, S, ap, n, T, aq, o, U, ar, as, at, au int32
	var av, aw, ax, ay, az, V, W, X, Y, Z, aA, aB, aC, aD, aE, aF int32
	var aG int64
	p = 0
	aa = m.G0
	d = aa - 160
	m.G0 = d
	base.MemoryFill(m, d+8, p, int32(144))
	w = 1
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ab != w {
		goto g
	}
	q = l0 + 48
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ad == 6 {
		goto h
	}
	m.StepsLeft = a - 1
	ae = Fn2829(m, q, d+156, 1)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(b, uint32(d)+156))
	e = ag
j:
	if e == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)+12))
	i = e + 16
	if i&3 == 0 {
		f = i
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ai == 0 {
		goto l
	}
	j = e + 17
	if j&3 == 0 {
		f = j
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if aj == 0 {
		g = j
		goto c
	}
	k = e + 18
	if k&3 == 0 {
		f = k
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ak == 0 {
		g = k
		goto c
	}
	l = e + 19
	if l&3 == 0 {
		f = l
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if al == 0 {
		g = l
		goto c
	}
	r = e + 20
	if r&3 != 0 {
		g = r
		goto c
	}
	f = r
b:
	A = f - 5
	B = f - 4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4
	D = A + C
	s = B + C
	E = *(*int32)(unsafe.Add(b, uint32(s)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = s
		goto m
	}
	G = D
	t = s
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	am = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if am != 0 {
		G = I
		t = t + H
		goto n
	}
	g = I
c:
	J = g - i
o:
	if z == J {
		h = z
		goto f
	}
i:
	K = q
	L = 1
	N = 9
	O = 16
p:
	m.StepsLeft = a - 1
	Fn2807(m, N, L, 0, O, K)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	m.G0 = d + 160
	m.StepsLeft = a
	return
f:
	P = e + 16
	m.StepsLeft = a - 1
	c = Fn4620(m, P, h)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Q = 0
	if h == Q {
		goto d
	}
	u = c + h
	v = Q
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = v + (u - 1)
	if uint32(R) < uint32(c) {
		goto r
	}
	S = v - 1
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if ap == 47 {
		v = S
		goto q
	}
	n = S
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = n + u
	if uint32(c) <= uint32(T) {
		goto t
	}
	as = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(as)
d:
	m.StepsLeft = a - 1
	aw = Fn2287(m, c)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto u
	}
	m.StepsLeft = a - 1
	az = Fn6251(m, P, d+8, 1)
	b = m.M
	a = m.StepsLeft
	if az == -1 {
		goto v
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	aG = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*uint32)(unsafe.Add(b, uint32(l1))) = uint32(aG)
	goto e
g:
	x = 1
	m.StepsLeft = a - 1
	Fn2806(m, x, x)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		K = p
		L = p
		N = w
		O = 0
		goto p
	}
a:
	m.StepsLeft = a
	return
h:
	y = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(d)+156)) = y
	e = y
	goto j
k:
	ah = *(*int32)(unsafe.Add(b, 12))
	h = ah
	goto f
l:
	J = 0
	goto o
r:
	av = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(av)
	goto d
w:
	au = 0
	*(*uint8)(unsafe.Add(b, uint32(c+(h+o)+1))) = uint8(au)
	goto d
x:
	at = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(at)
	goto d
t:
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if aq != 47 {
		n = n - 1
		goto s
	}
	o = n
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = o + u
	if uint32(U) < uint32(c) {
		goto x
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if ar != 47 {
		goto w
	}
	o = o - 1
	goto y
u:
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto e
v:
	V = *(*int32)(unsafe.Add(b, _consts[55]))
	W = *(*int32)(unsafe.Add(b, _consts[86]))
	if W == 0 {
		goto z
	}
	Y = W
A:
	if uint32(V) <= 76 {
		goto B
	}
	Z = 0
C:
	aA = int32(*(*uint16)(unsafe.Add(b, uint32(Z<<1)+uint32(_consts[87]))))
	aB = *(*int32)(unsafe.Add(b, uint32(Y)+20))
	m.StepsLeft = a - 1
	aC = Fn6051(m, aA+10414028, aB)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = aC
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8435481, d)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = -1
	goto e
z:
	X = 28034768
	*(*int32)(unsafe.Add(b, _consts[86])) = X
	Y = X
	goto A
B:
	Z = V
	goto C
}
func Fn2119(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, C, f, r, D, E, k, F, l, G, H, c, g, n, s, I int32
	var J, K, t, u, h, v, w, L, i, N, O, x, P, Q, R, o int32
	var S, j, T, U, V, W, X, d, Y, Z, e, y, p, aa, z, ab int32
	var A, B, ac int32
	q = 0
	C = m.G0
	f = C - 16
	m.G0 = f
	r = l1 + 4
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	m.StepsLeft = b - 1
	k = Fn4431(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = H
	g = q
	n = G
	s = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l0))) = k
		m.G0 = f + 16
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if I&4 != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = K
	u = g
	h = J
	v = c + 24
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w == 0 {
		goto a
	}
	if w == 10 {
		goto g
	}
	i = c
h:
	N = *(*int32)(unsafe.Add(a, _consts[59]))
	O = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	x = Fn4137(m, i, 8462775, N, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn421(m, x, 536870915, f+12, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.B2i32(o == -1)|base.B2i32(1023 < o) != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = r
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r+S<<2) <= uint32(j) {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if o != T {
		j = j + 4
		goto i
	}
	if h == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	W = Fn4453(m, k, h, i)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	d = W
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if Y == 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(Z != 10)|base.B2i32(y != 1) == 0 {
		goto l
	}
	A = y
	B = e
m:
	*(*int32)(unsafe.Add(a, uint32(B))) = A + 1
a:
	c = v
	g = u
	n = n - 1
	s = h
	goto c
e:
	t = g
	u = g + 1
	h = s
	v = c + 16
	goto f
g:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	i = L + 8
	goto h
j:
	m.StepsLeft = b - 1
	U = Fn4467(m, k, t, i)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	d = U
	goto k
l:
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if z&65280 == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	A = ab
	B = p
	goto m
}
func Fn2126(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, au, j, s, t, e, c, n, S, av, aw, ax, ay, az, aA, aB int32
	var aC, g, T, k, aD, U, u, aE, V, v, aF, W, w, aG, X, x int32
	var aH, Y, y, aI, Z, aa, aJ, z, ab, aK, ac, ad, p, aL, A, aM int32
	var aN, B, ae, aO, C, h, aP, aQ, aR, aS, af, aT, ag, D, aU, E int32
	var aV, ah, aW, aX, aY, F, G, H, f, d, o, ai, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, i, aj, l, a7, ak, I, a8, al, J, a9, am, K int32
	var ba, an, L, bb, ao, N, bc, ap, aq, bd, O, ar, be, as, at, q int32
	var bf, P, bg, bh, r, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, Q int32
	R = 0
	au = m.G0
	j = au - 16
	m.G0 = j
	s = 8454426
	t = 12
	e = 5381
	c = R
	n = R
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = t + n
	if 8 <= uint32(S) {
		goto u
	}
	k = s - n
	switch S - 1 {
	case 0:
		goto v
	case 1:
		Y = e
		y = k
		goto e
	case 2:
		goto w
	case 3:
		W = e
		w = k
		goto f
	case 4:
		goto x
	case 5:
		U = e
		u = k
		goto g
	case 6:
		goto y
	default:
		z = e
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = ab + (aK|z)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == -1 {
		goto B
	}
	p = ad + ab
	aL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aL != z|-2147483648 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aM != t {
		goto b
	}
	m.StepsLeft = b - 1
	aN = Fn6131(m, A+16, s, t)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		B = p
		goto h
	}
b:
	ac = p + 12
	goto A
c:
	m.G0 = j + 16
	m.StepsLeft = b
	return Q
i:
	Q = -1
	goto c
C:
	bn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8435015, j)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, h)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	Fn4610(m, bq)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto i
D:
	if B != 0 {
		goto E
	}
F:
	F = 0
	G = 8418981
	H = 7
	f = 5381
	d = F
	o = F
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = H + o
	if 8 <= uint32(ai) {
		goto H
	}
	l = G - o
	switch ai - 1 {
	case 0:
		goto I
	case 1:
		ao = f
		N = l
		goto j
	case 2:
		goto J
	case 3:
		am = f
		K = l
		goto k
	case 4:
		goto K
	case 5:
		ak = f
		I = l
		goto l
	case 6:
		goto L
	default:
		O = f
	}
M:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = ar + (be|O)<<2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == -1 {
		goto O
	}
	q = at + ar
	bf = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bf != O|-2147483648 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if P == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bg != H {
		goto d
	}
	m.StepsLeft = b - 1
	bh = Fn6131(m, P+16, G, H)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		r = q
		goto m
	}
d:
	as = q + 12
	goto N
u:
	av = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))))
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))))
	ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))))
	az = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))))
	g = 33
	T = 8
	e = av + (aw+(ax+(ay+(az+(aA+(aB+(aC+e*g)*g)*g)*g)*g)*g)*g)*g
	c = c + T
	n = n - T
	goto t
n:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	z = aJ + Z*33
	goto z
e:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	Z = aI + Y*33
	aa = y + 1
	goto n
o:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	Y = aH + X*33
	y = x + 1
	goto e
f:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	X = aG + W*33
	x = w + 1
	goto o
p:
	aF = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	W = aF + V*33
	w = v + 1
	goto f
g:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	V = aE + U*33
	v = u + 1
	goto p
y:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))))
	U = aD + e*33
	u = s - n + 1
	goto g
v:
	Z = e
	aa = k
	goto n
w:
	X = e
	x = k
	goto o
x:
	V = e
	v = k
	goto p
h:
	goto D
B:
	B = 0
	goto h
E:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae != 0 {
		goto P
	}
Q:
	C = 0
	m.StepsLeft = b - 1
	h = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aQ = Fn2891(m, B, C, C, C, h, j+12)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto C
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS == 11253396 {
		goto R
	}
S:
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D != 0 {
		goto T
	}
U:
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if E != 0 {
		goto V
	}
W:
	m.StepsLeft = b - 1
	ah = Fn495(m)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	*(*int32)(unsafe.Add(a, uint32(ah))) = 845
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = h
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = 846
	goto F
P:
	m.StepsLeft = b - 1
	Fn2417(m, ae)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto Q
	}
a:
	m.StepsLeft = b
	return 0
R:
	m.StepsLeft = b - 1
	af = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, af, ag, int32(152))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	goto S
T:
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aU + 1
	goto U
V:
	aV = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aV + 1
	goto W
X:
	if r == 0 {
		Q = F
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bi == 7 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4553(m, 8441426, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto i
H:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[101]))))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[103]))))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[104]))))
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[106]))))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))))
	i = 33
	aj = 8
	f = aZ + (a0+(a1+(a2+(a3+(a4+(a5+(a6+f*i)*i)*i)*i)*i)*i)*i)*i
	d = d + aj
	o = o - aj
	goto G
q:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	O = bd + ap*33
	goto M
j:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	ap = bc + ao*33
	aq = N + 1
	goto q
r:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ao = bb + an*33
	N = L + 1
	goto j
k:
	ba = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	an = ba + am*33
	L = K + 1
	goto r
s:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	am = a9 + al*33
	K = J + 1
	goto k
l:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	al = a8 + ak*33
	J = I + 1
	goto s
L:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))))
	ak = a7 + f*33
	I = G - o + 1
	goto l
I:
	ap = f
	aq = l
	goto q
J:
	an = f
	L = l
	goto r
K:
	al = f
	J = l
	goto s
m:
	goto X
O:
	r = 0
	goto m
Y:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	bk = Fn2123(m, l0, bj)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Q = bk
	goto c
}
func Fn2127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, t, L, h, N, i, O, u, j, P, o, d, v, w, x int32
	var y, p, z, A, B, q, C, D, Q, f, e, g, R, E, S, F int32
	var k, T, l, G, U, n, V, W, r, X, Y, s, Z, aa, H, ab int32
	var ac, I, ad, J, ae, af int32
	K = m.G0
	c = K - 96
	m.G0 = c
	t = 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l3 != 0 {
		goto f
	}
	F = 1
g:
	k = 4
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(T)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(G)+6)))
	if U&k == 0 {
		s = G
		goto d
	}
	m.StepsLeft = b - 1
	n = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, n, W, int32(152))
	r = *(*int32)(unsafe.Add(a, uint32(n)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if X&64 != 0 {
		s = n
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
	s = n
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	H = 0
	m.StepsLeft = b - 1
	Fn4111(m, s, Z, aa, H, 6, c, H)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if ac == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ad - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4610(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	m.G0 = c + 96
	m.StepsLeft = b
	return
f:
	if l3&3 == 0 {
		d = l3
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if L == 0 {
		goto h
	}
	h = l3 + 1
	if h&3 == 0 {
		d = h
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N == 0 {
		f = h
		goto c
	}
	i = l3 + 2
	if i&3 == 0 {
		d = i
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if O == 0 {
		f = i
		goto c
	}
	u = 3
	j = l3 + u
	if j&u == 0 {
		d = j
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if P == 0 {
		f = j
		goto c
	}
	o = l3 + 4
	if o&3 != 0 {
		f = o
		goto c
	}
	d = o
b:
	v = d - 5
	w = d - 4
i:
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
		goto i
	}
	B = y
	q = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	D = B + C
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if Q != 0 {
		B = D
		q = q + C
		goto j
	}
	f = D
c:
	e = f - l3
k:
	m.StepsLeft = b - 1
	g = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	E = g + 16
	if e != 0 {
		goto l
	}
m:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(e+E))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	F = 262
	goto g
h:
	e = 0
	goto k
a:
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, E, l3, e)
	goto m
}
func Fn2198(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, d, h, i, w, j, x, k, y, z, l, n, A, B, o int32
	var p, q, r, C, s, f, c, D, E, F, G, t, H, I, J, u int32
	var K, e int32
	var L, N int64
	g = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto e
	}
	if h == 0 {
		goto f
	}
	k = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch y - k {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		s = k
		goto c
	default:
	}
	l = 1
	n = l0 + 48
	m.StepsLeft = b - 1
	A = Fn2819(m, n, d+15, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto d
	}
	o = 9
	p = n
	q = l
	r = 3
i:
	m.StepsLeft = b - 1
	Fn2807(m, o, q, 0, r, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
j:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e & 255
	goto j
d:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	m.StepsLeft = b - 1
	c = Fn4589(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(E)
	L = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	N = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N
	F = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if G != 0 {
		goto k
	}
	t = 8556007
l:
	m.StepsLeft = b - 1
	Fn123(m, c, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		e = f
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	u = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = f
	goto b
c:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(s)
	goto d
h:
	s = 0
	goto c
e:
	i = 1
	m.StepsLeft = b - 1
	Fn2806(m, 0, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		j = 0
		o = i
		p = j
		q = g
		r = j
		goto i
	}
a:
	m.StepsLeft = b
	return
f:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	e = x
	goto b
g:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	e = z
	goto b
k:
	t = 8554663
	goto l
}
func Fn2304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, i, o, u, d, k, p, v, j, w, x, y, e, l, q int32
	var z, r, f, g, A, B, C, D, E, s, F, G, H, I, J, K int32
	var L, N, O, P, Q, h, R, n, S int32
	t = m.G0
	c = t - 272
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 0 <= o {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	K = Fn6106(m, l1, l2, J)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	Q = int32(uint32(O)>>4)&1<<3&8 | P&65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(Q)
	h = K
b:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if R == 1 {
		goto g
	}
c:
	m.G0 = c + 272
	m.StepsLeft = b
	return h
f:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	k = Fn5985(m, o, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = v
i:
	m.G0 = d + 16
	if j != -1 {
		f = j
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[55]))
	if w != 27 {
		f = j
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y = m.G0
	e = y - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	m.StepsLeft = b - 1
	l = Fn5985(m, x, e+8, 1, e+4)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = z
k:
	m.G0 = e + 16
	f = r
d:
	if f < 0 {
		goto l
	}
	if f != 0 {
		h = f
		goto b
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	I = H | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(I)
	h = 0
	goto b
h:
	if k == 76 {
		goto m
	}
	p = k
n:
	*(*int32)(unsafe.Add(a, _consts[55])) = p
	j = -1
	goto i
m:
	p = 8
	goto n
j:
	if l == 76 {
		goto o
	}
	q = l
p:
	*(*int32)(unsafe.Add(a, _consts[55])) = q
	r = -1
	goto k
o:
	q = 8
	goto p
l:
	g = *(*int32)(unsafe.Add(a, _consts[55]))
	if g == 6 {
		h = 0
		goto b
	}
	if g == 27 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+77)))
	if A&1 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	B = Fn1487(m, g, c+16, 256)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn5906(m, 0, 8, 8433942, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[55]))
	s = E
r:
	if s == 8 {
		goto e
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	G = F | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(G)
e:
	h = f
	goto b
q:
	s = g
	goto r
a:
	m.StepsLeft = b
	return 0
g:
	n = 0
	m.StepsLeft = b - 1
	Fn1988(m, n, n, n)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, c, e, C, D, l, g, n, h, o, E, W, X, p, F, G int32
	var H, q, r, Y, Z, aa, I, d, ab, ac, ad, s, J, K, ae, af int32
	var t, L, N, O, u, P, ag, ah, i, ai, Q, aj, v, ak, w, x int32
	var R, al, y, S, T, am, an, j, U, ao, z, A, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, k, aB, aC, aD, aE, B, aF, f int32
	_, _, _ = ai, ao, at
	V = m.G0
	c = V - 352
	m.G0 = c
	e = 0
	C = 8556296
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if D != 0 {
		goto f
	}
	H = C
g:
	q = H
	r = 0
d:
	m.StepsLeft = a - 1
	Y = Fn6049(m, r)
	b = m.M
	a = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	m.StepsLeft = a - 1
	aa = Fn6049(m, Z)
	b = m.M
	a = m.StepsLeft
	if Y-aa != 0 {
		goto h
	}
	I = 7
i:
	d = l1 + I
	m.StepsLeft = a - 1
	ab = Fn2287(m, d)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		f = e
		goto b
	}
	switch l2 - 1 {
	case 0:
		goto j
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
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l2
	m.StepsLeft = a - 1
	Fn4555(m, 8516287, c)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = e
b:
	m.G0 = c + 352
	m.StepsLeft = a
	return f
f:
	l = l1 + 1
	g = C
	n = 6
	h = D
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	E = 0
	if base.B2i32(o == E)|base.B2i32(n == E) != 0 {
		q = g
		r = h
		goto d
	}
	if h != o {
		goto q
	}
r:
	p = 1
	F = g + p
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if G != 0 {
		l = l + p
		g = F
		n = n - p
		h = G
		goto p
	}
	H = F
	goto g
q:
	m.StepsLeft = a - 1
	W = Fn6049(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	X = Fn6049(m, o)
	b = m.M
	a = m.StepsLeft
	if W != X {
		q = g
		r = h
		goto d
	}
	goto r
h:
	I = e
	goto i
a:
	m.StepsLeft = a
	return 0
c:
	if k == -1 {
		goto s
	}
	B = 0
	m.StepsLeft = a - 1
	Fn1988(m, B, B, B)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	f = 1
	goto b
o:
	*(*int32)(unsafe.Add(b, _consts[55])) = 52
	k = -1
	goto c
n:
	az = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(c)+348)) = az
	*(*int32)(unsafe.Add(b, _consts[55])) = 52
	k = -1
	goto c
m:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l3
	m.StepsLeft = a - 1
	Fn5907(m, d, 8430283, c - -64)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	f = e
	goto b
l:
	ax = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(c)+348)) = ax
	*(*int32)(unsafe.Add(b, _consts[55])) = 52
	k = -1
	goto c
k:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l3
	m.StepsLeft = a - 1
	Fn5907(m, d, 8430257, c+48)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = e
	goto b
j:
	ad = m.G0
	s = ad - 16
	m.G0 = s
	m.StepsLeft = a - 1
	J = Fn5994(m, d, s+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	K = -1
	if J == K {
		goto t
	}
	ae = *(*int32)(unsafe.Add(b, _consts[54]))
	af = m.G0
	t = af - 96
	m.G0 = t
	m.StepsLeft = a - 1
	L = Fn5988(m, J, 1, ae, t+32)
	b = m.M
	a = m.StepsLeft
	if L != 0 {
		goto u
	}
	N = 0
v:
	m.G0 = t + 96
	O = N
w:
	m.G0 = s + 16
	if O != 0 {
		goto x
	}
y:
	m.StepsLeft = a - 1
	av = Fn6005(m, d, l3)
	b = m.M
	a = m.StepsLeft
	k = av
	goto c
t:
	*(*int32)(unsafe.Add(b, _consts[55])) = 44
	O = K
	goto w
z:
	N = -1
	goto v
u:
	*(*int32)(unsafe.Add(b, _consts[55])) = L
	goto z
x:
	u = 8396230
	P = 0
	ag = int32(*(*int8)(unsafe.Add(b, _consts[112])))
	m.StepsLeft = a - 1
	ah = Fn6130(m, 8515888, ag, 4)
	b = m.M
	a = m.StepsLeft
	if ah == P {
		goto A
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[112])))
	ai = base.B2i32(i == 114)
	if i == 114 {
		goto B
	}
	Q = 268435456
C:
	m.StepsLeft = a - 1
	aj = Fn6135(m, u, 43)
	b = m.M
	a = m.StepsLeft
	if aj != 0 {
		goto D
	}
	v = Q
E:
	m.StepsLeft = a - 1
	ak = Fn6135(m, u, 120)
	b = m.M
	a = m.StepsLeft
	if ak != 0 {
		goto F
	}
	w = v
G:
	if i == 114 {
		goto H
	}
	x = w | 4096
I:
	if i == 119 {
		goto J
	}
	R = x
K:
	al = m.G0
	y = al - 16
	m.G0 = y
	m.StepsLeft = a - 1
	S = Fn5994(m, d, y+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	T = -1
	if S == T {
		goto L
	}
	am = *(*int32)(unsafe.Add(b, _consts[54]))
	m.StepsLeft = a - 1
	an = Fn5990(m, S, am, R|base.B2i32(i == 97))
	b = m.M
	a = m.StepsLeft
	j = an
M:
	m.G0 = y + 16
	if j < 0 {
		z = P
		goto e
	}
	m.StepsLeft = a - 1
	U = Fn6086(m, j, u)
	b = m.M
	a = m.StepsLeft
	if U != 0 {
		z = U
		goto e
	}
	m.StepsLeft = a - 1
	ao = Fn5982(m, j)
	b = m.M
	a = m.StepsLeft
	z = 0
e:
	A = z
N:
	if A == 0 {
		goto O
	}
	m.StepsLeft = a - 1
	at = Fn6095(m, A)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto y
A:
	*(*int32)(unsafe.Add(b, _consts[55])) = 28
	A = 0
	goto N
B:
	Q = 67108864
	goto C
D:
	v = 335544320
	goto E
F:
	w = v | 16384
	goto G
H:
	x = w
	goto I
J:
	R = x | 32768
	goto K
L:
	*(*int32)(unsafe.Add(b, _consts[55])) = 44
	j = T
	goto M
O:
	ap = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	aq = Fn1487(m, ap, c+80, 256)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = aq
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = d
	m.StepsLeft = a - 1
	Fn5907(m, d, 8431915, c+32)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = e
	goto b
s:
	aB = *(*int32)(unsafe.Add(b, _consts[55]))
	m.StepsLeft = a - 1
	aC = Fn1487(m, aB, c+80, 256)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aC
	m.StepsLeft = a - 1
	Fn5907(m, d, 8434475, c+16)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = e
	goto b
}
func Fn2346(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, V, e, y, z, W, n, X, A, Y, Z, aa, c, ab, h, ac int32
	var i, ad, j, ae, k, af, o, d, B, C, D, E, p, F, G, H int32
	var q, I, J, ag, f, K, L, N, O, r, s, t, u, ah, ai, aj int32
	var ak, P, Q, al, v, g, R, w, am, S, T, an, ao, l, U int32
	x = 0
	V = m.G0
	e = V - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(y-3) <= 4294967293 {
		goto i
	}
	n = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if X == 6 {
		goto j
	}
	m.StepsLeft = a - 1
	Y = Fn2829(m, n, e+12, 1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(b, uint32(e)+12))
	c = aa
l:
	if c == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = c + 16
	if h&3 == 0 {
		d = h
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ac == 0 {
		goto m
	}
	i = c + 17
	if i&3 == 0 {
		d = i
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ad == 0 {
		f = i
		goto c
	}
	j = c + 18
	if j&3 == 0 {
		d = j
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ae == 0 {
		f = j
		goto c
	}
	k = c + 19
	if k&3 == 0 {
		d = k
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if af == 0 {
		f = k
		goto c
	}
	o = c + 20
	if o&3 != 0 {
		f = o
		goto c
	}
	d = o
b:
	B = d - 5
	C = d - 4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = 4
	E = B + D
	p = C + D
	F = *(*int32)(unsafe.Add(b, uint32(p)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = p
		goto n
	}
	H = E
	q = p
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 1
	J = H + I
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ag != 0 {
		H = J
		q = q + I
		goto o
	}
	f = J
c:
	K = f - h
p:
	if ab == K {
		goto f
	}
k:
	r = 1
	s = 9
	t = n
	u = 16
g:
	m.StepsLeft = a - 1
	Fn2807(m, s, r, 0, u, t)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
q:
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	g = 0
	R = c + 16
	m.StepsLeft = a - 1
	w = Fn2409(m, R, g, g)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if w == 0 {
		l = g
		goto e
	}
	S = *(*int32)(unsafe.Add(b, uint32(w)))
	if S == 0 {
		l = g
		goto e
	}
	T = *(*int32)(unsafe.Add(b, uint32(S)+36))
	if T == 0 {
		l = g
		goto e
	}
	m.StepsLeft = a - 1
	an = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, R, 8, v)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	l = an
e:
	if l != 0 {
		goto r
	}
	U = 2
s:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = U
	goto q
h:
	P = *(*int32)(unsafe.Add(b, _consts[113]))
	if P != 0 {
		v = P
		goto d
	}
	m.StepsLeft = a - 1
	Q = Fn2418(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[113])) = Q
	v = Q
	goto d
t:
	ai = *(*int32)(unsafe.Add(b, _consts[114]))
	m.StepsLeft = a - 1
	aj = Fn4136(m, L, 8398149, ai)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	v = aj
	goto d
i:
	z = 1
	m.StepsLeft = a - 1
	Fn2806(m, z, 2)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		r = x
		s = z
		t = x
		u = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
f:
	if y == 1 {
		goto h
	}
	L = l0 - -64
	N = 9
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if O == N {
		goto t
	}
	if O == 1 {
		goto h
	}
	r = 2
	s = N
	t = L
	u = 15
	goto g
j:
	A = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = A
	c = A
	goto l
m:
	K = 0
	goto p
r:
	U = 3
	goto s
}
func Fn2354(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, j, A, k, l, B, C, d, D, E, F, G, n, o int32
	var p, q, e, r, H, s, t, I, J, f, g, h, i, K, L, u int32
	var N, v, O, P, w, Q, R, S, T, x int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto f
	}
	l = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 9 {
		goto g
	}
h:
	n = 1
	o = *(*int32)(unsafe.Add(a, _consts[60]))
	if o != 0 {
		goto i
	}
	p = 9
j:
	if o != 0 {
		goto k
	}
	q = 14
l:
	f = n
	g = p
	h = l
	i = q
c:
	m.StepsLeft = b - 1
	Fn2807(m, g, f, 0, i, h)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	if u < 0 {
		goto m
	}
	v = 0
	m.StepsLeft = b - 1
	O = Fn2388(m, r, 10, v, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn2398(m, r, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto o
	}
	x = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = L
	goto d
f:
	j = 2
	m.StepsLeft = b - 1
	Fn2806(m, j, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		k = 0
		f = k
		g = 1
		h = 0
		i = k
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	e = l0 - -64
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto r
	}
	t = 2
	m.StepsLeft = b - 1
	I = Fn2822(m, e, c+12, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto q
	}
	f = t
	g = 9
	h = e
	i = 0
	goto c
g:
	C = *(*int32)(unsafe.Add(a, _consts[59]))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == D {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[61]))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == F {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	p = n
	goto j
k:
	q = 0
	goto l
r:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	u = s
	goto d
m:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
n:
	w = 0
	m.StepsLeft = b - 1
	Fn5906(m, w, 2, 8568220, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	x = 2
	goto p
}
func Fn2358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, e, A, B, C, s, D, E, F, G, t, H, f, I, g int32
	var J, K, j, u, v, k, l, n, h, w, o, p, L, N, q, O int32
	var i, P, Q, R, r, S, T, U, V, d int32
	var x, y, W, X int64
	_, _ = S, U
	z = m.G0
	c = z - 288
	m.G0 = c
	e = -1
	m.StepsLeft = a - 1
	A = Fn2410(m, l0, int32(uint32(l2)>>8)&4, c+144, l3)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	switch A + 1 {
	case 0:
		goto c
	case 1:
		goto f
	default:
		d = e
	}
b:
	m.G0 = c + 288
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	q = Fn2415(m, l0, 8515694, l2|8, 0, l3)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn2415(m, l1, 8515546, 8, 0, l3)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
	r = -1
h:
	m.StepsLeft = a - 1
	S = Fn2379(m, q, 3)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if i == 0 {
		d = r
		goto b
	}
	m.StepsLeft = a - 1
	U = Fn2379(m, i, 3)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = r
	goto b
f:
	C = *(*int32)(unsafe.Add(b, uint32(c)+168))
	if C&61440 == 16384 {
		goto i
	}
	m.StepsLeft = a - 1
	E = Fn2410(m, l1, 2, c, l3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	switch E + 1 {
	case 0:
		goto c
	case 1:
		goto j
	default:
		d = e
		goto b
	}
a:
	m.StepsLeft = a
	return 0
i:
	s = 0
	m.StepsLeft = a - 1
	Fn5906(m, s, 2, 8390832, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = e
	goto b
j:
	G = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if G&61440 == 16384 {
		goto k
	}
	x = *(*int64)(unsafe.Add(b, uint32(c)+152))
	if x == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(b, uint32(c)+8))
	if y == 0 {
		goto d
	}
	if x != y {
		goto c
	}
	W = *(*int64)(unsafe.Add(b, uint32(c)+144))
	X = *(*int64)(unsafe.Add(b, uint32(c)))
	if W != X {
		goto c
	}
	d = e
	goto b
k:
	t = 0
	m.StepsLeft = a - 1
	Fn5906(m, t, 2, 8390892, t)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = e
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn2284(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if f == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn2284(m, l1, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(j == 0)|base.B2i32(j != u) != 0 {
		o = j
		p = u
		goto e
	}
	v = 1
	k = f + v
	l = g + v
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if h == 0 {
		o = h
		p = n
		goto e
	}
	w = 1
	if h == n {
		k = k + w
		l = l + w
		goto m
	}
	o = h
	p = n
e:
	m.StepsLeft = a - 1
	Fn4610(m, f)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, g)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o-p == 0 {
		d = e
		goto b
	}
	goto c
l:
	m.StepsLeft = a - 1
	Fn4610(m, f)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = a - 1
	Q = Fn2401(m, q, i, -1, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = Q
	goto h
}
func Fn2427(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	a := m.M
	var aq, cI, cJ, cD, c7, cK, b9, cL, c8, c9, da, db, b, cM, g, i int32
	var ar, cE, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, ca, j, k, cb, l, cc, n, o, p, q int32
	var r, s, t, u, v, w, aM, x, y, cd, z, ce, A, cf, B, C int32
	var D, E, F, G, H, I, J, K, L, aN, cg, cN, aO, aP, ch, aQ int32
	var aR, ci, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, d int32
	var cj, a5, ck, a6, cl, a7, cm, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, cn, cF, cO, cP, cQ, cR, cS, cT, dc, cU, cV, cW, cX, cY, dd int32
	var de, df, dg, dh, c, cZ, h, N, bi, cG, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, co, O int32
	var P, cp, Q, cq, R, S, T, U, V, W, X, Y, Z, aa, bD, ab int32
	var ac, cr, ad, cs, ae, ct, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, bE, cu, c0, bF, bG, cv, bH, bI, cw, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, e, cx, bW, cy, bX, cz, bY, cA, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, cB, cH, c1, c2, c3, c4, c5 int32
	var c6, di, dj, cC, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB int32
	aq = l1 + 24
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = 63
	cD = cI & cJ
	c7 = 128
	*(*uint8)(unsafe.Add(a, uint32(aq+cD))) = uint8(c7)
	cK = cD + 1
	b9 = cD ^ cJ
	if 7 < uint32(b9) {
		cU = cK
		cV = b9
		cW = cI
	} else {
		if b9 != 0 {
			base.MemoryFill(m, cK+aq, int32(0), b9)
		} else {
		}
		cL = 64
		c8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		c9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		da = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		b = aq
		cM = cL
		g = da
		i = c9
		ar = c8
		cE = db
		for {
			f--
			if f < 0 {
				f = base.StepsOut(m, f)
			}
			as = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(l1)+88)) = as
			at = 4
			au = *(*int32)(unsafe.Add(a, uint32(b+at)))
			*(*int32)(unsafe.Add(a, uint32(l1)+92)) = au
			av = *(*int32)(unsafe.Add(a, uint32(b+8)))
			*(*int32)(unsafe.Add(a, uint32(l1)+96)) = av
			aw = 12
			ax = *(*int32)(unsafe.Add(a, uint32(b+aw)))
			*(*int32)(unsafe.Add(a, uint32(l1)+100)) = ax
			ay = 16
			az = *(*int32)(unsafe.Add(a, uint32(b+ay)))
			*(*int32)(unsafe.Add(a, uint32(l1)+104)) = az
			aA = 20
			aB = *(*int32)(unsafe.Add(a, uint32(b+aA)))
			*(*int32)(unsafe.Add(a, uint32(l1)+108)) = aB
			aC = *(*int32)(unsafe.Add(a, uint32(b+24)))
			*(*int32)(unsafe.Add(a, uint32(l1)+112)) = aC
			aD = *(*int32)(unsafe.Add(a, uint32(b+28)))
			*(*int32)(unsafe.Add(a, uint32(l1)+116)) = aD
			aE = *(*int32)(unsafe.Add(a, uint32(b+32)))
			*(*int32)(unsafe.Add(a, uint32(l1)+120)) = aE
			aF = *(*int32)(unsafe.Add(a, uint32(b+36)))
			*(*int32)(unsafe.Add(a, uint32(l1)+124)) = aF
			aG = *(*int32)(unsafe.Add(a, uint32(b+40)))
			*(*int32)(unsafe.Add(a, uint32(l1)+128)) = aG
			aH = *(*int32)(unsafe.Add(a, uint32(b+44)))
			*(*int32)(unsafe.Add(a, uint32(l1)+132)) = aH
			aI = *(*int32)(unsafe.Add(a, uint32(b+48)))
			*(*int32)(unsafe.Add(a, uint32(l1)+136)) = aI
			aJ = *(*int32)(unsafe.Add(a, uint32(b+52)))
			*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aJ
			aK = *(*int32)(unsafe.Add(a, uint32(b+56)))
			*(*int32)(unsafe.Add(a, uint32(l1)+144)) = aK
			aL = *(*int32)(unsafe.Add(a, uint32(b+60)))
			*(*int32)(unsafe.Add(a, uint32(l1)+148)) = aL
			ca = 7
			j = base.I32_rotl(as+(cE+(g&(i^ar)^ar))-680876936, ca) + g
			k = base.I32_rotl(ar+au+(j&(g^i)^i)-389564586, aw) + j
			cb = 17
			l = base.I32_rotl(i+av+(k&(j^g)^g)+606105819, cb) + k
			cc = 22
			n = base.I32_rotl(g+ax+(l&(j^k)^j)-1044525330, cc) + l
			o = base.I32_rotl(j+az+(n&(k^l)^k)-176418897, ca) + n
			p = base.I32_rotl(k+aB+(o&(n^l)^l)+1200080426, aw) + o
			q = base.I32_rotl(aC+l+(p&(n^o)^n)-1473231341, cb) + p
			r = base.I32_rotl(n+aD+(q&(o^p)^o)-45705983, cc) + q
			s = base.I32_rotl(o+aE+(r&(p^q)^p)+1770035416, ca) + r
			t = base.I32_rotl(p+aF+(s&(r^q)^q)-1958414417, aw) + s
			u = base.I32_rotl(aG+q+(t&(r^s)^r)-42063, cb) + t
			v = base.I32_rotl(r+aH+(u&(s^t)^s)-1990404162, cc) + u
			w = base.I32_rotl(s+aI+(v&(t^u)^t)+1804603682, ca) + v
			aM = base.I32_rotl(t+aJ+(w&(v^u)^u)-40341101, aw) + w
			x = base.I32_rotl(aK+u+(aM&(v^w)^v)-1502002290, cb) + aM
			y = base.I32_rotl(v+aL+(x&(w^aM)^w)+1236535329, cc) + x
			cd = 5
			z = base.I32_rotl(w+au+((y^x)&aM^x)-165796510, cd) + y
			ce = 9
			A = base.I32_rotl(aM+aC+((z^y)&x^y)-1069501632, ce) + z
			cf = 14
			B = base.I32_rotl(aH+x+((A^z)&y^z)+643717713, cf) + A
			C = base.I32_rotl(y+as+((A^B)&z^A)-373897302, aA) + B
			D = base.I32_rotl(z+aB+((C^B)&A^B)-701558691, cd) + C
			E = base.I32_rotl(A+aG+((D^C)&B^C)+38016083, ce) + D
			F = base.I32_rotl(aL+B+((E^D)&C^D)-660478335, cf) + E
			G = base.I32_rotl(C+az+((E^F)&D^E)-405537848, aA) + F
			H = base.I32_rotl(D+aF+((G^F)&E^F)+568446438, cd) + G
			I = base.I32_rotl(E+aK+((H^G)&F^G)-1019803690, ce) + H
			J = base.I32_rotl(ax+F+((I^H)&G^H)-187363961, cf) + I
			K = base.I32_rotl(G+aE+((I^J)&H^I)+1163531501, aA) + J
			L = base.I32_rotl(H+aJ+((K^J)&I^J)-1444681467, cd) + K
			aN = base.I32_rotl(I+av+((L^K)&J^K)-51403784, ce) + L
			cg = base.I32_rotl(aD+J+((aN^L)&K^L)+1735328473, cf) + aN
			cN = aN ^ cg
			aO = base.I32_rotl(K+aI+(L&cN^aN)-1926607734, aA) + cg
			aP = base.I32_rotl(L+aB+(cN^aO)-378558, at) + aO
			ch = 11
			aQ = base.I32_rotl(aN+aE+(aO^cg^aP)-2022574463, ch) + aP
			aR = base.I32_rotl(aH+cg+(aP^aO^aQ)+1839030562, ay) + aQ
			ci = 23
			aS = base.I32_rotl(aO+aK+(aP^aQ^aR)-35309556, ci) + aR
			aT = base.I32_rotl(aP+au+(aS^(aQ^aR))-1530992060, at) + aS
			aU = base.I32_rotl(aQ+az+(aS^aR^aT)+1272893353, ch) + aT
			aV = base.I32_rotl(aD+aR+(aT^aS^aU)-155497632, ay) + aU
			aW = base.I32_rotl(aS+aG+(aT^aU^aV)-1094730640, ci) + aV
			aX = base.I32_rotl(aT+aJ+(aW^(aU^aV))+681279174, at) + aW
			aY = base.I32_rotl(aU+as+(aW^aV^aX)-358537222, ch) + aX
			aZ = base.I32_rotl(ax+aV+(aX^aW^aY)-722521979, ay) + aY
			a0 = base.I32_rotl(aW+aC+(aX^aY^aZ)+76029189, ci) + aZ
			a1 = base.I32_rotl(aX+aF+(a0^(aY^aZ))-640364487, at) + a0
			a2 = base.I32_rotl(aY+aI+(a0^aZ^a1)-421815835, ch) + a1
			a3 = base.I32_rotl(aL+aZ+(a1^a0^a2)+530742520, ay) + a2
			a4 = base.I32_rotl(a0+av+(a1^a2^a3)-995338651, ci) + a3
			d = -1
			cj = 6
			a5 = base.I32_rotl(a1+as+(a4|(a2^d)^a3)-198630844, cj) + a4
			ck = 10
			a6 = base.I32_rotl(a2+aD+(a5|(a3^d)^a4)+1126891415, ck) + a5
			cl = 15
			a7 = base.I32_rotl(aK+a3+(a6|(a4^d)^a5)-1416354905, cl) + a6
			cm = 21
			a8 = base.I32_rotl(a4+aB+(a7|(a5^d)^a6)-57434055, cm) + a7
			a9 = base.I32_rotl(a5+aI+(a8|(a6^d)^a7)+1700485571, cj) + a8
			ba = base.I32_rotl(a6+ax+(a9|(a7^d)^a8)-1894986606, ck) + a9
			bb = base.I32_rotl(aG+a7+(ba|(a8^d)^a9)-1051523, cl) + ba
			bc = base.I32_rotl(a8+au+(bb|(a9^d)^ba)-2054922799, cm) + bb
			bd = base.I32_rotl(a9+aE+(bc|(ba^d)^bb)+1873313359, cj) + bc
			be = base.I32_rotl(ba+aL+(bd|(bb^d)^bc)-30611744, ck) + bd
			bf = base.I32_rotl(aC+bb+(be|(bc^d)^bd)-1560198380, cl) + be
			bg = base.I32_rotl(bc+aJ+(bf|(bd^d)^be)+1309151649, cm) + bf
			bh = base.I32_rotl(bd+az+(bg|(be^d)^bf)-145523070, cj) + bg
			cn = base.I32_rotl(be+aH+(bh|(bf^d)^bg)-1120210379, ck) + bh
			cF = base.I32_rotl(av+bf+(cn|(bg^d)^bh)+718787259, cl) + cn
			cO = g + cF + base.I32_rotl(bg+aF+(cF|(bh^d)^cn)-343485551, cm)
			cP = cF + i
			cQ = cn + ar
			cR = bh + cE
			cS = -64
			cT = cM + cS
			if cT != 0 {
				b = b - cS
				cM = cT
				g = cO
				i = cP
				ar = cQ
				cE = cR
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = cQ
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = cP
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cO
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cR
		dc = *(*int32)(unsafe.Add(a, uint32(l1)))
		cU = 0
		cV = cL
		cW = dc
	}
	cX = cV - 8
	if cX != 0 {
		base.MemoryFill(m, cU+aq, int32(0), cX)
	} else {
	}
	cY = cW << 3
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = cY
	*(*int32)(unsafe.Add(a, uint32(l1))) = cY
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = aq
	cZ = 64
	h = dg
	N = df
	bi = de
	cG = dh
	for {
		f--
		if f < 0 {
			f = base.StepsOut(m, f)
		}
		bj = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bj
		bk = 4
		bl = *(*int32)(unsafe.Add(a, uint32(c+bk)))
		*(*int32)(unsafe.Add(a, uint32(l1)+92)) = bl
		bm = *(*int32)(unsafe.Add(a, uint32(c+8)))
		*(*int32)(unsafe.Add(a, uint32(l1)+96)) = bm
		bn = 12
		bo = *(*int32)(unsafe.Add(a, uint32(c+bn)))
		*(*int32)(unsafe.Add(a, uint32(l1)+100)) = bo
		bp = 16
		bq = *(*int32)(unsafe.Add(a, uint32(c+bp)))
		*(*int32)(unsafe.Add(a, uint32(l1)+104)) = bq
		br = 20
		bs = *(*int32)(unsafe.Add(a, uint32(c+br)))
		*(*int32)(unsafe.Add(a, uint32(l1)+108)) = bs
		bt = *(*int32)(unsafe.Add(a, uint32(c+24)))
		*(*int32)(unsafe.Add(a, uint32(l1)+112)) = bt
		bu = *(*int32)(unsafe.Add(a, uint32(c+28)))
		*(*int32)(unsafe.Add(a, uint32(l1)+116)) = bu
		bv = *(*int32)(unsafe.Add(a, uint32(c+32)))
		*(*int32)(unsafe.Add(a, uint32(l1)+120)) = bv
		bw = *(*int32)(unsafe.Add(a, uint32(c+36)))
		*(*int32)(unsafe.Add(a, uint32(l1)+124)) = bw
		bx = *(*int32)(unsafe.Add(a, uint32(c+40)))
		*(*int32)(unsafe.Add(a, uint32(l1)+128)) = bx
		by = *(*int32)(unsafe.Add(a, uint32(c+44)))
		*(*int32)(unsafe.Add(a, uint32(l1)+132)) = by
		bz = *(*int32)(unsafe.Add(a, uint32(c+48)))
		*(*int32)(unsafe.Add(a, uint32(l1)+136)) = bz
		bA = *(*int32)(unsafe.Add(a, uint32(c+52)))
		*(*int32)(unsafe.Add(a, uint32(l1)+140)) = bA
		bB = *(*int32)(unsafe.Add(a, uint32(c+56)))
		*(*int32)(unsafe.Add(a, uint32(l1)+144)) = bB
		bC = *(*int32)(unsafe.Add(a, uint32(c+60)))
		*(*int32)(unsafe.Add(a, uint32(l1)+148)) = bC
		co = 7
		O = base.I32_rotl(bj+(cG+(h&(N^bi)^bi))-680876936, co) + h
		P = base.I32_rotl(bi+bl+(O&(h^N)^N)-389564586, bn) + O
		cp = 17
		Q = base.I32_rotl(N+bm+(P&(O^h)^h)+606105819, cp) + P
		cq = 22
		R = base.I32_rotl(h+bo+(Q&(O^P)^O)-1044525330, cq) + Q
		S = base.I32_rotl(O+bq+(R&(P^Q)^P)-176418897, co) + R
		T = base.I32_rotl(P+bs+(S&(R^Q)^Q)+1200080426, bn) + S
		U = base.I32_rotl(bt+Q+(T&(R^S)^R)-1473231341, cp) + T
		V = base.I32_rotl(R+bu+(U&(S^T)^S)-45705983, cq) + U
		W = base.I32_rotl(S+bv+(V&(T^U)^T)+1770035416, co) + V
		X = base.I32_rotl(T+bw+(W&(V^U)^U)-1958414417, bn) + W
		Y = base.I32_rotl(bx+U+(X&(V^W)^V)-42063, cp) + X
		Z = base.I32_rotl(V+by+(Y&(W^X)^W)-1990404162, cq) + Y
		aa = base.I32_rotl(W+bz+(Z&(X^Y)^X)+1804603682, co) + Z
		bD = base.I32_rotl(X+bA+(aa&(Z^Y)^Y)-40341101, bn) + aa
		ab = base.I32_rotl(bB+Y+(bD&(Z^aa)^Z)-1502002290, cp) + bD
		ac = base.I32_rotl(Z+bC+(ab&(aa^bD)^aa)+1236535329, cq) + ab
		cr = 5
		ad = base.I32_rotl(aa+bl+((ac^ab)&bD^ab)-165796510, cr) + ac
		cs = 9
		ae = base.I32_rotl(bD+bt+((ad^ac)&ab^ac)-1069501632, cs) + ad
		ct = 14
		af = base.I32_rotl(by+ab+((ae^ad)&ac^ad)+643717713, ct) + ae
		ag = base.I32_rotl(ac+bj+((ae^af)&ad^ae)-373897302, br) + af
		ah = base.I32_rotl(ad+bs+((ag^af)&ae^af)-701558691, cr) + ag
		ai = base.I32_rotl(ae+bx+((ah^ag)&af^ag)+38016083, cs) + ah
		aj = base.I32_rotl(bC+af+((ai^ah)&ag^ah)-660478335, ct) + ai
		ak = base.I32_rotl(ag+bq+((ai^aj)&ah^ai)-405537848, br) + aj
		al = base.I32_rotl(ah+bw+((ak^aj)&ai^aj)+568446438, cr) + ak
		am = base.I32_rotl(ai+bB+((al^ak)&aj^ak)-1019803690, cs) + al
		an = base.I32_rotl(bo+aj+((am^al)&ak^al)-187363961, ct) + am
		ao = base.I32_rotl(ak+bv+((am^an)&al^am)+1163531501, br) + an
		ap = base.I32_rotl(al+bA+((ao^an)&am^an)-1444681467, cr) + ao
		bE = base.I32_rotl(am+bm+((ap^ao)&an^ao)-51403784, cs) + ap
		cu = base.I32_rotl(bu+an+((bE^ap)&ao^ap)+1735328473, ct) + bE
		c0 = bE ^ cu
		bF = base.I32_rotl(ao+bz+(ap&c0^bE)-1926607734, br) + cu
		bG = base.I32_rotl(ap+bs+(c0^bF)-378558, bk) + bF
		cv = 11
		bH = base.I32_rotl(bE+bv+(bF^cu^bG)-2022574463, cv) + bG
		bI = base.I32_rotl(by+cu+(bG^bF^bH)+1839030562, bp) + bH
		cw = 23
		bJ = base.I32_rotl(bF+bB+(bG^bH^bI)-35309556, cw) + bI
		bK = base.I32_rotl(bG+bl+(bJ^(bH^bI))-1530992060, bk) + bJ
		bL = base.I32_rotl(bH+bq+(bJ^bI^bK)+1272893353, cv) + bK
		bM = base.I32_rotl(bu+bI+(bK^bJ^bL)-155497632, bp) + bL
		bN = base.I32_rotl(bJ+bx+(bK^bL^bM)-1094730640, cw) + bM
		bO = base.I32_rotl(bK+bA+(bN^(bL^bM))+681279174, bk) + bN
		bP = base.I32_rotl(bL+bj+(bN^bM^bO)-358537222, cv) + bO
		bQ = base.I32_rotl(bo+bM+(bO^bN^bP)-722521979, bp) + bP
		bR = base.I32_rotl(bN+bt+(bO^bP^bQ)+76029189, cw) + bQ
		bS = base.I32_rotl(bO+bw+(bR^(bP^bQ))-640364487, bk) + bR
		bT = base.I32_rotl(bP+bz+(bR^bQ^bS)-421815835, cv) + bS
		bU = base.I32_rotl(bC+bQ+(bS^bR^bT)+530742520, bp) + bT
		bV = base.I32_rotl(bR+bm+(bS^bT^bU)-995338651, cw) + bU
		e = -1
		cx = 6
		bW = base.I32_rotl(bS+bj+(bV|(bT^e)^bU)-198630844, cx) + bV
		cy = 10
		bX = base.I32_rotl(bT+bu+(bW|(bU^e)^bV)+1126891415, cy) + bW
		cz = 15
		bY = base.I32_rotl(bB+bU+(bX|(bV^e)^bW)-1416354905, cz) + bX
		cA = 21
		bZ = base.I32_rotl(bV+bs+(bY|(bW^e)^bX)-57434055, cA) + bY
		b0 = base.I32_rotl(bW+bz+(bZ|(bX^e)^bY)+1700485571, cx) + bZ
		b1 = base.I32_rotl(bX+bo+(b0|(bY^e)^bZ)-1894986606, cy) + b0
		b2 = base.I32_rotl(bx+bY+(b1|(bZ^e)^b0)-1051523, cz) + b1
		b3 = base.I32_rotl(bZ+bl+(b2|(b0^e)^b1)-2054922799, cA) + b2
		b4 = base.I32_rotl(b0+bv+(b3|(b1^e)^b2)+1873313359, cx) + b3
		b5 = base.I32_rotl(b1+bC+(b4|(b2^e)^b3)-30611744, cy) + b4
		b6 = base.I32_rotl(bt+b2+(b5|(b3^e)^b4)-1560198380, cz) + b5
		b7 = base.I32_rotl(b3+bA+(b6|(b4^e)^b5)+1309151649, cA) + b6
		b8 = base.I32_rotl(b4+bq+(b7|(b5^e)^b6)-145523070, cx) + b7
		cB = base.I32_rotl(b5+by+(b8|(b6^e)^b7)-1120210379, cy) + b8
		cH = base.I32_rotl(bm+b6+(cB|(b7^e)^b8)+718787259, cz) + cB
		c1 = h + cH + base.I32_rotl(b7+bw+(cH|(b8^e)^cB)-343485551, cA)
		c2 = cH + N
		c3 = cB + bi
		c4 = b8 + cG
		c5 = -64
		c6 = cZ + c5
		if c6 != 0 {
			c = c - c5
			cZ = c6
			h = c1
			N = c2
			bi = c3
			cG = c4
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = c3
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c2
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c4
	di = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(di)
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cC = 8
	dk = int32(uint32(dj) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(dk)
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(dl)
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(dm)
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(dn)
	do = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dp = int32(uint32(do) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(dp)
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(dq)
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	du = int32(uint32(dt) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(du)
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(dv)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(dw)
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dz = int32(uint32(dy) >> (uint(cC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(dz)
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(dA)
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(dB)
	base.MemoryFill(m, l1, int32(0), int32(152))
	m.StepsLeft = f
	return
}
func Fn2533(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, f, v, h, w, x, y, i, j, z, A, g, o, B, p int32
	var C, D, q, c, d, r, s, E, e, F, G, H, I, J, K, L int32
	var t, N, u, O, P, Q, R, S, k int32
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n != 0 {
		k = n
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	h = Fn4431(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	x = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if x == 0 {
		k = h
		goto a
	}
	m.StepsLeft = b - 1
	Fn4435(m, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	i = l
	j = l
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if i < z {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = S
a:
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(f)+180))
	g = *(*int32)(unsafe.Add(a, uint32(A+j)))
	if g != 0 {
		goto e
	}
f:
	i = i + 1
	j = j + 4
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o)+8)))
	if B == 0 {
		goto g
	}
	q = o
h:
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r + 1
	s = r * 24
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = s + E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + q
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G & -17
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 == 0 {
		goto j
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.StepsLeft = b - 1
		L = Fn4510(m, c+16, K)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = (t | N) << 2
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(u+O)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(Q+u))) = s
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R + 1
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C | 32
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	q = D
	goto h
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
	goto k
}
func Fn2544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, U, d, V, W, X, Y, h, c, Z, B, u, k, aa, C, ab int32
	var D, ac, ad, i, l, E, ae, n, af, F, ag, ah, ai, aj, e, ak int32
	var al, G, am, o, an, H, ao, ap, I, J, v, K, w, x, y, p int32
	var L, z, A, q, N, aq, O, ar, P, as, at, j, r, Q, au, s int32
	var av, R, aw, ax, ay, az, f, aA, S, g, T int32
	_ = W
	t = 0
	U = m.G0
	d = U - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if V == t {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = 0
	aq = m.G0
	O = aq - 16
	m.G0 = O
	ar = *(*int32)(unsafe.Add(a, uint32(q)+108))
	if ar != 0 {
		goto m
	}
n:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if as != 0 {
		f = N
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if at == 0 {
		f = N
		goto b
	}
	f = -1
b:
	m.G0 = O + 16
	switch f + 1 {
	case 0:
		g = f
		goto a
	case 1:
		goto d
	default:
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = 1
	g = aA&S - S
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
d:
	g = 0
	goto a
l:
	if l2 != 0 {
		g = t
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn4173(m, l1, d+12, d+8, d+4)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn4609(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	B = c + 16
	if h != 0 {
		goto o
	}
p:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(h+B))) = uint8(u)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = m.G0
	C = aa - 16
	m.G0 = C
	ab = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if ab != 0 {
		goto q
	}
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ac != 0 {
		e = u
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad == 0 {
		e = u
		goto c
	}
	e = -1
c:
	m.G0 = C + 16
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	G = al - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto e
	}
i:
	o = -1
	if 4294967293 < uint32(e-1) {
		g = o
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = an & 4
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ap != 42 {
		goto s
	}
	if H != 0 {
		g = o
		goto a
	}
	goto d
e:
	m.StepsLeft = b
	return 0
o:
	base.MemoryCopy(m, B, Y, h)
	goto p
t:
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	l = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if l&14 == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[115]))
	if E == 0 {
		goto u
	}
	n = E
v:
	af = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if af == n {
		goto f
	}
	if l&8 != 0 {
		goto w
	}
x:
	if l&4 != 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	m.StepsLeft = b - 1
	aj = Fn2542(m, ai, n)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto j
	}
f:
	e = i
	goto c
q:
	m.StepsLeft = b - 1
	D = Fn4428(m, k+84, c)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto t
	}
	goto r
j:
	e = -1
	goto c
u:
	m.StepsLeft = b - 1
	ae = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	n = ae
	goto v
w:
	m.StepsLeft = b - 1
	F = Fn2541(m, n, k, c)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto z
	}
	if l&1 != 0 {
		goto f
	}
	goto x
z:
	e = F
	goto c
y:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ag != k {
		e = 0
		goto c
	}
	goto j
s:
	if H == 0 {
		g = o
		goto a
	}
	I = 17
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+I))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+I))))
	if base.B2i32(v == 0)|base.B2i32(v != K) != 0 {
		z = v
		A = K
		goto k
	}
	T = 18
	w = l1 + T
	x = J + T
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if p == 0 {
		z = p
		A = y
		goto k
	}
	L = 1
	if p == y {
		w = w + L
		x = x + L
		goto A
	}
	z = p
	A = y
k:
	if z-A == 0 {
		goto d
	}
	g = o
	goto a
B:
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if r&14 == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[115]))
	if Q == 0 {
		goto C
	}
	s = Q
D:
	av = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if av == s {
		goto g
	}
	if r&8 != 0 {
		goto E
	}
F:
	if r&4 != 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	m.StepsLeft = b - 1
	az = Fn2542(m, ay, s)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto h
	}
g:
	f = j
	goto b
m:
	m.StepsLeft = b - 1
	P = Fn4428(m, q+84, l1)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		goto B
	}
	goto n
h:
	f = -1
	goto b
C:
	m.StepsLeft = b - 1
	au = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	s = au
	goto D
E:
	m.StepsLeft = b - 1
	R = Fn2541(m, s, q, l1)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto H
	}
	if r&1 != 0 {
		goto g
	}
	goto F
H:
	f = R
	goto b
G:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aw != q {
		f = 0
		goto b
	}
	goto h
	goto h
}
func Fn2588(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, h, r, i, d, s, t, u, v, w, x, y, j, z, k, l int32
	var A, B, n, C, D, f, E, F, G, g, H, I, J, K, L, o int32
	var N, p, O, P, Q, R, S, T, U, e, V, W, c int32
	q = m.G0
	h = q - 16
	m.G0 = h
	switch l1 - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2, 3, 4:
		goto d
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(r)+80))
	if i == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, h+12)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if d == 0 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if t != 0 {
		c = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	c = d
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return c
c:
	c = 0
	goto a
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(K) < 1073741824 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	o = Fn4488(m, 11253036, L)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	p = N
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p)+40)))
	if O&8 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	P = Fn2536(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = P
k:
	if e == 0 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if V&64 != 0 {
		c = e
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
	c = e
	goto a
g:
	m.StepsLeft = b - 1
	g = Fn2536(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if g == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if I&64 != 0 {
		c = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	c = g
	goto a
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+276))
	if x != 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+56))
	m.StepsLeft = b - 1
	f = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if F&64 != 0 {
		c = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	c = f
	goto a
b:
	m.StepsLeft = b
	return 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(y) < 1073741824 {
		k = l0
		goto f
	}
	m.StepsLeft = b - 1
	j = Fn75(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if j != 0 {
		k = j
		goto f
	}
	n = 10170688
m:
	c = n
	goto a
f:
	l = 0
	m.StepsLeft = b - 1
	A = Fn246(m, k, l, l, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	n = A
	goto m
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+56))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	e = T
	goto k
i:
	p = 0
	goto j
}
func Fn2678(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, h, d, l, n, o, p, q, r, s, t, u, i, v, w int32
	var x, j, y, g, z, A, B, e, C int32
	var f int64
	k = m.G0
	c = k - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h) <= 1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2806(m, 0, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn2807(m, 1, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	d = *(*int32)(unsafe.Add(a, _consts[116]))
	if d == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if o&4 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[118]))
	if r != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+184))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = i
	v = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = i
	x = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = x
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if h != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
c:
	m.StepsLeft = b - 1
	Fn2675(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	Fn4551(m, l, 8444616, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	Fn4551(m, p, 8444577, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	Fn4551(m, s, 8397675, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if j&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = z + 1
	goto c
}
func Fn2679(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, h, n, o, p, d, q, r, s, t, u, i, j, v, w int32
	var k, x, g, y, z, A, e, B int32
	var f int64
	l = m.G0
	c = l - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h) <= 1 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2806(m, 0, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn2807(m, 1, e, e, e, e)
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
d:
	n = *(*int32)(unsafe.Add(a, _consts[118]))
	if n != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if q == 2 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	Fn4551(m, s, 8508503, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	Fn4551(m, o, 8397675, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)+184))
	i = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = i
	j = *(*int32)(unsafe.Add(a, _consts[116]))
	if j != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = v
	*(*int32)(unsafe.Add(a, _consts[116])) = d
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	w = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if h != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
c:
	m.StepsLeft = b - 1
	Fn2675(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if r == 0 {
		goto h
	}
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = i
	goto j
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if k&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	goto c
}
func Fn2707(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, O, c, P, n, Q, g, R, S, o, T, U, h, V, W, p int32
	var X, Y, i, Z, q, r, aa, ab, ac, d, ad, s, t, u, e, v int32
	var w, f, j, x, y, k, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, ae int32
	l = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 3 {
		goto f
	}
	g = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto g
	}
	o = 1
	m.StepsLeft = b - 1
	T = Fn2829(m, g, c+12, o)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		E = g
		F = o
		goto b
	}
h:
	h = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V == 6 {
		goto i
	}
	p = 2
	m.StepsLeft = b - 1
	X = Fn2829(m, h, c+8, p)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		E = h
		F = p
		goto b
	}
j:
	i = l0 + 80
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Z == 4 {
		goto k
	}
	r = 3
	m.StepsLeft = b - 1
	aa = Fn2822(m, i, c+4, r)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		G = i
		H = r
		I = 0
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ac
l:
	if d < 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = 16
	u = s + t
	e = *(*int32)(unsafe.Add(a, uint32(s)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = v + t
	f = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if u == w {
		goto n
	}
	if uint32(e) < uint32(f) {
		goto o
	}
	j = f
p:
	if uint32(d) < uint32(j) {
		goto q
	}
	x = j
r:
	m.StepsLeft = b - 1
	y = Fn6131(m, u, w, x)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		goto s
	}
	if uint32(d) < uint32(f) {
		goto t
	}
	k = f
u:
	if uint32(e) < uint32(k) {
		goto v
	}
	z = 1
w:
	if uint32(d) < uint32(e) {
		goto x
	}
	A = e
y:
	if A != k {
		goto z
	}
	B = 0
A:
	C = B
B:
	D = C
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2807(m, N, L, 0, J, K)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
f:
	n = 3
	m.StepsLeft = b - 1
	Fn2806(m, n, n)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		J = 0
		K = l
		L = l
		N = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	J = I
	K = G
	L = H
	N = 9
	goto e
b:
	G = E
	H = F
	I = 4
	goto c
g:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	goto h
i:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	goto j
k:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	d = q
	goto l
m:
	m.StepsLeft = b - 1
	Fn2810(m, 3, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
n:
	D = 0
	goto C
o:
	j = e
	goto p
q:
	x = d
	goto r
s:
	C = y
	goto B
t:
	k = d
	goto u
v:
	z = -1
	goto w
x:
	A = d
	goto y
z:
	B = z
	goto A
}
func Fn2725(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, K, c, v, L, w, N, e, x, y, z, O, P, A, Q, l int32
	var n, o, p, R, S, T, q, U, V, B, r, s, C, W, f, X int32
	var Y, g, t, Z, h, D, E, F, aa, u, i, d, G, ab, H, ac int32
	var j, ad, ae, I, af, ag, ah, J int32
	_ = ag
	k = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	v = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != v {
		goto g
	}
	e = l0 + 48
	x = 9
	y = 30
	z = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch O - 6 {
	case 0:
		goto h
	default:
		l = e
		n = x
		o = z
		p = y
	case 2:
		goto i
	}
c:
	m.StepsLeft = b - 1
	Fn2807(m, n, o, 0, p, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	U = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	B = 11252760
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	if r == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s != 0 {
		goto m
	}
n:
	B = r + 32
	goto k
i:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	q = T
	goto d
g:
	w = 1
	m.StepsLeft = b - 1
	Fn2806(m, w, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		l = k
		n = v
		o = k
		p = k
		goto c
	}
a:
	m.StepsLeft = b
	return
h:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	A = Fn4116(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if A != 0 {
		q = A
		goto d
	}
	l = e
	n = x
	o = z
	p = y
	goto c
o:
	X = *(*int32)(unsafe.Add(a, uint32(q)+60))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+56))
	g = Y
	t = X * 24
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto j
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if Z == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if D&1 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if E == f {
		goto e
	}
	if D&4 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if F != 0 {
		goto q
	}
	u = E
r:
	i = u
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto t
	}
	if f != i {
		goto u
	}
	H = 1
v:
	if H == 0 {
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ad&64 != 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
	I = 262
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ag = Fn4466(m, af, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	J = 24
	g = g + J
	t = t - J
	goto p
f:
	goto o
l:
	f = 0
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(s)+12))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if C|base.B2i32(W != 1) != 0 {
		f = C
		goto f
	}
	goto n
q:
	aa = *(*int32)(unsafe.Add(a, uint32(F)+12))
	u = aa
	goto r
u:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i = ac
	goto s
t:
	d = f
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 0
	if base.B2i32(d == G)|base.B2i32(u == d) != 0 {
		H = base.B2i32(d != G)
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d = ab
	goto y
w:
	I = 6
	goto x
}
func Fn2818(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, g, l, C, h, D, n, E, F, G, H, i, j, o, I int32
	var e, J, k, p, K, L, q, N, f, r, s, d, O, t, u, v int32
	var w, P, x, Q, y, R, z, S, A, T, U int32
	var V int64
	B = m.G0
	c = B - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[120]))
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C != 1 {
		goto e
	}
	j = l
f:
	o = *(*int32)(unsafe.Add(a, uint32(j)+20))
	I = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.StepsLeft = b - 1
	e = Fn4098(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[120]))
	if k == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if K != 1 {
		goto h
	}
	q = p
i:
	m.StepsLeft = b - 1
	N = Fn4101(m, q, l1)
	a = m.M
	b = m.StepsLeft
	f = N
j:
	r = l1 - 1
	if uint32(r) < uint32(o) {
		goto k
	}
	s = o
l:
	V = *(*int64)(unsafe.Add(a, uint32(I+s<<4)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	m.StepsLeft = b - 1
	d = Fn4171(m, c+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	t = 8581403
n:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = t
	if d != 0 {
		goto o
	}
	u = l0
p:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = u
	if f != 0 {
		goto q
	}
	v = 8581403
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	if f != 0 {
		goto s
	}
	w = 8581403
t:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 16
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8503592, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&64 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	y = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto c
	}
	if x&128 != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&64 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	A = S - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto b
	}
	if z&128 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	U = *(*int32)(unsafe.Add(a, _consts[60]))
	m.G0 = c + 32
	m.StepsLeft = b
	return base.B2i32(U == 0)
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D == 1 {
		i = h
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if E&252 != 204 {
		i = h
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[121]))
	G = *(*int32)(unsafe.Add(a, uint32(n)+16))
	H = *(*int32)(unsafe.Add(a, uint32(F+G<<2)))
	i = H
d:
	j = i
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	f = 0
	goto j
h:
	m.StepsLeft = b - 1
	L = Fn4095(m, k)
	a = m.M
	b = m.StepsLeft
	q = L
	goto i
k:
	s = r
	goto l
m:
	t = 8563825
	goto n
o:
	u = d + 16
	goto p
q:
	v = f
	goto r
s:
	w = 8564965
	goto t
u:
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
v:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn2821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, k, f, g, l, n, o, p, q, r, s, t, u, i, v, w int32
	var j, e int32
	var c, d float64
	h = 0
	k = m.G0
	f = k - 16
	m.G0 = f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch g - 5 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if uint32(g) <= 2 {
		goto h
	}
	if g != 3 {
		goto a
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	e = j
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
d:
	e = 1
	goto b
a:
	e = 0
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	p = Fn4410(m, o, l1, f+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	switch p {
	case 0:
		goto a
	default:
	case 4:
		goto i
	}
	d = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(d, d)|base.F64_gt(d, float64(2.147483647e+09))|base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		goto a
	}
	if base.F64_ne(base.F64_trunc(d), d) != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(d)
i:
	u = *(*int32)(unsafe.Add(a, _consts[60]))
	if u == 0 {
		goto d
	}
	goto a
f:
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(c, c)|base.F64_gt(c, float64(2.147483647e+09))|base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		e = h
		goto b
	}
	if base.F64_ne(base.F64_trunc(c), c) != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(c)
	goto d
l:
	if l2 != -1 {
		goto n
	}
o:
	n = *(*int32)(unsafe.Add(a, _consts[60]))
	if n != 0 {
		e = h
		goto b
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto o
	}
c:
	m.StepsLeft = b
	return 0
j:
	if l2 != -1 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	if t != 0 {
		goto a
	}
	goto k
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4348(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	goto q
h:
	i = 1
	if g == i {
		goto r
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	e = i
	goto b
r:
	m.StepsLeft = b - 1
	v = Fn2818(m, 8403215, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if v == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, c, t, f, u, j, k, v, w, x, y, z, A, B, l int32
	var n, C, D, E, g, h, F, G, H, I, o, J, K, L, i, N int32
	var O, p, q, P, Q, r, R, e int32
	d = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	if l0 == d {
		e = d
		goto b
	}
	m.StepsLeft = b - 1
	f = Fn152(m, l0, 8504483, 10, 0)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if u == 0 {
		e = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[45]))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	v = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	w = Fn154(m, c+16, v, f, l1, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto c
	}
	r = -1
d:
	m.StepsLeft = b - 1
	Fn4337(m, c+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = r
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	y = *(*int32)(unsafe.Add(a, _consts[122]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+108))
	l = 0
	m.StepsLeft = b - 1
	n = Fn2912(m, y, z, B, l, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if D == 6 {
		goto e
	}
	g = j
f:
	h = 0
	F = *(*int32)(unsafe.Add(a, _consts[122]))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+316))
	m.StepsLeft = b - 1
	o = Fn2912(m, F, G, I, h, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if K == 6 {
		goto g
	}
	i = j
h:
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if O != 0 {
		goto i
	}
	p = 8581403
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	if N != 0 {
		goto k
	}
	q = 8581403
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	P = Fn4528(m, 0, 8523119, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	r = h
	goto d
e:
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	g = E
	goto f
g:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	i = L
	goto h
i:
	p = 8570457
	goto j
k:
	q = 8569701
	goto l
}
func Fn2966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, i, d, e, h, s, j, t, u, v, w, g, k, x int32
	var y, z, A, l, B, n, C, D, E, o, F, G, H, f, I, p int32
	var J, K, L int32
	var N int64
	q = m.G0
	c = q - 16
	m.G0 = c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r == 10 {
		goto d
	}
	d = l1
	e = 0
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if j&65280 != 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	v = Fn2965(m, u, c, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = g + 8
	if v != 0 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if A == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
c:
	if l2&6 == 0 {
		goto a
	}
	if e != 0 {
		goto i
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if H == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	p = I - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
d:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = i + 8
	e = i
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
	goto g
b:
	m.StepsLeft = b
	return 0
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if x != 0 {
		goto k
	}
l:
	N = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = N
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	goto c
k:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	goto l
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4605(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
j:
	m.StepsLeft = b - 1
	Fn4336(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3030(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, e, v, c, f, j, w, g, x, y, z, A, B, k, d int32
	var C, l, h, D, n, E, o, p, q, r, F, G, s, H, I, J int32
	var K, t int32
	_ = I
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 6 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if F == 0 {
		goto c
	}
	s = e
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	I = Fn4384(m, l0+H, i, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = K
e:
	m.StepsLeft = b
	return t + 28
b:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = B + j
	m.StepsLeft = b - 1
	d = Fn4609(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	l = d + 16
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = D + 1
	if n != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z&A&512 | 22
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + E
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	p = o
k:
	q = p
	r = 262
l:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	t = l1
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + w
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		q = g
		r = 6
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	p = g
	goto k
a:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, l, c+16, h)
	goto h
i:
	base.MemoryCopy(m, l+h, f+16, n)
	goto j
c:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 11252440
	goto d
}
func Fn3034(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, e, v, c, f, j, w, g, x, y, z, A, B, k, d int32
	var C, l, h, D, n, E, o, p, q, r, F, G, s, H, I, J int32
	var K, t int32
	_ = I
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 6 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if F == 0 {
		goto c
	}
	s = e
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	I = Fn4384(m, l0+H, s, i)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = K
e:
	m.StepsLeft = b
	return t + 28
b:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = B + j
	m.StepsLeft = b - 1
	d = Fn4609(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	l = d + 16
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = D + 1
	if n != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z&A&512 | 22
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + E
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	p = o
k:
	q = p
	r = 262
l:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	t = l1
	goto e
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + w
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		q = g
		r = 6
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	p = g
	goto k
a:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, l, f+16, h)
	goto h
i:
	base.MemoryCopy(m, l+h, c+16, n)
	goto j
c:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 11252440
	goto d
}
func Fn3072(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, v, j, w, x, y, z, e, c, f, A, k, B, l int32
	var C, D, E, g, F, n, G, o, H, I, J, K, p, L, q, r int32
	var N, s, O, t, u, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if i != w {
		goto f
	}
	if uint32(i) < 4 {
		goto g
	}
	m.StepsLeft = b - 1
	x = Fn4398(m, h, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = z
	c = x
b:
	f = l0 + e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if A == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4336(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if F == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[60]))
	if J != 0 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if N != 1 {
		t = r
		goto e
	}
	u = r
k:
	m.StepsLeft = b - 1
	P = Fn2986(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return P
f:
	e = d
	c = 0
	goto b
g:
	e = d
	c = 1
	goto b
a:
	m.StepsLeft = b
	return 0
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return t
l:
	if c == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if O == 1 {
		u = s
		goto k
	}
	t = s
	goto e
i:
	if p == 34 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto n
	}
	q = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = q
	m.StepsLeft = b
	return l1 + 28
n:
	q = 3
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3077(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, v, w, d, k, f, l, x, y, z, A, c, g, h int32
	var B, n, C, o, D, E, F, G, p, H, q, r, I, s, J, t int32
	var u, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2963(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 11252440
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + f
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if k != x {
		goto g
	}
	if uint32(k) < 4 {
		goto h
	}
	m.StepsLeft = b - 1
	y = Fn4398(m, d, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = y
	g = A
c:
	h = l0 + g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if B == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4336(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[60]))
	if F != 0 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto j
	}
	if c != 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if I != 1 {
		t = r
		goto e
	}
	u = r
l:
	m.StepsLeft = b - 1
	K = Fn2986(m, l0, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
f:
	if j != 10 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	d = v + 8
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	c = 0
	g = f
	goto c
h:
	c = 1
	g = f
	goto c
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
e:
	m.StepsLeft = b
	return t
m:
	if c == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if J == 1 {
		u = s
		goto l
	}
	t = s
	goto e
j:
	if p == 34 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto o
	}
	q = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = q
	m.StepsLeft = b
	return l1 + 28
o:
	q = 3
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3082(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, v, j, w, x, y, z, e, c, f, A, k, B, l int32
	var C, D, E, g, F, n, G, o, H, I, J, K, p, L, q, r int32
	var N, s, O, t, u, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if i != w {
		goto f
	}
	if uint32(i) < 4 {
		goto g
	}
	m.StepsLeft = b - 1
	x = Fn4398(m, h, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = z
	c = x ^ 1
b:
	f = l0 + e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if A == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4336(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if F == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[60]))
	if J != 0 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if N != 1 {
		t = r
		goto e
	}
	u = r
k:
	m.StepsLeft = b - 1
	P = Fn2986(m, l0, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return P
f:
	e = d
	c = 1
	goto b
g:
	e = d
	c = 0
	goto b
a:
	m.StepsLeft = b
	return 0
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return t
l:
	if c == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if O == 1 {
		u = s
		goto k
	}
	t = s
	goto e
i:
	if p == 34 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto n
	}
	q = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = q
	m.StepsLeft = b
	return l1 + 28
n:
	q = 3
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3087(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, v, w, d, k, f, l, x, y, z, A, c, g, h int32
	var B, n, C, o, D, E, F, G, p, H, q, r, I, s, J, t int32
	var u, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2963(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 11252440
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + f
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if k != x {
		goto g
	}
	if uint32(k) < 4 {
		goto h
	}
	m.StepsLeft = b - 1
	y = Fn4398(m, d, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = y ^ 1
	g = A
c:
	h = l0 + g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if B == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4336(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[60]))
	if F != 0 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto j
	}
	if c != 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if I != 1 {
		t = r
		goto e
	}
	u = r
l:
	m.StepsLeft = b - 1
	K = Fn2986(m, l0, u)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
f:
	if j != 10 {
		d = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	d = v + 8
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	c = 1
	g = f
	goto c
h:
	c = 0
	g = f
	goto c
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
e:
	m.StepsLeft = b
	return t
m:
	if c == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if J == 1 {
		u = s
		goto l
	}
	t = s
	goto e
j:
	if p == 34 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto o
	}
	q = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = q
	m.StepsLeft = b
	return l1 + 28
o:
	q = 3
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, t, d, e, u, v, w, f, x, g, y, z, A int32
	var B, h, C, i, D, E, F, G, j, H, k, l, I, n, J, o int32
	var p, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto e
	}
	c = l2
f:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == 0 {
		goto g
	}
	d = l3
h:
	m.StepsLeft = b - 1
	e = Fn4392(m, c, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v&6 == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	g = x - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if A&6 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if B == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	i = C - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[60]))
	if F != 0 {
		goto i
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto j
	}
	if e == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn2986(m, l0, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 11252440
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 11252440
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
d:
	m.StepsLeft = b
	return o
m:
	if e != 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if J == 1 {
		p = n
		goto l
	}
	o = n
	goto d
j:
	if j == 34 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto o
	}
	k = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = k
	m.StepsLeft = b
	return l1 + 28
o:
	k = 2
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3098(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, u, d, v, w, x, y, z, A, B, C, e, f, D, E, g int32
	var F, p, h, i, j, q, r, s, k, t, l, G, H, I, J, K int32
	var L int32
	var N, O, P, Q, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch v - 4 {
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
	I = Fn3091(m, l0, l1, d, c)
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
	if base.F64_eq(n, o) != 0 {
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
	if D <= 57 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != F {
		goto b
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto m
	}
	l = r - s
f:
	if l == 0 {
		goto a
	}
	goto b
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto c
	}
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch w - 4 {
	case 0:
		goto p
	case 1:
	default:
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	n = N
	o = base.F64_convert_i32_s(z)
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
	n = base.F64_convert_i32_s(B)
	o = Q
	goto d
o:
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	P = *(*float64)(unsafe.Add(a, uint32(d)))
	n = O
	o = P
	goto d
q:
	m.StepsLeft = b - 1
	G = Fn4421(m, e, f)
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
j:
	E = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if E < 58 {
		goto q
	}
	goto k
m:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto l
	}
	l = h
	goto f
e:
	m.StepsLeft = b
	return 0
}
func Fn3099(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, z, A, B, C, D, E, e, f, F, G, g int32
	var H, p, h, i, j, q, r, s, k, t, l, I, J, K, L, u int32
	var N, O, P, v int32
	var Q, R, S, T, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x - 4 {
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
	I = Fn3091(m, l0, l1, d, c)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn2986(m, l0, u)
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
	K = Fn4421(m, e, f)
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
	if base.F64_eq(n, o) != 0 {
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
	if F <= 57 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != H {
		goto b
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto o
	}
	l = r - s
f:
	if l == 0 {
		goto a
	}
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto c
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Q
	o = base.F64_convert_i32_s(B)
	goto e
r:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != A {
		goto b
	}
	goto a
p:
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(D)
	o = T
	goto e
q:
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(d)))
	n = R
	o = S
	goto e
l:
	G = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if G < 58 {
		goto k
	}
	goto m
o:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto n
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3100(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, z, A, B, C, D, E, e, f, F, G, g int32
	var H, p, h, i, j, q, r, s, k, t, l, I, J, K, L, u int32
	var N, O, P, v int32
	var Q, R, S, T, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x - 4 {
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
	K = Fn3091(m, l0, l1, d, c)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn2986(m, l0, u)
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
	if base.F64_eq(n, o) != 0 {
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
	if F <= 57 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != H {
		goto b
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto n
	}
	l = r - s
f:
	if l == 0 {
		goto a
	}
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Q
	o = base.F64_convert_i32_s(B)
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
	n = base.F64_convert_i32_s(D)
	o = T
	goto e
p:
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(d)))
	n = R
	o = S
	goto e
r:
	m.StepsLeft = b - 1
	I = Fn4421(m, e, f)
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
k:
	G = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if G < 58 {
		goto r
	}
	goto l
n:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto m
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3104(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, d, w, x, y, z, A, B, C, D, e, f, E, F int32
	var g, G, p, h, i, j, q, r, s, k, t, l, H, I, J, K int32
	var L, N int32
	var O, P, Q, R, n, o float64
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch w - 4 {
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
	J = Fn3091(m, l0, l1, d, c)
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
	if base.F64_eq(n, o) != 0 {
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
	if E <= 57 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != G {
		goto b
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto m
	}
	l = r - s
f:
	if l == 0 {
		goto a
	}
	goto b
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch B - 4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto c
	}
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch x - 4 {
	case 0:
		goto p
	case 1:
	default:
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	n = O
	o = base.F64_convert_i32_s(A)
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
	n = base.F64_convert_i32_s(C)
	o = R
	goto d
o:
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	n = P
	o = Q
	goto d
q:
	m.StepsLeft = b - 1
	H = Fn4421(m, e, f)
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
j:
	F = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if F < 58 {
		goto q
	}
	goto k
m:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto l
	}
	l = h
	goto f
e:
	m.StepsLeft = b
	return 0
}
func Fn3105(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, d, y, z, A, B, C, D, E, F, e, f, G, H int32
	var g, I, p, h, i, j, q, r, s, k, t, l, J, K, L, N int32
	var u, O, P, Q, v int32
	var R, S, T, U, n, o float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch y - 4 {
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
	J = Fn3091(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn2986(m, l0, u)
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
	L = Fn4421(m, e, f)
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
	if base.F64_eq(n, o) != 0 {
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
	if G <= 57 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != I {
		goto b
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto o
	}
	l = r - s
f:
	if l == 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch D - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto c
	}
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch z - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	n = R
	o = base.F64_convert_i32_s(C)
	goto e
r:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if A != B {
		goto b
	}
	goto a
p:
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(E)
	o = U
	goto e
q:
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	n = S
	o = T
	goto e
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto k
	}
	goto m
o:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto n
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3106(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, d, y, z, A, B, C, D, E, F, e, f, G, H int32
	var g, I, p, h, i, j, q, r, s, k, t, l, J, K, L, N int32
	var u, O, P, Q, v int32
	var R, S, T, U, n, o float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch y - 4 {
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
	L = Fn3091(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn2986(m, l0, u)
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
	if base.F64_eq(n, o) != 0 {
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
	if G <= 57 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != I {
		goto b
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto n
	}
	l = r - s
f:
	if l == 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch D - 4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch z - 4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	n = R
	o = base.F64_convert_i32_s(C)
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
	n = base.F64_convert_i32_s(E)
	o = U
	goto e
p:
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	n = S
	o = T
	goto e
r:
	m.StepsLeft = b - 1
	J = Fn4421(m, e, f)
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
k:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto r
	}
	goto l
n:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto m
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, t, d, e, u, v, w, f, x, g, y, z, A int32
	var B, h, C, i, D, E, F, G, j, H, k, l, I, n, J, o int32
	var p, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto e
	}
	c = l2
f:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == 0 {
		goto g
	}
	d = l3
h:
	m.StepsLeft = b - 1
	e = Fn4392(m, c, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v&6 == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	g = x - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if A&6 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if B == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	i = C - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[60]))
	if F != 0 {
		goto i
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto j
	}
	if e != 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn2986(m, l0, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 11252440
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 11252440
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
d:
	m.StepsLeft = b
	return o
m:
	if e == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if J == 1 {
		p = n
		goto l
	}
	o = n
	goto d
j:
	if j == 34 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto o
	}
	k = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = k
	m.StepsLeft = b
	return l1 + 28
o:
	k = 3
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3115(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, u, d, v, w, x, y, z, A, B, C, e, f, D, E, g int32
	var F, p, h, i, j, q, r, s, k, t, l, G, H, I, J, K int32
	var L int32
	var N, O, P, Q, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch v - 4 {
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
	I = Fn3108(m, l0, l1, d, c)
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
	if base.F64_ne(n, o) != 0 {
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
	if D <= 57 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != F {
		goto a
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto m
	}
	l = r - s
f:
	if l != 0 {
		goto a
	}
	goto b
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto c
	}
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch w - 4 {
	case 0:
		goto p
	case 1:
	default:
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	n = N
	o = base.F64_convert_i32_s(z)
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
	n = base.F64_convert_i32_s(B)
	o = Q
	goto d
o:
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	P = *(*float64)(unsafe.Add(a, uint32(d)))
	n = O
	o = P
	goto d
q:
	m.StepsLeft = b - 1
	G = Fn4421(m, e, f)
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
j:
	E = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if E < 58 {
		goto q
	}
	goto k
m:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto l
	}
	l = h
	goto f
e:
	m.StepsLeft = b
	return 0
}
func Fn3116(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, z, A, B, C, D, E, e, f, F, G, g int32
	var H, p, h, i, j, q, r, s, k, t, l, I, J, K, L, u int32
	var N, O, P, v int32
	var Q, R, S, T, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x - 4 {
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
	I = Fn3108(m, l0, l1, d, c)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn2986(m, l0, u)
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
	K = Fn4421(m, e, f)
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
	if base.F64_ne(n, o) != 0 {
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
	if F <= 57 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != H {
		goto a
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto o
	}
	l = r - s
f:
	if l != 0 {
		goto a
	}
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto c
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Q
	o = base.F64_convert_i32_s(B)
	goto e
r:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == A {
		goto b
	}
	goto a
p:
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(D)
	o = T
	goto e
q:
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(d)))
	n = R
	o = S
	goto e
l:
	G = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if G < 58 {
		goto k
	}
	goto m
o:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto n
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3117(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, d, x, y, z, A, B, C, D, E, e, f, F, G, g int32
	var H, p, h, i, j, q, r, s, k, t, l, I, J, K, L, u int32
	var N, O, P, v int32
	var Q, R, S, T, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch x - 4 {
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
	K = Fn3108(m, l0, l1, d, c)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn2986(m, l0, u)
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
	if base.F64_ne(n, o) != 0 {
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
	if F <= 57 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != H {
		goto a
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto n
	}
	l = r - s
f:
	if l != 0 {
		goto a
	}
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Q
	o = base.F64_convert_i32_s(B)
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
	n = base.F64_convert_i32_s(D)
	o = T
	goto e
p:
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(d)))
	n = R
	o = S
	goto e
r:
	m.StepsLeft = b - 1
	I = Fn4421(m, e, f)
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
k:
	G = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if G < 58 {
		goto r
	}
	goto l
n:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto m
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3121(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, d, w, x, y, z, A, B, C, D, e, f, E, F int32
	var g, G, p, h, i, j, q, r, s, k, t, l, H, I, J, K int32
	var L, N int32
	var O, P, Q, R, n, o float64
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch w - 4 {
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
	J = Fn3108(m, l0, l1, d, c)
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
	if base.F64_ne(n, o) != 0 {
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
	if E <= 57 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != G {
		goto a
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto m
	}
	l = r - s
f:
	if l != 0 {
		goto a
	}
	goto b
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch B - 4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto c
	}
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch x - 4 {
	case 0:
		goto p
	case 1:
	default:
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	n = O
	o = base.F64_convert_i32_s(A)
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
	n = base.F64_convert_i32_s(C)
	o = R
	goto d
o:
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	Q = *(*float64)(unsafe.Add(a, uint32(d)))
	n = P
	o = Q
	goto d
q:
	m.StepsLeft = b - 1
	H = Fn4421(m, e, f)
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
j:
	F = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if F < 58 {
		goto q
	}
	goto k
m:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto l
	}
	l = h
	goto f
e:
	m.StepsLeft = b
	return 0
}
func Fn3122(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, d, y, z, A, B, C, D, E, F, e, f, G, H int32
	var g, I, p, h, i, j, q, r, s, k, t, l, J, K, L, N int32
	var u, O, P, Q, v int32
	var R, S, T, U, n, o float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch y - 4 {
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
	J = Fn3108(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn2986(m, l0, u)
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
	L = Fn4421(m, e, f)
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
	if base.F64_ne(n, o) != 0 {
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
	if G <= 57 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != I {
		goto a
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto o
	}
	l = r - s
f:
	if l != 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch D - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto c
	}
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch z - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	n = R
	o = base.F64_convert_i32_s(C)
	goto e
r:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == B {
		goto b
	}
	goto a
p:
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(E)
	o = U
	goto e
q:
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	n = S
	o = T
	goto e
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto k
	}
	goto m
o:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto n
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3123(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, d, y, z, A, B, C, D, E, F, e, f, G, H int32
	var g, I, p, h, i, j, q, r, s, k, t, l, J, K, L, N int32
	var u, O, P, Q, v int32
	var R, S, T, U, n, o float64
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch y - 4 {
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
	L = Fn3108(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn2986(m, l0, u)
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
	if base.F64_ne(n, o) != 0 {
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
	if G <= 57 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != I {
		goto a
	}
	p = 16
	h = 0
	if g == h {
		l = h
		goto f
	}
	i = e + p
	j = f + p
	q = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == s {
		goto n
	}
	l = r - s
f:
	if l != 0 {
		goto a
	}
	goto b
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch D - 4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch z - 4 {
	case 0:
		goto q
	case 1:
	default:
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	n = R
	o = base.F64_convert_i32_s(C)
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
	n = base.F64_convert_i32_s(E)
	o = U
	goto e
p:
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(d)))
	n = S
	o = T
	goto e
r:
	m.StepsLeft = b - 1
	J = Fn4421(m, e, f)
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
k:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
		goto r
	}
	goto l
n:
	k = 1
	t = q - k
	if t != 0 {
		i = i + k
		j = j + k
		q = t
		goto m
	}
	l = h
	goto f
d:
	m.StepsLeft = b
	return 0
}
func Fn3125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, t, d, e, u, v, w, f, x, g, y, z, A int32
	var B, h, C, i, D, E, F, G, j, H, k, l, I, n, J, o int32
	var p, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto e
	}
	c = l2
f:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == 0 {
		goto g
	}
	d = l3
h:
	m.StepsLeft = b - 1
	e = Fn4392(m, c, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v&6 == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	g = x - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if A&6 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if B == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	i = C - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[60]))
	if F != 0 {
		goto i
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto j
	}
	if e < 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn2986(m, l0, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 11252440
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 11252440
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
d:
	m.StepsLeft = b
	return o
m:
	if 0 <= e {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if J == 1 {
		p = n
		goto l
	}
	o = n
	goto d
j:
	if j == 34 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e < 0 {
		goto o
	}
	k = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = k
	m.StepsLeft = b
	return l1 + 28
o:
	k = 3
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, s, t, d, e, u, v, w, f, x, g, y, z, A int32
	var B, h, C, i, D, E, F, G, j, H, k, l, I, n, J, o int32
	var p, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto e
	}
	c = l2
f:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s == 0 {
		goto g
	}
	d = l3
h:
	m.StepsLeft = b - 1
	e = Fn4392(m, c, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v&6 == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if w == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	g = x - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4336(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if A&6 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if B == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	i = C - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[60]))
	if F != 0 {
		goto i
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto j
	}
	if e <= 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn2986(m, l0, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 11252440
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 11252440
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
d:
	m.StepsLeft = b
	return o
m:
	if 0 < e {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if J == 1 {
		p = n
		goto l
	}
	o = n
	goto d
j:
	if j == 34 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e <= 0 {
		goto o
	}
	k = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = k
	m.StepsLeft = b
	return l1 + 28
o:
	k = 3
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3155(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, t, d, h, u, e, v, w, i, x, y, z, A, B, p, C int32
	var j, D, c, k, E, q, F, g, l, G, H, n, r, I, f, J int32
	var s, K, L, N, O int32
	o = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == o {
		c = e
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w == 10 {
		goto e
	}
	j = e
f:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	c = j
b:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if q&65280 == 0 {
		g = c
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	g = c
c:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + H
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if r&65280 != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	s = J - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if L&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return O + 28
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if x != 0 {
		goto j
	}
	p = i + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if C == 0 {
		c = p
		goto b
	}
	j = p
	goto f
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.StepsLeft = b - 1
	A = Fn2966(m, e, h, 1, int32(uint32(z)>>31), d+12)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		g = A
		goto c
	}
d:
	m.StepsLeft = b
	return 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
	goto h
i:
	m.StepsLeft = b - 1
	Fn4336(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn3157(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, v, c, w, x, g, d, y, z, i, A, B, C, j, D, E int32
	var F, G, p, H, k, I, f, q, r, s, h, l, t, J, n, K int32
	var e, L, u, N, O, P, Q int32
	o = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	g = l0 + x
	d = l0 + w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if y == o {
		f = d
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z == 10 {
		goto d
	}
	k = d
e:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	f = k
b:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	h = q
	l = s
	t = r
f:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + J
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	if l&65280 != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	u = L - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if O&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Q + 28
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if A != 0 {
		goto j
	}
	p = i + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if H == 0 {
		f = p
		goto b
	}
	k = p
	goto e
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	j = Fn2966(m, d, g, 2, int32(uint32(C)>>31), c+12)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(j)+4))
		F = *(*int32)(unsafe.Add(a, uint32(j)+8))
		G = *(*int32)(unsafe.Add(a, uint32(j)))
		h = G
		l = F
		t = E
		goto f
	}
c:
	m.StepsLeft = b
	return 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
	goto h
i:
	m.StepsLeft = b - 1
	Fn4336(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3218(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, y, f, z, A, g, B, C, D, c, k, E, F, d, G int32
	var H, I, l, J, K, n, o, p, q, L, h, r, N, e, O, s int32
	var t, u, P, i, Q, v, R, w, S, T, U int32
	var V int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	g = Fn4358(m, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g != 0 {
		c = g
		k = g
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C&6 == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = 0
	u = D
h:
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = t
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if Q == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	w = R - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return U + 56
c:
	E = *(*int32)(unsafe.Add(a, uint32(j)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	m.StepsLeft = b - 1
	d = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, k, x, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	l = I - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	n = 0
	if base.B2i32(K == n)|base.B2i32(d == n) != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o&65280 == 0 {
		e = d
		goto f
	}
	if o&255 == 10 {
		goto i
	}
	h = d
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	e = h
f:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+s))) = V
	t = O
	u = s
	goto h
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	k = A
	goto c
a:
	m.StepsLeft = b
	return 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = p + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if L == 0 {
		e = q
		goto f
	}
	h = q
	goto j
}
func Fn3222(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, y, j, k, l, z, A, f, n, B, g, C, D, E, c, o int32
	var F, G, d, H, I, J, p, K, L, q, r, s, t, N, h, u int32
	var O, e, P, v, w, x, Q int32
	var R int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + j
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if l != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2963(m, j, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	f = 11252440
	n = A
g:
	if n&255 == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn4358(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g != 0 {
		c = g
		o = g
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D&6 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = E
	x = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = x
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q + 56
c:
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	m.StepsLeft = b - 1
	d = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, o, y, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	q = 0
	if base.B2i32(L == q)|base.B2i32(d == q) != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r&65280 == 0 {
		e = d
		goto e
	}
	if r&255 == 10 {
		goto j
	}
	h = d
k:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
	e = h
e:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+v))) = R
	w = v
	x = P
	goto i
f:
	f = k
	n = l
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	o = B
	goto c
j:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = s + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if N == 0 {
		e = t
		goto e
	}
	h = t
	goto k
}
func Fn3244(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, l, x, e, n, o, y, f, p, g, q, z, A, c, B, C int32
	var D, E, d, F, h, G, H, i, r, I, J, j, K, s, L, t int32
	var N, O, P, k, Q, u, R, v, S, T, U int32
	_ = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = w + l0
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + x
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n == 12 {
		goto f
	}
	f = e
	p = n
g:
	if p != 10 {
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	q = g + 8
	z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if z == 0 {
		c = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn3243(m, g, l, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = q
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if F == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + H
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if r&65280 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if K == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	t = L - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Q == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	v = R - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return U + 28
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[125])))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, c, c, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = c
	goto h
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	f = o
	p = y
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, d, f, T, U, e, r, s, V, l, D, k, W, t, u, E int32
	var F, g, n, X, Y, G, h, Z, aa, ab, ac, ad, c, H, ae, af int32
	var v, w, ag, I, x, J, o, p, ah, K, ai, aj, L, y, N, z int32
	var A, ak, al, i, am, an, ao, O, ap, P, aq, Q, R, q, ar, as int32
	var B, at, C, au, av, j int32
	_ = ae
	S = m.G0
	d = S - 16
	m.G0 = d
	f = l1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch T - 4 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	case 6:
		goto o
	}
	m.StepsLeft = b - 1
	aa = Fn2959(m, l0, f, d, l2)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	switch aa - 4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	j = 0
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if am&4 != 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = P + (aq|i)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == -1 {
		goto t
	}
	q = R + P
	ar = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if i == ar {
		goto u
	}
g:
	Q = q + 12
	goto s
c:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H == 0 {
		goto v
	}
	v = H
w:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(w+(ag|v)<<2)))
	if I == -1 {
		goto h
	}
	x = I + w
	J = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if J == c {
		z = x
		goto i
	}
	o = x
	p = J
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if base.B2i32(p == 0)|base.B2i32(ah != v) != 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K != ai {
		goto j
	}
	m.StepsLeft = b - 1
	aj = Fn6131(m, p+16, c+16, K)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		z = o
		goto i
	}
j:
	L = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if L == -1 {
		goto h
	}
	y = L + w
	N = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if N != c {
		o = y
		p = N
		goto x
	}
	z = y
i:
	A = z
y:
	if A != 0 {
		j = A
		goto b
	}
	m.StepsLeft = b - 1
	ak = Fn2948(m, l0, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	j = ak
	goto b
o:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	f = Z + 8
	goto l
n:
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	r = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < r {
		c = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r <= 47 {
		goto z
	}
A:
	l = e + 16
	D = d + 12
	k = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	t = base.B2i32(W == 45)
	u = int32(*(*int8)(unsafe.Add(a, uint32(l+t))))
	if base.B2i32(u == 48)&base.B2i32(2 <= uint32(s)) != 0 {
		h = k
		goto a
	}
	E = s - t
	F = 10
	if base.B2i32(F < E)|base.B2i32(E == F)&base.B2i32(51 <= u) != 0 {
		h = k
		goto a
	}
	g = u - 48
	n = t + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	if s == n {
		goto C
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	G = (Y - 48) & 255
	if 9 < uint32(G) {
		h = k
		goto a
	}
	g = g*10 + G
	n = n + 1
	goto B
m:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	goto e
z:
	if r != 45 {
		c = e
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((V-58)&255) < 246 {
		c = e
		goto c
	}
	goto A
D:
	if h != 0 {
		goto e
	}
	c = e
	goto c
a:
	goto D
C:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if X == 45 {
		goto E
	}
	if g < 0 {
		h = k
		goto a
	}
F:
	h = 1
	goto a
E:
	if g-1 < 0 {
		h = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0 - g
	goto F
p:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	goto e
q:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	c = ac
	goto c
d:
	m.StepsLeft = b
	return 0
v:
	m.StepsLeft = b - 1
	ae = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = af
	goto w
h:
	A = 0
	goto y
f:
	m.StepsLeft = b - 1
	au = Fn2946(m, l0, C)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	j = au
	goto b
r:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(an) <= uint32(i) {
		C = i
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = ao + i<<4
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if ap == 0 {
		C = i
		goto f
	}
	j = O
	goto b
G:
	if B != 0 {
		j = B
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = at
	goto f
k:
	goto G
t:
	B = 0
	goto k
u:
	as = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if as == 0 {
		B = q
		goto k
	}
	goto g
	goto g
}
func Fn3263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, d, o, p, q, g, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, e, h, G, f, H, I, J int32
	var K, i, L, N, O int32
	_ = C
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	m.StepsLeft = b - 1
	d = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	if p != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[125])))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, d, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto f
	}
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+27)))
	if E == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	e = l5 + F
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if h&65280 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
c:
	if c+16 == d {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn4337(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = K - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if i == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = q - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if g == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4321(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+27)))
	if u == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(l5+v)+8)) = 0
	goto b
k:
	m.StepsLeft = b - 1
	Fn2636(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn4337(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn2636(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3276(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, w, d, x, f, y, z, k, A, l, B, n, C, e, D, g int32
	var E, F, h, o, G, c, H, p, I, q, J, r, K, s, t, L int32
	var N, i, O, u, P, v, Q, R, S int32
	j = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if y == j {
		goto e
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if A != 12 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn3275(m, n, f, d+12)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = n
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + F
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if o&65280 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q == 26 {
		goto j
	}
	s = c
	t = q
k:
	if t&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if O == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	v = P - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return S + 28
e:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
	goto f
g:
	l = 0
	m.StepsLeft = b - 1
	Fn4551(m, l, 8409196, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		e = 11252440
		goto h
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn4336(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if J&2 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = r
	t = K
	goto k
}
func Fn3325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, j, q, r, e, s, k, l, t, u, v, d, w, x, y int32
	var z, n, c, A, g, B, C, h, o, D int32
	var p float64
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i != 4 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if s&1 == 0 {
		goto g
	}
	l = e - 1
	if l < e {
		n = l
		goto c
	}
	p = float64(-2.147483649e+09)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	if l1 == 0 {
		c = l0
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if t&32 != 0 {
		c = l0
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn4084(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	c = l0
a:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if A == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	h = l3 + C
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if o&65280 == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
d:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	c = l0
	goto a
e:
	if l1 != 0 {
		goto i
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if x&1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4411(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = d
	goto a
f:
	if i != 10 {
		d = l0
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = f + 8
	q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if q == 0 {
		d = j
		goto e
	}
	m.StepsLeft = b - 1
	Fn4083(m, f, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = j
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	k = e + 1
	if e <= k {
		n = k
		goto c
	}
	p = float64(2.147483648e+09)
	goto h
i:
	m.StepsLeft = b - 1
	Fn4085(m, l1, d, 0, l2, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = d
	goto a
j:
	m.StepsLeft = b - 1
	Fn4409(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = d
	goto a
}
func Fn3329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, o, c, p, q, j, k, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, d, E, F, G, l, H, I, e int32
	var f, J, n float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == 3 {
		goto e
	}
	if uint32(h) <= 3 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch p - 3 {
	case 0:
		goto a
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = D
o:
	E = *(*int32)(unsafe.Add(a, _consts[60]))
	if E != 0 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if G != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	H = Fn2986(m, l0, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	e = H
c:
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b
	return l1 + 28
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if o == 1 {
		l = i
		goto q
	}
	e = i
	goto c
a:
	d = l1 + 28
	goto o
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C != 0 {
		goto a
	}
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if B == 0 {
		goto b
	}
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	c = z + 8
	goto g
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y != 0 {
		goto a
	}
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if u == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4376(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if v != 0 {
		goto a
	}
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if r != 48 {
		goto a
	}
	goto b
i:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(f, f) != 0 {
		goto r
	}
	n = f
s:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		J = *(*float64)(unsafe.Add(a, uint32(c)))
		n = J
		goto s
	}
d:
	m.StepsLeft = b
	return 0
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F
}
func Fn3332(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, o, c, p, q, j, k, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, d, E, F, G, l, H, I, e int32
	var f, J, n float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == 3 {
		goto e
	}
	if uint32(h) <= 3 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch p - 3 {
	case 0:
		goto a
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	default:
	}
b:
	d = l1 + 28
o:
	E = *(*int32)(unsafe.Add(a, _consts[60]))
	if E != 0 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if G != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	H = Fn2986(m, l0, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	e = H
c:
	m.StepsLeft = b
	return e
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if o == 1 {
		l = i
		goto q
	}
	e = i
	goto c
f:
	m.StepsLeft = b
	return l1 + 28
a:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = D
	goto o
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C != 0 {
		goto a
	}
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if B == 0 {
		goto b
	}
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	c = z + 8
	goto g
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y != 0 {
		goto a
	}
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if u == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4376(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if v != 0 {
		goto a
	}
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if r != 48 {
		goto a
	}
	goto b
i:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(f, f) != 0 {
		goto r
	}
	n = f
s:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		J = *(*float64)(unsafe.Add(a, uint32(c)))
		n = J
		goto s
	}
d:
	m.StepsLeft = b
	return 0
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F
}
func Fn3348(m *base.Module, l0 int32, l1 int32) int32 {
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
	if int32(uint32(q)>>(uint(i)%32))&3 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B == 10 {
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	d = l1
a:
	m.StepsLeft = c
	return d + 28
c:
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
	g = Fn4588(m)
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
	Fn4545(m, 8, 8494179, j)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = A
		goto a
	}
b:
	m.StepsLeft = c
	return 0
d:
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	k = D - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	if k == 0 {
		goto e
	}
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
e:
	m.StepsLeft = c - 1
	Fn4605(m, f)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = l1
	goto a
}
func Fn3371(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, g, v, o, h, w, x, y, i, e, j, k, p, z, A, B int32
	var d, C, q, r, f, l, n, D, c, s, E, F, G, t, H, I int32
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(g+v<<2))) = h
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if w != 0 {
		goto c
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = y + 1
	e = 0
	j = g
	k = 512
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	d = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	r = l0 + B
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k | 22
	f = d + 16
	l = q
	n = g
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l) <= uint32(D) {
		goto h
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(I)
	m.StepsLeft = b
	return l1 + 28
c:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x + 1
	goto d
f:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	A = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = i - 1
	e = z + e
	j = j + 4
	k = k & A & 512
	goto e
a:
	m.StepsLeft = b
	return 0
h:
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != 0 {
		goto i
	}
j:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	t = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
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
	f = E + f
	l = l + 1
	n = n + 4
	goto g
i:
	base.MemoryCopy(m, f, c+16, s)
	goto j
}
func Fn3400(m *base.Module, l0 int32, l1 int32) int32 {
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
	if int32(uint32(u)>>(uint(v<<1+6)%32))&3 != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
		goto f
	}
	if g&65280 == 0 {
		f = b
		goto a
	}
	if g&255 == 10 {
		goto g
	}
	h = b
h:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	f = h
a:
	G = *(*int64)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(e))) = G
	i = l1
b:
	m.StepsLeft = c
	return i + 28
c:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	i = l1
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	q = E
	goto c
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k == 10 {
		goto i
	}
	if k == 0 {
		goto j
	}
k:
	m.StepsLeft = c - 1
	d = Fn4588(m)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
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
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto k
d:
	m.StepsLeft = c
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c - 1
	Fn2957(m, l0)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = l + 8
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if A == 0 {
		f = n
		goto a
	}
	h = n
	goto h
}
func Fn3401(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, v, w, x, y, f, z, A, g, B, j, C, k, D, E int32
	var F, G, h, l, n, H, c, o, p, I, J, d, K, L, q, N int32
	var i, O, r, P, s, Q, R, t int32
	var S int64
	u = m.G0
	e = u - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	f = Fn2982(m, l0+4, w, e+12, x+y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + G
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if l == 12 {
		goto e
	}
	c = h
	o = l
f:
	if o&255 == 10 {
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	S = *(*int64)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	q = d
h:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if O == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	s = P - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	t = l1 + 28
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return t
a:
	m.StepsLeft = b
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if B == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	k = C - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = F
	goto i
e:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	c = n
	o = H
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	q = J
	goto h
}
func Fn3408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, Z, aa, B, C, D, e, n, E, ab, F, o, G, h, i, ac int32
	var H, ad, ae, I, p, J, q, r, K, f, s, L, af, N, t, O int32
	var j, k, ag, P, ah, ai, Q, u, R, v, w, aj, ak, S, g, al int32
	var x, am, an, T, ao, ap, aq, d, l, ar, U, as, at, V, W, X int32
	var y, au, z, av, aw, c, Y, ax int32
	A = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = *(*int32)(unsafe.Add(a, uint32(Z+aa)))
	if B == A {
		goto j
	}
	d = B
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+44))
	U = l + ar + 3
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if as != 1 {
		goto l
	}
	X = U
m:
	y = X << 4
	au = *(*int32)(unsafe.Add(a, _consts[126]))
	z = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(au-z) < uint32(y) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = z + y
	c = z
	Y = A
o:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.StepsLeft = b
	return l1 + 28
j:
	C = *(*int32)(unsafe.Add(a, _consts[128]))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(D)+16))
	n = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(C)+12))
	F = *(*int32)(unsafe.Add(a, uint32(n+(E|ab)<<2)))
	if F == -1 {
		goto b
	}
	o = F + n
	G = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if G == e {
		q = o
		goto c
	}
	h = o
	i = G
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ac != E) != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H != ad {
		goto d
	}
	m.StepsLeft = b - 1
	ae = Fn6131(m, i+16, e+16, H)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		q = h
		goto c
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if I == -1 {
		goto b
	}
	p = I + n
	J = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if J != e {
		h = p
		i = J
		goto p
	}
	q = p
c:
	r = q
q:
	if r != 0 {
		S = r
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[128]))
	f = *(*int32)(unsafe.Add(a, uint32(D)+32))
	s = *(*int32)(unsafe.Add(a, uint32(K)+16))
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = *(*int32)(unsafe.Add(a, uint32(s+(L|af)<<2)))
	if N == -1 {
		goto f
	}
	t = N + s
	O = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if O == f {
		v = t
		goto g
	}
	j = t
	k = O
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(ag != L) != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P != ah {
		goto h
	}
	m.StepsLeft = b - 1
	ai = Fn6131(m, k+16, f+16, P)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		v = j
		goto g
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Q == -1 {
		goto f
	}
	u = Q + s
	R = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if R != f {
		j = u
		k = R
		goto r
	}
	v = u
g:
	w = v
s:
	if w != 0 {
		S = w
		goto e
	}
	m.StepsLeft = b - 1
	aj = Fn3377(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b
	return aj
e:
	g = *(*int32)(unsafe.Add(a, uint32(S)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if al != 2 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if x&1 != 0 {
		goto t
	}
	T = x
u:
	if T != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn2975(m, g)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(ap+aq))) = g
	d = g
	goto k
b:
	r = 0
	goto q
f:
	w = 0
	goto s
a:
	m.StepsLeft = b
	return 0
t:
	am = *(*int32)(unsafe.Add(a, _consts[129]))
	an = *(*int32)(unsafe.Add(a, uint32(am+x)))
	T = an
	goto u
l:
	at = *(*int32)(unsafe.Add(a, uint32(d)+56))
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(V) < uint32(l) {
		goto v
	}
	W = l
w:
	X = at + U - W
	goto m
v:
	W = V
	goto w
n:
	m.StepsLeft = b - 1
	av = Fn2920(m, y)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = av
	Y = 262144
	goto o
}
func Fn3461(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, d, j, k, y, e, l, n, z, o, f, A, B, g, C int32
	var c, p, q, D, E, F, G, H, r, I, J, h, K, s, L, t int32
	var N, O, P, i, Q, u, R, v, S, T, U int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + x
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 12 {
		goto f
	}
	e = d
	l = j
g:
	switch l&255 - 8 {
	case 0:
		o = e
		goto c
	default:
	case 2:
		goto h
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
	t = L - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4336(m, N)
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
	v = R - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, S)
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
	f = l0 + w
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if A == 6 {
		goto i
	}
	m.StepsLeft = b - 1
	g = Fn4358(m, f)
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
j:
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
	r = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if z != 8 {
		goto a
	}
	o = n + 8
	goto c
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	e = k
	l = y
	goto g
i:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	p = B
	goto j
b:
	m.StepsLeft = b
	return 0
}
func Fn3718(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = j - 1
	f = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(l) <= uint32(k) {
		goto e
	}
	n = k
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+n<<4)+11)))
	if w&2 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2952(m, f, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if y != 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	e = Fn4588(m)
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
	r = G - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4336(m, H)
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
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if u&64 == 0 {
		goto b
	}
	n = l
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
	goto h
}
func Fn3719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, g, u, v, c, j, w, d, k, l, f, n, x, o, y, z int32
	var A, B, p, C, e, D, E, h, F, q, G, H, i, I, r, J int32
	var s, K, L, N int32
	var O int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if u == 10 {
		goto e
	}
	c = g
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = j + w
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = k - 1
	f = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(n) <= uint32(l) {
		goto g
	}
	o = l
h:
	y = *(*int32)(unsafe.Add(a, uint32(f)+28))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+o<<4)+11)))
	if z&2 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2952(m, f, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if B != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	e = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	O = *(*int64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if I == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	s = J - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N + 28
e:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	c = v + 8
	goto f
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if q&65280 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	goto c
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if x&64 == 0 {
		goto b
	}
	o = n
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	goto j
}
func Fn3720(m *base.Module, l0 int32, l1 int32) int32 {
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
	if j != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2963(m, i, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 11252440
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = k + u
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l - 1
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(o) <= uint32(n) {
		goto f
	}
	p = n
g:
	w = *(*int32)(unsafe.Add(a, uint32(f)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+p<<4)+11)))
	if x&2 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2952(m, f, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if z != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	e = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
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
	if j != 10 {
		c = g
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	c = s + 8
	goto b
a:
	m.StepsLeft = b
	return 0
c:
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
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if v&64 == 0 {
		goto c
	}
	p = o
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
	goto i
}
func Fn3721(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, d, u, v, w, x, i, y, z, A, B, C, j, k, D int32
	var E, f, F, l, G, n, H, I, J, K, L, o, N, O, P, p int32
	var q, Q, r, g, R, S, T, U, s, e, V, W, X, h int32
	t = m.G0
	c = t - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u == 6 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 0 <= z {
		goto g
	}
h:
	P = *(*int32)(unsafe.Add(a, _consts[60]))
	if P == 0 {
		goto i
	}
j:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = X + 28
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	h = l1 + 28
	goto d
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A == 1 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	if l&65280 != 0 {
		goto l
	}
m:
	n = c + 8
	m.StepsLeft = b - 1
	H = Fn2828(m, n, c+28, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
k:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8504084, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	k = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	D = *(*int32)(unsafe.Add(a, _consts[60]))
	if D == k {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = E
	goto d
a:
	m.StepsLeft = b
	return 0
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	goto m
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + L
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	m.StepsLeft = b - 1
	Fn4337(m, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
i:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p == 10 {
		goto o
	}
	r = d
	g = p
p:
	switch g {
	case 0:
		s = 8464064
		goto e
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	U = Fn2802(m, g)
	a = m.M
	b = m.StepsLeft
	e = U
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4553(m, 8458756, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto j
o:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	r = q + 8
	g = Q
	goto p
e:
	e = s
	goto b
r:
	s = 8477836
	goto e
q:
	e = 8481809
	goto b
s:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	e = T + 16
	goto b
}
func Fn3750(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, d, L, N, O, p, q, e, P, j, h, f, Q, R, r, S int32
	var T, s, k, t, U, u, g, v, w, x, y, z, A, B, C, D int32
	var V, W, E, l, F, G, n, X, Y, H, Z, o, aa, i, ab, ac int32
	var I, ad, J, ae, K, af, ag int32
	var ah int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N != 0 {
		goto d
	}
	p = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	q = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(P) < uint32(e) {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if W&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q + e*28
b:
	E = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if uint32(e) < uint32(E) {
		goto g
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 != 0 {
		goto i
	}
	H = n
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, _consts[120])) = b
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if aa&260 != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if i == 0 {
		goto a
	}
	if i&1 != 0 {
		goto k
	}
	I = i
l:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ad == 1 {
		goto m
	}
	J = 11164416
n:
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	K = I + ae<<2
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af == 3 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn284(m, b, K)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto o
	}
a:
	m.StepsLeft = c
	return Z | 1
d:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + O
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if Q&1 == 0 {
		goto p
	}
q:
	r = j << 4
	S = *(*int32)(unsafe.Add(a, uint32(h)+44))
	T = *(*int32)(unsafe.Add(a, uint32(h)+56))
	s = S + T
	if f == s {
		goto r
	}
	g = b + r
	v = 0
	w = f - j
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = g + (s-f)<<4
	y = 40
	z = g + y
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(x+y))) = A
	B = 32
	ah = *(*int64)(unsafe.Add(a, uint32(g+B)))
	*(*int64)(unsafe.Add(a, uint32(x+B))) = ah
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	C = v | A
	D = w + 1
	if D != 0 {
		g = g - 16
		v = C
		w = D
		goto s
	}
	if C&65280 == 0 {
		goto c
	}
t:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V | 524288
c:
	goto b
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R + f*28
	goto q
r:
	k = b + r + 41
	t = f - j
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if U != 0 {
		goto t
	}
	u = t + 1
	if u != 0 {
		k = k - 16
		t = u
		goto u
	}
	goto c
g:
	l = e<<4 + b + 56
	F = e - E
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	G = F + 1
	if G != 0 {
		l = l + 16
		F = G
		goto v
	}
	goto h
i:
	X = *(*int32)(unsafe.Add(a, _consts[129]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+n)))
	H = Y
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, _consts[129]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+i)))
	I = ac
	goto l
m:
	J = 11164420
	goto n
o:
	m.StepsLeft = c
	return 0
}
func Fn3777(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, F, G, H, n, o, I, J, i, K, L, N, c, O, f int32
	var P, p, q, j, k, r, s, Q, R, t, g, u, h, v, S, d int32
	var T, l, U, w, V, x, W, X, Y, Z, y, aa, z, A, ab, B int32
	var ac, C, D, ad, ae int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + E
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch F - 8 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
i:
	d = 0
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if U == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(w)))
	x = V - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[60]))
	if Y != 0 {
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
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if ab != 1 {
		C = A
		goto e
	}
	D = A
m:
	m.StepsLeft = b - 1
	ad = Fn2986(m, l0, D)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b
	return ad
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	e = S + 8
	goto f
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(G+H)))
	if n == 0 {
		goto n
	}
	c = n
o:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if c == f {
		d = 1
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if P&1 != 0 {
		goto p
	}
	t = f
q:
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
		goto q
	}
	h = u
b:
	v = h
r:
	d = v
	goto c
n:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	i = Fn4115(m, I, J, 128)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(L+N))) = i
	c = i
	goto o
a:
	m.StepsLeft = b
	return 0
p:
	p = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if p == 0 {
		goto s
	}
	q = p + 1
	j = 0
t:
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
	Q = *(*int32)(unsafe.Add(a, uint32(f)+284))
	R = *(*int32)(unsafe.Add(a, uint32(Q+j)))
	if R != c {
		q = k
		j = j + 4
		goto t
	}
	h = s
	goto b
s:
	v = 0
	goto r
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Z
e:
	m.StepsLeft = b
	return C
u:
	if d == 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if ac == 1 {
		D = B
		goto m
	}
	C = B
	goto e
k:
	if y == 34 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto w
	}
	z = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = z
	m.StepsLeft = b
	return l1 + 28
w:
	z = 3
	goto x
l:
	m.StepsLeft = b
	return l1 + 56
v:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3778(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, D, E, c, F, f, G, o, p, j, k, q, r, H, I int32
	var s, g, t, h, u, J, K, d, l, n, L, v, N, w, O, P int32
	var Q, R, x, S, y, z, T, A, U, B, C, V, W int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + i
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch D - 8 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
i:
	d = 0
	l = i
b:
	n = l0 + l
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if L == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = N - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4336(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
c:
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	if Q != 0 {
		goto j
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x != 18 {
		goto k
	}
	if d != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if T != 1 {
		B = z
		goto e
	}
	C = z
m:
	m.StepsLeft = b - 1
	V = Fn2986(m, l0, C)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	m.StepsLeft = b
	return V
h:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	e = K + 8
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	if c == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if c == f {
		goto n
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if G&1 != 0 {
		goto o
	}
	s = f
p:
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
		goto p
	}
	h = t
a:
	u = h
q:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = u
	l = J
	goto b
n:
	d = 1
	l = i
	goto b
o:
	o = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if o == 0 {
		goto r
	}
	p = o + 1
	j = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = p - 1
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
		goto s
	}
	h = r
	goto a
r:
	u = 0
	goto q
d:
	m.StepsLeft = b
	return 0
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R
e:
	m.StepsLeft = b
	return B
t:
	if d == 0 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if U == 1 {
		C = A
		goto m
	}
	B = A
	goto e
k:
	if x == 34 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto v
	}
	y = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = y
	m.StepsLeft = b
	return l1 + 28
v:
	y = 3
	goto w
l:
	m.StepsLeft = b
	return l1 + 56
u:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3780(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, e, l, D, E, n, o, F, G, i, H, I, J, c, K, f int32
	var L, p, q, j, k, r, s, N, O, t, g, u, h, v, P, Q int32
	var d, R, S, w, T, x, y, U, z, V, A, B, W, X int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + C
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch l - 8 {
	case 0:
		goto g
	case 1:
		goto a
	case 2:
		goto h
	default:
	}
	if l != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
a:
	d = 0
d:
	R = *(*int32)(unsafe.Add(a, _consts[60]))
	if R != 0 {
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if w != 18 {
		goto j
	}
	if d != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if U != 1 {
		A = y
		goto e
	}
	B = y
l:
	m.StepsLeft = b - 1
	W = Fn2986(m, l0, B)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b
	return W
h:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	e = P + 8
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(D+E)))
	if n == 0 {
		goto m
	}
	c = n
n:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if c == f {
		d = 1
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if L&1 != 0 {
		goto o
	}
	t = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == c)
	if g == c {
		h = u
		goto c
	}
	if g != 0 {
		t = g
		goto p
	}
	h = u
c:
	v = h
q:
	d = v
	goto d
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	G = *(*int32)(unsafe.Add(a, uint32(o)+16))
	m.StepsLeft = b - 1
	i = Fn4115(m, F, G, 128)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if i == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(I+J))) = i
	c = i
	goto n
b:
	m.StepsLeft = b
	return 0
o:
	p = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if p == 0 {
		goto r
	}
	q = p + 1
	j = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = q - 1
	r = 0
	s = base.B2i32(k != r)
	if k == r {
		h = s
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+284))
	O = *(*int32)(unsafe.Add(a, uint32(N+j)))
	if O != c {
		q = k
		j = j + 4
		goto s
	}
	h = s
	goto c
r:
	v = 0
	goto q
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return S
e:
	m.StepsLeft = b
	return A
t:
	if d == 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if V == 1 {
		B = z
		goto l
	}
	A = z
	goto e
j:
	if w == 34 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto v
	}
	x = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = x
	m.StepsLeft = b
	return l1 + 28
v:
	x = 3
	goto w
k:
	m.StepsLeft = b
	return l1 + 56
u:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3800(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, v, w, f, x, c, h, i, y, j, z, A, B, C, D int32
	var E, k, F, d, G, g, H, l, I, n, J, K, L, N, o, O int32
	var p, q, P, r, Q, s, t, R, S int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v == 6 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn4358(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		d = 1
		goto f
	}
	c = f
	h = f
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = y & 1
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+40))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, h, j, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	k = E - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	d = base.B2i32(j == B)
f:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if H == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	L = *(*int32)(unsafe.Add(a, _consts[60]))
	if L != 0 {
		goto h
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if o != 18 {
		goto i
	}
	if d == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if P != 1 {
		s = q
		goto d
	}
	t = q
k:
	m.StepsLeft = b - 1
	R = Fn2986(m, l0, t)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b
	return R
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	h = w
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
d:
	m.StepsLeft = b
	return s
l:
	if d != 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if Q == 1 {
		t = r
		goto k
	}
	s = r
	goto d
i:
	if o == 34 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto n
	}
	p = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = p
	m.StepsLeft = b
	return l1 + 28
n:
	p = 2
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3801(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, v, w, e, j, x, f, y, c, k, l, z, n, A int32
	var B, C, D, E, F, o, G, d, H, I, p, J, q, r, K, s int32
	var L, t, u, N, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + g
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if i == 0 {
		goto d
	}
	e = h
	j = i
e:
	if j&255 == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	f = Fn4358(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		d = 1
		goto g
	}
	c = f
	k = f
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = z & 1
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, k, n, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	o = F - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	d = base.B2i32(C == n)
g:
	H = *(*int32)(unsafe.Add(a, _consts[60]))
	if H != 0 {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto j
	}
	if d == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if K != 1 {
		t = r
		goto c
	}
	u = r
l:
	m.StepsLeft = b - 1
	N = Fn2986(m, l0, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return N
d:
	m.StepsLeft = b - 1
	Fn2963(m, g, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
		e = 11252440
		j = w
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	k = x
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I
c:
	m.StepsLeft = b
	return t
m:
	if d != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if L == 1 {
		u = s
		goto l
	}
	t = s
	goto c
j:
	if p == 34 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto o
	}
	q = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = q
	m.StepsLeft = b
	return l1 + 28
o:
	q = 2
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3833(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, p, q, r, s, t, u, v, w, h, x, y, e, z, A int32
	var d, f, B, i, C, D, g, E, j, F, k, G, H, I, l, J int32
	var K, L, n int32
	var N int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if o&2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+56)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+72)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if u&16 != 0 {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + w
	N = *(*int64)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = N
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z == 10 {
		goto g
	}
	d = e
h:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	if i&65280 != 0 {
		goto i
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if E == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	k = F - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if I != 4 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+72))
	J = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if l <= J {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	p = Fn3828(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return p
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8494328, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	d = A + 8
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
	goto j
k:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + L
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	goto l
}
func Fn3835(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, r, s, t, u, v, w, x, y, h, z, i, j, k, A int32
	var B, e, l, C, d, f, D, g, E, F, n, o, G, H, I, p int32
	var J int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if q&2 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+56)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+72)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
	if w&16 != 0 {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + y
	J = *(*int64)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = J
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + i
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if k == 0 {
		goto f
	}
	e = j
	l = k
g:
	if l == 10 {
		goto h
	}
	d = e
i:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	if g&65280 != 0 {
		goto j
	}
	n = g
k:
	if n&255 != 4 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+72))
	G = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if o <= G {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = o
b:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b - 1
	r = Fn3828(m, l0, l1)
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
d:
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8494328, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	Fn2963(m, i, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	e = 11252440
	l = B
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	d = C + 8
	goto i
j:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	n = F
	goto k
l:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1
	goto m
}
func Fn3878(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, i, v, w, x, j, y, k, e, z, g, A, B, C int32
	var D, E, F, G, H, l, I, n, d, o, p, q, J, h, r, K int32
	var f, L, s, N, O int32
	var P int64
	_ = E
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = u & -4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if v != 1 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch w {
	case 0:
		goto f
	case 1:
		goto d
	default:
	}
a:
	m.StepsLeft = b - 1
	l = Fn2961(m, c+12, i, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if l != 0 {
		goto g
	}
	n = 11252440
h:
	d = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o&65280 == 0 {
		f = d
		goto e
	}
	if o&255 == 10 {
		goto i
	}
	h = d
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
	f = h
e:
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + L
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(s))) = P
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return O + 28
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = y + i
	e = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if e == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z != 0 {
		d = e
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(k+8)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if A&33554431 == 0 {
		d = e
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	E = Fn4173(m, D, c+12, c+8, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 16
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8453426, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = 11252440
	goto c
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = 1
	if uint32(j) < uint32(x&15-j) {
		goto a
	}
	goto d
b:
	m.StepsLeft = b
	return 0
g:
	n = l
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = p + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if J == 0 {
		f = q
		goto e
	}
	h = q
	goto j
}
func Fn3892(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, c, g, k, e, s, t, u, v, w, h, l, x, d, y int32
	var n, z, o, A, B, f, C, i, D, E, p, F, G, j, H, I int32
	var J, K int64
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + r
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k&1 != 0 {
		goto d
	}
	if g == 0 {
		goto e
	}
	h = c
	l = g
f:
	if l != 10 {
		d = h
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	d = x + 8
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if y == 0 {
		f = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
	f = d
a:
	C = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	i = *(*int32)(unsafe.Add(a, uint32(C)+116))
	if i&1 != 0 {
		goto g
	}
	p = i
h:
	F = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = F + G&-4
	m.StepsLeft = b - 1
	Fn4337(m, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(j))) = K
	m.StepsLeft = b
	return l1 + 28
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	f = c
	goto a
d:
	if g == 10 {
		goto j
	}
	if g == 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	e = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	J = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = J
	f = c
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto l
b:
	m.StepsLeft = b
	return 0
e:
	if k&2 != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2956(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[60]))
	if v != 0 {
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
	h = 11252440
	l = w
	goto f
g:
	D = *(*int32)(unsafe.Add(a, _consts[129]))
	E = *(*int32)(unsafe.Add(a, uint32(D+i)))
	p = E
	goto h
}
func Fn3906(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, e, S, T, U, f, V, u, W, X, Y, v, Z, w, x int32
	var y, j, k, z, aa, ab, A, ac, B, ad, d, C, ae, af, l, n int32
	var ag, D, o, E, g, h, ah, F, ai, aj, G, p, H, q, r, ak int32
	var I, al, s, am, an, ao, ap, aq, J, ar, as, K, L, at, N, t int32
	var au, av, aw, ax, O, i, P, ay, az, Q, aA, aB int32
	_ = ae
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch S - 7 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if K == 10 {
		goto l
	}
	N = e
	t = K
m:
	switch t {
	case 0:
		O = 8464064
		goto d
	default:
	case 2:
		goto n
	case 3:
		goto o
	case 8:
		goto p
	}
	m.StepsLeft = b - 1
	ax = Fn2802(m, t)
	a = m.M
	b = m.StepsLeft
	i = ax
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if as != 0 {
		goto q
	}
	P = 8402768
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b - 1
	Fn4553(m, 8457059, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + az
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 4
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 32
	m.StepsLeft = b
	return aB + 28
j:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+20))
	u = *(*int32)(unsafe.Add(a, uint32(V)+76))
	if u == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	W = m.T0[u].(func(*base.Module, int32, int32) int32)(m, f, c+28)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[60]))
	if Y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
i:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Z = *(*int32)(unsafe.Add(a, _consts[130]))
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(v)+268))
	if x == w {
		goto s
	}
	y = x + 1
	j = w
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = y - 1
	z = 0
	if k == z {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)+284))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+j)))
	if ab != Z {
		y = k
		j = j + 4
		goto t
	}
u:
	A = base.B2i32(k != z)
v:
	if A == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	B = ac + 40
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	d = *(*int32)(unsafe.Add(a, uint32(ad)+300))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C == 0 {
		goto w
	}
	l = C
x:
	n = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = *(*int32)(unsafe.Add(a, uint32(n+(ag|l)<<2)))
	if D == -1 {
		goto f
	}
	o = D + n
	E = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if E == d {
		q = o
		goto g
	}
	g = o
	h = E
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ah != l) != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F != ai {
		goto h
	}
	m.StepsLeft = b - 1
	aj = Fn6131(m, h+16, d+16, F)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		q = g
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if G == -1 {
		goto f
	}
	p = G + n
	H = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if H != d {
		g = p
		h = H
		goto y
	}
	q = p
g:
	r = q
z:
	if r != 0 {
		goto A
	}
	I = 0
B:
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = 0
	m.StepsLeft = b - 1
	Fn4111(m, I, f, al, c+8, s, s, s)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if an == 4 {
		goto C
	}
	m.StepsLeft = b - 1
	ap = Fn4350(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = ap
D:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	m.StepsLeft = b - 1
	Fn4337(m, c+8)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
s:
	A = 0
	goto v
w:
	m.StepsLeft = b - 1
	ae = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = af
	goto x
f:
	r = 0
	goto z
A:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	I = ak
	goto B
C:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = ao
	goto D
l:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	t = at
	goto m
d:
	i = O
	goto c
o:
	O = 8477836
	goto d
n:
	i = 8481809
	goto c
p:
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	i = aw + 16
	goto c
q:
	P = 8475133
	goto r
}
func Fn3937(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, y, e, f, g, k, l, z, h, n, A, B, C, D int32
	var c, i, j, E, o, F, p, G, H, I, J, q, K, r, s, L int32
	var t, N, u, v, O, P int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x == 10 {
		goto e
	}
	e = d
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + f
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k == 10 {
		goto g
	}
	h = k
	n = g
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A != h {
		goto i
	}
	if uint32(h) < 4 {
		goto j
	}
	m.StepsLeft = b - 1
	B = Fn4398(m, e, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = B
	i = D
b:
	j = l0 + i
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if E == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	p = F - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[60]))
	if I != 0 {
		goto k
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q != 18 {
		goto l
	}
	if c != 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if L != 1 {
		u = s
		goto d
	}
	v = s
n:
	m.StepsLeft = b - 1
	O = Fn2986(m, l0, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b
	return O
e:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	e = y + 8
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	h = z
	n = l + 8
	goto h
i:
	c = 0
	i = f
	goto b
j:
	c = 1
	i = f
	goto b
a:
	m.StepsLeft = b
	return 0
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J
d:
	m.StepsLeft = b
	return u
o:
	if c == 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if N == 1 {
		v = t
		goto n
	}
	u = t
	goto d
l:
	if q == 34 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto q
	}
	r = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = r
	m.StepsLeft = b
	return l1 + 28
q:
	r = 3
	goto r
m:
	m.StepsLeft = b
	return l1 + 56
p:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3952(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, j, d, e, f, r, s, g, k, t, u, c, v, w, x, h int32
	var y, l, z, n, A, B, C, D, E, F, G, H, I, i, J, o int32
	var K, p, L, N, O int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if e&6 != 0 {
		goto e
	}
	if e != 8 {
		goto f
	}
	g = l0 + d
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3447(m, d, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = 11252440
a:
	v = *(*int32)(unsafe.Add(a, _consts[60]))
	if v != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[131]))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(D+E<<2)))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32))(m, j, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if H&6 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if J == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	p = K - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O + 28
e:
	if e == 2 {
		goto i
	}
	f = l0 + d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if r != 10 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	c = s + 8
	goto a
i:
	c = l0 + d
	goto a
f:
	if e != 1 {
		c = 0
		goto a
	}
	c = d
	goto a
g:
	if k != 10 {
		c = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	c = t + 8
	goto a
b:
	m.StepsLeft = b
	return 0
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if w&6 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if y == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4336(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return C
}
func Fn4069(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, B, g, C, n, o, D, p, E, q, F, j, G, d, e, H int32
	var I, J, r, K, s, L, t, u, h, N, O, k, f, v, w, x int32
	var P, l, y, Q, i, R, z, S, T, U, V, W, A int32
	var X int64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch C - 7 {
	case 0:
		j = g
		goto c
	default:
		p = g
	case 3:
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 1 {
		goto j
	}
	q = 0
k:
	m.StepsLeft = b - 1
	Fn3486(m, p, c+q, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = W
l:
	m.StepsLeft = b
	return A + 28
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G == 4 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3482(m, j, c, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = n + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if D == 7 {
		j = o
		goto c
	}
	p = o
	goto i
j:
	q = 16
	goto k
a:
	m.StepsLeft = b
	return 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2947(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
m:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if H&4 != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = s + (L|d)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == -1 {
		goto p
	}
	h = u + s
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d == N {
		goto q
	}
r:
	t = h + 12
	goto o
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if v&65280 == 0 {
		i = f
		goto f
	}
	if v&255 == 10 {
		goto s
	}
	l = f
t:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
	i = l
f:
	X = *(*int64)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + R
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(z))) = X
	A = l1
	goto l
n:
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(I) <= uint32(d) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	r = J + d<<4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if K != 0 {
		f = r
		goto e
	}
	goto b
u:
	if k == 0 {
		goto b
	}
	f = k
	goto e
g:
	goto u
p:
	k = 0
	goto g
q:
	O = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if O == 0 {
		k = h
		goto g
	}
	goto r
s:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = w + 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if P == 0 {
		i = x
		goto f
	}
	l = x
	goto t
}
func Fn4070(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, f, B, g, C, n, o, D, p, E, j, F, c, d, G, H int32
	var I, q, J, r, K, s, t, h, L, N, k, e, u, v, w, O int32
	var l, x, P, i, Q, y, R, S, T, U, V, z int32
	var W int64
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch C - 7 {
	case 0:
		j = g
		goto c
	default:
		p = g
	case 3:
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3486(m, p, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = V
j:
	m.StepsLeft = b
	return z + 28
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F == 4 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3482(m, j, f, 14, l1, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = n + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if D == 7 {
		j = o
		goto c
	}
	p = o
	goto i
a:
	m.StepsLeft = b
	return 0
b:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2947(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
k:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G&4 != 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = r + (K|c)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == -1 {
		goto n
	}
	h = t + r
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if c == L {
		goto o
	}
p:
	s = h + 12
	goto m
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u&65280 == 0 {
		i = e
		goto f
	}
	if u&255 == 10 {
		goto q
	}
	l = e
r:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
	i = l
f:
	W = *(*int64)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(y))) = W
	z = l1
	goto j
l:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(H) <= uint32(c) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = I + c<<4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if J != 0 {
		e = q
		goto e
	}
	goto b
s:
	if k == 0 {
		goto b
	}
	e = k
	goto e
g:
	goto s
n:
	k = 0
	goto g
o:
	N = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if N == 0 {
		k = h
		goto g
	}
	goto p
q:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = v + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if O == 0 {
		i = w
		goto f
	}
	l = w
	goto r
}
func Fn4079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, d, n, o, c, p, e, q, g, h, r, s, t, u, i int32
	var f, j, v, b int32
	if l0&65536 != 0 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
		l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[132])))
		d = l
	} else {
		d = 0
	}
	if l0&131072 != 0 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
		o = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[132])))
		c = o + d*5
	} else {
		c = d
	}
	if uint32(l0) < 262144 {
		b = c
	} else {
		if l0&524288 != 0 {
			p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
			e = c<<1 | base.B2i32(p != 0)
			q = *(*int32)(unsafe.Add(a, _consts[14]))
			if q != -1 {
				g = e + 2
			} else {
				g = e
			}
			if int32(uint32(l0&33554432)>>25) != 0 {
				h = g
			} else {
				h = e
			}
			b = h
		} else {
			if l0&1048576 != 0 {
				r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				b = c<<1 | base.B2i32(uint32(r) < 13)
			} else {
				if l0&262144 != 0 {
					s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
					t = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[132])))
					b = t + c*5
				} else {
					if l0&16777216 != 0 {
						u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
						i = 1
						b = u&i | c<<(uint(i)%32)
					} else {
						if l0&2097152 != 0 {
							f = c * 3
							j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
							if j != 34 {
								if j != 18 {
									b = f
								} else {
									b = f + 1
								}
							} else {
								b = f + 2
							}
						} else {
							if l0&33554432 == 0 {
								b = c
							} else {
								v = *(*int32)(unsafe.Add(a, _consts[14]))
								b = c<<1 | base.B2i32(v != -1)
							}
						}
					}
				}
			}
		}
	}
	return b + l0&65535
}
func Fn4082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, d, c, p, q, i, g, r, s, j, t, u, v, w, x, y int32
	var z, k, A, B, C, D, E, F, G, e int32
	var f, l, h, n float64
	o = m.G0
	d = o - 16
	m.G0 = d
	c = l0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch p {
	case 0:
		goto f
	case 1, 2, 3:
		goto c
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	default:
	case 10:
		goto j
	}
	m.StepsLeft = a - 1
	Fn2955(m, c, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return e
j:
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	c = F + 8
	goto e
c:
	m.StepsLeft = a - 1
	Fn4545(m, 2, 8505325, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn4350(m, c, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
	goto b
f:
	m.StepsLeft = a - 1
	Fn2956(m, l2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
h:
	k = 0
	m.StepsLeft = a - 1
	Fn4545(m, 2, 8505325, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(b, uint32(c)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(f)&9223372036854775807) {
		e = k
		goto b
	}
	if base.F64_lt(f, float64(-2.147483648e+09))|base.F64_gt(f, float64(2.147483647e+09)) != 0 {
		goto k
	}
	e = base.I32_trunc_sat_f64_s(f)
	goto b
i:
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d)+11)) = uint8(i)
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	r = int32(*(*int8)(unsafe.Add(b, uint32(g)+16)))
	if 57 < r {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)+12))
	j = 0
	m.StepsLeft = a - 1
	t = Fn4343(m, g+16, s, d+12, j, 1, j, d+11)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 4 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+11)))
	if base.B2i32(l1 == 5)|base.B2i32(v != 1) == 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(b, uint32(d)+12))
	e = y
	goto b
g:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	e = q
	goto b
d:
	m.StepsLeft = a - 1
	Fn2955(m, c, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		e = i
		goto b
	}
a:
	m.StepsLeft = a
	return 0
l:
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(d))) = w + 16
	m.StepsLeft = a - 1
	Fn4545(m, 2, 8565367, d)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto m
k:
	l = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), l)), f)
	if base.F64_lt(h, float64(0)) != 0 {
		goto n
	}
	n = h
o:
	e = base.I32_trunc_sat_f64_u(n)
	goto b
n:
	n = base.F64_add(base.F64_ceil(h), l)
	goto o
}
func Fn4158(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var g, e, f, h, b, i, j, k, l, a int32
	_ = k
	g = m.G0
	e = g - 16
	m.G0 = e
	switch l1 - 321 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		a = 32
		goto a
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	default:
	}
e:
	if 4 <= uint32(l0) {
		goto b
	}
	h = *(*int32)(unsafe.Add(d, uint32(l0<<2)+uint32(_consts[133])))
	b = h
c:
	i = *(*int32)(unsafe.Add(d, _consts[134]))
	*(*int32)(unsafe.Add(d, uint32(e)+4)) = b
	j = *(*int32)(unsafe.Add(d, uint32(l1<<2)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(d, uint32(e))) = j
	m.StepsLeft = c - 1
	k = Fn2795(m, i, 0, 8434029, e)
	d = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto o
	}
	a = 0
a:
	m.G0 = e + 16
	m.StepsLeft = c
	return a
b:
	b = 8466876
	goto c
h:
	f = 4
	if l0 != f {
		a = f
		goto a
	}
	goto b
d:
	b = 8405115
	goto c
k:
	switch l0 {
	case 0, 3:
		a = 4096
		goto a
	case 1:
		b = 8496501
		goto c
	case 2:
		goto d
	default:
		goto b
	}
l:
	switch l0 {
	case 0, 3:
		a = 2048
		goto a
	case 1:
		b = 8496501
		goto c
	case 2:
		goto d
	default:
		goto b
	}
m:
	switch l0 {
	case 0, 3:
		a = 1024
		goto a
	case 1:
		b = 8496501
		goto c
	case 2:
		goto d
	default:
		goto b
	}
f:
	if 2 <= uint32(l0) {
		goto e
	}
	a = 16
	goto a
g:
	if 2 <= uint32(l0) {
		goto e
	}
	a = 64
	goto a
n:
	switch l0 {
	case 0, 3:
		a = 128
		goto a
	case 1:
		b = 8496501
		goto c
	case 2:
		goto d
	default:
		goto b
	}
i:
	if l0 == 4 {
		goto b
	}
	a = 2
	goto a
j:
	if l0 == 4 {
		goto b
	}
	a = 1
	goto a
o:
	m.StepsLeft = c
	return 0
}
func Fn4231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, d, s, g, t, u, v, w, x, y, z, A, B, C, b, D int32
	var i, E, F, j, G, H, I, h, k, l, J, K, L, N, O, n int32
	var o, P, Q, f, e, p, R, S, q, T, U, V, W int32
	r = m.G0
	d = r - 48
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	m.StepsLeft = c - 1
	u = Fn4304(m, t)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	Fn4290(m, d+24, g, 512)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4219(m, d, s)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l4 != 0 {
		goto g
	}
	m.StepsLeft = c - 1
	B = Fn4182(m, l0, 173, d, 0)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = B
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if D == 1 {
		goto i
	}
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if l == 1 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(l)
	P = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
c:
	if l3 == 0 {
		goto d
	}
	switch l2 - 1 {
	case 0, 3:
		goto l
	default:
	}
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if f == 173 {
		goto m
	}
	e = 3
n:
	switch l2 - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
	}
	p = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
b:
	m.G0 = d + 48
	m.StepsLeft = c
	return b
e:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	w = v | 32768
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(w)
	goto f
a:
	m.StepsLeft = c
	return 0
g:
	m.StepsLeft = c - 1
	z = Fn4301(m, l0, 173, d, 0)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
	goto h
i:
	i = *(*int32)(unsafe.Add(a, _consts[24]))
	E = *(*int32)(unsafe.Add(a, uint32(i)+120))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = E + F<<4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if G != 6 {
		goto t
	}
	h = i
u:
	k = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = k + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	goto j
t:
	m.StepsLeft = c - 1
	Fn4354(m, j)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[24]))
	h = I
	goto u
k:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = c - 1
	L = Fn4263(m, K)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if O == 1 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[24]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+52))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = o + 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	goto c
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q | 1
	goto d
m:
	e = 1
	goto n
s:
	W = e*5 + f
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(W)
	goto b
r:
	V = e<<2 + f
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(V)
	goto b
q:
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	U = T + e*3
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(U)
	goto b
p:
	S = e<<1 + f
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(S)
	goto b
o:
	R = e + f
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(R)
	goto b
}
func Fn4313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, c, e, u, v, w, g, l, x, n, h, f, i, j, y int32
	var z, o, d, A, p, B, C, D, E, F, G, H, I, J, K, q int32
	var r, L, N, O, s, P, Q int32
	_, _ = I, P
	k = 0
	t = m.G0
	c = t - 80
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u = *(*int32)(unsafe.Add(a, _consts[23]))
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, _consts[131]))
	g = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = g + w
	if l == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == x {
		goto g
	}
	g = g + 4
	goto e
c:
	h = 0
	f = c
	i = l1 + 12
	j = k
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == e {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(h) < uint32(D) {
		goto j
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m.StepsLeft = b - 1
	I = Fn2918(m, f+8, H+j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
k:
	h = h + 1
	f = f + 24
	i = i + 4
	j = j + 16
	goto h
g:
	n = g >> 2
	goto c
f:
	n = -1
	goto c
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return z
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	if e == 1 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	*(*uint8)(unsafe.Add(a, uint32(d)+26)) = uint8(r)
	if r == 1 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	s = O
m:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	if uint32(e) < 3 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn4255(m, c+48)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = K
	goto d
i:
	y = *(*int32)(unsafe.Add(a, _consts[24]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+60))
	o = 0
	m.StepsLeft = b - 1
	d = Fn4235(m, l0, (e-52)&255, o, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	if e == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(p)
	if p != 1 {
		goto n
	}
	m.StepsLeft = b - 1
	B = Fn4184(m, c|8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		q = B
		goto d
	}
a:
	m.StepsLeft = b
	return 0
j:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4219(m, f, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	L = Fn4184(m, c+32)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = L
	goto m
}
func Fn4358(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, d, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, g, B, C, D, E, F, h, G, H, I, J, i, K int32
	var L, f, N, O, c int32
	var P float64
	j = m.G0
	e = j - 48
	m.G0 = e
	d = l0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch k - 3 {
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
	l = *(*int32)(unsafe.Add(a, _consts[45]))
	c = l
a:
	m.G0 = e + 48
	m.StepsLeft = b
	return c
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if N&64 != 0 {
		c = f
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	c = f
	goto a
k:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	d = L + 8
	goto c
i:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, g, e+32, 6)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		goto l
	}
	h = 0
	G = *(*int32)(unsafe.Add(a, _consts[60]))
	if G != 0 {
		c = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i = 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J + i
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8472027, e+i)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	c = h
	goto a
h:
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8455113, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[60]))
	if y != 0 {
		c = 0
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+204))
	c = A
	goto a
f:
	P = *(*float64)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	v = Fn4356(m, P)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = v
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	t = Fn4355(m, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	c = t
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	m.StepsLeft = b - 1
	q = Fn4528(m, 0, 8512805, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = q
	goto a
d:
	n = *(*int32)(unsafe.Add(a, _consts[136]))
	c = n
	goto a
b:
	m.StepsLeft = b
	return 0
l:
	F = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c = F
	goto a
}
func Fn4361(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, c, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, h, i, C, D, E, F, j, G, H, I, J, k, K, g int32
	var L, N, f, O, P, d int32
	var Q float64
	l = m.G0
	e = l - 48
	m.G0 = e
	c = l0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch n - 3 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	default:
	}
	o = *(*int32)(unsafe.Add(a, _consts[45]))
	d = o
a:
	m.G0 = e + 48
	m.StepsLeft = b
	return d
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if O&64 != 0 {
		d = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
	d = f
	goto a
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	c = N + 8
	goto d
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = e + 32
	C = *(*int32)(unsafe.Add(a, uint32(h)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+72))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, h, i, 6)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		g = i
		goto c
	}
	j = 11253836
	G = *(*int32)(unsafe.Add(a, _consts[60]))
	if G != 0 {
		g = j
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	k = 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J + k
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8472027, e+k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	g = j
c:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	d = L
	goto a
i:
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8455113, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+204))
	d = B
	goto a
g:
	Q = *(*float64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	x = Fn4356(m, Q)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	d = x
	goto a
f:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	v = Fn4355(m, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = v
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	m.StepsLeft = b - 1
	s = Fn4528(m, 0, 8512805, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = s
	goto a
e:
	p = *(*int32)(unsafe.Add(a, _consts[136]))
	d = p
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn4368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, e, l, n, c, o, p, d, q, r, s, t, u, h, v int32
	var w, x, y, z, i, A, B, C, D, E, F, G, H, I, J, K int32
	var j, L, N, O, f int32
	var P, Q int64
	_ = N
	g = 0
	k = m.G0
	e = k - 32
	m.G0 = e
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l == 10 {
		goto g
	}
	c = l1
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if o == 10 {
		goto i
	}
	d = l2
j:
	m.StepsLeft = b - 1
	q = Fn4369(m, l0, c, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		f = g
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s != 8 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	h = *(*int32)(unsafe.Add(a, uint32(u)+92))
	if h == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	v = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12, l0, c, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	f = g
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return f
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = n + 8
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = p + 8
	goto j
a:
	m.StepsLeft = b
	return 0
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C&254 == 4 {
		goto k
	}
	m.StepsLeft = b - 1
	E = Fn4364(m, c, e+16)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto l
	}
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G&254 == 4 {
		goto n
	}
	m.StepsLeft = b - 1
	I = Fn4364(m, d, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != -1 {
		goto e
	}
l:
	m.StepsLeft = b - 1
	Fn4365(m, 8558152, c, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = -1
	if l0 == c {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	f = j
	goto b
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 8 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	i = *(*int32)(unsafe.Add(a, uint32(z)+92))
	if i == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	A = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12, l0, c, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		f = g
		goto b
	}
	goto c
e:
	if l0 == c {
		goto o
	}
f:
	m.StepsLeft = b - 1
	N = Fn4369(m, l0, e+16, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = g
	goto b
k:
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = P
	goto m
n:
	Q = *(*int64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(e))) = Q
	goto e
o:
	m.StepsLeft = b - 1
	Fn4337(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, G, g, H, h, i, I, u, J, v, l, d, n, K, w, L int32
	var o, x, N, y, z, p, O, j, k, P, A, Q, B, q, e, r int32
	var R, C, S, s, D, T, E, F, t, U, f int32
	c = 0
	G = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if G == c {
		f = c
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if H&4 != 0 {
		goto e
	}
	j = 8
	k = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == k {
		f = c
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	A = P + j
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if Q != 0 {
		goto g
	}
	j = j + 24
	k = k + 1
	goto f
a:
	m.StepsLeft = a
	return f
e:
	h = 8
	i = c
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == i {
		f = c
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	u = I + h
	J = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if J == 0 {
		h = h + 16
		i = i + 1
		goto h
	}
	v = g
	l = h
	d = u - 8
	n = i
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(v) <= uint32(n) {
		f = d
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	w = K + l
	L = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if L == 0 {
		p = d
		goto b
	}
	o = w - 8
	m.StepsLeft = a - 1
	x = Fn1002(m, d, o)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if l1 != 0 {
		goto j
	}
	if 0 < x {
		goto k
	}
	z = d
l:
	p = z
b:
	O = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	v = O
	l = l + 16
	d = p
	n = n + 1
	goto i
c:
	m.StepsLeft = a
	return 0
j:
	if x < 0 {
		goto m
	}
	y = d
n:
	p = y
	goto b
m:
	y = o
	goto n
k:
	z = o
	goto l
g:
	B = g
	q = j
	e = A - 8
	r = k
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(B) <= uint32(r) {
		f = e
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	C = R + q
	S = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if S == 0 {
		t = e
		goto d
	}
	s = C - 8
	m.StepsLeft = a - 1
	D = Fn1002(m, e, s)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if l1 != 0 {
		goto p
	}
	if 0 < D {
		goto q
	}
	F = e
r:
	t = F
d:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	B = U
	q = q + 24
	e = t
	r = r + 1
	goto o
p:
	if D < 0 {
		goto s
	}
	E = e
t:
	t = E
	goto d
s:
	E = s
	goto t
q:
	F = s
	goto r
}
func Fn4507(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, A, B, r, h, i, j, C, D, k, E, F, G, s, H, I int32
	var J, c, l, e, t, K, L, N, u, v, f, w, O, d, P, Q int32
	var R, n, x, o, S, y, T, g, z, U, p, V, W int32
	_ = V
	q = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A&4 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = B * 24
	i = r + 20
	j = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto h
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if E&64 == 0 {
		goto i
	}
j:
	m.StepsLeft = b
	return l0
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	s = Fn4431(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = J
	l = I
	e = q
	t = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if K&4 != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = N
	v = e
	f = L
	w = c + 24
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if O != 0 {
		goto o
	}
c:
	c = w
	l = l - 1
	e = v
	t = f
	goto k
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if C != 0 {
		goto p
	}
q:
	k = 24
	h = h - k
	i = i + k
	j = j + k
	goto g
p:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D == 0 {
		goto b
	}
	goto q
i:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 1
	goto j
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b
	return s
m:
	u = e
	v = e + 1
	f = t
	w = c + 16
	goto n
o:
	if f != 0 {
		n = f
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn4355(m, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		n = d
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = R - 1
	n = d
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&65280 == 0 {
		p = c
		goto e
	}
	if x&255 != 10 {
		g = c
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if S != 1 {
		g = c
		goto f
	}
	y = o + 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if T == 0 {
		p = y
		goto e
	}
	g = y
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
	p = g
e:
	m.StepsLeft = b - 1
	V = Fn4453(m, s, n, p)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4510(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var a, f, c, v, w, x, y, z, A, B, C, d, l, D, g, n int32
	var E, o, h, F, i, p, G, q, j, H, k, r, I, s, t, J int32
	var u int32
	a = l0
	f = l1
	c = 5381
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if 8 <= uint32(f) {
		goto h
	}
	switch f - 1 {
	case 0:
		goto i
	case 1:
		k = a
		r = c
		goto a
	case 2:
		goto j
	case 3:
		i = a
		p = c
		goto b
	case 4:
		goto k
	case 5:
		g = a
		n = c
		goto c
	case 6:
		goto l
	default:
		u = c
	}
m:
	m.StepsLeft = e
	return u | -2147483648
h:
	v = int32(*(*int8)(unsafe.Add(b, uint32(a+7))))
	w = int32(*(*int8)(unsafe.Add(b, uint32(a+6))))
	x = int32(*(*int8)(unsafe.Add(b, uint32(a+5))))
	y = int32(*(*int8)(unsafe.Add(b, uint32(a+4))))
	z = int32(*(*int8)(unsafe.Add(b, uint32(a+3))))
	A = int32(*(*int8)(unsafe.Add(b, uint32(a+2))))
	B = int32(*(*int8)(unsafe.Add(b, uint32(a+1))))
	C = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	d = 33
	l = 8
	a = a + l
	f = f - l
	c = v + (w+(x+(y+(z+(A+(B+(C+c*d)*d)*d)*d)*d)*d)*d)*d
	goto g
d:
	J = int32(*(*int8)(unsafe.Add(b, uint32(t))))
	u = J + s*33
	goto m
a:
	I = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	s = I + r*33
	t = k + 1
	goto d
e:
	H = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	k = j + 1
	r = H + q*33
	goto a
b:
	G = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	q = G + p*33
	j = i + 1
	goto e
f:
	F = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	i = h + 1
	p = F + o*33
	goto b
c:
	E = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	o = E + n*33
	h = g + 1
	goto f
l:
	D = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	g = a + 1
	n = D + c*33
	goto c
i:
	s = c
	t = a
	goto d
j:
	q = c
	j = a
	goto e
k:
	o = c
	h = a
	goto f
}
func Fn4527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, d, t, u, i, v, k, l, n, j, b, e, w, x, y, h int32
	var z, A, f, B, o, p, q, r, C, D, g int32
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	t = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = c - 1
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, d+8, l1, l2)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		goto d
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if base.B2i32(l0 == k)|base.B2i32(uint32(l) <= uint32(l0)) == k {
		goto e
	}
	n = l
f:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(n+i)+16)) = uint8(j)
	b = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b == j {
		g = j
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(w) <= uint32(e) {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y != 1 {
		goto c
	}
	m.StepsLeft = c - 1
	h = Fn4611(m, b, e&-8+24)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A & -513
	g = h
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return g
b:
	m.StepsLeft = c
	return 0
d:
	v = *(*int32)(unsafe.Add(a, _consts[45]))
	g = v
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	n = l0
	goto f
g:
	g = b
	goto a
c:
	m.StepsLeft = c - 1
	f = Fn4609(m, e&-8+24)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(e) < uint32(o) {
		goto h
	}
	p = o
i:
	q = p + 1
	if q != 0 {
		goto j
	}
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if C&64 != 0 {
		g = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D - 1
	g = f
	goto a
h:
	p = e
	goto i
j:
	r = 16
	base.MemoryCopy(m, f+r, b+r, q)
	goto k
}
func Fn4700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, o, p, q, r, f, s, b, t, g, u, v, w, x, h, y int32
	var i, z, j, A, B, k, C, D, e, l, E, F, G, H, n, I int32
	var J, K, L int32
	var N int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o == 118 {
		p = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
		f = p
	} else {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
		f = q | r<<8
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	s = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if s == 0 {
		m.StepsLeft = c
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(t)>>(uint(g)%32)) + g
	u = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 80
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w - x
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	i = 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y<<(uint(i)%32) | z
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A<<(uint(i)%32) | B
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if C == 118 {
		D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
		n = e
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+7)))
		F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = E<<8 | F
		G = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = G + 10
		H = *(*int32)(unsafe.Add(a, uint32(l2)))
		n = H - 11
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	N = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = -1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	m.StepsLeft = c - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, b, I)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		m.StepsLeft = c
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	m.StepsLeft = c
	return K
}
func Fn4745(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, i, h, l, e, n, c, o, p, q, g, d, r, s, t int32
	var u, v, w, x, j, y int32
	var z, A int64
	m.StepsLeft = b - 1
	Fn4429(m, l0, 0, 2740, 1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 0
	i = *(*int32)(unsafe.Add(a, _consts[139]))
	if i == f {
		goto e
	}
	e = i
f:
	n = *(*int32)(unsafe.Add(a, _consts[140]))
	if n == 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, _consts[141]))
	if q == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[142]))
	if u != 0 {
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	w = Fn4694(m, 32, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = w
a:
	j = 1
	m.StepsLeft = b - 1
	Fn4429(m, 11255184, j, 2743, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	h = Fn4647(m, 2741, 2742)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = h
	if h == 0 {
		goto a
	}
	e = h
	goto f
g:
	m.StepsLeft = b - 1
	c = Fn4644(m, 48, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	base.MemoryCopy(m, c, int32(10181360), int32(48))
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = z
c:
	*(*int32)(unsafe.Add(a, _consts[140])) = c
	if c == 0 {
		goto a
	}
	goto h
i:
	g = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	d = Fn4644(m, 44, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, d, int32(10181408), int32(44))
	if g == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	A = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d))) = A
d:
	*(*int32)(unsafe.Add(a, _consts[141])) = d
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[142]))
	if t == 0 {
		goto j
	}
	goto a
	goto a
}
func Fn4827(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, j, o, p, q, g, k, l, i, n, f, c, d int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	h = l1 + 104
	e = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	j = h + e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	q = o | int32(base.Ui32(int32(128))>>(uint(p&7)%32))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(q)
	g = l1 - -64
	k = e + 1
	if 32 <= e {
		goto c
	}
	if e == 31 {
		goto a
	}
	i = k
d:
	n = 32 - i
	if n == 0 {
		goto a
	}
	base.MemoryFill(m, i+h, int32(0), n)
a:
	r = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+160)) = r
	s = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+152)) = s
	t = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+144)) = t
	u = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l1)+136)) = u
	m.StepsLeft = b - 1
	Fn4826(m, l1)
	a = m.M
	b = m.StepsLeft
	f = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 64 {
		goto f
	}
	base.MemoryFill(m, l1, int32(0), int32(168))
	m.StepsLeft = b
	return
c:
	if 62 < uint32(e) {
		goto b
	}
	l = 63 - e
	if l == 0 {
		goto b
	}
	base.MemoryFill(m, k+h, int32(0), l)
b:
	m.StepsLeft = b - 1
	Fn4826(m, l1)
	a = m.M
	b = m.StepsLeft
	i = 0
	goto d
f:
	c = l0 + f
	d = l1 + f
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	w = int64(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(w)
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	y = int64(uint64(x) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(y)
	z = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(z)
	A = *(*int64)(unsafe.Add(a, uint32(d)))
	B = int64(uint64(A) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(B)
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	D = int64(uint64(C) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(D)
	E = *(*int64)(unsafe.Add(a, uint32(d)))
	F = int64(uint64(E) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c+6))) = uint8(F)
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(c+7))) = uint8(G)
	f = f + 8
	goto e
}
func Fn4921(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, s, t, F, G, H, d, e, o, I, u, J, K, L, N int32
	var v, w, O, x, y, P, Q, R, h, p, i, j, k, l, n, q int32
	var S, z, T, A, B, U, f, g, r, V, C, W, X, Y, Z, D int32
	E = m.G0
	c = E - 16
	m.G0 = c
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	t = 2
	F = int32(uint32(s) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	H = G<<3&56 | s<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(H)
	d = c + 8
	e = l1 + 32
	o = t
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 0 {
		goto c
	}
	w = 118
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = int32(uint32(O)>>3) & 127
	if uint32(x) < uint32(w) {
		goto d
	}
	y = 246
e:
	m.StepsLeft = b - 1
	Fn4920(m, l1, 10374768, y-x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4920(m, l1, c+6, 10)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = 255
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = 65280
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	l = 16711680
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	q = -16777216
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = R + (h&p | (i&j | (k&l | n&q)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = S + ((k&p|n&j)<<(uint(z)%32) | int32(uint32(h&l|i&q)>>(uint(z)%32)))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = 8
	B = 24
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T + ((i&p|(k&j|n&l))<<(uint(A)%32) | int32(uint32(h)>>(uint(B)%32)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U + (n<<(uint(B)%32) | int32(uint32(h&j|(i&l|k&q))>>(uint(A)%32)))
	f = l0
	g = l1
	r = 4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto g
	}
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(I)
	u = 1
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = int32(uint32(J) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(K)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(N)
	v = 4
	d = d + v
	e = e + v
	o = o - u
	goto b
d:
	y = w
	goto e
a:
	m.StepsLeft = b
	return
g:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(V)
	C = 1
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f+C))) = uint8(X)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(Z)
	D = 4
	f = f + D
	g = g + D
	r = r - C
	goto f
}
func Fn4924(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, s, t, C, D, E, d, e, k, F, u, G, H, I, J int32
	var v, w, K, x, y, L, N, O, h, l, i, n, j, o, P, p int32
	var q, Q, R, S, f, g, r, T, z, U, V, W, X, A int32
	B = m.G0
	c = B - 16
	m.G0 = c
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	t = 2
	C = int32(uint32(s) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	E = D<<3&56 | s<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(E)
	d = c + 8
	e = l1 + 32
	k = t
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto c
	}
	w = 118
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = int32(uint32(K)>>3) & 127
	if uint32(x) < uint32(w) {
		goto d
	}
	y = 246
e:
	m.StepsLeft = b - 1
	Fn4920(m, l1, 10374768, y-x)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4920(m, l1, c+6, 10)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = 63
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	n = 520192
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = 4032
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O + (h&l | (i&n | j&o))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = 33030144
	q = -33554432
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = P + int32(uint32(h&n|(j&p|i&q))>>12)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = Q + int32(uint32(h&o|(j&n|i&p))>>6)
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = R + base.I32_rotl(h&q|(j&l|i&o), int32(7))
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + base.I32_rotl(h&p|(j&q|i&l), int32(13))
	f = l0
	g = l1
	r = 5
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto g
	}
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	u = 1
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = int32(uint32(G) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(J)
	v = 4
	d = d + v
	e = e + v
	k = k - u
	goto b
d:
	y = w
	goto e
a:
	m.StepsLeft = b
	return
g:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(T)
	z = 1
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = int32(uint32(U) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(V)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(X)
	A = 4
	f = f + A
	g = g + A
	r = r - z
	goto f
}
func Fn4926(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, l, n, D, E, F, d, e, j, G, o, H, I, J, K int32
	var p, q, L, r, s, N, O, P, f, t, g, u, Q, v, w, R int32
	var x, S, y, T, U, z, h, i, k, V, A, W, X, Y, Z, B int32
	C = m.G0
	c = C - 16
	m.G0 = c
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	n = 2
	D = int32(uint32(l) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	F = E<<3&56 | l<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(F)
	d = c + 8
	e = l1 + 32
	j = n
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto c
	}
	q = 118
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = int32(uint32(L)>>3) & 127
	if uint32(r) < uint32(q) {
		goto d
	}
	s = 246
e:
	m.StepsLeft = b - 1
	Fn4920(m, l1, 10374768, s-r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4920(m, l1, c+6, 10)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = 31
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	u = 992
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P + (f&t | g&u)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = 65011712
	w = -67108864
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Q + int32(uint32(f&v|g&w)>>21)
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = 2031616
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = R + int32(uint32(f&x|g&v)>>16)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = 64512
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = S + int32(uint32(f&y|g&x)>>10)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T + int32(uint32(f&u|g&y)>>5)
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = U + base.I32_rotl(f&w|g&t, z)
	h = l0
	i = l1
	k = z
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto g
	}
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(G)
	o = 1
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	I = int32(uint32(H) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(K)
	p = 4
	d = d + p
	e = e + p
	j = j - o
	goto b
d:
	s = q
	goto e
a:
	m.StepsLeft = b
	return
g:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(V)
	A = 1
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	X = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h+A))) = uint8(X)
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(Z)
	B = 4
	h = h + B
	i = i + B
	k = k - A
	goto f
}
func Fn4955(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, D, c, e, E, f, F, G, l, H, I, g, J, n, o, K int32
	var L, p, q, N, r, O, s, t, u, P, Q, v, w, R, S, h int32
	var T, U, V, x, y, i, j, k, z, A, B, C, W int32
	d = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-5) <= 4294967292 {
		goto g
	}
	f = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto h
	}
	l = 1
	m.StepsLeft = b - 1
	H = Fn2829(m, f, c+8, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		x = f
		y = l
		goto c
	}
i:
	g = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 6 {
		goto j
	}
	n = 2
	o = c + 12
	m.StepsLeft = b - 1
	K = Fn2829(m, g, o, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		x = g
		y = n
		goto c
	}
	p = o
k:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = 0
	if e == 2 {
		h = r
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch O - 2 {
	case 0:
		goto l
	case 1:
		s = 1
		goto d
	default:
	}
	t = 3
	u = l0 + 80
	m.StepsLeft = b - 1
	P = Fn2819(m, u, c+7, t)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
	i = u
	j = t
	k = 2
f:
	z = k
	A = i
	B = j
	C = 9
m:
	m.StepsLeft = b - 1
	Fn2807(m, C, B, 0, z, A)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
n:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		z = 0
		A = d
		B = d
		C = 1
		goto m
	}
a:
	m.StepsLeft = b
	return
c:
	i = x
	j = y
	k = 4
	goto f
h:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	goto i
j:
	p = g
	goto k
b:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	m.StepsLeft = b - 1
	Fn4952(m, l1, T, q+16, N, U, 1, h)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
e:
	v = 4
	if e != v {
		h = r
		goto b
	}
	w = l0 + 96
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if R != 7 {
		i = w
		j = v
		k = 6
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	h = S
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(s)
	goto e
l:
	s = 0
	goto d
}
func Fn4964(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, t, g, h, u, v, i, w, x, y, j int32
	var k, z, d, A, e, B, l, f, C, D, E, F, G, H, I, n int32
	_ = H
	o = m.G0
	c = o - 1056
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+1048)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 1052
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 1044
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 1048
	m.StepsLeft = b - 1
	r = Fn2837(m, p, 8568146, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+1052))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	h = g - 12
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+1048))
	if i != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, _consts[113]))
	if j != 0 {
		d = j
		goto c
	}
	m.StepsLeft = b - 1
	k = Fn2418(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = k
	d = k
c:
	A = *(*int32)(unsafe.Add(a, uint32(c)+1044))
	m.StepsLeft = b - 1
	e = Fn2415(m, A+16, 8515694, 8, 0, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 1056
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8398069, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	w = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	x = Fn4136(m, i, 8398149, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = x
	goto c
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = c + 16
	m.StepsLeft = b - 1
	f = Fn2385(m, e, l, 1024)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 < f {
		goto g
	}
	m.StepsLeft = b - 1
	H = Fn2379(m, e, 3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	n = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(g-16)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, D, l, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
h:
	n = 2
	goto i
}
func Fn5020(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, n, o, p, q, f, r, s, d, t, u, e, v, w int32
	var g, x, y, z, A, h, B, C, i, D, E, F, G, j, H int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	m.StepsLeft = a - 1
	n = Fn2837(m, l, 8466404, c)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto c
	}
	m.StepsLeft = a - 1
	p = Fn4430(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f&64 != 0 {
		goto e
	}
	d = f
f:
	if d&32 != 0 {
		goto g
	}
	e = d
h:
	if e&512 != 0 {
		goto i
	}
	g = e
j:
	switch g&7 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 3:
		goto m
	}
b:
	A = *(*int32)(unsafe.Add(b, uint32(c)+12))
	h = A & 7168
	if h != 4096 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn2863(m, l1, 8559021, 12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if i&16 != 0 {
		goto o
	}
	j = i
p:
	if j&65664 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn2863(m, l1, 8391655, 8)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn2863(m, l1, 8410515, 8)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = s
	goto f
g:
	m.StepsLeft = a - 1
	Fn2863(m, l1, 8466242, 5)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = u
	goto h
l:
	m.StepsLeft = a - 1
	Fn2863(m, l1, 8502116, 9)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn2863(m, l1, 8480924, 7)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	Fn2863(m, l1, 8514846, 6)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = a - 1
	Fn2863(m, l1, 8465311, 7)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = w
	goto j
n:
	if h != 2048 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn2863(m, l1, 8559034, 14)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
o:
	D = *(*int32)(unsafe.Add(b, _consts[12]))
	E = *(*int32)(unsafe.Add(b, uint32(D)+80))
	m.StepsLeft = a - 1
	Fn2861(m, l1, E)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	j = G
	goto p
}
func Fn5030(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, q, i, r, s, j, t, u, v, w, x, c, y, z int32
	var g, A, B, h, C, D, k, E, e, F, l, G, d, H, I, J int32
	var K, L, N, n, O int32
	_ = K
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if q == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	u = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f-24))))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f-32)))
	c = x + 48
	if c == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y != 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if z == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if g&1 != 0 {
		goto f
	}
	h = g
g:
	if h == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+64))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = 28
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = C + (D*k + E<<17>>31&k) + 16
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if F != 183 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l&6 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = G + l&-8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	K = Fn4455(m, I, J, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if N == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
c:
	e = e + 28
	goto h
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[60]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4551(m, j, 8408976, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = b
	return
i:
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	s = *(*int32)(unsafe.Add(a, _consts[144]))
	if r == s {
		goto a
	}
	goto j
f:
	A = *(*int32)(unsafe.Add(a, _consts[129]))
	B = *(*int32)(unsafe.Add(a, uint32(A+g)))
	h = B
	goto g
}
func Fn5056(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, c, y, z, A, B, C, D, E, F, i, G, j, H int32
	var e, k, l, n, g, I, J, K, f, o, p, q, r, s, L, N int32
	var O, h, t, u, P, v, Q, R, S, T int32
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(x-32)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	A = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	B = Fn2837(m, z, 8462900, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	if y == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if F == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if j == 0 {
		goto e
	}
	g = j
f:
	I = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if I == 0 {
		goto g
	}
	f = g
h:
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	p = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if f != c {
		goto i
	}
	q = f
	r = o + 32
	s = p
j:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	h = q
	t = s
	u = 0
k:
	P = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, _consts[120])) = P
	v = 0
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn2761(m, l1, v, Q, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = A
	S = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(S)+32)) = u
	T = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = t
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	D = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	Fn2776(m, D, 8438707, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	L = *(*int32)(unsafe.Add(a, uint32(f)+48))
	N = *(*int32)(unsafe.Add(a, uint32(L)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = c + 144
	h = f
	t = p
	u = N
	goto k
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+48))
	G = *(*int32)(unsafe.Add(a, uint32(i)+32))
	q = c
	r = i + 32
	s = G
	goto j
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)+128))
	e = H
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if k != 0 {
		e = k
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if l != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e
	g = e
	goto f
m:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = n
	goto n
g:
	m.StepsLeft = b - 1
	J = Fn2646(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = J
	goto h
}
func Fn5078(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, d, q, e, r, s, t, f, g, h, u, v, i, j, k int32
	var l, y, z, A, w, n, B, C, o, D, E int32
	var x int64
	_ = z
	p = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = b & 262143
	if b&4194304 != 0 {
		goto g
	}
	e = b & 262141
	if b&25165824 != 0 {
		goto h
	}
	if e == 12 {
		goto a
	}
	if d != 1022 {
		goto i
	}
a:
	g = base.B2i32(d != 1022)
	h = base.B2i32(b&25427967 != 2)
b:
	i = g
	j = h
	k = 1
	l = 11255596
c:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	z = Fn2846(m, l1, y)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	n = Fn4586(m)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	C = i & j & (l2 & k)
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(C)
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(n))) = x
	*(*int32)(unsafe.Add(a, uint32(w-16))) = n
	*(*int32)(unsafe.Add(a, uint32(w-8))) = 5
	if b&16777216 == 0 {
		goto e
	}
	o = base.I32_wrap_i64(x)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if D&64 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
e:
	m.StepsLeft = c
	return
g:
	if b&524288 != 0 {
		goto j
	}
	q = 11255600
k:
	i = base.B2i32(d != 1022)
	j = 1
	k = p
	l = q
	goto c
j:
	q = 11255604
	goto k
f:
	i = u
	j = v
	k = p
	l = 11255600
	goto c
i:
	t = base.B2i32(b&262143 != 2)
	f = 1
	if e&(e-f) != 0 {
		u = f
		v = t
		goto f
	}
	g = f
	h = t
	goto b
h:
	if b&2097152 != 0 {
		goto a
	}
	r = base.B2i32(d != 1022)
	s = base.B2i32(b&25427967 != 2)
	if e == 0 {
		g = r
		h = s
		goto b
	}
	u = r
	v = s
	goto f
d:
	m.StepsLeft = c
	return
}
func Fn5106(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, E, F, G, d, o, H, I, p, J, K, q, L, j int32
	var N, r, e, f, O, s, t, k, l, u, v, P, Q, w, g, x int32
	var h, y, z, A, R, i, n, B, S, T, U, V, W, X, Y int32
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	E = Fn2837(m, D, 8568159, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == -1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(G-16)))
	if d == 0 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&16 != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	e = *(*int32)(unsafe.Add(a, uint32(r)+16))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != f {
		goto h
	}
	i = r
	n = e
	B = j
i:
	S = *(*int32)(unsafe.Add(a, _consts[145]))
	if n != S {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if T&4 == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, _consts[60]))
	if o != 0 {
		goto j
	}
k:
	p = 0
	m.StepsLeft = b - 1
	Fn4551(m, p, 8408976, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
j:
	H = *(*int32)(unsafe.Add(a, uint32(o)+16))
	I = *(*int32)(unsafe.Add(a, _consts[144]))
	if H == I {
		goto a
	}
	goto k
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn2463(m, l1, d, q, q, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8425388, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
l:
	X = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	Fn2776(m, X, 8456713, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if O&1 != 0 {
		goto m
	}
	w = e
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(g == f)
	if g == f {
		h = x
		goto c
	}
	if g != 0 {
		w = g
		goto n
	}
	h = x
c:
	y = h
o:
	if y == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	R = *(*int32)(unsafe.Add(a, uint32(A)+16))
	i = A
	n = R
	B = z
	goto i
m:
	s = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if s == 0 {
		goto p
	}
	t = s + 1
	k = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = t - 1
	u = 0
	v = base.B2i32(l != u)
	if l == u {
		h = v
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+284))
	Q = *(*int32)(unsafe.Add(a, uint32(P+k)))
	if Q != f {
		t = l
		k = k + 4
		goto q
	}
	h = v
	goto c
p:
	y = 0
	goto o
d:
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn2463(m, l1, d, V, n, B)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5180(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, u, v, w, d, h, x, y, i, z, A, B int32
	var C, j, D, k, l, E, F, f, G, H, e, g, I, J, n, K int32
	var L, o, N, O, P, Q, p int32
	_ = P
	q = m.G0
	c = q - 32
	m.G0 = c
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 27
	m.StepsLeft = b - 1
	t = Fn2837(m, s, 8568273, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if v == 1 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if d == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	A = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if C&1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if j == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[129]))
	k = *(*int32)(unsafe.Add(a, uint32(D+j)))
	if k != 0 {
		goto j
	}
d:
	m.StepsLeft = b - 1
	E = Fn2839(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = E
e:
	G = *(*int32)(unsafe.Add(a, uint32(f)+20))
	H = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e = H
	g = G * 24
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if I == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if J&K == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(e+20)))
	o = c + 8
	m.StepsLeft = b - 1
	Fn5181(m, L, n, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	P = Fn4466(m, O, o)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	p = 24
	e = e + p
	g = g - p
	goto k
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 7
	goto h
i:
	h = *(*int32)(unsafe.Add(a, _consts[60]))
	if h != 0 {
		goto l
	}
m:
	i = 0
	m.StepsLeft = b - 1
	Fn4551(m, i, 8408976, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(h)+16))
	y = *(*int32)(unsafe.Add(a, _consts[144]))
	if x == y {
		goto b
	}
	goto m
c:
	f = d + 128
	goto e
j:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		f = l
		goto e
	}
	goto d
	goto d
}
func Fn5195(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, d, f, r, s, g, t, u, v, w, x, h, y, z int32
	var e, A, B, C, i, D, E, F, G, j, k, H, I, l, n, J int32
	var K, L, o, N, O, P, Q, R, S int32
	_, _, _ = w, E, R
	p = m.G0
	c = p - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(q-16)))
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	u = Fn2846(m, l1, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	w = 11252764
	x = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = d
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+64))
	m.StepsLeft = b - 1
	e = m.T0[z].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = x
	if e != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 16
	Q = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	R = Fn2795(m, Q, 0, 8413561, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[60]))
	if f != 0 {
		goto e
	}
f:
	g = 0
	m.StepsLeft = b - 1
	Fn4551(m, g, 8408976, g)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = *(*int32)(unsafe.Add(a, _consts[144]))
	if r == s {
		goto b
	}
	goto f
a:
	m.StepsLeft = b
	return
d:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if B&1 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto h
	}
	k = 0
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if H&8 != 0 {
		goto j
	}
	l = 0
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	Fn4111(m, e, n, J, 0, j, k, l)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[60]))
	if L == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = N | 256
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C + i
	D = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	E = Fn2795(m, D, 0, 8429980, c+i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
h:
	k = l0 + 48
	goto i
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = I
	goto k
}
func Fn5250(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, i, v, L, N, w, O, x, P, y, Q, j, e, z, c int32
	var R, S, f, T, A, B, k, l, C, D, U, V, E, g, F, h int32
	var G, W, n, H, X, o, p, q, r, s, Y, I, Z, aa, d, ab int32
	var ac, ad, ae, J, af, ag, ah, K int32
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if i == t {
		goto g
	}
	x = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != x {
		goto h
	}
	e = l0 + 48
	z = u - 12
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 8 {
		goto i
	}
	n = c
j:
	H = 1
	if n == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = H
	p = X + 16
	q = 3
	r = e
	s = 0
d:
	m.StepsLeft = b - 1
	Fn2807(m, q, o, p, s, r)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b
	return
g:
	v = *(*int32)(unsafe.Add(a, _consts[60]))
	if v != 0 {
		goto l
	}
m:
	w = 0
	m.StepsLeft = b - 1
	Fn4551(m, w, 8408976, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	L = *(*int32)(unsafe.Add(a, uint32(v)+16))
	N = *(*int32)(unsafe.Add(a, _consts[144]))
	if L == N {
		goto f
	}
	goto m
a:
	m.StepsLeft = b
	return
b:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I == 0 {
		goto e
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if Z&528 != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	d = aa
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ab&-1073741824 == 1073741824 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(d+ag)+12))
	if ah&4 != 0 {
		goto p
	}
	K = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	goto f
h:
	y = 1
	m.StepsLeft = b - 1
	Fn2806(m, y, y)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = 0
	o = j
	p = j
	q = x
	r = t
	s = j
	goto d
i:
	if c == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if f == c {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if T&1 != 0 {
		goto r
	}
	E = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(g == c)
	if g == c {
		h = F
		goto c
	}
	if g != 0 {
		E = g
		goto s
	}
	h = F
c:
	G = h
t:
	if G != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	n = W
	goto j
r:
	A = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if A == 0 {
		goto u
	}
	B = A + 1
	k = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = B - 1
	C = 0
	D = base.B2i32(l != C)
	if l == C {
		h = D
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+284))
	V = *(*int32)(unsafe.Add(a, uint32(U+k)))
	if V != c {
		B = l
		k = k + 4
		goto v
	}
	h = D
	goto c
u:
	G = 0
	goto t
k:
	o = H
	p = 0
	q = 9
	r = e
	s = 18
	goto d
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if ac&64 != 0 {
		goto w
	}
	J = d
x:
	d = J
	goto n
w:
	m.StepsLeft = b - 1
	ad = Fn69(m, d)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	J = ae
	goto x
p:
	K = 3
	goto q
}
func Fn5262(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, W, w, X, x, d, c, Y, Z, e, aa, y, z, i, j int32
	var A, B, ab, ac, C, f, D, g, E, ad, k, F, ae, l, n, o int32
	var p, q, af, ag, G, H, ah, ai, I, aj, ak, J, al, r, s, K int32
	var L, N, t, O, P, Q, R, S, T, U, am, V, u int32
	h = 0
	v = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != v {
		goto f
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[146]))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 8 {
		goto g
	}
	k = c
h:
	F = 1
	if k == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = F
	n = 3
	o = d
	p = ae + 16
	q = 0
c:
	m.StepsLeft = b - 1
	Fn2807(m, n, l, p, q, o)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	m.StepsLeft = b
	return
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(ag-16)))
	if G == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	al = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if al == 3 {
		goto k
	}
	Q = 1
l:
	R = 2
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if S == 0 {
		u = R
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+36))
	if T == 0 {
		u = R
		goto e
	}
	U = 2
	am = *(*int32)(unsafe.Add(a, uint32(T+Q<<(uint(U)%32))))
	if am != 0 {
		goto m
	}
	V = U
n:
	u = V
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
o:
	m.StepsLeft = b
	return
f:
	w = 1
	m.StepsLeft = b - 1
	Fn2806(m, w, w)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		x = 0
		l = x
		n = v
		o = h
		p = h
		q = x
		goto c
	}
d:
	m.StepsLeft = b
	return
g:
	if c == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if e == c {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aa&1 != 0 {
		goto p
	}
	C = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(f == c)
	if f == c {
		g = D
		goto b
	}
	if f != 0 {
		C = f
		goto q
	}
	g = D
b:
	E = g
r:
	if E != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[146]))
	k = ad
	goto h
p:
	y = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if y == 0 {
		goto s
	}
	z = y + 1
	i = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = z - 1
	A = 0
	B = base.B2i32(j != A)
	if j == A {
		g = B
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+284))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+i)))
	if ac != c {
		z = j
		i = i + 4
		goto t
	}
	g = B
	goto b
s:
	E = 0
	goto r
i:
	l = F
	n = 9
	o = d
	p = h
	q = 18
	goto c
j:
	H = *(*int32)(unsafe.Add(a, _consts[60]))
	if H != 0 {
		goto u
	}
v:
	I = 0
	m.StepsLeft = b - 1
	Fn4551(m, I, 8408976, I)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	m.StepsLeft = b
	return
u:
	ah = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ai = *(*int32)(unsafe.Add(a, _consts[144]))
	if ah == ai {
		goto o
	}
	goto v
k:
	r = J + 16
	s = 8408171
	K = 3
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if L == N {
		goto x
	}
	P = L - N
y:
	Q = base.B2i32(P != 0)
	goto l
x:
	t = 1
	O = K - t
	if O != 0 {
		r = r + t
		s = s + t
		K = O
		goto w
	}
	P = 0
	goto y
m:
	V = 3
	goto n
}
func Fn5263(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, U, z, V, e, c, W, i, f, X, A, B, j, k, C int32
	var D, Y, Z, E, g, F, h, G, aa, l, ab, H, I, ac, ad, J int32
	var ae, af, n, K, ag, o, p, q, r, s, ah, L, t, N, ai, u int32
	var v, O, P, Q, w, R, S, T, x, aj, ak int32
	d = 0
	y = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != y {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[146]))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if W == 8 {
		goto g
	}
	n = c
h:
	K = 1
	if n == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = 3
	p = K
	q = e
	r = ag + 16
	s = 0
c:
	m.StepsLeft = b - 1
	Fn2807(m, o, p, r, s, q)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b
	return
j:
	L = *(*int32)(unsafe.Add(a, uint32(H)))
	if L != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
f:
	z = 1
	m.StepsLeft = b - 1
	Fn2806(m, z, z)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		o = y
		p = d
		q = d
		r = d
		s = 0
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		l = i
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f == c {
		l = i
		goto e
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if X&1 != 0 {
		goto m
	}
	E = f
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(g == c)
	if g == c {
		h = F
		goto b
	}
	if g != 0 {
		E = g
		goto n
	}
	h = F
b:
	G = h
o:
	if G == 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	l = aa
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(ab-16)))
	if H != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, _consts[60]))
	if I != 0 {
		goto q
	}
r:
	J = 0
	m.StepsLeft = b - 1
	Fn4551(m, J, 8408976, J)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	af = *(*int32)(unsafe.Add(a, _consts[146]))
	n = af
	goto h
m:
	A = *(*int32)(unsafe.Add(a, uint32(f)+268))
	if A == 0 {
		goto s
	}
	B = A + 1
	j = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = B - 1
	C = 0
	D = base.B2i32(k != C)
	if k == C {
		h = D
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+284))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+j)))
	if Z != c {
		B = k
		j = j + 4
		goto t
	}
	h = D
	goto b
s:
	G = 0
	goto o
q:
	ac = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ad = *(*int32)(unsafe.Add(a, _consts[144]))
	if ac == ad {
		goto d
	}
	goto r
i:
	o = 9
	p = K
	q = e
	r = d
	s = 18
	goto c
u:
	N = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if ai == 3 {
		goto v
	}
w:
	T = t + 4
x:
	x = *(*int32)(unsafe.Add(a, uint32(T)))
	if x == 0 {
		goto y
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	Fn5061(m, aj, x, 0, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
k:
	t = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if t != 0 {
		goto u
	}
	goto l
v:
	u = N + 16
	v = 8408171
	O = 3
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if P == Q {
		goto A
	}
	S = P - Q
B:
	if S == 0 {
		T = t
		goto x
	}
	goto w
A:
	w = 1
	R = O - w
	if R != 0 {
		u = u + w
		v = v + w
		O = R
		goto z
	}
	S = 0
	goto B
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
}
func Fn5271(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, h, i, u, v, j, w, x, y, k, z, A int32
	var e, g, B, C, d, D, f, E, l, n, o, F, G, H, I, J int32
	var K, p int32
	_ = J
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if h == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	x = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	k = *(*int32)(unsafe.Add(a, _consts[147]))
	z = *(*int32)(unsafe.Add(a, uint32(k)+20))
	A = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e = A
	g = z * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+84))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C != int32(uint32(D)>>8) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if l&65280 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n&15 != 8 {
		goto h
	}
	o = 0
i:
	if o == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4341(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	J = Fn4453(m, H, I, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	p = 24
	e = e + p
	g = g - p
	goto g
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, _consts[60]))
	if i != 0 {
		goto k
	}
l:
	j = 0
	m.StepsLeft = b - 1
	Fn4551(m, j, 8408976, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = *(*int32)(unsafe.Add(a, _consts[144]))
	if u == v {
		goto b
	}
	goto l
h:
	o = n & 128
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	goto d
}
func Fn5298(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, G, H, d, q, I, J, r, K, L, s, N, t int32
	var u, O, P, f, e, v, Q, R, i, j, S, w, k, x, g, h int32
	var T, y, U, V, z, l, A, n, o, W, X, B, Y, Z, aa, C int32
	var ab, ac, ad, p, ae, af, ag, ah, ai int32
	_, _, _ = Q, Z, af
	D = m.G0
	c = D - 48
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	m.StepsLeft = b - 1
	F = Fn2837(m, E, 8523688, c+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(H-16)))
	if d == 0 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if L&1 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if s == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[129]))
	t = *(*int32)(unsafe.Add(a, uint32(N+s)))
	if t != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	O = Fn2839(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		goto k
	}
	i = v
l:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = *(*int32)(unsafe.Add(a, uint32(j+(S|i)<<2)))
	if w == -1 {
		goto e
	}
	k = w + j
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x == e {
		n = k
		goto f
	}
	g = k
	h = x
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(T != i) != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != U {
		goto g
	}
	m.StepsLeft = b - 1
	V = Fn6131(m, h+16, e+16, y)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		n = g
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto e
	}
	l = z + j
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A != e {
		g = l
		h = A
		goto m
	}
	n = l
f:
	o = n
n:
	if o == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(C)+12)))
	if ab&64 == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn5299(m, d, ah, C, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	q = *(*int32)(unsafe.Add(a, _consts[60]))
	if q != 0 {
		goto q
	}
r:
	r = 0
	m.StepsLeft = b - 1
	Fn4551(m, r, 8408976, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
q:
	I = *(*int32)(unsafe.Add(a, uint32(q)+16))
	J = *(*int32)(unsafe.Add(a, _consts[144]))
	if I == J {
		goto b
	}
	goto r
c:
	f = d + 128
	goto d
i:
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u != 0 {
		f = u
		goto d
	}
	goto j
k:
	m.StepsLeft = b - 1
	Q = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = R
	goto l
e:
	o = 0
	goto n
o:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X + B
	*(*int32)(unsafe.Add(a, uint32(c))) = W + B
	Y = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	Z = Fn2795(m, Y, 0, 8399152, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
p:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	p = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad + p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ac + p
	ae = *(*int32)(unsafe.Add(a, _consts[144]))
	m.StepsLeft = b - 1
	af = Fn2795(m, ae, 0, 8481982, c+p)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5355(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, E, F, p, G, q, H, I, c, h, d, f, J, K, L int32
	var N, e, O, P, r, s, k, l, t, u, Q, R, v, i, w, j int32
	var x, S, y, T, U, V, W, n, X, z, o, A, B, C, Y, Z int32
	D = m.G0
	g = D - 16
	m.G0 = g
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	p = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != p {
		goto g
	}
	I = m.G0
	c = I - 32
	m.G0 = c
	h = g + 12
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	f = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if J != 6 {
		goto h
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	e = Fn4116(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	if d != 0 {
		goto j
	}
	y = e
k:
	if y != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 16
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8458821, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = 0
d:
	m.G0 = c + 32
	if o != 0 {
		goto l
	}
	A = f
	B = p
m:
	C = 0
	m.StepsLeft = b - 1
	Fn2807(m, 1, B, C, C, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
n:
	m.G0 = g + 16
	m.StepsLeft = b
	return
l:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(E-8))) = Z
	goto n
g:
	q = 1
	m.StepsLeft = b - 1
	Fn2806(m, q, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		A = 0
		B = 0
		goto m
	}
a:
	m.StepsLeft = b
	return
e:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	o = z
	goto d
h:
	m.StepsLeft = b - 1
	K = Fn4357(m, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto e
	}
	goto i
c:
	o = 1
	goto d
f:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	n = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W + n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V + n
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8458076, c+n)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
j:
	if e == 0 {
		goto f
	}
	if e == d {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if P&1 != 0 {
		goto o
	}
	v = e
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(i == d)
	if i == d {
		j = w
		goto b
	}
	if i != 0 {
		v = i
		goto p
	}
	j = w
b:
	x = j
q:
	if x == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	y = S
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if r == 0 {
		goto r
	}
	s = r + 1
	k = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = s - 1
	t = 0
	u = base.B2i32(l != t)
	if l == t {
		j = u
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+284))
	R = *(*int32)(unsafe.Add(a, uint32(Q+k)))
	if R != d {
		s = l
		k = k + 4
		goto s
	}
	j = u
	goto b
r:
	x = 0
	goto q
}
func Fn5373(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, d, h, p, i, q, r, s, t, u, f, j, v int32
	var w, x, y, z, A, B, C, D, E, F, k, G, e, H, I, g int32
	var J, K, L int32
	_, _, _, _ = r, x, E, K
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	h = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	i = d - 40
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = q & 16842751
	m.StepsLeft = b - 1
	r = Fn4465(m, h, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if t&1 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d-60)))
	f = *(*int32)(unsafe.Add(a, uint32(d+-64)))
	j = *(*int32)(unsafe.Add(a, uint32(d-56)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if j&65280 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	x = Fn4465(m, w, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn2535(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn4508(m, z, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	E = Fn4465(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d-8)))
	G = *(*int32)(unsafe.Add(a, _consts[148]))
	if k == G {
		g = 1
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&64 != 0 {
		g = 6
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
	g = 262
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	K = Fn4465(m, J, c)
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
d:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
}
func Fn5473(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, o, p, d, q, h, r, s, t, e, i, u, v, w, x int32
	var y, f, z, A, j, B, g, C, D, E, F, G, H, I, J, k int32
	var K, l, L, N int32
	var O int64
	_, _ = u, G
	n = m.G0
	b = n - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if q == -1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d-120)))
	t = *(*int32)(unsafe.Add(a, uint32(d-104)))
	e = 0
	i = b + 80
	m.StepsLeft = c - 1
	u = Fn256(m, s, t, e, 8459861, 11, i, e, e, e)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[60]))
	if w != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	O = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	f = *(*int32)(unsafe.Add(a, uint32(d-28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if z&64 != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	j = 262
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	B = *(*int32)(unsafe.Add(a, uint32(d-24)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int32)(unsafe.Add(a, uint32(d-40)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int32)(unsafe.Add(a, uint32(d-36)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	m.StepsLeft = c - 1
	G = Fn2847(m, l1, F, 5, b, 0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4337(m, b)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if J == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	l = K - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn4610(m, L)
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
c:
	m.StepsLeft = c - 1
	Fn2805(m)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	m.StepsLeft = c
	return
d:
	h = 0
	m.StepsLeft = c - 1
	Fn4551(m, h, 8507004, h)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = c - 1
	Fn4337(m, i)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	j = 6
	goto g
}
func Fn5510(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, d, u, i, v, j, e, k, w, x, y int32
	var z, f, A, B, C, D, E, F, l, G, H, I, J, K, g, L int32
	var N, O, P, n, Q, R, S, T, o, U, V, W, h, X, Y, Z int32
	var aa, ab, ac int32
	_ = X
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	s = Fn2837(m, q, 8526769, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(d-48)))
	if u == -1 {
		goto e
	}
	j = d - 40
	e = d - 24
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(k)+64))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d-96)))
	if f != 0 {
		goto f
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn5343(m, j, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(l)+64))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(d-96)))
	if g != 0 {
		goto i
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+64))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.StepsLeft = b - 1
	S = m.T0[R].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto k
	}
d:
	h = d - 120
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	X = Fn5511(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if Z != ab {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5512(m, h)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	i = 0
	m.StepsLeft = b - 1
	Fn4551(m, i, 8507004, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
c:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn5343(m, j, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
f:
	A = *(*int32)(unsafe.Add(a, uint32(f)+64))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	goto g
i:
	L = *(*int32)(unsafe.Add(a, uint32(g)+64))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto j
k:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(o)+64))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5519(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, f, l, n, x, o, p, d, y, z, A, B, C, q, r int32
	var D, s, g, t, E, F, h, i, j, k, G, H, e, I, J, u int32
	var K, L, N, O, P, Q, v, R, S int32
	_ = R
	w = m.G0
	c = w - 16
	m.G0 = c
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(f)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto f
	}
	p = 9
	d = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch y - 7 {
	case 0:
		q = 1
		goto g
	case 1:
		goto h
	default:
	}
	q = 0
g:
	r = q
i:
	if r == 0 {
		goto j
	}
	if l == 1 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch D - 2 {
	case 0:
		goto k
	case 1:
		s = f
		goto d
	default:
	}
	g = 2
	t = l0 - -64
	m.StepsLeft = b - 1
	E = Fn2819(m, t, c+15, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	h = t
	i = g
	j = p
	k = g
e:
	m.StepsLeft = b - 1
	Fn2807(m, j, i, 0, k, h)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 7 {
		goto l
	}
	m.StepsLeft = b - 1
	O = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if Q != 0 {
		goto m
	}
	v = 3320
n:
	m.StepsLeft = b - 1
	R = Fn5518(m, d, v, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
f:
	n = 1
	m.StepsLeft = b - 1
	Fn2806(m, n, 2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		o = 0
		h = o
		i = o
		j = n
		k = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	B = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	C = Fn4406(m, A, B)
	a = m.M
	b = m.StepsLeft
	r = C
	goto i
j:
	h = d
	i = f
	j = p
	k = 10
	goto e
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(s)
	goto c
k:
	s = 0
	goto d
l:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if I == 1 {
		goto o
	}
	m.StepsLeft = b - 1
	L = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	goto b
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if u&65280 == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
	goto b
m:
	v = 3319
	goto n
}
func Fn5620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, v, w, x, y, z, A, B, C, D, E, F, j int32
	var G, k, H, e, h, I, J, l, n, K, L, N, o, p, O, q int32
	var i, P, Q, R, S, r, f, T, U, V, W, X, Y, g, Z, aa int32
	var ab, ac, ad, d int32
	_ = I
	s = m.G0
	c = s - 32
	m.G0 = c
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if t&8 != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	if A != B {
		goto f
	}
	m.StepsLeft = b - 1
	ac = Fn5631(m, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = ac
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
e:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l1)+108)))
	v = int32(*(*int8)(unsafe.Add(a, uint32(l1)+109)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	m.StepsLeft = b - 1
	x = Fn5630(m, l1, u, v, w, 0, l2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		d = x
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn5612(m, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.StepsLeft = b - 1
	E = Fn2387(m, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e = c + 16
	h = 0
	m.StepsLeft = b - 1
	I = Fn256(m, k, H, l1+104, 8485434, 14, e, h, h, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = -1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if n == 0 {
		d = l
		goto b
	}
	if n != 6 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if V == 0 {
		goto i
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = X + 1
k:
	m.StepsLeft = b - 1
	Fn5612(m, l1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Z&64 == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = g
	m.StepsLeft = b - 1
	Fn4337(m, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = 0
	goto b
g:
	j = -1
	if l2 != 0 {
		d = j
		goto b
	}
	m.StepsLeft = b - 1
	Fn5618(m, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = j
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if o == 10 {
		goto n
	}
	q = e
	i = o
o:
	switch i {
	case 0:
		r = 8464064
		goto d
	default:
	case 2:
		goto p
	case 3:
		goto q
	case 8:
		goto r
	}
	m.StepsLeft = b - 1
	S = Fn2802(m, i)
	a = m.M
	b = m.StepsLeft
	f = S
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 16
	m.StepsLeft = b - 1
	Fn4553(m, 8506493, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = l
	goto b
n:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	q = p + 8
	i = O
	goto o
d:
	f = r
	goto c
q:
	r = 8477836
	goto d
p:
	f = 8481809
	goto c
r:
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	f = R + 16
	goto c
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if W == 0 {
		goto k
	}
	goto j
l:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
	goto m
}
func Fn5628(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, n, b, e, o, p, q, r, s, t, f, u, g, v, w, x int32
	var h, i, y, z, A, j, B, k, l, C, D, E int32
	d = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e-4059))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e-4060))))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	m.StepsLeft = c - 1
	r = Fn2837(m, q, 8522095, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e-4128)))
	if t == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if g != 0 {
		goto d
	}
	h = p
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i != 0 {
		goto f
	}
	j = o
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = e - 4168
	m.StepsLeft = c - 1
	l = Fn5629(m, B, k, 3)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l == -500 {
		goto a
	}
	m.StepsLeft = c - 1
	D = Fn5630(m, k, base.I32_extend8_s(h), base.I32_extend8_s(j), l, l1, 1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
c:
	f = 0
	m.StepsLeft = c - 1
	Fn4551(m, f, 8499515, f)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v == 1 {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		h = x
		goto e
	}
	m.StepsLeft = c - 1
	Fn2810(m, 1, 8441848, 0)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y == 1 {
		A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		j = A
		goto g
	}
	m.StepsLeft = c - 1
	Fn2810(m, 2, 8441848, 0)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5689(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var as, d, g, at, au, av, e, aw, ax, ay, az, c, ad, q, aA, C int32
	var r, aB, aC, D, s, aD, aE, t, f, E, ae, h, i, F, aF, af int32
	var u, G, aG, aH, v, H, aI, aJ, j, I, J, ag, aK, aL, K, L int32
	var ah, aM, aN, N, aO, ai, aP, o, p, aj, aQ, O, P, ak, aR, aS int32
	var Q, R, al, aT, aU, S, aV, am, aW, an, w, aX, T, x, aY, aZ int32
	var U, y, a0, a1, z, k, l, V, a2, ao, A, W, a3, a4, B, X int32
	var a5, a6, n, Y, Z, ap, a7, a8, aa, ab, aq, a9, ba, ac, bb, ar int32
	var bc int32
	_ = ay
	as = m.G0
	d = as - 32
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = d + 28
	m.StepsLeft = a - 1
	au = Fn2837(m, at, 8466404, d+16)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto f
	}
	if au == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if 0 <= e {
		goto r
	}
s:
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	ax = *(*int32)(unsafe.Add(b, _consts[151]))
	m.StepsLeft = a - 1
	ay = Fn2795(m, ax, 0, 8490915, d)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto f
	}
a:
	m.G0 = d + 32
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a
	return
t:
	c = g + -64
	if e == 0 {
		goto u
	}
	f = g - 20
	E = *(*int32)(unsafe.Add(b, uint32(f)))
	if E < e {
		goto v
	}
	if uint32(E) <= uint32(e) {
		goto a
	}
	o = g - 16
	if uint32(E-e) <= uint32(e) {
		goto g
	}
	an = 0
	w = *(*int32)(unsafe.Add(b, uint32(c)+20))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if aX&4 != 0 {
		goto w
	}
	U = 8
	y = an
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == w {
		z = w
		goto b
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(a0+U))))
	if a1 != 0 {
		goto y
	}
	U = U + 24
	y = y + 1
	goto x
r:
	aw = *(*int32)(unsafe.Add(b, uint32(g-40)))
	if uint32(e) < uint32(aw) {
		goto t
	}
	goto s
u:
	ad = 0
	q = *(*int32)(unsafe.Add(b, uint32(c)+20))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if aA&4 != 0 {
		goto z
	}
	D = 8
	s = ad
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s == q {
		t = q
		goto c
	}
	aD = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(aD+D))))
	if aE != 0 {
		goto B
	}
	D = D + 24
	s = s + 1
	goto A
C:
	*(*int32)(unsafe.Add(b, uint32(g-20))) = 0
	goto a
c:
	*(*int32)(unsafe.Add(b, uint32(g-16))) = t
	goto C
z:
	C = 8
	r = ad
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == q {
		t = q
		goto c
	}
	aB = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(aB+C))))
	if aC == 0 {
		C = C + 16
		r = r + 1
		goto D
	}
	t = r
	goto c
B:
	t = s
	goto c
v:
	ae = g - 16
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+20))
	i = *(*int32)(unsafe.Add(b, uint32(ae)))
	if uint32(i) < uint32(h) {
		goto F
	}
	F = i
G:
	aF = *(*int32)(unsafe.Add(b, uint32(c)+8))
	af = aF & 4
	if af != 0 {
		goto H
	}
	v = i
	H = i*24 + 8
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == F {
		goto d
	}
	aI = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aI+H))))
	if aJ != 0 {
		j = v
		goto h
	}
	v = v + 1
	H = H + 24
	goto I
i:
	aO = *(*int32)(unsafe.Add(b, uint32(f)))
	ai = aO + 1
	*(*int32)(unsafe.Add(b, uint32(f))) = ai
	aP = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if ai < aP {
		goto E
	}
	goto a
F:
	F = h
	goto G
d:
	goto i
h:
	if uint32(h) <= uint32(j) {
		goto d
	}
	if af != 0 {
		goto J
	}
	K = j
	L = j*24 + 32
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K == h-1 {
		goto j
	}
	ah = K + 1
	aM = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(aM+L))))
	if aN == 0 {
		K = ah
		L = L + 24
		goto K
	}
	N = ah
k:
	*(*int32)(unsafe.Add(b, uint32(ae))) = N
	goto i
H:
	u = i
	G = i<<4 | 8
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == F {
		goto d
	}
	aG = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(aG+G))))
	if aH != 0 {
		j = u
		goto h
	}
	u = u + 1
	G = G + 16
	goto L
j:
	N = h
	goto k
J:
	I = j
	J = j<<4 + 24
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if I == h-1 {
		goto j
	}
	ag = I + 1
	aK = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(aK+J))))
	if aL == 0 {
		I = ag
		J = J + 16
		goto M
	}
	N = ag
	goto k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	aj = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if uint32(p) < uint32(aj) {
		goto N
	}
O:
	aV = *(*int32)(unsafe.Add(b, uint32(f)))
	am = aV - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = am
	aW = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if aW < am {
		goto g
	}
	goto a
N:
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if aQ&4 != 0 {
		goto P
	}
	Q = p
	R = p*24 - 16
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Q == 0 {
		goto l
	}
	al = Q - 1
	aT = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(aT+R))))
	if aU == 0 {
		Q = al
		R = R - 24
		goto Q
	}
	S = al
m:
	*(*int32)(unsafe.Add(b, uint32(o))) = S
	goto O
l:
	S = aj
	goto m
P:
	O = p
	P = p<<4 - 8
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if O == 0 {
		goto l
	}
	ak = O - 1
	aR = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(aR+P))))
	if aS == 0 {
		O = ak
		P = P - 16
		goto R
	}
	S = ak
	goto m
S:
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	l = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(l) < uint32(k) {
		goto U
	}
	V = l
V:
	a2 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ao = a2 & 4
	if ao != 0 {
		goto W
	}
	B = l
	X = l*24 + 8
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == V {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(a5+X))))
	if a6 != 0 {
		n = B
		goto n
	}
	B = B + 1
	X = X + 24
	goto X
b:
	*(*int32)(unsafe.Add(b, uint32(o))) = z
	goto S
w:
	T = 8
	x = an
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == w {
		z = w
		goto b
	}
	aY = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(aY+T))))
	if aZ == 0 {
		T = T + 16
		x = x + 1
		goto Y
	}
	z = x
	goto b
y:
	z = y
	goto b
o:
	bb = *(*int32)(unsafe.Add(b, uint32(f)))
	ar = bb + 1
	*(*int32)(unsafe.Add(b, uint32(f))) = ar
	bc = *(*int32)(unsafe.Add(b, uint32(d)+28))
	if ar < bc {
		goto T
	}
	goto a
U:
	V = k
	goto V
e:
	goto o
n:
	if uint32(k) <= uint32(n) {
		goto e
	}
	if ao != 0 {
		goto Z
	}
	aa = n
	ab = n*24 + 32
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aa == k-1 {
		goto p
	}
	aq = aa + 1
	a9 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(a9+ab))))
	if ba == 0 {
		aa = aq
		ab = ab + 24
		goto aa
	}
	ac = aq
q:
	*(*int32)(unsafe.Add(b, uint32(o))) = ac
	goto o
W:
	A = l
	W = l<<4 | 8
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == V {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(a3+W))))
	if a4 != 0 {
		n = A
		goto n
	}
	A = A + 1
	W = W + 16
	goto ab
p:
	ac = k
	goto q
Z:
	Y = n
	Z = n<<4 + 24
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y == k-1 {
		goto p
	}
	ap = Y + 1
	a7 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(a7+Z))))
	if a8 == 0 {
		Y = ap
		Z = Z + 16
		goto ac
	}
	ac = ap
	goto q
}
func Fn5692(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, d, t, u, v, j, w, x, y, z, e, f, g int32
	var A, h, i, B, C, D, k, E, l, F, n, G, H, o, I, p int32
	var J, K, L, N, O, P, Q, R, S int32
	_, _, _, _ = C, G, J, R
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	v = *(*int32)(unsafe.Add(a, uint32(d-40)))
	m.StepsLeft = b - 1
	j = Fn4431(m, v<<1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	x = *(*int32)(unsafe.Add(a, uint32(d-56)))
	y = *(*int32)(unsafe.Add(a, uint32(d-48)))
	z = *(*int32)(unsafe.Add(a, uint32(d-44)))
	e = y
	f = j
	g = z
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = c + 16
	m.StepsLeft = b - 1
	J = Fn4465(m, I, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn2535(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn4508(m, L, 1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	R = Fn4465(m, Q, p)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if A != 0 {
		goto f
	}
	o = f
g:
	e = e + (x<<1&8 ^ 24)
	f = o
	g = g - 1
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	C = Fn4465(m, f, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = h + 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if E != 0 {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	G = Fn4465(m, n, k)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = n
	goto g
h:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F + 1
	goto i
}
func Fn5693(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, r, D, E, F, e, n, G, H, I, s, J, t, K, u int32
	var v, j, L, N, f, g, o, O, P, Q, w, R, x, S, y, z int32
	var k, T, U, h, V, W, X, Y, l, Z, aa, ab, ac, ad, ae, d int32
	var p, i, A, af, ag, ah, ai, aj, B, ak, al, q, am, an int32
	_ = ak
	C = m.G0
	c = C - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	E = Fn2837(m, D, 8470412, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G&4 != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = t + (K|n)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == -1 {
		goto c
	}
	j = v + t
	L = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if n == L {
		goto k
	}
l:
	u = j + 12
	goto j
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
m:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if Z&1 != 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+20))
	d = ad
	p = ae
	i = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn2845(m, r, am)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
d:
	X = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	Fn2776(m, X, 8516417, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if O&4 != 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+16))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	y = x + (S|o)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == -1 {
		goto e
	}
	k = z + x
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if o == T {
		goto t
	}
u:
	y = k + 12
	goto s
f:
	goto q
c:
	f = 0
	goto f
i:
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(H) <= uint32(n) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	s = I + 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if J != 0 {
		f = s
		goto f
	}
	goto c
k:
	N = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if N == 0 {
		f = j
		goto f
	}
	goto l
v:
	if base.B2i32(f == 0)|base.B2i32(h == 0) != 0 {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V != 7 {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if W == 7 {
		goto m
	}
	goto d
g:
	goto v
e:
	h = 0
	goto g
r:
	P = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(P) <= uint32(o) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = Q + 16
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if R != 0 {
		h = w
		goto g
	}
	goto e
t:
	U = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if U == 0 {
		h = k
		goto g
	}
	goto u
n:
	aa = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	Fn2776(m, aa, 8414117, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
p:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if A == 0 {
		q = i
		goto h
	}
	if i == 0 {
		q = d
		goto h
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if af != 8 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 10 {
		goto x
	}
	B = d
y:
	m.StepsLeft = b - 1
	ak = Fn5666(m, r+-64, ai, B)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	q = 0
h:
	d = d + (ac<<1&8 ^ 24)
	p = p - 1
	i = q
	goto o
w:
	ag = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	Fn2776(m, ag, 8392751, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
x:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aj + 8
	goto y
}
func Fn5694(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, d, s, t, j, u, v, f, w, x, k, y, z int32
	var A, B, e, g, C, h, D, E, i, F, G, l, H, n, I, o int32
	var J, K, L, N, O int32
	_ = K
	p = m.G0
	c = p - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+56))
	m.StepsLeft = b - 1
	j = m.T0[t].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+24))
	m.StepsLeft = b - 1
	f = Fn4431(m, v+1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4484(m, f, j, 117)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	z = *(*int32)(unsafe.Add(a, uint32(d-56)))
	A = *(*int32)(unsafe.Add(a, uint32(d-48)))
	B = *(*int32)(unsafe.Add(a, uint32(d-44)))
	e = A
	g = B
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	Fn5331(m, N, 8491329, 7, f, c+16)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if C != 0 {
		goto f
	}
g:
	e = e + (z<<1&8 ^ 24)
	g = g - 1
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	D = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn2856(m, c+32, 8467630, 3, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = h + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if H != 0 {
		goto h
	}
i:
	o = c + 32
	m.StepsLeft = b - 1
	Fn2856(m, o, 8475189, 3, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn4465(m, k, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	goto i
}
func Fn5718(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, an, c, ao, k, ap, G, H, I, J, aq, K, ar, as, L, q int32
	var at, g, h, N, au, r, O, P, av, Q, aw, R, S, l, n, T int32
	var s, U, V, ax, W, o, t, X, u, v, e, d, j, Y, ay, az int32
	var aA, aB, aC, aD, aE, aF, f, Z, i, aG, aa, w, aH, ab, x, aI int32
	var ac, y, aJ, ad, z, aK, ae, A, aL, af, ag, aM, B, ah, aN, ai int32
	var aj, p, aO, C, aP, aQ, D, aR, E, aS, aT, aU, F, aV, aW, aX int32
	var ak, aY, aZ, al, a0, a1, a2, a3, a4 int32
	var a5, a6 int64
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4609(m, (am-int32(uint32(an^-1)>>30)&1)<<4+112)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	base.MemoryFill(m, c, int32(0), int32(64))
	k = c - -64
	m.StepsLeft = b - 1
	Fn2624(m, k, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if H == G {
		goto d
	}
	I = k + 32
	J = H << 4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aq&2 == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if K == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, _consts[129]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+K)))
	L = as
p:
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if at != 1 {
		goto q
	}
	l = q
	n = I
	T = J
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(n))) = a6
	s = 16
	U = T - s
	if U != 0 {
		l = l + s
		n = n + s
		T = U
		goto r
	}
d:
	V = 0
	m.StepsLeft = b - 1
	Fn4429(m, c, V, 3554, V)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[153]))
	o = l0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto a
	}
	if o != W {
		goto t
	}
	if l0 == W {
		goto a
	}
	t = 0
	X = l0 + 40
	u = 8469950
	v = 7
	e = 5381
	d = t
	j = t
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = v + j
	if 8 <= uint32(Y) {
		goto v
	}
	i = u - j
	switch Y - 1 {
	case 0:
		goto w
	case 1:
		ae = e
		A = i
		goto f
	case 2:
		goto x
	case 3:
		ac = e
		y = i
		goto g
	case 4:
		goto y
	case 5:
		aa = e
		w = i
		goto h
	case 6:
		goto z
	default:
		B = e
	}
A:
	ah = *(*int32)(unsafe.Add(a, uint32(X)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ai = ah + (aN|B)<<2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == -1 {
		goto C
	}
	p = aj + ah
	aO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aO != B|-2147483648 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if C == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aP != v {
		goto c
	}
	m.StepsLeft = b - 1
	aQ = Fn6131(m, C+16, u, v)
	a = m.M
	b = m.StepsLeft
	if aQ == 0 {
		D = p
		goto i
	}
c:
	ai = p + 12
	goto B
b:
	m.StepsLeft = b
	return 0
e:
	L = l0 + 28
	goto p
q:
	g = q
	h = I
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 4
	au = *(*int32)(unsafe.Add(a, uint32(g+N)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	O = 8
	P = *(*int32)(unsafe.Add(a, uint32(g+O)))
	*(*int32)(unsafe.Add(a, uint32(h+O))) = P
	*(*int32)(unsafe.Add(a, uint32(h+N))) = au
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if P&65280 != 0 {
		goto E
	}
F:
	Q = 12
	aw = *(*int32)(unsafe.Add(a, uint32(g+Q)))
	*(*int32)(unsafe.Add(a, uint32(h+Q))) = aw
	R = 16
	S = g + R
	if S != q+J {
		g = S
		h = h + R
		goto D
	}
	goto d
E:
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
	goto F
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	o = a4
	goto s
a:
	if l1 != 0 {
		goto G
	}
j:
	m.StepsLeft = b
	return k
H:
	if D != 0 {
		goto I
	}
	E = t
J:
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aT = *(*int32)(unsafe.Add(a, _consts[153]))
	if aS == aT {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1 | 3
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a2 | 4
	goto a
v:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[154]))))
	az = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[155]))))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[156]))))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[157]))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[158]))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[159]))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[160]))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[161]))))
	f = 33
	Z = 8
	e = ay + (az+(aA+(aB+(aC+(aD+(aE+(aF+e*f)*f)*f)*f)*f)*f)*f)*f
	d = d + Z
	j = j - Z
	goto u
k:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	B = aM + af*33
	goto A
f:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	af = aL + ae*33
	ag = A + 1
	goto k
l:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	ae = aK + ad*33
	A = z + 1
	goto f
g:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	ad = aJ + ac*33
	z = y + 1
	goto l
m:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	ac = aI + ab*33
	y = x + 1
	goto g
h:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	ab = aH + aa*33
	x = w + 1
	goto m
z:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[161]))))
	aa = aG + e*33
	w = u - j + 1
	goto h
w:
	af = e
	ag = i
	goto k
x:
	ad = e
	z = i
	goto l
y:
	ab = e
	x = i
	goto m
i:
	goto H
C:
	D = 0
	goto i
I:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aR
	goto J
K:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aU != 0 {
		goto L
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if F == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if aV == 0 {
		goto N
	}
O:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX | 1
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if ak == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if aY == 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ | 2
o:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if al == 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if a0 != 0 {
		goto M
	}
	goto a
N:
	aW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aW == 0 {
		goto n
	}
	goto O
G:
	m.StepsLeft = b - 1
	Fn5676(m, c, l1+-64)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	goto j
	goto j
}
func Fn5738(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, i, j, y, z, A, B, e, k, C, D int32
	var E, F, l, n, o, p, q, f, d, r, G, g, s, H, h, I int32
	var J, K, L, N, O int32
	var P int64
	t = m.G0
	c = t - 48
	m.G0 = c
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+43)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 43
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	m.StepsLeft = b - 1
	w = Fn2837(m, v, 8389028, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i - 40
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if y == 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 <= e {
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	Fn2812(m, D, 1, 8490932, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn5722(m, z, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(i-28)))
	l = F & 2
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
	f = n
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 0
	if base.B2i32(d == r)|base.B2i32(e <= f) == r {
		goto l
	}
	if d != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn4337(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	Fn2812(m, N, 1, 8407268, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if e < C {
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
	f = f + 1
	goto k
m:
	P = *(*int64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	if s&65280 != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn4337(m, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
n:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	goto o
}
func Fn5739(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, v, w, x, f, g, d, y, z, A, B, j, k, l, n int32
	var o, h, c, p, i, q, C, D, E, F, G, H, r, I, J, s int32
	var K, L, N, t, O, P, Q int32
	u = m.G0
	e = u - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	m.StepsLeft = b - 1
	w = Fn2837(m, v, 8466404, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= f {
		goto d
	}
e:
	z = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	Fn2812(m, z, 1, 8490932, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	B = *(*int32)(unsafe.Add(a, uint32(g-28)))
	j = B & 2
	k = 0
	if j != 0 {
		goto g
	}
	l = 4
h:
	if j != 0 {
		goto i
	}
	n = 0
j:
	o = d + n
	h = k
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	p = 0
	if base.B2i32(c == p)|base.B2i32(f <= h) == p {
		goto l
	}
	if c != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	Fn2812(m, P, 1, 8407268, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(g-40)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f < y {
		goto f
	}
	goto e
g:
	l = k
	goto h
i:
	n = 4
	goto j
l:
	o = c + l
	h = h + 1
	goto k
m:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != 0 {
		goto n
	}
o:
	if i != 0 {
		goto p
	}
q:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D == c {
		goto r
	}
s:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F == c {
		goto t
	}
u:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H - 1
	r = g - 36
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if c == I {
		goto v
	}
w:
	m.StepsLeft = b - 1
	Fn4337(m, c+8)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = N - 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	goto o
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	goto q
r:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	goto s
t:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	goto u
v:
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = J - 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	if s == 0 {
		goto x
	}
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	goto w
x:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5752(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, z, A, g, l, f, n, o, B, C, D, E, d, F int32
	var G, H, I, p, q, r, s, t, h, e, u, i, j, J, v, K int32
	var k, L, w, N int32
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	m.StepsLeft = b - 1
	z = Fn2837(m, y, 8388985, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 <= g {
		goto c
	}
d:
	B = *(*int32)(unsafe.Add(a, _consts[162]))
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
e:
	if g == o {
		goto f
	}
	m.StepsLeft = b - 1
	d = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l-28)))
	p = I & 2
	q = 0
	if p != 0 {
		goto g
	}
	r = 4
h:
	if p != 0 {
		goto i
	}
	s = 0
j:
	t = G + s
	h = q
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 0
	if base.B2i32(e == u)|base.B2i32(H <= h) == u {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	if v&65280 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = N + 1
	goto b
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = l - 40
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if g <= o {
		goto e
	}
	goto d
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn5722(m, n, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	r = q
	goto h
i:
	s = 4
	goto j
l:
	t = e + r
	h = h + 1
	goto k
m:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	goto n
o:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	goto p
}
func Fn5777(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, x, y, z, p, A, i, f, g, d, c, h, B, C, D int32
	var q, E, F, G, H, r, s, I, j, k, t, u, l, J, n, o int32
	var K, L, N, O, v int32
	w = m.G0
	e = w - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(e))) = e + 12
	m.StepsLeft = a - 1
	y = Fn2837(m, x, 8466404, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if p < 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	f = i - 12
	g = i - 8
	d = i - 16
	c = p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	if c == h {
		goto b
	}
	if h == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = c
	if 0 <= C {
		goto b
	}
	if c == 0 {
		goto h
	}
	if h < c {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = c
	u = 4
	l = c << (uint(u) % 32)
	J = *(*int32)(unsafe.Add(b, uint32(f)))
	n = J + l
	o = h<<(uint(u)%32) - l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	N = Fn4611(m, L, l)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = N
d:
	v = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = -1
	if v != c {
		c = v
		goto f
	}
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
c:
	m.G0 = e + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn2810(m, 1, 8555421, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = a - 1
	Fn5768(m, d, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn5778(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = q
	*(*int32)(unsafe.Add(b, uint32(f))) = q
	goto d
i:
	E = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	F = Fn4615(m, E, c, 16, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = F
	H = *(*int32)(unsafe.Add(b, uint32(d)))
	r = 4
	s = H << (uint(r) % 32)
	I = *(*int32)(unsafe.Add(b, uint32(d)+4))
	j = c<<(uint(r)%32) - s
	k = I + s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		*(*int32)(unsafe.Add(b, uint32(d))) = c
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 1
	t = 16
	j = j - t
	k = k + t
	goto l
k:
	m.StepsLeft = a - 1
	Fn4337(m, n)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = n + 16
	o = o - 16
	goto j
}
func Fn5868(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, ar, c, i, Z, l, as, A, n, at, au, B, o, av, aw, p int32
	var j, C, d, D, ax, aa, q, E, ay, az, r, F, aA, aB, s, ab int32
	var t, u, ac, aC, v, aD, aE, G, aF, aG, H, aH, ad, I, aI, aJ int32
	var aK, aL, aM, aN, ae, aO, af, ag, ah, aP, aQ, J, K, aR, ai, L int32
	var aj, w, x, aS, ak, aT, aU, al, N, am, O, P, aV, e, an, f int32
	var g, Q, aW, ao, y, R, aX, aY, z, S, aZ, a0, h, T, U, ap int32
	var a1, a2, V, W, aq, a3, a4, X, k int32
	_ = aP
	Y = 0
	ar = m.G0
	c = ar - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[163]))
	if i == Y {
		k = Y
		goto a
	}
	Z = 0
	l = *(*int32)(unsafe.Add(a, uint32(i)+20))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if as&4 != 0 {
		goto r
	}
	B = 8
	o = Z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == l {
		p = l
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+B))))
	if aw != 0 {
		goto t
	}
	B = B + 24
	o = o + 1
	goto s
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, _consts[163]))
	C = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if uint32(d) < uint32(C) {
		goto u
	}
	D = d
v:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = ax & 4
	if aa != 0 {
		goto w
	}
	r = d
	F = d*24 + 8
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == D {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+F))))
	if aB != 0 {
		s = r
		goto g
	}
	r = r + 1
	F = F + 24
	goto x
b:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = p
	goto f
r:
	A = 8
	n = Z
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == l {
		p = l
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+16))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+A))))
	if au == 0 {
		A = A + 16
		n = n + 1
		goto y
	}
	p = n
	goto b
t:
	p = o
	goto b
d:
	if t == 0 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+6)))
	if aC&4 == 0 {
		H = ac
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn4596(m)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	base.MemoryCopy(m, v, aE, int32(152))
	G = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if aF&64 != 0 {
		H = v
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aG + 1
	H = v
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aH&64 != 0 {
		goto A
	}
	ad = 262
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad
	I = 0
	aI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	Fn4111(m, H, aI, aJ, I, 1, c+8, I)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, _consts[60]))
	if aL != 0 {
		k = I
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aM&32 == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, _consts[164]))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(aN) <= uint32(int32(uint32(ae-1)>>2)) {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, _consts[129]))
	af = *(*int32)(unsafe.Add(a, uint32(aO+ae)))
	if af != 0 {
		k = af
		goto a
	}
j:
	ag = *(*int32)(unsafe.Add(a, _consts[165]))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto C
	}
	J = ah
D:
	K = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(K+(aR|J)<<2)))
	if ai == -1 {
		goto k
	}
	L = ai + K
	aj = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aj == l1 {
		O = L
		goto l
	}
	w = L
	x = aj
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if base.B2i32(x == 0)|base.B2i32(aS != J) != 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ak != aT {
		goto m
	}
	m.StepsLeft = b - 1
	aU = Fn6131(m, x+16, l1+16, ak)
	a = m.M
	b = m.StepsLeft
	if aU == 0 {
		O = w
		goto l
	}
m:
	al = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if al == -1 {
		goto k
	}
	N = al + K
	am = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if am != l1 {
		w = N
		x = am
		goto E
	}
	O = N
l:
	P = O
F:
	if P != 0 {
		goto G
	}
	e = *(*int32)(unsafe.Add(a, _consts[163]))
	an = c + 28
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(g) < uint32(f) {
		goto H
	}
	Q = g
I:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = aW & 4
	if ao != 0 {
		goto J
	}
	z = g
	S = g*24 + 8
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == Q {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+S))))
	if a0 != 0 {
		h = z
		goto n
	}
	z = z + 1
	S = S + 24
	goto K
u:
	D = C
	goto v
c:
	t = 0
	goto d
g:
	if uint32(C) <= uint32(s) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aa != 0 {
		goto L
	}
	t = ab + s*24
	goto d
w:
	q = d
	E = d<<4 | 8
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == D {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)+16))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+E))))
	if az != 0 {
		s = q
		goto g
	}
	q = q + 1
	E = E + 16
	goto M
L:
	t = ab + s<<4
	goto d
z:
	k = 0
	goto a
i:
	m.StepsLeft = b
	return 0
A:
	ad = 6
	goto B
C:
	m.StepsLeft = b - 1
	aP = Fn4509(m, l1)
	a = m.M
	b = m.StepsLeft
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = aQ
	goto D
k:
	P = 0
	goto F
G:
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	k = aV
	goto a
o:
	goto f
H:
	Q = f
	goto I
e:
	goto o
n:
	if uint32(f) <= uint32(h) {
		goto e
	}
	if ao != 0 {
		goto N
	}
	V = h
	W = h*24 + 32
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == f-1 {
		goto p
	}
	aq = V + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+W))))
	if a4 == 0 {
		V = aq
		W = W + 24
		goto O
	}
	X = aq
q:
	*(*int32)(unsafe.Add(a, uint32(an))) = X
	goto o
J:
	y = g
	R = g<<4 | 8
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == Q {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+R))))
	if aY != 0 {
		h = y
		goto n
	}
	y = y + 1
	R = R + 16
	goto P
p:
	X = f
	goto q
N:
	T = h
	U = h<<4 + 24
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == f-1 {
		goto p
	}
	ap = T + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+U))))
	if a2 == 0 {
		T = ap
		U = U + 16
		goto Q
	}
	X = ap
	goto q
}
func Fn5874(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, T, c, U, w, x, V, i, y, W, X, j, z, A, B, C int32
	var D, E, F, Y, Z, G, H, aa, k, l, I, J, K, n, L, N int32
	var O, ab, ac, P, ad, g, ae, af, d, ag, o, p, ah, ai, f, q int32
	var aj, r, e, s, ak, al, am, an, ao, ap, aq, ar, t, u, as, at int32
	var au, av, aw, ax, Q, ay, R, az, S, h, aA, aB, aC int32
	_ = ae
	v = 0
	T = m.G0
	c = T - 80
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	w = 1
	if U != w {
		goto h
	}
	y = l0 + 48
	m.StepsLeft = b - 1
	W = Fn2832(m, y, c+32, c+12, 0, c+8)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto j
	}
	z = 9
k:
	if j != 0 {
		goto l
	}
	A = 12
m:
	B = y
	C = A
	D = z
	E = j
	F = 1
n:
	m.StepsLeft = b - 1
	Fn2807(m, D, F, E, C, B)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn2833(m, c+12)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G != 0 {
		goto o
	}
	g = 0
	m.StepsLeft = b - 1
	ae = Fn2891(m, c+40, g, g, g, c+12, g)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	d = Fn5871(m, c+32, c+12)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[163]))
	if p == o {
		h = o
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+16))
	f = ai
	q = ah * 24
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		h = o
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if aj == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if ak&4 == 0 {
		goto f
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if al&4 == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if am != an {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ao != ap {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aq != ar {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if t != u {
		goto q
	}
g:
	h = f
e:
	m.StepsLeft = b - 1
	Fn5873(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if h != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
h:
	x = 1
	m.StepsLeft = b - 1
	Fn2806(m, x, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		i = 0
		B = i
		C = i
		D = w
		E = v
		F = i
		goto n
	}
b:
	m.StepsLeft = b
	return
j:
	z = 2
	goto k
l:
	A = 0
	goto m
o:
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aa != 17 {
		goto d
	}
	k = H + 16
	l = 8464362
	I = 17
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if J == K {
		goto t
	}
	N = J - K
u:
	if N != 0 {
		goto d
	}
	O = 0
	m.StepsLeft = b - 1
	Fn5906(m, O, 8192, 8562583, O)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[60]))
	if ac != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[163]))
	if P != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
t:
	n = 1
	L = I - n
	if L != 0 {
		k = k + n
		l = l + n
		I = L
		goto s
	}
	N = 0
	goto u
v:
	m.StepsLeft = b - 1
	Fn4479(m, P)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto w
a:
	S = 24
	f = f + S
	q = q - S
	goto p
q:
	Q = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if Q != ay {
		goto a
	}
	R = 16
	m.StepsLeft = b - 1
	az = Fn6131(m, t+R, u+R, Q)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto g
	}
	goto a
f:
	if r != s {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if as != at {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if au != av {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aw == ax {
		goto g
	}
	goto a
r:
	aB = *(*int32)(unsafe.Add(a, _consts[163]))
	m.StepsLeft = b - 1
	Fn4471(m, aB, h)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn5889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, v, w, i, x, y, T, U, j, V, W, z, A, X, c, Y int32
	var d, k, Z, aa, ab, B, ac, C, ad, D, E, f, ae, af, l, e int32
	var n, ag, ah, ai, F, aj, G, ak, H, I, g, al, am, o, J, h int32
	var K, L, an, p, q, r, N, O, P, s, Q, t, u, R, ao, ap int32
	var aq, ar int32
	switch l0 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
a:
	m.StepsLeft = b
	return
l:
	u = *(*int32)(unsafe.Add(a, _consts[166]))
	R = *(*int32)(unsafe.Add(a, _consts[167]))
	if u == R {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l5)))
	ap = *(*int32)(unsafe.Add(a, _consts[23]))
	aq = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	Fn5890(m, ao, 267, u, R-u, ap, aq, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto f
	}
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	V = *(*int32)(unsafe.Add(a, uint32(j)+16))
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = 1
	A = W<<(uint(z)%32)&8 ^ 24
	X = *(*int32)(unsafe.Add(a, uint32(j)+20))
	c = V + A*(X-z)
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	switch Y - 7 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
g:
	c = c + (0 - A)
	goto m
j:
	if l1 == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l5)))
	v = *(*int32)(unsafe.Add(a, _consts[168]))
	if v == 3 {
		goto p
	}
	w = l1
q:
	if l1 == 291 {
		goto r
	}
	i = l1
s:
	if 1 < uint32(v) {
		goto t
	}
	x = i
u:
	if l1 == 59 {
		goto v
	}
	y = i
w:
	T = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m.StepsLeft = b - 1
	Fn5890(m, S, y, l3, l4, l2, T, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	m.StepsLeft = b
	return
p:
	w = 395
	goto q
r:
	i = w
	goto s
t:
	x = 396
	goto u
v:
	y = x
	goto w
f:
	m.StepsLeft = b
	return
h:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	an = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if an != l4 {
		goto g
	}
	p = 0
	if l4 == p {
		t = p
		goto i
	}
	q = L + 16
	r = l3
	N = l4
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if O == P {
		goto y
	}
	t = O - P
i:
	if t|base.B2i32(h == 0) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	m.StepsLeft = b
	return
o:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	h = J + 32
	K = J + 48
	goto h
n:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	k = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Z&4 != 0 {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = C + (ad|k)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == -1 {
		goto b
	}
	f = E + C
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if k == ae {
		goto B
	}
C:
	D = f + 12
	goto A
D:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	n = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ag&4 != 0 {
		goto E
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = G + (ak|n)<<2
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto c
	}
	g = I + G
	al = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if n == al {
		goto G
	}
H:
	H = g + 12
	goto F
d:
	goto D
b:
	l = 0
	goto d
z:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aa) <= uint32(k) {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = ab + 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if ac != 0 {
		l = B
		goto d
	}
	goto b
B:
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if af == 0 {
		l = f
		goto d
	}
	goto C
I:
	h = l
	K = o
	goto h
e:
	goto I
c:
	o = 0
	goto e
E:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ah) <= uint32(n) {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = ai + 16
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if aj != 0 {
		o = F
		goto e
	}
	goto c
G:
	am = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if am == 0 {
		o = g
		goto e
	}
	goto H
y:
	s = 1
	Q = N - s
	if Q != 0 {
		q = q + s
		r = r + s
		N = Q
		goto x
	}
	t = p
	goto i
}
func Fn5941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, Y, k, Z, z, o, A, l, aa, ab, B, ac, ad, ae, C int32
	var D, af, E, p, q, F, d, c, h, G, ag, ah, ai, aj, ak, al int32
	var am, an, f, H, g, ao, I, r, ap, J, s, aq, K, t, ar, L int32
	var u, as, N, v, at, O, P, au, w, Q, av, R, S, n, aw, x int32
	var ax, ay, T, az, U, i, j, aA, V, W, aB, aC, y int32
	X = m.G0
	e = X - 32
	m.G0 = e
	if l1 != 0 {
		goto n
	}
	o = 1073741824
	A = *(*int32)(unsafe.Add(a, _consts[169]))
	if uint32(A) < uint32(o) {
		C = o
		D = A
		goto c
	}
	l = o
o:
	m.StepsLeft = b - 1
	aa = Fn4622(m, l)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l5 == 8 {
		goto d
	}
	B = -1
	if aa != B {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[170]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+140)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8559438, e+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = B
e:
	m.G0 = e + 32
	m.StepsLeft = b
	return y
f:
	E = *(*int32)(unsafe.Add(a, _consts[36]))
	p = 8406078
	q = 16
	F = 0
	d = 5381
	c = F
	h = F
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = q + h
	if 8 <= uint32(G) {
		goto q
	}
	g = p - h
	switch G - 1 {
	case 0:
		goto r
	case 1:
		N = d
		v = g
		goto g
	case 2:
		goto s
	case 3:
		K = d
		t = g
		goto h
	case 4:
		goto t
	case 5:
		I = d
		r = g
		goto i
	case 6:
		goto u
	default:
		w = d
	}
v:
	Q = *(*int32)(unsafe.Add(a, uint32(E)+16))
	av = *(*int32)(unsafe.Add(a, uint32(E)+12))
	R = Q + (av|w)<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == -1 {
		goto x
	}
	n = S + Q
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aw != w|-2147483648 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ax != q {
		goto b
	}
	m.StepsLeft = b - 1
	ay = Fn6131(m, x+16, p, q)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		T = n
		goto j
	}
b:
	R = n + 12
	goto w
c:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8559514, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	k = Fn134(m, l1, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[169]))
	if uint32(k) <= uint32(z) {
		l = k
		goto o
	}
	if k == -1 {
		goto f
	}
	C = k
	D = z
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, _consts[171])) = l
	y = 0
	goto e
y:
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(az)+20))
	i = *(*int32)(unsafe.Add(a, uint32(U)+12))
	m.StepsLeft = b - 1
	j = Fn4614(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	V = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(j))) = 644245094401
	W = j + 16
	if i != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(i+W))) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, _consts[171])) = aC
	y = V
	goto e
q:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[174]))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[176]))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))))
	f = 33
	H = 8
	d = ag + (ah+(ai+(aj+(ak+(al+(am+(an+d*f)*f)*f)*f)*f)*f)*f)*f
	c = c + H
	h = h - H
	goto p
k:
	au = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	w = au + O*33
	goto v
g:
	at = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	O = at + N*33
	P = v + 1
	goto k
l:
	as = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	N = as + L*33
	v = u + 1
	goto g
h:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	L = ar + K*33
	u = t + 1
	goto l
m:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	K = aq + J*33
	t = s + 1
	goto h
i:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	J = ap + I*33
	s = r + 1
	goto m
u:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))))
	I = ao + d*33
	r = p - h + 1
	goto i
r:
	O = d
	P = g
	goto k
s:
	L = d
	u = g
	goto l
t:
	J = d
	s = g
	goto m
j:
	goto y
x:
	T = 0
	goto j
z:
	base.MemoryCopy(m, W, U+16, i)
	goto A
}
func Fn5962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, x, b, y, z, j, A, B, C, f, k, l, g, D, n, o int32
	var E, F, h, i, p, G, H, I, q, J, r, s, t, u, v, w int32
	var d int64
	_ = H
	e = 0
	x = m.G0
	b = x - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = l2
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l2
	m.StepsLeft = c - 1
	y = Fn5963(m, e, l1, b+280, b+80, b+240)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j & -33
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if A == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C != 0 {
		o = e
		goto d
	}
	f = e
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k - 1 | k
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&8 != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g + D
	n = 0
g:
	if n != 0 {
		h = -1
		i = f
		goto h
	}
	o = f
d:
	m.StepsLeft = c - 1
	E = Fn5963(m, l0, l1, b+280, b+80, b+240)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = E
	i = o
h:
	if i != 0 {
		goto i
	}
	s = h
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = t | j&u
	if t&u != 0 {
		goto k
	}
	v = s
l:
	w = v
m:
	m.G0 = b + 288
	m.StepsLeft = c
	return w
a:
	m.StepsLeft = c
	return 0
b:
	w = -1
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	f = B
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l | 32
	n = -1
	goto g
i:
	p = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = c - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, p)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	if J != 0 {
		goto n
	}
	r = -1
o:
	s = r
	goto j
n:
	r = h
	goto o
k:
	v = -1
	goto l
}
func Fn5973(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var q, b, r, h, f, s, i, t, g int32
	var c, u, v, w, x, j, d, k, l, n, o, p, y, z, A int64
	q = m.G0
	b = q + -64
	m.G0 = b
	m.StepsLeft = e - 1
	r = m.Wasi_snapshot_preview1.Fd_filestat_get(m, l0, b)
	a = m.M
	e = m.StepsLeft
	h = r & 65535
	if h != 0 {
		*(*int32)(unsafe.Add(a, _consts[55])) = h
		g = -1
	} else {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
		u = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l1)+16)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l1))) = w
		*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
		x = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l1)+48)) = x
		*(*int64)(unsafe.Add(a, uint32(l1)+64)) = c
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+100)) = f
		*(*int32)(unsafe.Add(a, uint32(l1)+84)) = f
		j = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		k = base.I64_div_u_s(j, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+104)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+48))
		n = base.I64_div_u_s(l, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+88)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+40))
		p = base.I64_div_u_s(o, d)
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = p
		y = o - p*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(y)
		z = l - n*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(z)
		A = j - k*d
		*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(A)
		*(*int32)(unsafe.Add(a, uint32(l1)+140)) = f
		*(*int64)(unsafe.Add(a, uint32(l1)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l1)+116)) = c
		s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		i = (s - 2) & 255
		if 5 < uint32(i) {
			g = f
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[180])))
			*(*int32)(unsafe.Add(a, uint32(l1+24))) = t
			g = f
		}
	}
	m.G0 = b - -64
	m.StepsLeft = e
	return g
}
func Fn5992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var r, b, h, i, f, s, j, t, g int32
	var c, u, v, w, x, k, d, l, n, o, p, q, y, z, A int64
	r = m.G0
	b = r + -64
	m.G0 = b
	h = -1
	m.StepsLeft = e - 1
	i = Fn5988(m, l0, (l3^h)&1, l1, b)
	a = m.M
	e = m.StepsLeft
	if i != 0 {
		*(*int32)(unsafe.Add(a, _consts[55])) = i
		g = h
	} else {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l2)+24)) = c
		u = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l2)+16)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = w
		*(*int64)(unsafe.Add(a, uint32(l2)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+56)) = c
		x = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l2)+48)) = x
		*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l2)+100)) = f
		*(*int32)(unsafe.Add(a, uint32(l2)+84)) = f
		k = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		l = base.I64_div_u_s(k, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+104)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+48))
		o = base.I64_div_u_s(n, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+88)) = o
		p = *(*int64)(unsafe.Add(a, uint32(b)+40))
		q = base.I64_div_u_s(p, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+72)) = q
		y = p - q*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(y)
		z = n - o*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(z)
		A = k - l*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(A)
		*(*int32)(unsafe.Add(a, uint32(l2)+140)) = f
		*(*int64)(unsafe.Add(a, uint32(l2)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+116)) = c
		s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		j = (s - 2) & 255
		if 5 < uint32(j) {
			g = f
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[181])))
			*(*int32)(unsafe.Add(a, uint32(l2+24))) = t
			g = f
		}
	}
	m.G0 = b - -64
	m.StepsLeft = e
	return g
}
func Fn6019(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, v, w, h, x, y, z, i, j, A, B, k, d, C, D int32
	var l, E, F, G, n, o, H, I, e, J, K, p, L, N, O, q int32
	var r, P, Q, f, R, S, s, T, U, V, t, u, W, X int32
	var Y, Z, aa, ab int64
	_, _, _, _, _, _, _, _ = y, F, N, U, Y, Z, aa, ab
	g = *(*int32)(unsafe.Add(a, _consts[182]))
	if g != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, _consts[183]))
	if d == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if C != D {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n == o {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	Z = m.T0[H].(func(*base.Module, int32, int64, int32) int64)(m, d, base.I64_extend_i32_s(n-o), 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[184]))
	if e == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	K = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if J != K {
		goto j
	}
k:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q == r {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+36))
	m.StepsLeft = b - 1
	aa = m.T0[P].(func(*base.Module, int32, int64, int32) int64)(m, e, base.I64_extend_i32_s(q-r), 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, _consts[185]))
	if f == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	S = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if R != S {
		goto l
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t == u {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	ab = m.T0[W].(func(*base.Module, int32, int64, int32) int64)(m, f, base.I64_extend_i32_s(t-u), 1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn5995(m, l0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v != w {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != j {
		goto p
	}
q:
	k = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if k != 0 {
		c = k
		goto m
	}
	goto g
n:
	h = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, h, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return
p:
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Y = m.T0[A].(func(*base.Module, int32, int64, int32) int64)(m, c, base.I64_extend_i32_s(i-j), 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto q
h:
	l = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, d, l, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto i
j:
	p = 0
	L = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, e, p, p)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto k
l:
	s = 0
	T = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, f, s, s)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6081(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var p, a, g, h, i, j, d int32
	var k, l, q, r, n, o, s, t, e, f, u, v int64
	p = m.G0
	a = p - 80
	m.G0 = a
	if 16384 <= l3 {
		m.StepsLeft = c - 1
		Fn6168(m, a+32, l1, l2, 0, 9222809086901354496)
		b = m.M
		c = m.StepsLeft
		k = *(*int64)(unsafe.Add(b, uint32(a)+40))
		l = *(*int64)(unsafe.Add(b, uint32(a)+32))
		if uint32(l3) < 32767 {
			e = l
			f = k
			d = l3 - 16383
		} else {
			m.StepsLeft = c - 1
			Fn6168(m, a+16, l, k, 0, 9222809086901354496)
			b = m.M
			c = m.StepsLeft
			g = 49149
			if uint32(g) <= uint32(l3) {
				h = g
			} else {
				h = l3
			}
			q = *(*int64)(unsafe.Add(b, uint32(a)+24))
			r = *(*int64)(unsafe.Add(b, uint32(a)+16))
			e = r
			f = q
			d = h - 32766
		}
	} else {
		if -16383 < l3 {
			e = l1
			f = l2
			d = l3
		} else {
			m.StepsLeft = c - 1
			Fn6168(m, a - -64, l1, l2, 0, 32088147345014784)
			b = m.M
			c = m.StepsLeft
			n = *(*int64)(unsafe.Add(b, uint32(a)+72))
			o = *(*int64)(unsafe.Add(b, uint32(a)+64))
			if 4294934644 < uint32(l3) {
				e = o
				f = n
				d = l3 + 16269
			} else {
				m.StepsLeft = c - 1
				Fn6168(m, a+48, o, n, 0, 32088147345014784)
				b = m.M
				c = m.StepsLeft
				i = -48920
				if uint32(l3) <= uint32(i) {
					j = i
				} else {
					j = l3
				}
				s = *(*int64)(unsafe.Add(b, uint32(a)+56))
				t = *(*int64)(unsafe.Add(b, uint32(a)+48))
				e = t
				f = s
				d = j + 32538
			}
		}
	}
	m.StepsLeft = c - 1
	Fn6168(m, a, e, f, 0, base.I64_extend_i32_u(d+16383)<<48)
	b = m.M
	c = m.StepsLeft
	u = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = v
	m.G0 = a + 80
	m.StepsLeft = c
	return
}
func Fn6085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, l, n, o, i, j, p, q, r, d, e, s, t int32
	var u, v, c, k int32
	a = l1
	if l0 == 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
	k = 1
d:
	return k
b:
	return 0
c:
	if uint32(a) <= 127 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, _consts[86]))
	if f != 0 {
		goto f
	}
	g = 28034768
	*(*int32)(unsafe.Add(b, _consts[86])) = g
	h = g
g:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l == 0 {
		goto h
	}
	if uint32(a) <= 2047 {
		goto i
	}
	if base.B2i32(a&-8192 != 57344)&base.B2i32(55296 <= uint32(a)) == 0 {
		goto j
	}
	if uint32(a-65536) <= 1048575 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(b, _consts[55])) = 25
	c = -1
a:
	k = c
	goto d
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
f:
	h = f
	goto g
h:
	if a&-128 != 57216 {
		goto l
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
i:
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(n)
	o = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	c = 2
	goto a
j:
	i = 63
	j = 128
	p = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
	r = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(r)
	c = 3
	goto a
k:
	d = 63
	e = 128
	s = a&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(s)
	t = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
	u = int32(uint32(a)>>6)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(u)
	v = int32(uint32(a)>>12)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
	c = 4
	goto a
}
func Fn6178(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, B, e, o, p, C, q, r, D, E, c, F, f, G, H, I int32
	var J, K, L, i, N, s, t, O, P, Q, g, R, u, v, w, x int32
	var y, z, A, d, S, j, k, l, n, T int32
	h = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto g
	}
	q = l0 + 48
	r = 9
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 10 {
		goto h
	}
	c = q
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 7 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(G) < 2 {
		goto e
	}
	m.StepsLeft = b - 1
	H = Fn4449(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if J&64 != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K - 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if L != 7 {
		goto d
	}
e:
	if o == 1 {
		g = 0
		goto f
	}
	i = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 4 {
		goto j
	}
	t = 2
	m.StepsLeft = b - 1
	O = Fn2822(m, i, e+12, t)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		j = t
		k = i
		l = r
		n = 0
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = Q
f:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	switch g&-9 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 4:
		goto m
	case 5:
		goto n
	}
	if l2 != 0 {
		goto o
	}
	A = 338
p:
	d = A
a:
	m.StepsLeft = b - 1
	Fn4501(m, R, 5, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
q:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2807(m, l, j, 0, n, k)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto q
g:
	p = 1
	m.StepsLeft = b - 1
	Fn2806(m, p, 2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		j = h
		k = h
		l = p
		n = h
		goto c
	}
b:
	m.StepsLeft = b
	return
h:
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	c = E + 8
	goto i
d:
	j = 1
	k = c
	l = r
	n = 6
	goto c
j:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	g = s
	goto f
m:
	if l2 != 0 {
		goto r
	}
	z = 336
s:
	d = z
	goto a
n:
	if g&8 != 0 {
		goto t
	}
	if l2 != 0 {
		goto u
	}
	y = 334
v:
	d = y
	goto a
l:
	if g&8 != 0 {
		goto w
	}
	if l2 != 0 {
		goto x
	}
	w = 330
y:
	d = w
	goto a
k:
	if l2 != 0 {
		goto z
	}
	u = 326
A:
	d = u
	goto a
z:
	u = 325
	goto A
w:
	if l2 != 0 {
		goto B
	}
	v = 328
C:
	d = v
	goto a
B:
	v = 327
	goto C
x:
	w = 329
	goto y
t:
	if l2 != 0 {
		goto D
	}
	x = 332
E:
	d = x
	goto a
D:
	x = 331
	goto E
u:
	y = 333
	goto v
r:
	z = 335
	goto s
o:
	A = 337
	goto p
}
func Fn6181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, y, c, n, z, o, A, B, d, p, e, C, D, E, F, G int32
	var q, r, s, t, H, I, g, u, v, w, h, i, j, k, l, J int32
	var K, x, L, N int32
	_ = L
	f = 0
	y = m.G0
	c = y - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	if n&-2 != 2 {
		goto d
	}
	o = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 10 {
		goto e
	}
	d = o
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p == 7 {
		goto g
	}
	r = p
h:
	if r == 8 {
		goto b
	}
	h = 1
	i = d
	j = 6
	k = 0
	l = 9
c:
	m.StepsLeft = b - 1
	Fn2807(m, l, h, k, j, i)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	m.G0 = c + 80
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn2833(m, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n != 2 {
		goto k
	}
	x = 0
l:
	m.StepsLeft = b - 1
	L = Fn1007(m, c+8, d, x, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto i
d:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		h = 0
		i = f
		j = f
		k = f
		l = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	d = B + 8
	goto f
b:
	s = l0 - -64
	t = c + 56
	m.StepsLeft = b - 1
	H = Fn2832(m, s, c+8, t, 0, c+4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 0 {
		goto m
	}
	u = 12
n:
	v = 2
	if g != 0 {
		goto o
	}
	w = 9
p:
	h = v
	i = s
	j = u
	k = g
	l = w
	goto c
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(C) < 2 {
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn4449(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G - 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 7 {
		goto b
	}
	r = q
	goto h
m:
	u = 0
	goto n
o:
	w = v
	goto p
k:
	x = l0 + 80
	goto l
}
func Fn6200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, k, A, l, n, B, C, d, D, E, F, G, o, p int32
	var q, r, e, s, H, t, u, I, J, f, g, h, i, K, L, j int32
	var v, N, O, P, Q, w, x int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto e
	}
	n = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 9 {
		goto f
	}
g:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[60]))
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
	f = o
	g = q
	h = n
	i = r
b:
	m.StepsLeft = b - 1
	Fn2807(m, g, f, 0, i, h)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	if j == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	P = Fn2388(m, s, l2, 2, c+8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	w = P
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if w != 0 {
		goto o
	}
	x = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto l
q:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = L
	goto c
e:
	k = 2
	m.StepsLeft = b - 1
	Fn2806(m, k, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		l = 0
		f = l
		g = 1
		h = 0
		i = l
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	e = l0 - -64
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto r
	}
	u = 2
	m.StepsLeft = b - 1
	I = Fn2822(m, e, c+12, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto q
	}
	f = u
	g = 9
	h = e
	i = 0
	goto b
f:
	C = *(*int32)(unsafe.Add(a, _consts[59]))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[61]))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == F {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	q = o
	goto i
j:
	r = 0
	goto k
r:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	j = t
	goto c
m:
	v = 0
	m.StepsLeft = b - 1
	N = Fn2388(m, s, l2, v, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = N
	goto n
o:
	x = -1
	goto p
}
func Fn6212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, h, c, r, s, t, i, j, u, v, w, x, y, z, A int32
	var B, C, D, E, k, F, d, G, H, e, I, l, J, n, K, L int32
	var N, o int32
	var f, O, p float64
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + q
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == 3 {
		k = l2
		goto c
	}
	if uint32(h) < 4 {
		k = l3
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r - 3 {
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
		d = l3
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = d
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if I == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	n = J - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto e
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = N
n:
	m.StepsLeft = b
	return o + 28
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = k
	o = l1
	goto n
a:
	d = l2
	goto b
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		d = l3
		goto b
	}
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B == 0 {
		d = l3
		goto b
	}
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4376(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if y == 0 {
		d = l3
		goto b
	}
	goto a
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < uint32(j) {
		goto a
	}
	if j == 0 {
		d = l3
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if u != 48 {
		goto a
	}
	d = l3
	goto b
h:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(f, f) != 0 {
		goto o
	}
	p = f
p:
	if base.F64_eq(p, float64(0)) != 0 {
		d = l3
		goto b
	}
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto a
	}
	d = l3
	goto b
o:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		O = *(*float64)(unsafe.Add(a, uint32(c)))
		p = O
		goto p
	}
e:
	m.StepsLeft = b
	return 0
}
func Fn6213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, h, e, n, o, p, c, q, r, s, i, j, t, u, v, w int32
	var x, y, z, A, B, C, D, d, E, F, f int32
	var g, G, k float64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + l
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e == 3 {
		goto f
	}
	if uint32(e) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q - 3 {
	case 0:
		goto a
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	default:
	}
b:
	d = l2
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = d
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = F
d:
	m.StepsLeft = b
	return f + 28
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+n)+8)) = l3
	f = l1
	goto d
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = l2
	if e != 0 {
		f = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto p
	}
e:
	m.StepsLeft = b
	return 0
a:
	d = l3
	goto c
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 0 {
		goto b
	}
	goto a
o:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	c = B + 8
	goto h
n:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto b
	}
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if w == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn4376(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	if x == 0 {
		goto b
	}
	goto a
k:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < uint32(j) {
		goto a
	}
	if j == 0 {
		d = l2
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if t != 48 {
		goto a
	}
	d = l2
	goto c
j:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(g, g) != 0 {
		goto q
	}
	k = g
r:
	if base.F64_eq(k, float64(0)) != 0 {
		goto b
	}
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	G = *(*float64)(unsafe.Add(a, uint32(c)))
	k = G
	goto r
}
func Fn6239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, Q, R, w, x, S, T, y, U, V, W, z, X, Y, e, n int32
	var Z, f, i, aa, j, ab, A, B, C, o, D, p, g, h, q, ac int32
	var ad, E, F, G, k, l, ae, af, ag, H, d, ah, I, J, K, r int32
	var s, t, u, ai, aj, L, N, v, ak, c, al, am, an, ao, ap, aq int32
	var ar, O int32
	_ = an
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(R-16)))
	if w == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	V = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	z = *(*int32)(unsafe.Add(a, _consts[165]))
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(z)+16))
	e = Y
	n = X * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if Z != 0 {
		goto k
	}
l:
	O = 24
	e = e + O
	n = n - O
	goto j
c:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
i:
	x = *(*int32)(unsafe.Add(a, _consts[60]))
	if x != 0 {
		goto m
	}
n:
	y = 0
	m.StepsLeft = b - 1
	Fn4551(m, y, 8408976, y)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	S = *(*int32)(unsafe.Add(a, uint32(x)+16))
	T = *(*int32)(unsafe.Add(a, _consts[144]))
	if S == T {
		goto c
	}
	goto n
k:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aa = m.G0
	j = aa - 16
	m.G0 = j
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ab != 1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+320))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	C = *(*int32)(unsafe.Add(a, uint32(w)+20))
	o = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if D == o {
		k = C
		l = o
		goto d
	}
	p = B + 1
	g = C
	h = D
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if q == 0 {
		goto p
	}
	if h == q {
		goto e
	}
	m.StepsLeft = b - 1
	ac = Fn6049(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ad = Fn6049(m, q)
	a = m.M
	b = m.StepsLeft
	if ac == ad {
		goto e
	}
	k = g
	l = h
d:
	m.StepsLeft = b - 1
	ae = Fn6049(m, l)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	ag = Fn6049(m, af)
	a = m.M
	b = m.StepsLeft
	if ae-ag != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if d != ah {
		c = i
		goto f
	}
	I = 16
	J = H + I
	K = i + I
	if J == K {
		goto q
	}
	r = J
	s = K
	t = d
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 0 {
		goto s
	}
	u = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[52]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[52]))))
	if L == N {
		r = r + u
		s = s + u
		t = t - u
		goto r
	}
	v = L - N
g:
	if v != 0 {
		c = i
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ak
f:
	if l2 != 0 {
		goto t
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ap&64 == 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn2861(m, l1, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = j + 16
	goto l
w:
	k = F
	l = o
	goto d
p:
	k = g
	l = h
	goto d
e:
	E = 1
	F = g + E
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if G != 0 {
		p = p + E
		g = F
		h = G
		goto o
	}
	goto w
q:
	v = 0
	goto g
s:
	v = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto g
t:
	m.StepsLeft = b - 1
	Fn5018(m, f, j)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	an = Fn4453(m, am, c, j)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
u:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
	goto v
}
func Fn6254(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, R, r, s, S, t, T, y, z, U, V, A, B, u, v, e int32
	var C, D, d, W, f, X, E, F, w, x, G, H, Y, Z, I, g int32
	var J, h, K, aa, L, N, O, P, ab, i, j, k, l, n, ac, o int32
	var p, q, ad, ae, af, ag, Q, ah, ai, aj int32
	_ = ae
	c = 0
	R = m.G0
	r = R - 16
	m.G0 = r
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(s) {
		goto h
	}
	if s == 0 {
		o = c
		p = c
		q = c
		goto b
	}
	t = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if T == 6 {
		goto i
	}
	y = 1
	z = r + 12
	m.StepsLeft = a - 1
	U = Fn2829(m, t, z, y)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		A = z
		goto f
	}
	i = 0
	j = 4
	k = t
	l = y
	n = 9
c:
	m.StepsLeft = a - 1
	Fn2807(m, n, l, i, j, k)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	m.G0 = r + 16
	m.StepsLeft = a
	return
b:
	ad = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	ae = Fn2846(m, l1, ad)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l1)))
	Q = 0
	m.StepsLeft = a - 1
	ah = Fn693(m, ag-8, p, q, Q, o, Q)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto g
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
	goto g
d:
	o = e
	p = u
	q = v
	goto b
h:
	m.StepsLeft = a - 1
	Fn2806(m, 0, 2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		i = 0
		j = c
		k = c
		l = c
		n = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
f:
	B = *(*int32)(unsafe.Add(b, uint32(A)))
	u = B + 16
	v = *(*int32)(unsafe.Add(b, uint32(B)+12))
	if s != 2 {
		goto j
	}
	e = l0 - -64
	C = 0
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if D == 8 {
		goto k
	}
	L = D
l:
	if L&255 == 1 {
		o = C
		p = u
		q = v
		goto b
	}
	N = 0
	O = 2
	P = *(*int32)(unsafe.Add(b, _consts[38]))
	if P == N {
		goto m
	}
	ab = *(*int32)(unsafe.Add(b, uint32(P)+4))
	i = ab + 16
	j = C
	k = e
	l = O
	n = 4
	goto c
i:
	A = t
	goto f
j:
	o = 0
	p = u
	q = v
	goto b
k:
	d = *(*int32)(unsafe.Add(b, _consts[38]))
	if d == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(W)+16))
	if f == d {
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if X&1 != 0 {
		goto n
	}
	I = f
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(I)+8))
	J = base.B2i32(g == d)
	if g == d {
		h = J
		goto e
	}
	if g != 0 {
		I = g
		goto o
	}
	h = J
e:
	K = h
p:
	if K != 0 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	L = aa
	goto l
n:
	E = *(*int32)(unsafe.Add(b, uint32(f)+268))
	if E == 0 {
		goto q
	}
	F = E + 1
	w = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = F - 1
	G = 0
	H = base.B2i32(x != G)
	if x == G {
		h = H
		goto e
	}
	Y = *(*int32)(unsafe.Add(b, uint32(f)+284))
	Z = *(*int32)(unsafe.Add(b, uint32(Y+w)))
	if Z != d {
		F = x
		w = w + 4
		goto r
	}
	h = H
	goto e
q:
	K = 0
	goto p
m:
	i = N
	j = 19
	k = e
	l = O
	n = 9
	goto c
}
func Fn6259(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, E, e, l, F, n, G, o, H, p, q, r, s, I, t, J int32
	var f, K, L, u, N, O, P, d, v, h, Q, R, c, w, x, y int32
	var S, i, j, z, A, B, k, C, D, T, U int32
	var V int64
	g = 0
	E = m.G0
	e = E - 16
	m.G0 = e
	l = 1
	F = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if F != l {
		goto e
	}
	o = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 7 {
		goto f
	}
	p = 6
	q = 9
	r = o
	s = 1
g:
	m.StepsLeft = a - 1
	Fn2807(m, q, s, 0, p, r)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	m.G0 = e + 16
	m.StepsLeft = a
	return
f:
	t = l0 + 16
	J = *(*int32)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = J - 8
	f = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	K = Fn709(m, e+12, f)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(b, uint32(f)+20))
	P = *(*int32)(unsafe.Add(b, uint32(f)+16))
	d = P
	v = g
	h = O
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 0 {
		goto j
	}
	goto d
e:
	n = 1
	m.StepsLeft = a - 1
	Fn2806(m, n, n)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		p = g
		q = l
		r = g
		s = 0
		goto g
	}
b:
	m.StepsLeft = a
	return
h:
	u = 0
	m.StepsLeft = a - 1
	Fn4551(m, u, l1, u)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto d
j:
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if Q&4 != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = R
	w = d + 24
l:
	if c == 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if base.B2i32(x == 0)|base.B2i32(x == 10) != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch y - 4 {
	case 0:
		goto m
	case 1, 2, 3:
		goto c
	case 4:
		goto n
	default:
	}
	if y != 13 {
		goto c
	}
	i = c + 16
	j = 8483235
	z = 13
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A == B {
		goto p
	}
	D = A - B
q:
	if D == 0 {
		goto a
	}
c:
	T = *(*int32)(unsafe.Add(b, uint32(t)))
	m.StepsLeft = a - 1
	Fn715(m, T, c, d)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
a:
	d = w
	v = c
	h = h - 1
	goto i
k:
	c = v
	w = d + 16
	goto l
n:
	V = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if V != 7308901816747256180 {
		goto c
	}
	goto a
m:
	S = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if S != 1702125924 {
		goto c
	}
	goto a
p:
	k = 1
	C = z - k
	if C != 0 {
		i = i + k
		j = j + k
		z = C
		goto o
	}
	D = 0
	goto q
}
