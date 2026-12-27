package p83

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p77"
	"math"
	"unsafe"
)

func Fn303(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	d = Fn393(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn393(m, l0, l1)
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
	Fn4496(m, 64, r, q, 8793061, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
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
	K = Fn245(m, J, 8685108, 20, 0)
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
	Fn4496(m, 8192, u, t, 8705356, c+32)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
c:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn4496(m, 64, o, n, 8680505, c+16)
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
func Fn476(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn708(m, l, b+32, b+12, b+8)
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
	Fn673(m, r, t, s, q, p)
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
	Fn709(m, b+12)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if E == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, _consts[1]))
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
	H = Fn416(m, 13689856, 13689808)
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
	*(*int32)(unsafe.Add(a, _consts[1])) = v
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[3])) = K
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[2])) = h
	if v&65280 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	goto b
e:
	k = 1
	m.StepsLeft = c - 1
	Fn672(m, k, k)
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
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	goto b
}
func Fn760(m *base.Module, l0 int32) {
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
	Fn4604(m, 13593540, 3, d+12)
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
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	Fn4604(m, v, 158, e+12)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = e + 16
	h = *(*int32)(unsafe.Add(a, _consts[5]))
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
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn4593(m, D, c)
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
	Fn317(m, O, 2)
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
	Fn753(m, o, -1, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn4604(m, V, 262, l0)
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
func Fn767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[7]))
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
	P = Fn5014(m, w)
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
	Fn4774(m, l, 8502275)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[9]))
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
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Y = Fn4571(m, X, e, f)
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
	Fn4966(m, e)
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
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if ae&1 == 0 {
		k = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn150(m, l2, e)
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
	H = Fn5014(m, p)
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
	F = Fn4964(m, p)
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(t+i))) = uint8(K)
	i = i + 1
	goto n
f:
	m.StepsLeft = b - 1
	N = Fn4964(m, w)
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
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(z+j))) = uint8(S)
	j = j + 1
	goto h
k:
	k = -1
	goto b
}
func Fn805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn18442(m, s, l1, l2, t)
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
	Fn3160(m, o, 7, q, q, q, X, Y)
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
	u = *(*int32)(unsafe.Add(a, _consts[12]))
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
	y = Fn18392(m, f+8, 1, l)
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
	A = *(*int32)(unsafe.Add(a, _consts[12]))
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
	C = Fn829(m, i, B, B)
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
	Fn3093(m, l0, 0, 2, 1, 54, 8510629, g)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, C)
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
func Fn878(m *base.Module, l0 int32, l1 int32) {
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
	V = Fn4568(m, g)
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
	Fn878(m, x, aD)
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
	aw = Fn4588(m, l0, e, d)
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
	ag = Fn18572(m, j+16, c+16, G)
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
	ab = Fn4520(m, c)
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
	if l0 != 13689448 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar != 7 {
		goto k
	}
	u = c + 16
	v = 8797371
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
	as = Fn4572(m, l0, c, d)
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
func Fn944(m *base.Module, l0 int32, l1 int64) int64 {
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
	t = c*48 + 9061792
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
func Fn1023(m *base.Module, l0 int32, l1 int32) {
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
	Z = Fn697(m, k, f+12, 1)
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
	Fn680(m, v, 8896230, 0)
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
	Fn673(m, x, z, A, A, y)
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
	c = Fn1011(m, l1)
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
	aj = Fn1012(m, c)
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
	Fn672(m, t, t)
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
	Fn1007(m, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1044(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, h, i, x, n, c, y, o, z, e, j, p, q, k, r, s int32
	var f, g, d, l, t, A, u, B, C, D, E, F, G, H int32
	var I, v int64
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = w
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if 245 < uint32((i-58)&255) {
		goto b
	}
	switch i - 43 {
	case 0, 2:
		goto b
	case 1:
		goto c
	default:
	}
	if i != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn1039(m, l0, 519, 8771704)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	v = 0
g:
	m.StepsLeft = a
	return v
h:
	m.StepsLeft = a - 1
	c = Fn5022(m, 1, l2+2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 43
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(o)
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	e = z
	j = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	switch p - 43 {
	case 0:
		r = j
		goto e
	default:
	case 2:
		goto j
	}
	f = e
	g = p
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 246 <= uint32((g-58)&255) {
		goto l
	}
	if g != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1039(m, l0, 519, 8771704)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
b:
	goto h
c:
	n = h + 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	h = n
	goto f
a:
	m.StepsLeft = a
	return 0
e:
	s = e + 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = s
	e = s
	j = r
	goto i
j:
	q = 43
	if j&255 == q {
		goto n
	}
	k = q
o:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(k)
	r = k
	goto e
n:
	k = 45
	goto o
p:
	*(*int32)(unsafe.Add(b, _consts[12])) = 0
	m.StepsLeft = a - 1
	I = Fn18567(m, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, _consts[12]))
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 68 {
		v = I
		goto g
	}
	m.StepsLeft = a - 1
	Fn1039(m, l0, 550, 8684478)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
l:
	d = 1
	l = g
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(9 < uint32((l-48)&255))|base.B2i32(uint32(l2) <= uint32(d-1)) != 0 {
		goto p
	}
	t = f + d
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	*(*uint8)(unsafe.Add(b, uint32(d+c))) = uint8(l)
	A = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	d = d + 1
	l = A
	goto q
m:
	u = f + 1
	*(*int32)(unsafe.Add(b, uint32(l1))) = u
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	f = u
	g = B
	goto k
}
func Fn1061(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn1145(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4536(m, l1, 8650164, 4)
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
	j = Fn4536(m, l1, 8660432, 13)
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
	h = Fn4536(m, l1, 8667785, 8)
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
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	if s != 0 {
		goto e
	}
	t = 9423492
f:
	m.StepsLeft = b - 1
	u = Fn1107(m, L+16, t)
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
	O = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	P = Fn719(m, f, O)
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
	U = Fn1129(m, S, w+v, T, x, f, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4682(m, f)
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
	e = Fn4534(m, n+o, D, 8952340, 1, p+o, E)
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
	i = Fn1129(m, G, e+16, H, k, k, k)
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
	Fn4966(m, e)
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
	Fn18598(m, e)
	a = m.M
	b = m.StepsLeft
	c = i
	goto a
e:
	t = s
	goto f
}
func Fn1182(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn697(m, h, c+12, l)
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
	D = Fn697(m, i, c+8, n)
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
	H = Fn697(m, j, c+4, o)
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
	L = Fn697(m, k, c, p)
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
	Fn673(m, s, r, t, t, q)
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
	u = Fn1071(m, P)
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
	Fn1181(m, c+16, R, S, T, U)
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
	Fn672(m, 2, 4)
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
func Fn1266(m *base.Module, l0 int32, l1 int32) {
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
	Fn672(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn673(m, 1, k, k, k, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	R = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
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
	Fn4683(m, j+8)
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
	Fn4683(m, i+8)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 6
	N = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn4683(m, f+8)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn18585(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn5014(m, g&-8+24)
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
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	w = *(*int32)(unsafe.Add(a, _consts[17]))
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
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
	A = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if A != 0 {
		l = v
		e = q
		goto e
	}
	x = v
	o = 8993003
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
	Fn783(m, f, o)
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
	Fn781(m, i)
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
	Fn779(m, j, d)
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
func Fn1269(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn697(m, d, c+12, k)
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
	Fn673(m, l, o, p, p, n)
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
	v = *(*int32)(unsafe.Add(a, _consts[19]))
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if D != 1 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if E&1 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[17]))
	if q != 0 {
		goto k
	}
	f = 0
l:
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	if f != 0 {
		goto m
	}
	r = 0
	m.StepsLeft = b - 1
	Fn18325(m, r, 2, 8437013, r)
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
	Fn672(m, 0, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	if I != 0 {
		goto o
	}
	t = e
p:
	L = 13597340
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = t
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
	Fn18325(m, 0, 2, 8911921, c)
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
	Fn18325(m, s, 2, 8456808, s)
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
func Fn1434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	n = Fn18585(m, l0)
	a = m.M
	b = m.StepsLeft
	if l == 47 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[24]))
	i = *(*int32)(unsafe.Add(a, _consts[25]))
	if c == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	E = Fn18585(m, i)
	a = m.M
	b = m.StepsLeft
	if 4096 < uint32(E+1) {
		goto h
	}
	m.StepsLeft = b - 1
	F = Fn18579(m, c, i)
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
	Q = Fn5023(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = Q
	m.StepsLeft = b - 1
	S = Fn18585(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = S
	m.StepsLeft = b - 1
	T = Fn1422(m, c+4104, l0, l4)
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
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	m.StepsLeft = b - 1
	aa = Fn5024(m, Y, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	y = ac
	z = aa
m:
	m.StepsLeft = b - 1
	Fn4966(m, y)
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
	p = Fn18581(m, i)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		q = p
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 48
	f = 0
	goto d
h:
	*(*int32)(unsafe.Add(a, _consts[12])) = 68
	f = 0
	goto d
j:
	G = m.G0
	j = G - 16
	m.G0 = j
	m.StepsLeft = b - 1
	r = Fn18422(m, l0, j+12, 30490332, 30490336, 1)
	a = m.M
	b = m.StepsLeft
	s = -1
	if r == s {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	I = Fn18417(m, r, H, 67108864)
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
	*(*int32)(unsafe.Add(a, _consts[12])) = 44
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
	K = Fn5024(m, l0, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = K
u:
	m.StepsLeft = b - 1
	N = Fn18407(m, k)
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
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	m.StepsLeft = b - 1
	Fn4966(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = e
	goto c
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	w = 4095
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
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
func Fn1530(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, q, t, 0, s, r)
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
	Fn672(m, o, o)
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
	Q = Fn528(m, u, u, 8456311, c - -64)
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
	Fn718(m, e, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[27]))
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
	ac = Fn528(m, z, z, 8456311, c)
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
	aj = Fn528(m, A, A, 8456311, c+48)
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
	aF = Fn528(m, G, G, 8456311, c+32)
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
	av = Fn528(m, F, F, 8456311, c+16)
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
func Fn1569(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn697(m, g, d+12, l)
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
	Fn673(m, p, n, q, q, o)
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
	Fn18325(m, 0, 2, 8718796, d)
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
	Fn672(m, j, j)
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
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	if r != 0 {
		goto j
	}
	s = 30490640
	*(*int32)(unsafe.Add(a, _consts[28])) = s
	t = s
k:
	m.StepsLeft = b - 1
	h = Fn18486(m, c, t)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	e = Fn18585(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5014(m, e&-8+24)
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
func Fn1607(m *base.Module, l0 int32, l1 int32) {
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
	aw = Fn690(m, Y, av)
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
	ay = Fn690(m, Z, ax)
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
	Fn673(m, aE, aD, 0, aC, aB)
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
	Fn672(m, au, au)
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
func Fn1612(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	w = Fn703(m, e, 1)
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
	Fn678(m, 1, 4, e)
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
	Fn4682(m, H)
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
	y = Fn703(m, b, 2)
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
	Fn678(m, 2, 4, b)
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
	Fn4682(m, u)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1757(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = *(*int32)(unsafe.Add(b, _consts[28]))
	if U == 0 {
		*(*int32)(unsafe.Add(b, _consts[28])) = 30490640
	} else {
	}
	m.StepsLeft = a - 1
	V = Fn18578(m, l, r)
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
func Fn1804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn680(m, l1, 8748014, u)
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
	E = Fn4756(m, i, l2, l3)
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
	f = *(*int32)(unsafe.Add(a, _consts[29]))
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
	B = Fn3230(m, k, l1)
	a = m.M
	b = m.StepsLeft
	l = B
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	n = 0
	m.StepsLeft = b - 1
	Fn18325(m, n, 2, 8896265, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[27]))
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
	A = Fn3224(m, f)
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
	g = *(*int32)(unsafe.Add(a, _consts[29]))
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
	O = Fn3230(m, q, l1)
	a = m.M
	b = m.StepsLeft
	r = O
u:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	s = 0
	m.StepsLeft = b - 1
	Fn18325(m, s, 2, 8735615, d+16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[27]))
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
	N = Fn3224(m, g)
	a = m.M
	b = m.StepsLeft
	q = N
	goto t
f:
	t = 0
	m.StepsLeft = b - 1
	Fn680(m, l1, 8748052, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	c = t
	goto a
}
func Fn2089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, ac, f, n, c, ad, r, B, s, ae, t, C, u, af, I, v int32
	var D, w, ag, J, g, h, o, K, ah, x, E, ai, L, N, O, P int32
	var F, Q, G, j, k, y, R, aj, S, T, U, ak, V, z, al, am int32
	var an, ao, A, ap, H, W, aq, ar, i, as, X, Y, at, p, au, av int32
	var aw, Z, ax, l, ay, az, aA, aa, aB, q, aC, ab, aD, d int32
	e = 0
	ac = m.G0
	f = ac - 32
	m.G0 = f
	n = l0 + 16
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.B2i32(n&3 == e)|base.B2i32(c == e) == e {
		goto i
	}
	g = n
	h = c
	o = base.B2i32(c != e)
d:
	if o == 0 {
		goto f
	}
	K = 0
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(K == ah)|base.B2i32(uint32(h) < 4) == K {
		goto j
	}
	Q = g
	G = h
k:
	if G == 0 {
		goto f
	}
	j = Q
	k = G
c:
	y = j
	R = k
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if 0 == aj {
		goto m
	}
	S = 1
	T = R - S
	if T != 0 {
		y = y + S
		R = T
		goto l
	}
f:
	U = 0
n:
	if U != 0 {
		goto o
	}
	V = 12
	if l1 == 0 {
		H = V
		goto e
	}
	m.StepsLeft = a - 1
	z = Fn4536(m, l1, 8421892, 4)
	b = m.M
	a = m.StepsLeft
	if z == 0 {
		H = V
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(z)+8)))
	if al == 4 {
		goto p
	}
	m.StepsLeft = a - 1
	an = Fn4695(m, z, 0)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = an
q:
	if 4294967267 < uint32(A-32) {
		H = A
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = A
	m.StepsLeft = a - 1
	Fn4509(m, 8760210, f+16)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = e
b:
	m.G0 = f + 32
	m.StepsLeft = a
	return d
i:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ad == 0 {
		goto r
	}
	r = c - 1
	B = 0
	s = l0 + 17
	if base.B2i32(s&3 == B)|base.B2i32(r == B) != 0 {
		g = s
		h = r
		o = base.B2i32(r != B)
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if ae == 0 {
		j = s
		k = r
		goto c
	}
	t = c - 2
	C = 0
	u = l0 + 18
	if base.B2i32(u&3 == C)|base.B2i32(t == C) != 0 {
		g = u
		h = t
		o = base.B2i32(t != C)
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if af == 0 {
		j = u
		k = t
		goto c
	}
	I = 3
	v = c - I
	D = 0
	w = l0 + 19
	if base.B2i32(w&I == D)|base.B2i32(v == D) != 0 {
		g = w
		h = v
		o = base.B2i32(v != D)
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if ag == 0 {
		j = w
		k = v
		goto c
	}
	J = c - 4
	g = l0 + 20
	h = J
	o = base.B2i32(J != 0)
	goto d
r:
	j = n
	k = c
	goto c
j:
	x = g
	E = h
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = *(*int32)(unsafe.Add(b, uint32(x)))
	L = ai ^ 0
	N = -2139062144
	if (16843008-L|L)&N != N {
		j = x
		k = E
		goto c
	}
	O = 4
	P = x + O
	F = E - O
	if 3 < uint32(F) {
		x = P
		E = F
		goto s
	}
	Q = P
	G = F
	goto k
m:
	U = y
	goto n
o:
	m.StepsLeft = a - 1
	Fn4509(m, 8530910, 0)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak == 0 {
		d = e
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	*(*int32)(unsafe.Add(b, uint32(f))) = H
	W = f + 22
	m.StepsLeft = a - 1
	aq = Fn885(m, W, 10, 8932136, f)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn2090(m, 22, l1)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if i == 0 {
		d = e
		goto b
	}
	X = i + 16
	Y = *(*int32)(unsafe.Add(b, uint32(i)+12))
	at = 0
	*(*uint8)(unsafe.Add(b, uint32(X+Y))) = uint8(at)
	m.StepsLeft = a - 1
	p = Fn4533(m, W, aq, X, Y)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	if av&64 != 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(b, uint32(i)))
	Z = aw - 1
	*(*int32)(unsafe.Add(b, uint32(i))) = Z
	if Z != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4966(m, i)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
g:
	m.StepsLeft = a - 1
	l = Fn2065(m, n, p+16)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(p)+4)))
	if az&64 != 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(b, uint32(p)))
	aa = aA - 1
	*(*int32)(unsafe.Add(b, uint32(p))) = aa
	if aa != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4966(m, p)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	q = 0
	if l == q {
		d = q
		goto b
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if 12 < uint32(aC) {
		goto t
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if ab&64 != 0 {
		d = q
		goto b
	}
	if ab&128 != 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn4966(m, l)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = q
	goto b
p:
	am = *(*int32)(unsafe.Add(b, uint32(z)))
	A = am
	goto q
t:
	d = l
	goto b
u:
	m.StepsLeft = a - 1
	Fn18598(m, l)
	b = m.M
	a = m.StepsLeft
	d = q
	goto b
}
func Fn2138(m *base.Module, l0 int32, l1 int32) {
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
	K = Fn697(m, j, c+12, s)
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
	Fn673(m, k, o, 0, n, l)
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
	Z = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[30])))
	D = Z
k:
	E = D + g
	m.StepsLeft = b - 1
	e = Fn18585(m, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5014(m, e&-8+24)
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
	Fn672(m, r, 2)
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
	w = Fn694(m, v, u)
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
	Q = 13683752
	R = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if R&4 != 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, _consts[32]))
	V = *(*int32)(unsafe.Add(a, _consts[33]))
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
	S = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(S) <= uint32(d) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[32]))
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
func Fn2140(m *base.Module, l0 int32, l1 int32) int32 {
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
	W = Fn3174(m, l0, I, I)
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
	f = Fn3170(m, l0, q, q, q)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(b, _consts[35]))
	if Z != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	g = Fn5023(m, f)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8
	m.StepsLeft = a - 1
	ab = Fn18556(m, f, 8587786, c)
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
	*(*int32)(unsafe.Add(b, _consts[12])) = 0
	m.StepsLeft = a - 1
	h = Fn18569(m, ad+f, c+12, 10)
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
	ah = *(*int32)(unsafe.Add(b, _consts[12]))
	if ah|base.B2i32(h <= 0) != 0 {
		j = e
		k = d
		goto b
	}
	m.StepsLeft = a - 1
	ai = Fn18585(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	J = Fn18573(m, g, 95, ai+1)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		goto l
	}
	i = g
m:
	r = int32(*(*uint8)(unsafe.Add(b, _consts[36])))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(r == 0)|base.B2i32(r != K) != 0 {
		v = r
		w = K
		goto d
	}
	s = 8614804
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
	Fn4966(m, g)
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
	Fn4966(m, f)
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
	G = Fn5022(m, 1, 24)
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
	Fn4966(m, f)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, g)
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
	x = int32(*(*uint8)(unsafe.Add(b, _consts[37])))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if base.B2i32(x == 0)|base.B2i32(x != N) != 0 {
		B = x
		C = N
		goto f
	}
	y = 8448585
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
func Fn2211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn2209(m, i, l4, c+16)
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
	e = Fn18585(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5014(m, e&-8+24)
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
	d = Fn4990(m)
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
	w = Fn3242(m, v, d, c - -64, 2, c+32)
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
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	h = -1
	m.StepsLeft = b - 1
	Fn4682(m, c+32)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, c+16)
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
	Fn2203(m, G, l3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
i:
	m.StepsLeft = b - 1
	Fn4682(m, c - -64)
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
	Fn3092(m, l0, l4, 8, 2, 1, 39, 8944284, c)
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
func Fn2213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn2209(m, i, l3, e+-48)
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
	f = Fn18585(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn5014(m, f&-8+24)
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
	c = Fn4989(m)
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
	u = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	v = int32(*(*uint16)(unsafe.Add(a, _consts[39])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(v)
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	x = Fn3242(m, w, c, e+-16, 1, e+-32)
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
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4682(m, e+-32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, e+-48)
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
	Fn4682(m, e+-16)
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
	Fn3092(m, l0, l3, 8, 2, 1, 39, 8944491, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	goto c
}
func Fn2333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, h, i, n, o, p, q, r, s, e, f, t, u, v, w int32
	var x, y, z, A, B, C, d, g, D, E, F, G, H, j, I, J int32
	var K, L, N, k int32
	_, _, _, _ = r, B, G, K
	l = m.G0
	c = l - 176
	m.G0 = c
	h = c + 92
	base.MemoryFill(m, h, int32(0), int32(84))
	m.StepsLeft = a - 1
	i = Fn2284(m, h, l0, l0+l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if i != 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	w = Fn2261(m, c+92)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+132))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+136))
	if base.B2i32(g == 0)|base.B2i32(d == g) != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	D = Fn2318(m, d, g-d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != -1 {
		goto c
	}
	if l4 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, _consts[40]))
	m.StepsLeft = a - 1
	G = Fn507(m, F, 8684269, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn2285(m, c+92)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
h:
	m.G0 = c + 176
	m.StepsLeft = a
	return k
i:
	J = *(*int32)(unsafe.Add(b, _consts[41]))
	m.StepsLeft = a - 1
	K = Fn507(m, J, 8813924, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	o = Fn2316(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o|l4 != 0 {
		goto b
	}
	if i != 1 {
		goto i
	}
	q = *(*int32)(unsafe.Add(b, _consts[40]))
	m.StepsLeft = a - 1
	r = Fn507(m, q, 8739669, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	e = c + 8
	base.MemoryFill(m, e, int32(0), int32(84))
	f = c + 92
	m.StepsLeft = a - 1
	t = Fn2317(m, e, f, l2, l4)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn2285(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.MemoryCopy(m, f, e, int32(84))
	goto f
g:
	m.StepsLeft = a - 1
	y = Fn2316(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y|l4 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[41]))
	m.StepsLeft = a - 1
	B = Fn507(m, A, 8813924, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = a - 1
	j = Fn2319(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.MemoryCopy(m, j, c+92, int32(84))
	k = j
	goto h
}
func Fn2395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn2393(m, l0, c)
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
	E = Fn2396(m, l0, l1)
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
	h = Fn2358(m, o, r)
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
	Fn2388(m, w, w+k, v, u+k)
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
	Fn2388(m, t, t+4, e, l1)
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
func Fn2478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = 13112560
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
	o = 13046256
	p = -15486
	goto d
m:
	o = 13044368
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
	k = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[42])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[43])))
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
	I = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[42])))
	if uint32(b) < uint32(I) {
		h = n
		e = c
		goto c
	}
	t = I
	u = n
	goto f
n:
	ac = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[42])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[42])))
	if uint32(ad) <= uint32(b) {
		e = c
		i = l
		goto c
	}
	t = k
	u = c
	goto f
}
func Fn2647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	x = Fn2631(m, c, 22)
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
func Fn2655(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = Fn2684(m, g, c-g, l1)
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
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(o&15)+uint32(_consts[44]))))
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
func Fn2666(m *base.Module, l0 int32) int32 {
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
	o = Fn4540(m)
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
	D = Fn2664(m, o, 25, 8993003, d+-20)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8428735
	f = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if f != 0 {
		goto d
	}
	p = 8993003
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	if f != 0 {
		goto f
	}
	q = 8993003
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	if f != 0 {
		goto h
	}
	r = 8993003
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	F = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	s = Fn528(m, F, 0, 8503873, d+-48)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+16))
	t = d + -16
	m.StepsLeft = b - 1
	Fn790(m, H, s, 8473968, 6, t)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, t)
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
	h = Fn4540(m)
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
	v = Fn2664(m, h, 26, 8993003, d+-20)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8428735
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if e != 0 {
		goto j
	}
	i = 8993003
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if e != 0 {
		goto l
	}
	j = 8993003
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	if e != 0 {
		goto n
	}
	k = 8993003
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	x = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	l = Fn528(m, x, 0, 8503873, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = d + -16
	m.StepsLeft = b - 1
	Fn790(m, z, l, 8473968, 6, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, n)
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
	i = 8924623
	goto k
l:
	j = e
	goto m
n:
	k = 8924471
	goto o
d:
	p = 8924623
	goto e
f:
	q = f
	goto g
h:
	r = 8924471
	goto i
}
func Fn2864(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn690(m, d, h)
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
	l = Fn690(m, e, k)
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
	Fn673(m, p, r, 0, s, q)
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
	v = Fn18466(m, j+u, t+u, c)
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
	H = Fn4540(m)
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
	Fn722(m, l1, 8763546, 6, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn722(m, l1, 8577606, 6, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn722(m, l1, 8516004, 7, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn722(m, l1, 8408365, 7, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn722(m, l1, 8557064, 6, S)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn722(m, l1, 8542192, 7, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn722(m, l1, 8408247, 7, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn722(m, l1, 8408239, 7, Y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn727(m, l1, 8734183, 8, v)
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
	Fn672(m, g, g)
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
func Fn2961(m *base.Module, l0 int32, l1 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn673(m, h, g, 0, j, i)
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
	Fn3085(m)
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
	T = Fn3164(m, s, 7, w, c+8)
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
	Fn3088(m, s)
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
	Fn672(m, k, k)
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
	J = Fn697(m, f, d+12, u)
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
	D = *(*int32)(unsafe.Add(a, _consts[46]))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D == E {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[47]))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F == G {
		goto e
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8701848, 0)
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
	Fn680(m, 2, 8799575, 0)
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
func Fn2985(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn690(m, g, k)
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
	Fn673(m, o, p, 0, q, n)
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
	f = Fn4538(m, 13601900, r)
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
	e = Fn5014(m, d&-8+24)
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
	C = Fn4540(m)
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
	Fn2986(m, E, l1)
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
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[48])))
	u = I
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	G = *(*int32)(unsafe.Add(a, _consts[18]))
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
func Fn2995(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn710(m, v, 8903359, b)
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
	if y == 13690272 {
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
	C = Fn5017(m, p, 16, q)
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
	n = Fn4999(m)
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
	J = Fn2996(m, b+32)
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
func Fn3107(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn690(m, g, u)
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
	Fn673(m, n, k, 0, l, j)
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
	c = Fn1595(m, A, z, D, D)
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
	F = Fn18365(m, t+E, c+E, d+12, 5)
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
	Fn4966(m, c)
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
	Fn672(m, o, o)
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
	U = Fn18585(m, A)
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
	Q = Fn18585(m, f+s)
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
	q = Fn690(m, e, p)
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
	aa = Fn18407(m, F)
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
func Fn3147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[49]))) = v
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[50]))) = H
	m.StepsLeft = a - 1
	w = Fn18392(m, c+65544, v, u)
	b = m.M
	a = m.StepsLeft
	I = int32(*(*int16)(unsafe.Add(b, uint32(c)+uint32(_consts[51]))))
	if 0 < w {
		goto i
	}
	k = w
j:
	if k != -1 {
		goto k
	}
	J = *(*int32)(unsafe.Add(b, _consts[12]))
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
	q = Fn18410(m, K, e+8, 1, e+4)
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
	*(*int32)(unsafe.Add(b, _consts[12])) = z
	g = -1
	goto n
u:
	z = 8
	goto v
o:
	O = *(*int32)(unsafe.Add(b, _consts[12]))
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
	s = Fn18412(m, P, f+8, 1, f+4)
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
	*(*int32)(unsafe.Add(b, _consts[12])) = A
	h = -1
	goto x
A:
	A = 8
	goto B
y:
	S = *(*int32)(unsafe.Add(b, _consts[12]))
	if S == 27 {
		goto f
	}
	goto z
r:
	B = g
	goto s
}
func Fn3453(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn3442(m, l0, l1, d, c)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3328(m, l0, x)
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
	Fn4966(m, R)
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
	N = Fn4769(m, e, f)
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
func Fn3454(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn3442(m, l0, l1, d, c)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn3328(m, l0, x)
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
	Fn4966(m, R)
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
	N = Fn4769(m, e, f)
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
func Fn3541(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn4704(m, g)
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
	Fn3305(m, j, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		e = 13689280
		goto g
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn3305(m, n, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	g = 13689280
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
	Fn4966(m, c)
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
func Fn3642(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4681(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[27]))
	if L != 0 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if O != 1 {
		f = e
		goto e
	}
	o = e
r:
	m.StepsLeft = b - 1
	P = Fn3328(m, l0, o)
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
	r = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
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
	y = Fn4722(m, c)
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
	Fn4698(m, 18)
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
func Fn3645(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4681(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[27]))
	if L != 0 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if O != 1 {
		f = e
		goto e
	}
	o = e
r:
	m.StepsLeft = b - 1
	P = Fn3328(m, l0, o)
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
	r = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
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
	y = Fn4722(m, c)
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
	Fn4698(m, 18)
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
func Fn3647(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[27]))
	if I != 0 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if K != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	L = Fn3328(m, l0, l)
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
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
	x = Fn4722(m, c)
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
	Fn4698(m, 18)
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
func Fn3650(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[27]))
	if I != 0 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if K != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	L = Fn3328(m, l0, l)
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
	p = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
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
	x = Fn4722(m, c)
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
	Fn4698(m, 18)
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
func Fn3707(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4990(m)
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
	Fn4681(m, G)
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
	Fn5010(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3709(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4990(m)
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
	Fn3299(m, l0)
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
func Fn3850(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4707(m, i)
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
	Fn4966(m, d)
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
	Fn4681(m, S)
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
	J = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn5010(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3930(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn4707(m, i)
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
	Fn4966(m, e)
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
	Fn3305(m, l, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		x = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
		p = x
		i = 13689280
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
	L = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn5010(m, h)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3965(m *base.Module, l0 int32, l1 int32) int32 {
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
		v = 8599186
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
	U = Fn668(m, k)
	a = m.M
	b = m.StepsLeft
	h = U
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.StepsLeft = b - 1
	Fn4507(m, 8580928, d)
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
	Fn4461(m, c, ae, i)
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
	Fn3299(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[27]))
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
	v = 8641412
	goto f
m:
	h = 8654103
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
	Fn4505(m, 0, 8791659, d+16)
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
func Fn4082(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3299(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3523(m, f, e, l1, l0)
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
	Fn3305(m, n, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = 13689280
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
	Fn4074(m, g, i, c, l1, l0)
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
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	h = Fn4704(m, e)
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
	Fn3639(m, j, t, l1, l0)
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
func Fn4119(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[27]))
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
	y = Fn4722(m, c)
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
	Fn4698(m, 18)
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
	K = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if K != 1 {
		o = n
		goto o
	}
	m.StepsLeft = b - 1
	L = Fn3328(m, l0, n)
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
func Fn4186(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn3303(m, q, l, 1, l1, l0)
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
	Fn3304(m, 0, c, d, t)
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
	u = *(*int32)(unsafe.Add(a, _consts[54]))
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
	R = Fn4427(m, Q, g)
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
	Fn3271(m, d, 8400959)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
i:
	i = 13689280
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
	L = Fn3234(m)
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
func Fn4449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3240(m, r, l0, e, c+16, f, f, f, f)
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
	Fn4665(m, l0)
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
	Fn4682(m, c+16)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn4404(m, l0)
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
	Fn5010(m, d)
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
	Fn4505(m, 0, 8643585, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4504(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, k, l, i, j, n, t, c, e, o, u, p, v, f, q, w int32
	var r, x, d, y, z, A, B, C, g, D, s, E, F, G int32
	h = 0
	k = *(*int32)(unsafe.Add(a, _consts[55]))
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
	n = *(*int32)(unsafe.Add(a, _consts[56]))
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
	Fn4966(m, e)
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
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, _consts[57]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c&-2097152)))
	if d == B {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4963(m, 8726264)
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
	Fn4966(m, n)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, _consts[56])) = 0
		*(*int64)(unsafe.Add(a, _consts[55])) = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn18598(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	m.StepsLeft = b - 1
	Fn18598(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
e:
	G = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn4963(m, 8910559)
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
func Fn4680(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, j, t, f, h, u, k, l, n, c, v, w, x, y, z int32
	var A, B, C, o, D, p, E, q, r, i, F, d, G, H, I, J int32
	var K, L int32
	var g int64
	e = *(*int32)(unsafe.Add(a, _consts[58]))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(s)
	j = *(*int32)(unsafe.Add(a, _consts[60]))
	t = *(*int32)(unsafe.Add(a, _consts[61]))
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
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(i)
	F = m.G0
	d = F - 32
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(e)+184))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = i
	H = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = i
	J = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = J
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	m.StepsLeft = b - 1
	Fn272(m, d)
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
	Fn4665(m, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, _consts[63]))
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
	*(*int32)(unsafe.Add(a, _consts[60])) = f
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
	C = *(*int32)(unsafe.Add(a, _consts[58]))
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
func Fn4905(m *base.Module) {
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
	f = *(*int32)(unsafe.Add(a, _consts[64]))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ab != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8563077, 0)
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
	af = *(*int32)(unsafe.Add(a, _consts[65]))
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
	V = 8521366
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
	W = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[8]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[8]))))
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
	ao = Fn4797(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	m.StepsLeft = b - 1
	Fn4501(m, 64, 8583816, c)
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
	Z = *(*int32)(unsafe.Add(a, _consts[64]))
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[8]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[8]))))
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
	Q = 8520772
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
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[8]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[8]))))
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
func Fn4938(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[66]))
	if t == 1 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, _consts[67]))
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
	*(*int32)(unsafe.Add(a, _consts[66])) = 0
	m.StepsLeft = b - 1
	u = Fn4870(m, l1)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	v = Fn4869(m, l1)
	a = m.M
	b = m.StepsLeft
	i = v
