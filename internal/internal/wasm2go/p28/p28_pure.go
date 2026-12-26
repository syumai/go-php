package p28

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p22"
	"math"
	"unsafe"
)

func Fn76(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, j, k, h, i, q, r, d, s, e, t, u, l, v, w int32
	var x, y, z, c, A, B, n, C, D, E, o, F, G, H, p, I int32
	var J int32
	var K, L int64
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if j == f {
		goto e
	}
	k = j
	h = f
	i = f
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k <= h {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+180))
	d = *(*int32)(unsafe.Add(a, uint32(r+i)))
	if d == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	e = l0 + 32 + (s-32)&-16
	m.StepsLeft = b - 1
	Fn2626(m, l0, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	l = l1 + (u-32)&-16
	K = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e))) = L
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if v != 10 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if w&33554431 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn2964(m, x+24, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	k = z
	h = h + 1
	i = i + 4
	goto g
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l2 != 0 {
		goto i
	}
	if c == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4478(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J | -2147483648
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn4610(m, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
i:
	if c != l2 {
		goto j
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4478(m, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
j:
	if c == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4478(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	goto b
}
func Fn106(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn158(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, t, f, j, u, k, v, g, l, w, n, x, d, o, y, p int32
	var z, q, h, i, A, e, r, B, s, C, D, E, F int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(c)+12))
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	j = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if j&64 != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(f)))
	k = u - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = k
	if k != 0 {
		goto d
	}
	if j&128 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4610(m, f)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if l&64 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(g)))
	n = w - 1
	*(*int32)(unsafe.Add(b, uint32(g))) = n
	if n != 0 {
		goto e
	}
	if l&128 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4610(m, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	d = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if o&64 != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	p = y - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4610(m, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	q = t & 1
	h = c + 40
	i = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if uint32(A) <= uint32(i) {
		goto k
	}
	e = *(*int32)(unsafe.Add(b, uint32(h-8)))
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if r&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)))
	s = B - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = s
	if s != 0 {
		goto c
	}
	if r&128 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4610(m, e)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	if q != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn4337(m, h)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	h = h + 24
	i = i + 1
	goto j
g:
	m.StepsLeft = a - 1
	Fn6156(m, f)
	b = m.M
	a = m.StepsLeft
	goto d
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn6156(m, g)
	b = m.M
	a = m.StepsLeft
	goto e
i:
	m.StepsLeft = a - 1
	Fn6156(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
n:
	m.StepsLeft = a - 1
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return
k:
	if q == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
l:
	m.StepsLeft = a - 1
	Fn6156(m, e)
	b = m.M
	a = m.StepsLeft
	goto c
m:
	m.StepsLeft = a - 1
	Fn4339(m, h)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn211(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, g, l, w, x, y, z, n, d, A, i, o, j, B, k int32
	var C, p, D, q, r, s, E, F, G, e, H, I, t, J, K, L int32
	var N, f, O, P, u, Q int32
	var h int64
	_ = L
	v = m.G0
	c = v - 1056
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g == 0 {
		goto a
	}
	l = 0
	m.StepsLeft = b - 1
	w = Fn2397(m, g, l, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1048)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+1040)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+1032)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+1024)) = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	y = Fn2387(m, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	n = 1024
	base.MemoryFill(m, c, int32(0), n)
	m.StepsLeft = b - 1
	d = Fn2385(m, g, c, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if d <= 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if i != 0 {
		goto e
	}
	k = d
f:
	m.StepsLeft = b - 1
	Fn4634(m, c+1024, k)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	D = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = k
	r = p
	s = D
g:
	if d != 0 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = q
	m.StepsLeft = b - 1
	F = Fn212(m, l1, c+1024, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto j
	}
	if d == 1024 {
		goto d
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if K == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn212(m, l1, c+1024, 1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if f == 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if O&64 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	u = P - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
a:
	m.G0 = c + 1056
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = o + d
	B = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	if uint32(j) < uint32(B) {
		q = j
		r = i
		s = o
		goto g
	}
	k = j
	goto f
h:
	base.MemoryCopy(m, r+s+16, c, d)
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if e == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&64 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	t = I - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn224(m *base.Module, l0 int32, l1 int32) {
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
	V = Fn4449(m, g)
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
	Fn224(m, x, aD)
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
	aw = Fn4467(m, l0, e, d)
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
	ag = Fn6131(m, j+16, c+16, G)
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
	ab = Fn4509(m, c)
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
	if l0 != 11252608 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar != 7 {
		goto k
	}
	u = c + 16
	v = 8522611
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
	as = Fn4453(m, l0, c, d)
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
func Fn332(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, y, c, e, z, f, A, g, B, h, C, D, i, u, E, F int32
	var G, H, d, j, I, k, J, l, K, n, L, N, o, v, O, P int32
	var Q, R, w, S, p, T, q, U, r, V, W, s, x, X, Y, Z int32
	t = 0
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch y - 144 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	w = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if S&w != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn342(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	d = t
	j = l1 + 12
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(I) <= uint32(d) {
		goto b
	}
	if d != 0 {
		goto h
	}
i:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn332(m, l0, Q, l2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = d + 1
	j = j + 4
	goto g
c:
	c = t
	e = l1 + 12
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(z) <= uint32(c) {
		goto b
	}
	if c != 0 {
		goto k
	}
l:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn332(m, l0, G, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = c + 1
	e = e + 4
	goto j
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(B) {
		i = g
		u = f
		goto n
	}
	h = g
o:
	m.StepsLeft = b - 1
	Fn4634(m, l0, h)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = h
	u = D
n:
	E = 124
	*(*uint8)(unsafe.Add(a, uint32(i+u+15))) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	goto l
m:
	h = 1
	goto o
a:
	m.StepsLeft = b
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(K) {
		o = l
		v = k
		goto q
	}
	n = l
r:
	m.StepsLeft = b - 1
	Fn4634(m, l0, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = n
	v = N
q:
	O = 38
	*(*uint8)(unsafe.Add(a, uint32(o+v+15))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = o
	goto i
p:
	n = 1
	goto r
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		goto s
	}
	r = w
t:
	m.StepsLeft = b - 1
	Fn4634(m, l0, r)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = r
	x = W
u:
	X = 63
	*(*uint8)(unsafe.Add(a, uint32(s+x+15))) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = s
	goto f
s:
	T = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = T + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(U) {
		s = q
		x = p
		goto u
	}
	r = q
	goto t
}
func Fn337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, p, c, q, v, w, x, y, r, z, A, d, s, B, g int32
	var C, h, D, i, E, F, j, t, G, H, I, k, J, l, K, n int32
	var L, N, u, o, O, P int32
	e = l2 + 12
	f = 1
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if !(uint32(f-1) < uint32(p)) {
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if q != 256 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if y != 64 {
		goto b
	}
	if p == f {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+4)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if z != 64 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	s = 255
	if base.B2i32(d == 91)|base.B2i32(d == 95)|(base.B2i32(uint32((d-48)&s) < 10)|base.B2i32(126 < uint32(d)))|base.B2i32(uint32((d&223-65)&s) < 26) != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	Fn329(m, l0, c, 0, l3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	e = e + 4
	f = f + 1
	goto e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(D) {
		j = h
		t = g
		goto h
	}
	i = h
i:
	m.StepsLeft = b - 1
	Fn4634(m, l0, i)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = i
	t = F
h:
	G = 123
	*(*uint8)(unsafe.Add(a, uint32(j+t+15))) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = j
	m.StepsLeft = b - 1
	Fn329(m, l0, c, 0, l3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(K) {
		u = k
		o = l
		goto k
	}
	n = l
l:
	m.StepsLeft = b - 1
	Fn4634(m, l0, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = N
	o = n
k:
	O = 125
	*(*uint8)(unsafe.Add(a, uint32(u+o+15))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = o
	goto d
f:
	if q != 64 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn343(m, l0, l1, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	i = 1
	goto i
j:
	n = 1
	goto l
}
func Fn471(m *base.Module, l0 int32, l1 int64) int64 {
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
	t = c*48 + 8643808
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
func Fn553(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		h = 9097088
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
	h = 9098112
	goto c
m:
	o = 128
	h = 9097600
	goto c
l:
	if l0 == 127 {
		c = d
		goto b
	}
	o = 128
	h = 9096576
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
	A = 9096464
	B = 9096572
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
	v = 9096352
	w = 9096460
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
func Fn559(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, x, c, j, p, y, k, z, A, q, B, C, l, D, E, r int32
	var F, G, n, s, t, H, I, J, o, K, d, L, N, u, v, O int32
	var P, w, e, f, g, h, Q int32
	i = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 11
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-4) <= 4294967292 {
		goto f
	}
	k = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto g
	}
	q = 1
	m.StepsLeft = b - 1
	B = Fn2829(m, k, c+12, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	e = 9
	f = 4
	g = k
	h = q
c:
	m.StepsLeft = b - 1
	Fn2807(m, e, h, 0, f, g)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	p = 1
	m.StepsLeft = b - 1
	Fn2806(m, p, 3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = p
		f = 0
		g = i
		h = i
		goto c
	}
a:
	m.StepsLeft = b
	return
d:
	if j == 1 {
		d = 0
		goto b
	}
	l = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto i
	}
	r = 2
	m.StepsLeft = b - 1
	F = Fn2822(m, l, c+4, r)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	e = 9
	f = 0
	g = l
	h = r
	goto c
g:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto d
b:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d != 0 {
		goto j
	}
	u = 0
k:
	m.StepsLeft = b - 1
	v = Fn547(m, L, 1, N, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	P = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if P&64 != 0 {
		goto l
	}
	w = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto h
e:
	if j != 3 {
		d = 0
		goto b
	}
	n = l0 + 80
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if s != 6 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	o = J
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	d = o
	goto b
i:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	goto e
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = K
	goto b
n:
	if s == 1 {
		o = 0
		goto o
	}
	t = 3
	m.StepsLeft = b - 1
	H = Fn2829(m, n, c+8, t)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto p
	}
	e = 9
	f = 5
	g = n
	h = t
	goto c
j:
	u = d + 16
	goto k
l:
	w = 6
	goto m
}
func Fn571(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, i, l, o, q, s, u, w, y, A, C, E, G, I, K
	_, _, _, _, _, _, _, _, _, _, _, _, _ = N, P, R, T, V, X, Z, ab, ad, af, aj, al, an
	d = m.G0
	c = d - 16
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn2229(m, 8580003, 94)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn2229(m, 8549898, 43)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn2229(m, 8573540, 7)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn565(m, 8579950, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn2229(m, 8570985, 69)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn2229(m, 8571166, 41)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn2229(m, 8570803, 20)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn2229(m, 8571055, 33)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn2229(m, 8571462, 104)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn2229(m, 8570954, 30)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn2229(m, 8570901, 52)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn2229(m, 8570758, 44)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn2229(m, 8570596, 93)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn2229(m, 8570824, 52)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn2229(m, 8571590, 22)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn2229(m, 8571567, 22)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn2229(m, 8571089, 32)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn2229(m, 8571122, 43)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn2229(m, 8570877, 23)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn2229(m, 8571297, 62)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn2229(m, 8571360, 48)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn2229(m, 8571208, 88)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn2229(m, 8571409, 20)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn2229(m, 8571430, 31)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn2229(m, 8570690, 67)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ad = Fn2229(m, 8388700, 140)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn2229(m, 8571620, 341)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn565(m, 8573471, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8555299
	m.StepsLeft = a - 1
	Fn565(m, 8535112, c)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aj = Fn2229(m, 8549712, 59)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	al = Fn2229(m, 8573548, 8)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	an = Fn2229(m, 8579975, 27)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
}
func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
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
	Fn597(m, l0, 519, 8516573)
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
	c = Fn4618(m, 1, l2+2)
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
	Fn4610(m, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn597(m, l0, 519, 8516573)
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
	*(*int32)(unsafe.Add(b, _consts[1])) = 0
	m.StepsLeft = a - 1
	I = Fn6126(m, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, _consts[1]))
	m.StepsLeft = a - 1
	Fn4610(m, c)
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
	Fn597(m, l0, 550, 8490978)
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
func Fn621(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn2928(m, 8496298, l1+16)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	m.StepsLeft = a
	return 11252440
b:
	m.StepsLeft = a
	return l4
a:
	m.StepsLeft = a - 1
	aE = Fn2549(m, l0, l1, l2, l3, l4)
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
	an = Fn6131(m, l1+16, 8481320, 18)
	b = m.M
	a = m.StepsLeft
	e = base.B2i32(an == 0)
	goto f
l:
	y = 16
	m.StepsLeft = a - 1
	am = Fn6131(m, l1+y, 8481339, y)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(am == 0)
	goto c
k:
	m.StepsLeft = a - 1
	al = Fn6131(m, l1+16, 8424945, 11)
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
	ak = Fn6131(m, l1+16, 8498334, 3)
	b = m.M
	a = m.StepsLeft
	if ak == 0 {
		goto e
	}
	c = d
	goto c
i:
	m.StepsLeft = a - 1
	aj = Fn6131(m, l1+16, 8403488, 7)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto e
	}
	c = d
	goto c
h:
	m.StepsLeft = a - 1
	ai = Fn6131(m, l1+16, 8401593, 5)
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
	w = 8481339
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
	t = 8481320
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
	q = 8424945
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
	Fn809(m, ay, l4)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	goto b
o:
	l = l1 + 16
	n = 8498334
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
	Fn808(m, av, aw, l4)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	goto b
q:
	i = l1 + 16
	j = 8403488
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
	Fn808(m, as, at, l4)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	goto b
p:
	f = l1 + 16
	g = 8401593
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
	Fn808(m, ap, aq, l4)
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
func Fn709(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a4, p, D, E, h, d, t, ah, a5, a6, a7, a8, a9, ba, bb int32
	var bc, k, ai, q, bd, aj, F, be, ak, G, bf, al, H, bg, am, I int32
	var bh, an, J, bi, ao, ap, bj, K, aq, bk, ar, as, y, bl, L, bm int32
	var bn, u, bo, N, O, at, i, e, v, au, bp, bq, br, bs, bt, bu int32
	var bv, bw, l, av, r, bx, aw, P, by, ax, Q, bz, ay, R, bA, az int32
	var S, bB, aA, T, bC, aB, aC, bD, U, aD, bE, aE, aF, z, bF, V int32
	var bG, bH, A, bI, W, X, aG, j, f, w, aH, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, n, aI, s, bR, aJ, Y, bS, aK, Z, bT, aL, aa, bU int32
	var aM, ab, bV, aN, ac, bW, aO, aP, bX, ad, aQ, bY, aR, aS, B, bZ int32
	var ae, b0, b1, x, b2, b3, aT, aU, b4, aV, b5, o, b6, b7, b8, af int32
	var C, b9, aW, ca, aX, cb, cc, aY, aZ, a0, cd, ce, cf, cg, ag, a1 int32
	var ch, ci, a2, cj, a3, ck, cl, cm, c int32
	_ = cf
	g = 0
	a4 = m.G0
	p = a4 - 16
	m.G0 = p
	D = 8481361
	E = 4
	h = 5381
	d = g
	t = g
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = E + t
	if 8 <= uint32(ah) {
		goto B
	}
	q = D - t
	switch ah - 1 {
	case 0:
		goto C
	case 1:
		an = h
		J = q
		goto f
	case 2:
		goto D
	case 3:
		al = h
		H = q
		goto g
	case 4:
		goto E
	case 5:
		aj = h
		F = q
		goto h
	case 6:
		goto F
	default:
		K = h
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = aq + (bk|K)<<2
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == -1 {
		goto I
	}
	y = as + aq
	bl = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bl != K|-2147483648 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if L == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bm != E {
		goto c
	}
	m.StepsLeft = b - 1
	bn = Fn6131(m, L+16, D, E)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		u = y
		goto i
	}
c:
	ar = y + 12
	goto H
a:
	m.G0 = p + 16
	m.StepsLeft = b
	return c
J:
	if u == 0 {
		c = g
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bo != 6 {
		c = g
		goto a
	}
	N = 8483235
	O = 13
	at = 0
	i = 5381
	e = at
	v = at
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = O + v
	if 8 <= uint32(au) {
		goto L
	}
	r = N - v
	switch au - 1 {
	case 0:
		goto M
	case 1:
		aA = i
		T = r
		goto j
	case 2:
		goto N
	case 3:
		ay = i
		R = r
		goto k
	case 4:
		goto O
	case 5:
		aw = i
		P = r
		goto l
	case 6:
		goto P
	default:
		U = i
	}
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = aD + (bE|U)<<2
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF == -1 {
		goto S
	}
	z = aF + aD
	bF = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bF != U|-2147483648 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if V == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bG != O {
		goto d
	}
	m.StepsLeft = b - 1
	bH = Fn6131(m, V+16, N, O)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		A = z
		goto m
	}
d:
	aE = z + 12
	goto R
B:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[3]))))
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))))
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))))
	k = 33
	ai = 8
	h = a5 + (a6+(a7+(a8+(a9+(ba+(bb+(bc+h*k)*k)*k)*k)*k)*k)*k)*k
	d = d + ai
	t = t - ai
	goto A
n:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	K = bj + ao*33
	goto G
f:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	ao = bi + an*33
	ap = J + 1
	goto n
o:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	an = bh + am*33
	J = I + 1
	goto f
g:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	am = bg + al*33
	I = H + 1
	goto o
p:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	al = bf + ak*33
	H = G + 1
	goto g
h:
	be = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	ak = be + aj*33
	G = F + 1
	goto p
F:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))))
	aj = bd + h*33
	F = D - t + 1
	goto h
C:
	ao = h
	ap = q
	goto n
D:
	am = h
	I = q
	goto o
E:
	ak = h
	G = q
	goto p
i:
	goto J
I:
	u = 0
	goto i
T:
	if A == 0 {
		c = g
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if bI != 4 {
		c = g
		goto a
	}
	W = 8485030
	X = 8
	aG = 0
	j = 5381
	f = aG
	w = aG
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = X + w
	if 8 <= uint32(aH) {
		goto V
	}
	s = W - w
	switch aH - 1 {
	case 0:
		goto W
	case 1:
		aN = j
		ac = s
		goto q
	case 2:
		goto X
	case 3:
		aL = j
		aa = s
		goto r
	case 4:
		goto Y
	case 5:
		aJ = j
		Y = s
		goto s
	case 6:
		goto Z
	default:
		ad = j
	}
aa:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = aQ + (bY|ad)<<2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == -1 {
		goto ac
	}
	B = aS + aQ
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bZ != ad|-2147483648 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ae == 0 {
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if b0 != X {
		goto e
	}
	m.StepsLeft = b - 1
	b1 = Fn6131(m, ae+16, W, X)
	a = m.M
	b = m.StepsLeft
	if b1 == 0 {
		x = B
		goto t
	}
e:
	aR = B + 12
	goto ab
L:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))))
	bt = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))))
	bv = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
	bw = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))))
	l = 33
	av = 8
	i = bp + (bq+(br+(bs+(bt+(bu+(bv+(bw+i*l)*l)*l)*l)*l)*l)*l)*l
	e = e + av
	v = v - av
	goto K
u:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(aC))))
	U = bD + aB*33
	goto Q
j:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	aB = bC + aA*33
	aC = T + 1
	goto u
v:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aA = bB + az*33
	T = S + 1
	goto j
k:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	az = bA + ay*33
	S = R + 1
	goto v
w:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	ay = bz + ax*33
	R = Q + 1
	goto k
l:
	by = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	ax = by + aw*33
	Q = P + 1
	goto w
P:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))))
	aw = bx + i*33
	P = N - v + 1
	goto l
M:
	aB = i
	aC = r
	goto u
N:
	az = i
	S = r
	goto v
O:
	ax = i
	Q = r
	goto w
m:
	goto T
S:
	A = 0
	goto m
ad:
	if x == 0 {
		c = g
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if b2 != 6 {
		c = g
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	switch b3 - 1 {
	case 0, 1:
		goto ae
	case 2:
		goto af
	default:
		c = g
		goto a
	}
V:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
	bL = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))))
	bM = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))))
	bN = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	bO = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))))
	bP = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))))
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))))
	n = 33
	aI = 8
	j = bJ + (bK+(bL+(bM+(bN+(bO+(bP+(bQ+j*n)*n)*n)*n)*n)*n)*n)*n
	f = f + aI
	w = w - aI
	goto U
x:
	bX = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	ad = bX + aO*33
	goto aa
q:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	aO = bW + aN*33
	aP = ac + 1
	goto x
y:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	aN = bV + aM*33
	ac = ab + 1
	goto q
r:
	bU = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aM = bU + aL*33
	ab = aa + 1
	goto y
z:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aL = bT + aK*33
	aa = Z + 1
	goto r
s:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aK = bS + aJ*33
	Z = Y + 1
	goto z
Z:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))))
	aJ = bR + j*33
	Y = W - w + 1
	goto s
W:
	aO = j
	aP = s
	goto x
X:
	aM = j
	ab = s
	goto y
Y:
	aK = j
	Z = s
	goto z
t:
	goto ad
ac:
	x = 0
	goto t
af:
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	aY = *(*int32)(unsafe.Add(a, _consts[26]))
	if aY != 0 {
		goto ag
	}
	aZ = 9004296
ah:
	m.StepsLeft = b - 1
	a0 = Fn671(m, cc+16, aZ)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	if a0 == 0 {
		c = g
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	cf = Fn2846(m, p, ce)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = 16
	*(*int32)(unsafe.Add(a, uint32(ag-a1))) = a0
	*(*int32)(unsafe.Add(a, uint32(ag-20))) = 3
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(ag-24))) = uint8(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	cj = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	a3 = 0
	m.StepsLeft = b - 1
	ck = Fn693(m, ci, a2+a1, cj, a3, p, a3)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4337(m, p)
	a = m.M
	b = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	c = ck
	goto a
ae:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	aU = 16
	b4 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	m.StepsLeft = b - 1
	o = Fn4521(m, aT+aU, b4, 8570557, 1, aV+aU, b5)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	af = 0
	m.StepsLeft = b - 1
	C = Fn693(m, b7, o+16, b8, af, af, af)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aW&64 != 0 {
		c = C
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = ca - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		c = C
		goto a
	}
	if aW&128 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn4610(m, o)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb == 0 {
		c = C
		goto a
	}
b:
	m.StepsLeft = b
	return 0
ai:
	m.StepsLeft = b - 1
	Fn6156(m, o)
	a = m.M
	b = m.StepsLeft
	c = C
	goto a
ag:
	aZ = aY
	goto ah
}
func Fn745(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn2822(m, h, c+12, l)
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
	D = Fn2822(m, i, c+8, n)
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
	H = Fn2822(m, j, c+4, o)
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
	L = Fn2822(m, k, c, p)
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
	Fn2807(m, s, r, t, t, q)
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
	u = Fn642(m, P)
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
	Fn744(m, c+16, R, S, T, U)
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
	Fn2806(m, 2, 4)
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
func Fn780(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, U, e, s, V, t, W, X, u, v, w, x, Y, Z, f, aa int32
	var ab, ac, d, y, h, ad, ae, c, z, A, B, C, i, j, D, E int32
	var F, k, G, H, l, n, I, J, K, o, L, N, af, O, p, q int32
	var P, Q, R, r, S, T, ag, ah, ai int32
	g = 0
	U = m.G0
	e = U - 16
	m.G0 = e
	s = 1
	V = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if V != s {
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if X == 7 {
		goto e
	}
	u = 9
	v = 6
	w = 1
	x = l0 + 48
f:
	m.StepsLeft = a - 1
	Fn2807(m, u, w, 0, v, x)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
g:
	m.G0 = e + 16
	m.StepsLeft = a
	return
e:
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = Z - 16
	f = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	Fn777(m, e+12, f)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(f)+20))
	ac = *(*int32)(unsafe.Add(b, uint32(f)+16))
	d = ac
	y = g
	h = ab
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if ad&4 != 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(b, uint32(d)+20))
	c = ae
	z = d + 24
j:
	if c == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if base.B2i32(A == 0)|base.B2i32(A == 10) != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch B - 1 {
	case 0:
		goto k
	case 1, 2, 4:
		goto b
	case 3:
		goto l
	case 5:
		goto m
	default:
	}
	if B != 11 {
		goto b
	}
	C = c + 16
	i = C
	j = 8471665
	D = 11
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	F = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if E == F {
		goto o
	}
	H = E - F
p:
	if H == 0 {
		goto a
	}
	l = C
	n = 8471597
	I = 11
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if J == K {
		goto r
	}
	N = J - K
s:
	if N != 0 {
		goto b
	}
a:
	d = z
	y = c
	h = h - 1
	goto h
d:
	t = 1
	m.StepsLeft = a - 1
	Fn2806(m, t, t)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		u = s
		v = g
		w = g
		x = 0
		goto f
	}
c:
	m.StepsLeft = a
	return
i:
	c = y
	z = d + 16
	goto j
b:
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn715(m, ah, c, d)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	goto a
l:
	ag = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if ag == 1937334628 {
		goto a
	}
	goto b
m:
	p = c + 16
	q = 8401557
	P = 6
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if Q == R {
		goto u
	}
	T = Q - R
v:
	if T != 0 {
		goto b
	}
	goto a
k:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	O = af - 100
	if base.B2i32(21 < uint32(O))|base.B2i32(int32(1)<<(uint(O)%32)&2130485 == 0) != 0 {
		goto b
	}
	goto a
o:
	k = 1
	G = D - k
	if G != 0 {
		i = i + k
		j = j + k
		D = G
		goto n
	}
	H = 0
	goto p
r:
	o = 1
	L = I - o
	if L != 0 {
		l = l + o
		n = n + o
		I = L
		goto q
	}
	N = 0
	goto s
u:
	r = 1
	S = P - r
	if S != 0 {
		p = p + r
		q = q + r
		P = S
		goto t
	}
	T = 0
	goto v
}
func Fn831(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn2822(m, d, c+12, k)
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
	Fn2807(m, l, o, p, p, n)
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
	v = *(*int32)(unsafe.Add(a, _consts[28]))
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
	D = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if D == 0 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if E&1 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[31]))
	if q != 0 {
		goto k
	}
	f = 0
l:
	F = *(*int32)(unsafe.Add(a, _consts[32]))
	if f != 0 {
		goto m
	}
	r = 0
	m.StepsLeft = b - 1
	Fn5906(m, r, 2, 8403440, r)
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
	Fn2806(m, 0, i)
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
	I = *(*int32)(unsafe.Add(a, _consts[33]))
	if I != 0 {
		goto o
	}
	t = e
p:
	L = 11248840
	u = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = t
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
	Fn5906(m, 0, 2, 8561353, c)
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
	Fn5906(m, s, 2, 8410029, s)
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
func Fn864(m *base.Module, l0 int32, l1 int32) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	s := m.M
	var aX, x, Z, aY, aa, aZ, ab, I, a0, ac, a1, a2, ad, ae, af, ag int32
	var a3, ah, y, ai, J, j, z, aj, K, k, A, ak, L, l int32
	var al, n, d, am, B, C, an, a, N, ao, o, ap, aq, ar, t, as float64
	var at, O, au, av, aw, ax, P, p, e, ay, D, E, az, b, Q, aA float64
	var q, aB, aC, aD, u, aE, aF, R, aG, aH, aI, aJ, S, h, f, aK float64
	var F, G, aL, c, T, aM, r, aN, aO, aP, v, aQ, aR, U, aS, aT float64
	var aU, aV, V, i, w, aW float64
	var H, W, X, Y int64
	aX = m.G0
	x = aX - 16
	m.G0 = x
	Z = 1
	aY = *(*int32)(unsafe.Add(s, uint32(l0)+28))
	if aY != Z {
		goto p
	}
	I = l0 + 48
	a0 = int32(*(*uint8)(unsafe.Add(s, uint32(l0)+56)))
	if a0 == 5 {
		ah = I
		goto e
	}
	ac = 1
	m.StepsLeft = g - 1
	a1 = Fn2825(m, I, x+8, ac)
	s = m.M
	g = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto f
	}
	if a1 != 0 {
		goto q
	}
	ad = ac
	ae = 9
	af = I
	ag = 20
r:
	m.StepsLeft = g - 1
	Fn2807(m, ae, ad, 0, ag, af)
	s = m.M
	g = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto f
	}
s:
	m.G0 = x + 16
	m.StepsLeft = g
	return
e:
	al = *(*float64)(unsafe.Add(s, uint32(ah)))
	*(*int32)(unsafe.Add(s, uint32(l1)+8)) = 5
	n = base.F64_abs(al)
	H = base.I64_reinterpret_f64(n)
	if 4603122931675955200 <= uint64(H) {
		goto t
	}
	if 4598272728187797504 <= uint64(H) {
		goto u
	}
	if uint64(H) < 4503599627370496 {
		w = n
		goto d
	}
	f = base.F64_mul(n, float64(-2))
	Y = base.I64_reinterpret_f64(f)
	A = base.I32_wrap_i64(int64(uint64(Y)>>32)) & 2147483647
	if 1078159482 <= uint32(A) {
		goto v
	}
	if uint32(A) < 1071001155 {
		goto w
	}
	if 1072734897 < uint32(A) {
		goto g
	}
	if 0 <= Y {
		goto x
	}
	L = -1
	F = float64(-1.9082149292705877e-10)
	G = base.F64_add(f, float64(0.6931471803691238))
h:
	aL = base.F64_sub(G, F)
	c = aL
	l = L
	T = base.F64_sub(base.F64_sub(G, aL), F)
y:
	aM = base.F64_mul(c, float64(0.5))
	r = base.F64_mul(c, aM)
	aN = base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aO = base.F64_sub(float64(3), base.F64_mul(aN, aM))
	aP = base.F64_mul(r, base.F64_div(base.F64_sub(aN, aO), base.F64_sub(float64(6), base.F64_mul(c, aO))))
	if l == 0 {
		goto z
	}
	v = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(aP, T)), T), r)
	switch l + 1 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	}
	aR = base.F64_reinterpret_i64(base.I64_extend_i32_u(l+1023) << 52)
	if 57 <= uint32(l) {
		goto C
	}
	aT = float64(1)
	aU = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-l) << 52)
	if uint32(l) <= 19 {
		goto D
	}
	aV = base.F64_add(base.F64_sub(c, base.F64_add(v, aU)), aT)
E:
	V = base.F64_mul(aV, aR)
i:
	i = V
a:
	w = base.F64_div(base.F64_neg(i), base.F64_add(i, float64(2)))
d:
	if base.I64_reinterpret_f64(al) < 0 {
		goto F
	}
	aW = w
G:
	*(*float64)(unsafe.Add(s, uint32(l1))) = aW
	goto s
q:
	ah = x + 8
	goto e
p:
	aa = 1
	m.StepsLeft = g - 1
	Fn2806(m, aa, aa)
	s = m.M
	g = m.StepsLeft
	aZ = m.ExcPending
	if aZ == 0 {
		ab = 0
		ad = ab
		ae = Z
		af = 0
		ag = ab
		goto r
	}
f:
	m.StepsLeft = g
	return
t:
	if 4626322721511309312 <= uint64(H) {
		goto H
	}
	d = base.F64_add(n, n)
	W = base.I64_reinterpret_f64(d)
	y = base.I32_wrap_i64(int64(uint64(W)>>32)) & 2147483647
	if 1078159482 <= uint32(y) {
		goto I
	}
	if uint32(y) < 1071001155 {
		goto J
	}
	if 1072734897 < uint32(y) {
		goto j
	}
	if 0 <= W {
		goto K
	}
	J = -1
	B = float64(-1.9082149292705877e-10)
	C = base.F64_add(d, float64(0.6931471803691238))
k:
	an = base.F64_sub(C, B)
	a = an
	j = J
	N = base.F64_sub(base.F64_sub(C, an), B)
L:
	ao = base.F64_mul(a, float64(0.5))
	o = base.F64_mul(a, ao)
	ap = base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aq = base.F64_sub(float64(3), base.F64_mul(ap, ao))
	ar = base.F64_mul(o, base.F64_div(base.F64_sub(ap, aq), base.F64_sub(float64(6), base.F64_mul(a, aq))))
	if j == 0 {
		goto M
	}
	t = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(ar, N)), N), o)
	switch j + 1 {
	case 0:
		goto N
	default:
	case 2:
		goto O
	}
	at = base.F64_reinterpret_i64(base.I64_extend_i32_u(j+1023) << 52)
	if 57 <= uint32(j) {
		goto P
	}
	av = float64(1)
	aw = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-j) << 52)
	if uint32(j) <= 19 {
		goto Q
	}
	ax = base.F64_add(base.F64_sub(a, base.F64_add(t, aw)), av)
R:
	P = base.F64_mul(ax, at)
l:
	p = P
b:
	w = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(p, float64(2))))
	goto d
H:
	w = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), n), float64(1))
	goto d
J:
	if uint32(y) < 1016070144 {
		P = d
		goto l
	}
	a = d
	j = 0
	N = float64(0)
	goto L
j:
	ai = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), d)))
	am = base.F64_convert_i32_s(ai)
	J = ai
	B = base.F64_mul(am, float64(1.9082149292705877e-10))
	C = base.F64_add(d, base.F64_mul(am, float64(-0.6931471803691238)))
	goto k
I:
	if base.F64_ne(d, d) != 0 {
		P = d
		goto l
	}
	if W < 0 {
		goto S
	}
	if base.F64_gt(d, float64(709.782712893384)) == 0 {
		goto j
	}
	p = base.F64_mul(d, float64(8.98846567431158e+307))
	goto b
S:
	p = float64(-1)
	goto b
K:
	J = 1
	B = float64(1.9082149292705877e-10)
	C = base.F64_add(d, float64(-0.6931471803691238))
	goto k
M:
	p = base.F64_sub(a, base.F64_sub(base.F64_mul(a, ar), o))
	goto b
O:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto T
	}
	as = base.F64_sub(a, t)
	p = base.F64_add(base.F64_add(as, as), float64(1))
	goto b
N:
	p = base.F64_add(base.F64_mul(base.F64_sub(a, t), float64(0.5)), float64(-0.5))
	goto b
T:
	p = base.F64_mul(base.F64_sub(t, base.F64_add(a, float64(0.5))), float64(-2))
	goto b
P:
	O = base.F64_add(base.F64_sub(a, t), float64(1))
	if j == 1024 {
		goto U
	}
	au = base.F64_mul(O, at)
V:
	p = base.F64_add(au, float64(-1))
	goto b
U:
	au = base.F64_mul(base.F64_add(O, O), float64(8.98846567431158e+307))
	goto V
Q:
	ax = base.F64_add(base.F64_sub(av, aw), base.F64_sub(a, t))
	goto R
u:
	e = base.F64_add(n, n)
	X = base.I64_reinterpret_f64(e)
	z = base.I32_wrap_i64(int64(uint64(X)>>32)) & 2147483647
	if 1078159482 <= uint32(z) {
		goto W
	}
	if uint32(z) < 1071001155 {
		goto X
	}
	if 1072734897 < uint32(z) {
		goto m
	}
	if 0 <= X {
		goto Y
	}
	K = -1
	D = float64(-1.9082149292705877e-10)
	E = base.F64_add(e, float64(0.6931471803691238))
n:
	az = base.F64_sub(E, D)
	b = az
	k = K
	Q = base.F64_sub(base.F64_sub(E, az), D)
Z:
	aA = base.F64_mul(b, float64(0.5))
	q = base.F64_mul(b, aA)
	aB = base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aC = base.F64_sub(float64(3), base.F64_mul(aB, aA))
	aD = base.F64_mul(q, base.F64_div(base.F64_sub(aB, aC), base.F64_sub(float64(6), base.F64_mul(b, aC))))
	if k == 0 {
		goto aa
	}
	u = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(aD, Q)), Q), q)
	switch k + 1 {
	case 0:
		goto ab
	default:
	case 2:
		goto ac
	}
	aF = base.F64_reinterpret_i64(base.I64_extend_i32_u(k+1023) << 52)
	if 57 <= uint32(k) {
		goto ad
	}
	aH = float64(1)
	aI = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-k) << 52)
	if uint32(k) <= 19 {
		goto ae
	}
	aJ = base.F64_add(base.F64_sub(b, base.F64_add(u, aI)), aH)
af:
	S = base.F64_mul(aJ, aF)
o:
	h = S
c:
	w = base.F64_div(h, base.F64_add(h, float64(2)))
	goto d
X:
	if uint32(z) < 1016070144 {
		S = e
		goto o
	}
	b = e
	k = 0
	Q = float64(0)
	goto Z
m:
	aj = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(e, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), e)))
	ay = base.F64_convert_i32_s(aj)
	K = aj
	D = base.F64_mul(ay, float64(1.9082149292705877e-10))
	E = base.F64_add(e, base.F64_mul(ay, float64(-0.6931471803691238)))
	goto n
W:
	if base.F64_ne(e, e) != 0 {
		S = e
		goto o
	}
	if X < 0 {
		goto ag
	}
	if base.F64_gt(e, float64(709.782712893384)) == 0 {
		goto m
	}
	h = base.F64_mul(e, float64(8.98846567431158e+307))
	goto c
ag:
	h = float64(-1)
	goto c
Y:
	K = 1
	D = float64(1.9082149292705877e-10)
	E = base.F64_add(e, float64(-0.6931471803691238))
	goto n
aa:
	h = base.F64_sub(b, base.F64_sub(base.F64_mul(b, aD), q))
	goto c
ac:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto ah
	}
	aE = base.F64_sub(b, u)
	h = base.F64_add(base.F64_add(aE, aE), float64(1))
	goto c
ab:
	h = base.F64_add(base.F64_mul(base.F64_sub(b, u), float64(0.5)), float64(-0.5))
	goto c
