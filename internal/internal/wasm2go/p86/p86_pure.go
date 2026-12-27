package p86

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p80"
	"math"
	"unsafe"
)

func Fn38(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, q, y, V, W, X, Y, z, A, B, C int64
	var g, e, D, E, F, h, Z, l, aa, ab, r, s, ac, ad, G, i int32
	var ae, c, af, ag, ah, ai, aj, ak, j, H, I, al, am, an, k, n int32
	var o, J, ao, ap, aq, t, u, ar, K, v, as, at, d, f, au, av int32
	var L, N, aw, O, P, ax, p, ay, Q, az, R, aA, aB, w, S, T int32
	var U, aC, aD int32
	_, _, _ = X, ae, ay
	x = 0
	g = m.G0
	e = g + -64
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l0
	D = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = D
	E = l0
	F = D
	q = x
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) <= uint32(E) {
		goto c
	}
	h = g + -16
	Z = m.G0
	l = Z - 16
	m.G0 = l
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(ab) <= uint32(aa) {
		s = 0
		goto d
	}
	m.StepsLeft = b - 1
	r = Fn46(m, h, l+8)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		s = r
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(l)+8))
	V = int64(uint64(y) >> 3)
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(V)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = base.I32_wrap_i64(y) & 7
	s = r
d:
	m.G0 = l + 16
	if s == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if ac == 1 {
		goto g
	}
	c = g + -16
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch af {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	case 5:
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = ak
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	H = j
l:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(I) < uint32(H) {
		goto m
	}
n:
	z = q
o:
	al = *(*int32)(unsafe.Add(a, uint32(e)+52))
	am = *(*int32)(unsafe.Add(a, uint32(e)+48))
	E = am
	F = al
	q = z
	goto f
p:
	an = m.G0
	k = an - 16
	m.G0 = k
	n = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	o = g + -28
	*(*int32)(unsafe.Add(a, _consts[0])) = n
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(n)
	*(*int32)(unsafe.Add(a, _consts[2])) = n
	A = *(*int64)(unsafe.Add(a, _consts[3]))
	if base.B2i32(A == 0)|base.B2i32(q != A) != 0 {
		t = 1
		goto e
	}
	J = 0
	*(*int64)(unsafe.Add(a, _consts[3])) = 0
	m.StepsLeft = b - 1
	Fn18375(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if ap == 0 {
		t = J
		goto e
	}
	aq = 1
	*(*uint8)(unsafe.Add(a, _consts[4])) = uint8(aq)
	t = J
e:
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = u
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if ar != 0 {
		goto q
	}
	K = t
r:
	*(*int32)(unsafe.Add(a, _consts[6])) = K
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if v != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = v + u + 8
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	Fn18386(m, o, 13713056, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	d = g + -40
	m.StepsLeft = b - 1
	f = Fn42(m, g+-52, o)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if L < 0 {
		goto u
	}
	N = L
v:
	if N != 0 {
		goto w
	}
x:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if aA < 0 {
		goto y
	}
z:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	B = base.I64_extend_i32_u(S) | base.I64_extend_i32_u(w)<<32
B:
	C = B
C:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U != 0 {
		goto D
	}
E:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(o)+11)))
	if aC < 0 {
		goto F
	}
G:
	m.G0 = e - -64
	m.StepsLeft = b
	return C
c:
	goto p
g:
	ad = m.G0
	G = 16
	i = ad - G
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = b - 1
	ae = Fn46(m, h, i+8)
	a = m.M
	b = m.StepsLeft
	W = *(*int64)(unsafe.Add(a, uint32(i)+8))
	m.G0 = i + G
	z = W
	goto o
k:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	j = aj + 4
	goto a
j:
	m.StepsLeft = b - 1
	Y = Fn40(m, c)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	j = ai + base.I32_wrap_i64(Y)
	goto a
i:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	j = ah + 8
	goto a
h:
	m.StepsLeft = b - 1
	X = Fn40(m, c)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	H = ag
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	goto n
b:
	m.StepsLeft = b
	return 0
q:
	K = 3
	goto r
s:
	base.MemoryCopy(m, u+13713064, int32(22101680), v)
	goto t
u:
	N = av
	goto v
w:
	m.StepsLeft = b - 1
	Fn47(m, d, 1, 2)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	if O < 0 {
		goto H
	}
	P = O
I:
	m.StepsLeft = b - 1
	Fn48(m, d, base.I64_extend_i32_u(P))
	a = m.M
	b = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*int8)(unsafe.Add(a, uint32(f)+11)))
	ay = base.B2i32(p < 0)
	if p < 0 {
		goto J
	}
	Q = f
K:
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if p < 0 {
		goto L
	}
	R = p
M:
	m.StepsLeft = b - 1
	Fn49(m, d, Q, R)
	a = m.M
	b = m.StepsLeft
	goto x
H:
	P = aw
	goto I
J:
	Q = ax
	goto K
L:
	R = az
	goto M
y:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn18598(m, aB)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	if w == 0 {
		B = 0
		goto B
	}
	m.StepsLeft = b - 1
	Fn18598(m, w)
	a = m.M
	b = m.StepsLeft
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	C = 0
	goto C
D:
	m.StepsLeft = b - 1
	Fn18598(m, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto E
F:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn18598(m, aD)
	a = m.M
	b = m.StepsLeft
	goto G
}
func Fn176(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, u, L, l, d, N, O, P, Q, n, R, v, w, r, s, x int32
	var y, S, T, z, o, A, p, B, U, t, C, V, D, E, F, W int32
	var G, q, H, I, X, Y, J, K, Z, e, f, g, h, i, aa, j int32
	var k, ab int32
	c = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u&-2 != 2 {
		goto f
	}
	l = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[7]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto g
	}
	t = d
h:
	C = 1
	if t == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = 3
	f = l
	g = C
	h = V + 16
	i = 0
b:
	m.StepsLeft = b - 1
	Fn673(m, e, g, h, i, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn177(m, l1, l, G, k, j)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn672(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		e = 1
		f = c
		g = c
		h = c
		i = 0
		goto b
	}
c:
	m.StepsLeft = b
	return
d:
	D = l0 - -64
	E = 9
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F != 8 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	G = W
k:
	if u == 2 {
		j = P
		k = c
		goto a
	}
	q = l0 + 80
	H = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch I - 6 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	if I == 1 {
		j = H
		k = c
		goto a
	}
m:
	J = 3
	m.StepsLeft = b - 1
	K = Fn690(m, q, J)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if K != 0 {
		j = K
		k = c
		goto a
	}
	e = E
	f = q
	g = J
	h = c
	i = 35
	goto b
g:
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if d == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if n == d {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if R&1 != 0 {
		goto o
	}
	z = n
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(o == d)
	if o == d {
		p = A
		goto e
	}
	if o != 0 {
		z = o
		goto p
	}
	p = A
e:
	B = p
q:
	if B != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	t = U
	goto h
o:
	v = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if v == 0 {
		goto r
	}
	w = v + 1
	r = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = w - 1
	x = 0
	y = base.B2i32(s != x)
	if s == x {
		p = y
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+288))
	T = *(*int32)(unsafe.Add(a, uint32(S+r)))
	if T != d {
		w = s
		r = r + 4
		goto s
	}
	p = y
	goto e
r:
	B = 0
	goto q
i:
	e = 9
	f = l
	g = C
	h = c
	i = 18
	goto b
j:
	if F == 1 {
		G = 0
		goto k
	}
	e = E
	f = D
	g = 2
	h = c
	i = 19
	goto b
l:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	j = Y
	k = c
	goto a
n:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	j = H
	k = X
	goto a
}
func Fn252(m *base.Module, l0 int32) int32 {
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
	Fn4501(m, 1, 8645640, 0)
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn4501(m, 1, 8472405, 0)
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
	Fn4966(m, c)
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
	e = Fn4964(m, 12)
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
	c = Fn4765(m, J, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	L = Fn4572(m, 13594504, c, d)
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
	Fn18598(m, c)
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
func Fn295(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn290(m, F+base.B2i32(G < c))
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
func Fn673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, H, I, J, K, c, L, q, r, N, s, l, O, P, Q, R int32
	var t, g, S, T, d, U, u, v, V, w, n, W, X, Y, Z, x int32
	var h, aa, ab, e, ac, y, z, ad, A, o, ae, af, ag, ah, B, i int32
	var ai, aj, f, ak, C, D, al, E, p, am, an, ao, ap, F, j, aq int32
	var ar, as, k int32
	switch l0 - 2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 9:
		goto t
	default:
	}
u:
	m.StepsLeft = b
	return
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return
s:
	m.StepsLeft = b - 1
	Fn18820(m, 8465367)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto u
r:
	m.StepsLeft = b - 1
	Fn678(m, l1, l3, l4)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return
q:
	aj = m.G0
	f = aj - 16
	m.G0 = f
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	if ak == 0 {
		goto v
	}
w:
	k = f
	goto b
p:
	ab = m.G0
	e = ab - 16
	m.G0 = e
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	if ac == 0 {
		goto x
	}
y:
	k = e
	goto b
o:
	T = m.G0
	d = T - 16
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	if U == 0 {
		goto z
	}
A:
	k = d
	goto b
n:
	K = m.G0
	c = K - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	if L == 0 {
		goto B
	}
C:
	k = c
	goto b
m:
	m.StepsLeft = b - 1
	Fn677(m, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn676(m, l1, l2, l4)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	Fn675(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn674(m, l1, l2)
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
B:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if q == 10 {
		goto D
	}
	s = l4
	l = q
E:
	switch l {
	case 0:
		t = 8599186
		goto g
	default:
	case 2:
		goto F
	case 3:
		goto G
	case 8:
		goto H
	}
	m.StepsLeft = b - 1
	R = Fn668(m, l)
	a = m.M
	b = m.StepsLeft
	g = R
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn679(m, l1, 8581931, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto C
D:
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	l = N
	goto E
g:
	g = t
	goto c
G:
	t = 8641412
	goto g
F:
	g = 8654103
	goto c
H:
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g = Q + 16
	goto c
z:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if u == 10 {
		goto I
	}
	w = l4
	n = u
J:
	switch n {
	case 0:
		x = 8599186
		goto h
	default:
	case 2:
		goto K
	case 3:
		goto L
	case 8:
		goto M
	}
	m.StepsLeft = b - 1
	Z = Fn668(m, n)
	a = m.M
	b = m.StepsLeft
	h = Z
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	m.StepsLeft = b - 1
	Fn679(m, l1, 8581782, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto A
I:
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	n = V
	goto J
h:
	h = x
	goto d
L:
	x = 8641412
	goto h
K:
	h = 8654103
	goto d
M:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	h = Y + 16
	goto d
x:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if y == 10 {
		goto N
	}
	A = l4
	o = y
O:
	switch o {
	case 0:
		B = 8599186
		goto i
	default:
	case 2:
		goto P
	case 3:
		goto Q
	case 8:
		goto R
	}
	m.StepsLeft = b - 1
	ah = Fn668(m, o)
	a = m.M
	b = m.StepsLeft
	i = ah
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	m.StepsLeft = b - 1
	Fn679(m, l1, 8580161, e)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto y
N:
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	A = z + 8
	o = ad
	goto O
i:
	i = B
	goto e
Q:
	B = 8641412
	goto i
P:
	i = 8654103
	goto e
R:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	i = ag + 16
	goto e
v:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if C == 10 {
		goto S
	}
	E = l4
	p = C
T:
	switch p {
	case 0:
		F = 8599186
		goto j
	default:
	case 2:
		goto U
	case 3:
		goto V
	case 8:
		goto W
	}
	m.StepsLeft = b - 1
	ap = Fn668(m, p)
	a = m.M
	b = m.StepsLeft
	j = ap
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	m.StepsLeft = b - 1
	Fn679(m, l1, 8581744, f)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto w
S:
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	E = D + 8
	p = al
	goto T
j:
	j = F
	goto f
V:
	F = 8641412
	goto j
U:
	j = 8654103
	goto f
W:
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	j = ao + 16
	goto f
}
func Fn904(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, G, q, r, H, s, e, f, t, u, v, I, k, w, g int32
	var d, c, l, J, x, y, z, A, B, K, n, L, o, N, C, h int32
	var D, p, O, E, F, P, Q int32
	_ = O
	i = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i + 1
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0+i))))
	if G == 32 {
		i = j
		goto b
	}
	if j == 1 {
		goto a
	}
	q = 1
	r = l0 + j - q
	m.StepsLeft = a - 1
	H = Fn18585(m, r)
	b = m.M
	a = m.StepsLeft
	s = H + q
	if s == 0 {
		goto a
	}
	base.MemoryCopy(m, l0, r, s)
a:
	e = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(f == 32)|base.B2i32(f == 46) == 0 {
		goto d
	}
	Q = 95
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(Q)
e:
	e = e + 1
	goto c
d:
	if f != 91 {
		goto f
	}
	t = 0
g:
	if t != 0 {
		goto e
	}
	u = 91
	m.StepsLeft = a - 1
	v = Fn18577(m, l0, u)
	b = m.M
	a = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if I == u {
		goto h
	}
	k = 0
i:
	if k != 0 {
		goto j
	}
k:
	m.StepsLeft = a
	return
f:
	t = f
	goto g
h:
	k = v
	goto i
j:
	w = k + 1
	g = w
	d = w
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		P = 0
		*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(P)
		goto k
	}
	c = g
	l = g
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	x = J - 9
	y = 0
	if base.B2i32(23 < uint32(x))|base.B2i32(int32(1)<<(uint(x)%32)&8388627 == y) == y {
		goto n
	}
	A = 93
	m.StepsLeft = a - 1
	B = Fn18577(m, c, A)
	b = m.M
	a = m.StepsLeft
	K = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if K == A {
		goto o
	}
	n = 0
p:
	if n != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	L = Fn18585(m, c)
	b = m.M
	a = m.StepsLeft
	o = L + c
r:
	if c != d {
		goto s
	}
	h = o
t:
	D = h + 1
	p = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	O = base.B2i32(p == 91)
	if p == 91 {
		goto u
	}
	E = 0
v:
	if p == 91 {
		goto w
	}
	F = h
x:
	g = E
	d = F
	goto l
n:
	z = 1
	c = c + z
	l = l + z
	goto m
o:
	n = B
	goto p
q:
	o = n + 1
	goto r
s:
	m.StepsLeft = a - 1
	N = Fn18585(m, c)
	b = m.M
	a = m.StepsLeft
	C = N + 1
	if C != 0 {
		goto y
	}
z:
	h = o + d - l
	goto t
y:
	base.MemoryCopy(m, d, c, C)
	goto z
u:
	E = D
	goto v
w:
	F = D
	goto x
}
func Fn1086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	C = Fn4434(m, l0, l1, l2, l3, l4)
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
	g = 8429252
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
func Fn1406(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, r, l, s, t, u, n, e, f, d, g, v, h, w int32
	var x, i, y, z, A, B, C, D, j, k, E, F, G, o, H, I int32
	var J, K int32
	_, _, _, _ = w, C, F, H
	p = m.G0
	c = p - 192
	m.G0 = c
	if l1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8743710
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn1401(m, 2, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 192
	m.StepsLeft = a
	return
f:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if q != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l0
	o = c - -64
	m.StepsLeft = a - 1
	H = Fn885(m, o, 128, 8510405, c+32)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8736346
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = o
	m.StepsLeft = a - 1
	Fn1401(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l0
	r = *(*int32)(unsafe.Add(b, _consts[11]))
	if r != 0 {
		goto h
	}
	l = 8851645
i:
	m.StepsLeft = a - 1
	Fn1397(m, l, c+48)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if t&4 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	e = u * 24
	f = n
	d = 1
	g = n + 20
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if v == 0 {
		j = d
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h == 0 {
		j = d
		goto d
	}
	if d == 0 {
		goto k
	}
l:
	i = h + 16
	y = *(*int32)(unsafe.Add(b, _consts[11]))
	if y == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	B = Fn18585(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	C = Fn1311(m, i, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	j = 0
d:
	k = 24
	e = e - k
	f = f + k
	d = j
	g = g + k
	goto j
h:
	l = 8949706
	goto i
a:
	m.StepsLeft = a
	return
c:
	E = *(*int32)(unsafe.Add(b, _consts[11]))
	if E != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn1311(m, 8976554, 11)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	w = Fn1311(m, 8951942, 2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto l
m:
	z = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	Fn1410(m, i, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1413(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, x, g, k, l, n, y, o, p, q, r, z, s, t int32
	var u, A, v, B, C, f, d, e, D, w, E, c, F, G, H, I int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto d
	}
	if h == 0 {
		goto b
	}
	g = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == 6 {
		goto e
	}
	l = 1
	if k == l {
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn690(m, g, 1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n != 0 {
		t = n
		goto c
	}
	o = 9
	p = 5
	q = g
	r = l
f:
	m.StepsLeft = b - 1
	Fn673(m, o, r, 0, p, q)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	c = Fn4989(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	I = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(I)
	m.StepsLeft = b
	return
c:
	u = t + 16
	m.StepsLeft = b - 1
	A = Fn18585(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	v = Fn4535(m, 13596072, u, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
	f = 0
h:
	if f == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	d = Fn18585(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn5014(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+w))) = uint8(E)
	m.StepsLeft = b
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == 0 {
		goto b
	}
	t = s
	goto c
d:
	i = 1
	j = 0
	m.StepsLeft = b - 1
	Fn672(m, j, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		o = i
		p = j
		q = 0
		r = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(v)+48))
	f = C
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
j:
	base.MemoryCopy(m, w, f, d)
	goto k
}
func Fn1484(m *base.Module, l0 int32, l1 int32) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	s := m.M
	var aa, aW, ab, aX, ac, H, aY, ad, aZ, ae, af, ag, ah, a0, x, ai int32
	var I, j, y, aj, J, k, z, ak, K, l int32
	var a1, L, N, n, d, al, A, B, am, a, O, an, o, ao, ap, aq float64
	var t, ar, as, P, at, au, av, aw, Q, p, e, ax, C, D, ay, b float64
	var R, az, q, aA, aB, aC, u, aD, aE, S, aF, aG, aH, aI, T, h float64
	var f, aJ, E, F, aK, c, U, aL, r, aM, aN, aO, v, aP, aQ, V float64
	var aR, aS, aT, aU, W, i, w, aV float64
	var G, X, Y, Z int64
	aa = 1
	aW = *(*int32)(unsafe.Add(s, uint32(l0)+28))
	if aW != aa {
		goto p
	}
	H = l0 + 48
	aY = int32(*(*uint8)(unsafe.Add(s, uint32(l0)+56)))
	if aY == 5 {
		goto q
	}
	ad = 1
	m.StepsLeft = g - 1
	L = Fn700(m, H, ad)
	s = m.M
	g = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
	if base.F64_eq(L, L) != 0 {
		N = L
		goto f
	}
	ae = ad
	af = H
	ag = 9
	ah = 20
r:
	m.StepsLeft = g - 1
	Fn673(m, ag, ae, 0, ah, af)
	s = m.M
	g = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	m.StepsLeft = g
	return
f:
	*(*int32)(unsafe.Add(s, uint32(l1)+8)) = 5
	n = base.F64_abs(N)
	G = base.I64_reinterpret_f64(n)
	if 4603122931675955200 <= uint64(G) {
		goto s
	}
	if 4598272728187797504 <= uint64(G) {
		goto t
	}
	if uint64(G) < 4503599627370496 {
		w = n
		goto d
	}
	f = base.F64_mul(n, float64(-2))
	Z = base.I64_reinterpret_f64(f)
	z = base.I32_wrap_i64(int64(uint64(Z)>>32)) & 2147483647
	if 1078159482 <= uint32(z) {
		goto u
	}
	if uint32(z) < 1071001155 {
		goto v
	}
	if 1072734897 < uint32(z) {
		goto g
	}
	if 0 <= Z {
		goto w
	}
	K = -1
	E = float64(-1.9082149292705877e-10)
	F = base.F64_add(f, float64(0.6931471803691238))
h:
	aK = base.F64_sub(F, E)
	c = aK
	l = K
	U = base.F64_sub(base.F64_sub(F, aK), E)
x:
	aL = base.F64_mul(c, float64(0.5))
	r = base.F64_mul(c, aL)
	aM = base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aN = base.F64_sub(float64(3), base.F64_mul(aM, aL))
	aO = base.F64_mul(r, base.F64_div(base.F64_sub(aM, aN), base.F64_sub(float64(6), base.F64_mul(c, aN))))
	if l == 0 {
		goto y
	}
	v = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(aO, U)), U), r)
	switch l + 1 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	}
	aQ = base.F64_reinterpret_i64(base.I64_extend_i32_u(l+1023) << 52)
	if 57 <= uint32(l) {
		goto B
	}
	aS = float64(1)
	aT = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-l) << 52)
	if uint32(l) <= 19 {
		goto C
	}
	aU = base.F64_add(base.F64_sub(c, base.F64_add(v, aT)), aS)
D:
	W = base.F64_mul(aU, aQ)
i:
	i = W
a:
	w = base.F64_div(base.F64_neg(i), base.F64_add(i, float64(2)))
d:
	if base.I64_reinterpret_f64(N) < 0 {
		goto E
	}
	aV = w
F:
	*(*float64)(unsafe.Add(s, uint32(l1))) = aV
	m.StepsLeft = g
	return
p:
	ab = 1
	m.StepsLeft = g - 1
	Fn672(m, ab, ab)
	s = m.M
	g = m.StepsLeft
	aX = m.ExcPending
	if aX == 0 {
		ac = 0
		ae = ac
		af = 0
		ag = aa
		ah = ac
		goto r
	}
e:
	m.StepsLeft = g
	return
q:
	a1 = *(*float64)(unsafe.Add(s, uint32(H)))
	N = a1
	goto f
s:
	if 4626322721511309312 <= uint64(G) {
		goto G
	}
	d = base.F64_add(n, n)
	X = base.I64_reinterpret_f64(d)
	x = base.I32_wrap_i64(int64(uint64(X)>>32)) & 2147483647
	if 1078159482 <= uint32(x) {
		goto H
	}
	if uint32(x) < 1071001155 {
		goto I
	}
	if 1072734897 < uint32(x) {
		goto j
	}
	if 0 <= X {
		goto J
	}
	I = -1
	A = float64(-1.9082149292705877e-10)
	B = base.F64_add(d, float64(0.6931471803691238))
k:
	am = base.F64_sub(B, A)
	a = am
	j = I
	O = base.F64_sub(base.F64_sub(B, am), A)
K:
	an = base.F64_mul(a, float64(0.5))
	o = base.F64_mul(a, an)
	ao = base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	ap = base.F64_sub(float64(3), base.F64_mul(ao, an))
	aq = base.F64_mul(o, base.F64_div(base.F64_sub(ao, ap), base.F64_sub(float64(6), base.F64_mul(a, ap))))
	if j == 0 {
		goto L
	}
	t = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(aq, O)), O), o)
	switch j + 1 {
	case 0:
		goto M
	default:
	case 2:
		goto N
	}
	as = base.F64_reinterpret_i64(base.I64_extend_i32_u(j+1023) << 52)
	if 57 <= uint32(j) {
		goto O
	}
	au = float64(1)
	av = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-j) << 52)
	if uint32(j) <= 19 {
		goto P
	}
	aw = base.F64_add(base.F64_sub(a, base.F64_add(t, av)), au)
Q:
	Q = base.F64_mul(aw, as)
l:
	p = Q
b:
	w = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(p, float64(2))))
	goto d
G:
	w = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), n), float64(1))
	goto d
I:
	if uint32(x) < 1016070144 {
		Q = d
		goto l
	}
	a = d
	j = 0
	O = float64(0)
	goto K
j:
	ai = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), d)))
	al = base.F64_convert_i32_s(ai)
	I = ai
	A = base.F64_mul(al, float64(1.9082149292705877e-10))
	B = base.F64_add(d, base.F64_mul(al, float64(-0.6931471803691238)))
	goto k
H:
	if base.F64_ne(d, d) != 0 {
		Q = d
		goto l
	}
	if X < 0 {
		goto R
	}
	if base.F64_gt(d, float64(709.782712893384)) == 0 {
		goto j
	}
	p = base.F64_mul(d, float64(8.98846567431158e+307))
	goto b
R:
	p = float64(-1)
	goto b
J:
	I = 1
	A = float64(1.9082149292705877e-10)
	B = base.F64_add(d, float64(-0.6931471803691238))
	goto k
L:
	p = base.F64_sub(a, base.F64_sub(base.F64_mul(a, aq), o))
	goto b
N:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto S
	}
	ar = base.F64_sub(a, t)
	p = base.F64_add(base.F64_add(ar, ar), float64(1))
	goto b
M:
	p = base.F64_add(base.F64_mul(base.F64_sub(a, t), float64(0.5)), float64(-0.5))
	goto b
S:
	p = base.F64_mul(base.F64_sub(t, base.F64_add(a, float64(0.5))), float64(-2))
	goto b
O:
	P = base.F64_add(base.F64_sub(a, t), float64(1))
	if j == 1024 {
		goto T
	}
	at = base.F64_mul(P, as)
U:
	p = base.F64_add(at, float64(-1))
	goto b
T:
	at = base.F64_mul(base.F64_add(P, P), float64(8.98846567431158e+307))
	goto U
P:
	aw = base.F64_add(base.F64_sub(au, av), base.F64_sub(a, t))
	goto Q
t:
	e = base.F64_add(n, n)
	Y = base.I64_reinterpret_f64(e)
	y = base.I32_wrap_i64(int64(uint64(Y)>>32)) & 2147483647
	if 1078159482 <= uint32(y) {
		goto V
	}
	if uint32(y) < 1071001155 {
		goto W
	}
	if 1072734897 < uint32(y) {
		goto m
	}
	if 0 <= Y {
		goto X
	}
	J = -1
	C = float64(-1.9082149292705877e-10)
	D = base.F64_add(e, float64(0.6931471803691238))
n:
	ay = base.F64_sub(D, C)
	b = ay
	k = J
	R = base.F64_sub(base.F64_sub(D, ay), C)
Y:
	az = base.F64_mul(b, float64(0.5))
	q = base.F64_mul(b, az)
	aA = base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aB = base.F64_sub(float64(3), base.F64_mul(aA, az))
	aC = base.F64_mul(q, base.F64_div(base.F64_sub(aA, aB), base.F64_sub(float64(6), base.F64_mul(b, aB))))
	if k == 0 {
		goto Z
	}
	u = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(aC, R)), R), q)
	switch k + 1 {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	}
	aE = base.F64_reinterpret_i64(base.I64_extend_i32_u(k+1023) << 52)
	if 57 <= uint32(k) {
		goto ac
	}
	aG = float64(1)
	aH = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-k) << 52)
	if uint32(k) <= 19 {
		goto ad
	}
	aI = base.F64_add(base.F64_sub(b, base.F64_add(u, aH)), aG)
ae:
	T = base.F64_mul(aI, aE)
o:
	h = T
c:
	w = base.F64_div(h, base.F64_add(h, float64(2)))
	goto d
W:
	if uint32(y) < 1016070144 {
		T = e
		goto o
	}
	b = e
	k = 0
	R = float64(0)
	goto Y
m:
	aj = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(e, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), e)))
	ax = base.F64_convert_i32_s(aj)
	J = aj
	C = base.F64_mul(ax, float64(1.9082149292705877e-10))
	D = base.F64_add(e, base.F64_mul(ax, float64(-0.6931471803691238)))
	goto n
V:
	if base.F64_ne(e, e) != 0 {
		T = e
		goto o
	}
	if Y < 0 {
		goto af
	}
	if base.F64_gt(e, float64(709.782712893384)) == 0 {
		goto m
	}
	h = base.F64_mul(e, float64(8.98846567431158e+307))
	goto c
af:
	h = float64(-1)
	goto c
X:
	J = 1
	C = float64(1.9082149292705877e-10)
	D = base.F64_add(e, float64(-0.6931471803691238))
	goto n
Z:
	h = base.F64_sub(b, base.F64_sub(base.F64_mul(b, aC), q))
	goto c
ab:
	if base.F64_lt(b, float64(-0.25)) != 0 {
		goto ag
	}
	aD = base.F64_sub(b, u)
	h = base.F64_add(base.F64_add(aD, aD), float64(1))
	goto c
aa:
	h = base.F64_add(base.F64_mul(base.F64_sub(b, u), float64(0.5)), float64(-0.5))
	goto c
ag:
	h = base.F64_mul(base.F64_sub(u, base.F64_add(b, float64(0.5))), float64(-2))
	goto c
ac:
	S = base.F64_add(base.F64_sub(b, u), float64(1))
	if k == 1024 {
		goto ah
	}
	aF = base.F64_mul(S, aE)
ai:
	h = base.F64_add(aF, float64(-1))
	goto c
ah:
	aF = base.F64_mul(base.F64_add(S, S), float64(8.98846567431158e+307))
	goto ai
ad:
	aI = base.F64_add(base.F64_sub(aG, aH), base.F64_sub(b, u))
	goto ae
v:
	if uint32(z) < 1016070144 {
		W = f
		goto i
	}
	c = f
	l = 0
	U = float64(0)
	goto x
g:
	ak = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(f, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), f)))
	aJ = base.F64_convert_i32_s(ak)
	K = ak
	E = base.F64_mul(aJ, float64(1.9082149292705877e-10))
	F = base.F64_add(f, base.F64_mul(aJ, float64(-0.6931471803691238)))
	goto h
u:
	if base.F64_ne(f, f) != 0 {
		W = f
		goto i
	}
	if Z < 0 {
		goto aj
	}
	if base.F64_gt(f, float64(709.782712893384)) == 0 {
		goto g
	}
	i = base.F64_mul(f, float64(8.98846567431158e+307))
	goto a
aj:
	i = float64(-1)
	goto a
w:
	K = 1
	E = float64(1.9082149292705877e-10)
	F = base.F64_add(f, float64(-0.6931471803691238))
	goto h
y:
	i = base.F64_sub(c, base.F64_sub(base.F64_mul(c, aO), r))
	goto a
A:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto ak
	}
	aP = base.F64_sub(c, v)
	i = base.F64_add(base.F64_add(aP, aP), float64(1))
	goto a
z:
	i = base.F64_add(base.F64_mul(base.F64_sub(c, v), float64(0.5)), float64(-0.5))
	goto a
ak:
	i = base.F64_mul(base.F64_sub(v, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
B:
	V = base.F64_add(base.F64_sub(c, v), float64(1))
	if l == 1024 {
		goto al
	}
	aR = base.F64_mul(V, aQ)
am:
	i = base.F64_add(aR, float64(-1))
	goto a
al:
	aR = base.F64_mul(base.F64_add(V, V), float64(8.98846567431158e+307))
	goto am
C:
	aU = base.F64_add(base.F64_sub(aS, aT), base.F64_sub(c, v))
	goto D
E:
	aV = base.F64_neg(w)
	goto F
}
func Fn1622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	v = *(*int32)(unsafe.Add(a, _consts[14]))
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
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[15])))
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
	f = Fn5017(m, b, 1, 24)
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
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	g = A
	goto d
j:
	u = 6
	goto k
}
func Fn1624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, d, s, g, t, u, v, j, w, e, k, x, y, f, h int32
	var z, A, B, C, D, l, E, F, i, n, G, H, I, o, p, J int32
	var K, L, q, N int32
	r = m.G0
	c = r - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s == 6 {
		f = l1
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	if g&65280 != 0 {
		goto f
	}
	j = g
g:
	if j&255 == 6 {
		goto h
	}
	e = c + 16
	m.StepsLeft = b - 1
	k = Fn703(m, e, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if k != 0 {
		f = e
		h = k
		goto b
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	q = e
i:
	m.StepsLeft = b - 1
	Fn4682(m, q)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if z == 4 {
		goto k
	}
	m.StepsLeft = b - 1
	B = Fn698(m, l2, c+12, 2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn678(m, 2, 0, l2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	if f != c+16 {
		goto j
	}
	q = f
	goto i
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	j = v
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = c + 16
	h = w
	goto b
a:
	m.StepsLeft = b
	return
c:
	l = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch E - l {
	case 0:
		i = 0
		n = l
		goto e
	default:
	case 3:
		goto l
	}
	m.StepsLeft = b - 1
	G = Fn698(m, l3, c+8, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = I
	p = 0
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1622(m, l0, h, J, p, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
k:
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	goto c
m:
	m.StepsLeft = b - 1
	Fn678(m, 3, 1, l3)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	o = i
	p = n
	goto n
l:
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = F
	n = 0
	goto e
}
func Fn1681(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, E, o, F, g, G, H, p, q, I, r, s, t, u, J int32
	var h, v, e, K, w, i, c, j, k, f, x, L, y, z, A, B int32
	var C, N, d, O, P, Q, D int32
	l = 0
	n = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != n {
		goto c
	}
	g = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto d
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn690(m, g, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q != 0 {
		h = q
		goto b
	}
	r = g
	s = 9
	t = p
	u = 4
e:
	m.StepsLeft = b - 1
	Fn673(m, s, t, 0, u, r)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	e = Fn5017(m, v, 2, 24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = 16
	i = e + w
	c = 0
	j = v
	k = h + w
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j != 0 {
		goto g
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(N)
	m.StepsLeft = b - 1
	d = Fn5019(m, e, 1, c, 24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P & -513
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q&64 != 0 {
		goto h
	}
	D = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	m.StepsLeft = b
	return
c:
	o = 1
	m.StepsLeft = b - 1
	Fn672(m, o, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	h = H
	goto b
g:
	f = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= f {
		goto j
	}
	x = 192
	L = int32(uint32(f&x)>>6) | x
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(L)
	y = f & 191
	z = 2
	A = c + 1
k:
	*(*uint8)(unsafe.Add(a, uint32(A+i))) = uint8(y)
	B = c + z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	C = 1
	c = B
	j = j - C
	k = k + C
	goto f
j:
	y = f
	z = 1
	A = c
	goto k
h:
	D = 6
	goto i
}
func Fn1702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, x, f, g, y, c, o, p, q, r, i, z, A, B, h, C int32
	var s, j, D, k, l, t, u, n, E, F, G, v, H, w, I, J int32
	var K, d int32
	var L, N, O int64
	e = 0
	x = m.G0
	f = x - 16
	m.G0 = f
	L = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = L
	g = l2 - l1
	y = m.G0
	c = y - 32
	m.G0 = c
	o = f + 8
	p = *(*int32)(unsafe.Add(b, uint32(o)+4))
	q = *(*int32)(unsafe.Add(b, uint32(o)))
	r = e
	i = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, c+16, p)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(b, _consts[10]))
	if B != 0 {
		d = e
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(c)+16))
	h = int32(int64(base.I32_wrap_i64(N)<<(uint(i<<3)%32)) | int64(r))
	C = *(*int32)(unsafe.Add(b, uint32(c)+24))
	s = C + i
	if uint32(s) < 4 {
		r = h
		i = s
		goto c
	}
	if g == -1 {
		goto d
	}
	j = g + 1
	if j&g == 0 {
		goto e
	}
	D = base.I32_rem_u_s(int32(-1), j)
	k = h
	l = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(-2-D) < uint32(k) {
		goto g
	}
	I = base.I32_rem_u_s(k, j)
	d = I
a:
	m.G0 = c + 32
	m.G0 = f + 16
	m.StepsLeft = a
	return l1 + d
b:
	m.StepsLeft = a
	return 0
d:
	d = h
	goto a
e:
	d = h & g
	goto a
h:
	*(*int32)(unsafe.Add(b, uint32(c))) = 50
	J = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	Fn4505(m, J, 8463540, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	d = e
	goto a
g:
	if l == 50 {
		goto h
	}
	t = 0
	u = t
	n = t
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(q)+4))
	m.StepsLeft = a - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, c+16, p)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(b, _consts[10]))
	if G != 0 {
		d = e
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(c)+16))
	v = int32(int64(base.I32_wrap_i64(O)<<(uint(n<<3)%32)) | int64(u))
	H = *(*int32)(unsafe.Add(b, uint32(c)+24))
	w = H + n
	if uint32(w) < 4 {
		u = v
		n = w
		goto i
	}
	k = v
	l = l + 1
	goto f
}
func Fn1920(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, c, p, q, d, g, r, s, G, h, H, I, e, t, i, u int32
	var v, J, j, f, w, k, x, l, K, n, L, N, y, O, o, z int32
	var A, B, P, C, D, Q, E, R int32
	_ = L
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
	L = Fn5047(m, l0, n, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	O = *(*int32)(unsafe.Add(b, uint32(y)+12))
	o = y
	z = n
	A = O
g:
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = z
	B = o + A
	P = 14963
	*(*uint16)(unsafe.Add(b, uint32(B)+16)) = uint16(P)
	C = B + 18
	if f != 0 {
		goto h
	}
i:
	D = C + f
	Q = 8762
	*(*uint16)(unsafe.Add(b, uint32(D))) = uint16(Q)
	E = D + 2
	if l2 != 0 {
		goto j
	}
k:
	R = 15138
	*(*uint16)(unsafe.Add(b, uint32(E+l2))) = uint16(R)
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
func Fn1932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = 8542940
	s = 0
	G = int32(*(*int8)(unsafe.Add(b, _consts[17])))
	m.StepsLeft = a - 1
	H = Fn18571(m, 8768941, G, 4)
	b = m.M
	a = m.StepsLeft
	if H == s {
		goto e
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[17])))
	I = base.B2i32(e == 114)
	if e == 114 {
		goto f
	}
	t = 268435456
g:
	m.StepsLeft = a - 1
	J = Fn18576(m, i, 43)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		goto h
	}
	j = t
i:
	m.StepsLeft = a - 1
	K = Fn18576(m, i, 120)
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
	v = Fn18422(m, l0, n+12, 30490332, 30490336, 1)
	b = m.M
	a = m.StepsLeft
	w = -1
	if v == w {
		goto p
	}
	N = *(*int32)(unsafe.Add(b, _consts[18]))
	m.StepsLeft = a - 1
	O = Fn18417(m, v, N, u|base.B2i32(e == 97))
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
	x = Fn18523(m, f, i)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		o = x
		goto d
	}
	m.StepsLeft = a - 1
	P = Fn18407(m, f)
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
	Fn547(m, c+72, p, l0)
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
	U = Fn4992(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = 636
	q = U
u:
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a - 1
	Fn4539(m, q, 0, y, l2)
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
	Z = Fn5006(m, 131072)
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
	Fn4539(m, B, 8, A, l2)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn1441(m, c+72, l2, 1, 637, c+16)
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
	Fn4966(m, d)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4598(m, B)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn556(m, c+72)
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
	*(*int32)(unsafe.Add(b, _consts[19])) = 28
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
	*(*int32)(unsafe.Add(b, _consts[19])) = 44
	f = w
	goto q
s:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn4499(m, 32, 8631301, c)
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
	S = Fn4964(m, 44)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = 635
	q = S
	goto u
v:
	m.StepsLeft = a - 1
	X = Fn4964(m, 131072)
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
	Fn18598(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn1974(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, k, n, 0, j, l)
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
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	o = Fn84(m, A, 8701589, B)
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
	d = Fn1381(m, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	m.StepsLeft = b - 1
	F = Fn82(m, d, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	H = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	I = Fn719(m, l1, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn790(m, K, q, 8451393, 6, c)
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
	Fn797(m, O, s, 8772219, 4, P, Q)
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
	Fn794(m, S, t, 8586051, 7, T)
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
	Fn794(m, V, u, 8614616, 10, W)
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
	Fn672(m, f, f)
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
func Fn2133(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var n, r, f, s, a, h, t, i, u, j, v, w, d, o, k, x int32
	var y, z, A, B, e, p, q, g int32
	var C, l int64
	n = 0
	r = m.G0
	f = r - 80
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = l0
	s = m.G0
	a = s - 48
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = 0
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 738
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 737
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 12
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = n
	m.StepsLeft = c - 1
	h = Fn2113(m, n, a, -1, a+24, a+28)
	b = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if h == 0 {
		goto f
	}
	if uint32(h) < 3 {
		g = 1
		goto c
	}
	e = h
a:
	p = 3
	if e == p {
		goto g
	}
	q = p
h:
	g = q
c:
	m.G0 = a + 48
	m.G0 = f + 80
	m.StepsLeft = c
	return base.B2i32(g == 0)
i:
	g = 1
	goto c
b:
	m.StepsLeft = c
	return 0
f:
	i = 4
	u = *(*int32)(unsafe.Add(b, uint32(a)+32))
	if u != 1887007846 {
		e = i
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+44))
	if uint32(j) < 8 {
		e = i
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+16))
	v = *(*int32)(unsafe.Add(b, uint32(a)))
	w = *(*int32)(unsafe.Add(b, uint32(a)+4))
	d = 0
	l = C + 4
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = d + 4
	if uint32(j) < uint32(o) {
		e = i
		goto a
	}
	m.StepsLeft = c - 1
	k = m.T0[w].(func(*base.Module, int32, int32) int32)(m, v, 4)
	b = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	if d == 4 {
		goto d
	}
	y = *(*int32)(unsafe.Add(b, uint32(k)))
	if y == 1718187617 {
		goto e
	}
	z = *(*int32)(unsafe.Add(b, uint32(k)))
	if z == 1936291425 {
		goto e
	}
	if uint32(d) <= 128 {
		goto d
	}
	e = 3
	goto a
k:
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	m.StepsLeft = c - 1
	A = Fn2114(m, a, j-d-4)
	b = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	g = base.B2i32(A != 0)
	goto c
e:
	goto k
d:
	d = o
	l = l + 4
	goto j
g:
	q = 2
	goto h
}
func Fn2193(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, f, c, A, B, C, D, E, F, d, G, H, I, J, q, K int32
	var L, N, O, r, i, e, s, P, Q, j, k, R, t, l, u, g int32
	var h, S, v, T, U, w, n, x, o, y, V, W, X, Y, Z, z int32
	var aa, ab int32
	_ = P
	p = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f + -4
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f + -8
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f + -12
	m.StepsLeft = b - 1
	B = Fn710(m, A, 8596238, f+-32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if E&268435539 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	d = Fn5022(m, 1, 20)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 9638028
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I & 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d
	J = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	q = Fn82(m, d, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	N = Fn3187(m, L, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[24]))
	if r != 0 {
		goto i
	}
	i = 13685852
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if s == 0 {
		goto k
	}
	j = s
l:
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = *(*int32)(unsafe.Add(a, uint32(k+(R|j)<<2)))
	if t == -1 {
		goto c
	}
	l = t + k
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u == e {
		o = l
		goto d
	}
	g = l
	h = u
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(S != j) != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != T {
		goto e
	}
	m.StepsLeft = b - 1
	U = Fn18572(m, h+16, e+16, v)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		o = g
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w == -1 {
		goto c
	}
	n = w + k
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != e {
		g = n
		h = x
		goto m
	}
	o = n
d:
	y = o
n:
	if y != 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	z = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z + z
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + z
	m.StepsLeft = b - 1
	Fn3092(m, d, 0, 8, 2, 1, 45, 8898477, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	m.StepsLeft = b - 1
	Fn78(m, q)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8472510, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	goto b
i:
	i = r
	goto j
k:
	m.StepsLeft = b - 1
	P = Fn4520(m, e)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = Q
	goto l
c:
	y = 0
	goto n
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V + 16
	m.StepsLeft = b - 1
	Fn3092(m, d, 0, 8, 2, 1, 45, 8902100, f+-48)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4990(m)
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
	J = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	t = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = t
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	v = Fn3242(m, u, c, d+16, h, h)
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
	Fn4966(m, c)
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
	F = Fn4703(m, k)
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
	Fn4682(m, k)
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
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 16
	m.StepsLeft = b - 1
	Fn3093(m, l0, 0, 2, 1, 39, 8944377, d)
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
	Fn4682(m, d+16)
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
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[27]))) = uint8(p)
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
func Fn2251(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, l2, k)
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
	p = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32, int32))(m, l2, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto r
h:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, l2, f)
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
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, l2, d)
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
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, l2, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = x
	goto s
t:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, l2, g)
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
	E = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, l2, h)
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
	H = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, l2, i)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	e := m.M
	var a, g, b, h, i, j, f, c int32
	a = 0
	if base.B2i32(l0 == a)|base.B2i32(l1 == a) != 0 {
		c = a
		goto a
	}
	if l2 == 1 {
		goto c
	}
d:
	b = l0
e:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(l1) <= uint32(b) {
		goto f
	}
	h = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	switch h - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		f = b
		goto b
	default:
		c = a
	case 4:
		goto g
	}
a:
	m.StepsLeft = d
	return c
c:
	if uint32(l1) <= uint32(l0) {
		c = a
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if g != 47 {
		c = a
		goto a
	}
	goto d
f:
	c = 1
	goto a
b:
	b = f + 1
	goto e
g:
	if l1-b < 3 {
		c = a
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(b)+1)))
	switch i - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		c = a
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(e, uint32(b)+2)))
	switch j - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		f = b + 2
		goto b
	default:
		c = a
		goto a
	}
}
func Fn2343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, o, p, q, z, A, B, i, r, C, j, s, h, e, D int32
	var E, t, d, F, G, u, f, k, g, v, H, w, l, x, n, I int32
	var J, K, L int32
	m.StepsLeft = b - 1
	c = Fn2313(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+72))
	p = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if p != 0 {
		goto e
	}
	if o != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return -1
e:
	if o == 0 {
		goto g
	}
	j = 1
	s = p
h:
	h = j
	e = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn5014(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if j != 0 {
		goto k
	}
	u = d + 16
l:
	f = u
	k = c + 48
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	l = H - w
	if l != 0 {
		goto n
	}
o:
	x = g + 8
	n = f + l
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I == 0 {
		f = n
		k = x
		goto b
	}
	J = 47
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(J)
	f = n + 1
	k = x
	goto b
g:
	if c == 0 {
		goto p
	}
	q = 1
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z != 0 {
		i = q
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A != 0 {
		i = q
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = base.B2i32(B != 0)
c:
	r = i
q:
	C = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j = base.B2i32(r != 0)
	s = C
	goto h
p:
	r = 0
	goto q
k:
	G = 47
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(G)
	u = d + 17
	goto l
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = h + D - E + base.B2i32(t != 0)
	e = t
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(v)
	m.StepsLeft = b
	return v
n:
	base.MemoryCopy(m, f, w, l)
	goto o
f:
	K = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	m.StepsLeft = b
	return 0
}
func Fn2560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, g, h, i, e, j, t, k, u, c, v, w, l, n, o, p int32
	var x, y, d, z, A, B, C, D, E, F, f, G, q int32
	var H, r, I, J, K, L, N int64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s == 6 {
		goto c
	}
	e = 8993003
	j = 0
d:
	m.StepsLeft = b - 1
	Fn2621(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	u = m.G0
	c = u - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(k)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if v != 0 {
		f = k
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
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	if e != 0 {
		goto e
	}
	n = c + 3
f:
	if e != 0 {
		goto g
	}
	o = 0
h:
	m.StepsLeft = b - 1
	p = Fn2629(m, l0, l, n, o, 12, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 13683928 {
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
	m.StepsLeft = b - 1
	Fn2626(m, c+24, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
m:
	f = 0
b:
	m.G0 = c + 48
	if f != 0 {
		goto n
	}
	q = 0
o:
	m.StepsLeft = b
	return q
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto p
	}
	i = 8993003
q:
	e = i
	j = h
	goto d
p:
	i = g + 16
	goto q
a:
	m.StepsLeft = b
	return 0
e:
	n = e
	goto f
g:
	o = j
	goto h
i:
	m.StepsLeft = b - 1
	Fn2622(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	Fn2626(m, d, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	J = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	f = p
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	L = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = N
	goto m
n:
	m.StepsLeft = b - 1
	Fn2671(m, l2, 8421756)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = -1
	goto o
}
func Fn2901(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, A, d, o, B, p, C, f, D, q, r, E, F, h, s, G int32
	var i, H, j, k, l, n, I, J, K, c, t, u, v, w, x, L int32
	var N, O, P, y, Q, e, R, z, S int32
	g = 0
	A = m.G0
	d = A - 4112
	m.G0 = d
	o = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != o {
		goto d
	}
	f = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 6 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	h = F
f:
	s = 16
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = h + s
	m.StepsLeft = b - 1
	H = Fn18585(m, i)
	a = m.M
	b = m.StepsLeft
	if G == H {
		goto g
	}
	j = 9
	k = f
	l = 1
	n = s
c:
	m.StepsLeft = b - 1
	Fn673(m, j, l, 0, n, k)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = d + 4112
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	J = Fn1429(m, i)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	c = Fn18430(m, i, d+16, 4095)
	a = m.M
	b = m.StepsLeft
	if c == -1 {
		goto i
	}
	y = d + 16
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(y+c))) = uint8(Q)
	m.StepsLeft = b - 1
	e = Fn5014(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	z = e + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(c+z))) = uint8(S)
	goto b
d:
	p = 1
	m.StepsLeft = b - 1
	Fn672(m, p, p)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		j = o
		k = g
		l = g
		n = g
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	q = 1
	m.StepsLeft = b - 1
	r = Fn690(m, f, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r != 0 {
		h = r
		goto f
	}
	j = 9
	k = f
	l = q
	n = 16
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	t = *(*int32)(unsafe.Add(a, _consts[19]))
	u = *(*int32)(unsafe.Add(a, _consts[29]))
	if u == 0 {
		goto l
	}
	w = u
m:
	if uint32(t) <= 76 {
		goto n
	}
	x = 0
o:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[30]))))
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	O = Fn18481(m, L+12303128, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	m.StepsLeft = b - 1
	Fn18325(m, 0, 2, 8515931, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	v = 30490640
	*(*int32)(unsafe.Add(a, _consts[29])) = v
	w = v
	goto m
n:
	x = t
	goto o
j:
	base.MemoryCopy(m, z, y, c)
	goto k
}
func Fn2902(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, K, d, r, L, s, N, f, O, t, u, P, v, Q, g, w int32
	var x, R, k, l, n, o, S, e, y, T, z, c, U, A, p, q int32
	var B, C, V, h, D, W, i, E, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, F, G, H, I, J, ag, ah, ai, aj, ak, al int32
	var am int64
	j = 0
	K = m.G0
	d = K - 160
	m.G0 = d
	base.MemoryFill(m, d+16, j, int32(144))
	r = 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if L != r {
		goto f
	}
	f = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O != 6 {
		goto g
	}
	v = *(*int32)(unsafe.Add(b, uint32(f)))
	if v != 0 {
		g = v
		goto e
	}
	Q = *(*int32)(unsafe.Add(b, 12))
	e = Q
	y = 0
h:
	if e == 0 {
		goto i
	}
	z = y + 16
	m.StepsLeft = a - 1
	c = Fn5024(m, z, e)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = 0
	if e == A {
		goto b
	}
	p = c + e
	q = A
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = q + (p - 1)
	if uint32(B) < uint32(c) {
		goto k
	}
	C = q - 1
	V = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if V == 47 {
		q = C
		goto j
	}
	h = C
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = h + p
	if uint32(c) <= uint32(D) {
		goto m
	}
	Y = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(Y)
b:
	m.StepsLeft = a - 1
	ac = Fn1429(m, c)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	af = Fn18774(m, z, d+16, 1)
	b = m.M
	a = m.StepsLeft
	if af == -1 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	am = *(*int64)(unsafe.Add(b, uint32(d)+16))
	*(*uint32)(unsafe.Add(b, uint32(l1))) = uint32(am)
c:
	m.G0 = d + 160
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn673(m, l, k, 0, o, n)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
f:
	s = 1
	m.StepsLeft = a - 1
	Fn672(m, s, s)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		k = 0
		l = r
		n = j
		o = j
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	w = 16
	x = *(*int32)(unsafe.Add(b, uint32(g)+12))
	m.StepsLeft = a - 1
	R = Fn18585(m, g+w)
	b = m.M
	a = m.StepsLeft
	if x == R {
		e = x
		y = g
		goto h
	}
	k = 1
	l = 9
	n = f
	o = w
	goto d
g:
	t = 1
	m.StepsLeft = a - 1
	u = Fn690(m, f, t)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u != 0 {
		g = u
		goto e
	}
	k = t
	l = 9
	n = f
	o = 16
	goto d
i:
	m.StepsLeft = a - 1
	Fn685(m, 1)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
k:
	ab = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(ab)
	goto b
p:
	aa = 0
	*(*uint8)(unsafe.Add(b, uint32(c+(e+i)+1))) = uint8(aa)
	goto b
q:
	Z = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(Z)
	goto b
m:
	W = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if W != 47 {
		h = h - 1
		goto l
	}
	i = h
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = i + p
	if uint32(E) < uint32(c) {
		goto q
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if X != 47 {
		goto p
	}
	i = i - 1
	goto r
n:
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
o:
	F = *(*int32)(unsafe.Add(b, _consts[19]))
	G = *(*int32)(unsafe.Add(b, _consts[29]))
	if G == 0 {
		goto s
	}
	I = G
t:
	if uint32(F) <= 76 {
		goto u
	}
	J = 0
v:
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(J<<1)+uint32(_consts[30]))))
	ah = *(*int32)(unsafe.Add(b, uint32(I)+20))
	m.StepsLeft = a - 1
	ai = Fn18481(m, ag+12303128, ah)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = ai
	m.StepsLeft = a - 1
	Fn18325(m, 0, 2, 8515931, d)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, c)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = -1
	goto c
s:
	H = 30490640
	*(*int32)(unsafe.Add(b, _consts[29])) = H
	I = H
	goto t
u:
	J = F
	goto v
}
func Fn2931(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn4543(m, E)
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
	Fn4682(m, l0)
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
	N = *(*int32)(unsafe.Add(a, _consts[31]))
	O = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	x = Fn86(m, i, 8596055, N, O)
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
	Q = Fn908(m, x, 536870915, f+12, 1)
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
	W = Fn4572(m, k, h, i)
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
	U = Fn4588(m, k, t, i)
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
func Fn2939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, b, l, d, e, t, n, u, o, f, v, g, p, w, h, x int32
	var y, i, z, A, j, B, C, k, D, E, q, F, r, G, H int32
	s = m.G0
	b = s - 96
	m.G0 = b
	l = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if l3 != 0 {
		goto d
	}
	o = 1
e:
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if w&f == 0 {
		j = p
		goto b
	}
	m.StepsLeft = c - 1
	h = Fn4999(m)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, h, y, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if z&64 != 0 {
		j = h
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
	j = h
b:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	k = 0
	m.StepsLeft = c - 1
	Fn3240(m, j, B, C, k, 6, b, k, k)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if E == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	r = F - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Fn4966(m, G)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	d = Fn18585(m, l3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	e = Fn5014(m, d&-8+24)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto f
	}
g:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	o = 262
	goto e
a:
	m.StepsLeft = c
	return
f:
	base.MemoryCopy(m, n, l3, d)
	goto g
}
func Fn2973(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, ct, d, ay, cu, az, cv, B, cw, aA, aB, cx, cy, C, aC, cz int32
	var j, cA, V, W, X, Y, cB, aD, aE, aF, cC, Z, aG, aH, cD, aI int32
	var aJ, f, cE, i, aK, aa, aL, cF, aM, D, r, aN, cG, ab, aO, aP int32
	var aQ, E, cH, aR, aS, ac, aT, cI, aU, F, s, aV, cJ, ad, aW, aX int32
	var aY, G, cK, aZ, a0, ae, a1, cL, a2, H, t, a3, cM, af, a4, a5 int32
	var a6, I, cN, a7, a8, ag, a9, cO, ba, J, u, bb, cP, ah, bc, bd int32
	var be, cQ, bf, cR, bg, h, k, l, ai, bh, bi, bj, bk, aj, bl, bm int32
	var bn, ak, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, K, L, al, am, an, bD, bE, cS, o, p, v, ao, bF, ap, bG int32
	var bH, bI, bJ, bK, bL, e, cT, bM, cU, bN, cV, bO, cW, bP, cX, bQ int32
	var cY, bR, cZ, bS, c0, c1, bT, bU, bV, g, bW, aq, bX, c2, bY, N int32
	var w, bZ, c3, ar, b0, b1, b2, O, c4, b3, b4, as, b5, c5, b6, P int32
	var x, b7, c6, at, b8, b9, ca, Q, c7, cb, cc, au, cd, c8, ce, R int32
	var y, cf, c9, av, cg, ch, ci, S, da, cj, ck, aw, cl, db, cm, T int32
	var z, cn, dc, ax, co, cp, cq, dd, b, n, q, A, de, cr, df int32
	var cs int64
	_, _, _, _, _, _, _, _ = cG, cJ, cM, cP, c3, c6, c9, dc
	U = 0
	ct = m.G0
	d = ct - 32
	m.G0 = d
	ay = 1
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cu != ay {
		goto k
	}
	B = l0 + 48
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cw != 6 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(B)))
	C = cy
m:
	aC = 16
	cz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	j = C + aC
	m.StepsLeft = c - 1
	cA = Fn18585(m, j)
	a = m.M
	c = m.StepsLeft
	if cz == cA {
		goto n
	}
	V = 9
	W = B
	X = 1
	Y = aC
h:
	m.StepsLeft = c - 1
	Fn673(m, V, X, 0, Y, W)
	a = m.M
	c = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto d
	}
e:
	m.G0 = d + 32
	m.StepsLeft = c
	return
n:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aD)
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(d))) = cs
	aE = 58
	m.StepsLeft = c - 1
	aF = Fn18577(m, j, aE)
	a = m.M
	c = m.StepsLeft
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cC == aE {
		goto o
	}
	Z = aD
p:
	if Z != 0 {
		goto q
	}
	aG = 46
	m.StepsLeft = c - 1
	aH = Fn18577(m, j, aG)
	a = m.M
	c = m.StepsLeft
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cD == aG {
		goto r
	}
	aI = 0
s:
	if aI == 0 {
		goto t
	}
	aJ = 1
u:
	f = 0
	cE = m.G0
	i = cE - 16
	switch aJ - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 5
	n = -1
b:
	if n <= 0 {
		goto x
	}
	if Z != 0 {
		goto y
	}
	q = 4
z:
	m.StepsLeft = c - 1
	A = Fn5014(m, q&16+24)
	a = m.M
	c = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	cr = A + 16
	if q != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(q+cr))) = uint8(df)
	goto e
k:
	az = 1
	m.StepsLeft = c - 1
	Fn672(m, az, az)
	a = m.M
	c = m.StepsLeft
	cv = m.ExcPending
	if cv == 0 {
		V = ay
		W = U
		X = U
		Y = U
		goto h
	}
d:
	m.StepsLeft = c
	return
l:
	aA = 1
	m.StepsLeft = c - 1
	aB = Fn690(m, B, aA)
	a = m.M
	c = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto d
	}
	if aB != 0 {
		C = aB
		goto m
	}
	V = 9
	W = B
	X = aA
	Y = 16
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
o:
	Z = aF
	goto p
q:
	aJ = 2
	goto u
r:
	aI = aH
	goto s
a:
	n = b
	goto b
w:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bf == 58 {
		goto C
	}
	bg = j
D:
	h = 0
	k = bg
	l = -1
	ai = bf
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bh = 0
	if base.B2i32(ai&255 == 58)&base.B2i32(l < bh) == bh {
		goto F
	}
	ak = 1
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<(uint(ak)%32)))) = uint16(bo)
	bp = k + ak
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bq == bo {
		goto G
	}
	if h != 7 {
		bT = bp
		bU = h
		bV = bq
		goto i
	}
H:
	n = 0
	goto b
v:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	aa = aK - 48
	if 9 < uint32(aa) {
		b = f
		goto a
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	if 9 < uint32(aL-48) {
		goto I
	}
	if aK == 48 {
		b = f
		goto a
	}
	cF = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	aM = 48
	D = cF - aM
	r = 10
	aN = aa*r + aL - aM
	cG = base.B2i32(uint32(D) < uint32(r))
	if uint32(D) < uint32(r) {
		goto J
	}
	ab = aN
K:
	if 255 < uint32(ab) {
		b = f
		goto a
	}
	if uint32(D) < uint32(r) {
		goto L
	}
	aO = 2
M:
	aP = ab
	aQ = aO
N:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aP)
	E = j + aQ
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cH != 46 {
		b = f
		goto a
	}
	aR = E + 1
	aS = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	ac = aS - 48
	if 9 < uint32(ac) {
		b = f
		goto a
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(E)+2)))
	if 9 < uint32(aT-48) {
		goto O
	}
	if aS == 48 {
		b = f
		goto a
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(E)+3)))
	aU = 48
	F = cI - aU
	s = 10
	aV = ac*s + aT - aU
	cJ = base.B2i32(uint32(F) < uint32(s))
	if uint32(F) < uint32(s) {
		goto P
	}
	ad = aV
Q:
	if 255 < uint32(ad) {
		b = f
		goto a
	}
	if uint32(F) < uint32(s) {
		goto R
	}
	aW = 2
S:
	aX = ad
	aY = aW
T:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aX)
	G = aY + aR
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cK != 46 {
		b = f
		goto a
	}
	aZ = G + 1
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	ae = a0 - 48
	if 9 < uint32(ae) {
		b = f
		goto a
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(G)+2)))
	if 9 < uint32(a1-48) {
		goto U
	}
	if a0 == 48 {
		b = f
		goto a
	}
	cL = int32(*(*int8)(unsafe.Add(a, uint32(G)+3)))
	a2 = 48
	H = cL - a2
	t = 10
	a3 = ae*t + a1 - a2
	cM = base.B2i32(uint32(H) < uint32(t))
	if uint32(H) < uint32(t) {
		goto V
	}
	af = a3
W:
	if 255 < uint32(af) {
		b = f
		goto a
	}
	if uint32(H) < uint32(t) {
		goto X
	}
	a4 = 2
Y:
	a5 = af
	a6 = a4
Z:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(a5)
	I = a6 + aZ
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if cN != 46 {
		b = f
		goto a
	}
	a7 = I + 1
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	ag = a8 - 48
	if 9 < uint32(ag) {
		b = f
		goto a
	}
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(I)+2)))
	if uint32(a9-48) <= 9 {
		goto aa
	}
	bd = 1
	be = ag
ab:
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(be)
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bd+a7))))
	n = base.B2i32(cQ == 0)
	goto b
I:
	aP = aa
	aQ = 1
	goto N
J:
	ab = D + aN*r
	goto K
L:
	aO = 3
	goto M
O:
	aX = ac
	aY = 1
	goto T
P:
	ad = F + aV*s
	goto Q
R:
	aW = 3
	goto S
U:
	a5 = ae
	a6 = 1
	goto Z
V:
	af = H + a3*t
	goto W
X:
	a4 = 3
	goto Y
aa:
	if a8 == 48 {
		b = f
		goto a
	}
	cO = int32(*(*int8)(unsafe.Add(a, uint32(I)+3)))
	ba = 48
	J = cO - ba
	u = 10
	bb = ag*u + a9 - ba
	cP = base.B2i32(uint32(J) < uint32(u))
	if uint32(J) < uint32(u) {
		goto ac
	}
	ah = bb
ad:
	if 255 < uint32(ah) {
		b = f
		goto a
	}
	if uint32(J) < uint32(u) {
		goto ae
	}
	bc = 2
af:
	bd = bc
	be = ah
	goto ab
ac:
	ah = J + bb*u
	goto ad
ae:
	bc = 3
	goto af
C:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cR == 58 {
		bg = C + 17
		goto D
	}
	n = 0
	goto b
ag:
	g = 0
	bW = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	aq = bW - 48
	if 9 < uint32(aq) {
		b = g
		goto a
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32(bX-48) {
		goto ah
	}
	if bW == 48 {
		b = g
		goto a
	}
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	bY = 48
	N = c2 - bY
	w = 10
	bZ = aq*w + bX - bY
	c3 = base.B2i32(uint32(N) < uint32(w))
	if uint32(N) < uint32(w) {
		goto ai
	}
	ar = bZ
aj:
	if 255 < uint32(ar) {
		b = g
		goto a
	}
	if uint32(N) < uint32(w) {
		goto ak
	}
	b0 = 2
al:
	b1 = ar
	b2 = b0
am:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(b1)
	O = p + b2
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if c4 != 46 {
		b = g
		goto a
	}
	b3 = O + 1
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	as = b4 - 48
	if 9 < uint32(as) {
		b = g
		goto a
	}
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(O)+2)))
	if 9 < uint32(b5-48) {
		goto an
	}
	if b4 == 48 {
		b = g
		goto a
	}
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(O)+3)))
	b6 = 48
	P = c5 - b6
	x = 10
	b7 = as*x + b5 - b6
	c6 = base.B2i32(uint32(P) < uint32(x))
	if uint32(P) < uint32(x) {
		goto ao
	}
	at = b7
ap:
	if 255 < uint32(at) {
		b = g
		goto a
	}
	if uint32(P) < uint32(x) {
		goto aq
	}
	b8 = 2
ar:
	b9 = at
	ca = b8
as:
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(b9)
	Q = ca + b3
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if c7 != 46 {
		b = g
		goto a
	}
	cb = Q + 1
	cc = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	au = cc - 48
	if 9 < uint32(au) {
		b = g
		goto a
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(Q)+2)))
	if 9 < uint32(cd-48) {
		goto at
	}
	if cc == 48 {
		b = g
		goto a
	}
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(Q)+3)))
	ce = 48
	R = c8 - ce
	y = 10
	cf = au*y + cd - ce
	c9 = base.B2i32(uint32(R) < uint32(y))
	if uint32(R) < uint32(y) {
		goto au
	}
	av = cf
av:
	if 255 < uint32(av) {
		b = g
		goto a
	}
	if uint32(R) < uint32(y) {
		goto aw
	}
	cg = 2
ax:
	ch = av
	ci = cg
ay:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(ch)
	S = ci + cb
	da = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if da != 46 {
		b = g
		goto a
	}
	cj = S + 1
	ck = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	aw = ck - 48
	if 9 < uint32(aw) {
		b = g
		goto a
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(S)+2)))
	if uint32(cl-48) <= 9 {
		goto az
	}
	cp = 1
	cq = aw
aA:
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(cq)
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(cp+cj))))
	b = base.B2i32(dd == 0)
	goto a
i:
	h = h + 1
	k = bT
	l = bU
	ai = bV
	goto E
aB:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	bT = al + 1
	bU = l
	bV = c1
	goto i
f:
	if v < 0 {
		goto g
	}
	bF = 1
	ap = i + v<<(uint(bF)%32)
	bG = (o-v)<<(uint(bF)%32) + 2
	if bG != 0 {
		goto aC
	}
aD:
	if 6 < o {
		goto g
	}
	bH = 1
	bI = 7 - o
	if bI <= bH {
		goto aE
	}
	bJ = bI
aF:
	bK = bJ << 1
	if bK == 0 {
		goto g
	}
	base.MemoryFill(m, ap, int32(0), bK)
g:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	e = 8
	cT = bL<<(uint(e)%32) | int32(uint32(bL)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cT)
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	cU = bM<<(uint(e)%32) | int32(uint32(bM)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(cU)
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	cV = bN<<(uint(e)%32) | int32(uint32(bN)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cV)
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	cW = bO<<(uint(e)%32) | int32(uint32(bO)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cW)
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	cX = bP<<(uint(e)%32) | int32(uint32(bP)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(cX)
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	cY = bQ<<(uint(e)%32) | int32(uint32(bQ)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(cY)
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	cZ = bR<<(uint(e)%32) | int32(uint32(bR)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(cZ)
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	c0 = bS<<(uint(e)%32) | int32(uint32(bS)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(c0)
	if ao == 0 {
		goto ag
	}
	n = 1
	goto b
c:
	*(*uint16)(unsafe.Add(a, uint32(i|h&7<<1))) = uint16(K)
	al = k + L
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if am == 0 {
		goto aG
	}
	an = 0
	if h == 7 {
		b = an
		goto a
	}
	if am == 58 {
		goto aB
	}
	if base.B2i32(l < 0)&base.B2i32(uint32(h) <= 5)|base.B2i32(am != 46) != 0 {
		b = an
		goto a
	}
	bD = 1
	bE = h + bD
	cS = 0
	*(*uint16)(unsafe.Add(a, uint32(i|bE&7<<(uint(bD)%32)))) = uint16(cS)
	o = bE
	p = k
	v = l
	ao = an
	goto f
j:
	bs = 4
	bt = br + aj<<(uint(bs)%32)
	bu = int32(*(*int8)(unsafe.Add(a, uint32(k)+2)))
	bv = bu - 48
	if 10 <= uint32(bv) {
		goto aH
	}
	bx = bv
aI:
	by = bt<<(uint(bs)%32) + bx
	bz = int32(*(*int8)(unsafe.Add(a, uint32(k)+3)))
	bA = bz - 48
	if 10 <= uint32(bA) {
		goto aJ
	}
	bC = bA
aK:
	K = by<<4 + bC
	L = 4
	goto c
aL:
	br = bn - 87
	goto j
F:
	bi = base.I32_extend8_s(ai)
	bj = bi - 48
	if 10 <= uint32(bj) {
		goto aM
	}
	aj = bj
aN:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(k)+1)))
	bm = bl - 48
	if uint32(bm) < 10 {
		br = bm
		goto j
	}
	bn = bl | 32
	if uint32(bn-97) <= 5 {
		goto aL
	}
	K = aj
	L = 1
	goto c
aM:
	bk = bi | 32
	if 5 < uint32(bk-97) {
		goto H
	}
	aj = bk - 87
	goto aN
G:
	o = h
	p = bp
	v = h
	ao = ak
	goto f
aO:
	K = by
	L = 3
	goto c
aP:
	K = bt
	L = 2
	goto c
aH:
	bw = bu | 32
	if 5 < uint32(bw-97) {
		goto aP
	}
	bx = bw - 87
	goto aI
aJ:
	bB = bz | 32
	if 5 < uint32(bB-97) {
		goto aO
	}
	bC = bB - 87
	goto aK
aG:
	if base.B2i32(h == 7)|base.B2i32(0 <= l) != 0 {
		o = h
		p = k
		v = l
		ao = 1
		goto f
	}
	n = 0
	goto b
aC:
	base.MemoryCopy(m, ap-o<<1+14, ap, bG)
	goto aD
aE:
	bJ = bH
	goto aF
ah:
	b1 = aq
	b2 = 1
	goto am
ai:
	ar = N + bZ*w
	goto aj
ak:
	b0 = 3
	goto al
an:
	b9 = as
	ca = 1
	goto as
ao:
	at = P + b7*x
	goto ap
aq:
	b8 = 3
	goto ar
at:
	ch = au
	ci = 1
	goto ay
au:
	av = R + cf*y
	goto av
aw:
	cg = 3
	goto ax
az:
	if ck == 48 {
		b = g
		goto a
	}
	db = int32(*(*int8)(unsafe.Add(a, uint32(S)+3)))
	cm = 48
	T = db - cm
	z = 10
	cn = aw*z + cl - cm
	dc = base.B2i32(uint32(T) < uint32(z))
	if uint32(T) < uint32(z) {
		goto aQ
	}
	ax = cn
aR:
	if 255 < uint32(ax) {
		b = g
		goto a
	}
	if uint32(T) < uint32(z) {
		goto aS
	}
	co = 2
aT:
	cp = co
	cq = ax
	goto aA
aQ:
	ax = T + cn*z
	goto aR
aS:
	co = 3
	goto aT
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
y:
	q = 16
	goto z
A:
	base.MemoryCopy(m, cr, d, q)
	goto B
}
func Fn3002(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, z, e, q, r, A, s, f, B, C, t, u, D, g, E, v int32
	var h, F, c, i, G, H, I, J, K, w, L, N, O, P, Q, x int32
	var R, d, j, S, T, U, V, W, y, X, Y, Z, aa, ab, ac, ad int32
	var k, l, n, o, ae int32
	_, _ = aa, ac
	p = 0
	z = m.G0
	e = z - 32
	m.G0 = e
	q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto f
	}
	s = *(*int32)(unsafe.Add(b, _consts[33]))
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if B == 6 {
		goto g
	}
	t = 1
	m.StepsLeft = a - 1
	u = Fn690(m, f, t)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if u != 0 {
		g = u
		goto d
	}
	k = 4
	l = 9
	n = f
	o = t
e:
	m.StepsLeft = a - 1
	Fn673(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	m.StepsLeft = a
	return
f:
	r = 1
	m.StepsLeft = a - 1
	Fn672(m, r, 2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		k = 0
		l = r
		n = p
		o = p
		goto e
	}
a:
	m.StepsLeft = a
	return
d:
	if q == 1 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch E - 2 {
	case 0:
		goto c
	case 1:
		goto h
	default:
	}
	v = l0 - -64
	m.StepsLeft = a - 1
	h = Fn694(m, v, 2)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	switch h {
	case 0:
		goto c
	default:
	case 2:
		k = h
		l = 9
		n = v
		o = h
		goto e
	}
h:
	m.StepsLeft = a - 1
	P = Fn1322(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, _consts[33])) = 1
	d = e + 12
	j = 17
	m.StepsLeft = a - 1
	S = Fn325(m, 8439998, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = S
	m.StepsLeft = a - 1
	T = Fn325(m, 8444259, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = T
	m.StepsLeft = a - 1
	U = Fn325(m, 8598358, 14)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = U
	m.StepsLeft = a - 1
	V = Fn325(m, 8708148, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = V
	m.StepsLeft = a - 1
	W = Fn325(m, 8625405, 16)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = W
	m.StepsLeft = a - 1
	y = Fn4510(m, 8700372)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn653(m, g, d, y)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[33])) = s
	m.StepsLeft = a - 1
	aa = Fn1321(m, l1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn1320(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
g:
	C = *(*int32)(unsafe.Add(b, uint32(f)))
	g = C
	goto d
c:
	*(*int32)(unsafe.Add(b, _consts[33])) = 1
	c = e + 12
	i = 17
	m.StepsLeft = a - 1
	G = Fn325(m, 8439998, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = G
	m.StepsLeft = a - 1
	H = Fn325(m, 8444259, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = H
	m.StepsLeft = a - 1
	I = Fn325(m, 8598358, 14)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = I
	m.StepsLeft = a - 1
	J = Fn325(m, 8708148, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = J
	m.StepsLeft = a - 1
	K = Fn325(m, 8625405, 16)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = K
	m.StepsLeft = a - 1
	w = Fn4510(m, 8700372)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn653(m, g, c, w)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4966(m, w)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[33])) = s
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
i:
	x = 0
	m.StepsLeft = a - 1
	Fn4505(m, x, 8532951, x)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3004(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, x, i, y, f, z, A, j, k, B, l, n, o, p, C int32
	var q, D, r, E, s, F, t, c, u, d, G, H, I, J, e, K int32
	var v, L, w int32
	g = 0
	h = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != h {
		goto d
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	k = Fn690(m, f, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if k != 0 {
		q = k
		goto b
	}
	l = 9
	n = f
	o = j
	p = 4
f:
	m.StepsLeft = b - 1
	Fn673(m, l, o, 0, p, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	D = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	r = Fn4538(m, D, q)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(E)+20))
	F = *(*int32)(unsafe.Add(a, _consts[14]))
	if s != 0 {
		goto h
	}
	t = F
i:
	c = t
j:
	if c == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&64 != 0 {
		w = c
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch d {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if u&128 == 0 {
		goto n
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
	v = e + 16
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d+v))) = uint8(L)
	m.StepsLeft = b
	return
d:
	i = 1
	m.StepsLeft = b - 1
	Fn672(m, i, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		l = h
		n = g
		o = g
		p = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	q = A
	goto b
g:
	c = 0
	goto j
h:
	t = s
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[15])))
	w = I
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	G = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	m.StepsLeft = b
	return
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return
o:
	base.MemoryCopy(m, v, c+16, d)
	goto p
}
func Fn3067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, p, e, g, B, f, C, D, E, F, G, k, l, n, q, ac int32
	var o, ad, H, ae, r, s, i, I, af, h, t, ag, J, c, K, ah int32
	var u, v, ai, aj, ak, L, N, O, al, P, Q, am, an, j, R, S int32
	var T, U, ao, w, x, V, W, X, ap, y, Y, aq, ar, z, as, Z int32
	var A, at, au, av, d int32
	var aa int64
	_, _, _ = aj, al, aq
	ab = m.G0
	p = ab - 16
	m.G0 = p
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = -1
	switch l1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		d = g
	case 3, 5:
		goto h
	case 4:
		goto i
	}
a:
	m.G0 = p + 16
	m.StepsLeft = b
	return d
c:
	d = 0
	goto a
i:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as != 0 {
		d = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Z == -1 {
		d = g
		goto a
	}
	A = 0
	if l2 == A {
		d = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aa
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	av = au & 254
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = at&2 | 1
	d = A
	goto a
g:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if V != 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = ap
k:
	if y == -1 {
		d = g
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y != 0 {
		goto l
	}
m:
	z = 0
	if l2 == z {
		d = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	d = z
	goto a
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if S != 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = ao
o:
	if w == -1 {
		d = g
		goto a
	}
	x = 0
	if l2 == x {
		d = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	d = x
	goto a
f:
	if l2 == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 0 {
		goto p
	}
	R = B
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = -1
	goto c
p:
	f = p + 11
	C = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+66)))
	E = D - 97
	if base.B2i32(22 < uint32(E))|base.B2i32(int32(1)<<(uint(E)%32)&4325377 == C) != 0 {
		goto r
	}
	F = D
s:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(F)
	G = 0
	k = G
	l = G
	n = C
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 3 {
		goto u
	}
v:
	if l != 0 {
		goto w
	}
	o = 1
x:
	if n != 0 {
		goto y
	}
	H = o
z:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(H+f))) = uint8(ae)
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = 0
	af = m.G0
	h = af - 32
	m.G0 = h
	t = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	ag = Fn18571(m, 8768941, t, 4)
	a = m.M
	b = m.StepsLeft
	if ag == I {
		goto A
	}
	J = 0
	m.StepsLeft = b - 1
	c = Fn18597(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == J {
		j = J
		goto d
	}
	K = 0
	base.MemoryFill(m, c, K, int32(112))
	m.StepsLeft = b - 1
	ah = Fn18576(m, f, 43)
	a = m.M
	b = m.StepsLeft
	if ah == K {
		goto B
	}
	v = I
C:
	m.StepsLeft = b - 1
	ai = Fn18576(m, f, 101)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto D
	}
	L = t
E:
	if L&255 == 97 {
		goto F
	}
	Q = v
G:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if Q&8 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	am = Fn18427(m, i)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
e:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 11950
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 11951
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 11952
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11953
	m.StepsLeft = b - 1
	an = Fn18552(m, c)
	a = m.M
	b = m.StepsLeft
	j = an
d:
	m.G0 = h + 32
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		d = g
		goto a
	}
	R = j
	goto q
r:
	F = 119
	goto s
b:
	k = k + 1
	l = r
	n = s
	goto t
u:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k+(l0+67)))))
	if q != 43 {
		goto H
	}
	r = l
	s = 1
	goto b
I:
	if q != 0 {
		r = l
		s = n
		goto b
	}
	goto v
H:
	if q != 98 {
		goto I
	}
	r = 1
	s = n
	goto b
w:
	ac = 98
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ac)
	o = 2
	goto x
y:
	ad = 43
	*(*uint8)(unsafe.Add(a, uint32(o+f))) = uint8(ad)
	H = o + 1
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[19])) = 28
	j = 0
	goto d
B:
	if t == 114 {
		goto J
	}
	u = 4
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = u
	goto C
J:
	u = 8
	goto K
D:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	m.StepsLeft = b - 1
	aj = Fn18391(m, i, 2, h+16)
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	L = ak
	goto E
F:
	N = 0
	m.StepsLeft = b - 1
	O = Fn18391(m, i, 3, N)
	a = m.M
	b = m.StepsLeft
	if O&1 == N {
		goto L
	}
M:
	P = v | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = P
	goto G
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = O | 1
	m.StepsLeft = b - 1
	al = Fn18391(m, i, 4, h)
	a = m.M
	b = m.StepsLeft
	goto M
n:
	T = *(*int32)(unsafe.Add(a, uint32(S)+56))
	if T < 0 {
		goto N
	}
	U = T
O:
	w = U
	goto o
N:
	*(*int32)(unsafe.Add(a, _consts[19])) = 8
	U = -1
	goto O
j:
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	if W < 0 {
		goto P
	}
	X = W
Q:
	y = X
	goto k
P:
	*(*int32)(unsafe.Add(a, _consts[19])) = 8
	X = -1
	goto Q
l:
	m.StepsLeft = b - 1
	aq = Fn18535(m, Y)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto m
	}
	m.StepsLeft = b
	return 0
}
func Fn3112(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, v, g, w, h, i, x, y, e, z, A, B, C, j, k, l int32
	var n, o, p, q, D, c, E, r, F, s, d, t, G, H, I, J int32
	var K, L, N, O, P, Q, u, R, S int32
	f = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != f {
		goto e
	}
	i = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 9 {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	if j != 0 {
		goto h
	}
	k = 9
i:
	if j != 0 {
		goto j
	}
	l = 14
k:
	n = l
	o = k
	p = i
	q = 1
l:
	m.StepsLeft = b - 1
	Fn673(m, o, q, 0, n, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if E&128 != 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if s == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if d == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
	m.StepsLeft = b - 1
	Fn3085(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn80(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 0
	m.StepsLeft = b - 1
	Fn3086(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	Fn78(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	S = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	m.StepsLeft = b
	return
e:
	g = 1
	m.StepsLeft = b - 1
	Fn672(m, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		h = 0
		n = h
		o = f
		p = 0
		q = h
		goto l
	}
a:
	m.StepsLeft = b
	return
f:
	y = *(*int32)(unsafe.Add(a, _consts[31]))
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[32]))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == B {
		goto b
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8701848, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto g
h:
	k = 1
	goto i
j:
	l = 0
	goto k
m:
	r = 0
	m.StepsLeft = b - 1
	Fn18325(m, r, 2, 8734888, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn3085(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+88))
	m.StepsLeft = b - 1
	Fn80(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = u
	m.StepsLeft = b - 1
	Fn3086(m, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3123(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, o, p, E, d, F, q, r, G, s, e, t, H, I, u, v int32
	var w, x, f, g, h, i, J, K, L, N, y, z, O, j, P, c int32
	var A, n, Q, B, C, R, S, k, D, T int32
	l = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto g
	}
	d = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if F != 6 {
		goto h
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	if s != 0 {
		e = s
		goto e
	}
	u = 0
i:
	if o == 1 {
		goto f
	}
	v = l0 - -64
	w = 9
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if x == w {
		goto j
	}
	if x == 1 {
		goto f
	}
	f = w
	g = v
	h = 2
	i = 15
b:
	m.StepsLeft = a - 1
	Fn673(m, f, h, 0, i, g)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn3085(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = 0
	A = u + 16
	m.StepsLeft = a - 1
	n = Fn3190(m, A, c, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if n == 0 {
		k = c
		goto d
	}
	B = *(*int32)(unsafe.Add(b, uint32(n)))
	if B == 0 {
		k = c
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(B)+36))
	if C == 0 {
		k = c
		goto d
	}
	m.StepsLeft = a - 1
	R = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, A, 8, j)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = R
d:
	if k != 0 {
		goto k
	}
	D = 2
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = D
	m.StepsLeft = a - 1
	Fn3086(m, j)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	y = *(*int32)(unsafe.Add(b, _consts[37]))
	if y != 0 {
		j = y
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn3198(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[37])) = z
	j = z
	goto c
j:
	K = *(*int32)(unsafe.Add(b, _consts[38]))
	m.StepsLeft = a - 1
	L = Fn85(m, v, 8419656, K)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = L
	goto c
g:
	p = 1
	m.StepsLeft = a - 1
	Fn672(m, p, 2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		f = p
		g = l
		h = l
		i = l
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	t = 16
	H = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	I = Fn18585(m, e+t)
	b = m.M
	a = m.StepsLeft
	if H == I {
		u = e
		goto i
	}
	f = 9
	g = d
	h = 1
	i = t
	goto b
h:
	q = 1
	m.StepsLeft = a - 1
	r = Fn690(m, d, q)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if r != 0 {
		e = r
		goto e
	}
	f = 9
	g = d
	h = q
	i = 16
	goto b
k:
	D = 3
	goto l
}
func Fn3131(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, c, z, k, A, l, n, B, C, e, D, E, F, G, o, p int32
	var q, r, f, d, H, s, t, I, J, g, h, i, j, K, L, u int32
	var N, O, v, P, Q, R, w, S, T, U, V, x, W int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if z != 2 {
		goto f
	}
	n = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if B == 9 {
		goto g
	}
h:
	o = 1
	p = *(*int32)(unsafe.Add(b, _consts[10]))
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
c:
	m.StepsLeft = a - 1
	Fn673(m, h, g, 0, j, i)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	if u < 0 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn3085(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	P = Fn3164(m, d, 10, v, v)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	U = Fn3178(m, d, T)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto o
	}
	x = 3
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = x
	m.StepsLeft = a - 1
	Fn3088(m, d)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
q:
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	u = L
	goto d
f:
	k = 2
	m.StepsLeft = a - 1
	Fn672(m, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		l = 0
		g = l
		h = 1
		i = 0
		j = l
		goto c
	}
a:
	m.StepsLeft = a
	return
e:
	f = l0 - -64
	d = *(*int32)(unsafe.Add(b, uint32(e)+16))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if H == 4 {
		goto r
	}
	t = 2
	m.StepsLeft = a - 1
	I = Fn697(m, f, c+12, t)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto q
	}
	g = t
	h = 9
	i = f
	j = 0
	goto c
g:
	C = *(*int32)(unsafe.Add(b, _consts[31]))
	e = *(*int32)(unsafe.Add(b, uint32(n)))
	D = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if C == D {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, _consts[32]))
	F = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if E == F {
		goto e
	}
	m.StepsLeft = a - 1
	Fn679(m, 1, 8701848, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
i:
	q = o
	goto j
k:
	r = 0
	goto l
r:
	s = *(*int32)(unsafe.Add(b, uint32(f)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
	u = s
	goto d
m:
	m.StepsLeft = a - 1
	Fn680(m, 2, 8896230, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = a - 1
	Fn3088(m, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn18325(m, w, 2, 8943759, w)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
o:
	x = 2
	goto p
}
func Fn3136(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, k, z, l, n, A, B, d, C, D, E, F, o, p int32
	var q, r, e, s, G, t, u, H, I, f, g, h, i, J, K, v int32
	var L, N, O, j, P, Q, R, w int32
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto f
	}
	n = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 9 {
		goto g
	}
h:
	o = 1
	p = *(*int32)(unsafe.Add(a, _consts[10]))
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
c:
	m.StepsLeft = b - 1
	Fn673(m, g, f, 0, i, h)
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
d:
	if v <= 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3085(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	j = Fn3162(m, s, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3088(m, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if j == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if R&64 != 0 {
		goto o
	}
	w = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
q:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = K
	goto d
f:
	k = 2
	m.StepsLeft = b - 1
	Fn672(m, k, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		l = 0
		f = l
		g = 1
		h = 0
		i = l
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	e = l0 - -64
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto r
	}
	u = 2
	m.StepsLeft = b - 1
	H = Fn697(m, e, c+12, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto q
	}
	f = u
	g = 9
	h = e
	i = 0
	goto c
g:
	B = *(*int32)(unsafe.Add(a, _consts[31]))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[32]))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == E {
		goto e
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8701848, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	q = o
	goto j
k:
	r = 0
	goto l
r:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	v = t
	goto d
m:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8896842, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	w = 6
	goto p
}
func Fn3158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, R, c, h, u, f, S, v, w, x, y, z, g, l, A, n int32
	var o, p, B, q, i, T, C, U, V, D, W, E, X, d, Y, Z int32
	var aa, ab, F, G, r, H, j, I, J, ac, ad, e, K, L, s, N int32
	var k, O, P, ae, af, ag int32
	var Q int64
	t = 0
	R = m.G0
	c = R - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	if l1 != 0 {
		goto h
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	z = 4096
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = y | z
	l = c + 16
	n = l0 + 24
	p = c + 8
	q = t
	g = l
	A = n
	o = p
	B = q
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	if i == 0 {
		E = B
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == T {
		goto k
	}
	C = 0
l:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	D = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, i, g, o, C, l3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if D != 2 {
		E = D
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	l = o
	n = i + 24
	p = g
	q = 2
	g = l
	A = n
	o = p
	B = q
	goto j
h:
	h = c + 16
	u = 0
	m.StepsLeft = b - 1
	f = Fn1380(m, l0, l1, l2, u, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = X&-4097 | y&z
	switch E {
	case 0:
		goto r
	case 1:
		goto b
	case 2:
		goto d
	default:
	}
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.G0 = c + 32
	m.StepsLeft = b
	return ag
c:
	goto q
k:
	C = c + 28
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
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K != 0 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if N == 0 {
		k = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	k = s
f:
	if k == 0 {
		goto t
	}
	P = k
u:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ae
v:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn1383(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	aa = Fn3166(m, l0, Y, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa < 0 {
		goto w
	}
x:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F != 0 {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H == 0 {
		j = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	j = r
g:
	if j == 0 {
		goto z
	}
	J = j
A:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ac
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn1383(m, d)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = -1
	goto x
y:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	j = G
	goto g
z:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I == 0 {
		goto B
	}
	J = I
	goto A
s:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	k = L
	goto f
t:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O == 0 {
		goto v
	}
	P = O
	goto u
}
func Fn3179(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, h, d, B, C, r, D, E, F, G, c, s, H, I, J, K int32
	var l, L, n, e, N, t, u, v, o, O, w, x, i, j, p, q int32
	var P, Q, R, S, f, g, T, U, V, W, y, z, A int32
	_, _, _ = P, R, V
	k = 0
	h = m.G0
	d = h + -8192
	m.G0 = d
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if C != 0 {
		goto b
	}
	r = 0
	m.StepsLeft = a - 1
	D = Fn3164(m, l0, 9, r, r)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	G = m.G0
	c = G - 16
	m.G0 = c
	s = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(b, uint32(c))) = F
	m.StepsLeft = a - 1
	H = Fn3164(m, l0, 9, 1, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto e
	}
	l = k
f:
	m.G0 = c + 16
	if l == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[39])))
	n = L
	e = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, _consts[40]))
	if N != 0 {
		p = n
		q = e
		goto c
	}
	t = 2147483647
	u = n - e
	if uint32(t) <= uint32(u) {
		goto h
	}
	v = u
i:
	m.StepsLeft = a - 1
	o = Fn1311(m, e+l, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = 0
	if w < o {
		goto j
	}
	x = w
k:
	i = e + x
	j = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[39])))
	if o <= 0 {
		p = j
		q = i
		goto c
	}
	if uint32(i) < uint32(j) {
		n = j
		e = i
		goto g
	}
	p = j
	q = i
c:
	m.StepsLeft = a - 1
	P = Fn3174(m, l0, p, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn3164(m, l0, 9, 2, 0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	A = q
l:
	m.G0 = d - -8192
	m.StepsLeft = a
	return A
b:
	f = k
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	g = Fn3161(m, l0, d, 8192)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if g <= 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(b, _consts[40]))
	if U != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	V = Fn1311(m, d, g)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		f = g + f
		goto m
	}
a:
	m.StepsLeft = a
	return 0
e:
	if d != 0 {
		goto n
	}
o:
	K = *(*int32)(unsafe.Add(b, uint32(c)+12))
	l = K
	goto f
n:
	J = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[39]))) = J
	goto o
h:
	v = t
	goto i
j:
	x = o
	goto k
p:
	if f != 0 {
		goto q
	}
	y = g
r:
	if g < 0 {
		goto s
	}
	z = f
t:
	A = z
	goto l
d:
	goto p
q:
	y = f
	goto r
s:
	z = y
	goto t
}
func Fn3308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v = Fn3307(m, u, c, l3)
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
	Fn4681(m, C)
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
	Fn4665(m, f)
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
	Fn4682(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5010(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
j:
	m.StepsLeft = b - 1
	Fn4681(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3414(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn4744(m, h, j)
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
	Fn4681(m, C)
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
	Fn4681(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[10]))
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if N != 1 {
		t = r
		goto e
	}
	u = r
k:
	m.StepsLeft = b - 1
	P = Fn3328(m, l0, u)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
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
func Fn3420(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn4744(m, h, j)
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
	Fn4681(m, C)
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
	Fn4681(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[10]))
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if N != 1 {
		t = r
		goto e
	}
	u = r
k:
	m.StepsLeft = b - 1
	P = Fn3328(m, l0, u)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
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
func Fn3422(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3305(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 13689280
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
	y = Fn4744(m, d, l)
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
	Fn4681(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[10]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if I != 1 {
		t = r
		goto e
	}
	u = r
l:
	m.StepsLeft = b - 1
	K = Fn3328(m, l0, u)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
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
func Fn3489(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4665(m, e)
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
	j = Fn3308(m, d, g, 2, int32(uint32(C)>>31), c+12)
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
	Fn4681(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3536(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4704(m, f)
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
	Fn4681(m, S)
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
	Fn4966(m, c)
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
func Fn3539(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3305(m, j, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	f = 13689280
	n = A
g:
	if n&255 == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn4704(m, f)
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
	Fn4966(m, c)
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
func Fn3575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if p != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[43])))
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
	Fn4682(m, c)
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
	Fn4665(m, l0)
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
	Fn4665(m, l0)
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
	Fn4404(m, l0)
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
	Fn4682(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn4404(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3660(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4990(m)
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
	Fn4499(m, 8, 8703595, j)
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
	Fn5010(m, f)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = l1
	goto a
}
func Fn3682(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, g, v, o, h, w, x, y, i, e, j, k, p, z, A, B int32
	var d, C, q, r, f, l, n, D, c, s, E, F, G, t, H, I int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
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
	d = Fn5014(m, e&-8+24)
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
	Fn4966(m, c)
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
func Fn3710(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4990(m)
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
	Fn3299(m, l0)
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
func Fn3711(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn3324(m, l0+4, w, e+12, x+y)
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
	d = Fn4990(m)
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
	Fn4681(m, Q)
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
	Fn4681(m, D)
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
func Fn4068(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, s, c, e, t, f, u, v, g, w, x, y, h, d, z, A int32
	var i, B, C, D, E, j, F, n, o, G, H, I, J, p, K, L int32
	var k, N, q, O, r, P, Q, R int32
	l = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if u == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn4704(m, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		h = g
		d = g
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x&6 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 0
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if N == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	r = O - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4681(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return R + 28
d:
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+36))
	m.StepsLeft = b - 1
	i = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, h, 2, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4064(m, e, h, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I&64 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	h = v
	d = l
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if C == 15 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto i
	}
	o = 0
j:
	m.StepsLeft = b - 1
	Fn3637(m, i, o, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 1
	goto c
i:
	F = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if F&33554431 != 0 {
		goto k
	}
	n = 0
l:
	o = n
	goto j
k:
	n = j
	goto l
}
func Fn4096(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, l, d, c, i, n, u, o, j, v, p, w, e, x, y int32
	var q, k, z, A, r, B, C, D, f, E, F, G, H, I, J, g int32
	var K, L, s, N, O int32
	_ = N
	h = 0
	t = m.G0
	l = 16
	d = t - l
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if n == 8 {
		goto d
	}
	o = i
e:
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == -1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = v + c
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if w != j {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	q = l0 + x
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(q))) = e
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return l1 + 28
d:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	o = u + 16
	goto e
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(k)+128))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(z+A<<2)))
	if n != 8 {
		f = h
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if B&16 != 0 {
		f = h
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if C&16 != 0 {
		f = h
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	f = D
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	Fn194(m, l0+E, r, F, j, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	if c == -1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(H+c+4)))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = L + c
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	m.StepsLeft = b - 1
	N = Fn416(m, 13690684, d+12)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto b
	}
f:
	m.StepsLeft = b
	return 0
}
func Fn4110(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn4704(m, e)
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
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	d = base.B2i32(C == n)
g:
	H = *(*int32)(unsafe.Add(a, _consts[10]))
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
	K = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if K != 1 {
		t = r
		goto c
	}
	u = r
l:
	m.StepsLeft = b - 1
	N = Fn3328(m, l0, u)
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
	Fn3305(m, g, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
		e = 13689280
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
	L = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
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
func Fn4143(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4682(m, c+56)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, c+72)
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
	r = Fn4136(m, l0, l1)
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
	Fn4499(m, 8, 8703744, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	Fn3305(m, i, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	e = 13689280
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
func Fn4185(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn3303(m, c+12, i, 0, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if l != 0 {
		goto g
	}
	n = 13689280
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
	E = Fn4803(m, D, c+12, c+8, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8565551, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = 13689280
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
func Fn4374(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3795(m, p, f, l1, l0)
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
	Fn3791(m, j, f, 14, l1, l0)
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
	Fn3289(m, c)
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
func Fn4400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, D, E, c, F, G, p, q, H, f, i, I, J, r, K, L int32
	var N, O, P, d, j, g, s, Q, R, S, t, u, h, v, w, x int32
	var T, k, e, U, V, W, X, Y, Z, aa, y, ab, ac, ad, ae, af int32
	var ag, z, ah, A, B, ai, l, n, aj, C, ak int32
	_, _, _ = L, X, ae
	o = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = b - 1
	c = m.T0[E].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	if G == 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
f:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	if H&32 == p {
		goto d
	}
	f = c + 40
	i = p
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(I) <= uint32(i) {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if J == 0 {
		goto i
	}
	r = f + 4
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K | 2
i:
	f = f + 16
	i = i + 1
	goto h
j:
	L = 13689604
	N = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	d = P
	j = O
	g = o
	s = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Q&4 != 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = S
	u = g
	h = R
	v = d + 24
m:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w != 0 {
		goto n
	}
o:
	d = v
	j = j - 1
	g = u
	s = h
	goto k
d:
	goto j
b:
	*(*int32)(unsafe.Add(a, _consts[44])) = N
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B)+18)))
	if ai&32 == A {
		goto e
	}
	l = c + 40
	n = A
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if uint32(aj) <= uint32(n) {
		goto e
	}
	C = l + 4
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ak & -3
	l = l + 16
	n = n + 1
	goto p
q:
	z = 0
	m.StepsLeft = b - 1
	Fn4505(m, z, 8497801, z)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
l:
	t = g
	u = g + 1
	h = s
	v = d + 16
	goto m
n:
	if w == 10 {
		goto r
	}
	k = d
s:
	if h == 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, h, k, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	if ag != 0 {
		goto b
	}
	goto o
r:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if T != 1 {
		goto q
	}
	k = x + 8
	goto s
t:
	m.StepsLeft = b - 1
	e = Fn4701(m, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, e, k, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4966(m, e)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
e:
	goto g
}
func Fn4521(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, p, q, r, s, t, u, v, i, w, x, y, z, c, A, B int32
	var j, d, C, D, E, F, G, H, I, e, J, k, K, L, N, O int32
	var f, l, n, h, o int32
	if l1 != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if C&128 != 0 {
		goto g
	}
	if d == 8 {
		goto h
	}
	k = d << 5
	if l2 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	N = Fn5014(m, k)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = N
e:
	if f == 0 {
		goto c
	}
	l = 0
	n = l - d<<1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	h = d << 3
	o = f + h
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = o
	if h == l {
		goto d
	}
	base.MemoryFill(m, o+n<<2, int32(255), h)
d:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -1
f:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if p&128 != 0 {
		goto j
	}
	if g == 8 {
		goto k
	}
	i = g<<4 | 8
	if l2 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	y = Fn5014(m, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
b:
	if c == 0 {
		goto c
	}
	A = 20
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(A)
	B = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	j = c - B<<2
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = j
	*(*int64)(unsafe.Add(b, uint32(j-8))) = -1
	goto d
j:
	m.StepsLeft = a - 1
	q = Fn4964(m, g<<4|8)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
a:
	m.StepsLeft = a
	return 0
k:
	if l2 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	u = Fn4999(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = u
	goto b
m:
	m.StepsLeft = a - 1
	s = Fn5026(m, 136)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
	goto b
l:
	m.StepsLeft = a - 1
	w = Fn5026(m, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto b
g:
	m.StepsLeft = a - 1
	D = Fn4964(m, d<<5)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
	goto e
h:
	if l2 != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	H = Fn5002(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
o:
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = -16
	J = 16
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(J)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e - -64
	base.MemoryFill(m, e, int32(255), int32(64))
	goto d
n:
	m.StepsLeft = a - 1
	F = Fn5026(m, 256)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
	goto o
i:
	m.StepsLeft = a - 1
	K = Fn5026(m, k)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
	goto e
}
func Fn4976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, c, z, A, B, l, n, o, p, h, i, q, r, s, j int32
	var d, t, u, v, e, f, w, C, x, y int32
	k = l1 << 2
	g = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[45])))
	m.StepsLeft = a - 1
	c = Fn5007(m, l0, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == 0 {
		A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		B = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[46])))
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = A - B
		m.StepsLeft = a
		return c
	}
	l = c & -2097152
	n = int32(uint32(c)>>12) & 511
	*(*int32)(unsafe.Add(b, uint32(l|n<<2)+432)) = l1 | -2147483648
	if int32(1)<<(uint(l1)%32)&1072889856 != 0 {
		o = 2
		if uint32(g) <= uint32(o) {
			p = o
		} else {
			p = g
		}
		h = n<<2 + l + 436
		i = 65536
		q = p - 1
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			*(*int32)(unsafe.Add(b, uint32(h))) = i | (l1 | -1073741824)
			r = q - 1
			if r != 0 {
				h = h + 4
				i = i + 65536
				q = r
				continue
			}
			break
			break
		}
	} else {
	}
	s = 2
	j = l1 << (uint(s) % 32)
	d = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[46])))
	t = c + d
	*(*int32)(unsafe.Add(b, uint32(l0+j)+20)) = t
	u = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[47])))
	v = 1
	e = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = e + (c + d<<(uint(v)%32))
		*(*int32)(unsafe.Add(b, uint32(e+t))) = f
		w = f - 4
		C = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		x = 16711935
		*(*int32)(unsafe.Add(b, uint32(w))) = w ^ (C ^ (base.I32_rotr(f, int32(24))&x | base.I32_rotr(f&x, int32(8))))
		y = d + e
		if d*(u-s) != y {
			e = y
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(c+d*(u-v)))) = 0
	m.StepsLeft = a
	return c
}
func Fn5075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d, l, n, o, h, p, f, q, i, r, s, j, t int32
	var k, u, g int32
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto c
	}
	if l1 == 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
d:
	g = -1
b:
	return g
c:
	b = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	c = b & 255
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 <= b {
		goto e
	}
	if d < 2 {
		goto a
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if -65 < l {
		goto a
	}
	if uint32(b) <= 4294967263 {
		goto f
	}
	if d == 2 {
		goto a
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if -65 < o {
		goto a
	}
	if uint32(b) <= 4294967279 {
		goto g
	}
	if uint32(d) < 4 {
		goto a
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	if -65 < r {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	j = c<<18&1835008 | s&63<<12
	if uint32(j-1114112) < 4293918720 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	k = 63
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	return t&k | u&k<<6 | j
e:
	if d <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return c
f:
	if uint32(b) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	return c<<6&1984 | n&63
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	h = c << 12 & 61440
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	f = h | p&63<<6
	if uint32(f) < 2048 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	i = f | q&63
	if uint32(f) < 55296 {
		g = i
		goto b
	}
	if uint32(h) < 57344 {
		goto a
	}
	g = i
	goto b
}
func Fn5104(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, f, g, s, h, o, i, t, c, u, v, w, x, y, j, p int32
	var e, q, z, k, A, r, B, l, d, C int32
	n = 0
	if l1 <= 255 {
		goto f
	}
	if base.B2i32(uint32(l1) < 55296)|base.B2i32(uint32(l1-57344) < 8190)|base.B2i32(uint32(l1-65536) <= 1048575) != 0 {
		goto b
	}
	m.StepsLeft = a
	return -1
g:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a
	return base.B2i32(l1 == C)
a:
	m.StepsLeft = a
	return d
b:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(f-100) < 37 {
		goto d
	}
	switch f - 1 {
	case 0, 3, 4:
		d = -1
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto d
	default:
		l = n
	}
e:
	d = l
	goto a
f:
	if 31 < l1 {
		goto b
	}
	if base.B2i32(int32(1)<<(uint(l1)%32)&9728 == 0)|base.B2i32(13 < uint32(l1)) != 0 {
		d = -1
		goto a
	}
	goto b
d:
	k = 0
	A = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	r = Fn5135(m, f, l1, k, k, A)
	b = m.M
	a = m.StepsLeft
	B = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if B == k {
		l = r
		goto e
	}
	l = base.B2i32(r == 0)
	goto e
h:
	g = 0
	s = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if s <= g {
		d = g
		goto a
	}
	h = g
	o = 0
	i = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(b, uint32(t+i)))
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+4))
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	y = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	j = Fn5135(m, v, l1, w, x, y)
	b = m.M
	a = m.StepsLeft
	switch u {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if j == 0 {
		e = 1
		goto c
	}
	m.StepsLeft = a
	return 0
l:
	d = e
	goto a
c:
	q = o + 1
	z = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if q < z {
		h = e
		o = q
		i = i + 4
		goto i
	}
	goto l
j:
	if j != 0 {
		goto m
	}
	p = h
n:
	e = p
	goto c
k:
	if j == 0 {
		e = h
		goto c
	}
	m.StepsLeft = a
	return 0
m:
	p = 1
	goto n
}
func Fn5128(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, f, g, k, x, l, y, h, n, o, i, z, A, p, B int32
	var C, q, D, j, E, r, s, t, c, F, G, e, H, I, u, v int32
	w = m.G0
	d = w - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k == 94 {
		goto d
	}
	h = k
	n = g
e:
	if h == 93 {
		goto a
	}
	o = h
	i = n
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z != 0 {
		goto a
	}
	if o != 45 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = i + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(A) <= uint32(p-B) {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if C != 91 {
		goto c
	}
	q = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + q
	m.StepsLeft = b - 1
	Fn5128(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if E == 93 {
		goto g
	}
	r = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 8728190
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	c = 0
	m.StepsLeft = b - 1
	F = Fn5530(m, c, c, c, c, c, 14, r, 3, c, t, s, c, j-s, 8964781, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if 0 <= F {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	e = 0
	m.StepsLeft = b - 1
	Fn5520(m, e, e, e, 14, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = base.B2i32(f == 0)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + 1
	m.StepsLeft = b - 1
	Fn5130(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
		h = y
		n = l
		goto e
	}
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn5130(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v != 93 {
		o = v
		i = u
		goto f
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + 1
	goto a
}
func Fn5180(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, T, n, U, t, B, u, v, V, W, C, X, D, E, F, G int32
	var o, Y, Z, H, c, e, w, aa, ab, ac, ad, ae, g, af, ag, p int32
	var ah, ai, aj, ak, I, f, d, J, x, K, L, h, q, al, am, N int32
	var i, an, j, r, y, O, z, s, A, P, Q, R, S, ao, k int32
	l = 0
	T = m.G0
	n = T - 16
	m.G0 = n
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U != 1 {
		k = l
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = 8769285
	if t != B {
		goto e
	}
f:
	F = 0
g:
	G = F
h:
	if G != 0 {
		k = l
		goto b
	}
	o = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Z = Fn5064(m, Y, 8769285)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		h = o
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if H == 0 {
		h = o
		goto c
	}
	c = H
	e = o
	w = o
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aa != 0 {
		f = e
		d = w
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ac = Fn5064(m, ab, 8449299)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ae = Fn5064(m, ad, 8436135)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto k
	}
	g = c
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ag = Fn5064(m, af, 8415608)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		f = e
		d = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		f = e
		d = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ah != 3 {
		f = e
		d = g
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ai != 0 {
		f = e
		d = g
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+40))
	m.StepsLeft = b - 1
	ak = Fn5064(m, aj, 8666688)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		goto m
	}
	I = 1
n:
	f = I
	d = g
a:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if J != 0 {
		c = J
		e = f
		w = d
		goto i
	}
	x = 0
	if base.B2i32(f == x)|base.B2i32(d == x) != 0 {
		h = x
		goto c
	}
	K = 1
	L = d
o:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = K
	h = L
c:
	if h == 0 {
		k = l
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if q == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if al != 3 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if am != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if N != 0 {
		i = N
		goto p
	}
d:
	i = 8993003
p:
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if an == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	ao = Fn5179(m, i, l1+8)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		k = l
		goto b
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	k = 1
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return k
e:
	if t == 0 {
		goto s
	}
	u = t
	v = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[48]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[48]))))
	D = W - X
	if D != 0 {
		F = D
		goto g
	}
	E = 1
	if C != 0 {
		u = u + E
		v = v + E
		goto t
	}
	goto f
s:
	G = -1
	goto h
j:
	K = 0
	L = c
	goto o
k:
	g = w
	goto l
m:
	I = e
	goto n
q:
	m.StepsLeft = b - 1
	j = Fn18585(m, i)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto u
	}
	r = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(r+i))))
	if base.B2i32(y != 32)&(base.B2i32(y == 11)|base.B2i32(uint32((y-14)&255) < 251)) != 0 {
		z = r
		goto w
	}
	O = r + 1
	if j != O {
		r = O
		goto v
	}
	z = j
w:
	s = j
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(s+(i-1)))))
	if base.B2i32(A != 32)&(base.B2i32(A == 11)|base.B2i32(uint32((A-14)&255) < 251)) != 0 {
		R = z
		S = s
		goto y
	}
	P = s - 1
	if P != 0 {
		s = P
		goto x
	}
	Q = z
z:
	R = Q
	S = 0
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto r
u:
	Q = 0
	goto z
}
func Fn5182(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	c := m.M
	var d, t, n, u, v, o, w, x, g, y, h, a, b, i, j, k int32
	var z, A, p, B, q, r, s, l, e int32
	d = 0
	if l0 == d {
		e = d
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	switch t | 32 - 99 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		e = d
	case 6:
		a = 8547903
		b = l0
		goto a
	case 10:
		goto g
	case 11:
		goto h
	case 15:
		goto i
	case 16:
		goto j
	}
b:
	m.StepsLeft = f
	return e
a:
	i = b + 1
	if i != a {
		goto k
	}
l:
	s = 0
m:
	l = s
d:
	e = base.B2i32(l == 0)
	goto b
c:
	a = h
	b = l0
	goto a
j:
	h = 8728655
	goto c
i:
	h = 8398659
	goto c
h:
	x = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	if x&223 != 79 {
		e = d
		goto b
	}
	g = l0 + 2
	y = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	switch y | 32 - 104 {
	case 0:
		a = 8635511
		b = g
		goto a
	default:
		e = d
		goto b
	case 10:
		goto n
	case 11:
		goto o
	case 15:
		goto p
	}
g:
	h = 8675860
	goto c
f:
	v = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	switch v | 32 - 101 {
	case 0:
		goto q
	default:
		e = d
		goto b
	case 4:
		a = 8743739
		b = l0 + 1
		goto a
	}
e:
	n = l0 + 1
	u = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	switch u | 32 - 104 {
	case 0:
		a = 8744562
		b = n
		goto a
	default:
		e = d
		goto b
	case 7:
	}
	a = 8457572
	b = n
	goto a
q:
	o = l0 + 2
	w = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	switch w | 32 - 99 {
	case 0:
		a = 8659563
		b = o
		goto a
	default:
		e = d
		goto b
	case 3:
	}
	a = 8540551
	b = o
	goto a
p:
	a = 8547848
	b = g
	goto a
o:
	a = 8701530
	b = g
	goto a
n:
	a = 8636316
	b = g
	goto a
k:
	if i == 0 {
		goto r
	}
	if a == 0 {
		goto s
	}
	j = i
	k = a
t:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	z = int32(*(*uint8)(unsafe.Add(c, uint32(j))))
	A = int32(*(*uint8)(unsafe.Add(c, uint32(z)+uint32(_consts[48]))))
	p = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	B = int32(*(*uint8)(unsafe.Add(c, uint32(p)+uint32(_consts[48]))))
	q = A - B
	if q != 0 {
		s = q
		goto m
	}
	r = 1
	if p != 0 {
		j = j + r
		k = k + r
		goto t
	}
	goto l
r:
	l = -1
	goto d
s:
	l = 1
	goto d
}
func Fn5304(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, G, H, I, y, J, h, K, L, o, N, O, i, P, Q, p int32
	var q, R, S, r, c, T, d, z, U, A, V, W, X, s, t, Y int32
	var Z, j, aa, ab, u, v, ac, ad, w, e, ae, f, B, af, C, ag int32
	var ah, k, D, l, g, E, x, F int32
	n = -1
	if l0 == 0 {
		l = n
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 0 {
		l = n
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto a
	}
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	y = Fn5280(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if y < 0 {
		l = n
		goto b
	}
	if y != 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L == 0 {
		goto a
	}
	o = 0
	if h == o {
		i = o
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if N&3 != 0 {
		i = o
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = O
g:
	if uint32(i) <= 2147483646 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	m.StepsLeft = b
	return -1
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = g + E
	if base.B2i32(E < 0)^base.B2i32(x < g) != 0 {
		goto n
	}
	F = x
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F
	m.StepsLeft = b
	return g
b:
	m.StepsLeft = b
	return l
h:
	if k == -1 {
		goto p
	}
	D = 0 - k
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D
	l = k
	goto b
a:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 0
	if s == t {
		j = t
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s)+20)))
	if Y&3 != 0 {
		j = t
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+8))
	j = Z
i:
	if uint32(j) <= 2147483646 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	m.StepsLeft = b
	return -1
c:
	m.StepsLeft = b
	return 0
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = 0
	if p == q {
		r = q
		goto j
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+20)))
	if R&3 != 0 {
		r = q
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	r = S
j:
	m.StepsLeft = b - 1
	c = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, Q, r, i)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if c < 0 {
		k = c
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = 0
	if base.B2i32(d == z)|base.B2i32(c == z) != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if U&3 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(A) < uint32(c) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A - c
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = V + c
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W - c
e:
	g = c
	goto d
r:
	g = 0
	goto d
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 0
	if u == v {
		w = v
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u)+20)))
	if ac&3 != 0 {
		w = v
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	w = ad
k:
	m.StepsLeft = b - 1
	e = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, ab, w, j)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if e < 0 {
		k = e
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = 0
	if base.B2i32(f == B)|base.B2i32(e == B) != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if af&3 != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(C) < uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C - e
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ag + e
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah - e
f:
	g = e
	goto d
p:
	D = 1546
	goto q
n:
	F = x>>31 ^ -2147483648
	goto o
}
func Fn5443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, q, r, g, l, n, s, i, e, t, u, v, w, o, x, y int32
	var z, A, c, B, d, C, j, D, E, k, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, p, T, U, V, W, f int32
	_, _, _, _, _ = D, G, L, P, R
	h = 0
	if l1 == h {
		goto h
	}
	if l2 != 0 {
		i = h
		e = h
		goto e
	}
	if l0 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if q == 13 {
		g = 4
		goto g
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if r == 0 {
		goto f
	}
	g = 0
g:
	l = 1
	n = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if n == 0 {
		i = g
		e = l
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(n)+4))
	i = g | base.B2i32(s == 2)
	e = l
e:
	if l1 == 0 {
		goto i
	}
	if e != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if 1 < uint32(v-3) {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if w != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	if o == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	z = Fn5058(m, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
c:
	m.StepsLeft = a
	return f
h:
	m.StepsLeft = a
	return 0
f:
	g = 2
	goto g
i:
	m.StepsLeft = a - 1
	t = Fn5058(m, 8993003)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		f = t
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	c = Fn5159(m, 50)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
l:
	f = 0
	goto c
j:
	m.StepsLeft = a - 1
	x = Fn5058(m, 8993003)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto c
k:
	d = l1
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+4))
	switch C - 3 {
	case 0, 1:
		goto n
	case 2:
		goto o
	default:
	}
b:
	p = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if p != 0 {
		d = p
		goto m
	}
	m.StepsLeft = a - 1
	T = Fn5161(m, c)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5162(m, c)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = T
	goto c
p:
	m.StepsLeft = a - 1
	Fn5162(m, c)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto l
o:
	if e == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	L = Fn5172(m, c, 8932008, 1)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	P = Fn5173(m, c, O)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn5172(m, c, 8852525, 1)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
n:
	j = *(*int32)(unsafe.Add(b, uint32(d)+40))
	if j == 0 {
		goto b
	}
	if e == 0 {
		goto r
	}
	m.StepsLeft = a - 1
	k = Fn5294(m, j, i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	G = Fn5173(m, c, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[49]))
	m.StepsLeft = a - 1
	m.T0[I].(func(*base.Module, int32))(m, k)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = a - 1
	D = Fn5173(m, c, j)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = a - 1
	Fn5441(m, c, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, j, b, k, l, n, o, p, g, h, q, r, s, t, f, u int32
	var i, v, w, x, y, z, A, B, C, D, d int32
	_, _, _ = q, v, x
	e = 0
	j = m.G0
	b = j - 112
	m.G0 = b
	if l1 == e {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if k != 1 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(c, uint32(l1)+4))
	if l != 18 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(c, uint32(l1)+8))
	m.StepsLeft = a - 1
	o = Fn5483(m, l0, n, b+108)
	c = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o < 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(b)+108))
	if g != 0 {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(b)+32)) = h
	m.StepsLeft = a - 1
	q = Fn18554(m, b+48, 50, 8503299, b+32)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
e:
	m.StepsLeft = a - 1
	s = Fn5474(m, l0, b+48, b+108)
	c = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s < 0 {
		goto f
	}
	f = 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(c, uint32(b)+108))
	if u != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(c, uint32(l1)+8))
	m.StepsLeft = a - 1
	C = Fn5425(m, l0, B, b+48)
	c = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = C
a:
	m.G0 = b + 112
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
d:
	*(*int64)(unsafe.Add(c, uint32(b)+48)) = 32770348699510116
	goto e
f:
	d = 0
	goto a
h:
	if f == 1001 {
		goto i
	}
	i = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	if i == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(c, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = i
	m.StepsLeft = a - 1
	x = Fn18554(m, b+48, 50, 8756833, b+16)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	z = Fn5474(m, l0, b+48, b+108)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if 0 <= z {
		f = f + 1
		goto g
	}
	d = 0
	goto a
i:
	d = 0
	goto a
j:
	*(*int32)(unsafe.Add(c, uint32(b))) = f
	m.StepsLeft = a - 1
	v = Fn18554(m, b+48, 50, 8756809, b)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5582(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, d, r, s, g, t, u, v, w, x int32
	var y, z, A, B, C, D, E, h, e, F, i int32
	var f, j int64
	k = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	q = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	d = m.T0[q].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	if l1 != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
d:
	if l1 == 0 {
		i = 0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	m.StepsLeft = b - 1
	Fn5520(m, n, 0, o, 12, l1+136)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
i:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = E * 40
	if h != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	if l1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
b:
	i = c
	goto c
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = 42949672960
	s = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	g = m.T0[s].(func(*base.Module, int32) int32)(m, 400)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	if g != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	m.StepsLeft = b - 1
	Fn5520(m, w, 0, x, 12, l1+136)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
j:
	base.MemoryFill(m, g, int32(0), h)
	goto k
	goto b
}
func Fn5584(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, e, z, k, f, o, A, B, l, C, D, E, F, p, G int32
	var H, I, J, g, q, r, s, K, t, u, L, n, N, O, v, w int32
	var h, P, Q, R, i, x, S, d int32
	var j float64
	c = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch y - 1 {
	case 0, 8:
		goto e
	default:
		d = c
	}
b:
	m.StepsLeft = b
	return d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == 0 {
		d = c
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z <= 0 {
		d = c
		goto b
	}
	k = 0
	f = c
	o = c
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(A+k)))
	m.StepsLeft = b - 1
	l = Fn5477(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto h
	}
c:
	i = f
d:
	x = o + 1
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if x < S {
		k = k + 4
		f = i
		o = x
		goto f
	}
	d = i
	goto b
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	D = Fn5588(m, l0, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5561(m, l0, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	G = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5589(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J != 0 {
		d = p
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < g {
		goto i
	}
	n = p
j:
	j = *(*float64)(unsafe.Add(a, uint32(n)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5562(m, N, n)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if base.F64_eq(j, j) != 0 {
		goto k
	}
	if l3 != 0 {
		goto l
	}
	w = f
m:
	i = w
	goto d
i:
	q = 1
	r = g - q
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != q {
		goto n
	}
	t = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	u = s + r<<2
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	n = L
	goto j
n:
	K = *(*int32)(unsafe.Add(a, uint32(s+g<<2-8)))
	t = K
	goto o
k:
	if l3 != 0 {
		goto p
	}
	v = base.F64_ne(l2, j)
q:
	if v != 0 {
		i = f
		goto d
	}
	m.StepsLeft = b
	return 1
p:
	v = base.F64_eq(l2, j)
	goto q
l:
	w = 1
	goto m
h:
	P = *(*int32)(unsafe.Add(a, uint32(h)+132))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+128))
	m.StepsLeft = b - 1
	Fn5520(m, P, 0, Q, 12, h+136)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5587(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, H, v, k, I, w, n, x, e, o, y, p, z, q, A, B int32
	var g, h, i, C, r, l, D, f, j, s, J, t, E, u, c, F int32
	var G, K int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H != 9 {
		goto g
	}
	if l0 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto c
	}
	k = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if I == 1 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if w != 0 {
		k = w
		goto h
	}
c:
	n = 0
j:
	if n != 0 {
		e = n
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		c = d
		goto a
	}
	e = x
d:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 18 < uint32(o) {
		c = d
		goto a
	}
	y = int32(1) << (uint(o) % 32)
	if y&408 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if q == 0 {
		c = d
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if A == 0 {
		c = d
		goto a
	}
	F = q
	G = A
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	m.StepsLeft = b
	return K<<8 | G
a:
	m.StepsLeft = b
	return c
g:
	e = l0
	goto d
i:
	n = k
	goto j
m:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B == 0 {
		c = d
		goto a
	}
	g = B
	h = d
	i = 2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 1 < uint32(C-3) {
		f = h
		j = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if r == 0 {
		f = h
		j = i
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if l == 0 {
		f = h
		j = i
		goto b
	}
	if i == 1 {
		goto n
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if D != 0 {
		goto o
	}
	f = l
	j = 1
b:
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if s == 0 {
		goto f
	}
	switch C - 5 {
	case 0, 9:
		goto f
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if J != 17 {
		g = s
		h = f
		i = j
		goto e
	}
f:
	if g == e {
		c = f
		goto a
	}
	t = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if E != 0 {
		g = E
		h = f
		i = j
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if u == 0 {
		c = f
		goto a
	}
	if u != e {
		t = u
		goto p
	}
	c = f
	goto a
k:
	if y&6 != 0 {
		goto m
	}
	if o != 18 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p == 0 {
		c = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if z == 0 {
		c = d
		goto a
	}
	F = p
	G = z
	goto l
o:
	c = D<<8 | l
	goto a
n:
	m.StepsLeft = b
	return l<<8 + h
}
func Fn5600(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var d, f, e, g, p, C, h, D, E, i, F, w, q, r, x, G int32
	var y, j, H, I, J, K, s, L, k, t, N, l, O, n, P, z int32
	var u, v, A, Q, B, o, R, b int32
	d = 0
	if l0 == d {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		b = d
		goto a
	}
	if l1 == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if L == l1 {
		goto g
	}
	if s == l1 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 20 < uint32(k) {
		b = d
		goto a
	}
	if int32(1)<<(uint(k)%32)&1823226 != 0 {
		goto h
	}
	if k == 2 {
		goto e
	}
	if k != 18 {
		b = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if N != 18 {
		b = t
		goto a
	}
b:
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return b
e:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = R
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l == 0 {
		b = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if O != 1 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if P == 32 {
		b = d
		goto a
	}
	z = 8444554
	if n == z {
		goto j
	}
	if n == 0 {
		goto k
	}
	u = n
	v = z
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if A != Q {
		goto m
	}
	B = 1
	if A != 0 {
		u = u + B
		v = v + B
		goto l
	}
	o = 1
c:
	if o != 0 {
		b = d
		goto a
	}
	goto e
f:
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e == 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 20 < uint32(g) {
		b = d
		goto a
	}
	if int32(1)<<(uint(g)%32)&1823226 == 0 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if h == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if E != 1 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if F == 32 {
		b = d
		goto a
	}
	w = 8444554
	if i == w {
		goto q
	}
	if i == 0 {
		goto r
	}
	q = i
	r = w
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if x != G {
		goto t
	}
	y = 1
	if x != 0 {
		q = q + y
		r = r + y
		goto s
	}
	j = 1
d:
	if j != 0 {
		b = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m.StepsLeft = c
	return J
u:
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = c
	return K
n:
	if g == 2 {
		goto u
	}
	if g != 18 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if C == 18 {
		goto b
	}
	b = p
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = c
	return D
p:
	m.StepsLeft = c
	return h
q:
	j = 1
	goto d
r:
	j = 0
	goto d
t:
	j = 0
	goto d
g:
	m.StepsLeft = c
	return s
i:
	m.StepsLeft = c
	return l
j:
	o = 1
	goto c
k:
	o = 0
	goto c
m:
	o = 0
	goto c
}
func Fn5975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, N, c, n, o, p, x, O, y, e, z, q, r, A, P, B int32
	var i, Q, R, C, j, S, s, t, u, D, T, E, f, F, g, U int32
	var V, G, W, H, X, v, h, Y, I, Z, aa, ab, ac, J, ad, K int32
	var ae, w, k, af, L, ag, ah, d int32
	l = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	if n == l3 {
		goto f
	}
	if n == 0 {
		goto g
	}
	if l3 == 0 {
		goto h
	}
	o = n
	p = l3
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	O = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if x != O {
		goto j
	}
	y = 1
	if x != 0 {
		o = o + y
		p = p + y
		goto i
	}
	e = 1
c:
	if e != 0 {
		d = l
		goto b
	}
	z = 8775412
	if z == l3 {
		goto k
	}
	if l3 == 0 {
		goto l
	}
	q = z
	r = l3
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if A != P {
		goto n
	}
	B = 1
	if A != 0 {
		q = q + B
		r = r + B
		goto m
	}
	i = 1
e:
	if i != 0 {
		d = l
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	R = *(*int32)(unsafe.Add(b, uint32(Q)+16))
	C = *(*int32)(unsafe.Add(b, uint32(R)+24))
	if C != 0 {
		goto o
	}
p:
	if l2 != 0 {
		goto q
	}
	g = l1
r:
	if l3 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	Fn5868(m, c+12, l0, g)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	J = Fn5072(m, ac, 8441106)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = J
	m.StepsLeft = a - 1
	K = Fn5072(m, J, 8987272)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = K
	w = 3004
	k = 0
	m.StepsLeft = a - 1
	Fn5859(m, l0, 2, w, g, k, K, l3, k, k, k)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if L == 0 {
		d = w
		goto b
	}
	ag = *(*int32)(unsafe.Add(b, _consts[49]))
	m.StepsLeft = a - 1
	m.T0[ag].(func(*base.Module, int32))(m, L)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = w
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
f:
	e = 1
	goto c
g:
	e = 0
	goto c
h:
	e = 0
	goto c
j:
	e = 0
	goto c
k:
	i = 1
	goto e
l:
	i = 0
	goto e
n:
	i = 0
	goto e
o:
	j = C
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if uint32(S) <= 1 {
		goto u
	}
v:
	F = *(*int32)(unsafe.Add(b, uint32(j)))
	if F != 0 {
		j = F
		goto t
	}
	goto p
u:
	s = *(*int32)(unsafe.Add(b, uint32(j)+8))
	if l3 == s {
		goto w
	}
	if l3 == 0 {
		goto x
	}
	if s == 0 {
		goto y
	}
	t = l3
	u = s
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if D != T {
		goto A
	}
	E = 1
	if D != 0 {
		t = t + E
		u = u + E
		goto z
	}
	f = 1
d:
	if f != 0 {
		d = l
		goto b
	}
	goto v
w:
	f = 1
	goto d
x:
	f = 0
	goto d
y:
	f = 0
	goto d
A:
	f = 0
	goto d
q:
	g = l2
	goto r
s:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	Fn5868(m, c+8, l0, g)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	G = Fn5072(m, V, 8440988)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = G
	m.StepsLeft = a - 1
	H = Fn5072(m, G, 8987272)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = H
	v = 3004
	h = 0
	m.StepsLeft = a - 1
	Fn5859(m, l0, 2, v, g, h, H, h, h, h, h)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if I == 0 {
		d = v
		goto b
	}
	Z = *(*int32)(unsafe.Add(b, _consts[49]))
	m.StepsLeft = a - 1
	m.T0[Z].(func(*base.Module, int32))(m, I)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa == 0 {
		d = v
		goto b
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn6057(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c := m.M
	var x, f, y, e, o, z, p, a, q, r, s, t, j, A, g, B int32
	var C, D, E, k, u, l, F, h, G, v, n, w, b, i, H, I int32
	var J, K int32
	x = m.G0
	f = x - 32
	m.G0 = f
	y = *(*int32)(unsafe.Add(c, uint32(l0)+84))
	if y != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(c, uint32(e)+16))
	z = *(*int32)(unsafe.Add(c, uint32(e)+20))
	if uint32(o) < uint32(z) {
		goto i
	}
	g = *(*int32)(unsafe.Add(c, uint32(e)))
	if g == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(c, uint32(g)+12))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(c, uint32(e)+12))
	*(*int32)(unsafe.Add(c, uint32(f)+28)) = 64
	m.StepsLeft = d - 1
	D = Fn5279(m, g, f+28, 1)
	c = m.M
	d = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(c, uint32(g)+16))
	u = 0
	if base.B2i32(k == u)|base.B2i32(e == u) != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(c, uint32(k)))
	*(*int32)(unsafe.Add(c, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(c, uint32(e)+16)) = o - C + l
	F = *(*int32)(unsafe.Add(c, uint32(k)+8))
	*(*int32)(unsafe.Add(c, uint32(e)+20)) = l + F
j:
	if D != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(c, uint32(e)+16))
	J = *(*int32)(unsafe.Add(c, uint32(e)+20))
	if uint32(J) <= uint32(I) {
		goto c
	}
	m.StepsLeft = d - 1
	Fn6054(m, l0, 1, 8818557)
	c = m.M
	d = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
c:
	m.G0 = f + 32
	m.StepsLeft = d
	return
i:
	switch l1 - 1 {
	case 0:
		goto l
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		p = 8643285
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 17:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	case 20:
		goto w
	case 22:
		goto x
	case 23:
		goto y
	case 24:
		goto z
	case 31:
		goto A
	case 32:
		goto B
	case 33:
		goto C
	case 35, 36:
		goto D
	case 37:
		goto E
	case 38:
		goto F
	case 42:
		goto G
	case 43:
		goto H
	case 45:
		goto I
	case 47:
		goto J
	case 48:
		goto K
	case 49:
		goto L
	case 50:
		goto M
	case 51:
		goto N
	case 53:
		goto O
	case 54:
		goto P
	case 55:
		goto Q
	case 56:
		goto R
	case 58:
		goto S
	case 59:
		goto T
	case 60:
		goto U
	case 61:
		goto V
	case 63:
		goto W
	case 66:
		goto X
	case 68:
		goto Y
	case 69:
		goto Z
	case 70:
		goto aa
	case 72:
		goto ab
	case 73:
		goto ac
	case 74:
		goto ad
	case 77:
		goto ae
	case 78:
		goto af
	case 79:
		goto ag
	case 80:
		goto ah
	case 81:
		goto ai
	case 82:
		goto aj
	case 83:
		goto ak
	case 84:
		goto al
	case 85:
		goto am
	case 87:
		goto an
	case 88:
		goto ao
	case 91:
		goto ap
	case 94:
		goto aq
	case 95:
		goto ar
	case 109:
		goto as
	case 113:
		goto at
	case 114:
		goto e
	case 115:
		goto au
	case 116:
		goto av
	case 117:
		goto aw
	default:
	}
	switch l1 - 1500 {
	case 0:
		goto ax
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	case 4:
		goto aB
	case 5:
		goto aC
	case 6:
		goto aD
	case 7:
		goto aE
	case 8:
		goto aF
	case 9:
		goto aG
	case 10:
		goto aH
	case 11:
		goto aI
	case 12:
		goto aJ
	case 13:
		goto aK
	case 14:
		goto aL
	case 15:
		goto e
	case 16:
		goto aM
	case 17:
		goto aN
	case 18:
		goto aO
	case 19:
		goto aP
	case 20:
		goto aQ
	case 21:
		goto aR
	case 22:
		goto aS
	case 23:
		goto aT
	case 24:
		goto aU
	case 25:
		goto aV
	case 26:
		goto aW
	case 27:
		goto aX
	case 28:
		goto aY
	case 29:
		goto aZ
	case 30:
		goto a0
	case 31:
		goto a1
	case 32:
		goto a2
	case 33:
		goto a3
	case 34:
		goto a4
	case 35:
		goto a5
	case 36:
		goto a6
	case 37:
		goto a7
	case 38:
		goto a8
	case 39:
		goto a9
	case 40:
		goto ba
	case 41:
		goto bb
	case 42:
		goto bc
	case 43:
		goto bd
	case 44:
		goto be
	case 45:
		goto bf
	case 46:
		goto bg
	case 47:
		goto bh
	case 48:
		goto bi
	case 49:
		goto bj
	case 50:
		goto bk
	case 51:
		goto bl
	case 52:
		goto bm
	case 53:
		goto bn
	case 54:
		goto bo
	case 55:
		goto bp
	case 56:
		goto bq
	case 57:
		goto br
	default:
	}
m:
	p = 8685804
p:
	a = p
a:
	q = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	*(*int32)(unsafe.Add(c, uint32(f))) = a
	if q != 0 {
		goto bs
	}
	r = 1
bt:
	if l1 == 32 {
		goto bu
	}
	s = 3
bv:
	if q != 0 {
		goto bw
	}
	t = 3
bx:
	j = 0
	m.StepsLeft = d - 1
	Fn6051(m, l0, r, l1, t, j, j, j, j, 8965463, f)
	c = m.M
	d = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto c
br:
	a = 8597953
	goto a
bq:
	a = 8399813
	goto a
bp:
	a = 8652956
	goto a
bo:
	a = 8652985
	goto a
bn:
	a = 8605598
	goto a
bm:
	a = 8733502
	goto a
bl:
	a = 8728577
	goto a
bk:
	a = 8451597
	goto a
bj:
	a = 8524299
	goto a
bi:
	a = 8599226
	goto a
bh:
	a = 8420737
	goto a
bg:
	a = 8524377
	goto a
bf:
	a = 8524104
	goto a
be:
	a = 8522933
	goto a
bd:
	a = 8391520
	goto a
bc:
	a = 8606615
	goto a
bb:
	a = 8421076
	goto a
ba:
	a = 8471088
	goto a
a9:
	a = 8607022
	goto a
a8:
	a = 8593678
	goto a
a7:
	a = 8683361
	goto a
a6:
	a = 8667499
	goto a
a5:
	a = 8722888
	goto a
a4:
	a = 8470213
	goto a
a3:
	a = 8568312
	goto a
a2:
	a = 8725420
	goto a
a1:
	a = 8390386
	goto a
a0:
	a = 8394152
	goto a
aZ:
	a = 8726770
	goto a
aY:
	a = 8705228
	goto a
aX:
	a = 8706635
	goto a
aW:
	a = 8680723
	goto a
aV:
	a = 8522593
	goto a
aU:
	a = 8393939
	goto a
aT:
	a = 8705252
	goto a
aS:
	a = 8593605
	goto a
aR:
	a = 8622087
	goto a
aQ:
	a = 8613651
	goto a
aP:
	a = 8486946
	goto a
aO:
	a = 8496680
	goto a
aN:
	a = 8394278
	goto a
aM:
	a = 8522230
	goto a
aL:
	a = 8600233
	goto a
aK:
	a = 8470161
	goto a
aJ:
	a = 8683709
	goto a
aI:
	a = 8470334
	goto a
aH:
	a = 8462963
	goto a
aG:
	a = 8523588
	goto a
aF:
	a = 8748090
	goto a
aE:
	a = 8493460
	goto a
aD:
	a = 8743238
	goto a
aC:
	a = 8393028
	goto a
aB:
	a = 8685995
	goto a
aA:
	a = 8517759
	goto a
az:
	a = 8680344
	goto a
ay:
	a = 8744721
	goto a
ax:
	a = 8525350
	goto a
s:
	a = 8531188
	goto a
A:
	a = 8630440
	goto a
av:
	a = 8391551
	goto a
au:
	a = 8499766
	goto a
e:
	a = 8438878
	goto a
at:
	a = 8748355
	goto a
ah:
	a = 8630101
	goto a
as:
	a = 8622186
	goto a
ar:
	a = 8575063
	goto a
am:
	a = 8606215
	goto a
al:
	a = 8749072
	goto a
o:
	a = 8439147
	goto a
n:
	a = 8390406
	goto a
ae:
	a = 8927386
	goto a
af:
	a = 8673768
	goto a
B:
	a = 8943376
	goto a
C:
	a = 8931878
	goto a
ad:
	a = 8930855
	goto a
ac:
	a = 8710755
	goto a
U:
	a = 8728755
	goto a
x:
	a = 8930872
	goto a
ai:
	a = 8667909
	goto a
R:
	a = 8728293
	goto a
Q:
	a = 8736008
	goto a
S:
	a = 8734956
	goto a
aq:
	a = 8727925
	goto a
T:
	a = 8449871
	goto a
aw:
	a = 8450011
	goto a
aj:
	a = 8728218
	goto a
ab:
	a = 8930842
	goto a
w:
	a = 8449950
	goto a
P:
	a = 8728372
	goto a
O:
	a = 8728410
	goto a
Y:
	a = 8728255
	goto a
N:
	a = 8728332
	goto a
M:
	a = 8568610
	goto a
X:
	a = 8568570
	goto a
L:
	a = 8568528
	goto a
ap:
	a = 8720928
	goto a
ak:
	a = 8735892
	goto a
K:
	a = 8569012
	goto a
J:
	a = 8659284
	goto a
W:
	a = 8674301
	goto a
I:
	a = 8673042
	goto a
ag:
	a = 8909037
	goto a
aa:
	a = 8623903
	goto a
Z:
	a = 8624054
	goto a
V:
	a = 8436088
	goto a
H:
	a = 8728475
	goto a
G:
	a = 8728445
	goto a
E:
	a = 8490540
	goto a
F:
	a = 8728551
	goto a
an:
	a = 8449908
	goto a
D:
	a = 8728522
	goto a
ao:
	a = 8545180
	goto a
z:
	a = 8930897
	goto a
y:
	a = 8673426
	goto a
v:
	a = 8620369
	goto a
u:
	a = 8620339
	goto a
t:
	a = 8439092
	goto a
l:
	a = 8523913
	goto a
r:
	a = 8644154
	goto a
q:
	a = 8643320
	goto a
bs:
	r = 5
	goto bt
bu:
	s = 2
	goto bv
bw:
	t = s
	goto bx
d:
	m.StepsLeft = d
	return
k:
	h = *(*int32)(unsafe.Add(c, uint32(g)+28))
	switch h - 1524 {
	case 0:
		goto by
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto f
	case 19:
		n = 2
		goto g
	default:
	}
	if h != 1500 {
		goto f
	}
by:
	G = *(*int32)(unsafe.Add(c, uint32(l0)+104))
	if G != 0 {
		goto bz
	}
	v = 1
bA:
	n = v
g:
	switch h - 1 {
	case 0:
		goto bB
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto bC
	case 3:
		goto bD
	case 4:
		goto bE
	case 5:
		w = 8643285
		goto bF
	case 6:
		goto bG
	case 7:
		goto bH
	case 8:
		goto bI
	case 17:
		goto bJ
	case 18:
		goto bK
	case 19:
		goto bL
	case 20:
		goto bM
	case 22:
		goto bN
	case 23:
		goto bO
	case 24:
		goto bP
	case 31:
		goto bQ
	case 32:
		goto bR
	case 33:
		goto bS
	case 35, 36:
		goto bT
	case 37:
		goto bU
	case 38:
		goto bV
	case 42:
		goto bW
	case 43:
		goto bX
	case 45:
		goto bY
	case 47:
		goto bZ
	case 48:
		goto b0
	case 49:
		goto b1
	case 50:
		goto b2
	case 51:
		goto b3
	case 53:
		goto b4
	case 54:
		goto b5
	case 55:
		goto b6
	case 56:
		goto b7
	case 58:
		goto b8
	case 59:
		goto b9
	case 60:
		goto ca
	case 61:
		goto cb
	case 63:
		goto cc
	case 66:
		goto cd
	case 68:
		goto ce
	case 69:
		goto cf
	case 70:
		goto cg
	case 72:
		goto ch
	case 73:
		goto ci
	case 74:
		goto cj
	case 77:
		goto ck
	case 78:
		goto cl
	case 79:
		goto cm
	case 80:
		goto cn
	case 81:
		goto co
	case 82:
		goto cp
	case 83:
		goto cq
	case 84:
		goto cr
	case 85:
		goto cs
	case 87:
		goto ct
	case 88:
		goto cu
	case 91:
		goto cv
	case 94:
		goto cw
	case 95:
		goto cx
	case 109:
		goto cy
	case 113:
		goto cz
	case 114:
		goto h
	case 115:
		goto cA
	case 116:
		goto cB
	case 117:
		goto cC
	default:
	}
	switch h - 1500 {
	case 0:
		goto cD
	case 1:
		goto cE
	case 2:
		goto cF
	case 3:
		goto cG
	case 4:
		goto cH
	case 5:
		goto cI
	case 6:
		goto cJ
	case 7:
		goto cK
	case 8:
		goto cL
	case 9:
		goto cM
	case 10:
		goto cN
	case 11:
		goto cO
	case 12:
		goto cP
	case 13:
		goto cQ
	case 14:
		goto cR
	case 15:
		goto h
	case 16:
		goto cS
	case 17:
		goto cT
	case 18:
		goto cU
	case 19:
		goto cV
	case 20:
		goto cW
	case 21:
		goto cX
	case 22:
		goto cY
	case 23:
		goto cZ
	case 24:
		goto c0
	case 25:
		goto c1
	case 26:
		goto c2
	case 27:
		goto c3
	case 28:
		goto c4
	case 29:
		goto c5
	case 30:
		goto c6
	case 31:
		goto c7
	case 32:
		goto c8
	case 33:
		goto c9
	case 34:
		goto da
	case 35:
		goto db
	case 36:
		goto dc
	case 37:
		goto dd
	case 38:
		goto de
	case 39:
		goto df
	case 40:
		goto dg
	case 41:
		goto dh
	case 42:
		goto di
	case 43:
		goto dj
	case 44:
		goto dk
	case 45:
		goto dl
	case 46:
		goto dm
	case 47:
		goto dn
	case 48:
		goto do
	case 49:
		goto dp
	case 50:
		goto dq
	case 51:
		goto dr
	case 52:
		goto ds
	case 53:
		goto dt
	case 54:
		goto du
	case 55:
		goto dv
	case 56:
		goto dw
	case 57:
		goto dx
	default:
	}
bC:
	w = 8685804
bF:
	b = w
b:
	i = 0
	*(*int32)(unsafe.Add(c, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(c, uint32(f)+16)) = b
	m.StepsLeft = d - 1
	Fn6051(m, l0, 8, h, n, i, i, i, i, 8965463, f+16)
	c = m.M
	d = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	goto c
f:
	n = 3
	goto g
bz:
	v = 2
	goto bA
dx:
	b = 8597953
	goto b
dw:
	b = 8399813
	goto b
dv:
	b = 8652956
	goto b
du:
	b = 8652985
	goto b
dt:
	b = 8605598
	goto b
ds:
	b = 8733502
	goto b
dr:
	b = 8728577
	goto b
dq:
	b = 8451597
	goto b
dp:
	b = 8524299
	goto b
do:
	b = 8599226
	goto b
dn:
	b = 8420737
	goto b
dm:
	b = 8524377
	goto b
dl:
	b = 8524104
	goto b
dk:
	b = 8522933
	goto b
dj:
	b = 8391520
	goto b
di:
	b = 8606615
	goto b
dh:
	b = 8421076
	goto b
dg:
	b = 8471088
	goto b
df:
	b = 8607022
	goto b
de:
	b = 8593678
	goto b
dd:
	b = 8683361
	goto b
dc:
	b = 8667499
	goto b
db:
	b = 8722888
	goto b
da:
	b = 8470213
	goto b
c9:
	b = 8568312
	goto b
c8:
	b = 8725420
	goto b
c7:
	b = 8390386
	goto b
c6:
	b = 8394152
	goto b
c5:
	b = 8726770
	goto b
c4:
	b = 8705228
	goto b
c3:
	b = 8706635
	goto b
c2:
	b = 8680723
	goto b
c1:
	b = 8522593
	goto b
c0:
	b = 8393939
	goto b
cZ:
	b = 8705252
	goto b
cY:
	b = 8593605
	goto b
cX:
	b = 8622087
	goto b
cW:
	b = 8613651
	goto b
cV:
	b = 8486946
	goto b
cU:
	b = 8496680
	goto b
cT:
	b = 8394278
	goto b
cS:
	b = 8522230
	goto b
cR:
	b = 8600233
	goto b
cQ:
	b = 8470161
	goto b
cP:
	b = 8683709
	goto b
cO:
	b = 8470334
	goto b
cN:
	b = 8462963
	goto b
cM:
	b = 8523588
	goto b
cL:
	b = 8748090
	goto b
cK:
	b = 8493460
	goto b
cJ:
	b = 8743238
	goto b
cI:
	b = 8393028
	goto b
cH:
	b = 8685995
	goto b
cG:
	b = 8517759
	goto b
cF:
	b = 8680344
	goto b
cE:
	b = 8744721
	goto b
cD:
	b = 8525350
	goto b
bI:
	b = 8531188
	goto b
bQ:
	b = 8630440
	goto b
cB:
	b = 8391551
	goto b
cA:
	b = 8499766
	goto b
h:
	b = 8438878
	goto b
cz:
	b = 8748355
	goto b
cn:
	b = 8630101
	goto b
cy:
	b = 8622186
	goto b
cx:
	b = 8575063
	goto b
cs:
	b = 8606215
	goto b
cr:
	b = 8749072
	goto b
bE:
	b = 8439147
	goto b
bD:
	b = 8390406
	goto b
ck:
	b = 8927386
	goto b
cl:
	b = 8673768
	goto b
bR:
	b = 8943376
	goto b
bS:
	b = 8931878
	goto b
cj:
	b = 8930855
	goto b
ci:
	b = 8710755
	goto b
ca:
	b = 8728755
	goto b
bN:
	b = 8930872
	goto b
co:
	b = 8667909
	goto b
b7:
	b = 8728293
	goto b
b6:
	b = 8736008
	goto b
b8:
	b = 8734956
	goto b
cw:
	b = 8727925
	goto b
b9:
	b = 8449871
	goto b
cC:
	b = 8450011
	goto b
cp:
	b = 8728218
	goto b
ch:
	b = 8930842
	goto b
bM:
	b = 8449950
	goto b
b5:
	b = 8728372
	goto b
b4:
	b = 8728410
	goto b
ce:
	b = 8728255
	goto b
b3:
	b = 8728332
	goto b
b2:
	b = 8568610
	goto b
cd:
	b = 8568570
	goto b
b1:
	b = 8568528
	goto b
cv:
	b = 8720928
	goto b
cq:
	b = 8735892
	goto b
b0:
	b = 8569012
	goto b
bZ:
	b = 8659284
	goto b
cc:
	b = 8674301
	goto b
bY:
	b = 8673042
	goto b
cm:
	b = 8909037
	goto b
cg:
	b = 8623903
	goto b
cf:
	b = 8624054
	goto b
cb:
	b = 8436088
	goto b
bX:
	b = 8728475
	goto b
bW:
	b = 8728445
	goto b
bU:
	b = 8490540
	goto b
bV:
	b = 8728551
	goto b
ct:
	b = 8449908
	goto b
bT:
	b = 8728522
	goto b
cu:
	b = 8545180
	goto b
bP:
	b = 8930897
	goto b
bO:
	b = 8673426
	goto b
bL:
	b = 8620369
	goto b
bK:
	b = 8620339
	goto b
bJ:
	b = 8439092
	goto b
bB:
	b = 8523913
	goto b
bH:
	b = 8644154
	goto b
bG:
	b = 8643320
	goto b
}
func Fn6459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, t, e, K, L, f, u, v, w, x, n, o, y, g int32
	var z, p, h, i, j, A, B, C, D, k, E, q, F, G, H, I int32
	var r, s, N, J int32
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = base.I32_div_s(l2, int32(32))
	if l <= d {
		goto b
	}
	e = l - d
	if l0 != l1 {
		goto c
	}
d:
	f = l2 & 31
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = 2
	w = d << (uint(v) % 32)
	x = u + w
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e < v {
		r = n
		s = c
		goto a
	}
	y = 0
	g = (y - l2) & 31
	z = y - g
	p = int32(uint32(z)>>8) | z
	h = e - 1
	if d != l-2 {
		goto e
	}
	F = n
	G = c
f:
	H = G << 2
	I = *(*int32)(unsafe.Add(a, uint32(H+x)+4))
	*(*int32)(unsafe.Add(a, uint32(o+H))) = int32(uint32(F)>>(uint(f)%32)) | I<<(uint(g)%32)&p
	r = I
	s = h
a:
	*(*int32)(unsafe.Add(a, uint32(o+s<<2))) = int32(uint32(r) >> (uint(f) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
g:
	J = 1
h:
	m.StepsLeft = b
	return J
b:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	goto g
c:
	m.StepsLeft = b - 1
	K = Fn6502(m, l0, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	if K == 0 {
		J = c
		goto h
	}
	goto d
i:
	m.StepsLeft = b
	return 0
e:
	i = w + u + 4
	j = o
	A = n
	B = c
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C<<(uint(g)%32)&p | int32(uint32(A)>>(uint(f)%32))
	D = 4
	k = *(*int32)(unsafe.Add(a, uint32(i+D)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = k<<(uint(g)%32)&p | int32(uint32(C)>>(uint(f)%32))
	E = 8
	q = B + 2
	if h&-2 != q {
		i = i + E
		j = j + E
		A = k
		B = q
		goto j
	}
	if h&1 == 0 {
		r = k
		s = h
		goto a
	}
	F = k
	G = q
	goto f
}
func Fn6647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, n, t, u, v, o, w, p, x, e, y, d, z int32
	var f, q, g, A, B, C, D, h, i, r, s int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if uint32(l1) <= uint32(c) {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if uint32(l1) <= uint32(l) {
		goto e
	}
	if 1610612733 <= uint32(l1) {
		goto f
	}
	p = 3
	x = base.I32_div_u_s(l1+p, p)
	e = x << 2
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+12)))
	if y&1 != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	C = Fn11741(m, B, l, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
h:
	if h != 0 {
		i = h
		goto c
	}
	m.StepsLeft = a
	return 0
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a
	return l1
d:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if j == 0 {
		goto b
	}
	k = c - l1
	if k == 0 {
		goto b
	}
	base.MemoryFill(m, l1+j, int32(0), k)
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a
	return l1
e:
	n = l1 - c
	if n == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	base.MemoryFill(m, t+c, int32(0), n)
	*(*int32)(unsafe.Add(b, uint32(l0))) = l1
	m.StepsLeft = a
	return l1
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8587546)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 7, 524550, o, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = i
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = l1 - r
	if s == 0 {
		goto b
	}
	base.MemoryFill(m, i+r, int32(0), s)
	goto b
g:
	m.StepsLeft = a - 1
	d = Fn6423(m, e, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	q = 0
	if base.B2i32(f == q)|base.B2i32(d == q) != 0 {
		h = d
		goto h
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g != 0 {
		goto i
	}
j:
	m.StepsLeft = a - 1
	Fn6426(m, f, g, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = d
	goto c
i:
	base.MemoryCopy(m, d, f, g)
	goto j
}
func Fn6677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, l, g, h int64
	var w, c, e, n, i, x, o, y, z, A, j, p, q, B, r, C int32
	var s, D, E, t, F, u, G, f, H, I, v, J, d int32
	k = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = l1
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = k
	e = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	n = *(*int32)(unsafe.Add(b, uint32(l0)))
	if n == e {
		goto d
	}
	o = n
e:
	if l2 == 0 {
		h = k
		goto c
	}
	m.StepsLeft = a - 1
	y = Fn6631(m, c+16, c+12, c+28, l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = e
		goto b
	}
	A = *(*int32)(unsafe.Add(b, uint32(l5)+20))
	j = A & 2
	p = *(*int32)(unsafe.Add(b, uint32(c)+12))
	q = 0
	if j|base.B2i32(p == q) == q {
		goto f
	}
	if p != 0 {
		goto g
	}
	f = 0
	g = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if base.B2i32(j != f)&base.B2i32(2147483647 < uint64(g))|base.B2i32(j == f)&base.B2i32(4294967295 < uint64(g)) == f {
		h = g
		goto c
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8611721)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 223, v, v)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = f
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return d
d:
	m.StepsLeft = a - 1
	i = Fn11737(m, 8, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	if i == 0 {
		d = e
		goto b
	}
	o = i
	goto e
a:
	m.StepsLeft = a
	return 0
c:
	*(*uint32)(unsafe.Add(b, uint32(o))) = uint32(h)
	d = 1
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
	r = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, r, 8611721)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 226, s, s)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = r
	goto b
h:
	h = 0 - l
	goto c
g:
	l = *(*int64)(unsafe.Add(b, uint32(c)+16))
	if uint64(l) < 2147483649 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, t, 8611721)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 224, u, u)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = t
	goto b
}
func Fn6698(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var b, h, i, j, k, l, n, o, c int64
	var p, y, f, z, A, B, C, q, d, r, s, t, u, v, w, x int32
	var g int32
	b = l1
	p = 0
	y = m.G0
	f = y - 16
	m.G0 = f
	if 8 < uint32(l2) {
		g = p
		goto b
	}
	m.StepsLeft = e - 1
	z = Fn6688(m, l0, l2, f+12)
	a = m.M
	e = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == 0 {
		g = p
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + l2
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C + l2
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q == 0 {
		goto d
	}
	if l2 == 0 {
		c = b
		goto a
	}
	d = q + l2
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(d-r))) = uint8(b)
	h = int64(uint64(b) >> 8)
	if l2 == r {
		goto e
	}
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(d-s))) = uint8(h)
	i = int64(uint64(b) >> 16)
	if l2 == s {
		goto f
	}
	t = 3
	*(*uint8)(unsafe.Add(a, uint32(d-t))) = uint8(i)
	j = int64(uint64(b) >> 24)
	if l2 == t {
		goto g
	}
	u = 4
	*(*uint8)(unsafe.Add(a, uint32(d-u))) = uint8(j)
	k = int64(uint64(b) >> 32)
	if l2 == u {
		goto h
	}
	v = 5
	*(*uint8)(unsafe.Add(a, uint32(d-v))) = uint8(k)
	l = int64(uint64(b) >> 40)
	if l2 == v {
		goto i
	}
	w = 6
	*(*uint8)(unsafe.Add(a, uint32(d-w))) = uint8(l)
	n = int64(uint64(b) >> 48)
	if l2 == w {
		goto j
	}
	x = 7
	*(*uint8)(unsafe.Add(a, uint32(d-x))) = uint8(n)
	o = int64(uint64(b) >> 56)
	if l2 == x {
		c = o
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d-8))) = uint8(o)
	c = 0
a:
	g = base.B2i32(c == 0)
b:
	m.G0 = f + 16
	m.StepsLeft = e
	return g
c:
	m.StepsLeft = e
	return 0
d:
	g = 1
	goto b
e:
	c = h
	goto a
f:
	c = i
	goto a
g:
	c = j
	goto a
h:
	c = k
	goto a
i:
	c = l
	goto a
j:
	c = n
	goto a
}
func Fn7158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, c, h, t, u, v, w, x, f, y, i, z, j, A, g, B int32
	var k, l, C, D, d, E, F, G, H, n, I, J, o, p, K, L int32
	var N, O, P, q, Q, r, R, S, T, e int32
	s = m.G0
	c = s - 1104
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(c)+1100)) = h
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	if t == 0 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	w = m.T0[l3].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, 1024, 0, l4)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
f:
	if f < 0 {
		goto g
	}
	g = 0
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = l0 + 4
	l = c + 1024
	m.StepsLeft = a - 1
	C = Fn7133(m, B, k, c, f, l)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = g
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn8530(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		e = g
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	G = Fn8547(m, d, F, l, k)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	n = c + 1100
	m.StepsLeft = a - 1
	I = Fn8540(m, d, l1, n, l1, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+1100))
	*(*int32)(unsafe.Add(b, uint32(l2))) = o
	m.StepsLeft = a - 1
	p = Fn8544(m, d, l1+o, n)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(b, uint32(l2)))
	N = *(*int32)(unsafe.Add(b, uint32(c)+1100))
	*(*int32)(unsafe.Add(b, uint32(l2))) = L + N
	r = p
h:
	m.StepsLeft = a - 1
	Fn8531(m, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c, 1024)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c+1024, 64)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = r
b:
	m.G0 = c + 1104
	m.StepsLeft = a
	return e
d:
	e = 1
	goto b
e:
	m.StepsLeft = a - 1
	u = Fn7153(m, c, 1024, 0, l4)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		f = u
		goto f
	}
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
	i = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, i, 8538083)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 104, j, j)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = i
	goto b
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8538083)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 101, q, q)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = g
	goto h
}
func Fn7253(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bC, e, g, h, E, F, G, bD, aq, bE, H, r, ar, as, at int32
	var I, au, av, J, K, aw, ax, L, N, ay, O, P, az, Q, R, aA int32
	var aB, aC, aD, aE, aF, aG, aH, bF, S, aI, aJ, T, aK, U, V, aL int32
	var W, X, aM, Y, Z, aN, aO, aa, bG, bH, aP, bI, aQ, f, i, ab int32
	var aR, aS, bJ, c, s, t, bK, bL, j, k, d, ac, ad, aT, aU, l int32
	var n, aV, aW, ae, aX, aY, af, aZ, a0, a1, a2, a3, ag, bM, a4, a5 int32
	var ah, a6, ai, a7, a8, a9, ba, bb, u, bc, bN, v, bd, be, aj, ak int32
	var w, bf, bg, bO, x, bh, bi, bP, y, bj, bk, bl, bm, o, bn, bQ int32
	var z, bo, al, am, A, bp, bq, bR, B, br, bs, bS, C, bt, bu, bv int32
	var p, an, bT, bU, bV, D, bw, bW, bX, bx, bY, bZ, ao, b0, b1, by int32
	var b2, b3, ap, b4, b5, bz, b6, b7, bA, bB int32
	q = 0
	bC = m.G0
	e = bC - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	g = e + 12
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == q {
		goto h
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = F - 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bD&4 != 0 {
		goto i
	}
	if F == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(bF+G<<2)))
	aI = 0
	aJ = 16
	T = int32(uint32(S) >> (uint(aJ) % 32))
	if T != 0 {
		goto k
	}
	aK = aI
l:
	if T != 0 {
		goto m
	}
	U = S
n:
	V = int32(uint32(U) >> 8)
	if V != 0 {
		goto o
	}
	aL = 0
p:
	if V != 0 {
		goto q
	}
	W = U
r:
	X = int32(uint32(W) >> 4)
	if X != 0 {
		goto s
	}
	aM = 0
t:
	if X != 0 {
		goto u
	}
	Y = W
v:
	Z = int32(uint32(Y) >> 2)
	if Z != 0 {
		goto w
	}
	aN = 0
x:
	if Z != 0 {
		goto y
	}
	aO = Y
z:
	aa = G<<5 | base.B2i32(S != aI) | aK | aL | aM | aN + base.B2i32(1 < uint32(aO))
d:
	if 32769 <= aa {
		goto A
	}
	aQ = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ab = 0
	if f != 0 {
		goto B
	}
	aR = ab
C:
	if aR == 0 {
		goto D
	}
	bJ = m.G0
	c = bJ - 16
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bK&4 == 0 {
		goto E
	}
F:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j < k {
		goto G
	}
	d = k
H:
	if d <= 0 {
		u = ab
		goto I
	}
	ac = t
	ad = s
	aT = d
	aU = ab
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(ac)))
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	aV = l ^ n
	aW = 31
	ae = (l - n ^ n | aV ^ l) >> (uint(aW) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	aX = -1
	aY = ae ^ aX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	af = (n ^ (l ^ (n - l) | aV)) >> (uint(aW) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	aZ = af ^ aX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	a0 = 1
	a1 = aZ&(ae|aU&aY) | af&a0
	a2 = 4
	a3 = aT - a0
	if a3 != 0 {
		ac = ac + a2
		ad = ad + a2
		aT = a3
		aU = a1
		goto J
	}
	u = a1
I:
	if j <= k {
		o = u
		goto f
	}
	bc = j - d
	if bc&1 != 0 {
		goto K
	}
	aj = u
	ak = d
L:
	if bc == 1 {
		o = aj
		goto f
	}
	w = t + ak<<2
	bf = j - ak
	bg = aj
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if bO != 0 {
		goto N
	}
	x = -1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	bh = -1
	bi = x ^ bh
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi
	bP = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bP != 0 {
		goto P
	}
	y = bh
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	bj = y ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bj
	bk = 1
	bl = bj&bk | y&(bi&bk|bg&x)
	bm = bf - 2
	if bm != 0 {
		w = w + 8
		bf = bm
		bg = bl
		goto M
	}
	o = bl
f:
	if k <= j {
		p = o
		goto b
	}
	bn = k - d
	if bn&1 != 0 {
		goto R
	}
	al = d
	am = o
S:
	if bn == 1 {
		p = am
		goto b
	}
	A = s + al<<2
	bp = k - al
	bq = am
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if bR != 0 {
		goto U
	}
	B = -1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	br = -1
	bs = B ^ br
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	bS = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if bS != 0 {
		goto W
	}
	C = br
X:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	bt = C ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	bu = bt | C&(bs|bq&B)
	bv = bp - 2
	if bv != 0 {
		A = A + 8
		bp = bv
		bq = bu
		goto T
	}
	p = bu
b:
	an = p
g:
	if 0 <= an {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bT | 36
	D = 1
c:
	if D != 0 {
		goto Y
	}
	bB = q
Z:
	m.G0 = e + 16
	m.StepsLeft = b
	return bB
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	D = 1
	goto c
i:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < aq {
		goto aa
	}
	aG = E
ab:
	if F != 0 {
		goto ac
	}
	aH = 0
ad:
	aa = aH
	goto d
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	H = bE
	r = G
	ar = E
	as = aq
	at = E
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r != 0 {
		goto af
	}
	I = -1
ag:
	au = 0
	av = 16
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	K = int32(uint32(J) >> (uint(av) % 32))
	if K != 0 {
		goto ah
	}
	aw = au
ai:
	ax = 0
	if K != 0 {
		goto aj
	}
	L = J
ak:
	N = int32(uint32(L) >> 8)
	if N != 0 {
		goto al
	}
	ay = ax
am:
	if N != 0 {
		goto an
	}
	O = L
ao:
	P = int32(uint32(O) >> 4)
	if P != 0 {
		goto ap
	}
	az = 0
aq:
	if P != 0 {
		goto ar
	}
	Q = O
as:
	R = int32(uint32(Q) >> 2)
	if R != 0 {
		goto at
	}
	aA = 0
au:
	if R != 0 {
		goto av
	}
	aB = Q
aw:
	if r != 0 {
		goto ax
	}
	aC = aw | base.B2i32(J != ax) | ay | az | aA + base.B2i32(1 < uint32(aB))
ay:
	aD = (I^-1)&32 + ar + aC
	aE = 1
	aF = as - aE
	if aF != 0 {
		H = H + 4
		r = r - aE
		ar = aD
		as = aF
		at = I
		goto ae
	}
	aG = aD
	goto ab
af:
	I = at
	goto ag
ah:
	aw = av
	goto ai
aj:
	L = K
	goto ak
al:
	ay = 8
	goto am
an:
	O = N
	goto ao
ap:
	az = 4
	goto aq
ar:
	Q = P
	goto as
at:
	aA = 2
	goto au
av:
	aB = R
	goto aw
ax:
	aC = au
	goto ay
ac:
	aH = aG
	goto ad
j:
	aa = 0
	goto d
k:
	aK = aJ
	goto l
m:
	U = T
	goto n
o:
	aL = 8
	goto p
q:
	W = V
	goto r
s:
	aM = 4
	goto t
u:
	Y = X
	goto v
w:
	aN = 2
	goto x
y:
	aO = Z
	goto z
A:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8402689)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aP = 0
	m.StepsLeft = b - 1
	Fn11734(m, 5, 103, aP, aP)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI == 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 260
		D = 0
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	bU = Fn7247(m, aQ, l1, g)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	D = bU
	goto c
B:
	aR = i
	goto C
D:
	aS = 0
	an = base.B2i32(f == aS) - base.B2i32(i == aS)
	goto g
az:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = ag - bM
	if a4 != 0 {
		p = a4
		goto b
	}
	a5 = ag<<2 - 4
	ah = a5 + s
	a6 = ag + 1
	ai = t + a5
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = a6 - 1
	if a7 <= 0 {
		goto aB
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	ba = 4
	if a9 == a8 {
		ah = ah - ba
		a6 = a7
		ai = ai - ba
		goto aA
	}
	if uint32(a8) < uint32(a9) {
		goto aC
	}
	bb = -1
aD:
	p = bb
	goto b
E:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bL&4 == 0 {
		goto az
	}
	goto F
G:
	d = j
	goto H
aB:
	an = 0
	goto g
aC:
	bb = 1
	goto aD
K:
	bN = *(*int32)(unsafe.Add(a, uint32(t+d<<2)))
	if bN != 0 {
		goto aE
	}
	v = -1
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	bd = v ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd
	be = 1
	aj = bd&be | v&u
	ak = d + be
	goto L
aE:
	v = 0
	goto aF
N:
	x = 0
	goto O
P:
	y = 0
	goto Q
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(s+d<<2)))
	if bQ != 0 {
		goto aG
	}
	z = -1
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	bo = z ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bo
	al = d + 1
	am = bo | z&o
	goto S
aG:
	z = 0
	goto aH
U:
	B = 0
	goto V
W:
	C = 0
	goto X
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bw&1 != 0 {
		goto aI
	}
	ao = bw
aJ:
	if ao&2 != 0 {
		goto aK
	}
	ap = ao
aL:
	if ap&4 != 0 {
		goto aM
	}
	bA = ap
aN:
	bB = base.B2i32(bA == 0)
	goto Z
aI:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8410567)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bx = 0
	m.StepsLeft = b - 1
	Fn11734(m, 5, 124, bx, bx)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = bZ
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8410567)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	by = 0
	m.StepsLeft = b - 1
	Fn11734(m, 5, 123, by, by)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = b3
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8410567)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	bz = 0
	m.StepsLeft = b - 1
	Fn11734(m, 5, 122, bz, bz)
	a = m.M
	b = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bA = b7
	goto aN
}
func Fn7270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, bd, c, ag, ah, be, f, bf, n, o, p, bg, ai, bh, q, i int32
	var aj, ak, al, r, am, an, s, t, ao, ap, u, v, aq, w, x, ar int32
	var y, z, as, at, au, av, aw, ax, ay, az, bi, A, aA, aB, B, aC int32
	var C, D, aD, E, F, aE, G, H, aF, aG, j, d, g, I, J, K int32
	var bj, aH, bk, L, k, aI, aJ, aK, N, aL, aM, O, P, aN, aO, Q int32
	var R, aP, S, T, aQ, U, V, aR, aS, aT, aU, aV, aW, aX, aY, bl int32
	var W, aZ, a0, X, a1, Y, Z, a2, aa, ab, a3, ac, ad, a4, a5, ae int32
	var a6, bm, bn, a7, bo, af, bp, bq, a8, br, l, bs, bt, bu, a9, bv int32
	var bw, bx, ba, bb, by, bz, bc, bA, h int32
	e = 0
	bd = m.G0
	c = bd - 16
	m.G0 = c
	ag = 8
	m.StepsLeft = a - 1
	Fn7186(m, l0+ag, c+ag, e, e)
	b = m.M
	a = m.StepsLeft
	ah = c + 12
	if ah != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if f == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if bf == 0 {
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(b, uint32(f)+4))
	p = o - 1
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	if bg&4 != 0 {
		goto j
	}
	if o == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(b, uint32(f)))
	A = *(*int32)(unsafe.Add(b, uint32(bi+p<<2)))
	aA = 0
	aB = 16
	B = int32(uint32(A) >> (uint(aB) % 32))
	if B != 0 {
		goto l
	}
	aC = aA
m:
	if B != 0 {
		goto n
	}
	C = A
o:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto p
	}
	aD = 0
q:
	if D != 0 {
		goto r
	}
	E = C
s:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto t
	}
	aE = 0
u:
	if F != 0 {
		goto v
	}
	G = E
w:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto x
	}
	aF = 0
y:
	if H != 0 {
		goto z
	}
	aG = G
A:
	j = p<<5 | base.B2i32(A != aA) | aC | aD | aE | aF + base.B2i32(1 < uint32(aG))
e:
	d = base.I32_div_s(j+7, int32(8))
	if uint32(j+14) < 15 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	I = 0
	J = *(*int32)(unsafe.Add(b, uint32(g)+4))
	K = J - 1
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if bj&4 != 0 {
		goto B
	}
	if J == 0 {
		goto C
	}
	bl = *(*int32)(unsafe.Add(b, uint32(g)))
	W = *(*int32)(unsafe.Add(b, uint32(bl+K<<2)))
	aZ = 0
	a0 = 16
	X = int32(uint32(W) >> (uint(a0) % 32))
	if X != 0 {
		goto D
	}
	a1 = aZ
E:
	if X != 0 {
		goto F
	}
	Y = W
G:
	Z = int32(uint32(Y) >> 8)
	if Z != 0 {
		goto H
	}
	a2 = 0
I:
	if Z != 0 {
		goto J
	}
	aa = Y
K:
	ab = int32(uint32(aa) >> 4)
	if ab != 0 {
		goto L
	}
	a3 = 0
M:
	if ab != 0 {
		goto N
	}
	ac = aa
O:
	ad = int32(uint32(ac) >> 2)
	if ad != 0 {
		goto P
	}
	a4 = 0
Q:
	if ad != 0 {
		goto R
	}
	a5 = ac
S:
	ae = K<<5 | base.B2i32(W != aZ) | a1 | a2 | a3 | a4 + base.B2i32(1 < uint32(a5))
f:
	a6 = 14
	if uint32(a6) < uint32(ae+a6) {
		goto T
	}
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8633291)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	a7 = 0
	m.StepsLeft = a - 1
	Fn11734(m, 5, 102, a7, a7)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	h = e
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
h:
	be = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	*(*int32)(unsafe.Add(b, uint32(ah))) = be
	goto i
T:
	if l1 == 0 {
		goto d
	}
	if l3 == 0 {
		goto U
	}
	m.StepsLeft = a - 1
	l = Fn11736(m, d, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if l == 0 {
		h = e
		goto b
	}
	bt = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d < 0 {
		goto V
	}
	m.StepsLeft = a - 1
	bu = Fn6509(m, bt, l, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	a9 = bu
W:
	if 0 <= a9 {
		bb = l
		goto g
	}
	m.StepsLeft = a - 1
	Fn11740(m, l, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
X:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8633291)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bc = 0
	m.StepsLeft = a - 1
	Fn11734(m, 5, 106, bc, bc)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	h = e
	goto b
j:
	ai = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if 0 < ai {
		goto Y
	}
	ay = n
Z:
	if o != 0 {
		goto aa
	}
	az = 0
ab:
	j = az
	goto e
Y:
	bh = *(*int32)(unsafe.Add(b, uint32(f)))
	q = bh
	i = p
	aj = n
	ak = ai
	al = n
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != 0 {
		goto ad
	}
	r = -1
ae:
	am = 0
	an = 16
	s = *(*int32)(unsafe.Add(b, uint32(q)))
	t = int32(uint32(s) >> (uint(an) % 32))
	if t != 0 {
		goto af
	}
	ao = am
ag:
	ap = 0
	if t != 0 {
		goto ah
	}
	u = s
ai:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto aj
	}
	aq = ap
ak:
	if v != 0 {
		goto al
	}
	w = u
am:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto an
	}
	ar = 0
ao:
	if x != 0 {
		goto ap
	}
	y = w
aq:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto ar
	}
	as = 0
as:
	if z != 0 {
		goto at
	}
	at = y
au:
	if i != 0 {
		goto av
	}
	au = ao | base.B2i32(s != ap) | aq | ar | as + base.B2i32(1 < uint32(at))
aw:
	av = (r^-1)&32 + aj + au
	aw = 1
	ax = ak - aw
	if ax != 0 {
		q = q + 4
		i = i - aw
		aj = av
		ak = ax
		al = r
		goto ac
	}
	ay = av
	goto Z
ad:
	r = al
	goto ae
af:
	ao = an
	goto ag
ah:
	u = t
	goto ai
aj:
	aq = 8
	goto ak
al:
	w = v
	goto am
an:
	ar = 4
	goto ao
ap:
	y = x
	goto aq
ar:
	as = 2
	goto as
at:
	at = z
	goto au
av:
	au = am
	goto aw
aa:
	az = ay
	goto ab
k:
	j = 0
	goto e
l:
	aC = aB
	goto m
n:
	C = B
	goto o
p:
	aD = 8
	goto q
r:
	E = D
	goto s
t:
	aE = 4
	goto u
v:
	G = F
	goto w
x:
	aF = 2
	goto y
z:
	aG = H
	goto A
B:
	aH = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if 0 < aH {
		goto ax
	}
	aX = I
ay:
	if J != 0 {
		goto az
	}
	aY = 0
aA:
	ae = aY
	goto f
ax:
	bk = *(*int32)(unsafe.Add(b, uint32(g)))
	L = bk
	k = K
	aI = I
	aJ = aH
	aK = I
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != 0 {
		goto aC
	}
	N = -1
aD:
	aL = 0
	aM = 16
	O = *(*int32)(unsafe.Add(b, uint32(L)))
	P = int32(uint32(O) >> (uint(aM) % 32))
	if P != 0 {
		goto aE
	}
	aN = aL
aF:
	aO = 0
	if P != 0 {
		goto aG
	}
	Q = O
aH:
	R = int32(uint32(Q) >> 8)
	if R != 0 {
		goto aI
	}
	aP = aO
aJ:
	if R != 0 {
		goto aK
	}
	S = Q
aL:
	T = int32(uint32(S) >> 4)
	if T != 0 {
		goto aM
	}
	aQ = 0
aN:
	if T != 0 {
		goto aO
	}
	U = S
aP:
	V = int32(uint32(U) >> 2)
	if V != 0 {
		goto aQ
	}
	aR = 0
aR:
	if V != 0 {
		goto aS
	}
	aS = U
aT:
	if k != 0 {
		goto aU
	}
	aT = aN | base.B2i32(O != aO) | aP | aQ | aR + base.B2i32(1 < uint32(aS))
aV:
	aU = (N^-1)&32 + aI + aT
	aV = 1
	aW = aJ - aV
	if aW != 0 {
		L = L + 4
		k = k - aV
		aI = aU
		aJ = aW
		aK = N
		goto aB
	}
	aX = aU
	goto ay
aC:
	N = aK
	goto aD
aE:
	aN = aM
	goto aF
aG:
	Q = P
	goto aH
aI:
	aP = 8
	goto aJ
aK:
	S = R
	goto aL
aM:
	aQ = 4
	goto aN
aO:
	U = T
	goto aP
aQ:
	aR = 2
	goto aR
aS:
	aS = V
	goto aT
aU:
	aT = aL
	goto aV
az:
	aY = aX
	goto aA
C:
	ae = 0
	goto f
D:
	a1 = a0
	goto E
F:
	Y = X
	goto G
H:
	a2 = 8
	goto I
J:
	aa = Z
	goto K
L:
	a3 = 4
	goto M
N:
	ac = ab
	goto O
P:
	a4 = 2
	goto Q
R:
	a5 = ad
	goto S
a:
	m.StepsLeft = a
	return 0
d:
	h = d
	goto b
g:
	*(*int32)(unsafe.Add(b, uint32(l1))) = bb
	goto d
aW:
	bw = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d < 0 {
		goto aX
	}
	m.StepsLeft = a - 1
	bx = Fn6509(m, bw, af, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	ba = bx
aY:
	if ba < 0 {
		goto X
	}
	bb = af
	goto g
U:
	af = *(*int32)(unsafe.Add(b, uint32(l1)))
	if af == 0 {
		goto d
	}
	if uint32(d) <= uint32(l2) {
		goto aW
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8633291)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	a8 = 0
	m.StepsLeft = a - 1
	Fn11734(m, 5, 129, a8, a8)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	h = e
	goto b
V:
	a9 = -1
	goto W
aX:
	ba = -1
	goto aY
}
func Fn7398(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, h, L, ai, aj, s, N, ak, al, am, an, ao, t, f, u, ap int32
	var aq, ar, v, as, at, au, w, av, e, aw, ax, ay, az, O, P, j int32
	var x, aA, y, aB, Q, R, aC, S, aD, k, z, aE, A, aF, T, U int32
	var aG, V, aH, aI, l, B, aJ, C, aK, W, X, aL, Y, D, aM, E int32
	var F, n, o, Z, aa, p, G, H, d, c, i, q, ab, aN, ac, ad int32
	var aO, aP, ae, aQ, aR, aS, aT, aU, aV, r, af, ag, I, J, K, g int32
	var aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5 int64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if ah != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	L = Fn7382(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if L == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(L)+108))
	s = aj
p:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if N != 0 {
		goto q
	}
r:
	if h == 0 {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	t = ao
t:
	if t <= 0 {
		goto b
	}
	f = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 0
	if base.B2i32(h == u)|base.B2i32(f < u) != 0 {
		v = u
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if ap <= f {
		v = 0
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+f<<2)))
	v = ar
j:
	as = *(*int32)(unsafe.Add(a, uint32(v)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as == at {
		goto v
	}
w:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if a2 != 0 {
		goto b
	}
	if f != t-1 {
		f = f + 1
		goto u
	}
b:
	m.StepsLeft = b
	return
c:
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(a3)
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
o:
	s = 0
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	m.StepsLeft = b - 1
	am = m.T0[N].(func(*base.Module, int32, int32) int32)(m, s, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto r
s:
	t = -1
	goto t
v:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	w = m.T0[au].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn7372(m, l0, w)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if e == 0 {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(az)))
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P == 0 {
		goto f
	}
	j = P
	x = O
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b - 1
	y = Fn6282(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	m.StepsLeft = b - 1
	Q = Fn6282(m, aB)
	a = m.M
	b = m.StepsLeft
	if y != Q {
		S = Q
		goto z
	}
	R = 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aC != 0 {
		j = j + R
		x = x + R
		goto y
	}
	S = y
z:
	if y-S == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = aD
	z = 8803199
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	A = Fn6282(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	m.StepsLeft = b - 1
	T = Fn6282(m, aF)
	a = m.M
	b = m.StepsLeft
	if A != T {
		V = T
		goto B
	}
	U = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aG != 0 {
		k = k + U
		z = z + U
		goto A
	}
	V = A
B:
	if A-V != 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	l = aI
	B = 8809415
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	m.StepsLeft = b - 1
	C = Fn6282(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	m.StepsLeft = b - 1
	W = Fn6282(m, aK)
	a = m.M
	b = m.StepsLeft
	if C != W {
		Y = W
		goto D
	}
	X = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aL != 0 {
		l = l + X
		B = B + X
		goto C
	}
	Y = C
D:
	if C-Y != 0 {
		goto g
	}
f:
	m.StepsLeft = b - 1
	D = Fn7383(m, l0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	F = 0
	if base.B2i32(E == F)|base.B2i32(D == F) == F {
		goto E
	}
F:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	aX = Fn7374(m, aW, e)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a0 + 1
	m.StepsLeft = b
	return
x:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	m.T0[ax].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = b - 1
	Fn7205(m, e)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto w
E:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	if o <= n {
		goto H
	}
	Z = n
	aa = n
	p = n
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = D + 8 + p*24
	H = Z
	d = aa
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = E + H*24
	i = H
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if q == 2 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if aN <= p {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if ad < ac {
		I = i
		J = d
		goto l
	}
	if ac != ad {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aO == aP {
		goto M
	}
	ae = 1
N:
	if ae == q {
		goto O
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if aQ&1 != 0 {
		ag = d
		goto m
	}
	g = -1
d:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g
	if g < 0 {
		goto g
	}
	goto F
H:
	g = 0
	goto d
P:
	g = K
	goto d
h:
	goto P
l:
	if I < o {
		Z = I
		aa = J
		p = p + 1
		goto I
	}
	K = J
	goto h
Q:
	I = i + 1
	J = ag
	goto l
L:
	ab = i + 1
	if ab < o {
		c = c + 24
		i = ab
		goto K
	}
	K = d
	goto h
m:
	goto Q
k:
	aR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	switch aR {
	case 0:
		goto R
	default:
	case 2:
		goto S
	}
n:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if aV&1 != 0 {
		r = d
		goto i
	}
	g = -1
	goto d
M:
	a4 = *(*int64)(unsafe.Add(a, uint32(c+24)))
	a5 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	ae = base.B2i32(a4 != a5)
	goto N
O:
	ag = d + 1
	goto m
i:
	af = i + 1
	if af < o {
		H = af
		d = r
		goto J
	}
	K = r
	goto h
e:
	r = d + 1
	goto i
R:
	switch q {
	case 0:
		goto T
	case 1:
		goto U
	default:
		goto e
	}
S:
	if q == 1 {
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	if aS&1 != 0 {
		r = d
		goto i
	}
	g = -1
	goto d
T:
	aU = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aU != 2 {
		goto n
	}
	goto e
U:
	aT = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aT != 2 {
		goto e
	}
	goto n
G:
	m.StepsLeft = b - 1
	Fn7205(m, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7411(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, x, f, y, c, z, q, A, r, B, C, D, E, l, F, G int32
	var h, H, i, I, j, n, s, J, o, t, K, L, N, O, k, d int32
	var u, v, w, P, e, Q, R, S, g int32
	_ = Q
	p = 0
	x = m.G0
	f = x - 16
	m.G0 = f
	if l0 == p {
		g = p
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if G == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	h = Fn7227(m, l0, 134, 8803199, 8553720)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn6314(m, 13230068)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	n = -1
	if h == j {
		o = j
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if s == 0 {
		o = j
		goto d
	}
	m.StepsLeft = b - 1
	J = Fn6265(m, s)
	a = m.M
	b = m.StepsLeft
	o = J
d:
	t = 0
	if base.B2i32(o == t)|base.B2i32(i == t) != 0 {
		e = n
		goto b
	}
	m.StepsLeft = b - 1
	K = Fn7201(m, h, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		e = n
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn6329(m, i, 115, 0, f+12)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N <= 0 {
		e = n
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if l1 == 0 {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == 0 {
		goto h
	}
	if d != 0 {
		goto i
	}
j:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = P + d
	e = d
b:
	m.StepsLeft = b - 1
	Q = Fn6315(m, i)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7217(m, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = e
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
f:
	m.StepsLeft = b - 1
	c = Fn6587(m, 13231700)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	q = -1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if r == 0 {
		l = q
		goto e
	}
	m.StepsLeft = b - 1
	B = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		l = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	m.StepsLeft = b - 1
	D = Fn6582(m, c, l1, 13231700)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	l = D
e:
	m.StepsLeft = b - 1
	Fn6639(m, c, 13231700)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		g = l
		goto c
	}
a:
	m.StepsLeft = b
	return 0
k:
	g = -1
	goto c
g:
	g = -1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	w = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	e = d
	goto b
i:
	base.MemoryCopy(m, v, u, d)
	goto j
}
func Fn7525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var j, g, t, u, o, b, k, c, v, p, q, w, l, n, i, r int32
	var s, e, d, h int32
	j = 0
	if l2 == j {
		b = j
		goto c
	}
	g = j
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(f, uint32(l0+g))))
	u = int32(*(*uint8)(unsafe.Add(f, uint32(l1+g))))
	if t != u {
		b = g
		goto c
	}
	o = g + 1
	if l2 != o {
		g = o
		goto e
	}
	b = l2
c:
	k = l2
	c = l2 - 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c+1 <= 0 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(f, uint32(l0+c))))
	if v == 0 {
		goto h
	}
	l = c
	n = c + 1
d:
	i = -1
	if b < l {
		h = i
		goto b
	}
	if n <= b {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(f, uint32(l1+b))))
	s = int32(*(*uint8)(unsafe.Add(f, uint32(l0+b))))
	e = r ^ s
	switch e - 1 {
	case 0:
		d = 7
		goto a
	case 1, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29:
		h = i
		goto b
	case 2:
		goto j
	case 6:
		goto k
	case 14:
		goto l
	case 30:
		goto m
	default:
	}
	if e == 63 {
		goto n
	}
	if e != 127 {
		h = i
		goto b
	}
	d = 1
a:
	if e&s|base.B2i32(e&r != e) != 0 {
		h = i
		goto b
	}
	h = d | b<<3
b:
	m.StepsLeft = a
	return h
g:
	l = -1
	n = 0
	goto d
h:
	p = 1
	q = k - p
	w = int32(*(*uint8)(unsafe.Add(f, uint32(l1+c))))
	if w == 255 {
		k = q
		c = c - p
		goto f
	}
	l = q
	n = k
	goto d
i:
	m.StepsLeft = a
	return b << 3
n:
	d = 2
	goto a
m:
	d = 3
	goto a
l:
	d = 4
	goto a
k:
	d = 5
	goto a
j:
	d = 6
	goto a
}
func Fn7623(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, t, c, d, u, v, w, x, y, z, A, p, B, g, q, C int32
	var D, E, F, G, H, I, J, K, L, h, f, N, r, O, i, j int32
	var k, l, P, Q, R, n, S, T, U, V, s, W, e int32
	o = 0
	t = m.G0
	c = t - 240
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == o {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+76))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		e = o
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn6268(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = c + 8
	m.StepsLeft = b - 1
	p = Fn6260(m, A, c+232, c+4)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if p < 0 {
		goto f
	}
	h = p
g:
	m.StepsLeft = b - 1
	f = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	if base.B2i32(f == r)|base.B2i32(h < r) != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O <= 0 {
		goto c
	}
	i = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = i + h
	l = 0
	if base.B2i32(j == l)|base.B2i32(k < l) != 0 {
		n = l
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if P <= k {
		n = 0
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q+k<<2)))
	n = R
d:
	S = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	T = Fn8460(m, f, S, 1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto i
	}
	s = i + 1
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s < W {
		i = s
		goto h
	}
c:
	e = f
b:
	m.G0 = c + 240
	m.StepsLeft = b
	return e
e:
	m.StepsLeft = b - 1
	u = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		e = u
		goto b
	}
a:
	m.StepsLeft = b
	return 0
f:
	g = 0
	m.StepsLeft = b - 1
	q = Fn7619(m, l0, 1, l1, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q <= 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+76))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if base.B2i32(G == 1) == 0 {
		e = g
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn6268(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = c + 8
	m.StepsLeft = b - 1
	K = Fn6260(m, J, c+232, c+4)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K
	goto g
j:
	if q < 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn6253(m, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
	goto b
i:
	m.StepsLeft = b - 1
	Fn7679(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn7791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, h, i, j, k, l, n, o, p, q, e, r, s int32
	var t, u, v, w, x, y, z, A, B, C int32
	_, _, _, _, _ = i, l, p, t, B
	f = m.G0
	c = f - 80
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < h {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < k {
		goto h
	}
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 0 < o {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto l
	}
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if 0 < s {
		goto n
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < w {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 0 < y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if 0 < A {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8993003
	m.StepsLeft = b - 1
	B = Fn6342(m, l2, 8983087, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	Fn7783(m, l2, d, l3)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		goto e
	}
b:
	m.StepsLeft = b
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8993003
	m.StepsLeft = b - 1
	i = Fn6342(m, l2, 8959956, c - -64)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8993003
	m.StepsLeft = b - 1
	l = Fn6342(m, l2, 8960015, c+48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8993003
	m.StepsLeft = b - 1
	p = Fn6342(m, l2, 8975426, c+32)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn7784(m, l2, 8479618, e, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8993003
	m.StepsLeft = b - 1
	t = Fn6342(m, l2, 8959983, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn7939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, H, e, I, J, p, q, k, r, f, K, s, L, N, O int32
	var P, t, u, v, w, l, g, Q, x, h, R, S, T, y, z, i int32
	var A, n, B, j, U, C, V, W, X, D, Y, E, F, G, Z, aa int32
	var ab, o int32
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == d {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = H
d:
	if base.B2i32(c == d)|base.B2i32(e == 0) != 0 {
		o = d
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I & -16
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = J - p
	if 0 < q {
		goto e
	}
f:
	v = 0
	if base.B2i32(l1 == v)|base.B2i32(l2 <= v) != 0 {
		o = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	w = c + 32
	l = l1
	g = l2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = 4096
	if uint32(x) <= uint32(g) {
		goto h
	}
	h = g
i:
	m.StepsLeft = b - 1
	R = Fn8538(m, Q, w, c, l, h)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto j
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	i = g - h
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if z < A {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	if 0 < i {
		l = l + h
		g = i
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Z = *(*int32)(unsafe.Add(a, uint32(G)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aa | ab&15
	o = l2
b:
	m.StepsLeft = b
	return o
c:
	e = 0
	goto d
e:
	k = q
	r = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	f = Fn6326(m, e, r+(c+32), k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f <= 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = P + f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	u = k - f
	if 0 < u {
		k = u
		r = t
		goto m
	}
	goto f
a:
	m.StepsLeft = b
	return 0
n:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(s)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = N | O&15
	m.StepsLeft = b
	return f
h:
	h = x
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = T & -16
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	m.StepsLeft = b
	return y
k:
	n = A
	B = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	j = Fn6326(m, e, B+w, n)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j <= 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = Y + j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	F = n - j
	if 0 < F {
		n = F
		B = E
		goto o
	}
	goto l
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	V = *(*int32)(unsafe.Add(a, uint32(C)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	X = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = W | X&15
	if l2 == i {
		goto q
	}
	D = l2 - i
r:
	m.StepsLeft = b
	return D
q:
	D = j
	goto r
}
func Fn7968(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, s, c, e, t, u, v, w, x, y, i, z, d, A, B, C int32
	var j, D, E, F, G, k, H, l, I, J, K, L, n, N, o, O int32
	var P, Q, R, p, q, S, T, U, g, V, W, X, Y, Z, aa, ab int32
	var ac, r, ad, ae, af, h int32
	f = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	m.StepsLeft = a - 1
	v = Fn6568(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn6560(m, v)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn8018(m, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if i == 0 {
		h = f
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn8429(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	E = Fn8574(m, i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(e)))
	k = G
f:
	if e == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(b, uint32(e)+4))
	l = H
h:
	I = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	J = Fn7589(m, d, c+12, E, k, l, I)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	n = Fn6582(m, L, c+8, 13249776)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n < 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if o == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn7594(m, d, o, n)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn11740(m, Q, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = p
	q = c + 4
	m.StepsLeft = a - 1
	S = Fn7596(m, d, p, q)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S <= 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	g = Fn11736(m, U, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	W = Fn7596(m, d, g, q)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn8430(m, d)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	aa = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn6419(m, Z, aa, ab)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = 1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
b:
	r = 0
	ad = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn11740(m, ad, 8993003, r)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8430(m, d)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = r
	goto c
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8579202)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 33, 524294, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	k = 0
	goto f
g:
	l = 0
	goto h
}
func Fn8004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, d, x, y, g, z, h, A, i, B, C, f, j, k, l int32
	var D, E, F, G, n, H, o, I, J, p, K, q, L, r, N, O int32
	var P, s, Q, t, R, S, u, T, v, U, V, W, X, e int32
	w = m.G0
	c = w - 80
	m.G0 = c
	if l4 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	d = Fn6656(m, 13229696, l3)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if i != 0 {
		goto f
	}
	f = 1
g:
	j = *(*int32)(unsafe.Add(b, uint32(d)))
	k = *(*int32)(unsafe.Add(b, uint32(j)+8))
	l = *(*int32)(unsafe.Add(b, uint32(j)))
	D = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	m.StepsLeft = a - 1
	E = Fn8003(m, l1, l2, k, l, 1, f, D, c+16, l5, l7, l8)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	p = 0
	if l4 == p {
		goto i
	}
	K = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	q = K
j:
	if q <= 0 {
		u = p
		goto c
	}
	if l4 == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(b, uint32(l4)+12))
	r = L
l:
	m.StepsLeft = a - 1
	N = Fn8003(m, l1, l2, k, l, 2, f, r, c, l5, l7, l8)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		u = c
		goto c
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, s, 8411351)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, 106, t, t)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7070(m, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = s
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return e
d:
	e = 0
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, g, 8411351)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, 101, h, h)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = g
	goto b
f:
	m.StepsLeft = a - 1
	B = Fn6625(m, i)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B
	goto g
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, n, 8411351)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 35, 107, o, o)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7070(m, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = n
	goto b
c:
	m.StepsLeft = a - 1
	Fn7070(m, d)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = c + 16
	m.StepsLeft = a - 1
	U = Fn8537(m, l0, l4, v, u, l6)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, v, 64)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c, 16)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = U
	goto b
i:
	q = 0
	goto j
k:
	r = 0
	goto l
}
func Fn8043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, u, c, g, n, h, v, w, d, x, y, z, o, A, B, p int32
	var C, D, E, F, G, H, q, I, r, J, K, L, N, O, e, P int32
	var Q, R, S, T, s, U, t, V, i, j, k, W, X, l int32
	f = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	g = c + 12
	n = c + 8
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if h == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(g))) = v
	if n == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(h)+4))
	*(*int32)(unsafe.Add(b, uint32(n))) = w
b:
	m.StepsLeft = a - 1
	d = Fn8111(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = d
	if d == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	switch B - 6 {
	case 0:
		goto h
	default:
	case 10:
		goto i
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, s, 8526702)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 142, t, t)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = s
c:
	j = i
	k = d
d:
	m.StepsLeft = a - 1
	Fn8112(m, k)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8046(m, j)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = 0
e:
	m.G0 = c + 16
	m.StepsLeft = a
	return l
f:
	*(*int32)(unsafe.Add(b, uint32(g))) = -1
	goto b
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
	Fn11733(m, 8993003, 0, 8526702)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 524304, o, o)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	k = f
	goto d
h:
	L = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	N = Fn6568(m, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	e = Fn6985(m, l1, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = 1
	m.StepsLeft = a - 1
	Q = Fn8126(m, d, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		i = e
		goto c
	}
	m.StepsLeft = a - 1
	Fn8046(m, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = d
	goto e
i:
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	C = *(*int32)(unsafe.Add(b, uint32(p)+8))
	*(*int32)(unsafe.Add(b, uint32(c))) = C
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	E = Fn7002(m, c+4, c, D)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, q, 8526702)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 142, r, r)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+4))
	j = q
	k = K
	goto d
k:
	G = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = G
	goto e
j:
	i = 0
	goto c
}
func Fn8071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, c, f, x, d, i, y, j, z, k, A, l, B, C, D, n int32
	var g, E, F, h, o, p, q, r, s, G, H, I, J, t, K, L int32
	var u, N, v, O, e int32
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = *(*int32)(unsafe.Add(b, uint32(l1)))
	if f != x {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if d == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if i == 0 {
		goto e
	}
	if d != i {
		goto b
	}
e:
	if l3 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l3)))
	if f != y {
		goto b
	}
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	if base.B2i32(j == 0)|base.B2i32(d == j) != 0 {
		goto c
	}
b:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, k, 8596396)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 101, l, l)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = k
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return e
c:
	if l2|l4 == 0 {
		goto f
	}
	n = 0
	if l5 == n {
		goto g
	}
	h = l5
	o = n
	p = f
h:
	q = 0
	r = base.B2i32(l3 != q) & base.B2i32(l4 != q)
	s = *(*int32)(unsafe.Add(b, uint32(p)+116))
	if s != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	I = Fn6904(m, l0, l1, l2, r, c+12, c+8, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = I
j:
	m.StepsLeft = a - 1
	Fn6431(m, o)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		e = t
		goto d
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	C = Fn8063(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
	goto d
k:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, u, 8596396)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 786691, v, v)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = u
	goto d
g:
	m.StepsLeft = a - 1
	g = Fn6430(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = g
	o = g
	p = F
	goto h
i:
	m.StepsLeft = a - 1
	G = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, r, c+12, c+8, h)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = G
	goto j
}
func Fn8119(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, U, i, V, W, B, C, X, e, t, j, Y, Z, aa, D int32
	var ab, c, ac, E, u, k, ad, l, F, n, G, H, ae, I, af, J int32
	var K, o, v, ag, L, ah, N, ai, w, aj, ak, al, O, P, am, p int32
	var Q, an, ao, R, ap, S, f, g, q, r, s, aq, ar, T, as, at int32
	var x, y, z, A, au, av, aw, ax int32
	_, _ = ac, as
	d = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	i = Fn6429(m, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if i == 0 {
		q = d
		r = d
		s = d
		goto c
	}
	W = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	B = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if B == 0 {
		goto h
	}
	e = B
i:
	t = *(*int32)(unsafe.Add(b, uint32(h)+8))
	if t == 0 {
		goto d
	}
	if W&4 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	D = Fn6500(m, t)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	c = D
k:
	ac = 13188376
	if c == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u != 0 {
		goto m
	}
	k = 1
n:
	ad = *(*int32)(unsafe.Add(b, _consts[51]))
	if u != ad {
		o = k
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+4))
	F = *(*int32)(unsafe.Add(b, _consts[52]))
	if F < l {
		o = k
		goto e
	}
	if F <= l {
		goto o
	}
p:
	if u != 0 {
		goto q
	}
	K = -1
r:
	o = K
e:
	v = o
f:
	if v <= 0 {
		goto s
	}
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 0
	m.StepsLeft = a - 1
	aj = Fn6908(m, e, c, i)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		f = w
		g = c
		goto b
	}
	al = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if al == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if O == 0 {
		goto u
	}
	p = O
v:
	Q = 0
	m.StepsLeft = a - 1
	an = Fn8071(m, h, p, e, Q, Q, i)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = p
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = e
	R = 1
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = ap + R
	x = w
	y = c
	z = R
	A = d
g:
	m.StepsLeft = a - 1
	Fn8047(m, x)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6496(m, A)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6431(m, i)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, y)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = a
	return z
c:
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn6503(m, aq)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if T == 0 {
		x = q
		y = r
		z = d
		A = s
		goto g
	}
	m.StepsLeft = a - 1
	as = Fn8063(m, h, T)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at == 0 {
		x = q
		y = r
		z = d
		A = s
		goto g
	}
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	C = Fn6253(m, 9)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if C == 0 {
		q = d
		r = d
		s = d
		goto c
	}
	e = C
	goto i
b:
	q = f
	r = g
	s = e
	goto c
d:
	S = 0
	f = S
	g = S
	goto b
j:
	m.StepsLeft = a - 1
	j = Fn6253(m, 1)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Z = Fn6464(m, j, t, 13188376)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		c = j
		goto k
	}
	f = 0
	g = j
	goto b
l:
	if c != 0 {
		goto x
	}
	E = 1
y:
	v = E
	goto f
x:
	E = -1
	goto y
m:
	k = -1
	goto n
o:
	n = l<<2 - 4
	G = l + 1
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = G - 1
	if H <= 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)))
	I = *(*int32)(unsafe.Add(b, uint32(ae+n)))
	af = *(*int32)(unsafe.Add(b, _consts[53]))
	J = *(*int32)(unsafe.Add(b, uint32(af+n)))
	if uint32(J) < uint32(I) {
		o = k
		goto e
	}
	if uint32(J) <= uint32(I) {
		n = n - 4
		G = H
		goto z
	}
	goto p
A:
	v = 0
	goto f
q:
	K = 1
	goto r
s:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	L = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, L, 8402524)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = a - 1
	Fn11734(m, 16, 122, N, N)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = L
	g = c
	goto b
u:
	m.StepsLeft = a - 1
	P = Fn8050(m, h)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if P == 0 {
		f = w
		g = c
		goto b
	}
	p = P
	goto v
w:
	f = p
	g = c
	goto b
}
func Fn8239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, z, h, A, d, o, p, B, q, C, r, D, E, F, c, s int32
	var t, i, G, H, j, I, J, e, K, k, u, L, l, N, v, O int32
	var P, w, Q, R, x, S, T, U, V, W, X, Y, f, Z, aa, y int32
	var ab, ac, ad, ae, g int32
	_, _, _, _ = I, Z, ab, ad
	n = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if n != 0 {
		goto e
	}
	h = 0
f:
	A = m.G0
	d = A - 16
	m.G0 = d
	o = 0
	m.StepsLeft = a - 1
	p = Fn6329(m, l0, 81, o, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn6329(m, l0, 80, 16, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q <= 0 {
		goto g
	}
	c = l0
	s = 0
h:
	t = 0
	if t < p {
		goto i
	}
	i = t
j:
	m.StepsLeft = a - 1
	G = Fn6329(m, c, 80, 16, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto k
	}
	m.StepsLeft = a - 1
	e = Fn7227(m, l1, 134, 8784080, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	if e == k {
		l = k
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if u == 0 {
		l = k
		goto d
	}
	m.StepsLeft = a - 1
	L = Fn6265(m, u)
	b = m.M
	a = m.StepsLeft
	l = L
d:
	if l == 0 {
		goto l
	}
	m.StepsLeft = a - 1
	v = Fn7201(m, e, c)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7217(m, e)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if v != -2 {
		f = v
		goto b
	}
m:
	if h != 0 {
		goto n
	}
	x = 0
	m.StepsLeft = a - 1
	S = Fn6333(m, c, x, 128)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		f = x
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	V = Fn6561(m, U)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = V
	*(*int32)(unsafe.Add(b, uint32(d))) = 8405640
	m.StepsLeft = a - 1
	X = Fn6342(m, c, 8972758, d)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = base.B2i32(0 < X)
b:
	m.StepsLeft = a - 1
	Z = Fn6329(m, c, 80, i, 0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if s == 0 {
		g = f
		goto c
	}
	y = f
o:
	m.StepsLeft = a - 1
	ab = Fn6337(m, c)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ad = Fn6315(m, c)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = y
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return g
e:
	z = *(*int32)(unsafe.Add(b, uint32(n)+32))
	h = z
	goto f
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	r = Fn6314(m, 13225248)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if r == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	E = Fn6336(m, r, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
	s = 1
	goto h
p:
	g = 0
	goto c
i:
	i = p
	goto j
k:
	j = 0
	m.StepsLeft = a - 1
	I = Fn6329(m, c, 80, i, j)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q <= 0 {
		y = j
		goto o
	}
	g = j
	goto c
l:
	m.StepsLeft = a - 1
	Fn7217(m, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto m
n:
	w = 0
	m.StepsLeft = a - 1
	Q = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, w, w)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = Q
	goto b
}
func Fn8586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, l, d, e, n, h, o, p, q, r, s, t, u, v, w int32
	var x, y, z, i, A, B, C, D, E, F, f, G, H, I, J, K int32
	var L, N, Q, O, c, j, P int32
	var R int64
	if uint32(l3) <= uint32(l2) {
		k = int32(uint32(l3) >> 3)
		g = l1
		l = l2
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if k != 0 {
				d = g
				e = l0
				n = k
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					R = *(*int64)(unsafe.Add(b, uint32(e)))
					h = 4
					o = *(*int32)(unsafe.Add(b, uint32(d+h)))
					p = -1431655766
					q = 3
					r = -858993460
					s = 5
					t = -252645136
					u = o & p * q & r * s & t
					v = 17
					w = *(*int32)(unsafe.Add(b, uint32(d)))
					x = 16
					y = 1431655765
					z = w & y
					i = 1
					A = 858993459
					B = (int32(uint32(z)>>(uint(i)%32)) | z) & A
					C = 2
					D = 252645135
					E = (int32(uint32(B)>>(uint(C)%32)) | B) & D
					F = int32(uint32(E)>>(uint(h)%32)) | E
					f = 8
					G = o & y
					H = (int32(uint32(G)>>(uint(i)%32)) | G) & A
					I = (int32(uint32(H)>>(uint(C)%32)) | H) & D
					J = (int32(uint32(I)>>(uint(h)%32)) | I) & 16711935
					*(*int64)(unsafe.Add(b, uint32(e))) = R ^ (base.I64_extend_i32_u(u*v&-16777216|int32(uint32(w&p*q&r*s&t*v&-16711936*257)>>(uint(x)%32))|u*4352&16711680)<<32 | base.I64_extend_i32_u(F&255|int32(uint32(F)>>(uint(f)%32))&65280|(int32(uint32(J)>>(uint(f)%32))|J)<<(uint(x)%32)))
					K = d + f
					L = n - i
					if L != 0 {
						d = K
						e = e + f
						n = L
						continue
					}
					break
					break
				}
				N = K
			} else {
				N = g
			}
			Q = m.G0
			O = 208
			c = Q - O
			m.G0 = c
			m.StepsLeft = a - 1
			Fn8588(m, c, l0, 0)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, l0, c, 1)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, c, l0, 2)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, l0, c, 3)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, c, l0, 4)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, l0, c, 5)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, c, l0, 6)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, l0, c, 7)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, c, l0, 8)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, l0, c, 9)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, c, l0, 10)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, l0, c, 11)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, c, l0, 12)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, l0, c, 13)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, c, l0, 14)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, l0, c, 15)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, c, l0, 16)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, l0, c, 17)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, c, l0, 18)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, l0, c, 19)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, c, l0, 20)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, l0, c, 21)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, c, l0, 22)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn8588(m, l0, c, 23)
			b = m.M
			a = m.StepsLeft
			m.G0 = c + O
			j = l - l3
			if uint32(l3) <= uint32(j) {
				g = N
				l = j
				continue
			}
			break
			break
		}
		P = j
	} else {
		P = l2
	}
	m.StepsLeft = a
	return P
}
func Fn8799(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, i, j, u, v, e, k, l, w, x, y, z, A, B int32
	var n, C, o, p, f, D, E, F, q, G, H, I, J, K, L, r int32
	var N, O, g, P, Q, s, R, S, T, U, V, W, h int32
	_ = V
	d = 0
	t = m.G0
	c = t - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	i = c + 12
	j = c + 8
	if i != 0 {
		goto e
	}
f:
	if j != 0 {
		goto g
	}
h:
	e = c + 28
	k = c + 16
	if e != 0 {
		goto i
	}
j:
	if k != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	n = Fn8043(m, z, A, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	if n == 0 {
		h = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = c + 20
	if p == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if f == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D != 0 {
		goto m
	}
c:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8405541)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 786690, q, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
d:
	if g == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	V = Fn8228(m, l0, 408, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = 1
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	goto h
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = x
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	goto l
a:
	m.StepsLeft = b
	return 0
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	I = Fn8131(m, f, H, o, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = O + o
		g = f
		goto d
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8405541)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 524304, r, r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = 0
	goto d
n:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8699917)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = b - 1
	Fn11734(m, 16, 142, s, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn8112(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = d
	goto b
}
func Fn8824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, N, d, g, i, f, O, c, P, Q, R, S, x, y, T, z int32
	var U, V, W, X, o, A, Y, Z, aa, ab, ac, ad, B, C, D, ae int32
	var af, ag, E, j, k, ah, ai, aj, ak, al, am, F, an, G, p, ao int32
	var l, q, n, r, H, s, I, ap, aq, t, u, J, v, ar, as, w int32
	var at, au, K, L, av, h int32
	e = 0
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	if l0 == e {
		h = e
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		h = e
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if i == 0 {
		h = e
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn7054(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f == 0 {
		h = e
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn6427(m, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6432(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn8036(m, i, f, 0, c, d+8)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if y != 0 {
		goto i
	}
	o = 4
j:
	if x != 0 {
		goto k
	}
	C = o
l:
	m.StepsLeft = b - 1
	D = Fn7064(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l1, C, D)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	j = D
	k = af
d:
	m.StepsLeft = b - 1
	Fn7055(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6885(m, j)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn11740(m, aj, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn11740(m, al, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
e:
	m.StepsLeft = b - 1
	Fn6431(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = k
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
b:
	E = 0
	j = E
	k = E
	goto d
h:
	j = 0
	k = e
	goto d
i:
	T = *(*int32)(unsafe.Add(a, uint32(g)+28))
	m.StepsLeft = b - 1
	z = Fn6929(m, i, y, T, d+12, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	W = Fn7063(m, f, 8766569, V, z)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	o = 6
	goto j
k:
	m.StepsLeft = b - 1
	A = Fn8054(m, i)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if A <= 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Z = Fn7061(m, f, x, int32(uint32(A+7)>>3))
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+36))
	m.StepsLeft = b - 1
	ac = Fn7056(m, f, 8632767, int32(uint32(ab)>>12)&1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		C = o | 129
		goto l
	}
	B = 0
	j = B
	k = B
	goto d
m:
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if F != 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = *(*int32)(unsafe.Add(a, uint32(ao+G<<2)))
	if uint32(p) <= uint32(l) {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = p - l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q - n
	r = 1
	H = (q - r) & 15
	if n&r == 0 {
		t = n
		u = H
		goto g
	}
	s = 1
	I = n - s
	if q&15 != s {
		t = I
		u = H - s
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	t = I
	u = 15
g:
	if p == l+r {
		goto f
	}
	J = t
	v = u
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 0 {
		goto p
	}
	w = v - 1
q:
	if w != 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	K = 15
s:
	L = J - 2
	if L != 0 {
		J = L
		v = K
		goto o
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F - 1
	goto e
p:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as
	w = 15
	goto q
r:
	K = w - 1
	goto s
}
func Fn9013(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, s, d, b, t, e, u, f, v, g, w, h, x, i, y, j int32
	var z, k, A, l, B, n, C, o, D, p, E, q, F, r, G, H int32
	var I int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	s = c << (uint(l1) % 32)
	*(*uint8)(unsafe.Add(a, uint32(l2)+15)) = uint8(s)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	b = 8 - l1
	t = int32(int64(d<<(uint(l1)%32)) | int64(int32(uint32(c)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+14)) = uint8(t)
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	u = int32(int64(e<<(uint(l1)%32)) | int64(int32(uint32(d)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(u)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	v = int32(int64(f<<(uint(l1)%32)) | int64(int32(uint32(e)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(v)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	w = int32(int64(g<<(uint(l1)%32)) | int64(int32(uint32(f)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(w)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	x = int32(int64(h<<(uint(l1)%32)) | int64(int32(uint32(g)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+10)) = uint8(x)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	y = int32(int64(i<<(uint(l1)%32)) | int64(int32(uint32(h)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+9)) = uint8(y)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	z = int32(int64(j<<(uint(l1)%32)) | int64(int32(uint32(i)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+8)) = uint8(z)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	A = int32(int64(k<<(uint(l1)%32)) | int64(int32(uint32(j)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+7)) = uint8(A)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	B = int32(int64(l<<(uint(l1)%32)) | int64(int32(uint32(k)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+6)) = uint8(B)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	C = int32(int64(n<<(uint(l1)%32)) | int64(int32(uint32(l)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+5)) = uint8(C)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	D = int32(int64(o<<(uint(l1)%32)) | int64(int32(uint32(n)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(D)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	E = int32(int64(p<<(uint(l1)%32)) | int64(int32(uint32(o)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+3)) = uint8(E)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	F = int32(int64(q<<(uint(l1)%32)) | int64(int32(uint32(p)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(F)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	G = int32(int64(r<<(uint(l1)%32)) | int64(int32(uint32(q)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	I = int32(int64(H<<(uint(l1)%32)) | int64(int32(uint32(r)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(I)
	return
}
func Fn9465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, t, ai, o, u, v, aj, w, ak, al, x, p, y, i, j int32
	var z, q, A, B, C, D, E, F, G, H, I, J, K, L, r, N int32
	var O, P, Q, R, S, k, T, U, V, W, X, Y, Z, aa, e, am int32
	var ab, ac, g, f, l, s, ad, ae, af, n, ag, ah, h int32
	var an int64
	if l2 == 0 {
		h = 1
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	t = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	switch ai - 2 {
	case 0:
		h = t
		goto a
	case 1:
		goto c
	default:
	}
	o = l0 + 200
	u = o + d
	v = c - d
	if v != 0 {
		goto d
	}
e:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aj)
	w = c + o - 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	al = ak | 128
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(al)
	if uint32(c) <= uint32(c) {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = 3
	g = l1
	f = l2
	l = t
b:
	if uint32(c) <= uint32(f) {
		goto h
	}
	af = g
	n = f
	ag = l
i:
	ah = l0 + 200
	m.StepsLeft = b - 1
	Fn8589(m, l0, ah, c, c, ag)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = c - n
	h = 1
a:
	m.StepsLeft = b
	return h
c:
	if d == 0 {
		goto l
	}
	if uint32(l2) < uint32(d) {
		goto m
	}
	e = d
n:
	if e != 0 {
		goto o
	}
p:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = am - e
	ab = 1
	ac = l2 - e
	if ac == 0 {
		h = ab
		goto a
	}
	g = l1 + e
	f = ac
	l = ab
	goto b
d:
	base.MemoryFill(m, u, int32(0), v)
	goto e
f:
	x = int32(uint32(c) >> 3)
	p = o
	y = c
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto r
	}
	Z = p
s:
	m.StepsLeft = b - 1
	Fn8587(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = y - c
	if uint32(c) <= uint32(aa) {
		p = Z
		y = aa
		goto q
	}
	goto g
r:
	i = p
	j = l0
	z = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int64)(unsafe.Add(a, uint32(j)))
	q = 4
	A = *(*int32)(unsafe.Add(a, uint32(i+q)))
	B = -1431655766
	C = 3
	D = -858993460
	E = 5
	F = -252645136
	G = A & B * C & D * E & F
	H = 17
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = 16
	K = 1431655765
	L = I & K
	r = 1
	N = 858993459
	O = (int32(uint32(L)>>(uint(r)%32)) | L) & N
	P = 2
	Q = 252645135
	R = (int32(uint32(O)>>(uint(P)%32)) | O) & Q
	S = int32(uint32(R)>>(uint(q)%32)) | R
	k = 8
	T = A & K
	U = (int32(uint32(T)>>(uint(r)%32)) | T) & N
	V = (int32(uint32(U)>>(uint(P)%32)) | U) & Q
	W = (int32(uint32(V)>>(uint(q)%32)) | V) & 16711935
	*(*int64)(unsafe.Add(a, uint32(j))) = an ^ (base.I64_extend_i32_u(G*H&-16777216|int32(uint32(I&B*C&D*E&F*H&-16711936*257)>>(uint(J)%32))|G*4352&16711680)<<32 | base.I64_extend_i32_u(S&255|int32(uint32(S)>>(uint(k)%32))&65280|(int32(uint32(W)>>(uint(k)%32))|W)<<(uint(J)%32)))
	X = i + k
	Y = z - r
	if Y != 0 {
		i = X
		j = j + k
		z = Y
		goto t
	}
	Z = X
	goto s
l:
	g = l1
	f = l2
	l = 1
	goto b
m:
	e = l2
	goto n
o:
	base.MemoryCopy(m, l1, l0+c-d+200, e)
	goto p
h:
	s = base.I32_rem_u_s(f, c)
	ad = f - s
	m.StepsLeft = b - 1
	Fn8589(m, l0, g, ad, c, l)
	a = m.M
	b = m.StepsLeft
	ae = 1
	if s == 0 {
		h = ae
		goto a
	}
	af = g + ad
	n = s
	ag = ae
	goto i
j:
	base.MemoryCopy(m, af, ah, n)
	goto k
}
func Fn9576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, p, q, K, r, L, s, i, t, N, u, v, w, g, O, P int32
	var x, Q, y, R, S, z, T, j, U, V, W, X, A, k, B, Y int32
	var C, D, d, Z, aa, ab, E, ac, ad, ae, af, F, ag, h, ah, ai int32
	var G, l, H, aj, I, J, e, n, ak, al, am, an, o, ao, ap, aq int32
	var c int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p = 1
	q = *(*int32)(unsafe.Add(b, uint32(l0)))
	if q == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(b, uint32(q)+4))
	r = K
h:
	if l1 == 0 {
		c = p
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)))
	if L == 0 {
		c = p
		goto b
	}
	if f == 0 {
		goto i
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto c
	}
	i = l1
	t = s
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	N = Fn18578(m, 8535465, t)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		goto k
	}
	u = i + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		i = u
		t = v
		goto j
	}
c:
	w = 0
l:
	if w != 0 {
		goto m
	}
n:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto d
	}
	k = l1
	B = A
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Y = Fn18578(m, 8405256, B)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto p
	}
	C = k + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		k = C
		B = D
		goto o
	}
d:
	d = 0
q:
	if d != 0 {
		goto r
	}
s:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	if G == 0 {
		goto e
	}
	l = l1
	H = G
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aj = Fn18578(m, 8415867, H)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto u
	}
	I = l + 20
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	if J != 0 {
		l = I
		H = J
		goto t
	}
e:
	e = 0
v:
	if e != 0 {
		goto w
	}
f:
	c = 1
b:
	m.StepsLeft = a
	return c
g:
	r = 0
	goto h
i:
	m.StepsLeft = a
	return 0
k:
	w = i
	goto l
m:
	g = l0 + 8
	m.StepsLeft = a - 1
	O = Fn8875(m, g, l1, r)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto x
	}
	x = *(*int32)(unsafe.Add(b, uint32(g)))
	if x == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(b, uint32(x)+16))
	y = Q & 983047
z:
	if y != 6 {
		goto A
	}
	j = 0
	U = *(*int32)(unsafe.Add(b, uint32(g)))
	V = *(*int32)(unsafe.Add(b, uint32(g)+8))
	m.StepsLeft = a - 1
	W = Fn8545(m, f, U, V, j, j)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		c = j
		goto b
	}
	goto n
a:
	m.StepsLeft = a
	return 0
x:
	m.StepsLeft = a
	return 0
y:
	y = 0
	goto z
A:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8484014)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 125, z, z)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
p:
	d = k
	goto q
r:
	Z = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if Z != 5 {
		goto B
	}
	aa = *(*int32)(unsafe.Add(b, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(b, uint32(d)+12))
	E = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	ac = Fn8571(m, E)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ab != ac {
		goto C
	}
	h = 0
	m.StepsLeft = a - 1
	ah = Fn8545(m, E, h, h, aa, h)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		c = h
		goto b
	}
	goto s
B:
	m.StepsLeft = a
	return 0
C:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8401425)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 105, F, F)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
u:
	e = l
	goto v
w:
	n = 0
	ak = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if ak != 5 {
		c = n
		goto b
	}
	al = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	am = Fn8536(m, f, 9, al, 0)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am <= 0 {
		c = n
		goto b
	}
	o = 0
	ao = *(*int32)(unsafe.Add(b, uint32(e)+8))
	m.StepsLeft = a - 1
	ap = Fn8545(m, f, o, o, o, ao)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		c = n
		goto b
	}
	goto f
	goto f
}
func Fn9845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, P, c, q, Q, r, f, s, R, t, u, g, S, T, v, h int32
	var w, U, x, y, i, z, V, W, X, Y, A, Z, aa, B, j, C int32
	var ab, D, E, k, F, ac, ad, ae, af, ag, ah, G, l, H, ai, I int32
	var J, n, aj, ak, K, o, L, al, N, O, p, am, an, d int32
	e = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	q = 1
	if l1 == e {
		d = q
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Q == 0 {
		d = q
		goto a
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r == 0 {
		goto c
	}
	f = l1
	s = r
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn18578(m, 8612652, s)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto l
	}
	t = f + 20
	u = *(*int32)(unsafe.Add(b, uint32(t)))
	if u != 0 {
		f = t
		s = u
		goto k
	}
c:
	g = 0
m:
	if g == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	S = Fn6709(m, g, l0+12)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		goto d
	}
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto e
	}
	h = l1
	w = v
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	U = Fn18578(m, 8397580, w)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		goto o
	}
	x = h + 20
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	if y != 0 {
		h = x
		w = y
		goto n
	}
e:
	i = 0
p:
	if i != 0 {
		goto q
	}
r:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	if B == 0 {
		goto f
	}
	j = l1
	C = B
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ab = Fn18578(m, 8702260, C)
	b = m.M
	a = m.StepsLeft
	if ab == 0 {
		goto t
	}
	D = j + 20
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	if E != 0 {
		j = D
		C = E
		goto s
	}
f:
	k = 0
u:
	if k != 0 {
		goto v
	}
w:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	if G == 0 {
		goto g
	}
	l = l1
	H = G
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ai = Fn18578(m, 8425678, H)
	b = m.M
	a = m.StepsLeft
	if ai == 0 {
		goto y
	}
	I = l + 20
	J = *(*int32)(unsafe.Add(b, uint32(I)))
	if J != 0 {
		l = I
		H = J
		goto x
	}
g:
	n = 0
z:
	if n == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	aj = Fn6709(m, n, l0+16)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto h
	}
	d = 0
	goto a
l:
	g = f
	goto m
b:
	m.StepsLeft = a
	return 0
o:
	i = h
	goto p
q:
	z = 0
	m.StepsLeft = a - 1
	V = Fn6724(m, i, c+12, z, c+8)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		d = z
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn11740(m, X, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	A = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+32)) = A
	Z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = Z
	aa = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+28)) = aa
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = A
	goto r
t:
	k = j
	goto u
v:
	F = 0
	m.StepsLeft = a - 1
	ac = Fn6724(m, k, c+12, F, c+8)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		d = F
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	Fn11740(m, ae, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = ag
	ah = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = ah
	goto w
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(b, uint32(l1)))
	if K == 0 {
		goto i
	}
	o = l1
	L = K
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	al = Fn18578(m, 8648484, L)
	b = m.M
	a = m.StepsLeft
	if al == 0 {
		goto B
	}
	N = o + 20
	O = *(*int32)(unsafe.Add(b, uint32(N)))
	if O != 0 {
		o = N
		L = O
		goto A
	}
i:
	p = 0
C:
	if p == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	am = Fn6709(m, p, l0+4)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am != 0 {
		goto j
	}
	d = 0
	goto a
y:
	n = l
	goto z
j:
	d = 1
	goto a
B:
	p = o
	goto C
}
func Fn9987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ao, c, ap, D, aq, ar, E, as, at, F, G, H, I, au, e int32
	var J, K, L, av, aw, ax, ay, N, i, f, O, j, P, k, az, l int32
	var aA, Q, aB, aC, R, aD, aE, S, aF, aG, r, s, t, T, u, v int32
	var U, V, aH, aI, W, w, X, Y, Z, aa, aJ, aK, ab, n, g, ac int32
	var o, ad, p, aL, q, aM, ae, aN, aO, af, aP, aQ, ag, aR, aS, x int32
	var y, z, ah, A, B, ai, aj, aT, aU, ak, C, al, am, an, d int32
	h = 0
	ao = m.G0
	c = ao + -64
	m.G0 = c
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	D = l1 & 3
	if D == h {
		goto d
	}
	if l3 != ap {
		goto e
	}
	if l1&2 != 0 {
		goto f
	}
	I = 1
	if l1&I == 0 {
		e = I
		goto c
	}
g:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	e = base.B2i32(au != 0)
c:
	if D != 3 {
		goto h
	}
	if 2 <= uint32(l2) {
		goto i
	}
	if e == 0 {
		d = h
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l2&1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7353(m, c, aa)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
k:
	ab = l0 + 9
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = 0
	if n == g {
		goto l
	}
	ac = n & 3
	if 4 <= uint32(n) {
		goto m
	}
	z = g
	ah = g
n:
	A = ab + z
	B = c + z
	ai = ah
	aj = ac
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ak = aT ^ aU | ai
	C = 1
	al = aj - C
	if al != 0 {
		A = A + C
		B = B + C
		ai = ak
		aj = al
		goto o
	}
	am = ak
p:
	an = am & 255
q:
	d = base.B2i32(an == 0)
a:
	m.G0 = c - -64
	m.StepsLeft = b
	return d
d:
	d = 1
	goto a
e:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8649931)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	E = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 173, E, E)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		d = h
		goto a
	}
b:
	m.StepsLeft = b
	return 0
f:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	F = 1
	G = at & F
	if l1&F == 0 {
		e = G
		goto c
	}
	H = 0
	if G == H {
		e = H
		goto c
	}
	goto g
h:
	d = e
	goto a
i:
	if e == 0 {
		d = h
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == 2 {
		goto r
	}
	m.StepsLeft = b - 1
	ax = Fn8350(m, L, c, K, J)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		d = 0
		goto a
	}
s:
	N = l0 + 9
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = 0
	if i == f {
		goto t
	}
	O = i & 3
	if 4 <= uint32(i) {
		goto u
	}
	t = f
	T = f
v:
	u = N + t
	v = c + t
	U = T
	V = O
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	W = aH ^ aI | U
	w = 1
	X = V - w
	if X != 0 {
		u = u + w
		v = v + w
		U = W
		V = X
		goto w
	}
	Y = W
x:
	Z = Y & 255
y:
	d = base.B2i32(Z == 0)
	goto a
r:
	m.StepsLeft = b - 1
	av = Fn7323(m, L, c, K, J)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av != 0 {
		goto s
	}
	d = 0
	goto a
t:
	Z = 0
	goto y
u:
	j = f
	P = f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = N + j
	az = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = c + j
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Q = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k+Q))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l+Q))))
	R = 2
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(k+R))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l+R))))
	S = 3
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k+S))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l+S))))
	r = P | (az ^ aA) | (aB ^ aC) | (aD ^ aE) | (aF ^ aG)
	s = j + 4
	if i&-4 != s {
		j = s
		P = r
		goto z
	}
	if O == 0 {
		Y = r
		goto x
	}
	t = s
	T = r
	goto v
j:
	m.StepsLeft = b - 1
	Fn7325(m, c, aa)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto k
l:
	an = 0
	goto q
m:
	o = g
	ad = g
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = ab + o
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = c + o
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ae = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p+ae))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q+ae))))
	af = 2
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p+af))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q+af))))
	ag = 3
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p+ag))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(q+ag))))
	x = ad | (aL ^ aM) | (aN ^ aO) | (aP ^ aQ) | (aR ^ aS)
	y = o + 4
	if n&-4 != y {
		o = y
		ad = x
		goto A
	}
	if ac == 0 {
		am = x
		goto p
	}
	z = y
	ah = x
	goto n
}
func Fn10052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, w, b, p, q, e, i, j, r, f, x, y, z, d, s, g int32
	var A, B, k, C, t, l, u, n, D, E, F, o int32
	var G, H, I, J, v, K, L int64
	h = 0
	w = m.G0
	b = w - 112
	m.G0 = b
	if base.B2i32(l1&3 == h)|base.B2i32(l0 == h) != 0 {
		o = h
		goto a
	}
	if l1&1 == 0 {
		d = h
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if p == 0 {
		goto d
	}
	q = 32
	e = b + q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8747262
	i = b + 52
	j = 1
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if r == 0 {
		d = j
		goto b
	}
	f = b + 12
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 8415747
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	G = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(i))) = H
	d = j + 1
b:
	if l1&2 == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if s == 0 {
		goto c
	}
	g = b + 12
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8766569
	k = b + 32 + d*20
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	I = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(k))) = J
	t = d + 1
f:
	l = b + 12
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l))) = v
	u = b + 32
	n = u + t*20
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = D
	K = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(n))) = L
	m.StepsLeft = c - 1
	E = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, u, l3)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	o = E
a:
	m.G0 = b + 112
	m.StepsLeft = c
	return o
d:
	i = b + 32
	j = 0
	goto e
c:
	if d != 0 {
		t = d
		goto f
	}
	o = 0
	goto a
g:
	m.StepsLeft = c
	return 0
}
func Fn10096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, e, i, r, j, s, t, k, g, c, u, l, v, n, w, o int32
	var x, p, y, d, z, A, B, C, D, f int32
	var h int64
	q = m.G0
	e = q - 32
	m.G0 = e
	i = l2 - 1454
	if 3 <= uint32(i) {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[54])))
	g = 0
	m.StepsLeft = a - 1
	c = Fn11736(m, 124, 8993003, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c))) = k
	m.StepsLeft = a - 1
	l = Fn8447(m, l0, 8857595, l1)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l
	m.StepsLeft = a - 1
	n = Fn8447(m, l0, 8861044, l1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = n
	m.StepsLeft = a - 1
	o = Fn8447(m, l0, 8864712, l1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = o
	m.StepsLeft = a - 1
	p = Fn8447(m, l0, 8882065, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(b, uint32(c)+120)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = p
	h = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(b, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(b, uint32(c)+40)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = d
	if base.B2i32(l == d)|base.B2i32(n == d)|(base.B2i32(o == d)|base.B2i32(p == d)) == d {
		goto d
	}
	m.StepsLeft = a - 1
	Fn10097(m, c)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8414317)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(k)))
	*(*int32)(unsafe.Add(b, uint32(e))) = C
	m.StepsLeft = a - 1
	Fn11734(m, 15, 786691, 8402895, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = g
b:
	m.G0 = e + 32
	m.StepsLeft = a
	return f
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, j, 8414317)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = l2
	m.StepsLeft = a - 1
	Fn11734(m, 15, 524550, 8760044, e+16)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		f = j
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	f = c
	goto b
}
func Fn10257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, s, t, u, i, v, j, w, k, x, l, y, z, n int32
	var A, o, B, p, C, D, e, f, g, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, h, T, U, c int32
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch r {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = 0
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 == 0 {
		goto g
	}
	if uint32(l3) < uint32(i) {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, n, 8640091)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 128, o, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = n
	goto b
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	m.StepsLeft = b - 1
	t = Fn10258(m, l0, l1, l2, l3, s&1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = t
		goto b
	}
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	c = 1
	goto b
h:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, j, 8640239)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 106, k, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = j
	goto b
k:
	p = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if p == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	C = Fn6495(m, p)
	a = m.M
	b = m.StepsLeft
	D = base.I32_div_s(C+7, int32(8))
	e = D
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	f = 0
	m.StepsLeft = b - 1
	g = Fn6423(m, e, 8993003, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		c = f
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn10258(m, l0, g, d+12, e, 1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		h = f
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 1 {
		goto n
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	h = 1
c:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn6426(m, g, T, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = h
	goto b
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y != 0 {
		goto k
	}
	goto j
l:
	e = -1
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Q = Fn8297(m, l1, I, g, J, K, L, N, O, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		h = f
		goto c
	}
	goto d
	goto d
}
func Fn10268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, s, t, u, i, v, j, w, k, x, l, y, z, n, A int32
	var o, B, e, p, C, D, f, g, E, F, G, q, H, I, J, K int32
	var L, N, O, P, h, Q, c int32
	r = m.G0
	d = r - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	switch s {
	case 0:
		goto d
	case 1:
		goto e
	default:
		c = 0
	}
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
e:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if l1 == 0 {
		goto f
	}
	if uint32(l3) < uint32(i) {
		goto g
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l != 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, n, 8640089)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 128, o, o)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = n
	goto b
d:
	m.StepsLeft = a - 1
	t = Fn10269(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = t
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = i
	c = 1
	goto b
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, j, 8640217)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 106, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = j
	goto b
j:
	e = 0
	p = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if p != 0 {
		goto k
	}
	f = e
l:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = f
	m.StepsLeft = a - 1
	g = Fn6423(m, f, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		c = e
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn10269(m, l0, g, d+12, f)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if F == 0 {
		h = e
		goto c
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	K = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	N = Fn8326(m, l1, H, g, q, I, J, K, L, 0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		h = e
		goto c
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(l2))) = P
	h = 1
c:
	m.StepsLeft = a - 1
	Fn6426(m, g, q, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = h
	goto b
h:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if y != 0 {
		goto j
	}
	goto i
k:
	m.StepsLeft = a - 1
	C = Fn8060(m, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = int32(uint32(C+7) >> 3)
	goto l
}
func Fn10626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, e, d, q, i, f, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, l, n int32
	var o, p, O, P, Q, R, S, T, U, V, W, X, Y, Z, j, aa int32
	var ab, k int32
	g = 0
	h = m.G0
	c = h + -64
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(e)+148))
	if l5 == g {
		goto d
	}
	l = 1
	n = l4 << (uint(l) % 32)
	o = l5 - l
	p = h + -32
	m.StepsLeft = a - 1
	O = Fn10626(m, l0, l1, l2, l3, n, o, p)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		j = g
		goto b
	}
	m.StepsLeft = a - 1
	Q = Fn10626(m, l0, l1, l2, l3, n|1, o, c)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		j = g
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	m.T0[S].(func(*base.Module, int32, int32))(m, l3, l5)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(d)+32))
	m.StepsLeft = a - 1
	m.T0[U].(func(*base.Module, int32, int32))(m, l3, l4)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(e)+152))
	X = *(*int32)(unsafe.Add(b, uint32(W)+16))
	m.StepsLeft = a - 1
	Y = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l2, l3, p, c, l6, 32)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = Y
b:
	m.StepsLeft = a - 1
	Fn6408(m, h+-32, 32)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c, 32)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = j
c:
	m.G0 = c - -64
	m.StepsLeft = a
	return k
d:
	q = *(*int32)(unsafe.Add(b, uint32(e)+144))
	i = *(*int32)(unsafe.Add(b, uint32(q)+12))
	f = h + -32
	r = *(*int32)(unsafe.Add(b, uint32(d)+40))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32, int32))(m, f, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, f, 6)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, f, l3)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)+32))
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32, int32))(m, f, l4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(e)+152))
	A = *(*int32)(unsafe.Add(b, uint32(z)+4))
	m.StepsLeft = a - 1
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l2, l1, f, c, 32)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(b, uint32(d)+24))
	m.StepsLeft = a - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, l3, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(d)+32))
	m.StepsLeft = a - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, l3, l4)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)+152))
	J = *(*int32)(unsafe.Add(b, uint32(I)+12))
	m.StepsLeft = a - 1
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l2, l3, c, i, l6, 32)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, c, i)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		k = K
		goto c
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn6408(m, c, i)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = g
	goto c
}
func Fn10632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, E, e, F, G, H, s, I, J, K, L, h, j, N, k, O int32
	var t, u, P, v, w, Q, f, x, R, S, l, T, U, V, y, W int32
	var X, Y, Z, aa, ab, ac, i, ad, ae, af, c, n, ag, o, z, A int32
	var B, p, ah, ai, aj, ak, q, r, al, C, D, am, an, g int32
	d = 0
	E = m.G0
	e = E - 32
	m.G0 = e
	if l0 == d {
		g = d
		goto b
	}
	if l1 == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	h = K
	j = L
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	m.StepsLeft = b - 1
	k = Fn6282(m, N)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b - 1
	t = Fn6282(m, O)
	a = m.M
	b = m.StepsLeft
	if k != t {
		v = t
		goto i
	}
	u = 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if P != 0 {
		h = h + u
		j = j + u
		goto h
	}
	v = k
i:
	if k-v != 0 {
		g = d
		goto b
	}
	m.StepsLeft = b - 1
	w = Fn10202(m, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	if w == 0 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = 0
	f = e + 4
	x = l0 + 324
	m.StepsLeft = b - 1
	R = Fn6693(m, f, x, 256)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto e
	}
	l = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+144))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	y = V - 1460
	if 11 < uint32(y) {
		i = l
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[55])))
	m.StepsLeft = b - 1
	X = Fn9711(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		i = l
		goto c
	}
	m.StepsLeft = b - 1
	Z = Fn9706(m, f, -1, W, 11)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		i = l
		goto c
	}
	m.StepsLeft = b - 1
	ab = Fn9712(m, f)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = base.B2i32(ab != 0)
c:
	if i == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ad = Fn6696(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto k
	}
e:
	m.StepsLeft = b - 1
	Fn6701(m, e+4)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	am = Fn10636(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = am
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return g
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8445715)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 114, s, s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		g = d
		goto b
	}
a:
	m.StepsLeft = b
	return 0
k:
	c = e + 4
	n = l0 + 580
	if n == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
l:
	o = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z == o {
		goto m
	}
	p = z
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if ah&1 != 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = p + ak
f:
	r = q
p:
	m.StepsLeft = b - 1
	Fn6701(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	D = base.B2i32(C == 0)
	if D|D != 0 {
		goto d
	}
	base.MemoryCopy(m, x, r, C)
	goto d
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == 0 {
		q = o
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		q = o
		goto f
	}
	p = B
	goto n
o:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = p + ai - aj
	goto p
}
func Fn10854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, j, r, s, t, u, v, w, k, l, e, x, y, z, A int32
	var B, C, D, E, F, G, n, o, g, H, h, I, J, i, p, K int32
	var L, N, f, O, d int32
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 0
	j = -1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	r = *(*int32)(unsafe.Add(b, uint32(l6)+8))
	if r != 0 {
		goto d
	}
	if l4 == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(b, uint32(l6)+4))
	m.StepsLeft = a - 1
	D = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, C, c+4, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	G = *(*int32)(unsafe.Add(b, uint32(c)+4))
	n = F
	o = G
g:
	m.StepsLeft = a - 1
	g = Fn11088(m, l1, l2, o, n, l5, l6)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g != 0 {
		goto h
	}
	i = 0
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	K = *(*int32)(unsafe.Add(b, uint32(c)))
	switch K - 6 {
	case 0:
		goto i
	default:
		f = i
	case 10:
		goto j
	}
c:
	m.StepsLeft = a - 1
	Fn7885(m, g)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = f
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
d:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = -1
	if l4 != 0 {
		goto k
	}
	k = j
	l = 0
l:
	m.StepsLeft = a - 1
	e = Fn11087(m, l1, l2, l, k, l5, l6)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	z = Fn10799(m, l0, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7902(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = z
	goto b
k:
	s = *(*int32)(unsafe.Add(b, uint32(l6)+4))
	m.StepsLeft = a - 1
	t = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, s, c+12, c+8)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	k = v
	l = w
	goto l
a:
	m.StepsLeft = a
	return 0
n:
	d = 0
	goto b
m:
	m.StepsLeft = a - 1
	Fn7902(m, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	goto b
e:
	n = -1
	o = 0
	goto g
f:
	d = 0
	goto b
h:
	h = 0
	m.StepsLeft = a - 1
	I = Fn7160(m, 3733, 8780850, l0, g, h, h, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = I
	goto c
j:
	m.StepsLeft = a - 1
	Fn6418(m, p)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = i
	goto c
i:
	m.StepsLeft = a - 1
	Fn6548(m, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = i
	goto c
}
func Fn11100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, p, c, q, r, s, t, f, u, v, g, w, x, h, i, j int32
	var y, z, k, A, B, C, l, D, E, F, n, G, e, H, I, o int32
	var J int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if p == -1330253538 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8538196)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 116, o, o)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	c = d + 4
	q = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch q - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8538196)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 133, n, n)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return e
g:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d + 24
	e = 1
	goto b
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8538196)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 131, l, l)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = x
	h = *(*int32)(unsafe.Add(b, uint32(c)+16))
	*(*int32)(unsafe.Add(b, uint32(l3))) = h
	i = 0
	if 102400 < uint32(h) {
		e = i
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l2)))
	if 10240 < uint32(j) {
		e = i
		goto b
	}
	if base.B2i32(w == 0)|j != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8538196)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 121, k, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v == 0 {
		goto h
	}
	g = 1
	goto c
e:
	r = *(*int32)(unsafe.Add(b, uint32(l1)))
	if r != 1 {
		g = 0
		goto c
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8538196)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11734(m, 9, 132, f, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn11417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var P, c, g, Q, s, i, t, R, u, v, j, S, T, U, V, w int32
	var k, x, W, y, z, l, X, Y, Z, aa, A, n, B, ab, C, D int32
	var d, ac, ad, ae, af, ag, o, ah, E, p, F, ai, G, H, e, aj int32
	var ak, al, am, an, ao, I, q, J, ap, K, L, r, aq, ar, h, as int32
	var N, at, O, au, f int32
	P = m.G0
	c = P - 16
	m.G0 = c
	g = 1
	if l1 == 0 {
		f = g
		goto c
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if Q == 0 {
		f = g
		goto c
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s == 0 {
		goto e
	}
	i = l1
	t = s
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	R = Fn18578(m, 8585694, t)
	b = m.M
	a = m.StepsLeft
	if R == 0 {
		goto m
	}
	u = i + 20
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	if v != 0 {
		i = u
		t = v
		goto l
	}
e:
	j = 0
n:
	if j == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	S = Fn6709(m, j, c+12)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	V = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if U == V {
		goto f
	}
	h = 105
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, N, 8484193)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, h, O, O)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = N
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return f
b:
	h = 103
	goto d
f:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)))
	if w == 0 {
		goto g
	}
	k = l1
	x = w
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	W = Fn18578(m, 8585701, x)
	b = m.M
	a = m.StepsLeft
	if W == 0 {
		goto p
	}
	y = k + 20
	z = *(*int32)(unsafe.Add(b, uint32(y)))
	if z != 0 {
		k = y
		x = z
		goto o
	}
g:
	l = 0
q:
	if l == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	X = Fn6709(m, l, c+12)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	aa = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if Z == aa {
		goto h
	}
	h = 109
	goto d
m:
	j = i
	goto n
a:
	m.StepsLeft = a
	return 0
h:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	if A == 0 {
		goto i
	}
	n = l1
	B = A
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ab = Fn18578(m, 8756177, B)
	b = m.M
	a = m.StepsLeft
	if ab == 0 {
		goto s
	}
	C = n + 20
	D = *(*int32)(unsafe.Add(b, uint32(C)))
	if D != 0 {
		n = C
		B = D
		goto r
	}
i:
	d = 0
t:
	if d != 0 {
		goto u
	}
v:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)))
	if E == 0 {
		goto j
	}
	p = l1
	F = E
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ai = Fn18578(m, 8401817, F)
	b = m.M
	a = m.StepsLeft
	if ai == 0 {
		goto x
	}
	G = p + 20
	H = *(*int32)(unsafe.Add(b, uint32(G)))
	if H != 0 {
		p = G
		F = H
		goto w
	}
j:
	e = 0
y:
	if e != 0 {
		goto z
	}
A:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	if I == 0 {
		goto k
	}
	q = l1
	J = I
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ap = Fn18578(m, 8574736, J)
	b = m.M
	a = m.StepsLeft
	if ap == 0 {
		goto C
	}
	K = q + 20
	L = *(*int32)(unsafe.Add(b, uint32(K)))
	if L != 0 {
		q = K
		J = L
		goto B
	}
k:
	r = 0
D:
	if r == 0 {
		f = g
		goto c
	}
	m.StepsLeft = a - 1
	aq = Fn6709(m, r, l0+84)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		f = g
		goto c
	}
	goto b
p:
	l = k
	goto q
s:
	d = n
	goto t
u:
	ac = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if ac != 5 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(b, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(b, uint32(d)+12))
	af = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	ag = *(*int32)(unsafe.Add(b, uint32(af)+12))
	m.StepsLeft = a - 1
	o = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, l0, ad, ae)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	if o == 0 {
		h = 115
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+672)) = o
	goto v
x:
	e = p
	goto y
z:
	aj = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if aj != 5 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(b, uint32(e)+8))
	al = *(*int32)(unsafe.Add(b, uint32(e)+12))
	am = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	an = *(*int32)(unsafe.Add(b, uint32(am)+16))
	m.StepsLeft = a - 1
	m.T0[an].(func(*base.Module, int32, int32, int32))(m, l0, ak, al)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto A
C:
	r = q
	goto D
}
func Fn11962(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, v, g, h, w, x, i, y, l, n, z, A, B, j, C, o int32
	var p, D, E, d, F, c, G, H, I, J, K, q, L, N, O, P int32
	var r, s, t, Q, u, e, f, R, S, T, U int32
	k = 0
	v = m.G0
	g = v - 16
	m.G0 = g
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = k
	m.StepsLeft = a - 1
	h = Fn7054(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	if h == 0 {
		e = k
		f = k
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	i = Fn4536(m, x, 8401984, 8)
	b = m.M
	a = m.StepsLeft
	if i == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	if y != 6 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(i)))
	n = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if n == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn7063(m, h, 8415747, l+16, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto e
	}
c:
	B = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	j = Fn4536(m, B, 8402698, 7)
	b = m.M
	a = m.StepsLeft
	if j == 0 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j)+8)))
	if C != 6 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(j)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if p == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	D = Fn7063(m, h, 8766569, o+16, p)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
d:
	m.StepsLeft = a - 1
	d = Fn7064(m, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn11960(m, l1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if base.B2i32(d == 0)|base.B2i32(c == 0) != 0 {
		e = c
		f = d
		goto b
	}
	if j|i != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	L = Fn6888(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		e = c
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn6892(m, c, g+12)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O <= 0 {
		e = c
		f = d
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if r == 0 {
		e = c
		f = d
		goto b
	}
	s = r
	t = 1
g:
	m.StepsLeft = a - 1
	Fn11994(m, l0, s, t)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = c
	f = d
b:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8405(m, e)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6885(m, f)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7055(m, h)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.G0 = g + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	u = 0
	e = u
	f = u
	goto b
f:
	m.StepsLeft = a - 1
	H = Fn6895(m, c)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H <= 0 {
		e = c
		f = d
		goto b
	}
	m.StepsLeft = a - 1
	J = Fn6896(m, c, g+12, 135, d)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		e = c
		f = d
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if q == 0 {
		e = c
		f = d
		goto b
	}
	s = q
	t = base.B2i32(i != 0)
	goto g
}
func Fn12032(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, P, w, Q, x, c, y, k, d, g, R, z, A, l, n, B int32
	var C, S, T, D, h, E, i, F, U, V, G, W, o, H, X, I int32
	var J, K, Y, p, q, r, s, t, Z, j, f, u, aa, L, v, ab int32
	var N, ac, ad, ae, O, af int32
	e = 0
	P = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if P != 2 {
		goto f
	}
	c = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 8 {
		goto g
	}
	G = y
h:
	if G&255 == 6 {
		goto i
	}
	o = 1
	m.StepsLeft = a - 1
	H = Fn690(m, c, o)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if H == 0 {
		goto j
	}
	I = H
k:
	j = 0
	f = I
b:
	m.StepsLeft = a - 1
	u = Fn11805(m, j, f, 1)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if u == 0 {
		goto l
	}
	L = 0
	m.StepsLeft = a - 1
	v = Fn11815(m, l0 - -64, 1, L, L, 2)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	N = Fn7913(m, u, v)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if N < 0 {
		goto n
	}
o:
	m.StepsLeft = a - 1
	Fn8226(m, v)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	O = N
p:
	if f != 0 {
		goto q
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = O
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn673(m, q, s, p, t, r)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	w = 2
	m.StepsLeft = a - 1
	Fn672(m, w, w)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		x = 0
		p = x
		q = 1
		r = e
		s = e
		t = x
		goto c
	}
a:
	m.StepsLeft = a
	return
j:
	J = 0
	K = *(*int32)(unsafe.Add(b, _consts[56]))
	if K == J {
		goto r
	}
	Y = *(*int32)(unsafe.Add(b, uint32(K)+4))
	p = Y + 16
	q = 5
	r = c
	s = o
	t = 0
	goto c
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	d = *(*int32)(unsafe.Add(b, _consts[56]))
	if d == 0 {
		j = k
		f = e
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if g == d {
		j = k
		f = e
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if R&1 != 0 {
		goto s
	}
	D = g
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(D)+8))
	E = base.B2i32(h == d)
	if h == d {
		i = E
		goto d
	}
	if h != 0 {
		D = h
		goto t
	}
	i = E
d:
	F = i
u:
	if F != 0 {
		goto v
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	G = V
	goto h
s:
	z = *(*int32)(unsafe.Add(b, uint32(g)+272))
	if z == 0 {
		goto w
	}
	A = z + 1
	l = 0
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = A - 1
	B = 0
	C = base.B2i32(n != B)
	if n == B {
		i = C
		goto d
	}
	S = *(*int32)(unsafe.Add(b, uint32(g)+288))
	T = *(*int32)(unsafe.Add(b, uint32(S+l)))
	if T != d {
		A = n
		l = l + 4
		goto x
	}
	i = C
	goto d
w:
	F = 0
	goto u
v:
	U = *(*int32)(unsafe.Add(b, uint32(c)))
	j = U
	f = e
	goto b
i:
	W = *(*int32)(unsafe.Add(b, uint32(c)))
	I = W
	goto k
r:
	p = J
	q = 9
	r = c
	s = o
	t = 34
	goto c
l:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = -1
	m.StepsLeft = a
	return
m:
	O = -1
	goto p
n:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto o
q:
	m.StepsLeft = a - 1
	Fn7802(m, u)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12035(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, v, Q, w, R, x, c, y, k, d, g, S, z, A, l, n int32
	var B, C, T, U, D, h, E, i, F, V, W, G, X, o, H, Y int32
	var I, J, K, Z, p, q, r, s, t, aa, f, j, u, ab, L, ac int32
	var N, ad, O, ae, P, af, ag, ah, ai int32
	_ = ag
	e = 0
	v = 1
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if Q != v {
		goto f
	}
	c = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 8 {
		goto g
	}
	G = y
h:
	if G&255 == 6 {
		goto i
	}
	o = 1
	m.StepsLeft = a - 1
	H = Fn690(m, c, o)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if H == 0 {
		goto j
	}
	I = H
k:
	f = 0
	j = I
b:
	m.StepsLeft = a - 1
	u = Fn11805(m, f, j, 1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if u == 0 {
		goto l
	}
	if f == 0 {
		P = u
		goto e
	}
	m.StepsLeft = a - 1
	N = Fn7803(m, u)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if N != 0 {
		P = N
		goto e
	}
	O = 0
	m.StepsLeft = a - 1
	Fn18325(m, O, 2, 8729849, O)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn673(m, q, s, p, t, r)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	w = 1
	m.StepsLeft = a - 1
	Fn672(m, w, w)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		x = 0
		p = x
		q = v
		r = e
		s = e
		t = x
		goto c
	}
a:
	m.StepsLeft = a
	return
j:
	J = 0
	K = *(*int32)(unsafe.Add(b, _consts[56]))
	if K == J {
		goto m
	}
	Z = *(*int32)(unsafe.Add(b, uint32(K)+4))
	p = Z + 16
	q = 5
	r = c
	s = o
	t = 0
	goto c
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	d = *(*int32)(unsafe.Add(b, _consts[56]))
	if d == 0 {
		f = k
		j = e
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if g == d {
		f = k
		j = e
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if S&1 != 0 {
		goto n
	}
	D = g
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(D)+8))
	E = base.B2i32(h == d)
	if h == d {
		i = E
		goto d
	}
	if h != 0 {
		D = h
		goto o
	}
	i = E
d:
	F = i
p:
	if F != 0 {
		goto q
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	G = W
	goto h
n:
	z = *(*int32)(unsafe.Add(b, uint32(g)+272))
	if z == 0 {
		goto r
	}
	A = z + 1
	l = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = A - 1
	B = 0
	C = base.B2i32(n != B)
	if n == B {
		i = C
		goto d
	}
	T = *(*int32)(unsafe.Add(b, uint32(g)+288))
	U = *(*int32)(unsafe.Add(b, uint32(T+l)))
	if U != d {
		A = n
		l = l + 4
		goto s
	}
	i = C
	goto d
r:
	F = 0
	goto p
q:
	V = *(*int32)(unsafe.Add(b, uint32(c)))
	f = V
	j = e
	goto b
i:
	X = *(*int32)(unsafe.Add(b, uint32(c)))
	I = X
	goto k
m:
	p = J
	q = 9
	r = c
	s = o
	t = 34
	goto c
l:
	L = 0
	m.StepsLeft = a - 1
	Fn18325(m, L, 2, 8722692, L)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
e:
	af = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	ag = Fn719(m, l1, af)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(ai-8))) = P
	m.StepsLeft = a
	return
}
func Fn12481(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, T, w, U, g, V, x, y, W, z, h, A, X, Y, c, i int32
	var Z, B, C, aa, D, j, E, ab, ac, f, ad, ae, af, ag, ah, d int32
	var ai, F, aj, ak, o, p, al, G, q, H, k, l, am, I, an, ao int32
	var J, r, K, s, e, ap, aq, ar, as, L, at, N, O, t, u, v int32
	var P, Q, R, S, au int32
	_ = aj
	n = 0
	T = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if T != 2 {
		goto k
	}
	g = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if V != 6 {
		goto l
	}
	z = *(*int32)(unsafe.Add(b, uint32(g)))
	if z != 0 {
		h = z
		goto c
	}
	c = 0
m:
	i = l0 - -64
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if Z != 6 {
		goto n
	}
	D = *(*int32)(unsafe.Add(b, uint32(i)))
	if D != 0 {
		j = D
		goto d
	}
	f = 0
o:
	m.StepsLeft = a - 1
	ad = Fn12478(m, c)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	af = Fn12478(m, f)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	d = ah - 72
	m.StepsLeft = a - 1
	Fn12468(m, d)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if F == 0 {
		goto p
	}
	o = F
q:
	p = *(*int32)(unsafe.Add(b, uint32(d)+16))
	al = *(*int32)(unsafe.Add(b, uint32(d)+12))
	G = *(*int32)(unsafe.Add(b, uint32(p+(al|o)<<2)))
	if G == -1 {
		goto f
	}
	q = G + p
	H = *(*int32)(unsafe.Add(b, uint32(q)+20))
	if H == c {
		s = q
		goto g
	}
	k = q
	l = H
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = *(*int32)(unsafe.Add(b, uint32(k)+16))
	if base.B2i32(l == 0)|base.B2i32(am != o) != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(l)+12))
	an = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if I != an {
		goto h
	}
	m.StepsLeft = a - 1
	ao = Fn18572(m, l+16, c+16, I)
	b = m.M
	a = m.StepsLeft
	if ao == 0 {
		s = k
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if J == -1 {
		goto f
	}
	r = J + p
	K = *(*int32)(unsafe.Add(b, uint32(r)+20))
	if K != c {
		k = r
		l = K
		goto r
	}
	s = r
g:
	e = s
s:
	if e == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	ap = Fn4591(m, d, e, f)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(e))) = f
	as = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if as&64 != 0 {
		goto v
	}
	L = 262
w:
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = L
x:
	m.StepsLeft = a - 1
	Fn12477(m, d)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
e:
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	Fn673(m, S, Q, 0, R, P)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a
	return
k:
	w = 2
	m.StepsLeft = a - 1
	Fn672(m, w, w)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		P = n
		Q = n
		R = n
		S = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
b:
	P = t
	Q = u
	R = v
	S = 9
	goto i
j:
	t = N
	u = O
	v = 16
	goto b
c:
	A = 16
	X = *(*int32)(unsafe.Add(b, uint32(h)+12))
	m.StepsLeft = a - 1
	Y = Fn18585(m, h+A)
	b = m.M
	a = m.StepsLeft
	if X == Y {
		c = h
		goto m
	}
	t = g
	u = 1
	v = A
	goto b
l:
	x = 1
	m.StepsLeft = a - 1
	y = Fn690(m, g, x)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if y != 0 {
		h = y
		goto c
	}
	N = g
	O = x
	goto j
d:
	E = 16
	ab = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	ac = Fn18585(m, j+E)
	b = m.M
	a = m.StepsLeft
	if ab == ac {
		f = j
		goto o
	}
	t = i
	u = 2
	v = E
	goto b
n:
	B = 2
	m.StepsLeft = a - 1
	C = Fn690(m, i, B)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if C == 0 {
		N = i
		O = B
		goto j
	}
	j = C
	goto d
p:
	m.StepsLeft = a - 1
	aj = Fn4520(m, c)
	b = m.M
	a = m.StepsLeft
	ak = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = ak
	goto q
f:
	e = 0
	goto s
t:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
u:
	m.StepsLeft = a - 1
	Fn4593(m, d, e)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto x
v:
	L = 6
	goto w
}
func Fn12754(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, f, s, g, t, u int32
	var v, w, x, y, h, z, A, B, C, D, E, F, G, H, I, J int32
	var e int32
	_, _, _ = s, H, J
	i = m.G0
	c = i - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if j&1 != 0 {
		goto i
	}
	switch d - 2 {
	case 0:
		goto j
	case 1:
		goto a
	case 2:
		goto d
	case 3:
		goto k
	default:
	}
	switch d - 24 {
	case 0, 3:
		goto d
	case 1, 2:
		goto a
	default:
	}
	switch d - 97 {
	case 0:
		goto f
	case 1, 2, 3:
		goto a
	case 4:
		goto l
	default:
	}
	switch d - 138 {
	case 0:
		goto d
	case 1:
		goto f
	default:
	}
	if base.B2i32(d == 115)|base.B2i32(d == 124) != 0 {
		goto d
	}
	if d != 173 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	l = Fn12771(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = l
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
c:
	e = 1
	goto e
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	J = Fn2374(m, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8241
	goto c
a:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	H = Fn2374(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8241
	e = 0
	goto e
i:
	if d == 139 {
		goto m
	}
	if d == 32 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return 0
j:
	f = 48
	base.MemoryFill(m, c, int32(0), f)
	base.MemoryCopy(m, c, l1, f)
	m.StepsLeft = b - 1
	s = Fn12627(m, l1)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g == t {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u == g {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x == y {
		goto h
	}
	m.StepsLeft = b - 1
	h = Fn12803(m, l0, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = h
	if h == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if A == 0 {
		goto o
	}
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+144)) = 3
	e = 1
	goto e
f:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto c
l:
	m.StepsLeft = b - 1
	p = Fn12779(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = p
	goto e
k:
	m.StepsLeft = b - 1
	Fn12794(m, l0, l1, 16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto c
n:
	base.MemoryFill(m, c, int32(0), int32(48))
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if D == E {
		goto c
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto p
}
func Fn12796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, c, u, v, w, N, O, d, P, Q, R, x, p, y, z, S int32
	var i, q, j, T, U, k, A, B, C, r, s, D, E, V, l, t int32
	var n, W, X, o, F, G, H, g, Y, Z, aa, I, ab, ac, ad, ae int32
	var af, J, K, ag, ah, ai, f, e, aj, ak, al, h int32
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if l1 != 0 {
		d = l1
		goto d
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w == u {
		d = u
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	O = *(*int32)(unsafe.Add(a, uint32(N+w<<2-4)))
	d = O
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if P != 1 {
		f = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Q != 2 {
		e = d
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = R - 178
	if base.B2i32(11 < uint32(x))|base.B2i32(int32(1)<<(uint(x)%32)&2371 == 0) != 0 {
		e = d
		goto c
	}
	p = c + 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	i = 1 - z
	q = S + z<<2 - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 181 == T {
		goto o
	}
p:
	i = i + 1
	q = q - 4
	goto m
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
c:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aj != 181 {
		h = e
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ak != 2 {
		h = e
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+92))
	h = al
	goto b
a:
	if f != 0 {
		e = f
		goto c
	}
	h = 0
	goto b
q:
	s = c + 8
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	l = 1 - E
	t = V + E<<2 - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 1 {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(t)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 178 == W {
		goto t
	}
u:
	l = l + 1
	t = t - 4
	goto r
e:
	goto q
f:
	r = C
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	C = B
	goto f
n:
	k = 0
	if p == k {
		r = k
		goto e
	}
	A = k
	B = k
	goto g
v:
	if p == 0 {
		C = j
		goto f
	}
	A = 0 - i
	B = j
	goto g
o:
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if U == 2 {
		goto v
	}
	goto p
w:
	if r != 0 {
		goto x
	}
	if g != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ab == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	f = ad
	goto a
j:
	goto w
k:
	g = H
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	H = G
	goto k
s:
	o = 0
	if s == o {
		g = o
		goto j
	}
	F = o
	G = o
	goto l
y:
	if s == 0 {
		H = n
		goto k
	}
	F = 0 - l
	G = n
	goto l
t:
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if X == 2 {
		goto y
	}
	goto u
i:
	f = 0
	goto a
h:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if ae != 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = af - 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(ag) <= uint32(J) {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+J<<2)))
	f = ai
	goto a
x:
	if g != 0 {
		goto A
	}
B:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+92))
	h = aa
	goto b
A:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(Y) <= uint32(Z) {
		goto h
	}
	goto B
z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	f = g
	goto a
}
func Fn12996(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, q, r, c, s, t, e, j, f, u, v, h, w, k, x, l int32
	var y, z, n, A, d, B, C, o, D, g, E, F, p, G, H, I int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn2380(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	d = q
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if uint32(d) < uint32(i) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 27
	g = d
k:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = g - F
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = G + p
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if H == 9 {
		goto l
	}
c:
	m.StepsLeft = b
	return c
b:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if 10 <= uint32(j-1) {
		goto m
	}
	f = e
n:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.StepsLeft = b - 1
	h = Fn2393(m, u, v+1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = x + 1
	if l != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(z)
r:
	n = 0
s:
	if n != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+68)) = c
	goto h
m:
	if j != 11 {
		goto r
	}
	f = e + 32
	goto n
o:
	k = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	n = k
	goto s
p:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, h, y, l)
	goto q
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[57])))
	m.StepsLeft = b - 1
	o = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, d, i)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	g = o
	goto k
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I != 1 {
		d = g
		goto i
	}
	goto c
	goto c
}
func Fn13084(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, x, e, k, y, l, z, g, A, B, n, o, C, p, q, r int32
	var s, D, t, u, h, v, E, F, G, H, I, c, i, J, d, w int32
	var K, L, N, O, P, Q, f, R, S int32
	j = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	k = 1
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if y != k {
		goto g
	}
	g = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if A == 6 {
		goto h
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn690(m, g, n)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		t = o
		goto c
	}
	p = g
	q = n
	r = 9
	s = 4
i:
	m.StepsLeft = a - 1
	Fn673(m, r, q, 0, s, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = u - 16
	v = *(*int32)(unsafe.Add(b, uint32(h)))
	if v == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(b, uint32(v)))
	I = m.G0
	c = I - 208
	m.G0 = c
	m.StepsLeft = a - 1
	i = Fn13009(m, c+40, c+16, t, h)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	d = H
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		goto e
	}
	w = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	K = Fn12849(m, c+16, d, i, c+8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn13010(m, K)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		f = w
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c)+12)))
	if P == 1 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+20))
	d = Q
	goto k
g:
	l = 1
	m.StepsLeft = a - 1
	Fn672(m, l, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		p = j
		q = j
		r = k
		s = 0
		goto i
	}
a:
	m.StepsLeft = a
	return
h:
	B = *(*int32)(unsafe.Add(b, uint32(g)))
	t = B
	goto c
j:
	E = *(*int32)(unsafe.Add(b, uint32(u)+16))
	F = *(*int32)(unsafe.Add(b, uint32(E)+4))
	*(*int32)(unsafe.Add(b, uint32(e))) = F
	m.StepsLeft = a - 1
	Fn4505(m, 0, 8793108, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
b:
	m.StepsLeft = a - 1
	Fn13011(m, c+40, c+16, i)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
f:
	m.G0 = c + 208
	goto d
e:
	f = 0
	goto b
l:
	f = d
	goto b
m:
	m.StepsLeft = a - 1
	Fn13476(m, f, l1, h)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn13155(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, l, s, c, t, u, i, v, e, f, w, n, x, y, z, o int32
	var k, g, h, A, p, q, d, B, r, C int32
	var D int64
	j = 0
	if l0 == j {
		c = j
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		c = j
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	c = s
b:
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	i = Fn5493(m, u, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if o == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	g = Fn18585(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn5014(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	p = h + 16
	if g != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(g+p))) = uint8(q)
	m.StepsLeft = b
	return q
d:
	m.StepsLeft = b - 1
	Fn12438(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		m.StepsLeft = b
		return -1
	}
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	e = Fn18585(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5014(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = f + 16
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	y = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
h:
	base.MemoryCopy(m, n, i, e)
	goto i
c:
	m.StepsLeft = b - 1
	d = Fn4990(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	D = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = D
	C = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = C
	m.StepsLeft = b
	return r
f:
	base.MemoryCopy(m, p, k, g)
	goto g
}
func Fn13204(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Q, c, v, R, w, S, x, e, y, k, d, f, T, z, A int32
	var l, n, B, C, U, V, D, g, E, h, F, W, i, G, X, Y int32
	var Z, aa, H, o, I, J, ab, p, q, r, s, t, ac, K, L, ad int32
	var ae, af, N, ag, j, ah, O, P int32
	u = 0
	Q = m.G0
	c = Q - 32
	m.G0 = c
	v = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != v {
		goto f
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto g
	}
	H = y
h:
	o = 1
	if H&255 == o {
		goto i
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[60]))
	if J == I {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p = o
	q = 4
	r = e
	s = ab + 16
	t = 0
d:
	m.StepsLeft = b - 1
	Fn673(m, q, p, s, t, r)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K-16)))
	if L == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	j = ag
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = base.B2i32(N == j)
	if ah == 0 {
		goto n
	}
o:
	if N == j {
		goto p
	}
	P = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	w = 1
	m.StepsLeft = b - 1
	Fn672(m, w, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		x = 0
		p = x
		q = v
		r = u
		s = u
		t = x
		goto d
	}
b:
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	d = *(*int32)(unsafe.Add(a, _consts[60]))
	if d == 0 {
		i = k
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if f == d {
		i = k
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if T&1 != 0 {
		goto r
	}
	D = f
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(g == d)
	if g == d {
		h = E
		goto c
	}
	if g != 0 {
		D = g
		goto s
	}
	h = E
c:
	F = h
t:
	if F == 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	i = W
e:
	G = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if G != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8793108, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
u:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	H = aa
	goto h
r:
	z = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if z == 0 {
		goto v
	}
	A = z + 1
	l = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = A - 1
	B = 0
	C = base.B2i32(n != B)
	if n == B {
		h = C
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+288))
	V = *(*int32)(unsafe.Add(a, uint32(U+l)))
	if V != d {
		A = n
		l = l + 4
		goto w
	}
	h = C
	goto c
v:
	F = 0
	goto t
j:
	p = o
	q = 9
	r = e
	s = I
	t = 19
	goto d
l:
	ad = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8793108, c+16)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
n:
	O = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if O != 0 {
		j = O
		goto m
	}
	goto o
p:
	P = 3
	goto q
}
func Fn13259(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, aa, ab, v, D, E, ac, ad, ae, F, G, af, ag, ah int32
	var H, I, J, d, e, l, ai, K, n, w, o, aj, L, p, x, q int32
	var ak, y, r, z, s, al, N, O, f, g, j, am, t, A, an, P int32
	var Q, R, S, B, T, C, h, i, u, U, ao, V, W, k, ap, aq int32
	var ar, as, at, X, au, av, aw int32
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	m.StepsLeft = b - 1
	aa = Fn710(m, Z, 8515951, c+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = v - 16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(v-12)))
	if G == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G)+24)))
	if af != 2 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ag == 13 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(H) < 3 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = H + I
	d = I
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J-3) < uint32(d) {
		goto c
	}
	e = J - 2 - d
	l = 0
	if base.B2i32(d&3 == l)|base.B2i32(e == l) == l {
		goto j
	}
	f = d
	g = e
	j = base.B2i32(e != l)
e:
	if j == 0 {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(93 == am)|base.B2i32(uint32(g) < 4) == 0 {
		goto k
	}
	T = f
	C = g
l:
	if C == 0 {
		goto f
	}
	h = T
	i = C
d:
	u = h
	U = i
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 93 == ao {
		goto n
	}
	V = 1
	W = U - V
	if W != 0 {
		u = u + V
		U = W
		goto m
	}
f:
	k = 0
o:
	if k == 0 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ap == 62 {
		goto p
	}
q:
	d = k + 1
	goto i
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	ac = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8793108, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
c:
	as = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	X = Fn5457(m, F, as, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if X == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn13476(m, X, l1, D)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	Fn12437(m, 9, 8465448, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn12437(m, 5, 8563940, 1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ai == 93 {
		goto t
	}
	K = 1
	n = e - K
	w = 0
	o = d + K
	if base.B2i32(o&3 == w)|base.B2i32(n == w) != 0 {
		f = o
		g = n
		j = base.B2i32(n != w)
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aj == 93 {
		h = o
		i = n
		goto d
	}
	L = 2
	p = e - L
	x = 0
	q = d + L
	if base.B2i32(q&3 == x)|base.B2i32(p == x) != 0 {
		f = q
		g = p
		j = base.B2i32(p != x)
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ak == 93 {
		h = q
		i = p
		goto d
	}
	y = 3
	r = e - y
	z = 0
	s = d + y
	if base.B2i32(s&y == z)|base.B2i32(r == z) != 0 {
		f = s
		g = r
		j = base.B2i32(r != z)
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if al == 93 {
		h = s
		i = r
		goto d
	}
	N = 4
	O = e - N
	f = d + N
	g = O
	j = base.B2i32(O != 0)
	goto e
t:
	h = d
	i = e
	goto d
k:
	t = f
	A = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	P = an ^ 1566399837
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		h = t
		i = A
		goto d
	}
	R = 4
	S = t + R
	B = A - R
	if 3 < uint32(B) {
		t = S
		A = B
		goto u
	}
	T = S
	C = B
	goto l
n:
	k = u
	goto o
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if aq == 93 {
		goto s
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn12438(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13346(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, o, p, q, r, d, s, t, u, v, w, i, j, x, y int32
	var z, k, f, A, B, g, h, l, C, D, E, F, G, H, n, I int32
	var J, K int32
	_ = C
	e = m.G0
	c = e + -64
	m.G0 = c
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e + -4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e + -5
	m.StepsLeft = b - 1
	q = Fn710(m, p, 8765742, e+-32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(d-28)))
	if s != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	j = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	f = Fn5580(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	g = d - 40
	h = d - 16
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l != 0 {
		goto g
	}
c:
	m.StepsLeft = b - 1
	Fn5573(m, f, 8627000, 8614843, 8376)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5573(m, f, 8563213, 8614843, 8377)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = g
	n = 12
	I = *(*int32)(unsafe.Add(a, uint32(i-n)))
	*(*int32)(unsafe.Add(a, uint32(d-n))) = I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	*(*uint8)(unsafe.Add(a, uint32(d-24))) = uint8(J)
	m.StepsLeft = b - 1
	Fn6221(m, h, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8470089, e+-48)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8793108, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn12438(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	C = Fn6194(m, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5581(m, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13335(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto c
	goto c
}
func Fn13432(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, c, Q, R, S, k, q, r, T, U, V, s, t, d, u, v int32
	var e, f, w, x, i, W, y, z, X, A, Y, g, l, B, C, D int32
	var h, j, E, F, G, H, I, Z, aa, ab, ac, ad, n, ae, af, ag int32
	var o, J, K, p, L, N, ah, O, ai, aj, ak, al, am, an int32
	P = m.G0
	c = P - 48
	m.G0 = c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	R = Fn710(m, Q, 8600759, c+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = k - 16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if t != 0 {
		goto g
	}
	d = 8993003
h:
	u = 0
	if d == u {
		goto i
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if v == 0 {
		goto j
	}
	e = d
	f = v
	w = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = e + 1
	if 0 <= base.I32_extend8_s(f) {
		g = x
		goto d
	}
	i = -1
	W = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if -65 < W {
		h = i
		goto c
	}
	y = e + 2
	z = 224
	if f&z != z {
		g = y
		goto d
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if -65 < X {
		h = i
		goto c
	}
	A = 240
	if f&A == A {
		goto l
	}
	g = e + 3
d:
	l = w + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if B != 0 {
		e = g
		f = B
		w = l
		goto k
	}
	C = 0
	if C < l {
		goto m
	}
	D = C
n:
	h = D
c:
	j = h
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	F = 0
	if base.B2i32(F <= E)&base.B2i32(E <= j) == F {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	ac = Fn13424(m, q, ab, c+36)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if n <= 0 {
		goto q
	}
	m.StepsLeft = b - 1
	ae = Fn5077(m, d, 0, n)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	o = ag
	J = ae
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)+36))
	p = j - o
	if uint32(K) < uint32(p) {
		goto s
	}
	L = p
t:
	m.StepsLeft = b - 1
	N = Fn5077(m, d, o+L, p)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn5072(m, J, N)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5494(m, s, O)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, O)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8793108, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
g:
	d = t
	goto h
i:
	j = -1
	goto e
j:
	j = 0
	goto e
l:
	if f&248 != 240 {
		h = i
		goto c
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	if -65 < Y {
		h = i
		goto c
	}
	g = e + 4
	goto d
m:
	D = l
	goto n
o:
	G = *(*int32)(unsafe.Add(a, uint32(k-12)))
	if G != 0 {
		goto u
	}
v:
	I = 11210920
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	m.StepsLeft = b - 1
	Fn12438(m, 1, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H != 0 {
		I = H
		goto w
	}
	goto v
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	o = n
	J = 0
	goto r
s:
	L = K
	goto t
}
func Fn13439(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, I, J, K, n, p, q, L, N, O, P, Q, d, r, e int32
	var s, t, f, h, u, v, k, R, w, x, S, y, T, i, o, z int32
	var A, B, j, l, C, D, U, E, V, W, X, F, G, Y, Z, aa int32
	var g, ab, ac, ad, ae, af, ag, ah, ai int32
	_ = ag
	H = m.G0
	c = H - 32
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	J = Fn710(m, I, 8605104, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = n - 16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if P < 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if r != 0 {
		goto i
	}
	e = 8993003
j:
	s = 0
	if e == s {
		goto k
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t == 0 {
		goto l
	}
	f = e
	h = t
	u = s
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = f + 1
	if 0 <= base.I32_extend8_s(h) {
		i = v
		goto d
	}
	k = -1
	R = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if -65 < R {
		j = k
		goto c
	}
	w = f + 2
	x = 224
	if h&x != x {
		i = w
		goto d
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if -65 < S {
		j = k
		goto c
	}
	y = 240
	if h&y == y {
		goto n
	}
	i = f + 3
d:
	o = u + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if z != 0 {
		f = i
		h = z
		u = o
		goto m
	}
	A = 0
	if A < o {
		goto o
	}
	B = A
p:
	j = B
c:
	l = j
e:
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l < C {
		goto q
	}
	m.StepsLeft = b - 1
	W = Fn5076(m, e, C)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	G = Fn5077(m, e, F, l-F)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5494(m, d, 0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = W
	aa = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	g = Fn5440(m, aa, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = G
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if af != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	Fn13476(m, g, l1, p)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	L = *(*int32)(unsafe.Add(a, uint32(n)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	m.StepsLeft = b - 1
	Fn4505(m, 0, 8793108, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8896230, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
i:
	e = r
	goto j
k:
	l = -1
	goto e
l:
	l = 0
	goto e
n:
	if h&248 != 240 {
		j = k
		goto c
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	if -65 < T {
		j = k
		goto c
	}
	i = f + 4
	goto d
o:
	B = o
	goto p
q:
	D = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if D == 0 {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	if U != 2 {
		goto f
	}
	E = 1
	m.StepsLeft = b - 1
	Fn12438(m, E, E)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	ac = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12438(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	m.StepsLeft = b - 1
	ag = Fn5463(m, d, g)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3
	goto t
}
func Fn13459(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, u, c, v, w, x, d, y, z, A, B, k, C, D, f, E int32
	var l, g, F, h, G, H, I, i, J, K, L, n, o, N, O, P int32
	var p, q, Q, R, S, e, T, r, U, V, W, X, s, Y, t, Z int32
	var aa int32
	_, _, _, _ = H, K, O, R
	j = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 8
	m.StepsLeft = a - 1
	w = Fn710(m, v, 8943661, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn13544(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	A = Fn5058(m, 8858368)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+60)) = A
	k = 0
	m.StepsLeft = a - 1
	C = Fn5433(m, d, 8598368, k, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn12428(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	l = 0
f:
	m.StepsLeft = a - 1
	g = Fn12405(m, l)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5452(m, d, g, 8598368, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn5468(m, d, h)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5452(m, d, g, 8756102, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn5468(m, h, i)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if n != 0 {
		goto g
	}
	p = 1
h:
	m.StepsLeft = a - 1
	q = Fn5452(m, d, g, 8406003, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn5468(m, h, q)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = 0
	if base.B2i32(C == e)|base.B2i32(h == e)|(base.B2i32(i == e)|base.B2i32(q == e)) == e {
		goto i
	}
c:
	m.StepsLeft = a - 1
	Fn12438(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5438(m, d)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12431(m, f)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn12438(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	l = f + 8
	goto f
g:
	m.StepsLeft = a - 1
	o = Fn5452(m, d, g, 8675755, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn5468(m, i, o)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = base.B2i32(o == 0)
	goto h
j:
	X = *(*int32)(unsafe.Add(b, _consts[61]))
	m.StepsLeft = a - 1
	s = Fn13516(m, l1, X, d, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(s)+4))
	*(*int32)(unsafe.Add(b, uint32(t)+16)) = 11208940
	Z = 2
	*(*uint8)(unsafe.Add(b, uint32(t)+24)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(b, uint32(s)+4))
	*(*int32)(unsafe.Add(b, uint32(aa)+12)) = f
	goto b
i:
	T = *(*int32)(unsafe.Add(b, uint32(c)+12))
	r = 0
	if p&base.B2i32(T != r) == r {
		goto j
	}
	goto c
	goto c
}
func Fn13490(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, e, q, i, j, r, s, t, u, v, w, x, y, z, d int32
	var k, A, l, B, C, g, D, E, n, F, f, G, o, p, H, I int32
	var J, K, L, N, O, P, Q int32
	_ = O
	h = l0 - 16
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	O = Fn6194(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4395(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = q - 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	j = e + 16
	if i == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4665(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if u == 1 {
		goto i
	}
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if x == 1 {
		goto k
	}
l:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	if k&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if C != 1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if D&64 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	n = E - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4600(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	p = f + 16
	if o == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if I&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4665(m, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn5537(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto g
h:
	m.StepsLeft = b - 1
	Fn4404(m, j)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn13510(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn13510(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn18598(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
n:
	m.StepsLeft = b - 1
	Fn4404(m, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13631(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, c, z, A, f, j, k, l, B, C, n, D, o, p, q int32
	var E, F, r, G, d, s, t, H, u, I, J, v, K, g, w, h int32
	var L, N, O, P, x, y, Q, R int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+96))
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if A&1 != 0 {
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(z)+68))
	if r != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if d == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	h = d
i:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if N&2 == 0 {
		goto j
	}
	y = h
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32, int32))(m, c, y)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if f == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j&2 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		goto l
	}
	o = f
	p = j
m:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p & -3
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if q != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	goto d
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, c, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		D = *(*int32)(unsafe.Add(a, uint32(n)+4))
		o = n
		p = D
		goto m
	}
a:
	m.StepsLeft = b
	return
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, c, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto o
e:
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	m.StepsLeft = b
	return
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if t != 0 {
		goto p
	}
	g = d
	w = s
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w & -2
	h = g
	goto i
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(H)+100))
	I = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, u, t)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	K = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = v
	w = K
	goto q
j:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn13605(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	y = x
	goto k
}
func Fn13672(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, K, o, i, L, c, j, d, p, q, r, s, t, u, v, w int32
	var x, k, e, y, z, A, B, C, D, E, F, l int32
	var h, n, G, H, I, J, f int64
	g = 0
	if l0 == g {
		l = g
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if K == 0 {
		l = g
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if o == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = -1
	j = g
	h = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(L+j<<1))))
	if d <= c {
		f = h
		goto c
	}
	p = i + d<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if (d-c)&1 == 0 {
		goto e
	}
	s = c + 1
	t = i + s<<3
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	w = u
	x = v
	k = s
	n = (base.I64_extend_i32_s(u)-base.I64_extend_i32_s(r))*(base.I64_extend_i32_s(v)+base.I64_extend_i32_s(q)) + h
f:
	if c == d-1 {
		f = n
		goto c
	}
	e = i + 12 + k<<3
	y = w
	z = x
	A = d - k
	G = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 4
	H = int64(*(*int32)(unsafe.Add(a, uint32(e-B))))
	C = *(*int32)(unsafe.Add(a, uint32(e+B)))
	D = *(*int32)(unsafe.Add(a, uint32(e+8)))
	I = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	J = (H+base.I64_extend_i32_s(C))*(base.I64_extend_i32_s(D)-I) + ((base.I64_extend_i32_s(z)+H)*(I-base.I64_extend_i32_s(y)) + G)
	E = A - 2
	if E != 0 {
		e = e + 16
		y = D
		z = C
		A = E
		G = J
		goto g
	}
	f = J
c:
	F = j + 1
	if F != o {
		c = d
		j = F
		h = f
		goto d
	}
	if 0 < f {
		goto h
	}
	if f == 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return l
b:
	l = 2
	goto a
e:
	w = r
	x = q
	k = c
	n = h
	goto f
h:
	m.StepsLeft = b
	return 1
}
func Fn13786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, e, y, g, l, z, n, A, i, B, o, h, C, D, p int32
	var j, E, F, G, q, r, H, s, f, I, t, k, J, K, u, L int32
	var v, N, O, w, d int32
	x = m.G0
	c = x - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	y = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if l1 != 0 {
		goto c
	}
	l = 32
d:
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(z)
	if l1 != 0 {
		goto e
	}
	n = 1213612370
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	i = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, n, e, c+8)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if i != 0 {
		d = i
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = c + 12
	m.StepsLeft = b - 1
	C = Fn13676(m, e, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		d = p
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn13678(m, e, 2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j != 0 {
		d = j
		goto a
	}
	if C != 1 {
		d = 8
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn13680(m, e, h)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		d = q
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn13680(m, e, h)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s != 0 {
		d = s
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn13602(m, y, 40, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if l1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = f
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != 0 {
		d = t
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn13819(m, l0, F+o, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if k != 0 {
		d = k
		goto a
	}
	if r != 0 {
		goto i
	}
j:
	if l1 != 0 {
		goto k
	}
	v = 33
l:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(g+v))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	if l1 != 0 {
		goto m
	}
	w = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = O | w
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	l = 44
	goto d
e:
	n = 1448493394
	goto f
b:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = f
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	u = Fn13818(m, l0, r+o, f+28, f, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if u != 0 {
		d = u
		goto a
	}
	goto j
k:
	v = 45
	goto l
m:
	w = 16
	goto n
}
func Fn13892(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, c, f, B, g, p, i, d, q, h, r, C, D, j, s, E int32
	var k, t, F, u, v, G, H, I, J, l, n, w, x, o, y, z int32
	var K, A, L, N, O int32
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if c == e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	if f == 0 {
		goto c
	}
	if f == 1 {
		n = e
		goto a
	}
	g = e
	p = e
	i = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l1 + g
	q = 12
	h = c + g
	r = *(*int32)(unsafe.Add(a, uint32(h+92)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d+q))) = C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h+88))))
	j = 2
	s = 4
	E = *(*int32)(unsafe.Add(a, uint32(r+D<<(uint(j)%32)-s)))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = E
	k = 8
	t = c + i
	F = *(*int32)(unsafe.Add(a, uint32(t+k)))
	*(*int32)(unsafe.Add(a, uint32(d+k))) = F
	u = 24
	v = *(*int32)(unsafe.Add(a, uint32(h+104)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(d+u))) = G
	H = *(*int32)(unsafe.Add(a, uint32(t+q)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h+100))))
	J = *(*int32)(unsafe.Add(a, uint32(v+I<<(uint(j)%32)-s)))
	*(*int32)(unsafe.Add(a, uint32(d+28))) = J
	l = p + j
	if f&-2 != l {
		g = g + u
		p = l
		i = i + k
		goto d
	}
	if f&1 != 0 {
		n = l
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 6
c:
	m.StepsLeft = b
	return 0
a:
	w = n * 12
	x = 8
	o = w + (l1 + x)
	y = c + 88 + w
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = K
	A = 2
	L = *(*int32)(unsafe.Add(a, uint32(c+x+n<<(uint(A)%32))))
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	O = *(*int32)(unsafe.Add(a, uint32(z+N<<(uint(A)%32)-4)))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = O
	m.StepsLeft = b
	return 0
}
func Fn14067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, u, v, w, x, y, z, d, k, h, e, l, A, n, f, B int32
	var o, C, D, i, g, p, E, q, r, c, F, G, s, t, H, I int32
	_ = y
	j = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[62])))
	if uint32(l1) < uint32(j) {
		goto d
	}
	h = j
e:
	if uint32(h) < uint32(l1) {
		goto f
	}
	if l3 != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
d:
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	m.StepsLeft = a - 1
	w = Fn13677(m, u, v)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	y = Fn2126(m, l0+12)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		d = 0
		*(*int32)(unsafe.Add(b, uint32(l0)+28)) = d
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = l0 + 72
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d
		k = l0 + 8264
		*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[63]))) = k
		*(*int32)(unsafe.Add(b, uint32(l0)+24)) = l0 + 4168
		*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[64]))) = k
		*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[62]))) = d
		h = d
		goto e
	}
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return 0
b:
	i = l2
	g = l3
	p = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[63])))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[64])))
	r = E - q
	if uint32(r) < uint32(g) {
		goto i
	}
	c = g
j:
	if c != 0 {
		goto k
	}
l:
	F = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[64]))) = F + c
	G = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[62]))) = G + c
	s = c + p
	t = g - c
	if t != 0 {
		goto m
	}
c:
	m.StepsLeft = a
	return s
f:
	e = l1 - h
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[64])))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[63])))
	n = A - l
	if uint32(n) < uint32(e) {
		goto o
	}
	f = e
p:
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[64]))) = l + f
	B = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[62]))) = f + B
	o = e - f
	if o == 0 {
		goto q
	}
	m.StepsLeft = a - 1
	C = Fn14070(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = o
		goto n
	}
	m.StepsLeft = a
	return 0
q:
	if l3 != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
o:
	f = n
	goto p
i:
	c = r
	goto j
k:
	base.MemoryCopy(m, i, q, c)
	goto l
m:
	m.StepsLeft = a - 1
	H = Fn14070(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		i = c + i
		g = t
		p = s
		goto h
	}
	goto c
	goto c
}
func Fn14079(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, p, q, r, s, g, t, e, h, i, d, j, u, v, k int32
	var w, x, y, l, z, A, n, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, o, P, Q, R int32
	f = 0
	if l0 == f {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	m.StepsLeft = b - 1
	Fn13604(m, c, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	m.StepsLeft = b - 1
	Fn13604(m, c, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if g != 0 {
		goto d
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	m.StepsLeft = b - 1
	Fn13604(m, c, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	Fn13604(m, c, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn13604(m, c, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	Fn13604(m, c, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	m.StepsLeft = b - 1
	Fn13604(m, c, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn13604(m, c, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	o = l0 + 132
	P = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if o != P {
		goto b
	}
	m.StepsLeft = b - 1
	Fn13624(m, o)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = R
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if 0 < t {
		goto f
	}
	n = g
g:
	m.StepsLeft = b - 1
	Fn13604(m, c, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = 0
	goto e
f:
	e = 8
	h = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if i == 0 {
		goto c
	}
	d = e + i
	j = d - 8
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn13604(m, c, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	if w == k {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn13604(m, c, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
c:
	l = h + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if l < z {
		e = e + 12
		h = l
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	n = A
	goto g
}
func Fn14124(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	e := m.M
	var i, f, b, c, k, p, q, h, r, j, s, l, n, d, a, o int32
	i = *(*int32)(unsafe.Add(e, uint32(l0)))
	if uint32(i) < uint32(l1) {
		goto b
	}
	o = i
c:
	*(*int32)(unsafe.Add(e, uint32(l0))) = o
	m.StepsLeft = g
	return 3
b:
	f = i
	b = 0
d:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	c = f + 1
	k = int32(*(*uint8)(unsafe.Add(e, uint32(f))))
	switch k - 40 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if k != 92 {
		d = b
		a = c
		goto a
	}
	if l1 == c {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
	switch p - 40 {
	case 0, 1, 52, 58, 62, 70, 74, 76:
		goto h
	default:
	}
	if uint32(l1) <= uint32(c) {
		d = b
		a = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
	if q&248 != 48 {
		d = b
		a = c
		goto a
	}
	h = f + 2
	if uint32(l1) <= uint32(h) {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(e, uint32(h))))
	if r&248 != 48 {
		d = b
		a = h
		goto a
	}
	j = f + 3
	if uint32(l1) <= uint32(j) {
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(e, uint32(f)+3)))
	if s&248 == 48 {
		goto k
	}
	l = j
l:
	d = b
	a = l
a:
	if uint32(a) < uint32(l1) {
		f = a
		b = d
		goto d
	}
	o = a
	goto c
h:
	d = b
	a = f + 2
	goto a
f:
	n = b - 1
	if n != 0 {
		d = n
		a = c
		goto a
	}
	*(*int32)(unsafe.Add(e, uint32(l0))) = c
	m.StepsLeft = g
	return 0
e:
	d = b + 1
	a = c
	goto a
g:
	*(*int32)(unsafe.Add(e, uint32(l0))) = c
	m.StepsLeft = g
	return 3
i:
	d = b
	a = h
	goto a
j:
	d = b
	a = j
	goto a
k:
	l = f + 4
	goto l
}
func Fn14168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var d, c, l, n, o, b, e, p, i, q, j, r, s, t, f, u int32
	var v, k, g int32
	var w, x, y, z, h, A, B, C, D int64
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+760))
	base.MemoryFill(m, l0, d, int32(780))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+65)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if l3 == d {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l3)+156))
		b = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 56
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 20
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
		w = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
		p = *(*int32)(unsafe.Add(a, uint32(b)+52))
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
		x = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
		y = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
		z = *(*int64)(unsafe.Add(a, uint32(b)+44))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
		*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 0
		i = 0
		if base.B2i32(l2 == i)|base.B2i32(l4 == i) != 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l2)+40))
			j = *(*int32)(unsafe.Add(a, uint32(q)))
			if j == 0 {
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(j)))
				*(*int32)(unsafe.Add(a, uint32(l0)+72)) = r
				s = *(*int32)(unsafe.Add(a, uint32(l3)+156))
				t = *(*int32)(unsafe.Add(a, uint32(s)+36))
				*(*int32)(unsafe.Add(a, uint32(l0)+68)) = t
			}
		}
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
	A = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = A
	B = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = B
	C = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = C
	D = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c
	f = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+732)) = f
	u = *(*int32)(unsafe.Add(a, uint32(c)+1352))
	*(*int32)(unsafe.Add(a, uint32(l0)+748)) = u
	v = *(*int32)(unsafe.Add(a, uint32(c)+1412))
	if v == 1 {
		g = d
	} else {
		if uint32(f) < 1240 {
			g = 107
		} else {
			if uint32(f) < 33900 {
				k = 1131
			} else {
				k = 32768
			}
			g = k
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = l7
	*(*int32)(unsafe.Add(a, uint32(l0)+772)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+760)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+740)) = g
	return
}
func Fn14284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, v, w, x, i, T, f, j, k, d, l, y, g, z, A, B int32
	var C, n, o, D, E, c, U, F, G, V, W, p, H, X, Y, Z int32
	var e, q, r, I, J, K, h, L, N, O, P, Q, s, aa, R, ab int32
	var ac, ad, t, ae, S int32
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = 16711935
	i = base.I32_rotr(w&x, int32(8)) | base.I32_rotr(w, int32(24))&x
	if i == u {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = T + l2
	j = i
	k = u
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = int32(uint32(j+k) >> 1)
	l = v + d*12
	y = *(*int32)(unsafe.Add(a, uint32(l)+20))
	g = 16711935
	z = 8
	A = 24
	B = base.I32_rotr(y&g, z) | base.I32_rotr(y, A)&g
	C = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(base.I32_rotr(C&g, z)|base.I32_rotr(C, A)&g) <= uint32(f) {
		goto f
	}
	n = k
	o = d
g:
	if uint32(n) < uint32(o) {
		j = o
		k = n
		goto e
	}
	c = 0
h:
	if l2 != 0 {
		goto i
	}
	S = c
j:
	m.StepsLeft = b
	return S
d:
	m.StepsLeft = b
	return 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(l)+24))
	E = 16711935
	c = base.I32_rotr(D&E, int32(8)) | base.I32_rotr(D, int32(24))&E
	goto h
f:
	if uint32(f) <= uint32(B) {
		goto k
	}
	n = d + 1
	o = j
	goto g
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(f) <= uint32(B) {
		G = d
		goto a
	}
	F = d + 1
	if F != i {
		G = F
		goto a
	}
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(V)
	if c != 0 {
		goto l
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(p) < uint32(H) {
		goto n
	}
o:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ab)
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if ac == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = ad
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	S = t
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	t = c
	goto b
l:
	W = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if uint32(c) < uint32(W) {
		goto r
	}
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = X + p*12
	q = p
	r = Y + 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+16)))
	J = 16711935
	K = base.I32_rotr(I&J, int32(8)) | base.I32_rotr(I, int32(24))&J
	if uint32(K) < uint32(r) {
		goto t
	}
	h = K
u:
	L = *(*int32)(unsafe.Add(a, uint32(e+20)))
	N = 16711935
	if uint32(base.I32_rotr(L&N, int32(8))|base.I32_rotr(L, int32(24))&N) < uint32(h) {
		goto c
	}
	O = 24
	P = *(*int32)(unsafe.Add(a, uint32(e+O)))
	Q = 16711935
	s = base.I32_rotr(P&Q, int32(8)) | base.I32_rotr(P, O)&Q
	if s == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if !(uint32(aa) <= uint32(s)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
		goto p
	}
c:
	R = q + 1
	if H != R {
		e = e + 12
		q = R
		r = h
		goto s
	}
	goto o
t:
	h = r
	goto u
q:
	t = 0
	goto b
}
func Fn14294(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, e, x, l, d, i, y, z, n, A, B, f, o, p, c, q int32
	var g, r, C, D, j, E, s, F, G, H, t, k, h, u, I, J int32
	var K, v int32
	w = m.G0
	e = w - 16
	m.G0 = e
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	i = d + 1
	if uint32(i) <= uint32(l) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	n = Fn13660(m, l1, 4, l, i, z, e+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	f = n
e:
	if d == 0 {
		goto a
	}
	o = x + 10
	p = 0
	if d != 1 {
		goto f
	}
	h = o
	u = p
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(f+u<<2))) = I | (J<<8 | K<<16)
a:
	*(*int32)(unsafe.Add(a, uint32(f+d<<2))) = 0
	v = f
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return v
d:
	v = 0
	goto h
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = y
	goto e
c:
	m.StepsLeft = b
	return 0
f:
	c = o
	q = p
	g = f
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+r))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	j = 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = 16
	*(*int32)(unsafe.Add(a, uint32(g))) = C | (D<<(uint(j)%32) | E<<(uint(s)%32))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	*(*int32)(unsafe.Add(a, uint32(g+4))) = F | (G<<(uint(j)%32) | H<<(uint(s)%32))
	t = c + 22
	k = q + r
	if d&-2 != k {
		c = t
		q = k
		g = g + j
		goto i
	}
	if d&1 == 0 {
		goto a
	}
	h = t
	u = k
	goto g
}
func Fn14326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, l, e, n, f, A, g, o, B, p, C, q, h, D, E int32
	var r, F, G, s, i, j, H, I, t, J, u, v, K, w, k, x int32
	var y, d int32
	z = m.G0
	c = z - 16
	m.G0 = c
	if l2 != 0 {
		goto c
	}
	l = 260
d:
	e = l0 + l
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	if l2 != 0 {
		goto e
	}
	n = 264
f:
	f = l0 + n
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(A)
	if l2 != 0 {
		goto g
	}
	g = 1212695873
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if B != 0 {
		goto i
	}
	if l2 != 0 {
		goto j
	}
	q = 1751672161
k:
	m.StepsLeft = b - 1
	h = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, q, l1, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h&255 != 142 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	m.StepsLeft = b - 1
	r = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, l1, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r != 0 {
		d = r
		goto b
	}
m:
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(G)
n:
	if l2 != 0 {
		goto o
	}
	s = 216
p:
	i = l0 + s
	m.StepsLeft = b - 1
	j = Fn13697(m, l1, 11337120, i)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j != 0 {
		d = j
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if I != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	v = Fn13676(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 0 {
		d = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	k = v
r:
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = 0
	x = 65535
	if uint32(x) <= uint32(k) {
		goto s
	}
	y = k
t:
	*(*uint16)(unsafe.Add(a, uint32(i)+34)) = uint16(y)
	d = 0
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
c:
	l = 352
	goto d
e:
	n = 356
	goto f
g:
	g = 1447576897
	goto h
l:
	if h != 0 {
		d = h
		goto b
	}
	goto n
i:
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, l1, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if p == 0 {
		goto m
	}
	d = p
	goto b
a:
	m.StepsLeft = b
	return 0
j:
	q = 1986553185
	goto k
o:
	s = 308
	goto p
q:
	m.StepsLeft = b - 1
	t = Fn13680(m, l1, c+12)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		k = t
		goto r
	}
	d = u
	goto b
s:
	y = x
	goto t
}
func Fn14443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, h, d, p, q, r, j, c, o, P, Q int32
	var R, S, T, U, s, t, u, e, f, g, v, w, x, y, z, A int64
	var B, C, D, E, F, G, H, V, W, X, Y, Z, aa, I, J, k int64
	var l, n, K, L, N, O int64
	i = m.G0
	b = i + -64
	m.G0 = b
	if l2 == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = 281474976710656
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = 65536
		h = i + -16
	} else {
		h = l2
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if l3 != 0 {
		q = l3
		r = l3 + 4
	} else {
		p = 0
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
		q = i + -20
		r = i + -24
	}
	R = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(d)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	j = i + -56
	c = i + -40
	o = 0
	if base.B2i32(j == o)|base.B2i32(c == o) == o {
		s = int64(*(*int32)(unsafe.Add(a, uint32(j)+12)))
		t = int64(*(*int32)(unsafe.Add(a, uint32(c)+12)))
		u = s * t
		e = 63
		f = 32768
		g = 16
		v = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
		w = int64(*(*int32)(unsafe.Add(a, uint32(c)+4)))
		x = v * w
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = base.I32_wrap_i64(int64(uint64(u+u>>(uint(e)%64)+f)>>(uint(g)%64))) + base.I32_wrap_i64(int64(uint64(x+x>>(uint(e)%64)+f)>>(uint(g)%64)))
		y = int64(*(*int32)(unsafe.Add(a, uint32(c)+8)))
		z = s * y
		A = int64(*(*int32)(unsafe.Add(a, uint32(c))))
		B = v * A
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_wrap_i64(int64(uint64(z+z>>(uint(e)%64)+f)>>(uint(g)%64))) + base.I32_wrap_i64(int64(uint64(B+B>>(uint(e)%64)+f)>>(uint(g)%64)))
		C = int64(*(*int32)(unsafe.Add(a, uint32(j)+4)))
		D = t * C
		E = int64(*(*int32)(unsafe.Add(a, uint32(j))))
		F = w * E
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = base.I32_wrap_i64(int64(uint64(D+D>>(uint(e)%64)+f)>>(uint(g)%64))) + base.I32_wrap_i64(int64(uint64(F+F>>(uint(e)%64)+f)>>(uint(g)%64)))
		G = C * y
		H = A * E
		*(*int32)(unsafe.Add(a, uint32(c))) = base.I32_wrap_i64(int64(uint64(G+G>>(uint(e)%64)+f)>>(uint(g)%64))) + base.I32_wrap_i64(int64(uint64(H+H>>(uint(e)%64)+f)>>(uint(g)%64)))
	} else {
	}
	V = int64(*(*int32)(unsafe.Add(a, uint32(h)+4)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	W = int64(*(*int32)(unsafe.Add(a, uint32(h))))
	X = int64(*(*int32)(unsafe.Add(a, uint32(h)+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	Y = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = aa
	I = int64(*(*int32)(unsafe.Add(a, uint32(d)+64)))
	J = X * I
	k = 63
	l = 32768
	n = 16
	K = int64(*(*int32)(unsafe.Add(a, uint32(d)+60)))
	L = Y * K
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = base.I32_wrap_i64(int64(uint64(J+J>>(uint(k)%64)+l)>>(uint(n)%64))) + (Q + base.I32_wrap_i64(int64(uint64(L+L>>(uint(k)%64)+l)>>(uint(n)%64))))
	N = V * I
	O = K * W
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = base.I32_wrap_i64(int64(uint64(N+N>>(uint(k)%64)+l)>>(uint(n)%64))) + (P + base.I32_wrap_i64(int64(uint64(O+O>>(uint(k)%64)+l)>>(uint(n)%64))))
	m.G0 = b - -64
	return 0
}
func Fn14476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, f, g, q, h, r, c, i, s, j, t, k, u, l, v, n int32
	var d, e int32
	var o, p float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < l4 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l5 < b {
		goto e
	}
	if l5 < c {
		goto f
	}
	if l4 <= c {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(l-v), base.F64_convert_i32_s(c-b)), base.F64_convert_i32_s(c-l4)))
g:
	d = n
	e = l4
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
a:
	return 1
c:
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < l4 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = base.F64_div(base.F64_convert_i32_s(q-g), base.F64_convert_i32_s(f-b))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g - base.I32_trunc_sat_f64_s(base.F64_mul(o, base.F64_convert_i32_s(b-l4)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l4
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h <= l5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = r + base.I32_trunc_sat_f64_s(base.F64_mul(o, base.F64_convert_i32_s(l5-h)))
	e = l5
	goto b
e:
	if l5 < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = base.F64_div(base.F64_convert_i32_s(s-i), base.F64_convert_i32_s(c-b))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + base.I32_trunc_sat_f64_s(base.F64_mul(p, base.F64_convert_i32_s(l5-b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l5
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l4 <= j {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = t - base.I32_trunc_sat_f64_s(base.F64_mul(p, base.F64_convert_i32_s(j-l4)))
	goto g
f:
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = k + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(k-u), base.F64_convert_i32_s(c-b)), base.F64_convert_i32_s(l5-c)))
	e = l5
	goto b
}
func Fn14492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, f, g, c, b, i, x, j, y, z, A, k, l, B, C, D int32
	var h, n, o, p, q, r, s, t, u, E, v, w, e int32
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(l5)))
	if f <= d {
		e = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l6)))
	if g <= 0 {
		e = d
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < b {
		goto b
	}
c:
	i = base.B2i32(b+f <= 0)
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if x <= b {
		e = d
		goto a
	}
	if 0 < c {
		goto e
	}
f:
	j = base.B2i32(c+g <= 0)
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j|(base.B2i32(y <= c)|i) != 0 {
		e = d
		goto a
	}
	if b < 0 {
		goto h
	}
	l = b
i:
	if c < 0 {
		goto j
	}
	h = l
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	if n < o+h {
		goto l
	}
	q = o
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l6)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r < s+t {
		goto n
	}
	v = s
	w = q
o:
	if w <= 0 {
		e = d
		goto a
	}
	e = base.B2i32(0 < v)
a:
	return e
b:
	if uint32(b^2147483647) < uint32(f) {
		i = 0
		goto d
	}
	goto c
e:
	if uint32(c^2147483647) < uint32(g) {
		j = 0
		goto g
	}
	goto f
h:
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = z - b
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = A + b
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	l = k
	goto i
j:
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = B - c
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = C + c
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = D
	goto k
l:
	p = n - h
	*(*int32)(unsafe.Add(a, uint32(l5))) = p
	q = p
	goto m
n:
	u = r - t
	*(*int32)(unsafe.Add(a, uint32(l6))) = u
	E = *(*int32)(unsafe.Add(a, uint32(l5)))
	v = u
	w = E
	goto o
}
func Fn14595(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, g, z, h, A, k, d, e, f, l, B, C, D, E, i int32
	var F, n, o, G, p, H, I, J, q, r, K, s, L, N, j, O int32
	var t, u, P, v, Q, R, w, x, S, T, U int32
	y = m.G0
	c = y - 96
	m.G0 = c
	m.StepsLeft = b - 1
	g = Fn14574(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn14552(m, l0, 8708306)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = b - 1
	Fn14552(m, l0, 8621125)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
e:
	h = 0
	if l2 == h {
		d = h
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if A == 0 {
		d = h
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn18585(m, l2)
	a = m.M
	b = m.StepsLeft
	if uint32(2147483646-g) < uint32(k) {
		goto f
	}
	d = k
b:
	if l0 != 0 {
		goto g
	}
h:
	m.G0 = c + 96
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 1951942004
	e = g + 1
	f = e + d
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(f)
	l = 8
	B = int32(uint32(f) >> (uint(l) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+90)) = uint8(B)
	C = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+89)) = uint8(C)
	D = int32(uint32(f) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c)+88)) = uint8(D)
	m.StepsLeft = b - 1
	Fn14564(m, l0, c+88, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 1950701684
	i = 0
	m.StepsLeft = b - 1
	F = Fn2123(m, i, i, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = F
	n = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	o = 768
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if G&32 != 0 {
		goto i
	}
	p = base.B2i32(n&2048 == 0)
j:
	if p == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	I = Fn2123(m, H, c+92, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = I
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 66
	if e != 0 {
		goto l
	}
m:
	j = 0
	if base.B2i32(l2 == j)|base.B2i32(d == j) == j {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	w = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	x = 16711935
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = base.I32_rotr(w&x, int32(8)) | base.I32_rotr(w, int32(24))&x
	m.StepsLeft = b - 1
	Fn14564(m, l0, c+88, 4)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto h
i:
	p = base.B2i32(n&o != o)
	goto j
l:
	m.StepsLeft = b - 1
	Fn14564(m, l0, c, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	r = 768
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if K&32 != 0 {
		goto p
	}
	s = base.B2i32(q&2048 == 0)
q:
	if s == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	N = Fn2123(m, L, c, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = N
c:
	goto m
p:
	s = base.B2i32(q&r != r)
	goto q
n:
	m.StepsLeft = b - 1
	Fn14564(m, l0, l2, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	u = 768
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if P&32 != 0 {
		goto r
	}
	v = base.B2i32(t&2048 == 0)
s:
	if v == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	R = Fn2123(m, Q, l2, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = R
d:
	goto o
r:
	v = base.B2i32(t&u != u)
	goto s
}
func Fn14632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, i, j, d, B, e, c, C, k, l, D, n, E, F, f int32
	var o, p, q, r, G, H, s, I, J, K, t, u, L, N, O, P int32
	var v, g, h, w, Q, R, x, S, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if z != A {
		*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8739783
		m.StepsLeft = b
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = l3
	if l5 != 0 {
		goto e
	}
	i = 2
f:
	j = l0 + 232
	d = 1024
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if B != 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(d) < uint32(e) {
		goto h
	}
	c = e
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e - c
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = l1
	f = c
	o = base.B2i32(c == 0)
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if p == 0 {
		goto m
	}
	r = p
n:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	s = 0
	if base.B2i32(H == s)|o == s {
		goto o
	}
p:
	if G != 0 {
		goto q
	}
	t = i
r:
	m.StepsLeft = b - 1
	u = Fn2128(m, j, t)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if u != 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	if O != 0 {
		d = f
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if P != 0 {
		d = f
		goto a
	}
	v = 0
	g = v
	h = v
c:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = w
	Q = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = Q + h
	R = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if R == w {
		goto t
	}
u:
	m.StepsLeft = b
	return
e:
	i = 4
	goto f
g:
	f = d
	o = 0
	goto l
h:
	c = d
	goto i
j:
	m.StepsLeft = b - 1
	Fn14600(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	l = 768
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if D&32 != 0 {
		goto v
	}
	n = base.B2i32(k&2048 == 0)
w:
	if n == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	F = Fn2123(m, E, l1, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = F
d:
	goto k
b:
	m.StepsLeft = b
	return
v:
	n = base.B2i32(k&l != l)
	goto w
m:
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = q
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	r = q
	goto n
o:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	J = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if !(J < 0) {
		K = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+448)) = uint8(K)
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8909553
	g = -3
	h = r
	goto c
q:
	t = 0
	goto r
s:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	g = u
	h = N
	goto c
t:
	x = g + 7
	if uint32(x) <= 9 {
		goto x
	}
	y = 8700236
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = y
	goto u
x:
	S = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[69])))
	y = S
	goto y
}
func Fn14636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, f, s, g, h, t, i, u, v, d, w, x, j, k, y int32
	var z, A, B, C, D, l, n, o, E, F, G, H, I, J, p, K int32
	var e, L, q int32
	r = m.G0
	b = r - 16
	m.G0 = b
	if l0 != 0 {
		goto b
	}
c:
	d = 0
	m.StepsLeft = c - 1
	w = Fn14607(m, l0, d, d)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	q = d
e:
	m.G0 = b + 16
	m.StepsLeft = c
	return q
b:
	f = b + 7
	m.StepsLeft = c - 1
	Fn14600(m, l0, f, 9)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	h = 768
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if t&32 != 0 {
		goto f
	}
	i = base.B2i32(g&2048 == 0)
g:
	if i == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = c - 1
	v = Fn2123(m, u, f, 9)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = v
h:
	goto c
a:
	m.StepsLeft = c
	return 0
f:
	i = base.B2i32(g&h != h)
	goto g
d:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	k = j & 255
	if j < 0 {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	l = B | (C<<16 | k<<24 | D<<8)
j:
	n = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	o = n & 255
	if n < 0 {
		goto k
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	p = H | (I<<16 | o<<24 | J<<8)
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto m
	}
n:
	q = 3
	goto e
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	l = 0 - (y*2147418112-(z|(A<<8|k<<24)))&2147483647
	goto j
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	p = 0 - (E*2147418112-(F|(G<<8|o<<24)))&2147483647
	goto l
m:
	*(*uint8)(unsafe.Add(a, uint32(l1)+148)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = l
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L | 256
	goto n
}
func Fn14757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, e, r, s, j, t, k, u, v, w, x, y, z, A, B int32
	var C, D, l, E, f, n, o, p, h, i, g, F, G, H, I, J int32
	var K, L, N, c int32
	d = 0
	q = m.G0
	e = q - 16
	m.G0 = e
	if l2 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	z = Fn14536(m, l1+12, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn14537(m, l1+4112, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		c = d
		goto a
	}
f:
	D = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[70])))
	if D != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[71])))
	if 0 <= l {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[71]))) = -1
i:
	f = -1024
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto k
	}
	g = l1 + f
	m.StepsLeft = a - 1
	F = Fn14536(m, g+1040, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn14536(m, g+2064, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		c = d
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn14536(m, g+3088, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		c = d
		goto a
	}
	if l2 != 0 {
		goto l
	}
d:
	f = f + 4
	goto j
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a - 1
	r = Fn14536(m, e+12, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+12))
	t = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[70])))
	if j != t {
		c = d
		goto a
	}
	if j == 0 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	x = Fn14539(m, l1+4112, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto f
	}
	c = d
	goto a
b:
	m.StepsLeft = a
	return 0
m:
	k = l1 + 12
	m.StepsLeft = a - 1
	u = Fn14537(m, k, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == 0 {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(k)))
	if 256 < w {
		c = d
		goto a
	}
	goto n
c:
	c = 1
	goto a
g:
	E = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if l < E {
		goto i
	}
	goto h
k:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	o = 0
	if o < n {
		goto o
	}
	p = o
p:
	h = p
	i = l1 + 3088
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = 0
	h = h - 1
	i = i + 4
	goto q
o:
	p = n
	goto p
l:
	m.StepsLeft = a - 1
	L = Fn14536(m, g+7224, l0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		c = d
		goto a
	}
	goto d
	goto d
}
func Fn15102(m *base.Module, l0 int32, l1 int32) {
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
	Fn15098(m, l1, 11412288, y-x)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15098(m, l1, c+6, 10)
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
func Fn15197(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, g, h, l, n, o, p, q, r, s, t, u, i, e, f int32
	var v, w, x, y, z, A, B, C, D, E, j, F, G, H, I, J int32
	var K, L, N, O, P, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch d & 255 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	g = d & -256
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = g
	if 18433 <= uint32(d&65280) {
		goto f
	}
	i = g
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = i + 1024
	e = -1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>18)&63)+uint32(_consts[72]))))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, v, w)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		c = e
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>12)&63)+uint32(_consts[72]))))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, A, B)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		c = e
		goto b
	}
	j = f | l0&255
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&63)+uint32(_consts[72]))))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, F, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I < 0 {
		c = e
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j&63)+uint32(_consts[72]))))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, K, L)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		c = e
		goto b
	}
c:
	c = 0
b:
	m.StepsLeft = b
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d + 1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = k | l0<<8&65280
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d | 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0 << 16 & 16711680
	goto c
f:
	h = -1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 13, l)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 0 {
		c = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, 10, q)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		c = h
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	i = u & -65281
	goto g
a:
	m.StepsLeft = b
	return 0
}
func Fn15199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, o, c, p, q, r, e, s, f, t int32
	var u, v, w, x, y, z, A, B, C, D, E, d int32
	g = 0
	h = l0 - 9
	if int32(1)<<(uint(h)%32)&8388627 != 0 {
		goto e
	}
	i = g
f:
	if base.B2i32(l0 == 61)|i != 0 {
		d = g
		goto a
	}
	j = l0 - 65
	if uint32(j) < 26 {
		c = j
		goto b
	}
	if uint32(l0-97) <= 25 {
		goto g
	}
	if uint32(l0-48) <= 9 {
		goto h
	}
	switch l0 - 43 {
	case 0:
		c = 62
		goto b
	default:
	case 4:
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, -1, k)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	m.StepsLeft = b
	return n >> 31
a:
	m.StepsLeft = b
	return d
e:
	i = base.B2i32(uint32(h) <= 23)
	goto f
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch p {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	e = -1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = s | c
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, int32(uint32(f)>>16)&255, t)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if v < 0 {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, int32(uint32(f)>>8)&255, x)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z < 0 {
		d = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, f&255, B)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D < 0 {
		d = e
		goto a
	}
d:
	d = 0
	goto a
g:
	c = l0 - 71
	goto b
h:
	c = l0 + 4
	goto b
i:
	c = 63
	goto b
c:
	m.StepsLeft = b
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = r | c<<6
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = q | c<<12
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c << 18
	goto d
}
func Fn15206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, e, l, n, v, w, d, x, y, f, o, z, h, p, A, B int32
	var C, D, E, F, G, H, g, i, q, r, s, t, j, k, I, J int32
	var K, L, N, O, P, Q, R, c int32
	u = m.G0
	e = u - 256
	m.G0 = e
	l = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if uint32(l0) <= 127 {
		goto e
	}
	d = -1
	m.StepsLeft = a - 1
	x = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 38, l)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		c = d
		goto b
	}
	f = 11416000
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = *(*int32)(unsafe.Add(b, uint32(f)))
	if o == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(b, uint32(f+4)))
	if l0 != z {
		f = f + 8
		goto f
	}
	h = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	if p == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	B = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, p, A)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 <= C {
		h = h + 1
		goto h
	}
	c = d
b:
	m.G0 = e + 256
	m.StepsLeft = a
	return c
d:
	c = 0
	goto b
e:
	m.StepsLeft = a - 1
	v = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
	c = -1
	goto b
a:
	m.StepsLeft = a
	return 0
c:
	O = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	P = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, 59, O)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		c = d
		goto b
	}
	goto d
g:
	E = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	F = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, 35, E)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+252)) = 0
	g = l0
	i = e + 256
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 10
	r = base.I32_div_u_s(g, q)
	s = int32(*(*int8)(unsafe.Add(b, uint32(g-r*q)+uint32(_consts[73]))))
	*(*int32)(unsafe.Add(b, uint32(i-8))) = s
	t = i - 4
	if 9 < uint32(g) {
		g = r
		i = t
		goto i
	}
	j = t
	k = s
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, k, I)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 0 {
		c = d
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(j)))
	j = j + 4
	k = N
	goto j
}
func Fn15271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var n, o, D, p, f, b, c, g, d, h, E, q, r, F, G, s int32
	var t, u, v, w, i, x, y, z, A, B, j, C, k, l int32
	n = l2 + l3<<2
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = o + D
	f = p - 1
	b = o
	c = l2
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if base.B2i32(uint32(n) <= uint32(c))|base.B2i32(uint32(f) <= uint32(b)) == 0 {
		goto d
	}
	if base.B2i32(b != f)|base.B2i32(uint32(n) <= uint32(c)) == 0 {
		goto e
	}
	B = c
	j = b
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f - j + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.StepsLeft = e
	return (B - l2) >> 2
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	b = k
	c = c + 4
	goto c
b:
	k = g
	l = C
	goto a
d:
	g = b + 1
	d = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = d & 255
	if 0 <= d {
		C = h
		goto b
	}
	if uint32((d+95)&255) <= 62 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	q = b + 2
	r = 1
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(r)%32))+uint32(_consts[74]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(h<<(uint(r)%32))+uint32(_consts[75]))))
	s = F + G
	if uint32(s) <= 7807 {
		goto h
	}
	if d&-33 == -128 {
		goto i
	}
	v = q
j:
	if 4294967279 < uint32(d) {
		goto k
	}
	w = v
l:
	k = w
	l = -1
	goto a
g:
	C = h + 65216
	goto b
h:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[76]))))
	if t != 0 {
		goto m
	}
	u = -1
n:
	k = q
	l = u
	goto a
m:
	u = t
	goto n
i:
	v = g
	goto j
k:
	w = g
	goto l
e:
	i = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	x = 255
	y = i & x
	if 63 <= uint32((i+95)&x) {
		goto o
	}
	z = y + 65216
p:
	if i < 0 {
		goto q
	}
	A = y
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	B = c + 4
	j = p
	goto f
o:
	z = -1
	goto p
q:
	A = z
	goto r
}
func Fn15310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var o, p, B, q, e, b, c, r, g, h, i, f, s, t, j, u int32
	var v, w, x, y, z, k, A, l, n int32
	o = l2 + l3<<2
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = p + B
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
	z = c
	k = b
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e - k + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.StepsLeft = d
	return (z - l2) >> 2
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	b = l
	c = c + 4
	goto c
b:
	l = r
	n = A
	goto a
d:
	r = b + 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = base.I32_extend8_s(g)
	if 0 <= h {
		A = g
		goto b
	}
	if 88 < uint32((h+95)&255) {
		goto g
	}
	i = b + 2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	s = 255
	if base.B2i32(uint32((f+-64)&s) < 63)|base.B2i32(uint32((f+95)&s) <= 93) == 0 {
		goto h
	}
	if uint32(f) < 127 {
		goto i
	}
	t = -98
j:
	j = int32(*(*uint16)(unsafe.Add(a, uint32((g*157+f+t)<<1)+uint32(_consts[77]))))
	if j != 0 {
		goto k
	}
	u = r
l:
	if h == -56 {
		goto m
	}
	v = i
n:
	if j != 0 {
		goto o
	}
	w = -1
p:
	l = v
	n = w
	goto a
g:
	A = -1
	goto b
h:
	l = i
	n = -1
	goto a
i:
	t = -64
	goto j
k:
	u = i
	goto l
m:
	v = u
	goto n
o:
	w = j
	goto p
e:
	x = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if x < 0 {
		goto q
	}
	y = x & 255
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = c + 4
	k = q
	goto f
q:
	y = -1
	goto r
}
func Fn15424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, e, f, h, k, d, l, u, g, i, v int32
	var n, w, x, y, z, A, B, C, D, o, j, E, F int32
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	m.StepsLeft = b - 1
	s = Fn15192(m, l2, c+12, c+8, l1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	e = l0
	f = l1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = F
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	h = f - 1
	k = e + 4
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d&-8 == 40 {
		goto f
	}
	if 160 <= uint32(d) {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(d)
	j = o + 1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	e = k
	f = h
	goto c
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(u)
	j = l + 1
	goto d
g:
	g = 0
	i = 12099344
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 96 {
		goto i
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if v != d {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = g - 96
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(w)
	j = n + 1
	goto d
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = y
	m.StepsLeft = b - 1
	Fn15439(m, d, 10064, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	m.StepsLeft = b - 1
	C = Fn15192(m, l2, c+12, c+8, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = k
		f = h
		goto c
	}
	goto b
j:
	g = g + 1
	i = i + 2
	goto h
}
func Fn15430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, j, k, f, e, l, s, n, g, o, h, t, u, v, i, d int32
	var c, w, p, q, x, y, z, A, B, C int32
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch r - 2 {
	case 0, 3:
		f = l1
		e = 11415656
		goto d
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(5 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&44 == 0) != 0 {
		goto e
	}
	k = 11415656
f:
	f = k
	e = l0
d:
	if f == e {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 1 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+28))
	i = v
a:
	d = i
b:
	if d == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	c = Fn4994(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 270582939649
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	if l2 != 0 {
		goto l
	}
	q = 10088
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	m.StepsLeft = b
	return c
e:
	k = l1
	goto f
g:
	if base.B2i32(e == 11415704)|base.B2i32(e == 11415656) != 0 {
		i = 12100016
		goto a
	}
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = s
	goto b
j:
	g = -24
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = 0
	if g == o {
		d = o
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == t {
		goto o
	}
p:
	g = g + 4
	goto n
o:
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u == l {
		i = h
		goto a
	}
	goto p
k:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return 0
l:
	q = l2
	goto m
}
func Fn15489(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, w, c, x, j, y, g, z, A, k, l, B, h, n, C, o int32
	var D, E, e, F, d, G, H, I, p, i, J, K, L, N, q, O int32
	var r, P, s, t, u, v, Q int32
	var R int64
	f = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto d
	}
	g = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn690(m, g, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		h = l
		goto c
	}
	s = 9
	t = g
	u = 4
	v = k
f:
	m.StepsLeft = b - 1
	Fn673(m, s, v, 0, u, t)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	j = 2
	m.StepsLeft = b - 1
	Fn672(m, j, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		s = 1
		t = f
		u = f
		v = f
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	n = l0 - -64
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	o = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 10 {
		goto g
	}
	d = n
h:
	m.StepsLeft = b - 1
	Fn4683(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	p = d
i:
	m.StepsLeft = b - 1
	i = Fn5024(m, h+16, C)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	R = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	N = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3
	m.StepsLeft = b - 1
	q = Fn15442(m, c+8, p, i)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = q
	if q != 0 {
		goto j
	}
	r = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	if i == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4966(m, i)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	h = A
	goto c
l:
	m.StepsLeft = b - 1
	H = Fn785(m, e, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto b
	}
	p = e + 8
	goto i
g:
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if F != 0 {
		goto l
	}
	d = e + 8
	goto h
j:
	r = 3
	goto k
}
func Fn15527(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, C, d, n, D, f, E, F, o, p, G, g, h, H, I, q int32
	var J, K, i, r, s, t, L, j, k, l, u, v, w, x, N, O int32
	var e, y, P, z, Q, R, A, S, T, B int32
	c = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto g
	}
	f = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto h
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn690(m, f, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto d
	}
	j = f
	k = o
	l = 4
e:
	u = j
	v = l
	w = k
	x = 9
i:
	m.StepsLeft = b - 1
	Fn673(m, x, w, 0, v, u)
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
b:
	m.StepsLeft = b - 1
	y = Fn15492(m, e, 3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 8 <= uint32(z) {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	A = Fn15528(m, z, g+16, R, y)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	T = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if T&64 != 0 {
		goto k
	}
	B = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto c
m:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	e = O
	goto b
g:
	m.StepsLeft = b - 1
	Fn672(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		u = c
		v = c
		w = c
		x = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
d:
	h = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto n
	}
	q = 2
	m.StepsLeft = b - 1
	J = Fn697(m, h, d+12, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto f
	}
	j = h
	k = q
	l = 0
	goto e
h:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	g = F
	goto d
f:
	if n == 2 {
		e = c
		goto b
	}
	i = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r == 6 {
		goto m
	}
	if r == 1 {
		e = c
		goto b
	}
	s = 3
	m.StepsLeft = b - 1
	t = Fn690(m, i, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto b
	}
	j = i
	k = s
	l = 5
	goto e
n:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	goto f
j:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8467089, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
k:
	B = 6
	goto l
}
func Fn15536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, G, c, r, s, t, h, e, n, H, u, I, d, i, j, k int32
	var f, v, o, w, J, K, L, N, x, O, y, P, z, A, l, Q int32
	var R, p, B, C, D, E, F, S, T, U, V, q, W int32
	g = 0
	G = m.G0
	c = G - 544
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+540)) = l0 + 16
	r = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = g
	s = l4
	t = r
	h = g
	e = g
	n = g
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t != 0 {
		goto i
	}
	if h|e == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	U = Fn15508(m, l0, e, n-(h+e), l5)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	q = U
d:
	m.G0 = c + 544
	m.StepsLeft = a
	return q
k:
	W = *(*int32)(unsafe.Add(b, uint32(c)+12))
	s = d
	t = W
	h = i
	e = k
	n = u + n
	goto h
i:
	H = *(*int32)(unsafe.Add(b, uint32(l5)+32))
	m.StepsLeft = a - 1
	u = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c+540, c+12, c+16, 128, c+8)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	d = s
	i = h
	j = 0
	k = e
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == u {
		goto k
	}
	f = *(*int32)(unsafe.Add(b, uint32(c+16+j<<2)))
	if l1 == 0 {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if K&4 != 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	P = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	z = y + (P|f)<<2
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = *(*int32)(unsafe.Add(b, uint32(z)))
	if A == -1 {
		goto a
	}
	l = A + y
	Q = *(*int32)(unsafe.Add(b, uint32(l)+16))
	if f == Q {
		goto p
	}
q:
	z = l + 12
	goto o
c:
	m.StepsLeft = a
	return 0
e:
	d = D
	i = E
	j = j + 1
	k = F
	goto l
f:
	if d&2 != 0 {
		goto r
	}
	C = i
s:
	D = d & -2
	E = C
	F = k
	goto e
g:
	B = 1
	D = d
	E = i + int32(uint32(d)>>(uint(B)%32))
	F = k + d&B
	goto e
m:
	v = l3 + 1
	o = l2
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = v - 1
	if w == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(b, uint32(o)))
	if f != J {
		v = w
		o = o + 4
		goto t
	}
	goto g
u:
	if p == 0 {
		goto f
	}
	goto g
b:
	goto u
a:
	p = 0
	goto b
n:
	L = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if uint32(L) <= uint32(f) {
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	x = N + f<<4
	O = int32(*(*uint8)(unsafe.Add(b, uint32(x)+8)))
	if O != 0 {
		p = x
		goto b
	}
	goto a
p:
	R = *(*int32)(unsafe.Add(b, uint32(l)+20))
	if R == 0 {
		p = l
		goto b
	}
	goto q
r:
	C = 0
	goto s
j:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if S&64 != 0 {
		q = l0
		goto d
	}
	T = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = T + 1
	q = l0
	goto d
}
func Fn15560(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var k, r, d, l, n, o, f, e, p, g, j, s, t, u, q, h int32
	var i, v, w, x, a int32
	if l1 == 12087632 {
		goto c
	}
	v = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	m.StepsLeft = b - 1
	w = Fn15539(m, l0+16, v, l1)
	c = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	a = w
a:
	m.StepsLeft = b
	return a
c:
	k = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if k&512 != 0 {
		a = 1
		goto a
	}
	r = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	d = l0 + 16
	l = r
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto f
	}
	if k&64 != 0 {
		a = 1
		goto a
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = k | 512
	m.StepsLeft = b
	return 1
f:
	n = l - 1
	o = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	f = base.I32_extend8_s(o)
	if 0 <= f {
		h = d
		i = n
		goto b
	}
	e = 0
	if uint32((f+11)&255) < 203 {
		a = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(c, uint32(o&63)+uint32(_consts[84]))))
	if uint32(n) < uint32(p) {
		a = e
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if g&192 != 128 {
		a = e
		goto a
	}
	j = n - p
	switch p - 2 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if o&62 == 0 {
		a = e
		goto a
	}
	h = d + 1
	i = j
b:
	d = h + 1
	l = i
	goto e
h:
	t = int32(*(*int8)(unsafe.Add(c, uint32(d)+2)))
	if -65 < t {
		a = e
		goto a
	}
	u = int32(*(*int8)(unsafe.Add(c, uint32(d)+3)))
	if base.B2i32(g&48 == 0)&base.B2i32(f == -16)|base.B2i32(-65 < u) != 0 {
		a = e
		goto a
	}
	q = d + 3
	if f != -12 {
		h = q
		i = j
		goto b
	}
	if 143 < uint32(g) {
		a = e
		goto a
	}
	h = q
	i = j
	goto b
g:
	s = int32(*(*int8)(unsafe.Add(c, uint32(d)+2)))
	if base.B2i32(g&32 == 0)&base.B2i32(f == -32)|base.B2i32(-65 < s) != 0 {
		a = e
		goto a
	}
	if base.B2i32(f != -19)|base.B2i32(uint32(g) <= 159) != 0 {
		h = d + 2
		i = j
		goto b
	}
	a = e
	goto a
d:
	m.StepsLeft = b
	return 0
}
func Fn15569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, u, I, v, J, d, K, L, N, w, x, y, O, z, e, f int32
	var A, af, ag, P, Q, R, k, l, ah, ai, aj, S, T, B, U, C int32
	var g, h, D, ak, al, V, W, X, n, o, am, an, ao, Y, Z, E int32
	var aa, F, i, j, G, ap, aq, ab, ac, ad, p, q, ar, as, at, r int32
	var H, au, s, t, ae, av int32
	var aw int64
	c = l1 + 16
	if c != 0 {
		goto i
	}
	H = 0
j:
	if H == 0 {
		s = -1
		goto k
	}
	au = *(*int32)(unsafe.Add(b, uint32(H)))
	s = au
k:
	if s == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(b, _consts[85])) = 2
	*(*int32)(unsafe.Add(b, _consts[86])) = 12192704
	*(*int32)(unsafe.Add(b, _consts[87])) = s
	t = -120
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = t + 12
	if ae == 0 {
		goto n
	}
	av = *(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[88])))
	if av != s {
		t = ae
		goto m
	}
	aw = *(*int64)(unsafe.Add(b, uint32(t)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(b, _consts[86])) = aw
n:
	m.StepsLeft = a
	return 0
i:
	u = -52
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = u + 4
	if I == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[90])))
	Z = *(*int32)(unsafe.Add(b, uint32(Y)+4))
	E = 0
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if aa == E {
		p = c
		q = E
		goto a
	}
	F = Z + 1
	i = c
	j = aa
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if G == 0 {
		goto r
	}
	if j == G {
		goto e
	}
	m.StepsLeft = a - 1
	ap = Fn18479(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aq = Fn18479(m, G)
	b = m.M
	a = m.StepsLeft
	if ap == aq {
		goto e
	}
	p = i
	q = j
a:
	m.StepsLeft = a - 1
	ar = Fn18479(m, q)
	b = m.M
	a = m.StepsLeft
	as = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	at = Fn18479(m, as)
	b = m.M
	a = m.StepsLeft
	if ar-at != 0 {
		u = I
		goto o
	}
	r = Y
b:
	H = r
	goto j
p:
	v = -52
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = v + 4
	if J == 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[90])))
	T = *(*int32)(unsafe.Add(b, uint32(S)+8))
	B = 0
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if U == B {
		n = c
		o = B
		goto c
	}
	C = T + 1
	g = c
	h = U
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D == 0 {
		goto v
	}
	if h == D {
		goto f
	}
	m.StepsLeft = a - 1
	ak = Fn18479(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	al = Fn18479(m, D)
	b = m.M
	a = m.StepsLeft
	if ak == al {
		goto f
	}
	n = g
	o = h
c:
	m.StepsLeft = a - 1
	am = Fn18479(m, o)
	b = m.M
	a = m.StepsLeft
	an = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	ao = Fn18479(m, an)
	b = m.M
	a = m.StepsLeft
	if am-ao != 0 {
		v = J
		goto s
	}
	r = S
	goto b
t:
	d = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 12 {
		r = 0
		goto b
	}
	K = d + 1
	L = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[91])))
	N = *(*int32)(unsafe.Add(b, uint32(L)+12))
	if N == 0 {
		d = K
		goto g
	}
	w = N
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	if x == 0 {
		d = K
		goto g
	}
	y = 0
	O = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if O == y {
		k = c
		l = y
		goto d
	}
	z = x + 1
	e = c
	f = O
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if A == 0 {
		goto y
	}
	if f == A {
		goto h
	}
	m.StepsLeft = a - 1
	af = Fn18479(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ag = Fn18479(m, A)
	b = m.M
	a = m.StepsLeft
	if af == ag {
		goto h
	}
	k = e
	l = f
d:
	m.StepsLeft = a - 1
	ah = Fn18479(m, l)
	b = m.M
	a = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	aj = Fn18479(m, ai)
	b = m.M
	a = m.StepsLeft
	if ah-aj != 0 {
		w = w + 4
		goto w
	}
	r = L
	goto b
z:
	k = Q
	l = y
	goto d
y:
	k = e
	l = f
	goto d
h:
	P = 1
	Q = e + P
	R = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if R != 0 {
		z = z + P
		e = Q
		f = R
		goto x
	}
	goto z
A:
	n = W
	o = B
	goto c
v:
	n = g
	o = h
	goto c
f:
	V = 1
	W = g + V
	X = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if X != 0 {
		C = C + V
		g = W
		h = X
		goto u
	}
	goto A
B:
	p = ac
	q = E
	goto a
r:
	p = i
	q = j
	goto a
e:
	ab = 1
	ac = i + ab
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ad != 0 {
		F = F + ab
		i = ac
		j = ad
		goto q
	}
	goto B
l:
	*(*int32)(unsafe.Add(b, _consts[87])) = 0
	m.StepsLeft = a
	return -1
}
func Fn15626(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	i = d - 32
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = q & 16842751
	m.StepsLeft = b - 1
	r = Fn4586(m, h, c)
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
	u = *(*int32)(unsafe.Add(a, uint32(d-52)))
	f = *(*int32)(unsafe.Add(a, uint32(d-56)))
	j = *(*int32)(unsafe.Add(a, uint32(d-48)))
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
	x = Fn4586(m, w, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn4420(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn4629(m, z, 1)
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
	E = Fn4586(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d-4)))
	G = *(*int32)(unsafe.Add(a, _consts[92]))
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
	K = Fn4586(m, J, c)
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
	Fn671(m)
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
func Fn15727(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn115(m, s, t, e, 8584846, 11, i, e, e, e)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[10]))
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
	G = Fn720(m, l1, F, 5, b, 0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4682(m, b)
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
	Fn4966(m, L)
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
	Fn671(m)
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
	Fn4505(m, h, 8739926, h)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = c - 1
	Fn4682(m, i)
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
func Fn15801(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, k, e, r, h, s, f, t, u, l, c, v, d, w, n, x int32
	var y, z, i, A, B, g, C, o, D, E, F, G, j, p, H, I int32
	var J, K, L int32
	_ = K
	q = m.G0
	k = 16
	e = q - k
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = l1 + k
	s = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	f = Fn3193(m, h, 8, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	if f != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l) < 2 {
		goto c
	}
	c = l - 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h+c))))
	if v != 47 {
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn5014(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	n = d + 16
	if c != 0 {
		goto i
	}
j:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(x)
	i = d
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	if A != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if B == 0 {
		goto e
	}
	g = l0 - -64
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn15803(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r&4096 == 0 {
		goto b
	}
	o = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if D != 46 {
		j = o
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if E == 0 {
		goto l
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if F != 46 {
		j = o
		goto f
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	j = base.B2i32(G == 0)
f:
	p = j
m:
	if p != 0 {
		goto k
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	u = *(*int32)(unsafe.Add(a, uint32(f)+84))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = u | 128
	goto h
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if y&64 != 0 {
		i = l1
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	i = l1
	goto d
i:
	base.MemoryCopy(m, n, h, c)
	goto j
e:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	J = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	K = Fn528(m, J, 0, 8940249, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
l:
	p = 1
	goto m
}
func Fn15856(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, x, c, y, k, l, n, z, o, p, q, r, A int32
	var e, d, B, s, C, D, E, F, f, t, G, H, I, u, J, K int32
	var L, N, v, w, O, P, Q int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		e = g
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch y - 2 {
	case 0:
		goto h
	case 1:
		e = 1
		goto b
	default:
	}
	k = 1
	l = l0 + 48
	m.StepsLeft = b - 1
	n = Fn694(m, l, k)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 2 {
		goto i
	}
	o = l
	p = 9
	q = k
	r = 2
j:
	m.StepsLeft = b - 1
	Fn673(m, p, q, 0, r, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	d = c - 4104
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if B != 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
i:
	e = base.B2i32(n != 0)
	goto b
h:
	e = 0
	goto b
g:
	i = 1
	j = 0
	m.StepsLeft = b - 1
	Fn672(m, j, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		o = j
		p = i
		q = 0
		r = g
		goto j
	}
a:
	m.StepsLeft = b
	return
l:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c-8))))
	switch G - 3 {
	case 0:
		goto m
	case 1:
		goto d
	default:
	}
	m.StepsLeft = b - 1
	H = Fn15819(m, c-4168)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto c
	}
	u = c - 4152
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn3034(m, J, 18, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L == 2 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = N & 61440
	if v != 40960 {
		goto n
	}
	if e != 0 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c-4143))))
	if O&64 != 0 {
		goto e
	}
	goto d
k:
	s = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if C != 46 {
		f = s
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if D == 0 {
		goto o
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if E != 46 {
		f = s
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	f = base.B2i32(F == 0)
f:
	t = f
p:
	if t == 0 {
		goto l
	}
	goto d
o:
	t = 1
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
n:
	if v == 16384 {
		goto q
	}
	w = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	m.StepsLeft = b
	return
q:
	w = 3
	goto r
e:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn3034(m, P, 13, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15943(m *base.Module, l0 int32, l1 int32) {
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
	au = Fn710(m, at, 8605104, d+16)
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
	ax = *(*int32)(unsafe.Add(b, _consts[94]))
	m.StepsLeft = a - 1
	ay = Fn528(m, ax, 0, 8684332, d)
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
func Fn15972(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, c, K, f, L, p, q, r, s, N, t, O, P, u, j int32
	var Q, d, e, v, R, k, w, x, S, y, T, z, A, g, h, B int32
	var l, C, D, U, E, i, F, V, n, W, X, Y, o, Z, aa, ab int32
	var G, ac, ad, H, ae, af, ag, ah, ai, aj int32
	var ak, al int64
	_ = ah
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn5014(m, (I-int32(uint32(J^-1)>>30)&1)<<4+112)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(64))
	f = c - -64
	m.StepsLeft = b - 1
	Fn4391(m, f, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == p {
		goto c
	}
	r = f + 32
	s = q << 4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if N&2 == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if t == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[95]))
	P = *(*int32)(unsafe.Add(a, uint32(O+t)))
	u = P
h:
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q != 1 {
		goto i
	}
	g = j
	h = r
	B = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(h))) = al
	l = 16
	C = B - l
	if C != 0 {
		g = g + l
		h = h + l
		B = C
		goto j
	}
c:
	D = 0
	m.StepsLeft = b - 1
	Fn4539(m, c, D, 10466, D)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[96]))
	i = l0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto b
	}
	if i != E {
		goto l
	}
	if l0 == E {
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn4536(m, l0+44, 8616133, 7)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto m
	}
	n = 0
n:
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = *(*int32)(unsafe.Add(a, _consts[96]))
	if W == X {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = n
p:
	af = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = af | 3
q:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ag | 4
b:
	if l1 != 0 {
		goto r
	}
e:
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
d:
	u = l0 + 32
	goto h
i:
	d = j
	e = r
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 4
	R = *(*int32)(unsafe.Add(a, uint32(d+v)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(d+w)))
	*(*int32)(unsafe.Add(a, uint32(e+w))) = x
	*(*int32)(unsafe.Add(a, uint32(e+v))) = R
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if x&65280 != 0 {
		goto t
	}
u:
	y = 12
	T = *(*int32)(unsafe.Add(a, uint32(d+y)))
	*(*int32)(unsafe.Add(a, uint32(e+y))) = T
	z = 16
	A = d + z
	if A != j+s {
		d = A
		e = e + z
		goto s
	}
	goto c
t:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
	goto u
l:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i = aj
	goto k
m:
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	n = V
	goto n
o:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if Y != 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if o == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if Z == 0 {
		goto v
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ab | 1
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if G == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ac == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ad | 2
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if H == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ae != 0 {
		goto q
	}
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aa == 0 {
		goto f
	}
	goto w
r:
	m.StepsLeft = b - 1
	ah = Fn15930(m, c, l1+-64)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15991(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn710(m, v, 8389734, c)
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
	j = i - 24
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if y == 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 <= e {
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	Fn683(m, D, 1, 8684349, 0)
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
	Fn15976(m, z, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(i-12)))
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
	Fn4682(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	Fn683(m, N, 1, 8449670, 0)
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
	Fn4682(m, c+16)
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
func Fn16005(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn710(m, y, 8389627, c)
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
	B = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	Fn683(m, B, 1, 8684349, 0)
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
	d = Fn4989(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l-12)))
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
	f = l - 24
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if g <= o {
		goto e
	}
	goto d
f:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn15976(m, n, D)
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
func Fn16276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, b, p, q, r, s, f, t, d, g, h, i, j, u, v, w int32
	var x, y, z, k, A, B, l, C, D, n, e int32
	o = m.G0
	b = o - 4192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = l3
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p != 47 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	Fn16277(m, b+4172, l1)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+k))) = uint8(A)
	if 2 <= k {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 48965
	*(*int32)(unsafe.Add(a, uint32(b))) = 8677538
	l = 14
	m.StepsLeft = c - 1
	Fn16233(m, l, 8777808, b)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = l
b:
	m.G0 = b + 4192
	m.StepsLeft = c
	return e
c:
	q = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = c - 1
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, b - -64, 4096)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn16277(m, b+4172, b - -64)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		goto d
	}
a:
	m.StepsLeft = c
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 48959
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8677538
	f = 14
	m.StepsLeft = c - 1
	Fn16233(m, f, 8777808, b+48)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[19]))
	g = *(*int32)(unsafe.Add(a, _consts[29]))
	if g == 0 {
		goto h
	}
	i = g
i:
	if uint32(d) <= 76 {
		goto j
	}
	j = 0
k:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[30]))))
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.StepsLeft = c - 1
	w = Fn18481(m, u+12303128, v)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b+32))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8707730
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48959
	m.StepsLeft = c - 1
	Fn16233(m, 14, 8515028, b+16)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = f
	goto b
h:
	h = 30490640
	*(*int32)(unsafe.Add(a, _consts[29])) = h
	i = h
	goto i
j:
	j = d
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	if D != 0 {
		goto m
	}
	n = 0
n:
	e = n
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	if B == 0 {
		goto l
	}
	goto f
m:
	n = 512
	goto n
}
func Fn16345(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, o, p, c, g, q, r, h, i, s, t, u, v, w, d int32
	var x, j, k, l, y, z, A, n, B, C, D, E, F, G, H, I int32
	var J, K, L, N int32
	_, _ = B, K
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	switch e {
	case 0:
		goto b
	case 1:
		goto e
	default:
	case 6:
		goto f
	}
	f = *(*int32)(unsafe.Add(a, _consts[104]))
	if f != 0 {
		goto g
	}
	c = e
h:
	if int32(1)<<(uint(c)%32)&67 != 0 {
		goto i
	}
	g = 0
j:
	if g != 0 {
		goto d
	}
	if c != 2 {
		goto k
	}
l:
	h = 0
	m.StepsLeft = b - 1
	i = Fn16335(m, l0, h, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 2 {
		d = i
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if t != 0 {
		d = i
		goto c
	}
	u = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 4
	k = 10723
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = k
d:
	l = *(*int32)(unsafe.Add(a, _consts[105]))
	if l == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16507(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn16507(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if E != 4 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	J = 1024
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(J)
	m.StepsLeft = b - 1
	K = Fn16342(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = H
	goto b
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if A != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = b - 1
	B = Fn16335(m, l0, n, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16507(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	m.T0[f].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
		c = p
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	g = base.B2i32(uint32(c) <= 6)
	goto j
c:
	switch d&255 - 10 {
	case 0, 3:
		goto n
	default:
		goto d
	}
o:
	m.StepsLeft = b - 1
	v = Fn16342(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
	goto c
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		goto o
	}
	goto l
n:
	x = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	if d != 0 {
		goto p
	}
	j = 10724
q:
	k = j
	goto m
p:
	j = 10723
	goto q
}
func Fn16393(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, o, f, p, q, G, r, s, d, H, t, u, v, w, I, J int32
	var g, h, i, x, K, L, y, z, A, B, e, C, N, O, j, k int32
	var l, D, P, Q, E, F, n int32
	c = 0
	if l1 == c {
		d = c
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 0 {
		d = c
		goto b
	}
	f = l1 + 1
	p = o
	q = c
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p&255)+uint32(_consts[106]))))
	r = G + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if s != 0 {
		f = f + 1
		p = s
		q = r
		goto e
	}
	d = r
b:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+34)))
	t = d & 255
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d&15)+64)))
	w = u + v*12
	I = int32(*(*uint8)(unsafe.Add(a, uint32(w)+7)))
	if t != I {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	g = l1
	h = J
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i == x {
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[106]))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[106]))))
	if K != L {
		goto c
	}
h:
	y = 1
	g = g + y
	h = h + y
	goto f
a:
	m.StepsLeft = b
	return n
c:
	z = 1
	A = base.I32_extend16_s(H)
	if A <= z {
		goto i
	}
	B = A
j:
	e = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = u + e*12
	N = int32(*(*uint8)(unsafe.Add(a, uint32(C)+7)))
	if N != t {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	j = l1
	k = O
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if l == D {
		goto m
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[106]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[106]))))
	if P != Q {
		goto d
	}
n:
	E = 1
	j = j + E
	k = k + E
	goto l
g:
	if i != 0 {
		goto h
	}
	n = v
	goto a
i:
	B = z
	goto j
o:
	n = -1
	goto a
d:
	F = e + 1
	if F != B {
		e = F
		goto k
	}
	goto o
m:
	if l != 0 {
		goto n
	}
	n = e
	goto a
}
func Fn16519(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, h, f int64
	var i, d, j, q, r, s, t, u, v, w, x, y, z, k, l, c int32
	var n, e, o, A, B, C, D, E, F, G, H, I, J, g int32
	_, _, _, _ = u, w, E, G
	p = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if l1 < p {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
c:
	if l1 == 0 {
		goto e
	}
	h = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	l = l0 + 12
	f = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	if c != 0 {
		goto g
	}
h:
	if c == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	g = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto l
	}
m:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = k
	g = k
	goto b
l:
	d = i
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, _consts[107]))
	if q != 0 {
		goto o
	}
p:
	y = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto n
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		u = 13710252
		v = *(*int32)(unsafe.Add(a, _consts[110]))
		*(*int32)(unsafe.Add(a, _consts[110])) = v - s
		w = 13710288
		x = *(*int32)(unsafe.Add(a, _consts[111]))
		*(*int32)(unsafe.Add(a, _consts[111])) = x - 1
		goto p
	}
a:
	m.StepsLeft = b
	return 0
g:
	if f < l1 {
		l = c
		f = f + h
		goto f
	}
	goto h
i:
	g = 0
	goto b
j:
	e = n
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, _consts[107]))
	if A != 0 {
		goto r
	}
s:
	I = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto q
	}
	goto k
r:
	B = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 13710252
	F = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = F - C
	G = 13710288
	H = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = H - 1
	goto s
}
func Fn16524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, A, b, c, w, d, B, C, D, x, y, z int32
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	f = e & 255
	if 0 <= e {
		b = f
		c = 4
	} else {
		g = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
		h = f<<7&16256 | g&127
		if 0 <= g {
			b = h
			c = 5
		} else {
			i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
			j = i&127 | h<<7
			if 0 <= i {
				b = j
				c = 6
			} else {
				k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
				l = 7
				n = k&127 | j<<(uint(l)%32)
				if 0 <= k {
					b = n
					c = l
				} else {
					o = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
					p = o&127 | n<<7
					if 0 <= o {
						b = p
						c = 8
					} else {
						q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+9)))
						r = q&127 | p<<7
						if 0 <= q {
							b = r
							c = 9
						} else {
							s = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
							t = s&127 | r<<7
							if 0 <= s {
								b = t
								c = 10
							} else {
								u = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
								v = u&127 | t<<7
								if 0 <= u {
									b = v
									c = 11
								} else {
									A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
									b = A&127 | v<<7
									c = 12
								}
							}
						}
					}
				}
			}
		}
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(b) <= uint32(w) {
		z = c + b + 1
	} else {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
		B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		C = *(*int32)(unsafe.Add(a, uint32(B)+40))
		D = base.I32_rem_u_s(b-d, C-4)
		x = d + D
		if uint32(w) < uint32(x) {
			y = d
		} else {
			y = x
		}
		z = c + y + 5
	}
	return z & 65535
}
func Fn16575(m *base.Module, l0 int32, l1 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, n, o, p, q, f, r, g, s, t, k, u, v, h, l int32
	var w, e, x, y, d, i, z, A int32
	var B int64
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	if j == 0 {
		goto e
	}
	v = j - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(v)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h + 16
	if h == 0 {
		goto a
	}
	d = h
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
a:
	m.StepsLeft = c
	return
b:
	x = 62
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + 24
	d = e + 8
	goto f
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = w + 1
	e = l
	goto b
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+316)))
	if uint32(n) <= 1015 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if f != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if g != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = t + 1
d:
	m.StepsLeft = c - 1
	k = Fn16409(m, b, 1016)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto l
	}
	if k == 0 {
		goto a
	}
	e = k
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if o == 0 {
		goto m
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	if q == 0 {
		goto d
	}
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = p + 1
	goto d
j:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = r
	l = f
	goto c
k:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = s
	l = g
	goto c
l:
	m.StepsLeft = c
	return
g:
	B = *(*int64)(unsafe.Add(a, uint32(i)))
	if l1 <= B {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	goto h
n:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	A = z & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+26)) = uint16(A)
	goto o
}
func Fn16620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, u, d, v, w, f, x, g, h, i, y, z int32
	var j, k, e, l, A, B, n, C, D, E, F, G, H, I, o, p int32
	var J, K, L int32
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = *(*int32)(unsafe.Add(a, uint32(s)+40))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = u + l1<<1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	f = v<<8 | w
	if uint32(t) < uint32(f+l2) {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	i = Fn16656(m, l0, f, l2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if i != 0 {
		goto d
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	j = z - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(j)
	k = j & 65535
	if k == 0 {
		goto e
	}
	o = (k - l1) << 1
	if o != 0 {
		goto f
	}
g:
	p = g + h
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*uint8)(unsafe.Add(a, uint32(p)+4)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L + 2
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8867315
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 81462
	*(*int32)(unsafe.Add(a, uint32(c))) = 8557890
	m.StepsLeft = b - 1
	Fn16233(m, 11, 8777808, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 11
		goto a
	}
c:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	goto a
e:
	e = g + h
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(e)+1)) = l
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	B = *(*int32)(unsafe.Add(a, uint32(A)+40))
	n = 8
	C = int32(uint32(B) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	E = *(*int32)(unsafe.Add(a, uint32(D)+40))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	G = *(*int32)(unsafe.Add(a, uint32(F)+40))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G - (H + I) - n
	goto a
f:
	base.MemoryCopy(m, d, d+2, o)
	goto g
}
func Fn16662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, f, B, g, c, e, n, o, p, h, i, q, C, D, r, j int32
	var s, t, E, u, F, k, l, G, v, H, I, J, w, K, L, N int32
	var O, P, x, d, Q, R, S, T, y, z int32
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	f = l4 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	g = l2 + B
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	if c == e {
		goto c
	}
	u = c - e
	F = base.B2i32(7 < uint32(e))
	if F&base.B2i32(8 <= uint32(c)) != 0 {
		d = u
		goto a
	}
	if 7 < uint32(c) {
		goto d
	}
	k = u
e:
	if 7 < uint32(e) {
		goto f
	}
	l = k
g:
	if l <= 0 {
		goto h
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if G < 0 {
		goto i
	}
	v = l
j:
	d = v
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if T != 0 {
		goto k
	}
	y = d
l:
	z = y
m:
	m.StepsLeft = b
	return z
h:
	P = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if P < 0 {
		goto n
	}
	x = k
o:
	d = x
	goto a
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+28))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I)+6)))
	if uint32(J) < 2 {
		z = 0
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	N = Fn16586(m, l3, l2, w, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto r
	}
	m.StepsLeft = b
	return N
c:
	if uint32((c-7)&255) < 250 {
		goto b
	}
	n = 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))))
	if uint32(o) <= uint32(n) {
		goto s
	}
	p = o
t:
	h = g
	i = f
	q = p
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = C - D
	if r == 0 {
		goto v
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 0 <= base.I32_extend8_s(t^E) {
		d = r
		goto a
	}
	d = t>>7 | 1
	goto a
s:
	p = n
	goto t
v:
	j = 1
	s = q - j
	if s != 0 {
		h = h + j
		i = i + j
		q = s
		goto u
	}
	goto b
d:
	k = -1
	goto e
f:
	l = 1
	goto g
i:
	v = -1
	goto j
p:
	m.StepsLeft = b - 1
	Fn16600(m, l5, l4, w)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1
		goto q
	}
r:
	m.StepsLeft = b
	return 0
n:
	x = 1
	goto o
k:
	y = 0 - d
	goto l
}
func Fn16686(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, q, r, s, h, t, u, v, d, w, x, y, z, A, e int32
	var B, C, D, f, E, F, i, G, c int32
	var j, k, l, n, g int64
	_ = C
	o = *(*int32)(unsafe.Add(a, _consts[113]))
	if o == 0 {
		goto e
	}
f:
	r = *(*int32)(unsafe.Add(a, _consts[107]))
	if r != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	i = m.T0[F].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i != 0 {
		c = i
		goto b
	}
c:
	m.StepsLeft = b
	return 7
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	p = Fn16243(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto c
	}
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	s = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	h = m.T0[s].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(u) <= 23 {
		goto h
	}
i:
	j = *(*int64)(unsafe.Add(a, _consts[117]))
	if j <= 0 {
		goto d
	}
	k = int64(*(*uint32)(unsafe.Add(a, _consts[110])))
	l = base.I64_extend_i32_s(h)
	if j-l <= k {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = 0
d:
	v = *(*int32)(unsafe.Add(a, _consts[115]))
	m.StepsLeft = b - 1
	d = m.T0[v].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[110]))
	e = y + A
	*(*int32)(unsafe.Add(a, _consts[110])) = e
	B = *(*int32)(unsafe.Add(a, _consts[119]))
	if uint32(B) < uint32(e) {
		goto k
	}
l:
	C = 13710288
	D = *(*int32)(unsafe.Add(a, _consts[111]))
	f = D + 1
	*(*int32)(unsafe.Add(a, _consts[111])) = f
	E = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(f) <= uint32(E) {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = f
	c = d
	goto b
h:
	*(*int32)(unsafe.Add(a, _consts[116])) = 24
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[118])) = 1
	n = *(*int64)(unsafe.Add(a, _consts[121]))
	if base.B2i32(n == 0)|base.B2i32(k < n-l) != 0 {
		goto d
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[119])) = e
	goto l
}
func Fn16705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, l, u, n, o, e, v, w, x, p, q, b, y, z, A int32
	var B, C, D, E, f, g, d, F, h, G, i, j, r, s int32
	var t int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l3 - 13 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	p = l1 + 8
	if uint32(c) <= uint32(p) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = q + l1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if B != 0 {
		i = 0
		j = 0
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	f = C<<16 | D<<24 | E<<8
	g = p + q
	d = 9
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = f | F
	t = base.I64_extend_i32_u(d) + (base.I64_extend_i32_u(h) + base.I64_extend_i32_u(l1))
	if uint64(t) <= uint64(base.I64_extend_i32_u(c)) {
		i = d
		j = h
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(c-G)) < uint64(t) {
		goto b
	}
	i = d
	j = h
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	return i
a:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	return s
b:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	return r
f:
	n = l1 + 4
	if uint32(c) <= uint32(n) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = o + l1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	f = v<<16 | w<<24 | x<<8
	g = n + o
	d = 5
	goto d
e:
	k = l1 + 2
	if uint32(c) <= uint32(k) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l+1))))
	f = u << 8
	g = k + l
	d = 3
	goto d
}
func Fn16753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, e, g, u, v, w, x, y, z, c, A, B, h, C, D int32
	var E, i, f, F, G, o, p, j, q, k, H, I, r, l, n, s int32
	var J, K, L, N int32
	t = m.G0
	d = t - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if g == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if u == 1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+200)))
	x = *(*int32)(unsafe.Add(a, uint32(v+w<<4)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+24)))
	if z&1 != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C <= h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	i = c + h<<4
	*(*int32)(unsafe.Add(a, uint32(i+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(i+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = l1
	f = c
d:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	F = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if F != 0 {
		goto g
	}
	o = l3 - l2 + 1
	p = l2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 1
	q = o - j
	k = p + j
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[122]))))
	if I&j != 0 {
		o = q
		p = k
		goto h
	}
	r = q
	l = l3 - 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 1
	s = r - n
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[122]))))
	if K&n != 0 {
		r = s
		l = l - n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	m.StepsLeft = b - 1
	Fn16763(m, l0, f, d+8)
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
c:
	if l1 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16239(m, e, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	A = Fn16770(m, e, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		f = A
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	D = Fn16839(m, e, c, l1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
	goto d
g:
	m.StepsLeft = b - 1
	Fn16763(m, l0, f, l0+188)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17120(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, v, j, w, x, y, c, k, z, l, A, B, n, o, C int32
	var D, E, F, G, H, I, J, K, L, p, N, f, O, q, g, h int32
	var i, r, P, Q, s, t, R, S, T, U, V, d int32
	e = 0
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	if u != v {
		d = e
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+52)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if j != w {
		d = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if x != y {
		d = e
		goto a
	}
	if j != 0 {
		goto e
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	U = Fn16989(m, 0, S, T, -1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	d = base.B2i32(U == 0)
a:
	m.StepsLeft = b
	return d
e:
	c = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = c << 1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k+z))))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A+k))))
	if l != B {
		goto h
	}
	if l == 65534 {
		goto i
	}
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+c))))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+c))))
	if J != L {
		goto k
	}
	p = c << 2
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(p+N)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = *(*int32)(unsafe.Add(a, uint32(O+p)))
	if q == 0 {
		goto l
	}
	if f == 0 {
		goto m
	}
	g = f
	h = q
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i == r {
		goto o
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[106]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[106]))))
	if P == Q {
		goto b
	}
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return 0
i:
	n = 0
	o = c << 4
	C = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	D = *(*int32)(unsafe.Add(a, uint32(o+C)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(E+o)+8))
	m.StepsLeft = b - 1
	G = Fn16989(m, n, D, F, -1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if G != 0 {
		d = n
		goto a
	}
	goto j
c:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b
	return 0
d:
	t = c + 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if uint32(t) < uint32(R) {
		c = t
		goto g
	}
	goto f
l:
	if f == 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b
	return 0
b:
	s = 1
	g = g + s
	h = h + s
	goto n
o:
	if i == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn17279(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, e, k int64
	var l, u, c, v, n, w, o, x, f, p, g, q, d, r, y, s int32
	var z, t, A, B, C, D, E, F, G, H, I, J int32
	_, _ = E, G
	h = 256
	i = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+52)))
	j = i << 1
	if uint64(j) <= uint64(h) {
		goto e
	}
	e = j
f:
	if i == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[104]))
	if l == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	k = e << 2
	m.StepsLeft = b - 1
	c = Fn16244(m, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	n = base.I32_wrap_i64(k)
	if n == 0 {
		goto c
	}
	base.MemoryFill(m, c, int32(0), n)
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if w == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[105]))
	if o == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	if c != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
e:
	e = h
	goto f
a:
	m.StepsLeft = b
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if p != 0 {
		goto i
	}
	if f == 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, _consts[107]))
	if A != 0 {
		goto l
	}
m:
	I = *(*int32)(unsafe.Add(a, _consts[108]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	goto h
i:
	g = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+g<<2)))
	if q != 0 {
		goto o
	}
p:
	t = g + 1
	if t != p {
		g = t
		goto n
	}
	goto k
o:
	d = q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = c + y&(base.I32_wrap_i64(e)-1)<<2
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	if r != 0 {
		d = r
		goto q
	}
	goto p
l:
	B = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 13710252
	F = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, _consts[110])) = F - C
	G = 13710288
	H = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = H - 1
	goto m
}
func Fn17406(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, I, J, K, L, t, u, j, k, N, O, v, e, P, w int32
	var l, x, y, n, f, o, g, p, z, Q, R, q, A, B, C, r int32
	var s, S, T, U, D, c, V, W, X, h, i, Y, E, Z, aa, ab int32
	var F, ac, ad, G, ae int32
	H = m.G0
	d = H - 16
	m.G0 = d
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 15
	m.StepsLeft = b - 1
	K = Fn710(m, J, 8765743, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[123]))
	if t != 0 {
		goto f
	}
	u = 13689600
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	if j == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != 0 {
		goto i
	}
j:
	u = j + 32
	goto g
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	if e == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(w) < 7 {
		goto c
	}
	l = e + 16
	x = 8898593
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != 0 {
		goto l
	}
	C = x
m:
	r = C
	s = 0
e:
	m.StepsLeft = b - 1
	S = Fn18479(m, s)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	m.StepsLeft = b - 1
	U = Fn18479(m, T)
	a = m.M
	b = m.StepsLeft
	if S-U != 0 {
		goto c
	}
	D = 0
	m.StepsLeft = b - 1
	c = Fn17544(m, l, w, D, 2, D)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if W == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ad&64 != 0 {
		goto o
	}
	G = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	goto a
f:
	v = t
q:
	e = v
	goto d
r:
	O = *(*int32)(unsafe.Add(a, uint32(k)+104))
	v = O
	goto q
h:
	e = 0
	goto d
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if N != 1 {
		goto r
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	P = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ae = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	goto a
l:
	n = e + 17
	f = x
	o = 6
	g = y
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = 0
	if base.B2i32(p == z)|base.B2i32(o == z) != 0 {
		r = f
		s = g
		goto e
	}
	if g != p {
		goto t
	}
u:
	q = 1
	A = f + q
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B != 0 {
		n = n + q
		f = A
		o = o - q
		g = B
		goto s
	}
	C = A
	goto m
t:
	m.StepsLeft = b - 1
	Q = Fn18479(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn18479(m, p)
	a = m.M
	b = m.StepsLeft
	if Q != R {
		r = f
		s = g
		goto e
	}
	goto u
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = X + 7
	m.StepsLeft = b - 1
	i = Fn5014(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	E = i + 16
	if h != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(h+E))) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
v:
	base.MemoryCopy(m, E, l, h)
	goto w
o:
	G = 6
	goto p
}
func Fn17465(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, r, s, t, h, u, v, i, w, x, j, y, z, k, l int32
	var A, B, C, n, D, E, F, o, f, e, G, H, I, J, K, g int32
	var L, p, N, O, P, q, Q, R int32
	_, _, _ = y, E, J
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d + -4
	m.StepsLeft = b - 1
	s = Fn710(m, r, 8944868, d+-32)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	i = h - v
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+60))
	l = k + 16
	m.StepsLeft = b - 1
	A = Fn18593(m, l, 8898659)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		o = k
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn1429(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if B == 0 {
		o = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	D = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	E = Fn528(m, D, 0, 8487814, d+-48)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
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
	x = *(*int32)(unsafe.Add(a, _consts[124]))
	j = 0
	m.StepsLeft = b - 1
	y = Fn528(m, x, j, 8455263, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	f = 0
	m.StepsLeft = b - 1
	e = Fn3195(m, o+16, 8766836, f, f, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	p = g
g:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e)+64)))
	O = N | 16
	*(*uint16)(unsafe.Add(a, uint32(e)+64)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 265
	P = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	q = d + -24
	m.StepsLeft = b - 1
	Fn17462(m, i, p, 0, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	I = *(*int32)(unsafe.Add(a, _consts[125]))
	m.StepsLeft = b - 1
	J = Fn528(m, I, 0, 8640735, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	p = L
	goto g
}
func Fn17573(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, q, i, r, s, j, t, u, v, c, w, x, g, y int32
	var z, h, A, B, C, D, k, E, e, F, l, G, d, H, I, J int32
	var K, L, N, n, O int32
	_ = K
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if q == 0 {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f-24))))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f-32)))
	c = v + 48
	if c == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if w != 2 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if x == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if g&1 != 0 {
		goto g
	}
	h = g
h:
	if h == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	A = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	C = *(*int32)(unsafe.Add(a, uint32(c)+68))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k = 28
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = C + (D*k + E<<17>>31&k) + 16
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if F != 183 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l&6 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = G + l&-8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	K = Fn4574(m, I, J, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if N == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
d:
	e = e + 28
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10629580
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto c
	}
b:
	m.StepsLeft = b
	return
f:
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4505(m, j, 8455441, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = b
	return
j:
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	s = *(*int32)(unsafe.Add(a, _consts[126]))
	if r == s {
		goto c
	}
	goto k
g:
	y = *(*int32)(unsafe.Add(a, _consts[95]))
	z = *(*int32)(unsafe.Add(a, uint32(y+g)))
	h = z
	goto h
}
func Fn17848(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, E, F, d, p, G, H, q, I, J, r, K, s int32
	var t, L, N, f, e, u, O, P, i, j, Q, v, k, w, g, h int32
	var R, x, S, T, y, l, z, n, o, U, V, W, X, Y, A, Z int32
	var aa, ab, ac, ad, ae, af, ag int32
	_, _, _ = O, X, ad
	B = m.G0
	c = B - 48
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 44
	m.StepsLeft = b - 1
	D = Fn710(m, C, 8799523, c+32)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(F-16)))
	if d == 0 {
		goto h
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if J&1 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if r == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[95]))
	s = *(*int32)(unsafe.Add(a, uint32(K+r)))
	if s != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	L = Fn712(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)+44))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u == 0 {
		goto k
	}
	i = u
l:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = *(*int32)(unsafe.Add(a, uint32(j+(Q|i)<<2)))
	if v == -1 {
		goto e
	}
	k = v + j
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w == e {
		n = k
		goto f
	}
	g = k
	h = w
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(R != i) != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x != S {
		goto g
	}
	m.StepsLeft = b - 1
	T = Fn18572(m, h+16, e+16, x)
	a = m.M
	b = m.StepsLeft
	if T == 0 {
		n = g
		goto f
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y == -1 {
		goto e
	}
	l = y + j
	z = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if z != e {
		g = l
		h = z
		goto m
	}
	n = l
f:
	o = n
n:
	if o == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if Z&64 == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn17849(m, d, af, A, l1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if p != 0 {
		goto q
	}
r:
	q = 0
	m.StepsLeft = b - 1
	Fn4505(m, q, 8455441, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
q:
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[126]))
	if G == H {
		goto b
	}
	goto r
c:
	f = d + 132
	goto d
i:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		f = t
		goto d
	}
	goto j
k:
	m.StepsLeft = b - 1
	O = Fn4520(m, e)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = P
	goto l
e:
	o = 0
	goto n
o:
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	W = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	X = Fn528(m, W, 0, 8422928, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
p:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ab
	ac = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	ad = Fn528(m, ac, 0, 8655146, c+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17922(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, s, t, u, j, v, k, w, x, y, z, i, A, l, c int32
	var e, B, C, D, h, E, F, f, G, n, o, p, q, H, I, J int32
	var g int32
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	s = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if s != 10 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[128]))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if u != 7 {
		goto c
	}
	j = d + 4
	m.StepsLeft = b - 1
	Fn17923(m, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 8
	w = *(*int32)(unsafe.Add(a, _consts[128]))
	m.StepsLeft = b - 1
	Fn1914(m, d+k, w+k, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn1923(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(i+A)+16)) = uint8(l)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c == l {
		g = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(B) <= uint32(e) {
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn5019(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F & -513
	g = h
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return g
c:
	J = *(*int32)(unsafe.Add(a, _consts[14]))
	g = J
	goto b
a:
	m.StepsLeft = b
	return 0
e:
	g = c
	goto b
d:
	m.StepsLeft = b - 1
	f = Fn5014(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(n) {
		goto f
	}
	o = n
g:
	p = o + 1
	if p != 0 {
		goto h
	}
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		g = f
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I - 1
	g = f
	goto b
f:
	o = e
	goto g
h:
	q = 16
	base.MemoryCopy(m, f+q, c+q, p)
	goto i
}
func Fn17927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, c, p, g, f, q, e, d, r, h, s, t, i, j, u, v int32
	var w, x, y, z, k, A, B, C, D, l, E, F, G, H, I, J int32
	var K, n int32
	o = m.G0
	c = o - 32
	m.G0 = c
	m.StepsLeft = a - 1
	Fn17925(m, c+28)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = l0
	g = l0 + l1
	f = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) <= uint32(f) {
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	e = q & 127
	if uint32(g) <= uint32(f+e) {
		goto f
	}
	m.StepsLeft = a - 1
	d = Fn5014(m, e&120+24)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	h = d + 16
	if e != 0 {
		goto g
	}
h:
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(e+h))) = uint8(s)
	t = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = t + e + 1
	i = c + 28
	m.StepsLeft = a - 1
	j = Fn1898(m, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn1899(m, j, c+24, g, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto i
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if C&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)))
	l = D - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4966(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn17928(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	G = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn1893(m, G)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = -1
j:
	m.G0 = c + 32
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	Fn17928(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn1893(m, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = 0
	goto j
g:
	base.MemoryCopy(m, h, f+1, e)
	goto h
i:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 13
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	m.StepsLeft = a - 1
	Fn17918(m, d, c+8)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	k = z - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = k
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4966(m, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(b, uint32(c)+24))
	f = B
	goto d
}
func Fn18283(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, s, t, u, i, v, w, x, y, e, j, z, A, k, B int32
	var C, D, l, E, n, g, F, h, G, o, H, p, q, I, f, r int32
	d = m.G0
	c = d + -64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if t == 8 {
		goto d
	}
	i = 0
e:
	m.StepsLeft = b - 1
	v = Fn711(m, s, i, 8473311, d+-48)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	e = *(*int32)(unsafe.Add(a, uint32(y-8)))
	if e == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+60))
	k = 0
	m.StepsLeft = b - 1
	B = Fn18814(m, A, k, k)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g = -1
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	h = Fn18255(m, e, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h == -1 {
		f = g
		goto c
	}
	if n != 0 {
		goto h
	}
	p = h
i:
	m.StepsLeft = b - 1
	q = Fn18236(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q == -1 {
		f = g
		goto c
	}
	f = p + q
c:
	if f == -1 {
		goto j
	}
	r = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	i = l0 + 16
	goto e
a:
	m.StepsLeft = b
	return
f:
	j = 0
	m.StepsLeft = b - 1
	Fn4505(m, j, 8455221, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8451799
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	if C == 8 {
		goto l
	}
	l = 2
m:
	m.StepsLeft = b - 1
	Fn680(m, l, 8584092, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	l = 1
	goto m
h:
	m.StepsLeft = b - 1
	o = Fn18246(m, e, n)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o == -1 {
		f = g
		goto c
	}
	p = h + o
	goto i
j:
	r = 2
	goto k
}
func Fn18299(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, r, s, t, h, u, v, w, x, f, i, y, z, j, A int32
	var B, C, k, D, E, g, l, n, F, o, G, p, H, e, q int32
	d = m.G0
	c = d + -64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if s == 8 {
		goto d
	}
	h = 0
e:
	m.StepsLeft = b - 1
	u = Fn711(m, r, h, 8473311, d+-48)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if f == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	j = 0
	m.StepsLeft = b - 1
	A = Fn18814(m, z, j, j)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g = -1
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if l == 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn18259(m, f, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == -1 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn18246(m, f, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == -1 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn18241(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == -1 {
		e = g
		goto b
	}
	e = n + o + p
b:
	if e == -1 {
		goto h
	}
	q = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	h = l0 + 16
	goto e
a:
	m.StepsLeft = b
	return
f:
	i = 0
	m.StepsLeft = b - 1
	Fn4505(m, i, 8455221, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8672895
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	if B == 8 {
		goto j
	}
	k = 2
k:
	m.StepsLeft = b - 1
	Fn680(m, k, 8584092, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
j:
	k = 1
	goto k
h:
	q = 2
	goto i
}
func Fn18302(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, r, s, t, h, u, v, w, x, f, i, y, z, j, A int32
	var B, C, k, D, E, g, l, n, F, o, G, p, H, e, q int32
	d = m.G0
	c = d + -64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -12
	if s == 8 {
		goto d
	}
	h = 0
e:
	m.StepsLeft = b - 1
	u = Fn711(m, r, h, 8473311, d+-48)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+44))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	f = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if f == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	j = 0
	m.StepsLeft = b - 1
	A = Fn18814(m, z, j, j)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	g = -1
	l = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if l == 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	n = Fn18260(m, f, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == -1 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn18246(m, f, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o == -1 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	p = Fn18242(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == -1 {
		e = g
		goto b
	}
	e = n + o + p
b:
	if e == -1 {
		goto h
	}
	q = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
d:
	h = l0 + 16
	goto e
a:
	m.StepsLeft = b
	return
f:
	i = 0
	m.StepsLeft = b - 1
	Fn4505(m, i, 8455221, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8672895
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	if B == 8 {
		goto j
	}
	k = 2
k:
	m.StepsLeft = b - 1
	Fn680(m, k, 8584092, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
j:
	k = 1
	goto k
h:
	q = 2
	goto i
}
func Fn18358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, f, u, j, h, k, g, v, w, l, x, y, z, n int32
	var o, A, B, C, D, p, d, e, E, q, r, F, G, i int32
	s = m.G0
	c = s - 32
	m.G0 = c
	if l1 != 0 {
		goto f
	}
	h = 1073741824
	k = *(*int32)(unsafe.Add(a, _consts[130]))
	if uint32(k) < uint32(h) {
		n = h
		o = k
		goto b
	}
	g = h
g:
	m.StepsLeft = b - 1
	v = Fn5032(m, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l5 == 8 {
		goto c
	}
	l = -1
	if v != l {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[131]))
	y = *(*int32)(unsafe.Add(a, uint32(x+140)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4499(m, 2, 8906647, c+16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = l
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return i
e:
	B = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	C = Fn4536(m, B, 8446364, 16)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	p = *(*int32)(unsafe.Add(a, uint32(D)+20))
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	e = Fn4964(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	r = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(F)
	G = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[132])) = G
	i = q
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn4499(m, 2, 8906723, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	f = Fn332(m, l1, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[130]))
	if uint32(f) <= uint32(j) {
		g = f
		goto g
	}
	if f == -1 {
		goto e
	}
	n = f
	o = j
	goto b
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, _consts[132])) = g
	i = 0
	goto d
h:
	base.MemoryCopy(m, r, p+16, d)
	goto i
}
func Fn18396(m *base.Module, l0 int32, l1 int32) int32 {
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
		*(*int32)(unsafe.Add(a, _consts[19])) = h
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
			t = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[133])))
			*(*int32)(unsafe.Add(a, uint32(l1+24))) = t
			g = f
		}
	}
	m.G0 = b - -64
	m.StepsLeft = e
	return g
}
func Fn18419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn18413(m, l0, (l3^h)&1, l1, b)
	a = m.M
	e = m.StepsLeft
	if i != 0 {
		*(*int32)(unsafe.Add(a, _consts[19])) = i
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
			t = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[134])))
			*(*int32)(unsafe.Add(a, uint32(l2+24))) = t
			g = f
		}
	}
	m.G0 = b - -64
	m.StepsLeft = e
	return g
}
func Fn18515(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
		Fn18611(m, a+32, l1, l2, 0, 9222809086901354496)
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
			Fn18611(m, a+16, l, k, 0, 9222809086901354496)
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
			Fn18611(m, a - -64, l1, l2, 0, 32088147345014784)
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
				Fn18611(m, a+48, o, n, 0, 32088147345014784)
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
	Fn18611(m, a, e, f, 0, base.I64_extend_i32_u(d+16383)<<48)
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
func Fn18609(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var p, a, h, i, e, c int32
	var d, j, k, f, g, q, l, r, n, o int64
	p = m.G0
	a = p - 16
	m.G0 = a
	if l1 != 0 {
		h = l1 >> 31
		i = l1 ^ h - h
		d = base.I64_extend_i32_u(i)
		j = 0
		e = base.I32_clz(i)
		c = e + 81
		if c&64 != 0 {
			f = 0
			g = d << (uint(base.I64_extend_i32_u(e+17)) % 64)
		} else {
			if c == 0 {
				f = d
				g = j
			} else {
				k = base.I64_extend_i32_u(c)
				f = d << (uint(k) % 64)
				g = j<<(uint(k)%64) | int64(uint64(d)>>(uint(base.I64_extend_i32_u(64-c))%64))
			}
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = f
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
		q = *(*int64)(unsafe.Add(b, uint32(a)+8))
		if l1 < 0 {
			l = int64(-9223372036854775807 - 1)
		} else {
			l = 0
		}
		r = *(*int64)(unsafe.Add(b, uint32(a)))
		n = q ^ 281474976710656 + base.I64_extend_i32_u(16414-e)<<48 | l
		o = r
	} else {
		n = 0
		o = 0
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = o
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = n
	m.G0 = a + 16
	return
}
func Fn18660(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, Q, y, s, R, S, z, A, T, t, u, v, e, B, C int32
	var c, U, f, V, D, E, w, x, F, G, W, X, H, g, I, h int32
	var J, Y, K, L, N, O, Z, i, j, k, l, n, aa, o, p, q int32
	var ab, ac, ad, ae, P, af, ag, ah int32
	_ = ac
	d = 0
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 3 <= uint32(r) {
		goto h
	}
	if r == 0 {
		goto i
	}
	s = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if R == 6 {
		goto j
	}
	z = 1
	m.StepsLeft = a - 1
	A = Fn690(m, s, z)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if A != 0 {
		t = A
		goto f
	}
	i = 0
	j = 4
	k = s
	l = z
	n = 9
c:
	m.StepsLeft = a - 1
	Fn673(m, n, l, i, j, k)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	m.StepsLeft = a
	return
b:
	ab = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	ac = Fn719(m, l1, ab)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l1)))
	P = 0
	m.StepsLeft = a - 1
	af = Fn1129(m, ae-8, p, q, P, o, P)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4682(m, l1)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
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
	Fn672(m, 0, 2)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		y = 0
		i = y
		j = y
		k = d
		l = d
		n = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
i:
	o = 0
	p = d
	q = d
	goto b
f:
	u = t + 16
	v = *(*int32)(unsafe.Add(b, uint32(t)+12))
	if r != 2 {
		goto k
	}
	e = l0 - -64
	B = 0
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if C == 8 {
		goto l
	}
	K = C
m:
	if K&255 == 1 {
		o = B
		p = u
		q = v
		goto b
	}
	L = 0
	N = 2
	O = *(*int32)(unsafe.Add(b, _consts[135]))
	if O == L {
		goto n
	}
	Z = *(*int32)(unsafe.Add(b, uint32(O)+4))
	i = Z + 16
	j = B
	k = e
	l = N
	n = 4
	goto c
j:
	S = *(*int32)(unsafe.Add(b, uint32(s)))
	t = S
	goto f
k:
	o = 0
	p = u
	q = v
	goto b
l:
	c = *(*int32)(unsafe.Add(b, _consts[135]))
	if c == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(b, uint32(e)))
	f = *(*int32)(unsafe.Add(b, uint32(U)+16))
	if f == c {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if V&1 != 0 {
		goto o
	}
	H = f
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(H)+8))
	I = base.B2i32(g == c)
	if g == c {
		h = I
		goto e
	}
	if g != 0 {
		H = g
		goto p
	}
	h = I
e:
	J = h
q:
	if J != 0 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	K = Y
	goto m
o:
	D = *(*int32)(unsafe.Add(b, uint32(f)+272))
	if D == 0 {
		goto r
	}
	E = D + 1
	w = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = E - 1
	F = 0
	G = base.B2i32(x != F)
	if x == F {
		h = G
		goto e
	}
	W = *(*int32)(unsafe.Add(b, uint32(f)+288))
	X = *(*int32)(unsafe.Add(b, uint32(W+w)))
	if X != c {
		E = x
		w = w + 4
		goto s
	}
	h = G
	goto e
r:
	J = 0
	goto q
n:
	i = L
	j = 19
	k = e
	l = N
	n = 9
	goto c
}
func Fn18670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, o, g, p, c, q, r, s, t, u, v, d, w, x, y int32
	var h, z, e, A, B, C, D, i, E, F, f, G, H, I, J, K int32
	var L, N, O, j, P, k, Q int32
	_, _ = w, G
	if l3 != 0 {
		goto h
	}
	if l4&1 != 0 {
		goto i
	}
	if l4&2 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, l7)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524550, k, k)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, l7)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8689444)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 786690, j, j)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8689444)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
i:
	if l2 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l2)+92))
	if o&61440 != 0 {
		goto d
	}
	g = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn8872(m, p, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		d = g
		goto e
	}
	if l5 != 0 {
		goto k
	}
l:
	t = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	u = Fn7161(m, 5999, l0, 8780604, c, l2, t, 5987, l0+16)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = base.B2i32(0 < u)
e:
	m.StepsLeft = a - 1
	w = Fn6315(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return d
k:
	m.StepsLeft = a - 1
	r = Fn7173(m, l0+16, l5, l6)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		d = g
		goto e
	}
	goto l
j:
	if l2 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(b, uint32(l2)+92))
	if y&61440 != 0 {
		goto d
	}
	h = 0
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn8872(m, z, l1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		f = h
		goto f
	}
	if l5 != 0 {
		goto m
	}
g:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	i = 0
	m.StepsLeft = a - 1
	E = Fn7161(m, 6000, l0, 8781269, e, l2, D, i, i)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = base.B2i32(0 < E)
f:
	m.StepsLeft = a - 1
	G = Fn6315(m, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return f
m:
	m.StepsLeft = a - 1
	B = Fn7173(m, l0+16, l5, l6)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		f = h
		goto f
	}
	goto g
	goto g
}
func Fn18677(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, q, s, 0, p, r)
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
	K = Fn1145(m, e+12, f)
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
	Fn672(m, n, n)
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
	Fn4505(m, u, l1, u)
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
	j = 8660432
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
	Fn1152(m, T, c, d)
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
func Fn18800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3299(m, l0)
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
	if w == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	x = Fn4722(m, c)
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
	Fn4698(m, 18)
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