m:
	if i != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4850(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
o:
	j = 1
	*(*int32)(unsafe.Add(a, _consts[66])) = j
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
	l = *(*int32)(unsafe.Add(a, _consts[67]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if G&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	J = Fn4989(m)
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
	L = Fn4588(m, l, l1, c+32)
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
	w = Fn4865(m, l0, l1, l2, 0)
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
	C = Fn4867(m, c+8, 167, l0, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
r:
	m.StepsLeft = b - 1
	A = Fn4812(m, c+8, 167, l0, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto g
s:
	m.StepsLeft = b - 1
	H = Fn4964(m, 24)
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
func Fn4951(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = 8429259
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[8]))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[8]))))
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
	Z = Fn591(m, Y)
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
	af = Fn584(m, 549, ae, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	x = af
e:
	m.StepsLeft = b - 1
	ah = Fn596(m, v, x)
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
func Fn5142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn5148(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5196(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = *(*int32)(unsafe.Add(b, _consts[68]))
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
	r = Fn18585(m, l0)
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
func Fn5197(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = Fn5196(m, h, t)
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
	x = Fn5057(m, w, c-w)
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
	z = *(*int32)(unsafe.Add(a, _consts[69]))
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
	C = Fn5057(m, h, t)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	i = C
	goto r
s:
	G = *(*int32)(unsafe.Add(a, _consts[69]))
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
func Fn5260(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn5256(m, e+8, l1, 1)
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
	Fn5259(m, l1)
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
	Fn5259(m, l1)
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
	O = Fn5262(m, l1, 10657832, 0, 1, g)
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
	t = Fn5262(m, l1, 10657824, 0, l, g)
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
	q = Fn5262(m, l1, 10657816, 0, k, g)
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
func Fn5488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn5465(m, l0, l2, k, 0)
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
	F = Fn5445(m, l0, l1, l2, l3)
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
	Fn5431(m, c)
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
	D = Fn5382(m, d, l3)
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
	r = *(*int32)(unsafe.Add(a, _consts[68]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10697384
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3
	m.StepsLeft = b - 1
	l = Fn5058(m, l3)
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
	u = *(*int32)(unsafe.Add(a, _consts[70]))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[71]))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[71]))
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
	Fn5389(m, z, d)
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
	Fn5436(m, n)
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
func Fn5740(m *base.Module, l0 int32) int32 {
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
	al = Fn5740(m, I)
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
	aW = Fn5740(m, P)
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
	aF = Fn5740(m, L)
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
	V = Fn5740(m, F)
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
	ae = Fn5740(m, H)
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
	ab = Fn5740(m, G)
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
	bd = Fn5740(m, bc)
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
	au = Fn5740(m, K)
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
	ar = Fn5740(m, J)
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
	bp = Fn5740(m, bo)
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
	aO = Fn5740(m, O)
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
	aL = Fn5740(m, N)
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
	bH = Fn5740(m, bG)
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
	a5 = Fn5740(m, R)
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
	a2 = Fn5740(m, Q)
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
	bT = Fn5740(m, bS)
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
func Fn6105(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = 10633524
	if uint32(l0) <= 65535 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, _consts[72]))
	u = 0
	if base.B2i32(j == u)|base.B2i32(j <= u) != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, _consts[73]))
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
	d = *(*int32)(unsafe.Add(b, _consts[74]))
	s = 0
	if base.B2i32(d == s)|base.B2i32(d <= s) != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(b, _consts[75]))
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
func Fn6227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn5313(m, 3041, h, d+8, h)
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
	Fn5349(m, i, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	w = Fn5304(m, i)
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
	D = Fn5303(m, i)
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
	P = *(*int32)(unsafe.Add(a, _consts[18]))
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
	B = Fn5303(m, i)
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
	Fn4966(m, j)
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
	k = Fn5019(m, c, 1, f, 24)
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
	g = Fn5014(m, f&-8+24)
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
func Fn6431(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, e, c, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, f, Q, R, d, S int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11740(m, g, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	Fn11740(m, l0, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	c = e
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	if i != 0 {
		goto h
	}
i:
	k = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if k != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if n != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(b, uint32(c)+60))
	if p != 0 {
		goto n
	}
o:
	r = *(*int32)(unsafe.Add(b, uint32(c)+80))
	if r != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(b, uint32(c)+100))
	if t != 0 {
		goto r
	}
s:
	v = *(*int32)(unsafe.Add(b, uint32(c)+120))
	if v != 0 {
		goto t
	}
u:
	x = *(*int32)(unsafe.Add(b, uint32(c)+140))
	if x != 0 {
		goto v
	}
w:
	z = *(*int32)(unsafe.Add(b, uint32(c)+160))
	if z != 0 {
		goto x
	}
y:
	B = *(*int32)(unsafe.Add(b, uint32(c)+180))
	if B != 0 {
		goto z
	}
A:
	D = *(*int32)(unsafe.Add(b, uint32(c)+200))
	if D != 0 {
		goto B
	}
C:
	F = *(*int32)(unsafe.Add(b, uint32(c)+220))
	if F != 0 {
		goto D
	}
E:
	H = *(*int32)(unsafe.Add(b, uint32(c)+240))
	if H != 0 {
		goto F
	}
G:
	J = *(*int32)(unsafe.Add(b, uint32(c)+260))
	if J != 0 {
		goto H
	}
I:
	L = *(*int32)(unsafe.Add(b, uint32(c)+280))
	if L != 0 {
		goto J
	}
K:
	O = *(*int32)(unsafe.Add(b, uint32(c)+300))
	if O != 0 {
		goto L
	}
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	Q = *(*int32)(unsafe.Add(b, uint32(f)+324))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = Q
	m.StepsLeft = a - 1
	Fn11740(m, f, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	if d != 0 {
		c = d
		goto g
	}
	goto f
h:
	m.StepsLeft = a - 1
	Fn6496(m, c)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = a - 1
	Fn6496(m, c+20)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = a - 1
	Fn6496(m, c+40)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn6496(m, c+60)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = a - 1
	Fn6496(m, c+80)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto q
r:
	m.StepsLeft = a - 1
	Fn6496(m, c+100)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto s
t:
	m.StepsLeft = a - 1
	Fn6496(m, c+120)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto u
v:
	m.StepsLeft = a - 1
	Fn6496(m, c+140)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto w
x:
	m.StepsLeft = a - 1
	Fn6496(m, c+160)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto y
z:
	m.StepsLeft = a - 1
	Fn6496(m, c+180)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto A
B:
	m.StepsLeft = a - 1
	Fn6496(m, c+200)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto C
D:
	m.StepsLeft = a - 1
	Fn6496(m, c+220)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto E
F:
	m.StepsLeft = a - 1
	Fn6496(m, c+240)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto G
H:
	m.StepsLeft = a - 1
	Fn6496(m, c+260)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto I
J:
	m.StepsLeft = a - 1
	Fn6496(m, c+280)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto K
L:
	m.StepsLeft = a - 1
	Fn6496(m, c+300)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, h, u, Y, Z, v, aa, ab, i, w, ac, ad, x, ae, af, y int64
	var o, p, q, ag, ah, z, r, A, ai, aj, B, ak, C, al, D, E int64
	var s int64
	var c, d, F, j, G, H, I, J, K, L, N, O, k, e, l, f int32
	var P, Q, R, S, g, n, T, U, V, W, X int32
	t = 0
	if l2 <= 0 {
		goto b
	}
	if 4 <= uint32(l2) {
		goto c
	}
	e = l0
	l = l1
	f = l2
	p = t
d:
	q = base.I64_extend_i32_u(l3)
	if f&1 != 0 {
		goto e
	}
	Q = e
	R = l
	r = p
	S = f
f:
	if f == 1 {
		s = r
		goto a
	}
	g = Q
	n = R
	T = S
	A = r
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	B = A + ai + aj*q
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(B)
	U = 4
	V = g + U
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	C = 32
	al = int64(*(*uint32)(unsafe.Add(a, uint32(n+U))))
	D = ak + int64(uint64(B)>>(uint(C)%64)) + al*q
	*(*uint32)(unsafe.Add(a, uint32(V))) = uint32(D)
	E = int64(uint64(D) >> (uint(C) % 64))
	W = 8
	X = T - 2
	if X != 0 {
		g = g + W
		n = n + W
		T = X
		A = E
		goto g
	}
	s = E
a:
	m.StepsLeft = b
	return base.I32_wrap_i64(s)
b:
	m.StepsLeft = b
	return 0
c:
	h = base.I64_extend_i32_u(l3)
	c = l0
	d = l1
	F = l2
	u = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	v = u + Y + Z*h
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(v)
	j = 4
	G = c + j
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(d+j))))
	i = 32
	w = aa + ab*h + int64(uint64(v)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(w)
	H = 8
	I = c + H
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(I))))
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(d+H))))
	x = ac + ad*h + int64(uint64(w)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(I))) = uint32(x)
	J = 12
	K = c + J
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	af = int64(*(*uint32)(unsafe.Add(a, uint32(d+J))))
	y = ae + af*h + int64(uint64(x)>>(uint(i)%64))
	*(*uint32)(unsafe.Add(a, uint32(K))) = uint32(y)
	o = int64(uint64(y) >> (uint(i) % 64))
	L = 16
	N = c + L
	O = d + L
	k = F - j
	if uint32(j) <= uint32(k) {
		c = N
		d = O
		F = k
		u = o
		goto h
	}
	if k == 0 {
		s = o
		goto a
	}
	e = N
	l = O
	f = k
	p = o
	goto d
e:
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	z = p + ag + ah*q
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(z)
	P = 4
	Q = e + P
	R = l + P
	r = int64(uint64(z) >> 32)
	S = f - 1
	goto f
}
func Fn6743(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, f, g, j, k, d, p, q, w, x, y, e, h, z, A int32
	var B, C, D, r, E, F, G, H, I, l, J, K, L, s, N, t int32
	var O, P, Q, n, R, S, T, U, u, V, o, i int32
	_ = T
	v = m.G0
	c = v - 16
	m.G0 = c
	f = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(g) <= uint32(f) {
		goto g
	}
	j = g
h:
	if g != 0 {
		goto i
	}
	k = 22
j:
	if k < j {
		i = f
		goto b
	}
	d = j
	p = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if q != 0 {
		goto l
	}
	e = 0
m:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, h, z)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	F = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, h, E, c+12)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H != 0 {
		goto d
	}
	n = 1
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
p:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn11506(m, l0, d, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if u < 0 {
		goto q
	}
	if u != 0 {
		goto r
	}
	o = 0
s:
	if d != k {
		d = d + 1
		p = o
		goto k
	}
	i = o
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
g:
	j = f
	goto h
i:
	k = g
	goto j
l:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	x = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, w, d, c+8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = x
		goto m
	}
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn11506(m, l0, d, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	goto b
c:
	n = -1
	goto e
d:
	if e == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I == 0 {
		goto f
	}
	l = e
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32, int32, int32))(m, l0, l, h, J)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = l + 16
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N != 0 {
		l = s
		goto t
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if t == 0 {
		n = 1
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	P = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, h, O, c+12)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto p
	}
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	goto d
q:
	i = 0
	goto b
r:
	o = p
	goto s
}
func Fn6836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, c, o, F, G, H, I, p, J, K, q, f, e, L, N int32
	var O, r, s, P, Q, R, S, t, T, U, V, g, j, W, u, v int32
	var w, k, x, l, y, X, z, Y, Z, h, aa, A, B, C, D, n int32
	var i int32
	_ = U
	E = m.G0
	d = E - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G != 0 {
		goto d
	}
	if l2 != 0 {
		goto g
	}
h:
	if l0 == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	p = I
j:
	m.StepsLeft = b - 1
	J = Fn6328(m, p, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = J
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
b:
	i = 0
	goto c
d:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if l2 == q {
		goto k
	}
	f = l1
	e = l2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != 0 {
		goto m
	}
n:
	g = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f+g))))
	W = base.B2i32(j == 10)
	if j == 10 {
		v = g
		goto p
	}
	u = g + 1
	if e != u {
		g = u
		goto o
	}
	v = e
p:
	w = v + W
	if w != 0 {
		goto q
	}
	D = f
	n = e
r:
	if j == 10 {
		goto s
	}
t:
	if n != 0 {
		f = D
		e = n
		goto l
	}
	i = 1
	goto c
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if F != 0 {
		goto d
	}
	goto f
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(H == 10)
	goto h
i:
	p = 0
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	i = 1
	goto c
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N != 0 {
		goto u
	}
v:
	if l0 == 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = S
x:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8993003
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	m.StepsLeft = b - 1
	U = Fn6342(m, t, 8503683, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto n
u:
	if l0 == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = O
z:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	P = Fn18585(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn6328(m, r, s, P, d+12)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	goto v
y:
	r = 0
	goto z
w:
	t = 0
	goto x
q:
	k = f
	x = e
	l = w
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	if l0 == y {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = X
C:
	m.StepsLeft = b - 1
	Y = Fn6328(m, z, k, l, d+12)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = h + aa
	A = x - h
	B = k + h
	C = l - h
	if C != 0 {
		k = B
		x = A
		l = C
		goto A
	}
	D = B
	n = A
	goto r
B:
	z = 0
	goto C
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto t
}
func Fn7090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, f, d, n, o, u, p, v, g, h, q, w, c, x, y, i int32
	var r, j, z, A, B, C, D, e, E, k int32
	var F, G, s, H, I, t int64
	l = 0
	f = m.G0
	d = f + -64
	m.G0 = d
	n = 1
	switch l2 + n {
	case 0:
		goto f
	default:
		e = l
	case 24:
		goto g
	case 25:
		g = l2
		h = n
		goto c
	}
b:
	if l0 == e {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6418(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	k = 0
e:
	m.G0 = d - -64
	m.StepsLeft = b
	return k
c:
	if l0 == 0 {
		goto h
	}
	c = l0
i:
	m.StepsLeft = b - 1
	x = Fn6415(m, c, 0, 20)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i == 2147483647 {
		e = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h != 0 {
		goto j
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	t = 32
	*(*int64)(unsafe.Add(a, uint32(f+-16))) = base.I64_rotl(I, t)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i + 1
	B = base.I32_rem_s(j, int32(100))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_rotl(H, t)
	m.StepsLeft = b - 1
	C = Fn6348(m, r, 20, 8778516, f+-32)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	k = c
	goto e
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(v-150) < 4294967196 {
		e = l
		goto b
	}
	g = 23
	h = 0
	goto c
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	u = base.B2i32(uint32(o-150) < 4294967196)
	if uint32(o-150) < 4294967196 {
		goto k
	}
	p = 23
l:
	g = p
	h = u
	goto c
k:
	p = 24
	goto l
h:
	m.StepsLeft = b - 1
	q = Fn6417(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	c = q
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	if 2147481747 < j {
		e = c
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	s = 32
	*(*int64)(unsafe.Add(a, uint32(f+-48))) = base.I64_rotl(G, s)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1900
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_rotl(F, s)
	m.StepsLeft = b - 1
	z = Fn6348(m, r, 20, 8778490, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	k = c
	goto e
}
func Fn7146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var i, A, b, q, e, f, j, d, g, r, k, B, h, C, D, E int32
	var s, F, G, t, H, l, u, v, I, n, o, J, w, K, p, L int32
	var x, y, z, N int32
	i = 0
	if l0 == i {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if A&2 == 0 {
		goto a
	}
	b = 10745440
b:
	if l3 <= 0 {
		goto c
	}
	e = 4
	f = i
	j = i
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = e + l1
	g = l2 + f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	k = r << 16
	if uint32(l3+j) <= 2 {
		goto e
	}
	t = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+t))))
	l = 2
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g+l))))
	v = 4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(l)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(d-v))) = uint8(I)
	n = e + l1
	o = 63
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b+u&o))))
	*(*uint8)(unsafe.Add(a, uint32(n-t))) = uint8(J)
	w = H << 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(u|w)>>6)&o))))
	*(*uint8)(unsafe.Add(a, uint32(n-l))) = uint8(K)
	p = 3
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(k|w)>>12)&o))))
	*(*uint8)(unsafe.Add(a, uint32(n-p))) = uint8(L)
	x = e + v
	y = f + p
	if l3 != y {
		e = x
		f = y
		j = j - p
		goto d
	}
	z = x - 4
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(z+l1))) = uint8(N)
	m.StepsLeft = c
	return z
a:
	b = 10745520
	goto b
c:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(q)
	m.StepsLeft = c
	return q
e:
	if f == l3-2 {
		goto f
	}
	h = k
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(h)>>18)))))
	*(*uint8)(unsafe.Add(a, uint32(d-4))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(h)>>12)&63))))
	*(*uint8)(unsafe.Add(a, uint32(d-3))) = uint8(D)
	if l3-1 != f {
		goto h
	}
	s = 61
i:
	*(*uint8)(unsafe.Add(a, uint32(d-2))) = uint8(s)
	F = 61
	*(*uint8)(unsafe.Add(a, uint32(d-1))) = uint8(F)
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(G)
	m.StepsLeft = c
	return e
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	h = B<<8 | k
	goto g
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+int32(uint32(h)>>6)&63))))
	s = E
	goto i
}
func Fn7197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, r, s, t, u, v, g, w, x, h, y, z, A, B int32
	var C, D, E, d, e, i, j, F, G, H, I, J, K, k, L, N int32
	var l, n, O, P, Q, R, o, S, T, U, V, W, X, f int32
	p = m.G0
	c = p - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	r = Fn7182(m, l0, 8853428, q, l2)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	u = Fn7182(m, l0, 8853448, t, l2)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if g != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if h != 0 {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if A != 0 {
		goto h
	}
i:
	o = 1
	S = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if S == -1 {
		f = o
		goto c
	}
	m.StepsLeft = a - 1
	T = Fn6333(m, l0, l2, 128)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	*(*int32)(unsafe.Add(b, uint32(c))) = V
	m.StepsLeft = a - 1
	W = Fn6342(m, l0, 8974653, c)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 < W {
		f = o
		goto c
	}
b:
	f = 0
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	w = Fn7182(m, l0, 8853410, g, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	goto e
f:
	m.StepsLeft = a - 1
	y = Fn7182(m, l0, 8852788, h, l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	goto g
h:
	m.StepsLeft = a - 1
	B = Fn6333(m, l0, l2, 128)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	D = Fn6330(m, l0, 8853313)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		goto b
	}
	d = 0
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if uint32(d) < uint32(i) {
		goto k
	}
	m.StepsLeft = a - 1
	Q = Fn6326(m, l0, 8992977, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		goto b
	}
	goto i
k:
	j = 15
	F = base.I32_div_u_s(d, j)
	if e+F*j == 0 {
		goto l
	}
	k = i
m:
	L = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(L+d))))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = N
	l = d + 1
	if l == k {
		goto n
	}
	n = 8853619
o:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = n
	m.StepsLeft = a - 1
	O = Fn6342(m, l0, 8503687, c+16)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 0 < O {
		d = l
		e = e - 1
		goto j
	}
	goto b
l:
	m.StepsLeft = a - 1
	G = Fn6330(m, l0, 8992977)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	I = Fn6333(m, l0, l2+4, 128)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	k = K
	goto m
n:
	n = 8993003
	goto o
}
func Fn7353(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ab, b, ac, ad, ae, d, af, x, ag, ah, o, i, p, ai, y, aj int32
	var z, A, f, ak, g, B, C, D, E, F, G, H, I, J, K, L int32
	var N, al, am, l, n, q, O, h, r, an, e, j, k, s, P, Q int32
	var R, S, ao, ap int32
	var T, aq, ar, as, at, au, av, U, aw, V, ax, W, X, Y, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG, Z, aH, aI, aJ, aK, aL, aM, aN, aO int64
	var t, u, aP, aQ, aR, v, w, aa int64
	_ = ay
	ab = m.G0
	b = ab - 768
	m.G0 = b
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	ac = base.I32_wrap_i64(T) & 252
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+375)))
	ae = ad | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+375)) = uint8(ae)
	d = b + 256
	m.StepsLeft = c - 1
	Fn7342(m, d, b+320, 56)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = 0
	ag = m.G0
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	o = x - ah&1
	*(*int32)(unsafe.Add(a, uint32(ag-16)+12)) = o
	i = x
	U = 0
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = d + i
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	V = base.I64_extend_i32_u(ai&o) + (U + aw)
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(V)
	y = p + 4
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	W = 32
	X = base.I64_extend_i32_u(aj&o) + (ax + int64(uint64(V)>>(uint(W)%64)))
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(X)
	Y = int64(uint64(X) >> (uint(W) % 64))
	z = i + 8
	if z != 56 {
		i = z
		U = Y
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = 31
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A<<(uint(f)%32) | int32(uint32(ak)>>(uint(g)%32))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B<<(uint(f)%32) | int32(uint32(C)>>(uint(g)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C<<(uint(f)%32) | int32(uint32(A)>>(uint(g)%32))
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D<<(uint(f)%32) | int32(uint32(B)>>(uint(g)%32))
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E<<(uint(f)%32) | int32(uint32(D)>>(uint(g)%32))
	F = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F<<(uint(f)%32) | int32(uint32(E)>>(uint(g)%32))
	G = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G<<(uint(f)%32) | int32(uint32(F)>>(uint(g)%32))
	H = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H<<(uint(f)%32) | int32(uint32(G)>>(uint(g)%32))
	I = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = I<<(uint(f)%32) | int32(uint32(H)>>(uint(g)%32))
	J = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = J<<(uint(f)%32) | int32(uint32(I)>>(uint(g)%32))
	K = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = K<<(uint(f)%32) | int32(uint32(J)>>(uint(g)%32))
	L = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = L<<(uint(f)%32) | int32(uint32(K)>>(uint(g)%32))
	N = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = base.I32_wrap_i64(Y)<<(uint(f)%32) | int32(uint32(N)>>(uint(g)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = N<<(uint(f)%32) | int32(uint32(L)>>(uint(g)%32))
	al = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = c - 1
	Fn7345(m, b, al, d)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = b + 384
	base.MemoryCopy(m, l, b, int32(256))
	n = b + 704
	m.StepsLeft = c - 1
	Fn7329(m, n, l)
	a = m.M
	c = m.StepsLeft
	q = b + 640
	m.StepsLeft = c - 1
	ay = Fn7337(m, q, n)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn7329(m, n, q)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn7327(m, q, n, l)
	a = m.M
	c = m.StepsLeft
	az = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aG
	O = b + 512
	h = b + 448
	m.StepsLeft = c - 1
	Fn7327(m, O, b+576, h)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn7329(m, h, O)
	a = m.M
	c = m.StepsLeft
	r = 0
	Z = 0
	an = m.G0
	e = an - 80
	m.G0 = e
	aH = *(*int64)(unsafe.Add(a, uint32(h)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(h)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aO
	m.StepsLeft = c - 1
	Fn7331(m, e+16)
	a = m.M
	c = m.StepsLeft
	j = r
	k = r
	s = r
	t = Z
	u = Z
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = 7
	if base.B2i32(uint32(P) < uint32(j))|base.B2i32(uint32(P) < uint32(k)) == 0 {
		goto d
	}
	Q = j
	R = k
	v = t
	w = u
e:
	*(*uint8)(unsafe.Add(a, uint32(l0+s))) = uint8(w)
	aa = 8
	S = s + 1
	if S != 56 {
		j = Q - 8
		k = R
		s = S
		t = int64(uint64(v) >> (uint(aa) % 64))
		u = v<<56 | int64(uint64(w)>>(uint(aa)%64))
		goto c
	}
	m.G0 = e + 80
	m.StepsLeft = c - 1
	Fn6408(m, l, 256)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn6408(m, b, 256)
	a = m.M
	c = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		m.G0 = b + 768
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
d:
	aP = *(*int64)(unsafe.Add(a, uint32(e+16+k<<3)))
	m.StepsLeft = c - 1
	Fn18614(m, e, aP, 0, j)
	a = m.M
	c = m.StepsLeft
	aQ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int64)(unsafe.Add(a, uint32(e)))
	Q = j | 56
	R = k + 1
	v = aQ | t
	w = aR | u
	goto e
}
func Fn7481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, S, j, d, T, e, n, U, V, W, f, y, z, A, B, C int32
	var D, o, p, E, q, r, s, k, F, t, u, G, X, H, I, Y int32
	var J, Z, aa, K, c, ab, ac, l, ad, ae, g, h, af, ag, L, ah int32
	var ai, i, v, aj, ak, al, w, am, an, N, ao, O, P, ap, aq, ar int32
	var Q, as, at, R, au, av int32
	_, _ = am, aq
	x = 0
	if l2 == x {
		goto j
	}
	S = *(*int32)(unsafe.Add(b, uint32(l2)))
	j = S
k:
	m.StepsLeft = a - 1
	d = Fn6251(m, j)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8444710)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	R = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 524303, R, R)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn6264(m, d, 3457)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
j:
	j = -1
	goto k
a:
	m.StepsLeft = a
	return 0
l:
	if 0 < j {
		goto m
	}
n:
	m.StepsLeft = a
	return d
m:
	e = x
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 0
	if base.B2i32(l2 == n)|base.B2i32(e < n) != 0 {
		f = n
		goto f
	}
	U = *(*int32)(unsafe.Add(b, uint32(l2)))
	if U <= e {
		f = 0
		goto f
	}
	V = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	W = *(*int32)(unsafe.Add(b, uint32(V+e<<2)))
	f = W
f:
	y = *(*int32)(unsafe.Add(b, uint32(f)+4))
	z = 8528338
	m.StepsLeft = a - 1
	A = Fn18585(m, z)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	B = Fn18587(m, y, z, A)
	b = m.M
	a = m.StepsLeft
	if B != 0 {
		goto p
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(y+A))))
	D = base.B2i32(C != 46) & base.B2i32(C != 0)
q:
	if D != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if o == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	E = int32(*(*uint8)(unsafe.Add(b, _consts[79])))
	if base.B2i32(p == 0)|base.B2i32(p != E) != 0 {
		t = p
		u = E
		goto g
	}
	q = o + 1
	r = 8397814
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if k == 0 {
		t = k
		u = s
		goto g
	}
	F = 1
	if k == s {
		q = q + F
		r = r + F
		goto r
	}
	t = k
	u = s
g:
	if t-u != 0 {
		goto d
	}
	G = 127
	if l1 == 0 {
		goto s
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if X&1 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if H == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	I = Fn7453(m, H, 85)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if I < 0 {
		goto b
	}
	J = 126
	Z = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(b, uint32(Z)+56))
	m.StepsLeft = a - 1
	K = Fn7435(m, aa, I)
	b = m.M
	a = m.StepsLeft
	if K == 0 {
		goto u
	}
	m.StepsLeft = a - 1
	c = Fn7766(m, K)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if c == 0 {
		goto v
	}
	if c == 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)))
	l = ac