ah:
	h = base.F64_mul(base.F64_sub(u, base.F64_add(b, float64(0.5))), float64(-2))
	goto c
ad:
	R = base.F64_add(base.F64_sub(b, u), float64(1))
	if k == 1024 {
		goto ai
	}
	aG = base.F64_mul(R, aF)
aj:
	h = base.F64_add(aG, float64(-1))
	goto c
ai:
	aG = base.F64_mul(base.F64_add(R, R), float64(8.98846567431158e+307))
	goto aj
ae:
	aJ = base.F64_add(base.F64_sub(aH, aI), base.F64_sub(b, u))
	goto af
w:
	if uint32(A) < 1016070144 {
		V = f
		goto i
	}
	c = f
	l = 0
	T = float64(0)
	goto y
g:
	ak = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(f, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), f)))
	aK = base.F64_convert_i32_s(ak)
	L = ak
	F = base.F64_mul(aK, float64(1.9082149292705877e-10))
	G = base.F64_add(f, base.F64_mul(aK, float64(-0.6931471803691238)))
	goto h
v:
	if base.F64_ne(f, f) != 0 {
		V = f
		goto i
	}
	if Y < 0 {
		goto ak
	}
	if base.F64_gt(f, float64(709.782712893384)) == 0 {
		goto g
	}
	i = base.F64_mul(f, float64(8.98846567431158e+307))
	goto a
ak:
	i = float64(-1)
	goto a
x:
	L = 1
	F = float64(1.9082149292705877e-10)
	G = base.F64_add(f, float64(-0.6931471803691238))
	goto h
z:
	i = base.F64_sub(c, base.F64_sub(base.F64_mul(c, aP), r))
	goto a
B:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto al
	}
	aQ = base.F64_sub(c, v)
	i = base.F64_add(base.F64_add(aQ, aQ), float64(1))
	goto a
A:
	i = base.F64_add(base.F64_mul(base.F64_sub(c, v), float64(0.5)), float64(-0.5))
	goto a
al:
	i = base.F64_mul(base.F64_sub(v, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
C:
	U = base.F64_add(base.F64_sub(c, v), float64(1))
	if l == 1024 {
		goto am
	}
	aS = base.F64_mul(U, aR)
an:
	i = base.F64_add(aS, float64(-1))
	goto a
am:
	aS = base.F64_mul(base.F64_add(U, U), float64(8.98846567431158e+307))
	goto an
D:
	aV = base.F64_add(base.F64_sub(aT, aU), base.F64_sub(c, v))
	goto E
F:
	aW = base.F64_neg(w)
	goto G
}
func Fn954(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = *(*int32)(unsafe.Add(b, _consts[34]))
	if U == 0 {
		*(*int32)(unsafe.Add(b, _consts[34])) = 28034768
	} else {
	}
	m.StepsLeft = a - 1
	V = Fn6137(m, l, r)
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
func Fn955(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = *(*int32)(unsafe.Add(b, _consts[34]))
	if U == 0 {
		*(*int32)(unsafe.Add(b, _consts[34])) = 28034768
	} else {
	}
	m.StepsLeft = a - 1
	G = Fn6137(m, l, r)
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
func Fn986(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, q, r, s, d, t, h, u, v, w, e, x, y, z int32
	var A, B, C, D, E, F, f, i, j, k, G, H, I, J, g, l int32
	var n int32
	var K, L, N, O int64
	_, _ = r, z
	o = m.G0
	b = o - 48
	m.G0 = b
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[35])) = 2
	*(*int32)(unsafe.Add(a, _consts[36])) = b
	*(*int32)(unsafe.Add(a, _consts[37])) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	m.StepsLeft = c - 1
	r = Fn4109(m, 11247672, 11247720)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d&254 != 2 {
		k = d
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if t == 0 {
		goto c
	}
	e = d
d:
	if e != 2 {
		k = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	m.StepsLeft = c - 1
	z = Fn4109(m, 11247672, 11247720)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B == 4 {
		goto e
	}
	m.StepsLeft = c - 1
	D = Fn4350(m, b, 0)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4337(m, b)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = D
f:
	if 0 <= f {
		goto g
	}
	i = 1
h:
	if f != 0 {
		goto i
	}
	j = 0
j:
	n = j
k:
	m.G0 = b + 48
	m.StepsLeft = c
	return n
a:
	m.StepsLeft = c
	return 0
b:
	if k == 4 {
		goto l
	}
	m.StepsLeft = c - 1
	H = Fn4350(m, b, 0)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4337(m, b)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = H
m:
	l = 0
	n = base.B2i32(l < g) - base.B2i32(g < l)
	goto k
c:
	h = 0
	m.StepsLeft = c - 1
	Fn5906(m, h, 8192, 8448440, h)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	e = w
	goto d
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	f = C
	goto f
g:
	i = -1
	goto h
i:
	j = i
	goto j
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	g = G
	goto m
}
func Fn1022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn2810(m, l1, 8508720, u)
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
	E = Fn4410(m, i, l2, l3)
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
	f = *(*int32)(unsafe.Add(a, _consts[39]))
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
	B = Fn4101(m, k, l1)
	a = m.M
	b = m.StepsLeft
	l = B
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	n = 0
	m.StepsLeft = b - 1
	Fn5906(m, n, 2, 8555456, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[40]))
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
	A = Fn4095(m, f)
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
	g = *(*int32)(unsafe.Add(a, _consts[39]))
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
	O = Fn4101(m, q, l1)
	a = m.M
	b = m.StepsLeft
	r = O
u:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	s = 0
	m.StepsLeft = b - 1
	Fn5906(m, s, 2, 8505704, d+16)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[40]))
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
	N = Fn4095(m, g)
	a = m.M
	b = m.StepsLeft
	q = N
	goto t
f:
	t = 0
	m.StepsLeft = b - 1
	Fn2810(m, l1, 8508758, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	c = t
	goto a
}
func Fn1117(m *base.Module, l0 int32, l1 int32) {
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
	E = Fn2822(m, e, c+28, k)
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
	H = Fn2822(m, f, c+24, n)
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
	L = *(*int32)(unsafe.Add(a, _consts[41]))
	if p != L {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[42]))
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
	T = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn2807(m, w, v, x, x, u)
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
	Fn2806(m, i, i)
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
	Fn2810(m, 2, 8560638, 0)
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
func Fn1134(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, G, aa, ab, ac, cb int64
	var cc, d, c, cd, e, ce, p, cf, cg, ad, ae, a8, ch, af, H, a9 int32
	var q, ag, ba, bb, i, ah, ai, bc, ci, aj, I, bd, r, ak, be, bf int32
	var bg, al, am, bh, cj, an, J, bi, s, ao, bj, bk, j, ap, aq, bl int32
	var ck, ar, K, bm, t, as, bn, bo, at, au, bp, cl, av, L, bq, u int32
	var aw, br, bs, cm, v, cn, co, ax, ay, bt, cp, az, N, bu, w, aA int32
	var bv, bw, O, cq, P, cr, x, bx, by, bz, bA, aB, cs, Q, ct, R int32
	var cu, bB, S, cv, aC, k, bC, bD, bE, bF, aD, bG, bH, bI, aE, bJ int32
	var bK, cw, y, l, aF, bL, bM, cx, aG, T, bN, z, aH, bO, bP, cy int32
	var cz, f, aI, aJ, bQ, cA, aK, U, bR, A, aL, bS, bT, n, cB, B int32
	var cC, cD, g, aM, aN, bU, cE, aO, V, bV, C, aP, bW, bX, cF, h int32
	var aQ, aR, aS, bY, cG, aT, W, bZ, D, aU, b0, b1, b2, o, cH, E int32
	var aV, X, b3, b4, b5, b6, b7, b8, b9, F, Y, Z, cI, cJ, cK, cL int32
	var cM, cN, ca, cO, aW, aX int32
	_, _, _ = cf, cn, cC
	aY = 0
	cc = m.G0
	d = cc - 192
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+188)) = l0
	c = d + 96
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = 3285377520
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(b, uint32(c))) = -1167088121787636991
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	e = d + 80
	ce = m.G0
	p = ce - 16
	m.G0 = p
	if e != 0 {
		goto p
	}
q:
	m.G0 = p + 16
	ad = 16
	ae = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a8 = ae + 128
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = a8
	ch = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = ch + base.B2i32(uint32(a8) < uint32(ae)) + 0
	af = int32(uint32(ae)>>3) & 63
	H = 64 - af
	if uint32(ad) < uint32(H) {
		goto r
	}
	a9 = d + 124
	if H != 0 {
		goto s
	}
t:
	m.StepsLeft = a - 1
	Fn919(m, c, a9)
	b = m.M
	a = m.StepsLeft
	q = H
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ad) <= uint32(q+63) {
		goto v
	}
	m.StepsLeft = a - 1
	Fn919(m, c, e+q)
	b = m.M
	a = m.StepsLeft
	q = q - -64
	goto u
p:
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = 0
	m.StepsLeft = a - 1
	cf = Fn5983(m, 0, 1000, p+8)
	b = m.M
	a = m.StepsLeft
	aZ = *(*int64)(unsafe.Add(b, uint32(p)+8))
	a0 = 1000000000
	a1 = base.I64_div_u_s(aZ, a0)
	*(*int64)(unsafe.Add(b, uint32(e))) = a1
	cg = base.I32_div_u_s(base.I32_wrap_i64(aZ-a1*a0), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = base.I64_extend_i32_u(cg)
	goto q
w:
	if cd == 0 {
		goto x
	}
	h = d + 96
	aQ = l0 + 1
	aR = 20
	aS = *(*int32)(unsafe.Add(b, uint32(h)+20))
	bY = aS + 160
	*(*int32)(unsafe.Add(b, uint32(h)+20)) = bY
	cG = *(*int32)(unsafe.Add(b, uint32(h)+24))
	*(*int32)(unsafe.Add(b, uint32(h)+24)) = cG + base.B2i32(uint32(bY) < uint32(aS)) + 0
	aT = int32(uint32(aS)>>3) & 63
	W = 64 - aT
	if uint32(aR) < uint32(W) {
		goto y
	}
	bZ = d + 124
	if W != 0 {
		goto z
	}
A:
	m.StepsLeft = a - 1
	Fn919(m, h, bZ)
	b = m.M
	a = m.StepsLeft
	D = W
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aR) <= uint32(D+63) {
		goto C
	}
	m.StepsLeft = a - 1
	Fn919(m, h, aQ+D)
	b = m.M
	a = m.StepsLeft
	D = D - -64
	goto B
c:
	bb = ad - ag
	if bb != 0 {
		goto D
	}
E:
	goto w
r:
	ag = 0
	ba = af
	goto c
s:
	base.MemoryCopy(m, af+a9, e, H)
	goto t
v:
	ag = q
	ba = 0
	goto c
D:
	base.MemoryCopy(m, c+ba+28, e+ag, bb)
	goto E
d:
	o = d + 96
	cH = m.G0
	E = cH - 16
	m.G0 = E
	aV = *(*int32)(unsafe.Add(b, uint32(o)+20))
	X = 16711935
	b3 = 8
	b4 = 24
	*(*int32)(unsafe.Add(b, uint32(E)+12)) = base.I32_rotr(aV&X, b3) | base.I32_rotr(aV, b4)&X
	b5 = *(*int32)(unsafe.Add(b, uint32(o)+24))
	*(*int32)(unsafe.Add(b, uint32(E)+8)) = base.I32_rotr(b5&X, b3) | base.I32_rotr(b5, b4)&X
	b6 = 56
	b7 = int32(uint32(aV)>>3) & 63
	if uint32(b7) < uint32(b6) {
		goto F
	}
	b8 = 120
G:
	m.StepsLeft = a - 1
	Fn916(m, o, 9193888, b8-b7)
	b = m.M
	a = m.StepsLeft
	b9 = 8
	m.StepsLeft = a - 1
	Fn916(m, o, E+b9, b9)
	b = m.M
	a = m.StepsLeft
	F = 0
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F != 20 {
		goto I
	}
	m.StepsLeft = a - 1
	Fn6129(m, o, 92)
	b = m.M
	a = m.StepsLeft
	m.G0 = E + 16
	cN = *(*int32)(unsafe.Add(b, uint32(d)+188))
	ca = 1
	*(*uint8)(unsafe.Add(b, uint32(cN))) = uint8(ca)
	cO = *(*int32)(unsafe.Add(b, uint32(d)+188))
	aX = cO + ca
	aa = aY
	ac = aY
	aW = aX
	G = aa
	ab = ac
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == 64 {
		goto K
	}
	cb = int64(*(*uint8)(unsafe.Add(b, uint32(aW))))
	aX = aW + 1
	aa = G + 8
	ac = cb<<(uint(G)%64) | ab
	aW = aX
	G = aa
	ab = ac
	goto J
x:
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = 1
	i = d + 72
	ah = 4
	ai = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bc = ai + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bc
	ci = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = ci + base.B2i32(uint32(bc) < uint32(ai)) + 0
	aj = int32(uint32(ai)>>3) & 63
	I = 64 - aj
	if uint32(ah) < uint32(I) {
		goto L
	}
	bd = d + 124
	if I != 0 {
		goto M
	}
N:
	m.StepsLeft = a - 1
	Fn919(m, c, bd)
	b = m.M
	a = m.StepsLeft
	r = I
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ah) <= uint32(r+63) {
		goto P
	}
	m.StepsLeft = a - 1
	Fn919(m, c, i+r)
	b = m.M
	a = m.StepsLeft
	r = r - -64
	goto O
Q:
	bg = 0
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = bg
	al = 4
	am = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bh = am + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bh
	cj = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = cj + base.B2i32(uint32(bh) < uint32(am)) + bg
	an = int32(uint32(am)>>3) & 63
	J = 64 - an
	if uint32(al) < uint32(J) {
		goto R
	}
	bi = d + 124
	if J != 0 {
		goto S
	}
T:
	m.StepsLeft = a - 1
	Fn919(m, c, bi)
	b = m.M
	a = m.StepsLeft
	s = J
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(al) <= uint32(s+63) {
		goto V
	}
	m.StepsLeft = a - 1
	Fn919(m, c, i+s)
	b = m.M
	a = m.StepsLeft
	s = s - -64
	goto U
e:
	bf = ah - ak
	if bf != 0 {
		goto W
	}
X:
	goto Q
L:
	ak = 0
	be = aj
	goto e
M:
	base.MemoryCopy(m, aj+bd, i, I)
	goto N
P:
	ak = r
	be = 0
	goto e
W:
	base.MemoryCopy(m, c+be+28, i+ak, bf)
	goto X
Y:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = d + 188
	j = d + 76
	ap = 4
	aq = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bl = aq + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bl
	ck = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = ck + base.B2i32(uint32(bl) < uint32(aq)) + 0
	ar = int32(uint32(aq)>>3) & 63
	K = 64 - ar
	if uint32(ap) < uint32(K) {
		goto Z
	}
	bm = d + 124
	if K != 0 {
		goto aa
	}
ab:
	m.StepsLeft = a - 1
	Fn919(m, c, bm)
	b = m.M
	a = m.StepsLeft
	t = K
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ap) <= uint32(t+63) {
		goto ad
	}
	m.StepsLeft = a - 1
	Fn919(m, c, j+t)
	b = m.M
	a = m.StepsLeft
	t = t - -64
	goto ac
f:
	bk = al - ao
	if bk != 0 {
		goto ae
	}
af:
	goto Y
R:
	ao = 0
	bj = an
	goto f
S:
	base.MemoryCopy(m, an+bi, i, J)
	goto T
V:
	ao = s
	bj = 0
	goto f
ae:
	base.MemoryCopy(m, c+bj+28, i+ao, bk)
	goto af
ag:
	*(*int32)(unsafe.Add(b, uint32(d)+76)) = c
	at = 4
	au = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bp = au + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bp
	cl = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = cl + base.B2i32(uint32(bp) < uint32(au)) + 0
	av = int32(uint32(au)>>3) & 63
	L = 64 - av
	if uint32(at) < uint32(L) {
		goto ah
	}
	bq = d + 124
	if L != 0 {
		goto ai
	}
aj:
	m.StepsLeft = a - 1
	Fn919(m, c, bq)
	b = m.M
	a = m.StepsLeft
	u = L
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(at) <= uint32(u+63) {
		goto al
	}
	m.StepsLeft = a - 1
	Fn919(m, c, j+u)
	b = m.M
	a = m.StepsLeft
	u = u - -64
	goto ak
g:
	bo = ap - as
	if bo != 0 {
		goto am
	}
an:
	goto ag
Z:
	as = 0
	bn = ar
	goto g
aa:
	base.MemoryCopy(m, ar+bm, j, K)
	goto ab
ad:
	as = t
	bn = 0
	goto g
am:
	base.MemoryCopy(m, c+bn+28, j+as, bo)
	goto an
ao:
	cm = m.G0
	v = cm - 16
	m.G0 = v
	if e != 0 {
		goto ap
	}
aq:
	m.G0 = v + 16
	ax = 16
	ay = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bt = ay + 128
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bt
	cp = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = cp + base.B2i32(uint32(bt) < uint32(ay)) + 0
	az = int32(uint32(ay)>>3) & 63
	N = 64 - az
	if uint32(ax) < uint32(N) {
		goto ar
	}
	bu = d + 124
	if N != 0 {
		goto as
	}
at:
	m.StepsLeft = a - 1
	Fn919(m, c, bu)
	b = m.M
	a = m.StepsLeft
	w = N
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(ax) <= uint32(w+63) {
		goto av
	}
	m.StepsLeft = a - 1
	Fn919(m, c, e+w)
	b = m.M
	a = m.StepsLeft
	w = w - -64
	goto au
h:
	bs = at - aw
	if bs != 0 {
		goto aw
	}
ax:
	goto ao
ah:
	aw = 0
	br = av
	goto h
ai:
	base.MemoryCopy(m, av+bq, j, L)
	goto aj
al:
	aw = u
	br = 0
	goto h
aw:
	base.MemoryCopy(m, c+br+28, j+aw, bs)
	goto ax
ap:
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = 0
	m.StepsLeft = a - 1
	cn = Fn5983(m, 0, 1000, v+8)
	b = m.M
	a = m.StepsLeft
	a2 = *(*int64)(unsafe.Add(b, uint32(v)+8))
	a3 = 1000000000
	a4 = base.I64_div_u_s(a2, a3)
	*(*int64)(unsafe.Add(b, uint32(e))) = a4
	co = base.I32_div_u_s(base.I32_wrap_i64(a2-a4*a3), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = base.I64_extend_i32_u(co)
	goto aq
ay:
	base.MemoryFill(m, d, int32(0), int32(65))
	O = 64
	cq = m.G0
	P = cq - 400
	m.G0 = P
	m.StepsLeft = a - 1
	cr = Fn6022(m, P+10)
	b = m.M
	a = m.StepsLeft
	if cr != 0 {
		aB = -1
		goto i
	}
	x = 0
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(x+(P+75)))))
	*(*uint8)(unsafe.Add(b, uint32(d+x))) = uint8(bx)
	if bx == 0 {
		bz = x
		goto aA
	}
	by = x + 1
	if O != by {
		x = by
		goto az
	}
	bz = O
aA:
	if bz != O {
		aB = 0
		goto i
	}
	bA = 0
	*(*uint8)(unsafe.Add(b, uint32(d+O-1))) = uint8(bA)
	aB = bA
i:
	m.G0 = P + 400
	if aB == 0 {
		goto aB
	}
aC:
	m.StepsLeft = a - 1
	cy = Fn1133(m, d, 16)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto aD
	}
	if cy == 0 {
		goto aE
	}
aF:
	n = d + 80
	cB = m.G0
	B = cB - 16
	m.G0 = B
	if n != 0 {
		goto aG
	}
aH:
	m.G0 = B + 16
	g = d + 96
	aM = 16
	aN = *(*int32)(unsafe.Add(b, uint32(g)+20))
	bU = aN + 128
	*(*int32)(unsafe.Add(b, uint32(g)+20)) = bU
	cE = *(*int32)(unsafe.Add(b, uint32(g)+24))
	*(*int32)(unsafe.Add(b, uint32(g)+24)) = cE + base.B2i32(uint32(bU) < uint32(aN)) + 0
	aO = int32(uint32(aN)>>3) & 63
	V = 64 - aO
	if uint32(aM) < uint32(V) {
		goto aI
	}
	bV = d + 124
	if V != 0 {
		goto aJ
	}
aK:
	m.StepsLeft = a - 1
	Fn919(m, g, bV)
	b = m.M
	a = m.StepsLeft
	C = V
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aM) <= uint32(C+63) {
		goto aM
	}
	m.StepsLeft = a - 1
	Fn919(m, g, n+C)
	b = m.M
	a = m.StepsLeft
	C = C - -64
	goto aL
j:
	bw = ax - aA
	if bw != 0 {
		goto aN
	}
aO:
	goto ay
ar:
	aA = 0
	bv = az
	goto j
as:
	base.MemoryCopy(m, az+bu, e, N)
	goto at
av:
	aA = w
	bv = 0
	goto j
aN:
	base.MemoryCopy(m, c+bv+28, e+aA, bw)
	goto aO
aB:
	if d&3 == 0 {
		k = d
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if cs == 0 {
		goto aP
	}
	Q = d + 1
	if Q&3 == 0 {
		k = Q
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if ct == 0 {
		y = Q
		goto b
	}
	R = d + 2
	if R&3 == 0 {
		k = R
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if cu == 0 {
		y = R
		goto b
	}
	bB = 3
	S = d + bB
	if S&bB == 0 {
		k = S
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if cv == 0 {
		y = S
		goto b
	}
	aC = d + 4
	if aC&3 != 0 {
		y = aC
		goto b
	}
	k = aC
a:
	bC = k - 5
	bD = k - 4
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bE = 4
	bF = bC + bE
	aD = bD + bE
	bG = *(*int32)(unsafe.Add(b, uint32(aD)))
	bH = -2139062144
	if (16843008-bG|bG)&bH == bH {
		bC = bF
		bD = aD
		goto aQ
	}
	bI = bF
	aE = aD
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bJ = 1
	bK = bI + bJ
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(aE))))
	if cw != 0 {
		bI = bK
		aE = aE + bJ
		goto aR
	}
	y = bK
b:
	l = y - d
aS:
	aF = *(*int32)(unsafe.Add(b, uint32(c)+20))
	bL = 3
	bM = aF + l<<(uint(bL)%32)
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = bM
	cx = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = cx + base.B2i32(uint32(bM) < uint32(aF)) + int32(uint32(l)>>29)
	aG = int32(uint32(aF)>>(uint(bL)%32)) & 63
	T = 64 - aG
	if uint32(l) < uint32(T) {
		goto aT
	}
	bN = d + 124
	if T != 0 {
		goto aU
	}
aV:
	m.StepsLeft = a - 1
	Fn919(m, c, bN)
	b = m.M
	a = m.StepsLeft
	z = T
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l) <= uint32(z+63) {
		goto aX
	}
	m.StepsLeft = a - 1
	Fn919(m, c, d+z)
	b = m.M
	a = m.StepsLeft
	z = z - -64
	goto aW
aP:
	l = 0
	goto aS
k:
	bP = l - aH
	if bP != 0 {
		goto aY
	}
aZ:
	goto aC
aT:
	aH = 0
	bO = aG
	goto k
aU:
	base.MemoryCopy(m, aG+bN, d, T)
	goto aV
aX:
	aH = z
	bO = 0
	goto k
aY:
	base.MemoryCopy(m, c+bO+28, d+aH, bP)
	goto aZ
aD:
	m.StepsLeft = a
	return 0
aE:
	f = d + 96
	aI = 16
	aJ = *(*int32)(unsafe.Add(b, uint32(f)+20))
	bQ = aJ + 128
	*(*int32)(unsafe.Add(b, uint32(f)+20)) = bQ
	cA = *(*int32)(unsafe.Add(b, uint32(f)+24))
	*(*int32)(unsafe.Add(b, uint32(f)+24)) = cA + base.B2i32(uint32(bQ) < uint32(aJ)) + 0
	aK = int32(uint32(aJ)>>3) & 63
	U = 64 - aK
	if uint32(aI) < uint32(U) {
		goto a0
	}
	bR = d + 124
	if U != 0 {
		goto a1
	}
a2:
	m.StepsLeft = a - 1
	Fn919(m, f, bR)
	b = m.M
	a = m.StepsLeft
	A = U
a3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aI) <= uint32(A+63) {
		goto a4
	}
	m.StepsLeft = a - 1
	Fn919(m, f, d+A)
	b = m.M
	a = m.StepsLeft
	A = A - -64
	goto a3
l:
	bT = aI - aL
	if bT != 0 {
		goto a5
	}
a6:
	goto aF
a0:
	aL = 0
	bS = aK
	goto l
a1:
	base.MemoryCopy(m, aK+bR, d, U)
	goto a2
a4:
	aL = A
	bS = 0
	goto l
a5:
	base.MemoryCopy(m, f+bS+28, d+aL, bT)
	goto a6
aG:
	*(*int64)(unsafe.Add(b, uint32(B)+8)) = 0
	m.StepsLeft = a - 1
	cC = Fn5983(m, 0, 1000, B+8)
	b = m.M
	a = m.StepsLeft
	a5 = *(*int64)(unsafe.Add(b, uint32(B)+8))
	a6 = 1000000000
	a7 = base.I64_div_u_s(a5, a6)
	*(*int64)(unsafe.Add(b, uint32(n))) = a7
	cD = base.I32_div_u_s(base.I32_wrap_i64(a5-a7*a6), int32(1000))
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = base.I64_extend_i32_u(cD)
	goto aH
a7:
	cF = *(*int32)(unsafe.Add(b, uint32(d)+188))
	b2 = cF
	goto d
m:
	bX = aM - aP
	if bX != 0 {
		goto a8
	}
a9:
	goto a7
aI:
	aP = 0
	bW = aO
	goto m
aJ:
	base.MemoryCopy(m, aO+bV, n, V)
	goto aK
aM:
	aP = C
	bW = 0
	goto m
a8:
	base.MemoryCopy(m, g+bW+28, n+aP, bX)
	goto a9
ba:
	b2 = l0
	goto d
n:
	b1 = aR - aU
	if b1 != 0 {
		goto bb
	}
bc:
	goto ba
y:
	aU = 0
	b0 = aT
	goto n
z:
	base.MemoryCopy(m, aT+bZ, aQ, W)
	goto A
C:
	aU = D
	b0 = 0
	goto n
bb:
	base.MemoryCopy(m, h+b0+28, aQ+aU, b1)
	goto bc
F:
	b8 = b6
	goto G
I:
	Y = b2 + 1 + F
	Z = o + F
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+3)))
	*(*uint8)(unsafe.Add(b, uint32(Y))) = uint8(cI)
	cJ = int32(*(*uint16)(unsafe.Add(b, uint32(Z)+2)))
	*(*uint8)(unsafe.Add(b, uint32(Y+1))) = uint8(cJ)
	cK = *(*int32)(unsafe.Add(b, uint32(Z)))
	cL = int32(uint32(cK) >> 8)
	*(*uint8)(unsafe.Add(b, uint32(Y+2))) = uint8(cL)
	cM = *(*int32)(unsafe.Add(b, uint32(Z)))
	*(*uint8)(unsafe.Add(b, uint32(Y+3))) = uint8(cM)
	F = F + 4
	goto H
o:
	m.StepsLeft = a
	return ab
K:
	m.G0 = d + 192
	goto o
	goto o
}
func Fn1159(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, e, r, P, s, Q, n, R, t, u, S, T, v, w, x, y int32
	var U, V, d, W, z, A, B, c, X, j, Y, k, Z, C, l, aa int32
	var o, f, D, E, F, G, p, H, I, J, q, K, L, ab, h, g int32
	var i, ac, N, ad int32
	O = m.G0
	e = O - 16
	m.G0 = e
	r = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != r {
		goto g
	}
	n = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 4 {
		goto h
	}
	u = 1
	m.StepsLeft = b - 1
	S = Fn2822(m, n, e+12, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto i
	}
	v = u
	w = n
	x = 9
j:
	y = 0
	m.StepsLeft = b - 1
	Fn2807(m, x, v, y, y, w)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	switch d - 131072 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49:
		goto f
	case 45:
		goto k
	default:
	}
	if base.B2i32(uint32(d-327680) < 4)|base.B2i32(uint32(d-65536) < 2)|(base.B2i32(d == 14)|base.B2i32(d == 262159)) != 0 {
		goto f
	}
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8499117, e)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
i:
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = V
	goto e
g:
	s = 1
	m.StepsLeft = b - 1
	Fn2806(m, s, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		v = 0
		w = 0
		x = r
		goto j
	}
a:
	m.StepsLeft = b
	return
h:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	d = t
	goto e
f:
	z = *(*int32)(unsafe.Add(a, _consts[34]))
	if z != 0 {
		goto l
	}
	A = 28034768
	*(*int32)(unsafe.Add(a, _consts[34])) = A
	B = A
