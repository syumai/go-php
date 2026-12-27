package p80

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p74"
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
	Fn17465(m)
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
	Fn17476(m, o, 13455840, as)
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
	base.MemoryCopy(m, u+13455848, int32(21844464), v)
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
	Fn17682(m, aB)
	a = m.M
	b = m.StepsLeft
	goto z
A:
	if w == 0 {
		B = 0
		goto B
	}
	m.StepsLeft = b - 1
	Fn17682(m, w)
	a = m.M
	b = m.StepsLeft
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	C = 0
	goto C
D:
	m.StepsLeft = b - 1
	Fn17682(m, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto E
F:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn17682(m, aD)
	a = m.M
	b = m.StepsLeft
	goto G
}
func Fn136(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4471(m, 1, 8666740, f)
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
	c = Fn4984(m, k)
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
	w = Fn4506(m, l1+44, 8517721, 11)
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
	E = Fn4934(m, 24)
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
	Fn4471(m, 1, 8642763, 0)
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
	Fn4471(m, 1, 8470984, 0)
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
	Fn4936(m, c)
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
	e = Fn4934(m, 12)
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
	c = Fn4735(m, J, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	L = Fn4542(m, 13339352, c, d)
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
	Fn17682(m, c)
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
func Fn275(m *base.Module, l0 int32, l1 int32) {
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
	Fn672(m, 0, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn673(m, 1, e, e, e, e)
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
	d = *(*int32)(unsafe.Add(a, _consts[10]))
	if d == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if o&4 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	if r != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+184))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = i
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = i
	x = *(*int32)(unsafe.Add(a, _consts[14]))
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
	Fn272(m, c)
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
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	Fn4475(m, l, 8538478, 0)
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
	p = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	Fn4475(m, p, 8538439, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	s = *(*int32)(unsafe.Add(a, _consts[11]))
	m.StepsLeft = b - 1
	Fn4475(m, s, 8417941, 0)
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
	Fn17897(m, 8463977)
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
	ak = *(*int32)(unsafe.Add(a, _consts[15]))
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
	ac = *(*int32)(unsafe.Add(a, _consts[15]))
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
	U = *(*int32)(unsafe.Add(a, _consts[15]))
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
	L = *(*int32)(unsafe.Add(a, _consts[15]))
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
		t = 8596925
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
	Fn679(m, l1, 8579697, c)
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
	t = 8638543
	goto g
F:
	g = 8651226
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
		x = 8596925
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
	Fn679(m, l1, 8579548, d)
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
	x = 8638543
	goto h
K:
	h = 8651226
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
		B = 8596925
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
	Fn679(m, l1, 8577927, e)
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
	B = 8638543
	goto i
P:
	i = 8651226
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
		F = 8596925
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
	Fn679(m, l1, 8579510, f)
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
	F = 8638543
	goto j
U:
	j = 8651226
	goto f
W:
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	j = ao + 16
	goto f
}
func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, k, f, g, l, n, o, p, q, r, s, t, i, u, v, j int32
	var e int32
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
	if g == 3 {
		goto i
	}
b:
	e = 0
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
i:
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	e = j
	goto a
c:
	e = 1
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	p = Fn4726(m, o, l1, f+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	switch p {
	case 0:
		goto b
	default:
	case 4:
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(d, d)|base.F64_gt(d, float64(2.147483647e+09))|base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_trunc(d), d) != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(d)
	goto c
f:
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(c, c)|base.F64_gt(c, float64(2.147483647e+09))|base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		e = h
		goto a
	}
	if base.F64_ne(base.F64_trunc(c), c) != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_trunc_sat_f64_s(c)
	goto c
l:
	if l2 != -1 {
		goto n
	}
o:
	n = *(*int32)(unsafe.Add(a, _consts[15]))
	if n != 0 {
		e = h
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4662(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto o
	}
d:
	m.StepsLeft = b
	return 0
j:
	if l2 != -1 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	if t != 0 {
		goto b
	}
	goto k
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn4663(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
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
	goto a
r:
	m.StepsLeft = b - 1
	u = Fn693(m, 8434585, l2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	if u == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i int32
	_ = d
	d = 13434452
	e = *(*int32)(unsafe.Add(b, _consts[16]))
	*(*int32)(unsafe.Add(b, _consts[16])) = l0
	if l3 != 0 {
		c = 3
	} else {
		c = 0
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(b, uint32(f)+20))
	m.StepsLeft = a - 1
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, c, 0, l4)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, _consts[16])) = e
	m.StepsLeft = a
	return h
}
func Fn941(m *base.Module, l0 int32) int32 {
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
	c = Fn4992(m, 1, 20)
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
	Fn4936(m, c)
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
	as = Fn942(m, l0)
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
	at = Fn942(m, l0)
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
	av = Fn942(m, l0)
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
func Fn1025(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn673(m, s, q, r, o, p)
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
	az = Fn1001(m, D, E)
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
	Fn672(m, G, G)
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
	au = *(*int32)(unsafe.Add(a, _consts[17]))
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
	al = *(*int32)(unsafe.Add(a, _consts[17]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[17]))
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
	ay = Fn1001(m, E, D)
	a = m.M
	b = m.StepsLeft
	ae = ay
	goto o
}
func Fn1234(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn4510(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	d = 9418784
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	s = Fn4510(m)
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
	Fn724(m, f, 8426364, 3, base.B2i32(u != 0))
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*float32)(unsafe.Add(b, uint32(d+8)))
	m.StepsLeft = a - 1
	Fn722(m, f, 8448444, 6, base.I32_trunc_sat_f32_s(L))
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
	Fn723(m, c+16, 8715791, 11)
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
	A = Fn17670(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	e = Fn4506(m, z, h, A)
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
	I = Fn4556(m, k, c+16)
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
	Fn671(m)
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
	Fn727(m, f, 8715791, 11, g)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = a - 1
	B = Fn4510(m)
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
	D = Fn17670(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn729(m, l1, i, D, c)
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
func Fn1473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn680(m, 2, 8804398, 0)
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
	Fn680(m, 3, 8804398, 0)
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
	q = Fn4708(m, l3, l2)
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
	t = Fn4708(m, l3, l1)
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
	w = Fn4708(m, l1, l2)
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
	Fn680(m, 2, 8898505, 0)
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
func Fn1621(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn690(m, e, p)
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
	Fn673(m, z, y, 0, w, x)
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
	Fn1622(m, l1, r, Q, n, l)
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
	Fn672(m, 2, 3)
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
	H = Fn697(m, f, c+8, s)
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
	L = Fn697(m, g, c+12, v)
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
	v = *(*int32)(unsafe.Add(a, _consts[18]))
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
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[19])))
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
	f = Fn4987(m, b, 1, 24)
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
	A = *(*int32)(unsafe.Add(a, _consts[18]))
	g = A
	goto d
j:
	u = 6
	goto k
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
	e = Fn4987(m, v, 2, 24)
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
	d = Fn4989(m, e, 1, c, 24)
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
	L = Fn5017(m, l0, n, 0)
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
	i = 8540907
	s = 0
	G = int32(*(*int8)(unsafe.Add(b, _consts[20])))
	m.StepsLeft = a - 1
	H = Fn17656(m, 8765306, G, 4)
	b = m.M
	a = m.StepsLeft
	if H == s {
		goto e
	}
	e = int32(*(*uint8)(unsafe.Add(b, _consts[20])))
	I = base.B2i32(e == 114)
	if e == 114 {
		goto f
	}
	t = 268435456
g:
	m.StepsLeft = a - 1
	J = Fn17661(m, i, 43)
	b = m.M
	a = m.StepsLeft
	if J != 0 {
		goto h
	}
	j = t
i:
	m.StepsLeft = a - 1
	K = Fn17661(m, i, 120)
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
	v = Fn17512(m, l0, n+12, 30233116, 30233120, 1)
	b = m.M
	a = m.StepsLeft
	w = -1
	if v == w {
		goto p
	}
	N = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	O = Fn17507(m, v, N, u|base.B2i32(e == 97))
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
	x = Fn17608(m, f, i)
	b = m.M
	a = m.StepsLeft
	if x != 0 {
		o = x
		goto d
	}
	m.StepsLeft = a - 1
	P = Fn17497(m, f)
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
	U = Fn4962(m)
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
	Fn4509(m, q, 0, y, l2)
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
	Z = Fn4976(m, 131072)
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
	Fn4509(m, B, 8, A, l2)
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
	Fn4936(m, d)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn4568(m, B)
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
	*(*int32)(unsafe.Add(b, _consts[22])) = 28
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
	*(*int32)(unsafe.Add(b, _consts[22])) = 44
	f = w
	goto q
s:
	*(*int32)(unsafe.Add(b, uint32(c))) = l0
	m.StepsLeft = a - 1
	Fn4469(m, 32, 8628535, c)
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
	S = Fn4934(m, 44)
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
	X = Fn4934(m, 131072)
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
	Fn17682(m, d)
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
	B = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	o = Fn84(m, A, 8698188, B)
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
	E = *(*int32)(unsafe.Add(a, _consts[24]))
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
	H = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn790(m, K, q, 8450126, 6, c)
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
	Fn797(m, O, s, 8768584, 4, P, Q)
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
	Fn794(m, S, t, 8583800, 7, T)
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
	Fn794(m, V, u, 8612276, 10, W)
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
func Fn2103(m *base.Module, l0 int32) int32 {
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
	h = Fn2083(m, n, a, -1, a+24, a+28)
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
	A = Fn2084(m, a, j-d-4)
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
func Fn2142(m *base.Module, l0 int32, l1 int32) {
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
	C = *(*int32)(unsafe.Add(a, _consts[26]))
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
	x = Fn2137(m, h)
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
	K = Fn3164(m, x, i)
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
	Fn673(m, t, v, 0, w, u)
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
	Fn672(m, 0, k)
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
	q = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn679(m, 1, 8698447, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
h:
	E = *(*int32)(unsafe.Add(a, _consts[27]))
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
	c = Fn17670(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4984(m, c&-8+24)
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
func Fn2221(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn2254(m, h, l0, l0+l1)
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
	w = Fn2231(m, c+92)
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
	D = Fn2288(m, d, g-d)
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
	F = *(*int32)(unsafe.Add(b, _consts[28]))
	m.StepsLeft = a - 1
	G = Fn507(m, F, 8680941, 0)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn2255(m, c+92)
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
	J = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a - 1
	K = Fn507(m, J, 8809373, 0)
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
	o = Fn2286(m)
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
	q = *(*int32)(unsafe.Add(b, _consts[28]))
	m.StepsLeft = a - 1
	r = Fn507(m, q, 8736190, 0)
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
	t = Fn2287(m, e, f, l2, l4)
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
	Fn2255(m, f)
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
	y = Fn2286(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y|l4 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(b, _consts[29]))
	m.StepsLeft = a - 1
	B = Fn507(m, A, 8809373, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = a - 1
	j = Fn2289(m)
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
func Fn2374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = 12705120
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
	e = 12619776
	f = -128024
	goto b
m:
	e = 12552544
	f = -334
	goto b
n:
	e = 12554432
	f = -16422
	goto b
i:
	e = 12622800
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
func Fn2647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = 8986334
	j = 0
d:
	m.StepsLeft = b - 1
	Fn2591(m)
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
	p = Fn2599(m, l0, l, n, o, 12, 1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 13428776 {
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
	Fn2596(m, c+24, E)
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
	i = 8986334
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
	Fn2592(m)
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
	Fn2596(m, d, z)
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
	Fn2641(m, l2, 8420973)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = -1
	goto o
}
func Fn2853(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn673(m, e, f, 0, h, g)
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
	c = Fn2844(m, k+16, L, x, l, 2)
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
	Fn672(m, 2, -1)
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
	v = Fn690(m, d, u)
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
	A = *(*int32)(unsafe.Add(a, _consts[26]))
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if A == B {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[27]))
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C == D {
		goto d
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8698447, 0)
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
	P = Fn3135(m, F, c+16, O)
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
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2871(m *base.Module, l0 int32, l1 int32) {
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
	H = Fn17670(m, i)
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
	c = Fn17520(m, i, d+16, 4095)
	a = m.M
	b = m.StepsLeft
	if c == -1 {
		goto i
	}
	y = d + 16
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(y+c))) = uint8(Q)
	m.StepsLeft = b - 1
	e = Fn4984(m, c&-8+24)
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
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	u = *(*int32)(unsafe.Add(a, _consts[30]))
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
	L = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[31]))))
	N = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	O = Fn17571(m, L+12189400, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	m.StepsLeft = b - 1
	Fn17415(m, 0, 2, 8514042, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	v = 30233424
	*(*int32)(unsafe.Add(a, _consts[30])) = v
	w = v
	goto m
n:
	x = t
	goto o
j:
	base.MemoryCopy(m, z, y, c)
	goto k
}
func Fn2872(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn4994(m, z, e)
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
	af = Fn17850(m, z, d+16, 1)
	b = m.M
	a = m.StepsLeft
	if af == -1 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn4936(m, c)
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
	R = Fn17670(m, g+w)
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
	Fn4936(m, c)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
o:
	F = *(*int32)(unsafe.Add(b, _consts[22]))
	G = *(*int32)(unsafe.Add(b, _consts[30]))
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
	ag = int32(*(*uint16)(unsafe.Add(b, uint32(J<<1)+uint32(_consts[31]))))
	ah = *(*int32)(unsafe.Add(b, uint32(I)+20))
	m.StepsLeft = a - 1
	ai = Fn17571(m, ag+12189400, ah)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(d))) = ai
	m.StepsLeft = a - 1
	Fn17415(m, 0, 2, 8514042, d)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4936(m, c)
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
	H = 30233424
	*(*int32)(unsafe.Add(b, _consts[30])) = H
	I = H
	goto t
u:
	J = F
	goto v
}
func Fn2943(m *base.Module, l0 int32, l1 int32) {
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
	cA = Fn17670(m, j)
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
	aF = Fn17662(m, j, aE)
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
	aH = Fn17662(m, j, aG)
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
	*(*int32)(unsafe.Add(a, _consts[22])) = 5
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
	A = Fn4984(m, q&16+24)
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
func Fn3033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	L = Fn17632(m, l1, l2, K)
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
	S = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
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
	k = Fn17500(m, o, d+8, 1, d+4)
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
	x = *(*int32)(unsafe.Add(a, _consts[22]))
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
	l = Fn17500(m, y, e+8, 1, e+4)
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
	*(*int32)(unsafe.Add(a, _consts[22])) = p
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
	*(*int32)(unsafe.Add(a, _consts[22])) = q
	r = -1
	goto k
o:
	q = 8
	goto p
l:
	g = *(*int32)(unsafe.Add(a, _consts[22]))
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
	C = Fn829(m, g, c+16, 256)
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
	Fn3063(m, l0, s, 8, s, 3, 8508782, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn2999(m, n, n, n)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3054(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn4510(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	q = Fn719(m, c, p)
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
	t = *(*int32)(unsafe.Add(a, _consts[34]))
	if e != 0 {
		goto f
	}
	h = 8758413
g:
	m.StepsLeft = b - 1
	f = Fn270(m, t, h)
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
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	i = c + 16
	m.StepsLeft = b - 1
	Fn790(m, w, x, 8696997, 4, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn795(m, A, B, 8682628, 7, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[33]))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto h
	}
	k = 8986334
i:
	m.StepsLeft = b - 1
	Fn796(m, E, F, 8671535, 11, k)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[33]))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn794(m, H, I, 8391420, 8, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[33]))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	m.StepsLeft = b - 1
	Fn793(m, L, N, 8620981, 11, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	R = Fn4557(m, Q, c)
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
	s = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[35])))
	e = s
	goto e
f:
	h = e
	goto g
h:
	k = j
	goto i
}
func Fn3093(m *base.Module, l0 int32, l1 int32) {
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
	Fn3055(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = 0
	A = u + 16
	m.StepsLeft = a - 1
	n = Fn3160(m, A, c, c)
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
	Fn3056(m, j)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	y = *(*int32)(unsafe.Add(b, _consts[36]))
	if y != 0 {
		j = y
		goto c
	}
	m.StepsLeft = a - 1
	z = Fn3168(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[36])) = z
	j = z
	goto c
j:
	K = *(*int32)(unsafe.Add(b, _consts[37]))
	m.StepsLeft = a - 1
	L = Fn85(m, v, 8418912, K)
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
	I = Fn17670(m, e+t)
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
func Fn3106(m *base.Module, l0 int32, l1 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn3055(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	j = Fn3132(m, s, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3058(m, s)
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
	B = *(*int32)(unsafe.Add(a, _consts[26]))
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[27]))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D == E {
		goto e
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8698447, 0)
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
	Fn680(m, 2, 8891160, 0)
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
func Fn3128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aa = Fn3136(m, l0, Y, Z)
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
func Fn3149(m *base.Module, l0 int32) int32 {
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
	D = Fn3134(m, l0, 9, r, r)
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
	H = Fn3134(m, l0, 9, 1, c)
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
	L = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[38])))
	n = L
	e = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, _consts[39]))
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
	j = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[38])))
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
	P = Fn3144(m, l0, p, 1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn3134(m, l0, 9, 2, 0)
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
	g = Fn3131(m, l0, d, 8192)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if g <= 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(b, _consts[39]))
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
	*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[38]))) = J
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
func Fn3278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	v = Fn3277(m, u, c, l3)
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
	Fn4651(m, C)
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
	Fn4635(m, f)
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
	Fn4652(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4980(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
j:
	m.StepsLeft = b - 1
	Fn4651(m, f)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3342(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn4700(m, l0+H, i, s)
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
	d = Fn4984(m, k&-8+24)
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
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 13434128
	goto d
}
func Fn3346(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = Fn4700(m, l0+H, s, i)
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
	d = Fn4984(m, k&-8+24)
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
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 13434128
	goto d
}
func Fn3384(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn4714(m, h, j)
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
	Fn4651(m, C)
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
	Fn4651(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[15]))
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if N != 1 {
		t = r
		goto e
	}
	u = r
k:
	m.StepsLeft = b - 1
	P = Fn3298(m, l0, u)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
func Fn3386(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3275(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 13434128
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
	y = Fn4714(m, d, l)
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
	Fn4651(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[15]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if I != 1 {
		t = r
		goto e
	}
	u = r
l:
	m.StepsLeft = b - 1
	K = Fn3298(m, l0, u)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
func Fn3390(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn4714(m, h, j)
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
	Fn4651(m, C)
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
	Fn4651(m, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	J = *(*int32)(unsafe.Add(a, _consts[15]))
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if N != 1 {
		t = r
		goto e
	}
	u = r
k:
	m.StepsLeft = b - 1
	P = Fn3298(m, l0, u)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
func Fn3392(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3275(m, i, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 13434128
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
	y = Fn4714(m, d, l)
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
	Fn4651(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[15]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if I != 1 {
		t = r
		goto e
	}
	u = r
l:
	m.StepsLeft = b - 1
	K = Fn3298(m, l0, u)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
func Fn3409(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn3395(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3298(m, l0, u)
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
	L = Fn4739(m, e, f)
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
func Fn3410(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = Fn3395(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3298(m, l0, u)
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
	J = Fn4739(m, e, f)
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
func Fn3426(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn3412(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3298(m, l0, u)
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
	L = Fn4739(m, e, f)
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
func Fn3427(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = Fn3412(m, l0, l1, d, c)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if O != 1 {
		v = u
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn3298(m, l0, u)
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
	J = Fn4739(m, e, f)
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
func Fn3429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn4708(m, c, d)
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
	Fn4651(m, y)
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
	Fn4651(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[15]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn3298(m, l0, p)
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
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 13434128
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 13434128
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
func Fn3440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn4708(m, c, d)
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
	Fn4651(m, y)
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
	Fn4651(m, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[15]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if I != 1 {
		o = l
		goto d
	}
	p = l
l:
	m.StepsLeft = b - 1
	K = Fn3298(m, l0, p)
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
	Fn3269(m, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		c = 13434128
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3268(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 13434128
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
func Fn3459(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4635(m, e)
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
	j = Fn3278(m, d, g, 2, int32(uint32(C)>>31), c+12)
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
	Fn4651(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3509(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3275(m, j, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	f = 13434128
	n = A
g:
	if n&255 == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn4674(m, f)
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
	Fn4936(m, c)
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
func Fn3536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aa = Fn3271(m, l0, f, d, l2)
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
	aj = Fn17657(m, p+16, c+16, K)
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
	ak = Fn3260(m, l0, c)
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
	ae = Fn4490(m, c)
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
	au = Fn3258(m, l0, C)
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
func Fn3607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	u = Fn4358(m, l1, l2)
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
	Fn4727(m, d)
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
	Fn4357(m, f, 0, l2, l3)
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
	Fn4359(m, l1, d, 0, l2, l3)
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
	Fn4725(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = d
	goto a
}
func Fn3611(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	if E != 0 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if G != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	H = Fn3298(m, l0, l)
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
	v = Fn4692(m, c)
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
	Fn4668(m, 18)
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
func Fn3614(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	if E != 0 {
		goto p
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if G != 1 {
		e = d
		goto c
	}
	l = d
q:
	m.StepsLeft = b - 1
	H = Fn3298(m, l0, l)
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
	o = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
	v = Fn4692(m, c)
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
	Fn4668(m, 18)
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
func Fn3630(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4960(m)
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
	Fn4469(m, 8, 8700194, j)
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
	Fn4980(m, f)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = l1
	goto a
}
func Fn3680(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4960(m)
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
	Fn3269(m, l0)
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
func Fn3688(m *base.Module, l0 int32, l1 int32) int32 {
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
	au = *(*int32)(unsafe.Add(a, _consts[42]))
	z = *(*int32)(unsafe.Add(a, _consts[43]))
	if uint32(au-z) < uint32(y) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = z + y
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
	C = *(*int32)(unsafe.Add(a, _consts[44]))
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
	ae = Fn17657(m, i+16, e+16, H)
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
	K = *(*int32)(unsafe.Add(a, _consts[44]))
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
	ai = Fn17657(m, k+16, f+16, P)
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
	aj = Fn3658(m, l0, l1)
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
	Fn3287(m, g)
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
	am = *(*int32)(unsafe.Add(a, _consts[45]))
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
	av = Fn3230(m, y)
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
func Fn3998(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3264(m, f, j)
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
	e = Fn4960(m)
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
	Fn4651(m, H)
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
func Fn3999(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3275(m, i, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 13434128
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
	Fn3264(m, f, l)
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
	e = Fn4960(m)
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
func Fn4039(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4674(m, e)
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
	Fn3275(m, l, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		v = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
		e = 13434128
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
	Fn4034(m, f, h, c, l1, l0)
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
	Fn4936(m, d)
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
	Fn3607(m, i, r, l1, l0)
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
func Fn4056(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4651(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[15]))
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
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if ab != 1 {
		D = B
		goto e
	}
	E = B
o:
	m.StepsLeft = b - 1
	ad = Fn3298(m, l0, E)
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
	h = Fn3214(m, J, K, 128)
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
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
func Fn4080(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn4674(m, e)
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
	Fn4936(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	d = base.B2i32(C == n)
g:
	H = *(*int32)(unsafe.Add(a, _consts[15]))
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
	K = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if K != 1 {
		t = r
		goto c
	}
	u = r
l:
	m.StepsLeft = b - 1
	N = Fn3298(m, l0, u)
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
	Fn3275(m, g, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
		e = 13434128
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
	L = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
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
func Fn4111(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4652(m, c+56)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, c+72)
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
	Fn4651(m, D)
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
	o = Fn4106(m, l0, l1)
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
	Fn4469(m, 8, 8700343, 0)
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
func Fn4113(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4652(m, c+56)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, c+72)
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
	r = Fn4106(m, l0, l1)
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
	Fn4469(m, 8, 8700343, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	m.StepsLeft = b - 1
	Fn3275(m, i, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	e = 13434128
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
func Fn4353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, d, n, o, c, p, e, q, g, h, r, s, t, u, i int32
	var f, j, v, b int32
	if l0&65536 != 0 {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
		l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[46])))
		d = l
	} else {
		d = 0
	}
	if l0&131072 != 0 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
		o = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[46])))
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
			q = *(*int32)(unsafe.Add(a, _consts[47]))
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
					t = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[46])))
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
								v = *(*int32)(unsafe.Add(a, _consts[47]))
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
func Fn4370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, _consts[15]))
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
	L = 13434452
	N = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = l1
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
	*(*int32)(unsafe.Add(a, _consts[16])) = N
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
	Fn4475(m, z, 8496050, z)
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
	ag = *(*int32)(unsafe.Add(a, _consts[15]))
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
	e = Fn4671(m, t)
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
	Fn4936(m, e)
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
func Fn4491(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, _consts[48]))
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = *(*int32)(unsafe.Add(a, _consts[49]))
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
	I = Fn804(m, f+8, H+j)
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
	P = Fn4860(m, c+48)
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
	y = *(*int32)(unsafe.Add(a, _consts[50]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+64))
	o = 0
	m.StepsLeft = b - 1
	d = Fn4837(m, l0, (e-52)&255, o, o)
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
	B = Fn4784(m, c|8)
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
	Fn4820(m, f, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	L = Fn4784(m, c+32)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = L
	goto m
}
func Fn5006(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = *(*int32)(unsafe.Add(a, _consts[51]))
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
	N = Fn4942(m, c, f)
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
	u = Fn4991(m, l0, l1)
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
	T = Fn4555(m, S, int32(uint32(u)>>3), d+16)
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
	Fn4943(m, c, f)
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
	J = *(*int32)(unsafe.Add(a, _consts[39]))
	if J != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	m.StepsLeft = b - 1
	Fn4941(m, d)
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
	Fn4563(m, P, k)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5045(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	y = Fn5050(m, e, l1, b+280, b+80, b+240)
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
	E = Fn5050(m, l0, l1, b+280, b+80, b+240)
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
func Fn5074(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn5105(m, f, l1, k, k, A)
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
	j = Fn5105(m, v, l1, w, x, y)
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
func Fn5088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[52]))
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
	s = Fn5028(m, l3)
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
	z = Fn5086(m, l0, l1, l2, c)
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
	Fn5490(m, g, g, g, 14, g)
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
	i = Fn17670(m, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn17670(m, l3)
	a = m.M
	b = m.StepsLeft
	k = i + h
	u = *(*int32)(unsafe.Add(a, _consts[52]))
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
	Fn5072(m, c)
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
	Fn5072(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn5098(m *base.Module, l0 int32) {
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
	Fn5098(m, l0)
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
	t = 8724711
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	c = 0
	m.StepsLeft = b - 1
	F = Fn5500(m, c, c, c, c, c, 14, r, 3, c, t, s, c, j-s, 8958112, d)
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
	Fn5490(m, e, e, e, 14, e)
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
	Fn5100(m, l0)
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
	Fn5100(m, l0)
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
func Fn5150(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = 8765650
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
	Z = Fn5034(m, Y, 8765650)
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
	ac = Fn5034(m, ab, 8448059)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ae = Fn5034(m, ad, 8434954)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		goto k
	}
	g = c
l:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ag = Fn5034(m, af, 8414922)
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
	ak = Fn5034(m, aj, 8663692)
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
	i = 8986334
p:
	an = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if an == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	ao = Fn5149(m, i, l1+8)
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
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[53]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[53]))))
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
	j = Fn17670(m, i)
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
func Fn5229(m *base.Module, l0 int32) {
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
	S = Fn6026(m, l0)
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
	K = Fn6026(m, l0)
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
func Fn5274(m *base.Module, l0 int32) int32 {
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
	y = Fn5250(m, l0, 0)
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
func Fn5313(m *base.Module, l0 int32, l1 int32) {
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
	K = Fn5266(m, f, 1, 8945671)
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
	N = Fn5297(m, f, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	P = Fn5266(m, f, 1, 8848558)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	S = Fn5297(m, f, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	U = Fn5266(m, f, 2, 8934764)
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
		d = 8545856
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
	ah = Fn5297(m, f, ag)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
q:
	m.StepsLeft = b - 1
	ak = Fn5266(m, f, 1, 8936864)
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
	C = Fn5266(m, f, 1, 8986308)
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
	H = Fn5266(m, F, G*r, l0+24)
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
	Fn5314(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto q
a:
	m.StepsLeft = b - 1
	af = Fn5034(m, e+1, d)
	a = m.M
	b = m.StepsLeft
	h = base.B2i32(af == 0)
	goto c
e:
	d = l
	e = c
	goto a
p:
	l = 8725176
	goto e
o:
	l = 8398080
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
		d = 8632704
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
	l = 8672693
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
		d = 8740228
		e = c + 1
		goto a
	}
k:
	z = c + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch aa | 32 - 104 {
	case 0:
		d = 8741051
		e = z
		goto a
	default:
		h = g
		goto c
	case 7:
	}
	d = 8456263
	e = z
	goto a
x:
	A = c + 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch ac | 32 - 99 {
	case 0:
		d = 8656649
		e = A
		goto a
	default:
		h = g
		goto c
	case 3:
	}
	d = 8538534
	e = A
	goto a
w:
	d = 8545801
	e = i
	goto a
v:
	d = 8698129
	e = i
	goto a
u:
	d = 8633488
	e = i
	goto a
}
func Fn5332(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn5076(m)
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
	D = Fn5334(m, B, l0, C)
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
	i = Fn5095(m, G)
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
	J = Fn5071(m, i)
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
	Fn5335(m, j, 5000, L, 1)
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	m.StepsLeft = b - 1
	N = Fn5336(m, l0, l1, 505, 2, s, j, e, e, 8958193, c)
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
	Fn5080(m, P)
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
	w = Fn5071(m, l)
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
	Fn5333(m, l0)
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
	Fn5333(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = p
	goto c
}
func Fn5442(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(b, _consts[52]))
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
	o = Fn5028(m, k)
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
	B = *(*int32)(unsafe.Add(b, _consts[54]))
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
	F = *(*int32)(unsafe.Add(b, _consts[54]))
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
	L = *(*int32)(unsafe.Add(b, _consts[54]))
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
	n = Fn5028(m, l)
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
	D = *(*int32)(unsafe.Add(b, _consts[54]))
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
	H = *(*int32)(unsafe.Add(b, _consts[54]))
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
	J = *(*int32)(unsafe.Add(b, _consts[54]))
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
func Fn5445(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn5453(m, l0, n, b+108)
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
	q = Fn17639(m, b+48, 50, 8501410, b+32)
	c = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
e:
	m.StepsLeft = a - 1
	s = Fn5444(m, l0, b+48, b+108)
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
	C = Fn5395(m, l0, B, b+48)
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
	x = Fn17639(m, b+48, 50, 8753284, b+16)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	z = Fn5444(m, l0, b+48, b+108)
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
	v = Fn17639(m, b+48, 50, 8753260, b)
	c = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5687(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn17670(m, l1)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, _consts[52]))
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
	Fn5490(m, v, u, w, 19, 0)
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
func Fn5698(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn5519(m, s, 4, l0+80, 16)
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
	y = *(*int32)(unsafe.Add(a, _consts[52]))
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
	Fn5490(m, n, o, E, 18, 0)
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
	p = *(*int32)(unsafe.Add(a, _consts[52]))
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
	Fn5490(m, j, k, w, 18, 0)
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
func Fn5772(m *base.Module, l0 int32) int32 {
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
	e = Fn5272(m, 0)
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
	N = Fn5131(m, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn5273(m, e)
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
	A = Fn5761(m, l0)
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
	Fn5490(m, g, g, g, 1, g)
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
	Fn6019(m, n)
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
	Fn5773(m, l0, e, j)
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
	Fn6020(m, J, q)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = 8771741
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
	Fn5838(m, c+12, l0, g)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	J = Fn5042(m, ac, 8439925)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = J
	m.StepsLeft = a - 1
	K = Fn5042(m, J, 8980603)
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
	Fn5829(m, l0, 2, w, g, k, K, l3, k, k, k)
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
	ag = *(*int32)(unsafe.Add(b, _consts[54]))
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
	Fn5838(m, c+8, l0, g)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	G = Fn5042(m, V, 8439807)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = G
	m.StepsLeft = a - 1
	H = Fn5042(m, G, 8980603)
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
	Fn5829(m, l0, 2, v, g, h, H, h, h, h, h)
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
	Z = *(*int32)(unsafe.Add(b, _consts[54]))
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
func Fn6015(m *base.Module, l0 int32) int32 {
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
func Fn6415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, ei, A, f, a4, ej, ek, el, j, t, em, B, en, eo, p, g int32
	var a5, a6, a7, C, D, a8, a9, E, F, G, ba, bb, H, I, bc, bd int32
	var J, be, h, b, bf, bg, bh, K, L, bi, bj, N, O, P, bk, bl int32
	var Q, R, S, T, bm, bn, U, V, W, X, Y, bo, bp, Z, aa, ab int32
	var ac, ad, ae, bq, br, af, ag, ah, ai, aj, ak, al, bs, bt, am, an int32
	var ao, ap, aq, ar, bu, bv, as, at, au, av, aw, bw, bx, ax, ay, az int32
	var aA, by, bz, aB, aC, aD, bA, bB, aE, aF, bC, bD, aG, bE, ep, eq int32
	var bF, bG, aH, bH, aI, aJ, bI, aK, aL, bJ, aM, aN, bK, bL, bM, er int32
	var es, q, n, k, aO, l, bN, u, bO, bP, bQ, bR, bS, aP, aQ, bT int32
	var bU, bV, bW, bX, bY, v, aR, et, eu, bZ, aS, aT, b0, w, b1, ev int32
	var aU, ew, b2, aV, ex, b3, b4, b5, b6, x, ey, b7, ez, eA, eB, eC int32
	var eD, eE, eF, s, b8, eG, b9, aW, eH, y, aX, z, aY, ca, aZ, cb int32
	var eI, eJ, a0, a1, cc, a2, eK, eL, a3, eM, eN, cd, ce, cf int32
	var cg, ch, eO, eP, ci, i, cj, o, ck, eQ, eR, cl, cm, cn, co, cp int64
	var eS, eT, cq, eU, eV, cr, cs, ct, cu, cv, eW, eX, cw, cx, cy, cz int64
	var cA, eY, eZ, cB, cC, cD, cE, cF, cG, cH, e0, e1, cI, c, cJ, e int64
	var cK, e2, e3, cL, cM, cN, cO, cP, e4, e5, cQ, e6, e7, cR, cS, cT int64
	var cU, cV, e8, e9, cW, fa, fb, cX, cY, cZ, c0, c1, c2, c3, fc, fd int64
	var c4, fe, ff, c5, fg, fh, c6, c7, c8, c9, da, db, dc, fi, fj, dd int64
	var fk, fl, de, fm, fn, df, dg, dh, di, dj, dk, dl, dm, dn, fo, fp int64
	var do, fq, fr, dp, fs, ft, dq, fu, fv, dr, ds, dt, du, dv, dw, dx int64
	var dy, dz, fw, fx, dA, fy, fz, dB, fA, fB, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, fC, fD, dL, fE, fF, dM, fG, fH, dN, dO, dP, dQ, dR int64
	var dS, dT, fI, fJ, dU, fK, fL, dV, dW, dX, dY, dZ, d0, d1, fM, fN int64
	var d2, fO, fP, d3, d4, d5, d6, d7, fQ, fR, d8, d9, ea, eb, ec, fS int64
	var fT, ed, ee, ef, eg, eh int64
	_, _ = et, eu
	r = 0
	ei = m.G0
	A = ei - 128
	m.G0 = A
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f <= r {
		goto i
	}
	m.StepsLeft = d - 1
	Fn6402(m, l2)
	a = m.M
	d = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if l1 == l0 {
		goto j
	}
	j = l0
k:
	m.StepsLeft = d - 1
	t = Fn6404(m, l2)
	a = m.M
	d = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if base.B2i32(j == 0)|base.B2i32(t == 0) != 0 {
		s = r
		goto b
	}
	B = f << 1
	m.StepsLeft = d - 1
	en = Fn6472(m, j, B)
	a = m.M
	d = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		s = r
		goto b
	}
	switch f - 4 {
	case 0:
		goto l
	default:
	case 4:
		goto m
	}
	if uint32(f) <= 15 {
		goto n
	}
	bF = 0
	bG = 16
	aH = int32(uint32(f) >> (uint(bG) % 32))
	if aH != 0 {
		goto o
	}
	bH = bF
p:
	if aH != 0 {
		goto q
	}
	aI = f
r:
	aJ = int32(uint32(aI) >> 8)
	if aJ != 0 {
		goto s
	}
	bI = 0
t:
	if aJ != 0 {
		goto u
	}
	aK = aI
v:
	aL = int32(uint32(aK) >> 4)
	if aL != 0 {
		goto w
	}
	bJ = 0
x:
	if aL != 0 {
		goto y
	}
	aM = aK
z:
	aN = int32(uint32(aM) >> 2)
	if aN != 0 {
		goto A
	}
	bK = 0
B:
	if aN != 0 {
		goto C
	}
	bL = aM
D:
	bM = base.B2i32(f != bF) | bH | bI | bJ | bK + base.B2i32(1 < uint32(bL)) - 1
	if int32(1)<<(uint(bM)%32) == f {
		goto E
	}
	m.StepsLeft = d - 1
	ez = Fn6472(m, t, B)
	a = m.M
	d = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 0 {
		s = r
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)))
	eD = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = d - 1
	Fn6416(m, eB, eC, f, eD)
	a = m.M
	d = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	if l0 != j {
		goto F
	}
G:
	s = 1
b:
	if l2 != 0 {
		goto H
	}
f:
	cf = s
I:
	m.G0 = A + 128
	m.StepsLeft = d
	return cf
i:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4
	cf = 1
	goto I
a:
	m.StepsLeft = d
	return 0
j:
	m.StepsLeft = d - 1
	ek = Fn6404(m, l2)
	a = m.M
	d = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	j = ek
	goto k
m:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	cH = cG * cG
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(cH)
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	cI = e0 * e1
	c = 32
	cJ = cI + int64(uint64(cH)>>(uint(c)%64))
	e = 4294967295
	cK = cJ&e + cI
	*(*uint32)(unsafe.Add(a, uint32(h)+4)) = uint32(cK)
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	cL = e2 * e3
	bf = base.I32_wrap_i64(int64(uint64(cK) >> (uint(c) % 64)))
	bg = bf + base.I32_wrap_i64(int64(uint64(cJ)>>(uint(c)%64)))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	cN = base.I64_extend_i32_u(bg) + cM*cM
	cO = cL + cN&e
	cP = cO&e + cL
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(cP)
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	cQ = e4 * e5
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cR = e6 * e7
	bh = base.I32_wrap_i64(int64(uint64(cN) >> (uint(c) % 64)))
	K = bh + base.B2i32(uint32(bg) < uint32(bf))
	L = K + base.I32_wrap_i64(int64(uint64(cO)>>(uint(c)%64)))
	bi = L + base.I32_wrap_i64(int64(uint64(cP)>>(uint(c)%64)))
	cS = cR + base.I64_extend_i32_u(bi)
	cT = cS&e + cR
	cU = cQ + cT&e
	cV = cU&e + cQ
	*(*uint32)(unsafe.Add(a, uint32(h)+12)) = uint32(cV)
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	cW = e8 * e9
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cX = fa * fb
	bj = base.B2i32(uint32(K) < uint32(bh)) + base.B2i32(uint32(L) < uint32(K)) + base.B2i32(uint32(bi) < uint32(L))
	N = bj + base.I32_wrap_i64(int64(uint64(cS)>>(uint(c)%64)))
	O = N + base.I32_wrap_i64(int64(uint64(cT)>>(uint(c)%64)))
	P = O + base.I32_wrap_i64(int64(uint64(cU)>>(uint(c)%64)))
	bk = P + base.I32_wrap_i64(int64(uint64(cV)>>(uint(c)%64)))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	cZ = base.I64_extend_i32_u(bk) + cY*cY
	c0 = cX + cZ&e
	c1 = c0&e + cX
	c2 = cW + c1&e
	c3 = c2&e + cW
	*(*uint32)(unsafe.Add(a, uint32(h)+16)) = uint32(c3)
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	c4 = fc * fd
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	c5 = fe * ff
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	c6 = fg * fh
	bl = base.B2i32(uint32(N) < uint32(bj)) + base.B2i32(uint32(O) < uint32(N)) + base.B2i32(uint32(P) < uint32(O)) + base.B2i32(uint32(bk) < uint32(P))
	Q = bl + base.I32_wrap_i64(int64(uint64(cZ)>>(uint(c)%64)))
	R = Q + base.I32_wrap_i64(int64(uint64(c0)>>(uint(c)%64)))
	S = R + base.I32_wrap_i64(int64(uint64(c1)>>(uint(c)%64)))
	T = S + base.I32_wrap_i64(int64(uint64(c2)>>(uint(c)%64)))
	bm = T + base.I32_wrap_i64(int64(uint64(c3)>>(uint(c)%64)))
	c7 = c6 + base.I64_extend_i32_u(bm)
	c8 = c7&e + c6
	c9 = c5 + c8&e
	da = c9&e + c5
	db = c4 + da&e
	dc = db&e + c4
	*(*uint32)(unsafe.Add(a, uint32(h)+20)) = uint32(dc)
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dd = fi * fj
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	de = fk * fl
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	df = fm * fn
	bn = base.B2i32(uint32(Q) < uint32(bl)) + base.B2i32(uint32(R) < uint32(Q)) + base.B2i32(uint32(S) < uint32(R)) + base.B2i32(uint32(T) < uint32(S)) + base.B2i32(uint32(bm) < uint32(T))
	U = bn + base.I32_wrap_i64(int64(uint64(c7)>>(uint(c)%64)))
	V = U + base.I32_wrap_i64(int64(uint64(c8)>>(uint(c)%64)))
	W = V + base.I32_wrap_i64(int64(uint64(c9)>>(uint(c)%64)))
	X = W + base.I32_wrap_i64(int64(uint64(da)>>(uint(c)%64)))
	Y = X + base.I32_wrap_i64(int64(uint64(db)>>(uint(c)%64)))
	bo = Y + base.I32_wrap_i64(int64(uint64(dc)>>(uint(c)%64)))
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	dh = base.I64_extend_i32_u(bo) + dg*dg
	di = df + dh&e
	dj = di&e + df
	dk = de + dj&e
	dl = dk&e + de
	dm = dd + dl&e
	dn = dm&e + dd
	*(*uint32)(unsafe.Add(a, uint32(h)+24)) = uint32(dn)
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fp = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	do = fo * fp
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	dp = fq * fr
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dq = fs * ft
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dr = fu * fv
	bp = base.B2i32(uint32(U) < uint32(bn)) + base.B2i32(uint32(V) < uint32(U)) + base.B2i32(uint32(W) < uint32(V)) + base.B2i32(uint32(X) < uint32(W)) + base.B2i32(uint32(Y) < uint32(X)) + base.B2i32(uint32(bo) < uint32(Y))
	Z = bp + base.I32_wrap_i64(int64(uint64(dh)>>(uint(c)%64)))
	aa = Z + base.I32_wrap_i64(int64(uint64(di)>>(uint(c)%64)))
	ab = aa + base.I32_wrap_i64(int64(uint64(dj)>>(uint(c)%64)))
	ac = ab + base.I32_wrap_i64(int64(uint64(dk)>>(uint(c)%64)))
	ad = ac + base.I32_wrap_i64(int64(uint64(dl)>>(uint(c)%64)))
	ae = ad + base.I32_wrap_i64(int64(uint64(dm)>>(uint(c)%64)))
	bq = ae + base.I32_wrap_i64(int64(uint64(dn)>>(uint(c)%64)))
	ds = dr + base.I64_extend_i32_u(bq)
	dt = ds&e + dr
	du = dq + dt&e
	dv = du&e + dq
	dw = dp + dv&e
	dx = dw&e + dp
	dy = do + dx&e
	dz = dy&e + do
	*(*uint32)(unsafe.Add(a, uint32(h)+28)) = uint32(dz)
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dA = fw * fx
	fy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dB = fy * fz
	fA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	dC = fA * fB
	br = base.B2i32(uint32(Z) < uint32(bp)) + base.B2i32(uint32(aa) < uint32(Z)) + base.B2i32(uint32(ab) < uint32(aa)) + base.B2i32(uint32(ac) < uint32(ab)) + base.B2i32(uint32(ad) < uint32(ac)) + base.B2i32(uint32(ae) < uint32(ad)) + base.B2i32(uint32(bq) < uint32(ae))
	af = br + base.I32_wrap_i64(int64(uint64(ds)>>(uint(c)%64)))
	ag = af + base.I32_wrap_i64(int64(uint64(dt)>>(uint(c)%64)))
	ah = ag + base.I32_wrap_i64(int64(uint64(du)>>(uint(c)%64)))
	ai = ah + base.I32_wrap_i64(int64(uint64(dv)>>(uint(c)%64)))
	aj = ai + base.I32_wrap_i64(int64(uint64(dw)>>(uint(c)%64)))
	ak = aj + base.I32_wrap_i64(int64(uint64(dx)>>(uint(c)%64)))
	al = ak + base.I32_wrap_i64(int64(uint64(dy)>>(uint(c)%64)))
	bs = al + base.I32_wrap_i64(int64(uint64(dz)>>(uint(c)%64)))
	dD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	dE = base.I64_extend_i32_u(bs) + dD*dD
	dF = dC + dE&e
	dG = dF&e + dC
	dH = dB + dG&e
	dI = dH&e + dB
	dJ = dA + dI&e
	dK = dJ&e + dA
	*(*uint32)(unsafe.Add(a, uint32(h)+32)) = uint32(dK)
	fC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	fD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	dL = fC * fD
	fE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dM = fE * fF
	fG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dN = fG * fH
	bt = base.B2i32(uint32(af) < uint32(br)) + base.B2i32(uint32(ag) < uint32(af)) + base.B2i32(uint32(ah) < uint32(ag)) + base.B2i32(uint32(ai) < uint32(ah)) + base.B2i32(uint32(aj) < uint32(ai)) + base.B2i32(uint32(ak) < uint32(aj)) + base.B2i32(uint32(al) < uint32(ak)) + base.B2i32(uint32(bs) < uint32(al))
	am = bt + base.I32_wrap_i64(int64(uint64(dE)>>(uint(c)%64)))
	an = am + base.I32_wrap_i64(int64(uint64(dF)>>(uint(c)%64)))
	ao = an + base.I32_wrap_i64(int64(uint64(dG)>>(uint(c)%64)))
	ap = ao + base.I32_wrap_i64(int64(uint64(dH)>>(uint(c)%64)))
	aq = ap + base.I32_wrap_i64(int64(uint64(dI)>>(uint(c)%64)))
	ar = aq + base.I32_wrap_i64(int64(uint64(dJ)>>(uint(c)%64)))
	bu = ar + base.I32_wrap_i64(int64(uint64(dK)>>(uint(c)%64)))
	dO = dN + base.I64_extend_i32_u(bu)
	dP = dO&e + dN
	dQ = dM + dP&e
	dR = dQ&e + dM
	dS = dL + dR&e
	dT = dS&e + dL
	*(*uint32)(unsafe.Add(a, uint32(h)+36)) = uint32(dT)
	fI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dU = fI * fJ
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	fL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dV = fK * fL
	bv = base.B2i32(uint32(am) < uint32(bt)) + base.B2i32(uint32(an) < uint32(am)) + base.B2i32(uint32(ao) < uint32(an)) + base.B2i32(uint32(ap) < uint32(ao)) + base.B2i32(uint32(aq) < uint32(ap)) + base.B2i32(uint32(ar) < uint32(aq)) + base.B2i32(uint32(bu) < uint32(ar))
	as = bv + base.I32_wrap_i64(int64(uint64(dO)>>(uint(c)%64)))
	at = as + base.I32_wrap_i64(int64(uint64(dP)>>(uint(c)%64)))
	au = at + base.I32_wrap_i64(int64(uint64(dQ)>>(uint(c)%64)))
	av = au + base.I32_wrap_i64(int64(uint64(dR)>>(uint(c)%64)))
	aw = av + base.I32_wrap_i64(int64(uint64(dS)>>(uint(c)%64)))
	bw = aw + base.I32_wrap_i64(int64(uint64(dT)>>(uint(c)%64)))
	dW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	dX = base.I64_extend_i32_u(bw) + dW*dW
	dY = dV + dX&e
	dZ = dY&e + dV
	d0 = dU + dZ&e
	d1 = d0&e + dU
	*(*uint32)(unsafe.Add(a, uint32(h)+40)) = uint32(d1)
	fM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	fN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	d2 = fM * fN
	fO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	fP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	d3 = fO * fP
	bx = base.B2i32(uint32(as) < uint32(bv)) + base.B2i32(uint32(at) < uint32(as)) + base.B2i32(uint32(au) < uint32(at)) + base.B2i32(uint32(av) < uint32(au)) + base.B2i32(uint32(aw) < uint32(av)) + base.B2i32(uint32(bw) < uint32(aw))
	ax = bx + base.I32_wrap_i64(int64(uint64(dX)>>(uint(c)%64)))
	ay = ax + base.I32_wrap_i64(int64(uint64(dY)>>(uint(c)%64)))
	az = ay + base.I32_wrap_i64(int64(uint64(dZ)>>(uint(c)%64)))
	aA = az + base.I32_wrap_i64(int64(uint64(d0)>>(uint(c)%64)))
	by = aA + base.I32_wrap_i64(int64(uint64(d1)>>(uint(c)%64)))
	d4 = d3 + base.I64_extend_i32_u(by)
	d5 = d4&e + d3
	d6 = d2 + d5&e
	d7 = d6&e + d2
	*(*uint32)(unsafe.Add(a, uint32(h)+44)) = uint32(d7)
	fQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	fR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	d8 = fQ * fR
	bz = base.B2i32(uint32(ax) < uint32(bx)) + base.B2i32(uint32(ay) < uint32(ax)) + base.B2i32(uint32(az) < uint32(ay)) + base.B2i32(uint32(aA) < uint32(az)) + base.B2i32(uint32(by) < uint32(aA))
	aB = bz + base.I32_wrap_i64(int64(uint64(d4)>>(uint(c)%64)))
	aC = aB + base.I32_wrap_i64(int64(uint64(d5)>>(uint(c)%64)))
	aD = aC + base.I32_wrap_i64(int64(uint64(d6)>>(uint(c)%64)))
	bA = aD + base.I32_wrap_i64(int64(uint64(d7)>>(uint(c)%64)))
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	ea = base.I64_extend_i32_u(bA) + d9*d9
	eb = d8 + ea&e
	ec = eb&e + d8
	*(*uint32)(unsafe.Add(a, uint32(h)+48)) = uint32(ec)
	fS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	fT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	ed = fS * fT
	bB = base.B2i32(uint32(aB) < uint32(bz)) + base.B2i32(uint32(aC) < uint32(aB)) + base.B2i32(uint32(aD) < uint32(aC)) + base.B2i32(uint32(bA) < uint32(aD))
	aE = bB + base.I32_wrap_i64(int64(uint64(ea)>>(uint(c)%64)))
	aF = aE + base.I32_wrap_i64(int64(uint64(eb)>>(uint(c)%64)))
	bC = aF + base.I32_wrap_i64(int64(uint64(ec)>>(uint(c)%64)))
	ee = ed + base.I64_extend_i32_u(bC)
	ef = ee&e + ed
	*(*uint32)(unsafe.Add(a, uint32(h)+52)) = uint32(ef)
	bD = base.B2i32(uint32(aE) < uint32(bB)) + base.B2i32(uint32(aF) < uint32(aE)) + base.B2i32(uint32(bC) < uint32(aF))
	aG = bD + base.I32_wrap_i64(int64(uint64(ee)>>(uint(c)%64)))
	bE = aG + base.I32_wrap_i64(int64(uint64(ef)>>(uint(c)%64)))
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	eh = base.I64_extend_i32_u(bE) + eg*eg
	*(*uint32)(unsafe.Add(a, uint32(h)+56)) = uint32(eh)
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = base.I32_wrap_i64(int64(uint64(eh)>>(uint(c)%64))) + (base.B2i32(uint32(aG) < uint32(bD)) + base.B2i32(uint32(bE) < uint32(aG)))
	goto d
l:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	ch = cg * cg
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(ch)
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	ci = eO * eP
	i = 32
	cj = ci + int64(uint64(ch)>>(uint(i)%64))
	o = 4294967295
	ck = cj&o + ci
	*(*uint32)(unsafe.Add(a, uint32(p)+4)) = uint32(ck)
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	cl = eQ * eR
	a5 = base.I32_wrap_i64(int64(uint64(ck) >> (uint(i) % 64)))
	a6 = a5 + base.I32_wrap_i64(int64(uint64(cj)>>(uint(i)%64)))
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	cn = base.I64_extend_i32_u(a6) + cm*cm
	co = cl + cn&o
	cp = co&o + cl
	*(*uint32)(unsafe.Add(a, uint32(p)+8)) = uint32(cp)
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	cq = eS * eT
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	cr = eU * eV
	a7 = base.I32_wrap_i64(int64(uint64(cn) >> (uint(i) % 64)))
	C = a7 + base.B2i32(uint32(a6) < uint32(a5))
	D = C + base.I32_wrap_i64(int64(uint64(co)>>(uint(i)%64)))
	a8 = D + base.I32_wrap_i64(int64(uint64(cp)>>(uint(i)%64)))
	cs = cr + base.I64_extend_i32_u(a8)
	ct = cs&o + cr
	cu = cq + ct&o
	cv = cu&o + cq
	*(*uint32)(unsafe.Add(a, uint32(p)+12)) = uint32(cv)
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(g)+4)))
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	cw = eW * eX
	a9 = base.B2i32(uint32(C) < uint32(a7)) + base.B2i32(uint32(D) < uint32(C)) + base.B2i32(uint32(a8) < uint32(D))
	E = a9 + base.I32_wrap_i64(int64(uint64(cs)>>(uint(i)%64)))
	F = E + base.I32_wrap_i64(int64(uint64(ct)>>(uint(i)%64)))
	G = F + base.I32_wrap_i64(int64(uint64(cu)>>(uint(i)%64)))
	ba = G + base.I32_wrap_i64(int64(uint64(cv)>>(uint(i)%64)))
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	cy = base.I64_extend_i32_u(ba) + cx*cx
	cz = cw + cy&o
	cA = cz&o + cw
	*(*uint32)(unsafe.Add(a, uint32(p)+16)) = uint32(cA)
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	cB = eY * eZ
	bb = base.B2i32(uint32(E) < uint32(a9)) + base.B2i32(uint32(F) < uint32(E)) + base.B2i32(uint32(G) < uint32(F)) + base.B2i32(uint32(ba) < uint32(G))
	H = bb + base.I32_wrap_i64(int64(uint64(cy)>>(uint(i)%64)))
	I = H + base.I32_wrap_i64(int64(uint64(cz)>>(uint(i)%64)))
	bc = I + base.I32_wrap_i64(int64(uint64(cA)>>(uint(i)%64)))
	cC = cB + base.I64_extend_i32_u(bc)
	cD = cC&o + cB
	*(*uint32)(unsafe.Add(a, uint32(p)+20)) = uint32(cD)
	bd = base.B2i32(uint32(H) < uint32(bb)) + base.B2i32(uint32(I) < uint32(H)) + base.B2i32(uint32(bc) < uint32(I))
	J = bd + base.I32_wrap_i64(int64(uint64(cC)>>(uint(i)%64)))
	be = J + base.I32_wrap_i64(int64(uint64(cD)>>(uint(i)%64)))
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	cF = base.I64_extend_i32_u(be) + cE*cE
	*(*uint32)(unsafe.Add(a, uint32(p)+24)) = uint32(cF)
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = base.I32_wrap_i64(int64(uint64(cF)>>(uint(i)%64))) + (base.B2i32(uint32(J) < uint32(bd)) + base.B2i32(uint32(be) < uint32(J)))
	goto d
n:
	ep = *(*int32)(unsafe.Add(a, uint32(j)))
	eq = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = d - 1
	Fn6416(m, ep, eq, f, A)
	a = m.M
	d = m.StepsLeft
	goto d
o:
	bH = bG
	goto p
q:
	aI = aH
	goto r
s:
	bI = 8
	goto t
u:
	aK = aJ
	goto v
w:
	bJ = 4
	goto x
y:
	aM = aL
	goto z
A:
	bK = 2
	goto B
C:
	bL = aN
	goto D
E:
	m.StepsLeft = d - 1
	er = Fn6472(m, t, int32(4)<<(uint(bM)%32))
	a = m.M
	d = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er == 0 {
		s = r
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	aO = 0
	l = base.I32_div_s(f, int32(2))
	switch f - 4 {
	case 0:
		goto J
	default:
	case 4:
		goto K
	}
	if f <= 15 {
		goto L
	}
	bN = l << 2
	u = n + bN
	if l == 0 {
		v = aO
		goto e
	}
	bO = bN - 4
	bP = *(*int32)(unsafe.Add(a, uint32(n+bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bO+u)))
	if bP != bQ {
		goto M
	}
	if l < 2 {
		v = aO
		goto e
	}
	bS = l<<2 - 8
	aP = n + bS
	aQ = bS + u
	bT = l - 1
N:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aP)))
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bU == bV {
		goto O
	}
	if uint32(bV) < uint32(bU) {
		goto P
	}
	bY = -1
Q:
	v = bY
e:
	aR = v
R:
	if 0 < aR {
		goto S
	}
	if 0 <= aR {
		goto T
	}
	m.StepsLeft = d - 1
	eu = Fn6410(m, k, u, n, l)
	a = m.M
	d = m.StepsLeft
U:
	bZ = k + f<<3
	m.StepsLeft = d - 1
	Fn6417(m, k+f<<2, k, l, bZ)
	a = m.M
	d = m.StepsLeft
	aT = bZ
V:
	m.StepsLeft = d - 1
	Fn6417(m, q, n, l, aT)
	a = m.M
	d = m.StepsLeft
	b0 = 2
	w = f << (uint(b0) % 32)
	b1 = q + w
	m.StepsLeft = d - 1
	Fn6417(m, b1, u, l, aT)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	ev = Fn6409(m, k, q, b1, f)
	a = m.M
	d = m.StepsLeft
	aU = w + k
	m.StepsLeft = d - 1
	ew = Fn6410(m, aU, k, aU, f)
	a = m.M
	d = m.StepsLeft
	b2 = l << (uint(b0) % 32)
	aV = q + b2
	m.StepsLeft = d - 1
	ex = Fn6409(m, aV, aV, aU, f)
	a = m.M
	d = m.StepsLeft
	b3 = ev - ew + ex
	if b3 == 0 {
		goto c
	}
	b4 = w + aV
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = b3 + b5
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6
	if uint32(b5) <= uint32(b6) {
		goto c
	}
	x = w + b2 + q + 4
W:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ey = *(*int32)(unsafe.Add(a, uint32(x)))
	b7 = ey + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 == 0 {
		x = x + 4
		goto W
	}
c:
	goto d
K:
	m.StepsLeft = d - 1
	Fn6412(m, q, n)
	a = m.M
	d = m.StepsLeft
	goto c
J:
	m.StepsLeft = d - 1
	Fn6413(m, q, n)
	a = m.M
	d = m.StepsLeft
	goto c
L:
	m.StepsLeft = d - 1
	Fn6416(m, q, n, f, k)
	a = m.M
	d = m.StepsLeft
	goto c
T:
	aS = f << 2
	if aS != 0 {
		goto X
	}
Y:
	aT = k + f<<3
	goto V
M:
	if uint32(bQ) < uint32(bP) {
		goto Z
	}
	bR = -1
aa:
	aR = bR
	goto R
Z:
	bR = 1
	goto aa
O:
	bW = 4
	bX = bT - 1
	if 0 < bX {
		aP = aP - bW
		aQ = aQ - bW
		bT = bX
		goto N
	}
	v = aO
	goto e
P:
	bY = 1
	goto Q
S:
	m.StepsLeft = d - 1
	et = Fn6410(m, k, n, u, l)
	a = m.M
	d = m.StepsLeft
	goto U
X:
	base.MemoryFill(m, k+aS, int32(0), aS)
	goto Y
F:
	m.StepsLeft = d - 1
	eE = Fn6471(m, l0, j)
	a = m.M
	d = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE == 0 {
		s = r
		goto b
	}
	goto G
H:
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if b8 != 0 {
		goto ab
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	b9 = eG - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = b9
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	eH = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	y = *(*int32)(unsafe.Add(a, uint32(eH+b9<<2)))
	if uint32(aW) <= uint32(y) {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	z = aW - y
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aX - z
	aY = 1
	ca = (aX - aY) & 15
	if z&aY == 0 {
		a0 = z
		a1 = ca
		goto h
	}
	aZ = 1
	cb = z - aZ
	if aX&15 != aZ {
		a0 = cb
		a1 = ca - aZ
		goto h
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eJ
	a0 = cb
	a1 = 15
h:
	if aW == y+aY {
		goto g
	}
	cc = a0
	a2 = a1
ac:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if a2 == 0 {
		goto ad
	}
	a3 = a2 - 1
ae:
	if a3 != 0 {
		goto af
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eN
	cd = 15
ag:
	ce = cc - 2
	if ce != 0 {
		cc = ce
		a2 = cd
		goto ac
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = y
	goto f
ab:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = b8 - 1
	goto f
ad:
	eK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eL
	a3 = 15
	goto ae
af:
	cd = a3 - 1
	goto ag
}
func Fn6429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	K = Fn6472(m, l0, e)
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
func Fn6465(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, e, f, Z, z, aa, g, c, A, B, C, h, D, E, i, j int32
	var F, G, k, l, H, n, o, I, p, q, J, K, L, N, O, P int32
	var Q, R, ab, r, S, T, s, U, t, u, V, v, w, W, x, y int32
	var X, Y int32
	d = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	f = e - 1
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if Z&4 != 0 {
		z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if 0 < z {
			aa = *(*int32)(unsafe.Add(b, uint32(l0)))
			g = aa
			c = f
			A = d
			B = z
			C = d
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if c != 0 {
					h = C
				} else {
					h = -1
				}
				D = 0
				E = 16
				i = *(*int32)(unsafe.Add(b, uint32(g)))
				j = int32(uint32(i) >> (uint(E) % 32))
				if j != 0 {
					F = E
				} else {
					F = D
				}
				G = 0
				if j != 0 {
					k = j
				} else {
					k = i
				}
				l = int32(uint32(k) >> 8)
				if l != 0 {
					H = 8
				} else {
					H = G
				}
				if l != 0 {
					n = l
				} else {
					n = k
				}
				o = int32(uint32(n) >> 4)
				if o != 0 {
					I = 4
				} else {
					I = 0
				}
				if o != 0 {
					p = o
				} else {
					p = n
				}
				q = int32(uint32(p) >> 2)
				if q != 0 {
					J = 2
				} else {
					J = 0
				}
				if q != 0 {
					K = q
				} else {
					K = p
				}
				if c != 0 {
					L = D
				} else {
					L = F | base.B2i32(i != G) | H | I | J + base.B2i32(1 < uint32(K))
				}
				N = (h^-1)&32 + A + L
				O = 1
				P = B - O
				if P != 0 {
					g = g + 4
					c = c - O
					A = N
					B = P
					C = h
					continue
				}
				break
				break
			}
			Q = N
		} else {
			Q = d
		}
		if e != 0 {
			R = Q
		} else {
			R = 0
		}
		m.StepsLeft = a
		return R
	}
	if e == 0 {
		m.StepsLeft = a
		return 0
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l0)))
	r = *(*int32)(unsafe.Add(b, uint32(ab+f<<2)))
	S = 0
	T = 16
	s = int32(uint32(r) >> (uint(T) % 32))
	if s != 0 {
		U = T
	} else {
		U = S
	}
	if s != 0 {
		t = s
	} else {
		t = r
	}
	u = int32(uint32(t) >> 8)
	if u != 0 {
		V = 8
	} else {
		V = 0
	}
	if u != 0 {
		v = u
	} else {
		v = t
	}
	w = int32(uint32(v) >> 4)
	if w != 0 {
		W = 4
	} else {
		W = 0
	}
	if w != 0 {
		x = w
	} else {
		x = v
	}
	y = int32(uint32(x) >> 2)
	if y != 0 {
		X = 2
	} else {
		X = 0
	}
	if y != 0 {
		Y = y
	} else {
		Y = x
	}
	m.StepsLeft = a
	return f<<5 | base.B2i32(r != S) | U | V | W | X + base.B2i32(1 < uint32(Y))
}
func Fn6520(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, D, E, F, G, f, H, I, J, k, l, c, d, q, r, K int32
	var h, n, L, N, O, P, i, s, t, Q, R, S, T, e, g, u int32
	var v, U, V, W, X, j, w, x, Y, Z, o, y, z, A, B, aa int32
	var C int32
	p = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D == p {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	f = Fn11706(m, G<<3|2, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if f != 0 {
		goto d
	}
	C = 0
e:
	m.StepsLeft = b
	return C
b:
	m.StepsLeft = b - 1
	E = Fn6265(m, 8891281)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		m.StepsLeft = b
		return E
	}
c:
	m.StepsLeft = b
	return 0
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I != 0 {
		goto f
	}
	k = f
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < l {
		goto h
	}
	B = k
i:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aa)
	C = f
	goto e
f:
	J = 45
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(J)
	k = f + 1
	goto g
h:
	c = k
	d = l<<2 - 4
	q = l + 1
	r = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(K+d)))
	n = int32(uint32(h) >> 24)
	if r|n != 0 {
		goto k
	}
	if uint32(h) < 65536 {
		e = c
		g = h
		u = 0
		goto l
	}
	i = c
	s = h
m:
	t = int32(uint32(s)>>16) & 255
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>4))+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S+d)))
	e = 2 + i
	g = T
	u = 1
l:
	if u|g&65280 != 0 {
		goto n
	}
	if g&255 != 0 {
		j = e
		w = g
		goto a
	}
	o = e
	y = 0
o:
	z = 1
	A = q - z
	if uint32(z) < uint32(A) {
		c = o
		d = d - 4
		q = A
		r = y
		goto j
	}
	B = o
	goto i
a:
	x = w & 255
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x&15)+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>4))+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Z)
	o = 2 + j
	y = 1
	goto o
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O+d)))
	i = 2 + c
	s = P
	goto m
n:
	v = int32(uint32(g)>>8) & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v&15)+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v)>>4))+uint32(_consts[55]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W+d)))
	j = 2 + e
	w = X
	goto a
}
func Fn6617(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = Fn11711(m, B, l, e, 8986334, 0)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8585295)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11704(m, 7, 524550, o, o)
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
	d = Fn6393(m, e, 8986334, 0)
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
	Fn6396(m, f, g, 8986334, 0)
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
func Fn6647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	y = Fn6601(m, c+16, c+12, c+28, l2)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8609388)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 223, v, v)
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
	i = Fn11707(m, 8, 8986334, 0)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, r, 8609388)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 226, s, s)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, t, 8609388)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11704(m, 13, 224, u, u)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = t
	goto b
}
func Fn6677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, r, e, c, h, i, f, j, s, k, l, t, u, v, n int32
	var w, x, y, o, z, A, B, C, p, g, D int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto d
	}
	p = 1
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l2
	m.StepsLeft = a
	return p
b:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = D
	m.StepsLeft = a
	return 1
c:
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, d, l1, g)
	goto b
d:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch q - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8433881)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 124, o, o)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l2
	m.StepsLeft = a
	return 0
g:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	m.StepsLeft = a - 1
	B = Fn6685(m, d, A, l1, l2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto b
	}
	p = 0
	goto e
f:
	r = int32(*(*int8)(unsafe.Add(b, uint32(l1+l2-1))))
	e = r >> 7
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(l2) < uint32(c) {
		goto h
	}
	i = l1 + c
	if l2 != c {
		goto i
	}
j:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(i-1))))
	if 0 <= base.I32_extend8_s(t^e) {
		g = c
		goto c
	}
k:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8533776)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 126, n, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l2
	m.StepsLeft = a
	return 0
h:
	h = c - l2
	if h != 0 {
		goto l
	}
m:
	g = l2
	goto c
l:
	base.MemoryFill(m, l2+d, e, h)
	goto m
i:
	f = i
	j = l2 - c
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if s != e&255 {
		goto k
	}
	k = 1
	l = j - k
	if l != 0 {
		f = f + k
		j = l
		goto n
	}
	goto j
a:
	m.StepsLeft = a
	return 0
}
func Fn6690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var D, ap, aq, E, f, g, h, ar, F, as, i, d, G, H, I, j int32
	var J, K, k, l, L, N, n, o, O, p, q, P, r, s, Q, R int32
	var S, T, U, V, W, X, at, t, Y, Z, u, aa, v, w, ab, x int32
	var y, ac, z, A, ad, ae, B, au, af, ag, ah, e, C, c, ai, av int32
	var aj, aw, ak, ax, ay, az, al, aA, aB, aC, am, aD, aE, aF, an, aG int32
	var aH, aI, ao, aJ int32
	if l0 == 0 {
		goto b
	}
	D = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = D
	if l1 == D {
		goto b
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if ap != 2 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.B2i32(aq != 0) == 0 {
		goto c
	}
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8804317)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	an = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 129, an, an)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8804317)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ao = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 127, ao, ao)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8804317)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	am = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 786690, am, am)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
c:
	E = 1
	f = 0
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = g - E
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+16)))
	if ar&4 != 0 {
		goto h
	}
	if g == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(b, uint32(l1)))
	t = *(*int32)(unsafe.Add(b, uint32(at+h<<2)))
	Y = 0
	Z = 16
	u = int32(uint32(t) >> (uint(Z) % 32))
	if u != 0 {
		goto j
	}
	aa = Y