x:
	m.StepsLeft = a - 1
	ad = Fn6254(m, d, l)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto y
	}
	g = c
	h = 524303
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8528304)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, h, L, L)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6264(m, g, 3457)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
b:
	Q = e + 1
	if Q != j {
		e = Q
		goto o
	}
	goto n
d:
	O = 0
	m.StepsLeft = a - 1
	P = Fn7480(m, O, l1, f, O)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if P == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	aq = Fn6261(m, d, P)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
p:
	D = B
	goto q
y:
	if 0 < l {
		goto z
	}
h:
	m.StepsLeft = a - 1
	Fn6249(m, c)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
s:
	g = 0
	h = G
	goto c
t:
	g = 0
	h = G
	goto c
u:
	g = 0
	h = J
	goto c
v:
	g = 0
	h = J
	goto c
w:
	l = -1
	goto x
z:
	i = 0
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 0
	if base.B2i32(c == v)|base.B2i32(i < v) != 0 {
		w = v
		goto i
	}
	aj = *(*int32)(unsafe.Add(b, uint32(c)))
	if aj <= i {
		w = 0
		goto i
	}
	ak = *(*int32)(unsafe.Add(b, uint32(c)+4))
	al = *(*int32)(unsafe.Add(b, uint32(ak+i<<2)))
	w = al
i:
	m.StepsLeft = a - 1
	am = Fn6261(m, d, w)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	N = i + 1
	if l != N {
		i = N
		goto A
	}
	goto h
	goto h
}
func Fn7511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, w, c, x, g, h, y, d, l, z, A, B, e, i, C, D int32
	var E, o, F, G, H, I, p, q, J, j, K, L, r, N, O, P int32
	var Q, R, s, f, S, t, T, U, V, W, X, Y, Z, u, aa, ab int32
	var v, ac, n int32
	_ = G
	k = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	if l2 == k {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(l2)))
	g = x
f:
	m.StepsLeft = a - 1
	h = Fn6251(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8796089)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 524303, v, v)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = k
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return n
e:
	g = -1
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	if 0 < g {
		goto h
	}
i:
	n = h
	goto c
h:
	d = k
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(l2 == l)|base.B2i32(d < l) != 0 {
		e = l
		goto d
	}
	z = *(*int32)(unsafe.Add(b, uint32(l2)))
	if z <= d {
		e = 0
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(b, uint32(A+d<<2)))
	e = B
d:
	m.StepsLeft = a - 1
	i = Fn6587(m, 13235912)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	G = Fn6261(m, h, i)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)+4))
	p = 59
	m.StepsLeft = a - 1
	q = Fn18577(m, I, p)
	b = m.M
	a = m.StepsLeft
	J = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if J == p {
		goto l
	}
	j = 0
m:
	if j == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j + 1
	O = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = O
	P = *(*int32)(unsafe.Add(b, uint32(i)+4))
	m.StepsLeft = a - 1
	Q = Fn7480(m, P, l1, c+4, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	f = Fn6296(m, s, j-s)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn6562(m, f, 0)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = t
	if t != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8796089)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = f
	m.StepsLeft = a - 1
	Fn11734(m, 34, 119, 8504810, c)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, f, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn6264(m, h, 3490)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = 0
	goto c
o:
	m.StepsLeft = a - 1
	Fn11740(m, f, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = d + 1
	if g != u {
		d = u
		goto j
	}
	goto i
k:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8796089)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 524301, o, o)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
l:
	j = q
	goto m
n:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8796089)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 143, r, r)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, c, s, t, h, u, i, v, w, j, x, k, e, l, f, n int32
	var y, z, A, B, g, C, D, E, F, G, o, p, H, I, q, J int32
	var K, L, d int32
	r = m.G0
	c = r - 32
	m.G0 = c
	if l0 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if base.B2i32(i == 32)|base.B2i32(i == 32768) == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if k != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if o != 0 {
		goto g
	}
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400712)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 150, q, q)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400712)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 786690, h, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		d = -1
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400712)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 151, j, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = -1
	goto b
f:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if l != 0 {
		goto h
	}
	f = 8993003
i:
	n = *(*int32)(unsafe.Add(b, uint32(e)+48))
	if n == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	g = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, k, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 < g {
		d = g
		goto b
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400712)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(e)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = F
	m.StepsLeft = a - 1
	Fn11734(m, 6, 234, 8504894, c+16)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = g
	goto b
h:
	f = l
	goto i
j:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8400712)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(e)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(c))) = A
	m.StepsLeft = a - 1
	Fn11734(m, 6, 237, 8504894, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = -2
	goto b
k:
	m.StepsLeft = a - 1
	K = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
	goto b
g:
	p = *(*int32)(unsafe.Add(b, uint32(o)+48))
	if p != 0 {
		goto k
	}
	goto c
	goto c
}
func Fn7680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, v, k, w, x, y, z, A, B, e, C, f, D int32
	var E, l, n, g, F, G, o, H, h, I, J, K, L, p, i, N int32
	var q, O, P, Q, R, d int32
	var r, j int64
	_, _, _ = w, A, C
	s = m.G0
	c = s - 96
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn6310(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn6621(m, c+88, l1)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn6311(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	l = 8993003
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	if e == 258 {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	g = -1
	m.StepsLeft = b - 1
	F = Fn6342(m, l0, 8503733, c+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		d = g
		goto b
	}
	o = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= H {
		goto g
	}
	q = o
h:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+q))))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	m.StepsLeft = b - 1
	Q = Fn6342(m, l0, 8412494, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		d = g
		goto b
	}
i:
	d = 0
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b - 1
	u = Fn6330(m, l0, 8903498)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		goto j
	}
	k = 0
k:
	d = k
	goto b
a:
	m.StepsLeft = b
	return 0
j:
	k = -1
	goto k
d:
	C = base.B2i32(e == 258)
	if e == 258 {
		goto l
	}
	f = 8993003
m:
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = f
	r = *(*int64)(unsafe.Add(a, uint32(c)+88))
	if e == 258 {
		goto n
	}
	j = r
o:
	*(*int64)(unsafe.Add(a, uint32(c+72))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = j
	m.StepsLeft = b - 1
	D = Fn6342(m, l0, 8904512, c+48)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if 0 < D {
		goto i
	}
	d = -1
	goto b
l:
	f = 8903239
	goto m
n:
	j = 0 - r
	goto o
e:
	n = 8910084
	goto f
g:
	h = o
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+h))))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 58
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	m.StepsLeft = b - 1
	K = Fn6342(m, l0, 8765601, c+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		d = g
		goto b
	}
	p = 1
	i = h + p
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < N-p {
		h = i
		goto p
	}
	q = i
	goto h
}
func Fn8158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, E, F, G, q, r, H, I, s, J, K, t, u, v, L, h int32
	var w, i, N, x, j, O, e, d, P, Q, R, k, y, z, f, S int32
	var g, l, T, n, U, A, B, V, C, W, D, o, c int32
	m.StepsLeft = b - 1
	p = Fn8153(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if p <= 0 {
		c = p
		goto a
	}
	if l0 == 1 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn8153(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if s <= 0 {
		c = s
		goto a
	}
	if l0 != 8 {
		e = l3
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if K != 1 {
		e = l3
		goto c
	}
g:
	t = -2
	u = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if u == 0 {
		c = t
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v != L {
		goto h
	}
	x = l3
	j = u
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = j
	m.StepsLeft = b - 1
	O = Fn18585(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = O
	e = x
c:
	m.StepsLeft = b - 1
	d = Fn8152(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if d <= 0 {
		c = d
		goto a
	}
	switch l0 - 2 {
	case 0:
		goto j
	default:
		c = d
	case 5:
		goto k
	}
a:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
f:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if F != 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if G == -2 {
		goto m
	}
	q = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = q
	m.StepsLeft = b - 1
	r = Fn8153(m, 1, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if r <= 0 {
		c = r
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if I == 2 {
		goto g
	}
	e = l3
	goto c
l:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 50
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 40
	q = 1
	goto n
h:
	h = l3
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if w == 0 {
		c = t
		goto a
	}
	i = h + 8
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if v != N {
		h = i
		goto o
	}
	x = i
	j = w
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = -2
	c = d
	goto a
d:
	k = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = k
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y == 0 {
		o = k
		goto e
	}
	z = y
	f = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	g = S
	l = z
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	m.StepsLeft = b - 1
	n = Fn6282(m, T)
	a = m.M
	b = m.StepsLeft
	U = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	m.StepsLeft = b - 1
	A = Fn6282(m, U)
	a = m.M
	b = m.StepsLeft
	if n != A {
		C = A
		goto s
	}
	B = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if V != 0 {
		g = g + B
		l = l + B
		goto r
	}
	C = n
s:
	if n-C == 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if D != 0 {
		z = D
		f = f + 8
		goto q
	}
	o = k
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	m.StepsLeft = b
	return o
j:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if R != 1 {
		c = d
		goto a
	}
	goto d
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch Q - 1 {
	case 0:
		goto p
	case 1:
		goto d
	default:
		c = d
		goto a
	}
t:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = W
	o = 1
	goto e
}
func Fn8289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, g, c, A, i, B, l, n, o, p, C, D, E, F, G, H int32
	var j, I, q, r, J, e, K, L, N, s, t, h, O, u, P, v int32
	var Q, R, S, T, U, w, V, x, W, y, X, k, Y, Z, aa, ab int32
	var ac, ad, f, d int32
	z = m.G0
	g = z - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	i = Fn7234(m, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	n = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if n != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	ac = Fn7853(m, l4, l3, l1, i, l)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = ac
c:
	if f <= 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	d = 1
b:
	m.G0 = g + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
e:
	o = -1
	switch l - 1 {
	case 0:
	default:
		d = o
		goto b
	case 4:
		goto g
	}
	k = 0
	Y = *(*int32)(unsafe.Add(b, uint32(n)))
	m.StepsLeft = a - 1
	Z = Fn8279(m, Y, k, k, l1, g+12, l3, l4, i)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z <= 0 {
		d = k
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(g)+12))
	f = ab
	goto c
g:
	p = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if p == 0 {
		goto h
	}
	q = p
i:
	m.StepsLeft = a - 1
	r = Fn7853(m, l4, l3, q, i, 5)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r <= 0 {
		goto j
	}
	e = r - 1
	K = *(*int32)(unsafe.Add(b, uint32(c)+40))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(e+K))))
	N = *(*int32)(unsafe.Add(b, uint32(c)+24))
	s = *(*int32)(unsafe.Add(b, uint32(N)))
	switch s - 672 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	if s != 64 {
		goto n
	}
	t = 51
o:
	h = t
d:
	if L != h {
		goto p
	}
	R = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	S = Fn8576(m, R)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != e {
		goto q
	}
	y = 0
	if base.B2i32(l1 == y)|base.B2i32(e == y) != 0 {
		f = e
		goto c
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+40))
	base.MemoryCopy(m, l1, X, e)
	f = e
	goto c
h:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	m.StepsLeft = a - 1
	D = Fn7234(m, C)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(D)+20))
	m.StepsLeft = a - 1
	G = Fn6495(m, F)
	b = m.M
	a = m.StepsLeft
	H = base.I32_div_s(G+7, int32(8))
	m.StepsLeft = a - 1
	j = Fn11736(m, H, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = j
	if j == 0 {
		d = o
		goto b
	}
	q = j
	goto i
j:
	d = 0
	goto b
m:
	h = 53
	goto d
l:
	h = 54
	goto d
k:
	h = 52
	goto d
n:
	t = -1
	goto o
p:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, u, 8528160)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 100, v, v)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = u
	goto b
q:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, w, 8528160)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11734(m, 4, 143, x, x)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = w
	goto b
f:
	d = f
	goto b
}
func Fn8309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, f, c, i, n, y, o, z, A, B, j, C, d, p, q, k int32
	var e, D, r, s, E, F, t, l, u, G, H, I, J, v, K, L int32
	var N, O, g, P, Q, R, w, S, T, U, V, W, X, h int32
	_, _, _ = z, N, U
	x = m.G0
	f = x - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	i = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if i != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if B == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	j = Fn6533(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn6536(m, j, 3222, l0)
	b = m.M
	a = m.StepsLeft
	d = j
g:
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if 0 < p {
		goto h
	}
	m.StepsLeft = a - 1
	g = Fn7275(m, 0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)))
	R = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	w = Fn8296(m, g, Q, R, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6534(m, d)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if w != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn7276(m, g)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	h = 0
d:
	m.G0 = f + 16
	m.StepsLeft = a
	return h
e:
	m.StepsLeft = a - 1
	n = Fn7237(m, i)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	if i < 4 {
		goto j
	}
	o = 28
k:
	m.StepsLeft = a - 1
	z = Fn8228(m, l1, o, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		h = 1
		goto d
	}
a:
	m.StepsLeft = a
	return 0
j:
	o = 920
	goto k
f:
	d = 0
	goto g
b:
	m.StepsLeft = a - 1
	Fn6534(m, d)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
h:
	if 2 < uint32(p) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	e = Fn7275(m, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if r != 0 {
		goto l
	}
m:
	if 2047 < k {
		goto n
	}
	t = 160
o:
	if q == -1 {
		goto p
	}
	l = q
q:
	u = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if u == 1 {
		goto r
	}
	if u <= 0 {
		goto s
	}
	m.StepsLeft = a - 1
	I = Fn7260(m, 0, e+8, 1, k, l, f+12, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = I
t:
	if 0 < v {
		goto u
	}
s:
	m.StepsLeft = a - 1
	Fn7276(m, e)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
l:
	s = e + 8
	m.StepsLeft = a - 1
	E = Fn8574(m, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(s)+48)) = 0
	*(*int32)(unsafe.Add(b, uint32(s)+44)) = E
	goto m
n:
	t = 256
	goto o
p:
	l = t
	goto q
u:
	m.StepsLeft = a - 1
	Fn6534(m, d)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn8228(m, l1, 920, e)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = 1
	goto d
r:
	m.StepsLeft = a - 1
	G = Fn7261(m, 0, e+8, k, l, f+12, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = G
	goto t
i:
	m.StepsLeft = a - 1
	U = Fn8228(m, l1, 28, g)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = w
	goto d
}
func Fn8420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, n, o, p, q, r, e, s, t, u, v, f, w, x, y int32
	var z, A, B, g, C, D, E, F, h, G, i, H, I, j, J, K int32
	var k, L, N, O, l, P int32
	d = l3 + 1
	if d != 0 {
		goto i
	}
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8770340)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 147, k, k)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a
	return -2
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8770340)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 148, l, l)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
j:
	if l1 == -1 {
		goto e
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		goto f
	}
	if c&2048 != 0 {
		goto k
	}
l:
	if c&49648 != 0 {
		goto m
	}
n:
	if c&1536 != 0 {
		goto o
	}
p:
	if c&6 != 0 {
		goto q
	}
r:
	if c&12288 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if r == 0 {
		goto f
	}
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if e == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	s = Fn8237(m, l1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn8257(m, e, s)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto e
	}
	goto d
i:
	if d == 16 {
		goto j
	}
	goto c
e:
	if l2 == -1 {
		goto g
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	if B&l2 != 0 {
		goto g
	}
	goto d
f:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	x = Fn8229(m, w)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn8229(m, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if x == z {
		goto e
	}
	goto d
k:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if n != 0 {
		goto b
	}
	goto l
m:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if o != 0 {
		goto b
	}
	goto n
o:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if p != 0 {
		goto b
	}
	goto p
q:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if q != 0 {
		goto b
	}
	goto r
a:
	m.StepsLeft = a
	return 0
g:
	g = 0
	C = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn11740(m, C, 8993003, g)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	Fn11740(m, E, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+28)) = 0
	if l5 != 0 {
		goto s
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = l5
	i = 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+40)))
	I = H | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+40)) = uint8(I)
	j = i
t:
	m.StepsLeft = a
	return j
s:
	m.StepsLeft = a - 1
	h = Fn6298(m, l4, l5)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = h
	if h == 0 {
		j = g
		goto t
	}
	goto h
	goto h
}
func Fn8539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, t, e, u, v, h, w, i, x, y, z, j, A, f, B, C int32
	var k, D, E, l, g, F, G, n, H, I, o, p, J, q, K, L int32
	var r, N, O, P, Q, R, s, S, c int32
	d = 0
	t = m.G0
	e = t - 16
	m.G0 = e
	if l4 < d {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8649762)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 786690, s, s)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = d
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8649762)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 221, h, h)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		c = d
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	i = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	x = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if x == i {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(b, uint32(f)+68))
	if E != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	O = Fn8541(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
	goto b
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8649762)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 148, j, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = d
	goto b
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8649762)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 131, k, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = d
	goto b
g:
	l = *(*int32)(unsafe.Add(b, uint32(f)+88))
	if l != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8649762)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 189, n, n)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = d
	goto b
j:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+148))
	if g != 1 {
		goto k
	}
	o = 0
l:
	m.StepsLeft = a - 1
	p = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, I, l1, e+12, o+l4, l3, l4)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p == 0 {
		c = d
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if q < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = q
	c = p
	goto b
h:
	g = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if 0 < g {
		goto j
	}
	goto i
k:
	o = g
	goto l
m:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8649762)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 189, r, r)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn9012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	C := m.StepsLeft
	if C < 0 {
		C = base.StepsOut(m, C)
	}
	a := m.M
	var an, ap, b4, c, b5, aq, F, U, V, b6, ar, b7, as, b8, at, b9 int32
	var au, av, D, N, O, P, Q, ao, ca, W, X, cb, Y, z, cc, Z int32
	var cd, aa, ce, G, cf, cg, ch, ci, cj, H, ck, cl, cm, cn, co, I int32
	var cp, cq, cr, cs, ct, J, cu, ab, ac, cv, ad, A, cw, ae, cx, af int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, aw, cJ, cK, cL, cM int32
	var cN, ag, cO, ah, ai, cP, aj, B, cQ, ak, al, cR, K, am, cS, E int32
	var ax, L, cT, cU, cV, cW, cX, ay, cY, cZ, c0, c1, c2, az, c3, c4 int32
	var c5, c6, c7, aA, c8, f, b, aB, c9, aC, y, da, aD, db, aE, dc int32
	var aF, dd, aG, de, aH, df, aI, dg, aJ, dh, aK, di, aL, dj, aM, dk int32
	var aN, dl, aO, dm, aP, dn, do, dp, dq, g, dr, ds, h, e, aQ, dt int32
	var aR, du, aS, dv, aT, dw, aU, dx, aV, dy, aW, dz, aX, dA, aY, dB int32
	var aZ, dC, a0, dD, a1, dE, a2, dF, a3, dG, a4, dH, dI, dJ, dK, i int32
	var dL, d, dM, j, k, a5, dN, a6, dO, a7, dP, a8, dQ, a9, dR, ba int32
	var dS, bb, dT, bc, dU, bd, dV, be, dW, bf, dX, bg, dY, bh, dZ, bi int32
	var d0, bj, d1, d2, d3, d4, l, d5, R, d6, n, o, p, bk, d7, bl int32
	var d8, bm, d9, bn, ea, bo, eb, bp, ec, bq, ed, br, ee, bs, ef, bt int32
	var eg, bu, eh, bv, ei, bw, ej, bx, ek, by, el, em, en, eo, q, ep int32
	var S, eq, r, s, t, bz, er, bA, es, bB, et, bC, eu, bD, ev, bE int32
	var ew, bF, ex, bG, ey, bH, ez, bI, eA, bJ, eB, bK, eC, bL, eD, bM int32
	var eE, bN, eF, eG, eH, eI, u, eJ, T, eK, v, w, x, bO, eL, bP int32
	var eM, bQ, eN, bR, eO, bS, eP, bT, eQ, bU, eR, bV, eS, bW, eT, bX int32
	var eU, bY, eV, bZ, eW, b0, eX, b1, eY, b2, eZ, e0, e1, e2, e3, b3 int32
	an = 0
	base.MemoryFill(m, l0, an, int32(152))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 5
	m.StepsLeft = C - 1
	ap = Fn11736(m, 80, 8993003, an)
	a = m.M
	C = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		m.StepsLeft = C
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ap
	if ap != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 4199
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4198
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
		c = l0 + 32
		b5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
		F = 16711935
		U = 8
		V = 24
		b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
		b7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		as = *(*int32)(unsafe.Add(a, uint32(c)+4))
		b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
		at = *(*int32)(unsafe.Add(a, uint32(c)))
		b9 = *(*int32)(unsafe.Add(a, uint32(l1)+240))
		au = 1
		av = b9 >> (uint(au) % 32)
		D = l1
		N = b8 ^ (base.I32_rotr(at&F, U) | base.I32_rotr(at, V)&F)
		O = b5 ^ (base.I32_rotr(aq&F, U) | base.I32_rotr(aq, V)&F)
		P = b6 ^ (base.I32_rotr(ar&F, U) | base.I32_rotr(ar, V)&F)
		Q = b7 ^ (base.I32_rotr(as&F, U) | base.I32_rotr(as, V)&F)
		ao = av - au
		for {
			C--
			if C < 0 {
				C = base.StepsOut(m, C)
			}
			ca = *(*int32)(unsafe.Add(a, uint32(D+28)))
			W = 255
			X = 2
			cb = *(*int32)(unsafe.Add(a, uint32(P&W<<(uint(X)%32))+uint32(_consts[80])))
			Y = 6
			z = 1020
			cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(Y)%32))&z)+uint32(_consts[81])))
			Z = 14
			cd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(Z)%32))&z)+uint32(_consts[82])))
			aa = 22
			ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(aa)%32))&z)+uint32(_consts[83])))
			G = ca ^ (cb ^ (cc ^ (cd ^ ce)))
			cf = *(*int32)(unsafe.Add(a, uint32(D+24)))
			cg = *(*int32)(unsafe.Add(a, uint32(Q&W<<(uint(X)%32))+uint32(_consts[80])))
			ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(Y)%32))&z)+uint32(_consts[81])))
			ci = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(Z)%32))&z)+uint32(_consts[82])))
			cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(aa)%32))&z)+uint32(_consts[83])))
			H = cf ^ (cg ^ (ch ^ (ci ^ cj)))
			ck = *(*int32)(unsafe.Add(a, uint32(D+20)))
			cl = *(*int32)(unsafe.Add(a, uint32(N&W<<(uint(X)%32))+uint32(_consts[80])))
			cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(Y)%32))&z)+uint32(_consts[81])))
			cn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(Z)%32))&z)+uint32(_consts[82])))
			co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(aa)%32))&z)+uint32(_consts[83])))
			I = ck ^ (cl ^ (cm ^ (cn ^ co)))
			cp = *(*int32)(unsafe.Add(a, uint32(D+16)))
			cq = *(*int32)(unsafe.Add(a, uint32(O&W<<(uint(X)%32))+uint32(_consts[80])))
			cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(Y)%32))&z)+uint32(_consts[81])))
			cs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Q)>>(uint(Z)%32))&z)+uint32(_consts[82])))
			ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(aa)%32))&z)+uint32(_consts[83])))
			J = cp ^ (cq ^ (cr ^ (cs ^ ct)))
			if ao != 0 {
				cu = *(*int32)(unsafe.Add(a, uint32(D+44)))
				ab = 255
				ac = 2
				cv = *(*int32)(unsafe.Add(a, uint32(H&ab<<(uint(ac)%32))+uint32(_consts[80])))
				ad = 6
				A = 1020
				cw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(ad)%32))&A)+uint32(_consts[81])))
				ae = 14
				cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(ae)%32))&A)+uint32(_consts[82])))
				af = 22
				cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(af)%32))&A)+uint32(_consts[83])))
				cz = *(*int32)(unsafe.Add(a, uint32(D+40)))
				cA = *(*int32)(unsafe.Add(a, uint32(I&ab<<(uint(ac)%32))+uint32(_consts[80])))
				cB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(ad)%32))&A)+uint32(_consts[81])))
				cC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(ae)%32))&A)+uint32(_consts[82])))
				cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(af)%32))&A)+uint32(_consts[83])))
				cE = *(*int32)(unsafe.Add(a, uint32(D+36)))
				cF = *(*int32)(unsafe.Add(a, uint32(J&ab<<(uint(ac)%32))+uint32(_consts[80])))
				cG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(ad)%32))&A)+uint32(_consts[81])))
				cH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(ae)%32))&A)+uint32(_consts[82])))
				cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(af)%32))&A)+uint32(_consts[83])))
				aw = D + 32
				cJ = *(*int32)(unsafe.Add(a, uint32(aw)))
				cK = *(*int32)(unsafe.Add(a, uint32(G&ab<<(uint(ac)%32))+uint32(_consts[80])))
				cL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(ad)%32))&A)+uint32(_consts[81])))
				cM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(ae)%32))&A)+uint32(_consts[82])))
				cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(af)%32))&A)+uint32(_consts[83])))
				D = aw
				N = cJ ^ (cK ^ (cL ^ (cM ^ cN)))
				O = cu ^ (cv ^ (cw ^ (cx ^ cy)))
				P = cz ^ (cA ^ (cB ^ (cC ^ cD)))
				Q = cE ^ (cF ^ (cG ^ (cH ^ cI)))
				ao = ao - 1
				continue
			}
			break
			break
		}
		ag = l1 + av<<5
		cO = *(*int32)(unsafe.Add(a, uint32(ag)))
		ah = 255
		ai = 2
		cP = int32(*(*uint8)(unsafe.Add(a, uint32(G&ah<<(uint(ai)%32))+uint32(_consts[82]))))
		aj = 14
		B = 1020
		cQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(aj)%32))&B)+uint32(_consts[84]))))
		ak = 16
		al = 22
		cR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(al)%32))&B)+uint32(_consts[85]))))
		K = 24
		am = 6
		cS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(am)%32))&B)+uint32(_consts[86]))))
		E = 8
		ax = cO ^ (cP | (cQ<<(uint(ak)%32) | cR<<(uint(K)%32) | cS<<(uint(E)%32)))
		L = 16711935
		*(*int32)(unsafe.Add(a, uint32(c))) = base.I32_rotr(ax&L, E) | base.I32_rotr(ax, K)&L
		cT = *(*int32)(unsafe.Add(a, uint32(ag+4)))
		cU = int32(*(*uint8)(unsafe.Add(a, uint32(J&ah<<(uint(ai)%32))+uint32(_consts[82]))))
		cV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(aj)%32))&B)+uint32(_consts[84]))))
		cW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(al)%32))&B)+uint32(_consts[85]))))
		cX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(am)%32))&B)+uint32(_consts[86]))))
		ay = cT ^ (cU | (cV<<(uint(ak)%32) | cW<<(uint(K)%32) | cX<<(uint(E)%32)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = base.I32_rotr(ay&L, E) | base.I32_rotr(ay, K)&L
		cY = *(*int32)(unsafe.Add(a, uint32(ag+E)))
		cZ = int32(*(*uint8)(unsafe.Add(a, uint32(I&ah<<(uint(ai)%32))+uint32(_consts[82]))))
		c0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(aj)%32))&B)+uint32(_consts[84]))))
		c1 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>(uint(al)%32))&B)+uint32(_consts[85]))))
		c2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(am)%32))&B)+uint32(_consts[86]))))
		az = cY ^ (cZ | (c0<<(uint(ak)%32) | c1<<(uint(K)%32) | c2<<(uint(E)%32)))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_rotr(az&L, E) | base.I32_rotr(az, K)&L
		c3 = *(*int32)(unsafe.Add(a, uint32(ag+12)))
		c4 = int32(*(*uint8)(unsafe.Add(a, uint32(H&ah<<(uint(ai)%32))+uint32(_consts[82]))))
		c5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(aj)%32))&B)+uint32(_consts[84]))))
		c6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(al)%32))&B)+uint32(_consts[85]))))
		c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(am)%32))&B)+uint32(_consts[86]))))
		aA = c3 ^ (c4 | (c5<<(uint(ak)%32) | c6<<(uint(K)%32) | c7<<(uint(E)%32)))
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_rotr(aA&L, E) | base.I32_rotr(aA, K)&L
		c8 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+32)))
		f = 1
		b = l0 + 48
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
		c9 = aB << (uint(f) % 32)
		*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(c9)
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
		y = 7
		da = aC<<(uint(f)%32) | int32(uint32(aB)>>(uint(y)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(da)
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
		db = aD<<(uint(f)%32) | int32(uint32(aC)>>(uint(y)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(db)
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
		dc = aE<<(uint(f)%32) | int32(uint32(aD)>>(uint(y)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(dc)
		aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
		dd = aF<<(uint(f)%32) | int32(uint32(aE)>>(uint(y)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(dd)
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
		de = aG<<(uint(f)%32) | int32(uint32(aF)>>(uint(y)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(de)
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
		df = aH<<(uint(f)%32) | int32(uint32(aG)>>(uint(y)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(df)
		aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
		dg = aI<<(uint(f)%32) | int32(uint32(aH)>>(uint(y)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(dg)
		aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
		dh = aJ<<(uint(f)%32) | int32(uint32(aI)>>(uint(y)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(dh)
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
		di = aK<<(uint(f)%32) | int32(uint32(aJ)>>(uint(y)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(di)
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
		dj = aL<<(uint(f)%32) | int32(uint32(aK)>>(uint(y)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(dj)
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		dk = aM<<(uint(f)%32) | int32(uint32(aL)>>(uint(y)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dk)
		aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
		dl = aN<<(uint(f)%32) | int32(uint32(aM)>>(uint(y)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(dl)
		aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		dm = aO<<(uint(f)%32) | int32(uint32(aN)>>(uint(y)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dm)
		aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		dn = aP<<(uint(f)%32) | int32(uint32(aO)>>(uint(y)%32))
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(dn)
		do = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		dp = do<<(uint(f)%32) | int32(uint32(aP)>>(uint(y)%32))
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dp)
		dq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+63)))
		g = 7
		dr = dq ^ int32(uint32(c8)>>(uint(g)%32))&135
		*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(dr)
		ds = int32(*(*int8)(unsafe.Add(a, uint32(l0)+48)))
		h = 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
		dt = aQ << (uint(h) % 32)
		*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(dt)
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
		du = aR<<(uint(h)%32) | int32(uint32(aQ)>>(uint(g)%32))
		*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(du)
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		dv = aS<<(uint(h)%32) | int32(uint32(aR)>>(uint(g)%32))
		*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(dv)
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		dw = aT<<(uint(h)%32) | int32(uint32(aS)>>(uint(g)%32))
		*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(dw)
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
		dx = aU<<(uint(h)%32) | int32(uint32(aT)>>(uint(g)%32))
		*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(dx)
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
		dy = aV<<(uint(h)%32) | int32(uint32(aU)>>(uint(g)%32))
		*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(dy)
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
		dz = aW<<(uint(h)%32) | int32(uint32(aV)>>(uint(g)%32))
		*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(dz)
		aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
		dA = aX<<(uint(h)%32) | int32(uint32(aW)>>(uint(g)%32))
		*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(dA)
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
		dB = aY<<(uint(h)%32) | int32(uint32(aX)>>(uint(g)%32))
		*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(dB)
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
		dC = aZ<<(uint(h)%32) | int32(uint32(aY)>>(uint(g)%32))
		*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(dC)
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
		dD = a0<<(uint(h)%32) | int32(uint32(aZ)>>(uint(g)%32))
		*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(dD)
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
		dE = a1<<(uint(h)%32) | int32(uint32(a0)>>(uint(g)%32))
		*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(dE)
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
		dF = a2<<(uint(h)%32) | int32(uint32(a1)>>(uint(g)%32))
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(dF)
		a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
		dG = a3<<(uint(h)%32) | int32(uint32(a2)>>(uint(g)%32))
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(dG)
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
		dH = a4<<(uint(h)%32) | int32(uint32(a3)>>(uint(g)%32))
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(dH)
		dI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		dJ = dI<<(uint(h)%32) | int32(uint32(a4)>>(uint(g)%32))
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dJ)
		dK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
		i = 7
		dL = dK ^ int32(uint32(ds)>>(uint(i)%32))&135
		*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(dL)
		d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		dM = int32(*(*int8)(unsafe.Add(a, uint32(d))))
		j = 1
		k = d + 16
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
		dN = a5 << (uint(j) % 32)
		*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(dN)
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
		dO = a6<<(uint(j)%32) | int32(uint32(a5)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(k)+14)) = uint8(dO)
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
		dP = a7<<(uint(j)%32) | int32(uint32(a6)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(k)+13)) = uint8(dP)
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
		dQ = a8<<(uint(j)%32) | int32(uint32(a7)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(dQ)
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
		dR = a9<<(uint(j)%32) | int32(uint32(a8)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(k)+11)) = uint8(dR)
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
		dS = ba<<(uint(j)%32) | int32(uint32(a9)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(k)+10)) = uint8(dS)
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
		dT = bb<<(uint(j)%32) | int32(uint32(ba)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(dT)
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
		dU = bc<<(uint(j)%32) | int32(uint32(bb)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(dU)
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
		dV = bd<<(uint(j)%32) | int32(uint32(bc)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(dV)
		be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
		dW = be<<(uint(j)%32) | int32(uint32(bd)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(dW)
		bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
		dX = bf<<(uint(j)%32) | int32(uint32(be)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(k)+5)) = uint8(dX)
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
		dY = bg<<(uint(j)%32) | int32(uint32(bf)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(dY)
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
		dZ = bh<<(uint(j)%32) | int32(uint32(bg)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(dZ)
		bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
		d0 = bi<<(uint(j)%32) | int32(uint32(bh)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(d0)
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
		d1 = bj<<(uint(j)%32) | int32(uint32(bi)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(d1)
		d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		d3 = d2<<(uint(j)%32) | int32(uint32(bj)>>(uint(i)%32))
		*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(d3)
		d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
		l = 7
		d5 = d4 ^ int32(uint32(dM)>>(uint(l)%32))&135
		*(*uint8)(unsafe.Add(a, uint32(d)+31)) = uint8(d5)
		R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		d6 = int32(*(*int8)(unsafe.Add(a, uint32(R)+16)))
		n = R + 16
		o = 1
		p = R + 32
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
		d7 = bk << (uint(o) % 32)
		*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(d7)
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+14)))
		d8 = bl<<(uint(o)%32) | int32(uint32(bk)>>(uint(l)%32))
		*(*uint8)(unsafe.Add(a, uint32(p)+14)) = uint8(d8)
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+13)))
		d9 = bm<<(uint(o)%32) | int32(uint32(bl)>>(uint(l)%32))
		*(*uint8)(unsafe.Add(a, uint32(p)+13)) = uint8(d9)
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
		ea = bn<<(uint(o)%32) | int32(uint32(bm)>>(uint(l)%32))
		*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(ea)
		bo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+11)))
		eb = bo<<(uint(o)%32) | int32(uint32(bn)>>(uint(l)%32))
		*(*uint8)(unsafe.Add(a, uint32(p)+11)) = uint8(eb)
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+10)))
		ec = bp<<(uint(o)%32) | int32(uint32(bo)>>(uint(l)%32))
		*(*uint8)(unsafe.Add(a, uint32(p)+10)) = uint8(ec)
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
		ed = bq<<(uint(o)%32) | int32(uint32(bp)>>(uint(l)%32))
		*(*uint8)(unsafe.Add(a, uint32(p)+9)) = uint8(ed)
		br = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
		ee = br<<(uint(o)%32) | int32(uint32(bq)>>(uint(l)%32))
		*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(ee)
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(n)+7)))
		ef = bs<<(uint(o)%32) | int32(uint32(br)>>(uint(l)%32))
		*(*uint8)(unsafe.Add(a, uint32(p)+7)) = uint8(ef)
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
		eg = bt<<(uint(o)%32) | int32(uint32(bs)>>(uint(l)%32))
		*(*uint8)(unsafe.Add(a, uint32(p)+6)) = uint8(eg)
		bu = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
		eh = bu<<(uint(o)%32) | int32(uint32(bt)>>(uint(l)%32))
		*(*uint8)(unsafe.Add(a, uint32(p)+5)) = uint8(eh)
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
		ei = bv<<(uint(o)%32) | int32(uint32(bu)>>(uint(l)%32))
		*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(ei)
		bw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
		ej = bw<<(uint(o)%32) | int32(uint32(bv)>>(uint(l)%32))
		*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(ej)
		bx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
		ek = bx<<(uint(o)%32) | int32(uint32(bw)>>(uint(l)%32))
		*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(ek)
		by = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
		el = by<<(uint(o)%32) | int32(uint32(bx)>>(uint(l)%32))
		*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(el)
		em = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		en = em<<(uint(o)%32) | int32(uint32(by)>>(uint(l)%32))
		*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(en)
		eo = int32(*(*uint8)(unsafe.Add(a, uint32(R)+47)))
		q = 7
		ep = eo ^ int32(uint32(d6)>>(uint(q)%32))&135
		*(*uint8)(unsafe.Add(a, uint32(R)+47)) = uint8(ep)
		S = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		eq = int32(*(*int8)(unsafe.Add(a, uint32(S)+32)))
		r = S + 32
		s = 1
		t = S + 48
		bz = int32(*(*uint8)(unsafe.Add(a, uint32(r)+15)))
		er = bz << (uint(s) % 32)
		*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(er)
		bA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+14)))
		es = bA<<(uint(s)%32) | int32(uint32(bz)>>(uint(q)%32))
		*(*uint8)(unsafe.Add(a, uint32(t)+14)) = uint8(es)
		bB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+13)))
		et = bB<<(uint(s)%32) | int32(uint32(bA)>>(uint(q)%32))
		*(*uint8)(unsafe.Add(a, uint32(t)+13)) = uint8(et)
		bC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
		eu = bC<<(uint(s)%32) | int32(uint32(bB)>>(uint(q)%32))
		*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(eu)
		bD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+11)))
		ev = bD<<(uint(s)%32) | int32(uint32(bC)>>(uint(q)%32))
		*(*uint8)(unsafe.Add(a, uint32(t)+11)) = uint8(ev)
		bE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+10)))
		ew = bE<<(uint(s)%32) | int32(uint32(bD)>>(uint(q)%32))
		*(*uint8)(unsafe.Add(a, uint32(t)+10)) = uint8(ew)
		bF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
		ex = bF<<(uint(s)%32) | int32(uint32(bE)>>(uint(q)%32))
		*(*uint8)(unsafe.Add(a, uint32(t)+9)) = uint8(ex)
		bG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
		ey = bG<<(uint(s)%32) | int32(uint32(bF)>>(uint(q)%32))
		*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(ey)
		bH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+7)))
		ez = bH<<(uint(s)%32) | int32(uint32(bG)>>(uint(q)%32))
		*(*uint8)(unsafe.Add(a, uint32(t)+7)) = uint8(ez)
		bI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
		eA = bI<<(uint(s)%32) | int32(uint32(bH)>>(uint(q)%32))
		*(*uint8)(unsafe.Add(a, uint32(t)+6)) = uint8(eA)
		bJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
		eB = bJ<<(uint(s)%32) | int32(uint32(bI)>>(uint(q)%32))
		*(*uint8)(unsafe.Add(a, uint32(t)+5)) = uint8(eB)
		bK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
		eC = bK<<(uint(s)%32) | int32(uint32(bJ)>>(uint(q)%32))
		*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(eC)
		bL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
		eD = bL<<(uint(s)%32) | int32(uint32(bK)>>(uint(q)%32))
		*(*uint8)(unsafe.Add(a, uint32(t)+3)) = uint8(eD)
		bM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
		eE = bM<<(uint(s)%32) | int32(uint32(bL)>>(uint(q)%32))
		*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(eE)
		bN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
		eF = bN<<(uint(s)%32) | int32(uint32(bM)>>(uint(q)%32))
		*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(eF)
		eG = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		eH = eG<<(uint(s)%32) | int32(uint32(bN)>>(uint(q)%32))
		*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(eH)
		eI = int32(*(*uint8)(unsafe.Add(a, uint32(S)+63)))
		u = 7
		eJ = eI ^ int32(uint32(eq)>>(uint(u)%32))&135
		*(*uint8)(unsafe.Add(a, uint32(S)+63)) = uint8(eJ)
		T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		eK = int32(*(*int8)(unsafe.Add(a, uint32(T)+48)))
		v = T + 48
		w = 1
		x = T - -64
		bO = int32(*(*uint8)(unsafe.Add(a, uint32(v)+15)))
		eL = bO << (uint(w) % 32)
		*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(eL)
		bP = int32(*(*uint8)(unsafe.Add(a, uint32(v)+14)))
		eM = bP<<(uint(w)%32) | int32(uint32(bO)>>(uint(u)%32))
		*(*uint8)(unsafe.Add(a, uint32(x)+14)) = uint8(eM)
		bQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+13)))
		eN = bQ<<(uint(w)%32) | int32(uint32(bP)>>(uint(u)%32))
		*(*uint8)(unsafe.Add(a, uint32(x)+13)) = uint8(eN)
		bR = int32(*(*uint8)(unsafe.Add(a, uint32(v)+12)))
		eO = bR<<(uint(w)%32) | int32(uint32(bQ)>>(uint(u)%32))
		*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(eO)
		bS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+11)))
		eP = bS<<(uint(w)%32) | int32(uint32(bR)>>(uint(u)%32))
		*(*uint8)(unsafe.Add(a, uint32(x)+11)) = uint8(eP)
		bT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+10)))
		eQ = bT<<(uint(w)%32) | int32(uint32(bS)>>(uint(u)%32))
		*(*uint8)(unsafe.Add(a, uint32(x)+10)) = uint8(eQ)
		bU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
		eR = bU<<(uint(w)%32) | int32(uint32(bT)>>(uint(u)%32))
		*(*uint8)(unsafe.Add(a, uint32(x)+9)) = uint8(eR)
		bV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
		eS = bV<<(uint(w)%32) | int32(uint32(bU)>>(uint(u)%32))
		*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(eS)
		bW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+7)))
		eT = bW<<(uint(w)%32) | int32(uint32(bV)>>(uint(u)%32))
		*(*uint8)(unsafe.Add(a, uint32(x)+7)) = uint8(eT)
		bX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
		eU = bX<<(uint(w)%32) | int32(uint32(bW)>>(uint(u)%32))
		*(*uint8)(unsafe.Add(a, uint32(x)+6)) = uint8(eU)
		bY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+5)))
		eV = bY<<(uint(w)%32) | int32(uint32(bX)>>(uint(u)%32))
		*(*uint8)(unsafe.Add(a, uint32(x)+5)) = uint8(eV)
		bZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
		eW = bZ<<(uint(w)%32) | int32(uint32(bY)>>(uint(u)%32))
		*(*uint8)(unsafe.Add(a, uint32(x)+4)) = uint8(eW)
		b0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
		eX = b0<<(uint(w)%32) | int32(uint32(bZ)>>(uint(u)%32))
		*(*uint8)(unsafe.Add(a, uint32(x)+3)) = uint8(eX)
		b1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
		eY = b1<<(uint(w)%32) | int32(uint32(b0)>>(uint(u)%32))
		*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(eY)
		b2 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
		eZ = b2<<(uint(w)%32) | int32(uint32(b1)>>(uint(u)%32))
		*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(eZ)
		e0 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
		e1 = e0<<(uint(w)%32) | int32(uint32(b2)>>(uint(u)%32))
		*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(e1)
		e2 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+79)))
		e3 = e2 ^ int32(uint32(eK)>>7)&135
		*(*uint8)(unsafe.Add(a, uint32(T)+79)) = uint8(e3)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 4
		b3 = f
	} else {
		b3 = an
	}
	m.StepsLeft = C
	return b3
}
func Fn9170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, r, h, s, e, t, u, i, v, j, w, x, k, y, l int32
	var n, z, A, f, B, C, D, o, E, F, G, p, H, c, g int32
	d = 0
	if l5 == d {
		goto e
	}
	if uint32(l3) < uint32(l5) {
		goto f
	}
	if l4 == 0 {
		g = d
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if e&2 == 0 {
		goto g
	}
	j = e & 1
	if j|base.B2i32(l5&7 == 0) != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8603486)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 230, k, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = -1