m:
	m.StepsLeft = b - 1
	c = Fn6052(m, d, B)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto n
	}
	if c&3 == 0 {
		f = c
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if X == 0 {
		goto o
	}
	j = c + 1
	if j&3 == 0 {
		f = j
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if Y == 0 {
		h = j
		goto c
	}
	k = c + 2
	if k&3 == 0 {
		f = k
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Z == 0 {
		h = k
		goto c
	}
	C = 3
	l = c + C
	if l&C == 0 {
		f = l
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aa == 0 {
		h = l
		goto c
	}
	o = c + 4
	if o&3 != 0 {
		h = o
		goto c
	}
	f = o
b:
	D = f - 5
	E = f - 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 4
	G = D + F
	p = E + F
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = p
		goto p
	}
	J = G
	q = p
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 1
	L = J + K
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ab != 0 {
		J = L
		q = q + K
		goto q
	}
	h = L
c:
	g = h - c
r:
	m.StepsLeft = b - 1
	i = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	N = i + 16
	if g != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(g+N))) = uint8(ad)
	goto d
l:
	B = z
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
o:
	g = 0
	goto r
s:
	base.MemoryCopy(m, N, c, g)
	goto t
}
func Fn1161(m *base.Module, l0 int32, l1 int32) int32 {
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
	if int32(1)<<(uint(s)%32)&4194307 != 0 {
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
	g = Fn4609(m, d&-8+24)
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
	if int32(1)<<(uint(w)%32)&4194307 != 0 {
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
	D = *(*int32)(unsafe.Add(b, _consts[43]))
	k = D
	goto b
o:
	m.StepsLeft = a
	return 0
p:
	base.MemoryCopy(m, y, c, d)
	goto q
}
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	af = int32(*(*uint8)(unsafe.Add(b, _consts[44])))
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
	n = Fn4609(m, e&-8+24)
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
	ap = *(*int32)(unsafe.Add(b, _consts[43]))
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
	G = *(*int32)(unsafe.Add(b, _consts[34]))
	if G != 0 {
		goto t
	}
	H = 28034768
	*(*int32)(unsafe.Add(b, _consts[34])) = H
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
	q = *(*int32)(unsafe.Add(b, uint32(J<<2)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(b, _consts[1])) = 25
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
func Fn1190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, e, y, g, z, A, B, o, C, p, q, f, D, E, F int32
	var h, d, G, i, H, I, J, r, s, t, K, L, N, j, k, O int32
	var P, u, Q, l, v, w, R, n, S int32
	x = m.G0
	b = x - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y != 6 {
		goto d
	}
	p = l1
	q = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	h = p
f:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if G == 6 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	if i&65280 != 0 {
		goto h
	}
	r = i
i:
	if r&255 == 6 {
		goto j
	}
	t = b + 16
	m.StepsLeft = c - 1
	K = Fn2830(m, t, b+8, 2)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = t
	k = N
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn1189(m, l0, O, k, 0)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = j
l:
	if h != b+32 {
		n = l
		goto m
	}
	v = h
	w = l
n:
	m.StepsLeft = c - 1
	Fn4337(m, v)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = w
m:
	if b+16 == n {
		goto o
	}
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return
p:
	f = b + 32
	m.StepsLeft = c - 1
	D = Fn2830(m, f, b+12, 1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		h = f
		goto f
	}
	m.StepsLeft = c - 1
	Fn2808(m, 1, 4, f)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = f
	w = l2
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if g&65280 != 0 {
		goto q
	}
	o = g
r:
	if o&255 != 6 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	p = b + 32
	q = C
	goto e
q:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	o = B
	goto r
a:
	m.StepsLeft = c
	return
k:
	u = b + 16
	m.StepsLeft = c - 1
	Fn2808(m, 2, 4, u)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = u
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	j = l2
	k = d
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	r = J
	goto i
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	j = b + 16
	k = s
	goto b
o:
	m.StepsLeft = c - 1
	Fn4337(m, n)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, e, y, g, z, A, B, o, C, p, q, f, D, E, F int32
	var h, d, G, i, H, I, J, r, s, t, K, L, N, j, k, O int32
	var P, u, Q, l, v, w, R, n, S int32
	x = m.G0
	b = x - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y != 6 {
		goto d
	}
	p = l1
	q = e
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	h = p
f:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if G == 6 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	if i&65280 != 0 {
		goto h
	}
	r = i
i:
	if r&255 == 6 {
		goto j
	}
	t = b + 16
	m.StepsLeft = c - 1
	K = Fn2830(m, t, b+8, 2)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = t
	k = N
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn1198(m, l0, O, k, 0)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = j
l:
	if h != b+32 {
		n = l
		goto m
	}
	v = h
	w = l
n:
	m.StepsLeft = c - 1
	Fn4337(m, v)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = w
m:
	if b+16 == n {
		goto o
	}
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return
p:
	f = b + 32
	m.StepsLeft = c - 1
	D = Fn2830(m, f, b+12, 1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		h = f
		goto f
	}
	m.StepsLeft = c - 1
	Fn2808(m, 1, 4, f)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = f
	w = l2
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if g&65280 != 0 {
		goto q
	}
	o = g
r:
	if o&255 != 6 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	p = b + 32
	q = C
	goto e
q:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	o = B
	goto r
a:
	m.StepsLeft = c
	return
k:
	u = b + 16
	m.StepsLeft = c - 1
	Fn2808(m, 2, 4, u)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = u
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	j = l2
	k = d
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	r = J
	goto i
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	j = b + 16
	k = s
	goto b
o:
	m.StepsLeft = c - 1
	Fn4337(m, n)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, d, s, f, t, u, v, i, w, j, k, e, x, y, z int32
	var g, A, B, C, D, E, l, F, G, n, h, H, I, J, o, p int32
	var K, L, N, O, q, P int32
	r = m.G0
	c = r - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s != 6 {
		goto e
	}
	j = l1
	k = d
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	g = j
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if A == 4 {
		goto h
	}
	m.StepsLeft = b - 1
	C = Fn2823(m, l2, c+8, 2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2808(m, 2, 0, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	if g != c+16 {
		goto i
	}
	q = g
j:
	m.StepsLeft = b - 1
	Fn4337(m, q)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
i:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	e = c + 16
	m.StepsLeft = b - 1
	x = Fn2830(m, e, c+12, 1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		g = e
		goto g
	}
	m.StepsLeft = b - 1
	Fn2808(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = e
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	if f&65280 != 0 {
		goto l
	}
	i = f
m:
	if i&255 != 6 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = c + 16
	k = w
	goto f
l:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	i = v
	goto m
a:
	m.StepsLeft = b
	return
b:
	l = 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch F - l {
	case 0:
		n = l
		h = 0
		goto d
	default:
	case 3:
		goto n
	}
	m.StepsLeft = b - 1
	H = Fn2823(m, l3, c+4, 3)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = 0
	p = J
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1207(m, l0, K, L, o, p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	goto b
o:
	m.StepsLeft = b - 1
	Fn2808(m, 3, 1, l3)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	o = n
	p = h
	goto p
n:
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = 0
	h = G
	goto d
}
func Fn1236(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, D, c, l, E, e, F, G, n, H, I, J, o, p, q, f int32
	var K, L, r, N, O, P, s, t, u, g, Q, v, w, R, x, S int32
	var T, U, h, i, V, W, y, X, j, k, z, A, B, C, Y int32
	d = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-5) <= 4294967293 {
		goto g
	}
	e = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch F - 6 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	n = 1
	m.StepsLeft = b - 1
	H = Fn2829(m, e, c+12, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		j = e
		k = n
		goto b
	}
	q = d
j:
	f = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch K - 6 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	r = 2
	m.StepsLeft = b - 1
	N = Fn2829(m, f, c+8, r)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		j = f
		k = r
		goto b
	}
	u = d
m:
	g = l0 + 80
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch Q - 6 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	x = 3
	m.StepsLeft = b - 1
	S = Fn2829(m, g, c+4, x)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		j = g
		k = x
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = U
	i = 0
c:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 3 {
		goto p
	}
	y = 0
q:
	m.StepsLeft = b - 1
	Fn1237(m, l1, q, V, u, W, i, h, y, l2)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
r:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2807(m, C, B, 0, z, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto r
g:
	m.StepsLeft = b - 1
	Fn2806(m, 3, 4)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		z = 0
		A = d
		B = d
		C = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	z = 26
	A = j
	B = k
	C = 9
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	q = o
	goto j
h:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	o = d
	p = J
	goto e
i:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	o = G
	p = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = s
	goto m
k:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	s = d
	t = P
	goto f
l:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	s = L
	t = 0
	goto f
o:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	h = w
	i = R
	goto c
n:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	h = v
	i = 0
	goto c
p:
	y = l0 + 96
	goto q
}
func Fn1257(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, l, C, n, D, o, h, E, p, q, F, G, r, s, t int32
	var u, H, I, e, i, J, f, K, v, L, g, w, x, c, y, z int32
	var j, N, k, O, A int32
	B = m.G0
	d = B - 16
	m.G0 = d
	l = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != l {
		goto d
	}
	h = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto e
	}
	q = 1
	m.StepsLeft = b - 1
	F = Fn2829(m, h, d+12, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto f
	}
	r = q
	s = 9
	t = h
	u = 4
g:
	m.StepsLeft = b - 1
	Fn2807(m, s, r, 0, u, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	f = Fn4609(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = 16
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = g + f
	x = e + g
	if uint32(x) < uint32(e+L+v) {
		goto k
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(N)
	k = f
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if O&64 != 0 {
		goto m
	}
	A = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	goto h
f:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = I
	goto b
d:
	n = 1
	m.StepsLeft = b - 1
	Fn2806(m, n, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		o = 0
		r = o
		s = l
		t = 0
		u = o
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	e = p
	goto b
i:
	J = *(*int32)(unsafe.Add(a, _consts[43]))
	k = J
	goto l
k:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32((c-97)&255) <= 25 {
		goto o
	}
	if 25 < uint32((c-65)&255) {
		j = c
		goto c
	}
	if uint32(c&255) < 78 {
		goto p
	}
	z = -78
q:
	j = c + z + 65
c:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(j)
	g = g + 1
	goto j
o:
	if uint32(c&255) < 110 {
		goto r
	}
	y = -110
s:
	j = c + y + 97
	goto c
r:
	y = -84
	goto s
p:
	z = -52
	goto q
m:
	A = 6
	goto n
}
func Fn1262(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, C, c, D, n, E, f, F, G, o, H, I, g, J, p, q int32
	var K, L, N, h, r, O, s, i, t, j, u, k, d, e, P, v int32
	var Q, w, x, y, z, A, B, R int32
	l = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 2 {
		goto e
	}
	f = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto f
	}
	o = 1
	m.StepsLeft = b - 1
	H = Fn2829(m, f, c+12, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		w = f
		x = o
		goto c
	}
g:
	g = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 6 {
		goto h
	}
	q = 2
	m.StepsLeft = b - 1
	K = Fn2829(m, g, c+8, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		w = g
		x = q
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = N
i:
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if r == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = 16
	j = s + t
	u = h + t
	m.StepsLeft = b - 1
	k = Fn1186(m, j, u, i+j, u+r, 0)
	a = m.M
	b = m.StepsLeft
	if uint32(k) < uint32(i) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2807(m, B, A, 0, y, z)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
e:
	n = 2
	m.StepsLeft = b - 1
	Fn2806(m, n, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		y = 0
		z = l
		A = l
		B = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	y = 4
	z = w
	A = x
	B = 9
	goto d
f:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	goto g
h:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	h = p
	goto i
j:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8471865, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
k:
	d = i - k
	m.StepsLeft = b - 1
	e = Fn4609(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	v = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+v))) = uint8(Q)
	goto b
l:
	base.MemoryCopy(m, v, j+k, d)
	goto m
}
func Fn1264(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, G, g, n, H, o, I, h, J, p, q, K, L, r, s, t int32
	var u, N, v, w, x, e, O, y, i, c, j, k, f, z, P, A int32
	var B, C, D, E, Q, d, R, S, T, F int32
	l = 0
	G = m.G0
	g = G - 16
	m.G0 = g
	n = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != n {
		goto c
	}
	h = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 6 {
		goto d
	}
	p = 1
	q = g + 12
	m.StepsLeft = b - 1
	K = Fn2829(m, h, q, p)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		v = q
		goto b
	}
	r = h
	s = 9
	t = p
	u = 4
e:
	m.StepsLeft = b - 1
	Fn2807(m, s, t, 0, u, r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	e = Fn4613(m, x, 2, 24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	y = 16
	i = e + y
	c = 0
	j = x
	k = w + y
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto h
	}
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(Q)
	m.StepsLeft = b - 1
	d = Fn4611(m, e, c&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S & -513
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if T&64 != 0 {
		goto i
	}
	F = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	goto f
c:
	o = 1
	m.StepsLeft = b - 1
	Fn2806(m, o, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		r = l
		s = n
		t = l
		u = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	v = h
	goto b
h:
	f = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= f {
		goto k
	}
	z = 192
	P = int32(uint32(f&z)>>6) | z
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(P)
	A = f & 191
	B = 2
	C = c + 1
l:
	*(*uint8)(unsafe.Add(a, uint32(C+i))) = uint8(A)
	D = c + B
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	E = 1
	c = D
	j = j - E
	k = k + E
	goto g
k:
	A = f
	B = 1
	C = c
	goto l
i:
	F = 6
	goto j
}
func Fn1355(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var R, S, bN, l, aK, aL, cq, o, bO, bP, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, bQ, T, U, V, W, X, Y, Z, aa, aM, p, bR, ab int32
	var q, aN, d, aO, ac, aP, e, aQ, r, aR, s, aS, t, aT, aU, aV int32
	var aW, aX, cA, cB, bS, u, cC, cD, aY, bT, aZ, bU, bV, cE, a0, n int32
	var c, bW, ad, a1, bX, cF, v, bY, bZ, cG, cH, cI, cJ, cK, cL, cM int32
	var cN, cO, b0, ae, af, ag, ah, ai, aj, ak, al, a2, w, b1, am, x int32
	var a3, f, a4, an, a5, g, a6, y, a7, z, a8, A, a9, ba, bb, bc int32
	var bd, cP, cQ, b2, B, cR, cS, be, b3, bf, b4, b5, b6, bg, cT, C int32
	var b7, b8, cU, cV, cW, cX, cY, cZ, c0, c1, c2, b9, ao, ap, aq, ar int32
	var as, at, au, av, bh, D, ca, aw, E, bi, h, bj, ax, bk, i, bl int32
	var F, bm, G, bn, H, bo, bp, bq, br, bs, c3, c4, cb, I, c5, c6 int32
	var bt, cc, bu, cd, ce, cf, bv, cg, ay, bw, ch, bx, c7, J, ci, cj int32
	var c8, c9, da, db, dc, dd, de, df, dg, ck, az, aA, aB, aC, aD, aE int32
	var aF, aG, by, K, cl, aH, L, bz, j, bA, aI, bB, k, bC, N, bD int32
	var O, bE, P, bF, bG, bH, bI, bJ, dh, di, cm, Q, dj, dk, bK, cn int32
	var bL, co, cp, aJ, bM int32
	R = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if R != 0 {
		goto d
	}
	n = l0
	c = l1
e:
	if 64 <= uint32(c) {
		goto f
	}
	cf = n
	bv = c
g:
	if bv != 0 {
		cg = cf
		ay = bv
		goto a
	}
h:
	m.StepsLeft = b
	return
d:
	S = l2 + 44
	bN = 128 - R
	if uint32(bN) < uint32(l1) {
		goto i
	}
	l = l1
j:
	if l != 0 {
		goto k
	}
l:
	aK = l + R
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = aK
	if uint32(aK) < 65 {
		goto b
	}
	aL = aK & -64
	cq = m.G0
	o = cq - 256
	m.G0 = o
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bP = bO + aL
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = bP
	if uint32(bP) < uint32(bO) {
		goto m
	}
n:
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(l2)))
	bQ = S
	T = cs
	U = ct
	V = cu
	W = cv
	X = cw
	Y = cx
	Z = cy
	aa = cz
	aM = int32(uint32(aL) >> 2)
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	m.G0 = o + 256
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	a0 = cE & 63
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = a0
	if a0 == 0 {
		goto b
	}
	base.MemoryCopy(m, S, S+aL, a0)
b:
	n = l0 + l
	c = l1 - l
	goto e
i:
	l = bN
	goto j
k:
	base.MemoryCopy(m, S+R, l0, l)
	goto l
m:
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cr + 1
	goto n
p:
	p = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = bQ + p
	if p != 64 {
		bU = *(*int32)(unsafe.Add(a, uint32(bR)))
		bV = 16711935
		*(*int32)(unsafe.Add(a, uint32(p+o))) = base.I32_rotr(bU&bV, int32(8)) | base.I32_rotr(bU, int32(24))&bV
		p = p + 4
		goto q
	}
	ab = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab != 192 {
		u = ab + o
		cC = *(*int32)(unsafe.Add(a, uint32(u)))
		cD = *(*int32)(unsafe.Add(a, uint32(u+36)))
		aY = *(*int32)(unsafe.Add(a, uint32(u+56)))
		bT = 4
		aZ = *(*int32)(unsafe.Add(a, uint32(u+bT)))
		*(*int32)(unsafe.Add(a, uint32(u - -64))) = cC + (cD + (base.I32_rotl(aY, int32(15)) ^ base.I32_rotl(aY, int32(13)) ^ int32(uint32(aY)>>10))) + (base.I32_rotl(aZ, int32(25)) ^ base.I32_rotl(aZ, int32(14)) ^ int32(uint32(aZ)>>3))
		ab = ab + bT
		goto r
	}
	aN = 0
	aO = W
	aP = V
	aQ = aa
	aR = Z
	aS = Y
	aT = U
	aV = T
	aX = X
	q = aN
	d = aO
	ac = aP
	e = aQ
	r = aR
	s = aS
	t = aT
	aU = aV
	aW = aX
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 256 {
		bQ = bR
		T = T + aU
		U = t + U
		V = ac + V
		W = d + W
		X = X + aW
		Y = s + Y
		Z = r + Z
		aa = e + aa
		aM = aM - 16
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(q+o)))
	cB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46])))
	bS = cA + (cB + ((ac^t)&d ^ t + aU + (base.I32_rotl(d, int32(26)) ^ base.I32_rotl(d, int32(21)) ^ base.I32_rotl(d, int32(7)))))
	aN = q + 4
	aO = bS + aW
	aP = d
	aQ = base.I32_rotl(e, int32(30)) ^ base.I32_rotl(e, int32(19)) ^ base.I32_rotl(e, int32(10)) + (r&s ^ e&(r^s)) + bS
	aR = e
	aS = r
	aT = ac
	aV = t
	aX = s
	q = aN
	d = aO
	ac = aP
	e = aQ
	r = aR
	s = aS
	t = aT
	aU = aV
	aW = aX
	goto s
a:
	bw = l2 + 44
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if ay != 0 {
		goto t
	}
u:
	bx = ay + ch
	if uint32(bx) < 64 {
		bM = bx
		goto c
	}
	c7 = m.G0
	J = c7 - 256
	m.G0 = J
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cj = ci + 64
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = cj
	if uint32(cj) < uint32(ci) {
		goto v
	}
w:
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	da = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	db = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	de = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	df = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	ck = bw
	az = c9
	aA = da
	aB = db
	aC = dc
	aD = dd
	aE = de
	aF = df
	aG = dg
	by = 16
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	m.G0 = J + 256
	aJ = bx + -64
	if aJ == 0 {
		bM = aJ
		goto c
	}
	base.MemoryCopy(m, bw, l2+108, aJ)
	bM = aJ
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = bM
	goto h
z:
	cg = ad
	ay = c - (c-1)&-64
	goto a
f:
	if n&3 != 0 {
		goto A
	}
	bg = c & -64
	cT = m.G0
	C = cT - 256
	m.G0 = C
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	b8 = b7 + bg
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = b8
	if uint32(b8) < uint32(b7) {
		goto B
	}
C:
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b9 = n
	ao = cV
	ap = cW
	aq = cX
	ar = cY
	as = cZ
	at = c0
	au = c1
	av = c2
	bh = int32(uint32(bg) >> 2)
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l2))) = av
	m.G0 = C + 256
	cf = n + bg
	bv = c & 63
	goto g
A:
	bW = l2 + 44
	ad = n
	a1 = c
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a1) < 65 {
		goto z
	}
	bX = 64
	base.MemoryCopy(m, bW, ad, bX)
	cF = m.G0
	v = cF - 256
	m.G0 = v
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bZ = bY + bX
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = bZ
	if uint32(bZ) < uint32(bY) {
		goto G
	}
H:
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(l2)))
	b0 = bW
	ae = cH
	af = cI
	ag = cJ
	ah = cK
	ai = cL
	aj = cM
	ak = cN
	al = cO
	a2 = 16
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	m.G0 = v + 256
	b6 = -64
	ad = ad - b6
	a1 = a1 + b6
	goto F
G:
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cG + 1
	goto H
J:
	w = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = b0 + w
	if w != 64 {
		b4 = *(*int32)(unsafe.Add(a, uint32(b1)))
		b5 = 16711935
		*(*int32)(unsafe.Add(a, uint32(w+v))) = base.I32_rotr(b4&b5, int32(8)) | base.I32_rotr(b4, int32(24))&b5
		w = w + 4
		goto K
	}
	am = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if am != 192 {
		B = am + v
		cR = *(*int32)(unsafe.Add(a, uint32(B)))
		cS = *(*int32)(unsafe.Add(a, uint32(B+36)))
		be = *(*int32)(unsafe.Add(a, uint32(B+56)))
		b3 = 4
		bf = *(*int32)(unsafe.Add(a, uint32(B+b3)))
		*(*int32)(unsafe.Add(a, uint32(B - -64))) = cR + (cS + (base.I32_rotl(be, int32(15)) ^ base.I32_rotl(be, int32(13)) ^ int32(uint32(be)>>10))) + (base.I32_rotl(bf, int32(25)) ^ base.I32_rotl(bf, int32(14)) ^ int32(uint32(bf)>>3))
		am = am + b3
		goto L
	}
	a3 = 0
	a4 = ah
	a5 = ag
	a6 = al
	a7 = ak
	a8 = aj
	a9 = af
	bb = ae
	bd = ai
	x = a3
	f = a4
	an = a5
	g = a6
	y = a7
	z = a8
	A = a9
	ba = bb
	bc = bd
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 256 {
		b0 = b1
		ae = ae + ba
		af = A + af
		ag = an + ag
		ah = f + ah
		ai = ai + bc
		aj = z + aj
		ak = y + ak
		al = g + al
		a2 = a2 - 16
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(x+v)))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	b2 = cP + (cQ + ((an^A)&f ^ A + ba + (base.I32_rotl(f, int32(26)) ^ base.I32_rotl(f, int32(21)) ^ base.I32_rotl(f, int32(7)))))
	a3 = x + 4
	a4 = b2 + bc
	a5 = f
	a6 = base.I32_rotl(g, int32(30)) ^ base.I32_rotl(g, int32(19)) ^ base.I32_rotl(g, int32(10)) + (y&z ^ g&(y^z)) + b2
	a7 = g
	a8 = y
	a9 = an
	bb = A
	bd = z
	x = a3
	f = a4
	an = a5
	g = a6
	y = a7
	z = a8
	A = a9
	ba = bb
	bc = bd
	goto M
B:
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = cU + 1
	goto C
E:
	D = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = b9 + D
	if D != 64 {
		cd = *(*int32)(unsafe.Add(a, uint32(ca)))
		ce = 16711935
		*(*int32)(unsafe.Add(a, uint32(D+C))) = base.I32_rotr(cd&ce, int32(8)) | base.I32_rotr(cd, int32(24))&ce
		D = D + 4
		goto N
	}
	aw = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw != 192 {
		I = aw + C
		c5 = *(*int32)(unsafe.Add(a, uint32(I)))
		c6 = *(*int32)(unsafe.Add(a, uint32(I+36)))
		bt = *(*int32)(unsafe.Add(a, uint32(I+56)))
		cc = 4
		bu = *(*int32)(unsafe.Add(a, uint32(I+cc)))
		*(*int32)(unsafe.Add(a, uint32(I - -64))) = c5 + (c6 + (base.I32_rotl(bt, int32(15)) ^ base.I32_rotl(bt, int32(13)) ^ int32(uint32(bt)>>10))) + (base.I32_rotl(bu, int32(25)) ^ base.I32_rotl(bu, int32(14)) ^ int32(uint32(bu)>>3))
		aw = aw + cc
		goto O
	}
	bi = 0
	bj = ar
	bk = aq
	bl = av
	bm = au
	bn = at
	bo = ap
	bq = ao
	bs = as
	E = bi
	h = bj
	ax = bk
	i = bl
	F = bm
	G = bn
	H = bo
	bp = bq
	br = bs
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 256 {
		b9 = ca
		ao = ao + bp
		ap = H + ap
		aq = ax + aq
		ar = h + ar
		as = as + br
		at = G + at
		au = F + au
		av = i + av
		bh = bh - 16
		goto D
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(E+C)))
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[46])))
	cb = c3 + (c4 + ((ax^H)&h ^ H + bp + (base.I32_rotl(h, int32(26)) ^ base.I32_rotl(h, int32(21)) ^ base.I32_rotl(h, int32(7)))))
	bi = E + 4
	bj = cb + br
	bk = h
	bl = base.I32_rotl(i, int32(30)) ^ base.I32_rotl(i, int32(19)) ^ base.I32_rotl(i, int32(10)) + (F&G ^ i&(F^G)) + cb
	bm = i
	bn = F
	bo = ax
	bq = H
	bs = G
	E = bi
	h = bj
	ax = bk
	i = bl
	F = bm
	G = bn
	H = bo
	bp = bq
	br = bs
	goto P
t:
	base.MemoryCopy(m, bw+ch, cg, ay)
	goto u
v:
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = c8 + 1
	goto w
y:
	K = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = ck + K
	if K != 64 {
		co = *(*int32)(unsafe.Add(a, uint32(cl)))
		cp = 16711935
		*(*int32)(unsafe.Add(a, uint32(K+J))) = base.I32_rotr(co&cp, int32(8)) | base.I32_rotr(co, int32(24))&cp
		K = K + 4
		goto Q
	}
	aH = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aH != 192 {
		Q = aH + J
		dj = *(*int32)(unsafe.Add(a, uint32(Q)))
		dk = *(*int32)(unsafe.Add(a, uint32(Q+36)))
		bK = *(*int32)(unsafe.Add(a, uint32(Q+56)))
		cn = 4
		bL = *(*int32)(unsafe.Add(a, uint32(Q+cn)))
		*(*int32)(unsafe.Add(a, uint32(Q - -64))) = dj + (dk + (base.I32_rotl(bK, int32(15)) ^ base.I32_rotl(bK, int32(13)) ^ int32(uint32(bK)>>10))) + (base.I32_rotl(bL, int32(25)) ^ base.I32_rotl(bL, int32(14)) ^ int32(uint32(bL)>>3))
		aH = aH + cn
		goto R
	}
	bz = 0
	bA = aC
	bB = aB
	bC = aG
	bD = aF
	bE = aE
	bF = aA
	bH = az
	bJ = aD
	L = bz
	j = bA
	aI = bB
	k = bC
	N = bD
	O = bE
	P = bF
	bG = bH
	bI = bJ
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 256 {
		ck = cl
		az = az + bG
		aA = P + aA
		aB = aI + aB
		aC = j + aC
		aD = aD + bI
		aE = O + aE
		aF = N + aF
		aG = k + aG
		by = by - 16
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(L+J)))
	di = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[46])))
	cm = dh + (di + ((aI^P)&j ^ P + bG + (base.I32_rotl(j, int32(26)) ^ base.I32_rotl(j, int32(21)) ^ base.I32_rotl(j, int32(7)))))
	bz = L + 4
	bA = cm + bI
	bB = j
	bC = base.I32_rotl(k, int32(30)) ^ base.I32_rotl(k, int32(19)) ^ base.I32_rotl(k, int32(10)) + (N&O ^ k&(N^O)) + cm
	bD = k
	bE = N
	bF = aI
	bH = P
	bJ = O
	L = bz
	j = bA
	aI = bB
	k = bC
	N = bD
	O = bE
	P = bF
	bG = bH
	bI = bJ
	goto S
}
func Fn1377(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, y, c, k, z, f, A, B, l, C, D, d, E, n, F, o int32
	var G, H, I, g, p, J, h, i, j, q, r, s, t, K, L, u int32
	var N, O, v, P, Q, w, R, S, T, U, V, x int32
	e = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto h
	}
	f = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto i
	}
	l = 1
	m.StepsLeft = b - 1
	C = Fn2829(m, f, c+12, l)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto d
	}
	h = f
	i = l
	j = 4
e:
	q = j
	r = h
	s = i
	t = 9
j:
	m.StepsLeft = b - 1
	Fn2807(m, t, s, 0, q, r)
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
f:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	v = Fn1378(m, N, O, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	w = Fn1375(m, Q, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if v != w {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, S, u)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto m
	}
	x = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto b
o:
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	u = L
	goto f
h:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		q = 0
		r = e
		s = e
		t = 1
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	d = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch E - 1 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	case 5:
		goto r
	}
	o = 2
	m.StepsLeft = b - 1
	G = Fn2831(m, d, c+8, c+4, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto g
	}
	h = d
	i = o
	j = 29
	goto e
i:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	goto d
c:
	if k == 2 {
		u = 0
		goto f
	}
	p = l0 + 80
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == 7 {
		goto o
	}
	h = p
	i = 3
	j = 6
	goto e
g:
	g = 0
	goto c
r:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	g = 1
	goto c
q:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	g = n
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
m:
	x = 3
	goto n
}
func Fn1391(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, Y, c, y, z, Z, p, aa, ab, A, ac, ad, B, ae, C, D int32
	var E, af, ag, q, r, s, t, ah, g, F, ai, aj, ak, al, G, am int32
	var H, an, I, J, j, ao, ap, k, aq, K, ar, L, as, d, at, l int32
	var au, n, av, N, o, aw, u, e, O, P, Q, R, v, S, T, U int32
	var w, V, W, ax, h, f, i, ay, X, az int32
	_ = ai
	x = 0
	Y = m.G0
	c = Y - 16
	m.G0 = c
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z-3) <= 4294967293 {
		goto k
	}
	p = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 4 {
		goto l
	}
	A = 1
	m.StepsLeft = b - 1
	ac = Fn2822(m, p, c+12, A)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto g
	}
	q = p
	r = 9
	s = A
	t = 0
h:
	m.StepsLeft = b - 1
	Fn2807(m, r, s, 0, t, q)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = g - 1
	if 20 <= uint32(F) {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[47])))
	L = ar
n:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	d = L + (as ^ 1)
	if d&3 == 0 {
		e = d
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if at == 0 {
		goto o
	}
	l = d + 1
	if l&3 == 0 {
		e = l
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if au == 0 {
		h = l
		goto c
	}
	n = d + 2
	if n&3 == 0 {
		e = n
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if av == 0 {
		h = n
		goto c
	}
	N = 3
	o = d + N
	if o&N == 0 {
		e = o
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aw == 0 {
		h = o
		goto c
	}
	u = d + 4
	if u&3 != 0 {
		h = u
		goto c
	}
	e = u
b:
	O = e - 5
	P = e - 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 4
	R = O + Q
	v = P + Q
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = -2139062144
	if (16843008-S|S)&T == T {
		O = R
		P = v
		goto p
	}
	U = R
	w = v
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 1
	W = U + V
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ax != 0 {
		U = W
		w = w + V
		goto q
	}
	h = W
c:
	f = h - d
r:
	m.StepsLeft = b - 1
	i = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	X = i + 16
	if f != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(f+X))) = uint8(az)
	goto i
k:
	m.StepsLeft = b - 1
	Fn2806(m, 1, 2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		q = x
		r = y
		s = x
		t = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	B = 1
	if z == B {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ae - 2 {
	case 0:
		goto u
	case 1:
		C = B
		goto j
	default:
	}
	D = 2
	E = l0 - -64
	m.StepsLeft = b - 1
	af = Fn2819(m, E, c+11, D)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto d
	}
	q = E
	r = 9
	s = D
	t = 2
	goto h
l:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	goto g
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(C)
	goto d
u:
	C = 0
	goto j
m:
	ai = 11246776
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if aj&4 != 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, _consts[49]))
	an = *(*int32)(unsafe.Add(a, _consts[50]))
	I = H + (an|g)<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto e
	}
	j = J + H
	ao = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if g == ao {
		goto x
	}
y:
	I = j + 12
	goto w
z:
	if k != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto i
f:
	goto z
e:
	k = 0
	goto f
v:
	ak = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(ak) <= uint32(g) {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, _consts[49]))
	G = al + g<<4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if am != 0 {
		k = G
		goto f
	}
	goto e
x:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ap == 0 {
		k = j
		goto f
	}
	goto y
A:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if K != 0 {
		L = K
		goto n
	}
	goto B
o:
	f = 0
	goto r
s:
	base.MemoryCopy(m, X, d, f)
	goto t
}
func Fn1461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, r, H, I, J, i, K, j, L, s, k, N, n, e, t int32
	var u, v, w, o, x, y, z, p, A, B, O, g, f, h, P, C int32
	var Q, d, R, S, T, U, V, W, X, D, Y, q, Z, aa, ab, ac int32
	var ad, E, ae, af, F, ag, l int32
	G = m.G0
	c = G - 80
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn1459(m, r, l4, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if I == 0 {
		goto f
	}
	if l1&3 == 0 {
		e = l1
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if J == 0 {
		goto g
	}
	i = l1 + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		g = i
		goto c
	}
	j = l1 + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
		g = j
		goto c
	}
	s = 3
	k = l1 + s
	if k&s == 0 {
		e = k
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if N == 0 {
		g = k
		goto c
	}
	n = l1 + 4
	if n&3 != 0 {
		g = n
		goto c
	}
	e = n
b:
	t = e - 5
	u = e - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	o = u + v
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = o
		goto h
	}
	z = w
	p = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if O != 0 {
		z = B
		p = p + A
		goto i
	}
	g = B
c:
	f = g - l1
j:
	m.StepsLeft = b - 1
	h = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	C = h + 16
	if f != 0 {
		goto k
	}
l:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(f+C))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	m.StepsLeft = b - 1
	d = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 8386112020011577973
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	U = Fn4113(m, T, d, c - -64, 2, c+32)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	D = X - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	q = -1
	m.StepsLeft = b - 1
	Fn4337(m, c+32)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+16)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if U == -1 {
		goto m
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if E != 7 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn1453(m, ae, l3)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = 0
o:
	m.StepsLeft = b - 1
	Fn4337(m, c - -64)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = F
d:
	m.G0 = c + 80
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
f:
	l = -1
	goto d
g:
	f = 0
	goto j
k:
	base.MemoryCopy(m, C, l1, f)
	goto l
m:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 16
	m.StepsLeft = b - 1
	Fn5906(m, 0, 2, 8568355, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = q
	goto d
n:
	if E != 0 {
		F = q
		goto o
	}
	l = q
	goto d
}
func Fn1463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, r, H, I, J, j, K, k, L, s, l, N, n, f, t int32
	var u, v, w, o, x, y, z, p, A, B, O, h, g, i, P, C int32
	var Q, c, R, S, T, U, V, W, X, Y, Z, D, aa, ab, ac, ad int32
	var ae, E, af, F, q, ag, G int32
	e = m.G0
	d = e + -64
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn1459(m, r, l3, e+-48)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if I == 0 {
		goto f
	}
	if l1&3 == 0 {
		f = l1
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if J == 0 {
		goto g
	}
	j = l1 + 1
	if j&3 == 0 {
		f = j
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if K == 0 {
		h = j
		goto c
	}
	k = l1 + 2
	if k&3 == 0 {
		f = k
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L == 0 {
		h = k
		goto c
	}
	s = 3
	l = l1 + s
	if l&s == 0 {
		f = l
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if N == 0 {
		h = l
		goto c
	}
	n = l1 + 4
	if n&3 != 0 {
		h = n
		goto c
	}
	f = n
b:
	t = f - 5
	u = f - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	w = t + v
	o = u + v
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = o
		goto h
	}
	z = w
	p = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	B = z + A
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if O != 0 {
		z = B
		p = p + A
		goto i
	}
	h = B
c:
	g = h - l1
j:
	m.StepsLeft = b - 1
	i = Fn4609(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	C = i + 16
	if g != 0 {
		goto k
	}
l:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(g+C))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	m.StepsLeft = b - 1
	c = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	U = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	W = Fn4113(m, V, c, e+-16, 1, e+-32)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Y&64 != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	D = Z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn4337(m, e+-32)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, e+-48)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if W == -1 {
		goto m
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if F&254 != 2 {
		q = 0
		goto e
	}
	q = base.B2i32(F == 3)
e:
	m.StepsLeft = b - 1
	Fn4337(m, e+-16)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	G = q
n:
	m.G0 = d - -64
	m.StepsLeft = b
	return G
a:
	m.StepsLeft = b
	return 0
f:
	G = 0
	goto n
g:
	g = 0
	goto j
k:
	base.MemoryCopy(m, C, l1, g)
	goto l
m:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 16
	E = 0
	m.StepsLeft = b - 1
	Fn5906(m, E, 2, 8568562, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = E
	goto e
}
func Fn1466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, q, H, I, J, i, K, j, L, r, k, N, l, e, s int32
	var t, u, v, n, w, x, y, o, z, A, O, g, f, h, P, B int32
	var Q, d, R, S, T, U, V, W, X, Y, Z, C, aa, ab, ac, ad int32
	var ae, D, af, E, p, ag, F int32
	G = m.G0
	c = G - 80
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn1459(m, q, l3, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if I == 0 {
		goto f
	}
	if l1&3 == 0 {
		e = l1
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if J == 0 {
		goto g
	}
	i = l1 + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		g = i
		goto c
	}
	j = l1 + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
		g = j
		goto c
	}
	r = 3
	k = l1 + r
	if k&r == 0 {
		e = k
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if N == 0 {
		g = k
		goto c
	}
	l = l1 + 4
	if l&3 != 0 {
		g = l
		goto c
	}
	e = l
b:
	s = e - 5
	t = e - 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 4
	v = s + u
	n = t + u
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = n
		goto h
	}
	y = v
	o = n
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 1
	A = y + z
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if O != 0 {
		y = A
		o = o + z
		goto i
	}
	g = A
c:
	f = g - l1
j:
	m.StepsLeft = b - 1
	h = Fn4609(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	B = h + 16
	if f != 0 {
		goto k
	}
l:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	m.StepsLeft = b - 1
	d = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = T
	U = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	W = Fn4113(m, V, d, c - -64, 2, c+32)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	C = Z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn4337(m, c+32)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+16)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if W == -1 {
		goto m
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if E&254 != 2 {
		p = 0
		goto e
	}
	p = base.B2i32(E == 3)
e:
	m.StepsLeft = b - 1
	Fn4337(m, c - -64)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = p
n:
	m.G0 = c + 80
	m.StepsLeft = b
	return F
a:
	m.StepsLeft = b
	return 0
f:
	F = 0
	goto n
g:
	f = 0
	goto j
k:
	base.MemoryCopy(m, B, l1, f)
	goto l
m:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 16
	D = 0
	m.StepsLeft = b - 1
	Fn5906(m, D, 2, 8568388, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = D
	goto e
}
func Fn1468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn6013(m, s, l1, l2, t)
	a = m.M
	b = m.StepsLeft
	if d <= t {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+92))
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
	W = *(*int32)(unsafe.Add(a, uint32(l0)+92))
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
	Fn2384(m, o, 7, q, q, q, X, Y)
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
	u = *(*int32)(unsafe.Add(a, _consts[1]))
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
	y = Fn5970(m, f+8, 1, l)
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
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	if A == z {
		v = z
		goto k
	}
	i = A
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+77)))
	if Q&1 != 0 {
		c = d
		goto a
	}
	B = 0
	m.StepsLeft = b - 1
	C = Fn1487(m, i, B, B)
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
	Fn5906(m, 0, 8, 8433900, g)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, C)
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
func Fn1470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, f, c, q, r, F, G, H, s, t, g, I, J, u, K, d int32
	var v, k, w, L, l, N, O, P, x, Q, y, h, i, R, S, T int32
	var U, V, z, A, j, W, X, Y, n, o, p, Z, aa, ab, e int32
	var B, ac, C, D, ad, ae int64
	E = m.G0
	f = E - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto e
	}
	q = -1
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == q {
		e = q
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F == 1 {
		goto f
	}
	y = r
g:
	h = 0
	m.StepsLeft = b - 1
	i = Fn6012(m, y, l1, l2, h)
	a = m.M
	b = m.StepsLeft
	if i < h {
		goto h
	}
	if i == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if A == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	if j == 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if W&1 == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = X + i
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	n = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto a
	}
	p = 0
	Z = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+20))
	m.StepsLeft = b - 1
	Fn2384(m, n, 7, p, p, p, Z, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto j
	}
a:
	e = i
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
e:
	e = -1
	goto b
f:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(H)
	s = G & 128
	if s != 0 {
		goto k
	}
	ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if ac != -1 {
		goto l
	}
	t = 0
m:
	g = t
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = 12289
	u = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	v = -1
	if g == u {
		k = v
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(g)))
	if 2147482 < uint64(C) {
		k = v
		goto d
	}
	D = 1000
	ad = *(*int64)(unsafe.Add(a, uint32(g)+8))
	ae = base.I64_div_s(ad, D)
	k = base.I32_wrap_i64(C*D + ae)
d:
	m.StepsLeft = b - 1
	w = Fn5970(m, d+8, 1, k)
	a = m.M
	b = m.StepsLeft
	L = int32(*(*int16)(unsafe.Add(a, uint32(d)+14)))
	m.G0 = d + 16
	if 0 < w {
		goto n
	}
	l = w
o:
	if l == 0 {
		goto p
	}
q:
	if l < 0 {
		goto r
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if P != 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Q
	goto g
k:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(f))) = B
	g = f
	goto c
l:
	t = c + 8
	goto m
n:
	l = L
	goto o
p:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(N)
	goto q
r:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	if O == 27 {
		goto c
	}
	goto s
t:
	if s != 0 {
		goto u
	}
	x = -1
v:
	e = x
	goto b
u:
	x = 0
	goto v
h:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	if R == 6 {
		e = h
		goto b
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	T = S | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(T)
	goto a
i:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+56)))
	V = U | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+56)) = uint16(V)
	e = h
	goto b
j:
	m.StepsLeft = b
	return 0
}
func Fn1526(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, e, o, p, q, f, r, s, d, t, u, v, w, c int32
	var x, g, y, z, A, B, C, h, D, E, F, i, G, H, I int32
	var j int64
	if l1&1 != 0 {
		goto d
	}
e:
	if l1&2 != 0 {
		goto f
	}
g:
	if l1&4 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if t != d {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
b:
	if l1&8 != 0 {
		goto k
	}
l:
	if l1&16 != 0 {
		goto m
	}
n:
	if l1&32 != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, 9206484, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != o {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto g
q:
	p = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, 9206484, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto r
h:
	r = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, 9206484, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
	goto b
i:
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, 9206484, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = w
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(g) < uint32(y) {
		goto t
	}
u:
	B = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, 9206484, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = x
	goto s
t:
	z = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, 9206484, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto u
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h != D {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto n
v:
	E = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, 9206484, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto w
o:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if i != G {
		goto x
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto p
x:
	H = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, 9206484, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn1622(m, l0, c)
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
	E = Fn1625(m, l0, l1)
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
	h = Fn1608(m, o, r)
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
	Fn1619(m, w, w+k, v, u+k)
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
	Fn1619(m, t, t+4, e, l1)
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
func Fn1676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, u, k, e, l, v, n, o, w, p, f, g, x, q, h int32
	var r, y, s, z, b, c, t, i int32
	if uint32(l3) <= 127 {
		goto d
	}
	if uint32(l3) <= 2047 {
		goto e
	}
	if uint32(l3) <= 65535 {
		goto f
	}
	if 1114111 < uint32(l3) {
		goto g
	}
	p = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+p) {
		goto a
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + g
	x = int32(uint32(l3)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + g
	h = 63
	r = 128
	y = int32(uint32(l3)>>12)&h | r
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(y)
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + g
	z = int32(uint32(l3)>>6)&h | r
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(z)
	b = p
	c = l3&h | -128
b:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(c)
	i = b
c:
	return base.I32_extend8_s(i)
a:
	i = 254
	goto c
d:
	b = 1
	c = l3
	goto b
e:
	j = 2
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(d+j) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	u = int32(uint32(l3)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(u)
	b = j
	c = l3&63 | -128
	goto b
f:
	k = 3
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(e+k) {
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + l
	v = int32(uint32(l3)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(v)
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + l
	o = 63
	w = int32(uint32(l3)>>6)&o | 128
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(w)
	b = k
	c = l3&o | -128
	goto b
g:
	i = 255
	goto c
}
func Fn1703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = 11083792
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
	o = 11017488
	p = -15486
	goto d
m:
	o = 11015600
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
	k = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[57])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(u<<3)+uint32(_consts[58])))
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
	I = *(*int32)(unsafe.Add(a, uint32(n<<3)+uint32(_consts[57])))
	if uint32(b) < uint32(I) {
		h = n
		e = c
		goto c
	}
	t = I
	u = n
	goto f
n:
	ac = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[57])))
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
	ad = *(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[57])))
	if uint32(ad) <= uint32(b) {
		e = c
		i = l
		goto c
	}
	t = k
	u = c
	goto f
}
func Fn1783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, s, n, f, b, g, o, h, d, p, i, j, q, c, k, r int32
	var t, e int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = n + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	b = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(b) < 129 {
		goto e
	}
	if uint32((b+95)&255) <= 62 {
		goto f
	}
	g = b & 255
	if base.B2i32(uint32(g) < 160)|base.B2i32(g == 252) == 0 {
		goto g
	}
