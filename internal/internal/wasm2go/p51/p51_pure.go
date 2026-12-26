package p51

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p45"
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
	Fn10395(m)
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
	Fn10406(m, o, 12726224, as)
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
	base.MemoryCopy(m, u+12726232, int32(21114848), v)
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
	Fn10608(m, aB)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	if w == 0 {
		B = 0
		goto B
	}
	m.StepsLeft = b - 1
	Fn10608(m, w)
	a = m.M
	b = m.StepsLeft
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	C = 0
	goto C
D:
	m.StepsLeft = b - 1
	Fn10608(m, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto E
F:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn10608(m, aD)
	a = m.M
	b = m.StepsLeft
	goto G
}
func Fn135(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, z, f, A, p, q, h, i, r, B, C, s, D, E, F, e int32
	var t, j, u, v, k, c, G, d, w, H, l, g, x, y, I, J int32
	var K, L int32
	var n int64
	o = 0
	z = m.G0
	f = z - 16
	m.G0 = f
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if p == o {
		goto e
	}
	q = p + 1
	h = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = q - 1
	r = 0
	if i == r {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	C = *(*int32)(unsafe.Add(a, uint32(B+h)))
	if C != A {
		q = i
		h = h + 4
		goto f
	}
g:
	s = base.B2i32(i != r)
h:
	if s == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8551551, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = 0
	goto h
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D == 1 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 24 <= uint32(t-j) {
		goto k
	}
	u = 40
	v = t - e
	if uint32(v) <= uint32(u) {
		goto l
	}
	k = v
m:
	m.StepsLeft = b - 1
	c = Fn4978(m, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[8])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + k
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 40
	d = c + 16
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+244)) = d
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	m.StepsLeft = b - 1
	w = Fn4501(m, l1+44, 8463701, 11)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto n
	}
	l = 0
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	g = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	x = 0
	if base.B2i32(g == 26)|base.B2i32(g == x)|base.B2i32(g == 18) == x {
		goto p
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = 18
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	E = Fn4928(m, 24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		d = E
		goto c
	}
b:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = j + 24
	d = j
	goto c
l:
	k = u
	goto m
n:
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	l = H
	goto o
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)+256))
	if I != g {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if J != l1 {
		goto a
	}
	goto d
	goto d
}
func Fn175(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn672(m, e, g, h, i, f)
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
	Fn176(m, l1, l, G, k, j)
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
	Fn671(m, 2, 3)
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
	K = Fn689(m, q, J)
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
	O = *(*int32)(unsafe.Add(a, _consts[10]))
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
	U = *(*int32)(unsafe.Add(a, _consts[9]))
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
func Fn251(m *base.Module, l0 int32) int32 {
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
	Fn4466(m, 1, 8538534, 0)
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
	C = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn4466(m, 1, 8436926, 0)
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
	Fn4930(m, c)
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
	e = Fn4928(m, 12)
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
	c = Fn4729(m, J, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	L = Fn4537(m, 12621112, c, d)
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
	Fn10608(m, c)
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
func Fn274(m *base.Module, l0 int32, l1 int32) {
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
	Fn671(m, 0, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn672(m, 1, e, e, e, e)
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
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	if d == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if o&4 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	if r != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+184))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = i
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = i
	x = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn271(m, c)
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
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	Fn4470(m, l, 8475265, 0)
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
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	Fn4470(m, p, 8475226, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	Fn4470(m, s, 8402931, 0)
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
func Fn294(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn289(m, F+base.B2i32(G < c))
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
func Fn391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, f, A, n, B, C, o, D, E, F, c, G, p, H, q, r int32
	var I, g, J, K, s, L, N, O, P, Q, R, S, e, t, T, u int32
	var v, w, h, i, j, k, U, V, x, y, l, d int32
	_ = L
	z = m.G0
	f = z - 16
	m.G0 = f
	A = *(*int32)(unsafe.Add(a, _consts[17]))
	n = A & 32768
	B = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if n|B == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	c = Fn3209(m, l1, 0, 1152)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	H = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if base.B2i32(n == p)&base.B2i32(H == 1) == p {
		goto g
	}
	if c == 0 {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if O == 1 {
		goto h
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if Q&32 == 0 {
		d = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+320))
	S = *(*int32)(unsafe.Add(a, _consts[21]))
	if R == S {
		d = c
		goto b
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if e != T {
		goto c
	}
	u = 16
	v = t + u
	w = l1 + u
	if v == w {
		goto i
	}
	h = v
	i = w
	j = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto k
	}
	k = 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[22]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[22]))))
	if x == y {
		h = h + k
		i = i + k
		j = j - k
		goto j
	}
	l = x - y
e:
	if l == 0 {
		d = l0
		goto b
	}
c:
	d = 0
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return d
f:
	C = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	o = Fn4502(m, C, l1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o|base.B2i32(l2 == 0) != 0 {
		d = o
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8624094, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
g:
	if c != 0 {
		d = c
		goto b
	}
	if l2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[24]))
	if q != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	r = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = r
	g = 0
	m.StepsLeft = b - 1
	Fn4504(m, r, g, g, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[24]))
	s = K
m:
	m.StepsLeft = b - 1
	L = Fn4549(m, s, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
l:
	s = q
	goto m
h:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if P&16 != 0 {
		goto d
	}
	d = c
	goto b
i:
	l = 0
	goto e
k:
	l = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto e
}
func Fn672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn10742(m, 8432352)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto u
r:
	m.StepsLeft = b - 1
	Fn677(m, l1, l3, l4)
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
	ak = *(*int32)(unsafe.Add(a, _consts[25]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[25]))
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
	U = *(*int32)(unsafe.Add(a, _consts[25]))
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
	L = *(*int32)(unsafe.Add(a, _consts[25]))
	if L == 0 {
		goto B
	}
C:
	k = c
	goto b
m:
	m.StepsLeft = b - 1
	Fn676(m, l1, l2, l4)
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
	Fn675(m, l1, l2, l4)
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
	Fn674(m, l1, l2)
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
	Fn673(m, l1, l2)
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
		t = 8510066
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
	R = Fn667(m, l)
	a = m.M
	b = m.StepsLeft
	g = R
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn678(m, l1, 8499117, c)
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
	t = 8535465
	goto g
F:
	g = 8542427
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
		x = 8510066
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
	Z = Fn667(m, n)
	a = m.M
	b = m.StepsLeft
	h = Z
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	m.StepsLeft = b - 1
	Fn678(m, l1, 8498968, d)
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
	x = 8535465
	goto h
K:
	h = 8542427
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
		B = 8510066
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
	ah = Fn667(m, o)
	a = m.M
	b = m.StepsLeft
	i = ah
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	m.StepsLeft = b - 1
	Fn678(m, l1, 8497390, e)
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
	B = 8535465
	goto i
P:
	i = 8542427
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
		F = 8510066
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
	ap = Fn667(m, p)
	a = m.M
	b = m.StepsLeft
	j = ap
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	m.StepsLeft = b - 1
	Fn678(m, l1, 8498930, f)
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
	F = 8535465
	goto j
U:
	j = 8542427
	goto f
W:
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	j = ao + 16
	goto f
}
func Fn899(m *base.Module, l0 int32) {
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
	H = Fn10596(m, r)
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
	v = Fn10588(m, l0, u)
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
	B = Fn10588(m, c, A)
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
	L = Fn10596(m, c)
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
	N = Fn10596(m, c)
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
func Fn936(m *base.Module, l0 int32) int32 {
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
	c = Fn4986(m, 1, 20)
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
	Fn4930(m, c)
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
	as = Fn937(m, l0)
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
	at = Fn937(m, l0)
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
	av = Fn937(m, l0)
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
func Fn1020(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, af, G, ag, f, d, ah, t, g, ai, H, I, u, v, J, K int32
	var aj, ak, L, h, N, i, O, al, am, c, w, j, an, x, k, ao int32
	var y, P, ap, aq, Q, R, z, A, S, T, ar, as, U, l, V, n int32
	var W, at, au, B, X, av, Y, Z, aa, o, p, q, r, s, aw, C int32
	var ab, D, E, ac, ad, ax, ay, az, F, ae int32
	e = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af != 2 {
		goto h
	}
	f = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[26]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah == 8 {
		goto i
	}
	y = d
j:
	P = 1
	if y == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Y = f
	Z = P
	aa = ap + 16
l:
	o = 0
	p = Y
	q = Z
	r = aa
	s = 3
a:
	m.StepsLeft = b - 1
	Fn672(m, s, q, r, o, p)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto m
	}
	m.StepsLeft = b
	return
b:
	ab = 16
	D = w - ab
	E = C - ab
	ac = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(D)+12)))
	if ax == ac {
		goto n
	}
	if ad&1 != 0 {
		F = ac
		goto e
	}
	m.StepsLeft = b - 1
	az = Fn996(m, D, E)
	a = m.M
	b = m.StepsLeft
	F = az
e:
	ae = F
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	m.StepsLeft = b
	return
h:
	G = 2
	m.StepsLeft = b - 1
	Fn671(m, G, G)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag == 0 {
		o = e
		p = e
		q = e
		r = e
		s = 1
		goto a
	}
m:
	m.StepsLeft = b
	return
f:
	X = 2
	if B == 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Y = j
	Z = X
	aa = av + 16
	goto l
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aq&1 != 0 {
		goto r
	}
	U = k
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = base.B2i32(l == c)
	if l == c {
		n = V
		goto c
	}
	if l != 0 {
		U = l
		goto s
	}
	n = V
c:
	W = n
t:
	if W != 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, _consts[26]))
	B = au
	goto f
i:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto v
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if g == d {
		c = d
		w = t
		goto g
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ai&1 != 0 {
		goto w
	}
	L = g
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(h == d)
	if h == d {
		i = N
		goto d
	}
	if h != 0 {
		L = h
		goto x
	}
	i = N
d:
	O = i
y:
	if O == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, _consts[26]))
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	c = al
	w = am
g:
	j = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an != 8 {
		B = c
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
		C = x
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if k != c {
		goto q
	}
	C = x
	goto b
z:
	ao = *(*int32)(unsafe.Add(a, _consts[26]))
	y = ao
	goto j
v:
	c = 0
	w = t
	goto g
w:
	H = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if H == 0 {
		goto A
	}
	I = H + 1
	u = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = I - 1
	J = 0
	K = base.B2i32(v != J)
	if v == J {
		i = K
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+u)))
	if ak != d {
		I = v
		u = u + 4
		goto B
	}
	i = K
	goto d
A:
	O = 0
	goto y
k:
	o = 18
	p = f
	q = P
	r = e
	s = 9
	goto a
r:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if Q == 0 {
		goto C
	}
	R = Q + 1
	z = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = R - 1
	S = 0
	T = base.B2i32(A != S)
	if A == S {
		n = T
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)+288))
	as = *(*int32)(unsafe.Add(a, uint32(ar+z)))
	if as != c {
		R = A
		z = z + 4
		goto D
	}
	n = T
	goto c
C:
	W = 0
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	C = at
	goto b
p:
	o = 18
	p = j
	q = X
	r = 0
	s = 9
	goto a
n:
	if ad&1 == 0 {
		F = -1
		goto e
	}
	m.StepsLeft = b - 1
	ay = Fn996(m, E, D)
	a = m.M
	b = m.StepsLeft
	ae = ay
	goto o
}
func Fn1229(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, o, p, q, r, d, s, t, f, u, v, w, g, x, y int32
	var z, h, A, e, B, C, i, D, E, F, j, G, H, k, I, J int32
	var l, K int32
	var L float32
	_ = I
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	q = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	d = 9194448
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	s = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = s
	f = c + 16
	u = *(*int32)(unsafe.Add(b, uint32(d+4)))
	m.StepsLeft = a - 1
	Fn723(m, f, 8408200, 3, base.B2i32(u != 0))
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*float32)(unsafe.Add(b, uint32(d+8)))
	m.StepsLeft = a - 1
	Fn721(m, f, 8422206, 6, base.I32_trunc_sat_f32_s(L))
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(d+12)))
	if g != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn722(m, c+16, 8576334, 11)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	A = Fn10596(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4501(m, z, h, A)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)))
	G = *(*int32)(unsafe.Add(b, uint32(e)+4))
	H = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	k = j
g:
	m.StepsLeft = a - 1
	I = Fn4551(m, k, c+16)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = d + 16
	K = *(*int32)(unsafe.Add(b, uint32(l)))
	if K != 0 {
		d = l
		goto c
	}
h:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn726(m, f, 8576334, 11, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	B = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(c))) = B
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	D = Fn10596(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn728(m, l1, i, D, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	k = F
	goto g
}
func Fn1255(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, A, c, g, q, B, h, C, D, r, s, E, i, F, j, G int32
	var t, u, v, H, d, k, I, J, w, K, L, x, y, z, l, n int32
	var o, p, N, f, O, P int32
	_ = O
	e = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-4) <= 4294967292 {
		goto f
	}
	h = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto g
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn689(m, h, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if s != 0 {
		i = s
		goto c
	}
	x = h
	y = r
	z = 4
h:
	l = 9
	n = z
	o = x
	p = y
d:
	m.StepsLeft = b - 1
	Fn672(m, l, p, 0, n, o)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 16
	m.StepsLeft = b - 1
	O = Fn1360(m, base.B2i32(f == 0), c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
f:
	q = 1
	m.StepsLeft = b - 1
	Fn671(m, q, 3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		l = q
		n = e
		o = e
		p = e
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = 1
	if g == j {
		f = j
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch G - 2 {
	case 0:
		goto j
	case 1:
		d = j
		goto e
	default:
	}
	t = 2
	u = l0 - -64
	m.StepsLeft = b - 1
	v = Fn693(m, u, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if v == 2 {
		goto k
	}
	d = base.B2i32(v != 0)
e:
	if g != 3 {
		f = d
		goto b
	}
	k = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == 4 {
		goto l
	}
	w = 3
	m.StepsLeft = b - 1
	K = Fn696(m, k, c+8, w)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		f = d
		goto b
	}
	x = k
	y = w
	z = 0
	goto h
g:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	i = D
	goto c
j:
	d = 0
	goto e
k:
	l = 9
	n = 2
	o = u
	p = t
	goto d
l:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	f = d
	goto b
}
func Fn1401(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8593894
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn1396(m, 2, c)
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
	H = Fn880(m, o, 128, 8457746, c+32)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8589329
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = o
	m.StepsLeft = a - 1
	Fn1396(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l0
	r = *(*int32)(unsafe.Add(b, _consts[27]))
	if r != 0 {
		goto h
	}
	l = 8664086
i:
	m.StepsLeft = a - 1
	Fn1392(m, l, c+48)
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
	y = *(*int32)(unsafe.Add(b, _consts[27]))
	if y == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	B = Fn10596(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	C = Fn1306(m, i, B)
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
	l = 8723127
	goto i
a:
	m.StepsLeft = a
	return
c:
	E = *(*int32)(unsafe.Add(b, _consts[27]))
	if E != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn1306(m, 8747036, 11)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = a - 1
	w = Fn1306(m, 8723887, 2)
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
	Fn1405(m, i, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, r, s, t, u, e, v, f, w, x, g, y int32
	var h, c, z, i, A, d, B int32
	var j, k float64
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if l != 5 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(j, j) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8634523, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if o != 5 {
		goto d
	}
	k = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(k, k) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn679(m, 3, 8634523, 0)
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
	m.StepsLeft = b - 1
	q = Fn4702(m, l3, l2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto f
	}
	m.StepsLeft = b - 1
	t = Fn4702(m, l3, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn4702(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if i&65280 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
b:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8687612, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	m.StepsLeft = b
	return
g:
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if f&65280 == 0 {
		goto b
	}
	d = e
	goto e
h:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if h&65280 == 0 {
		goto b
	}
	d = g
	goto e
}
func Fn1479(m *base.Module, l0 int32, l1 int32) {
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
	L = Fn699(m, H, ad)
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
	Fn672(m, ag, ae, 0, ah, af)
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
	Fn671(m, ab, ab)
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
func Fn1616(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, A, c, o, B, e, C, D, p, q, E, r, f, F, G, s int32
	var H, I, g, t, J, K, h, u, v, L, N, i, j, k, w, x int32
	var y, z, O, P, l, n, Q, R int32
	d = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o&-2 != 2 {
		goto g
	}
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto h
	}
	p = 1
	m.StepsLeft = b - 1
	q = Fn689(m, e, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q != 0 {
		r = q
		goto c
	}
	i = e
	j = p
	k = 4
d:
	w = k
	x = i
	y = j
	z = 9
i:
	m.StepsLeft = b - 1
	Fn672(m, z, y, 0, w, x)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1617(m, l1, r, Q, n, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto j
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = P
	n = 0
	goto b
g:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		w = 0
		x = d
		y = d
		z = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
c:
	f = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto l
	}
	s = 2
	m.StepsLeft = b - 1
	H = Fn696(m, f, c+8, s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto e
	}
	i = f
	j = s
	k = 0
	goto d
h:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	r = D
	goto c
e:
	if o == 2 {
		goto m
	}
	g = l0 + 80
	t = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch J - t {
	case 0:
		h = 0
		u = t
		goto f
	default:
	case 3:
		goto n
	}
	v = 3
	m.StepsLeft = b - 1
	L = Fn696(m, g, c+12, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto k
	}
	i = g
	j = v
	k = 1
	goto d
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	goto e
m:
	l = 0
	n = 1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	l = h
	n = u
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	h = K
	u = 0
	goto f
}
func Fn1617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	v = *(*int32)(unsafe.Add(a, _consts[28]))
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
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[29])))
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
	f = Fn4981(m, b, 1, 24)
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
	A = *(*int32)(unsafe.Add(a, _consts[28]))
	g = A
	goto d
j:
	u = 6
	goto k
}
func Fn1619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	k = Fn702(m, e, 1)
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
	Fn677(m, 1, 4, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	q = e
i:
	m.StepsLeft = b - 1
	Fn4647(m, q)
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
	B = Fn697(m, l2, c+12, 2)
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
	Fn677(m, 2, 0, l2)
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
	G = Fn697(m, l3, c+8, 3)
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
	Fn1617(m, l0, h, J, p, o)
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
	Fn677(m, 3, 1, l3)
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
func Fn1676(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn689(m, g, p)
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
	Fn672(m, s, t, 0, u, r)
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
	e = Fn4981(m, v, 2, 24)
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
	d = Fn4983(m, e, 1, c, 24)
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
	Fn671(m, o, o)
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
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	B = *(*int32)(unsafe.Add(b, _consts[25]))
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
	J = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a - 1
	Fn4470(m, J, 8431303, c)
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
	G = *(*int32)(unsafe.Add(b, _consts[25]))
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
func Fn1915(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	L = Fn5011(m, l0, n, 0)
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
func Fn1927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = 8477598
	s = 0
	G = int32(*(*int8)(unsafe.Add(b, _consts[31])))
	m.StepsLeft = a - 1
	H = Fn10582(m, 8608688, G, 4)
	b = m.M
	a = m.StepsLeft
	if H == s {
		goto e
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[31])))
	I = base.B2i32(e == 114)
	if e == 114 {
		goto f
	}
	t = 268435456
g:
	m.StepsLeft = a - 1
	J = Fn10587(m, i, 43)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		goto h
	}
	j = t
i:
	m.StepsLeft = a - 1
	K = Fn10587(m, i, 120)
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
	v = Fn10440(m, l0, n+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	w = -1
	if v == w {
		goto p
	}
	N = *(*int32)(unsafe.Add(b, _consts[32]))
	m.StepsLeft = a - 1
	O = Fn10436(m, v, N, u|base.B2i32(e == 97))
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
	x = Fn10536(m, f, i)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		o = x
		goto d
	}
	m.StepsLeft = a - 1
	P = Fn10426(m, f)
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
	Fn546(m, c+72, p, l0)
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
	U = Fn4956(m)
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
	Fn4504(m, q, 0, y, l2)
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
	Z = Fn4970(m, 131072)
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
	Fn4504(m, B, 8, A, l2)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn1436(m, c+72, l2, 1, 637, c+16)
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
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4563(m, B)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn555(m, c+72)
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
	*(*int32)(unsafe.Add(b, _consts[33])) = 28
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
	*(*int32)(unsafe.Add(b, _consts[33])) = 44
	f = w
	goto q
s:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn4464(m, 32, 8529488, c)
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
	S = Fn4928(m, 44)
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
	X = Fn4928(m, 131072)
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
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn1969(m *base.Module, l0 int32, l1 int32) {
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
	Fn672(m, k, n, 0, j, l)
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
	B = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	o = Fn84(m, A, 8565394, B)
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
	d = Fn1376(m, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[35]))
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
	H = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	I = Fn718(m, l1, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	m.StepsLeft = b - 1
	Fn785(m, K, q, 8423076, 6, c)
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
	Fn792(m, O, s, P, Q)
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
	Fn789(m, S, t, 8502193, 7, T)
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
	Fn789(m, V, u, 8518801, 10, W)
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
	Fn671(m, f, f)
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
func Fn2098(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 731
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 730
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 12
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = n
	m.StepsLeft = c - 1
	h = Fn2078(m, n, a, -1, a+24, a+28)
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
	A = Fn2079(m, a, j-d-4)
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
func Fn2137(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, A, f, j, k, B, l, n, o, C, g, D, E, F, G, H int32
	var p, q, r, s, t, u, v, w, I, h, x, J, i, K, L, c int32
	var d, N, y, O, z int32
	e = 0
	A = m.G0
	f = A - 4112
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(j) {
		goto f
	}
	if j == 0 {
		h = e
		goto b
	}
	n = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o != 9 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[37]))
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if C != D {
		goto h
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = G
b:
	m.StepsLeft = b - 1
	x = Fn2132(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	i = f + 15
	m.StepsLeft = b - 1
	K = Fn3159(m, x, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto j
	}
	z = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
c:
	m.G0 = f + 4112
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn672(m, t, v, 0, w, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
f:
	k = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		l = 0
		t = k
		u = l
		v = e
		w = l
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = 1
	q = *(*int32)(unsafe.Add(a, _consts[25]))
	if q != 0 {
		goto l
	}
	r = 9
m:
	if q != 0 {
		goto n
	}
	s = 15
o:
	t = r
	u = n
	v = p
	w = s
	goto d
g:
	if o != 1 {
		goto e
	}
	h = e
	goto b
p:
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
h:
	E = *(*int32)(unsafe.Add(a, _consts[38]))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if E != F {
		goto p
	}
	goto i
l:
	r = p
	goto m
n:
	s = 0
	goto o
j:
	m.StepsLeft = b - 1
	c = Fn10596(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	y = d + 16
	if c != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+y))) = uint8(O)
	z = 262
	goto k
q:
	base.MemoryCopy(m, y, i, c)
	goto r
}
func Fn2170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	c = Fn4954(m)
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
	J = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = t
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	v = Fn3207(m, u, c, d+16, h, h)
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
	Fn4930(m, c)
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
	F = Fn4667(m, k)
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
	Fn4647(m, k)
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
	Fn3058(m, l0, 0, 2, 1, 39, 8718847, d)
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
	Fn4647(m, d+16)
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
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[41]))) = uint8(p)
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
func Fn2216(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	F = Fn2242(m, l0, E, c)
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
	I = Fn2244(m, l0, c, l2)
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
	Fn2246(m, l0)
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
	t = Fn2242(m, l0, s, c)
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
	d = Fn2241(m, l0, h, l2)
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
	x = Fn2242(m, l0, h, d)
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
	i = Fn2243(m, l0, d, l2)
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
	B = Fn2244(m, l0, i, l2)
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
	l = Fn2242(m, l0, k, c)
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
	g = Fn2239(m, l0, c, l2)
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
	Fn2246(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn2270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn2249(m, h, l0, l0+l1)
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
	w = Fn2226(m, c+92)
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
	D = Fn2283(m, d, g-d)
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
	F = *(*int32)(unsafe.Add(b, _consts[42]))
	m.StepsLeft = a - 1
	G = Fn506(m, F, 8560471, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn2250(m, c+92)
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
	J = *(*int32)(unsafe.Add(b, _consts[43]))
	m.StepsLeft = a - 1
	K = Fn506(m, J, 8637502, 0)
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
	o = Fn2281(m)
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
	q = *(*int32)(unsafe.Add(b, _consts[42]))
	m.StepsLeft = a - 1
	r = Fn506(m, q, 8591364, 0)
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
	t = Fn2282(m, e, f, l2, l4)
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
	Fn2250(m, f)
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
	y = Fn2281(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y|l4 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[43]))
	m.StepsLeft = a - 1
	B = Fn506(m, A, 8637502, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = a - 1
	j = Fn2284(m)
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
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = 12256704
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
	e = 12171360
	f = -128024
	goto b
m:
	e = 12104128
	f = -334
	goto b
n:
	e = 12106016
	f = -16422
	goto b
i:
	e = 12174384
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
func Fn2525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn2642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = 8762000
	j = 0
d:
	m.StepsLeft = b - 1
	Fn2586(m)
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
	p = Fn2594(m, l0, l, n, o, 12, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 12710536 {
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
	Fn2591(m, c+24, E)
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
	i = 8762000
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
	Fn2587(m)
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
	Fn2591(m, d, z)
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
	Fn2636(m, l2, 8404970)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = -1
	goto o
}
func Fn2848(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, i, y, p, z, A, j, B, C, D, E, q, r, s, t int32
	var d, F, G, H, u, v, I, k, l, J, w, e, f, g, h, K int32
	var L, x, c, N, O, P, Q, R, S int32
	_ = P
	n = 0
	o = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i) <= uint32(o) {
		goto f
	}
	p = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 9 {
		goto g
	}
h:
	q = 1
	r = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn672(m, e, f, 0, h, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != 0 {
		goto n
	}
	x = 0
o:
	m.StepsLeft = b - 1
	c = Fn2839(m, k+16, L, x, l, 2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c != 0 {
		goto p
	}
c:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn671(m, 2, -1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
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
	d = l0 - -64
	F = *(*int32)(unsafe.Add(a, uint32(j)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 6 {
		goto q
	}
	u = 2
	m.StepsLeft = b - 1
	v = Fn689(m, d, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if v != 0 {
		k = v
		goto e
	}
	e = 9
	f = u
	g = d
	h = 4
	goto b
g:
	A = *(*int32)(unsafe.Add(a, _consts[37]))
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if A == B {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[38]))
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C == D {
		goto d
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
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
	l = i - 2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if J&8 == 0 {
		goto m
	}
	if l != 0 {
		goto r
	}
	w = 2
s:
	e = 10
	f = w
	g = d
	h = 0
	goto b
q:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	k = H
	goto e
r:
	w = i
	goto s
n:
	x = l0 + 80
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	P = Fn3130(m, F, c+16, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2866(m *base.Module, l0 int32, l1 int32) {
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
	H = Fn10596(m, i)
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
	Fn672(m, j, l, 0, n, k)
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
	J = Fn1424(m, i)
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
	c = Fn10448(m, i, d+16, 4095)
	a = m.M
	b = m.StepsLeft
	if c == -1 {
		goto i
	}
	y = d + 16
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(y+c))) = uint8(Q)
	m.StepsLeft = b - 1
	e = Fn4978(m, c&-8+24)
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
	Fn671(m, p, p)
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
	r = Fn689(m, f, q)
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
	t = *(*int32)(unsafe.Add(a, _consts[33]))
	u = *(*int32)(unsafe.Add(a, _consts[44]))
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
	L = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[45]))))
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	O = Fn10499(m, L+11740984, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8461360, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	v = 29503808
	*(*int32)(unsafe.Add(a, _consts[44])) = v
	w = v
	goto m
n:
	x = t
	goto o
j:
	base.MemoryCopy(m, z, y, c)
	goto k
}
func Fn2867(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn4988(m, z, e)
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
	ac = Fn1424(m, c)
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
	af = Fn10672(m, z, d+16, 1)
	b = m.M
	a = m.StepsLeft
	if af == -1 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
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
	Fn672(m, l, k, 0, o, n)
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
	Fn671(m, s, s)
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
	R = Fn10596(m, g+w)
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
	u = Fn689(m, f, t)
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
	Fn684(m, 1)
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
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
o:
	F = *(*int32)(unsafe.Add(b, _consts[33]))
	G = *(*int32)(unsafe.Add(b, _consts[44]))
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
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(J<<1)+uint32(_consts[45]))))
	ah = *(*int32)(unsafe.Add(b, uint32(I)+20))
	m.StepsLeft = a - 1
	ai = Fn10499(m, ag+11740984, ah)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = ai
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8461360, d)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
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
	H = 29503808
	*(*int32)(unsafe.Add(b, _consts[44])) = H
	I = H
	goto t
u:
	J = F
	goto v
}
func Fn2904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	h = Fn4963(m)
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
	Fn3205(m, j, B, C, k, 6, b, k, k)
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
	Fn4930(m, G)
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
	d = Fn10596(m, l3)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	e = Fn4978(m, d&-8+24)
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
func Fn2918(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, j, z, k, l, A, B, d, C, D, E, F, n, o int32
	var p, q, e, r, G, s, t, H, I, f, g, h, i, J, K, u int32
	var L, N, O, v, P, Q, w int32
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 2 {
		goto f
	}
	l = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 9 {
		goto g
	}
h:
	n = 1
	o = *(*int32)(unsafe.Add(a, _consts[25]))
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
b:
	m.StepsLeft = b - 1
	Fn672(m, g, f, 0, i, h)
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
	if u <= 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	v = Fn3129(m, r, 5, O, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3053(m, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if v <= 0 {
		goto n
	}
	w = v
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	goto c
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = K
	goto d
f:
	j = 2
	m.StepsLeft = b - 1
	Fn671(m, j, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		k = 0
		f = k
		g = 1
		h = 0
		i = k
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	e = l0 - -64
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto q
	}
	t = 2
	m.StepsLeft = b - 1
	H = Fn696(m, e, c+12, t)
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
	B = *(*int32)(unsafe.Add(a, _consts[37]))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[38]))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == E {
		goto e
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	p = n
	goto j
k:
	q = 0
	goto l
q:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	u = s
	goto d
m:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8680676, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
n:
	w = -1
	goto o
}
func Fn2938(m *base.Module, l0 int32, l1 int32) {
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
	cA = Fn10596(m, j)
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
	Fn672(m, V, X, 0, Y, W)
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
	aF = Fn10588(m, j, aE)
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
	aH = Fn10588(m, j, aG)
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
	*(*int32)(unsafe.Add(a, _consts[33])) = 5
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
	A = Fn4978(m, q&16+24)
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
	Fn671(m, az, az)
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
	aB = Fn689(m, B, aA)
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
func Fn2967(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(b, _consts[46]))
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if B == 6 {
		goto g
	}
	t = 1
	m.StepsLeft = a - 1
	u = Fn689(m, f, t)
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
	Fn672(m, l, o, 0, k, n)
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
	Fn671(m, r, 2)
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
	h = Fn693(m, v, 2)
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
	P = Fn1317(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, _consts[46])) = 1
	d = e + 12
	j = 17
	m.StepsLeft = a - 1
	S = Fn324(m, 8416223, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = S
	m.StepsLeft = a - 1
	T = Fn324(m, 8419540, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = T
	m.StepsLeft = a - 1
	U = Fn324(m, 8509402, 14)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = U
	m.StepsLeft = a - 1
	V = Fn324(m, 8570549, j)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = V
	m.StepsLeft = a - 1
	W = Fn324(m, 8525304, 16)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = W
	m.StepsLeft = a - 1
	y = Fn4475(m, 8564345)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn652(m, g, d, y)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[46])) = s
	m.StepsLeft = a - 1
	aa = Fn1316(m, l1)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ac = Fn1315(m)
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
	*(*int32)(unsafe.Add(b, _consts[46])) = 1
	c = e + 12
	i = 17
	m.StepsLeft = a - 1
	G = Fn324(m, 8416223, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = G
	m.StepsLeft = a - 1
	H = Fn324(m, 8419540, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = H
	m.StepsLeft = a - 1
	I = Fn324(m, 8509402, 14)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = I
	m.StepsLeft = a - 1
	J = Fn324(m, 8570549, i)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = J
	m.StepsLeft = a - 1
	K = Fn324(m, 8525304, 16)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = K
	m.StepsLeft = a - 1
	w = Fn4475(m, 8564345)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn652(m, g, c, w)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, w)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[46])) = s
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
i:
	x = 0
	m.StepsLeft = a - 1
	Fn4470(m, x, 8471693, x)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2969(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn689(m, f, j)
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
	Fn672(m, l, o, 0, p, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	D = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	r = Fn4503(m, D, q)
	a = m.M
	b = m.StepsLeft
	if r == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(E)+20))
	F = *(*int32)(unsafe.Add(a, _consts[28]))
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
	Fn671(m, i, i)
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
	I = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[29])))
	w = I
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	G = *(*int32)(unsafe.Add(a, _consts[28]))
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
func Fn2978(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, t, u, v, j, k, l, w, n, o, p, q, x, y int32
	var r, e, f, c, z, A, B, C, D, E, s, F, d int32
	var G, H int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto d
	}
	if g == 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch v - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		e = 8678253
		goto c
	default:
	}
	j = 1
	k = l0 + 48
	m.StepsLeft = b - 1
	l = Fn693(m, k, j)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l != 2 {
		goto h
	}
	n = k
	o = 9
	p = 3
	q = j
i:
	m.StepsLeft = b - 1
	Fn672(m, o, q, 0, p, n)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	m.StepsLeft = b
	return
c:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	m.StepsLeft = b - 1
	c = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(A)
	G = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	H = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H
	B = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(B)
	m.StepsLeft = b - 1
	Fn320(m, c, e)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		d = f
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	s = E - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		d = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = f
	goto b
h:
	if l != 0 {
		goto j
	}
	r = 8680755
k:
	e = r
	goto c
g:
	e = 8680755
	goto c
f:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	d = y
	goto b
d:
	h = 1
	i = 0
	m.StepsLeft = b - 1
	Fn671(m, i, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		n = 0
		o = h
		p = i
		q = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	d = u
	goto b
j:
	r = 8678253
	goto k
}
func Fn3028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, i, o, v, d, k, p, w, j, x, y, z, e, l, q int32
	var A, r, f, g, B, C, D, s, E, F, t, G, H, I, J, K int32
	var L, N, O, P, Q, R, h, S, n, T int32
	u = m.G0
	c = u - 272
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 0 <= o {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	L = Fn10557(m, l1, l2, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	R = int32(uint32(P)>>4)&1<<3&8 | Q&65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(R)
	h = L
b:
	S = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if S == 1 {
		goto g
	}
c:
	m.G0 = c + 272
	m.StepsLeft = b
	return h
f:
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	k = Fn10429(m, o, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = w
i:
	m.G0 = d + 16
	if j != -1 {
		f = j
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[33]))
	if x != 27 {
		f = j
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	z = m.G0
	e = z - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	m.StepsLeft = b - 1
	l = Fn10429(m, y, e+8, 1, e+4)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = A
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
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	J = I | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(J)
	h = 0
	goto b
h:
	if k == 76 {
		goto m
	}
	p = k
n:
	*(*int32)(unsafe.Add(a, _consts[33])) = p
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
	*(*int32)(unsafe.Add(a, _consts[33])) = q
	r = -1
	goto k
o:
	q = 8
	goto p
l:
	g = *(*int32)(unsafe.Add(a, _consts[33]))
	if g == 6 {
		h = 0
		goto b
	}
	if g == 27 {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if B&1 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	C = Fn824(m, g, c+16, 256)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	s = 0
	m.StepsLeft = b - 1
	Fn3058(m, l0, s, 8, s, 3, 8457911, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[33]))
	t = F
r:
	if t == 8 {
		goto e
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	H = G | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(H)
e:
	h = f
	goto b
q:
	t = g
	goto r
a:
	m.StepsLeft = b
	return 0
g:
	n = 0
	m.StepsLeft = b - 1
	Fn2994(m, n, n, n)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ag = Fn10582(m, 8608688, t, 4)
	a = m.M
	b = m.StepsLeft
	if ag == I {
		goto A
	}
	J = 0
	m.StepsLeft = b - 1
	c = Fn10607(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == J {
		j = J
		goto d
	}
	K = 0
	base.MemoryFill(m, c, K, int32(112))
	m.StepsLeft = b - 1
	ah = Fn10587(m, f, 43)
	a = m.M
	b = m.StepsLeft
	if ah == K {
		goto B
	}
	v = I
C:
	m.StepsLeft = b - 1
	ai = Fn10587(m, f, 101)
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
	am = Fn10445(m, i)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
e:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 6085
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 6086
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 6087
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 6088
	m.StepsLeft = b - 1
	an = Fn10562(m, c)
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
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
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
	aj = Fn10411(m, i, 2, h+16)
	a = m.M
	b = m.StepsLeft
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	L = ak
	goto E
F:
	N = 0
	m.StepsLeft = b - 1
	O = Fn10411(m, i, 3, N)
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
	al = Fn10411(m, i, 4, h)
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
	*(*int32)(unsafe.Add(a, _consts[33])) = 8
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
	*(*int32)(unsafe.Add(a, _consts[33])) = 8
	X = -1
	goto Q
l:
	m.StepsLeft = b - 1
	aq = Fn10546(m, Y)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar == 0 {
		goto m
	}
	m.StepsLeft = b
	return 0
}
func Fn3049(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, d, p, q, r, g, s, e, t, h, f, u, v int32
	var w, x, i, y, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T int32
	_, _ = q, R
	l = m.G0
	c = l - 32
	m.G0 = c
	m.StepsLeft = b - 1
	n = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	d = l1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d != 0 {
		goto c
	}
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	q = Fn718(m, c, p)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(g-1) <= 77 {
		goto d
	}
	e = 0
e:
	t = *(*int32)(unsafe.Add(a, _consts[53]))
	if e != 0 {
		goto f
	}
	h = 8605830
g:
	m.StepsLeft = b - 1
	f = Fn269(m, t, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	w = *(*int32)(unsafe.Add(a, _consts[52]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = c + 16
	m.StepsLeft = b - 1
	Fn785(m, w, x, 8564371, 4, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[52]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn790(m, A, B, 8561255, 7, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[52]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto h
	}
	k = 8762000
i:
	m.StepsLeft = b - 1
	Fn791(m, E, F, 8553925, 11, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[52]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn789(m, H, I, 8390814, 8, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[52]))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	m.StepsLeft = b - 1
	Fn788(m, L, N, 8524101, 11, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	R = Fn4552(m, Q, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d = T
	goto b
d:
	s = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[54])))
	e = s
	goto e
f:
	h = e
	goto g
h:
	k = j
	goto i
}
func Fn3088(m *base.Module, l0 int32, l1 int32) {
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
	Fn672(m, f, h, 0, i, g)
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
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = 0
	A = u + 16
	m.StepsLeft = a - 1
	n = Fn3155(m, A, c, c)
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
	Fn3051(m, j)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	y = *(*int32)(unsafe.Add(b, _consts[55]))
	if y != 0 {
		j = y
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn3163(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[55])) = z
	j = z
	goto c
j:
	K = *(*int32)(unsafe.Add(b, _consts[56]))
	m.StepsLeft = a - 1
	L = Fn85(m, v, 8403716, K)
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
	Fn671(m, p, 2)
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
	I = Fn10596(m, e+t)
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
	r = Fn689(m, d, q)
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
func Fn3101(m *base.Module, l0 int32, l1 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn672(m, g, f, 0, i, h)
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
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	j = Fn3127(m, s, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3053(m, s)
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
	Fn671(m, k, k)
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
	H = Fn696(m, e, c+12, u)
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
	B = *(*int32)(unsafe.Add(a, _consts[37]))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[38]))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == E {
		goto e
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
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
	Fn679(m, 2, 8680676, 0)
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
func Fn3123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn1375(m, l0, l1, l2, u, u)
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
	Fn1378(m, e)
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
	aa = Fn3131(m, l0, Y, Z)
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
	Fn1378(m, d)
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
func Fn3144(m *base.Module, l0 int32) int32 {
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
	D = Fn3129(m, l0, 9, r, r)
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
	H = Fn3129(m, l0, 9, 1, c)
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
	L = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[57])))
	n = L
	e = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, _consts[58]))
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
	o = Fn1306(m, e+l, v)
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
	j = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[57])))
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
	P = Fn3139(m, l0, p, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn3129(m, l0, 9, 2, 0)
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
	g = Fn3126(m, l0, d, 8192)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if g <= 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(b, _consts[58]))
	if U != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	V = Fn1306(m, d, g)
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
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[57]))) = J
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
func Fn3273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v = Fn3272(m, u, c, l3)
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
	Fn4646(m, C)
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
	Fn4630(m, f)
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
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
j:
	m.StepsLeft = b - 1
	Fn4646(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3337(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn4694(m, l0+H, i, s)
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
	d = Fn4978(m, k&-8+24)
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
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 12715888
	goto d
}
func Fn3341(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn4694(m, l0+H, s, i)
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
	d = Fn4978(m, k&-8+24)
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
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 12715888
	goto d
}
func Fn3379(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn4708(m, h, j)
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
	Fn4646(m, C)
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
	Fn4646(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[25]))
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if N != 1 {
		t = r
		goto e
	}
	u = r
k:
	m.StepsLeft = b - 1
	P = Fn3293(m, l0, u)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
func Fn3381(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3270(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 12715888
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
	y = Fn4708(m, d, l)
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
	Fn4646(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[25]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if I != 1 {
		t = r
		goto e
	}
	u = r
l:
	m.StepsLeft = b - 1
	K = Fn3293(m, l0, u)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
func Fn3385(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn4708(m, h, j)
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
	Fn4646(m, C)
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
	Fn4646(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[25]))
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if N != 1 {
		t = r
		goto e
	}
	u = r
k:
	m.StepsLeft = b - 1
	P = Fn3293(m, l0, u)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
func Fn3387(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3270(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 12715888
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
	y = Fn4708(m, d, l)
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
	Fn4646(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[25]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if I != 1 {
		t = r
		goto e
	}
	u = r
l:
	m.StepsLeft = b - 1
	K = Fn3293(m, l0, u)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
func Fn3398(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn3390(m, l0, l1, d, c)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3293(m, l0, u)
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
	K = Fn4733(m, e, f)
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
func Fn3399(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn3390(m, l0, l1, d, c)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3293(m, l0, u)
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
	I = Fn4733(m, e, f)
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
func Fn3404(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn3390(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3293(m, l0, u)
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
	L = Fn4733(m, e, f)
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
func Fn3405(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = Fn3390(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3293(m, l0, u)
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
	J = Fn4733(m, e, f)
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
func Fn3415(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn3407(m, l0, l1, d, c)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3293(m, l0, u)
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
	K = Fn4733(m, e, f)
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
func Fn3416(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn3407(m, l0, l1, d, c)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if N != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	O = Fn3293(m, l0, u)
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
	I = Fn4733(m, e, f)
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
func Fn3421(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn3407(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3293(m, l0, u)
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
	L = Fn4733(m, e, f)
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
func Fn3422(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = Fn3407(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3293(m, l0, u)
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
	J = Fn4733(m, e, f)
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
func Fn3424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn4702(m, c, d)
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
	Fn4646(m, y)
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
	Fn4646(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[25]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn3293(m, l0, p)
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
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 12715888
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 12715888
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
func Fn3435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn4702(m, c, d)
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
	Fn4646(m, y)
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
	Fn4646(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[25]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn3293(m, l0, p)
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
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 12715888
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 12715888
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
func Fn3454(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4630(m, e)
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
	j = Fn3273(m, d, g, 2, int32(uint32(C)>>31), c+12)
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
	Fn4646(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3504(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3270(m, j, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	f = 12715888
	n = A
g:
	if n&255 == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn4668(m, f)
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
	Fn4930(m, c)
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
func Fn3521(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3520(m, g, l, l1, l0)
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
	Fn4646(m, N)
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
	Fn4646(m, S)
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
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[61])))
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
func Fn3531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aa = Fn3266(m, l0, f, d, l2)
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
	aj = Fn10583(m, p+16, c+16, K)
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
	ak = Fn3255(m, l0, c)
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
	ae = Fn4485(m, c)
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
	au = Fn3253(m, l0, C)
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
func Fn3540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[25]))
	if p != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[61])))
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
	Fn4647(m, c)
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
	Fn4630(m, l0)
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
	Fn4630(m, l0)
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
	Fn4369(m, l0)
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
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	u = Fn4353(m, l1, l2)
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
	Fn4721(m, d)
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
	Fn4352(m, f, 0, l2, l3)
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
	Fn4354(m, l1, d, 0, l2, l3)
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
	Fn4719(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = d
	goto a
}
func Fn3606(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[25]))
	if E != 0 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if G != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	H = Fn3293(m, l0, l)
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	if u == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4686(m, c)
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
	Fn4663(m, 18)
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
func Fn3609(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[25]))
	if E != 0 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if G != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	H = Fn3293(m, l0, l)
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	if u == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4686(m, c)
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
	Fn4663(m, 18)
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
func Fn3625(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4954(m)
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
	Fn4464(m, 8, 8567094, j)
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
	Fn4974(m, f)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = l1
	goto a
}
func Fn3647(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4978(m, e&-8+24)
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
	Fn4930(m, c)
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
func Fn3675(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4954(m)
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
	Fn3264(m, l0)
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
func Fn3676(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn3289(m, l0+4, w, e+12, x+y)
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
	d = Fn4954(m)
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
	Fn4646(m, Q)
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
	Fn4646(m, D)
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
func Fn3683(m *base.Module, l0 int32, l1 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, _consts[62]))
	z = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(au-z) < uint32(y) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = z + y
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
	C = *(*int32)(unsafe.Add(a, _consts[64]))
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
	ae = Fn10583(m, i+16, e+16, H)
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
	K = *(*int32)(unsafe.Add(a, _consts[64]))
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
	ai = Fn10583(m, k+16, f+16, P)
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
	aj = Fn3653(m, l0, l1)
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
	Fn3282(m, g)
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
	am = *(*int32)(unsafe.Add(a, _consts[65]))
	an = *(*int32)(unsafe.Add(a, uint32(am+x)))
	T = an
	goto u
l:
	at = *(*int32)(unsafe.Add(a, uint32(d)+60))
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	av = Fn3225(m, y)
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
func Fn3993(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+n*20)+11)))
	if w&2 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3259(m, f, j)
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
	e = Fn4954(m)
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
	Fn4646(m, H)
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
func Fn3994(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3270(m, i, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 12715888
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+p*20)+11)))
	if x&2 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3259(m, f, l)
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
	e = Fn4954(m)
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
func Fn4033(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4668(m, f)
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
	Fn4646(m, P)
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
	Fn4029(m, e, h, c, l1, l0)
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
	Fn4930(m, d)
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
	Fn3602(m, i, o, l1, l0)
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
func Fn4034(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, t, c, l, n, o, u, v, e, p, f, w, g, x, y, z int32
	var h, d, A, B, i, C, D, E, F, j, G, q, r, H, I, J int32
	var K, s, L, N int32
	k = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == k {
		goto e
	}
	e = n
	p = o
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p&255 == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	g = Fn4668(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g != 0 {
		h = g
		d = g
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y&6 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = 0
b:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return N + 28
e:
	m.StepsLeft = b - 1
	Fn3270(m, l, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		v = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
		e = 12715888
		p = v
		goto f
	}
a:
	m.StepsLeft = b
	return 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(f)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	m.StepsLeft = b - 1
	i = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, 2, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4029(m, f, h, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	s = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	h = w
	d = 0
	goto d
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if D == 15 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto j
	}
	r = 0
k:
	m.StepsLeft = b - 1
	Fn3602(m, i, r, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if E == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 1
	goto c
j:
	G = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if G&33554431 != 0 {
		goto l
	}
	q = 0
m:
	r = q
	goto k
l:
	q = j
	goto m
}
func Fn4051(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, F, n, G, H, I, o, p, J, K, h, L, N, O, c, P int32
	var e, Q, q, r, i, j, s, t, R, S, u, f, v, g, w, d int32
	var T, k, U, x, V, y, W, X, Y, Z, z, aa, A, B, ab, C int32
	var ac, D, E, ad, ae int32
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if G != 8 {
		d = l
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int32)(unsafe.Add(a, uint32(H+I)))
	if o == 0 {
		goto f
	}
	c = o
g:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if c == e {
		goto h
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Q&1 != 0 {
		goto i
	}
	u = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(f == c)
	if f == c {
		g = v
		goto b
	}
	if f != 0 {
		u = f
		goto j
	}
	g = v
b:
	w = g
k:
	d = w
a:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if U == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[25]))
	if Y != 0 {
		goto l
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if z != 18 {
		goto m
	}
	if d != 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if ab != 1 {
		D = B
		goto e
	}
	E = B
o:
	m.StepsLeft = b - 1
	ad = Fn3293(m, l0, E)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	m.StepsLeft = b
	return ad
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	h = Fn3209(m, J, K, 128)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if h == 0 {
		d = l
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(N+O))) = h
	c = h
	goto g
c:
	m.StepsLeft = b
	return 0
h:
	d = 1
	goto a
i:
	q = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if q == 0 {
		goto p
	}
	r = q + 1
	i = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = r - 1
	s = 0
	t = base.B2i32(j != s)
	if j == s {
		g = t
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+288))
	S = *(*int32)(unsafe.Add(a, uint32(R+i)))
	if S != c {
		r = j
		i = i + 4
		goto q
	}
	g = t
	goto b
p:
	w = 0
	goto k
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Z
e:
	m.StepsLeft = b
	return D
r:
	if d == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if ac == 1 {
		E = C
		goto o
	}
	D = C
	goto e
m:
	if z == 34 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto t
	}
	A = 2
u:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = A
	m.StepsLeft = b
	return l1 + 28
t:
	A = 3
	goto u
n:
	m.StepsLeft = b
	return l1 + 56
s:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4061(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn193(m, l0+E, r, F, j, f)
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
	N = Fn415(m, 12717292, d+12)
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
func Fn4075(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn4668(m, e)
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
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	d = base.B2i32(C == n)
g:
	H = *(*int32)(unsafe.Add(a, _consts[25]))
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
	K = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if K != 1 {
		t = r
		goto c
	}
	u = r
l:
	m.StepsLeft = b - 1
	N = Fn3293(m, l0, u)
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
	Fn3270(m, g, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
		e = 12715888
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
	L = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
func Fn4106(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, p, q, r, s, t, u, v, g, w, x, d, e, y int32
	var h, z, A, f, B, i, C, j, D, E, F, k, G, H, I, l int32
	var J int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if n&2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+56)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+72)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if t&16 != 0 {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + v
	J = *(*int64)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = J
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + x
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	if h&65280 != 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if B == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4646(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if F != 4 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+72))
	G = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if k <= G {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = k
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
d:
	m.StepsLeft = b - 1
	o = Fn4101(m, l0, l1)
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
	m.StepsLeft = b - 1
	Fn4464(m, 8, 8567243, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + I
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	goto j
}
func Fn4108(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4647(m, c+56)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+72)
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
	r = Fn4101(m, l0, l1)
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
	Fn4464(m, 8, 8567243, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	Fn3270(m, i, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	e = 12715888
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
func Fn4194(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, g, t, d, u, v, w, x, y, c, z, e, A, h, B, i int32
	var C, D, E, f, F, j, G, k, H, I, J, K, l, L, n, o int32
	var N, p, O, q, r, P, Q int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u == 7 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4190(m, d, g, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if A == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	i = B - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn4646(m, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if F == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	k = G - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4646(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	J = *(*int32)(unsafe.Add(a, _consts[25]))
	if J != 0 {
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if N != 1 {
		q = o
		goto d
	}
	r = o
j:
	m.StepsLeft = b - 1
	P = Fn3293(m, l0, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return P
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	w = Fn4189(m, v, g, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		c = w
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return K
d:
	m.StepsLeft = b
	return q
k:
	if c == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	O = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if O == 1 {
		r = p
		goto j
	}
	q = p
	goto d
h:
	if l == 34 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto m
	}
	n = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = n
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
func Fn4339(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3760(m, p, f, l1, l0)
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
	Fn3756(m, j, f, 14, l1, l0)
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
	Fn3254(m, c)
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
func Fn4348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, d, n, o, c, p, e, q, g, h, r, s, t, u, i int32
	var f, j, v, b int32
	if l0&65536 != 0 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
		l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[66])))
		d = l
	} else {
		d = 0
	}
	if l0&131072 != 0 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
		o = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[66])))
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
			q = *(*int32)(unsafe.Add(a, _consts[67]))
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
					t = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[66])))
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
								v = *(*int32)(unsafe.Add(a, _consts[67]))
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
func Fn4365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, _consts[25]))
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
	L = 12716212
	N = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = l1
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
	*(*int32)(unsafe.Add(a, _consts[68])) = N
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
	Fn4470(m, z, 8450848, z)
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
	ag = *(*int32)(unsafe.Add(a, _consts[25]))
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
	e = Fn4665(m, t)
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
	Fn4930(m, e)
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
func Fn4486(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, e, k, l, g, c, d, h, n, o, p, i, q, j, r int32
	f = m.G0
	e = l2 + 1
	if 32769 <= uint32(e) {
		goto b
	}
	g = f - (l2+16)&-16
	m.G0 = g
	c = g
c:
	d = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = l1 + d
	if uint32(h) < uint32(l1+l2) {
		goto e
	}
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(c+l2))) = uint8(p)
	m.StepsLeft = a - 1
	i = Fn4501(m, l0, c, l2)
	b = m.M
	a = m.StepsLeft
	if i != 0 {
		goto f
	}
	j = 0
g:
	if 32769 <= uint32(e) {
		goto h
	}
a:
	m.G0 = f
	m.StepsLeft = a
	return j
b:
	m.StepsLeft = a - 1
	k = Fn4978(m, e)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		c = k
		goto c
	}
i:
	m.StepsLeft = a
	return 0
e:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(b, uint32(c+d))) = uint8(o)
	d = d + 1
	goto d
f:
	q = *(*int32)(unsafe.Add(b, uint32(i)))
	j = q
	goto g
h:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	goto a
	goto a
}
func Fn4752(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = *(*int32)(unsafe.Add(d, uint32(l0<<2)+uint32(_consts[69])))
	b = h
c:
	i = *(*int32)(unsafe.Add(d, _consts[70]))
	*(*int32)(unsafe.Add(d, uint32(e)+4)) = b
	j = *(*int32)(unsafe.Add(d, uint32(l1<<2)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(d, uint32(e))) = j
	m.StepsLeft = c - 1
	k = Fn527(m, i, 0, 8457998, e)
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
	b = 8513858
	goto c
h:
	f = 4
	if l0 != f {
		a = f
		goto a
	}
	goto b
d:
	b = 8418801
	goto c
k:
	switch l0 {
	case 0, 3:
		a = 4096
		goto a
	case 1:
		b = 8571824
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
		b = 8571824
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
		b = 8571824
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
		b = 8571824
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
func Fn4897(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, o, p, f, g, q, r, s, t, c, u, v, w, x, y int32
	var z, h, A, B, C, i, D, E, F, e, G, j, H, I, J, k int32
	var l int32
	n = m.G0
	d = n - 48
	m.G0 = d
	m.StepsLeft = b - 1
	Fn4785(m, l1+8)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4785(m, l1+12)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if q != 64 {
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if r != 64 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if s != 6 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	c = Fn4794(m, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn4795(m, l0+8, c, t)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if B&64 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	i = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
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
b:
	m.StepsLeft = b - 1
	Fn4892(m, d+24, g, 512)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4814(m, d, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn4776(m, l0, 181, 0, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	switch l2 {
	case 0, 3:
		goto f
	default:
	}
g:
	m.StepsLeft = b - 1
	Fn4901(m, e, d+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	if I != 1 {
		goto h
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[72]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = l + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
c:
	m.G0 = d + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	h = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
f:
	j = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	goto g
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if J != 1 {
		goto c
	}
	goto d
	goto d
}
func Fn4909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, _consts[73]))
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, _consts[74]))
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
	I = Fn799(m, f+8, H+j)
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
	j = j + 20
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
	P = Fn4854(m, c+48)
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
	y = *(*int32)(unsafe.Add(a, _consts[72]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+64))
	o = 0
	m.StepsLeft = b - 1
	d = Fn4831(m, l0, (e-52)&255, o, o)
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
	B = Fn4778(m, c|8)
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
	Fn4814(m, f, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	L = Fn4778(m, c+32)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = L
	goto m
}
func Fn4930(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, p, q, r, g, s, f, t, h, d, u, i, j, k, e, l int32
	var v, n, w, o, x, y, z, A, B int32
	c = *(*int32)(unsafe.Add(b, _consts[75]))
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	if p != 0 {
		goto b
	}
	g = l0 & 2097151
	if g == 0 {
		goto c
	}
	f = l0 & -2097152
	t = *(*int32)(unsafe.Add(b, uint32(f)))
	if t != c {
		goto d
	}
	h = int32(uint32(g) >> 12)
	d = *(*int32)(unsafe.Add(b, uint32(f|h<<2)+432))
	if d < 0 {
		goto e
	}
	if uint32(d) <= 1073741823 {
		goto f
	}
	if l0&4095 != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	o = d & 1023
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = w - o<<12
	m.StepsLeft = a - 1
	Fn4944(m, c, f, h, o)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	m.StepsLeft = a
	return
b:
	q = *(*int32)(unsafe.Add(b, uint32(c)+212))
	m.StepsLeft = a - 1
	m.T0[q].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn4927(m, 8580814)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.StepsLeft = a - 1
	Fn4927(m, 8580814)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.StepsLeft = a - 1
	Fn4927(m, 8691954)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = a - 1
	Fn4927(m, 8580814)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l0 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4943(m, c, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
e:
	u = *(*int32)(unsafe.Add(b, uint32(c)+8))
	i = d << 2 & 124
	j = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = u - j
	k = i + c
	e = *(*int32)(unsafe.Add(b, uint32(k)+20))
	if l0 == e {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	l = l0 + j - 4
	v = *(*int32)(unsafe.Add(b, uint32(c)+16))
	n = 16711935
	*(*int32)(unsafe.Add(b, uint32(l))) = v ^ (l ^ (base.I32_rotr(e, int32(24))&n | base.I32_rotr(e&n, int32(8))))
	*(*int32)(unsafe.Add(b, uint32(k+20))) = l0
	m.StepsLeft = a
	return
}
func Fn4940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, g, c, z, A, B, l, n, o, p, h, i, q, r, s, j int32
	var d, t, u, v, e, f, w, C, x, y int32
	k = l1 << 2
	g = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[77])))
	m.StepsLeft = a - 1
	c = Fn4971(m, l0, g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		m.StepsLeft = a
		return 0
	}
	if c == 0 {
		A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		B = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[76])))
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
	d = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[76])))
	t = c + d
	*(*int32)(unsafe.Add(b, uint32(l0+j)+20)) = t
	u = *(*int32)(unsafe.Add(b, uint32(j)+uint32(_consts[78])))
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
func Fn5000(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, c, e, g, A, B, C, o, D, p, E, q, r, h, F int32
	var G, i, H, k, j, l, n, f, s, I, J, K, L, t, N, O int32
	var P, Q, u, R, S, T, U, V, v, W, w int32
	var x, y int64
	_ = T
	z = m.G0
	d = z - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, _consts[75]))
	if l0 != 0 {
		goto g
	}
	k = 0
	j = 0
h:
	if uint32(l1) <= uint32(j) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+148))
	n = *(*int32)(unsafe.Add(a, uint32(c)+140))
	f = l1 - j
	if base.B2i32(uint32(n) <= uint32(l))&base.B2i32(uint32(f) <= uint32(l-n)) == 0 {
		goto i
	}
j:
	x = *(*int64)(unsafe.Add(a, uint32(c)+240))
	if x == 0 {
		goto b
	}
	y = x - 1
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = y
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn4936(m, c, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		goto e
	}
b:
	if k != 0 {
		goto k
	}
f:
	m.StepsLeft = b - 1
	u = Fn4985(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	S = *(*int32)(unsafe.Add(a, uint32(c)+228))
	m.StepsLeft = b - 1
	T = Fn4550(m, S, int32(uint32(u)>>3), d+16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = V + (l1 - j)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	w = u
l:
	m.G0 = d + 32
	m.StepsLeft = b
	return w
e:
	w = 0
	goto l
m:
	m.StepsLeft = b - 1
	Fn4937(m, c, f)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+228))
	g = int32(uint32(l0) >> 3)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A&4 != 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = p + (E|g)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == -1 {
		goto c
	}
	h = r + p
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if g == F {
		goto p
	}
q:
	q = h + 12
	goto o
r:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	k = i
	j = H
	goto h
d:
	goto r
c:
	i = 0
	goto d
n:
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(B) <= uint32(g) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = C + g<<4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if D != 0 {
		i = o
		goto d
	}
	goto c
p:
	G = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if G == 0 {
		i = h
		goto d
	}
	goto q
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if base.B2i32(s&1 == 0)&base.B2i32(uint32(I-n) < uint32(f)) != 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, _consts[58]))
	if J != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	Fn4935(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	t = L
t:
	if t != 0 {
		goto e
	}
	goto j
s:
	t = s
	goto t
a:
	m.StepsLeft = b
	return 0
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)+228))
	m.StepsLeft = b - 1
	Fn4558(m, P, k)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5039(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = Fn5044(m, e, l1, b+280, b+80, b+240)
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
	E = Fn5044(m, l0, l1, b+280, b+80, b+240)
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
func Fn5068(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn5099(m, f, l1, k, k, A)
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
	j = Fn5099(m, v, l1, w, x, y)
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
func Fn5082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, o, c, p, g, q, r, s, t, i, h, k, u, e, v, w int32
	var l, x, y, n, z, A, B, C, j int32
	var d int64
	f = 0
	if base.B2i32(l3 == f)|(base.B2i32(l0 == f)|base.B2i32(l1 == f)) != 0 {
		j = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	c = m.T0[o].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	if l4 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	s = Fn5022(m, l3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	n = s
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	m.StepsLeft = b - 1
	z = Fn5080(m, l0, l1, l2, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto g
	}
	if l2 != 0 {
		j = l2
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = C
b:
	m.StepsLeft = b
	return j
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	g = 0
	m.StepsLeft = b - 1
	Fn5484(m, g, g, g, 14, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	i = Fn10596(m, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn10596(m, l3)
	a = m.M
	b = m.StepsLeft
	k = i + h
	u = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	e = m.T0[u].(func(*base.Module, int32) int32)(m, k+2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
k:
	l = e + h
	x = 124
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(x)
	if i != 0 {
		goto l
	}
m:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k+1))) = uint8(y)
	n = e
	goto f
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if r != 0 {
		goto h
	}
	goto e
i:
	m.StepsLeft = b - 1
	Fn5066(m, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
j:
	base.MemoryCopy(m, e, l3, h)
	goto k
l:
	base.MemoryCopy(m, l+1, l4, i)
	goto m
g:
	m.StepsLeft = b - 1
	Fn5066(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn5092(m *base.Module, l0 int32) {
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
	Fn5092(m, l0)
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
	t = 8582229
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	c = 0
	m.StepsLeft = b - 1
	F = Fn5494(m, c, c, c, c, c, 14, r, 3, c, t, s, c, j-s, 8735765, d)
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
	Fn5484(m, e, e, e, 14, e)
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
	Fn5094(m, l0)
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
	Fn5094(m, l0)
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
func Fn5144(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = 8609020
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
	Z = Fn5028(m, Y, 8609020)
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
	ac = Fn5028(m, ab, 8421909)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ae = Fn5028(m, ad, 8412904)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto k
	}
	g = c
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ag = Fn5028(m, af, 8401395)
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
	ak = Fn5028(m, aj, 8549171)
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
	i = 8762000
p:
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if an == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	ao = Fn5143(m, i, l1+8)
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
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[80]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[80]))))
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
	j = Fn10596(m, i)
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
func Fn5223(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, z, p, G, H, d, i, j, g, q, h, I, J, K, L int32
	var N, f, O, r, A, k, l, B, n, C, s, t, D, u, E, F int32
	var P, e, o, v, w, x, Q, R, S, T int32
	_, _ = K, S
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = *(*int32)(unsafe.Add(a, uint32(c)+32))
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 2 <= G {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = c
	i = p
	j = y
	g = z
	q = H - p
	h = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto g
	}
	k = d
	l = i
	B = q
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n != 32 {
		goto i
	}
j:
	s = g
	t = j + 1
k:
	D = h + 1
	if D < h {
		goto l
	}
	u = D
m:
	E = 1
	F = l + E
	P = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if P < 2 {
		d = k
		i = F
		j = t
		g = s
		q = B - E
		h = u
		goto f
	}
	e = k
	o = F
	v = t
	w = s
	x = u
b:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	if x < 9 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	if Q&64 != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 249 < R-o {
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if I&64 != 0 {
		f = d
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 249 < J-i {
		f = d
		goto d
	}
	m.StepsLeft = b - 1
	K = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = N
d:
	O = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = O - r
	if A == 0 {
		e = f
		o = r
		v = j
		w = g
		x = h
		goto b
	}
	k = f
	l = r
	B = A
	goto h
c:
	m.StepsLeft = b
	return
i:
	if n == 10 {
		goto n
	}
	if base.B2i32(n == 11)|base.B2i32(uint32((n-14)&255) < 251) != 0 {
		e = k
		o = l
		v = j
		w = g
		x = h
		goto b
	}
	goto j
n:
	C = 1
	s = g + C
	t = C
	goto k
l:
	u = 2147483647
	goto m
}
func Fn5268(m *base.Module, l0 int32) int32 {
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
	y = Fn5244(m, l0, 0)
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
func Fn5307(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, B, C, D, o, E, j, p, k, F, G, q, r, H, I int32
	var s, t, J, u, K, L, v, w, N, O, P, Q, R, S, T, U int32
	var V, W, X, x, y, Y, c, g, Z, z, aa, ab, A, ac, ad, i int32
	var ae, l, d, e, af, h, ag, ah, ai, aj, ak, al int32
	_, _, _, _, _, _, _, _, _ = C, H, K, N, P, S, U, ah, ak
	n = 0
	if l1 == n {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if B == 2 {
		goto j
	}
	m.StepsLeft = b - 1
	K = Fn5260(m, f, 1, 8724185)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	N = Fn5291(m, f, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn5260(m, f, 1, 8665135)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	S = Fn5291(m, f, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	U = Fn5260(m, f, 2, 8716243)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if W&16 == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if X != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+40))
	if y == 0 {
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if Y != 0 {
		goto d
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = 0
	if c == g {
		h = g
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch Z | 32 - 99 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		h = g
	case 6:
		d = 8480431
		e = c
		goto a
	case 10:
		goto m
	case 11:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	}
c:
	if h == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	ah = Fn5291(m, f, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
q:
	m.StepsLeft = b - 1
	ak = Fn5260(m, f, 1, 8718297)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
f:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	C = Fn5260(m, f, 1, 8761975)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o < -1 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	j = E
	p = o + 2
	k = n
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	q = p - k
	if q < j {
		goto s
	}
	r = j
t:
	m.StepsLeft = b - 1
	H = Fn5260(m, F, G*r, l0+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	t = s + k
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = J + 2
	if t < u {
		j = s
		p = u
		k = t
		goto r
	}
	goto g
b:
	m.StepsLeft = b
	return
s:
	r = q
	goto t
d:
	m.StepsLeft = b - 1
	Fn5308(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto q
a:
	m.StepsLeft = b - 1
	af = Fn5028(m, e+1, d)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(af == 0)
	goto c
e:
	d = l
	e = c
	goto a
p:
	l = 8582657
	goto e
o:
	l = 8394720
	goto e
n:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ad&223 != 79 {
		h = g
		goto c
	}
	i = c + 2
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch ae | 32 - 104 {
	case 0:
		d = 8531931
		e = i
		goto a
	default:
		h = g
		goto c
	case 10:
		goto u
	case 11:
		goto v
	case 15:
		goto w
	}
m:
	l = 8554601
	goto e
l:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch ab | 32 - 101 {
	case 0:
		goto x
	default:
		h = g
		goto c
	case 4:
		d = 8593923
		e = c + 1
		goto a
	}
k:
	z = c + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch aa | 32 - 104 {
	case 0:
		d = 8594350
		e = z
		goto a
	default:
		h = g
		goto c
	case 7:
	}
	d = 8427026
	e = z
	goto a
x:
	A = c + 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch ac | 32 - 99 {
	case 0:
		d = 8544821
		e = A
		goto a
	default:
		h = g
		goto c
	case 3:
	}
	d = 8475321
	e = A
	goto a
w:
	d = 8480376
	e = i
	goto a
v:
	d = 8565335
	e = i
	goto a
u:
	d = 8532243
	e = i
	goto a
}
func Fn5326(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, c, u, k, v, l, w, x, n, g, y, z, A, o, p int32
	var B, C, D, E, F, q, r, G, i, H, I, J, K, e, j, L int32
	var s, N, O, h, P, Q, d int32
	_ = N
	f = 0
	t = m.G0
	c = t - 5024
	m.G0 = c
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) != 0 {
		d = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u != 15 {
		d = f
		goto b
	}
	k = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if v != 4 {
		d = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn5070(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
	if g == 0 {
		goto e
	}
	if g == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	o = A
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = o
	p = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	D = Fn5328(m, B, l0, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		h = p
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	r = 0
	if base.B2i32(F == r)|base.B2i32(q == r) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	i = Fn5089(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = i
	if i == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	J = Fn5065(m, i)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 1 {
		h = 1
		goto c
	}
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e)
	j = c + 16
	L = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.StepsLeft = b - 1
	Fn5329(m, j, 5000, L, 1)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	m.StepsLeft = b - 1
	N = Fn5330(m, l0, l1, 505, 2, s, j, e, e, 8735846, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	h = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	Fn5074(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	d = h
b:
	m.G0 = c + 5024
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b - 1
	w = Fn5065(m, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = k
		goto b
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	d = n
	goto b
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	Fn5327(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	goto b
f:
	o = 0
	goto g
i:
	m.StepsLeft = b - 1
	Fn5327(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = p
	goto c
}
func Fn5436(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, d, f, h, w, k, l, x, c, y, n, z, o, A, p, B int32
	var C, q, D, E, F, G, e, r, s, H, I, t, J, K, L, N int32
	var i, u, v int32
	var j int64
	g = 0
	if l0 == g {
		goto e
	}
	d = l0
	f = g
	h = g
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if w != 18 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	l = *(*int32)(unsafe.Add(b, uint32(d)+8))
	x = *(*int32)(unsafe.Add(b, _consts[79]))
	m.StepsLeft = a - 1
	c = m.T0[x].(func(*base.Module, int32) int32)(m, 24)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	j = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = j
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 18
	if l != 0 {
		goto g
	}
h:
	if k == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn5022(m, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if p == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32))(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if q != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[F].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	if f == 0 {
		goto k
	}
	e = f
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	s = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if s != 0 {
		goto m
	}
n:
	t = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if t != 0 {
		goto o
	}
p:
	L = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[L].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if r != 0 {
		e = r
		goto l
	}
	v = 0
q:
	m.StepsLeft = a
	return v
e:
	m.StepsLeft = a
	return 0
c:
	if h != 0 {
		goto r
	}
	i = c
s:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	if u != 0 {
		d = u
		f = i
		h = c
		goto f
	}
	v = i
	goto q
a:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	n = Fn5022(m, l)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = n
	if n == 0 {
		goto d
	}
	goto h
i:
	D = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32))(m, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = a
	return 0
m:
	H = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[H].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto n
o:
	J = *(*int32)(unsafe.Add(b, _consts[81]))
	m.StepsLeft = a - 1
	m.T0[J].(func(*base.Module, int32))(m, t)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto p
r:
	*(*int32)(unsafe.Add(b, uint32(h))) = c
	i = f
	goto s
}
func Fn5439(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn5447(m, l0, n, b+108)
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
	q = Fn10564(m, b+48, 50, 8454217, b+32)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
e:
	m.StepsLeft = a - 1
	s = Fn5438(m, l0, b+48, b+108)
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
	C = Fn5389(m, l0, B, b+48)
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
	x = Fn10564(m, b+48, 50, 8602920, b+16)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	z = Fn5438(m, l0, b+48, b+108)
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
	v = Fn10564(m, b+48, 50, 8602910, b)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5548(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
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
	l = Fn5441(m, B)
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
	D = Fn5552(m, l0, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, D)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	G = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5553(m, l0, 1)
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
	Fn5526(m, N, n)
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
	Fn5484(m, P, 0, Q, 12, h+136)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5564(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = 8419773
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
	w = 8419773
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
func Fn5569(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, k, y, l, z, A, n, B, g, o, C, D, f, E, F int32
	var G, p, h, q, r, s, H, i, t, u, I, j, v, w, J, K int32
	var L, N, x, d int32
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if y != 1 {
		d = e
		goto a
	}
	if l1 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+120))
	v = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if 0 < v {
		goto d
	}
	if j != 0 {
		goto e
	}
	x = c
f:
	*(*int32)(unsafe.Add(a, uint32(x)+120)) = 0
	d = e
a:
	m.StepsLeft = b
	return d
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if l != 0 {
		goto g
	}
	g = c
	o = k
h:
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = 0
	m.StepsLeft = b - 1
	C = Fn5463(m, o, g+120)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C < 0 {
		goto i
	}
	p = 10465984
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if q == 0 {
		d = p
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+124))
	s = q + r<<2
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if H == 0 {
		d = p
		goto a
	}
	i = s + 4
	t = r
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = t + 1
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I != 0 {
		i = i + 4
		t = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = u
	m.StepsLeft = b
	return 10465984
g:
	z = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		B = *(*int32)(unsafe.Add(a, uint32(n)+4))
		g = n
		o = B
		goto h
	}
b:
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		d = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+132))
	F = *(*int32)(unsafe.Add(a, uint32(f)+128))
	m.StepsLeft = b - 1
	Fn5484(m, E, 0, F, 12, f+136)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
d:
	w = v - 1
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = w
	J = *(*int32)(unsafe.Add(a, uint32(j+w<<2)))
	m.StepsLeft = b
	return J
e:
	K = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = N
	goto f
}
func Fn5681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, x, y, f, z, c, l, n, o, d, g, e, p, h, q, A int32
	var r, i, B, C, j, s, D, t, E, F, u, v, w, G int32
	k = 0
	if l1 == k {
		goto c
	}
	m.StepsLeft = a - 1
	x = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, _consts[79]))
	m.StepsLeft = a - 1
	f = m.T0[y].(func(*base.Module, int32) int32)(m, x+1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	j = 0
	if l0 != 0 {
		goto e
	}
	u = j
	v = k
	w = j
f:
	m.StepsLeft = a - 1
	Fn5484(m, v, u, w, 19, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
d:
	c = l1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	n = l - 9
	if int32(1)<<(uint(n)%32)&8388627 != 0 {
		goto h
	}
	o = 0
i:
	if o != 0 {
		goto j
	}
	d = l
	g = c
	e = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch d & 255 {
	case 0:
		goto b
	default:
	case 9, 10, 13, 32:
		goto l
	}
	r = d
	i = g + 1
m:
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(r)
	B = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	d = B
	g = i
	e = e + 1
	goto k
h:
	o = base.B2i32(uint32(n) <= 23)
	goto i
j:
	c = c + 1
	goto g
n:
	C = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(C)
	m.StepsLeft = a
	return f
b:
	goto n
o:
	r = 32
	i = h
	goto m
l:
	p = d
	h = g
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch p & 255 {
	case 0:
		goto b
	default:
		goto o
	case 9, 10, 13, 32:
	}
	q = h + 1
	A = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	p = A
	h = q
	goto p
e:
	s = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if s == 0 {
		goto q
	}
	t = j
r:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = E + 1
	F = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = t
	v = s
	w = F
	goto f
q:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	t = D
	goto r
}
func Fn5692(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, p, g, q, r, s, h, t, i, j, u, k, v, w, x int32
	var y, c, z, A, l, B, n, C, o, D, E, F int32
	var d int64
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if f == e {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if r < f {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	h = Fn5513(m, s, 4, l0+80, 16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = h
b:
	y = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	c = m.T0[y].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c != 0 {
		d = 0
		*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
		*(*int64)(unsafe.Add(a, uint32(c))) = d
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
		A = 65535
		*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(A)
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
		l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l + 1
		B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		*(*int32)(unsafe.Add(a, uint32(B+l<<2))) = c
		m.StepsLeft = b
		return c
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto f
	}
	o = e
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, n, o, E, 18, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = 68719476736
	p = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	g = m.T0[p].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	if g != 0 {
		goto b
	}
	goto e
a:
	m.StepsLeft = b
	return 0
d:
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == i {
		goto h
	}
	k = i
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, j, k, w, 18, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = u
	goto i
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = C
	goto g
}
func Fn5766(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, s, t, c, k, u, v, l, i, w, x, y, z, A, B int32
	var C, D, d, e, E, n, F, g, G, H, o, j, I, p, q, J int32
	var K, L, N, O, P, Q, h int32
	_ = P
	f = 0
	if l0 == f {
		h = f
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if r == 0 {
		h = f
		goto b
	}
	s = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if s != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if t == 0 {
		h = f
		goto b
	}
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(b, uint32(k)+212))
	if 1 < u {
		d = c
		goto c
	}
	if c == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if v != 0 {
		goto d
	}
	l = c
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(l)+20))
	if i == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(b, uint32(i)+24))
	if w == 0 {
		l = i
		goto h
	}
	d = c
c:
	if d != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return h
d:
	m.StepsLeft = a - 1
	e = Fn5266(m, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	o = *(*int32)(unsafe.Add(b, uint32(H)+12))
	if o != 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(b, uint32(e)+28))
	if q != 0 {
		goto m
	}
f:
	L = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.StepsLeft = a - 1
	N = Fn5125(m, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn5267(m, e)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = N
	goto b
n:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	d = D
	goto c
e:
	x = *(*int32)(unsafe.Add(b, uint32(k)+56))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if x < y {
		d = c
		goto c
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)))
	if z == 3 {
		d = c
		goto c
	}
	m.StepsLeft = a - 1
	A = Fn5755(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)))
	if C != 3 {
		goto g
	}
	goto n
a:
	m.StepsLeft = a
	return 0
j:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if n != 0 {
		goto o
	}
	g = 0
	m.StepsLeft = a - 1
	Fn5484(m, g, g, g, 1, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return 0
o:
	m.StepsLeft = a - 1
	Fn6013(m, n)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto p
k:
	j = o
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5767(m, l0, e, j)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(j)+24))
	if p != 0 {
		j = p
		goto q
	}
	goto l
m:
	J = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	Fn6014(m, J, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = 8611803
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
	Fn5832(m, c+12, l0, g)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	J = Fn5036(m, ac, 8417304)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = J
	m.StepsLeft = a - 1
	K = Fn5036(m, J, 8756649)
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
	Fn5823(m, l0, 2, w, g, k, K, l3, k, k, k)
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
	ag = *(*int32)(unsafe.Add(b, _consts[81]))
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
	Fn5832(m, c+8, l0, g)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	G = Fn5036(m, V, 8417186)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = G
	m.StepsLeft = a - 1
	H = Fn5036(m, G, 8756649)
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
	Fn5823(m, l0, 2, v, g, h, H, h, h, h, h)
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
	Z = *(*int32)(unsafe.Add(b, _consts[81]))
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
func Fn6009(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var i, g, l, b, c, j, h, w, n, o, x, p, y, q, r, k int32
	var s, t, z, d, u, v, e int32
	i = 0
	if l0 == i {
		goto c
	}
	g = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(f, uint32(g))))
	switch l {
	case 0:
		e = i
		goto a
	default:
	case 9, 10, 13, 32:
		goto e
	}
	b = g
	c = l
	j = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	q = c - 9
	r = 0
	if base.B2i32(23 < uint32(q))|base.B2i32(int32(1)<<(uint(q)%32)&8388627 == r) == r {
		goto h
	}
	d = b + 1
b:
	u = j + 1
	v = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	if v != 0 {
		b = d
		c = v
		j = u
		goto f
	}
	e = u
a:
	m.StepsLeft = a
	return e
c:
	m.StepsLeft = a
	return -1
e:
	g = g + 1
	goto d
i:
	m.StepsLeft = a
	return j
g:
	h = -1
	w = int32(*(*int8)(unsafe.Add(f, uint32(b)+1)))
	if -65 < w {
		e = h
		goto a
	}
	n = b + 2
	o = 224
	if c&o != o {
		goto j
	}
	x = int32(*(*int8)(unsafe.Add(f, uint32(n))))
	if -65 < x {
		e = h
		goto a
	}
	p = 240
	if c&p == p {
		goto k
	}
	d = b + 3
	goto b
j:
	d = n
	goto b
k:
	if c&248 != 240 {
		e = h
		goto a
	}
	y = int32(*(*int8)(unsafe.Add(f, uint32(b)+3)))
	if -65 < y {
		e = h
		goto a
	}
	d = b + 4
	goto b
h:
	k = b
	s = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch s {
	case 0:
		goto i
	default:
		d = k
		goto b
	case 9, 10, 13, 32:
	}
	t = k + 1
	z = int32(*(*uint8)(unsafe.Add(f, uint32(t))))
	k = t
	s = z
	goto l
}
func Fn6021(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn5243(m, g, f+28, 1)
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
	Fn6018(m, l0, 1, 8640198)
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
		p = 8536861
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
	p = 8561202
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
	Fn6015(m, l0, r, l1, t, j, j, j, j, 8736387, f)
	c = m.M
	d = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	goto c
br:
	a = 8509094
	goto a
bq:
	a = 8395357
	goto a
bp:
	a = 8541695
	goto a
bo:
	a = 8541710
	goto a
bn:
	a = 8513568
	goto a
bm:
	a = 8587074
	goto a
bl:
	a = 8582616
	goto a
bk:
	a = 8423195
	goto a
bj:
	a = 8466188
	goto a
bi:
	a = 8510071
	goto a
bh:
	a = 8404284
	goto a
bg:
	a = 8466202
	goto a
bf:
	a = 8466161
	goto a
be:
	a = 8465729
	goto a
bd:
	a = 8390632
	goto a
bc:
	a = 8514525
	goto a
bb:
	a = 8404418
	goto a
ba:
	a = 8435876
	goto a
a9:
	a = 8514844
	goto a
a8:
	a = 8506699
	goto a
a7:
	a = 8560064
	goto a
a6:
	a = 8549817
	goto a
a5:
	a = 8578995
	goto a
a4:
	a = 8435398
	goto a
a3:
	a = 8491011
	goto a
a2:
	a = 8580056
	goto a
a1:
	a = 8389756
	goto a
a0:
	a = 8392452
	goto a
aZ:
	a = 8581155
	goto a
aY:
	a = 8568055
	goto a
aX:
	a = 8569219
	goto a
aW:
	a = 8558029
	goto a
aV:
	a = 8465648
	goto a
aU:
	a = 8392282
	goto a
aT:
	a = 8568079
	goto a
aS:
	a = 8506626
	goto a
aR:
	a = 8523187
	goto a
aQ:
	a = 8518534
	goto a
aP:
	a = 8444569
	goto a
aO:
	a = 8450232
	goto a
aN:
	a = 8392578
	goto a
aM:
	a = 8465629
	goto a
aL:
	a = 8510521
	goto a
aK:
	a = 8435376
	goto a
aJ:
	a = 8560187
	goto a
aI:
	a = 8435474
	goto a
aH:
	a = 8431040
	goto a
aG:
	a = 8465987
	goto a
aF:
	a = 8596379
	goto a
aE:
	a = 8448591
	goto a
aD:
	a = 8593569
	goto a
aC:
	a = 8391779
	goto a
aB:
	a = 8561251
	goto a
aA:
	a = 8462345
	goto a
az:
	a = 8557857
	goto a
ay:
	a = 8594437
	goto a
ax:
	a = 8466413
	goto a
s:
	a = 8470357
	goto a
A:
	a = 8529055
	goto a
av:
	a = 8390663
	goto a
au:
	a = 8451822
	goto a
e:
	a = 8415225
	goto a
at:
	a = 8596455
	goto a
ah:
	a = 8528733
	goto a
as:
	a = 8523205
	goto a
ar:
	a = 8494748
	goto a
am:
	a = 8514176
	goto a
al:
	a = 8596998
	goto a
o:
	a = 8415494
	goto a
n:
	a = 8389776
	goto a
ae:
	a = 8704950
	goto a
af:
	a = 8553600
	goto a
B:
	a = 8718239
	goto a
C:
	a = 8707803
	goto a
ad:
	a = 8707440
	goto a
ac:
	a = 8572085
	goto a
U:
	a = 8582693
	goto a
x:
	a = 8707457
	goto a
ai:
	a = 8550141
	goto a
R:
	a = 8582332
	goto a
Q:
	a = 8589205
	goto a
S:
	a = 8588367
	goto a
aq:
	a = 8581964
	goto a
T:
	a = 8422340
	goto a
aw:
	a = 8422480
	goto a
aj:
	a = 8582257
	goto a
ab:
	a = 8707427
	goto a
w:
	a = 8422419
	goto a
P:
	a = 8582411
	goto a
O:
	a = 8582449
	goto a
Y:
	a = 8582294
	goto a
N:
	a = 8582371
	goto a
M:
	a = 8491178
	goto a
X:
	a = 8491138
	goto a
L:
	a = 8491096
	goto a
ap:
	a = 8577371
	goto a
ak:
	a = 8589123
	goto a
K:
	a = 8491580
	goto a
J:
	a = 8544582
	goto a
W:
	a = 8553812
	goto a
I:
	a = 8553188
	goto a
ag:
	a = 8690984
	goto a
aa:
	a = 8524269
	goto a
Z:
	a = 8524420
	goto a
V:
	a = 8412874
	goto a
H:
	a = 8582514
	goto a
G:
	a = 8582484
	goto a
E:
	a = 8447071
	goto a
F:
	a = 8582590
	goto a
an:
	a = 8422377
	goto a
D:
	a = 8582561
	goto a
ao:
	a = 8478844
	goto a
z:
	a = 8707482
	goto a
y:
	a = 8553465
	goto a
v:
	a = 8522376
	goto a
u:
	a = 8522346
	goto a
t:
	a = 8415439
	goto a
l:
	a = 8466106
	goto a
r:
	a = 8537388
	goto a
q:
	a = 8536896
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
		w = 8536861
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
	w = 8561202
bF:
	b = w
b:
	i = 0
	*(*int32)(unsafe.Add(c, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(c, uint32(f)+16)) = b
	m.StepsLeft = d - 1
	Fn6015(m, l0, 8, h, n, i, i, i, i, 8736387, f+16)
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
	b = 8509094
	goto b
dw:
	b = 8395357
	goto b
dv:
	b = 8541695
	goto b
du:
	b = 8541710
	goto b
dt:
	b = 8513568
	goto b
ds:
	b = 8587074
	goto b
dr:
	b = 8582616
	goto b
dq:
	b = 8423195
	goto b
dp:
	b = 8466188
	goto b
do:
	b = 8510071
	goto b
dn:
	b = 8404284
	goto b
dm:
	b = 8466202
	goto b
dl:
	b = 8466161
	goto b
dk:
	b = 8465729
	goto b
dj:
	b = 8390632
	goto b
di:
	b = 8514525
	goto b
dh:
	b = 8404418
	goto b
dg:
	b = 8435876
	goto b
df:
	b = 8514844
	goto b
de:
	b = 8506699
	goto b
dd:
	b = 8560064
	goto b
dc:
	b = 8549817
	goto b
db:
	b = 8578995
	goto b
da:
	b = 8435398
	goto b
c9:
	b = 8491011
	goto b
c8:
	b = 8580056
	goto b
c7:
	b = 8389756
	goto b
c6:
	b = 8392452
	goto b
c5:
	b = 8581155
	goto b
c4:
	b = 8568055
	goto b
c3:
	b = 8569219
	goto b
c2:
	b = 8558029
	goto b
c1:
	b = 8465648
	goto b
c0:
	b = 8392282
	goto b
cZ:
	b = 8568079
	goto b
cY:
	b = 8506626
	goto b
cX:
	b = 8523187
	goto b
cW:
	b = 8518534
	goto b
cV:
	b = 8444569
	goto b
cU:
	b = 8450232
	goto b
cT:
	b = 8392578
	goto b
cS:
	b = 8465629
	goto b
cR:
	b = 8510521
	goto b
cQ:
	b = 8435376
	goto b
cP:
	b = 8560187
	goto b
cO:
	b = 8435474
	goto b
cN:
	b = 8431040
	goto b
cM:
	b = 8465987
	goto b
cL:
	b = 8596379
	goto b
cK:
	b = 8448591
	goto b
cJ:
	b = 8593569
	goto b
cI:
	b = 8391779
	goto b
cH:
	b = 8561251
	goto b
cG:
	b = 8462345
	goto b
cF:
	b = 8557857
	goto b
cE:
	b = 8594437
	goto b
cD:
	b = 8466413
	goto b
bI:
	b = 8470357
	goto b
bQ:
	b = 8529055
	goto b
cB:
	b = 8390663
	goto b
cA:
	b = 8451822
	goto b
h:
	b = 8415225
	goto b
cz:
	b = 8596455
	goto b
cn:
	b = 8528733
	goto b
cy:
	b = 8523205
	goto b
cx:
	b = 8494748
	goto b
cs:
	b = 8514176
	goto b
cr:
	b = 8596998
	goto b
bE:
	b = 8415494
	goto b
bD:
	b = 8389776
	goto b
ck:
	b = 8704950
	goto b
cl:
	b = 8553600
	goto b
bR:
	b = 8718239
	goto b
bS:
	b = 8707803
	goto b
cj:
	b = 8707440
	goto b
ci:
	b = 8572085
	goto b
ca:
	b = 8582693
	goto b
bN:
	b = 8707457
	goto b
co:
	b = 8550141
	goto b
b7:
	b = 8582332
	goto b
b6:
	b = 8589205
	goto b
b8:
	b = 8588367
	goto b
cw:
	b = 8581964
	goto b
b9:
	b = 8422340
	goto b
cC:
	b = 8422480
	goto b
cp:
	b = 8582257
	goto b
ch:
	b = 8707427
	goto b
bM:
	b = 8422419
	goto b
b5:
	b = 8582411
	goto b
b4:
	b = 8582449
	goto b
ce:
	b = 8582294
	goto b
b3:
	b = 8582371
	goto b
b2:
	b = 8491178
	goto b
cd:
	b = 8491138
	goto b
b1:
	b = 8491096
	goto b
cv:
	b = 8577371
	goto b
cq:
	b = 8589123
	goto b
b0:
	b = 8491580
	goto b
bZ:
	b = 8544582
	goto b
cc:
	b = 8553812
	goto b
bY:
	b = 8553188
	goto b
cm:
	b = 8690984
	goto b
cg:
	b = 8524269
	goto b
cf:
	b = 8524420
	goto b
cb:
	b = 8412874
	goto b
bX:
	b = 8582514
	goto b
bW:
	b = 8582484
	goto b
bU:
	b = 8447071
	goto b
bV:
	b = 8582590
	goto b
ct:
	b = 8422377
	goto b
bT:
	b = 8582561
	goto b
cu:
	b = 8478844
	goto b
bP:
	b = 8707482
	goto b
bO:
	b = 8553465
	goto b
bL:
	b = 8522376
	goto b
bK:
	b = 8522346
	goto b
bJ:
	b = 8415439
	goto b
bB:
	b = 8466106
	goto b
bH:
	b = 8537388
	goto b
bG:
	b = 8536896
	goto b
}
func Fn6317(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, w, g, e, x, f, o, y, z, A, B, h, i, p, C, D int32
	var E, F, j, k, q, G, H, I, J, l, n, r, K, L, N, O int32
	var s, t, P, Q, u, v, c int32
	d = -2
	if l0 == 0 {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		c = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if x != l0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch f - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		c = d
		goto a
	default:
	}
	if f == 666 {
		goto c
	}
	if f != 42 {
		c = d
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o != 0 {
		goto d
	}
	h = e
	i = g
e:
	p = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if p != 0 {
		goto f
	}
	j = h
	k = i
g:
	q = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if q != 0 {
		goto h
	}
	l = j
	n = k
i:
	r = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if r != 0 {
		goto j
	}
	s = l
	t = n
k:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, P, s)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	if f == 113 {
		goto l
	}
	v = u
m:
	c = v
a:
	m.StepsLeft = b
	return c
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[g].(func(*base.Module, int32, int32))(m, y, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		h = B
		i = A
		goto e
	}
b:
	m.StepsLeft = b
	return 0
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, C, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = F
	k = E
	goto g
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, G, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = J
	n = I
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, K, r)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = O
	t = N
	goto k
l:
	v = -3
	goto m
}
func Fn6442(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var d, l, a, f, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, g, h, i, j, k, E, e, F, G, H, I int32
	d = 0
	l = m.G0
	a = l - 48
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d
	f = 1
	m.StepsLeft = c - 1
	n = Fn6494(m, l0, a+44, a+40, a+36)
	b = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		e = f
		goto b
	}
	m.StepsLeft = c - 1
	p = Fn6494(m, l1, a+32, a+28, a+24)
	b = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		e = f
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)+44))
	s = *(*int32)(unsafe.Add(b, uint32(a)+40))
	t = *(*int32)(unsafe.Add(b, uint32(a)+36))
	m.StepsLeft = c - 1
	u = Fn6474(m, a+20, a+12, r, s, t)
	b = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		e = f
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(a)+32))
	x = *(*int32)(unsafe.Add(b, uint32(a)+28))
	y = *(*int32)(unsafe.Add(b, uint32(a)+24))
	m.StepsLeft = c - 1
	z = Fn6474(m, a+16, a+8, w, x, y)
	b = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		e = f
		goto b
	}
	B = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if 0 <= B {
		goto d
	}
e:
	*(*int32)(unsafe.Add(b, uint32(a))) = 2147483647
	m.StepsLeft = c - 1
	Fn4474(m, 8604356, a)
	b = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = f
b:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if F != 8 {
		goto f
	}
g:
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if H != 8 {
		goto h
	}
c:
	m.G0 = a + 48
	m.StepsLeft = c
	return e
a:
	m.StepsLeft = c
	return 0
i:
	g = *(*int32)(unsafe.Add(b, uint32(a)+20))
	h = *(*int32)(unsafe.Add(b, uint32(a)+16))
	i = *(*int32)(unsafe.Add(b, uint32(g)+4))
	j = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if uint32(j) < uint32(i) {
		goto j
	}
	k = j
k:
	m.StepsLeft = c - 1
	E = Fn6410(m, g, h, k, 1)
	b = m.M
	c = m.StepsLeft
	e = E
	goto b
d:
	C = *(*int32)(unsafe.Add(b, uint32(a)+8))
	if 0 <= C {
		goto i
	}
	goto e
j:
	k = i
	goto k
f:
	m.StepsLeft = c - 1
	Fn6401(m, a+20)
	b = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = c - 1
	Fn6401(m, a+16)
	b = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn6591(m *base.Module, l0 int32, l1 int32) {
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
	ad = Fn6588(m, c)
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
	af = Fn6588(m, f)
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
	Fn6578(m, d)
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
	ao = Fn10583(m, l+16, c+16, I)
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
	ap = Fn4556(m, d, e, f)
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
	Fn6587(m, d)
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
	Fn672(m, S, Q, 0, R, P)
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
	Fn671(m, w, w)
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
	Y = Fn10596(m, h+A)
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
	y = Fn689(m, g, x)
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
	ac = Fn10596(m, j+E)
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
	C = Fn689(m, i, B)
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
	aj = Fn4485(m, c)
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
	Fn4558(m, d, e)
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
func Fn6864(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = Fn6881(m, l0, l1)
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
	J = Fn2339(m, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3517
	goto c
a:
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	H = Fn2339(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3517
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
	Fn6904(m, l0, l1, 0)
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
	s = Fn6737(m, l1)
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
	h = Fn6913(m, l0, c)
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
	Fn6904(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto c
l:
	m.StepsLeft = b - 1
	p = Fn6889(m, l0, l1)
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
	Fn6904(m, l0, l1, 16)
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
func Fn6906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6971(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, ar, K, as, L, e, k, N, l, n, o, f, O, p, q, r int32
	var P, s, t, u, g, Q, v, w, x, R, at, au, av, y, S, h int32
	var aw, z, A, T, U, V, W, X, Y, ax, Z, ay, B, aa, az, aA int32
	var aB, C, ab, i, aC, D, E, ac, ad, ae, af, ag, ah, aD, ai, aE int32
	var F, aj, aF, aG, aH, G, ak, j, aI, H, I, al, am, an, ao, ap int32
	var aq, aJ, J, aK, aL, aM, d int32
	c = 0
	ar = *(*int32)(unsafe.Add(b, _consts[82]))
	K = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if K == c {
		goto j
	}
	m.StepsLeft = a - 1
	as = Fn6525(m, K, ar)
	b = m.M
	a = m.StepsLeft
	L = as
k:
	if L == 0 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	N = int32(*(*uint8)(unsafe.Add(b, _consts[83])))
	if base.B2i32(k == 0)|base.B2i32(k != N) != 0 {
		p = k
		q = N
		goto c
	}
	l = e + 1
	n = 8404316
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if f == 0 {
		p = f
		q = o
		goto c
	}
	O = 1
	if f == o {
		l = l + O
		n = n + O
		goto l
	}
	p = f
	q = o
c:
	if p-q != 0 {
		goto m
	}
n:
	x = 0
	R = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if R == x {
		y = x
		goto d
	}
	at = *(*int32)(unsafe.Add(b, uint32(R)+4))
	if at != 13 {
		y = x
		goto d
	}
	au = *(*int32)(unsafe.Add(b, _consts[82]))
	m.StepsLeft = a - 1
	av = Fn6526(m, l0, au)
	b = m.M
	a = m.StepsLeft
	y = av
d:
	if y != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Y = Fn5468(m, l0, 8394710)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if Y == 0 {
		goto e
	}
	Z = Y
p:
	ay = *(*int32)(unsafe.Add(b, uint32(Z)+36))
	if ay == 0 {
		d = c
		goto a
	}
e:
	B = 0
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if aa == B {
		C = B
		goto f
	}
	az = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	if az != 13 {
		C = B
		goto f
	}
	aA = *(*int32)(unsafe.Add(b, _consts[82]))
	m.StepsLeft = a - 1
	aB = Fn6526(m, l0, aA)
	b = m.M
	a = m.StepsLeft
	C = aB
f:
	if C != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	ah = Fn5468(m, l0, 8593894)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if ah == 0 {
		goto g
	}
	ai = ah
r:
	aE = *(*int32)(unsafe.Add(b, uint32(ai)+36))
	m.StepsLeft = a
	return base.B2i32(aE != 0)
g:
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return d
j:
	L = 0
	goto k
s:
	F = 0
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if aj == F {
		G = F
		goto h
	}
	aF = *(*int32)(unsafe.Add(b, uint32(aj)+4))
	if aF != 13 {
		G = F
		goto h
	}
	aG = *(*int32)(unsafe.Add(b, _consts[82]))
	m.StepsLeft = a - 1
	aH = Fn6526(m, l0, aG)
	b = m.M
	a = m.StepsLeft
	G = aH
h:
	if G != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	aq = Fn5468(m, l0, 8557336)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aq == 0 {
		d = c
		goto a
	}
	J = aq
u:
	aK = *(*int32)(unsafe.Add(b, uint32(J)+36))
	if aK != 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	aL = Fn7336(m, J, 8542427)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	d = aL ^ 1
	goto a
m:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	P = int32(*(*uint8)(unsafe.Add(b, _consts[84])))
	if base.B2i32(r == 0)|base.B2i32(r != P) != 0 {
		v = r
		w = P
		goto i
	}
	s = e + 1
	t = 8612937
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if g == 0 {
		v = g
		w = u
		goto i
	}
	Q = 1
	if g == u {
		s = s + Q
		t = t + Q
		goto v
	}
	v = g
	w = u
i:
	if v-w != 0 {
		goto s
	}
	goto n
o:
	S = l0 + 44
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(S)))
	if h == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(b, uint32(h)+8))
	z = 8394710
	A = aw
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[22]))))
	V = 0
	W = int32(*(*int8)(unsafe.Add(b, uint32(A))))
	if base.B2i32(T == V)|base.B2i32(U != W) == V {
		goto y
	}
	if W == U {
		Z = h
		goto p
	}
	S = h + 24
	goto w
y:
	X = 1
	z = z + X
	A = A + X
	goto x
b:
	m.StepsLeft = a
	return 0
q:
	ab = l0 + 44
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(ab)))
	if i == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(b, uint32(i)+8))
	D = 8593894
	E = aC
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[22]))))
	ae = 0
	af = int32(*(*int8)(unsafe.Add(b, uint32(E))))
	if base.B2i32(ac == ae)|base.B2i32(ad != af) == ae {
		goto B
	}
	if af == ad {
		ai = i
		goto r
	}
	ab = i + 24
	goto z
B:
	ag = 1
	D = D + ag
	E = E + ag
	goto A
t:
	ak = l0 + 44
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(ak)))
	if j == 0 {
		d = c
		goto a
	}
	aI = *(*int32)(unsafe.Add(b, uint32(j)+8))
	H = 8557336
	I = aI
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[22]))))
	an = 0
	ao = int32(*(*int8)(unsafe.Add(b, uint32(I))))
	if base.B2i32(al == an)|base.B2i32(am != ao) == an {
		goto E
	}
	if ao == am {
		J = j
		goto u
	}
	ak = j + 24
	goto C