b:
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
i:
	g = 1
c:
	m.StepsLeft = a
	return g
e:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	goto i
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8535147)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 106, h, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
j:
	c = l5 - 8
	goto b
d:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+376))
	m.StepsLeft = a - 1
	f = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0+128, (l0+32)&(e<<29>>31), l1, l4, l5, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	if 0 <= f {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8603486)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 217, p, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = -1
	goto b
h:
	if l1 != 0 {
		goto d
	}
	if j != 0 {
		goto l
	}
	l = l5
m:
	n = l + 8
	if n == 0 {
		g = d
		goto c
	}
	c = n
	goto b
n:
	if l1 == 0 {
		goto j
	}
	goto d
g:
	if base.B2i32(l5&7 == 0)&base.B2i32(16 <= uint32(l5)) != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8603486)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 230, i, i)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = -1
	goto b
l:
	l = (l5 + 7) & -8
	goto m
k:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8603486)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 102, o, o)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = -1
	goto b
}
func Fn9749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var A, d, B, h, C, i, j, k, l, D, E, n, F, G, o, H int32
	var p, I, J, K, L, N, O, q, P, r, Q, s, e, t, R, S int32
	var T, f, U, V, u, g, W, v, w, x, X, Y, y, Z, z, aa int32
	var c int32
	A = m.G0
	d = A - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l0
	B = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if B == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if F == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	J = Fn9751(m, l0, d+8)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	N = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if uint32(N) < uint32(L) {
		goto h
	}
	s = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if e == s {
		f = s
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if t == 0 {
		f = e
		goto c
	}
	m.StepsLeft = a - 1
	R = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	f = T
c:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if l2 <= 0 {
		goto j
	}
	u = l2
k:
	m.StepsLeft = a - 1
	g = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, f, l1, u, l3, l4, l5, d+12, 4)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+12))
	w = *(*int32)(unsafe.Add(b, uint32(v)+24))
	if w == 0 {
		c = g
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(v)+36))
	if x == 0 {
		c = g
		goto b
	}
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32))(m, w)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = g
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(b, uint32(h)))
	i = C
m:
	j = *(*int32)(unsafe.Add(b, _consts[87]))
	if j != 0 {
		l = j
		goto d
	}
	k = *(*int32)(unsafe.Add(b, _consts[88]))
	if k != 0 {
		l = k
		goto d
	}
	n = 0
n:
	c = n
	goto b
l:
	i = 0
	goto m
d:
	m.StepsLeft = a - 1
	D = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		n = D
		goto n
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, o, 8397603)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 187, p, p)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = o
	goto b
g:
	c = 0
	goto b
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, q, 8397603)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 194, r, r)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = q
	goto b
i:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, y, 8437867)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 182, z, z)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = y
	goto b
j:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	u = V
	goto k
}
func Fn9803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, x, f, y, z, A, g, B, c, h, C, i, D, j, E, k int32
	var F, l, G, n, H, o, I, p, J, q, K, r, L, s, N, t int32
	var O, u, P, v, Q, R, S, T, w int32
	var e int64
	if l1 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = e
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	f = 0
	m.StepsLeft = d - 1
	y = Fn8537(m, x, f, b+28, f, -1)
	a = m.M
	d = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	w = 0
d:
	m.StepsLeft = d
	return w
b:
	m.StepsLeft = d
	return 0
a:
	m.StepsLeft = d
	return 0
c:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	g = A + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(g)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	c = 8
	h = B + int32(uint32(g)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(h)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	i = C + int32(uint32(h)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(i)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	j = D + int32(uint32(i)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(j)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	k = E + int32(uint32(j)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(k)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	l = F + int32(uint32(k)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(l)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	n = G + int32(uint32(l)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(n)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	o = H + int32(uint32(n)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(o)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	p = I + int32(uint32(o)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(p)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	q = J + int32(uint32(p)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(q)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	r = K + int32(uint32(q)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(r)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	s = L + int32(uint32(r)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(s)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	t = N + int32(uint32(s)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(t)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	u = O + int32(uint32(t)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(u)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	v = P + int32(uint32(u)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(v)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	R = Q + int32(uint32(v)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(R)
	m.StepsLeft = d - 1
	S = Fn9815(m, l0, l1, l2, l5, l6, l3, l4)
	a = m.M
	d = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = S
	goto d
}
func Fn9832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, t, c, f, e, u, g, v, l, w, x, y, n, z, A, B int32
	var j, h, i, C, D, E, F, G, H, I, J, K, o, L, N, O int32
	var P, p, Q, R, q, r, S, T, s, U, V, W, d int32
	k = l2
	t = m.G0
	c = t - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+140))
	e = *(*int32)(unsafe.Add(b, uint32(f)+12))
	u = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+10)) = uint8(u)
	g = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	v = g << 3
	*(*uint8)(unsafe.Add(b, uint32(c)+14)) = uint8(v)
	l = 5
	w = int32(uint32(g) >> (uint(l) % 32))
	*(*uint8)(unsafe.Add(b, uint32(c)+13)) = uint8(w)
	x = int32(uint32(g) >> 13)
	*(*uint8)(unsafe.Add(b, uint32(c)+12)) = uint8(x)
	y = int32(uint32(g) >> 21)
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(y)
	if k != 255 {
		goto d
	}
	n = l
e:
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	A = Fn8436(m, e, z, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto f
	}
	j = f + 242
	h = g
	i = l1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	C = Fn8437(m, e, c+10, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	E = Fn8437(m, e, l3, l4)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto i
	}
	if l5 == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	G = Fn8437(m, e, l5, l6)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(k)
	n = 6
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	d = 0
	goto b
j:
	d = s
	goto b
h:
	d = 0
	goto b
i:
	d = 0
	goto b
c:
	if l7 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	I = Fn8437(m, e, l7, l8)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		d = 0
		goto b
	}
k:
	K = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if uint32(h) < uint32(K) {
		goto l
	}
	p = 0
	m.StepsLeft = a - 1
	Q = Fn8438(m, e, i, p)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		d = p
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(f)+16))
	r = h - q
	if r == 0 {
		goto m
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(c)+10)))
	T = S + 1
	*(*uint8)(unsafe.Add(b, uint32(c)+10)) = uint8(T)
	s = 0
	U = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	V = Fn8436(m, e, U, s)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		h = r
		i = i + q
		goto g
	}
	goto j
l:
	o = 0
	m.StepsLeft = a - 1
	L = Fn8438(m, e, j, o)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		d = o
		goto b
	}
	if h != 0 {
		goto n
	}
o:
	O = *(*int32)(unsafe.Add(b, uint32(f)+16))
	m.StepsLeft = a - 1
	Fn6408(m, j, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = 1
	goto b
n:
	base.MemoryCopy(m, i, j, h)
	goto o
m:
	d = 1
	goto b
}
func Fn9861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, aI, af, r, ag, aJ, ah, ai, h, aK, s, e, t, aj, u, v int32
	var w, i, ak, x, y, z, al, A, B, C, j, am, D, E, F, G int32
	var an, H, I, J, k, ao, K, L, N, ap, O, P, Q, l, aq, R int32
	var S, T, ar, U, V, W, n, as, X, Y, o, aL, f, at, au, Z int32
	var av, aM, aw, ax, p, aN, d, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, ay, c, a2, aa, az, ab, aA, a3, aB, aC, ac int32
	var a4, a5, aD, ad, aE, a6, aF, aG, ae, a7, a8, q, a9, ba, aH, bb int32
	g = 0
	if l0 == g {
		q = g
		goto c
	}
	if l1 == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aI == 0 {
		goto d
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(b, uint32(l1)))
	if af == 0 {
		goto h
	}
	r = l1
	ag = af
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aJ = Fn18578(m, 8665746, ag)
	b = m.M
	a = m.StepsLeft
	if aJ == 0 {
		goto t
	}
	ah = r + 20
	ai = *(*int32)(unsafe.Add(b, uint32(ah)))
	if ai != 0 {
		r = ah
		ag = ai
		goto s
	}
h:
	h = 0
u:
	if h != 0 {
		goto v
	}
w:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(b, uint32(l1)))
	if au == 0 {
		goto i
	}
	Z = l1
	av = au
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aM = Fn18578(m, 8544112, av)
	b = m.M
	a = m.StepsLeft
	if aM == 0 {
		goto y
	}
	aw = Z + 20
	ax = *(*int32)(unsafe.Add(b, uint32(aw)))
	if ax != 0 {
		Z = aw
		av = ax
		goto x
	}
i:
	p = 0
z:
	if p == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(b, uint32(p)+4))
	if aN != 4 {
		goto e
	}
	d = *(*int32)(unsafe.Add(b, uint32(p)+8))
	if d == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	aO = Fn6306(m, 8857189, d)
	b = m.M
	a = m.StepsLeft
	if aO == 0 {
		goto A
	}
	m.StepsLeft = a - 1
	aP = Fn6306(m, 8880088, d)
	b = m.M
	a = m.StepsLeft
	if aP == 0 {
		goto B
	}
	m.StepsLeft = a - 1
	aQ = Fn6306(m, 8860284, d)
	b = m.M
	a = m.StepsLeft
	if aQ == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	aR = Fn6306(m, 8872113, d)
	b = m.M
	a = m.StepsLeft
	if aR == 0 {
		goto D
	}
	m.StepsLeft = a - 1
	aS = Fn6306(m, 8879996, d)
	b = m.M
	a = m.StepsLeft
	if aS == 0 {
		goto E
	}
	m.StepsLeft = a - 1
	aT = Fn6306(m, 8865217, d)
	b = m.M
	a = m.StepsLeft
	if aT == 0 {
		goto F
	}
	m.StepsLeft = a - 1
	aU = Fn6306(m, 8857199, d)
	b = m.M
	a = m.StepsLeft
	if aU == 0 {
		goto G
	}
	m.StepsLeft = a - 1
	aV = Fn6306(m, 8880098, d)
	b = m.M
	a = m.StepsLeft
	if aV == 0 {
		goto H
	}
	m.StepsLeft = a - 1
	aW = Fn6306(m, 8860294, d)
	b = m.M
	a = m.StepsLeft
	if aW == 0 {
		goto I
	}
	m.StepsLeft = a - 1
	aX = Fn6306(m, 8872123, d)
	b = m.M
	a = m.StepsLeft
	if aX == 0 {
		goto J
	}
	m.StepsLeft = a - 1
	aY = Fn6306(m, 8880006, d)
	b = m.M
	a = m.StepsLeft
	if aY == 0 {
		goto K
	}
	m.StepsLeft = a - 1
	aZ = Fn6306(m, 8893467, d)
	b = m.M
	a = m.StepsLeft
	if aZ == 0 {
		goto L
	}
	m.StepsLeft = a - 1
	a0 = Fn6306(m, 8872337, d)
	b = m.M
	a = m.StepsLeft
	if a0 == 0 {
		goto M
	}
	m.StepsLeft = a - 1
	a1 = Fn6306(m, 8860875, d)
	b = m.M
	a = m.StepsLeft
	if a1 != 0 {
		goto N
	}
	ay = 13231420
O:
	c = ay
a:
	if c == 0 {
		goto e
	}
	if c == 0 {
		goto P
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(c)+4))
	aa = a2
Q:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = aa
	if aa != 0 {
		goto j
	}
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8484948)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	aH = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524550, aH, aH)
	b = m.M
	a = m.StepsLeft
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return q
d:
	q = 1
	goto c
t:
	h = r
	goto u
v:
	aK = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if aK == 4 {
		goto R
	}
S:
	goto e
k:
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = at
	goto w
R:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	e = *(*int32)(unsafe.Add(b, uint32(h)+8))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	aj = int32(*(*uint8)(unsafe.Add(b, _consts[89])))
	if base.B2i32(t == 0)|base.B2i32(t != aj) != 0 {
		x = t
		y = aj
		goto l
	}
	u = e + 1
	v = 8444406
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if i == 0 {
		x = i
		y = w
		goto l
	}
	ak = 1
	if i == w {
		u = u + ak
		v = v + ak
		goto T
	}
	x = i
	y = w
l:
	if x-y == 0 {
		goto U
	}
	z = int32(*(*uint8)(unsafe.Add(b, _consts[90])))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(z == 0)|base.B2i32(z != al) != 0 {
		D = z
		E = al
		goto m
	}
	A = 8544113
	B = e + 1
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if j == 0 {
		D = j
		E = C
		goto m
	}
	am = 1
	if j == C {
		A = A + am
		B = B + am
		goto V
	}
	D = j
	E = C
m:
	if D-E == 0 {
		o = 13252768
		goto f
	}
	F = -1
	if s != 4096 {
		goto W
	}
	N = int32(*(*uint8)(unsafe.Add(b, _consts[91])))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(N == 0)|base.B2i32(N != ap) != 0 {
		R = N
		S = ap
		goto n
	}
	O = 8869145
	P = e + 1
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if l == 0 {
		R = l
		S = Q
		goto n
	}
	aq = 1
	if l == Q {
		O = O + aq
		P = P + aq
		goto X
	}
	R = l
	S = Q
n:
	if R-S == 0 {
		o = 13252792
		goto f
	}
	T = int32(*(*uint8)(unsafe.Add(b, _consts[92])))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(T == 0)|base.B2i32(T != ar) != 0 {
		X = T
		Y = ar
		goto o
	}
	U = 8879331
	V = e + 1
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if n == 0 {
		X = n
		Y = W
		goto o
	}
	as = 1
	if n == W {
		U = U + as
		V = V + as
		goto Y
	}
	X = n
	Y = W
o:
	if X-Y != 0 {
		f = F
		goto g
	}
	o = 13252804
f:
	aL = *(*int32)(unsafe.Add(b, uint32(o)+4))
	f = aL
g:
	if f != -1 {
		at = f
		goto k
	}
	goto S
U:
	at = base.B2i32(s == 4096)
	goto k
W:
	if s != 0 {
		f = F
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(b, _consts[93])))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(G == 0)|base.B2i32(G != an) != 0 {
		K = G
		L = an
		goto p
	}
	H = 8521264
	I = e + 1
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if k == 0 {
		K = k
		L = J
		goto p
	}
	ao = 1
	if k == J {
		H = H + ao
		I = I + ao
		goto Z
	}
	K = k
	L = J
p:
	if K-L != 0 {
		f = F
		goto g
	}
	o = 13252780
	goto f
j:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto q
	}
	az = *(*int32)(unsafe.Add(b, uint32(l1)))
	if az == 0 {
		goto q
	}
	ab = l1
	aA = az
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a3 = Fn18578(m, 8468043, aA)
	b = m.M
	a = m.StepsLeft
	if a3 == 0 {
		goto ab
	}
	aB = ab + 20
	aC = *(*int32)(unsafe.Add(b, uint32(aB)))
	if aC != 0 {
		ab = aB
		aA = aC
		goto aa
	}
q:
	ac = 0
ac:
	if ac != 0 {
		goto ad
	}
ae:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aD == 0 {
		goto r
	}
	ad = l1
	aE = aD
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	a6 = Fn18578(m, 8586095, aE)
	b = m.M
	a = m.StepsLeft
	if a6 == 0 {
		goto ag
	}
	aF = ad + 20
	aG = *(*int32)(unsafe.Add(b, uint32(aF)))
	if aG != 0 {
		ad = aF
		aE = aG
		goto af
	}
r:
	ae = 0
ah:
	if ae == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	a7 = Fn6704(m, ae, l0+52)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if a7 == 0 {
		q = g
		goto c
	}
	goto d
y:
	p = Z
	goto z
A:
	c = 13231056
	goto a
B:
	c = 13231084
	goto a
C:
	c = 13231112
	goto a
D:
	c = 13231140
	goto a
E:
	c = 13231168
	goto a
F:
	c = 13231196
	goto a
G:
	c = 13231224
	goto a
H:
	c = 13231252
	goto a
I:
	c = 13231280
	goto a
J:
	c = 13231308
	goto a
K:
	c = 13231336
	goto a
L:
	c = 13231364
	goto a
M:
	c = 13231392
	goto a
N:
	ay = 0
	goto O
P:
	aa = 0
	goto Q
ab:
	ac = ab
	goto ac
ad:
	m.StepsLeft = a - 1
	a4 = Fn6709(m, ac, l0+16)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 == 0 {
		q = g
		goto c
	}
	goto ae
b:
	m.StepsLeft = a
	return 0