k:
	if u != 0 {
		goto l
	}
	v = t
m:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto n
	}
	ab = 0
o:
	if w != 0 {
		goto p
	}
	x = v
q:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto r
	}
	ac = 0
s:
	if y != 0 {
		goto t
	}
	z = x
u:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto v
	}
	ad = 0
w:
	if A != 0 {
		goto x
	}
	ae = z
y:
	B = h<<5 | base.B2i32(t != Y) | aa | ab | ac | ad + base.B2i32(1 < uint32(ae))
e:
	au = base.I32_div_s(B+7, int32(8))
	af = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	ag = 1
	ah = au + base.B2i32(af == ag)
	if uint32(ah) <= uint32(ag) {
		goto z
	}
	e = ah
A:
	C = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if C == 0 {
		goto B
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if uint32(e) <= uint32(c) {
		goto C
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8804317)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	al = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 116, al, al)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	F = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 0 < F {
		goto D
	}
	W = f
E:
	if g != 0 {
		goto F
	}
	X = 0
G:
	B = X
	goto e
D:
	as = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = as
	d = h
	G = f
	H = F
	I = f
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto I
	}
	j = -1
J:
	J = 0
	K = 16
	k = *(*int32)(unsafe.Add(b, uint32(i)))
	l = int32(uint32(k) >> (uint(K) % 32))
	if l != 0 {
		goto K
	}
	L = J