E:
	ap = 1
	H = H + ap
	I = I + ap
	goto D
}
func Fn7012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, r, s, h, t, f, u, g, v, w, x, y, c, z, A int32
	var i, j, k, l, B, C, D, n, E, F, G, H, o, p, q, I int32
	var J int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l1
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+56))
	switch base.I32_rotl(r-10, int32(31)) {
	case 0:
		goto g
	case 1:
		goto h
	default:
	case 5, 9:
		goto i
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = 12
	k = i - j
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	C = *(*int32)(unsafe.Add(a, uint32(i-8)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = j
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+51)) = uint8(n)
	m.StepsLeft = b
	return n
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = o - 12
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(o-8)))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = J
	m.StepsLeft = b
	return 1
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+52))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = G
	m.StepsLeft = b
	return 1
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 3589
	m.StepsLeft = b
	return 1
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch f - 124 {
	case 0:
		goto j
	case 1:
		goto d
	case 2:
		goto k
	default:
	}
	if f == 62 {
		c = 2
		goto c
	}
	if f != 43 {
		goto d
	}
	c = 3
	goto c
g:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	h = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		e = h
		goto f
	}
	goto e
a:
	m.StepsLeft = b
	return 0
k:
	c = 4
	goto c
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	g = Fn7106(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if w != 12 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x != 124 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 5
	goto c
}
func Fn7106(m *base.Module, l0 int32) int32 {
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
	c = Fn2345(m, r)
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
	h = Fn2358(m, u, v+1)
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
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[85])))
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
func Fn7194(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn689(m, g, n)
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
	Fn672(m, r, q, 0, s, p)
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
	i = Fn7119(m, c+40, c+16, t, h)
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
	K = Fn6959(m, c+16, d, i, c+8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn7120(m, K)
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
	Fn671(m, l, l)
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
	Fn4470(m, 0, 8623891, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
b:
	m.StepsLeft = a - 1
	Fn7121(m, c+40, c+16, i)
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
	Fn7586(m, f, l1, h)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, g, i, A, o, j, p, B, k, C, q, D, c, E, h int32
	var r, l, F, s, n, t, G, d, H, I, J, K, L, N, O, e int32
	var P, Q, R, u, S, v, T, U, V, W, X, f, Y, w, x, Z int32
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch y - 9 {
	case 0, 4:
		g = l1
		goto h
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = z
h:
	if l3 == 1 {
		goto i
	}
	m.StepsLeft = b - 1
	c = Fn5417(m, g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = 0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l3 == h {
		goto k
	}
	r = l2 + h<<4
	l = *(*int32)(unsafe.Add(a, uint32(r)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if F == 8 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	v = Fn5420(m, g, l+16, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if v != 0 {
		f = v
		goto c
	}
	m.StepsLeft = b - 1
	Fn7211(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn7212(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
m:
	m.StepsLeft = b
	return x
b:
	m.StepsLeft = b - 1
	Fn7211(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
i:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if A == 8 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	q = Fn5420(m, g, i+16, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q != 0 {
		x = q
		goto m
	}
	goto b
n:
	o = i - 16
	j = 0
	if o == j {
		k = j
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		k = j
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	k = B
e:
	m.StepsLeft = b
	return k
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b
	return c
f:
	h = h + 1
	goto j
c:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	goto f
l:
	s = l - 16
	n = 0
	if s == n {
		d = n
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		d = n
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	d = G
g:
	if d == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	I = Fn7209(m, l0, c, d, 0, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if K != 0 {
		goto r
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N != 11 {
		f = d
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = O
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	Fn5434(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == 0 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	e = P
	goto t
q:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
r:
	m.StepsLeft = b - 1
	Fn5434(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	goto v
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	goto p
}
func Fn7265(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5457(m, u, c)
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
	g = Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn4978(m, g&-8+24)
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
	Fn6548(m, 11, 1)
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
	e = Fn10596(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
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
	y = *(*int32)(unsafe.Add(a, _consts[81]))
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
	d = Fn4954(m)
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
	D = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = D
	C = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = C
	m.StepsLeft = b
	return r
f:
	base.MemoryCopy(m, p, k, g)
	goto g
}
func Fn7314(m *base.Module, l0 int32, l1 int32) {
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
	J = *(*int32)(unsafe.Add(a, _consts[88]))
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
	Fn672(m, q, p, s, t, r)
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
	Fn671(m, w, w)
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
	d = *(*int32)(unsafe.Add(a, _consts[88]))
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
	Fn4470(m, 0, 8623891, c)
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
	Fn4470(m, 0, 8623891, c+16)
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
func Fn7364(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, F, c, h, i, G, d, H, I, j, k, J, l, e, K, L int32
	var n, o, N, p, q, f, r, s, O, P, Q, R, t, u, S, v int32
	var w, x, T, U, y, V, W, X, z, A, B, C, D, E, Y int32
	g = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto e
	}
	d = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if H == 6 {
		goto f
	}
	j = 1
	m.StepsLeft = a - 1
	k = Fn689(m, d, j)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		z = d
		A = j
		goto c
	}
	l = k
g:
	if h == 1 {
		goto h
	}
	e = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if K == 6 {
		goto i
	}
	n = 2
	m.StepsLeft = a - 1
	o = Fn689(m, e, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o == 0 {
		z = e
		A = n
		goto c
	}
	p = o
j:
	q = p + 16
k:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = f - 16
	s = *(*int32)(unsafe.Add(b, uint32(r)))
	if s == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(b, uint32(s)))
	t = l + 16
	u = 0
	m.StepsLeft = a - 1
	S = Fn10729(m, t, u, u)
	b = m.M
	a = m.StepsLeft
	if S != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	y = Fn5414(m, R, 0, t, q)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if y == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn7586(m, y, l1, r)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn672(m, B, D, 0, E, C)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
e:
	i = 1
	m.StepsLeft = a - 1
	Fn671(m, i, 2)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		B = i
		C = g
		D = g
		E = 0
		goto d
	}
a:
	m.StepsLeft = a
	return
c:
	B = 9
	C = z
	D = A
	E = 4
	goto d
f:
	I = *(*int32)(unsafe.Add(b, uint32(d)))
	l = I
	goto g
h:
	q = 0
	goto k
i:
	L = *(*int32)(unsafe.Add(b, uint32(e)))
	p = L
	goto j
l:
	O = *(*int32)(unsafe.Add(b, uint32(f)+16))
	P = *(*int32)(unsafe.Add(b, uint32(O)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = P
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8623891, c)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
m:
	v = *(*int32)(unsafe.Add(b, uint32(f-12)))
	if v != 0 {
		goto o
	}
p:
	x = 10786296
q:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(x)+9)))
	m.StepsLeft = a - 1
	Fn6548(m, 5, T)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
o:
	w = *(*int32)(unsafe.Add(b, uint32(v)+4))
	if w != 0 {
		x = w
		goto q
	}
	goto p
n:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7369(m *base.Module, l0 int32, l1 int32) {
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
	aa = Fn709(m, Z, 8461380, c+16)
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
	Fn4470(m, 0, 8623891, c)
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
	X = Fn5421(m, F, as, at)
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
	Fn7586(m, X, l1, D)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	Fn6547(m, 9, 8432433, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn6547(m, 5, 8489270, 1)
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
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7456(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn709(m, p, 8607211, e+-32)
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
	f = Fn5544(m, k)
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
	Fn5537(m, f, 8526673, 8518976, 3652)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5537(m, f, 8489099, 8518976, 3653)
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
	Fn6185(m, h, k)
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
	Fn4470(m, 0, 8435304, e+-48)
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
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	C = Fn6158(m, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5545(m, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7445(m, g)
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
func Fn7542(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	R = Fn709(m, Q, 8510949, c+16)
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
	d = 8762000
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
	ac = Fn7534(m, q, ab, c+36)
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
	ae = Fn5041(m, d, 0, n)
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
	N = Fn5041(m, d, o+L, p)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	O = Fn5036(m, J, N)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5458(m, s, O)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[81]))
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
	Fn4470(m, 0, 8623891, c)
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
	I = 10786296
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, 1, Z)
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
func Fn7569(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn709(m, v, 8718440, c)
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
	d = Fn7654(m)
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
	A = Fn5022(m, 8666661)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+60)) = A
	k = 0
	m.StepsLeft = a - 1
	C = Fn5397(m, d, 8509412, k, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn6538(m)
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
	g = Fn6514(m, l)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5416(m, d, g, 8509412, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn5432(m, d, h)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5416(m, d, g, 8602613, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn5432(m, h, i)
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
	q = Fn5416(m, d, g, 8396716, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn5432(m, h, q)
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
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5402(m, d)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6541(m, f)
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
	Fn6548(m, 11, 1)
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
	o = Fn5416(m, d, g, 8554524, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn5432(m, i, o)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = base.B2i32(o == 0)
	goto h
j:
	X = *(*int32)(unsafe.Add(b, _consts[89]))
	m.StepsLeft = a - 1
	s = Fn7626(m, l1, X, d, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(s)+4))
	*(*int32)(unsafe.Add(b, uint32(t)+16)) = 10784316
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
func Fn7600(m *base.Module, l0 int32) {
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
	O = Fn6158(m, h)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4360(m, l0)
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
	Fn4630(m, j)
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
	Fn4930(m, d)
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
	Fn4565(m, g)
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
	Fn4630(m, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn5501(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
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
	Fn4369(m, j)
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
	Fn7620(m, v)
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
	Fn7620(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
n:
	m.StepsLeft = b - 1
	Fn4369(m, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, f, r, g, s, t, u, v, d, w, x, y, h, i, j, z int32
	var k, e, c, l, A, B, C, D, E, F, n, G, H, o, p int32
	q = m.G0
	f = q - 256
	m.G0 = f
	m.StepsLeft = b - 1
	Fn7656(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.MemoryFill(m, f, int32(1), int32(256))
	g = -65
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	m.StepsLeft = b - 1
	d = Fn4992(m, v, 3, 24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 16
	j = h + i
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = d + i
	e = j
	c = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(j+z) {
		goto f
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c - k
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = d
	p = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = f + 256
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[90]))))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(f+s))) = uint8(t)
	g = g + 1
	goto b
d:
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[28]))
	o = y
	p = 6
	goto g
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f+l))))
	if A != 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(l)
	n = c + 1
i:
	e = e + 1
	c = n
	goto e
h:
	B = 37
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>4))+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E&15)+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(F)
	n = c + 3
	goto i
}
func Fn7731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn7747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn7803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, k, d, l, n, o, h, p, q, i, r, s, t, u, v int32
	var j, w, e, f, x, y, z, A, B int32
	c = l3
	g = 0
	k = m.G0
	d = k - 768
	m.G0 = d
	if base.B2i32(l0 == g)|base.B2i32(l1 == g) != 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if l == 3 {
		goto e
	}
	if 256 < uint32(c) {
		goto f
	}
g:
	if c != 0 {
		goto h
	}
	h = 1
i:
	if h != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8539252)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 768
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn7787(m, l0, 8518678)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
e:
	if 0 <= c {
		goto l
	}
m:
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8518678)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if c <= int32(1)<<(uint(n)%32) {
		goto g
	}
	goto m
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn7890(m, l0, l1, 4096, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn7779(m, l0, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = 0
	m.StepsLeft = b - 1
	u = Fn7780(m, l0, 768)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = u
	m.StepsLeft = b - 1
	j = Fn7780(m, l0, 768)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(l0)+424)) = uint16(c)
	if c == 0 {
		goto d
	}
	e = c * 3
	f = 0
	x = base.B2i32(e == f)
	if x == f {
		goto n
	}
o:
	if e == f {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	base.MemoryCopy(m, y, d, e)
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = z | 4096
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A | 8
	goto b
p:
	i = c * 3
	if i == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l2, i)
	goto c
h:
	h = l2
	goto i
j:
	if c != 0 {
		goto p
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+744)))
	if p&1 != 0 {
		goto c
	}
	goto k
n:
	base.MemoryCopy(m, j, d, e)
	goto o
}
func Fn7828(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn7807(m, l0, l1, c)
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
	Fn7785(m, l0, 8570707)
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
	Fn7785(m, l0, 8522965)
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
	k = Fn10596(m, l2)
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
	Fn7797(m, l0, c+88, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 1950701684
	i = 0
	m.StepsLeft = b - 1
	F = Fn2088(m, i, i, i)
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
	I = Fn2088(m, H, c+92, 4)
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
	Fn7797(m, l0, c+88, 4)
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
	Fn7797(m, l0, c, e)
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
	N = Fn2088(m, L, c, e)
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
	Fn7797(m, l0, l2, d)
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
	R = Fn2088(m, Q, l2, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = R
d:
	goto o
r:
	v = base.B2i32(t&u != u)
	goto s
}
func Fn7840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, e, g, d, h, w, i, j, x, k, y, z, l, n, o int32
	var A, p, q, B, r, C, s, D, t, u, E, F, G, H, f, I int32
	v = m.G0
	c = v - 1024
	m.G0 = c
	if l1 != 0 {
		goto h
	}
i:
	if l2 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	if l&2048 != 0 {
		goto c
	}
	p = l
	q = 0
j:
	*(*int32)(unsafe.Add(b, uint32(l0)+832)) = 129
	m.StepsLeft = a - 1
	Fn7833(m, l0, c, 4)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 768
	if p&r == r {
		goto d
	}
	s = q
k:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	u = 16711935
	if D == base.I32_rotr(t&u, int32(8))|base.I32_rotr(t, int32(24))&u {
		f = 0
		goto b
	}
	if s != 0 {
		goto l
	}
e:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+221)))
	if F&2 == 0 {
		goto f
	}
m:
	m.StepsLeft = a - 1
	Fn7791(m, l0, 8466444)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = l1
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 1024
	if uint32(g) <= uint32(e) {
		goto o
	}
	d = e
p:
	h = e - d
	if l0 != 0 {
		goto q
	}
r:
	if h != 0 {
		e = h
		goto n
	}
	goto i
o:
	d = g
	goto p
q:
	m.StepsLeft = a - 1
	Fn7833(m, l0, c, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	j = 768
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if x&32 != 0 {
		goto s
	}
	k = base.B2i32(i&2048 == 0)
t:
	if k == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+416))
	m.StepsLeft = a - 1
	z = Fn2088(m, y, c, d)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+416)) = z
g:
	goto r
a:
	m.StepsLeft = a
	return 0
s:
	k = base.B2i32(i&j != j)
	goto t
b:
	m.G0 = c + 1024
	m.StepsLeft = a
	return f
d:
	f = 0
	goto b
u:
	*(*int32)(unsafe.Add(b, uint32(l0)+832)) = 129
	m.StepsLeft = a - 1
	Fn7833(m, l0, c, 4)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if n&2048 == 0 {
		s = o
		goto k
	}
	goto d
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+220))
	o = 1
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if A&32 == 0 {
		goto u
	}
	p = n
	q = o
	goto j
f:
	m.StepsLeft = a - 1
	Fn7792(m, l0, 8466444)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 1
	goto b
v:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+221)))
	if G&4 == 0 {
		goto m
	}
	goto f
l:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+391)))
	if E&32 == 0 {
		goto v
	}
	goto e
	goto e
}
func Fn7865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
		*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8591478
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
	u = Fn2093(m, j, t)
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
	Fn7833(m, l0, l1, c)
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
	F = Fn2088(m, E, l1, c)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8691479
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
	y = 8564267
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = y
	goto u
x:
	S = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[92])))
	y = S
	goto y
}
func Fn7869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = Fn7840(m, l0, d, d)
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
	Fn7833(m, l0, f, 9)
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
	v = Fn2088(m, u, f, 9)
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
func Fn7990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = Fn7769(m, l1+12, l0)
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
	B = Fn7770(m, l1+4112, l0)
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
	D = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[93])))
	if D != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[94])))
	if 0 <= l {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[94]))) = -1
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
	F = Fn7769(m, g+1040, l0)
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
	H = Fn7769(m, g+2064, l0)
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
	J = Fn7769(m, g+3088, l0)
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
	r = Fn7769(m, e+12, l0)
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
	t = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[93])))
	if j != t {
		c = d
		goto a
	}
	if j == 0 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	x = Fn7772(m, l1+4112, l0)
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
	u = Fn7770(m, k, l0)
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
	L = Fn7769(m, g+7224, l0)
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
func Fn8018(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var j, t, d, k, u, g, l, n, v, w, o, e, h, x, p, y int32
	var z, A, B, C, f, D, E, q, c, F, r, i, G, s, H, I int32
	var J, K, L, N, O int32
	j = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	if t != 0 {
		d = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			u = base.I32_div_s(k, int32(2))
			if u <= d {
				break
			}
			g = 2
			l = (d ^ -1) << (uint(g) % 32)
			n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
			v = *(*int32)(unsafe.Add(a, uint32(l+(n+k<<(uint(g)%32)))))
			w = *(*int32)(unsafe.Add(a, uint32(n+d<<(uint(g)%32))))
			o = 0
			e = o
			h = o
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				if h < x {
					p = e + w
					y = *(*int32)(unsafe.Add(a, uint32(p)))
					z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[95])))
					A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					B = *(*int32)(unsafe.Add(a, uint32(z+A<<2+l)))
					C = *(*int32)(unsafe.Add(a, uint32(B+e)))
					*(*int32)(unsafe.Add(a, uint32(p))) = C
					*(*int32)(unsafe.Add(a, uint32(e+v))) = y
					e = e + 4
					h = h + 1
					continue
				}
				break
				break
			}
			d = d + 1
			continue
			break
		}
	} else {
		f = j
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			E = base.I32_div_s(D, int32(2))
			if E <= f {
				break
			}
			q = (f ^ -1) << 2
			c = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				if c < F {
					r = *(*int32)(unsafe.Add(a, uint32(l0)))
					i = 2
					G = *(*int32)(unsafe.Add(a, uint32(r+f<<(uint(i)%32))))
					s = G + c
					H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
					I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					J = *(*int32)(unsafe.Add(a, uint32(r+I<<(uint(i)%32)+q)))
					K = int32(*(*uint8)(unsafe.Add(a, uint32(J+c))))
					*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(K)
					L = *(*int32)(unsafe.Add(a, uint32(l0)))
					N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					O = *(*int32)(unsafe.Add(a, uint32(L+N<<(uint(i)%32)+q)))
					*(*uint8)(unsafe.Add(a, uint32(O+c))) = uint8(H)
					c = c + 1
					continue
				}
				break
				break
			}
			f = f + 1
			continue
			break
		}
	}
	m.StepsLeft = b
	return
}
func Fn8047(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	d = m.G0
	b = d - 160
	m.G0 = b
	m.StepsLeft = c - 1
	Fn1393(m)
	a = m.M
	c = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 8594288
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8409208
	m.StepsLeft = c - 1
	Fn1396(m, 2, b+144)
	a = m.M
	c = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 8691927
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8495145
	m.StepsLeft = c - 1
	Fn1396(m, 2, b+128)
	a = m.M
	c = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8594288
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8409000
	m.StepsLeft = c - 1
	Fn1396(m, 2, b+112)
	a = m.M
	c = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8594288
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8408909
	m.StepsLeft = c - 1
	Fn1396(m, 2, b+96)
	a = m.M
	c = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8594288
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8409170
	m.StepsLeft = c - 1
	Fn1396(m, 2, b+80)
	a = m.M
	c = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8665293
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8495130
	m.StepsLeft = c - 1
	Fn1396(m, 2, b - -64)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8594288
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8409092
	m.StepsLeft = c - 1
	Fn1396(m, 2, b+48)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8594288
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8409117
	m.StepsLeft = c - 1
	Fn1396(m, 2, b+32)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8594288
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8409093
	m.StepsLeft = c - 1
	Fn1396(m, 2, b+16)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8594288
	*(*int32)(unsafe.Add(a, uint32(b))) = 8409017
	m.StepsLeft = c - 1
	Fn1396(m, 2, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1395(m)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1449(m, l0)
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 160
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
}
func Fn8160(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aq, g, ar, I, as, k, d, at, au, l, av, J, K, z, A int32
	var L, N, aw, ax, O, n, P, o, Q, ay, B, R, az, C, aA, S int32
	var T, aB, aC, p, q, r, s, t, aD, aE, U, aF, c, V, aG, u int32
	var aH, aI, W, X, Y, D, v, w, Z, aJ, aK, aa, aL, x, aM, ab int32
	var aN, ac, ad, y, E, ae, aO, af, aP, ag, aQ, aR, ah, aS, h, ai int32
	var aT, F, aj, ak, aU, aV, al, i, G, aW, am, aX, aY, aZ, a0, a1 int32
	var j, a2, a3, an, e, a4, ao, H, a5, ap, a6, a7, a8, a9, ba, bb int32
	var bc int32
	f = 0
	aq = m.G0
	g = aq - 16
	m.G0 = g
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar != 2 {
		goto j
	}
	k = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 8 {
		goto k
	}
	B = d
l:
	R = 1
	if B == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)+4))
	p = R
	q = k
	r = 0
	s = az + 16
	t = 3