h:
	if uint32(f) < uint32(l2) {
		o = b
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	return 3145727
a:
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	p = o & 255
	if uint32(p) < 160 {
		goto i
	}
	i = 193
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	if uint32(d) < 127 {
		goto k
	}
	j = 65
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	q = base.I32_extend8_s(d)
	if base.B2i32(62 < uint32((d+-64)&255))&base.B2i32(-3 <= q) != 0 {
		goto c
	}
	c = d - j + (p-i)*188
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	if 11103 < uint32(c) {
		goto c
	}
	if uint32(c-8836) <= 1879 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	if k != 2097151 {
		e = k
		goto a
	}
c:
	r = 2097151
	if q < 0 {
		e = r
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t - 1
	e = r
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = l
	h = s
	goto b
e:
	return b
f:
	return b + 65216
g:
	if g != 224 {
		e = 2097151
		goto a
	}
	goto h
i:
	i = 129
	goto j
k:
	j = 64
	goto l
m:
	return c + 48508
}
func Fn1945(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, h, g, l, c, n, o, d, p, e, f, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au int32
	_, _, _, _, _, _, _, _ = v, C, J, R, Y, af, am, at
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = 8
	g = k - h
	l = m.G0
	c = l - 16
	m.G0 = c
	m.StepsLeft = b - 1
	n = Fn2535(m, g+h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn4449(m, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
h:
	E = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto i
	}
j:
	L = *(*int32)(unsafe.Add(a, uint32(f)+44))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto k
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(f)+52))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto m
	}
n:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+60))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto o
	}
p:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+68))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto q
	}
c:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+76))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, _consts[60]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+160))
	m.StepsLeft = b - 1
	at = Fn4453(m, d, as, c)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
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
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+124))
	m.StepsLeft = b - 1
	v = Fn4453(m, d, u, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
g:
	A = *(*int32)(unsafe.Add(a, _consts[60]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+140))
	m.StepsLeft = b - 1
	C = Fn4453(m, d, B, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	H = *(*int32)(unsafe.Add(a, _consts[60]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+148))
	m.StepsLeft = b - 1
	J = Fn4453(m, d, I, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
k:
	P = *(*int32)(unsafe.Add(a, _consts[60]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+128))
	m.StepsLeft = b - 1
	R = Fn4453(m, d, Q, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
m:
	W = *(*int32)(unsafe.Add(a, _consts[60]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+132))
	m.StepsLeft = b - 1
	Y = Fn4453(m, d, X, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto n
o:
	ad = *(*int32)(unsafe.Add(a, _consts[60]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+152))
	m.StepsLeft = b - 1
	af = Fn4453(m, d, ae, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, _consts[60]))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+156))
	m.StepsLeft = b - 1
	am = Fn4453(m, d, al, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1958(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, w, j, x, e, y, c, z, k, A, B, l, C, d, D, n int32
	var E, o, p, q, f, r, g, s, h, F, G, H, I, J, K, t int32
	var u int32
	var v int64
	_ = H
	m.StepsLeft = b - 1
	i = Fn1609(m, 16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = i
	m.StepsLeft = b - 1
	j = Fn1611(m, i, 8196)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j != 0 {
		h = j
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn1609(m, 12)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = e
	if e != 0 {
		goto d
	}
	g = 3
e:
	if g != 0 {
		h = g
		goto b
	}
	s = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = s
	h = s
b:
	if h != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	*(*int64)(unsafe.Add(a, _consts[65])) = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = 11246956
	m.StepsLeft = b - 1
	F = Fn1815(m, 11246988)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto c
	}
	t = 0
f:
	if t == -1 {
		goto g
	}
	u = 0
h:
	m.StepsLeft = b
	return u
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	c = Fn1609(m, 16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	if c != 0 {
		goto i
	}
	f = 3
j:
	if f != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	r = 0
l:
	g = r
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	k = Fn1609(m, 16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	l = Fn1611(m, k, (B<<9+3)&-4)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	d = Fn1609(m, 12)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	if d != 0 {
		goto n
	}
	p = 3
o:
	q = p
p:
	f = q
	goto j
m:
	q = l
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b - 1
	n = Fn1607(m, 2048)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto q
	}
	o = 2
r:
	p = o
	goto o
q:
	o = 0
	goto r
k:
	r = f
	goto l
c:
	m.StepsLeft = b - 1
	H = Fn1817(m, 11246988, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.MemoryFill(m, int32(11246988), int32(0), int32(40))
	m.StepsLeft = b - 1
	Fn1833(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = 0
	*(*int64)(unsafe.Add(a, _consts[65])) = v
	*(*int64)(unsafe.Add(a, _consts[67])) = v
	*(*int32)(unsafe.Add(a, _consts[64])) = 0
	m.StepsLeft = b - 1
	Fn1621(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[61])) = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
	t = -1
	goto f
g:
	u = -1
	goto h
}
func Fn2058(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, d, q, K, r, L, s, k, N, t, O, P, Q, c, R, u int32
	var g, S, h, T, i, U, j, V, l, e, v, w, x, y, n, z int32
	var A, B, o, C, D, W, f, E, F, G, H, I, X, J, Y int32
	p = m.G0
	d = p + -64
	m.G0 = d
	q = 1
	K = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if K != q {
		goto f
	}
	k = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if N == 6 {
		goto g
	}
	m.StepsLeft = a - 1
	O = Fn2829(m, k, p+-32, 1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if O == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+32))
	c = Q
i:
	if c == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = c + 16
	if g&3 == 0 {
		e = g
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if S == 0 {
		goto k
	}
	h = c + 17
	if h&3 == 0 {
		e = h
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if T == 0 {
		f = h
		goto b
	}
	i = c + 18
	if i&3 == 0 {
		e = i
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if U == 0 {
		f = i
		goto b
	}
	j = c + 19
	if j&3 == 0 {
		e = j
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if V == 0 {
		f = j
		goto b
	}
	l = c + 20
	if l&3 != 0 {
		f = l
		goto b
	}
	e = l
a:
	v = e - 5
	w = e - 4
l:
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
		goto l
	}
	B = y
	o = n
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = 1
	D = B + C
	W = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if W != 0 {
		B = D
		o = o + C
		goto m
	}
	f = D
b:
	E = f - g
n:
	if u == E {
		J = u
		goto d
	}
h:
	F = 16
	G = 9
	H = k
	I = 1
o:
	m.StepsLeft = a - 1
	Fn2807(m, G, I, 0, F, H)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
e:
	m.G0 = d - -64
	m.StepsLeft = a
	return
d:
	if 256 <= uint32(J) {
		goto p
	}
	*(*int32)(unsafe.Add(b, _consts[1])) = 52
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto e
f:
	r = 1
	m.StepsLeft = a - 1
	Fn2806(m, r, r)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		s = 0
		F = s
		G = q
		H = 0
		I = s
		goto o
	}
c:
	m.StepsLeft = a
	return
g:
	t = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = t
	c = t
	goto i
j:
	R = *(*int32)(unsafe.Add(b, 12))
	J = R
	goto d
k:
	E = 0
	goto n
p:
	*(*int32)(unsafe.Add(b, uint32(d))) = 255
	m.StepsLeft = a - 1
	Fn5906(m, 0, 2, 8417003, d)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto e
}
func Fn2059(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, D, b, f, E, d, F, i, j, k, l, n, G, o, H, p int32
	var q, I, J, r, s, t, u, K, L, N, O, v, P, Q, g, R int32
	var S, w, T int32
	var x, y, z, A, U, V, W, e, B, C, X int64
	var Y float64
	h = 0
	x = 0
	D = m.G0
	b = D - 112
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	f = b + 32
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = c - 1
	i = Fn5983(m, F, 1, d+8)
	a = m.M
	c = m.StepsLeft
	if i != 0 {
		goto e
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	y = *(*int64)(unsafe.Add(a, uint32(d)+8))
	z = 1000000000
	A = base.I64_div_u_s(y, z)
	*(*int64)(unsafe.Add(a, uint32(f))) = A
	U = y - A*z
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(U)
	k = j
f:
	m.G0 = d + 16
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(l) {
		goto g
	}
	V = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto h
	}
	e = V + W*1000000000
i:
	if l == 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch H - 2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	p = 1
	q = l0 + 48
	m.StepsLeft = c - 1
	I = Fn2819(m, q, b+111, p)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto l
	}
	r = 9
	s = q
	t = p
	u = 2
m:
	m.StepsLeft = c - 1
	Fn2807(m, r, t, 0, u, s)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = b + 112
	m.StepsLeft = c
	return
e:
	*(*int32)(unsafe.Add(a, _consts[1])) = i
	k = -1
	goto f
d:
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	g = b + 32
	m.StepsLeft = c - 1
	R = Fn399(m, g, 65, 8397093, b)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(R+g))) = uint8(w)
	m.StepsLeft = c - 1
	Y = Fn92(m, g, w)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = Y
	goto c
b:
	v = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	B = 1000000000
	C = base.I64_div_u_s(e, B)
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(C)
	X = e - C*B
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(X)
	m.StepsLeft = c - 1
	P = Fn4432(m, b+32, b+16)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	goto c
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+111)))
	if O != 0 {
		goto d
	}
	goto b
k:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(N)
	goto d
j:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+111)) = uint8(L)
	goto b
g:
	n = 1
	m.StepsLeft = c - 1
	Fn2806(m, 0, n)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		o = 0
		r = n
		s = o
		t = h
		u = o
		goto m
	}
a:
	m.StepsLeft = c
	return
h:
	e = 0
	goto i
}
func Fn2074(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, z, c, A, l, B, n, C, D, j, E, F, G, H, o, p int32
	var q, r, k, I, s, J, t, u, K, L, v, w, N, e, f, g int32
	var h, O, x, P, Q, y, R, S, d, T, U, V, W, X, Y, Z int32
	_ = W
	i = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 3 {
		goto f
	}
	n = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 9 {
		goto g
	}
h:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[40]))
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
	e = q
	f = n
	g = o
	h = r
b:
	m.StepsLeft = b - 1
	Fn2807(m, e, g, 0, h, f)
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
m:
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	P = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	y = Fn2070(m, Q, c+8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn2064(m, x+16, P, y, S, -1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4610(m, y)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	W = Fn2389(m, I, d+16, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
f:
	l = 3
	m.StepsLeft = b - 1
	Fn2806(m, l, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		e = 1
		f = i
		g = i
		h = i
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	k = l0 - -64
	I = *(*int32)(unsafe.Add(a, uint32(j)+16))
	s = 6
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == s {
		goto n
	}
	t = 2
	u = c + 12
	m.StepsLeft = b - 1
	K = Fn2829(m, k, u, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		v = u
		goto e
	}
	e = 9
	f = k
	g = t
	h = 4
	goto b
g:
	D = *(*int32)(unsafe.Add(a, _consts[69]))
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if D == E {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[70]))
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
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
	q = o
	goto j
k:
	r = 0
	goto l
e:
	w = l0 + 80
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if N == 7 {
		goto m
	}
	e = 9
	f = w
	g = 3
	h = s
	goto b
n:
	v = k
	goto e
}
func Fn2148(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, z, l, A, n, o, B, C, e, D, E, F, G, p, q int32
	var r, s, f, H, I, t, u, J, K, g, h, i, j, L, N, k int32
	var O, P, c, v, Q, R, S, T, w, x int32
	y = m.G0
	d = y - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto f
	}
	o = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 9 {
		goto g
	}
h:
	p = 1
	q = *(*int32)(unsafe.Add(a, _consts[40]))
	if q != 0 {
		goto i
	}
	r = 9
j:
	if q != 0 {
		goto k
	}
	s = 14
l:
	g = p
	h = r
	i = o
	j = s
b:
	m.StepsLeft = b - 1
	Fn2807(m, h, g, 0, j, i)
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
	if 3 <= uint32(k) {
		goto m
	}
	P = m.G0
	c = P - 80
	m.G0 = c
	v = 0
	base.MemoryFill(m, c+12, v, int32(68))
	Q = k << 3 & 24
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9
	m.StepsLeft = b - 1
	R = Fn2388(m, H, 7, v, c+8)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.G0 = c + 80
	if R != 0 {
		goto n
	}
	w = T
o:
	if w != 0 {
		goto p
	}
	x = 3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto c
r:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = N
	goto d
f:
	l = 2
	m.StepsLeft = b - 1
	Fn2806(m, l, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		n = 0
		g = n
		h = 1
		i = 0
		j = n
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	f = l0 - -64
	H = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 4 {
		goto s
	}
	u = 2
	m.StepsLeft = b - 1
	J = Fn2822(m, f, d+12, u)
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
	C = *(*int32)(unsafe.Add(a, _consts[69]))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if C == D {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[70]))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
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
	r = p
	goto j
k:
	s = 0
	goto l
s:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	k = t
	goto d
m:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8523732, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
n:
	w = -1
	goto o
p:
	x = 2
	goto q
}
func Fn2169(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, u, c, v, g, w, d, x, y, h, z, A, e, B, C, i int32
	var D, E, j, k, l, n, o, p, F, q, G, r, H, s, t, I int32
	var J, K, L, N, O, P, Q int32
	f = 0
	u = m.G0
	c = u - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 2 {
		goto d
	}
	d = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto e
	}
	h = 1
	m.StepsLeft = b - 1
	z = Fn2822(m, d, c+44, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		j = d
		k = h
		goto f
	}
g:
	e = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B == 4 {
		goto h
	}
	i = 2
	m.StepsLeft = b - 1
	D = Fn2822(m, e, c+40, i)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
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
	m.StepsLeft = b - 1
	Fn2807(m, o, n, p, p, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if q < 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(q)
	m.StepsLeft = b - 1
	s = Fn5976(m, c+24)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto l
	}
	t = 0
m:
	if t == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	switch I - 27 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	g = 2
	m.StepsLeft = b - 1
	Fn2806(m, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		l = f
		n = f
		o = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = C
	goto c
j:
	m.StepsLeft = b - 1
	Fn2810(m, 1, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[1])) = s
	t = -1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
p:
	m.StepsLeft = b - 1
	Fn4555(m, 8477540, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	J = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8425467, 7, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn2849(m, l1, 8425450, 11, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2178(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, x, b, y, p, z, e, q, A, B, f, r, s, t, C, D int32
	var E, g, h, i, j, k, F, G, H, I, u, d, v, J, K, l int32
	var n, w, L, N, O int32
	var P, Q int64
	o = 0
	x = m.G0
	b = x - 96
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if y != 2 {
		goto e
	}
	q = l0 + 48
	m.StepsLeft = c - 1
	A = Fn2832(m, q, b+32, b+12, 0, b+8)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto f
	}
	t = l0 - -64
	m.StepsLeft = c - 1
	Fn2833(m, b+12)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 7 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = 6
	h = 2
	i = t
	j = E
	k = 9
d:
	m.StepsLeft = c - 1
	Fn2807(m, k, h, j, g, i)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 80
	m.StepsLeft = c - 1
	H = Fn4109(m, b+32, b+12)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if u == 0 {
		goto c
	}
	if u != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v - 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	L = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	if w&65280 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	Q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Q
	goto c
e:
	p = 2
	m.StepsLeft = c - 1
	Fn2806(m, p, p)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		e = 0
		g = e
		h = e
		i = e
		j = o
		k = 1
		goto d
	}
a:
	m.StepsLeft = c
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto i
	}
	r = 12
j:
	if f != 0 {
		goto k
	}
	s = 9
l:
	g = r
	h = 1
	i = q
	j = f
	k = s
	goto d
i:
	r = 0
	goto j
k:
	s = 2
	goto l
h:
	P = *(*int64)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	m.StepsLeft = c - 1
	Fn4605(m, d)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2272(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, G, c, x, g, h, y, i, j, k, d, z, l, n, A, o int32
	var B, H, I, J, K, L, p, q, C, r, s, t, e, D, u, v int32
	var N, O, P, Q, E, R, S, F, T, U int32
	var f int64
	_, _, _, _ = G, H, R, T
	w = 0
	G = 11248812
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(w)
	*(*int32)(unsafe.Add(a, _consts[72])) = 1396
	*(*int32)(unsafe.Add(a, _consts[73])) = 8
	*(*int32)(unsafe.Add(a, _consts[74])) = w
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	c = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = c
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(x)
	f = 0
	*(*int64)(unsafe.Add(a, _consts[78])) = f
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int64)(unsafe.Add(a, _consts[79])) = f
	*(*int32)(unsafe.Add(a, _consts[80])) = c
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(c)
	*(*int64)(unsafe.Add(a, _consts[81])) = f
	*(*int64)(unsafe.Add(a, _consts[82])) = f
	*(*int32)(unsafe.Add(a, _consts[83])) = 1000
	*(*uint16)(unsafe.Add(a, _consts[84])) = uint16(c)
	g = *(*int32)(unsafe.Add(a, _consts[85]))
	if g != 0 {
		goto f
	}
g:
	A = 0
h:
	o = 0
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(o)
	*(*int32)(unsafe.Add(a, _consts[87])) = o
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(A)
	base.MemoryFill(m, int32(11249136), o, int32(40))
	B = *(*int32)(unsafe.Add(a, _consts[89]))
	if B != 0 {
		goto i
	}
j:
	J = *(*int32)(unsafe.Add(a, _consts[90]))
	if J != 0 {
		goto k
	}
l:
	E = *(*int32)(unsafe.Add(a, _consts[91]))
	if E != 0 {
		goto m
	}
n:
	F = *(*int32)(unsafe.Add(a, _consts[92]))
	if F != 0 {
		goto o
	}
c:
	m.StepsLeft = b
	return
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if base.B2i32(h == 0)|base.B2i32(h != y) != 0 {
		l = h
		n = y
		goto d
	}
	i = g + 1
	j = 8533464
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if d == 0 {
		l = d
		n = k
		goto d
	}
	z = 1
	if d == k {
		i = i + z
		j = j + z
		goto p
	}
	l = d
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
	K = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if K != 1 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[95]))
	if L == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[85]))
	if p == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if base.B2i32(q == 0)|base.B2i32(q != C) != 0 {
		u = q
		v = C
		goto e
	}
	r = p + 1
	s = 8520320
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if e == 0 {
		u = e
		v = t
		goto e
	}
	D = 1
	if e == t {
		r = r + D
		s = s + D
		goto q
	}
	u = e
	v = t
e:
	if u-v != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2268(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
r:
	O = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = P
	goto l
b:
	*(*int32)(unsafe.Add(a, _consts[99])) = 0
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
func Fn2292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, an, c, D, ao, j, ap, k, aq, E, l, ar, t, d, F, G int32
	var H, I, u, J, K, L, v, N, O, as, f, w, at, P, au, x int32
	var Q, av, aw, R, n, ax, y, S, T, ay, az, z, U, g, aA, aB int32
	var aC, V, aD, aE, aF, aG, aH, aI, o, aJ, p, aK, W, q, aL, A int32
	var e, X, Y, Z, aa, B, ab, ac, ad, C, ae, af, aM, h, ag, aN int32
	var aO, aP, aQ, ah, ai, aj, r, aR, aS, aT, aU, aV, aW, ak, al, aX int32
	var am, s int32
	_ = aD
	i = 0
	an = m.G0
	c = an - 4112
	m.G0 = c
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if D == i {
		s = i
		goto g
	}
	if l0&3 == 0 {
		d = l0
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ao == 0 {
		goto i
	}
	j = l0 + 1
	if j&3 == 0 {
		d = j
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ap == 0 {
		f = j
		goto d
	}
	k = l0 + 2
	if k&3 == 0 {
		d = k
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if aq == 0 {
		f = k
		goto d
	}
	E = 3
	l = l0 + E
	if l&E == 0 {
		d = l
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ar == 0 {
		f = l
		goto d
	}
	t = l0 + 4
	if t&3 != 0 {
		f = t
		goto d
	}
	d = t
c:
	F = d - 5
	G = d - 4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 4
	I = F + H
	u = G + H
	J = *(*int32)(unsafe.Add(b, uint32(u)))
	K = -2139062144
	if (16843008-J|J)&K == K {
		F = I
		G = u
		goto j
	}
	L = I
	v = u
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 1
	O = L + N
	as = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if as != 0 {
		L = O
		v = v + N
		goto k
	}
	f = O
d:
	w = f - l0
l:
	if D == 47 {
		goto m
	}
	if l2 != 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(b, _consts[100]))
	x = *(*int32)(unsafe.Add(b, _consts[101]))
	if c == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	av = Fn6144(m, x)
	b = m.M
	a = m.StepsLeft
	if 4096 < uint32(av+1) {
		goto p
	}
	m.StepsLeft = a - 1
	aw = Fn6138(m, c, x)
	b = m.M
	a = m.StepsLeft
	R = aw
q:
	n = R
h:
	if n|base.B2i32(l0 == au) == 0 {
		goto r
	}
	if n != 0 {
		goto b
	}
	aF = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aF)
b:
	m.StepsLeft = a - 1
	aG = Fn4619(m, c)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[102]))) = aG
	if c&3 == 0 {
		e = c
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aI == 0 {
		goto s
	}
	o = c + 1
	if o&3 == 0 {
		e = o
		goto e
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aJ == 0 {
		h = o
		goto f
	}
	p = c + 2
	if p&3 == 0 {
		e = p
		goto e
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aK == 0 {
		h = p
		goto f
	}
	W = 3
	q = c + W
	if q&W == 0 {
		e = q
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aL == 0 {
		h = q
		goto f
	}
	A = c + 4
	if A&3 != 0 {
		h = A
		goto f
	}
	e = A
e:
	X = e - 5
	Y = e - 4
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = 4
	aa = X + Z
	B = Y + Z
	ab = *(*int32)(unsafe.Add(b, uint32(B)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = B
		goto t
	}
	ad = aa
	C = B
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 1
	af = ad + ae
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aM != 0 {
		ad = af
		C = C + ae
		goto u
	}
	h = af
f:
	ag = h - c
v:
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[103]))) = ag
	m.StepsLeft = a - 1
	aN = Fn183(m, c+4104, l0, l4)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto w
	}
	if l1 != 0 {
		goto x
	}
	aS = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[102])))
	aT = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[103])))
	m.StepsLeft = a - 1
	aU = Fn4620(m, aS, aT)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[102])))
	ak = aW
	al = aU
y:
	m.StepsLeft = a - 1
	Fn4610(m, ak)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	am = al
z:
	s = am
g:
	m.G0 = c + 4112
	m.StepsLeft = a
	return s
i:
	w = 0
	goto l
m:
	at = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(at)
	goto b
n:
	if 4095 < uint32(l3) {
		s = i
		goto g
	}
	P = l3 + 1
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, c, l2, P)
	goto b
o:
	m.StepsLeft = a - 1
	Q = Fn6140(m, x)
	b = m.M
	a = m.StepsLeft
	if Q != 0 {
		R = Q
		goto q
	}
	*(*int32)(unsafe.Add(b, _consts[1])) = 48
	n = 0
	goto h
p:
	*(*int32)(unsafe.Add(b, _consts[1])) = 68
	n = 0
	goto h
r:
	ax = m.G0
	y = ax - 16
	m.G0 = y
	m.StepsLeft = a - 1
	S = Fn5994(m, l0, y+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	T = -1
	if S == T {
		goto A
	}
	ay = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	az = Fn5990(m, S, ay, 67108864)
	b = m.M
	a = m.StepsLeft
	z = az
B:
	m.G0 = y + 16
	if z != -1 {
		goto C
	}
	aE = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aE)
	goto b
A:
	*(*int32)(unsafe.Add(b, _consts[1])) = 44
	z = T
	goto B
C:
	U = 4095
	if uint32(U) <= uint32(w) {
		goto D
	}
	g = w
E:
	if l1 != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	aB = Fn4620(m, l0, g)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	V = aB
G:
	m.StepsLeft = a - 1
	aD = Fn5982(m, z)
	b = m.M
	a = m.StepsLeft
	am = V
	goto z
D:
	g = U
	goto E
F:
	if g != 0 {
		goto H
	}
I:
	aA = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+g))) = uint8(aA)
	V = l1
	goto G
H:
	base.MemoryCopy(m, l1, l0, g)
	goto I
a:
	m.StepsLeft = a
	return 0
s:
	ag = 0
	goto v
w:
	aP = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[102])))
	m.StepsLeft = a - 1
	Fn4610(m, aP)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	s = i
	goto g
x:
	ah = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[102])))
	ai = 4095
	aj = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[103])))
	if uint32(ai) <= uint32(aj) {
		goto J
	}
	r = aj
K:
	if r != 0 {
		goto L
	}
M:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+r))) = uint8(aR)
	ak = ah
	al = l1
	goto y
J:
	r = ai
	goto K
L:
	base.MemoryCopy(m, l1, ah, r)
	goto M
}
func Fn2344(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, c, n, z, o, A, B, e, C, D, E, F, p, q, r int32
	var s, f, G, H, I, t, J, K, g, L, u, v, N, O, P, h int32
	var Q, R, S, w, x, i, j, k, l, T int32
	d = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto f
	}
	o = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 9 {
		goto g
	}
h:
	p = 1
	q = *(*int32)(unsafe.Add(a, _consts[40]))
	if q != 0 {
		goto i
	}
	r = 9
j:
	if q != 0 {
		goto k
	}
	s = 14
l:
	i = r
	j = o
	k = p
	l = s
b:
	m.StepsLeft = b - 1
	Fn2807(m, i, k, 0, l, j)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2806(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		i = 1
		j = d
		k = d
		l = 0
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	f = l0 - -64
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto n
	}
	t = 2
	m.StepsLeft = b - 1
	J = Fn2822(m, f, c+12, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		w = f
		x = t
		goto d
	}
o:
	if n == 2 {
		goto p
	}
	g = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 4 {
		goto q
	}
	v = 3
	m.StepsLeft = b - 1
	N = Fn2822(m, g, c+8, v)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		w = g
		x = v
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = P
e:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	R = Fn2397(m, G, Q, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	goto m
g:
	B = *(*int32)(unsafe.Add(a, _consts[69]))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == C {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[70]))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D == E {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2809(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	r = p
	goto j
k:
	s = 0
	goto l
d:
	i = 9
	j = w
	k = x
	l = 0
	goto b
n:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	goto o
p:
	h = 0
	goto e
q:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	h = u
	goto e
}
func Fn2359(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, l, A, n, o, B, C, d, D, E, F, G, p, q int32
	var r, s, e, H, I, t, u, J, K, f, g, h, i, L, N, j int32
	var O, k, P, Q, v, R, w, S, T, U, x int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto g
	}
	o = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 9 {
		goto h
	}
i:
	p = 1
	q = *(*int32)(unsafe.Add(a, _consts[40]))
	if q != 0 {
		goto j
	}
	r = 9
k:
	if q != 0 {
		goto l
	}
	s = 14
m:
	f = p
	g = r
	h = o
	i = s
c:
	m.StepsLeft = b - 1
	Fn2807(m, g, f, 0, i, h)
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
d:
	if j <= 0 {
		goto n
	}
	m.StepsLeft = b - 1
	k = Fn2386(m, H, j)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if U&64 != 0 {
		goto p
	}
	x = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto b
r:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = N
	goto d
g:
	l = 2
	m.StepsLeft = b - 1
	Fn2806(m, l, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		n = 0
		f = n
		g = 1
		h = 0
		i = n
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	e = l0 - -64
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 4 {
		goto s
	}
	u = 2
	m.StepsLeft = b - 1
	J = Fn2822(m, e, c+12, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto r
	}
	f = u
	g = 9
	h = e
	i = 0
	goto c
h:
	C = *(*int32)(unsafe.Add(a, _consts[69]))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == D {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[70]))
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
	goto i
j:
	r = p
	goto k
l:
	s = 0
	goto m
s:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	j = t
	goto d
n:
	m.StepsLeft = b - 1
	Fn2810(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Q == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	w = R - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4610(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	x = 6
	goto q
}
func Fn2394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, y, W, s, z, j, f, h, t, g, k, A, X, Y, B, l int32
	var Z, n, o, p, C, i, D, aa, ab, d, E, e, F, G, H, I int32
	var ac, ad, J, K, c, L, u, v, N, ae, af, O, P, Q, ag, ah int32
	var R, S, T, ai, aj, ak, al, U, am, w, x, q, an, V int32
	_ = ad
	r = 0
	if l2 != 0 {
		goto g
	}
	y = l1
h:
	if y != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	s = l2
	z = W
	j = l1
	f = l1
	h = r
	t = r
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = s - 1
	k = z
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if k != A {
		goto k
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ag&8 != 0 {
		w = j
		x = f
		q = h
		goto b
	}
	if l1 == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	if uint32(g) < uint32(R) {
		goto m
	}
	S = R
n:
	T = S
o:
	m.StepsLeft = a - 1
	ai = Fn2383(m, l0, T)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	if ai != -1 {
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+57)))
	if ak&2 == 0 {
		goto e
	}
	if l1 != 0 {
		V = 0
		goto f
	}
	m.StepsLeft = a - 1
	Fn4610(m, f)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
g:
	y = r
	goto h
f:
	m.StepsLeft = a
	return V
p:
	if q == 0 {
		goto c
	}
	an = 0
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(an)
	if l3 != 0 {
		goto q
	}
r:
	V = x
	goto f
b:
	goto p
k:
	X = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	B = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	l = Y - B
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	n = Z + B
	o = *(*int32)(unsafe.Add(b, uint32(l0)+76))
	if o&4 != 0 {
		goto s
	}
	if o&8 != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	ab = Fn6130(m, n, 10, l)
	b = m.M
	a = m.StepsLeft
	d = ab
a:
	E = k + X
	if d != 0 {
		goto u
	}
	e = A - k
v:
	F = 0
	G = base.B2i32(d != F)
	if l1 == F {
		goto w
	}
	ad = base.B2i32(uint32(e) < uint32(g))
	if uint32(e) < uint32(g) {
		goto x
	}
	J = g
y:
	if uint32(e) < uint32(g) {
		goto z
	}
	K = 1
A:
	c = J
	L = K
	u = j
	v = f
	N = t
B:
	if c != 0 {
		goto C
	}
D:
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+96))
	*(*int32)(unsafe.Add(b, uint32(l0)+96)) = ae + c
	af = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	O = af + c
	*(*int32)(unsafe.Add(b, uint32(l0)+108)) = O
	P = c + h
	Q = c + u
	if L == 0 {
		s = s - c
		z = O
		j = Q
		f = v
		h = P
		t = N
		goto i
	}
	w = Q
	x = v
	q = P
	goto b
s:
	m.StepsLeft = a - 1
	p = Fn6130(m, n, 13, l)
	b = m.M
	a = m.StepsLeft
	C = 0
	m.StepsLeft = a - 1
	i = Fn6130(m, n, 10, l)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(p == C)|base.B2i32(i == p+1) == C {
		goto E
	}
	if i == 0 {
		d = 0
		goto a
	}
F:
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = o & -5
	d = i
	goto a
E:
	if uint32(i) < uint32(p) {
		goto G
	}
	D = 0
H:
	if D != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = o&-13 | 8
	d = p
	goto a
G:
	D = i
	goto H
t:
	m.StepsLeft = a - 1
	aa = Fn6130(m, n, 13, l)
	b = m.M
	a = m.StepsLeft
	d = aa
	goto a
u:
	e = d - E + 1
	goto v
w:
	H = e + t + 1
	m.StepsLeft = a - 1
	I = Fn4611(m, f, H)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac == 0 {
		c = e
		L = G
		u = I + h
		v = I
		N = H
		goto B
	}
d:
	m.StepsLeft = a
	return 0
x:
	J = e
	goto y
z:
	K = G
	goto A
C:
	base.MemoryCopy(m, u, E, c)
	goto D
e:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	am = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if U != am {
		k = U
		goto j
	}
	w = j
	x = f
	q = h
	goto b
l:
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	T = ah
	goto o
m:
	S = g
	goto n
q:
	*(*int32)(unsafe.Add(b, uint32(l3))) = q
	goto r
}
func Fn2455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, f, k, o, E, e, F, g, G, p, q, l, n, r, s int32
	var H, I, t, h, u, i, v, J, K, L, N, O, P, j, Q, R int32
	var w, S, T, x, y, U, V, W, X, Y, z, A, B, Z, C, aa int32
	var c int32
	D = m.G0
	d = D - 32
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = f & 8388608
	if l1 != 0 {
		goto f
	}
	if k != 0 {
		goto g
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	x = 0
	if base.B2i32(T == x)|base.B2i32(f&131072 == x) != 0 {
		goto b
	}
	y = 0
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8550615, y)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	c = y
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
b:
	if l2 == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 == V {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if W != 1 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 16
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8550690, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	c = 0
	goto a
f:
	if f&16 != 0 {
		goto h
	}
	if k == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if g == e {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if G&1 != 0 {
		goto i
	}
	t = g
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(h == e)
	if h == e {
		i = u
		goto e
	}
	if h != 0 {
		t = h
		goto j
	}
	i = u
e:
	v = i
k:
	if v != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	j = 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P + j
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O + j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L + j
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8550772, d+j)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	c = 0
	goto a
h:
	o = 0
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8550939, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		c = o
		goto a
	}
c:
	m.StepsLeft = b
	return 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)+268))
	if p == 0 {
		goto l
	}
	q = p + 1
	l = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = q - 1
	r = 0
	s = base.B2i32(n != r)
	if n == r {
		i = s
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+284))
	I = *(*int32)(unsafe.Add(a, uint32(H+l)))
	if I != e {
		q = n
		l = l + 4
		goto m
	}
	i = s
	goto e
l:
	v = 0
	goto k
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if base.B2i32(R == 0)|f&16 != 0 {
		goto b
	}
	w = 0
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8551098, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	c = w
	goto a
d:
	z = 1
	if k == 0 {
		c = z
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 == A {
		c = z
		goto a
	}
	if A == 0 {
		goto n
	}
	C = 0
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8551015, C)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	c = C
	goto a
n:
	B = 0
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8550854, B)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	c = B
	goto a
}
func Fn2479(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, E, r, F, s, t, u, f, g, h, i, G, H, v, w, j int32
	var k, I, d, J, x, K, y, z, A, l, n, o, p, L, N, B int32
	var C, q, D, O, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, _consts[60]))
	r = *(*int32)(unsafe.Add(a, uint32(E)+260))
	F = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if c != F {
		goto a
	}
	s = 16
	t = l1 + s
	u = r + s
	if t == u {
		goto f
	}
	f = t
	g = u
	h = c
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto h
	}
	i = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[105]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[105]))))
	if v == w {
		f = f + i
		g = g + i
		h = h - i
		goto g
	}
	j = v - w
c:
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if I&2 != 0 {
		D = k
		goto d
	}
	e = k
b:
	m.StepsLeft = b
	return e
d:
	O = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e = O
	goto b
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, _consts[60]))
	x = *(*int32)(unsafe.Add(a, uint32(J)+256))
	K = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if d != K {
		e = l1
		goto b
	}
	y = 16
	z = l1 + y
	A = x + y
	if z == A {
		goto i
	}
	l = z
	n = A
	o = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto k
	}
	p = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[105]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[105]))))
	if B == C {
		l = l + p
		n = n + p
		o = o - p
		goto j
	}
	q = B - C
e:
	if q != 0 {
		e = l1
		goto b
	}
	D = l0
	goto d
f:
	j = 0
	goto c
h:
	j = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto c
i:
	q = 0
	goto e
k:
	q = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto e
}
func Fn2515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	J = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if uint32(J) <= uint32(g) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1+g<<2)))
	if j == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(b, uint32(j)+60))
	L = *(*int32)(unsafe.Add(b, uint32(j)+56))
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
	Fn2523(m, O, s, l0, 0, l3)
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
	w = *(*int32)(unsafe.Add(b, uint32(l0)+272))
	if uint32(w) <= uint32(e) {
		goto b
	}
	l = e << 2
	h = *(*int32)(unsafe.Add(b, uint32(l1+l)))
	if h == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)+60))
	f = l2 + l
	y = *(*int32)(unsafe.Add(b, uint32(h)+56))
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
	Fn4476(m, r)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn4606(m, H)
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
	Fn2523(m, A, n, l0, E, l3)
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
func Fn2521(m *base.Module, l0 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[106]))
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
	Fn2509(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak&-524297 | 8
	m.StepsLeft = b - 1
	al = Fn4475(m, d, l0)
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
	aa = Fn2492(m, Y, Z)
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
	Fn2491(m, ac)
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
	ah = Fn2502(m, ae, af, ag, t, t)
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
	S = Fn2507(m, Q, R)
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
	Fn2508(m, U, V, W)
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
	q = c + 156
	J = *(*int32)(unsafe.Add(a, uint32(c)+308))
	r = c + 4
	K = *(*int32)(unsafe.Add(a, uint32(c)+312))
	m.StepsLeft = b - 1
	s = Fn2524(m, q, J, r, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s == 2 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+308))
	O = *(*int32)(unsafe.Add(a, uint32(c)+312))
	m.StepsLeft = b - 1
	Fn2525(m, q, N, r, O, s)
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
	G = 11252404
	H = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = p << 8 >> 31 & j
	m.StepsLeft = b - 1
	Fn2521(m, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		*(*int32)(unsafe.Add(a, _consts[107])) = H
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn2534(m *base.Module, l0 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	c = Fn4431(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4435(m, c)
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
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if z <= i {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+180))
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
		O = Fn4510(m, d+16, N)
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
func Fn2564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, j, e, p, q, r, g, s, t, k, u, v, w, x, d int32
	var l, y, z, h, i, n, A, B, C, D, E, F, G, f int32
	var H, I int64
	o = m.G0
	c = o - 32
	m.G0 = c
	if l2 != 18 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
g:
	f = 0
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
f:
	j = -1
	if l2 != 6 {
		f = j
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if p == 0 {
		f = j
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(e)+220))
	g = 0
	m.StepsLeft = b - 1
	Fn4111(m, r, l0, e, c+16, g, g, g)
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
	Fn4321(m, l0)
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
	Fn4337(m, c+16)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[40]))
	if E == 0 {
		goto j
	}
