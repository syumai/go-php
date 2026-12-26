package p30

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p24"
	"math"
	"unsafe"
)

func Fn39(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var l, c, n, o, f, g, p, i, d, h int32
	var j, e, q, k, r int64
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) <= uint32(n) {
		h = 0
		goto a
	}
	f = c + 8
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	e = j
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 63 < uint64(e) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) <= uint32(g) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	q = *(*int64)(unsafe.Add(a, uint32(f)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(f))) = q | base.I64_extend_i32_u(i&127)<<(uint(e)%64)
	if i < 0 {
		e = e + 7
		goto c
	}
	d = 1
d:
	if d == 0 {
		h = d
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	r = int64(uint64(k) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = base.I32_wrap_i64(k) & 7
	h = d
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
b:
	d = 0
	goto d
}
func Fn100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, B, i, C, D, j, k, q, l, E, r, s, d, e, c, F int32
	var t, n, f, G, u, v, w, g, x, H, I, o, p, y, z, A int32
	var J int32
	h = l1 >> 5
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	i = h + B
	C = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	j = C
	k = D
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j <= i {
		goto c
	}
	m.StepsLeft = a - 1
	l = Fn93(m, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	r = 0
	if r < h {
		goto e
	}
	s = r
f:
	d = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = d + (l + 20)
	if d != s<<2 {
		goto h
	}
	c = l0 + 20
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	t = c + F<<2
	n = l1 & 31
	if n == 0 {
		goto i
	}
	v = 0
	w = v
	g = v
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = g + c
	H = *(*int32)(unsafe.Add(b, uint32(x)))
	*(*int32)(unsafe.Add(b, uint32(g+e))) = int32(int64(w) | int64(H<<(uint(n)%32)))
	I = *(*int32)(unsafe.Add(b, uint32(x)))
	o = int32(uint32(I) >> (uint(32-n) % 32))
	p = g + 4
	if uint32(c+p) < uint32(t) {
		w = o
		g = p
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(p+e))) = o
	y = i + base.B2i32(o != 0)
k:
	*(*int32)(unsafe.Add(b, uint32(l)+16)) = y
	if l0 != 0 {
		goto l
	}
a:
	m.StepsLeft = a
	return l
c:
	q = 1
	j = j << (uint(q) % 32)
	k = k + q
	goto b
d:
	m.StepsLeft = a
	return 0
e:
	s = h
	goto f
h:
	*(*int32)(unsafe.Add(b, uint32(e))) = 0
	d = d + 4
	goto g
i:
	f = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(f+c)))
	*(*int32)(unsafe.Add(b, uint32(f+e))) = G
	u = f + 4
	if uint32(c+u) < uint32(t) {
		f = u
		goto m
	}
	y = i
	goto k
l:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if !(8 <= z) {
		A = z << 2
		J = *(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[0])))
		*(*int32)(unsafe.Add(b, uint32(l0))) = J
		*(*int32)(unsafe.Add(b, uint32(A)+uint32(_consts[0]))) = l0
		goto a
	}
	m.StepsLeft = a - 1
	Fn6156(m, l0)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, l, n, d, o, p, q, r, s, c, t, H, I, e, J, f int32
	var K, g, L, u, v, w, h, j, i, x, y, z, k, A, N int32
	var B, O, P, C, D, E, Q, F int64
	_ = I
	G = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	n = G - l
	if n != 0 {
		goto b
	}
	d = l<<2 + 16
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0+d)))
	p = *(*int32)(unsafe.Add(b, uint32(l1+d)))
	if o != p {
		goto d
	}
	r = 4
	if 24 < d+r {
		d = d - r
		goto c
	}
	s = 0
e:
	c = s
f:
	if c == 0 {
		goto g
	}
	I = base.B2i32(c < 0)
	if c < 0 {
		goto h
	}
	e = l0
i:
	J = *(*int32)(unsafe.Add(b, uint32(e)+4))
	m.StepsLeft = a - 1
	f = Fn93(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = int32(uint32(c) >> 31)
	if c < 0 {
		goto k
	}
	g = l1
l:
	L = *(*int32)(unsafe.Add(b, uint32(g)+16))
	u = 20
	v = e + u
	w = *(*int32)(unsafe.Add(b, uint32(e)+16))
	h = 20
	B = 0
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = int64(*(*uint32)(unsafe.Add(b, uint32(h+e))))
	P = int64(*(*uint32)(unsafe.Add(b, uint32(g+h))))
	C = O - (B + P)
	*(*uint32)(unsafe.Add(b, uint32(h+f))) = uint32(C)
	D = int64(uint64(C)>>32) & 1
	j = h + 4
	if uint32(g+j) < uint32(g+L<<2+u) {
		h = j
		B = D
		goto m
	}
	i = j - 20
	E = D
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = i + f
	y = v + i
	if uint32(v+w<<2) <= uint32(y) {
		goto o
	}
	Q = int64(*(*uint32)(unsafe.Add(b, uint32(y))))
	F = Q - E
	*(*uint32)(unsafe.Add(b, uint32(x+20))) = uint32(F)
	i = i + 4
	E = int64(uint64(F)>>32) & 1
	goto n
b:
	s = n
	goto e
d:
	if uint32(o) < uint32(p) {
		goto p
	}
	q = 1
q:
	c = q
	goto f
p:
	q = -1
	goto q
g:
	m.StepsLeft = a - 1
	t = Fn93(m, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		*(*int64)(unsafe.Add(b, uint32(t)+16)) = 1
		m.StepsLeft = a
		return t
	}
j:
	m.StepsLeft = a
	return 0
h:
	e = l1
	goto i
k:
	g = l0
	goto l
a:
	m.StepsLeft = a
	return f
o:
	z = w + 1
	k = x + 16
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = z - 1
	N = *(*int32)(unsafe.Add(b, uint32(k)))
	if N == 0 {
		z = A
		k = k - 4
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = A
	goto a
	goto a
}
func Fn258(m *base.Module, l0 int32) int32 {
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
	if l0 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	q = *(*int32)(unsafe.Add(a, uint32(p)+240))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	f = 0
	m.StepsLeft = b - 1
	Fn4111(m, r, i, s, e, f, f, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	c = e
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch u - 3 {
	case 0:
		goto b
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
m:
	d = 0
a:
	m.StepsLeft = b - 1
	Fn4337(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	l = d - 1
n:
	m.G0 = e + 16
	m.StepsLeft = b
	return l
d:
	l = -1
	goto n
c:
	m.StepsLeft = b
	return 0
o:
	d = 1
	goto a
b:
	goto o
l:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	c = H + 8
	goto e
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d = base.B2i32(G != 0)
	goto a
j:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if C == 50 {
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn4376(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	d = D
	goto a
i:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	d = base.B2i32(z != 0)
	goto a
h:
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
g:
	h = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(h, h) != 0 {
		goto p
	}
	n = h
q:
	if base.F64_ne(n, float64(0)) != 0 {
		goto b
	}
	goto m
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(v != 0)
	goto a
p:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)))
	n = J
	goto q
}
func Fn301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, F, d, p, G, g, H, h, I, q, i, J, j, e, r, s int32
	var t, u, k, v, w, x, l, y, z, K, f, A, L, N, O, B int32
	var c, P, Q, n, R, S, C, T, U, V, D, E, W, X, Y, Z int32
	var aa, ab, ac int32
	_ = Z
	o = 0
	F = m.G0
	d = F - 336
	m.G0 = d
	p = d + 8
	base.MemoryFill(m, p, o, int32(328))
	if l0&3 == o {
		e = l0
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if G == 0 {
		goto e
	}
	g = l0 + 1
	if g&3 == 0 {
		e = g
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if H == 0 {
		f = g
		goto c
	}
	h = l0 + 2
	if h&3 == 0 {
		e = h
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if I == 0 {
		f = h
		goto c
	}
	q = 3
	i = l0 + q
	if i&q == 0 {
		e = i
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if J == 0 {
		f = i
		goto c
	}
	j = l0 + 4
	if j&3 != 0 {
		f = j
		goto c
	}
	e = j
b:
	r = e - 5
	s = e - 4
f:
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
		goto f
	}
	x = u
	l = k
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 1
	z = x + y
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if K != 0 {
		x = z
		l = l + y
		goto g
	}
	f = z
c:
	A = f - l0
h:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, l0, A, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	m.StepsLeft = b - 1
	c = Fn2885(m, p, B)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q | 268435456
	if l1 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	n = Fn4614(m, 44)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4429(m, n, 0, 80, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if C == 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if T != 2 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(U+C)))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = n
j:
	D = 8584032
	E = 11164432
k:
	m.StepsLeft = b - 1
	Fn300(m, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+76)))
	m.StepsLeft = b - 1
	Z = Fn2871(m, c, D, c+40, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	m.StepsLeft = b - 1
	Fn2886(m, c, 1, d)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.G0 = d + 336
	m.StepsLeft = b
	return c
e:
	A = 0
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	D = 8583968
	E = 11164428
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = n
	goto j
}
func Fn369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, F, G, H, p, c, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, i int32
	var ah, j, ai, q, k, aj, l, f, r, s, t, u, n, v, w, x int32
	var o, y, z, ak, h, g, d, al, A, am, an, B, ao, C, ap, aq int32
	var ar, as, at, au, D int32
	var av, aw, ax, ay, az, aA, aB int64
	_ = U
	E = m.G0
	e = E - 160
	m.G0 = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if F == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if G&64 != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H + 1
	p = 262
g:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	c = e + 24
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	P = 11164580
	av = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aw
	m.StepsLeft = b - 1
	Fn59(m, P, 4)
	a = m.M
	b = m.StepsLeft
	ax = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ax
	Q = 11164616
	ay = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ay
	m.StepsLeft = b - 1
	Fn59(m, Q, 8)
	a = m.M
	b = m.StepsLeft
	R = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = R
	az = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aA
	m.StepsLeft = b - 1
	Fn225(m)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	T = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = T
	U = 11252080
	aB = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = base.I64_rotl(aB, int64(32))
	V = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = V
	W = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = W
	X = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = X
	Y = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = Z
	aa = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = ae
	*(*int32)(unsafe.Add(a, _consts[19])) = 0
	af = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = af
	if l1&3 == 0 {
		f = l1
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ag == 0 {
		goto h
	}
	i = l1 + 1
	if i&3 == 0 {
		f = i
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ah == 0 {
		h = i
		goto c
	}
	j = l1 + 2
	if j&3 == 0 {
		f = j
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ai == 0 {
		h = j
		goto c
	}
	q = 3
	k = l1 + q
	if k&q == 0 {
		f = k
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aj == 0 {
		h = k
		goto c
	}
	l = l1 + 4
	if l&3 != 0 {
		h = l
		goto c
	}
	f = l
b:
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
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ak != 0 {
		x = z
		o = o + y
		goto j
	}
	h = z
c:
	g = h - l1
k:
	m.StepsLeft = b - 1
	d = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	A = d + 16
	if g != 0 {
		goto l
	}
m:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(g+A))) = uint8(am)
	m.StepsLeft = b - 1
	Fn368(m, e+8, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ao - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto d
	}
	if B&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
d:
	if uint32(l2) <= 2 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	ar = Fn367(m, 4)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn358(m, e+24)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, e+8)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	D = ar
q:
	m.G0 = e + 160
	m.StepsLeft = b
	return D
e:
	D = 0
	goto q
f:
	p = 6
	goto g
h:
	g = 0
	goto k
a:
	m.StepsLeft = b
	return 0
l:
	base.MemoryCopy(m, A, l1, g)
	goto m
n:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
o:
	aq = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, _consts[17])) = aq
	goto p
}
func Fn429(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, o, p, y, e, z, q, r, A, B, s, t, u, C int32
	var D, f, g, v, E, F, G, h, i, H, I, w, j, k, l, n int32
	var J int32
	d = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(d)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto g
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto h
	}
	q = 1
	r = c + 12
	m.StepsLeft = b - 1
	A = Fn2829(m, e, r, q)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		s = r
		goto b
	}
	j = e
	k = 4
	l = 9
	n = q
c:
	m.StepsLeft = b - 1
	Fn2807(m, l, n, 0, k, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	p = 1
	m.StepsLeft = b - 1
	Fn2806(m, p, 2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		j = d
		k = 0
		l = p
		n = d
		goto c
	}
a:
	m.StepsLeft = b
	return
b:
	t = 1
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	C = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if o == t {
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch D - 2 {
	case 0:
		goto j
	case 1:
		f = t
		goto e
	default:
	}
	g = 2
	v = l0 - -64
	m.StepsLeft = b - 1
	E = Fn2819(m, v, c+11, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		j = v
		k = g
		l = 9
		n = g
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	h = G
f:
	m.StepsLeft = b - 1
	i = Fn427(m, u+16, C, h&1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
h:
	s = e
	goto b
i:
	h = 0
	goto f
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(f)
	h = f
	goto f
j:
	f = 0
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if I&64 != 0 {
		goto l
	}
	w = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto d
l:
	w = 6
	goto m
}
func Fn455(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, f, j, c, k, l, n, g, o, p, h, w int32
	var x, y, e, z, A, B, q, C, D, r, s, t, E, u, v int64
	i = 0
	if l0&3 != 0 {
		d = i
		goto a
	}
	x = base.I64_rem_s(l0, int64(100))
	if x != 0 {
		d = 1
		goto a
	}
	y = base.I64_rem_s(l0, int64(400))
	d = base.B2i32(y == 0)
a:
	e = l0 - 1
	if e&3 != 0 {
		f = i
		goto b
	}
	z = base.I64_rem_s(e, int64(100))
	if z != 0 {
		f = 1
		goto b
	}
	A = base.I64_rem_s(e, int64(400))
	f = base.B2i32(A == 0)
b:
	if l0&3 == 0 {
		goto d
	}
e:
	j = 8643488
f:
	D = int64(*(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(l1)<<2))))
	r = 1
	m.StepsLeft = b - 1
	s = Fn451(m, l0, r, r, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t = Fn451(m, l0, l1, l2, 0)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto g
	}
	c = base.I32_wrap_i64(s)
h:
	k = 1
	if d != 0 {
		goto i
	}
	l = k
j:
	if l1 <= 2 {
		goto k
	}
	n = l
l:
	g = base.I32_wrap_i64(l2+D-1) + n
	if base.B2i32(c < 5)|base.B2i32(8-c < g) == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = l0
c:
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	if l0 == E {
		goto n
	}
o:
	m.StepsLeft = b
	return
d:
	B = base.I64_rem_s(l0, int64(400))
	q = 0
	C = base.I64_rem_s(l0, int64(100))
	if base.B2i32(B == q)|base.B2i32(C != q) != 0 {
		j = 8643424
		goto f
	}
	goto e
g:
	c = 7
	goto h
i:
	l = 2
	goto j
k:
	n = k
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(l4))) = e
	o = 0
	if base.B2i32(f&base.B2i32(c == 6) == o)&base.B2i32(c != 5) != o {
		*(*int64)(unsafe.Add(a, uint32(l3))) = 52
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 53
	goto c
n:
	if d != 0 {
		goto p
	}
	p = 365
q:
	if t == 0 {
		goto r
	}
	h = base.I32_wrap_i64(t)
s:
	if p-g < 4-h {
		goto t
	}
	w = base.I32_div_s(c+g-h+6, int32(7))
	v = base.I64_extend_i32_s(w) - base.I64_extend_i32_u(base.B2i32(4 < c))
u:
	*(*int64)(unsafe.Add(a, uint32(l3))) = v
	goto o
p:
	p = 367
	goto q
r:
	h = 7
	goto s
t:
	u = 1
	*(*int64)(unsafe.Add(a, uint32(l4))) = l0 + u
	v = u
	goto u
}
func Fn470(m *base.Module, l0 int32, l1 int64, l2 int32) {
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
	P = f*48 + 8643808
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
	ag = h*48 + 8643808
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
func Fn479(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, f, R, v, S, c, w, T, U, V, j, x, y, z, h, k int32
	var A, W, X, l, B, e, i, n, Y, C, D, Z, E, aa, d, F int32
	var ab, ac, ad, ae, G, af, ag, o, H, I, J, g, p, K, ah, ai int32
	var q, aj, ak, al, am, an, ao, ap, L, aq int32
	var N, r, O, ar, as, at, P, s, au, t, Q, av, aw, ax int64
	_ = Y
	u = 0
	N = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	if base.B2i32(N == 0) == u {
		goto d
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if R != 0 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	if as != 1 {
		L = 0
		goto c
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(-9223372036854775807 - 1)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b
	return aq
c:
	m.StepsLeft = b
	return L
h:
	at = *(*int64)(unsafe.Add(a, uint32(f)))
	if l1 < at {
		goto g
	}
	B = base.I32_wrap_i64(N) - 1
	P = *(*int64)(unsafe.Add(a, uint32(f+B<<3)))
	if l1 < P {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if Z != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = P
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ak+al-1))))
	m.StepsLeft = b
	return aj + am*20
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if f != 0 {
		goto h
	}
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l2))) = int64(-9223372036854775807 - 1)
	v = 0
	S = m.G0
	c = S - 336
	m.G0 = c
	base.MemoryFill(m, c+8, v, int32(104))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	T = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if T == v {
		goto k
	}
	m.StepsLeft = b - 1
	Fn460(m, c+112, l1)
	a = m.M
	b = m.StepsLeft
	r = *(*int64)(unsafe.Add(a, uint32(c)+112))
	O = 1
	j = c + 8
	m.StepsLeft = b - 1
	Fn470(m, l0, r-O, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn470(m, l0, r, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn470(m, l0, r+O, j)
	a = m.M
	b = m.StepsLeft
	x = 1
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(y) <= uint32(x) {
		goto l
	}
	z = y
m:
	h = c - -64
	k = z - 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 0
	if k == A {
		l = A
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(h-40)))
	if l1 < ar {
		goto o
	}
	h = h + 8
	k = k - 1
	goto n
p:
	m.StepsLeft = b
	return l
a:
	m.G0 = c + 336
	goto p
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	V = *(*int32)(unsafe.Add(a, uint32(w)+40))
	l = U + V*20
	goto a
l:
	z = x
	goto m
q:
	l = W + X*20
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	goto q
r:
	ax = *(*int64)(unsafe.Add(a, uint32(f+e<<3)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ax
	an = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+e))))
	L = an + ap*20
	goto c
i:
	e = u
	i = B
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i-e) < 2 {
		goto r
	}
	n = int32(uint32(e+i) >> 1)
	s = *(*int64)(unsafe.Add(a, uint32(f+n<<3)))
	Y = base.B2i32(l1 < s)
	if l1 < s {
		goto t
	}
	C = i
u:
	if l1 < s {
		goto v
	}
	D = n
w:
	e = D
	i = C
	goto s
t:
	C = n
	goto u
v:
	D = e
	goto w
j:
	E = 0
	aa = m.G0
	d = aa - 336
	m.G0 = d
	base.MemoryFill(m, d+8, E, int32(104))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ab = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if ab == E {
		goto x
	}
	m.StepsLeft = b - 1
	Fn460(m, d+112, l1)
	a = m.M
	b = m.StepsLeft
	t = *(*int64)(unsafe.Add(a, uint32(d)+112))
	Q = 1
	o = d + 8
	m.StepsLeft = b - 1
	Fn470(m, l0, t-Q, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn470(m, l0, t, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn470(m, l0, t+Q, o)
	a = m.M
	b = m.StepsLeft
	H = 1
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(I) <= uint32(H) {
		goto y
	}
	J = I
z:
	g = d - -64
	p = J - 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 0
	if p == K {
		q = K
		goto b
	}
	av = *(*int64)(unsafe.Add(a, uint32(g-40)))
	if l1 < av {
		goto B
	}
	g = g + 8
	p = p - 1
	goto A
C:
	m.StepsLeft = b
	return q
b:
	m.G0 = d + 336
	goto C
x:
	if l2 != 0 {
		goto D
	}
	G = F
E:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(G)+40))
	q = af + ag*20
	goto b
D:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int64)(unsafe.Add(a, uint32(ac+ad<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = au
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	G = ae
	goto E
y:
	J = H
	goto z
F:
	q = ah + ai*20
	goto b
B:
	if l2 != 0 {
		goto G
	}
H:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	goto F
G:
	aw = *(*int64)(unsafe.Add(a, uint32(g-48)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aw
	goto H
}
func Fn513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, p, e, f, q, r, s, h, c, t, g, u, j, v, w, x int32
	var y, z, k, d, l, A, n, o int32
	i = 0
	p = m.G0
	e = p - 16
	m.G0 = e
	m.StepsLeft = a - 1
	f = Fn519(m, l2)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if l3 != 0 {
		goto c
	}
	h = 0
d:
	switch l0 - 124 {
	case 0:
		goto e
	case 1:
		c = i
		goto a
	case 2:
		goto f
	default:
	}
	if l0 == 33 {
		goto g
	}
	if l0 == 38 {
		goto h
	}
	if l0 != 94 {
		c = i
		goto a
	}
	c = h ^ f
a:
	t = *(*int32)(unsafe.Add(b, _consts[32]))
	if t != 2 {
		goto i
	}
	n = c
	o = 4
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = o
	*(*int32)(unsafe.Add(b, uint32(l1))) = n
	m.G0 = e + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	r = Fn519(m, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = r
	goto d
g:
	c = base.B2i32(f == 0)
	goto a
f:
	c = f ^ -1
	goto a
h:
	c = h & f
	goto a
e:
	c = h | f
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(e))) = c
	m.StepsLeft = a - 1
	g = Fn6114(m, e+4, 8513758, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	j = g&-8 + 24
	v = int32(*(*uint8)(unsafe.Add(b, _consts[33])))
	if v == 1 {
		goto k
	}
	m.StepsLeft = a - 1
	y = Fn4609(m, j)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = 22
	d = y
l:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(b, uint32(d))) = 1
	l = d + 16
	if g != 0 {
		goto m
	}
n:
	A = 0
	*(*uint8)(unsafe.Add(b, uint32(g+l))) = uint8(A)
	n = d
	o = 262
	goto j
k:
	m.StepsLeft = a - 1
	w = Fn4614(m, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	k = 150
	d = w
	goto l
m:
	base.MemoryCopy(m, l, e+4, g)
	goto n
}
func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, u, ah, p, bd, v, be, w, bf, ai, x, bg, G, j, aj, ak int32
	var al, am, H, an, ao, ap, I, aq, ar, bh, q, k, as, d, J, r int32
	var f, at, bi, bj, bk, bl, bm, bn, bo, bp, h, au, l, bq, av, K int32
	var br, aw, L, bs, ax, N, bt, ay, O, bu, az, P, bv, aA, aB, bw int32
	var Q, aC, bx, aD, aE, y, by, R, bz, bA, S, aF, bB, aG, c, bC int32
	var aH, z, A, aI, bD, bE, B, bF, C, bG, aJ, D, bH, T, n, aK int32
	var aL, aM, aN, U, aO, aP, aQ, V, aR, aS, bI, s, E, aT, e, W int32
	var t, g, aU, bJ, bK, bL, bM, bN, bO, bP, bQ, i, aV, o, bR, aW int32
	var X, bS, aX, Y, bT, aY, Z, bU, aZ, aa, bV, a0, ab, bW, a1, a2 int32
	var bX, ac, a3, bY, a4, a5, F, bZ, ad, b0, b1, ae, a6, a7, b2, b3 int32
	var b4, a8, a9, b5, b6, b7, b8, b9, ba, ca, cb, af, bb, cc, ag int32
	bc = m.G0
	u = bc - 16
	m.G0 = u
	ah = *(*int32)(unsafe.Add(a, _consts[34]))
	if ah != 0 {
		goto z
	}
	p = 11164924
A:
	if l0&3 == 0 {
		j = l0
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bd == 0 {
		goto B
	}
	v = l0 + 1
	if v&3 == 0 {
		j = v
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if be == 0 {
		q = v
		goto c
	}
	w = l0 + 2
	if w&3 == 0 {
		j = w
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bf == 0 {
		q = w
		goto c
	}
	ai = 3
	x = l0 + ai
	if x&ai == 0 {
		j = x
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bg == 0 {
		q = x
		goto c
	}
	G = l0 + 4
	if G&3 != 0 {
		q = G
		goto c
	}
	j = G
b:
	aj = j - 5
	ak = j - 4
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = 4
	am = aj + al
	H = ak + al
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	ao = -2139062144
	if (16843008-an|an)&ao == ao {
		aj = am
		ak = H
		goto C
	}
	ap = am
	I = H
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 1
	ar = ap + aq
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bh != 0 {
		ap = ar
		I = I + aq
		goto D
	}
	q = ar
c:
	k = q - l0
E:
	as = 0
	d = 5381
	J = as
	r = as
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = l0 + J
	at = k + r
	if 8 <= uint32(at) {
		goto G
	}
	l = l0 - r
	switch at - 1 {
	case 0:
		goto H
	case 1:
		az = d
		P = l
		goto j
	case 2:
		goto I
	case 3:
		ax = d
		N = l
		goto k
	case 4:
		goto J
	case 5:
		av = d
		K = l
		goto l
	case 6:
		goto K
	default:
		Q = d
	}
L:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aD = aC + (bx|Q)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == -1 {
		goto N
	}
	y = aE + aC
	by = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if by != Q|-2147483648 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if R == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bz != k {
		goto f
	}
	m.StepsLeft = b - 1
	bA = Fn6131(m, R+16, l0, k)
	a = m.M
	b = m.StepsLeft
	if bA == 0 {
		S = y
		goto m
	}
f:
	aD = y + 12
	goto M
g:
	m.G0 = u + 16
	m.StepsLeft = b
	return ag
h:
	*(*int32)(unsafe.Add(a, uint32(u))) = l0
	bb = 0
	m.StepsLeft = b - 1
	Fn5906(m, bb, 2, af, u)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ag = bb
	goto g
n:
	af = 8565457
	goto h
O:
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if z != 0 {
		ag = z
		goto g
	}
	if aI == 0 {
		af = aF
		goto h
	}
	goto n
z:
	p = ah
	goto A
B:
	k = 0
	goto E
P:
	if S == 0 {
		goto Q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.StepsLeft = b - 1
	ba = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if ba == 0 {
		goto n
	}
	ag = ba
	goto g
G:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	bj = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	bk = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	bl = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	bm = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	bn = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	h = 33
	au = 8
	d = bi + (bj+(bk+(bl+(bm+(bn+(bo+(bp+d*h)*h)*h)*h)*h)*h)*h)*h
	J = J + au
	r = r - au
	goto F
o:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	Q = bw + aA*33
	goto L
j:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aA = bv + az*33
	aB = P + 1
	goto o
p:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	az = bu + ay*33
	P = O + 1
	goto j
k:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	ay = bt + ax*33
	O = N + 1
	goto p
q:
	bs = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ax = bs + aw*33
	N = L + 1
	goto k
l:
	br = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aw = br + av*33
	L = K + 1
	goto q
K:
	bq = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	av = bq + d*33
	K = l0 - r + 1
	goto l
H:
	aA = d
	aB = l
	goto o
I:
	ay = d
	O = l
	goto p
J:
	aw = d
	L = l
	goto q
m:
	goto P
N:
	S = 0
	goto m
Q:
	aF = 8565496
	m.StepsLeft = b - 1
	bB = Fn6144(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aG = Fn6132(m, l0, 46, bB+1)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		af = aF
		goto h
	}
	m.StepsLeft = b - 1
	c = Fn4613(m, 1, k, 3)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aH = k + 1
	if aH != 0 {
		goto R
	}
S:
	z = 0
	A = c + (aG - l0)
	aI = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(A == 0)|z != 0 {
		goto O
	}
	bD = 42
	*(*uint16)(unsafe.Add(a, uint32(A)+1)) = uint16(bD)
	if c&3 == 0 {
		n = c
		goto d
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bE == 0 {
		goto U
	}
	B = c + 1
	if B&3 == 0 {
		n = B
		goto d
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bF == 0 {
		s = B
		goto e
	}
	C = c + 2
	if C&3 == 0 {
		n = C
		goto d
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bG == 0 {
		s = C
		goto e
	}
	aJ = 3
	D = c + aJ
	if D&aJ == 0 {
		n = D
		goto d
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bH == 0 {
		s = D
		goto e
	}
	T = c + 4
	if T&3 != 0 {
		s = T
		goto e
	}
	n = T
d:
	aK = n - 5
	aL = n - 4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 4
	aN = aK + aM
	U = aL + aM
	aO = *(*int32)(unsafe.Add(a, uint32(U)))
	aP = -2139062144
	if (16843008-aO|aO)&aP == aP {
		aK = aN
		aL = U
		goto V
	}
	aQ = aN
	V = U
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	aS = aQ + aR
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bI != 0 {
		aQ = aS
		V = V + aR
		goto W
	}
	s = aS
e:
	E = s - c
X:
	aT = 0
	e = 5381
	W = aT
	t = aT
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + W
	aU = E + t
	if 8 <= uint32(aU) {
		goto Z
	}
	o = c - t
	switch aU - 1 {
	case 0:
		goto aa
	case 1:
		a0 = e
		ab = o
		goto r
	case 2:
		goto ab
	case 3:
		aY = e
		Z = o
		goto s
	case 4:
		goto ac
	case 5:
		aW = e
		X = o
		goto t
	case 6:
		goto ad
	default:
		ac = e
	}
ae:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a4 = a3 + (bY|ac)<<2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 == -1 {
		goto ag
	}
	F = a5 + a3
	bZ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bZ != ac|-2147483648 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ad == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if b0 != E {
		goto i
	}
	m.StepsLeft = b - 1
	b1 = Fn6131(m, ad+16, c, E)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		ae = F
		goto u
	}
i:
	a4 = F + 12
	goto af
a:
	m.StepsLeft = b
	return 0
R:
	base.MemoryCopy(m, c, l0, aH)
	goto S
v:
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(b5)
	m.StepsLeft = b - 1
	b6 = Fn6144(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b7 = Fn6132(m, c, 46, b6+1)
	a = m.M
	b = m.StepsLeft
	z = a9
	A = b7
	aI = a8
	goto T
U:
	E = 0
	goto X
ah:
	if ae == 0 {
		goto ai
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.StepsLeft = b - 1
	b3 = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	a8 = a7
	a9 = b3
	goto v
Z:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(g+7))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(g+6))))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(g+5))))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(g+4))))
	bN = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	bO = int32(*(*int8)(unsafe.Add(a, uint32(g+2))))
	bP = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	i = 33
	aV = 8
	e = bJ + (bK+(bL+(bM+(bN+(bO+(bP+(bQ+e*i)*i)*i)*i)*i)*i)*i)*i
	W = W + aV
	t = t - aV
	goto Y
w:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	ac = bX + a1*33
	goto ae
r:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	a1 = bW + a0*33
	a2 = ab + 1
	goto w
x:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	a0 = bV + aZ*33
	ab = aa + 1
	goto r
s:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aZ = bU + aY*33
	aa = Z + 1
	goto x
y:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aY = bT + aX*33
	Z = Y + 1
	goto s
t:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aX = bS + aW*33
	Y = X + 1
	goto y
ad:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	aW = bR + e*33
	X = c - t + 1
	goto t
aa:
	a1 = e
	a2 = o
	goto w
ab:
	aZ = e
	aa = o
	goto x
ac:
	aX = e
	Y = o
	goto y
u:
	goto ah
ag:
	ae = 0
	goto u
ai:
	a6 = 0
	a8 = a6
	a9 = a6
	goto v
}
func Fn564(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, c, E, F, G, d, H, h, I, i, J, q, j, K, l, e int32
	var r, s, t, u, n, v, w, x, o, y, z, L, f, A, p, N int32
	var k, O, g, P, Q, R, S, T, U, V, W, X, B, Y, Z, aa int32
	var ab, ac, ad, C, ae, af, ag int32
	D = m.G0
	c = D - 80
	m.G0 = c
	E = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if E == 0 {
		goto e
	}
f:
	G = *(*int32)(unsafe.Add(b, _consts[35]))
	if G == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn566(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = V
	m.StepsLeft = a - 1
	Fn567(m, 1, c - -64)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn568(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
h:
	B = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if B != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn566(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = aa
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 8455536
	m.StepsLeft = a - 1
	Fn569(m, 2, c+32)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn568(m)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn521(m, l0)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return
j:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	ae = *(*int32)(unsafe.Add(b, _consts[35]))
	if ae == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = C
	m.StepsLeft = a - 1
	Fn565(m, 8572855, c+16)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
e:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if F == 0 {
		goto j
	}
	goto f
g:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if d&3 == 0 {
		e = d
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if H == 0 {
		goto l
	}
	h = d + 1
	if h&3 == 0 {
		e = h
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if I == 0 {
		f = h
		goto d
	}
	i = d + 2
	if i&3 == 0 {
		e = i
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if J == 0 {
		f = i
		goto d
	}
	q = 3
	j = d + q
	if j&q == 0 {
		e = j
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if K == 0 {
		f = j
		goto d
	}
	l = d + 4
	if l&3 != 0 {
		f = l
		goto d
	}
	e = l
c:
	r = e - 5
	s = e - 4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = 4
	u = r + t
	n = s + t
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = n
		goto m
	}
	x = u
	o = n
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = 1
	z = x + y
	L = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if L != 0 {
		x = z
		o = o + y
		goto n
	}
	f = z
d:
	A = f - d
o:
	m.StepsLeft = a - 1
	p = Fn192(m, d, A)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = p + 16
	O = *(*int32)(unsafe.Add(b, uint32(p)+12))
	g = k
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) < uint32(k+O) {
		goto q
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = R
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = k
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = k
	m.StepsLeft = a - 1
	Fn565(m, 8579798, c+48)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, p)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
l:
	A = 0
	goto o
a:
	m.StepsLeft = a
	return
q:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(P)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(Q)
	g = g + 1
	goto p
i:
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	m.StepsLeft = a - 1
	Fn565(m, 8573406, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn587(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var S, h, T, i, U, w, j, V, n, e, x, y, z, A, o, B int32
	var C, D, p, E, F, W, f, q, k, X, G, H, g, c, r, d int32
	var s, t, I, J, K, L, N, O, P, Y, Z, u, l, aa, Q, v int32
	var ab, R, ac int32
	if l0&3 == 0 {
		e = l0
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if S == 0 {
		goto g
	}
	h = l0 + 1
	if h&3 == 0 {
		e = h
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if T == 0 {
		f = h
		goto b
	}
	i = l0 + 2
	if i&3 == 0 {
		e = i
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if U == 0 {
		f = i
		goto b
	}
	w = 3
	j = l0 + w
	if j&w == 0 {
		e = j
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if V == 0 {
		f = j
		goto b
	}
	n = l0 + 4
	if n&3 != 0 {
		f = n
		goto b
	}
	e = n
a:
	x = e - 5
	y = e - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 4
	A = x + z
	o = y + z
	B = *(*int32)(unsafe.Add(b, uint32(o)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = o
		goto h
	}
	D = A
	p = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 1
	F = D + E
	W = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if W != 0 {
		D = F
		p = p + E
		goto i
	}
	f = F
b:
	q = f - l0
j:
	m.StepsLeft = a - 1
	k = Fn4613(m, q, 2, 1)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto k
	}
	if q == 0 {
		R = k
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(G)
	H = 1
	g = l0 + H
	c = k + H
	r = G
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	s = d & 255
	if s == 0 {
		R = c
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c-1))))
	switch s - 43 {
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
	if t == 46 {
		v = c
		goto f
	}
n:
	aa = 46
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aa)
	Q = c
o:
	v = Q + 1
f:
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	g = g + 1
	c = v
	r = ab
	goto l
g:
	q = 0
	goto j
k:
	m.StepsLeft = a
	return 0
d:
	ac = 0
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(ac)
	m.StepsLeft = a
	return k
e:
	I = 48
	J = 10
	K = base.B2i32(uint32(d-I) < uint32(J))
	L = 46
	N = base.B2i32(r == L)
	O = base.I32_extend8_s(r) - I
	if base.B2i32(9 < uint32(O))|N|(K|base.B2i32(d == L)) != 0 {
		goto p
	}
	P = 1
q:
	if P != 0 {
		goto r
	}
	if base.B2i32(uint32(d-48) < 10)|base.B2i32(uint32(d|32-97) < 26) != 0 {
		u = d
		l = c
		goto c
	}
	if t != 46 {
		goto n
	}
	v = c
	goto f
c:
	*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(u)
	Q = l
	goto o
p:
	P = K & base.B2i32(N|base.B2i32(uint32(O) < uint32(J)) == 0)
	goto q
r:
	if t == 46 {
		u = d
		l = c
		goto c
	}
	Y = 46
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	u = Z
	l = c + 1
	goto c
}
func Fn608(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Q, f, j, B, r, g, C, D, R, s, S, E, T, c, e, U int32
	var v, F, G, H, V, W, d, k, X, Y, w, x, I, Z, aa int32
	var y, h, z, l, n, t, J, o, K, L, A, ab, ac, ad, N, u int64
	var O, i, P, p, q int64
	var ae float64
	_ = Y
	Q = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = Q + 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(f-1))))
	B = 58
	if base.B2i32(j == B)|base.B2i32(j == 46)|base.B2i32(245 < uint32((j-B)&255)) == 0 {
		goto f
	}
	r = j
	g = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 0
	if base.B2i32(base.B2i32(r == 46)|base.B2i32(r == 58) == C)&base.B2i32(9 < uint32((r-48)&255)) == C {
		goto h
	}
	m.StepsLeft = a - 1
	s = Fn4618(m, 1, g)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	E = g - 1
	if E != 0 {
		goto i
	}
j:
	T = m.G0
	c = T - 128
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = -1
	e = c + 16
	y = 0
	*(*int64)(unsafe.Add(b, uint32(e)+88)) = y
	U = *(*int32)(unsafe.Add(b, uint32(e)+40))
	v = *(*int32)(unsafe.Add(b, uint32(e)+4))
	*(*int64)(unsafe.Add(b, uint32(e)+96)) = base.I64_extend_i32_s(U - v)
	F = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(F-v) <= y) != 0 {
		goto k
	}
	G = v + base.I32_wrap_i64(y)
l:
	*(*int32)(unsafe.Add(b, uint32(e)+84)) = G
	H = 1
	m.StepsLeft = a - 1
	Fn591(m, c, e, H, H)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(b, uint32(c)))
	z = *(*int64)(unsafe.Add(b, uint32(c)+8))
	W = m.G0
	d = W - 32
	m.G0 = d
	l = z & 281474976710655
	n = int64(uint64(z)>>48) & 32767
	k = base.I32_wrap_i64(n)
	if uint32(k-15361) <= 2045 {
		goto m
	}
	if base.B2i32(h|l == 0)|base.B2i32(n != 32767) == 0 {
		goto n
	}
	if 17406 < uint32(k) {
		goto o
	}
	Y = base.B2i32(n == 0)
	if n == 0 {
		goto p
	}
	w = 15361
q:
	x = w - k
	if 112 < x {
		goto r
	}
	if n == 0 {
		goto s
	}
	A = l | 281474976710656
t:
	if k != w {
		goto u
	}
	I = 0
v:
	m.StepsLeft = a - 1
	Fn6172(m, d, h, A, x)
	b = m.M
	a = m.StepsLeft
	ad = *(*int64)(unsafe.Add(b, uint32(d)+8))
	N = *(*int64)(unsafe.Add(b, uint32(d)))
	u = ad<<4 | int64(uint64(N)>>60)
	O = base.I64_extend_i32_u(I) | N&1152921504606846975
	if 576460752303423489 <= uint64(O) {
		goto w
	}
	if O != 576460752303423488 {
		i = u
		goto c
	}
	i = u&1 + u
c:
	Z = base.B2i32(4503599627370495 < uint64(i))
	if 4503599627370495 < uint64(i) {
		goto x
	}
	P = i
y:
	p = P
	q = base.I64_extend_i32_u(Z)
a:
	m.G0 = d + 32
	m.G0 = c + 128
	m.StepsLeft = a - 1
	Fn4610(m, s)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	ae = Fn6078(m, float64(10), base.F64_convert_i32_s(7-g))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_reinterpret_i64(z&int64(-9223372036854775807-1)|q<<52|p), ae))
f:
	if j == 0 {
		m.StepsLeft = a
		return -9999999
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	f = f + 1
	goto e
h:
	D = f + g
	*(*int32)(unsafe.Add(b, uint32(l0))) = D
	R = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	r = R
	g = g + 1
	goto g
b:
	m.StepsLeft = a
	return 0
i:
	base.MemoryCopy(m, s, f, E)
	goto j
k:
	G = F
	goto l
m:
	t = l<<4 | int64(uint64(h)>>60)
	J = h & 1152921504606846975
	if 576460752303423489 <= uint64(J) {
		goto z
	}
	if J != 576460752303423488 {
		o = t
		goto d
	}
	o = t&1 + t
d:
	X = base.B2i32(4503599627370495 < uint64(o))
	if 4503599627370495 < uint64(o) {
		goto A
	}
	K = o
B:
	p = K
	q = base.I64_extend_i32_u(X) + base.I64_extend_i32_u(k-15360)
	goto a
z:
	o = t + 1
	goto d
A:
	K = 0
	goto B
n:
	p = l<<4 | int64(uint64(h)>>60) | 2251799813685248
	q = 2047
	goto a
o:
	p = 0
	q = 2047
	goto a
p:
	w = 15360
	goto q
r:
	L = 0
	p = L
	q = L
	goto a
s:
	A = l
	goto t
u:
	m.StepsLeft = a - 1
	Fn6171(m, d+16, h, A, 128-x)
	b = m.M
	a = m.StepsLeft
	ab = *(*int64)(unsafe.Add(b, uint32(d)+16))
	ac = *(*int64)(unsafe.Add(b, uint32(d)+24))
	I = base.B2i32(ab|ac != 0)
	goto v
w:
	i = u + 1
	goto c
x:
	P = i ^ 4503599627370496
	goto y
}
func Fn622(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var k, ag, b, y, ah, ai, aj, z, ak, al, am, A, an, B, l, C int32
	var D, n, o, p, f, E, q, r, g, F, G, H, I, h, ao, c int32
	var s, ap, aq, ar, d, t, as, at, au, J, K int32
	var L, N, O, P, av, u, Q, aw, ax, i, R, S, v, ay, az, aA int64
	var w, T, aB, aC, j, U, V, x, aD, aE, W, X, aF, aG int64
	var Y, Z, aa, ab, ac, ad, ae, af, aH, aI float64
	_ = ao
	k = 0
	ag = m.G0
	b = ag - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if y != ah {
		g = k
		goto a
	}
	switch y - 1 {
	case 0, 1:
		goto c
	case 2:
		goto d
	default:
		g = k
	}
a:
	F = g
e:
	if F != 0 {
		goto f
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	K = base.I32_trunc_sat_f64_s(base.F64_abs(base.F64_div(base.F64_convert_i64_s(aF-aG), float64(86400))))
g:
	m.G0 = b + 16
	m.StepsLeft = e
	return K
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	B = *(*int32)(unsafe.Add(a, uint32(an)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if base.B2i32(l == 0)|base.B2i32(l != C) != 0 {
		q = l
		r = C
		goto b
	}
	D = 1
	n = A + D
	o = B + D
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if f == 0 {
		q = f
		r = p
		goto b
	}
	E = 1
	if f == p {
		n = n + E
		o = o + E
		goto h
	}
	q = f
	r = p
b:
	if q-r != 0 {
		g = k
		goto a
	}
	g = 1
	goto a
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	z = 3600
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	F = base.B2i32(ai+aj*z == ak+al*z)
	goto e
f:
	L = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	if L == N {
		goto i
	}
	if L < N {
		goto j
	}
	H = 1
k:
	I = H
l:
	h = I
m:
	ao = base.B2i32(h < 0)
	if h < 0 {
		goto n
	}
	c = l1
o:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Y = base.F64_div(base.F64_convert_i32_s(ap), float64(60))
	Z = base.F64_div(base.F64_convert_i32_s(aq), float64(3600))
	aa = base.F64_div(base.F64_convert_i32_s(ar), float64(3.6e+09))
	if 0 <= s {
		goto p
	}
	ab = base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(s), Y), Z), aa)
q:
	*(*float64)(unsafe.Add(a, uint32(b+8))) = ab
	if h < 0 {
		goto r
	}
	d = l0
s:
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	as = *(*int32)(unsafe.Add(a, uint32(d)+32))
	at = *(*int32)(unsafe.Add(a, uint32(d)+40))
	au = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ac = base.F64_div(base.F64_convert_i32_s(as), float64(60))
	ad = base.F64_div(base.F64_convert_i32_s(at), float64(3600))
	ae = base.F64_div(base.F64_convert_i32_s(au), float64(3.6e+09))
	if 0 <= t {
		goto t
	}
	af = base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(t), ac), ad), ae)
u:
	*(*float64)(unsafe.Add(a, uint32(b))) = af
	av = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 2 < u {
		goto v
	}
	Q = 9
w:
	aw = base.I64_div_s((Q+u)*153+2, int64(5))
	ax = *(*int64)(unsafe.Add(a, uint32(l0)))
	i = ax - base.I64_extend_i32_u(base.B2i32(u < 3))
	if i < 0 {
		goto x
	}
	R = i
y:
	S = base.I64_div_s(R, int64(400))
	v = S*-400 + i
	ay = base.I64_div_s(v, int64(4))
	az = base.I64_div_s(v, int64(-100))
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 2 < w {
		goto z
	}
	T = 9
A:
	aB = base.I64_div_s((T+w)*153+2, int64(5))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	j = aC - base.I64_extend_i32_u(base.B2i32(w < 3))
	if j < 0 {
		goto B
	}
	U = j
C:
	V = base.I64_div_s(U, int64(400))
	x = V*-400 + j
	aD = base.I64_div_s(x, int64(4))
	aE = base.I64_div_s(x, int64(-100))
	W = av + aw + S*146097 + ay + v*365 + az - 719469 - (aA + aB + V*146097 + aD + x*365 + aE - 719469)
	X = W >> 63
	J = base.I32_wrap_i64(W ^ X - X)
	aH = *(*float64)(unsafe.Add(a, uint32(b)))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+8))
	K = J - base.B2i32(0 < J)&base.F64_lt(aH, aI)
	goto g
i:
	O = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if O == P {
		I = 0
		goto l
	}
	if O < P {
		goto D
	}
	G = 1
E:
	h = G
	goto m
D:
	G = -1
	goto E
j:
	H = -1
	goto k
n:
	c = l0
	goto o
p:
	ab = base.F64_add(base.F64_add(base.F64_add(Y, base.F64_convert_i32_u(s)), Z), aa)
	goto q
r:
	d = l1
	goto s
t:
	af = base.F64_add(base.F64_add(base.F64_add(ac, base.F64_convert_i32_u(t)), ad), ae)
	goto u
v:
	Q = -3
	goto w
x:
	R = i - 399
	goto y
z:
	T = -3
	goto A
B:
	U = j - 399
	goto C
}
func Fn678(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, c, i, j, A, e, B, C, k, D, E, f, F, G, l int32
	var H, I, n, o, p, q, r, s, t, J, K, d, L, g, N, u int32
	var v, O, w, P, Q, x int32
	var R, S, y int64
	h = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto f
	}
	e = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto g
	}
	k = 1
	m.StepsLeft = b - 1
	D = Fn2829(m, e, c+12, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	n = e
	o = k
	p = 4
h:
	q = 9
	r = p
	s = n
	t = o
i:
	m.StepsLeft = b - 1
	Fn2807(m, q, t, 0, r, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	w = Fn676(m, v+16, O, base.I64_extend_i32_s(u), l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	Q = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Q&64 != 0 {
		goto k
	}
	x = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto j
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = N
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	u = g
	goto c
e:
	K = m.G0
	d = K - 16
	m.G0 = d
	m.StepsLeft = b - 1
	L = Fn5974(m, d)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto n
	}
	S = *(*int64)(unsafe.Add(a, uint32(d)))
	y = S
o:
	m.G0 = d + 16
	g = base.I32_wrap_i64(y)
	goto d
f:
	j = 1
	m.StepsLeft = b - 1
	Fn2806(m, j, 2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		q = j
		r = 0
		s = h
		t = h
		goto i
	}
a:
	m.StepsLeft = b
	return
b:
	if i == 1 {
		goto e
	}
	f = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch F - 1 {
	case 0:
		goto e
	default:
	case 3:
		goto p
	}
	l = 2
	m.StepsLeft = b - 1
	H = Fn2822(m, f, c+8, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto m
	}
	n = f
	o = l
	p = 1
	goto h
g:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	goto b
p:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	g = G
	goto d
n:
	m.StepsLeft = b - 1
	R = Fn5978(m, 0)
	a = m.M
	b = m.StepsLeft
	y = R
	goto o
k:
	x = 6
	goto l
}
func Fn686(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn2822(m, d, c+12, l)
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
	G = Fn2822(m, e, c+8, n)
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
	J = Fn2822(m, f, c+4, p)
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
	Fn2807(m, t, s, u, u, r)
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
	Fn2806(m, k, k)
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
	O = Fn454(m, base.I64_extend_i32_u(g), v)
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
func Fn724(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, O, c, P, v, Q, r, R, S, w, T, U, g, V, x, y int32
	var W, X, Y, d, z, Z, h, aa, i, ab, j, ac, k, ad, s, e int32
	var A, B, C, D, t, E, F, G, u, H, I, ae, f, J, l, n int32
	var o, p, af, ag, K, L, N, ah, ai, aj, ak int32
	q = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	P = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if P != 2 {
		goto g
	}
	r = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if R == 6 {
		goto h
	}
	w = 1
	m.StepsLeft = a - 1
	T = Fn2829(m, r, c+8, w)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto e
	}
	l = r
	n = w
	o = 4
	p = 9
d:
	m.StepsLeft = a - 1
	Fn2807(m, p, n, 0, o, l)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	ag = *(*int32)(unsafe.Add(b, uint32(c)+8))
	K = 16
	L = *(*int32)(unsafe.Add(b, _consts[37]))
	if L != 0 {
		goto j
	}
	N = 9004296
k:
	m.StepsLeft = a - 1
	ah = Fn613(m, ag+K, d+K, c+4, N)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn723(m, l1, ah, aj)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto i
g:
	v = 2
	m.StepsLeft = a - 1
	Fn2806(m, v, v)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		l = q
		n = q
		o = q
		p = 1
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	g = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if V == 6 {
		goto l
	}
	y = 2
	m.StepsLeft = a - 1
	W = Fn2829(m, g, c+12, y)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = Y
n:
	if d == 0 {
		goto f
	}
	z = 16
	Z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = d + z
	if h&3 == 0 {
		e = h
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if aa == 0 {
		goto o
	}
	i = d + 17
	if i&3 == 0 {
		e = i
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ab == 0 {
		f = i
		goto c
	}
	j = d + 18
	if j&3 == 0 {
		e = j
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ac == 0 {
		f = j
		goto c
	}
	k = d + 19
	if k&3 == 0 {
		e = k
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ad == 0 {
		f = k
		goto c
	}
	s = d + 20
	if s&3 != 0 {
		f = s
		goto c
	}
	e = s
b:
	A = e - 5
	B = e - 4
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4
	D = A + C
	t = B + C
	E = *(*int32)(unsafe.Add(b, uint32(t)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = t
		goto p
	}
	G = D
	u = t
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if ae != 0 {
		G = I
		u = u + H
		goto q
	}
	f = I
c:
	J = f - h
r:
	if Z == J {
		goto f
	}
	l = g
	n = 2
	o = z
	p = 9
	goto d
h:
	S = *(*int32)(unsafe.Add(b, uint32(r)))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = S
	goto e
l:
	x = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = x
	d = x
	goto n
m:
	l = g
	n = y
	o = 16
	p = 9
	goto d
o:
	J = 0
	goto r
j:
	N = L
	goto k
}
func Fn742(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn2838(m, j, f, 8526769, d)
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
	Fn702(m, q)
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
	h = Fn480(m, B, u)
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
	Fn496(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn748(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn2822(m, d, c+12, k)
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
	C = Fn2822(m, e, c+8, l)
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
	G = Fn2822(m, f, c+4, n)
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
	Fn2807(m, q, p, r, r, o)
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
	s = Fn642(m, J)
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
	Fn747(m, c+16, L, N, O)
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
	Fn2806(m, j, j)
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
func Fn751(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, u, c, j, k, v, d, w, x, l, y, z, e, A, B, n int32
	var C, D, f, E, F, o, G, H, g, h, p, q, r, s, I, J int32
	var t, K, L, N, O, P int32
	i = 0
	u = m.G0
	c = u - 32
	m.G0 = c
	j = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto d
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto e
	}
	l = 1
	m.StepsLeft = b - 1
	y = Fn2822(m, d, c+12, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		g = d
		h = l
		goto c
	}
f:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto g
	}
	n = 2
	m.StepsLeft = b - 1
	C = Fn2822(m, e, c+8, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		g = e
		h = n
		goto c
	}
h:
	if k == 2 {
		goto b
	}
	f = l0 + 80
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if E == 4 {
		goto i
	}
	o = 3
	m.StepsLeft = b - 1
	G = Fn2822(m, f, c+4, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	g = f
	h = o
c:
	p = g
	q = h
	r = 9
j:
	s = 0
	m.StepsLeft = b - 1
	Fn2807(m, r, q, s, s, p)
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
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	t = Fn642(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn750(m, c+16, L, N, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto k
d:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		p = i
		q = i
		r = j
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
	goto b
}
func Fn759(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn2838(m, q, h, 8515536, b)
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
	D = Fn2846(m, l1, C)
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
	n = Fn620(m, F, G)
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
	Fn702(m, w)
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
	Fn702(m, A)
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
func Fn761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var j, a, f, d, g, h, i, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, e int32
	_, _, _ = l, u, y
	j = m.G0
	a = j - 272
	m.G0 = a
	f = a + 48
	base.MemoryFill(m, f, int32(0), int32(224))
	d = l1 + 16
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d
	g = *(*int32)(unsafe.Add(b, _consts[37]))
	if g != 0 {
		goto e
	}
	h = 9004296
f:
	m.StepsLeft = c - 1
	i = Fn593(m, a+36, a+44, f, a+40, h)
	b = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+104)) = i
	if uint32(i-360000) <= 4294247296 {
		goto g
	}
	q = *(*int32)(unsafe.Add(b, uint32(a)+44))
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = q
	r = *(*int32)(unsafe.Add(b, uint32(a)+40))
	if r == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
b:
	e = 0
c:
	m.G0 = a + 272
	m.StepsLeft = c
	return e
e:
	h = g
	goto f
a:
	m.StepsLeft = c
	return 0
j:
	m.StepsLeft = c - 1
	Fn738(m, l0, a+48)
	b = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	Fn4610(m, B)
	b = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 1
	goto c
i:
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = d
	m.StepsLeft = c - 1
	y = Fn4526(m, l2, 8560012, a+32)
	b = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = 0
	goto c
g:
	if l2 != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	Fn4610(m, o)
	b = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(b, uint32(a))) = d
	m.StepsLeft = c - 1
	l = Fn4526(m, l2, 8560041, a)
	b = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto l
h:
	s = *(*int32)(unsafe.Add(b, uint32(a)+36))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if t == 0 {
		goto j
	}
	if l2 != 0 {
		goto m
	}
d:
	w = *(*int32)(unsafe.Add(b, uint32(a)+108))
	m.StepsLeft = c - 1
	Fn4610(m, w)
	b = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d
	m.StepsLeft = c - 1
	u = Fn4526(m, l2, 8560012, a+16)
	b = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn769(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, C, e, l, D, n, E, F, o, p, q, r, G, H, f, I int32
	var J, s, K, L, N, d, t, h, O, P, c, u, v, w, i, j int32
	var x, y, z, k, A, B, Q, R int32
	var S int64
	g = 0
	C = m.G0
	e = C - 16
	m.G0 = e
	l = 1
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if D != l {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if F == 7 {
		goto f
	}
	o = 9
	p = 6
	q = 1
	r = l0 + 48
g:
	m.StepsLeft = a - 1
	Fn2807(m, o, q, 0, p, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	m.StepsLeft = a
	return
f:
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = H - 24
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	I = Fn764(m, e+12, f)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(b, uint32(f)+20))
	N = *(*int32)(unsafe.Add(b, uint32(f)+16))
	d = N
	t = g
	h = L
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if O&4 != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = P
	u = d + 24
k:
	if c == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if base.B2i32(v == 0)|base.B2i32(v == 10) != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w != 8 {
		goto l
	}
	S = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if S == 7308901816747256180 {
		goto b
	}
d:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn715(m, Q, c, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	d = u
	t = c
	h = h - 1
	goto i
e:
	n = 1
	m.StepsLeft = a - 1
	Fn2806(m, n, n)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		o = l
		p = g
		q = g
		r = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
h:
	s = 0
	m.StepsLeft = a - 1
	Fn4551(m, s, 8409303, s)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
j:
	c = t
	u = d + 16
	goto k
l:
	if w != 13 {
		goto d
	}
	i = c + 16
	j = 8483235
	x = 13
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if y == z {
		goto n
	}
	B = y - z
o:
	if B != 0 {
		goto d
	}
	goto b
n:
	k = 1
	A = x - k
	if A != 0 {
		i = i + k
		j = j + k
		x = A
		goto m
	}
	B = 0
	goto o
}
func Fn786(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, z, c, g, h, A, e, B, i, j, C, D, k, l, E, f int32
	var F, G, n, H, I, o, p, q, r, s, t, u, J, v, K, w int32
	var L, N, x, y, O, P, Q, R, S, T int32
	_ = L
	d = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-3) <= 4294967293 {
		goto e
	}
	e = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto f
	}
	i = 1
	j = c + 12
	m.StepsLeft = b - 1
	C = Fn2829(m, e, j, i)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		k = j
		goto c
	}
	o = e
	p = i
	q = 4
g:
	r = 9
	s = q
	t = o
	u = p
h:
	m.StepsLeft = b - 1
	Fn2807(m, r, u, 0, s, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, _consts[40]))
	if v != 0 {
		goto i
	}
	w = K
j:
	m.StepsLeft = b - 1
	L = Fn2846(m, l1, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(x-24))) = 0
	y = x - 32
	O = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	P = Fn787(m, y, O, l+16, E, c+8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn788(m, y, R, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
e:
	h = 1
	m.StepsLeft = b - 1
	Fn2806(m, h, 2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		r = h
		s = 0
		t = d
		u = d
		goto h
	}
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if g == 1 {
		goto b
	}
	f = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto k
	}
	n = 2
	m.StepsLeft = b - 1
	H = Fn2822(m, f, c+4, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	o = f
	p = n
	q = 0
	goto g
f:
	k = e
	goto c
k:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	goto b
i:
	w = v
	goto j
}
func Fn848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, e, o, p, q, f, r, g, h, s, t, i, c int32
	var u, d, v int32
	j = *(*int32)(unsafe.Add(a, _consts[42]))
	if j != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[44]))
	m.StepsLeft = b - 1
	Fn6156(m, r)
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
	Fn5906(m, h, 8192, 8503921, h)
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
	c = Fn4614(m, i+1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = c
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
	k = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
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
	*(*int32)(unsafe.Add(a, _consts[45])) = l1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if p&64 != 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	f = 262
n:
	*(*int32)(unsafe.Add(a, _consts[43])) = f
	goto a
i:
	m.StepsLeft = b - 1
	Fn4337(m, 11165576)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[43])) = 0
		goto j
	}
b:
	m.StepsLeft = b
	return 0
k:
	e = 0
	m.StepsLeft = b - 1
	Fn5906(m, e, 8192, 8503921, e)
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
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	goto a
e:
	i = g
	goto f
g:
	base.MemoryCopy(m, c, l1+16, d)
	goto h
}
func Fn857(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var al, l, A, am, B, an, C, p, ao, D, ap, aq, E, F, G, H int32
	var ar, I, as, i, q, J, K, at, L, au, N, O, P, av, Q, R int32
	var e, r, S, g, s, j, T, c, U, n, V, W, X, Y, Z, t float64
	var u, aa, f, v, k, ab, d, w, h, ac, ad, ae, af, ag, x, ah float64
	var ai, aj, o float64
	var y, z, ak int64
	al = m.G0
	l = al - 16
	m.G0 = l
	A = 1
	am = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if am != A {
		goto d
	}
	p = l0 + 48
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ao == 5 {
		I = p
		goto b
	}
	D = 1
	m.StepsLeft = a - 1
	ap = Fn2825(m, p, l+8, D)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if ap != 0 {
		goto e
	}
	E = D
	F = 9
	G = p
	H = 20
f:
	m.StepsLeft = a - 1
	Fn2807(m, F, E, 0, H, G)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
g:
	m.G0 = l + 16
	m.StepsLeft = a
	return
b:
	e = *(*float64)(unsafe.Add(b, uint32(I)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 5
	as = m.G0
	i = as - 16
	m.G0 = i
	q = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(q) <= 1072243195 {
		goto h
	}
	if 2146435072 <= uint32(q) {
		goto i
	}
	m.StepsLeft = a - 1
	au = Fn6061(m, e, i)
	b = m.M
	a = m.StepsLeft
	t = *(*float64)(unsafe.Add(b, uint32(i)))
	u = *(*float64)(unsafe.Add(b, uint32(i)+8))
	N = au & 1
	O = 0
	z = base.I64_reinterpret_f64(t)
	P = base.B2i32(uint64(z&9223372002495037440) < 4604249089280835585)
	if P == O {
		goto j
	}
	f = t
	v = u
	Q = O
k:
	k = base.F64_mul(f, f)
	ab = base.F64_mul(f, k)
	d = base.F64_mul(k, k)
	w = base.F64_add(base.F64_mul(ab, float64(0.3333333333333341)), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(ab, base.F64_add(base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(k, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), v)), v))
	h = base.F64_add(f, w)
	if P == 0 {
		goto l
	}
	if N != 0 {
		goto m
	}
	ai = h
n:
	aj = ai
o:
	o = aj
a:
	m.G0 = i + 16
	*(*float64)(unsafe.Add(b, uint32(l1))) = o
	goto g
e:
	I = l + 8
	goto b
d:
	B = 1
	m.StepsLeft = a - 1
	Fn2806(m, B, B)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an == 0 {
		C = 0
		E = C
		F = A
		G = 0
		H = C
		goto f
	}
c:
	m.StepsLeft = a
	return
h:
	if uint32(q) < 1044381696 {
		o = e
		goto a
	}
	r = float64(0)
	J = 0
	y = base.I64_reinterpret_f64(e)
	K = base.B2i32(uint64(y&9223372002495037440) < 4604249089280835585)
	if K == J {
		goto p
	}
	g = e
	s = r
	L = J
q:
	j = base.F64_mul(g, g)
	T = base.F64_mul(g, j)
	c = base.F64_mul(j, j)
	U = base.F64_add(base.F64_mul(T, float64(0.3333333333333341)), base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(j, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), s)), s))
	n = base.F64_add(g, U)
	if K == 0 {
		goto r
	}
	Z = n
s:
	o = Z
	goto a
p:
	at = base.B2i32(0 <= y)
	if 0 <= y {
		goto t
	}
	S = base.F64_neg(r)
u:
	g = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(e)), base.F64_sub(float64(3.061616997868383e-17), S))
	s = float64(0)
	L = at
	goto q
t:
	S = r
	goto u
r:
	V = base.F64_convert_i32_s(int32(1))
	W = base.F64_add(g, base.F64_sub(U, base.F64_div(base.F64_mul(n, n), base.F64_add(n, V))))
	X = base.F64_sub(V, base.F64_add(W, W))
	if L != 0 {
		goto v
	}
	Y = base.F64_neg(X)
w:
	Z = Y
	goto s
v:
	Y = X
	goto w
i:
	o = base.F64_sub(e, e)
	goto a
j:
	av = base.B2i32(0 <= z)
	if 0 <= z {
		goto x
	}
	aa = base.F64_neg(u)
y:
	f = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(t)), base.F64_sub(float64(3.061616997868383e-17), aa))
	v = float64(0)
	Q = av
	goto k
x:
	aa = u
	goto y
l:
	R = 1
	ac = base.F64_convert_i32_s(R - N<<(uint(R)%32))
	ad = base.F64_add(f, base.F64_sub(w, base.F64_div(base.F64_mul(h, h), base.F64_add(h, ac))))
	ae = base.F64_sub(ac, base.F64_add(ad, ad))
	if Q != 0 {
		goto z
	}
	af = base.F64_neg(ae)
A:
	aj = af
	goto o
z:
	af = ae
	goto A
m:
	ag = base.F64_div(float64(-1), h)
	ak = -4294967296
	x = base.F64_reinterpret_i64(base.I64_reinterpret_f64(ag) & ak)
	ah = base.F64_reinterpret_i64(base.I64_reinterpret_f64(h) & ak)
	ai = base.F64_add(base.F64_mul(ag, base.F64_add(base.F64_mul(x, base.F64_sub(w, base.F64_sub(ah, f))), base.F64_add(base.F64_mul(x, ah), float64(1)))), x)
	goto n
}
func Fn862(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e := m.M
	var W, i, x, X, y, Y, z, o, Z, A, aa, ab, B, C, D, E int32
	var ac, F, j, G, p, f int32
	var q, k, a, H, l, n, I, c, r, J, g, K, L, N, h, O float64
	var P, s, Q, R, S, T, t, b, ad, U, V, u float64
	var v, w int64
	W = m.G0
	i = W - 16
	m.G0 = i
	x = 1
	X = *(*int32)(unsafe.Add(e, uint32(l0)+28))
	if X != x {
		goto h
	}
	o = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+56)))
	if Z == 5 {
		F = o
		goto b
	}
	A = 1
	m.StepsLeft = d - 1
	aa = Fn2825(m, o, i+8, A)
	e = m.M
	d = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if aa != 0 {
		goto i
	}
	B = A
	C = 9
	D = o
	E = 20
j:
	m.StepsLeft = d - 1
	Fn2807(m, C, B, 0, E, D)
	e = m.M
	d = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
k:
	m.G0 = i + 16
	m.StepsLeft = d
	return
b:
	q = *(*float64)(unsafe.Add(e, uint32(F)))
	*(*int32)(unsafe.Add(e, uint32(l1)+8)) = 5
	k = base.F64_copysign(float64(0.5), q)
	a = base.F64_abs(q)
	v = base.I64_reinterpret_f64(a)
	if uint64(v) <= 4649454526309335039 {
		goto l
	}
	m.StepsLeft = d - 1
	ad = Fn6068(m, base.F64_add(a, float64(-1416.0996898839683)))
	e = m.M
	d = m.StepsLeft
	U = float64(2.247116418577895e+307)
	V = base.F64_mul(base.F64_add(k, k), base.F64_mul(base.F64_mul(ad, U), U))
m:
	u = V
d:
	*(*float64)(unsafe.Add(e, uint32(l1))) = u
	goto k
i:
	F = i + 8
	goto b
h:
	y = 1
	m.StepsLeft = d - 1
	Fn2806(m, y, y)
	e = m.M
	d = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		z = 0
		B = z
		C = x
		D = 0
		E = z
		goto j
	}
c:
	m.StepsLeft = d
	return
l:
	w = base.I64_reinterpret_f64(a)
	j = base.I32_wrap_i64(int64(uint64(w)>>32)) & 2147483647
	if 1078159482 <= uint32(j) {
		goto n
	}
	if uint32(j) < 1071001155 {
		goto o
	}
	if 1072734897 < uint32(j) {
		goto e
	}
	if 0 <= w {
		goto p
	}
	p = -1
	l = float64(-1.9082149292705877e-10)
	n = base.F64_add(a, float64(0.6931471803691238))
f:
	I = base.F64_sub(n, l)
	c = I
	f = p
	r = base.F64_sub(base.F64_sub(n, I), l)
q:
	J = base.F64_mul(c, float64(0.5))
	g = base.F64_mul(c, J)
	K = base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	L = base.F64_sub(float64(3), base.F64_mul(K, J))
	N = base.F64_mul(g, base.F64_div(base.F64_sub(K, L), base.F64_sub(float64(6), base.F64_mul(c, L))))
	if f == 0 {
		goto r
	}
	h = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(N, r)), r), g)
	switch f + 1 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	}
	P = base.F64_reinterpret_i64(base.I64_extend_i32_u(f+1023) << 52)
	if 57 <= uint32(f) {
		goto u
	}
	R = float64(1)
	S = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-f) << 52)
	if uint32(f) <= 19 {
		goto v
	}
	T = base.F64_add(base.F64_sub(c, base.F64_add(h, S)), R)
w:
	t = base.F64_mul(T, P)
g:
	b = t
a:
	if uint64(v) <= 4607182418800017407 {
		goto x
	}
	u = base.F64_mul(k, base.F64_add(b, base.F64_div(b, base.F64_add(b, float64(1)))))
	goto d
o:
	if uint32(j) < 1016070144 {
		t = a
		goto g
	}
	c = a
	f = 0
	r = float64(0)
	goto q
e:
	G = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	H = base.F64_convert_i32_s(G)
	p = G
	l = base.F64_mul(H, float64(1.9082149292705877e-10))
	n = base.F64_add(a, base.F64_mul(H, float64(-0.6931471803691238)))
	goto f
n:
	if base.F64_ne(a, a) != 0 {
		t = a
		goto g
	}
	if w < 0 {
		goto y
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto e
	}
	b = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
y:
	b = float64(-1)
	goto a
p:
	p = 1
	l = float64(1.9082149292705877e-10)
	n = base.F64_add(a, float64(-0.6931471803691238))
	goto f
r:
	b = base.F64_sub(c, base.F64_sub(base.F64_mul(c, N), g))
	goto a
t:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto z
	}
	O = base.F64_sub(c, h)
	b = base.F64_add(base.F64_add(O, O), float64(1))
	goto a
s:
	b = base.F64_add(base.F64_mul(base.F64_sub(c, h), float64(0.5)), float64(-0.5))
	goto a
z:
	b = base.F64_mul(base.F64_sub(h, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
u:
	s = base.F64_add(base.F64_sub(c, h), float64(1))
	if f == 1024 {
		goto A
	}
	Q = base.F64_mul(s, P)
B:
	b = base.F64_add(Q, float64(-1))
	goto a
A:
	Q = base.F64_mul(base.F64_add(s, s), float64(8.98846567431158e+307))
	goto B
v:
	T = base.F64_add(base.F64_sub(R, S), base.F64_sub(c, h))
	goto w
x:
	if uint64(v) < 4490088828488384512 {
		V = q
		goto m
	}
	u = base.F64_mul(k, base.F64_sub(base.F64_add(b, b), base.F64_div(base.F64_mul(b, b), base.F64_add(b, float64(1)))))
	goto d
}
func Fn863(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ar, n, F, as, G, at, H, s, au, I, av, aw, J, K, L, N int32
	var ax, O, o, P, t, f, j, Q, R int32
	var ay, b, S, p, q, T, d, u, U, g, V, W, X, i, Y, Z float64
	var v, aa, ab, ac, ad, w, e, ae, af, az, aA, aB, ag, ah, ai, aC float64
	var aD, k, x, aE, aF, aG, aH, aI, y, aj, z, ak, l, al, am, an float64
	var ao, ap, h, aJ, aq, r float64
	var A, B, C, D, aK, E int64
	ar = m.G0
	n = ar - 16
	m.G0 = n
	F = 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if as != F {
		goto j
	}
	s = l0 + 48
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if au == 5 {
		O = s
		goto d
	}
	I = 1
	m.StepsLeft = c - 1
	av = Fn2825(m, s, n+8, I)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto e
	}
	if av != 0 {
		goto k
	}
	J = I
	K = 9
	L = s
	N = 20
l:
	m.StepsLeft = c - 1
	Fn2807(m, K, J, 0, N, L)
	a = m.M
	c = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
m:
	m.G0 = n + 16
	m.StepsLeft = c
	return
d:
	ay = *(*float64)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	b = base.F64_abs(ay)
	A = base.I64_reinterpret_f64(b)
	if uint64(A) <= 4604418530035630079 {
		goto n
	}
	if uint64(A) <= 4649454526309335039 {
		goto o
	}
	m.StepsLeft = c - 1
	aJ = Fn6068(m, base.F64_add(b, float64(-1416.0996898839683)))
	a = m.M
	c = m.StepsLeft
	aq = float64(2.247116418577895e+307)
	r = base.F64_mul(base.F64_mul(aJ, aq), aq)
c:
	*(*float64)(unsafe.Add(a, uint32(l1))) = r
	goto m
k:
	O = n + 8
	goto d
j:
	G = 1
	m.StepsLeft = c - 1
	Fn2806(m, G, G)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		H = 0
		J = H
		K = F
		L = 0
		N = H
		goto l
	}
e:
	m.StepsLeft = c
	return
n:
	if uint64(A) < 4490088828488384512 {
		r = float64(1)
		goto c
	}
	B = base.I64_reinterpret_f64(b)
	o = base.I32_wrap_i64(int64(uint64(B)>>32)) & 2147483647
	if 1078159482 <= uint32(o) {
		goto p
	}
	if uint32(o) < 1071001155 {
		goto q
	}
	if 1072734897 < uint32(o) {
		goto f
	}
	if 0 <= B {
		goto r
	}
	t = -1
	p = float64(-1.9082149292705877e-10)
	q = base.F64_add(b, float64(0.6931471803691238))
g:
	T = base.F64_sub(q, p)
	d = T
	f = t
	u = base.F64_sub(base.F64_sub(q, T), p)
s:
	U = base.F64_mul(d, float64(0.5))
	g = base.F64_mul(d, U)
	V = base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	W = base.F64_sub(float64(3), base.F64_mul(V, U))
	X = base.F64_mul(g, base.F64_div(base.F64_sub(V, W), base.F64_sub(float64(6), base.F64_mul(d, W))))
	if f == 0 {
		goto t
	}
	i = base.F64_sub(base.F64_sub(base.F64_mul(d, base.F64_sub(X, u)), u), g)
	switch f + 1 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	Z = base.F64_reinterpret_i64(base.I64_extend_i32_u(f+1023) << 52)
	if 57 <= uint32(f) {
		goto w
	}
	ab = float64(1)
	ac = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-f) << 52)
	if uint32(f) <= 19 {
		goto x
	}
	ad = base.F64_add(base.F64_sub(d, base.F64_add(i, ac)), ab)
y:
	w = base.F64_mul(ad, Z)
h:
	e = w
a:
	ae = float64(1)
	af = base.F64_add(e, ae)
	r = base.F64_add(base.F64_div(base.F64_mul(e, e), base.F64_add(af, af)), ae)
	goto c
q:
	if uint32(o) < 1016070144 {
		w = b
		goto h
	}
	d = b
	f = 0
	u = float64(0)
	goto s
f:
	P = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), b)))
	S = base.F64_convert_i32_s(P)
	t = P
	p = base.F64_mul(S, float64(1.9082149292705877e-10))
	q = base.F64_add(b, base.F64_mul(S, float64(-0.6931471803691238)))
	goto g
p:
	if base.F64_ne(b, b) != 0 {
		w = b
		goto h
	}
	if B < 0 {
		goto z
	}
	if base.F64_gt(b, float64(709.782712893384)) == 0 {
		goto f
	}
	e = base.F64_mul(b, float64(8.98846567431158e+307))
	goto a
z:
	e = float64(-1)
	goto a
r:
	t = 1
	p = float64(1.9082149292705877e-10)
	q = base.F64_add(b, float64(-0.6931471803691238))
	goto g
t:
	e = base.F64_sub(d, base.F64_sub(base.F64_mul(d, X), g))
	goto a
v:
	if base.F64_lt(d, float64(-0.25)) != 0 {
		goto A
	}
	Y = base.F64_sub(d, i)
	e = base.F64_add(base.F64_add(Y, Y), float64(1))
	goto a
u:
	e = base.F64_add(base.F64_mul(base.F64_sub(d, i), float64(0.5)), float64(-0.5))
	goto a
A:
	e = base.F64_mul(base.F64_sub(i, base.F64_add(d, float64(0.5))), float64(-2))
	goto a
w:
	v = base.F64_add(base.F64_sub(d, i), float64(1))
	if f == 1024 {
		goto B
	}
	aa = base.F64_mul(v, Z)
C:
	e = base.F64_add(aa, float64(-1))
	goto a
B:
	aa = base.F64_mul(base.F64_add(v, v), float64(8.98846567431158e+307))
	goto C
x:
	ad = base.F64_add(base.F64_sub(ab, ac), base.F64_sub(d, i))
	goto y
o:
	C = base.I64_reinterpret_f64(b)
	j = base.I32_wrap_i64(int64(uint64(C)>>52)) & 2047
	if uint32(j-969) < 63 {
		goto D
	}
	if uint32(j) < 969 {
		goto E
	}
	if uint32(j) < 1033 {
		Q = 0
		goto i
	}
	if C == -4503599627370496 {
		goto F
	}
	if j == 2047 {
		goto G
	}
	if C < 0 {
		goto H
	}
	m.StepsLeft = c - 1
	aA = Fn6067(m, 0)
	a = m.M
	c = m.StepsLeft
	h = aA
b:
	r = base.F64_mul(base.F64_add(h, base.F64_div(float64(1), h)), float64(0.5))
	goto c
i:
	aB = *(*float64)(unsafe.Add(a, _consts[46]))
	ag = *(*float64)(unsafe.Add(a, _consts[47]))
	ah = base.F64_add(base.F64_mul(b, aB), ag)
	ai = base.F64_sub(ah, ag)
	aC = *(*float64)(unsafe.Add(a, _consts[48]))
	aD = *(*float64)(unsafe.Add(a, _consts[49]))
	k = base.F64_add(base.F64_mul(ai, aC), base.F64_add(base.F64_mul(ai, aD), b))
	x = base.F64_mul(k, k)
	aE = *(*float64)(unsafe.Add(a, _consts[50]))
	aF = *(*float64)(unsafe.Add(a, _consts[51]))
	aG = *(*float64)(unsafe.Add(a, _consts[52]))
	aH = *(*float64)(unsafe.Add(a, _consts[53]))
	D = base.I64_reinterpret_f64(ah)
	R = base.I32_wrap_i64(D) << 4 & 2032
	aI = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[54])))
	y = base.F64_add(base.F64_mul(base.F64_mul(x, x), base.F64_add(base.F64_mul(k, aE), aF)), base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(k, aG), aH)), base.F64_add(aI, k)))
	aK = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[55])))
	E = aK + D<<45
	if Q == 0 {
		goto I
	}
	ap = base.F64_reinterpret_i64(E)
	h = base.F64_add(base.F64_mul(ap, y), ap)
	goto b
D:
	Q = j
	goto i
E:
	h = float64(1)
	goto b
F:
	h = float64(0)
	goto b
G:
	h = base.F64_add(b, float64(1))
	goto b
H:
	m.StepsLeft = c - 1
	az = Fn6066(m, 0)
	a = m.M
	c = m.StepsLeft
	h = az
	goto b
I:
	if D&2147483648 == 0 {
		goto J
	}
	z = base.F64_reinterpret_i64(E + 4602678819172646912)
	ak = base.F64_mul(z, y)
	l = base.F64_add(ak, z)
	if base.F64_lt(l, float64(1)) != 0 {
		goto K
	}
	an = l
L:
	ao = base.F64_mul(an, float64(2.2250738585072014e-308))
M:
	h = ao
	goto b
J:
	aj = base.F64_reinterpret_i64(E - 4544132024016830464)
	ao = base.F64_mul(base.F64_add(base.F64_mul(aj, y), aj), float64(5.486124068793689e+303))
	goto M
K:
	al = float64(1)
	am = base.F64_add(l, al)
	an = base.F64_add(base.F64_add(am, base.F64_add(base.F64_add(ak, base.F64_sub(z, l)), base.F64_add(l, base.F64_sub(al, am)))), float64(-1))
	goto L
}
func Fn865(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var R, j, s, S, t, T, u, o, U, v, V, W, w, x, y, z int32
	var X, A, p, k int32
	var d, e, Y, B, Z, C, D, b, E, F, l, G, H, I, f, J float64
	var K, q, L, r, g, N, n, h, O float64
	var P, i, Q int64
	R = m.G0
	j = R - 16
	m.G0 = j
	s = 1
	S = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if S != s {
		goto h
	}
	o = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+56)))
	if U == 5 {
		A = o
		goto c
	}
	v = 1
	m.StepsLeft = a - 1
	V = Fn2825(m, o, j+8, v)
	c = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	if V != 0 {
		goto i
	}
	w = v
	x = 9
	y = o
	z = 20
j:
	m.StepsLeft = a - 1
	Fn2807(m, x, w, 0, z, y)
	c = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto d
	}
k:
	m.G0 = j + 16
	m.StepsLeft = a
	return
c:
	d = *(*float64)(unsafe.Add(c, uint32(A)))
	*(*int32)(unsafe.Add(c, uint32(l1)+8)) = 5
	e = base.F64_abs(d)
	P = base.I64_reinterpret_f64(d)
	p = base.I32_wrap_i64(int64(uint64(P)>>52)) & 2047
	if 1049 <= uint32(p) {
		goto l
	}
	if 1024 <= uint32(p) {
		goto m
	}
	if uint32(p) < 997 {
		h = e
		goto a
	}
	C = base.F64_mul(d, d)
	D = float64(1)
	b = base.F64_add(e, base.F64_div(C, base.F64_add(base.F64_sqrt(base.F64_add(C, D)), D)))
	E = float64(0)
	i = base.I64_reinterpret_f64(b)
	if i <= 4601133429810003967 {
		goto n
	}
	if uint64(i) <= 9218868437227405311 {
		goto e
	}
	n = b
b:
	h = n
a:
	if P < 0 {
		goto o
	}
	O = h
p:
	*(*float64)(unsafe.Add(c, uint32(l1))) = O
	goto k
i:
	A = j + 8
	goto c
h:
	t = 1
	m.StepsLeft = a - 1
	Fn2806(m, t, t)
	c = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		u = 0
		w = u
		x = s
		y = 0
		z = u
		goto j
	}
d:
	m.StepsLeft = a
	return
l:
	m.StepsLeft = a - 1
	Y = Fn6074(m, e)
	c = m.M
	a = m.StepsLeft
	h = base.F64_add(Y, float64(0.6931471805599453))
	goto a
m:
	B = float64(1)
	m.StepsLeft = a - 1
	Z = Fn6074(m, base.F64_add(base.F64_add(e, e), base.F64_div(B, base.F64_add(e, base.F64_sqrt(base.F64_add(base.F64_mul(d, d), B))))))
	c = m.M
	a = m.StepsLeft
	h = Z
	goto a
f:
	n = N
	goto b
g:
	q = base.F64_div(f, base.F64_add(f, float64(2)))
	L = base.F64_mul(f, base.F64_mul(f, float64(0.5)))
	r = base.F64_mul(q, q)
	g = base.F64_mul(r, r)
	N = base.F64_add(base.F64_mul(J, float64(0.6931471803691238)), base.F64_add(f, base.F64_sub(base.F64_add(base.F64_mul(q, base.F64_add(L, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(r, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), K), L)))
	goto f
e:
	F = float64(1)
	l = base.F64_add(b, F)
	Q = base.I64_reinterpret_f64(l)
	k = base.I32_wrap_i64(int64(uint64(Q)>>32)) + 614242
	if 1074790399 < uint32(k) {
		goto q
	}
	G = base.F64_sub(b, base.F64_add(l, float64(-1)))
r:
	if uint32(k) <= 1129316351 {
		goto s
	}
	H = float64(0)
t:
	I = base.F64_convert_i32_s(int32(uint32(k)>>20) - 1023)
	f = base.F64_add(base.F64_reinterpret_i64(Q&4294967295|base.I64_extend_i32_u(k&1048575+1072079006)<<32), float64(-1))
	J = I
	K = base.F64_add(base.F64_mul(I, float64(1.9082149292705877e-10)), H)
	goto g
n:
	if 13830554455654793216 <= uint64(i) {
		goto u
	}
	if uint32(base.I32_wrap_i64(int64(uint64(i)>>31))) < 2034237440 {
		goto v
	}
	if 13822319959671308288 <= uint64(i) {
		goto e
	}
	f = b
	J = E
	K = E
	goto g
u:
	if base.F64_eq(b, float64(-1)) != 0 {
		N = math.Float64frombits(uint64(0xfff0000000000000))
		goto f
	}
	n = base.F64_div(base.F64_sub(b, b), float64(0))
	goto b
v:
	n = b
	goto b
q:
	G = base.F64_add(base.F64_sub(b, l), F)
	goto r
s:
	H = base.F64_div(G, l)
	goto t
o:
	O = base.F64_neg(h)
	goto p
}
func Fn896(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn2822(m, e, c+12, i)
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
	D = Fn2822(m, f, c+8, k)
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
	Fn2807(m, q, p, r, r, o)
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
	Fn2806(m, h, h)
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
	H = *(*int32)(unsafe.Add(a, _consts[56]))
	s = 0
	m.StepsLeft = b - 1
	I = Fn2795(m, H, s, 8448423, s)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
l:
	K = *(*int32)(unsafe.Add(a, _consts[57]))
	u = 0
	m.StepsLeft = b - 1
	L = Fn2795(m, K, u, 8443104, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn982(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, d, n, o, u, p, q, v, w, c, x, e, y, z, A int32
	var B, C, D, g, E, r, s, F, G, H, h, I, J, K, i, j int32
	var k, l, L int32
	f = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto f
	}
	p = l0 + 48
	q = 9
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 10 {
		goto g
	}
	c = p
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x != 7 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(y) < 2 {
		goto d
	}
	m.StepsLeft = b - 1
	z = Fn4449(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if B&64 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C - 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 7 {
		goto c
	}
d:
	if n == 1 {
		goto i
	}
	g = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto j
	}
	s = 2
	m.StepsLeft = b - 1
	F = Fn2822(m, g, d+12, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		i = g
		j = q
		k = 0
		l = s
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = H
e:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	J = Fn6179(m, h, 1, 352, 351, 350, 349, 340, 348, 339, 347, 346, 345, 344, 343, 342, 341)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4503(m, I, J, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
k:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2807(m, j, l, 0, k, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto k
f:
	o = 1
	m.StepsLeft = b - 1
	Fn2806(m, o, 2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		i = f
		j = o
		k = f
		l = f
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	c = w + 8
	goto h
c:
	i = c
	j = q
	k = 6
	l = 1
	goto b
i:
	h = 0
	goto e
j:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	h = r
	goto e
}
func Fn996(m *base.Module, l0 int32, l1 int32) {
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
	Fn2807(m, z, x, 0, A, y)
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
	d = Fn993(m, c, 1)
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
	g = Fn995(m, d, F)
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
	Fn2806(m, r, r)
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
	R = Fn4449(m, e)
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
func Fn997(m *base.Module, l0 int32, l1 int32) {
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
	Fn2807(m, G, E, 0, H, F)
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
	c = Fn993(m, d, 1)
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
	Fn2806(m, y, y)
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
	X = Fn4449(m, h)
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
	i = Fn995(m, c, 1)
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
func Fn1017(m *base.Module, l0 int32, l1 int32) {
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
	if e == 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if s&8 == 0 {
		goto d
	}
	j = 11
e:
	f = 0
	m.StepsLeft = a - 1
	Fn2807(m, j, e, f, f, f)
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
d:
	u = *(*int32)(unsafe.Add(b, _consts[42]))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u)+27)))
	if v&2 != 0 {
		goto f
	}
	n = l0 + 48
	m.StepsLeft = a - 1
	A = Fn4126(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if C == 7 {
		goto g
	}
	o = e
h:
	m.StepsLeft = a - 1
	F = Fn4431(m, o)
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
	if g == e {
		goto b
	}
	p = g + 1
	m.StepsLeft = a - 1
	Fn1018(m, A, l1, h, p)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = p
	h = h + 16
	goto i
c:
	i = 1
	m.StepsLeft = a - 1
	Fn2806(m, i, -1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		j = i
		goto e
	}
a:
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = a - 1
	c = Fn4098(m)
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
	Fn4551(m, 0, 8391962, d)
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
	l = z - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = l
	if l != 0 {
		goto b
	}
	if k&128 == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
g:
	D = *(*int32)(unsafe.Add(b, uint32(n)))
	E = *(*int32)(unsafe.Add(b, uint32(D)+24))
	o = E
	goto h
}
func Fn1036(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, z, d, e, q, A, B, r, i, C, j, k, s, f, D, t int32
	var u, E, v, l, F, G, H, I, w, g, J, h, K, L, x, N int32
	var O, P, c, y, n, o, Q, R, S int32
	p = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == p {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if B&8 == 0 {
		goto g
	}
	r = 11
h:
	i = 0
	m.StepsLeft = a - 1
	Fn2807(m, r, e, i, i, i)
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
g:
	j = p
	k = l0 + 32
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == e {
		goto j
	}
	s = j + 1
	f = k + 16
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k+24))))
	if D == 7 {
		j = s
		k = f
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if t == 10 {
		goto k
	}
	v = f
	l = t
l:
	switch l {
	case 0:
		w = 8464064
		goto d
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = a - 1
	I = Fn2802(m, l)
	b = m.M
	a = m.StepsLeft
	g = I
c:
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	m.StepsLeft = a - 1
	Fn2809(m, s, 8457245, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
f:
	q = 1
	m.StepsLeft = a - 1
	Fn2806(m, q, -1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		r = q
		goto h
	}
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
		goto p
	}
e:
	m.StepsLeft = a - 1
	O = Fn4449(m, h)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
	y = 0
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	n = e - 1
	o = l0 - -64
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n != 0 {
		goto r
	}
	if y == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = S + 1
	goto b
k:
	u = *(*int32)(unsafe.Add(b, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(u)+16)))
	v = u + 8
	l = E
	goto l
d:
	g = w
	goto c
n:
	w = 8477836
	goto d
m:
	g = 8481809
	goto c
o:
	F = *(*int32)(unsafe.Add(b, uint32(v)))
	G = *(*int32)(unsafe.Add(b, uint32(F)+16))
	H = *(*int32)(unsafe.Add(b, uint32(G)+4))
	g = H + 16
	goto c
r:
	Q = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	Fn4486(m, c, Q, 1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = n - 1
	o = o + 16
	goto q
}
func Fn1037(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, z, d, e, q, A, B, r, i, C, j, k, s, f, D, t int32
	var u, E, v, l, F, G, H, I, w, g, J, h, K, L, x, N int32
	var O, P, c, y, n, o, Q, R, S, T int32
	_ = R
	p = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if e == p {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if B&8 == 0 {
		goto g
	}
	r = 11
h:
	i = 0
	m.StepsLeft = a - 1
	Fn2807(m, r, e, i, i, i)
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
g:
	j = p
	k = l0 + 32
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == e {
		goto j
	}
	s = j + 1
	f = k + 16
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k+24))))
	if D == 7 {
		j = s
		k = f
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if t == 10 {
		goto k
	}
	v = f
	l = t
l:
	switch l {
	case 0:
		w = 8464064
		goto d
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = a - 1
	I = Fn2802(m, l)
	b = m.M
	a = m.StepsLeft
	g = I
c:
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	m.StepsLeft = a - 1
	Fn2809(m, s, 8457245, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
f:
	q = 1
	m.StepsLeft = a - 1
	Fn2806(m, q, -1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		r = q
		goto h
	}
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
		goto p
	}
e:
	m.StepsLeft = a - 1
	O = Fn4449(m, h)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = O
	y = 0
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	n = e - 1
	o = l0 - -64
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n != 0 {
		goto r
	}
	if y == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = T + 1
	goto b
k:
	u = *(*int32)(unsafe.Add(b, uint32(f)))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(u)+16)))
	v = u + 8
	l = E
	goto l
d:
	g = w
	goto c
n:
	w = 8477836
	goto d
m:
	g = 8481809
	goto c
o:
	F = *(*int32)(unsafe.Add(b, uint32(v)))
	G = *(*int32)(unsafe.Add(b, uint32(F)+16))
	H = *(*int32)(unsafe.Add(b, uint32(G)+4))
	g = H + 16
	goto c
r:
	Q = *(*int32)(unsafe.Add(b, uint32(o)))
	m.StepsLeft = a - 1
	R = Fn1033(m, c, Q)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	n = n - 1
	o = o + 16
	goto q
}
func Fn1042(m *base.Module, l0 int32, l1 int32) {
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
	Fn2807(m, r, s, 0, p, q)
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
	Fn2806(m, l, l)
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
func Fn1125(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, l, t, f, g, u, h, n, v, o, w, d int64
	var x, c, p, q, i, y, z, A, B, r, j, k, C, D, E, F int32
	var s, G, H int32
	e = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	p = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = 0
	l = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, c+16, p)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[58]))
	if A != 0 {
		d = e
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(c)+16))
	f = t<<(uint(base.I64_extend_i32_u(i<<3))%64) | l
	B = *(*int32)(unsafe.Add(b, uint32(c)+24))
	r = B + i
	if uint32(r) < 8 {
		i = r
		l = f
		goto c
	}
	if l1 == -1 {
		goto d
	}
	g = l1 + 1
	if g&l1 == 0 {
		goto e
	}
	u = base.I64_rem_u_s(int64(-1), g)
	j = 0
	h = f
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint64(-2-u) < uint64(h) {
		goto g
	}
	w = base.I64_rem_u_s(h, g)
	d = w
a:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	d = f
	goto a
e:
	d = l1 & f
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = 50
	G = *(*int32)(unsafe.Add(b, _consts[59]))
	m.StepsLeft = a - 1
	Fn4551(m, G, 8413147, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = e
	goto a
g:
	if j == 50 {
		goto h
	}
	k = 0
	n = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	m.T0[C].(func(*base.Module, int32, int32))(m, c+16, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, _consts[58]))
	if E != 0 {
		d = e
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(c)+16))
	o = v<<(uint(base.I64_extend_i32_u(k<<3))%64) | n
	F = *(*int32)(unsafe.Add(b, uint32(c)+24))
	s = F + k
	if uint32(s) < 8 {
		k = s
		n = o
		goto i
	}
	j = j + 1
	h = o
	goto f
}
func Fn1137(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, s, c, t, u, v, l, w, x, y, z, d, e, n, f int32
	var g, o, h, i, j, p int32
	var A, B, k int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	s = m.G0
	c = s - 16
	m.G0 = c
	t = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if t == 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	l = 8
	m.StepsLeft = b - 1
	w = Fn1133(m, c+l, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -1 {
		goto d
	}
	m.StepsLeft = b - 1
	B = Fn1134(m, 11165622)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = B
e:
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[60])) = uint8(z)
	d = base.I32_wrap_i64(k)
	e = base.I32_wrap_i64(int64(uint64(k) >> 32))
f:
	n = base.I32_div_s(e, int32(52774))
	f = (e+n*-52774)*40692 + n*-3791
	if f < 0 {
		goto g
	}
	g = f
h:
	*(*int32)(unsafe.Add(a, _consts[62])) = g
	o = base.I32_div_s(d, int32(53668))
	h = (d+o*-53668)*40014 + o*-12211
	if h < 0 {
		goto i
	}
	i = h
j:
	*(*int32)(unsafe.Add(a, _consts[61])) = i
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	j = i - g
	if j <= 0 {
		goto k
	}
	p = j
l:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_mul(base.F64_convert_i64_u(base.I64_extend_i32_s(p)), float64(4.656613e-10))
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
	u = *(*int32)(unsafe.Add(a, _consts[61]))
	v = *(*int32)(unsafe.Add(a, _consts[62]))
	d = u
	e = v
	goto f
d:
	A = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = A
	goto e
g:
	g = f + 2147483399
	goto h
i:
	i = h + 2147483563
	goto j
k:
	p = j + 2147483562
	goto l
}
func Fn1139(m *base.Module, l0 int32, l1 int32) {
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
	B = Fn2822(m, e, c+12, k)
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
	E = Fn2822(m, f, c+8, n)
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
	I = Fn1136(m, o, g)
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
	w = Fn1135(m)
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
	Fn2807(m, s, t, u, u, r)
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
	Fn2806(m, j, j)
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
	Fn2810(m, 2, 8560638, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1141(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, v, c, e, w, x, j, k, y, f, z, A, l, B, C, g int32
	var D, n, o, E, F, G, d, h, H, I, J, K, p, q, r, s int32
	var t, u, L int32
	i = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == i {
		goto e
	}
	j = 1
	if base.B2i32(e != j)&base.B2i32(uint32(e) < 3) == 0 {
		goto f
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 4 {
		goto g
	}
	l = 1
	m.StepsLeft = b - 1
	B = Fn2822(m, f, c+12, l)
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
h:
	g = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto i
	}
	o = 2
	m.StepsLeft = b - 1
	E = Fn2822(m, g, c+8, o)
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
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d < h {
		goto k
	}
	m.StepsLeft = b - 1
	J = Fn1136(m, h, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	w = Fn1135(m)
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
	Fn2807(m, s, t, u, u, r)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
f:
	k = 2
	m.StepsLeft = b - 1
	Fn2806(m, k, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = 0
	s = j
	t = i
	goto d
c:
	r = p
	s = 9
	t = q
	goto d
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	d = n
	goto j
k:
	m.StepsLeft = b - 1
	H = Fn1136(m, d, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto b
}
func Fn1142(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, g, t, h, u, f, v, i, j, w, x, k, l, n, o int32
	var y, z, e, A, c, B, p, C, D, E, F, G, q, H, I, J int32
	var K, r int32
	s = m.G0
	d = s - 16
	m.G0 = d
	g = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != g {
		goto d
	}
	f = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	w = Fn2822(m, f, d+12, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	k = j
	l = f
	n = 9
g:
	o = 0
	m.StepsLeft = b - 1
	Fn2807(m, n, k, o, o, l)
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
c:
	if e <= 0 {
		goto h
	}
	m.StepsLeft = b - 1
	c = Fn4609(m, e&2147483640+24)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	p = c + 16
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	D = Fn901(m, p, C, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(p+I))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K&64 != 0 {
		goto j
	}
	r = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = z
	goto c
d:
	h = 1
	m.StepsLeft = b - 1
	Fn2806(m, h, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		k = 0
		l = 0
		n = g
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	e = i
	goto c
h:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	q = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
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
	goto b
j:
	r = 6
	goto k
}
func Fn1153(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, l, y, n, z, o, f, A, p, q, B, C, r, s, t int32
	var u, D, E, g, h, d, F, v, e, i, j, k, w, G, H, I int32
	x = m.G0
	c = x - 16
	m.G0 = c
	l = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != l {
		goto c
	}
	f = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto d
	}
	q = 1
	m.StepsLeft = b - 1
	B = Fn2829(m, f, c+12, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	r = q
	s = 9
	t = f
	u = 4
f:
	m.StepsLeft = b - 1
	Fn2807(m, s, r, 0, u, t)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	d = Fn4613(m, h, 2, 24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h << 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	v = 16
	e = d + v
	i = g + v
	j = h
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(I)
	goto g
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = E
	goto b
c:
	n = 1
	m.StepsLeft = b - 1
	Fn2806(m, n, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		o = 0
		r = o
		s = l
		t = 0
		u = o
		goto f
	}
a:
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	g = p
	goto b
i:
	k = 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>4))+uint32(_consts[63]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(H)
	e = e + 2
	i = i + k
	j = j - k
	goto h
}
func Fn1162(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(b) < uint32(f) {
		goto g
	}
	m.StepsLeft = a
	return
a:
	b = d + 1
	goto f
d:
	d = g
	goto a
g:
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
		goto d
	}
	base.MemoryFill(m, l2+e, int32(1), i)
	goto d
b:
	j = b + 1
	if base.B2i32(e != 46)|base.B2i32(uint32(f) <= uint32(j)) != 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	if r != 46 {
		goto e
	}
	if uint32(b) <= uint32(l0) {
		goto h
	}
	if uint32(f) <= uint32(b+2) {
		goto i
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint32(b-1))))
	v = int32(*(*uint8)(unsafe.Add(c, uint32(b)+2)))
	if uint32(v) < uint32(u) {
		goto j
	}
	o = 0
	m.StepsLeft = a - 1
	Fn5906(m, o, 2, 8490776, o)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	d = b
	goto a
e:
	y = 1
	*(*uint8)(unsafe.Add(c, uint32(l2+e))) = uint8(y)
	d = b
	goto a
h:
	k = 0
	m.StepsLeft = a - 1
	Fn5906(m, k, 2, 8564808, k)
	c = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		d = b
		goto a
	}
c:
	m.StepsLeft = a
	return
i:
	l = 0
	m.StepsLeft = a - 1
	Fn5906(m, l, 2, 8564754, l)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	d = b
	goto a
j:
	n = 0
	m.StepsLeft = a - 1
	Fn5906(m, n, 2, 8471199, n)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	d = b
	goto a
}
func Fn1171(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, F, c, p, q, G, d, H, I, r, J, K, L, f, s, t int32
	var u, g, h, i, j, N, v, k, l, w, O, n, P, x, y, z int32
	var Q, o, A, R, B, S, C, D, E, T int32
	e = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-3) <= 4294967293 {
		goto j
	}
	d = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch H - 6 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	r = 1
	m.StepsLeft = b - 1
	J = Fn2829(m, d, c+12, r)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto d
	}
	g = 9
	h = d
	i = 26
	j = r
e:
	m.StepsLeft = b - 1
	Fn2807(m, g, j, 0, i, h)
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
f:
	m.StepsLeft = b - 1
	Fn1170(m, E, D, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
m:
	C = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	D = f
	E = C
	goto f
n:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B != 0 {
		D = v
		E = B
		goto f
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8456980, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
c:
	if f != 0 {
		goto m
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[42]))
	if l == k {
		o = k
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if O == 1 {
		z = w
		goto h
	}
	m.StepsLeft = b - 1
	n = Fn4095(m, l)
	a = m.M
	b = m.StepsLeft
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch P - 1 {
	case 0:
		z = n
		goto h
	case 1:
		goto o
	default:
		o = k
	}
g:
	A = o
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b - 1
	Fn4553(m, 8458913, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
q:
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	if v != 0 {
		goto n
	}
	goto c
j:
	q = 1
	m.StepsLeft = b - 1
	Fn2806(m, q, 2)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		g = q
		h = e
		i = 0
		j = e
		goto e
	}
a:
	m.StepsLeft = b
	return
i:
	if p == 1 {
		goto c
	}
	s = l0 - -64
	t = 7
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if u == t {
		goto q
	}
	if u == 1 {
		goto c
	}
	g = 9
	h = s
	i = t
	j = 2
	goto e
d:
	f = 0
	goto i
k:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	goto d
l:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	f = I
	goto i
h:
	Q = *(*int32)(unsafe.Add(a, uint32(z)+8))
	o = Q + 16
	goto g
o:
	x = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if x != 0 {
		goto r
	}
	y = 8456567
s:
	A = y
	goto p
r:
	y = x + 16
	goto s
}
func Fn1188(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, i, y, e, z, A, j, B, C, f, D, E, k, F int32
	var G, H, g, l, n, I, J, K, h, L, N, O, o, p, q, r int32
	var s, t, u, v, w, P int32
	d = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(d)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i&-2 != 2 {
		goto g
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto h
	}
	j = 1
	m.StepsLeft = b - 1
	B = Fn2829(m, e, c+12, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		o = e
		p = j
		goto b
	}
i:
	f = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 6 {
		goto j
	}
	k = 2
	m.StepsLeft = b - 1
	F = Fn2829(m, f, c+8, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		o = f
		p = k
		goto b
	}
k:
	if i == 2 {
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch H - 2 {
	case 0:
		goto m
	case 1:
		g = 1
		goto c
	default:
	}
	l = 3
	n = l0 + 80
	m.StepsLeft = b - 1
	I = Fn2819(m, n, c+7, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		q = n
		r = l
		s = 2
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	h = K
e:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1189(m, l1, L, N, h&1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
n:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2807(m, w, v, 0, t, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto n
g:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		t = 0
		u = d
		v = d
		w = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
d:
	t = s
	u = q
	v = r
	w = 9
	goto f
b:
	q = o
	r = p
	s = 4
	goto d
h:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto i
j:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	goto k
l:
	h = 0
	goto e
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(g)
	h = g
	goto e
m:
	g = 0
	goto c
}
func Fn1197(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, i, y, e, z, A, j, B, C, f, D, E, k, F int32
	var G, g, H, l, n, I, J, K, h, L, N, O, o, p, q, r int32
	var s, t, u, v, w, P int32
	d = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i&-2 != 2 {
		goto f
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto g
	}
	j = 1
	m.StepsLeft = b - 1
	B = Fn2829(m, e, c+12, j)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		o = e
		p = j
		goto b
	}
h:
	f = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 6 {
		goto i
	}
	k = 2
	m.StepsLeft = b - 1
	F = Fn2829(m, f, c+8, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		o = f
		p = k
		goto b
	}
j:
	if i == 2 {
		goto k
	}
	g = l0 + 80
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if H == 4 {
		goto l
	}
	n = 3
	m.StepsLeft = b - 1
	I = Fn2822(m, g, c+4, n)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		q = g
		r = n
		s = 0
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = K
d:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1198(m, l1, L, N, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2807(m, w, v, 0, t, u)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto m
f:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		t = 0
		u = d
		v = d
		w = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
c:
	t = s
	u = q
	v = r
	w = 9
	goto e
b:
	q = o
	r = p
	s = 4
	goto c
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	goto j
k:
	h = 0
	goto d
l:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	h = l
	goto d
}
func Fn1198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, au, v, a9, av, w, W, c, d, n, f, B, ba, aw, C, X int32
	var D, bb, ax, E, Y, F, bc, Z, G, aa, H, bd, ay, az, h, i int32
	var x, aA, be, I, ab, bf, aB, aC, aD, aE, ac, aF, ad, o, p, J int32
	var aG, bg, aH, aI, aJ, aK, ae, aL, aM, aN, aO, bh, e, q, g, K int32
	var bi, aP, L, af, N, bj, aQ, O, ag, P, bk, ah, Q, ai, R, bl int32
	var aR, aS, j, k, y, aT, bm, S, aj, bn, aU, aV, aW, aX, ak, aY int32
	var al, r, s, T, aZ, bo, a0, a1, t, bp, am, an, ao, a2, a3, a4 int32
	var ap, a5, aq, bq, z, U, V, ar, br, a6, a7, l, A, bs, bt, bu int32
	var bv, a8, as, at int32
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if l3 < 0 {
		goto m
	}
	v = l3
n:
	if uint32(v) <= uint32(u) {
		goto o
	}
p:
	m.StepsLeft = a - 1
	Fn2810(m, 3, 8560744, 0)
	b = m.M
	a = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto q
	}
	m.StepsLeft = a
	return
o:
	av = 16
	w = l2 + av
	W = l1 + av
	c = W + v
	d = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	switch d {
	case 0:
		at = c
		goto f
	case 1:
		goto r
	default:
	}
	aK = u - v
	if uint32(aK) < uint32(d) {
		goto c
	}
	ae = u + W
	if base.B2i32(8 < uint32(d))&base.B2i32(1024 <= uint32(aK)) == 0 {
		goto s
	}
	bq = m.G0
	z = bq - 1024
	m.G0 = z
	if uint32(ae-c) <= uint32(d-1) {
		goto g
	}
	U = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if U == 1024 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(U+z))) = d + 1
	U = U + 4
	goto t
m:
	au = l3 + u
	if au < 0 {
		goto p
	}
	v = au
	goto n
q:
	m.StepsLeft = a
	return
f:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l0))) = at - W
	m.StepsLeft = a
	return
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	m.StepsLeft = a
	return
h:
	if as != 0 {
		at = as
		goto f
	}
	goto c
r:
	n = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	f = u - v
	B = 0
	if base.B2i32(c&3 == B)|base.B2i32(f == B) == B {
		goto v
	}
	h = c
	i = f
	x = base.B2i32(f != B)
d:
	if x == 0 {
		goto i
	}
	aA = n & 255
	be = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(aA == be)|base.B2i32(uint32(i) < 4) == 0 {
		goto w
	}
	aF = h
	ad = i
x:
	if ad == 0 {
		goto i
	}
	o = aF
	p = ad
a:
	J = o
	aG = p
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if n&255 == bg {
		goto z
	}
	aH = 1
	aI = aG - aH
	if aI != 0 {
		J = J + aH
		aG = aI
		goto y
	}
i:
	aJ = 0
A:
	as = aJ
	goto h
v:
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if ba == n&255 {
		goto B
	}
	aw = 1
	C = f - aw
	X = 0
	D = c + aw
	if base.B2i32(D&3 == X)|base.B2i32(C == X) != 0 {
		h = D
		i = C
		x = base.B2i32(C != X)
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bb == n&255 {
		o = D
		p = C
		goto a
	}
	ax = 2
	E = f - ax
	Y = 0
	F = c + ax
	if base.B2i32(F&3 == Y)|base.B2i32(E == Y) != 0 {
		h = F
		i = E
		x = base.B2i32(E != Y)
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bc == n&255 {
		o = F
		p = E
		goto a
	}
	Z = 3
	G = f - Z
	aa = 0
	H = c + Z
	if base.B2i32(H&Z == aa)|base.B2i32(G == aa) != 0 {
		h = H
		i = G
		x = base.B2i32(G != aa)
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bd == n&255 {
		o = H
		p = G
		goto a
	}
	ay = 4
	az = f - ay
	h = c + ay
	i = az
	x = base.B2i32(az != 0)
	goto d
B:
	o = c
	p = f
	goto a
w:
	I = h
	ab = i
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = *(*int32)(unsafe.Add(b, uint32(I)))
	aB = bf ^ aA*16843009
	aC = -2139062144
	if (16843008-aB|aB)&aC != aC {
		o = I
		p = ab
		goto a
	}
	aD = 4
	aE = I + aD
	ac = ab - aD
	if 3 < uint32(ac) {
		I = aE
		ab = ac
		goto C
	}
	aF = aE
	ad = ac
	goto x
z:
	aJ = J
	goto A
s:
	aL = d - 2
	aM = ae - d
	aN = 1
	aO = d - aN
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(w+aO))))
	e = c
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aM) < uint32(e) {
		goto c
	}
	q = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	g = aM + aN - e
	K = 0
	if base.B2i32(e&3 == K)|base.B2i32(g == K) == K {
		goto E
	}
	j = e
	k = g
	y = base.B2i32(g != K)
e:
	if y == 0 {
		goto j
	}
	aT = q & 255
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(aT == bm)|base.B2i32(uint32(k) < 4) == 0 {
		goto F
	}
	aY = j
	al = k
G:
	if al == 0 {
		goto j
	}
	r = aY
	s = al
b:
	T = r
	aZ = s
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if q&255 == bo {
		goto I
	}
	a0 = 1
	a1 = aZ - a0
	if a1 != 0 {
		T = T + a0
		aZ = a1
		goto H
	}
j:
	t = 0
J:
	if t == 0 {
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(t+aO))))
	if bp == bh {
		goto K
	}
L:
	e = t + 1
	goto D
E:
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bi == q&255 {
		goto M
	}
	aP = 1
	L = g - aP
	af = 0
	N = e + aP
	if base.B2i32(N&3 == af)|base.B2i32(L == af) != 0 {
		j = N
		k = L
		y = base.B2i32(L != af)
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bj == q&255 {
		r = N
		s = L
		goto b
	}
	aQ = 2
	O = g - aQ
	ag = 0
	P = e + aQ
	if base.B2i32(P&3 == ag)|base.B2i32(O == ag) != 0 {
		j = P
		k = O
		y = base.B2i32(O != ag)
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bk == q&255 {
		r = P
		s = O
		goto b
	}
	ah = 3
	Q = g - ah
	ai = 0
	R = e + ah
	if base.B2i32(R&ah == ai)|base.B2i32(Q == ai) != 0 {
		j = R
		k = Q
		y = base.B2i32(Q != ai)
		goto e
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if bl == q&255 {
		r = R
		s = Q
		goto b
	}
	aR = 4
	aS = g - aR
	j = e + aR
	k = aS
	y = base.B2i32(aS != 0)
	goto e
M:
	r = e
	s = g
	goto b
F:
	S = j
	aj = k
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bn = *(*int32)(unsafe.Add(b, uint32(S)))
	aU = bn ^ aT*16843009
	aV = -2139062144
	if (16843008-aU|aU)&aV != aV {
		r = S
		s = aj
		goto b
	}
	aW = 4
	aX = S + aW
	ak = aj - aW
	if 3 < uint32(ak) {
		S = aX
		aj = ak
		goto N
	}
	aY = aX
	al = ak
	goto G
I:
	t = T
	goto J
K:
	am = 0
	if aL == am {
		aq = am
		goto k
	}
	an = l2 + 17
	ao = t + 1
	a2 = aL
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if a3 == a4 {
		goto P
	}
	aq = a3 - a4
k:
	if aq == 0 {
		at = t
		goto f
	}
	goto L
P:
	ap = 1
	a5 = a2 - ap
	if a5 != 0 {
		an = an + ap
		ao = ao + ap
		a2 = a5
		goto O
	}
	aq = am
	goto k
Q:
	as = a8
	goto h
l:
	m.G0 = z + 1024
	goto Q
g:
	a8 = 0
	goto l
u:
	V = d
	ar = w
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V != 0 {
		goto S
	}
	a7 = ae - d
	l = c
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(a7) < uint32(l) {
		goto g
	}
	A = 0
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == A {
		a8 = l
		goto l
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(w+A))))
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(l+A))))
	if bs == bt {
		A = A + 1
		goto U
	}
	if l == a7 {
		goto g
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(l+d))))
	bv = *(*int32)(unsafe.Add(b, uint32(z+bu<<2)))
	l = l + bv
	goto T
S:
	br = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	*(*int32)(unsafe.Add(b, uint32(z+br<<2))) = V
	a6 = 1
	V = V - a6
	ar = ar + a6
	goto R
}
func Fn1225(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, h, w, i, x, j, g, y, k, l, z, A, n, o, p int32
	var q, B, C, r, s, d, D, t, E, e, f, F, u, G int32
	v = m.G0
	c = v - 16
	m.G0 = c
	h = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != h {
		goto c
	}
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto d
	}
	l = 1
	m.StepsLeft = b - 1
	z = Fn2829(m, g, c+12, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto e
	}
	n = l
	o = g
	p = 9
	q = 4
f:
	m.StepsLeft = b - 1
	Fn2807(m, p, n, 0, q, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	d = Fn4609(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(t)+12))
	e = E + 15
	f = d + 16
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 17 <= e+1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(G)
	goto g
e:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = C
	goto b
c:
	i = 1
	m.StepsLeft = b - 1
	Fn2806(m, i, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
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
d:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	r = k
	goto b
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+t))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(F)
	u = 1
	e = e - u
	f = f + u
	goto h
}
func Fn1227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u := m.M
	var d, v, e, w, F, Q, R, x, b, q, f, g, G, y, r, H int32
	var I, z, h, S, T, ak, al, U, V, W, X, i, A, j, B, J int32
	var Y, Z, C, c, s, k, l, K, D, t, L, N, E, n, aa, ab int32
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
	b = x
	q = d
	f = x
	g = x
	G = x
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(q) < uint32(R) {
		goto i
	}
	if b == 0 {
		goto j
	}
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
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = j + B
	Z = i + A
	C = 0
	c = C
	s = i
	k = C
	l = C
	K = C
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(s) < uint32(Z) {
		goto m
	}
	if c == 0 {
		goto n
	}
	if k == 0 {
		o = c
		goto b
	}
	if l == 0 {
		o = c
		goto b
	}
	if uint32(K) < 2 {
		o = c
		goto b
	}
	m.StepsLeft = a - 1
	ao = Fn1227(m, i, k, j, l)
	u = m.M
	a = m.StepsLeft
	o = ao + c
b:
	ag = c + k
	if uint32(A) <= uint32(ag) {
		O = o
		goto c
	}
	ah = c + l
	if uint32(B) <= uint32(ah) {
		O = o
		goto c
	}
	i = i + k + c
	A = A - ag
	j = j + l + c
	B = B - ah
	J = o + J
	goto k
o:
	m.StepsLeft = a
	return P + F
i:
	y = b
	r = e
	H = f
	I = g
	z = G
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(r) < uint32(Q)) {
		b = y
		q = q + 1
		f = H
		g = I
		G = z
		goto h
	}
	h = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = h + q
	if uint32(R) <= uint32(S) {
		goto d
	}
	T = h + r
	if uint32(Q) <= uint32(T) {
		goto d
	}
	ak = int32(*(*uint8)(unsafe.Add(u, uint32(S))))
	al = int32(*(*uint8)(unsafe.Add(u, uint32(T))))
	if ak != al {
		goto d
	}
	h = h + 1
	goto q
r:
	if uint32(y) < uint32(h) {
		goto s
	}
	U = y
	V = H
	W = I
	X = z
t:
	y = U
	r = r + 1
	H = V
	I = W
	z = X
	goto p
d:
	goto r
s:
	U = h
	V = q - d
	W = r - e
	X = z + 1
	goto t
e:
	goto o
j:
	P = 0
	goto e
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
u:
	p = O + J + b
	goto a
m:
	D = c
	t = j
	L = k
	N = l
	E = K
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(t) < uint32(Y)) {
		c = D
		s = s + 1
		k = L
		l = N
		K = E
		goto l
	}
	n = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = n + s
	if uint32(Z) <= uint32(aa) {
		goto f
	}
	ab = n + t
	if uint32(Y) <= uint32(ab) {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(u, uint32(aa))))
	an = int32(*(*uint8)(unsafe.Add(u, uint32(ab))))
	if am != an {
		goto f
	}
	n = n + 1
	goto w
x:
	if uint32(D) < uint32(n) {
		goto y
	}
	ac = D
	ad = L
	ae = N
	af = E
z:
	D = ac
	t = t + 1
	L = ad
	N = ae
	E = af
	goto v
f:
	goto x
y:
	ac = n
	ad = s - i
	ae = t - j
	af = E + 1
	goto z
c:
	goto u
n:
	O = 0
	goto c
}
func Fn1259(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, h, u, i, v, j, f, w, k, l, x, y, n, o, p int32
	var q, z, A, g, d, e, B, r, C, D, E, s, F, G int32
	var H int64
	t = m.G0
	c = t - 32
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
	l = 1
	m.StepsLeft = b - 1
	x = Fn2829(m, f, c+28, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	n = l
	o = f
	p = 9
	q = 4
g:
	m.StepsLeft = b - 1
	Fn2807(m, p, n, 0, q, o)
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
c:
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	e = Fn4609(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	r = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(C)
	if uint32(d) < 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9193864
	m.StepsLeft = b - 1
	D = Fn1130(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)+12))
	H = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	m.StepsLeft = b - 1
	Fn1258(m, c+8, s+16, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = A
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn2806(m, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		j = 0
		n = j
		o = 0
		p = h
		q = j
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	g = k
	goto c
h:
	base.MemoryCopy(m, r, g+16, d)
	goto i
}
func Fn1291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, f, r, O, P, l, Q, s, R, t, S, u, T, g, n, v int32
	var U, w, o, x, i, j, V, y, W, X, z, p, A, q, B, C int32
	var D, Y, E, c, d, Z, aa, ab, F, ac, G, ad, H, I, k, ae int32
	var af, h, J, K, ag, ah, ai, aj, ak, al, am, L, an, e int32
	_, _ = aj, al
	N = m.G0
	f = N - 16
	m.G0 = f
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = O + 1
	if r != 10 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if Y == D {
		goto j
	}
	E = l1
k:
	c = E
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if Z&4 != 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = G + (ad|d)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto c
	}
	k = I + G
	ae = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if d == ae {
		goto n
	}
o:
	H = k + 12
	goto m
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if P != 8 {
		e = 0
		goto a
	}
	if l2 != 0 {
		c = l1
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if Q != 1 {
		c = l1
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if s != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(l)+16))
	S = *(*int32)(unsafe.Add(a, uint32(t)+228))
	if S != 0 {
		c = l1
		goto b
	}
	u = t + 40
	T = *(*int32)(unsafe.Add(a, _consts[65]))
	g = *(*int32)(unsafe.Add(a, uint32(T)+264))
	n = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(n+(v|U)<<2)))
	if w == -1 {
		goto e
	}
	o = w + n
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if x == g {
		q = o
		goto f
	}
	i = o
	j = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(V != v) != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y != W {
		goto g
	}
	m.StepsLeft = b - 1
	X = Fn6131(m, j+16, g+16, y)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		q = i
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z == -1 {
		goto e
	}
	p = z + n
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != g {
		i = p
		j = A
		goto r
	}
	q = p
f:
	B = q
s:
	if B != 0 {
		c = l1
		goto b
	}
	e = 0
	goto a
p:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R != 1 {
		c = l1
		goto b
	}
	goto q
e:
	B = 0
	goto s
j:
	E = C + D
	goto k
t:
	if h != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	m.StepsLeft = b - 1
	aj = Fn4464(m, l0, d, f)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	al = Fn4464(m, l0, d+1, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
	e = 0
	goto a
d:
	goto t
c:
	h = 0
	goto d
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aa) <= uint32(d) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = ab + d<<4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if ac != 0 {
		h = F
		goto d
	}
	goto c
n:
	af = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if af == 0 {
		h = k
		goto d
	}
	goto o
u:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 10 {
		goto v
	}
	K = -1
	if J == K {
		e = K
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ag - 1
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	e = ah
	goto a
v:
	e = J
	goto a
h:
	m.StepsLeft = b
	return 0
}
func Fn1294(m *base.Module, l0 int32, l1 int32) {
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
	Fn4634(m, l0, n)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	K = *(*int32)(unsafe.Add(b, uint32(y)+12))
	o = y
	z = n
	A = K
g:
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = z
	B = o + A
	L = 14953
	*(*uint16)(unsafe.Add(b, uint32(B)+16)) = uint16(L)
	C = B + 18
	if f != 0 {
		goto h
	}
i:
	N = 59
	*(*uint8)(unsafe.Add(b, uint32(C+f))) = uint8(N)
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
func Fn1356(m *base.Module, l0 int32, l1 int32) int32 {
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
		base.MemoryCopy(m, B+o, int32(9199632), V)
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
					az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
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
func Fn1378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, j, l, x, y, k, c, z, h, A, B, n, C, D, f, s int32
	var E, t, d, F, i, o, G, H, g, u, I, v, e, p, w, q int32
	var J int32
	r = 9205040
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
	Fn4610(m, p)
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
	l = Fn4428(m, 11246732, l0)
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
	d = Fn4588(m)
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
	o = Fn4428(m, 11246732, d)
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
	c = Fn4587(m)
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
	A = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = B
	if c == h {
		f = h
		goto e
	}
	m.StepsLeft = b - 1
	n = Fn4428(m, 11246732, c)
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
	Fn6156(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return q
}
func Fn1393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, U, c, H, V, W, h, d, n, f, X, e, Y, Z, aa, ab int32
	var I, g, o, J, p, q, r, i, K, s, t, L, j, u, N, v int32
	var w, x, k, O, y, z, P, A, B, ac, ad, Q, R, ae, af, C int32
	var D, E, S, T, F, ag, G int32
	l = 0
	U = m.G0
	c = U - 16
	m.G0 = c
	if l1 != 0 {
		goto h
	}
i:
	H = 0
	m.StepsLeft = a - 1
	V = Fn2397(m, l0, H, H)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		G = l
		goto b
	}
	h = l
	d = l
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 0
	m.StepsLeft = a - 1
	f = Fn2394(m, l0, n, n, n)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	e = Fn4619(m, f)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 12
	m.StepsLeft = a - 1
	Z = Fn6115(m, f, 8513037, c)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 2 {
		A = h
		B = d
		goto c
	}
	m.StepsLeft = a - 1
	ab = Fn6144(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	I = Fn6132(m, e, 95, ab+1)
	b = m.M
	a = m.StepsLeft
	if I != 0 {
		goto l
	}
	g = e
m:
	o = int32(*(*uint8)(unsafe.Add(b, _consts[69])))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(o == 0)|base.B2i32(o != J) != 0 {
		s = o
		t = J
		goto d
	}
	p = 8469325
	q = g + 1
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if i == 0 {
		s = i
		t = r
		goto d
	}
	K = 1
	if i == r {
		p = p + K
		q = q + K
		goto n
	}
	s = i
	t = r
d:
	if s-t == 0 {
		goto o
	}
	j = h
p:
	u = int32(*(*uint8)(unsafe.Add(b, _consts[70])))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(u == 0)|base.B2i32(u != N) != 0 {
		y = u
		z = N
		goto e
	}
	v = 8406717
	w = g + 1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if k == 0 {
		y = k
		z = x
		goto e
	}
	O = 1
	if k == x {
		v = v + O
		w = w + O
		goto q
	}
	y = k
	z = x
e:
	if y-z != 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j != 0 {
		Q = j
		R = P
		goto f
	}
	A = 0
	B = P
c:
	m.StepsLeft = a - 1
	Fn4610(m, f)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	h = A
	d = B
	goto j
h:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	goto i
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return G
a:
	m.StepsLeft = a
	return 0
g:
	E = 0
	S = base.B2i32(C == E) | base.B2i32(D == E)
	if S != 0 {
		goto s
	}
	T = 16
t:
	if base.B2i32(l1 == 0)|S != 0 {
		G = T
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn4618(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(b, uint32(F))) = C
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	G = 16
	goto b
u:
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, f)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = Q
	D = R
	goto g
k:
	C = h
	D = d
	goto g
f:
	goto u
l:
	g = I + 1
	goto m
o:
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d != 0 {
		Q = L
		R = d
		goto f
	}
	j = L
	goto p
r:
	A = j
	B = d
	goto c
s:
	T = E
	goto t
}
func Fn1441(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var J, d, p, K, q, L, r, k, N, s, O, P, Q, c, R, t int32
	var g, S, h, T, i, U, j, V, l, e, u, v, w, x, n, y int32
	var z, A, o, B, C, W, f, D, E, F, G, H, X, I, Y, Z int32
	J = m.G0
	d = J - 16
	m.G0 = d
	p = 1
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if K != p {
		goto f
	}
	k = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if N == 6 {
		goto g
	}
	m.StepsLeft = a - 1
	O = Fn2829(m, k, d+12, 1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	c = Q
i:
	if c == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = c + 16
	if g&3 == 0 {
		e = g
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if S == 0 {
		goto k
	}
	h = c + 17
	if h&3 == 0 {
		e = h
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if T == 0 {
		f = h
		goto c
	}
	i = c + 18
	if i&3 == 0 {
		e = i
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if U == 0 {
		f = i
		goto c
	}
	j = c + 19
	if j&3 == 0 {
		e = j
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if V == 0 {
		f = j
		goto c
	}
	l = c + 20
	if l&3 != 0 {
		f = l
		goto c
	}
	e = l
b:
	u = e - 5
	v = e - 4
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 4
	x = u + w
	n = v + w
	y = *(*int32)(unsafe.Add(b, uint32(n)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = n
		goto l
	}
	A = x
	o = n
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 1
	C = A + B
	W = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if W != 0 {
		A = C
		o = o + B
		goto m
	}
	f = C
c:
	D = f - g
n:
	if t == D {
		I = t
		goto e
	}
h:
	E = 16
	F = 9
	G = k
	H = 1
o:
	m.StepsLeft = a - 1
	Fn2807(m, F, H, 0, E, G)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	m.G0 = d + 16
	m.StepsLeft = a
	return
e:
	if I == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(b, _consts[71])) = 52
	*(*int32)(unsafe.Add(b, uint32(d))) = c + 16
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8564180, d)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
f:
	q = 1
	m.StepsLeft = a - 1
	Fn2806(m, q, q)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		r = 0
		E = r
		F = p
		G = 0
		H = r
		goto o
	}
a:
	m.StepsLeft = a
	return
g:
	s = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = s
	c = s
	goto i
j:
	R = *(*int32)(unsafe.Add(b, 12))
	I = R
	goto e
k:
	D = 0
	goto n
p:
	m.StepsLeft = a - 1
	Fn2813(m, 1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, bJ, n, bK, aG, A, ae, B, bL, aH, C, af, D, bM, ag, E int32
	var ah, F, bN, aI, aJ, f, g, u, aK, bO, G, ai, bP, aL, aM, aN int32
	var aO, aj, aP, ak, o, p, H, aQ, bQ, aR, aS, aT, v, bR, bS, bT int32
	var w, d, I, bU, J, al, K, bV, L, am, N, bW, aU, O, an, P int32
	var bX, aV, h, i, x, bY, Q, ao, bZ, aW, aX, aY, aZ, ap, a0, aq int32
	var q, r, R, a1, b0, a2, a3, y, b1, b2, b3, ar, S, as, a4, a5 int32
	var a6, b4, a7, a8, a9, ba, bb, at, bc, bd, be, bf, b5, bg, au, bh int32
	var b6, b7, e, T, b8, bi, U, av, V, b9, bj, W, aw, X, ca, ax int32
	var Y, ay, Z, cb, bk, bl, j, k, z, cc, aa, az, cd, bm, bn, bo int32
	var bp, aA, bq, aB, s, t, ab, br, ce, bs, bt, ac, aC, ad, aD, bu int32
	var bv, bw, cf, bx, by, bz, bA, bB, aE, bC, bD, bE, bF, cg, bG, aF int32
	var bH, ch, ci, cj, ck, l, bI int32
	c = 0
	bJ = m.G0
	n = bJ - 32
	m.G0 = n
	if base.B2i32(l0&3 == c)|base.B2i32(l1 == c) == c {
		goto p
	}
	f = l0
	g = l1
	u = base.B2i32(l1 != c)
e:
	if u == 0 {
		goto i
	}
	aK = 0
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(aK == bO)|base.B2i32(uint32(g) < 4) == aK {
		goto q
	}
	aP = f
	ak = g
r:
	if ak == 0 {
		goto i
	}
	o = aP
	p = ak
b:
	H = o
	aQ = p
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bQ = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if 0 == bQ {
		goto t
	}
	aR = 1
	aS = aQ - aR
	if aS != 0 {
		H = H + aR
		aQ = aS
		goto s
	}
i:
	aT = 0
u:
	if aT != 0 {
		goto v
	}
	if uint32(l1) < 2 {
		goto j
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bT != 91 {
		goto j
	}
	w = l0 + 1
	d = l1 - 2
	I = 0
	if base.B2i32(w&3 == I)|base.B2i32(d == I) == I {
		goto w
	}
	h = w
	i = d
	x = base.B2i32(d != I)
f:
	if x == 0 {
		goto k
	}
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(93 == bY)|base.B2i32(uint32(i) < 4) == 0 {
		goto x
	}
	a0 = h
	aq = i
y:
	if aq == 0 {
		goto k
	}
	q = a0
	r = aq
c:
	R = q
	a1 = r
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if 93 == b0 {
		goto A
	}
	a2 = 1
	a3 = a1 - a2
	if a3 != 0 {
		R = R + a2
		a1 = a3
		goto z
	}
k:
	y = 0
B:
	if y != 0 {
		goto C
	}
D:
	if l3 == 0 {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n))) = l0
	m.StepsLeft = a - 1
	b2 = Fn4528(m, 0, 8565423, n)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = b2
	l = c
a:
	m.G0 = n + 32
	m.StepsLeft = a
	return l
p:
	bK = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if bK == 0 {
		goto E
	}
	aG = 1
	A = l1 - aG
	ae = 0
	B = l0 + aG
	if base.B2i32(B&3 == ae)|base.B2i32(A == ae) != 0 {
		f = B
		g = A
		u = base.B2i32(A != ae)
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if bL == 0 {
		o = B
		p = A
		goto b
	}
	aH = 2
	C = l1 - aH
	af = 0
	D = l0 + aH
	if base.B2i32(D&3 == af)|base.B2i32(C == af) != 0 {
		f = D
		g = C
		u = base.B2i32(C != af)
		goto e
	}
	bM = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bM == 0 {
		o = D
		p = C
		goto b
	}
	ag = 3
	E = l1 - ag
	ah = 0
	F = l0 + ag
	if base.B2i32(F&ag == ah)|base.B2i32(E == ah) != 0 {
		f = F
		g = E
		u = base.B2i32(E != ah)
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bN == 0 {
		o = F
		p = E
		goto b
	}
	aI = 4
	aJ = l1 - aI
	f = l0 + aI
	g = aJ
	u = base.B2i32(aJ != 0)
	goto e
E:
	o = l0
	p = l1
	goto b
q:
	G = f
	ai = g
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = *(*int32)(unsafe.Add(b, uint32(G)))
	aL = bP ^ 0
	aM = -2139062144
	if (16843008-aL|aL)&aM != aM {
		o = G
		p = ai
		goto b
	}
	aN = 4
	aO = G + aN
	aj = ai - aN
	if 3 < uint32(aj) {
		G = aO
		ai = aj
		goto F
	}
	aP = aO
	ak = aj
	goto r
t:
	aT = H
	goto u
v:
	m.StepsLeft = a - 1
	v = Fn4592(m)
	b = m.M
	a = m.StepsLeft
	bR = m.ExcPending
	if bR == 0 {
		*(*int64)(unsafe.Add(b, uint32(v)+8)) = 171798691840
		*(*int64)(unsafe.Add(b, uint32(v))) = 94489280513
		base.MemoryCopy(m, v+16, int32(8422077), int32(40))
		*(*int32)(unsafe.Add(b, uint32(l4))) = v
		bS = 0
		*(*uint8)(unsafe.Add(b, uint32(v)+56)) = uint8(bS)
		l = c
		goto a
	}
g:
	m.StepsLeft = a
	return 0
j:
	if l1 == 0 {
		goto l
	}
	e = l1 - 1
	T = 0
	if base.B2i32(l0&3 == T)|base.B2i32(e == T) == T {
		goto G
	}
	j = l0
	k = e
	z = base.B2i32(e != T)
h:
	if z == 0 {
		goto m
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(58 == cc)|base.B2i32(uint32(k) < 4) == 0 {
		goto H
	}
	bq = j
	aB = k
I:
	if aB == 0 {
		goto m
	}
	s = bq
	t = aB
d:
	ab = s
	br = t
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if 58 == ce {
		goto K
	}
	bs = 1
	bt = br - bs
	if bt != 0 {
		ab = ab + bs
		br = bt
		goto J
	}
m:
	ac = 0
L:
	if ac == 0 {
		goto l
	}
	aC = ac + 1
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = aC + 1
	aD = int32(*(*int8)(unsafe.Add(b, uint32(aC))))
	bu = aD & 255
	if base.B2i32(bu == 32)|base.B2i32(4294967290 < uint32(aD-14)) != 0 {
		aC = ad
		goto M
	}
	bv = 1
	switch bu - 43 {
	case 0:
		bw = bv
		goto n
	default:
	case 2:
		goto N
	}
	bx = ad - 1
	by = aD
	bz = bv
O:
	bA = 0
	bB = by - 48
	if uint32(bB) <= 9 {
		goto P
	}
	aF = bA
Q:
	if bz != 0 {
		goto R
	}
	bH = aF
S:
	*(*int32)(unsafe.Add(b, uint32(l2))) = bH
	m.StepsLeft = a - 1
	ch = Fn4620(m, l0, ac-l0)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto g
	}
	l = ch
	goto a
T:
	ar = y + 2
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = ar + 1
	as = int32(*(*int8)(unsafe.Add(b, uint32(ar))))
	a4 = as & 255
	if base.B2i32(a4 == 32)|base.B2i32(4294967290 < uint32(as-14)) != 0 {
		ar = S
		goto U
	}
	a5 = 1
	switch a4 - 43 {
	case 0:
		a6 = a5
		goto o
	default:
	case 2:
		goto V
	}
	a7 = S - 1
	a8 = as
	a9 = a5
W:
	ba = 0
	bb = a8 - 48
	if uint32(bb) <= 9 {
		goto X
	}
	au = ba
Y:
	if a9 != 0 {
		goto Z
	}
	bh = au
aa:
	*(*int32)(unsafe.Add(b, uint32(l2))) = bh
	m.StepsLeft = a - 1
	b6 = Fn4620(m, w, y+(l0^-1))
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto g
	}
	l = b6
	goto a
w:
	bU = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bU == 93 {
		goto ab
	}
	J = d - 1
	al = 0
	K = l0 + 2
	if base.B2i32(K&3 == al)|base.B2i32(J == al) != 0 {
		h = K
		i = J
		x = base.B2i32(J != al)
		goto f
	}
	bV = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bV == 93 {
		q = K
		r = J
		goto c
	}
	L = d - 2
	am = 0
	bI = 3
	N = l0 + bI
	if base.B2i32(N&bI == am)|base.B2i32(L == am) != 0 {
		h = N
		i = L
		x = base.B2i32(L != am)
		goto f
	}
	bW = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bW == 93 {
		q = N
		r = L
		goto c
	}
	aU = 3
	O = d - aU
	an = 0
	P = l0 + 4
	if base.B2i32(P&aU == an)|base.B2i32(O == an) != 0 {
		h = P
		i = O
		x = base.B2i32(O != an)
		goto f
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bX == 93 {
		q = P
		r = O
		goto c
	}
	aV = d - 4
	h = l0 + 5
	i = aV
	x = base.B2i32(aV != 0)
	goto f
ab:
	q = w
	r = d
	goto c
x:
	Q = h
	ao = i
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(Q)))
	aW = bZ ^ 1566399837
	aX = -2139062144
	if (16843008-aW|aW)&aX != aX {
		q = Q
		r = ao
		goto c
	}
	aY = 4
	aZ = Q + aY
	ap = ao - aY
	if 3 < uint32(ap) {
		Q = aZ
		ao = ap
		goto ac
	}
	a0 = aZ
	aq = ap
	goto y
A:
	y = R
	goto B
C:
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(y)+1)))
	if b1 == 58 {
		goto T
	}
	goto D
o:
	b4 = int32(*(*int8)(unsafe.Add(b, uint32(S))))
	a7 = S
	a8 = b4
	a9 = a6
	goto W
V:
	a6 = 0
	goto o
X:
	at = a7 + 1
	bc = bb
	bd = ba
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = 10
	bf = bd*be - bc
	b5 = int32(*(*int8)(unsafe.Add(b, uint32(at))))
	bg = b5 - 48
	if uint32(bg) < uint32(be) {
		at = at + 1
		bc = bg
		bd = bf
		goto ad
	}
	au = bf
	goto Y
Z:
	bh = 0 - au
	goto aa
l:
	if l3 == 0 {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n)+16)) = l0
	m.StepsLeft = a - 1
	cj = Fn4528(m, 0, 8565394, n+16)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = cj
	l = c
	goto a
G:
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if b8 == 58 {
		goto ae
	}
	bi = 1
	U = e - bi
	av = 0
	V = l0 + bi
	if base.B2i32(V&3 == av)|base.B2i32(U == av) != 0 {
		j = V
		k = U
		z = base.B2i32(U != av)
		goto h
	}
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if b9 == 58 {
		s = V
		t = U
		goto d
	}
	bj = 2
	W = e - bj
	aw = 0
	X = l0 + bj
	if base.B2i32(X&3 == aw)|base.B2i32(W == aw) != 0 {
		j = X
		k = W
		z = base.B2i32(W != aw)
		goto h
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if ca == 58 {
		s = X
		t = W
		goto d
	}
	ax = 3
	Y = e - ax
	ay = 0
	Z = l0 + ax
	if base.B2i32(Z&ax == ay)|base.B2i32(Y == ay) != 0 {
		j = Z
		k = Y
		z = base.B2i32(Y != ay)
		goto h
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if cb == 58 {
		s = Z
		t = Y
		goto d
	}
	bk = 4
	bl = e - bk
	j = l0 + bk
	k = bl
	z = base.B2i32(bl != 0)
	goto h
ae:
	s = l0
	t = e
	goto d
H:
	aa = j
	az = k
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cd = *(*int32)(unsafe.Add(b, uint32(aa)))
	bm = cd ^ 976894522
	bn = -2139062144
	if (16843008-bm|bm)&bn != bn {
		s = aa
		t = az
		goto d
	}
	bo = 4
	bp = aa + bo
	aA = az - bo
	if 3 < uint32(aA) {
		aa = bp
		az = aA
		goto af
	}
	bq = bp
	aB = aA
	goto I
K:
	ac = ab
	goto L
n:
	cf = int32(*(*int8)(unsafe.Add(b, uint32(ad))))
	bx = ad
	by = cf
	bz = bw
	goto O
N:
	bw = 0
	goto n
P:
	aE = bx + 1
	bC = bB
	bD = bA
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = 10
	bF = bD*bE - bC
	cg = int32(*(*int8)(unsafe.Add(b, uint32(aE))))
	bG = cg - 48
	if uint32(bG) < uint32(bE) {
		aE = aE + 1
		bC = bG
		bD = bF
		goto ag
	}
	aF = bF
	goto Q
R:
	bH = 0 - aF
	goto S
}
func Fn1481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aB, cx, k, d, e, cy, i, aC, X, aD, cz, aE, C, r, aF, cA int32
	var Y, aG, aH, aI, D, cB, aJ, aK, Z, aL, cC, aM, E, s, aN, cD int32
	var aa, aO, aP, aQ, F, cE, aR, aS, ab, aT, cF, aU, G, t, aV, cG int32
	var ac, aW, aX, aY, H, cH, aZ, a0, ad, a1, cI, a2, I, u, a3, cJ int32
	var ae, a4, a5, a6, cK, a7, cL, a8, h, j, l, af, a9, ba, bb, bc int32
	var ag, bd, be, bf, ah, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, J, K, ai, aj, ak, bv, bw, cM, o, p, v, al int32
	var bx, am, by, bz, bA, bB, bC, bD, f, cN, bE, cO, bF, cP, bG, cQ int32
	var bH, cR, bI, cS, bJ, cT, bK, cU, cV, bL, bM, bN, g, bO, an, bP int32
	var cW, bQ, L, w, bR, cX, ao, bS, bT, bU, N, cY, bV, bW, ap, bX int32
	var cZ, bY, O, x, bZ, c0, aq, b0, b1, b2, P, c1, b3, b4, ar, b5 int32
	var c2, b6, Q, y, b7, c3, as, b8, b9, ca, R, c4, cb, cc, at, cd int32
	var c5, ce, S, z, cf, c6, au, cg, ch, ci, c7, b, n, c8, T, c9 int32
	var U, da, cj, V, db, av, q, ck, cl, cm, cn, aw, co, cp, cq, ax int32
	var cr, cs, dc, A, ct, B, dd, de, cu, df, cv, dg, cw, dh, di, ay int32
	var dj, az, dk, aA, dl, dm, dn, W int32
	_, _, _, _, _, _, _, _ = cA, cD, cG, cJ, cX, c0, c3, c6
	aB = 0
	cx = m.G0
	k = cx - 32
	m.G0 = k
	if l0 == aB {
		W = aB
		goto g
	}
	d = k + 28
	e = 0
	cy = m.G0
	i = cy - 16
	switch e {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 5
	n = -1
b:
	if n == 0 {
		goto o
	}
	m.StepsLeft = c - 1
	az = Fn4613(m, 2, 4, 0)
	a = m.M
	c = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	m.StepsLeft = c - 1
	aA = Fn4586(m)
	a = m.M
	c = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto c
	}
	dm = 1
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(dm)
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = dn
	W = 1
g:
	m.G0 = k + 32
	m.StepsLeft = c
	return W
a:
	n = b
	goto b
n:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a7 == 58 {
		goto p
	}
	a8 = l0
q:
	h = 0
	j = a8
	l = -1
	af = a7
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a9 = 0
	if base.B2i32(af&255 == 58)&base.B2i32(l < a9) == a9 {
		goto s
	}
	ah = 1
	bg = 0
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<(uint(ah)%32)))) = uint16(bg)
	bh = j + ah
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bi == bg {
		goto t
	}
	if h != 7 {
		bL = bh
		bM = h
		bN = bi
		goto k
	}
u:
	n = 0
	goto b
m:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	X = aC - 48
	if 9 < uint32(X) {
		b = e
		goto a
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if 9 < uint32(aD-48) {
		goto v
	}
	if aC == 48 {
		b = e
		goto a
	}
	cz = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	aE = 48
	C = cz - aE
	r = 10
	aF = X*r + aD - aE
	cA = base.B2i32(uint32(C) < uint32(r))
	if uint32(C) < uint32(r) {
		goto w
	}
	Y = aF
x:
	if 255 < uint32(Y) {
		b = e
		goto a
	}
	if uint32(C) < uint32(r) {
		goto y
	}
	aG = 2
z:
	aH = Y
	aI = aG
A:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aH)
	D = l0 + aI
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cB != 46 {
		b = e
		goto a
	}
	aJ = D + 1
	aK = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	Z = aK - 48
	if 9 < uint32(Z) {
		b = e
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	if 9 < uint32(aL-48) {
		goto B
	}
	if aK == 48 {
		b = e
		goto a
	}
	cC = int32(*(*int8)(unsafe.Add(a, uint32(D)+3)))
	aM = 48
	E = cC - aM
	s = 10
	aN = Z*s + aL - aM
	cD = base.B2i32(uint32(E) < uint32(s))
	if uint32(E) < uint32(s) {
		goto C
	}
	aa = aN
D:
	if 255 < uint32(aa) {
		b = e
		goto a
	}
	if uint32(E) < uint32(s) {
		goto E
	}
	aO = 2
F:
	aP = aa
	aQ = aO
G:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aP)
	F = aQ + aJ
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cE != 46 {
		b = e
		goto a
	}
	aR = F + 1
	aS = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	ab = aS - 48
	if 9 < uint32(ab) {
		b = e
		goto a
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	if 9 < uint32(aT-48) {
		goto H
	}
	if aS == 48 {
		b = e
		goto a
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(F)+3)))
	aU = 48
	G = cF - aU
	t = 10
	aV = ab*t + aT - aU
	cG = base.B2i32(uint32(G) < uint32(t))
	if uint32(G) < uint32(t) {
		goto I
	}
	ac = aV
J:
	if 255 < uint32(ac) {
		b = e
		goto a
	}
	if uint32(G) < uint32(t) {
		goto K
	}
	aW = 2
L:
	aX = ac
	aY = aW
M:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aX)
	H = aY + aR
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cH != 46 {
		b = e
		goto a
	}
	aZ = H + 1
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	ad = a0 - 48
	if 9 < uint32(ad) {
		b = e
		goto a
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(H)+2)))
	if uint32(a1-48) <= 9 {
		goto N
	}
	a5 = 1
	a6 = ad
O:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(a6)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a5+aZ))))
	n = base.B2i32(cK == 0)
	goto b
v:
	aH = X
	aI = 1
	goto A
w:
	Y = C + aF*r
	goto x
y:
	aG = 3
	goto z
B:
	aP = Z
	aQ = 1
	goto G
C:
	aa = E + aN*s
	goto D
E:
	aO = 3
	goto F
H:
	aX = ab
	aY = 1
	goto M
I:
	ac = G + aV*t
	goto J
K:
	aW = 3
	goto L
N:
	if a0 == 48 {
		b = e
		goto a
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(H)+3)))
	a2 = 48
	I = cI - a2
	u = 10
	a3 = ad*u + a1 - a2
	cJ = base.B2i32(uint32(I) < uint32(u))
	if uint32(I) < uint32(u) {
		goto P
	}
	ae = a3
Q:
	if 255 < uint32(ae) {
		b = e
		goto a
	}
	if uint32(I) < uint32(u) {
		goto R
	}
	a4 = 2
S:
	a5 = a4
	a6 = ae
	goto O
P:
	ae = I + a3*u
	goto Q
R:
	a4 = 3
	goto S
p:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if cL == 58 {
		a8 = l0 + 1
		goto q
	}
	n = 0
	goto b
T:
	g = 0
	bO = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	an = bO - 48
	if 9 < uint32(an) {
		b = g
		goto a
	}
	bP = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32(bP-48) {
		goto U
	}
	if bO == 48 {
		b = g
		goto a
	}
	cW = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	bQ = 48
	L = cW - bQ
	w = 10
	bR = an*w + bP - bQ
	cX = base.B2i32(uint32(L) < uint32(w))
	if uint32(L) < uint32(w) {
		goto V
	}
	ao = bR
W:
	if 255 < uint32(ao) {
		b = g
		goto a
	}
	if uint32(L) < uint32(w) {
		goto X
	}
	bS = 2
Y:
	bT = ao
	bU = bS
Z:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bT)
	N = p + bU
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cY != 46 {
		b = g
		goto a
	}
	bV = N + 1
	bW = int32(*(*int8)(unsafe.Add(a, uint32(bV))))
	ap = bW - 48
	if 9 < uint32(ap) {
		b = g
		goto a
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(N)+2)))
	if 9 < uint32(bX-48) {
		goto aa
	}
	if bW == 48 {
		b = g
		goto a
	}
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(N)+3)))
	bY = 48
	O = cZ - bY
	x = 10
	bZ = ap*x + bX - bY
	c0 = base.B2i32(uint32(O) < uint32(x))
	if uint32(O) < uint32(x) {
		goto ab
	}
	aq = bZ
ac:
	if 255 < uint32(aq) {
		b = g
		goto a
	}
	if uint32(O) < uint32(x) {
		goto ad
	}
	b0 = 2
ae:
	b1 = aq
	b2 = b0
af:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(b1)
	P = b2 + bV
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if c1 != 46 {
		b = g
		goto a
	}
	b3 = P + 1
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	ar = b4 - 48
	if 9 < uint32(ar) {
		b = g
		goto a
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(P)+2)))
	if 9 < uint32(b5-48) {
		goto ag
	}
	if b4 == 48 {
		b = g
		goto a
	}
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(P)+3)))
	b6 = 48
	Q = c2 - b6
	y = 10
	b7 = ar*y + b5 - b6
	c3 = base.B2i32(uint32(Q) < uint32(y))
	if uint32(Q) < uint32(y) {
		goto ah
	}
	as = b7
ai:
	if 255 < uint32(as) {
		b = g
		goto a
	}
	if uint32(Q) < uint32(y) {
		goto aj
	}
	b8 = 2
ak:
	b9 = as
	ca = b8
al:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(b9)
	R = ca + b3
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if c4 != 46 {
		b = g
		goto a
	}
	cb = R + 1
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	at = cc - 48
	if 9 < uint32(at) {
		b = g
		goto a
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(R)+2)))
	if uint32(cd-48) <= 9 {
		goto am
	}
	ch = 1
	ci = at
an:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ci)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ch+cb))))
	b = base.B2i32(c7 == 0)
	goto a
k:
	h = h + 1
	j = bL
	l = bM
	af = bN
	goto r
ao:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	bL = ai + 1
	bM = l
	bN = cV
	goto k
h:
	if v < 0 {
		goto i
	}
	bx = 1
	am = i + v<<(uint(bx)%32)
	by = (o-v)<<(uint(bx)%32) + 2
	if by != 0 {
		goto ap
	}
aq:
	if 6 < o {
		goto i
	}
	bz = 1
	bA = 7 - o
	if bA <= bz {
		goto ar
	}
	bB = bA
as:
	bC = bB << 1
	if bC == 0 {
		goto i
	}
	base.MemoryFill(m, am, int32(0), bC)
i:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	f = 8
	cN = bD<<(uint(f)%32) | int32(uint32(bD)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cN)
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	cO = bE<<(uint(f)%32) | int32(uint32(bE)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cO)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	cP = bF<<(uint(f)%32) | int32(uint32(bF)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cP)
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	cQ = bG<<(uint(f)%32) | int32(uint32(bG)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cQ)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	cR = bH<<(uint(f)%32) | int32(uint32(bH)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(cR)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	cS = bI<<(uint(f)%32) | int32(uint32(bI)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(cS)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	cT = bJ<<(uint(f)%32) | int32(uint32(bJ)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cT)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	cU = bK<<(uint(f)%32) | int32(uint32(bK)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(cU)
	if al == 0 {
		goto T
	}
	n = 1
	goto b
d:
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<1))) = uint16(J)
	ai = j + K
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aj == 0 {
		goto at
	}
	ak = 0
	if h == 7 {
		b = ak
		goto a
	}
	if aj == 58 {
		goto ao
	}
	if base.B2i32(l < 0)&base.B2i32(uint32(h) <= 5)|base.B2i32(aj != 46) != 0 {
		b = ak
		goto a
	}
	bv = 1
	bw = h + bv
	cM = 0
	*(*uint16)(unsafe.Add(a, uint32(i|bw&7<<(uint(bv)%32)))) = uint16(cM)
	o = bw
	p = j
	v = l
	al = ak
	goto h
l:
	bk = 4
	bl = bj + ag<<(uint(bk)%32)
	bm = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	bn = bm - 48
	if 10 <= uint32(bn) {
		goto au
	}
	bp = bn
av:
	bq = bl<<(uint(bk)%32) + bp
	br = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	bs = br - 48
	if 10 <= uint32(bs) {
		goto aw
	}
	bu = bs
ax:
	J = bq<<4 + bu
	K = 4
	goto d
ay:
	bj = bf - 87
	goto l
s:
	ba = base.I32_extend8_s(af)
	bb = ba - 48
	if 10 <= uint32(bb) {
		goto az
	}
	ag = bb
aA:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	be = bd - 48
	if uint32(be) < 10 {
		bj = be
		goto l
	}
	bf = bd | 32
	if uint32(bf-97) <= 5 {
		goto ay
	}
	J = ag
	K = 1
	goto d
az:
	bc = ba | 32
	if 5 < uint32(bc-97) {
		goto u
	}
	ag = bc - 87
	goto aA
t:
	o = h
	p = bh
	v = h
	al = ah
	goto h
aB:
	J = bq
	K = 3
	goto d
aC:
	J = bl
	K = 2
	goto d
au:
	bo = bm | 32
	if 5 < uint32(bo-97) {
		goto aC
	}
	bp = bo - 87
	goto av
aw:
	bt = br | 32
	if 5 < uint32(bt-97) {
		goto aB
	}
	bu = bt - 87
	goto ax
at:
	if base.B2i32(h == 7)|base.B2i32(0 <= l) != 0 {
		o = h
		p = j
		v = l
		al = 1
		goto h
	}
	n = 0
	goto b
ap:
	base.MemoryCopy(m, am-o<<1+14, am, by)
	goto aq
ar:
	bB = bz
	goto as
U:
	bT = an
	bU = 1
	goto Z
V:
	ao = L + bR*w
	goto W
X:
	bS = 3
	goto Y
aa:
	b1 = ap
	b2 = 1
	goto af
ab:
	aq = O + bZ*x
	goto ac
ad:
	b0 = 3
	goto ae
ag:
	b9 = ar
	ca = 1
	goto al
ah:
	as = Q + b7*y
	goto ai
aj:
	b8 = 3
	goto ak
am:
	if cc == 48 {
		b = g
		goto a
	}
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(R)+3)))
	ce = 48
	S = c5 - ce
	z = 10
	cf = at*z + cd - ce
	c6 = base.B2i32(uint32(S) < uint32(z))
	if uint32(S) < uint32(z) {
		goto aD
	}
	au = cf
aE:
	if 255 < uint32(au) {
		b = g
		goto a
	}
	if uint32(S) < uint32(z) {
		goto aF
	}
	cg = 2
aG:
	ch = cg
	ci = au
	goto an
aD:
	au = S + cf*z
	goto aE
aF:
	cg = 3
	goto aG
o:
	if l0&3 == 0 {
		q = l0
		goto e
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c8 == 0 {
		goto aH
	}
	T = l0 + 1
	if T&3 == 0 {
		q = T
		goto e
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if c9 == 0 {
		A = T
		goto f
	}
	U = l0 + 2
	if U&3 == 0 {
		q = U
		goto e
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if da == 0 {
		A = U
		goto f
	}
	cj = 3
	V = l0 + cj
	if V&cj == 0 {
		q = V
		goto e
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if db == 0 {
		A = V
		goto f
	}
	av = l0 + 4
	if av&3 != 0 {
		A = av
		goto f
	}
	q = av
e:
	ck = q - 5
	cl = q - 4
aI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cm = 4
	cn = ck + cm
	aw = cl + cm
	co = *(*int32)(unsafe.Add(a, uint32(aw)))
	cp = -2139062144
	if (16843008-co|co)&cp == cp {
		ck = cn
		cl = aw
		goto aI
	}
	cq = cn
	ax = aw
aJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cr = 1
	cs = cq + cr
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if dc != 0 {
		cq = cs
		ax = ax + cr
		goto aJ
	}
	A = cs
f:
	ct = A - l0
aK:
	if 256 <= uint32(ct) {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 52
aM:
	if l2 != 0 {
		goto aN
	}
	ay = 0
	m.StepsLeft = c - 1
	Fn5906(m, ay, 2, 8507241, ay)
	a = m.M
	c = m.StepsLeft
	dj = m.ExcPending
	if dj != 0 {
		goto c
	}
	W = ay
	goto g
aH:
	ct = 0
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[71])) = 1
	goto aM
aN:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B == 0 {
		goto j
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dd&64 != 0 {
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(B)))
	cu = de - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = cu
	if cu != 0 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn4610(m, B)
	a = m.M
	c = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto c
	}
j:
	cv = 0
	dg = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dg
	m.StepsLeft = c - 1
	cw = Fn4528(m, cv, 8512615, k+16)
	a = m.M
	c = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cw
	*(*int32)(unsafe.Add(a, uint32(k))) = cw + 16
	m.StepsLeft = c - 1
	Fn5906(m, 0, 2, 8435481, k)
	a = m.M
	c = m.StepsLeft
	di = m.ExcPending
	if di == 0 {
		W = cv
		goto g
	}
c:
	m.StepsLeft = c
	return 0
}
func Fn1535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	e := m.StepsLeft
	c := m.M
	var i, f, d, g, r, j, k, h, B, l, s, t, C, D, u, E int32
	var n, v, F, o, w, x, G, y, H, z, a, A, b, p, q int32
	i = l1 - l0
	f = 0
	d = l2
d:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	g = f + 2
	if i <= g {
		goto e
	}
	s = l0 + f
	t = int32(*(*uint8)(unsafe.Add(c, uint32(s))))
	if t != 37 {
		goto f
	}
	C = int32(*(*int8)(unsafe.Add(c, uint32(l0+g))))
	D = int32(*(*int8)(unsafe.Add(c, uint32(s+1))))
	u = (D - 48) & 255
	if uint32(u) <= 54 {
		goto g
	}
	n = 0
h:
	v = (C - 48) & 255
	if uint32(v) <= 54 {
		goto i
	}
	o = 0
j:
	w = n<<4 + o
	x = w - 45
	if uint32(x) <= 81 {
		goto k
	}
	y = 0
l:
	if y != 0 {
		goto m
	}
	H = 37
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(H)
	switch n {
	case 0:
		z = 48
		goto n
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
		goto u
	case 8:
		goto v
	case 9:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	default:
	}
	z = 70
n:
	a = z
a:
	*(*uint8)(unsafe.Add(c, uint32(d)+1)) = uint8(a)
	switch o {
	case 0:
		A = 48
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	case 11:
		goto N
	case 12:
		goto O
	case 13:
		goto P
	case 14:
		goto Q
	default:
	}
	A = 70
C:
	b = A
b:
	*(*uint8)(unsafe.Add(c, uint32(d)+2)) = uint8(b)
	p = g
	q = d + 3
c:
	f = p + 1
	d = q
	goto d
R:
	*(*int32)(unsafe.Add(c, uint32(l3))) = h
	m.StepsLeft = e
	return
e:
	if i < f {
		goto S
	}
	r = i
T:
	j = l0 + f
	k = r - f
	h = d
U:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if k == 0 {
		goto R
	}
	B = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	*(*uint8)(unsafe.Add(c, uint32(h))) = uint8(B)
	l = 1
	j = j + l
	k = k - l
	h = h + l
	goto U
S:
	r = f
	goto T
f:
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(t)
	p = f
	q = d + 1
	goto c
g:
	E = int32(*(*uint8)(unsafe.Add(c, uint32(u)+uint32(_consts[72]))))
	n = E
	goto h
i:
	F = int32(*(*uint8)(unsafe.Add(c, uint32(v)+uint32(_consts[72]))))
	o = F
	goto j
k:
	G = *(*int32)(unsafe.Add(c, uint32(x<<2)+uint32(_consts[73])))
	y = G
	goto l
m:
	*(*uint8)(unsafe.Add(c, uint32(d))) = uint8(w)
	p = g
	q = d + 1
	goto c
B:
	a = 69
	goto a
A:
	a = 68
	goto a
z:
	a = 67
	goto a
y:
	a = 66
	goto a
x:
	a = 65
	goto a
w:
	a = 57
	goto a
v:
	a = 56
	goto a
u:
	a = 55
	goto a
t:
	a = 54
	goto a
s:
	a = 53
	goto a
r:
	a = 52
	goto a
q:
	a = 51
	goto a
p:
	a = 50
	goto a
o:
	a = 49
	goto a
Q:
	b = 69
	goto b
P:
	b = 68
	goto b
O:
	b = 67
	goto b
N:
	b = 66
	goto b
M:
	b = 65
	goto b
L:
	b = 57
	goto b
K:
	b = 56
	goto b
J:
	b = 55
	goto b
I:
	b = 54
	goto b
H:
	b = 53
	goto b
G:
	b = 52
	goto b
F:
	b = 51
	goto b
E:
	b = 50
	goto b
D:
	b = 49
	goto b
}
func Fn1542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, E, u, F, d, G, H, e, I, f, J, v, g, K, w, h int32
	var L, i, N, j, O, k, P, Q, l, R, n, S, x, o, T, U int32
	var p, V, W, q, X, r, Y, y, z, A, c, s, Z, B, C, D int32
	t = 0
	if uint32(l2) <= uint32(l1) {
		c = t
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = E - 48
	switch u {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3, 4, 5, 6, 7, 8, 9:
		goto g
	default:
		c = t
	}
a:
	m.StepsLeft = b
	return c
b:
	s = l1 + 2
	if uint32(s) < uint32(l2) {
		goto h
	}
	C = l2
i:
	D = C
j:
	m.StepsLeft = b
	return D
g:
	W = u & 255
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(q) <= 2 {
		goto k
	}
l:
	r = l1 + 1
	if uint32(r) < uint32(l2) {
		goto m
	}
	z = l2
n:
	A = z
o:
	c = A
	goto a
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	j = N - 48
	switch j {
	case 0, 1, 2, 3, 4:
		goto q
	case 5:
		goto r
	case 6, 7, 8, 9:
		goto s
	default:
		c = i
		goto a
	}
c:
	m.StepsLeft = b
	return l2
f:
	w = 2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(h) <= uint32(w) {
		goto t
	}
u:
	i = l1 + 1
	if uint32(i) < uint32(l2) {
		goto p
	}
	goto c
e:
	H = 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(e) <= 2 {
		goto v
	}
w:
	f = l1 + 1
	if uint32(l2) <= uint32(f) {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	v = (J - 48) & 255
	if 9 < uint32(v) {
		c = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(g) <= 2 {
		goto x
	}
y:
	goto b
d:
	F = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(d) <= 2 {
		goto z
	}
A:
	m.StepsLeft = b
	return l1 + 1
z:
	G = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(l0+d)+1)) = uint8(F)
	goto A
v:
	I = e + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(l0+e)+1)) = uint8(H)
	goto w
x:
	K = g + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(l0+g)+1)) = uint8(v)
	goto y
t:
	L = h + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(l0+h)+1)) = uint8(w)
	goto u
s:
	U = j & 255
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(p) <= 2 {
		goto B
	}
C:
	m.StepsLeft = b
	return l1 + 2
r:
	Q = 5
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(l) <= 2 {
		goto D
	}
E:
	n = l1 + 2
	if uint32(l2) <= uint32(n) {
		c = l2
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	x = (S - 48) & 255
	if 5 < uint32(x) {
		c = n
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(o) <= 2 {
		goto F
	}
G:
	m.StepsLeft = b
	return l1 + 3
q:
	O = j & 255
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(k) <= 2 {
		goto H
	}
I:
	goto b
H:
	P = k + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(l0+k)+1)) = uint8(O)
	goto I
D:
	R = l + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(l0+l)+1)) = uint8(Q)
	goto E
F:
	T = o + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(l0+o)+1)) = uint8(x)
	goto G
B:
	V = p + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(l0+p)+1)) = uint8(U)
	goto C
k:
	X = q + 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(l0+q)+1)) = uint8(W)
	goto l
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	y = (Y - 48) & 255
	if !(9 < uint32(y)) {
		m.StepsLeft = b - 1
		Fn1540(m, l0, y)
		a = m.M
		b = m.StepsLeft
		z = l1 + 2
		goto n
	}
	A = r
	goto o
h:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	B = (Z - 48) & 255
	if !(9 < uint32(B)) {
		m.StepsLeft = b - 1
		Fn1540(m, l0, B)
		a = m.M
		b = m.StepsLeft
		C = l1 + 3
		goto i
	}
	D = s
	goto j
}
func Fn1575(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	e := m.M
	var b, a, g, h, i, f, c int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(l1 == b) != 0 {
		c = b
		goto a
	}
	a = l0
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(l1) <= uint32(a) {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	switch g - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		f = a
		goto b
	default:
		c = b
	case 4:
		goto e
	}
a:
	m.StepsLeft = d
	return c
d:
	c = 1
	goto a
b:
	a = f + 1
	goto c
e:
	if l1-a < 3 {
		c = b
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(e, uint32(a)+1)))
	switch h - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		c = b
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(a)+2)))
	switch i - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		f = a + 2
		goto b
	default:
		c = b
		goto a
	}
}
func Fn1633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, e, r, s, f, i, t, g, j, u, v, w, x, h int32
	var k, y, l, n, z, o, A, B, C, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = q
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(d) <= 127 {
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn6186(m, d, -127488, 11012064, 65511, 63744, 10941584, 55204, -16426, 10931440, 8212, -322, 10929536, 945, 161, 13277)
	a = m.M
	b = m.StepsLeft
	if f == 65535 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(x) < uint32(h+2) {
		goto a
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + k
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 190
	n = base.I32_div_u_s(f&65535, l)
	z = n - 127
	*(*uint8)(unsafe.Add(a, uint32(y+h))) = uint8(z)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + k
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = f - n*l + 65
	*(*uint8)(unsafe.Add(a, uint32(o+A))) = uint8(B)
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = C + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	c = p
	goto c
g:
	m.StepsLeft = b
	return 15
d:
	m.StepsLeft = b
	return 0
a:
	goto g
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == r {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(s+e))) = uint8(d)
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(t) < uint32(g+j) {
		goto a
	}
	if g != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v + w
	goto b
h:
	m.StepsLeft = b
	return 1
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, u+j, i, g)
	goto j
}
func Fn1679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn6186(m, n, -127570, 11153936, 65510, 63785, 11112128, 40865, -16416, 11102016, 8207, -334, 11100128, 939, 167, 13261)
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
func Fn1787(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1836(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, y, l, z, n, o, f, p, b, q, A, r, s, B, t int32
	var C, g, D, h, u, E, i, F, j, v, e, w, x int32
	k = *(*int32)(unsafe.Add(a, _consts[74]))
	if k == 0 {
		goto d
	}
	b = k
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(A) <= uint32(q) {
		goto f
	}
	i = q
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 1
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = F + i*j
	if j != 0 {
		goto h
	}
i:
	e = v
j:
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	w = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	x = w
k:
	m.StepsLeft = c
	return x
b:
	m.StepsLeft = c
	return 2
d:
	m.StepsLeft = c - 1
	d = Fn1609(m, 16)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = d
	if d != 0 {
		goto l
	}
	f = 3
m:
	if f != 0 {
		x = f
		goto k
	}
	p = *(*int32)(unsafe.Add(a, _consts[74]))
	if p == 0 {
		goto b
	}
	b = p
	goto e
a:
	m.StepsLeft = c
	return 0
l:
	if d != 0 {
		goto n
	}
	o = 3
o:
	f = o
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = c - 1
	l = Fn1607(m, 240)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto p
	}
	n = 2
q:
	o = n
	goto o
p:
	n = 0
	goto q
f:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 4294967167 < uint32(s) {
		h = r
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	t = s + 128
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	g = Fn1608(m, B, t*C<<2)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g == 0 {
		h = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = g
c:
	u = 0
	if h == u {
		e = u
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = E
	goto g
h:
	base.MemoryFill(m, v, int32(0), j)
	goto i
}
func Fn1867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, e, f, s, t, g, u, v, h, w, x, i, j, k, l int32
	var d, y, n, o, p, z, q, A, B, C, D, E, F int32
	var G int64
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	e = *(*int32)(unsafe.Add(a, _consts[74]))
	if e != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, _consts[76]))
	if f != 0 {
		goto f
	}
g:
	g = 0
	m.StepsLeft = b - 1
	u = Fn1834(m, g, l2, l0, l1, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[75]))
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn1835(m, h)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = w
b:
	i = *(*int32)(unsafe.Add(a, _consts[75]))
	j = l4 | base.B2i32(i != 0)
	if j != 0 {
		goto h
	}
	k = 1
i:
	if k == 0 {
		goto c
	}
	l = c + 16
	m.StepsLeft = b - 1
	d = Fn1866(m, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j == 0 {
		goto j
	}
k:
	if l3 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+16)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto e
f:
	m.StepsLeft = b - 1
	s = Fn1610(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, _consts[76])) = s
		goto g
	}
a:
	m.StepsLeft = b
	return 0
h:
	k = l3
	goto i
j:
	if d != 0 {
		goto m
	}
	n = 8581403
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if d != 0 {
		goto o
	}
	o = 8581403
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	if d != 0 {
		goto q
	}
	p = 8581403
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	z = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	q = Fn2795(m, z, 0, 8426616, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn2908(m, B, q, 8416593, 6, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
m:
	n = 8563933
	goto n
o:
	o = d
	goto p
q:
	p = 8563825
	goto r
l:
	m.StepsLeft = b - 1
	Fn4337(m, l3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = E
	G = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l3))) = G
	goto c
}
func Fn1882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, c, u, v, d, w, x, h, y, z, A, B, i, C, j int32
	var D, E, k, l, F, f, n, G, o, p, q, r, H, I, e, J int32
	var s int32
	g = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u == 4 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8581403
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = m.G0
	f = F - 32
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(n == 0)|base.B2i32(n == 5) != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = base.B2i32(G == 7)
f:
	if o != 0 {
		e = g
		goto c
	}
	if l != 0 {
		goto g
	}
	p = 0
h:
	if p == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	r = Fn1834(m, l0, 0, k, l, 13)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f != 11246956 {
		e = r
		goto c
	}
	m.StepsLeft = b - 1
	Fn1833(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = r
c:
	m.G0 = f + 32
	if e != 0 {
		goto j
	}
	s = 0
k:
	m.G0 = c + 16
	m.StepsLeft = b
	return s
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	d = Fn4355(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x&64 != 0 {
		goto l
	}
	h = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	y = *(*int32)(unsafe.Add(a, _consts[78]))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn1828(m, c+8, y, d+16, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if B == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4610(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
l:
	h = 6
	goto m
e:
	o = 1
	goto f
g:
	p = k
	goto h
i:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+50)) = uint8(q)
	*(*uint16)(unsafe.Add(a, uint32(l0)+48)) = uint16(q)
	e = g
	goto c
j:
	m.StepsLeft = b - 1
	Fn1874(m, l2, 8401461)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = -1
	goto k
}
func Fn1983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, h, r, s, t, u, v, i, d, w, x, j, e, y int32
	var z, A, k, B, C, D, g, l, n, E, o, F, f int32
	p = m.G0
	c = p - 16
	m.G0 = c
	if l2 != 4097 {
		f = -1
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(b, uint32(q)))
	m.StepsLeft = a - 1
	r = Fn2387(m, h)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		f = 0
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn2394(m, h, l1, 4096, c+12)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		f = -1
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	i = 0
	m.StepsLeft = a - 1
	d = Fn1179(m, l1, v, i, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	j = x - 1
	if 4096 <= uint32(j) {
		goto d
	}
	e = j
e:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	if e != 0 {
		goto f
	}
g:
	y = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+e-1))) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if z&64 != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(d)))
	k = A - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(l1)+uint32(_consts[79]))) = uint8(C)
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = D
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 4097
	if g == 0 {
		f = l
		goto a
	}
	n = l1 - 1 + g
	E = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	o = E - 9
	if base.B2i32(23 < uint32(o))|base.B2i32(int32(1)<<(uint(o)%32)&8388627 == 0) != 0 {
		f = l
		goto a
	}
	F = 0
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(F)
	g = g - 1
	goto h
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	m.StepsLeft = a
	return 0
d:
	e = 4096
	goto e
f:
	base.MemoryCopy(m, l1, d+16, e)
	goto g
}
func Fn1992(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, P, c, l, Q, v, R, w, x, S, T, n, U, y, V, W int32
	var X, d, Y, z, h, Z, i, aa, j, ab, k, ac, o, e, A, B int32
	var C, D, p, E, F, G, q, H, I, ad, f, J, r, s, t, u int32
	var ae, K, L, N, O, af, ag int32
	g = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(g)
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(l) {
		goto j
	}
	if l == 0 {
		L = g
		goto d
	}
	v = 1
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch R - 2 {
	case 0:
		goto k
	case 1:
		w = v
		goto e
	default:
	}
	x = l0 + 48
	m.StepsLeft = a - 1
	S = Fn2819(m, x, c+11, 1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto f
	}
	r = 2
	s = v
	t = x
	u = 9
g:
	m.StepsLeft = a - 1
	Fn2807(m, u, s, 0, r, t)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = a
	return
h:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(c)+11)))
	m.StepsLeft = a - 1
	Fn1988(m, af, O, N)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto l
d:
	N = L
	O = 0
	goto h
i:
	N = K
	O = d + 16
	goto h
j:
	m.StepsLeft = a - 1
	Fn2806(m, 0, 2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		r = 0
		s = g
		t = g
		u = 1
		goto g
	}
a:
	m.StepsLeft = a
	return
f:
	if l != 2 {
		goto m
	}
	n = l0 - -64
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if U == 6 {
		goto n
	}
	m.StepsLeft = a - 1
	V = Fn2829(m, n, c+12, 2)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(b, uint32(c)+12))
	d = X
p:
	if d == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	h = d + 16
	if h&3 == 0 {
		e = h
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if Z == 0 {
		goto r
	}
	i = d + 17
	if i&3 == 0 {
		e = i
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aa == 0 {
		f = i
		goto c
	}
	j = d + 18
	if j&3 == 0 {
		e = j
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ab == 0 {
		f = j
		goto c
	}
	k = d + 19
	if k&3 == 0 {
		e = k
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if ac == 0 {
		f = k
		goto c
	}
	o = d + 20
	if o&3 != 0 {
		f = o
		goto c
	}
	e = o
b:
	A = e - 5
	B = e - 4
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 4
	D = A + C
	p = B + C
	E = *(*int32)(unsafe.Add(b, uint32(p)))
	F = -2139062144
	if (16843008-E|E)&F == F {
		A = D
		B = p
		goto s
	}
	G = D
	q = p
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	I = G + H
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ad != 0 {
		G = I
		q = q + H
		goto t
	}
	f = I
c:
	J = f - h
u:
	if z == J {
		K = z
		goto i
	}
o:
	r = 16
	s = 2
	t = n
	u = 9
	goto g
e:
	*(*uint8)(unsafe.Add(b, uint32(c)+11)) = uint8(w)
	goto f
k:
	w = 0
	goto e
m:
	L = 0
	goto d
n:
	y = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = y
	d = y
	goto p
q:
	Y = *(*int32)(unsafe.Add(b, 12))
	K = Y
	goto i
r:
	J = 0
	goto u
}
func Fn2044(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, p, D, q, E, r, F, s, t, u, v, G, c, w, H, x int32
	var I, i, j, k, e, J, y, z, K, A, f, l, n, g, L, B int32
	var N, O, C, o, h int32
	d = 0
	p = 1
	D = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if D != p {
		goto c
	}
	r = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if F == 7 {
		goto d
	}
	s = 9
	t = r
	u = 6
	v = 1
e:
	m.StepsLeft = a - 1
	Fn2807(m, s, v, 0, u, t)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	m.StepsLeft = a
	return
d:
	c = *(*int32)(unsafe.Add(b, uint32(r)))
	w = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if w == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if H&4 != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+20))
	A = *(*int32)(unsafe.Add(b, uint32(c)+16))
	f = A + 20
	l = A
	n = K * 24
	g = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l)+8)))
	if L != 0 {
		goto i
	}
	C = g
j:
	o = 24
	f = f + o
	l = l + o
	n = n - o
	g = C
	goto h
c:
	q = 1
	m.StepsLeft = a - 1
	Fn2806(m, q, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		s = p
		t = d
		u = d
		v = 0
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = h
	m.StepsLeft = a
	return
a:
	h = 3
	goto b
k:
	h = 2
	goto b
g:
	x = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if w == x {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+16))
	i = x << 4
	j = 0
	k = I
	e = d
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(k)+8)))
	if J != 0 {
		goto m
	}
	y = e
n:
	z = 16
	i = i - z
	j = j + 1
	k = k + z
	e = y
	goto l
m:
	if j != e {
		goto k
	}
	y = e + 1
	goto n
i:
	B = 2
	N = *(*int32)(unsafe.Add(b, uint32(f)))
	if N != 0 {
		h = B
		goto b
	}
	O = *(*int32)(unsafe.Add(b, uint32(f-4)))
	if O != g {
		h = B
		goto b
	}
	C = g + 1
	goto j
}
func Fn2082(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, k, l, z, d, n, A, f, B, o, p, C, g, q, D int32
	var r, E, F, e, s, G, t, u, H, v, i, I, J, K, L, w int32
	var h, N, x, j int32
	y = m.G0
	c = y - 32
	m.G0 = c
	if l0 != 0 {
		goto f
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l1<<3)+uint32(_consts[81]))) = uint8(x)
	j = x
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k == 10 {
		goto g
	}
	d = l0
	n = k
h:
	switch n - 4 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t == 10 {
		goto k
	}
	v = d
	i = t
l:
	switch i {
	case 0:
		w = 8464064
		goto e
	default:
	case 2:
		goto m
	case 3:
		goto n
	case 8:
		goto o
	}
	m.StepsLeft = b - 1
	L = Fn2802(m, i)
	a = m.M
	b = m.StepsLeft
	h = L
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4555(m, 8403937, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	j = -1
	goto d
a:
	s = l1 << 3
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80]))) = e
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[81]))) = uint8(G)
	j = 0
	goto d
i:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	e = F
	goto a
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	f = Fn131(m, A, c+28)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if o == 0 {
		e = f
		goto a
	}
	p = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o + p
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8435481, c+p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q&64 != 0 {
		e = f
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	r = D - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		e = f
		goto a
	}
	if q&128 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = f
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	d = l + 8
	n = z
	goto h
b:
	m.StepsLeft = b
	return 0
p:
	m.StepsLeft = b - 1
	Fn6156(m, g)
	a = m.M
	b = m.StepsLeft
	e = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	v = u + 8
	i = H
	goto l
e:
	h = w
	goto c
n:
	w = 8477836
	goto e
m:
	h = 8481809
	goto c
o:
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	h = K + 16
	goto c
}
func Fn2118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = *(*int32)(unsafe.Add(b, _consts[82]))
	w = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	n = Fn4137(m, l, 8462775, v, w)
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
	y = Fn421(m, n, 536870915, g+12, 1)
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
func Fn2138(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, v, c, w, l, x, n, y, z, e, A, B, C, D, o, p int32
	var q, r, E, F, f, g, s, G, H, I, t, J, K, u, h, i int32
	var j, k, L int32
	d = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 2 {
		goto e
	}
	n = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 9 {
		goto f
	}
g:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[58]))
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
b:
	m.StepsLeft = b - 1
	Fn2807(m, i, j, 0, k, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	l = 2
	m.StepsLeft = b - 1
	Fn2806(m, l, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		h = d
		i = 1
		j = d
		k = d
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch F - 2 {
	case 0:
		goto m
	case 1:
		f = 1
		goto d
	default:
	}
	g = 2
	s = l0 - -64
	m.StepsLeft = b - 1
	G = Fn2819(m, s, c+15, g)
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
n:
	m.StepsLeft = b - 1
	J = Fn2388(m, E, 1, t&255, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto o
	}
	u = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto l
f:
	z = *(*int32)(unsafe.Add(a, _consts[82]))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == A {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[83]))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == C {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
h:
	q = o
	goto i
j:
	r = 0
	goto k
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(f)
	t = f
	goto n
m:
	f = 0
	goto d
o:
	u = 2
	goto p
}
func Fn2141(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, k, y, l, n, z, A, d, B, C, D, E, o, p int32
	var q, r, e, F, G, s, t, H, I, f, g, h, i, J, K, j int32
	var L, u, N, v int32
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto f
	}
	n = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 9 {
		goto g
	}
h:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[58]))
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
	f = o
	g = q
	h = n
	i = r
b:
	m.StepsLeft = b - 1
	Fn2807(m, g, f, 0, i, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	if j <= 0 {
		goto m
	}
	m.StepsLeft = b - 1
	u = Fn2388(m, F, 5, j, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if u <= 0 {
		goto n
	}
	v = u
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto c
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = K
	goto d
f:
	k = 2
	m.StepsLeft = b - 1
	Fn2806(m, k, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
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
e:
	e = l0 - -64
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto q
	}
	t = 2
	m.StepsLeft = b - 1
	H = Fn2822(m, e, c+12, t)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto p
	}
	f = t
	g = 9
	h = e
	i = 0
	goto b
g:
	A = *(*int32)(unsafe.Add(a, _consts[82]))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == B {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[83]))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == D {
		goto e
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	q = o
	goto j
k:
	r = 0
	goto l
q:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	j = s
	goto d
m:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
n:
	v = -1
	goto o
}
func Fn2147(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, h, D, i, E, j, k, F, G, e, H, I, J, K, l int32
	var n, o, p, q, r, s, L, t, f, u, N, O, v, w, P, Q int32
	var x, R, S, T, U, c, y, z, V, W, g, A, B int32
	_ = R
	C = m.G0
	d = C - 16
	m.G0 = d
	h = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != h {
		goto f
	}
	k = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 9 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, _consts[58]))
	if l != 0 {
		goto i
	}
	n = 9
j:
	if l != 0 {
		goto k
	}
	o = 14
l:
	p = o
	q = k
	r = n
	s = 1
m:
	m.StepsLeft = b - 1
	Fn2807(m, r, s, 0, p, q)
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
	t = 536870915
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	u = 0
	m.StepsLeft = b - 1
	N = Fn421(m, f, t, u, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		x = t
		goto e
	}
	v = 536870913
	w = 0
	m.StepsLeft = b - 1
	P = Fn421(m, f, v, w, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		x = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	i = 1
	m.StepsLeft = b - 1
	Fn2806(m, i, i)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		j = 0
		p = j
		q = 0
		r = h
		s = j
		goto m
	}
a:
	m.StepsLeft = b
	return
g:
	G = *(*int32)(unsafe.Add(a, _consts[82]))
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G == H {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[83]))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I == J {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
i:
	n = 1
	goto j
k:
	o = 0
	goto l
e:
	m.StepsLeft = b - 1
	R = Fn421(m, f, x, d+12, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = m.G0
	c = U - 32
	m.G0 = c
	m.StepsLeft = b - 1
	y = Fn5984(m, T, c+8)
	a = m.M
	b = m.StepsLeft
	if y != 0 {
		g = y
		goto b
	}
	z = 59
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if V != 2 {
		g = z
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if W&36 != 0 {
		g = z
		goto b
	}
	A = 1
n:
	m.G0 = c + 32
	if A != 0 {
		goto o
	}
	B = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto c
b:
	*(*int32)(unsafe.Add(a, _consts[71])) = g
	A = 0
	goto n
o:
	B = 3
	goto p
}
func Fn2159(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, N, c, q, O, r, P, k, Q, s, R, S, t, u, v, w int32
	var T, x, y, z, A, U, V, W, h, X, i, Y, B, j, Z, l int32
	var d, C, D, E, F, n, G, H, I, o, J, K, aa, f, e, g int32
	var ab, L, ac int32
	p = 0
	N = m.G0
	c = N - 48
	m.G0 = c
	q = 1
	O = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if O != q {
		goto f
	}
	k = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if Q == 6 {
		goto g
	}
	s = 1
	m.StepsLeft = a - 1
	R = Fn2829(m, k, c, s)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		x = c
		goto e
	}
	t = k
	u = 9
	v = s
	w = 4
h:
	m.StepsLeft = a - 1
	Fn2807(m, u, v, 0, w, t)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	m.G0 = c + 48
	m.StepsLeft = a
	return
e:
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	z = *(*int32)(unsafe.Add(b, uint32(y)+12))
	if z != 4 {
		goto i
	}
	A = 1
j:
	m.StepsLeft = a - 1
	U = Fn6025(m, A, y+16, c, 40)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto k
	}
	if c&3 == 0 {
		d = c
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if W == 0 {
		goto l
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
	B = 3
	j = c + B
	if j&B == 0 {
		d = j
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Z == 0 {
		f = j
		goto c
	}
	l = c + 4
	if l&3 != 0 {
		f = l
		goto c
	}
	d = l
b:
	C = d - 5
	D = d - 4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 4
	F = C + E
	n = D + E
	G = *(*int32)(unsafe.Add(b, uint32(n)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = n
		goto m
	}
	I = F
	o = n
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = 1
	K = I + J
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aa != 0 {
		I = K
		o = o + J
		goto n
	}
	f = K
c:
	e = f - c
o:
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
	L = g + 16
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	ac = 0
	*(*uint8)(unsafe.Add(b, uint32(e+L))) = uint8(ac)
	goto d
f:
	r = 1
	m.StepsLeft = a - 1
	Fn2806(m, r, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		t = p
		u = q
		v = p
		w = 0
		goto h
	}
a:
	m.StepsLeft = a
	return
g:
	x = k
	goto e
i:
	if z == 16 {
		A = 2
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto d
l:
	e = 0
	goto o
p:
	base.MemoryCopy(m, L, c, e)
	goto q
}
func Fn2160(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var as, ct, c, at, cu, au, cv, S, cw, av, aw, cx, cy, ax, ay, az int32
	var aA, cz, aB, aC, aD, j, aE, aF, cA, T, aG, aH, cB, aI, aJ, f int32
	var cC, i, aK, U, aL, cD, aM, B, r, aN, cE, V, aO, aP, aQ, C int32
	var cF, aR, aS, W, aT, cG, aU, D, s, aV, cH, X, aW, aX, aY, E int32
	var cI, aZ, a0, Y, a1, cJ, a2, F, t, a3, cK, Z, a4, a5, a6, G int32
	var cL, a7, a8, aa, a9, cM, ba, H, u, bb, cN, ab, bc, bd, be, cO int32
	var bf, cP, bg, h, k, l, ac, bh, bi, bj, bk, ad, bl, bm, bn, ae int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, I int32
	var J, af, ag, ah, bD, bE, cQ, o, p, v, ai, bF, aj, bG, bH, bI int32
	var bJ, bK, bL, e, cR, bM, cS, bN, cT, bO, cU, bP, cV, bQ, cW, bR int32
	var cX, bS, cY, cZ, bT, bU, bV, g, bW, ak, bX, c0, bY, K, w, bZ int32
	var c1, al, b0, b1, b2, L, c2, b3, b4, am, b5, c3, b6, N, x, b7 int32
	var c4, an, b8, b9, ca, O, c5, cb, cc, ao, cd, c6, ce, P, y, cf int32
	var c7, ap, cg, ch, ci, Q, c8, cj, ck, aq, cl, c9, cm, R, z, cn int32
	var da, ar, co, cp, cq, db, b, n, q, A, dc, cr, dd int32
	var cs int64
	_, _, _, _, _, _, _, _ = cE, cH, cK, cN, c1, c4, c7, da
	as = 0
	ct = m.G0
	c = ct - 32
	m.G0 = c
	at = 1
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cu != at {
		goto k
	}
	S = l0 + 48
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cw == 6 {
		goto l
	}
	av = 1
	aw = c + 28
	m.StepsLeft = d - 1
	cx = Fn2829(m, S, aw, av)
	a = m.M
	d = m.StepsLeft
	cy = m.ExcPending
	if cy != 0 {
		goto d
	}
	if cx != 0 {
		aB = aw
		goto h
	}
	ax = S
	ay = 9
	az = av
	aA = 4
m:
	m.StepsLeft = d - 1
	Fn2807(m, ay, az, 0, aA, ax)
	a = m.M
	d = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto d
	}
e:
	m.G0 = c + 32
	m.StepsLeft = d
	return
h:
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = cs
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cs
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(aB)))
	j = aD + 16
	aE = 58
	m.StepsLeft = d - 1
	aF = Fn6136(m, j, aE)
	a = m.M
	d = m.StepsLeft
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cA == aE {
		goto n
	}
	T = aC
o:
	if T != 0 {
		goto p
	}
	aG = 46
	m.StepsLeft = d - 1
	aH = Fn6136(m, j, aG)
	a = m.M
	d = m.StepsLeft
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cB == aG {
		goto q
	}
	aI = 0
r:
	if aI == 0 {
		goto s
	}
	aJ = 1
t:
	f = 0
	cC = m.G0
	i = cC - 16
	switch aJ - 1 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 5
	n = -1
b:
	if n <= 0 {
		goto w
	}
	if T != 0 {
		goto x
	}
	q = 4
y:
	m.StepsLeft = d - 1
	A = Fn4609(m, q&16+24)
	a = m.M
	d = m.StepsLeft
	dc = m.ExcPending
	if dc != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	cr = A + 16
	if q != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(q+cr))) = uint8(dd)
	goto e
k:
	au = 1
	m.StepsLeft = d - 1
	Fn2806(m, au, au)
	a = m.M
	d = m.StepsLeft
	cv = m.ExcPending
	if cv == 0 {
		ax = as
		ay = at
		az = as
		aA = 0
		goto m
	}
d:
	m.StepsLeft = d
	return
l:
	aB = S
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
n:
	T = aF
	goto o
p:
	aJ = 2
	goto t
q:
	aI = aH
	goto r
a:
	n = b
	goto b
v:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bf == 58 {
		goto B
	}
	bg = j
C:
	h = 0
	k = bg
	l = -1
	ac = bf
D:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bh = 0
	if base.B2i32(ac&255 == 58)&base.B2i32(l < bh) == bh {
		goto E
	}
	ae = 1
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<(uint(ae)%32)))) = uint16(bo)
	bp = k + ae
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bq == bo {
		goto F
	}
	if h != 7 {
		bT = bp
		bU = h
		bV = bq
		goto i
	}
G:
	n = 0
	goto b
u:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	U = aK - 48
	if 9 < uint32(U) {
		b = f
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if 9 < uint32(aL-48) {
		goto H
	}
	if aK == 48 {
		b = f
		goto a
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	aM = 48
	B = cD - aM
	r = 10
	aN = U*r + aL - aM
	cE = base.B2i32(uint32(B) < uint32(r))
	if uint32(B) < uint32(r) {
		goto I
	}
	V = aN
J:
	if 255 < uint32(V) {
		b = f
		goto a
	}
	if uint32(B) < uint32(r) {
		goto K
	}
	aO = 2
L:
	aP = V
	aQ = aO
M:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aP)
	C = j + aQ
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cF != 46 {
		b = f
		goto a
	}
	aR = C + 1
	aS = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	W = aS - 48
	if 9 < uint32(W) {
		b = f
		goto a
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(C)+2)))
	if 9 < uint32(aT-48) {
		goto N
	}
	if aS == 48 {
		b = f
		goto a
	}
	cG = int32(*(*int8)(unsafe.Add(a, uint32(C)+3)))
	aU = 48
	D = cG - aU
	s = 10
	aV = W*s + aT - aU
	cH = base.B2i32(uint32(D) < uint32(s))
	if uint32(D) < uint32(s) {
		goto O
	}
	X = aV
P:
	if 255 < uint32(X) {
		b = f
		goto a
	}
	if uint32(D) < uint32(s) {
		goto Q
	}
	aW = 2
R:
	aX = X
	aY = aW
S:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aX)
	E = aY + aR
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cI != 46 {
		b = f
		goto a
	}
	aZ = E + 1
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	Y = a0 - 48
	if 9 < uint32(Y) {
		b = f
		goto a
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(E)+2)))
	if 9 < uint32(a1-48) {
		goto T
	}
	if a0 == 48 {
		b = f
		goto a
	}
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(E)+3)))
	a2 = 48
	F = cJ - a2
	t = 10
	a3 = Y*t + a1 - a2
	cK = base.B2i32(uint32(F) < uint32(t))
	if uint32(F) < uint32(t) {
		goto U
	}
	Z = a3
V:
	if 255 < uint32(Z) {
		b = f
		goto a
	}
	if uint32(F) < uint32(t) {
		goto W
	}
	a4 = 2
X:
	a5 = Z
	a6 = a4
Y:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(a5)
	G = a6 + aZ
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cL != 46 {
		b = f
		goto a
	}
	a7 = G + 1
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	aa = a8 - 48
	if 9 < uint32(aa) {
		b = f
		goto a
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(G)+2)))
	if uint32(a9-48) <= 9 {
		goto Z
	}
	bd = 1
	be = aa
aa:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(be)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bd+a7))))
	n = base.B2i32(cO == 0)
	goto b
H:
	aP = U
	aQ = 1
	goto M
I:
	V = B + aN*r
	goto J
K:
	aO = 3
	goto L
N:
	aX = W
	aY = 1
	goto S
O:
	X = D + aV*s
	goto P
Q:
	aW = 3
	goto R
T:
	a5 = Y
	a6 = 1
	goto Y
U:
	Z = F + a3*t
	goto V
W:
	a4 = 3
	goto X
Z:
	if a8 == 48 {
		b = f
		goto a
	}
	cM = int32(*(*int8)(unsafe.Add(a, uint32(G)+3)))
	ba = 48
	H = cM - ba
	u = 10
	bb = aa*u + a9 - ba
	cN = base.B2i32(uint32(H) < uint32(u))
	if uint32(H) < uint32(u) {
		goto ab
	}
	ab = bb
ac:
	if 255 < uint32(ab) {
		b = f
		goto a
	}
	if uint32(H) < uint32(u) {
		goto ad
	}
	bc = 2
ae:
	bd = bc
	be = ab
	goto aa
ab:
	ab = H + bb*u
	goto ac
ad:
	bc = 3
	goto ae
B:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cP == 58 {
		bg = aD + 17
		goto C
	}
	n = 0
	goto b
af:
	g = 0
	bW = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	ak = bW - 48
	if 9 < uint32(ak) {
		b = g
		goto a
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32(bX-48) {
		goto ag
	}
	if bW == 48 {
		b = g
		goto a
	}
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	bY = 48
	K = c0 - bY
	w = 10
	bZ = ak*w + bX - bY
	c1 = base.B2i32(uint32(K) < uint32(w))
	if uint32(K) < uint32(w) {
		goto ah
	}
	al = bZ
ai:
	if 255 < uint32(al) {
		b = g
		goto a
	}
	if uint32(K) < uint32(w) {
		goto aj
	}
	b0 = 2
ak:
	b1 = al
	b2 = b0
al:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(b1)
	L = p + b2
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if c2 != 46 {
		b = g
		goto a
	}
	b3 = L + 1
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	am = b4 - 48
	if 9 < uint32(am) {
		b = g
		goto a
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(L)+2)))
	if 9 < uint32(b5-48) {
		goto am
	}
	if b4 == 48 {
		b = g
		goto a
	}
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(L)+3)))
	b6 = 48
	N = c3 - b6
	x = 10
	b7 = am*x + b5 - b6
	c4 = base.B2i32(uint32(N) < uint32(x))
	if uint32(N) < uint32(x) {
		goto an
	}
	an = b7
ao:
	if 255 < uint32(an) {
		b = g
		goto a
	}
	if uint32(N) < uint32(x) {
		goto ap
	}
	b8 = 2
aq:
	b9 = an
	ca = b8
ar:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(b9)
	O = ca + b3
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if c5 != 46 {
		b = g
		goto a
	}
	cb = O + 1
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	ao = cc - 48
	if 9 < uint32(ao) {
		b = g
		goto a
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(O)+2)))
	if 9 < uint32(cd-48) {
		goto as
	}
	if cc == 48 {
		b = g
		goto a
	}
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(O)+3)))
	ce = 48
	P = c6 - ce
	y = 10
	cf = ao*y + cd - ce
	c7 = base.B2i32(uint32(P) < uint32(y))
	if uint32(P) < uint32(y) {
		goto at
	}
	ap = cf
au:
	if 255 < uint32(ap) {
		b = g
		goto a
	}
	if uint32(P) < uint32(y) {
		goto av
	}
	cg = 2
aw:
	ch = ap
	ci = cg
ax:
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ch)
	Q = ci + cb
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if c8 != 46 {
		b = g
		goto a
	}
	cj = Q + 1
	ck = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	aq = ck - 48
	if 9 < uint32(aq) {
		b = g
		goto a
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(Q)+2)))
	if uint32(cl-48) <= 9 {
		goto ay
	}
	cp = 1
	cq = aq
az:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(cq)
	db = int32(*(*uint8)(unsafe.Add(a, uint32(cp+cj))))
	b = base.B2i32(db == 0)
	goto a
i:
	h = h + 1
	k = bT
	l = bU
	ac = bV
	goto D
aA:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	bT = af + 1
	bU = l
	bV = cZ
	goto i
f:
	if v < 0 {
		goto g
	}
	bF = 1
	aj = i + v<<(uint(bF)%32)
	bG = (o-v)<<(uint(bF)%32) + 2
	if bG != 0 {
		goto aB
	}
aC:
	if 6 < o {
		goto g
	}
	bH = 1
	bI = 7 - o
	if bI <= bH {
		goto aD
	}
	bJ = bI
aE:
	bK = bJ << 1
	if bK == 0 {
		goto g
	}
	base.MemoryFill(m, aj, int32(0), bK)
g:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	e = 8
	cR = bL<<(uint(e)%32) | int32(uint32(bL)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cR)
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	cS = bM<<(uint(e)%32) | int32(uint32(bM)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cS)
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	cT = bN<<(uint(e)%32) | int32(uint32(bN)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cT)
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	cU = bO<<(uint(e)%32) | int32(uint32(bO)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cU)
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	cV = bP<<(uint(e)%32) | int32(uint32(bP)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cV)
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	cW = bQ<<(uint(e)%32) | int32(uint32(bQ)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(cW)
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	cX = bR<<(uint(e)%32) | int32(uint32(bR)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cX)
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	cY = bS<<(uint(e)%32) | int32(uint32(bS)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(cY)
	if ai == 0 {
		goto af
	}
	n = 1
	goto b
c:
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<1))) = uint16(I)
	af = k + J
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ag == 0 {
		goto aF
	}
	ah = 0
	if h == 7 {
		b = ah
		goto a
	}
	if ag == 58 {
		goto aA
	}
	if base.B2i32(l < 0)&base.B2i32(uint32(h) <= 5)|base.B2i32(ag != 46) != 0 {
		b = ah
		goto a
	}
	bD = 1
	bE = h + bD
	cQ = 0
	*(*uint16)(unsafe.Add(a, uint32(i|bE&7<<(uint(bD)%32)))) = uint16(cQ)
	o = bE
	p = k
	v = l
	ai = ah
	goto f
j:
	bs = 4
	bt = br + ad<<(uint(bs)%32)
	bu = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	bv = bu - 48
	if 10 <= uint32(bv) {
		goto aG
	}
	bx = bv
aH:
	by = bt<<(uint(bs)%32) + bx
	bz = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	bA = bz - 48
	if 10 <= uint32(bA) {
		goto aI
	}
	bC = bA
aJ:
	I = by<<4 + bC
	J = 4
	goto c
aK:
	br = bn - 87
	goto j
E:
	bi = base.I32_extend8_s(ac)
	bj = bi - 48
	if 10 <= uint32(bj) {
		goto aL
	}
	ad = bj
aM:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	bm = bl - 48
	if uint32(bm) < 10 {
		br = bm
		goto j
	}
	bn = bl | 32
	if uint32(bn-97) <= 5 {
		goto aK
	}
	I = ad
	J = 1
	goto c
aL:
	bk = bi | 32
	if 5 < uint32(bk-97) {
		goto G
	}
	ad = bk - 87
	goto aM
F:
	o = h
	p = bp
	v = h
	ai = ae
	goto f
aN:
	I = by
	J = 3
	goto c
aO:
	I = bt
	J = 2
	goto c
aG:
	bw = bu | 32
	if 5 < uint32(bw-97) {
		goto aO
	}
	bx = bw - 87
	goto aH
aI:
	bB = bz | 32
	if 5 < uint32(bB-97) {
		goto aN
	}
	bC = bB - 87
	goto aJ
aF:
	if base.B2i32(h == 7)|base.B2i32(0 <= l) != 0 {
		o = h
		p = k
		v = l
		ai = 1
		goto f
	}
	n = 0
	goto b
aB:
	base.MemoryCopy(m, aj-o<<1+14, aj, bG)
	goto aC
aD:
	bJ = bH
	goto aE
ag:
	b1 = ak
	b2 = 1
	goto al
ah:
	al = K + bZ*w
	goto ai
aj:
	b0 = 3
	goto ak
am:
	b9 = am
	ca = 1
	goto ar
an:
	an = N + b7*x
	goto ao
ap:
	b8 = 3
	goto aq
as:
	ch = ao
	ci = 1
	goto ax
at:
	ap = P + cf*y
	goto au
av:
	cg = 3
	goto aw
ay:
	if ck == 48 {
		b = g
		goto a
	}
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(Q)+3)))
	cm = 48
	R = c9 - cm
	z = 10
	cn = aq*z + cl - cm
	da = base.B2i32(uint32(R) < uint32(z))
	if uint32(R) < uint32(z) {
		goto aP
	}
	ar = cn
aQ:
	if 255 < uint32(ar) {
		b = g
		goto a
	}
	if uint32(R) < uint32(z) {
		goto aR
	}
	co = 2
aS:
	cp = co
	cq = ar
	goto az
aP:
	ar = R + cn*z
	goto aQ
aR:
	co = 3
	goto aS
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
x:
	q = 16
	goto y
z:
	base.MemoryCopy(m, cr, c, q)
	goto A
}
func Fn2249(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, k, l, n, o, p, c, h, f, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, g, i, E, F, G int32
	var e int64
	_, _, _, _ = r, v, z, B
	j = m.G0
	d = j - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, _consts[84]))
	if n == 0 {
		goto f
	}
	p = m.G0
	c = p - 48
	m.G0 = c
	h = -1
	f = *(*int32)(unsafe.Add(a, _consts[84]))
	if f == 0 {
		g = h
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if q&32 == 0 {
		g = h
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4
	m.StepsLeft = b - 1
	r = Fn2232(m, f, c+12)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if u == 0 {
		goto d
	}
	v = 11248408
	w = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = w - 1
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	y = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	z = Fn2229(m, x, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn60(m, 11248408, 11248424)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn2233(m, c+12)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
c:
	m.G0 = c + 48
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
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
f:
	m.StepsLeft = b - 1
	Fn5906(m, 8463276, 8, 8469812, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	i = *(*int32)(unsafe.Add(a, _consts[84]))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 16
	m.StepsLeft = b - 1
	Fn5906(m, 8463276, 8, 8561574, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2268(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, at, n, d, au, o, av, p, aw, N, q, ax, w, h, O, P int32
	var Q, R, x, S, T, U, y, V, W, ay, k, z, e, az, r, s int32
	var i, t, A, X, Y, B, Z, aa, ab, ac, aA, ad, c, C, l, f int32
	var ae, aB, aC, aD, aE, aF, aG, aH, aI, g, af, j, aJ, ag, D, aK int32
	var ah, E, aL, ai, F, aM, aj, G, aN, ak, H, aO, al, am, aP, I int32
	var an, aQ, ao, ap, u, aR, J, aS, aT, K, aq, aU, ar, aV, aW, aX int32
	var aY, L, aZ, as, a0 int32
	_ = aA
	v = 0
	at = m.G0
	n = at - 16
	m.G0 = n
	d = *(*int32)(unsafe.Add(a, _consts[86]))
	if d&3 == v {
		h = d
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if au == 0 {
		goto p
	}
	o = d + 1
	if o&3 == 0 {
		h = o
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if av == 0 {
		k = o
		goto c
	}
	p = d + 2
	if p&3 == 0 {
		h = p
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aw == 0 {
		k = p
		goto c
	}
	N = 3
	q = d + N
	if q&N == 0 {
		h = q
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ax == 0 {
		k = q
		goto c
	}
	w = d + 4
	if w&3 != 0 {
		k = w
		goto c
	}
	h = w
b:
	O = h - 5
	P = h - 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 4
	R = O + Q
	x = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = x
		goto q
	}
	U = R
	y = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 1
	W = U + V
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ay != 0 {
		U = W
		y = y + V
		goto r
	}
	k = W
c:
	z = k - d
s:
	m.StepsLeft = b - 1
	e = Fn4620(m, d, z)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = v
	s = v
	i = z
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = r + e
	if uint32(t) < uint32(e+i) {
		goto u
	}
	aA = 11249048
	ad = 0
	c = 5381
	C = ad
	l = ad
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e + C
	ae = i + l
	if 8 <= uint32(ae) {
		goto w
	}
	j = e - l
	switch ae - 1 {
	case 0:
		goto x
	case 1:
		ak = c
		H = j
		goto f
	case 2:
		goto y
	case 3:
		ai = c
		F = j
		goto g
	case 4:
		goto z
	case 5:
		ag = c
		D = j
		goto h
	case 6:
		goto A
	default:
		I = c
	}
B:
	an = *(*int32)(unsafe.Add(a, _consts[87]))
	aQ = *(*int32)(unsafe.Add(a, _consts[88]))
	ao = an + (aQ|I)<<2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == -1 {
		goto D
	}
	u = ap + an
	aR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aR != I|-2147483648 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if J == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if aS != i {
		goto d
	}
	m.StepsLeft = b - 1
	aT = Fn6131(m, J+16, e, i)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		K = u
		goto i
	}
d:
	ao = u + 12
	goto C
p:
	z = 0
	goto s
a:
	m.StepsLeft = b
	return
u:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	X = A - 32
	if 27 < uint32(X) {
		goto j
	}
	Y = 0
	if int32(1)<<(uint(X)%32)&134221825 == Y {
		goto j
	}
	aa = A
	ab = r
	ac = Y
E:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ac)
	r = r + 1
	s = aa
	i = ab
	goto t
j:
	B = base.I32_extend8_s(A)
	if uint32(B-65) < 26 {
		goto F
	}
	Z = B
G:
	aa = s
	ab = i
	ac = Z
	goto E
F:
	Z = B | 32
	goto G
e:
	m.G0 = n + 16
	m.StepsLeft = b
	return
k:
	if s&255 != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, _consts[89])) = e
	if L != 0 {
		goto J
	}
l:
	as = *(*int32)(unsafe.Add(a, _consts[90]))
	if as == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[as].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto e
K:
	if K != 0 {
		goto L
	}
	ar = 0
	*(*int32)(unsafe.Add(a, _consts[91])) = ar
	aV = *(*int32)(unsafe.Add(a, _consts[90]))
	if aV != 0 {
		L = ar
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	aW = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32, int32, int32))(m, 2, 8564250, n)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto e
w:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	g = 33
	af = 8
	c = aB + (aC+(aD+(aE+(aF+(aG+(aH+(aI+c*g)*g)*g)*g)*g)*g)*g)*g
	C = C + af
	l = l - af
	goto v
m:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	I = aP + al*33
	goto B
f:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	al = aO + ak*33
	am = H + 1
	goto m
n:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ak = aN + aj*33
	H = G + 1
	goto f
g:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	aj = aM + ai*33
	G = F + 1
	goto n
o:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ai = aL + ah*33
	F = E + 1
	goto g
h:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	ah = aK + ag*33
	E = D + 1
	goto o
A:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	ag = aJ + c*33
	D = e - l + 1
	goto h
x:
	al = c
	am = j
	goto m
y:
	aj = c
	G = j
	goto n
z:
	ah = c
	E = j
	goto o
i:
	goto K
D:
	K = 0
	goto i
L:
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, _consts[91])) = aq
	aU = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	L = aU
	goto k
H:
	*(*uint8)(unsafe.Add(a, uint32(t-1))) = uint8(s)
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn2270(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, c, l, f, d, g, n, o, p, q, r, h, e, s, t, u int32
	var v, w, x, y, i, z, A, B, j, C, D int32
	var E int64
	_, _ = x, C
	k = m.G0
	c = k - 16416
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(b, _consts[93])))
	if l != 0 {
		goto g
	}
	f = 300
h:
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[94])))
	if d <= 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, _consts[95]))
	if g <= d {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(c))) = g
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8422339, c)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	m.G0 = c + 16416
	m.StepsLeft = a
	return
c:
	o = *(*int32)(unsafe.Add(b, _consts[96]))
	m.StepsLeft = a - 1
	p = Fn447(m, 0, 16384, o)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[97])) = p
	r = *(*int32)(unsafe.Add(b, _consts[98]))
	if r == 0 {
		goto d
	}
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = c + 32
	m.StepsLeft = a - 1
	e = Fn2269(m, h, 16384)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	u = Fn2389(m, t, h, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == e {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	x = Fn2398(m, w, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn5906(m, i, 2, 8508239, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(b, _consts[97]))
	j = 0
	m.StepsLeft = a - 1
	C = Fn2397(m, B, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
g:
	f = 436
	goto h
a:
	m.StepsLeft = a
	return
e:
	if d <= 0 {
		goto f
	}
	E = *(*int64)(unsafe.Add(b, _consts[99]))
	if E <= base.I64_extend_i32_u(d) {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8422229, c+16)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
f:
	if 16384 <= uint32(e) {
		goto i
	}
	goto b
	goto b
}
func Fn2325(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, w, c, k, x, l, y, z, e, A, B, C, D, n, o, p int32
	var q, f, E, F, r, s, G, H, I, t, u, v, J, g, h, i int32
	var j, K int32
	d = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto d
	}
	l = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 9 {
		goto e
	}
f:
	n = 1
	o = *(*int32)(unsafe.Add(a, _consts[58]))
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
	g = l
	h = p
	i = n
	j = q
b:
	m.StepsLeft = b - 1
	Fn2807(m, h, i, 0, j, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
k:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		g = d
		h = 1
		i = d
		j = d
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	f = l0 - -64
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto l
	}
	s = 2
	m.StepsLeft = b - 1
	G = Fn2822(m, f, c+12, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		g = f
		h = 9
		i = s
		j = d
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = I
m:
	u = 2
	if k != u {
		goto n
	}
	v = 0
o:
	m.StepsLeft = b - 1
	Fn2324(m, E, t, u, v, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
e:
	z = *(*int32)(unsafe.Add(a, _consts[82]))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == A {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[83]))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == C {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	t = r
	goto m
n:
	v = l0 + 80
	goto o
}
func Fn2339(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, A, c, o, e, B, p, f, C, g, D, q, r, E, F, s int32
	var h, G, t, u, v, w, i, j, k, l, H, I, J, K, L, x int32
	var N, y, n, O, z, P, Q, R, S int32
	d = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	o = 1
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(e) <= uint32(o) {
		goto e
	}
	p = l0 + 48
	f = 9
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if C != f {
		goto f
	}
	g = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if D == 6 {
		s = g
		goto c
	}
	q = 2
	r = c + 12
	m.StepsLeft = a - 1
	E = Fn2829(m, g, r, q)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		s = r
		goto c
	}
	u = q
	v = f
	w = 4
g:
	i = u
	j = g
	k = v
	l = w
d:
	m.StepsLeft = a - 1
	Fn2807(m, k, i, 0, l, j)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
h:
	I = *(*int32)(unsafe.Add(b, uint32(s)))
	J = *(*int32)(unsafe.Add(b, uint32(p)))
	K = *(*int32)(unsafe.Add(b, _consts[82]))
	L = *(*int32)(unsafe.Add(b, _consts[83]))
	m.StepsLeft = a - 1
	x = Fn4134(m, J, 8488655, K, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	y = 0
	m.StepsLeft = a - 1
	n = Fn2394(m, x, y, y, c+8)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if n == 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
	z = 0
k:
	m.StepsLeft = a - 1
	P = Fn898(m, n, I+16, h, z, l1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4610(m, n)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if P != -3 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6207(m, 8562791)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = a - 1
	Fn2806(m, 2, -1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		i = 0
		j = d
		k = 1
		l = d
		goto d
	}
a:
	m.StepsLeft = a
	return
f:
	i = o
	j = p
	k = f
	l = 14
	goto d
c:
	h = e - 2
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if G&8 == 0 {
		goto h
	}
	if h != 0 {
		goto l
	}
	t = 2
m:
	u = t
	v = 11
	w = d
	goto g
l:
	t = e
	goto m
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
j:
	z = l0 + 80
	goto k
}
func Fn2367(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ad, c, z, ae, A, af, B, s, ag, C, ah, ai, aj, d, ak, k int32
	var al, l, am, n, an, o, ao, t, e, D, E, F, G, u, H, I int32
	var J, v, K, L, ap, h, N, O, P, Q, R, aq, ar, as, at, au int32
	var av, p, aw, q, ax, S, r, ay, w, f, T, U, V, W, x, X int32
	var Y, Z, y, aa, ab, az, i, g, j, aA, ac, aB int32
	ad = m.G0
	c = ad - 4096
	m.G0 = c
	z = 1
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if ae != z {
		goto h
	}
	s = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ag == 6 {
		goto i
	}
	m.StepsLeft = a - 1
	ah = Fn2829(m, s, c, 1)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(b, uint32(c)))
	d = aj
k:
	if d == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(b, uint32(d)+12))
	k = d + 16
	if k&3 == 0 {
		e = k
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if al == 0 {
		goto l
	}
	l = d + 17
	if l&3 == 0 {
		e = l
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if am == 0 {
		h = l
		goto c
	}
	n = d + 18
	if n&3 == 0 {
		e = n
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if an == 0 {
		h = n
		goto c
	}
	o = d + 19
	if o&3 == 0 {
		e = o
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ao == 0 {
		h = o
		goto c
	}
	t = d + 20
	if t&3 != 0 {
		h = t
		goto c
	}
	e = t
b:
	D = e - 5
	E = e - 4
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 4
	G = D + F
	u = E + F
	H = *(*int32)(unsafe.Add(b, uint32(u)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = u
		goto m
	}
	J = G
	v = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 1
	L = J + K
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if ap != 0 {
		J = L
		v = v + K
		goto n
	}
	h = L
c:
	N = h - k
o:
	if ak == N {
		goto g
	}
j:
	O = 16
	P = s
	Q = 9
	R = 1
p:
	m.StepsLeft = a - 1
	Fn2807(m, Q, R, 0, O, P)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	m.G0 = c + 4096
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	ar = Fn185(m, d+16, c)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto f
h:
	A = 1
	m.StepsLeft = a - 1
	Fn2806(m, A, A)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af == 0 {
		B = 0
		O = B
		P = 0
		Q = z
		R = B
		goto p
	}
a:
	m.StepsLeft = a
	return
i:
	C = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	d = C
	goto k
l:
	N = 0
	goto o
q:
	m.StepsLeft = a - 1
	at = Fn2287(m, c)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto r
	}
	if c&3 == 0 {
		f = c
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if av == 0 {
		goto s
	}
	p = c + 1
	if p&3 == 0 {
		f = p
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aw == 0 {
		i = p
		goto e
	}
	q = c + 2
	if q&3 == 0 {
		f = q
		goto d
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if ax == 0 {
		i = q
		goto e
	}
	S = 3
	r = c + S
	if r&S == 0 {
		f = r
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ay == 0 {
		i = r
		goto e
	}
	w = c + 4
	if w&3 != 0 {
		i = w
		goto e
	}
	f = w
d:
	T = f - 5
	U = f - 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = 4
	W = T + V
	x = U + V
	X = *(*int32)(unsafe.Add(b, uint32(x)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = x
		goto t
	}
	Z = W
	y = x
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 1
	ab = Z + aa
	az = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if az != 0 {
		Z = ab
		y = y + aa
		goto u
	}
	i = ab
e:
	g = i - c
v:
	m.StepsLeft = a - 1
	j = Fn4609(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(j))) = 94489280513
	ac = j + 16
	if g != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = j
	aB = 0
	*(*uint8)(unsafe.Add(b, uint32(g+ac))) = uint8(aB)
	goto f
r:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto f
s:
	g = 0
	goto v
w:
	base.MemoryCopy(m, ac, c, g)
	goto x
}
func Fn2375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, S, T, z, U, V, W, X, o, A, Y, Z, l, p, B int32
	var d, q, j, e, C, aa, ab, ac, ad, ae, af, ag, ah, f, D, h int32
	var ai, E, r, aj, F, s, ak, G, t, al, H, u, am, I, v, an int32
	var J, K, ao, w, L, ap, N, O, n, aq, x, ar, as, y, at, k int32
	var P, Q, au, av, aw, ax, ay, i, az, aA, aB, aC, R, aD int32
	var aE, aF, aG int64
	_ = S
	g = m.G0
	c = g + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	m.StepsLeft = b - 1
	S = Fn4525(m, g+-28, l2, l3)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l0 != 0 {
		goto m
	}
	z = 1
n:
	if z != 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, _consts[100]))
	if o == 0 {
		goto p
	}
	l = g + -20
	p = 4
	B = 0
	d = 5381
	q = B
	j = B
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = l + q
	C = p + j
	if 8 <= uint32(C) {
		goto r
	}
	h = l - j
	switch C - 1 {
	case 0:
		goto s
	case 1:
		I = d
		v = h
		goto c
	case 2:
		goto t
	case 3:
		G = d
		t = h
		goto d
	case 4:
		goto u
	case 5:
		E = d
		r = h
		goto e
	case 6:
		goto v
	default:
		w = d
	}
w:
	L = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+12))
	N = L + (ap|w)<<2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto y
	}
	n = O + L
	aq = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aq != w|-2147483648 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ar != p {
		goto b
	}
	m.StepsLeft = b - 1
	as = Fn6131(m, x+16, l, p)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		y = n
		goto f
	}
b:
	N = n + 12
	goto x
a:
	m.StepsLeft = b
	return
g:
	m.G0 = c - -64
	m.StepsLeft = b
	return
m:
	z = l1 & 8
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn4610(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn85(m, R, g+-28)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto g
i:
	k = g + -56
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1420
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	Q = *(*int32)(unsafe.Add(a, _consts[100]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if au&128 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	ax = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	i = ax
A:
	az = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = az
	aE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	m.StepsLeft = b - 1
	aA = Fn4459(m, Q, g+-20, 4, g+-16)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aA)))
	R = aC
	goto h
p:
	m.StepsLeft = b - 1
	A = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = A
	m.StepsLeft = b - 1
	Fn4429(m, A, 8, 1419, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto i
B:
	if y == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	R = at
	goto h
r:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(e+7))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(e+6))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(e+5))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e+4))))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(e+3))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	f = 33
	D = 8
	d = aa + (ab+(ac+(ad+(ae+(af+(ag+(ah+d*f)*f)*f)*f)*f)*f)*f)*f
	q = q + D
	j = j - D
	goto q
j:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	w = ao + J*33
	goto w
c:
	an = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	J = an + I*33
	K = v + 1
	goto j
k:
	am = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	I = am + H*33
	v = u + 1
	goto c
d:
	al = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	H = al + G*33
	u = t + 1
	goto k
l:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	G = ak + F*33
	t = s + 1
	goto d
e:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	F = aj + E*33
	s = r + 1
	goto l
v:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	E = ai + d*33
	r = l - j + 1
	goto e
s:
	J = d
	K = h
	goto j
t:
	H = d
	u = h
	goto k
u:
	F = d
	s = h
	goto l
f:
	goto B
y:
	y = 0
	goto f
z:
	m.StepsLeft = b - 1
	av = Fn4614(m, 28)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = av
	goto A
}
func Fn2382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, P, c, h, u, f, Q, v, w, x, l, n, y, o, g, p int32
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
	if l1 != 0 {
		goto h
	}
i:
	n = c + 8
	o = l0 + 20
	p = c + 16
	q = t
	l = n
	y = o
	g = p
	z = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	if i == 0 {
		C = z
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == R {
		goto k
	}
	A = 0
l:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	B = m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, i, g, l, A, l3)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if B != 2 {
		C = B
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	n = g
	o = i + 24
	p = l
	q = 2
	l = n
	y = o
	g = p
	z = q
	goto j
h:
	h = c + 16
	u = 0
	m.StepsLeft = b - 1
	f = Fn532(m, l0, l1, l2, u, u)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if f != v {
		goto m
	}
n:
	goto i
a:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if w != 0 {
		goto o
	}
	x = h
p:
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	goto n
o:
	x = w
	goto p
q:
	switch C {
	case 0:
		goto r
	case 1:
		goto b
	case 2:
		goto d
	default:
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.G0 = c + 32
	m.StepsLeft = b
	return ad
c:
	goto q
k:
	A = c + 28
	goto l
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I != 0 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if K == 0 {
		k = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = s
	k = s
f:
	if k == 0 {
		goto t
	}
	N = k
u:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ab
v:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn535(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = -1
	goto b
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	X = Fn2390(m, l0, V, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X < 0 {
		goto w
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D != 0 {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F == 0 {
		j = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = r
	j = r
g:
	if j == 0 {
		goto z
	}
	H = j
A:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Z
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn535(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = -1
	goto x
y:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	j = E
	goto g
z:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G == 0 {
		goto B
	}
	H = G
	goto A
s:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	k = J
	goto f
t:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if L == 0 {
		goto v
	}
	N = L
	goto u
}
func Fn2390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if g == 9205580 {
		goto d
	}
	j = l2
e:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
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
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	j = A
	goto e
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = K + c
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
func Fn2420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aV, l, f, aW, Z, aX, aY, aZ, a0, s, a1, t, a2, u, a3, aa int32
	var v, a4, F, g, ab, ac, ad, ae, G, af, ag, ah, H, ai, aj, a5 int32
	var n, w, ak, c, I, o, d, al, a6, a7, a8, a9, ba, bb, bc, bd int32
	var e, am, h, be, an, J, bf, ao, K, bg, ap, L, bh, aq, N, bi int32
	var ar, O, bj, as, at, bk, P, au, bl, av, aw, x, bm, Q, bn, bo int32
	var R, bp, bq, br, bs, y, bt, z, bu, ax, A, bv, S, i, ay, az int32
	var aA, aB, T, aC, aD, aE, U, aF, aG, bw, p, aH, bx, by, q, bz int32
	var bA, B, bB, aI, bC, j, bD, aJ, bE, bF, bG, bH, V, bI, C, bJ int32
	var D, bK, aK, E, bL, W, k, aL, aM, aN, aO, X, aP, aQ, aR, Y int32
	var aS, aT, bM, r, aU, bN, bO int32
	_ = bN
	aV = m.G0
	l = aV - 16
	m.G0 = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aW) < 2 {
		goto r
	}
	m.StepsLeft = b - 1
	Z = Fn4449(m, f)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aY&64 != 0 {
		s = Z
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ - 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = a0
i:
	if l1&3 == 0 {
		g = l1
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a1 == 0 {
		goto s
	}
	t = l1 + 1
	if t&3 == 0 {
		g = t
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a2 == 0 {
		n = t
		goto c
	}
	u = l1 + 2
	if u&3 == 0 {
		g = u
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a3 == 0 {
		n = u
		goto c
	}
	aa = 3
	v = l1 + aa
	if v&aa == 0 {
		g = v
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a4 == 0 {
		n = v
		goto c
	}
	F = l1 + 4
	if F&3 != 0 {
		n = F
		goto c
	}
	g = F
b:
	ab = g - 5
	ac = g - 4
t:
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
		goto t
	}
	ah = ae
	H = G
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 1
	aj = ah + ai
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a5 != 0 {
		ah = aj
		H = H + ai
		goto u
	}
	n = aj
c:
	w = n - l1
v:
	ak = 0
	c = 5381
	I = ak
	o = ak
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l1 + I
	al = w + o
	if 8 <= uint32(al) {
		goto x
	}
	h = l1 - o
	switch al - 1 {
	case 0:
		goto y
	case 1:
		ar = c
		O = h
		goto j
	case 2:
		goto z
	case 3:
		ap = c
		L = h
		goto k
	case 4:
		goto A
	case 5:
		an = c
		J = h
		goto l
	case 6:
		goto B
	default:
		P = c
	}
C:
	au = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	av = au + (bl|P)<<2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw == -1 {
		goto E
	}
	x = aw + au
	bm = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bm != P|-2147483648 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if Q == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bn != w {
		goto h
	}
	m.StepsLeft = b - 1
	bo = Fn6131(m, Q+16, l1, w)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		R = x
		goto m
	}
h:
	av = x + 12
	goto D
r:
	s = f
	goto i
a:
	m.StepsLeft = b
	return
s:
	w = 0
	goto v
F:
	if R == 0 {
		goto G
	}
	q = R
H:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if bz == 10 {
		goto I
	}
	B = l3
J:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if bB != 0 {
		goto K
	}
L:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bD) < 2 {
		goto M
	}
	m.StepsLeft = b - 1
	aJ = Fn4449(m, j)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bF&64 != 0 {
		V = aJ
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bG - 1
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	V = bH
n:
	if l2&3 == 0 {
		k = l2
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bI == 0 {
		goto N
	}
	C = l2 + 1
	if C&3 == 0 {
		k = C
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bJ == 0 {
		r = C
		goto e
	}
	D = l2 + 2
	if D&3 == 0 {
		k = D
		goto d
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bK == 0 {
		r = D
		goto e
	}
	aK = 3
	E = l2 + aK
	if E&aK == 0 {
		k = E
		goto d
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bL == 0 {
		r = E
		goto e
	}
	W = l2 + 4
	if W&3 != 0 {
		r = W
		goto e
	}
	k = W
d:
	aL = k - 5
	aM = k - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = 4
	aO = aL + aN
	X = aM + aN
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	aQ = -2139062144
	if (16843008-aP|aP)&aQ == aQ {
		aL = aO
		aM = X
		goto O
	}
	aR = aO
	Y = X
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 1
	aT = aR + aS
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bM != 0 {
		aR = aT
		Y = Y + aS
		goto P
	}
	r = aT
e:
	aU = r - l2
Q:
	m.StepsLeft = b - 1
	bN = Fn4459(m, V, l2, aU, B)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.G0 = l + 16
	m.StepsLeft = b
	return
x:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	bd = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	am = 8
	c = a6 + (a7+(a8+(a9+(ba+(bb+(bc+(bd+c*e)*e)*e)*e)*e)*e)*e)*e
	I = I + am
	o = o - am
	goto w
o:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	P = bk + as*33
	goto C
j:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	as = bj + ar*33
	at = O + 1
	goto o
p:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	ar = bi + aq*33
	O = N + 1
	goto j
k:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	aq = bh + ap*33
	N = L + 1
	goto p
q:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	ap = bg + ao*33
	L = K + 1
	goto k
l:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	ao = bf + an*33
	K = J + 1
	goto q
B:
	be = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	an = be + c*33
	J = l1 - o + 1
	goto l
y:
	as = c
	at = h
	goto o
z:
	aq = c
	N = h
	goto p
A:
	ao = c
	K = h
	goto q
m:
	goto F
E:
	R = 0
	goto m
G:
	m.StepsLeft = b - 1
	bp = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1&3 == 0 {
		i = l1
		goto f
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bs == 0 {
		goto R
	}
	y = l1 + 1
	if y&3 == 0 {
		i = y
		goto f
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bt == 0 {
		p = y
		goto g
	}
	z = l1 + 2
	if z&3 == 0 {
		i = z
		goto f
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bu == 0 {
		p = z
		goto g
	}
	ax = 3
	A = l1 + ax
	if A&ax == 0 {
		i = A
		goto f
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bv == 0 {
		p = A
		goto g
	}
	S = l1 + 4
	if S&3 != 0 {
		p = S
		goto g
	}
	i = S
f:
	ay = i - 5
	az = i - 4
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 4
	aB = ay + aA
	T = az + aA
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	aD = -2139062144
	if (16843008-aC|aC)&aD == aD {
		ay = aB
		az = T
		goto S
	}
	aE = aB
	U = T
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = 1
	aG = aE + aF
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bw != 0 {
		aE = aG
		U = U + aF
		goto T
	}
	p = aG
g:
	aH = p - l1
U:
	m.StepsLeft = b - 1
	bx = Fn4459(m, br, l1, aH, l)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	q = bx
	goto H
R:
	aH = 0
	goto U
I:
	bA = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = bA + 8
	goto J
K:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	bC = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bC + 1
	goto L
M:
	V = j
	goto n
N:
	aU = 0
	goto Q
}
func Fn2434(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, f, g, j, k, l, d, e, n, o, h, p, q, r int32
	var b int64
	i = l1
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	m.StepsLeft = c - 1
	g = Fn4585(m)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	m.StepsLeft = c - 1
	k = Fn4609(m, 1792)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, _consts[19]))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if n&64 == d {
		goto c
	}
d:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = e
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = b
	p = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = p << 2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if q&1 != 0 {
		goto e
	}
b:
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	goto d
e:
	m.StepsLeft = c - 1
	Fn89(m, 11249468, 1430, l0)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2460(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, y, c, z, n, o, p, A, q, r, s, t, d, u, B, v int32
	var C, D, e, f, g, h, E, w, F, G, i, x, j, k, H int32
	l = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, _consts[65]))
	n = *(*int32)(unsafe.Add(a, uint32(z)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto f
	}
	q = l0 + 48
	r = 9
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 8 {
		goto g
	}
	if s != 1 {
		goto h
	}
	t = 0
i:
	if o == 1 {
		x = n
		goto c
	}
	d = l0 - -64
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch u - 6 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	if u == 1 {
		i = 0
		goto d
	}
k:
	v = 2
	m.StepsLeft = b - 1
	C = Fn2829(m, d, c+12, v)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto m
	}
	e = d
	f = v
	g = r
	h = 33
e:
	m.StepsLeft = b - 1
	Fn2807(m, g, f, 0, h, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
n:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2459(m, l1, l0+16, t, k, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto n
c:
	j = x
	k = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	x = i
	goto c
m:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = G
	k = 0
	goto b
l:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	j = w
	k = F
	goto b
f:
	p = 1
	m.StepsLeft = b - 1
	Fn2806(m, p, 2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		e = l
		f = l
		g = p
		h = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
g:
	t = q
	goto i
h:
	e = q
	f = 1
	g = r
	h = 19
	goto e
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	i = B
	goto d
}
func Fn2481(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = Fn2481(m, z, l1)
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
	A = *(*int32)(unsafe.Add(b, uint32(l0)+268))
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
	U = *(*int32)(unsafe.Add(b, uint32(l0)+284))
	G = U + n
	V = *(*int32)(unsafe.Add(b, uint32(G-4)))
	W = *(*int32)(unsafe.Add(b, uint32(G)))
	m.StepsLeft = a - 1
	o = Fn4115(m, V, W, 1152)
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
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+268))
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
	r = *(*int32)(unsafe.Add(b, uint32(l0)+268))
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
	J = *(*int32)(unsafe.Add(b, uint32(l0)+284))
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
	y = Fn4115(m, i, 0, 1152)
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
	D = *(*int32)(unsafe.Add(b, uint32(l0)+268))
	E = base.B2i32(uint32(k) < uint32(D))
	if uint32(D) <= uint32(k) {
		c = E
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+284))
	R = *(*int32)(unsafe.Add(b, uint32(Q+j)))
	m.StepsLeft = a - 1
	S = Fn2481(m, R, l1)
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
	Y = Fn2481(m, o, l1)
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
func Fn2486(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, e, u, c, v, w, N, x, y, z, g, h, i, j, O, P int32
	var A, B, k, Q, R, d, C, D, S, E, F, G, l, n, o, p int32
	var T, U, H, I, q, V, J, f, W, X, Y, Z, aa, ab, r, ac int32
	var s, ad, t, ae, af, K, ag, ah int32
	_, _ = Z, ag
	L = m.G0
	e = L - 16
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, _consts[103]))
	if base.B2i32(u == 0)|base.B2i32(l0 == u) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, _consts[65]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+256))
	N = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if c == N {
		goto e
	}
	d = c
	C = v
f:
	D = *(*int32)(unsafe.Add(a, uint32(C)+260))
	S = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if S == d {
		goto g
	}
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if V == 1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	f = *(*int32)(unsafe.Add(a, uint32(J)+176))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if W&128 == 0 {
		goto i
	}
	if f == 0 {
		goto j
	}
	K = f
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	m.StepsLeft = b - 1
	ag = Fn4452(m, K, l1, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	x = 16
	y = l1 + x
	z = w + x
	if y == z {
		goto l
	}
	g = y
	h = z
	i = c
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto n
	}
	j = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[36]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[36]))))
	if A == B {
		g = g + j
		h = h + j
		i = i - j
		goto m
	}
	k = A - B
c:
	if k == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[65]))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = R
	C = Q
	goto f
l:
	k = 0
	goto c
n:
	k = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto c
g:
	E = 16
	F = l1 + E
	G = D + E
	if F == G {
		goto o
	}
	l = F
	n = G
	o = d
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto q
	}
	p = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[36]))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[36]))))
	if H == I {
		l = l + p
		n = n + p
		o = o - p
		goto p
	}
	q = H - I
d:
	if q == 0 {
		goto a
	}
	goto h
o:
	q = 0
	goto d
q:
	q = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto d
i:
	if f != 0 {
		goto r
	}
	r = J
s:
	ac = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ac & -8388609
	*(*int32)(unsafe.Add(a, _consts[103])) = 0
	goto a
r:
	m.StepsLeft = b - 1
	Fn4476(m, f)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4606(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		Z = 11252404
		aa = *(*int32)(unsafe.Add(a, _consts[103]))
		*(*int32)(unsafe.Add(a, uint32(aa)+176)) = 0
		ab = *(*int32)(unsafe.Add(a, _consts[103]))
		r = ab
		goto s
	}
b:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	s = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	t = 0
	m.StepsLeft = b - 1
	Fn4429(m, s, t, t, t)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(af)+176)) = s
	K = s
	goto k
}
func Fn2518(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, u, n, o, f, d, p, h, q, r, i, c, v, s, e int32
	var w, t, x, g, y, j, z, A int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&4194304 != 0 {
		goto c
	}
	if k&16777216 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if z&64 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A + 1
a:
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	n = u << 3
	o = n | 4
	f = (n + 11) & -8
	d = *(*int32)(unsafe.Add(a, _consts[104]))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(f) <= uint32(p-h) {
		goto d
	}
	q = f + 16
	r = p - d
	if uint32(r) < uint32(q) {
		goto e
	}
	i = r
f:
	m.StepsLeft = b - 1
	c = Fn4609(m, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[104])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + i
	s = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = s + f
	e = s
g:
	if o != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w&-30408705 | 5242880
	t = e + 4
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	g = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(t+x<<3) <= uint32(g) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2518(m, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = g + 8
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = h + f
	e = h
	goto g
e:
	i = q
	goto f
b:
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, e, l, o)
	goto i
}
func Fn2530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	c = Fn4167(m, d+8, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto d
	}
	h = e
e:
	m.StepsLeft = b - 1
	Fn4634(m, l0, h)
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
f:
	if e != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	u = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	if l3 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = F + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(G) {
		v = i
		l = j
		goto k
	}
	k = j
l:
	m.StepsLeft = b - 1
	Fn4634(m, l0, k)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = I
	l = k
k:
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
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = n + e
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(z) {
		p = g
		q = f
		r = n
		goto f
	}
	h = g
	goto e
g:
	s = 16
	base.MemoryCopy(m, q+r+s, c+s, e)
	goto h
i:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	k = 1
	goto l
}
func Fn2554(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, Y, z, A, Z, aa, l, n, ab, B, o, C, g, h, ac int32
	var D, ad, ae, E, p, F, q, r, af, ag, ah, f, d, G, H, s int32
	var t, I, ai, J, c, aj, K, i, L, N, u, ak, al, v, O, P int32
	var am, an, w, Q, R, j, S, T, k, U, x, V, ao, y, ap, W int32
	var aq int32
	_ = Z
	X = m.G0
	e = X - 16
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if Y != 0 {
		goto k
	}
l:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ag == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2540(m)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
m:
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d&14 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[105]))
	if G == 0 {
		goto n
	}
	c = G
o:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aj == c {
		goto d
	}
	if d&8 != 0 {
		goto p
	}
q:
	if d&4 != 0 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+32))
	w = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if c == 0 {
		goto s
	}
	Q = 1
	if w == c {
		x = Q
		goto f
	}
	R = w
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if c != j {
		goto u
	}
	S = 0
v:
	if S != 0 {
		R = j
		goto t
	}
	if j != 0 {
		x = Q
		goto f
	}
	T = c
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if k != 0 {
		goto x
	}
	U = 0
y:
	if U != 0 {
		T = k
		goto w
	}
	x = base.B2i32(k != 0)
f:
	V = x
z:
	if V != 0 {
		y = d
		goto e
	}
A:
	m.StepsLeft = b - 1
	Fn2543(m, f, l0, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	goto a
k:
	z = l0 + 84
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto B
	}
	l = A
C:
	n = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = *(*int32)(unsafe.Add(a, uint32(n+(ab|l)<<2)))
	if B == -1 {
		goto g
	}
	o = B + n
	C = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if C == l1 {
		q = o
		goto h
	}
	g = o
	h = C
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ac != l) != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if D != ad {
		goto i
	}
	m.StepsLeft = b - 1
	ae = Fn6131(m, h+16, l1+16, D)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		q = g
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E == -1 {
		goto g
	}
	p = E + n
	F = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if F != l1 {
		g = p
		h = F
		goto D
	}
	q = p
h:
	r = q
E:
	if r != 0 {
		goto m
	}
	goto l
B:
	m.StepsLeft = b - 1
	Z = Fn4509(m, l1)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = aa
	goto C
g:
	r = 0
	goto E
c:
	m.StepsLeft = b
	return
e:
	if y&16 == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1 + W
	*(*int32)(unsafe.Add(a, uint32(e))) = ap + W
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8514452, e)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	goto a
d:
	y = d
	goto e
n:
	H = 11252760
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	if s == 0 {
		goto G
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != 0 {
		goto H
	}
I:
	H = s + 32
	goto F
J:
	c = J
	goto o
j:
	goto J
G:
	J = 0
	goto j
H:
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if I|base.B2i32(ai != 1) != 0 {
		J = I
		goto j
	}
	goto I
p:
	if base.B2i32(c == 0)|base.B2i32(c == l0) != 0 {
		goto b
	}
	K = l0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if c != i {
		goto L
	}
	L = 0
M:
	if L != 0 {
		K = i
		goto K
	}
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn4428(m, c+84, l1)
	a = m.M
	b = m.StepsLeft
	if N == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(N)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if ak&4 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if al == c {
		v = u
		goto N
	}
b:
	v = 0
N:
	if v != 0 {
		goto O
	}
P:
	if d&1 != 0 {
		goto d
	}
	goto q
L:
	L = i
	goto M
O:
	O = *(*int32)(unsafe.Add(a, uint32(v)+4))
	P = 16
	if base.B2i32(O&P == 0)|d&P != 0 {
		y = O
		goto e
	}
	goto P
r:
	am = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if am != l0 {
		goto a
	}
	goto A
s:
	V = 0
	goto z
u:
	S = j
	goto v
x:
	U = base.B2i32(w != k)
	goto y
}
func Fn2594(m *base.Module, l0 int32, l1 int32) {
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
	Fn2807(m, q, s, 0, p, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	F = 11253576
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	c = int32(uint32(h) >> 3)
	G = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if G&4 != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, _consts[107]))
	K = *(*int32)(unsafe.Add(a, _consts[108]))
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
	Fn2806(m, l, l)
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
	S = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	T = Fn2846(m, l1, S)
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
	Fn2590(m, h, A)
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
	H = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(H) <= uint32(c) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[107]))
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
func Fn2599(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, J, K, c, L, N, O, p, P, q, Q, r, s, f, R, S int32
	var g, t, d, T, U, h, k, V, u, e, W, X, Y, v, Z, w int32
	var aa, x, y, i, ab, ac, l, z, ad, ae, af, A, ag, ah, B, ai int32
	var aj, ak, C, al, D, am, E, F, j, an, ao, n, G, ap, aq, ar int32
	var H, as, at, I, au int32
	_ = K
	o = 11253624
	J = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[112])) = J
	K = 11253576
	c = int32(uint32(l0) >> 3)
	L = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if L&4 != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	Q = *(*int32)(unsafe.Add(a, _consts[108]))
	r = q + (Q|c)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto b
	}
	f = s + q
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if c == R {
		goto k
	}
l:
	r = f + 12
	goto j
a:
	I = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	au = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (au - I) >> 4
	m.StepsLeft = b
	return
m:
	if g == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	d = t & -4
	switch t&3 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto a
	}
c:
	goto m
b:
	g = 0
	goto c
i:
	N = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(N) <= uint32(c) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[107]))
	p = O + c<<4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if P != 0 {
		g = p
		goto c
	}
	goto b
k:
	S = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if S == 0 {
		g = f
		goto c
	}
	goto l
n:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ai&4 != 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = D + (am|c)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto d
	}
	j = F + D
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if c == an {
		goto r
	}
s:
	E = j + 12
	goto q
o:
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = U
	k = T * 24
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if V == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u&3 != 1 {
		goto e
	}
	e = u & -4
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if W&4 != 0 {
		goto u
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = w + (aa|c)<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == -1 {
		goto f
	}
	i = y + w
	ab = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if c == ab {
		goto w
	}
x:
	x = i + 12
	goto v
e:
	B = 24
	h = h + B
	k = k - B
	goto t
y:
	z = *(*int32)(unsafe.Add(a, _consts[112]))
	ad = *(*int32)(unsafe.Add(a, _consts[113]))
	if z == ad {
		goto z
	}
	A = z
A:
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	ag = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 13
	ah = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = ah + 16
	goto e
g:
	goto y
f:
	l = 0
	goto g
u:
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(X) <= uint32(c) {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = Y + c<<4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Z != 0 {
		l = v
		goto g
	}
	goto f
w:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ac == 0 {
		l = i
		goto g
	}
	goto x
z:
	m.StepsLeft = b - 1
	Fn4333(m, o)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		af = *(*int32)(unsafe.Add(a, _consts[112]))
		A = af
		goto A
	}
B:
	m.StepsLeft = b
	return
C:
	G = *(*int32)(unsafe.Add(a, _consts[112]))
	ap = *(*int32)(unsafe.Add(a, _consts[113]))
	if G == ap {
		goto D
	}
	H = G
E:
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	as = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 13
	at = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = at + 16
	goto a
h:
	goto C
d:
	n = 0
	goto h
p:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aj) <= uint32(c) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = ak + c<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if al != 0 {
		n = C
		goto h
	}
	goto d
r:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ao == 0 {
		n = j
		goto h
	}
	goto s
D:
	m.StepsLeft = b - 1
	Fn4333(m, o)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, _consts[112]))
	H = ar
	goto E
}
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, e, j, y, l, n, z, o, p, q, A, f, k, h, B, C int32
	var D, r, E, s, F, t, u, i, G, H, c, I, J, K, v, L int32
	var w, N, g, O, P, d int32
	var Q int64
	x = m.G0
	e = x - 16
	m.G0 = e
	if l1 == 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l == 10 {
		goto f
	}
	o = l1
	p = l
g:
	if p != 8 {
		goto h
	}
	f = l0 - 48
	k = *(*int32)(unsafe.Add(a, uint32(o)))
	h = int32(uint32(k) >> 3)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B&4 != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	t = s + (F|h)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == -1 {
		goto b
	}
	i = u + s
	G = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if h == G {
		goto k
	}
l:
	t = i + 12
	goto j
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
e:
	j = 0
	m.StepsLeft = b - 1
	Fn4551(m, j, 8447900, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		d = j
		goto a
	}
c:
	m.StepsLeft = b
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	p = z
	goto g
h:
	q = 0
	m.StepsLeft = b - 1
	Fn4553(m, 8409258, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	d = q
	goto a
m:
	if c == 0 {
		goto n
	}
	w = 1
	if uint32(w) < uint32(l2-w) {
		d = c
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if N == 10 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	g = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	Q = *(*int64)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	d = c
	goto a
d:
	goto m
b:
	c = 0
	goto d
i:
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(C) <= uint32(h) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = D + h<<4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if E != 0 {
		c = r
		goto d
	}
	goto b
k:
	H = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if H == 0 {
		c = i
		goto d
	}
	goto l
n:
	if l2 == 3 {
		d = 0
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 16
	v = 0
	m.StepsLeft = b - 1
	Fn4551(m, v, 8447925, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	d = v
	goto a
}
func Fn2605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if k == 10 {
		goto f
	}
	n = l1
	o = k
g:
	if o != 8 {
		goto h
	}
	e = 0
	f = l0 - 48
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	h = int32(uint32(y) >> 3)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z&4 != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = q + (D|h)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto c
	}
	i = s + q
	E = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if h == E {
		goto k
	}
l:
	r = i + 12
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = w
	goto g
h:
	m.StepsLeft = b - 1
	Fn4553(m, 8409258, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = b
		return 0
	}
e:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return d
m:
	if g == 0 {
		d = e
		goto a
	}
	if l2 != 0 {
		goto n
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	d = base.B2i32(V != 1)
	goto a
d:
	goto m
c:
	g = 0
	goto d
i:
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(A) <= uint32(h) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = B + h<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if C != 0 {
		g = p
		goto d
	}
	goto c
k:
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if F == 0 {
		g = i
		goto d
	}
	goto l
n:
	c = g
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 3 {
	case 0:
		goto b
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
	default:
		d = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	c = U + 8
	goto o
u:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	m.StepsLeft = b
	return base.B2i32(T != 0)
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if P == 50 {
		d = 1
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn4376(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	m.StepsLeft = b
	return Q
s:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+24))
	m.StepsLeft = b
	return base.B2i32(L != 0)
r:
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
q:
	j = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(j, j) != 0 {
		goto v
	}
	v = j
w:
	if base.F64_eq(v, float64(0)) != 0 {
		d = e
		goto a
	}
	goto b
p:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b
	return base.B2i32(H != 0)
v:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	v = W
	goto w
}
func Fn2638(m *base.Module, l0 int32) {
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
	y = *(*int32)(unsafe.Add(a, _consts[114]))
	h = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(y-h) < uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = h + g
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
	Fn4610(m, E)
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
	x = *(*int32)(unsafe.Add(a, uint32(e)+56))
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
	z = Fn2920(m, g)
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
func Fn2676(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, t, c, u, g, h, v, i, j, w, x, f, k, l, n, o int32
	var p, q, r, y, z, d, A, B, C, D, E, F, s, G int32
	var H, I int64
	e = 0
	t = m.G0
	c = t - 80
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	g = 1
	if u != g {
		goto d
	}
	j = l0 + 48
	m.StepsLeft = b - 1
	w = Fn2832(m, j, c+32, c+12, 0, c+8)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto f
	}
	k = 9
g:
	if f != 0 {
		goto h
	}
	l = 12
i:
	n = j
	o = k
	p = f
	q = 1
	r = l
j:
	m.StepsLeft = b - 1
	Fn2807(m, o, q, p, r, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2833(m, c+12)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if A == 0 {
		goto k
	}
c:
	C = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	Fn4551(m, C, 8494735, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	h = 1
	m.StepsLeft = b - 1
	Fn2806(m, h, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		i = 0
		n = i
		o = g
		p = e
		q = e
		r = i
		goto j
	}
a:
	m.StepsLeft = b
	return
f:
	k = 2
	goto g
h:
	l = 0
	goto i
l:
	base.MemoryCopy(m, d+112, c+32, int32(48))
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = E
	H = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = I
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+129)))
	if F == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+120))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
	goto b
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if B == 0 {
		goto l
	}
	goto c
	goto c
}
func Fn2694(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn2831(m, d, c+12, c+8, j)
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
	Fn2807(m, k, n, 0, o, l)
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
	Fn2798(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[117])) = s
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[118]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e+16, r)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[58]))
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
	Fn2806(m, 0, h)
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
func Fn2732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, O, q, P, r, Q, R, s, d, S, t, u, v, T, w, f int32
	var x, U, V, W, X, Y, c, y, z, Z, aa, j, k, ab, A, l int32
	var B, g, h, ac, C, ad, ae, D, n, E, o, p, af, i, ag, ah int32
	var F, ai, aj, ak, e, G, H, I, J, K, L int32
	_ = Z
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if N&32 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[119]))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(O) <= uint32(int32(uint32(q-1)>>2)) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(P+q)))
	if r != 0 {
		G = r
		goto d
	}
c:
	if l2 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aj = Fn4116(m, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = aj
b:
	if e != 0 {
		G = e
		goto d
	}
	L = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	m.StepsLeft = b
	return
d:
	H = 2
	I = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if I&l4 != 0 {
		goto j
	}
	J = 3
k:
	if I&l3 != l3 {
		goto l
	}
	K = J
m:
	L = K
	goto i
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if Q == 92 {
		goto n
	}
	m.StepsLeft = b - 1
	X = Fn4417(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
o:
	y = *(*int32)(unsafe.Add(a, _consts[120]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		goto p
	}
	j = z
q:
	k = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(k+(ab|j)<<2)))
	if A == -1 {
		goto e
	}
	l = A + k
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if B == c {
		o = l
		goto f
	}
	g = l
	h = B
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ac != j) != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != ad {
		goto g
	}
	m.StepsLeft = b - 1
	ae = Fn6131(m, h+16, c+16, C)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		o = g
		goto f
	}
g:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == -1 {
		goto e
	}
	n = D + k
	E = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if E != c {
		g = n
		h = E
		goto r
	}
	o = n
f:
	p = o
s:
	if p != 0 {
		goto t
	}
	i = 0
u:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ag&64 != 0 {
		e = i
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ah - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		e = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = i
	goto b
n:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = R - 1
	m.StepsLeft = b - 1
	d = Fn4609(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = d + 16
	v = l1 + 17
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = T - 1
	f = t
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = v + f
	if uint32(x) < uint32(v+w) {
		goto w
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(u+w))) = uint8(W)
	c = d
	goto o
a:
	m.StepsLeft = b
	return
w:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(u+f))) = uint8(V)
	f = f + 1
	goto v
p:
	m.StepsLeft = b - 1
	Z = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = aa
	goto q
e:
	p = 0
	goto s
t:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	i = af
	goto u
j:
	J = H
	goto k
l:
	K = H
	goto m
}
func Fn2734(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, d, q, f, r, s, t, i, u, j, k, e, v, w, x int32
	var g, y, h, z, A, B, l, C, D, n, E, o, F int32
	p = m.G0
	c = p - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q != 6 {
		goto c
	}
	j = l1
	k = d
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	g = j
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch y - 2 {
	case 0:
		goto f
	case 1:
		h = 1
		goto b
	default:
	}
	m.StepsLeft = b - 1
	z = Fn2820(m, l2, c+11, 2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	l = B
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn2732(m, l0, C, l&1, 8, 3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
i:
	if g != c+16 {
		goto j
	}
	o = g
k:
	m.StepsLeft = b - 1
	Fn4337(m, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return
l:
	e = c + 16
	m.StepsLeft = b - 1
	v = Fn2830(m, e, c+12, 1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		g = e
		goto e
	}
	m.StepsLeft = b - 1
	Fn2808(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = e
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	if f&65280 != 0 {
		goto m
	}
	i = f
n:
	if i&255 != 6 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = c + 16
	k = u
	goto d
m:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	i = t
	goto n
a:
	m.StepsLeft = b
	return
g:
	n = 2
	m.StepsLeft = b - 1
	Fn2808(m, n, n, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto i
b:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(h)
	l = h
	goto h
f:
	h = 0
	goto b
}
func Fn2738(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, d, q, S, r, T, s, j, U, t, u, V, W, v, w, x int32
	var y, X, Y, f, Z, aa, z, e, ab, A, B, C, D, ac, E, g int32
	var F, ad, ae, af, ag, ah, c, G, H, ai, aj, k, l, ak, I, n int32
	var J, h, i, al, K, am, an, L, o, N, p, O, ao, ap, P, aq int32
	var Q int32
	_ = ai
	R = m.G0
	d = R - 16
	m.G0 = d
	q = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != q {
		goto g
	}
	j = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto h
	}
	u = 1
	m.StepsLeft = b - 1
	V = Fn2829(m, j, d+12, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto i
	}
	v = u
	w = j
	x = 9
	y = 4
j:
	m.StepsLeft = b - 1
	Fn2807(m, x, v, 0, y, w)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
k:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if Z == 92 {
		goto l
	}
	m.StepsLeft = b - 1
	ag = Fn4417(m, f, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = ag
m:
	G = *(*int32)(unsafe.Add(a, _consts[121]))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H == 0 {
		goto n
	}
	k = H
o:
	l = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l+(ak|k)<<2)))
	if I == -1 {
		goto c
	}
	n = I + l
	J = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if J == c {
		p = n
		goto d
	}
	h = n
	i = J
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(al != k) != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K != am {
		goto e
	}
	m.StepsLeft = b - 1
	an = Fn6131(m, i+16, c+16, K)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		p = h
		goto d
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L == -1 {
		goto c
	}
	o = L + l
	N = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if N != c {
		h = o
		i = N
		goto p
	}
	p = o
d:
	O = p
q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao&64 != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	P = ap - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
f:
	if O != 0 {
		goto r
	}
	Q = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	goto k
i:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = Y
	goto b
g:
	r = 1
	m.StepsLeft = b - 1
	Fn2806(m, r, r)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		s = 0
		v = s
		w = 0
		x = q
		y = s
		goto j
	}
a:
	m.StepsLeft = b
	return
h:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	f = t
	goto b
l:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = aa - 1
	m.StepsLeft = b - 1
	e = Fn4609(m, z&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	A = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	B = e + 16
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = C + 17
	ac = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = ac - 1
	g = A
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = D + g
	if !(uint32(F) < uint32(D+E)) {
		af = 0
		*(*uint8)(unsafe.Add(a, uint32(B+E))) = uint8(af)
		c = e
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(B+g))) = uint8(ae)
	g = g + 1
	goto t
n:
	m.StepsLeft = b - 1
	ai = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = aj
	goto o
c:
	O = 0
	goto q
r:
	Q = 3
	goto s
}
func Fn2826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[42]))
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
	q = Fn4410(m, d, c+12, c)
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
	Fn4610(m, d)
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
	Fn6156(m, d)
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
	v = Fn2818(m, 8410691, l2)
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
func Fn2844(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var j, k, l, n, y, o, z, A, p, g, B, c, d, q, C, h int32
	var r, s, D, t, E, u, v, e, f, w, i, x int32
	var F, G int64
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if k == j {
		goto a
	}
	l = l0 + 32
	n = k << 4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if y&2 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if o == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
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
	p = l1 + 28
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
func Fn2868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	J = Fn6049(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	K = Fn6049(m, q)
	b = m.M
	a = m.StepsLeft
	if J == K {
		goto d
	}
	j = f
	k = g
b:
	m.StepsLeft = a - 1
	L = Fn6049(m, k)
	b = m.M
	a = m.StepsLeft
	N = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	O = Fn6049(m, N)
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
func Fn2877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, b, f, g, n, d, h, i, j, o, p, q, r, e, s, t int32
	var u, k, v int32
	var w int64
	l = m.G0
	b = l - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f&536870912 != 0 {
		goto c
	}
	g = 0
d:
	if g == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + k
	m.StepsLeft = c - 1
	Fn4547(m, l2, 8519162, b+32)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = base.B2i32(l3 == 16384)
	goto d
e:
	if f&8192 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = *(*int32)(unsafe.Add(a, uint32(n-8)))
	if d&131072 != 0 {
		goto b
	}
	h = 0
	if base.B2i32(l3 != 256)&base.B2i32(d&29392896 != h) == h {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	m.StepsLeft = c - 1
	q = Fn4171(m, b+24)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + e
	*(*int32)(unsafe.Add(a, uint32(b))) = o + e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q + e
	m.StepsLeft = c - 1
	Fn4545(m, l2, 8506037, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
f:
	i = (l3 ^ 131071) & d
	if d&32768 != 0 {
		goto h
	}
	j = i
i:
	if j == 0 {
		goto b
	}
	goto g
h:
	j = i & 98303
	goto i
a:
	m.StepsLeft = c
	return
}
func Fn2885(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, j, c, v, w, x, y, f, z, k, A, B, C, D, l int32
	var E, F, G, H, I, e, J, K, L, N, O, P, n, Q, o, R int32
	var g, h, p, q, r, i, s, t, S, T, U int32
	_, _ = B, L
	u = m.G0
	d = u - 16
	m.G0 = d
	j = 328
	m.StepsLeft = b - 1
	c = Fn6155(m, j)
	a = m.M
	b = m.StepsLeft
	base.MemoryCopy(m, c, l0, j)
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	m.StepsLeft = b - 1
	Fn4177(m, c, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn4558(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 | z | 397320
	k = *(*int32)(unsafe.Add(a, uint32(c)+316))
	if k != 0 {
		goto d
	}
	l = f
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+76)))
	m.StepsLeft = b - 1
	G = Fn4417(m, E, base.B2i32(F == 1))
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	e = m.T0[I].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	L = Fn4453(m, K, e, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if O&64 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	n = P - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
c:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if Q == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if R == 10 {
		goto f
	}
g:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if S&2 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[124]))
	m.StepsLeft = b - 1
	Fn2505(m, c, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+76)))
	m.StepsLeft = b - 1
	B = Fn2871(m, c, k, c+40, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	l = D
	goto e
f:
	g = o + 16
	h = 8490091
	p = 10
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if q == r {
		goto i
	}
	t = q - r
j:
	if t == 0 {
		goto b
	}
	goto g
i:
	i = 1
	s = p - i
	if s != 0 {
		g = g + i
		h = h + i
		p = s
		goto h
	}
	t = 0
	goto j
}
func Fn2960(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, q, k, g, e, r, f, l, s, c, d, t, u, v int32
	var w, x, y, n, z, A, o, B, p, C int32
	var D int64
	_ = x
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h&1 != 0 {
		goto c
	}
	k = l0 + 24
	g = l0 + 28
d:
	e = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = base.B2i32(uint32(g) <= uint32(e))
	if uint32(g) <= uint32(e) {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if l&128|base.B2i32(l&33554431 == 0) != 0 {
		e = e + 4
		goto e
	}
	s = m.G0
	c = s - 32
	m.G0 = c
	D = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	m.StepsLeft = b - 1
	d = Fn4171(m, c+16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	x = Fn4173(m, w, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = v + n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + n
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	m.StepsLeft = b - 1
	Fn4553(m, 8432447, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 32
f:
	m.StepsLeft = b
	return r
c:
	i = h & -2
	j = i + 8
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	k = j
	g = j + q<<2
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3071(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn4398(m, g, i)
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
	Fn4336(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, _consts[58]))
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if D != 1 {
		q = o
		goto d
	}
	r = o
j:
	m.StepsLeft = b - 1
	F = Fn2986(m, l0, r)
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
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
func Fn3073(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, h, i, w, j, k, l, n, x, y, z, A, c, f, g int32
	var B, o, C, p, D, E, F, G, q, H, r, s, I, t, J, u int32
	var v, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if h == 10 {
		goto e
	}
	j = e
	k = h
f:
	l = k & 255
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if l != x {
		goto g
	}
	if uint32(l) < 4 {
		goto h
	}
	m.StepsLeft = b - 1
	y = Fn4398(m, j, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = y
	f = A
b:
	g = l0 + f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if B == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	p = C - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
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
	F = *(*int32)(unsafe.Add(a, _consts[58]))
	if F != 0 {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q != 18 {
		goto j
	}
	if c != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if I != 1 {
		u = s
		goto d
	}
	v = s
l:
	m.StepsLeft = b - 1
	K = Fn2986(m, l0, v)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	k = w
	goto f
g:
	c = 0
	f = d
	goto b
h:
	c = 1
	f = d
	goto b
a:
	m.StepsLeft = b
	return 0
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
d:
	m.StepsLeft = b
	return u
m:
	if c == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if J == 1 {
		v = t
		goto l
	}
	u = t
	goto d
j:
	if q == 34 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = r
	m.StepsLeft = b
	return l1 + 28
o:
	r = 3
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3079(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, i, t, u, d, j, g, k, v, w, e, l, x, y, z int32
	var c, A, B, n, C, o, p, D, q, E, r, s, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2963(m, h, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 11252440
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2963(m, j, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 11252440
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != x {
		c = 0
		goto d
	}
	if uint32(l) < 4 {
		c = 1
		goto d
	}
	m.StepsLeft = b - 1
	y = Fn4398(m, d, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
d:
	A = *(*int32)(unsafe.Add(a, _consts[58]))
	if A != 0 {
		goto h
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if D != 1 {
		r = p
		goto e
	}
	s = p
k:
	m.StepsLeft = b - 1
	F = Fn2986(m, l0, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
f:
	if i != 10 {
		d = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	d = t + 8
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	if k != 10 {
		e = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v + 8
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
e:
	m.StepsLeft = b
	return r
l:
	if c == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if E == 1 {
		s = q
		goto k
	}
	r = q
	goto e
i:
	if n == 34 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto n
	}
	o = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = o
	m.StepsLeft = b
	return l1 + 28
n:
	o = 3
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3081(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn4398(m, g, i)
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
	Fn4336(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, _consts[58]))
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if D != 1 {
		q = o
		goto d
	}
	r = o
j:
	m.StepsLeft = b - 1
	F = Fn2986(m, l0, r)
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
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
func Fn3083(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, h, i, w, j, k, l, n, x, y, z, A, c, f, g int32
	var B, o, C, p, D, E, F, G, q, H, r, s, I, t, J, u int32
	var v, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if h == 10 {
		goto e
	}
	j = e
	k = h
f:
	l = k & 255
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if l != x {
		goto g
	}
	if uint32(l) < 4 {
		goto h
	}
	m.StepsLeft = b - 1
	y = Fn4398(m, j, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = y ^ 1
	f = A
b:
	g = l0 + f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if B == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	p = C - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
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
	F = *(*int32)(unsafe.Add(a, _consts[58]))
	if F != 0 {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q != 18 {
		goto j
	}
	if c != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if I != 1 {
		u = s
		goto d
	}
	v = s
l:
	m.StepsLeft = b - 1
	K = Fn2986(m, l0, v)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	k = w
	goto f
g:
	c = 1
	f = d
	goto b
h:
	c = 0
	f = d
	goto b
a:
	m.StepsLeft = b
	return 0
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
d:
	m.StepsLeft = b
	return u
m:
	if c == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if J == 1 {
		v = t
		goto l
	}
	u = t
	goto d
j:
	if q == 34 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = r
	m.StepsLeft = b
	return l1 + 28
o:
	r = 3
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3089(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, i, t, u, d, j, g, k, v, w, e, l, x, y, z int32
	var c, A, B, n, C, o, p, D, q, E, r, s, F, G int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2963(m, h, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 11252440
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if k != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2963(m, j, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 11252440
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != x {
		c = 1
		goto d
	}
	if uint32(l) < 4 {
		c = 0
		goto d
	}
	m.StepsLeft = b - 1
	y = Fn4398(m, d, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y ^ 1
d:
	A = *(*int32)(unsafe.Add(a, _consts[58]))
	if A != 0 {
		goto h
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if D != 1 {
		r = p
		goto e
	}
	s = p
k:
	m.StepsLeft = b - 1
	F = Fn2986(m, l0, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
f:
	if i != 10 {
		d = f
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	d = t + 8
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	if k != 10 {
		e = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	e = v + 8
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
e:
	m.StepsLeft = b
	return r
l:
	if c == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if E == 1 {
		s = q
		goto k
	}
	r = q
	goto e
i:
	if n == 34 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto n
	}
	o = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = o
	m.StepsLeft = b
	return l1 + 28
n:
	o = 3
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3148(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4321(m, e)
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
	Fn4336(m, J)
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
	Fn2967(m, c, d, 2, int32(uint32(x)>>31))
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
	Fn4336(m, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3154(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, d, q, r, h, s, t, u, v, k, w, e, i, x, l int32
	var f, y, z, n, A, B, C, g, j, D, o, E, F int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if q == 0 {
		g = d
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r == 10 {
		goto d
	}
	e = d
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if l&65280 != 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if B&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, f)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
a:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return F + 28
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if o&65280 == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if s != 0 {
		goto i
	}
	k = h + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if w == 0 {
		g = k
		goto b
	}
	e = k
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	Fn2967(m, d, c, 1, int32(uint32(u)>>31))
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
	goto g
h:
	m.StepsLeft = b - 1
	Fn4336(m, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, e, z, A, d, o, p, B, j, t, h, C, q, r, u int32
	var v, f, k, D, E, w, g, F, G, H, I, J, i, K, L, N int32
	var s, l, O, P, Q, x, R, S, T, n int32
	y = m.G0
	c = y - 16
	m.G0 = c
	e = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch z - 4 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 6:
		goto k
	}
	m.StepsLeft = b - 1
	H = Fn2959(m, l0, e, c, l2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	switch H - 4 {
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if O&4 == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(P) <= uint32(l) {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = Q + l<<4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if R != 0 {
		n = x
		goto d
	}
f:
	m.StepsLeft = b - 1
	S = Fn4468(m, l0, l)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	n = S
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	l = s
	goto e
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	s = N
	goto g
b:
	m.StepsLeft = b - 1
	K = Fn4457(m, l0, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	n = K
	goto d
k:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	e = G + 8
	goto h
j:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < o {
		i = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if o <= 47 {
		goto n
	}
o:
	j = d + 16
	t = c + 12
	h = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	q = base.B2i32(C == 45)
	r = int32(*(*int8)(unsafe.Add(a, uint32(j+q))))
	if base.B2i32(r == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		g = h
		goto a
	}
	u = p - q
	v = 10
	if base.B2i32(v < u)|base.B2i32(u == v)&base.B2i32(51 <= r) != 0 {
		g = h
		goto a
	}
	f = r - 48
	k = q + 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	if p == k {
		goto q
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j+k))))
	w = (E - 48) & 255
	if 9 < uint32(w) {
		g = h
		goto a
	}
	f = f*10 + w
	k = k + 1
	goto p
i:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	s = A
	goto g
n:
	if o != 45 {
		i = d
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((B-58)&255) < 246 {
		i = d
		goto b
	}
	goto o
r:
	if g == 0 {
		i = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = F
	goto e
a:
	goto r
q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if D == 45 {
		goto s
	}
	if f < 0 {
		g = h
		goto a
	}
t:
	g = 1
	goto a
s:
	if f-1 < 0 {
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0 - f
	goto t
m:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	i = J
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn3245(m *base.Module, l0 int32, l1 int32) int32 {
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
	if v == 0 {
		goto e
	}
	e = n
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if o == 12 {
		goto g
	}
	g = f
	q = o
h:
	if q != 10 {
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
	Fn3243(m, h, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = r
i:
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
	u = L - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, N)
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
e:
	m.StepsLeft = b - 1
	Fn2963(m, l, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		e = 11252440
		goto f
	}
a:
	m.StepsLeft = b
	return 0
b:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[126])))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, c, c, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = c
	goto i
g:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	g = p
	q = y
	goto h
}
func Fn3247(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, j, k, c, l, s, f, n, t, u, d, v, w, x, y, e int32
	var z, g, A, B, h, o, C, D, i, E, p, F, q, G, H, I int32
	_ = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + r
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l != 10 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	n = f + 8
	t = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if t == 0 {
		d = n
		goto a
	}
	m.StepsLeft = b - 1
	Fn3243(m, f, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = n
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + B
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if o&65280 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if E == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	q = F - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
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
a:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[126])))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, d, d, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = d
	goto f
e:
	if l != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn2963(m, k, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3321(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, i, j, k, s, e, l, t, f, u, d, g int32
	var v, w, h, n, x, y, z, A, B int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 4 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = l0 + s
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if u != 0 {
		goto e
	}
	d = f + 8
a:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + w
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if n&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4409(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 28
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j + 1
	if k < j {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
j:
	m.StepsLeft = b
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
	goto j
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn4083(m, f, l0+z, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto h
d:
	if l != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
		d = e
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	goto g
}
func Fn3323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, i, j, k, s, e, l, t, f, u, d, g int32
	var v, w, h, n, x, y, z, A, B int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 4 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = l0 + s
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if u != 0 {
		goto e
	}
	d = f + 8
a:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + w
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if n&65280 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn4411(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B + 28
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = j - 1
	if j <= k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
j:
	m.StepsLeft = b
	return l1 + 28
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
	goto j
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn4083(m, f, l0+z, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto h
d:
	if l != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
		d = e
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	goto g
}
func Fn3374(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, H, I, n, o, p, q, J, d, g, r, K, s, h int32
	var t, e, f, L, u, N, O, v, i, w, j, k, x, l, P, y int32
	var z, Q, A, R, S, T, B, C, U, V, W, X, Y, D, Z, E int32
	var aa, ab, ac int32
	_, _ = G, Y
	F = m.G0
	c = F - 16
	m.G0 = c
	G = 11252700
	H = *(*int32)(unsafe.Add(a, _consts[127]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + I
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	o = *(*int32)(unsafe.Add(a, _consts[127]))
	if o&-4438 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = o & 4437
	p = *(*int32)(unsafe.Add(a, _consts[128]))
	if p == 0 {
		goto f
	}
	l = p
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+38)))
	if P != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[129]))
	if y == 0 {
		goto h
	}
	B = l
	C = y
i:
	U = *(*int32)(unsafe.Add(a, _consts[65]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	W = Fn4452(m, C, V, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto a
	}
	Y = 11253016
	D = *(*int32)(unsafe.Add(a, _consts[128]))
	Z = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = Z
	E = *(*int32)(unsafe.Add(a, _consts[128]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E)+36)))
	*(*uint8)(unsafe.Add(a, uint32(E)+37)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, _consts[128]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+38)) = uint8(ac)
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return l1 + 28
f:
	q = *(*int32)(unsafe.Add(a, _consts[130]))
	J = *(*int32)(unsafe.Add(a, _consts[65]))
	d = *(*int32)(unsafe.Add(a, uint32(J)+76))
	g = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(g+(r|K)<<2)))
	if s == -1 {
		goto c
	}
	h = s + g
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if t == d {
		j = h
		goto d
	}
	e = h
	f = t
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(L != r) != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != N {
		goto e
	}
	m.StepsLeft = b - 1
	O = Fn6131(m, f+16, d+16, u)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		j = e
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto c
	}
	i = v + g
	w = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if w != d {
		e = i
		f = w
		goto j
	}
	j = i
d:
	k = j
k:
	if k == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, _consts[128])) = x
	l = x
	goto g
c:
	k = 0
	goto k
h:
	m.StepsLeft = b - 1
	z = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = z
	A = 0
	m.StepsLeft = b - 1
	Fn4429(m, z, 8, A, A)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, _consts[129]))
		T = *(*int32)(unsafe.Add(a, _consts[128]))
		B = T
		C = S
		goto i
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3376(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, H, I, t, u, J, e, j, v, K, w, k, x, g, h, L int32
	var y, N, O, z, l, A, n, o, P, Q, f, R, p, S, T, B int32
	var U, V, W, d, i, X, C, Y, Z, D, E, F, q, aa, r, ab int32
	var ac, c, G, ad int32
	s = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(H+I)))
	if t == s {
		goto f
	}
	d = t
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(d)+44))
	C = i + X + 3
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Y != 1 {
		goto h
	}
	F = C
i:
	q = F << 4
	aa = *(*int32)(unsafe.Add(a, _consts[114]))
	r = *(*int32)(unsafe.Add(a, _consts[115]))
	if uint32(aa-r) < uint32(q) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = r + q
	c = r
	G = s
k:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.StepsLeft = b
	return l1 + 28
f:
	u = *(*int32)(unsafe.Add(a, _consts[121]))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(J)+16))
	j = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(j+(v|K)<<2)))
	if w == -1 {
		goto a
	}
	k = w + j
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x == e {
		n = k
		goto b
	}
	g = k
	h = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(L != v) != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != N {
		goto c
	}
	m.StepsLeft = b - 1
	O = Fn6131(m, h+16, e+16, y)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		n = g
		goto b
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto a
	}
	l = z + j
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A != e {
		g = l
		h = A
		goto l
	}
	n = l
b:
	o = n
m:
	if o == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if R != 2 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if p&1 != 0 {
		goto o
	}
	B = p
p:
	if B != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn2975(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto e
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(V+W))) = f
	d = f
	goto g
a:
	o = 0
	goto m
n:
	m.StepsLeft = b - 1
	P = Fn3377(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		m.StepsLeft = b
		return P
	}
e:
	m.StepsLeft = b
	return 0
o:
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(S+p)))
	B = T
	goto p
h:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+56))
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(D) < uint32(i) {
		goto q
	}
	E = i
r:
	F = Z + C - E
	goto i
q:
	E = D
	goto r
j:
	m.StepsLeft = b - 1
	ab = Fn2920(m, q)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	c = ab
	G = 262144
	goto k
}
func Fn3440(m *base.Module, l0 int32, l1 int32) int32 {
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
	if p&1 != 0 {
		goto d
	}
	if g == 0 {
		goto e
	}
	h = c
	j = g
f:
	if j == 10 {
		goto g
	}
	f = h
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
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	m.StepsLeft = b - 1
	A = Fn4465(m, z, d)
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
	Fn2953(m)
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
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, F)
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
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	d = c
	goto b
d:
	if g == 10 {
		goto i
	}
	if g == 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	e = Fn4588(m)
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
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto k
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn2963(m, i, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	h = 11252440
	j = t
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	f = u + 8
	goto h
}
func Fn3462(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4336(m, L)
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
	Fn2963(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		e = 11252440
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
	g = Fn4358(m, e)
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
	Fn4610(m, c)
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
func Fn3692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2956(m, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = 11252440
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
	D = Fn4350(m, e, 1)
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
	z = Fn4343(m, j+16, y, d, d, d, d, d)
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
func Fn3703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, j, u, v, d, w, x, e, g, y, z, A, B, k, C int32
	var D, E, h, f, l, n, o, F, p, G, q, H, I, J, i, K int32
	var r, L, s, N, O, P int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = m.G0
	c = t - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[42]))
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	d = Fn4099(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = *(*int32)(unsafe.Add(a, uint32(x)+12))
	g = 0
	if base.B2i32(e == g)|base.B2i32(l2 == g) != 0 {
		h = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(y) < uint32(l2) {
		h = g
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if z != 2 {
		goto e
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(e)+28))
	k = 16
	C = *(*int32)(unsafe.Add(a, uint32(B+l2<<4-k)))
	f = C + k
g:
	if f != 0 {
		goto h
	}
	l = 8581403
i:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 16
	if f != 0 {
		goto j
	}
	n = 8581403
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	if f != 0 {
		goto l
	}
	o = 8581403
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8494121, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&64 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	q = G - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	if p&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if I&6 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if K == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	s = L - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P
a:
	m.StepsLeft = b
	return 0
b:
	f = h
	goto g
o:
	D = *(*int32)(unsafe.Add(a, uint32(e)+28))
	E = *(*int32)(unsafe.Add(a, uint32(D+l2<<4-16)))
	h = E
	goto b
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if A&4 == 0 {
		goto o
	}
	goto f
h:
	l = 8563825
	goto i
j:
	n = f
	goto k
l:
	o = 8564965
	goto m
n:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn3706(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn2982(m, i, s, c+12, t+u)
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
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+o<<4)+11)))
	if G&2 == 0 {
		goto b
	}
i:
	m.StepsLeft = b - 1
	H = Fn3703(m, l0, l1, f, d)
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
	Fn4336(m, z)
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
func Fn3717(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+l<<4)+11)))
	if s&2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2952(m, f, i)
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
	e = Fn4588(m)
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
func Fn3724(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, f, F, G, g, p, H, c, h, q, I, r, i, s, d int32
	var e, J, t, K, L, u, j, v, k, l, w, N, O, n, P, Q int32
	var R, S, x, y, z, T, U, A, B, V, C, W, X, Y, o int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = *(*int32)(unsafe.Add(a, uint32(D+E)))
	if f != 0 {
		goto h
	}
i:
	g = -1
	p = *(*int32)(unsafe.Add(a, _consts[132]))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(H)))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h+(q|I)<<2)))
	if r == g {
		goto b
	}
	i = r + h
	s = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if s == c {
		k = i
		goto c
	}
	d = i
	e = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(J != q) != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != K {
		goto d
	}
	m.StepsLeft = b - 1
	L = Fn6131(m, e+16, c+16, t)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		k = d
		goto c
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == -1 {
		goto b
	}
	j = u + h
	v = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if v != c {
		d = j
		e = v
		goto j
	}
	k = j
c:
	l = k
k:
	if l == 0 {
		n = g
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if w == 0 {
		n = g
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = w
	n = 0
e:
	if n == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, _consts[132]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(P+Q))) = S<<(uint(x)%32) | x
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y != 34 {
		goto m
	}
	m.StepsLeft = b
	return l1 + 56
a:
	m.StepsLeft = b
	return o
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 3
	o = l1 + 28
	goto a
g:
	m.StepsLeft = b - 1
	W = Fn2986(m, l0, C)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto o
	}
	m.StepsLeft = b
	return W
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A != 34 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if V != 1 {
		o = B
		goto a
	}
	C = B
	goto g
h:
	if f&1 == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[132]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if G == int32(uint32(f)>>1) {
		goto l
	}
	goto i
b:
	l = 0
	goto k
m:
	if y != 18 {
		U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 2
		m.StepsLeft = b
		return l1 + 28
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if T == 1 {
		C = z
		goto g
	}
	o = z
	goto a
p:
	if A != 18 {
		goto n
	}
	m.StepsLeft = b
	return l1 + 56
o:
	m.StepsLeft = b
	return 0
}
func Fn3726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, f, w, g, i, j, k, x, l, y, z, n, A, B, o, c int32
	var e, C, h, D, p, E, q, F, G, H, I, r, J, s, K, t int32
	var L, u, v, N, O int32
	d = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + w
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if int32(uint32(f)>>(uint(i)%32))&d == 0 {
		goto f
	}
	l = g
g:
	if f != 512 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.StepsLeft = b - 1
	n = Fn4488(m, 11252012, z)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	o = B
i:
	if o != 0 {
		goto b
	}
	c = d
	e = 2
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if D == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = E - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4336(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
c:
	H = *(*int32)(unsafe.Add(a, _consts[58]))
	if H != 0 {
		goto j
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r != 18 {
		goto k
	}
	if c == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if K != 1 {
		u = s
		goto e
	}
	v = s
m:
	m.StepsLeft = b - 1
	N = Fn2986(m, l0, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	m.StepsLeft = b
	return N
f:
	j = 2
	if i != 10 {
		c = d
		e = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if int32(uint32(f)>>(uint(x)%32))&1 == 0 {
		c = d
		e = j
		goto a
	}
	l = k + 8
	goto g
b:
	c = 0
	e = 3
	goto a
h:
	o = 0
	goto i
d:
	m.StepsLeft = b
	return 0
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return I
e:
	m.StepsLeft = b
	return u
n:
	if c != 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if L == 1 {
		v = t
		goto m
	}
	u = t
	goto e
k:
	if r == 34 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = e
	m.StepsLeft = b
	return l1 + 28
l:
	m.StepsLeft = b
	return l1 + 56
o:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3727(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, t, f, g, u, v, h, i, w, x, y, j, z, A, k int32
	var B, C, l, c, n, D, o, p, E, q, F, r, s, G, H int32
	e = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if int32(uint32(d)>>(uint(g)%32))&1 != 0 {
		j = f
		goto e
	}
	if g != 10 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if int32(uint32(d)>>(uint(w)%32))&1 == 0 {
		c = e
		goto a
	}
	j = i + 8
e:
	if d != 512 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	k = Fn4488(m, 11252012, A)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	l = C
h:
	if l != 0 {
		goto b
	}
	c = e
a:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if E != 1 {
		r = p
		goto c
	}
	s = p
k:
	m.StepsLeft = b - 1
	G = Fn2986(m, l0, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	m.StepsLeft = b
	return G
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return y
f:
	if g != 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[58]))
	if v != 0 {
		goto l
	}
	h = 1
	c = int32(uint32(d)>>(uint(h)%32)) & h
	goto a
d:
	m.StepsLeft = b
	return 0
b:
	c = 1
	goto a
g:
	l = 0
	goto h
c:
	m.StepsLeft = b
	return r
m:
	if c == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if F == 1 {
		s = q
		goto k
	}
	r = q
	goto c
i:
	if n == 34 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto o
	}
	o = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = o
	m.StepsLeft = b
	return l1 + 28
o:
	o = 3
	goto p
j:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3754(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, d, j, k, t, c, l, n, u, o, e, p, v, w, f int32
	var x, y, g, z, A, B, C, D, E, F, G, H, h, I, q, J int32
	var r, K, L, N int32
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
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if I == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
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
	Fn3755(m, e, p, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn3325(m, g, D, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = 1
	goto b
}
func Fn3759(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, p, c, e, q, f, r, s, g, t, u, v, h, d, w, x int32
	var i, y, z, A, B, C, D, E, F, G, l, H, I, j, J, n int32
	var K, o, L, N, O int32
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
	if r == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn4358(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		h = g
		d = g
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if u&6 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = 0
b:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if J == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return O + 28
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+36))
	m.StepsLeft = b - 1
	i = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, h, 2, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3755(m, e, h, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	l = G - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	h = s
	d = k
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if z == 15 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3325(m, i, C, l1, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = 1
	goto c
}
func Fn3760(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, c, k, l, n, r, s, o, e, f, t, g, u, v, w int32
	var d, h, x, y, i, z, A, B, C, D, E, F, G, H, p, I int32
	var J int32
	j = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if n == j {
		goto e
	}
	o = n
	e = l
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o&255 == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	g = Fn4358(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g != 0 {
		d = g
		h = g
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v&6 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return J + 28
e:
	m.StepsLeft = b - 1
	Fn2963(m, k, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		s = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
		o = s
		e = 11252440
		goto f
	}
a:
	m.StepsLeft = b
	return 0
d:
	x = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+36))
	m.StepsLeft = b - 1
	i = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, 2, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3755(m, f, h, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	d = 0
	h = t
	goto d
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if A == 15 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3325(m, i, D, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = 1
	goto c
}
func Fn3769(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, p, c, e, q, f, r, s, g, t, u, h, d, v, w, i int32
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
	if r == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn4358(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		h = g
		d = g
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = 0
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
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
	Fn4336(m, J)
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
c:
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
	if i != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3765(m, e, h, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	if d == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	l = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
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
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	h = s
	d = k
	goto c
a:
	m.StepsLeft = b
	return 0
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if y == 15 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3327(m, i, A, l1, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = 1
	goto e
}
func Fn3770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, c, k, l, n, r, s, o, e, f, t, g, u, v, d int32
	var h, w, x, i, y, z, A, B, C, D, E, F, p, G, H int32
	j = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if n == j {
		goto e
	}
	o = n
	e = l
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o&255 == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	g = Fn4358(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g != 0 {
		d = g
		h = g
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = 0
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return H + 28
e:
	m.StepsLeft = b - 1
	Fn2963(m, k, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		s = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
		o = s
		e = 11252440
		goto f
	}
a:
	m.StepsLeft = b
	return 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+36))
	m.StepsLeft = b - 1
	i = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, 2, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3765(m, f, h, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	if d == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	p = F - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	d = 0
	h = t
	goto c
h:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if z == 15 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3327(m, i, B, l1, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = 1
	goto d
}
func Fn3782(m *base.Module, l0 int32, l1 int32) int32 {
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
		goto c
	case 2:
		goto h
	default:
	}
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn2957(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	d = 0
d:
	J = *(*int32)(unsafe.Add(b, _consts[58]))
	if J == 0 {
		goto i
	}
j:
	K = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return K
i:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+27)))
	if t != 18 {
		goto k
	}
	if d != 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(b, _consts[125])))
	if N != 1 {
		x = v
		goto e
	}
	y = v
m:
	m.StepsLeft = a - 1
	P = Fn2986(m, l0, y)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a
	return P
h:
	H = *(*int32)(unsafe.Add(b, uint32(e)))
	e = H + 8
	goto f
g:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	c = Fn4122(m, 0, A)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	*(*int32)(unsafe.Add(b, uint32(l0+G)+8)) = 0
	goto j
a:
	m.StepsLeft = a
	return 0
n:
	C = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(C)+16))
	if c == f {
		d = 1
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if D&1 != 0 {
		goto o
	}
	q = f
p:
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
		goto p
	}
	h = r
b:
	s = h
q:
	d = s
	goto d
o:
	l = *(*int32)(unsafe.Add(b, uint32(f)+268))
	if l == 0 {
		goto r
	}
	n = l + 1
	i = 0
s:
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
	E = *(*int32)(unsafe.Add(b, uint32(f)+284))
	F = *(*int32)(unsafe.Add(b, uint32(E+i)))
	if F != c {
		n = j
		i = i + 4
		goto s
	}
	h = p
	goto b
r:
	s = 0
	goto q
e:
	m.StepsLeft = a
	return x
t:
	if d == 0 {
		goto u
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(b, _consts[125])))
	if O == 1 {
		y = w
		goto m
	}
	x = w
	goto e
k:
	if t == 34 {
		goto t
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if d != 0 {
		goto v
	}
	u = 2
w:
	*(*int32)(unsafe.Add(b, uint32(l0+L)+8)) = u
	m.StepsLeft = a
	return l1 + 28
v:
	u = 3
	goto w
l:
	m.StepsLeft = a
	return l1 + 56
u:
	m.StepsLeft = a
	return l1 + 56
}
func Fn3802(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch s - 8 {
	case 0:
		f = d
		goto a
	default:
	case 2:
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = B & 1
b:
	C = *(*int32)(unsafe.Add(a, _consts[58]))
	if C != 0 {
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
	F = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if F != 1 {
		o = l
		goto c
	}
	p = l
i:
	m.StepsLeft = b - 1
	H = Fn2986(m, l0, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	m.StepsLeft = b
	return H
j:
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
		goto d
	}
	c = y ^ i
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if t != 8 {
		goto j
	}
	f = e + 8
	goto a
d:
	m.StepsLeft = b
	return 0
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return D
c:
	m.StepsLeft = b
	return o
k:
	if c == 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if G == 1 {
		p = n
		goto i
	}
	o = n
	goto c
g:
	if j == 34 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	k = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = k
	m.StepsLeft = b
	return l1 + 28
m:
	k = 3
	goto n
h:
	m.StepsLeft = b
	return l1 + 56
l:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3821(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, C, e, k, l, D, c, n, o, p, E, q, h, F, G int32
	var H, I, r, f, J, K, s, L, i, N, t, O, u, P, Q, R int32
	var v, S, w, T, U, g, V, W, x, X, j, Y, y, Z, z, aa int32
	var ab, ac, A int32
	B = m.G0
	d = B - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + C
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch k - 8 {
	case 0:
		v = e
		goto c
	default:
		c = e
		n = k
	case 2:
		goto g
	}
h:
	if n == 8 {
		v = c
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 10 {
		goto i
	}
	q = c
	h = o
j:
	switch h {
	case 0:
		r = 8464064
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
	I = Fn2802(m, h)
	a = m.M
	b = m.StepsLeft
	f = I
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4553(m, 8431018, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = s
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if N == s {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	u = O - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = R
n:
	m.G0 = d + 16
	m.StepsLeft = b
	return A
c:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + S
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	g = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if V&64 != 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	x = 262
p:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Y == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Z - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = ac + 28
	goto n
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	c = l + 8
	n = D
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	q = p + 8
	h = E
	goto j
d:
	f = r
	goto a
l:
	r = 8477836
	goto d
k:
	f = 8481809
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f = H + 16
	goto a
b:
	m.StepsLeft = b
	return 0
o:
	x = 6
	goto p
}
func Fn3830(m *base.Module, l0 int32, l1 int32) int32 {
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
	if n&2 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+56)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+72)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if t&16 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if j&65280 == 0 {
		goto b
	}
	f = i
e:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
c:
	m.StepsLeft = c - 1
	o = Fn3828(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = c
		return o
	}
a:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	Fn4545(m, 8, 8494328, 0)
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
		goto e
	}
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	goto g
}
func Fn3832(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4337(m, b+56)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+72)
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
	l = Fn3828(m, l0, l1)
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
	Fn4545(m, 8, 8494328, 0)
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
func Fn3841(m *base.Module, l0 int32, l1 int32) int32 {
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
	if n&2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+56)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+72)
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
	if t == 10 {
		goto e
	}
	d = e
f:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f
	if h&65280 != 0 {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if y == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, A)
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
	if E != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	o = Fn3828(m, l0, l1)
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
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	d = u + 8
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + F
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	goto j
}
func Fn3843(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4337(m, c+56)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+72)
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
	q = Fn3828(m, l0, l1)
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
	Fn2963(m, h, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	e = 11252440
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
func Fn3921(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch u - 7 {
	case 0:
		j = c
		goto b
	default:
		i = c
	case 3:
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn3920(m, i, f, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if B == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[58]))
	if F != 0 {
		goto h
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 18 {
		goto i
	}
	if d != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if I != 1 {
		r = p
		goto d
	}
	s = p
k:
	m.StepsLeft = b - 1
	K = Fn2986(m, l0, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return K
b:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	y = Fn3919(m, x, f, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto g
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = g + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if v == 7 {
		j = h
		goto b
	}
	i = h
	goto f
a:
	m.StepsLeft = b
	return 0
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
d:
	m.StepsLeft = b
	return r
l:
	if d == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if J == 1 {
		s = q
		goto k
	}
	r = q
	goto d
i:
	if n == 34 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto n
	}
	o = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = o
	m.StepsLeft = b
	return l1 + 28
n:
	o = 3
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3925(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch v - 7 {
	case 0:
		j = c
		goto b
	default:
		i = c
	case 3:
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn3920(m, i, f, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if C == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	l = D - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[58]))
	if G != 0 {
		goto h
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 18 {
		goto i
	}
	if d != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if J != 1 {
		r = p
		goto d
	}
	s = p
k:
	m.StepsLeft = b - 1
	L = Fn2986(m, l0, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return L
b:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	z = Fn3919(m, y, f, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto g
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = g + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if w == 7 {
		j = h
		goto b
	}
	i = h
	goto f
a:
	m.StepsLeft = b
	return 0
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H
d:
	m.StepsLeft = b
	return r
l:
	if d == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if K == 1 {
		s = q
		goto k
	}
	r = q
	goto d
i:
	if n == 34 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto n
	}
	o = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = o
	m.StepsLeft = b
	return l1 + 28
n:
	o = 3
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3927(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch v - 7 {
	case 0:
		j = c
		goto b
	default:
		i = c
	case 3:
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn3920(m, i, f, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if C == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	l = D - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[58]))
	if G != 0 {
		goto h
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if n != 18 {
		goto i
	}
	if d != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if J != 1 {
		r = p
		goto d
	}
	s = p
k:
	m.StepsLeft = b - 1
	L = Fn2986(m, l0, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return L
b:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	z = Fn3919(m, y, f, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto g
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = g + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if w == 7 {
		j = h
		goto b
	}
	i = h
	goto f
a:
	m.StepsLeft = b
	return 0
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H
d:
	m.StepsLeft = b
	return r
l:
	if d == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if K == 1 {
		s = q
		goto k
	}
	r = q
	goto d
i:
	if n == 34 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto n
	}
	o = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = o
	m.StepsLeft = b
	return l1 + 28
n:
	o = 3
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3932(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn4398(m, g, i)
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
	Fn4336(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, _consts[58]))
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
	E = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if E != 1 {
		q = o
		goto d
	}
	r = o
j:
	m.StepsLeft = b - 1
	G = Fn2986(m, l0, r)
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
	F = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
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
func Fn3933(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, i, d, e, j, k, w, f, l, x, y, z, A, c, g, h int32
	var B, n, C, o, D, E, F, G, p, H, q, r, I, s, J, t int32
	var u, K, L int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + v
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + d
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if j == 10 {
		goto e
	}
	f = j
	l = e
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if x != f {
		goto g
	}
	if uint32(f) < 4 {
		goto h
	}
	m.StepsLeft = b - 1
	y = Fn4398(m, i, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = y
	g = A
b:
	h = l0 + g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if B == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	o = C - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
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
c:
	F = *(*int32)(unsafe.Add(a, _consts[58]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if I != 1 {
		t = r
		goto d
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
e:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	f = w
	l = k + 8
	goto f
g:
	c = 0
	g = d
	goto b
h:
	c = 1
	g = d
	goto b
a:
	m.StepsLeft = b
	return 0
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
d:
	m.StepsLeft = b
	return t
m:
	if c == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if J == 1 {
		u = s
		goto l
	}
	t = s
	goto d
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
func Fn3936(m *base.Module, l0 int32, l1 int32) int32 {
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
	if h == 10 {
		goto e
	}
	j = d
	k = h
f:
	l = k & 255
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if l != y {
		goto g
	}
	if uint32(l) < 4 {
		goto h
	}
	m.StepsLeft = b - 1
	z = Fn4398(m, j, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = B
	c = z
b:
	g = l0 + f
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if C == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	p = D - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4336(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[58]))
	if G != 0 {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q != 18 {
		goto j
	}
	if c != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if J != 1 {
		u = s
		goto d
	}
	v = s
l:
	m.StepsLeft = b - 1
	L = Fn2986(m, l0, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return L
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	k = x
	goto f
g:
	f = e
	c = 0
	goto b
h:
	f = e
	c = 1
	goto b
a:
	m.StepsLeft = b
	return 0
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H
d:
	m.StepsLeft = b
	return u
m:
	if c == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	K = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if K == 1 {
		v = t
		goto l
	}
	u = t
	goto d
j:
	if q == 34 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = r
	m.StepsLeft = b
	return l1 + 28
o:
	r = 3
	goto p
k:
	m.StepsLeft = b
	return l1 + 56
n:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3938(m *base.Module, l0 int32, l1 int32) int32 {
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
	if s == 10 {
		goto e
	}
	f = e
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if i != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2963(m, h, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 11252440
b:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j != w {
		c = 0
		goto c
	}
	if uint32(j) < 4 {
		c = 1
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn4398(m, f, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
c:
	z = *(*int32)(unsafe.Add(a, _consts[58]))
	if z != 0 {
		goto h
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if C != 1 {
		p = n
		goto d
	}
	q = n
k:
	m.StepsLeft = b - 1
	E = Fn2986(m, l0, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return E
e:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	f = t + 8
	goto f
g:
	if i != 10 {
		d = g
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	d = u + 8
	goto b
a:
	m.StepsLeft = b
	return 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A
d:
	m.StepsLeft = b
	return p
l:
	if c == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if D == 1 {
		q = o
		goto k
	}
	p = o
	goto d
i:
	if k == 34 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto n
	}
	l = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = l
	m.StepsLeft = b
	return l1 + 28
n:
	l = 3
	goto o
j:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4066(m *base.Module, l0 int32, l1 int32) int32 {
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
	if x == 7 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3486(m, g, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = P
h:
	m.StepsLeft = b
	return v + 28
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2947(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3482(m, g, f, 14, l1, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if y != 4 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z&4 != 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = n + (D|c)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == -1 {
		goto l
	}
	h = p + n
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if c == E {
		goto m
	}
n:
	o = h + 12
	goto k
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q&65280 == 0 {
		i = e
		goto e
	}
	if q&255 == 10 {
		goto o
	}
	k = e
p:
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
	goto h
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(A) <= uint32(c) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = B + c<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if C != 0 {
		e = l
		goto d
	}
	goto b
q:
	if j == 0 {
		goto b
	}
	e = j
	goto d
f:
	goto q
l:
	j = 0
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if F == 0 {
		j = h
		goto f
	}
	goto n
o:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = r + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if G == 0 {
		i = s
		goto e
	}
	k = s
	goto p
a:
	m.StepsLeft = b
	return 0
}
func Fn4084(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4171(m, c+32)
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
	if w&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	C = Fn4173(m, k, c+44, c+40, 0)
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
	Fn4553(m, 8478991, c+16)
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
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		e = g
		goto b
	}
	if o&128 != 0 {
		r = g
		goto c
	}
	q = g
e:
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = q
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn6156(m, d)
	a = m.M
	b = m.StepsLeft
	e = r
	goto b
d:
	m.StepsLeft = b - 1
	x = Fn4173(m, k, c+44, c+40, 0)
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
	Fn4553(m, 8478835, c)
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
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		e = f
		goto b
	}
	if l&128 == 0 {
		q = f
		goto e
	}
	r = f
	goto c
}
func Fn4166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[120]))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	W = *(*int32)(unsafe.Add(a, _consts[133]))
	B = base.B2i32(V&4 == 0) | int32(uint32(W&32768)>>15)
	if B != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	m.StepsLeft = b - 1
	C = Fn4452(m, A, z, f)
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
	r = Fn2511(m, e, l2, L)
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
	s = *(*int32)(unsafe.Add(a, _consts[120]))
	if B != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	ay = Fn4472(m, s, c)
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
	X = Fn4469(m, A, l0, z)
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
	D = *(*int32)(unsafe.Add(a, _consts[120]))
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
	ag = Fn6131(m, h+16, d+16, H)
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
	Fn2816(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
p:
	m.StepsLeft = b - 1
	ab = Fn4509(m, d)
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
	Fn2527(m, e, L)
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
	Fn2527(m, r, am)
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
	at = Fn6131(m, j+16, c+16, Q)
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
	au = *(*int32)(unsafe.Add(a, _consts[120]))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aw = Fn4469(m, au, T, av)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
t:
	m.StepsLeft = b - 1
	ao = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = ap
	goto u
h:
	T = 0
	goto w
}
func Fn4173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, w, x, f, y, z, d, g, k, c, A, B, l, n, o int32
	var p, q, h, r, s, C, t, D, u, v, i int32
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + 16
	if l3 == 0 {
		i = j
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = x
f:
	u = t
	v = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	i = v
a:
	m.StepsLeft = b
	return i
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l3 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = D
	v = -1
	goto g
i:
	f = l0 + 16
	if 3 <= uint32(e) {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8487452, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto b
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if w == 0 {
		goto i
	}
	goto e
l:
	d = l0 + 17
	g = e - 2
	m.StepsLeft = b - 1
	k = Fn6130(m, d, 0, g)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto m
	}
	c = g
n:
	if uint32(c) < uint32(g) {
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn4545(m, 8, 8487423, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	goto b
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if y != 0 {
		goto l
	}
	goto k
c:
	m.StepsLeft = b
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	l = 0
	n = c + d + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = o - c - 2
	m.StepsLeft = b - 1
	q = Fn6130(m, n, l, p)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto r
	}
	h = p
s:
	if h+c+2 != o {
		goto t
	}
	r = 0
u:
	s = r + c
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + s + 2
	if l3 == 0 {
		i = l
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = C - s - 2
	goto f
m:
	c = k - d
	goto n
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+f+1))))
	if A == 0 {
		goto q
	}
	goto p
r:
	h = q - n
	goto s
t:
	r = h + 1
	goto u
h:
	m.StepsLeft = b
	return -1
}
func Fn4188(m *base.Module, l0 int32) int32 {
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
	o = Fn4410(m, v, 0, e+8)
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
func Fn4239(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, j, q, r, g, k, s, e, c, h, d, t, u, v, w, l int32
	var x, y, z, A, n, B, C, D, f, E, F, o, G, H, i int32
	_ = p
	p = 11252060
	j = *(*int32)(unsafe.Add(a, _consts[134]))
	if j <= 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[135]))
	r = *(*int32)(unsafe.Add(a, _consts[136]))
	g = q + r*(j-1)
g:
	if g == 0 {
		goto c
	}
	k = l1 + 8
	s = *(*int32)(unsafe.Add(a, _consts[135]))
	e = l0
	c = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) <= uint32(c) {
		goto i
	}
j:
	m.StepsLeft = b
	return base.B2i32(e == 0)
c:
	m.StepsLeft = b
	return 1
f:
	g = 0
	goto g
b:
	e = i
	c = c - 12
	goto h
d:
	if e < 2 {
		goto c
	}
	if h != 0 {
		goto k
	}
l:
	i = e - 1
	goto b
i:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch h - 159 {
	case 0:
		goto m
	case 1, 2:
		goto d
	case 3:
		goto n
	default:
	}
	if h != 62 {
		goto d
	}
	goto j
m:
	m.StepsLeft = b - 1
	n = Fn4183(m)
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
n:
	m.StepsLeft = b - 1
	d = Fn4183(m)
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
	if l == 1 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
e:
	A = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	i = e
	goto b
a:
	m.StepsLeft = b
	return 0
o:
	m.StepsLeft = b - 1
	x = Fn4184(m, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	goto e
k:
	m.StepsLeft = b - 1
	f = Fn4183(m)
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
	goto l
}
func Fn4325(m *base.Module) {
	a := m.StepsLeft
	b := m.M
	var n, h, e, o, p, c, f, i, q, r, s, d, x, j, g, k int32
	var t, u, y, l, v, z, w int32
	n = *(*int32)(unsafe.Add(b, _consts[137]))
	h = *(*int32)(unsafe.Add(b, _consts[138]))
	if n != h+1 {
		goto b
	}
c:
	m.StepsLeft = a
	return
b:
	if h != 0 {
		goto d
	}
	w = 1
e:
	*(*int32)(unsafe.Add(b, _consts[137])) = w
	*(*int32)(unsafe.Add(b, _consts[139])) = 0
	goto c
d:
	e = *(*int32)(unsafe.Add(b, _consts[140]))
	o = 2
	p = 4
	c = e + p
	f = e + n<<(uint(o)%32) - p
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(f) {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(b, _consts[138]))
	w = z + 1
	goto e
f:
	i = c - 4
	q = c + (-4 - e)
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = q + r
	d = i + r
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	if x&3 != 1 {
		i = d
		q = s
		goto h
	}
	j = f
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = j - 4
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	if k&3 == 1 {
		j = g
		goto i
	}
	t = g + 4
	if uint32(t) <= uint32(d) {
		c = d
		f = t
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = k
	u = k & -4
	y = *(*int32)(unsafe.Add(b, uint32(u)+4))
	l = s >> 2
	if 524288 <= uint32(l) {
		goto j
	}
	v = l
k:
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = y&-1073740801 + v<<10
	if uint32(e+h<<(uint(o)%32)) < uint32(g) {
		c = i + 8
		f = g
		goto a
	}
	goto g
j:
	v = l&524287 | 524288
	goto k
}
func Fn4355(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, w, l, n, f, h, o, p, x, i, y, z, g, q, j int32
	var r, s, A, k, e, d, B, t, C, u int32
	v = m.G0
	c = v - 16
	m.G0 = c
	if uint32(l0) <= 9 {
		goto a
	}
	l = c + 15
	if l0 < 0 {
		goto b
	}
	z = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(z)
	g = l0
	q = l
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = q - 1
	r = 10
	s = base.I32_div_u_s(g, r)
	A = g - s*r | 48
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(A)
	if 9 < uint32(g) {
		g = s
		q = j
		goto c
	}
	k = j
d:
	e = l - k
	m.StepsLeft = a - 1
	d = Fn4609(m, e&-8+24)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = 1
	t = d + 16
	if e != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 534
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(e+t))) = uint8(C)
	u = d
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return u
a:
	w = *(*int32)(unsafe.Add(b, uint32(l0<<2)+uint32(_consts[141])))
	u = w
	goto h
b:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(n)
	f = n - l0
	h = c + 14
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = 10
	p = base.I32_div_u_s(f, o)
	x = f - p*o | 48
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(x)
	i = h - 1
	if 9 < uint32(f) {
		f = p
		h = i
		goto i
	}
	y = 45
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(y)
	k = i
	goto d
e:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, t, k, e)
	goto g
}
func Fn4360(m *base.Module, l0 int32) float64 {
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
	E = Fn92(m, o+16, 0)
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
	z = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8430646, d)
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
func Fn4372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, e, f, b, g, p, c, h, i, q, j, d int32
	var k, r, s, l float64
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	e = n | o<<4&240
	switch e - 68 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	switch e - 84 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		d = 2
	}
c:
	return d
b:
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	d = 0
	goto c
a:
	j = 5
	goto d
f:
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(l, float64(0)) != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(q), l)
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i == 0 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(s, base.F64_convert_i32_s(i))
	goto a
h:
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(k, float64(0)) != 0 {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(r, k)
	goto a
e:
	f = 1
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch b + f {
	case 0:
		goto i
	case 1:
		d = f
		goto c
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = p
j:
	h = base.I32_div_s(c, b)
	if c == h*b {
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(c), base.F64_convert_i32_s(b))
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != -2147483648 {
		c = g
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4746794007248502784
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	j = 4
	goto d
}
func Fn4396(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, e, f, n, o, p, g, q, r, s, t int32
	var u, v, w, x, y, z, A, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch j - 1 {
	case 0, 1:
		goto d
	case 2:
		goto e
	default:
		h = l0
	case 5:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
a:
	h = l1
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+72))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, g, l1, 19)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == -1 {
		goto j
	}
k:
	z = *(*int32)(unsafe.Add(a, _consts[58]))
	if z == 0 {
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	goto a
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if k < 58 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
m:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = 0
	m.StepsLeft = b - 1
	f = Fn4343(m, d+16, l, l1, l1, 1, e, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	if f != 0 {
		goto a
	}
	goto n
b:
	m.StepsLeft = b
	return 0
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8430646, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto k
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&254 == 4 {
		goto a
	}
	goto c
	goto c
}
func Fn4461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, d, G, H, I, J, K, L, N, O, e, p, P, i, q int32
	var Q, r, j, R, k, s, S, t, l, T, n, u, U, v, w, V int32
	var x, o, y, W, X, Y, Z, aa, z, A, ab, B, ac, ad, ae, af int32
	var ag, ah, C, f, D, ai, E, g, aj, ak, al, F, am, an, ao int32
	var ap int64
	c = l1
	h = l2
	d = 5381
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 8 <= uint32(h) {
		goto j
	}
	switch h - 1 {
	case 0:
		goto k
	case 1:
		n = c
		u = d
		goto b
	case 2:
		goto l
	case 3:
		k = c
		s = d
		goto c
	case 4:
		goto m
	case 5:
		i = c
		q = d
		goto d
	case 6:
		goto n
	default:
		x = d
	}
o:
	o = x | -2147483648
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y&12 != 0 {
		goto p
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Y) < uint32(Z) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4456(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + A
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + A
	B = l2&-8 + 24
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ad&128 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	ag = Fn4609(m, B)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = 22
	f = ag
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	D = f + 16
	if l2 != 0 {
		goto t
	}
u:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+D))) = uint8(ai)
	E = z * 24
	g = ac + E
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj & -17
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = (al | o) << 2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(F+am)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ao+F))) = E
	m.StepsLeft = b
	return
j:
	G = int32(*(*int8)(unsafe.Add(a, uint32(c+7))))
	H = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	I = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	J = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	K = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	L = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	O = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	e = 33
	p = 8
	c = c + p
	h = h - p
	d = G + (H+(I+(J+(K+(L+(N+(O+d*e)*e)*e)*e)*e)*e)*e)*e
	goto i
f:
	V = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	x = V + v*33
	goto o
b:
	U = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	v = U + u*33
	w = n + 1
	goto f
g:
	T = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	u = T + t*33
	goto b
c:
	S = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	t = S + s*33
	l = k + 1
	goto g
h:
	R = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	s = R + r*33
	goto c
d:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	r = Q + q*33
	j = i + 1
	goto h
n:
	P = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	i = c + 1
	q = P + d*33
	goto d
k:
	v = d
	w = c
	goto f
l:
	t = d
	l = c
	goto g
m:
	r = d
	j = c
	goto h
p:
	if y&8 != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
v:
	m.StepsLeft = b - 1
	Fn4435(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	ae = Fn4614(m, B)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = 150
	f = ae
	goto s
t:
	base.MemoryCopy(m, D, l1, l2)
	goto u
}
func Fn4470(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, h, i, j, k, l, v, w, c, f, x, n, o, y int32
	var z, g, e, A, p, q, r, s, B, C, D, E int32
	var F int64
	t = m.G0
	d = t - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u - h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = i - h
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = 24
	v = base.I32_div_u_s((l1-k)>>4*l, l)
	if j != v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = j
	f = i<<4 + k - 24
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	if c == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if x == 0 {
		c = c - 1
		f = f - 16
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
	if w&16711680 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[144]))
	z = *(*int32)(unsafe.Add(a, _consts[145]))
	g = y * 12
	e = z
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if l0 == A {
		goto g
	}
h:
	s = 12
	g = g - s
	e = e + s
	goto f
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if B != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
j:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	o = n
	goto e
g:
	p = e + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(q) < uint32(c) {
		goto k
	}
	r = c
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	goto h
k:
	r = q
	goto l
i:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto j
	}
	m.StepsLeft = b
	return
}
func Fn4492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, h, t, q, f, i, u, v, g, j, w, x, e, k, l int32
	var r, y, z, n, o, s, A, B, p int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	if uint32(d) < uint32(c) {
		goto e
	}
	h = d
f:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = t & 4
	if q != 0 {
		goto g
	}
	g = d
	j = d*24 + 8
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == h {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w+j))))
	if x != 0 {
		e = g
		goto b
	}
	g = g + 1
	j = j + 24
	goto h
e:
	h = c
	goto f
a:
	m.StepsLeft = a
	return -1
b:
	if uint32(c) <= uint32(e) {
		goto a
	}
	if q != 0 {
		goto i
	}
	n = e
	o = e*24 + 32
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == c-1 {
		goto c
	}
	s = n + 1
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(A+o))))
	if B == 0 {
		n = s
		o = o + 24
		goto j
	}
	p = s
d:
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
	m.StepsLeft = a
	return 0
g:
	f = d
	i = d<<4 | 8
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == h {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(u+i))))
	if v != 0 {
		e = f
		goto b
	}
	f = f + 1
	i = i + 16
	goto k
c:
	p = c
	goto d
i:
	k = e
	l = e<<4 + 24
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == c-1 {
		goto c
	}
	r = k + 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y+l))))
	if z == 0 {
		k = r
		l = l + 16
		goto l
	}
	p = r
	goto d
}
func Fn4516(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, f, A, p, B, C, D, g, q, E, r, s, h, F, d, i int32
	var G, j, k, l, t, u, v, n, w, o, x, H, y, I, J, K int32
	var L, c, N, O, P, e int32
	_ = O
	z = m.G0
	f = z - 16
	m.G0 = f
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if A&64 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == 0 {
		goto f
	}
	g = p
g:
	q = *(*int32)(unsafe.Add(a, _consts[146]))
	E = *(*int32)(unsafe.Add(a, _consts[147]))
	r = q + (E|g)<<2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto i
	}
	h = s + q
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if F != g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != G {
		goto c
	}
	j = 0
	if i == j {
		o = j
		goto d
	}
	k = d + 16
	l = l0 + 16
	t = i
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if u == v {
		goto k
	}
	o = u - v
d:
	if o == 0 {
		goto l
	}
c:
	r = h + 12
	goto h
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
e:
	e = l0
	goto a
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	C = Fn4510(m, l0+16, B)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = D
	goto g
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(J) < 2 {
		goto m
	}
	m.StepsLeft = b - 1
	K = Fn4518(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	c = K
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N | 320
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	m.StepsLeft = b - 1
	O = Fn4455(m, 11253844, c, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	e = c
	goto a
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x&64 != 0 {
		e = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = H - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	if y != 0 {
		e = d
		goto a
	}
	if x&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4610(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	e = d
	goto a
k:
	n = 1
	w = t - n
	if w != 0 {
		k = k + n
		l = l + n
		t = w
		goto j
	}
	o = j
	goto d
o:
	m.StepsLeft = b - 1
	Fn6156(m, l0)
	a = m.M
	b = m.StepsLeft
	e = d
	goto a
b:
	m.StepsLeft = b
	return 0
m:
	c = l0
	goto n
}
func Fn4574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, x, k, l, n, o, h, i, p, q, r, j, d, s, t int32
	var u, e, f, y, v, w int32
	g = *(*int32)(unsafe.Add(b, uint32(l1<<2)+uint32(_consts[148])))
	m.StepsLeft = a - 1
	c = Fn4602(m, l0, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		m.StepsLeft = a
		return 0
	}
	if c != 0 {
		k = c & -2097152
		l = int32(uint32(c)>>12) & 511
		*(*int32)(unsafe.Add(b, uint32(k|l<<2)+416)) = l1 | -2147483648
		if int32(1)<<(uint(l1)%32)&1072889856 != 0 {
			n = 2
			if uint32(g) <= uint32(n) {
				o = n
			} else {
				o = g
			}
			h = l<<2 + k + 420
			i = 65536
			p = o - 1
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				*(*int32)(unsafe.Add(b, uint32(h))) = i | (l1 | -1073741824)
				q = p - 1
				if q != 0 {
					h = h + 4
					i = i + 65536
					p = q
					continue
				}
				break
				break
			}
		} else {
		}
		r = 2
		j = l1 << (uint(r) % 32)
		d = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[149])))
		s = c + d
		*(*int32)(unsafe.Add(b, uint32(l0+j)+20)) = s
		t = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[150])))
		u = 1
		e = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = e + (c + d<<(uint(u)%32))
			*(*int32)(unsafe.Add(b, uint32(e+s))) = f
			y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
			v = 16711935
			*(*int32)(unsafe.Add(b, uint32(f-4))) = y ^ (base.I32_rotr(f, int32(24))&v | base.I32_rotr(f&v, int32(8)))
			w = d + e
			if d*(t-r) != w {
				e = w
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(b, uint32(c+d*(t-u)))) = 0
	} else {
	}
	m.StepsLeft = a
	return c
}
func Fn4609(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, t, u, v, w, j, d, f, k, g, l, n, x, h, o, p int32
	var q, e, i, y, z, r, s, A, B, C, D, E, F, G int32
	c = *(*int32)(unsafe.Add(b, _consts[151]))
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	if t != 0 {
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
	E = Fn4576(m, c, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return E
b:
	u = *(*int32)(unsafe.Add(b, uint32(c)+200))
	m.StepsLeft = a - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return v
	}
a:
	m.StepsLeft = a
	return 0
c:
	d = j
	goto d
g:
	m.StepsLeft = a - 1
	Fn4566(m, 8501855)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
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
	n = *(*int32)(unsafe.Add(b, uint32(l)+uint32(_consts[149])))
	x = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = n + x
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
	A = Fn4574(m, c, g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return A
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
	y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	z = *(*int32)(unsafe.Add(b, uint32(e+n-4)))
	r = y ^ z
	s = 16711935
	if i != base.I32_rotr(r&s, int32(8))|base.I32_rotr(r, int32(24))&s {
		goto g
	}
	goto n
f:
	m.StepsLeft = a - 1
	C = Fn4575(m, c, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return C
}
func Fn4627(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, s, t, u, v, w, x, h, i, j, k, l, y, f, n int32
	var z, e, g, A, B, C, o, p, D, E, q, r int32
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[151]))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 0 {
		goto e
	}
	h = d
	i = d
	j = d
	k = d
	l = d
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if y != 1 {
		goto a
	}
	f = d
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f == 30 {
		goto a
	}
	n = f << 2
	z = *(*int32)(unsafe.Add(a, uint32(n+(b+20))))
	e = z
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		e = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[149])))
	C = *(*int32)(unsafe.Add(a, uint32(e+B-4)))
	o = A ^ C
	p = 16711935
	if g == base.I32_rotr(o&p, int32(8))|base.I32_rotr(o, int32(24))&p {
		e = g
		goto b
	}
	m.StepsLeft = c - 1
	Fn4566(m, 8501855)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+216))
	u = *(*int32)(unsafe.Add(a, uint32(b)+212))
	v = *(*int32)(unsafe.Add(a, uint32(b)+200))
	w = *(*int32)(unsafe.Add(a, uint32(b)+204))
	x = *(*int32)(unsafe.Add(a, uint32(b)+208))
	h = x
	i = v
	j = w
	k = t
	l = u
	goto f
a:
	m.StepsLeft = c - 1
	Fn4569(m, b, l0, l1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if l0 == 0 {
		goto i
	}
j:
	m.StepsLeft = c
	return
h:
	f = f + 1
	goto g
c:
	m.StepsLeft = c
	return
i:
	if h|j == 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i
	r = 1
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	goto j
k:
	q = 0
	if i == q {
		r = q
		goto l
	}
	goto d
	goto d
}
func Fn4630(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, d, h, s, i, t, u, j, v, e, w, k, f, x, l int32
	var n, o, g, y, p, z, q, A, B, C int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[151]))
	if l0 == c {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	d = l0 - r
	m.StepsLeft = b - 1
	h = Fn4582(m, c, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+222)))
	if base.B2i32(h == i)|base.B2i32(t != 1) == i {
		goto c
	}
d:
	j = d & 2097151
	if j == 0 {
		goto e
	}
	e = d & -2097152
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w != c {
		goto f
	}
	k = int32(uint32(j) >> 12)
	f = *(*int32)(unsafe.Add(a, uint32(e|k<<2)+416))
	if f < 0 {
		goto g
	}
	if d&4095 != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = f & 1023
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z - q<<12
	m.StepsLeft = b - 1
	Fn4578(m, c, e, k, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
c:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+223)))
	base.MemoryFill(m, d, u, h)
	goto d
e:
	m.StepsLeft = b - 1
	Fn4577(m, c, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = f << 2 & 124
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x - n
	o = c + l
	g = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = 16711935
	*(*int32)(unsafe.Add(a, uint32(d+n-4))) = y ^ (base.I32_rotr(g, int32(24))&p | base.I32_rotr(g&p, int32(8)))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = d
	m.StepsLeft = b
	return
}
func Fn4640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, r, s, t, u, f, v, w, x, y, g, z, A, h int32
	var d, B, j, e int32
	var C, D, E, F, k, i, l, n, o int64
	p = m.G0
	c = p - 192
	m.G0 = c
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q == 0 {
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(b, _consts[152]))
	h = l1
	d = l2
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto f
	}
	m.G0 = c + 192
	m.StepsLeft = a
	return
c:
	r = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+139)) = uint8(r)
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c)+139)))
	if s != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn900(m, c+160, 32, c, 128)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	C = *(*int64)(unsafe.Add(b, uint32(c)+184))
	i = C
h:
	l = *(*int64)(unsafe.Add(b, uint32(c)+176))
	n = *(*int64)(unsafe.Add(b, uint32(c)+160))
	o = *(*int64)(unsafe.Add(b, uint32(c)+168))
	if l|(n|o)|i == 0 {
		goto g
	}
	g = l0 + 8
	*(*int64)(unsafe.Add(b, uint32(g)+24)) = i
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = l
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = o
	*(*int64)(unsafe.Add(b, uint32(g))) = n
	z = 1
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(z)
	goto d
b:
	f = c + 139
	m.StepsLeft = a - 1
	D = Fn1134(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+160)) = D
	m.StepsLeft = a - 1
	E = Fn1134(m, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+168)) = E
	m.StepsLeft = a - 1
	F = Fn1134(m, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(c)+176)) = F
	m.StepsLeft = a - 1
	k = Fn1134(m, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		*(*int64)(unsafe.Add(b, uint32(c)+184)) = k
		i = k
		goto h
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, c, l0+8)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 8
	if uint32(j) <= uint32(d) {
		goto i
	}
	e = d
j:
	if e != 0 {
		goto k
	}
l:
	h = e + h
	d = d - e
	goto e
i:
	e = j
	goto j
k:
	base.MemoryCopy(m, h, c, e)
	goto l
}
func Fn4672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var b, e, z, k, s, t, u, l, i, n, o, A, c, d, v, w int32
	var p, q, x, y, f, g, h, r int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = b
	if base.B2i32(l2 < b)|base.B2i32(uint32(l1) <= uint32(e)) == b {
		goto e
	}
	t = e
	u = 0
f:
	l = l3
	i = t
	n = u
	o = b
b:
	if uint32(l1) <= uint32(i) {
		r = b
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 9 < uint32((A-48)&255) {
		r = b
		goto c
	}
	c = i
	d = b
g:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	if uint32(l1) <= uint32(c) {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 9 < uint32((v-48)&255) {
		goto d
	}
	w = c + 1
	p = d*10 + v - 48
	if uint32(p) <= uint32(l) {
		c = w
		d = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = l4
	f = w
	g = p
	h = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	r = h
c:
	m.StepsLeft = j
	return r
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch z - 43 {
	case 0:
		goto h
	default:
		l = l3
		i = e
		n = b
		o = b
		goto b
	case 2:
	}
	s = 1
	t = e + s
	u = s
	goto f
h:
	k = 1
	l = l3 - l2
	i = e + k
	n = k
	o = k
	goto b
d:
	q = 1
	x = 0
	if base.B2i32(n == x)|base.B2i32(l2 < x) != 0 {
		f = c
		g = d
		h = q
		goto a
	}
	if d == 0 {
		goto i
	}
	if o != 0 {
		goto j
	}
	if l2 < d {
		goto k
	}
	f = c
	g = l2 - d + 1
	h = q
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 126
	y = 0
	f = c
	g = y
	h = y
	goto a
j:
	f = c
	g = l2 + d
	h = q
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 115
	f = c
	g = d
	h = 0
	goto a
}
func Fn4688(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var a, d, e, i, j, f, g, k, l, n, o, p, q, r, s, h int32
	var t, u, v, w int32
	a = l0
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch d - 118 {
	case 0, 27, 28, 29, 30, 31, 32:
		goto c
	case 1:
		goto d
	case 2, 3, 4, 5, 6, 7, 8, 9, 13, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 33, 34, 35, 37, 39, 41, 43, 45, 46, 47, 48, 50:
		goto b
	case 10, 11, 12, 14:
		goto e
	case 21, 26:
		goto f
	case 36, 38, 40, 42, 44:
		goto g
	case 49:
		goto h
	case 51, 52:
		goto i
	default:
	}
	if 2 <= uint32(d-4) {
		goto b
	}
i:
	if l1 == 0 {
		goto b
	}
c:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[153]))))
	a = a + w
	goto a
j:
	m.StepsLeft = c
	return a
b:
	goto j
g:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[153]))))
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	a = u + (a + v)
	goto a
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	if q != 149 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	h = r + (a + s<<8)
	t = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if t != 121 {
		goto b
	}
	a = h + 3
	goto a
h:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	a = o + (a + p<<8) + 4
	goto a
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+6)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+5)))
	a = l + (a + n<<8)
	goto a
e:
	if l1 == 0 {
		goto b
	}
	e = a
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	f = i + (e + j<<8)
	g = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if g == 120 {
		e = f
		goto k
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[153]))))
	a = f + k
	goto a
}
func Fn4690(m *base.Module, l0 int32, l1 int32) int32 {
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
	switch i - 32768 {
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
	if f < 0 {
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
	if 63 < uint32(l) {
		goto l
	}
	q = int32(*(*uint8)(unsafe.Add(h, uint32(l)+uint32(_consts[154]))))
	n = c + q<<2
	o = d
	goto k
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
	if b == 0 {
		goto m
	}
	c = a
	d = b - 1
	goto a
d:
	if l1|b != 0 {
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
	if 2 <= uint32(k-27) {
		goto n
	}
	c = a + 8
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
	if 1 < uint32(k-15) {
		c = a
		d = b
		goto a
	}
	c = a + 4
	d = b
	goto a
m:
	m.StepsLeft = e
	return a
l:
	m.StepsLeft = e
	return 0
}
func Fn4707(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var ag, i, B, ah, C, d, b, ai, g, aj, ak, al, am, an, D, ao int32
	var E, ap, F, aq, G, ar, H, I, as, at, au, av, aw, ax, J, j int32
	var e, c, ay, h, az, aA, aB, aC, aD, K, aE, L, aF, N, aG, O int32
	var aH, P, Q, aI, aJ, aK, aL, aM, aN, R, k, p, aO, S, aP, T int32
	var aQ, w, l, aR, aS, q, aT, t, aU, u, aV, v, aW, x, n, U int32
	var V, W, X, y, Y, Z, aa, z, ab, ac, aX, r, o, s, aY, ad int32
	var aZ, a0, a1, A, ae, af int32
	ag = m.G0
	i = ag - 16
	m.G0 = i
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B == 0 {
		goto k
	}
	ae = B
l:
	m.G0 = i + 16
	m.StepsLeft = f
	return ae
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = i + 8
	if 0|b == C {
		goto m
	}
	if d == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if ai != 1346589253 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if g&1 == 0 {
		goto p
	}
	switch int32(19) {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8:
		goto y
	case 9:
		goto z
	case 10:
		goto A
	case 11:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	case 16:
		goto G
	case 17:
		goto H
	case 18:
		goto I
	case 19:
		goto J
	case 20:
		goto K
	case 21:
		goto L
	case 22:
		goto M
	case 23:
		goto N
	case 24:
		goto O
	case 25:
		goto P
	case 26:
		goto Q
	default:
		J = -34
	}
R:
	j = J
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = i + 12
	if 0|c == 0 {
		goto S
	}
	if e == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if ay != 1346589253 {
		goto U
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if h&1 == 0 {
		goto V
	}
	switch int32(18) {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 7:
		goto ad
	case 8:
		goto ae
	case 9:
		goto af
	case 10:
		goto ag
	case 11:
		goto ah
	case 12:
		goto ai
	case 13:
		goto aj
	case 14:
		goto ak
	case 15:
		goto al
	case 16:
		goto am
	case 17:
		goto an
	case 18:
		goto ao
	case 19:
		goto ap
	case 20:
		goto aq
	case 21:
		goto ar
	case 22:
		goto as
	case 23:
		goto at
	case 24:
		goto au
	case 25:
		goto av
	case 26:
		goto aw
	default:
		R = -34
	}
ax:
	k = R
d:
	p = 0
	aO = base.B2i32(j < p)
	if base.B2i32(aO == p)&base.B2i32(p <= k) == p {
		goto ay
	}
	m.StepsLeft = f - 1
	T = Fn4618(m, ah+1, 4)
	a = m.M
	f = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto g
	}
	w = l0
az:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if w == 0 {
		A = T
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	q = l + 2
	if q&3 == 0 {
		n = q
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aT == 0 {
		goto aA
	}
	af = 3
	t = l + af
	if t&af == 0 {
		n = t
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aU == 0 {
		r = t
		goto f
	}
	u = l + 4
	if u&3 == 0 {
		n = u
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aV == 0 {
		r = u
		goto f
	}
	v = l + 5
	if v&3 == 0 {
		n = v
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aW == 0 {
		r = v
		goto f
	}
	x = l + 6
	if x&3 != 0 {
		r = x
		goto f
	}
	n = x
e:
	U = n - 5
	V = n - 4
aB:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	W = 4
	X = U + W
	y = V + W
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = -2139062144
	if (16843008-Y|Y)&Z == Z {
		U = X
		V = y
		goto aB
	}
	aa = X
	z = y
aC:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	ab = 1
	ac = aa + ab
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aX != 0 {
		aa = ac
		z = z + ab
		goto aC
	}
	r = ac
f:
	o = r - q
aD:
	m.StepsLeft = f - 1
	s = Fn4609(m, o&-8+24)
	a = m.M
	f = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	ad = s + 16
	if o != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(T+aR<<10+aS<<2))) = s
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(o+ad))) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a0 + a1
	w = w - 1
	goto az
m:
	j = 4
	goto c
n:
	j = -51
	goto c
o:
	j = -31
	goto c
p:
	j = -32
	goto c
h:
	j = -55
	goto c
a:
	J = 0
	goto R
M:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	goto a
K:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+98)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 112
	goto a
H:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d)+110)))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	goto a
I:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d)+108)))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	goto a
G:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(d)+102)))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	goto a
F:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d)+100)))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	goto a
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I == -1 {
		goto h
	}
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>13) & 1
	goto a
B:
	if g&128 != 0 {
		goto aG
	}
	H = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>7) & 1
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>10) & 1
	goto a
P:
	G = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G == -1 {
		goto h
	}
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>11) & 1
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(g)>>22) & 1
	goto a
O:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq<<3 + 88
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = (d + 20) & (g << 25 >> 31)
	goto a
v:
	if g&16 != 0 {
		goto aI
	}
	F = 0
aJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	goto a
w:
	if g&16 != 0 {
		goto aK
	}
	E = int32(uint32(g)>>8) & 2
aL:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	goto a
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	goto a
L:
	D = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != -1 {
		goto a
	}
	goto h
u:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	goto a
t:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d)+96)))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	goto a
s:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	goto a
q:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	goto a
aK:
	E = 1
	goto aL
aI:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+88))
	F = ap
	goto aJ
aG:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+92))
	H = ar
	goto aH
S:
	k = 4
	goto d
T:
	k = -51
	goto d
U:
	k = -31
	goto d
V:
	k = -32
	goto d
i:
	k = -55
	goto d
b:
	R = 0
	goto ax
as:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	goto b
aq:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+98)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 112
	goto b
an:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+110)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	goto b
ao:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+108)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	goto b
am:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+102)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	goto b
al:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(e)+100)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	goto b
ak:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q == -1 {
		goto i
	}
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>13) & 1
	goto b
ah:
	if h&128 != 0 {
		goto aM
	}
	P = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>7) & 1
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>10) & 1
	goto b
av:
	O = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == -1 {
		goto i
	}
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>11) & 1
	goto b
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(h)>>22) & 1
	goto b
au:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aG<<3 + 88
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = (e + 20) & (h << 25 >> 31)
	goto b
ab:
	if h&16 != 0 {
		goto aO
	}
	N = 0
aP:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	goto b
ac:
	if h&16 != 0 {
		goto aQ
	}
	L = int32(uint32(h)>>8) & 2
aR:
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	goto b
aw:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	goto b
ar:
	K = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != -1 {
		goto b
	}
	goto i
aa:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(e)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	goto b
Z:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+96)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	goto b
Y:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+106)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	goto b
X:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	goto b
W:
	az = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	goto b
aQ:
	L = 1
	goto aR
aO:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+88))
	N = aF
	goto aP
aM:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+92))
	P = aH
	goto aN
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	ae = A
	goto l
ay:
	if j < p {
		goto aS
	}
	S = k
aT:
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	m.StepsLeft = f - 1
	Fn5906(m, 0, 2, 8513089, i)
	a = m.M
	f = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto g
	}
	A = C
	goto j
aS:
	S = j
	goto aT
g:
	m.StepsLeft = f
	return 0
aA:
	o = 0
	goto aD
aE:
	base.MemoryCopy(m, ad, q, o)
	goto aF
}
func Fn4791(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn4887(m *base.Module, l0 int32, l1 int32) {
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
func Fn4928(m *base.Module, l0 int32, l1 int32) {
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
	Fn4920(m, l1, 10374768, t-s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4920(m, l1, d+6, 10)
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
func Fn5121(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn4609(m, d&-8+24)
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
	Fn2805(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[58]))
	if i != 0 {
		goto k
	}
l:
	j = 0
	m.StepsLeft = b - 1
	Fn4551(m, j, 8408976, j)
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
	u = *(*int32)(unsafe.Add(a, _consts[155]))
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
func Fn5157(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, e, i, x, y, d, l, z, n, o, A, B, j int32
	var C, D, E, F, k, f, p, G, g, h, H, q, r, s, I, J int32
	var K, L, N, O, P, Q, t int32
	_ = P
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	e = w
	i = v * 24
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+20)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&4 != 0 {
		goto h
	}
i:
	if l1 == base.B2i32(l&16 == 0) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&16 != 0 {
		goto j
	}
	if o&512 != 0 {
		k = 0
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+28))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	k = E + (F-32)&-16
d:
	f = k
k:
	if f == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if p == 0 {
		goto a
	}
	if p == 10 {
		goto l
	}
	g = f
m:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if q&65280 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r&15 != 8 {
		goto n
	}
	s = 0
o:
	if s == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4341(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if K == 11 {
		goto q
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	P = Fn4453(m, O, y, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
a:
	t = 24
	e = e + t
	i = i - t
	goto g
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	goto r
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if z != l0 {
		goto a
	}
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(n)+32))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	j = A + B<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if C != 12 {
		k = j
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	f = D
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	g = G + 8
	goto m
n:
	s = r & 128
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	goto e
b:
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	L = Fn4107(m, c, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto c
	}
	goto f
	goto f
}
func Fn5256(m *base.Module, l0 int32, l1 int32) {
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
	if l != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(o-16)))
	if f == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if i == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if s&2 != 0 {
		goto g
	}
	if e == 0 {
		goto c
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if u&33554431 == 0 {
		goto i
	}
	z = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	m.StepsLeft = b - 1
	Fn5078(m, c+16, l1, 1)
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
d:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, _consts[58]))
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
	q = *(*int32)(unsafe.Add(a, _consts[155]))
	if p == q {
		goto a
	}
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
c:
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if w&33554431 == 0 {
		goto l
	}
	A = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	m.StepsLeft = b - 1
	Fn5078(m, c+8, l1, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
g:
	if e != 0 {
		goto h
	}
	y = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	m.StepsLeft = b - 1
	Fn5078(m, c+24, l1, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn5259(m *base.Module, l0 int32, l1 int32) {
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
	D = *(*int32)(unsafe.Add(a, uint32(l)+28))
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
	Fn4341(m, l1)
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
	L = Fn4107(m, l1, K)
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
	Fn2805(m)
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
	Fn4545(m, 8192, 8412761, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, _consts[58]))
	if j != 0 {
		goto p
	}
q:
	k = 0
	m.StepsLeft = b - 1
	Fn4551(m, k, 8408976, k)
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
	w = *(*int32)(unsafe.Add(a, _consts[155]))
	if v == w {
		goto e
	}
	goto q
h:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8412761, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	z = *(*int32)(unsafe.Add(a, uint32(l)+32))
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
func Fn5300(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, e, q, r, s, c, h, t, u, i, v, w, x, y, j, z int32
	var k, l, A, B, f, C, D, d, g, E, n, F, G, H, I, J int32
	var K, o int32
	_ = J
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if c == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	w = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if y&1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if j == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, uint32(z+j)))
	if k != 0 {
		goto i
	}
d:
	m.StepsLeft = b - 1
	A = Fn2839(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
e:
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d = D
	g = C * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if E == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if F&64 == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+20)))
	m.StepsLeft = b - 1
	Fn5299(m, c, G, n, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	J = Fn4466(m, I, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	o = 24
	d = d + o
	g = g - o
	goto j
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	h = *(*int32)(unsafe.Add(a, _consts[58]))
	if h != 0 {
		goto k
	}
l:
	i = 0
	m.StepsLeft = b - 1
	Fn4551(m, i, 8408976, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = *(*int32)(unsafe.Add(a, _consts[155]))
	if t == u {
		goto b
	}
	goto l
c:
	f = c + 128
	goto e
i:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		f = l
		goto e
	}
	goto d
	goto d
}
func Fn5308(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, d, f, g, s, e, t, u, h, v, w, i, j, k int32
	var l, x, y, n, z, o, A, B, C, p, D, E, F int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(r-32)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		goto b
	}
	e = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 4 {
		goto f
	}
	h = 1
	m.StepsLeft = b - 1
	v = Fn2822(m, e, c+12, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	i = e
	j = 9
	k = h
g:
	l = 0
	m.StepsLeft = b - 1
	Fn2807(m, j, k, l, l, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	if d == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+72))
	switch y {
	case 0, 3:
		goto d
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+184))
	A = *(*int32)(unsafe.Add(a, uint32(o)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	B = *(*int32)(unsafe.Add(a, _consts[157]))
	if d != B {
		goto h
	}
i:
	p = 0
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn2761(m, l1, p, D, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = l0
	F = *(*int32)(unsafe.Add(a, uint32(d)+184))
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = A
	goto c
e:
	m.StepsLeft = b - 1
	Fn2806(m, 0, 1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		i = 0
		j = f
		k = 0
		goto g
	}
a:
	m.StepsLeft = b
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	goto b
d:
	n = 0
	m.StepsLeft = b - 1
	Fn4551(m, n, 8502443, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)+180))
	*(*int32)(unsafe.Add(a, _consts[42])) = C
	goto i
}
func Fn5352(m *base.Module, l0 int32) int32 {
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
	d = Fn75(m, i)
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
	E = Fn78(m, d)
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
	L = Fn4449(m, p)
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
	n = c - -64
	q = *(*int32)(unsafe.Add(b, uint32(c)+76))
	if 1073741824 <= uint32(q) {
		goto m
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+88))
	if t != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	u = Fn2533(m, n)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	m.StepsLeft = a
	return c + 88
m:
	m.StepsLeft = a - 1
	r = Fn78(m, n)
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
	c = w + -64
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
	H = Fn2533(m, e)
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
	B = Fn4430(m)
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
func Fn5414(m *base.Module, l0 int32, l1 int32) {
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
	if o == 0 {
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
	q = *(*int32)(unsafe.Add(a, uint32(g+h*40)))
	m.StepsLeft = b - 1
	Fn241(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i - 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4337(m, s+i*40+8)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[58]))
	if u != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = 0
	m.StepsLeft = b - 1
	z = Fn256(m, x, y, f, 8459903, 11, c, c, c, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	e = 0
	m.StepsLeft = b - 1
	Fn4551(m, e, 8507004, e)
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
f:
	m.StepsLeft = b - 1
	k = Fn4611(m, g, 40)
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
	if n != 0 {
		goto i
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[58]))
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
	K = Fn256(m, I, J, l0+24, 8454075, 14, d, d, d, d)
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
	Fn5415(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = *(*int32)(unsafe.Add(a, _consts[158]))
	if v == w {
		goto b
	}
	goto h
i:
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5422(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn2837(m, u, 8568273, b)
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
	Fn4551(m, l, 8507004, l)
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
func Fn5489(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, B, h, C, r, D, E, F, G, H, I, J, k int32
	var K, s, L, N, l, t, f, n, o, O, i, u, g, P, p, q int32
	var v, w, d, j, Q, R, x, e, S, T, U, V, W int32
	_, _, _ = I, T, V
	y = m.G0
	c = y - 48
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	A = Fn2837(m, z, 8389025, c+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(h-48)))
	if C == -1 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h-39))))
	if E&1 == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if K != 0 {
		goto g
	}
	l = k
h:
	t = *(*int32)(unsafe.Add(a, uint32(h-16)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+40))
	n = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < n {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n <= 47 {
		goto i
	}
j:
	i = f + 16
	u = c + 44
	g = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	p = base.B2i32(P == 45)
	q = int32(*(*int8)(unsafe.Add(a, uint32(i+p))))
	if base.B2i32(q == 48)&base.B2i32(2 <= uint32(o)) != 0 {
		e = g
		goto a
	}
	v = o - p
	w = 10
	if base.B2i32(w < v)|base.B2i32(v == w)&base.B2i32(51 <= q) != 0 {
		e = g
		goto a
	}
	d = q - 48
	j = p + 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	if o == j {
		goto l
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+j))))
	x = (R - 48) & 255
	if 9 < uint32(x) {
		e = g
		goto a
	}
	d = d*10 + x
	j = j + 1
	goto k
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	r = 0
	m.StepsLeft = b - 1
	Fn4551(m, r, 8507004, r)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto c
f:
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 16
	H = *(*int32)(unsafe.Add(a, _consts[159]))
	m.StepsLeft = b - 1
	I = Fn2795(m, H, 0, 8559127, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto c
g:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	l = N
	goto h
d:
	m.StepsLeft = b - 1
	V = Fn4453(m, t, f, l)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto c
i:
	if n != 45 {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((O-58)&255) < 246 {
		goto d
	}
	goto j
m:
	if e == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	T = Fn4467(m, t, S, l)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto c
a:
	goto m
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Q == 45 {
		goto n
	}
	if d < 0 {
		e = g
		goto a
	}
o:
	e = 1
	goto a
n:
	if d-1 < 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0 - d
	goto o
}
func Fn5529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, s, f, t, c, g, u, h, n, d, v, w, x, y, e int32
	var z, A, o, B, C, p, D, i, q, E, F, G, H, j, I, r int32
	var J, K, L int32
	k = 0
	l = 11253624
	s = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[112])) = s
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
	h = *(*int32)(unsafe.Add(a, _consts[112]))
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
	F = *(*int32)(unsafe.Add(a, _consts[113]))
	if F == i {
		goto f
	}
	j = i
g:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	I = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = I + 16
	c = c + 40
	g = g + 1
	goto c
a:
	r = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	J = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (J - r) >> 4
	m.StepsLeft = b - 1
	K = Fn2535(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	m.StepsLeft = b
	return K
d:
	w = *(*int32)(unsafe.Add(a, _consts[113]))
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
	C = *(*int32)(unsafe.Add(a, _consts[112]))
	p = C + o
	*(*int32)(unsafe.Add(a, _consts[112])) = p
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	i = p
	q = D
	goto e
h:
	m.StepsLeft = b - 1
	Fn4333(m, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, _consts[112]))
		e = y
		goto i
	}
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn4333(m, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[112]))
	j = H
	goto g
}
func Fn5536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, c, H, I, f, J, K, L, g, N, O, P, h, Q, R int32
	var S, i, T, U, V, q, l, W, r, s, t, u, X, v, Y, Z int32
	var w, n, aa, d, e, x, ab, o, y, z, ac, A, ad, B, C, j int32
	var k, D, p, E int32
	var ae, af int64
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4609(m, (F-int32(uint32(G^-1)>>30)&1)<<4+136)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(88))
	if l1 != 0 {
		goto d
	}
e:
	l = c + 88
	m.StepsLeft = b - 1
	Fn2624(m, l, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == r {
		goto b
	}
	t = c + 120
	u = s << 4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if X&2 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if v == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+v)))
	w = Z
f:
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa != 1 {
		goto g
	}
	j = n
	k = t
	D = u
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(k))) = af
	p = 16
	E = D - p
	if E != 0 {
		j = j + p
		k = k + p
		D = E
		goto h
	}
b:
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
d:
	I = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = I
	m.StepsLeft = b - 1
	f = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(K)
	L = 8316
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(L)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	m.StepsLeft = b - 1
	g = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(O)
	P = 8224
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	m.StepsLeft = b - 1
	h = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(R)
	S = 11644
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h
	m.StepsLeft = b - 1
	i = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(U)
	V = 11612
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = i
	q = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	goto e
c:
	w = l0 + 28
	goto f
g:
	d = n
	e = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 4
	ab = *(*int32)(unsafe.Add(a, uint32(d+x)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	y = 8
	z = *(*int32)(unsafe.Add(a, uint32(d+y)))
	*(*int32)(unsafe.Add(a, uint32(e+y))) = z
	*(*int32)(unsafe.Add(a, uint32(e+x))) = ab
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if z&65280 != 0 {
		goto j
	}
k:
	A = 12
	ad = *(*int32)(unsafe.Add(a, uint32(d+A)))
	*(*int32)(unsafe.Add(a, uint32(e+A))) = ad
	B = 16
	C = d + B
	if C != n+u {
		d = C
		e = e + B
		goto i
	}
	goto b
j:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
	goto k
}
func Fn5543(m *base.Module, l0 int32) int32 {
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
	if t != 9205972 {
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
	f = Fn4609(m, c&-8+24)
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
func Fn5546(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, j, e, q, f, r, s, t, k, c, u, d, v, l, w, x int32
	var y, h, z, A, g, B, n, C, D, E, F, i, o, G, H, I int32
	var J, K int32
	_ = J
	p = m.G0
	j = 16
	e = p - j
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = l1 + j
	r = *(*int32)(unsafe.Add(a, _consts[160]))
	m.StepsLeft = b - 1
	s = Fn2411(m, f, r)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(k) < 2 {
		goto c
	}
	c = k - 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f+c))))
	if u != 47 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn4609(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if c != 0 {
		goto g
	}
h:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(w)
	h = d
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	z = *(*int32)(unsafe.Add(a, _consts[58]))
	if z != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if A == 0 {
		goto e
	}
	g = l0 - -64
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5548(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if q&4096 == 0 {
		goto b
	}
	n = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if C != 46 {
		i = n
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if D == 0 {
		goto j
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if E != 46 {
		i = n
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	i = base.B2i32(F == 0)
f:
	o = i
k:
	if o != 0 {
		goto i
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if x&64 != 0 {
		h = l1
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
	h = l1
	goto d
g:
	base.MemoryCopy(m, l, f, c)
	goto h
e:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, _consts[58]))
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	I = *(*int32)(unsafe.Add(a, _consts[161]))
	m.StepsLeft = b - 1
	J = Fn2795(m, I, 0, 8565288, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
j:
	o = 1
	goto k
}
func Fn5553(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, d, p, q, r, s, i, t, j, u, v, k, w, e, x int32
	var y, z, A, l, B, g, h, C, D, E, F, G, H, I, J, K int32
	var n, L, f, N, O int32
	_, _, _, _ = x, C, J, N
	o = m.G0
	c = o - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = c + 28
	m.StepsLeft = a - 1
	q = Fn2837(m, p, 8466404, c+16)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(d-4128)))
	if s == 0 {
		goto d
	}
	j = d - 4120
	u = *(*int32)(unsafe.Add(b, uint32(j)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if v < u {
		goto e
	}
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(j)))
	A = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if A <= z {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(b, uint32(l)+16))
	g = c + 32
	h = 0
	m.StepsLeft = a - 1
	C = Fn256(m, l, B, d-4108, 8499134, 5, g, h, h, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn4375(m, g)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4337(m, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if E == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(b, uint32(n)+16))
	f = 0
	m.StepsLeft = a - 1
	N = Fn256(m, n, L, d-4112, 8398185, 4, f, f, f, f)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	i = 0
	m.StepsLeft = a - 1
	Fn4551(m, i, 8499515, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
e:
	k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(b, uint32(k)+16))
	e = 0
	m.StepsLeft = a - 1
	x = Fn256(m, k, w, d-4116, 8498139, 6, e, e, e, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
f:
	H = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = H
	I = *(*int32)(unsafe.Add(b, _consts[162]))
	m.StepsLeft = a - 1
	J = Fn2795(m, I, 0, 8490915, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5556(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, s, j, h, t, k, u, c, v, w, g, i, l, n, e, f int32
	var x, o, y, d, z, A, p, B, C, q, D int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = j - 4152
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn5543(m, j-4168)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		d = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(l) <= uint32(i) {
		d = g
		goto b
	}
	n = i + 1
	e = l - n
	m.StepsLeft = b - 1
	f = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	o = f + 16
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(y)
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	q = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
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
e:
	k = 0
	m.StepsLeft = b - 1
	Fn4551(m, k, 8499515, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	p = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	if c == 0 {
		goto c
	}
	goto i
f:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	d = w
	goto b
g:
	base.MemoryCopy(m, o, g+n+16, e)
	goto h
j:
	p = 6
	goto k
}
func Fn5559(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, O, r, P, s, Q, d, R, i, S, j, T, t, k, U, n int32
	var e, u, v, w, x, o, y, z, A, p, B, C, V, f, D, E int32
	var c, W, F, G, q, H, I, X, l, g, h, Y, J, Z, aa, ab int32
	var K, ac, ad, ae, L, af, ag int32
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(b, uint32(r-4128)))
	if P == 0 {
		goto g
	}
	d = r - 4104
	if d&3 == 0 {
		e = d
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if R == 0 {
		goto h
	}
	i = d + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if S == 0 {
		f = i
		goto c
	}
	j = d + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if T == 0 {
		f = j
		goto c
	}
	t = 3
	k = d + t
	if k&t == 0 {
		e = k
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if U == 0 {
		f = k
		goto c
	}
	n = d + 4
	if n&3 != 0 {
		f = n
		goto c
	}
	e = n
b:
	u = e - 5
	v = e - 4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 4
	x = u + w
	o = v + w
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = o
		goto i
	}
	A = x
	p = o
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 1
	C = A + B
	V = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if V != 0 {
		A = C
		p = p + B
		goto j
	}
	f = C
c:
	D = f - d
k:
	E = 0
	m.StepsLeft = a - 1
	c = Fn1179(m, d, D, E, E)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	F = c + 16
	G = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = G
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == 0 {
		goto m
	}
	H = q - 1
	I = H + F
	X = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if X != 46 {
		q = H
		goto l
	}
	l = I
n:
	if l != 0 {
		goto o
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if ad&64 != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)))
	L = ae - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = L
	if L != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	ag = *(*int32)(unsafe.Add(b, _consts[64]))
	*(*int32)(unsafe.Add(b, uint32(l1))) = ag
e:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn2805(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
g:
	s = 0
	m.StepsLeft = a - 1
	Fn4551(m, s, 8499515, s)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	D = 0
	goto k
m:
	l = 0
	goto n
o:
	g = G + (l - F ^ -1)
	m.StepsLeft = a - 1
	h = Fn4609(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	J = h + 16
	if g != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	Z = 0
	*(*uint8)(unsafe.Add(b, uint32(g+J))) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if aa&64 != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)))
	K = ab - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = K
	if K != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a
	return
p:
	base.MemoryCopy(m, J, l+1, g)
	goto q
}
func Fn5560(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, w, c, n, x, y, z, i, A, o, B, d, C, j, e, p int32
	var q, f, r, k, D, E, s, F, t, G, g, h, H, I, u, J int32
	var K, v int32
	l = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	m.StepsLeft = b - 1
	y = Fn2837(m, x, 8411084, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto c
	}
	i = n - 4152
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn5543(m, n-4168)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = G
	h = t + 16
b:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	u = Fn1179(m, h, g, H, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if K&64 != 0 {
		goto f
	}
	v = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	o = 0
	m.StepsLeft = b - 1
	Fn4551(m, o, 8499515, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = base.B2i32(e != 0) & base.B2i32(uint32(e) < uint32(p))
	if q != 0 {
		goto h
	}
	f = j + 16
i:
	if q != 0 {
		goto j
	}
	r = 0
k:
	k = p + r
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&64 != 0 {
		g = k
		h = f
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	s = E - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		g = k
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = k
	h = f
	goto b
h:
	f = j + e + 17
	goto i
j:
	r = e ^ -1
	goto k
f:
	v = 6
	goto g
}
func Fn5619(m *base.Module, l0 int32, l1 int32) {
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
	Fn2805(m)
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
	Fn4551(m, f, 8499515, f)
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
	r = Fn5613(m, l0+16, c-4168, 1)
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
func Fn5633(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, k, b, e, l, n, o, f, p, q, r, g, h, s, t, u int32
	var i, v, j, w, x, y int32
	d = 0
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	m.StepsLeft = c - 1
	n = Fn2837(m, l, 8522095, b)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if f != 0 {
		goto c
	}
	g = 44
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h != 0 {
		goto e
	}
	i = 34
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	j = Fn2360(m, v, 3)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j == -500 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e-4056))) = j
	*(*uint8)(unsafe.Add(a, uint32(e-4059))) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(e-4060))) = uint8(g)
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 1 {
		r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		g = r
		goto d
	}
	m.StepsLeft = c - 1
	Fn2810(m, 1, 8441848, 0)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s == 1 {
		u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		i = u
		goto f
	}
	m.StepsLeft = c - 1
	Fn2810(m, 2, 8441848, 0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
g:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e-4052))) = uint8(y)
	goto h
}
func Fn5667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn4468(m, l0, n)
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
	d = Fn4587(m)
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
	Fn4337(m, e)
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
func Fn5674(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, j, C, k, D, l, n, E, o, p, q, r, F, G, f int32
	var H, I, J, g, s, t, K, u, v, L, d, N, O, w, P, Q int32
	var h, x, y, z, R, i, A, S, e, T int32
	var U int64
	_ = P
	B = m.G0
	c = B - 16
	m.G0 = c
	j = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != j {
		goto e
	}
	n = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 8 {
		goto f
	}
	o = 1
	p = n
	q = 9
	r = 18
g:
	m.StepsLeft = b - 1
	Fn2807(m, q, o, 0, r, p)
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
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = G + -64
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	I = Fn5668(m, c+8, f, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto h
	}
	g = c + 8
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	u = Fn4488(m, f, K)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto c
	}
	v = u
j:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	d = L
k:
	m.StepsLeft = b - 1
	Fn5670(m, g)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	h = d + 8
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x&65280 == 0 {
		e = h
		goto d
	}
	if x&255 == 10 {
		goto m
	}
	i = h
n:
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
e:
	k = 1
	m.StepsLeft = b - 1
	Fn2806(m, k, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		l = 0
		o = l
		p = 0
		q = j
		r = l
		goto g
	}
a:
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
c:
	d = 0
	goto k
i:
	m.StepsLeft = b - 1
	t = Fn4428(m, f, s)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		v = t
		goto j
	}
	goto c
l:
	O = *(*int32)(unsafe.Add(a, _consts[161]))
	w = 0
	m.StepsLeft = b - 1
	P = Fn2795(m, O, w, 8496615, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = y + 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if R == 0 {
		e = z
		goto d
	}
	i = z
	goto n
}
func Fn5713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = Fn2566(m, l0, l1, l2)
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
	if P == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn4376(m, c)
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
	Fn4353(m, 18)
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
func Fn5751(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, o, H, I, J, d, p, K, L, N, u, O, v, P, w int32
	var x, j, Q, R, e, f, q, S, T, U, y, V, z, W, A, B int32
	var k, X, Y, g, h, r, Z, aa, ab, C, ac, D, ad, E, F, l int32
	var ae, af, i, ag, ah, ai, aj, ak, al, s, am, an, ao, n, t, ap int32
	var aq, ar, as, at int32
	G = m.G0
	c = G - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	I = Fn2837(m, H, 8470412, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if K&4 != 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = v + (P|p)<<2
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
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if p == Q {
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
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(o-28))) = al
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(s)+8))
	an = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+20))
	n = an
	t = ao
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn2845(m, o, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
b:
	aj = *(*int32)(unsafe.Add(a, _consts[161]))
	m.StepsLeft = b - 1
	Fn2776(m, aj, 8516417, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
r:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if S&4 != 0 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = z + (W|q)<<2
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
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if q == X {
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
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(L) <= uint32(p) {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = N + 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if O != 0 {
		e = u
		goto f
	}
	goto d
m:
	R = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if R == 0 {
		e = j
		goto f
	}
	goto n
w:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = 2
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Z&4 != 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = D + (ad|r)<<2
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
	ae = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if r == ae {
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
	T = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(T) <= uint32(q) {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = U + 16
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if V != 0 {
		g = y
		goto h
	}
	goto e
u:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if Y == 0 {
		g = k
		goto h
	}
	goto v
B:
	if base.B2i32(e == 0)|base.B2i32(g == 0)|base.B2i32(i == 0) != 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ag != 4 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ah != 7 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if ai == 7 {
		goto o
	}
	goto b
i:
	goto B
g:
	i = 0
	goto i
x:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aa) <= uint32(r) {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	C = ab + 32
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ac != 0 {
		i = C
		goto i
	}
	goto g
z:
	af = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if af == 0 {
		i = l
		goto i
	}
	goto A
q:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if ap != 0 {
		goto C
	}
j:
	n = n + (am<<1&8 ^ 24)
	t = t - 1
	goto p
C:
	aq = *(*int32)(unsafe.Add(a, uint32(o-40)))
	m.StepsLeft = b - 1
	Fn5722(m, aq, n)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn5753(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, d, p, q, r, s, t, i, u, v, f, w, g int32
	var x, y, z, A, B, C, D, e, h, E, F, j, G, H, I, k int32
	var J, K, L int32
	_ = G
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(d-40)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(r) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	u = Fn2533(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = u
b:
	w = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	g = Fn4431(m, w+2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4484(m, g, f, 117)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d-28)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	A = *(*int32)(unsafe.Add(a, _consts[163]))
	m.StepsLeft = b - 1
	Fn5331(m, A, 8421456, 5, g, c+16)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	e = q
	h = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[163]))
	m.StepsLeft = b - 1
	Fn5331(m, K, 8399651, 6, g, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	s = Fn78(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	j = e + 8
	m.StepsLeft = b - 1
	G = Fn4467(m, F, h, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if I != 0 {
		goto h
	}
i:
	e = E
	h = h + 1
	goto e
h:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	goto i
}
func Fn5772(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, g, f, w, n, x, y, z, A, h, i, B, C, D, c int32
	var j, o, E, p, q, F, G, d, k, e, H, r, I, J, K, L int32
	var s, N, O, P, l, Q, R, S, t, T int32
	_, _ = J, Q
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	f = Fn2535(m, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = g - 16
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.StepsLeft = b - 1
	z = Fn4431(m, x+y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	h = 0
	i = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B <= h {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(g-12)))
	l = P + i
	m.StepsLeft = b - 1
	Q = Fn4465(m, O, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l+9))))
	if S != 0 {
		goto h
	}
i:
	h = h + 1
	i = i + 16
	goto f
b:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	D = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = D
	j = C
	o = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if E&4 != 0 {
		goto k
	}
	p = c + 24
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 12 {
		d = c
		k = p
		e = q
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	d = G
	k = p
	e = q
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	r = 0
	if base.B2i32(H == r)|base.B2i32(e == r) != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	J = Fn4455(m, I, e, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if L == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
d:
	c = k
	j = j - 1
	o = e
	goto j
k:
	d = c
	k = c + 16
	e = o
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
	goto i
}
func Fn5775(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	c = Fn4431(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b - 1
	Fn4434(m, c)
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
func Fn5799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, ad, c, ae, n, af, A, B, C, D, ag, E, ah, ai, F, o int32
	var aj, e, f, G, ak, p, H, I, al, J, am, K, L, i, j, N int32
	var q, O, P, r, an, ao, ap, g, h, s, t, aq, Q, ar, u, as int32
	var R, at, d, S, au, av, v, w, aw, T, x, U, k, l, ax, V int32
	var ay, az, W, y, X, z, Y, Z, aA, aB, aa int32
	var ab, aC, aD int64
	_ = au
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4609(m, (ac-int32(uint32(ad^-1)>>30)&1)<<4 - -64)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	n = c + 16
	m.StepsLeft = b - 1
	Fn2624(m, n, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if B == A {
		goto c
	}
	C = c + 48
	D = B << 4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ag&2 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if E == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+E)))
	F = ai
h:
	o = *(*int32)(unsafe.Add(a, uint32(F)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aj != 1 {
		goto i
	}
	i = o
	j = C
	N = D
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aD
	q = 16
	O = N - q
	if O != 0 {
		i = i + q
		j = j + q
		N = O
		goto j
	}
c:
	P = 0
	if base.B2i32(l1 == P)|base.B2i32(l2 == P) != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1-16)))
	m.StepsLeft = b - 1
	Fn5768(m, c, r)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = ao
	h = ap
	s = r << 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = Q
	*(*int32)(unsafe.Add(a, uint32(h+4))) = aq
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if Q&65280 != 0 {
		goto l
	}
m:
	u = 16
	g = g + u
	h = h + u
	s = s - u
	goto k
a:
	m.StepsLeft = b
	return 0
d:
	F = l0 + 28
	goto h
i:
	e = o
	f = C
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	ak = *(*int32)(unsafe.Add(a, uint32(e+G)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	H = 8
	I = *(*int32)(unsafe.Add(a, uint32(e+H)))
	*(*int32)(unsafe.Add(a, uint32(f+H))) = I
	*(*int32)(unsafe.Add(a, uint32(f+G))) = ak
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if I&65280 != 0 {
		goto o
	}
p:
	J = 12
	am = *(*int32)(unsafe.Add(a, uint32(e+J)))
	*(*int32)(unsafe.Add(a, uint32(f+J))) = am
	K = 16
	L = e + K
	if L != o+D {
		e = L
		f = f + K
		goto n
	}
	goto c
o:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	goto p
b:
	as = *(*int32)(unsafe.Add(a, _consts[164]))
	if as != l0 {
		goto q
	}
r:
	m.StepsLeft = b
	return n
l:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
	goto m
q:
	R = l0 + 40
	at = *(*int32)(unsafe.Add(a, _consts[65]))
	d = *(*int32)(unsafe.Add(a, uint32(at)+300))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == 0 {
		goto s
	}
	v = S
t:
	w = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = *(*int32)(unsafe.Add(a, uint32(w+(aw|v)<<2)))
	if T == -1 {
		goto e
	}
	x = T + w
	U = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if U == d {
		z = x
		goto f
	}
	k = x
	l = U
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(ax != v) != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V != ay {
		goto g
	}
	m.StepsLeft = b - 1
	az = Fn6131(m, l+16, d+16, V)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		z = k
		goto f
	}
g:
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if W == -1 {
		goto e
	}
	y = W + w
	X = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if X != d {
		k = y
		l = X
		goto u
	}
	z = y
f:
	Y = z
v:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aB = *(*int32)(unsafe.Add(a, _consts[164]))
	if aA != aB {
		goto w
	}
	aa = 0
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	goto r
s:
	m.StepsLeft = b - 1
	au = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = av
	goto t
e:
	Y = 0
	goto v
w:
	aa = Z
	goto x
}
func Fn5812(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, k, u, d, v, l, e, w, x, n, y, f, z, g int32
	var A, h, B, C, o, p, q, i, j, D, E, r, F, G int32
	s = m.G0
	c = s - 32
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = l - 16
	m.StepsLeft = b - 1
	w = Fn5808(m, e, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if n&65280 != 0 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	if g&65280 != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l-8)))
	if C != 0 {
		goto c
	}
	o = 3658
	p = g & 255
	if p == 5 {
		goto i
	}
	q = o
j:
	if p == 4 {
		goto k
	}
	i = q
l:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if D == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if i == E {
		goto c
	}
	r = o
n:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5809(m, F, c, l0+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	k = 2
	m.StepsLeft = b - 1
	Fn2806(m, k, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = b - 1
	Fn2807(m, 1, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	goto h
i:
	q = 3660
	goto j
k:
	i = 3659
	goto l
m:
	r = i
	goto n
}
func Fn5866(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, d, r, s, t, h, u, f, i, v, w, g int32
	var j, x, y, k, e, z, A, B, l int32
	var C int64
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	p = Fn2837(m, o, 8568840, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != -1 {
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
	d = *(*int32)(unsafe.Add(a, _consts[165]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = d
	j = w
g:
	if j&64 == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if y&64 != 0 {
		goto j
	}
	k = 262
k:
	l = k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto d
f:
	m.StepsLeft = b - 1
	e = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+25)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	C = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = C
	B = int32(*(*uint8)(unsafe.Add(a, _consts[167])))
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(B)
	l = 262
	goto l
e:
	if d == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if s&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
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
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i&64 == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[165])) = f
	g = f
	j = i
	goto g
m:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	goto n
h:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	goto i
j:
	k = 6
	goto k
}
func Fn5887(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, c, l, n, y, g, z, A, o, B, C, h, D, E, p int32
	var F, G, q, r, s, t, u, v, w, H, d, i, I, J, j, K int32
	var L, N, k, e, O, P, Q, R, S, T, U, V int32
	f = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-3) <= 4294967293 {
		goto h
	}
	g = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto i
	}
	o = 1
	m.StepsLeft = b - 1
	B = Fn2829(m, g, c+12, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	q = g
	r = o
	s = 4
j:
	t = 9
	u = s
	v = q
	w = r
k:
	m.StepsLeft = b - 1
	Fn2807(m, t, w, 0, u, v)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	d = l0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if I == 8 {
		goto m
	}
	if i != 0 {
		k = i
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto n
	}
o:
	N = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d = N
	goto l
h:
	n = 1
	m.StepsLeft = b - 1
	Fn2806(m, n, 2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		t = n
		u = 0
		v = f
		w = f
		goto k
	}
a:
	m.StepsLeft = b
	return
e:
	if l == 1 {
		goto c
	}
	h = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto p
	}
	p = 2
	m.StepsLeft = b - 1
	F = Fn2822(m, h, c+8, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto c
	}
	q = h
	r = p
	s = 0
	goto j
i:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	goto c
g:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if O&64 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	R = Fn2842(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn5888(m, l1, T, U, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
f:
	e = 0
	goto g
r:
	e = k
	goto g
d:
	goto r
m:
	J = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = J
	goto d
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if K != 1 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if L != 0 {
		k = 0
		goto d
	}
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 16
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8429411, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5903(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, j, k, l, x, h, n, o, y, z, f, p, A int32
	var e, B, g, C, D, E, F, G, d, i, q, H, I, r, J, K int32
	var L, s, N, O int32
	var t, P, Q, R int64
	_, _ = B, K
	u = m.G0
	c = u - 32
	m.G0 = c
	v = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if v != 0 {
		goto b
	}
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(w)
	j = *(*int32)(unsafe.Add(a, _consts[169]))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[171]))
	if 511 <= uint32(k-1) {
		goto f
	}
	l = k
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	x = m.G0
	h = x - 16
	m.G0 = h
	m.StepsLeft = b - 1
	n = Fn5994(m, j, h+12, 28034728, 28034732, 1)
	a = m.M
	b = m.StepsLeft
	o = -1
	if n == o {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, _consts[172]))
	m.StepsLeft = b - 1
	z = Fn5990(m, n, y, 268439553)
	a = m.M
	b = m.StepsLeft
	f = z
i:
	m.G0 = h + 16
	if f == -1 {
		goto c
	}
	p = c + 24
	A = m.G0
	e = A - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	t = 1000000000
	m.StepsLeft = b - 1
	B = Fn5983(m, 0, t, e+8)
	a = m.M
	b = m.StepsLeft
	P = *(*int64)(unsafe.Add(a, uint32(e)+8))
	Q = base.I64_div_u_s(P, t)
	if p != 0 {
		goto j
	}
k:
	m.G0 = e + 16
	R = *(*int64)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	g = Fn676(m, 8495925, 13, R, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8581385
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 16
	m.StepsLeft = b - 1
	D = Fn4526(m, c+20, 8426900, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	m.StepsLeft = b - 1
	i = Fn5987(m, f, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto l
	}
m:
	m.G0 = d + 16
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn4610(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if r&64 != 0 {
		goto d
	}
	if r&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4610(m, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	K = Fn5982(m, f)
	a = m.M
	b = m.StepsLeft
	L = 0
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(L)
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	s = *(*int32)(unsafe.Add(a, _consts[170]))
	if s != 0 {
		goto o
	}
e:
	O = 0
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(O)
	goto b
f:
	l = 420
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[71])) = 44
	f = o
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(p))) = Q
	goto k
a:
	m.StepsLeft = b
	return
l:
	if i == 76 {
		goto p
	}
	q = i
q:
	*(*int32)(unsafe.Add(a, _consts[71])) = q
	goto m
p:
	q = 8
	goto q
n:
	m.StepsLeft = b - 1
	Fn6156(m, g)
	a = m.M
	b = m.StepsLeft
	goto d
o:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5966(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, i, j, k, t, u, l, b, v, w, n, x, y, z, e, A int32
	var B, C, d, D, o, p, q, f, E, r, F, s, g, G, H, I int32
	var J, K int32
	_, _ = v, x
	h = 1
	if uint32(l0) <= uint32(h) {
		goto f
	}
	i = l0
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	j = Fn6155(m, i)
	a = m.M
	c = m.StepsLeft
	if j == 0 {
		goto g
	}
	m.StepsLeft = c
	return j
f:
	i = h
	goto c
h:
	u = m.G0
	l = u - 16
	m.G0 = l
	b = *(*int32)(unsafe.Add(a, _consts[173]))
	m.StepsLeft = c - 1
	v = Fn6110(m, 8570235, 11, 1, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	m.StepsLeft = c - 1
	x = Fn5962(m, b, 8491769, n)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 10 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + 1
	B = 10
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(B)
i:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = *(*int32)(unsafe.Add(a, _consts[174]))
	if k == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	m.T0[k].(func(*base.Module))(m)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	m.StepsLeft = c
	return 0
d:
	C = m.G0
	d = C - 16
	m.G0 = d
	D = 10
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(D)
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p - 1 | p
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q&8 != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f + E
	r = 0
l:
	if r != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = F
m:
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s == g {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 10 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 1
	H = 10
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(H)
b:
	m.G0 = d + 16
	goto i
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, b, d+15, 1)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 1 {
		goto b
	}
	goto b
j:
	s = o
	goto m
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = q | 32
	r = -1
	goto l
}
func Fn5976(m *base.Module, l0 int32) int32 {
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
	Z = *(*int32)(unsafe.Add(a, _consts[175]))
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
	Fn6173(m, d, 1000000000, N, f, N)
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
	ae = Fn5989(m, b - -64, b+24, 1, b+60)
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
func Fn5990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var I, c, o, p, q, r, s, J, f, K, g, L, t, h, N, j int32
	var d, u, v, w, x, k, y, z, A, l, B, C, O, e, D, P int32
	var E, Q, i int32
	var n, F, G, H int64
	I = m.G0
	c = I - 32
	m.G0 = c
	o = int32(uint32(l2&503316480-33554432) >> 25)
	if uint32(o) <= 9 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(b, _consts[71])) = 28
	i = -1
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return i
d:
	m.StepsLeft = a - 1
	q = Fn5984(m, l0, c+8)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		goto g
	}
	r = -1
	s = 4095
	H = *(*int64)(unsafe.Add(b, uint32(c)+24))
	if l1&3 == 0 {
		d = l1
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if J == 0 {
		goto h
	}
	f = l1 + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if K == 0 {
		e = f
		goto b
	}
	g = l1 + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if L == 0 {
		e = g
		goto b
	}
	t = 3
	h = l1 + t
	if h&t == 0 {
		d = h
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if N == 0 {
		e = h
		goto b
	}
	j = l1 + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	d = j
a:
	u = d - 5
	v = d - 4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 4
	x = u + w
	k = v + w
	y = *(*int32)(unsafe.Add(b, uint32(k)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = k
		goto i
	}
	A = x
	l = k
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 1
	C = A + B
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if O != 0 {
		A = C
		l = l + B
		goto j
	}
	e = C
b:
	D = e - l1
k:
	m.StepsLeft = a - 1
	P = m.Wasi_snapshot_preview1.Path_open(m, l0, int32(uint32(l2^r)>>24)&1, l1, D, int32(uint32(l2)>>12)&s, G&H, H, l2&s, c+4)
	b = m.M
	a = m.StepsLeft
	E = P & 65535
	if E != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	i = Q
	goto c
m:
	if l2&67108864 != 0 {
		goto n
	}
	n = -4211012
o:
	if l2&268435456 != 0 {
		goto p
	}
	F = n
q:
	G = F
	goto d
e:
	p = int32(1) << (uint(o) % 32)
	if p&642 != 0 {
		goto m
	}
	if p&9 != 0 {
		G = -4211012
		goto d
	}
	goto f
n:
	n = -4194626
	goto o
p:
	F = n | 4194625
	goto q
g:
	*(*int32)(unsafe.Add(b, _consts[71])) = q
	i = -1
	goto c
h:
	D = 0
	goto k
l:
	*(*int32)(unsafe.Add(b, _consts[71])) = E
	i = r
	goto c
}
func Fn6016(m *base.Module, l0 int32) int32 {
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
	aa = Fn6136(m, l0, 61)
	b = m.M
	a = m.StepsLeft
	if l0 != aa {
		goto n
	}
o:
	*(*int32)(unsafe.Add(b, _consts[71])) = 28
	ad = -1
p:
	m.StepsLeft = a
	return ad
q:
	aD = *(*int32)(unsafe.Add(b, _consts[176]))
	if aD == -1 {
		goto r
	}
s:
	f = *(*int32)(unsafe.Add(b, _consts[176]))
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
	I = *(*int32)(unsafe.Add(b, _consts[177]))
	if I == f {
		goto B
	}
	m.StepsLeft = a - 1
	J = Fn6155(m, av)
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
	Fn6156(m, I)
	b = m.M
	a = m.StepsLeft
	r = J
E:
	*(*int32)(unsafe.Add(b, _consts[177])) = r
	*(*int32)(unsafe.Add(b, _consts[176])) = r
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
	Fn5996(m)
	b = m.M
	a = m.StepsLeft
	n = *(*int32)(unsafe.Add(b, _consts[176]))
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
	aB = Fn6146(m, l0, o, y)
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
	Fn5997(m)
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
	Fn6156(m, 0)
	b = m.M
	a = m.StepsLeft
	L = -1
	goto g
B:
	m.StepsLeft = a - 1
	aw = Fn6158(m, I, av)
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
func Fn6086(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, d, r, f, s, t, X, g, i, Y, u, v, w, x, j, y int32
	var k, z, A, h, B, Z, C, D, E, F, c, G, H, I, aa, J int32
	var l, n, K, L, ab, N, ac, ad, O, P, Q, ae, R, S, af, e int32
	var T, U, ag, ah, o, V, p, q int32
	_, _ = ac, ae
	W = m.G0
	d = W - 32
	m.G0 = d
	r = 8515888
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	s = 4
	t = f & 255
	X = int32(*(*uint8)(unsafe.Add(a, _consts[178])))
	if base.B2i32(t == X)|0 == 0 {
		goto d
	}
	y = r
	k = s
e:
	if k == 0 {
		goto f
	}
	z = y
	A = k
g:
	h = z
	B = A
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if f&255 == Z {
		goto i
	}
	C = 1
	D = B - C
	if D != 0 {
		h = h + C
		B = D
		goto h
	}
f:
	E = 0
j:
	if E == 0 {
		goto k
	}
	F = 0
	m.StepsLeft = b - 1
	c = Fn6155(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == F {
		q = F
		goto b
	}
	G = 0
	base.MemoryFill(m, c, G, int32(112))
	H = 43
	m.StepsLeft = b - 1
	I = Fn6136(m, l1, H)
	a = m.M
	b = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aa == H {
		goto l
	}
	J = G
m:
	if J == 0 {
		goto n
	}
	n = 0
o:
	K = 101
	m.StepsLeft = b - 1
	L = Fn6136(m, l1, K)
	a = m.M
	b = m.StepsLeft
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ab == K {
		goto p
	}
	N = 0
q:
	if N != 0 {
		goto r
	}
	O = f
s:
	if O&255 == 97 {
		goto t
	}
	S = n
u:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if S&8 != 0 {
		goto c
	}
	af = m.G0
	e = af - 32
	m.G0 = e
	m.StepsLeft = b - 1
	T = Fn5984(m, l0, e+8)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		o = T
		goto a
	}
	U = 59
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ag != 2 {
		o = U
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ah&36 != 0 {
		o = U
		goto a
	}
	V = 1
v:
	m.G0 = e + 32
	if V == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
c:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3800
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 3801
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 3802
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3803
	p = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	if p != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[179])) = c
	q = c
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return q
d:
	g = r
	i = s
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	u = Y ^ t*16843009
	v = -2139062144
	if (16843008-u|u)&v != v {
		z = g
		A = i
		goto g
	}
	w = 4
	x = g + w
	j = i - w
	if 3 < uint32(j) {
		g = x
		i = j
		goto y
	}
	y = x
	k = j
	goto e
i:
	E = h
	goto j
k:
	*(*int32)(unsafe.Add(a, _consts[71])) = 28
	q = 0
	goto b
l:
	J = I
	goto m
n:
	if f == 114 {
		goto z
	}
	l = 4
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	n = l
	goto o
z:
	l = 8
	goto A
p:
	N = L
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	m.StepsLeft = b - 1
	ac = Fn5969(m, l0, 2, d+16)
	a = m.M
	b = m.StepsLeft
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = ad
	goto s
t:
	P = 0
	m.StepsLeft = b - 1
	Q = Fn5969(m, l0, 3, P)
	a = m.M
	b = m.StepsLeft
	if Q&1 == P {
		goto B
	}
C:
	R = n | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	S = R
	goto u
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = Q | 1
	m.StepsLeft = b - 1
	ae = Fn5969(m, l0, 4, d)
	a = m.M
	b = m.StepsLeft
	goto C
a:
	*(*int32)(unsafe.Add(a, _consts[71])) = o
	V = 0
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = c
	goto x
}
func Fn6088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		o = Fn5985(m, n, b, 2, f+12)
		a = m.M
		c = m.StepsLeft
		if o != 0 {
			*(*int32)(unsafe.Add(a, _consts[71])) = o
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
		i = Fn5985(m, n, d+8, 1, d+4)
		a = m.M
		c = m.StepsLeft
		if i != 0 {
			if i == 76 {
				q = 8
			} else {
				q = i
			}
			*(*int32)(unsafe.Add(a, _consts[71])) = q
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
func Fn6091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	u = Fn5987(m, I, c, t, e+12)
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
	*(*int32)(unsafe.Add(a, _consts[71])) = u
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
	F = Fn5987(m, R, i, n, h+12)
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
	*(*int32)(unsafe.Add(a, _consts[71])) = 28
	j = E
	goto b
p:
	*(*int32)(unsafe.Add(a, _consts[71])) = F
	j = E
	goto b
}
func Fn6096(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, w, x, y, e, z, A, B, C, f, i, c, g, D, E int32
	var j, F, G, H, I, k, l, J, K, d, n, o, L, N, p, O int32
	var P, Q, R, q, r, S, T, s int32
	var U, t, V, u int64
	_, _, _, _ = G, P, U, V
	h = 0
	if l0 == h {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if L == N {
		goto b
	}
	p = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, p)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
e:
	v = *(*int32)(unsafe.Add(a, _consts[180]))
	if v != 0 {
		goto f
	}
	e = h
g:
	z = *(*int32)(unsafe.Add(a, _consts[181]))
	if z != 0 {
		goto h
	}
	f = e
i:
	i = *(*int32)(unsafe.Add(a, _consts[179]))
	if i != 0 {
		goto j
	}
	o = f
k:
	m.StepsLeft = b
	return o
f:
	w = *(*int32)(unsafe.Add(a, _consts[180]))
	m.StepsLeft = b - 1
	x = Fn6096(m, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = x
		goto g
	}
a:
	m.StepsLeft = b
	return 0
h:
	A = *(*int32)(unsafe.Add(a, _consts[181]))
	m.StepsLeft = b - 1
	B = Fn6096(m, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B | e
	goto i
j:
	c = i
	g = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D == E {
		d = g
		goto c
	}
	j = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, c, j, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if I == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != l {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = t
	d = g
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if n != 0 {
		c = n
		g = d
		goto l
	}
	o = d
	goto k
m:
	d = -1
	goto c
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	U = m.T0[J].(func(*base.Module, int32, int64, int32) int64)(m, c, base.I64_extend_i32_s(k-l), 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto o
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != r {
		goto p
	}
d:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = u
	m.StepsLeft = b
	return s
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	V = m.T0[S].(func(*base.Module, int32, int64, int32) int64)(m, l0, base.I64_extend_i32_s(q-r), 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, d, n, o, u, p, q, v, w, c, x, e, y, z, A int32
	var B, C, D, g, E, r, s, F, G, H, h, I, J, K, i, j int32
	var k, l, L int32
	f = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto f
	}
	p = l0 + 48
	q = 9
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 10 {
		goto g
	}
	c = p
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if x != 7 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(y) < 2 {
		goto d
	}
	m.StepsLeft = b - 1
	z = Fn4449(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if B&64 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C - 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 7 {
		goto c
	}
d:
	if n == 1 {
		h = 0
		goto e
	}
	g = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto i
	}
	s = 2
	m.StepsLeft = b - 1
	F = Fn2822(m, g, d+12, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		i = s
		j = g
		k = q
		l = 0
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = H
e:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	J = Fn6179(m, h, l3, 352, 351, 350, 349, 340, 348, 339, 347, 346, 345, 344, 343, 342, 341)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4503(m, I, J, l2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
j:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn2807(m, k, i, 0, l, j)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
f:
	o = 1
	m.StepsLeft = b - 1
	Fn2806(m, o, 2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		i = f
		j = f
		k = o
		l = f
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	c = w + 8
	goto h
c:
	i = 1
	j = c
	k = q
	l = 6
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	h = r
	goto e
}
func Fn6182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, o, c, y, p, q, z, d, A, B, e, h, C, r, i, j int32
	var k, s, D, E, l, f, n, t, F, G, u, H, v, w, x int32
	g = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)))
	if o != 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return 2
c:
	m.StepsLeft = a - 1
	c = Fn533(m, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = *(*int32)(unsafe.Add(b, uint32(c)+16))
	z = m.G0
	d = z - 256
	m.G0 = d
	switch l3 {
	case 0:
		goto a
	case 1:
		goto g
	default:
	}
	base.MemoryFill(m, d, int32(0), int32(256))
	i = l3
	j = l5
	k = l4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto i
	}
	f = p
	n = q
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d+t))))
	G = F + t
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(G)
	u = 1
	f = f + u
	n = n - u
	goto j
f:
	m.StepsLeft = a
	return 0
a:
	m.G0 = d + 256
	H = *(*int32)(unsafe.Add(b, uint32(c)+16))
	v = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if c != v {
		goto k
	}
l:
	g = H + g
	goto b
g:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l4))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l5))))
	e = p
	h = q
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if B == C {
		goto n
	}
o:
	r = 1
	e = e + r
	h = h - r
	goto m
n:
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(A)
	goto o
i:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	E = D - s
	*(*uint8)(unsafe.Add(b, uint32(d+s))) = uint8(E)
	l = 1
	i = i - l
	j = j + l
	k = k + l
	goto h
k:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = v
	w = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if w != 0 {
		goto p
	}
	x = l1
q:
	*(*int32)(unsafe.Add(b, uint32(x))) = c
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	goto l
p:
	x = w
	goto q
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = g
	goto e
}
func Fn6195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, c, e, o, p, g, h, q, r, i, s, t, u, j, v int32
	var f, w, k, x, y, l int32
	_ = x
	d = 0
	n = m.G0
	c = n - 592
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+588)) = d
	m.StepsLeft = a - 1
	e = Fn1973(m, l0, l1, d, l3, d, c+588, d, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+588))
	h = *(*int32)(unsafe.Add(b, uint32(g)+20))
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = h + 16
	m.StepsLeft = a - 1
	Fn2396(m, e, l5, c+48)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = c - -64
	m.StepsLeft = a - 1
	s = Fn1974(m, e, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 4294967195 < uint32(s-300) {
		goto f
	}
	if l2&8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = i
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, l4, c+32)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(b, uint32(c)+588))
	if j != 0 {
		goto g
	}
c:
	f = 0
	if e == f {
		l = f
		goto h
	}
	k = f
i:
	m.StepsLeft = a - 1
	x = Fn2379(m, e, 3)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = k
h:
	m.G0 = c + 592
	m.StepsLeft = a
	return l
f:
	m.StepsLeft = a - 1
	Fn1902(m, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		k = 1
		goto i
	}
a:
	m.StepsLeft = a
	return 0
d:
	if l2&8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8430553, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	if l2&8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = l1
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8431282, c+16)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn1902(m, j)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, n, o, p, h, i, q, r, s, t, u, v, w, x int32
	var y, z, A, j, B, d, C, D, k int32
	var e, E, l float64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 3 {
		j = l2
		goto c
	}
	if uint32(g) < 4 {
		j = l3
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = f
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch n - 3 {
	case 0:
		goto a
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
		d = l3
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = d
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = D
l:
	m.StepsLeft = b
	return k + 28
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = j
	k = l1
	goto l
a:
	d = l2
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if A == 0 {
		d = l3
		goto b
	}
	goto a
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	c = y + 8
	goto d
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		d = l3
		goto b
	}
	goto a
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if t == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	u = Fn4376(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto m
	}
	if u == 0 {
		d = l3
		goto b
	}
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 1 < uint32(i) {
		goto a
	}
	if i == 0 {
		d = l3
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if q != 48 {
		goto a
	}
	d = l3
	goto b
f:
	e = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(e, e) != 0 {
		goto n
	}
	l = e
o:
	if base.F64_eq(l, float64(0)) != 0 {
		d = l3
		goto b
	}
	goto a
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto a
	}
	d = l3
	goto b
n:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		E = *(*float64)(unsafe.Add(a, uint32(c)))
		l = E
		goto o
	}
m:
	m.StepsLeft = b
	return 0
}