a:
	m.StepsLeft = b - 1
	Fn672(m, t, p, s, r, q)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
f:
	m.G0 = g + 16
	m.StepsLeft = b
	return
g:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	c = *(*int32)(unsafe.Add(a, uint32(aF-40)))
	switch U - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8637957, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto f
q:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = aE
	goto g
j:
	I = 2
	m.StepsLeft = b - 1
	Fn671(m, I, I)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as == 0 {
		p = 0
		q = f
		r = f
		s = f
		t = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	C = l0 - -64
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aA == 4 {
		goto r
	}
	T = 2
	m.StepsLeft = b - 1
	aB = Fn696(m, C, g+12, T)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB != 0 {
		goto q
	}
	p = T
	q = C
	r = 0
	s = f
	t = 9
	goto a
k:
	if d == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if l == d {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if av&1 != 0 {
		goto s
	}
	O = l
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(n == d)
	if n == d {
		o = P
		goto d
	}
	if n != 0 {
		O = n
		goto t
	}
	o = P
d:
	Q = o
u:
	if Q != 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, _consts[96]))
	B = ay
	goto l
s:
	J = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if J == 0 {
		goto v
	}
	K = J + 1
	z = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = K - 1
	L = 0
	N = base.B2i32(A != L)
	if A == L {
		o = N
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+288))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+z)))
	if ax != d {
		K = A
		z = z + 4
		goto w
	}
	o = N
	goto d
