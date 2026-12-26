package p49

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p43"
	"math"
	"unsafe"
)

func Fn176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, d, A, B, h, i, C, q, j, k, l, r, s, t, n int32
	var u, o, D, v, E, F, e, G, H, I, w, J, K, L, N, O int32
	var p, P, Q, x, f, R, S, T, g, U, V, y, W, X, Y int32
	z = m.G0
	c = z - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3 != 0 {
		goto f
	}
	if l4 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if h != l4 {
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e = D
c:
	m.StepsLeft = b - 1
	G = Fn172(m, d, l2, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	if l2 != 0 {
		goto j
	}
	w = e
k:
	J = *(*int32)(unsafe.Add(a, uint32(d)+52))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn173(m, l0, d+48, e, w, l2, int32(uint32(J&8388608)>>23), K&805306368)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if N&16 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(O)+120))
	if p&1 != 0 {
		goto l
	}
	x = p
m:
	f = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	Fn176(m, c+16, f, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if X&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	e = A
	goto c
g:
	e = 0
	goto c
d:
	m.StepsLeft = b - 1
	v = Fn3210(m, l4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if v != 0 {
		e = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8572185, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto b
h:
	i = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != C {
		goto d
	}
	q = 16
	j = 0
	if i == j {
		o = j
		goto e
	}
	k = l4 + q
	l = h + q
	r = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if s == t {
		goto p
	}
	o = s - t
e:
	if o != 0 {
		goto d
	}
	goto i
p:
	n = 1
	u = r - n
	if u != 0 {
		k = k + n
		l = l + n
		r = u
		goto o
	}
	o = j
	goto e
a:
	m.StepsLeft = b
	return
j:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	w = I
	goto k
l:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+p)))
	x = Q
	goto m
n:
	m.StepsLeft = b - 1
	Fn4369(m, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var t, u, v, Y, Z, w, x, y, z, aa, ab, A int64
	var B, ac, C, d, D, l, E, F, G, n, o, ad, H, p, I, e int32
	var q, J, K, ae, f, g, af, h, ag, L, N, c, O, P, Q, R int32
	var S, T, i, r, U, V, W, X, ah, j, s, ai, k int32
	t = 0
	B = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if ac < B {
		k = 0
		goto a
	}
	C = 1
	d = B - C
	D = d << 2
	l = 20
	E = D + l
	F = l0 + E
	G = *(*int32)(unsafe.Add(b, uint32(F)))
	n = l1 + l
	o = n + D
	ad = *(*int32)(unsafe.Add(b, uint32(o)))
	H = ad + C
	p = base.I32_div_u_s(G, H)
	I = l0 + l
	if uint32(G) < uint32(H) {
		h = d
		goto b
	}
	e = I
	q = n
	u = t
	v = t
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int64(*(*uint32)(unsafe.Add(b, uint32(e))))
	Z = int64(*(*uint32)(unsafe.Add(b, uint32(q))))
	w = Z*base.I64_extend_i32_u(p) + v
	x = Y - (u + w&4294967295)
	*(*uint32)(unsafe.Add(b, uint32(e))) = uint32(x)
	J = 4
	y = 32
	K = q + J
	if uint32(K) <= uint32(o) {
		e = e + J
		q = K
		u = int64(uint64(x)>>(uint(y)%64)) & 1
		v = int64(uint64(w) >> (uint(y) % 64))
		goto e
	}
	ae = *(*int32)(unsafe.Add(b, uint32(F)))
	if ae != 0 {
		h = d
		goto b
	}
	f = d
	g = E
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g < 25 {
		goto c
	}
	af = *(*int32)(unsafe.Add(b, uint32(l0+g-4)))
	if af != 0 {
		goto c
	}
	f = f - 1
	g = g - 4
	goto f
a:
	m.StepsLeft = a
	return k
b:
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	N = ag - L
	if N != 0 {
		goto g
	}
	c = L<<2 + 16
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0+c)))
	P = *(*int32)(unsafe.Add(b, uint32(l1+c)))
	if O != P {
		goto i
	}
	R = 4
	if 24 < c+R {
		c = c - R
		goto h
	}
	S = 0
j:
	T = S
k:
	if T < 0 {
		k = p
		goto a
	}
	i = I
	r = n
	z = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int64(*(*uint32)(unsafe.Add(b, uint32(i))))
	ab = int64(*(*uint32)(unsafe.Add(b, uint32(r))))
	A = aa - (z + ab)
	*(*uint32)(unsafe.Add(b, uint32(i))) = uint32(A)
	U = 4
	V = r + U
	if uint32(V) <= uint32(o) {
		i = i + U
		r = V
		z = int64(uint64(A)>>32) & 1
		goto l
	}
	W = p + 1
	X = h<<2 + 20
	ah = *(*int32)(unsafe.Add(b, uint32(l0+X)))
	if ah != 0 {
		k = W
		goto a
	}
	j = X
	s = h
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j < 25 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l0+j-4)))
	if ai != 0 {
		goto d
	}
	j = j - 4
	s = s - 1
	goto m
n:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = f
	h = f
	goto b
c:
	goto n
g:
	S = N
	goto j
i:
	if uint32(O) < uint32(P) {
		goto o
	}
	Q = 1
p:
	T = Q
	goto k
o:
	Q = -1
	goto p
q:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = s
	k = W
	goto a
d:
	goto q
}
func Fn373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, w, l, h, x, f, y, c, i, z, A, B, n, C, o, p int32
	var D, E, F, q, r, G, H, I, g, J, j, K, L, d, k, N int32
	var O, P, s, Q, t, u, R, S, v int32
	if l2 != 0 {
		goto g
	}
	g = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+276))
	if uint32(J) <= uint32(g) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1+g<<2)))
	if j == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(j)+64))
	L = *(*int32)(unsafe.Add(b, uint32(j)+60))
	d = L
	k = K * 24
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(d+8))))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(d+20)))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l5))))
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	Q = *(*int32)(unsafe.Add(b, uint32(s)+4))
	t = int32(uint32(Q) >> 6)
	u = 1
	R = P | t&u
	*(*uint8)(unsafe.Add(b, uint32(l5))) = uint8(R)
	if (l4^t)&u != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn375(m, O, s, l0, 0, l3)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	v = 24
	d = d + v
	k = k - v
	goto i
b:
	m.StepsLeft = a
	return
g:
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+276))
	if uint32(w) <= uint32(e) {
		goto b
	}
	l = e << 2
	h = *(*int32)(unsafe.Add(b, uint32(l1+l)))
	if h == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)+64))
	f = l2 + l
	y = *(*int32)(unsafe.Add(b, uint32(h)+60))
	c = y
	i = x * 24
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(b, uint32(f)))
	if r == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4563(m, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn4975(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = 0
e:
	e = e + 1
	goto j
l:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c+8))))
	if z == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(b, uint32(c+20)))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l5))))
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	C = *(*int32)(unsafe.Add(b, uint32(n)+4))
	o = int32(uint32(C) >> 6)
	p = 1
	D = B | o&p
	*(*uint8)(unsafe.Add(b, uint32(l5))) = uint8(D)
	if (l4^o)&p != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn375(m, A, n, l0, E, l3)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	q = 24
	c = c + q
	i = i - q
	goto k
a:
	m.StepsLeft = a
	return
c:
	g = g + 1
	goto h
}
func Fn384(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, u, v, w, k, x, l, y, n, o, e, z, A, g, h, B int32
	var C, D, f, i, E, c, F, j, p, G, H, I, q, J, r, K int32
	var s, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, t, ah, ai, aj, ak, al, am int32
	_, _, _ = G, ah, al
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u&4 != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = l + (y|l0)<<2
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == -1 {
		goto c
	}
	e = o + l
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l0 == z {
		goto g
	}
h:
	n = e + 12
	goto f
i:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	D = *(*int32)(unsafe.Add(a, uint32(h)+20))
	f = C
	i = D
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn372(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak&-524297 | 8
	m.StepsLeft = b - 1
	al = Fn4562(m, d, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	goto i
c:
	g = 0
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(v) <= uint32(l0) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = w + l0<<4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if x != 0 {
		g = k
		goto d
	}
	goto c
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if A == 0 {
		g = e
		goto d
	}
	goto h
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if E == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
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
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aa = Fn347(m, Y, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 2 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn346(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = f + (B<<1&8 ^ 24)
	i = i - 1
	goto j
n:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = 1
	m.StepsLeft = b - 1
	ah = Fn365(m, ae, af, ag, t, t)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn370(m, Q, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 2 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn371(m, U, V, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	q = c + 160
	J = *(*int32)(unsafe.Add(a, uint32(c)+316))
	r = c + 4
	K = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	s = Fn386(m, q, J, r, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s == 2 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+316))
	O = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn387(m, q, N, r, O, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if p&524288 == 0 {
		goto b
	}
	G = 12715792
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = p << 8 >> 31 & j
	m.StepsLeft = b - 1
	Fn384(m, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		*(*int32)(unsafe.Add(a, _consts[3])) = H
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, d, w, e, x, j, y, k, f, g, h, z, A, l, B int32
	var C, D, n, o, E, i, p, F, G, H, q, r, I, J, K, s int32
	var L, N, O, t, u, P, Q, R int32
	v = m.G0
	c = v - 48
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn392(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn392(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	switch l4 + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	p = 0
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F == 2 {
		goto e
	}
	q = p
	r = p
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4461(m, 64, r, q, 8623844, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		m.G0 = c + 48
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	K = Fn244(m, J, 8560846, 20, 0)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto b
	}
	s = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if L == 2 {
		goto g
	}
	t = s
	u = s
h:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	m.StepsLeft = b - 1
	Fn4461(m, 8192, u, t, 8568094, c+32)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
c:
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(j)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f = y * 24
	g = k
	h = k + 20
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto j
	}
	l = 0
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if B == 2 {
		goto l
	}
	n = 0
	o = 0
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	Fn4461(m, 64, o, n, 8557918, c+16)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
n:
	i = 24
	f = f - i
	g = g + i
	h = h + i
	goto i
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	l = A
	goto k
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	n = D
	o = C
	goto m
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	q = H
	r = G
	goto f
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	t = O
	u = N
	goto h
}
func Fn475(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, w, b, x, j, k, y, d, z, e, l, A, B, f, n, o int32
	var p, q, r, s, t, C, D, E, g, F, u, G, H, I, J, v int32
	var K, h, L int32
	_ = H
	i = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = 1
	if x != j {
		goto e
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 1 {
		goto f
	}
	l = l0 + 48
	m.StepsLeft = c - 1
	A = Fn707(m, l, b+32, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto g
	}
	n = 13
h:
	if f != 0 {
		goto i
	}
	o = 9
j:
	p = l
	q = n
	r = o
	s = f
	t = 1
k:
	m.StepsLeft = c - 1
	Fn672(m, r, t, s, q, p)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	Fn708(m, b+12)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if E == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if u&65280 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
d:
	m.StepsLeft = c - 1
	H = Fn415(m, 12716464, 12716416)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[5])) = v
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[7])) = K
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[6])) = h
	if v&65280 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	goto b
e:
	k = 1
	m.StepsLeft = c - 1
	Fn671(m, k, k)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		d = 0
		p = d
		q = d
		r = j
		s = i
		t = d
		goto k
	}
a:
	m.StepsLeft = c
	return
f:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	goto c
g:
	n = 0
	goto h
i:
	o = 11
	goto j
l:
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	goto b
}
func Fn757(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, d, s, g, t, u, e, v, w, h, i, j, x, y int32
	var c, f, z, k, A, B, C, D, E, F, l, G, H, I, J, K int32
	var L, N, O, P, Q, n, R, S, T, o, U, V, W int32
	_ = I
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if p != 2 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	m.StepsLeft = b - 1
	Fn4569(m, 12620148, 3, d+12)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 16
	m.G0 = d + g
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	u = m.G0
	e = u - g
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	Fn4569(m, v, 158, e+12)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = e + 16
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	j = 24
	x = *(*int32)(unsafe.Add(a, uint32(h)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c = i*j + x - j
	f = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if z == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if A != 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+324))
	C = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if C != y {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn4558(m, D, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	c = c - 24
	f = f - 1
	goto h
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if F == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l != 0 {
		goto i
	}
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if N != 2 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn316(m, O, 2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if Q == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if T != 2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn750(m, o, -1, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn4569(m, V, 262, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	I = m.T0[l].(func(*base.Module, int32, int32) int32)(m, G, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if K == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if L != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, f, o, D, g, E, h, p, F, G, H, I, q, c, r, s int32
	var t, u, i, v, J, K, L, w, N, O, P, Q, x, d, y, z int32
	var j, A, R, S, T, l, U, V, e, W, X, Y, Z, aa, ab, B int32
	var ac, n, ad, ae, af, k int32
	C = m.G0
	f = C - 16
	m.G0 = f
	if l3 == 0 {
		g = l3
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	if o == 0 {
		g = l3
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+76)))
	g = base.B2i32(D != 2)
c:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if E == 92 {
		goto e
	}
	w = l1&-8 + 24
	if g != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	P = Fn4978(m, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = 22
	d = P
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	z = d + 16
	j = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = l0 + j
	if uint32(A) < uint32(l0+l1) {
		goto i
	}
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(z+l1))) = uint8(T)
	l = d
j:
	m.StepsLeft = b - 1
	Fn4738(m, l, 8453710)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	e = m.T0[V].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 14
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	X = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	Y = Fn4536(m, X, e, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aa&64 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	B = ab - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	if Y == 0 {
		goto k
	}
	n = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ad != 2 {
		k = n
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if ae&1 == 0 {
		k = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn149(m, l2, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	k = n
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return k
e:
	h = l1 - 1
	p = h&-8 + 24
	if g != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	H = Fn4978(m, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 22
	c = H
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	s = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = c + 16
	u = l0 + s
	i = r
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u + i
	if uint32(v) < uint32(u+h) {
		goto o
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(t+h))) = uint8(L)
	l = c
	goto j
l:
	m.StepsLeft = b - 1
	F = Fn4928(m, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		q = 150
		c = F
		goto m
	}
a:
	m.StepsLeft = b
	return 0
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(t+i))) = uint8(K)
	i = i + 1
	goto n
f:
	m.StepsLeft = b - 1
	N = Fn4928(m, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	x = 150
	d = N
	goto g
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(z+j))) = uint8(S)
	j = j + 1
	goto h
k:
	k = -1
	goto b
}
func Fn800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, H, g, e, r, h, s, t, d, u, I, J, v, K, L, w int32
	var N, f, x, l, y, O, n, P, z, A, i, Q, B, C, R, S int32
	var T, D, E, j, U, V, W, o, p, q, X, Y, Z, aa, c int32
	var ab, F, G, ac, ad int64
	k = 0
	H = m.G0
	g = H - 16
	m.G0 = g
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == k {
		c = k
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == -1 {
		c = k
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if ab != -1 {
		goto e
	}
	h = 0
f:
	s = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 0
	m.StepsLeft = b - 1
	d = Fn10459(m, s, l1, l2, t)
	a = m.M
	b = m.StepsLeft
	if d <= t {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if D == 0 {
		c = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if E == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	if j == 0 {
		c = d
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if U&1 == 0 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V + d
	W = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	o = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if o == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		c = d
		goto a
	}
	q = 0
	X = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+20))
	m.StepsLeft = b - 1
	Fn3125(m, o, 7, q, q, q, X, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	c = d
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return c
e:
	h = e + 8
	goto f
i:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	s = aa
	goto g
h:
	u = *(*int32)(unsafe.Add(a, _consts[16]))
	if u != 6 {
		i = u
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if I != 1 {
		goto j
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(J)
	v = 6
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = 2
	w = 0
	N = m.G0
	f = N - 16
	m.G0 = f
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	x = -1
	if h == w {
		l = x
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(h)))
	if 2147482 < uint64(F) {
		l = x
		goto d
	}
	G = 1000
	ac = *(*int64)(unsafe.Add(a, uint32(h)+8))
	ad = base.I64_div_s(ac, G)
	l = base.I32_wrap_i64(F*G + ad)
d:
	m.StepsLeft = b - 1
	y = Fn10412(m, f+8, 1, l)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*int16)(unsafe.Add(a, uint32(f)+14)))
	m.G0 = f + 16
	if 0 < y {
		goto l
	}
	n = y
m:
	if n == 0 {
		goto n
	}
	if 0 < n {
		goto i
	}
	z = 27
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	if A == z {
		v = z
		goto k
	}
	i = A
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if Q&1 != 0 {
		c = d
		goto a
	}
	B = 0
	m.StepsLeft = b - 1
	C = Fn824(m, i, B, B)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	m.StepsLeft = b - 1
	Fn3058(m, l0, 0, 2, 1, 54, 8457869, g)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, C)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	c = d
	goto a
j:
	c = 0
	goto a
l:
	n = O
	goto m
n:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(P)
	i = v
	goto c
b:
	m.StepsLeft = b
	return 0
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, A, g, a8, ax, B, ad, C, a9, ay, D, ae, E, ba, af, F int32
	var ag, G, bb, az, aA, h, i, u, aB, bc, H, ah, bd, aC, aD, aE int32
	var aF, ai, aG, aj, o, p, I, aH, be, aI, aJ, aK, v, bf, bg, bh int32
	var w, e, J, bi, K, ak, L, bj, N, al, O, bk, aL, P, am, Q int32
	var bl, aM, j, k, x, bm, R, an, bn, aN, aO, aP, aQ, ao, aR, ap int32
	var q, r, S, aS, bo, aT, aU, y, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, f, T, by, aV, U, aq, V, bz, aW, W, ar, X, bA, as, Y int32
	var at, Z, bB, aX, aY, l, n, z, bC, aa, au, bD, aZ, a0, a1, a2 int32
	var av, a3, aw, s, t, ab, a4, bE, a5, a6, ac, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, d, a7 int32
	c = 0
	A = m.G0
	g = A + -64
	m.G0 = g
	if base.B2i32(l0&3 == c)|base.B2i32(l1 == c) == c {
		goto n
	}
	h = l0
	i = l1
	u = base.B2i32(l1 != c)
f:
	if u == 0 {
		goto i
	}
	aB = 0
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(aB == bc)|base.B2i32(uint32(i) < 4) == aB {
		goto o
	}
	aG = h
	aj = i
p:
	if aj == 0 {
		goto i
	}
	o = aG
	p = aj
c:
	I = o
	aH = p
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if 0 == be {
		goto r
	}
	aI = 1
	aJ = aH - aI
	if aJ != 0 {
		I = I + aI
		aH = aJ
		goto q
	}
i:
	aK = 0
s:
	if aK != 0 {
		goto t
	}
	if uint32(l1) < 2 {
		goto j
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bh != 91 {
		goto j
	}
	w = l0 + 1
	e = l1 - 2
	J = 0
	if base.B2i32(w&3 == J)|base.B2i32(e == J) == J {
		goto u
	}
	j = w
	k = e
	x = base.B2i32(e != J)
g:
	if x == 0 {
		goto k
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(93 == bm)|base.B2i32(uint32(k) < 4) == 0 {
		goto v
	}
	aR = j
	ap = k
w:
	if ap == 0 {
		goto k
	}
	q = aR
	r = ap
d:
	S = q
	aS = r
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if 93 == bo {
		goto y
	}
	aT = 1
	aU = aS - aT
	if aU != 0 {
		S = S + aT
		aS = aU
		goto x
	}
k:
	y = 0
z:
	if y != 0 {
		goto A
	}
B:
	if l3 == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = l0
	m.StepsLeft = a - 1
	bq = Fn4447(m, 0, 8708856, g)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = bq
	d = c
a:
	m.G0 = g - -64
	m.StepsLeft = a
	return d
n:
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if a8 == 0 {
		goto C
	}
	ax = 1
	B = l1 - ax
	ad = 0
	C = l0 + ax
	if base.B2i32(C&3 == ad)|base.B2i32(B == ad) != 0 {
		h = C
		i = B
		u = base.B2i32(B != ad)
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if a9 == 0 {
		o = C
		p = B
		goto c
	}
	ay = 2
	D = l1 - ay
	ae = 0
	E = l0 + ay
	if base.B2i32(E&3 == ae)|base.B2i32(D == ae) != 0 {
		h = E
		i = D
		u = base.B2i32(D != ae)
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if ba == 0 {
		o = E
		p = D
		goto c
	}
	af = 3
	F = l1 - af
	ag = 0
	G = l0 + af
	if base.B2i32(G&af == ag)|base.B2i32(F == ag) != 0 {
		h = G
		i = F
		u = base.B2i32(F != ag)
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bb == 0 {
		o = G
		p = F
		goto c
	}
	az = 4
	aA = l1 - az
	h = l0 + az
	i = aA
	u = base.B2i32(aA != 0)
	goto f
C:
	o = l0
	p = l1
	goto c
o:
	H = h
	ah = i
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = *(*int32)(unsafe.Add(b, uint32(H)))
	aC = bd ^ 0
	aD = -2139062144
	if (16843008-aC|aC)&aD != aD {
		o = H
		p = ah
		goto c
	}
	aE = 4
	aF = H + aE
	ai = ah - aE
	if 3 < uint32(ai) {
		H = aF
		ah = ai
		goto D
	}
	aG = aF
	aj = ai
	goto p
r:
	aK = I
	goto s
t:
	m.StepsLeft = a - 1
	v = Fn4958(m)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf == 0 {
		*(*int64)(unsafe.Add(b, uint32(v)+8)) = 171798691840
		*(*int64)(unsafe.Add(b, uint32(v))) = 94489280513
		base.MemoryCopy(m, v+16, int32(8447560), int32(40))
		*(*int32)(unsafe.Add(b, uint32(l4))) = v
		bg = 0
		*(*uint8)(unsafe.Add(b, uint32(v)+56)) = uint8(bg)
		d = c
		goto a
	}
b:
	m.StepsLeft = a
	return 0
j:
	if l1 == 0 {
		goto l
	}
	f = l1 - 1
	T = 0
	if base.B2i32(l0&3 == T)|base.B2i32(f == T) == T {
		goto E
	}
	l = l0
	n = f
	z = base.B2i32(f != T)
h:
	if z == 0 {
		goto m
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if base.B2i32(58 == bC)|base.B2i32(uint32(n) < 4) == 0 {
		goto F
	}
	a3 = l
	aw = n
G:
	if aw == 0 {
		goto m
	}
	s = a3
	t = aw
e:
	ab = s
	a4 = t
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if 58 == bE {
		goto I
	}
	a5 = 1
	a6 = a4 - a5
	if a6 != 0 {
		ab = ab + a5
		a4 = a6
		goto H
	}
m:
	ac = 0
J:
	if ac == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	bF = Fn812(m, ac+1, l2)
	b = m.M
	a = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if bF == 0 {
		goto K
	}
	m.StepsLeft = a - 1
	bJ = Fn4988(m, l0, ac-l0)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	d = bJ
	goto a
L:
	m.StepsLeft = a - 1
	bs = Fn812(m, y+2, l2)
	b = m.M
	a = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if bs == 0 {
		goto M
	}
	m.StepsLeft = a - 1
	bw = Fn4988(m, w, y+(l0^-1))
	b = m.M
	a = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	d = bw
	goto a
u:
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bi == 93 {
		goto N
	}
	K = e - 1
	ak = 0
	L = l0 + 2
	if base.B2i32(L&3 == ak)|base.B2i32(K == ak) != 0 {
		j = L
		k = K
		x = base.B2i32(K != ak)
		goto g
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bj == 93 {
		q = L
		r = K
		goto d
	}
	N = e - 2
	al = 0
	a7 = 3
	O = l0 + a7
	if base.B2i32(O&a7 == al)|base.B2i32(N == al) != 0 {
		j = O
		k = N
		x = base.B2i32(N != al)
		goto g
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bk == 93 {
		q = O
		r = N
		goto d
	}
	aL = 3
	P = e - aL
	am = 0
	Q = l0 + 4
	if base.B2i32(Q&aL == am)|base.B2i32(P == am) != 0 {
		j = Q
		k = P
		x = base.B2i32(P != am)
		goto g
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bl == 93 {
		q = Q
		r = P
		goto d
	}
	aM = e - 4
	j = l0 + 5
	k = aM
	x = base.B2i32(aM != 0)
	goto g
N:
	q = w
	r = e
	goto d
v:
	R = j
	an = k
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = *(*int32)(unsafe.Add(b, uint32(R)))
	aN = bn ^ 1566399837
	aO = -2139062144
	if (16843008-aN|aN)&aO != aO {
		q = R
		r = an
		goto d
	}
	aP = 4
	aQ = R + aP
	ao = an - aP
	if 3 < uint32(ao) {
		R = aQ
		an = ao
		goto O
	}
	aR = aQ
	ap = ao
	goto w
y:
	y = S
	goto z
A:
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(y)+1)))
	if bp == 58 {
		goto L
	}
	goto B
M:
	if l3 == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = l0
	m.StepsLeft = a - 1
	bu = Fn4447(m, 0, 8708790, A+-48)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = bu
	d = c
	goto a
l:
	if l3 == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+32)) = l0
	m.StepsLeft = a - 1
	bL = Fn4447(m, 0, 8708827, A+-32)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = bL
	d = c
	goto a
E:
	by = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if by == 58 {
		goto P
	}
	aV = 1
	U = f - aV
	aq = 0
	V = l0 + aV
	if base.B2i32(V&3 == aq)|base.B2i32(U == aq) != 0 {
		l = V
		n = U
		z = base.B2i32(U != aq)
		goto h
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if bz == 58 {
		s = V
		t = U
		goto e
	}
	aW = 2
	W = f - aW
	ar = 0
	X = l0 + aW
	if base.B2i32(X&3 == ar)|base.B2i32(W == ar) != 0 {
		l = X
		n = W
		z = base.B2i32(W != ar)
		goto h
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if bA == 58 {
		s = X
		t = W
		goto e
	}
	as = 3
	Y = f - as
	at = 0
	Z = l0 + as
	if base.B2i32(Z&as == at)|base.B2i32(Y == at) != 0 {
		l = Z
		n = Y
		z = base.B2i32(Y != at)
		goto h
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bB == 58 {
		s = Z
		t = Y
		goto e
	}
	aX = 4
	aY = f - aX
	l = l0 + aX
	n = aY
	z = base.B2i32(aY != 0)
	goto h
P:
	s = l0
	t = f
	goto e
F:
	aa = l
	au = n
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = *(*int32)(unsafe.Add(b, uint32(aa)))
	aZ = bD ^ 976894522
	a0 = -2139062144
	if (16843008-aZ|aZ)&a0 != a0 {
		s = aa
		t = au
		goto e
	}
	a1 = 4
	a2 = aa + a1
	av = au - a1
	if 3 < uint32(av) {
		aa = a2
		au = av
		goto Q
	}
	a3 = a2
	aw = av
	goto G
I:
	ac = ab
	goto J
K:
	if l3 == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+48)) = l0
	m.StepsLeft = a - 1
	bH = Fn4447(m, 0, 8708790, A+-16)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = bH
	d = c
	goto a
}
func Fn873(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, W, X, z, n, d, h, Y, Z, aa, e, c, A, B, C, D int32
	var ab, ac, o, p, ad, E, q, F, i, j, ae, G, af, ag, H, r int32
	var I, s, t, ah, ai, aj, J, ak, K, al, L, N, k, am, an, l int32
	var f, ao, ap, O, aq, ar, u, v, P, Q, R, w, S, T, as, at int32
	var au, U, av, aw, ax, g, ay, V, az, aA, aB, aC, x, aD, aE int32
	_, _, _ = ab, as, aw
	y = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	z = y
	n = W
	d = X
	h = y
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		m.StepsLeft = b
		return
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Y&4 != 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = aa
	c = Z
	A = h
	B = d + 24
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C != 7 {
		goto o
	}
	if c != 0 {
		goto p
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ah&4 != 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = K + (al|e)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == -1 {
		goto d
	}
	k = N + K
	am = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if e == am {
		goto s
	}
t:
	L = k + 12
	goto r
m:
	e = h
	c = z
	A = h + 1
	B = d + 16
	goto n
a:
	z = c
	n = n - 1
	d = B
	h = A
	goto l
u:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ay) < 2 {
		goto v
	}
	m.StepsLeft = b - 1
	V = Fn4533(m, g)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aA&64 != 0 {
		x = V
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aB - 1
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	x = aC
f:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn873(m, x, aD)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ap != 0 {
		goto w
	}
x:
	if c != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	aw = Fn4553(m, l0, e, d)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
o:
	if C != 0 {
		goto c
	}
	goto a
g:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ao == 7 {
		goto u
	}
	goto c
p:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		goto z
	}
	o = D
A:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(p+(ad|o)<<2)))
	if E == -1 {
		goto h
	}
	q = E + p
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F == c {
		s = q
		goto i
	}
	i = q
	j = F
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ae != o) != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G != af {
		goto j
	}
	m.StepsLeft = b - 1
	ag = Fn10583(m, j+16, c+16, G)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		s = i
		goto i
	}
j:
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if H == -1 {
		goto h
	}
	r = H + p
	I = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if I != c {
		i = r
		j = I
		goto B
	}
	s = r
i:
	t = s
C:
	if t != 0 {
		f = t
		goto g
	}
	goto c
z:
	m.StepsLeft = b - 1
	ab = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = ac
	goto A
h:
	t = 0
	goto C
D:
	if l == 0 {
		goto c
	}
	f = l
	goto g
e:
	goto D
d:
	l = 0
	goto e
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ai) <= uint32(e) {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = aj + e<<4
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ak != 0 {
		l = J
		goto e
	}
	goto d
s:
	an = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if an == 0 {
		l = k
		goto e
	}
	goto t
w:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
	goto x
y:
	if l0 != 12716056 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar != 7 {
		goto k
	}
	u = c + 16
	v = 8626981
	P = 7
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if Q == R {
		goto F
	}
	T = Q - R
G:
	if T == 0 {
		goto H
	}
k:
	m.StepsLeft = b - 1
	as = Fn4537(m, l0, c, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto a
H:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if au == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = av - 1
	goto a
F:
	w = 1
	S = P - w
	if S != 0 {
		u = u + w
		v = v + w
		P = S
		goto E
	}
	T = 0
	goto G
b:
	m.StepsLeft = b
	return
v:
	x = g
	goto f
}
func Fn939(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.StepsLeft
	b := m.M
	var o, c, G, H, I, d, e, J, p, K, q, L, N, O, r, f int32
	var s, g, h, t, u, v, w, x, i, y, z, A, P, B, C, D int32
	var j, k, Q, E int32
	var F, R, S, l, n int64
	o = 0
	F = 0
	if base.B2i32(l1&3 == F) == o {
		c = o
		goto a
	}
	R = base.I64_rem_s(l1, int64(100))
	if base.B2i32(R == 0) == 0 {
		c = 1
		goto a
	}
	S = base.I64_rem_s(l1, int64(400))
	c = base.B2i32(S == 0)
a:
	G = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch G - 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		n = F
	}
b:
	m.StepsLeft = a
	return n
c:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = (base.I64_extend_i32_u(c&base.B2i32(59 < E)) + base.I64_extend_i32_s(E-1)) * 86400
	goto b
e:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	e = base.I32_wrap_i64(l1 - base.I64_extend_i32_u(base.B2i32(d < 3)))
	J = base.I32_div_s(e, int32(400))
	p = base.I32_rem_s(e, int32(100))
	K = base.I32_div_s(e, int32(-100))
	q = 1
	L = base.I32_rem_s(d+9, int32(12))
	N = base.I32_div_s(base.I32_extend16_s(L*26+24), int32(10))
	O = base.I32_div_s(base.I32_extend8_s(p), int32(4))
	r = 7
	f = base.I32_rem_s(J+p+K<<(uint(q)%32)+base.I32_extend16_s(N+q)+base.I32_extend8_s(O), r)
	if f < 0 {
		goto f
	}
	s = f
g:
	g = I - s
	if g < 0 {
		goto h
	}
	h = g
i:
	t = c*48 + 8830784
	u = 1
	v = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if v <= u {
		goto j
	}
	w = v
k:
	x = w
	i = h * 86400
	y = h
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = x - 1
	if z == 0 {
		goto m
	}
	A = y + 7
	P = *(*int32)(unsafe.Add(b, uint32(t+d<<2-4)))
	if A < P {
		x = z
		i = i + 604800
		y = A
		goto l
	}
m:
	B = d - 1
	C = 0
	if C < B {
		goto n
	}
	D = C
o:
	j = D
	k = t
	l = base.I64_extend_i32_s(i)
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		n = l
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(k)))
	j = j - 1
	k = k + 4
	l = l + base.I64_extend_i32_s(Q*86400)
	goto p
d:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a
	return base.I64_extend_i32_s(H * 86400)
f:
	s = f + r
	goto g
h:
	h = g + 7
	goto i
j:
	w = u
	goto k
n:
	D = B
	goto o
}
func Fn1018(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, f, s, V, t, W, X, k, Y, u, Z, aa, ab, l, v, ac int32
	var w, x, y, z, A, ad, c, ae, B, n, af, g, C, D, o, ag int32
	var E, ah, p, h, ai, aj, ak int32
	var d, F, i, e, G, H, j, I, J, K, L, N, al, O, P, q int64
	var Q, R, S, T, r int64
	_ = aj
	U = m.G0
	f = U - 16
	m.G0 = f
	s = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != s {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = l0 + 48
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Y == 4 {
		goto f
	}
	m.StepsLeft = b - 1
	Z = Fn696(m, k, f+12, 1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		w = 9
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = ab
h:
	if 0 <= l {
		goto i
	}
	v = 1
	m.StepsLeft = b - 1
	Fn679(m, v, 8680064, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = v
g:
	x = w
	y = k
	z = 1
j:
	A = 0
	m.StepsLeft = b - 1
	Fn672(m, x, z, A, A, y)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	c = Fn1006(m, l1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	B = 16
	n = X - B
	af = m.G0
	g = af - B
	m.G0 = g
	d = base.I64_extend_i32_u(l)
	if d == 0 {
		goto k
	}
	F = 0
	i = *(*int64)(unsafe.Add(a, uint32(n)))
	e = 32
	G = int64(uint64(i) >> (uint(e) % 64))
	H = int64(uint64(d) >> (uint(e) % 64))
	j = 4294967295
	I = i & j
	J = d & j
	K = I * J
	L = int64(uint64(K)>>(uint(e)%64)) + I*H
	N = J*G + L&j
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = d*F + F*i + G*H + int64(uint64(L)>>(uint(e)%64)) + int64(uint64(N)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(g))) = K&j | N<<(uint(e)%64)
	D = 13
	al = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if al != 0 {
		h = D
		goto c
	}
	O = d * i
	P = int64(*(*uint32)(unsafe.Add(a, uint32(n)+8)))
	q = 1000000000
	Q = base.I64_div_u_s(d, q)
	R = P * (d - Q*q)
	S = base.I64_div_u_s(R, q)
	T = S + Q*P
	if uint64(T^-1) < uint64(O) {
		h = D
		goto c
	}
	r = T + O
	o = base.I32_wrap_i64(R - S*1000000000)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if 9223372035 < uint64(r) {
		goto l
	}
	if 999999999 < uint32(o) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	E = 0
	ah = (base.B2i32(o != E) | base.B2i32(r != 0)) & ag
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ah)
	p = E
d:
	h = p
c:
	m.G0 = g + 16
	if h != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	aj = Fn1007(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
e:
	t = 1
	m.StepsLeft = b - 1
	Fn671(m, t, t)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		x = s
		y = 0
		z = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	l = u
	goto h
k:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(C)
	h = 0
	goto c
l:
	p = 10
	goto d
m:
	p = 11
	goto d
n:
	m.StepsLeft = b - 1
	Fn1002(m, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1056(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var b, c, x, y, z, l, A, n, f, o, p, g, h, i, e, q int32
	var j, k int32
	var r, s, t, u, B, C, D, E, F, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, v, w, ag, ah int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if x != 3 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if y != 3 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+64))
	l = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(f == 0)|base.B2i32(f != o) != 0 {
		j = f
		k = o
		goto e
	}
	p = 1
	g = l + p
	h = n + p
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if e == 0 {
		j = e
		k = i
		goto e
	}
	q = 1
	if e == i {
		g = g + q
		h = h + q
		goto h
	}
	j = e
	k = i
e:
	if j-k != 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	if s < r {
		goto a
	}
	if r != s {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if u < t {
		goto a
	}
	if t != u {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(c)+16))
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if C < B {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(c)+16))
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if D == E {
		goto i
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(c)+16))
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if H != I {
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(c)+24))
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if J != K {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(c)+32))
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if N < L {
		goto a
	}
g:
	O = *(*int64)(unsafe.Add(a, uint32(c)+16))
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if O != P {
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(c)+24))
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if Q != R {
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(c)+32))
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if S != T {
		goto d
	}
	U = *(*int64)(unsafe.Add(a, uint32(c)+40))
	V = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if V < U {
		goto a
	}
d:
	W = *(*int64)(unsafe.Add(a, uint32(c)+16))
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if W != X {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if Y != Z {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if aa != ab {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(c)+40))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if ac != ad {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(c)+48))
	af = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if af < ae {
		goto a
	}
b:
	m.StepsLeft = d
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = 1
	goto b
c:
	v = *(*int64)(unsafe.Add(a, uint32(c)+176))
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if w < v {
		goto a
	}
	if v != w {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if ag <= ah {
		goto b
	}
	goto a
i:
	F = *(*int64)(unsafe.Add(a, uint32(c)+24))
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if G < F {
		goto a
	}
	goto f
	goto f
}
func Fn1092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, ah, ai, aj, ak, al, y, am, c, an, e, ao, f, g, z, A int32
	var B, h, C, D, ap, aq, ar, i, j, E, F, G, k, H, I, as int32
	var at, au, l, n, J, K, L, o, N, O, av, aw, ax, ay, az, p int32
	var q, P, Q, R, r, S, T, aA, s, t, U, V, W, u, X, Y int32
	var aB, Z, aa, v, w, ab, ac, ad, x, ae, af, aC, ag, aD, aE, aF int32
	var aG, aH int64
	d = 0
	ah = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch ah - 3 {
	case 0:
		goto g
	default:
		c = d
	case 2:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 8:
		goto k
	case 13:
		goto l
	case 15:
		goto m
	}
c:
	e = c
f:
	if e == 0 {
		goto a
	}
	switch l2 {
	case 0, 3:
		goto n
	default:
	}
	m.StepsLeft = a - 1
	Fn3233(m, 8571386, l1+16)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	m.StepsLeft = a
	return 12715888
b:
	m.StepsLeft = a
	return l4
a:
	m.StepsLeft = a - 1
	aE = Fn4399(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	m.StepsLeft = a
	return aE
e:
	e = 1
	goto f
m:
	m.StepsLeft = a - 1
	an = Fn10583(m, l1+16, 8540985, 18)
	b = m.M
	a = m.StepsLeft
	e = base.B2i32(an == 0)
	goto f
l:
	y = 16
	m.StepsLeft = a - 1
	am = Fn10583(m, l1+y, 8541004, y)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(am == 0)
	goto c
k:
	m.StepsLeft = a - 1
	al = Fn10583(m, l1+16, 8451868, 11)
	b = m.M
	a = m.StepsLeft
	if al == 0 {
		goto e
	}
	c = d
	goto c
j:
	aG = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if aG == 7809653462537629289 {
		goto e
	}
	c = d
	goto c
g:
	m.StepsLeft = a - 1
	ak = Fn10583(m, l1+16, 8574407, 3)
	b = m.M
	a = m.StepsLeft
	if ak == 0 {
		goto e
	}
	c = d
	goto c
i:
	m.StepsLeft = a - 1
	aj = Fn10583(m, l1+16, 8414415, 7)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto e
	}
	c = d
	goto c
h:
	m.StepsLeft = a - 1
	ai = Fn10583(m, l1+16, 8409814, 5)
	b = m.M
	a = m.StepsLeft
	if ai != 0 {
		c = d
		goto c
	}
	goto e
n:
	ao = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	switch ao - 3 {
	case 0:
		goto o
	default:
		goto a
	case 2:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 8:
		goto s
	case 13:
	case 15:
		goto t
	}
	aa = 16
	v = l1 + aa
	w = 8541004
	ab = aa
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if ac == ad {
		goto v
	}
	af = ac - ad
w:
	if af != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(l0-6))))
	if aC != 0 {
		goto x
	}
	ag = 2
y:
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = ag
	goto b
t:
	s = l1 + 16
	t = 8540985
	U = 18
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if V == W {
		goto A
	}
	Y = V - W
B:
	if Y != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(l0-7))))
	if aB != 0 {
		goto C
	}
	Z = 2
D:
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = Z
	goto b
s:
	p = l1 + 16
	q = 8451868
	P = 11
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if Q == R {
		goto F
	}
	T = Q - R
G:
	if T != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0-12)))
	*(*int32)(unsafe.Add(b, uint32(l4)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l4))) = aA
	goto b
r:
	aH = *(*int64)(unsafe.Add(b, uint32(l1)+16))
	if aH != 7809653462537629289 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l0-16)))
	m.StepsLeft = a - 1
	Fn1241(m, ay, l4)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	goto b
o:
	l = l1 + 16
	n = 8574407
	J = 3
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if K == L {
		goto I
	}
	O = K - L
J:
	if O != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(b, uint32(l0-20)))
	aw = *(*int32)(unsafe.Add(b, uint32(l0-28)))
	m.StepsLeft = a - 1
	Fn1240(m, av, aw, l4)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	goto b
q:
	i = l1 + 16
	j = 8414415
	E = 7
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if F == G {
		goto L
	}
	I = F - G
M:
	if I != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(b, uint32(l0-24)))
	at = *(*int32)(unsafe.Add(b, uint32(l0-28)))
	m.StepsLeft = a - 1
	Fn1240(m, as, at, l4)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	goto b
p:
	f = l1 + 16
	g = 8409814
	z = 5
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if A == B {
		goto O
	}
	D = A - B
P:
	if D != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l0-32)))
	aq = *(*int32)(unsafe.Add(b, uint32(l0-28)))
	m.StepsLeft = a - 1
	Fn1240(m, ap, aq, l4)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	goto b
O:
	h = 1
	C = z - h
	if C != 0 {
		f = f + h
		g = g + h
		z = C
		goto N
	}
	D = 0
	goto P
d:
	m.StepsLeft = a
	return 0
L:
	k = 1
	H = E - k
	if H != 0 {
		i = i + k
		j = j + k
		E = H
		goto K
	}
	I = 0
	goto M
I:
	o = 1
	N = J - o
	if N != 0 {
		l = l + o
		n = n + o
		J = N
		goto H
	}
	O = 0
	goto J
F:
	r = 1
	S = P - r
	if S != 0 {
		p = p + r
		q = q + r
		P = S
		goto E
	}
	T = 0
	goto G
A:
	u = 1
	X = U - u
	if X != 0 {
		s = s + u
		t = t + u
		U = X
		goto z
	}
	Y = 0
	goto B
C:
	Z = 3
	goto D
v:
	x = 1
	ae = ab - x
	if ae != 0 {
		v = v + x
		w = w + x
		ab = ae
		goto u
	}
	af = 0
	goto w
x:
	ag = 3
	goto y
}
func Fn1140(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, f, g, z, j, A, h, B, C, n, o, D, p, E, e int32
	var F, G, H, k, i, I, q, J, r, K, L, s, t, u, N, O int32
	var P, Q, l, v, R, S, w, T, x, U, V, W, c int32
	_ = P
	d = 0
	y = m.G0
	f = y - 16
	m.G0 = f
	m.StepsLeft = b - 1
	g = Fn4501(m, l1, 8541026, 4)
	a = m.M
	b = m.StepsLeft
	if g == d {
		c = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z != 6 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn4501(m, l1, 8545224, 13)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		c = d
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if A != 4 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	h = Fn4501(m, l1, 8550065, 8)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		c = d
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if B != 6 {
		c = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	switch C - 1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		c = d
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
d:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	if s != 0 {
		goto e
	}
	t = 9192484
f:
	m.StepsLeft = b - 1
	u = Fn1102(m, L+16, t)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if u == 0 {
		c = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	P = Fn718(m, f, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	v = 16
	*(*int32)(unsafe.Add(a, uint32(l-v))) = u
	*(*int32)(unsafe.Add(a, uint32(l-20))) = 3
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l-24))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = 0
	m.StepsLeft = b - 1
	U = Fn1124(m, S, w+v, T, x, f, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4647(m, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	c = U
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 16
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	e = Fn4499(m, n+o, D, 8724185, 1, p+o, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = 0
	m.StepsLeft = b - 1
	i = Fn1124(m, G, e+16, H, k, k, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		c = i
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		c = i
		goto a
	}
	if q&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		c = i
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	c = i
	goto a
e:
	t = s
	goto f
}
func Fn1143(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, j, t, u, k, v, w, l, x, y, z, A, h, B int32
	var C, n, d, e, D, o, E, F, G, p, f, g, H, q, I, i int32
	var J, K int32
	var L int64
	_, _, _ = v, z, J
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	j = Fn1104(m, 8402226, 13, s, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if u&64 != 0 {
		goto c
	}
	k = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b - 1
	v = Fn4544(m, l1, 8541026, 4, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+212))
	if x != 0 {
		goto e
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	k = 6
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(l)+216))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	m.StepsLeft = b - 1
	z = Fn4544(m, l1, 8545224, 13, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+216))
	switch B - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
j:
	m.StepsLeft = b - 1
	J = Fn4544(m, l1, 8550065, 8, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto j
h:
	p = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	f = Fn10596(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	q = g + 16
	if f != 0 {
		goto k
	}
l:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(I)
	i = g
	goto b
g:
	L = int64(*(*int32)(unsafe.Add(a, uint32(h)+56)))
	m.StepsLeft = b - 1
	F = Fn1145(m, L)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = F
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(h)+64))
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	d = Fn10596(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if d != 0 {
		goto m
	}
n:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(E)
	i = e
	goto b
m:
	base.MemoryCopy(m, o, n, d)
	goto n
k:
	base.MemoryCopy(m, q, p, f)
	goto l
}
func Fn1177(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, c, g, w, h, x, y, l, z, A, i, B, C, n, D int32
	var E, j, F, G, o, H, I, k, J, K, p, L, N, e, f, q int32
	var r, s, t, O, P, u, Q, R, S, T, U, V int32
	d = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-5) <= 4294967292 {
		goto d
	}
	h = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto e
	}
	l = 1
	m.StepsLeft = b - 1
	z = Fn696(m, h, c+12, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		e = h
		f = l
		goto c
	}
f:
	i = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B == 4 {
		goto g
	}
	n = 2
	m.StepsLeft = b - 1
	D = Fn696(m, i, c+8, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		e = i
		f = n
		goto c
	}
h:
	if g == 2 {
		goto b
	}
	j = l0 + 80
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if F == 4 {
		goto i
	}
	o = 3
	m.StepsLeft = b - 1
	H = Fn696(m, j, c+4, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		e = j
		f = o
		goto c
	}
j:
	if g != 4 {
		goto b
	}
	k = l0 + 96
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if J == 4 {
		goto k
	}
	p = 4
	m.StepsLeft = b - 1
	L = Fn696(m, k, c, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto b
	}
	e = k
	f = p
c:
	q = e
	r = f
	s = 9
l:
	t = 0
	m.StepsLeft = b - 1
	Fn672(m, s, r, t, t, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
m:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	u = Fn1066(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1176(m, c+16, R, S, T, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto m
d:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		q = d
		r = d
		s = 1
		goto l
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	goto b
}
func Fn1188(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn696(m, e, c+12, k)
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
	Fn672(m, n, o, p, p, l)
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
	Fn671(m, i, i)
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
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	Fn682(m, A, 1, 8500368, c)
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
	Fn1133(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1261(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, p, q, v, A, B, k, C, D, l, e, n, w, r, x, o int32
	var s, t, f, E, F, G, g, h, H, y, I, i, J, K, L, N int32
	var c, d, j, O, P, Q, R, z int32
	u = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p) <= 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn671(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn672(m, 1, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if R != 0 {
		goto g
	}
	z = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	m.StepsLeft = b
	return
b:
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if O != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4648(m, j+8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	goto c
j:
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if J != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4648(m, i+8)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 6
	N = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	c = e
	d = n
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if E != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4648(m, f+8)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn10596(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	y = h + 16
	if g != 0 {
		goto m
	}
n:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(g+y))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	c = s
	d = t
	goto b
e:
	n = *(*int32)(unsafe.Add(a, _consts[21]))
	w = *(*int32)(unsafe.Add(a, _consts[22]))
	if w != 0 {
		goto o
	}
	r = 0
p:
	if l == 0 {
		c = e
		d = n
		goto b
	}
	if r == 0 {
		goto j
	}
	x = l
	o = r
	s = e
	t = n
	goto d
q:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if D != 1 {
		goto c
	}
	l = 0
	e = u
	goto e
f:
	if p == 0 {
		goto q
	}
	if p == 2 {
		goto r
	}
	q = 0
s:
	v = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if A != 0 {
		l = v
		e = q
		goto e
	}
	x = v
	o = 8762000
	s = q
	t = u
	goto d
r:
	q = l0 - -64
	goto s
a:
	m.StepsLeft = b
	return
o:
	r = w + 16
	goto p
l:
	m.StepsLeft = b - 1
	Fn778(m, f, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = s
	d = t
	goto b
m:
	base.MemoryCopy(m, y, o, g)
	goto n
k:
	m.StepsLeft = b - 1
	Fn776(m, i)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = e
	d = n
	goto b
i:
	m.StepsLeft = b - 1
	Fn774(m, j, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
g:
	z = 3
	goto h
}
func Fn1264(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, w, c, h, i, x, d, y, j, k, z, A, l, n, o, p int32
	var B, C, e, D, E, q, f, F, G, r, H, I, s, J, K, t int32
	var L, u, v int32
	_ = L
	g = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto f
	}
	if h == 0 {
		goto c
	}
	d = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 4 {
		goto g
	}
	k = 1
	m.StepsLeft = b - 1
	z = Fn696(m, d, c+12, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto h
	}
	l = 9
	n = d
	o = k
i:
	p = 0
	m.StepsLeft = b - 1
	Fn672(m, l, o, p, p, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	v = *(*int32)(unsafe.Add(a, _consts[24]))
	if v == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto b
d:
	if e == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if D != 1 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if E&1 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	if q != 0 {
		goto k
	}
	f = 0
l:
	F = *(*int32)(unsafe.Add(a, _consts[21]))
	if f != 0 {
		goto m
	}
	r = 0
	m.StepsLeft = b - 1
	Fn10345(m, r, 2, 8413637, r)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = C
	goto d
f:
	i = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		l = i
		n = 0
		o = g
		goto i
	}
a:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = j
	goto d
e:
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	if I != 0 {
		goto o
	}
	t = e
p:
	L = 12623948
	u = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = t
	if u != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	f = q + 16
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8692956, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto n
o:
	s = 0
	m.StepsLeft = b - 1
	Fn10345(m, s, 2, 8426336, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = K
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var d, u, v, w, x, f, r, J, j, y, K, k, z, A, B, C int32
	var g, s, L, l, D, N, n, o, h, E, F, G, H, i, t, O int32
	var p, I, P, q, b, c int32
	d = -1
	switch l1 - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		o = 127
		h = 9313872
		goto c
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8, 9, 10:
		goto n
	case 11, 12:
		goto o
	default:
		c = d
	}
b:
	m.StepsLeft = a
	return c
a:
	*(*int32)(unsafe.Add(e, uint32(l2))) = b
	c = 0
	goto b
n:
	if 93 < uint32(l0-32) {
		c = d
		goto b
	}
	b = l0
	goto a
o:
	if l0 == 92 {
		c = d
		goto b
	}
	if 4294967202 <= uint32(l0-126) {
		b = l0
		goto a
	}
	c = d
	goto b
c:
	if uint32(l0) < 128 {
		b = l0
		goto a
	}
	E = 0
	if 65535 < uint32(l0) {
		q = E
		goto d
	}
	F = h
	G = h + o<<2
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G - 4
	i = F
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(H) < uint32(i) {
		q = E
		goto d
	}
	t = 2
	O = base.I32_div_s((H-i)>>(uint(t)%32), t)
	p = i + O<<(uint(t)%32)
	I = int32(*(*uint16)(unsafe.Add(e, uint32(p))))
	if l0 < I {
		F = i
		G = p
		goto p
	}
	if uint32(I) < uint32(l0) {
		goto r
	}
	P = int32(*(*uint8)(unsafe.Add(e, uint32(p)+2)))
	q = P
d:
	if q != 0 {
		b = q
		goto a
	}
	c = d
	goto b
k:
	o = 128
	h = 9314896
	goto c
m:
	o = 128
	h = 9314384
	goto c
l:
	if l0 == 127 {
		c = d
		goto b
	}
	o = 128
	h = 9313360
	goto c
h:
	if base.B2i32(uint32(l0) < 128)|base.B2i32(uint32(l0-160) < 96) != 0 {
		b = l0
		goto a
	}
	z = 0
	if 65535 < uint32(l0) {
		n = z
		goto e
	}
	A = 9313248
	B = 9313356
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = B - 4
	g = A
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(C) < uint32(g) {
		n = z
		goto e
	}
	s = 2
	L = base.I32_div_s((C-g)>>(uint(s)%32), s)
	l = g + L<<(uint(s)%32)
	D = int32(*(*uint16)(unsafe.Add(e, uint32(l))))
	if l0 < D {
		A = g
		B = l
		goto s
	}
	if uint32(D) < uint32(l0) {
		goto u
	}
	N = int32(*(*uint8)(unsafe.Add(e, uint32(l)+2)))
	n = N
e:
	if n != 0 {
		b = n
		goto a
	}
	c = d
	goto b
i:
	if base.B2i32(uint32(l0) < 164)|base.B2i32(uint32(l0-191) < 65) != 0 {
		b = l0
		goto a
	}
	u = 0
	if 65535 < uint32(l0) {
		k = u
		goto f
	}
	v = 9313136
	w = 9313244
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = w - 4
	f = v
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(x) < uint32(f) {
		k = u
		goto f
	}
	r = 2
	J = base.I32_div_s((x-f)>>(uint(r)%32), r)
	j = f + J<<(uint(r)%32)
	y = int32(*(*uint16)(unsafe.Add(e, uint32(j))))
	if l0 < y {
		v = f
		w = j
		goto v
	}
	if uint32(y) < uint32(l0) {
		goto x
	}
	K = int32(*(*uint8)(unsafe.Add(e, uint32(j)+2)))
	k = K
f:
	if k != 0 {
		b = k
		goto a
	}
	c = d
	goto b
j:
	if base.B2i32(l0 == 173)|base.B2i32(uint32(l0) < 161) != 0 {
		b = l0
		goto a
	}
	if l0 == 8470 {
		goto y
	}
	if l0 == 167 {
		goto z
	}
	if base.B2i32(l0 == 1037)|base.B2i32(94 < uint32(l0-1025))|(base.B2i32(l0 == 1104)|base.B2i32(l0 == 1117)) != 0 {
		c = d
		goto b
	}
	b = l0 - 864
	goto a
g:
	if uint32(l0) <= 255 {
		b = l0
		goto a
	}
	c = d
	goto b
y:
	b = 240
	goto a
z:
	b = 253
	goto a
x:
	f = j + 4
	goto w
u:
	g = l + 4
	goto t
r:
	i = p + 4
	goto q
}
func Fn1355(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, G, x, c, g, h, y, i, j, k, e, z, l, n, A, o int32
	var B, H, I, J, K, L, p, q, C, r, s, t, f, D, u, v int32
	var N, O, P, Q, E, R, S, F, T, U int32
	var d int64
	_, _, _, _ = G, H, R, T
	w = 0
	G = 12623920
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(w)
	*(*int32)(unsafe.Add(a, _consts[28])) = 508
	*(*int32)(unsafe.Add(a, _consts[29])) = 8
	*(*int32)(unsafe.Add(a, _consts[30])) = w
	*(*int64)(unsafe.Add(a, _consts[31])) = 0
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(x)
	d = 0
	*(*int64)(unsafe.Add(a, _consts[33])) = d
	*(*int64)(unsafe.Add(a, _consts[34])) = d
	c = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = c
	*(*int32)(unsafe.Add(a, _consts[36])) = c
	*(*int64)(unsafe.Add(a, _consts[37])) = d
	*(*int32)(unsafe.Add(a, _consts[38])) = 1000
	*(*int32)(unsafe.Add(a, _consts[39])) = c
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(c)
	*(*int64)(unsafe.Add(a, _consts[40])) = d
	*(*uint16)(unsafe.Add(a, _consts[41])) = uint16(c)
	*(*int64)(unsafe.Add(a, _consts[42])) = d
	*(*int32)(unsafe.Add(a, _consts[43])) = c
	g = *(*int32)(unsafe.Add(a, _consts[44]))
	if g != 0 {
		goto f
	}
g:
	A = 0
h:
	o = 0
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(o)
	*(*int32)(unsafe.Add(a, _consts[46])) = o
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(A)
	base.MemoryFill(m, int32(12624220), o, int32(40))
	B = *(*int32)(unsafe.Add(a, _consts[48]))
	if B != 0 {
		goto i
	}
j:
	J = *(*int32)(unsafe.Add(a, _consts[49]))
	if J != 0 {
		goto k
	}
l:
	E = *(*int32)(unsafe.Add(a, _consts[50]))
	if E != 0 {
		goto m
	}
n:
	F = *(*int32)(unsafe.Add(a, _consts[51]))
	if F != 0 {
		goto o
	}
c:
	m.StepsLeft = b
	return
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if base.B2i32(h == 0)|base.B2i32(h != y) != 0 {
		l = h
		n = y
		goto d
	}
	i = g + 1
	j = 8646712
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if e == 0 {
		l = e
		n = k
		goto d
	}
	z = 1
	if e == k {
		i = i + z
		j = j + z
		goto p
	}
	l = e
	n = k
d:
	if l-n == 0 {
		A = x
		goto h
	}
	goto g
i:
	m.StepsLeft = b - 1
	H = m.T0[B].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto j
	}
a:
	m.StepsLeft = b
	return
k:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if K != 1 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[54]))
	if L == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[44]))
	if p == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if base.B2i32(q == 0)|base.B2i32(q != C) != 0 {
		u = q
		v = C
		goto e
	}
	r = p + 1
	s = 8616614
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if f == 0 {
		u = f
		v = t
		goto e
	}
	D = 1
	if f == t {
		r = r + D
		s = s + D
		goto q
	}
	u = f
	v = t
e:
	if u-v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1351(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
r:
	O = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = P
	goto l
b:
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	goto r
m:
	m.StepsLeft = b - 1
	R = m.T0[E].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	T = m.T0[F].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, B, c, l, n, C, o, D, i, p, E, F, q, f, G, j int32
	var r, s, H, I, k, t, d, J, K, L, u, N, O, P, Q, R int32
	var S, T, U, V, W, v, w, x, g, X, Y, Z, aa, ab, ac, y int32
	var z, ad, A, h int32
	_ = N
	e = 0
	B = m.G0
	c = B - 4112
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == e {
		h = e
		goto c
	}
	m.StepsLeft = b - 1
	n = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	if l == 47 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[61]))
	i = *(*int32)(unsafe.Add(a, _consts[62]))
	if c == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	E = Fn10596(m, i)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(E+1) {
		goto h
	}
	m.StepsLeft = b - 1
	F = Fn10590(m, c, i)
	a = m.M
	b = m.StepsLeft
	q = F
i:
	f = q
d:
	if f|base.B2i32(l0 == D) == 0 {
		goto j
	}
	if f != 0 {
		goto b
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(P)
b:
	m.StepsLeft = b - 1
	Q = Fn4987(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = Q
	m.StepsLeft = b - 1
	S = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = S
	m.StepsLeft = b - 1
	T = Fn1417(m, c+4104, l0, l4)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto k
	}
	if l1 != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	m.StepsLeft = b - 1
	aa = Fn4988(m, Y, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	y = ac
	z = aa
m:
	m.StepsLeft = b - 1
	Fn4930(m, y)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	A = z
n:
	h = A
c:
	m.G0 = c + 4112
	m.StepsLeft = b
	return h
e:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	goto b
f:
	if 4095 < uint32(l3) {
		h = e
		goto c
	}
	o = l3 + 1
	if o == 0 {
		goto b
	}
	base.MemoryCopy(m, c, l2, o)
	goto b
g:
	m.StepsLeft = b - 1
	p = Fn10592(m, i)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		q = p
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 48
	f = 0
	goto d
h:
	*(*int32)(unsafe.Add(a, _consts[16])) = 68
	f = 0
	goto d
j:
	G = m.G0
	j = G - 16
	m.G0 = j
	m.StepsLeft = b - 1
	r = Fn10440(m, l0, j+12, 29503500, 29503504, 1)
	a = m.M
	b = m.StepsLeft
	s = -1
	if r == s {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, _consts[63]))
	m.StepsLeft = b - 1
	I = Fn10436(m, r, H, 67108864)
	a = m.M
	b = m.StepsLeft
	k = I
p:
	m.G0 = j + 16
	if k != -1 {
		goto q
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(O)
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[16])) = 44
	k = s
	goto p
q:
	t = 4095
	if uint32(t) <= uint32(n) {
		goto r
	}
	d = n
s:
	if l1 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	K = Fn4988(m, l0, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = K
u:
	m.StepsLeft = b - 1
	N = Fn10426(m, k)
	a = m.M
	b = m.StepsLeft
	A = u
	goto n
r:
	d = t
	goto s
t:
	if d != 0 {
		goto v
	}
w:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+d))) = uint8(J)
	u = l1
	goto u
v:
	base.MemoryCopy(m, l1, l0, d)
	goto w
a:
	m.StepsLeft = b
	return 0
k:
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	m.StepsLeft = b - 1
	Fn4930(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = e
	goto c
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	w = 4095
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	if uint32(w) <= uint32(x) {
		goto x
	}
	g = x
y:
	if g != 0 {
		goto z
	}
A:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+g))) = uint8(X)
	y = v
	z = l1
	goto m
x:
	g = w
	goto y
z:
	base.MemoryCopy(m, l1, v, g)
	goto A
}
func Fn1525(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, H, c, n, I, o, J, p, K, q, r, s, t, L, e, d int32
	var N, O, P, u, Q, R, j, S, T, U, v, V, w, W, x, y int32
	var h, X, Y, f, Z, aa, ab, z, ac, ad, ae, af, ag, ah, ai, A int32
	var aj, ak, k, al, am, an, B, ao, C, ap, D, E, i, aq, ar, g int32
	var as, at, au, F, av, aw, ax, ay, az, aA, aB, aC, aD, aE, G, aF int32
	var aG int32
	_, _, _, _, _ = Q, ac, aj, av, aF
	l = 0
	H = m.G0
	c = H - 80
	m.G0 = c
	n = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != n {
		goto h
	}
	p = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 7 {
		goto i
	}
	q = 9
	r = p
	s = 6
	t = 1
j:
	m.StepsLeft = b - 1
	Fn672(m, q, t, 0, s, r)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if N != 2 {
		goto k
	}
	j = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if S&4 != 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = w + (W|j)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == -1 {
		goto c
	}
	h = y + w
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if j == X {
		goto n
	}
o:
	x = h + 12
	goto m
h:
	o = 1
	m.StepsLeft = b - 1
	Fn671(m, o, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		q = n
		r = l
		s = l
		t = 0
		goto j
	}
a:
	m.StepsLeft = b
	return
k:
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = P
	u = 0
	m.StepsLeft = b - 1
	Q = Fn527(m, u, u, 8425940, c - -64)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
p:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn717(m, e, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[64]))
	if ag != 0 {
		goto q
	}
	k = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if al&4 != 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = C + (ap|k)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == -1 {
		goto d
	}
	i = E + C
	aq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if k == aq {
		goto t
	}
u:
	D = i + 12
	goto s
v:
	if f != 0 {
		goto w
	}
x:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	z = 0
	m.StepsLeft = b - 1
	ac = Fn527(m, z, z, 8425940, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
e:
	goto v
c:
	f = 0
	goto e
l:
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(T) <= uint32(j) {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = U + 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if V != 0 {
		f = v
		goto e
	}
	goto c
n:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if Y == 0 {
		f = h
		goto e
	}
	goto o
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Z == 7 {
		goto p
	}
	goto x
q:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	A = 0
	m.StepsLeft = b - 1
	aj = Fn527(m, A, A, 8425940, c+48)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
y:
	ax = *(*int32)(unsafe.Add(a, uint32(e-4)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(e-8)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+16))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, ax, ay)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	G = 0
	m.StepsLeft = b - 1
	aF = Fn527(m, G, G, 8425940, c+32)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
z:
	if g != 0 {
		goto A
	}
g:
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	F = 0
	m.StepsLeft = b - 1
	av = Fn527(m, F, F, 8425940, c+16)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
f:
	goto z
d:
	g = 0
	goto f
r:
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(am) <= uint32(k) {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = an + 16
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if ao != 0 {
		g = B
		goto f
	}
	goto d
t:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ar == 0 {
		g = i
		goto f
	}
	goto u
A:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if as == 7 {
		goto y
	}
	goto g
	goto g
}
func Fn1564(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, i, w, j, x, g, y, k, l, z, A, n, o, p, q int32
	var B, C, c, D, r, s, t, h, e, f, E, u, F int32
	v = m.G0
	d = v - 16
	m.G0 = d
	i = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != i {
		goto e
	}
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 4 {
		goto f
	}
	l = 1
	m.StepsLeft = b - 1
	z = Fn696(m, g, d+12, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto g
	}
	n = l
	o = g
	p = 9
h:
	q = 0
	m.StepsLeft = b - 1
	Fn672(m, p, n, q, q, o)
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
	switch c - 131072 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49:
		goto d
	case 45:
		goto i
	default:
	}
	if base.B2i32(uint32(c-327680) < 4)|base.B2i32(uint32(c-65536) < 2)|(base.B2i32(c == 14)|base.B2i32(c == 262159)) != 0 {
		goto d
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8576128, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = C
	goto c
e:
	j = 1
	m.StepsLeft = b - 1
	Fn671(m, j, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		n = 0
		o = 0
		p = i
		goto h
	}
a:
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	c = k
	goto c
d:
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	if r != 0 {
		goto j
	}
	s = 29503808
	*(*int32)(unsafe.Add(a, _consts[65])) = s
	t = s
k:
	m.StepsLeft = b - 1
	h = Fn10500(m, c, t)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	e = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	u = f + 16
	if e != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(F)
	goto b
j:
	t = r
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	base.MemoryCopy(m, u, h, e)
	goto n
}
func Fn1566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, q, l, r, n, e, o, h, s, t, u, c, f, p, i, v int32
	var w, x, j, d, A, B, C, D, g, E, y, F, k int32
	z = m.G0
	q = z - 256
	m.G0 = q
	l = l0 + 16
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	n = l + r
	if l1&1 == 0 {
		c = l
		goto a
	}
	e = l
	o = r
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto g
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if 32 < uint32(h) {
		c = e
		goto a
	}
	if h&59 == 9 {
		goto c
	}
	s = h - 10
	if int32(1)<<(uint(s)%32)&4194311 != 0 {
		goto h
	}
	t = 0
i:
	if t != 0 {
		goto c
	}
	if h != 0 {
		c = e
		goto a
	}
c:
	u = 1
	e = e + u
	o = o - u
	goto f
a:
	if l1&2 == 0 {
		j = n
		goto d
	}
	f = n
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == c {
		goto j
	}
	p = f - 1
	i = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if uint32(i) <= 32 {
		goto k
	}
l:
	j = f
d:
	d = j - c
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if d == A {
		goto m
	}
	if j == c {
		goto n
	}
	m.StepsLeft = a - 1
	g = Fn4978(m, d&-8+24)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	y = g + 16
	if d != 0 {
		goto p
	}
q:
	F = 0
	*(*uint8)(unsafe.Add(b, uint32(d+y))) = uint8(F)
	k = g
b:
	m.G0 = q + 256
	m.StepsLeft = a
	return k
g:
	c = n
	goto a
h:
	t = base.B2i32(uint32(s) <= 22)
	goto i
j:
	j = c
	goto d
k:
	if i&59 == 9 {
		f = p
		goto e
	}
	v = 0
	w = i - 10
	if int32(1)<<(uint(w)%32)&4194311 != 0 {
		goto r
	}
	x = v
s:
	if base.B2i32(i == v)|x != 0 {
		f = p
		goto e
	}
	goto l
r:
	x = base.B2i32(uint32(w) <= 22)
	goto s
m:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if B&64 != 0 {
		k = l0
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = C + 1
	k = l0
	goto b
n:
	D = *(*int32)(unsafe.Add(b, _consts[23]))
	k = D
	goto b
o:
	m.StepsLeft = a
	return 0
p:
	base.MemoryCopy(m, y, c, d)
	goto q
}
func Fn1590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, af, f, d, c, g, h, ag, D, E, F, G, H, I, ah, J int32
	var q, K, L, N, O, ai, aj, i, j, ak, P, Q, R, S, T, r int32
	var o, s, t, U, p, al, u, V, v, w, am, k, l, W, X, Y int32
	var x, y, z, Z, aa, ab, A, ac, B, ad, e, n, an, ae, ao, ap int32
	C = 0
	af = int32(*(*uint8)(unsafe.Add(b, _consts[66])))
	if af == C {
		goto i
	}
	p = l0 + l1 - 1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(p) < uint32(l0) {
		goto k
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	u = p - 1
	if al == 47 {
		p = u
		goto j
	}
	V = u + 2
	v = u + 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(v) <= uint32(l0) {
		k = l0
		l = V
		goto c
	}
	w = v - 1
	am = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if am != 47 {
		v = w
		goto l
	}
	k = w + 1
	l = V
c:
	W = 0
	X = l - k
	if base.B2i32(l2 == W)|base.B2i32(uint32(X) <= uint32(l3)) == W {
		goto m
	}
	e = X
n:
	m.StepsLeft = a - 1
	n = Fn4978(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(n))) = 94489280513
	ae = n + 16
	if e != 0 {
		goto p
	}
q:
	ao = 0
	*(*uint8)(unsafe.Add(b, uint32(ae+e))) = uint8(ao)
	m.StepsLeft = a
	return n
k:
	ap = *(*int32)(unsafe.Add(b, _consts[23]))
	m.StepsLeft = a
	return ap
i:
	f = l0
	d = l1
	c = l0
	g = C
	h = l0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ag == 0 {
		goto e
	}
	D = 0
	if c == D {
		j = D
		goto f
	}
	if d == 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	F = base.I32_extend8_s(E)
	if 0 <= F {
		goto s
	}
	G = *(*int32)(unsafe.Add(b, _consts[65]))
	if G != 0 {
		goto t
	}
	H = 29503808
	*(*int32)(unsafe.Add(b, _consts[65])) = H
	I = H
u:
	ah = *(*int32)(unsafe.Add(b, uint32(I)))
	if ah == 0 {
		i = 1
		goto b
	}
	J = E - 194
	if 50 < uint32(J) {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(J<<2)+uint32(_consts[67])))
	K = 6
	if base.B2i32(q<<(uint(d*K-K)%32) < 0)&base.B2i32(uint32(d) <= 3) != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	N = int32(uint32(L) >> 3)
	if 7 < uint32(N-16|(N+q>>26)) {
		goto a
	}
	O = L - 128 | q<<6
	if 0 <= O {
		i = 2
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if 63 < uint32(ai-128) {
		goto a
	}
	if 0 <= O<<6 {
		i = 3
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if 63 < uint32(aj-128) {
		goto a
	}
	i = 4
b:
	j = i
f:
	switch j {
	case 0:
		goto d
	case 1:
		goto v
	default:
	}
	if j < 0 {
		goto w
	}
	S = j
x:
	if g != 0 {
		goto y
	}
	T = c
z:
	r = T
	o = S
	s = h
	t = 1
g:
	f = r
	d = d - o
	c = c + o
	g = t
	h = s
	goto r
A:
	if g != 0 {
		goto B
	}
	U = h
C:
	k = f
	l = U
	goto c
d:
	goto A
e:
	if g != 0 {
		goto D
	}
	Q = c
E:
	R = 1
	r = Q
	o = R
	s = h
	t = R
	goto g
v:
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ak != 47 {
		goto e
	}
	if g != 0 {
		goto F
	}
	P = h
G:
	r = f
	o = 1
	s = P
	t = 0
	goto g
a:
	*(*int32)(unsafe.Add(b, _consts[16])) = 25
	i = -1
	goto b
s:
	j = base.B2i32(F != 0)
	goto f
t:
	I = G
	goto u
F:
	P = c
	goto G
D:
	Q = f
	goto E
w:
	S = 1
	goto x
y:
	T = f
	goto z
B:
	U = c
	goto C
m:
	Y = l - l3
	x = 0
	if l3 == x {
		B = x
		goto h
	}
	y = Y
	z = l2
	Z = l3
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aa == ab {
		goto I
	}
	B = aa - ab
h:
	if B != 0 {
		goto J
	}
	ad = Y
K:
	e = ad - k
	goto n
I:
	A = 1
	ac = Z - A
	if ac != 0 {
		y = y + A
		z = z + A
		Z = ac
		goto H
	}
	B = x
	goto h
J:
	ad = l
	goto K
o:
	m.StepsLeft = a
	return 0
p:
	base.MemoryCopy(m, ae, k, e)
	goto q
}
func Fn1602(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var X, bh, au, bi, Y, bj, bk, av, aw, bl, h, Z, bm, bn, ax, ay int32
	var bo, az, aA, aB, aC, aD, aE, bp, B, aF, v, f, d, c, o, C int32
	var bq, D, aa, E, br, F, ab, G, bs, aG, H, ac, I, bt, aH, i int32
	var j, w, aI, bu, J, ad, bv, aJ, aK, aL, aM, ae, aN, af, p, q int32
	var K, aO, bw, aP, aQ, aR, ag, aS, aT, aU, aV, bx, e, r, g, L int32
	var by, aW, N, ah, O, bz, aX, P, ai, Q, bA, aj, R, ak, S, bB int32
	var aY, aZ, k, l, x, a0, bC, T, al, bD, a1, a2, a3, a4, am, a5 int32
	var an, s, t, U, a6, bE, a7, a8, u, bF, ao, ap, aq, a9, ba, bb int32
	var ar, bc, as, bG, y, V, W, at, bH, bd, be, n, z, bI, bJ, bK int32
	var bL, bf, A, bg int32
	X = 0
	bh = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if bh != 2 {
		goto n
	}
	Y = l0 + 48
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if bj == 6 {
		goto o
	}
	av = 1
	m.StepsLeft = a - 1
	aw = Fn689(m, Y, av)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto f
	}
	if aw == 0 {
		az = Y
		aA = av
		goto p
	}
	h = aw
q:
	Z = l0 - -64
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bm == 6 {
		goto r
	}
	ax = 2
	m.StepsLeft = a - 1
	ay = Fn689(m, Z, ax)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto f
	}
	if ay != 0 {
		B = ay
		goto i
	}
	az = Z
	aA = ax
p:
	aB = az
	aC = 4
	aD = aA
	aE = 9
s:
	m.StepsLeft = a - 1
	Fn672(m, aE, aD, 0, aC, aB)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto f
	}
	m.StepsLeft = a
	return
i:
	aF = 16
	v = B + aF
	f = h + aF
	d = *(*int32)(unsafe.Add(b, uint32(h)+12))
	c = *(*int32)(unsafe.Add(b, uint32(B)+12))
	switch c {
	case 0:
		A = f
		goto a
	case 1:
		goto t
	default:
	}
	if uint32(d) < uint32(c) {
		goto g
	}
	ag = f + d
	if base.B2i32(1023 < uint32(d))&base.B2i32(9 <= uint32(c)) == 0 {
		goto u
	}
	bG = m.G0
	y = bG - 1024
	m.G0 = y
	if uint32(ag-f) <= uint32(c-1) {
		goto h
	}
	V = 0
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V == 1024 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(V+y))) = c + 1
	V = V + 4
	goto v
n:
	au = 2
	m.StepsLeft = a - 1
	Fn671(m, au, au)
	b = m.M
	a = m.StepsLeft
	bi = m.ExcPending
	if bi == 0 {
		aB = X
		aC = X
		aD = X
		aE = 1
		goto s
	}
f:
	m.StepsLeft = a
	return
o:
	bk = *(*int32)(unsafe.Add(b, uint32(Y)))
	h = bk
	goto q
r:
	bn = *(*int32)(unsafe.Add(b, uint32(Z)))
	B = bn
	goto i
a:
	if A != 0 {
		goto x
	}
	bg = 2
y:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = bg
	m.StepsLeft = a
	return
t:
	o = int32(*(*int8)(unsafe.Add(b, uint32(v))))
	C = 0
	if base.B2i32(f&3 == C)|base.B2i32(d == C) == C {
		goto z
	}
	i = f
	j = d
	w = base.B2i32(d != C)
d:
	if w == 0 {
		goto j
	}
	aI = o & 255
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(aI == bu)|base.B2i32(uint32(j) < 4) == 0 {
		goto A
	}
	aN = i
	af = j
B:
	if af == 0 {
		goto j
	}
	p = aN
	q = af
b:
	K = p
	aO = q
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if o&255 == bw {
		goto D
	}
	aP = 1
	aQ = aO - aP
	if aQ != 0 {
		K = K + aP
		aO = aQ
		goto C
	}
j:
	aR = 0
E:
	A = aR
	goto a
z:
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if bq == o&255 {
		goto F
	}
	D = d - 1
	aa = 0
	E = h + 17
	if base.B2i32(E&3 == aa)|base.B2i32(D == aa) != 0 {
		i = E
		j = D
		w = base.B2i32(D != aa)
		goto d
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if br == o&255 {
		p = E
		q = D
		goto b
	}
	F = d - 2
	ab = 0
	G = h + 18
	if base.B2i32(G&3 == ab)|base.B2i32(F == ab) != 0 {
		i = G
		j = F
		w = base.B2i32(F != ab)
		goto d
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bs == o&255 {
		p = G
		q = F
		goto b
	}
	aG = 3
	H = d - aG
	ac = 0
	I = h + 19
	if base.B2i32(I&aG == ac)|base.B2i32(H == ac) != 0 {
		i = I
		j = H
		w = base.B2i32(H != ac)
		goto d
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bt == o&255 {
		p = I
		q = H
		goto b
	}
	aH = d - 4
	i = h + 20
	j = aH
	w = base.B2i32(aH != 0)
	goto d
F:
	p = f
	q = d
	goto b
A:
	J = i
	ad = j
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = *(*int32)(unsafe.Add(b, uint32(J)))
	aJ = bv ^ aI*16843009
	aK = -2139062144
	if (16843008-aJ|aJ)&aK != aK {
		p = J
		q = ad
		goto b
	}
	aL = 4
	aM = J + aL
	ae = ad - aL
	if 3 < uint32(ae) {
		J = aM
		ad = ae
		goto G
	}
	aN = aM
	af = ae
	goto B
D:
	aR = K
	goto E
g:
	A = 0
	goto a
u:
	aS = c - 2
	aT = ag - c
	aU = 1
	aV = c - aU
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(v+aV))))
	e = f
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aT) < uint32(e) {
		goto g
	}
	r = int32(*(*int8)(unsafe.Add(b, uint32(v))))
	g = aT + aU - e
	L = 0
	if base.B2i32(e&3 == L)|base.B2i32(g == L) == L {
		goto I
	}
	k = e
	l = g
	x = base.B2i32(g != L)
e:
	if x == 0 {
		goto k
	}
	a0 = r & 255
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(a0 == bC)|base.B2i32(uint32(l) < 4) == 0 {
		goto J
	}
	a5 = k
	an = l
K:
	if an == 0 {
		goto k
	}
	s = a5
	t = an
c:
	U = s
	a6 = t
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if r&255 == bE {
		goto M
	}
	a7 = 1
	a8 = a6 - a7
	if a8 != 0 {
		U = U + a7
		a6 = a8
		goto L
	}
k:
	u = 0
N:
	if u == 0 {
		goto g
	}
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(u+aV))))
	if bF == bx {
		goto O
	}
P:
	e = u + 1
	goto H
I:
	by = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if by == r&255 {
		goto Q
	}
	aW = 1
	N = g - aW
	ah = 0
	O = e + aW
	if base.B2i32(O&3 == ah)|base.B2i32(N == ah) != 0 {
		k = O
		l = N
		x = base.B2i32(N != ah)
		goto e
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bz == r&255 {
		s = O
		t = N
		goto c
	}
	aX = 2
	P = g - aX
	ai = 0
	Q = e + aX
	if base.B2i32(Q&3 == ai)|base.B2i32(P == ai) != 0 {
		k = Q
		l = P
		x = base.B2i32(P != ai)
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if bA == r&255 {
		s = Q
		t = P
		goto c
	}
	aj = 3
	R = g - aj
	ak = 0
	S = e + aj
	if base.B2i32(S&aj == ak)|base.B2i32(R == ak) != 0 {
		k = S
		l = R
		x = base.B2i32(R != ak)
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bB == r&255 {
		s = S
		t = R
		goto c
	}
	aY = 4
	aZ = g - aY
	k = e + aY
	l = aZ
	x = base.B2i32(aZ != 0)
	goto e
Q:
	s = e
	t = g
	goto c
J:
	T = k
	al = l
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bD = *(*int32)(unsafe.Add(b, uint32(T)))
	a1 = bD ^ a0*16843009
	a2 = -2139062144
	if (16843008-a1|a1)&a2 != a2 {
		s = T
		t = al
		goto c
	}
	a3 = 4
	a4 = T + a3
	am = al - a3
	if 3 < uint32(am) {
		T = a4
		al = am
		goto R
	}
	a5 = a4
	an = am
	goto K
M:
	u = U
	goto N
O:
	ao = 0
	if aS == ao {
		as = ao
		goto l
	}
	ap = B + 17
	aq = u + 1
	a9 = aS
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(aq))))
	if ba == bb {
		goto T
	}
	as = ba - bb
l:
	if as == 0 {
		A = u
		goto a
	}
	goto P
T:
	ar = 1
	bc = a9 - ar
	if bc != 0 {
		ap = ap + ar
		aq = aq + ar
		a9 = bc
		goto S
	}
	as = ao
	goto l
U:
	A = bf
	goto a
m:
	m.G0 = y + 1024
	goto U
h:
	bf = 0
	goto m
w:
	W = c
	at = v
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W != 0 {
		goto W
	}
	be = ag - c
	n = f
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(be) < uint32(n) {
		goto h
	}
	z = 0
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == z {
		bf = n
		goto m
	}
	bI = int32(*(*uint8)(unsafe.Add(b, uint32(v+z))))
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(n+z))))
	if bI == bJ {
		z = z + 1
		goto Y
	}
	if n == be {
		goto h
	}
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(n+c))))
	bL = *(*int32)(unsafe.Add(b, uint32(y+bK<<2)))
	n = n + bL
	goto X
W:
	bH = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	*(*int32)(unsafe.Add(b, uint32(y+bH<<2))) = W
	bd = 1
	W = W - bd
	at = at + bd
	goto V
x:
	bg = 3
	goto y
}
func Fn1607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, b, d, K, k, L, N, O, v, P, e, w, Q, R, f, g int32
	var h, S, l, T, U, V, x, W, y, X, Y, n, i, z, j, A int32
	var o, p, q, B, C, D, r, E, s, F, G, t, H, I, Z, u int32
	var aa int32
	J = m.G0
	b = J - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 6 {
		f = l1
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	if k&65280 != 0 {
		goto f
	}
	v = k
g:
	if v&255 == 6 {
		goto h
	}
	e = b + 16
	m.StepsLeft = c - 1
	w = Fn702(m, e, 1)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if w != 0 {
		f = e
		g = w
		goto b
	}
	m.StepsLeft = c - 1
	Fn677(m, 1, 4, e)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	H = e
	I = l2
i:
	m.StepsLeft = c - 1
	Fn4647(m, H)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = I
j:
	if u == b {
		goto k
	}
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if S == 6 {
		n = l2
		i = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l&65280 != 0 {
		goto l
	}
	x = l
m:
	if x&255 == 6 {
		goto n
	}
	m.StepsLeft = c - 1
	y = Fn702(m, b, 2)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if y != 0 {
		n = b
		i = y
		goto c
	}
	m.StepsLeft = c - 1
	Fn677(m, 2, 4, b)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = b
o:
	if f != b+16 {
		u = t
		goto j
	}
	H = f
	I = t
	goto i
f:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	v = O
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = b + 16
	g = P
	goto b
a:
	m.StepsLeft = c
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(j) <= uint32(z) {
		goto p
	}
	G = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	t = n
	goto o
l:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	x = V
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	n = b
	i = W
	goto c
p:
	A = 16
	o = 0
	if j == o {
		s = o
		goto e
	}
	p = g + z - j + A
	q = i + A
	B = j
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if C == D {
		goto s
	}
	s = C - D
e:
	if s != 0 {
		goto t
	}
	F = 3
u:
	G = F
	goto q
s:
	r = 1
	E = B - r
	if E != 0 {
		p = p + r
		q = q + r
		B = E
		goto r
	}
	s = o
	goto e
t:
	F = 2
	goto u
k:
	m.StepsLeft = c - 1
	Fn4647(m, u)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1684(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, c, z, i, A, j, d, B, e, C, D, k, E, F, f int32
	var G, l, n, H, I, J, g, o, K, p, L, N, O, P, q, Q int32
	var R, S, r, T, s, t, u, v, w, x, U int32
	var V int64
	h = 0
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-12)))
	B = *(*int32)(unsafe.Add(a, uint32(j-16)))
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 4 {
		goto g
	}
	k = 1
	m.StepsLeft = b - 1
	E = Fn696(m, e, c+28, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		s = e
		t = k
		goto c
	}
h:
	f = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto i
	}
	n = 2
	m.StepsLeft = b - 1
	H = Fn696(m, f, c+24, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		s = f
		t = n
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g = J
j:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g < o {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(B)+8))
	L = *(*int32)(unsafe.Add(a, _consts[68]))
	if p != L {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, c+8, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = q + base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_mul(base.F64_convert_i64_u(int64(uint64(V)>>1)), float64(4.656612873077393e-10)), base.F64_add(base.F64_sub(base.F64_convert_i32_s(Q), base.F64_convert_i32_s(q)), float64(1))))
l:
	T = *(*int32)(unsafe.Add(a, _consts[64]))
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	x = 0
	m.StepsLeft = b - 1
	Fn672(m, w, v, x, x, u)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
f:
	i = 2
	m.StepsLeft = b - 1
	Fn671(m, i, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		u = h
		v = h
		w = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	u = s
	v = t
	w = 9
	goto e
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	g = l
	goto j
k:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8690892, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	R = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, d, o, g)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = R
	goto l
}
func Fn1702(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, E, V, W, X, bT int64
	var bU, d, c, bV, e, bW, n, bX, bY, Y, Z, a0, bZ, aa, F, a1 int32
	var o, ab, a2, a3, i, ac, ad, a4, b0, ae, G, a5, p, af, a6, a7 int32
	var a8, ag, ah, a9, b1, ai, H, ba, q, aj, bb, bc, j, ak, al, bd int32
	var b2, am, I, be, r, an, bf, bg, ao, ap, bh, b3, aq, J, bi, s int32
	var ar, bj, bk, b4, t, b5, b6, as, at, bl, b7, au, K, bm, u, av int32
	var bn, bo, L, b8, N, b9, v, bp, bq, br, bs, aw, w, ax, bt, bu int32
	var ca, ay, O, bv, x, az, bw, bx, cb, cc, f, aA, aB, by, cd, aC int32
	var P, bz, y, aD, bA, bB, k, ce, z, cf, cg, g, aE, aF, bC, ch int32
	var aG, Q, bD, A, aH, bE, bF, ci, h, aI, aJ, aK, bG, cj, aL, R int32
	var bH, B, aM, bI, bJ, bK, l, ck, C, aN, S, bL, bM, bN, bO, bP int32
	var bQ, bR, D, T, U, cl, cm, cn, co, cp, cq, bS, cr, aO, aP int32
	_, _, _ = bX, b5, cf
	aQ = 0
	bU = m.G0
	d = bU - 192
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+188)) = l0
	c = d + 96
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 3285377520
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(b, uint32(c))) = -1167088121787636991
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	e = d + 80
	bW = m.G0
	n = bW - 16
	m.G0 = n
	if e != 0 {
		goto n
	}
o:
	m.G0 = n + 16
	Y = 16
	Z = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a0 = Z + 128
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = a0
	bZ = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = bZ + base.B2i32(uint32(a0) < uint32(Z)) + 0
	aa = int32(uint32(Z)>>3) & 63
	F = 64 - aa
	if uint32(Y) < uint32(F) {
		goto p
	}
	a1 = d + 124
	if F != 0 {
		goto q
	}
r:
	m.StepsLeft = a - 1
	Fn1531(m, c, a1)
	b = m.M
	a = m.StepsLeft
	o = F
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(Y) <= uint32(o+63) {
		goto t
	}
	m.StepsLeft = a - 1
	Fn1531(m, c, e+o)
	b = m.M
	a = m.StepsLeft
	o = o - -64
	goto s
n:
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = 0
	m.StepsLeft = a - 1
	bX = Fn10427(m, 0, 1000, n+8)
	b = m.M
	a = m.StepsLeft
	aR = *(*int64)(unsafe.Add(b, uint32(n)+8))
	aS = 1000000000
	aT = base.I64_div_u_s(aR, aS)
	*(*int64)(unsafe.Add(b, uint32(e))) = aT
	bY = base.I32_div_u_s(base.I32_wrap_i64(aR-aT*aS), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = base.I64_extend_i32_u(bY)
	goto o
u:
	if bV == 0 {
		goto v
	}
	h = d + 96
	aI = l0 + 1
	aJ = 20
	aK = *(*int32)(unsafe.Add(b, uint32(h)+20))
	bG = aK + 160
	*(*int32)(unsafe.Add(b, uint32(h)+20)) = bG
	cj = *(*int32)(unsafe.Add(b, uint32(h)+24))
	*(*int32)(unsafe.Add(b, uint32(h)+24)) = cj + base.B2i32(uint32(bG) < uint32(aK)) + 0
	aL = int32(uint32(aK)>>3) & 63
	R = 64 - aL
	if uint32(aJ) < uint32(R) {
		goto w
	}
	bH = d + 124
	if R != 0 {
		goto x
	}
y:
	m.StepsLeft = a - 1
	Fn1531(m, h, bH)
	b = m.M
	a = m.StepsLeft
	B = R
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aJ) <= uint32(B+63) {
		goto A
	}
	m.StepsLeft = a - 1
	Fn1531(m, h, aI+B)
	b = m.M
	a = m.StepsLeft
	B = B - -64
	goto z
a:
	a3 = Y - ab
	if a3 != 0 {
		goto B
	}
C:
	goto u
p:
	ab = 0
	a2 = aa
	goto a
q:
	base.MemoryCopy(m, aa+a1, e, F)
	goto r
t:
	ab = o
	a2 = 0
	goto a
B:
	base.MemoryCopy(m, c+a2+28, e+ab, a3)
	goto C
b:
	l = d + 96
	ck = m.G0
	C = ck - 16
	m.G0 = C
	aN = *(*int32)(unsafe.Add(b, uint32(l)+20))
	S = 16711935
	bL = 8
	bM = 24
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = base.I32_rotr(aN&S, bL) | base.I32_rotr(aN, bM)&S
	bN = *(*int32)(unsafe.Add(b, uint32(l)+24))
	*(*int32)(unsafe.Add(b, uint32(C)+8)) = base.I32_rotr(bN&S, bL) | base.I32_rotr(bN, bM)&S
	bO = 56
	bP = int32(uint32(aN)>>3) & 63
	if uint32(bP) < uint32(bO) {
		goto D
	}
	bQ = 120
E:
	m.StepsLeft = a - 1
	Fn1528(m, l, 9385152, bQ-bP)
	b = m.M
	a = m.StepsLeft
	bR = 8
	m.StepsLeft = a - 1
	Fn1528(m, l, C+bR, bR)
	b = m.M
	a = m.StepsLeft
	D = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D != 20 {
		goto G
	}
	m.StepsLeft = a - 1
	Fn10581(m, l, 92)
	b = m.M
	a = m.StepsLeft
	m.G0 = C + 16
	cq = *(*int32)(unsafe.Add(b, uint32(d)+188))
	bS = 1
	*(*uint8)(unsafe.Add(b, uint32(cq))) = uint8(bS)
	cr = *(*int32)(unsafe.Add(b, uint32(d)+188))
	aP = cr + bS
	V = aQ
	X = aQ
	aO = aP
	E = V
	W = X
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == 64 {
		goto I
	}
	bT = int64(*(*uint8)(unsafe.Add(b, uint32(aO))))
	aP = aO + 1
	V = E + 8
	X = bT<<(uint(E)%64) | W
	aO = aP
	E = V
	W = X
	goto H
v:
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = 1
	i = d + 72
	ac = 4
	ad = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a4 = ad + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = a4
	b0 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b0 + base.B2i32(uint32(a4) < uint32(ad)) + 0
	ae = int32(uint32(ad)>>3) & 63
	G = 64 - ae
	if uint32(ac) < uint32(G) {
		goto J
	}
	a5 = d + 124
	if G != 0 {
		goto K
	}
L:
	m.StepsLeft = a - 1
	Fn1531(m, c, a5)
	b = m.M
	a = m.StepsLeft
	p = G
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ac) <= uint32(p+63) {
		goto N
	}
	m.StepsLeft = a - 1
	Fn1531(m, c, i+p)
	b = m.M
	a = m.StepsLeft
	p = p - -64
	goto M
O:
	a8 = 0
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = a8
	ag = 4
	ah = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a9 = ah + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = a9
	b1 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b1 + base.B2i32(uint32(a9) < uint32(ah)) + a8
	ai = int32(uint32(ah)>>3) & 63
	H = 64 - ai
	if uint32(ag) < uint32(H) {
		goto P
	}
	ba = d + 124
	if H != 0 {
		goto Q
	}
R:
	m.StepsLeft = a - 1
	Fn1531(m, c, ba)
	b = m.M
	a = m.StepsLeft
	q = H
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ag) <= uint32(q+63) {
		goto T
	}
	m.StepsLeft = a - 1
	Fn1531(m, c, i+q)
	b = m.M
	a = m.StepsLeft
	q = q - -64
	goto S
c:
	a7 = ac - af
	if a7 != 0 {
		goto U
	}
V:
	goto O
J:
	af = 0
	a6 = ae
	goto c
K:
	base.MemoryCopy(m, ae+a5, i, G)
	goto L
N:
	af = p
	a6 = 0
	goto c
U:
	base.MemoryCopy(m, c+a6+28, i+af, a7)
	goto V
W:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = d + 188
	j = d + 76
	ak = 4
	al = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bd = al + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bd
	b2 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b2 + base.B2i32(uint32(bd) < uint32(al)) + 0
	am = int32(uint32(al)>>3) & 63
	I = 64 - am
	if uint32(ak) < uint32(I) {
		goto X
	}
	be = d + 124
	if I != 0 {
		goto Y
	}
Z:
	m.StepsLeft = a - 1
	Fn1531(m, c, be)
	b = m.M
	a = m.StepsLeft
	r = I
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ak) <= uint32(r+63) {
		goto ab
	}
	m.StepsLeft = a - 1
	Fn1531(m, c, j+r)
	b = m.M
	a = m.StepsLeft
	r = r - -64
	goto aa
d:
	bc = ag - aj
	if bc != 0 {
		goto ac
	}
ad:
	goto W
P:
	aj = 0
	bb = ai
	goto d
Q:
	base.MemoryCopy(m, ai+ba, i, H)
	goto R
T:
	aj = q
	bb = 0
	goto d
ac:
	base.MemoryCopy(m, c+bb+28, i+aj, bc)
	goto ad
ae:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = c
	ao = 4
	ap = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bh = ap + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bh
	b3 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b3 + base.B2i32(uint32(bh) < uint32(ap)) + 0
	aq = int32(uint32(ap)>>3) & 63
	J = 64 - aq
	if uint32(ao) < uint32(J) {
		goto af
	}
	bi = d + 124
	if J != 0 {
		goto ag
	}
ah:
	m.StepsLeft = a - 1
	Fn1531(m, c, bi)
	b = m.M
	a = m.StepsLeft
	s = J
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ao) <= uint32(s+63) {
		goto aj
	}
	m.StepsLeft = a - 1
	Fn1531(m, c, j+s)
	b = m.M
	a = m.StepsLeft
	s = s - -64
	goto ai
e:
	bg = ak - an
	if bg != 0 {
		goto ak
	}
al:
	goto ae
X:
	an = 0
	bf = am
	goto e
Y:
	base.MemoryCopy(m, am+be, j, I)
	goto Z
ab:
	an = r
	bf = 0
	goto e
ak:
	base.MemoryCopy(m, c+bf+28, j+an, bg)
	goto al
am:
	b4 = m.G0
	t = b4 - 16
	m.G0 = t
	if e != 0 {
		goto an
	}
ao:
	m.G0 = t + 16
	as = 16
	at = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bl = at + 128
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bl
	b7 = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = b7 + base.B2i32(uint32(bl) < uint32(at)) + 0
	au = int32(uint32(at)>>3) & 63
	K = 64 - au
	if uint32(as) < uint32(K) {
		goto ap
	}
	bm = d + 124
	if K != 0 {
		goto aq
	}
ar:
	m.StepsLeft = a - 1
	Fn1531(m, c, bm)
	b = m.M
	a = m.StepsLeft
	u = K
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(as) <= uint32(u+63) {
		goto at
	}
	m.StepsLeft = a - 1
	Fn1531(m, c, e+u)
	b = m.M
	a = m.StepsLeft
	u = u - -64
	goto as
f:
	bk = ao - ar
	if bk != 0 {
		goto au
	}
av:
	goto am
af:
	ar = 0
	bj = aq
	goto f
ag:
	base.MemoryCopy(m, aq+bi, j, J)
	goto ah
aj:
	ar = s
	bj = 0
	goto f
au:
	base.MemoryCopy(m, c+bj+28, j+ar, bk)
	goto av
an:
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = 0
	m.StepsLeft = a - 1
	b5 = Fn10427(m, 0, 1000, t+8)
	b = m.M
	a = m.StepsLeft
	aU = *(*int64)(unsafe.Add(b, uint32(t)+8))
	aV = 1000000000
	aW = base.I64_div_u_s(aU, aV)
	*(*int64)(unsafe.Add(b, uint32(e))) = aW
	b6 = base.I32_div_u_s(base.I32_wrap_i64(aU-aW*aV), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = base.I64_extend_i32_u(b6)
	goto ao
aw:
	base.MemoryFill(m, d, int32(0), int32(65))
	L = 64
	b8 = m.G0
	N = b8 - 400
	m.G0 = N
	m.StepsLeft = a - 1
	b9 = Fn10469(m, N+10)
	b = m.M
	a = m.StepsLeft
	if b9 != 0 {
		aw = -1
		goto g
	}
	v = 0
ax:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(v+(N+75)))))
	*(*uint8)(unsafe.Add(b, uint32(d+v))) = uint8(bp)
	if bp == 0 {
		br = v
		goto ay
	}
	bq = v + 1
	if L != bq {
		v = bq
		goto ax
	}
	br = L
ay:
	if br != L {
		aw = 0
		goto g
	}
	bs = 0
	*(*uint8)(unsafe.Add(b, uint32(d+L-1))) = uint8(bs)
	aw = bs
g:
	m.G0 = N + 400
	if aw == 0 {
		goto az
	}
aA:
	m.StepsLeft = a - 1
	cb = Fn1701(m, d, 16)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto aB
	}
	if cb == 0 {
		goto aC
	}
aD:
	k = d + 80
	ce = m.G0
	z = ce - 16
	m.G0 = z
	if k != 0 {
		goto aE
	}
aF:
	m.G0 = z + 16
	g = d + 96
	aE = 16
	aF = *(*int32)(unsafe.Add(b, uint32(g)+20))
	bC = aF + 128
	*(*int32)(unsafe.Add(b, uint32(g)+20)) = bC
	ch = *(*int32)(unsafe.Add(b, uint32(g)+24))
	*(*int32)(unsafe.Add(b, uint32(g)+24)) = ch + base.B2i32(uint32(bC) < uint32(aF)) + 0
	aG = int32(uint32(aF)>>3) & 63
	Q = 64 - aG
	if uint32(aE) < uint32(Q) {
		goto aG
	}
	bD = d + 124
	if Q != 0 {
		goto aH
	}
aI:
	m.StepsLeft = a - 1
	Fn1531(m, g, bD)
	b = m.M
	a = m.StepsLeft
	A = Q
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aE) <= uint32(A+63) {
		goto aK
	}
	m.StepsLeft = a - 1
	Fn1531(m, g, k+A)
	b = m.M
	a = m.StepsLeft
	A = A - -64
	goto aJ
h:
	bo = as - av
	if bo != 0 {
		goto aL
	}
aM:
	goto aw
ap:
	av = 0
	bn = au
	goto h
aq:
	base.MemoryCopy(m, au+bm, e, K)
	goto ar
at:
	av = u
	bn = 0
	goto h
aL:
	base.MemoryCopy(m, c+bn+28, e+av, bo)
	goto aM
az:
	m.StepsLeft = a - 1
	w = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	ax = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bt = 3
	bu = ax + w<<(uint(bt)%32)
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bu
	ca = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = ca + base.B2i32(uint32(bu) < uint32(ax)) + int32(uint32(w)>>29)
	ay = int32(uint32(ax)>>(uint(bt)%32)) & 63
	O = 64 - ay
	if uint32(w) < uint32(O) {
		goto aN
	}
	bv = d + 124
	if O != 0 {
		goto aO
	}
aP:
	m.StepsLeft = a - 1
	Fn1531(m, c, bv)
	b = m.M
	a = m.StepsLeft
	x = O
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(w) <= uint32(x+63) {
		goto aR
	}
	m.StepsLeft = a - 1
	Fn1531(m, c, d+x)
	b = m.M
	a = m.StepsLeft
	x = x - -64
	goto aQ
i:
	bx = w - az
	if bx != 0 {
		goto aS
	}
aT:
	goto aA
aN:
	az = 0
	bw = ay
	goto i
aO:
	base.MemoryCopy(m, ay+bv, d, O)
	goto aP
aR:
	az = x
	bw = 0
	goto i
aS:
	base.MemoryCopy(m, c+bw+28, d+az, bx)
	goto aT
aB:
	m.StepsLeft = a
	return 0
aC:
	f = d + 96
	aA = 16
	aB = *(*int32)(unsafe.Add(b, uint32(f)+20))
	by = aB + 128
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = by
	cd = *(*int32)(unsafe.Add(b, uint32(f)+24))
	*(*int32)(unsafe.Add(b, uint32(f)+24)) = cd + base.B2i32(uint32(by) < uint32(aB)) + 0
	aC = int32(uint32(aB)>>3) & 63
	P = 64 - aC
	if uint32(aA) < uint32(P) {
		goto aU
	}
	bz = d + 124
	if P != 0 {
		goto aV
	}
aW:
	m.StepsLeft = a - 1
	Fn1531(m, f, bz)
	b = m.M
	a = m.StepsLeft
	y = P
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aA) <= uint32(y+63) {
		goto aY
	}
	m.StepsLeft = a - 1
	Fn1531(m, f, d+y)
	b = m.M
	a = m.StepsLeft
	y = y - -64
	goto aX
j:
	bB = aA - aD
	if bB != 0 {
		goto aZ
	}
a0:
	goto aD
aU:
	aD = 0
	bA = aC
	goto j
aV:
	base.MemoryCopy(m, aC+bz, d, P)
	goto aW
aY:
	aD = y
	bA = 0
	goto j
aZ:
	base.MemoryCopy(m, f+bA+28, d+aD, bB)
	goto a0
aE:
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = 0
	m.StepsLeft = a - 1
	cf = Fn10427(m, 0, 1000, z+8)
	b = m.M
	a = m.StepsLeft
	aX = *(*int64)(unsafe.Add(b, uint32(z)+8))
	aY = 1000000000
	aZ = base.I64_div_u_s(aX, aY)
	*(*int64)(unsafe.Add(b, uint32(k))) = aZ
	cg = base.I32_div_u_s(base.I32_wrap_i64(aX-aZ*aY), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = base.I64_extend_i32_u(cg)
	goto aF
a1:
	ci = *(*int32)(unsafe.Add(b, uint32(d)+188))
	bK = ci
	goto b
k:
	bF = aE - aH
	if bF != 0 {
		goto a2
	}
a3:
	goto a1
aG:
	aH = 0
	bE = aG
	goto k
aH:
	base.MemoryCopy(m, aG+bD, k, Q)
	goto aI
aK:
	aH = A
	bE = 0
	goto k
a2:
	base.MemoryCopy(m, g+bE+28, k+aH, bF)
	goto a3
a4:
	bK = l0
	goto b
l:
	bJ = aJ - aM
	if bJ != 0 {
		goto a5
	}
a6:
	goto a4
w:
	aM = 0
	bI = aL
	goto l
x:
	base.MemoryCopy(m, aL+bH, aI, R)
	goto y
A:
	aM = B
	bI = 0
	goto l
a5:
	base.MemoryCopy(m, h+bI+28, aI+aM, bJ)
	goto a6
D:
	bQ = bO
	goto E
G:
	T = bK + 1 + D
	U = l + D
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(U)+3)))
	*(*uint8)(unsafe.Add(b, uint32(T))) = uint8(cl)
	cm = int32(*(*uint16)(unsafe.Add(b, uint32(U)+2)))
	*(*uint8)(unsafe.Add(b, uint32(T+1))) = uint8(cm)
	cn = *(*int32)(unsafe.Add(b, uint32(U)))
	co = int32(uint32(cn) >> 8)
	*(*uint8)(unsafe.Add(b, uint32(T+2))) = uint8(co)
	cp = *(*int32)(unsafe.Add(b, uint32(U)))
	*(*uint8)(unsafe.Add(b, uint32(T+3))) = uint8(cp)
	D = D + 4
	goto F
m:
	m.StepsLeft = a
	return W
I:
	m.G0 = d + 192
	goto m
	goto m
}
func Fn1752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, c, s, h, t, d, i, u, v, L, j, N, O, e, w, k int32
	var x, y, P, l, z, n, A, o, f, B, C, Q, p, R, S, D int32
	var g, q, E, F, T, r, U, V, G, H, I, J int32
	K = m.G0
	c = K - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if s != 0 {
		l = s + 16
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if h < 0 {
			t = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(t)
			d = t - h
			i = c + 30
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				u = 10
				v = base.I32_div_u_s(d, u)
				L = d - v*u | 48
				*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(L)
				j = i - 1
				if 9 < uint32(d) {
					d = v
					i = j
					continue
				}
				break
				break
			}
			N = 45
			*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(N)
			l = j
		} else {
			O = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(O)
			e = h
			w = c + 31
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				k = w - 1
				x = 10
				y = base.I32_div_u_s(e, x)
				P = e - y*x | 48
				*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(P)
				if 9 < uint32(e) {
					e = y
					w = k
					continue
				}
				break
				break
			}
			l = k
		}
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if z != 0 {
		r = z + 16
	} else {
		n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if n < 0 {
			A = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(A)
			o = c + 18
			f = A - n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				B = 10
				C = base.I32_div_u_s(f, B)
				Q = f - C*B | 48
				*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(Q)
				p = o - 1
				if 9 < uint32(f) {
					o = p
					f = C
					continue
				}
				break
				break
			}
			R = 45
			*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(R)
			r = p
		} else {
			S = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(S)
			D = c + 19
			g = n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				q = D - 1
				E = 10
				F = base.I32_div_u_s(g, E)
				T = g - F*E | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(T)
				if 9 < uint32(g) {
					D = q
					g = F
					continue
				}
				break
				break
			}
			r = q
		}
	}
	U = *(*int32)(unsafe.Add(b, _consts[65]))
	if U == 0 {
		*(*int32)(unsafe.Add(b, _consts[65])) = 29503808
	} else {
	}
	m.StepsLeft = a - 1
	V = Fn10589(m, l, r)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	G = 0 - V
	if G != 0 {
		J = G
	} else {
		H = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		I = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		J = base.B2i32(uint32(I) < uint32(H)) - base.B2i32(uint32(H) < uint32(I))
	}
	m.StepsLeft = a
	return J
}
func Fn1760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, c, s, h, t, d, i, u, v, L, j, N, O, e, w, k int32
	var x, y, P, l, z, n, A, o, f, B, C, Q, p, R, S, D int32
	var g, q, E, F, T, r, U, G, H, I, J int32
	K = m.G0
	c = K - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if s != 0 {
		l = s + 16
	} else {
		h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if h < 0 {
			t = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(t)
			d = t - h
			i = c + 30
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				u = 10
				v = base.I32_div_u_s(d, u)
				L = d - v*u | 48
				*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(L)
				j = i - 1
				if 9 < uint32(d) {
					d = v
					i = j
					continue
				}
				break
				break
			}
			N = 45
			*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(N)
			l = j
		} else {
			O = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(O)
			e = h
			w = c + 31
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				k = w - 1
				x = 10
				y = base.I32_div_u_s(e, x)
				P = e - y*x | 48
				*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(P)
				if 9 < uint32(e) {
					e = y
					w = k
					continue
				}
				break
				break
			}
			l = k
		}
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if z != 0 {
		r = z + 16
	} else {
		n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if n < 0 {
			A = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(A)
			o = c + 18
			f = A - n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				B = 10
				C = base.I32_div_u_s(f, B)
				Q = f - C*B | 48
				*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(Q)
				p = o - 1
				if 9 < uint32(f) {
					o = p
					f = C
					continue
				}
				break
				break
			}
			R = 45
			*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(R)
			r = p
		} else {
			S = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(S)
			D = c + 19
			g = n
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				q = D - 1
				E = 10
				F = base.I32_div_u_s(g, E)
				T = g - F*E | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(T)
				if 9 < uint32(g) {
					D = q
					g = F
					continue
				}
				break
				break
			}
			r = q
		}
	}
	U = *(*int32)(unsafe.Add(b, _consts[65]))
	if U == 0 {
		*(*int32)(unsafe.Add(b, _consts[65])) = 29503808
	} else {
	}
	m.StepsLeft = a - 1
	G = Fn10589(m, l, r)
	b = m.M
	a = m.StepsLeft
	if G == 0 {
		H = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		I = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		J = base.B2i32(uint32(I) < uint32(H)) - base.B2i32(uint32(H) < uint32(I))
	} else {
		J = G
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return J
}
func Fn1799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, h, i, y, f, j, z, A, k, B, l, n, C, D int32
	var E, F, G, H, I, o, J, K, g, p, L, N, q, O, r, s int32
	var P, Q, t, R, u, S, c int32
	var v, T, e float64
	w = m.G0
	d = w - 32
	m.G0 = d
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch x - 5 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(h)
	c = 4
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
c:
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto f
	}
	if base.F64_eq(e, e) != 0 {
		c = 5
		goto a
	}
	u = 0
	m.StepsLeft = b - 1
	Fn679(m, l1, 8596303, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = u
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if y == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	E = Fn4720(m, i, l2, l3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	switch E - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if K != 1 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	c = 6
	goto a
d:
	v = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = v
	e = v
	goto c
g:
	f = *(*int32)(unsafe.Add(a, _consts[70]))
	if f == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if z != 1 {
		goto m
	}
	k = j
n:
	m.StepsLeft = b - 1
	B = Fn3195(m, k, l1)
	a = m.M
	b = m.StepsLeft
	l = B
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	n = 0
	m.StepsLeft = b - 1
	Fn10345(m, n, 2, 8680099, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[64]))
	if D != 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
	c = 4
	goto a
l:
	l = 0
	goto o
m:
	m.StepsLeft = b - 1
	A = Fn3189(m, f)
	a = m.M
	b = m.StepsLeft
	k = A
	goto n
b:
	m.StepsLeft = b
	return 0
i:
	T = *(*float64)(unsafe.Add(a, uint32(l3)))
	e = T
	goto c
h:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l3))) = base.F64_convert_i32_s(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 1 {
		goto p
	}
	o = 4
q:
	c = o
	goto a
p:
	o = 7
	goto q
j:
	g = *(*int32)(unsafe.Add(a, _consts[70]))
	if g == 0 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if L != 1 {
		goto s
	}
	q = p
t:
	m.StepsLeft = b - 1
	O = Fn3195(m, q, l1)
	a = m.M
	b = m.StepsLeft
	r = O
u:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	s = 0
	m.StepsLeft = b - 1
	Fn10345(m, s, 2, 8588864, d+16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[64]))
	if Q != 0 {
		c = s
		goto a
	}
	goto k
r:
	r = 0
	goto u
s:
	m.StepsLeft = b - 1
	N = Fn3189(m, g)
	a = m.M
	b = m.StepsLeft
	q = N
	goto t
f:
	t = 0
	m.StepsLeft = b - 1
	Fn679(m, l1, 8596341, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	c = t
	goto a
}
func Fn2073(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, A, c, l, B, f, C, D, n, o, E, g, d, F, p, G int32
	var q, H, I, J, h, r, K, i, j, k, s, t, u, v, L, N int32
	var w, O, P, x, Q, y, R, S, T, U, z int32
	e = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l&-2 != 2 {
		goto h
	}
	f = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto i
	}
	n = 1
	m.StepsLeft = b - 1
	o = Fn689(m, f, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o != 0 {
		g = o
		goto d
	}
	i = f
	j = n
	k = 4
e:
	s = k
	t = i
	u = j
	v = 9
j:
	m.StepsLeft = b - 1
	Fn672(m, v, u, 0, s, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	x = Fn2074(m, O, P, h)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	y = Fn2071(m, g, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x != y {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, g, w)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto m
	}
	z = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto b
o:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	w = N
	goto f
h:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		s = 0
		t = e
		u = e
		v = 1
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	d = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch F - 1 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	case 5:
		goto r
	}
	q = 2
	m.StepsLeft = b - 1
	H = Fn703(m, d, c+12, c+8, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto g
	}
	i = d
	j = q
	k = 29
	goto e
i:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	g = D
	goto d
c:
	if l == 2 {
		w = 0
		goto f
	}
	r = l0 + 80
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if K == 7 {
		goto o
	}
	i = r
	j = 3
	k = 6
	goto e
g:
	h = 0
	goto c
r:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = 1
	goto c
q:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	h = p
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
m:
	z = 3
	goto n
}
func Fn2091(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, o, i, b, p, q, j, r, k, s, t, u, v, w, x, y int32
	var c, z, A, g, l, h, d int32
	var n int64
	e = -2
	if l0 == 0 {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o == 0 {
		d = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		d = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		d = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != l0 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 31 < uint32(q-16180) {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if j != r {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if y == 0 {
		d = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		d = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != l0 {
		d = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 31 < uint32(A-16180) {
		d = e
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 32768
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = -4294967295
	h = c + 1340
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = h
	d = g
a:
	m.StepsLeft = f
	return d
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = f - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, t, k)
	a = m.M
	f = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto h
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = n
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if x == 0 {
		d = e
		goto a
	}
	goto d
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if k != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	goto c
h:
	m.StepsLeft = f
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l & 1
	goto f
}
func Fn2103(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, G, c, q, r, H, j, I, J, s, K, L, t, N, u, v int32
	var w, O, k, l, n, o, P, g, d, x, Q, R, S, T, y, U int32
	var z, V, A, B, h, W, X, i, Y, C, Z, D, E, e, f, aa int32
	var F, ab int32
	_ = Q
	p = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto h
	}
	j = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 4 {
		goto i
	}
	s = 1
	m.StepsLeft = b - 1
	K = Fn696(m, j, c+12, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto e
	}
	k = 9
	l = j
	n = 0
	o = s
f:
	m.StepsLeft = b - 1
	Fn672(m, k, o, 0, n, l)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = d - 1
	if 20 <= uint32(x) {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[72])))
	D = Z
k:
	E = D + g
	m.StepsLeft = b - 1
	e = Fn10596(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	F = f + 16
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(e+F))) = uint8(ab)
	goto g
n:
	g = base.B2i32(w == 0)
	goto b
o:
	g = 1
	goto b
h:
	r = 1
	m.StepsLeft = b - 1
	Fn671(m, r, 2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		k = r
		l = p
		n = 0
		o = p
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	t = 0
	if q == 1 {
		g = t
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch N - 2 {
	case 0:
		goto o
	case 1:
		g = t
		goto b
	default:
	}
	u = 2
	v = l0 - -64
	m.StepsLeft = b - 1
	w = Fn693(m, v, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w != 2 {
		goto n
	}
	k = 9
	l = v
	n = u
	o = 2
	goto f
i:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	goto e
j:
	Q = 12710360
	R = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if R&4 != 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, _consts[74]))
	V = *(*int32)(unsafe.Add(a, _consts[75]))
	A = z + (V|d)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto c
	}
	h = B + z
	W = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d == W {
		goto r
	}
s:
	A = h + 12
	goto q
t:
	if i != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
d:
	goto t
c:
	i = 0
	goto d
p:
	S = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(S) <= uint32(d) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[74]))
	y = T + d<<4
	U = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if U != 0 {
		i = y
		goto d
	}
	goto c
r:
	X = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if X == 0 {
		i = h
		goto d
	}
	goto s
u:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if C != 0 {
		D = C
		goto k
	}
	goto v
l:
	base.MemoryCopy(m, F, E, e)
	goto m
}
func Fn2105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, V, c, I, W, X, e, d, q, f, Y, Z, g, aa, ab, ac int32
	var ad, h, ae, af, ag, ah, ai, J, i, r, K, s, t, u, l, L int32
	var v, w, n, x, N, y, z, A, o, O, B, C, j, k, aj, ak int32
	var P, Q, al, R, S, am, D, E, F, T, U, G, an, H int32
	p = 0
	V = m.G0
	c = V - 16
	m.G0 = c
	if l1 != 0 {
		goto g
	}
h:
	I = 0
	m.StepsLeft = a - 1
	W = Fn3139(m, l0, I, I)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		H = p
		goto c
	}
	e = p
	d = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 0
	m.StepsLeft = a - 1
	f = Fn3135(m, l0, q, q, q)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(b, _consts[77]))
	if Z != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	g = Fn4987(m, f)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8
	m.StepsLeft = a - 1
	ab = Fn10566(m, f, 8503294, c)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 1 {
		j = e
		k = d
		goto b
	}
	ad = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, _consts[16])) = 0
	m.StepsLeft = a - 1
	h = Fn10580(m, ad+f, c+12, 10)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if af == f+ag {
		j = e
		k = d
		goto b
	}
	ah = *(*int32)(unsafe.Add(b, _consts[16]))
	if ah|base.B2i32(h <= 0) != 0 {
		j = e
		k = d
		goto b
	}
	m.StepsLeft = a - 1
	ai = Fn10596(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	J = Fn10584(m, g, 95, ai+1)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		goto l
	}
	i = g
m:
	r = int32(*(*uint8)(unsafe.Add(b, _consts[78])))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(r == 0)|base.B2i32(r != K) != 0 {
		v = r
		w = K
		goto d
	}
	s = 8518959
	t = i + 1
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if l == 0 {
		v = l
		w = u
		goto d
	}
	L = 1
	if l == u {
		s = s + L
		t = t + L
		goto n
	}
	v = l
	w = u
d:
	if v-w != 0 {
		n = e
		goto e
	}
	if d == 0 {
		n = h
		goto e
	}
	P = h
	Q = d
o:
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	R = P
	S = Q
p:
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = R
	E = S
q:
	F = 0
	T = base.B2i32(D == F) | base.B2i32(E == F)
	if T != 0 {
		goto r
	}
	U = 16
s:
	if base.B2i32(l1 == 0)|T != 0 {
		H = U
		goto c
	}
	m.StepsLeft = a - 1
	G = Fn4986(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(G)+4)) = E
	*(*int32)(unsafe.Add(b, uint32(G))) = D
	*(*int32)(unsafe.Add(b, uint32(l1))) = G
	H = 16
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return H
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	goto h
a:
	m.StepsLeft = a
	return 0
j:
	D = e
	E = d
	goto q
k:
	R = e
	S = d
	goto p
b:
	m.StepsLeft = a - 1
	Fn4930(m, f)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = j
	d = k
	goto i
e:
	x = int32(*(*uint8)(unsafe.Add(b, _consts[79])))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(x == 0)|base.B2i32(x != N) != 0 {
		B = x
		C = N
		goto f
	}
	y = 8421416
	z = i + 1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if o == 0 {
		B = o
		C = A
		goto f
	}
	O = 1
	if o == A {
		y = y + O
		z = z + O
		goto t
	}
	B = o
	C = A
f:
	if B-C != 0 {
		goto u
	}
	if n != 0 {
		P = n
		Q = h
		goto o
	}
	j = 0
	k = h
	goto b
l:
	i = J + 1
	goto m
u:
	j = n
	k = d
	goto b
r:
	U = F
	goto s
}
func Fn2176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, i, p, q, e, f, r, j, s, d, t, u, v, w, x int32
	var y, z, k, A, h, B, C, D, E, F, l, G, H, n, I, g int32
	o = m.G0
	c = o - 80
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn2174(m, i, l4, c+16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if q == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	j = f + 16
	if e != 0 {
		goto e
	}
f:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(e+j))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 8386112020011577973
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	w = Fn3207(m, v, d, c - -64, 2, c+32)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	k = z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	h = -1
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if w == -1 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if l != 7 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn2168(m, G, l3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
i:
	m.StepsLeft = b - 1
	Fn4647(m, c - -64)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = n
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
d:
	g = -1
	goto b
e:
	base.MemoryCopy(m, j, l1, e)
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 16
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, 8, 2, 1, 39, 8718754, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = h
	goto b
h:
	if l != 0 {
		n = h
		goto i
	}
	g = h
	goto b
}
func Fn2178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, i, o, p, f, g, q, j, r, c, s, t, u, v, w int32
	var x, y, z, A, k, B, C, D, E, F, G, l, h, H, n int32
	e = m.G0
	d = e + -64
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn2174(m, i, l3, e+-48)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if p == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn10596(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	j = g + 16
	if f != 0 {
		goto e
	}
f:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(f+j))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	m.StepsLeft = b - 1
	c = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	v = int32(*(*uint16)(unsafe.Add(a, _consts[81])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	x = Fn3207(m, w, c, e+-16, 1, e+-32)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4647(m, e+-32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, e+-48)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if x == -1 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if l&254 != 2 {
		h = 0
		goto c
	}
	h = base.B2i32(l == 3)
c:
	m.StepsLeft = b - 1
	Fn4647(m, e+-16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = h
h:
	m.G0 = d - -64
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
d:
	n = 0
	goto h
e:
	base.MemoryCopy(m, j, l1, f)
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 16
	m.StepsLeft = b - 1
	Fn3057(m, l0, l3, 8, 2, 1, 39, 8718961, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	goto c
}
func Fn2301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, h, r, y, n, s, z, j, c, A, o, k, B, C, p int32
	var t, u, D, q, f, E, F, i, G, H, g, I, v, J, K, l int32
	var L, w, N, d int32
	e = 0
	x = m.G0
	h = x - 16
	m.G0 = h
	if uint32(l1) < 2 {
		n = l0
		goto c
	}
	m.StepsLeft = b - 1
	r = Fn2279(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if r != 0 {
		n = r
		goto c
	}
	d = e
a:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
c:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	m.StepsLeft = b - 1
	z = Fn2276(m, s, n, 2147483647, h+12)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if j == 2147483647 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn4978(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	m.StepsLeft = b - 1
	B = Fn2276(m, k, n, j+1, o)
	a = m.M
	b = m.StepsLeft
	if B == o {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w&64 != 0 {
		d = e
		goto a
	}
	if w&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		d = e
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	d = c
	goto a
g:
	if l2 == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = C
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto j
	}
	t = p - 1
	u = t + k
	D = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if D != 35 {
		p = t
		goto i
	}
	q = u
k:
	if q == 0 {
		goto d
	}
	f = q - k
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	i = Fn4983(m, c, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H & -513
	l = i
f:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(f+l)+16)) = uint8(L)
	d = l
	goto a
j:
	q = 0
	goto k
e:
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	v = f + 1
	if v != 0 {
		goto l
	}
m:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		l = g
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K - 1
	l = g
	goto f
l:
	base.MemoryCopy(m, g+16, k, v)
	goto m
h:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
}
func Fn2360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, d, i, f, e, o, g, p, q, x, r, h, y, s, z int32
	var A, t, B, j, u, k, v, w, C, l, D, E, F int32
	_ = E
	c = (l2 + 3) & -4
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = l1 - 4
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(i) < uint32(e) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	g = i - e
	if o+g != l1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = c + g
	if uint32(q) < uint32(p) {
		goto e
	}
	if g == 4 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = (e - i + p) & -4
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
d:
	if uint32(c) < uint32(e) {
		goto g
	}
	m.StepsLeft = b - 1
	l = Fn2358(m, l0, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	if e != 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	E = Fn2361(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return l
b:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return l1
e:
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
		*(*int32)(unsafe.Add(a, uint32(f))) = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g - 4
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(n)+8))
	r = (c + x + 7) & -4
	m.StepsLeft = b - 1
	h = Fn2323(m, o, r)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	s = 4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + s
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	m.StepsLeft = b
	return h + s
a:
	m.StepsLeft = b
	return 0
g:
	if c == 0 {
		goto j
	}
	j = (e - c) & -4
	if uint32(j) < 5 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	u = l1 + j
	k = 4
	v = j - k
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn2353(m, w, w+k, v, u+k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A - 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn2353(m, t, t+4, e, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	base.MemoryCopy(m, l, l1, e)
	goto i
}
func Fn2443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var b, x, y, d, o, p, Y, g, q, z, A, B, C, Z, r, s int32
	var aa, ab, D, E, h, e, i, ac, c, k, l, ad, F, G, H, n int32
	var I, t, u, ae, v, J, K, L, af, N, w, O, P, Q, R, S int32
	var ag, T, U, V, W, ah, X, ai, f int32
	b = l3
	if uint32(b) <= 127 {
		goto g
	}
	if b == 58853 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 65510 < uint32(b) {
		g = 65535
		goto b
	}
	if uint32(b) <= 40891 {
		goto i
	}
	if uint32(b) < 57344 {
		g = 65535
		goto b
	}
	if b == 65510 {
		g = 65535
		goto b
	}
	o = 12411008
	p = -114688
d:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(p+(o+b<<1)))))
	g = Y
b:
	q = g & 65535
	if q != 65535 {
		goto j
	}
	D = 4
	if uint32(l2) < uint32(d+D) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	E = 0
	if b != 59335 {
		goto k
	}
	v = 7457
l:
	J = 12600
	K = base.I32_div_u_s(v, J)
	L = 127
	af = K - L
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(af)
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + w
	O = v - K*J
	P = 65535
	Q = 1260
	R = base.I32_div_u_s(O&P, Q)
	S = 48
	ag = R | S
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ag)
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + w
	U = O - R*Q
	V = 10
	W = base.I32_div_u_s(U&P, V)
	ah = W - L
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ah)
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X + w
	ai = U - W*V | S
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ai)
	f = D
a:
	m.StepsLeft = j
	return base.I32_extend8_s(f)
g:
	x = 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + x
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(b)
	f = x
	goto a
h:
	f = 255
	goto a
e:
	f = 254
	goto a
i:
	if uint32(b-164) < 942 {
		goto m
	}
	if uint32(b) <= 7742 {
		g = 65535
		goto b
	}
	o = 12344704
	p = -15486
	goto d
m:
	o = 12342816
	p = -328
	goto d
j:
	if uint32(l2) < uint32(d+2) {
		goto e
	}
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + z
	A = 65535
	B = 190
	C = base.I32_div_u_s(q&A, B)
	Z = C - 127
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Z)
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + z
	s = q - C*B
	if !(uint32(s&A) <= 62) {
		ab = s + 65
		*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ab)
		f = 2
		goto a
	}
	aa = s | 64
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aa)
	f = 2
	goto a
k:
	h = 207
	e = E
	i = E
c:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if uint32(h) <= uint32(i) {
		goto n
	}
	c = int32(uint32(h-i)>>1) + i
	k = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[82])))
	if uint32(k) < uint32(b) {
		goto o
	}
	if uint32(b) < uint32(k) {
		goto p
	}
	F = c
	G = k
q:
	t = G
	u = F
f:
	ae = *(*int32)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[83])))
	v = ae + b - t
	goto l
p:
	H = 0
	n = c - 1
	if n == H {
		h = H
		e = c
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[82])))
	if uint32(b) < uint32(I) {
		h = n
		e = c
		goto c
	}
	t = I
	u = n
	goto f
n:
	ac = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[82])))
	F = e
	G = ac
	goto q
o:
	l = c + 1
	if uint32(h) <= uint32(l) {
		e = c
		i = l
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[82])))
	if uint32(ad) <= uint32(b) {
		e = c
		i = l
		goto c
	}
	t = k
	u = c
	goto f
}
func Fn2612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, u, k, v, w, l, n, x, y, z, o, A, p, h int32
	var B, q, C, D, i, r, s, E, j, g, F, G, t, d int32
	e = 3
	c = l1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto h
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f != 92 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 1 {
		goto j
	}
k:
	if base.B2i32(f == 63)|base.B2i32(f == 35) != 0 {
		goto l
	}
	k = 0
m:
	if k == 0 {
		goto n
	}
	if 4294967294 <= uint32(0-e) {
		goto b
	}
	d = l1
a:
	m.StepsLeft = b
	return d
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z != 7 {
		goto d
	}
	o = 1
	A = *(*int32)(unsafe.Add(a, uint32(l6)))
	if A != o {
		goto d
	}
	p = 1
	h = l3 + p
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	q = 0
	if uint32(B-p-h) < 2 {
		i = q
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 25 < uint32((C&223-65)&255) {
		i = q
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	i = base.B2i32(D == 58)
e:
	if i != 0 {
		goto c
	}
	if e == 1 {
		s = o
		goto f
	}
c:
	d = c
	goto a
j:
	if uint32(0-e) < 4294967294 {
		d = l1
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn2596(m, c, 22)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto o
	}
	if x != 0 {
		d = 0
		goto a
	}
	goto b
h:
	if 4294967294 <= uint32(0-e) {
		goto b
	}
	d = l1
	goto a
i:
	if f != 47 {
		goto k
	}
	if 4294967294 <= uint32(0-e) {
		goto b
	}
	d = l1
	goto a
l:
	k = l7
	goto m
n:
	if f != 46 {
		goto p
	}
	l = c
q:
	n = 1
	e = e - n
	c = l + n
	goto g
p:
	if base.B2i32(f != 37)|base.B2i32(uint32(l2) < uint32(c+3)) != 0 {
		d = l1
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if v != 50 {
		d = l1
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if w|32 != 101 {
		d = l1
		goto a
	}
	l = c + 2
	goto q
o:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l6))) = s - 1
	E = *(*int32)(unsafe.Add(a, uint32(l5)))
	j = E
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = j - 1
	if uint32(g) <= uint32(l3) {
		goto s
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j-2))))
	if F != 47 {
		j = g
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	t = g
t:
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
s:
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	t = G
	goto t
}
func Fn2620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, V, g, x, d, j, i, e, k, y, z, W, A, B, C, D int32
	var X, E, F, G, H, I, J, Y, l, K, L, s, N, c, f, O int32
	var P, Z, Q, aa, ab, R, S, t, u, n, o, v, ac, ad, T, U int32
	var w, ae, p, q, r, af, ag, ah int32
	_, _ = X, Y
	h = 0
	V = m.G0
	g = V - 128
	m.G0 = g
	x = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	d = base.B2i32(x == h)
	j = h
	i = l0
	e = h
	k = h
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 14 {
		goto c
	}
	Y = base.B2i32(uint32(e) < uint32(d))
	if uint32(e) < uint32(d) {
		goto d
	}
	l = k
e:
	if x != 0 {
		goto f
	}
	K = l0
g:
	if l == l0+2 {
		goto h
	}
	L = l
i:
	if uint32(e) < uint32(d) {
		goto j
	}
	s = e
k:
	if 2 <= uint32(s) {
		goto l
	}
	N = 0
m:
	c = g
	f = 0
	O = h
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) <= 7 {
		goto o
	}
	af = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(af)
	m.StepsLeft = a - 1
	ag = Fn2649(m, g, c-g, l1)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto p
	}
	m.G0 = g + 128
	m.StepsLeft = a
	return ag
c:
	y = l0 + j
	z = y + 2
	W = int32(*(*uint16)(unsafe.Add(b, uint32(z))))
	if W == 0 {
		goto q
	}
	X = base.B2i32(uint32(e) < uint32(d))
	if uint32(e) < uint32(d) {
		goto r
	}
	E = k
s:
	if uint32(e) < uint32(d) {
		goto t
	}
	F = e
u:
	G = d
	H = i
	I = F
	J = E
v:
	d = G
	j = j + 2
	i = H
	e = I
	k = J
	goto b
q:
	A = 1
	B = int32(*(*uint16)(unsafe.Add(b, uint32(y))))
	if B != 0 {
		goto w
	}
	C = d + A
x:
	if B != 0 {
		goto y
	}
	D = i
z:
	G = C
	H = D
	I = e
	J = k
	goto v
w:
	C = A
	goto x
y:
	D = z
	goto z
r:
	E = i
	goto s
t:
	F = d
	goto u
d:
	l = i
	goto e
f:
	K = l
	goto g
h:
	L = K
	goto i
j:
	s = d
	goto k
l:
	N = L
	goto m
o:
	if O != 0 {
		goto A
	}
B:
	Q = l0 + f<<1
	if Q == N {
		goto C
	}
	S = 0
	t = int32(*(*uint16)(unsafe.Add(b, uint32(Q))))
	if t != 0 {
		goto D
	}
	if g+128-c == 0 {
		goto E
	}
	ad = 48
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ad)
	T = 1
F:
	U = T
G:
	w = U + c
	if f == 7 {
		goto H
	}
	ae = 58
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(ae)
	p = w + 1
	q = f
	r = S
a:
	c = p
	f = q + 1
	O = r
	goto n
A:
	P = 1
	Z = int32(*(*uint16)(unsafe.Add(b, uint32(l0+f<<(uint(P)%32)))))
	if Z == 0 {
		p = c
		q = f
		r = P
		goto a
	}
	goto B
C:
	aa = 58
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aa)
	if f != 0 {
		goto I
	}
	ab = 58
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(ab)
	R = c + 2
J:
	p = R
	q = f + (s - 1)
	r = 1
	goto a
I:
	R = c + 1
	goto J
D:
	u = t
	n = 0
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u != 0 {
		goto L
	}
	o = t
	v = n + (c - 1)
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		T = n
		goto F
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(o&15)+uint32(_consts[84]))))
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(ac)
	o = int32(uint32(o) >> 4)
	v = v - 1
	goto M
L:
	u = int32(uint32(u) >> 4)
	n = n + 1
	goto K
E:
	U = 0
	goto G
H:
	p = w
	q = 7
	r = S
	goto a
p:
	m.StepsLeft = a
	return 0
}
func Fn2631(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, u, v, w, e, i, j, k, x, l, y, z, n, A int32
	var B, o, C, D, E, f, p, q, r, F, s, G, H, t, I, J int32
	var g int32
	_, _ = v, D
	d = m.G0
	c = d + -64
	m.G0 = c
	if l0 < 0 {
		goto c
	}
	if uint32(l0) < 65536 {
		g = 0
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b - 1
	D = Fn2629(m, o, 25, 8762000, d+-20)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8409511
	f = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if f != 0 {
		goto d
	}
	p = 8762000
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	if f != 0 {
		goto f
	}
	q = 8762000
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	if f != 0 {
		goto h
	}
	r = 8762000
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	F = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	s = Fn527(m, F, 0, 8454355, d+-48)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+16))
	t = d + -16
	m.StepsLeft = b - 1
	Fn785(m, H, s, 8438180, 6, t)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return g
c:
	m.StepsLeft = b - 1
	h = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b - 1
	v = Fn2629(m, h, 26, 8762000, d+-20)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8409511
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if e != 0 {
		goto j
	}
	i = 8762000
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if e != 0 {
		goto l
	}
	j = 8762000
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	if e != 0 {
		goto n
	}
	k = 8762000
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	x = *(*int32)(unsafe.Add(a, _consts[85]))
	m.StepsLeft = b - 1
	l = Fn527(m, x, 0, 8454355, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = d + -16
	m.StepsLeft = b - 1
	Fn785(m, z, l, 8438180, 6, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		g = -1
		goto b
	}
a:
	m.StepsLeft = b
	return 0
j:
	i = 8702574
	goto k
l:
	j = e
	goto m
n:
	k = 8702443
	goto o
d:
	p = 8702574
	goto e
f:
	q = f
	goto g
h:
	r = 8702443
	goto i
}
func Fn2829(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, w, c, x, g, y, d, z, A, h, i, B, j, e, C, D int32
	var k, l, E, n, o, p, q, r, s, F, t, u, v, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa int32
	f = 0
	w = m.G0
	c = w - 48
	m.G0 = c
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if x != 2 {
		goto d
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn689(m, d, h)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		n = d
		o = h
		goto f
	}
	j = i
g:
	e = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C == 6 {
		goto h
	}
	k = 2
	m.StepsLeft = a - 1
	l = Fn689(m, e, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		t = l
		goto b
	}
	n = e
	o = k
f:
	p = 9
	q = n
	r = o
	s = 4
i:
	m.StepsLeft = a - 1
	Fn672(m, p, r, 0, s, q)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	m.StepsLeft = a
	return
b:
	base.MemoryFill(m, c, int32(0), int32(48))
	u = 16
	m.StepsLeft = a - 1
	v = Fn10482(m, j+u, t+u, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	H = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = H
	J = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn721(m, l1, 8606526, 6, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn721(m, l1, 8495907, 6, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn721(m, l1, 8461433, 7, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn721(m, l1, 8398346, 7, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn721(m, l1, 8484744, 6, S)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn721(m, l1, 8476891, 7, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn721(m, l1, 8398238, 7, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn721(m, l1, 8398230, 7, Y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn726(m, l1, 8587594, 8, v)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
d:
	g = 2
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		p = 1
		q = f
		r = f
		s = 0
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	A = *(*int32)(unsafe.Add(b, uint32(d)))
	j = A
	goto g
h:
	D = *(*int32)(unsafe.Add(b, uint32(e)))
	t = D
	goto b
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
}
func Fn2831(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aH, e5, o, bz, e6, bA, e7, aa, e8, bB, bC, e9, fa, E, bD, fb int32
	var e, fc, aI, aJ, aK, aL, fd, f, k, fe, r, bE, aM, bF, ff, bG int32
	var ab, F, bH, fg, aN, bI, bJ, bK, ac, fh, bL, bM, aO, bN, fi, bO int32
	var ad, G, bP, fj, aP, bQ, bR, bS, ae, fk, bT, bU, aQ, bV, fl, bW int32
	var af, H, bX, fm, aR, bY, bZ, b0, ag, fn, b1, b2, aS, b3, fo, b4 int32
	var ah, I, b5, fp, aT, b6, b7, b8, fq, b9, fr, ca, p, t, v, aU int32
	var cb, cc, cd, ce, aV, cf, cg, ch, aW, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, ai, aj, aX, aY, aZ, cx, cy, fs int32
	var z, A, J, a0, cz, a1, cA, cB, cC, cD, cE, cF, g, ft, cG, fu int32
	var cH, fv, cI, fw, cJ, fx, cK, fy, cL, fz, cM, fA, fB, cN, cO, cP int32
	var l, cQ, a2, cR, fC, cS, ak, K, cT, fD, a3, cU, cV, cW, al, fE int32
	var cX, cY, a4, cZ, fF, c0, am, L, c1, fG, a5, c2, c3, c4, an, fH int32
	var c5, c6, a6, c7, fI, c8, ao, N, c9, fJ, a7, da, db, dc, ap, fK int32
	var dd, de, a8, df, fL, dg, aq, O, dh, fM, a9, di, dj, dk, fN, b int32
	var w, fO, h, i, fP, s, dl, ba, dm, fQ, dn, ar, P, do, fR, bb int32
	var dp, dq, dr, as, fS, ds, dt, bc, du, fT, dv, at, Q, dw, fU, bd int32
	var dx, dy, dz, au, fV, dA, dB, be, dC, fW, dD, av, R, dE, fX, bf int32
	var dF, dG, dH, aw, fY, dI, dJ, bg, dK, fZ, dL, ax, S, dM, f0, bh int32
	var dN, dO, dP, f1, dQ, f2, dR, q, u, x, bi, dS, dT, dU, dV, bj int32
	var dW, dX, dY, bk, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ay, az, bl, bm, bn, ee, ef, f3, B, C, T, bo, eg int32
	var bp, eh, ei, ej, ek, el, em, j, f4, en, f5, eo, f6, ep, f7, eq int32
	var f8, er, f9, es, ga, et, gb, gc, eu, ev, ew, n, ex, bq, ey, gd int32
	var ez, aA, U, eA, ge, br, eB, eC, eD, aB, gf, eE, eF, bs, eG, gg int32
	var eH, aC, V, eI, gh, bt, eJ, eK, eL, aD, gi, eM, eN, bu, eO, gj int32
	var eP, aE, W, eQ, gk, bv, eR, eS, eT, aF, gl, eU, eV, bw, eW, gm int32
	var eX, aG, X, eY, gn, bx, eZ, e0, e1, gp, c, y, gq, e2, by, Y int32
	var Z, gr, e3, gs, e4, gt int32
	var D int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fg, fj, fm, fp, fD, fG, fJ, fM, fR, fU, fX, f0, ge, gh, gk, gn
	aH = 0
	e5 = m.G0
	o = e5 - 1088
	m.G0 = o
	bz = 1
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e6 != bz {
		goto r
	}
	aa = l0 + 48
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if e8 != 6 {
		goto s
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aa)))
	E = fa
t:
	bD = 16
	fb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e = E + bD
	m.StepsLeft = d - 1
	fc = Fn10596(m, e)
	a = m.M
	d = m.StepsLeft
	if fb == fc {
		goto u
	}
	aI = 9
	aJ = aa
	aK = 1
	aL = bD
l:
	m.StepsLeft = d - 1
	Fn672(m, aI, aK, 0, aL, aJ)
	a = m.M
	d = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto e
	}
m:
	m.G0 = o + 1088
	m.StepsLeft = d
	return
u:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(o)+1072)) = D
	*(*int64)(unsafe.Add(a, uint32(o)+1080)) = D
	*(*int64)(unsafe.Add(a, uint32(o)+1040)) = D
	*(*int64)(unsafe.Add(a, uint32(o)+1048)) = D
	*(*int64)(unsafe.Add(a, uint32(o)+1056)) = D
	*(*int64)(unsafe.Add(a, uint32(o)+1064)) = D
	f = o + 1040 | 8
	k = 0
	fe = m.G0
	r = fe - 16
	switch int32(1) {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 5
	w = -1
c:
	if w != 0 {
		goto x
	}
	h = o + 1072 | 4
	i = 0
	fP = m.G0
	s = fP - 16
	switch i {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = 5
	y = -1
d:
	if y == 0 {
		goto A
	}
	gq = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+1072)) = uint16(gq)
	e2 = -4
B:
	if e2 != 0 {
		goto C
	}
	by = o
D:
	m.StepsLeft = d - 1
	Y = Fn10596(m, by)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Z = Fn4978(m, Y&-8+24)
	a = m.M
	d = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z))) = 94489280513
	e3 = Z + 16
	if Y != 0 {
		goto E
	}
F:
	gs = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+e3))) = uint8(gs)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	goto m
r:
	bA = 1
	m.StepsLeft = d - 1
	Fn671(m, bA, bA)
	a = m.M
	d = m.StepsLeft
	e7 = m.ExcPending
	if e7 == 0 {
		aI = bz
		aJ = aH
		aK = aH
		aL = aH
		goto l
	}
e:
	m.StepsLeft = d
	return
s:
	bB = 1
	m.StepsLeft = d - 1
	bC = Fn689(m, aa, bB)
	a = m.M
	d = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto e
	}
	if bC != 0 {
		E = bC
		goto t
	}
	aI = 9
	aJ = aa
	aK = bB
	aL = 16
	goto l
A:
	e4 = 0
	m.StepsLeft = d - 1
	Fn10345(m, e4, 2, 8435486, e4)
	a = m.M
	d = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto m
a:
	w = b
	goto c
w:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b9 == 58 {
		goto G
	}
	ca = e
H:
	p = 0
	t = ca
	v = -1
	aU = b9
I:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cb = 0
	if base.B2i32(aU&255 == 58)&base.B2i32(v < cb) == cb {
		goto J
	}
	aW = 1
	ci = 0
	*(*uint16)(unsafe.Add(a, uint32(r|p&7<<(uint(aW)%32)))) = uint16(ci)
	cj = t + aW
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if ck == ci {
		goto K
	}
	if p != 7 {
		cN = cj
		cO = p
		cP = ck
		goto n
	}
L:
	w = 0
	goto c
v:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	aM = bE - 48
	if 9 < uint32(aM) {
		b = k
		goto a
	}
	bF = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32(bF-48) {
		goto M
	}
	if bE == 48 {
		b = k
		goto a
	}
	ff = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	bG = 48
	ab = ff - bG
	F = 10
	bH = aM*F + bF - bG
	fg = base.B2i32(uint32(ab) < uint32(F))
	if uint32(ab) < uint32(F) {
		goto N
	}
	aN = bH
O:
	if 255 < uint32(aN) {
		b = k
		goto a
	}
	if uint32(ab) < uint32(F) {
		goto P
	}
	bI = 2
Q:
	bJ = aN
	bK = bI
R:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bJ)
	ac = e + bK
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if fh != 46 {
		b = k
		goto a
	}
	bL = ac + 1
	bM = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	aO = bM - 48
	if 9 < uint32(aO) {
		b = k
		goto a
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(ac)+2)))
	if 9 < uint32(bN-48) {
		goto S
	}
	if bM == 48 {
		b = k
		goto a
	}
	fi = int32(*(*int8)(unsafe.Add(a, uint32(ac)+3)))
	bO = 48
	ad = fi - bO
	G = 10
	bP = aO*G + bN - bO
	fj = base.B2i32(uint32(ad) < uint32(G))
	if uint32(ad) < uint32(G) {
		goto T
	}
	aP = bP
U:
	if 255 < uint32(aP) {
		b = k
		goto a
	}
	if uint32(ad) < uint32(G) {
		goto V
	}
	bQ = 2
W:
	bR = aP
	bS = bQ
X:
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bR)
	ae = bS + bL
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if fk != 46 {
		b = k
		goto a
	}
	bT = ae + 1
	bU = int32(*(*int8)(unsafe.Add(a, uint32(bT))))
	aQ = bU - 48
	if 9 < uint32(aQ) {
		b = k
		goto a
	}
	bV = int32(*(*int8)(unsafe.Add(a, uint32(ae)+2)))
	if 9 < uint32(bV-48) {
		goto Y
	}
	if bU == 48 {
		b = k
		goto a
	}
	fl = int32(*(*int8)(unsafe.Add(a, uint32(ae)+3)))
	bW = 48
	af = fl - bW
	H = 10
	bX = aQ*H + bV - bW
	fm = base.B2i32(uint32(af) < uint32(H))
	if uint32(af) < uint32(H) {
		goto Z
	}
	aR = bX
aa:
	if 255 < uint32(aR) {
		b = k
		goto a
	}
	if uint32(af) < uint32(H) {
		goto ab
	}
	bY = 2
ac:
	bZ = aR
	b0 = bY
ad:
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bZ)
	ag = b0 + bT
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if fn != 46 {
		b = k
		goto a
	}
	b1 = ag + 1
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(b1))))
	aS = b2 - 48
	if 9 < uint32(aS) {
		b = k
		goto a
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(ag)+2)))
	if uint32(b3-48) <= 9 {
		goto ae
	}
	b7 = 1
	b8 = aS
af:
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(b8)
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(b7+b1))))
	w = base.B2i32(fq == 0)
	goto c
M:
	bJ = aM
	bK = 1
	goto R
N:
	aN = ab + bH*F
	goto O
P:
	bI = 3
	goto Q
S:
	bR = aO
	bS = 1
	goto X
T:
	aP = ad + bP*G
	goto U
V:
	bQ = 3
	goto W
Y:
	bZ = aQ
	b0 = 1
	goto ad
Z:
	aR = af + bX*H
	goto aa
ab:
	bY = 3
	goto ac
ae:
	if b2 == 48 {
		b = k
		goto a
	}
	fo = int32(*(*int8)(unsafe.Add(a, uint32(ag)+3)))
	b4 = 48
	ah = fo - b4
	I = 10
	b5 = aS*I + b3 - b4
	fp = base.B2i32(uint32(ah) < uint32(I))
	if uint32(ah) < uint32(I) {
		goto ag
	}
	aT = b5
ah:
	if 255 < uint32(aT) {
		b = k
		goto a
	}
	if uint32(ah) < uint32(I) {
		goto ai
	}
	b6 = 2
aj:
	b7 = b6
	b8 = aT
	goto af
ag:
	aT = ah + b5*I
	goto ah
ai:
	b6 = 3
	goto aj
G:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fr == 58 {
		ca = E + 17
		goto H
	}
	w = 0
	goto c
ak:
	l = 0
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	a2 = cQ - 48
	if 9 < uint32(a2) {
		b = l
		goto a
	}
	cR = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	if 9 < uint32(cR-48) {
		goto al
	}
	if cQ == 48 {
		b = l
		goto a
	}
	fC = int32(*(*int8)(unsafe.Add(a, uint32(A)+2)))
	cS = 48
	ak = fC - cS
	K = 10
	cT = a2*K + cR - cS
	fD = base.B2i32(uint32(ak) < uint32(K))
	if uint32(ak) < uint32(K) {
		goto am
	}
	a3 = cT
an:
	if 255 < uint32(a3) {
		b = l
		goto a
	}
	if uint32(ak) < uint32(K) {
		goto ao
	}
	cU = 2
ap:
	cV = a3
	cW = cU
aq:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(cV)
	al = A + cW
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if fE != 46 {
		b = l
		goto a
	}
	cX = al + 1
	cY = int32(*(*int8)(unsafe.Add(a, uint32(cX))))
	a4 = cY - 48
	if 9 < uint32(a4) {
		b = l
		goto a
	}
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(al)+2)))
	if 9 < uint32(cZ-48) {
		goto ar
	}
	if cY == 48 {
		b = l
		goto a
	}
	fF = int32(*(*int8)(unsafe.Add(a, uint32(al)+3)))
	c0 = 48
	am = fF - c0
	L = 10
	c1 = a4*L + cZ - c0
	fG = base.B2i32(uint32(am) < uint32(L))
	if uint32(am) < uint32(L) {
		goto as
	}
	a5 = c1
at:
	if 255 < uint32(a5) {
		b = l
		goto a
	}
	if uint32(am) < uint32(L) {
		goto au
	}
	c2 = 2
av:
	c3 = a5
	c4 = c2
aw:
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(c3)
	an = c4 + cX
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if fH != 46 {
		b = l
		goto a
	}
	c5 = an + 1
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(c5))))
	a6 = c6 - 48
	if 9 < uint32(a6) {
		b = l
		goto a
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(an)+2)))
	if 9 < uint32(c7-48) {
		goto ax
	}
	if c6 == 48 {
		b = l
		goto a
	}
	fI = int32(*(*int8)(unsafe.Add(a, uint32(an)+3)))
	c8 = 48
	ao = fI - c8
	N = 10
	c9 = a6*N + c7 - c8
	fJ = base.B2i32(uint32(ao) < uint32(N))
	if uint32(ao) < uint32(N) {
		goto ay
	}
	a7 = c9
az:
	if 255 < uint32(a7) {
		b = l
		goto a
	}
	if uint32(ao) < uint32(N) {
		goto aA
	}
	da = 2
aB:
	db = a7
	dc = da
aC:
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(db)
	ap = dc + c5
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if fK != 46 {
		b = l
		goto a
	}
	dd = ap + 1
	de = int32(*(*int8)(unsafe.Add(a, uint32(dd))))
	a8 = de - 48
	if 9 < uint32(a8) {
		b = l
		goto a
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(ap)+2)))
	if uint32(df-48) <= 9 {
		goto aD
	}
	dj = 1
	dk = a8
aE:
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(dk)
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(dj+dd))))
	b = base.B2i32(fN == 0)
	goto a
n:
	p = p + 1
	t = cN
	v = cO
	aU = cP
	goto I
aF:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	cN = aX + 1
	cO = v
	cP = fB
	goto n
h:
	if J < 0 {
		goto i
	}
	cz = 1
	a1 = r + J<<(uint(cz)%32)
	cA = (z-J)<<(uint(cz)%32) + 2
	if cA != 0 {
		goto aG
	}
aH:
	if 6 < z {
		goto i
	}
	cB = 1
	cC = 7 - z
	if cC <= cB {
		goto aI
	}
	cD = cC
aJ:
	cE = cD << 1
	if cE == 0 {
		goto i
	}
	base.MemoryFill(m, a1, int32(0), cE)
i:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	g = 8
	ft = cF<<(uint(g)%32) | int32(uint32(cF)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ft)
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	fu = cG<<(uint(g)%32) | int32(uint32(cG)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(fu)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	fv = cH<<(uint(g)%32) | int32(uint32(cH)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fv)
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	fw = cI<<(uint(g)%32) | int32(uint32(cI)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(fw)
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	fx = cJ<<(uint(g)%32) | int32(uint32(cJ)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(fx)
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(r)+10)))
	fy = cK<<(uint(g)%32) | int32(uint32(cK)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(fy)
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(r)+12)))
	fz = cL<<(uint(g)%32) | int32(uint32(cL)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(fz)
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(r)+14)))
	fA = cM<<(uint(g)%32) | int32(uint32(cM)>>(uint(g)%32))
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(fA)
	if a0 == 0 {
		goto ak
	}
	w = 1
	goto c
f:
	*(*uint16)(unsafe.Add(a, uint32(r|p&7<<1))) = uint16(ai)
	aX = t + aj
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if aY == 0 {
		goto aK
	}
	aZ = 0
	if p == 7 {
		b = aZ
		goto a
	}
	if aY == 58 {
		goto aF
	}
	if base.B2i32(v < 0)&base.B2i32(uint32(p) <= 5)|base.B2i32(aY != 46) != 0 {
		b = aZ
		goto a
	}
	cx = 1
	cy = p + cx
	fs = 0
	*(*uint16)(unsafe.Add(a, uint32(r|cy&7<<(uint(cx)%32)))) = uint16(fs)
	z = cy
	A = t
	J = v
	a0 = aZ
	goto h
o:
	cm = 4
	cn = cl + aV<<(uint(cm)%32)
	co = int32(*(*int8)(unsafe.Add(a, uint32(t)+2)))
	cp = co - 48
	if 10 <= uint32(cp) {
		goto aL
	}
	cr = cp
aM:
	cs = cn<<(uint(cm)%32) + cr
	ct = int32(*(*int8)(unsafe.Add(a, uint32(t)+3)))
	cu = ct - 48
	if 10 <= uint32(cu) {
		goto aN
	}
	cw = cu
aO:
	ai = cs<<4 + cw
	aj = 4
	goto f
aP:
	cl = ch - 87
	goto o
J:
	cc = base.I32_extend8_s(aU)
	cd = cc - 48
	if 10 <= uint32(cd) {
		goto aQ
	}
	aV = cd
aR:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	cg = cf - 48
	if uint32(cg) < 10 {
		cl = cg
		goto o
	}
	ch = cf | 32
	if uint32(ch-97) <= 5 {
		goto aP
	}
	ai = aV
	aj = 1
	goto f
aQ:
	ce = cc | 32
	if 5 < uint32(ce-97) {
		goto L
	}
	aV = ce - 87
	goto aR
K:
	z = p
	A = cj
	J = p
	a0 = aW
	goto h
aS:
	ai = cs
	aj = 3
	goto f
aT:
	ai = cn
	aj = 2
	goto f
aL:
	cq = co | 32
	if 5 < uint32(cq-97) {
		goto aT
	}
	cr = cq - 87
	goto aM
aN:
	cv = ct | 32
	if 5 < uint32(cv-97) {
		goto aS
	}
	cw = cv - 87
	goto aO
aK:
	if base.B2i32(p == 7)|base.B2i32(0 <= v) != 0 {
		z = p
		A = t
		J = v
		a0 = 1
		goto h
	}
	w = 0
	goto c
aG:
	base.MemoryCopy(m, a1-z<<1+14, a1, cA)
	goto aH
aI:
	cD = cB
	goto aJ
al:
	cV = a2
	cW = 1
	goto aq
am:
	a3 = ak + cT*K
	goto an
ao:
	cU = 3
	goto ap
ar:
	c3 = a4
	c4 = 1
	goto aw
as:
	a5 = am + c1*L
	goto at
au:
	c2 = 3
	goto av
ax:
	db = a6
	dc = 1
	goto aC
ay:
	a7 = ao + c9*N
	goto az
aA:
	da = 3
	goto aB
aD:
	if de == 48 {
		b = l
		goto a
	}
	fL = int32(*(*int8)(unsafe.Add(a, uint32(ap)+3)))
	dg = 48
	aq = fL - dg
	O = 10
	dh = a8*O + df - dg
	fM = base.B2i32(uint32(aq) < uint32(O))
	if uint32(aq) < uint32(O) {
		goto aU
	}
	a9 = dh
aV:
	if 255 < uint32(a9) {
		b = l
		goto a
	}
	if uint32(aq) < uint32(O) {
		goto aW
	}
	di = 2
aX:
	dj = di
	dk = a9
	goto aE
aU:
	a9 = aq + dh*O
	goto aV
aW:
	di = 3
	goto aX
x:
	fO = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+1040)) = uint16(fO)
	e2 = -4
	goto B
b:
	y = c
	goto d
z:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dQ == 58 {
		goto aY
	}
	dR = e
aZ:
	q = 0
	u = dR
	x = -1
	bi = dQ
a0:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dS = 0
	if base.B2i32(bi&255 == 58)&base.B2i32(x < dS) == dS {
		goto a1
	}
	bk = 1
	dZ = 0
	*(*uint16)(unsafe.Add(a, uint32(s|q&7<<(uint(bk)%32)))) = uint16(dZ)
	d0 = u + bk
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if d1 == dZ {
		goto a2
	}
	if q != 7 {
		eu = d0
		ev = q
		ew = d1
		goto p
	}
a3:
	y = 0
	goto d
y:
	dl = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ba = dl - 48
	if 9 < uint32(ba) {
		c = i
		goto b
	}
	dm = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32(dm-48) {
		goto a4
	}
	if dl == 48 {
		c = i
		goto b
	}
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	dn = 48
	ar = fQ - dn
	P = 10
	do = ba*P + dm - dn
	fR = base.B2i32(uint32(ar) < uint32(P))
	if uint32(ar) < uint32(P) {
		goto a5
	}
	bb = do
a6:
	if 255 < uint32(bb) {
		c = i
		goto b
	}
	if uint32(ar) < uint32(P) {
		goto a7
	}
	dp = 2
a8:
	dq = bb
	dr = dp
a9:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(dq)
	as = e + dr
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if fS != 46 {
		c = i
		goto b
	}
	ds = as + 1
	dt = int32(*(*int8)(unsafe.Add(a, uint32(ds))))
	bc = dt - 48
	if 9 < uint32(bc) {
		c = i
		goto b
	}
	du = int32(*(*int8)(unsafe.Add(a, uint32(as)+2)))
	if 9 < uint32(du-48) {
		goto ba
	}
	if dt == 48 {
		c = i
		goto b
	}
	fT = int32(*(*int8)(unsafe.Add(a, uint32(as)+3)))
	dv = 48
	at = fT - dv
	Q = 10
	dw = bc*Q + du - dv
	fU = base.B2i32(uint32(at) < uint32(Q))
	if uint32(at) < uint32(Q) {
		goto bb
	}
	bd = dw
bc:
	if 255 < uint32(bd) {
		c = i
		goto b
	}
	if uint32(at) < uint32(Q) {
		goto bd
	}
	dx = 2
be:
	dy = bd
	dz = dx
bf:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(dy)
	au = dz + ds
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if fV != 46 {
		c = i
		goto b
	}
	dA = au + 1
	dB = int32(*(*int8)(unsafe.Add(a, uint32(dA))))
	be = dB - 48
	if 9 < uint32(be) {
		c = i
		goto b
	}
	dC = int32(*(*int8)(unsafe.Add(a, uint32(au)+2)))
	if 9 < uint32(dC-48) {
		goto bg
	}
	if dB == 48 {
		c = i
		goto b
	}
	fW = int32(*(*int8)(unsafe.Add(a, uint32(au)+3)))
	dD = 48
	av = fW - dD
	R = 10
	dE = be*R + dC - dD
	fX = base.B2i32(uint32(av) < uint32(R))
	if uint32(av) < uint32(R) {
		goto bh
	}
	bf = dE
bi:
	if 255 < uint32(bf) {
		c = i
		goto b
	}
	if uint32(av) < uint32(R) {
		goto bj
	}
	dF = 2
bk:
	dG = bf
	dH = dF
bl:
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(dG)
	aw = dH + dA
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if fY != 46 {
		c = i
		goto b
	}
	dI = aw + 1
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(dI))))
	bg = dJ - 48
	if 9 < uint32(bg) {
		c = i
		goto b
	}
	dK = int32(*(*int8)(unsafe.Add(a, uint32(aw)+2)))
	if uint32(dK-48) <= 9 {
		goto bm
	}
	dO = 1
	dP = bg
bn:
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(dP)
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(dO+dI))))
	y = base.B2i32(f1 == 0)
	goto d
a4:
	dq = ba
	dr = 1
	goto a9
a5:
	bb = ar + do*P
	goto a6
a7:
	dp = 3
	goto a8
ba:
	dy = bc
	dz = 1
	goto bf
bb:
	bd = at + dw*Q
	goto bc
bd:
	dx = 3
	goto be
bg:
	dG = be
	dH = 1
	goto bl
bh:
	bf = av + dE*R
	goto bi
bj:
	dF = 3
	goto bk
bm:
	if dJ == 48 {
		c = i
		goto b
	}
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(aw)+3)))
	dL = 48
	ax = fZ - dL
	S = 10
	dM = bg*S + dK - dL
	f0 = base.B2i32(uint32(ax) < uint32(S))
	if uint32(ax) < uint32(S) {
		goto bo
	}
	bh = dM
bp:
	if 255 < uint32(bh) {
		c = i
		goto b
	}
	if uint32(ax) < uint32(S) {
		goto bq
	}
	dN = 2
br:
	dO = dN
	dP = bh
	goto bn
bo:
	bh = ax + dM*S
	goto bp
bq:
	dN = 3
	goto br
aY:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if f2 == 58 {
		dR = E + 17
		goto aZ
	}
	y = 0
	goto d
bs:
	n = 0
	ex = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	bq = ex - 48
	if 9 < uint32(bq) {
		c = n
		goto b
	}
	ey = int32(*(*int8)(unsafe.Add(a, uint32(C)+1)))
	if 9 < uint32(ey-48) {
		goto bt
	}
	if ex == 48 {
		c = n
		goto b
	}
	gd = int32(*(*int8)(unsafe.Add(a, uint32(C)+2)))
	ez = 48
	aA = gd - ez
	U = 10
	eA = bq*U + ey - ez
	ge = base.B2i32(uint32(aA) < uint32(U))
	if uint32(aA) < uint32(U) {
		goto bu
	}
	br = eA
bv:
	if 255 < uint32(br) {
		c = n
		goto b
	}
	if uint32(aA) < uint32(U) {
		goto bw
	}
	eB = 2
bx:
	eC = br
	eD = eB
by:
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(eC)
	aB = C + eD
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if gf != 46 {
		c = n
		goto b
	}
	eE = aB + 1
	eF = int32(*(*int8)(unsafe.Add(a, uint32(eE))))
	bs = eF - 48
	if 9 < uint32(bs) {
		c = n
		goto b
	}
	eG = int32(*(*int8)(unsafe.Add(a, uint32(aB)+2)))
	if 9 < uint32(eG-48) {
		goto bz
	}
	if eF == 48 {
		c = n
		goto b
	}
	gg = int32(*(*int8)(unsafe.Add(a, uint32(aB)+3)))
	eH = 48
	aC = gg - eH
	V = 10
	eI = bs*V + eG - eH
	gh = base.B2i32(uint32(aC) < uint32(V))
	if uint32(aC) < uint32(V) {
		goto bA
	}
	bt = eI
bB:
	if 255 < uint32(bt) {
		c = n
		goto b
	}
	if uint32(aC) < uint32(V) {
		goto bC
	}
	eJ = 2
bD:
	eK = bt
	eL = eJ
bE:
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(eK)
	aD = eL + eE
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if gi != 46 {
		c = n
		goto b
	}
	eM = aD + 1
	eN = int32(*(*int8)(unsafe.Add(a, uint32(eM))))
	bu = eN - 48
	if 9 < uint32(bu) {
		c = n
		goto b
	}
	eO = int32(*(*int8)(unsafe.Add(a, uint32(aD)+2)))
	if 9 < uint32(eO-48) {
		goto bF
	}
	if eN == 48 {
		c = n
		goto b
	}
	gj = int32(*(*int8)(unsafe.Add(a, uint32(aD)+3)))
	eP = 48
	aE = gj - eP
	W = 10
	eQ = bu*W + eO - eP
	gk = base.B2i32(uint32(aE) < uint32(W))
	if uint32(aE) < uint32(W) {
		goto bG
	}
	bv = eQ
bH:
	if 255 < uint32(bv) {
		c = n
		goto b
	}
	if uint32(aE) < uint32(W) {
		goto bI
	}
	eR = 2
bJ:
	eS = bv
	eT = eR
bK:
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(eS)
	aF = eT + eM
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if gl != 46 {
		c = n
		goto b
	}
	eU = aF + 1
	eV = int32(*(*int8)(unsafe.Add(a, uint32(eU))))
	bw = eV - 48
	if 9 < uint32(bw) {
		c = n
		goto b
	}
	eW = int32(*(*int8)(unsafe.Add(a, uint32(aF)+2)))
	if uint32(eW-48) <= 9 {
		goto bL
	}
	e0 = 1
	e1 = bw
bM:
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(e1)
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(e0+eU))))
	c = base.B2i32(gp == 0)
	goto b
p:
	q = q + 1
	u = eu
	x = ev
	bi = ew
	goto a0
bN:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+1)))
	eu = bl + 1
	ev = x
	ew = gc
	goto p
j:
	if T < 0 {
		goto k
	}
	eg = 1
	bp = s + T<<(uint(eg)%32)
	eh = (B-T)<<(uint(eg)%32) + 2
	if eh != 0 {
		goto bO
	}
bP:
	if 6 < B {
		goto k
	}
	ei = 1
	ej = 7 - B
	if ej <= ei {
		goto bQ
	}
	ek = ej
bR:
	el = ek << 1
	if el == 0 {
		goto k
	}
	base.MemoryFill(m, bp, int32(0), el)
k:
	em = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	j = 8
	f4 = em<<(uint(j)%32) | int32(uint32(em)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(f4)
	en = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	f5 = en<<(uint(j)%32) | int32(uint32(en)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(f5)
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	f6 = eo<<(uint(j)%32) | int32(uint32(eo)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(f6)
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	f7 = ep<<(uint(j)%32) | int32(uint32(ep)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(f7)
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(s)+8)))
	f8 = eq<<(uint(j)%32) | int32(uint32(eq)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(f8)
	er = int32(*(*uint16)(unsafe.Add(a, uint32(s)+10)))
	f9 = er<<(uint(j)%32) | int32(uint32(er)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(f9)
	es = int32(*(*uint16)(unsafe.Add(a, uint32(s)+12)))
	ga = es<<(uint(j)%32) | int32(uint32(es)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(ga)
	et = int32(*(*uint16)(unsafe.Add(a, uint32(s)+14)))
	gb = et<<(uint(j)%32) | int32(uint32(et)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(gb)
	if bo == 0 {
		goto bs
	}
	y = 1
	goto d
g:
	*(*uint16)(unsafe.Add(a, uint32(s|q&7<<1))) = uint16(ay)
	bl = u + az
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if bm == 0 {
		goto bS
	}
	bn = 0
	if q == 7 {
		c = bn
		goto b
	}
	if bm == 58 {
		goto bN
	}
	if base.B2i32(x < 0)&base.B2i32(uint32(q) <= 5)|base.B2i32(bm != 46) != 0 {
		c = bn
		goto b
	}
	ee = 1
	ef = q + ee
	f3 = 0
	*(*uint16)(unsafe.Add(a, uint32(s|ef&7<<(uint(ee)%32)))) = uint16(f3)
	B = ef
	C = u
	T = x
	bo = bn
	goto j
q:
	d3 = 4
	d4 = d2 + bj<<(uint(d3)%32)
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(u)+2)))
	d6 = d5 - 48
	if 10 <= uint32(d6) {
		goto bT
	}
	d8 = d6
bU:
	d9 = d4<<(uint(d3)%32) + d8
	ea = int32(*(*int8)(unsafe.Add(a, uint32(u)+3)))
	eb = ea - 48
	if 10 <= uint32(eb) {
		goto bV
	}
	ed = eb
bW:
	ay = d9<<4 + ed
	az = 4
	goto g
bX:
	d2 = dY - 87
	goto q
a1:
	dT = base.I32_extend8_s(bi)
	dU = dT - 48
	if 10 <= uint32(dU) {
		goto bY
	}
	bj = dU
bZ:
	dW = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	dX = dW - 48
	if uint32(dX) < 10 {
		d2 = dX
		goto q
	}
	dY = dW | 32
	if uint32(dY-97) <= 5 {
		goto bX
	}
	ay = bj
	az = 1
	goto g
bY:
	dV = dT | 32
	if 5 < uint32(dV-97) {
		goto a3
	}
	bj = dV - 87
	goto bZ
a2:
	B = q
	C = d0
	T = q
	bo = bk
	goto j
b0:
	ay = d9
	az = 3
	goto g
b1:
	ay = d4
	az = 2
	goto g
bT:
	d7 = d5 | 32
	if 5 < uint32(d7-97) {
		goto b1
	}
	d8 = d7 - 87
	goto bU
bV:
	ec = ea | 32
	if 5 < uint32(ec-97) {
		goto b0
	}
	ed = ec - 87
	goto bW
bS:
	if base.B2i32(q == 7)|base.B2i32(0 <= x) != 0 {
		B = q
		C = u
		T = x
		bo = 1
		goto j
	}
	y = 0
	goto d
bO:
	base.MemoryCopy(m, bp-B<<1+14, bp, eh)
	goto bP
bQ:
	ek = ei
	goto bR
bt:
	eC = bq
	eD = 1
	goto by
bu:
	br = aA + eA*U
	goto bv
bw:
	eB = 3
	goto bx
bz:
	eK = bs
	eL = 1
	goto bE
bA:
	bt = aC + eI*V
	goto bB
bC:
	eJ = 3
	goto bD
bF:
	eS = bu
	eT = 1
	goto bK
bG:
	bv = aE + eQ*W
	goto bH
bI:
	eR = 3
	goto bJ
bL:
	if eV == 48 {
		c = n
		goto b
	}
	gm = int32(*(*int8)(unsafe.Add(a, uint32(aF)+3)))
	eX = 48
	aG = gm - eX
	X = 10
	eY = bw*X + eW - eX
	gn = base.B2i32(uint32(aG) < uint32(X))
	if uint32(aG) < uint32(X) {
		goto b2
	}
	bx = eY
b3:
	if 255 < uint32(bx) {
		c = n
		goto b
	}
	if uint32(aG) < uint32(X) {
		goto b4
	}
	eZ = 2
b5:
	e0 = eZ
	e1 = bx
	goto bM
b2:
	bx = aG + eY*X
	goto b3
b4:
	eZ = 3
	goto b5
C:
	by = e
	goto D
E:
	base.MemoryCopy(m, e3, by, Y)
	goto F
}
func Fn2926(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, k, B, l, n, C, D, e, E, F, G, H, o, p int32
	var q, r, f, s, I, t, u, J, K, g, h, i, j, L, N, v int32
	var O, P, Q, R, c, w, S, T, U, V, x, y, W int32
	z = m.G0
	d = z - 16
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto f
	}
	n = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 9 {
		goto g
	}
h:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[64]))
	if p != 0 {
		goto i
	}
	q = 9
j:
	if p != 0 {
		goto k
	}
	r = 14
l:
	g = o
	h = q
	i = n
	j = r
b:
	m.StepsLeft = b - 1
	Fn672(m, h, g, 0, j, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	if 3 <= uint32(v) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = m.G0
	c = R - 80
	m.G0 = c
	w = 0
	base.MemoryFill(m, c+12, w, int32(68))
	S = Q << 3 & 24
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9
	m.StepsLeft = b - 1
	T = Fn3129(m, s, 7, w, c+8)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.G0 = c + 80
	if T != 0 {
		goto n
	}
	x = V
o:
	if x != 0 {
		goto p
	}
	y = 3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	m.StepsLeft = b - 1
	Fn3053(m, s)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
r:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = N
	goto d
f:
	k = 2
	m.StepsLeft = b - 1
	Fn671(m, k, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		l = 0
		g = l
		h = 1
		i = 0
		j = l
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	f = l0 - -64
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 4 {
		goto s
	}
	u = 2
	m.StepsLeft = b - 1
	J = Fn696(m, f, d+12, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto r
	}
	g = u
	h = 9
	i = f
	j = 0
	goto b
g:
	D = *(*int32)(unsafe.Add(a, _consts[86]))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D == E {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[87]))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F == G {
		goto e
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
i:
	q = o
	goto j
k:
	r = 0
	goto l
s:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	v = t
	goto d
m:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8627927, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
n:
	x = -1
	goto o
p:
	y = 2
	goto q
}
func Fn2950(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, v, j, w, g, x, y, k, l, z, n, o, p, q, A int32
	var r, f, B, C, D, E, F, c, s, d, G, H, I, J, e, K int32
	var t, L, u int32
	h = 0
	i = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != i {
		goto d
	}
	g = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn689(m, g, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		r = l
		goto b
	}
	n = g
	o = 9
	p = k
	q = 4
f:
	m.StepsLeft = b - 1
	Fn672(m, o, p, 0, q, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	f = Fn4503(m, 12628508, r)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
d:
	j = 1
	m.StepsLeft = b - 1
	Fn671(m, j, j)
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
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	r = y
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	m.StepsLeft = b
	return
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B == 7 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&64 != 0 {
		u = c
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch d {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	if s&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	t = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(L)
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	C = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn2951(m, E, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[88])))
	u = I
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	G = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	m.StepsLeft = b
	return
k:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return
l:
	base.MemoryCopy(m, t, c+16, d)
	goto m
}
func Fn2960(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, u, b, v, w, x, y, n, z, o, e, A, f, B, p, q int32
	var C, D, d, g, E, F, h, r, i, s, G, H, j, t, I, J int32
	var K int32
	var k int64
	_ = J
	l = 0
	u = m.G0
	b = u - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	m.StepsLeft = c - 1
	w = Fn709(m, v, 8686514, b)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto c
	}
d:
	m.G0 = b + 112
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y == 12716880 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f != 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto b
	}
	q = 0
	m.StepsLeft = c - 1
	C = Fn4981(m, p, 16, q)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	d = 8
	g = q
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(E) <= uint32(g) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = F + d
	r = 8
	i = *(*int32)(unsafe.Add(a, uint32(h-r)))
	s = 4
	G = *(*int32)(unsafe.Add(a, uint32(h-s)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = H + d
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j-s))) = G
	*(*int32)(unsafe.Add(a, uint32(j-r))) = i
	if t&65280 != 0 {
		goto l
	}
m:
	d = d + 16
	g = g + 1
	goto k
e:
	m.StepsLeft = c - 1
	n = Fn4963(m)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, n, o, int32(156))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
	goto j
b:
	m.StepsLeft = c - 1
	J = Fn2961(m, b+32)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	goto m
}
func Fn3072(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, d, K, o, L, e, N, p, q, O, r, f, s, P, Q int32
	var t, g, R, u, v, S, w, x, y, T, i, z, A, U, B, C int32
	var j, k, l, n, V, D, c, W, X, Y, E, F, Z, aa, G, ab int32
	var H, ac, ad, I, ae int32
	_ = aa
	h = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != 2 {
		goto g
	}
	e = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N != 6 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r != 0 {
		f = r
		goto c
	}
	t = 0
i:
	g = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 6 {
		goto j
	}
	u = 2
	m.StepsLeft = b - 1
	v = Fn689(m, g, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if v != 0 {
		i = v
		goto d
	}
	w = g
	x = u
	y = 16
k:
	j = w
	k = x
	l = y
	n = 9
e:
	m.StepsLeft = b - 1
	Fn672(m, n, k, 0, l, j)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
l:
	D = 0
	m.StepsLeft = b - 1
	c = Fn1590(m, A, z, D, D)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 64 <= uint32(X) {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	E = 16
	m.StepsLeft = b - 1
	F = Fn10385(m, t+E, c+E, d+12, 5)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 0 <= F {
		goto o
	}
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ac&64 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	I = ad - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
g:
	o = 2
	m.StepsLeft = b - 1
	Fn671(m, o, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		j = h
		k = h
		l = h
		n = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	j = B
	k = C
	l = 16
	n = 9
	goto e
d:
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	A = i + 16
	m.StepsLeft = b - 1
	U = Fn10596(m, A)
	a = m.M
	b = m.StepsLeft
	if z == U {
		goto l
	}
	B = g
	C = 2
	goto f
j:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	i = T
	goto d
c:
	s = 16
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Q = Fn10596(m, f+s)
	a = m.M
	b = m.StepsLeft
	if P == Q {
		t = f
		goto i
	}
	w = e
	x = 1
	y = s
	goto k
h:
	p = 1
	m.StepsLeft = b - 1
	q = Fn689(m, e, p)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q == 0 {
		B = e
		C = p
		goto f
	}
	f = q
	goto c
m:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(Y)
	goto n
o:
	m.StepsLeft = b - 1
	aa = Fn10426(m, F)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	ab = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if ab&64 != 0 {
		goto q
	}
	H = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	goto p
q:
	H = 6
	goto r
}
func Fn3112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, E, c, i, d, F, G, u, H, v, w, I, k, J, x, y int32
	var K, L, e, q, z, N, g, O, r, l, n, P, Q, f, s, A int32
	var R, h, S, B, t, o, p int32
	var C, D, T, U int64
	j = 0
	E = m.G0
	c = E - 65552
	m.G0 = c
	i = l2
	d = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		o = d
		p = j
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if F != 2 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	if G&1 == 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if uint64(C) <= 2147482 {
		goto h
	}
	u = -1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	v = 1
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[89]))) = v
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[90]))) = H
	m.StepsLeft = a - 1
	w = Fn10412(m, c+65544, v, u)
	b = m.M
	a = m.StepsLeft
	I = int32(*(*int16)(unsafe.Add(b, uint32(c)+uint32(_consts[91]))))
	if 0 < w {
		goto i
	}
	k = w
j:
	if k != -1 {
		goto k
	}
	J = *(*int32)(unsafe.Add(b, _consts[16]))
	if J == 27 {
		goto d
	}
k:
	if k == 0 {
		o = d
		p = j
		goto a
	}
	if k < 0 {
		t = d
		goto b
	}
c:
	x = 65536
	if uint32(x) <= uint32(i) {
		goto l
	}
	y = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)))
	L = m.G0
	e = L - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = c
	m.StepsLeft = a - 1
	q = Fn10429(m, K, e+8, 1, e+4)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(b, uint32(e)+4))
	g = N
n:
	m.G0 = e + 16
	if g < 0 {
		goto o
	}
p:
	if g < 0 {
		t = d
		goto b
	}
	if g == 0 {
		o = d
		p = j
		goto a
	}
	r = c
	l = g
	n = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l != 0 {
		goto f
	}
	if l2 != -1 {
		goto r
	}
	B = 0
s:
	i = i - B
	d = n
	goto g
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = o
	m.G0 = c + 65552
	m.StepsLeft = a
	return p
t:
	o = t
	p = -1
	goto a
b:
	goto t
h:
	D = 1000
	T = *(*int64)(unsafe.Add(b, uint32(l0)+16))
	U = base.I64_div_s(T, D)
	u = base.I32_wrap_i64(C*D + U)
	goto d
i:
	k = I
	goto j
l:
	y = x
	goto e
m:
	if q == 76 {
		goto u
	}
	z = q
v:
	*(*int32)(unsafe.Add(b, _consts[16])) = z
	g = -1
	goto n
u:
	z = 8
	goto v
o:
	O = *(*int32)(unsafe.Add(b, _consts[16]))
	if O == 27 {
		goto e
	}
	goto p
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(l1)))
	Q = m.G0
	f = Q - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = r
	m.StepsLeft = a - 1
	s = Fn10431(m, P, f+8, 1, f+4)
	b = m.M
	a = m.StepsLeft
	if s != 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(b, uint32(f)+4))
	h = R
x:
	m.G0 = f + 16
	if h < 0 {
		goto y
	}
z:
	if h <= 0 {
		t = n
		goto b
	}
	r = r + h
	l = l - h
	n = h + n
	goto q
w:
	if s == 76 {
		goto A
	}
	A = s
B:
	*(*int32)(unsafe.Add(b, _consts[16])) = A
	h = -1
	goto x
A:
	A = 8
	goto B
y:
	S = *(*int32)(unsafe.Add(b, _consts[16]))
	if S == 27 {
		goto f
	}
	goto z
r:
	B = g
	goto s
}
func Fn3135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, y, W, u, z, i, d, g, v, h, l, A, X, Y, B, n int32
	var Z, o, p, q, C, j, D, aa, ab, e, E, f, F, G, ac, H int32
	var I, ad, ae, J, K, c, L, w, x, N, af, ag, O, P, Q, ah int32
	var ai, R, S, T, aj, ak, al, am, U, an, r, s, k, ao, V int32
	_ = ae
	t = 0
	if l2 != 0 {
		goto g
	}
	y = l1
h:
	if y != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	u = l2
	z = W
	i = l1
	d = l1
	g = t
	v = t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = u - 1
	l = z
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	if l != A {
		goto k
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+64)))
	if ah&8 != 0 {
		r = i
		s = d
		k = g
		goto a
	}
	if l1 == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	if uint32(h) < uint32(R) {
		goto m
	}
	S = R
n:
	T = S
o:
	m.StepsLeft = a - 1
	aj = Fn3124(m, l0, T)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	if aj != -1 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+65)))
	if al&2 == 0 {
		goto e
	}
	if l1 != 0 {
		V = 0
		goto f
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
g:
	y = t
	goto h
f:
	m.StepsLeft = a
	return V
p:
	if k == 0 {
		goto c
	}
	ao = 0
	*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(ao)
	if l3 != 0 {
		goto q
	}
r:
	V = s
	goto f
a:
	goto p
k:
	X = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	B = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	n = Y - B
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	o = Z + B
	p = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if p&4 != 0 {
		goto s
	}
	if p&8 != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	ab = Fn10582(m, o, 10, n)
	b = m.M
	a = m.StepsLeft
	e = ab
b:
	E = l + X
	if e != 0 {
		goto u
	}
	f = A - l
v:
	F = 0
	G = base.B2i32(e != F)
	if l1 == F {
		goto w
	}
	ae = base.B2i32(uint32(f) < uint32(h))
	if uint32(f) < uint32(h) {
		goto x
	}
	J = h
y:
	if uint32(f) < uint32(h) {
		goto z
	}
	K = 1
A:
	c = J
	L = K
	w = i
	x = d
	N = v
B:
	if c != 0 {
		goto C
	}
D:
	af = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	*(*int32)(unsafe.Add(b, uint32(l0)+104)) = af + c
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	O = ag + c
	*(*int32)(unsafe.Add(b, uint32(l0)+116)) = O
	P = c + g
	Q = c + w
	if L == 0 {
		u = u - c
		z = O
		i = Q
		d = x
		g = P
		v = N
		goto i
	}
	r = Q
	s = x
	k = P
	goto a
s:
	m.StepsLeft = a - 1
	q = Fn10582(m, o, 13, n)
	b = m.M
	a = m.StepsLeft
	C = 0
	m.StepsLeft = a - 1
	j = Fn10582(m, o, 10, n)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(q == C)|base.B2i32(j == q+1) == C {
		goto E
	}
	if j == 0 {
		e = 0
		goto b
	}
F:
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = p & -5
	e = j
	goto b
E:
	if uint32(j) < uint32(q) {
		goto G
	}
	D = 0
H:
	if D != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+84)) = p&-13 | 8
	e = q
	goto b
G:
	D = j
	goto H
t:
	m.StepsLeft = a - 1
	aa = Fn10582(m, o, 13, n)
	b = m.M
	a = m.StepsLeft
	e = aa
	goto b
u:
	f = e - E + 1
	goto v
w:
	ac = *(*int32)(unsafe.Add(b, _consts[77]))
	if ac != 0 {
		r = i
		s = d
		k = g
		goto a
	}
	H = f + v + 1
	m.StepsLeft = a - 1
	I = Fn4979(m, d, H)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		c = f
		L = G
		w = I + g
		x = I
		N = H
		goto B
	}
d:
	m.StepsLeft = a
	return 0
x:
	J = f
	goto y
z:
	K = G
	goto A
C:
	base.MemoryCopy(m, w, E, c)
	goto D
e:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	an = *(*int32)(unsafe.Add(b, uint32(l0)+120))
	if U != an {
		l = U
		goto j
	}
	r = i
	s = d
	k = g
	goto a
l:
	ai = *(*int32)(unsafe.Add(b, uint32(l0)+124))
	T = ai
	goto o
m:
	S = h
	goto n
q:
	*(*int32)(unsafe.Add(b, uint32(l3))) = k
	goto r
}
func Fn3392(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, q, i, j, k, r, s, t, l, u, n, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3390(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return l1 + 56
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3293(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if I <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != K {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	o = X
	p = base.F64_convert_i32_s(E)
	goto e
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != D {
		goto d
	}
	goto c
q:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(G)
	p = aa
	goto e
r:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	o = Y
	p = Z
	goto e
t:
	m.StepsLeft = b - 1
	L = Fn4733(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3393(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, q, i, j, k, r, s, t, l, u, n, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3390(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3293(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if I <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != K {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	o = X
	p = base.F64_convert_i32_s(E)
	goto e
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != D {
		goto d
	}
	goto c
q:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(G)
	p = aa
	goto e
r:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	o = Y
	p = Z
	goto e
t:
	m.StepsLeft = b - 1
	L = Fn4733(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3401(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, q, i, j, k, r, s, t, l, u, n, N, O, g, P int32
	var v, Q, w, R, S, T, U, x, V, W, X, y int32
	var Y, Z, aa, ab, o, p float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	T = Fn3390(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = T
l:
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return l1 + 56
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3293(m, l0, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		g = 1
		goto f
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != L {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if P == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Y
	p = base.F64_convert_i32_s(F)
	goto e
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != E {
		goto d
	}
	goto c
q:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(H)
	p = ab
	goto e
r:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	o = Z
	p = aa
	goto e
t:
	m.StepsLeft = b - 1
	N = Fn4733(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
m:
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3402(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, q, i, j, k, r, s, t, l, u, n, N, O, g, P int32
	var v, Q, w, R, S, T, U, x, V, W, X, y int32
	var Y, Z, aa, ab, o, p float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	T = Fn3390(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = T
l:
	m.StepsLeft = b
	return y
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3293(m, l0, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		g = 1
		goto f
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != L {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if P == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Y
	p = base.F64_convert_i32_s(F)
	goto e
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != E {
		goto d
	}
	goto c
q:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(H)
	p = ab
	goto e
r:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	o = Z
	p = aa
	goto e
t:
	m.StepsLeft = b - 1
	N = Fn4733(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
m:
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3409(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, q, i, j, k, r, s, t, l, u, n, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3407(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return l1 + 56
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3293(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if I <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != K {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	if g == 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	o = X
	p = base.F64_convert_i32_s(E)
	goto e
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == D {
		goto d
	}
	goto c
q:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(G)
	p = aa
	goto e
r:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	o = Y
	p = Z
	goto e
t:
	m.StepsLeft = b - 1
	L = Fn4733(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, A, B, C, D, E, F, G, H, e, f, I, J, h int32
	var K, q, i, j, k, r, s, t, l, u, n, L, N, g, O, v int32
	var P, w, Q, R, S, T, x, U, V, W, y int32
	var X, Y, Z, aa, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	S = Fn3407(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = S
l:
	m.StepsLeft = b
	return y
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn3293(m, l0, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return V
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if I <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != K {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if O == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	if g == 0 {
		goto c
	}
	goto d
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch F - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	o = X
	p = base.F64_convert_i32_s(E)
	goto e
s:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == D {
		goto d
	}
	goto c
q:
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(G)
	p = aa
	goto e
r:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	o = Y
	p = Z
	goto e
t:
	m.StepsLeft = b - 1
	L = Fn4733(m, e, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto f
m:
	J = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if J < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, d, z, A, B, C, D, E, F, G, e, f, H, I int32
	var h, J, q, i, j, k, r, s, t, l, u, n, K, L, g, N int32
	var v, O, w, P, Q, R, S, T, U int32
	var V, W, X, Y, o, p float64
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
a:
	m.StepsLeft = b - 1
	R = Fn3407(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b
	return R
c:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		g = 1
		goto f
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if H <= 57 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != J {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto o
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if N == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	w = O - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
h:
	if g == 0 {
		goto c
	}
	goto d
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch E - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch A - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	o = V
	p = base.F64_convert_i32_s(D)
	goto e
r:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == C {
		goto d
	}
	goto c
p:
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(F)
	p = Y
	goto e
q:
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	X = *(*float64)(unsafe.Add(a, uint32(d)))
	o = W
	p = X
	goto e
s:
	m.StepsLeft = b - 1
	K = Fn4733(m, e, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	g = K
	goto f
l:
	I = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if I < 58 {
		goto s
	}
	goto m
o:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto n
	}
	n = i
	goto g
b:
	m.StepsLeft = b
	return 0
}
func Fn3418(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, q, i, j, k, r, s, t, l, u, n, N, O, g, P int32
	var v, Q, w, R, S, T, U, x, V, W, X, y int32
	var Y, Z, aa, ab, o, p float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	T = Fn3407(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = T
l:
	m.StepsLeft = b
	return y
c:
	m.StepsLeft = b
	return l1 + 56
d:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3293(m, l0, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		g = 1
		goto f
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != L {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if P == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	if g == 0 {
		goto c
	}
	goto d
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Y
	p = base.F64_convert_i32_s(F)
	goto e
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == E {
		goto d
	}
	goto c
q:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(H)
	p = ab
	goto e
r:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	o = Z
	p = aa
	goto e
t:
	m.StepsLeft = b - 1
	N = Fn4733(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
m:
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3419(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, q, i, j, k, r, s, t, l, u, n, N, O, g, P int32
	var v, Q, w, R, S, T, U, x, V, W, X, y int32
	var Y, Z, aa, ab, o, p float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	m.StepsLeft = b - 1
	T = Fn3407(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = T
l:
	m.StepsLeft = b
	return y
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3293(m, l0, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		g = 1
		goto f
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if J <= 57 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != L {
		g = 0
		goto f
	}
	q = 16
	i = 0
	if h == i {
		n = i
		goto g
	}
	j = e + q
	k = f + q
	r = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if s == t {
		goto p
	}
	n = s - t
g:
	g = base.B2i32(n == 0)
f:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if P == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	if g == 0 {
		goto c
	}
	goto d
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Y
	p = base.F64_convert_i32_s(F)
	goto e
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D == E {
		goto d
	}
	goto c
q:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(H)
	p = ab
	goto e
r:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	o = Z
	p = aa
	goto e
t:
	m.StepsLeft = b - 1
	N = Fn4733(m, e, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto f
m:
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto t
	}
	goto n
p:
	l = 1
	u = r - l
	if u != 0 {
		j = j + l
		k = k + l
		r = u
		goto o
	}
	n = i
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn3506(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, C, D, e, l, n, o, p, E, F, g, q, G, h, H int32
	var I, J, c, r, K, L, s, N, O, d, P, Q, R, t, S, T int32
	var u, v, w, x, U, i, y, V, f, W, z, A, B, X int32
	var Y int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + j
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if C == 0 {
		goto f
	}
	e = k
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if p == 0 {
		goto h
	}
	g = o
	q = p
i:
	if q&255 == 6 {
		goto j
	}
	m.StepsLeft = b - 1
	h = Fn4668(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h != 0 {
		c = h
		r = h
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I&6 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = J
	B = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = B
d:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return X + 56
f:
	m.StepsLeft = b - 1
	Fn3270(m, j, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		e = 12715888
		goto g
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn3270(m, n, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	g = 12715888
	q = F
	goto i
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if K == 10 {
		goto l
	}
	s = e
m:
	N = *(*int32)(unsafe.Add(a, uint32(l)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	m.StepsLeft = b - 1
	d = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, r, s, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	t = R - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	u = 0
	if base.B2i32(T == u)|base.B2i32(d == u) != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v&65280 == 0 {
		f = d
		goto e
	}
	if v&255 == 10 {
		goto n
	}
	i = d
o:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
	f = i
e:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+z))) = Y
	A = z
	B = W
	goto k
j:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	r = G
	goto c
l:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	s = L + 8
	goto m
n:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = w + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if U == 0 {
		f = x
		goto e
	}
	i = x
	goto o
}
func Fn3607(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, h, i, r, c, s, t, j, k, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, e, H, l, I, n, J, K, L, N int32
	var O, o, P, Q, f int32
	var g, R, p float64
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == 3 {
		goto f
	}
	if uint32(h) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s - 3 {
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
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = G
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if H == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[64]))
	if L != 0 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if O != 1 {
		f = e
		goto e
	}
	o = e
r:
	m.StepsLeft = b - 1
	P = Fn3293(m, l0, o)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	f = P
e:
	m.StepsLeft = b
	return f
f:
	m.StepsLeft = b
	return l1 + 28
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if r == 1 {
		o = i
		goto r
	}
	f = i
	goto e
a:
	e = l1 + 28
	goto p
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto a
	}
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto b
	}
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B != 0 {
		goto a
	}
	goto b
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		goto a
	}
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if u != 48 {
		goto a
	}
	goto b
j:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(g, g) != 0 {
		goto s
	}
	p = g
t:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		R = *(*float64)(unsafe.Add(a, uint32(c)))
		p = R
		goto t
	}
c:
	m.StepsLeft = b
	return 0
q:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
}
func Fn3610(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, h, i, r, c, s, t, j, k, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, e, H, l, I, n, J, K, L, N int32
	var O, o, P, Q, f int32
	var g, R, p float64
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == 3 {
		goto f
	}
	if uint32(h) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch s - 3 {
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
	e = l1 + 28
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if H == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[64]))
	if L != 0 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if O != 1 {
		f = e
		goto e
	}
	o = e
r:
	m.StepsLeft = b - 1
	P = Fn3293(m, l0, o)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	f = P
e:
	m.StepsLeft = b
	return f
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if r == 1 {
		o = i
		goto r
	}
	f = i
	goto e
g:
	m.StepsLeft = b
	return l1 + 28
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = G
	goto p
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto a
	}
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if E == 0 {
		goto b
	}
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B != 0 {
		goto a
	}
	goto b
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y != 0 {
		goto a
	}
	goto b
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto a
	}
	if k == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if u != 48 {
		goto a
	}
	goto b
j:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(g, g) != 0 {
		goto s
	}
	p = g
t:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		R = *(*float64)(unsafe.Add(a, uint32(c)))
		p = R
		goto t
	}
c:
	m.StepsLeft = b
	return 0
q:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
}
func Fn3612(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, o, p, i, q, c, r, s, j, k, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, l, L int32
	var N, e int32
	var f, O, n float64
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r - 3 {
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
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 2
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = G
o:
	I = *(*int32)(unsafe.Add(a, _consts[64]))
	if I != 0 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if K != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	L = Fn3293(m, l0, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	e = L
c:
	m.StepsLeft = b
	return e
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 2
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if q == 1 {
		l = i
		goto q
	}
	e = i
	goto c
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 3
	d = l1 + 28
	goto o
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto a
	}
	goto b
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 0 {
		goto b
	}
	goto a
n:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	c = B + 8
	goto g
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A != 0 {
		goto a
	}
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if w == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x != 0 {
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if t != 48 {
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
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		O = *(*float64)(unsafe.Add(a, uint32(c)))
		n = O
		goto s
	}
d:
	m.StepsLeft = b
	return 0
p:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J
}
func Fn3615(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, o, i, p, q, c, r, s, j, k, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, d, I, J, K, l, L int32
	var N, e int32
	var f, O, n float64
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r - 3 {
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
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 2
	d = l1 + 28
o:
	I = *(*int32)(unsafe.Add(a, _consts[64]))
	if I != 0 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if K != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	L = Fn3293(m, l0, l)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	e = L
c:
	m.StepsLeft = b
	return e
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 3
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if p == 1 {
		l = i
		goto q
	}
	e = i
	goto c
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 3
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = H
	goto o
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 0 {
		goto a
	}
	goto b
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 0 {
		goto b
	}
	goto a
n:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	c = B + 8
	goto g
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A != 0 {
		goto a
	}
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if w == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x != 0 {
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if t != 48 {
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
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		O = *(*float64)(unsafe.Add(a, uint32(c)))
		n = O
		goto s
	}
d:
	m.StepsLeft = b
	return 0
p:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J
}
func Fn3672(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, c, u, g, h, v, w, x, k, y, d, l, n, z, A int32
	var e, B, C, o, D, i, E, p, F, q, G, H, f, I, J, r int32
	var K, L, s, N int32
	var O, P, Q int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = j + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + u
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(w)>>(uint(x<<1+6)%32))&3 != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 10 {
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = f
a:
	m.StepsLeft = b
	return l1 + 28
c:
	if h == 12 {
		goto e
	}
	d = g
	l = h
f:
	if l&255 == 10 {
		goto g
	}
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	O = *(*int64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	o = e
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if E == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	q = F - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4646(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	d = k
	l = y
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	o = A
	goto h
b:
	m.StepsLeft = b
	return 0
d:
	P = *(*int64)(unsafe.Add(a, uint32(f)+8))
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r == 0 {
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if L == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
	goto a
i:
	m.StepsLeft = b - 1
	Fn4974(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3674(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, e, x, n, h, o, y, p, z, A, B, c, q, d, C int32
	var D, E, f, i, F, G, r, s, H, j, t, I, g, J, u, K int32
	var L, v, k int32
	var N, O int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = l + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = x - 1
	h = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(o) <= uint32(n) {
		goto e
	}
	p = n
f:
	z = *(*int32)(unsafe.Add(a, uint32(h)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+p*20)+11)))
	if A&6 == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + B
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 10 {
		goto g
	}
	if q == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = N
	v = d
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	k = l1
c:
	m.StepsLeft = b
	return k + 28
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	v = L
	goto j
a:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + E
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i == 0 {
		goto k
	}
	if i&65280 == 0 {
		g = f
		goto d
	}
	if i&255 == 10 {
		goto l
	}
	j = f
m:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
	g = j
d:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(e))) = O
	k = l1
	goto c
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if y&64 == 0 {
		goto a
	}
	p = o
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto i
b:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = G
	goto c
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = r + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if H == 0 {
		g = s
		goto d
	}
	j = s
	goto m
}
func Fn3815(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, t, c, u, v, g, i, w, x, o, y, d, j, e, z, A int32
	var k, B, C, D, f, E, F, h, G, H, I, J, K, p, L, N int32
	var q, O, P, l, Q, r, R, s, S, T, U int32
	var V int64
	n = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = l0 + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if w == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	o = Fn4671(m, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = o
	j = o
g:
	e = l0 + v
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+36))
	m.StepsLeft = b - 1
	k = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 2, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k == 0 {
		goto h
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if K != 15 {
		p = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
b:
	if d == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	q = N - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Q == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return U + 28
f:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	d = n
	j = x
	goto g
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	m.StepsLeft = b - 1
	f = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 2, c, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == f {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[64]))
	if J == 0 {
		p = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G != 1 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	m.StepsLeft = b - 1
	Fn4974(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3895(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, l, n, o, w, x, p, i, y, q, g, z, r, A, e int32
	var j, c, B, C, k, D, E, F, f, G, H, h, I, J, K, L int32
	var s, t, N, O, u, P, Q int32
	var R int64
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == 0 {
		goto e
	}
	p = o
	i = n
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&255 == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn4671(m, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	e = r
	j = r
h:
	c = l0 + y
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	m.StepsLeft = b - 1
	k = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 5, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if s == 15 {
		goto j
	}
	if s != 0 {
		t = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
a:
	if e == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if N&64 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	u = O - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return Q + 28
e:
	m.StepsLeft = b - 1
	Fn3270(m, l, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		x = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
		p = x
		i = 12715888
		goto f
	}
b:
	m.StepsLeft = b
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	e = q
	j = z
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto a
i:
	E = *(*int32)(unsafe.Add(a, uint32(g)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	m.StepsLeft = b - 1
	f = m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 5, d, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == f {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, _consts[64]))
	if L == 0 {
		t = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if H != 10 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I != 1 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(f))) = R
	m.StepsLeft = b - 1
	Fn4974(m, h)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3930(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, I, g, J, o, p, q, K, e, L, r, N, O, P, s int32
	var t, Q, u, k, R, S, T, U, v, h, V, w, l, x, W, y int32
	var X, Y, Z, c, z, aa, i, ab, A, B, C, j, f, D, ac, E int32
	var ad, ae, af, ag, F, ah, ai, n, aj, ak, G int32
	H = m.G0
	d = H - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch J - 8 {
	case 0:
		w = g
		goto e
	default:
		e = g
	case 2:
		goto g
	}
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = r
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N == r {
		goto i
	}
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if s == 10 {
		goto k
	}
	u = e
	k = s
l:
	switch k {
	case 0:
		v = 8510066
		goto f
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = b - 1
	U = Fn667(m, k)
	a = m.M
	b = m.StepsLeft
	h = U
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.StepsLeft = b - 1
	Fn4472(m, 8498114, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = ak
p:
	m.G0 = d + 32
	m.StepsLeft = b
	return G
e:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l)+20))
	y = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if y == 0 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if c == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&1 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == ab {
		goto c
	}
	if z&4 == 0 {
		goto r
	}
s:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4426(m, c, ae, i)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 0
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = 8
	q = o + p
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if K == p {
		w = q
		goto e
	}
	e = q
	goto h
i:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[64]))
	if P != 0 {
		goto b
	}
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	u = t + 8
	k = Q
	goto l
f:
	h = v
	goto d
n:
	v = 8535465
	goto f
m:
	h = 8542427
	goto d
o:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	h = T + 16
	goto d
q:
	X = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8622442, d+16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	goto b
c:
	m.StepsLeft = b - 1
	F = m.T0[y].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + ai
	if F == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = aj + 28
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A != 0 {
		goto u
	}
	B = c
v:
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	j = C
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto x
	}
	if i != j {
		goto y
	}
	E = 1
z:
	if E != 0 {
		goto c
	}
	goto s
u:
	B = A
	goto v
y:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	j = ad
	goto w
x:
	f = i
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 0
	if base.B2i32(f == D)|base.B2i32(C == f) != 0 {
		E = base.B2i32(f != D)
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f = ac
	goto A
t:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	goto b
}
func Fn4047(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, v, c, w, f, n, o, x, y, e, p, q, z, r, g, A int32
	var B, C, D, h, E, F, i, d, G, H, j, I, J, K, k, L int32
	var s, t, N, O, P, Q, u, R, S int32
	l = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + w
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if x == l {
		goto g
	}
	e = o
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch p - 8 {
	case 0:
		r = f
		goto d
	case 1:
		goto c
	case 2:
		goto i
	default:
	}
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3488(m, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return S + 28
g:
	m.StepsLeft = b - 1
	Fn3270(m, n, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = 12715888
		goto h
	}
a:
	m.StepsLeft = b
	return 0
e:
	G = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	m.StepsLeft = b - 1
	j = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4039(m, g, i, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	if d == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	u = Q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	h = Fn4668(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h != 0 {
		i = h
		d = h
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A != 6 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	i = B
	d = 0
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if z != 8 {
		goto c
	}
	r = q + 8
	goto d
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if J == 15 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto m
	}
	t = 0
n:
	m.StepsLeft = b - 1
	Fn3604(m, j, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 1
	goto f
m:
	L = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if L&33554431 != 0 {
		goto o
	}
	s = 0
p:
	t = s
	goto n
o:
	s = k
	goto p
}
func Fn4084(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, q, r, j, k, f, s, t, u, v, w, x, y, z, A int32
	var B, C, D, d, E, F, G, g, H, I, h, l, J, n, K, L int32
	var N, o int32
	var i, O, p float64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q - 3 {
	case 0:
		goto b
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
l:
	d = 0
a:
	E = *(*int32)(unsafe.Add(a, _consts[64]))
	if E != 0 {
		goto m
	}
	if d != 0 {
		goto n
	}
	o = l1 + 28
o:
	m.StepsLeft = b
	return o
b:
	d = 1
	goto a
e:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(D != 0)
	goto a
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	c = C + 8
	goto d
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d = base.B2i32(B != 0)
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x == 17 {
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	d = y
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	d = base.B2i32(u != 0)
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 1 < uint32(k) {
		goto b
	}
	f = 0
	if k == f {
		d = f
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if s == 48 {
		d = f
		goto a
	}
	goto b
f:
	i = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(i, i) != 0 {
		goto p
	}
	p = i
q:
	if base.F64_ne(p, float64(0)) != 0 {
		goto b
	}
	goto l
p:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		O = *(*float64)(unsafe.Add(a, uint32(c)))
		p = O
		goto q
	}
c:
	m.StepsLeft = b
	return 0
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
n:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + I
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if l&65280 != 0 {
		goto r
	}
s:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
	if K != 1 {
		o = n
		goto o
	}
	m.StepsLeft = b - 1
	L = Fn3293(m, l0, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	m.StepsLeft = b
	return L
r:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	goto s
}
func Fn4100(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, r, s, t, u, v, w, x, y, d, j, z, k, e, l, A int32
	var n, f, B, g, h, C, i, D, E, o, p, F, G, H, q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if r&2 != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+56)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+72)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if x&16 != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	if n&65280 == 0 {
		goto b
	}
	f = l
f:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	if i&65280 != 0 {
		goto g
	}
	o = i
h:
	if o&255 != 4 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p <= F {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
d:
	m.StepsLeft = c - 1
	s = Fn4101(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = c
		return s
	}
a:
	m.StepsLeft = c
	return 0
e:
	m.StepsLeft = c - 1
	Fn4464(m, 8, 8567243, 0)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if k&65280 != 0 {
		f = j
		goto f
	}
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	o = E
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + H
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1
	goto j
}
func Fn4151(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, f, k, l, D, E, F, n, G, o, p, q, r, H, c, s int32
	var d, t, I, J, K, u, L, g, N, O, P, Q, R, h, S, T int32
	var i, U, V, v, w, x, W, j, y, X, e, Y, z, A, B, Z int32
	var aa int64
	C = m.G0
	f = C - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = k & -4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if D != 1 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch E {
	case 0:
		goto h
	case 1:
		goto c
	default:
	}
a:
	q = f + 12
	m.StepsLeft = b - 1
	r = Fn3268(m, q, l, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if r == 0 {
		goto i
	}
	c = r
	s = q
j:
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = k & 3
	if t == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if I&33554431 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3269(m, 0, c, d, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if K&28 == 0 {
		i = c
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[94]))
	if u == 0 {
		goto k
	}
	g = u
l:
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g == N {
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if O&8 == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	m.StepsLeft = b - 1
	R = Fn4392(m, Q, g)
	a = m.M
	b = m.StepsLeft
	h = R
f:
	if h != 0 {
		i = c
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S == 8 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3236(m, d, 8395837)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
i:
	i = 12715888
e:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U))) = i
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = V
	B = 12
p:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = B
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return Z + 28
o:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v&65280 == 0 {
		e = c
		goto g
	}
	if v&255 == 10 {
		goto q
	}
	j = c
r:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = X + 1
	e = j
g:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+z))) = aa
	A = z
	B = Y
	goto p
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = G + l
	p = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if p == 0 {
		goto a
	}
	c = p
	s = o + 8
	goto j
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = 1
	if uint32(n) < uint32(F&15-n) {
		goto a
	}
	goto c
b:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	L = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	g = L
	goto l
m:
	h = 1
	goto f
n:
	h = 0
	goto f
q:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = w + 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if W == 0 {
		e = x
		goto g
	}
	j = x
	goto r
}
func Fn4366(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, A, d, q, B, C, D, r, E, F, G, s, H, f, g, c int32
	var I, h, t, i, j, k, l, J, K, L, N, O, P, Q, u, R int32
	var S, T, U, n, V, o, W, e, X, Y, v, p, w, x, y, Z int32
	_ = T
	z = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 1073741824 <= uint32(z) {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	e = Fn4362(m, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(e)+16))
	v = *(*int32)(unsafe.Add(b, uint32(Y)+24))
	if v != 0 {
		goto e
	}
c:
	m.StepsLeft = a - 1
	Fn4364(m, e, l0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a
	return e
d:
	A = m.G0
	d = A - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q < 0 {
		goto f
	}
	r = q
g:
	if r&1073741824 == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	s = Fn4575(m, 12716524, G)
	b = m.M
	a = m.StepsLeft
	if s == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(b, uint32(s)))
	f = H
j:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	c = Fn4362(m, g)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+24))
	t = 4
	i = h
	j = h<<2 - t
	k = c + h<<(uint(t)%32) + 28
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i <= 0 {
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(k-4))) = 0
	Q = *(*int32)(unsafe.Add(b, uint32(g)+184))
	u = *(*int32)(unsafe.Add(b, uint32(Q+j)))
	if u != 0 {
		goto m
	}
n:
	i = i - 1
	j = j - 4
	k = k - 16
	goto k
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return o
o:
	S = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	T = Fn718(m, d, S)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	V = *(*int32)(unsafe.Add(b, uint32(n)+4))
	*(*int32)(unsafe.Add(b, uint32(n)+4)) = V | 256
	o = n
	goto b
f:
	m.StepsLeft = a - 1
	B = Fn4378(m, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	r = D
	goto g
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	E = Fn4366(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = E
	goto b
i:
	f = 0
	goto j
l:
	m.StepsLeft = a - 1
	l = Fn4956(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.MemoryCopy(m, l, f, int32(48))
	K = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	L = Fn4366(m, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = L
	O = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = O
	m.StepsLeft = a - 1
	Fn4377(m, c, l)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = c
	goto b
m:
	R = *(*int32)(unsafe.Add(b, uint32(u)))
	*(*int32)(unsafe.Add(b, uint32(c+32+(R-32)&-16)+12)) = 5
	goto n
e:
	p = e + 40
	w = v << 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(p))) = 0
	x = 16
	y = w - x
	if y != 0 {
		p = p + x
		w = y
		goto p
	}
	goto c
	goto c
}
func Fn4384(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, v, c, w, x, y, i, j, z, A, k, B, h, n, o int32
	var C, p, e, D, q, E, d, r, s, F, f, G, H, I, J, K int32
	var L, N, O, t, P, u, Q, R, S, T int32
	var U int64
	l = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(g)+24))
	m.StepsLeft = b - 1
	c = Fn4508(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4516(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = l
	j = l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if z <= i {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+184))
	k = *(*int32)(unsafe.Add(a, uint32(A+j)))
	if k == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	h = l0 + B
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if n != 10 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C == 1 {
		goto f
	}
	p = h
g:
	e = p
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if D != 0 {
		goto i
	}
j:
	d = *(*int32)(unsafe.Add(a, uint32(k)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r + 1
	U = *(*int64)(unsafe.Add(a, uint32(e)))
	s = r * 24
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = s + F
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(f))) = U
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I & -17
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 == 0 {
		goto l
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(d)+12))
		m.StepsLeft = b - 1
		O = Fn4486(m, d+16, N)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = (t | P) << 2
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = *(*int32)(unsafe.Add(a, uint32(u+Q)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(S+u))) = s
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T + 1
c:
	i = i + 1
	j = j + 4
	goto d
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return c
e:
	if n != 0 {
		e = h
		goto h
	}
	goto c
f:
	p = o + 8
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	goto j
l:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	goto m
}
func Fn4414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, j, e, p, q, r, f, s, t, k, u, v, w, x, d int32
	var l, y, z, h, i, n, A, B, C, D, E, F, G, g int32
	var H, I int64
	o = m.G0
	c = o - 32
	m.G0 = c
	if l2 != 18 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
g:
	g = 0
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
f:
	j = -1
	if l2 != 6 {
		g = j
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(e)+224))
	if p == 0 {
		g = j
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(e)+224))
	f = 0
	m.StepsLeft = b - 1
	Fn3205(m, r, l0, e, c+16, f, f, f, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = t - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	if k == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch x - 6 {
	case 0:
		goto b
	default:
	case 4:
		goto i
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[64]))
	if E == 0 {
		goto j
	}
e:
	g = -1
	goto c
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
b:
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = I
	goto g
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l - 1
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	n = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	if n&65280 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	goto b
k:
	H = *(*int64)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	m.StepsLeft = b - 1
	Fn4974(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8537037, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4469(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, k, l, i, j, n, t, c, e, o, u, p, v, f, q, w int32
	var r, x, d, y, z, A, B, C, g, D, s, E, F, G int32
	h = 0
	k = *(*int32)(unsafe.Add(a, _consts[95]))
	if k == h {
		goto d
	}
	l = k
	i = h
	j = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, _consts[96]))
	if uint32(l) <= uint32(i) {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(n+j)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	p = u - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	r = w - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto c
	}
	if q&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, _consts[97]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c&-2097152)))
	if d == B {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4927(m, 8580814)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, _consts[96])) = 0
		*(*int64)(unsafe.Add(a, _consts[95])) = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
e:
	G = *(*int32)(unsafe.Add(a, _consts[95]))
	l = G
	i = i + 1
	j = j + 4
	goto f
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)+212))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
l:
	m.StepsLeft = b - 1
	Fn4927(m, 8691954)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C - 16
	g = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if c == g {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D ^ (c + 12 ^ (base.I32_rotr(g, int32(24))&s | base.I32_rotr(g&s, int32(8))))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = c
	goto e
}
func Fn4529(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, p, q, A, c, h, i, B, j, C, e, r, D, E, s, t int32
	var f, F, k, u, v, G, H, g, l, n, d, I, o, w, x, y int32
	z = *(*int32)(unsafe.Add(a, _consts[98]))
	p = *(*int32)(unsafe.Add(a, _consts[99]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if q != 255 {
		goto c
	}
d:
	c = p
	h = z * 12
	i = 0 - p
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[98]))
	s = E*12 + 96
	t = *(*int32)(unsafe.Add(a, _consts[99]))
	if t == 12716684 {
		goto g
	}
	m.StepsLeft = b - 1
	v = Fn4979(m, t, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = v
	H = *(*int32)(unsafe.Add(a, _consts[98]))
	g = H
	l = v
b:
	*(*int32)(unsafe.Add(a, _consts[98])) = g + 8
	n = 12
	d = l + g*n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	base.MemoryFill(m, d+n, int32(0), int32(84))
	I = *(*int32)(unsafe.Add(a, _consts[99]))
	o = base.I32_div_s(d-I, n)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	w = o
	x = o + 1
h:
	*(*int32)(unsafe.Add(a, _consts[100])) = x
	y = w
i:
	m.StepsLeft = b
	return y
c:
	A = q + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(A)
	goto d
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l1
	C = *(*int32)(unsafe.Add(a, _consts[99]))
	e = base.I32_div_s(0-(C+i), int32(12))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	r = e + 1
	D = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(D) < uint32(r) {
		w = e
		x = r
		goto h
	}
	y = e
	goto i
j:
	j = 12
	c = c + j
	h = h - j
	i = i - j
	goto e
g:
	m.StepsLeft = b - 1
	f = Fn4978(m, s)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = f
	k = *(*int32)(unsafe.Add(a, _consts[98]))
	u = k * 12
	if u == 0 {
		g = k
		l = f
		goto b
	}
	base.MemoryCopy(m, f, int32(12716684), u)
	g = k
	l = f
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4542(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, r, J, K, g, s, L, t, h, u, d, e, N, i int32
	var O, j, k, l, v, w, x, n, y, o, z, p, A, P, Q, R int32
	var S, T, U, V, W, X, B, q, Y, C, D, c, E, Z, F, aa int32
	var f int32
	_, _, _ = J, P, T
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r&12 != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(g+(s|L)<<2)))
	if t == -1 {
		goto a
	}
	h = t + g
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if u == l1 {
		f = h
		goto b
	}
	d = h
	e = u
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(N != s) != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != O {
		goto d
	}
	j = 0
	if i == j {
		o = j
		goto e
	}
	k = e + 16
	l = l1 + 16
	v = i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if w == x {
		goto l
	}
	o = w - x
e:
	if o == 0 {
		f = d
		goto b
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == -1 {
		goto a
	}
	p = z + g
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != l1 {
		d = p
		e = A
		goto j
	}
	f = p
b:
	m.StepsLeft = b
	return f
g:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	I = Fn4486(m, l1+16, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto h
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if V&64 == 0 {
		goto m
	}
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + q
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y + q
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = B * 24
	c = C + D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = C + (E|Z)<<2
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	f = c
	goto b
a:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(R) < uint32(S) {
		goto c
	}
	m.StepsLeft = b - 1
	T = Fn4540(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	goto c
o:
	m.StepsLeft = b - 1
	P = Fn4518(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	goto a
i:
	if r&8 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	J = Fn4517(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto c
	}
f:
	m.StepsLeft = b
	return 0
l:
	n = 1
	y = v - n
	if y != 0 {
		k = k + n
		l = l + n
		v = y
		goto k
	}
	o = j
	goto e
m:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X & -17
	goto n
}
func Fn4645(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, j, t, f, h, u, k, l, n, c, v, w, x, y, z int32
	var A, B, C, o, D, p, E, q, r, i, F, d, G, H, I, J int32
	var K, L int32
	var g int64
	e = *(*int32)(unsafe.Add(a, _consts[101]))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(s)
	j = *(*int32)(unsafe.Add(a, _consts[103]))
	t = *(*int32)(unsafe.Add(a, _consts[104]))
	f = j
	h = j << 2
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != t {
		goto e
	}
	i = 0
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(i)
	F = m.G0
	d = F - 32
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(e)+184))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = i
	H = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = i
	J = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = J
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	m.StepsLeft = b - 1
	Fn271(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn4630(m, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, _consts[106]))
	k = u + h
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = 3
	if l&n != n {
		goto c
	}
	c = l & -4
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if v&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = f
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w | 256
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B - 1
	C = *(*int32)(unsafe.Add(a, _consts[101]))
	if C == e {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 26 {
		goto g
	}
	q = c
	r = o
h:
	if r&-1008 == 0 {
		goto f
	}
	goto b
c:
	f = f + 1
	h = h + 4
	goto d
a:
	m.StepsLeft = b
	return
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if D&2 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = p
	r = E
	goto h
}
func Fn4793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, A, f, B, C, V, D, E, W, X, r, c, h, j, Y, Z int32
	var aa, ab, ac, ad, ae, af, k, ag, ah, ai, aj, ak, d, l, al, g int32
	var F, G, am, an, s, t, ao, H, u, I, n, o, ap, J, aq, ar int32
	var K, v, L, w, x, i, y, N, O, P, as, at, au, av, Q, p int32
	var aw, q, ax, R, z, S, T, ay, az, e int32
	var aA int64
	_ = am
	U = m.G0
	A = 16
	f = U - A
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1 + A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	if l2 == 0 {
		goto l
	}
	r = B
m:
	if r&-2 != 4 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r == 4 {
		goto n
	}
	k = 0
	if h|32 != 102 {
		d = k
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ag|32 != 97 {
		d = k
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ah|32 != 108 {
		d = k
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if ai|32 != 115 {
		d = k
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aj|32 != 101 {
		d = k
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[107]))
	d = ak
a:
	l = d
e:
	if l == 0 {
		goto d
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l)))
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	e = 1
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
l:
	C = l1 + 16
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	D = Fn10584(m, C, 92, V)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto o
	}
p:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = X
	goto m
o:
	E = D + 1
	*(*int32)(unsafe.Add(a, uint32(f+12))) = E
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = C + W - E
	goto p
d:
	g = 0
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == g {
		goto q
	}
	s = G
r:
	t = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t+(ao|s)<<2)))
	if H == -1 {
		goto f
	}
	u = H + t
	I = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if I == l1 {
		w = u
		goto g
	}
	n = u
	o = I
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(ap != s) != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if J != aq {
		goto h
	}
	m.StepsLeft = b - 1
	ar = Fn10583(m, o+16, l1+16, J)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		w = n
		goto g
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if K == -1 {
		goto f
	}
	v = K + t
	L = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if L != l1 {
		n = v
		o = L
		goto s
	}
	w = v
g:
	x = w
t:
	if x == 0 {
		e = g
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if y&4 != 0 {
		e = g
		goto b
	}
	if y&1 == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, _consts[108]))
	if N&256 != 0 {
		goto i
	}
	O = 0
	if base.B2i32(y&2 == O)|base.B2i32(N&4096 == O) != 0 {
		goto j
	}
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if uint32(P) <= 6 {
		goto u
	}
	if P != 7 {
		e = g
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if at&64 != 0 {
		e = g
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = m.G0
	Q = 16
	p = av - Q
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 50
	m.StepsLeft = b - 1
	aw = Fn4866(m, au, p+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + Q
	if aw == 0 {
		e = g
		goto b
	}
j:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	z = 1
	if R&65280 == 0 {
		e = z
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if S&15 != 8 {
		goto v
	}
	T = 0
w:
	if T == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4651(m, l0)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto y
	}
	e = z
	goto b
n:
	j = 0
	if h != 78 {
		goto z
	}
A:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Y|32 != 117 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if Z|32 != 108 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if aa|32 != 108 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[109]))
	l = ab
	goto e
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ac|32 != 114 {
		d = j
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ad|32 != 117 {
		d = j
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if ae|32 != 101 {
		d = j
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[110]))
	l = af
	goto e
z:
	if base.B2i32(h == 84)|base.B2i32(h == 116) != 0 {
		goto k
	}
	if h != 110 {
		d = j
		goto a
	}
	goto A
c:
	if h != 84 {
		d = j
		goto a
	}
	goto k
q:
	m.StepsLeft = b - 1
	am = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = an
	goto r
f:
	x = 0
	goto t
u:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if as&64 == 0 {
		goto j
	}
	e = g
	goto b
v:
	T = S & 128
	goto w
x:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ay + 1
	e = z
	goto b
y:
	m.StepsLeft = b
	return 0
}
func Fn4864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, ak, O, al, j, k, am, P, an, ao, ap, aq, Q, ar, as, y int32
	var z, at, R, A, S, n, o, au, T, av, aw, U, B, V, C, D int32
	var ax, W, ay, g, az, aA, aB, d, c, p, aC, q, E, r, aD, s int32
	var F, t, aE, X, u, G, v, aF, Y, e, f, l, aG, w, H, aH int32
	var Z, aa, ab, ac, I, ad, J, h, i, x, ae, aI, af, ag, K, aJ int32
	var ah, L, N, aK, aL, aM, aN, aO, aP, aQ, aR, ai int32
	_ = ar
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ak == 92 {
		goto l
	}
	switch l1 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
	if l4 == 0 {
		goto e
	}
	if l3 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	W = Fn4502(m, l4, l0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if W == 0 {
		goto e
	}
	g = W
p:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aA&64 != 0 {
		ai = g
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
	m.StepsLeft = b
	return g
l:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(O)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = al - O
	m.StepsLeft = b - 1
	k = Fn4978(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	P = k + 16
	if j != 0 {
		goto q
	}
r:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(j+P))) = uint8(an)
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
q:
	base.MemoryCopy(m, P, l0+17, j)
	goto r
g:
	m.StepsLeft = b
	return l0
f:
	m.StepsLeft = b
	return ai
c:
	m.StepsLeft = b - 1
	aQ = Fn4805(m, l0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ai = aQ
	goto f
n:
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aP)
	goto c
m:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ap&64 != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq + 1
	goto g
e:
	d = l0 + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = 0
	if base.B2i32(d&3 == p)|base.B2i32(c == p) == p {
		goto s
	}
	e = d
	f = c
	l = base.B2i32(c != p)
d:
	if l == 0 {
		goto h
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(92 == aG)|base.B2i32(uint32(f) < 4) == 0 {
		goto t
	}
	ad = e
	J = f
u:
	if J == 0 {
		goto h
	}
	h = ad
	i = J
b:
	x = h
	ae = i
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 92 == aI {
		goto w
	}
	af = 1
	ag = ae - af
	if ag != 0 {
		x = x + af
		ae = ag
		goto v
	}
h:
	K = 0
x:
	if K == 0 {
		goto c
	}
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aJ)
	ah = *(*int32)(unsafe.Add(a, _consts[111]))
	if ah == 0 {
		goto c
	}
	L = K - d
	m.StepsLeft = b - 1
	N = Fn4500(m, ah, d, L)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	aN = Fn4856(m, N+16, aL, d+L+1, aM+(L^-1))
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	m.StepsLeft = b
	return aN
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Q == 0 {
		goto y
	}
	y = Q
z:
	z = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	R = *(*int32)(unsafe.Add(a, uint32(z+(at|y)<<2)))
	if R == -1 {
		goto i
	}
	A = R + z
	S = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if S == l0 {
		C = A
		goto j
	}
	n = A
	o = S
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(au != y) != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if T != av {
		goto k
	}
	m.StepsLeft = b - 1
	aw = Fn10583(m, o+16, l0+16, T)
	a = m.M
	b = m.StepsLeft
	if aw == 0 {
		C = n
		goto j
	}
k:
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U == -1 {
		goto i
	}
	B = U + z
	V = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if V != l0 {
		n = B
		o = V
		goto A
	}
	C = B
j:
	D = C
B:
	if D == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	g = ax
	goto p
y:
	m.StepsLeft = b - 1
	ar = Fn4485(m, l0)
	a = m.M
	b = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = as
	goto z
i:
	D = 0
	goto B
s:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aC == 92 {
		goto C
	}
	q = c - 1
	E = 0
	r = l0 + 17
	if base.B2i32(r&3 == E)|base.B2i32(q == E) != 0 {
		e = r
		f = q
		l = base.B2i32(q != E)
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aD == 92 {
		h = r
		i = q
		goto b
	}
	s = c - 2
	F = 0
	t = l0 + 18
	if base.B2i32(t&3 == F)|base.B2i32(s == F) != 0 {
		e = t
		f = s
		l = base.B2i32(s != F)
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aE == 92 {
		h = t
		i = s
		goto b
	}
	X = 3
	u = c - X
	G = 0
	v = l0 + 19
	if base.B2i32(v&X == G)|base.B2i32(u == G) != 0 {
		e = v
		f = u
		l = base.B2i32(u != G)
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aF == 92 {
		h = v
		i = u
		goto b
	}
	Y = c - 4
	e = l0 + 20
	f = Y
	l = base.B2i32(Y != 0)
	goto d
C:
	h = d
	i = c
	goto b
t:
	w = e
	H = f
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	Z = aH ^ 1549556828
	aa = -2139062144
	if (16843008-Z|Z)&aa != aa {
		h = w
		i = H
		goto b
	}
	ab = 4
	ac = w + ab
	I = H - ab
	if 3 < uint32(I) {
		w = ac
		H = I
		goto D
	}
	ad = ac
	J = I
	goto u
w:
	K = x
	goto x
}
func Fn4869(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, c, f, ab, i, ac, C, D, E, ad, F, G, h, ae, d, H int32
	var af, I, e, J, K, L, j, k, l, n, ag, ah, N, O, o, ai int32
	var p, P, Q, q, r, s, t, aj, ak, R, S, u, al, T, U, V int32
	var v, w, x, y, am, an, W, X, z, Y, ao, ap, aq, Z, ar, A int32
	var B, as int32
	var g int64
	aa = m.G0
	c = aa - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, _consts[112]))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ab != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8488963, 0)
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
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i&8192 == 0 {
		A = f
		B = i
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g = *(*int64)(unsafe.Add(a, uint32(ac-16)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	C = base.I32_wrap_i64(int64(uint64(g) >> 32))
	if C&256 != 0 {
		A = f
		B = i
		goto b
	}
	if C&4194304 != 0 {
		goto i
	}
	F = c + 16
	G = c + 24
j:
	h = F
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	if ae&1 == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(af)+256))
	e = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if H == e {
		goto l
	}
	p = H
m:
	if p == 8 {
		goto n
	}
	T = p
o:
	if T != 9 {
		goto d
	}
	U = d + 16
	V = 8465200
	if U == V {
		goto p
	}
	v = U
	w = V
	x = 9
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto r
	}
	y = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[12]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[12]))))
	if W == X {
		v = v + y
		w = w + y
		x = x - y
		goto q
	}
	z = W - X
e:
	if z == 0 {
		goto c
	}
d:
	Y = h + 8
	if uint32(Y) < uint32(G) {
		h = Y
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	m.StepsLeft = b - 1
	ao = Fn4761(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8500407, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = B | 16777216
	m.G0 = c + 32
	m.StepsLeft = b
	return
i:
	D = base.I32_wrap_i64(g)
	E = D + 4
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	F = E
	G = E + ad<<3
	goto j
c:
	Z = *(*int32)(unsafe.Add(a, _consts[112]))
	ar = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	A = Z
	B = ar
	goto b
l:
	J = 16
	K = d + J
	L = I + J
	if K == L {
		goto s
	}
	j = K
	k = L
	l = e
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto u
	}
	n = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[12]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[12]))))
	if N == O {
		j = j + n
		k = k + n
		l = l - n
		goto t
	}
	o = N - O
f:
	if o == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = ai
	goto m
s:
	o = 0
	goto f
u:
	o = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto f
n:
	P = d + 16
	Q = 8464813
	if P == Q {
		goto v
	}
	q = P
	r = Q
	s = 8
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto x
	}
	t = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[12]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[12]))))
	if R == S {
		q = q + t
		r = r + t
		s = s - t
		goto w
	}
	u = R - S
g:
	if u == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = al
	goto o
v:
	u = 0
	goto g
x:
	u = 0
	goto g
p:
	z = 0
	goto e
r:
	z = 0
	goto e
a:
	m.StepsLeft = b
	return
}
func Fn4902(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, v, i, w, x, y, j, z, A, B, C, D, E int32
	var k, F, l, G, H, I, J, K, d, L, N, e, O, P, Q, n int32
	var R, o, S, p, q, f, T, U, g, h, V, W, r, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag int64
	_, _, _, _ = w, A, C, L
	s = m.G0
	c = s - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, _consts[113]))
	if t == 1 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, _consts[114]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if O&4 != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = o + (S|l1)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == -1 {
		goto c
	}
	f = q + o
	T = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l1 == T {
		goto k
	}
e:
	p = f + 12
	goto j
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, _consts[113])) = 0
	m.StepsLeft = b - 1
	u = Fn4834(m, l1)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	v = Fn4833(m, l1)
	a = m.M
	b = m.StepsLeft
	i = v
m:
	if i != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4814(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
o:
	j = 1
	*(*int32)(unsafe.Add(a, _consts[113])) = j
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch z - j {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 3:
		goto r
	}
f:
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
g:
	l = *(*int32)(unsafe.Add(a, _consts[114]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if G&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	J = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J
t:
	ab = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	L = Fn4553(m, l, l1, c+32)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
l:
	i = 1
	goto m
n:
	m.StepsLeft = b - 1
	w = Fn4829(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto o
	}
a:
	m.StepsLeft = b
	return
p:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if E == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	goto f
q:
	m.StepsLeft = b - 1
	C = Fn4831(m, c+8, 167, l0, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
r:
	m.StepsLeft = b - 1
	A = Fn4776(m, c+8, 167, l0, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto g
s:
	m.StepsLeft = b - 1
	H = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
	goto t
u:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if V != 1 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if W == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
	goto b
d:
	goto u
c:
	g = 0
	goto d
i:
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(P) <= uint32(l1) {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = Q + l1<<4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if R != 0 {
		g = n
		goto d
	}
	goto c
k:
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if U == 0 {
		g = f
		goto d
	}
	goto e
	goto e
}
func Fn4915(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, N, z, h, O, P, i, Q, R, A, S, B, C, j, k int32
	var l, n, T, U, D, E, o, g, V, F, e, p, q, G, r, H int32
	var I, W, s, t, J, K, X, L, Y, Z, aa, u, v, w, ab, f int32
	var ac, ad, ae, af, ag, x, ah, ai, c int32
	d = 0
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch y - 768 {
	case 0, 2:
		goto g
	case 1:
		c = d
		goto a
	default:
	}
	if y != 516 {
		c = d
		goto a
	}
g:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if N != 516 {
		goto h
	}
	z = 12
i:
	h = *(*int32)(unsafe.Add(a, uint32(z+l0)))
	if h == 0 {
		c = d
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if O != 3 {
		c = d
		goto a
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if P != 516 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if Q != 64 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if R != 6 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if S != 6 {
		goto b
	}
	B = A + 16
	C = 8409672
	if B == C {
		goto j
	}
	j = B
	k = C
	l = 6
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto l
	}
	n = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[12]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[12]))))
	if D == E {
		j = j + n
		k = k + n
		l = l - n
		goto k
	}
	o = D - E
d:
	if o == 0 {
		c = d
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(h)+16))
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = g + 12
	e = 0
	p = V
	q = F
	G = d
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto n
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	m.StepsLeft = b - 1
	Z = Fn590(m, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	u = 0
	v = Z
	w = F
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ab) <= uint32(u) {
		c = v
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if f == e {
		x = l1
		goto e
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if ac != 549 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ad != e {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	af = Fn583(m, 549, ae, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	x = af
e:
	m.StepsLeft = b - 1
	ah = Fn595(m, v, x)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	u = u + 1
	v = ah
	w = w + 4
	goto o
a:
	m.StepsLeft = b
	return c
h:
	z = 16
	goto i
j:
	o = 0
	goto d
l:
	o = 0
	goto d
n:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if H == 549 {
		goto p
	}
	s = r
	t = G
	J = H
q:
	if J&65535 != 4 {
		goto r
	}
	K = 0
	if e != 0 {
		c = K
		goto a
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	if base.B2i32(X == 1)&t != 0 {
		c = K
		goto a
	}
	L = s
s:
	e = L
	p = p - 1
	q = q + 4
	G = t
	goto m
p:
	I = *(*int32)(unsafe.Add(a, uint32(r)+12))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	s = I
	t = 1
	J = W
	goto q
r:
	L = e
	goto s
c:
	m.StepsLeft = b
	return 0
f:
	x = f
	goto e
}
func Fn5106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var x, y, z, A, f, B, C, D, g, E, F, G, H, I, d, h int32
	var J, K, i, L, N, O, j, P, Q, k, R, l, n, o, e, p int32
	var S, T, q, U, V, W, r, X, Y, s, Z, t, u, c, v, w int32
	var aa int32
	x = base.I32_rotl(l0, int32(15))
	y = l0 ^ 15104
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if z == 0 {
		G = y
		H = 0
		I = x
	} else {
		A = y
		f = 0
		B = x
		C = z
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			D = f + 1
			g = (A + C) * 9
			E = base.I32_rotl(g+B, int32(7)) * 5
			F = int32(*(*uint8)(unsafe.Add(b, uint32(f+(l1+1)))))
			if F != 0 {
				A = g
				f = D
				B = E
				C = F
				continue
			}
			break
			break
		}
		G = g
		H = D
		I = E
	}
	if l4 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l4))) = H
	} else {
	}
	d = G * 9
	h = base.I32_rotl(I+d, int32(7)) * 5
	if l2 == 0 {
		n = d
		o = h
	} else {
		J = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
		if J == 0 {
			k = d
			R = 0
			l = h
		} else {
			K = d
			i = 0
			L = h
			N = J
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				O = i + 1
				j = (K + N) * 9
				P = base.I32_rotl(j+L, int32(7)) * 5
				Q = int32(*(*uint8)(unsafe.Add(b, uint32(i+(l2+1)))))
				if Q != 0 {
					K = j
					i = O
					L = P
					N = Q
					continue
				}
				break
				break
			}
			k = j
			R = O
			l = P
		}
		if l4 == 0 {
			n = k
			o = l
		} else {
			*(*int32)(unsafe.Add(b, uint32(l4)+4)) = R
			n = k
			o = l
		}
	}
	e = n * 9
	p = base.I32_rotl(o+e, int32(7)) * 5
	if l3 == 0 {
		u = e
		c = p
	} else {
		S = int32(*(*uint8)(unsafe.Add(b, uint32(l3))))
		if S == 0 {
			s = e
			Z = 0
			t = p
		} else {
			T = e
			q = 0
			U = p
			V = S
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				W = q + 1
				r = (T + V) * 9
				X = base.I32_rotl(r+U, int32(7)) * 5
				Y = int32(*(*uint8)(unsafe.Add(b, uint32(q+(l3+1)))))
				if Y != 0 {
					T = r
					q = W
					U = X
					V = Y
					continue
				}
				break
				break
			}
			s = r
			Z = W
			t = X
		}
		if l4 == 0 {
			u = s
			c = t
		} else {
			*(*int32)(unsafe.Add(b, uint32(l4)+8)) = Z
			u = s
			c = t
		}
	}
	v = u ^ c + base.I32_rotl(c, int32(14))
	w = v ^ c + base.I32_rotl(v, int32(26))
	aa = w ^ v + base.I32_rotl(w, int32(5))
	m.StepsLeft = a
	return aa ^ w + base.I32_rotl(aa, int32(24))
}
func Fn5112(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, z, A, B, C, D, E, F, g, G, h, H, I, i, J, K int32
	var L, N, j, k, l, n, O, P, o, Q, R, S, c, p, T, Z int32
	var q, aa, ab, r, U, V, s, t, u, f, W, v, w, ac, ad, X int32
	var x, y, Y, ae, e int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l1 == d) != 0 {
		e = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = base.I32_rotl(A, int32(15))
	C = A ^ 15104
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D != 0 {
		goto f
	}
	i = C
	J = B
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = i * 81
	N = 7
	j = 5
	k = base.I32_rotl(L+base.I32_rotl(J+i*9, N)*j, N) * j
	l = k ^ L + base.I32_rotl(k, int32(14))
	n = l ^ k + base.I32_rotl(l, int32(26))
	O = n ^ l + base.I32_rotl(n, j)
	P = O ^ n + base.I32_rotl(O, int32(24))
	o = z - 1
	Q = P & o
	R = K + Q*20
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		e = d
		goto a
	}
	c = R
	p = 0
	T = S
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T != P|-2147483648 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(Z == 0)|base.B2i32(q != l1) != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab == 0 {
		goto d
	}
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(r == 0)|base.B2i32(r != U) != 0 {
		v = r
		w = U
		goto e
	}
	V = 1
	s = q + V
	t = l1 + V
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if f == 0 {
		v = f
		w = u
		goto e
	}
	W = 1
	if f == u {
		s = s + W
		t = t + W
		goto i
	}
	v = f
	w = u
e:
	if v-w != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad == 0 {
		goto d
	}
b:
	X = p + (Q + 1)
	if X&o != 0 {
		goto j
	}
	x = K
k:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		e = d
		goto a
	}
	Y = p + 1
	if uint32(Y) <= uint32((X-y)&o) {
		c = x
		p = Y
		T = y
		goto h
	}
	e = d
a:
	m.StepsLeft = b
	return e
f:
	E = D
	F = C
	g = l1 + 1
	G = B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = (F + E&255) * 9
	H = base.I32_rotl(h+G, int32(7)) * 5
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if I != 0 {
		E = I
		F = h
		g = g + 1
		G = H
		goto l
	}
	i = h
	J = H
	goto g
m:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = ae
	goto a
d:
	goto m
j:
	x = c + 20
	goto k
}
func Fn5129(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, n, d, e, o, B, C, f, p, q, r, i, s, t, j int32
	var u, D, v, E, w, F, k, G, x, y, H, z, I, J, K, l int32
	var g, A int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = h - c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) <= uint32(n+d-e) {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f-e) < uint32(l1) {
		goto f
	}
	if uint32(l1) < uint32(d) {
		goto g
	}
	i = l1 + e
	s = 100
	if uint32(f-s) < uint32(i) {
		goto h
	}
	t = i + s
i:
	j = t
j:
	u = j + 1
	if c == h {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	k = m.T0[F].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = H + 1
	if z == 0 {
		goto c
	}
	base.MemoryCopy(m, k, y, z)
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = k
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
n:
	g = 0
b:
	m.StepsLeft = b
	return g
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A | 1
	m.StepsLeft = b
	return -1
e:
	o = e + 1
	if o != 0 {
		goto o
	}
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + n
	goto n
o:
	base.MemoryCopy(m, c, h, o)
	goto p
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p&3 != 0 {
		g = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p | 2
	m.StepsLeft = b
	return -1
g:
	q = 1
	if uint32(int32(uint32(f)>>(uint(q)%32))) < uint32(d) {
		goto q
	}
	r = d << (uint(q) % 32)
r:
	j = r
	goto j
q:
	r = f
	goto r
h:
	t = i
	goto i
k:
	D = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	v = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if v != 0 {
		l = v
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w&3 != 0 {
		g = -1
		goto b
	}
	A = w
	goto d
a:
	m.StepsLeft = b
	return 0
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if x&3 != 0 {
		g = -1
		goto b
	}
	A = x
	goto d
}
func Fn5160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, r, g, C, h, D, c, i, j, s, d, n, o, E, e, t int32
	var u, v, w, f, k, x, y, p, z, A, B, F, q int32
	l = 0
	if l0 == l {
		goto e
	}
	if l1 <= 0 {
		goto f
	}
	g = l1
g:
	C = *(*int32)(unsafe.Add(b, _consts[115]))
	m.StepsLeft = a - 1
	h = m.T0[C].(func(*base.Module, int32) int32)(m, g+1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	if h == 0 {
		q = l
		goto c
	}
	if g != 0 {
		goto i
	}
	B = h
j:
	F = 0
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(F)
	q = h
c:
	m.StepsLeft = a
	return q
e:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	r = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	if r < 0 {
		q = l
		goto c
	}
	g = r
	goto g
h:
	m.StepsLeft = a
	return 0
i:
	c = l0
	i = g
	j = h
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if base.B2i32(s != 37)|base.B2i32(uint32(i) < 3) != 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	n = d - 48
	o = 255
	E = base.B2i32(uint32(n&o) < 10)
	if base.B2i32(E == 0)&base.B2i32(uint32((d&-33-71)&o) < 250) != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	t = e - 48
	u = 255
	v = t & u
	if base.B2i32(10 <= uint32(v))&base.B2i32(uint32((e&-33-71)&u) < 250) != 0 {
		goto a
	}
	if uint32(n&o) < 10 {
		f = n
		goto d
	}
	if uint32((d-97)&255) <= 5 {
		goto l
	}
	if uint32((d-65)&255) < 6 {
		goto m
	}
	w = 0
n:
	f = w
d:
	if uint32(v) <= 9 {
		goto o
	}
	if uint32((e-97)&255) <= 5 {
		goto p
	}
	if 5 < uint32((e-65)&255) {
		k = f
		goto b
	}
	k = e + f<<4 - 55
b:
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(k)
	x = 3
	p = i - x
	z = c + x
q:
	A = j + 1
	if p != 0 {
		c = z
		i = p
		j = A
		goto k
	}
	B = A
	goto j
a:
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(s)
	y = 1
	p = i - y
	z = c + y
	goto q
l:
	f = d - 87
	goto d
m:
	w = d - 55
	goto n
o:
	k = f<<4 | t
	goto b
p:
	k = e + f<<4 - 87
	goto b
}
func Fn5161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, k, l, f, d, n, o, e, g, p, q, r, s, z, A int32
	var h, t, B, C, D, E, F, i, u, v, G, H, w, x, I, j int32
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = 0
	if l0 == l {
		e = l
		goto a
	}
	f = 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	n = 255
	if base.B2i32(uint32((d-48)&n) < 10)|base.B2i32(uint32((d&223-65)&n) < 26)|(base.B2i32(d == 95)|base.B2i32(uint32(d-45) < 2))|base.B2i32(d == 126) != 0 {
		e = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o&1 != 0 {
		goto j
	}
	if o&4 == 0 {
		goto e
	}
	if base.I32_extend8_s(d) < 33 {
		e = f
		goto a
	}
	switch d - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		e = f
		goto a
	default:
	}
e:
	e = 0
a:
	if e != 0 {
		goto b
	}
	g = k - 33
	if 31 < uint32(g) {
		goto d
	}
	if int32(1)<<(uint(g)%32)&-704622615 != 0 {
		goto b
	}
	if g != 4 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((p-48)&255) < 10 {
		goto f
	}
	switch p - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto f
	default:
	}
d:
	if l0 != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	j = 0
g:
	m.StepsLeft = b
	return j
b:
	if k == 37 {
		goto m
	}
	r = 1
n:
	c = c + r
	goto i
j:
	switch d - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		e = f
		goto a
	default:
		goto e
	}
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((q-48)&255) < 10 {
		goto b
	}
	switch q - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto b
	default:
		goto d
	}
m:
	r = 3
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = c - h
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if B&2 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	E = Fn5160(m, h, t)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	i = E
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	u = -1
	if i == 0 {
		j = u
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if v != 0 {
		goto s
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	x = Fn5021(m, w, c-w)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x
	if x == 0 {
		j = u
		goto g
	}
	goto l
o:
	z = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto p
	}
c:
	m.StepsLeft = b
	return 0
q:
	m.StepsLeft = b - 1
	C = Fn5021(m, h, t)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	i = C
	goto r
s:
	G = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto h
	goto h
}
func Fn5224(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, x, e, y, z, f, o, A, p, B, C, D, g, c, j, E int32
	var k, F, q, G, h, r, H, s, I, l, J, t, K, i, u, L int32
	var v, N, O, P, d int32
	var w int64
	n = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	m.StepsLeft = b - 1
	Fn5220(m, e+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	if 4294967296 <= uint64(w) {
		goto c
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn5223(m, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if A != 61 {
		d = n
		goto b
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o + p
	B = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = B + p
	m.StepsLeft = b - 1
	Fn5223(m, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+362)))
	if D&8 != 0 {
		goto e
	}
	g = 10000000
f:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch E - 34 {
	case 0:
		goto g
	default:
	case 5:
		goto h
	}
	m.StepsLeft = b - 1
	O = Fn5226(m, l1, 10425800, 0, 1, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	goto d
e:
	g = 1000000000
	goto f
h:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j + l
	J = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J + l
	m.StepsLeft = b - 1
	t = Fn5226(m, l1, 10425792, 0, l, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if L != 39 {
		d = t
		goto b
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u + v
	N = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = N + v
	d = t
	goto b
g:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j + k
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F + k
	m.StepsLeft = b - 1
	q = Fn5226(m, l1, 10425784, 0, k, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if H != 34 {
		d = q
		goto b
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r + s
	I = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = I + s
	d = q
	goto b
}
func Fn5254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	g := m.StepsLeft
	b := m.M
	var t, l, u, E, n, o, a, p, c, h, i, v, F, G, w, x int32
	var H, y, I, z, J, K, A, q, r, B, C, s, j, k, D, d int32
	var e, f int32
	t = 0
	if l3 == t {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l4)))
	if u <= 0 {
		j = l1
		k = l3
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l2)))
	n = l1 + E
	o = l3 + u
	a = l3
	p = l1
	c = t
e:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	h = l1 + c
	i = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	if 0 <= i {
		goto f
	}
	v = i & 255
	if uint32(i) <= 4294967263 {
		goto g
	}
	x = -2
	if 4294967279 < uint32(i) {
		d = a
		e = x
		f = c
		goto a
	}
	if o-a < 3 {
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0+v&47))))
	y = 6
	I = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	z = 63
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0+H<<(uint(y)%32)+I&z)+48)))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0+J<<(uint(y)%32)+K&z)+48)))
	if A == 0 {
		d = a
		e = x
		f = c
		goto a
	}
	if uint32(n) <= uint32(h) {
		goto i
	}
	q = A
	r = 3
c:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(q)
	B = 1
	C = c + B
	s = a + r
	if uint32(s) < uint32(o) {
		a = s
		p = p + B
		c = C
		goto e
	}
	j = l1 + C
	k = s
b:
	D = j - l1
	d = k
	e = D
	f = D
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	*(*int32)(unsafe.Add(b, uint32(l4))) = d - l3
	m.StepsLeft = g
	return e
d:
	l = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = l
	*(*int32)(unsafe.Add(b, uint32(l4))) = l
	m.StepsLeft = g
	return l
f:
	if uint32(h) < uint32(n) {
		q = i
		r = 1
		goto c
	}
	d = a
	e = -3
	f = c
	goto a
g:
	if o-a < 2 {
		j = h
		k = a
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0+v&31))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0+F<<6+G&63)+48)))
	if w == 0 {
		goto j
	}
	if uint32(n) <= uint32(h) {
		goto k
	}
	q = w
	r = 2
	goto c
j:
	d = a
	e = -2
	f = c
	goto a
k:
	d = a
	e = -3
	f = c
	goto a
h:
	j = p
	k = a
	goto b
i:
	d = a
	e = -3
	f = c
	goto a
}
func Fn5260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, J, u, K, L, N, v, O, w, P, x, Q, f, l, R, S int32
	var n, y, T, z, U, V, A, c, g, W, X, h, i, B, C, Y int32
	var Z, o, aa, ab, p, d, ac, D, E, ad, F, ae, af, G, q, H int32
	var r, s, ag, ah, j, I, k, e int32
	t = 0
	if l0 == t {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto b
	}
	if l1 < 0 {
		goto j
	}
	u = 2
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	L = Fn5136(m, K, l2, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != 0 {
		e = u
		goto a
	}
	v = l0 + 16
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V == 0 {
		k = l1
		goto d
	}
	A = v
l:
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	if c == 0 {
		goto m
	}
	g = 0
	if c == g {
		h = g
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if W&3 != 0 {
		h = g
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = X
f:
	if uint32(h) < 4000 {
		k = g
		goto d
	}
	i = h
	B = t
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = 1
	if 2147483646 < uint32(i) {
		e = C
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 0
	if c == o {
		p = o
		goto g
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if aa&3 != 0 {
		p = o
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	p = ab
g:
	m.StepsLeft = b - 1
	d = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, Z, p, i)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if d < 0 {
		goto o
	}
	if uint32(i) <= uint32(d-1) {
		e = C
		goto a
	}
	E = 0
	if base.B2i32(c == E)|base.B2i32(d == E) != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ad&3 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(F) < uint32(d) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F - d
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + d
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af - d
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = d + G
	if base.B2i32(G < 0)^base.B2i32(q < d) != 0 {
		goto p
	}
	H = q
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H
	r = d + B
	s = 0
	if c == s {
		j = s
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if ag&3 != 0 {
		j = s
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = ah
h:
	if 3999 < uint32(j) {
		i = j
		B = r
		goto n
	}
	if r < 0 {
		goto r
	}
	I = r
s:
	k = I
d:
	m.StepsLeft = b
	return k
b:
	m.StepsLeft = b
	return -1
j:
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	goto b
c:
	m.StepsLeft = b
	return 0
k:
	w = l0 + 20
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P == 0 {
		goto t
	}
u:
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(v)))
	if l == f {
		n = f
		goto i
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if R&3 != 0 {
		n = f
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = S
i:
	if 256 <= uint32(n) {
		goto v
	}
	z = f
w:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U != 0 {
		A = w
		goto l
	}
	k = z
	goto d
t:
	m.StepsLeft = b - 1
	x = Fn5123(m, 4000)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x == 0 {
		e = u
		goto a
	}
	goto u
v:
	m.StepsLeft = b - 1
	y = Fn5244(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if y < 0 {
		goto b
	}
	z = y
	goto w
m:
	m.StepsLeft = b
	return 0
o:
	if d == -1 {
		goto x
	}
	D = 0 - d
y:
	e = D
	goto a
x:
	D = 1546
	goto y
p:
	H = q>>31 ^ -2147483648
	goto q
r:
	I = 2147483647
	goto s
}
func Fn5431(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, I, J, f, k, q, K, L, N, r, l, s, O, c, P, Q int32
	var R, S, t, u, v, T, w, U, d, x, y, z, g, A, h, V int32
	var B, C, n, D, W, o, X, Y, E, p, F, Z, i, G, e, H int32
	j = 0
	if base.B2i32(l0 == j)|base.B2i32(l1 == j) != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I == 18 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if J == 18 {
		goto a
	}
	f = l1
	k = j
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if q != K {
		goto k
	}
	l = k
l:
	s = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if s != 0 {
		f = s
		k = l
		goto j
	}
	if l != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if O == 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if P != 3 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q != 3 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != S {
		goto c
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if u == t {
		p = t
		goto d
	}
	v = -1
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	w = Fn5035(m, T, u, v)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if w == 0 {
		p = v
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(d == 0)|base.B2i32(d == c+44) != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if x == 0 {
		o = d
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+80))
	if y == 0 {
		o = d
		goto f
	}
	z = -1
	if d == 0 {
		n = z
		goto g
	}
	g = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		n = z
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if A != 0 {
		goto o
	}
p:
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if C != 0 {
		g = C
		goto n
	}
	n = 0
g:
	D = n
q:
	if D != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o = W
f:
	X = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
e:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	p = E
d:
	if p < 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn5395(m, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if F != 0 {
		i = F
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	e = G
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if H != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	G = i
	goto i
c:
	i = l1
	goto h
k:
	m.StepsLeft = b - 1
	L = Fn5423(m, f, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L < 0 {
		goto t
	}
	r = k
u:
	l = r
	goto l
b:
	m.StepsLeft = b
	return
t:
	r = 1
	goto u
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	G = l1
	goto i
o:
	h = A
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(h+20) {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(uint32(V) < uint32(d)) {
		D = 1
		goto q
	}
w:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B != 0 {
		h = B
		goto v
	}
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	e = H
	goto r
}
func Fn5452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, j, k, d, p, q, r, c, s, l, t, u, v, w, x, h int32
	var y, z, A, n, B, i, o, C, D, E, F, G, g, H int32
	var e int64
	f = 0
	if l1 != 0 {
		goto e
	}
	if l2 == 0 {
		g = f
		goto b
	}
	k = f
f:
	m.StepsLeft = b - 1
	d = Fn5429(m, l0, l2, k, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	F = Fn5409(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
b:
	m.StepsLeft = b
	return g
h:
	m.StepsLeft = b - 1
	Fn5395(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	if l2 == 0 {
		g = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		k = j
		goto f
	}
	g = f
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	if l3 != 0 {
		goto i
	}
	h = f
j:
	y = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if y != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l1
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	if h == 0 {
		goto c
	}
	i = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	o = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if o != 0 {
		i = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
c:
	C = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if C != 2 {
		goto p
	}
	m.StepsLeft = b - 1
	D = Fn5346(m, d, l3)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		g = 0
		goto b
	}
	m.StepsLeft = b
	return d
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	c = m.T0[r].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		g = f
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10465352
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	m.StepsLeft = b - 1
	l = Fn5022(m, l3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l
	if l == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, _consts[118]))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[119]))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	h = c
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn5353(m, z, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 2
	goto l
m:
	m.StepsLeft = b - 1
	Fn5400(m, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto n
p:
	m.StepsLeft = b
	return d
}
func Fn5461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, n, o, z, A, c, B, p, C, q, D, E, F, G, H int32
	var I, J, r, K, d, s, t, u, h, v, i, L, w, x, j, y int32
	var N, k, O, P, f, Q int32
	var e int64
	g = 0
	if l0 == g {
		goto i
	}
	l = 0
	if base.B2i32(l1 == l)|base.B2i32(l2 <= l) != 0 {
		f = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 11 < uint32(n) {
		f = g
		goto b
	}
	o = int32(1) << (uint(n) % 32)
	if o&408 == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	r = Fn5035(m, J, l1, l2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r == 0 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if base.B2i32(d == 0)|base.B2i32(d == l0+44) != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s == 0 {
		k = d
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+80))
	if t == 0 {
		k = d
		goto d
	}
	u = -1
	if d == 0 {
		j = u
		goto e
	}
	h = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		j = u
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if v != 0 {
		goto m
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if x != 0 {
		h = x
		goto l
	}
	j = 0
e:
	y = j
n:
	if y != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = N
d:
	O = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	f = g
b:
	m.StepsLeft = b
	return f
i:
	m.StepsLeft = b
	return 1
g:
	m.StepsLeft = b - 1
	Fn5395(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
j:
	if o&2054 == 0 {
		f = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	c = m.T0[A].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		f = -1
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10465352
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	m.StepsLeft = b - 1
	p = Fn5021(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	if p == 0 {
		goto g
	}
	q = 0
	D = *(*int32)(unsafe.Add(a, _consts[118]))
	if D == q {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[119]))
	if E == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	m.StepsLeft = b - 1
	H = Fn5432(m, l0, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto g
	}
	f = q
	goto b
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b
	return -1
m:
	i = v
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(d) < uint32(i+20) {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(uint32(L) < uint32(d)) {
		y = 1
		goto n
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		i = w
		goto o
	}
	goto f
	goto f
}
func Fn5704(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, p, S, f, w, q, T, bc, bd, U, F, V, W, be, X, bf int32
	var Y, Z, bg, bh, bi, bj, aa, G, ab, ac, ad, H, ae, af, x, bk int32
	var ag, bl, bm, ah, bn, g, r, ai, c, y, s, aj, bo, bp, ak, I int32
	var al, am, bq, an, br, ao, ap, bs, bt, bu, bv, aq, J, ar, as, at int32
	var K, au, av, z, bw, aw, bx, by, ax, bz, h, i, ay, bA, az, bB int32
	var aA, aB, bC, bD, bE, bF, aC, d, A, t, aD, bG, bH, aE, L, aF int32
	var aG, bI, aH, bJ, aI, aJ, bK, bL, bM, bN, aK, N, aL, aM, aN, O int32
	var aO, aP, B, bO, aQ, bP, bQ, aR, bR, j, k, aS, aT, e, C, u int32
	var aU, bS, bT, aV, P, aW, aX, bU, aY, bV, aZ, a0, bW, bX, bY, bZ int32
	var a1, Q, a2, a3, a4, R, a5, a6, D, b0, a7, b1, b2, a8, b3, l int32
	var n, a9, E, b4, ba, b5, b6, bb, b7, o int32
	v = -1
	if l0 == 0 {
		o = v
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S != 4 {
		goto N
	}
	if p&192 != 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ai == 0 {
		goto j
	}
	c = ai
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = -1
	if c == 0 {
		h = y
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj != 4 {
		goto P
	}
	if s&192 != 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ak == 0 {
		goto k
	}
	I = ak
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	al = Fn5704(m, I)
	a = m.M
	b = m.StepsLeft
	if al == 1 {
		goto R
	}
	if al != 0 {
		goto k
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	ap = bq&-193 | 128
S:
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(ap)
k:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bs != 0 {
		goto T
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = base.B2i32(bt != 0)
f:
	if i == 1 {
		goto U
	}
	if i != 0 {
		goto j
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	aB = bA&-193 | 128
V:
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(aB)
j:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bC != 0 {
		goto W
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b
	return base.B2i32(bD != 0)
a:
	m.StepsLeft = b
	return o
l:
	o = 1
	goto a
D:
	b7 = bb | 64
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(b7)
	goto l
m:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	bb = b6
	goto D
E:
	b5 = ba | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(b5)
	m.StepsLeft = b
	return 0
n:
	switch E {
	case 0:
		goto X
	case 1:
		goto m
	default:
		o = E
		goto a
	}
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aT == 0 {
		o = v
		goto a
	}
	e = aT
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = -1
	if e == 0 {
		l = C
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if aU != 4 {
		goto aa
	}
	if u&192 != 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aV == 0 {
		goto o
	}
	P = aV
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aW = Fn5704(m, P)
	a = m.M
	b = m.StepsLeft
	if aW == 1 {
		goto ac
	}
	if aW != 0 {
		goto o
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	a0 = bU&-193 | 128
ad:
	*(*uint16)(unsafe.Add(a, uint32(e)+50)) = uint16(a0)
o:
	bW = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bW != 0 {
		goto ae
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = base.B2i32(bX != 0)
g:
	if n != 1 {
		E = n
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if a9 != 0 {
		e = a9
		goto Z
	}
	goto m
af:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+48)))
	if bE == 65516 {
		goto l
	}
	bF = 65516
	*(*uint16)(unsafe.Add(a, uint32(l0)+48)) = uint16(bF)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aC == 0 {
		o = v
		goto a
	}
	d = aC
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = -1
	if d == 0 {
		j = A
		goto d
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if aD != 4 {
		goto ah
	}
	if t&192 != 0 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aE == 0 {
		goto p
	}
	L = aE
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aF = Fn5704(m, L)
	a = m.M
	b = m.StepsLeft
	if aF == 1 {
		goto aj
	}
	if aF != 0 {
		goto p
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	aJ = bI&-193 | 128
ak:
	*(*uint16)(unsafe.Add(a, uint32(d)+50)) = uint16(aJ)
p:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bK != 0 {
		goto al
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = base.B2i32(bL != 0)
h:
	if k != 1 {
		E = k
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aS != 0 {
		d = aS
		goto ag
	}
	goto m
N:
	if p&64 != 0 {
		goto l
	}
	if p&128 != 0 {
		goto am
	}
	switch S + 1 {
	case 0:
		goto an
	case 1, 4:
		bb = p
		goto D
	case 2, 3, 6, 7, 8, 9, 10, 20:
		ba = p
		goto E
	default:
		o = v
		goto a
	case 11, 15, 16, 17, 18, 19, 21:
		goto Y
	case 12, 13, 14:
		goto af
	}
am:
	m.StepsLeft = b
	return 0
an:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = -1
	if f == 0 {
		g = w
		goto e
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T != 4 {
		goto ao
	}
	if q&192 != 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if U == 0 {
		goto q
	}
	F = U
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	V = Fn5704(m, F)
	a = m.M
	b = m.StepsLeft
	if V == 1 {
		goto aq
	}
	if V != 0 {
		goto q
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	Z = be&-193 | 128
ar:
	*(*uint16)(unsafe.Add(a, uint32(f)+50)) = uint16(Z)
q:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if bg != 0 {
		goto as
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = base.B2i32(bh != 0)
i:
	E = r
	goto n
e:
	r = g
	goto i
r:
	g = 1
	goto e
F:
	bn = ah | 64
	*(*uint16)(unsafe.Add(a, uint32(f)+50)) = uint16(bn)
	goto r
s:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	ah = bm
	goto F
G:
	bl = ag | 128
	*(*uint16)(unsafe.Add(a, uint32(f)+50)) = uint16(bl)
	r = 0
	goto i
t:
	switch x {
	case 0:
		goto at
	case 1:
		goto s
	default:
		g = x
		goto e
	}
au:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ad == 0 {
		g = w
		goto e
	}
	H = ad
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ae = Fn5704(m, H)
	a = m.M
	b = m.StepsLeft
	if ae != 1 {
		x = ae
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if af != 0 {
		H = af
		goto av
	}
	goto s
aw:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	if bi == 65516 {
		goto r
	}
	bj = 65516
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(bj)
	aa = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aa == 0 {
		g = w
		goto e
	}
	G = aa
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ab = Fn5704(m, G)
	a = m.M
	b = m.StepsLeft
	if ab != 1 {
		x = ab
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if ac != 0 {
		G = ac
		goto ax
	}
	goto s
ao:
	if q&64 != 0 {
		goto r
	}
	if q&128 != 0 {
		goto ay
	}
	switch T + 1 {
	case 0:
		goto az
	case 1, 4:
		ah = q
		goto F
	case 2, 3, 6, 7, 8, 9, 10, 20:
		ag = q
		goto G
	default:
		g = w
		goto e
	case 11, 15, 16, 17, 18, 19, 21:
		goto au
	case 12, 13, 14:
		goto aw
	}
ay:
	r = 0
	goto i
az:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	bd = Fn5704(m, bc)
	a = m.M
	b = m.StepsLeft
	x = bd
	goto t
aA:
	X = 128
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+50)))
	if bf&X != 0 {
		goto aB
	}
	Y = 64
aC:
	Z = Y
	goto ar
aq:
	W = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if W != 0 {
		F = W
		goto ap
	}
	goto aA
aB:
	Y = X
	goto aC
as:
	r = 0
	goto i
at:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	ag = bk
	goto G
aD:
	az = 128
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if bB&az != 0 {
		goto aE
	}
	aA = 64
aF:
	aB = aA
	goto V
b:
	i = h
	goto f
u:
	h = 1
	goto b
H:
	bz = ax | 64
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(bz)
	goto u
v:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	ax = by
	goto H
I:
	bx = aw | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(bx)
	i = 0
	goto f
w:
	switch z {
	case 0:
		goto aG
	case 1:
		goto v
	default:
		h = z
		goto b
	}
aH:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if at == 0 {
		h = y
		goto b
	}
	K = at
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	au = Fn5704(m, K)
	a = m.M
	b = m.StepsLeft
	if au != 1 {
		z = au
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if av != 0 {
		K = av
		goto aI
	}
	goto v
aJ:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+48)))
	if bu == 65516 {
		goto u
	}
	bv = 65516
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(bv)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aq == 0 {
		h = y
		goto b
	}
	J = aq
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ar = Fn5704(m, J)
	a = m.M
	b = m.StepsLeft
	if ar != 1 {
		z = ar
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(J)+32))
	if as != 0 {
		J = as
		goto aK
	}
	goto v
P:
	if s&64 != 0 {
		goto u
	}
	if s&128 != 0 {
		goto aL
	}
	switch aj + 1 {
	case 0:
		goto aM
	case 1, 4:
		ax = s
		goto H
	case 2, 3, 6, 7, 8, 9, 10, 20:
		aw = s
		goto I
	default:
		h = y
		goto b
	case 11, 15, 16, 17, 18, 19, 21:
		goto aH
	case 12, 13, 14:
		goto aJ
	}
aL:
	i = 0
	goto f
aM:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	bp = Fn5704(m, bo)
	a = m.M
	b = m.StepsLeft
	z = bp
	goto w
aN:
	an = 128
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if br&an != 0 {
		goto aO
	}
	ao = 64
aP:
	ap = ao
	goto S
R:
	am = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if am != 0 {
		I = am
		goto Q
	}
	goto aN
aO:
	ao = an
	goto aP
T:
	i = 0
	goto f
aG:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	aw = bw
	goto I
U:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ay != 0 {
		c = ay
		goto O
	}
	goto aD
aE:
	aA = az
	goto aF
W:
	m.StepsLeft = b
	return 0
d:
	k = j
	goto h
x:
	j = 1
	goto d
J:
	bR = aR | 64
	*(*uint16)(unsafe.Add(a, uint32(d)+50)) = uint16(bR)
	goto x
y:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	aR = bQ
	goto J
K:
	bP = aQ | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+50)) = uint16(bP)
	k = 0
	goto h
z:
	switch B {
	case 0:
		goto aQ
	case 1:
		goto y
	default:
		j = B
		goto d
	}
aR:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aN == 0 {
		j = A
		goto d
	}
	O = aN
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aO = Fn5704(m, O)
	a = m.M
	b = m.StepsLeft
	if aO != 1 {
		B = aO
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if aP != 0 {
		O = aP
		goto aS
	}
	goto y
aT:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+48)))
	if bM == 65516 {
		goto x
	}
	bN = 65516
	*(*uint16)(unsafe.Add(a, uint32(d)+48)) = uint16(bN)
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aK == 0 {
		j = A
		goto d
	}
	N = aK
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aL = Fn5704(m, N)
	a = m.M
	b = m.StepsLeft
	if aL != 1 {
		B = aL
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(N)+32))
	if aM != 0 {
		N = aM
		goto aU
	}
	goto y
ah:
	if t&64 != 0 {
		goto x
	}
	if t&128 != 0 {
		goto aV
	}
	switch aD + 1 {
	case 0:
		goto aW
	case 1, 4:
		aR = t
		goto J
	case 2, 3, 6, 7, 8, 9, 10, 20:
		aQ = t
		goto K
	default:
		j = A
		goto d
	case 11, 15, 16, 17, 18, 19, 21:
		goto aR
	case 12, 13, 14:
		goto aT
	}
aV:
	k = 0
	goto h
aW:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	bH = Fn5704(m, bG)
	a = m.M
	b = m.StepsLeft
	B = bH
	goto z
aX:
	aH = 128
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	if bJ&aH != 0 {
		goto aY
	}
	aI = 64
aZ:
	aJ = aI
	goto ak
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if aG != 0 {
		L = aG
		goto ai
	}
	goto aX
aY:
	aI = aH
	goto aZ
al:
	k = 0
	goto h
aQ:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	aQ = bO
	goto K
c:
	n = l
	goto g
A:
	l = 1
	goto c
L:
	b3 = a8 | 64
	*(*uint16)(unsafe.Add(a, uint32(e)+50)) = uint16(b3)
	goto A
B:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	a8 = b2
	goto L
M:
	b1 = a7 | 128
	*(*uint16)(unsafe.Add(a, uint32(e)+50)) = uint16(b1)
	n = 0
	goto g
C:
	switch D {
	case 0:
		goto a0
	case 1:
		goto B
	default:
		l = D
		goto c
	}
a1:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a4 == 0 {
		l = C
		goto c
	}
	R = a4
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a5 = Fn5704(m, R)
	a = m.M
	b = m.StepsLeft
	if a5 != 1 {
		D = a5
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if a6 != 0 {
		R = a6
		goto a2
	}
	goto B
a3:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(e)+48)))
	if bY == 65516 {
		goto A
	}
	bZ = 65516
	*(*uint16)(unsafe.Add(a, uint32(e)+48)) = uint16(bZ)
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if a1 == 0 {
		l = C
		goto c
	}
	Q = a1
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	a2 = Fn5704(m, Q)
	a = m.M
	b = m.StepsLeft
	if a2 != 1 {
		D = a2
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if a3 != 0 {
		Q = a3
		goto a4
	}
	goto B
aa:
	if u&64 != 0 {
		goto A
	}
	if u&128 != 0 {
		goto a5
	}
	switch aU + 1 {
	case 0:
		goto a6
	case 1, 4:
		a8 = u
		goto L
	case 2, 3, 6, 7, 8, 9, 10, 20:
		a7 = u
		goto M
	default:
		l = C
		goto c
	case 11, 15, 16, 17, 18, 19, 21:
		goto a1
	case 12, 13, 14:
		goto a3
	}
a5:
	n = 0
	goto g
a6:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	bT = Fn5704(m, bS)
	a = m.M
	b = m.StepsLeft
	D = bT
	goto C
a7:
	aY = 128
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	if bV&aY != 0 {
		goto a8
	}
	aZ = 64
a9:
	a0 = aZ
	goto ad
ac:
	aX = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if aX != 0 {
		P = aX
		goto ab
	}
	goto a7
a8:
	aZ = aY
	goto a9
ae:
	n = 0
	goto g
a0:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	a7 = b0
	goto M
X:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	ba = b4
	goto E
}
func Fn5727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Z, c, d, aa, ab, aT, v, ac, w, x, ad, aU, ae, k, aV, y int32
	var af, z, A, ag, aW, ah, l, aX, aY, aZ, B, ai, C, D, aj, a0 int32
	var ak, n, a1, E, al, F, G, am, a2, an, o, e, a3, ao, p, ap int32
	var a4, aq, ar, g, as, at, H, au, a5, h, q, I, J, K, av, a6 int32
	var aw, ax, ay, L, a7, N, O, az, a8, aA, i, a9, ba, aB, bb, bc int32
	var bd, be, P, aC, Q, R, aD, bf, aE, r, bg, S, aF, T, U, aG int32
	var bh, aH, s, V, aI, aJ, W, aK, X, Y, aL, bi, aM, t, aN, aO int32
	var u, bj, aP, aQ, bk, bl, bm, aR, j, bn, bo, bp, aS, f int32
	Z = 0
	if l0 == Z {
		goto q
	}
	c = l0
	d = Z
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)+36))
	ab = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if l1 == 0 {
		goto s
	}
	if aa == 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if aZ != 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ai = 8550739
	if B == ai {
		goto t
	}
	if B == 0 {
		goto u
	}
	C = B
	D = ai
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aj != a0 {
		goto w
	}
	ak = 1
	if aj != 0 {
		C = C + ak
		D = D + ak
		goto v
	}
	n = 1
f:
	if n == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	E = *(*int32)(unsafe.Add(b, uint32(a1)+8))
	al = 8679737
	if E == al {
		goto x
	}
	if E == 0 {
		goto y
	}
	F = E
	G = al
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if am != a2 {
		goto A
	}
	an = 1
	if am != 0 {
		F = F + an
		G = G + an
		goto z
	}
	o = 1
g:
	if o == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn5470(m, c, 8553823)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	ao = 0
	if e == ao {
		goto h
	}
	p = ao
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = e + p
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	aq = a4 - 9
	ar = 0
	if base.B2i32(23 < uint32(aq))|base.B2i32(int32(1)<<(uint(aq)%32)&8388627 == ar) == ar {
		goto C
	}
	if p == 0 {
		goto D
	}
	h = e
	q = ap
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	switch I {
	case 0:
		L = h
		goto i
	default:
		aw = I
		ax = q
	case 9, 10, 13, 32:
		goto F
	}
G:
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(aw)
	ay = 1
	h = h + ay
	q = ax + ay
	goto E
q:
	m.StepsLeft = a
	return 0
H:
	m.StepsLeft = a
	return f
c:
	if ab != 0 {
		c = ab
		d = f
		goto r
	}
	goto H
a:
	bd = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if bd == 0 {
		f = d
		goto c
	}
	be = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if be != 1 {
		f = d
		goto c
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+8))
	aC = 8562020
	if P == aC {
		goto I
	}
	if P == 0 {
		goto J
	}
	Q = P
	R = aC
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if aD != bf {
		goto L
	}
	aE = 1
	if aD != 0 {
		Q = Q + aE
		R = R + aE
		goto K
	}
	r = 1
j:
	if r == 0 {
		f = d
		goto c
	}
	bg = *(*int32)(unsafe.Add(b, uint32(c)+36))
	S = *(*int32)(unsafe.Add(b, uint32(bg)+8))
	aF = 8679737
	if S == aF {
		goto M
	}
	if S == 0 {
		goto N
	}
	T = S
	U = aF
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if aG != bh {
		goto P
	}
	aH = 1
	if aG != 0 {
		T = T + aH
		U = U + aH
		goto O
	}
	s = 1
k:
	if s == 0 {
		f = d
		goto c
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+52))
	if V == 0 {
		j = d
		goto d
	}
	aI = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if aI == 0 {
		j = d
		goto d
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(aI)+12))
	if aJ == 0 {
		j = d
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(aJ)+8))
	aK = 8476090
	if W == aK {
		goto Q
	}
	if W == 0 {
		goto R
	}
	X = W
	Y = aK
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if aL != bi {
		goto T
	}
	aM = 1
	if aL != 0 {
		X = X + aM
		Y = Y + aM
		goto S
	}
	t = 1
l:
	if t == 0 {
		j = d
		goto d
	}
	aN = *(*int32)(unsafe.Add(b, uint32(V)+8))
	if aN == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(b, uint32(aN)+12))
	if aO == 0 {
		goto o
	}
	u = aO
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = *(*int32)(unsafe.Add(b, uint32(u)+4))
	if bj == 1 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(b, uint32(u)+24))
	if aP != 0 {
		u = aP
		goto U
	}
o:
	aQ = 0
W:
	bk = *(*int32)(unsafe.Add(b, uint32(aQ)+12))
	m.StepsLeft = a - 1
	bl = Fn5727(m, bk, l1)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl != 0 {
		goto X
	}
	aR = d
Y:
	j = aR
d:
	bn = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	bo = Fn5727(m, bn, l1)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo != 0 {
		goto Z
	}
	aS = j
aa:
	f = aS
	goto c
s:
	if aa == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if aT != 1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ac = 8409814
	if v == ac {
		goto ab
	}
	if v == 0 {
		goto ac
	}
	w = v
	x = ac
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if ad != aU {
		goto ae
	}
	ae = 1
	if ad != 0 {
		w = w + ae
		x = x + ae
		goto ad
	}
	k = 1
m:
	if k == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(b, uint32(c)+36))
	y = *(*int32)(unsafe.Add(b, uint32(aV)+8))
	af = 8679737
	if y == af {
		goto af
	}
	if y == 0 {
		goto ag
	}
	z = y
	A = af
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if ag != aW {
		goto ai
	}
	ah = 1
	if ag != 0 {
		z = z + ah
		A = A + ah
		goto ah
	}
	l = 1
n:
	if l == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5434(m, c)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5395(m, c)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	f = 1
	goto c
ab:
	k = 1
	goto m
ac:
	k = 0
	goto m
ae:
	k = 0
	goto m
af:
	l = 1
	goto n
ag:
	l = 0
	goto n
ai:
	l = 0
	goto n
b:
	m.StepsLeft = a
	return 0
t:
	n = 1
	goto f
u:
	n = 0
	goto f
w:
	n = 0
	goto f
x:
	o = 1
	goto g
y:
	o = 0
	goto g
A:
	o = 0
	goto g
aj:
	if e == 0 {
		f = d
		goto c
	}
	if l1 == e {
		goto ak
	}
	if l1 == 0 {
		goto al
	}
	if e == 0 {
		goto am
	}
	N = l1
	O = e
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if az != a8 {
		goto ao
	}
	aA = 1
	if az != 0 {
		N = N + aA
		O = O + aA
		goto an
	}
	i = 1
e:
	if i != 0 {
		goto ap
	}
	aB = d
aq:
	bb = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a - 1
	m.T0[bb].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	f = aB
	goto c
h:
	goto aj
C:
	p = p + 1
	goto B
i:
	a7 = 0
	*(*uint8)(unsafe.Add(b, uint32(L))) = uint8(a7)
	goto h
D:
	g = e
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch as {
	case 0:
		goto h
	default:
	case 9, 10, 13, 32:
		goto ar
	}
	g = g + 1
	goto p
ar:
	at = as
	H = g
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch at & 255 {
	case 0:
		L = g
		goto i
	default:
	case 9, 10, 13, 32:
		goto at
	}
	g = H
	goto p
at:
	au = H + 1
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	at = a5
	H = au
	goto as
F:
	J = I
	K = q
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch J & 255 {
	case 0:
		L = h
		goto i
	default:
		aw = J
		ax = K
		goto G
	case 9, 10, 13, 32:
	}
	av = K + 1
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(av))))
	J = a6
	K = av
	goto au
ak:
	i = 1
	goto e
al:
	i = 0
	goto e
am:
	i = 0
	goto e
ao:
	i = 0
	goto e
ap:
	m.StepsLeft = a - 1
	Fn5434(m, c)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5395(m, c)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	aB = 1
	goto aq
I:
	r = 1
	goto j
J:
	r = 0
	goto j
L:
	r = 0
	goto j
M:
	s = 1
	goto k
N:
	s = 0
	goto k
P:
	s = 0
	goto k
Q:
	t = 1
	goto l
R:
	t = 0
	goto l
T:
	t = 0
	goto l
V:
	aQ = u
	goto W
X:
	aR = 1
	goto Y
Z:
	aS = 1
	goto aa
}
func Fn5958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, x, k, f, g, y, c, z, h, A, B, C, D, l, n, o int32
	var E, F, p, q, i, r, G, H, I, J, d, K, j, L, N, O int32
	var P, s, t, u, Q, R, S, v, w int32
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(l2 == e) != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = x
	k = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if k != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q != 0 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if I != 0 {
		goto g
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = v
	w = v
h:
	m.StepsLeft = b
	return w
b:
	w = -1
	goto h
c:
	f = e
	g = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	c = m.T0[y].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	if f == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
l:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != 0 {
		f = c
		g = p
		goto i
	}
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	h = 0
	if l0 != 0 {
		goto m
	}
	l = h
	n = h
	o = h
n:
	m.StepsLeft = b - 1
	Fn5484(m, o, l, n, 16, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = D
	n = C
	o = B
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c
	goto l
e:
	i = q
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r != 0 {
		i = r
		goto o
	}
	goto f
g:
	J = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	d = m.T0[J].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = d
		*(*int64)(unsafe.Add(a, uint32(d))) = 0
		R = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		S = *(*int32)(unsafe.Add(a, uint32(R)+4))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
		m.StepsLeft = b
		return 0
	}
	j = 0
	if l0 != 0 {
		goto p
	}
	s = j
	t = j
	u = j
q:
	m.StepsLeft = b - 1
	Fn5484(m, u, s, t, 16, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	m.StepsLeft = b
	return -1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = P
	t = O
	u = N
	goto q
}
func Fn6069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var r, w, d, s, x, e, f, g, t, y, z, h, i, j, u, A int32
	var k, l, n, v, B, C, o, p, q, c int32
	_ = w
	if l1 == 0 {
		goto e
	}
	switch l0 - 47 {
	case 0, 15:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto f
	default:
	}
	if l0 == 32 {
		goto a
	}
f:
	if l0 <= 255 {
		goto g
	}
	w = 10401492
	if uint32(l0) <= 65535 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, _consts[120]))
	u = 0
	if base.B2i32(j == u)|base.B2i32(j <= u) != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, _consts[121]))
	k = j - 1
	l = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = int32(uint32(k+l) >> 1)
	v = A + n<<3
	B = *(*int32)(unsafe.Add(b, uint32(v)))
	if uint32(l0) < uint32(B) {
		goto j
	}
	C = *(*int32)(unsafe.Add(b, uint32(v)+4))
	if uint32(l0) <= uint32(C) {
		goto k
	}
	o = k
	p = n + 1
l:
	if p <= o {
		k = o
		l = p
		goto i
	}
c:
	q = 0
d:
	if q|base.B2i32(l0 == 12295)|(base.B2i32(uint32(l0-19968) < 20902)|base.B2i32(uint32(l0-12321) < 9)) != 0 {
		c = 1
		goto b
	}
a:
	c = 0
b:
	m.StepsLeft = a
	return c
e:
	switch l0 - 47 {
	case 0, 15:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto m
	default:
	}
	if l0 == 32 {
		goto a
	}
m:
	r = 1
	if base.B2i32(l0 == 58)|base.B2i32(uint32(l0&-33-65) < 26)|(base.B2i32(l0 == 95)|base.B2i32(uint32(l0-65536) < 917504))|(base.B2i32(uint32(l0-65008) < 526)|base.B2i32(uint32(l0-63744) < 1232)|(base.B2i32(uint32(l0-12289) < 43007)|base.B2i32(uint32(l0-11264) < 1008)))|(base.B2i32(l0&-2 == 8204)|base.B2i32(uint32(l0-8304) < 288)|(base.B2i32(uint32(l0-895) < 7297)|base.B2i32(uint32(l0-880) < 14))|(base.B2i32(uint32(l0-248) < 520)|base.B2i32(uint32(l0-192) < 23))) != 0 {
		c = r
		goto b
	}
	if 31 <= uint32(l0-216) {
		goto a
	}
	c = r
	goto b
g:
	if base.B2i32(uint32(l0-192) < 23)|base.B2i32(uint32(l0&-33-65) < 26)|(base.B2i32(uint32(l0-216) < 31)|base.B2i32(247 < l0)) != 0 {
		c = 1
		goto b
	}
	m.StepsLeft = a
	return base.B2i32(l0 == 95) | base.B2i32(l0 == 58)
h:
	d = *(*int32)(unsafe.Add(b, _consts[122]))
	s = 0
	if base.B2i32(d == s)|base.B2i32(d <= s) != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, _consts[123]))
	e = d - 1
	f = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(uint32(e+f) >> 1)
	t = x + g<<2
	y = int32(*(*uint16)(unsafe.Add(b, uint32(t))))
	if l0 < y {
		goto o
	}
	z = int32(*(*uint16)(unsafe.Add(b, uint32(t)+2)))
	if uint32(l0&65535) <= uint32(z) {
		goto p
	}
	h = e
	i = g + 1
q:
	if i <= h {
		e = h
		f = i
		goto n
	}
	goto c
o:
	h = g - 1
	i = f
	goto q
p:
	q = 1
	goto d
j:
	o = n - 1
	p = l
	goto l
k:
	q = 1
	goto d
}
func Fn6092(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, y, d, z, A, B, C, n, D, E, F, G, H, I, J, K int32
	var o, f, c, e, i, p, j, q, r, s, k, L, t, N, O, P int32
	var g, u, Q, R, S, v, l, w, T, h, U, V int32
	x = *(*int32)(unsafe.Add(b, uint32(l0)+360))
	y = *(*int32)(unsafe.Add(b, _consts[115]))
	m.StepsLeft = a - 1
	d = m.T0[y].(func(*base.Module, int32) int32)(m, 10)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	C = *(*int32)(unsafe.Add(b, uint32(B)+16))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if 10 <= uint32((n-48)&255) {
		h = d
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(n)
	m.StepsLeft = a - 1
	Fn6023(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	F = *(*int32)(unsafe.Add(b, uint32(E)+16))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if G != 46 {
		h = d
		goto b
	}
	H = 46
	*(*uint8)(unsafe.Add(b, uint32(d)+1)) = uint8(H)
	m.StepsLeft = a - 1
	Fn6023(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	K = *(*int32)(unsafe.Add(b, uint32(J)+16))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if 9 < uint32((o-48)&255) {
		goto f
	}
	if x&524288 != 0 {
		goto g
	}
	f = 50000
h:
	c = 10
	e = d
	i = 2
	p = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i + 1
	if j < c {
		goto j
	}
	if 0 < c {
		goto k
	}
	k = 1
l:
	L = *(*int32)(unsafe.Add(b, _consts[117]))
	m.StepsLeft = a - 1
	t = m.T0[L].(func(*base.Module, int32, int32) int32)(m, e, k)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t != 0 {
		g = t
		u = k
		goto c
	}
	m.StepsLeft = a - 1
	Fn6013(m, l0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = e
b:
	U = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a - 1
	m.T0[U].(func(*base.Module, int32))(m, h)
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
e:
	m.StepsLeft = a - 1
	Fn6013(m, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	T = 0
	*(*uint8)(unsafe.Add(b, uint32(l+w))) = uint8(T)
	m.StepsLeft = a
	return l
f:
	l = d
	w = 2
	goto d
g:
	f = 10000000
	goto h
m:
	l = g
	w = j
	goto d
c:
	*(*uint8)(unsafe.Add(b, uint32(g+i))) = uint8(p)
	m.StepsLeft = a - 1
	Fn6023(m, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	S = *(*int32)(unsafe.Add(b, uint32(R)+16))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if uint32((v-48)&255) < 10 {
		c = u
		e = g
		i = j
		p = v
		goto i
	}
	goto m
j:
	g = e
	u = c
	goto c
n:
	m.StepsLeft = a - 1
	Fn6018(m, l0, 110, 8505457)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = e
	goto b
k:
	if uint32(f) <= uint32(c) {
		goto n
	}
	q = 1
	r = int32(uint32(c+q) >> (uint(q) % 32))
	if f-r < c {
		goto o
	}
	s = r + c
p:
	k = s
	goto l
o:
	s = f
	goto p
}
func Fn6111(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, i, c, o, e, f, j, g, p, u, v, w, x, y, z, d int32
	var A, B, C, D, E, F, k, h, G, q, H, I, J, K, L, N int32
	var r, l, s, n, O, P, Q int32
	_, _, _ = x, D, P
	t = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < t {
		goto a
	}
	i = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = o
	f = i
	j = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g == 32 {
		goto c
	}
	if 2 <= uint32((g-9)&255) {
		goto h
	}
	if g != 10 {
		goto c
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u + p
i:
	r = f + 1
	if r < f {
		goto j
	}
	l = r
k:
	s = 1
	n = e + s
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O != 0 {
		e = n
		f = l
		j = j + s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	m.StepsLeft = b - 1
	P = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	i = l
	goto e
a:
	m.StepsLeft = b
	return
c:
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N + 1
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	if f < 5 {
		d = c
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if v&64 != 0 {
		d = c
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < w-j {
		d = c
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = z
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if A&64 != 0 {
		k = d
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 249 < B-C {
		k = d
		goto f
	}
	m.StepsLeft = b - 1
	D = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = F
f:
	h = *(*int32)(unsafe.Add(a, uint32(k)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if G != 60 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if q != 33 {
		goto m
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if I != 45 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if J != 45 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6083(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if L < 2 {
		i = 0
		goto e
	}
	goto a
h:
	if g != 13 {
		goto l
	}
	goto c
b:
	m.StepsLeft = b
	return
m:
	if q != 63 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6084(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto n
j:
	l = 2147483647
	goto k
}
func Fn6191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, d, i, u, v, w, x, j, y, z, n, A, B, C, D int32
	var E, l, F, o, c, f, G, H, I, k, J, K, g, L, p, q int32
	var r, s, N, O, P, e int32
	_, _ = B, D
	h = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b - 1
	i = Fn5277(m, 3034, h, d+8, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i == 0 {
		e = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn5313(m, i, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn5268(m, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 0 {
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn5267(m, i)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	e = P
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	B = Fn5267(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = h
	goto b
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	goto h
f:
	F = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l+F)+16)) = uint8(o)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c == o {
		e = h
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(G) <= uint32(f) {
		goto i
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	k = Fn4983(m, c, 1, f, 24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = K & -513
	e = k
	goto b
i:
	e = c
	goto b
d:
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(f) < uint32(p) {
		goto j
	}
	q = p
k:
	r = q + 1
	if r != 0 {
		goto l
	}
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 != 0 {
		e = g
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O - 1
	e = g
	goto b
j:
	q = f
	goto k
l:
	s = 16
	base.MemoryCopy(m, g+s, c+s, r)
	goto m
}
func Fn6209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var g, a, c, r, s, t, u, v, h, i, j, w, x, k, y, l int32
	var z, n, A, o, B, p, d, C, f, q, D int32
	g = 0
	a = l0
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if c != 112 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	a = s + (a + t<<8)
	goto a
b:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[124]))))
	f = d + C
	if base.B2i32(l1 == 0)|base.B2i32(55 < uint32((c-29)&255)) != 0 {
		a = f
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f-1))))
	if uint32(q) < 192 {
		a = f
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(q&63)+uint32(_consts[125]))))
	a = f + D
	goto a
f:
	o = 2
	B = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if uint32((B-15)&255) < uint32(o) {
		goto g
	}
	p = 0
h:
	d = a + p
	goto b
i:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	d = a + A
	goto b
j:
	if int32(1)<<(uint(h)%32)&3647 != 0 {
		goto f
	}
	l = 2
	z = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if uint32((z-15)&255) < uint32(l) {
		goto k
	}
	n = 0
l:
	d = a + n
	goto b
m:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[124]))))
	a = a + y
	goto a
c:
	m.StepsLeft = e
	return k
d:
	k = a
	goto c
n:
	h = c - 85
	if uint32(h) <= 12 {
		goto j
	}
	i = c - 137
	if 25 < uint32(i) {
		d = a
		goto b
	}
	j = int32(1) << (uint(i) % 32)
	if j&44695552 != 0 {
		goto i
	}
	if j&99 == 0 {
		d = a
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(a)+4)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if w|x<<8 != l2 {
		goto m
	}
	goto d
o:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(a)+6)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a)+5)))
	a = u + (a + v<<8)
	goto a
e:
	if c == 119 {
		goto o
	}
	if c == 0 {
		k = g
		goto c
	}
	if 1 < uint32((c-125)&255) {
		goto n
	}
	if l2 < g {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[124]))))
	a = a + r
	goto a
k:
	n = l
	goto l
g:
	p = o
	goto h
}
func Fn6233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, aD, y, L, aE, c, E, aF, aG, aH, aI, aJ, aK, aL, N int32
	var aM, aN, aO, aP, F, k, aQ, z, O, aR, l, G, aS, P, aT, aU int32
	var Q, R, aV, aW, aX, aY, aZ, a0, a1, S, a2, a3, a4, a5, T, a6 int32
	var a7, U, a8, d, V, a9, ba, W, X, v, n, bb, A, Y, bc, o int32
	var H, bd, Z, be, bf, aa, ab, bg, bh, bi, bj, bk, bl, bm, ac, bn int32
	var bo, bp, bq, ad, br, bs, ae, bt, e, w, p, bu, B, af, bv, q int32
	var I, bw, ag, bx, by, ah, ai, bz, bA, bB, bC, bD, bE, bF, aj, bG int32
	var bH, bI, bJ, ak, bK, bL, al, bM, f, bN, bO, bP, r, bQ, C, am int32
	var bR, s, J, bS, an, bT, bU, ao, ap, bV, bW, bX, bY, bZ, b0, b1 int32
	var aq, b2, b3, b4, b5, ar, b6, b7, as, b8, g, t, b9, D, at, ca int32
	var u, K, cb, au, cc, cd, av, aw, ce, cf, cg, ch, ci, cj, ck, ax int32
	var cl, cm, cn, co, ay, cp, cq, az, cr, h, aA, cs, ct, cu, cv, aB int32
	var cw, cx, aC, cy, i int32
	j = 0
	x = l3 + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = l0
	L = aD
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[124]))))
	c = y + aE
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch E - 118 {
	case 0, 27, 28, 29, 30, 31, 32:
		goto p
	case 1:
		goto q
	case 2, 3, 4, 5, 6, 7, 8, 9, 13, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 33, 34, 35, 37, 39, 41, 43, 45, 46, 47, 48, 50:
		goto n
	case 10, 11, 12, 14:
		goto n
	case 21, 26:
		goto r
	case 36, 38, 40, 42, 44:
		goto s
	case 49:
		goto t
	case 51, 52:
		goto n
	default:
	}
	if !(2 <= uint32(E-4)) {
	}
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch F - 127 {
	case 0, 4:
		goto u
	case 1, 2, 3, 5, 7:
		i = j
		goto a
	case 6:
		goto v
	case 8, 9, 13, 14:
		goto w
	case 10, 11, 15, 16:
		goto x
	case 12, 17:
		goto y
	default:
	}
	if uint32(F) <= 27 {
		goto z
	}
A:
	aA = F - 85
	if base.B2i32(9 < uint32(aA))|base.B2i32(int32(1)<<(uint(aA)%32)&515 == 0) != 0 {
		i = j
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.B2i32(cs != 13)|base.B2i32(0 < l3) != 0 {
		i = j
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if ct&l1 != 0 {
		i = j
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if cu|l4 != 0 {
		i = j
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if cv&128 != 0 {
		i = j
		goto a
	}
g:
	aB = 120
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	aC = cw + (y + cx<<8)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if cy == aB {
		y = aC
		L = aB
		goto o
	}
	i = 1
a:
	m.StepsLeft = b
	return i
z:
	if int32(1)<<(uint(F)%32)&134217734 != 0 {
		goto g
	}
	goto A
v:
	t = 0
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	D = c
	at = b9
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[124]))))
	m.StepsLeft = b - 1
	u = Fn6241(m, D+ca, 0)
	a = m.M
	b = m.StepsLeft
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch K - 127 {
	case 0, 4:
		goto C
	case 1, 2, 3, 5, 7:
		h = t
		goto b
	case 6:
		goto D
	case 8, 9, 13, 14:
		goto E
	case 10, 11, 15, 16:
		goto F
	case 12, 17:
		goto G
	default:
	}
	if uint32(K) <= 27 {
		goto H
	}
I:
	ax = K - 85
	if base.B2i32(9 < uint32(ax))|base.B2i32(int32(1)<<(uint(ax)%32)&515 == 0) != 0 {
		h = t
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if base.B2i32(cl != 13)|base.B2i32(0 < x) != 0 {
		h = t
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if cm&l1 != 0 {
		h = t
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if cn|l4 != 0 {
		h = t
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if co&128 != 0 {
		h = t
		goto b
	}
h:
	ay = 120
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	az = cp + (D + cq<<8)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cr == ay {
		D = az
		at = ay
		goto B
	}
	h = 1
b:
	if h == 0 {
		i = j
		goto a
	}
	goto g
y:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bN+(c+bO<<8)))))
	if bP != 120 {
		i = j
		goto a
	}
	r = 0
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	C = c
	am = bQ
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[124]))))
	m.StepsLeft = b - 1
	s = Fn6241(m, C+bR, 0)
	a = m.M
	b = m.StepsLeft
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch J - 127 {
	case 0, 4:
		goto K
	case 1, 2, 3, 5, 7:
		g = r
		goto c
	case 6:
		goto L
	case 8, 9, 13, 14:
		goto M
	case 10, 11, 15, 16:
		goto N
	case 12, 17:
		goto O
	default:
	}
	if uint32(J) <= 27 {
		goto P
	}
Q:
	aq = J - 85
	if base.B2i32(9 < uint32(aq))|base.B2i32(int32(1)<<(uint(aq)%32)&515 == 0) != 0 {
		g = r
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if base.B2i32(b2 != 13)|base.B2i32(0 < l3) != 0 {
		g = r
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if b3&l1 != 0 {
		g = r
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if b4|l4 != 0 {
		g = r
		goto c
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if b5&128 != 0 {
		g = r
		goto c
	}
i:
	ar = 120
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	as = b6 + (C + b7<<8)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if b8 == ar {
		C = as
		am = ar
		goto J
	}
	g = 1
c:
	if g != 0 {
		goto g
	}
	i = j
	goto a
u:
	w = 1
	p = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = c
	af = bu
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[124]))))
	m.StepsLeft = b - 1
	q = Fn6241(m, B+bv, 0)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch I - 127 {
	case 0, 4:
		goto S
	case 1, 2, 3, 5, 7:
		f = p
		goto d
	case 6:
		goto T
	case 8, 9, 13, 14:
		goto U
	case 10, 11, 15, 16:
		goto V
	case 12, 17:
		goto W
	default:
	}
	if uint32(I) <= 27 {
		goto X
	}
Y:
	aj = I - 85
	if base.B2i32(9 < uint32(aj))|base.B2i32(int32(1)<<(uint(aj)%32)&515 == 0) != 0 {
		f = p
		goto d
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if base.B2i32(bG != 13)|base.B2i32(0 < l3) != 0 {
		f = p
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if bH&l1 != 0 {
		f = p
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if bI|w != 0 {
		f = p
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if bJ&128 != 0 {
		f = p
		goto d
	}
j:
	ak = 120
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	al = bK + (B + bL<<8)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bM == ak {
		B = al
		af = ak
		goto R
	}
	f = 1
d:
	if f != 0 {
		goto g
	}
	i = j
	goto a
x:
	V = 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	W = a9 | ba<<8
	if 32 <= uint32(W) {
		goto Z
	}
	X = V << (uint(W) % 32)
aa:
	v = X | l1
	n = 0
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = c
	Y = bb
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[124]))))
	m.StepsLeft = b - 1
	o = Fn6241(m, A+bc, 0)
	a = m.M
	b = m.StepsLeft
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch H - 127 {
	case 0, 4:
		goto ac
	case 1, 2, 3, 5, 7:
		e = n
		goto e
	case 6:
		goto ad
	case 8, 9, 13, 14:
		goto ae
	case 10, 11, 15, 16:
		goto af
	case 12, 17:
		goto ag
	default:
	}
	if uint32(H) <= 27 {
		goto ah
	}
ai:
	ac = H - 85
	if base.B2i32(9 < uint32(ac))|base.B2i32(int32(1)<<(uint(ac)%32)&515 == 0) != 0 {
		e = n
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if base.B2i32(bn != 13)|base.B2i32(0 < l3) != 0 {
		e = n
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if bo&v != 0 {
		e = n
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if bp|l4 != 0 {
		e = n
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if bq&128 != 0 {
		e = n
		goto e
	}
k:
	ad = 120
	br = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	ae = br + (A + bs<<8)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if bt == ad {
		A = ae
		Y = ad
		goto ab
	}
	e = 1
e:
	if e != 0 {
		goto g
	}
	i = j
	goto a
w:
	k = 0
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	z = c
	O = aQ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[124]))))
	m.StepsLeft = b - 1
	l = Fn6241(m, z+aR, 0)
	a = m.M
	b = m.StepsLeft
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch G - 127 {
	case 0, 4:
		goto ak
	case 1, 2, 3, 5, 7:
		d = k
		goto f
	case 6:
		goto al
	case 8, 9, 13, 14:
		goto am
	case 10, 11, 15, 16:
		goto an
	case 12, 17:
		goto ao
	default:
	}
	if uint32(G) <= 27 {
		goto ap
	}
aq:
	S = G - 85
	if base.B2i32(9 < uint32(S))|base.B2i32(int32(1)<<(uint(S)%32)&515 == 0) != 0 {
		d = k
		goto f
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if base.B2i32(a2 != 13)|base.B2i32(0 < l3) != 0 {
		d = k
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if a3&l1 != 0 {
		d = k
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if a4|l4 != 0 {
		d = k
		goto f
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+105)))
	if a5&128 != 0 {
		d = k
		goto f
	}
l:
	T = 120
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	U = a6 + (z + a7<<8)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if a8 == T {
		z = U
		O = T
		goto aj
	}
	d = 1
f:
	if d != 0 {
		goto g
	}
	i = j
	goto a
p:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[124]))))
	c = c + aP
	goto m
s:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[124]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	c = aN + (c + aO)
	goto m
r:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if aJ != 149 {
		goto n
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	N = aK + (c + aL<<8)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aM != 121 {
		goto n
	}
	c = N + 3
	goto m
t:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	c = aH + (c + aI<<8) + 4
	goto m
q:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	c = aF + (c + aG<<8)
	goto m
ap:
	if int32(1)<<(uint(G)%32)&134217734 != 0 {
		goto l
	}
	goto aq
al:
	m.StepsLeft = b - 1
	a1 = Fn6233(m, l, l1, l2, l3+1, l4)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		d = k
		goto f
	}
	goto l
ao:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aX+(l+aY<<8)))))
	if aZ != 120 {
		d = k
		goto f
	}
	m.StepsLeft = b - 1
	a0 = Fn6233(m, l, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto l
	}
	d = k
	goto f
ak:
	m.StepsLeft = b - 1
	aW = Fn6233(m, l, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		goto l
	}
	d = k
	goto f
an:
	P = 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	Q = aT | aU<<8
	if 32 <= uint32(Q) {
		goto ar
	}
	R = P << (uint(Q) % 32)
as:
	m.StepsLeft = b - 1
	aV = Fn6233(m, l, R|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto l
	}
	d = k
	goto f
am:
	m.StepsLeft = b - 1
	aS = Fn6233(m, l, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto l
	}
	d = k
	goto f
ar:
	R = P
	goto as
Z:
	X = V
	goto aa
ah:
	if int32(1)<<(uint(H)%32)&134217734 != 0 {
		goto k
	}
	goto ai
ad:
	m.StepsLeft = b - 1
	bm = Fn6233(m, o, v, l2, l3+1, l4)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		e = n
		goto e
	}
	goto k
ag:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bi+(o+bj<<8)))))
	if bk != 120 {
		e = n
		goto e
	}
	m.StepsLeft = b - 1
	bl = Fn6233(m, o, v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto k
	}
	e = n
	goto e
ac:
	m.StepsLeft = b - 1
	bh = Fn6233(m, o, v, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto k
	}
	e = n
	goto e
af:
	Z = 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	aa = be | bf<<8
	if 32 <= uint32(aa) {
		goto at
	}
	ab = Z << (uint(aa) % 32)
au:
	m.StepsLeft = b - 1
	bg = Fn6233(m, o, ab|v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto k
	}
	e = n
	goto e
ae:
	m.StepsLeft = b - 1
	bd = Fn6233(m, o, v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		goto k
	}
	e = n
	goto e
at:
	ab = Z
	goto au
X:
	if int32(1)<<(uint(I)%32)&134217734 != 0 {
		goto j
	}
	goto Y
T:
	m.StepsLeft = b - 1
	bF = Fn6233(m, q, l1, l2, l3+w, w)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		f = p
		goto d
	}
	goto j
W:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bB+(q+bC<<8)))))
	if bD != 120 {
		f = p
		goto d
	}
	m.StepsLeft = b - 1
	bE = Fn6233(m, q, l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto j
	}
	f = p
	goto d
S:
	m.StepsLeft = b - 1
	bA = Fn6233(m, q, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto j
	}
	f = p
	goto d
V:
	ag = 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	ah = bx | by<<8
	if 32 <= uint32(ah) {
		goto av
	}
	ai = ag << (uint(ah) % 32)
aw:
	m.StepsLeft = b - 1
	bz = Fn6233(m, q, ai|l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto j
	}
	f = p
	goto d
U:
	m.StepsLeft = b - 1
	bw = Fn6233(m, q, l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		goto j
	}
	f = p
	goto d
av:
	ai = ag
	goto aw
P:
	if int32(1)<<(uint(J)%32)&134217734 != 0 {
		goto i
	}
	goto Q
L:
	m.StepsLeft = b - 1
	b1 = Fn6233(m, s, l1, l2, l3+1, l4)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		g = r
		goto c
	}
	goto i
O:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bX+(s+bY<<8)))))
	if bZ != 120 {
		g = r
		goto c
	}
	m.StepsLeft = b - 1
	b0 = Fn6233(m, s, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto i
	}
	g = r
	goto c
K:
	m.StepsLeft = b - 1
	bW = Fn6233(m, s, l1, l2, l3, 1)
	a = m.M
	b = m.StepsLeft
	if bW != 0 {
		goto i
	}
	g = r
	goto c
N:
	an = 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	ao = bT | bU<<8
	if 32 <= uint32(ao) {
		goto ax
	}
	ap = an << (uint(ao) % 32)
ay:
	m.StepsLeft = b - 1
	bV = Fn6233(m, s, ap|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto i
	}
	g = r
	goto c
M:
	m.StepsLeft = b - 1
	bS = Fn6233(m, s, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bS != 0 {
		goto i
	}
	g = r
	goto c
ax:
	ap = an
	goto ay
H:
	if int32(1)<<(uint(K)%32)&134217734 != 0 {
		goto h
	}
	goto I
D:
	m.StepsLeft = b - 1
	ck = Fn6233(m, u, l1, l2, l3+2, l4)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		h = t
		goto b
	}
	goto h
G:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(cg+(u+ch<<8)))))
	if ci != 120 {
		h = t
		goto b
	}
	m.StepsLeft = b - 1
	cj = Fn6233(m, u, l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto h
	}
	h = t
	goto b
C:
	m.StepsLeft = b - 1
	cf = Fn6233(m, u, l1, l2, x, 1)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		goto h
	}
	h = t
	goto b
F:
	au = 1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	av = cc | cd<<8
	if 32 <= uint32(av) {
		goto az
	}
	aw = au << (uint(av) % 32)
aA:
	m.StepsLeft = b - 1
	ce = Fn6233(m, u, aw|l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		goto h
	}
	h = t
	goto b
E:
	m.StepsLeft = b - 1
	cb = Fn6233(m, u, l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if cb != 0 {
		goto h
	}
	h = t
	goto b
az:
	aw = au
	goto aA
}
func Fn6272(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, e, y, l, z, A, B, r, C, f, s, D, E, g, n int32
	var h, F, o, G, H, I, t, J, u, K, L, i, p, d, N, O int32
	var j, P, Q, k, v, w, R, q, S int32
	x = m.G0
	b = x - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 6 {
		g = l1
		n = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if l&65280 != 0 {
		goto f
	}
	r = l
g:
	if r&255 == 6 {
		goto h
	}
	f = b + 16
	m.StepsLeft = c - 1
	s = Fn702(m, f, 1)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if s != 0 {
		g = f
		n = s
		goto b
	}
	m.StepsLeft = c - 1
	Fn677(m, 1, 4, f)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	v = f
	w = l2
i:
	m.StepsLeft = c - 1
	Fn4647(m, v)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = w
j:
	if q == b {
		goto k
	}
d:
	m.G0 = b + 32
	m.StepsLeft = c
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if F == 6 {
		i = l2
		p = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	if o&65280 != 0 {
		goto l
	}
	t = o
m:
	if t&255 == 6 {
		goto n
	}
	m.StepsLeft = c - 1
	u = Fn702(m, b, 2)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u != 0 {
		i = b
		p = u
		goto c
	}
	m.StepsLeft = c - 1
	Fn677(m, 2, 4, b)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = b
e:
	if g != b+16 {
		q = k
		goto j
	}
	v = g
	w = k
	goto i
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	r = B
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = b + 16
	n = C
	goto b
a:
	m.StepsLeft = c
	return
c:
	m.StepsLeft = c - 1
	d = Fn6257(m, n)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O + 1
	j = 0
	m.StepsLeft = c - 1
	Fn6263(m, d, p, l0, j, j, j, j)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q - 1
	k = i
	goto e
l:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	t = I
	goto m
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	i = b
	p = J
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	k = i
	goto e
k:
	m.StepsLeft = c - 1
	Fn4647(m, q)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6287(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, E, c, f, F, g, G, H, k, l, I, n, h, J, K, o int32
	var p, L, q, i, N, O, r, P, Q, j, R, S, s, T, U, t int32
	var u, d, V, W, X, Y, Z, aa, v, w, x, y, z, A, B, C int32
	var D, ab int32
	e = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto e
	}
	g = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto f
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn689(m, g, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l == 0 {
		v = g
		w = k
		goto c
	}
	n = l
g:
	h = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 6 {
		goto h
	}
	o = 2
	m.StepsLeft = b - 1
	p = Fn689(m, h, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if p == 0 {
		v = h
		w = o
		goto c
	}
	q = p
i:
	if f == 2 {
		goto b
	}
	i = l0 + 80
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if N == 4 {
		goto j
	}
	r = 3
	m.StepsLeft = b - 1
	P = Fn696(m, i, c+12, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		t = i
		u = r
		goto k
	}
l:
	if f != 4 {
		goto b
	}
	j = l0 + 96
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if R == 4 {
		goto m
	}
	s = 4
	m.StepsLeft = b - 1
	T = Fn696(m, j, c+8, s)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	t = j
	u = s
k:
	x = t
	y = u
	z = 0
n:
	A = z
	B = x
	C = y
	D = 9
o:
	m.StepsLeft = b - 1
	Fn672(m, D, C, 0, A, B)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		A = 0
		B = e
		C = e
		D = 1
		goto o
	}
a:
	m.StepsLeft = b
	return
c:
	x = v
	y = w
	z = 4
	goto n
f:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	n = H
	goto g
h:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	q = K
	goto i
b:
	m.StepsLeft = b - 1
	d = Fn6257(m, n)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn6288(m, d, q, l1, X, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa - 1
	goto d
j:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn6559(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, i, t, u, E, g, v, F, G, H, j, I, d, o, p, J int32
	var k, w, h, K, q, r, x, y, e, l, L, N, z, f, O, n int32
	var P, A int32
	var c, B, s, C float64
	D = m.G0
	i = D - 16
	m.G0 = i
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if t == 10 {
		goto g
	}
	g = l1
	v = t
h:
	switch v&255 - 4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
c:
	m.G0 = i + 16
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	A = P
	goto d
k:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < o {
		n = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o <= 47 {
		goto m
	}
n:
	k = d + 16
	w = i + 12
	h = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	q = base.B2i32(K == 45)
	r = int32(*(*int8)(unsafe.Add(a, uint32(k+q))))
	if base.B2i32(r == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		f = h
		goto a
	}
	x = p - q
	y = 10
	if base.B2i32(y < x)|base.B2i32(x == y)&base.B2i32(51 <= r) != 0 {
		f = h
		goto a
	}
	e = r - 48
	l = q + 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	if p == l {
		goto p
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	z = (N - 48) & 255
	if 9 < uint32(z) {
		f = h
		goto a
	}
	e = e*10 + z
	l = l + 1
	goto o
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	c = *(*float64)(unsafe.Add(a, uint32(g)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto q
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto r
	}
	j = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(j)) == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	goto c
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	g = u + 8
	v = E
	goto h
q:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		j = 0
		goto e
	}
f:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	B = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), B)), c)
	if base.F64_lt(s, float64(0)) != 0 {
		goto u
	}
	C = s
v:
	j = base.I32_trunc_sat_f64_u(C)
	goto e
u:
	C = base.F64_add(base.F64_ceil(s), B)
	goto v
s:
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto f
	}
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	A = n
	goto d
m:
	if o != 45 {
		n = d
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((J-58)&255) < 246 {
		n = d
		goto b
	}
	goto n
w:
	if f != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	n = O
	goto b
a:
	goto w
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L == 45 {
		goto x
	}
	if e < 0 {
		f = h
		goto a
	}
y:
	f = 1
	goto a
x:
	if e-1 < 0 {
		f = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0 - e
	goto y
}
func Fn6770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, f, p, q, r, g, s, t, u, h, v, w int32
	var d, x, y, z, A, B, i, C, D, E, j, F, G, e, H, I int32
	var J, K, L int32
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
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if k != 1 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn6730(m, l, n, 14)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = p | 4
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if q&16 == 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if s&1 != 0 {
		goto h
	}
	h = g
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto j
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z
b:
	m.StepsLeft = b
	return l2
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, K, l1, 41)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3437
	m.StepsLeft = b
	return l1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if A&16 == 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if C&1 != 0 {
		goto n
	}
	j = i
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto p
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = J
	m.StepsLeft = b
	return l1 + 1
d:
	m.StepsLeft = b
	return l1 + 1
c:
	if c == 62 {
		goto k
	}
	if c != 32 {
		goto e
	}
	goto d
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = u
	goto i
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
l:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = E
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
}
func Fn6837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, h, l, n, i, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, d, D, E, F, G, H, f, I, J, K, j, L int32
	var N, g, O, P, k, Q, R, S, T, U, c int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch e - 60 {
	case 0:
		goto f
	case 1:
		goto d
	case 2:
		goto g
	default:
	}
	if e == 0 {
		goto h
	}
	if e != 45 {
		goto d
	}
	h = 1
	m.StepsLeft = b - 1
	l = Fn6743(m, l0, l1, h)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto i
	}
	i = l1 + h
j:
	m.StepsLeft = b
	return i
c:
	m.StepsLeft = b
	return l1 + 1
b:
	m.StepsLeft = b
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3503
	c = l1
	goto b
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if s == 1 {
		goto k
	}
	m.StepsLeft = b - 1
	R = Fn6743(m, l0, 10324544, 3)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		c = l2
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, T, l1, 45)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3503
	goto c
g:
	m.StepsLeft = b - 1
	q = Fn6743(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3490
	goto c
f:
	m.StepsLeft = b - 1
	o = Fn6743(m, l0, l1, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3505
	goto c
a:
	m.StepsLeft = b
	return 0
i:
	i = l2
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn6730(m, t, u, 15)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = 2
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = C
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if D == E {
		k = d
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if F&16 == 0 {
		goto l
	}
	f = d
m:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if I&1 != 0 {
		goto n
	}
	j = f
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	g = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	if g != 0 {
		k = g
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if P != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
e:
	base.MemoryFill(m, k, int32(0), int32(48))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Q
	m.StepsLeft = b
	return l2
l:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = K
	goto o
}
func Fn7076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var Y, f, d, e, v, p, Z, w, aa, ab, k, x, l, ac, y, ad int32
	var ae, af, ag, z, A, B, C, q, D, g, E, F, G, H, n, r int32
	var s, t, I, h, J, K, L, N, u, O, P, Q, b, o, R, ah int32
	var ai, aj, ak, S, T, U, i, V, al, j, W, am, an, ao, ap, X int32
	Y = m.G0
	f = Y - 16
	m.G0 = f
	*(*int32)(unsafe.Add(c, uint32(f)+12)) = l2
	d = l2
	e = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l3) <= uint32(d) {
		j = e
		goto e
	}
	v = int32(*(*int8)(unsafe.Add(c, uint32(d))))
	if 0 <= v {
		goto n
	}
	B = f + 12
	C = 1
	q = *(*int32)(unsafe.Add(c, uint32(B)))
	D = q + C
	g = int32(*(*uint8)(unsafe.Add(c, uint32(q))))
	if uint32(g) <= 223 {
		goto o
	}
	if uint32(g) <= 239 {
		goto p
	}
	if 244 < uint32(g) {
		goto i
	}
	if g == 244 {
		goto q
	}
	G = 191
r:
	if g == 240 {
		goto s
	}
	H = 128
t:
	n = 3
	r = G
	s = H
	t = 7
j:
	I = t & g
	h = D
	J = n
	K = r
	L = s
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 2097151
	if uint32(l3) <= uint32(h) {
		b = N
		o = h
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if base.B2i32(uint32(u) < uint32(L))|base.B2i32(uint32(K) < uint32(u)) != 0 {
		b = N
		o = h
		goto h
	}
	O = u&63 | I<<6
	P = 1
	Q = J - P
	if Q != 0 {
		I = O
		h = h + P
		J = Q
		K = 191
		L = 128
		goto u
	}
	b = O
	o = q + n + 1
h:
	*(*int32)(unsafe.Add(c, uint32(B))) = o
	if b == 2097151 {
		goto v
	}
	if uint32(b) <= 8256 {
		goto w
	}
	if uint32(b) < 8304 {
		goto a
	}
	if uint32(b) <= 55295 {
		goto x
	}
	if uint32(b) < 63744 {
		goto a
	}
	if uint32(b) <= 65533 {
		goto y
	}
	if uint32(b-65536) < 1048576 {
		goto f
	}
a:
	i = 0
g:
	V = i
z:
	if V == 0 {
		j = e
		goto e
	}
	al = *(*int32)(unsafe.Add(c, uint32(f)+12))
	d = al
	goto d
k:
	m.G0 = f + 16
	m.StepsLeft = a
	return X
c:
	X = 0
	goto k
A:
	W = d - j
	if 0 < W {
		goto B
	}
l:
	m.StepsLeft = a - 1
	ao = Fn7068(m, l0, l1, d)
	c = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	X = ao
	goto k
e:
	goto A
n:
	p = v & 255
	Z = int32(*(*uint8)(unsafe.Add(c, uint32(p)+uint32(_consts[126]))))
	if Z == 0 {
		goto C
	}
	z = e
D:
	A = d + 1
	*(*int32)(unsafe.Add(c, uint32(f)+12)) = A
	d = A
	e = z
	goto d
C:
	if p != 0 {
		goto E
	}
	y = d - e
	if 0 < y {
		goto F
	}
G:
	m.StepsLeft = a - 1
	af = Fn7066(m, l0, 8388622, 3)
	c = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		goto c
	}
	z = d + 1
	goto D
E:
	if p != 92 {
		j = e
		goto e
	}
	w = d - e
	if 0 < w {
		goto H
	}
I:
	k = d + 1
	*(*int32)(unsafe.Add(c, uint32(f)+12)) = k
	if uint32(l3) <= uint32(k) {
		goto m
	}
	x = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if base.B2i32(13 < uint32(x))|base.B2i32(int32(1)<<(uint(x)%32)&13312 == 0) != 0 {
		goto m
	}
	j = d
	goto e
H:
	m.StepsLeft = a - 1
	aa = Fn7066(m, l0, e, w)
	c = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa != 0 {
		goto c
	}
	goto I
b:
	m.StepsLeft = a
	return 0
m:
	m.StepsLeft = a - 1
	l = Fn7073(m, l0, k, l3)
	c = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(f)+12)) = l
	if l != 0 {
		d = l
		e = l
		goto d
	}
	goto c
F:
	m.StepsLeft = a - 1
	ad = Fn7066(m, l0, e, y)
	c = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad != 0 {
		goto c
	}
	goto G
i:
	b = 2097151
	o = D
	goto h
o:
	if uint32(g) < 194 {
		goto i
	}
	n = C
	r = 191
	s = 128
	t = 31
	goto j
p:
	if g == 237 {
		goto J
	}
	E = 191
K:
	if g == 224 {
		goto L
	}
	F = 128
M:
	n = 2
	r = E
	s = F
	t = 15
	goto j
J:
	E = 159
	goto K
L:
	F = 160
	goto M
q:
	G = 143
	goto r
s:
	H = 144
	goto t
v:
	R = d - e
	if 0 < R {
		goto N
	}
O:
	m.StepsLeft = a - 1
	aj = Fn7066(m, l0, 8388622, 3)
	c = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(c, uint32(f)+12))
	if aj == 0 {
		d = S
		e = S
		goto d
	}
	goto c
N:
	m.StepsLeft = a - 1
	ah = Fn7066(m, l0, e, R)
	c = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah != 0 {
		goto c
	}
	goto O
f:
	V = 1
	goto z
w:
	if uint32(b) <= 246 {
		goto P
	}
	if b == 247 {
		goto a
	}
	if uint32(b) <= 8191 {
		goto Q
	}
	if uint32(b) < 8204 {
		goto a
	}
	if uint32(b-8255) < 4294967247 {
		goto f
	}
	goto a
P:
	T = 1
	if b == 183 {
		i = T
		goto g
	}
	if base.B2i32(b == 215)|base.B2i32(uint32(b) < 192) != 0 {
		goto a
	}
	i = T
	goto g
Q:
	if b == 894 {
		goto a
	}
	goto f
x:
	U = 1
	if uint32(b) < 8592 {
		i = U
		goto g
	}
	if base.B2i32(uint32(b) < 11264)|base.B2i32(4294967279 <= uint32(b-12289)) != 0 {
		goto a
	}
	i = U
	goto g
y:
	if uint32(b-65008) < 4294967264 {
		goto f
	}
	goto a
B:
	m.StepsLeft = a - 1
	am = Fn7066(m, l0, j, W)
	c = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am != 0 {
		goto c
	}
	goto l
	goto l
}
func Fn7153(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, o, p, q, h, j, k, r, s, t, u, v, w, x int32
	var y, g, z, l, A, B, e, f, C, n, D, E, F, G int32
	i = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -12
	m.StepsLeft = b - 1
	p = Fn709(m, o, 8461373, d+-48)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = h - 16
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	x = *(*int32)(unsafe.Add(a, uint32(c)+60))
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	g = Fn7154(m, j, u, w, x, y, d+-17)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = f + 16
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if E != 1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, g)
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
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if l == 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if A == 2 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	B = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto b
e:
	base.MemoryCopy(m, n, g, e)
	goto f
}
func Fn7191(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, y, f, l, z, n, A, g, B, C, o, p, D, q, r, s int32
	var t, E, h, u, c, v, F, G, H, w, I, d, i, J, K, L int32
	var N, O, P, Q, R, j, S, T, e, U, V, x, W int32
	_ = P
	k = 0
	y = m.G0
	f = y - 16
	m.G0 = f
	l = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != l {
		goto e
	}
	g = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto f
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn689(m, g, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p != 0 {
		h = p
		goto c
	}
	q = g
	r = 9
	s = o
	t = 4
g:
	m.StepsLeft = b - 1
	Fn672(m, r, s, 0, t, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = u - 16
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if l2 != 0 {
		goto i
	}
	T = m.G0
	e = T - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	m.StepsLeft = b - 1
	U = Fn7118(m, w, c, h, 3635, e+12)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
k:
	m.G0 = e + 16
	goto b
e:
	n = 1
	m.StepsLeft = b - 1
	Fn671(m, n, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		q = k
		r = l
		s = k
		t = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	h = C
	goto c
h:
	F = *(*int32)(unsafe.Add(a, uint32(u)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
i:
	I = m.G0
	d = I - 16
	m.G0 = d
	m.StepsLeft = b - 1
	i = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	m.StepsLeft = b - 1
	K = Fn7118(m, w, c, h, 3636, d+8)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	P = Fn718(m, l1, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(R-16)))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+42)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = 10610848
m:
	m.G0 = d + 16
	goto b
l:
	m.StepsLeft = b - 1
	Fn4565(m, i)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn7586(m, x, l1, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto k
j:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x != 0 {
		goto n
	}
	goto d
	goto d
}
func Fn7228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, H, f, g, I, w, d, x, h, y, z, k, A, B, J, C int32
	var l, n, K, o, D, i, j, p, q, r, E, L, F, s, t, u int32
	var G, N, v, O, c int32
	e = 0
	H = m.G0
	f = H - 16
	m.G0 = f
	if l0 == e {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if w != 0 {
		goto h
	}
	d = 8762000
i:
	x = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if x != 0 {
		goto j
	}
	h = 8762000
k:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if y == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if A != 0 {
		B = A
		goto b
	}
	c = e
a:
	m.G0 = f + 16
	m.StepsLeft = a
	return c
g:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(f))) = g
	m.StepsLeft = a - 1
	Fn7224(m, g, g, 115, g, 8728909, f)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		c = e
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	d = w
	goto i
c:
	K = *(*int32)(unsafe.Add(b, uint32(l0)))
	o = K
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o <= l {
		c = n
		goto a
	}
	D = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = D - 1
	j = *(*int32)(unsafe.Add(b, uint32(C+i<<2)))
	if j == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if h == p {
		goto e
	}
	if p == 0 {
		goto d
	}
	q = p
	r = h
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if E != L {
		goto p
	}
	F = 1
	if E != 0 {
		q = q + F
		r = r + F
		goto o
	}
e:
	s = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if s == d {
		goto q
	}
	if s == 0 {
		goto f
	}
	t = s
	u = d
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if G != N {
		goto s
	}
	v = 1
	if G != 0 {
		t = t + v
		u = u + v
		goto r
	}
	c = v
	goto a
b:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	C = B
	l = J
	n = 0
	goto c
t:
	if z != 0 {
		B = k
		goto b
	}
	C = k
	l = e
	n = 1
	goto c
j:
	h = x
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if k != 0 {
		goto t
	}
	c = base.B2i32(z == 0)
	goto a
u:
	c = n
	goto a
p:
	if l < i {
		D = i
		goto n
	}
	goto u
f:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	c = base.B2i32(O == 0)
	goto a
d:
	if y != 0 {
		o = i
		goto m
	}
	if j == 0 {
		goto f
	}
	goto e
q:
	c = 1
	goto a
s:
	c = 0
	goto a
}
func Fn7242(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, j, t, d, u, f, v, k, g, w, l, x, y, z, A, c int32
	var B, n, o, p, C, D, E, F, G, H, q, r, I, J, K, L int32
	var N, i, O, s int32
	var e int64
	_ = I
	h = 0
	if l0 == h {
		d = h
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		d = h
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	d = t
d:
	if d == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 8 < uint32(f) {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v == 1 {
		goto i
	}
	k = l1
j:
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if int32(1)<<(uint(f)%32)&408 == 0 {
		goto k
	}
l:
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	Fn5460(m, d, g+16, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	s = O + 1
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
e:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
i:
	k = 12714048
	goto j
k:
	if f == 1 {
		goto c
	}
	if f != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn7331(m, l0, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if x != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7646(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	A = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	c = m.T0[A].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
	q = 0
n:
	r = q
o:
	m.StepsLeft = b - 1
	I = Fn5432(m, d, r)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = b - 1
	Fn7646(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto l
m:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10465352
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	o = g + 16
	if o == n {
		goto f
	}
	m.StepsLeft = b - 1
	p = Fn5021(m, o, z)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	if p != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5395(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	goto o
f:
	E = *(*int32)(unsafe.Add(a, _consts[118]))
	if E == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[119]))
	if F == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[119]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	q = c
	goto n
}
func Fn7284(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, R, d, v, S, w, T, x, e, c, U, V, f, W, y, z int32
	var k, l, A, B, X, Y, C, g, D, h, E, Z, n, F, aa, o int32
	var p, q, r, s, ab, t, G, H, ac, ad, ae, I, J, af, ag, ah int32
	var K, L, ai, N, O, aj, P, i, ak, Q, al, u, am, an int32
	j = 0
	R = m.G0
	d = R - 32
	m.G0 = d
	v = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != v {
		goto g
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[128]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 8 {
		goto h
	}
	n = c
i:
	F = 1
	if n == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = F
	p = 3
	q = e
	r = aa + 16
	s = 0
e:
	m.StepsLeft = b - 1
	Fn672(m, p, o, r, s, q)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = t - 16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I-16)))
	if J == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(H)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = 1
	O = base.I32_rotl(ai-N, int32(31))
	if (base.B2i32(6 < uint32(O))|int32(base.Ui32(int32(14))>>(uint(O)%32)))&N != 0 {
		goto m
	}
	P = t - 12
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	if i == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Q = ak + 1
	if Q == 0 {
		u = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	u = al
f:
	m.StepsLeft = b - 1
	Fn7217(m, u, K, L)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7586(m, K, l1, G)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
g:
	w = 1
	m.StepsLeft = b - 1
	Fn671(m, w, w)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		x = 0
		o = x
		p = v
		q = j
		r = j
		s = x
		goto e
	}
a:
	m.StepsLeft = b
	return
h:
	if c == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if f == c {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if W&1 != 0 {
		goto o
	}
	C = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(g == c)
	if g == c {
		h = D
		goto d
	}
	if g != 0 {
		C = g
		goto p
	}
	h = D
d:
	E = h
q:
	if E != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[128]))
	n = Z
	goto i
o:
	y = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if y == 0 {
		goto r
	}
	z = y + 1
	k = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = z - 1
	A = 0
	B = base.B2i32(l != A)
	if l == A {
		h = B
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+288))
	Y = *(*int32)(unsafe.Add(a, uint32(X+k)))
	if Y != c {
		z = l
		k = k + 4
		goto s
	}
	h = B
	goto d
r:
	E = 0
	goto q
j:
	o = F
	p = 9
	q = e
	r = j
	s = 18
	goto e
k:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, d)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
l:
	af = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, d+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn6548(m, 3, 1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
n:
	u = 0
	goto f
}
func Fn7454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, t, u, g, v, e, w, x, y, d, h, n, z, A, o int32
	var B, C, D, i, E, F, p, G, j, H, I, f, k, J, K, L int32
	var q, r, N, O, P, Q, R, S, T, U, l int32
	var V int64
	c = l0 - 40
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 0 {
		goto h
	}
c:
	g = 12717112
	v = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[130])) = v
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = x
	h = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto d
	}
	n = d + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if A == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[130]))
	B = *(*int32)(unsafe.Add(a, _consts[131]))
	if o == B {
		goto j
	}
	i = o
k:
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(i))) = V
	F = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = F + 16
e:
	d = d + (w<<1&8 ^ 24)
	h = h - 1
	goto i
b:
	m.StepsLeft = b
	return l
h:
	m.StepsLeft = b - 1
	T = Fn4387(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = T
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+20))
	I = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f = I
	k = H * 24
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if J != 0 {
		goto o
	}
p:
	q = 24
	f = f + q
	k = k - q
	goto n
j:
	m.StepsLeft = b - 1
	Fn4643(m, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, _consts[130]))
		i = D
		goto k
	}
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn7446(m, p, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
f:
	r = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	N = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (N - r) >> 4
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if Q != 0 {
		goto g
	}
	l = 0
	goto b
o:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn7446(m, K, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
g:
	m.StepsLeft = b - 1
	R = Fn4385(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = R
	goto b
}
func Fn7533(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, N, O, P, o, p, s, Q, R, S, T, t, e, u, v int32
	var d, f, w, x, k, U, y, z, V, A, W, g, q, B, C, D int32
	var h, l, X, Y, Z, aa, ab, ac, r, E, F, G, ad, ae, H, I int32
	var J, n, af, i, j, ag, K, ah, ai, aj, ak int32
	L = m.G0
	c = L - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	O = Fn709(m, N, 8510949, c+16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = o - 16
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	if s == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(T)+40))
	if t != 0 {
		goto g
	}
	e = 8762000
h:
	u = 0
	if e == u {
		goto i
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if v == 0 {
		goto j
	}
	d = e
	f = v
	w = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = d + 1
	if 0 <= base.I32_extend8_s(f) {
		g = x
		goto d
	}
	k = -1
	U = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if -65 < U {
		h = k
		goto c
	}
	y = d + 2
	z = 224
	if f&z != z {
		g = y
		goto d
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if -65 < V {
		h = k
		goto c
	}
	A = 240
	if f&A == A {
		goto l
	}
	g = d + 3
d:
	q = w + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if B != 0 {
		d = g
		f = B
		w = q
		goto k
	}
	C = 0
	if C < q {
		goto m
	}
	D = C
n:
	h = D
c:
	l = h
e:
	X = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Y = Fn7534(m, p, X, c+32)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
g:
	e = t
	goto h
i:
	l = -1
	goto e
j:
	l = 0
	goto e
l:
	if f&248 != 240 {
		h = k
		goto c
	}
	W = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if -65 < W {
		h = k
		goto c
	}
	g = d + 4
	goto d
m:
	D = q
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(l) < uint32(r) {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	I = l - r
	if uint32(H) < uint32(I) {
		goto s
	}
	J = I
t:
	m.StepsLeft = b - 1
	n = Fn5041(m, e, r, J)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if n != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ak = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	goto b
o:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	ab = Fn7534(m, p, aa, c+36)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto q
	}
	goto p
r:
	E = *(*int32)(unsafe.Add(a, uint32(o-12)))
	if E != 0 {
		goto v
	}
w:
	G = 10786296
x:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, 1, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F != 0 {
		G = F
		goto x
	}
	goto w
s:
	J = H
	goto t
u:
	m.StepsLeft = b - 1
	i = Fn10596(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn4978(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	K = j + 16
	if i != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(i+K))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	ai = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
y:
	base.MemoryCopy(m, K, n, i)
	goto z
}
func Fn7593(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, p, q, f, r, s, g, t, u, c, v, w, x int32
	var y, e, h, z, A, B, C, D, E, F, G, H, I, J, K, j int32
	var L, N, k, O, P, i int32
	var Q, R, S int64
	_ = J
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+228))
	if o != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b - 1
	r = Fn4385(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn4533(m, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		i = g
		goto b
	}
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(u)
	m.StepsLeft = b - 1
	c = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(w)
	Q = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(c)+30)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	S = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	x = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e = y
	h = x * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	k = N - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = 0
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(P)
	i = g
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
f:
	m.StepsLeft = b - 1
	p = Fn4388(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		i = p
		goto b
	}
a:
	m.StepsLeft = b
	return 0
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if z == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+20)))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0-16, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 8 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
e:
	m.StepsLeft = b - 1
	J = Fn4537(m, g, A, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	j = 24
	e = e + j
	h = h - j
	goto g
}
func Fn7655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, r, j, c, s, k, d, e, t, l, u, v, n, w, x, y int32
	var f, o, z, p, A, B, C, D, q, h int32
	var g int64
	i = 0
	r = m.G0
	j = 256
	c = r - j
	m.G0 = c
	base.MemoryFill(m, c, i, j)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if s == i {
		goto c
	}
d:
	m.StepsLeft = b - 1
	Fn7656(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l1&128 == 0 {
		goto e
	}
f:
	if l1&64 != 0 {
		goto g
	}
h:
	if l1&16 != 0 {
		goto i
	}
j:
	if l1&32 != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	x = Fn7657(m, l0, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		h = -1
		goto b
	}
	f = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	p = Fn1654(m, o+16, z, f, f, 1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = p
	if p != 0 {
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l1&256 != 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	q = 6
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	h = f
b:
	m.G0 = c + 256
	m.StepsLeft = b
	return h
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(u)
	goto d
a:
	m.StepsLeft = b
	return 0
o:
	base.MemoryCopy(m, l, k+16, d)
	goto p
e:
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+39)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+34)) = uint8(n)
	goto f
g:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(w)
	goto h
i:
	g = 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	goto j
k:
	base.MemoryFill(m, c+127, int32(1), int32(129))
	goto l
m:
	q = 1
	goto n
}
func Fn7698(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, A, c, l, s, B, t, n, C, u, g, D, E, v, F, G int32
	var H, o, w, I, x, y, z, J, e, d, K, p, q, r, L, h int32
	var i, j, k, N int32
	f = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 516
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(l-4) <= 4294967292 {
		goto h
	}
	t = l0 + 48
	n = 9
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if C != 7 {
		goto i
	}
	u = 1
	if l == u {
		goto j
	}
	g = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch D - 4 {
	case 0:
		goto k
	default:
	case 3:
		goto l
	}
	v = 2
	m.StepsLeft = a - 1
	F = Fn696(m, g, c+12, v)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	h = g
	i = 8
	j = v
	k = n
b:
	m.StepsLeft = a - 1
	Fn672(m, k, j, 0, i, h)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = a
	return
h:
	s = 1
	m.StepsLeft = a - 1
	Fn671(m, s, 3)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		h = f
		i = 0
		j = f
		k = s
		goto b
	}
a:
	m.StepsLeft = a
	return
i:
	h = t
	i = 6
	j = 1
	k = n
	goto b
c:
	m.StepsLeft = a - 1
	Fn7697(m, t, r, p, l1, q)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
j:
	p = 516
	q = u
	r = f
	goto c
g:
	w = 1
	if l != 3 {
		e = w
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch I - 2 {
	case 0:
		goto m
	case 1:
		e = w
		goto d
	default:
	}
	x = 3
	y = l0 + 80
	m.StepsLeft = a - 1
	z = Fn693(m, y, x)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if z == 2 {
		h = y
		i = 2
		j = x
		k = n
		goto b
	}
	e = base.B2i32(z != 0)
d:
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if o != 0 {
		goto n
	}
	if base.B2i32(d == 1024)|base.B2i32(uint32(d-512) < 12)|base.B2i32(uint32(d-256) < 22) != 0 {
		p = d
		q = e
		r = f
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8604387, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto f
e:
	o = 0
	goto g
k:
	H = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = H
	goto e
l:
	E = *(*int32)(unsafe.Add(b, uint32(g)))
	o = E
	goto g
m:
	e = 0
	goto d
n:
	p = d
	q = e
	r = o
	goto c
}
func Fn7854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, i, A, j, k, B, l, C, D, n, E, F, G, o int32
	var H, p, I, J, K, f, q, r, d, s, t, e, u, L, N, O int32
	var v, g, w, h, x, P, Q, R int32
	_ = E
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = z | 1
	i = c + 3
	m.StepsLeft = b - 1
	Fn7833(m, l0, i, 13)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	k = 768
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if B&32 != 0 {
		goto b
	}
	l = base.B2i32(j&2048 == 0)
c:
	if l == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	D = Fn2088(m, C, i, 13)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = D
d:
	n = 0
	m.StepsLeft = b - 1
	E = Fn7840(m, l0, n, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	o = G << 24
	if 0 <= o {
		goto e
	}
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8560597)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
b:
	l = base.B2i32(j&k != k)
	goto c
f:
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8560597)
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	p = H << 24
	if p < 0 {
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+440)) = uint8(f)
	q = 16
	r = 8
	d = K | J<<(uint(q)%32) | I<<(uint(r)%32) | o
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = d
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+776)) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+748)) = uint8(t)
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+439)) = uint8(e)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+436)) = uint8(u)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	v = L | N<<(uint(q)%32) | O<<(uint(r)%32) | p
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = v
	if 7 <= uint32(e) {
		goto g
	}
	g = base.I32_wrap_i64(int64(base.Ui64(int64(1127008025379073)) >> (uint(base.I64_extend_i32_u(e)<<3) % 64)))
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+443)) = uint8(g)
	w = g * f
	*(*uint8)(unsafe.Add(a, uint32(l0)+442)) = uint8(w)
	h = w & 255
	if 8 <= uint32(h) {
		goto i
	}
	x = int32(uint32(h*d+7) >> 3)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = x
	m.StepsLeft = b - 1
	Fn7801(m, l0, l1, d, v, f, e, u, s, t)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return 3
g:
	g = 1
	goto h
i:
	x = int32(uint32(h)>>3) * d
	goto j
}
func Fn7863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, e, A, f, k, l, B, n, o, C, p, D, E, q, r int32
	var F, s, g, G, H, I, d, t, h, u, J, v, K, i, L, w int32
	var x, N, O, P, y, Q, R, S, j int32
	_ = Q
	z = m.G0
	c = z - 528
	m.G0 = c
	if l2&1|base.B2i32(513 < uint32(l2)) != 0 {
		goto c
	}
	e = int32(uint32(l2) >> 1)
	A = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+424)))
	if e != A {
		goto c
	}
	if e != 0 {
		goto f
	}
g:
	g = 0
	m.StepsLeft = a - 1
	G = Fn7840(m, l0, g, g)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		j = g
		goto d
	}
	I = m.G0
	d = I - 512
	m.G0 = d
	t = c + 16
	h = 0
	if base.B2i32(t == h)|(base.B2i32(l0 == h)|base.B2i32(l1 == h)) != 0 {
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+20)))
	if uint32((u-257)&65535) <= 65279 {
		goto h
	}
	v = u << 1 & 65534
	if v != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn7890(m, l0, l1, 8, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn7784(m, l0, 512)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+172)) = i
	if i != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8609813)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = d + 512
	j = 3
d:
	m.G0 = c + 528
	m.StepsLeft = a
	return j
c:
	y = 0
	m.StepsLeft = a - 1
	Q = Fn7840(m, l0, l2, y)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8575918)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = y
	goto d
f:
	f = c + 16
	k = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = c + 14
	m.StepsLeft = a - 1
	Fn7833(m, l0, l, 2)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	o = 768
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if C&32 != 0 {
		goto m
	}
	p = base.B2i32(n&2048 == 0)
n:
	if p == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	m.StepsLeft = a - 1
	E = Fn2088(m, D, l, 2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = E
o:
	q = int32(*(*uint16)(unsafe.Add(b, uint32(c)+14)))
	r = 8
	F = q<<(uint(r)%32) | int32(uint32(q)>>(uint(r)%32))
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(F)
	s = k - 1
	if s != 0 {
		f = f + 2
		k = s
		goto l
	}
	goto g
a:
	m.StepsLeft = a
	return 0
m:
	p = base.B2i32(n&o != o)
	goto n
h:
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8589851)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	base.MemoryCopy(m, d, t, v)
	goto j
k:
	w = int32(*(*uint16)(unsafe.Add(b, uint32(l1)+20)))
	if w == 0 {
		goto e
	}
	x = w << 1
	if x == 0 {
		goto e
	}
	base.MemoryCopy(m, i, d, x)
e:
	N = *(*int32)(unsafe.Add(b, uint32(l1)+200))
	*(*int32)(unsafe.Add(b, uint32(l1)+200)) = N | 8
	O = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = O | 64
	goto b
}
func Fn7876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, v, c, k, w, x, l, n, y, z, A, e, B, i, C, D int32
	var g, E, d, F, o, p, G, q, H, I, h, J, K, r, s, t int32
	var L, N, O, P, u, Q, R, S, f int32
	_, _, _ = w, y, Q
	j = 0
	v = m.G0
	c = v - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+788))
	switch k {
	case 0:
		goto c
	case 1:
		goto f
	default:
	}
	l = 1
	n = k - l
	*(*int32)(unsafe.Add(b, uint32(l0)+788)) = n
	if n != l {
		goto c
	}
	m.StepsLeft = a - 1
	y = Fn7840(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8559890)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = j
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return f
c:
	e = l2 + 1
	B = *(*int32)(unsafe.Add(b, uint32(l0)+792))
	if uint32(B) < uint32(e) {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+820))
	if i != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	g = Fn7782(m, l0, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+824)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+820)) = g
	d = g
k:
	m.StepsLeft = a - 1
	Fn7833(m, l0, d, l2)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	p = 768
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if G&32 != 0 {
		goto l
	}
	q = base.B2i32(o&2048 == 0)
m:
	if q == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	m.StepsLeft = a - 1
	I = Fn2088(m, H, d, l2)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = I
e:
	h = 0
	m.StepsLeft = a - 1
	J = Fn7840(m, l0, h, h)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		f = h
		goto b
	}
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(l2+d))) = uint8(r)
	m.StepsLeft = a - 1
	s = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = r
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = -1
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = 0
	t = d + s + base.B2i32(l2 != s)
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = t
	m.StepsLeft = a - 1
	L = Fn10596(m, t)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = L
	m.StepsLeft = a - 1
	N = Fn7804(m, l0, l1, c+4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8393314)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = h
	goto b
f:
	m.StepsLeft = a - 1
	w = Fn7840(m, l0, l2, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		f = j
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	u = 0
	m.StepsLeft = a - 1
	Q = Fn7840(m, l0, l2, u)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7795(m, l0, 8393314)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = u
	goto b
g:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+824))
	if uint32(e) <= uint32(C) {
		d = i
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+820)) = 0
	m.StepsLeft = a - 1
	Fn7779(m, l0, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	base.MemoryFill(m, g, int32(0), e)
	goto j
l:
	q = base.B2i32(o&p != p)
	goto m
n:
	f = 3
	goto b
}
func Fn7904(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, F, i, j, c, k, l, d, n, G, H, I, o, J, p, K int32
	var L, N, O, P, q, r, e, s, t, f, u, Q, R, S, v, T int32
	var w, U, x, y, g, z, A, h, B, V, W, X, C, Y, D, Z int32
	E = *(*int32)(unsafe.Add(b, uint32(l0)+544))
	m.StepsLeft = a - 1
	Fn7779(m, l0, E)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+544)) = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+548))
	if i != 0 {
		goto b
	}
c:
	L = *(*int32)(unsafe.Add(b, uint32(l0)+552))
	m.StepsLeft = a - 1
	Fn7779(m, l0, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+552)) = 0
	O = *(*int32)(unsafe.Add(b, uint32(l0)+556))
	m.StepsLeft = a - 1
	Fn7779(m, l0, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+556)) = 0
	q = *(*int32)(unsafe.Add(b, uint32(l0)+560))
	if q != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+564))
	if x != 0 {
		goto f
	}
g:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
b:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+524))
	if j != -23 {
		goto h
	}
	p = i
i:
	m.StepsLeft = a - 1
	Fn7779(m, l0, p)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+548)) = 0
	goto c
h:
	c = 1
	k = c << (uint(8-j) % 32)
	if k <= c {
		goto j
	}
	l = k
k:
	d = 0
	n = l
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(l0)+548))
	H = *(*int32)(unsafe.Add(b, uint32(G+d)))
	m.StepsLeft = a - 1
	Fn7779(m, l0, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = n - 1
	if o != 0 {
		d = d + 4
		n = o
		goto l
	}
	J = *(*int32)(unsafe.Add(b, uint32(l0)+548))
	p = J
	goto i
j:
	l = c
	goto k
d:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+524))
	if r != -23 {
		goto m
	}
	w = q
n:
	m.StepsLeft = a - 1
	Fn7779(m, l0, w)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+560)) = 0
	goto e
m:
	e = 1
	s = e << (uint(8-r) % 32)
	if s <= e {
		goto o
	}
	t = s
p:
	f = 0
	u = t
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+560))
	R = *(*int32)(unsafe.Add(b, uint32(Q+f)))
	m.StepsLeft = a - 1
	Fn7779(m, l0, R)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = u - 1
	if v != 0 {
		f = f + 4
		u = v
		goto q
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+560))
	w = T
	goto n
o:
	t = e
	goto p
f:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+524))
	if y != -23 {
		goto r
	}
	D = x
s:
	m.StepsLeft = a - 1
	Fn7779(m, l0, D)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+564)) = 0
	goto g
r:
	g = 1
	z = g << (uint(8-y) % 32)
	if z <= g {
		goto t
	}
	A = z
u:
	h = 0
	B = A
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+564))
	W = *(*int32)(unsafe.Add(b, uint32(V+h)))
	m.StepsLeft = a - 1
	Fn7779(m, l0, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	C = B - 1
	if C != 0 {
		h = h + 4
		B = C
		goto v
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+564))
	D = Y
	goto s
t:
	A = g
	goto u
}
func Fn7905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, A, l, n, i, c, j, B, e, f, C, o, D, p, g int32
	var h, q, E, r, s, F, t, u, v int32
	var w, x, G, y, z, H float64
	d = 8 - l2
	m.StepsLeft = a - 1
	k = Fn7780(m, l0, int32(4)<<(uint(d)%32))
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	w = base.F64_mul(base.F64_convert_i32_s(l3), float64(1e-05))
	l = int32(1) << (uint(l2^15) % 32)
	n = -1
	i = int32(int64(n<<(uint(16-l2)%32)) ^ int64(n))
	x = base.F64_div(float64(1), base.F64_convert_i32_u(i))
	c = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	j = Fn7781(m, l0, 512)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k+c<<2))) = j
	if base.B2i32(uint32(l3-95000) < 10001) == 0 {
		goto c
	}
	g = j
	h = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(int64(h<<(uint(d)%32)) + int64(c))
	if l2 != 0 {
		goto e
	}
	r = q
f:
	*(*uint16)(unsafe.Add(b, uint32(g))) = uint16(r)
	s = int32(int64((h+1)<<(uint(d)%32)) + int64(c))
	if l2 != 0 {
		goto g
	}
	t = s
h:
	*(*uint16)(unsafe.Add(b, uint32(g+2))) = uint16(t)
	u = h + 2
	if u != 256 {
		g = g + 4
		h = u
		goto d
	}
i:
	v = c + 1
	if int32(uint32(v)>>(uint(d)%32)) == 0 {
		c = v
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	e = j
	f = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	G = Fn10526(m, base.F64_mul(x, base.F64_convert_i32_u(int32(int64(f<<(uint(d)%32))+int64(c)))), w)
	b = m.M
	a = m.StepsLeft
	y = float64(65535)
	z = float64(0.5)
	C = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(G, y), z)))
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(C)
	o = 2
	m.StepsLeft = a - 1
	H = Fn10526(m, base.F64_mul(x, base.F64_convert_i32_u(int32(int64((f+1)<<(uint(d)%32))+int64(c)))), w)
	b = m.M
	a = m.StepsLeft
	D = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(H, y), z)))
	*(*uint16)(unsafe.Add(b, uint32(e+o))) = uint16(D)
	p = f + o
	if p != 256 {
		e = e + 4
		f = p
		goto j
	}
	goto i
e:
	E = base.I32_div_u_s(int32(int64(q*65535)+int64(l)), i)
	r = E
	goto f
g:
	F = base.I32_div_u_s(int32(int64(s*65535)+int64(l)), i)
	t = F
	goto h
}
func Fn7992(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, t, c, u, v, l, w, x, n, o, y, z, p, q, A, B int32
	var C, D, d, E, F, G, g, H, h, I, r, J, K, L, i, N int32
	var s, j, k, O, P, Q, R, S, T, U, f int32
	e = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	m.StepsLeft = a - 1
	u = Fn7770(m, c+12, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		f = e
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l&-2 != 65534 {
		goto e
	}
	m.StepsLeft = a - 1
	w = Fn7770(m, c+12, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		f = e
		goto b
	}
	n = 1
	o = base.B2i32(l != 65534)
f:
	m.StepsLeft = a - 1
	y = Fn7770(m, c+8, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		f = e
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if o == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	C = Fn7711(m, q, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
h:
	if d == 0 {
		f = e
		goto b
	}
	m.StepsLeft = a - 1
	E = Fn7990(m, l0, d, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[136])))
	if G == 0 {
		goto i
	}
	i = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if N <= i {
		goto d
	}
	s = 0
	j = s
	k = s
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j < O {
		goto l
	}
	i = i + 1
	goto j
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
e:
	n = e
	o = 1
	goto f
g:
	m.StepsLeft = a - 1
	A = Fn7712(m, q, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
	goto h
d:
	f = d
	goto b
c:
	m.StepsLeft = a - 1
	Fn7713(m, d)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = e
	goto b
i:
	g = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if H <= g {
		goto d
	}
	h = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if !(h < I) {
		g = g + 1
		goto m
	}
	m.StepsLeft = a - 1
	r = Fn7768(m, l0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r == -1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)))
	L = *(*int32)(unsafe.Add(b, uint32(K+g<<2)))
	*(*uint8)(unsafe.Add(b, uint32(L+h))) = uint8(r)
	h = h + 1
	goto n
l:
	m.StepsLeft = a - 1
	P = Fn7772(m, c+4, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[137])))
	S = *(*int32)(unsafe.Add(b, uint32(R+i<<2)))
	T = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(S+k))) = T
	j = j + 1
	k = k + 4
	goto k
}
func Fn8122(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, N, e, w, x, O, f, d, P, Q, i, R, y, z, r, s int32
	var A, B, S, T, C, j, D, k, E, U, t, F, G, V, W, u int32
	var X, H, Y, Z, aa, ab, ac, l, n, o, p, q, ad, ae, I, J int32
	var af, K, c, g, ag, L, v, ah int32
	h = 0
	N = m.G0
	e = N - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-3) <= 4294967293 {
		goto i
	}
	f = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[138]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 8 {
		goto j
	}
	t = d
k:
	F = 1
	if t != 0 {
		goto l
	}
	l = 9
	n = 0
	o = F
	p = f
	q = 18
b:
	m.StepsLeft = b - 1
	Fn672(m, l, o, n, q, p)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
m:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	ah = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah
	goto m
g:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == -1 {
		goto n
	}
	if g < -1 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	if ag != 0 {
		goto o
	}
	if 255 < uint32(g) {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	if L != -1 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))) = g
	*(*int32)(unsafe.Add(a, uint32(c+g<<2)+uint32(_consts[140]))) = 127
a:
	v = c
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(af-40)))
	if I != 0 {
		v = K
		goto c
	}
	c = K
	goto g
r:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	I = 0
	J = ae
	goto h
i:
	x = 1
	m.StepsLeft = b - 1
	Fn671(m, x, 2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		l = x
		n = h
		o = h
		p = h
		q = 0
		goto b
	}
f:
	m.StepsLeft = b
	return
l:
	ac = *(*int32)(unsafe.Add(a, uint32(t)+4))
	l = 3
	n = ac + 16
	o = F
	p = f
	q = 0
	goto b
d:
	G = 1
	if w == G {
		goto s
	}
	u = l0 - -64
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch X - 1 {
	case 0:
		I = G
		J = 0
		goto h
	default:
	case 3:
		goto r
	}
	H = 2
	m.StepsLeft = b - 1
	Y = Fn696(m, u, e+12, H)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	if Y == 0 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa-40)))
	c = ab
	goto g
j:
	if d == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if i == d {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if R&1 != 0 {
		goto u
	}
	C = i
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(j == d)
	if j == d {
		k = D
		goto e
	}
	if j != 0 {
		C = j
		goto v
	}
	k = D
e:
	E = k
w:
	if E != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[138]))
	t = U
	goto k
u:
	y = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if y == 0 {
		goto x
	}
	z = y + 1
	r = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = z - 1
	A = 0
	B = base.B2i32(s != A)
	if s == A {
		k = B
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+288))
	T = *(*int32)(unsafe.Add(a, uint32(S+r)))
	if T != d {
		z = s
		r = r + 4
		goto y
	}
	k = B
	goto e
x:
	E = 0
	goto w
s:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(V-40)))
	v = W
	goto c
t:
	l = 9
	n = 0
	o = H
	p = u
	q = 1
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))) = -1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))) = g
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c+L<<2)+uint32(_consts[140]))) = 0
	goto q
}
func Fn8146(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, af, d, ag, ah, ai, aj, ak, c, al, B, f, am, g, an, h int32
	var ao, ap, u, k, aq, ar, as, at, C, D, i, E, l, F, n, o int32
	var G, au, j, H, I, J, p, v, av, w, K, q, L, x, y, aw int32
	var N, O, P, e, r, z, s, t, ax, ay, Q, az, R, aA, S, aB int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	A = 0
	af = m.G0
	d = af - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	ah = Fn709(m, 1, 8633190, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != -1 {
		goto c
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	c = *(*int32)(unsafe.Add(a, uint32(ak-40)))
	if c == 0 {
		ad = A
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	if al != 0 {
		goto e
	}
	B = 4102
f:
	f = A
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am <= f {
		ad = 1
		goto b
	}
	g = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g < an {
		goto i
	}
	f = f + 1
	goto g
b:
	if ad != 0 {
		goto j
	}
	ae = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto d
e:
	B = 4101
	goto f
i:
	m.StepsLeft = b - 1
	h = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, c, g, f)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	if ap != 0 {
		goto l
	}
	k = h << 2
	aq = *(*int32)(unsafe.Add(a, uint32(c+6200+k)))
	ar = *(*int32)(unsafe.Add(a, uint32(k+(c+2064))))
	as = *(*int32)(unsafe.Add(a, uint32(k+(c+1040))))
	at = *(*int32)(unsafe.Add(a, uint32(k+(c+16))))
	C = ar
	D = as
	i = aq
	E = at
m:
	l = 255 - E
	F = 255
	n = F - D
	o = F - C
	G = 0
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	if au == G {
		goto n
	}
	x = n<<8 + l<<16 + o + i<<24
o:
	if x == -1 {
		goto p
	}
	ac = x
q:
	m.StepsLeft = b - 1
	Fn7725(m, c, g, f, ac)
	a = m.M
	b = m.StepsLeft
	g = g + 1
	goto h
l:
	u = 255
	C = h & u
	D = int32(uint32(h)>>8) & u
	i = int32(uint32(h)>>24) & 127
	E = int32(uint32(h)>>16) & u
	goto m
n:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = 0
	if H < j {
		goto r
	}
	I = H
s:
	J = c + 3088
	p = G
	v = J
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != I {
		goto u
	}
	if j == 256 {
		L = -1
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 1
	w = j
w:
	K = w << 2
	*(*int32)(unsafe.Add(a, uint32(J+K))) = 0
	q = c + K
	*(*int32)(unsafe.Add(a, uint32(q+1040))) = n
	*(*int32)(unsafe.Add(a, uint32(q+16))) = l
	*(*int32)(unsafe.Add(a, uint32(q+2064))) = o
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140]))) = i
	L = w
v:
	x = L
	goto o
r:
	I = j
	goto s
u:
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if av != 0 {
		w = p
		goto w
	}
	p = p + 1
	v = v + 4
	goto t
p:
	y = 0
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	if aw == y {
		goto x
	}
	ab = n<<8 + l<<16 + o + i<<24
y:
	ac = ab
	goto q
x:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = 0
	if O < N {
		goto z
	}
	P = O
A:
	e = c + 6200
	r = -1
	z = 1
	s = y
	t = y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == P {
		ab = r
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if ax == 0 {
		goto C
	}
	Y = r
	Z = z
	aa = t
D:
	e = e + 4
	r = Y
	z = Z
	s = s + 1
	t = aa
	goto B
z:
	P = N
	goto A
C:
	ay = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	Q = ay - n
	az = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	R = az - l
	aA = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	S = aA - o
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	T = aB - i
	U = Q*Q + R*R + S*S + T*T
	V = z | base.B2i32(U < t)
	if V != 0 {
		goto E
	}
	W = t
F:
	if V != 0 {
		goto G
	}
	X = r
H:
	Y = X
	Z = 0
	aa = W
	goto D
E:
	W = U
	goto F
G:
	X = s
	goto H
j:
	ae = 3
	goto k
}
func Fn8156(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, K, k, L, w, N, l, c, O, P, n, Q, x, y, q, r int32
	var z, A, R, S, B, o, C, p, D, T, s, E, U, t, V, W int32
	var F, X, Y, u, Z, G, aa, e, f, g, h, i, ab, ac, ad, ae int32
	var j, af, ag, H int32
	var ah, v, I float64
	var J float32
	d = 0
	K = m.G0
	k = K - 16
	m.G0 = k
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 3 {
		goto g
	}
	l = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[138]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 8 {
		goto h
	}
	s = c
i:
	E = 1
	if s == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = 0
	f = l
	g = E
	h = U + 16
	i = 3
a:
	m.StepsLeft = b - 1
	Fn672(m, i, g, h, e, f)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
k:
	m.G0 = k + 16
	m.StepsLeft = b
	return
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac-40)))
	ae = m.G0
	j = ae - 48
	m.G0 = j
	base.MemoryCopy(m, j, int32(10814480), int32(36))
	J = base.F32_demote_f64(I)
	*(*float32)(unsafe.Add(a, uint32(j)+16)) = J
	m.StepsLeft = b - 1
	af = Fn8034(m, ad, j, base.F32_add(J, float32(8)), float32(0))
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	m.G0 = j + 48
	if af == 1 {
		goto l
	}
	H = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	goto k
g:
	w = 3
	m.StepsLeft = b - 1
	Fn671(m, w, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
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
c:
	t = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V == 4 {
		goto n
	}
	F = 2
	m.StepsLeft = b - 1
	X = Fn696(m, t, k+12, F)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		goto f
	}
	e = 0
	f = t
	g = F
	h = d
	i = 9
	goto a
h:
	if c == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if n == c {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Q&1 != 0 {
		goto o
	}
	B = n
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(o == c)
	if o == c {
		p = C
		goto d
	}
	if o != 0 {
		B = o
		goto p
	}
	p = C
d:
	D = p
q:
	if D != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[138]))
	s = T
	goto i
o:
	x = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if x == 0 {
		goto r
	}
	y = x + 1
	q = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = y - 1
	z = 0
	A = base.B2i32(r != z)
	if r == z {
		p = A
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+288))
	S = *(*int32)(unsafe.Add(a, uint32(R+q)))
	if S != c {
		y = r
		q = q + 4
		goto s
	}
	p = A
	goto d
r:
	D = 0
	goto q
j:
	e = 18
	f = l
	g = E
	h = d
	i = 9
	goto a
f:
	u = l0 + 80
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Z == 5 {
		goto t
	}
	G = 3
	m.StepsLeft = b - 1
	v = Fn699(m, u, G)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if base.F64_eq(v, v) != 0 {
		I = v
		goto e
	}
	e = 20
	f = u
	g = G
	h = d
	i = 9
	goto a
n:
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = W
	goto f
t:
	ah = *(*float64)(unsafe.Add(a, uint32(u)))
	I = ah
	goto e
l:
	H = 3
	goto m
}
func Fn8233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, d, H, l, g, n, s, I, t, h, i, j, o, c, u int32
	var J, v, K, w, x, y, p, L, z, N, A, O, B, C, D, q int32
	var P, E, F int32
	var G, k, e int64
	f = l0 + 104
	r = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	d = r & 7
	H = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	G = base.I64_extend_i32_u(l2 << 3)
	l = 0
	g = 95
	k = G
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 0
	if base.B2i32(l == n)&base.B2i32(k == 0)|base.B2i32(g+-64 < n) == n {
		goto b
	}
	h = 8 - d
	i = l1
	j = r
	o = 0 - l2<<3
	c = H
	e = G
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 9 <= uint64(e) {
		goto d
	}
	if base.B2i32(e == 0) == 0 {
		goto e
	}
f:
	E = c
	F = j - o
g:
	*(*int32)(unsafe.Add(b, uint32(l0)+96)) = E
	*(*int32)(unsafe.Add(b, uint32(l0)+100)) = F
	m.StepsLeft = a
	return
b:
	s = l0 + g
	I = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	t = I + (base.I32_wrap_i64(k)&255 + l)
	*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(t)
	l = int32(uint32(t) >> 8)
	g = g - 1
	k = int64(uint64(k) >> 8)
	goto a
d:
	u = c + f
	J = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	K = J | int32(uint32(v)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(K)
	w = j + h
	if w != 512 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn8234(m, l0)
	b = m.M
	a = m.StepsLeft
	x = 0
	y = x
	p = x
i:
	L = v << (uint(h) % 32)
	*(*uint8)(unsafe.Add(b, uint32(p+f))) = uint8(L)
	i = i + 1
	j = y + d
	o = o + 8
	c = p
	e = e - 8
	goto c
h:
	y = w
	p = c + 1
	goto i
j:
	B = j + h
	if B != 512 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn8234(m, l0)
	b = m.M
	a = m.StepsLeft
	C = 0
	D = C
	q = C
l:
	P = A << (uint(h) % 32)
	*(*uint8)(unsafe.Add(b, uint32(q+f))) = uint8(P)
	E = q
	F = D + d
	goto g
e:
	z = c + f
	N = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	O = N | int32(uint32(A)>>(uint(d)%32))
	*(*uint8)(unsafe.Add(b, uint32(z))) = uint8(O)
	if e == 8 {
		goto j
	}
	goto f
k:
	D = B
	q = c + 1
	goto l
}
func Fn8468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var j, k, t, d, c, a, l, u, n, o, p, v, q, r, g, s int32
	var w, f, h, i, x int32
	j = l2 + l3<<2 - 4
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k + t&-2
	c = k
	a = l2
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if base.B2i32(uint32(j) <= uint32(a))|base.B2i32(uint32(d) <= uint32(c)) == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != d {
		f = c
		h = g
		i = a
		goto c
	}
	s = 0
	if base.B2i32(g&1 == s)|base.B2i32(uint32(j) <= uint32(a)) == s {
		goto f
	}
	f = d
	h = g
	i = a
c:
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x - f + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = e
	return (i - l2) >> 2
d:
	c = l
	a = a + 4
	goto a
e:
	l = c + 2
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	o = u | n<<8
	switch n&252 - 216 {
	case 0:
		goto g
	default:
	case 4:
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = o
	goto d
h:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = r
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	c = p
	a = a + 8
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(a))) = o<<10&1047552 | r&1023 + 65536
	c = p
	a = a + 4
	goto a
b:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	goto d
g:
	if uint32(d) <= uint32(l) {
		goto b
	}
	p = c + 4
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	r = v | q<<8
	switch q&252 - 216 {
	case 0:
		goto b
	default:
		goto h
	case 4:
		goto i
	}
f:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = d + 1
	h = w
	i = a + 4
	goto c
}
func Fn8469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var j, k, t, d, c, a, l, u, n, o, p, v, q, r, g, s int32
	var w, f, h, i, x int32
	j = l2 + l3<<2 - 4
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = k + t&-2
	c = k
	a = l2
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if base.B2i32(uint32(j) <= uint32(a))|base.B2i32(uint32(d) <= uint32(c)) == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c != d {
		f = c
		h = g
		i = a
		goto c
	}
	s = 0
	if base.B2i32(g&1 == s)|base.B2i32(uint32(j) <= uint32(a)) == s {
		goto f
	}
	f = d
	h = g
	i = a
c:
	x = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l1))) = x - f + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = e
	return (i - l2) >> 2
d:
	c = l
	a = a + 4
	goto a
e:
	l = c + 2
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	o = u | n<<8
	switch n&252 - 216 {
	case 0:
		goto g
	default:
	case 4:
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = o
	goto d
h:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = r
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	c = p
	a = a + 8
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(a))) = o<<10&1047552 | r&1023 + 65536
	c = p
	a = a + 4
	goto a
b:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	goto d
g:
	if uint32(d) <= uint32(l) {
		goto b
	}
	p = c + 4
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	r = v | q<<8
	switch q&252 - 216 {
	case 0:
		goto b
	default:
		goto h
	case 4:
		goto i
	}
f:
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = d + 1
	h = w
	i = a + 4
	goto c
}
func Fn8476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, e, l, b, f, g, c, h, i, j int32
	if uint32(l0-9400) <= 270 {
		goto a
	}
	if uint32(l0-9964) <= 375 {
		goto b
	}
	j = 0
c:
	return j
a:
	switch l0 - 9408 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if uint32(l0-9541) <= 5 {
		goto f
	}
	if l0 == 9660 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[143]))))
	if 57344 < uint32(b) {
		goto h
	}
	f = b
i:
	if 61440 < uint32(b) {
		goto j
	}
	g = f
k:
	return g
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127479
	return 127482
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127466
	return 127480
f:
	d = l0 << 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))))
	e = 127397
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + e
	l = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[142]))))
	return l + e
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 35
	return 8419
h:
	f = b | 983040
	goto i
j:
	g = b | 65536
	goto k
b:
	if l0 == 10064 {
		goto l
	}
	if uint32(l0-10150) <= 8 {
		goto m
	}
	if l0 != 10288 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 48
	return 8419
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127471
	return 127477
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 - 10101
	return 8419
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[144]))))
	if 57344 < uint32(c) {
		goto p
	}
	h = c
q:
	if 61440 < uint32(c) {
		goto r
	}
	i = h
s:
	j = i
	goto c
n:
	if l0 != 10231 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 127482
	return 127480
p:
	h = c | 983040
	goto q
r:
	i = c | 65536
	goto s
}
func Fn8530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var o, p, E, q, e, b, c, r, f, g, s, h, i, t, u, v int32
	var F, w, j, x, y, z, A, B, C, k, D, l, n int32
	o = l2 + l3<<2
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = p + E
	e = q - 1
	b = p
	c = l2
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(uint32(o) <= uint32(c))|base.B2i32(uint32(e) <= uint32(b)) == 0 {
		goto d
	}
	if base.B2i32(b != e)|base.B2i32(uint32(o) <= uint32(c)) == 0 {
		goto e
	}
	C = c
	k = b
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - k + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = d
	return (C - l2) >> 2
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	b = l
	c = c + 4
	goto c
b:
	l = r
	n = D
	goto a
d:
	r = b + 1
	f = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	g = f & 255
	if 0 <= f {
		goto g
	}
	s = -1
	if base.B2i32(g == 128)|base.B2i32(uint32(g-254) < 2) != 0 {
		D = s
		goto b
	}
	h = b + 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 189 < uint32((i-65)&255) {
		goto h
	}
	if uint32(f) < 4294967239 {
		goto i
	}
	if uint32(i) < 161 {
		w = 0
		goto j
	}
	t = 11148512
	u = 188
	v = -37734
k:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(v+(t+u*g+i<<1)))))
	w = F
j:
	j = w & 65535
	if j != 0 {
		goto l
	}
	x = r
m:
	if f == -55 {
		goto n
	}
	y = h
o:
	if j != 0 {
		goto p
	}
	z = -1
q:
	l = y
	n = z
	goto a
g:
	D = g
	goto b
h:
	l = h
	n = s
	goto a
i:
	t = 11121904
	u = 380
	v = -49150
	goto k
l:
	x = h
	goto m
n:
	y = x
	goto o
p:
	z = j
	goto q
e:
	A = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if A < 0 {
		goto r
	}
	B = A & 255
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	C = c + 4
	k = q
	goto f
r:
	B = -1
	goto s
}
func Fn8655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var K, ap, aq, L, ar, as, N, at, au, O, av, aw, P, ax, ay, az int32
	var aA, Q, R, S, l, aB, T, U, n, c, o, d, p, V, aC, aD int32
	var q, W, X, Y, r, s, aE, aF, aG, Z, t, u, v, w, aa, x int32
	var i, aH, ab, ac, y, e, z, f, A, ad, aI, aJ, B, ae, af, ag int32
	var C, D, aK, aL, aM, ah, j, aN, ai, aj, E, g, F, h, G, ak int32
	var aO, aP, H, al, am, an, I, J, aQ, aR, aS, ao, k int32
	K = l1 - 2
	if 21 < uint32(K) {
		goto a
	}
	switch K {
	case 0:
		P = l1
		goto i
	case 1, 2:
		O = l1
		goto j
	case 3:
		N = l1
		goto k
	case 4:
		L = l1
		goto l
	default:
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+6)))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(ap)+uint32(_consts[145]))))
	L = l1 + aq
l:
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar)+uint32(_consts[145]))))
	N = L + as
k:
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at)+uint32(_consts[145]))))
	O = N + au
j:
	av = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(av)+uint32(_consts[145]))))
	P = O + aw
i:
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(l0+l1-1))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ax)+uint32(_consts[145]))))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(az)+uint32(_consts[145]))))
	Q = ay + (P + aA)
	if 108 < uint32(Q) {
		goto a
	}
	R = int32(*(*int8)(unsafe.Add(b, uint32(Q)+uint32(_consts[146]))))
	if R < 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(R<<2)+uint32(_consts[147])))
	l = *(*int32)(unsafe.Add(b, uint32(S)+4))
	m.StepsLeft = a - 1
	aB = Fn10596(m, l)
	b = m.M
	a = m.StepsLeft
	if aB != l1 {
		goto a
	}
	if l1 == 0 {
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if T != 0 {
		goto n
	}
	Y = l0
o:
	r = Y
	s = 0
c:
	m.StepsLeft = a - 1
	aE = Fn10497(m, s)
	b = m.M
	a = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	m.StepsLeft = a - 1
	aG = Fn10497(m, aF)
	b = m.M
	a = m.StepsLeft
	Z = aE - aG
p:
	if Z == 0 {
		k = S
		goto b
	}
a:
	t = 12617728
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u == 0 {
		goto r
	}
	j = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if j == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	aN = Fn10596(m, j)
	b = m.M
	a = m.StepsLeft
	if aN != l1 {
		goto d
	}
	if l1 == 0 {
		goto s
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ai != 0 {
		goto t
	}
	an = l0
u:
	I = an
	J = 0
e:
	m.StepsLeft = a - 1
	aQ = Fn10497(m, J)
	b = m.M
	a = m.StepsLeft
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	m.StepsLeft = a - 1
	aS = Fn10497(m, aR)
	b = m.M
	a = m.StepsLeft
	ao = aQ - aS
v:
	if ao == 0 {
		k = u
		goto b
	}
d:
	t = t + 4
	goto q
b:
	m.StepsLeft = a
	return k
m:
	Z = 0
	goto p
n:
	U = 1
	n = l + U
	c = l0
	o = l1 - U
	d = T
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	V = 0
	if base.B2i32(p == V)|base.B2i32(o == V) != 0 {
		r = c
		s = d
		goto c
	}
	if d != p {
		goto x
	}
y:
	q = 1
	W = c + q
	X = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if X != 0 {
		n = n + q
		c = W
		o = o - q
		d = X
		goto w
	}
	Y = W
	goto o
x:
	m.StepsLeft = a - 1
	aC = Fn10497(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aD = Fn10497(m, p)
	b = m.M
	a = m.StepsLeft
	if aC != aD {
		r = c
		s = d
		goto c
	}
	goto y
r:
	v = 12617728
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(b, uint32(w)+12))
	if aa == 0 {
		goto f
	}
	x = aa
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(x)))
	if i == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	aH = Fn10596(m, i)
	b = m.M
	a = m.StepsLeft
	if aH == l1 {
		goto C
	}
D:
	x = x + 4
	goto B
A:
	k = 0
	goto b
f:
	v = v + 4
	goto z
C:
	if l1 == 0 {
		goto E
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ab != 0 {
		goto F
	}
	ag = i
G:
	C = ag
	D = 0
g:
	m.StepsLeft = a - 1
	aK = Fn10497(m, D)
	b = m.M
	a = m.StepsLeft
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	m.StepsLeft = a - 1
	aM = Fn10497(m, aL)
	b = m.M
	a = m.StepsLeft
	ah = aK - aM
H:
	if ah == 0 {
		k = w
		goto b
	}
	goto D
E:
	ah = 0
	goto H
F:
	ac = 1
	y = l0 + ac
	e = i
	z = l1 - ac
	f = ab
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	ad = 0
	if base.B2i32(A == ad)|base.B2i32(z == ad) != 0 {
		C = e
		D = f
		goto g
	}
	if f != A {
		goto J
	}
K:
	B = 1
	ae = e + B
	af = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if af != 0 {
		y = y + B
		e = ae
		z = z - B
		f = af
		goto I
	}
	ag = ae
	goto G
J:
	m.StepsLeft = a - 1
	aI = Fn10497(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aJ = Fn10497(m, A)
	b = m.M
	a = m.StepsLeft
	if aI != aJ {
		C = e
		D = f
		goto g
	}
	goto K
s:
	ao = 0
	goto v
t:
	aj = 1
	E = j + aj
	g = l0
	F = l1 - aj
	h = ai
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	ak = 0
	if base.B2i32(G == ak)|base.B2i32(F == ak) != 0 {
		I = g
		J = h
		goto e
	}
	if h != G {
		goto M
	}
h:
	H = 1
	al = g + H
	am = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if am != 0 {
		E = E + H
		g = al
		F = F - H
		h = am
		goto L
	}
	an = al
	goto u
M:
	m.StepsLeft = a - 1
	aO = Fn10497(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aP = Fn10497(m, G)
	b = m.M
	a = m.StepsLeft
	if aO != aP {
		I = g
		J = h
		goto e
	}
	goto h
	goto h
}
func Fn8790(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, H, c, l, n, I, h, J, K, o, p, L, i, q, j, r int32
	var s, t, N, u, v, w, x, y, z, A, O, P, e, Q, B, f int32
	var R, C, D, E, F, G, S, T, U, V, W, k, g int32
	d = 0
	H = m.G0
	c = H - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto f
	}
	h = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 6 {
		goto g
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn689(m, h, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if p != 0 {
		i = p
		goto e
	}
	u = h
	v = o
	w = 4
h:
	x = 9
	y = u
	z = w
	A = v
i:
	m.StepsLeft = b - 1
	Fn672(m, x, A, 0, z, y)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	if q == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	B = -2
	m.StepsLeft = b - 1
	f = Fn8721(m, e, 2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f == 0 {
		g = B
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = 0
	E = 1
	F = C + E
	if base.B2i32(47 <= uint32(F))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(136339844497535))>>(uint(base.I64_extend_i32_u(F))%64)))&E == D) == D {
		goto k
	}
	G = base.B2i32(uint32(C-79) < 3)
l:
	if G != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+44, c+40, c+16, 5, c+12)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 0 <= k {
		goto o
	}
	g = k
d:
	if g == -2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	e = P
	goto c
f:
	n = 1
	m.StepsLeft = b - 1
	Fn671(m, n, 2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		x = n
		y = d
		z = d
		A = d
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 1 {
		e = d
		goto c
	}
	j = l0 - -64
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if r == 6 {
		goto p
	}
	if r == 1 {
		e = d
		goto c
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn689(m, j, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto c
	}
	u = j
	v = s
	w = 5
	goto h
g:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	i = K
	goto e
j:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto b
k:
	G = 1
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	m.StepsLeft = b - 1
	Fn4474(m, 8529148, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = B
	goto d
n:
	g = -1
	goto d
}
func Fn8847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, i, s, j, t, l, u, v, e, w, x, n, y, o, z int32
	var A, g, B, C, D, f, h, E, F, p, G, d, H, q, I, J int32
	var K, L, k, N int32
	var O int64
	r = m.G0
	c = r - 48
	m.G0 = c
	m.StepsLeft = b - 1
	i = Fn8834(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	l = Fn4501(m, t, l2, l3)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = x + n
	if l4 != 0 {
		goto e
	}
	o = n
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	A = z + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(A)
	g = 0
	m.StepsLeft = b - 1
	Fn3205(m, v, g, g, l0, o, c+16, g, g)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	D = C - 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(D)
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	p = F - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4565(m, h)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(H) < 2 {
		goto g
	}
	m.StepsLeft = b - 1
	q = Fn4533(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		k = q
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K - 1
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = L
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
h:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8593852, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
e:
	y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = O
	o = 2
	goto f
g:
	k = d
	goto c
}
func Fn8869(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, i, z, d, T, U, V, A, B, W, X, C, Y, r, e int32
	var s, Z, D, j, t, aa, ab, k, u, ac, ad, l, E, f, F, G int32
	var ae, v, w, H, af, g, I, ag, J, n, ah, h, ai, K, L, x int32
	var y, N, O, aj, ak, P, o, Q, p, R, al, q, am, an, ao, ap int32
	var aq, ar, as, at, au int32
	_ = at
	S = m.G0
	c = S - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = i - 56
	m.StepsLeft = b - 1
	d = Fn8817(m, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 0 {
		goto h
	}
	A = i - 36
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto i
	}
	C = B
j:
	Y = *(*int32)(unsafe.Add(a, _consts[99]))
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = *(*int32)(unsafe.Add(a, uint32(Y+C*12+4)))
	if uint32(e) < uint32(r) {
		goto k
	}
	s = e
l:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = Z & 4
	if D != 0 {
		goto m
	}
	k = e
	u = e*24 + 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == s {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+u))))
	if ad != 0 {
		l = k
		goto f
	}
	k = k + 1
	u = u + 24
	goto n
b:
	m.StepsLeft = b
	return
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
i:
	m.StepsLeft = b - 1
	Fn8831(m, d, z)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	C = X
	goto j
d:
	if f == 0 {
		goto o
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F == 12 {
		goto p
	}
	v = F
	w = f
q:
	if v&255 == 10 {
		goto r
	}
	g = w
	I = v
s:
	if I&255 != 8 {
		goto g
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i-32))))
	if ag&4 != 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if n != h {
		goto u
	}
	q = J
v:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto a
k:
	s = r
	goto l
c:
	f = 0
	goto d
f:
	if uint32(r) <= uint32(l) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D != 0 {
		goto w
	}
	f = E + l*24
	goto d
m:
	j = e
	t = e<<4 | 8
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == s {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+t))))
	if ab != 0 {
		l = j
		goto f
	}
	j = j + 1
	t = t + 16
	goto x
w:
	f = E + l<<4
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
p:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	v = ae
	w = G
	goto q
g:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	aq = *(*int32)(unsafe.Add(a, uint32(i-32)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	m.StepsLeft = b - 1
	at = Fn719(m, l1, as, 2, c, 0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
r:
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	g = H + 8
	I = af
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ai&1 != 0 {
		goto y
	}
	P = n
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(o == h)
	if o == h {
		p = Q
		goto e
	}
	if o != 0 {
		P = o
		goto z
	}
	p = Q
e:
	R = p
A:
	if R == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	q = al
	goto v
y:
	K = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if K == 0 {
		goto B
	}
	L = K + 1
	x = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = L - 1
	N = 0
	O = base.B2i32(y != N)
	if y == N {
		p = O
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+x)))
	if ak != h {
		L = y
		x = x + 4
		goto C
	}
	p = O
	goto e
B:
	R = 0
	goto A
}
func Fn8973(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, aa, ab, j, ac, D, ad, ae, af, ag, ah, ai, aj, e int32
	var d, s, t, ak, k, E, i, al, u, v, F, G, f, l, am, an int32
	var H, g, n, ao, ap, aq, I, ar, J, as, K, L, o, at, au, w int32
	var N, av, aw, x, y, ax, O, z, P, p, q, ay, Q, az, aA, R int32
	var A, S, B, T, h, aB, aC, U, V, W, aD, C, X, aE, r, aF int32
	var aG int64
	_, _ = ai, av
	Y = m.G0
	c = Y - 48
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 40
	m.StepsLeft = b - 1
	aa = Fn709(m, Z, 8627875, c+32)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if aa == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(j-48)))
	if ac == -1 {
		goto l
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j-39))))
	if ae&1 == 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(j-16)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+40))
	s = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < s {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s <= 47 {
		goto n
	}
o:
	k = d + 16
	E = c + 44
	i = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = base.B2i32(al == 45)
	v = int32(*(*int8)(unsafe.Add(a, uint32(k+u))))
	if base.B2i32(v == 48)&base.B2i32(2 <= uint32(t)) != 0 {
		g = i
		goto a
	}
	F = t - u
	G = 10
	if base.B2i32(G < F)|base.B2i32(F == G)&base.B2i32(51 <= v) != 0 {
		g = i
		goto a
	}
	f = v - 48
	l = u + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	if t == l {
		goto q
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	H = (an - 48) & 255
	if 9 < uint32(H) {
		g = i
		goto a
	}
	f = f*10 + H
	l = l + 1
	goto p
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
l:
	D = 0
	m.StepsLeft = b - 1
	Fn4470(m, D, 8591515, D)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	goto b
m:
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	ai = Fn527(m, ah, 0, 8688618, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	goto b
g:
	if h == 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if U&65280 == 0 {
		r = h
		goto h
	}
	if U&255 == 10 {
		goto s
	}
	C = h
t:
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aE + 1
	r = C
h:
	aG = *(*int64)(unsafe.Add(a, uint32(r)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l1))) = aG
	goto b
d:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		goto u
	}
	x = N
v:
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(y+(ax|x)<<2)))
	if O == -1 {
		goto i
	}
	z = O + y
	P = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if P == d {
		B = z
		goto j
	}
	p = z
	q = P
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(ay != x) != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q != az {
		goto k
	}
	m.StepsLeft = b - 1
	aA = Fn10583(m, q+16, d+16, Q)
	a = m.M
	b = m.StepsLeft
	if aA == 0 {
		B = p
		goto j
	}
k:
	R = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if R == -1 {
		goto i
	}
	A = R + y
	S = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if S != d {
		p = A
		q = S
		goto w
	}
	B = A
j:
	T = B
x:
	h = T
	goto g
n:
	if s != 45 {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((ak-58)&255) < 246 {
		goto d
	}
	goto o
y:
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ao&4 != 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = J + (as|n)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == -1 {
		goto e
	}
	o = L + J
	at = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if n == at {
		goto B
	}
C:
	K = o + 12
	goto A
a:
	goto y
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if am == 45 {
		goto D
	}
	if f < 0 {
		g = i
		goto a
	}
E:
	g = 1
	goto a
D:
	if f-1 < 0 {
		g = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0 - f
	goto E
F:
	h = w
	goto g
f:
	goto F
e:
	w = 0
	goto f
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ap) <= uint32(n) {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = aq + n<<4
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if ar != 0 {
		w = I
		goto f
	}
	goto e
B:
	au = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if au == 0 {
		w = o
		goto f
	}
	goto C
u:
	m.StepsLeft = b - 1
	av = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = aw
	goto v
i:
	T = 0
	goto x
r:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8715199, c+16)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	goto b
s:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	W = V + 8
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(V)+17)))
	if aD == 0 {
		r = W
		goto h
	}
	C = W
	goto t
}
func Fn9029(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, y, z, A, B, C, D, l, E, F, G, g, H, n, I int32
	var o, J, K, h, L, N, f, O, i, j, p, q, r, k, s, t int32
	var u, P, Q, e, v, R, w, S, T, x, U, V int32
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l1 & 8190
	if l1&1 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l1 | 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -4
	m.StepsLeft = b - 1
	C = Fn709(m, B, 8632701, d+-48)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = C
f:
	if l == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if F == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(g-4160)))
	if H != 0 {
		goto h
	}
	o = g - 4168
	J = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(g-4144))) = J
	K = *(*int32)(unsafe.Add(a, _consts[150]))
	h = d + -16
	if h != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[151])) = K
	*(*int32)(unsafe.Add(a, _consts[152])) = 1
	f = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l1&2 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 7 <= uint32(O) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	u = Fn4447(m, 0, 8619916, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	m.StepsLeft = b - 1
	Fn9030(m, o, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	w = R - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto b
	}
	if v&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	x = d + -16
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, _consts[152])) = U
	V = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, _consts[151])) = V
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d + -4
	m.StepsLeft = b - 1
	z = Fn709(m, y, 8508378, d+-32)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		l = z
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
h:
	n = 0
	m.StepsLeft = b - 1
	Fn4470(m, n, 8576631, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
i:
	L = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	N = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	goto j
d:
	m.StepsLeft = b - 1
	Fn9030(m, o, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	i = f + 16
	j = 8682378
	p = 7
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q == r {
		goto o
	}
	t = q - r
p:
	if t == 0 {
		goto d
	}
	goto l
o:
	k = 1
	s = p - k
	if s != 0 {
		i = i + k
		j = j + k
		p = s
		goto n
	}
	t = 0
	goto p
m:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn9101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, B, C, l, n, h, D, E, F, G, H, I, J int32
	var o, p, K, L, q, N, d, f, O, r, s, P, i, t, Q, u int32
	var j, R, S, e, g, T, v, w, U, V, W, x, X, k int32
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b - 1
	Fn9096(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	B = Fn3128(m, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = 0
	m.StepsLeft = b - 1
	p = Fn3135(m, J, o, o, c+12)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = L
	f = p
g:
	if l3 != 0 {
		e = d
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = 0
	if base.B2i32(O&1 == r)|base.B2i32(d == r) != 0 {
		e = d
		goto c
	}
	s = d + f
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s-1))))
	if P != 10 {
		e = d
		goto c
	}
	i = d - 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	t = 0
	if i == t {
		j = t
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s-2))))
	if Q != 13 {
		j = i
		goto d
	}
	u = d - 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	j = u
d:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(j+f))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = S
c:
	m.StepsLeft = b - 1
	g = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	w = g + 16
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(U)
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = W + l2
	k = v
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
b:
	x = -1
	if l1 != 0 {
		k = x
		goto e
	}
	m.StepsLeft = b - 1
	Fn9102(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = x
	goto e
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(h+q))) = uint8(N)
	d = q
	f = h
	goto g
f:
	n = 1
	m.StepsLeft = b - 1
	h = Fn4981(m, l+n, n, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	G = Fn3135(m, E, h, F+1, c+12)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
h:
	base.MemoryCopy(m, w, f, e)
	goto i
}
func Fn9132(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, j, k, y, l, n, f, z, d, A, B, e, C, D int32
	var E, F, g, G, h, H, I, o, J, K, L, N, i, p, q, O int32
	var r, P, Q, s, t, R, S, u, v, T int32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn9052(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 4144
	k = l0 - j
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c-j))) = y
	l = 4168
	n = l0 - l
	f = c - l
	z = *(*int32)(unsafe.Add(a, uint32(l0-4148)))
	switch z {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	q = 4140
	O = *(*int32)(unsafe.Add(a, uint32(l0-q)))
	*(*int32)(unsafe.Add(a, uint32(c-q))) = O
	r = 4136
	P = *(*int32)(unsafe.Add(a, uint32(l0-r)))
	*(*int32)(unsafe.Add(a, uint32(c-r))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	s = 4164
	t = c - s
	R = *(*int32)(unsafe.Add(a, uint32(l0-s)))
	*(*int32)(unsafe.Add(a, uint32(t))) = R
	m.StepsLeft = b - 1
	Fn4364(m, c, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, n, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0-4160)))
	m.StepsLeft = b - 1
	Fn9030(m, f, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = c - 4104
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	h = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0-4120)))
	if h < H {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c-4120))) = h
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0-4160)))
	if d != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0-4152)))
	if e == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if C&64 == 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c-4152))) = e
	goto b
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&64 == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c-4160))) = d
	goto j
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	goto n
k:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
	goto l
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn9032(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if G&4096 == 0 {
		goto o
	}
	o = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if J != 46 {
		i = o
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if K == 0 {
		goto p
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if L != 46 {
		i = o
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	i = base.B2i32(N == 0)
e:
	p = i
q:
	if p != 0 {
		goto d
	}
o:
	h = h + 1
	goto h
p:
	p = 1
	goto q
}
func Fn9275(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, A, B, C, D, g, o, E, p, q, h, d, F, i, G int32
	var r, s, e, j, H, t, I, J, K, L, N, O, c, k, u, v int32
	var P, f, w, x, Q, R, y, S, T, U, V, W, z int32
	_, _, _ = J, T, V
	l = l0 - 16
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == 0 {
		goto f
	}
	g = n
g:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if o != 0 {
		q = o
		goto h
	}
	if g == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if E == 0 {
		goto d
	}
	q = 0
h:
	h = q
	d = g
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	m.StepsLeft = b - 1
	i = Fn4508(m, h)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l1 == 5 {
		goto e
	}
	r = 0
	if r < h {
		goto k
	}
	s = r
l:
	e = F
	j = s
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if H != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	J = Fn4551(m, i, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = e + 16
	j = j - 1
	goto m
d:
	m.StepsLeft = b
	return 0
p:
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if p != 0 {
		h = p
		d = 0
		goto j
	}
	goto d
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if B == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	C = Fn4385(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		g = C
		goto g
	}
a:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b
	return 0
e:
	if d == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if L == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+20))
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = O
	k = N * 24
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if u == 12 {
		goto r
	}
	f = c
	w = u
s:
	if w&255 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if R != 0 {
		goto t
	}
u:
	if x != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	V = Fn4553(m, i, Q, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	z = 24
	c = c + z
	k = k - z
	goto q
k:
	s = h
	goto l
n:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
	goto o
b:
	m.StepsLeft = b
	return i
r:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	f = v
	w = P
	goto s
t:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
	goto u
v:
	m.StepsLeft = b - 1
	T = Fn4539(m, i, x, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, s, t, e, l, u, v, w, n, x, d, y, o, h, z int32
	var A, B, C, p, i, f, g, D, E, q, F, G, r, c int32
	var H, I, J, K, L, N, O, P, Q, R int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(j) < uint32(k+1) {
		goto c
	}
	n = k
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x | 2
	d = n
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 1
	h = int32(uint32(d-o) >> (uint(o) % 32))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y+h*z, l1, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if 0 <= B {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = p + i*h
	g = p + d*i
	if i == 32 {
		goto f
	}
g:
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = K
	d = h
	goto e
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = t * j
	m.StepsLeft = b - 1
	l = Fn4983(m, s, 2, e, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if e != 0 {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v << 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = w
	goto d
b:
	m.StepsLeft = b
	return
h:
	base.MemoryFill(m, e+l, int32(0), e)
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = E & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	F = *(*int32)(unsafe.Add(a, _consts[64]))
	if F != 0 {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = G + r*d
	if r == 32 {
		goto m
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	m.StepsLeft = b
	return
a:
	goto j
f:
	H = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = I
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q | 1
	goto l
m:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b
	return
}
func Fn9406(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, c, p, q, r, s, t, u, v, e, i, w, x, d, y int32
	var j, z, A, B, k, l, C, f, g, D, E, F, n, G, H, I int32
	var J, K, L, N int32
	_ = J
	h = 0
	o = m.G0
	c = o - 32
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	p = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if p != 1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[155]))
	r = *(*int32)(unsafe.Add(a, _consts[156]))
	if q|r&8 == 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 27
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	u = Fn704(m, t, 8718426, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if i == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	d = Fn9405(m, e, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if j != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, _consts[158]))
	if k != 0 {
		f = k
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn3163(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = l
	f = l
c:
	m.StepsLeft = b - 1
	g = Fn3160(m, d+16, 8608286, 8, 0, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	if g == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	H = Fn3144(m, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	J = Fn3120(m, g, 3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	L = *(*int32)(unsafe.Add(a, _consts[154]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
f:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if s&8 != 0 {
		goto b
	}
	goto g
a:
	m.StepsLeft = b
	return
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if w == 47 {
		goto b
	}
	m.StepsLeft = b - 1
	x = Fn10604(m, e+16, 8682406)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto b
	}
	goto i
j:
	z = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	A = Fn85(m, j, 8403716, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
}
func Fn9466(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, l, f, n, o, d, g, p, h, q, r, s, t, u int32
	var i, v, w, x, y, e, z, A, B, C, D, E, F, G, H, I int32
	_ = q
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(b, uint32(f)+20))
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	d = f - o
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	if g == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(g)+200))
	if s != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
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
	p = *(*int32)(unsafe.Add(b, _consts[149]))
	h = 0
	m.StepsLeft = a - 1
	q = Fn527(m, p, h, 8424986, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	t = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	v = *(*int32)(unsafe.Add(b, uint32(i)+200))
	w = *(*int32)(unsafe.Add(b, uint32(i)+196))
	m.StepsLeft = a - 1
	Fn727(m, l1, 8520210, 4, v, w)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, uint32(y)+192))
	switch e - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	}
	switch e - 16 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	G = Fn4447(m, 0, 8688211, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn725(m, l1, 8545137, 9, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = a - 1
	Fn726(m, l1, 8545137, 9, 8673401)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	Fn726(m, l1, 8545137, 9, 8667780)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	Fn726(m, l1, 8545137, 9, 8634985)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = a - 1
	Fn726(m, l1, 8545137, 9, 8673431)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn726(m, l1, 8545137, 9, 8667843)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn726(m, l1, 8545137, 9, 8677813)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn726(m, l1, 8545137, 9, 8668993)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9585(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, v, w, k, l, x, y, n, z, A, i, B, C, c int32
	var e, D, E, F, g, G, H, f, I, o, p, q, r, J, K, j int32
	var L, h, N, s int32
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if k == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9586(m, d+8, k, 0, 8762000)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, _consts[23]))
	h = L
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N&64 != 0 {
		goto i
	}
	s = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	l = *(*int32)(unsafe.Add(a, _consts[64]))
	if l != 0 {
		goto k
	}
l:
	n = 0
	m.StepsLeft = b - 1
	Fn4470(m, n, 8425164, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = *(*int32)(unsafe.Add(a, _consts[160]))
	if x == y {
		goto b
	}
	goto l
h:
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(i+B)+16)) = uint8(C)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(D) <= uint32(e) {
		goto m
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if E&64 != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn4983(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = H & -513
	j = g
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	h = j
	goto c
m:
	h = c
	goto c
d:
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(o) {
		goto n
	}
	p = o
o:
	q = p + 1
	if q != 0 {
		goto p
	}
q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		j = f
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K - 1
	j = f
	goto e
n:
	p = e
	goto o
p:
	r = 16
	base.MemoryCopy(m, f+r, c+r, q)
	goto q
i:
	s = 6
	goto j
}
func Fn9637(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, f, U, V, W, g, t, X, Y, u, Z, v, aa, d, w, x int32
	var y, e, z, A, B, h, i, j, k, ab, ac, C, D, l, ad, ae int32
	var c, E, F, af, G, H, I, n, o, p, q, ag, ah, J, K, r int32
	var L, ai, aj, ak, al, am, N, an, O, ao, ap, aq, P, ar, Q, as int32
	var at, R, au, S, av, aw, s, ax int32
	_, _, _, _ = ak, ao, as, av
	T = m.G0
	f = T - 16
	m.G0 = f
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if U != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(W-16)))
	if g == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v)+11)))
	if aa&1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+260))
	e = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if w == e {
		goto h
	}
	c = w
	E = x
i:
	F = *(*int32)(unsafe.Add(a, uint32(E)+264))
	af = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if af == c {
		goto j
	}
k:
	m.StepsLeft = b - 1
	L = Fn3210(m, d)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if L != 0 {
		s = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	aj = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	ak = Fn527(m, aj, 0, 8406213, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	t = *(*int32)(unsafe.Add(a, _consts[64]))
	if t != 0 {
		goto l
	}
m:
	u = 0
	m.StepsLeft = b - 1
	Fn4470(m, u, 8425164, u)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
l:
	X = *(*int32)(unsafe.Add(a, uint32(t)+16))
	Y = *(*int32)(unsafe.Add(a, _consts[160]))
	if X == Y {
		goto a
	}
	goto m
c:
	m.StepsLeft = b - 1
	Fn9581(m, s, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
n:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if P == 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if R != 0 {
		s = R
		goto c
	}
	au = *(*int32)(unsafe.Add(a, _consts[160]))
	S = 0
	m.StepsLeft = b - 1
	av = Fn527(m, au, S, 8414661, S)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
p:
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if N != 0 {
		s = N
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[160]))
	O = 0
	m.StepsLeft = b - 1
	ao = Fn527(m, an, O, 8474974, O)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
h:
	z = 16
	A = d + z
	B = y + z
	if A == B {
		goto q
	}
	h = A
	i = B
	j = e
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto s
	}
	k = 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[12]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[12]))))
	if C == D {
		h = h + k
		i = i + k
		j = j - k
		goto r
	}
	l = C - D
d:
	if l == 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = ae
	E = ad
	goto i
q:
	l = 0
	goto d
s:
	l = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto d
j:
	G = 16
	H = d + G
	I = F + G
	if H == I {
		goto t
	}
	n = H
	o = I
	p = c
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto v
	}
	q = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[12]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[12]))))
	if J == K {
		n = n + q
		o = o + q
		p = p - q
		goto u
	}
	r = J - K
e:
	if r == 0 {
		goto n
	}
	goto k
t:
	r = 0
	goto e
v:
	r = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto e
o:
	ar = *(*int32)(unsafe.Add(a, _consts[160]))
	Q = 0
	m.StepsLeft = b - 1
	as = Fn527(m, ar, Q, 8474907, Q)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9718(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, s, d, i, t, u, j, v, w, x, y, z int32
	var A, f, B, C, D, E, F, G, H, I, k, J, K, L, e, l int32
	var N, O, P, Q, R, g, h, S, n, T int32
	_, _ = y, G
	o = m.G0
	c = o - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	q = Fn709(m, p, 8389191, c+16)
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
	m.StepsLeft = b - 1
	w = Fn714(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	y = 12716212
	z = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = d
	A = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	f = Fn4431(m, d, A, 1, c+36)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = z
	if f == 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if I == 10 {
		goto f
	}
	e = f
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	N = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if N&33554431 != 0 {
		goto h
	}
c:
	m.StepsLeft = b - 1
	Fn4647(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if n&65280 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 1
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[64]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8425164, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[160]))
	if t == u {
		goto b
	}
	goto j
e:
	m.StepsLeft = b - 1
	Fn504(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	F = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	G = Fn527(m, F, 0, 8405992, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	K = Fn3272(m, k, J, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	e = k + 8
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	P = Fn3237(m, l, O, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn9744(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, u, v, w, d, h, x, y, i, z, A, j int32
	var B, k, l, C, D, e, E, F, G, H, I, f, g, J, K, n int32
	var L, N, o, O, P, Q, R, p int32
	_ = Q
	q = m.G0
	c = q - 32
	m.G0 = c
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 27
	m.StepsLeft = b - 1
	t = Fn709(m, s, 8718570, c)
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
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if d == 0 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if A&1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if j == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(B+j)))
	if k != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	C = Fn711(m, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
d:
	E = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if E == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	F = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	H = *(*int32)(unsafe.Add(a, uint32(e)+20))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = I
	g = H * 24
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if J == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if K&L == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f+20)))
	o = c + 8
	m.StepsLeft = b - 1
	Fn9745(m, N, n, o)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Q = Fn4552(m, P, o)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	p = 24
	f = f + p
	g = g - p
	goto l
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 7
	goto g
h:
	h = *(*int32)(unsafe.Add(a, _consts[64]))
	if h != 0 {
		goto m
	}
n:
	i = 0
	m.StepsLeft = b - 1
	Fn4470(m, i, 8425164, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(h)+16))
	y = *(*int32)(unsafe.Add(a, _consts[160]))
	if x == y {
		goto b
	}
	goto n
c:
	e = d + 132
	goto d
i:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		e = l
		goto d
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto b
}
func Fn9760(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, c, r, d, h, s, t, i, u, v, w, x, j, y, k int32
	var z, A, B, C, l, D, E, f, F, G, H, I, J, K, n, L int32
	var N, o, O, e, P, Q, R, p, S, T, U, V, W int32
	_, _, _ = B, J, V
	g = 0
	q = m.G0
	c = q - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if d == g {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	m.StepsLeft = b - 1
	w = Fn709(m, v, 8517849, c+32)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if j != 0 {
		goto d
	}
	k = 0
e:
	m.StepsLeft = b - 1
	z = Fn718(m, l1, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	B = 12716212
	C = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = d
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+64))
	m.StepsLeft = b - 1
	f = m.T0[E].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = C
	if f != 0 {
		goto f
	}
	if k == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	U = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	V = Fn527(m, U, 0, 8432118, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[64]))
	if h != 0 {
		goto g
	}
h:
	i = 0
	m.StepsLeft = b - 1
	Fn4470(m, i, 8425164, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = *(*int32)(unsafe.Add(a, _consts[160]))
	if s == t {
		goto b
	}
	goto h
a:
	m.StepsLeft = b
	return
d:
	y = *(*int32)(unsafe.Add(a, uint32(j)+24))
	k = y
	goto e
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if G&1 == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(o)+16))
	e = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn3205(m, f, o, O, e, e, e, P, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[64]))
	if R == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = S | 256
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	I = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	J = Fn527(m, I, 0, 8622493, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = L | 256
	m.StepsLeft = b - 1
	Fn4647(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
}
func Fn9839(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, E, F, G, t, u, H, I, v, J, K, L, w, N, O int32
	var i, l, P, Q, n, R, f, S, T, o, x, g, p, q, U, j int32
	var y, h, V, r, s, z, A, d, k, W, X, B, e, Y, Z, aa int32
	var ab, ac, C int32
	_, _ = Z, ab
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(G-16)))
	if t == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	K = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	w = *(*int32)(unsafe.Add(a, _consts[161]))
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	O = *(*int32)(unsafe.Add(a, uint32(w)+16))
	i = O
	l = N * 24
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if P == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)+84))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if Q != R {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if f == 0 {
		o = 1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if S&64 != 0 {
		o = 6
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
	o = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	p = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < p {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if p <= 47 {
		goto j
	}
k:
	j = g + 16
	y = c + 28
	h = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	r = base.B2i32(V == 45)
	s = int32(*(*int8)(unsafe.Add(a, uint32(j+r))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(q)) != 0 {
		e = h
		goto a
	}
	z = q - r
	A = 10
	if base.B2i32(A < z)|base.B2i32(z == A)&base.B2i32(51 <= s) != 0 {
		e = h
		goto a
	}
	d = s - 48
	k = r + 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	if q == k {
		goto m
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	B = (X - 48) & 255
	if 9 < uint32(B) {
		e = h
		goto a
	}
	d = d*10 + B
	k = k + 1
	goto l
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
h:
	u = *(*int32)(unsafe.Add(a, _consts[64]))
	if u != 0 {
		goto n
	}
o:
	v = 0
	m.StepsLeft = b - 1
	Fn4470(m, v, 8425164, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto c
n:
	H = *(*int32)(unsafe.Add(a, uint32(u)+16))
	I = *(*int32)(unsafe.Add(a, _consts[160]))
	if H == I {
		goto c
	}
	goto o
d:
	C = 24
	i = i + C
	l = l - C
	goto i
e:
	m.StepsLeft = b - 1
	ab = Fn4537(m, x, g, c+8)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto d
j:
	if p != 45 {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((U-58)&255) < 246 {
		goto e
	}
	goto k
p:
	if e == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Z = Fn4553(m, x, Y, c+8)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto d
a:
	goto p
m:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W == 45 {
		goto q
	}
	if d < 0 {
		e = h
		goto a
	}
r:
	e = 1
	goto a
q:
	if d-1 < 0 {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0 - d
	goto r
}
func Fn9891(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, g, k, u, v, l, w, x, h, y, z, f int32
	var i, A, j, B, n, d, e, C, o, D, E, p, F, G, H, I int32
	_ = H
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if g == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = int32(uint32(x) >> 8)
	if h == 8388607 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[162]))
	z = *(*int32)(unsafe.Add(a, _consts[163]))
	f = z
	i = y * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	G = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	H = Fn527(m, G, 0, 8621518, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, _consts[64]))
	if k != 0 {
		goto i
	}
j:
	l = 0
	m.StepsLeft = b - 1
	Fn4470(m, l, 8425164, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
i:
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	v = *(*int32)(unsafe.Add(a, _consts[160]))
	if u == v {
		goto a
	}
	goto j
f:
	if l2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if A == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if B != h {
		goto c
	}
	if l2 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn9614(m, l1, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
c:
	p = 24
	f = f + p
	i = i - p
	goto g
k:
	n = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	d = Fn10596(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(D)
	goto a
l:
	base.MemoryCopy(m, o, n, d)
	goto m
}
func Fn9926(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, c, d, k, l, y, z, A, B, n, C, D, o, E, F int32
	var G, f, p, q, e, r, H, I, J, K, L, N, O, s, P, Q int32
	var t, u, g, v, h, w, R, i, S, T int32
	var U int64
	_ = F
	j = 0
	x = m.G0
	c = x - 192
	m.G0 = c
	d = j
	k = -1
	l = j
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 1 {
		goto d
	}
	e = d
	r = l
e:
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = 1
	*(*int32)(unsafe.Add(a, _consts[165])) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	m.StepsLeft = b - 1
	Fn4455(m)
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
	m.G0 = c + 192
	m.StepsLeft = b
	return
a:
	Q = int32(m.ExcTag)
	U = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Q == 0 {
		goto g
	}
	m.ExcPending = 1
h:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 180
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 184
	m.StepsLeft = b - 1
	z = Fn709(m, y, 8626356, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[164]))
	if B != 2 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, _consts[166]))
	if D == 0 {
		goto j
	}
	F = 12716144
	G = *(*int32)(unsafe.Add(a, _consts[165]))
	f = c + 16
	*(*int32)(unsafe.Add(a, _consts[165])) = f
	p = c + 12
	q = 0
	if 0|base.B2i32(p == q) == q {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	n = 0
	m.StepsLeft = b - 1
	Fn4470(m, n, 8532919, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	o = 0
	m.StepsLeft = b - 1
	Fn4470(m, o, 8471724, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	e = G
	r = 0
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	H = *(*int32)(unsafe.Add(a, uint32(c)+184))
	I = *(*int32)(unsafe.Add(a, uint32(c)+180))
	J = *(*int32)(unsafe.Add(a, _consts[166]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, 12724756, H, I)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[165])) = e
	if L != 0 {
		goto m
	}
	O = 1
	*(*uint8)(unsafe.Add(a, _consts[167])) = uint8(O)
	s = 3
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	goto b
m:
	s = 2
	goto n
g:
	t = int32(U)
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	v = c + 12
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(w == h)|base.B2i32(v == h) == h {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if i != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn10404(m, g, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R == v {
		goto r
	}
	i = 0
s:
	goto p
r:
	i = w
	goto s
q:
	S = *(*int32)(unsafe.Add(a, uint32(c)+188))
	d = S
	k = i
	l = u
	goto c
}
func Fn9927(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, z, c, d, k, l, A, B, C, n, D, E, o, F, G, p int32
	var H, q, I, J, f, r, s, e, t, K, L, N, O, u, P, Q int32
	var v, w, g, x, h, y, R, i, S, T int32
	var U int64
	_ = I
	j = 0
	z = m.G0
	c = z - 192
	m.G0 = c
	d = j
	k = -1
	l = j
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 1 {
		goto d
	}
	e = d
	t = l
e:
	if t == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = 1
	*(*int32)(unsafe.Add(a, _consts[165])) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	m.StepsLeft = b - 1
	Fn4455(m)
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
	m.G0 = c + 192
	m.StepsLeft = b
	return
a:
	Q = int32(m.ExcTag)
	U = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Q == 0 {
		goto g
	}
	m.ExcPending = 1
h:
	m.StepsLeft = b
	return
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 0 {
		goto i
	}
j:
	C = *(*int32)(unsafe.Add(a, _consts[164]))
	if C != 2 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, _consts[166]))
	if E == 0 {
		goto l
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	if G == 0 {
		goto m
	}
	q = 0
	*(*uint8)(unsafe.Add(a, _consts[167])) = uint8(q)
	I = 12716144
	J = *(*int32)(unsafe.Add(a, _consts[165]))
	f = c + 16
	*(*int32)(unsafe.Add(a, _consts[165])) = f
	r = c + 12
	s = 0
	if 0|base.B2i32(r == s) == s {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	n = 0
	m.StepsLeft = b - 1
	Fn4470(m, n, 8532919, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	o = 0
	m.StepsLeft = b - 1
	Fn4470(m, o, 8471724, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	p = 0
	m.StepsLeft = b - 1
	Fn10345(m, p, 2, 8501832, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	e = J
	t = q
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	K = *(*int32)(unsafe.Add(a, _consts[166]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32) int32)(m, 12724756)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[165])) = e
	if N != 0 {
		goto p
	}
	u = 3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto b
p:
	u = 2
	goto q
g:
	v = int32(U)
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	x = c + 12
	h = 0
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if base.B2i32(y == h)|base.B2i32(x == h) == h {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if i != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn10404(m, g, w)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R == x {
		goto u
	}
	i = 0
v:
	goto s
u:
	i = y
	goto v
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)+188))
	d = S
	k = i
	l = w
	goto c
}
func Fn9962(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, f, z, A, B, C, j, D, E, F, G, k, H, d, I int32
	var J, K, L, N, O, P, Q, R, S, T, g int32
	var U, V, l, n, o, h, e, p, q, i, r, s, t, u, v, w int64
	var x, W, X int64
	_ = R
	y = m.G0
	c = y - 48
	m.G0 = c
	f = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	z = *(*int32)(unsafe.Add(a, _consts[168]))
	if z == 0 {
		goto e
	}
f:
	if l0 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[170]))
	if B <= 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[171])))
	if C == 0 {
		goto g
	}
h:
	X = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	J = *(*int32)(unsafe.Add(a, _consts[173]))
	m.StepsLeft = b - 1
	K = Fn1697(m, c+8, 0, J-1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[170]))
	if K < N {
		goto d
	}
	g = f
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return g
e:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	if A&1 == 0 {
		g = f
		goto b
	}
	goto f
d:
	O = *(*int32)(unsafe.Add(a, _consts[174]))
	P = *(*int32)(unsafe.Add(a, _consts[175]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, 12724756, O, c+44)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g = T
	goto b
c:
	if l0 == 0 {
		g = f
		goto b
	}
	goto d
g:
	j = 16
	m.StepsLeft = b - 1
	D = Fn1513(m, c+j, j, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != -1 {
		goto i
	}
	m.StepsLeft = b - 1
	l = Fn1702(m, 12628654)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn1702(m, 12628654)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	o = l
	h = n
j:
	k = *(*int32)(unsafe.Add(a, _consts[176]))
	H = m.G0
	d = H - 16
	m.G0 = d
	e = 32
	p = 1132846948
	q = int64(uint64(h) >> (uint(e) % 64))
	i = 4294967295
	r = 2681009733
	s = h & i
	t = r * s
	u = int64(uint64(t)>>(uint(e)%64)) + r*q
	v = s*p + u&i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h*2549297995355413924 + o*4865540595714422341 + p*q + int64(uint64(u)>>(uint(e)%64)) + int64(uint64(v)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(d))) = t&i | v<<(uint(e)%64)
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	x = w - 6043960321096071782
	*(*int64)(unsafe.Add(a, uint32(k))) = x
	W = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = W + base.I64_extend_i32_u(base.B2i32(uint64(x) < uint64(w))) + 5220163216168088568
	m.G0 = d + 16
	I = 1
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(I)
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	U = *(*int64)(unsafe.Add(a, uint32(c)+24))
	V = *(*int64)(unsafe.Add(a, uint32(c)+16))
	o = U
	h = V
	goto j
}
func Fn9975(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, s, t, d, j, e, u, f, v, k, w int32
	var x, y, z, h, A, g, B, C, l, D, i, E, F int32
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	p = Fn709(m, o, 8719263, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn9969(m, 8645607, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	d = *(*int32)(unsafe.Add(a, _consts[177]))
	if d != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	h = 6
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[177]))
	if g == 0 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if B&64 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if E&64 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[177])) = i
	goto b
f:
	j = d + 16
	m.StepsLeft = b - 1
	e = Fn10596(m, j)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != u {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 != 0 {
		h = 6
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	h = 262
	goto c
i:
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	k = f + 16
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(w)
	h = 262
	goto c
j:
	base.MemoryCopy(m, k, j, e)
	goto k
g:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	goto h
}
func Fn9978(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, p, g, q, r, s, t, h, e, f, u, i, j int32
	var v, c, w, x, y, z, A, B, C, k, D int32
	var E, F, G int64
	_ = z
	l = m.G0
	d = l - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	o = Fn709(m, n, 8719263, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[164]))
	if q != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9956(m, 2, 8533128)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	if g == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if s&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn9954(m, 8414182)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	h = *(*int32)(unsafe.Add(a, _consts[178]))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	i = f + 16
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(j)
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v == j {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 90194313216
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(x)
	E = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	F = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	G = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(c)+29)) = G
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	z = Fn318(m, c, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	k = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	base.MemoryCopy(m, i, h+16, e)
	goto f
}
func Fn10040(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, k, l, n, o, i, x, p, f, y, e, d int32
	var g, j, z, A, B, C, D, E, q, F, G, H, I, r, J, K int32
	var L, N, O, P, Q, R, S, T, U, h, V, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	v = Fn709(m, u, 8718440, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = k - 72
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		goto e
	}
f:
	i = 0
	m.StepsLeft = b - 1
	Fn4470(m, i, 8576524, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = i
g:
	m.StepsLeft = b - 1
	f = Fn10029(m, l, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(k-68)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto i
	}
	if g == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if J != 9 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+60))
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, d, 0, K)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = O
j:
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if V&64 != 0 {
		goto l
	}
	s = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		p = o
		goto g
	}
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	if g == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z != 9 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+60))
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, d, 0, A)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = D
n:
	if r == -1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	q = 0
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, d, f, q, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = H
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+60))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, f, 0, Q)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = T
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	s = 6
	goto m
}
func Fn10172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, b, e, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, f, x, y, z, A, B, C, D, E, F, G, H, I int32
	var g, J, K int64
	_ = C
	d = 0
	h = m.G0
	b = h - 144
	m.G0 = b
	e = b + 88
	base.MemoryFill(m, e, d, int32(48))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 140
	m.StepsLeft = c - 1
	k = Fn704(m, i, 8719320, b+32)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 60
	m.StepsLeft = c - 1
	t = Fn704(m, r, 8626562, b+16)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 56
	m.StepsLeft = c - 1
	G = Fn709(m, E, 8389194, b)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn678(m, 2, 8509765, 0)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o - 280
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = q
	J = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = K
	goto b
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+140))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w - 280
	f = 0
	m.StepsLeft = c - 1
	Fn10345(m, f, 8192, 8670045, f)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.StepsLeft = c - 1
	C = Fn10168(m, 2, A, B, l2)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, B, d, g, C, D, n, E, F, G, H, I, e, o, J, K int32
	var p, L, q, N, O, P, h, i, j, Q, r, s, t, u, k, R int32
	var c, S, T, v, U, V, w, W, X, x, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, y, ai, aj, ak, al, am, an, z, A, ao, ap, aq int32
	var ar, as, f int32
	l = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	g = -1
	if base.B2i32(l0 == l)|base.B2i32(l2 == l) != 0 {
		f = g
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if C == 0 {
		f = g
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if D == 0 {
		f = g
		goto b
	}
	if l3 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	n = Fn5022(m, 8443007)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
	e = n
f:
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = e
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if o == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(b, uint32(o)))
	K = *(*int32)(unsafe.Add(b, uint32(J)))
	p = K
h:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = p
	L = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	q = Fn5316(m, L, d+4)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q != 0 {
		goto i
	}
	if e == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(b, _consts[115]))
	m.StepsLeft = a - 1
	c = m.T0[R].(func(*base.Module, int32) int32)(m, 12)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	m.StepsLeft = a - 1
	v = Fn5022(m, l3)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = v
	if v == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if w == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(b, uint32(w)))
	X = *(*int32)(unsafe.Add(b, uint32(W)))
	x = X
m:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = x
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Z = Fn5323(m, Y, c)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn10251(m, l0, 2, 8760198)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a - 1
	m.T0[ad].(func(*base.Module, int32))(m, ac)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
n:
	af = *(*int32)(unsafe.Add(b, uint32(c)))
	ag = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a - 1
	m.T0[ag].(func(*base.Module, int32))(m, af)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = c
o:
	ai = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a - 1
	m.T0[ai].(func(*base.Module, int32))(m, y)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = g
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return f
c:
	if l1 != 0 {
		goto p
	}
	z = 0
q:
	m.StepsLeft = a - 1
	A = Fn5036(m, z, l2)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ap = Fn10265(m, l0, A)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a - 1
	m.T0[ar].(func(*base.Module, int32))(m, A)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		f = ap
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	F = Fn5036(m, n, 8665135)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn5036(m, F, l1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
	goto f
g:
	p = 0
	goto h
i:
	O = *(*int32)(unsafe.Add(b, _consts[116]))
	m.StepsLeft = a - 1
	m.T0[O].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(q)+4))
	if h != l3 {
		goto r
	}
s:
	u = 0
t:
	k = u
d:
	if k != 0 {
		f = g
		goto b
	}
	goto c
r:
	if h == 0 {
		goto u
	}
	if l3 == 0 {
		goto v
	}
	i = h
	j = l3
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = Q - r
	if s != 0 {
		u = s
		goto t
	}
	t = 1
	if r != 0 {
		i = i + t
		j = j + t
		goto w
	}
	goto s
u:
	k = -1
	goto d
v:
	k = 1
	goto d
j:
	m.StepsLeft = a - 1
	Fn10251(m, l0, 2, 8760198)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = e
	goto o
k:
	m.StepsLeft = a - 1
	Fn10251(m, l0, 2, 8760198)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
l:
	x = 0
	goto m
p:
	m.StepsLeft = a - 1
	ak = Fn5022(m, l1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn5036(m, ak, 8665135)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = am
	goto q
}
func Fn10276(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, y, g, d, p, z, A, i, B, j, C, q, D, E, k, F int32
	var l, G, r, H, s, I, t, u, J, K, v, L, n, N, o, O int32
	var P, e, Q, R, S, T, U, V, w, W, x, X, f, Y, Z, c int32
	_, _, _ = Q, T, Y
	h = 0
	y = m.G0
	g = y - 32
	m.G0 = g
	d = -1
	if l0 == h {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	i = A
f:
	if i == 0 {
		n = h
		goto c
	}
	if i == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = B
h:
	if j == 0 {
		n = h
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch C {
	case 0, 3, 4, 5:
		n = h
		goto c
	case 1:
		t = h
		goto d
	case 2:
		goto i
	case 6:
		goto j
	default:
		c = d
	}
a:
	m.G0 = g + 32
	m.StepsLeft = b
	return c
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8760367
	f = 0
	m.StepsLeft = b - 1
	Y = Fn5494(m, f, f, f, X, f, 25, 1, 3, f, f, f, f, f, 8461360, g+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	c = d
	goto a
c:
	N = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	o = m.T0[N].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 25769803776
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	T = Fn5323(m, S, o)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	w = Fn5291(m, V, 8614366)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if w < 0 {
		goto l
	}
	x = w + n
m:
	c = x
	goto a
e:
	i = 0
	goto f
g:
	j = 0
	goto h
d:
	m.StepsLeft = b - 1
	u = Fn10259(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if u < 0 {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	v = Fn5291(m, K, 8664280)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if v < 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 3
	n = t + u + v
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = E
o:
	if k == 0 {
		c = d
		goto a
	}
	if k == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = F
q:
	if l == 0 {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if G != 2 {
		c = d
		goto a
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	s = Fn5260(m, H, r, l0+28)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if s < 0 {
		c = d
		goto a
	}
	t = s
	goto d
n:
	k = 0
	goto o
p:
	l = 0
	goto q
b:
	m.StepsLeft = b
	return 0
k:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g))) = 8760325
	e = 0
	m.StepsLeft = b - 1
	Q = Fn5494(m, e, e, e, P, e, 25, 2, 3, e, e, e, e, e, 8461360, g)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	c = d
	goto a
l:
	x = -1
	goto m
}
func Fn10293(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, u, v, w, j, x, y, z, A, e, k, B, C, l, D int32
	var E, F, n, G, H, g, I, o, J, p, K, q, L, N, h, O int32
	var i, P, r, Q, s, R, f, t int32
	d = m.G0
	c = d + -64
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	w = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if v == 8 {
		goto d
	}
	j = 0
e:
	m.StepsLeft = b - 1
	x = Fn710(m, u, j, 8437582, d+-48)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	e = *(*int32)(unsafe.Add(a, uint32(A-8)))
	if e == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	l = 0
	m.StepsLeft = b - 1
	D = Fn10729(m, C, l, l)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g = -1
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	o = Fn10265(m, e, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o < 0 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn10266(m, e, H)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if base.B2i32(e == 0)|base.B2i32(p < 0) != 0 {
		f = g
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	h = N
i:
	if h == 0 {
		f = g
		goto b
	}
	if h == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = O
k:
	if i == 0 {
		f = g
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if P != 2 {
		f = g
		goto b
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	s = Fn5260(m, Q, r, e+28)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if s < 0 {
		f = g
		goto b
	}
	f = o + p + s
b:
	if f == -1 {
		goto l
	}
	t = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	j = l0 + 16
	goto e
a:
	m.StepsLeft = b
	return
f:
	k = 0
	m.StepsLeft = b - 1
	Fn4470(m, k, 8424944, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8553626
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	if E == 8 {
		goto n
	}
	n = 2
o:
	m.StepsLeft = b - 1
	Fn679(m, n, 8500683, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
n:
	n = 1
	goto o
h:
	h = 0
	goto i
j:
	i = 0
	goto k
l:
	t = 2
	goto m
}
func Fn10299(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, c, v, w, x, k, y, z, A, B, e, l, C, D, n int32
	var E, F, G, o, H, p, g, I, J, K, L, h, i, N, q, O int32
	var r, s, P, f, t, u int32
	j = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[183]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if w == 8 {
		goto d
	}
	k = j
e:
	m.StepsLeft = b - 1
	y = Fn710(m, v, k, 8718310, d+-48)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if e == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	n = 0
	m.StepsLeft = b - 1
	E = Fn10729(m, D, n, n)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if g == 0 {
		goto h
	}
	h = -1
	m.StepsLeft = b - 1
	i = Fn10269(m, e, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if i == -1 {
		f = h
		goto c
	}
	if g != 0 {
		goto i
	}
	r = i
j:
	m.StepsLeft = b - 1
	s = Fn10255(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if s == -1 {
		f = h
		goto c
	}
	f = s + r
c:
	t = f
k:
	if t == -1 {
		goto l
	}
	u = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	k = l0 + 16
	goto e
a:
	m.StepsLeft = b
	return
f:
	l = 0
	m.StepsLeft = b - 1
	Fn4470(m, l, 8424944, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8553041
	G = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	if F == 8 {
		goto n
	}
	o = 2
o:
	m.StepsLeft = b - 1
	Fn679(m, o, 8500683, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
n:
	o = 1
	goto o
h:
	m.StepsLeft = b - 1
	I = Fn10269(m, e, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto p
	}
	m.StepsLeft = b - 1
	K = Fn10255(m, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = K
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	m.StepsLeft = b - 1
	q = Fn10266(m, e, g)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q == -1 {
		f = h
		goto c
	}
	r = q + i
	goto j
l:
	u = 2
	goto m
}
func Fn10414(m *base.Module, l0 int32, l1 int64, l2 int32) {
	c := m.StepsLeft
	a := m.M
	var K, b, i, l, L, e, N, n, o, p int32
	var q, f, r, s, j, t, u, v, g, w, x, y, z, A, B, O int64
	var C, D, E, h, d, F, k, G, H, I, J, P, Q int64
	K = m.G0
	b = K - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if l1|int64(-9223372036854775807-1) == 0 {
		goto a
	}
	if uint64(l1) < 2 {
		goto b
	}
	i = 16
	l = b + i
	L = m.G0
	e = L - i
	m.G0 = e
	N = m.G0
	n = N - i
	m.G0 = n
	q = 3087900671
	f = 3671234140
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(f) {
		goto d
	}
	j = f
e:
	t = -4 - j*-1266874889709551616
	u = 4000000000
	v = base.I64_div_u_s(t, u)
	g = v
	w = t - v*u
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 4294967295 < uint64(g) {
		goto g
	}
	z = g
h:
	A = z + j<<32
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	B = 9223372036
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	o = 16
	m.G0 = n + o
	*(*int64)(unsafe.Add(a, uint32(l))) = A
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = B
	m.G0 = e + o
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	D = 0
	if C == D {
		goto i
	}
	p = base.B2i32(uint64(C) < uint64(D))
j:
	if p != 0 {
		goto a
	}
b:
	E = 1000000000
	h = 0
	d = 32
	F = int64(uint64(l1) >> (uint(d) % 64))
	k = 4294967295
	G = l1 & k
	H = G * E
	I = int64(uint64(H)>>(uint(d)%64)) + G*h
	J = E*F + I&k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h + h*l1 + F*h + int64(uint64(I)>>(uint(d)%64)) + int64(uint64(J)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = H&k | J<<(uint(d)%64)
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
d:
	r = f - 1
	s = q + 4000000000
	if uint64(s) < 4294967296 {
		q = s
		f = r
		goto c
	}
	j = r
	goto e
g:
	x = g - 1
	y = w + 4000000000
	if uint64(y) < 4294967296 {
		g = x
		w = y
		goto f
	}
	z = x
	goto h
i:
	p = base.B2i32(uint64(O) < uint64(l1))
	goto j
}
func Fn10507(m *base.Module, l0 float64, l1 float64) float64 {
	j := m.M
	var A, B, r, C int64
	var s, D, h, k, E, F, p, l, q, i, n, G int32
	var e, a, t, b, H, I, Q, R, J, K, u, v, S, f, g, c float64
	var w, d, L, N, T, U, O, P, x, y, o, V, z float64
	if base.F64_eq(l1, l1)&base.F64_eq(l0, l0) == 0 {
		goto h
	}
	A = base.I64_reinterpret_f64(l1)
	s = base.I32_wrap_i64(int64(uint64(A) >> 32))
	D = base.I32_wrap_i64(A)
	if s-1072693248|D == 0 {
		goto i
	}
	F = int32(uint32(s)>>30) & 2
	r = base.I64_reinterpret_f64(l0)
	p = F | base.I32_wrap_i64(int64(uint64(r)>>63))
	l = base.I32_wrap_i64(int64(uint64(r)>>32)) & 2147483647
	if l|base.I32_wrap_i64(r) == 0 {
		goto j
	}
	q = s & 2147483647
	if q|D == 0 {
		goto k
	}
	if q == 2146435072 {
		goto l
	}
	if base.B2i32(l != 2146435072)&base.B2i32(uint32(l) <= uint32(q+67108864)) == 0 {
		goto m
	}
	if F != 0 {
		goto n
	}
o:
	f = base.F64_abs(base.F64_div(l0, l1))
	C = base.I64_reinterpret_f64(f)
	i = base.I32_wrap_i64(int64(uint64(C)>>32)) & 2147483647
	if 1141899264 <= uint32(i) {
		goto p
	}
	if uint32(i) <= 1071382527 {
		goto q
	}
	g = base.F64_abs(f)
	if uint32(i) <= 1072889855 {
		goto r
	}
	if uint32(i) <= 1073971199 {
		goto s
	}
	c = base.F64_div(float64(-1), g)
	n = 3
a:
	w = base.F64_mul(c, c)
	d = base.F64_mul(w, w)
	L = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	N = base.F64_mul(w, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(i) <= 1071382527 {
		goto t
	}
	G = n << 3
	T = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[184])))
	U = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[185])))
	O = base.F64_sub(T, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(L, N)), U), c))
	if C < 0 {
		goto u
	}
	P = O
v:
	x = P
c:
	y = x
d:
	o = y
w:
	switch p - 1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
		z = o
	}
e:
	return z
h:
	return base.F64_add(l0, l1)
i:
	B = base.I64_reinterpret_f64(l0)
	h = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	if 1141899264 <= uint32(h) {
		goto A
	}
	if uint32(h) <= 1071382527 {
		goto B
	}
	e = base.F64_abs(l0)
	if uint32(h) <= 1072889855 {
		goto C
	}
	if uint32(h) <= 1073971199 {
		goto D
	}
	a = base.F64_div(float64(-1), e)
	k = 3
b:
	t = base.F64_mul(a, a)
	b = base.F64_mul(t, t)
	H = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	I = base.F64_mul(t, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(h) <= 1071382527 {
		goto E
	}
	E = k << 3
	Q = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[184])))
	R = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[185])))
	J = base.F64_sub(Q, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(H, I)), R), a))
	if B < 0 {
		goto F
	}
	K = J
G:
	u = K
f:
	v = u
g:
	return v
A:
	if base.F64_ne(l0, l0) != 0 {
		u = l0
		goto f
	}
	v = base.F64_copysign(float64(1.5707963267948966), l0)
	goto g
B:
	if 1044381696 <= uint32(h) {
		a = l0
		k = -1
		goto b
	}
	u = l0
	goto f
C:
	if !(uint32(h) <= 1072037887) {
		a = base.F64_div(base.F64_add(e, float64(-1)), base.F64_add(e, float64(1)))
		k = 1
		goto b
	}
	a = base.F64_div(base.F64_add(base.F64_add(e, e), float64(-1)), base.F64_add(e, float64(2)))
	k = 0
	goto b
D:
	a = base.F64_div(base.F64_add(e, float64(-1.5)), base.F64_add(base.F64_mul(e, float64(1.5)), float64(1)))
	k = 2
	goto b
E:
	v = base.F64_sub(a, base.F64_mul(a, base.F64_add(H, I)))
	goto g
F:
	K = base.F64_neg(J)
	goto G
j:
	switch p - 2 {
	case 0:
		goto H
	case 1:
	default:
		z = l0
		goto e
	}
	return float64(-3.141592653589793)
H:
	return float64(3.141592653589793)
k:
	return base.F64_copysign(float64(1.5707963267948966), l0)
I:
	V = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[186])))
	z = V
	goto e
l:
	if l != 2146435072 {
		goto I
	}
	S = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[187])))
	return S
m:
	return base.F64_copysign(float64(1.5707963267948966), l0)
n:
	if uint32(l+67108864) < uint32(q) {
		o = float64(0)
		goto w
	}
	goto o
p:
	if base.F64_ne(f, f) != 0 {
		x = f
		goto c
	}
	y = base.F64_copysign(float64(1.5707963267948966), f)
	goto d
q:
	if 1044381696 <= uint32(i) {
		c = f
		n = -1
		goto a
	}
	x = f
	goto c
r:
	if !(uint32(i) <= 1072037887) {
		c = base.F64_div(base.F64_add(g, float64(-1)), base.F64_add(g, float64(1)))
		n = 1
		goto a
	}
	c = base.F64_div(base.F64_add(base.F64_add(g, g), float64(-1)), base.F64_add(g, float64(2)))
	n = 0
	goto a
s:
	c = base.F64_div(base.F64_add(g, float64(-1.5)), base.F64_add(base.F64_mul(g, float64(1.5)), float64(1)))
	n = 2
	goto a
t:
	y = base.F64_sub(c, base.F64_mul(c, base.F64_add(L, N)))
	goto d
u:
	P = base.F64_neg(O)
	goto v
z:
	return base.F64_add(base.F64_add(o, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
y:
	return base.F64_sub(float64(3.141592653589793), base.F64_add(o, float64(-1.2246467991473532e-16)))
x:
	return base.F64_neg(o)
}
func Fn10642(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, G, d, f, H, g, I, J, p, q, K, r, h, L, N, s int32
	var t, O, u, i, P, Q, v, R, S, j, w, x, y, T, U, e int32
	var z, V, W, k, X, Y, A, B, l, n, o, C, D, E, F, Z int32
	c = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto g
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn689(m, g, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		A = g
		B = p
		goto d
	}
	r = q
i:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn689(m, h, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t == 0 {
		A = h
		B = s
		goto d
	}
	u = t
k:
	if f == 2 {
		e = c
		goto b
	}
	i = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto l
	}
	v = 3
	m.StepsLeft = b - 1
	R = Fn696(m, i, d+12, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto e
	}
	l = i
	n = v
	o = 0
f:
	C = o
	D = l
	E = n
	F = 9
m:
	m.StepsLeft = b - 1
	Fn672(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = c
		E = c
		F = 1
		goto m
	}
a:
	m.StepsLeft = b
	return
d:
	l = A
	n = B
	o = 4
	goto f
h:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	r = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	u = N
	goto k
b:
	m.StepsLeft = b - 1
	z = Fn8721(m, e, 4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	k = Fn8727(m, r, u, z, W, l2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(k) <= 4294967279 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn8728(m, k)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	if f != 4 {
		e = c
		goto b
	}
	j = l0 + 96
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if w != 6 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	e = U
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	goto e
o:
	if w == 1 {
		e = c
		goto b
	}
	x = 4
	m.StepsLeft = b - 1
	y = Fn689(m, j, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if y != 0 {
		e = y
		goto b
	}
	l = j
	n = x
	o = 5
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto c
}
func Fn10643(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, G, d, f, H, g, I, J, p, q, K, r, h, L, N, s int32
	var t, O, u, i, P, Q, v, R, S, j, w, x, y, T, U, e int32
	var z, V, W, k, X, Y, A, B, l, n, o, C, D, E, F, Z int32
	c = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-5) <= 4294967292 {
		goto g
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto h
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn689(m, g, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		A = g
		B = p
		goto d
	}
	r = q
i:
	h = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto j
	}
	s = 2
	m.StepsLeft = b - 1
	t = Fn689(m, h, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t == 0 {
		A = h
		B = s
		goto d
	}
	u = t
k:
	if f == 2 {
		e = c
		goto b
	}
	i = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto l
	}
	v = 3
	m.StepsLeft = b - 1
	R = Fn696(m, i, d+12, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto e
	}
	l = i
	n = v
	o = 0
f:
	C = o
	D = l
	E = n
	F = 9
m:
	m.StepsLeft = b - 1
	Fn672(m, F, E, 0, C, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn671(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		C = 0
		D = c
		E = c
		F = 1
		goto m
	}
a:
	m.StepsLeft = b
	return
d:
	l = A
	n = B
	o = 4
	goto f
h:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	r = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	u = N
	goto k
b:
	m.StepsLeft = b - 1
	z = Fn8721(m, e, 4)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	k = Fn8733(m, l2, r, u, W, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(k) <= 4294967279 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn8728(m, k)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	if f != 4 {
		e = c
		goto b
	}
	j = l0 + 96
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if w != 6 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	e = U
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	goto e
o:
	if w == 1 {
		e = c
		goto b
	}
	x = 4
	m.StepsLeft = b - 1
	y = Fn689(m, j, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if y != 0 {
		e = y
		goto b
	}
	l = j
	n = x
	o = 5
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto c
}
func Fn10655(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, g, d, s, c, l, t, u, v, n, w, x, h, y, f int32
	var z, A, B, o, C, D, E, F, j, G, e, k, H, I, J, i int32
	var K, L, N, O, P, Q, R, p, S, T int32
	_, _ = N, P
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = m.G0
	c = s - 48
	m.G0 = c
	l = d - 16
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(t) {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n != 0 {
		h = n
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn4383(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
c:
	y = *(*int32)(unsafe.Add(a, uint32(h)+24))
	m.StepsLeft = b - 1
	f = Fn4508(m, y+3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4571(m, f, h, 303)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 4
	B = *(*int32)(unsafe.Add(a, uint32(d-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	o = c + 32
	m.StepsLeft = b - 1
	Fn8813(m, g, 8446207, 5, f, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E&1 | 2
	m.StepsLeft = b - 1
	Fn8813(m, g, 8580837, 11, f, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	e = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(e) < uint32(H) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn8813(m, g, 8480554, 4, f, c+16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.G0 = c + 48
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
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
e:
	m.StepsLeft = b - 1
	u = Fn4381(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = u
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(k)+28))
	i = I + J*e
	K = *(*int32)(unsafe.Add(a, _consts[188]))
	if K == g {
		goto h
	}
	m.StepsLeft = b - 1
	P = Fn4553(m, j, e, i)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if R == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = S + 1
b:
	e = e + 1
	goto f
h:
	m.StepsLeft = b - 1
	Fn9299(m, c, i, 3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn4553(m, j, e, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