ag:
	ae = ad
	goto ah
}
func Fn10104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, E, c, F, g, G, j, s, k, h, l, i, H, I, J, K int32
	var L, t, N, O, e, n, o, P, Q, u, v, d, w, x, p, y int32
	var z, q, A, B, C, D, f int32
	var R, S, T, U int64
	r = 0
	E = m.G0
	c = E - 224
	m.G0 = c
	F = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	R = *(*int64)(unsafe.Add(b, uint32(g)))
	*(*int64)(unsafe.Add(b, uint32(c))) = R
	S = *(*int64)(unsafe.Add(b, uint32(g)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(b, uint32(g)+16))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = T
	U = *(*int64)(unsafe.Add(b, uint32(g)+24))
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = U
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	j = *(*int32)(unsafe.Add(b, uint32(G)+40))
	if j <= r {
		f = 1
		goto a
	}
	s = F
	k = r
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = s
	l = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*uint8)(unsafe.Add(b, uint32(c)+33)) = uint8(l)
	*(*uint8)(unsafe.Add(b, uint32(c)+32)) = uint8(k)
	i = 0
	H = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	I = Fn8436(m, l0, H, i)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		f = i
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn8437(m, l0, c, 34)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		f = i
		goto a
	}
	t = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	N = Fn8442(m, l0, c+48, 168)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		goto f
	}
	e = t
	n = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 511 < e {
		goto h
	}
	o = c + 48 + n
	P = int32(*(*uint8)(unsafe.Add(b, uint32(o+2))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(o+1))))
	v = Q | u<<8&3840
	if uint32(v) <= 3328 {
		goto i
	}
	d = e
j:
	if uint32(d) <= 511 {
		goto k
	}
	q = d
l:
	if uint32(q) < 512 {
		t = q
		goto e
	}
h:
	A = h + 512
	B = l + 1
	if B != j {
		h = A
		l = B
		goto d
	}
	C = 1
	D = k + C
	if D != j {
		s = A
		k = D
		goto c
	}
	f = C
a:
	m.G0 = c + 224
	m.StepsLeft = a
	return f
f:
	f = 0
	goto a
b:
	m.StepsLeft = a
	return 0
i:
	*(*uint16)(unsafe.Add(b, uint32(e+h))) = uint16(v)
	d = e + 2
	goto j
k:
	w = 4
	x = P<<(uint(w)%32) | int32(uint32(u)>>(uint(w)%32))
	if uint32(x) <= 3328 {
		goto m
	}
	p = d
n:
	y = 3
	z = n + y
	if uint32(z-y) < 165 {
		e = p
		n = z
		goto g
	}
	q = p
	goto l
m:
	*(*uint16)(unsafe.Add(b, uint32(d+h))) = uint16(x)
	p = d + 2
	goto n
}
func Fn10108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d := m.M
	var r, C, s, h, D, E, i, j, a, k, l, e, o, p, f, b int32
	var t, u, v, n, F, w, x, G, g, y, q, z, H, A, I, B int32
	var J int32
	r = 0
	C = m.G0
	s = 192
	h = C - s
	m.G0 = h
	m.StepsLeft = c - 1
	D = Fn10119(m, h, s, l1, l2, l3)
	d = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	B = r
c:
	m.StepsLeft = c - 1
	Fn6408(m, h, 192)
	d = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		m.G0 = h + 192
		m.StepsLeft = c
		return B
	}
a:
	m.StepsLeft = c
	return 0
b:
	i = h
	j = r
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a = 1
	k = l0 + j
	l = 2
	e = int32(*(*uint8)(unsafe.Add(d, uint32(i))))
	o = 6
	p = 7
	f = int32(*(*uint8)(unsafe.Add(d, uint32(i+a))))
	b = 31
	t = 30
	u = 28
	v = int32(uint32(e)>>(uint(o)%32))&a + int32(uint32(e)>>(uint(p)%32)) + f&a + f<<29>>(uint(b)%32) + f<<(uint(t)%32)>>(uint(b)%32) + f<<(uint(u)%32)>>(uint(b)%32)
	n = 3329
	F = v>>(uint(b)%32)&n + v
	*(*uint16)(unsafe.Add(d, uint32(k+l))) = uint16(F)
	w = 26
	x = e&a + e<<27>>(uint(b)%32) + e<<(uint(u)%32)>>(uint(b)%32) + e<<(uint(w)%32)>>(uint(b)%32) + int32(uint32(e)>>(uint(a)%32))&a + int32(uint32(e)>>(uint(l)%32))&a
	G = x>>(uint(b)%32)&n + x
	*(*uint16)(unsafe.Add(d, uint32(k))) = uint16(G)
	g = int32(*(*uint8)(unsafe.Add(d, uint32(i+l))))
	y = 3
	q = 4
	z = int32(uint32(g)>>(uint(y)%32))&a - int32(uint32(g)>>(uint(p)%32)) + int32(uint32(g)>>(uint(l)%32))&a + int32(uint32(g)>>(uint(q)%32))&a + g<<25>>(uint(b)%32) + g<<(uint(w)%32)>>(uint(b)%32)
	H = z>>(uint(b)%32)&n + z
	*(*uint16)(unsafe.Add(d, uint32(k+o))) = uint16(H)
	A = int32(uint32(f)>>5)&a - int32(uint32(f)>>(uint(p)%32)) + int32(uint32(f)>>(uint(q)%32))&a + int32(uint32(f)>>(uint(o)%32))&a - g&a + g<<(uint(t)%32)>>(uint(b)%32)
	I = A>>(uint(b)%32)&n + A
	*(*uint16)(unsafe.Add(d, uint32(k+q))) = uint16(I)
	if uint32(j) < 504 {
		i = i + y
		j = j + 8
		goto d
	}
	B = a
	goto c
}
func Fn10172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, e, t, u, j, f, k, v, l, n, g, w, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, K, o, h, p, L, q int32
	var r, i, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var d int32
	s = m.G0
	c = s - 48
	m.G0 = c
	e = 1
	if l0 == 0 {
		d = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		d = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u == 0 {
		goto d
	}
	if base.B2i32(l0 == 0)|0 != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto e
	}
	f = l0
	k = j
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	v = Fn18578(m, 8766569, k)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto h
	}
	l = f + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		f = l
		k = n
		goto g
	}
e:
	g = 0
i:
	if g == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w + x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	z = Fn6724(m, g, c+40, y, c+44)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+44))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if B != C {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = J + 1
d:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		d = e
		goto b
	}
	if base.B2i32(l0 == 0)|0 != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto f
	}
	h = l0
	p = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	L = Fn18578(m, 8415747, p)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto l
	}
	q = h + 20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		h = q
		p = r
		goto k
	}
f:
	i = 0
m:
	if i == 0 {
		d = e
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N + O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Q = Fn6724(m, i, c+40, P, c+44)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 1 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if S == T {
		goto n
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8768653)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	m.StepsLeft = b - 1
	Fn11734(m, 57, 786691, 8416220, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	d = 0
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return d
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aa + 1
	d = e
	goto b
h:
	g = f
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8768653)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	m.StepsLeft = b - 1
	Fn11734(m, 57, 786691, 8416585, c+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
l:
	i = h
	goto m
}
func Fn10662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, u, f, v, ae, w, x, e, af, ag, ah, ai, aj, g, ak, al int32
	var am, an, ao, y, ap, z, h, A, aq, B, C, i, D, ar, as, E int32
	var at, au, F, j, G, av, H, I, k, J, K, L, aw, ax, N, ay int32
	var az, O, l, P, aA, Q, R, n, aB, aC, aD, aE, S, o, T, aF int32
	var U, V, p, aG, aH, aI, W, q, X, aJ, Y, Z, r, aK, aL, aM int32
	var aa, s, ab, aN, ac, ad, t, aO, aP, aQ, d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	if u == 0 {
		goto e
	}
	f = l1
	v = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ae = Fn18578(m, 8688260, v)
	b = m.M
	a = m.StepsLeft
	if ae == 0 {
		goto o
	}
	w = f + 20
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x != 0 {
		f = w
		v = x
		goto n
	}
e:
	e = 0
p:
	if e == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(b, uint32(e)+4))
	switch af - 1 {
	case 0:
		goto q
	default:
		d = c
	case 3:
		goto r
	}
b:
	m.StepsLeft = a
	return d
c:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto f
	}
	h = l1
	A = z
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aq = Fn18578(m, 8426843, A)
	b = m.M
	a = m.StepsLeft
	if aq == 0 {
		goto t
	}
	B = h + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		h = B
		A = C
		goto s
	}
f:
	i = 0
u:
	if i != 0 {
		goto v
	}
w:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)))
	if F == 0 {
		goto g
	}
	j = l1
	G = F
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	av = Fn18578(m, 8426555, G)
	b = m.M
	a = m.StepsLeft
	if av == 0 {
		goto y
	}
	H = j + 20
	I = *(*int32)(unsafe.Add(b, uint32(H)))
	if I != 0 {
		j = H
		G = I
		goto x
	}
g:
	k = 0
z:
	if k != 0 {
		goto A
	}
B:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(b, uint32(l1)))
	if O == 0 {
		goto h
	}
	l = l1
	P = O
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aA = Fn18578(m, 8602124, P)
	b = m.M
	a = m.StepsLeft
	if aA == 0 {
		goto D
	}
	Q = l + 20
	R = *(*int32)(unsafe.Add(b, uint32(Q)))
	if R != 0 {
		l = Q
		P = R
		goto C
	}
h:
	n = 0
E:
	if n != 0 {
		goto F
	}
G:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(b, uint32(l1)))
	if S == 0 {
		goto i
	}
	o = l1
	T = S
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aF = Fn18578(m, 8574717, T)
	b = m.M
	a = m.StepsLeft
	if aF == 0 {
		goto I
	}
	U = o + 20
	V = *(*int32)(unsafe.Add(b, uint32(U)))
	if V != 0 {
		o = U
		T = V
		goto H
	}
i:
	p = 0
J:
	if p != 0 {
		goto K
	}
L:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(b, uint32(l1)))
	if W == 0 {
		goto j
	}
	q = l1
	X = W
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aJ = Fn18578(m, 8574797, X)
	b = m.M
	a = m.StepsLeft
	if aJ == 0 {
		goto N
	}
	Y = q + 20
	Z = *(*int32)(unsafe.Add(b, uint32(Y)))
	if Z != 0 {
		q = Y
		X = Z
		goto M
	}
j:
	r = 0
O:
	if r != 0 {
		goto P
	}
Q:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l1)))
	if aa == 0 {
		goto k
	}
	s = l1
	ab = aa
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aN = Fn18578(m, 8564330, ab)
	b = m.M
	a = m.StepsLeft
	if aN == 0 {
		goto S
	}
	ac = s + 20
	ad = *(*int32)(unsafe.Add(b, uint32(ac)))
	if ad != 0 {
		s = ac
		ab = ad
		goto R
	}
k:
	t = 0
T:
	if t != 0 {
		goto U
	}
l:
	d = 1
	goto b
o:
	e = f
	goto p
V:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8484711)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 786691, y, y)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
d:
	ak = *(*int32)(unsafe.Add(b, uint32(g)+4))
	m.StepsLeft = a - 1
	al = Fn6725(m, e, ak)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto c
	}
	d = c
	goto b
W:
	g = 13341856
	goto d
X:
	g = 13341848
	goto d
q:
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	ai = Fn6706(m, e, ah)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto c
	}
	d = c
	goto b
r:
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	switch ag - 1 {
	case 0:
		g = 13341840
		goto d
	default:
		goto V
	case 2:
		goto X
	case 3:
		goto W
	}
a:
	m.StepsLeft = a
	return 0
t:
	i = h
	goto u
v:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if D != 0 {
		goto Y
	}
	E = 8993003
Z:
	m.StepsLeft = a - 1
	at = Fn6725(m, i, E)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		d = c
		goto b
	}
	goto w
Y:
	m.StepsLeft = a - 1
	ar = Fn8574(m, D)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = ar
	goto Z
y:
	k = j
	goto z
A:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if J != 0 {
		L = J
		goto m
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if K != 0 {
		L = K
		goto m
	}
	N = 8993003
aa:
	m.StepsLeft = a - 1
	ay = Fn6725(m, k, N)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		d = c
		goto b
	}
	goto B
m:
	m.StepsLeft = a - 1
	aw = Fn8574(m, L)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	N = aw
	goto aa
D:
	n = l
	goto E
F:
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	aD = Fn6733(m, n, aB, aC)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		d = c
		goto b
	}
	goto G
I:
	p = o
	goto J
K:
	aG = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	aH = Fn6712(m, p, aG)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		d = c
		goto b
	}
	goto L
N:
	r = q
	goto O
P:
	aK = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	m.StepsLeft = a - 1
	aL = Fn6712(m, r, aK)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		d = c
		goto b
	}
	goto Q
S:
	t = s
	goto T
U:
	aO = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	m.StepsLeft = a - 1
	aP = Fn6712(m, t, aO)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		d = c
		goto b
	}
	goto l
	goto l
}
func Fn11243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, v, f, w, i, j, d, x, y, z, A, B, k, C, D int32
	var E, F, G, H, I, J, K, L, N, l, O, P, Q, R, n, S int32
	var o, g, p, e, T, U, V, W, q, X, h, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, r, an, s, ao, ap, t int32
	_, _, _, _, _, _, _, _, _ = D, I, K, Q, Y, ab, ag, ai, ak
	u = m.G0
	c = u - 32
	m.G0 = c
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn8872(m, v, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = -1
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = i
	j = 0
	if f == j {
		h = j
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn6644(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8699827)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 524295, k, k)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = d
d:
	m.StepsLeft = a - 1
	Y = Fn6315(m, f)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6645(m, h)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = 0
i:
	m.G0 = c + 32
	m.StepsLeft = a
	return t
a:
	m.StepsLeft = a
	return 0
e:
	an = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if an != 0 {
		goto j
	}
	s = 8832266
k:
	m.StepsLeft = a - 1
	ao = Fn11240(m, l0, 2, 8766999, s, r, l3, l4)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = ao
	goto i
f:
	m.StepsLeft = a - 1
	Fn6645(m, d)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = 0
	goto e
b:
	m.StepsLeft = a - 1
	ak = Fn6315(m, f)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
l:
	m.StepsLeft = a - 1
	ab = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	ae = Fn6323(m, f, ad+16, e)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ag = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ai = Fn6315(m, f)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if e != ae {
		goto f
	}
	r = d
	goto e
m:
	m.StepsLeft = a - 1
	D = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	G = Fn6323(m, f, F, 16)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if G != 16 {
		goto b
	}
	m.StepsLeft = a - 1
	K = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = N
	l = 16
	m.StepsLeft = a - 1
	O = Fn11093(m, c+28, l, c+20, c+24, c+l, c+12)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if O <= 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+24))
	S = *(*int32)(unsafe.Add(b, uint32(c)+16))
	o = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = int32(uint32(n+7) >> 3)
	if S != 0 {
		goto n
	}
	if o != 0 {
		goto o
	}
	p = 4
	e = int32(uint32(n+15)>>(uint(p)%32))*5 + g<<1 + p
c:
	if 102400 < uint32(e) {
		goto b
	}
	m.StepsLeft = a - 1
	T = Fn6646(m, d, e+16)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8699827)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 524295, q, q)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = d
	goto d
g:
	m.StepsLeft = a - 1
	y = Fn6646(m, d, 16)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto m
	}
	goto h
n:
	if o == 0 {
		e = g<<1 - -64
		goto c
	}
	e = g*3 + 44
	goto c
o:
	e = g + 4
	goto c
j:
	s = 8832310
	goto k
}
func Fn11250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var P, c, o, Q, R, p, e, q, S, r, s, f, t, T, U, u int32
	var V, W, v, g, w, X, x, y, h, z, Y, Z, A, aa, ab, B int32
	var i, C, ac, D, E, j, ad, ae, F, k, G, af, H, I, l, J int32
	var ag, ah, ai, K, aj, L, ak, al, am, n, an, N, ao, O, ap, aq int32
	var ar, as, at, au, d int32
	_ = ar
	P = m.G0
	c = P - 16
	m.G0 = c
	o = 1
	if l1 == 0 {
		d = o
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Q == 0 {
		d = o
		goto b
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if R == 1 {
		goto d
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		goto e
	}
	e = l1
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	S = Fn18578(m, 8498048, q)
	b = m.M
	a = m.StepsLeft
	if S == 0 {
		goto j
	}
	r = e + 20
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s != 0 {
		e = r
		q = s
		goto i
	}
e:
	f = 0
k:
	if f != 0 {
		goto l
	}
m:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto f
	}
	g = l1
	w = v
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	X = Fn18578(m, 8660625, w)
	b = m.M
	a = m.StepsLeft
	if X == 0 {
		goto o
	}
	x = g + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		g = x
		w = y
		goto n
	}
f:
	h = 0
p:
	if h == 0 {
		goto d
	}
	z = 0
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11740(m, Y, 8993003, z)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = A
	m.StepsLeft = a - 1
	aa = Fn6722(m, h, l0+20, A)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		d = z
		goto b
	}
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if B == 0 {
		goto g
	}
	i = l1
	C = B
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ac = Fn18578(m, 8454272, C)
	b = m.M
	a = m.StepsLeft
	if ac == 0 {
		goto r
	}
	D = i + 20
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	if E != 0 {
		i = D
		C = E
		goto q
	}
g:
	j = 0
s:
	if j != 0 {
		goto t
	}
u:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)))
	if F == 0 {
		goto h
	}
	k = l1
	G = F
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	af = Fn18578(m, 8454617, G)
	b = m.M
	a = m.StepsLeft
	if af == 0 {
		goto w
	}
	H = k + 20
	I = *(*int32)(unsafe.Add(b, uint32(H)))
	if I != 0 {
		k = H
		G = I
		goto v
	}
h:
	l = 0
x:
	if l != 0 {
		goto y
	}
z:
	d = 1
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
j:
	f = e
	goto k
l:
	t = 0
	T = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11740(m, T, 8993003, t)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = u
	m.StepsLeft = a - 1
	V = Fn6722(m, f, l0+24, u)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		d = t
		goto b
	}
	goto m
a:
	m.StepsLeft = a
	return 0
o:
	h = g
	goto p
c:
	d = 0
	goto b
r:
	j = i
	goto s
t:
	m.StepsLeft = a - 1
	ad = Fn6704(m, j, l0+40)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto c
	}
	goto u
w:
	l = k
	goto x
y:
	J = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = J
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = J
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if ag != 1 {
		goto A
	}
	L = c + 12
	m.StepsLeft = a - 1
	ak = Fn6740(m, l, L, c+8)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	n = Fn6856(m, L, am)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)))
	if N == 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(b, uint32(N)+4))
	O = ao
C:
	m.StepsLeft = a - 1
	ap = Fn8456(m, n, O, 0, c+4)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = ap
	m.StepsLeft = a - 1
	ar = Fn6348(m, l0+20, 9, 8409304, c)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6858(m, n)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if au == 0 {
		d = 0
		goto b
	}
	goto z
A:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8483918)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 222, K, K)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
B:
	O = 0
	goto C
}
func Fn11412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, c, d, I, J, ah, s, D, K, t, u, j, L, ai, N, k int32
	var aj, ak, E, l, al, v, am, O, an, ao, P, ap, aq, Q, ar, as int32
	var R, e, h, S, T, at, w, F, U, x, y, n, V, au, W, o int32
	var G, p, av, z, aw, X, ax, ay, Y, az, aA, Z, aB, aC, aa, f int32
	var i, ab, ac, aD, A, H, ad, B, C, q, ae, aE, af, r, aF int32
	var g int64
	_ = aj
	ag = m.G0
	c = ag + -64
	m.G0 = c
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	if 65 <= uint32(l2) {
		goto f
	}
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, c, l1, l2)
d:
	E = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = E + c
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	v = 54
	am = al ^ v
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(am)
	O = l + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ao = an ^ v
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ao)
	P = l + 2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aq = ap ^ v
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aq)
	Q = l + 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	as = ar ^ v
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(as)
	R = E + 4
	if R != 64 {
		E = R
		goto g
	}
	e = l0 + 392
	base.MemoryFill(m, l0+408, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(e))) = -1167088121787636991
	h = 64
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = S + 512
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	at = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = at + base.B2i32(uint32(T) < uint32(S)) + 0
	w = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if w != 0 {
		goto h
	}
	y = c
	n = h
i:
	V = int32(uint32(n) >> 6)
	if V != 0 {
		goto j
	}
	W = y
	o = n
k:
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = o
	if o == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+416, W, o)
b:
	G = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = G + c
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	z = 106
	aw = av ^ z
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aw)
	X = p + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ay = ax ^ z
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ay)
	Y = p + 2
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aA = az ^ z
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aA)
	Z = p + 3
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aC = aB ^ z
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aC)
	aa = G + 4
	if aa != 64 {
		G = aa
		goto l
	}
	f = l0 + 484
	base.MemoryFill(m, l0+500, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(f))) = -1167088121787636991
	i = 64
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ac = ab + 512
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ac
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aD + base.B2i32(uint32(ac) < uint32(ab)) + 0
	A = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if A != 0 {
		goto m
	}
	C = c
	q = i
n:
	ae = int32(uint32(q) >> 6)
	if ae != 0 {
		goto o
	}
	af = C
	r = q
p:
	if r == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = r
	if r == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+508, af, r)
c:
	m.StepsLeft = b - 1
	Fn6408(m, c, 64)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return
f:
	d = l0 + 392
	base.MemoryFill(m, l0+408, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(d))) = -1167088121787636991
	if l2 == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = I + l2<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah + base.B2i32(uint32(J) < uint32(I)) + int32(uint32(l2)>>29)
	s = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if s != 0 {
		goto q
	}
	u = l1
	j = l2
r:
	L = int32(uint32(j) >> 6)
	if L != 0 {
		goto s
	}
	N = u
	k = j
t:
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = k
	if k == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+416, N, k)
a:
	m.StepsLeft = b - 1
	aj = Fn7138(m, c, d)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	goto d
s:
	m.StepsLeft = b - 1
	Fn7136(m, d, u, L)
	a = m.M
	b = m.StepsLeft
	N = u + j&-64
	k = j & 63
	goto t
u:
	if l2 != 0 {
		goto v
	}
w:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ai + l2
	goto a
q:
	D = l0 + 416
	K = D + s
	if uint32(l2+s|l2) < 64 {
		goto u
	}
	t = 64 - s
	if t != 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Fn7136(m, d, D, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, D, int32(0), int32(68))
	u = l1 + t
	j = l2 - t
	goto r
x:
	base.MemoryCopy(m, K, l1, t)
	goto y
v:
	base.MemoryCopy(m, K, l1, l2)
	goto w
e:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn7136(m, e, y, V)
	a = m.M
	b = m.StepsLeft
	W = y + n&-64
	o = n & 63
	goto k
z:
	base.MemoryCopy(m, U, c, h)
	au = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = au + h
	goto b
h:
	F = l0 + 416
	U = F + w
	if uint32(h+w|h) < 64 {
		goto z
	}
	x = 64 - w
	if x != 0 {
		goto A
	}
B:
	m.StepsLeft = b - 1
	Fn7136(m, e, F, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, F, int32(0), int32(68))
	y = c + x
	n = h - x
	goto i
A:
	base.MemoryCopy(m, U, c, x)
	goto B
o:
	m.StepsLeft = b - 1
	Fn7136(m, f, C, ae)
	a = m.M
	b = m.StepsLeft
	af = C + q&-64
	r = q & 63
	goto p
C:
	base.MemoryCopy(m, ad, c, i)
	aE = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = aE + i
	goto c
m:
	H = l0 + 508
	ad = H + A
	if uint32(i+A|i) < 64 {
		goto C
	}
	B = 64 - A
	if B != 0 {
		goto D
	}
E:
	m.StepsLeft = b - 1
	Fn7136(m, f, H, 1)
	a = m.M
	b = m.StepsLeft
	base.MemoryFill(m, H, int32(0), int32(68))
	C = c + B
	q = i - B
	goto n
D:
	base.MemoryCopy(m, ad, c, B)
	goto E
}
func Fn11812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, f, t, g, u, v, k, w, c, h, i, x, y, z, l, A int32
	var d, B, C, D, n, E, F, G, H, I, J, K, L, N, j, O int32
	var P, o, Q, p, R, q, S, r, T, e int32
	s = m.G0
	f = s - 16
	m.G0 = f
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if t == 6 {
		goto f
	}
	m.StepsLeft = a - 1
	k = Fn4704(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k == 0 {
		e = -1
		goto b
	}
	c = k
d:
	h = -1
	m.StepsLeft = a - 1
	i = Fn6558(m, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	d = Fn6587(m, 13225436)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn6548(m, i)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
e:
	if j == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if q&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)))
	r = S - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = r
	if r != 0 {
		goto c
	}
	if q&128 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	e = 0
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return e
f:
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	if u&64 != 0 {
		c = g
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(g))) = v + 1
	c = g
	goto d
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8826608)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 11, 109, l, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	goto e
l:
	m.StepsLeft = a - 1
	Fn6548(m, i)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn6833(m, l1, d, 0)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6854(m, d)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = K
	goto e
h:
	C = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn6548(m, C)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn6541(m, i)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	if n != 0 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	Fn6854(m, d)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
m:
	m.StepsLeft = a - 1
	F = Fn6834(m, d, 4096, c+16)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto l
	}
	goto n
j:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = l2
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = c
	m.StepsLeft = a - 1
	Fn18325(m, 0, 2, 8911219, f)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if o&64 != 0 {
		e = h
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)))
	p = Q - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = p
	if p != 0 {
		e = h
		goto b
	}
	if o&128 != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = h
	goto b
o:
	m.StepsLeft = a - 1
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	e = h
	goto b
k:
	m.StepsLeft = a - 1
	Fn18598(m, c)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn12044(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, x, y, Q, d, z, r, e, g, R, A, B, s, t, C, D int32
	var S, T, E, h, F, i, G, U, V, H, W, u, I, X, J, K int32
	var L, Y, j, f, v, Z, N, O, P, aa, k, l, n, o, p, ab int32
	var q, w, ac, ad, ae, af, ag, ah int32
	c = 0
	x = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto g
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if z == 8 {
		goto h
	}
	H = z
i:
	if H&255 == 6 {
		goto j
	}
	u = 1
	m.StepsLeft = a - 1
	I = Fn690(m, d, u)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	J = I
l:
	j = 0
	f = J
c:
	v = 1
	if x == v {
		q = v
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch Z - 2 {
	case 0:
		goto m
	case 1:
		q = v
		goto d
	default:
	}
	N = 2
	O = l0 - -64
	m.StepsLeft = a - 1
	P = Fn694(m, O, N)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if P == 2 {
		goto n
	}
	q = base.B2i32(P != 0)
d:
	m.StepsLeft = a - 1
	w = Fn11814(m, j, f)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if w == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(b, uint32(w)+16))
	m.StepsLeft = a - 1
	ae = Fn4540(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = ae
	m.StepsLeft = a - 1
	Fn11793(m, l1, 0, ad, q)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if f != 0 {
		goto p
	}
f:
	m.StepsLeft = a
	return
m:
	q = 0
	goto d
b:
	m.StepsLeft = a - 1
	Fn673(m, l, p, k, n, o)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	y = 1
	m.StepsLeft = a - 1
	Fn672(m, y, 2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		k = 0
		l = y
		n = c
		o = c
		p = c
		goto b
	}
a:
	m.StepsLeft = a
	return
k:
	K = 0
	L = *(*int32)(unsafe.Add(b, _consts[94]))
	if L == K {
		goto q
	}
	Y = *(*int32)(unsafe.Add(b, uint32(L)+4))
	k = Y + 16
	l = 5
	n = 0
	o = d
	p = u
	goto b
h:
	r = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, _consts[94]))
	if e == 0 {
		j = r
		f = c
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(r)+16))
	if g == e {
		j = r
		f = c
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if R&1 != 0 {
		goto r
	}
	E = g
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(E)+8))
	F = base.B2i32(h == e)
	if h == e {
		i = F
		goto e
	}
	if h != 0 {
		E = h
		goto s
	}
	i = F
e:
	G = i
t:
	if G != 0 {
		goto u
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	H = V
	goto i
r:
	A = *(*int32)(unsafe.Add(b, uint32(g)+272))
	if A == 0 {
		goto v
	}
	B = A + 1
	s = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = B - 1
	C = 0
	D = base.B2i32(t != C)
	if t == C {
		i = D
		goto e
	}
	S = *(*int32)(unsafe.Add(b, uint32(g)+288))
	T = *(*int32)(unsafe.Add(b, uint32(S+s)))
	if T != e {
		B = t
		s = s + 4
		goto w
	}
	i = D
	goto e
v:
	G = 0
	goto t
u:
	U = *(*int32)(unsafe.Add(b, uint32(d)))
	j = U
	f = c
	goto c
j:
	W = *(*int32)(unsafe.Add(b, uint32(d)))
	J = W
	goto l
q:
	k = K
	l = 9
	n = 34
	o = d
	p = u
	goto b
n:
	k = 0
	l = 9
	n = 2
	o = O
	p = N
	goto b
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
p:
	m.StepsLeft = a - 1
	Fn7460(m, w)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn12100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[95]))))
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
	D = int32(*(*uint8)(unsafe.Add(b, uint32(q&63)+uint32(_consts[96]))))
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
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[95]))))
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
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[95]))))
	a = a + r
	goto a
k:
	n = l
	goto l
g:
	p = o
	goto h
}
func Fn12124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[95]))))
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
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[95]))))
	m.StepsLeft = b - 1
	u = Fn12132(m, D+ca, 0)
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
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[95]))))
	m.StepsLeft = b - 1
	s = Fn12132(m, C+bR, 0)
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
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[95]))))
	m.StepsLeft = b - 1
	q = Fn12132(m, B+bv, 0)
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
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[95]))))
	m.StepsLeft = b - 1
	o = Fn12132(m, A+bc, 0)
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
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[95]))))
	m.StepsLeft = b - 1
	l = Fn12132(m, z+aR, 0)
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[95]))))
	c = c + aP
	goto m
s:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[95]))))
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
	a1 = Fn12124(m, l, l1, l2, l3+1, l4)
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
	a0 = Fn12124(m, l, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto l
	}
	d = k
	goto f
ak:
	m.StepsLeft = b - 1
	aW = Fn12124(m, l, l1, l2, l3, 1)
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
	aV = Fn12124(m, l, R|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto l
	}
	d = k
	goto f
am:
	m.StepsLeft = b - 1
	aS = Fn12124(m, l, l1, l2, l3, l4)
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
	bm = Fn12124(m, o, v, l2, l3+1, l4)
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
	bl = Fn12124(m, o, v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto k
	}
	e = n
	goto e
ac:
	m.StepsLeft = b - 1
	bh = Fn12124(m, o, v, l2, l3, 1)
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
	bg = Fn12124(m, o, ab|v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto k
	}
	e = n
	goto e