v:
	Q = 0
	goto u
m:
	p = R
	q = k
	r = 18
	s = f
	t = 9
	goto a
r:
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	U = S
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto f
o:
	ah = 0
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	if aS != 0 {
		goto x
	}
	j = ah
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = base.I32_div_s(a2, int32(2))
	if a3 <= j {
		goto h
	}
	an = (j ^ -1) << 2
	e = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e < a4 {
		goto A
	}
	j = j + 1
	goto y
p:
	m.StepsLeft = b - 1
	Fn8018(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8019(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
n:
	V = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	if aG != 0 {
		goto B
	}
	x = V
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM <= x {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(aN+x<<2)))
	ad = ab
	y = 0
	E = ab - 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y < ad>>1 {
		goto E
	}
	x = x + 1
	goto C
i:
	goto e
B:
	u = V
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH <= u {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	W = 2
	X = *(*int32)(unsafe.Add(a, uint32(aI+u<<(uint(W)%32))))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = 0
	v = X
	w = X + Y<<(uint(W)%32) - 4
	Z = Y
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(D < Z>>1) {
		u = u + 1
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	aa = 4
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = D + 1
	v = v + aa
	w = w - aa
	Z = aL
	goto G
E:
	ae = y + ac
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = E + ac
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aO)
	ag = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = aQ
	y = y + ag
	E = E - ag
	goto D
h:
	goto e
x:
	h = ah
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = base.I32_div_s(ai, int32(2))
	if aT <= h {
		goto h
	}
	F = 2
	aj = (h ^ -1) << (uint(F) % 32)
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	aU = *(*int32)(unsafe.Add(a, uint32(aj+(ak+ai<<(uint(F)%32)))))
	aV = *(*int32)(unsafe.Add(a, uint32(ak+h<<(uint(F)%32))))
	al = 0
	i = al
	G = al
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if !(G < aW) {
		h = h + 1
		goto H
	}
	am = i + aV
	aX = *(*int32)(unsafe.Add(a, uint32(am)))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(aY+aZ<<2+aj)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+i)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a1
	*(*int32)(unsafe.Add(a, uint32(i+aU))) = aX
	i = i + 4
	G = G + 1
	goto I
A:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	H = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(ao+j<<(uint(H)%32))))
	ap = a5 + e
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(ao+a7<<(uint(H)%32)+an)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+e))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(ba+bb<<(uint(H)%32)+an)))
	*(*uint8)(unsafe.Add(a, uint32(bc+e))) = uint8(a6)
	e = e + 1
	goto z
}
func Fn8170(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, P, c, w, x, y, Q, z, f, d, R, S, g, T, A, B int32
	var q, r, C, D, U, V, E, h, F, i, G, W, s, H, t, X int32
	var I, J, Y, Z, aa, j, k, l, n, o, ab, ac, p, ad, u, K int32
	var v, L, ae, af, N, O int32
	e = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	w = 3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-w) <= 4294967293 {
		goto f
	}
	f = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[96]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 8 {
		goto g
	}
	s = d