e:
	f = -1
	goto c
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn2636(m, l0)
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
	Fn4605(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 16
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8479059, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2615(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, j, A, B, C, D, E, e, k, F, G, H, I, l, J int32
	var K, c, q, n, L, N, r, s, h, O, o, p, t, u, f, i int32
	var P, Q, v, g, R, S, T, U, V, W, w, X, Y, Z, aa, x int32
	var y int32
	_, _, _, _ = N, S, U, Z
	z = m.G0
	d = z - 16
	m.G0 = d
	if l1 != 0 {
		y = 0
		goto d
	}
	m.StepsLeft = b - 1
	j = Fn4590(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	m.StepsLeft = b - 1
	Fn4429(m, j, B, 80, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	E = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	e = E
	k = D * 24
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		y = j
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if F != 0 {
		goto g
	}
h:
	x = 24
	e = e + x
	k = k - x
	goto f
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return y
a:
	m.StepsLeft = b
	return 0
g:
	G = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	H = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	l = G << 3
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	n = int32(*(*int8)(unsafe.Add(a, _consts[108])))
	if 57 < n {
		goto c
	}
	if n <= 47 {
		goto i
	}
j:
	N = 8392762
	r = 3
	s = c + 28
	h = 0
	O = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	o = base.B2i32(O == 45)
	p = int32(*(*int8)(unsafe.Add(a, uint32(o)+uint32(_consts[108]))))
	if base.B2i32(p == 48)&1 != 0 {
		g = h
		goto b
	}
	t = r - o
	u = 10
	if base.B2i32(u < t)|base.B2i32(t == u)&base.B2i32(51 <= p) != 0 {
		g = h
		goto b
	}
	f = p - 48
	i = o + 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	if r == i {
		goto l
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[108]))))
	v = (Q - 48) & 255
	if 9 < uint32(v) {
		g = h
		goto b
	}
	f = f*10 + v
	i = i + 1
	goto k
e:
	m.G0 = c + 32
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if W != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn2856(m, d, 8479432, 5, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Z = Fn4466(m, j, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto h
c:
	m.StepsLeft = b - 1
	U = Fn4459(m, q, 8392762, 3, c+8)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
i:
	if n != 45 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if uint32((L-58)&255) < 246 {
		goto c
	}
	goto j
o:
	if g == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	S = Fn4467(m, q, R, c+8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
b:
	goto o
l:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if P == 45 {
		goto p
	}
	if f < 0 {
		g = h
		goto b
	}
q:
	g = 1
	goto b
p:
	if f-1 < 0 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0 - f
	goto q
m:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
	goto n
}
func Fn2628(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, D, d, E, F, G, k, H, l, I, n, o, f, J, K, g int32
	var p, e, q, L, N, h, i, O, r, P, s, Q, R, S, T, U int32
	var V, W, X, t, u, v, w, j, Y, x, Z, c, y, aa, ab, ac int32
	var z, ad, A, ae, af, B, ag, ah int32
	_, _ = D, T
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if C&128 != 0 {
		goto e
	}
f:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 1073741824 <= uint32(V) {
		goto g
	}
h:
	m.StepsLeft = a - 1
	Fn2625(m, l0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	t = l0 + 32
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(b, uint32(u)+20))
	if v != 0 {
		goto i
	}
	c = t
	y = u
j:
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(y)+19)))
	if aa&64 == 0 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch ab - 6 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	m.StepsLeft = a
	return
e:
	D = 11253576
	d = int32(uint32(l0) >> 3)
	E = int32(*(*uint8)(unsafe.Add(b, _consts[110])))
	if E&4 != 0 {
		goto m
	}
	l = *(*int32)(unsafe.Add(b, _consts[111]))
	I = *(*int32)(unsafe.Add(b, _consts[112]))
	n = l + (I|d)<<2
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	if o == -1 {
		goto c
	}
	f = o + l
	J = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if d == J {
		goto o
	}
p:
	n = f + 12
	goto n
q:
	if g != 0 {
		goto r
	}
s:
	goto f
d:
	goto q
c:
	g = 0
	goto d
m:
	F = *(*int32)(unsafe.Add(b, _consts[113]))
	if uint32(F) <= uint32(d) {
		goto c
	}
	G = *(*int32)(unsafe.Add(b, _consts[111]))
	k = G + d<<4
	H = int32(*(*uint8)(unsafe.Add(b, uint32(k)+8)))
	if H != 0 {
		g = k
		goto d
	}
	goto c
o:
	K = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if K == 0 {
		g = f
		goto d
	}
	goto p
r:
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	e = p & -4
	q = p & 3
	if q == 2 {
		goto t
	}
	m.StepsLeft = a - 1
	Fn2592(m, e, q, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
u:
	m.StepsLeft = a - 1
	T = Fn4475(m, 11253576, d)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto s
t:
	L = *(*int32)(unsafe.Add(b, uint32(e)+20))
	N = *(*int32)(unsafe.Add(b, uint32(e)+16))
	h = N
	i = L * 24
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	Fn4476(m, e)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4606(m, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto u
w:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(h+8))))
	if O != 0 {
		goto x
	}
y:
	s = 24
	h = h + s
	i = i - s
	goto v
x:
	r = *(*int32)(unsafe.Add(b, uint32(h)))
	m.StepsLeft = a - 1
	Fn2592(m, r&-4, r&3, l0)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		goto y
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn71(m, l0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto h
i:
	w = v << 4
	j = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn2626(m, l0, l0+j+32)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = j + 16
	if w != x {
		j = x
		goto z
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = t + w
	y = Z
	goto j
l:
	B = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4476(m, B)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4606(m, B)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
k:
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(c)+9)))
	if ac == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	ad = *(*int32)(unsafe.Add(b, uint32(z)))
	A = ad - 1
	*(*int32)(unsafe.Add(b, uint32(z))) = A
	if A != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn4610(m, ae)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn2633(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, A, d, q, B, C, D, r, E, F, G, s, H, f, g, c int32
	var I, h, t, i, j, k, J, l, K, L, N, O, P, Q, u, R int32
	var S, T, U, n, V, o, W, e, X, Y, v, p, w, x, y, Z int32
	_ = T
	z = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if 1073741824 <= uint32(z) {
		goto d
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	e = Fn2630(m, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(e)+16))
	v = *(*int32)(unsafe.Add(b, uint32(Y)+20))
	if v != 0 {
		goto e
	}
c:
	m.StepsLeft = a - 1
	Fn2631(m, e, l0)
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
	s = Fn4488(m, 11253036, G)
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
	c = Fn2630(m, g)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+20))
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
	Q = *(*int32)(unsafe.Add(b, uint32(g)+180))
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
	T = Fn2846(m, d, S)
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
	B = Fn75(m, l0)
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
	E = Fn2633(m, l0)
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
	J = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = J
	m.StepsLeft = a - 1
	l = Fn4590(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.MemoryCopy(m, l, f, int32(48))
	L = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	N = Fn2633(m, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l))) = N
	m.StepsLeft = a - 1
	Fn74(m, c, l)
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
func Fn2657(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, q, F, f, G, c, H, I, J, r, K, d, s, t, u, k int32
	var L, N, O, g, h, P, l, Q, v, R, S, T, w, U, e, x int32
	var y, z, n, V, W, X, i, Y, o, A, B, C, Z, p, D, aa int32
	var j, ab int32
	var ac int64
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn2652(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if I == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if J == 0 {
		g = c
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if r == 0 {
		goto h
	}
	k = r
i:
	L = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if L != 0 {
		g = k
		goto d
	}
	m.StepsLeft = b - 1
	N = Fn2646(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if h == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+196)))
	if P&1 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if v&65280 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
b:
	m.StepsLeft = b - 1
	Fn2648(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if T == 0 {
		i = c
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if w == 0 {
		goto j
	}
	n = w
k:
	V = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if V != 0 {
		i = n
		goto e
	}
	m.StepsLeft = b - 1
	W = Fn2646(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = W
e:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if Y == 0 {
		goto c
	}
	o = i + 56
	A = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if A&65280 == 0 {
		j = o
		goto f
	}
	if A&255 == 10 {
		goto l
	}
	p = o
m:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
	j = p
f:
	ac = *(*int64)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
c:
	m.StepsLeft = b
	return
g:
	q = 1
	m.StepsLeft = b - 1
	Fn2806(m, q, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn2807(m, 1, f, f, f, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
h:
	K = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if s != 0 {
		d = s
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if t != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	k = d
	goto i
o:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(t)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = u
	goto p
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)+128))
	e = U
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if x != 0 {
		e = x
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if y != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e
	n = e
	goto k
r:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(y)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = z
	goto s
l:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = B + 8
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if Z == 0 {
		j = C
		goto f
	}
	p = C
	goto m
}
func Fn2745(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn2832(m, l, b+32, b+12, 0, b+8)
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
	Fn2807(m, r, t, s, q, p)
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
	Fn2833(m, b+12)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if E == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[115]))
	F = *(*int32)(unsafe.Add(a, _consts[116]))
	u = *(*int32)(unsafe.Add(a, _consts[114]))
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
	H = Fn60(m, 11252976, 11252928)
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
	*(*int32)(unsafe.Add(a, _consts[114])) = v
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[116])) = K
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[115])) = h
	if v&65280 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	goto b
e:
	k = 1
	m.StepsLeft = c - 1
	Fn2806(m, k, k)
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
	o = 12
	goto j