ae:
	m.StepsLeft = b - 1
	bd = Fn12124(m, o, v, l2, l3, l4)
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
	bF = Fn12124(m, q, l1, l2, l3+w, w)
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
	bE = Fn12124(m, q, l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto j
	}
	f = p
	goto d
S:
	m.StepsLeft = b - 1
	bA = Fn12124(m, q, l1, l2, l3, 1)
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
	bz = Fn12124(m, q, ai|l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto j
	}
	f = p
	goto d
U:
	m.StepsLeft = b - 1
	bw = Fn12124(m, q, l1, l2, l3, w)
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
	b1 = Fn12124(m, s, l1, l2, l3+1, l4)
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
	b0 = Fn12124(m, s, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto i
	}
	g = r
	goto c
K:
	m.StepsLeft = b - 1
	bW = Fn12124(m, s, l1, l2, l3, 1)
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
	bV = Fn12124(m, s, ap|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto i
	}
	g = r
	goto c
M:
	m.StepsLeft = b - 1
	bS = Fn12124(m, s, l1, l2, l3, l4)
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
	ck = Fn12124(m, u, l1, l2, l3+2, l4)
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
	cj = Fn12124(m, u, l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto h
	}
	h = t
	goto b
C:
	m.StepsLeft = b - 1
	cf = Fn12124(m, u, l1, l2, x, 1)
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
	ce = Fn12124(m, u, aw|l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		goto h
	}
	h = t
	goto b
E:
	m.StepsLeft = b - 1
	cb = Fn12124(m, u, l1, l2, x, l4)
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
func Fn12163(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	s = Fn703(m, f, 1)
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
	Fn678(m, 1, 4, f)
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
	Fn4682(m, v)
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
	u = Fn703(m, b, 2)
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
	Fn678(m, 2, 4, b)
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
	d = Fn12148(m, n)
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
	Fn12154(m, d, p, l0, j, j, j, j)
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
	Fn4682(m, q)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12178(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn690(m, g, k)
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
	p = Fn690(m, h, o)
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
	P = Fn697(m, i, c+12, r)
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
	T = Fn697(m, j, c+8, s)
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
	Fn673(m, D, C, 0, A, B)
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
	Fn672(m, 2, 4)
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
	d = Fn12148(m, n)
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
	Fn12179(m, d, q, l1, X, Y)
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
func Fn12449(m *base.Module, l0 int32, l1 int32) {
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
	Fn4691(m, c)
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
	Fn4691(m, c)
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
	Fn4692(m, c)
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
func Fn12727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn12633(m, l0, l1, h)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8227
	c = l1
	goto b
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if s == 1 {
		goto k
	}
	m.StepsLeft = b - 1
	R = Fn12633(m, l0, 10556544, 3)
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
	Fn12620(m, T, l1, 45)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8227
	goto c
g:
	m.StepsLeft = b - 1
	q = Fn12633(m, l0, l1, 1)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8214
	goto c
f:
	m.StepsLeft = b - 1
	o = Fn12633(m, l0, l1, 1)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8229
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
	Fn12620(m, t, u, 15)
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
	Fn12735(m, l0)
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
	Fn12736(m, l0)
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
func Fn12966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = Fn12958(m, l0, l1, d)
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
	Z = int32(*(*uint8)(unsafe.Add(c, uint32(p)+uint32(_consts[97]))))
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
	af = Fn12956(m, l0, 8388638, 3)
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
	aa = Fn12956(m, l0, e, w)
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
	l = Fn12963(m, l0, k, l3)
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
	ad = Fn12956(m, l0, e, y)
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
	aj = Fn12956(m, l0, 8388638, 3)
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
	ah = Fn12956(m, l0, e, R)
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
	am = Fn12956(m, l0, j, W)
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
func Fn13081(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	p = Fn690(m, g, o)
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
	Fn673(m, r, s, 0, t, q)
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
	U = Fn13008(m, w, c, h, 8359, e+12)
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
	Fn672(m, n, n)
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
	Fn4505(m, 0, 8793108, f)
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
	i = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	m.StepsLeft = b - 1
	K = Fn13008(m, w, c, h, 8360, d+8)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	P = Fn719(m, l1, O)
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
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = 11035472
m:
	m.G0 = d + 16
	goto b
l:
	m.StepsLeft = b - 1
	Fn4600(m, i)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn13476(m, x, l1, c)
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
func Fn13118(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = 8993003
i:
	x = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if x != 0 {
		goto j
	}
	h = 8993003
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
	Fn13114(m, g, g, 115, g, 8957171, f)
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
func Fn13174(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[99]))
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
	Fn673(m, p, o, r, s, q)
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
	Fn13107(m, u, K, L)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13476(m, K, l1, G)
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
	Fn672(m, w, w)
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
	Z = *(*int32)(unsafe.Add(a, _consts[99]))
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
	Fn4505(m, 0, 8793108, d)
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
	Fn4505(m, 0, 8793108, d+16)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn12438(m, 3, 1)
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
func Fn13423(m *base.Module, l0 int32, l1 int32) {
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
	O = Fn710(m, N, 8600759, c+16)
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
	e = 8993003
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
	Y = Fn13424(m, p, X, c+32)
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
	Fn4505(m, 0, 8793108, c)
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
	n = Fn5077(m, e, r, J)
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
	ak = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	goto b
o:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	ab = Fn13424(m, p, aa, c+36)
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
	G = 11210920
x:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	m.StepsLeft = b - 1
	Fn12438(m, 1, ad)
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
	i = Fn18585(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn5014(m, i&-8+24)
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
	ai = *(*int32)(unsafe.Add(a, _consts[69]))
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
func Fn13435(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, R, S, T, o, s, t, U, V, W, u, v, e, w, x int32
	var f, g, y, z, k, X, A, B, Y, C, Z, h, p, D, E, F int32
	var i, j, G, H, I, J, K, aa, ab, ac, ad, ae, L, q, af, ag int32
	var ah, l, N, O, r, P, ai, aj, n, ak, al, am, Q, an, ao, ap int32
	var aq, ar, as int32
	d = m.G0
	c = d + -64
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -8
	m.StepsLeft = b - 1
	S = Fn710(m, R, 8486278, d+-48)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = o - 16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+40))
	if v != 0 {
		goto h
	}
	e = 8993003
i:
	w = 0
	if e == w {
		goto j
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if x == 0 {
		goto k
	}
	f = e
	g = x
	y = w
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = f + 1
	if 0 <= base.I32_extend8_s(g) {
		h = z
		goto d
	}
	k = -1
	X = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if -65 < X {
		i = k
		goto c
	}
	A = f + 2
	B = 224
	if g&B != B {
		h = A
		goto d
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if -65 < Y {
		i = k
		goto c
	}
	C = 240
	if g&C == C {
		goto m
	}
	h = f + 3
d:
	p = y + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D != 0 {
		f = h
		g = D
		y = p
		goto l
	}
	E = 0
	if E < p {
		goto n
	}
	F = E
o:
	i = F
c:
	j = i
e:
	G = *(*int32)(unsafe.Add(a, uint32(c)+56))
	H = 0
	if base.B2i32(H <= G)&base.B2i32(G <= j) == H {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	ad = Fn13424(m, s, ac, d+-16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto q
	}
	L = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if q <= L {
		goto r
	}
	m.StepsLeft = b - 1
	af = Fn5077(m, e, 0, q)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	l = ah
	N = af
s:
	if l < j {
		goto t
	}
	n = L
u:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	al = Fn5072(m, N, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn5072(m, al, n)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5494(m, u, Q)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if n != 0 {
		goto v
	}
f:
	ar = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32))(m, Q)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	U = *(*int32)(unsafe.Add(a, uint32(o)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8793108, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
h:
	e = v
	goto i
j:
	j = -1
	goto e
k:
	j = 0
	goto e
m:
	if g&248 != 240 {
		i = k
		goto c
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	if -65 < Z {
		i = k
		goto c
	}
	h = f + 4
	goto d
n:
	F = p
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(o-12)))
	if I != 0 {
		goto w
	}
x:
	K = 11210920
y:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	m.StepsLeft = b - 1
	Fn12438(m, 1, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J != 0 {
		K = J
		goto y
	}
	goto x
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	l = q
	N = 0
	goto s
t:
	O = *(*int32)(unsafe.Add(a, uint32(c)+48))
	r = j - l
	if uint32(O) < uint32(r) {
		goto z
	}
	P = r
A:
	m.StepsLeft = b - 1
	ai = Fn5077(m, e, l+P, r)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = ai
	goto u
z:
	P = O
	goto A
v:
	ap = *(*int32)(unsafe.Add(a, _consts[69]))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn13545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn13546(m, l0, l1)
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
	x = Fn13547(m, l0, c)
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
	p = Fn1659(m, o+16, z, f, f, 1)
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
	Fn4682(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l1&256 != 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, _consts[18]))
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
	e = Fn5014(m, d&-8+24)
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
func Fn13588(m *base.Module, l0 int32, l1 int32) {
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
	F = Fn697(m, g, c+12, v)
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
	Fn673(m, k, j, 0, i, h)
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
	Fn672(m, s, 3)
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
	Fn13587(m, t, r, p, l1, q)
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
	z = Fn694(m, y, x)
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
	Fn18325(m, 0, 2, 8759851, c)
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
func Fn13640(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, e, i, g, n, j, c, A, B, C, o, p, D, q, r, E int32
	var F, G, H, I, J, s, t, d, k, K, u, v, L, w, x, N int32
	var O, P, Q, R, y, f, S, l, h int32
	z = m.G0
	e = z - 16
	m.G0 = e
	i = 38
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g == 0 {
		h = i
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n <= 0 {
		h = i
		goto c
	}
	j = g + n<<2 - 4
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A != 1970170211 {
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	switch B {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
a:
	s = j - 4
	if uint32(g) <= uint32(s) {
		j = s
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if t <= 0 {
		h = i
		goto c
	}
	d = g + t<<2 - 4
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if K == 1970170211 {
		goto k
	}
f:
	y = d - 4
	if uint32(g) <= uint32(y) {
		d = y
		goto j
	}
	h = i
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return h
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = l
	h = 0
	goto c
b:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	l = S
	goto e
i:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if J == 10 {
		l = c
		goto e
	}
	goto a
h:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	switch C - 4 {
	case 0:
		l = c
		goto e
	default:
		goto a
	case 2:
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+96))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if q == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, p, 8479185)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	if r == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, e+8)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	if G != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I != 13 {
		goto a
	}
	f = j
	goto b
d:
	m.StepsLeft = b
	return 0
k:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if u == 0 {
		f = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+96))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if w == 0 {
		f = d
		goto b
	}
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, v, 8479185)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if x == 0 {
		f = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, k, e+8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	if P != 0 {
		f = d
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R&-2 != 14 {
		f = d
		goto b
	}
	goto f
	goto f
}
func Fn13733(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var s, t, i, Q, n, R, S, u, o, v, w, x, g, c, y, d int32
	var j, z, T, U, A, p, B, k, C, e, D, l, f, V, E, F int32
	var G, H, q, I, J, r, h, K, L int32
	var N, O, P int64
	_ = V
	s = l0 + l2*1348
	t = s + 52
	i = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if i != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(t)+12))
		n = i + Q*44
	} else {
		n = 0
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	S = base.I32_div_u_s(R, int32(40))
	if uint32(i) < uint32(n) {
		u = 32
		o = l1 + l2*452
		N = int64(*(*int32)(unsafe.Add(a, uint32(o)+48)))
		O = N * base.I64_extend_i32_u(S)
		v = base.I32_wrap_i64(int64(uint64(O+O>>63+32768) >> 16))
		if u <= v {
			w = u
		} else {
			w = v
		}
		x = *(*int32)(unsafe.Add(a, uint32(o+48)+216))
		g = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if x == 0 {
			} else {
				c = w
				y = x
				d = o + 268
				j = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					z = *(*int32)(unsafe.Add(a, uint32(d+24)))
					if z&1 == 0 {
						r = c
						h = j
					} else {
						T = *(*int32)(unsafe.Add(a, uint32(t)+24))
						U = int32(*(*int8)(unsafe.Add(a, uint32(g)+13)))
						if base.B2i32(z&2 == 0)^base.B2i32(T == U) != 0 {
							r = c
							h = j
						} else {
							A = d + 12
							p = int32(*(*int16)(unsafe.Add(a, uint32(g))))
							B = *(*int32)(unsafe.Add(a, uint32(d)))
							k = p - B
							C = 31
							e = k >> (uint(C) % 32)
							D = *(*int32)(unsafe.Add(a, uint32(A)))
							l = p - D
							f = l >> (uint(C) % 32)
							V = base.B2i32(uint32(l^f-f) < uint32(k^e-e))
							if uint32(l^f-f) < uint32(k^e-e) {
								E = A
							} else {
								E = d
							}
							if uint32(l^f-f) < uint32(k^e-e) {
								F = D
							} else {
								F = B
							}
							G = p - F
							H = G >> 31
							P = base.I64_extend_i32_u(G^H-H) * N
							q = base.I32_wrap_i64(int64(uint64(P+P>>63+32768) >> 16))
							if q < c {
								I = E
							} else {
								I = j
							}
							if c < q {
								J = c
							} else {
								J = q
							}
							r = J
							h = I
						}
					}
					K = y - 1
					if K != 0 {
						c = r
						y = K
						d = d + 28
						j = h
						continue
					}
					break
					break
				}
				if h == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(g)+20)) = h
				}
			}
			L = g + 44
			if uint32(L) < uint32(n) {
				g = L
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn14117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, d, q, G, c, H, r, e, k, f, I, g, J, s, t, l int32
	var u, n, v, w, h, x, K, y, L, i, z, A, o, B, N, C int32
	var O, p, D, P, Q, E, j int32
	F = m.G0
	d = F - 16
	m.G0 = d
	q = 6
	if l1 < 0 {
		j = q
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G <= l1 {
		j = q
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = H + l3
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= uint32(e) {
		goto c
	}
	k = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = (k + int32(uint32(k)>>2) + 1024) & -1024
	if uint32(f) < uint32(r) {
		k = f
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	g = Fn13607(m, I, 1, e, f, c, d+12)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		j = s
		goto a
	}
	t = -1
	l = l2 - c
	if l < 0 {
		goto f
	}
	u = l
g:
	if uint32(e) <= uint32(l) {
		goto h
	}
	n = u
i:
	if base.B2i32(c == 0)|base.B2i32(g == c) != 0 {
		i = g
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v <= 0 {
		i = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 0 {
		goto k
	}
l:
	y = h + 4
	if uint32(y) < uint32(w+v<<2) {
		h = y
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = L
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	if n < 0 {
		goto m
	}
	z = i + n
n:
	A = z
	o = i
o:
	B = l1 << 2
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(B+N))) = l3
	C = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 0 {
		goto p
	}
	D = C
q:
	*(*int32)(unsafe.Add(a, uint32(O+B))) = D
	if l3 != 0 {
		goto r
	}
	E = p
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E + l3
	j = C
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
c:
	A = l2
	o = c
	goto o
e:
	m.StepsLeft = b
	return 0
f:
	u = t
	goto g
h:
	n = t
	goto i
k:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + (x - c)
	goto l
m:
	z = l2
	goto n
p:
	D = o + p
	goto q
r:
	if l3 != 0 {
		goto t
	}
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = Q
	goto s
t:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, P+p, A, l3)
	goto u
}
func Fn14621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn14600(m, l0, i, 13)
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
	D = Fn2123(m, C, i, 13)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = D
d:
	n = 0
	m.StepsLeft = b - 1
	E = Fn14607(m, l0, n, n)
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
	Fn14552(m, l0, 8684444)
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
	Fn14552(m, l0, 8684444)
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
	Fn14568(m, l0, l1, d, v, f, e, u, s, t)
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
func Fn14630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	G = Fn14607(m, l0, g, g)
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
	Fn14657(m, l0, l1, 8, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn14551(m, l0, 512)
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
	Fn14554(m, l0, 8771176)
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
	Q = Fn14607(m, l0, l2, y)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn14562(m, l0, 8718554)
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
	Fn14600(m, l0, l, 2)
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
	E = Fn2123(m, D, l, 2)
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
	Fn14554(m, l0, 8737169)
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
func Fn14671(m *base.Module, l0 int32) {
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
	Fn14546(m, l0, E)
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
	Fn14546(m, l0, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+552)) = 0
	O = *(*int32)(unsafe.Add(b, uint32(l0)+556))
	m.StepsLeft = a - 1
	Fn14546(m, l0, O)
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
	Fn14546(m, l0, p)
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
	Fn14546(m, l0, H)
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
	Fn14546(m, l0, w)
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
	Fn14546(m, l0, R)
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
	Fn14546(m, l0, D)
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
	Fn14546(m, l0, W)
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
func Fn14672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	k = Fn14547(m, l0, int32(4)<<(uint(d)%32))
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
	j = Fn14548(m, l0, 512)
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
	G = Fn18512(m, base.F64_mul(x, base.F64_convert_i32_u(int32(int64(f<<(uint(d)%32))+int64(c)))), w)
	b = m.M
	a = m.StepsLeft
	y = float64(65535)
	z = float64(0.5)
	C = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(G, y), z)))
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(C)
	o = 2
	m.StepsLeft = a - 1
	H = Fn18512(m, base.F64_mul(x, base.F64_convert_i32_u(int32(int64((f+1)<<(uint(d)%32))+int64(c)))), w)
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
func Fn14759(m *base.Module, l0 int32) int32 {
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
	u = Fn14537(m, c+12, l0)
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
	w = Fn14537(m, c+12, l0)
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
	y = Fn14537(m, c+8, l0)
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
	C = Fn14455(m, q, p)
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
	E = Fn14757(m, l0, d, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[100])))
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
	A = Fn14456(m, q, p)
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
	Fn14457(m, d)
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
	r = Fn14535(m, l0)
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
	P = Fn14539(m, c+4, l0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[101])))
	S = *(*int32)(unsafe.Add(b, uint32(R+i<<2)))
	T = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(S+k))) = T
	j = j + 1
	k = k + 4
	goto k
}
func Fn14890(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[102]))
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
	Fn673(m, l, o, n, q, p)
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
	ah = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[103])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	if ag != 0 {
		goto o
	}
	if 255 < uint32(g) {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	if L != -1 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))) = g
	*(*int32)(unsafe.Add(a, uint32(c+g<<2)+uint32(_consts[104]))) = 127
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
	Fn672(m, x, 2)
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
	Y = Fn697(m, u, e+12, H)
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
	U = *(*int32)(unsafe.Add(a, _consts[102]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))) = -1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))) = g
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c+L<<2)+uint32(_consts[104]))) = 0
	goto q
}
func Fn14927(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[102]))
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
	Fn673(m, i, g, h, e, f)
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
	base.MemoryCopy(m, j, int32(11344784), int32(36))
	J = base.F32_demote_f64(I)
	*(*float32)(unsafe.Add(a, uint32(j)+16)) = J
	m.StepsLeft = b - 1
	af = Fn14801(m, ad, j, base.F32_add(J, float32(8)), float32(0))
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
	Fn672(m, w, w)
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
	X = Fn697(m, t, k+12, F)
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
	T = *(*int32)(unsafe.Add(a, _consts[102]))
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
	v = Fn700(m, u, G)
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
func Fn15426(m *base.Module, l0 int32, l1 int32) int32 {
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
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(ap)+uint32(_consts[105]))))
	L = l1 + aq
l:
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar)+uint32(_consts[105]))))
	N = L + as
k:
	at = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at)+uint32(_consts[105]))))
	O = N + au
j:
	av = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(av)+uint32(_consts[105]))))
	P = O + aw
i:
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(l0+l1-1))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(ax)+uint32(_consts[105]))))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(az)+uint32(_consts[105]))))
	Q = ay + (P + aA)
	if 108 < uint32(Q) {
		goto a
	}
	R = int32(*(*int8)(unsafe.Add(b, uint32(Q)+uint32(_consts[106]))))
	if R < 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(R<<2)+uint32(_consts[107])))
	l = *(*int32)(unsafe.Add(b, uint32(S)+4))
	m.StepsLeft = a - 1
	aB = Fn18585(m, l)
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
	aE = Fn18479(m, s)
	b = m.M
	a = m.StepsLeft
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	m.StepsLeft = a - 1
	aG = Fn18479(m, aF)
	b = m.M
	a = m.StepsLeft
	Z = aE - aG
p:
	if Z == 0 {
		k = S
		goto b
	}