L:
	N = 0
	if l != 0 {
		goto M
	}
	n = k
N:
	o = int32(uint32(n) >> 8)
	if o != 0 {
		goto O
	}
	O = N
P:
	if o != 0 {
		goto Q
	}
	p = n
R:
	q = int32(uint32(p) >> 4)
	if q != 0 {
		goto S
	}
	P = 0
T:
	if q != 0 {
		goto U
	}
	r = p
V:
	s = int32(uint32(r) >> 2)
	if s != 0 {
		goto W
	}
	Q = 0
X:
	if s != 0 {
		goto Y
	}
	R = r
Z:
	if d != 0 {
		goto aa
	}
	S = L | base.B2i32(k != N) | O | P | Q + base.B2i32(1 < uint32(R))
ab:
	T = (j^-1)&32 + G + S
	U = 1
	V = H - U
	if V != 0 {
		i = i + 4
		d = d - U
		G = T
		H = V
		I = j
		goto H
	}
	W = T
	goto E
I:
	j = I
	goto J
K:
	L = K
	goto L
M:
	n = l
	goto N
O:
	O = 8
	goto P
Q:
	p = o
	goto R
S:
	P = 4
	goto T
U:
	r = q
	goto V
W:
	Q = 2
	goto X
Y:
	R = s
	goto Z
aa:
	S = J
	goto ab
F:
	X = W
	goto G
i:
	B = 0
	goto e
j:
	aa = Z
	goto k
l:
	v = u
	goto m
n:
	ab = 8
	goto o
p:
	x = w
	goto q
r:
	ac = 4
	goto s
t:
	z = y
	goto u
v:
	ad = 2
	goto w
x:
	ae = A
	goto y
z:
	e = E
	goto A
B:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = e
	m.StepsLeft = a
	return 1
C:
	switch af - 1 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
		goto g
	}
f:
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = ax
	m.StepsLeft = a
	return 1
ac:
	if c < 0 {
		goto ae
	}
	m.StepsLeft = a - 1
	aw = Fn6479(m, l1, C, c, 1, 0)
	b = m.M
	a = m.StepsLeft
	ak = aw
af:
	if 0 <= ak {
		goto f
	}
	goto d
ad:
	if c < 0 {
		goto ag
	}
	ai = 1
	m.StepsLeft = a - 1
	av = Fn6479(m, l1, C, c, ai, ai)
	b = m.M
	a = m.StepsLeft
	aj = av
ah:
	if 0 <= aj {
		goto f
	}
	goto d
ag:
	aj = -1
	goto ah
ae:
	ak = -1
	goto af
a:
	m.StepsLeft = a
	return 0
}
func Fn6785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, e, p, j, q, r, f, s, k, l, n, t, u, v, g int32
	var w, o, h, i, x, y, z, A, d int32
	a = l2
	if l0 != 0 {
		goto c
	}
	if 128 <= uint32(a) {
		c = 4
		goto b
	}
	return 1
b:
	if uint32(a) <= 2047 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		goto f
	}
	g = 4
	w = base.B2i32(uint32(c) < uint32(g))
	if uint32(c) < uint32(g) {
		goto g
	}
	o = g
h:
	if base.B2i32(l0 == 0)|w != 0 {
		d = o
		goto a
	}
	h = 63
	i = 128
	x = a&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(x)
	y = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(y)
	z = int32(uint32(a)>>6)&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(z)
	A = int32(uint32(a)>>12)&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(A)
	d = 4
a:
	return d
i:
	if 127 < uint32(a) {
		c = l1
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
c:
	if 0 < l1 {
		goto i
	}
	return -1
d:
	e = 2
	p = base.B2i32(uint32(c) < uint32(e))
	if uint32(c) < uint32(e) {
		goto j
	}
	j = e
k:
	if base.B2i32(l0 == 0)|p != 0 {
		d = j
		goto a
	}
	q = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(q)
	r = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(r)
	return 2
j:
	j = -1
	goto k
e:
	if a&63488 == 55296 {
		goto l
	}
	f = 3
	s = base.B2i32(uint32(c) < uint32(f))
	if uint32(c) < uint32(f) {
		goto m
	}
	k = f
n:
	if base.B2i32(l0 == 0)|s != 0 {
		d = k
		goto a
	}
	l = 63
	n = 128
	t = a&l | n
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(t)
	u = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(u)
	v = int32(uint32(a)>>6)&l | n
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
	return 3
l:
	return -2
m:
	k = -1
	goto n
f:
	return -2
g:
	o = -1
	goto h
}
func Fn7030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aj, ak, al, am, f, g, h, an, E, ao, i, d, F, G, H, j int32
	var I, J, k, l, K, L, n, o, N, p, q, O, r, s, P, Q int32
	var R, S, T, U, V, W, ap, t, X, Y, u, Z, v, w, aa, x int32
	var y, ab, z, A, ac, ad, e, aq, ar, ae, as, at, au, av, af, aw int32
	var ag, ah, ax, B, C, c, ay, D, az, aA, aB, aC, aD, aE, ai int32
	if l2 != 0 {
		goto d
	}
	B = l3
	C = 0
e:
	m.StepsLeft = a - 1
	c = Fn11707(m, 40, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	ai = 0
g:
	m.StepsLeft = a
	return ai
d:
	if l4 != 2 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if base.B2i32(aj != 0) == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8804368)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11704(m, 15, 524556, 8798590, 0)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	f = 0
	g = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	h = g - 1
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l2)+16)))
	if an&4 != 0 {
		goto h
	}
	if g == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(b, uint32(l2)))
	t = *(*int32)(unsafe.Add(b, uint32(ap+h<<2)))
	X = 0
	Y = 16
	u = int32(uint32(t) >> (uint(Y) % 32))
	if u != 0 {
		goto j
	}
	Z = X
k:
	if u != 0 {
		goto l
	}
	v = t
m:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto n
	}
	aa = 0
o:
	if w != 0 {
		goto p
	}
	x = v
q:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto r
	}
	ab = 0
s:
	if y != 0 {
		goto t
	}
	z = x
u:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto v
	}
	ac = 0
w:
	if A != 0 {
		goto x
	}
	ad = z
y:
	e = h<<5 | base.B2i32(t != X) | Z | aa | ab | ac + base.B2i32(1 < uint32(ad))
c:
	if e <= -15 {
		goto z
	}
	at = base.I32_div_s(e+7, int32(8))
	if uint32(l3) < uint32(at) {
		goto A
	}
	ag = 1
	if uint32(l3) <= uint32(ag) {
		goto B
	}
	ah = l3
C:
	ax = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	B = ah
	C = base.B2i32(ax&8 == 8)
	goto e
a:
	m.StepsLeft = a
	return 0
h:
	E = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if 0 < E {
		goto D
	}
	V = f
E:
	if g != 0 {
		goto F
	}
	W = 0
G:
	e = W
	goto c
D:
	ao = *(*int32)(unsafe.Add(b, uint32(l2)))
	i = ao
	d = h
	F = f
	G = E
	H = f
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 0 {
		goto I
	}
	j = -1
J:
	I = 0
	J = 16
	k = *(*int32)(unsafe.Add(b, uint32(i)))
	l = int32(uint32(k) >> (uint(J) % 32))
	if l != 0 {
		goto K
	}
	K = I
L:
	L = 0
	if l != 0 {
		goto M
	}
	n = k
N:
	o = int32(uint32(n) >> 8)
	if o != 0 {
		goto O
	}
	N = L
P:
	if o != 0 {
		goto Q
	}
	p = n
R:
	q = int32(uint32(p) >> 4)
	if q != 0 {
		goto S
	}
	O = 0
T:
	if q != 0 {
		goto U
	}
	r = p
V:
	s = int32(uint32(r) >> 2)
	if s != 0 {
		goto W
	}
	P = 0
X:
	if s != 0 {
		goto Y
	}
	Q = r
Z:
	if d != 0 {
		goto aa
	}
	R = K | base.B2i32(k != L) | N | O | P + base.B2i32(1 < uint32(Q))
ab:
	S = (j^-1)&32 + F + R
	T = 1
	U = G - T
	if U != 0 {
		i = i + 4
		d = d - T
		F = S
		G = U
		H = j
		goto H
	}
	V = S
	goto E
I:
	j = H
	goto J
K:
	K = J
	goto L
M:
	n = l
	goto N
O:
	N = 8
	goto P
Q:
	p = o
	goto R
S:
	O = 4
	goto T
U:
	r = q
	goto V
W:
	P = 2
	goto X
Y:
	Q = s
	goto Z
aa:
	R = I
	goto ab
F:
	W = V
	goto G
i:
	e = 0
	goto c
j:
	Z = Y
	goto k
l:
	v = u
	goto m
n:
	aa = 8
	goto o
p:
	x = w
	goto q
r:
	ab = 4
	goto s
t:
	z = y
	goto u
v:
	ac = 2
	goto w
x:
	ad = A
	goto y
z:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8804368)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	ae = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 115, ae, ae)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
A:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8804368)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	af = 0
	m.StepsLeft = a - 1
	Fn11704(m, 15, 116, af, af)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
B:
	ah = ag
	goto C
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	D = int32(uint32(B+7) >> 3)
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = D
	if C != 0 {
		goto ac
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = aA + D
ad:
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	aC = Fn6231(m, aB, c)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC <= 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = l2
	ai = 1
	goto g
ac:
	az = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = az + D
	goto ad
ae:
	m.StepsLeft = a - 1
	Fn11710(m, c, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	C = Fn7103(m, B, k, c, f, l)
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
	d = Fn8500(m)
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
	G = Fn8517(m, d, F, l, k)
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
	I = Fn8510(m, d, l1, n, l1, h)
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
	p = Fn8514(m, d, l1+o, n)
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
	Fn8501(m, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6378(m, c, 1024)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6378(m, c+1024, 64)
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
	u = Fn7123(m, c, 1024, 0, l4)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, i, 8536066)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 104, j, j)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8536066)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 101, q, q)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = g
	goto h
}
func Fn7179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, g, i, c, r, h, s, t, u, v, w, j, x, y, z int32
	var A, B, k, C, D, l, E, F, G, n, H, I, o, J, K, p int32
	var q, L, N, f int32
	e = m.G0
	d = e + -64
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if g != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	v = Fn7177(m, l0, 8945566, u)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j != 0 {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	A = Fn7177(m, l0, 8945578, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l != 0 {
		goto l
	}
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if n != -1 {
		goto n
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if o != -1 {
		goto p
	}
e:
	p = 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		f = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	m.StepsLeft = b - 1
	L = Fn6312(m, l0, 8968031, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if 0 < L {
		f = p
		goto d
	}
c:
	f = 0
d:
	m.G0 = d - -64
	m.StepsLeft = b
	return f
g:
	switch g - 1126 {
	case 0:
		i = 12977920
		goto f
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto u
	case 86:
		goto v
	case 87:
		goto w
	case 88:
		goto x
	case 89:
		goto y
	case 90:
		goto z
	case 91:
		goto A
	default:
	}
	switch g - 1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
u:
	c = 0
a:
	if c == 0 {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	h = r
F:
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h
	m.StepsLeft = b - 1
	s = Fn6312(m, l0, 8958239, e+-16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s <= 0 {
		goto c
	}
	f = 1
	goto d
f:
	c = i
	goto a
D:
	i = 12978284
	goto f
C:
	c = 12978256
	goto a
B:
	c = 12978228
	goto a
A:
	c = 12978200
	goto a
z:
	c = 12978172
	goto a
y:
	c = 12978144
	goto a
x:
	c = 12978116
	goto a
w:
	c = 12978088
	goto a
v:
	c = 12978060
	goto a
t:
	c = 12978032
	goto a
s:
	c = 12978004
	goto a
r:
	c = 12977976
	goto a
q:
	c = 12977948
	goto a
E:
	h = 0
	goto F
b:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	x = Fn7177(m, l0, 8945560, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto c
	}
	goto i
j:
	m.StepsLeft = b - 1
	C = Fn7177(m, l0, 8945572, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		goto c
	}
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	F = Fn7178(m, l0, 8848415, l, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto c
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	m.StepsLeft = b - 1
	H = Fn6312(m, l0, 8967971, e+-32)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H <= 0 {
		goto c
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	m.StepsLeft = b - 1
	J = Fn6312(m, l0, 8967983, e+-48)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J <= 0 {
		goto c
	}
	goto e
	goto e
}
func Fn7223(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8402110)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aP = 0
	m.StepsLeft = b - 1
	Fn11704(m, 5, 103, aP, aP)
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
	bU = Fn7217(m, aQ, l1, g)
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
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8409904)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bx = 0
	m.StepsLeft = b - 1
	Fn11704(m, 5, 124, bx, bx)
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
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8409904)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	by = 0
	m.StepsLeft = b - 1
	Fn11704(m, 5, 123, by, by)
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
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8409904)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	bz = 0
	m.StepsLeft = b - 1
	Fn11704(m, 5, 122, bz, bz)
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
func Fn7240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7156(m, l0+ag, c+ag, e, e)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8630498)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	a7 = 0
	m.StepsLeft = a - 1
	Fn11704(m, 5, 102, a7, a7)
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
	l = Fn11706(m, d, 8986334, 0)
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
	bu = Fn6479(m, bt, l, d, 0, 1)
	b = m.M
	a = m.StepsLeft
	a9 = bu
W:
	if 0 <= a9 {
		bb = l
		goto g
	}
	m.StepsLeft = a - 1
	Fn11710(m, l, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
X:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8630498)
	b = m.M
	a = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bc = 0
	m.StepsLeft = a - 1
	Fn11704(m, 5, 106, bc, bc)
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
	bx = Fn6479(m, bw, af, d, 0, 1)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8630498)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	a8 = 0
	m.StepsLeft = a - 1
	Fn11704(m, 5, 129, a8, a8)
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
func Fn7368(m *base.Module, l0 int32, l1 int32) {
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
	L = Fn7352(m, l0)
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
	e = Fn7342(m, l0, w)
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
	y = Fn6252(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	m.StepsLeft = b - 1
	Q = Fn6252(m, aB)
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
	z = 8798859
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	A = Fn6252(m, aE)
	a = m.M
	b = m.StepsLeft
	aF = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	m.StepsLeft = b - 1
	T = Fn6252(m, aF)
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
	B = 8804998
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	m.StepsLeft = b - 1
	C = Fn6252(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	m.StepsLeft = b - 1
	W = Fn6252(m, aK)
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
	D = Fn7353(m, l0)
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
	aX = Fn7344(m, aW, e)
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
	Fn7175(m, e)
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
	Fn7175(m, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7381(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn7197(m, l0, 134, 8798859, 8551622)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i = Fn6284(m, 12976932)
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
	J = Fn6235(m, s)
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
	K = Fn7171(m, h, i)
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
	N = Fn6299(m, i, 115, 0, f+12)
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
	Q = Fn6285(m, i)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7187(m, h)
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
	c = Fn6557(m, 12978564)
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
	D = Fn6552(m, c, l1, 12978564)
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
	Fn6609(m, c, 12978564)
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
func Fn7410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, f, d, V, W, A, X, B, Y, C, Z, e, l, aa, ab, ac int32
	var g, D, E, h, c, n, F, o, G, H, p, q, r, i, I, s int32
	var t, u, J, K, v, w, x, j, L, y, z, ad, ae, af, ag, N int32
	var ah, O, ai, P, aj, Q, ak, R, al, S, am, an, ao, T, ap, k int32
	U = m.G0
	f = U - 16
	m.G0 = f
	m.StepsLeft = a - 1
	d = Fn6390(m, 3)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, B, 8812257)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = a - 1
	Fn11704(m, 34, 524301, C, C)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = B
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return k
h:
	e = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(l2 == l)|base.B2i32(e < l) != 0 {
		g = l
		goto d
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l2)))
	if aa <= e {
		g = 0
		goto d
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(b, uint32(ab+e<<2)))
	g = ac
d:
	D = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	E = *(*int32)(unsafe.Add(b, uint32(D)+4))
	if E == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(g)+4))
	c = D
	n = E
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = *(*int32)(unsafe.Add(b, uint32(c+8)))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(o == 0)|base.B2i32(o != G) != 0 {
		s = o
		t = G
		goto e
	}
	H = 1
	p = F + H
	q = h + H
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if i == 0 {
		s = i
		t = r
		goto e
	}
	I = 1
	if i == r {
		p = p + I
		q = q + I
		goto k
	}
	s = i
	t = r
e:
	if s-t != 0 {
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	ae = Fn6547(m, d, ad)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, N, 8812257)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11704(m, 34, 524301, O, O)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	T = N
o:
	m.StepsLeft = a - 1
	Fn6388(m, d)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap == 0 {
		k = T
		goto b
	}
a:
	m.StepsLeft = a
	return 0
g:
	if l2 == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(b, uint32(l2)))
	A = W
q:
	if 0 < A {
		goto h
	}
	k = d
	goto b
p:
	A = -1
	goto q
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	S = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, S, 8812257)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(b, uint32(g)+4))
	*(*int32)(unsafe.Add(b, uint32(f))) = an
	m.StepsLeft = a - 1
	Fn11704(m, 34, 111, 8514042, f)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	T = S
	goto o
r:
	k = d
	goto b
n:
	aj = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if aj == 0 {
		goto c
	}
	Q = e + 1
	if l2 == 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l2)))
	R = ak
t:
	if Q < R {
		e = Q
		goto i
	}
	goto r
u:
	P = *(*int32)(unsafe.Add(b, uint32(c+16)))
	if P != 0 {
		c = c + 12
		n = P
		goto j
	}
	goto c
l:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if base.B2i32(u == 0)|base.B2i32(u != J) != 0 {
		y = u
		z = J
		goto f
	}
	K = 1
	v = n + K
	w = h + K
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if j == 0 {
		y = j
		z = x
		goto f
	}
	L = 1
	if j == x {
		v = v + L
		w = w + L
		goto v
	}
	y = j
	z = x