l:
	*(*int32)(unsafe.Add(a, _consts[114])) = 0
	goto b
}
func Fn2752(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, q, r, s, t, u, v, w, x, y, z, h, A int32
	var B, e, f, C, d, D, E, F, i, G, j, H, k, I, g, J int32
	var l, K, L, N, O, P, Q, R int32
	_ = Q
	n = m.G0
	c = n - 48
	m.G0 = c
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	m.StepsLeft = b - 1
	q = Fn2837(m, p, 8515538, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != -1 {
		goto e
	}
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 1 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	u = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	m.StepsLeft = b - 1
	w = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	m.StepsLeft = b - 1
	y = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	h = *(*int32)(unsafe.Add(a, _consts[117]))
	A = *(*int32)(unsafe.Add(a, uint32(h)+20))
	B = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = B
	f = A * 24
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4461(m, K, 8466028, 8, c+32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, _consts[60]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+136))
	m.StepsLeft = b - 1
	Q = Fn4455(m, N, P, c+16)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	Fn4545(m, 8192, 8555196, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if C == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if d == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if D == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch F - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	l = 24
	e = e + l
	f = f - l
	goto i
c:
	m.StepsLeft = b - 1
	Fn2861(m, g, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
d:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	g = k
	goto c
l:
	j = c + 16
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if H&64 != 0 {
		g = j
		goto c
	}
	k = j
	goto d
k:
	i = c + 32
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 == 0 {
		k = i
		goto d
	}
	g = i
	goto c
}
func Fn2869(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, Z, f, aa, C, g, e, ab, ac, k, ad, l, ae, D, n int32
	var af, t, h, E, F, G, H, u, I, J, K, v, L, N, ag, i int32
	var j, d, ah, O, P, Q, o, R, ai, aj, ak, al, S, am, an, w int32
	var x, ao, T, y, U, p, q, ap, V, aq, ar, W, z, X, A, B int32
	var as, at, au, av, aw, ax, ay, az, Y, aA, aB, aC, aD, aE, aF, aG int32
	var aH, r, aI, aJ int32
	_, _ = al, am
	s = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = m.G0
	f = Z - 32
	m.G0 = f
	aa = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aa != 0 {
		r = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C == 0 {
		goto e
	}
	g = C
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	if ab == 1 {
		goto l
	}
m:
	g = g + 16
	goto k
n:
	m.StepsLeft = b
	return base.B2i32(r != 0)
o:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	m.StepsLeft = b - 1
	Fn4547(m, 16, 8487823, f)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	goto n
e:
	az = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if az == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if Y == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
f:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aC == 0 {
		r = s
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = c
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, aD, aE)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == -1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = 0
	r = s
	goto b
l:
	if e&3 == 0 {
		h = e
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ac == 0 {
		goto p
	}
	k = e + 1
	if k&3 == 0 {
		h = k
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad == 0 {
		i = k
		goto d
	}
	l = e + 2
	if l&3 == 0 {
		h = l
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ae == 0 {
		i = l
		goto d
	}
	D = 3
	n = e + D
	if n&D == 0 {
		h = n
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if af == 0 {
		i = n
		goto d
	}
	t = e + 4
	if t&3 != 0 {
		i = t
		goto d
	}
	h = t
c:
	E = h - 5
	F = h - 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	H = E + G
	u = F + G
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = u
		goto q
	}
	K = H
	v = u
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	N = K + L
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ag != 0 {
		K = N
		v = v + L
		goto r
	}
	i = N
d:
	j = i - e
s:
	m.StepsLeft = b - 1
	d = Fn4609(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	O = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	P = d + 16
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	o = O
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = Q + o
	if uint32(R) < uint32(Q+j) {
		goto u
	}
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(P+j))) = uint8(ak)
	al = 11250896
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == 0 {
		goto v
	}
	w = S
w:
	x = *(*int32)(unsafe.Add(a, _consts[119]))
	ao = *(*int32)(unsafe.Add(a, _consts[120]))
	T = *(*int32)(unsafe.Add(a, uint32(x+(ao|w)<<2)))
	if T == -1 {
		goto g
	}
	y = T + x
	U = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if U == d {
		A = y
		goto h
	}
	p = y
	q = U
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(ap != w) != 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V != aq {
		goto i
	}
	m.StepsLeft = b - 1
	ar = Fn6131(m, q+16, d+16, V)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		A = p
		goto h
	}
i:
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if W == -1 {
		goto g
	}
	z = W + x
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X != d {
		p = z
		q = X
		goto x
	}
	A = z
h:
	B = A
y:
	if B != 0 {
		goto z
	}
j:
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	m.StepsLeft = b - 1
	Fn4545(m, 32, 8509052, f+16)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	r = -1
	goto b
p:
	j = 0
	goto s
a:
	m.StepsLeft = b
	return 0
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(P+o))) = uint8(aj)
	o = o + 1
	goto t
A:
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto m
v:
	m.StepsLeft = b - 1
	am = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = an
	goto w
g:
	B = 0
	goto y
z:
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if at != 0 {
		goto A
	}
	goto j
	goto j
}
func Fn2881(m *base.Module, l0 int32) {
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
	Fn4482(m, 11252012, 2680, d+12)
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
	v = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	Fn4482(m, v, 25, e+12)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = e + 16
	h = *(*int32)(unsafe.Add(a, _consts[122]))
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
	B = *(*int32)(unsafe.Add(a, uint32(k)+320))
	C = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if C != y {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	Fn4471(m, D, c)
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
	Fn120(m, O, 2)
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
	Fn2874(m, o, -1, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	Fn4482(m, V, 1644, l0)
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
func Fn2926(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, c, y, p, ac, ad, ae, af, f, z, q, ag, g, ah, A, ai int32
	var B, C, D, aj, E, F, ak, G, k, al, am, an, ao, d, ap, l int32
	var aq, n, ar, H, o, as, r, e, I, J, K, L, s, N, O, P int32
	var t, Q, R, at, h, i, u, S, v, au, w, av, T, aw, U, x int32
	var V, W, ax, X, Y, Z, ay, az, aA, aB, j, aC, aD, aa, aE int32
	_ = aA
	ab = m.G0
	c = ab - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	p = 8
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if ac != 0 {
		g = p
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if base.B2i32(y == 0)&base.B2i32(ad == 6) != 0 {
		g = p
		goto d
	}
	m.StepsLeft = b - 1
	ae = Fn4639(m, c+8, l0, y)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae == 0 {
		goto g
	}
	if f == 0 {
		g = p
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = z + 8
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(q) < uint32(ag) {
		B = f
		C = q
		D = z
		goto h
	}
	g = q
d:
	m.StepsLeft = b - 1
	Fn4634(m, c+8, g)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = A
	C = g
	D = ai
h:
	*(*int64)(unsafe.Add(a, uint32(B+D)+16)) = 2334395648803104367
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if E == 10 {
		goto i
	}
	G = l0
	k = E
j:
	if k == 0 {
		goto k
	}
	if k == 8 {
		goto l
	}
	m.StepsLeft = b - 1
	ao = Fn2802(m, k)
	a = m.M
	b = m.StepsLeft
	d = ao
f:
	if d&3 == 0 {
		e = d
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ap == 0 {
		goto m
	}
	l = d + 1
	if l&3 == 0 {
		e = l
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aq == 0 {
		h = l
		goto c
	}
	n = d + 2
	if n&3 == 0 {
		e = n
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ar == 0 {
		h = n
		goto c
	}
	H = 3
	o = d + H
	if o&H == 0 {
		e = o
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if as == 0 {
		h = o
		goto c
	}
	r = d + 4
	if r&3 != 0 {
		h = r
		goto c
	}
	e = r
b:
	I = e - 5
	J = e - 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = 4
	L = I + K
	s = J + K
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = s
		goto n
	}
	P = L
	t = s
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 1
	R = P + Q
	at = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if at != 0 {
		P = R
		t = t + Q
		goto o
	}
	h = R
c:
	i = h - d
p:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != 0 {
		goto q
	}
	w = i
r:
	m.StepsLeft = b - 1
	Fn4634(m, c+8, w)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = T
	x = w
	V = aw
s:
	if i != 0 {
		goto t
	}
u:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = x
	X = W
	Y = x
v:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(X+Y)+16)) = uint8(Z)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 16
	az = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	aA = Fn2795(m, az, Z, 8431951, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		goto e
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aC&64 != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = aD - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4610(m, j)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = f
	Y = ax
	goto v
a:
	m.StepsLeft = b
	return
i:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	G = F + 8
	k = ak
	goto j
k:
	d = 8464064
	goto f
l:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	d = an + 16
	goto f
m:
	i = 0
	goto p
q:
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = S + i
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(v) < uint32(au) {
		U = u
		x = v
		V = S
		goto s
	}
	w = v
	goto r
t:
	base.MemoryCopy(m, U+V+16, d, i)
	goto u
}
func Fn3074(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, z, k, l, n, A, o, B, C, D, E, f, c int32
	var g, F, p, G, q, H, I, J, h, K, r, L, s, N, O, P int32
	var Q, t, R, u, v, S, w, T, x, y, U, V int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i == 10 {
		goto f
	}
	k = e
	l = i
g:
	n = l & 255
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if n != B {
		goto h
	}
	if uint32(n) < 4 {
		goto i
	}
	m.StepsLeft = b - 1
	C = Fn4398(m, k, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = E
	c = C
b:
	g = l0 + f
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if F == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	q = G - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto c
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
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if K == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	s = L - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4336(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, _consts[40]))
	if P != 0 {
		goto j
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t != 18 {
		goto k
	}
	if c != 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if S != 1 {
		x = v
		goto e
	}
	y = v
m:
	m.StepsLeft = b - 1
	U = Fn2986(m, l0, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return U
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = z
	goto g
h:
	f = d
	c = 0
	goto b
i:
	f = d
	c = 1
	goto b
a:
	m.StepsLeft = b
	return 0
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q
e:
	m.StepsLeft = b
	return x
n:
	if c == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if T == 1 {
		y = w
		goto m
	}
	x = w
	goto e
k:
	if t == 34 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto p
	}
	u = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = u
	m.StepsLeft = b
	return l1 + 28
p:
	u = 3
	goto q
l:
	m.StepsLeft = b
	return l1 + 56
o:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3075(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, z, A, f, B, g, l, n, C, h, o, D, E, F, G int32
	var c, i, j, H, p, I, q, J, K, L, k, N, r, O, s, P int32
	var Q, R, S, t, T, u, v, U, w, V, x, y, W, X int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z == 10 {
		goto f
	}
	f = e
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + B
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l == 10 {
		goto h
	}
	h = l
	o = g
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if D != h {
		goto j
	}
	if uint32(h) < 4 {
		goto k
	}
	m.StepsLeft = b - 1
	E = Fn4398(m, f, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = E
	i = G
b:
	j = l0 + i
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if H == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	q = I - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto c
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
c:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if N == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	s = O - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	R = *(*int32)(unsafe.Add(a, _consts[40]))
	if R != 0 {
		goto l
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t != 18 {
		goto m
	}
	if c != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if U != 1 {
		x = v
		goto e
	}
	y = v
o:
	m.StepsLeft = b - 1
	W = Fn2986(m, l0, y)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	f = A + 8
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	h = C
	o = n + 8
	goto i
j:
	c = 0
	i = d
	goto b
k:
	c = 1
	i = d
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return S
e:
	m.StepsLeft = b
	return x
p:
	if c == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if V == 1 {
		y = w
		goto o
	}
	x = w
	goto e
m:
	if t == 34 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto r
	}
	u = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = u
	m.StepsLeft = b
	return l1 + 28
r:
	u = 3
	goto s
n:
	m.StepsLeft = b
	return l1 + 56
q:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3078(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, l, y, z, d, f, g, n, o, A, h, p, B, C, D int32
	var E, c, i, j, F, q, G, r, H, I, J, K, s, L, t, u int32
	var N, v, O, w, x, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2963(m, k, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 11252440
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + f
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if n == 10 {
		goto g
	}
	h = n
	p = g
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B != h {
		goto i
	}
	if uint32(h) < 4 {
		goto j
	}
	m.StepsLeft = b - 1
	C = Fn4398(m, d, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = C
	i = E
c:
	j = l0 + i
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if F == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	r = G - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[40]))
	if J != 0 {
		goto k
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if s != 18 {
		goto l
	}
	if c != 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if N != 1 {
		w = u
		goto e
	}
	x = u
n:
	m.StepsLeft = b - 1
	P = Fn2986(m, l0, x)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return P
f:
	if l != 10 {
		d = e
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	d = y + 8
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	h = A
	p = o + 8
	goto h
i:
	c = 0
	i = f
	goto c
j:
	c = 1
	i = f
	goto c
k:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return w
o:
	if c == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if O == 1 {
		x = v
		goto n
	}
	w = v
	goto e
l:
	if s == 34 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto q
	}
	t = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = t
	m.StepsLeft = b
	return l1 + 28
q:
	t = 3
	goto r
m:
	m.StepsLeft = b
	return l1 + 56
p:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3084(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, i, j, z, k, l, n, A, o, B, C, D, E, f, c int32
	var g, F, p, G, q, H, I, J, h, K, r, L, s, N, O, P int32
	var Q, t, R, u, v, S, w, T, x, y, U, V int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if i == 10 {
		goto f
	}
	k = e
	l = i
g:
	n = l & 255
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if n != B {
		goto h
	}
	if uint32(n) < 4 {
		goto i
	}
	m.StepsLeft = b - 1
	C = Fn4398(m, k, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = E
	c = C ^ 1
b:
	g = l0 + f
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if F == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	q = G - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto c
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
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if K == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	s = L - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4336(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, _consts[40]))
	if P != 0 {
		goto j
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t != 18 {
		goto k
	}
	if c != 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if S != 1 {
		x = v
		goto e
	}
	y = v
m:
	m.StepsLeft = b - 1
	U = Fn2986(m, l0, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return U
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = z
	goto g
h:
	f = d
	c = 1
	goto b
i:
	f = d
	c = 0
	goto b
a:
	m.StepsLeft = b
	return 0
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q
e:
	m.StepsLeft = b
	return x
n:
	if c == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if T == 1 {
		y = w
		goto m
	}
	x = w
	goto e
k:
	if t == 34 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto p
	}
	u = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = u
	m.StepsLeft = b
	return l1 + 28
p:
	u = 3
	goto q
l:
	m.StepsLeft = b
	return l1 + 56
o:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, z, A, f, B, g, l, n, C, h, o, D, E, F, G int32
	var c, i, j, H, p, I, q, J, K, L, k, N, r, O, s, P int32
	var Q, R, S, t, T, u, v, U, w, V, x, y, W, X int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z == 10 {
		goto f
	}
	f = e
g:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + B
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l == 10 {
		goto h
	}
	h = l
	o = g
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if D != h {
		goto j
	}
	if uint32(h) < 4 {
		goto k
	}
	m.StepsLeft = b - 1
	E = Fn4398(m, f, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = E ^ 1
	i = G
b:
	j = l0 + i
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if H == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	q = I - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto c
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
c:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if N == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	s = O - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	R = *(*int32)(unsafe.Add(a, _consts[40]))
	if R != 0 {
		goto l
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t != 18 {
		goto m
	}
	if c != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if U != 1 {
		x = v
		goto e
	}
	y = v
o:
	m.StepsLeft = b - 1
	W = Fn2986(m, l0, y)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b
	return W
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	f = A + 8
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	h = C
	o = n + 8
	goto i
j:
	c = 1
	i = d
	goto b
k:
	c = 0
	i = d
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return S
e:
	m.StepsLeft = b
	return x
p:
	if c == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if V == 1 {
		y = w
		goto o
	}
	x = w
	goto e
m:
	if t == 34 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto r
	}
	u = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = u
	m.StepsLeft = b
	return l1 + 28
r:
	u = 3
	goto s
n:
	m.StepsLeft = b
	return l1 + 56
q:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3088(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, l, y, z, d, f, g, n, o, A, h, p, B, C, D int32
	var E, c, i, j, F, q, G, r, H, I, J, K, s, L, t, u int32
	var N, v, O, w, x, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if l != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn2963(m, k, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 11252440
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + f
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if n == 10 {
		goto g
	}
	h = n
	p = g
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B != h {
		goto i
	}
	if uint32(h) < 4 {
		goto j
	}
	m.StepsLeft = b - 1
	C = Fn4398(m, d, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = C ^ 1
	i = E
c:
	j = l0 + i
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if F == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	r = G - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[40]))
	if J != 0 {
		goto k
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if s != 18 {
		goto l
	}
	if c != 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if N != 1 {
		w = u
		goto e
	}
	x = u
n:
	m.StepsLeft = b - 1
	P = Fn2986(m, l0, x)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return P
f:
	if l != 10 {
		d = e
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	d = y + 8
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	h = A
	p = o + 8
	goto h
i:
	c = 1
	i = f
	goto c
j:
	c = 0
	i = f
	goto c
k:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K
e:
	m.StepsLeft = b
	return w
o:
	if c == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if O == 1 {
		x = v
		goto n
	}
	w = v
	goto e
l:
	if s == 34 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto q
	}
	t = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = t
	m.StepsLeft = b
	return l1 + 28
q:
	t = 3
	goto r
m:
	m.StepsLeft = b
	return l1 + 56
p:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3092(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, y, z, A, B, C, D, E, F, e, f, G, H, h int32
	var I, q, i, j, k, r, s, t, l, u, n, J, K, g, L, v int32
	var N, w, O, P, Q, R, S, T int32
	var U, V, W, X, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 4 {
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
	Q = Fn3091(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return Q
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G <= 57 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != I {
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if L == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = N - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4610(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
h:
	if g != 0 {
		goto c
	}
	goto d
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	o = U
	p = base.F64_convert_i32_s(C)
	goto e
r:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if A != B {
		goto d
	}
	goto c
p:
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(E)
	p = X
	goto e
q:
	V = *(*float64)(unsafe.Add(a, uint32(d)))
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	o = V
	p = W
	goto e
s:
	m.StepsLeft = b - 1
	J = Fn4421(m, e, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	g = J
	goto f
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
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
func Fn3093(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn3091(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn2986(m, l0, x)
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
	Fn4610(m, Q)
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
	L = Fn4421(m, e, f)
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
func Fn3094(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn3091(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn2986(m, l0, x)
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
	Fn4610(m, Q)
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
	L = Fn4421(m, e, f)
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
func Fn3101(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn3091(m, l0, l1, d, c)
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
	if base.F64_eq(o, p) != 0 {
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
	Fn4610(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
h:
	if g != 0 {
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
	if B != C {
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
	K = Fn4421(m, e, f)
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
func Fn3102(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn3091(m, l0, l1, d, c)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn2986(m, l0, x)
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
	Fn4610(m, R)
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
	N = Fn4421(m, e, f)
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
func Fn3103(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn3091(m, l0, l1, d, c)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn2986(m, l0, x)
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
	Fn4610(m, R)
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
	N = Fn4421(m, e, f)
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
func Fn3109(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, y, z, A, B, C, D, E, F, e, f, G, H, h int32
	var I, q, i, j, k, r, s, t, l, u, n, J, K, g, L, v int32
	var N, w, O, P, Q, R, S, T int32
	var U, V, W, X, o, p float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 4 {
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
	Q = Fn3108(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return Q
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 6 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == f {
		g = 1
		goto f
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G <= 57 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h != I {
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if L == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	w = N - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4610(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
h:
	if g == 0 {
		goto c
	}
	goto d
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D - 4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch z - 4 {
	case 0:
		goto r
	case 1:
	default:
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	o = U
	p = base.F64_convert_i32_s(C)
	goto e
r:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == B {
		goto d
	}
	goto c
p:
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = base.F64_convert_i32_s(E)
	p = X
	goto e
q:
	V = *(*float64)(unsafe.Add(a, uint32(d)))
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	o = V
	p = W
	goto e
s:
	m.StepsLeft = b - 1
	J = Fn4421(m, e, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	g = J
	goto f
l:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if H < 58 {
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
func Fn3110(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn3108(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn2986(m, l0, x)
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
	Fn4610(m, Q)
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
	L = Fn4421(m, e, f)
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
func Fn3111(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = Fn3108(m, l0, l1, c, d)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if U != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	V = Fn2986(m, l0, x)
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
	Fn4610(m, Q)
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
	L = Fn4421(m, e, f)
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
func Fn3118(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn3108(m, l0, l1, d, c)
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
	Fn4610(m, P)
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
	K = Fn4421(m, e, f)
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
func Fn3119(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn3108(m, l0, l1, d, c)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn2986(m, l0, x)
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
	Fn4610(m, R)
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
	N = Fn4421(m, e, f)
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
func Fn3120(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn3108(m, l0, l1, d, c)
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
	V = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if V != 1 {
		y = x
		goto l
	}
	m.StepsLeft = b - 1
	W = Fn2986(m, l0, x)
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
	Fn4610(m, R)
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
	N = Fn4421(m, e, f)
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
func Fn3146(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, h, u, v, d, w, x, i, y, z, A, B, n, C, e int32
	var j, D, o, f, E, F, p, G, H, I, g, k, J, q, K, L int32
	var l, N, r, O, s, P, Q, R int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if u == 12 {
		goto e
	}
	d = h
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		g = d
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x == 10 {
		goto g
	}
	e = d
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if o&65280 != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	p = F - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if H&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if N == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	s = O - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R + 28
e:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	d = v
	goto f
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if q&65280 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if y != 0 {
		goto l
	}
	n = i + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if C == 0 {
		g = n
		goto c
	}
	e = n
	goto h
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	Fn2967(m, d, c, 1, int32(uint32(A)>>31))
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
i:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	goto j
k:
	m.StepsLeft = b - 1
	Fn4336(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3160(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, t, u, c, v, d, w, x, j, y, z, A, B, p, C int32
	var e, f, D, E, g, k, F, q, G, H, r, I, J, K, h, L int32
	var N, i, l, O, s, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	t = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if t == 0 {
		goto d
	}
	c = o
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		h = d
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x == 10 {
		goto f
	}
	e = d
g:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D == 10 {
		goto h
	}
	g = c
i:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if q&65280 != 0 {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	r = H - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4321(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q + 28
d:
	m.StepsLeft = b - 1
	Fn2963(m, n, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = 11252440
		goto e
	}
b:
	m.StepsLeft = b
	return 0
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if L == 10 {
		goto m
	}
	i = c
n:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if s&65280 == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if y != 0 {
		goto o
	}
	p = j + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if C == 0 {
		h = p
		goto c
	}
	e = p
	goto g
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	Fn2967(m, d, c, 8, int32(uint32(A)>>31))
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	g = E + 8
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
	goto k
l:
	m.StepsLeft = b - 1
	Fn4336(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
m:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	i = N + 8
	goto n
}
func Fn3221(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, B, C, e, n, D, g, E, F, h, G, H, I, c, o int32
	var J, K, p, L, N, d, O, P, Q, q, R, S, r, s, t, u int32
	var T, i, v, U, f, V, w, x, y, W, j, X, z, Y, A, Z int32
	var aa, ab int32
	var ac int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + k
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if B == 0 {
		goto g
	}
	e = l
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if E == 6 {
		goto i
	}
	m.StepsLeft = b - 1
	h = Fn4358(m, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h != 0 {
		c = h
		o = h
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H&6 == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = I
	y = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = y
d:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if X == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Y - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4336(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ab + 56
g:
	m.StepsLeft = b - 1
	Fn2963(m, k, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		e = 11252440
		goto h
	}
a:
	m.StepsLeft = b
	return 0
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if J == 10 {
		goto k
	}
	p = e
l:
	L = *(*int32)(unsafe.Add(a, uint32(n)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	m.StepsLeft = b - 1
	d = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, o, p, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if P&64 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	r = 0
	if base.B2i32(S == r)|base.B2i32(d == r) != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s&65280 == 0 {
		f = d
		goto f
	}
	if s&255 == 10 {
		goto m
	}
	i = d
n:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
	f = i
f:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+w))) = ac
	x = w
	y = V
	goto j
i:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	o = F
	goto c
k:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	p = K + 8
	goto l
m:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = t + 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if T == 0 {
		f = u
		goto f
	}
	i = u
	goto n
}
func Fn3225(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn4358(m, g)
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
	Fn2963(m, j, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		e = 11252440
		goto g
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn2963(m, n, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	g = 11252440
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
	Fn4610(m, c)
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
func Fn3277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, g, w, x, e, y, h, z, A, B, C, D, f, E int32
	var i, F, G, j, l, H, c, I, n, J, o, K, p, L, q, r int32
	var N, O, k, P, s, Q, t, R, S, T int32
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w == 12 {
		goto f
	}
	e = g
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if z != 1 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A == 10 {
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn3274(m, h, e, d+12, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if E == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + G
	l = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if l&65280 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 26 {
		goto j
	}
	q = c
	r = o
k:
	if r&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4321(m, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if P == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	t = Q - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return T + 28
f:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	e = x
	goto g
c:
	m.StepsLeft = b - 1
	Fn3275(m, h, e, d+12)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		f = h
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
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if K&2 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = p
	r = L
	goto k
}
func Fn3320(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, l, n, w, c, o, x, y, p, q, r, z, g, A, B int32
	var e, C, h, D, d, i, E, F, j, s, G, H, I, J, K, k int32
	var L, t, N, u, O, P, Q int32
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l == 12 {
		goto c
	}
	c = f
	o = l
d:
	if o == 4 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 12 {
		goto f
	}
	e = g
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C == 10 {
		goto h
	}
	d = e
i:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + F
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if s&65280 != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn4409(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if L == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = N - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q + 28
c:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	c = n
	o = w
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = q + 1
	if r < q {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
n:
	m.StepsLeft = b
	return l1 + 28
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(c))) = 4746794007248502784
	goto n
f:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	e = B
	goto g
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn4083(m, h, l0+I, l1, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
h:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if D != 0 {
		goto o
	}
	d = h + 8
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
	goto k
a:
	m.StepsLeft = b
	return 0
}
func Fn3322(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, l, n, w, c, o, x, y, p, q, r, z, g, A, B int32
	var e, C, h, D, d, i, E, F, j, s, G, H, I, J, K, k int32
	var L, t, N, u, O, P, Q int32
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + v
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l == 12 {
		goto c
	}
	c = f
	o = l
d:
	if o == 4 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 12 {
		goto f
	}
	e = g
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C == 10 {
		goto h
	}
	d = e
i:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + F
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if s&65280 != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn4411(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if L == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = N - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q + 28
c:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	c = n
	o = w
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(p))) = x
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = q - 1
	if q <= r {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
n:
	m.StepsLeft = b
	return l1 + 28
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(c))) = -4476578029604175872
	goto n
f:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	e = B
	goto g
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	Fn4083(m, h, l0+I, l1, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
h:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if D != 0 {
		goto o
	}
	d = h + 8
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
	goto k
a:
	m.StepsLeft = b
	return 0
}
func Fn3324(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, j, s, t, u, k, v, l, f, e, w, x, y, z, A int32
	var B, C, D, E, n, F, G, d, g, H, o, I, h, J, K, L int32
	var N, O, i, P, Q, R, S, p, T, U, V, W, X, q int32
	_ = B
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if s != 1 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch t {
	case 0:
		goto i
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	n = Fn2961(m, c+20, j, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = G
	g = n
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if H&28 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[129]))
	if o == 0 {
		goto j
	}
	h = o
k:
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h == J {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if K&8 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	O = Fn2542(m, N, h)
	a = m.M
	b = m.StepsLeft
	i = O
h:
	if i != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2931(m, d, 8392362)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q&6 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 0
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = X
n:
	m.G0 = c + 32
	m.StepsLeft = b
	return q
e:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto c
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = v + j
	f = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if f == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+8)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 0 {
		d = e
		g = f
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if x&33554431 == 0 {
		d = e
		g = f
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	B = Fn4173(m, A, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 16
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8453426, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 1
	if uint32(k) < uint32(u&15-k) {
		goto b
	}
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	S = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if S&33554431 != 0 {
		goto o
	}
	p = 0
p:
	m.StepsLeft = b - 1
	Fn3325(m, g, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = U + 28
	goto n
j:
	m.StepsLeft = b - 1
	I = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	h = I
	goto k
l:
	i = 1
	goto h
m:
	i = 0
	goto h
o:
	p = d
	goto p
}
func Fn3326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, j, s, t, u, k, v, l, f, e, w, x, y, z, A int32
	var B, C, D, E, n, F, G, d, g, H, o, I, h, J, K, L int32
	var N, O, i, P, Q, R, S, p, T, U, V, W, X, q int32
	_ = B
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if s != 1 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch t {
	case 0:
		goto i
	case 1:
		goto d
	default:
	}
b:
	m.StepsLeft = b - 1
	n = Fn2961(m, c+20, j, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = G
	g = n
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if H&28 == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[129]))
	if o == 0 {
		goto j
	}
	h = o
k:
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h == J {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if K&8 == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+32))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	O = Fn2542(m, N, h)
	a = m.M
	b = m.StepsLeft
	i = O
h:
	if i != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2931(m, d, 8392362)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q&6 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 0
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = X
n:
	m.G0 = c + 32
	m.StepsLeft = b
	return q
e:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto c
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = v + j
	f = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if f == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l+8)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 0 {
		d = e
		g = f
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if x&33554431 == 0 {
		d = e
		g = f
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	B = Fn4173(m, A, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 16
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8453426, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 1
	if uint32(k) < uint32(u&15-k) {
		goto b
	}
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	S = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if S&33554431 != 0 {
		goto o
	}
	p = 0
p:
	m.StepsLeft = b - 1
	Fn3327(m, g, p, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = U + 28
	goto n
j:
	m.StepsLeft = b - 1
	I = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	h = I
	goto k
l:
	i = 1
	goto h
m:
	i = 0
	goto h
o:
	p = d
	goto p
}
func Fn3327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, p, c, q, d, r, s, t, i, e, u, j, k, v, w int32
	var g, x, l, y, z, A, B, n, C, D, E, F int32
	var o float64
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h != 4 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	i = l3 + t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if u&1 == 0 {
		goto e
	}
	k = e - 1
	if k < e {
		n = k
		goto c
	}
	o = float64(-2.147483649e+09)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
g:
	if l1 == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if D&32 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	E = Fn4084(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
b:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if C == 4 {
		goto b
	}
	goto g
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if l&65280 != 0 {
		goto i
	}
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if z&1 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4411(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
l:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	Fn4083(m, f, l3+v, l2, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	if h == 10 {
		goto m
	}
	c = l0
n:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d = l3 + q
	if l1 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4085(m, l1, c, d, l2, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p != 0 {
		goto l
	}
	c = f + 8
	goto n
a:
	m.StepsLeft = b
	return
e:
	j = e + 1
	if e <= j {
		n = j
		goto c
	}
	o = float64(2.147483648e+09)
	goto f
i:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	goto j
k:
	m.StepsLeft = b - 1
	Fn4409(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn3330(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4336(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[40]))
	if L != 0 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if O != 1 {
		f = e
		goto e
	}
	o = e
r:
	m.StepsLeft = b - 1
	P = Fn2986(m, l0, o)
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
	r = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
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
	if x == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4376(m, c)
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
	Fn4353(m, 18)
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
func Fn3331(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, d, p, q, i, r, c, s, t, j, k, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, e, H, I, l, J, K, f int32
	var L int32
	var g, N, n float64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + o
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d == 3 {
		goto f
	}
	if uint32(d) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = h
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
	H = *(*int32)(unsafe.Add(a, _consts[40]))
	if H != 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if I != 1 {
		f = e
		goto e
	}
	l = e
q:
	m.StepsLeft = b - 1
	J = Fn2986(m, l0, l)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = J
e:
	m.StepsLeft = b
	return f
f:
	m.StepsLeft = b
	return l1 + 28
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L
g:
	if d == 0 {
		goto r
	}
s:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if r == 1 {
		l = i
		goto q
	}
	f = i
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[40]))
	if q != 0 {
		goto d
	}
	goto s
c:
	m.StepsLeft = b
	return 0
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
	if x == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4376(m, c)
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
		goto t
	}
	n = g
u:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	n = N
	goto u
}
func Fn3333(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4336(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[40]))
	if L != 0 {
		goto q
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if O != 1 {
		f = e
		goto e
	}
	o = e
r:
	m.StepsLeft = b - 1
	P = Fn2986(m, l0, o)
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
	r = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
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
	if x == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4376(m, c)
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
	Fn4353(m, 18)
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
func Fn3334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, h, d, i, p, q, r, c, s, t, j, k, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, e, H, I, l, J, K, f int32
	var L int32
	var g, N, n float64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + o
	d = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d == 3 {
		goto f
	}
	if uint32(d) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = h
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
	H = *(*int32)(unsafe.Add(a, _consts[40]))
	if H != 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if I != 1 {
		f = e
		goto e
	}
	l = e
q:
	m.StepsLeft = b - 1
	J = Fn2986(m, l0, l)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = J
e:
	m.StepsLeft = b
	return f
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return L
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if p == 1 {
		l = i
		goto q
	}
	f = i
	goto e
g:
	if d == 0 {
		goto r
	}
s:
	m.StepsLeft = b
	return l1 + 28
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[40]))
	if r != 0 {
		goto d
	}
	goto s
c:
	m.StepsLeft = b
	return 0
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
	if x == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	y = Fn4376(m, c)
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
		goto t
	}
	n = g
u:
	if base.F64_ne(n, float64(0)) != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	n = N
	goto u
}
func Fn3335(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[40]))
	if I != 0 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if K != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	L = Fn2986(m, l0, l)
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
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
	if w == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn4376(m, c)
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
	Fn4353(m, 18)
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
func Fn3338(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[40]))
	if I != 0 {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if K != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	L = Fn2986(m, l0, l)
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
	p = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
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
	if w == 50 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn4376(m, c)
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
	Fn4353(m, 18)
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
func Fn3397(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn4588(m)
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
	Fn4336(m, G)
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
	Fn4605(m, f)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3399(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+p<<4)+11)))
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
	d = Fn4588(m)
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
	Fn2957(m, l0)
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
func Fn3656(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, I, g, J, o, p, q, K, e, L, r, N, O, P, s int32
	var t, Q, u, k, R, S, T, U, v, h, V, w, l, x, W, y int32
	var X, z, Y, Z, d, A, B, aa, i, C, ab, n, j, f, D, ac int32
	var E, ad, ae, af, ag, ah, ai, aj, F, ak, al, G int32
	H = m.G0
	c = H - 32
	m.G0 = c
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
		v = 8464064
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
	U = Fn2802(m, k)
	a = m.M
	b = m.StepsLeft
	h = U
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	Fn4553(m, 8457689, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = al
p:
	m.G0 = c + 32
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
	d = *(*int32)(unsafe.Add(a, uint32(x)+192))
	if d == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&1 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if B == i {
		goto b
	}
	if A&4 == 0 {
		goto r
	}
s:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn2575(m, d, ae, i)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 0
	goto d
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
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[40]))
	if P != 0 {
		goto d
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
	goto c
n:
	v = 8477836
	goto f
m:
	h = 8481809
	goto c
o:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	h = T + 16
	goto c
q:
	X = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X + z
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8429930, c+z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	goto d
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ai = m.T0[y].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = l0 + ah
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = ak + 28
	goto p
r:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C != 0 {
		goto t
	}
	n = B
u:
	j = n
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto w
	}
	if i != j {
		goto x
	}
	E = 1
y:
	if E != 0 {
		goto b
	}
	goto s
t:
	ab = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = ab
	goto u
x:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	j = ad
	goto v
w:
	f = i
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 0
	if base.B2i32(f == D)|base.B2i32(n == f) != 0 {
		E = base.B2i32(f != D)
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f = ac
	goto z
}
func Fn3746(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, r, s, t, h, u, v, w, x, i, d, j, y, k, z, l int32
	var A, B, n, e, C, D, E, o, f, F, G, H, I, g, J, p int32
	var q int32
	_ = E
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, _consts[39])) = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	u = *(*int32)(unsafe.Add(a, uint32(r)+52))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, c, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if w == 1 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[39])) = l0
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i != 0 {
		goto f
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e&134479872 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = c
b:
	I = *(*int32)(unsafe.Add(a, _consts[40]))
	if I != 0 {
		goto i
	}
	q = l1 + 28
j:
	m.StepsLeft = b
	return q
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn2972(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	d = c + 48
	j = i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if y == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4336(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	n = j - 1
	if n != 0 {
		d = d + 16
		j = n
		goto k
	}
	goto g
h:
	if e&134217728 != 0 {
		goto l
	}
m:
	if e&262144 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = c
	goto b
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn2980(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto m
n:
	E = 11252752
	o = *(*int32)(unsafe.Add(a, _consts[131]))
	f = *(*int32)(unsafe.Add(a, uint32(o)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, _consts[130])) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, _consts[132])) = G
	*(*int32)(unsafe.Add(a, _consts[131])) = f
	m.StepsLeft = b - 1
	Fn4610(m, o)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if J == 149 {
		q = g
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = g
	p = 11253092
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.StepsLeft = b
	return p
}
func Fn3763(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, s, c, t, f, l, n, u, v, e, o, p, w, q, g, x int32
	var y, z, A, h, B, C, D, d, i, E, F, j, G, H, I, J int32
	var K, L, N, O, P, r, Q, R int32
	k = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if u == k {
		goto g
	}
	e = n
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch o - 8 {
	case 0:
		q = f
		goto e
	case 1:
		goto c
	case 2:
		goto i
	default:
	}
	if o != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3201(m, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return R + 28
g:
	m.StepsLeft = b - 1
	Fn2963(m, l, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		e = 11252440
		goto h
	}
a:
	m.StepsLeft = b
	return 0
f:
	E = *(*int32)(unsafe.Add(a, uint32(g)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+36))
	m.StepsLeft = b - 1
	j = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3755(m, g, i, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	if d == 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if O&64 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	r = P - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	h = Fn4358(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h != 0 {
		d = h
		i = h
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if C&6 == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = 0
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if x != 6 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	d = 0
	i = y
	goto f
i:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if w != 8 {
		goto c
	}
	q = p + 8
	goto e
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if H == 15 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3325(m, j, K, l1, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 1
	goto d
}
func Fn3772(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, e, u, f, l, n, v, o, g, w, x, y, z, h int32
	var A, B, i, d, C, D, j, E, F, G, H, I, J, K, L, p int32
	var N, O, k, P, q, Q, r, R, S, T int32
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + u
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch l - 8 {
	case 0:
		o = f
		goto d
	case 1:
		goto c
	case 2:
		goto h
	default:
	}
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3201(m, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if P == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Q - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4336(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return T + 28
f:
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+36))
	m.StepsLeft = b - 1
	j = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if j != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3765(m, g, i, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	if d == 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	h = Fn4358(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h != 0 {
		i = h
		d = h
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = 0
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w != 6 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	i = x
	d = 0
	goto f
h:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if v != 8 {
		goto c
	}
	o = n + 8
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if F == 15 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3327(m, j, H, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 1
	goto g
}
func Fn3773(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, s, c, t, f, l, n, u, v, e, o, p, w, q, g, x int32
	var y, z, A, h, B, C, d, i, D, E, j, F, G, H, I, J int32
	var K, L, N, r, O, P int32
	k = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + t
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if u == k {
		goto g
	}
	e = n
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch o - 8 {
	case 0:
		q = f
		goto d
	case 1:
		goto c
	case 2:
		goto i
	default:
	}
	if o != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3201(m, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return P + 28
g:
	m.StepsLeft = b - 1
	Fn2963(m, l, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		e = 11252440
		goto h
	}
a:
	m.StepsLeft = b
	return 0
e:
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+36))
	m.StepsLeft = b - 1
	j = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3765(m, g, i, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	if d == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	r = N - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	h = Fn4358(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h != 0 {
		d = h
		i = h
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = 0
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if x != 6 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	d = 0
	i = y
	goto e
i:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if w != 8 {
		goto c
	}
	q = p + 8
	goto d
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if G == 15 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3327(m, j, I, l1, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto f
l:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 1
	goto f
}
func Fn3779(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, F, G, c, H, I, i, J, n, K, o, L, N, O, P int32
	var f, Q, p, q, j, k, r, s, R, S, t, g, u, h, v, T int32
	var d, U, l, V, w, W, x, X, Y, Z, aa, y, ab, z, A, ac int32
	var B, ad, C, D, ae, af int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + E
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch F - 8 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	d = 0
c:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if V == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	x = W - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4336(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	Z = *(*int32)(unsafe.Add(a, _consts[40]))
	if Z == 0 {
		goto j
	}
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aa
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y != 18 {
		goto l
	}
	if d != 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if ac != 1 {
		C = A
		goto e
	}
	D = A
n:
	m.StepsLeft = b - 1
	ae = Fn2986(m, l0, D)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b
	return ae
i:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	e = T + 8
	goto g
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	c = Fn4122(m, 0, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if c == f {
		d = 1
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Q&1 != 0 {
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
a:
	m.StepsLeft = b
	return 0
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if J == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
	goto k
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
	R = *(*int32)(unsafe.Add(a, uint32(f)+284))
	S = *(*int32)(unsafe.Add(a, uint32(R+j)))
	if S != c {
		q = k
		j = j + 4
		goto t
	}
	h = s
	goto b
s:
	v = 0
	goto r
e:
	m.StepsLeft = b
	return C
u:
	if d == 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if ad == 1 {
		D = B
		goto n
	}
	C = B
	goto e
l:
	if y == 34 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto w
	}
	z = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = z
	m.StepsLeft = b
	return l1 + 28
w:
	z = 3
	goto x
m:
	m.StepsLeft = b
	return l1 + 56
v:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3796(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, e, w, h, x, i, j, y, k, l, z, A, B, C, D int32
	var E, F, G, c, f, g, H, n, I, o, J, K, L, N, p, O int32
	var q, r, P, s, Q, t, u, R, S int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch w - 8 {
	case 0:
		i = e
		goto b
	default:
	case 2:
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = G & 1
	f = d
c:
	g = l0 + f
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if H == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	o = I - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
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
d:
	L = *(*int32)(unsafe.Add(a, _consts[40]))
	if L != 0 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto h
	}
	if c != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if P != 1 {
		t = r
		goto e
	}
	u = r
j:
	m.StepsLeft = b - 1
	R = Fn2986(m, l0, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b
	return R
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = F & 1
	f = d
	goto c
b:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = k & 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(j)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, y, l, z+k&-2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = C ^ l
	f = E
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if x != 8 {
		goto k
	}
	i = h + 8
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return N
e:
	m.StepsLeft = b
	return t
l:
	if c == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if Q == 1 {
		u = s
		goto j
	}
	t = s
	goto e
h:
	if p == 34 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto n
	}
	q = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = q
	m.StepsLeft = b
	return l1 + 28
n:
	q = 3
	goto o
i:
	m.StepsLeft = b
	return l1 + 56
m:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3810(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[40]))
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
	if x == 50 {
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn4376(m, c)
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
	Fn4353(m, 18)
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
	K = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if K != 1 {
		o = n
		goto o
	}
	m.StepsLeft = b - 1
	L = Fn2986(m, l0, n)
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
func Fn3816(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, g, h, e, t, u, v, w, x, y, z, A, B int32
	var C, D, E, d, F, G, i, H, j, k, I, l, J, n, o, K int32
	var L int32
	var f, N, p float64
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l0 + q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch r - 3 {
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
	F = *(*int32)(unsafe.Add(a, _consts[40]))
	if F != 0 {
		goto n
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto o
	}
	if d == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if I != 1 {
		n = k
		goto c
	}
	o = k
q:
	m.StepsLeft = b - 1
	K = Fn2986(m, l0, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	m.StepsLeft = b
	return K
b:
	d = 1
	goto a
f:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(E != 0)
	goto a
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	c = D + 8
	goto e
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d = base.B2i32(C != 0)
	goto a
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+72))
	if y == 50 {
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn4376(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	d = z
	goto a
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	d = base.B2i32(v != 0)
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 1 < uint32(h) {
		goto b
	}
	e = 0
	if h == e {
		d = e
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if t == 48 {
		d = e
		goto a
	}
	goto b
g:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(f, f) != 0 {
		goto r
	}
	p = f
s:
	if base.F64_ne(p, float64(0)) != 0 {
		goto b
	}
	goto m
r:
	m.StepsLeft = b - 1
	Fn4353(m, 18)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		N = *(*float64)(unsafe.Add(a, uint32(c)))
		p = N
		goto s
	}
d:
	m.StepsLeft = b
	return 0
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return G
c:
	m.StepsLeft = b
	return n
t:
	if d != 0 {
		goto u
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if J == 1 {
		o = l
		goto q
	}
	n = l
	goto c
o:
	if i == 34 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto v
	}
	j = 3
w:
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = j
	m.StepsLeft = b
	return l1 + 28
v:
	j = 2
	goto w
p:
	m.StepsLeft = b
	return l1 + 56
u:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3822(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, e, z, f, q, r, A, B, C, D, g, h, E, s, t int32
	var F, G, H, I, i, j, J, u, K, k, L, N, v, O, l, P int32
	var d, n, Q, o, w, x, p int32
	y = m.G0
	c = y - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if f == 0 {
		goto e
	}
	switch e - 2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + D
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if E&64 == 0 {
		d = h
		n = g
		goto a
	}
	o = g
b:
	w = o
	x = 6
h:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	p = l1 + 28
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if e == 2 {
		goto i
	}
	q = 8514605
j:
	if e == 1 {
		goto k
	}
	r = q
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn4551(m, 0, 8484639, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = C
	goto c
i:
	q = 8403775
	goto j
k:
	r = 8475868
	goto l
d:
	m.StepsLeft = b
	return 0
a:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
	w = n
	x = 262
	goto h
g:
	u = l0 + 16
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L == 8 {
		goto m
	}
	v = u
n:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	l = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if P&64 != 0 {
		o = k
		goto b
	}
	d = l
	n = k
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + I
	j = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if J&64 != 0 {
		o = i
		goto b
	}
	d = j
	n = i
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = 0
	m.StepsLeft = b - 1
	Fn4551(m, t, 8403653, t)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = H
	goto c
m:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	v = N + 16
	goto n
}
func Fn3827(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4337(m, b+56)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4337(m, b+72)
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
	s = Fn3828(m, l0, l1)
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
	Fn4545(m, 8, 8494328, 0)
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
func Fn3879(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn2961(m, q, l, 1, l1, l0)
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
	Fn2962(m, 0, c, d, t)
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
	u = *(*int32)(unsafe.Add(a, _consts[129]))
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
	R = Fn2542(m, Q, g)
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
	Fn2931(m, d, 8392362)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
i:
	i = 11252440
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
	L = Fn4105(m)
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
func Fn3883(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, g, D, k, E, F, G, l, H, n, o, p, q, I, r, c int32
	var d, J, s, K, h, L, N, O, P, Q, i, t, u, R, v, w int32
	var x, S, j, y, T, e, U, z, f, V, W, A, B, X int32
	var Y int64
	C = m.G0
	g = C - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = D & -4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if E != 1 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch F {
	case 0:
		goto i
	case 1:
		goto c
	default:
	}
a:
	p = g + 12
	m.StepsLeft = b - 1
	q = Fn2961(m, p, k, 5, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	if q != 0 {
		r = p
		c = q
		goto e
	}
	f = 11252440
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V))) = f
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = W
	B = 12
j:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = B
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	m.StepsLeft = b
	return X + 28
e:
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if J&28 == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[129]))
	if s == 0 {
		goto k
	}
	h = s
l:
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if h == L {
		goto m
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if N&8 == 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+32))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	m.StepsLeft = b - 1
	Q = Fn2542(m, P, h)
	a = m.M
	b = m.StepsLeft
	i = Q
g:
	if i != 0 {
		goto f
	}
	t = 11252440
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 0 {
		f = t
		goto b
	}
	if u != 8 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v&65280 == 0 {
		e = c
		goto h
	}
	if v&255 == 10 {
		goto p
	}
	j = c
q:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
	e = j
h:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+z))) = Y
	A = z
	B = U
	goto j
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = H + k
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if o == 0 {
		goto a
	}
	r = n + 8
	c = o
	goto e
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = 1
	if uint32(l) < uint32(G&15-l) {
		goto a
	}
	goto c
d:
	m.StepsLeft = b
	return 0
f:
	f = c
	goto b
k:
	m.StepsLeft = b - 1
	K = Fn4105(m)
	a = m.M
	b = m.StepsLeft
	h = K
	goto l
m:
	i = 1
	goto g
n:
	i = 0
	goto g
o:
	m.StepsLeft = b - 1
	Fn2931(m, d, 8392362)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	f = t
	goto b
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = w + 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if S == 0 {
		e = x
		goto h
	}
	j = x
	goto q
}
func Fn3896(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, c, u, g, h, v, k, w, d, l, n, x, y, e, z int32
	var A, o, B, i, C, p, D, q, E, F, f, G, H, r, I, J int32
	var s, K int32
	var L, N, O int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = j + t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + u
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if v < 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 10 {
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = O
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
	e = Fn4588(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	o = e
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if C == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	q = D - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn4336(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	d = k
	l = w
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	o = y
	goto h
b:
	m.StepsLeft = b
	return 0
d:
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	r = H - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r == 0 {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if J == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
	goto a
i:
	m.StepsLeft = b - 1
	Fn4605(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3908(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, T, d, u, U, V, f, W, v, X, Y, Z, w, aa, x int32
	var y, z, j, k, A, ab, ac, B, ad, C, ae, e, D, af, ag, l int32
	var n, ah, E, o, F, g, h, ai, G, aj, ak, H, p, I, q, r int32
	var al, J, am, s, an, ao, ap, aq, ar, K, as, at, au, av, L, N int32
	var aw, O, t, ax, ay, az, aA, P, i, Q, aB, aC, R, aD, aE int32
	_ = af
	S = m.G0
	c = S - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + T
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch u - 7 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto c
	case 3:
		goto m
	default:
	}
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2957(m, l0)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if L == 10 {
		goto n
	}
	O = d
	t = L
o:
	switch t {
	case 0:
		P = 8464064
		goto e
	default:
	case 2:
		goto p
	case 3:
		goto q
	case 8:
		goto r
	}
	m.StepsLeft = b - 1
	aA = Fn2802(m, t)
	a = m.M
	b = m.StepsLeft
	i = aA
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if av != 0 {
		goto s
	}
	Q = 8402768
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn4553(m, 8457059, c)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + aC
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 4
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(R))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 32
	m.StepsLeft = b
	return aE + 28
m:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	d = at + 8
	goto j
l:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = *(*int32)(unsafe.Add(a, uint32(W)+76))
	if v == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	X = m.T0[v].(func(*base.Module, int32, int32) int32)(m, f, c+28)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[40]))
	if Z == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aa = *(*int32)(unsafe.Add(a, _consts[134]))
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(w)+268))
	if y == x {
		goto u
	}
	z = y + 1
	j = x
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = z - 1
	A = 0
	if k == A {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)+284))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+j)))
	if ac != aa {
		z = k
		j = j + 4
		goto v
	}
w:
	B = base.B2i32(k != A)
x:
	if B == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = ad + 40
	ae = *(*int32)(unsafe.Add(a, _consts[60]))
	e = *(*int32)(unsafe.Add(a, uint32(ae)+300))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D == 0 {
		goto y
	}
	l = D
z:
	n = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(n+(ah|l)<<2)))
	if E == -1 {
		goto g
	}
	o = E + n
	F = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if F == e {
		q = o
		goto h
	}
	g = o
	h = F
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ai != l) != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G != aj {
		goto i
	}
	m.StepsLeft = b - 1
	ak = Fn6131(m, h+16, e+16, G)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		q = g
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H == -1 {
		goto g
	}
	p = H + n
	I = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if I != e {
		g = p
		h = I
		goto A
	}
	q = p
h:
	r = q
B:
	if r != 0 {
		goto C
	}
	J = 0
D:
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = 0
	m.StepsLeft = b - 1
	Fn4111(m, J, f, am, c+8, s, s, s)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ao == 4 {
		goto E
	}
	m.StepsLeft = b - 1
	aq = Fn4350(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = aq
F:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	m.StepsLeft = b - 1
	Fn4337(m, c+8)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
u:
	B = 0
	goto x
y:
	m.StepsLeft = b - 1
	af = Fn4509(m, e)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = ag
	goto z
g:
	r = 0
	goto B
C:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	J = al
	goto D
E:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = ap
	goto F
n:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	O = N + 8
	t = aw
	goto o
e:
	i = P
	goto d
q:
	P = 8477836
	goto e
p:
	i = 8481809
	goto d
r:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	i = az + 16
	goto d
s:
	Q = 8475133
	goto t
}
func Fn3924(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, g, x, c, y, h, i, z, j, A, k, B, C, D, d, E int32
	var e, F, l, G, n, H, I, J, f, K, o, L, p, N, O, P int32
	var Q, q, R, r, s, S, t, T, u, v, U, V int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 7 {
	case 0:
		k = c
		goto b
	default:
		j = c
	case 3:
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn3920(m, j, g, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
h:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if F == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	n = G - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4336(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if K == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4336(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, _consts[40]))
	if P != 0 {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q != 18 {
		goto j
	}
	if d != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if S != 1 {
		u = s
		goto e
	}
	v = s
l:
	m.StepsLeft = b - 1
	U = Fn2986(m, l0, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return U
b:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	C = Fn3919(m, B, g, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto h
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if z == 7 {
		k = i
		goto b
	}
	j = i
	goto g
a:
	m.StepsLeft = b
	return 0
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Q
e:
	m.StepsLeft = b
	return u
m:
	if d == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if T == 1 {
		v = t
		goto l
	}
	u = t
	goto e
j:
	if q == 34 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = r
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
func Fn4106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, s, d, t, c, u, v, w, g, x, y, i, z, j, A, B int32
	var h, C, k, l, n, D, E, F, o, G, H, I, J, p, K, L int32
	var q, N, r, O, P, Q, e int32
	var R int64
	f = 0
	s = m.G0
	d = s - 32
	m.G0 = d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t != 11 {
		e = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if u == 65 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = F & 64
	if o == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	H = Fn321(m, d+16, c+8, l1, d+15, l2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if o != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4336(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	if H != 0 {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if L == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	r = N - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4336(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	e = f
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return e
d:
	e = -1
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	m.StepsLeft = b - 1
	g = Fn179(m, v, l1, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if g == 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if y == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4336(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if k&65280 == 0 {
		e = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if l&15 != 8 {
		goto j
	}
	n = 0
k:
	if n == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4341(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		e = f
		goto a
	}
b:
	m.StepsLeft = b
	return 0
j:
	n = l & 128
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	e = f
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	goto i
}
func Fn4199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, _consts[135]))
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
	D = Fn6132(m, C, 92, V)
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
	F = *(*int32)(unsafe.Add(a, _consts[121]))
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
	ar = Fn6131(m, o+16, l1+16, J)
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
	N = *(*int32)(unsafe.Add(a, _consts[136]))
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
	at = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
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
	aw = Fn4267(m, au, p+12)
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
	Fn4341(m, l0)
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
	ab = *(*int32)(unsafe.Add(a, _consts[137]))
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
	af = *(*int32)(unsafe.Add(a, _consts[138]))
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
	am = Fn4509(m, l1)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = an
	goto r
f:
	x = 0
	goto t
u:
	as = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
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
func Fn4265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	W = Fn4427(m, l4, l0)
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
	k = Fn4609(m, j&-8+24)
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
	aQ = Fn4210(m, l0)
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
	ah = *(*int32)(unsafe.Add(a, _consts[139]))
	if ah == 0 {
		goto c
	}
	L = K - d
	m.StepsLeft = b - 1
	N = Fn4425(m, ah, d, L)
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
	aN = Fn4257(m, N+16, aL, d+L+1, aM+(L^-1))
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
	aw = Fn6131(m, o+16, l0+16, T)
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
	ar = Fn4509(m, l0)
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
func Fn4269(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, B, C, e, D, E, F, g, h, G, v, i, j, k int32
	var w, x, y, l, z, n, H, I, J, o, p, K, L, N, q, r int32
	var s, O, P, Q, R, S, T, A, t, u, U, V int32
	_, _ = H, R
	c = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto a
	}
	d = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if d == 256 {
		goto f
	}
	if d&128 != 0 {
		goto g
	}
	switch d - 69 {
	case 0:
		goto h
	default:
	case 3:
		goto i
	}
	if d&64 != 0 {
		goto a
	}
	A = 8
	t = int32(uint32(d) >> (uint(A) % 32))
	u = c + A
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(u)))
	m.StepsLeft = a - 1
	Fn4269(m, l0, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	t = t - 1
	u = u + 4
	goto j
a:
	m.StepsLeft = a
	return
f:
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	B = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if B != 64 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	if C != 6 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	D = Fn4175(m, e)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, _consts[60]))
	g = *(*int32)(unsafe.Add(b, uint32(F)+84))
	if e == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(e)+12))
	G = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h == G {
		goto k
	}
l:
	m.StepsLeft = a - 1
	H = Fn4463(m, l0, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
d:
	J = 1
	*(*uint8)(unsafe.Add(b, uint32(l0)+44)) = uint8(J)
	c = f
	goto c
b:
	m.StepsLeft = a
	return
k:
	v = 16
	i = 0
	if h == i {
		n = i
		goto e
	}
	j = e + v
	k = g + v
	w = h
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if x == y {
		goto n
	}
	n = x - y
e:
	if n == 0 {
		goto a
	}
	goto l
n:
	l = 1
	z = w - l
	if z != 0 {
		j = j + l
		k = k + l
		w = z
		goto m
	}
	n = i
	goto e
g:
	o = 0
	p = c + 12
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if uint32(K) <= uint32(o) {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	Fn4269(m, l0, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	o = o + 1
	p = p + 4
	goto o
i:
	T = *(*int32)(unsafe.Add(b, uint32(c)+32))
	c = T
	goto c
h:
	q = *(*int32)(unsafe.Add(b, uint32(c)+28))
	if q == 0 {
		goto a
	}
	r = 0
	s = q + 12
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	O = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(O) <= uint32(r) {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(s)))
	Q = *(*int32)(unsafe.Add(b, uint32(P)+8))
	m.StepsLeft = a - 1
	R = Fn4463(m, l0, Q)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	r = r + 1
	s = s + 4
	goto p
}
func Fn4271(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, f, aa, i, ab, C, D, E, ac, F, G, h, ad, e, d int32
	var ae, H, af, I, J, K, j, k, l, n, ag, ah, L, N, o, ai int32
	var p, O, P, q, r, s, t, aj, ak, Q, R, u, al, S, T, U int32
	var v, w, x, y, am, an, V, W, z, X, ao, ap, aq, Y, ar, A int32
	var B, as int32
	var g int64
	Z = m.G0
	c = Z - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, _consts[140]))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aa != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8452713, 0)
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
	ab = *(*int32)(unsafe.Add(a, uint32(f)+28))
	g = *(*int64)(unsafe.Add(a, uint32(ab-12)))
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
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	if ad&1 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, _consts[60]))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+252))
	af = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if d == af {
		goto l
	}
	p = d
m:
	if p == 8 {
		goto n
	}
	S = p
o:
	if S != 9 {
		goto d
	}
	T = e + 16
	U = 8438746
	if T == U {
		goto p
	}
	v = T
	w = U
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[105]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[105]))))
	if V == W {
		v = v + y
		w = w + y
		x = x - y
		goto q
	}
	z = V - W
e:
	if z == 0 {
		goto c
	}
d:
	X = h + 8
	if uint32(X) < uint32(G) {
		h = X
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	m.StepsLeft = b - 1
	ao = Fn4167(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 16
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8458173, c)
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
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	F = E
	G = E + ac<<3
	goto j
c:
	Y = *(*int32)(unsafe.Add(a, _consts[140]))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	A = Y
	B = ar
	goto b
l:
	I = 16
	J = e + I
	K = H + I
	if J == K {
		goto s
	}
	j = J
	k = K
	l = d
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[105]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[105]))))
	if L == N {
		j = j + n
		k = k + n
		l = l - n
		goto t
	}
	o = L - N
f:
	if o == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = ai
	goto m
s:
	o = 0
	goto f
u:
	o = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto f
n:
	O = e + 16
	P = 8438359
	if O == P {
		goto v
	}
	q = O
	r = P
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
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[105]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[105]))))
	if Q == R {
		q = q + t
		r = r + t
		s = s - t
		goto w
	}
	u = Q - R
g:
	if u == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = al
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
func Fn4282(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, i, u, v, w, x, y, z, j, A, k, B, C int32
	var D, E, F, d, G, H, e, I, J, K, l, L, n, N, o, p int32
	var f, O, P, g, h, Q, R, q, S int32
	var T, U, V, W, X, Y, Z, aa, ab int64
	_, _, _ = v, x, G
	r = m.G0
	c = r - 48
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, _consts[141]))
	if s == 1 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, _consts[142]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I&4 != 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = n + (N|l1)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == -1 {
		goto c
	}
	f = p + n
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l1 == O {
		goto k
	}
e:
	o = f + 12
	goto j
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
h:
	*(*int32)(unsafe.Add(a, _consts[141])) = 0
	m.StepsLeft = b - 1
	Fn4219(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 1
	*(*int32)(unsafe.Add(a, _consts[141])) = i
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch u - i {
	case 0:
		goto l
	case 1:
		goto m
	default:
	case 3:
		goto n
	}
f:
	T = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
g:
	k = *(*int32)(unsafe.Add(a, _consts[142]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if B&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	E = Fn4587(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
p:
	W = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	m.StepsLeft = b - 1
	G = Fn4467(m, k, l1, c+32)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if z == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A + 1
	goto f
m:
	m.StepsLeft = b - 1
	x = Fn4235(m, c+8, 167, l0, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto g
n:
	m.StepsLeft = b - 1
	v = Fn4182(m, c+8, 167, l0, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
o:
	m.StepsLeft = b - 1
	C = Fn4614(m, 24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = C
	goto p
q:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	Z = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q != 1 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if R == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = S + 1
	goto b
d:
	goto q
c:
	g = 0
	goto d
i:
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(J) <= uint32(l1) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = K + l1<<4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if L != 0 {
		g = l
		goto d
	}
	goto c
k:
	P = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if P == 0 {
		g = f
		goto d
	}
	goto e
	goto e
}
func Fn4290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, d, R, S, T, U, c, j, q, r, V, s, W, X, Y, h int32
	var o, t, Z, u, aa, ab, ac, k, v, w, ad, x, ae, e, af, y int32
	var ag, ah, z, ai, aj, A, B, ak, al, C, am, an, ao, ap, aq, D int32
	var ar, as, E, f, l, F, G, at, H, au, av, aw, i, p, I, ax int32
	var J, ay, az, aA, n, K, L, aB, N, aC, g, aD, O, aE, aF, P int32
	var aG, aH, aI int32
	Q = m.G0
	d = Q - 32
	m.G0 = d
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if R != 64 {
		goto g
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if ap == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, _consts[60]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+256))
	at = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if l == at {
		goto i
	}
	i = l
	p = F
j:
	I = *(*int32)(unsafe.Add(a, uint32(p)+260))
	ax = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ax == i {
		goto k
	}
	n = i
	K = p
l:
	L = *(*int32)(unsafe.Add(a, uint32(K)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if n != aB {
		goto e
	}
	N = 16
	m.StepsLeft = b - 1
	aC = Fn4385(m, f+N, n, L+N, n)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto e
	}
	g = 3
c:
	if g == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4278(m, g)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2 | g
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	Fn4547(m, 64, 8487140, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.StepsLeft = b - 1
	Fn4219(m, d+8, l1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T == 1 {
		goto o
	}
	m.StepsLeft = b - 1
	an = Fn4182(m, l0, 109, 0, d+8)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao == 0 {
		*(*int32)(unsafe.Add(a, uint32(an)+4)) = l2
		goto b
	}
a:
	m.StepsLeft = b
	return
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if U != 6 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, _consts[60]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+256))
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if j == V {
		goto p
	}
	h = j
	o = q
q:
	t = *(*int32)(unsafe.Add(a, uint32(o)+260))
	Z = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Z == h {
		goto r
	}
	k = h
	v = o
s:
	w = *(*int32)(unsafe.Add(a, uint32(v)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if k != ad {
		goto f
	}
	x = 16
	m.StepsLeft = b - 1
	ae = Fn4385(m, c+x, k, w+x, k)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto f
	}
	e = 3
d:
	if e == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn4278(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aj)
	A = l2 | e
	B = 8
u:
	*(*int32)(unsafe.Add(a, uint32(B+l0))) = A
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ak&64 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	C = al - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
p:
	s = 16
	m.StepsLeft = b - 1
	W = Fn4385(m, c+s, j, r+s, j)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		X = *(*int32)(unsafe.Add(a, _consts[60]))
		Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
		h = Y
		o = X
		goto q
	}
	e = 1
	goto d
r:
	u = 16
	m.StepsLeft = b - 1
	aa = Fn4385(m, c+u, h, t+u, h)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		ab = *(*int32)(unsafe.Add(a, _consts[60]))
		ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
		k = ac
		v = ab
		goto s
	}
	e = 2
	goto d
f:
	e = 0
	goto d
t:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
	m.StepsLeft = b - 1
	y = Fn4264(m, c, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if ah&64 != 0 {
		goto v
	}
	z = 262
w:
	A = z
	B = 16
	goto u
v:
	z = 6
	goto w
h:
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aq)
	m.StepsLeft = b - 1
	D = Fn4200(m, l1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	as = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if as&64 != 0 {
		goto x
	}
	E = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	goto b
x:
	E = 6
	goto y
i:
	H = 16
	m.StepsLeft = b - 1
	au = Fn4385(m, f+H, l, G+H, l)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		av = *(*int32)(unsafe.Add(a, _consts[60]))
		aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
		i = aw
		p = av
		goto j
	}
	g = 1
	goto c
k:
	J = 16
	m.StepsLeft = b - 1
	ay = Fn4385(m, f+J, i, I+J, i)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		az = *(*int32)(unsafe.Add(a, _consts[60]))
		aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
		n = aA
		K = az
		goto l
	}
	g = 2
	goto c
e:
	g = 0
	goto c
m:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aD)
	m.StepsLeft = b - 1
	O = Fn4200(m, l1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	aF = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aF&64 != 0 {
		goto z
	}
	P = 262
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	goto b
z:
	P = 6
	goto A
}
func Fn4335(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, j, t, f, h, u, k, l, n, c, v, w, x, y, z int32
	var A, B, C, o, D, p, E, q, r, i, F, d, G, H, I, J int32
	var K, L int32
	var g int64
	e = *(*int32)(unsafe.Add(a, _consts[143]))
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(s)
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	t = *(*int32)(unsafe.Add(a, _consts[146]))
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
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(i)
	F = m.G0
	d = F - 32
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(e)+184))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = i
	H = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = i
	J = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = J
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	m.StepsLeft = b - 1
	Fn2675(m, d)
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
	Fn4321(m, q)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, _consts[148]))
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
	*(*int32)(unsafe.Add(a, _consts[145])) = f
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
	C = *(*int32)(unsafe.Add(a, _consts[143]))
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
func Fn4445(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, p, q, A, c, h, i, B, j, C, e, r, D, E, s, t int32
	var f, F, k, u, v, G, H, g, l, n, d, I, o, w, x, y int32
	z = *(*int32)(unsafe.Add(a, _consts[149]))
	p = *(*int32)(unsafe.Add(a, _consts[150]))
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
	E = *(*int32)(unsafe.Add(a, _consts[149]))
	s = E*12 + 96
	t = *(*int32)(unsafe.Add(a, _consts[150]))
	if t == 11253200 {
		goto g
	}
	m.StepsLeft = b - 1
	v = Fn4611(m, t, s)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = v
	H = *(*int32)(unsafe.Add(a, _consts[149]))
	g = H
	l = v
b:
	*(*int32)(unsafe.Add(a, _consts[149])) = g + 8
	n = 12
	d = l + g*n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	base.MemoryFill(m, d+n, int32(0), int32(84))
	I = *(*int32)(unsafe.Add(a, _consts[150]))
	o = base.I32_div_s(d-I, n)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	w = o
	x = o + 1
h:
	*(*int32)(unsafe.Add(a, _consts[151])) = x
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
	C = *(*int32)(unsafe.Add(a, _consts[150]))
	e = base.I32_div_s(0-(C+i), int32(12))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	r = e + 1
	D = *(*int32)(unsafe.Add(a, _consts[151]))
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
	f = Fn4609(m, s)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[150])) = f
	k = *(*int32)(unsafe.Add(a, _consts[149]))
	u = k * 12
	if u == 0 {
		g = k
		l = f
		goto b
	}
	base.MemoryCopy(m, f, int32(11253200), u)
	g = k
	l = f
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn4457(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, r, J, g, s, K, t, h, u, d, e, L, i, N int32
	var j, k, l, v, w, x, n, y, o, z, p, A, O, P, Q, R int32
	var S, T, U, B, q, V, C, D, c, E, W, F, X, f int32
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
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(g+(s|K)<<2)))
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
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(L != s) != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != N {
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
	I = Fn4510(m, l1+16, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto h
c:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if S&64 == 0 {
		goto m
	}
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + q
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = V + q
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = B * 24
	c = C + D
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = C + (E|W)<<2
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(F))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	f = c
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(P) < uint32(Q) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4456(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto f
	}
	goto c
o:
	m.StepsLeft = b - 1
	Fn4436(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	goto a
i:
	if r&8 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4435(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U & -17
	goto n
}
func Fn4577(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, d, k, c, u, l, e, n, v, f, w, o, g, x, p int32
	var q, r, h, y, s, z, t, A, B, C, D, E int32
	i = 0
	if l1&2097151 == i {
		goto d
	}
a:
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn4568(m, l0, l1, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = C - e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D - e
	m.StepsLeft = b
	return
d:
	j = l0 + 156
	d = i
	k = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 != u {
		d = c
		k = c + 8
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = l
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = c & 2097151
	if n == 0 {
		goto h
	}
	f = c & -2097152
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w != l0 {
		goto a
	}
	o = int32(uint32(n) >> 12)
	g = *(*int32)(unsafe.Add(a, uint32(f|o<<2)+416))
	if g < 0 {
		goto i
	}
	if c&4095 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = g & 1023
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z - t<<12
	m.StepsLeft = b - 1
	Fn4578(m, l0, f, o, t)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	goto g
h:
	m.StepsLeft = b - 1
	Fn4577(m, l0, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = g << 2 & 124
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x - q
	r = l0 + p
	h = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = 16711935
	*(*int32)(unsafe.Add(a, uint32(c+q-4))) = y ^ (base.I32_rotr(h, int32(24))&s | base.I32_rotr(h&s, int32(8)))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = c
	goto c
}
func Fn4581(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, z, n, o, d, e, h, p, i, q, r, A, j, s, t, u int32
	var f, k, B, C, v, w, D, E, F, G, H, I, l, g, x, J int32
	var K, L, y, N, O int32
	c = *(*int32)(unsafe.Add(a, _consts[153]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	n = z << 1
	if uint32(l0) <= uint32(n^-1) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4566(m, 8454345)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.StepsLeft = b - 1
	Fn4566(m, 8501855)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = 8
	d = l0 + n
	if uint32(d) <= uint32(o) {
		goto f
	}
	e = d
g:
	if uint32(d) <= 3072 {
		goto h
	}
	if uint32(d) <= 2093056 {
		goto i
	}
	m.StepsLeft = b - 1
	F = Fn4576(m, c, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
b:
	x = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+220)))
	if base.B2i32(d == x)|base.B2i32(J != 1) == x {
		goto j
	}
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	y = g + L
l:
	m.StepsLeft = b
	return y
f:
	e = o
	goto g
c:
	if l == 0 {
		y = 0
		goto l
	}
	g = l
	goto b
m:
	m.StepsLeft = b - 1
	H = Fn4574(m, c, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = H
	goto c
h:
	h = e - 1
	if uint32(d) <= 64 {
		goto n
	}
	p = base.I32_clz(h)
	i = int32(uint32(h)>>(uint(29-p)%32)) - p<<2 + 104
o:
	q = i << 2
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = r + A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) < uint32(s) {
		goto p
	}
	t = j
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	u = c + q + 20
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	if f == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	g = f
	goto b
n:
	i = int32(uint32(h) >> 3)
	goto o
p:
	t = s
	goto q
r:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(f+r-4)))
	v = B ^ C
	w = 16711935
	if k != base.I32_rotr(v&w, int32(8))|base.I32_rotr(v, int32(24))&w {
		goto e
	}
	goto s
i:
	m.StepsLeft = b - 1
	D = Fn4575(m, c, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		l = D
		goto c
	}
a:
	m.StepsLeft = b
	return 0
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+221)))
	base.MemoryFill(m, g, K, d)
	goto k
}
func Fn4657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[154]))))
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
	D = int32(*(*uint8)(unsafe.Add(b, uint32(q&63)+uint32(_consts[155]))))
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
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[154]))))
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
	r = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[154]))))
	a = a + r
	goto a
k:
	n = l
	goto l
g:
	p = o
	goto h
}
func Fn4680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[154]))))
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
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[154]))))
	m.StepsLeft = b - 1
	u = Fn4688(m, D+ca, 0)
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
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[154]))))
	m.StepsLeft = b - 1
	s = Fn4688(m, C+bR, 0)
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
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[154]))))
	m.StepsLeft = b - 1
	q = Fn4688(m, B+bv, 0)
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
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[154]))))
	m.StepsLeft = b - 1
	o = Fn4688(m, A+bc, 0)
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
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[154]))))
	m.StepsLeft = b - 1
	l = Fn4688(m, z+aR, 0)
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[154]))))
	c = c + aP
	goto m
s:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[154]))))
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
	a1 = Fn4680(m, l, l1, l2, l3+1, l4)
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
	a0 = Fn4680(m, l, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto l
	}
	d = k
	goto f
ak:
	m.StepsLeft = b - 1
	aW = Fn4680(m, l, l1, l2, l3, 1)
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
	aV = Fn4680(m, l, R|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto l
	}
	d = k
	goto f
am:
	m.StepsLeft = b - 1
	aS = Fn4680(m, l, l1, l2, l3, l4)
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
	bm = Fn4680(m, o, v, l2, l3+1, l4)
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
	bl = Fn4680(m, o, v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto k
	}
	e = n
	goto e
ac:
	m.StepsLeft = b - 1
	bh = Fn4680(m, o, v, l2, l3, 1)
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
	bg = Fn4680(m, o, ab|v, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bg != 0 {
		goto k
	}
	e = n
	goto e
ae:
	m.StepsLeft = b - 1
	bd = Fn4680(m, o, v, l2, l3, l4)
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
	bF = Fn4680(m, q, l1, l2, l3+w, w)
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
	bE = Fn4680(m, q, l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bE != 0 {
		goto j
	}
	f = p
	goto d
S:
	m.StepsLeft = b - 1
	bA = Fn4680(m, q, l1, l2, l3, 1)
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
	bz = Fn4680(m, q, ai|l1, l2, l3, w)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		goto j
	}
	f = p
	goto d
U:
	m.StepsLeft = b - 1
	bw = Fn4680(m, q, l1, l2, l3, w)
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
	b1 = Fn4680(m, s, l1, l2, l3+1, l4)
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
	b0 = Fn4680(m, s, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if b0 != 0 {
		goto i
	}
	g = r
	goto c
K:
	m.StepsLeft = b - 1
	bW = Fn4680(m, s, l1, l2, l3, 1)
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
	bV = Fn4680(m, s, ap|l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	if bV != 0 {
		goto i
	}
	g = r
	goto c
M:
	m.StepsLeft = b - 1
	bS = Fn4680(m, s, l1, l2, l3, l4)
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
	ck = Fn4680(m, u, l1, l2, l3+2, l4)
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
	cj = Fn4680(m, u, l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto h
	}
	h = t
	goto b
C:
	m.StepsLeft = b - 1
	cf = Fn4680(m, u, l1, l2, x, 1)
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
	ce = Fn4680(m, u, aw|l1, l2, x, l4)
	a = m.M
	b = m.StepsLeft
	if ce != 0 {
		goto h
	}
	h = t
	goto b
E:
	m.StepsLeft = b - 1
	cb = Fn4680(m, u, l1, l2, x, l4)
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
func Fn4736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, c, l, e, f, n, o, p, q, r, s, t, u, g int32
	var v, w, x, y, z, A, h, B, C, D, E, i, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n, p, r, t, v, x, z, B, D, F, H, J, L, O, Q, T
	_, _ = V, X
	m.StepsLeft = a - 1
	Fn119(m, 10315152, l1, l0)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 11
	m.StepsLeft = a - 1
	k = Fn4702(m, d, 0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	c = Fn6155(m, k+1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	l = Fn4702(m, d, c)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6156(m, c)
	b = m.M
	a = m.StepsLeft
	e = 0
c:
	*(*int32)(unsafe.Add(b, _consts[156])) = e
	f = 1
	m.StepsLeft = a - 1
	n = Fn168(m, 8525417, 18, f, f, l1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn168(m, 8525402, 14, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn168(m, 8531320, 19, 256, 1, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn168(m, 8527914, 22, 512, 1, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 1
	m.StepsLeft = a - 1
	v = Fn168(m, 8519298, 19, g, g, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn168(m, 8531340, 24, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn168(m, 8531294, 25, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 1
	m.StepsLeft = a - 1
	B = Fn168(m, 8520621, 16, h, h, l1)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	D = Fn168(m, 8524249, 13, 0, 1, l1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = 1
	m.StepsLeft = a - 1
	F = Fn168(m, 8524312, 19, i, i, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn168(m, 8524156, 26, 2, 1, l1)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn168(m, 8524129, 26, 3, 1, l1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	L = Fn168(m, 8524381, 19, 4, 1, l1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn168(m, 8524209, 26, 5, 1, l1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Q = Fn168(m, 8524183, 25, 6, 1, l1)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, _consts[156]))
	m.StepsLeft = a - 1
	T = Fn170(m, 8527180, 12, S, 1, l1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn168(m, 8524431, 18, 10, 1, l1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn168(m, 8524412, 18, 44, 1, l1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn169(m, 8520604, 16, 0, l1)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
b:
	e = c
	goto c
}
func Fn4825(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4826(m, l0)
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
	Fn4826(m, l0)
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
func Fn4951(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, C, c, e, D, f, E, F, l, G, H, g, I, n, o, J int32
	var K, p, q, L, N, r, s, t, O, P, u, v, Q, R, h, S int32
	var T, U, w, x, i, j, k, y, z, A, B, V int32
	d = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-5) <= 4294967292 {
		goto g
	}
	f = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto h
	}
	l = 1
	m.StepsLeft = b - 1
	G = Fn2829(m, f, c+8, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		w = f
		x = l
		goto c
	}
i:
	g = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 6 {
		goto j
	}
	n = 2
	o = c + 12
	m.StepsLeft = b - 1
	J = Fn2829(m, g, o, n)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		w = g
		x = n
		goto c
	}
	p = o
k:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if e == 2 {
		h = 0
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch N - 2 {
	case 0:
		goto l
	case 1:
		r = 1
		goto d
	default:
	}
	s = 3
	t = l0 + 80
	m.StepsLeft = b - 1
	O = Fn2819(m, t, c+7, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto e
	}
	i = t
	j = s
	k = 2
f:
	y = k
	z = i
	A = j
	B = 9
m:
	m.StepsLeft = b - 1
	Fn2807(m, B, A, 0, y, z)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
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
	D = m.ExcPending
	if D == 0 {
		y = 0
		z = d
		A = d
		B = 1
		goto m
	}
a:
	m.StepsLeft = b
	return
c:
	i = w
	j = x
	k = 4
	goto f
h:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	goto i
j:
	p = g
	goto k
b:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	m.StepsLeft = b - 1
	Fn4952(m, l1, S, q+16, L, T, 0, h)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto n
e:
	u = 4
	if e != u {
		h = 0
		goto b
	}
	v = l0 + 96
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Q != 7 {
		i = v
		j = u
		k = 6
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	h = R
	goto b
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(r)
	goto e
l:
	r = 0
	goto d
}
func Fn5000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, g, D, p, j, k, E, h, q, f, F, l, n, r, s, c int32
	var i, G, H, t, d, I, J, K, L, N, O, P, Q, R, u, S int32
	var T, v, U, w, V, W, X, x, y, Y, z, Z, aa, ab, ac, ad int32
	var ae, A, af, o, ag, ah, B, ai, e int32
	_, _, _ = J, L, ac
	C = m.G0
	g = C - 16
	m.G0 = g
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D == 7 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if O == 0 {
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if P != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 9
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if Q&64 != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = R - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	if u != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4610(m, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if T == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	w = U - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn4336(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if X == 0 {
		goto j
	}
	x = -1
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Y - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		e = x
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4336(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = x
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
d:
	o = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if ag&64 != 0 {
		e = o
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = ah - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	if B != 0 {
		e = o
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = o
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(l2)+16)))
	if 57 < j {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if j <= 47 {
		goto k
	}
l:
	h = l2 + 16
	q = g + 12
	f = 0
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = base.B2i32(F == 45)
	n = int32(*(*int8)(unsafe.Add(a, uint32(h+l))))
	if base.B2i32(n == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		d = f
		goto b
	}
	r = k - l
	s = 10
	if base.B2i32(s < r)|base.B2i32(r == s)&base.B2i32(51 <= n) != 0 {
		d = f
		goto b
	}
	c = n - 48
	i = l + 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	if k == i {
		goto n
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	t = (H - 48) & 255
	if 9 < uint32(t) {
		d = f
		goto b
	}
	c = c*10 + t
	i = i + 1
	goto m
e:
	m.StepsLeft = b - 1
	L = Fn4453(m, p, l2, l3)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
k:
	if j != 45 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if uint32((E-58)&255) < 246 {
		goto e
	}
	goto l
o:
	if d == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	J = Fn4467(m, p, I, l3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
b:
	goto o
n:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if G == 45 {
		goto p
	}
	if c < 0 {
		d = f
		goto b
	}
q:
	d = 1
	goto b
p:
	if c-1 < 0 {
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - c
	goto q
a:
	m.StepsLeft = b
	return 0
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ac = Fn2558(m, ab, l2, l3, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if ae == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = af - 1
	goto d
j:
	e = -1
	goto c
}
func Fn5075(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, f, T, U, V, g, t, W, X, u, Y, v, Z, e, c, w int32
	var x, aa, y, z, A, h, i, j, k, ab, ac, B, C, l, ad, ae int32
	var d, D, E, af, F, G, H, n, o, p, q, ag, ah, I, J, r int32
	var K, ai, aj, ak, al, am, L, an, N, ao, ap, aq, O, ar, P, as int32
	var at, Q, au, R, av, aw, s, ax int32
	_, _, _, _ = ak, ao, as, av
	S = m.G0
	f = S - 16
	m.G0 = f
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(V-16)))
	if g == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+11)))
	if Z&1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = *(*int32)(unsafe.Add(a, _consts[60]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+256))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if c == aa {
		goto h
	}
	d = c
	D = w
i:
	E = *(*int32)(unsafe.Add(a, uint32(D)+260))
	af = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if af == d {
		goto j
	}
k:
	m.StepsLeft = b - 1
	K = Fn4116(m, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if K != 0 {
		s = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 16
	aj = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	ak = Fn2795(m, aj, 0, 8399538, f)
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
g:
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	if t != 0 {
		goto l
	}
m:
	u = 0
	m.StepsLeft = b - 1
	Fn4551(m, u, 8408976, u)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
l:
	W = *(*int32)(unsafe.Add(a, uint32(t)+16))
	X = *(*int32)(unsafe.Add(a, _consts[157]))
	if W == X {
		goto a
	}
	goto m
c:
	m.StepsLeft = b - 1
	Fn5018(m, s, l1)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto a
n:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if O == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if Q != 0 {
		s = Q
		goto c
	}
	au = *(*int32)(unsafe.Add(a, _consts[157]))
	R = 0
	m.StepsLeft = b - 1
	av = Fn2795(m, au, R, 8403712, R)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto a
p:
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if L != 0 {
		s = L
		goto c
	}
	an = *(*int32)(unsafe.Add(a, _consts[157]))
	N = 0
	m.StepsLeft = b - 1
	ao = Fn2795(m, an, N, 8444407, N)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
h:
	y = 16
	z = e + y
	A = x + y
	if z == A {
		goto q
	}
	h = z
	i = A
	j = c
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[105]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[105]))))
	if B == C {
		h = h + k
		i = i + k
		j = j - k
		goto r
	}
	l = B - C
d:
	if l == 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, _consts[60]))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = ae
	D = ad
	goto i
q:
	l = 0
	goto d
s:
	l = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto d
j:
	F = 16
	G = e + F
	H = E + F
	if G == H {
		goto t
	}
	n = G
	o = H
	p = d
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
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[105]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[105]))))
	if I == J {
		n = n + q
		o = o + q
		p = p - q
		goto u
	}
	r = I - J
e:
	if r == 0 {
		goto n
	}
	goto k
t:
	r = 0
	goto e
v:
	r = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto e
o:
	ar = *(*int32)(unsafe.Add(a, _consts[157]))
	P = 0
	m.StepsLeft = b - 1
	as = Fn2795(m, ar, P, 8444340, P)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5155(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, d, i, u, v, j, w, x, y, z, A int32
	var B, f, C, D, E, k, F, G, H, I, J, l, K, L, N, e int32
	var n, O, P, Q, R, S, g, h, T, o, U int32
	_, _ = z, H
	p = m.G0
	c = p - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 40
	m.StepsLeft = b - 1
	r = Fn2837(m, q, 8389025, c+16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(t-16)))
	if d == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn2842(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	z = 11252764
	A = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = d
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	f = Fn2580(m, d, B, 1, c+44)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = A
	if f == 0 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if J == 10 {
		goto f
	}
	e = f
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	O = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if O&33554431 != 0 {
		goto h
	}
c:
	m.StepsLeft = b - 1
	Fn4337(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if o&65280 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[40]))
	if i != 0 {
		goto i
	}
j:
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
i:
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = *(*int32)(unsafe.Add(a, _consts[157]))
	if u == v {
		goto b
	}
	goto j
e:
	m.StepsLeft = b - 1
	Fn2774(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = 16
	*(*int32)(unsafe.Add(a, uint32(c))) = E + k
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + k
	G = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	H = Fn2795(m, G, 0, 8433788, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	L = Fn2965(m, l, K, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	e = l + 8
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Q = Fn2932(m, n, P, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5171(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, d, K, L, N, h, e, r, O, P, s, Q, R, c, S, t int32
	var T, u, U, V, i, W, v, X, Y, Z, w, aa, ab, j, x, ac int32
	var ad, ae, y, af, ag, ah, z, A, ai, aj, k, l, ak, B, n, C int32
	var f, g, al, D, am, an, E, o, F, p, q, ao, ap, aq, ar, G int32
	var as, at, au, H, av, I, aw int32
	var ax, ay int64
	_, _ = ai, at
	J = m.G0
	d = J - 48
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 28
	m.StepsLeft = b - 1
	L = Fn2837(m, K, 8523688, d+16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if e == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	c = Fn4417(m, R, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = h - 24
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if T != 0 {
		goto k
	}
l:
	w = 0
	aa = *(*int32)(unsafe.Add(a, _consts[158]))
	if e != aa {
		j = w
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab != 8 {
		j = w
		goto e
	}
	ay = *(*int64)(unsafe.Add(a, uint32(c)+16))
	j = base.B2i32(ay == 7308057374787985247)
e:
	if j == 0 {
		goto c
	}
	x = d + 32
	m.StepsLeft = b - 1
	ac = Fn2846(m, x, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	y = Fn2465(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5061(m, e, y, 0, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, x)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H&64 != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	I = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto b
	}
	if H&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	r = *(*int32)(unsafe.Add(a, _consts[40]))
	if r != 0 {
		goto n
	}
o:
	s = 0
	m.StepsLeft = b - 1
	Fn4551(m, s, 8408976, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
n:
	O = *(*int32)(unsafe.Add(a, uint32(r)+16))
	P = *(*int32)(unsafe.Add(a, _consts[157]))
	if O == P {
		goto b
	}
	goto o
c:
	z = e + 40
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A == 0 {
		goto p
	}
	k = A
q:
	l = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l+(ak|k)<<2)))
	if B == -1 {
		goto f
	}
	n = B + l
	C = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if C == c {
		p = n
		goto g
	}
	f = n
	g = C
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(al != k) != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D != am {
		goto h
	}
	m.StepsLeft = b - 1
	an = Fn6131(m, g+16, c+16, D)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		p = f
		goto g
	}
h:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E == -1 {
		goto f
	}
	o = E + l
	F = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if F != c {
		f = o
		g = F
		goto r
	}
	p = o
g:
	q = p
s:
	if q != 0 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+28))
	G = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ar + G
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + G
	as = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	at = Fn2795(m, as, 0, 8399420, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
k:
	u = 0
	U = *(*int32)(unsafe.Add(a, _consts[158]))
	if e != U {
		i = u
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V != 8 {
		i = u
		goto i
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	i = base.B2i32(ax == 7308057374787985247)
i:
	if i == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(h-32)))
	m.StepsLeft = b - 1
	v = Fn2465(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if v != 0 {
		goto u
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Z != 0 {
		goto c
	}
	goto l
u:
	m.StepsLeft = b - 1
	Fn5061(m, e, v, 0, l1)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
p:
	m.StepsLeft = b - 1
	ai = Fn4509(m, c)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = aj
	goto q
f:
	q = 0
	goto s
t:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5061(m, e, ao, 0, l1)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	Fn6156(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn5172(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, E, F, G, i, d, o, H, I, p, J, K, L int32
	var N, O, f, j, P, Q, R, S, T, U, q, e, V, r, s, k int32
	var l, t, u, W, X, v, g, w, h, x, y, z, Y, Z, A, aa int32
	var n, ab, ac, ad, ae, af, ag, ah int32
	_, _ = T, Y
	B = m.G0
	c = B - 32
	m.G0 = c
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 27
	m.StepsLeft = b - 1
	E = Fn2837(m, D, 8568273, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if G == 1 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if d == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	K = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	N = *(*int32)(unsafe.Add(a, uint32(d)+60))
	O = *(*int32)(unsafe.Add(a, uint32(d)+56))
	f = O
	j = N * 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, _consts[158]))
	if e != d {
		goto j
	}
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i-24))))
	if y != 0 {
		goto l
	}
	z = c + 8
	m.StepsLeft = b - 1
	Y = Fn2846(m, z, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = z
m:
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	n = Fn2465(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ae = Fn5173(m, n, d, ac, ad)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5068(m, n)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4337(m, c+8)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 119
	goto f
g:
	o = *(*int32)(unsafe.Add(a, _consts[40]))
	if o != 0 {
		goto n
	}
o:
	p = 0
	m.StepsLeft = b - 1
	Fn4551(m, p, 8408976, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
n:
	H = *(*int32)(unsafe.Add(a, uint32(o)+16))
	I = *(*int32)(unsafe.Add(a, _consts[157]))
	if H == I {
		goto b
	}
	goto o
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if P != 0 {
		goto p
	}
q:
	q = 24
	f = f + q
	j = j - q
	goto h
p:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	T = Fn5173(m, Q, d, R, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto q
j:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if V&1 != 0 {
		goto r
	}
	v = d
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == e)
	if g == e {
		h = w
		goto c
	}
	if g != 0 {
		v = g
		goto s
	}
	h = w
c:
	x = h
t:
	if x == 0 {
		goto b
	}
	goto k
r:
	r = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if r == 0 {
		goto u
	}
	s = r + 1
	k = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = s - 1
	t = 0
	u = base.B2i32(l != t)
	if l == t {
		h = u
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+284))
	X = *(*int32)(unsafe.Add(a, uint32(W+k)))
	if X != e {
		s = l
		k = k + 4
		goto v
	}
	h = u
	goto c
u:
	x = 0
	goto t
l:
	A = i - 32
	goto m
}
func Fn5197(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, c, r, d, h, s, t, i, u, v, w, x, j, y, k int32
	var z, A, B, C, l, D, E, e, F, G, H, n, I, J, K, L int32
	var o, N, f, O, P, Q, p, R, S, T, U, V int32
	_, _, _ = B, J, U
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
	w = Fn2837(m, v, 8468905, c+32)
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
	z = Fn2846(m, l1, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	B = 11252764
	C = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = d
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+64))
	m.StepsLeft = b - 1
	e = m.T0[E].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = C
	if e != 0 {
		goto f
	}
	if k == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 16
	T = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	U = Fn2795(m, T, 0, 8413561, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[40]))
	if h != 0 {
		goto g
	}
h:
	i = 0
	m.StepsLeft = b - 1
	Fn4551(m, i, 8408976, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = *(*int32)(unsafe.Add(a, _consts[157]))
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
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&1 == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(o)+16))
	f = 0
	O = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4111(m, e, o, N, f, f, f, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[40]))
	if Q == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = R | 256
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H + n
	I = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	J = Fn2795(m, I, 0, 8429980, c+n)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, l1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
}
func Fn5206(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, K, c, p, L, N, q, O, r, P, s, Q, t, i, R, u int32
	var e, S, v, w, j, k, x, y, T, U, z, f, A, g, B, V int32
	var l, W, X, C, D, E, F, Y, Z, G, aa, H, h, d, ab, ac int32
	var I, ad, n, ae, J, af int32
	o = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(K-16)))
	if c == o {
		goto f
	}
	r = 1
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != r {
		goto g
	}
	i = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R != 8 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if c != e {
		goto h
	}
	l = u
i:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[40]))
	if p != 0 {
		goto k
	}
l:
	q = 0
	m.StepsLeft = b - 1
	Fn4551(m, q, 8408976, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.StepsLeft = b
	return
k:
	L = *(*int32)(unsafe.Add(a, uint32(p)+16))
	N = *(*int32)(unsafe.Add(a, _consts[157]))
	if L == N {
		goto a
	}
	goto l
b:
	m.StepsLeft = b
	return
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	G = Fn4488(m, 11253036, Z)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aa
n:
	h = H + 24
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ab != 10 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if J&65280 == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	goto a
e:
	m.StepsLeft = b - 1
	Fn2807(m, E, F, C, 0, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	m.StepsLeft = b
	return
g:
	s = 1
	m.StepsLeft = b - 1
	Fn2806(m, s, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	t = 0
	C = t
	D = o
	E = r
	F = t
	goto e
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = X + 16
	D = i
	E = 3
	F = 1
	goto e
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if S&1 != 0 {
		goto p
	}
	z = e
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(f == c)
	if f == c {
		g = A
		goto c
	}
	if f != 0 {
		z = f
		goto q
	}
	g = A
c:
	B = g
r:
	if B == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	l = V
	goto i
p:
	v = *(*int32)(unsafe.Add(a, uint32(e)+268))
	if v == 0 {
		goto s
	}
	w = v + 1
	j = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		g = y
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+284))
	U = *(*int32)(unsafe.Add(a, uint32(T+j)))
	if U != c {
		w = k
		j = j + 4
		goto t
	}
	g = y
	goto c
s:
	B = 0
	goto r
m:
	H = 0
	goto n
o:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if I&65280 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
	m.StepsLeft = b
	return
}
func Fn5248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, r, s, i, t, u, v, j, w, x, k, y, z, A, B int32
	var C, l, D, E, F, n, G, H, f, I, o, p, d, q, J, g int32
	var K, L, N, O, P, h int32
	_, _, _, _ = u, z, E, O
	e = m.G0
	c = e + -64
	m.G0 = c
	if l0 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j&16 != 0 {
		goto f
	}
	if j&512 != 0 {
		goto g
	}
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if H == 1481 {
		h = n
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	o = *(*int32)(unsafe.Add(a, _consts[159]))
	if base.B2i32(I == 1)&base.B2i32(o != f) != 0 {
		g = 0
		goto d
	}
	p = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = base.B2i32(d == 0)
	if d == 0 {
		g = q
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(d == o)|base.B2i32(J != 1) != 0 {
		p = d
		goto h
	}
	g = q
d:
	if g != 0 {
		h = n
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L + 16
	N = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	O = Fn2795(m, N, 0, 8429814, e+-48)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
a:
	h = -1
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return h
e:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1 + i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + i
	t = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	u = Fn2795(m, t, 0, 8428612, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l4
	k = 16
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l1 + k
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x + k
	y = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	z = Fn2795(m, y, 0, 8428525, e+-16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
	l = 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1 + l
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C + l
	D = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	E = Fn2795(m, D, 0, 8428234, e+-32)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5265(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, c, aq, ar, as, J, K, p, at, au, L, e, N, O, q, P int32
	var av, aw, ax, ay, v, Q, d, w, l, f, R, az, aA, aB, aC, aD int32
	var aE, aF, aG, h, S, i, aH, T, x, aI, U, y, aJ, V, z, aK int32
	var W, A, aL, X, B, aM, Y, Z, aN, C, aa, aO, ab, ac, r, aP int32
	var D, aQ, aR, E, aS, aT, aU, aV, aW, ad, aX, F, aY, g, aZ, s int32
	var a0, t, a1, ae, u, a2, G, j, af, ag, ah, ai, H, aj, ak, al int32
	var I, am, an, a3, n, k, o, a4, ao, a5 int32
	_, _ = ay, aV
	ap = m.G0
	c = ap - 32
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	ar = Fn2837(m, aq, 8435482, c+16)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == -1 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = K + 1
	if 32769 <= uint32(p) {
		goto m
	}
	L = c - (K+16)&-16
	m.G0 = L
	e = L
n:
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	q = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = N + q
	if uint32(P) < uint32(N+O) {
		goto p
	}
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(e+O))) = uint8(ax)
	ay = 11250896
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Q = 0
	d = 5381
	w = Q
	l = Q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e + w
	R = v + l
	if 8 <= uint32(R) {
		goto r
	}
	i = e - l
	switch R - 1 {
	case 0:
		goto s
	case 1:
		X = d
		B = i
		goto f
	case 2:
		goto t
	case 3:
		V = d
		z = i
		goto g
	case 4:
		goto u
	case 5:
		T = d
		x = i
		goto h
	case 6:
		goto v
	default:
		C = d
	}
w:
	aa = *(*int32)(unsafe.Add(a, _consts[119]))
	aO = *(*int32)(unsafe.Add(a, _consts[120]))
	ab = aa + (aO|C)<<2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == -1 {
		goto y
	}
	r = ac + aa
	aP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aP != C|-2147483648 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if D == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aQ != v {
		goto e
	}
	m.StepsLeft = b - 1
	aR = Fn6131(m, D+16, e, v)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		E = r
		goto i
	}
e:
	ab = r + 12
	goto x
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	at = Fn4609(m, p)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = at
	goto n
p:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[105]))))
	*(*uint8)(unsafe.Add(a, uint32(e+q))) = uint8(aw)
	q = q + 1
	goto o
z:
	if E == 0 {
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 32769 <= uint32(p) {
		goto B
	}
C:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4337(m, F+32)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if g&3 == 0 {
		j = g
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aZ == 0 {
		goto D
	}
	s = g + 1
	if s&3 == 0 {
		j = s
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a0 == 0 {
		n = s
		goto c
	}
	t = g + 2
	if t&3 == 0 {
		j = t
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a1 == 0 {
		n = t
		goto c
	}
	ae = 3
	u = g + ae
	if u&ae == 0 {
		j = u
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a2 == 0 {
		n = u
		goto c
	}
	G = g + 4
	if G&3 != 0 {
		n = G
		goto c
	}
	j = G
b:
	af = j - 5
	ag = j - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 4
	ai = af + ah
	H = ag + ah
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = H
		goto E
	}
	al = ai
	I = H
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	an = al + am
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a3 != 0 {
		al = an
		I = I + am
		goto F
	}
	n = an
c:
	k = n - g
G:
	m.StepsLeft = b - 1
	o = Fn4609(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ao = o + 16
	if k != 0 {
		goto H
	}
I:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(k+ao))) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(J-16))) = ad
	*(*int64)(unsafe.Add(a, uint32(J-12))) = 0
	goto d
r:
	az = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	aA = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	h = 33
	S = 8
	d = az + (aA+(aB+(aC+(aD+(aE+(aF+(aG+d*h)*h)*h)*h)*h)*h)*h)*h
	w = w + S
	l = l - S
	goto q
j:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	C = aN + Y*33
	goto w
f:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	Y = aM + X*33
	Z = B + 1
	goto j
k:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	X = aL + W*33
	B = A + 1
	goto f
g:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	W = aK + V*33
	A = z + 1
	goto k
l:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	V = aJ + U*33
	z = y + 1
	goto g
h:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	U = aI + T*33
	y = x + 1
	goto l
v:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	T = aH + d*33
	x = e - l + 1
	goto h
s:
	Y = d
	Z = i
	goto j
t:
	W = d
	A = i
	goto k
u:
	U = d
	y = i
	goto l
i:
	goto z
y:
	E = 0
	goto i
A:
	if 32769 <= uint32(p) {
		goto J
	}
K:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	aU = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	aV = Fn2795(m, aU, 0, 8399569, c)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto d
J:
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto K
B:
	m.StepsLeft = b - 1
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto C
D:
	k = 0
	goto G
H:
	base.MemoryCopy(m, ao, g, k)
	goto I
}
func Fn5272(m *base.Module, l0 int32, l1 int32) {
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
	K = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	w = *(*int32)(unsafe.Add(a, _consts[160]))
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
	Fn2805(m)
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
	u = *(*int32)(unsafe.Add(a, _consts[40]))
	if u != 0 {
		goto n
	}
o:
	v = 0
	m.StepsLeft = b - 1
	Fn4551(m, v, 8408976, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto c
n:
	H = *(*int32)(unsafe.Add(a, uint32(u)+16))
	I = *(*int32)(unsafe.Add(a, _consts[157]))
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
	ab = Fn4453(m, x, g, c+8)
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
	Z = Fn4467(m, x, Y, c+8)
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
func Fn5319(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, f, J, K, L, n, u, N, O, v, P, Q, o, R, S, i int32
	var p, T, q, U, c, V, j, W, k, X, w, l, Y, r, d, x int32
	var y, z, A, s, B, C, D, t, E, F, Z, g, e, h, aa, G int32
	var ab, ac, H, ad, ae, af, ag int32
	_ = af
	I = m.G0
	f = I - 16
	m.G0 = f
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(L-16)))
	if n == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = int32(uint32(Q) >> 8)
	if o == 8388607 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, _consts[161]))
	S = *(*int32)(unsafe.Add(a, _consts[119]))
	i = S
	p = R * 24
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p != 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ad + 16
	ae = *(*int32)(unsafe.Add(a, _consts[157]))
	m.StepsLeft = b - 1
	af = Fn2795(m, ae, 0, 8428983, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
g:
	u = *(*int32)(unsafe.Add(a, _consts[40]))
	if u != 0 {
		goto k
	}
l:
	v = 0
	m.StepsLeft = b - 1
	Fn4551(m, v, 8408976, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
k:
	N = *(*int32)(unsafe.Add(a, uint32(u)+16))
	O = *(*int32)(unsafe.Add(a, _consts[157]))
	if N == O {
		goto a
	}
	goto l
h:
	if l2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if T == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if U != o {
		goto e
	}
	if l2 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5053(m, l1, q)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
e:
	H = 24
	i = i + H
	p = p - H
	goto i
m:
	c = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if c&3 == 0 {
		d = c
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if V == 0 {
		goto n
	}
	j = c + 1
	if j&3 == 0 {
		d = j
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W == 0 {
		g = j
		goto d
	}
	k = c + 2
	if k&3 == 0 {
		d = k
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X == 0 {
		g = k
		goto d
	}
	w = 3
	l = c + w
	if l&w == 0 {
		d = l
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Y == 0 {
		g = l
		goto d
	}
	r = c + 4
	if r&3 != 0 {
		g = r
		goto d
	}
	d = r
c:
	x = d - 5
	y = d - 4
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 4
	A = x + z
	s = y + z
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = s
		goto o
	}
	D = A
	t = s
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 1
	F = D + E
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Z != 0 {
		D = F
		t = t + E
		goto p
	}
	g = F
d:
	e = g - c
q:
	m.StepsLeft = b - 1
	h = Fn4609(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	G = h + 16
	if e != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(e+G))) = uint8(ab)
	goto a
n:
	e = 0
	goto q
r:
	base.MemoryCopy(m, G, c, e)
	goto s
}
func Fn5349(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, q, d, v, e, k, w, x, f, l, y, z, r, n, s, A int32
	var B, t, u, g, C, o, h, D, E, p, i, F, G, j, H, I int32
	_ = H
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(q) < uint32(c) {
		goto f
	}
	d = q
g:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if v&4 != 0 {
		goto h
	}
	f = c
	l = c*24 + 8
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == d {
		n = d
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(y+l))))
	if z != 0 {
		r = f
		goto c
	}
	f = f + 1
	l = l + 24
	goto i
f:
	d = c
	goto g
b:
	m.StepsLeft = a - 1
	s = Fn4445(m, l0, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = s
	B = *(*int32)(unsafe.Add(b, _consts[150]))
	t = 4
	u = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if C&t != 0 {
		goto j
	}
	p = 8
	i = u
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == g {
		j = g
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F+p))))
	if G != 0 {
		goto e
	}
	p = p + 24
	i = i + 1
	goto k
c:
	n = r
	goto b
h:
	e = c
	k = c<<4 | 8
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == d {
		n = d
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w+k))))
	if x != 0 {
		r = e
		goto c
	}
	e = e + 1
	k = k + 16
	goto l
d:
	m.StepsLeft = a
	return
m:
	m.StepsLeft = a - 1
	H = Fn5350(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	m.StepsLeft = a
	return
a:
	*(*int32)(unsafe.Add(b, uint32(B+s*12+t))) = j
	goto m
j:
	o = 8
	h = u
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == g {
		j = g
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(D+o))))
	if E == 0 {
		o = o + 16
		h = h + 1
		goto n
	}
	j = h
	goto a
e:
	j = i
	goto a
	goto e
}
func Fn5350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ap, i, l, W, aq, ar, X, Y, as, at, Z, au, j, A, aa, B int32
	var c, C, av, ab, n, D, aw, ax, o, E, ay, az, p, aA, ac, ad int32
	var aB, F, G, d, H, aC, ae, q, I, aD, aE, r, J, aF, aG, s int32
	var af, k, aH, aI, aJ, ag, aK, aL, t, e, K, aM, ah, u, L, aN int32
	var aO, v, N, aP, aQ, w, aR, ai, aS, aT, aj, ak, al, f, g, O int32
	var aU, am, x, P, aV, aW, y, Q, aX, aY, h, R, S, an, aZ, a0 int32
	var T, U, ao, a1, a2, V, z int32
	ap = m.G0
	i = ap - 16
	m.G0 = i
	l = l0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if W&33554432 != 0 {
		goto t
	}
	if W&16777216 != 0 {
		goto u
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l)+8)))
	X = base.B2i32(ar == 8)
v:
	if X == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if Y == -1 {
		goto w
	}
	Z = Y
x:
	au = *(*int32)(unsafe.Add(b, _consts[150]))
	j = au + Z*12 + 4
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = 0
	aa = i + 8
	B = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	c = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(c) < uint32(B) {
		goto z
	}
	C = c
A:
	av = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	ab = av & 4
	if ab != 0 {
		goto B
	}
	o = c
	E = c*24 + 8
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == C {
		goto b
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(ay+E))))
	if az != 0 {
		p = o
		goto i
	}
	o = o + 1
	E = E + 24
	goto C
a:
	m.G0 = i + 16
	m.StepsLeft = a
	return z
h:
	z = -1
	goto a
t:
	aq = *(*int32)(unsafe.Add(b, uint32(l)))
	l = aq + -64
	goto s
u:
	X = 1
	goto v
w:
	m.StepsLeft = a - 1
	Fn5349(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		at = *(*int32)(unsafe.Add(b, uint32(l0)+20))
		Z = at
		goto x
	}
	m.StepsLeft = a
	return 0
c:
	if F != 1 {
		z = A
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(d) < uint32(G) {
		goto D
	}
	H = d
E:
	aC = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	ae = aC & 4
	if ae != 0 {
		goto F
	}
	r = d
	J = d*24 + 8
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == H {
		goto d
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(aF+J))))
	if aG != 0 {
		s = r
		goto j
	}
	r = r + 1
	J = J + 24
	goto G
z:
	C = B
	goto A
b:
	F = 3
	goto c
i:
	if uint32(B) <= uint32(p) {
		goto b
	}
	if ab != 0 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	ac = aA + p*24
	ad = *(*int32)(unsafe.Add(b, uint32(ac)+20))
	if ad != 0 {
		goto I
	}
	aB = *(*int32)(unsafe.Add(b, uint32(ac)+16))
	*(*int32)(unsafe.Add(b, uint32(aa))) = aB
J:
	F = 2
	goto c
B:
	n = c
	D = c<<4 | 8
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == C {
		goto b
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(aw+D))))
	if ax != 0 {
		p = n
		goto i
	}
	n = n + 1
	D = D + 16
	goto K
H:
	*(*int32)(unsafe.Add(b, uint32(aa))) = p
	goto J
I:
	*(*int32)(unsafe.Add(b, uint32(i+12))) = ad
	F = 1
	goto c
k:
	t = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(e) < uint32(t) {
		goto L
	}
	K = e
M:
	aM = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	ah = aM & 4
	if ah == 0 {
		goto N
	}
	v = e
	N = e<<4 | 8
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == K {
		goto l
	}
	aP = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(aP+N))))
	if aQ != 0 {
		w = v
		goto m
	}
	v = v + 1
	N = N + 16
	goto O
e:
	ag = *(*int32)(unsafe.Add(b, uint32(i)+12))
	aK = *(*int32)(unsafe.Add(b, uint32(ag)+12))
	if aK == 0 {
		z = A
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(ag)+16)))
	if aL != 0 {
		z = A
		goto a
	}
	goto k
f:
	if k == 0 {
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(k)+8)))
	if aH != 12 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(b, uint32(k)))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(aI)+8)))
	if aJ == 0 {
		goto k
	}
	goto e