a:
	t = 13584000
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
	aN = Fn18585(m, j)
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
	aQ = Fn18479(m, J)
	b = m.M
	a = m.StepsLeft
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	m.StepsLeft = a - 1
	aS = Fn18479(m, aR)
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
	aC = Fn18479(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aD = Fn18479(m, p)
	b = m.M
	a = m.StepsLeft
	if aC != aD {
		r = c
		s = d
		goto c
	}
	goto y
r:
	v = 13584000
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
	aH = Fn18585(m, i)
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
	aK = Fn18479(m, D)
	b = m.M
	a = m.StepsLeft
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	m.StepsLeft = a - 1
	aM = Fn18479(m, aL)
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
	aI = Fn18479(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aJ = Fn18479(m, A)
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
	aO = Fn18479(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aP = Fn18479(m, G)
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
func Fn15618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	i = Fn15605(m, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	l = Fn4536(m, t, l2, l3)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	e = Fn4990(m)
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
	Fn3240(m, v, g, g, l0, o, c+16, g, g)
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
	Fn4600(m, h)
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
	q = Fn4568(m, d)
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
	Fn4682(m, c+16)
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
	Fn4505(m, 0, 8743597, c)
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
func Fn15744(m *base.Module, l0 int32, l1 int32) {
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
	aa = Fn710(m, Z, 8799523, c+32)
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
	Fn4505(m, D, 8739926, D)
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
	ah = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	ai = Fn528(m, ah, 0, 8906039, c)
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
	aA = Fn18572(m, q+16, d+16, Q)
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
	av = Fn4520(m, d)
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
	Fn4499(m, 2, 8940280, c+16)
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
func Fn15800(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn710(m, B, 8805808, d+-48)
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
	K = *(*int32)(unsafe.Add(a, _consts[110]))
	h = d + -16
	if h != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[111])) = K
	*(*int32)(unsafe.Add(a, _consts[112])) = 1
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
	u = Fn4482(m, 0, 8789133, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	m.StepsLeft = b - 1
	Fn15801(m, o, u)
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
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	x = d + -16
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, _consts[112])) = U
	V = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, _consts[111])) = V
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d + -4
	m.StepsLeft = b - 1
	z = Fn710(m, y, 8596228, d+-32)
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
	Fn685(m, 1)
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
	Fn4505(m, n, 8719913, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
i:
	L = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	N = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	goto j
d:
	m.StepsLeft = b - 1
	Fn15801(m, o, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	i = f + 16
	j = 8898631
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
	Fn18598(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn15872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn15867(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	B = Fn3163(m, A)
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
	p = Fn3170(m, J, o, o, c+12)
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
	g = Fn5014(m, e&-8+24)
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
	Fn4966(m, f)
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
	Fn15873(m, l0)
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
	h = Fn5017(m, l+n, n, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	G = Fn3170(m, E, h, F+1, c+12)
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
	Fn4966(m, h)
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
func Fn15903(m *base.Module, l0 int32) int32 {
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
	c = Fn15823(m, w)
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
	Fn4399(m, c, l0)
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
	Fn15801(m, f, E)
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
	Fn15803(m, f)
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
func Fn16046(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4543(m, h)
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
	J = Fn4586(m, i, e)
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
	C = Fn4420(m, l0)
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
	V = Fn4588(m, i, Q, f)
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
	T = Fn4574(m, i, x, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16061(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = Fn5019(m, s, 2, e, 0)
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
	F = *(*int32)(unsafe.Add(a, _consts[27]))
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
func Fn16180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, j, r, s, t, u, v, w, x, f, c, y, z, A, k int32
	var l, h, B, C, D, E, F, G, H, I, J, K, L, N, d, O int32
	var n, P, o, Q, R, g int32
	var i, S, p float64
	q = m.G0
	e = q - 32
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	m.StepsLeft = b - 1
	r = Fn4756(m, l1, e+28, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 4 {
		goto e
	}
	m.StepsLeft = b - 1
	w = Fn16190(m, j, l1, e+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = w
f:
	if f == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	d = base.B2i32(N != 1)
a:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if O == 0 {
		g = d
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	o = P - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		g = d
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4681(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	g = d
d:
	m.G0 = e + 32
	m.StepsLeft = b
	return g
b:
	m.StepsLeft = b
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	u = Fn16189(m, j, t, e+8)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	f = u
	goto f
g:
	g = 0
	goto d
c:
	d = 1
	goto a
h:
	c = f
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 3 {
	case 0:
		goto c
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	default:
	}
q:
	d = 0
	goto a
p:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	c = L + 8
	goto i
o:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d = base.B2i32(K != 0)
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if G == 17 {
		goto c
	}
	m.StepsLeft = b - 1
	H = Fn4722(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	d = H
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	d = base.B2i32(D != 0)
	goto a
l:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto c
	}
	h = 0
	if l == h {
		d = h
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if B == 48 {
		d = h
		goto a
	}
	goto c
k:
	i = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(i, i) != 0 {
		goto r
	}
	p = i
s:
	if base.F64_ne(p, float64(0)) != 0 {
		goto c
	}
	goto q
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(z != 0)
	goto a
r:
	m.StepsLeft = b - 1
	Fn4698(m, 18)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	p = S
	goto s
}
func Fn16246(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, p, q, r, s, t, u, v, w, x, y, z, A, f, B int32
	var g, C, c, D, E, F, j, G, d, H, I, J, K, L, N, h int32
	var O, P, Q, R, e int32
	var k, S, l, n int64
	_, _, _ = u, w, L
	i = 0
	if l0 == i {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	if 2147483391 < uint64(l1) {
		e = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	f = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = base.I32_wrap_i64(l1)
	C = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	c = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f == c {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[113]))
	if E != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
b:
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	o = Fn16244(m, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return o
	}
a:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	if q != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
h:
	r = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 13710252
	v = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = v - s
	w = 13710288
	x = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = x - 1
	goto i
f:
	m.StepsLeft = b
	return l0
g:
	F = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(F) < uint32(g) {
		goto j
	}
k:
	j = c - f
	if j <= 0 {
		goto c
	}
	k = int64(*(*uint32)(unsafe.Add(a, _consts[118])))
	S = *(*int64)(unsafe.Add(a, _consts[121]))
	l = base.I64_extend_i32_u(j)
	if k < S-l {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, _consts[122]))
	if n <= 0 {
		goto c
	}
	if n-l <= k {
		e = 0
		goto b
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	d = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		e = 0
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 13710252
	N = *(*int32)(unsafe.Add(a, _consts[118]))
	h = N + (J - f)
	*(*int32)(unsafe.Add(a, _consts[118])) = h
	O = *(*int32)(unsafe.Add(a, _consts[123]))
	if uint32(h) <= uint32(O) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[123])) = h
	m.StepsLeft = b
	return d
j:
	*(*int32)(unsafe.Add(a, _consts[120])) = g
	goto k
l:
	m.StepsLeft = b
	return d
}
func Fn16262(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, h, u, v, w, d, x, y, z, A, B, e int32
	var C, D, E, f, F, G, i, H, c, I, j, g int32
	var k, l, n, o int64
	_ = D
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	if p != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	q = Fn16243(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		m.StepsLeft = b
		return 12231328
	}
d:
	s = *(*int32)(unsafe.Add(a, _consts[113]))
	if s != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	i = m.T0[G].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto b
	}
	m.StepsLeft = b
	return 12231328
a:
	m.StepsLeft = b
	return 0
b:
	if l0 != 0 {
		goto f
	}
	j = 1000000000
g:
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return c
e:
	t = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	h = m.T0[t].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(v) <= 23 {
		goto h
	}
i:
	k = *(*int64)(unsafe.Add(a, _consts[121]))
	if k <= 0 {
		goto c
	}
	l = int64(*(*uint32)(unsafe.Add(a, _consts[118])))
	n = base.I64_extend_i32_s(h)
	if k-n <= l {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = 0
c:
	w = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	d = m.T0[w].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[118]))
	e = z + B
	*(*int32)(unsafe.Add(a, _consts[118])) = e
	C = *(*int32)(unsafe.Add(a, _consts[123]))
	if uint32(C) < uint32(e) {
		goto l
	}
m:
	D = 13710288
	E = *(*int32)(unsafe.Add(a, _consts[119]))
	f = E + 1
	*(*int32)(unsafe.Add(a, _consts[119])) = f
	F = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(f) <= uint32(F) {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = f
	c = d
	goto b
h:
	*(*int32)(unsafe.Add(a, _consts[120])) = 24
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[126])) = 1
	o = *(*int64)(unsafe.Add(a, _consts[122]))
	if base.B2i32(o == 0)|base.B2i32(l < o-n) != 0 {
		goto c
	}
	m.StepsLeft = b
	return 12231328
k:
	m.StepsLeft = b
	return 12231328
l:
	*(*int32)(unsafe.Add(a, _consts[123])) = e
	goto m
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	j = I
	goto g
}
func Fn16306(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, j, k, q, r, s, g, e, l, n, t, u, v, w, h int32
	var x, f, o, i, y, c int32
	p = m.G0
	d = p - 32
	m.G0 = d
	j = 8395119
	if l0 == 0 {
		c = j
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	switch k - 109 {
	case 0, 9:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto g
	default:
	}
	if k == 186 {
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8718554
	m.StepsLeft = b - 1
	Fn16233(m, 21, 8529037, d+16)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 195365
	*(*int32)(unsafe.Add(a, uint32(d))) = 8652203
	m.StepsLeft = b - 1
	Fn16233(m, 21, 8777808, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = 8652176
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	if s != 0 {
		c = j
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if e == 0 {
		f = g
		goto d
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	n = 514
	if l&n != n {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if t != 1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = u
i:
	if h != 0 {
		c = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = x
d:
	switch f - 100 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	if f != 516 {
		goto l
	}
	c = 8813357
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	if int32(1)<<(uint(i)%32)&21037060 != 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[128])))
	c = y
	goto a
h:
	i = 0
	goto f
e:
	if l&1 != 0 {
		f = g
		goto d
	}
	m.StepsLeft = b - 1
	v = Fn16251(m, e, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	h = v
	goto i
l:
	o = f & 255
	if uint32(o) <= 28 {
		i = o
		goto f
	}
	c = 8523106
	goto a
k:
	c = 8680656
	goto a
j:
	c = 8680400
	goto a
m:
	c = 8523106
	goto a
}
func Fn16400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, w, k, l, x, n, o, y, z, p, i, A, f, q, r, B int32
	var s, t, C, D, u, j, E, d, F, G, H, e, I, g, J, K int32
	var h, L, v, N int32
	c = l3
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if w != 0 {
		goto f
	}
g:
	if c < 0 {
		goto h
	}
	if c == 0 {
		goto i
	}
	if l2 != 0 {
		e = c
		goto c
	}
	h = 0
b:
	L = 249
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h
a:
	m.StepsLeft = b
	return
f:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = k
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(k)
	goto g
d:
	if c == -12 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16414(m, v, c, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+83)))
	if x != 0 {
		v = l
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	o = l1 - n
	y = base.I32_div_u_s(o, int32(20))
	if o < 0 {
		goto j
	}
	p = y
k:
	i = n + p*20
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if A != 0 {
		goto l
	}
	d = i
m:
	if c == -3 {
		goto n
	}
	if l2 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	if c != -12 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = G + 1
	m.StepsLeft = b
	return
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	p = z - 1
	goto k
l:
	f = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if B != 0 {
		v = r
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	t = f - s
	C = base.I32_div_u_s(t, int32(20))
	if t < 0 {
		goto p
	}
	u = C
q:
	j = s + u*20
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if E != 0 {
		f = j
		goto o
	}
	d = j
	goto m
p:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	u = D - 1
	goto q
n:
	F = 253
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	m.StepsLeft = b
	return
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn16258(m, I, base.I64_extend_i32_u(e+1))
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	if g == 0 {
		goto r
	}
	if e != 0 {
		goto s
	}
t:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(g+e))) = uint8(K)
	h = g
	goto b
u:
	m.StepsLeft = b - 1
	H = Fn18585(m, l2)
	a = m.M
	b = m.StepsLeft
	e = H & 1073741823
	goto c
i:
	if l2 != 0 {
		goto u
	}
	h = 0
	goto b
e:
	m.StepsLeft = b
	return
r:
	h = 0
	goto b
s:
	base.MemoryCopy(m, g, l2, e)
	goto t
}
func Fn16429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, k, l, f, n, o, g, p, q, r, s, t, u, v, w int32
	var h, x, d, i, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, j, L, N int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch l1 - 206 {
	case 0, 35, 36, 48, 50:
		goto c
	default:
	case 12, 13, 42, 44, 64, 75, 77, 80, 87, 91, 108:
		goto d
	case 17, 27, 28, 40, 43, 45, 49, 51, 58, 65, 74, 76, 107:
		goto e
	case 34, 41, 53, 54, 59:
		goto f
	case 37:
		goto g
	case 47, 103:
		goto h
	case 60, 67:
		goto i
	case 70, 104, 105, 106, 109:
		goto j
	case 83, 88:
		goto k
	case 85:
		goto l
	case 111, 112, 113:
		goto m
	}
b:
	m.StepsLeft = a
	return
m:
	j = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if j == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn16239(m, L, j)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
l:
	I = *(*int32)(unsafe.Add(b, uint32(c)))
	J = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	m.StepsLeft = a - 1
	Fn16240(m, I, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
k:
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	G = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	Fn16237(m, F, G)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return
j:
	C = *(*int32)(unsafe.Add(b, uint32(c)))
	D = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	Fn16641(m, C, D)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return
i:
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	A = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	Fn16240(m, z, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	if h == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	d = h
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+36))
	m.StepsLeft = a - 1
	Fn16641(m, x, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto n
	}
	goto b
g:
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	v = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	Fn16643(m, u, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	s = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	Fn16639(m, r, s)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	g = *(*int32)(unsafe.Add(b, uint32(l2)))
	if g == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn16416(m, p, g)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	f = *(*int32)(unsafe.Add(b, uint32(l2)))
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn16239(m, n, f)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(l2)))
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn16640(m, k, e, 1)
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
}
func Fn16525(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, b, v, w int32
	var n, o, p, q, r, s, t, u, x, c int64
	d = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	n = base.I64_extend_i32_u(d) & 255
	e = l1 + 4
	if 0 <= d {
		c = n
		b = e
	} else {
		f = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
		o = base.I64_extend_i32_u(f)&255 ^ n<<7
		if f < 0 {
			g = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
			p = base.I64_extend_i32_u(g)&255 ^ o<<7
			if g < 0 {
				h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
				q = base.I64_extend_i32_u(h)&255 ^ p<<7 ^ 270548992
				if 0 <= h {
					c = q
					b = l1 + 7
				} else {
					i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
					r = base.I64_extend_i32_u(i)&255 ^ q<<7 ^ 16384
					if 0 <= i {
						c = r
						b = l1 + 8
					} else {
						j = int32(*(*int8)(unsafe.Add(a, uint32(l1)+9)))
						s = base.I64_extend_i32_u(j)&255 ^ r<<7 ^ 16384
						if 0 <= j {
							c = s
							b = l1 + 9
						} else {
							k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
							t = base.I64_extend_i32_u(k)&255 ^ s<<7 ^ 16384
							if 0 <= k {
								c = t
								b = l1 + 10
							} else {
								l = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
								u = base.I64_extend_i32_u(l)&255 ^ t<<7 ^ 16384
								if 0 <= l {
									c = u
									b = l1 + 11
								} else {
									x = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
									c = x | u<<8 ^ 32768
									b = l1 + 12
								}
							}
						}
					}
				}
			} else {
				c = p ^ 2113536
				b = l1 + 6
			}
		} else {
			c = o & 16383
			b = l1 + 5
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(v)
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 0
	w = (b-e+1)&255 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(w)
	return
}
func Fn16544(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N int32
	_, _, _, _ = q, s, H, J
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if c == 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(e) <= uint32(c) {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(f) <= uint32(c) {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(c) < uint32(h) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(w) <= uint32(l1) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(x) <= uint32(l1) {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(z) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[113]))
	if l != 0 {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if j == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn16238(m, l0, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = c
	goto b
a:
	m.StepsLeft = b
	return
h:
	n = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = 13710252
	r = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = r - o
	s = 13710288
	t = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = t - 1
	goto i
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if B != 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, _consts[113]))
	if D != 0 {
		goto k
	}
l:
	L = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = l1
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn16238(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	E = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 13710252
	I = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = I - F
	J = 13710288
	K = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = K - 1
	goto l
}
func Fn16595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, f, d, t, G, H, j, c, I, u, v, w, k, l, J, e int32
	var x, K, y, L, z, A, g, N, B, h, n, o, p, O, C int32
	var q, D, P, Q, R, r, i, s, E int64
	F = m.G0
	f = F - 16
	m.G0 = f
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	d = 2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d < l1 {
		d = d << 1
		goto d
	}
	t = *(*int32)(unsafe.Add(b, _consts[129]))
	if t != 0 {
		goto e
	}
f:
	j = d*60 + 16
	m.StepsLeft = a - 1
	c = Fn16244(m, base.I64_extend_i32_u(j))
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	u = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = u
	o = 7
	p = u
	s = q
c:
	m.StepsLeft = a - 1
	Fn16553(m, p)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	C = o
	E = s
i:
	*(*int64)(unsafe.Add(b, uint32(l2))) = E
	m.G0 = f + 16
	m.StepsLeft = a
	return C
g:
	if j != 0 {
		goto j
	}
k:
	v = c + 16
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = v
	w = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = v + d*56
	if l1 <= w {
		h = 0
		n = 1
		i = q
		goto b
	}
	k = 1
	l = 0
	D = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = J + l
	m.StepsLeft = a - 1
	x = Fn16668(m, l0, e, l0+48, D)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if x == 0 {
		goto m
	}
	A = x
n:
	R = *(*int64)(unsafe.Add(b, uint32(e+8)))
	o = A
	p = c
	s = R
	goto c
e:
	m.StepsLeft = a - 1
	G = m.T0[t].(func(*base.Module, int32) int32)(m, 100)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
	goto f
a:
	m.StepsLeft = a
	return 0
j:
	base.MemoryFill(m, c, int32(0), j)
	goto k
b:
	if n != 0 {
		C = h
		E = i
		goto i
	}
	o = h
	p = c
	s = i
	goto c
o:
	h = g
	n = B
	i = r
	goto b
p:
	m.StepsLeft = a - 1
	g = Fn16667(m, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(z)))
	B = base.B2i32(g == 0)
	if l1 <= k {
		h = g
		n = B
		i = r
		goto b
	}
	if g == 0 {
		k = k + 1
		l = l + 56
		D = r
		goto l
	}
	goto o
m:
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = 0
	m.StepsLeft = a - 1
	y = Fn16669(m, e, f+8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	z = e + 8
	P = *(*int64)(unsafe.Add(b, uint32(f)+8))
	Q = *(*int64)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(z))) = P + Q
	if y == 0 {
		goto p
	}
	A = y
	goto n
}
func Fn16608(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, e, i, t, j, k, u, v, w, x, l, y, z, n, A int32
	var o, B, g, C, D, E, d, F, f, G, H, I, p, J, q, K int32
	var r, L, h int32
	s = m.G0
	c = s - 32
	m.G0 = c
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	if 19 <= e {
		goto c
	}
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(j)
	k = 1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+70)))
	*(*uint16)(unsafe.Add(a, uint32(l0+e<<(uint(k)%32)+72))) = uint16(u)
	v = e + k
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	x = w & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(x)
	l = l0 + 120
	y = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l+e<<2))) = y
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(j)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = l0 + 116
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	m.StepsLeft = b - 1
	o = Fn16615(m, z, l1, n, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	q = o
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	r = K - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(r)
	L = *(*int32)(unsafe.Add(a, uint32(l+base.I32_extend8_s(r)<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = L
	h = q
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 79632
	*(*int32)(unsafe.Add(a, uint32(c))) = 8557890
	i = 11
	m.StepsLeft = b - 1
	Fn16233(m, i, 8777808, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		h = i
		goto b
	}
a:
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	if C != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(g)+72))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if F&32 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn16289(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 79646
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8557890
	p = 11
	m.StepsLeft = b - 1
	Fn16233(m, p, 8777808, c+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = p
	goto e
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if D == E {
		h = 0
		goto b
	}
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = *(*int32)(unsafe.Add(a, uint32(f)+144))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = H - 1
	goto i
}
func Fn16655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, u, f, j, k, I, v, w, d, g, J, K, L, N, O, P int32
	var x, Q, R, S, T, U, V, l, y, z, A, W, h, n, B, q int32
	var r, C, D, E, s, F, t, e, i, X, Y, Z, aa, ab, ac, G int32
	var ad, ae, af, ag, ah, ai, o, aj, H, c int32
	p = 0
	u = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	f = u - l3
	if f <= p {
		goto h
	}
	if l4 <= f {
		goto i
	}
	m.StepsLeft = b - 1
	A = Fn16655(m, l0, l1+f, l2, u, l4-f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if A != 0 {
		c = A
		goto a
	}
	h = f
j:
	n = 0
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if h == n {
		t = n
		goto c
	}
	q = l1
	r = B + l3
	C = h
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if D == E {
		goto l
	}
	t = D - E
c:
	if t == 0 {
		c = n
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if X&4 == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(Y) < uint32(Z) {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if aa == 0 {
		H = B
		goto m
	}
	m.StepsLeft = b - 1
	ab = Fn16321(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	o = ab
e:
	if o != 0 {
		c = o
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	H = aj
m:
	if h != 0 {
		goto n
	}
o:
	c = 0
a:
	m.StepsLeft = b
	return c
h:
	if l4 <= 0 {
		c = p
		goto a
	}
	j = l1
	k = l4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if I == 0 {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if J&4 == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+28))
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(K) < uint32(L) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if N == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	O = Fn16321(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	l = O
g:
	if l != 0 {
		c = l
		goto a
	}
r:
	y = 0
	if k == y {
		c = y
		goto a
	}
	z = 0
	base.MemoryFill(m, j, z, k)
	m.StepsLeft = b
	return z
q:
	v = 1
	w = k - v
	if w != 0 {
		j = j + v
		k = w
		goto p
	}
	c = p
	goto a
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if x != 0 {
		c = x
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+156))
	R = *(*int32)(unsafe.Add(a, uint32(g)+168))
	if uint32(R) < uint32(Q) {
		goto s
	}
	m.StepsLeft = b - 1
	U = Fn16323(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		l = U
		goto g
	}
b:
	m.StepsLeft = b
	return 0
s:
	m.StepsLeft = b - 1
	S = Fn16322(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	l = S
	goto g
i:
	h = l4
	goto j
l:
	s = 1
	F = C - s
	if F != 0 {
		q = q + s
		r = r + s
		C = F
		goto k
	}
	t = n
	goto c
d:
	G = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if G != 0 {
		c = G
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+156))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+168))
	if uint32(ae) < uint32(ad) {
		goto t
	}
	m.StepsLeft = b - 1
	ah = Fn16323(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	o = ah
	goto e
t:
	m.StepsLeft = b - 1
	af = Fn16322(m, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	o = af
	goto e
n:
	base.MemoryCopy(m, l1, l3+H, h)
	goto o
}
func Fn16764(m *base.Module, l0 int32) {
	a := m.StepsLeft
	b := m.M
	var h, c, l, n, o, d, p, q, r, s, t, u, v, w, x, y int32
	var z, i, A, B, C, D, E, f, F, G, H, I, J, K, L, N int32
	var j, e, R, O, k, g, P, S, T, Q int32
	h = 0
	if l0 == h {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c < 2 {
		goto a
	}
	l = c - 1
	n = 3
	o = l & n
	if uint32(n) <= uint32(c-2) {
		goto b
	}
	D = h
	E = c
c:
	f = E*48 + l0 - 76
	F = D
	G = o
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 48
	I = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	*(*uint8)(unsafe.Add(b, uint32(f+H))) = uint8(I)
	J = F | I
	K = G - 1
	if K != 0 {
		f = f - H
		F = J
		G = K
		goto d
	}
	L = J
e:
	N = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+20)) = uint8(N)
	if L&16 == N {
		goto a
	}
	j = c*48 + l0 - 28
	e = c
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 2 <= e {
		goto g
	}
h:
	O = 1
	if e <= O {
		goto i
	}
	k = e
j:
	g = l0 + k*48 - 76
	P = k - 1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	T = S | 64
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(T)
	Q = P - 1
	if 0 < Q {
		g = g - 48
		P = Q
		goto k
	}
a:
	m.StepsLeft = a
	return
b:
	d = c*48 + l0 - 220
	p = h
	q = c
	r = l & -4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 192
	t = d + 144
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	*(*uint8)(unsafe.Add(b, uint32(d+s))) = uint8(u)
	v = d + 96
	w = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	x = d + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(y)
	*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(w)
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	*(*uint8)(unsafe.Add(b, uint32(x))) = uint8(z)
	i = z | (y | (w | (p | u)))
	A = 4
	B = q - A
	C = r - A
	if C != 0 {
		d = d - s
		p = i
		q = B
		r = C
		goto l
	}
	if o == 0 {
		L = i
		goto e
	}
	D = i
	E = B
	goto c
g:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if R&16 == 0 {
		j = j - 48
		e = e - 1
		goto f
	}
	goto h
i:
	k = O
	goto j
}
func Fn16807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, n, t, u, v, w, x, y, z, A, o, p, i, B, C int32
	var D, E, d, F, G, j, q, h, H, r, g, s, k, I, J, K int32
	var L, N, e, l, O int32
	_, _ = C, J
	f = l4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(n)+91)))
	if t|base.B2i32(l2 == 1) != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u+l2<<4)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn16975(m, l0, l2, x, base.B2i32(f == 114), y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+28)))
	if A&128 == 0 {
		goto d
	}
	j = 0
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == j {
		g = j
		goto c
	}
	h = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(h)+55)))
	if H&3 == 2 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if r != 0 {
		h = r
		goto e
	}
	g = j
c:
	s = *(*int32)(unsafe.Add(a, uint32(g)+44))
	k = *(*int32)(unsafe.Add(a, uint32(c)+108))
	I = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if I <= k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = k + 1
	N = *(*int32)(unsafe.Add(a, uint32(c)+104))
	e = N + k*20
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(l)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(l)
	m.StepsLeft = b - 1
	Fn16915(m, l0, g)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	o = int32(*(*int16)(unsafe.Add(a, uint32(l3)+36)))
	p = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	i = *(*int32)(unsafe.Add(a, uint32(c)+108))
	B = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if !(B <= i) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = i + 1
		E = *(*int32)(unsafe.Add(a, uint32(c)+104))
		d = E + i*20
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
		F = 0
		*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(F)
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(f)
		G = 253
		*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(G)
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	C = Fn16398(m, c, f, l1, p, l2, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	g = h
	goto c
g:
	m.StepsLeft = b - 1
	J = Fn16410(m, c, f, l1, s, l2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16915(m, l0, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn16825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, e, i, j, b, k, d, l, n, o, p, q, f, g, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N int32
	_, _, _ = s, F, H
	h = m.G0
	e = h - 112
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if j != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = l2
	m.StepsLeft = c - 1
	d = Fn16310(m, b, l1, l2)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	q = p + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(q)
	f = l0 + 204
	g = 100
	base.MemoryCopy(m, e, f, g)
	base.MemoryFill(m, f, int32(0), g)
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r | 2
	m.StepsLeft = c - 1
	s = Fn16427(m, l0, d)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	u = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if uint32(u) <= uint32(d) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(v) <= uint32(d) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if uint32(d) < uint32(x) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
c:
	base.MemoryCopy(m, f, e, int32(100))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	N = L - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(N)
b:
	m.G0 = e + 112
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if n == 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o + 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 18
	goto h
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if z != 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, _consts[113]))
	if B != 0 {
		goto j
	}
k:
	J = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = c - 1
	m.T0[J].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = d
	goto c
i:
	m.StepsLeft = c - 1
	Fn16238(m, b, d)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
j:
	C = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = c - 1
	D = m.T0[C].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 13710252
	G = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = G - D
	H = 13710288
	I = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = I - 1
	goto k
}
func Fn16827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, l, C, D, n, E, g, c, F, G, H, I, o, h, p, q int32
	var f, d, r, s, J, K, L, t, N, O, P, i, u, v, w, j int32
	var x, y, Q, R, S, e, z, A, k, T, U int32
	_ = C
	B = l3
	l = 0
	m.StepsLeft = b - 1
	C = Fn16806(m, l0, 153, l1, l, l, l2, -7)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if 0 < n {
		goto c
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if 0 < c {
		goto e
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+112))
	if A != 0 {
		goto g
	}
	k = z
h:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(k)+27)))
	U = T | 2
	*(*uint16)(unsafe.Add(a, uint32(k)+27)) = uint16(U)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*uint16)(unsafe.Add(a, uint32(E+n*20-18))) = uint16(B)
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if H != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if c == 1 {
		goto k
	}
	h = o | 3
	p = 2
	if c == p {
		e = h
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c != 3 {
		goto l
	}
	w = h
	j = p
m:
	x = int32(1) << (uint(j) % 32)
	y = int32(int64(w) | int64(x))
	Q = *(*int32)(unsafe.Add(a, uint32(q+j<<4)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+9)))
	if R == 0 {
		e = y
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = int32(int64(S) | int64(x))
	e = y
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = e
	goto f
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = I | 1
	goto j
k:
	e = o | 1
	goto a
l:
	f = q + 52
	d = 2
	r = h
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(1) << (uint(d) % 32)
	J = *(*int32)(unsafe.Add(a, uint32(f-16)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if K != 0 {
		goto o
	}
p:
	t = int32(2) << (uint(d) % 32)
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if O != 0 {
		goto q
	}
r:
	i = int32(int64(t) | int64(int32(int64(r)|int64(s))))
	u = 2
	v = d + u
	if d-u != c&2147483646-4 {
		f = f + 32
		d = v
		r = i
		goto n
	}
	if c&1 == 0 {
		e = i
		goto a
	}
	w = i
	j = v
	goto m
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = int32(int64(L) | int64(s))
	goto p
q:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = int32(int64(P) | int64(t))
	goto r
g:
	k = A
	goto h
}
func Fn16913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, e, c, i, j, u, n, k, v, o, w, x, y, z, A, B int32
	var C, p, h, D, E, F, q, G, H, I, J, K, d, l, r, L int32
	var N, f, O, P, g int32
	var s int64
	t = m.G0
	e = t - 32
	m.G0 = e
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if c == 1 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if p&4097 == 0 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int64)(unsafe.Add(a, uint32(h)+32))
	if p&1 != 0 {
		goto g
	}
	if s&268435456 == 0 {
		d = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+412))
	if E != 0 {
		d = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if F != 0 {
		d = c
		goto a
	}
	q = 8745106
	G = *(*int32)(unsafe.Add(a, uint32(h)+392))
	if G <= 0 {
		f = q
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+416))
	if H == 0 {
		d = c
		goto a
	}
	f = q
b:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	m.StepsLeft = b - 1
	Fn16295(m, l0, f, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	g = 1
c:
	m.G0 = e + 32
	m.StepsLeft = b
	return g
a:
	l = 0
	if d != 2 {
		g = l
		goto c
	}
	r = 8414796
	if l2 == 0 {
		f = r
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if L == 0 {
		g = l
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if N != 0 {
		g = l
		goto c
	}
	f = r
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8939104, e+16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	d = K
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != u {
		goto i
	}
	o = i
j:
	w = *(*int32)(unsafe.Add(a, uint32(o)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if y == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if z != 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if A&32 != 0 {
		goto e
	}
	g = 0
	goto c
i:
	n = i
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(n)+24))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if v != j {
		n = k
		goto l
	}
	o = k
	goto j
k:
	f = 8745106
	goto b
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(int32(uint32(C)>>7)&1) < uint32(B) {
		goto h
	}
	g = 0
	goto c
g:
	if s&268435457 == 1 {
		d = c
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if D != 0 {
		d = c
		goto a
	}
	f = 8745106
	goto b
d:
	m.StepsLeft = b
	return 0
}
func Fn16967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, bE, h, e, bF, n, f, aE, d, c, s, bG, aF, O, bH, aG int32
	var bI, bJ, aH, P, bK, bL, bM, aI, B, aJ, bN, aK, bO, bP, bQ, bR int32
	var bS, aL, bT, aM, bU, aN, aO, bV, bW, bX, Q, R, bY, S, aP, T int32
	var bZ, aQ, aR, U, b0, V, C, aS, b1, b2, aT, b3, b4, W, aU, b5 int32
	var b6, b7, aV, aW, aX, D, X, b8, b9, ca, Y, Z, cb, cc, aY, aZ int32
	var cd, ce, a0, aa, a1, cf, ab, ac, a2, cg, ch, ad, ci, cj, E, t int32
	var u, a3, a4, ck, a5, ae, v, a6, af, ag, ah, ai, a7, aj, a8, w int32
	var a9, ba, bb, cl, ak, al, x, cm, am, cn, co, F, bc, cp, an, bd int32
	var cq, cr, be, y, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, cI, z int32
	var G, A, bf, bg, ao, bh, H, bi, bj, ap, I, bk, aq, ar, as, bl int64
	var bm, bn, j, o, at, bo, bp, bq, au, av, J, aw, br, bs, i, cJ int64
	var cK, cL, cM, bt, bu, bv, K, bw, ax, bx, by, k, bz, bA, L, ay int64
	var az, bB, aA, p, aB, l, bC, bD, q, N, aC, r, g int64
	_, _ = cD, cF
	aD = 0
	bE = m.G0
	h = bE - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	m.StepsLeft = b - 1
	e = Fn16394(m, l0, 8503594, h)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto i
	}
	if e == 0 {
		z = aD
		goto f
	}
	n = 0
	f = aD
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aE
	d = n + e
	c = h + 12
	G = 0
	A = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[130]))))
	switch bG {
	case 0:
		goto A
	case 1:
		goto B
	case 2, 27:
		k = A
		goto d
	case 3:
		goto p
	case 4, 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto F
	case 9:
		goto G
	case 10:
		goto H
	case 11:
		goto I
	case 12:
		goto J
	case 13:
		goto K
	case 14:
		goto L
	case 15:
		goto M
	case 16:
		goto N
	case 17:
		goto O
	case 18:
		goto P
	case 19:
		goto Q
	case 20:
		goto R
	case 21:
		goto S
	case 22:
		goto T
	case 23:
		goto U
	case 24:
		goto V
	case 25:
		goto W
	case 26:
		goto X
	default:
	case 29:
		goto Y
	case 30:
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
a:
	q = 1
g:
	g = q
b:
	F = base.I32_wrap_i64(g)
	bc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch bc - 184 {
	case 0:
		y = f
		goto j
	case 1:
		goto aa
	case 2:
		goto ab
	default:
	}
	if bc == 1 {
		y = f
		goto j
	}
	y = n + F
j:
	n = n + F
	f = y
	goto o
f:
	m.G0 = h + 16
	m.StepsLeft = b
	return z
i:
	m.StepsLeft = b
	return 0
ab:
	if l0 == 0 {
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(cs) <= uint32(e) {
		goto r
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ct) <= uint32(e) {
		goto ac
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(e) < uint32(cv) {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = e
	z = f
	goto f
c:
	g = 2
	goto b
e:
	g = r
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	r = aC
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	r = N
	goto e
h:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[131]))))
	if cm&70 == 0 {
		q = l
		goto g
	}
	am = base.I32_wrap_i64(l) + d + 1
	bC = l
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	bD = bC + 1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[131]))))
	if co&70 != 0 {
		am = am + 1
		bC = bD
		goto ad
	}
	q = bD
	goto g
n:
	E = aE
	t = aO
	u = aN
	L = G
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((t-58)&255) <= 245 {
		goto af
	}
	a4 = u
ag:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(E+(d+1)))))
	E = E + 1
	t = ck
	u = a4
	L = L + 1
	goto ae
d:
	ad = d + base.I32_wrap_i64(k)
	bz = k - 1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = bz + 1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[131]))))
	if cj&70 != 0 {
		ad = ad + 1
		bz = bA
		goto ah
	}
	aC = bA
	goto m
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = 0
	goto b
Z:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cg != 187 {
		k = A
		goto d
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ch != 191 {
		k = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	g = 3
	goto b
A:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ce != 39 {
		k = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	a0 = d + 1
	bv = 1
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = bv + 1
	aa = a0 + 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[131]))))
	if cf&8 != 0 {
		a0 = aa
		bv = K
		goto ai
	}
	if a1 == 39 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	ab = aa
	ax = K
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	a2 = 0
	if base.B2i32(ac == a2)|base.B2i32(ac == 39) == a2 {
		goto am
	}
	bx = ax
	by = base.I64_extend_i32_u(base.B2i32(ac != 0))
an:
	g = by + bx
	goto b
B:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[130]))))
	if 2 < uint32(b4) {
		k = A
		goto d
	}
	W = d + 2
	bs = 1
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = bs + 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[130]))))
	if uint32(b5) < 3 {
		W = W + 1
		bs = i
		goto ao
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[131]))))
	if b6&70 != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(i)-1))))
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[132]))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[132]))))
	cL = base.I64_rem_s(cJ*3^cK<<2^i, int64(127))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cL))+uint32(_consts[133]))))
	if aW != 0 {
		goto aq
	}
t:
	g = i
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aQ == 0 {
		goto ar
	}
	aR = aQ
	j = 1
	o = G
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = aR & 255
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[131]))))
	if b0&70 != 0 {
		goto at
	}
	if base.B2i32(U != 40)|base.B2i32(o <= 0) == 0 {
		goto au
	}
	if U != 58 {
		J = j
		aw = o
		goto u
	}
	bp = j + 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(bp)))))
	if b2 != 58 {
		J = j
		aw = o
		goto u
	}
	bq = bp
	au = o
av:
	av = bq + 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(av)))))
	if aT != 0 {
		aR = aT
		j = av
		o = au
		goto as
	}
	J = av
	aw = au
u:
	if aw != 0 {
		q = J
		goto g
	}
	br = J
aw:
	N = br
	goto k
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	T = d + 1
	bm = G
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = bm + 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if 246 <= uint32((bZ-58)&255) {
		T = T + 1
		bm = bn
		goto ax
	}
	q = bn
	goto g
ay:
	S = d + 1
	as = 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aP == 0 {
		N = as
		goto k
	}
	bl = as + 1
	if aP != 93 {
		S = S + 1
		as = bl
		goto az
	}
	aC = bl
	goto m
p:
	aN = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aO != 48 {
		goto n
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bV|32 != 120 {
		goto n
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[131]))))
	if bX&8 == 0 {
		goto n
	}
	Q = d + 3
	ar = 3
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[131]))))
	if bY&8 == 0 {
		goto aB
	}
aC:
	Q = Q + 1
	ar = ar + 1
	goto aA
X:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 245 < uint32((bU-58)&255) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto a
aD:
	aL = aF
	ap = 1
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL == s {
		goto aF
	}
	bk = ap
aG:
	aq = bk + 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(aq)))))
	if aM != 0 {
		aL = aM
		ap = aq
		goto aE
	}
	N = aq
	goto k
W:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto a
H:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bS != 124 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	goto c
M:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bR != 61 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto c
K:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch bQ - 61 {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto a
J:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch bP - 60 {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bO == 61 {
		goto aO
	}
	bj = 1
aP:
	g = bj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto a
N:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bM != 42 {
		goto s
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aI == 0 {
		goto s
	}
	B = d + 3
	aJ = aI
	H = 3
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == 42 {
		goto aR
	}
aS:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aK == 0 {
		bi = H
		goto v
	}
	B = B + 1
	aJ = aK
	H = H + 1
	goto aQ
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto a
I:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aH = bJ - 45
	if aH != 0 {
		goto aT
	}
	P = d + 2
	ao = 2
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch bK {
	case 0, 10:
		goto aV
	default:
	}
	P = P + 1
	ao = ao + 1
	goto aU
E:
	O = d + 1
	bf = G
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = bf + 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aG = 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[131]))))
	if bI&aG != 0 {
		O = O + aG
		bf = bg
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	r = bg
	goto e
F:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aF != 0 {
		goto aD
	}
	N = 1
	goto k
G:
	if s != 93 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	g = 1
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bL == 62 {
		goto aZ
	}
	bh = 2
a0:
	g = bh
	goto b
aT:
	if aH == 17 {
		goto aY
	}
	goto aX
aV:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	r = ao
	goto e
aZ:
	bh = 3
	goto a0
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	r = bi
	goto e
a1:
	bi = H + 1
	goto v
aR:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bN == 47 {
		goto a1
	}
	goto aS
aO:
	bj = 2
	goto aP
aL:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	goto c
aN:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	goto c
aM:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	goto c
aK:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	goto c
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	goto c
aI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto a
a2:
	if s == 39 {
		goto a3
	}
	aC = I
	goto m
aF:
	I = ap + 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(I)))))
	if bT != s {
		goto a2
	}
	bk = I
	goto aG
