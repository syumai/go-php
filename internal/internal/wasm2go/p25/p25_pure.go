package p25

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p24"
	"math"
	"unsafe"
)

func Fn404(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, s, l, t, u, n, f, E, e, v, F, G, H, I, j, w int32
	var o, x, y, p, g, J, c, z, K, L, N, k, A, q, B, C int32
	var r, h, O, d, D, P, Q, R int32
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(s-l) < 88 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l + 88
	e = l
c:
	v = 0
	base.MemoryFill(m, e, v, int32(88))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 81
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+272))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 33562641
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 8583888
	m.StepsLeft = b - 1
	Fn406(m, l0, 68, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if I == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(w-o) < 88 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 88
	c = o
f:
	z = 0
	base.MemoryFill(m, c, z, int32(88))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 82
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+276))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33562641
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 8583904
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 4294967297
	m.StepsLeft = b - 1
	Fn406(m, l0, 69, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(A-q) < 88 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 88
	d = q
h:
	D = 0
	base.MemoryFill(m, d, D, int32(88))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 83
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+280))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33562641
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 8583936
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4294967297
	m.StepsLeft = b - 1
	Fn406(m, l0, 71, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
b:
	t = s - i
	u = 104
	if uint32(u) < uint32(t) {
		goto i
	}
	n = u
j:
	m.StepsLeft = b - 1
	f = Fn5415(m, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, _consts[0])) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + n
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 104
	e = f + 16
	goto c
i:
	n = t
	goto j
a:
	m.StepsLeft = b
	return
e:
	x = w - j
	y = 104
	if uint32(y) < uint32(x) {
		goto k
	}
	p = y
l:
	m.StepsLeft = b - 1
	g = Fn5415(m, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + p
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 104
	c = g + 16
	goto f
k:
	p = x
	goto l
g:
	B = A - k
	C = 104
	if uint32(C) < uint32(B) {
		goto m
	}
	r = C
n:
	m.StepsLeft = b - 1
	h = Fn5415(m, r)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, _consts[0])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + r
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 104
	d = h + 16
	goto h
m:
	r = B
	goto n
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, d, F, G, e, H, f, g, I, h, i, J, j, K int32
	var L, k, N, l int32
	var c, n, O, P, Q, R, S, T, U, o, p, q, r, V, s, t int64
	var W, u, v, X, w, x, Y, y, z, Z, A, B int64
	if l2&1 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if D != 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
b:
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	if n != -9999999 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if O != -9999999 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if P != -9999999 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if Q != -9999999 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if R != -9999999 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if S == -9999999 {
		goto g
	}
a:
	T = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if T != -9999999 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
h:
	if n == -9999999 {
		goto c
	}
i:
	V = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if V != -9999999 {
		goto j
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if s == -9999999 {
		goto k
	}
	t = s
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
j:
	W = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if W != -9999999 {
		goto m
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if u == -9999999 {
		goto n
	}
	v = u
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = v
m:
	X = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if X != -9999999 {
		goto p
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if w == -9999999 {
		goto q
	}
	x = w
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x
p:
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if Y != -9999999 {
		goto s
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	if y == -9999999 {
		goto t
	}
	z = y
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
s:
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if Z != -9999999 {
		goto v
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if A == -9999999 {
		goto w
	}
	B = A
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = B
v:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if E != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if d != 0 {
		goto y
	}
	e = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if H != -9999999 {
		goto z
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if f == -9999999 {
		goto A
	}
	g = f
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
z:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if I != -9999999 {
		goto C
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if h == -9999999 {
		goto D
	}
	i = h
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i
C:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if J != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if j != 0 {
		goto F
	}
	k = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = k
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if N != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = l
f:
	m.StepsLeft = b
	return
c:
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	if q == -9999999 {
		goto H
	}
	r = q
I:
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto i
g:
	U = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if U != -9999999 {
		goto c
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if o == -9999999 {
		goto J
	}
	p = o
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = p
	goto c
J:
	p = 0
	goto K
H:
	r = 0
	goto I
k:
	t = 0
	goto l
n:
	v = 0
	goto o
q:
	x = 0
	goto r
t:
	z = 0
	goto u
w:
	B = 0
	goto x
y:
	if l2&2 != 0 {
		e = d
		goto e
	}
	m.StepsLeft = b - 1
	F = Fn632(m, d)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		e = F
		goto e
	}
L:
	m.StepsLeft = b
	return
A:
	g = 0
	goto B
D:
	i = 0
	goto E
F:
	m.StepsLeft = b - 1
	K = Fn5425(m, j)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto L
	}
	k = K
	goto G
}
func Fn857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, j, e, C, D, E, F, k, G, H, I, J, K, l, L int32
	var N, O, P, Q, n, R, S, T, U, V, o, W, X, Y, Z, aa int32
	var p, ab, ac, ad, ae, af, q, ag, ah, ai, aj, ak, f, al, g, h int32
	var r, s, t, u, v, w, am, an, ao, ap, x, aq, ar, as int32
	var at, au, y, c, z, i, A float64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-8))))
	if B == 0 {
		goto b
	}
	d = l0 + -16
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j == 6 {
		goto d
	}
	if j != 1 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	switch e + -100 {
	case 0:
		goto e
	case 1, 3, 6, 7, 8:
		goto b
	case 2:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 9:
		goto i
	default:
	}
	if e == 115 {
		goto j
	}
	if e != 121 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if C != 4 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = D
l:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(G))) = base.I64_extend_i32_s(k)
	m.StepsLeft = b
	return l2
b:
	m.StepsLeft = b - 1
	ar = Fn3138(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b
	return ar
d:
	g = l1 + 16
	h = 8401557
	r = 6
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if s != t {
		goto n
	}
	u = 1
	v = r + -1
	if v != 0 {
		g = g + u
		h = h + u
		r = v
		goto m
	}
	w = 0
o:
	if w != 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if am != 4 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = an
q:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aq)+68)) = x
	m.StepsLeft = b
	return l2
f:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ah != 5 {
		goto r
	}
	at = *(*float64)(unsafe.Add(a, uint32(l2)))
	y = at
s:
	c = base.F64_mul(y, float64(1e+06))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = 0
c:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(al)+48)) = base.I64_extend_i32_s(f)
	m.StepsLeft = b
	return l2
j:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ac != 4 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = ad
v:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ag)+40)) = base.I64_extend_i32_s(q)
	m.StepsLeft = b
	return l2
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if X != 4 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = Y
x:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ab)+32)) = base.I64_extend_i32_s(p)
	m.StepsLeft = b
	return l2
g:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if S != 4 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = T
z:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = base.I64_extend_i32_s(o)
	m.StepsLeft = b
	return l2
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if N != 4 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = O
B:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = base.I64_extend_i32_s(n)
	m.StepsLeft = b
	return l2
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if H != 4 {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = I
D:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = base.I64_extend_i32_s(l)
	m.StepsLeft = b
	return l2
k:
	m.StepsLeft = b - 1
	E = Fn5109(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		k = E
		goto l
	}
a:
	m.StepsLeft = b
	return 0
C:
	m.StepsLeft = b - 1
	J = Fn5109(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = J
	goto D
A:
	m.StepsLeft = b - 1
	P = Fn5109(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = P
	goto B
y:
	m.StepsLeft = b - 1
	U = Fn5109(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto z
w:
	m.StepsLeft = b - 1
	Z = Fn5109(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = Z
	goto x
u:
	m.StepsLeft = b - 1
	ae = Fn5109(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = ae
	goto v
r:
	m.StepsLeft = b - 1
	au = Fn5122(m, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = au
	goto s
t:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto E
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto F
	}
E:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	z = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), z)), c)
	if base.F64_lt(i, float64(0)) != 0 {
		goto G
	}
	A = i
H:
	f = base.I32_trunc_sat_f64_u(A)
	goto c
F:
	f = base.I32_trunc_sat_f64_s(c)
	goto c
G:
	A = base.F64_add(base.F64_ceil(i), z)
	goto H
n:
	w = s - t
	goto o
p:
	m.StepsLeft = b - 1
	ao = Fn5109(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = ao
	goto q
}
func Fn1070(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, X, c, B, r, C, Y, s, t, Z, D, aa, ab, u, ac, ad int32
	var E, ae, af, F, f, G, H, h, g, ag, I, J, v, w, K, L int32
	var ah, ai, N, i, O, j, P, aj, ak, Q, al, R, am, an, ao, ap int32
	var aq, k, l, n, o, p, ar, e, as, at, au, S, av, aw, x, T int32
	var d, y, ax, z, q, U, ay, az, aA, V, aB int32
	var aC, aD, aE, W, aF float64
	A = 0
	X = m.G0
	c = X - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	B = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = -4
	if uint32(C) < uint32(r+C) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3420(m, 1, 3)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = 0
	k = s
	l = A
	n = B
	o = s
	p = s
e:
	m.StepsLeft = b - 1
	Fn3421(m, n, p, o, k, l)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e != 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = au
m:
	if uint32(y+-1) < 8 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8562472, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto f
k:
	t = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z&254 != 4 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
p:
	if r == 1 {
		e = 0
		goto c
	}
	u = l0 + 64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac != 4 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
r:
	if r != 3 {
		e = 0
		goto c
	}
	f = l0 + 80
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if G != 8 {
		Q = G
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(H)+16))
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if h == g {
		e = H
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ag&1 == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if I != 0 {
		goto t
	}
	P = 0
u:
	if P == 0 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	e = aj
	goto c
a:
	m.StepsLeft = b
	return
o:
	D = 1
	m.StepsLeft = b - 1
	aa = Fn3450(m, t, c+12, D)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto p
	}
	k = 22
	l = t
	n = 9
	o = 0
	p = D
	goto e
q:
	E = 2
	m.StepsLeft = b - 1
	ae = Fn3446(m, u, c+8, E)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto r
	}
	F = 0
	k = F
	l = u
	n = 9
	o = F
	p = E
	goto e
g:
	if Q&255 != 4 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = al
x:
	e = 0
	goto c
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	Q = ak
	goto g
d:
	P = j
	goto u
s:
	N = h
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(i == g)
	if i == g {
		j = O
		goto d
	}
	if i != 0 {
		N = i
		goto y
	}
	j = O
	goto d
t:
	J = I + 1
	v = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = J + -1
	K = 0
	L = base.B2i32(w != K)
	if w == K {
		j = L
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+284))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+v)))
	if ai != g {
		J = w
		v = v + 4
		goto z
	}
	j = L
	goto d
A:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	k = ao
	l = f
	n = 7
	o = aq + 16
	p = R
	goto e
w:
	R = 3
	m.StepsLeft = b - 1
	am = Fn3446(m, f, c+4, R)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto A
	}
	goto x
l:
	S = *(*int32)(unsafe.Add(a, uint32(e)+32))
	av = int32(*(*int8)(unsafe.Add(a, uint32(S)+20)))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(S)+16)))
	x = av + aw
	switch x + -135 {
	case 0:
		goto B
	case 1, 3, 4, 5:
		goto h
	case 2:
		T = 1
		goto i
	case 6:
		goto C
	default:
	}
	switch x + -194 {
	case 0:
		goto D
	case 1, 3:
		goto h
	case 2:
		goto E
	case 4:
		goto F
	default:
	}
	if x == 151 {
		goto G
	}
	d = 2
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	y = d
	goto m
i:
	d = T
	goto b
C:
	T = 3
	goto i
h:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	d = 5
	goto b
D:
	d = 6
	goto b
B:
	d = 8
	goto b
F:
	d = 7
	goto b
G:
	d = 4
	goto b
n:
	if 1 < uint32(as) {
		goto H
	}
	z = 0
I:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if U != 4 {
		goto j
	}
	if z < 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aC = Fn5122(m, q)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = aC
	goto f
H:
	z = at
	goto I
j:
	if U != 5 {
		goto J
	}
	aD = *(*float64)(unsafe.Add(a, uint32(q)))
	V = y
	W = aD
K:
	m.StepsLeft = b - 1
	aF = Fn1065(m, W, z, V)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = aF
	goto f
J:
	m.StepsLeft = b - 1
	aE = Fn5122(m, q)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = aA
	W = aE
	goto K
}
func Fn1142(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, ax, c, R, S, T, ay, U, z, az, V, aA, aB, aC, d, aD int32
	var g, aE, q, aF, r, aG, s, aH, A, h, W, X, Y, Z, B, aa int32
	var ab, ac, C, ad, ae, aI, k, af, ag, aJ, ah, D, ai, aK, aL, E int32
	var F, G, H, aM, aj, I, aN, i, aO, e, J, K, ak, al, aP, L int32
	var t, am, l, N, an, ao, j, aQ, n, O, u, ap, aq, ar, as, at int32
	var au, av, o, v, w, aR, aS, aT, aU, aV, aW, aX, aY, f, aZ, a0 int32
	var a1, p, a2, x, P, y, a3, a4, a5, aw, a6, a7 int32
	var a8, a9 int64
	_ = aW
	Q = 0
	ax = m.G0
	c = ax - 1168
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+1167)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	S = -3
	if uint32(S) < uint32(R+S) {
		goto i
	}
	T = 1
	m.StepsLeft = b - 1
	Fn3420(m, T, 2)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	U = 0
	E = Q
	F = T
	G = U
	H = U
f:
	m.StepsLeft = b - 1
	Fn3421(m, F, G, 0, E, H)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
d:
	m.G0 = c + 1168
	m.StepsLeft = b
	return
e:
	aj = 0
	m.StepsLeft = b - 1
	I = Fn2969(m, d+16, 8515694, 8, aj, aj)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
i:
	z = l0 + 48
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if az != 6 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = V
	d = V
l:
	if d == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = d + 16
	if g&3 == 0 {
		h = g
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aE != 0 {
		goto m
	}
	af = g - g
n:
	if aD == af {
		goto g
	}
o:
	E = 16
	F = 9
	G = 1
	H = z
	goto f
a:
	m.StepsLeft = b
	return
g:
	ag = 1
	if R == ag {
		goto e
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aJ + -2 {
	case 0:
		goto p
	case 1:
		ah = ag
		goto h
	default:
	}
	D = 2
	ai = l0 + 64
	m.StepsLeft = b - 1
	aK = Fn3443(m, ai, c+1167, D)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto e
	}
	E = D
	F = 9
	G = D
	H = ai
	goto f
k:
	m.StepsLeft = b - 1
	aA = Fn3453(m, z, c+128, 1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+128))
	d = aC
	goto l
c:
	af = k - g
	goto n
b:
	W = h + -5
	X = h + -4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 4
	Z = W + Y
	B = X + Y
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	ab = -2139062144
	if (16843008-aa|aa)&ab == ab {
		W = Z
		X = B
		goto q
	}
	ac = Z
	C = B
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	ae = ac + ad
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aI != 0 {
		ac = ae
		C = C + ad
		goto r
	}
	k = ae
	goto c
m:
	q = d + 17
	if q&3 == 0 {
		h = q
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aF == 0 {
		k = q
		goto c
	}
	r = d + 18
	if r&3 == 0 {
		h = r
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aG == 0 {
		k = r
		goto c
	}
	s = d + 19
	if s&3 == 0 {
		h = s
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aH == 0 {
		k = s
		goto c
	}
	A = d + 20
	if A&3 != 0 {
		k = A
		goto c
	}
	h = A
	goto b
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+1167)) = uint8(ah)
	goto e
p:
	ah = 0
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -1167088121787636991
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	i = Fn2930(m, I, c+128, 1024)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if i < 1 {
		goto t
	}
	e = c + 4
	J = c + 128
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ak = 3
	al = K + i<<(uint(ak)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = al
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aP + base.B2i32(uint32(al) < uint32(K)) + int32(uint32(i)>>29)
	L = int32(uint32(K)>>(uint(ak)%32)) & 63
	t = 64 - L
	if uint32(t) <= uint32(i) {
		goto u
	}
	N = 0
	an = L
v:
	ao = i - N
	if ao == 0 {
		goto w
	}
	base.MemoryCopy(m, e+an+28, J+N, ao)
w:
	goto s
t:
	j = c + 4
	aQ = m.G0
	n = aQ - 16
	m.G0 = n
	O = *(*int32)(unsafe.Add(a, uint32(j)+20))
	u = 16711935
	ap = 8
	aq = 24
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = base.I32_rotr(O&u, ap) | base.I32_rotr(O, aq)&u
	ar = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = base.I32_rotr(ar&u, ap) | base.I32_rotr(ar, aq)&u
	as = 56
	at = int32(uint32(O)>>3) & 63
	if uint32(at) < uint32(as) {
		goto x
	}
	au = 120
y:
	m.StepsLeft = b - 1
	Fn1138(m, j, 9193888, au-at)
	a = m.M
	b = m.StepsLeft
	av = 8
	m.StepsLeft = b - 1
	Fn1138(m, j, n+av, av)
	a = m.M
	b = m.StepsLeft
	o = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 20 {
		goto A
	}
	v = c + 96 + o
	w = j + o
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aR)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	*(*uint8)(unsafe.Add(a, uint32(v+1))) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	aU = int32(uint32(aT) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(v+2))) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*uint8)(unsafe.Add(a, uint32(v+3))) = uint8(aV)
	o = o + 4
	goto z
u:
	am = c + 32
	if t == 0 {
		goto B
	}
	base.MemoryCopy(m, am+L, J, t)
B:
	m.StepsLeft = b - 1
	Fn1141(m, e, am)
	a = m.M
	b = m.StepsLeft
	l = t
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(l+63) < uint32(i)) {
		N = l
		an = 0
		goto v
	}
	m.StepsLeft = b - 1
	Fn1141(m, e, J+l)
	a = m.M
	b = m.StepsLeft
	l = l + 64
	goto C
D:
	m.StepsLeft = b - 1
	aW = Fn2924(m, I, 3)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1167)))
	if aY != 1 {
		goto E
	}
	m.StepsLeft = b - 1
	f = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a9
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a1
	goto d
x:
	au = as
	goto y
A:
	m.StepsLeft = b - 1
	Fn7205(m, j, 92)
	a = m.M
	b = m.StepsLeft
	m.G0 = n + 16
	goto D
E:
	m.StepsLeft = b - 1
	p = Fn5395(m)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 171798691840
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	x = c + 96
	P = 20
	y = p + 16
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		a3 = 0
		*(*uint8)(unsafe.Add(a, uint32(p+56))) = uint8(a3)
		goto d
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a4)>>4))+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(a5)
	aw = 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6&15)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(y+aw))) = uint8(a7)
	x = x + aw
	P = P + -1
	y = y + 2
	goto F
}
func Fn1163(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, N, c, O, d, s, t, P, u, e, Q, v, w, R, S, x int32
	var y, z, A, T, U, V, W, X, Y, Z, aa, f, B, ab, C, g int32
	var h, ac, l, i, ad, n, o, ae int32
	var D, E, F, G, af, ag, ah, ai, aj, H, I, J, K, L, p, q int64
	var j, r, ak int64
	_ = Y
	k = 0
	N = m.G0
	c = N - 48
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(O+-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s) < 2 {
		goto h
	}
	t = 1
	m.StepsLeft = b - 1
	Fn3420(m, 0, t)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = 0
	x = t
	y = k
	z = u
	A = u
i:
	m.StepsLeft = b - 1
	Fn3421(m, x, y, 0, A, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
j:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ac != 32 {
		goto k
	}
	l = f + 16
	i = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 4 {
		goto m
	}
	H = *(*int64)(unsafe.Add(a, uint32(c)+24))
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	if K != 0 {
		goto c
	}
	if J != 0 {
		goto c
	}
	if I != 0 {
		goto c
	}
	if base.B2i32(H == 0) == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8422490, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
f:
	af = int64(*(*int32)(unsafe.Add(a, uint32(B))))
	ab = m.G0
	C = 16
	g = ab - C
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = af
	h = g + 8
	m.StepsLeft = b - 1
	ag = Fn1152(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ah = Fn1152(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ai = Fn1152(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aj = Fn1152(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(d))) = ag
	m.G0 = g + C
	goto b
g:
	if f != 0 {
		goto j
	}
	B = c + 40
	goto f
n:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f = aa
	goto g
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	U = Fn1122(m, c, 32, 1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != -1 {
		goto o
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	Y = Fn3385(m, X, 8508147, W)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
h:
	if s == 0 {
		goto d
	}
	e = l0 + 48
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch Q + -1 {
	case 0:
		goto d
	default:
	case 3:
		B = e
		goto f
	case 5:
		goto p
	}
	w = 1
	m.StepsLeft = b - 1
	R = Fn3455(m, e, c+44, c+40, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto n
	}
	x = 9
	y = w
	z = e
	A = 29
	goto i
a:
	m.StepsLeft = b
	return
p:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = v
	f = v
	goto g
q:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(d))) = G
	goto b
o:
	D = *(*int64)(unsafe.Add(a, uint32(c)+24))
	E = *(*int64)(unsafe.Add(a, uint32(c)+16))
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	G = *(*int64)(unsafe.Add(a, uint32(c)))
	if G != 0 {
		goto e
	}
	if F != 0 {
		goto e
	}
	if E != 0 {
		goto e
	}
	if D == 0 {
		goto d
	}
e:
	goto q
k:
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8472878, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	goto b
m:
	L = 0
	o = l
	q = L
	r = L
	n = o
	p = q
	j = r
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 64 {
		*(*int64)(unsafe.Add(a, uint32(c+i<<3))) = p
		l = l + 8
		i = i + 1
		goto l
	}
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	q = ak<<(uint(j)%64) + p
	r = j + 8
	n = o
	p = q
	j = r
	goto r
}
func Fn1252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, d, F, G, al, c, H, e, I, am, an, q, r, ao, J, s int32
	var K, i, j, ap, L, aq, ar, N, t, O, u, h, P, Q, R, v int32
	var S, as, k, at, T, au, av, aw, ax, ay, l, az, w, x, aA, U int32
	var y, z, A, V, W, X, Y, Z, B, aB, g, n, aC, aD, C, aE int32
	var aF, aG, f, aH, aI, aJ, aK, aL, aM, aN, aa, ab, ac, aO, D, aP int32
	var aQ, aR, o, E, aS, aT, aU, ad, aV, ae, af, aW, ag, ah, ai, aX int32
	var aY, aZ, a0, aj, p, a1 int32
	_, _, _ = am, ax, aK
	ak = m.G0
	d = ak - 48
	m.G0 = d
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if F != 10 {
		c = l2
		H = F
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	c = G + 8
	H = al
m:
	switch H&255 + -6 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ae != 10 {
		ag = c
		ah = ae
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	ag = af + 8
	ah = aW
p:
	ai = ah & 255
	switch ai {
	case 0:
		aj = 8464064
		goto f
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 8:
		goto s
	}
	m.StepsLeft = b - 1
	a0 = Fn3416(m, ai)
	a = m.M
	b = m.StepsLeft
	p = a0
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8457827, d)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
a:
	m.G0 = d + 48
	m.StepsLeft = b
	return
o:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aN == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab&32 == 0 {
		goto t
	}
	ac = 0
	m.StepsLeft = b - 1
	Fn5351(m, ac, 8502164, ac)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto a
n:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I != 0 {
		q = I
		goto u
	}
	m.StepsLeft = b - 1
	am = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = an
u:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(r+(ao|q)<<2)))
	if J == -1 {
		goto h
	}
	s = r + J
	K = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if K == e {
		u = s
		goto i
	}
	i = s
	j = K
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ap != q {
		goto d
	}
	if j == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L != aq {
		goto d
	}
	m.StepsLeft = b - 1
	ar = Fn7207(m, j+16, e+16, L)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		u = i
		goto i
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N == -1 {
		goto h
	}
	t = r + N
	O = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if O != e {
		i = t
		j = O
		goto v
	}
	u = t
i:
	h = u
w:
	if h == 0 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if P != 12 {
		v = h
		S = P
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R == 0 {
		goto j
	}
	v = Q
	S = R
x:
	if S != 10 {
		k = v
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	k = as + 8
y:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if at == 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
z:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ax = Fn5226(m, av, aw, k)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto a
j:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if l == w {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if x != aA {
		goto k
	}
	U = 16
	y = 0
	if x == y {
		B = y
		goto l
	}
	z = l + U
	A = w + U
	V = x
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if W != X {
		goto C
	}
	Y = 1
	Z = V + -1
	if Z != 0 {
		z = z + Y
		A = A + Y
		V = Z
		goto B
	}
	B = y
l:
	if B != 0 {
		goto k
	}
A:
	aB = *(*int32)(unsafe.Add(a, _consts[5]))
	g = aB
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 0
	if g == n {
		f = n
		goto e
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if aC != 8 {
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	f = aD
e:
	if f == 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	aK = Fn5226(m, aI, aJ, d+32)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto a
h:
	h = 0
	goto w
b:
	m.StepsLeft = b
	return
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	m.StepsLeft = b - 1
	Fn6841(m, 0, 2, 8523566, d+16)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto a
C:
	B = W - X
	goto l
E:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if C == 0 {
		goto F
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aE != 1 {
		f = n
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aF != 0 {
		f = n
		goto e
	}
F:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+32))
	g = aG
	goto D
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(D)+20))
	o = aQ
	E = aR
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto H
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if aS == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1252(m, l0, l1, o, l3)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
I:
	o = o + (aP<<1&8 ^ 24)
	E = E + -1
	goto G
t:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ab | 32
	goto g
H:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aU == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aV & -33
	goto a
f:
	p = aj
	goto c
r:
	aj = 8477836
	goto f
q:
	p = 8481809
	goto c
s:
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	p = aZ + 16
	goto c
}
func Fn1279(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, c, V, aG, W, aH, C, X, aI, Y, Z, aa, ab, aJ, aK, aL int32
	var D, aM, aN, aO, j, E, F, ac, aP, ad, k, l, p, aQ, aR, aS int32
	var ae, aT, af, aU, ag, ah, q, aV, aW, n, aX, aY, aZ, a0, a1, e int32
	var d, G, H, a2, r, ai, s, a3, I, J, aj, t, h, a4, ak, al int32
	var a5, am, f, u, a6, a7, a8, an, a9, ao, ba, ap, aq, v, bb, bc int32
	var K, ar, bd, be, L, N, bf, as, O, at, w, x, bg, au, bh, bi int32
	var av, P, aw, Q, ax, y, ay, o, R, S, bj, z, az, A, bk, T int32
	var U, aA, B, i, bl, aB, aC, bm, aD, g, bn, bo, bp, bq, br, bs int32
	var aE, bt int32
	_, _, _, _ = aZ, bd, bo, bq
	aF = m.G0
	c = aF - 32
	m.G0 = c
	V = 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aG == V {
		goto o
	}
	W = 1
	m.StepsLeft = b - 1
	Fn3420(m, W, W)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	C = 0
	Y = C
	Z = V
	aa = C
	ab = C
p:
	m.StepsLeft = b - 1
	Fn3421(m, Z, ab, 0, Y, aa)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
q:
	m.G0 = c + 32
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	aK = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK
	D = *(*int32)(unsafe.Add(a, uint32(X)))
	aM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+20))
	j = aN
	E = aO
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 0 {
		goto q
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if F == 0 {
		goto b
	}
	if F != 10 {
		ad = F
		k = j
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	ad = aP
	k = ac + 8
t:
	switch ad&255 + -4 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
	aE = 0
	m.StepsLeft = b - 1
	Fn6840(m, aE, 2, 8506084, aE)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
b:
	j = j + (aM<<1&8 ^ 24)
	E = E + -1
	goto s
o:
	X = l0 + 48
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aI == 7 {
		goto r
	}
	Y = 6
	Z = 9
	aa = X
	ab = 1
	goto p
a:
	m.StepsLeft = b
	return
v:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	G = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < G {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 47 < G {
		goto w
	}
	if G != 45 {
		goto e
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((a2+-58)&255) < 246 {
		goto e
	}
w:
	r = d + 16
	ai = c + 8
	s = 0
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	I = base.B2i32(a3 == 45)
	J = int32(*(*int8)(unsafe.Add(a, uint32(r+I))))
	if uint32(H) < 2 {
		goto x
	}
	if J == 48 {
		f = s
		goto c
	}
x:
	aj = H - I
	if 10 < aj {
		f = s
		goto c
	}
	if J < 51 {
		goto y
	}
	if aj == 10 {
		f = s
		goto c
	}
y:
	t = I + 1
	h = J + -48
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = h
	if H != t {
		goto A
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a4 != 45 {
		goto B
	}
	ak = 0
	if h+-1 < ak {
		f = ak
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0 - h
C:
	f = 1
c:
	if f == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a6&4 == 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(a7) <= uint32(u) {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = a8 + u<<4
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if a9 != 0 {
		K = an
		goto i
	}
h:
	K = 0
i:
	y = K
E:
	if y != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	R = int32(*(*int8)(unsafe.Add(a, uint32(o)+16)))
	if 57 < R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if 47 < R {
		goto G
	}
	if R != 45 {
		goto f
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if uint32((bj+-58)&255) < 246 {
		goto f
	}
G:
	z = o + 16
	az = c + 28
	A = 0
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	T = base.B2i32(bk == 45)
	U = int32(*(*int8)(unsafe.Add(a, uint32(z+T))))
	if uint32(S) < 2 {
		goto H
	}
	if U == 48 {
		g = A
		goto d
	}
H:
	aA = S - T
	if 10 < aA {
		g = A
		goto d
	}
	if U < 51 {
		goto I
	}
	if aA == 10 {
		g = A
		goto d
	}
I:
	B = T + 1
	i = U + -48
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = i
	if S != B {
		goto K
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bl != 45 {
		goto L
	}
	aB = 0
	if i+-1 < aB {
		g = aB
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 0 - i
j:
	g = 1
d:
	if g == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	bo = Fn5242(m, ay, bn, c+8)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aQ&4 == 0 {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(aR) <= uint32(p) {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ae = aS + p<<4
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if aT != 0 {
		n = ae
		goto l
	}
k:
	n = 0
l:
	if n != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	aZ = Fn5242(m, aX, aY, c+8)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a1 + 1
	goto b
M:
	af = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = af + (aU|p)<<2
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == -1 {
		goto k
	}
	q = af + ah
	aV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aV != p {
		goto P
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aW == 0 {
		n = q
		goto l
	}
P:
	ag = q + 12
	goto O
e:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ar != 0 {
		L = ar
		goto Q
	}
	m.StepsLeft = b - 1
	bd = Fn5285(m, d)
	a = m.M
	b = m.StepsLeft
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = be
Q:
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(N+(bf|L)<<2)))
	if as == -1 {
		goto m
	}
	O = N + as
	at = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if at == d {
		Q = O
		goto n
	}
	w = O
	x = at
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bg != L {
		goto g
	}
	if x == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if au != bh {
		goto g
	}
	m.StepsLeft = b - 1
	bi = Fn7207(m, x+16, d+16, au)
	a = m.M
	b = m.StepsLeft
	if bi == 0 {
		Q = w
		goto n
	}
g:
	av = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if av == -1 {
		goto m
	}
	P = N + av
	aw = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aw != d {
		w = P
		x = aw
		goto R
	}
	Q = P
n:
	ax = Q
S:
	y = ax
	goto E
A:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(r+t))))
	am = (a5 + -48) & 255
	if 9 < uint32(am) {
		f = s
		goto c
	}
	t = t + 1
	h = h*10 + am
	goto z
B:
	al = 0
	if h < al {
		f = al
		goto c
	}
	goto C
D:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = ao + (ba|u)<<2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq == -1 {
		goto h
	}
	v = ao + aq
	bb = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bb != u {
		goto U
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if bc == 0 {
		K = v
		goto i
	}
U:
	ap = v + 12
	goto T
m:
	ax = 0
	goto S
F:
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bs + 1
	goto b
f:
	m.StepsLeft = b - 1
	bq = Fn5226(m, ay, o, c+8)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
K:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(z+B))))
	aD = (bm + -48) & 255
	if 9 < uint32(aD) {
		g = A
		goto d
	}
	B = B + 1
	i = i*10 + aD
	goto J
L:
	aC = 0
	if i < aC {
		g = aC
		goto d
	}
	goto j
	goto j
}
func Fn1284(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, A, V, B, W, n, o, X, C, D, E, F, Y, Z, aa int32
	var ab, ac, p, ad, ae, G, q, H, e, i, af, ag, ah, d, I, J int32
	var r, s, K, ai, t, L, aj, ak, u, al, am, an, ao, ap, aq, v int32
	var N, h, w, x, ar, j, O, k, as, y, z, P, l, g, at, Q int32
	var R, au, S, f, av, aw, ax, ay, az, T, aA int32
	_, _, _ = an, aw, ay
	U = m.G0
	c = U - 32
	m.G0 = c
	A = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V == A {
		goto h
	}
	B = 1
	m.StepsLeft = b - 1
	Fn3420(m, B, B)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = 0
	C = n
	D = A
	E = n
	F = n
i:
	m.StepsLeft = b - 1
	Fn3421(m, D, F, 0, C, E)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	m.G0 = c + 32
	m.StepsLeft = b
	return
k:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	m.StepsLeft = b - 1
	ab = Fn5201(m, aa)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = 0
	q = ad
	H = G
	e = ae
	i = G
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto j
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if af&4 == 0 {
		goto m
	}
	d = H
	I = e + 16
	J = i + 1
	r = i
n:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if s == 0 {
		goto c
	}
	if s != 10 {
		t = e
		L = s
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	t = K + 8
	L = ai
o:
	switch L&255 + -4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	T = 0
	m.StepsLeft = b - 1
	Fn6840(m, T, 2, 8506140, T)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
c:
	q = q + -1
	H = d
	e = I
	i = J
	goto l
h:
	o = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 7 {
		goto k
	}
	C = 6
	D = 9
	E = o
	F = 1
	goto i
a:
	m.StepsLeft = b
	return
m:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = ag
	I = e + 24
	J = i
	r = ah
	goto n
q:
	if d == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 != 0 {
		v = 6
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
	v = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < w {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 47 < w {
		goto s
	}
	if w != 45 {
		goto d
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((ar+-58)&255) < 246 {
		goto d
	}
s:
	j = h + 16
	O = c + 28
	k = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	y = base.B2i32(as == 45)
	z = int32(*(*int8)(unsafe.Add(a, uint32(j+y))))
	if uint32(x) < 2 {
		goto t
	}
	if z == 48 {
		f = k
		goto b
	}
t:
	P = x - y
	if 10 < P {
		f = k
		goto b
	}
	if z < 51 {
		goto u
	}
	if P == 10 {
		f = k
		goto b
	}
u:
	l = y + 1
	g = z + -48
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = g
	if x != l {
		goto w
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if at != 45 {
		goto x
	}
	Q = 0
	if g+-1 < Q {
		f = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - g
f:
	f = 1
b:
	if f == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	aw = Fn5242(m, N, av, c+8)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
p:
	if d == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aj&64 != 0 {
		u = 6
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
	u = 262
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	an = Fn5242(m, al, am, c+8)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	u = 4
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	v = 4
	goto e
d:
	m.StepsLeft = b - 1
	ay = Fn5226(m, N, h, c+8)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j+l))))
	S = (au + -48) & 255
	if 9 < uint32(S) {
		f = k
		goto b
	}
	l = l + 1
	g = g*10 + S
	goto v
x:
	R = 0
	if g < R {
		f = R
		goto b
	}
	goto f
	goto f
}
func Fn1334(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, F, c, t, G, g, u, H, v, w, I, J, h, x, y, z int32
	var i, j, k, l, n, K, L, o, N, A, O, e, P, Q, R, S int32
	var f, p, B, T, U, V, W, X, Y, C, d, D, Z, aa, q, r int32
	var ab, E, ac int32
	var ad, ae, af int64
	_ = W
	s = 0
	F = m.G0
	c = F - 112
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = s
	if t&-2 == 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
	i = 1
	j = g
	k = g
	l = s
	n = g
d:
	m.StepsLeft = b - 1
	Fn3421(m, i, k, l, j, n)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn3458(m, c+12)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if t == 2 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if A&65280 == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = O + 1
e:
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if P == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c + 80
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = R
	p = S
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto c
	}
	B = f + 8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if T == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = U
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = ae
	m.StepsLeft = b - 1
	W = Fn4816(m, c+32, c+12)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+80)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C == 0 {
		goto j
	}
	if C != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D != 1 {
		goto k
	}
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(l1))) = af
	m.StepsLeft = b - 1
	Fn5410(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	f = f + (Q<<1&8 ^ 24)
	p = p + -1
	goto i
f:
	u = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 7 {
		goto l
	}
	i = 9
	j = 6
	k = 1
	l = 0
	n = u
	goto d
a:
	m.StepsLeft = b
	return
l:
	v = l0 + 64
	w = 0
	m.StepsLeft = b - 1
	I = Fn3457(m, v, w, c+32, c+12, w, c+80)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if h != 0 {
		goto m
	}
	x = 12
n:
	y = 2
	if h != 0 {
		goto o
	}
	z = 9
p:
	i = z
	j = x
	k = y
	l = h
	n = v
	goto d
m:
	x = 0
	goto n
o:
	z = y
	goto p
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = D + -1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(q)+12))
	E = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
	goto b
}
func Fn1343(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a8, k, ab, a9, ac, ba, D, bb, ad, ae, af, ag, bc, j, c, bd int32
	var be, bf, bg, l, bh, bi, bj, ah, bk, ai, bl, aj, ak, n, bm, bn int32
	var E, al, F, bo, bp, bq, am, br, an, bs, ao, ap, o, bt, bu, G int32
	var aq, p, bv, bw, bx, ar, by, as, bz, at, au, q, bA, bB, H, av int32
	var bC, bD, f, bE, bF, bG, bH, aw, bI, ax, bJ, ay, az, r, bK, bL int32
	var I, aA, bM, g, aB, bN, bO, J, K, bP, aC, L, aD, s, t, bQ int32
	var aE, bR, bS, aF, N, aG, O, aH, aI, u, bT, bU, bV, aJ, bW, aK int32
	var bX, aL, aM, v, bY, bZ, P, aN, e, Q, R, b0, w, aO, x, b1 int32
	var S, T, aP, y, i, b2, aQ, aR, b3, aS, h, z, b4, b5, b6, aT int32
	var b7, aU, b8, aV, aW, A, b9, ca, U, aX, cb, cc, V, W, cd, aY int32
	var X, aZ, B, C, ce, a0, cf, cg, a1, Y, a2, Z, a3, a4, a5 int32
	var d, a6, aa, a7 float64
	_, _ = bN, cb
	a8 = m.G0
	k = a8 - 16
	m.G0 = k
	ab = 2
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a9 == ab {
		goto y
	}
	ac = 2
	m.StepsLeft = b - 1
	Fn3420(m, ac, ac)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	D = 0
	ad = 1
	ae = D
	af = D
	ag = D
z:
	m.StepsLeft = b - 1
	Fn3421(m, ad, af, 0, ae, ag)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
b:
	m.G0 = k + 16
	m.StepsLeft = b
	return
A:
	j = l0 + 48
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bd + -1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	default:
	case 8:
		goto H
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8483445, 0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
y:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bb == 7 {
		goto A
	}
	ad = 9
	ae = 6
	af = ab
	ag = l0 + 64
	goto z
a:
	m.StepsLeft = b
	return
G:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < Q {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 47 < Q {
		goto I
	}
	if Q != 45 {
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((b0+-58)&255) < 246 {
		goto d
	}
I:
	w = e + 16
	aO = k + 12
	x = 0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	S = base.B2i32(b1 == 45)
	T = int32(*(*int8)(unsafe.Add(a, uint32(w+S))))
	if uint32(R) < 2 {
		goto J
	}
	if T == 48 {
		h = x
		goto c
	}
J:
	aP = R - S
	if 10 < aP {
		h = x
		goto c
	}
	if T < 51 {
		goto K
	}
	if aP == 10 {
		h = x
		goto c
	}
K:
	y = S + 1
	i = T + -48
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = i
	if R != y {
		goto M
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b2 != 45 {
		goto N
	}
	aQ = 0
	if i+-1 < aQ {
		h = aQ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0 - i
O:
	h = 1
c:
	if h == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b4&4 == 0 {
		goto P
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b5) <= uint32(z) {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = b6 + z<<4
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+8)))
	if b7 != 0 {
		U = aT
		goto i
	}
h:
	U = 0
i:
	a4 = U
Q:
	if a4 != 0 {
		goto R
	}
	a5 = 2
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a5
	goto b
E:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bT&4 == 0 {
		goto T
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bU) <= uint32(u) {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = bV + u<<4
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+8)))
	if bW != 0 {
		P = aJ
		goto k
	}
j:
	P = 0
k:
	if P != 0 {
		goto U
	}
	aN = 2
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN
	goto b
B:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8510010, 0)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aB != 0 {
		J = aB
		goto W
	}
	m.StepsLeft = b - 1
	bN = Fn5285(m, g)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = bO
W:
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(K+(bP|J)<<2)))
	if aC == -1 {
		goto l
	}
	L = K + aC
	aD = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aD == g {
		O = L
		goto m
	}
	s = L
	t = aD
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bQ != J {
		goto e
	}
	if t == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aE != bR {
		goto e
	}
	m.StepsLeft = b - 1
	bS = Fn7207(m, t+16, g+16, aE)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		O = s
		goto m
	}
e:
	aF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aF == -1 {
		goto l
	}
	N = K + aF
	aG = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aG != g {
		s = N
		t = aG
		goto X
	}
	O = N
m:
	aH = O
Y:
	if aH != 0 {
		goto Z
	}
	aI = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aI
	goto b
F:
	d = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.I64_reinterpret_f64(d)&9223372036854775807 < 9218868437227405312 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	f = 0
n:
	if base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		goto f
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto f
	}
	if base.F64_eq(d, base.F64_convert_i32_s(f)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5105(m, d)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
f:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bF&4 == 0 {
		goto ac
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bG) <= uint32(f) {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = bH + f<<4
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if bI != 0 {
		I = aw
		goto p
	}
o:
	I = 0
p:
	if I != 0 {
		goto ad
	}
	aA = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aA
	goto b
C:
	p = 0
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bv&4 == p {
		goto af
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bw) <= uint32(p) {
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = bx + 0
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if by != 0 {
		H = ar
		goto r
	}
q:
	H = 0
r:
	if H != 0 {
		goto ag
	}
	av = 2
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = av
	goto b
D:
	F = 1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bo&4 == 0 {
		goto ai
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bp) <= uint32(F) {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = bq + 16
	br = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if br != 0 {
		G = am
		goto t
	}
s:
	G = 0
t:
	if G != 0 {
		goto aj
	}
	aq = 2
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aq
	goto b
H:
	m.StepsLeft = b - 1
	Fn3616(m, j)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bh&4 == 0 {
		goto al
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bi) <= uint32(l) {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = bj + l<<4
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if bk != 0 {
		E = ah
		goto v
	}
u:
	E = 0
v:
	if E != 0 {
		goto am
	}
	al = 2
an:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	goto b
al:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = ai + (bl|l)<<2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == -1 {
		goto u
	}
	n = ai + ak
	bm = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if bm != l {
		goto ap
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if bn == 0 {
		E = n
		goto v
	}
ap:
	aj = n + 12
	goto ao
am:
	al = 3
	goto an
ai:
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = an + (bs|F)<<2
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == -1 {
		goto s
	}
	o = an + ap
	bt = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bt != F {
		goto ar
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if bu == 0 {
		G = o
		goto t
	}
ar:
	ao = o + 12
	goto aq
aj:
	aq = 3
	goto ak
af:
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = as + (bz|p)<<2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == -1 {
		goto q
	}
	q = as + au
	bA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bA != p {
		goto at
	}
	bB = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bB == 0 {
		H = q
		goto r
	}
at:
	at = q + 12
	goto as
ag:
	av = 3
	goto ah
ab:
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto au
	}
	if base.F64_lt(d, float64(-2.147483648e+09)) == 0 {
		goto av
	}
au:
	m.StepsLeft = b - 1
	Fn5104(m, d)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	a6 = float64(4.294967296e+09)
	aa = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), a6)), d)
	if base.F64_lt(aa, float64(0)) != 0 {
		goto aw
	}
	a7 = aa
ax:
	f = base.I32_trunc_sat_f64_u(a7)
	goto n
av:
	f = base.I32_trunc_sat_f64_s(d)
	goto n
aw:
	a7 = base.F64_add(base.F64_ceil(aa), a6)
	goto ax
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = ax + (bJ|f)<<2
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az == -1 {
		goto o
	}
	r = ax + az
	bK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bK != f {
		goto az
	}
	bL = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bL == 0 {
		I = r
		goto p
	}
az:
	ay = r + 12
	goto ay
ad:
	aA = 3
	goto ae
l:
	aH = 0
	goto Y
Z:
	aI = 3
	goto aa
T:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = aK + (bX|u)<<2
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == -1 {
		goto j
	}
	v = aK + aM
	bY = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bY != u {
		goto aB
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if bZ == 0 {
		P = v
		goto k
	}
aB:
	aL = v + 12
	goto aA
U:
	aN = 3
	goto V
d:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aX != 0 {
		V = aX
		goto aC
	}
	m.StepsLeft = b - 1
	cb = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = cc
aC:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(W+(cd|V)<<2)))
	if aY == -1 {
		goto w
	}
	X = W + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aZ == e {
		Z = X
		goto x
	}
	B = X
	C = aZ
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if ce != V {
		goto g
	}
	if C == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a0 != cf {
		goto g
	}
	m.StepsLeft = b - 1
	cg = Fn7207(m, C+16, e+16, a0)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		Z = B
		goto x
	}
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if a1 == -1 {
		goto w
	}
	Y = W + a1
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if a2 != e {
		B = Y
		C = a2
		goto aD
	}
	Z = Y
x:
	a3 = Z
aE:
	a4 = a3
	goto Q
M:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(w+y))))
	aS = (b3 + -48) & 255
	if 9 < uint32(aS) {
		h = x
		goto c
	}
	y = y + 1
	i = i*10 + aS
	goto L
N:
	aR = 0
	if i < aR {
		h = aR
		goto c
	}
	goto O
P:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aV = aU + (b8|z)<<2
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if aW == -1 {
		goto h
	}
	A = aU + aW
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if b9 != z {
		goto aG
	}
	ca = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ca == 0 {
		U = A
		goto i
	}
aG:
	aV = A + 12
	goto aF
w:
	a3 = 0
	goto aE
R:
	a5 = 3
	goto S
}
func Fn1345(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, n, ac, I, ad, u, J, K, ae, L, af, v, w, x, y, ag int32
	var o, z, p, ah, ai, aj, ak, al, am, an, i, e, A, N, O, B int32
	var j, ao, ap, q, aq, ar, as, at, au, av, P, aw, f, g, Q, C int32
	var D, ax, r, R, s, ay, E, F, S, t, h, az, T, U, aA, V int32
	var d, aB, aC, aD, aE, aF, k, aG, aH, W, aI, c, aJ, l, X, aK int32
	var G, aL, Y, aM, Z, aa, H int32
	ab = m.G0
	n = ab - 16
	m.G0 = n
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac == 2 {
		goto j
	}
	I = 2
	m.StepsLeft = b - 1
	Fn3420(m, I, I)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = 0
	v = u
	w = 1
	x = u
	y = u
f:
	m.StepsLeft = b - 1
	Fn3421(m, w, v, 0, y, x)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	m.G0 = n + 16
	m.StepsLeft = b
	return
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	z = *(*int32)(unsafe.Add(a, uint32(o)+24))
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if z == ah {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8414053, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
j:
	J = 9
	K = 6
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae == 7 {
		goto m
	}
	v = 1
	w = J
	x = l0 + 48
	y = K
	goto f
a:
	m.StepsLeft = b
	return
m:
	L = l0 + 64
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if af == 7 {
		goto k
	}
	v = 2
	w = J
	x = L
	y = K
	goto f
l:
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(l1))) = 10170688
		goto e
	}
	m.StepsLeft = b - 1
	aj = Fn5201(m, z)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	an = *(*int32)(unsafe.Add(a, uint32(o)+20))
	i = 0
	e = am
	A = an
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N == 0 {
		H = i
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(O) < uint32(i) {
		goto o
	}
	B = O
p:
	j = i
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B != j {
		goto r
	}
	H = B
g:
	i = H
	e = e + (al<<1&8 ^ 24)
	A = A + -1
	goto n
o:
	B = i
	goto p
r:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = ao + (ap<<1&8^24)*j
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aq == 0 {
		goto s
	}
	switch N + -4 {
	case 0:
		goto t
	default:
	case 2:
		goto u
	}
	m.StepsLeft = b - 1
	P = Fn5123(m, e)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = P
	g = P
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < C {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < C {
		goto w
	}
	if C != 45 {
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((ax+-58)&255) < 246 {
		goto c
	}
w:
	r = f + 16
	R = n + 12
	s = 0
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	E = base.B2i32(ay == 45)
	F = int32(*(*int8)(unsafe.Add(a, uint32(r+E))))
	if uint32(D) < 2 {
		goto x
	}
	if F == 48 {
		d = s
		goto b
	}
x:
	S = D - E
	if 10 < S {
		d = s
		goto b
	}
	if F < 51 {
		goto y
	}
	if S == 10 {
		d = s
		goto b
	}
y:
	t = E + 1
	h = F + -48
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	if D != t {
		goto A
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if az != 45 {
		goto B
	}
	T = 0
	if h+-1 < T {
		d = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 0 - h
C:
	d = 1
b:
	if d == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b - 1
	aC = Fn5242(m, Q, aB, q)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	k = aC
D:
	if g == 0 {
		c = k
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aG&64 != 0 {
		c = k
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	W = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		c = k
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = k
d:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aJ == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aK != 10 {
		goto i
	}
	if X != 1 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if Y&65280 == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(G)))
	Z = aM
	aa = G
E:
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
h:
	H = j + 1
	goto g
s:
	j = j + 1
	goto q
u:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	f = av
	g = 0
	goto v
t:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	at = Fn5242(m, ar, as, q)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = at
	goto d
c:
	m.StepsLeft = b - 1
	aE = Fn5226(m, Q, f, q)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	k = aE
	goto D
A:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r+t))))
	V = (aA + -48) & 255
	if 9 < uint32(V) {
		d = s
		goto b
	}
	t = t + 1
	h = h*10 + V
	goto z
B:
	U = 0
	if h < U {
		d = U
		goto b
	}
	goto C
i:
	Z = X
	aa = l
	goto E
}
func Fn1490(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, u, h, n, v, k, i, c, d, w, g, o, E, F, G, H int32
	var I, J, K, L, p, q, r, s, N, O, x, y, P, Q, R, j int32
	var z, l, t, A, B, S, T, U, e, f, C int32
	D = m.G0
	u = 16
	h = D - u
	m.G0 = h
	n = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = n + v
	i = n
	c = v
	d = n
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) <= uint32(i) {
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if w != 92 {
		goto d
	}
	g = i + 1
	if uint32(k) <= uint32(g) {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch o + -110 {
	case 0:
		goto i
	case 1, 2, 3, 5, 7, 9:
		goto b
	case 4:
		goto j
	case 6:
		goto k
	case 8:
		goto l
	case 10:
		goto m
	default:
	}
	switch o + -97 {
	case 0:
		goto n
	case 1:
		goto o
	case 2, 3, 4:
		goto b
	case 5:
		goto p
	default:
	}
	if o == 92 {
		goto q
	}
b:
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = i + j
	l = z + 1
	if uint32(k) <= uint32(l) {
		goto c
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if t < 48 {
		goto c
	}
	if 55 < uint32(t) {
		goto c
	}
	if 2 < uint32(j) {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(h+12+j))) = uint8(t)
	j = j + 1
	goto r
a:
	C = 1
	i = f + C
	c = e
	d = d + C
	goto g
h:
	if c == 0 {
		goto s
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(R)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	m.G0 = h + 16
	m.StepsLeft = b
	return
d:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(w)
	e = c
	f = i
	goto a
m:
	p = i + 2
	if uint32(k) <= uint32(p) {
		goto b
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(uint32(q+-48) < 10)|base.B2i32(uint32(q|32+-97) < 6) == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(q)
	r = i + 3
	if uint32(k) <= uint32(r) {
		goto e
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(uint32(s+-48) < 10)|base.B2i32(uint32(s|32+-97) < 6) == 0 {
		goto e
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(s)
	x = -3
	y = r
t:
	m.StepsLeft = b - 1
	P = Fn7204(m, h+12, 0, 16)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(P)
	e = c + x
	f = y
	goto a
q:
	L = 92
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(L)
	e = c + -1
	f = g
	goto a
p:
	K = 12
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
	e = c + -1
	f = g
	goto a
o:
	J = 8
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(J)
	e = c + -1
	f = g
	goto a
l:
	I = 11
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(I)
	e = c + -1
	f = g
	goto a
k:
	H = 9
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	e = c + -1
	f = g
	goto a
n:
	G = 7
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(G)
	e = c + -1
	f = g
	goto a
j:
	F = 13
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	e = c + -1
	f = g
	goto a
i:
	E = 10
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	e = c + -1
	f = g
	goto a
e:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(O)
	x = -2
	y = p
	goto t
f:
	m.StepsLeft = b
	return
c:
	if j == 0 {
		goto u
	}
	A = h + 12
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(A+j))) = uint8(B)
	m.StepsLeft = b - 1
	S = Fn7204(m, A, B, 8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(S)
	e = c - j
	f = z
	goto a
u:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(U)
	e = c + -1
	f = l
	goto a
}
func Fn1497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, b, e, E, q, F, G, H, I, J, r, s, i, t, f, K int32
	var u, L, N, O, P, Q, v, w, j, x, d, R, y, z, S, T int32
	var U, V, W, X, k, l, n, Y, Z, aa, g, h, A, B, C, ab int32
	var o, p, ac, ad int32
	D = m.G0
	b = D - 64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch E + -6 {
	case 0:
		r = 0
		s = e
		goto b
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	if q&65280 == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
g:
	m.StepsLeft = c - 1
	H = Fn3454(m, b+32, b+60, 1)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto h
	}
	i = b + 32
	t = 0
i:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch K + -6 {
	case 0:
		v = 0
		w = f
		goto c
	case 1:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	if u&65280 == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
k:
	m.StepsLeft = c - 1
	O = Fn3454(m, b+16, b+56, 2)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto l
	}
	j = b + 16
	x = 0
m:
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch R + -6 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	S = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if z&65280 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
p:
	m.StepsLeft = c - 1
	U = Fn3454(m, b, b+52, 3)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k = b
	l = W
	n = 0
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.StepsLeft = c - 1
	Fn1496(m, l0, t, Y, x, Z, n, l, 0, 1)
	a = m.M
	c = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = j
	h = k
e:
	if i != b+32 {
		o = g
		p = h
		goto r
	}
	A = i
	B = g
	C = h
s:
	m.StepsLeft = c - 1
	Fn5095(m, A)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = B
	p = C
r:
	if o != b+16 {
		goto t
	}
	m.StepsLeft = c - 1
	Fn5095(m, o)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
t:
	if p != b {
		goto u
	}
	m.StepsLeft = c - 1
	Fn5095(m, p)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
u:
	m.G0 = b + 64
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	i = l1
	t = r
	goto i
f:
	r = e
	s = 0
	goto b
h:
	m.StepsLeft = c - 1
	Fn3429(m, 1, 26, b+32)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		A = b + 32
		B = l2
		C = l3
		goto s
	}
a:
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	j = l2
	x = v
	goto m
j:
	v = f
	w = 0
	goto c
l:
	m.StepsLeft = c - 1
	Fn3429(m, 2, 26, b+16)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = b + 16
	h = l3
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	k = l3
	l = d
	n = 0
	goto d
o:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	k = l3
	l = y
	n = d
	goto d
q:
	m.StepsLeft = c - 1
	Fn3429(m, 3, 26, b)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = j
	h = b
	goto e
}
func Fn1553(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, G, c, q, r, s, H, t, I, u, v, w, J, K, l, x int32
	var y, L, N, O, n, P, Q, g, R, S, z, T, h, U, V, W int32
	var X, d, e, Y, Z, i, aa, ab, f, ac, A, B, C, D, ad, ae int32
	var o, af, k, ag, E, ah, ai, aj, j, ak, al, F, am int32
	_ = ai
	p = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = -3
	if uint32(r) < uint32(q+r) {
		goto h
	}
	s = 1
	m.StepsLeft = b - 1
	Fn3420(m, s, 2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = p
	x = s
	y = 0
i:
	m.StepsLeft = b - 1
	Fn3421(m, x, l, 0, l, y)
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
c:
	m.StepsLeft = b - 1
	N = Fn1552(m, l0+48, 1, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(n+P)+16)) = uint8(Q)
j:
	if N != -1 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if R&64 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	z = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
h:
	t = 1
	if q == t {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch I + -2 {
	case 0:
		goto l
	case 1:
		u = t
		goto d
	default:
	}
	v = 2
	w = l0 + 64
	m.StepsLeft = b - 1
	J = Fn3443(m, w, c+15, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto c
	}
	l = v
	x = 9
	y = w
	goto i
a:
	m.StepsLeft = b
	return
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(u)
	goto c
l:
	u = 0
	goto d
k:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if U != 1 {
		goto m
	}
	if h == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(h+V)+16)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(X) {
		goto o
	}
	k = d
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ag&64 != 0 {
		goto p
	}
	E = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	goto b
m:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	ai = Fn2725(m, h+16, ah)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ak&64 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	F = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
n:
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	k = af
	goto e
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	i = Fn5417(m, d, e&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab & -513
	o = i
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	k = o
	goto e
f:
	m.StepsLeft = b - 1
	f = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(A) {
		goto r
	}
	B = A
s:
	C = B + 1
	if C == 0 {
		goto t
	}
	D = 16
	base.MemoryCopy(m, f+D, d+D, C)
t:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ad&64 != 0 {
		o = f
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + -1
	o = f
	goto g
r:
	B = e
	goto s
p:
	E = 6
	goto q
}
func Fn1644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var T, e, K, L, U, V, W, X, Y, Z, aa, ab, ac, N, w, l int32
	var n, o, p, q, r, s, t, f, O, u, g, x, c, y, d, z int32
	var h, A, B, C, v, D, E, F, i, G, j, H, ad, ae, P, k int32
	var I, af, ag, Q, J, R, S int32
	T = m.G0
	e = T - 256
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	L = K + l1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = L
	if uint32(K) <= uint32(L) {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(l2)+36))
		*(*int32)(unsafe.Add(a, uint32(l2)+36)) = U + 1
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = l0
	w = int32(uint32(l1) >> 2)
	l = V
	n = W
	o = X
	p = Y
	q = Z
	r = aa
	s = ab
	t = ac
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if w == 0 {
			break
		}
		f = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			O = N + f
			if f != 64 {
				R = *(*int32)(unsafe.Add(a, uint32(O)))
				S = 16711935
				*(*int32)(unsafe.Add(a, uint32(e+f))) = base.I32_rotr(R&S, int32(8)) | base.I32_rotr(R, int32(24))&S
				f = f + 4
				continue
			}
			break
			break
		}
		u = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if u != 192 {
				k = e + u
				I = *(*int32)(unsafe.Add(a, uint32(k+56)))
				af = *(*int32)(unsafe.Add(a, uint32(k+36)))
				ag = *(*int32)(unsafe.Add(a, uint32(k)))
				Q = 4
				J = *(*int32)(unsafe.Add(a, uint32(k+Q)))
				*(*int32)(unsafe.Add(a, uint32(k+64))) = base.I32_rotl(I, int32(15)) ^ base.I32_rotl(I, int32(13)) ^ int32(uint32(I)>>10) + af + ag + (base.I32_rotl(J, int32(25)) ^ base.I32_rotl(J, int32(14)) ^ int32(uint32(J)>>3))
				u = u + Q
				continue
			}
			break
			break
		}
		x = 0
		y = p
		z = t
		A = n
		C = l
		D = o
		F = q
		G = r
		H = s
		g = x
		c = y
		d = z
		h = A
		B = C
		v = D
		E = F
		i = G
		j = H
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if g == 256 {
				break
			}
			ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
			ae = *(*int32)(unsafe.Add(a, uint32(e+g)))
			P = (v^h)&c ^ h + B + (base.I32_rotl(c, int32(26)) ^ base.I32_rotl(c, int32(21)) ^ base.I32_rotl(c, int32(7))) + ad + ae
			x = g + 4
			y = P + E
			z = base.I32_rotl(d, int32(30)) ^ base.I32_rotl(d, int32(19)) ^ base.I32_rotl(d, int32(10)) + (j&i ^ d&(j^i)) + P
			A = v
			C = h
			D = c
			F = i
			G = j
			H = d
			g = x
			c = y
			d = z
			h = A
			B = C
			v = D
			E = F
			i = G
			j = H
			continue
			break
		}
		N = O
		w = w + -16
		l = B + l
		n = h + n
		o = v + o
		p = c + p
		q = E + q
		r = i + r
		s = j + s
		t = d + t
		continue
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	m.G0 = e + 256
	m.StepsLeft = b
	return
}
func Fn1694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var W, aK, c, e, l, u, X, aL, aM, F, aN, aO, aP, i, aQ, Y int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, Z, a0, a1, a2, a3, aa, a4 int32
	var n, v, a5, G, ab, a6, w, a7, ac, a8, a9, ba, ad, f, bb, x int32
	var bc, y, bd, z, be, H, o, ae, af, ag, ah, I, ai, aj, ak, J int32
	var al, am, bf, r, A, an, g, K, s, h, ao, j, bg, bh, bi, bj int32
	var bk, bl, bm, bn, p, bo, ap, L, bp, aq, N, bq, ar, O, br, as int32
	var P, bs, at, Q, bt, au, av, bu, R, aw, bv, ax, ay, B, bw, S int32
	var bx, by, az, k, bz, C, bA, D, bB, E, bC, T, q, aA, aB, aC int32
	var aD, U, aE, aF, aG, V, aH, aI, bD, t, aJ, bE, bF, bG, bH, d int32
	_ = a9
	W = 0
	aK = m.G0
	c = aK - 48
	m.G0 = c
	e = W
	l = W
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l&1 == 0 {
		goto h
	}
	u = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	X = Fn2936(m, l0)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if X == -1 {
		d = e
		goto b
	}
	if X == 255 {
		goto s
	}
	u = u + 1
	goto r
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return d
t:
	d = e
	goto b
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	F = Fn2936(m, l0)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	switch F + -192 {
	case 0, 1, 2, 3, 5, 6, 7, 9, 10, 11, 13, 14, 15:
		goto u
	case 4, 8, 12, 16, 17, 18, 19, 20, 21, 22, 23, 24, 27, 28, 29, 30, 31, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62:
		goto v
	case 25, 26:
		d = e
		goto b
	case 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47:
		goto w
	case 63:
		goto h
	default:
	}
	if F == -1 {
		d = e
		goto b
	}
v:
	m.StepsLeft = a - 1
	aO = Fn1703(m, l0)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		l = 1
		goto c
	}
	d = e
	goto b
s:
	if u == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = u
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8442613, c+16)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM == 0 {
		goto h
	}
a:
	m.StepsLeft = a
	return 0
w:
	if l1 == 0 {
		goto x
	}
	m.StepsLeft = a - 1
	aa = Fn1704(m, l0)
	b = m.M
	a = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if uint32(aa) < 2 {
		d = e
		goto b
	}
	n = aa + -2
	m.StepsLeft = a - 1
	v = Fn5415(m, n)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	G = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ab = Fn2930(m, l0, v, n-G)
	b = m.M
	a = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	w = ab + G
	a7 = *(*int32)(unsafe.Add(b, uint32(l0)+116))
	if uint32(a7) <= uint32(ab) {
		goto j
	}
	if w == n {
		goto j
	}
	ac = 0
z:
	if ac == n {
		goto A
	}
	m.StepsLeft = a - 1
	Fn5416(m, v)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = e
	goto b
u:
	if e != 0 {
		goto B
	}
	m.StepsLeft = a - 1
	i = Fn5424(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn1704(m, l0)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aS = Fn2936(m, l0)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = aS
	m.StepsLeft = a - 1
	aU = Fn1704(m, l0)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i)+4)) = aU
	m.StepsLeft = a - 1
	aW = Fn1704(m, l0)
	b = m.M
	a = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i))) = aW
	m.StepsLeft = a - 1
	aY = Fn2936(m, l0)
	b = m.M
	a = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i)+20)) = aY
	if l1 == 0 {
		d = i
		goto b
	}
	if uint32(Y) < 8 {
		d = i
		goto b
	}
	Z = 1
	m.StepsLeft = a - 1
	a0 = Fn2944(m, l0, Y+-8, Z)
	b = m.M
	a = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		e = i
		l = Z
		goto c
	}
	d = i
	goto b
B:
	m.StepsLeft = a - 1
	a2 = Fn1703(m, l0)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		l = 1
		goto c
	}
	d = e
	goto b
x:
	m.StepsLeft = a - 1
	bG = Fn1703(m, l0)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		l = 1
		goto c
	}
	goto t
C:
	ac = w
	goto z
j:
	if uint32(w) < uint32(n) {
		G = w
		goto y
	}
	goto C
A:
	*(*int32)(unsafe.Add(b, uint32(c))) = F + -224
	m.StepsLeft = a - 1
	a9 = Fn536(m, c+32, 16, 8512609, c)
	b = m.M
	a = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = c + 32
	if f&3 == 0 {
		o = f
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if bb != 0 {
		goto D
	}
	A = f - f
E:
	an = 0
	g = 5381
	K = an
	s = an
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = f + K
	ao = A + s
	if uint32(ao) < 8 {
		goto G
	}
	j = 33
	bg = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	bh = int32(*(*int8)(unsafe.Add(b, uint32(h+1))))
	bi = int32(*(*int8)(unsafe.Add(b, uint32(h+2))))
	bj = int32(*(*int8)(unsafe.Add(b, uint32(h+3))))
	bk = int32(*(*int8)(unsafe.Add(b, uint32(h+4))))
	bl = int32(*(*int8)(unsafe.Add(b, uint32(h+5))))
	bm = int32(*(*int8)(unsafe.Add(b, uint32(h+6))))
	bn = int32(*(*int8)(unsafe.Add(b, uint32(h+7))))
	g = (((((((g*j+bg)*j+bh)*j+bi)*j+bj)*j+bk)*j+bl)*j+bm)*j + bn
	K = K + 8
	s = s + -8
	goto F
k:
	m.StepsLeft = a - 1
	Fn5416(m, v)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	l = 1
	goto c
e:
	A = r - f
	goto E
d:
	ae = o + -5
	af = o + -4
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = 4
	ah = ae + ag
	I = af + ag
	ai = *(*int32)(unsafe.Add(b, uint32(I)))
	aj = -2139062144
	if (16843008-ai|ai)&aj == aj {
		ae = ah
		af = I
		goto H
	}
	ak = ah
	J = I
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = 1
	am = ak + al
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bf != 0 {
		ak = am
		J = J + al
		goto I
	}
	r = am
	goto e
D:
	x = c + 33
	if x&3 == 0 {
		o = x
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if bc == 0 {
		r = x
		goto e
	}
	y = c + 34
	if y&3 == 0 {
		o = y
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if bd == 0 {
		r = y
		goto e
	}
	z = c + 35
	if z&3 == 0 {
		o = z
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if be == 0 {
		r = z
		goto e
	}
	H = c + 36
	if H&3 != 0 {
		r = H
		goto e
	}
	o = H
	goto d
J:
	if az != 0 {
		goto k
	}
	k = c + 32
	if k&3 == 0 {
		q = k
		goto f
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if bz != 0 {
		goto K
	}
	aJ = k - k
L:
	m.StepsLeft = a - 1
	Fn3482(m, l1, k, aJ, v, n)
	b = m.M
	a = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto k
G:
	p = f - s
	switch ao {
	default:
		R = g
	case 1:
		goto M
	case 2:
		at = g
		Q = p
		goto l
	case 3:
		goto N
	case 4:
		ar = g
		O = p
		goto m
	case 5:
		goto O
	case 6:
		ap = g
		L = p
		goto n
	case 7:
		goto P
	}
Q:
	aw = *(*int32)(unsafe.Add(b, uint32(ad)+16))
	bv = *(*int32)(unsafe.Add(b, uint32(ad)+12))
	ax = aw + (bv|R)<<2
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = *(*int32)(unsafe.Add(b, uint32(ax)))
	if ay != -1 {
		goto S
	}
	az = 0
T:
	goto J
o:
	bu = int32(*(*int8)(unsafe.Add(b, uint32(av))))
	R = au*33 + bu
	goto Q
l:
	bt = int32(*(*int8)(unsafe.Add(b, uint32(Q))))
	au = at*33 + bt
	av = Q + 1
	goto o
p:
	bs = int32(*(*int8)(unsafe.Add(b, uint32(P))))
	at = as*33 + bs
	Q = P + 1
	goto l
m:
	br = int32(*(*int8)(unsafe.Add(b, uint32(O))))
	as = ar*33 + br
	P = O + 1
	goto p
q:
	bq = int32(*(*int8)(unsafe.Add(b, uint32(N))))
	ar = aq*33 + bq
	O = N + 1
	goto m
n:
	bp = int32(*(*int8)(unsafe.Add(b, uint32(L))))
	aq = ap*33 + bp
	N = L + 1
	goto q
P:
	bo = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	ap = g*33 + bo
	L = f - s + 1
	goto n
M:
	au = g
	av = p
	goto o
N:
	as = g
	P = p
	goto p
O:
	aq = g
	N = p
	goto q
S:
	B = aw + ay
	bw = *(*int32)(unsafe.Add(b, uint32(B)+16))
	if bw != R|-2147483648 {
		goto i
	}
	S = *(*int32)(unsafe.Add(b, uint32(B)+20))
	if S == 0 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(b, uint32(S)+12))
	if bx != A {
		goto i
	}
	m.StepsLeft = a - 1
	by = Fn7207(m, S+16, f, A)
	b = m.M
	a = m.StepsLeft
	if by == 0 {
		az = B
		goto T
	}
i:
	ax = B + 12
	goto R
g:
	aJ = t - k
	goto L
f:
	aA = q + -5
	aB = q + -4
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = 4
	aD = aA + aC
	U = aB + aC
	aE = *(*int32)(unsafe.Add(b, uint32(U)))
	aF = -2139062144
	if (16843008-aE|aE)&aF == aF {
		aA = aD
		aB = U
		goto U
	}
	aG = aD
	V = U
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = 1
	aI = aG + aH
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if bD != 0 {
		aG = aI
		V = V + aH
		goto V
	}
	t = aI
	goto g
K:
	C = c + 33
	if C&3 == 0 {
		q = C
		goto f
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bA == 0 {
		t = C
		goto g
	}
	D = c + 34
	if D&3 == 0 {
		q = D
		goto f
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bB == 0 {
		t = D
		goto g
	}
	E = c + 35
	if E&3 == 0 {
		q = E
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if bC == 0 {
		t = E
		goto g
	}
	T = c + 36
	if T&3 != 0 {
		t = T
		goto g
	}
	q = T
	goto f
}
func Fn1696(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Y, h, Z, aa, t, u, ab, v, ac, ad, i, ae, af, ag, ah int32
	var q, w, x, y, j, ai, z, aj, ak, r, k, e, f, c, A, al int32
	var B, am, C, D, E, an, F, ao, ap, G, H, I, aq, J, ar, K int32
	var L, N, as, O, at, P, Q, R, au, S, T, U, V, av, W, g int32
	var X, l, n, aw, s, o, ax, ay, d int32
	p = 0
	Y = m.G0
	h = Y - 16
	m.G0 = h
	m.StepsLeft = b - 1
	Z = Fn2930(m, l0, h+12, 4)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 4 {
		d = p
		goto b
	}
	if l1 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	u = 16711935
	v = base.I32_rotr(t&u, int32(8)) | base.I32_rotr(t, int32(24))&u
h:
	m.StepsLeft = b - 1
	ac = Fn2944(m, l0, v+-8, 1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		d = p
		goto b
	}
	m.StepsLeft = b - 1
	i = Fn5388(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn2930(m, l0, i, 2)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 2 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, i)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = p
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
g:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	v = ab
	goto h
i:
	q = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.B2i32(l1 == q)))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.B2i32(l1 != q)))))
	y = (w<<8 | x) * 12
	m.StepsLeft = b - 1
	j = Fn5417(m, i, y+6)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	z = y + 4
	m.StepsLeft = b - 1
	aj = Fn2930(m, l0, j+2, z)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != z {
		goto j
	}
	r = 0
	k = r
	e = r
	f = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w*3072+x*12 == k {
		goto l
	}
	c = j + k
	if l1 != 0 {
		goto m
	}
	A = 3
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+A))))
	if l1 != 0 {
		goto o
	}
	B = 2
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
	C = c + 4
	D = c + 5
	if l1 != 0 {
		goto q
	}
	E = D
r:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if l1 != 0 {
		goto s
	}
	F = C
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch (an<<8|ao)&65535 + -1 {
	case 0, 5:
		goto u
	default:
		l = e
		n = f
	case 2:
		goto v
	case 3:
		goto w
	case 7:
		goto x
	case 8:
		goto y
	}
d:
	k = k + 12
	e = l
	f = n
	goto k
j:
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = q
	goto b
l:
	m.StepsLeft = b - 1
	Fn5416(m, j)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	s = 0
	if e == s {
		d = s
		goto b
	}
	if f == 0 {
		d = s
		goto b
	}
	m.StepsLeft = b - 1
	o = Fn5424(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	d = o
	goto b
m:
	A = 2
	goto n
o:
	B = 3
	goto p
c:
	X = (al<<8 | am) & 65535
	switch X + -256 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	switch X + -40962 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		l = e
		n = f
		goto d
	}
y:
	T = c + 10
	if l1 == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = 16711935
	W = base.I32_rotr(U&V, int32(8)) | base.I32_rotr(U, int32(24))&V
A:
	g = W
	goto c
w:
	P = c + 10
	if l1 == 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = 16711935
	S = base.I32_rotr(Q&R, int32(8)) | base.I32_rotr(Q, int32(24))&R
C:
	g = S
	goto c
x:
	K = c + 10
	L = c + 11
	if l1 != 0 {
		goto D
	}
	N = L
E:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if l1 != 0 {
		goto F
	}
	O = K
G:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	g = base.I32_extend16_s(as<<8 | at)
	goto c
v:
	G = c + 10
	H = c + 11
	if l1 != 0 {
		goto H
	}
	I = H
I:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if l1 != 0 {
		goto J
	}
	J = G
K:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	g = aq<<8 | ar
	goto c
u:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	g = ap
	goto c
q:
	E = C
	goto r
s:
	F = D
	goto t
H:
	I = G
	goto I
J:
	J = H
	goto K
D:
	N = K
	goto E
F:
	O = L
	goto G
B:
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	S = au
	goto C
z:
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	W = av
	goto A
f:
	l = e
	n = g
	goto d
e:
	l = g
	n = f
	goto d
}
func Fn1735(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ai, c, q, C, D, aj, E, r, ak, F, al, am, an, d, ao int32
	var G, e, ap, i, aq, j, ar, k, as, s, f, H, I, J, K, t int32
	var L, N, O, u, P, Q, at, g, R, S, v, w, au, av, T, aw int32
	var ax, U, V, W, X, l, n, o, p, ay, h, az, Y, aA, aB, aC int32
	var Z, aa, ab, ac, ad, x, aD, aE, y, ae, af, ag, ah, aF, aG, aH int32
	var aI, aJ, aK, z, A, aL, aM, aN, aO, aP, aQ int32
	_, _ = aE, aN
	B = 0
	ai = m.G0
	c = ai - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = -4
	if uint32(C) < uint32(q+C) {
		goto h
	}
	D = 1
	m.StepsLeft = b - 1
	Fn3420(m, D, 3)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = 0
	l = E
	n = B
	o = D
	p = E
f:
	m.StepsLeft = b - 1
	Fn3421(m, o, n, 0, l, p)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	if S != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3436(m, 1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
h:
	r = l0 + 48
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak != 6 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	d = F
k:
	if d != 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, 12))
	S = ao
m:
	v = 0
	if q == 1 {
		h = v
		goto e
	}
	w = l0 + 64
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if au != 4 {
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
o:
	U = 3
	if q != U {
		h = v
		goto e
	}
	V = l0 + 80
	W = 9
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if X != W {
		goto p
	}
	h = V
	goto e
a:
	m.StepsLeft = b
	return
g:
	l = 16
	n = 1
	o = 9
	p = r
	goto f
j:
	m.StepsLeft = b - 1
	al = Fn3453(m, r, c+12, 1)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = an
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = d + 16
	if e&3 == 0 {
		f = e
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ap != 0 {
		goto q
	}
	R = e - e
r:
	if G == R {
		S = G
		goto m
	}
	goto g
d:
	R = g - e
	goto r
c:
	H = f + -5
	I = f + -4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = 4
	K = H + J
	t = I + J
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = t
		goto s
	}
	O = K
	u = t
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 1
	Q = O + P
	at = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if at != 0 {
		O = Q
		u = u + P
		goto t
	}
	g = Q
	goto d
q:
	i = d + 17
	if i&3 == 0 {
		f = i
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aq == 0 {
		g = i
		goto d
	}
	j = d + 18
	if j&3 == 0 {
		f = j
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ar == 0 {
		g = j
		goto d
	}
	k = d + 19
	if k&3 == 0 {
		f = k
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if as == 0 {
		g = k
		goto d
	}
	s = d + 20
	if s&3 != 0 {
		g = s
		goto d
	}
	f = s
	goto c
n:
	T = 2
	m.StepsLeft = b - 1
	aw = Fn3446(m, w, c+8, T)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto o
	}
	l = 0
	n = T
	o = 9
	p = w
	goto f
p:
	if X == 1 {
		h = v
		goto e
	}
	l = 15
	n = U
	o = W
	p = V
	goto f
i:
	Y = 0
	if h == Y {
		Z = Y
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	aB = Fn4848(m, h, 8398149, aA)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Z = aB
u:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab == 2 {
		goto v
	}
	ac = 480
w:
	if ab != 0 {
		goto x
	}
	ad = 481
y:
	m.StepsLeft = b - 1
	x = Fn2981(m, d+16, c+12, aa, Z, ad)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if -1 < x {
		goto z
	}
	aE = 0
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	if ae != 0 {
		ag = ae
		goto A
	}
	af = 28034768
	*(*int32)(unsafe.Add(a, _consts[10])) = af
	ag = af
A:
	if 76 < uint32(y) {
		goto B
	}
	ah = y
C:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[11]))))
	aG = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	m.StepsLeft = b - 1
	aH = Fn7088(m, aF+10414028, aG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8434754, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	m.StepsLeft = b - 1
	aJ = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aJ
	z = x
	A = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto E
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+A)))
	m.StepsLeft = b - 1
	aN = Fn3492(m, l1, aM)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	z = z + -1
	A = A + 4
	goto D
v:
	ac = aa
	goto w
x:
	ad = ac
	goto y
B:
	ah = 0
	goto C
E:
	if x == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn5416(m, aP)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, e, t, u, H, ae, v, o, af, I, J, ag, ah, ai, c, K int32
	var aj, f, ak, p, al, q, am, r, an, w, g, L, N, O, P, x int32
	var Q, R, S, y, T, U, ao, j, V, W, X, d, Y, Z, z, ap int32
	var aq, ar, A, as, at, aa, au, h, i, av, aw, ax, ay, az, ab, aA int32
	var aB, s, aC, k, aD, aE, aF, l, aG, aH, aI, ac, aJ, aK, B, C int32
	var n, aL, aM, aN, aO, D, E, F, G, aP int32
	_ = aM
	ad = m.G0
	e = ad - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto i
	}
	u = 3
j:
	if uint32(t+-1) < uint32(u) {
		goto k
	}
	H = 1
	m.StepsLeft = b - 1
	Fn3420(m, H, u)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = 0
	D = H
	E = v
	F = v
	G = v
f:
	m.StepsLeft = b - 1
	Fn3421(m, D, G, 0, F, E)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
k:
	o = l0 + 48
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af != 6 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	c = I
m:
	if c == 0 {
		goto g
	}
	K = 16
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = c + K
	if f&3 == 0 {
		g = f
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ak != 0 {
		goto n
	}
	V = f - f
o:
	if aj == V {
		goto g
	}
	D = 9
	E = o
	F = K
	G = 1
	goto f
i:
	u = 2
	goto j
a:
	m.StepsLeft = b
	return
l:
	J = 1
	m.StepsLeft = b - 1
	ag = Fn3453(m, o, e+12, J)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		D = 9
		E = o
		F = 16
		G = J
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = ai
	goto m
g:
	W = 0
	if l2 == W {
		goto p
	}
	d = 0
	Y = 2
	Z = 48
q:
	if uint32(t) < uint32(Y) {
		z = W
		goto r
	}
	z = l0 + Z + 16
r:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap == 0 {
		goto h
	}
	if d != 0 {
		goto s
	}
	ac = z
t:
	m.StepsLeft = b - 1
	aJ = Fn1737(m, l2, c+16, 0, l1)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	B = aJ
	C = ac
u:
	if C == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(C)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if aL == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aM = Fn3545(m, n, B)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
d:
	V = j - f
	goto o
c:
	L = g + -5
	N = g + -4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 4
	P = L + O
	x = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = x
		goto w
	}
	S = P
	y = x
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	U = S + T
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ao != 0 {
		S = U
		y = y + T
		goto x
	}
	j = U
	goto d
n:
	p = c + 17
	if p&3 == 0 {
		g = p
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if al == 0 {
		j = p
		goto d
	}
	q = c + 18
	if q&3 == 0 {
		g = q
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if am == 0 {
		j = q
		goto d
	}
	r = c + 19
	if r&3 == 0 {
		g = r
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if an == 0 {
		j = r
		goto d
	}
	w = c + 20
	if w&3 != 0 {
		j = w
		goto d
	}
	g = w
	goto c
s:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if as != 7 {
		goto y
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if at != 10 {
		h = A
		i = d
		goto z
	}
	aa = A + 8
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	h = au
	i = aa
z:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(av) < 2 {
		l = i
		goto e
	}
	m.StepsLeft = b - 1
	aw = Fn5221(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ay&64 != 0 {
		l = i
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = az + -1
	l = i
e:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	aH = Fn1737(m, 2, aG+16, l, l1)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	B = aH
	C = z
	goto u
h:
	m.StepsLeft = b - 1
	Fn3436(m, 1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
A:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq != 0 {
		ac = 0
		goto t
	}
	goto h
p:
	if t == 1 {
		goto A
	}
	X = 64
	d = l0 + X
	Y = 3
	Z = X
	goto q
y:
	m.StepsLeft = b - 1
	ab = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aB != 10 {
		k = d
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aC != 0 {
		goto C
	}
	k = s + 8
B:
	m.StepsLeft = b - 1
	Fn5096(m, k)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	l = k
	goto e
C:
	m.StepsLeft = b - 1
	aE = Fn3551(m, s, ab)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == -1 {
		goto b
	}
	l = s + 8
	goto e
v:
	m.StepsLeft = b - 1
	Fn5096(m, n+8)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = B
	goto b
}
func Fn1745(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, h, t, E, F, c, G, H, u, v, k, e, d, o, i int32
	var w, x, I, J, p, q, r, K, y, f, z, L, N, O, A, P int32
	var Q, R, S, l, T, U, j, V, B, C, W, X, n, s int32
	D = m.G0
	g = D - 32
	m.G0 = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(h) <= uint32(t+-3) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	m.StepsLeft = b - 1
	Fn5355(m, 8421892, g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	s = F
c:
	m.G0 = g + 32
	m.StepsLeft = b
	return s
g:
	m.StepsLeft = b - 1
	c = Fn5419(m, 4, h, 24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 39
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	v = 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h<<(uint(v)%32) | v
	k = c + 16
	e = u
	d = 1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) <= uint32(e) {
		goto i
	}
	o = l0 + 16 + e
	m.StepsLeft = b - 1
	i = Fn7141(m, 0, o, h-e)
	a = m.M
	b = m.StepsLeft
	if i < 0 {
		q = e
		r = d
		goto d
	}
	if uint32(i) < 2 {
		goto j
	}
	if i == 0 {
		goto k
	}
	base.MemoryCopy(m, k+d, o, i)
k:
	q = e + i + -1
	r = i + d
d:
	e = q + 1
	d = r
	goto h
a:
	m.StepsLeft = b
	return 0
i:
	K = 39
	*(*uint16)(unsafe.Add(a, uint32(k+d))) = uint16(K)
	y = 1
	f = d + y
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(f) <= uint32(z+y) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	m.StepsLeft = b - 1
	Fn5355(m, 8421835, g+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	A = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	s = Q
	goto c
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if w != 39 {
		p = d
		goto m
	}
	x = k + d
	I = 23591
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(I)
	J = 39
	*(*uint8)(unsafe.Add(a, uint32(x+2))) = uint8(J)
	p = d + 3
m:
	*(*uint8)(unsafe.Add(a, uint32(k+p))) = uint8(w)
	q = e
	r = p + 1
	goto d
l:
	if 4097 <= uint64(base.I64_extend_i32_u(h)<<2|3-base.I64_extend_i32_u(f)) {
		goto n
	}
	n = c
b:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	s = n
	goto c
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != 1 {
		goto f
	}
	m.StepsLeft = b - 1
	l = Fn5417(m, c, f&-8+24)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = U & -513
	n = l
	goto b
f:
	m.StepsLeft = b - 1
	j = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	B = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	C = d + 2
	if C == B {
		goto o
	}
	base.MemoryCopy(m, j+16, k, C)
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 != 0 {
		n = j
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = X + -1
	n = j
	goto b
}
func Fn1943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, f, J, o, r, K, L, s, N, O, P, t, u, Q, v int32
	var n, p, R, S, w, T, x, y, z, h, U, V, W, A, X, B int32
	var q, d, Y, e, Z, aa, i, ab, ac, g, ad, C, D, E, F, ae int32
	var af, j, k, l, ag, G, H, ah int32
	I = m.G0
	c = I - 16
	m.G0 = c
	m.StepsLeft = b - 1
	f = Fn1928(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if o == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if r == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if K != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if L == 0 {
		goto g
	}
f:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	s = 1
	m.StepsLeft = b - 1
	Fn5447(m, c+8, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = 91
	*(*uint8)(unsafe.Add(a, uint32(O+16))) = uint8(P)
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = u
	Q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = Q - v
	p = n + u
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(p) < uint32(R) {
		x = s
		y = t
		goto h
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+8, p)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = T
	y = w
h:
	if n == 0 {
		goto i
	}
	base.MemoryCopy(m, y+x+16, v, n)
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	h = n + 2
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(h) < uint32(U) {
		A = z
		goto j
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+8, h)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = W
j:
	X = 93
	*(*uint8)(unsafe.Add(a, uint32(A+h+15))) = uint8(X)
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(B+h)+16)) = uint8(q)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == q {
		j = q
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(Y) {
		goto k
	}
	j = d
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	goto d
a:
	m.StepsLeft = b
	return 0
g:
	k = r - o
	m.StepsLeft = b - 1
	l = Fn5415(m, k&-8+24)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	H = l + 16
	if k == G {
		goto l
	}
	base.MemoryCopy(m, H, o, k)
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(H+k))) = uint8(ah)
	goto d
k:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z&64 != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	i = Fn5417(m, d, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac & -513
	j = i
	goto b
e:
	m.StepsLeft = b - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(e) < uint32(C) {
		goto m
	}
	D = C
n:
	E = D + 1
	if E == 0 {
		goto o
	}
	F = 16
	base.MemoryCopy(m, g+F, d+F, E)
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		j = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af + -1
	j = g
	goto b
m:
	D = e
	goto n
}
func Fn1947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, c, e, N, O, P, v, Q, R, S, o, w, T, U, V, x int32
	var y, f, p, j, q, W, d, X, g, Y, Z, k, aa, ab, h, ac int32
	var z, A, B, C, ad, ae, af, i, ag, D, l, E, r, ah, s, ai int32
	var F, aj, G, t, H, u, I, ak, n, al, am, an, J, ao, K, ap int32
	var aq, ar int32
	L = m.G0
	c = L - 16
	m.G0 = c
	m.StepsLeft = b - 1
	e = Fn1928(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if O == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if P != 0 {
		goto c
	}
	if e != 0 {
		goto i
	}
	w = 0
j:
	if w != 0 {
		goto c
	}
	y = 0
k:
	f = y
	p = e + 48
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	if j != 0 {
		goto l
	}
	if f == 0 {
		goto m
	}
	q = 0
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(f+W)+16)) = uint8(q)
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == q {
		i = q
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(g) < uint32(X) {
		goto n
	}
	i = d
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
h:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if ap == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
	goto e
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn5447(m, c+8, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = 47
	*(*uint8)(unsafe.Add(a, uint32(U+16))) = uint8(V)
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 1
	y = x
	goto k
i:
	v = 1
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Q != 0 {
		o = v
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if R != 0 {
		o = v
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+28))
	o = base.B2i32(S != 0)
f:
	w = o
	goto j
l:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	l = ag - D
	if f == 0 {
		s = l
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = E + l
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(r) < uint32(ah) {
		G = f
		t = r
		H = E
		goto q
	}
	s = r
p:
	m.StepsLeft = b - 1
	Fn5447(m, c+8, s)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = F
	t = s
	H = aj
q:
	if l == 0 {
		goto r
	}
	base.MemoryCopy(m, G+H+16, D, l)
r:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	I = j + 8
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ak == 0 {
		f = u
		p = I
		goto d
	}
	n = t + 1
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(n) < uint32(al) {
		J = u
		goto s
	}
	m.StepsLeft = b - 1
	Fn5447(m, c+8, n)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = an
s:
	ao = 47
	*(*uint8)(unsafe.Add(a, uint32(J+n+15))) = uint8(ao)
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = n
	f = K
	p = I
	goto d
m:
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	i = af
	goto b
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Y&64 != 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z != 1 {
		goto g
	}
	m.StepsLeft = b - 1
	k = Fn5417(m, d, g&-8+24)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ab & -513
	i = k
	goto b
g:
	m.StepsLeft = b - 1
	h = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(g) < uint32(z) {
		goto t
	}
	A = z
u:
	B = A + 1
	if B == 0 {
		goto v
	}
	C = 16
	base.MemoryCopy(m, h+C, d+C, B)
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ad&64 != 0 {
		i = h
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + -1
	i = h
	goto b
t:
	A = g
	goto u
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
	goto e
}
func Fn2157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, i, l, v, J, ab, ac, K, ad, ae, af, ag, ah, L, ai, f int32
	var N, O, n, w, x, y, g, P, z, aj, A, o, p, Q, B, C int32
	var ak, R, q, S, D, E, al, T, F, am, U, d, V, W, j, h int32
	var k, an, c, r, s, ao, X, Y, Z, t, aa, G, H, ap, u, I int32
	e = l0 + 40
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if i == 0 {
		goto j
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if v == 0 {
		goto k
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(J)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(J)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if ab != 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = ac
	S = i
	D = l
	E = v
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if 245 < uint32((al+-58)&255) {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(D)
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(T)
d:
	m.StepsLeft = b
	return 2097151
b:
	m.StepsLeft = b
	return I
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	F = 255
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	U = S&F*12600 + D&F*1260 + E&F*10 + am
	d = U + -1687218
	V = 2097151
	if 1237575 < uint32(d) {
		u = V
		goto c
	}
	if uint32(U+-1726637) < 149581 {
		u = V
		goto c
	}
	if d == 7457 {
		u = 59335
		goto c
	}
	W = 0
	j = 207
	h = W
	k = W
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(j) {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[14])))
	X = h
	Y = an
p:
	G = Y
	H = X
e:
	ap = *(*int32)(unsafe.Add(a, uint32(H<<3)+uint32(_consts[15])))
	u = ap + d - G
c:
	I = u
	goto b
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(R)
	m.StepsLeft = b
	return 3145727
g:
	Q = 1
	B = p + Q
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 129 < uint32((C+Q)&255) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(o)
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ak)
	goto d
h:
	x = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	g = base.I32_extend8_s(y)
	if 245 < uint32((y+-58)&255) {
		goto r
	}
	if g < -1 {
		goto s
	}
	if 62 < uint32((g+-64)&255) {
		goto t
	}
s:
	if uint32(g) < 127 {
		goto u
	}
	P = -260
v:
	z = *(*int32)(unsafe.Add(a, uint32(10607632+n&255*760+P+y<<2)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	if z != 2097151 {
		I = z
		goto b
	}
t:
	if g < 0 {
		I = 2097151
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj + -1
	m.StepsLeft = b
	return 2097151
i:
	if base.I32_extend8_s(f) < 0 {
		goto w
	}
	m.StepsLeft = b
	return f & 255
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	f = ai
	goto i
k:
	if l == 0 {
		goto x
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(K)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(K)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = i
	o = l
	p = ad
	goto g
l:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(v)
	m.StepsLeft = b
	return l
x:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if af == 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = i
		w = ag
		goto h
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(ah)
	f = i
	goto i
w:
	N = f & 255
	if N == 128 {
		m.StepsLeft = b
		return 8364
	}
	if N == 255 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O != l2 {
		n = f
		w = O
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	m.StepsLeft = b
	return 3145727
r:
	if x == l2 {
		goto y
	}
	A = n
	o = g
	p = x
	goto g
u:
	P = -256
	goto v
y:
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(g)
	R = n
	goto f
q:
	if B != l2 {
		q = B
		S = A
		D = o
		E = C
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(o)
	R = A
	goto f
z:
	G = aa
	H = t
	goto e
A:
	Z = 0
	t = c + -1
	if t == Z {
		j = Z
		h = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t<<3)+uint32(_consts[14])))
	if uint32(d) < uint32(aa) {
		j = t
		h = c
		goto a
	}
	goto z
o:
	c = int32(uint32(j-k)>>1) + k
	r = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[14])))
	if uint32(d) <= uint32(r) {
		goto B
	}
	s = c + 1
	if uint32(j) <= uint32(s) {
		h = c
		k = s
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s<<3)+uint32(_consts[14])))
	if uint32(ao) <= uint32(d) {
		h = c
		k = s
		goto a
	}
	G = r
	H = c
	goto e
B:
	if uint32(d) < uint32(r) {
		goto A
	}
	X = c
	Y = r
	goto p
}
func Fn2221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var af, c, s, t, ag, ah, E, u, o, F, v, w, d, p, x, G int32
	var H, I, J, K, ai, y, e, q, f, g, L, N, h, O, i, j int32
	var k, P, l, aj, Q, ak, z, R, S, T, U, V, al, am, W, an int32
	var A, X, ao, Y, Z, ap, B, aq, n, C, ar, as, aa, ab, ac, ad int32
	var at, au, r, ae, av, aw, D int32
	_ = av
	af = m.G0
	c = af - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	s = l2 - l3
	t = l0 + s<<2
	ag = base.B2i32(uint32(l1) <= uint32(t))
	if uint32(l1) <= uint32(t) {
		ac = l3
		ad = s
		goto d
	}
	if uint32(l2) <= uint32(l3) {
		E = l2
		goto g
	}
	ah = 45
	*(*uint8)(unsafe.Add(b, uint32(l2))) = uint8(ah)
	E = l2 + 1
g:
	u = E
	o = t
	F = 72
	v = 128
	w = 0
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(o) {
		goto i
	}
	d = -1
	p = l0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(p) {
		goto k
	}
	x = *(*int32)(unsafe.Add(b, uint32(p)))
	if uint32(x) < uint32(d) {
		goto l
	}
	G = d
m:
	if uint32(x) < uint32(v) {
		goto n
	}
	H = G
o:
	d = H
	p = p + 4
	goto j
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return D
e:
	D = 2
	goto b
c:
	ae = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if ae == l5 {
		D = r
		goto b
	}
	m.StepsLeft = a - 1
	av = Fn1961(m, ae)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	D = r
	goto b
d:
	m.StepsLeft = a - 1
	at = m.T0[l6].(func(*base.Module, int32, int32, int32, int32) int32)(m, ac, ad, l7, ag)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	r = at
	goto c
i:
	ab = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ac = ab
	ad = u - ab
	goto d
k:
	I = 13
	J = d - v
	K = (o-l0)>>2 + 1
	ai = base.I32_div_u_s(w^-1, K)
	if uint32(ai) < uint32(J) {
		r = I
		goto c
	}
	y = u
	e = l0
	q = o
	f = F
	g = J*K + w
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(e) {
		goto p
	}
	L = *(*int32)(unsafe.Add(b, uint32(e)))
	if uint32(d) <= uint32(L) {
		h = g
		goto q
	}
	N = g + 1
	if N == 0 {
		r = I
		goto c
	}
	h = N
q:
	O = e + 4
	if L != d {
		e = O
		g = h
		goto f
	}
	i = y
	j = h
	k = 36
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) < uint32(f+26) {
		goto s
	}
	P = 26
t:
	if uint32(f) < uint32(k) {
		goto u
	}
	l = 1
v:
	if uint32(j) < uint32(l) {
		goto w
	}
	aj = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if uint32(i) < uint32(aj) {
		z = i
		goto x
	}
	m.StepsLeft = a - 1
	Q = Fn2220(m, c+12, c+8, l5)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if Q == 0 {
		goto e
	}
	z = Q
x:
	R = j - l
	S = 36 - l
	T = base.I32_div_u_s(R, S)
	U = R - T*S + l
	if uint32(U) < 26 {
		goto y
	}
	V = 0
z:
	al = U + V + 22
	*(*uint8)(unsafe.Add(b, uint32(z))) = uint8(al)
	i = z + 1
	j = T
	k = k + 36
	goto r
l:
	G = x
	goto m
n:
	H = d
	goto o
p:
	aa = 1
	u = y
	o = q
	F = f
	v = d + aa
	w = g + aa
	goto h
w:
	am = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if uint32(i) < uint32(am) {
		A = i
		goto A
	}
	m.StepsLeft = a - 1
	W = Fn2220(m, c+12, c+8, l5)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if W == 0 {
		goto e
	}
	A = W
A:
	if uint32(j) < 26 {
		goto B
	}
	X = 0
C:
	ao = j + X + 22
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(ao)
	Y = 1
	Z = (q - l0) >> 2
	if base.B2i32(Z == s) == 0 {
		goto D
	}
	ap = base.I32_div_u_s(h, int32(700))
	B = ap
E:
	aq = base.I32_div_u_s(B, Z+Y)
	n = aq + B
	C = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(n) < 456 {
		goto G
	}
	ar = base.I32_div_u_s(n, int32(35))
	n = ar
	C = C + 36
	goto F
s:
	P = 0 - f + k
	goto t
u:
	l = P
	goto v
a:
	m.StepsLeft = a
	return 0
y:
	V = 75
	goto z
B:
	X = 75
	goto C
H:
	y = A + Y
	e = O
	q = q + 4
	f = C + as
	g = 0
	goto f
D:
	B = int32(uint32(h) >> 1)
	goto E
G:
	as = base.I32_div_u_s(n*36&65532, (n+38)&65535)
	goto H
}
func Fn2233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aa, b, B, f, n, g, e, ab, d, C, h, o, ac, D, E, ad int32
	var ae, F, af, ag, s, ah, ai, p, k, j, G, H, i, t, I, u int32
	var aj, ak, J, al, am, an, ao, ap, aq, ar, as, at, q, au, av, r int32
	var aw, K, ax, L, N, ay, az, O, P, aA, Q, R, S, aB, T, aC int32
	var aD, U, V, v, l, w, aE, aF, W, aG, X, aH, aI, x, Y, Z int32
	var y, z, aJ, A int32
	_, _ = ac, au
	aa = m.G0
	b = aa - 16416
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = b + 16384
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = l1
	if l6 != 0 {
		goto j
	}
	B = 0
k:
	f = int32(int64(l1) + int64(l2<<(uint(B)%32)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = b
	n = l1
	g = b
	e = b
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(n) {
		goto m
	}
	if l6 == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = n + 4
	r = ab
o:
	m.StepsLeft = c - 1
	aw = Fn2213(m, r)
	a = m.M
	c = m.StepsLeft
	K = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+2)))
	if K != 0 {
		goto p
	}
	L = 2
q:
	N = L & 255
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch N&255 + -1 {
	case 0:
		goto s
	default:
	case 2:
		y = g
		z = e
		goto h
	case 3:
		goto t
	}
u:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if uint32(aG) <= uint32(g) {
		goto v
	}
	x = g
	Y = e
w:
	Z = x + 4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Z
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	y = Z
	z = Y
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	n = aJ
	g = y
	e = z
	goto l
j:
	B = 2
	goto k
e:
	m.G0 = b + 16416
	m.StepsLeft = c
	return A
x:
	A = 2
	goto e
f:
	if e == b {
		A = q
		goto e
	}
	m.StepsLeft = c - 1
	au = Fn1961(m, e)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	A = q
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = l3
	G = 2
	H = e + (g-e)>>(uint(G)%32)<<(uint(G)%32)
	i = e
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(H) <= uint32(i) {
		goto b
	}
	t = i + 4
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	u = Fn2205(m, I)
	a = m.M
	c = m.StepsLeft
	if u == 9953488 {
		goto y
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if aj&ak != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if uint32(J) < uint32(al) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(J)
	i = t
	goto g
n:
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	C = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	h = C & 255
	if C < 0 {
		goto z
	}
	o = 1
	ac = base.B2i32(f-d < o)
	if f-d < o {
		goto A
	}
	D = d + o
B:
	if f-d < o {
		goto C
	}
	E = h
D:
	k = D
	j = E
c:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = k
	if uint32(j) <= 1114111 {
		r = j
		goto o
	}
	q = 12
	goto f
z:
	if h&224 != 192 {
		goto E
	}
	if f-d < 2 {
		p = f
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	k = d + 2
	j = h<<6&1984 | ad&127
	goto c
A:
	D = f
	goto B
C:
	E = 2097151
	goto D
d:
	k = p
	j = 2097151
	goto c
E:
	if h&240 != 224 {
		goto F
	}
	if f-d < 3 {
		p = f
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	F = 127
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	k = d + 3
	j = ae&F<<6 | h<<12&61440 | af&F
	goto c
F:
	if h&248 != 240 {
		goto G
	}
	if f-d < 4 {
		p = f
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	s = 127
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	k = d + 4
	j = ag&s<<12 | h<<18&1835008 | ah&s<<6 | ai&s
	goto c
G:
	p = d + 1
	goto d
H:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	m.StepsLeft = c - 1
	as = Fn2234(m, e, (ar-e)>>2, b+16388)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	q = as
	goto f
I:
	if base.B2i32(uint32(i) < uint32(H)) == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = -1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	m.StepsLeft = c - 1
	ap = Fn2212(m, l0, e, (ao-e)>>2, 563, b+16388, 1)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = ap
	goto f
b:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(an)
	goto I
y:
	if 11171 < uint32(I+-44032) {
		i = t
		goto g
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	if am&36 == 0 {
		i = t
		goto g
	}
	goto b
a:
	m.StepsLeft = c
	return 0
p:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[23]))))
	L = ax
	goto q
i:
	goto x
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = l
	y = l
	z = V
	goto h
s:
	if l5&32 != 0 {
		N = 4
		goto r
	}
	goto u
t:
	m.StepsLeft = c - 1
	ay = Fn2213(m, r)
	a = m.M
	c = m.StepsLeft
	az = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+2)))
	O = az << 2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[24]))))
	if P == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = P
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(O)+uint32(_consts[26]))))
	R = aA<<2 + 10038176
L:
	S = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if uint32(g+S<<2) <= uint32(aB) {
		U = g
		V = e
		goto M
	}
	m.StepsLeft = c - 1
	T = Fn2231(m, e, b, b+16408, b+16404, S)
	a = m.M
	c = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if T == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	U = aD
	V = T
M:
	v = 0
	l = U
	w = R
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if uint32(aE) <= uint32(v) {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	W = 4
	v = v + 1
	l = l + W
	w = w + W
	goto N
K:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Q
	R = Q
	goto L
v:
	m.StepsLeft = c - 1
	X = Fn2231(m, e, b, b+16408, b+16404, 1)
	a = m.M
	c = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if X == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	x = aI
	Y = X
	goto w
}
func Fn2297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, d, S, T, r, U, s, V, W, t, X, u, Y, Z, v, aa int32
	var ab, w, ac, ad, ae, x, af, y, ag, z, ah, ai, aj, ak, h, al int32
	var A, am, g, B, e, i, an, j, ao, ap, k, l, n, aq, C, D int32
	var ar, as, at, E, au, av, F, aw, ax, ay, G, az, aA, H, aB, aC int32
	var aD, I, aE, aF, J, aG, aH, aI, K, aJ, c int32
	var f, o, aK, L, N, p, aL, O, q, P, Q int64
	R = m.G0
	d = R - 128
	m.G0 = d
	S = *(*int32)(unsafe.Add(b, uint32(l1)))
	T = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	r = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, S, T, l3)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if r != 0 {
		c = r
		goto b
	}
	m.StepsLeft = a - 1
	s = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, 8550484, 1, l3)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if s != 0 {
		c = s
		goto b
	}
	W = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if W == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	t = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, 8556313, 2, l3)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if t != 0 {
		c = t
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if u != 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if Y == 0 {
		goto i
	}
h:
	Z = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	v = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, Z, u, l3)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if v != 0 {
		c = v
		goto b
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if ab == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	w = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, 8550484, 1, l3)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if w != 0 {
		c = w
		goto b
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	ae = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	m.StepsLeft = a - 1
	x = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, ad, ae, l3)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if x != 0 {
		c = x
		goto b
	}
j:
	m.StepsLeft = a - 1
	y = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, 8534202, 1, l3)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto b
	}
i:
	z = l1 + 12
	if l0 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	ah = Fn2298(m, l0, z, l2, l3)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = ah
l:
	if h != 0 {
		c = h
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+50)))
	if al != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	A = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, 8550484, 1, l3)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if A != 0 {
		c = A
		goto b
	}
	f = int64(*(*uint16)(unsafe.Add(b, uint32(l1)+48)))
	g = 128
	if f == 0 {
		goto m
	}
	B = base.I32_wrap_i64(int64(uint64(f) >> 63))
	o = f
	e = B
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto o
	}
	aK = base.I64_div_s(o, int64(10))
	o = aK
	e = e + 1
	goto n
b:
	m.G0 = d + 128
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	ax = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	ay = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	m.StepsLeft = a - 1
	G = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, ax, ay, l3)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if G != 0 {
		c = G
		goto b
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	if aA == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	H = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, 8534644, 1, l3)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if H != 0 {
		c = H
		goto b
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	aD = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	m.StepsLeft = a - 1
	I = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, aC, aD, l3)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if I != 0 {
		c = I
		goto b
	}
p:
	if l4 != 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l1)+76))
	if aF == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	J = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, 8564989, 1, l3)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if J != 0 {
		c = J
		goto b
	}
	aH = *(*int32)(unsafe.Add(b, uint32(l1)+76))
	aI = *(*int32)(unsafe.Add(b, uint32(l1)+80))
	m.StepsLeft = a - 1
	K = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, aH, aI, l3)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if K != 0 {
		c = K
		goto b
	}
d:
	c = 0
	goto b
g:
	as = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+64)))
	if as != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if uint32(at) < 2 {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	au = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if au != 47 {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(E)+1)))
	if av != 47 {
		goto c
	}
	m.StepsLeft = a - 1
	F = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, 8558060, 2, l3)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if F != 0 {
		c = F
		goto b
	}
	goto c
k:
	m.StepsLeft = a - 1
	aj = Fn2299(m, z, l2, l3)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = aj
	goto l
q:
	m.StepsLeft = a - 1
	D = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, d, C, l3)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	c = D
	goto b
e:
	goto q
f:
	if -1 < f {
		goto r
	}
	ao = 45
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(ao)
r:
	ap = 0
	*(*uint8)(unsafe.Add(b, uint32(d+j))) = uint8(ap)
	if uint32(g) < uint32(e) {
		goto s
	}
	k = e
t:
	q = O
	l = B - k
	n = d + k + -1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		C = j
		goto e
	}
	P = 10
	Q = base.I64_div_u_s(q, P)
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(q-Q*P))+uint32(_consts[27]))))
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(aq)
	q = Q
	l = l + 1
	n = n + -1
	goto u
m:
	an = 48
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(an)
	C = 1
	goto e
o:
	L = f >> 63
	N = f ^ L - L
	if !(uint32(g) < uint32(e)) {
		O = N
		j = e
		goto f
	}
	p = N
	i = g
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == i {
		O = p
		j = g
		goto f
	}
	aL = base.I64_div_u_s(p, int64(10))
	p = aL
	i = i + 1
	goto v
s:
	k = g
	goto t
}
func Fn2437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, z, c, d, A, l, n, s, B, t, C, o, D, E, u, F int32
	var G, H, I, J, e, K, L, N, O, h, P, Q, v, R, S, T int32
	var U, V, w, W, x, X, Y, p, Z, f, i, aa, ab, ac, ad, ae int32
	var j, af, ag, q, k, ah, y, ai, aj, ak, r int32
	_, _, _, _, _, _ = D, F, R, X, ad, aj
	g = 0
	z = m.G0
	c = z - 624
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+620)) = g
	m.StepsLeft = a - 1
	d = Fn2428(m, l0, l1, g, l4, g, c+620, g, g)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	if l3&8 == 0 {
		goto d
	}
	s = 8430553
g:
	*(*int32)(unsafe.Add(b, uint32(c))) = l1
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, s, c)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	t = *(*int32)(unsafe.Add(b, uint32(c)+620))
	if t == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn2348(m, t)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	o = 0
	if d == o {
		r = o
		goto e
	}
	m.StepsLeft = a - 1
	D = Fn2924(m, d, 3)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = o
e:
	m.G0 = c + 624
	m.StepsLeft = a
	return r
i:
	u = n + 16
	if l3&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = u
	m.StepsLeft = a - 1
	F = Fn2942(m, d, 8581101, c+16)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn2429(m, d, c+96)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	y = H
k:
	m.StepsLeft = a - 1
	Fn2348(m, l)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aj = Fn2924(m, d, 3)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = base.B2i32(uint32(y+-200) < 100)
	goto e
f:
	l = *(*int32)(unsafe.Add(b, uint32(c)+620))
	n = *(*int32)(unsafe.Add(b, uint32(l)+20))
	if n != 0 {
		goto i
	}
	if l3&8 == 0 {
		goto d
	}
	s = 8431282
	goto g
a:
	m.StepsLeft = a
	return 0
j:
	J = *(*int32)(unsafe.Add(b, uint32(n)+12))
	m.StepsLeft = a - 1
	e = Fn5426(m, u, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(l)+20))
	N = *(*int32)(unsafe.Add(b, uint32(L)+12))
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	O = Fn7221(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	h = Fn7208(m, e, 47, O+1)
	b = m.M
	a = m.StepsLeft
	if h != 0 {
		goto m
	}
	w = e
n:
	W = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if W != 0 {
		goto o
	}
	x = 8556314
p:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = x
	m.StepsLeft = a - 1
	X = Fn2942(m, d, 8581101, c+64)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn2429(m, d, c+96)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if 99 < uint32(p+-200) {
		k = p
		goto b
	}
	f = w
	i = p
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == e+N {
		k = i
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if aa != 0 {
		q = i
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(f+1))))
	if ab == 0 {
		q = i
		goto c
	}
	ac = 47
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(ac)
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = e
	m.StepsLeft = a - 1
	ad = Fn2942(m, d, 8581101, c+48)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn2429(m, d, c+96)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 4294967195 < uint32(j+-300) {
		q = j
		goto c
	}
	if l3&8 == 0 {
		k = j
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = c + 96
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8435481, c+32)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = j
b:
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = k
	goto k
r:
	V = 47
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(V)
	w = h
	goto n
m:
	P = 0
	*(*uint8)(unsafe.Add(b, uint32(h))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if Q != 0 {
		goto s
	}
	v = 8556314
t:
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = v
	m.StepsLeft = a - 1
	R = Fn2942(m, d, 8581083, c+80)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn2429(m, d, c+96)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 99 < uint32(T+-200) {
		goto l
	}
	goto r
s:
	v = e
	goto t
o:
	x = e
	goto p
c:
	f = f + 1
	i = q
	goto q
}
func Fn2446(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, c, ap, C, aq, s, t, ar, D, as, at, au, d, av, e, aw int32
	var j, ax, k, ay, l, az, u, f, E, F, G, H, v, I, J, K int32
	var w, L, N, aA, h, O, n, aB, aC, P, aD, aE, Q, R, S, T int32
	var U, V, W, aF, aG, i, X, o, aH, Y, x, g, y, z, p, A int32
	var aI, aJ, Z, aa, ab, ac, q, r, aK, aL, aM, ad, ae, aN, aO, af int32
	var B, ag, ah, aP, aQ, ai, aR, aS, aT, aU, aj, ak, al, am, an, aV int32
	var aW, aX, aY int32
	_ = aU
	ao = m.G0
	c = ao - 32
	m.G0 = c
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap == 2 {
		goto j
	}
	C = 2
	m.StepsLeft = b - 1
	Fn3420(m, C, C)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = 0
	T = 1
	U = s
	V = s
	W = s
k:
	m.StepsLeft = b - 1
	Fn3421(m, T, U, 0, V, W)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	i = d + 16
	X = 0
	m.StepsLeft = b - 1
	o = Fn2961(m, i, X, X)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if o != 11157616 {
		goto l
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if Y == 0 {
		ac = i
		goto m
	}
	x = 8556297
	g = i
	y = 6
	z = Y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = z & 255
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A == 0 {
		q = g
		r = p
		goto f
	}
	if y == 0 {
		q = g
		r = p
		goto f
	}
	if z&255 == A {
		goto o
	}
	m.StepsLeft = b - 1
	aI = Fn7086(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aJ = Fn7086(m, A)
	a = m.M
	b = m.StepsLeft
	if aI != aJ {
		q = g
		r = p
		goto f
	}
o:
	Z = 1
	aa = g + Z
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ab != 0 {
		x = x + Z
		g = aa
		y = y + -1
		z = ab
		goto n
	}
	ac = aa
m:
	q = ac
	r = 0
f:
	m.StepsLeft = b - 1
	aK = Fn7086(m, r)
	a = m.M
	b = m.StepsLeft
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	m.StepsLeft = b - 1
	aM = Fn7086(m, aL)
	a = m.M
	b = m.StepsLeft
	if aK-aM == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ad == 0 {
		goto p
	}
	ae = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad + ae
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8430283, c+ae)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aG
	goto e
j:
	t = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ar != 6 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	d = D
s:
	if d == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = d + 16
	if e&3 == 0 {
		f = e
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aw != 0 {
		goto t
	}
	O = e - e
u:
	if av == O {
		goto h
	}
v:
	Q = 1
	R = 16
	S = t
w:
	T = 9
	U = Q
	V = R
	W = S
	goto k
a:
	m.StepsLeft = b
	return
h:
	n = l0 + 64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aB + -4 {
	case 0:
		goto x
	default:
	case 2:
		goto q
	}
	P = 2
	m.StepsLeft = b - 1
	aD = Fn3455(m, n, c+28, c+24, P)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto e
	}
	Q = P
	R = 28
	S = n
	goto w
r:
	m.StepsLeft = b - 1
	as = Fn3453(m, t, c+28, 1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = au
	goto s
d:
	O = h - e
	goto u
c:
	E = f + -5
	F = f + -4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	H = E + G
	v = F + G
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = v
		goto y
	}
	K = H
	w = v
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	N = K + L
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aA != 0 {
		K = N
		w = w + L
		goto z
	}
	h = N
	goto d
t:
	j = d + 17
	if j&3 == 0 {
		f = j
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ax == 0 {
		h = j
		goto d
	}
	k = d + 18
	if k&3 == 0 {
		f = k
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ay == 0 {
		h = k
		goto d
	}
	l = d + 19
	if l&3 == 0 {
		f = l
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if az == 0 {
		h = l
		goto d
	}
	u = d + 20
	if u&3 != 0 {
		h = u
		goto d
	}
	f = u
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	goto e
p:
	m.StepsLeft = b - 1
	aS = Fn2813(m, i)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	ai = 0
	m.StepsLeft = b - 1
	Fn6840(m, ai, 2, 8462524, ai)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	af = *(*int32)(unsafe.Add(a, uint32(aO)+40))
	if af == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if B != 0 {
		goto B
	}
	ag = 5
C:
	if B != 0 {
		goto D
	}
	ah = c + 24
E:
	m.StepsLeft = b - 1
	aP = m.T0[af].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, i, ag, ah, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
l:
	if o == 0 {
		goto i
	}
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	ag = 4
	goto C
D:
	ah = B + 16
	goto E
A:
	*(*int32)(unsafe.Add(a, _consts[9])) = 52
	aU = 0
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	if ak != 0 {
		am = ak
		goto G
	}
	al = 28034768
	*(*int32)(unsafe.Add(a, _consts[10])) = al
	am = al
G:
	if 76 < uint32(aj) {
		goto H
	}
	an = aj
I:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[11]))))
	aW = *(*int32)(unsafe.Add(a, uint32(am)+20))
	m.StepsLeft = b - 1
	aX = Fn7088(m, aV+10414028, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	an = 0
	goto I
}
func Fn2449(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, c, ap, C, aq, s, t, ar, D, as, at, au, d, av, e, aw int32
	var j, ax, k, ay, l, az, u, f, E, F, G, H, v, I, J, K int32
	var w, L, N, aA, h, O, n, aB, aC, P, aD, aE, Q, R, S, T int32
	var U, V, W, aF, aG, i, X, o, aH, Y, x, g, y, z, p, A int32
	var aI, aJ, Z, aa, ab, ac, q, r, aK, aL, aM, ad, ae, aN, aO, af int32
	var B, ag, ah, aP, aQ, ai, aR, aS, aT, aU, aj, ak, al, am, an, aV int32
	var aW, aX, aY int32
	_ = aU
	ao = m.G0
	c = ao - 32
	m.G0 = c
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap == 2 {
		goto j
	}
	C = 2
	m.StepsLeft = b - 1
	Fn3420(m, C, C)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = 0
	T = 1
	U = s
	V = s
	W = s
k:
	m.StepsLeft = b - 1
	Fn3421(m, T, U, 0, V, W)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	i = d + 16
	X = 0
	m.StepsLeft = b - 1
	o = Fn2961(m, i, X, X)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if o != 11157616 {
		goto l
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if Y == 0 {
		ac = i
		goto m
	}
	x = 8556297
	g = i
	y = 6
	z = Y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = z & 255
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A == 0 {
		q = g
		r = p
		goto f
	}
	if y == 0 {
		q = g
		r = p
		goto f
	}
	if z&255 == A {
		goto o
	}
	m.StepsLeft = b - 1
	aI = Fn7086(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aJ = Fn7086(m, A)
	a = m.M
	b = m.StepsLeft
	if aI != aJ {
		q = g
		r = p
		goto f
	}
o:
	Z = 1
	aa = g + Z
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ab != 0 {
		x = x + Z
		g = aa
		y = y + -1
		z = ab
		goto n
	}
	ac = aa
m:
	q = ac
	r = 0
f:
	m.StepsLeft = b - 1
	aK = Fn7086(m, r)
	a = m.M
	b = m.StepsLeft
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	m.StepsLeft = b - 1
	aM = Fn7086(m, aL)
	a = m.M
	b = m.StepsLeft
	if aK-aM == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ad == 0 {
		goto p
	}
	ae = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ad + ae
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8430257, c+ae)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aG
	goto e
j:
	t = l0 + 48
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ar != 6 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	d = D
s:
	if d == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = d + 16
	if e&3 == 0 {
		f = e
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aw != 0 {
		goto t
	}
	O = e - e
u:
	if av == O {
		goto h
	}
v:
	Q = 1
	R = 16
	S = t
w:
	T = 9
	U = Q
	V = R
	W = S
	goto k
a:
	m.StepsLeft = b
	return
h:
	n = l0 + 64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aB + -4 {
	case 0:
		goto x
	default:
	case 2:
		goto q
	}
	P = 2
	m.StepsLeft = b - 1
	aD = Fn3455(m, n, c+28, c+24, P)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto e
	}
	Q = P
	R = 28
	S = n
	goto w
r:
	m.StepsLeft = b - 1
	as = Fn3453(m, t, c+28, 1)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto v
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = au
	goto s
d:
	O = h - e
	goto u
c:
	E = f + -5
	F = f + -4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	H = E + G
	v = F + G
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = v
		goto y
	}
	K = H
	w = v
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	N = K + L
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aA != 0 {
		K = N
		w = w + L
		goto z
	}
	h = N
	goto d
t:
	j = d + 17
	if j&3 == 0 {
		f = j
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ax == 0 {
		h = j
		goto d
	}
	k = d + 18
	if k&3 == 0 {
		f = k
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ay == 0 {
		h = k
		goto d
	}
	l = d + 19
	if l&3 == 0 {
		f = l
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if az == 0 {
		h = l
		goto d
	}
	u = d + 20
	if u&3 != 0 {
		h = u
		goto d
	}
	f = u
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	goto e
p:
	m.StepsLeft = b - 1
	aS = Fn2813(m, i)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	ai = 0
	m.StepsLeft = b - 1
	Fn6840(m, ai, 2, 8462570, ai)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	af = *(*int32)(unsafe.Add(a, uint32(aO)+40))
	if af == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if B != 0 {
		goto B
	}
	ag = 3
C:
	if B != 0 {
		goto D
	}
	ah = c + 24
E:
	m.StepsLeft = b - 1
	aP = m.T0[af].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, i, ag, ah, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
l:
	if o == 0 {
		goto i
	}
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	ag = 2
	goto C
D:
	ah = B + 16
	goto E
A:
	*(*int32)(unsafe.Add(a, _consts[9])) = 52
	aU = 0
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	if ak != 0 {
		am = ak
		goto G
	}
	al = 28034768
	*(*int32)(unsafe.Add(a, _consts[10])) = al
	am = al
G:
	if 76 < uint32(aj) {
		goto H
	}
	an = aj
I:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[11]))))
	aW = *(*int32)(unsafe.Add(a, uint32(am)+20))
	m.StepsLeft = b - 1
	aX = Fn7088(m, aV+10414028, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8435481, c)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	an = 0
	goto I
}
func Fn2529(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, c, F, as, G, at, x, y, au, H, av, aw, ax, f, ay, I int32
	var g, az, r, aA, s, aB, t, aC, z, h, J, K, L, N, A, O int32
	var P, Q, B, R, S, aD, k, T, U, V, W, X, aE, d, l, aF int32
	var n, aG, Y, Z, aH, aa, aI, ab, aJ, ac, aK, aL, o, aM, ad, ae int32
	var aN, e, aO, u, aP, v, aQ, af, w, aR, C, i, ag, ah, ai, aj int32
	var D, ak, al, am, E, an, ao, aS, p, j, q, aT, ap, aq, aU int32
	ar = m.G0
	c = ar - 64
	m.G0 = c
	F = 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if as == F {
		goto k
	}
	G = 1
	m.StepsLeft = b - 1
	Fn3420(m, G, G)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	x = 0
	U = x
	V = x
	W = F
	X = x
l:
	m.StepsLeft = b - 1
	Fn3421(m, W, U, 0, V, X)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
f:
	m.G0 = c + 64
	m.StepsLeft = b
	return
g:
	l = f + 16
	if uint32(d) < 256 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 255
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8417003, c)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn5415(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	Z = n + 16
	if d == Y {
		goto n
	}
	base.MemoryCopy(m, Z, l, d)
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(Z+d))) = uint8(aH)
	goto f
k:
	y = l0 + 48
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if au != 6 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	f = H
p:
	if f != 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, 12))
	d = ay
	goto g
a:
	m.StepsLeft = b
	return
h:
	U = 1
	V = 16
	W = 9
	X = y
	goto l
o:
	m.StepsLeft = b - 1
	av = Fn3453(m, y, c+32, 1)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = ax
	goto p
q:
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = f + 16
	if g&3 == 0 {
		h = g
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if az != 0 {
		goto r
	}
	T = g - g
s:
	if I == T {
		d = I
		goto g
	}
	goto h
c:
	T = k - g
	goto s
b:
	J = h + -5
	K = h + -4
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 4
	N = J + L
	A = K + L
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	P = -2139062144
	if (16843008-O|O)&P == P {
		J = N
		K = A
		goto t
	}
	Q = N
	B = A
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
	S = Q + R
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aD != 0 {
		Q = S
		B = B + R
		goto u
	}
	k = S
	goto c
r:
	r = f + 17
	if r&3 == 0 {
		h = r
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aA == 0 {
		k = r
		goto c
	}
	s = f + 18
	if s&3 == 0 {
		h = s
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aB == 0 {
		k = s
		goto c
	}
	t = f + 19
	if t&3 == 0 {
		h = t
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aC == 0 {
		k = t
		goto c
	}
	z = f + 20
	if z&3 != 0 {
		k = z
		goto c
	}
	h = z
	goto b
m:
	m.StepsLeft = b - 1
	aa = Fn73(m, l)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aI)))
	if ab == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aJ
	m.StepsLeft = b - 1
	ac = Fn7051(m, 1, c+60, c+32, 16)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if ac != 0 {
		e = ac
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8433831, c+16)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn5415(m, d&248+24)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ae = o + 16
	if d == ad {
		goto v
	}
	base.MemoryCopy(m, ae, l, d)
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+d))) = uint8(aN)
	goto f
j:
	if e&3 == 0 {
		i = e
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aO != 0 {
		goto w
	}
	j = e - e
x:
	m.StepsLeft = b - 1
	q = Fn5415(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	aq = q + 16
	if j == ap {
		goto y
	}
	base.MemoryCopy(m, aq, e, j)
y:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+j))) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto f
i:
	e = l
	goto j
e:
	j = p - e
	goto x
d:
	ag = i + -5
	ah = i + -4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 4
	aj = ag + ai
	D = ah + ai
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	al = -2139062144
	if (16843008-ak|ak)&al == al {
		ag = aj
		ah = D
		goto z
	}
	am = aj
	E = D
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 1
	ao = am + an
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aS != 0 {
		am = ao
		E = E + an
		goto A
	}
	p = ao
	goto e
w:
	u = e + 1
	if u&3 == 0 {
		i = u
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aP == 0 {
		p = u
		goto e
	}
	v = e + 2
	if v&3 == 0 {
		i = v
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aQ == 0 {
		p = v
		goto e
	}
	af = 3
	w = e + af
	if w&af == 0 {
		i = w
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aR == 0 {
		p = w
		goto e
	}
	C = e + 4
	if C&3 != 0 {
		p = C
		goto e
	}
	i = C
	goto d
}
func Fn2539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, N, f, r, d, i, s, l, c, t, e, O, P, h, Q, R int32
	var g, S, u, T, v, w, U, V, j, n, x, y, z, A, B, W int32
	var X, C, D, E, o, Y, F, G, Z, H, I, J, p, K, aa, ab int32
	var q, ac, L int32
	k = l5
	N = m.G0
	f = N - 32
	m.G0 = f
	if uint32(l4) < uint32(l7) {
		goto g
	}
	r = l7
h:
	if l9 != 0 {
		goto i
	}
	d = l7
j:
	if uint32(d) < uint32(l3) {
		goto k
	}
	i = d
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(2147483646-s) < uint32(i) {
		goto m
	}
	l = i + s + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(t) < uint32(l) {
		goto n
	}
	n = c
o:
	if l6 != 0 {
		goto p
	}
	x = l3 - d
	if uint32(l3) < uint32(x) {
		goto q
	}
	y = x
r:
	H = l2
	I = n
	J = y
	p = d
s:
	K = p + 1
	if K == 0 {
		goto t
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, I+aa+16, H, K)
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab + p
	if l6 != 0 {
		goto b
	}
	q = J
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L + 1
	*(*uint8)(unsafe.Add(a, uint32(ac+L)+16)) = uint8(k)
	q = q + -1
	goto u
c:
	if uint32(d) < uint32(l3) {
		goto v
	}
	E = l3
w:
	o = E - l3
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + G
	*(*uint8)(unsafe.Add(a, uint32(Y+F)+16)) = uint8(k)
	o = o + G
	goto x
d:
	C = l2
	D = d
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8470839, f+16)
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
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8470839, f)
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
	r = l4
	goto h
i:
	d = r
	goto j
k:
	i = l3
	goto l
n:
	e = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) <= uint32(e) {
		goto B
	}
	if e <= -1 {
		goto z
	}
	e = e << 1
	goto A
B:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O&64 != 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	h = Fn5417(m, c, e&-8+24)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R & -513
	j = h
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	n = j
	goto o
e:
	m.StepsLeft = b - 1
	g = Fn5415(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	u = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = T + 1
	if v == u {
		goto C
	}
	w = 16
	base.MemoryCopy(m, g+w, c+w, v)
C:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&64 != 0 {
		j = g
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = V + -1
	j = g
	goto f
a:
	m.StepsLeft = b
	return
p:
	if k != 48 {
		goto d
	}
	z = 0
	if l8|base.B2i32(l10 != z) == z {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + 1
	if l8 != 0 {
		goto D
	}
	B = 43
E:
	*(*uint8)(unsafe.Add(a, uint32(n+A)+16)) = uint8(B)
	C = l2 + 1
	D = d + -1
	goto c
q:
	y = 0
	goto r
D:
	B = 45
	goto E
v:
	E = d
	goto w
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = C
	I = Z
	J = -1
	p = D
	goto s
b:
	m.G0 = f + 32
	m.StepsLeft = b
	return
}
func Fn2562(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aY, c, Y, aZ, Z, a0, C, D, a1, aa, ab, a2, a3, ac, ad, ae int32
	var af, a4, ag, E, ah, i, o, ai, a5, a6, aj, p, t, ak, g, a7 int32
	var a8, a9, al, am, an, ba, bb, bc, ao, F, ap, bd, G, aq, be, bf int32
	var bg, ar, bh, H, d, bi, u, bj, v, bk, w, bl, I, k, as, at int32
	var au, av, J, aw, ax, ay, K, az, aA, bm, q, x, aB, e, L, r int32
	var f, aC, h, bn, bo, bp, bq, br, bs, bt, bu, l, bv, aD, N, bw int32
	var aE, O, bx, aF, P, by, aG, Q, bz, aH, R, bA, aI, aJ, bB, S int32
	var aK, bC, aL, aM, y, bD, T, bE, bF, U, bG, bH, bI, j, bJ, z int32
	var bK, A, bL, B, bM, V, n, aN, aO, aP, aQ, W, aR, aS, aT, X int32
	var aU, aV, bN, s, aW, bO, bP, aX, bQ, bR int32
	_, _ = be, bQ
	aY = m.G0
	c = aY - 48
	m.G0 = c
	Y = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aZ == Y {
		goto q
	}
	Z = 1
	m.StepsLeft = b - 1
	Fn3420(m, Z, Z)
	a = m.M
	b = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	C = 0
	ac = C
	ad = Y
	ae = C
	af = C
r:
	m.StepsLeft = b - 1
	Fn3421(m, ad, ae, 0, ac, af)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
h:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	E = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = E + 16
	i = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != o {
		goto t
	}
	aj = i
u:
	p = aj
	t = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(p) {
		goto b
	}
	ak = p + 5
	if uint32(i) <= uint32(ak) {
		goto b
	}
	g = ah + p
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a7&255 != 28 {
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(g+3))))
	if -1 < al {
		goto w
	}
	am = p + 9
	if uint32(i) <= uint32(am) {
		goto b
	}
	an = 8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	ao = an
	F = am
	ap = ba<<16 | bb<<24 | bc<<(uint(an)%32)
x:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g+ao))))
	G = ap | bd
	if uint32(i) < uint32(G) {
		goto b
	}
	aq = F + G
	if uint32(i) < uint32(aq) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	m.StepsLeft = b - 1
	be = Fn536(m, c+32, 16, 8512444, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if t == 0 {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = bg
z:
	d = c + 32
	if d&3 == 0 {
		k = d
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bi != 0 {
		goto A
	}
	x = d - d
B:
	aB = 0
	e = 5381
	L = aB
	r = aB
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = d + L
	aC = x + r
	if uint32(aC) < 8 {
		goto D
	}
	h = 33
	bn = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	bo = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	bp = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	bq = int32(*(*int8)(unsafe.Add(a, uint32(f+3))))
	br = int32(*(*int8)(unsafe.Add(a, uint32(f+4))))
	bs = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	bt = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	bu = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	e = (((((((e*h+bn)*h+bo)*h+bp)*h+bq)*h+br)*h+bs)*h+bt)*h + bu
	L = L + 8
	r = r + -8
	goto C
q:
	D = l0 + 48
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a1 != 6 {
		goto E
	}
	ag = D
	goto i
a:
	m.StepsLeft = b
	return
E:
	aa = c + 32
	ab = 1
	m.StepsLeft = b - 1
	a2 = Fn3453(m, D, aa, ab)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		ag = aa
		goto i
	}
	ac = 4
	ad = 9
	ae = ab
	af = D
	goto r
t:
	ai = E + o
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if a5 != 28 {
		goto F
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+17))))
	if uint32((a6+-1)&255) < 2 {
		aj = o
		goto u
	}
F:
	o = o + 1
	goto s
b:
	if t != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto h
w:
	ao = 4
	F = ak
	ap = al << 8
	goto x
y:
	m.StepsLeft = b - 1
	ar = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ar
	H = ar
	goto z
j:
	m.StepsLeft = b - 1
	bQ = Fn3494(m, aX, ah+F, G)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	p = aq
	t = t + -1
	goto v
d:
	x = q - d
	goto B
c:
	as = k + -5
	at = k + -4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 4
	av = as + au
	J = at + au
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	ax = -2139062144
	if (16843008-aw|aw)&ax == ax {
		as = av
		at = J
		goto G
	}
	ay = av
	K = J
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 1
	aA = ay + az
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bm != 0 {
		ay = aA
		K = K + az
		goto H
	}
	q = aA
	goto d
A:
	u = c + 33
	if u&3 == 0 {
		k = u
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bj == 0 {
		q = u
		goto d
	}
	v = c + 34
	if v&3 == 0 {
		k = v
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bk == 0 {
		q = v
		goto d
	}
	w = c + 35
	if w&3 == 0 {
		k = w
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bl == 0 {
		q = w
		goto d
	}
	I = c + 36
	if I&3 != 0 {
		q = I
		goto d
	}
	k = I
	goto c
I:
	if U != 0 {
		aX = U
		goto j
	}
	m.StepsLeft = b - 1
	bG = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bG
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + 32
	if j&3 == 0 {
		n = j
		goto e
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bJ != 0 {
		goto J
	}
	aW = j - j
K:
	m.StepsLeft = b - 1
	bO = Fn5232(m, bI, j, aW, c+16)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aX = bO
	goto j
D:
	l = d - r
	switch aC {
	default:
		S = e
	case 1:
		goto L
	case 2:
		aH = e
		R = l
		goto k
	case 3:
		goto M
	case 4:
		aF = e
		P = l
		goto l
	case 5:
		goto N
	case 6:
		aD = e
		N = l
		goto m
	case 7:
		goto O
	}
P:
	aK = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aL = aK + (bC|S)<<2
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM != -1 {
		goto R
	}
	U = 0
S:
	goto I
n:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	S = aI*33 + bB
	goto P
k:
	bA = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aI = aH*33 + bA
	aJ = R + 1
	goto n
o:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aH = aG*33 + bz
	R = Q + 1
	goto k
l:
	by = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aG = aF*33 + by
	Q = P + 1
	goto o
p:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aF = aE*33 + bx
	P = O + 1
	goto l
m:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aE = aD*33 + bw
	O = N + 1
	goto p
O:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aD = e*33 + bv
	N = d - r + 1
	goto m
L:
	aI = e
	aJ = l
	goto n
M:
	aG = e
	Q = l
	goto o
N:
	aE = e
	O = l
	goto p
R:
	y = aK + aM
	bD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bD != S|-2147483648 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if T == 0 {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bE != x {
		goto g
	}
	m.StepsLeft = b - 1
	bF = Fn7207(m, T+16, d, x)
	a = m.M
	b = m.StepsLeft
	if bF == 0 {
		U = y
		goto S
	}
g:
	aL = y + 12
	goto Q
f:
	aW = s - j
	goto K
e:
	aN = n + -5
	aO = n + -4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 4
	aQ = aN + aP
	W = aO + aP
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	aS = -2139062144
	if (16843008-aR|aR)&aS == aS {
		aN = aQ
		aO = W
		goto T
	}
	aT = aQ
	X = W
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 1
	aV = aT + aU
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bN != 0 {
		aT = aV
		X = X + aU
		goto U
	}
	s = aV
	goto f
J:
	z = c + 33
	if z&3 == 0 {
		n = z
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bK == 0 {
		s = z
		goto f
	}
	A = c + 34
	if A&3 == 0 {
		n = A
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bL == 0 {
		s = A
		goto f
	}
	B = c + 35
	if B&3 == 0 {
		n = B
		goto e
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bM == 0 {
		s = B
		goto f
	}
	V = c + 36
	if V&3 != 0 {
		s = V
		goto f
	}
	n = V
	goto e
}
func Fn2566(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aY, c, aZ, S, a0, C, D, a1, T, a2, a3, a4, e, a5, g, a6 int32
	var q, a7, r, a8, s, a9, E, h, U, V, W, X, F, Y, Z, aa int32
	var G, ab, ac, ba, l, ad, H, bb, ae, bc, bd, be, f, bf, i, bg int32
	var t, bh, u, bi, v, bj, I, j, af, ag, ah, ai, J, aj, ak, al int32
	var K, am, an, bk, n, ao, ap, aq, ar, as, at, au, av, bl, bm, bn int32
	var aw, bo, ax, d, ay, bp, w, bq, x, br, y, bs, L, k, az, aA int32
	var aB, aC, N, aD, aE, aF, O, aG, aH, bt, o, z, P, Q, aI, aJ int32
	var bu, A, aK, bv, B, aL, bw, bx, by, aM, aN, bz, bA, p, bB, bC int32
	var aO, bD, bE, bF, bG, bH, aP, bI, bJ, bK, bL, bM, bN, R, aQ, aR int32
	var bO, bP, aS, bQ, aT, aU, aV, aW, aX, bR, bS, bT, bU int32
	_ = bQ
	aY = m.G0
	c = aY - 12304
	m.G0 = c
	aZ = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if aZ == 2 {
		goto l
	}
	S = 2
	m.StepsLeft = a - 1
	Fn3420(m, S, S)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	C = 0
	as = 1
	at = C
	au = C
	av = C
m:
	m.StepsLeft = a - 1
	Fn3421(m, as, au, 0, at, av)
	b = m.M
	a = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
b:
	m.G0 = c + 12304
	m.StepsLeft = a
	return
j:
	m.StepsLeft = a - 1
	bm = Fn2809(m, f+16, c+8208)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto n
	}
	aw = 0
	m.StepsLeft = a - 1
	Fn6840(m, aw, 2, 8390781, aw)
	b = m.M
	a = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
l:
	D = l0 + 48
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if a1 != 6 {
		goto o
	}
	T = *(*int32)(unsafe.Add(b, uint32(D)))
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[29]))) = T
	e = T
p:
	if e == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(e)+12))
	g = e + 16
	if g&3 == 0 {
		h = g
		goto c
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if a6 != 0 {
		goto q
	}
	ad = g - g
r:
	if a5 == ad {
		goto k
	}
s:
	ap = 9
	aq = 1
	ar = D
t:
	as = ap
	at = 16
	au = aq
	av = ar
	goto m
a:
	m.StepsLeft = a
	return
k:
	H = l0 + 64
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bb != 6 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(b, uint32(H)))
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[29]))) = ae
	f = ae
v:
	if f == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(b, uint32(f)+12))
	i = f + 16
	if i&3 == 0 {
		j = i
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if bg != 0 {
		goto w
	}
	ao = i - i
x:
	if bf == ao {
		goto j
	}
y:
	ap = 9
	aq = 2
	ar = H
	goto t
o:
	m.StepsLeft = a - 1
	a2 = Fn3453(m, D, c+8208, 1)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[29])))
	e = a4
	goto p
e:
	ad = l - g
	goto r
c:
	U = h + -5
	V = h + -4
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = 4
	X = U + W
	F = V + W
	Y = *(*int32)(unsafe.Add(b, uint32(F)))
	Z = -2139062144
	if (16843008-Y|Y)&Z == Z {
		U = X
		V = F
		goto z
	}
	aa = X
	G = F
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = 1
	ac = aa + ab
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if ba != 0 {
		aa = ac
		G = G + ab
		goto A
	}
	l = ac
	goto e
q:
	q = e + 17
	if q&3 == 0 {
		h = q
		goto c
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if a7 == 0 {
		l = q
		goto e
	}
	r = e + 18
	if r&3 == 0 {
		h = r
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if a8 == 0 {
		l = r
		goto e
	}
	s = e + 19
	if s&3 == 0 {
		h = s
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if a9 == 0 {
		l = s
		goto e
	}
	E = e + 20
	if E&3 != 0 {
		l = E
		goto e
	}
	h = E
	goto c
u:
	m.StepsLeft = a - 1
	bc = Fn3453(m, H, c+8208, 2)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto y
	}
	be = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[29])))
	f = be
	goto v
f:
	ao = n - i
	goto x
d:
	af = j + -5
	ag = j + -4
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = 4
	ai = af + ah
	J = ag + ah
	aj = *(*int32)(unsafe.Add(b, uint32(J)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = J
		goto B
	}
	al = ai
	K = J
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 1
	an = al + am
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bk != 0 {
		al = an
		K = K + am
		goto C
	}
	n = an
	goto f
w:
	t = f + 17
	if t&3 == 0 {
		j = t
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if bh == 0 {
		n = t
		goto f
	}
	u = f + 18
	if u&3 == 0 {
		j = u
		goto d
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if bi == 0 {
		n = u
		goto f
	}
	v = f + 19
	if v&3 == 0 {
		j = v
		goto d
	}
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bj == 0 {
		n = v
		goto f
	}
	I = f + 20
	if I&3 != 0 {
		n = I
		goto f
	}
	j = I
	goto d
n:
	ax = 16
	d = c + ax
	base.MemoryCopy(m, d, c+8208, int32(4096))
	ay = e + ax
	if d&3 == 0 {
		k = d
		goto g
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if bp != 0 {
		goto D
	}
	z = d - d
E:
	if z != 0 {
		goto F
	}
	p = 0
i:
	m.StepsLeft = a - 1
	bB = Fn2811(m, ay, c+4112, d, p)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto G
	}
	aO = 0
	m.StepsLeft = a - 1
	Fn6840(m, aO, 2, 8390781, aO)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
G:
	m.StepsLeft = a - 1
	bE = Fn2961(m, c+8208, 0, 64)
	b = m.M
	a = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto H
	}
	m.StepsLeft = a - 1
	bG = Fn2961(m, c+4112, 0, 64)
	b = m.M
	a = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto I
	}
H:
	aP = 0
	m.StepsLeft = a - 1
	Fn6840(m, aP, 2, 8527799, aP)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
h:
	z = o - d
	goto E
g:
	az = k + -5
	aA = k + -4
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = 4
	aC = az + aB
	N = aA + aB
	aD = *(*int32)(unsafe.Add(b, uint32(N)))
	aE = -2139062144
	if (16843008-aD|aD)&aE == aE {
		az = aC
		aA = N
		goto J
	}
	aF = aC
	O = N
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = 1
	aH = aF + aG
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if bt != 0 {
		aF = aH
		O = O + aG
		goto K
	}
	o = aH
	goto h
D:
	w = c + 17
	if w&3 == 0 {
		k = w
		goto g
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if bq == 0 {
		o = w
		goto h
	}
	x = c + 18
	if x&3 == 0 {
		k = x
		goto g
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if br == 0 {
		o = x
		goto h
	}
	y = c + 19
	if y&3 == 0 {
		k = y
		goto g
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if bs == 0 {
		o = y
		goto h
	}
	L = c + 20
	if L&3 != 0 {
		o = L
		goto h
	}
	k = L
	goto g
F:
	P = d + z
	Q = 0
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = P + -1 + Q
	if uint32(aI) < uint32(d) {
		goto M
	}
	aJ = Q + -1
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(aI))))
	if bu == 47 {
		Q = aJ
		goto L
	}
	A = aJ
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = P + A
	if uint32(aK) < uint32(d) {
		goto O
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if bv != 47 {
		goto P
	}
	B = A
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = P + B
	if uint32(aL) < uint32(d) {
		goto R
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(aL))))
	if bw != 47 {
		goto S
	}
	B = B + -1
	goto Q
M:
	bA = 47
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(bA)
	p = 1
	goto i
S:
	aM = z + B
	aN = 1
	bz = 0
	*(*uint8)(unsafe.Add(b, uint32(aM+d+aN))) = uint8(bz)
	p = aM + aN
	goto i
R:
	by = 47
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(by)
	p = 1
	goto i
O:
	bx = 46
	*(*uint16)(unsafe.Add(b, uint32(d))) = uint16(bx)
	p = 1
	goto i
P:
	A = A + -1
	goto N
I:
	m.StepsLeft = a - 1
	bJ = Fn2813(m, c+4112)
	b = m.M
	a = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		goto b
	}
	m.StepsLeft = a - 1
	bL = Fn2813(m, c+8208)
	b = m.M
	a = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
		goto b
	}
	bN = m.G0
	R = bN - 16
	m.G0 = R
	m.StepsLeft = a - 1
	aQ = Fn7001(m, c+8208, R+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	aR = -1
	if aQ != aR {
		goto T
	}
	*(*int32)(unsafe.Add(b, _consts[9])) = 44
	aS = aR
U:
	m.G0 = R + 16
	if aS != -1 {
		goto V
	}
	bQ = 0
	aT = *(*int32)(unsafe.Add(b, _consts[9]))
	aU = *(*int32)(unsafe.Add(b, _consts[10]))
	if aU != 0 {
		aW = aU
		goto W
	}
	aV = 28034768
	*(*int32)(unsafe.Add(b, _consts[10])) = aV
	aW = aV
W:
	if 76 < uint32(aT) {
		goto X
	}
	aX = aT
Y:
	bR = int32(*(*uint16)(unsafe.Add(b, uint32(aX<<1)+uint32(_consts[11]))))
	bS = *(*int32)(unsafe.Add(b, uint32(aW)+20))
	m.StepsLeft = a - 1
	bT = Fn7088(m, bR+10414028, bS)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c))) = bT
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8435481, c)
	b = m.M
	a = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
V:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
T:
	bO = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a - 1
	bP = Fn6985(m, ay, aQ, bO)
	b = m.M
	a = m.StepsLeft
	aS = bP
	goto U
X:
	aX = 0
	goto Y
}
func Fn2585(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, g, q, r, K, s, t, L, h, N, O, P, Q, R, u int32
	var v, w, x, y, d, i, S, T, z, A, B, U, V, C, j, W int32
	var X, D, Y, Z, E, F, G, k, l, n, o, aa, ab, ac, ad, e int32
	var f, ae, af, ag, ah, H, ai, aj, ak, p, al, am, I, an int32
	J = m.G0
	c = J - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = -4
	if uint32(q) < uint32(g+q) {
		goto l
	}
	r = 1
	m.StepsLeft = b - 1
	Fn3420(m, r, 3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = 0
	E = r
	F = s
	G = s
m:
	k = E
	l = 0
	n = F
	o = G
e:
	m.StepsLeft = b - 1
	Fn3421(m, k, n, 0, l, o)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+96))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e < 0 {
		goto g
	}
	if f <= e {
		goto g
	}
	m.StepsLeft = b - 1
	ae = Fn2944(m, d, f-e, 1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	H = ae
n:
	if H == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8462480, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -2 < ab {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8554492, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	goto f
d:
	if C == 0 {
		goto o
	}
	goto h
l:
	t = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L != 9 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	O = *(*int32)(unsafe.Add(a, _consts[32]))
	if N == O {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = *(*int32)(unsafe.Add(a, _consts[33]))
	if P == Q {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
p:
	u = *(*int32)(unsafe.Add(a, _consts[31]))
	if u != 0 {
		goto q
	}
	v = 14
r:
	w = 1
	if u != 0 {
		goto s
	}
	x = 9
t:
	k = x
	l = v
	n = w
	o = t
	goto e
a:
	m.StepsLeft = b
	return
i:
	y = 1
	d = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if g == y {
		goto h
	}
	i = l0 + 64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch S + -1 {
	case 0:
		z = 0
		A = y
		goto j
	default:
	case 3:
		goto u
	}
	B = 2
	m.StepsLeft = b - 1
	U = Fn3446(m, i, c+12, B)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto v
	}
	k = 9
	l = 1
	n = B
	o = i
	goto e
q:
	v = 0
	goto r
s:
	x = w
	goto t
k:
	if g != 3 {
		goto d
	}
	j = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W != 4 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	C = A
	goto k
u:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	z = T
	A = 0
	goto j
v:
	C = 0
	goto k
w:
	D = 3
	m.StepsLeft = b - 1
	Y = Fn3446(m, j, c+8, D)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
	E = 9
	F = D
	G = j
	goto m
c:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	p = Fn2948(m, d, ak, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if p == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if am&64 != 0 {
		goto y
	}
	I = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto b
g:
	if e <= f {
		goto c
	}
	m.StepsLeft = b - 1
	ag = Fn2944(m, d, f, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	H = ag
	goto n
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	goto b
y:
	I = 6
	goto z
}
func Fn2586(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, I, c, h, J, o, p, K, i, L, N, O, P, Q, q, r int32
	var s, t, u, R, v, j, S, T, U, V, W, w, x, y, X, k int32
	var Y, Z, z, A, B, aa, ab, C, l, ac, ad, D, ae, af, E, F int32
	var G, d, e, f, g, ag, H, ah, ai, aj, ak, al, am, an, ao int32
	n = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(h+-5) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	d = 1
	e = n
	f = o
	g = o
b:
	m.StepsLeft = b - 1
	Fn3421(m, d, e, 0, f, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H < 1 {
		goto f
	}
	m.StepsLeft = b - 1
	ah = Fn2944(m, v, H, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if -1 < ah {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8462480, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	goto e
d:
	if C == 0 {
		goto e
	}
	goto g
l:
	p = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K != 9 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = *(*int32)(unsafe.Add(a, _consts[32]))
	if L == N {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	P = *(*int32)(unsafe.Add(a, _consts[33]))
	if O == P {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
m:
	q = 1
	r = *(*int32)(unsafe.Add(a, _consts[31]))
	if r != 0 {
		goto n
	}
	s = 9
o:
	if r != 0 {
		goto p
	}
	t = 14
q:
	d = s
	e = q
	f = t
	g = p
	goto b
a:
	m.StepsLeft = b
	return
h:
	u = l0 + 64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R != 9 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	T = *(*int32)(unsafe.Add(a, _consts[32]))
	if S == T {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	V = *(*int32)(unsafe.Add(a, _consts[33]))
	if U == V {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3432(m, 2, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
r:
	w = *(*int32)(unsafe.Add(a, _consts[31]))
	if w != 0 {
		goto s
	}
	x = 9
t:
	if w != 0 {
		goto u
	}
	y = 14
v:
	d = x
	e = 2
	f = y
	g = u
	goto b
n:
	s = q
	goto o
p:
	t = 0
	goto q
i:
	X = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if h == 2 {
		goto g
	}
	k = l0 + 80
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch Y + -1 {
	case 0:
		z = 0
		A = 1
		goto j
	default:
	case 3:
		goto w
	}
	B = 3
	m.StepsLeft = b - 1
	aa = Fn3446(m, k, c+12, B)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto x
	}
	E = B
	F = 1
	G = k
y:
	d = 9
	e = E
	f = F
	g = G
	goto b
s:
	x = 1
	goto t
u:
	y = 0
	goto v
k:
	if h != 4 {
		goto d
	}
	l = l0 + 96
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ac != 4 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	C = A
	goto k
w:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	z = Z
	A = 0
	goto j
x:
	C = 0
	goto k
z:
	D = 4
	m.StepsLeft = b - 1
	ae = Fn3446(m, l, c+8, D)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	E = D
	F = 0
	G = l
	goto y
f:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	am = Fn2949(m, v, X, al, c+4)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	goto c
}
func Fn2641(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, e, G, al, H, am, v, w, an, I, ao, ap, J, K, L, N int32
	var aq, O, P, x, h, ar, as, c, at, Q, R, au, o, f, d, av int32
	var S, p, aw, ax, ay, az, q, y, i, z, T, A, g, B, j, U int32
	var V, W, X, r, s, Y, Z, aA, aa, aB, C, ab, D, aC, aD, t int32
	var ac, k, l, E, aE, aF, u, F, ad, ae, af, aG, aH, aI, ag, ah int32
	var aJ, aK, aL, aM, aN, aO, n, ai, aP, aj, aQ int32
	_ = ax
	ak = m.G0
	e = ak - 16
	m.G0 = e
	G = 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al == G {
		goto j
	}
	H = 1
	m.StepsLeft = b - 1
	Fn3420(m, H, H)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	v = 0
	J = v
	K = G
	L = v
	N = v
k:
	m.StepsLeft = b - 1
	Fn3421(m, K, L, 0, J, N)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	m.StepsLeft = b
	return
g:
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	x = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if x == 0 {
		goto l
	}
	h = P + 16
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ar != 61 {
		goto m
	}
l:
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8394995, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
j:
	w = l0 + 48
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if an != 6 {
		goto n
	}
	O = w
	goto g
a:
	m.StepsLeft = b
	return
n:
	I = 1
	m.StepsLeft = b - 1
	ao = Fn3453(m, w, e, I)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		O = e
		goto g
	}
	J = 4
	K = 9
	L = I
	N = w
	goto k
m:
	m.StepsLeft = b - 1
	c = Fn5427(m, h, x)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Q = 61
	m.StepsLeft = b - 1
	R = Fn7212(m, h, Q)
	a = m.M
	b = m.StepsLeft
	au = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if au == Q {
		goto o
	}
	o = 0
p:
	if o != 0 {
		goto q
	}
	f = x
r:
	m.StepsLeft = b - 1
	d = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	S = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	p = d + 16
	if f == S {
		goto s
	}
	base.MemoryCopy(m, p, h, f)
s:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(p+f))) = uint8(aw)
	m.StepsLeft = b - 1
	ax = Fn5247(m, 11247348, d)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[34]))
	q = az
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 0
	if q == y {
		C = y
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	if i == 0 {
		C = y
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != 0 {
		goto u
	}
	aa = 0
v:
	if aa != 0 {
		goto w
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	if aB == 61 {
		C = i
		goto d
	}
w:
	q = q + 4
	goto t
o:
	o = R
	goto p
q:
	f = o - h
	goto r
d:
	if o != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	ab = Fn7212(m, c, 61)
	a = m.M
	b = m.StepsLeft
	if ab == c {
		goto y
	}
	D = ab - c
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+D))))
	if aC == 0 {
		goto z
	}
y:
	*(*int32)(unsafe.Add(a, _consts[9])) = 28
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	ah = Fn5225(m, 11247348, d, e)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if ah == 0 {
		goto A
	}
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if aK&128 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aL = Fn5420(m, 12)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	n = aL
C:
	*(*int32)(unsafe.Add(a, uint32(ah))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(n))) = c
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
u:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if T != 0 {
		goto D
	}
	Y = p
	Z = 0
E:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aa = Z - aA
	goto v
D:
	A = i + 1
	g = p
	B = z + -1
	j = T
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if j&255 != U {
		r = g
		s = j
		goto e
	}
	if U == 0 {
		r = g
		s = j
		goto e
	}
	if B == 0 {
		r = g
		s = j
		goto e
	}
	V = 1
	W = g + V
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if X != 0 {
		A = A + V
		g = W
		B = B + -1
		j = X
		goto F
	}
	r = W
	s = 0
e:
	Y = r
	Z = s & 255
	goto E
G:
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai&64 != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto b
	}
	if ai&128 == 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
x:
	m.StepsLeft = b - 1
	ae = Fn7212(m, c, 61)
	a = m.M
	b = m.StepsLeft
	if ae == c {
		goto I
	}
	af = ae - c
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+af))))
	if aG != 0 {
		goto J
	}
I:
	m.StepsLeft = b - 1
	aH = Fn7042(m, c)
	a = m.M
	b = m.StepsLeft
	ag = aH
K:
	if ag != 0 {
		goto G
	}
	goto h
z:
	m.StepsLeft = b - 1
	Fn7003(m)
	a = m.M
	b = m.StepsLeft
	aD = 0
	t = *(*int32)(unsafe.Add(a, _consts[34]))
	if t == aD {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac == 0 {
		goto f
	}
	k = t
	l = ac
	E = t
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aE = Fn7223(m, c, l, D)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
	if aF != 61 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7038(m, l, 0)
	a = m.M
	b = m.StepsLeft
	u = k
M:
	F = E + 4
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if ad != 0 {
		k = u
		l = ad
		E = F
		goto L
	}
	if F == u {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
f:
	goto h
i:
	if E == k {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = l
N:
	u = k + 4
	goto M
J:
	m.StepsLeft = b - 1
	aI = Fn7040(m, c, af, 0)
	a = m.M
	b = m.StepsLeft
	ag = aI
	goto K
B:
	m.StepsLeft = b - 1
	aN = Fn5389(m)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	n = aN
	goto C
H:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var cx, c, cy, cz, aS, ag, aT, cA, cB, cC, cD, aU, ah, K, ai, aV int32
	var aW, aX, L, aY, aZ, a0, N, a1, a2, a3, a4, O, a5, e, d, f int32
	var u, cE, P, Q, aj, ak, a6, a7, a8, a9, al, v, w, x, h, i int32
	var j, R, S, ba, bb, bc, bd, be, bf, T, U, cF, cG, bg, cH, V int32
	var cI, W, cJ, bh, X, cK, am, k, bi, bj, bk, bl, an, bm, bn, bo int32
	var ao, bp, bq, cL, y, br, cM, cN, z, cO, ap, cP, aq, cQ, ar, cR int32
	var as, l, bs, bt, bu, bv, at, bw, bx, by, au, bz, bA, cS, A, av int32
	var bB, aw, bC, cT, cU, cV, ax, bD, bE, cW, cX, B, cY, cZ, ay, c0 int32
	var bF, c1, bG, c2, c3, c4, Y, c5, Z, c6, bH, aa, c7, az, n, bI int32
	var bJ, bK, bL, aA, bM, bN, bO, aB, bP, bQ, c8, C, bR, o, c9, aC int32
	var da, aD, db, aE, dc, aF, p, bS, bT, bU, bV, aG, bW, bX, bY, aH int32
	var bZ, b0, dd, D, ab, b1, de, df, dg, b2, dh, g, E, di, aI, dj int32
	var aJ, dk, aK, dl, aL, q, b3, b4, b5, b6, aM, b7, b8, b9, aN, ca int32
	var cb, dm, F, G, dn, cc, do, dp, cd, dq, r, ce, cf, aO, s, aP int32
	var H, cg, ch, ci, cj, ac, ad, ck, cl, dr, cm, cn, ds, dt, co, cp int32
	var aQ, t, aR, I, cq, cr, cs, ct, ae, af, cu, cv, du, cw, J int32
	_ = cG
	cx = m.G0
	c = cx - 16432
	m.G0 = c
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if cy != 46 {
		goto t
	}
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if cz != 0 {
		goto t
	}
	aS = c + 4112
	ag = *(*int32)(unsafe.Add(b, _consts[36]))
	if aS != 0 {
		goto z
	}
	m.StepsLeft = a - 1
	aT = Fn7217(m, ag)
	b = m.M
	a = m.StepsLeft
	if aT != 0 {
		aU = aT
		goto u
	}
	cA = 0
	*(*int32)(unsafe.Add(b, _consts[9])) = 48
	ah = cA
v:
	if ah != 0 {
		goto A
	}
t:
	K = c + 4112
	ai = 4095
	if (l0^K)&3 == 0 {
		goto B
	}
	v = K
	w = l0
	x = ai
o:
	if x == 0 {
		T = v
		U = w
		goto p
	}
	h = v
	i = w
	j = x
a:
	R = h
	S = i
	ba = j
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(bb)
	if bb == 0 {
		T = R
		U = S
		goto p
	}
	bc = 1
	bd = R + bc
	be = S + bc
	bf = ba + -1
	if bf != 0 {
		R = bd
		S = be
		ba = bf
		goto C
	}
	T = bd
	U = be
p:
	cF = 0
	*(*uint8)(unsafe.Add(b, uint32(T))) = uint8(cF)
	m.StepsLeft = a - 1
	cG = Fn7221(m, U)
	b = m.M
	a = m.StepsLeft
A:
	bg = -1
	if l1&3 == 0 {
		k = l1
		goto b
	}
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if cH != 0 {
		goto D
	}
	br = l1 - l1
E:
	if 4095 < uint32(br) {
		J = bg
		goto n
	}
	m.StepsLeft = a - 1
	cM = Fn2809(m, l1, c+12320)
	b = m.M
	a = m.StepsLeft
	cN = m.ExcPending
	if cN != 0 {
		goto q
	}
	if cM == 0 {
		J = bg
		goto n
	}
	z = c + 12320
	if z&3 == 0 {
		l = z
		goto c
	}
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[37]))))
	if cO != 0 {
		goto F
	}
	av = z - z
G:
	bB = av + 1
	if bB == 0 {
		goto H
	}
	base.MemoryCopy(m, c, c+12320, bB)
H:
	aw = 0
	bC = av
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cT = Fn269(m, c, c+12320)
	b = m.M
	a = m.StepsLeft
	cU = m.ExcPending
	if cU != 0 {
		goto q
	}
	if cT != 0 {
		bG = bC
		goto J
	}
	if aw != 0 {
		goto w
	}
	cV = m.G0
	ax = cV - 16
	m.G0 = ax
	m.StepsLeft = a - 1
	bD = Fn7001(m, c, ax+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	bE = -1
	if bD != bE {
		goto K
	}
	*(*int32)(unsafe.Add(b, _consts[9])) = 44
	B = bE
L:
	m.G0 = ax + 16
	if B == -1 {
		goto w
	}
	if B == 0 {
		goto M
	}
	base.MemoryCopy(m, c, c+8208, B)
M:
	cY = 0
	*(*uint8)(unsafe.Add(b, uint32(c+B))) = uint8(cY)
w:
	m.StepsLeft = a - 1
	cZ = Fn7221(m, c)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ay = Fn7208(m, c, 47, cZ+1)
	b = m.M
	a = m.StepsLeft
	if ay == 0 {
		goto d
	}
	c0 = 0
	*(*uint8)(unsafe.Add(b, uint32(ay))) = uint8(c0)
	bF = ay - c + 1
	c1 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if c1 != 0 {
		aw = aw + -1
		bC = bF
		goto I
	}
	bG = bF
J:
	m.StepsLeft = a - 1
	c2 = Fn2809(m, c+4112, c+8208)
	b = m.M
	a = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto q
	}
	if c2 == 0 {
		goto d
	}
	if l0&3 == 0 {
		n = l0
		goto e
	}
	c4 = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if c4 != 0 {
		goto N
	}
	bR = l0 - l0
O:
	o = c + 8208
	if o&3 == 0 {
		p = o
		goto f
	}
	c9 = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[29]))))
	if c9 != 0 {
		goto P
	}
	ab = o - o
Q:
	b1 = o + ab
	de = int32(*(*uint8)(unsafe.Add(b, uint32(l0+bR+-1))))
	if de != 47 {
		goto R
	}
	df = int32(*(*uint8)(unsafe.Add(b, uint32(b1+-1))))
	if df == 47 {
		g = ab
		goto S
	}
R:
	dg = 47
	*(*uint8)(unsafe.Add(b, uint32(b1))) = uint8(dg)
	b2 = ab + 1
	dh = 0
	*(*uint8)(unsafe.Add(b, uint32(c+8208+b2))) = uint8(dh)
	g = b2
S:
	E = c + 12320
	if E&3 == 0 {
		q = E
		goto g
	}
	di = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[37]))))
	if di != 0 {
		goto T
	}
	G = E - E
U:
	dn = int32(*(*uint8)(unsafe.Add(b, uint32(c+bG+-1))))
	if dn != 47 {
		r = G
		goto x
	}
	cc = c + 12320 + G
	do = int32(*(*uint8)(unsafe.Add(b, uint32(cc+-1))))
	if do == 47 {
		r = G
		goto x
	}
	dp = 47
	*(*uint8)(unsafe.Add(b, uint32(cc))) = uint8(dp)
	cd = G + 1
	dq = 0
	*(*uint8)(unsafe.Add(b, uint32(c+12320+cd))) = uint8(dq)
	r = cd
x:
	ce = c + 12320
	if g != 0 {
		goto V
	}
	cm = 0
W:
	if cm != 0 {
		goto X
	}
	if uint32(r) <= uint32(g) {
		goto y
	}
	cn = -1
	ds = int32(*(*uint8)(unsafe.Add(b, uint32(c+12320+g+cn))))
	if ds != 47 {
		J = cn
		goto n
	}
y:
	J = 0
n:
	m.G0 = c + 16432
	m.StepsLeft = a
	return J
u:
	ah = aU
	goto v
z:
	m.StepsLeft = a - 1
	cB = Fn7221(m, ag)
	b = m.M
	a = m.StepsLeft
	if !(uint32(cB+1) <= 4096) {
		cC = 0
		*(*int32)(unsafe.Add(b, _consts[9])) = 68
		ah = cC
		goto v
	}
	m.StepsLeft = a - 1
	cD = Fn7215(m, aS, ag)
	b = m.M
	a = m.StepsLeft
	aU = cD
	goto u
B:
	if l0&3 == 0 {
		goto Y
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[38]))) = uint8(aV)
	if aV != 0 {
		goto Z
	}
	h = K
	i = l0
	j = ai
	goto a
h:
	if u == 0 {
		T = e
		U = d
		goto p
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if cE == 0 {
		v = e
		w = d
		x = f
		goto o
	}
	if uint32(f) < 4 {
		v = e
		w = d
		x = f
		goto o
	}
	P = e
	Q = d
	aj = f
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = *(*int32)(unsafe.Add(b, uint32(Q)))
	a6 = -2139062144
	if (16843008-ak|ak)&a6 != a6 {
		h = P
		i = Q
		j = aj
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(P))) = ak
	a7 = 4
	a8 = P + a7
	a9 = Q + a7
	al = aj + -4
	if 3 < uint32(al) {
		P = a8
		Q = a9
		aj = al
		goto aa
	}
	v = a8
	w = a9
	x = al
	goto o
Y:
	e = K
	d = l0
	f = ai
	u = 1
	goto h
Z:
	aW = c + 4113
	aX = 4094
	L = l0 + 1
	if L&3 == 0 {
		e = aW
		d = L
		f = aX
		u = 1
		goto h
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[39]))) = uint8(aY)
	if aY == 0 {
		h = aW
		i = L
		j = aX
		goto a
	}
	aZ = c + 4114
	a0 = 4093
	N = l0 + 2
	if N&3 == 0 {
		e = aZ
		d = N
		f = a0
		u = 1
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[40]))) = uint8(a1)
	if a1 == 0 {
		h = aZ
		i = N
		j = a0
		goto a
	}
	a2 = 3
	a3 = c + 4115
	a4 = 4092
	O = l0 + a2
	if O&a2 == 0 {
		e = a3
		d = O
		f = a4
		u = 1
		goto h
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[41]))) = uint8(a5)
	if a5 == 0 {
		h = a3
		i = O
		j = a4
		goto a
	}
	e = c + 4116
	d = l0 + 4
	f = 4091
	u = 1
	goto h
i:
	br = y - l1
	goto E
b:
	bi = k + -5
	bj = k + -4
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = 4
	bl = bi + bk
	an = bj + bk
	bm = *(*int32)(unsafe.Add(b, uint32(an)))
	bn = -2139062144
	if (16843008-bm|bm)&bn == bn {
		bi = bl
		bj = an
		goto ab
	}
	bo = bl
	ao = an
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = 1
	bq = bo + bp
	cL = int32(*(*uint8)(unsafe.Add(b, uint32(ao))))
	if cL != 0 {
		bo = bq
		ao = ao + bp
		goto ac
	}
	y = bq
	goto i
D:
	V = l1 + 1
	if V&3 == 0 {
		k = V
		goto b
	}
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if cI == 0 {
		y = V
		goto i
	}
	W = l1 + 2
	if W&3 == 0 {
		k = W
		goto b
	}
	cJ = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if cJ == 0 {
		y = W
		goto i
	}
	bh = 3
	X = l1 + bh
	if X&bh == 0 {
		k = X
		goto b
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	if cK == 0 {
		y = X
		goto i
	}
	am = l1 + 4
	if am&3 != 0 {
		y = am
		goto i
	}
	k = am
	goto b
q:
	m.StepsLeft = a
	return 0
j:
	av = A - z
	goto G
c:
	bs = l + -5
	bt = l + -4
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = 4
	bv = bs + bu
	at = bt + bu
	bw = *(*int32)(unsafe.Add(b, uint32(at)))
	bx = -2139062144
	if (16843008-bw|bw)&bx == bx {
		bs = bv
		bt = at
		goto ad
	}
	by = bv
	au = at
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = 1
	bA = by + bz
	cS = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if cS != 0 {
		by = bA
		au = au + bz
		goto ae
	}
	A = bA
	goto j
F:
	ap = c + 12321
	if ap&3 == 0 {
		l = ap
		goto c
	}
	cP = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[42]))))
	if cP == 0 {
		A = ap
		goto j
	}
	aq = c + 12322
	if aq&3 == 0 {
		l = aq
		goto c
	}
	cQ = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[43]))))
	if cQ == 0 {
		A = aq
		goto j
	}
	ar = c + 12323
	if ar&3 == 0 {
		l = ar
		goto c
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[44]))))
	if cR == 0 {
		A = ar
		goto j
	}
	as = c + 12324
	if as&3 != 0 {
		A = as
		goto j
	}
	l = as
	goto c
d:
	J = -1
	goto n
K:
	cW = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a - 1
	cX = Fn6986(m, bD, cW, c+8208, 4095)
	b = m.M
	a = m.StepsLeft
	B = cX
	goto L
k:
	bR = C - l0
	goto O
e:
	bI = n + -5
	bJ = n + -4
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bK = 4
	bL = bI + bK
	aA = bJ + bK
	bM = *(*int32)(unsafe.Add(b, uint32(aA)))
	bN = -2139062144
	if (16843008-bM|bM)&bN == bN {
		bI = bL
		bJ = aA
		goto af
	}
	bO = bL
	aB = aA
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = 1
	bQ = bO + bP
	c8 = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if c8 != 0 {
		bO = bQ
		aB = aB + bP
		goto ag
	}
	C = bQ
	goto k
N:
	Y = l0 + 1
	if Y&3 == 0 {
		n = Y
		goto e
	}
	c5 = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if c5 == 0 {
		C = Y
		goto k
	}
	Z = l0 + 2
	if Z&3 == 0 {
		n = Z
		goto e
	}
	c6 = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if c6 == 0 {
		C = Z
		goto k
	}
	bH = 3
	aa = l0 + bH
	if aa&bH == 0 {
		n = aa
		goto e
	}
	c7 = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if c7 == 0 {
		C = aa
		goto k
	}
	az = l0 + 4
	if az&3 != 0 {
		C = az
		goto k
	}
	n = az
	goto e
l:
	ab = D - o
	goto Q
f:
	bS = p + -5
	bT = p + -4
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bU = 4
	bV = bS + bU
	aG = bT + bU
	bW = *(*int32)(unsafe.Add(b, uint32(aG)))
	bX = -2139062144
	if (16843008-bW|bW)&bX == bX {
		bS = bV
		bT = aG
		goto ah
	}
	bY = bV
	aH = aG
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bZ = 1
	b0 = bY + bZ
	dd = int32(*(*uint8)(unsafe.Add(b, uint32(aH))))
	if dd != 0 {
		bY = b0
		aH = aH + bZ
		goto ai
	}
	D = b0
	goto l
P:
	aC = c + 8209
	if aC&3 == 0 {
		p = aC
		goto f
	}
	da = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[45]))))
	if da == 0 {
		D = aC
		goto l
	}
	aD = c + 8210
	if aD&3 == 0 {
		p = aD
		goto f
	}
	db = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[46]))))
	if db == 0 {
		D = aD
		goto l
	}
	aE = c + 8211
	if aE&3 == 0 {
		p = aE
		goto f
	}
	dc = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[47]))))
	if dc == 0 {
		D = aE
		goto l
	}
	aF = c + 8212
	if aF&3 != 0 {
		D = aF
		goto l
	}
	p = aF
	goto f
m:
	G = F - E
	goto U
g:
	b3 = q + -5
	b4 = q + -4
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b5 = 4
	b6 = b3 + b5
	aM = b4 + b5
	b7 = *(*int32)(unsafe.Add(b, uint32(aM)))
	b8 = -2139062144
	if (16843008-b7|b7)&b8 == b8 {
		b3 = b6
		b4 = aM
		goto aj
	}
	b9 = b6
	aN = aM
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ca = 1
	cb = b9 + ca
	dm = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if dm != 0 {
		b9 = cb
		aN = aN + ca
		goto ak
	}
	F = cb
	goto m
T:
	aI = c + 12321
	if aI&3 == 0 {
		q = aI
		goto g
	}
	dj = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[42]))))
	if dj == 0 {
		F = aI
		goto m
	}
	aJ = c + 12322
	if aJ&3 == 0 {
		q = aJ
		goto g
	}
	dk = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[43]))))
	if dk == 0 {
		F = aJ
		goto m
	}
	aK = c + 12323
	if aK&3 == 0 {
		q = aK
		goto g
	}
	dl = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[44]))))
	if dl == 0 {
		F = aK
		goto m
	}
	aL = c + 12324
	if aL&3 != 0 {
		F = aL
		goto m
	}
	q = aL
	goto g
X:
	if g != r+1 {
		goto d
	}
	dt = int32(*(*uint8)(unsafe.Add(b, uint32(c+8208+g+-1))))
	if dt != 47 {
		goto d
	}
	co = c + 12320
	if r != 0 {
		goto al
	}
	cw = 0
am:
	if cw == 0 {
		goto y
	}
	goto d
V:
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[29]))))
	if cf != 0 {
		goto an
	}
	ck = ce
	cl = 0
ao:
	dr = int32(*(*uint8)(unsafe.Add(b, uint32(ck))))
	cm = cl - dr
	goto W
an:
	aO = c + 8209
	s = ce
	aP = g + -1
	H = cf
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if H&255 != cg {
		ac = s
		ad = H
		goto r
	}
	if cg == 0 {
		ac = s
		ad = H
		goto r
	}
	if aP == 0 {
		ac = s
		ad = H
		goto r
	}
	ch = 1
	ci = s + ch
	cj = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	if cj != 0 {
		aO = aO + ch
		s = ci
		aP = aP + -1
		H = cj
		goto ap
	}
	ac = ci
	ad = 0
r:
	ck = ac
	cl = ad & 255
	goto ao
al:
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(c)+uint32(_consts[29]))))
	if cp != 0 {
		goto aq
	}
	cu = co
	cv = 0
ar:
	du = int32(*(*uint8)(unsafe.Add(b, uint32(cu))))
	cw = cv - du
	goto am
aq:
	aQ = c + 8209
	t = co
	aR = r + -1
	I = cp
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if I&255 != cq {
		ae = t
		af = I
		goto s
	}
	if cq == 0 {
		ae = t
		af = I
		goto s
	}
	if aR == 0 {
		ae = t
		af = I
		goto s
	}
	cr = 1
	cs = t + cr
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(aQ))))
	if ct != 0 {
		aQ = aQ + cr
		t = cs
		aR = aR + -1
		I = ct
		goto as
	}
	ae = cs
	af = 0
s:
	cu = ae
	cv = af & 255
	goto ar
}
func Fn2870(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, h, aD, R, aE, C, D, aF, S, aG, aH, aI, g, aJ, j, aK int32
	var w, aL, x, aM, y, aN, E, k, T, U, V, W, F, X, Y, Z int32
	var G, aa, ab, aO, o, ac, H, aP, ad, ae, aQ, aR, I, J, K, L int32
	var aS, af, ag, d, c, aT, ah, aU, p, ai, aj, q, aV, r, ak, al int32
	var s, aW, t, am, an, ao, u, aX, ap, i, e, f, aY, z, N, aZ int32
	var aq, ar, as, O, P, A, l, n, B, at, a0, au, v, av, Q, aw int32
	var a1, a2, a3, a4, ax, ay, az, aA, aB, a5, a6, a7, a8, a9, ba int32
	_ = a4
	aC = m.G0
	h = aC - 32
	m.G0 = h
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aD == 2 {
		goto o
	}
	R = 2
	m.StepsLeft = b - 1
	Fn3420(m, R, R)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	C = 0
	I = 1
	J = C
	K = C
	L = C
i:
	m.StepsLeft = b - 1
	Fn3421(m, I, J, 0, L, K)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
j:
	m.G0 = h + 32
	m.StepsLeft = b
	return
k:
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	d = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	m.StepsLeft = b - 1
	c = Fn5426(m, ag+16, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ah = 0
	if c&3 == ah {
		goto l
	}
	if d == 0 {
		goto l
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aU != 98 {
		goto p
	}
	l = c
	n = d
c:
	B = l
	at = n
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a0 != 98 {
		goto r
	}
	v = B
s:
	if v == 0 {
		Q = d
		goto t
	}
	av = d + c - v
	if av == 0 {
		goto u
	}
	base.MemoryCopy(m, v, v+1, av)
u:
	Q = d + -1
t:
	if 2 < uint32(Q) {
		goto g
	}
	switch Q + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
f:
	*(*int32)(unsafe.Add(a, _consts[9])) = 52
	a4 = 0
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	if ay != 0 {
		aA = ay
		goto x
	}
	az = 28034768
	*(*int32)(unsafe.Add(a, _consts[10])) = az
	aA = az
x:
	if 76 < uint32(ax) {
		goto y
	}
	aB = ax
z:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1)+uint32(_consts[11]))))
	a6 = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	m.StepsLeft = b - 1
	a7 = Fn7088(m, a5+10414028, a6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	m.StepsLeft = b - 1
	Fn6843(m, 0, g+16, c, 2, 8435481, h)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto j
o:
	D = l0 + 48
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aF != 6 {
		goto A
	}
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = S
	g = S
B:
	if g == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = g + 16
	if j&3 == 0 {
		k = j
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aK != 0 {
		goto C
	}
	ac = j - j
D:
	if aJ == ac {
		goto m
	}
E:
	I = 9
	J = 1
	K = D
	L = 16
	goto i
a:
	m.StepsLeft = b
	return
m:
	H = l0 + 64
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aP != 6 {
		goto F
	}
	af = H
	goto k
A:
	m.StepsLeft = b - 1
	aG = Fn3453(m, D, h+28, 1)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+28))
	g = aI
	goto B
e:
	ac = o - j
	goto D
d:
	T = k + -5
	U = k + -4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 4
	W = T + V
	F = U + V
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = F
		goto G
	}
	Z = W
	G = F
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 1
	ab = Z + aa
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aO != 0 {
		Z = ab
		G = G + aa
		goto H
	}
	o = ab
	goto e
C:
	w = g + 17
	if w&3 == 0 {
		k = w
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aL == 0 {
		o = w
		goto e
	}
	x = g + 18
	if x&3 == 0 {
		k = x
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aM == 0 {
		o = x
		goto e
	}
	y = g + 19
	if y&3 == 0 {
		k = y
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aN == 0 {
		o = y
		goto e
	}
	E = g + 20
	if E&3 != 0 {
		o = E
		goto e
	}
	k = E
	goto d
F:
	ad = h + 28
	ae = 2
	m.StepsLeft = b - 1
	aQ = Fn3453(m, H, ad, ae)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		af = ad
		goto k
	}
	I = 9
	J = ae
	K = H
	L = 4
	goto i
h:
	v = 0
	goto s
b:
	if i == 0 {
		goto h
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aY == 98 {
		P = e
		A = f
		goto n
	}
	if uint32(f) < 4 {
		P = e
		A = f
		goto n
	}
	z = e
	N = f
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	aq = aZ ^ 1650614882
	ar = -2139062144
	if (16843008-aq|aq)&ar != ar {
		l = z
		n = N
		goto c
	}
	as = z + 4
	O = N + -4
	if 3 < uint32(O) {
		z = as
		N = O
		goto I
	}
	P = as
	A = O
n:
	if A == 0 {
		goto h
	}
	l = P
	n = A
	goto c
l:
	i = base.B2i32(d != ah)
	e = c
	f = d
	goto b
p:
	p = d + -1
	ai = 0
	aj = base.B2i32(p != ai)
	q = c + 1
	if q&3 == ai {
		i = aj
		e = q
		f = p
		goto b
	}
	if p == 0 {
		i = aj
		e = q
		f = p
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aV == 98 {
		l = q
		n = p
		goto c
	}
	r = d + -2
	ak = 0
	al = base.B2i32(r != ak)
	s = c + 2
	if s&3 == ak {
		i = al
		e = s
		f = r
		goto b
	}
	if r == 0 {
		i = al
		e = s
		f = r
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aW == 98 {
		l = s
		n = r
		goto c
	}
	t = d + -3
	am = 0
	an = base.B2i32(t != am)
	ao = 3
	u = c + ao
	if u&ao == am {
		i = an
		e = u
		f = t
		goto b
	}
	if t == 0 {
		i = an
		e = u
		f = t
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aX == 98 {
		l = u
		n = t
		goto c
	}
	ap = d + -4
	i = base.B2i32(ap != 0)
	e = c + 4
	f = ap
	goto b
r:
	au = at + -1
	if au != 0 {
		B = B + 1
		at = au
		goto q
	}
	goto h
J:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto j
g:
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8566209, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto J
w:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if a1 == 25202 {
		goto f
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if a2 == 25207 {
		goto f
	}
	goto g
v:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aw == 114 {
		goto f
	}
	if aw != 119 {
		goto g
	}
	goto f
y:
	aB = 0
	goto z
}
func Fn2886(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, c, J, aw, y, z, ax, K, ay, az, aA, d, aB, f, aC, n int32
	var aD, o, aE, p, aF, A, g, L, N, O, P, B, Q, R, S, C int32
	var T, U, aG, j, V, D, aH, W, aI, aJ, aK, e, aL, h, aM, q int32
	var aN, r, aO, s, aP, E, i, X, Y, Z, aa, F, ab, ac, ad, G int32
	var ae, af, aQ, k, ag, ah, ai, aj, t, u, v, w, aR, x, ak, al int32
	var l, aS, H, am, aT, aU, an, ao, aV, ap, aq, aW, aX, ar, aY, aZ int32
	var a0, a1, as, at, a2, I, a3, a4, a5, a6, au int32
	av = m.G0
	c = av - 16
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J&-2 == 2 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	t = y
	u = 1
	v = y
	w = y
g:
	m.StepsLeft = b - 1
	Fn3421(m, u, w, 0, t, v)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	ak = d + 16
	al = 0
	m.StepsLeft = b - 1
	l = Fn2961(m, ak, al, al)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if l == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H != 0 {
		goto n
	}
m:
	am = 0
	m.StepsLeft = b - 1
	Fn6840(m, am, 2, 8442100, am)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
o:
	x = 0
	goto h
l:
	z = l0 + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax != 6 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	d = K
q:
	if d == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = d + 16
	if f&3 == 0 {
		g = f
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aC != 0 {
		goto r
	}
	V = f - f
s:
	if aB == V {
		goto i
	}
t:
	t = 16
	u = 9
	v = z
	w = 1
	goto g
a:
	m.StepsLeft = b
	return
i:
	D = l0 + 64
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aH != 6 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	e = W
v:
	if e == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = e + 16
	if h&3 == 0 {
		i = h
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aM != 0 {
		goto w
	}
	ag = h - h
x:
	if aL == ag {
		goto j
	}
y:
	t = 16
	u = 9
	v = D
	w = 2
	goto g
p:
	m.StepsLeft = b - 1
	ay = Fn3453(m, z, c+12, 1)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = aA
	goto q
d:
	V = j - f
	goto s
b:
	L = g + -5
	N = g + -4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 4
	P = L + O
	B = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = B
		goto z
	}
	S = P
	C = B
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	U = S + T
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aG != 0 {
		S = U
		C = C + T
		goto A
	}
	j = U
	goto d
r:
	n = d + 17
	if n&3 == 0 {
		g = n
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aD == 0 {
		j = n
		goto d
	}
	o = d + 18
	if o&3 == 0 {
		g = o
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aE == 0 {
		j = o
		goto d
	}
	p = d + 19
	if p&3 == 0 {
		g = p
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aF == 0 {
		j = p
		goto d
	}
	A = d + 20
	if A&3 != 0 {
		j = A
		goto d
	}
	g = A
	goto b
j:
	if J == 2 {
		x = 0
		goto h
	}
	ah = l0 + 80
	ai = 9
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aj == ai {
		x = ah
		goto h
	}
	if aj == 1 {
		goto o
	}
	t = 15
	u = ai
	v = ah
	w = 3
	goto g
u:
	m.StepsLeft = b - 1
	aI = Fn3453(m, D, c+8, 2)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = aK
	goto v
e:
	ag = k - h
	goto x
c:
	X = i + -5
	Y = i + -4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 4
	aa = X + Z
	F = Y + Z
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = F
		goto B
	}
	ad = aa
	G = F
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	af = ad + ae
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aQ != 0 {
		ad = af
		G = G + ae
		goto C
	}
	k = af
	goto e
w:
	q = e + 17
	if q&3 == 0 {
		i = q
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aN == 0 {
		k = q
		goto e
	}
	r = e + 18
	if r&3 == 0 {
		i = r
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aO == 0 {
		k = r
		goto e
	}
	s = e + 19
	if s&3 == 0 {
		i = s
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aP == 0 {
		k = s
		goto e
	}
	E = e + 20
	if E&3 != 0 {
		k = E
		goto e
	}
	i = E
	goto c
n:
	aU = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if aU != 0 {
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if an != 0 {
		goto E
	}
	ao = 8493422
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8473368, c)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
D:
	ap = e + 16
	aq = 0
	m.StepsLeft = b - 1
	aW = Fn2961(m, ap, aq, aq)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if l == aW {
		goto G
	}
	ar = 0
	m.StepsLeft = b - 1
	Fn6840(m, ar, 2, 8423147, ar)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
E:
	ao = an
	goto F
G:
	if x == 0 {
		goto H
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	a0 = Fn4848(m, x, 8398149, aZ)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	I = a0
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	m.StepsLeft = b - 1
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, ak, ap, 0, I)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto I
	}
	au = 2
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = au
	goto f
H:
	as = *(*int32)(unsafe.Add(a, _consts[48]))
	if as != 0 {
		I = as
		goto k
	}
	m.StepsLeft = b - 1
	at = Fn2973(m)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = at
	I = at
	goto k
I:
	au = 3
	goto J
}
func Fn2988(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aA, d, R, S, T, aB, U, A, aC, V, aD, aE, aF, f, aG int32
	var h, aH, r, aI, s, aJ, t, aK, B, i, W, X, Y, Z, C, aa int32
	var ab, ac, D, ad, ae, aL, l, af, ag, aM, ah, E, ai, aN, aO, F int32
	var G, H, I, aP, aj, u, aQ, g, aR, j, v, J, ak, aS, K, al int32
	var am, n, aT, L, o, aU, an, N, aV, aW, aX, aY, e, c, p, ao int32
	var ap, O, aZ, aq, w, ar, as, a0, a1, at, au, av, aw, ax, a2, a3 int32
	var a4, a5, x, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, k, bp, bq, q, br, ay, y, P, z, bs int32
	var bt, bu, az, bv, bw int32
	var bx, by int64
	_, _, _, _ = aT, aX, a0, a3
	Q = 0
	aA = m.G0
	d = aA - 1216
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+1215)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	S = -3
	if uint32(S) < uint32(R+S) {
		goto k
	}
	T = 1
	m.StepsLeft = b - 1
	Fn3420(m, T, 2)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	U = 0
	F = Q
	G = T
	H = U
	I = U
g:
	m.StepsLeft = b - 1
	Fn3421(m, G, H, 0, F, I)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
d:
	m.G0 = d + 1216
	m.StepsLeft = b
	return
e:
	aj = 0
	m.StepsLeft = b - 1
	u = Fn2969(m, f+16, 8515694, 8, aj, aj)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if u != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
k:
	A = l0 + 48
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aC != 6 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = V
	f = V
n:
	if f == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = f + 16
	if h&3 == 0 {
		i = h
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aH != 0 {
		goto o
	}
	af = h - h
p:
	if aG == af {
		goto h
	}
q:
	F = 16
	G = 9
	H = 1
	I = A
	goto g
a:
	m.StepsLeft = b
	return
h:
	ag = 1
	if R == ag {
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch aM + -2 {
	case 0:
		goto r
	case 1:
		ah = ag
		goto i
	default:
	}
	E = 2
	ai = l0 + 64
	m.StepsLeft = b - 1
	aN = Fn3443(m, ai, d+1215, E)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto e
	}
	F = E
	G = 9
	H = E
	I = ai
	goto g
m:
	m.StepsLeft = b - 1
	aD = Fn3453(m, A, d+176, 1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+176))
	f = aF
	goto n
c:
	af = l - h
	goto p
b:
	W = i + -5
	X = i + -4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 4
	Z = W + Y
	C = X + Y
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	ab = -2139062144
	if (16843008-aa|aa)&ab == ab {
		W = Z
		X = C
		goto s
	}
	ac = Z
	D = C
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	ae = ac + ad
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aL != 0 {
		ac = ae
		D = D + ad
		goto t
	}
	l = ae
	goto c
o:
	r = f + 17
	if r&3 == 0 {
		i = r
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aI == 0 {
		l = r
		goto c
	}
	s = f + 18
	if s&3 == 0 {
		i = s
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aJ == 0 {
		l = s
		goto c
	}
	t = f + 19
	if t&3 == 0 {
		i = t
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aK == 0 {
		l = t
		goto c
	}
	B = f + 20
	if B&3 != 0 {
		l = B
		goto c
	}
	i = B
	goto b
i:
	*(*uint8)(unsafe.Add(a, uint32(d)+1215)) = uint8(ah)
	goto e
r:
	ah = 0
	goto i
l:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	g = Fn2930(m, u, d+176, 1024)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if g < 1 {
		goto v
	}
	j = d + 8
	v = d + 176
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = (J + g) & 536870911
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aS + base.B2i32(uint32(ak) < uint32(J)) + int32(uint32(g)>>29)
	K = J & 63
	if K == 0 {
		L = v
		o = g
		goto j
	}
	al = d + 32
	am = al + K
	n = 64 - K
	if uint32(n) <= uint32(g) {
		goto w
	}
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, am, v, g)
x:
	goto u
v:
	m.StepsLeft = b - 1
	aV = Fn2932(m, u)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aX = Fn2924(m, u, 3)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	e = d + 160
	c = d + 8
	p = d + 32
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = 63
	O = ao & ap
	aZ = 128
	*(*uint8)(unsafe.Add(a, uint32(p+O))) = uint8(aZ)
	aq = O + 1
	w = O ^ ap
	if uint32(w) <= 7 {
		goto y
	}
	at = ao
	au = w
	av = aq
z:
	aw = au + -8
	if aw == 0 {
		goto A
	}
	base.MemoryFill(m, p+av, int32(0), aw)
A:
	ax = at << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a2
	m.StepsLeft = b - 1
	a3 = Fn2987(m, c, p, 64)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = 8
	a6 = int32(uint32(a5) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(a6)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a7)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(a8)
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = int32(uint32(ba) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(bb)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(bc)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = int32(uint32(bf) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(bg)
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = int32(uint32(bk) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(bl)
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(bm)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(bn)
	m.StepsLeft = b - 1
	Fn7205(m, c, 152)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
f:
	goto x
j:
	if 64 <= uint32(o) {
		goto C
	}
	an = L
	N = o
D:
	if N == 0 {
		goto f
	}
	base.MemoryCopy(m, d+32, an, N)
	goto f
w:
	if n == 0 {
		goto E
	}
	base.MemoryCopy(m, am, v, n)
E:
	m.StepsLeft = b - 1
	aT = Fn2987(m, j, al, 64)
	a = m.M
	b = m.StepsLeft
	L = v + n
	o = g - n
	goto j
C:
	m.StepsLeft = b - 1
	aU = Fn2987(m, j, L, o&-64)
	a = m.M
	b = m.StepsLeft
	an = aU
	N = o & 63
	goto D
y:
	ar = 0
	if w == ar {
		goto F
	}
	base.MemoryFill(m, p+aq, int32(0), w)
F:
	as = 64
	m.StepsLeft = b - 1
	a0 = Fn2987(m, c, p, as)
	a = m.M
	b = m.StepsLeft
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	at = a1
	au = as
	av = ar
	goto z
B:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1215)))
	if bo != 1 {
		goto G
	}
	m.StepsLeft = b - 1
	k = Fn5392(m)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	bx = *(*int64)(unsafe.Add(a, uint32(d)+160))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(d)+168))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = by
	goto d
G:
	m.StepsLeft = b - 1
	q = Fn5394(m)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	ay = 16
	y = d + 160
	P = ay
	z = q + ay
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 0 {
		bs = 0
		*(*uint8)(unsafe.Add(a, uint32(q+48))) = uint8(bs)
		goto d
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bt)>>4))+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bu)
	az = 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv&15)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(z+az))) = uint8(bw)
	y = y + az
	P = P + -1
	z = z + 2
	goto H
}
func Fn3060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ar, c, n, as, F, G, at, H, I, J, o, K, L, au, av int32
	var aw, k, N, ax, p, O, P, Q, R, ay, S, T, U, h, q, az int32
	var aA, aB, V, W, aC, aD, aE, e, X, Y, aF, Z, aa, ab, ac, r int32
	var s, ad, f, t, aG, ae, aH, af, aI, u, aJ, v, aK, ag, aL, ah int32
	var aM, ai, aN, d, g, aO, aj, w, x, y, aP, aQ, ak, al, am, z int32
	var aR, aS, i, an, A, aT, aU, aV, aW, aX, l, ao, j, B, ap, aq int32
	var aY, C int32
	var aZ, a0, a1, a2, D int64
	E = 0
	ar = m.G0
	c = ar - 48
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if n&256 == E {
		P = E
		goto i
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if as&64 == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = F + 4
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	H = G
	I = G + at<<3
k:
	J = 0
	o = H
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aZ
	K = c + 32
	L = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(K)+7)))
	if au&1 == L {
		k = L
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	aw = Fn3057(m, l0, av)
	a = m.M
	b = m.StepsLeft
	k = aw
m:
	if k == 0 {
		p = J
		goto n
	}
	m.StepsLeft = b - 1
	N = Fn3058(m, l0, k)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if N != 0 {
		goto o
	}
	p = 1
n:
	O = o + 8
	if uint32(O) < uint32(I) {
		J = p
		o = O
		goto l
	}
	P = p
i:
	if n&4194304 == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = Q + 4
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = R
	T = R + ay<<3
q:
	U = int32(uint32(n)>>18) & 2
	h = S
	q = P
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if az&8 == 0 {
		goto s
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a1
	m.StepsLeft = b - 1
	aA = Fn3060(m, l0, c+24, l2, c+16)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = aA
e:
	if j^U == 2 {
		C = j
		goto f
	}
	B = base.B2i32(j == -1) | q
t:
	ap = h + 8
	if uint32(ap) < uint32(T) {
		h = ap
		q = B
		goto r
	}
	if B&1 != 0 {
		goto u
	}
	aq = U
v:
	C = aq
f:
	m.G0 = c + 48
	m.StepsLeft = b
	return C
o:
	m.StepsLeft = b - 1
	Fn3064(m, N, k)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	C = 2
	goto f
j:
	H = l1
	I = l1 + 8
	goto k
a:
	m.StepsLeft = b
	return 0
p:
	S = l3
	T = l3 + 8
	goto q
s:
	a2 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a2
	V = c + 8
	W = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(V)+7)))
	if aC&1 == W {
		e = W
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	aE = Fn3057(m, l2, aD)
	a = m.M
	b = m.StepsLeft
	e = aE
w:
	if e == 0 {
		B = q
		goto t
	}
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = D
	if base.I32_wrap_i64(int64(uint64(D)>>32))&4194304 == 0 {
		Z = c + 40
		aa = c + 48
		goto x
	}
	X = base.I32_wrap_i64(D)
	Y = X + 4
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = Y
	aa = Y + aF<<3
x:
	ab = e + 16
	ac = 0
	r = ac
	s = Z
	ad = ac
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(aG)+260))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if t != aH {
		goto b
	}
	af = 16
	m.StepsLeft = b - 1
	aI = Fn5150(m, f+af, t, ae+af, t)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if aJ&2 != 0 {
		ai = u
		goto g
	}
	d = u
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != aO {
		goto z
	}
	aj = d + 16
	if aj != ab {
		goto A
	}
	z = 0
h:
	if z == 0 {
		goto B
	}
z:
	if r != 0 {
		i = r
		goto C
	}
	m.StepsLeft = b - 1
	aR = Fn3058(m, l2, e)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	i = aR
C:
	an = 1
	m.StepsLeft = b - 1
	A = Fn3058(m, l0, d)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if A == 0 {
		l = an
		goto d
	}
	if i == 0 {
		l = an
		goto d
	}
	m.StepsLeft = b - 1
	aU = Fn3059(m, A, i)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		l = ad
		goto d
	}
	m.StepsLeft = b - 1
	Fn3064(m, A, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3064(m, i, e)
	a = m.M
	b = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
B:
	j = 2
	goto e
D:
	j = 0 - l&1
	goto e
d:
	ao = s + 8
	if uint32(ao) < uint32(aa) {
		r = i
		s = ao
		ad = l
		goto y
	}
	goto D
g:
	aN = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d = aN
	goto c
b:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(aK)+256))
	aL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if v != aL {
		d = f
		goto c
	}
	ah = 16
	m.StepsLeft = b - 1
	aM = Fn5150(m, f+ah, v, ag+ah, v)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		d = f
		goto c
	}
	ai = l0
	goto g
A:
	w = aj
	x = ab
	y = g
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 0 {
		goto F
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ak = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[49]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[49]))))
	if al == am {
		w = w + ak
		x = x + ak
		y = y + -1
		goto E
	}
	z = al - am
	goto h
F:
	z = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto h
u:
	aq = -1
	goto v
}
func Fn3084(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, e, D, E, F, k, f, G, j, s, H, I, J, K, L, g int32
	var t, l, u, v, n, c, N, h, O, w, P, Q, o, i, R, S int32
	var T, U, x, V, W, X, Y, Z, p, d, y, aa, ab, z, q, ac int32
	var ad, ae, af, ag, ah, r, ai, A, aj, B, ak, al int32
	_ = ak
	C = m.G0
	e = C - 16
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = D * 24
	f = E
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if G == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	s = *(*int32)(unsafe.Add(a, uint32(f+20)))
	m.StepsLeft = b - 1
	H = Fn3073(m, l0, j, s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if J != 11 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K&-16781313 | 16777216
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if L&128 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(t-l) < 40 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 40
	h = l
g:
	base.MemoryCopy(m, h, j, int32(40))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O | 8
	r = h
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ai&1 != 0 {
		goto i
	}
	B = r
j:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	m.StepsLeft = b - 1
	ak = Fn5226(m, l0+128, s, e)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	k = k + -24
	f = f + 24
	goto d
c:
	r = j
	goto h
e:
	if F&1 != 0 {
		goto k
	}
	w = 109
l:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	o = P * 24
	i = Q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		goto n
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if R == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(i+20)))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn3074(m, S, T, l0, 1, w)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
o:
	o = o + -24
	i = i + 24
	goto m
a:
	m.StepsLeft = b
	return
f:
	u = t - g
	v = 56
	if uint32(v) < uint32(u) {
		goto p
	}
	n = v
q:
	m.StepsLeft = b - 1
	c = Fn5415(m, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + n
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 56
	h = c + 16
	goto g
p:
	n = u
	goto q
k:
	w = 77
	goto l
n:
	x = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	Fn5212(m, l0+84, V+W, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	p = Y
	d = Z
	y = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto s
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	if aa&4 == 0 {
		goto t
	}
	z = d + 16
	q = y
u:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ac == 0 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn3072(m, ad, q, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
v:
	p = p + -1
	d = z
	y = q
	goto r
s:
	m.StepsLeft = b - 1
	Fn3082(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if ag == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3075(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
w:
	m.G0 = e + 16
	m.StepsLeft = b
	return
t:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = d + 24
	q = ab
	goto u
i:
	m.StepsLeft = b - 1
	A = Fn5420(m, 40)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.MemoryCopy(m, A, r, int32(40))
	B = A
	goto j
}
func Fn3621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, f, t, g, u, v, h, w, x, y, z, i, A int32
	var B, C, D, E, F, d, G, H, I, j, J, k, K, L, N, O int32
	var P, l, Q, R, S, T, U int32
	var c, n, e, o float64
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch p {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	default:
	case 5:
		goto k
	case 9:
		goto l
	}
	m.StepsLeft = b - 1
	Fn4125(m, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 1
c:
	m.StepsLeft = b - 1
	Fn5253(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return 4
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b
	return 4
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if K&64 != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
m:
	m.StepsLeft = b - 1
	Fn3616(m, l1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O&64 != 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = P + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if l == 0 {
		goto c
	}
n:
	Q = *(*int32)(unsafe.Add(a, _consts[31]))
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = S
	m.StepsLeft = b
	return 4
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if C&64 != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D + 1
o:
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
e:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(c, base.F64_convert_i32_s(d)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&64 != 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = I + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if j == 0 {
		goto c
	}
q:
	J = *(*int32)(unsafe.Add(a, _consts[31]))
	if J != 0 {
		goto r
	}
	k = 4
s:
	m.StepsLeft = b
	return k
f:
	if h&64 != 0 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
t:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y&64 != 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if i == 0 {
		goto c
	}
u:
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	m.StepsLeft = b
	return 6
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = v
	goto f
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if q&64 != 0 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
v:
	m.StepsLeft = b - 1
	Fn3619(m, l3)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f&64 != 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = t + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if g == 0 {
		goto c
	}
w:
	u = *(*int32)(unsafe.Add(a, _consts[31]))
	if u == 0 {
		h = f
		goto f
	}
	goto b
a:
	m.StepsLeft = b
	return 0
p:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto x
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto y
	}
x:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), n)), c)
	if base.F64_lt(e, float64(0)) != 0 {
		goto z
	}
	o = e
A:
	d = base.I32_trunc_sat_f64_u(o)
	goto e
y:
	d = base.I32_trunc_sat_f64_s(c)
	goto e
z:
	o = base.F64_add(base.F64_ceil(e), n)
	goto A
r:
	k = 1
	goto s
}
func Fn3622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, h, z, i, j, A, B, k, C, D, E, F, l int32
	var n, G, H, I, J, K, L, e, N, O, P, o, p, Q, q, R int32
	var S, T, U, V, r, s, f, W, X, Y, Z, aa, d int32
	var c, t, g, u float64
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch v {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
	case 5:
		goto p
	case 9:
		goto q
	}
	m.StepsLeft = b - 1
	Fn4125(m, l1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	d = 1
b:
	m.StepsLeft = b
	return d
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	m.StepsLeft = b
	return 4
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b
	return 4
f:
	X = *(*int32)(unsafe.Add(a, _consts[31]))
	if X != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z
	m.StepsLeft = b
	return 4
c:
	m.StepsLeft = b - 1
	Fn5253(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return f
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if R&64 != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S + 1
r:
	m.StepsLeft = b - 1
	Fn3616(m, l1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if U&64 != 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = V + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	s = 1
	switch r {
	case 0:
		f = s
		goto c
	case 1:
		goto f
	default:
		d = s
		goto b
	}
p:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if I&64 != 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + 1
s:
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = 0
g:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_eq(c, base.F64_convert_i32_s(e)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O&64 != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = P + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	p = 1
	switch o {
	case 0:
		f = p
		goto c
	case 1:
		goto h
	default:
		d = p
		goto b
	}
i:
	if k&64 != 0 {
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + 1
u:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if E&64 != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = F + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	n = 1
	switch l {
	case 0:
		f = n
		goto c
	case 1:
		goto j
	default:
		d = n
		goto b
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = B
	goto i
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if w&64 != 0 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
v:
	m.StepsLeft = b - 1
	Fn3619(m, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h&64 != 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = z + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	j = 1
	switch i {
	case 0:
		f = j
		goto c
	case 1:
		goto k
	default:
		d = j
		goto b
	}
a:
	m.StepsLeft = b
	return 0
k:
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	if A == 0 {
		k = h
		goto i
	}
	goto d
j:
	G = *(*int32)(unsafe.Add(a, _consts[31]))
	if G != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	m.StepsLeft = b
	return 6
t:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto w
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto x
	}
w:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), t)), c)
	if base.F64_lt(g, float64(0)) != 0 {
		goto y
	}
	u = g
z:
	e = base.I32_trunc_sat_f64_u(u)
	goto g
x:
	e = base.I32_trunc_sat_f64_s(c)
	goto g
y:
	u = base.F64_add(base.F64_ceil(g), t)
	goto z
h:
	Q = *(*int32)(unsafe.Add(a, _consts[31]))
	if Q != 0 {
		goto A
	}
	q = 4
B:
	m.StepsLeft = b
	return q
A:
	q = 1
	goto B
}
func Fn3634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, j, o, p, x, q, r, e, h, d, f, i, y, z, A int32
	var B, C, s, D, t, E, F, G, u, H, k, I, J, K, L, N int32
	var v, O, l, P, Q, R, S, T, U, V, W, X, Y, Z, aa, n int32
	var g int32
	var ab, ac int64
	w = m.G0
	c = w - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j != 0 {
		goto j
	}
	g = 1
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return g
j:
	if j&1 == 0 {
		goto k
	}
	o = j & -2
	p = o + 8
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	q = p
	r = p + x<<2
l:
	e = 0
	h = q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r) <= uint32(h) {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if int32(uint32(f)>>(uint(i)%32))&1 != 0 {
		goto e
	}
	if f&29360128 == 0 {
		goto f
	}
	if i != 8 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ab = *(*int64)(unsafe.Add(a, uint32(d+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
	m.StepsLeft = b - 1
	B = Fn3591(m, y, c+8, A)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	if l2 == 0 {
		goto g
	}
o:
	if f&32 == 0 {
		goto b
	}
	if i != 4 {
		goto b
	}
h:
	if e != 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	if u&65280 == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
q:
	J = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	K = Fn3579(m, J, c+32)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
r:
	n = d
i:
	e = n
	h = h + 4
	goto m
k:
	q = l0 + 24
	r = l0 + 28
	goto l
b:
	m.StepsLeft = b - 1
	Fn3632(m, d, l1)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = 0
	goto c
d:
	m.StepsLeft = b - 1
	Fn3633(m, e, d, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+32)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = 0
	goto c
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if N == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	if v&65280 == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
s:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	R = Fn3579(m, Q, c+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
n:
	t = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if E == 0 {
		g = t
		goto c
	}
	m.StepsLeft = b - 1
	Fn5095(m, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	ac = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
	g = t
	goto c
e:
	if e == 0 {
		goto r
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if D == 0 {
		n = e
		goto i
	}
	goto d
g:
	if f&112 != 0 {
		goto h
	}
	s = 12
	if f&s == s {
		goto h
	}
	goto b
f:
	if l2 != 0 {
		goto o
	}
	if i == 1 {
		goto b
	}
	goto g
a:
	m.StepsLeft = b
	return 0
t:
	m.StepsLeft = b - 1
	U = Fn5164(m, c+32, c+16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if U != 0 {
		n = e
		goto i
	}
	goto d
	goto d
}
func Fn3705(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, H, i, I, d, c, h, J, n, K, L, o, N, O, p, q int32
	var P, r, Q, s, t, e, R, u, S, v, T, w, x, U, y, V int32
	var z, g, W, A, B, j, X, C, Y, D, Z, aa, E, ab, ac, ad int32
	var ae, k, af, F, ag, G, ah, ai, aj, ak, al, f int32
	_ = ac
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if I != 6 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + J
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		o = 6
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
	o = 262
g:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 != 0 {
		f = l1
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	p = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		f = l1
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	f = l1
a:
	m.StepsLeft = b
	return f + 28
i:
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8454345, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	ac = Fn5149(m, l0+ab, i, l)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if af == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ag + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aj
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = q & P & 512
	if q&64 != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q != 1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(-25-s) < uint32(h) {
		goto i
	}
	t = s + h
	m.StepsLeft = b - 1
	e = Fn5417(m, c, t&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = S & -513
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = T + 1
	if w == u {
		goto j
	}
	x = 16
	base.MemoryCopy(m, e+h+x, d+x, w)
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v | r
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + U
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	f = l1
	goto a
d:
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = V + h
	m.StepsLeft = b - 1
	g = Fn5415(m, z&-8+24)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	A = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	B = g + 16
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == A {
		goto k
	}
	base.MemoryCopy(m, B, c+16, j)
k:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = X + 1
	if C == 0 {
		goto l
	}
	base.MemoryCopy(m, B+j, d+16, C)
l:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r | 22
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = l0 + Y
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 262
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Z&64 != 0 {
		f = l1
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		goto h
	}
	f = l1
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn3881(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, g, p, q, N, e, r, O, s, P, t, u, Q, h, R, S int32
	var i, T, U, j, V, v, W, w, X, Y, Z, aa, ab, ac, ad, c int32
	var x, ae, af, y, ag, ah, ai, z, aj, ak, d, A, B, C, al, k int32
	var D, am, f, an, E, ao, ap, l, aq, F, ar, G, as, at, au, n int32
	var av, H, aw, I, ax, ay, az, o, aA, J, aB, K, aC, aD, aE int32
	var aF int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + L
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if p != 12 {
		e = g
		r = p
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	e = q
	r = N
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch r&255 + -8 {
	case 0:
		t = e
		goto e
	default:
	case 2:
		goto l
	}
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, e, l0+ab, l1, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad == 0 {
		goto c
	}
	d = 11252440
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A&65280 == 0 {
		f = d
		goto f
	}
	if A&255 != 10 {
		k = d
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = B + 8
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if al == 0 {
		f = C
		goto f
	}
	k = C
o:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = am + 1
	f = k
f:
	aF = *(*int64)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(E))) = aF
c:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if aq == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ar + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, as)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if av == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
g:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aA == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
h:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aE + 56
i:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	m.StepsLeft = b - 1
	y = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, x, l0+O, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	z = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto c
	}
	if y == 0 {
		goto c
	}
	d = y
	goto n
e:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if R != 6 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	x = S
	goto i
l:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if P != 8 {
		goto m
	}
	t = s + 8
	goto e
p:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if i != 0 {
		c = i
		x = i
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if V == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	w = W + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z&6 == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 0
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn3882(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, g, q, r, P, e, s, Q, t, R, u, v, S, h, T, U int32
	var i, V, W, j, X, w, Y, x, Z, aa, ab, ac, ad, ae, af, c int32
	var y, k, ag, ah, z, ai, aj, A, ak, al, am, B, an, ao, d, C int32
	var D, E, ap, l, F, aq, f, ar, G, as, at, n, au, H, av, I int32
	var aw, ax, ay, o, az, J, aA, K, aB, aC, aD, p, aE, L, aF, N int32
	var aG, aH, aI int32
	var aJ int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + O
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if q != 12 {
		e = g
		s = q
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	e = r
	s = P
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch s&255 + -8 {
	case 0:
		u = e
		goto e
	default:
	case 2:
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, e, l0+ad, l1, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af == 0 {
		goto c
	}
	d = 11252440
n:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C&65280 == 0 {
		f = d
		goto f
	}
	if C&255 != 10 {
		l = d
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D + 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D)+17)))
	if ap == 0 {
		f = E
		goto f
	}
	l = E
o:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + 1
	f = l
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(f)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(G))) = aJ
c:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if au == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	I = av + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, aw)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if az == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, aB)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aE == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
h:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aI + 56
i:
	k = l0 + Q
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ag != 10 {
		z = k
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	z = ah + 8
p:
	ai = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	m.StepsLeft = b - 1
	A = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, y, z, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if al&64 != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	B = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
d:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ao == 0 {
		goto c
	}
	if A == 0 {
		goto c
	}
	d = A
	goto n
e:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if T != 6 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	y = U
	goto i
l:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if R != 8 {
		goto m
	}
	u = t + 8
	goto e
q:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if i != 0 {
		c = i
		y = i
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if X == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Y + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
j:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab&6 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ac)+8)) = 0
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn3885(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, g, o, p, R, e, q, S, r, T, s, t, u, v, w, U int32
	var V, h, x, W, y, z, X, Y, A, Z, aa, i, ab, ac, j, ad int32
	var B, ae, C, af, ag, ah, ai, c, D, aj, ak, E, al, am, an, F int32
	var ao, ap, d, G, H, I, aq, k, J, ar, f, as, K, at, au, l int32
	var av, L, aw, N, ax, ay, az, n, aA, O, aB, P, aC, aD, aE int32
	var aF int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + Q
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o != 12 {
		e = g
		q = o
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	e = p
	q = R
j:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	switch q&255 + -8 {
	case 0:
		s = e
		goto e
	default:
	case 2:
		goto k
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + y
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if X != 0 {
		A = z
		goto m
	}
	m.StepsLeft = b - 1
	Fn3627(m, y, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = 11252440
m:
	m.StepsLeft = b - 1
	Fn3875(m, e, A, l1, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa == 0 {
		goto c
	}
	d = 11252440
n:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G&65280 == 0 {
		f = d
		goto f
	}
	if G&255 != 10 {
		k = d
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = H + 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if aq == 0 {
		f = I
		goto f
	}
	k = I
o:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
	f = k
f:
	aF = *(*int64)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + as
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(K))) = aF
c:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if av == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aA == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, aC)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
g:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aE + 56
h:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	m.StepsLeft = b - 1
	E = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, D, l0+S, 0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if am&64 != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	F = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ap == 0 {
		goto c
	}
	if E == 0 {
		goto c
	}
	d = E
	goto n
p:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if i != 0 {
		c = i
		D = i
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ad == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ae + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
i:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah&6 == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ai)+8)) = 0
	goto b
e:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if w != 0 {
		h = v
		x = w
		goto q
	}
	m.StepsLeft = b - 1
	Fn3627(m, u, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	h = 11252440
	x = V
q:
	if x&255 != 6 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	D = W
	goto h
k:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if T != 8 {
		goto l
	}
	s = r + 8
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3913(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, q, G, H, I, J, r, s, t, u, K, L, i, N, v int32
	var O, w, P, Q, R, S, T, x, d, U, h, y, V, j, W, X int32
	var k, Y, z, Z, A, aa, ab, ac, ad, l, ae, af, ag, ah, ai, B int32
	var aj, n, ak, g, al, e, am, o, an, ao, p, C, ap, f, aq, D int32
	var ar, as, at, au, E int32
	var av int64
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if G != 1 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch H {
	case 0:
		goto k
	case 1:
		goto f
	default:
	}
d:
	t = c + 12
	m.StepsLeft = b - 1
	u = Fn3625(m, t, q, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u != 0 {
		x = t
		d = u
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if N == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	w = O + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = T
m:
	m.G0 = c + 16
	m.StepsLeft = b
	return E
g:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + U
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	V = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if V&33554431 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	j = Fn3876(m, y, d, h, c+8, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Y == 0 {
		e = j
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Z + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		e = j
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = j
b:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + ao
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if C&65280 == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	D = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = au + 56
	goto m
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = J + q
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if s == 0 {
		goto d
	}
	x = r + 8
	d = s
	goto g
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(I&15+-1) {
		goto d
	}
	goto f
a:
	m.StepsLeft = b
	return 0
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ac == 0 {
		g = d
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ad != 10 {
		n = d
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if ae == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.StepsLeft = b - 1
	ah = Fn3635(m, d, h, 2, int32(uint32(ag)>>31), c+8)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = ah
	goto b
e:
	av = *(*int64)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(g))) = av
	e = g
	goto b
j:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ak
	g = n
	goto e
p:
	B = l + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if aj == 0 {
		g = B
		goto e
	}
	n = B
	goto j
o:
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if as&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, f)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3915(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, p, F, G, H, I, q, r, s, t, J, K, L, N, u int32
	var d, v, w, x, O, P, f, Q, R, S, T, U, j, V, y, W int32
	var X, Y, Z, z, aa, k, ab, e, ac, ad, i, l, ae, A, af, g int32
	var ag, n, ah, ai, o, B, aj, h, ak, C, al, am, an, ao, D int32
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if F != 1 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch G {
	case 0:
		goto j
	case 1:
		goto f
	default:
	}
c:
	s = c + 12
	m.StepsLeft = b - 1
	t = Fn3625(m, s, p, 1, l1, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if t != 0 {
		u = s
		d = t
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K&6 == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 0
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = N
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return D
g:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = l0 + w
	O = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if O != 0 {
		f = x
		goto m
	}
	m.StepsLeft = b - 1
	Fn3627(m, w, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 11252440
m:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if Q&33554431 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	R = Fn3876(m, v, d, f, c+8, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = R
d:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ag == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ai
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if B&65280 == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	C = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5094(m, h)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = ao + 56
	goto l
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = I + p
	r = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if r == 0 {
		goto c
	}
	u = q + 8
	d = r
	goto g
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(H&15+-1) {
		goto c
	}
	goto f
a:
	m.StepsLeft = b
	return 0
n:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if T == 0 {
		e = d
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U != 10 {
		k = d
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if V == 0 {
		goto p
	}
	y = 8
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.StepsLeft = b - 1
	Y = Fn3635(m, d, f, y, int32(uint32(X)>>31), c+y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = Y
	goto d
e:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ac != 10 {
		i = f
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	i = ad + 8
q:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if A&65280 == 0 {
		g = e
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	g = e
	goto d
i:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	e = k
	goto e
p:
	z = j + 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if aa == 0 {
		e = z
		goto e
	}
	k = z
	goto i
o:
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if am&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, h)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3935(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, i, G, H, e, g, s, j, t, I, J, c, K, u, L, v int32
	var k, w, N, O, l, P, Q, h, R, x, n, y, S, T, U, V int32
	var d, z, W, X, Y, Z, aa, f, ab, o, ac, ad, p, A, ae, af int32
	var ag, ah, ai, q, aj, B, ak, C, al, am, an, r, ao, D, ap, E int32
	var aq, ar, as int32
	_ = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if G != 12 {
		e = i
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	e = H
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if j&6 == 0 {
		goto j
	}
	c = l0 + g
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch K + -8 {
	case 0:
		v = e
		goto e
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3875(m, e, s, l1, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ah&6 == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aj == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ak + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5094(m, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if ao == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ap + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn5094(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return as + 56
j:
	if j == 8 {
		goto m
	}
	if j != 1 {
		c = 0
		goto c
	}
	c = g
	goto c
m:
	t = l0 + g
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if I != 0 {
		c = t
		goto c
	}
	m.StepsLeft = b - 1
	Fn3627(m, g, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		c = 11252440
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	l = N + O
	P = *(*int32)(unsafe.Add(a, uint32(k)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.StepsLeft = b - 1
	h = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, w, 2, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if h == 0 {
		goto n
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if x == 15 {
		goto o
	}
	if x != 10 {
		d = h
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	y = n + 8
	S = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if S == 0 {
		d = y
		goto g
	}
	m.StepsLeft = b - 1
	Fn3917(m, n, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = y
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + ad
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if A&65280 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ae + 1
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if L != 8 {
		goto l
	}
	v = u + 8
	goto e
n:
	m.StepsLeft = b - 1
	Fn3937(m, k, w, l, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if z == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3936(m, z, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = d
	goto h
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 1
	goto b
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[51])))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, d, d, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = d
	goto h
}
func Fn4027(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, c, g, z, A, B, C, j, D, E, F, e, G, H, I int32
	var J, f, K, k, l, h, L, n, N, O, o, P, p, Q, R, q int32
	var S, T, U, V, W, X, i, Y, Z, aa, ab, r, ac, ad, s, ae int32
	var af, ag, ah, t, ai, aj, u, ak, al int32
	var am, an, v, w, x float64
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = l0 + y
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch g + -4 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if g != l {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if n&65280 == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
a:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return al + 28
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 6 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G&64 != 0 {
		f = e
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	f = e
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K&64 != 0 {
		goto k
	}
	k = 262
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	goto a
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 5 {
		goto m
	}
	am = *(*float64)(unsafe.Add(a, uint32(c)))
	v = am
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(d))) = v
	goto a
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if z != 4 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	j = A
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	goto a
o:
	m.StepsLeft = b - 1
	B = Fn5109(m, c, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		j = B
		goto p
	}
b:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	an = Fn5122(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	v = an
	goto n
j:
	m.StepsLeft = b - 1
	I = Fn5123(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	f = I
	goto c
k:
	k = 6
	goto l
i:
	if g != 7 {
		goto q
	}
	switch l + -1 {
	case 0:
		goto r
	default:
	case 4:
		goto s
	}
d:
	m.StepsLeft = b - 1
	o = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	m.StepsLeft = b - 1
	p = Fn5239(m, o, 0, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if R == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = S + 1
	goto a
q:
	T = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	U = Fn3221(m, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch W + -1 {
	case 0:
		goto a
	default:
	case 4:
		goto t
	case 6:
		goto u
	}
e:
	m.StepsLeft = b - 1
	s = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = s
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	m.StepsLeft = b - 1
	t = Fn5228(m, s, ah, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aj == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ak + 1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(d))) = 10170688
	goto a
s:
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(w, w) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5112(m, 7)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto d
t:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(x, x) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5112(m, 8)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto e
u:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	i = Fn5283(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if Z&64 == 0 {
		r = i
		goto v
	}
	m.StepsLeft = b - 1
	aa = Fn5221(m, i)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	r = aa
v:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = r
	goto a
}
func Fn4062(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, f, n, g, d, o, c, h, y, z, p, j, A, B, C, D int32
	var k, E, F, q, r, G, l, s, H, i, I, e, J, K, L, t int32
	var N, O, u, P, Q, R, S, v, T, w, U, V, W, X int32
	var Y, Z, aa int64
	x = m.G0
	f = x - 16
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto e
	}
	if g == 8 {
		goto e
	}
	if g != 1 {
		d = 0
		goto f
	}
	d = n
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto h
	}
	c = f
i:
	if g != 8 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Q = *(*int32)(unsafe.Add(a, _consts[53]))
	if l0 != Q {
		goto l
	}
	m.StepsLeft = b - 1
	Fn389(m, l0, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
l:
	if c != f {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if S&255 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	w = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
c:
	m.StepsLeft = b - 1
	W = Fn4061(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.G0 = f + 16
	m.StepsLeft = b
	return W
e:
	d = l0 + n
	goto f
h:
	c = o
	goto i
m:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J != 10 {
		goto n
	}
	Z = *(*int64)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = Z
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	t = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
k:
	if h&65280 == 0 {
		i = d
		goto d
	}
	if h&255 == 10 {
		goto p
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if C&4097 != 0 {
		l = d
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if E&-1008 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn5072(m, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto a
j:
	if g&3 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if A != 1 {
		goto a
	}
	if p&65280 == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B + 1
	goto a
b:
	m.StepsLeft = b
	return 0
d:
	Y = *(*int64)(unsafe.Add(a, uint32(i)+4))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = Y
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	i = l
	goto d
p:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = q + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if G == 0 {
		i = r
		goto d
	}
	l = r
	goto g
n:
	aa = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aa
	goto a
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if O == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
	goto a
}
func Fn4074(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, g, p, F, G, H, I, c, J, K, i, L, q, N, r, O int32
	var P, Q, R, h, j, S, s, t, T, u, U, V, W, k, v, w int32
	var X, d, x, y, Y, Z, e, aa, ab, z, ac, l, ad, A, ae, B int32
	var af, ag, ah, n, f, ai, aj, ak, C, al, am, D, an, o int32
	var ao, ap, aq int64
	E = m.G0
	g = E - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = l0 + 4
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3655(m, p, G, g+12, H+I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if L == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	r = N + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = Q
d:
	m.G0 = g + 16
	m.StepsLeft = b
	return o
h:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	h = *(*int32)(unsafe.Add(a, uint32(R)+12))
	j = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 12 < uint32(j) {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if int32(uint32(S)>>(uint(j<<1)%32))&192 != 0 {
		goto e
	}
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ah
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ai != 10 {
		goto j
	}
	ap = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	C = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5410(m, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	o = l1 + 28
	goto d
a:
	m.StepsLeft = b
	return 0
e:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + W
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if v != 12 {
		d = k
		x = v
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	d = w
	x = X
l:
	if x&255 != 10 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	z = Z
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ad == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ae + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	o = l1 + 28
	goto d
i:
	s = j + -1
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(s) < uint32(t) {
		u = s
		goto o
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if T&64 == 0 {
		goto f
	}
	u = t
o:
	U = *(*int32)(unsafe.Add(a, uint32(h)+28))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+u<<4)+11)))
	if V&6 == 0 {
		goto f
	}
	goto e
m:
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	ao = *(*int64)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	z = e
	goto n
j:
	aq = *(*int64)(unsafe.Add(a, uint32(n)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	goto b
k:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if am == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = an + 1
	goto b
}
func Fn4084(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, r, s, G, H, k, I, J, K, L, t, N, f, O, P int32
	var u, Q, R, c, S, h, T, U, V, W, l, X, d, g, Y, v int32
	var w, n, Z, aa, x, ab, ac, o, i, ad, y, ae, z, A, B, af int32
	var p, ag, q, ah, ai, e, C, D, aj, j, ak int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(E+F)))
	if r != 0 {
		t = r
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(s)+16))
	m.StepsLeft = b - 1
	k = Fn4835(m, G, H, 512)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 0
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return W
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	m.StepsLeft = b
	return l1 + 28
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if w != 2 {
		o = w
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n&1 == 0 {
		x = n
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[54]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+n)))
	x = aa
h:
	if x != 0 {
		o = 2
		goto e
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	o = ac
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+44))
	y = i + ad + 3
	if o&255 == 1 {
		B = y
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+56))
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(z) < uint32(i) {
		goto j
	}
	A = i
k:
	B = ae + y - A
i:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	p = B << 4
	ag = *(*int32)(unsafe.Add(a, _consts[55]))
	q = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(p) <= uint32(ag-q) {
		goto l
	}
	m.StepsLeft = b - 1
	ah = Fn3574(m, p)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = ah
	C = 2360072
m:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
	j = e
	goto b
n:
	l = h<<4 + 48
	X = *(*int32)(unsafe.Add(a, _consts[55]))
	d = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(l) <= uint32(X-d) {
		goto o
	}
	m.StepsLeft = b - 1
	g = Fn3574(m, l)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 262144
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 10154368
	j = g
	goto b
c:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + N
	m.StepsLeft = b - 1
	O = Fn3473(m, f, t)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	goto d
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(K+L))) = k
	t = k
	goto c
a:
	m.StepsLeft = b
	return 0
p:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+64))
	m.StepsLeft = b - 1
	c = m.T0[R].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto q
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if T == 60 {
		U = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b
		return U + 56
	}
q:
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	if V == 0 {
		goto n
	}
	goto d
o:
	*(*int32)(unsafe.Add(a, _consts[56])) = d + l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 10154368
	j = d
	goto b
j:
	A = z
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[56])) = q + p
	e = q
	C = 2097928
	goto m
}
func Fn4104(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, l, J, K, f, d, L, g, q, r, N, n, v, o, O, s int32
	var t, w, p, j, P, x, y, Q, z, h, R, S, T, U, V, W int32
	var A, X, B, Y, Z, aa, ab, ac, ad, i, ae, af, ag, ah, ai, aj int32
	var k, ak, al, am, an, ao, ap, C, aq, D, ar, as, e, E, at, au int32
	var av, aw, ax, F int32
	var c, G, u, H float64
	_, _ = am, av
	I = m.G0
	l = I - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + K
	d = l0 + J
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch L {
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
	case 6:
		goto p
	default:
	case 9:
		goto q
	case 10:
		goto r
	}
	m.StepsLeft = b - 1
	Fn4125(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if ap == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, ar)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = ax + 28
s:
	m.G0 = l + 16
	m.StepsLeft = b
	return F
f:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	m.StepsLeft = b - 1
	av = Fn5242(m, au, E, f)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	E = e
	goto f
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	m.StepsLeft = b - 1
	am = Fn5226(m, al, k, f)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
j:
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	k = aj
	goto c
q:
	m.StepsLeft = b - 1
	Fn3616(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	e = ah
	goto b
m:
	e = 1
	goto b
l:
	e = 0
	goto b
o:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = 0
g:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		e = i
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		e = i
		goto b
	}
	if base.F64_eq(c, base.F64_convert_i32_s(i)) != 0 {
		e = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = i
	goto b
k:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[31]))
	if V == 0 {
		goto u
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if W == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	B = X + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn5094(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = aa
	goto s
r:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	d = T + 8
	goto i
n:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	e = S
	goto b
p:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(g)+16)))
	if 57 < q {
		k = g
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 47 < q {
		goto v
	}
	if q != 45 {
		k = g
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if uint32((N+-58)&255) < 246 {
		k = g
		goto c
	}
v:
	n = g + 16
	v = l + 12
	o = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	s = base.B2i32(O == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(n+s))))
	if uint32(r) < 2 {
		goto w
	}
	if t == 48 {
		h = o
		goto d
	}
w:
	w = r - s
	if 10 < w {
		h = o
		goto d
	}
	if t < 51 {
		goto x
	}
	if w == 10 {
		h = o
		goto d
	}
x:
	p = s + 1
	j = t + -48
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	if r != p {
		goto z
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if P != 45 {
		goto A
	}
	x = 0
	if j+-1 < x {
		h = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - j
B:
	h = 1
d:
	if h == 0 {
		k = g
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	E = R
	goto f
z:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n+p))))
	z = (Q + -48) & 255
	if 9 < uint32(z) {
		h = o
		goto d
	}
	p = p + 1
	j = j*10 + z
	goto y
A:
	y = 0
	if j < y {
		h = y
		goto d
	}
	goto B
a:
	m.StepsLeft = b
	return 0
u:
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	k = ab
	goto c
t:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto C
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto D
	}
C:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), G)), c)
	if base.F64_lt(u, float64(0)) != 0 {
		goto E
	}
	H = u
F:
	i = base.I32_trunc_sat_f64_u(H)
	goto g
D:
	i = base.I32_trunc_sat_f64_s(c)
	goto g
E:
	H = base.F64_add(base.F64_ceil(u), G)
	goto F
}
func Fn4170(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, d, ao, J, ap, l, aq, K, L, ar, N, as, O, e, i, at int32
	var au, f, u, v, av, n, P, o, aw, w, x, Q, p, j, ax, R int32
	var S, ay, T, g, az, aA, aB, aC, aD, c, U, aE, aF, y, z, aG int32
	var V, A, W, q, r, aH, X, aI, aJ, Y, B, Z, C, D, aK, k int32
	var aL, aM, aN, aa, aO, ab, aP, ac, ad, s, aQ, aR, E, aS, F, aT int32
	var h, ae, af, ag, aU, G, ah, aV, t, aW, ai, aX, aY, H, aZ, aj int32
	var a0, ak, a1, a2, a3, I, a4, al, a5, am, a6, a7, a8 int32
	var a9 int64
	_ = aE
	an = m.G0
	d = an - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch aq + -7 {
	case 0:
		O = l
		goto h
	default:
		N = l
	case 3:
		goto o
	}
p:
	m.StepsLeft = b - 1
	Fn4169(m, N, J, l1, l0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
q:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if aZ == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn5094(m, a1)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = l0 + a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if a4 == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if am != 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn5094(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return a8 + 28
h:
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	i = J
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch at + -4 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	case 6:
		goto u
	}
	m.StepsLeft = b - 1
	aA = Fn3621(m, e, i, d, l0)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	switch aA + -4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
k:
	h = 11252440
d:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ae&65280 == 0 {
		t = h
		goto l
	}
	if ae&255 != 10 {
		G = h
		goto x
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = af + 8
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(af)+17)))
	if aU == 0 {
		t = ag
		goto l
	}
	G = ag
x:
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aV + 1
	t = G
l:
	a9 = *(*int64)(unsafe.Add(a, uint32(t)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = l0 + aW
	aX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(ai))) = a9
	goto q
o:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	L = K + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if ar == 7 {
		O = L
		goto h
	}
	N = L
	goto p
a:
	m.StepsLeft = b
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aL&4 == 0 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aM) <= uint32(k) {
		F = k
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = aN + k<<4
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if aO == 0 {
		F = k
		goto f
	}
	h = aa
	goto d
c:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U != 0 {
		y = U
		goto z
	}
	m.StepsLeft = b - 1
	aE = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = aF
z:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(z+(aG|y)<<2)))
	if V == -1 {
		goto m
	}
	A = z + V
	W = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if W == c {
		C = A
		goto n
	}
	q = A
	r = W
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aH != y {
		goto g
	}
	if r == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if X != aI {
		goto g
	}
	m.StepsLeft = b - 1
	aJ = Fn7207(m, r+16, c+16, X)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		C = q
		goto n
	}
g:
	Y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if Y == -1 {
		goto m
	}
	B = z + Y
	Z = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Z != c {
		q = B
		r = Z
		goto A
	}
	C = B
n:
	D = C
B:
	if D != 0 {
		h = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn3611(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto k
u:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	i = az + 8
	goto r
t:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < u {
		c = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < u {
		goto C
	}
	if u != 45 {
		c = f
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((av+-58)&255) < 246 {
		c = f
		goto c
	}
C:
	n = f + 16
	P = d + 12
	o = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	w = base.B2i32(aw == 45)
	x = int32(*(*int8)(unsafe.Add(a, uint32(n+w))))
	if uint32(v) < 2 {
		goto D
	}
	if x == 48 {
		g = o
		goto b
	}
D:
	Q = v - w
	if 10 < Q {
		g = o
		goto b
	}
	if x < 51 {
		goto E
	}
	if Q == 10 {
		g = o
		goto b
	}
E:
	p = w + 1
	j = x + -48
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = j
	if v != p {
		goto G
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ax != 45 {
		goto H
	}
	R = 0
	if j+-1 < R {
		g = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0 - j
I:
	g = 1
b:
	if g != 0 {
		goto e
	}
	c = f
	goto c
s:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = au
	goto e
G:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n+p))))
	T = (ay + -48) & 255
	if 9 < uint32(T) {
		g = o
		goto b
	}
	p = p + 1
	j = j*10 + T
	goto F
H:
	S = 0
	if j < S {
		g = S
		goto b
	}
	goto I
v:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	goto e
w:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	c = aC
	goto c
m:
	D = 0
	goto B
f:
	m.StepsLeft = b - 1
	Fn3609(m, F)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto k
y:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = ab + (aP|k)<<2
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != -1 {
		goto K
	}
	E = 0
L:
	if E != 0 {
		h = E
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = aS
	goto f
K:
	s = ab + ad
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aQ != k {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aR == 0 {
		E = s
		goto L
	}
M:
	ac = s + 12
	goto J
}
func Fn4179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, f, K, p, q, r, L, s, N, O, P, t, u, Q, h, R int32
	var S, i, T, U, d, v, w, V, W, X, c, Y, Z, aa, x, ab int32
	var ac, y, z, A, ad, j, B, ae, g, af, C, ag, ah, e, D, ai int32
	var aj, k, l, ak, E, al, am, n, an, F, ao, G, ap, aq, ar, o int32
	var as, H, at, I, au, av, aw int32
	var ax, ay int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch K + -8 {
	case 0:
		t = f
		goto d
	default:
		s = f
	case 2:
		goto h
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3414(m, s, l0+N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 1
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if an == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ao + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, ap)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if as == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	I = at + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 28
d:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if R != 6 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	d = 0
	v = S
k:
	w = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(u)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	m.StepsLeft = b - 1
	c = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, u, v, w, w, l0+V)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	x = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+ac {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y&65280 == 0 {
		g = c
		goto g
	}
	if y&255 != 10 {
		j = c
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = z + 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if ad == 0 {
		g = A
		goto g
	}
	j = A
m:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ae + 1
	g = j
g:
	ax = *(*int64)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(C))) = ax
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 8
	r = p + q
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if L == q {
		t = r
		goto d
	}
	s = r
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if i != 0 {
		d = i
		v = i
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
	goto b
l:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ah != 10 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D != 1 {
		goto n
	}
	ay = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(c))) = ay
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = D + -1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	E = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if E&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
	goto b
}
func Fn4180(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, f, P, o, p, q, Q, r, s, t, R, S, u, T, U, v int32
	var w, x, y, z, V, W, h, A, X, i, Y, Z, d, B, C, aa int32
	var ab, ac, c, ad, ae, af, D, ag, ah, E, F, G, ai, j, H, aj int32
	var g, ak, I, al, am, e, J, an, ao, k, l, ap, K, aq, ar, n int32
	var as, L, at, N, au, av, aw int32
	var ax, ay int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + O
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch P + -8 {
	case 0:
		v = f
		goto d
	default:
		r = f
	case 2:
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if R != 0 {
		u = t
		goto i
	}
	m.StepsLeft = b - 1
	Fn3627(m, s, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = 11252440
i:
	m.StepsLeft = b - 1
	Fn3414(m, r, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 1
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if as == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	N = at + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, au)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aw + 28
d:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + x
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if z != 0 {
		h = y
		A = z
		goto j
	}
	m.StepsLeft = b - 1
	Fn3627(m, x, l0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	h = 11252440
	A = W
j:
	if A&255 != 6 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	d = 0
	B = X
l:
	C = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	m.StepsLeft = b - 1
	c = m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, w, B, C, C, l0+aa)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	D = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+ah {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E&65280 == 0 {
		g = c
		goto f
	}
	if E&255 != 10 {
		j = c
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = F + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if ai == 0 {
		g = G
		goto f
	}
	j = G
n:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
	g = j
f:
	ax = *(*int64)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(I))) = ax
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = 8
	q = o + p
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if Q == p {
		v = q
		goto d
	}
	r = q
	goto h
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i != 0 {
		d = i
		B = i
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	goto b
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if am != 10 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if J != 1 {
		goto o
	}
	ay = *(*int64)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(c))) = ay
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = J + -1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	K = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if K&65280 == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	goto b
}
func Fn4186(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, f, n, o, p, q, r, s, t, P, u, v, Q, R, w, S int32
	var T, x, y, z, A, B, U, V, h, C, W, i, X, Y, d, D int32
	var E, Z, aa, ab, c, ac, ad, ae, F, af, ag, G, H, I, ah, j int32
	var J, ai, g, aj, K, ak, al, e, L, am, an, k, l, ao, N, ap int32
	var aq int32
	var ar, as int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + O
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch n + -8 {
	case 0:
		x = f
		goto d
	default:
		s = f
		t = n
	case 2:
		goto f
	}
g:
	if t != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if Q != 0 {
		w = v
		goto i
	}
	m.StepsLeft = b - 1
	Fn3627(m, u, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 11252440
i:
	m.StepsLeft = b - 1
	Fn3414(m, s, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 1
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aq + 28
d:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + z
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if B != 0 {
		h = A
		C = B
		goto j
	}
	m.StepsLeft = b - 1
	Fn3627(m, z, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	h = 11252440
	C = V
j:
	if C&255 != 6 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	d = 0
	D = W
l:
	E = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	m.StepsLeft = b - 1
	c = m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, y, D, E, E, l0+Z)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ad&64 != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	F = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+ag {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G&65280 == 0 {
		g = c
		goto e
	}
	if G&255 != 10 {
		j = c
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = H + 8
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H)+17)))
	if ah == 0 {
		g = I
		goto e
	}
	j = I
n:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
	g = j
e:
	ar = *(*int64)(unsafe.Add(a, uint32(g)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(K))) = ar
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = 8
	q = o + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if r == p {
		x = q
		goto d
	}
	s = q
	t = r
	goto g
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if i != 0 {
		d = i
		D = i
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Y)+8)) = 0
	goto b
m:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if al != 10 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if L != 1 {
		goto o
	}
	as = *(*int64)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = L + -1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if N&65280 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
	goto b
}
func Fn4222(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, D, l, E, F, g, s, t, G, H, h, I, c, J, u int32
	var K, v, j, L, N, w, O, n, e, P, Q, o, R, S, T, f int32
	var U, V, k, W, X, Y, Z, aa, x, ab, ac, y, ad, ae, af, z int32
	var ag, p, ah, A, ai, i, aj, q, r, ak, B, al, am, an int32
	var ao int64
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if E != 12 {
		g = l
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	g = F
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if G != 0 {
		h = t
		goto i
	}
	m.StepsLeft = b - 1
	Fn3627(m, s, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 11252440
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch J + -8 {
	case 0:
		v = g
		goto d
	default:
	case 2:
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn3875(m, g, h, l1, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if ag == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	A = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	if A != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aj != 12 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+4))
	B = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	if B&65280 == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
f:
	m.StepsLeft = b - 1
	Fn5094(m, p)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return an + 28
a:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if L != 6 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	n = N
	e = 0
m:
	P = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.StepsLeft = b - 1
	o = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, n, 2, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if o != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	m.StepsLeft = b - 1
	f = m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, n, 2, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if f != c {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if W != 1 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(f))) = ao
	m.StepsLeft = b - 1
	Fn5410(m, k)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	if e == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ab&64 != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	y = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
j:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if K != 8 {
		goto k
	}
	v = u + 8
	goto d
l:
	m.StepsLeft = b - 1
	w = Fn5123(m, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = w
	e = w
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	goto b
n:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aa != 15 {
		x = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
o:
	Z = *(*int32)(unsafe.Add(a, _consts[31]))
	if Z == 0 {
		x = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
}
func Fn4247(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, g, H, o, I, p, q, r, s, t, J, K, h, u, L, N int32
	var O, P, Q, i, R, S, d, v, T, U, V, c, W, X, Y, w int32
	var Z, aa, x, y, z, ab, j, A, ac, f, ad, B, ae, af, e, C int32
	var ag, ah, k, l, ai, D, aj, ak, n, al, E, am, F, an, ao, ap int32
	var aq, ar int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch H + -8 {
	case 0:
		p = g
		goto d
	default:
	case 2:
		goto h
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+N)+8)))
	if O != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 1
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if al == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	F = am + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ap + 28
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(q)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	m.StepsLeft = b - 1
	c = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, v, 3, 0, l0+T)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&64 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	w = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+aa {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x&65280 == 0 {
		f = c
		goto g
	}
	if x&255 != 10 {
		j = c
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = y + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if ab == 0 {
		f = z
		goto g
	}
	j = z
l:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
	f = j
g:
	aq = *(*int64)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(B))) = aq
	goto b
m:
	m.StepsLeft = b - 1
	i = Fn5118(m, h)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if i != 0 {
		d = i
		v = i
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if t != 0 {
		h = s
		u = t
		goto n
	}
	m.StepsLeft = b - 1
	Fn3627(m, r, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	h = 11252440
	u = K
n:
	if u&255 != 6 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	d = 0
	v = L
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if I != 8 {
		goto i
	}
	p = o + 8
	goto d
a:
	m.StepsLeft = b
	return 0
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if af != 10 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C != 1 {
		goto o
	}
	ar = *(*int64)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = C + -1
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	D = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if D&65280 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + 1
	goto b
}
func Fn4301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, d, H, j, t, u, I, k, v, J, K, c, w, L, x, h int32
	var l, N, O, y, P, n, e, Q, R, o, S, T, U, f, V, W int32
	var i, X, Y, Z, aa, ab, z, ac, ad, A, ae, af, p, ag, B, ah int32
	var C, ai, aj, ak, D, al, q, am, E, an, g, ao, r, s, ap, F int32
	var aq, ar, as int32
	var at int64
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + H
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t != 12 {
		k = j
		v = t
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	k = u
	v = I
i:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + K
	switch v&255 + -8 {
	case 0:
		x = k
		goto d
	default:
	case 2:
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ag == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ah + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn5094(m, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if al == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	E = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	if E != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ao != 12 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if F&65280 == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
g:
	m.StepsLeft = b - 1
	Fn5094(m, q)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return as + 28
d:
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	l = l0 + J
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if N != 6 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	n = O
	e = 0
m:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	m.StepsLeft = b - 1
	o = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, n, 5, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if o != 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.StepsLeft = b - 1
	f = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, n, 5, d, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if f != c {
		goto o
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if W != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if X != 1 {
		goto b
	}
	at = *(*int64)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(f))) = at
	m.StepsLeft = b - 1
	Fn5410(m, i)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	if e == 0 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	A = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if L != 8 {
		goto k
	}
	x = w + 8
	goto d
l:
	m.StepsLeft = b - 1
	y = Fn5123(m, l)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		n = y
		e = y
		goto m
	}
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	goto b
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ab != 15 {
		z = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
o:
	aa = *(*int32)(unsafe.Add(a, _consts[31]))
	if aa == 0 {
		z = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
}
func Fn4302(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, D, l, E, F, h, s, t, G, H, i, I, c, J, u int32
	var K, v, j, L, N, w, O, n, e, P, Q, o, R, S, T, f int32
	var U, V, k, W, X, Y, Z, aa, x, ab, ac, y, ad, ae, z, af int32
	var p, ag, A, ah, g, ai, q, r, aj, B, ak, al, am int32
	var an int64
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if E != 12 {
		h = l
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	h = F
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + s
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if G != 0 {
		i = t
		goto i
	}
	m.StepsLeft = b - 1
	Fn3627(m, s, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = 11252440
i:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch J + -8 {
	case 0:
		v = h
		goto d
	default:
	case 2:
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if af == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	A = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	if A != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ai != 12 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	B = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if B&65280 == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
f:
	m.StepsLeft = b - 1
	Fn5094(m, p)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return am + 28
a:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if L != 6 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	n = N
	e = 0
m:
	P = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+36))
	m.StepsLeft = b - 1
	o = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, n, 5, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if o != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	m.StepsLeft = b - 1
	f = m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, n, 5, d, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if f != c {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if V != 10 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if W != 1 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(f))) = an
	m.StepsLeft = b - 1
	Fn5410(m, k)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	if e == 0 {
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ab&64 != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	y = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
j:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if K != 8 {
		goto k
	}
	v = u + 8
	goto d
l:
	m.StepsLeft = b - 1
	w = Fn5123(m, i)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = w
	e = w
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	goto b
n:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aa != 15 {
		x = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
o:
	Z = *(*int32)(unsafe.Add(a, _consts[31]))
	if Z == 0 {
		x = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
}
func Fn4318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var ap, aq, f, ar, O, e, v, o, as, at, i, j, w, P, x, k int32
	var y, z, au, A, B, C, Q, R, S, T, U, D, av, aw, E, l int32
	var ax, c, ay, p, az, q, aA, V, r, aB, F, h, W, X, Y, Z int32
	var G, aa, ab, ac, H, ad, ae, aC, n, s, I, J, K, af, ag, ah int32
	var ai, aj, L, aD, t, aE, ak, d, al, aF, N, aG, g, u, am, aH int32
	var an, aI, ao, aJ, aK, aL, aM int32
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = ap + aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(O)+12))
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	o = v | 1
	if ar != o {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = as
a:
	al = d + 1
	if al != 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = aF
o:
	aG = *(*int32)(unsafe.Add(a, uint32(N)+24))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = aG & 2147483647
d:
	m.StepsLeft = b
	return l1 + 28
n:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 12 < uint32(al) {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if int32(uint32(aH)>>(uint(d<<1)%32))&768 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = am | -2147483648
	goto d
m:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if w == 2 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if P&67108864 == 0 {
		goto s
	}
r:
	x = v
	k = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == k {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if i == y {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	au = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z != au {
		goto f
	}
	A = 0
	if z == A {
		D = A
		goto g
	}
	B = i + 16
	C = y + 16
	Q = z
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if R != S {
		goto x
	}
	T = 1
	U = Q + -1
	if U != 0 {
		B = B + T
		C = C + T
		Q = U
		goto w
	}
	D = A
g:
	if D != 0 {
		goto f
	}
v:
	if w != 2 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if av == 0 {
		goto y
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if aw&64 != 0 {
		goto h
	}
y:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = o
h:
	d = k
	goto a
i:
	if t&16384 == 0 {
		N = O
		goto o
	}
	switch w + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
		d = j
		goto a
	}
u:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = aD
	goto i
s:
	E = v
	l = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == l {
		t = P
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	if c&3 == 0 {
		h = c
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ay != 0 {
		goto C
	}
	s = c - c
D:
	if ax != s {
		goto j
	}
	I = 0
	if s == I {
		L = I
		goto k
	}
	J = i + 16
	K = c
	af = s
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ag != ah {
		goto F
	}
	ai = 1
	aj = af + -1
	if aj != 0 {
		J = J + ai
		K = K + ai
		af = aj
		goto E
	}
	L = I
k:
	if L != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	d = l
	goto a
f:
	x = x + 16
	k = k + 1
	goto t
x:
	D = R - S
	goto g
j:
	E = E + 16
	l = l + 1
	goto B
c:
	s = n - c
	goto D
b:
	W = h + -5
	X = h + -4
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 4
	Z = W + Y
	G = X + Y
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	ab = -2139062144
	if (16843008-aa|aa)&ab == ab {
		W = Z
		X = G
		goto G
	}
	ac = Z
	H = G
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 1
	ae = ac + ad
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aC != 0 {
		ac = ae
		H = H + ad
		goto H
	}
	n = ae
	goto c
C:
	p = c + 1
	if p&3 == 0 {
		h = p
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if az == 0 {
		n = p
		goto c
	}
	q = c + 2
	if q&3 == 0 {
		h = q
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aA == 0 {
		n = q
		goto c
	}
	V = 3
	r = c + V
	if r&V == 0 {
		h = r
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aB == 0 {
		n = r
		goto c
	}
	F = c + 4
	if F&3 != 0 {
		n = F
		goto c
	}
	h = F
	goto b
F:
	L = ag - ah
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ak
	d = ak
	goto a
z:
	if t&67108864 != 0 {
		d = j
		goto a
	}
	goto e
A:
	if t&4194304 == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if aE == 0 {
		goto e
	}
	d = j
	goto a
p:
	an = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(d) < uint32(an) {
		ao = d
		goto I
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if aI&64 == 0 {
		goto l
	}
	ao = an
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+28))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+ao<<4)+11)))
	if aK&6 == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aL | -2147483648
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = am & 2147483647
	goto d
l:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aM & 2147483647
	goto d
}
func Fn4356(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, e, J, h, K, r, L, i, f, s, N, O, P, c, Q, R int32
	var S, T, U, V, j, W, t, X, u, Y, Z, v, aa, ab, k, ac int32
	var w, ad, x, ae, af, ag, ah, l, ai, aj, y, ak, al, n, am, z int32
	var an, A, ao, ap, aq, ar, B, o, g, as, C, at, au, D, E, F int32
	var p, av, q, aw, ax, d, G, ay, H int32
	I = m.G0
	e = I - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch K + -6 {
	case 0:
		i = h
		goto c
	default:
	case 4:
		goto f
	}
g:
	v = 0
	m.StepsLeft = b - 1
	Fn5351(m, v, 8472805, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ac == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ad + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ag
h:
	m.G0 = e + 16
	m.StepsLeft = b
	return H
i:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 2 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l&1 == 0 {
		y = l
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, _consts[54]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+l)))
	y = aj
j:
	if y != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if am == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	A = an + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn5094(m, ao)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aq&16 != 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = ar
	o = 776
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+44))
	C = g + as + 3
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at == 1 {
		F = C
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+56))
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(D) < uint32(g) {
		goto n
	}
	E = g
o:
	F = au + C - E
m:
	p = F << 4
	av = *(*int32)(unsafe.Add(a, _consts[55]))
	q = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(p) <= uint32(av-q) {
		goto p
	}
	m.StepsLeft = b - 1
	aw = Fn3574(m, p)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = aw
	G = o | 262144
q:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	H = l1 + 28
	goto h
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(f)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+60))
	m.StepsLeft = b - 1
	c = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, e+12, N, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[31]))
	if R != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn3612(m, S, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if W == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	u = X + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if L != 6 {
		goto g
	}
	i = r + 8
	goto c
a:
	m.StepsLeft = b
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	B = s
	o = 0
	goto l
n:
	E = D
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[56])) = q + p
	d = q
	G = o
	goto q
}
func Fn4358(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, e, L, h, q, r, s, t, u, v, w, N, O, x, P, Q int32
	var y, g, R, S, z, T, i, U, k, V, W, X, c, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, A, ah, l, ai, aj, B, ak, d, al, C int32
	var am, an, D, n, j, ao, E, ap, aq, F, G, H, o, ar, p, as int32
	var at, f, I, au, av, J int32
	K = m.G0
	e = K - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + L
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch q + -8 {
	case 0:
		y = h
		goto d
	default:
		v = h
		w = q
	case 2:
		goto f
	}
g:
	if w != 0 {
		x = v
		goto h
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[31]))
	if O != 0 {
		goto b
	}
	x = 11252440
h:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4349(m, x, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = av
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return J
d:
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = R + S
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	i = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if T != i {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(z+4)))
	d = U
c:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if al&16 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	D = i
	n = 0
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+44))
	E = j + ao + 3
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ap == 1 {
		H = E
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+56))
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(F) < uint32(j) {
		goto n
	}
	G = j
o:
	H = aq + E - G
m:
	o = H << 4
	ar = *(*int32)(unsafe.Add(a, _consts[55]))
	p = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(o) <= uint32(ar-p) {
		goto p
	}
	m.StepsLeft = b - 1
	as = Fn3574(m, o)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = as
	I = n | 262144
q:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	J = l1 + 28
	goto i
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = 8
	t = r + s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if u == s {
		y = t
		goto d
	}
	v = t
	w = u
	goto g
a:
	m.StepsLeft = b
	return 0
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+60))
	m.StepsLeft = b - 1
	c = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, e+12, V, k+16)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c != 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, _consts[31]))
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn3612(m, aa, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ad&12 != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae != g {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = af + ag
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(A))) = i
e:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 2 {
		d = c
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l&1 == 0 {
		B = l
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, _consts[54]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+l)))
	B = aj
s:
	if B != 0 {
		d = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = c
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = an
	n = 2097928
	goto l
n:
	G = F
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[56])) = p + o
	f = p
	I = n
	goto q
}
func Fn4360(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, d, N, O, j, p, q, P, f, g, r, s, t, u, v, w int32
	var x, Q, R, y, S, z, h, A, T, U, V, c, W, X, Y, Z int32
	var aa, ab, k, ac, ad, B, ae, af, C, ag, ah, D, l, i, ai, E int32
	var aj, ak, F, G, H, n, al, o, am, an, e, I, ao, ap, aq, J int32
	var ar, as, K int32
	L = m.G0
	d = L - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + O
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch p + -6 {
	case 0:
		f = j
		goto d
	case 1, 2, 3:
		goto c
	case 4:
		goto h
	default:
	}
	if p == 0 {
		goto i
	}
c:
	J = 0
	m.StepsLeft = b - 1
	Fn5351(m, J, 8472805, J)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = as
j:
	m.G0 = d + 16
	m.StepsLeft = b
	return K
i:
	m.StepsLeft = b - 1
	Fn3619(m, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[31]))
	if aq != 0 {
		goto b
	}
	goto c
e:
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	A = *(*int32)(unsafe.Add(a, uint32(h)+16))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+60))
	m.StepsLeft = b - 1
	c = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, d+12, T, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, _consts[31]))
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn3612(m, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
f:
	if x != 0 {
		y = w
		goto l
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[31]))
	if R != 0 {
		goto b
	}
	y = 11252440
l:
	m.StepsLeft = b - 1
	Fn4349(m, y, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = 8
	u = s + t
	v = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if v == t {
		z = u
		goto e
	}
	w = u
	x = v
	goto f
d:
	g = l0 + N
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch r + -8 {
	case 0:
		z = g
		goto e
	default:
		w = g
		x = r
		goto f
	case 2:
		goto m
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if P != 6 {
		goto c
	}
	f = q + 8
	goto d
a:
	m.StepsLeft = b
	return 0
k:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab != 2 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if k&1 == 0 {
		B = k
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[54]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+k)))
	B = ad
n:
	if B != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3646(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if af&16 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	D = A
	l = 0
p:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+44))
	E = i + ai + 3
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aj == 1 {
		H = E
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+56))
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(F) < uint32(i) {
		goto r
	}
	G = i
s:
	H = ak + E - G
q:
	n = H << 4
	al = *(*int32)(unsafe.Add(a, _consts[55]))
	o = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(n) <= uint32(al-o) {
		goto t
	}
	m.StepsLeft = b - 1
	am = Fn3574(m, n)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = am
	I = l | 262144
u:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	K = l1 + 28
	goto j
o:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = ah
	l = 2097928
	goto p
r:
	G = F
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[56])) = o + n
	e = o
	I = l
	goto u
}
func Fn4408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, e, H, I, J, K, k, L, l, N, n, O, P, o int32
	var p, Q, R, S, T, q, U, h, V, r, W, s, X, Y, d, Z int32
	var aa, ab, ac, ad, t, u, ae, af, i, ag, v, ah, ai, aj, ak, al int32
	var am, w, an, ao, ap, x, y, aq, z, A, B, ar, as, at, au, C int32
	var f, av, aw, ax, j, ay, D, az, E, aA, aB, aC, g int32
	F = m.G0
	c = F - 32
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch H + -6 {
	case 0:
		goto j
	default:
		d = e
	case 4:
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa < 0 {
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ab != 1 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8504084, 0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + ad
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 4
	u = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	ae = *(*int32)(unsafe.Add(a, _consts[31]))
	if ae == u {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = af
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
k:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	p = o + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if Q != 6 {
		d = p
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + T
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if V == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	s = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	g = l1 + 28
	goto c
j:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if L == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	n = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn5416(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	g = l1 + 28
	goto c
a:
	m.StepsLeft = b
	return 0
b:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ay == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	E = az + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
h:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aC + 28
	goto c
e:
	ap = *(*int32)(unsafe.Add(a, _consts[31]))
	if ap != 0 {
		goto n
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x != 10 {
		z = d
		A = x
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	z = y + 8
	A = aq
o:
	B = A & 255
	switch B {
	case 0:
		C = 8464064
		goto i
	default:
	case 2:
		goto p
	case 3:
		goto q
	case 8:
		goto r
	}
	m.StepsLeft = b - 1
	au = Fn3416(m, B)
	a = m.M
	b = m.StepsLeft
	f = au
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn5353(m, 8458756, c)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
n:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = 0
	goto b
m:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if v&65280 == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
s:
	m.StepsLeft = b - 1
	ai = Fn3452(m, c+8, c+28, 1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + am
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto e
i:
	f = C
	goto d
q:
	C = 8477836
	goto i
p:
	f = 8481809
	goto d
r:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	f = at + 16
	goto d
}
func Fn4416(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, H, u, aq, ar, c, as, v, at, I, w, J, au, g, av, aw int32
	var ax, ay, az, aA, i, aB, K, aC, aD, L, N, aE, O, aF, d, aG int32
	var j, aH, P, Q, x, y, R, S, aI, aJ, T, k, U, l, V, n int32
	var aK, W, aL, aM, X, Y, aN, Z, aO, e, aP, o, aQ, aa, ab, z int32
	var A, ac, ad, aR, aS, ae, p, af, q, ag, B, ah, aT, aU, aV, aW int32
	var h, C, aX, aY, D, aZ, a0, a1, E, f, a2, r, a3, ai, aj, F int32
	var G, ak, al, a4, a5, am, s, an, t, ao, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh int32
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	u = H + -8
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if int32(uint32(aq)>>(uint(as)%32))&1 != 0 {
		m.StepsLeft = b
		return l1 + 28
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v&29360128 == 0 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if at != 8 {
		goto c
	}
	I = H + -12
	if v&4194304 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(I)))
	if v&524288 != 0 {
		goto o
	}
	J = w + 4
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	g = J
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J+au<<3) <= uint32(g) {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if av&8 == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	m.StepsLeft = b - 1
	az = Fn3592(m, aw, ay)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto d
	}
b:
	m.StepsLeft = b
	return l1 + 28
k:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn3594(m, bf, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return bh
o:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	m.StepsLeft = b - 1
	bd = Fn3592(m, w, bc)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto k
	}
	goto b
c:
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if B&4096 == 0 {
		goto r
	}
	ah = 0
	m.StepsLeft = b - 1
	aT = Fn3538(m, c, ah, ah)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto b
	}
r:
	if B&32768 == 0 {
		goto h
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aV != 8 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	h = aW
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if aX != 8 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = aY
m:
	f = E
u:
	if f == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if r == f {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a3&1 == 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)+268))
	if ai != 0 {
		goto w
	}
	ao = 0
x:
	if ao != 0 {
		goto b
	}
h:
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	m.StepsLeft = b - 1
	a9 = Fn3578(m, B, c, int32(uint32(a8)>>31), 0)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto b
	}
	goto k
n:
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aK&32 == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(aL) <= uint32(int32(uint32(W+-1)>>2)) {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, _consts[54]))
	X = *(*int32)(unsafe.Add(a, uint32(aM+W)))
	if X != 0 {
		e = X
		goto i
	}
z:
	m.StepsLeft = b - 1
	Y = Fn4822(m, n, 0, 128)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if Y != 0 {
		e = Y
		goto i
	}
	goto c
d:
	g = g + 8
	goto p
q:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aB&32 == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(aC) <= uint32(int32(uint32(K+-1)>>2)) {
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, _consts[54]))
	L = *(*int32)(unsafe.Add(a, uint32(aD+K)))
	if L != 0 {
		d = L
		goto j
	}
B:
	m.StepsLeft = b - 1
	N = Fn4822(m, i, 0, 128)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if N != 0 {
		d = N
		goto j
	}
	goto d
a:
	m.StepsLeft = b
	return 0
j:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if j == d {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aH&1 == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+268))
	if P != 0 {
		goto D
	}
	V = 0
E:
	if V != 0 {
		goto b
	}
	goto d
A:
	m.StepsLeft = b - 1
	O = Fn4831(m, i, 388)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if O == 0 {
		goto d
	}
	d = O
	goto j
e:
	V = l
	goto E
C:
	T = j
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = base.B2i32(k == d)
	if k == d {
		l = U
		goto e
	}
	if k != 0 {
		T = k
		goto F
	}
	l = U
	goto e
D:
	Q = P + 1
	x = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = Q + -1
	R = 0
	S = base.B2i32(y != R)
	if y == R {
		l = S
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)+284))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+x)))
	if aJ != d {
		Q = y
		x = x + 4
		goto G
	}
	l = S
	goto e
i:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if o == e {
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aQ&1 == 0 {
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+268))
	if aa != 0 {
		goto I
	}
	ag = 0
J:
	if ag != 0 {
		goto b
	}
	goto c
y:
	m.StepsLeft = b - 1
	Z = Fn4831(m, n, 388)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if Z == 0 {
		goto c
	}
	e = Z
	goto i
f:
	ag = q
	goto J
H:
	ae = o
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = base.B2i32(p == e)
	if p == e {
		q = af
		goto f
	}
	if p != 0 {
		ae = p
		goto K
	}
	q = af
	goto f
I:
	ab = aa + 1
	z = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = ab + -1
	ac = 0
	ad = base.B2i32(A != ac)
	if A == ac {
		q = ad
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+284))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+z)))
	if aS != e {
		ab = A
		z = z + 4
		goto L
	}
	q = ad
	goto f
l:
	f = 0
	goto u
t:
	if C != 0 {
		E = C
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D == 0 {
		goto M
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aZ != 1 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if a0 != 0 {
		E = 0
		goto m
	}
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	h = a1
	goto s
g:
	ao = t
	goto x
v:
	am = r
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = base.B2i32(s == f)
	if s == f {
		t = an
		goto g
	}
	if s != 0 {
		am = s
		goto N
	}
	t = an
	goto g
w:
	aj = ai + 1
	F = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = aj + -1
	ak = 0
	al = base.B2i32(G != ak)
	if G == ak {
		t = al
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+284))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+F)))
	if a5 != f {
		aj = G
		F = F + 4
		goto O
	}
	t = al
	goto g
}
func Fn4525(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, z, A, B, C, D, f, l, E, F, G, d, n, H, I int32
	var h, J, o, K, p, L, N, e, O, P, q, Q, i, R, r, S int32
	var s, T, U, g, j, V, t, W, X, k, Y, u, Z, v, aa, ab int32
	var ac, w, ad, ae, x int32
	var af, ag int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if y&2 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn4515(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return z
f:
	m.StepsLeft = b - 1
	Fn5095(m, c+56)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+72)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + D
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if F&16 == 0 {
		goto g
	}
	if l&255 != 12 {
		d = f
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	d = G
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if H != 1 {
		goto i
	}
	if n&255 == 10 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8, 8494328, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	if o&65280 == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if R == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	s = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 4
	ac = *(*int32)(unsafe.Add(a, uint32(c)+108))
	w = ac + 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = w
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + ae
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
g:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if l&255 != 10 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	if t&65280 == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
m:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if Y == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Z + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	goto d
n:
	m.StepsLeft = b - 1
	e = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	af = *(*int64)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	q = e
	goto e
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	q = N
	goto e
i:
	if n&255 != 10 {
		goto n
	}
	goto c
l:
	ag = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	goto k
}
func Fn4532(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, z, A, B, C, D, o, d, g, E, F, e, G, H, I, J int32
	var f, p, i, j, K, q, L, N, O, r, P, s, Q, R, t, S int32
	var k, T, U, h, l, V, u, W, X, n, Y, v, Z, w, aa, ab int32
	var ac, x, ad, ae, af, y int32
	var ag, ah int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if z&2 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	A = Fn4515(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = c
	return A
e:
	m.StepsLeft = c - 1
	Fn5095(m, b+56)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b+72)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if F&16 == 0 {
		goto f
	}
	if g == 10 {
		goto g
	}
	if g != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
h:
	m.StepsLeft = c - 1
	e = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ag
	t = e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
b:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if T != 10 {
		h = k
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	h = U + 8
j:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	if u&65280 == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
k:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if Y == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Z + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = c - 1
	Fn5094(m, aa)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if ac != 4 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x <= ad {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
d:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ae == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + af
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
a:
	m.StepsLeft = c
	return 0
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	t = R
	goto i
f:
	if g != 0 {
		f = d
		p = g
		goto n
	}
	m.StepsLeft = c - 1
	Fn3627(m, o, l0)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	f = 11252440
	p = J
n:
	if p&255 != 10 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if q&65280 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = L + 1
	goto b
o:
	ah = *(*int64)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if O == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto m
}
func Fn4534(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, B, C, D, E, F, o, d, g, G, H, e, I, J, K, L int32
	var f, p, i, j, N, q, O, P, Q, r, R, s, S, T, t, u int32
	var v, w, U, V, k, x, W, h, l, X, n, Y, Z, y, z, aa int32
	var ab, ac, A int32
	var ad, ae int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if B&2 == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	C = Fn4515(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = c
	return C
d:
	m.StepsLeft = c - 1
	Fn5095(m, b+56)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b+72)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	if H&16 == 0 {
		goto e
	}
	if g == 10 {
		goto f
	}
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
g:
	m.StepsLeft = c - 1
	e = Fn5391(m)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	ad = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ad
	t = e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if w != 0 {
		k = v
		x = w
		goto i
	}
	m.StepsLeft = c - 1
	Fn3627(m, u, l0)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	k = 11252440
	x = V
i:
	if x&255 != 10 {
		h = k
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	h = W + 8
j:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	if n&65280 == 0 {
		y = n
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	y = Z
k:
	if y&255 != 4 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z <= aa {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ab == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ac
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
a:
	m.StepsLeft = c
	return 0
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	t = T
	goto h
e:
	if g != 0 {
		f = d
		p = g
		goto n
	}
	m.StepsLeft = c - 1
	Fn3627(m, o, l0)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	f = 11252440
	p = L
n:
	if p&255 != 10 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if q&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
	goto b
o:
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if Q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto m
}
func Fn4572(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, h, l, n, B, C, D, E, o, F, G, H, p, g, q, i int32
	var r, I, J, c, K, L, N, s, t, j, O, P, Q, R, S, T int32
	var U, V, W, X, Y, d, e, Z, aa, u, ab, v, w, ac, x, ad int32
	var y, ae, af, f int32
	var k, ag, z float64
	A = m.G0
	h = A - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = l & -2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if B != 1 {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch C {
	case 0:
		goto i
	case 1:
		goto g
	default:
	}
f:
	m.StepsLeft = b - 1
	F = Fn3625(m, h+12, n, 3, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = H
	g = F
j:
	q = 1
	if p&q != 0 {
		goto k
	}
	i = 0
	if g == i {
		e = i
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if uint32(r) < 2 {
		e = i
		goto c
	}
	if r != 10 {
		e = 1
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	e = base.B2i32(J != 1)
c:
	Z = *(*int32)(unsafe.Add(a, _consts[31]))
	if Z == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aa
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return f
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(E+n+4)))
	if o != 0 {
		p = l
		g = o
		goto j
	}
	goto f
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(D&15+-1) {
		goto f
	}
	goto g
e:
	m.StepsLeft = b
	return 0
k:
	if g == 0 {
		e = q
		goto c
	}
	c = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch K + -3 {
	case 0:
		goto d
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	default:
	}
u:
	d = 0
a:
	e = d ^ 1
	goto c
d:
	d = 1
	goto a
t:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	c = Y + 8
	goto m
s:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	d = base.B2i32(X != 0)
	goto a
r:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+72))
	if T == 50 {
		goto d
	}
	m.StepsLeft = b - 1
	U = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	d = U
	goto a
q:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	d = base.B2i32(Q != 0)
	goto a
p:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if 1 < uint32(t) {
		goto d
	}
	j = 0
	if t == j {
		d = j
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if O == 48 {
		d = j
		goto a
	}
	goto d
o:
	k = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(k, k) != 0 {
		z = k
		goto v
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	ag = *(*float64)(unsafe.Add(a, uint32(c)))
	z = ag
v:
	if base.F64_ne(z, float64(0)) != 0 {
		goto d
	}
	goto u
n:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(L != 0)
	goto a
l:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if u == 18 {
		goto w
	}
	if u == 34 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto y
	}
	v = 2
z:
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = v
	f = l1 + 28
	goto b
h:
	m.StepsLeft = b - 1
	ae = Fn3659(m, l0, y)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	f = ae
	goto b
x:
	if e != 0 {
		goto A
	}
	f = l1 + 56
	goto b
w:
	if e == 0 {
		goto B
	}
	f = l1 + 56
	goto b
y:
	v = 3
	goto z
B:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if ac != 1 {
		f = w
		goto b
	}
	y = w
	goto h
A:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if ad != 1 {
		f = x
		goto b
	}
	y = x
	goto h
}
func Fn4928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, f, h, g, n, z, o, i, A, B, d, C, D, E, j int32
	var p, k, F, G, e, H, I, q, r, J, K, L, N, O, P, l int32
	var Q, R, S, T, U, V, W, X, s, Y, Z, aa, ab, t, ac, ad int32
	var ae, af, c int32
	var ag, ah, u, ai, aj, v, ak, al, w float64
	if l0 == 53 {
		goto g
	}
	if l0 != 8 {
		goto h
	}
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if x != 7 {
		y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
		m.StepsLeft = b
		return base.B2i32(y == 7)
	}
c:
	m.StepsLeft = b
	return 1
h:
	f = 0
	if 12 < uint32(l0) {
		c = f
		goto a
	}
	if int32(1)<<(uint(l0)%32)&7934 == 0 {
		c = f
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if h == 7 {
		goto i
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if g == 7 {
		goto c
	}
	n = l0 + -9
	if 2 < uint32(n) {
		goto j
	}
	if h != 6 {
		j = g
		goto e
	}
	if g != 6 {
		goto f
	}
	c = f
a:
	m.StepsLeft = b
	return c
e:
	if j&255 != 6 {
		goto k
	}
	p = 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < F {
		c = p
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	e = 0
	m.StepsLeft = b - 1
	H = Fn5102(m, k+16, G, e, e, e, e, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		c = p
		goto a
	}
k:
	q = l0 & 14
	if q == 6 {
		goto l
	}
	if 2 < uint32(n) {
		goto m
	}
l:
	r = 1
	m.StepsLeft = b - 1
	J = Fn4927(m, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		c = r
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn4927(m, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		c = r
		goto a
	}
m:
	switch l0 + -4 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if l0 == 12 {
		goto p
	}
	if q != 6 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Y != 4 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = Z
r:
	if t < 0 {
		goto c
	}
d:
	c = 0
	goto a
f:
	o = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < A {
		c = o
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = 0
	m.StepsLeft = b - 1
	C = Fn5102(m, i+16, B, d, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		c = o
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	j = E
	goto e
j:
	if h != 6 {
		j = g
		goto e
	}
	goto f
i:
	if l0 != 1 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if z != 7 {
		goto c
	}
	c = f
	goto a
b:
	m.StepsLeft = b
	return 0
o:
	l = 1
	m.StepsLeft = b - 1
	Q = Fn4927(m, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		c = l
		goto a
	}
	m.StepsLeft = b - 1
	S = Fn4927(m, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		c = l
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if U != 4 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = V
t:
	if s != 0 {
		goto d
	}
	c = l
	goto a
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O != 5 {
		goto u
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = ag
v:
	if base.F64_eq(u, float64(0)) != 0 {
		goto c
	}
	goto d
u:
	m.StepsLeft = b - 1
	ah = Fn5122(m, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	u = ah
	goto v
s:
	m.StepsLeft = b - 1
	W = Fn5109(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	s = W
	goto t
p:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ac != 5 {
		goto w
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = ai
x:
	if base.F64_ne(v, float64(0)) != 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ae != 5 {
		goto y
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = ak
z:
	if base.F64_lt(w, float64(0)) != 0 {
		goto c
	}
	goto d
q:
	m.StepsLeft = b - 1
	aa = Fn5109(m, l2, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	t = aa
	goto r
w:
	m.StepsLeft = b - 1
	aj = Fn5122(m, l1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	v = aj
	goto x
y:
	m.StepsLeft = b - 1
	al = Fn5122(m, l2)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	w = al
	goto z
}
func Fn4941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, S, T, aP, U, aQ, aR, aS, g, t, V, aT, W, aU, aV, aW int32
	var l, X, Y, aX, Z, aY, h, u, aa, f, ab, aZ, ac, ad, ae, v int32
	var w, x, a0, a1, af, ag, ah, y, a2, z, A, a3, ai, a4, a5, B int32
	var aj, ak, al, am, a6, a7, C, D, a8, an, E, ao, n, o, a9, ap int32
	var ba, bb, aq, F, ar, G, H, as, bc, bd, at, be, au, av, bf, bg int32
	var I, J, bh, aw, K, ax, p, q, bi, ay, bj, bk, az, L, aA, N int32
	var O, aB, bl, d, e, bm, P, Q, bn, aC, i, R, bo, bp, aD, bq int32
	var aE, r, br, aF, aG, aH, bs, aI, j, bt, aJ, s, bu, bv, aK, aL int32
	var aM, bw, aN, aO, bx, c int32
	_, _ = a6, bf
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+256))
	aP = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if k != aP {
		g = k
		t = S
		goto i
	}
	U = 16
	m.StepsLeft = b - 1
	aQ = Fn5150(m, l1+U, k, T+U, k)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto w
	}
	h = 1
b:
	u = *(*int32)(unsafe.Add(a, _consts[59]))
	if u == 0 {
		goto x
	}
	aa = 0
	switch h {
	case 0:
		goto y
	case 1:
		goto z
	default:
		c = aa
	}
a:
	m.StepsLeft = b
	return c
i:
	V = *(*int32)(unsafe.Add(a, uint32(t)+260))
	aT = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if g != aT {
		l = g
		X = t
		goto j
	}
	W = 16
	m.StepsLeft = b - 1
	aU = Fn5150(m, l1+W, g, V+W, g)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto A
	}
	h = 2
	goto b
w:
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = aS
	t = aR
	goto i
j:
	Y = *(*int32)(unsafe.Add(a, uint32(X)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if l != aX {
		goto k
	}
	Z = 16
	m.StepsLeft = b - 1
	aY = Fn5150(m, l1+Z, l, Y+Z, l)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto k
	}
	h = 3
	goto b
A:
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = aW
	X = aV
	goto j
k:
	h = 0
	goto b
l:
	e = 0
	if d == e {
		c = e
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, _consts[60]))
	if bm&256 != 0 {
		c = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if P&2048 != 0 {
		c = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if bn&2 != 0 {
		c = e
		goto a
	}
	if P&1 != 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, _consts[59]))
	if P&4 != 0 {
		goto B
	}
	i = Q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == aC {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if R == 0 {
		c = e
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if bo&2 != 0 {
		i = R
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	aD = Fn5197(m, bp, R)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto d
	}
	if aD != 0 {
		i = aD
		goto m
	}
	c = e
	goto a
n:
	d = 0
	goto l
o:
	bl = *(*int32)(unsafe.Add(a, uint32(aB)))
	d = bl
	goto l
e:
	as = 0
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if bc&64 != 0 {
		c = as
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	at = Fn5197(m, bd, l1)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto d
	}
	if at == 0 {
		c = as
		goto a
	}
	au = at + 128
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if av != 0 {
		I = av
		goto C
	}
	m.StepsLeft = b - 1
	bf = Fn5285(m, l2)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = bg
C:
	J = *(*int32)(unsafe.Add(a, uint32(au)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(J+(bh|I)<<2)))
	if aw == -1 {
		goto p
	}
	K = J + aw
	ax = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if ax == l2 {
		N = K
		goto q
	}
	p = K
	q = ax
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bi != I {
		goto f
	}
	if q == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ay != bj {
		goto f
	}
	m.StepsLeft = b - 1
	bk = Fn7207(m, q+16, l2+16, ay)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		N = p
		goto q
	}
f:
	az = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if az == -1 {
		goto p
	}
	L = J + az
	aA = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aA != l2 {
		p = L
		q = aA
		goto D
	}
	N = L
q:
	O = N
E:
	if O == 0 {
		goto n
	}
	aB = O
	goto o
x:
	if h != 0 {
		c = 0
		goto a
	}
	goto e
r:
	al = ak + 128
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am != 0 {
		C = am
		goto F
	}
	m.StepsLeft = b - 1
	a6 = Fn5285(m, l2)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = a7
F:
	D = *(*int32)(unsafe.Add(a, uint32(al)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = *(*int32)(unsafe.Add(a, uint32(D+(a8|C)<<2)))
	if an == -1 {
		goto s
	}
	E = D + an
	ao = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ao == l2 {
		G = E
		goto t
	}
	n = E
	o = ao
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a9 != C {
		goto g
	}
	if o == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ap != ba {
		goto g
	}
	m.StepsLeft = b - 1
	bb = Fn7207(m, o+16, l2+16, ap)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		G = n
		goto t
	}
g:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aq == -1 {
		goto s
	}
	F = D + aq
	ar = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if ar != l2 {
		n = F
		o = ar
		goto G
	}
	G = F
t:
	H = G
H:
	if H != 0 {
		aB = H
		goto o
	}
	goto n
z:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[62]))
	if A == z {
		B = z
		goto h
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+6)))
	if a3&64 != 0 {
		B = z
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, _consts[59]))
	if ai != 0 {
		goto I
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aj = base.B2i32(a4 != 0)
J:
	if aj == 0 {
		c = aa
		goto a
	}
	ak = u
	goto r
y:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if f != aZ {
		goto e
	}
	ac = 16
	ad = l1 + ac
	ae = ab + ac
	if ad != ae {
		goto K
	}
	y = 0
u:
	if y != 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[59]))
	ak = a2
	goto r
K:
	v = ad
	w = ae
	x = f
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto M
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	af = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[49]))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[49]))))
	if ag == ah {
		v = v + af
		w = w + af
		x = x + -1
		goto L
	}
	y = ag - ah
	goto u
M:
	y = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto u
h:
	aj = B
	goto J
I:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	B = base.B2i32(a5&2 == 0)
	goto h
s:
	H = 0
	goto H
d:
	m.StepsLeft = b
	return 0
p:
	O = 0
	goto E
c:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if 6 < uint32(aE) {
		goto N
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	aG = 1
	if aF&65280 == 0 {
		c = aG
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aH&128 == 0 {
		goto O
	}
	if aH&15 != 8 {
		aO = aG
		goto v
	}
O:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs + aI
	m.StepsLeft = b
	return aI
B:
	if Q != aC {
		c = e
		goto a
	}
	goto c
v:
	m.StepsLeft = b - 1
	Fn5099(m, l0)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto d
	}
	c = aO
	goto a
N:
	if aE != 7 {
		c = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = m.G0
	aJ = 16
	s = bt - aJ
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 50
	m.StepsLeft = b - 1
	bu = Fn5009(m, j, s+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = s + aJ
	if bu == 0 {
		c = e
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	aL = 1
	if aK&65280 == 0 {
		c = aL
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aM&128 == 0 {
		goto P
	}
	if aM&15 != 8 {
		aO = aL
		goto v
	}
P:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw + aN
	m.StepsLeft = b
	return aN
}
func Fn4987(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, i, u, v, c, f, w, x, y, z, A, B, j, C, D int32
	var E, k, l, F, d, g, G, H, I, J, K, n, L, N, e, h int32
	var O, P, Q, o, R, S, T, U, V, p, W, X, Y, q, Z, r int32
	var aa, ab int32
	_, _, _, _ = C, L, R, W
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch s + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	case 3:
		goto l
	}
a:
	m.StepsLeft = b
	return
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if Y == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn5094(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
l:
	E = 28
	k = *(*int32)(unsafe.Add(a, _consts[62]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+64))
	F = *(*int32)(unsafe.Add(a, uint32(k)+60))
	d = l + F*E + -28
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
	if g == 58 {
		goto e
	}
	if g == 137 {
		goto e
	}
	if g != 103 {
		goto n
	}
e:
	d = d + -28
	goto m
k:
	t = 28
	i = *(*int32)(unsafe.Add(a, _consts[62]))
	u = *(*int32)(unsafe.Add(a, uint32(i)+60))
	v = *(*int32)(unsafe.Add(a, uint32(i)+64))
	c = u*t + v + -16
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if f == 137 {
		goto p
	}
	if f != 58 {
		goto q
	}
p:
	c = c + -28
	goto o
q:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	if w != 2 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != y {
		goto d
	}
	switch f + -14 {
	case 0, 38:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 16, 17, 18, 19, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto d
	case 8, 9, 10, 11, 12, 13, 14, 15, 20, 21, 24, 25:
		goto f
	case 22, 23, 26, 27:
		goto g
	default:
	}
	switch f + -132 {
	case 0, 1:
		goto f
	case 2, 3:
		goto g
	default:
	}
d:
	j = 0
	m.StepsLeft = b - 1
	C = Fn4918(m, j, 70, l0, j)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(c+15))) = uint8(B)
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+15))) = uint8(z)
	A = f + -2
	*(*uint8)(unsafe.Add(a, uint32(c+12))) = uint8(A)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
n:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d+27))))
	if G != 4 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+12)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H != I {
		goto h
	}
	if g != 184 {
		goto r
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(d+24))) = uint8(J)
s:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(d+27))) = uint8(K)
	m.StepsLeft = b
	return
h:
	e = d
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(l) {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	switch h + -98 {
	case 0, 3:
		goto u
	case 1, 2:
		goto c
	default:
	}
	if h != 155 {
		goto c
	}
u:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e+25))))
	if O != 4 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if P != Q {
		goto c
	}
	o = 0
	m.StepsLeft = b - 1
	R = Fn4918(m, o, 70, l0, o)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = b
	return
v:
	n = 0
	m.StepsLeft = b - 1
	L = Fn4918(m, n, 70, l0, n)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	m.StepsLeft = b
	return
r:
	if g&252 == 204 {
		goto v
	}
	goto s
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+27))))
	if T != 4 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+12)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U != V {
		goto i
	}
	if h != 68 {
		goto a
	}
	p = 0
	m.StepsLeft = b - 1
	W = Fn4918(m, p, 70, l0, p)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	m.StepsLeft = b
	return
i:
	e = e + -28
	goto t
}
func Fn5212(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, f, w, x, e, g, h, y, z, A, i, j, B int32
	var C, D, k, E, F, G, l, d, n, H, I, J, K, L, o, p int32
	var q, N, r, s, O, P, Q, R, S int32
	t = m.G0
	c = t - 48
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u&8 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) <= uint32(v) {
		goto e
	}
	if uint32(l1) < 9 {
		f = 8
		goto f
	}
	if 33554433 <= uint32(l1) {
		goto g
	}
	f = int32(2) << (uint(base.I32_clz(l1+-1)^31) % 32)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
e:
	m.StepsLeft = b - 1
	Fn5204(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
h:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8558810, c+16)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8558810, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8558810, c+32)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l2 == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) <= uint32(x) {
		goto b
	}
	if uint32(l1) < 9 {
		e = 8
		goto k
	}
	if 33554433 <= uint32(l1) {
		goto i
	}
	e = int32(2) << (uint(base.I32_clz(l1+-1)^31) % 32)
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if y&128 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	z = Fn5423(m, h+g<<2, e<<4|8)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = z
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k - E<<2
	goto b
a:
	m.StepsLeft = b
	return
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) <= uint32(F) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(l1) < 9 {
		d = 8
		goto n
	}
	if 33554433 <= uint32(l1) {
		goto h
	}
	d = int32(2) << (uint(base.I32_clz(l1+-1)^31) % 32)
n:
	n = d << 5
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&128 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	I = Fn5420(m, n)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = I
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	p = o + d<<3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q - d<<1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = N * 24
	if r == q {
		goto q
	}
	base.MemoryCopy(m, p, l, r)
q:
	s = l + G<<2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if O&128 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn7239(m, s)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn5208(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	i = g << 2
	j = 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	C = Fn5418(m, h+i, e<<(uint(j)%32)|8, B<<(uint(j)%32)-i)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = C
	goto m
o:
	m.StepsLeft = b - 1
	K = Fn5415(m, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = K
	goto p
r:
	m.StepsLeft = b - 1
	Fn5416(m, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, E, F, c, G, H, I, e, J, K, L, N, O, P int32
	var Q, g, R, S, n, T, U, V, W, o, p, q, d, X, r, Y int32
	var Z, aa, s, t, ab, ac, ad, ae, u, v, w, x, y, h, i, z int32
	var A, af, ag, ah, ai, B, f, C, D int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j&4 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) <= uint32(l1) {
		goto j
	}
	l = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+l1<<4)+8)))
	if F == l {
		goto c
	}
	D = l
k:
	m.StepsLeft = b
	return D
e:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	D = f
	goto k
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = l1 << 4
	w = u + v
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(x) {
		goto f
	}
	y = x << 4
	h = v - y
	i = u + y
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	h = h + -16
	i = i + 16
	goto l
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = o * 24
	d = p + q
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = (X | l1) << 2
	Y = *(*int32)(unsafe.Add(a, uint32(p+r)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(Z+r))) = q
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 < aa {
		goto m
	}
	s = l1 + 1
	if s < l1 {
		goto n
	}
	t = s
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	B = ac
	f = d
	C = ad
	goto e
i:
	if j&8 == 0 {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e) <= uint32(l1) {
		goto q
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if J&128 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	K = Fn5420(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
g:
	R = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = g - S<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(n+-8))) = -1
	goto d
c:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto d
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(G) <= uint32(int32(uint32(c)>>1)) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5203(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
h:
	if uint32(k) < uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto c
a:
	m.StepsLeft = b
	return 0
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(U) < uint32(V) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
q:
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
r:
	if e != 8 {
		goto s
	}
	m.StepsLeft = b - 1
	N = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = N
	goto g
s:
	m.StepsLeft = b - 1
	P = Fn5415(m, e<<4|8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto g
n:
	t = 2147483647
	goto o
f:
	z = 1
	A = l1 + z
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = af + z
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	B = ag
	f = w
	C = ah
	goto e
}
func Fn5243(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, F, o, G, c, H, I, J, d, K, L, N, O, P, Q int32
	var R, g, S, T, p, U, q, V, r, s, e, W, X, Y, Z, aa int32
	var t, u, v, f, ab, w, ac, ad, ae, x, y, af, z, A, B, C int32
	var h, i, D, E, ag, j, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l&4 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) <= uint32(l1) {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = F + l1<<4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if G == 0 {
		goto c
	}
	k = o
e:
	m.StepsLeft = b
	return k
f:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	k = j
	goto e
d:
	z = l1 << 4
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(B) {
		goto g
	}
	C = B << 4
	h = z - C
	i = A + C
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	h = h + -16
	i = i + 16
	goto l
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = t * 24
	f = u + v
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = (ab | l1) << 2
	ac = *(*int32)(unsafe.Add(a, uint32(u+w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ad+w))) = v
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 < ae {
		goto m
	}
	x = l1 + 1
	if x < l1 {
		goto n
	}
	y = x
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
m:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = af + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	j = f
	goto f
j:
	if l&8 == 0 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(d) <= uint32(l1) {
		goto q
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if K&128 == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	L = Fn5420(m, d<<4|8)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
h:
	S = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = g - T<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(p+-8))) = -1
	goto d
c:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
k:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(c) {
		goto d
	}
	if uint32(c) <= uint32(int32(uint32(l1)>>1)) {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(H) <= uint32(int32(uint32(c)>>1)) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5203(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
i:
	if uint32(n) < uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c << 1
	goto c
a:
	m.StepsLeft = b
	return 0
p:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = q + (V|l1)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == -1 {
		goto t
	}
	e = q + s
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if W != l1 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if X == 0 {
		k = e
		goto e
	}
u:
	r = e + 12
	goto s
q:
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
r:
	if d != 8 {
		goto v
	}
	m.StepsLeft = b - 1
	O = Fn5399(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = O
	goto h
v:
	m.StepsLeft = b - 1
	Q = Fn5415(m, d<<4|8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Q
	goto h
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(Y) < uint32(Z) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
n:
	y = 2147483647
	goto o
g:
	D = 1
	E = l1 + D
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ag + D
	j = A + z
	goto f
}
func Fn5290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, j, g, d, F, e, af, ag, ah, ai, aj, ak, al, am, f int32
	var an, G, k, ao, H, l, ap, I, n, aq, J, o, ar, K, p, as int32
	var L, N, at, q, i, au, O, av, P, Q, r, aw, s, ax, t, u int32
	var v, R, S, T, U, V, w, W, ay, X, Y, x, az, y, aA, z int32
	var A, B, Z, aa, ab, ac, ad, C, h, aB, ae, aC, D int32
	_ = au
	E = 0
	c = 5381
	j = E
	g = E
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + j
	F = l1 + g
	if !(uint32(F) < 8) {
		e = 33
		af = int32(*(*int8)(unsafe.Add(a, uint32(d))))
		ag = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
		ah = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
		ai = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
		aj = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
		ak = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
		al = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
		am = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
		c = (((((((c*e+af)*e+ag)*e+ah)*e+ai)*e+aj)*e+ak)*e+al)*e + am
		j = j + 8
		g = g + -8
		goto l
	}
	f = l0 - g
	switch F {
	default:
		q = c
	case 1:
		goto m
	case 2:
		K = c
		p = f
		goto b
	case 3:
		goto n
	case 4:
		I = c
		n = f
		goto c
	case 5:
		goto o
	case 6:
		G = c
		k = f
		goto d
	case 7:
		goto p
	}
q:
	i = q | -2147483648
	au = 0
	O = *(*int32)(unsafe.Add(a, _consts[63]))
	av = *(*int32)(unsafe.Add(a, _consts[64]))
	P = O + (q|av)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == -1 {
		goto s
	}
	r = O + Q
	aw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aw != i {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ax != l1 {
		goto e
	}
	t = 0
	if l1 == t {
		w = t
		goto f
	}
	u = s + 16
	v = l0
	R = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if S != T {
		goto u
	}
	U = 1
	V = R + -1
	if V != 0 {
		u = u + U
		v = v + U
		R = V
		goto t
	}
	w = t
f:
	if w == 0 {
		D = s
		goto a
	}
e:
	P = r + 12
	goto r
g:
	at = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	q = L*33 + at
	goto q
b:
	as = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	L = K*33 + as
	N = p + 1
	goto g
h:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	K = J*33 + ar
	p = o + 1
	goto b
c:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	J = I*33 + aq
	o = n + 1
	goto h
i:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	I = H*33 + ap
	n = l + 1
	goto c
d:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	H = G*33 + ao
	l = k + 1
	goto i
p:
	an = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	G = c*33 + an
	k = l0 - g + 1
	goto d
m:
	L = c
	N = f
	goto g
n:
	J = c
	o = f
	goto h
o:
	H = c
	l = f
	goto i
a:
	m.StepsLeft = b
	return D
s:
	W = *(*int32)(unsafe.Add(a, _consts[65]))
	ay = *(*int32)(unsafe.Add(a, _consts[66]))
	X = W + (ay|i)<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == -1 {
		goto w
	}
	x = W + Y
	az = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if az != i {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aA != l1 {
		goto j
	}
	z = 0
	if l1 == z {
		C = z
		goto k
	}
	A = y + 16
	B = l0
	Z = l1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aa != ab {
		goto y
	}
	ac = 1
	ad = Z + -1
	if ad != 0 {
		A = A + ac
		B = B + ac
		Z = ad
		goto x
	}
	C = z
k:
	if C == 0 {
		D = y
		goto a
	}
j:
	X = x + 12
	goto v
u:
	w = S - T
	goto f
w:
	m.StepsLeft = b - 1
	h = Fn5415(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	ae = h + 16
	if l1 == 0 {
		goto A
	}
	base.MemoryCopy(m, ae, l0, l1)
A:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = i
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+l1))) = uint8(aC)
	D = h
	goto a
y:
	C = aa - ab
	goto k
z:
	m.StepsLeft = b
	return 0
}
func Fn5381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, q, d, r, D, s, t, e, g, h, i, u, v, E, j, k int32
	var l, w, F, n, x, G, f, o, H, I, y, J, z, K, L, N int32
	var O, c, A, B, P, Q, R, p, S, T, U, V, W, X, Y, Z int32
	var aa int32
	var ab float64
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = C + l3
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = q
	d = l1 + 352
	if l3 != 1 {
		goto f
	}
	r = d + int32(uint32(l2)>>3)&536870908
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = D & base.I32_rotl(int32(-2), l2)
	o = l2 + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l1+l2<<2)+416)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if H != o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if l1 == I {
		goto c
	}
	if q != 511 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if J != l1 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if K != l1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	c = O + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = c
	ab = *(*float64)(unsafe.Add(a, uint32(l0)+184))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if base.F64_gt(base.F64_add(ab, float64(0.1)), base.F64_convert_i32_s(A+c)) != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if c != B {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if P < 4 {
		goto d
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = A + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = l1
c:
	m.StepsLeft = b
	return
f:
	s = l2 & 31
	t = 5
	e = int32(uint32(l2) >> (uint(t) % 32))
	g = l3 + l2
	h = g + -1
	i = int32(uint32(h) >> (uint(t) % 32))
	if e == i {
		goto l
	}
	u = e << 2
	v = d + u
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	j = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = E & int32(int64(j<<(uint(s)%32))^int64(j))
	k = e ^ j + i
	l = u + l1 + 356
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	k = k + -1
	l = l + 4
	goto m
l:
	x = d + e<<2
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	f = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = G & (int32(uint32(f)>>(uint(h^f)%32))&(f<<(uint(s)%32)) ^ f)
	o = g
	goto b
n:
	w = d + i<<2
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	n = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = F & (int32(uint32(n)>>(uint(h^n)%32)) ^ n)
	o = g
	goto b
i:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.StepsLeft = b - 1
	Fn5368(m, 8501855)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = R + -2097152
	p = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if p != 0 {
		goto o
	}
	if c == B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = c
e:
	m.StepsLeft = b - 1
	Fn5370(m, l0, l1, 2097152)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return
q:
	W = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.StepsLeft = b - 1
	Fn5370(m, l0, X, 2097152)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto k
o:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	U = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(T) <= uint32(U) {
		goto q
	}
	goto e
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = S + 1
	goto e
a:
	m.StepsLeft = b
	return
}
func Fn5523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, n, o, p, q, r, c, s, d, e, t, f, u, g, h int32
	var v, i, j, w, x, y, z, A, B, k int32
	if 26 < uint32(l1) {
		goto c
	}
	if l2 == 0 {
		return 4
	}
c:
	if l0 == 0 {
		return -51
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l != 1346589253 {
		return -31
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if b&1 == 0 {
		return -32
	}
	switch l1 {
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
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 19:
		goto w
	case 20:
		goto x
	case 21:
		goto y
	case 22:
		goto z
	case 23:
		goto A
	case 24:
		goto B
	case 25:
		goto C
	case 26:
		goto D
	default:
		k = -34
	}
E:
	return k
b:
	return -55
a:
	k = 0
	goto E
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	goto a
x:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+98)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + 112
	goto a
u:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+110)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	goto a
v:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+108)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	goto a
t:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+102)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	goto a
s:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	goto a
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	if j == -1 {
		goto b
	}
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>13) & 1
	goto a
o:
	h = 0
	if b&128 == h {
		i = h
		goto F
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	i = v
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>7) & 1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>10) & 1
	goto a
C:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	if g == -1 {
		goto b
	}
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>11) & 1
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = int32(uint32(b)>>22) & 1
	goto a
B:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+104)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u<<3 + 88
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b << 25 >> 31 & (l0 + 20)
	goto a
i:
	e = 0
	if b&16 == e {
		f = e
		goto G
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = t
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto a
j:
	if b&16 != 0 {
		goto H
	}
	d = int32(uint32(b)>>8) & 2
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	goto a
D:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	goto a
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	if c != -1 {
		goto a
	}
	goto b
h:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+104)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	goto a
g:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+96)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	goto a
f:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	goto a
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	goto a
H:
	d = 1
	goto I
}
func Fn5559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var E, b, e, F, q, G, H, I, J, K, r, s, i, t, f, L int32
	var u, N, O, P, Q, R, v, w, j, x, d, S, y, z, T, U int32
	var V, W, X, Y, k, l, n, Z, aa, A, ab, g, h, B, C, D int32
	var ac, o, p, ad, ae int32
	E = m.G0
	b = E - 64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch F + -6 {
	case 0:
		r = 0
		s = e
		goto b
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	if q&65280 == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
g:
	m.StepsLeft = c - 1
	I = Fn3454(m, b+32, b+60, 1)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto h
	}
	i = b + 32
	t = 0
i:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch L + -6 {
	case 0:
		v = 0
		w = f
		goto c
	case 1:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	if u&65280 == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
k:
	m.StepsLeft = c - 1
	P = Fn3454(m, b+16, b+56, 2)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto l
	}
	j = b + 16
	x = 0
m:
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch S + -6 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	T = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if z&65280 == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
p:
	m.StepsLeft = c - 1
	V = Fn3454(m, b, b+52, 3)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k = b
	l = X
	n = 0
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A = 0
	m.StepsLeft = c - 1
	Fn5558(m, l0, t, Z, x, aa, n, l, -1, A, A)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = j
	h = k
e:
	if i != b+32 {
		o = g
		p = h
		goto r
	}
	B = i
	C = g
	D = h
s:
	m.StepsLeft = c - 1
	Fn5095(m, B)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = C
	p = D
r:
	if o != b+16 {
		goto t
	}
	m.StepsLeft = c - 1
	Fn5095(m, o)
	a = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
t:
	if p != b {
		goto u
	}
	m.StepsLeft = c - 1
	Fn5095(m, p)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
u:
	m.G0 = b + 64
	m.StepsLeft = c
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	i = l1
	t = r
	goto i
f:
	r = e
	s = 0
	goto b
h:
	m.StepsLeft = c - 1
	Fn3429(m, 1, 26, b+32)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		B = b + 32
		C = l2
		D = l3
		goto s
	}
a:
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	j = l2
	x = v
	goto m
j:
	v = f
	w = 0
	goto c
l:
	m.StepsLeft = c - 1
	Fn3429(m, 2, 26, b+16)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = b + 16
	h = l3
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	k = l3
	l = d
	n = 0
	goto d
o:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	k = l3
	l = y
	n = d
	goto d
q:
	m.StepsLeft = c - 1
	Fn3429(m, 3, 26, b)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = j
	h = b
	goto e
}
func Fn5570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, g, E, F, G, H, I, J, p, K, h, q, L, k, N, O int32
	var r, l, c, i, s, P, Q, R, t, u, f, n, v, w, S, T int32
	var o, d, U, V, W, X, e, Y, x, Z, aa, y, ab, ac, ad, ae int32
	var z, af, ag, ah, ai, aj, A, j, ak, al, B, am, an, ao, ap, aq int32
	var C, ar, as, at int32
	_, _, _, _ = ac, ag, ai, an
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	g = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	F = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = F
	G = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if G != 0 {
		goto f
	}
	if uint32(D+-32) < 4294967263 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[69]))
	h = H
g:
	q = l3 & 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(k)+20))
	O = *(*int32)(unsafe.Add(a, uint32(k)+16))
	r = 0
	l = N
	c = O
	i = r
	s = r
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P&4 == 0 {
		goto i
	}
	t = c + 16
	u = i + 1
	f = s
	n = i
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v == 6 {
		goto k
	}
	if v == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	w = Fn5123(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = w
	d = w
l:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	e = Fn5531(m, U, o+16, V, W, (L^-1)<<11&1073741824, h, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if e < 0 {
		goto m
	}
	if e != 0 {
		goto n
	}
	x = 0
	m.StepsLeft = b - 1
	Fn6840(m, x, 8, 8421172, x)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
n:
	if q != 0 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aa == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ab + 1
o:
	if f == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	ac = Fn5226(m, g, f, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	if d == 0 {
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ap&64 != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	C = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	l = l + -1
	c = t
	i = u
	s = f
	goto h
a:
	m.StepsLeft = b
	return
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, _consts[71]))
	m.StepsLeft = b - 1
	p = Fn5525(m, I, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if p != 0 {
		h = p
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 1
	m.StepsLeft = b
	return
b:
	as = *(*int32)(unsafe.Add(a, _consts[69]))
	if h == as {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5526(m, h)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
q:
	m.StepsLeft = b
	return
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = c + 24
	u = i
	f = Q
	n = R
	goto j
k:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	o = T
	d = 0
	goto l
p:
	m.StepsLeft = b - 1
	an = Fn5242(m, g, n, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
m:
	if e != -1 {
		goto r
	}
	if q == 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ae == 0 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
s:
	if f == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	ag = Fn5226(m, g, f, c)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
r:
	if e == -36 {
		goto u
	}
	if e != -47 {
		goto v
	}
	j = 2
e:
	*(*int32)(unsafe.Add(a, _consts[67])) = j
	if d == 0 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ak&64 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	B = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
t:
	m.StepsLeft = b - 1
	ai = Fn5242(m, g, n, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
w:
	if uint32(e+23) < 21 {
		goto x
	}
	A = 1
y:
	j = A
	goto e
u:
	j = 5
	goto e
v:
	if e != -53 {
		goto w
	}
	j = 3
	goto e
x:
	A = 4
	goto y
}
func Fn5738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	b := m.M
	var O, k, P, A, B, f, l, n, C, o, p, ai, D, Q, R, S int32
	var T, U, c, q, d, r, e, s, g, E, V, h, F, G, W, X int32
	var i, H, I, Y, Z, aa, j, J, K, ab, ac, t, u, v, w, x int32
	var y, L, z, aj, N, ad, ae, af, ag, ah int32
	O = 0
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	P = 3
	A = k & P
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = (O - l2) & P
	if f == O {
		c = l2
		q = l3
		d = k
		r = A
		e = B
	} else {
		if l3 < f {
			c = l2
			q = l3
			d = k
			r = A
			e = B
		} else {
			l = k
			n = A
			C = B
			o = f
			p = l2
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if o == 0 {
					break
				}
				ai = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
				D = ai<<24 | int32(uint32(l)>>8)
				Q = 1
				R = p + Q
				S = o + -1
				T = n + Q
				if T != 4 {
					l = D
					n = T
					o = S
					p = R
					continue
				}
				U = (int32(uint32(D*-862048943)>>17) | D*380141568) * 461845907
				l = U
				n = 0
				C = base.I32_rotl(U^C, int32(13))*5 + -430675100
				o = S
				p = R
				continue
				break
			}
			c = l2 + f
			q = l3 - f
			d = l
			r = n
			e = C
		}
	}
	s = c + q&-4
	switch r {
	default:
		g = c
		E = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(s) <= uint32(g) {
				t = g
				u = d
				v = E
				break
			}
			V = *(*int32)(unsafe.Add(b, uint32(g)))
			g = g + 4
			E = base.I32_rotl((int32(uint32(V*-862048943)>>17)|V*380141568)*461845907^E, int32(13))*5 + -430675100
			continue
			break
		}
	case 1:
		h = c
		F = d
		G = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(s) <= uint32(h) {
				t = h
				u = F
				v = G
				break
			}
			W = *(*int32)(unsafe.Add(b, uint32(h)))
			X = int32(uint32(F)>>24) | W<<8
			h = h + 4
			F = W
			G = base.I32_rotl((int32(uint32(X*-862048943)>>17)|X*380141568)*461845907^G, int32(13))*5 + -430675100
			continue
			break
		}
	case 2:
		i = c
		H = d
		I = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(s) <= uint32(i) {
				t = i
				u = H
				v = I
				break
			}
			Y = 16
			Z = *(*int32)(unsafe.Add(b, uint32(i)))
			aa = int32(uint32(H)>>(uint(Y)%32)) | Z<<(uint(Y)%32)
			i = i + 4
			H = Z
			I = base.I32_rotl((int32(uint32(aa*-862048943)>>17)|aa*380141568)*461845907^I, int32(13))*5 + -430675100
			continue
			break
		}
	case 3:
		j = c
		J = d
		K = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(s) <= uint32(j) {
				t = j
				u = J
				v = K
				break
			}
			ab = *(*int32)(unsafe.Add(b, uint32(j)))
			ac = int32(uint32(J)>>8) | ab<<24
			j = j + 4
			J = ab
			K = base.I32_rotl((int32(uint32(ac*-862048943)>>17)|ac*380141568)*461845907^K, int32(13))*5 + -430675100
			continue
			break
		}
	}
	w = t
	x = u
	y = r
	L = v
	z = q & 3
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if z == 0 {
			break
		}
		aj = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
		N = aj<<24 | int32(uint32(x)>>8)
		ad = 1
		ae = w + ad
		af = z + -1
		ag = y + ad
		if ag != 4 {
			w = ae
			x = N
			y = ag
			z = af
			continue
		}
		ah = (int32(uint32(N*-862048943)>>17) | N*380141568) * 461845907
		w = ae
		x = ah
		y = 0
		L = base.I32_rotl(ah^L, int32(13))*5 + -430675100
		z = af
		continue
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = L
	*(*int32)(unsafe.Add(b, uint32(l1))) = x&-256 | y
	m.StepsLeft = a
	return
}
func Fn5765(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var j, s, t, u, v, e, f, c, g, L, w, h, N, x, O, y int64
	var i, P, z, A, d, B, C, D, E, F, G, H int64
	var k, I, l, n, o, p, J, K, q, r int32
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(j) < 32 {
		L = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		w = L + 2870177450012600261
	} else {
		s = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		u = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		v = *(*int64)(unsafe.Add(a, uint32(l1)+32))
		e = -4417276706812531889
		f = 31
		c = -7046029288634856825
		g = -8796714831421723037
		w = ((((base.I64_rotl(s, int64(7))+base.I64_rotl(t, int64(1))+base.I64_rotl(u, int64(12))+base.I64_rotl(v, int64(18))^base.I64_rotl(t*e, f)*c)*c+g^base.I64_rotl(s*e, f)*c)*c+g^base.I64_rotl(u*e, f)*c)*c+g^base.I64_rotl(v*e, f)*c)*c + g
	}
	k = base.I32_wrap_i64(j)
	I = l1 + 40
	l = I
	h = w + j
	n = k & 31
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if uint32(n) < 8 {
			break
		}
		N = *(*int64)(unsafe.Add(a, uint32(l)))
		x = -7046029288634856825
		l = l + 8
		h = base.I64_rotl(base.I64_rotl(N*-4417276706812531889, int64(31))*x^h, int64(27))*x + -8796714831421723037
		n = n + -8
		continue
		break
	}
	o = I + k&24
	p = k & 7
	if 4 <= uint32(p) {
		O = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
		J = o + 4
		y = base.I64_rotl(O*-7046029288634856825^h, int64(23))*-4417276706812531889 + 1609587929392839161
		K = p + -4
	} else {
		J = o
		y = h
		K = p
	}
	q = J
	i = y
	r = K
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if r == 0 {
			break
		}
		P = int64(*(*uint8)(unsafe.Add(a, uint32(q))))
		q = q + 1
		i = base.I64_rotl(P*2870177450012600261^i, int64(11)) * -7046029288634856825
		r = r + -1
		continue
		break
	}
	z = (int64(uint64(i)>>33) ^ i) * -4417276706812531889
	A = (int64(uint64(z)>>29) ^ z) * 1609587929392839161
	d = int64(uint64(A)>>32) ^ A
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = d<<(uint(B)%64) | d&C<<(uint(D)%64) | (d&E<<(uint(F)%64) | d&G<<(uint(H)%64)) | (int64(uint64(d)>>(uint(H)%64))&G | int64(uint64(d)>>(uint(F)%64))&E | (int64(uint64(d)>>(uint(D)%64))&C | int64(uint64(d)>>(uint(B)%64))))
	m.StepsLeft = b
	return
}
func Fn5772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, az, d, z, A, S, g, e, o, T, i, aA, aB, aC, aD, aE int32
	var aF, aG, aH, l, aI, U, B, aJ, V, C, aK, W, D, aL, X, E int32
	var aM, Y, F, aN, Z, aa, aO, G, ab, aP, ac, ad, u, aQ, H, aR int32
	var aS, p, aT, aU, k, I, J, ae, h, f, q, af, j, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, n, a3, ag, K, a4, ah, L, a5, ai, N, a6 int32
	var aj, O, a7, ak, P, a8, al, am, a9, Q, an, ba, ao, ap, v, bb int32
	var R, bc, bd, r, be, aq, bf, bg, bh, bi, bj, s, bk, bl, ar, bm int32
	var bn, t, bo, bp, as, bq, c, w, at, br, au, bs, bt, av, bu, x int32
	var aw, ax, bv, ay, bw, bx, by, bz int32
	var bA int64
	_, _, _ = bh, bx, bz
	y = 0
	az = m.G0
	d = az - 48
	m.G0 = d
	base.MemoryFill(m, l0, y, int32(576))
	if l1 == y {
		goto d
	}
	z = 8508175
	A = 4
	S = 0
	g = 5381
	e = S
	o = S
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = A + o
	if uint32(T) < 8 {
		goto w
	}
	i = 33
	aA = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[73]))))
	aC = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[74]))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[75]))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[77]))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[78]))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[79]))))
	g = (((((((g*i+aA)*i+aB)*i+aC)*i+aD)*i+aE)*i+aF)*i+aG)*i + aH
	e = e + 8
	o = o + -8
	goto v
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	bz = m.T0[l2].(func(*base.Module, int32, int64) int32)(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	goto b
e:
	I = 8407517
	J = 6
	ae = 0
	h = 5381
	f = ae
	q = ae
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = J + q
	if uint32(af) < 8 {
		goto y
	}
	j = 33
	aV = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))))
	aW = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[82]))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[83]))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[85]))))
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[87]))))
	h = (((((((h*j+aV)*j+aW)*j+aX)*j+aY)*j+aZ)*j+a0)*j+a1)*j + a2
	f = f + 8
	q = q + -8
	goto x
z:
	if p == 0 {
		k = y
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aT == 10 {
		goto A
	}
	k = p
	goto e
w:
	l = z - o
	switch T {
	default:
		G = g
	case 1:
		goto B
	case 2:
		Y = g
		F = l
		goto i
	case 3:
		goto C
	case 4:
		W = g
		D = l
		goto j
	case 5:
		goto D
	case 6:
		U = g
		B = l
		goto k
	case 7:
		goto E
	}
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = ab + (aP|G)<<2
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != -1 {
		goto H
	}
	p = 0
I:
	goto z
l:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	G = Z*33 + aO
	goto F
i:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	Z = Y*33 + aN
	aa = F + 1
	goto l
m:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	Y = X*33 + aM
	F = E + 1
	goto i
j:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	X = W*33 + aL
	E = D + 1
	goto m
n:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	W = V*33 + aK
	D = C + 1
	goto j
k:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	V = U*33 + aJ
	C = B + 1
	goto n
E:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))))
	U = g*33 + aI
	B = z - o + 1
	goto k
B:
	Z = g
	aa = l
	goto l
C:
	X = g
	E = l
	goto m
D:
	V = g
	C = l
	goto n
H:
	u = ab + ad
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aQ != G|-2147483648 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if H == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aR != A {
		goto f
	}
	m.StepsLeft = b - 1
	aS = Fn7207(m, H+16, z, A)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		p = u
		goto I
	}
f:
	ac = u + 12
	goto G
A:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	k = aU + 8
	goto e
J:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if bi != 10 {
		s = r
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	s = bj + 8
K:
	if k == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l4
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8453173, d+32)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
M:
	if r != 0 {
		goto J
	}
	if k == 0 {
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if be == 4 {
		goto N
	}
	aq = 0
	m.StepsLeft = b - 1
	Fn6840(m, aq, 8192, 8505482, aq)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bg != 4 {
		goto d
	}
N:
	bA = int64(*(*int32)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	bh = m.T0[l2].(func(*base.Module, int32, int64) int32)(m, l0, bA)
	a = m.M
	b = m.StepsLeft
	goto b
y:
	n = I - q
	switch af {
	default:
		Q = h
	case 1:
		goto O
	case 2:
		ak = h
		P = n
		goto o
	case 3:
		goto P
	case 4:
		ai = h
		N = n
		goto p
	case 5:
		goto Q
	case 6:
		ag = h
		K = n
		goto q
	case 7:
		goto R
	}
S:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = an + (ba|Q)<<2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap != -1 {
		goto U
	}
	r = 0
V:
	goto M
r:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	Q = al*33 + a9
	goto S
o:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	al = ak*33 + a8
	am = P + 1
	goto r
s:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	ak = aj*33 + a7
	P = O + 1
	goto o
p:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aj = ai*33 + a6
	O = N + 1
	goto s
t:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ai = ah*33 + a5
	N = L + 1
	goto p
q:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	ah = ag*33 + a4
	L = K + 1
	goto t
R:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))))
	ag = h*33 + a3
	K = I - q + 1
	goto q
O:
	al = h
	am = n
	goto r
P:
	aj = h
	O = n
	goto s
Q:
	ah = h
	L = n
	goto t
U:
	v = an + ap
	bb = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bb != Q|-2147483648 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if R == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bc != J {
		goto g
	}
	m.StepsLeft = b - 1
	bd = Fn7207(m, R+16, I, J)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		r = v
		goto V
	}
g:
	ao = v + 12
	goto T
a:
	m.StepsLeft = b
	return
L:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bl == 6 {
		goto W
	}
	ar = 0
	m.StepsLeft = b - 1
	Fn6840(m, ar, 8192, 8420840, ar)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bn != 6 {
		goto X
	}
W:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bo&64 != 0 {
		c = t
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bp + 1
	c = t
u:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 135 < uint32(w) {
		goto Y
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if at&64 != 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	au = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto h
	}
	if at&128 == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 136
	*(*int32)(unsafe.Add(a, uint32(d))) = l4
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8504550, d)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
X:
	m.StepsLeft = b - 1
	as = Fn5118(m, s)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	c = as
	goto u
Y:
	if uint32(w) < 257 {
		x = w
		goto aa
	}
	av = 256
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l4
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8508190, d+16)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	x = av
aa:
	aw = l0 + 576
	if x == 0 {
		goto ab
	}
	base.MemoryCopy(m, aw, c+16, x)
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ax&64 != 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto c
	}
	if ax&128 == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	bx = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l0, aw, x)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
Z:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto h
ac:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, j, c, W, X, Y, B, Z, k, aa, l, ab, C, n, ac, r int32
	var g, D, E, F, G, s, H, I, J, t, K, L, ad, h, N, ae int32
	var af, O, ag, u, d, ah, ai, e, aj, P, f, ak, al, am, an, ao int32
	var ap, aq, v, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, w int32
	var x, y, aD, aE, Q, o, aF, aG, R, aH, aI, z, aJ, i, aK, S int32
	var T, p, q, A, aL, aM, U, aN, aO, aP, aQ int32
	_ = au
	V = m.G0
	j = V - 1024
	m.G0 = j
	m.StepsLeft = a - 1
	c = Fn5821(m, l1)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(c)+44)))
	if X&1 != 0 {
		goto h
	}
g:
	m.StepsLeft = a - 1
	Fn3433(m, 1, 8461777, 0)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = j + 1024
	m.StepsLeft = a
	return
h:
	B = 0
	if l7 == B {
		u = B
		goto e
	}
	if l2&3 == 0 {
		g = l2
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if Z != 0 {
		goto i
	}
	N = l2 - l2
j:
	if l3 == N {
		goto k
	}
	m.StepsLeft = a - 1
	Fn3433(m, 2, 8422045, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	d = Fn5831(m, c)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	e = Fn5415(m, ai)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	f = Fn5415(m, P&-8+24)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 94489280513
	m.StepsLeft = a - 1
	Fn5836(m, e, c, d, l4, l5)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if l7 == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	m.T0[am].(func(*base.Module, int32, int32))(m, d, 0)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(b, uint32(c)+36))
	ap = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[ap].(func(*base.Module, int32, int32, int32))(m, d, e, ao)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	v = Fn2930(m, u, j, 1024)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if v < 1 {
		goto n
	}
	as = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[as].(func(*base.Module, int32, int32, int32))(m, d, j, v)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto m
k:
	af = *(*int32)(unsafe.Add(b, _consts[48]))
	m.StepsLeft = a - 1
	O = Fn2969(m, l2, 8515694, 8, 0, af)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if O != 0 {
		u = O
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	goto b
d:
	N = h - l2
	goto j
c:
	D = g + -5
	E = g + -4
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = 4
	G = D + F
	s = E + F
	H = *(*int32)(unsafe.Add(b, uint32(s)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = s
		goto o
	}
	J = G
	t = s
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 1
	L = J + K
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if ad != 0 {
		J = L
		t = t + K
		goto p
	}
	h = L
	goto d
i:
	k = l2 + 1
	if k&3 == 0 {
		g = k
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if aa == 0 {
		h = k
		goto d
	}
	l = l2 + 2
	if l&3 == 0 {
		g = l
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if ab == 0 {
		h = l
		goto d
	}
	C = 3
	n = l2 + C
	if n&C == 0 {
		g = n
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ac == 0 {
		h = n
		goto d
	}
	r = l2 + 4
	if r&3 != 0 {
		h = r
		goto d
	}
	g = r
	goto c
f:
	aC = *(*int32)(unsafe.Add(b, uint32(c)+36))
	w = e
	x = e
	y = aC
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 0 {
		goto r
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	aE = aD ^ 106
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(aE)
	Q = 1
	w = w + Q
	x = x + Q
	y = y + -1
	goto q
l:
	m.StepsLeft = a - 1
	Fn5837(m, f+16, c, d, e, l2, l3)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto f
n:
	m.StepsLeft = a - 1
	au = Fn2924(m, u, 3)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if v < 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	m.T0[aw].(func(*base.Module, int32, int32))(m, f+16, d)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto f
s:
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	goto b
r:
	o = f + 16
	aF = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn5837(m, o, c, d, e, o, aF)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if R == 0 {
		goto t
	}
	base.MemoryFill(m, e, int32(0), R)
t:
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if l6 != 0 {
		*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
		*(*int32)(unsafe.Add(b, uint32(l0))) = f
		aJ = 0
		*(*uint8)(unsafe.Add(b, uint32(o+z))) = uint8(aJ)
		goto b
	}
	m.StepsLeft = a - 1
	i = Fn5419(m, z, 2, 24)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = z << 1
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(i))) = 94489280513
	S = i + 16
	T = *(*int32)(unsafe.Add(b, uint32(c)+32))
	p = S
	q = o
	A = T
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A != 0 {
		aL = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
		aM = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(aL)>>4))+uint32(_consts[88]))))
		*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(aM)
		U = 1
		aN = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
		aO = int32(*(*uint8)(unsafe.Add(b, uint32(aN&15)+uint32(_consts[88]))))
		*(*uint8)(unsafe.Add(b, uint32(p+U))) = uint8(aO)
		p = p + 2
		q = q + U
		A = A + -1
		goto u
	}
v:
	aP = 0
	*(*uint8)(unsafe.Add(b, uint32(S+T<<1))) = uint8(aP)
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = i
	goto b
	goto v
}
func Fn5842(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, z, V, j, k, W, d, X, s, l, Y, A, B, t, u int32
	var C, D, Z, aa, E, n, F, o, G, ab, p, H, ac, v, ad, ae int32
	var af, ag, ah, I, J, K, L, ai, w, N, aj, ak, x, al, am, O int32
	var an, ao, P, e, f, g, h, i, ap, Q, aq, ar, as, q, y, R int32
	var S, r, at, au, av, aw, ax, ay, T int32
	U = m.G0
	c = U - 1040
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = -1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z&-2 == 2 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	j = 0
	e = j
	f = 1
	g = j
	h = j
	i = j
b:
	m.StepsLeft = b - 1
	Fn3421(m, f, e, g, h, i)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	m.G0 = c + 1040
	m.StepsLeft = b
	return
d:
	Q = p + -12
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aq != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3432(m, 1, 8398069, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
i:
	k = l0 + 48
	W = 0
	d = *(*int32)(unsafe.Add(a, _consts[89]))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 8 {
		w = d
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
		p = s
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if l == d {
		p = s
		goto g
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if Y&1 == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+268))
	if A != 0 {
		goto l
	}
	G = 0
m:
	if G == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	p = ab
g:
	H = l0 + 64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac != 9 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(H)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ae = *(*int32)(unsafe.Add(a, _consts[32]))
	if ad == ae {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ag = *(*int32)(unsafe.Add(a, _consts[33]))
	if af == ag {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3432(m, 2, 8493292, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
o:
	I = *(*int32)(unsafe.Add(a, _consts[31]))
	if I != 0 {
		goto p
	}
	J = 9
q:
	K = 0
	if I != 0 {
		goto r
	}
	L = 14
s:
	e = 2
	f = J
	g = K
	h = L
	i = H
	goto b
a:
	m.StepsLeft = b
	return
h:
	ak = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if z == 2 {
		goto d
	}
	x = l0 + 80
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if al != 4 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = am
	goto d
f:
	N = 1
	if w != 0 {
		goto u
	}
	e = N
	f = 9
	g = W
	h = 18
	i = k
	goto b
n:
	ai = *(*int32)(unsafe.Add(a, _consts[89]))
	w = ai
	goto f
c:
	G = o
	goto m
k:
	E = l
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = base.B2i32(n == d)
	if n == d {
		o = F
		goto c
	}
	if n != 0 {
		E = n
		goto v
	}
	o = F
	goto c
l:
	B = A + 1
	t = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = B + -1
	C = 0
	D = base.B2i32(u != C)
	if u == C {
		o = D
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)+284))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+t)))
	if aa != d {
		B = u
		t = t + 4
		goto w
	}
	o = D
	goto c
p:
	J = 1
	goto q
r:
	L = K
	goto s
u:
	aj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = N
	f = 3
	g = aj + 16
	h = 0
	i = k
	goto b
t:
	O = 3
	m.StepsLeft = b - 1
	an = Fn3446(m, x, c+1036, O)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto d
	}
	P = 0
	e = O
	f = 9
	g = P
	h = P
	i = x
	goto b
j:
	as = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	q = as
	y = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto y
	}
	R = 1024
	if uint32(q) < uint32(R) {
		goto z
	}
	S = R
A:
	m.StepsLeft = b - 1
	r = Fn2930(m, ak, c, S)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 < r {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	goto C
B:
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	av = *(*int32)(unsafe.Add(a, uint32(p+-16)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	m.StepsLeft = b - 1
	m.T0[aw].(func(*base.Module, int32, int32, int32))(m, au, c, r)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+1036))
	T = ay - r
	*(*int32)(unsafe.Add(a, uint32(c)+1036)) = T
	q = T
	y = r + y
	goto x
z:
	S = q
	goto A
}
func Fn5880(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, K, d, L, e, N, f, O, g, P, h, Q, i, R, j int32
	var S, k, T, l, U, n, V, o, W, p, X, q, Y, r, Z, s int32
	var aa, t, ab, u, ac, v, ad, w, ae, x, af, y, ag, z, ah, A int32
	var ai, B, aj, C, ak, D, al, E, am, F, an, G, ao, H, ap, I int32
	var aq, ar int32
	switch l0 + -3 {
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
	case 5:
		goto h
	case 6:
		goto i
	default:
	case 16:
		goto j
	case 17:
		goto k
	case 20:
		goto l
	case 21:
		goto m
	case 22:
		goto n
	case 25:
		goto o
	case 26:
		goto p
	case 27:
		goto q
	case 28:
		goto r
	}
a:
	m.StepsLeft = b
	return
b:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5094(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto s
	}
	goto a
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ao == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	I = ap + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto a
	}
	goto b
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if am == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	G = an + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G == 0 {
		goto b
	}
	goto a
p:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ak == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	E = al + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E == 0 {
		goto b
	}
	goto a
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ai == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C == 0 {
		goto b
	}
	goto a
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ag == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ah + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A == 0 {
		goto b
	}
	goto a
m:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ae == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	y = af + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y == 0 {
		goto b
	}
	goto a
l:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if ac == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ad + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w == 0 {
		goto b
	}
	goto a
k:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if aa == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	u = ab + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u == 0 {
		goto b
	}
	goto a
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Y == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s == 0 {
		goto b
	}
	goto a
i:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if W == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	q = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q == 0 {
		goto b
	}
	goto a
h:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if U == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	o = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o == 0 {
		goto b
	}
	goto a
g:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if S == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	l = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l == 0 {
		goto b
	}
	goto a
f:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Q == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	j = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j == 0 {
		goto b
	}
	goto a
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if O == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	h = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		goto b
	}
	goto a
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if L == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	f = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f == 0 {
		goto b
	}
	goto a
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if J == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	d = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto b
	}
	goto a
s:
	m.StepsLeft = b
	return
}
func Fn5896(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, T, c, d, t, u, U, v, i, V, w, x, W, X, y, z int32
	var A, j, B, Y, C, D, E, F, Z, aa, ab, e, k, ac, ad, G int32
	var ae, af, l, ag, H, I, ah, ai, aj, f, ak, al, am, J, K, n int32
	var o, g, L, N, an, ao, p, O, ap, aq, q, r, s, P, Q, R int32
	var S, ar int32
	_, _ = al, ap
	h = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 512
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = -5
	if uint32(t) < uint32(d+t) {
		goto h
	}
	u = 1
	m.StepsLeft = b - 1
	Fn3420(m, u, 4)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	v = 0
	P = u
	Q = h
	R = v
	S = v
i:
	m.StepsLeft = b - 1
	Fn3421(m, P, Q, 0, R, S)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
h:
	i = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V != 6 {
		goto j
	}
	y = i
k:
	z = 1
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	j = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if d == z {
		n = 0
		o = z
		goto c
	}
	B = 3
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	C = Y + -1
	D = C & 255
	if uint32(D) < uint32(B) {
		goto l
	}
	E = 2
	F = l0 + 64
	m.StepsLeft = b - 1
	Z = Fn3443(m, F, c+11, E)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		q = E
		r = B
		s = F
		goto d
	}
	e = 0
m:
	if uint32(d) < 3 {
		goto e
	}
	k = l0 + 80
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ac != 4 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
o:
	if d != 4 {
		goto e
	}
	l = l0 + 96
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ag != 4 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	f = H
q:
	if f&4194304 == 0 {
		n = f
		o = e
		goto c
	}
	if j != 0 {
		g = f
		L = e
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, _consts[91]))
	m.StepsLeft = b - 1
	al = Fn3385(m, ak, 8439053, 4)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
a:
	m.StepsLeft = b
	return
d:
	P = 9
	Q = q
	R = r
	S = s
	goto i
j:
	w = c + 12
	x = 1
	m.StepsLeft = b - 1
	W = Fn3453(m, i, w, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		y = w
		goto k
	}
	q = x
	r = 4
	s = i
	goto d
f:
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < N {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, _consts[90])) = 0
	if j != 0 {
		g = n
		L = o
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[90])) = 4
	goto r
l:
	ab = int32(base.Ui32(int32(65536)) >> (uint(C<<3&248) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ab)
	e = base.B2i32(D == 0)
	goto m
e:
	n = 0
	o = e
	goto c
g:
	q = J
	r = 0
	s = K
	goto d
n:
	G = 3
	m.StepsLeft = b - 1
	ae = Fn3446(m, k, c+4, G)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		J = G
		K = k
		goto g
	}
	goto o
p:
	I = 4
	m.StepsLeft = b - 1
	ah = Fn3446(m, l, c, I)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		J = I
		K = l
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	f = aj
	goto q
s:
	if L != 0 {
		O = g
		goto t
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if ao != 0 {
		goto u
	}
	p = g & -2
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	O = p
t:
	m.StepsLeft = b - 1
	ap = Fn5892(m, l1, A+16, j, O, N)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
u:
	p = g | 1
	goto v
}
func Fn6191(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, c, G, H, I, d, r, J, K, s, L, N, O, h, P, Q int32
	var R, S, T, t, U, V, u, W, k, X, Y, v, e, Z, f, aa int32
	var ab, ac, l, ad, w, ae, x, af, y, ag, z, ah, g, A, ai, aj int32
	var ak, al, am, B, an, ao, i, j, ap, n, aq, ar, o, p, C, as int32
	var D, at, E, au, av, q, aw, ax, ay, az, aA int32
	var aB int64
	_ = ak
	F = m.G0
	c = F - 80
	m.G0 = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(I+-16)))
	if d != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[31]))
	if r == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+16))
	K = *(*int32)(unsafe.Add(a, _consts[92]))
	if J == K {
		goto b
	}
i:
	s = 0
	m.StepsLeft = b - 1
	Fn5351(m, s, 8408976, s)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	h = Fn4823(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if h != 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8496722, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
j:
	T = *(*int32)(unsafe.Add(a, uint32(h)+300))
	m.StepsLeft = b - 1
	t = Fn217(m, T, 8480243, 9, 0)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	u = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V + u
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8480135, c+u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	k = Fn204(m, t, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[31]))
	if Y != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v&k != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	e = Fn220(m, v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn220(m, k)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = 16
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f + l
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e + l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ac + l
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8560533, c+32)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w&64 != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	x = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto d
	}
	if w&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
d:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y&64 != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	z = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	if y&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if A == 0 {
		goto o
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[93]))
	m.StepsLeft = b - 1
	ak = Fn3385(m, aj, A+16, ai)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
n:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
o:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if am&255 != 2 {
		q = g
		goto e
	}
	if k&128 != 0 {
		q = g
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(B)+16))
	i = ao
	j = an << 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if ap == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if n == g {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aq != ar {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if o == p {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+12))
	as = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if C != as {
		goto c
	}
	D = 16
	m.StepsLeft = b - 1
	at = Fn7207(m, o+D, p+D, C)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto f
	}
c:
	i = i + 16
	j = j + -16
	goto p
e:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	ay = Fn219(m, c+64, h, q, aw, ax)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aB
	goto b
q:
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(j != 0) == 0 {
		q = E
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = au + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8502763, c+48)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
f:
	goto q
}
func Fn6241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, p, d, J, K, v, L, w, N, O, P, Q, x, f, y int32
	var R, S, q, r, T, z, s, A, j, k, U, B, V, W, C, t int32
	var D, u, h, X, i, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, l, ak, al, am, E, an, F, ao, G, H, n, ap, aq, o, ar int32
	var as, at, au, av, aw, ax, g, ay, e int32
	_ = R
	I = m.G0
	c = I - 128
	m.G0 = c
	p = 11252440
	m.StepsLeft = b - 1
	d = Fn6236(m, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l2 == 0 {
		e = p
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if K == 0 {
		e = p
		goto b
	}
	if d == 0 {
		e = p
		goto b
	}
	v = l3 + -1
	if 1 < uint32(v) {
		goto g
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if L == 0 {
		goto g
	}
	w = 0
	m.StepsLeft = b - 1
	Fn5351(m, w, 8502040, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = 11252456
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	O = Fn6237(m, c+116, l0, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != -1 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn5352(m, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if uint32(v) < 2 {
		goto p
	}
	x = 11252440
q:
	e = x
	goto b
o:
	f = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if f == 0 {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if y != 0 {
		q = y
		goto s
	}
	m.StepsLeft = b - 1
	R = Fn5285(m, f)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = S
s:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(r+(T|q)<<2)))
	if z == -1 {
		goto h
	}
	s = r + z
	A = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if A == f {
		u = s
		goto i
	}
	j = s
	k = A
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if U != q {
		goto e
	}
	if k == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B != V {
		goto e
	}
	m.StepsLeft = b - 1
	W = Fn7207(m, k+16, f+16, B)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		u = j
		goto i
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C == -1 {
		goto h
	}
	t = r + C
	D = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if D != f {
		j = t
		k = D
		goto t
	}
	u = t
i:
	h = u
u:
	if h == 0 {
		goto v
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if X != 12 {
		g = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if Y != 0 {
		g = i
		goto c
	}
	switch l3 {
	case 0:
		goto w
	case 1:
		goto j
	case 2:
		goto x
	case 3, 5:
		goto d
	default:
		g = i
	}
c:
	m.StepsLeft = b - 1
	Fn6238(m, c+116)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	e = g
	goto b
p:
	x = 11252456
	goto q
d:
	g = 11252440
	goto c
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ak&4 == 0 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(al) <= uint32(l) {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = am + l<<4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if an != 0 {
		o = E
		goto l
	}
k:
	o = 0
l:
	if o != 0 {
		e = o
		goto b
	}
	switch l3 {
	case 0:
		goto z
	case 1:
		goto m
	case 2:
		goto A
	case 3, 5:
		goto f
	default:
		e = 0
		goto b
	}
v:
	switch l3 {
	case 0:
		goto B
	case 1:
		goto n
	case 2:
		goto C
	case 3, 5:
		goto d
	default:
		g = 0
		goto c
	}
h:
	h = 0
	goto u
j:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	g = i
	goto c
x:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ab + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8565318, c+80)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto j
w:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Z + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8565318, c+64)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	ai = Fn5226(m, d, ah, c+96)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = ai
	goto c
C:
	af = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = af + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8565318, c+48)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
B:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8565318, c+32)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto d
y:
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = F + (ao|l)<<2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == -1 {
		goto k
	}
	n = F + H
	ap = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ap != l {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aq == 0 {
		o = n
		goto l
	}
E:
	G = n + 12
	goto D
m:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 1
	av = *(*int32)(unsafe.Add(a, uint32(c)+120))
	m.StepsLeft = b - 1
	aw = Fn5242(m, d, av, c+96)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = aw
	goto b
A:
	at = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8512821, c+16)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto m
f:
	e = 11252440
	goto b
z:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8512821, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn6668(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, r, B, C, D, E, F, G, H, s, I, g, k, J, l int32
	var K, n, L, N, o, t, O, P, e, Q, R, S, u, T, U, V int32
	var p, W, X, Y, d, f, Z, aa, i, ab, ac, h, ad, v, w, x int32
	var y, ae, af, q, ag, j, ah, z, ai int32
	A = m.G0
	c = A - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	D = *(*int32)(unsafe.Add(a, uint32(r+-40)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = b - 1
	F = Fn1562(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	H = *(*int32)(unsafe.Add(a, uint32(r+-28)))
	s = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	m.StepsLeft = b - 1
	Fn1554(m, c+24, c+8, c+s)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = E
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k != 0 {
		goto i
	}
	n = 1
j:
	m.StepsLeft = b - 1
	Fn5447(m, c+24, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = n
	t = N
k:
	O = 58
	*(*uint8)(unsafe.Add(a, uint32(t+o+15))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = o
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Q + 1
	m.StepsLeft = b - 1
	Fn1554(m, c+24, g+8, c+4)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	u = S + -1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	if u != 0 {
		g = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	Fn1563(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(p+W)+16)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) < uint32(Y) {
		goto n
	}
	j = d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ah&64 != 0 {
		goto o
	}
	z = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto g
a:
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn1554(m, c+24, g+8, c+4)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = e
	goto b
i:
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(l) < uint32(K) {
		o = l
		t = k
		goto k
	}
	n = l
	goto j
m:
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	j = ag
	goto c
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z&64 != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	i = Fn5417(m, d, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac & -513
	q = i
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	j = q
	goto c
d:
	m.StepsLeft = b - 1
	h = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) < uint32(v) {
		goto q
	}
	w = v
r:
	x = w + 1
	if x == 0 {
		goto s
	}
	y = 16
	base.MemoryCopy(m, h+y, d+y, x)
s:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ae&64 != 0 {
		q = h
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = af + -1
	q = h
	goto e
q:
	w = f
	goto r
o:
	z = 6
	goto p
}
func Fn6711(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, W, c, X, Y, Z, aa, ab, ac, ad, w, g, ae, af, x, n int32
	var o, y, e, d, j, z, f, ag, ah, ai, aj, ak, al, am, an, h int32
	var ao, A, p, ap, B, q, aq, C, r, ar, D, s, as, E, t, at int32
	var F, G, au, u, H, av, I, J, l, aw, v, ax, ay, K, L, N int32
	var az, aA, O, aB, i, aC, P, Q, aD, R, aE, k, aF, S, T, aG int32
	var aH, U int32
	V = 0
	W = m.G0
	c = W - 352
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, _consts[94]))
	Y = *(*int32)(unsafe.Add(a, _consts[95]))
	Z = *(*int32)(unsafe.Add(a, _consts[96]))
	aa = *(*int32)(unsafe.Add(a, _consts[97]))
	base.MemoryFill(m, c+24, V, int32(328))
	ab = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, 8394264, 13, 1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 10404576
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 10147600
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ac
	w = 0
	m.StepsLeft = b - 1
	g = Fn3526(m, c+24, w, w)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	m.StepsLeft = b - 1
	Fn3528(m, g, 4, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	x = g + 40
	n = 8446894
	o = 8
	y = 0
	e = 5381
	d = y
	j = y
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = o + j
	if uint32(z) < 8 {
		goto j
	}
	f = 33
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[101]))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[103]))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[104]))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[106]))))
	e = (((((((e*f+ag)*f+ah)*f+ai)*f+aj)*f+ak)*f+al)*f+am)*f + an
	d = d + 8
	j = j + -8
	goto i
a:
	m.StepsLeft = b
	return 0
k:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = 0
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+312))
	O = 2
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	m.StepsLeft = b - 1
	i = Fn222(m, L+32, aA, O, base.B2i32(aB != O), N, N)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+344))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = Q
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aD&64 != 0 {
		goto l
	}
	R = 262
m:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = R
	aE = *(*int32)(unsafe.Add(a, uint32(P)+316))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aE
	m.StepsLeft = b - 1
	k = Fn5420(m, 120)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(k))) = 644245094401
	S = 16
	base.MemoryCopy(m, k+S, int32(8563572), int32(97))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+113)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = k
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+108))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aH
	*(*int32)(unsafe.Add(a, _consts[107])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+248)) = 3627
	*(*int32)(unsafe.Add(a, uint32(g)+252)) = 3628
	U = 11256688
	*(*int32)(unsafe.Add(a, uint32(g)+236)) = U
	base.MemoryCopy(m, U, int32(10147600), int32(100))
	*(*int32)(unsafe.Add(a, _consts[108])) = 3629
	*(*int32)(unsafe.Add(a, _consts[109])) = 3630
	*(*int32)(unsafe.Add(a, _consts[110])) = 3631
	*(*int32)(unsafe.Add(a, _consts[111])) = 3632
	*(*int32)(unsafe.Add(a, _consts[112])) = S
	*(*int32)(unsafe.Add(a, _consts[113])) = 3633
	*(*int32)(unsafe.Add(a, _consts[114])) = 3634
	*(*int32)(unsafe.Add(a, _consts[115])) = 3635
	*(*int32)(unsafe.Add(a, _consts[116])) = 3636
	*(*int32)(unsafe.Add(a, _consts[117])) = 3637
	m.G0 = c + 352
	m.StepsLeft = b
	return T
j:
	h = n - j
	switch z {
	default:
		u = e
	case 1:
		goto n
	case 2:
		E = e
		t = h
		goto c
	case 3:
		goto o
	case 4:
		C = e
		r = h
		goto d
	case 5:
		goto p
	case 6:
		A = e
		p = h
		goto e
	case 7:
		goto q
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(x)+16))
	av = *(*int32)(unsafe.Add(a, uint32(x)+12))
	I = H + (av|u)<<2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != -1 {
		goto t
	}
	K = 0
u:
	goto k
f:
	au = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	u = F*33 + au
	goto r
c:
	at = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	F = E*33 + at
	G = t + 1
	goto f
g:
	as = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	E = D*33 + as
	t = s + 1
	goto c
d:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	D = C*33 + ar
	s = r + 1
	goto g
h:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	C = B*33 + aq
	r = q + 1
	goto d
e:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	B = A*33 + ap
	q = p + 1
	goto h
q:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))))
	A = e*33 + ao
	p = n - j + 1
	goto e
n:
	F = e
	G = h
	goto f
o:
	D = e
	s = h
	goto g
p:
	B = e
	q = h
	goto h
t:
	l = H + J
	aw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aw != u|-2147483648 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ax != o {
		goto b
	}
	m.StepsLeft = b - 1
	ay = Fn7207(m, v+16, n, o)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		K = l
		goto u
	}
b:
	I = l + 12
	goto s
l:
	R = 6
	goto m
}
func Fn6912(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var F, c, n, G, o, p, q, r, H, s, t, u, v, w, I, x int32
	var y, J, z, K, A, B, C, L, D, N, e, E, O, i int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, j int64
	var b, k, l, ae, af, f, g, h, ag, ah, ai, aj int64
	var ak float64
	F = m.G0
	c = F - 16
	m.G0 = c
	switch l1 + -9 {
	case 0:
		n = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = n + 4
		G = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = G
	case 1:
		o = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = o + 4
		P = int64(*(*int32)(unsafe.Add(a, uint32(o))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = P
	case 2:
		p = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
		Q = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	case 3:
		H = *(*int32)(unsafe.Add(a, uint32(l2)))
		s = (H + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = s + 8
		T = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = T
	case 4:
		q = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
		R = int64(*(*int32)(unsafe.Add(a, uint32(q))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
	case 5:
		r = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = r + 4
		S = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = S
	case 6:
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = t + 4
		U = int64(*(*int16)(unsafe.Add(a, uint32(t))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = U
	case 7:
		u = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = u + 4
		V = int64(*(*uint16)(unsafe.Add(a, uint32(u))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = V
	case 8:
		v = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = v + 4
		W = int64(*(*int8)(unsafe.Add(a, uint32(v))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = W
	case 9:
		w = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = w + 4
		X = int64(*(*uint8)(unsafe.Add(a, uint32(w))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = X
	case 10:
		I = *(*int32)(unsafe.Add(a, uint32(l2)))
		x = (I + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = x + 8
		Y = *(*int64)(unsafe.Add(a, uint32(x)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	case 11:
		y = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = y + 4
		Z = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	case 12:
		J = *(*int32)(unsafe.Add(a, uint32(l2)))
		z = (J + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = z + 8
		aa = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	case 13:
		K = *(*int32)(unsafe.Add(a, uint32(l2)))
		A = (K + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = A + 8
		ab = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	case 14:
		B = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = B + 4
		ac = int64(*(*int32)(unsafe.Add(a, uint32(B))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	case 15:
		C = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = C + 4
		ad = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	case 16:
		L = *(*int32)(unsafe.Add(a, uint32(l2)))
		D = (L + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = D + 8
		ak = *(*float64)(unsafe.Add(a, uint32(D)))
		N = m.G0
		e = N - 16
		m.G0 = e
		j = base.I64_reinterpret_f64(ak)
		b = j & 4503599627370495
		k = int64(uint64(j)>>52) & 2047
		if k == 0 {
			if base.B2i32(b == 0) == 0 {
				E = base.I32_wrap_i64(base.I64_clz(b))
				m.StepsLeft = d - 1
				Fn7260(m, e, b, 0, E+49)
				a = m.M
				d = m.StepsLeft
				ae = *(*int64)(unsafe.Add(a, uint32(e)+8))
				af = *(*int64)(unsafe.Add(a, uint32(e)))
				f = af
				g = base.I64_extend_i32_u(15372 - E)
				h = ae ^ 281474976710656
			} else {
				l = 0
				f = l
				g = l
				h = l
			}
		} else {
			if k == 2047 {
				f = b << 60
				g = 32767
				h = int64(uint64(b) >> 4)
			} else {
				f = b << 60
				g = k + 15360
				h = int64(uint64(b) >> 4)
			}
		}
		*(*int64)(unsafe.Add(a, uint32(c))) = f
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = g<<48 | j&int64(-9223372036854775807-1) | h
		m.G0 = e + 16
		ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
		ah = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	case 17:
		O = *(*int32)(unsafe.Add(a, uint32(l2)))
		i = (O + 15) & -16
		*(*int32)(unsafe.Add(a, uint32(l2))) = i + 16
		ai = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ai
		aj = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	default:
	}
	m.G0 = c + 16
	m.StepsLeft = d
	return
}
func Fn7093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, s, P, b, aq, f, t, Q, h, R, u, S, i, T, U, V int32
	var v, W, ar, j, w, X, x, as, Y, y, Z, z, aa, ab, ac, ad int32
	var A, at, B, k, ae, C, D, E, l, af, n, o, p, ag, ah, F int32
	var ai, au, q, G, aj, H, ak, av, al, g, aw, I, J, am, K, an int32
	var L, ao, r, N, ap, O, d int32
	_, _, _, _, _ = aq, ar, as, au, aw
	e = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = 16711935
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto c
	}
	f = base.I32_rotr(s&P, int32(8)) | base.I32_rotr(s, int32(24))&P
d:
	if uint32(int32(uint32(l1)>>2)) <= uint32(f) {
		d = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = 16711935
	if b == -1794895138 {
		goto e
	}
	h = base.I32_rotr(t&Q, int32(8)) | base.I32_rotr(t, int32(24))&Q
f:
	R = l1 - f<<2
	if uint32(R) <= uint32(h) {
		d = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = 16711935
	if b == -1794895138 {
		goto g
	}
	i = base.I32_rotr(u&S, int32(8)) | base.I32_rotr(u, int32(24))&S
h:
	if uint32(R) <= uint32(i) {
		d = e
		goto a
	}
	if (i|h)&3 != 0 {
		d = e
		goto a
	}
	T = l0 + h&-4
	U = f & -2
	V = T + U<<2
	v = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = 16711935
	ar = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto i
	}
	j = base.I32_rotr(v&W, int32(8)) | base.I32_rotr(v, int32(24))&W
j:
	if uint32(l1) <= uint32(j) {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(V)))
	X = 16711935
	if b == -1794895138 {
		goto k
	}
	x = base.I32_rotr(w&X, int32(8)) | base.I32_rotr(w, int32(24))&X
l:
	if uint32(l1-j) <= uint32(x) {
		d = e
		goto a
	}
	as = base.B2i32(b == -1794895138)
	Y = int32(uint32(f) >> 1)
	y = f
	Z = j
	z = Y
	aa = x
	ab = Y
	ac = U
	ad = 0
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = l0 + Z
	at = int32(*(*uint8)(unsafe.Add(a, uint32(A+aa))))
	if at == 0 {
		goto n
	}
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return d
c:
	f = s
	goto d
e:
	h = t
	goto f
g:
	i = u
	goto h
i:
	j = v
	goto j
k:
	x = w
	goto l
o:
	d = g
	goto a
n:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if k == 0 {
		n = B
		o = k
		goto b
	}
	if k != B&255 {
		n = B
		o = k
		goto b
	}
	ae = 1
	C = l2 + ae
	D = A + ae
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if l == 0 {
		n = E
		o = l
		goto b
	}
	af = 1
	if l == E&255 {
		C = C + af
		D = D + af
		goto p
	}
	n = E
	o = l
b:
	p = o - n&255
	if p != 0 {
		goto q
	}
	ag = 2
	ah = l0 + int32(uint32(i)>>2)<<(uint(ag)%32) + ac<<(uint(ag)%32)
	F = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = 16711935
	au = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto r
	}
	q = base.I32_rotr(F&ai, int32(8)) | base.I32_rotr(F, int32(24))&ai
s:
	if uint32(q) < uint32(l1) {
		goto t
	}
	m.StepsLeft = c
	return 0
q:
	if y != 1 {
		goto u
	}
	m.StepsLeft = c
	return 0
t:
	G = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = 16711935
	if b == -1794895138 {
		goto v
	}
	H = base.I32_rotr(G&aj, int32(8)) | base.I32_rotr(G, int32(24))&aj
w:
	if uint32(l1-q) <= uint32(H) {
		d = 0
		goto a
	}
	ak = l0 + q
	av = int32(*(*uint8)(unsafe.Add(a, uint32(ak+H))))
	if av != 0 {
		goto x
	}
	al = ak
y:
	m.StepsLeft = c
	return al
r:
	q = F
	goto s
v:
	H = G
	goto w
x:
	al = 0
	goto y
u:
	g = 0
	aw = base.B2i32(p < g)
	if p < g {
		goto z
	}
	I = ab
A:
	if p < g {
		goto B
	}
	J = y - z
C:
	am = int32(uint32(J) >> 1)
	K = I + am
	an = T + K<<3
	L = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = 16711935
	if b == -1794895138 {
		goto D
	}
	r = base.I32_rotr(L&ao, int32(8)) | base.I32_rotr(L, int32(24))&ao
E:
	if uint32(l1) <= uint32(r) {
		d = g
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = 16711935
	if b == -1794895138 {
		goto F
	}
	O = base.I32_rotr(N&ap, int32(8)) | base.I32_rotr(N, int32(24))&ap
G:
	if uint32(O) < uint32(l1-r) {
		y = J
		Z = r
		z = am
		aa = O
		ab = K
		ac = K << 1
		ad = I
		goto m
	}
	goto o
z:
	I = ad
	goto A
B:
	J = z
	goto C
D:
	r = L
	goto E
F:
	O = N
	goto G
}
func Fn7127(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, h, i int64
	var z, j, k, f, A int32
	var l, b, n, o, e, B, C, p, q, r, D, E, F, G, H, I float64
	var J, K, L, s, N, t, u, O, P, Q, c, v, w, x, g, R float64
	var S, T, U, V, W, X, y float64
	_, _ = z, A
	d = base.I64_reinterpret_f64(l0)
	if !(581272283906047 < uint64(d+-4606800540372828160)) {
		z = 0
		l = *(*float64)(unsafe.Add(a, _consts[119]))
		b = base.F64_add(l0, float64(-1))
		n = base.F64_reinterpret_i64(base.I64_reinterpret_f64(b) & -4294967296)
		o = base.F64_mul(l, n)
		e = base.F64_mul(b, b)
		B = *(*float64)(unsafe.Add(a, _consts[130]))
		C = *(*float64)(unsafe.Add(a, _consts[131]))
		p = base.F64_mul(e, base.F64_add(base.F64_mul(b, B), C))
		q = base.F64_add(o, p)
		r = base.F64_mul(e, e)
		D = *(*float64)(unsafe.Add(a, _consts[132]))
		E = *(*float64)(unsafe.Add(a, _consts[133]))
		F = *(*float64)(unsafe.Add(a, _consts[134]))
		G = *(*float64)(unsafe.Add(a, _consts[135]))
		H = *(*float64)(unsafe.Add(a, _consts[136]))
		I = *(*float64)(unsafe.Add(a, _consts[137]))
		J = *(*float64)(unsafe.Add(a, _consts[138]))
		K = *(*float64)(unsafe.Add(a, _consts[139]))
		L = *(*float64)(unsafe.Add(a, _consts[129]))
		return base.F64_add(q, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, D), E)), base.F64_add(base.F64_mul(b, F), G))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, H), I)), base.F64_add(base.F64_mul(b, J), K)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(b, n), l), base.F64_mul(b, L)), base.F64_add(p, base.F64_sub(o, q)))))
	}
	j = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if 4294934559 < uint32(j+-32752) {
		h = d
		goto a
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto c
	}
	return math.Float64frombits(uint64(0xfff0000000000000))
b:
	return y
a:
	i = h + -4604367669032910848
	f = base.I32_wrap_i64(int64(uint64(i)>>46)) & 63 << 4
	N = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	t = base.F64_add(N, base.F64_convert_i64_s(i>>52))
	A = 0
	u = *(*float64)(unsafe.Add(a, _consts[119]))
	O = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	P = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	Q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	c = base.F64_mul(O, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(h-i&-4503599627370496), P), Q))
	v = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	w = base.F64_mul(u, v)
	x = base.F64_add(t, w)
	g = base.F64_mul(c, c)
	R = *(*float64)(unsafe.Add(a, _consts[123]))
	S = *(*float64)(unsafe.Add(a, _consts[124]))
	T = *(*float64)(unsafe.Add(a, _consts[125]))
	U = *(*float64)(unsafe.Add(a, _consts[126]))
	V = *(*float64)(unsafe.Add(a, _consts[127]))
	W = *(*float64)(unsafe.Add(a, _consts[128]))
	X = *(*float64)(unsafe.Add(a, _consts[129]))
	y = base.F64_add(x, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(base.F64_mul(g, g), base.F64_add(base.F64_mul(c, R), S)), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(c, T), U)), base.F64_add(base.F64_mul(c, V), W)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(c, v), u), base.F64_mul(X, c)), base.F64_add(w, base.F64_sub(t, x)))))
	goto b
c:
	if d == 9218868437227405312 {
		y = l0
		goto b
	}
	if d < 0 {
		goto d
	}
	k = 32752
	if j&k != k {
		goto e
	}
d:
	s = base.F64_sub(l0, l0)
	return base.F64_div(s, s)
e:
	h = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) + -234187180623265792
	goto a
}