D:
	H = G
	goto E
d:
	k = 0
	goto f
j:
	if uint32(G) <= uint32(s) {
		goto d
	}
	af = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if ae != 0 {
		goto P
	}
	k = af + s*24
	goto f
F:
	q = d
	I = d<<4 | 8
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == H {
		goto d
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(aD+I))))
	if aE != 0 {
		s = q
		goto j
	}
	q = q + 1
	I = I + 16
	goto Q
P:
	k = af + s<<4
	goto f
n:
	if al == 3 {
		goto h
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(b, uint32(j)))
	if uint32(g) < uint32(f) {
		goto R
	}
	O = g
S:
	aU = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	am = aU & 4
	if am != 0 {
		goto T
	}
	y = g
	Q = g*24 + 8
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == O {
		goto g
	}
	aX = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(aX+Q))))
	if aY != 0 {
		h = y
		goto o
	}
	y = y + 1
	Q = Q + 24
	goto U
L:
	K = t
	goto M
l:
	al = 3
	goto n
m:
	aR = base.B2i32(uint32(t) <= uint32(w))
	if uint32(t) <= uint32(w) {
		goto V
	}
	ai = 2
W:
	if aR|ah != 0 {
		goto X
	}
	aS = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	aT = *(*int32)(unsafe.Add(b, uint32(aS+w*24)+20))
	if aT != 0 {
		goto Y
	}
	aj = 2