h:
	H = 1
	if s != 0 {
		goto i
	}
	j = H
	k = 9
	l = f
	n = e
	o = 18
a:
	m.StepsLeft = b - 1
	Fn672(m, k, j, n, o, l)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(ad-40)))
	if p == -1 {
		goto k
	}
	v = p
l:
	if base.B2i32(u == 0)|base.B2i32(30 < uint32(v)) != 0 {
		goto m
	}
	L = v << 2
	ae = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[98]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100]))) = af
	N = 1
n:
	if N != 0 {
		goto o
	}
	O = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	goto j
q:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = ac
	goto b
f:
	y = 1
	m.StepsLeft = b - 1
	Fn671(m, y, 2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		z = 0
		j = z
		k = y
		l = e
		n = e
		o = z
		goto a
	}
e:
	m.StepsLeft = b
	return
i:
	aa = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = H
	k = 3
	l = f
	n = aa + 16
	o = 0
	goto a
c:
	if x == 1 {
		goto r
	}
	t = l0 - -64
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if X == 4 {
		goto s
	}
	J = 2
	m.StepsLeft = b - 1
	Y = Fn696(m, t, c+12, J)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	if Y != 0 {
		goto q
	}
	j = J
	k = 9
	l = t
	n = e
	o = 0
	goto a
g:
	if d == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if g == d {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if T&1 != 0 {
		goto t
	}
	E = g
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(h == d)
	if h == d {
		i = F
		goto d
	}
	if h != 0 {
		E = h
		goto u
	}
	i = F
d:
	G = i
v:
	if G != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[96]))
	s = W
	goto h
t:
	A = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if A == 0 {
		goto w
	}
	B = A + 1
	q = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = B - 1
	C = 0
	D = base.B2i32(r != C)
	if r == C {
		i = D
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+288))
	V = *(*int32)(unsafe.Add(a, uint32(U+q)))
	if V != d {
		B = r
		q = q + 4
		goto x
	}
	i = D
	goto d
w:
	G = 0
	goto v
r:
	p = 3
	goto b
s:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	p = I
	goto b
k:
	K = 3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	v = K
	goto l
m:
	N = 0
	goto n
o:
	O = 3
	goto p
}
func Fn8331(m *base.Module, l0 int32, l1 int32) {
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
	Fn8327(m, l1, 10881600, y-x)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8327(m, l1, c+6, 10)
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
func Fn8333(m *base.Module, l0 int32, l1 int32) {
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
	Fn8327(m, l1, 10881600, s-r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8327(m, l1, c+6, 10)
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
func Fn8426(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>18)&63)+uint32(_consts[101]))))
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>12)&63)+uint32(_consts[101]))))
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
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&63)+uint32(_consts[101]))))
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j&63)+uint32(_consts[101]))))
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
func Fn8435(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = 10885312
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
	s = int32(*(*int8)(unsafe.Add(b, uint32(g-r*q)+uint32(_consts[102]))))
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
func Fn8500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(r)%32))+uint32(_consts[103]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(h<<(uint(r)%32))+uint32(_consts[104]))))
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
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[105]))))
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
func Fn8539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = int32(*(*uint16)(unsafe.Add(a, uint32((g*157+f+t)<<1)+uint32(_consts[106]))))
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
func Fn8653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	s = Fn8421(m, l2, c+12, c+8, l1)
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(u)
	j = l + 1
	goto d