f:
	if y-z != 0 {
		goto u
	}
	goto m
s:
	R = -1
	goto t
}
func Fn7432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, p, q, r, s, t, u, g, v, h, w, x, i, j, y int32
	var k, l, z, e, A, B, C, n, D, E, F, G, H, I, o, J int32
	var K, L, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = 1
	switch l0 - f {
	case 0:
		goto d
	default:
		d = f
	case 2:
		goto f
	case 3:
		goto g
	case 14:
		goto h
	case 15:
		goto i
	case 16:
		goto j
	}
c:
	m.StepsLeft = a
	return d
b:
	d = 1
	goto c
j:
	L = *(*int32)(unsafe.Add(b, uint32(c)+56))
	*(*int32)(unsafe.Add(b, uint32(l3))) = L
	goto b
i:
	K = *(*int32)(unsafe.Add(b, uint32(c)+52))
	*(*int32)(unsafe.Add(b, uint32(l3))) = K
	goto b
h:
	if c == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(b, uint32(l3)+56))
	v = *(*int32)(unsafe.Add(b, uint32(l3)+52))
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = v
	h = 0
	w = *(*int32)(unsafe.Add(b, uint32(c)+56))
	m.StepsLeft = a - 1
	Fn11710(m, w, 8986334, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = i
	if g == i {
		goto e
	}
	m.StepsLeft = a - 1
	j = Fn6265(m, g)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+56)) = j
	if j == 0 {
		d = h
		goto c
	}
e:
	k = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	if k == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	l = Fn7378(m, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn8217(m, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	E = Fn7377(m, c+20, e)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8196(m, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if E != 0 {
		d = 1
		goto c
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8764967)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 786691, o, o)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	r = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	Fn6388(m, r)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(c)+56))
	m.StepsLeft = a - 1
	Fn11710(m, t, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 0
	goto b
g:
	p = *(*int32)(unsafe.Add(b, uint32(c)+48))
	m.StepsLeft = a - 1
	Fn6388(m, p)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return 0
k:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8764967)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11704(m, 11, 524294, n, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn7495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, I, f, j, J, t, K, L, N, O, P, k, Q, u, R, l int32
	var g, n, o, S, T, U, c, V, v, p, W, w, x, y, z, A int32
	var X, Y, Z, aa, ab, B, q, ac, C, h, r, s, ad, ae, af, i int32
	var ag, ah, ai, aj, D, E, ak, F, G, al, H, e int32
	var am, an int64
	d = 0
	I = m.G0
	f = I - 48
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == d {
		e = d
		goto a
	}
	if j == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	t = J
h:
	if t == 0 {
		goto i
	}
j:
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = an
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	k = Fn6228(m, P, f+8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if k < 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	l = R
l:
	if l <= k {
		e = d
		goto a
	}
	g = k
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = 0
	if base.B2i32(n == o)|base.B2i32(g < o) != 0 {
		c = o
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S <= g {
		c = 0
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T+g<<2)))
	c = U
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = 256
	p = V & v
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p != W&v {
		goto n
	}
	m.StepsLeft = b - 1
	x = Fn6392(m, c, l2)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto o
	}
	y = x
p:
	z = y
q:
	if z != 0 {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A == 0 {
		goto r
	}
	if l3 != 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	B = aa
	q = ab
t:
	if q == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	C = ac
v:
	if C <= 0 {
		goto e
	}
	h = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	s = 0
	if base.B2i32(r == s)|base.B2i32(h < s) != 0 {
		i = s
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad <= h {
		i = 0
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae+h<<2)))
	i = af
f:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if ag == 4 {
		goto x
	}
y:
	D = h + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if E == 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ak
A:
	if D < F {
		h = D
		goto w
	}
e:
	G = g + 1
	if G != l {
		g = G
		goto m
	}
	e = d
a:
	m.G0 = f + 48
	m.StepsLeft = b
	return e
g:
	t = 1
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.B2i32(L == 1) == 0 {
		e = d
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn6238(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto j
	}
b:
	m.StepsLeft = b
	return 0
k:
	l = -1
	goto l
B:
	if l1 != 0 {
		goto C
	}
D:
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if al == 8 {
		goto E
	}
	H = 1
F:
	e = H
	goto a
n:
	if p != 0 {
		goto G
	}
	w = 1
H:
	z = w
	goto q
G:
	w = -1
	goto H
o:
	y = 0 - x
	goto p
c:
	goto B
r:
	if l3 == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Y = Fn8423(m, l3, X)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		goto e
	}
	goto c
s:
	B = l3
	q = A
	goto t
u:
	C = -1
	goto v
x:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	ai = Fn8423(m, B, ah)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == 0 {
		goto c
	}
	goto y
z:
	F = -1
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto D
E:
	H = 2
	goto F
}
func Fn7761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8986334
	m.StepsLeft = b - 1
	B = Fn6312(m, l2, 8976418, c)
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
	Fn7753(m, l2, d, l3)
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
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8986334
	m.StepsLeft = b - 1
	i = Fn6312(m, l2, 8953287, c - -64)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8986334
	m.StepsLeft = b - 1
	l = Fn6312(m, l2, 8953346, c+48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8986334
	m.StepsLeft = b - 1
	p = Fn6312(m, l2, 8968757, c+32)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn7754(m, l2, 8478093, e, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8986334
	m.StepsLeft = b - 1
	t = Fn6312(m, l2, 8953314, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn7909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	R = Fn8508(m, Q, w, c, l, h)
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
	f = Fn6296(m, e, r+(c+32), k)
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
	j = Fn6296(m, e, B+w, n)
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
func Fn7938(m *base.Module, l0 int32) int32 {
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
	v = Fn6538(m, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn6530(m, v)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn7988(m, x)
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
	d = Fn8399(m)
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
	E = Fn8544(m, i)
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
	J = Fn7559(m, d, c+12, E, k, l, I)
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
	n = Fn6552(m, L, c+8, 12996640)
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
	O = Fn7564(m, d, o, n)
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
	Fn11710(m, Q, 8986334, 0)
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
	S = Fn7566(m, d, p, q)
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
	g = Fn11706(m, U, 8986334, 0)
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
	W = Fn7566(m, d, g, q)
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
	Fn8400(m, d)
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
	Fn6389(m, Z, aa, ab)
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
	Fn11710(m, ad, 8986334, r)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8400(m, d)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8576968)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11704(m, 33, 524294, j, j)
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
func Fn8463(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, W, e, w, x, X, y, z, Y, Z, h, f, A, c, aa, k int32
	var B, C, ab, ac, n, D, s, E, ad, ae, F, j, G, af, ag, o int32
	var t, H, ah, ai, I, l, J, aj, ak, p, K, u, L, al, N, am int32
	var O, P, q, an, ao, r, Q, v, R, ap, d, S, T, U, V, g int32
	var aq, ar int64
	i = 0
	W = m.G0
	e = W - 32
	m.G0 = e
	w = 58
	m.StepsLeft = b - 1
	x = Fn17662(m, l1, w)
	a = m.M
	b = m.StepsLeft
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if X == w {
		goto f
	}
	y = i
g:
	if y != 0 {
		goto h
	}
	c = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = l1
	B = c
	C = aa
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ab = Fn6250(m, base.I32_extend8_s(C))
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		d = c
		goto a
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	n = ac + B*10 - 48
	if 255 < uint32(n) {
		d = c
		goto a
	}
	D = k + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	E = 0
	if base.B2i32(s == E)|base.B2i32(s == 46) == E {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if ad != 46 {
		d = c
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	F = 0
	j = k + 4
	G = ae
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	af = Fn6250(m, base.I32_extend8_s(G))
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		d = c
		goto a
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(j-2))))
	o = ag + F*10 - 48
	if 255 < uint32(o) {
		d = c
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	H = 0
	if base.B2i32(t == H)|base.B2i32(t == 46) == H {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(o)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if ah != 46 {
		d = c
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	I = 0
	l = j
	J = ai
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aj = Fn6250(m, base.I32_extend8_s(J))
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		d = c
		goto a
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	p = ak + I*10 - 48
	if 255 < uint32(p) {
		d = c
		goto a
	}
	K = l + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = 0
	if base.B2i32(u == L)|base.B2i32(u == 46) == L {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(p)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if al != 46 {
		d = c
		goto a
	}
	N = l + 2
	am = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	O = 0
	P = am
	q = N
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	an = Fn6250(m, base.I32_extend8_s(P))
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		d = c
		goto a
	}
	ao = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	r = ao + O*10 - 48
	if 255 < uint32(r) {
		d = c
		goto a
	}
	Q = q + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = 0
	if base.B2i32(v == R)|base.B2i32(v == 46) == R {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(r)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	d = base.B2i32(ap == 0)
a:
	if d != 0 {
		goto q
	}
	S = c
r:
	g = S
b:
	m.G0 = e + 32
	m.StepsLeft = b
	return g
d:
	aq = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	g = 16
	goto b
c:
	if f < 0 {
		goto d
	}
	if f != 0 {
		goto s
	}
t:
	T = l0 + f
	U = 16 - h
	if U != 0 {
		goto u
	}
v:
	if f == h {
		goto e
	}
	V = h - f
	if V == 0 {
		goto e
	}
	base.MemoryCopy(m, T-h+16, e+4+f, V)
e:
	g = 16
	goto b
f:
	y = x
	goto g
h:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = -4294967296
	m.StepsLeft = b - 1
	Y = Fn8481(m, l1, 58, z, 3993, e+4)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto w
	}
	if Y == 0 {
		g = i
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if f == -1 {
		goto x
	}
	if h == 16 {
		g = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if 3 < A {
		g = i
		goto b
	}
	switch A - 2 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	if base.B2i32(f == 0)|base.B2i32(f == h) != 0 {
		g = i
		goto b
	}
	goto c
w:
	m.StepsLeft = b
	return 0
x:
	if h != 16 {
		g = i
		goto b
	}
	goto d
z:
	if h <= 0 {
		goto c
	}
	g = i
	goto b
y:
	if base.B2i32(f == 0)|base.B2i32(f == h) != 0 {
		goto c
	}
	g = i
	goto b
j:
	if n != 0 {
		k = D
		B = n
		C = s
		goto i
	}
	d = c
	goto a
l:
	if o != 0 {
		F = o
		j = j + 1
		G = t
		goto k
	}
	d = c
	goto a
n:
	if p != 0 {
		I = p
		l = K
		J = u
		goto m
	}
	d = c
	goto a
p:
	if r != 0 {
		O = r
		P = v
		q = Q
		goto o
	}
	d = c
	goto a
q:
	S = 4
	goto r
s:
	base.MemoryCopy(m, l0, e+4, f)
	goto t
u:
	base.MemoryFill(m, T, int32(0), U)
	goto v
}
func Fn8549(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, i, c, g, n, o, p, q, F, G, j, H, r, I, s, J int32
	var K, L, N, O, h, d, t, k, u, P, v, w, x, e, Q, R int32
	var y, z, A, B, C, S, T, D, U, V, l int32
	var E int64
	f = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	if l0 == f {
		h = f
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(n != 256)&base.B2i32(n != 128) != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+132))
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if q == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = m.T0[p].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = F
h:
	if d == 0 {
		goto d
	}
	if base.B2i32(d == 0)|0 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t == 0 {
		goto e
	}
	k = d
	u = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	P = Fn17663(m, 8634269, u)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto j
	}
	v = k + 20
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		k = v
		u = w
		goto i
	}
e:
	x = 0
k:
	if x == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = i + -48
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i + -52
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = 8634269
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = E
	m.StepsLeft = b - 1
	Q = Fn8419(m, l0, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	y = -1
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(z+1) < 2 {
		goto l
	}
	A = z
m:
	if Q != 1 {
		goto n
	}
	B = A
o:
	l = B
f:
	m.G0 = c - -64
	m.StepsLeft = b
	return l
d:
	if l0 != 0 {
		goto p
	}
g:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8633550)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	D = 0
	m.StepsLeft = b - 1
	Fn11704(m, 6, 159, D, D)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	l = -1
	goto f
c:
	d = h
	goto h
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		h = f
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if H == 0 {
		h = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if r == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+108))
	s = I
r:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+128))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, J, s)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		h = N
		goto c
	}
b:
	m.StepsLeft = b
	return 0
q:
	s = 0
	goto r
j:
	x = k
	goto k
l:
	A = y
	goto m
n:
	B = y
	goto o
s:
	V = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l = V
	goto f
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto s
	}
	goto g
	goto g
}
func Fn8769(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn8013(m, z, A, B)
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
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8404962)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 786690, q, q)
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
	V = Fn8198(m, l0, 408, U)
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
	I = Fn8101(m, f, H, o, 0)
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
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8404962)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 524304, r, r)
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
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8696516)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = b - 1
	Fn11704(m, 16, 142, s, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn8082(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = d
	goto b
}
func Fn8869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, k, l, n, o, p, e, q, r, s, d, t, u, v, f int32
	var g, w, x, y, z, h, A, B, C, D, E, F, G, H, I, i int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	k = j&237 | l6<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(k)
	if l3 != 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if u&4 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = 2
	if uint32(f) < uint32(v-f) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+32, l0, g)
b:
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	H = Fn8863(m, l0, l5)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = H
f:
	m.StepsLeft = b
	return i
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l == 1 {
		goto b
	}
	if uint32(l4) <= 16 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8414933)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 109, e, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
i:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	s = r | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(s)
	d = 0
	t = base.B2i32(l4 == d)
	if t == d {
		goto j
	}
k:
	if l4 == d {
		goto b
	}
	base.MemoryCopy(m, l0, l3, l4)
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l4 == n {
		goto i
	}
	goto h
a:
	m.StepsLeft = b
	return 0
j:
	base.MemoryCopy(m, l0+32, l3, l4)
	goto k
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if w&32 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l2
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		i = c
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	G = F | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(G)
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 == x {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8601050)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 105, h, h)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn9024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, F, d, f, G, n, g, o, H, p, q, e, I, J, K, L int32
	var N, O, P, Q, R, r, S, s, T, t, h, u, U, v, w, i int32
	var V, W, X, x, Y, y, Z, aa, ab, ac, ad, z, j, A, ae, B int32
	var C, k, af, ag, ah, D, ai, E, aj, ak, al, c int32
	l = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l
	f = 1
	if l1 == l {
		c = f
		goto b
	}
	G = *(*int32)(unsafe.Add(b, uint32(l1)))
	if G == 0 {
		c = f
		goto b
	}
	if base.B2i32(l1 == 0)|0 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l1)))
	if n == 0 {
		goto c
	}
	g = l1
	o = n
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	H = Fn17663(m, 8629964, o)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		goto h
	}
	p = g + 20
	q = *(*int32)(unsafe.Add(b, uint32(p)))
	if q != 0 {
		g = p
		o = q
		goto g
	}
c:
	e = 0
i:
	if e == 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if I&1 != 0 {
		c = f
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if J == 5 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, r, 8481811)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 103, s, s)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = r
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
d:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	if t == 0 {
		goto e
	}
	h = l1
	u = t
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	U = Fn17663(m, 8743748, u)
	b = m.M
	a = m.StepsLeft
	if U == 0 {
		goto m
	}
	v = h + 20
	w = *(*int32)(unsafe.Add(b, uint32(v)))
	if w != 0 {
		h = v
		u = w
		goto l
	}
e:
	i = 0
n:
	if i != 0 {
		goto o
	}
p:
	if base.B2i32(l1 == 0)|0 != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(b, uint32(l1)))
	if z == 0 {
		goto f
	}
	j = l1
	A = z
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ae = Fn17663(m, 8583443, A)
	b = m.M
	a = m.StepsLeft
	if ae == 0 {
		goto r
	}
	B = j + 20
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		j = B
		A = C
		goto q
	}
f:
	k = 0
s:
	if k != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = -1
	c = 1
	goto b
h:
	e = g
	goto i
j:
	K = *(*int32)(unsafe.Add(b, uint32(e)+8))
	L = *(*int32)(unsafe.Add(b, uint32(e)+12))
	N = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	O = *(*int32)(unsafe.Add(b, uint32(N)+12))
	m.StepsLeft = a - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, K, L)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto d
	}
	goto k
a:
	m.StepsLeft = a
	return 0
m:
	i = h
	goto n
o:
	m.StepsLeft = a - 1
	V = Fn6679(m, i, d+12)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(b, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	ac = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	m.StepsLeft = a - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, l0, aa)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto p
v:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, x, 8481811)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 103, y, y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = x
	goto b
r:
	k = j
	goto s
t:
	m.StepsLeft = a - 1
	af = Fn6679(m, k, d+8)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(b, uint32(d)+8))
	al = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if ak != al {
		c = 0
		goto b
	}
	goto u
w:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, D, 8481811)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	E = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 103, E, E)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = D
	goto b
}
func Fn9266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ax, k, b, ay, u, v, w, x, y, z, A, B, C, D, E, F int32
	var G, l, n, H, e, o, I, J, K, L, f, N, O, P, Q, R int32
	var g, S, T, h, U, V, W, X, i, Y, Z, aa, ab, d, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, p, q, r, az, aA, aB, j, s, aw, t int32
	ax = m.G0
	k = 16
	b = ax - k
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l7)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+7)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+6)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+3)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l6))))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(B)
	C = 8
	D = 24
	E = x | w<<(uint(C)%32) | v<<(uint(k)%32) | u<<(uint(D)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = B | A<<(uint(C)%32) | z<<(uint(k)%32) | y<<(uint(D)%32)
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = ay & 7
	if l2 == 0 {
		t = G
	} else {
		l = l0
		n = l1
		H = l2
		e = G
		o = 0
		I = E
		J = F
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			if e == 0 {
				K = *(*int32)(unsafe.Add(a, uint32(b)))
				L = *(*int32)(unsafe.Add(a, uint32(b)+4))
				f = 4
				N = 252645135
				O = (K ^ int32(uint32(L)>>(uint(f)%32))) & N
				P = O<<(uint(f)%32) ^ L
				Q = 65535
				R = K ^ O
				g = 16
				S = P&Q ^ int32(uint32(R)>>(uint(g)%32))
				T = S ^ P
				h = 2
				U = S<<(uint(g)%32) ^ R
				V = 858993459
				W = (int32(uint32(T)>>(uint(h)%32)) ^ U) & V
				X = W ^ U
				i = 8
				Y = W<<(uint(h)%32) ^ T
				Z = 16711935
				aa = (int32(uint32(X)>>(uint(i)%32)) ^ Y) & Z
				ab = aa ^ Y
				d = 1
				ac = aa<<(uint(i)%32) ^ X
				ad = 1431655765
				ae = (int32(uint32(ab)>>(uint(d)%32)) ^ ac) & ad
				*(*int32)(unsafe.Add(a, uint32(b))) = ae ^ ac
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae<<(uint(d)%32) ^ ab
				m.StepsLeft = c - 1
				Fn9241(m, b, l3, d)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn9241(m, b, l4, 0)
				a = m.M
				c = m.StepsLeft
				m.StepsLeft = c - 1
				Fn9241(m, b, l5, d)
				a = m.M
				c = m.StepsLeft
				af = *(*int32)(unsafe.Add(a, uint32(b)))
				ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
				ah = (af ^ int32(uint32(ag)>>(uint(d)%32))) & ad
				ai = ah ^ af
				aj = ah<<(uint(d)%32) ^ ag
				ak = (int32(uint32(ai)>>(uint(i)%32)) ^ aj) & Z
				al = ak ^ aj
				am = ak<<(uint(i)%32) ^ ai
				an = (int32(uint32(al)>>(uint(h)%32)) ^ am) & V
				ao = an<<(uint(h)%32) ^ al
				ap = am ^ an
				aq = ao&Q ^ int32(uint32(ap)>>(uint(g)%32))
				ar = aq ^ ao
				as = aq<<(uint(g)%32) ^ ap
				at = (int32(uint32(ar)>>(uint(f)%32)) ^ as) & N
				*(*int32)(unsafe.Add(a, uint32(b))) = at ^ as
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = at<<(uint(f)%32) ^ ar
				au = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
				av = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
				p = o + 1
				q = au
				r = av
			} else {
				p = o
				q = I
				r = J
			}
			az = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+e))))
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
			aB = az ^ aA
			*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aB)
			j = 1
			s = (e + j) & 7
			aw = H - j
			if aw != 0 {
				l = l + j
				n = n + j
				H = aw
				e = s
				o = p
				I = q
				J = r
				continue
			}
			break
			break
		}
		if p == 0 {
			t = s
		} else {
			*(*int32)(unsafe.Add(a, uint32(l6)+4)) = q
			*(*int32)(unsafe.Add(a, uint32(l6))) = r
			t = s
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = t
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn9775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, v, e, w, c, f, x, g, y, h, z, i, A, j, B, k int32
	var C, l, D, n, E, o, F, p, G, q, H, r, I, s, J, t int32
	var K, L, u, N, O int32
	if l1 == 0 {
		m.StepsLeft = d
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	e = v + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(e)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	c = 8
	f = w + int32(uint32(e)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(f)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	g = x + int32(uint32(f)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(g)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	h = y + int32(uint32(g)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(h)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	i = z + int32(uint32(h)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(i)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	j = A + int32(uint32(i)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(j)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	k = B + int32(uint32(j)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(k)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	l = C + int32(uint32(k)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(l)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	n = D + int32(uint32(l)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(n)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	o = E + int32(uint32(n)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(o)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	p = F + int32(uint32(o)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(p)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	q = G + int32(uint32(p)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(q)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	r = H + int32(uint32(q)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(r)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	s = I + int32(uint32(r)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(s)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	t = J + int32(uint32(s)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(t)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	L = K + int32(uint32(t)>>(uint(c)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(L)
	u = 0
	m.StepsLeft = d - 1
	N = Fn9785(m, l0, l1, l2, l3, l4, u, u)
	a = m.M
	d = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		m.StepsLeft = d
		return 0
	}
	m.StepsLeft = d
	return N
}
func Fn9815(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn17663(m, 8610312, s)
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
	S = Fn6679(m, g, l0+12)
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
	U = Fn17663(m, 8397001, w)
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
	ab = Fn17663(m, 8698859, C)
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
	ai = Fn17663(m, 8424873, H)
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
	aj = Fn6679(m, n, l0+16)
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
	V = Fn6694(m, i, c+12, z, c+8)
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
	Fn11710(m, X, 8986334, 0)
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
	ac = Fn6694(m, k, c+12, F, c+8)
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
	Fn11710(m, ae, 8986334, 0)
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
	al = Fn17663(m, 8645607, L)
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
	am = Fn6679(m, p, l0+4)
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
func Fn9957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn7323(m, c, aa)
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
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8647054)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	E = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 173, E, E)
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
	ax = Fn8320(m, L, c, K, J)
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
	av = Fn7293(m, L, c, K, J)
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
	Fn7295(m, c, aa)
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
func Fn10120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, e, r, s, t, u, v, h, i, w, x, y, j, k, z int32
	var A, B, c, l, C, D, n, o, E, F, G, f, H, I, J, p int32
	var q, K, L, N int32
	var O int64
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v
	h = 1 - g
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h * w
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x * h
	y = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	j = y
	k = d + 12
c:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	m.StepsLeft = b - 1
	A = Fn6868(m, j, l1, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l != 1 {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = O
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	p = f + 4
	q = J
f:
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	m.StepsLeft = b - 1
	L = Fn6868(m, q, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b
	return base.B2i32(L != 0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	j = t
	k = e + 4
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 0
e:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D
	n = 1 - l
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n * E
	F = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F * n
	G = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	p = c + 12
	q = G
	goto f
}
func Fn10227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, n, 8637222)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 128, o, o)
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
	t = Fn10228(m, l0, l1, l2, l3, s&1)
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
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, j, 8637370)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 106, k, k)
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
	C = Fn6465(m, p)
	a = m.M
	b = m.StepsLeft
	D = base.I32_div_s(C+7, int32(8))
	e = D
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	f = 0
	m.StepsLeft = b - 1
	g = Fn6393(m, e, 8986334, f)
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
	F = Fn10228(m, l0, g, d+12, e, 1)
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
	Fn6396(m, g, T, 8986334, 0)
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
	Q = Fn8267(m, l1, I, g, J, K, L, N, O, P)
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
func Fn10450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, j, f, k, v, l, w, x, n, y, z, A, B, o, C int32
	var p, D, q, E, r, F, G, s, H, t, I, g, h, d, i, J int32
	var K, L, N, O, e int32
	u = m.G0
	c = u - 80
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l2 != 64 {
		e = 0
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+272)))
	k = f & 2
	if f&8 != 0 {
		goto d
	}
	if k == 0 {
		g = l4
		h = l3
		d = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, s, 8400173)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 243, t, t)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = s
b:
	m.G0 = c + 80
	m.StepsLeft = a
	return e
c:
	i = 1
	J = *(*int32)(unsafe.Add(b, uint32(l0)+528))
	K = *(*int32)(unsafe.Add(b, uint32(l0)))
	L = *(*int32)(unsafe.Add(b, uint32(j)+4))
	m.StepsLeft = a - 1
	N = Fn7290(m, h, g, l1, j+9, int32(uint32(d)>>2)&i, int32(uint32(d)>>3)&i, int32(uint32(d)>>4)&i, l0+273, J, K, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = N
	goto b
d:
	if k == 0 {
		goto e
	}
	p = 64
	if l4 == p {
		g = p
		h = l3
		d = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, q, 8400173)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 166, r, r)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = q
	goto b
e:
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = c + 16
	m.StepsLeft = a - 1
	w = Fn8416(m, v, l3, l4, l, c+12)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	n = 64
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if y == n {
		z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+272)))
		g = n
		h = l
		d = z
		goto c
	}
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8400173)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 241, o, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		e = 0
		goto b
	}
a:
	m.StepsLeft = a
	return 0
}
func Fn10493(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, c, r, e, g, s, h, d, t, u, v, i, w, f, x int32
	var y, z, A, j, k, B, l, C, n, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T int32
	var o int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn6268(m, l0, 364)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+332)) = o
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto d
	}
	h = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if d != 0 {
		goto f
	}
	i = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = i
	w = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if w != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if l == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	m.StepsLeft = b - 1
	n = Fn6268(m, l, C)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = n
	if n == 0 {
		goto b
	}
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	E = *(*int32)(unsafe.Add(a, uint32(c)+336))
	m.StepsLeft = b - 1
	Fn8400(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+332))
	m.StepsLeft = b - 1
	Fn8395(m, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn11710(m, I, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+344))
	m.StepsLeft = b - 1
	Fn11710(m, K, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn8082(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+352))
	m.StepsLeft = b - 1
	Fn6466(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+356))
	m.StepsLeft = b - 1
	Fn6466(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11710(m, c, 8986334, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = g + 1
	if base.B2i32(0 < g) == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = s
	goto e
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if t == 0 {
		goto m
	}
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	i = v
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = u + 1
	goto n
h:
	m.StepsLeft = b - 1
	f = Fn8399(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = f
	if f == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	m.StepsLeft = b - 1
	z = Fn8414(m, f, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	goto i
j:
	m.StepsLeft = b - 1
	k = Fn6265(m, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	if k == 0 {
		goto b
	}
	goto k
l:
	m.StepsLeft = b
	return c
}
func Fn10602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn6252(m, N)
	a = m.M
	b = m.StepsLeft
	O = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	m.StepsLeft = b - 1
	t = Fn6252(m, O)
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
	w = Fn10172(m, l1)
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
	R = Fn6663(m, f, x, 256)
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
	W = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[56])))
	m.StepsLeft = b - 1
	X = Fn9681(m, f)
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
	Z = Fn9676(m, f, -1, W, 11)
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
	ab = Fn9682(m, f)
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
	ad = Fn6666(m, f)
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
	Fn6671(m, e+4)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	am = Fn10606(m, l0, l2)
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
	Fn11702(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11703(m, 8986334, 0, 8444528)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = b - 1
	Fn11704(m, 57, 114, s, s)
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
	Fn6671(m, c)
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
func Fn10824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	g = Fn11058(m, l1, l2, o, n, l5, l6)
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
	Fn7855(m, g)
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
	e = Fn11057(m, l1, l2, l, k, l5, l6)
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
	z = Fn10769(m, l0, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7872(m, e)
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
	Fn7872(m, e)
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
	I = Fn7130(m, 3727, 8777072, l0, g, h, h, h)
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
	Fn6388(m, p)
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
	Fn6518(m, p)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = i
	goto c
}
func Fn11070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8536179)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 116, o, o)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8536179)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 133, n, n)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8536179)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 131, l, l)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8536179)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 121, k, k)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8536179)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11704(m, 9, 132, f, f)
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
func Fn11346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	a := m.M
	var ap, s, b, aq, E, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, u, S, j, v, T, U, V, W, X, d, h, w, k, e int32
	var Y, x, ar, as, l, n, Z, aa, f, at, au, ab, g, ac, i, ad int32
	var o, ae, af, y, ag, p, q, av, ah, aw, ai, ax, aj, ay, ak, al int32
	var am, an, z, A, B, az, aA, aB, r, C, ao, D int32
	ap = m.G0
	s = 16
	b = ap - s
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(l5)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(L)
	N = 8
	O = 24
	P = H | G<<(uint(N)%32) | F<<(uint(s)%32) | E<<(uint(O)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	Q = L | K<<(uint(N)%32) | J<<(uint(s)%32) | I<<(uint(O)%32)
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = aq & 7
	if l2 == 0 {
		D = R
	} else {
		t = l0
		u = l1
		S = l2
		j = R
		v = 0
		T = P
		U = Q
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			if j == 0 {
				V = *(*int32)(unsafe.Add(a, uint32(b)+4))
				W = 16
				X = *(*int32)(unsafe.Add(a, uint32(b)))
				d = int32(uint32(V) >> (uint(W) % 32))
				h = V
				w = X
				k = int32(uint32(X) >> (uint(W) % 32))
				e = l3
				Y = 3
				x = 5
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					ar = *(*int32)(unsafe.Add(a, uint32(e+12)))
					as = *(*int32)(unsafe.Add(a, uint32(e)))
					l = -1
					n = 65535
					Z = (as + (k&(d^l) + w + d&h)) & n
					aa = 1
					f = Z<<(uint(aa)%32) | int32(uint32(Z)>>15)
					at = *(*int32)(unsafe.Add(a, uint32(e+8)))
					au = *(*int32)(unsafe.Add(a, uint32(e+4)))
					ab = (au + k + h&(f^l) + d&f) & n
					g = ab<<2 | int32(uint32(ab)>>14)
					ac = (at + h + d&(g^l) + f&g) & n
					i = ac<<3 | int32(uint32(ac)>>13)
					ad = (ar + d + f&(i^l) + i&g) & n
					o = ad<<5 | int32(uint32(ad)>>11)
					ae = e + 16
					af = x - aa
					if af != 0 {
						d = o
						h = i
						w = f
						k = g
						e = ae
						x = af
						continue
					}
					y = Y - 1
					if y != 0 {
						if y == 2 {
							ag = 6
						} else {
							ag = 5
						}
						p = 63
						q = 2
						av = *(*int32)(unsafe.Add(a, uint32(l3+o&p<<(uint(q)%32))))
						ah = av + f
						aw = *(*int32)(unsafe.Add(a, uint32(l3+ah&p<<(uint(q)%32))))
						ai = aw + g
						ax = *(*int32)(unsafe.Add(a, uint32(l3+ai&p<<(uint(q)%32))))
						aj = ax + i
						ay = *(*int32)(unsafe.Add(a, uint32(l3+aj&p<<(uint(q)%32))))
						d = ay + o
						h = aj
						w = ah
						k = ai
						e = ae
						Y = y
						x = ag
						continue
					}
					break
					break
				}
				ak = 65535
				al = 16
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = i&ak | o<<(uint(al)%32)
				*(*int32)(unsafe.Add(a, uint32(b))) = f&ak | g<<(uint(al)%32)
				am = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
				an = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
				z = v + 1
				A = an
				B = am
			} else {
				z = v
				A = T
				B = U
			}
			az = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+j))))
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
			aB = az ^ aA
			*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aB)
			r = 1
			C = (j + r) & 7
			ao = S - r
			if ao != 0 {
				t = t + r
				u = u + r
				S = ao
				j = C
				v = z
				T = A
				U = B
				continue
			}
			break
			break
		}
		if z == 0 {
			D = C
		} else {
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = A
			*(*int32)(unsafe.Add(a, uint32(l4))) = B
			D = C
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = D
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn11387(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn17663(m, 8583443, t)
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
	S = Fn6679(m, j, c+12)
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
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	N = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, N, 8482628)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	O = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, h, O, O)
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
	W = Fn17663(m, 8583450, x)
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
	X = Fn6679(m, l, c+12)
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
	ab = Fn17663(m, 8752644, B)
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
	ai = Fn17663(m, 8401238, F)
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
	ap = Fn17663(m, 8572564, J)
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
	aq = Fn6679(m, r, l0+84)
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
func Fn11398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, f, b, K, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, g, h, C, d, i, D, E, F, G, H, j, k, l, L, N int32
	var O, e, n, I, o int32
	J = m.G0
	f = 16
	b = J - f
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l5)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(w)
	x = 8
	y = 24
	z = s | r<<(uint(x)%32) | q<<(uint(f)%32) | p<<(uint(y)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = w | v<<(uint(x)%32) | u<<(uint(f)%32) | t<<(uint(y)%32)
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	B = K & 7
	if l2 == 0 {
		o = B
	} else {
		g = l0
		h = l1
		C = l2
		d = B
		i = 0
		D = z
		E = A
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			if d == 0 {
				F = 1
				m.StepsLeft = c - 1
				Fn9240(m, b, l3, F)
				a = m.M
				c = m.StepsLeft
				G = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
				H = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
				j = i + F
				k = H
				l = G
			} else {
				j = i
				k = D
				l = E
			}
			L = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+d))))
			N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
			O = L ^ N
			*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(O)
			e = 1
			n = (d + e) & 7
			I = C - e
			if I != 0 {
				g = g + e
				h = h + e
				C = I
				d = n
				i = j
				D = k
				E = l
				continue
			}
			break
			break
		}
		if j == 0 {
			o = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = k
			*(*int32)(unsafe.Add(a, uint32(l4))) = l
			o = n
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = o
	m.G0 = b + 16
	m.StepsLeft = c
	return
}
func Fn11437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, r, s, g, t, u, v, w, h, x, f, y, z, i int32
	var A, j, B, C, D, k, E, F, G, l, H, c, I, e, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, d, W, n int32
	m.StepsLeft = a - 1
	o = Fn11438(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto c
	}
	n = 0
d:
	m.StepsLeft = a
	return n
a:
	m.StepsLeft = a
	return 0
c:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if q == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if u == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	if f == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	j = Fn8546(m, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j <= 0 {
		goto h
	}
	if uint32(l2) < uint32(j) {
		goto i
	}
	m.StepsLeft = a - 1
	c = Fn8399(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	e = 0
	m.StepsLeft = a - 1
	J = Fn8406(m, c, f, e)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = e
		goto b
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	O = Fn8407(m, c, L, N)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		d = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	S = Fn8407(m, c, Q, R)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	U = Fn8409(m, c, l1, 0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = base.B2i32(U != 0)
b:
	m.StepsLeft = a - 1
	Fn8400(m, c)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = d
	goto d
e:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637238)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 130, g, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637238)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 131, h, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637238)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 122, i, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637238)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 142, k, k)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8637238)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 202, l, l)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
j:
	d = 0
	goto b
}
func Fn11611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, f, k, g, l, h, n, o, i, p, q, e, j, r, s, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	switch l1 {
	case 0:
		goto c
	default:
		d = -1
	case 8:
		goto d
	case 9:
		goto e
	case 16:
		goto f
	case 17:
		goto g
	case 37:
		goto h
	}
b:
	m.StepsLeft = c
	return d
a:
	m.StepsLeft = c
	return 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	j = 504
	m.StepsLeft = c - 1
	r = Fn8984(m, e+j, b+j, e, e+248)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	d = r
	goto b
f:
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+720))
	if l2 != p {
		d = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		d = i
		goto b
	}
	if l2 != 0 {
		goto j
	}
k:
	goto a
g:
	if l3 == 0 {
		goto l
	}
	h = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+720))
	if l2 != n {
		d = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		d = h
		goto b
	}
	if l2 != 0 {
		goto m
	}
n:
	goto a
e:
	if uint32(l2-16) < 4294967281 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = l2
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+716))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = k
q:
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = 0
	goto a
p:
	g = 0
	goto q
o:
	m.StepsLeft = c
	return 0
l:
	if !(16 < uint32(l2)) {
		*(*int32)(unsafe.Add(a, uint32(b)+720)) = l2
		goto a
	}
	m.StepsLeft = c
	return 0
m:
	base.MemoryCopy(m, b+660, l3, l2)
	goto n
j:
	base.MemoryCopy(m, l3, b+660, l2)
	goto k