Z:
	ak = aj
aa:
	al = ak
	goto n
N:
	u = e
	L = e*24 + 8
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == K {
		goto l
	}
	aN = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(aN+L))))
	if aO != 0 {
		w = u
		goto m
	}
	u = u + 1
	L = L + 24
	goto ab
V:
	ai = 3
	goto W
X:
	ak = ai
	goto aa
Y:
	aj = 1
	goto Z
p:
	goto y
R:
	O = f
	goto S
g:
	goto p
o:
	if uint32(f) <= uint32(h) {
		goto g
	}
	if am != 0 {
		goto ac
	}
	T = h
	U = h*24 + 32
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if T == f-1 {
		goto q
	}
	ao = T + 1
	a1 = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(a1+U))))
	if a2 == 0 {
		T = ao
		U = U + 24
		goto ad
	}
	V = ao
r:
	*(*int32)(unsafe.Add(b, uint32(j))) = V
	goto p
T:
	x = g
	P = g<<4 | 8
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == O {
		goto g
	}
	aV = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(aV+P))))
	if aW != 0 {
		h = x
		goto o
	}
	x = x + 1
	P = P + 16
	goto ae
q:
	V = f
	goto r
ac:
	R = h
	S = h<<4 + 24
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if R == f-1 {
		goto q
	}
	an = R + 1
	aZ = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(aZ+S))))
	if a0 == 0 {
		R = an
		S = S + 16
		goto af
	}
	V = an
	goto r
}
func Fn5387(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, f, i, z, c, V, W, X, A, B, Y, Z, C, aa, r, d int32
	var s, ab, D, j, t, ac, ad, k, u, ae, af, l, E, e, F, G int32
	var ag, v, w, H, ah, g, I, ai, J, n, aj, h, ak, K, L, x int32
	var y, N, O, al, am, P, o, Q, p, R, an, q, ao, ap, aq, S int32
	var ar, as, T, at, au, av, aw int32
	_ = ar
	U = m.G0
	f = U - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = i + -64
	m.StepsLeft = b - 1
	c = Fn5335(m, z)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 0 {
		goto h
	}
	A = i - 44
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == -1 {
		goto i
	}
	C = B
j:
	aa = *(*int32)(unsafe.Add(a, _consts[150]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(aa+C*12+4)))
	if uint32(d) < uint32(r) {
		goto k
	}
	s = d
l:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = ab & 4
	if D != 0 {
		goto m
	}
	k = d
	u = d*24 + 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == s {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+u))))
	if af != 0 {
		l = k
		goto f
	}
	k = k + 1
	u = u + 24
	goto n
a:
	m.StepsLeft = b
	return
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	Fn5349(m, c, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	C = Z
	goto j
d:
	if e == 0 {
		goto o
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if F == 12 {
		goto p
	}
	v = F
	w = e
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
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i-40))))
	if ai&4 != 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(J)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if n != h {
		goto u
	}
	q = J
v:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto b
k:
	s = r
	goto l
c:
	e = 0
	goto d
f:
	if uint32(r) <= uint32(l) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D != 0 {
		goto w
	}
	e = E + l*24
	goto d
m:
	j = d
	t = d<<4 | 8
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == s {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+t))))
	if ad != 0 {
		l = j
		goto f
	}
	j = j + 1
	t = t + 16
	goto x
w:
	e = E + l<<4
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
p:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	v = ag
	w = G
	goto q
g:
	ap = *(*int32)(unsafe.Add(a, uint32(i-40)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	m.StepsLeft = b - 1
	ar = Fn2846(m, l1, S)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(T-32))) = g
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(T-35))) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(S)+184))
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4112(m, au, av, g, f)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
r:
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	g = H + 8
	I = ah
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
u:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if ak&1 != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	q = an
	goto v
y:
	K = *(*int32)(unsafe.Add(a, uint32(n)+268))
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
	al = *(*int32)(unsafe.Add(a, uint32(n)+284))
	am = *(*int32)(unsafe.Add(a, uint32(al+x)))
	if am != h {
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
func Fn5490(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, aa, ab, ac, j, ad, D, ae, af, ag, ah, ai, aj, ak, e int32
	var d, s, t, al, k, E, i, am, u, v, F, G, f, l, an, ao int32
	var H, g, n, ap, aq, ar, I, as, J, at, K, L, o, au, av, w int32
	var N, aw, ax, x, y, ay, O, z, P, p, q, az, Q, aA, aB, R int32
	var A, S, B, T, h, aC, U, aD, V, W, X, aE, C, Y, aF, r int32
	var aG int32
	var aH int64
	_, _ = aj, aw
	Z = m.G0
	c = Z - 48
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 40
	m.StepsLeft = b - 1
	ab = Fn2837(m, aa, 8523688, c+32)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(j-48)))
	if ad == -1 {
		goto l
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j-39))))
	if af&1 == 0 {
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
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = base.B2i32(am == 45)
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
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	H = (ao - 48) & 255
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
	Fn4551(m, D, 8507004, D)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	goto b
m:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 16
	ai = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	aj = Fn2795(m, ai, 0, 8559127, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	goto b
g:
	if h == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if V&65280 == 0 {
		r = h
		goto h
	}
	if V&255 == 10 {
		goto s
	}
	C = h
t:
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
	r = C
h:
	aH = *(*int64)(unsafe.Add(a, uint32(r)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG
	*(*int64)(unsafe.Add(a, uint32(l1))) = aH
	goto b
d:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		goto u
	}
	x = N
v:
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(y+(ay|x)<<2)))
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
	az = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if base.B2i32(q == 0)|base.B2i32(az != x) != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q != aA {
		goto k
	}
	m.StepsLeft = b - 1
	aB = Fn6131(m, q+16, d+16, Q)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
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
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((al-58)&255) < 246 {
		goto d
	}
	goto o
y:
	if g == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ap&4 != 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = J + (at|n)<<2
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
	au = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if n == au {
		goto B
	}
C:
	K = o + 12
	goto A
a:
	goto y
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if an == 45 {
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
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aq) <= uint32(n) {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = ar + n<<4
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if as != 0 {
		w = I
		goto f
	}
	goto e
B:
	av = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if av == 0 {
		w = o
		goto f
	}
	goto C
u:
	m.StepsLeft = b - 1
	aw = Fn4509(m, d)
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = ax
	goto v
i:
	T = 0
	goto x
r:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	U = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aC + U
	m.StepsLeft = b - 1
	Fn4545(m, 2, 8565318, c+U)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	goto b
s:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	X = W + 8
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(W)+17)))
	if aE == 0 {
		r = X
		goto h
	}
	C = X
	goto t
}
func Fn5545(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn2837(m, B, 8526395, d+-48)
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
	K = *(*int32)(unsafe.Add(a, _consts[163]))
	h = d + -16
	if h != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, _consts[164])) = K
	*(*int32)(unsafe.Add(a, _consts[165])) = 1
	f = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l1&2 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 7 <= uint32(O) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 16
	m.StepsLeft = b - 1
	u = Fn4528(m, 0, 8427412, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	m.StepsLeft = b - 1
	Fn5546(m, o, u)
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
	Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	x = d + -16
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, _consts[165])) = U
	V = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, _consts[164])) = V
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d + -4
	m.StepsLeft = b - 1
	z = Fn2837(m, y, 8462888, d+-32)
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
	Fn2813(m, 1)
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
	Fn4551(m, n, 8499475, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
i:
	L = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	N = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	goto j
d:
	m.StepsLeft = b - 1
	Fn5546(m, o, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
k:
	i = f + 16
	j = 8556304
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
	Fn6156(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn5588(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, i, f, j, y, z, k, A, g, l, B, h, C int32
	var D, n, E, F, G, d, H, I, o, p, q, r, s, J, K, L int32
	var N, O, t, P, e, Q, u, R int32
	_ = N
	v = m.G0
	c = v - 8208
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = i - 4152
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		g = j
		goto c
	}
	m.StepsLeft = b - 1
	y = Fn5564(m, i-4168)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k != 0 {
		g = k
		goto c
	}
	m.StepsLeft = b - 1
	Fn4555(m, 8389585, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 8208
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2805(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	l = g + 16
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if B != 47 {
		goto e
	}
	m.StepsLeft = b - 1
	G = Fn6002(m, l, c+4112, 4095)
	a = m.M
	b = m.StepsLeft
	d = G
f:
	if d == -1 {
		goto g
	}
	t = c + 4112
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(t+d))) = uint8(P)
	m.StepsLeft = b - 1
	e = Fn4609(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	u = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(R)
	goto b
e:
	h = 0
	m.StepsLeft = b - 1
	C = Fn2292(m, l, c+16, h, h, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		m.StepsLeft = b - 1
		F = Fn6002(m, c+16, c+4112, 4095)
		a = m.M
		b = m.StepsLeft
		d = F
		goto f
	}
	n = 0
	m.StepsLeft = b - 1
	Fn5906(m, n, 2, 8390781, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	H = *(*int32)(unsafe.Add(a, _consts[166]))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, _consts[34]))
	if p == 0 {
		goto j
	}
	r = p
k:
	if uint32(o) <= 76 {
		goto l
	}
	s = 0
m:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[167]))))
	K = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	L = Fn6051(m, J+10414028, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 16
	m.StepsLeft = b - 1
	N = Fn2795(m, H, 0, 8434150, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	q = 28034768
	*(*int32)(unsafe.Add(a, _consts[34])) = q
	r = q
	goto k
l:
	s = o
	goto m
h:
	base.MemoryCopy(m, u, t, d)
	goto i
}
func Fn5601(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, c, h, i, y, j, d, z, k, l, n, A, B, o, p int32
	var q, r, C, e, D, s, E, F, G, H, f, t, I, J, K, u int32
	var L, N, O, P, v, w, Q, R, S, T int32
	g = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch z - 2 {
	case 0:
		goto h
	case 1:
		k = 1
		goto d
	default:
	}
	l = 1
	n = l0 + 48
	m.StepsLeft = b - 1
	A = Fn2819(m, n, c+15, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto c
	}
	o = 9
	p = n
	q = l
	r = 2
i:
	m.StepsLeft = b - 1
	Fn2807(m, o, q, 0, r, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	e = d - 4104
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if D != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
g:
	i = 1
	m.StepsLeft = b - 1
	Fn2806(m, 0, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		j = 0
		o = i
		p = j
		q = g
		r = j
		goto i
	}
b:
	m.StepsLeft = b
	return
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(k)
	goto c
h:
	k = 0
	goto d
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d-8))))
	switch I - 3 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	m.StepsLeft = b - 1
	J = Fn5564(m, d-4168)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == -1 {
		goto a
	}
	u = d - 4152
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn1993(m, L, 18, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if O == 2 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = P & 61440
	if v != 40960 {
		goto o
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if Q != 0 {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d-4143))))
	if R&64 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
j:
	s = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if E != 46 {
		f = s
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if F == 0 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if G != 46 {
		f = s
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	f = base.B2i32(H == 0)
f:
	t = f
q:
	if t == 0 {
		goto l
	}
	goto k
p:
	t = 1
	goto q
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
o:
	if v == 16384 {
		goto r
	}
	w = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto a
r:
	w = 3
	goto s
e:
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn1993(m, S, 13, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5632(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, d, b, f, n, o, p, q, r, g, s, t, u, h, i, v int32
	var w, x, j, y, k, z, A, B, C, l, D int32
	e = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f-4059))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f-4060))))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-48))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(d+-44))) = d + -24
	*(*int32)(unsafe.Add(a, uint32(d+-40))) = d + -28
	*(*int32)(unsafe.Add(a, uint32(b))) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -8
	m.StepsLeft = c - 1
	q = Fn2837(m, p, 8522349, b)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g != 0 {
		goto c
	}
	h = o
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i != 0 {
		goto e
	}
	j = n
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	k = Fn5629(m, y, f-4168, 4)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k == -500 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f-4128)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	l = Fn2362(m, A, B, base.I32_extend8_s(h), base.I32_extend8_s(j), k, C)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 1 {
		u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		h = u
		goto d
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
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if v == 1 {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		j = x
		goto f
	}
	m.StepsLeft = c - 1
	Fn2810(m, 3, 8441848, 0)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5648(m *base.Module, l0 int32) int32 {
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
	c = Fn5568(m, w)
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
	Fn2631(m, c, l0)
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
	Fn5546(m, f, E)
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
	Fn5548(m, f)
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
func Fn5749(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, i, q, r, s, t, j, k, u, l, v, w, e, x, y int32
	var n, f, z, A, B, C, D, E, o, p, F, G, g, h, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	_ = V
	d = m.G0
	c = d + -64
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -4
	m.StepsLeft = b - 1
	r = Fn2837(m, q, 8435482, d+-48)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if t == 0 {
		goto b
	}
	j = i - 40
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < u {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	m.StepsLeft = b - 1
	x = Fn1267(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	n = d + -12
	m.StepsLeft = b - 1
	f = Fn1273(m, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	B = Fn1274(m, f, d+-32, e+A, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if D != 4 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i-28))) = E
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p != 58 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o + 1
	g = d + -12
	m.StepsLeft = b - 1
	h = Fn1273(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	J = Fn1274(m, h, d+-32, e+I, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1272(m, g, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5722(m, N, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	l = d + -32
	m.StepsLeft = b - 1
	Fn5725(m, k, l)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4337(m, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
c:
	P = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1268(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = S - T
	U = *(*int32)(unsafe.Add(a, _consts[163]))
	m.StepsLeft = b - 1
	V = Fn2795(m, U, 0, 8422118, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	if p != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn1268(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5781(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, j, d, B, k, o, p, C, l, t, h, D, q, r, u, v int32
	var f, n, E, F, w, g, G, H, I, i, J, K, L, N, O, P int32
	var x, Q, R, S, e int32
	var c, y, s, z float64
	A = m.G0
	j = A - 16
	m.G0 = j
	d = l0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 2 {
	case 0:
		e = 0
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	default:
	case 7:
		goto k
	case 8:
		goto l
	}
c:
	x = 0
	Q = *(*int32)(unsafe.Add(a, _consts[168]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.StepsLeft = b - 1
	Fn4552(m, R, d, x)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	e = x
a:
	m.G0 = j + 16
	m.StepsLeft = b
	return e
g:
	e = 1
	goto a
k:
	m.StepsLeft = b - 1
	Fn2954(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e = P
	goto a
l:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	d = L + 8
	goto f
h:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	e = K
	goto a
i:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto m
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto n
	}
	i = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(i)) != 0 {
		e = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn4346(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	e = i
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < o {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if o <= 47 {
		goto o
	}
p:
	l = k + 16
	t = j + 12
	h = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	q = base.B2i32(D == 45)
	r = int32(*(*int8)(unsafe.Add(a, uint32(l+q))))
	if base.B2i32(r == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		g = h
		goto b
	}
	u = p - q
	v = 10
	if base.B2i32(v < u)|base.B2i32(u == v)&base.B2i32(51 <= r) != 0 {
		g = h
		goto b
	}
	f = r - 48
	n = q + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	if p == n {
		goto r
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	w = (F - 48) & 255
	if 9 < uint32(w) {
		g = h
		goto b
	}
	f = f*10 + w
	n = n + 1
	goto q
o:
	if o != 45 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((C-58)&255) <= 245 {
		goto c
	}
	goto p
s:
	if g == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = G
	goto a
b:
	goto s
r:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if E == 45 {
		goto t
	}
	if f < 0 {
		g = h
		goto b
	}
u:
	g = 1
	goto b
t:
	if f-1 < 0 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0 - f
	goto u
m:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		i = 0
		goto e
	}
d:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn4345(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	y = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), y)), c)
	if base.F64_lt(s, float64(0)) != 0 {
		goto v
	}
	z = s
w:
	i = base.I32_trunc_sat_f64_u(z)
	goto e
v:
	z = base.F64_add(base.F64_ceil(s), y)
	goto w
}
func Fn5794(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4431(m, h)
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
	J = Fn4465(m, i, e)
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
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if B == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	C = Fn2535(m, l0)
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
	V = Fn4467(m, i, Q, f)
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
	T = Fn4455(m, i, x, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5809(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = Fn4615(m, s, 2, e, 0)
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
	F = *(*int32)(unsafe.Add(a, _consts[40]))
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
func Fn5875(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, i, u, v, e, j, w, d, k, x, y int32
	var z, n, A, B, C, l, D, E, F, G, f, H, I, J, K, g int32
	var L, N, O, P, Q, R, h, S, T, U, o int32
	_ = Q
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	s = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	i = *(*int32)(unsafe.Add(a, _consts[169]))
	if i == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	e = v
	j = u * 24
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if w == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if A != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)+8))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if S&64 == 0 {
		goto h
	}
i:
	m.StepsLeft = b - 1
	Fn2861(m, l1, h)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	o = 24
	e = e + o
	j = j - o
	goto e
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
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
f:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn2864(m, l1, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	B = Fn4430(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if H&64 == 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn2861(m, c, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
m:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if L&64 == 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn2861(m, c, g)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Q = Fn4465(m, P, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
j:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn2864(m, c, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto m
k:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
	goto l
n:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	goto o
h:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 1
	goto i
}
func Fn5971(m *base.Module, l0 int32, l1 int64, l2 int32) {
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
func Fn6059(m *base.Module, l0 float64, l1 float64) float64 {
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
	T = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[170])))
	U = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[171])))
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
	Q = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[170])))
	R = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[171])))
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
	V = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[172])))
	z = V
	goto e
l:
	if l != 2146435072 {
		goto I
	}
	S = *(*float64)(unsafe.Add(j, uint32(p<<3)+uint32(_consts[173])))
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
func Fn6130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var h, L, y, i, r, j, N, z, k, s, l, O, t, n, u, o int32
	var P, A, B, b, c, g, C, Q, p, v, R, D, E, F, G, w int32
	var H, x, e, f, q, I, S, J, K int32
	h = 0
	if base.B2i32(l0&3 == h)|base.B2i32(l2 == h) == h {
		goto d
	}
	b = l0
	c = l2
	g = base.B2i32(l2 != h)
b:
	if g == 0 {
		goto c
	}
	C = l1 & 255
	Q = int32(*(*uint8)(unsafe.Add(d, uint32(b))))
	if base.B2i32(C == Q)|base.B2i32(uint32(c) < 4) == 0 {
		goto e
	}
	H = b
	x = c
f:
	if x == 0 {
		goto c
	}
	e = H
	f = x
a:
	q = e
	I = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = int32(*(*uint8)(unsafe.Add(d, uint32(q))))
	if l1&255 == S {
		goto h
	}
	J = 1
	K = I - J
	if K != 0 {
		q = q + J
		I = K
		goto g
	}
c:
	m.StepsLeft = a
	return 0
d:
	L = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if L == l1&255 {
		goto i
	}
	y = 1
	i = l2 - y
	r = 0
	j = l0 + y
	if base.B2i32(j&3 == r)|base.B2i32(i == r) != 0 {
		b = j
		c = i
		g = base.B2i32(i != r)
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(d, uint32(j))))
	if N == l1&255 {
		e = j
		f = i
		goto a
	}
	z = 2
	k = l2 - z
	s = 0
	l = l0 + z
	if base.B2i32(l&3 == s)|base.B2i32(k == s) != 0 {
		b = l
		c = k
		g = base.B2i32(k != s)
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(d, uint32(l))))
	if O == l1&255 {
		e = l
		f = k
		goto a
	}
	t = 3
	n = l2 - t
	u = 0
	o = l0 + t
	if base.B2i32(o&t == u)|base.B2i32(n == u) != 0 {
		b = o
		c = n
		g = base.B2i32(n != u)
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(d, uint32(o))))
	if P == l1&255 {
		e = o
		f = n
		goto a
	}
	A = 4
	B = l2 - A
	b = l0 + A
	c = B
	g = base.B2i32(B != 0)
	goto b
i:
	e = l0
	f = l2
	goto a
e:
	p = b
	v = c
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(d, uint32(p)))
	D = R ^ C*16843009
	E = -2139062144
	if (16843008-D|D)&E != E {
		e = p
		f = v
		goto a
	}
	F = 4
	G = p + F
	w = v - F
	if 3 < uint32(w) {
		p = G
		v = w
		goto j
	}
	H = G
	x = w
	goto f
h:
	m.StepsLeft = a
	return q
}
func Fn6136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var w, x, V, g, W, h, X, y, i, Y, o, d, z, A, B, C int32
	var p, D, E, F, q, G, H, Z, e, I, j, J, k, K, L, l int32
	var N, c, r, O, s, P, Q, R, t, u, S, v, T, n, U, f int32
	w = l1 & 255
	if w != 0 {
		goto f
	}
	if l0&3 == 0 {
		d = l0
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if V == 0 {
		goto g
	}
	g = l0 + 1
	if g&3 == 0 {
		d = g
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if W == 0 {
		e = g
		goto d
	}
	h = l0 + 2
	if h&3 == 0 {
		d = h
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if X == 0 {
		e = h
		goto d
	}
	y = 3
	i = l0 + y
	if i&y == 0 {
		d = i
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if Y == 0 {
		e = i
		goto d
	}
	o = l0 + 4
	if o&3 != 0 {
		e = o
		goto d
	}
	d = o
c:
	z = d - 5
	A = d - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	p = A + B
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = p
		goto h
	}
	F = C
	q = p
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if Z != 0 {
		F = H
		q = q + G
		goto i
	}
	e = H
d:
	I = e - l0
j:
	m.StepsLeft = a
	return I + l0
a:
	m.StepsLeft = a
	return f
b:
	r = *(*int32)(unsafe.Add(b, uint32(c)))
	O = -2139062144
	if (16843008-r|r)&O != O {
		v = c
		goto e
	}
	s = c
	P = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = P ^ w*16843009
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		v = s
		goto e
	}
	t = s + 4
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	S = -2139062144
	if (16843008-u|u)&S == S {
		s = t
		P = u
		goto k
	}
	v = t
e:
	T = v - 1
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = T + 1
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if U == 0 {
		f = n
		goto a
	}
	if U != l1&255 {
		T = n
		goto l
	}
	f = n
	goto a
m:
	j = l0 + 1
	if j&3 == 0 {
		goto n
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if base.B2i32(J == 0)|base.B2i32(J == l1&255) != 0 {
		f = j
		goto a
	}
	k = l0 + 2
	if k&3 == 0 {
		goto o
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if base.B2i32(K == 0)|base.B2i32(K == l1&255) != 0 {
		f = k
		goto a
	}
	L = 3
	l = l0 + L
	if l&L == 0 {
		goto p
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if base.B2i32(N == 0)|base.B2i32(N == l1&255) != 0 {
		f = l
		goto a
	}
	c = l0 + 4
	goto b
f:
	if l0&3 == 0 {
		c = l0
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if x == 0 {
		goto q
	}
	if x != l1&255 {
		goto m
	}
	m.StepsLeft = a
	return l0
q:
	m.StepsLeft = a
	return l0
g:
	I = 0
	goto j
n:
	c = j
	goto b
o:
	c = k
	goto b
p:
	c = l
	goto b
}
func Fn6138(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, r, s, t, i, u, v, w, j, x, k, y, l, z, A, c int32
	var d, e, B, C, D, n, E, F, o, f, G, p, g, h, q, H int32
	var I, J, K int32
	if (l1^l0)&3 != 0 {
		goto d
	}
	if l1&3 == 0 {
		c = l1
		d = l0
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	if r == 0 {
		goto a
	}
	s = 1
	t = l0 + s
	i = l1 + s
	if i&3 == 0 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	if u == 0 {
		goto a
	}
	v = 2
	w = l0 + v
	j = l1 + v
	if j&3 == 0 {
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	if x == 0 {
		goto a
	}
	k = 3
	y = l0 + k
	l = l1 + k
	if l&k == 0 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	if z == 0 {
		goto a
	}
	A = 4
	c = l1 + A
	d = l0 + A
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = -2139062144
	if (16843008-e|e)&B != B {
		p = c
		g = e
		h = d
		goto c
	}
	C = c
	D = e
	n = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	E = 4
	F = n + E
	o = C + E
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	G = -2139062144
	if (16843008-f|f)&G == G {
		C = o
		D = f
		n = F
		goto h
	}
	p = o
	g = f
	h = F
c:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(g)
	if g&255 == 0 {
		goto a
	}
	q = p + 1
	H = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	if K != 0 {
		q = q + I
		H = J
		goto i
	}
a:
	m.StepsLeft = b
	return l0
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = l1
	g = L
	h = l0
	goto c
e:
	c = i
	d = t
	goto b
f:
	c = j
	d = w
	goto b
g:
	c = l
	d = y
	goto b
}
func Fn6177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, B, p, d, C, g, h, D, c, q, r, s, t, j, E, F int32
	var G, i, H, u, k, I, l, n, v, w, o, J, K, L, x, N int32
	var y, O, P, Q, e, z int32
	var A, R, S int64
	f = 0
	B = m.G0
	p = 16
	d = B - p
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l0
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = l3
	A = *(*int64)(unsafe.Add(b, uint32(d)+8))
	*(*int64)(unsafe.Add(b, uint32(d))) = A
	C = m.G0
	g = C - p
	m.G0 = g
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = A
	h = l2 - l1
	D = m.G0
	c = D - 32
	m.G0 = c
	q = g + 8
	r = *(*int32)(unsafe.Add(b, uint32(q)+4))
	s = *(*int32)(unsafe.Add(b, uint32(q)))
	t = f
	j = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(s)+4))
	m.StepsLeft = a - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, c+16, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, _consts[40]))
	if G != 0 {
		e = f
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(c)+16))
	i = int32(int64(base.I32_wrap_i64(R)<<(uint(j<<3)%32)) | int64(t))
	H = *(*int32)(unsafe.Add(b, uint32(c)+24))
	u = H + j
	if uint32(u) < 4 {
		t = i
		j = u
		goto c
	}
	if h == -1 {
		goto d
	}
	k = h + 1
	if k&h == 0 {
		goto e
	}
	I = base.I32_rem_u_s(int32(-1), k)
	l = i
	n = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(-2-I) < uint32(l) {
		goto g
	}
	O = base.I32_rem_u_s(l, k)
	e = O
a:
	m.G0 = c + 32
	z = 16
	m.G0 = g + z
	m.G0 = d + z
	m.StepsLeft = a
	return e + l1
b:
	m.StepsLeft = a
	return 0
d:
	e = i
	goto a
e:
	e = i & h
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = 50
	P = *(*int32)(unsafe.Add(b, _consts[174]))
	m.StepsLeft = a - 1
	Fn4551(m, P, 8413147, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = f
	goto a
g:
	if n == 50 {
		goto h
	}
	v = 0
	w = v
	o = v
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(s)+4))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32, int32))(m, c+16, r)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, _consts[40]))
	if L != 0 {
		e = f
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(c)+16))
	x = int32(int64(base.I32_wrap_i64(S)<<(uint(o<<3)%32)) | int64(w))
	N = *(*int32)(unsafe.Add(b, uint32(c)+24))
	y = N + o
	if uint32(y) < 4 {
		w = x
		o = y
		goto i
	}
	l = x
	n = n + 1
	goto f
}
func Fn6217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn4361(m, i)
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
	k = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, l2, c)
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
	Fn4610(m, d)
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
	Fn4336(m, S)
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
	f = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, l2, c, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == f {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[40]))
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
	Fn4605(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, l, n, o, v, w, p, i, x, q, g, y, r, z, d int32
	var j, e, A, B, k, C, D, E, f, F, G, h, H, I, J, K int32
	var L, s, N, O, t, P, Q int32
	var R int64
	u = m.G0
	c = u - 16
	m.G0 = c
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
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&255 == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	r = Fn4361(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = r
	j = r
h:
	e = l0 + x
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	m.StepsLeft = b - 1
	k = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, l2, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if L != 15 {
		s = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
a:
	if d == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	t = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Q + 28
e:
	m.StepsLeft = b - 1
	Fn2963(m, l, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
		p = w
		i = 11252440
		goto f
	}
b:
	m.StepsLeft = b
	return 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	d = q
	j = y
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	goto a
i:
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m.StepsLeft = b - 1
	f = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, l2, c, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if e == f {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, _consts[40]))
	if K == 0 {
		s = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 15
	goto a
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if G != 10 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H != 1 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(h)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(f))) = R
	m.StepsLeft = b - 1
	Fn4605(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6249(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	w = Fn2533(m, d)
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
	f = Fn4431(m, y+3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4484(m, f, h, 117)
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
	Fn5331(m, g, 8421456, 5, f, o)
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
	Fn5331(m, g, 8501878, 11, f, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn4430(m)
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
	Fn5331(m, g, 8447798, 4, f, c+16)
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
e:
	m.StepsLeft = b - 1
	u = Fn78(m, d)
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
	K = *(*int32)(unsafe.Add(a, _consts[175]))
	if K == g {
		goto h
	}
	m.StepsLeft = b - 1
	P = Fn4467(m, j, e, i)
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
	Fn5818(m, c, i, 3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn4467(m, j, e, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