g:
	g = 0
	i = 11568656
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
	Fn8668(m, d, 4673, l2)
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
	C = Fn8421(m, l2, c+12, c+8, h)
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
func Fn8659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = 10884968
		goto d
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(5 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&44 == 0) != 0 {
		goto e
	}
	k = 10884968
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
	c = Fn4958(m)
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
	q = 4697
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
	if base.B2i32(e == 10885016)|base.B2i32(e == 10884968) != 0 {
		i = 11569328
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
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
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
func Fn8718(m *base.Module, l0 int32, l1 int32) {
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
	l = Fn689(m, g, k)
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
	Fn672(m, s, v, 0, u, t)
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
	Fn671(m, j, j)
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
	o = Fn4505(m)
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
	Fn4648(m, d)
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
	i = Fn4988(m, h+16, C)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	R = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	N = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3
	m.StepsLeft = b - 1
	q = Fn8671(m, c+8, p, i)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = q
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
	Fn4930(m, i)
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
	H = Fn780(m, e, o)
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
func Fn8756(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn689(m, f, o)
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
	Fn672(m, x, w, 0, v, u)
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
	y = Fn8721(m, e, 3)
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
	A = Fn8757(m, z, g+16, R, y)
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
	Fn671(m, 2, 3)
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
	J = Fn696(m, h, d+12, q)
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
	t = Fn689(m, i, s)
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
	Fn679(m, 2, 8433510, 0)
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
func Fn8765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	U = Fn8737(m, l0, e, n-(h+e), l5)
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
func Fn8789(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var k, r, d, l, n, o, f, e, p, g, j, s, t, u, q, h int32
	var i, v, w, x, a int32
	if l1 == 11556944 {
		goto c
	}
	v = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	m.StepsLeft = b - 1
	w = Fn8768(m, l0+16, v, l1)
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
	p = int32(*(*uint8)(unsafe.Add(c, uint32(o&63)+uint32(_consts[113]))))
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
func Fn8798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*(*int32)(unsafe.Add(b, _consts[114])) = 2
	*(*int32)(unsafe.Add(b, _consts[115])) = 11662016
	*(*int32)(unsafe.Add(b, _consts[116])) = s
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
	av = *(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[117])))
	if av != s {
		t = ae
		goto m
	}
	aw = *(*int64)(unsafe.Add(b, uint32(t)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(b, _consts[115])) = aw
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
	Y = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[119])))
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
	ap = Fn10497(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aq = Fn10497(m, G)
	b = m.M
	a = m.StepsLeft
	if ap == aq {
		goto e
	}
	p = i
	q = j
a:
	m.StepsLeft = a - 1
	ar = Fn10497(m, q)
	b = m.M
	a = m.StepsLeft
	as = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	at = Fn10497(m, as)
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
	S = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[119])))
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
	ak = Fn10497(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	al = Fn10497(m, D)
	b = m.M
	a = m.StepsLeft
	if ak == al {
		goto f
	}
	n = g
	o = h
c:
	m.StepsLeft = a - 1
	am = Fn10497(m, o)
	b = m.M
	a = m.StepsLeft
	an = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	ao = Fn10497(m, an)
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
	L = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[120])))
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
	af = Fn10497(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ag = Fn10497(m, A)
	b = m.M
	a = m.StepsLeft
	if af == ag {
		goto h
	}
	k = e
	l = f
d:
	m.StepsLeft = a - 1
	ah = Fn10497(m, l)
	b = m.M
	a = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	aj = Fn10497(m, ai)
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
	*(*int32)(unsafe.Add(b, _consts[116])) = 0
	m.StepsLeft = a
	return -1
}
func Fn8855(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn4505(m)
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
	r = Fn4551(m, h, c)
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
	x = Fn4551(m, w, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn4385(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn4594(m, z, 1)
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
	E = Fn4551(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d-4)))
	G = *(*int32)(unsafe.Add(a, _consts[121]))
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
	K = Fn4551(m, J, c)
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
	Fn670(m)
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
func Fn8994(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	s = Fn709(m, q, 8633190, c)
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
	Fn8825(m, j, E)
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
	X = Fn8995(m, h)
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
	Fn8996(m, h)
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
	Fn4470(m, i, 8591515, i)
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
	Fn8825(m, j, J)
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
func Fn9003(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, o, x, p, c, y, z, A, B, C, q, r, f, D, g int32
	var s, t, E, d, F, h, G, u, H, I, v, J, K, w, L, N int32
	var O, P, Q, i, j, k, l, R int32
	_ = L
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto g
	}
	p = 9
	c = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 7 {
	case 0:
		q = 1
		goto h
	case 1:
		goto i
	default:
	}
	q = 0
h:
	r = q
j:
	if r == 0 {
		goto k
	}
	f = 1
	if n == f {
		d = f
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch D - 2 {
	case 0:
		goto l
	case 1:
		d = f
		goto c
	default:
	}
	g = 2
	s = l0 - -64
	m.StepsLeft = b - 1
	t = Fn693(m, s, g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if t == 2 {
		i = s
		j = p
		k = g
		l = g
		goto b
	}
	d = base.B2i32(t != 0)
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F != 7 {
		v = d
		goto d
	}
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if u&65280 == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn672(m, j, k, 0, l, i)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	o = 1
	m.StepsLeft = b - 1
	Fn671(m, o, 2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		i = e
		j = o
		k = e
		l = e
		goto b
	}
a:
	m.StepsLeft = b
	return
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	B = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	C = Fn4716(m, A, B)
	a = m.M
	b = m.StepsLeft
	r = C
	goto j
k:
	i = c
	j = p
	k = 1
	l = 10
	goto b
e:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	P = Fn4572(m, O)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	J = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	if v&1 != 0 {
		goto m
	}
	w = 4841
n:
	m.StepsLeft = b - 1
	L = Fn9002(m, c, w, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 7 {
		goto e
	}
	v = 0
	goto d
m:
	w = 4840
	goto n
}
func Fn9030(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	f = Fn3158(m, h, 8, s)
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
	d = Fn4978(m, c&-8+24)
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
	A = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn9032(m, l0)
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
	I = *(*int32)(unsafe.Add(a, _consts[25]))
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	J = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	K = Fn527(m, J, 0, 8715168, e)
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
func Fn9085(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn693(m, l, k)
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
	Fn672(m, p, q, 0, r, o)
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
	Fn671(m, j, i)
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
	H = Fn9048(m, c-4168)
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
	Fn2999(m, J, 18, l1)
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
	Fn2999(m, P, 13, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9112(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn709(m, q, 8619166, b)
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
	l = Fn9113(m, B, k, 3)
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
	D = Fn9114(m, k, base.I32_extend8_s(h), base.I32_extend8_s(j), l, l1)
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
	Fn4470(m, f, 8576671, f)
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
	Fn679(m, 1, 8470330, 0)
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
	Fn679(m, 2, 8470330, 0)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9172(m *base.Module, l0 int32, l1 int32) {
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
	au = Fn709(m, at, 8513353, d+16)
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
	ax = *(*int32)(unsafe.Add(b, _consts[124]))
	m.StepsLeft = a - 1
	ay = Fn527(m, ax, 0, 8560534, d)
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
func Fn9201(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn4978(m, (I-int32(uint32(J^-1)>>30)&1)<<4+112)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), int32(64))
	f = c - -64
	m.StepsLeft = b - 1
	Fn4356(m, f, l0)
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
	O = *(*int32)(unsafe.Add(a, _consts[65]))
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
	Fn4504(m, c, D, 5075, D)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[125]))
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
	F = Fn4501(m, l0+44, 8520067, 7)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto m
	}
	n = 0
n:
	W = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = *(*int32)(unsafe.Add(a, _consts[125]))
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
	ah = Fn9159(m, c, l1+-64)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn9220(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn709(m, v, 8389197, c)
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
	D = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	Fn682(m, D, 1, 8560551, 0)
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
	Fn9205(m, z, A)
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
	Fn4647(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	Fn682(m, N, 1, 8422192, 0)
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
	Fn4647(m, c+16)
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
func Fn9234(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn709(m, y, 8389129, c)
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
	B = *(*int32)(unsafe.Add(a, _consts[126]))
	m.StepsLeft = b - 1
	Fn682(m, B, 1, 8560551, 0)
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
	d = Fn4953(m)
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
	Fn9205(m, n, D)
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
func Fn9352(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, U, d, V, w, x, W, h, y, X, Y, i, z, A, B, C int32
	var D, E, F, Z, aa, G, ab, j, k, H, I, J, l, K, L, ac int32
	var N, ad, ae, O, af, c, n, o, ag, ah, f, p, ai, e, P, aj int32
	var ak, al, am, an, ao, ap, aq, ar, q, r, as, at, au, av, aw, ax int32
	var s, t, Q, ay, R, az, aA, aB, aC, aD, S, g, aE, aF, u, T int32
	var aG int32
	v = 0
	U = m.G0
	d = U - 80
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	w = 1
	if V != w {
		goto h
	}
	y = l0 + 48
	m.StepsLeft = b - 1
	X = Fn707(m, y, d+32, d+12, d+8)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		goto j
	}
	z = 9
k:
	if i != 0 {
		goto l
	}
	A = 12
m:
	B = y
	C = A
	D = z
	E = i
	F = 1
n:
	m.StepsLeft = b - 1
	Fn672(m, D, F, E, C, B)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
d:
	m.G0 = d + 80
	m.StepsLeft = b
	return
i:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ab != 17 {
		goto f
	}
	j = G + 16
	k = 8510448
	H = 17
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I == J {
		goto p
	}
	L = I - J
q:
	if L != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn708(m, d+12)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	N = 0
	m.StepsLeft = b - 1
	Fn10345(m, N, 8192, 8698349, N)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[25]))
	if ae != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[127]))
	if O != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
h:
	x = 1
	m.StepsLeft = b - 1
	Fn671(m, x, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		h = 0
		B = h
		C = h
		D = w
		E = v
		F = h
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
f:
	c = d + 12
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[127]))
	if o == n {
		u = n
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+16))
	f = ah
	p = ag * 24
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto u
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ai == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if P == 0 {
		goto v
	}
w:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ak != al {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am != an {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao != ap {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if P == aq {
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	ar = Fn767(m, e, c)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		g = f
		goto c
	}
a:
	S = 24
	f = f + S
	p = p - S
	goto t
p:
	l = 1
	K = H - l
	if K != 0 {
		j = j + l
		k = k + l
		H = K
		goto o
	}
	L = 0
	goto q
r:
	m.StepsLeft = b - 1
	Fn4566(m, O)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto s
e:
	if u != 0 {
		goto x
	}
	T = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	m.StepsLeft = b - 1
	Fn708(m, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto d
z:
	if g == 0 {
		u = n
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, _consts[127]))
	m.StepsLeft = b - 1
	Fn4558(m, aE, g)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	u = 1
	goto e
c:
	goto z
u:
	g = 0
	goto c
A:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if as&4 == 0 {
		goto g
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+6)))
	if at&4 == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au != av {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aw != ax {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if s == t {
		g = f
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Q != ay {
		goto a
	}
	R = 16
	m.StepsLeft = b - 1
	az = Fn10583(m, s+R, t+R, Q)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		g = f
		goto c
	}
	goto a
v:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aj == 0 {
		goto A
	}
	goto w
g:
	if q != r {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aA != aB {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aC == aD {
		g = f
		goto c
	}
	goto a
x:
	T = 3
	goto y
}
func Fn9426(m *base.Module, l0 int32, l1 int32) {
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
	K = Fn709(m, J, 8607212, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[128]))
	if t != 0 {
		goto f
	}
	u = 12716208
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
	x = 8682340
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
	S = Fn10497(m, s)
	a = m.M
	b = m.StepsLeft
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	m.StepsLeft = b - 1
	U = Fn10497(m, T)
	a = m.M
	b = m.StepsLeft
	if S-U != 0 {
		goto c
	}
	D = 0
	m.StepsLeft = b - 1
	c = Fn9564(m, l, w, D, 2, D)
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
	P = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ae = *(*int32)(unsafe.Add(a, _consts[28]))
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
	Q = Fn10497(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn10497(m, p)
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
	i = Fn4978(m, h&-8+24)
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
	Fn4930(m, c)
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
func Fn9485(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn709(m, r, 8719257, d+-32)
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
	A = Fn10604(m, l, 8682406)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		o = k
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn1424(m, l)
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
	D = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	E = Fn527(m, D, 0, 8444989, d+-48)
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
	x = *(*int32)(unsafe.Add(a, _consts[129]))
	j = 0
	m.StepsLeft = b - 1
	y = Fn527(m, x, j, 8424986, j)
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
	e = Fn3160(m, o+16, 8608286, f, f, f)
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
	Fn9482(m, i, p, 0, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, q)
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
	I = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	J = Fn527(m, I, 0, 8534809, c)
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
func Fn9490(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, q, r, f, s, t, d, e, u, g, v, w, h, x int32
	var y, i, z, A, B, C, j, D, E, F, G, k, H, I, J, l int32
	var K, L, N, O, P, n, Q, R, S, T, U int32
	_, _, _, _, _ = v, z, F, O, R
	o = m.G0
	c = o - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 40
	m.StepsLeft = b - 1
	q = Fn709(m, p, 8389199, c+32)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(f)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	d = f - t
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e)+236)))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if h&128|base.B2i32(x != 1) == 0 {
		goto e
	}
	if h&256 == 0 {
		k = e
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn9380(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if B != -1 {
		k = j
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	F = Fn527(m, E, 0, 8539552, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	u = *(*int32)(unsafe.Add(a, _consts[129]))
	g = 0
	m.StepsLeft = b - 1
	v = Fn527(m, u, g, 8424986, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, _consts[129]))
	i = 0
	m.StepsLeft = b - 1
	z = Fn527(m, y, i, 8394456, i)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	H = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	I = Fn9491(m, k+208, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l)+236)))
	L = K | 2
	*(*uint16)(unsafe.Add(a, uint32(l)+236)) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	O = Fn9547(m, N, c+44)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	Q = *(*int32)(unsafe.Add(a, _consts[132]))
	m.StepsLeft = b - 1
	R = Fn527(m, Q, 0, 8461360, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4930(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, g, h, e, i, j, f, k, l, n, r, s, o, t, u int32
	var p, v, w, d int32
	_, _ = t, v
	q = m.G0
	b = q - 80
	m.G0 = b
	if l2 != 0 {
		goto d
	}
e:
	g = 9
	h = 8480200
	if l0 != 0 {
		goto f
	}
	i = h
	j = g
g:
	if l1 != 0 {
		goto h
	}
	k = g
	l = h
i:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 11705232
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 11703264
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 11703248
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	n = k + j + 6643
	*(*int32)(unsafe.Add(a, uint32(b+24))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11702496
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 11700512
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 11700496
	m.StepsLeft = c - 1
	r = Fn4447(m, n, 8454262, b)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto e
c:
	d = 0
	goto b
j:
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	p = 0
	m.StepsLeft = c - 1
	v = Fn4445(m, l2, p, 8578027, b+48)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = p
	goto b
k:
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	o = 0
	m.StepsLeft = c - 1
	t = Fn4445(m, l2, o, 8577924, b - -64)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = o
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 401 <= uint32(e) {
		goto k
	}
	i = l0 + 16
	j = e
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 401 <= uint32(f) {
		goto j
	}
	k = f
	l = l1 + 16
	goto i
a:
	m.StepsLeft = c
	return 0
}
func Fn9593(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn4505(m)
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
	K = Fn4539(m, I, J, d)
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn670(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[25]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8425164, j)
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
	s = *(*int32)(unsafe.Add(a, _consts[133]))
	if r == s {
		goto c
	}
	goto k
g:
	y = *(*int32)(unsafe.Add(a, _consts[65]))
	z = *(*int32)(unsafe.Add(a, uint32(y+g)))
	h = z
	goto h
}
func Fn9617(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, c, y, z, A, B, C, D, E, F, G, i, H, j int32
	var I, e, k, l, n, g, J, K, L, f, o, p, q, r, s, N int32
	var O, P, h, t, u, Q, v, R, S, T, U int32
	_ = E
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(x-32)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	B = Fn709(m, z, 8508390, d)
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
	G = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if G == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if j == 0 {
		goto e
	}
	g = j
f:
	J = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if J == 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, _consts[16])) = Q
	v = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn491(m, l1, v, R, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = A
	T = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = u
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = t
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	D = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	E = Fn506(m, D, 8465161, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	N = *(*int32)(unsafe.Add(a, uint32(f)+48))
	O = *(*int32)(unsafe.Add(a, uint32(N)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = c + 144
	h = f
	t = p
	u = O
	goto k
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)+48))
	H = *(*int32)(unsafe.Add(a, uint32(i)+32))
	q = c
	r = i + 32
	s = H
	goto j
e:
	I = *(*int32)(unsafe.Add(a, uint32(c)+128))
	e = I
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
	K = Fn205(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
	goto h
}
func Fn9640(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = 12724648
c:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	z = Fn718(m, l1, y)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	n = Fn4952(m)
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
	q = 12724652
k:
	i = base.B2i32(d != 1022)
	j = 1
	k = p
	l = q
	goto c
j:
	q = 12724656
	goto k
f:
	i = u
	j = v
	k = p
	l = 12724652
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
func Fn9735(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, x, y, z, f, d, h, A, B, i, C, j, D, E, k int32
	var g, F, l, G, e, n, o, p, H, q, I, J, r, s, t, K int32
	var L, N, u, O, P, Q, R, v, S, T, U, V, W, X, Y, Z int32
	_ = X
	w = m.G0
	c = w - 48
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 44
	m.StepsLeft = b - 1
	y = Fn709(m, x, 8627875, c+16)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if d == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	if d != D {
		e = 0
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(E)+100))
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if g != F {
		e = 0
		goto d
	}
	l = 16
	m.StepsLeft = b - 1
	G = Fn4695(m, j+l, g, k+l, g)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(G == 0)
d:
	n = f - 24
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = 0
	if base.B2i32(o == p)|base.B2i32(e == p) != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(f-32)))
	m.StepsLeft = b - 1
	q = Fn182(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if q != 0 {
		goto g
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	r = J
h:
	s = 0
	if e&base.B2i32(r == s) == s {
		goto c
	}
	t = c + 24
	m.StepsLeft = b - 1
	K = Fn718(m, t, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	u = Fn182(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn9622(m, d, u, 0, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, t)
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
e:
	h = *(*int32)(unsafe.Add(a, _consts[25]))
	if h != 0 {
		goto i
	}
j:
	i = 0
	m.StepsLeft = b - 1
	Fn4470(m, i, 8425164, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	B = *(*int32)(unsafe.Add(a, _consts[133]))
	if A == B {
		goto b
	}
	goto j
g:
	m.StepsLeft = b - 1
	Fn9622(m, d, q, 0, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
c:
	R = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	v = Fn4502(m, d+44, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if v != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	W = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	X = Fn527(m, W, 0, 8406120, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
f:
	r = o
	goto h
k:
	m.StepsLeft = b - 1
	Fn9622(m, d, v, 0, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9868(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn709(m, C, 8627875, c+32)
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
	K = *(*int32)(unsafe.Add(a, _consts[65]))
	s = *(*int32)(unsafe.Add(a, uint32(K+r)))
	if s != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	L = Fn711(m, d)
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
	T = Fn10583(m, h+16, e+16, x)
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
	Fn9869(m, d, af, A, l1)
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
	p = *(*int32)(unsafe.Add(a, _consts[25]))
	if p != 0 {
		goto q
	}
r:
	q = 0
	m.StepsLeft = b - 1
	Fn4470(m, q, 8425164, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
q:
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[133]))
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
	O = Fn4485(m, e)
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
	W = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	X = Fn527(m, W, 0, 8405963, c)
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
	ac = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	ad = Fn527(m, ac, 0, 8542866, c+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9942(m *base.Module) int32 {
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if s != 10 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[135]))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if u != 7 {
		goto c
	}
	j = d + 4
	m.StepsLeft = b - 1
	Fn9943(m, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 8
	w = *(*int32)(unsafe.Add(a, _consts[135]))
	m.StepsLeft = b - 1
	Fn1909(m, d+k, w+k, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn1918(m, y)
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
	h = Fn4983(m, c, 1, e, 24)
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
	J = *(*int32)(unsafe.Add(a, _consts[28]))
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
	f = Fn4978(m, e&-8+24)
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
func Fn9944(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, l, n, g, o, h, i, p, q, r, s, t, u, v int32
	var w, x, e, y, z, A, B, C, D, j, E, f int32
	var F int64
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 5642809480346686303
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	g = c + 4
	m.StepsLeft = b - 1
	Fn9945(m, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = c + 8
	m.StepsLeft = b - 1
	i = Fn1894(m, h, c+28, l0+l1, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1888(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if i == 0 {
		goto c
	}
d:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if t != 0 {
		goto e
	}
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if v == 1 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, _consts[134])) = 778
	z = 12724976
	*(*int32)(unsafe.Add(a, _consts[135])) = e
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = F
	m.StepsLeft = b - 1
	Fn4538(m, 12716056, d, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if C&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	j = D - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	f = 0
	m.StepsLeft = b
	return f - base.B2i32(i == f)&base.B2i32(l1 != f)
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn4647(m, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	goto d
e:
	m.StepsLeft = b - 1
	Fn4647(m, 12724976)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	w = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	goto h
}
func Fn9947(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9945(m, c+28)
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
	d = Fn4978(m, e&120+24)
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
	j = Fn1893(m, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn1894(m, j, c+24, g, i)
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
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn9948(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	G = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn1888(m, G)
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
	Fn9948(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn1888(m, J)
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
	Fn9938(m, d, c+8)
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
	Fn4930(m, d)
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
func Fn9974(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, n, o, p, q, r, g, e, f, s, h, i, t, c int32
	var u, v, w, x, y, z, A, B, j, C int32
	var D, E int64
	_ = y
	k = m.G0
	d = k - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	n = Fn709(m, l, 8719274, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	q = Fn9969(m, 8519221, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto c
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
	g = *(*int32)(unsafe.Add(a, _consts[136]))
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	h = f + 16
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(i)
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if t == i {
		goto b
	}
	m.StepsLeft = b - 1
	c = Fn4955(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+33)) = uint8(v)
	D = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	w = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	y = Fn318(m, c, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	j = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
d:
	base.MemoryCopy(m, h, g+16, e)
	goto e
}
func Fn10086(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, n, o, p, w, d, x, y, c, z, e, A, q, B, C int32
	var D, E, F, f, G, g, H, I, h, J, K, L, r, s, t, j int32
	var N, u, v, O, P, Q, k, R int32
	i = 0
	l = l0 - 72
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == i {
		d = i
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		d = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if p == 0 {
		d = i
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = base.B2i32(w&-5 == 9)
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	m.StepsLeft = b - 1
	c = Fn10034(m, x, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0-68)))
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	f = F
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	g = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	if g != 0 {
		goto h
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if h != 0 {
		goto j
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if s == r {
		k = r
		goto d
	}
	if d != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	P = Fn5448(m, O, f, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = P
d:
	m.StepsLeft = b - 1
	Fn6183(m, c, k, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		m.StepsLeft = b
		return c + 72
	}
a:
	m.StepsLeft = b
	return 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	q = Fn5444(m, A, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6185(m, c, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = q
	goto c
g:
	f = 0
	goto c
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if H&64 == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	goto i
m:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	goto n
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if J&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	goto k
o:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
	goto p
l:
	if f == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t == 0 {
		goto e
	}
	j = t
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if N == 1 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if u != 0 {
		j = u
		goto q
	}
e:
	v = 0
s:
	k = v
	goto d
r:
	v = j
	goto s
}
func Fn10190(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, q, r, d, s, t, g, u, v, h, w, i int32
	var j, e, f, x, k, y, z int32
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	m.StepsLeft = b - 1
	p = Fn709(m, n, 8513297, c)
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
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch s - 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	default:
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8418924, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(d-276)))
	m.StepsLeft = b - 1
	e = Fn10596(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	k = f + 16
	if e != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(y)
	goto a
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d-9))))
	if w != 0 {
		goto j
	}
	i = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto a
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d-11))))
	if v != 0 {
		goto l
	}
	h = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(d-28)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto a
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d-8))))
	if t != 0 {
		goto n
	}
	g = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto a
n:
	g = 3
	goto o
l:
	h = 3
	goto m
j:
	i = 3
	goto k
h:
	base.MemoryCopy(m, k, j, e)
	goto i
}
func Fn10303(m *base.Module, l0 int32, l1 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[141]))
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
	v = Fn710(m, s, i, 8437582, d+-48)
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
	B = Fn10729(m, A, k, k)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g = -1
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	h = Fn10275(m, e, F)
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
	q = Fn10256(m, e)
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
	Fn4470(m, j, 8424944, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8423347
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	if C == 8 {
		goto l
	}
	l = 2
m:
	m.StepsLeft = b - 1
	Fn679(m, l, 8500683, c)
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
	o = Fn10266(m, e, n)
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
func Fn10319(m *base.Module, l0 int32, l1 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[141]))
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
	u = Fn710(m, r, h, 8437582, d+-48)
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
	A = Fn10729(m, z, j, j)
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
	n = Fn10279(m, f, E)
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
	o = Fn10266(m, f, l)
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
	p = Fn10261(m, f)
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
	Fn4470(m, i, 8424944, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8553041
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	if B == 8 {
		goto j
	}
	k = 2
k:
	m.StepsLeft = b - 1
	Fn679(m, k, 8500683, c)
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
func Fn10322(m *base.Module, l0 int32, l1 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[141]))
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
	u = Fn710(m, r, h, 8437582, d+-48)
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
	A = Fn10729(m, z, j, j)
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
	n = Fn10280(m, f, E)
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
	o = Fn10266(m, f, l)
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
	p = Fn10262(m, f)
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
	Fn4470(m, i, 8424944, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8553041
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	if B == 8 {
		goto j
	}
	k = 2
k:
	m.StepsLeft = b - 1
	Fn679(m, k, 8500683, c)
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
func Fn10378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[142]))
	if uint32(k) < uint32(h) {
		n = h
		o = k
		goto b
	}
	g = h
g:
	m.StepsLeft = b - 1
	v = Fn4996(m, g)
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
	x = *(*int32)(unsafe.Add(a, _consts[75]))
	y = *(*int32)(unsafe.Add(a, uint32(x+140)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8689039, c+16)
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
	B = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	C = Fn4501(m, B, 8420240, 16)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	p = *(*int32)(unsafe.Add(a, uint32(D)+20))
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	e = Fn4928(m, d&-8+24)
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
	G = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[143])) = G
	i = q
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8689115, c)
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
	f = Fn331(m, l1, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[142]))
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
	*(*int32)(unsafe.Add(a, _consts[143])) = g
	i = 0
	goto d
h:
	base.MemoryCopy(m, r, p+16, d)
	goto i
}
func Fn10416(m *base.Module, l0 int32, l1 int32) int32 {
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
		*(*int32)(unsafe.Add(a, _consts[33])) = h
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
			t = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[144])))
			*(*int32)(unsafe.Add(a, uint32(l1+24))) = t
			g = f
		}
	}
	m.G0 = b - -64
	m.StepsLeft = e
	return g
}
func Fn10529(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
		Fn10620(m, a+32, l1, l2, 0, 9222809086901354496)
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
			Fn10620(m, a+16, l, k, 0, 9222809086901354496)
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
			Fn10620(m, a - -64, l1, l2, 0, 32088147345014784)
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
				Fn10620(m, a+48, o, n, 0, 32088147345014784)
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
	Fn10620(m, a, e, f, 0, base.I64_extend_i32_u(d+16383)<<48)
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
func Fn10674(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	A = Fn689(m, s, z)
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
	Fn672(m, n, l, i, j, k)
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
	ac = Fn718(m, l1, ab)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(b, uint32(l1)))
	P = 0
	m.StepsLeft = a - 1
	af = Fn1124(m, ae-8, p, q, P, o, P)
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
	Fn4647(m, l1)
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
	Fn671(m, 0, 2)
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
	O = *(*int32)(unsafe.Add(b, _consts[145]))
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
	c = *(*int32)(unsafe.Add(b, _consts[145]))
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
func Fn10705(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, l, A, n, o, B, C, d, D, E, F, G, p, q int32
	var r, s, e, f, H, t, u, I, J, g, h, i, j, K, L, k int32
	var N, v, O, P, Q, R, w, S, x int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto e
	}
	o = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 9 {
		goto f
	}
g:
	p = 1
	q = *(*int32)(unsafe.Add(a, _consts[25]))
	if q != 0 {
		goto h
	}
	r = 9
i:
	if q != 0 {
		goto j
	}
	s = 14
k:
	g = p
	h = r
	i = o
	j = s
b:
	m.StepsLeft = b - 1
	Fn672(m, h, g, 0, j, i)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if k == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Q = Fn3129(m, f, l2, 2, c+8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = Q
n:
	m.StepsLeft = b - 1
	Fn3053(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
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
	k = L
	goto c
e:
	l = 2
	m.StepsLeft = b - 1
	Fn671(m, l, l)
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
d:
	e = l0 - -64
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto r
	}
	u = 2
	m.StepsLeft = b - 1
	I = Fn696(m, e, c+12, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto q
	}
	g = u
	h = 9
	i = e
	j = 0
	goto b
f:
	C = *(*int32)(unsafe.Add(a, _consts[37]))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[38]))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == F {
		goto d
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	r = p
	goto i
j:
	s = 0
	goto k
r:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	k = t
	goto c
m:
	v = 0
	m.StepsLeft = b - 1
	O = Fn3129(m, f, l2, v, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = O
	goto n
o:
	x = -1
	goto p
}
func Fn10715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3264(m, l0)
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
	x = Fn4686(m, c)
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
	Fn4663(m, 18)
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