i:
	m.StepsLeft = c
	return 0
}
func Fn11902(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var I, c, r, J, s, e, i, j, K, L, N, k, t, O, u, v int32
	var P, w, x, Q, y, f, l, n, R, S, T, o, U, z, A, V int32
	var B, W, C, X, D, g, p, q, Y, Z, aa, h, ab, ac, ad, E int32
	var F, ae, G, H, af, ag, ah, d int32
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 3 < I {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	s = J
i:
	if 0 < s {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Q
m:
	if y <= 0 {
		goto c
	}
	f = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = 0
	if base.B2i32(l == n)|base.B2i32(f < n) != 0 {
		o = n
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if R <= f {
		o = 0
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S+f<<2)))
	o = T
d:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if U != 1 {
		goto o
	}
	d = 4
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
b:
	m.StepsLeft = b
	return
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < W {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	D = X
q:
	if 0 < D {
		goto r
	}
s:
	H = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if af != 0 {
		d = H
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ag != 0 {
		d = H
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah == 2 {
		goto b
	}
	d = 0
	goto a
h:
	s = -1
	goto i
j:
	e = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = 0
	if base.B2i32(i == j)|base.B2i32(e < j) != 0 {
		k = j
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if K <= e {
		k = 0
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L+e<<2)))
	k = N
e:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	switch t - 3 {
	case 0:
		goto u
	case 1:
		d = t
		goto a
	default:
	}
f:
	u = e + 1
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	w = P
w:
	if u < w {
		e = u
		goto t
	}
	goto k
u:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < O {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto f
v:
	w = -1
	goto w
l:
	y = -1
	goto m
o:
	z = f + 1
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	B = V
y:
	if z < B {
		f = z
		goto n
	}
	goto c
x:
	B = -1
	goto y
z:
	d = 3
	goto a
p:
	D = -1
	goto q
r:
	g = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = 0
	if base.B2i32(p == q)|base.B2i32(g < q) != 0 {
		h = q
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if Y <= g {
		h = 0
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+g<<2)))
	h = aa
g:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	switch ab {
	case 0:
		goto B
	default:
	case 3, 4:
		goto z
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
D:
	E = g + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ae
F:
	if E < G {
		g = E
		goto A
	}
	goto s
B:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 0 {
		goto D
	}
	goto C
E:
	G = -1
	goto F
}
func Fn11976(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, t, c, h, u, i, v, j, w, k, l, n, o, x, y, p int32
	var z, q, A, B, e, C, D, E, F, r, G, f, H, I, J, K int32
	var d, L, N, O, P, Q, R, s, S, T, U, V, W int32
	_, _, _, _ = E, J, N, Q
	g = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto c
	}
	j = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 7 {
		goto d
	}
	k = 9
	l = j
	n = 6
	o = 1
e:
	m.StepsLeft = b - 1
	Fn673(m, k, o, 0, n, l)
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
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = y - 8
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	e = Fn4506(m, B, 8591751, 3)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	E = Fn507(m, D, 8767249, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
c:
	i = 1
	m.StepsLeft = b - 1
	Fn672(m, i, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		k = h
		l = g
		n = g
		o = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	q = 0
	m.StepsLeft = b - 1
	Fn4475(m, q, 8570245, q)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	f = Fn7071(m, r+16, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn11760(m, f)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	N = Fn6285(m, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	s = c + 12
	if s != 0 {
		goto l
	}
m:
	T = *(*int32)(unsafe.Add(a, _consts[58]))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn797(m, T, U, 8716104, 2, d+588, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C == 6 {
		goto i
	}
	goto h
j:
	I = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	J = Fn507(m, I, 8569874, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
k:
	P = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	Q = Fn507(m, P, 8569874, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
l:
	S = *(*int32)(unsafe.Add(a, uint32(d)+584))
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	goto m
}
func Fn11996(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, y, c, z, A, B, C, g, D, r, E, j, e, f, k, s int32
	var t, F, l, G, d, H, I, u, J, K, L, n, N, O, v, P int32
	var Q, R, o, h, S, T, U, V, W, X, w, x, Y, p, q, Z int32
	var aa, ab int32
	i = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 8
	m.StepsLeft = a - 1
	A = Fn710(m, z, 8514062, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	C = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	g = Fn4984(m, C+1)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	E = *(*int32)(unsafe.Add(b, uint32(c)+8))
	j = E
	e = g
	f = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	switch k - 10 {
	case 0, 3:
		goto e
	case 1, 2:
		goto f
	default:
	}
	if k == 0 {
		goto g
	}
f:
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(k)
	s = e + 1
	t = f
h:
	j = j + 1
	e = s
	f = t
	goto d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn8196(m, p)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
j:
	if q != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn11989(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	if r == f {
		goto m
	}
	m.StepsLeft = a - 1
	d = Fn11952(m, g, r-f)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)))
	L = *(*int32)(unsafe.Add(b, uint32(K)))
	m.StepsLeft = a - 1
	n = Fn7379(m, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+12))
	R = *(*int32)(unsafe.Add(b, uint32(d)))
	o = 0
	m.StepsLeft = a - 1
	h = Fn8398(m, n, o, o, o)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if h == 0 {
		w = -1
		goto p
	}
	m.StepsLeft = a - 1
	T = Fn7570(m, 12993640, d+4, Q, R, h)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(b, uint32(h)+20))
	m.StepsLeft = a - 1
	Fn8375(m, V)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8400(m, h)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = T
p:
	x = base.B2i32(0 < w)
q:
	m.StepsLeft = a - 1
	Fn7781(m, d)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = n
	q = x
	goto c
g:
	F = 0
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(F)
	goto l
e:
	s = e
	t = f + 1
	goto h
m:
	l = 0
	m.StepsLeft = a - 1
	Fn17415(m, l, 2, 8825378, l)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = l
	q = i
	goto c
n:
	m.StepsLeft = a - 1
	Fn11989(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn17415(m, u, 2, 8825392, u)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 0
	q = i
	goto c
o:
	m.StepsLeft = a - 1
	Fn11989(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn17415(m, v, 2, 8404118, v)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = i
	goto q
i:
	m.StepsLeft = a - 1
	Fn4936(m, g)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto j
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
}
func Fn12002(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn11775(m, j, f, 1)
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
	v = Fn11785(m, l0 - -64, 1, L, L, 2)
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
	N = Fn7883(m, u, v)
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
	Fn8196(m, v)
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
	K = *(*int32)(unsafe.Add(b, _consts[59]))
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
	d = *(*int32)(unsafe.Add(b, _consts[59]))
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
	Fn11989(m)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto o
q:
	m.StepsLeft = a - 1
	Fn7772(m, u)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12005(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn11775(m, f, j, 1)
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
	N = Fn7773(m, u)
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
	Fn17415(m, O, 2, 8726370, O)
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
	K = *(*int32)(unsafe.Add(b, _consts[59]))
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
	d = *(*int32)(unsafe.Add(b, _consts[59]))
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
	Fn17415(m, L, 2, 8719213, L)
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
	af = *(*int32)(unsafe.Add(b, _consts[59]))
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
func Fn12178(m *base.Module, l0 int32) int32 {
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
func Fn12303(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn12355(m, l0, a+44, a+40, a+36)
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
	p = Fn12355(m, l1, a+32, a+28, a+24)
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
	u = Fn12335(m, a+20, a+12, r, s, t)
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
	z = Fn12335(m, a+16, a+8, w, x, y)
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
	Fn4479(m, 8756073, a)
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
	E = Fn12271(m, g, h, k, 1)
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
	Fn12262(m, a+20)
	b = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = c - 1
	Fn12262(m, a+16)
	b = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12831(m *base.Module, l0 int32) int32 {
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
	ar = *(*int32)(unsafe.Add(b, _consts[60]))
	K = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if K == c {
		goto j
	}
	m.StepsLeft = a - 1
	as = Fn12386(m, K, ar)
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
	N = int32(*(*uint8)(unsafe.Add(b, _consts[61])))
	if base.B2i32(k == 0)|base.B2i32(k != N) != 0 {
		p = k
		q = N
		goto c
	}
	l = e + 1
	n = 8420097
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
	au = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	av = Fn12387(m, l0, au)
	b = m.M
	a = m.StepsLeft
	y = av
d:
	if y != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Y = Fn5474(m, l0, 8398070)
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
	aA = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	aB = Fn12387(m, l0, aA)
	b = m.M
	a = m.StepsLeft
	C = aB
f:
	if C != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	ah = Fn5474(m, l0, 8740199)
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
	aG = *(*int32)(unsafe.Add(b, _consts[60]))
	m.StepsLeft = a - 1
	aH = Fn12387(m, l0, aG)
	b = m.M
	a = m.StepsLeft
	G = aH
h:
	if G != 0 {
		goto t
	}
	m.StepsLeft = a - 1
	aq = Fn5474(m, l0, 8676322)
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
	aL = Fn13196(m, J, 8651226)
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
	P = int32(*(*uint8)(unsafe.Add(b, _consts[62])))
	if base.B2i32(r == 0)|base.B2i32(r != P) != 0 {
		v = r
		w = P
		goto i
	}
	s = e + 1
	t = 8772930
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
	z = 8398070
	A = aw
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[63]))))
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
	D = 8740199
	E = aC
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[63]))))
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
	H = 8676322
	I = aI
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	am = int32(*(*uint8)(unsafe.Add(b, uint32(al)+uint32(_consts[63]))))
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
func Fn12872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 8307
	m.StepsLeft = b
	return 1
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	m.StepsLeft = b - 1
	Fn12913(m, l0)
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
	Fn12913(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	h = Fn12912(m, l0)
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
	g = Fn12966(m, u)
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
	Fn12913(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 5
	goto c
}
func Fn12966(m *base.Module, l0 int32) int32 {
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
	c = Fn2350(m, r)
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
	h = Fn2363(m, u, v+1)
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
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[64])))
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
func Fn13054(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn12979(m, c+40, c+16, t, h)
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
	K = Fn12819(m, c+16, d, i, c+8)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn12980(m, K)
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
	Fn4475(m, 0, 8788935, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
b:
	m.StepsLeft = a - 1
	Fn12981(m, c+40, c+16, i)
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
	Fn13446(m, f, l1, h)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn13068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c = Fn5423(m, g)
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
	v = Fn5426(m, g, l+16, S)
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
	Fn13071(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn13072(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn13071(m)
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
	q = Fn5426(m, g, i+16, C)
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
	I = Fn13069(m, l0, c, d, 0, g)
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
	Fn5440(m, e)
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
	Fn12408(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
r:
	m.StepsLeft = b - 1
	Fn5440(m, d)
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
func Fn13224(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn690(m, d, j)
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
	o = Fn690(m, e, n)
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
	S = Fn17891(m, t, u, u)
	b = m.M
	a = m.StepsLeft
	if S != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	y = Fn5420(m, R, 0, t, q)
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
	Fn13446(m, y, l1, r)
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
	Fn673(m, B, D, 0, E, C)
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
	Fn672(m, i, 2)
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
	Fn4475(m, 0, 8788935, c)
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
	x = 11203224
q:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(x)+9)))
	m.StepsLeft = a - 1
	Fn12408(m, 5, T)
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
	Fn12408(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13229(m *base.Module, l0 int32, l1 int32) {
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
	aa = Fn710(m, Z, 8514062, c+16)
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
	Fn4475(m, 0, 8788935, c)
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
	X = Fn5427(m, F, as, at)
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
	Fn13446(m, X, l1, D)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = b - 1
	Fn12407(m, 9, 8464058, 1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
s:
	m.StepsLeft = b - 1
	Fn12407(m, 5, 8561796, 1)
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
	Fn12408(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13316(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn710(m, p, 8762132, e+-32)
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
	f = Fn5550(m, k)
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
	Fn5543(m, f, 8624319, 8612481, 8370)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5543(m, f, 8561069, 8612481, 8371)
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
	Fn6191(m, h, k)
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
	Fn4475(m, 0, 8468687, e+-48)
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
	Fn4475(m, 0, 8788935, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	m.StepsLeft = b - 1
	Fn12408(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = b - 1
	C = Fn6164(m, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5551(m, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn13305(m, g)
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
func Fn13429(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn710(m, v, 8937091, c)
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
	d = Fn13514(m)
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
	A = Fn5028(m, 8853302)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+60)) = A
	k = 0
	m.StepsLeft = a - 1
	C = Fn5403(m, d, 8596107, k, k)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn12398(m)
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
	g = Fn12375(m, l)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn5422(m, d, g, 8596107, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn5438(m, d, h)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5422(m, d, g, 8752569, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn5438(m, h, i)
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
	q = Fn5422(m, d, g, 8405424, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn5438(m, h, q)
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
	Fn12408(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5408(m, d)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12401(m, f)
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
	Fn12408(m, 11, 1)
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
	o = Fn5422(m, d, g, 8672588, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn5438(m, i, o)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = base.B2i32(o == 0)
	goto h
j:
	X = *(*int32)(unsafe.Add(b, _consts[65]))
	m.StepsLeft = a - 1
	s = Fn13486(m, l1, X, d, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(s)+4))
	*(*int32)(unsafe.Add(b, uint32(t)+16)) = 11201244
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
func Fn13499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aC, d, k, e, aD, L, N, l, O, aE, n, P, c, aF, aG, f int32
	var aH, aI, o, p, Q, R, S, q, T, U, V, r, s, W, aJ, X int32
	var g, aK, t, u, Y, Z, aa, v, ab, ac, aL, w, ad, x, y, ae int32
	var aM, af, h, ag, ah, ai, z, A, aj, ak, al, B, am, an, C, D int32
	var ao, ap, aq, E, ar, as, aN, F, G, at, au, av, H, aw, ax, I int32
	var ay, J, K, az, aO, aA, i, aB, aP, aQ, aR, j int32
	aC = *(*int32)(unsafe.Add(b, _consts[18]))
	d = l1 + 16
	if d == 0 {
		goto k
	}
	k = 1
	m.StepsLeft = a - 1
	e = Fn6073(m, d, -1, k)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(e == 0)|base.B2i32(d == e) != 0 {
		n = k
		goto g
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if aD == 58 {
		goto l
	}
	O = e
m:
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	n = base.B2i32(aE&255 != 0)
g:
	P = n
n:
	if P != 0 {
		goto o
	}
	if l0 != 0 {
		goto p
	}
	c = aC
q:
	m.StepsLeft = a - 1
	aF = Fn5389(m, d, l3)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = aF
	f = *(*int32)(unsafe.Add(b, uint32(l3)))
	if f != 0 {
		goto r
	}
s:
	aI = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if aI == 36 {
		goto t
	}
u:
	V = 8595984
	if f == V {
		goto v
	}
	if f == 0 {
		goto w
	}
	r = f
	s = V
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if W != aJ {
		goto y
	}
	X = 1
	if W != 0 {
		r = r + X
		s = s + X
		goto x
	}
	g = 1
b:
	if g != 0 {
		goto c
	}
z:
	aK = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if aK != 5 {
		goto i
	}
	t = d
	u = 8480841
	Y = 5
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if Z == aa {
		goto B
	}
	ac = Z - aa
C:
	if ac != 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ah = aL
D:
	ai = 14
	if ah != 29 {
		j = ai
		goto d
	}
	z = c + 16
	A = 8891307
	aj = 29
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if ak == al {
		goto F
	}
	an = ak - al
G:
	if an == 0 {
		goto j
	}
	j = ai
d:
	m.StepsLeft = a
	return j
k:
	P = -1
	goto n
l:
	L = 1
	N = e + L
	m.StepsLeft = a - 1
	l = Fn6073(m, N, -1, L)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(l == 0)|base.B2i32(N == l) != 0 {
		n = k
		goto g
	}
	O = l
	goto m
o:
	m.StepsLeft = a
	return 5
p:
	c = l0
	goto q
h:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return 14
r:
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if aH == 0 {
		goto c
	}
	goto s
t:
	o = c + 16
	p = 8702540
	Q = 36
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	S = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if R == S {
		goto I
	}
	U = R - S
J:
	if U == 0 {
		goto z
	}
	goto u
I:
	q = 1
	T = Q - q
	if T != 0 {
		o = o + q
		p = p + q
		Q = T
		goto H
	}
	U = 0
	goto J
v:
	g = 1
	goto b
w:
	g = 0
	goto b
y:
	g = 0
	goto b
a:
	aB = 0
	aP = *(*int32)(unsafe.Add(b, uint32(l2)))
	if aP != 0 {
		j = aB
		goto d
	}
	m.StepsLeft = a - 1
	aQ = Fn5028(m, d)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = aQ
	j = aB
	goto d
j:
	C = c + 16
	D = 8891307
	ao = 29
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if ap == aq {
		goto L
	}
	as = ap - aq
M:
	if as != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if aN == 5 {
		goto N
	}
O:
	I = *(*int32)(unsafe.Add(b, uint32(l3)))
	ay = 8480841
	if I == ay {
		goto P
	}
	if I == 0 {
		goto Q
	}
	J = I
	K = ay
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if az != aO {
		goto S
	}
	aA = 1
	if az != 0 {
		J = J + aA
		K = K + aA
		goto R
	}
	i = 1
e:
	if i == 0 {
		goto c
	}
	goto a
T:
	if ag != 29 {
		goto a
	}
	goto j
i:
	w = *(*int32)(unsafe.Add(b, uint32(l3)))
	ad = 8480841
	if w == ad {
		goto U
	}
	if w == 0 {
		goto V
	}
	x = w
	y = ad
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if ae != aM {
		goto X
	}
	af = 1
	if ae != 0 {
		x = x + af
		y = y + af
		goto W
	}
	h = 1
f:
	ag = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if h == 0 {
		goto T
	}
	ah = ag
	goto D
B:
	v = 1
	ab = Y - v
	if ab != 0 {
		t = t + v
		u = u + v
		Y = ab
		goto A
	}
	ac = 0
	goto C
U:
	h = 1
	goto f
V:
	h = 0
	goto f
X:
	h = 0
	goto f
F:
	B = 1
	am = aj - B
	if am != 0 {
		z = z + B
		A = A + B
		aj = am
		goto E
	}
	an = 0
	goto G
L:
	E = 1
	ar = ao - E
	if ar != 0 {
		C = C + E
		D = D + E
		ao = ar
		goto K
	}
	as = 0
	goto M
N:
	F = d
	G = 8480841
	at = 5
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	av = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if au == av {
		goto Z
	}
	ax = au - av
aa:
	if ax == 0 {
		goto a
	}
	goto O
Z:
	H = 1
	aw = at - H
	if aw != 0 {
		F = F + H
		G = G + H
		at = aw
		goto Y
	}
	ax = 0
	goto aa
P:
	i = 1
	goto e
Q:
	i = 0
	goto e
S:
	i = 0
	goto e
}
func Fn13591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn13607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn13663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn13645(m, l0, 8643577)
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
	Fn13647(m, l0, 8611887)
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
	Fn13645(m, l0, 8611887)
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
	Fn13750(m, l0, l1, 4096, 0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	m.StepsLeft = b - 1
	Fn13639(m, l0, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = 0
	m.StepsLeft = b - 1
	u = Fn13640(m, l0, 768)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = u
	m.StepsLeft = b - 1
	j = Fn13640(m, l0, 768)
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
func Fn13688(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Fn13667(m, l0, l1, c)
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
	Fn13645(m, l0, 8704899)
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
	Fn13645(m, l0, 8618588)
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
	k = Fn17670(m, l2)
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
	Fn13657(m, l0, c+88, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 1950701684
	i = 0
	m.StepsLeft = b - 1
	F = Fn2093(m, i, i, i)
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
	I = Fn2093(m, H, c+92, 4)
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
	Fn13657(m, l0, c+88, 4)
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
	Fn13657(m, l0, c, e)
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
	N = Fn2093(m, L, c, e)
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
	Fn13657(m, l0, l2, d)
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
	R = Fn2093(m, Q, l2, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = R
d:
	goto o
r:
	v = base.B2i32(t&u != u)
	goto s
}
func Fn13700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn13693(m, l0, c, 4)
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
	Fn13651(m, l0, 8523457)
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
	Fn13693(m, l0, c, d)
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
	z = Fn2093(m, y, c, d)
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
	Fn13693(m, l0, c, 4)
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
	Fn13652(m, l0, 8523457)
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
func Fn13725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
		*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8736304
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
	u = Fn2098(m, j, t)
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
	Fn13693(m, l0, l1, c)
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
	F = Fn2093(m, E, l1, c)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8903529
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
	y = 8696835
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = y
	goto u
x:
	S = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[66])))
	y = S
	goto y
}
func Fn13729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	w = Fn13700(m, l0, d, d)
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
	Fn13693(m, l0, f, 9)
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
	v = Fn2093(m, u, f, 9)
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
func Fn13850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = Fn13629(m, l1+12, l0)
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
	B = Fn13630(m, l1+4112, l0)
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
	D = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[67])))
	if D != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[68])))
	if 0 <= l {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[68]))) = -1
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
	F = Fn13629(m, g+1040, l0)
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
	H = Fn13629(m, g+2064, l0)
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
	J = Fn13629(m, g+3088, l0)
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
	r = Fn13629(m, e+12, l0)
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
	t = *(*int32)(unsafe.Add(b, uint32(l1)+uint32(_consts[67])))
	if j != t {
		c = d
		goto a
	}
	if j == 0 {
		goto m
	}
n:
	m.StepsLeft = a - 1
	x = Fn13632(m, l1+4112, l0)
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
	u = Fn13630(m, k, l0)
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
	L = Fn13629(m, g+7224, l0)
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
func Fn13878(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var j, t, d, k, u, g, l, n, v, w, o, e, h, x, p, y int32
	var z, A, B, C, f, D, E, q, c, F, r, i, G, s, H, I int32
	var J, K, L, N, O int32
	j = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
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
			n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[69])))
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
					z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[69])))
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
func Fn14020(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Fn673(m, t, p, s, r, q)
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
	Fn680(m, 2, 8809931, 0)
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
	Fn672(m, I, I)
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
	aB = Fn697(m, C, g+12, T)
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
	ay = *(*int32)(unsafe.Add(a, _consts[70]))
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
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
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
	Fn13878(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn13879(m, c)
	a = m.M
	b = m.StepsLeft
	goto e
n:
	V = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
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
func Fn14030(m *base.Module, l0 int32, l1 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[70]))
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
	Fn673(m, k, j, n, o, l)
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
	ae = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[74]))) = af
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
	Fn672(m, y, 2)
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
	Y = Fn697(m, t, c+12, J)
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
	W = *(*int32)(unsafe.Add(a, _consts[70]))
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
func Fn14193(m *base.Module, l0 int32, l1 int32) {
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
	Fn14187(m, l1, 11298560, s-r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14187(m, l1, c+6, 10)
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
func Fn14399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = int32(*(*uint16)(unsafe.Add(a, uint32((g*157+f+t)<<1)+uint32(_consts[75]))))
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
func Fn14519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = 11301928
		goto d
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(5 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&44 == 0) != 0 {
		goto e
	}
	k = 11301928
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
	c = Fn4964(m)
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
	q = 9415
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
	if base.B2i32(e == 11301976)|base.B2i32(e == 11301928) != 0 {
		i = 11986288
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
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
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
func Fn14578(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn4510(m)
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
	Fn4653(m, d)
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
	i = Fn4994(m, h+16, C)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	R = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R
	N = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 3
	m.StepsLeft = b - 1
	q = Fn14531(m, c+8, p, i)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = q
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
	Fn4936(m, i)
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
func Fn14616(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn14581(m, e, 3)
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
	A = Fn14617(m, z, g+16, R, y)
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
	Fn680(m, 2, 8465699, 0)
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
func Fn14625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	U = Fn14597(m, l0, e, n-(h+e), l5)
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
func Fn14658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	*(*int32)(unsafe.Add(b, _consts[81])) = 2
	*(*int32)(unsafe.Add(b, _consts[82])) = 12078976
	*(*int32)(unsafe.Add(b, _consts[83])) = s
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
	av = *(*int32)(unsafe.Add(b, uint32(t)+uint32(_consts[84])))
	if av != s {
		t = ae
		goto m
	}
	aw = *(*int64)(unsafe.Add(b, uint32(t)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(b, _consts[82])) = aw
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
	Y = *(*int32)(unsafe.Add(b, uint32(u)+uint32(_consts[86])))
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
	ap = Fn17569(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aq = Fn17569(m, G)
	b = m.M
	a = m.StepsLeft
	if ap == aq {
		goto e
	}
	p = i
	q = j
a:
	m.StepsLeft = a - 1
	ar = Fn17569(m, q)
	b = m.M
	a = m.StepsLeft
	as = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	at = Fn17569(m, as)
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
	S = *(*int32)(unsafe.Add(b, uint32(v)+uint32(_consts[86])))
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
	ak = Fn17569(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	al = Fn17569(m, D)
	b = m.M
	a = m.StepsLeft
	if ak == al {
		goto f
	}
	n = g
	o = h
c:
	m.StepsLeft = a - 1
	am = Fn17569(m, o)
	b = m.M
	a = m.StepsLeft
	an = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	ao = Fn17569(m, an)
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
	L = *(*int32)(unsafe.Add(b, uint32(d<<2)+uint32(_consts[87])))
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
	af = Fn17569(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ag = Fn17569(m, A)
	b = m.M
	a = m.StepsLeft
	if af == ag {
		goto h
	}
	k = e
	l = f
d:
	m.StepsLeft = a - 1
	ah = Fn17569(m, l)
	b = m.M
	a = m.StepsLeft
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	aj = Fn17569(m, ai)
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
	*(*int32)(unsafe.Add(b, _consts[83])) = 0
	m.StepsLeft = a
	return -1
}
func Fn14863(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn694(m, s, g)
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
	Fn673(m, j, k, 0, l, i)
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
	Fn672(m, o, 2)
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
	B = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	C = Fn4722(m, A, B)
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
	P = Fn4577(m, O)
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
	J = Fn4510(m)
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
	w = 9559
n:
	m.StepsLeft = b - 1
	L = Fn14862(m, c, w, l1)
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
	w = 9558
	goto n
}
func Fn14890(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	f = Fn3163(m, h, 8, s)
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
	d = Fn4984(m, c&-8+24)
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
	A = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn14892(m, l0)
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
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	J = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	K = Fn528(m, J, 0, 8933679, e)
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
func Fn14945(m *base.Module, l0 int32, l1 int32) {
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
	H = Fn14908(m, c-4168)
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
	Fn3004(m, J, 18, l1)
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
	Fn3004(m, P, 13, l1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn14972(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn710(m, q, 8784210, b)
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
	l = Fn14973(m, B, k, 3)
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
	D = Fn14974(m, k, base.I32_extend8_s(h), base.I32_extend8_s(j), l, l1)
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
	Fn4475(m, f, 8716521, f)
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
	Fn680(m, 1, 8529138, 0)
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
	Fn680(m, 2, 8529138, 0)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn15080(m *base.Module, l0 int32, l1 int32) {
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
	w = Fn710(m, v, 8389263, c)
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
	D = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	Fn683(m, D, 1, 8681021, 0)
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
	Fn15065(m, z, A)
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
	Fn4652(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	Fn683(m, N, 1, 8448430, 0)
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
	Fn4652(m, c+16)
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
func Fn15094(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn710(m, y, 8389156, c)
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
	B = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	Fn683(m, B, 1, 8681021, 0)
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
	d = Fn4959(m)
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
	Fn15065(m, n, D)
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
func Fn15212(m *base.Module, l0 int32, l1 int32) {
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
	X = Fn708(m, y, d+32, d+12, d+8)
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
	Fn673(m, D, F, E, C, B)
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
	k = 8597813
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
	Fn709(m, d+12)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	N = 0
	m.StepsLeft = b - 1
	Fn17415(m, N, 8192, 8913193, N)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[15]))
	if ae != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[91]))
	if O != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto d
h:
	x = 1
	m.StepsLeft = b - 1
	Fn672(m, x, x)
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
	o = *(*int32)(unsafe.Add(a, _consts[91]))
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
	ar = Fn770(m, e, c)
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
	Fn4571(m, O)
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
	Fn709(m, c)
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
	aE = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	Fn4563(m, aE, g)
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
	az = Fn17657(m, s+R, t+R, Q)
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
func Fn15250(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, C, c, D, q, E, h, F, G, r, H, I, d, s, t, J int32
	var K, L, e, u, N, O, P, f, Q, R, S, v, T, U, V, i int32
	var w, j, k, l, g, x, n, o, W, X, y, z, A, B, Y int32
	p = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 2 {
		goto f
	}
	h = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 4 {
		goto g
	}
	r = 1
	m.StepsLeft = b - 1
	H = Fn697(m, h, c+12, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		y = h
		z = 9
		A = r
		goto c
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = d - 24
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto i
	}
	e = d - 88
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if N == 0 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	f = d - 80
	Q = int32(*(*uint16)(unsafe.Add(a, _consts[92])))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P != 1 {
		goto k
	}
	v = 0
l:
	T = *(*int32)(unsafe.Add(a, uint32(u)+24))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, e, S, v)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto m
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if base.B2i32(i == 0)|base.B2i32(i != w) != 0 {
		n = i
		o = w
		goto d
	}
	j = f + 1
	k = 8889517
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if g == 0 {
		n = g
		o = l
		goto d
	}
	x = 1
	if g == l {
		j = j + x
		k = k + x
		goto n
	}
	n = g
	o = l
d:
	if n-o != 0 {
		goto o
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	B = 0
	m.StepsLeft = b - 1
	Fn673(m, z, A, B, B, y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
f:
	q = 2
	m.StepsLeft = b - 1
	Fn672(m, q, q)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		y = p
		z = 1
		A = p
		goto c
	}
a:
	m.StepsLeft = b
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	m.StepsLeft = b - 1
	Fn4475(m, 0, 8716299, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	Fn15285(m, t, e, 8885351, 8490778)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	v = l0 - -64
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
o:
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	Fn15286(m, W, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = l3
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p != 47 {
		goto c
	}
d:
	m.StepsLeft = c - 1
	Fn15366(m, b+4172, l1)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+k))) = uint8(A)
	if 2 <= k {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 48965
	*(*int32)(unsafe.Add(a, uint32(b))) = 8674361
	l = 14
	m.StepsLeft = c - 1
	Fn15322(m, l, 8774127, b)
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
	q = *(*int32)(unsafe.Add(a, _consts[98]))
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
	Fn15366(m, b+4172, b - -64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 48959
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8674361
	f = 14
	m.StepsLeft = c - 1
	Fn15322(m, f, 8774127, b+48)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[22]))
	g = *(*int32)(unsafe.Add(a, _consts[30]))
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
	u = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[31]))))
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.StepsLeft = c - 1
	w = Fn17571(m, u+12189400, v)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b+32))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8704323
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48959
	m.StepsLeft = c - 1
	Fn15322(m, 14, 8513139, b+16)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = f
	goto b
h:
	h = 30233424
	*(*int32)(unsafe.Add(a, _consts[30])) = h
	i = h
	goto i
j:
	j = d
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	if D != 0 {
		goto m
	}
	n = 0
n:
	e = n
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
	if B == 0 {
		goto l
	}
	goto f
m:
	n = 512
	goto n
}
func Fn15609(m *base.Module, l0 int32, l1 int64) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[100]))
	if q != 0 {
		goto o
	}
p:
	y = *(*int32)(unsafe.Add(a, _consts[101]))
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
	r = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		u = 13453036
		v = *(*int32)(unsafe.Add(a, _consts[103]))
		*(*int32)(unsafe.Add(a, _consts[103])) = v - s
		w = 13453072
		x = *(*int32)(unsafe.Add(a, _consts[104]))
		*(*int32)(unsafe.Add(a, _consts[104])) = x - 1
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
	A = *(*int32)(unsafe.Add(a, _consts[100]))
	if A != 0 {
		goto r
	}
s:
	I = *(*int32)(unsafe.Add(a, _consts[101]))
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
	B = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 13453036
	F = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = F - C
	G = 13453072
	H = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = H - 1
	goto s
}
func Fn15614(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn15665(m *base.Module, l0 int32, l1 int64) {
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
	k = Fn15498(m, b, 1016)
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
func Fn15695(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, e, n, o, i, p, q, r, s, g, t, f, u, v, w int32
	var x, y, z, A, h, B, d, C, j, k, D int32
	_, _, _ = o, r, z
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, _consts[105]))
	if l < c {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[106]))
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[106])) = n
	o = 13453404
	i = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = i - 1
	p = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[109])) = base.B2i32(i <= p)
	q = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(q) < uint32(c) {
		goto d
	}
e:
	r = 13453040
	s = *(*int32)(unsafe.Add(a, _consts[111]))
	g = s + 1
	*(*int32)(unsafe.Add(a, _consts[111])) = g
	t = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(g) <= uint32(t) {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = g
	d = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = C + 4
	m.StepsLeft = b
	return 0
f:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	base.MemoryFill(m, k, j, int32(200))
	m.StepsLeft = b
	return 7
b:
	m.StepsLeft = b - 1
	f = Fn15333(m, base.I64_extend_i32_s(c))
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if f == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(y) < uint32(c) {
		goto g
	}
h:
	z = 13453044
	A = *(*int32)(unsafe.Add(a, _consts[113]))
	h = A + w
	*(*int32)(unsafe.Add(a, _consts[113])) = h
	B = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(h) <= uint32(B) {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = h
	d = f
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[110])) = c
	goto e
c:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, _consts[110])) = c
	goto h
}
func Fn15710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	i = Fn15746(m, l0, f, l2)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8862238
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 81462
	*(*int32)(unsafe.Add(a, uint32(c))) = 8555764
	m.StepsLeft = b - 1
	Fn15322(m, 11, 8774127, c)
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
func Fn15839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, v, f, b, w, e, d, k, l, x, g, y, n, h, i, j int32
	var o, p, z, q, r, s, A, B, C int32
	var t int64
	u = l1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m.StepsLeft = c - 1
	b = Fn15347(m, v, base.I64_extend_i32_u(f+53))
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8388608
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(e)
	d = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f != 0 {
		goto c
	}
d:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d))) = uint8(l)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k - x
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[115]))))
	if y < l {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+242)))
	if uint32(B) < 2 {
		goto b
	}
	m.StepsLeft = c - 1
	Fn15857(m, l0, b, l2)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.StepsLeft = c
	return b
a:
	m.StepsLeft = c
	return 0
c:
	base.MemoryCopy(m, d, k, f)
	goto d
e:
	if g == 34 {
		goto g
	}
	n = 75497472
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if g == 91 {
		goto i
	}
	h = g
j:
	i = d
	j = 1
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+j))))
	if h == o {
		goto l
	}
	q = j
	r = o
m:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(r)
	s = 1
	i = i + s
	j = q + s
	goto k
g:
	n = 75497600
	goto h
i:
	h = 93
	goto j
n:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(A)
	goto f
l:
	p = j + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d+p))))
	if z != h {
		goto n
	}
	q = p
	r = h
	goto m
}
func Fn16157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, g, c, q, r, s, h, t, u, v, w, x, y, d, z, A int32
	var e, i, j, B, C, D, k, E, l, F, G, H, f, I, J, n int32
	var o int64
	_ = w
	p = m.G0
	g = 32
	c = p - g
	m.G0 = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if q&g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn15999(m, l2)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	h = Fn15519(m, s, l3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if h != 0 {
		goto c
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10121
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	if l2 != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < d {
		goto g
	}
h:
	m.StepsLeft = b - 1
	E = Fn15999(m, l1)
	a = m.M
	b = m.StepsLeft
	if E <= 65 {
		goto i
	}
j:
	l = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	f = Fn15648(m, G, H, base.I64_extend_i32_u(l<<3))
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	if f == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = f + J<<3
	*(*int32)(unsafe.Add(a, uint32(n-4))) = l2
	*(*int32)(unsafe.Add(a, uint32(n-8))) = l1
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if u != 10061 {
		goto a
	}
	goto d
e:
	m.StepsLeft = b - 1
	w = Fn15485(m, c+4, l2)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if y != 0 {
		goto a
	}
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = A
	i = d
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if z == B {
		goto m
	}
n:
	k = i - 1
	if k != 0 {
		e = e + 8
		i = k
		goto l
	}
	goto h
m:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(j)+32)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if C == D {
		goto a
	}
	goto n
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto a
}
func Fn16369(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[116]))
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
	c = Fn15333(m, k)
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
	o = *(*int32)(unsafe.Add(a, _consts[117]))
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
	A = *(*int32)(unsafe.Add(a, _consts[100]))
	if A != 0 {
		goto l
	}
m:
	I = *(*int32)(unsafe.Add(a, _consts[101]))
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
	B = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 13453036
	F = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = F - C
	G = 13453072
	H = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = H - 1
	goto m
}
func Fn16560(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn710(m, p, 8389265, c+32)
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
	x = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if h&128|base.B2i32(x != 1) == 0 {
		goto e
	}
	if h&256 == 0 {
		k = e
		goto c
	}
	m.StepsLeft = b - 1
	B = Fn16450(m, d)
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
	E = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	F = Fn528(m, E, 0, 8643988, c+16)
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
	u = *(*int32)(unsafe.Add(a, _consts[118]))
	g = 0
	m.StepsLeft = b - 1
	v = Fn528(m, u, g, 8453954, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	y = *(*int32)(unsafe.Add(a, _consts[118]))
	i = 0
	m.StepsLeft = b - 1
	z = Fn528(m, y, i, 8397816, i)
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
	I = Fn16561(m, k+208, H)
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
	O = Fn16617(m, N, c+44)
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
	Q = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	R = Fn528(m, Q, 0, 8514042, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4936(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16561(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, r, s, t, u, e, v, w, x, f, i, y, j, z int32
	var A, B, k, C, D, g, l, E, n, F, h, G, o, H, I, d int32
	_ = C
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b - 1
	q = Fn1922(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	m.StepsLeft = b - 1
	Fn1914(m, c, l1, c+12)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn1923(m, t)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = -1
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	if v != 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn16609(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[15]))
	if x != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if o&65280 != 0 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	d = 0
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b
	return 0
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i&64 != 0 {
		d = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	if j != 0 {
		d = e
		goto a
	}
	if i&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4936(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = e
	goto a
g:
	m.StepsLeft = b - 1
	Fn17682(m, f)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
d:
	B = *(*int32)(unsafe.Add(a, _consts[120]))
	k = 0
	m.StepsLeft = b - 1
	C = Fn528(m, B, k, 8916271, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if l&64 != 0 {
		d = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	n = E - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if n != 0 {
		d = e
		goto a
	}
	if l&128 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4936(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	d = e
	goto a
h:
	m.StepsLeft = b - 1
	Fn17682(m, g)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
e:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	goto f
}
func Fn16687(m *base.Module, l0 int32, l1 int32) {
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
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	B = Fn710(m, z, 8593979, d)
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
	*(*int32)(unsafe.Add(a, _consts[14])) = Q
	v = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn492(m, l1, v, R, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = A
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
	D = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	E = Fn507(m, D, 8519388, 0)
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
	K = Fn206(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
	goto h
}
func Fn16710(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = 13454260
c:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = c - 1
	z = Fn719(m, l1, y)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	n = Fn4958(m)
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
	q = 13454264
k:
	i = base.B2i32(d != 1022)
	j = 1
	k = p
	l = q
	goto c
j:
	q = 13454268
	goto k
f:
	i = u
	j = v
	k = p
	l = 13454264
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
func Fn16805(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn710(m, x, 8795212, c+16)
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
	D = *(*int32)(unsafe.Add(a, _consts[122]))
	if d != D {
		e = 0
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[123]))
	k = *(*int32)(unsafe.Add(a, uint32(E)+100))
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if g != F {
		e = 0
		goto d
	}
	l = 16
	m.StepsLeft = b - 1
	G = Fn4701(m, j+l, g, k+l, g)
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
	q = Fn183(m, H)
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
	K = Fn719(m, t, d)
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
	u = Fn183(m, N)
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
	Fn16692(m, d, u, 0, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4652(m, t)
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
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	if h != 0 {
		goto i
	}
j:
	i = 0
	m.StepsLeft = b - 1
	Fn4475(m, i, 8454132, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	B = *(*int32)(unsafe.Add(a, _consts[121]))
	if A == B {
		goto b
	}
	goto j
g:
	m.StepsLeft = b - 1
	Fn16692(m, d, q, 0, l1)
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
	v = Fn4507(m, d+44, R)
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
	W = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	X = Fn528(m, W, 0, 8422280, c)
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
	Fn16692(m, d, v, 0, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16938(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn710(m, C, 8795212, c+32)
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
	K = *(*int32)(unsafe.Add(a, _consts[45]))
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
	T = Fn17657(m, h+16, e+16, x)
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
	Fn16939(m, d, af, A, l1)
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
	p = *(*int32)(unsafe.Add(a, _consts[15]))
	if p != 0 {
		goto q
	}
r:
	q = 0
	m.StepsLeft = b - 1
	Fn4475(m, q, 8454132, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
q:
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, _consts[121]))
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
	O = Fn4490(m, e)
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
	W = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	X = Fn528(m, W, 0, 8422123, c)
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
	ac = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	ad = Fn528(m, ac, 0, 8652269, c+16)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn17014(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn4960(m)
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
	Fn17015(m, g)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = c + 8
	m.StepsLeft = b - 1
	i = Fn1899(m, h, c+28, l0+l1, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1893(m, q)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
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
	e = Fn4960(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = 778
	z = 13454592
	*(*int32)(unsafe.Add(a, _consts[125])) = e
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = F
	m.StepsLeft = b - 1
	Fn4543(m, 13434296, d, z)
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
	Fn4936(m, d)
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
	Fn4652(m, h)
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
	Fn4652(m, 13454592)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	w = Fn4510(m)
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
func Fn17044(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn710(m, l, 8938315, d)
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
	q = Fn17039(m, 8612791, 0)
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
	g = *(*int32)(unsafe.Add(a, _consts[126]))
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	f = Fn4984(m, e&-8+24)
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
	c = Fn4961(m)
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
	D = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	w = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	y = Fn319(m, c, x)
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
	Fn4936(m, c)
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
func Fn17156(m *base.Module, l0 int32) int32 {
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
	c = Fn17104(m, x, y)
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
	P = Fn5454(m, O, f, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = P
d:
	m.StepsLeft = b - 1
	Fn6189(m, c, k, 0)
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
	q = Fn5450(m, A, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6191(m, c, q)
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
func Fn17260(m *base.Module, l0 int32, l1 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	m.StepsLeft = b - 1
	p = Fn710(m, n, 8602696, c)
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
	Fn680(m, 2, 8442180, 0)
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
	e = Fn17670(m, j)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn4984(m, e&-8+24)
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
func Fn17373(m *base.Module, l0 int32, l1 int32) {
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
	u = *(*int32)(unsafe.Add(a, _consts[131]))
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
	v = Fn711(m, s, i, 8471890, d+-48)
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
	B = Fn17891(m, A, k, k)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g = -1
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	h = Fn17345(m, e, F)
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
	q = Fn17326(m, e)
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
	Fn4475(m, j, 8453912, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8450532
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	if C == 8 {
		goto l
	}
	l = 2
m:
	m.StepsLeft = b - 1
	Fn680(m, l, 8581858, c)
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
	o = Fn17336(m, e, n)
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
func Fn17389(m *base.Module, l0 int32, l1 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[131]))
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
	u = Fn711(m, r, h, 8471890, d+-48)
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
	A = Fn17891(m, z, j, j)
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
	n = Fn17349(m, f, E)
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
	o = Fn17336(m, f, l)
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
	p = Fn17331(m, f)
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
	Fn4475(m, i, 8453912, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8669760
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	if B == 8 {
		goto j
	}
	k = 2
k:
	m.StepsLeft = b - 1
	Fn680(m, k, 8581858, c)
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
func Fn17392(m *base.Module, l0 int32, l1 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[131]))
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
	u = Fn711(m, r, h, 8471890, d+-48)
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
	A = Fn17891(m, z, j, j)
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
	n = Fn17350(m, f, E)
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
	o = Fn17336(m, f, l)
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
	p = Fn17332(m, f)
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
	Fn4475(m, i, 8453912, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 8669760
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	if B == 8 {
		goto j
	}
	k = 2
k:
	m.StepsLeft = b - 1
	Fn680(m, k, 8581858, c)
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
func Fn17448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, _consts[132]))
	if uint32(k) < uint32(h) {
		n = h
		o = k
		goto b
	}
	g = h
g:
	m.StepsLeft = b - 1
	v = Fn5002(m, g)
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
	x = *(*int32)(unsafe.Add(a, _consts[51]))
	y = *(*int32)(unsafe.Add(a, uint32(x+140)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4469(m, 2, 8900623, c+16)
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
	B = *(*int32)(unsafe.Add(a, _consts[133]))
	m.StepsLeft = b - 1
	C = Fn4506(m, B, 8445177, 16)
	a = m.M
	b = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	p = *(*int32)(unsafe.Add(a, uint32(D)+20))
	d = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	e = Fn4934(m, d&-8+24)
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
	G = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[134])) = G
	i = q
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn4469(m, 2, 8900699, c)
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
	j = *(*int32)(unsafe.Add(a, _consts[132]))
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
	*(*int32)(unsafe.Add(a, _consts[134])) = g
	i = 0
	goto d
h:
	base.MemoryCopy(m, r, p+16, d)
	goto i
}
func Fn17601(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
		Fn17695(m, a+32, l1, l2, 0, 9222809086901354496)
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
			Fn17695(m, a+16, l, k, 0, 9222809086901354496)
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
			Fn17695(m, a - -64, l1, l2, 0, 32088147345014784)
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
				Fn17695(m, a+48, o, n, 0, 32088147345014784)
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
	Fn17695(m, a, e, f, 0, base.I64_extend_i32_u(d+16383)<<48)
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
func Fn17606(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(b, _consts[30]))
	if f != 0 {
		goto f
	}
	g = 30233424
	*(*int32)(unsafe.Add(b, _consts[30])) = g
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
	*(*int32)(unsafe.Add(b, _consts[22])) = 25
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
func Fn17608(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, d, X, e, Y, Z, aa, t, u, v, ab, g, k, ac, w, x int32
	var y, z, l, A, n, h, i, j, B, ad, C, D, E, F, c, G int32
	var H, I, ae, J, o, p, K, L, af, N, ag, ah, O, P, Q, ai int32
	var R, S, aj, f, T, U, ak, al, q, V, r, s int32
	_, _ = ag, ai
	W = m.G0
	d = W - 32
	m.G0 = d
	X = 8765306
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if Y == e&255 {
		goto e
	}
	Z = 8765307
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if aa == e&255 {
		h = Z
		i = 3
		goto a
	}
	t = 2
	u = 8765308
	v = e & 255
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[137])))
	if base.B2i32(v == ab)|1 == 0 {
		goto f
	}
	A = u
	n = t
g:
	if n == 0 {
		goto h
	}
	h = A
	i = n
a:
	j = h
	B = i
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if e&255 == ad {
		goto j
	}
	C = 1
	D = B - C
	if D != 0 {
		j = j + C
		B = D
		goto i
	}
h:
	E = 0
k:
	if E == 0 {
		goto l
	}
	F = 0
	m.StepsLeft = b - 1
	c = Fn17681(m, 1144)
	a = m.M
	b = m.StepsLeft
	if c == F {
		s = F
		goto c
	}
	G = 0
	base.MemoryFill(m, c, G, int32(112))
	H = 43
	m.StepsLeft = b - 1
	I = Fn17662(m, l1, H)
	a = m.M
	b = m.StepsLeft
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ae == H {
		goto m
	}
	J = G
n:
	if J == 0 {
		goto o
	}
	p = 0
p:
	K = 101
	m.StepsLeft = b - 1
	L = Fn17662(m, l1, K)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if af == K {
		goto q
	}
	N = 0
r:
	if N != 0 {
		goto s
	}
	O = e
t:
	if O&255 == 97 {
		goto u
	}
	S = p
v:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 120
	if S&8 != 0 {
		goto d
	}
	aj = m.G0
	f = aj - 32
	m.G0 = f
	m.StepsLeft = b - 1
	T = Fn17499(m, l0, f+8)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		q = T
		goto b
	}
	U = 59
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ak != 2 {
		q = U
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if al&36 != 0 {
		q = U
		goto b
	}
	V = 1
w:
	m.G0 = f + 32
	if V == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 11277
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 11278
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 11279
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11280
	r = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = r
	if r != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[138])) = c
	s = c
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return s
e:
	h = X
	i = 4
	goto a
f:
	g = u
	k = t
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	w = ac ^ v*16843009
	x = -2139062144
	if (16843008-w|w)&x != x {
		h = g
		i = k
		goto a
	}
	y = 4
	z = g + y
	l = k - y
	if 3 < uint32(l) {
		g = z
		k = l
		goto z
	}
	A = z
	n = l
	goto g
j:
	E = j
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[22])) = 28
	s = 0
	goto c
m:
	J = I
	goto n
o:
	if e == 114 {
		goto A
	}
	o = 4
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = o
	goto p
A:
	o = 8
	goto B
q:
	N = L
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	m.StepsLeft = b - 1
	ag = Fn17481(m, l0, 2, d+16)
	a = m.M
	b = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = ah
	goto t
u:
	P = 0
	m.StepsLeft = b - 1
	Q = Fn17481(m, l0, 3, P)
	a = m.M
	b = m.StepsLeft
	if Q&1 == P {
		goto C
	}
D:
	R = p | 128
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	S = R
	goto v
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = Q | 1
	m.StepsLeft = b - 1
	ai = Fn17481(m, l0, 4, d)
	a = m.M
	b = m.StepsLeft
	goto D
b:
	*(*int32)(unsafe.Add(a, _consts[22])) = q
	V = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = c
	goto y
}
func Fn17752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, d, q, f, r, g, s, t, u, v, h, w, i, x, y, e int32
	var z, A, B, j, k, C, D, E, l, F, G, H, I, J, K, L int32
	var N, O, P, Q, n, R, o, S, c int32
	_, _, _ = A, G, O
	p = m.G0
	d = p - 16
	m.G0 = d
	if l3 != 0 {
		goto c
	}
	if l4&1 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, n, l7)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524550, o, o)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = n
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, f, l7)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524550, g, g)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		c = f
		goto b
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	t = Fn10787(m, l0, l1, l2, 408, l8, 0, 5991, l5, l6, 5999, 6000)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto b
e:
	if l2 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	e = Fn8842(m, y, l1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	j = 0
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = j
	m.StepsLeft = a - 1
	k = Fn6971(m, l2, d+12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k <= 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	J = Fn6296(m, e, I, k)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn11710(m, L, 8986334, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn6285(m, e)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = base.B2i32(0 < J)
	goto b
f:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, h, 8686043)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 786690, i, i)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = h
	goto b
g:
	m.StepsLeft = a - 1
	A = Fn6285(m, e)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = 0
	goto b
h:
	m.StepsLeft = a - 1
	Fn11702(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11703(m, 8986334, 0, 8548324)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11704(m, 57, 524345, l, l)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn6285(m, e)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = j
	goto b
}
func Fn17867(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[15]))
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
	Fn673(m, h, g, 0, j, i)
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
	Fn3055(m)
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
	Q = Fn3134(m, f, l2, 2, c+8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = Q
n:
	m.StepsLeft = b - 1
	Fn3058(m, f)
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
	Fn672(m, l, l)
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
	I = Fn697(m, e, c+12, u)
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
	C = *(*int32)(unsafe.Add(a, _consts[26]))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[27]))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == F {
		goto d
	}
	m.StepsLeft = b - 1
	Fn679(m, 1, 8698447, 0)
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
	O = Fn3134(m, f, l2, v, v)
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
func Fn17877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn3269(m, l0)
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
	x = Fn4692(m, c)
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
	Fn4668(m, 18)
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