a3:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	r = I
	goto e
aB:
	if R != 95 {
		x = R
		l = ar
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto aC
ar:
	br = 1
	goto aw
at:
	bq = j
	au = o + 1
	goto av
au:
	V = d + base.I32_wrap_i64(j) + 1
	at = j + 1
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if C == 0 {
		goto a5
	}
	bo = at + 1
	if C != 41 {
		goto a6
	}
a7:
	if C == 41 {
		q = bo
		goto g
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = at
	goto b
a6:
	aS = 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[131]))))
	if b1&aS == 0 {
		V = V + aS
		at = bo
		goto a4
	}
	goto a7
ap:
	k = i + 1
	goto d
w:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[134]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	goto t
aq:
	aX = aW
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = aX & 255
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[135]))))
	if i != cM {
		goto l
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[136]))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[137]))))
	if aV&223 != b8 {
		goto l
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[138]))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if b9 != ca&223 {
		goto l
	}
	if i < 3 {
		goto w
	}
	Y = d + 2
	Z = X + 12230130
	bt = i - 2
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cb != cc&223 {
		goto l
	}
	aY = 1
	bu = bt - 1
	if base.B2i32(bu == 0) == 0 {
		Y = Y + aY
		Z = Z + aY
		bt = bu
		goto a9
	}
	goto w
l:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[139]))))
	if aZ != 0 {
		aX = aZ
		goto a8
	}
	goto t
aj:
	bw = 1
	if K&bw == 0 {
		bx = K
		by = bw
		goto an
	}
	goto ak
am:
	ab = ab + 1
	ax = ax + 1
	goto al
x:
	if w|32 != 101 {
		x = w
		l = p
		goto h
	}
	ba = d + a8
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+1))))
	if uint32((bb-58)&255) <= 245 {
		goto ba
	}
bb:
	if a9 == 156 {
		goto bc
	}
bd:
	ak = base.I32_wrap_i64(p) + d + 2
	aB = p + 2
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if uint32((al-58)&255) <= 245 {
		goto bf
	}
bg:
	ak = ak + 1
	aB = aB + 1
	goto be
y:
	v = a5
	af = u
	ah = 154
	az = L
	ae = v
	a6 = af
	ag = ah
	ay = az
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 0 {
		goto bh
	}
	ai = base.I32_wrap_i64(ay)
	bB = ay
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = ai + 1
	aA = bB + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+(d+1)))))
	if 245 < uint32((aj-58)&255) {
		ai = a7
		bB = aA
		goto bi
	}
	if aj != 95 {
		a8 = a7
		w = aj
		a9 = a6
		p = aA
		goto x
	}
	v = 0
	ah = 183
	az = aA
	ae = v
	ag = ah
	ay = az
	goto z
bj:
	a5 = 1
	goto y
af:
	if t == 95 {
		a3 = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = a3
		a4 = a3
		goto ag
	}
	if t != 46 {
		a8 = E
		w = t
		a9 = u
		p = L
		goto x
	}
	if u != 156 {
		goto bj
	}
	a5 = 0
	goto y
bh:
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	v = 1
	af = ag
	ae = v
	a6 = af
	goto z
ba:
	switch bb - 43 {
	case 0, 2:
	default:
		x = w
		l = p
		goto h
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ba+2))))
	if uint32((cl-58)&255) < 246 {
		x = w
		l = p
		goto h
	}
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto bd
bf:
	if al == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto bg
	}
	x = al
	l = aB
	goto h
aa:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(cp != 47)|base.B2i32(F < 4) != 0 {
		y = f
		goto j
	}
	an = n + F
	bd = e + an
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bd-2))))
	if cq != 42 {
		y = f
		goto j
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bd-1))))
	if cr == 47 {
		goto bk
	}
	be = f
bl:
	n = an
	f = be
	goto o
bk:
	be = an
	goto bl
q:
	cz = *(*int32)(unsafe.Add(a, _consts[113]))
	if cz != 0 {
		goto bm
	}
bn:
	cH = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	m.T0[cH].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto i
	}
	z = f
	goto f
r:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if cx == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn16238(m, l0, e)
	a = m.M
	b = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto i
	}
	z = f
	goto f
ac:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = e
	z = f
	goto f
bm:
	cA = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	cB = m.T0[cA].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto i
	}
	cD = 13710252
	cE = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = cE - cB
	cF = 13710288
	cG = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = cG - 1
	goto bn
}
func Fn16997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, w, c, l, n, g, x, h, y, z, e, A, B, C, o, D int32
	var E, p, q, F, G, d, r, i, s, H, j, I, J, K, L, N int32
	var O, t, P int32
	var u, k int64
	var v float64
	_ = D
	f = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	if g == f {
		e = f
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if x != 0 {
		e = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if h == 0 {
		e = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y < g {
		e = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(h+g<<4-8)))
	e = z
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+80)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+372))
	if C == 0 {
		goto e
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10756
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	if e == o {
		goto e
	}
	m.StepsLeft = b - 1
	D = Fn16396(m, c+4, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	if e == q {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn16432(m, n, e, A, p, c+4)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = 0
	if F|base.B2i32(p != 69)|base.B2i32(d == r) == r {
		goto f
	}
	if d == 0 {
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+83)))
	if I != 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	t = N + O*20
	*(*int32)(unsafe.Add(a, uint32(t-4))) = d
	P = 245
	*(*uint8)(unsafe.Add(a, uint32(t-19))) = uint8(P)
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
f:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if i&4 == 0 {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(d)))
	if 18446462598732840959 < uint64(k-140737488355328) {
		goto d
	}
	s = 8
	H = i&62016 | s
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(H)
	if i&s != 0 {
		goto h
	}
	v = base.F64_convert_i64_s(k)
i:
	*(*float64)(unsafe.Add(a, uint32(d))) = v
	goto d
h:
	v = base.F64_reinterpret_i64(k)
	goto i
g:
	J = *(*int32)(unsafe.Add(a, uint32(j)+536))
	if J == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn16544(m, j, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto a
j:
	m.StepsLeft = b - 1
	Fn16351(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn17031(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, f, c, h, W, y, z, A, r, o, s, B, C, D, t, g int32
	var d, i, X, E, F, G, u, p, v, H, I, Y, Z, J, K, w int32
	var L, N, O, P, j, k, e, Q, R, x, S, T, U, V, l, n int32
	q = 0
	if l0 == q {
		goto f
	}
	f = l0
	c = q
	h = q
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch W - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto g
	default:
	case 76:
		goto h
	case 78, 137, 143:
		goto i
	case 82:
		goto j
	case 86:
		l = c
		n = h
		goto b
	case 119:
		goto k
	case 121, 133, 136:
		goto l
	case 122:
		goto m
	}
	l = c
	n = 1
b:
	m.StepsLeft = a
	return l | n
f:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a
	return c | 7
h:
	m.StepsLeft = a
	return c | 6
k:
	m.StepsLeft = a
	return c | 4
j:
	m.StepsLeft = a
	return c | 2
i:
	V = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if V != 0 {
		f = V
		goto d
	}
	l = c
	n = h
	goto b
m:
	r = *(*int32)(unsafe.Add(b, uint32(f)+20))
	o = *(*int32)(unsafe.Add(b, uint32(r)))
	if 2 <= o {
		goto n
	}
	x = h
o:
	if o&1 == 0 {
		l = c
		n = x
		goto b
	}
	S = c | x
	T = 0
	U = *(*int32)(unsafe.Add(b, uint32(r+o<<4-8)))
	if U != 0 {
		f = U
		c = S
		h = T
		goto d
	}
	l = S
	n = T
	goto b
g:
	m.StepsLeft = a - 1
	y = Fn16909(m, f)
	b = m.M
	a = m.StepsLeft
	if y == 66 {
		goto p
	}
	z = 7
q:
	if 66 < y {
		goto r
	}
	A = z
s:
	m.StepsLeft = a
	return A | c
p:
	z = 6
	goto q
r:
	A = 5
	goto s
n:
	s = r + 24
	B = h
	C = 1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(s)))
	t = 0
	if D == t {
		goto u
	}
	g = D
	d = t
	i = t
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	switch X - 36 {
	case 0, 103, 132, 134, 141, 142:
		goto v
	default:
	case 76:
		goto w
	case 78, 137, 143:
		goto x
	case 82:
		goto y
	case 86:
		j = d
		k = i
		goto c
	case 119:
		goto z
	case 121, 133, 136:
		goto A
	case 122:
		goto B
	}
	j = d
	k = 1
c:
	e = j | k
a:
	Q = e | B
	R = C + 2
	if R < o {
		s = s + 32
		B = Q
		C = R
		goto t
	}
	x = Q
	goto o
u:
	e = 0
	goto a
A:
	e = d | 7
	goto a
w:
	e = d | 6
	goto a
z:
	e = d | 4
	goto a
y:
	e = d | 2
	goto a
x:
	P = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if P != 0 {
		g = P
		goto e
	}
	j = d
	k = i
	goto c
B:
	u = *(*int32)(unsafe.Add(b, uint32(g)+20))
	p = *(*int32)(unsafe.Add(b, uint32(u)))
	if 2 <= p {
		goto C
	}
	w = i
D:
	if p&1 == 0 {
		j = d
		k = w
		goto c
	}
	L = d | w
	N = 0
	O = *(*int32)(unsafe.Add(b, uint32(u+p<<4-8)))
	if O != 0 {
		g = O
		d = L
		i = N
		goto e
	}
	j = L
	k = N
	goto c
v:
	m.StepsLeft = a - 1
	E = Fn16909(m, g)
	b = m.M
	a = m.StepsLeft
	if E == 66 {
		goto E
	}
	F = 7
F:
	if 66 < E {
		goto G
	}
	G = F
H:
	e = G | d
	goto a
E:
	F = 6
	goto F
G:
	G = 5
	goto H
C:
	v = u + 24
	H = i
	I = 1
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int32)(unsafe.Add(b, uint32(v)))
	m.StepsLeft = a - 1
	Z = Fn17031(m, Y)
	b = m.M
	a = m.StepsLeft
	J = Z | H
	K = I + 2
	if K < p {
		v = v + 32
		H = J
		I = K
		goto I
	}
	w = J
	goto D
}
func Fn17139(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, v, w, x, q, y, z, A, e, r, B, C, D, E, i int32
	var F, G, H, g, j, k, f, l, s, t, n, u, o, I, h, J int32
	var K, L int32
	var p int64
	c = *(*int32)(unsafe.Add(b, uint32(l2)))
	d = int32(*(*uint16)(unsafe.Add(b, uint32(c)+16)))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d&63)+uint32(_consts[140]))))
	switch v - 1 {
	case 0, 1, 3:
		goto h
	case 2:
		goto i
	default:
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(i)+17)))
	if F&144 != 0 {
		goto j
	}
	H = 1
	*(*uint16)(unsafe.Add(b, uint32(i)+16)) = uint16(H)
c:
	m.StepsLeft = a
	return
d:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h)+17)))
	if J&144 != 0 {
		goto k
	}
	L = 4
	*(*uint16)(unsafe.Add(b, uint32(h)+16)) = uint16(L)
	*(*int64)(unsafe.Add(b, uint32(h))) = p
	m.StepsLeft = a
	return
e:
	if g == 0 {
		goto c
	}
	j = g
	k = g
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = k
	l = k - j
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if 0 < s {
		goto n
	}
	if s != 0 {
		goto o
	}
	p = base.I64_extend_i32_s(l)
	goto d
i:
	r = 514
	if d&r != r {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c)+18)))
	if B != 1 {
		goto f
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g = C
	goto e
h:
	if d&2 == 0 {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c)+18)))
	if w != 1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	e = x
a:
	p = base.I64_extend_i32_s(e)
	goto d
g:
	if d&16 != 0 {
		goto p
	}
	if d&1 != 0 {
		e = 0
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn16357(m, c, 1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	e = z
	goto a
p:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d&1024 == 0 {
		e = q
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)))
	e = y + q
	goto a
b:
	m.StepsLeft = a
	return
f:
	if d&1 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	D = Fn16251(m, c, 1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	g = D
	goto e
j:
	m.StepsLeft = a - 1
	Fn16300(m, i)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.StepsLeft = a
	return
n:
	t = 1
	f = f + t
	l = l + t
	goto m
q:
	j = j + o - 1
	k = f + o
	goto l
o:
	n = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	o = n + u
	I = int32(*(*int8)(unsafe.Add(b, uint32(f+n+u))))
	if I < -64 {
		n = o
		goto r
	}
	goto q
k:
	m.StepsLeft = a - 1
	Fn16298(m, h, p)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	m.StepsLeft = a
	return
}
func Fn17323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, F, G, c, H, r, I, i, J, j, l, s, t, K, n, L int32
	var N, o, u, O, k, v, p, w, x, P, q, e, d, Q, y, R int32
	var z int32
	var f, g, A, B, h, C, D int64
	E = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(b, uint32(E)))
	f = *(*int64)(unsafe.Add(b, uint32(F)+40))
	G = m.G0
	c = G - 32
	m.G0 = c
	if uint64(f) <= 9 {
		goto a
	}
	r = c + 20
	if f < 0 {
		goto b
	}
	N = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+20)) = uint8(N)
	o = r
	h = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 4294967296 <= uint64(h) {
		goto d
	}
	k = base.I32_wrap_i64(h)
	v = o
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = v - 1
	w = 10
	x = base.I32_div_u_s(k, w)
	P = k - x*w | 48
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(P)
	if 9 < uint32(k) {
		k = x
		v = p
		goto e
	}
	q = p
f:
	e = r - q
	m.StepsLeft = a - 1
	d = Fn5014(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = 1
	y = d + 16
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 534
	R = 0
	*(*uint8)(unsafe.Add(b, uint32(e+y))) = uint8(R)
	z = d
j:
	m.G0 = c + 32
	m.StepsLeft = a
	return z
a:
	H = *(*int32)(unsafe.Add(b, uint32(base.I32_wrap_i64(f)<<2)+uint32(_consts[141])))
	z = H
	goto j
b:
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+20)) = uint8(I)
	i = c + 19
	g = 0 - f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 4294967296 <= uint64(g) {
		goto l
	}
	j = base.I32_wrap_i64(g)
	l = i
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = 10
	t = base.I32_div_u_s(j, s)
	K = j - t*s | 48
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(K)
	n = l - 1
	if 9 < uint32(j) {
		j = t
		l = n
		goto m
	}
	L = 45
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(L)
	q = n
	goto f
l:
	A = 10
	B = base.I64_div_u_s(g, A)
	J = base.I32_wrap_i64(g-B*A) | 48
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(J)
	i = i - 1
	g = B
	goto k
d:
	u = o - 1
	C = 10
	D = base.I64_div_u_s(h, C)
	O = base.I32_wrap_i64(h-D*C) | 48
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(O)
	o = u
	h = D
	goto c
g:
	m.StepsLeft = a
	return 0
h:
	base.MemoryCopy(m, y, q, e)
	goto i
}
func Fn17386(m *base.Module, l0 int32, l1 int32) {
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
	p = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	if p != 1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[144]))
	r = *(*int32)(unsafe.Add(a, _consts[145]))
	if q|r&8 == 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 27
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	u = Fn705(m, t, 8943647, c)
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
	d = Fn17385(m, e, i)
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
	k = *(*int32)(unsafe.Add(a, _consts[147]))
	if k != 0 {
		f = k
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn3198(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = l
	f = l
c:
	m.StepsLeft = b - 1
	g = Fn3195(m, d+16, 8766836, 8, 0, f)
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
	Fn4966(m, d)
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
	H = Fn3179(m, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	J = Fn3155(m, g, 3)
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
	L = *(*int32)(unsafe.Add(a, _consts[143]))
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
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
	x = Fn18593(m, e+16, 8898659)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto b
	}
	goto i
j:
	z = *(*int32)(unsafe.Add(a, _consts[148]))
	m.StepsLeft = b - 1
	A = Fn85(m, j, 8419656, z)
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
func Fn17446(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m)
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
	p = *(*int32)(unsafe.Add(b, _consts[109]))
	h = 0
	m.StepsLeft = a - 1
	q = Fn528(m, p, h, 8455263, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	t = Fn4540(m)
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
	Fn728(m, l1, 8616440, 4, v, w)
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
	G = Fn4482(m, 0, 8905343, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn726(m, l1, 8660333, 9, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
l:
	m.StepsLeft = a - 1
	Fn727(m, l1, 8660333, 9, 8881612)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	Fn727(m, l1, 8660333, 9, 8861830)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = a - 1
	Fn727(m, l1, 8660333, 9, 8810363)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = a - 1
	Fn727(m, l1, 8660333, 9, 8881920)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn727(m, l1, 8660333, 9, 8864567)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn727(m, l1, 8660333, 9, 8891837)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	Fn727(m, l1, 8660333, 9, 8867208)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17617(m *base.Module, l0 int32, l1 int32) {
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
	x = *(*int32)(unsafe.Add(a, _consts[65]))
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
	L = Fn3245(m, d)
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
	aj = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	ak = Fn528(m, aj, 0, 8423178, f)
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
	Fn671(m)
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
	t = *(*int32)(unsafe.Add(a, _consts[27]))
	if t != 0 {
		goto l
	}
m:
	u = 0
	m.StepsLeft = b - 1
	Fn4505(m, u, 8455441, u)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
l:
	X = *(*int32)(unsafe.Add(a, uint32(t)+16))
	Y = *(*int32)(unsafe.Add(a, _consts[149]))
	if X == Y {
		goto a
	}
	goto m
c:
	m.StepsLeft = b - 1
	Fn17561(m, s, l1)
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
	au = *(*int32)(unsafe.Add(a, _consts[149]))
	S = 0
	m.StepsLeft = b - 1
	av = Fn528(m, au, S, 8438130, S)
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
	an = *(*int32)(unsafe.Add(a, _consts[149]))
	O = 0
	m.StepsLeft = b - 1
	ao = Fn528(m, an, O, 8540191, O)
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[8]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[8]))))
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
	ad = *(*int32)(unsafe.Add(a, _consts[65]))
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[8]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[8]))))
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
	ar = *(*int32)(unsafe.Add(a, _consts[149]))
	Q = 0
	m.StepsLeft = b - 1
	as = Fn528(m, ar, Q, 8540124, Q)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn17698(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn710(m, p, 8389712, c+16)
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
	w = Fn715(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	y = 13689604
	z = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = d
	A = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	f = Fn4466(m, d, A, 1, c+36)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = z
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
	Fn4682(m, e)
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
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4505(m, j, 8455441, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[149]))
	if t == u {
		goto b
	}
	goto j
e:
	m.StepsLeft = b - 1
	Fn505(m)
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
	F = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	G = Fn528(m, F, 0, 8422957, c)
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
	K = Fn3307(m, k, J, 0)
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
	P = Fn3272(m, l, O, 0)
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
func Fn17724(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn710(m, s, 8943812, c)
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
	B = *(*int32)(unsafe.Add(a, _consts[150]))
	k = *(*int32)(unsafe.Add(a, uint32(B+j)))
	if k != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	C = Fn712(m, d)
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
	F = Fn4540(m)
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
	Fn17725(m, N, n, o)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Q = Fn4587(m, P, o)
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
	h = *(*int32)(unsafe.Add(a, _consts[27]))
	if h != 0 {
		goto m
	}
n:
	i = 0
	m.StepsLeft = b - 1
	Fn4505(m, i, 8455441, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(h)+16))
	y = *(*int32)(unsafe.Add(a, _consts[149]))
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
	goto b
}
func Fn17740(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn710(m, v, 8611820, c+32)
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
	z = Fn719(m, l1, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	B = 13689604
	C = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = d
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
	*(*int32)(unsafe.Add(a, _consts[54])) = C
	if f != 0 {
		goto f
	}
	if k == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	U = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	V = Fn528(m, U, 0, 8464959, c)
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
	h = *(*int32)(unsafe.Add(a, _consts[27]))
	if h != 0 {
		goto g
	}
h:
	i = 0
	m.StepsLeft = b - 1
	Fn4505(m, i, 8455441, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = *(*int32)(unsafe.Add(a, _consts[149]))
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
	Fn3240(m, f, o, O, e, e, e, P, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[27]))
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
	I = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	J = Fn528(m, I, 0, 8791710, c+16)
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
	Fn4682(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
}
func Fn17906(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[151])) = 1
	*(*int32)(unsafe.Add(a, _consts[152])) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	m.StepsLeft = b - 1
	Fn4490(m)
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
	z = Fn710(m, y, 8796324, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[151]))
	if B != 2 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, _consts[153]))
	if D == 0 {
		goto j
	}
	F = 13689536
	G = *(*int32)(unsafe.Add(a, _consts[152]))
	f = c + 16
	*(*int32)(unsafe.Add(a, _consts[152])) = f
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
	Fn4505(m, n, 8638281, n)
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
	Fn4505(m, o, 8532982, o)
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
	J = *(*int32)(unsafe.Add(a, _consts[153]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, 13711588, H, I)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = e
	if L != 0 {
		goto m
	}
	O = 1
	*(*uint8)(unsafe.Add(a, _consts[154])) = uint8(O)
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
	Fn18384(m, g, u)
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
func Fn17907(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[151])) = 1
	*(*int32)(unsafe.Add(a, _consts[152])) = e
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = e
	m.StepsLeft = b - 1
	Fn4490(m)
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
	C = *(*int32)(unsafe.Add(a, _consts[151]))
	if C != 2 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, _consts[153]))
	if E == 0 {
		goto l
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if G == 0 {
		goto m
	}
	q = 0
	*(*uint8)(unsafe.Add(a, _consts[154])) = uint8(q)
	I = 13689536
	J = *(*int32)(unsafe.Add(a, _consts[152]))
	f = c + 16
	*(*int32)(unsafe.Add(a, _consts[152])) = f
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
	Fn671(m)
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
	Fn4505(m, n, 8638281, n)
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
	Fn4505(m, o, 8532982, o)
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
	Fn18325(m, p, 2, 8585281, p)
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
	K = *(*int32)(unsafe.Add(a, _consts[153]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32) int32)(m, 13711588)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = e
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
	Fn18384(m, g, w)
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
func Fn17942(m *base.Module, l0 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[155]))
	if z == 0 {
		goto e
	}
f:
	if l0 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[157]))
	if B <= 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if C == 0 {
		goto g
	}
h:
	X = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	J = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	K = Fn1702(m, c+8, 0, J-1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[157]))
	if K < N {
		goto d
	}
	g = f
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return g
e:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	if A&1 == 0 {
		g = f
		goto b
	}
	goto f
d:
	O = *(*int32)(unsafe.Add(a, _consts[161]))
	P = *(*int32)(unsafe.Add(a, _consts[162]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, 13711588, O, c+44)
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
	D = Fn1518(m, c+j, j, 0)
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
	l = Fn1707(m, 13602046)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn1707(m, 13602046)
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
	k = *(*int32)(unsafe.Add(a, _consts[163]))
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
	*(*uint8)(unsafe.Add(a, _consts[158])) = uint8(I)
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
func Fn17955(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn710(m, o, 8944874, c)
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
	s = Fn17949(m, 8826993, 1)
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
	d = *(*int32)(unsafe.Add(a, _consts[164]))
	if d != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	h = 6
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[164]))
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
	Fn4966(m, g)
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
	*(*int32)(unsafe.Add(a, _consts[164])) = i
	goto b
f:
	j = d + 16
	m.StepsLeft = b - 1
	e = Fn18585(m, j)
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
	f = Fn5014(m, e&-8+24)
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
func Fn17958(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn710(m, n, 8944874, d)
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
	q = *(*int32)(unsafe.Add(a, _consts[151]))
	if q != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn17936(m, 2, 8638574)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if s&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn17934(m, 8437571)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	h = *(*int32)(unsafe.Add(a, _consts[165]))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	f = Fn5014(m, e&-8+24)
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
	c = Fn4991(m)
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
	E = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	F = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	G = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(c)+29)) = G
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	z = Fn319(m, c, y)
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
	Fn4966(m, c)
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
func Fn18020(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn710(m, u, 8943661, c)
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
	Fn4505(m, i, 8719806, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	p = i
g:
	m.StepsLeft = b - 1
	f = Fn18009(m, l, p)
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
func Fn18152(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 140
	m.StepsLeft = c - 1
	k = Fn705(m, i, 8944931, b+32)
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
	s = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 60
	m.StepsLeft = c - 1
	t = Fn705(m, r, 8796787, b+16)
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
	F = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 56
	m.StepsLeft = c - 1
	G = Fn710(m, E, 8389715, b)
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
	Fn679(m, 2, 8598730, 0)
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
	Fn18325(m, f, 8192, 8873382, f)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[27]))
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.StepsLeft = c - 1
	C = Fn18148(m, 2, A, B, l2)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18256(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8991335
	f = 0
	m.StepsLeft = b - 1
	Y = Fn5530(m, f, f, f, X, f, 25, 1, 3, f, f, f, f, f, 8515931, g+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	c = d
	goto a
c:
	N = *(*int32)(unsafe.Add(a, _consts[68]))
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
	T = Fn5359(m, S, o)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	w = Fn5327(m, V, 8778361)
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
	u = Fn18239(m, l0)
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
	v = Fn5327(m, K, 8851839)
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
	s = Fn5296(m, H, r, l0+28)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 8991293
	e = 0
	m.StepsLeft = b - 1
	Q = Fn5530(m, e, e, e, P, e, 25, 2, 3, e, e, e, e, e, 8515931, g)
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
func Fn18273(m *base.Module, l0 int32, l1 int32) {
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
	w = *(*int32)(unsafe.Add(a, _consts[170]))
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
	x = Fn711(m, u, j, 8473311, d+-48)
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
	D = Fn18814(m, C, l, l)
	a = m.M
	b = m.StepsLeft
	if D != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g = -1
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	o = Fn18245(m, e, I)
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
	p = Fn18246(m, e, H)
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
	s = Fn5296(m, Q, r, e+28)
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
	Fn4505(m, k, 8455221, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8673830
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	if E == 8 {
		goto n
	}
	n = 2
o:
	m.StepsLeft = b - 1
	Fn680(m, n, 8584092, c)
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
func Fn18279(m *base.Module, l0 int32, l1 int32) {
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
	x = *(*int32)(unsafe.Add(a, _consts[170]))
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
	y = Fn711(m, v, k, 8943461, d+-48)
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
	E = Fn18814(m, D, n, n)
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
	i = Fn18249(m, e, p)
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
	s = Fn18235(m, e)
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
	Fn4505(m, l, 8455221, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8672895
	G = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	if F == 8 {
		goto n
	}
	o = 2
o:
	m.StepsLeft = b - 1
	Fn680(m, o, 8584092, c)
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
	I = Fn18249(m, e, p)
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
	K = Fn18235(m, e)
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
	q = Fn18246(m, e, g)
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
func Fn18493(m *base.Module, l0 float64, l1 float64) float64 {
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
	T = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[171])))
	U = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[172])))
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
	Q = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[171])))
	R = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[172])))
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
	V = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[173])))
	z = V
	goto e
l:
	if l != 2146435072 {
		goto I
	}
	S = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[174])))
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
func Fn18656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, h, t, c, u, f, v, e, i, w, x, j, y, k, z int32
	var g, A, B, l, C, n, D, o, E, F, G, H, I, J, K, L int32
	var p, N, q, O, P, Q, R, S, T, d, U, V int32
	_ = U
	if l3 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	c = Fn8872(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	f = 0
	v = m.G0
	e = v - 32
	m.G0 = e
	if l2 != 0 {
		goto f
	}
	i = f
g:
	if i == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(b, uint32(l2)+76))
	if uint32(k) <= 3 {
		goto i
	}
	g = f
j:
	if l4&1 != 0 {
		goto k
	}
	if l4&2 == 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+8)))
	if K&1 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	m.StepsLeft = a - 1
	P = Fn6342(m, c, 8983702, e)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 < P {
		goto c
	}
	d = 0
b:
	m.G0 = e + 32
	m.StepsLeft = a - 1
	U = Fn6315(m, c)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, l5)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524550, h, h)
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
e:
	m.StepsLeft = a
	return 0
f:
	i = c
	goto g
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8419892)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 786690, j, j)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = f
	goto b
i:
	z = *(*int32)(unsafe.Add(b, uint32(k<<2)+uint32(_consts[175])))
	g = z
	goto j
c:
	R = *(*int32)(unsafe.Add(b, uint32(l2)+72))
	m.StepsLeft = a - 1
	S = Fn7208(m, c, 8853361, l2+9, R)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = base.B2i32(S != 0)
	goto b
k:
	A = *(*int32)(unsafe.Add(b, uint32(l2)+68))
	if A == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = g
	o = 0
	m.StepsLeft = a - 1
	E = Fn6342(m, c, 8983682, e+16)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		d = o
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l2)+68))
	H = *(*int32)(unsafe.Add(b, uint32(l2)+72))
	m.StepsLeft = a - 1
	I = Fn7208(m, c, 8852578, G, H)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		d = o
		goto b
	}
	goto c
m:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, l, 8419892)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 221, n, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = l
	goto b
l:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, p, 8419892)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 220, q, q)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = p
	goto b
}
func Fn18738(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = Fn690(m, g, p)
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
	t = Fn690(m, h, s)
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
	R = Fn697(m, i, d+12, v)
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
	Fn673(m, F, E, 0, C, D)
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
	Fn672(m, 2, 4)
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
	z = Fn15492(m, e, 4)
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
	k = Fn15498(m, r, u, z, W, l2)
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
	Fn15499(m, k)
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
	y = Fn690(m, j, x)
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
