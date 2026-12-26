package p46

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p40"
	"unsafe"
)

func Fn179(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, k, f, y, z, l, A, n, B, o, C, D, E, F, p int32
	var G, H, I, J, K, q, L, N, d, g, O, P, Q, r, R, S int32
	var T, U, s, t, u, V, W, X, Y, Z, e, h, aa, ab, i, ac int32
	var ad, ae, j, v, af, ag, ah, ai, aj, ak int32
	var w int64
	_, _ = T, af
	x = m.G0
	c = x - 112
	m.G0 = c
	k = 48
	base.MemoryFill(m, c - -64, int32(0), k)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if z&16 != 0 {
		goto g
	}
	l = 216
h:
	A = *(*int32)(unsafe.Add(a, uint32(y+l)))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if B&64 != 0 {
		goto i
	}
	o = 262
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if C&8 != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10397548
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Z
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if aa == 8 {
		goto n
	}
	if h != 0 {
		j = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i != 0 {
		goto o
	}
e:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+32))
	e = ae
	goto m
g:
	l = 220
	goto h
i:
	o = 6
	goto j
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	p = Fn4508(m, E+F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	m.StepsLeft = b - 1
	Fn4516(m, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn195(m, I, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(q)+20))
	N = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d = N
	g = L * 24
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if O != 0 {
		goto q
	}
r:
	s = 24
	d = d + s
	g = g - s
	goto p
a:
	m.StepsLeft = b
	return
q:
	P = *(*int32)(unsafe.Add(a, uint32(d+20)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if Q != 0 {
		goto s
	}
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	T = Fn4539(m, S, P, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto r
s:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	goto t
l:
	m.StepsLeft = b - 1
	u = Fn4508(m, t)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	Fn195(m, W, u)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	m.StepsLeft = b - 1
	af = Fn3203(m, c - -64, c+44)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	Fn3932(m, ah, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+92))
	m.StepsLeft = b - 1
	Fn4647(m, aj+16)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.G0 = c + 112
	m.StepsLeft = b
	return
d:
	v = 0
	goto f
u:
	v = j
	goto f
b:
	goto u
n:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = ab
	goto b
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ac != 1 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ad != 0 {
		j = 0
		goto b
	}
	goto e
	goto e
}
func Fn312(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, L, c, r, s, t, u, v, i, N, w, O, P, Q, j, x int32
	var y, k, z, f, g, R, S, T, U, V, W, X, A, B, l, C int32
	var D, E, d, Y, F, Z, G, aa, ab, H, I, n, J, o, K, ac int32
	var p, ad, ae, af, ag, ah, ai, h, q int32
	var aj int64
	_ = P
	e = 0
	L = m.G0
	c = L - 192
	m.G0 = c
	r = l0 + 38
	s = -1
	t = e
	u = e
	v = e
	i = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 1 {
		goto e
	}
	k = t
	z = u
	f = v
	g = i
f:
	if z == 0 {
		goto g
	}
	A = 1
h:
	*(*int32)(unsafe.Add(a, _consts[1])) = g
	B = A
	l = k
	C = f
	D = g
i:
	E = 0
	if base.B2i32(l1 != 16)|base.B2i32(B == E) == E {
		q = -1
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == Y {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F&64 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	G = Z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto a
	}
	if F&128 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = l
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
a:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ai)
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	q = h
b:
	m.G0 = c + 192
	m.StepsLeft = b
	return q
c:
	ab = int32(m.ExcTag)
	aj = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ab == 0 {
		goto k
	}
	m.ExcPending = 1
l:
	m.StepsLeft = b
	return 0
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if N != 1 {
		q = 0
		goto b
	}
	w = l0 + 4
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O == 0 {
		goto m
	}
	P = 12716144
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	j = c + 16
	*(*int32)(unsafe.Add(a, _consts[1])) = j
	x = c + 12
	y = 0
	if 0|base.B2i32(x == y) == y {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	B = 1
	l = r
	C = w
	D = i
	goto i
o:
	k = r
	z = 0
	f = w
	g = Q
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	goto o
g:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = k
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	W = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, S, T, U, V, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	A = base.B2i32(W == -1)
	goto h
j:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	H = int32(aj)
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	J = c + 12
	o = 0
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if base.B2i32(K == o)|base.B2i32(J == o) == o {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if p != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn10404(m, n, I)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if ac == J {
		goto s
	}
	p = 0
t:
	goto q
s:
	p = K
	goto t
r:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+188))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+184))
	af = *(*int32)(unsafe.Add(a, uint32(c)+180))
	s = p
	t = ad
	u = I
	v = ae
	i = af
	goto d
}
func Fn453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, E, F, p, G, H, q, I, e, l, J, K, d, r int32
	var s, h, f, t, L, u, N, O, g, P, n, v, Q, R, o, w int32
	var S, T, i, U, j, x, k, V, y, z, A, W, X, Y, Z, aa int32
	var ab, ac, ad, B int32
	_ = ac
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if F&2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if p == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, uint32(G+p)))
	q = H
g:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	e = E
	l = D * 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if J == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e+20)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if r&2 != 0 {
		goto i
	}
	g = r
j:
	if g&4 != 0 {
		goto k
	}
	if g&512 != 0 {
		goto a
	}
l:
	n = 0
	v = g & 16
	if base.B2i32(l2 == n)|base.B2i32(v == n) == n {
		goto m
	}
	if l2|v != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	i = I + (T-32)&-16
n:
	if i == 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	j = i
	x = U
o:
	if x == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if y&65280 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if z&15 != 8 {
		goto q
	}
	A = 0
r:
	if A == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4651(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
b:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if Y == 11 {
		goto t
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	ac = Fn4539(m, ab, K, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
a:
	B = 24
	e = e + B
	l = l - B
	goto h
d:
	q = l1 + 32
	goto g
u:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	goto u
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = s
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto w
	}
	if l0 != h {
		goto x
	}
	u = 1
y:
	if u == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = O
	goto j
x:
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h = N
	goto v
w:
	f = l0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 0
	if base.B2i32(f == t)|base.B2i32(s == f) != 0 {
		u = base.B2i32(f != t)
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f = L
	goto z
k:
	if g&512 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if P == l0 {
		goto l
	}
	goto a
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Q + R<<4
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if w != 12 {
		j = o
		x = w
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	i = S
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto b
q:
	A = z & 128
	goto r
s:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	goto b
c:
	m.StepsLeft = b
	return
t:
	m.StepsLeft = b - 1
	Z = Fn3201(m, c, l1)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z != 0 {
		goto e
	}
	goto f
	goto f
}
func Fn512(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, b, f, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, d, C, D, g, E, F, G, H, I, J, K, h int32
	var L, i, j, N, O, P, Q int32
	e = 0
	k = m.G0
	b = k - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(f)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 59
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	m.StepsLeft = c - 1
	o = Fn709(m, l, 8719309, b)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	t = Fn508(m, l0, q, r, s)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+116))
	m.StepsLeft = c - 1
	Fn784(m, w, x, z, b+40)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	if B != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d != 0 {
		goto c
	}
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	if J == 0 {
		goto e
	}
	h = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == h {
		goto b
	}
	i = h
f:
	j = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = c - 1
	Fn509(m, 0, N, j, P, b+40)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if C&64 != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
	g = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = c - 1
	Fn509(m, 0, E, 3, G, b+40)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	if I != 0 {
		goto b
	}
	goto d
g:
	g = 6
	goto h
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = K
	goto f
}
func Fn631(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i, j, k int32
	switch l0 - 21 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 185, 186, 188, 189, 190, 191, 192, 193, 194, 195, 196, 197, 199, 200, 201, 202, 203, 204, 205, 206, 209, 216, 218, 220, 222, 223, 224, 225, 226, 227, 228, 229, 230, 231, 232, 233, 234, 235, 236, 237, 238, 239, 240, 241, 242, 243, 244, 245, 246, 248, 249, 250, 251, 252, 253, 254, 255, 256, 257, 258, 259, 260, 261, 262, 263, 264, 265, 266, 267, 268, 269, 270, 271, 272, 273, 274, 275, 276, 277, 278, 279, 280, 281, 282, 286, 288, 289, 290, 291, 292, 294, 296, 297, 298, 299, 300, 301, 302, 303, 304, 305, 306, 308, 309, 310, 311, 317, 318, 319, 320, 322, 323, 324, 325, 326, 327, 328, 329, 330, 331, 332, 333, 334, 335, 336, 337, 338, 339, 340, 341, 342, 343, 344, 345, 346, 347, 348, 349, 350:
		goto c
	default:
	case 314:
		goto d
	case 351:
		goto e
	}
a:
	m.StepsLeft = a
	return
c:
	j = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn602(m, j)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	m.StepsLeft = a
	return
e:
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn602(m, h)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
d:
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if e&64 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	d = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	if d != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		m.StepsLeft = a
		return
	}
b:
	m.StepsLeft = a
	return
}
func Fn636(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, j, s, t, u, k, l, e, h, v, n, w, o, d, i int32
	var x, y, z, A, B, C, D, E, f, F, G, H, I, J, p, K int32
	var q, L, N, O, P, Q, R, S, T, U, V, W, X, Y, g int32
	_, _, _, _, _ = t, z, D, Q, T
	r = m.G0
	c = r - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 8664178, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = l0 + 8
	l = l0 + 12
	e = j
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	h = Fn653(m, c+32, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = h - 392
	switch n {
	case 0, 1:
		goto f
	case 2, 3, 4:
		goto g
	case 5:
		goto h
	default:
	}
	if uint32(h-346) < 9 {
		d = k
		goto b
	}
	switch h - 267 {
	case 0:
		goto i
	case 1, 2:
		goto j
	default:
	}
	if h == 0 {
		goto k
	}
	if h == 34 {
		d = l
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if w != 0 {
		goto l
	}
	o = 16
m:
	d = l0 + o
b:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != e {
		goto n
	}
	f = e
o:
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn635(m, F, G)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if uint32(n) < 6 {
		g = f
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if I != 6 {
		g = f
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if J == 0 {
		g = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	q = K - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		g = f
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4930(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = f
c:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	e = g
	goto e
a:
	m.StepsLeft = b
	return
h:
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Fn635(m, W, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = e
	goto c
k:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != e {
		goto p
	}
d:
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, 8649362, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn504(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	d = l0 + 4
	goto b
i:
	d = l0
	goto b
j:
	d = l
	goto b
g:
	d = k
	goto b
l:
	o = 8
	goto m
n:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != e {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, 8664153, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
s:
	f = i
	goto o
q:
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, 8648952, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == B {
		goto s
	}
	goto r
p:
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, 8648952, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, o, p, A, B, q, C, k, D, r, E, F, G, H, f int32
	var g, l, s, I, J, K, L, N, O, t, P, Q, R, d, e, S int32
	var u, v, T, w, h, U, V, W, X, n, Y, Z, aa, x, ab, y int32
	var ac, i, ad, ae, af, j int32
	var ag, ah, ai int64
	z = m.G0
	c = z - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if o&262143 != 1022 {
		goto f
	}
	p = 0
g:
	if p == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if q&65280 != 0 {
		goto i
	}
j:
	r = -1
	m.StepsLeft = b - 1
	E = Fn3201(m, c, l2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto k
	}
	H = m.G0
	f = H - 16
	m.G0 = f
	g = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if int32(uint32(l)>>(uint(s)%32))&g != 0 {
		i = g
		goto b
	}
	if base.B2i32(l&29392896 == 0)|base.B2i32(s != 8) != 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ag = *(*int64)(unsafe.Add(a, uint32(l0+28)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ag
	m.StepsLeft = b - 1
	L = Fn3238(m, I, f+8, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		i = g
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = O
m:
	m.StepsLeft = b - 1
	P = Fn3229(m, t, c, 1, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		i = g
		goto b
	}
	R = m.G0
	d = R - 32
	m.G0 = d
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah
	m.StepsLeft = b - 1
	e = Fn4765(m, d+24)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 10 {
		goto n
	}
	w = c
	h = u
o:
	if h == 0 {
		goto p
	}
	if h == 8 {
		goto q
	}
	m.StepsLeft = b - 1
	X = Fn667(m, h)
	a = m.M
	b = m.StepsLeft
	n = X
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	m.StepsLeft = b - 1
	Fn4472(m, 8624808, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&64 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto c
	}
	if x&128 != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.G0 = d + 32
	i = 0
b:
	m.G0 = f + 16
	if i == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	ai = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	j = 0
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return j
f:
	p = o & 33554431
	goto g
h:
	m.StepsLeft = b - 1
	A = Fn3201(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		j = A
		goto d
	}
a:
	m.StepsLeft = b
	return 0
i:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	goto j
k:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = r
	goto d
l:
	t = l
	goto m
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	h = T
	goto o
p:
	n = 8510066
	goto e
q:
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	n = W + 16
	goto e
r:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
s:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = r
	goto d
}
func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, D, E, F, G, i, H, I, J, K, r, j, s, k, e, f int32
	var l, t, u, v, L, n, w, N, O, x, P, Q, R, y, o, S int32
	var T, c, g, U, z, A, V, d, W, B, C, X, Y, Z, h, aa int32
	var ab int32
	var p int64
	if l2 == 0 {
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	j = r
b:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	p = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = p
	k = base.I32_wrap_i64(int64(uint64(p) >> 32))
	if k&8388608 == s {
		h = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k & -8388609
	e = base.I32_wrap_i64(p)
	f = 1
	l = 12
	t = e
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = 124
	m.StepsLeft = b - 1
	v = Fn10588(m, t, u)
	a = m.M
	b = m.StepsLeft
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if L == u {
		goto f
	}
	n = 0
g:
	if n != 0 {
		goto h
	}
	if f == 1 {
		goto i
	}
	m.StepsLeft = b - 1
	o = Fn4928(m, l)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T&-29622273 | 4456448
	c = e
	g = o + 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	z = 124
	m.StepsLeft = b - 1
	A = Fn10588(m, c, z)
	a = m.M
	b = m.StepsLeft
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if V == z {
		goto k
	}
	d = 0
l:
	if d != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	W = Fn10596(m, c)
	a = m.M
	b = m.StepsLeft
	B = W
n:
	m.StepsLeft = b - 1
	C = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, B, 1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4477(m, C)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 16777216
	*(*int32)(unsafe.Add(a, uint32(g-4))) = C
	if d != 0 {
		c = d + 1
		g = g + 8
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = Z
c:
	if h&2097152 != 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	D = Fn10596(m, q)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, q, D, 1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i == 0 {
		j = 0
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn10596(m, i)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, i, H, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		j = J
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	n = v
	goto g
h:
	w = 1
	f = f + w
	l = l + 8
	t = n + w
	goto e
i:
	m.StepsLeft = b - 1
	N = Fn10596(m, e)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	x = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, e, N, 1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4477(m, x)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = R | 16777216
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	h = y
	goto c
k:
	d = A
	goto l
m:
	B = d - c
	goto n
o:
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h | 16777344
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	goto p
}
func Fn855(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, d, H, l, c, w, x, y, I, f, n, r, s, e, i, J int32
	var z, K, L, N, O, o, p, P, A, t, Q, B, j, R, u, v int32
	var C, D, g, q, S, T, E, h, U, V, W, X, k, Y, Z, aa int32
	var ab, F, ac int32
	_ = V
	G = m.G0
	d = G - 32
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	l = H
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	if c == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 61
	m.StepsLeft = b - 1
	y = Fn10588(m, c, x)
	a = m.M
	b = m.StepsLeft
	I = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if I == x {
		goto h
	}
	f = 0
i:
	if base.B2i32(f == 0)|base.B2i32(c == f) != 0 {
		goto a
	}
	n = c
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) < uint32(f) {
		goto k
	}
	s = f + 1
	m.StepsLeft = b - 1
	e = Fn10596(m, s)
	a = m.M
	b = m.StepsLeft
	if 2 <= uint32(e) {
		goto l
	}
	if e == 0 {
		goto m
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	O = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[12])))
	o = O
f:
	p = f - c
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	P = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if P&64 != 0 {
		goto n
	}
	A = 262
o:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	t = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if 57 < t {
		goto d
	}
	if t <= 47 {
		goto p
	}
q:
	B = d + 12
	j = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	u = base.B2i32(R == 45)
	v = int32(*(*int8)(unsafe.Add(a, uint32(c+u))))
	if base.B2i32(v == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		h = j
		goto b
	}
	C = p - u
	D = 10
	if base.B2i32(D < C)|base.B2i32(C == D)&base.B2i32(51 <= v) != 0 {
		h = j
		goto b
	}
	g = v - 48
	q = u + 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	if p == q {
		goto s
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+q))))
	E = (T - 48) & 255
	if 9 < uint32(E) {
		h = j
		goto b
	}
	g = g*10 + E
	q = q + 1
	goto r
t:
	m.G0 = d + 32
	m.StepsLeft = b
	return
e:
	goto t
a:
	l = l + 4
	goto g
h:
	f = y
	goto i
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(r == 32)|base.B2i32(r == 46)|base.B2i32(r == 91) != 0 {
		goto a
	}
	n = n + 1
	goto j
l:
	m.StepsLeft = b - 1
	i = Fn4981(m, e, 1, 24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	z = i + 16
	if e != 0 {
		goto u
	}
v:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(z+e))) = uint8(K)
	o = i
	goto f
c:
	m.StepsLeft = b
	return
u:
	base.MemoryCopy(m, z, s, e)
	goto v
m:
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	o = L
	goto f
n:
	A = 6
	goto o
d:
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	k = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, p, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4538(m, w, k, d+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aa&64 != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	F = ab - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	goto a
p:
	if t != 45 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((Q-58)&255) < 246 {
		goto d
	}
	goto q
w:
	if h == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	V = Fn4553(m, w, U, d+16)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto a
b:
	goto w
s:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if S == 45 {
		goto x
	}
	if g < 0 {
		h = j
		goto b
	}
y:
	h = 1
	goto b
x:
	if g-1 < 0 {
		h = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0 - g
	goto y
}
func Fn909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, e, G, f, n, o, c, p, h, q, r, g, i, j, s, t int32
	var d, u, v, H, w, x, I, y, J, K, z, L, A, N, O, B int32
	var P, Q, k, C, D, E, R, S, F int32
	l = 0
	m.StepsLeft = a - 1
	e = Fn4978(m, l1&-8+24)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	f = e + 16
	n = l0
	o = l1
	c = l
	p = l
	h = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = n
	r = o
	g = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = q
	j = 1 - r
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 1 {
		goto j
	}
	if h&3 == 1 {
		goto k
	}
	D = 0
l:
	if D != 0 {
		goto a
	}
	E = 0
	if base.B2i32(l2 == E)|base.B2i32(g == E) != 0 {
		goto c
	}
	if 2 < uint32(g) {
		goto a
	}
	if (g+h)&3 == 0 {
		goto c
	}
a:
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		m.StepsLeft = a
		return 0
	}
f:
	m.StepsLeft = a
	return 0
d:
	F = 1
	i = i + F
	j = j + F
	goto i
c:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	S = 0
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(S)
	m.StepsLeft = a
	return e
j:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if s == 61 {
		goto m
	}
	d = int32(*(*int16)(unsafe.Add(b, uint32(s<<1)+uint32(_consts[14]))))
	if l2 == 0 {
		goto n
	}
	if d == -1 {
		goto d
	}
	if d == -2 {
		goto a
	}
	u = 0
	if g == u {
		v = u
		goto e
	}
	goto a
m:
	t = 1
	q = i + t
	r = 0 - j
	g = g + t
	goto h
e:
	switch h&3 - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	H = d << 2
	*(*uint8)(unsafe.Add(b, uint32(c+f))) = uint8(H)
	k = c
b:
	C = 1
	n = i + C
	o = 0 - j
	c = k
	p = v
	h = h + C
	goto g
r:
	v = g
	goto e
n:
	if 0 <= d {
		goto r
	}
	goto d
q:
	B = c + f
	P = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	Q = P | d
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(Q)
	k = c + 1
	goto b
p:
	z = c + 1
	L = d << 6
	*(*uint8)(unsafe.Add(b, uint32(f+z))) = uint8(L)
	A = c + f
	N = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	O = N | int32(uint32(d)>>2)
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(O)
	k = z
	goto b
o:
	w = c + 1
	x = 4
	I = d << (uint(x) % 32)
	*(*uint8)(unsafe.Add(b, uint32(f+w))) = uint8(I)
	y = c + f
	J = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	K = J | int32(uint32(d)>>(uint(x)%32))
	*(*uint8)(unsafe.Add(b, uint32(y))) = uint8(K)
	k = w
	goto b
k:
	D = l2
	goto l
}
func Fn1042(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, f, H, I, J, K, L, N int32
	var g, O, P, Q, R, h, S, T, U, V, W, X, Y, Z, aa int32
	var d, ab, e int64
	m.StepsLeft = b - 1
	c = Fn1047(m, l0)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch j - 1 {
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
	case 7:
		goto j
	case 8:
		goto k
	default:
	}
b:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(R)+196)) = h
	S = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(S)+172)) = h
	if l4 == 0 {
		goto l
	}
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Y)+152)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(aa)+160)) = l1
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(G)+196)) = f
	H = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(H)+168)) = f
	if l4 == 0 {
		goto n
	}
o:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	ab = *(*int64)(unsafe.Add(a, uint32(g)+88))
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = ab + (l1-base.I64_extend_i32_u(base.B2i32(0 < l1)))*7
	O = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+128)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(Q)+132)) = l2
	m.StepsLeft = b
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1054(m, l3, D+72, l1, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1054(m, l3, A+80, l1, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1054(m, l3, x+88, l1, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1054(m, l3, u+96, l1, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1054(m, l3, r+104, l1, s)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1054(m, l3, o+112, l1, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	k = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1054(m, l3, k+120, l1, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	I = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(I)+184)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = d
	L = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = d
	N = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(N)+48)) = d
	goto o
l:
	T = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(T)+184)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	e = 0
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = e
	V = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = e
	W = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(W)+40)) = e
	X = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int64)(unsafe.Add(a, uint32(X)+48)) = e
	goto m
}
func Fn1113(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, P, c, p, q, Q, i, R, S, r, s, T, f, j, k, U int32
	var V, t, u, v, W, X, w, x, y, z, A, B, C, Y, l, Z int32
	var n, aa, d, ab, ac, g, ad, ae, af, D, E, e, ag, F, ah, ai int32
	var aj, ak, al, am, h, G, H, I, an, ao, ap, J, aq int32
	var ar, as, at, K, L, N, au, O int64
	o = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-3) <= 4294967293 {
		goto f
	}
	i = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 6 {
		goto g
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn689(m, i, r)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if s != 0 {
		f = s
		goto d
	}
	w = i
	x = r
	y = 4
h:
	z = 9
	A = w
	B = y
	C = x
i:
	m.StepsLeft = b - 1
	Fn672(m, z, C, 0, B, A)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Z == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	n = Fn1101(m)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn972(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = n
	if l == 0 {
		goto k
	}
	ac = m.G0
	g = ac - 16
	m.G0 = g
	m.StepsLeft = b - 1
	ad = Fn10417(m, g)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		goto l
	}
	at = *(*int64)(unsafe.Add(a, uint32(g)))
	K = at
m:
	m.G0 = g + 16
	L = K
n:
	m.StepsLeft = b - 1
	Fn954(m, d, L)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = *(*int32)(unsafe.Add(a, _consts[15]))
	if D != 0 {
		goto o
	}
	E = 9192484
p:
	m.StepsLeft = b - 1
	e = Fn1033(m, f+16, af, c+8, E)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.StepsLeft = b - 1
	Fn982(m, F)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1053(m, e, d, 2)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn970(m, e, n)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = c + 12
	N = *(*int64)(unsafe.Add(a, uint32(e)+176))
	if uint64(N-2147483648) <= 18446744069414584319 {
		goto r
	}
	if h != 0 {
		goto s
	}
	O = N
t:
	H = base.I32_wrap_i64(O)
u:
	I = H
v:
	m.StepsLeft = b - 1
	Fn973(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn973(m, e)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	goto b
x:
	l = 0
	goto c
f:
	q = 1
	m.StepsLeft = b - 1
	Fn671(m, q, 2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		z = q
		A = o
		B = 0
		C = o
		goto i
	}
a:
	m.StepsLeft = b
	return
d:
	j = 1
	if p == j {
		l = j
		goto c
	}
	k = l0 - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch U - 1 {
	case 0:
		t = 0
		u = j
		goto e
	default:
	case 3:
		goto y
	}
	v = 2
	m.StepsLeft = b - 1
	W = Fn696(m, k, c+4, v)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto x
	}
	w = k
	x = v
	y = 1
	goto h
g:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	f = S
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	l = u
	goto c
y:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	t = V
	u = 0
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	ar = int64(*(*int32)(unsafe.Add(a, uint32(c)+4)))
	L = ar
	goto n
l:
	m.StepsLeft = b - 1
	as = Fn10421(m, 0)
	a = m.M
	b = m.StepsLeft
	K = as
	goto m
o:
	E = D
	goto p
q:
	m.StepsLeft = b - 1
	Fn973(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn973(m, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	G = 0
	if h == G {
		H = G
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	I = 0
	goto v
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	au = *(*int64)(unsafe.Add(a, uint32(e)+176))
	O = au
	goto t
w:
	J = 0
	m.StepsLeft = b - 1
	Fn10345(m, J, 2, 8472932, J)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1123(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, i, j, k, x, f, y, z, l, A, B, g, n, o, C int32
	var D, e, E, p, q, F, c, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, r, Y, Z, s, aa, ab, ac, ad int32
	var ae, af, ag int32
	var ah, ai, t, aj, ak, al, am, an, h, ao, ap, aq, u, ar, as, at int64
	var au, av, v int64
	w = m.G0
	d = w - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(i) {
		goto f
	}
	if i == 0 {
		goto b
	}
	f = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch y - 1 {
	case 0:
		goto b
	default:
	case 3:
		goto g
	}
	l = 1
	m.StepsLeft = b - 1
	A = Fn696(m, f, d+12, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	g = l
	n = f
	o = 9
h:
	m.StepsLeft = b - 1
	Fn672(m, o, g, 0, g, n)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	q = Fn1101(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn972(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = q
	aj = int64(*(*int32)(unsafe.Add(a, uint32(d)+12)))
	m.StepsLeft = b - 1
	Fn954(m, c, aj)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	I = Fn4508(m, 11)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	K = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8452678, 7, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8448302, 7, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8437586, 5, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8398349, 4, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(c)))
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	am = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	an = Fn958(m, ak, al, am, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn721(m, l1, 8398241, 4, base.I32_wrap_i64(an))
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8484747, 3, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8476894, 4, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(c)))
	ao = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if h&3 == 0 {
		goto i
	}
j:
	r = 9192576
k:
	as = int64(*(*int32)(unsafe.Add(a, uint32(r+base.I32_wrap_i64(ao)<<2))))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8398233, 4, base.I32_wrap_i64(ap+as-1))
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	au = *(*int64)(unsafe.Add(a, uint32(c)+8))
	av = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	v = Fn957(m, at, au, av)
	a = m.M
	b = m.StepsLeft
	if v < 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)<<2)+uint32(_consts[16])))
	s = Z
m:
	m.StepsLeft = b - 1
	Fn726(m, l1, 8398354, 7, s)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[17])))
	m.StepsLeft = b - 1
	Fn726(m, l1, 8518232, 5, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn729(m, l1, 0, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn973(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	goto c
b:
	D = m.G0
	e = D - 16
	m.G0 = e
	m.StepsLeft = b - 1
	E = Fn10417(m, e)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto n
	}
	ai = *(*int64)(unsafe.Add(a, uint32(e)))
	t = ai
o:
	m.G0 = e + 16
	p = base.I32_wrap_i64(t)
	goto e
f:
	j = 1
	k = 0
	m.StepsLeft = b - 1
	Fn671(m, k, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		g = 0
		n = k
		o = j
		goto h
	}
a:
	m.StepsLeft = b
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	p = z
	goto e
n:
	m.StepsLeft = b - 1
	ah = Fn10421(m, 0)
	a = m.M
	b = m.StepsLeft
	t = ah
	goto o
i:
	aq = base.I64_rem_s(h, int64(400))
	u = 0
	ar = base.I64_rem_s(h, int64(100))
	if base.B2i32(aq == u)|base.B2i32(ar != u) != 0 {
		r = 9192512
		goto k
	}
	goto j
l:
	s = 8483349
	goto m
}
func Fn1277(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, K, d, i, r, L, n, N, O, s, t, P, o, h, p, Q int32
	var R, u, S, T, q, v, w, x, U, V, e, W, y, z, A, X int32
	var j, k, l, B, C, D, E, Y, f, c, F, Z, G, aa, H, I int32
	var ab, ac, J int32
	g = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 11
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-5) <= 4294967291 {
		goto h
	}
	n = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto i
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn689(m, n, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t != 0 {
		o = t
		goto d
	}
	j = n
	k = 4
	l = s
c:
	B = 9
	C = j
	D = k
	E = l
j:
	m.StepsLeft = b - 1
	Fn672(m, B, E, 0, D, C)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	F = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if F == 0 {
		goto k
	}
	G = 16
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c != 0 {
		goto l
	}
	H = 0
m:
	m.StepsLeft = b - 1
	I = Fn1275(m, o+G, F, l2, aa, H, f, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	ac = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ac&64 != 0 {
		goto n
	}
	J = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	goto e
p:
	f = base.B2i32(A != 0)
	c = e
	goto b
q:
	f = 0
	c = e
	goto b
h:
	r = 1
	m.StepsLeft = b - 1
	Fn671(m, r, 4)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		B = r
		C = g
		D = 0
		E = g
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	h = 1
	if i == h {
		f = h
		c = g
		goto b
	}
	p = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 4 {
		goto r
	}
	u = 2
	m.StepsLeft = b - 1
	S = Fn696(m, p, d+12, u)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto f
	}
	j = p
	k = 0
	l = u
	goto c
i:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	o = O
	goto d
f:
	if uint32(i) < 3 {
		f = h
		c = g
		goto b
	}
	q = l0 + 80
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if v != 6 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	e = V
g:
	if i != 4 {
		f = h
		c = e
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	switch W - 2 {
	case 0:
		goto q
	case 1:
		f = h
		c = e
		goto b
	default:
	}
	y = 4
	z = l0 + 96
	m.StepsLeft = b - 1
	A = Fn693(m, z, y)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if A != 2 {
		goto p
	}
	j = z
	k = 2
	l = y
	goto c
r:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	goto f
s:
	if v == 1 {
		e = g
		goto g
	}
	w = 3
	m.StepsLeft = b - 1
	x = Fn689(m, q, w)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x != 0 {
		e = x
		goto g
	}
	j = q
	k = 5
	l = w
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	goto e
l:
	H = c + G
	goto m
n:
	J = 6
	goto o
}
func Fn1313(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, E, b, d, g, F, h, G, H, p, q, I, r, s, t, u int32
	var J, K, L, N, e, v, w, O, x, i, j, y, z, P, k, Q int32
	var R, S, A, T, U, l, V, B, C, D, W, X, Y, Z, n int32
	var f int64
	_, _, _, _ = J, Q, S, W
	o = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	if d == o {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l0&1|h&64 == 0 {
		goto g
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 8
	if h&8192 == 0 {
		goto h
	}
i:
	L = *(*int32)(unsafe.Add(a, _consts[18]))
	if L == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, _consts[19]))
	e = N
k:
	if e == 0 {
		k = o
		goto b
	}
	v = 0
	if v < e {
		goto l
	}
	w = v
m:
	O = *(*int32)(unsafe.Add(a, _consts[20]))
	x = w + 1
	i = O
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = x - 1
	y = 0
	z = base.B2i32(j != y)
	if j == y {
		k = z
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != P {
		x = j
		i = i + 4
		goto n
	}
	k = z
b:
	Q = 12623520
	R = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = R - 1
	S = 12623520
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	if A <= 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, _consts[20]))
	U = *(*int32)(unsafe.Add(a, _consts[21]))
	l = T + U*(A-1)
p:
	if l != 0 {
		goto q
	}
	B = 0
r:
	*(*int32)(unsafe.Add(a, _consts[18])) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if base.B2i32(D == 0)|base.B2i32(15 < uint32(l0)) != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	W = Fn1306(m, C, D)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	if k != 0 {
		goto s
	}
d:
	m.StepsLeft = c - 1
	Fn1310(m, b+44)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = 1
e:
	m.G0 = b + 80
	m.StepsLeft = c
	return n
f:
	if uint32(l0) < 16 {
		goto t
	}
	g = 8570961
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	m.StepsLeft = c - 1
	Fn10345(m, 8508911, 8, 8456650, b)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = 0
	goto e
t:
	g = 8574000
	goto u
a:
	m.StepsLeft = c
	return 0
g:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	p = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + p
	if uint32(l0) < uint32(p) {
		goto v
	}
	q = 8570961
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	m.StepsLeft = c - 1
	Fn10345(m, 8508911, 8, 8693150, b+16)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = 0
	goto e
v:
	q = 8574000
	goto w
h:
	r = h & 4096
	if uint32(l0) < 16 {
		goto x
	}
	s = 0
y:
	if s == 0 {
		goto z
	}
A:
	m.StepsLeft = c - 1
	J = Fn1309(m, d, b+44)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto i
x:
	s = r
	goto y
z:
	if r != 0 {
		goto B
	}
	t = 11
C:
	if uint32(l0) <= 15 {
		goto D
	}
	u = t
E:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	goto A
B:
	t = 10
	goto C
D:
	u = 9
	goto E
j:
	e = 0
	goto k
l:
	w = e
	goto m
o:
	l = 0
	goto p
q:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	B = V
	goto r
s:
	m.StepsLeft = c - 1
	Fn1304(m, b+40)
	a = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1588(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, G, q, H, r, i, I, J, s, t, K, u, v, w, x, L int32
	var d, N, O, j, y, f, P, k, Q, g, c, R, l, S, T, n int32
	var z, A, h, B, C, U, D, e, V, o, W, E, F, X, Y int32
	p = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != p {
		goto d
	}
	i = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto e
	}
	s = 1
	m.StepsLeft = b - 1
	t = Fn689(m, i, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto b
	}
	u = s
	v = 9
	w = i
	x = 4
f:
	m.StepsLeft = b - 1
	Fn672(m, v, u, 0, x, w)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N == 0 {
		goto g
	}
	j = d + 16
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = base.B2i32(uint32(j+y) <= uint32(f))
	if uint32(j+y) <= uint32(f) {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(uint32((k-123)&255) < 181)|base.B2i32(uint32(k-58) < 7) != 0 {
		goto c
	}
	if 5 < uint32(k-91) {
		f = f + 1
		goto h
	}
c:
	if P == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	c = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	l = c + 16
	if g != 0 {
		goto j
	}
k:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = T
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = c + n
	A = z + 15
	h = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if h == 57 {
		goto m
	}
	if base.B2i32(h != 122)&base.B2i32(h != 90) != 0 {
		goto n
	}
	B = h - 25
o:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(B)
	C = n - 1
	if C != 0 {
		n = C
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = U + 1
	m.StepsLeft = b - 1
	e = Fn4978(m, D&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o != 0 {
		goto p
	}
q:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o+17))) = uint8(W)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if E == 48 {
		goto r
	}
	F = E
s:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(F)
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = b
	return
d:
	q = 1
	m.StepsLeft = b - 1
	Fn671(m, q, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		r = 0
		u = r
		v = p
		w = 0
		x = r
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	d = J
	goto b
g:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8438994, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	base.MemoryCopy(m, l, d+16, g)
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	Y = h + 1
	*(*uint8)(unsafe.Add(a, uint32(z+15))) = uint8(Y)
	m.StepsLeft = b
	return
m:
	B = 48
	goto o
p:
	base.MemoryCopy(m, e+17, l, o)
	goto q
r:
	F = 49
	goto s
}
func Fn1614(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, t, J, i, K, L, u, v, N, j, k, O, P, w, x, Q int32
	var y, R, z, A, B, S, g, l, T, C, n, D, E, U, h, c int32
	var d, V, F, W, e, f, X, G, Y, H, I, o, p, q, r, Z int32
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t&-2 != 2 {
		goto e
	}
	i = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto f
	}
	u = 1
	m.StepsLeft = b - 1
	v = Fn689(m, i, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if v == 0 {
		H = i
		I = u
		goto c
	}
	j = v
g:
	k = l0 - -64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O == 6 {
		goto h
	}
	w = 2
	m.StepsLeft = b - 1
	x = Fn689(m, k, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if x == 0 {
		H = k
		I = w
		goto c
	}
	y = x
i:
	if t == 2 {
		g = 0
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch R - 2 {
	case 0:
		goto j
	case 1:
		g = 1
		goto b
	default:
	}
	z = 3
	A = l0 + 80
	m.StepsLeft = b - 1
	B = Fn693(m, A, z)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if B != 2 {
		goto k
	}
	o = A
	p = 2
	q = z
	r = 9
d:
	m.StepsLeft = b - 1
	Fn672(m, r, q, 0, p, o)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		o = s
		p = 0
		q = s
		r = 1
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	o = H
	p = 4
	q = I
	r = 9
	goto d
f:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	j = L
	goto g
h:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	y = P
	goto i
b:
	l = j + 16
	T = int32(*(*int8)(unsafe.Add(a, uint32(y)+16)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = C
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == 0 {
		goto m
	}
	D = n - 1
	E = D + l
	U = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if U != T&255 {
		n = D
		goto l
	}
	h = E
n:
	if h == 0 {
		goto o
	}
	c = h - l
	if g != 0 {
		goto p
	}
	e = C - c
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	G = f + 16
	if e != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+G))) = uint8(Y)
	m.StepsLeft = b
	return
k:
	g = base.B2i32(B != 0)
	goto b
j:
	g = 0
	goto b
m:
	h = 0
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	F = d + 16
	if c != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(c+F))) = uint8(W)
	m.StepsLeft = b
	return
s:
	base.MemoryCopy(m, F, l, c)
	goto t
q:
	base.MemoryCopy(m, G, h, e)
	goto r
}
func Fn1628(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, p, U, q, d, V, W, r, s, X, t, Y, u, e, Z int32
	var aa, v, w, ab, f, g, ac, ad, x, y, ae, h, i, af, ag, z int32
	var A, ah, j, k, B, C, D, E, ai, l, aj, F, G, H, I, J int32
	var ak, al, K, n, L, am, N, O, P, Q, R, S, T, an, ao, ap int32
	var aq, ar int32
	o = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) <= 2 {
		goto h
	}
	if c != 3 {
		goto i
	}
	e = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto j
	}
	v = 1
	m.StepsLeft = b - 1
	w = Fn689(m, e, v)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if w == 0 {
		j = e
		k = v
		goto b
	}
	f = w
k:
	g = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac == 6 {
		goto l
	}
	x = 2
	m.StepsLeft = b - 1
	y = Fn689(m, g, x)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if y == 0 {
		j = g
		k = x
		goto b
	}
	h = y
m:
	i = l0 + 80
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if af == 6 {
		goto n
	}
	z = 3
	m.StepsLeft = b - 1
	A = Fn689(m, i, z)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if A != 0 {
		l = A
		goto c
	}
	j = i
	k = z
b:
	B = 4
	C = j
	D = k
	E = 9
o:
	m.StepsLeft = b - 1
	Fn672(m, E, D, 0, B, C)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	m.StepsLeft = b - 1
	Fn1630(m, l1, n, aq)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ap = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	m.StepsLeft = b
	return
q:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ao != 0 {
		goto p
	}
	goto d
e:
	m.StepsLeft = b - 1
	Fn672(m, T, S, 0, Q, R)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b
	return
f:
	Q = P
	R = N
	S = O
	T = 9
	goto e
g:
	L = l0 - -64
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if am == 7 {
		goto q
	}
	N = L
	O = 2
	P = 6
	goto f
h:
	if c != 2 {
		goto r
	}
	d = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 6 {
		goto s
	}
	r = 1
	m.StepsLeft = b - 1
	s = Fn689(m, d, r)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if s != 0 {
		n = s
		goto g
	}
	N = d
	O = r
	P = 4
	goto f
r:
	p = 2
	m.StepsLeft = b - 1
	Fn671(m, p, p)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		q = 0
		Q = q
		R = q
		S = o
		T = 1
		goto e
	}
a:
	m.StepsLeft = b
	return
s:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	n = W
	goto g
c:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aj == 0 {
		goto d
	}
	F = 16
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(G) < uint32(H) {
		goto t
	}
	I = H
u:
	m.StepsLeft = b - 1
	J = Fn1629(m, f, h+F, l+F, I)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	al = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if al&64 != 0 {
		goto v
	}
	K = 262
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	m.StepsLeft = b
	return
i:
	t = 3
	m.StepsLeft = b - 1
	Fn671(m, t, t)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = 0
	B = u
	C = u
	D = o
	E = 1
	goto o
j:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	f = aa
	goto k
l:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	h = ad
	goto m
n:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	l = ag
	goto c
t:
	I = G
	goto u
v:
	K = 6
	goto w
}
func Fn1648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, e, H, x, I, J, h, y, K, L, i, o, p, f int32
	var N, z, O, P, j, A, Q, R, k, q, r, g, S, B, T, U int32
	var C, V, W, s, t, u, X, l, n, D, E, F, Y, v, w, Z int32
	var aa int32
	d = 0
	G = m.G0
	c = G - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch H - 6 {
	case 0:
		i = l1
		o = e
		p = d
		goto b
	case 1:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = I
	if x&65280 != 0 {
		goto h
	}
i:
	h = c + 32
	m.StepsLeft = b - 1
	y = Fn702(m, h, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if y != 0 {
		i = h
		o = y
		p = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 26, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	D = h
	E = l2
	F = l3
j:
	m.StepsLeft = b - 1
	Fn4647(m, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = E
	w = F
k:
	if c+16 == v {
		goto l
	}
m:
	if w == c {
		goto n
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch N - 6 {
	case 0:
		k = l2
		q = f
		r = d
		goto c
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	if z&65280 != 0 {
		goto p
	}
q:
	j = c + 16
	m.StepsLeft = b - 1
	A = Fn702(m, j, 2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if A != 0 {
		k = j
		q = A
		r = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn677(m, 2, 26, j)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = j
	n = l3
f:
	if i != c+32 {
		v = l
		w = n
		goto k
	}
	D = i
	E = l
	F = n
	goto j
g:
	i = l1
	o = 0
	p = e
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
	goto i
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch S - 6 {
	case 0:
		s = l3
		t = g
		u = d
		goto d
	case 1:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	T = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	if B&65280 != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	C = Fn702(m, c, 3)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if C != 0 {
		s = c
		t = C
		u = 0
		goto d
	}
	m.StepsLeft = b - 1
	Fn677(m, 3, 26, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = k
	n = c
	goto f
o:
	k = l2
	q = 0
	r = f
	goto c
p:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
	goto q
d:
	m.StepsLeft = b - 1
	Fn1647(m, l0, p, o, r, q, u, t, 0, 1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = k
	n = s
	goto f
r:
	s = l3
	t = 0
	u = g
	goto d
s:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	goto t
l:
	m.StepsLeft = b - 1
	Fn4647(m, v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4647(m, w)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1658(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, t, N, e, O, P, u, v, Q, f, w, g, R, S, x int32
	var y, T, h, z, i, U, V, A, B, W, j, X, k, Y, Z, C int32
	var D, aa, l, ab, ac, ad, E, F, ae, G, H, I, J, af, ag, K int32
	var ah, ai, aj, L, n, o, p, q, r, s, ak int32
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(d-5) <= 4294967291 {
		goto f
	}
	e = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O == 6 {
		goto g
	}
	u = 1
	m.StepsLeft = a - 1
	v = Fn689(m, e, u)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if v == 0 {
		n = e
		o = u
		goto b
	}
	f = v
h:
	w = 34
	if d == 1 {
		goto i
	}
	g = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if R == 6 {
		goto j
	}
	x = 2
	m.StepsLeft = a - 1
	y = Fn689(m, g, x)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if y == 0 {
		n = g
		o = x
		goto b
	}
	h = y
k:
	z = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if 3 <= uint32(d) {
		goto l
	}
	if z == 1 {
		E = w
		F = c
		goto e
	}
m:
	m.StepsLeft = a - 1
	Fn679(m, 2, 8470330, 0)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn672(m, p, r, 0, s, q)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	t = 1
	m.StepsLeft = a - 1
	Fn671(m, t, 4)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		p = t
		q = c
		r = c
		s = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	p = 9
	q = n
	r = o
	s = 4
	goto c
g:
	P = *(*int32)(unsafe.Add(b, uint32(e)))
	f = P
	goto h
i:
	G = w
	H = c
	I = 44
n:
	m.StepsLeft = a - 1
	J = Fn3102(m, H, 4)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if J != -500 {
		goto o
	}
p:
	m.StepsLeft = a
	return
j:
	S = *(*int32)(unsafe.Add(b, uint32(g)))
	h = S
	goto k
e:
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	G = E
	H = F
	I = ae
	goto n
q:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	E = ad
	F = l
	goto e
d:
	if z != 1 {
		goto m
	}
	if X == 1 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn679(m, 3, 8470330, 0)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a
	return
l:
	i = l0 + 80
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if U == 6 {
		goto r
	}
	A = 3
	m.StepsLeft = a - 1
	B = Fn689(m, i, A)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if B == 0 {
		n = i
		o = A
		goto b
	}
	j = B
s:
	X = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if d != 4 {
		l = c
		goto d
	}
	k = l0 + 96
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if Y == 6 {
		goto t
	}
	C = 4
	m.StepsLeft = a - 1
	D = Fn689(m, k, C)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if D != 0 {
		l = D
		goto d
	}
	p = 9
	q = k
	r = C
	s = 4
	goto c
r:
	V = *(*int32)(unsafe.Add(b, uint32(i)))
	j = V
	goto s
t:
	Z = *(*int32)(unsafe.Add(b, uint32(k)))
	l = Z
	goto d
o:
	ag = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	K = Fn3106(m, 0, base.I32_extend8_s(I), base.I32_extend8_s(G), J, ag, f+16)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if K == 0 {
		goto u
	}
	L = K
v:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = L
	goto p
u:
	m.StepsLeft = a - 1
	ai = Fn3107(m)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	L = ai
	goto v
}
func Fn1827(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, L, e, v, w, N, k, x, O, l, P, y, z, Q, R, n int32
	var o, p, q, S, T, A, U, V, W, X, Y, r, Z, aa, B, d int32
	var s, C, i, ab, ac, ad, D, g, E, F, ae, af, ag, ah, ai, aj int32
	var ak, al, am, f, an, t, ao, ap, aq, G, ar, c, as, at, h, H int32
	var u, au, I, av, J, K int32
	j = 0
	L = m.G0
	e = L - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v-3) <= 4294967293 {
		goto h
	}
	k = l0 + 48
	x = 9
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O != 7 {
		goto i
	}
	if v == 1 {
		goto c
	}
	l = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto j
	}
	z = 2
	m.StepsLeft = b - 1
	Q = Fn696(m, l, e+12, z)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto k
	}
	n = l
	o = z
	p = x
	q = 0
d:
	m.StepsLeft = b - 1
	Fn672(m, p, o, 0, q, n)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	m.StepsLeft = b - 1
	X = Fn4508(m, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+16))
	B = 0
	d = aa
	s = Z
	C = B
	i = B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if ab&4 != 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = ad
	g = ac
	E = i
	F = d + 24
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ae != 0 {
		goto o
	}
p:
	d = F
	s = s - 1
	C = g
	i = E
	goto l
f:
	if uint32(A) < 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8630430, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
k:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = T
	goto f
h:
	w = 1
	m.StepsLeft = b - 1
	Fn671(m, w, 2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		n = j
		o = j
		p = w
		q = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
i:
	n = k
	o = 1
	p = x
	q = 6
	goto d
j:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	A = y
	goto f
m:
	D = i
	g = C
	E = i + 1
	F = d + 16
	goto n
o:
	if g == 0 {
		goto q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ai == 1 {
		goto r
	}
	m.StepsLeft = b - 1
	al = Fn4729(m, g, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = al
s:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	t = Fn4537(m, an, f, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ap&64 != 0 {
		c = t
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	G = aq - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		c = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = t
b:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if as == 0 {
		goto g
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(at != 10)|base.B2i32(H != 1) == 0 {
		goto t
	}
	J = H
	K = h
u:
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
g:
	goto p
q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ag = Fn4550(m, af, D, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = ag
	goto b
r:
	m.StepsLeft = b - 1
	aj = Fn4730(m, g)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = aj
	goto s
t:
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if I&65280 == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	J = av
	K = u
	goto u
}
func Fn1878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, z, b, A, B, C, d, h, j, o, D, E, F, p, g, q int32
	var r, G, H, s, t, I, J, K, L, N, O, P, Q, u, v, w int32
	var R, k, x, S, i, T, l, y, U, n, V, e int32
	var W int64
	_ = L
	f = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A == f {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = C
	h = f
	j = B
	o = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if j == 0 {
		e = f
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if D&4 != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = F
	g = E
	q = h
	r = d + 24
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G == 0 {
		goto b
	}
	if g == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if H&64 != 0 {
		goto i
	}
	s = 262
j:
	t = s
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	m.StepsLeft = c - 1
	L = Fn3203(m, l1, l2)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if O == 0 {
		goto l
	}
	m.StepsLeft = c - 1
	P = Fn1876(m, b+32)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == l5 {
		goto b
	}
	if l4 != 0 {
		goto m
	}
n:
	l = 1
	if l3 == 0 {
		e = l
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = y
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = U
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	if y&65280 == 0 {
		e = l
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
	e = l
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return e
f:
	p = h
	g = o
	q = h + 1
	r = d + 16
	goto g
b:
	d = r
	h = q
	j = j - 1
	o = g
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	t = 4
	goto k
i:
	s = 6
	goto j
c:
	m.StepsLeft = c
	return 0
l:
	e = -1
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u&65280 == 0 {
		goto o
	}
	if u&255 == 10 {
		goto p
	}
	k = b
q:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
	i = k
d:
	W = *(*int64)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l4))) = W
	goto n
o:
	i = b
	goto d
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = v + 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if R == 0 {
		i = w
		goto d
	}
	k = w
	goto q
}
func Fn2016(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, d, p, q, r, s, t, u, e, v, w, x int32
	var y, z, A, f, B, C, D, E, F, G, g, H, I, J, K, L int32
	var N, h, O, P, Q, R, S, T, i, U, V, W, X, Y, Z, j int32
	var aa, ab, ac, ad, ae int32
	_, _, _, _, _, _, _ = s, y, E, K, R, X, ad
	k = m.G0
	c = k - 16
	m.G0 = c
	m.StepsLeft = b - 1
	l = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if l0&1 != 0 {
		goto c
	}
d:
	if l0&2 != 0 {
		goto e
	}
f:
	if l0&4 != 0 {
		goto g
	}
h:
	if l0&8 != 0 {
		goto i
	}
j:
	if l0&16 != 0 {
		goto k
	}
l:
	if l0&32 != 0 {
		goto m
	}
n:
	if l0&64 != 0 {
		goto o
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	d = Fn270(m, o, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	s = Fn4551(m, r, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	u = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	e = Fn270(m, u, 2)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn4551(m, x, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
g:
	A = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	f = Fn270(m, A, 3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	E = Fn4551(m, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto h
i:
	G = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	g = Fn270(m, G, 4)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	K = Fn4551(m, J, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
k:
	N = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	h = Fn270(m, N, 5)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	R = Fn4551(m, Q, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
m:
	T = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	i = Fn270(m, T, 6)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	X = Fn4551(m, W, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto n
o:
	Z = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	j = Fn270(m, Z, 7)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ad = Fn4551(m, ac, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var T, C, c, U, V, d, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, r int64
	var s, t, u, v, w, x, y, i, D, j, E, k, F, z, G, g int64
	var H, I, J, K, L, h, N, aR, aS, am, aT, aU, O, P, e, an int64
	var ao, ap, aq, ar, as, at, f, au, av, aw, ax, ay, az, aA int64
	var Q, A, aB, aC, aD, aE, aV, l, aF, R, n, aG, B, o, S, p int32
	var aH, q int32
	T = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	C = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	c = T + C
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	if uint64(c) < uint64(T) {
		V = U + 1
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = V
		d = V
	} else {
		d = U
	}
	Q = l0 + 88
	if 111 < uint64(C) {
		A = 240
	} else {
		A = 112
	}
	aB = base.I32_wrap_i64(C)
	aC = A - aB
	if aC != 0 {
		base.MemoryCopy(m, Q+aB, int32(9393280), aC)
	} else {
	}
	aD = Q + A
	W = 37
	X = 65280
	Y = 21
	Z = 16711680
	aa = 5
	ab = 4278190080
	ac = 11
	ad = 1095216660480
	ae = 27
	af = 280375465082880
	ag = 43
	ah = 71776119061217280
	*(*int64)(unsafe.Add(a, uint32(aD+8))) = int64(uint64(c)>>53)&255 | (int64(uint64(c)>>(uint(W)%64))&X | (int64(uint64(c)>>(uint(Y)%64))&Z | (int64(uint64(c)>>(uint(aa)%64))&ab | (c<<(uint(ac)%64)&ad | (c<<(uint(ae)%64)&af | (c<<(uint(ag)%64)&ah | c<<59))))))
	ai = d << 3
	aj = 56
	*(*int64)(unsafe.Add(a, uint32(aD))) = int64(uint64(d)>>(uint(W)%64))&X | (int64(uint64(d)>>(uint(Y)%64))&Z | (int64(uint64(d)>>(uint(aa)%64))&ab | (d<<(uint(ac)%64)&ad | (d<<(uint(ae)%64)&af | (d<<(uint(ag)%64)&ah | (ai|int64(uint64(c)>>61))<<(uint(aj)%64)))))) | int64(uint64(ai)>>(uint(aj)%64))
	aE = A + 16
	aV = m.G0
	l = aV - 640
	m.G0 = l
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	al = ak + base.I64_extend_i32_u(aE)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = al
	if uint64(al) < uint64(ak) {
		aI = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aI + 1
	} else {
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	aF = Q
	r = aJ
	s = aK
	t = aL
	u = aM
	v = aN
	w = aO
	x = aP
	y = aQ
	R = int32(uint32(aE) >> 3)
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if R != 0 {
			n = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				aG = aF + n
				if n == 128 {
					break
				}
				e = *(*int64)(unsafe.Add(a, uint32(aG)))
				an = 56
				ao = 65280
				ap = 40
				aq = 16711680
				ar = 24
				as = 4278190080
				at = 8
				*(*int64)(unsafe.Add(a, uint32(n+l))) = e<<(uint(an)%64) | e&ao<<(uint(ap)%64) | (e&aq<<(uint(ar)%64) | e&as<<(uint(at)%64)) | (int64(uint64(e)>>(uint(at)%64))&as | int64(uint64(e)>>(uint(ar)%64))&aq | (int64(uint64(e)>>(uint(ap)%64))&ao | int64(uint64(e)>>(uint(an)%64))))
				n = n + 8
				continue
				break
			}
			B = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if B == 512 {
					break
				}
				p = B + l
				aT = *(*int64)(unsafe.Add(a, uint32(p)))
				aU = *(*int64)(unsafe.Add(a, uint32(p+72)))
				O = *(*int64)(unsafe.Add(a, uint32(p+112)))
				aH = 8
				P = *(*int64)(unsafe.Add(a, uint32(p+aH)))
				*(*int64)(unsafe.Add(a, uint32(p+128))) = aT + (aU + (base.I64_rotl(O, int64(45)) ^ base.I64_rotl(O, int64(3)) ^ int64(uint64(O)>>6))) + (base.I64_rotl(P, int64(63)) ^ base.I64_rotl(P, int64(56)) ^ int64(uint64(P)>>7))
				B = B + aH
				continue
				break
			}
			S = 0
			D = w
			E = x
			F = s
			G = t
			H = u
			J = r
			L = v
			N = y
			o = S
			i = D
			j = E
			k = F
			z = G
			g = H
			I = J
			K = L
			h = N
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if o != 640 {
					aR = *(*int64)(unsafe.Add(a, uint32(o+l)))
					aS = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
					am = aR + (aS + ((k^z)&g ^ k + I + (base.I64_rotl(g, int64(50)) ^ base.I64_rotl(g, int64(46)) ^ base.I64_rotl(g, int64(23)))))
					S = o + 8
					D = j
					E = h
					F = z
					G = g
					H = am + K
					J = k
					L = i
					N = base.I64_rotl(h, int64(36)) ^ base.I64_rotl(h, int64(30)) ^ base.I64_rotl(h, int64(25)) + (i&j ^ h&(i^j)) + am
					o = S
					i = D
					j = E
					k = F
					z = G
					g = H
					I = J
					K = L
					h = N
					continue
				}
				break
				break
			}
			aF = aG
			r = r + I
			s = k + s
			t = z + t
			u = u + g
			v = v + K
			w = i + w
			x = j + x
			y = y + h
			R = R - 16
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = l + 640
	q = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if q != 64 {
			f = *(*int64)(unsafe.Add(a, uint32(l0+q)))
			au = 56
			av = 65280
			aw = 40
			ax = 16711680
			ay = 24
			az = 4278190080
			aA = 8
			*(*int64)(unsafe.Add(a, uint32(l1+q))) = f<<(uint(au)%64) | f&av<<(uint(aw)%64) | (f&ax<<(uint(ay)%64) | f&az<<(uint(aA)%64)) | (int64(uint64(f)>>(uint(aA)%64))&az | int64(uint64(f)>>(uint(ay)%64))&ax | (int64(uint64(f)>>(uint(aw)%64))&av | int64(uint64(f)>>(uint(au)%64))))
			q = q + 8
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return l1
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, h, f, o, j, p, k, d, q, r, s, t, u, v, w int32
	var x, l, y, z, A, B, C, D, E, F, G, g, H, I, J, n int32
	var K, i int32
	var L int64
	e = m.G0
	c = e + -64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	f = Fn4978(m, l2&-8+24)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	j = f + 16
	if l2 != 0 {
		goto e
	}
f:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+j))) = uint8(p)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = k | 128
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(r)
	L = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = L
	s = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	u = Fn3207(m, t, d, e+-16, 1, e+-32)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	l = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4647(m, e+-32)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if u == -1 {
		goto g
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = E&-129 | k&128
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	switch F {
	case 0, 2:
		i = -1
		goto d
	default:
	}
	m.StepsLeft = b - 1
	Fn4659(m, e+-16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if base.B2i32(g <= 0)|base.B2i32(uint32(g) <= uint32(l2)) != 0 {
		i = g
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g - l2
	n = 0
	m.StepsLeft = b - 1
	Fn3058(m, l0, n, 2, n, 77, 8687812, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = l2
d:
	m.G0 = c - -64
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
e:
	base.MemoryCopy(m, j, l1, l2)
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C + 16
	m.StepsLeft = b - 1
	Fn3058(m, l0, 0, 2, 1, 39, 8719028, e+-48)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, g, j, k, l, d, r, s, t, u, v, w, x, y, n int32
	var z, e, A, B, C, D, o, E, F, G, H, h, I, J, K, L int32
	var p, N, O, P, Q, R, S, T, f, U, i, V int32
	var W int64
	q = m.G0
	c = q - 80
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = j | 128
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	k = 3
	if (l1-k)&-3 != 0 {
		goto e
	}
	l = k
f:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(s)
	W = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = W
	t = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = t
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	v = Fn3207(m, u, d, c - -64, 1, c+48)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	n = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	e = -1
	if v == e {
		goto g
	}
	o = c - -64
	m.StepsLeft = b - 1
	E = Fn4685(m, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		f = e
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[28]))
	H = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	h = Fn86(m, o, 8508221, G, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	if l0 == h {
		goto i
	}
	m.StepsLeft = b - 1
	S = Fn903(m, h, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
b:
	m.StepsLeft = b - 1
	Fn4647(m, c - -64)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = f
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = V&-129 | j&128
	m.G0 = c + 80
	m.StepsLeft = b
	return i
e:
	l = 0
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	if l2 == 0 {
		i = e
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 16
	m.StepsLeft = b - 1
	Fn3058(m, l0, 0, 2, 1, 39, 8718682, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = e
	goto d
h:
	if l2 == 0 {
		f = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	p = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L + p
	m.StepsLeft = b - 1
	Fn3058(m, l0, 0, 2, 1, 77, 8565676, c+p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = e
	goto b
i:
	if l2 == 0 {
		f = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q + 16
	m.StepsLeft = b - 1
	Fn3058(m, l0, 0, 2, 1, 77, 8531347, c+32)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = e
	goto b
}
func Fn2250(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, p, q, r, s, d, t, e, u, v, w, f, x, y, z int32
	var g, A, B, C, h, D, E, F, l, G, H, n, I, J, K, i int32
	var L, N, O, P, Q, R, j, S, T, U, k, V, W, X int32
	_ = P
	if l0 == 0 {
		goto g
	}
	c = 0
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	if o == c {
		d = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[31]))
	if p == 0 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[32]))
	if q == 0 {
		d = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[33]))
	if r == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[34]))
	d = base.B2i32(s != 0)
b:
	if d != 1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 0 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g != 0 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D != h {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l != 0 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto r
	}
s:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if K == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if L != i {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
e:
	m.StepsLeft = b - 1
	P = Fn2201(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if R == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j != 0 {
		goto v
	}
w:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if k == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if V != k {
		goto x
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
c:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b
	return
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u != e {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
y:
	v = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32))(m, 9406752, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto z
	}
a:
	m.StepsLeft = b
	return
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != f {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto k
A:
	y = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32, int32))(m, 9406752, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto B
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A != g {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto m
C:
	B = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, 9406752, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto D
n:
	E = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32, int32))(m, 9406752, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto o
p:
	G = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, 9406752, l)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto q
r:
	I = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32))(m, 9406752, n)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto s
t:
	N = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32, int32))(m, 9406752, i)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto u
v:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if S != j {
		goto E
	}
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto w
E:
	T = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32, int32))(m, 9406752, j)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto F
x:
	W = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32, int32))(m, 9406752, k)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn2375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var A, e, b, f, B, C, p, D, g, q, E, F, G, h, H, I int32
	var J, i, j, K, d, k, r, L, l, s, N, O, P, Q, n, t int32
	var R, u, v, w, S, x, T, y, o, U, V, W, z int32
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = A
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l2) <= uint32(e) {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(b) <= 127 {
		goto h
	}
	if b != 8364 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == H {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 128
	*(*uint8)(unsafe.Add(a, uint32(I+h))) = uint8(J)
b:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = W + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	e = z
	goto f
a:
	m.StepsLeft = c
	return 15
j:
	m.StepsLeft = c
	return 1
g:
	m.StepsLeft = c
	return 0
d:
	goto j
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == B {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(C+f))) = uint8(b)
	goto b
k:
	if 65510 < uint32(b) {
		d = 65535
		goto c
	}
	if uint32(b) <= 40891 {
		goto l
	}
	if uint32(b) < 57344 {
		d = 65535
		goto c
	}
	if b == 65510 {
		d = 65535
		goto c
	}
	i = 12411008
	j = -114688
e:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(j+(i+b<<1)))))
	d = K
c:
	k = d & 65535
	if k == 65535 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(Q) < uint32(n+2) {
		goto a
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + t
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = 65535
	v = 190
	w = base.I32_div_u_s(k&u, v)
	S = w - 127
	*(*uint8)(unsafe.Add(a, uint32(R+n))) = uint8(S)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + t
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = x + T
	o = k - w*v
	if uint32(o&u) <= 62 {
		goto n
	}
	V = o + 65
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(V)
	goto b
i:
	if b != 58853 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(D) < uint32(g+q) {
		goto a
	}
	if g != 0 {
		goto o
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + G
	goto b
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, E+q, p, g)
	goto p
l:
	if uint32(b-164) < 942 {
		goto q
	}
	if uint32(b) <= 7742 {
		d = 65535
		goto c
	}
	i = 12344704
	j = -15486
	goto e
q:
	i = 12342816
	j = -328
	goto e
m:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(L) < uint32(l+s) {
		goto a
	}
	if l != 0 {
		goto r
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + P
	goto b
r:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, N+s, r, l)
	goto s
n:
	U = o | 64
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(U)
	goto b
}
func Fn2503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, f, n, b, y, z, A, B, h, c, o, p, q, i, C, r int32
	var D, j, d, k, s, t, u, v, w, l, x, E, e int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = f + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	b = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if g != 0 {
		goto c
	}
	if 0 <= b {
		e = b
		goto a
	}
	if uint32((b+1)&255) <= 161 {
		goto d
	}
e:
	if uint32(l2) <= uint32(n) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	h = b
	c = B
g:
	o = 255
	p = h & o
	q = c + 95
	if base.B2i32(p != 142)|base.B2i32(62 < uint32(q&o)) == 0 {
		goto h
	}
	if base.B2i32(p != 143)|base.B2i32(93 < uint32(q&255)) == 0 {
		goto i
	}
	j = h
	d = c
	k = 0
b:
	s = 255
	t = j&s - 161
	if base.B2i32(uint32((d+1)&s) < 162)|base.B2i32(93 < uint32(t)) == 0 {
		goto j
	}
	x = 2097151
	if base.I32_extend8_s(d) < 0 {
		e = x
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E - 1
	e = x
a:
	return e
c:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if z != 1 {
		h = g
		c = b
		goto g
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(A)
	j = g
	d = b
	k = 1
	goto b
d:
	if uint32((b+112)&255) < 254 {
		e = 2097151
		goto a
	}
	goto e
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	return 3145727
h:
	return c&255 + 65216
i:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(uint32(l2) <= uint32(i)) {
		r = 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = i + r
		D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		j = c
		d = D
		k = r
		goto b
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(c)
	return 3145727
j:
	u = t*94 + d&255
	v = u - 161
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	if k != 0 {
		goto k
	}
	w = 12059712
l:
	l = *(*int32)(unsafe.Add(a, uint32(w+v<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if l != 2097151 {
		e = l
		goto a
	}
m:
	return 2097151
k:
	if 7371 < uint32(u) {
		goto m
	}
	w = 12030864
	goto l
}
func Fn2761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, d, W, X, Y, k, Z, l, aa, ab, h, x, y, g, z, ac int32
	var ad, c, i, e, ae, af, ag, ah, ai, aj, ak, al, f, A, am, n int32
	var B, an, C, o, ao, p, D, ap, E, q, aq, r, F, ar, G, H int32
	var as, I, J, K, at, j, s, au, av, t, u, L, N, O, v, P int32
	var Q, R, S, T, aw, ax, ay, U, az, aA, aB, w, aC int32
	var aD, aE int64
	_ = aA
	V = m.G0
	d = V - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b - 1
	W = Fn2762(m, l0, l1, l2, l3, l5, 20, 1, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, 12711616)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[35])) = k
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, _consts[36])) = Z
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[37])) = l
	if k&65280 != 0 {
		goto k
	}
l:
	if k&255 == 0 {
		goto b
	}
	ab = m.G0
	h = ab - 16
	m.G0 = h
	x = 12716208
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = -1
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	if g == 0 {
		w = y
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z != 0 {
		goto n
	}
o:
	x = g + 32
	goto m
a:
	m.StepsLeft = b
	return 0
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
	goto l
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return W
c:
	m.G0 = h + 16
	if w != -1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	if ad&16 == 0 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+36))
	m.StepsLeft = b - 1
	aA = Fn4545(m, az, 8473964, 20, d)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
r:
	w = 0
	goto c
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ac != 1 {
		goto p
	}
	goto o
q:
	c = 8473964
	i = 20
	e = 5381
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 8 <= uint32(i) {
		goto t
	}
	switch i - 1 {
	case 0:
		goto u
	case 1:
		r = c
		F = e
		goto e
	case 2:
		goto v
	case 3:
		p = c
		D = e
		goto f
	case 4:
		goto w
	case 5:
		n = c
		B = e
		goto g
	case 6:
		goto x
	default:
		I = e
	}
y:
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+60))
	if K != 0 {
		goto z
	}
A:
	w = y
	goto c
t:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c+7))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = 33
	A = 8
	c = c + A
	i = i - A
	e = ae + (af+(ag+(ah+(ai+(aj+(ak+(al+e*f)*f)*f)*f)*f)*f)*f)*f
	goto s
h:
	as = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	I = as + G*33
	goto y
e:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	G = ar + F*33
	H = r + 1
	goto h
i:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	r = q + 1
	F = aq + E*33
	goto e
f:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	E = ap + D*33
	q = p + 1
	goto i
j:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	D = ao + C*33
	goto f
g:
	an = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	C = an + B*33
	o = n + 1
	goto j
x:
	am = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	n = c + 1
	B = am + e*33
	goto g
u:
	G = e
	H = c
	goto h
v:
	E = e
	q = c
	goto i
w:
	C = e
	o = c
	goto j
z:
	at = *(*int32)(unsafe.Add(a, uint32(J)+80))
	j = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+at)))
	au = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if au != I|-2147483648 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if av != 20 {
		goto d
	}
	t = s + 16
	u = 8473964
	L = 20
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if N == O {
		goto D
	}
	Q = N - O
E:
	if Q != 0 {
		goto d
	}
	R = g + j<<2
	S = R + 48
	aD = *(*int64)(unsafe.Add(a, uint32(S)))
	T = R + 56
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(h))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(d)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = ax
	*(*int64)(unsafe.Add(a, uint32(S))) = aE
	m.StepsLeft = b - 1
	Fn4647(m, h)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto r
d:
	U = j + 4
	if K<<2 != U {
		j = U
		goto B
	}
	goto A
D:
	v = 1
	P = L - v
	if P != 0 {
		t = t + v
		u = u + v
		L = P
		goto C
	}
	Q = 0
	goto E
}
func Fn2889(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, u, f, v, g, h, w, x, d, y, z, A, B, i, j, k int32
	var l, n, o, p, C, c, D, E, F, G, H, I, J, K, L, N int32
	var O, q, P, Q, r, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, s, ae, t, af, ag int32
	e = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != e {
		goto d
	}
	h = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 9 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	if i != 0 {
		goto g
	}
	j = 9
h:
	if i != 0 {
		goto i
	}
	k = 14
j:
	l = k
	n = j
	o = h
	p = 1
k:
	m.StepsLeft = b - 1
	Fn672(m, n, p, 0, l, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	D = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn3129(m, c, 11, 0, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto l
	}
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if O != 0 {
		goto n
	}
o:
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r != 0 {
		goto p
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	m.StepsLeft = b - 1
	Fn726(m, l1, 8545112, 11, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn726(m, l1, 8563585, 4, c+66)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+116))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8447235, 12, Y-Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if ac != 0 {
		goto r
	}
	s = 1
s:
	m.StepsLeft = b - 1
	Fn723(m, l1, 8558200, 8, base.B2i32(s == 0))
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if t != 0 {
		goto t
	}
c:
	m.StepsLeft = b - 1
	Fn3053(m, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	f = 1
	m.StepsLeft = b - 1
	Fn671(m, f, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		g = 0
		l = g
		n = e
		o = 0
		p = g
		goto k
	}
a:
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == y {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[29]))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == A {
		goto b
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
g:
	j = 1
	goto h
i:
	k = 0
	goto j
l:
	m.StepsLeft = b - 1
	Fn723(m, l1, 8404408, 9, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn723(m, l1, 8594304, 7, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn3128(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn723(m, l1, 8530665, 3, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto m
n:
	q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
	m.StepsLeft = b - 1
	Fn728(m, l1, 8609530, 12, c+48)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
p:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	m.StepsLeft = b - 1
	Fn726(m, l1, 8545058, 12, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto q
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	s = ad & 1
	goto s
t:
	m.StepsLeft = b - 1
	Fn726(m, l1, 8516021, 3, t)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2986(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Z, d, aa, z, ab, e, ac, A, B, ad, C, f, D, ae, af int32
	var c, g, ag, E, F, ah, G, h, H, ai, aj, q, r, I, ak, al int32
	var s, t, am, J, u, K, i, j, an, L, ao, ap, N, v, O, w int32
	var P, x, aq, ar, y, as, Q, R, S, T, U, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, V, aD, W, X, Y, k, l, n, o, aE int32
	_, _, _ = ak, az, aB
	p = 0
	Z = m.G0
	d = Z - 32
	m.G0 = d
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 2 {
		goto j
	}
	e = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac != 6 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C != 0 {
		f = C
		goto d
	}
	c = 0
l:
	g = l0 - -64
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ag != 6 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G != 0 {
		h = G
		goto e
	}
	q = 0
n:
	r = *(*int32)(unsafe.Add(a, _consts[38]))
	if r == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if I == 0 {
		goto p
	}
	s = I
q:
	t = *(*int32)(unsafe.Add(a, uint32(r)+16))
	am = *(*int32)(unsafe.Add(a, uint32(r)+12))
	J = *(*int32)(unsafe.Add(a, uint32(t+(am|s)<<2)))
	if J == -1 {
		goto f
	}
	u = J + t
	K = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if K == c {
		w = u
		goto g
	}
	i = u
	j = K
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(an != s) != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != ao {
		goto h
	}
	m.StepsLeft = b - 1
	ap = Fn10583(m, j+16, c+16, L)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		w = i
		goto g
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N == -1 {
		goto f
	}
	v = N + t
	O = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if O != c {
		i = v
		j = O
		goto r
	}
	w = v
g:
	P = w
s:
	if P == 0 {
		goto t
	}
	x = q + 16
	m.StepsLeft = b - 1
	aq = Fn1424(m, x)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto u
	}
	y = c + 16
	m.StepsLeft = b - 1
	as = Fn10455(m, y, x)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	ax = Fn3100(m, y, x, 1024, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	az = Fn10452(m, y)
	a = m.M
	b = m.StepsLeft
x:
	aA = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	aB = Fn4559(m, aA, c)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	W = 3
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn672(m, o, l, 0, n, k)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
j:
	z = 2
	m.StepsLeft = b - 1
	Fn671(m, z, z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab == 0 {
		k = p
		l = p
		n = p
		o = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
i:
	k = X
	l = Y
	n = 16
	o = 9
	goto c
d:
	D = 16
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	af = Fn10596(m, f+D)
	a = m.M
	b = m.StepsLeft
	if ae == af {
		c = f
		goto l
	}
	k = e
	l = 1
	n = D
	o = 9
	goto c
k:
	A = 1
	m.StepsLeft = b - 1
	B = Fn689(m, e, A)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if B != 0 {
		f = B
		goto d
	}
	X = e
	Y = A
	goto i
e:
	H = 16
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	aj = Fn10596(m, h+H)
	a = m.M
	b = m.StepsLeft
	if ai == aj {
		q = h
		goto n
	}
	k = g
	l = 2
	n = H
	o = 9
	goto c
m:
	E = 2
	m.StepsLeft = b - 1
	F = Fn689(m, g, E)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if F == 0 {
		X = g
		Y = E
		goto i
	}
	h = F
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
p:
	m.StepsLeft = b - 1
	ak = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = al
	goto q
f:
	P = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	V = 2
	m.StepsLeft = b - 1
	Fn10345(m, 0, V, 8715902, d+16)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	W = V
	goto y
v:
	*(*int32)(unsafe.Add(a, _consts[39])) = 52
	Q = *(*int32)(unsafe.Add(a, _consts[39]))
	R = *(*int32)(unsafe.Add(a, _consts[40]))
	if R == 0 {
		goto z
	}
	T = R
A:
	if uint32(Q) <= 76 {
		goto B
	}
	U = 0
C:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[41]))))
	au = *(*int32)(unsafe.Add(a, uint32(T)+20))
	m.StepsLeft = b - 1
	av = Fn10499(m, at+11740984, au)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8461360, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto x
z:
	S = 29503808
	*(*int32)(unsafe.Add(a, _consts[40])) = S
	T = S
	goto A
B:
	U = Q
	goto C
}
func Fn2987(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, F, c, h, t, G, f, H, u, v, I, w, g, x, J, K int32
	var d, y, L, z, A, B, N, i, j, O, P, C, Q, R, k, l int32
	var n, o, p, q, r, S, T, U, V, D, s, E, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af int32
	e = 0
	F = m.G0
	c = F - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-4) <= 4294967292 {
		goto k
	}
	f = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H != 6 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w != 0 {
		g = w
		goto c
	}
	d = 0
m:
	y = 1
	if h == y {
		goto n
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch L - 2 {
	case 0:
		goto o
	case 1:
		i = y
		goto d
	default:
	}
	z = 2
	A = l0 - -64
	m.StepsLeft = b - 1
	B = Fn693(m, A, z)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if B == 2 {
		goto p
	}
	i = base.B2i32(B != 0)
d:
	if h != 3 {
		goto b
	}
	j = l0 + 80
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if O == 4 {
		goto q
	}
	C = 3
	m.StepsLeft = b - 1
	Q = Fn696(m, j, c+44, C)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	k = 0
	l = j
	n = C
e:
	o = 9
	p = k
	q = l
	r = n
f:
	m.StepsLeft = b - 1
	Fn672(m, o, r, 0, p, q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return
h:
	s = c + 4
	E = 0
	base.MemoryFill(m, s, E, int32(40))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&64 == E {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = d
	m.StepsLeft = b - 1
	Y = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	aa = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	ab = Fn1436(m, s, 0, aa, D, l1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == -1 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn555(m, c+4)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto g
i:
	D = 1150
	goto h
v:
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	D = 1149
	goto h
j:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto g
b:
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if U != 0 {
		goto v
	}
	goto j
n:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if T == 0 {
		goto j
	}
	goto i
k:
	t = 1
	m.StepsLeft = b - 1
	Fn671(m, t, 3)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		o = t
		p = e
		q = e
		r = e
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	x = 16
	J = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	K = Fn10596(m, g+x)
	a = m.M
	b = m.StepsLeft
	if J == K {
		d = g
		goto m
	}
	k = x
	l = f
	n = 1
	goto e
l:
	u = 1
	m.StepsLeft = b - 1
	v = Fn689(m, f, u)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if v != 0 {
		g = v
		goto c
	}
	k = 16
	l = f
	n = u
	goto e
o:
	i = 0
	goto d
p:
	o = 9
	p = z
	q = A
	r = 2
	goto f
q:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	goto b
r:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	goto s
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4565(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto u
}
func Fn2990(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, F, c, k, t, G, l, H, I, u, v, J, n, w, d, K int32
	var x, y, z, L, e, o, N, O, A, P, Q, B, C, D, p, q int32
	var r, s, R, g, E, h, S, i, T, U, V, W, X, Y, Z, aa int32
	var j int64
	f = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-4) <= 4294967292 {
		goto f
	}
	l = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto g
	}
	u = 1
	m.StepsLeft = b - 1
	v = Fn689(m, l, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if v != 0 {
		n = v
		goto c
	}
	B = l
	C = u
	D = 4
h:
	p = 9
	q = D
	r = B
	s = C
d:
	m.StepsLeft = b - 1
	Fn672(m, p, s, 0, q, r)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	if d&-32 == 2147483616 {
		goto j
	}
k:
	if g != 0 {
		goto l
	}
	E = 1150
m:
	m.StepsLeft = b - 1
	h = Fn4978(m, d+32)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
o:
	i = h + d
	j = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(i))) = j
	m.StepsLeft = b - 1
	T = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	W = Fn1446(m, h, 0, V, E, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto i
f:
	t = 1
	m.StepsLeft = b - 1
	Fn671(m, t, 3)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		p = t
		q = f
		r = f
		s = f
		goto d
	}
a:
	m.StepsLeft = b
	return
c:
	w = 1
	d = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if k == w {
		goto r
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch K - 2 {
	case 0:
		goto s
	case 1:
		e = w
		goto e
	default:
	}
	x = 2
	y = l0 - -64
	m.StepsLeft = b - 1
	z = Fn693(m, y, x)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if z == 2 {
		goto t
	}
	e = base.B2i32(z != 0)
e:
	if k != 3 {
		g = e
		goto b
	}
	o = l0 + 80
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if N == 4 {
		goto u
	}
	A = 3
	m.StepsLeft = b - 1
	P = Fn696(m, o, c+12, A)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		g = e
		goto b
	}
	B = o
	C = A
	D = 0
	goto h
g:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	n = I
	goto c
r:
	g = 0
	goto b
s:
	e = 0
	goto e
t:
	p = 9
	q = x
	r = y
	s = 2
	goto d
u:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	g = e
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	E = 1149
	goto m
n:
	base.MemoryCopy(m, h, n+16, d)
	goto o
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4565(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto q
}
func Fn3052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, d, u, v, w, l, x, y, n, z, A, B, C, D, E int32
	var F, G, H, I, J, g, K, L, N, O, P, Q, o, p, R, S int32
	var q, T, U, V, h, W, e, X, Y, r, Z, aa, ab, s, ac, f int32
	var ad, ae, i, af, ag, j, ah, ai, k, aj, ak int32
	_ = A
	t = m.G0
	c = t - 80
	m.G0 = c
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	if l0 == 0 {
		goto d
	}
	o = 8508221
	p = 8471280
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	S = Fn10596(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	q = Fn4501(m, R, o, S)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	U = Fn10596(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	V = Fn4501(m, T, p, U)
	a = m.M
	b = m.StepsLeft
	h = V
i:
	if h == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3049(m, c+32, l1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	m.StepsLeft = b - 1
	X = Fn769(m, h, e, e, e, c+56, c+52)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if ac&4 == 0 {
		j = s
		goto e
	}
	m.StepsLeft = b - 1
	f = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+56))
	base.MemoryCopy(m, f, ae, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if af&64 != 0 {
		j = f
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
	j = f
e:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	k = 0
	m.StepsLeft = b - 1
	Fn3205(m, j, ah, ai, k, 1, c+32, k, k)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	m.G0 = c + 80
	m.StepsLeft = b
	return
g:
	if l3 == 0 {
		goto b
	}
	n = c + 56
	z = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = b - 1
	A = Fn718(m, n, z)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[43]))
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn790(m, C, D, 8561255, 7, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[43]))
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn789(m, G, H, 8564371, 4, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = c + 32
	m.StepsLeft = b - 1
	Fn3049(m, g, l1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[43]))
	N = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn785(m, L, N, 8438180, 6, g)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn529(m, n)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
f:
	d = l1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	l = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w + l
	m.StepsLeft = b - 1
	Fn10345(m, v, u, 8461360, c+l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(d)+24))
		d = y
		goto k
	}
a:
	m.StepsLeft = b
	return
h:
	h = 0
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if r == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn4472(m, 8460700, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn4930(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3082(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, G, c, q, H, r, I, J, h, K, L, N, O, s, t, u int32
	var v, i, w, P, Q, x, y, R, j, e, k, S, z, T, U, A int32
	var B, C, l, n, o, p, V, D, W, f, E, g, X, F, Y, Z int32
	d = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q&-2 != 2 {
		goto i
	}
	r = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 9 {
		goto j
	}
k:
	s = 1
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	if t != 0 {
		goto l
	}
	u = 9
m:
	if t != 0 {
		goto n
	}
	v = 14
o:
	l = u
	n = v
	o = r
	p = s
d:
	m.StepsLeft = b - 1
	Fn672(m, l, p, 0, n, o)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F = Fn3130(m, w, j+16, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3053(m, w)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if F < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
c:
	if g != 0 {
		goto p
	}
	goto e
f:
	if f <= 0 {
		goto e
	}
	if uint32(f) < uint32(e) {
		goto r
	}
	E = e
s:
	g = E
	goto c
t:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = W
	goto f
u:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	f = D
	goto f
i:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		l = 1
		n = d
		o = d
		p = d
		goto d
	}
a:
	m.StepsLeft = b
	return
g:
	i = l0 - -64
	w = *(*int32)(unsafe.Add(a, uint32(h)+16))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 6 {
		goto v
	}
	x = 2
	m.StepsLeft = b - 1
	y = Fn689(m, i, x)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if y != 0 {
		j = y
		goto h
	}
	A = i
	B = x
	C = 4
w:
	l = 9
	n = C
	o = A
	p = B
	goto d
j:
	J = *(*int32)(unsafe.Add(a, _consts[28]))
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if J == K {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[29]))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L == N {
		goto g
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto k
l:
	u = s
	goto m
n:
	v = 0
	goto o
h:
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if q == 2 {
		g = e
		goto c
	}
	k = l0 + 80
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch S - 1 {
	case 0:
		goto x
	default:
	case 3:
		goto u
	}
	z = 3
	m.StepsLeft = b - 1
	T = Fn696(m, k, c+12, z)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto t
	}
	A = k
	B = z
	C = 1
	goto w
v:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	j = Q
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	g = e
	goto c
r:
	E = f
	goto s
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3087(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, J, c, j, s, K, k, L, t, u, N, v, l, w, O, P int32
	var x, p, q, Q, R, y, S, T, U, z, A, B, V, h, C, D int32
	var E, F, d, e, f, g, W, X, Y, Z, i, G, H, aa, n, r int32
	var ab, ac, ad, ae, I, af int32
	o = 0
	J = m.G0
	c = J - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 511
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(j-5) <= 4294967291 {
		goto h
	}
	k = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if L != 6 {
		goto i
	}
	v = *(*int32)(unsafe.Add(b, uint32(k)))
	if v != 0 {
		l = v
		goto e
	}
	x = 0
j:
	p = 0
	if j == 1 {
		i = p
		goto c
	}
	q = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if Q == 4 {
		goto k
	}
	y = 2
	m.StepsLeft = a - 1
	S = Fn696(m, q, c+12, y)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto f
	}
	d = 9
	e = q
	f = p
	g = y
b:
	m.StepsLeft = a - 1
	Fn672(m, d, g, 0, f, e)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	ad = Fn3156(m, x+16, ac, r|8, n)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto m
	}
	I = 2
n:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = I
	m.StepsLeft = a - 1
	Fn3051(m, n)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto l
c:
	G = *(*int32)(unsafe.Add(b, _consts[44]))
	if G != 0 {
		n = G
		r = i
		goto d
	}
	m.StepsLeft = a - 1
	H = Fn3163(m)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[44])) = H
	n = H
	r = i
	goto d
o:
	X = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	Y = Fn85(m, D, 8403716, X)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = Y
	r = h
	goto d
h:
	s = 1
	m.StepsLeft = a - 1
	Fn671(m, s, 4)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		d = s
		e = o
		f = o
		g = o
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	w = 16
	O = *(*int32)(unsafe.Add(b, uint32(l)+12))
	m.StepsLeft = a - 1
	P = Fn10596(m, l+w)
	b = m.M
	a = m.StepsLeft
	if O == P {
		x = l
		goto j
	}
	d = 9
	e = k
	f = w
	g = 1
	goto b
i:
	t = 1
	m.StepsLeft = a - 1
	u = Fn689(m, k, t)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if u != 0 {
		l = u
		goto e
	}
	d = 9
	e = k
	f = 16
	g = t
	goto b
f:
	if uint32(j) < 3 {
		i = p
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch U - 2 {
	case 0:
		goto p
	case 1:
		h = 1
		goto g
	default:
	}
	z = 3
	A = l0 + 80
	m.StepsLeft = a - 1
	B = Fn693(m, A, z)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if B == 2 {
		goto q
	}
	h = base.B2i32(B != 0)
g:
	C = 4
	if j != C {
		i = h
		goto c
	}
	D = l0 + 96
	E = 9
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if F == E {
		goto o
	}
	if F == 1 {
		i = h
		goto c
	}
	d = E
	e = D
	f = 15
	g = C
	goto b
k:
	R = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = R
	goto f
p:
	h = 0
	goto g
q:
	d = 9
	e = A
	f = 2
	g = z
	goto b
m:
	I = 3
	goto n
}
func Fn3221(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, j, B, o, C, p, q, g, D, r, E, F, h, G, H int32
	var I, J, c, s, t, K, k, l, u, e, v, w, L, f, N, O int32
	var P, Q, R, S, T, x, U, y, V, W, X, Y, z, A, i int32
	n = 12716208
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto e
	}
f:
	n = d + 32
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o&1048576 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o | 1048576
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	if 12715920 < uint32(p) {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+60))
	m.StepsLeft = b - 1
	h = Fn4508(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = h
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+60))
	if I == 0 {
		i = h
		goto a
	}
	m.StepsLeft = b - 1
	Fn4516(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = h
j:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if t == 0 {
		i = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)+80))
	k = d + 48
	l = K
	u = t << 2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v + 1
	w = v * 24
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = w + L
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if N&64 != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O & -17
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if P&64 == 0 {
		goto m
	}
n:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if R == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(e)+12))
		m.StepsLeft = b - 1
		T = Fn4486(m, e+16, S)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	}
l:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = (x | U) << 2
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = *(*int32)(unsafe.Add(a, uint32(y+V)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(X+y))) = w
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y + 1
	z = 4
	A = u - z
	if A != 0 {
		k = k + 16
		l = l + z
		u = A
		goto k
	}
	i = c
a:
	m.StepsLeft = b
	return i
d:
	m.StepsLeft = b
	return 0
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if B != 1 {
		goto g
	}
	goto f
h:
	C = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b
	return C
i:
	q = p - 4
	*(*int32)(unsafe.Add(a, _consts[46])) = q
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(D)+60))
	if r == 0 {
		i = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn4524(m, g, r, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		c = g
		goto j
	}
b:
	m.StepsLeft = b
	return 0
m:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
	goto n
}
func Fn3269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, l, n, h, i, o, c, e, p, q, r, s, t, u, v, w int32
	var j, x, k, y, z, A, d, B, C, D, E, F, G, H, f, I int32
	var J, K int32
	var L, N int64
	_, _ = t, E
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l3 == 2 {
		goto d
	}
	if base.B2i32(l2 == 0)|base.B2i32(g == 10) != 0 {
		goto b
	}
	if g == 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	f = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 778
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = N
	m.StepsLeft = b - 1
	Fn3271(m, f+24, l2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	if 3 <= uint32(g) {
		goto g
	}
	h = 1
h:
	if base.B2i32(l2 == 0)|base.B2i32(h == 0) != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if base.B2i32(i&33554431 == 0)|i&128 != 0 {
		goto b
	}
	o = m.G0
	c = o - 32
	m.G0 = c
	L = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	m.StepsLeft = b - 1
	e = Fn4765(m, c+16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	t = Fn4767(m, s, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	m.StepsLeft = b - 1
	Fn4472(m, 8624676, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j&64 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	m.StepsLeft = b
	return
g:
	if g != 10 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	h = base.B2i32(uint32(n) < 3)
	goto h
a:
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
e:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if z&2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		goto f
	}
	A = m.G0
	d = A - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	E = Fn4767(m, D, d+12, d+8, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8566831, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.G0 = d + 16
	if l0 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	m.StepsLeft = b
	return
}
func Fn3450(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, e, r, s, B, C, g, D, j, E, F, c, t, G, H, k int32
	var I, J, K, L, N, u, O, l, P, d, Q, R, i, n, S, v int32
	var T, h, o, U, V, p, w, W, f, X, x, Y, Z, aa, ab, q int32
	var ac, y, ad, z, ae, af, ag int32
	A = m.G0
	e = A - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if B == 0 {
		goto f
	}
	g = s
g:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if E == 12 {
		goto h
	}
	c = j
i:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if G == t {
		d = c
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H == 10 {
		goto j
	}
	l = c
k:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	d = l
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q == 10 {
		goto l
	}
	i = g
m:
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if v&65280 == 0 {
		h = d
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	h = d
d:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + V
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if w&65280 != 0 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	x = X - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x == 0 {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
a:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ac == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ad - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn4646(m, ae)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
e:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	m.StepsLeft = b
	return ag + 28
f:
	m.StepsLeft = b - 1
	Fn3270(m, r, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		g = 12715888
		goto g
	}
b:
	m.StepsLeft = b
	return 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	c = F
	goto i
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if I != 0 {
		goto q
	}
	u = k + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if O == 0 {
		d = u
		goto c
	}
	l = u
	goto k
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	L = Fn3273(m, c, g, 8, int32(uint32(K)>>31), e+12)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	h = L
	goto d
l:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	i = R + 8
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
	goto o
p:
	m.StepsLeft = b - 1
	Fn4646(m, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3502(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, n, C, f, D, E, g, F, G, h, H, o, I, p, J, K int32
	var L, N, q, c, O, P, d, Q, R, S, r, T, U, i, s, t int32
	var u, V, j, v, W, e, X, w, Y, Z, k, aa, x, ab, y, ac int32
	var ad, ae, l, af, z, ag, A, ah, ai, aj int32
	var ak int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if D == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn4668(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g != 0 {
		q = g
		c = g
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if H == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	p = I - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4646(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L&6 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 0
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if af == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ag - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aj + 56
d:
	O = *(*int32)(unsafe.Add(a, uint32(n)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	m.StepsLeft = b - 1
	d = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, q, l0+B, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	r = S - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	i = 0
	if base.B2i32(U == i)|base.B2i32(d == i) == i {
		goto i
	}
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if aa == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	q = E
	c = 0
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s&65280 == 0 {
		e = d
		goto g
	}
	if s&255 == 10 {
		goto k
	}
	j = d
l:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
	e = j
g:
	ak = *(*int64)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(w))) = ak
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = t + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if V == 0 {
		e = u
		goto g
	}
	j = u
	goto l
}
func Fn3513(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, e, H, j, I, k, l, n, o, p, J, K, g, q, L int32
	var r, s, N, O, t, P, Q, h, R, S, T, c, u, U, V, v int32
	var W, X, Y, w, Z, aa, x, d, y, z, A, ab, i, B, ac, f int32
	var ad, C, D, E, ae int32
	var af int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch H - 8 {
	case 0:
		k = e
		goto d
	default:
	case 2:
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if N != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3270(m, r, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 12715888
j:
	m.StepsLeft = b - 1
	Fn3488(m, e, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	d = 12715888
k:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if y&65280 == 0 {
		f = d
		goto e
	}
	if y&255 == 10 {
		goto l
	}
	i = d
m:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
	f = i
e:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+C))) = af
	D = C
	E = ad
n:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = E
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ae + 56
f:
	U = *(*int32)(unsafe.Add(a, uint32(l)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	m.StepsLeft = b - 1
	v = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, u, F, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	x = 0
	if base.B2i32(aa == x)|base.B2i32(v == x) != 0 {
		goto b
	}
	d = v
	goto k
o:
	m.StepsLeft = b - 1
	h = Fn4668(m, g)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if h != 0 {
		c = h
		u = h
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = T
	E = 0
	goto n
d:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if p != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3270(m, n, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	g = 12715888
	q = K
q:
	if q&255 != 6 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	u = L
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if I != 8 {
		goto h
	}
	k = j + 8
	goto d
p:
	g = o
	q = p
	goto q
a:
	m.StepsLeft = b
	return 0
i:
	t = s
	goto j
l:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if ab == 0 {
		f = A
		goto e
	}
	i = A
	goto m
}
func Fn3543(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, x, h, q, y, z, c, i, r, A, B, j, C, D, g, E int32
	var s, k, t, F, G, H, I, d, l, J, K, L, N, O, P, e int32
	var Q, n, R, S, o, u, T, U, V, W, p, X, v, Y, w, Z int32
	var aa, ab int32
	_ = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if h&6 != 0 {
		goto h
	}
	if h != 8 {
		goto i
	}
	q = l0 + f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if y != 0 {
		c = q
		goto c
	}
	m.StepsLeft = b - 1
	Fn3270(m, f, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 12715888
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(x)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	j = A + B
	C = *(*int32)(unsafe.Add(a, uint32(i)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+36))
	m.StepsLeft = b - 1
	g = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, r, 2, j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3540(m, i, r, j, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if V&6 == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if X == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Y - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ab + 56
h:
	c = l0 + f
	goto c
i:
	if h != 1 {
		c = 0
		goto c
	}
	c = f
	goto c
a:
	m.StepsLeft = b
	return 0
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if s != 15 {
		goto k
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if H == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 1
	goto b
e:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + S
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if u&65280 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = T + 1
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if l == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if J&33554431 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3539(m, l, d, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = d
	goto e
k:
	if s != 10 {
		d = g
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	t = k + 8
	F = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if F == 0 {
		d = t
		goto f
	}
	m.StepsLeft = b - 1
	Fn3520(m, k, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = t
	goto e
g:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[48])))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, d, d, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = d
	goto e
}
func Fn3550(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, g, B, C, f, D, n, E, o, F, h, G, H, I int32
	var J, K, e, L, i, N, O, j, p, P, c, Q, q, R, r, S int32
	var s, T, t, u, U, V, k, W, v, X, w, Y, Z, aa, l, ab int32
	var x, ac, y, ad, ae, af int32
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if B == 12 {
		goto h
	}
	f = g
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if E != 12 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if G != 1 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if H == 10 {
		goto c
	}
	m.StepsLeft = b - 1
	I = Fn3551(m, h, f, d+12, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = I
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + O
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if p&65280 == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
e:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == 26 {
		goto l
	}
	t = c
	u = r
m:
	if u&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if W == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	w = X - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ab == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ac - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return af + 28
h:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	f = C
	goto i
j:
	o = 0
	m.StepsLeft = b - 1
	Fn4470(m, o, 8425386, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		e = 12715888
		goto d
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn3552(m, h, f, d+12)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = h
	goto d
k:
	m.StepsLeft = b - 1
	Fn4646(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
l:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if S&2 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = s
	u = T
	goto m
}
func Fn3613(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, j, k, v, w, l, x, c, y, z, A, n, o, e, B, C int32
	var D, E, F, G, H, I, J, K, L, d, N, f, O, p, P, q int32
	var Q, R, S, r, T, g, U, V, W, s, X, Y, h int32
	var i, Z, t float64
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + u
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == 3 {
		goto f
	}
	if uint32(k) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 3 {
	case 0:
		goto b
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
p:
	d = 0
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if O == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	q = P - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4646(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + S
	if d != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = T
r:
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	if U != 0 {
		goto s
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if W != 1 {
		h = g
		goto e
	}
	s = g
t:
	m.StepsLeft = b - 1
	X = Fn3293(m, l0, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	h = X
e:
	m.StepsLeft = b
	return h
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = 2
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if x == 1 {
		s = l
		goto t
	}
	h = l
	goto e
u:
	d = 1
	goto a
b:
	goto u
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	c = L + 8
	goto h
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d = base.B2i32(K != 0)
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if G == 17 {
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	d = H
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	d = base.B2i32(D != 0)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 1 < uint32(o) {
		goto b
	}
	e = 0
	if o == e {
		d = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if B == 48 {
		d = e
		goto a
	}
	goto b
j:
	i = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(i, i) != 0 {
		goto v
	}
	t = i
w:
	if base.F64_ne(t, float64(0)) != 0 {
		goto b
	}
	goto p
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(z != 0)
	goto a
v:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		Z = *(*float64)(unsafe.Add(a, uint32(c)))
		t = Z
		goto w
	}
c:
	m.StepsLeft = b
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 3
	g = l1 + 28
	goto r
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return V
}
func Fn3616(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, j, k, v, l, w, x, c, y, z, A, n, o, e, B, C int32
	var D, E, F, G, H, I, J, K, L, d, N, f, O, p, P, q int32
	var Q, R, S, r, T, g, U, V, W, s, X, Y, h int32
	var i, Z, t float64
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + u
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == 3 {
		goto f
	}
	if uint32(k) <= 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = j
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 3 {
	case 0:
		goto b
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
p:
	d = 0
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if O == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	q = P - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn4646(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + S
	if d != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 2
	g = l1 + 28
r:
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	if U != 0 {
		goto s
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if W != 1 {
		h = g
		goto e
	}
	s = g
t:
	m.StepsLeft = b - 1
	X = Fn3293(m, l0, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	h = X
e:
	m.StepsLeft = b
	return h
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = 3
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if w == 1 {
		s = l
		goto t
	}
	h = l
	goto e
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
u:
	d = 1
	goto a
b:
	goto u
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	c = L + 8
	goto h
n:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d = base.B2i32(K != 0)
	goto a
m:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if G == 17 {
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	d = H
	goto a
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	d = base.B2i32(D != 0)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 1 < uint32(o) {
		goto b
	}
	e = 0
	if o == e {
		d = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if B == 48 {
		d = e
		goto a
	}
	goto b
j:
	i = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(i, i) != 0 {
		goto v
	}
	t = i
w:
	if base.F64_ne(t, float64(0)) != 0 {
		goto b
	}
	goto p
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(z != 0)
	goto a
v:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		Z = *(*float64)(unsafe.Add(a, uint32(c)))
		t = Z
		goto w
	}
c:
	m.StepsLeft = b
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 3
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = T
	goto r
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return V
}
func Fn3686(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, i, s, e, t, u, v, w, x, j, y, k, z, A, B int32
	var C, D, g, E, F, G, H, I, J, l, K, n, L, N, o, O int32
	var P, Q, R, S, f, T, U, V, W, X int32
	var c, p, h, q float64
	_, _ = R, V
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if r != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch t - 1 {
	case 0:
		goto i
	case 1:
		f = 0
		goto b
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		o = e
		goto d
	default:
	case 8:
		goto m
	}
	m.StepsLeft = b - 1
	Fn3718(m, e)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if J == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	n = K - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return X + 28
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	goto h
b:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	m.StepsLeft = b - 1
	V = Fn4553(m, U, f, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
d:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	R = Fn4537(m, P, Q, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
m:
	m.StepsLeft = b - 1
	Fn3261(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	f = H
	goto b
l:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto n
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto o
	}
	g = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(g)) != 0 {
		f = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = g
	goto b
i:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8599244, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	if w == 0 {
		o = 12714048
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if x == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4646(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return B
j:
	f = 1
	goto b
k:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	f = u
	goto b
a:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = 0
	goto e
o:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), p)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	q = h
q:
	g = base.I32_trunc_sat_f64_u(q)
	goto e
p:
	q = base.F64_add(base.F64_ceil(h), p)
	goto q
}
func Fn3759(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, h, n, R, o, S, c, f, T, U, V, W, X, Y, Z, aa int32
	var ab, x, ac, d, p, y, ad, z, q, A, i, j, ae, B, af, ag int32
	var C, r, D, s, t, ah, g, ai, aj, ak, E, al, F, am, G, H int32
	var k, an, ao, u, ap, e, I, J, K, aq, v, L, ar, l, as, N int32
	var at, au, w, av, O, aw, P, ax, ay, az int32
	var aA int64
	Q = m.G0
	h = Q - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if S == 7 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab == 1 {
		goto n
	}
	x = 0
o:
	m.StepsLeft = b - 1
	Fn3760(m, o, n+x, l1, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	if av == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	aw = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aw - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn4646(m, ax)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
e:
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return az + 28
b:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if I&65280 == 0 {
		l = e
		goto f
	}
	if I&255 == 10 {
		goto q
	}
	v = e
r:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
	l = v
f:
	aA = *(*int64)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + as
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(N))) = aA
	goto p
c:
	e = 12715888
	goto b
g:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ai&4 != 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = F + (am|g)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == -1 {
		goto u
	}
	k = H + F
	an = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if g == an {
		goto v
	}
w:
	G = k + 12
	goto t
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(p+(y|ad)<<2)))
	if z == -1 {
		goto i
	}
	q = z + p
	A = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if A == d {
		s = q
		goto j
	}
	i = q
	j = A
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(ae != y) != 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B != af {
		goto k
	}
	m.StepsLeft = b - 1
	ag = Fn10583(m, j+16, d+16, B)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		s = i
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if C == -1 {
		goto i
	}
	r = C + p
	D = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if D != d {
		i = r
		j = D
		goto x
	}
	s = r
j:
	t = s
y:
	if t != 0 {
		e = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn3256(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
m:
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	f = n
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch T - 4 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 6:
		goto C
	}
	m.StepsLeft = b - 1
	X = Fn3265(m, c, f, h+8, l0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	switch X - 4 {
	case 0:
		goto D
	default:
		goto c
	case 2:
		goto E
	}
C:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	f = W + 8
	goto z
B:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	d = V
	goto h
A:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	g = U
	goto g
D:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	g = aa
	goto g
E:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = Z
	goto h
a:
	m.StepsLeft = b
	return 0
n:
	x = 16
	goto o
i:
	t = 0
	goto y
d:
	m.StepsLeft = b - 1
	Fn3254(m, g)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
s:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aj) <= uint32(g) {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = ak + g<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if al == 0 {
		goto d
	}
	e = E
	goto b
F:
	if u != 0 {
		e = u
		goto b
	}
	goto d
l:
	goto F
u:
	u = 0
	goto l
v:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ao == 0 {
		u = k
		goto l
	}
	goto w
q:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = J + 8
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if aq == 0 {
		l = K
		goto f
	}
	v = K
	goto r
}
func Fn3763(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, h, o, S, i, T, w, x, U, y, V, z, W, A, c, f int32
	var X, Y, Z, aa, ab, ac, ad, ae, d, p, B, af, C, q, D, j int32
	var k, ag, E, ah, ai, F, r, G, s, t, aj, g, ak, al, am, H int32
	var an, I, ao, J, K, l, ap, aq, u, ar, e, L, N, O, as, v int32
	var P, at, n, au, Q, av, aw int32
	var ax int64
	R = m.G0
	h = R - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch T - 7 {
	case 0:
		A = i
		goto d
	default:
		y = i
	case 3:
		goto m
	}
n:
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if V == 1 {
		goto o
	}
	z = 0
p:
	m.StepsLeft = b - 1
	Fn3760(m, y, o+z, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return aw + 28
d:
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	f = o
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch X - 4 {
	case 0:
		goto s
	default:
	case 2:
		goto t
	case 6:
		goto u
	}
	m.StepsLeft = b - 1
	ab = Fn3265(m, c, f, h+8, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	switch ab - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
e:
	e = 12715888
b:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if L&65280 == 0 {
		n = e
		goto f
	}
	if L&255 == 10 {
		goto x
	}
	v = e
y:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
	n = v
f:
	ax = *(*int64)(unsafe.Add(a, uint32(n)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + au
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(Q))) = ax
	goto q
m:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = w + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if U == 7 {
		A = x
		goto d
	}
	y = x
	goto n
o:
	z = 16
	goto p
a:
	m.StepsLeft = b
	return 0
g:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ak&4 != 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = I + (ao|g)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == -1 {
		goto B
	}
	l = K + I
	ap = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if g == ap {
		goto C
	}
D:
	J = l + 12
	goto A
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p+(B|af)<<2)))
	if C == -1 {
		goto i
	}
	q = C + p
	D = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if D == d {
		s = q
		goto j
	}
	j = q
	k = D
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(ag != B) != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E != ah {
		goto k
	}
	m.StepsLeft = b - 1
	ai = Fn10583(m, k+16, d+16, E)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		s = j
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if F == -1 {
		goto i
	}
	r = F + p
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if G != d {
		j = r
		k = G
		goto E
	}
	s = r
j:
	t = s
F:
	if t != 0 {
		e = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn3256(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
u:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	f = aa + 8
	goto r
t:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	d = Z
	goto h
s:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Y
	goto g
v:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	g = ae
	goto g
w:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = ad
	goto h
i:
	t = 0
	goto F
c:
	m.StepsLeft = b - 1
	Fn3254(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto e
z:
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(al) <= uint32(g) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = am + g<<4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if an == 0 {
		goto c
	}
	e = H
	goto b
G:
	if u != 0 {
		e = u
		goto b
	}
	goto c
l:
	goto G
B:
	u = 0
	goto l
C:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aq == 0 {
		u = l
		goto l
	}
	goto D
x:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = N + 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N)+17)))
	if as == 0 {
		n = O
		goto f
	}
	v = O
	goto y
}
func Fn3819(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, w, h, n, o, x, y, g, z, c, p, q, A, r, i int32
	var B, C, D, E, s, F, e, k, G, H, l, I, J, K, f, L int32
	var N, j, O, P, Q, R, S, t, T, U, u, V, W int32
	var X int64
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + w
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if x == 0 {
		goto h
	}
	g = o
i:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch p - 8 {
	case 0:
		r = h
		goto e
	case 1:
		goto d
	case 2:
		goto j
	default:
	}
	if p != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn3488(m, h, g, l1, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return W + 28
h:
	m.StepsLeft = b - 1
	Fn3270(m, n, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = 12715888
		goto i
	}
a:
	m.StepsLeft = b
	return 0
f:
	G = *(*int32)(unsafe.Add(a, uint32(i)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	m.StepsLeft = b - 1
	l = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, k, 2, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if l == 0 {
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if S != 15 {
		t = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
b:
	if e == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	u = U - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = b - 1
	s = Fn4671(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = s
	k = s
	goto f
e:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if B != 6 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	e = 0
	k = C
	goto f
j:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if A != 8 {
		goto d
	}
	r = q + 8
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto b
k:
	J = *(*int32)(unsafe.Add(a, uint32(i)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	m.StepsLeft = b - 1
	f = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, k, 2, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == f {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	if R == 0 {
		t = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if O != 1 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(j)+8))
	P = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = X
	m.StepsLeft = b - 1
	Fn4974(m, j)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3898(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, x, j, n, o, y, z, g, A, c, p, q, B, r, h int32
	var C, D, E, s, F, e, k, G, H, l, I, J, K, f, L, N int32
	var i, O, P, Q, R, t, u, S, T, v, U, V int32
	var W int64
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + x
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if y == 0 {
		goto h
	}
	g = o
i:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + A
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch p - 8 {
	case 0:
		r = j
		goto e
	case 1:
		goto d
	case 2:
		goto j
	default:
	}
	if p != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return V + 28
h:
	m.StepsLeft = b - 1
	Fn3270(m, n, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		g = 12715888
		goto i
	}
b:
	m.StepsLeft = b
	return 0
f:
	G = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	m.StepsLeft = b - 1
	l = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, k, 5, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if l == 0 {
		goto k
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if t == 15 {
		goto l
	}
	if t != 0 {
		u = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
a:
	if e == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	v = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto c
m:
	m.StepsLeft = b - 1
	s = Fn4671(m, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	e = s
	k = s
	goto f
e:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if C != 6 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	e = 0
	k = D
	goto f
j:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if B != 8 {
		goto d
	}
	r = q + 8
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	goto a
k:
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	m.StepsLeft = b - 1
	f = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, k, 5, d, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if c == f {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	if R == 0 {
		u = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O != 1 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = W
	m.StepsLeft = b - 1
	Fn4974(m, i)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3944(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, e, g, h, A, B, p, C, D, j, E, F, G, c, H, I int32
	var J, K, L, N, O, P, Q, R, q, S, k, T, U, r, V, d int32
	var W, X, s, l, i, Y, t, Z, aa, u, v, w, n, ab, o, ac int32
	var ad, f, x, ae, y int32
	z = m.G0
	e = z - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = A + B
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if h == C {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+60))
	m.StepsLeft = b - 1
	c = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, e+12, E, j+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if O&12 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if P != g {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = Q + R
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q))) = h
c:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if S != 2 {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if k&1 != 0 {
		goto f
	}
	r = k
g:
	if r != 0 {
		d = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3282(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = c
b:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if W&16 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	s = h
	l = 0
i:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+44))
	t = i + Y + 3
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z != 1 {
		goto j
	}
	w = t
k:
	n = w << 4
	ab = *(*int32)(unsafe.Add(a, _consts[50]))
	o = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(ab-o) < uint32(n) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = o + n
	f = o
	x = l
m:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	y = l1 + 28
n:
	m.G0 = e + 16
	m.StepsLeft = b
	return y
d:
	D = *(*int32)(unsafe.Add(a, uint32(p+4)))
	d = D
	goto b
a:
	m.StepsLeft = b
	return 0
e:
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	if I == 0 {
		goto o
	}
p:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = N
	goto n
o:
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn3257(m, J, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
f:
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(T+k)))
	r = U
	goto g
h:
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = X
	l = 776
	goto i
j:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+60))
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(u) < uint32(i) {
		goto q
	}
	v = i
r:
	w = aa + t - v
	goto k
q:
	v = u
	goto r
l:
	m.StepsLeft = b - 1
	ac = Fn3225(m, n)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = ac
	x = l | 262144
	goto m
}
func Fn3956(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, K, f, L, d, c, u, N, O, P, Q, R, S, T, U, V int32
	var W, X, n, Y, Z, v, aa, ab, ac, w, x, g, ad, y, z, o int32
	var p, A, B, ae, af, C, h, D, i, E, ag, q, j, k, ah, F int32
	var ai, aj, G, H, I, r, ak, s, al, am, e, J, an, ao, ap, l int32
	t = 0
	K = m.G0
	f = K - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	c = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if c == t {
		goto h
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if P != 8 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R == S {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&4 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8698120, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = W
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return l
h:
	u = 0
	m.StepsLeft = b - 1
	Fn4470(m, u, 8463101, u)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		O = *(*int32)(unsafe.Add(a, uint32(l0)))
		l = O
		goto c
	}
a:
	m.StepsLeft = b
	return 0
b:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if X != 2 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n&1 != 0 {
		goto i
	}
	v = n
j:
	if v != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3282(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
e:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ab&16 != 0 {
		q = d
		j = t
		goto f
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ac != 8 {
		goto g
	}
	w = 776
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if d == g {
		goto k
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ad&1 != 0 {
		goto l
	}
	C = g
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(h == d)
	if h == d {
		i = D
		goto d
	}
	if h != 0 {
		C = h
		goto m
	}
	i = D
d:
	E = i
n:
	if E == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = ag
	j = w
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+44))
	F = k + ah + 3
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ai != 1 {
		goto o
	}
	I = F
p:
	r = I << 4
	ak = *(*int32)(unsafe.Add(a, _consts[50]))
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(ak-s) < uint32(r) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = s + r
	e = s
	J = j
r:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	l = l1 + 28
	goto c
i:
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+n)))
	v = Z
	goto j
g:
	m.StepsLeft = b - 1
	Fn3258(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = ap
	goto c
k:
	q = x
	j = w
	goto f
l:
	y = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if y == 0 {
		goto s
	}
	z = y + 1
	o = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = z - 1
	A = 0
	B = base.B2i32(p != A)
	if p == A {
		i = B
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+288))
	af = *(*int32)(unsafe.Add(a, uint32(ae+o)))
	if af != d {
		z = p
		o = o + 4
		goto t
	}
	i = B
	goto d
s:
	E = 0
	goto n
o:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(G) < uint32(k) {
		goto u
	}
	H = k
v:
	I = aj + F - H
	goto p
u:
	H = G
	goto v
q:
	m.StepsLeft = b - 1
	al = Fn3225(m, r)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = al
	J = j | 262144
	goto r
}
func Fn3997(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, e, B, C, D, E, k, l, n, F, G, H, I, o int32
	var h, J, K, d, L, N, O, P, Q, p, q, R, S, i, T, r int32
	var U, s, t, V, W, X, u, Y, Z, aa, v, w, ab, x, j, ac int32
	var ad, ae, af, y, f, ag, ah, ai, g int32
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch B - 6 {
	case 0:
		goto f
	default:
		h = e
	case 4:
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J == 0 {
		goto i
	}
	d = h
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if 0 <= N {
		goto k
	}
l:
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	if aa == 0 {
		goto m
	}
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ah)+8)) = 0
d:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ai + 28
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = l + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if F != 6 {
		h = n
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + I
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	g = l1 + 28
	goto b
f:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + E
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	g = l1 + 28
	goto b
i:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		d = 12715888
		goto j
	}
a:
	m.StepsLeft = b
	return 0
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if O == 1 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	if r&65280 != 0 {
		goto p
	}
q:
	s = c + 16
	m.StepsLeft = b - 1
	t = Fn690(m, s, 1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if t != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto l
o:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8585742, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	q = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	if R == q {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = S
	goto b
p:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	goto q
r:
	W = *(*int32)(unsafe.Add(a, uint32(t)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + X
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	m.StepsLeft = b - 1
	Fn4647(m, s)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
m:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 10 {
		goto s
	}
	x = d
	j = v
t:
	switch j {
	case 0:
		y = 8510066
		goto e
	default:
	case 2:
		goto u
	case 3:
		goto v
	case 8:
		goto w
	}
	m.StepsLeft = b - 1
	af = Fn667(m, j)
	a = m.M
	b = m.StepsLeft
	f = af
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4472(m, 8499234, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
s:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	x = w + 8
	j = ab
	goto t
e:
	f = y
	goto c
v:
	y = 8535465
	goto e
u:
	f = 8542427
	goto c
w:
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	f = ae + 16
	goto c
}
func Fn4017(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, b, H, r, I, J, s, i, K, t, L, u, N, j, v, w int32
	var k, O, P, x, Q, R, S, T, d, l, g, y, n, U, V, z int32
	var W, A, X, e, o, Y, B, Z, C, D, E, p, aa, f, q, ab int32
	var h, F int32
	G = m.G0
	b = G - 16
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if r == 0 {
		goto b
	}
	m.StepsLeft = c - 1
	I = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+8, b+12, b+4, 0)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if K&64 != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 0 {
		goto f
	}
	d = i
	l = s
	g = 33554432
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y != 2 {
		e = d
		o = y
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n&1 != 0 {
		goto g
	}
	z = n
h:
	if z != 0 {
		e = d
		o = 2
		goto d
	}
	m.StepsLeft = c - 1
	Fn3282(m, d)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	e = A
	o = X
d:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+44))
	B = l1 + Y + 3
	if o != 1 {
		goto i
	}
	E = B
j:
	p = E << 4
	aa = *(*int32)(unsafe.Add(a, _consts[50]))
	f = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(aa-f) < uint32(p) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = f + p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = g
	h = f
l:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	F = h
m:
	m.G0 = b + 16
	m.StepsLeft = c
	return F
f:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = S
	l = T
	g = 35652360
	goto c
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	x = 0
	m.StepsLeft = c - 1
	Fn4470(m, x, 8557747, b)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		F = x
		goto m
	}
a:
	m.StepsLeft = c
	return 0
e:
	t = i - 48
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(u)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 0 {
		goto n
	}
	v = 37748736
o:
	if j != 0 {
		goto p
	}
	w = s
q:
	d = u
	l = w
	g = N&8388608 | v
	goto c
n:
	v = 37749512
	goto o
p:
	w = j
	goto q
g:
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(U+n)))
	z = V
	goto h
i:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+60))
	C = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(C) < uint32(l1) {
		goto r
	}
	D = l1
s:
	E = Z + B - D
	goto j
r:
	D = C
	goto s
k:
	m.StepsLeft = c - 1
	q = Fn3225(m, p)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = g | 262144
	h = q
	goto l
}
func Fn4029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, t, d, u, v, w, i, x, y, z, A, B, j int32
	var k, l, C, f, n, D, e, E, F, G, H, I, J, K, L, g int32
	var o, N, h, O, P, Q, R, S, T, p, U, V, W, X, Y int32
	_ = R
	q = m.G0
	c = q - 32
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.StepsLeft = b - 1
	d = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	if v != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j&65280 == 0 {
		e = d
		goto d
	}
	if j&255 == 10 {
		goto h
	}
	f = d
i:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	e = f
d:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if H&1 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4721(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if K == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	g = l4 + L
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = o
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if o&65280 == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	m.StepsLeft = b - 1
	R = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = T - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	if p == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d != c+16 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if i == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y&-1008 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4630(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+B)+8)) = 1
	goto c
m:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = k + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if C == 0 {
		e = l
		goto d
	}
	f = l
	goto i
j:
	m.StepsLeft = b - 1
	Fn4719(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	Fn4369(m, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4031(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, c, y, g, z, A, e, o, p, B, C, f, D, q, E, r int32
	var h, F, G, i, H, I, J, K, j, d, L, N, k, O, P, Q int32
	var R, l, S, s, t, T, U, V, W, u, X, Y, n, Z, v, aa int32
	var w, ab, ac, ad int32
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if z == 12 {
		goto g
	}
	e = g
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + o
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if B == 0 {
		goto i
	}
	f = p
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch D - 8 {
	case 0:
		r = e
		goto d
	default:
	case 2:
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn3488(m, e, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if Z == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aa - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	Fn4646(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return ad + 28
g:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	e = A
	goto h
i:
	m.StepsLeft = b - 1
	Fn3270(m, o, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		f = 12715888
		goto j
	}
a:
	m.StepsLeft = b
	return 0
f:
	L = *(*int32)(unsafe.Add(a, uint32(h)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+36))
	m.StepsLeft = b - 1
	k = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if k != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4029(m, h, j, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if V&64 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	u = W - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F == 6 {
		goto n
	}
	m.StepsLeft = b - 1
	i = Fn4668(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i != 0 {
		j = i
		d = i
		goto f
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I&6 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 0
	goto b
k:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if E != 8 {
		goto l
	}
	r = q + 8
	goto d
n:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	j = G
	d = 0
	goto f
m:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P == 15 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto p
	}
	t = 0
q:
	m.StepsLeft = b - 1
	Fn3602(m, k, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 1
	goto c
p:
	S = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if S&33554431 != 0 {
		goto r
	}
	s = 0
s:
	t = s
	goto q
r:
	s = l
	goto s
}
func Fn4085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, e, c, v, w, j, k, f, x, y, z, A, B, C, D, E int32
	var F, G, H, I, d, J, K, g, L, l, N, n, O, P, Q, R int32
	var S, o, T, p, U, V, W, X, h, Y, q, Z, r, aa, ab, s int32
	var i, ac, t float64
	var ad int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + u
	c = e
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v - 3 {
	case 0:
		goto b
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
	}
n:
	d = 0
a:
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	if J != 0 {
		goto o
	}
	if d != 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if Y == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Z - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4646(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
d:
	s = l1 + 28
q:
	m.StepsLeft = b
	return s
b:
	d = 1
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(I != 0)
	goto a
m:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	c = H + 8
	goto f
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d = base.B2i32(G != 0)
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if C == 17 {
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	d = D
	goto a
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	d = base.B2i32(z != 0)
	goto a
i:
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if x == 48 {
		d = f
		goto a
	}
	goto b
h:
	i = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(i, i) != 0 {
		goto r
	}
	t = i
s:
	if base.F64_ne(t, float64(0)) != 0 {
		goto b
	}
	goto n
r:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		ac = *(*float64)(unsafe.Add(a, uint32(c)))
		t = ac
		goto s
	}
c:
	m.StepsLeft = b
	return 0
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if L == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	n = N - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn4646(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R
p:
	ad = *(*int64)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + S
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(o))) = ad
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if U != 1 {
		s = p
		goto q
	}
	m.StepsLeft = b - 1
	V = Fn3293(m, l0, p)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	m.StepsLeft = b
	return V
}
func Fn4086(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, v, w, o, f, x, e, c, y, z, p, q, g, A int32
	var B, C, D, E, F, G, H, I, J, K, L, d, N, O, P, h int32
	var Q, R, i, r, S, s, T, U, V, t int32
	var j, W, u float64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if n == 0 {
		goto d
	}
	o = n
	f = l
e:
	if o&255 == 10 {
		goto f
	}
	e = f
g:
	c = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y - 3 {
	case 0:
		goto b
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
p:
	d = 0
a:
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	if N != 0 {
		goto q
	}
	if d != 0 {
		goto r
	}
	t = l1 + 28
s:
	m.StepsLeft = b
	return t
d:
	m.StepsLeft = b - 1
	Fn3270(m, k, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		w = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
		o = w
		f = 12715888
		goto e
	}
c:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	e = x + 8
	goto g
b:
	d = 1
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(L != 0)
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	c = K + 8
	goto h
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d = base.B2i32(J != 0)
	goto a
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+72))
	if F == 17 {
		goto b
	}
	m.StepsLeft = b - 1
	G = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	d = G
	goto a
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	d = base.B2i32(C != 0)
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 1 < uint32(q) {
		goto b
	}
	g = 0
	if q == g {
		d = g
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if A == 48 {
		d = g
		goto a
	}
	goto b
j:
	j = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(j, j) != 0 {
		goto t
	}
	u = j
u:
	if base.F64_ne(u, float64(0)) != 0 {
		goto b
	}
	goto p
t:
	m.StepsLeft = b - 1
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	u = W
	goto u
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P
r:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + R
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if r&65280 != 0 {
		goto v
	}
w:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if T != 1 {
		t = s
		goto s
	}
	m.StepsLeft = b - 1
	U = Fn3293(m, l0, s)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	m.StepsLeft = b
	return U
v:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
	goto w
}
func Fn4102(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, t, u, v, w, x, y, z, A, d, j, B, k, e, l, C int32
	var n, f, D, E, g, h, F, o, G, H, i, I, p, J, q, K int32
	var L, N, r, O, P, Q, s int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if t&2 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+56)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+72)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	if z&16 != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	if n&65280 == 0 {
		goto b
	}
	f = l
g:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + E
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	if o&65280 != 0 {
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if I == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	q = J - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = c - 1
	Fn4646(m, K)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if N != 4 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r <= O {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
e:
	m.StepsLeft = c - 1
	u = Fn4101(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = c
		return u
	}
a:
	m.StepsLeft = c
	return 0
f:
	m.StepsLeft = c - 1
	Fn4464(m, 8, 8567243, 0)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if k&65280 != 0 {
		f = j
		goto g
	}
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1
	goto k
}
func Fn4178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, c, W, f, X, Y, Z, d, aa, w, ab, ac, ad, k, x, ae int32
	var y, z, l, n, A, af, ag, B, ah, C, ai, e, D, aj, ak, o int32
	var p, al, E, q, F, g, h, am, G, an, ao, H, r, I, s, t int32
	var ap, J, aq, ar, i, as, at, K, au, av, aw, ax, ay, az, aA, L int32
	var aB, aC, N, O, aD, P, u, aE, aF, aG, aH, Q, j, R, aI, aJ int32
	var S, aK, aL, v, aM, T, aN, U, aO, aP, aQ int32
	_ = aj
	V = m.G0
	c = V - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch X - 7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N == 10 {
		goto n
	}
	P = f
	u = N
o:
	switch u {
	case 0:
		Q = 8510066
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
	aH = Fn667(m, u)
	a = m.M
	b = m.StepsLeft
	j = aH
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	if aC != 0 {
		goto s
	}
	R = 8411465
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	m.StepsLeft = b - 1
	Fn4472(m, 8497114, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = l0 + aJ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 4
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(S))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if aM == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aN - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	Fn4646(m, aO)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 32
	m.StepsLeft = b
	return aQ + 28
l:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = *(*int32)(unsafe.Add(a, uint32(aa)+76))
	if w == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	ab = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, c+28)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	if ad == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
k:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	goto b
f:
	k = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ae = *(*int32)(unsafe.Add(a, _consts[52]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if y == k {
		goto u
	}
	z = y + 1
	l = k
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = z - 1
	A = 0
	if n == A {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(x)+288))
	ag = *(*int32)(unsafe.Add(a, uint32(af+l)))
	if ag != ae {
		z = n
		l = l + 4
		goto v
	}
w:
	B = base.B2i32(n != A)
x:
	if B == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = ah + 44
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	e = *(*int32)(unsafe.Add(a, uint32(ai)+304))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D == 0 {
		goto y
	}
	o = D
z:
	p = *(*int32)(unsafe.Add(a, uint32(C)+16))
	al = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(p+(al|o)<<2)))
	if E == -1 {
		goto g
	}
	q = E + p
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F == e {
		s = q
		goto h
	}
	g = q
	h = F
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(am != o) != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G != an {
		goto i
	}
	m.StepsLeft = b - 1
	ao = Fn10583(m, h+16, e+16, G)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		s = g
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H == -1 {
		goto g
	}
	r = H + p
	I = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if I != e {
		g = r
		h = I
		goto A
	}
	s = r
h:
	t = s
B:
	if t != 0 {
		goto C
	}
	J = k
D:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = 0
	m.StepsLeft = b - 1
	Fn3205(m, J, d, ar, c+8, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	K = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K == 0 {
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if av&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
j:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ax == 4 {
		goto F
	}
	m.StepsLeft = b - 1
	az = Fn4660(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	L = az
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	m.StepsLeft = b - 1
	Fn4647(m, c+8)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB == 0 {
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
	aj = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = ak
	goto z
g:
	t = 0
	goto B
C:
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	J = ap
	goto D
E:
	m.StepsLeft = b - 1
	Fn4369(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto j
F:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = ay
	goto G
n:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	P = O + 8
	u = aD
	goto o
d:
	j = Q
	goto c
q:
	Q = 8535465
	goto d
p:
	j = 8542427
	goto c
r:
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	j = aG + 16
	goto c
s:
	R = 8530640
	goto t
}
func Fn4179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, c, U, e, v, V, W, d, X, w, Y, Z, aa, k, x, ab int32
	var y, z, l, n, A, ac, ad, B, ae, C, af, f, D, ag, ah, o int32
	var p, ai, E, q, F, g, h, aj, G, ak, al, H, r, I, s, t int32
	var am, J, an, ao, i, ap, aq, K, ar, as, at, au, av, aw, ax, L int32
	var ay, az, aA, aB, N, O, aC, P, u, aD, aE, aF, aG, Q, j, R int32
	var aH, aI, S, aJ, aK int32
	_ = ag
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + U
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch v - 7 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto c
	case 3:
		goto n
	default:
	}
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N == 10 {
		goto o
	}
	P = e
	u = N
p:
	switch u {
	case 0:
		Q = 8510066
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
	aG = Fn667(m, u)
	a = m.M
	b = m.StepsLeft
	j = aG
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	if aB != 0 {
		goto t
	}
	R = 8411465
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	m.StepsLeft = b - 1
	Fn4472(m, 8497114, c)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = l0 + aI
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 32
	m.StepsLeft = b
	return aK + 28
n:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	e = az + 8
	goto k
m:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = *(*int32)(unsafe.Add(a, uint32(X)+76))
	if w == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Y = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, c+28)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	if aa == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = W
	goto b
f:
	k = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, _consts[52]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if y == k {
		goto v
	}
	z = y + 1
	l = k
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = z - 1
	A = 0
	if n == A {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)+288))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+l)))
	if ad != ab {
		z = n
		l = l + 4
		goto w
	}
x:
	B = base.B2i32(n != A)
y:
	if B == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = ae + 44
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	f = *(*int32)(unsafe.Add(a, uint32(af)+304))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if D == 0 {
		goto z
	}
	o = D
A:
	p = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(p+(ai|o)<<2)))
	if E == -1 {
		goto g
	}
	q = E + p
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if F == f {
		s = q
		goto h
	}
	g = q
	h = F
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(aj != o) != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G != ak {
		goto i
	}
	m.StepsLeft = b - 1
	al = Fn10583(m, h+16, f+16, G)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		s = g
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H == -1 {
		goto g
	}
	r = H + p
	I = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if I != f {
		g = r
		h = I
		goto B
	}
	s = r
h:
	t = s
C:
	if t != 0 {
		goto D
	}
	J = k
E:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = 0
	m.StepsLeft = b - 1
	Fn3205(m, J, d, ao, c+8, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	K = aq - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K == 0 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if as&-1008 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
j:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if au == 4 {
		goto G
	}
	m.StepsLeft = b - 1
	aw = Fn4660(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	L = aw
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	m.StepsLeft = b - 1
	Fn4647(m, c+8)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
v:
	B = 0
	goto y
z:
	m.StepsLeft = b - 1
	ag = Fn4485(m, f)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = ah
	goto A
g:
	t = 0
	goto C
D:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	J = am
	goto E
F:
	m.StepsLeft = b - 1
	Fn4369(m, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto j
G:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = av
	goto H
o:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	P = O + 8
	u = aC
	goto p
e:
	j = Q
	goto d
r:
	Q = 8535465
	goto e
q:
	j = 8542427
	goto d
s:
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	j = aF + 16
	goto d
t:
	R = 8530640
	goto u
}
func Fn4217(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, k, d, e, f, w, x, g, l, y, z, c, A, B, C, h int32
	var D, n, E, o, F, G, H, I, p, q, i, J, K, r, L, s int32
	var N, O, P, Q, R, S, T, U, j, V, t, W, u, X, Y, Z int32
	var aa, ab int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if e&6 != 0 {
		goto f
	}
	if e != 8 {
		goto g
	}
	g = l0 + d
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3722(m, d, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = 12715888
a:
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	if A != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[53]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(a, uint32(I+p<<2)))
	i = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if i&1 != 0 {
		goto j
	}
	r = i
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if L == 1 {
		goto l
	}
	s = 12620864
m:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	O = *(*int32)(unsafe.Add(a, uint32(r+N<<2)))
	if O != 3 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, _consts[54]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+p<<2)))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32))(m, k, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if T&6 == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if V == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	u = W - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4646(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
c:
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if Z == 1 {
		goto p
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ab + 28
f:
	if e == 2 {
		goto q
	}
	f = l0 + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 10 {
		c = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	c = x + 8
	goto a
q:
	c = l0 + d
	goto a
g:
	if e != 1 {
		c = 0
		goto a
	}
	c = d
	goto a
h:
	if l != 10 {
		c = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	c = y + 8
	goto a
b:
	m.StepsLeft = b
	return 0
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if B&6 == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if D == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	o = E - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4646(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H
j:
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	K = *(*int32)(unsafe.Add(a, uint32(J+i)))
	r = K
	goto k
l:
	s = 12620868
	goto m
n:
	m.StepsLeft = b - 1
	Fn3243(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto o
p:
	m.StepsLeft = b - 1
	Fn3279(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn4430(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, B, d, C, D, q, r, E, F, g, G, H, I, J, K, L int32
	var N, c, h, O, P, i, s, Q, R, j, S, T, t, k, U, V int32
	var u, l, W, X, v, n, Y, Z, w, aa, e, o, ab, ac, x, f int32
	var y, z, A, ad, ae int32
	p = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B == p {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d&1 != 0 {
		goto d
	}
	q = d
e:
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r != 0 {
		goto f
	}
	g = d
g:
	if g&1 != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	L = Fn4978(m, K<<4)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L
i:
	c = 0
	h = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(O) <= uint32(h) {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = P + c
	s = i + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Q == 12 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i+4)))
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o&1 != 0 {
		goto l
	}
	x = o
m:
	f = x + c
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(f+8))) = y
	*(*int32)(unsafe.Add(a, uint32(f+4))) = aa
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	if y&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z&15 != 8 {
		goto n
	}
	A = 0
o:
	if A == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4651(m, f)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
c:
	c = c + 16
	h = h + 1
	goto j
a:
	m.StepsLeft = b
	return
d:
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, uint32(C+d)))
	q = D
	goto e
f:
	m.StepsLeft = b - 1
	Fn4430(m, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		g = F
		goto g
	}
b:
	m.StepsLeft = b
	return
h:
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	I = Fn4978(m, H<<4)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G+g))) = I
	goto i
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(R)+40))
	if j&1 != 0 {
		goto q
	}
	t = j
r:
	k = t + c
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if U == 12 {
		goto s
	}
	u = k
t:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l&1 != 0 {
		goto u
	}
	v = l
v:
	*(*int32)(unsafe.Add(a, uint32(v+c))) = u
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n&1 != 0 {
		goto w
	}
	w = n
x:
	*(*int32)(unsafe.Add(a, uint32(w+c+8))) = 12
	goto c
q:
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(S+j)))
	t = T
	goto r
s:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	u = V
	goto t
u:
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(W+l)))
	v = X
	goto v
w:
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+n)))
	w = Z
	goto x
l:
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+o)))
	x = ac
	goto m
n:
	A = z & 128
	goto o
p:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
	goto c
}
func Fn4501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, c, i, g, d, x, P, Q, R, S, T, U, V, W, e, y int32
	var f, X, z, j, Y, A, k, Z, B, l, aa, C, n, ab, D, o int32
	var ac, E, F, ad, p, G, ae, H, I, h, af, q, ag, r, s, t int32
	var J, K, L, u, N, v, O int32
	w = 0
	c = 5381
	i = w
	g = w
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l1 + i
	x = l2 + g
	if 8 <= uint32(x) {
		goto k
	}
	f = l1 - g
	switch x - 1 {
	case 0:
		goto l
	case 1:
		D = c
		o = f
		goto b
	case 2:
		goto m
	case 3:
		B = c
		l = f
		goto c
	case 4:
		goto n
	case 5:
		z = c
		j = f
		goto d
	case 6:
		goto o
	default:
		p = c
	}
p:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = G + (ae|p)<<2
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto r
	}
	h = I + G
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if af != p|-2147483648 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ag != l2 {
		goto a
	}
	r = 0
	if l2 == r {
		v = r
		goto e
	}
	s = q + 16
	t = l1
	J = l2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if K == L {
		goto t
	}
	v = K - L
e:
	if v == 0 {
		O = h
		goto f
	}
a:
	H = h + 12
	goto q
k:
	P = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
	S = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
	U = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	e = 33
	y = 8
	c = P + (Q+(R+(S+(T+(U+(V+(W+c*e)*e)*e)*e)*e)*e)*e)*e
	i = i + y
	g = g - y
	goto j
g:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	p = ad + E*33
	goto p
b:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	E = ac + D*33
	F = o + 1
	goto g
h:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	D = ab + C*33
	o = n + 1
	goto b
c:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	C = aa + B*33
	n = l + 1
	goto h
i:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	B = Z + A*33
	l = k + 1
	goto c
d:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	A = Y + z*33
	k = j + 1
	goto i
o:
	X = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	z = X + c*33
	j = l1 - g + 1
	goto d
l:
	E = c
	F = f
	goto g
m:
	C = c
	n = f
	goto h
n:
	A = c
	k = f
	goto i
u:
	m.StepsLeft = b
	return O
f:
	goto u
r:
	O = 0
	goto f
t:
	u = 1
	N = J - u
	if N != 0 {
		s = s + u
		t = t + u
		J = N
		goto s
	}
	v = r
	goto e
}
func Fn4538(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, K, L, s, N, O, h, t, P, u, i, v, d, e, Q, j int32
	var R, k, l, n, w, x, y, o, z, p, A, q, B, c, S, T int32
	var r, C, U, V, W, X, Y, Z, aa, ab, ac, ad, D, E, ae, F int32
	var G, f, H, af, I, ag, g, ah, ai, aj int32
	_, _, _ = N, V, Z
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s&12 != 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(h+(t|P)<<2)))
	if u == -1 {
		goto a
	}
	i = u + h
	v = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if v == l1 {
		c = i
		goto d
	}
	d = i
	e = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if base.B2i32(e == 0)|base.B2i32(Q != t) != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != R {
		goto e
	}
	k = 0
	if j == k {
		p = k
		goto f
	}
	l = e + 16
	n = l1 + 16
	w = j
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x == y {
		goto l
	}
	p = x - y
f:
	if p == 0 {
		c = d
		goto d
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == -1 {
		goto a
	}
	q = A + h
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B != l1 {
		d = q
		e = B
		goto j
	}
	c = q
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S == 12 {
		goto m
	}
	r = c
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C != 0 {
		goto o
	}
p:
	g = r
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ah
	m.StepsLeft = b
	return
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	L = Fn4486(m, l1+16, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	goto h
b:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ab&64 == 0 {
		goto r
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D + E
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae + E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = D * 24
	f = F + G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = F + (H|af)<<2
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	g = f
	goto q
a:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(X) < uint32(Y) {
		goto b
	}
	m.StepsLeft = b - 1
	Z = Fn4540(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	goto b
t:
	m.StepsLeft = b - 1
	V = Fn4518(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	goto a
i:
	if s&8 == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	N = Fn4517(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
l:
	o = 1
	z = w - o
	if z != 0 {
		l = l + o
		n = n + o
		w = z
		goto k
	}
	p = k
	goto f
m:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	r = T
	goto n
o:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	goto p
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad & -17
	goto s
}
func Fn4544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, j, d, W, X, Y, Z, aa, ab, ac, ad, e, x, ae, k, y int32
	var af, z, l, ag, n, A, ah, B, o, ai, p, C, aj, D, E, ak int32
	var F, i, G, al, H, am, I, J, f, an, q, ao, r, s, t, K int32
	var L, N, u, O, v, P, ap, aq, ar, as, at, au, av, w, Q, aw int32
	var R, S, ax, ay, T, az, aA, aB, aC, g, U, aD, h, aE, aF, aG int32
	var V, aH, aI, aJ int32
	var aK, aL int64
	_ = au
	c = l1
	j = l2
	d = 5381
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 8 <= uint32(j) {
		goto m
	}
	switch j - 1 {
	case 0:
		goto n
	case 1:
		p = c
		C = d
		goto d
	case 2:
		goto o
	case 3:
		n = c
		A = d
		goto e
	case 4:
		goto p
	case 5:
		k = c
		y = d
		goto f
	case 6:
		goto q
	default:
		F = d
	}
r:
	i = F | -2147483648
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G&12 != 0 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = H + (am|i)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto g
	}
	f = J + H
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if an != i {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if q == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ao != l2 {
		goto b
	}
	r = 0
	if l2 == r {
		v = r
		goto h
	}
	s = q + 16
	t = l1
	K = l2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if L == N {
		goto v
	}
	v = L - N
h:
	if v == 0 {
		goto w
	}
b:
	I = f + 12
	goto t
m:
	W = int32(*(*int8)(unsafe.Add(a, uint32(c+7))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	e = 33
	x = 8
	c = c + x
	j = j - x
	d = W + (X+(Y+(Z+(aa+(ab+(ac+(ad+d*e)*e)*e)*e)*e)*e)*e)*e
	goto l
i:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	F = ak + D*33
	goto r
d:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	D = aj + C*33
	E = p + 1
	goto i
j:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	C = ai + B*33
	goto d
e:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	B = ah + A*33
	o = n + 1
	goto j
k:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	A = ag + z*33
	goto e
f:
	af = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	z = af + y*33
	l = k + 1
	goto k
q:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	k = c + 1
	y = ae + d*33
	goto f
n:
	D = d
	E = c
	goto i
o:
	B = d
	o = c
	goto j
p:
	z = d
	l = c
	goto k
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + Q
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aw + Q
	R = 24
	S = l2&-8 + R
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = ay & 128
	if T != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aB = Fn4978(m, S)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = aB
y:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T | 22
	U = g + 16
	if l2 != 0 {
		goto z
	}
A:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+U))) = uint8(aD)
	h = w*R + ax
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aE & -17
	aL = *(*int64)(unsafe.Add(a, uint32(l3)))
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(h))) = aL
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = (aG | i) << 2
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(V+aH)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aJ+V))) = w * 24
	m.StepsLeft = b
	return h
g:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(as) < uint32(at) {
		goto c
	}
	m.StepsLeft = b - 1
	au = Fn4540(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
B:
	m.StepsLeft = b - 1
	Fn4522(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto g
s:
	if G&8 == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn4516(m, l0)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
w:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if P != 0 {
		goto C
	}
D:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)))
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(f))) = aK
	m.StepsLeft = b
	return f
v:
	u = 1
	O = K - u
	if O != 0 {
		s = s + u
		t = t + u
		K = O
		goto u
	}
	v = r
	goto h
C:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto D
x:
	m.StepsLeft = b - 1
	az = Fn4928(m, S)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	g = az
	goto y
z:
	base.MemoryCopy(m, U, l1, l2)
	goto A
}
func Fn4775(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, r, s, t, h, u, v, e, w, i, x, y, j, k int32
	var z, A, l, n, f, g, B, C, D, o, E, F, p, G, H int32
	_ = B
	q = m.G0
	c = q - 80
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&33554431 == 0 {
		goto b
	}
	if d&16384 != 0 {
		goto c
	}
	if d&131072 != 0 {
		goto d
	}
	if l0|l2 == 0 {
		goto e
	}
	if d&114687 == 1022 {
		goto f
	}
	i = 0
g:
	if i != 0 {
		goto b
	}
	if l0 != 0 {
		goto h
	}
	g = 0
	m.StepsLeft = b - 1
	B = Fn4776(m, g, 124, g, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8695539, c+16)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[55]))
	if F != 0 {
		goto j
	}
	p = 8489099
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8483943, c+32)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	D = *(*int32)(unsafe.Add(a, _consts[55]))
	if D != 0 {
		goto m
	}
	o = 8489099
n:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8695633, c+48)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l0 == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if r == 1 {
		goto o
	}
p:
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	if t != 0 {
		goto q
	}
	h = 8489099
r:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8537453, c - -64)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if s == 1 {
		goto l
	}
	goto p
q:
	h = 8571824
	goto r
a:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, _consts[55]))
	if v != 0 {
		goto s
	}
	e = 8489099
t:
	if d&2 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8537411, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e = 8571824
	goto t
f:
	i = l0
	goto g
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if x == 1 {
		goto u
	}
v:
	j = 0
	m.StepsLeft = b - 1
	k = Fn4776(m, j, 124, l0, j)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A != 1 {
		goto b
	}
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(k)+27)) = uint8(l)
	n = *(*int32)(unsafe.Add(a, _consts[56]))
	f = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	goto b
u:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if int32(uint32(d)>>(uint(y)%32))&1 != 0 {
		goto b
	}
	goto v
m:
	o = 8571824
	goto n
j:
	p = 8571824
	goto k
}
func Fn4863(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, d, T, U, V, E, W, az, aA, aB, l, F, X, aC, Y, aD int32
	var aE, aF, r, Z, aa, aG, ab, aH, ac, s, aI, aJ, aK, aL, aM, aN int32
	var n, c, aO, ad, aP, ae, af, ag, G, ah, aQ, aR, aS, o, H, ai int32
	var aT, aj, aU, aV, aW, t, ak, al, aX, am, aY, an, u, aZ, a0, a1 int32
	var I, g, e, v, a2, w, J, x, a3, y, K, z, a4, ao, A, L int32
	var B, a5, ap, h, i, p, a6, C, N, a7, aq, ar, as, at, O, au int32
	var P, j, k, D, av, a8, aw, ax, Q, R, S, a9, ba, bb, bc, bd int32
	var q, be, bf, bg, bh, bi, f int32
	ay = m.G0
	d = ay - 48
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+260))
	E = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if T == E {
		goto i
	}
	l = T
	F = U
j:
	X = *(*int32)(unsafe.Add(a, uint32(F)+264))
	aC = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if aC == l {
		goto k
	}
	r = l
	Z = F
l:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if aG != r {
		goto m
	}
	ab = 16
	m.StepsLeft = b - 1
	aH = Fn4695(m, l0+ab, r, aa+ab, r)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto n
	}
	ac = 3
o:
	s = ac
f:
	if s != 0 {
		goto p
	}
	switch l1 {
	case 0:
		goto q
	default:
	case 2:
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[57]))
	if I == 0 {
		goto d
	}
	g = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = 0
	if base.B2i32(g&3 == v)|base.B2i32(e == v) == v {
		goto r
	}
	h = g
	i = e
	p = base.B2i32(e != v)
e:
	if p == 0 {
		goto h
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(92 == a6)|base.B2i32(uint32(i) < 4) == 0 {
		goto s
	}
	au = h
	P = i
t:
	if P == 0 {
		goto h
	}
	j = au
	k = P
c:
	D = j
	av = k
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if 92 == a8 {
		goto v
	}
	aw = 1
	ax = av - aw
	if ax != 0 {
		D = D + aw
		av = ax
		goto u
	}
h:
	Q = 0
w:
	if Q != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	q = Fn4502(m, I, l0)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bf&64 != 0 {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
y:
	f = q
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return f
i:
	W = 16
	m.StepsLeft = b - 1
	az = Fn4695(m, l0+W, E, V+W, E)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		aA = *(*int32)(unsafe.Add(a, _consts[5]))
		aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		l = aB
		F = aA
		goto j
	}
	s = 1
	goto f
k:
	Y = 16
	m.StepsLeft = b - 1
	aD = Fn4695(m, l0+Y, l, X+Y, l)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		aE = *(*int32)(unsafe.Add(a, _consts[5]))
		aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		r = aF
		Z = aE
		goto l
	}
	s = 2
	goto f
m:
	s = 0
	goto f
n:
	ac = 0
	goto o
p:
	switch l1 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aK&64 != 0 {
		f = l0
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL + 1
	f = l0
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8553295, d+32)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8553336, d+16)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	bh = Fn4805(m, l0)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = bh
	goto b
q:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aM == 92 {
		goto B
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if a0&64 != 0 {
		f = l0
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1 + 1
	f = l0
	goto b
B:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = aN - 1
	m.StepsLeft = b - 1
	c = Fn4978(m, n&-8+24)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	ad = c + 16
	if n != 0 {
		goto C
	}
D:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(n+ad))) = uint8(aP)
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+260))
	G = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if ae == G {
		goto E
	}
	o = ae
	H = af
F:
	ai = *(*int32)(unsafe.Add(a, uint32(H)+264))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aT == o {
		goto G
	}
	t = o
	ak = H
H:
	al = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	aX = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if aX != t {
		goto I
	}
	am = 16
	m.StepsLeft = b - 1
	aY = Fn4695(m, c+am, t, al+am, t)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto J
	}
	an = 3
K:
	u = an
g:
	if u == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8553336, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.MemoryCopy(m, ad, l0+17, n)
	goto D
E:
	ah = 16
	m.StepsLeft = b - 1
	aQ = Fn4695(m, c+ah, G, ag+ah, G)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		aR = *(*int32)(unsafe.Add(a, _consts[5]))
		aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
		o = aS
		H = aR
		goto F
	}
	u = 1
	goto g
G:
	aj = 16
	m.StepsLeft = b - 1
	aU = Fn4695(m, c+aj, o, ai+aj, o)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		aV = *(*int32)(unsafe.Add(a, _consts[5]))
		aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
		t = aW
		ak = aV
		goto H
	}
	u = 2
	goto g
I:
	u = 0
	goto g
J:
	an = 0
	goto K
L:
	f = c
	goto b
r:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a2 == 92 {
		goto M
	}
	w = e - 1
	J = 0
	x = l0 + 17
	if base.B2i32(x&3 == J)|base.B2i32(w == J) != 0 {
		h = x
		i = w
		p = base.B2i32(w != J)
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a3 == 92 {
		j = x
		k = w
		goto c
	}
	y = e - 2
	K = 0
	z = l0 + 18
	if base.B2i32(z&3 == K)|base.B2i32(y == K) != 0 {
		h = z
		i = y
		p = base.B2i32(y != K)
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if a4 == 92 {
		j = z
		k = y
		goto c
	}
	ao = 3
	A = e - ao
	L = 0
	B = l0 + 19
	if base.B2i32(B&ao == L)|base.B2i32(A == L) != 0 {
		h = B
		i = A
		p = base.B2i32(A != L)
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a5 == 92 {
		j = B
		k = A
		goto c
	}
	ap = e - 4
	h = l0 + 20
	i = ap
	p = base.B2i32(ap != 0)
	goto e
M:
	j = g
	k = e
	goto c
s:
	C = h
	N = i
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	aq = a7 ^ 1549556828
	ar = -2139062144
	if (16843008-aq|aq)&ar != ar {
		j = C
		k = N
		goto c
	}
	as = 4
	at = C + as
	O = N - as
	if 3 < uint32(O) {
		C = at
		N = O
		goto N
	}
	au = at
	P = O
	goto t
v:
	Q = D
	goto w
x:
	R = Q - g
	m.StepsLeft = b - 1
	S = Fn4500(m, I, g, R)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	bc = Fn4856(m, S+16, ba, g+R+1, bb+(R^-1))
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	f = bc
	goto b
}
func Fn5006(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b4, L, G, N, r, al, aP, aQ, aR, u, H, am, b5, b6, O, aS int32
	var aT, b7, b8, g, b9, aU, af, p, e, ca, v, an, cb, cc, P, aV int32
	var aW, aX, aY, aZ, ao, Q, w, R, a0, a1, a2, a3, k, a4, a5, cd int32
	var ce, cf, cg, ap, aq, b, i, S, ch, ci, cj, a6, ck, a7, a8, cl int32
	var cm, ag, T, x, ar, cn, co, U, a9, ba, bb, bc, bd, as, V, y int32
	var W, be, bf, l, bg, bh, cp, cq, cr, cs, at, au, s, av, bi, bj int32
	var bk, ct, aw, bl, bm, I, ax, bn, bo, bp, cu, z, ay, cv, bq, br int32
	var bs, A, az, aA, aB, J, ah, bt, cw, h, bu, ai, q, f, cx, B int32
	var aC, cy, cz, X, bv, bw, bx, by, bz, aD, Y, C, Z, bA, bB, bC int32
	var bD, n, bE, bF, cA, cB, cC, cD, aE, aF, c, j, aa, cE, cF, cG int32
	var bG, cH, bH, bI, cI, cJ, aj, ab, D, aG, cK, cL, ac, bJ, bK, bL int32
	var bM, bN, aH, ad, E, ae, bO, bP, o, bQ, bR, cM, cN, cO, cP, aI int32
	var aJ, t, aK, bS, bT, bU, cQ, aL, bV, bW, K, aM, bX, bY, bZ, cR int32
	var F, aN, cS, b0, b1, b2, ak, aO, cT, b3 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cb, ce, ci, cl, cn, cq, cy, cB, cF, cI, cK, cN
	b4 = m.G0
	L = b4 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
	if 4292870080 < uint32(l0) {
		aO = 48
		goto m
	}
	if 4292870080 <= uint32(l0) {
		goto t
	}
	if uint32(l0) < 11 {
		goto u
	}
	G = (l0 + 19) & -16
v:
	m.StepsLeft = d - 1
	N = Fn10607(m, G+2097164)
	a = m.M
	d = m.StepsLeft
	if N == 0 {
		ak = 0
		goto n
	}
	r = N - 8
	if N&2097151 == 0 {
		goto w
	}
	al = N - 4
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	aQ = (N+2097151)&-2097152 - 8
	if uint32(aQ-r) <= 15 {
		goto x
	}
	aR = 0
y:
	u = aQ + aR
	H = u - r
	am = aP&-8 - H
	if aP&3 == 0 {
		goto z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	O = 1
	aS = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = am | b6&O | aS
	aT = u + am
	b7 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = b7 | O
	b8 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = H | b8&O | aS
	g = r + H
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b9 | O
	aU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aU&O != 0 {
		b = r
		i = H
		goto a
	}
	if aU&2 == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	p = af + H
	e = r - af
	ca = *(*int32)(unsafe.Add(a, _consts[58]))
	if e != ca {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = 3
	if a2&a3 != a3 {
		b = e
		i = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a2 & -2
	*(*int32)(unsafe.Add(a, _consts[59])) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p | 1
d:
	A = u
o:
	az = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if az&3 == 0 {
		goto b
	}
	aA = az & -8
	if uint32(aA) <= uint32(G+16) {
		goto b
	}
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = G | az&aB | 2
	J = A + G
	ah = aA - G
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ah | 3
	bt = A + aA
	cw = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = cw | aB
	h = J + ah
	bu = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bu&aB != 0 {
		c = J
		j = ah
		goto c
	}
	if bu&2 == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	q = ai + ah
	f = J - ai
	cx = *(*int32)(unsafe.Add(a, _consts[58]))
	if f != cx {
		goto B
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bD = 3
	if bC&bD != bD {
		c = f
		j = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bC & -2
	*(*int32)(unsafe.Add(a, _consts[59])) = q
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q | 1
b:
	ak = A + 8
n:
	if ak == 0 {
		aO = 48
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(L+12))) = ak
	aO = 0
m:
	cT = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.G0 = L + 16
	if aO != 0 {
		goto C
	}
	b3 = cT
D:
	m.StepsLeft = d
	return b3
t:
	*(*int32)(unsafe.Add(a, _consts[39])) = 48
	ak = 0
	goto n
u:
	G = 16
	goto v
w:
	A = r
	goto o
x:
	aR = 2097152
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = am
	b5 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b5 + H
	A = u
	goto o
g:
	goto d
a:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if S&2 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = S & -2
	*(*int32)(unsafe.Add(a, uint32(b+i))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i | 1
	s = i
F:
	if uint32(s) <= 255 {
		goto G
	}
	if uint32(s) <= 16777215 {
		goto H
	}
	I = 31
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	ax = I << 2
	bn = *(*int32)(unsafe.Add(a, _consts[60]))
	bo = int32(1) << (uint(I) % 32)
	if bn&bo == 0 {
		goto J
	}
	if I != 31 {
		goto K
	}
	bp = 0
L:
	cu = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[61])))
	z = cu
	ay = s << (uint(bp) % 32)
M:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cv&-8 == s {
		goto N
	}
	bq = z + int32(uint32(ay)>>29)&4
	br = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if br != 0 {
		z = br
		ay = ay << 1
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bq+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto d
i:
	if P == 0 {
		b = e
		i = p
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a5 = a4 << 2
	cd = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[61])))
	if cd == e {
		goto O
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if e == cg {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = k
Q:
	if k == 0 {
		b = e
		i = p
		goto a
	}
R:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = P
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ap != 0 {
		goto S
	}
T:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aq == 0 {
		b = e
		i = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = k
	b = e
	i = p
	goto a
U:
	k = 0
	goto i
V:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = v
	b = e
	i = p
	goto a
A:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(af) <= 255 {
		goto W
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != v {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aW != 0 {
		goto Y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aX == 0 {
		goto U
	}
	aY = aX
	aZ = e + 16
Z:
	Q = aZ
	R = aY
	ao = Q
	w = R
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if a0 != 0 {
		Q = w + 20
		R = a0
		ao = Q
		w = R
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if a1 != 0 {
		Q = w + 16
		R = a1
		ao = Q
		w = R
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	k = w
	goto i
W:
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != an {
		goto V
	}
	cb = 29506204
	cc = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = cc & base.I32_rotl(int32(-2), int32(uint32(af)>>3))
	b = e
	i = p
	goto a
X:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aV
	k = v
	goto i
Y:
	aY = aW
	aZ = e + 20
	goto Z
O:
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[61]))) = k
	if k != 0 {
		goto R
	}
	ce = 29506208
	cf = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = cf & base.I32_rotl(int32(-2), a4)
	b = e
	i = p
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = k
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = k
	goto T
e:
	*(*int32)(unsafe.Add(a, uint32(b+T))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T | 1
	if b != a8 {
		s = T
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = T
	goto d
j:
	if U == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bh = bg << 2
	cp = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[61])))
	if cp == g {
		goto aa
	}
	cs = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if g == cs {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = l
ac:
	if l == 0 {
		goto e
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = U
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if at != 0 {
		goto ae
	}
af:
	au = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if au == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = l
	goto e
ag:
	l = 0
	goto j
E:
	ch = *(*int32)(unsafe.Add(a, _consts[63]))
	if ch == g {
		goto ah
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[58]))
	if a8 == g {
		goto ai
	}
	T = S&-8 + i
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(S) <= 255 {
		goto aj
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if x != g {
		goto ak
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ba != 0 {
		goto al
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bb == 0 {
		goto ag
	}
	bc = bb
	bd = g + 16
am:
	V = bd
	W = bc
	as = V
	y = W
q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if be != 0 {
		V = y + 20
		W = be
		as = V
		y = W
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bf != 0 {
		V = y + 16
		W = bf
		as = V
		y = W
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	l = y
	goto j
ah:
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	ci = 29506216
	cj = *(*int32)(unsafe.Add(a, _consts[64]))
	a6 = cj + i
	*(*int32)(unsafe.Add(a, _consts[64])) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6 | 1
	ck = *(*int32)(unsafe.Add(a, _consts[58]))
	if b != ck {
		goto g
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = a7
	*(*int32)(unsafe.Add(a, _consts[58])) = a7
	goto d
ai:
	*(*int32)(unsafe.Add(a, _consts[58])) = b
	cl = 29506212
	cm = *(*int32)(unsafe.Add(a, _consts[59]))
	ag = cm + i
	*(*int32)(unsafe.Add(a, _consts[59])) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag | 1
	*(*int32)(unsafe.Add(a, uint32(b+ag))) = ag
	goto d
aj:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ar != x {
		*(*int32)(unsafe.Add(a, uint32(x)+8)) = ar
		*(*int32)(unsafe.Add(a, uint32(ar)+12)) = x
		goto e
	}
	cn = 29506204
	co = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = co & base.I32_rotl(int32(-2), int32(uint32(S)>>3))
	goto e
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a9
	l = x
	goto j
al:
	bc = ba
	bd = g + 20
	goto am
aa:
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[61]))) = l
	if l != 0 {
		goto ad
	}
	cq = 29506208
	cr = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = cr & base.I32_rotl(int32(-2), bg)
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = l
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = l
	goto af
G:
	av = s & 248
	bi = av + 29506244
	bj = *(*int32)(unsafe.Add(a, _consts[62]))
	bk = int32(1) << (uint(int32(uint32(s)>>3)) % 32)
	if bj&bk == 0 {
		goto an
	}
	ct = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[65])))
	aw = ct
ao:
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[65]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	goto d
an:
	*(*int32)(unsafe.Add(a, _consts[62])) = int32(int64(bk) | int64(bj))
	aw = bi
	goto ao
H:
	bl = base.I32_clz(int32(uint32(s) >> 8))
	bm = 1
	I = int32(uint32(s)>>(uint(38-bl)%32))&bm | bl<<(uint(bm)%32) ^ 62
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[61]))) = b
	*(*int32)(unsafe.Add(a, _consts[60])) = int32(int64(bn) | int64(bo))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax + 29506508
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto d
K:
	bp = 25 - int32(uint32(I)>>1)
	goto L
N:
	bs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	goto g
h:
	goto b
c:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa&2 == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa & -2
	*(*int32)(unsafe.Add(a, uint32(c+j))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j | 1
	t = j
aq:
	if uint32(t) <= 255 {
		goto ar
	}
	if uint32(t) <= 16777215 {
		goto as
	}
	K = 31
at:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aM = K << 2
	bX = *(*int32)(unsafe.Add(a, _consts[60]))
	bY = int32(1) << (uint(K) % 32)
	if bX&bY == 0 {
		goto au
	}
	if K != 31 {
		goto av
	}
	bZ = 0
aw:
	cR = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[61])))
	F = cR
	aN = t << (uint(bZ) % 32)
ax:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cS&-8 == t {
		goto ay
	}
	b0 = F + int32(uint32(aN)>>29)&4
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	if b1 != 0 {
		F = b1
		aN = aN << 1
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b0+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto b
k:
	if X == 0 {
		c = f
		j = q
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bF = bE << 2
	cA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[61])))
	if cA == f {
		goto az
	}
	cD = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if f == cD {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = n
aB:
	if n == 0 {
		c = f
		j = q
		goto c
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = X
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aE != 0 {
		goto aD
	}
aE:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aF == 0 {
		c = f
		j = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = n
	c = f
	j = q
	goto c
aF:
	n = 0
	goto k
aG:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = B
	c = f
	j = q
	goto c
B:
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(ai) <= 255 {
		goto aH
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if f != B {
		goto aI
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bw != 0 {
		goto aJ
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bx == 0 {
		goto aF
	}
	by = bx
	bz = f + 16
aK:
	Y = bz
	Z = by
	aD = Y
	C = Z
r:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if bA != 0 {
		Y = C + 20
		Z = bA
		aD = Y
		C = Z
		goto r
	}
	bB = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bB != 0 {
		Y = C + 16
		Z = bB
		aD = Y
		C = Z
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	n = C
	goto k
aH:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if B != aC {
		goto aG
	}
	cy = 29506204
	cz = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = cz & base.I32_rotl(int32(-2), int32(uint32(ai)>>3))
	c = f
	j = q
	goto c
aI:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bv
	n = B
	goto k
aJ:
	by = bw
	bz = f + 20
	goto aK
az:
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[61]))) = n
	if n != 0 {
		goto aC
	}
	cB = 29506208
	cC = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = cC & base.I32_rotl(int32(-2), bE)
	c = f
	j = q
	goto c
aA:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = n
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+24)) = n
	goto aE
f:
	*(*int32)(unsafe.Add(a, uint32(c+ab))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab | 1
	if c != bI {
		t = ab
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = ab
	goto b
l:
	if ac == 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bR = bQ << 2
	cM = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[61])))
	if cM == h {
		goto aL
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if h == cP {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = o
aN:
	if o == 0 {
		goto f
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ac
	aI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aI != 0 {
		goto aP
	}
aQ:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aJ == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = o
	goto f
aR:
	o = 0
	goto l
ap:
	cE = *(*int32)(unsafe.Add(a, _consts[63]))
	if cE == h {
		goto aS
	}
	bI = *(*int32)(unsafe.Add(a, _consts[58]))
	if bI == h {
		goto aT
	}
	ab = aa&-8 + j
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(aa) <= 255 {
		goto aU
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if D != h {
		goto aV
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bK != 0 {
		goto aW
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bL == 0 {
		goto aR
	}
	bM = bL
	bN = h + 16
aX:
	ad = bN
	ae = bM
	aH = ad
	E = ae
s:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if bO != 0 {
		ad = E + 20
		ae = bO
		aH = ad
		E = ae
		goto s
	}
	bP = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if bP != 0 {
		ad = E + 16
		ae = bP
		aH = ad
		E = ae
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	o = E
	goto l
aS:
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	cF = 29506216
	cG = *(*int32)(unsafe.Add(a, _consts[64]))
	bG = cG + j
	*(*int32)(unsafe.Add(a, _consts[64])) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bG | 1
	cH = *(*int32)(unsafe.Add(a, _consts[58]))
	if c != cH {
		goto h
	}
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = bH
	*(*int32)(unsafe.Add(a, _consts[58])) = bH
	goto b
aT:
	*(*int32)(unsafe.Add(a, _consts[58])) = c
	cI = 29506212
	cJ = *(*int32)(unsafe.Add(a, _consts[59]))
	aj = cJ + j
	*(*int32)(unsafe.Add(a, _consts[59])) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj | 1
	*(*int32)(unsafe.Add(a, uint32(c+aj))) = aj
	goto b
aU:
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aG != D {
		*(*int32)(unsafe.Add(a, uint32(D)+8)) = aG
		*(*int32)(unsafe.Add(a, uint32(aG)+12)) = D
		goto f
	}
	cK = 29506204
	cL = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = cL & base.I32_rotl(int32(-2), int32(uint32(aa)>>3))
	goto f
aV:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bJ
	o = D
	goto l
aW:
	bM = bK
	bN = h + 20
	goto aX
aL:
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[61]))) = o
	if o != 0 {
		goto aO
	}
	cN = 29506208
	cO = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = cO & base.I32_rotl(int32(-2), bQ)
	goto f
aM:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = o
	goto aN
aP:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+24)) = o
	goto aQ
ar:
	aK = t & 248
	bS = aK + 29506244
	bT = *(*int32)(unsafe.Add(a, _consts[62]))
	bU = int32(1) << (uint(int32(uint32(t)>>3)) % 32)
	if bT&bU == 0 {
		goto aY
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[65])))
	aL = cQ
aZ:
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[65]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	goto b
aY:
	*(*int32)(unsafe.Add(a, _consts[62])) = int32(int64(bU) | int64(bT))
	aL = bS
	goto aZ
as:
	bV = base.I32_clz(int32(uint32(t) >> 8))
	bW = 1
	K = int32(uint32(t)>>(uint(38-bV)%32))&bW | bV<<(uint(bW)%32) ^ 62
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[61]))) = c
	*(*int32)(unsafe.Add(a, _consts[60])) = int32(int64(bX) | int64(bY))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM + 29506508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto b
av:
	bZ = 25 - int32(uint32(K)>>1)
	goto aw
ay:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b2
	goto h
C:
	b3 = 0
	goto D
}
func Fn5075(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, E, F, i, j, d, k, l, G, c, n, H, I, o, J, K int32
	var L, N, O, e, p, P, q, Q, R, r, S, s, f, t, T, U int32
	var V, u, W, X, v, Y, Z, w, aa, ab, x, ac, ad, y, ae, af int32
	var z, ag, A, g, B, ah, ai, aj, ak, C, al, am, D, an, ao, ap int32
	var aq int32
	if l0 != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto d
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto h
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x != 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y != 0 {
		goto n
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z != 0 {
		goto p
	}
q:
	ap = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[ap].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
d:
	E = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < j {
		goto r
	}
	q = i
s:
	Q = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto g
r:
	d = 0
	k = j
	l = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(G+d)))
	if c != 0 {
		goto u
	}
	e = k
v:
	p = l + 1
	if p < e {
		d = d + 4
		k = e
		l = p
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = P
	goto s
u:
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if n != 0 {
		goto w
	}
x:
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if o != 0 {
		goto y
	}
z:
	L = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = O
	goto v
w:
	H = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto x
y:
	J = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto z
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < S {
		goto A
	}
	v = r
B:
	Y = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto i
A:
	s = 0
	f = s
	t = s
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T+f)))
	m.StepsLeft = b - 1
	Fn5066(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = t + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u < W {
		f = f + 4
		t = u
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = X
	goto B
j:
	aa = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto k
l:
	ac = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto m
n:
	ae = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto o
p:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if 0 < ag {
		goto D
	}
	D = z
E:
	an = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto q
D:
	A = 0
	g = A
	B = A
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+g)))
	aj = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[aj].(func(*base.Module, int32))(m, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	C = B + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C < al {
		g = g + 4
		B = C
		goto F
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = am
	goto E
}
func Fn5159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var p, h, k, i, b, q, r, d, l, s, t, u, v, w, x, e int32
	var n, y, j, c, z, A, f, o, B, C int32
	p = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if l0 == p {
		d = p
		goto a
	}
	i = 1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = 255
	if base.B2i32(uint32((b-48)&q) < 10)|base.B2i32(uint32((b&223-65)&q) < 26)|(base.B2i32(b == 95)|base.B2i32(uint32(b-45) < 2))|base.B2i32(b == 126) != 0 {
		d = i
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r&1 != 0 {
		goto k
	}
	if r&4 == 0 {
		goto g
	}
	if base.I32_extend8_s(b) < 33 {
		d = i
		goto a
	}
	switch b - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		d = i
		goto a
	default:
	}
g:
	d = 0
a:
	if d != 0 {
		goto c
	}
	l = k - 33
	if 31 < uint32(l) {
		goto d
	}
	if int32(1)<<(uint(l)%32)&-1778380823 != 0 {
		goto c
	}
	if l != 4 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if uint32((s-48)&255) < 10 {
		goto h
	}
	switch s - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto h
	default:
	}
d:
	m.StepsLeft = g
	return l3 ^ 1
c:
	u = l2 & 255
	if k == u {
		goto d
	}
	v = h
	w = k
l:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if w == 37 {
		goto m
	}
	x = 1
n:
	e = v + x
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	y = 0
	if l0 == y {
		f = y
		goto b
	}
	j = 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	z = 255
	if base.B2i32(uint32((c-48)&z) < 10)|base.B2i32(uint32((c&223-65)&z) < 26)|(base.B2i32(c == 95)|base.B2i32(uint32(c-45) < 2))|base.B2i32(c == 126) != 0 {
		f = j
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A&1 != 0 {
		goto o
	}
	if A&4 == 0 {
		goto i
	}
	if base.I32_extend8_s(c) < 33 {
		f = j
		goto b
	}
	switch c - 34 {
	case 0, 26, 28, 58, 60, 62, 89, 90, 91, 93:
		f = j
		goto b
	default:
	}
i:
	f = 0
b:
	if f != 0 {
		goto e
	}
	o = n - 33
	if 31 < uint32(o) {
		goto f
	}
	if int32(1)<<(uint(o)%32)&-1778380823 != 0 {
		goto e
	}
	if o != 4 {
		goto f
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((B-48)&255) < 10 {
		goto j
	}
	switch B - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto j
	default:
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	m.StepsLeft = g
	return 0
k:
	switch b - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		d = i
		goto a
	default:
		goto g
	}
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if uint32((t-48)&255) < 10 {
		goto c
	}
	switch t - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto c
	default:
		goto d
	}
m:
	x = 3
	goto n
e:
	if u != n {
		v = e
		w = n
		goto l
	}
	goto f
o:
	switch c - 91 {
	case 0, 1, 2, 3, 5, 32, 33, 34:
		f = j
		goto b
	default:
		goto i
	}
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32((C-48)&255) < 10 {
		goto e
	}
	switch C - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto e
	default:
		goto f
	}
}
func Fn5222(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aW, aX, X, s, t, Y, aY, Z, c, aZ, a0, aa, ab, a1, a2, ac int32
	var u, v, ad, a3, ae, d, af, w, x, ag, a4, ah, e, a5, ai, y int32
	var z, aj, a6, ak, f, al, A, B, am, a7, an, g, ao, C, D, ap int32
	var a8, aq, h, ar, E, F, as, a9, at, i, au, G, H, av, ba, aw int32
	var j, ax, I, J, ay, bb, az, k, bc, bd, aA, aB, be, bf, aC, K int32
	var L, aD, bg, aE, l, aF, N, O, aG, bh, aH, n, aI, P, Q, aJ int32
	var bi, aK, o, bj, bk, aL, p, aM, bl, R, aN, S, T, aO, bm, aP int32
	var q, bn, U, aQ, V, W, aR, bo, aS, r, aT, bp, bq, aU, aV, br int32
	var bs int32
	aW = *(*int32)(unsafe.Add(b, uint32(l0)+360))
	if aW&67117056 != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(b, _consts[67]))
	if aX == 0 {
		goto a
	}
	X = 8509412
	if l1 == X {
		goto t
	}
	if l1 == 0 {
		goto u
	}
	s = l1
	t = X
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if Y != aY {
		goto w
	}
	Z = 1
	if Y != 0 {
		s = s + Z
		t = t + Z
		goto v
	}
	c = 1
d:
	if c != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(l0)+188))
	if 0 < aZ {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5225(m, l0, 8509412)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aa == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(b, uint32(aa)+56))
	if ab == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[ab].(func(*base.Module, int32, int32, int32))(m, a1, 8509412, 0)
	b = m.M
	a = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
e:
	ac = 8396716
	if l1 == ac {
		goto x
	}
	if l1 == 0 {
		goto y
	}
	u = l1
	v = ac
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	a3 = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if ad != a3 {
		goto A
	}
	ae = 1
	if ad != 0 {
		u = u + ae
		v = v + ae
		goto z
	}
	d = 1
f:
	if d != 0 {
		goto a
	}
	af = 8602613
	if l1 == af {
		goto B
	}
	if l1 == 0 {
		goto C
	}
	w = l1
	x = af
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if ag != a4 {
		goto E
	}
	ah = 1
	if ag != 0 {
		w = w + ah
		x = x + ah
		goto D
	}
	e = 1
g:
	if e != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(b, uint32(l0)+188))
	if 1 < a5 {
		goto s
	}
	ai = 8410533
	if l1 == ai {
		goto F
	}
	if l1 == 0 {
		goto G
	}
	y = l1
	z = ai
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aj != a6 {
		goto I
	}
	ak = 1
	if aj != 0 {
		y = y + ak
		z = z + ak
		goto H
	}
	f = 1
h:
	if f != 0 {
		goto c
	}
	al = 8554440
	if l1 == al {
		goto J
	}
	if l1 == 0 {
		goto K
	}
	A = l1
	B = al
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if am != a7 {
		goto M
	}
	an = 1
	if am != 0 {
		A = A + an
		B = B + an
		goto L
	}
	g = 1
i:
	if g != 0 {
		goto c
	}
	ao = 8609020
	if l1 == ao {
		goto N
	}
	if l1 == 0 {
		goto O
	}
	C = l1
	D = ao
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if ap != a8 {
		goto Q
	}
	aq = 1
	if ap != 0 {
		C = C + aq
		D = D + aq
		goto P
	}
	h = 1
j:
	if h != 0 {
		goto c
	}
	ar = 8514534
	if l1 == ar {
		goto R
	}
	if l1 == 0 {
		goto S
	}
	E = l1
	F = ar
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if as != a9 {
		goto U
	}
	at = 1
	if as != 0 {
		E = E + at
		F = F + at
		goto T
	}
	i = 1
k:
	if i != 0 {
		goto c
	}
	au = 8554524
	if l1 == au {
		goto V
	}
	if l1 == 0 {
		goto W
	}
	G = l1
	H = au
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if av != ba {
		goto Y
	}
	aw = 1
	if av != 0 {
		G = G + aw
		H = H + aw
		goto X
	}
	j = 1
l:
	if j != 0 {
		goto c
	}
	ax = 8543029
	if l1 == ax {
		goto Z
	}
	if l1 == 0 {
		goto aa
	}
	I = l1
	J = ax
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if ay != bb {
		goto ac
	}
	az = 1
	if ay != 0 {
		I = I + az
		J = J + az
		goto ab
	}
	k = 1
m:
	if k == 0 {
		goto s
	}
c:
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if 2 < bc {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5225(m, l0, 8602613)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aA == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(b, uint32(aA)+56))
	if aB == 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[aB].(func(*base.Module, int32, int32, int32))(m, be, 8602613, 0)
	b = m.M
	a = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
t:
	c = 1
	goto d
u:
	c = 0
	goto d
w:
	c = 0
	goto d
b:
	m.StepsLeft = a
	return
x:
	d = 1
	goto f
y:
	d = 0
	goto f
A:
	d = 0
	goto f
B:
	e = 1
	goto g
C:
	e = 0
	goto g
E:
	e = 0
	goto g
s:
	aC = 8449865
	if l1 == aC {
		goto ad
	}
	if l1 == 0 {
		goto ae
	}
	K = l1
	L = aC
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if aD != bg {
		goto ag
	}
	aE = 1
	if aD != 0 {
		K = K + aE
		L = L + aE
		goto af
	}
	l = 1
n:
	if l != 0 {
		goto a
	}
	aF = 8551950
	if l1 == aF {
		goto ah
	}
	if l1 == 0 {
		goto ai
	}
	N = l1
	O = aF
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aG != bh {
		goto ak
	}
	aH = 1
	if aG != 0 {
		N = N + aH
		O = O + aH
		goto aj
	}
	n = 1
o:
	if n != 0 {
		goto a
	}
	aI = 8422268
	if l1 == aI {
		goto al
	}
	if l1 == 0 {
		goto am
	}
	P = l1
	Q = aI
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if aJ != bi {
		goto ao
	}
	aK = 1
	if aJ != 0 {
		P = P + aK
		Q = Q + aK
		goto an
	}
	o = 1
p:
	if o != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if 9 < bj {
		goto a
	}
	bk = *(*int32)(unsafe.Add(b, uint32(l0)+188))
	if 0 < bk {
		goto ap
	}
aq:
	m.StepsLeft = a - 1
	Fn5225(m, l0, 8396716)
	b = m.M
	a = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(b, uint32(l0)))
	if aU == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(b, uint32(aU)+56))
	if aV == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	m.T0[aV].(func(*base.Module, int32, int32, int32))(m, br, 8396716, 0)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	goto a
F:
	f = 1
	goto h
G:
	f = 0
	goto h
I:
	f = 0
	goto h
J:
	g = 1
	goto i
K:
	g = 0
	goto i
M:
	g = 0
	goto i
N:
	h = 1
	goto j
O:
	h = 0
	goto j
Q:
	h = 0
	goto j
R:
	i = 1
	goto k
S:
	i = 0
	goto k
U:
	i = 0
	goto k
V:
	j = 1
	goto l
W:
	j = 0
	goto l
Y:
	j = 0
	goto l
Z:
	k = 1
	goto m
aa:
	k = 0
	goto m
ac:
	k = 0
	goto m
ad:
	l = 1
	goto n
ae:
	l = 0
	goto n
ag:
	l = 0
	goto n
ah:
	n = 1
	goto o
ai:
	n = 0
	goto o
ak:
	n = 0
	goto o
al:
	o = 1
	goto p
am:
	o = 0
	goto p
ao:
	o = 0
	goto p
ap:
	aL = 0
	p = aL
	aM = aL
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bl = *(*int32)(unsafe.Add(b, uint32(l0)+196))
	R = *(*int32)(unsafe.Add(b, uint32(bl+p)))
	aN = 8396716
	if R == aN {
		goto as
	}
	if R == 0 {
		goto at
	}
	S = R
	T = aN
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if aO != bm {
		goto av
	}
	aP = 1
	if aO != 0 {
		S = S + aP
		T = T + aP
		goto au
	}
	q = 1
q:
	if q != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(b, uint32(l0)+196))
	U = *(*int32)(unsafe.Add(b, uint32(bn+p)))
	aQ = 8602613
	if U == aQ {
		goto aw
	}
	if U == 0 {
		goto ax
	}
	V = U
	W = aQ
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if aR != bo {
		goto az
	}
	aS = 1
	if aR != 0 {
		V = V + aS
		W = W + aS
		goto ay
	}
	r = 1
r:
	if r != 0 {
		goto a
	}
	aT = aM + 1
	bp = *(*int32)(unsafe.Add(b, uint32(l0)+188))
	if aT < bp {
		p = p + 4
		aM = aT
		goto ar
	}
	goto aq
as:
	q = 1
	goto q
at:
	q = 0
	goto q
av:
	q = 0
	goto q
aw:
	r = 1
	goto r
ax:
	r = 0
	goto r
az:
	r = 0
	goto r
}
func Fn5249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var s, G, f, t, a, c, g, d, h, H, I, u, v, w, J, K int32
	var L, x, y, z, k, l, N, n, O, P, Q, A, i, j, B, o int32
	var p, q, C, r, D, E, F int32
	s = *(*int32)(unsafe.Add(b, uint32(l4)))
	if s < 2 {
		p = l1
		q = l3
		goto d
	}
	G = *(*int32)(unsafe.Add(b, uint32(l2)))
	f = l1 + G
	t = l3 + s&-2
	a = l1
	c = l3
e:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	h = g | d<<8
	if uint32(h) <= 127 {
		goto f
	}
	if uint32(d) <= 7 {
		goto g
	}
	if d&248 != 216 {
		goto h
	}
	x = -2
	if d&220 != 216 {
		r = x
		goto b
	}
	if t-c < 4 {
		p = a
		q = c
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if y&252 != 220 {
		r = x
		goto b
	}
	if f-a < 4 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	k = 63
	l = 128
	N = z&k | l
	*(*uint8)(unsafe.Add(b, uint32(a)+3)) = uint8(N)
	n = z | y<<8 + h<<10 - 56613888
	O = int32(uint32(n)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(O)
	P = int32(uint32(n)>>6)&k | l
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(P)
	Q = int32(uint32(n)>>12)&k | l
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(Q)
	A = 4
	i = A
	j = A
c:
	B = a + i
	o = c + j
	if uint32(o) < uint32(t) {
		a = B
		c = o
		goto e
	}
	p = B
	q = o
d:
	C = p - l1
	D = C
	E = q
	F = C
i:
	*(*int32)(unsafe.Add(b, uint32(l2))) = D
	*(*int32)(unsafe.Add(b, uint32(l4))) = E - l3
	m.StepsLeft = e
	return F
b:
	D = a - l1
	E = c
	F = r
	goto i
a:
	r = -3
	goto b
f:
	if uint32(f) <= uint32(a) {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(g)
	i = 1
	j = 2
	goto c
g:
	if f-a < 2 {
		goto a
	}
	H = g&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(H)
	I = int32(uint32(h)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(I)
	u = 2
	i = u
	j = u
	goto c
h:
	if f-a < 3 {
		goto a
	}
	v = 63
	w = 128
	J = g&v | w
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(J)
	K = int32(uint32(d)>>4) | 224
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(K)
	L = int32(uint32(h)>>6)&v | w
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(L)
	i = 3
	j = 2
	goto c
}
func Fn5251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	e := m.StepsLeft
	b := m.M
	var s, G, f, t, a, c, g, d, h, H, I, u, v, w, J, K int32
	var L, x, y, z, k, l, N, n, O, P, Q, A, i, j, B, o int32
	var p, q, C, r, D, E, F int32
	s = *(*int32)(unsafe.Add(b, uint32(l4)))
	if s < 2 {
		p = l1
		q = l3
		goto d
	}
	G = *(*int32)(unsafe.Add(b, uint32(l2)))
	f = l1 + G
	t = l3 + s&-2
	a = l1
	c = l3
e:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	h = g | d<<8
	if uint32(h) <= 127 {
		goto f
	}
	if uint32(d) <= 7 {
		goto g
	}
	if d&248 != 216 {
		goto h
	}
	x = -2
	if d&220 != 216 {
		r = x
		goto b
	}
	if t-c < 4 {
		p = a
		q = c
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if y&252 != 220 {
		r = x
		goto b
	}
	if f-a < 4 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	k = 63
	l = 128
	N = z&k | l
	*(*uint8)(unsafe.Add(b, uint32(a)+3)) = uint8(N)
	n = z | y<<8 + h<<10 - 56613888
	O = int32(uint32(n)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(O)
	P = int32(uint32(n)>>6)&k | l
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(P)
	Q = int32(uint32(n)>>12)&k | l
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(Q)
	A = 4
	i = A
	j = A
c:
	B = a + i
	o = c + j
	if uint32(o) < uint32(t) {
		a = B
		c = o
		goto e
	}
	p = B
	q = o
d:
	C = p - l1
	D = C
	E = q
	F = C
i:
	*(*int32)(unsafe.Add(b, uint32(l2))) = D
	*(*int32)(unsafe.Add(b, uint32(l4))) = E - l3
	m.StepsLeft = e
	return F
b:
	D = a - l1
	E = c
	F = r
	goto i
a:
	r = -3
	goto b
f:
	if uint32(f) <= uint32(a) {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(g)
	i = 1
	j = 2
	goto c
g:
	if f-a < 2 {
		goto a
	}
	H = g&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(H)
	I = int32(uint32(h)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(I)
	u = 2
	i = u
	j = u
	goto c
h:
	if f-a < 3 {
		goto a
	}
	v = 63
	w = 128
	J = g&v | w
	*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(J)
	K = int32(uint32(d)>>4) | 224
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(K)
	L = int32(uint32(h)>>6)&v | w
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(L)
	i = 3
	j = 2
	goto c
}
func Fn5257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, S, e, j, r, T, s, t, f, c, d, U, u, V, h, v int32
	var w, x, y, k, z, W, l, A, B, C, X, D, E, Y, Z, aa int32
	var n, i, ab, F, G, ac, H, I, J, o, p, q, K, L, N, O int32
	var P, Q, R int32
	_, _, _ = U, V, Y
	g = 0
	S = m.G0
	e = S - 48
	m.G0 = e
	if base.B2i32(l4 == g)|(base.B2i32(l1 == g)|base.B2i32(l2 == g)) == g {
		goto d
	}
	R = -1
e:
	m.G0 = e + 48
	m.StepsLeft = a
	return R
d:
	if l3 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(l4)))
	if r <= 0 {
		p = l3
		q = l1
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(l2)))
	s = l1 + T
	t = l3 + r
	f = l3
	c = l1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	if 0 <= d {
		goto h
	}
	U = base.B2i32(uint32(d) < 4294967280)
	if uint32(d) < 4294967280 {
		goto i
	}
	u = 4
j:
	V = base.B2i32(uint32(d) < 4294967264)
	if uint32(d) < 4294967264 {
		goto k
	}
	h = u
l:
	if t-f < h {
		p = f
		q = c
		goto a
	}
	if uint32(d) < 4294967280 {
		goto m
	}
	v = 7
n:
	if uint32(d) < 4294967264 {
		goto o
	}
	w = v
p:
	x = 1
	y = (h - x) & 3
	k = f + x
	z = d & 255 & w
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	l = W&63 | z<<6
	A = 1
	B = y - A
	if B != 0 {
		y = B
		k = k + A
		z = l
		goto q
	}
	*(*int32)(unsafe.Add(b, uint32(e)+44)) = l
	m.StepsLeft = a - 1
	C = Fn10573(m, e+44, 10416752, 253, 12, 2857)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if C == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(b, uint32(C)+4))
	n = aa
s:
	m.StepsLeft = a - 1
	i = Fn10596(m, n)
	b = m.M
	a = m.StepsLeft
	if s-c < i+2 {
		goto c
	}
	ab = 38
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ab)
	F = c + 1
	if i != 0 {
		goto t
	}
u:
	G = i + F
	ac = 59
	*(*uint8)(unsafe.Add(b, uint32(G))) = uint8(ac)
	H = G
	I = h
v:
	J = H + 1
	o = f + I
	if uint32(o) < uint32(t) {
		f = o
		c = J
		goto g
	}
	p = o
	q = J
a:
	K = q - l1
	L = p
	N = K
	O = K
w:
	*(*int32)(unsafe.Add(b, uint32(l2))) = N
	P = O
	Q = L - l3
x:
	*(*int32)(unsafe.Add(b, uint32(l4))) = Q
	R = P
	goto e
f:
	j = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = j
	P = j
	Q = j
	goto x
c:
	L = f
	N = c - l1
	O = -3
	goto w
h:
	if uint32(s) <= uint32(c) {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(d)
	H = c
	I = 1
	goto v
i:
	u = 3
	goto j
k:
	h = 2
	goto l
m:
	v = 15
	goto n
o:
	w = 31
	goto p
b:
	m.StepsLeft = a
	return 0
r:
	*(*int32)(unsafe.Add(b, uint32(e))) = l
	D = 16
	E = e + D
	m.StepsLeft = a - 1
	Y = Fn10564(m, E, D, 8402267, e)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	n = E
	goto s
t:
	base.MemoryCopy(m, F, n, i)
	goto u
}
func Fn5269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, e, A, k, c, B, f, d, l, g, h, C, D, E, n, F int32
	var o, G, i, H, I, J, p, K, q, r, s, t, L, u, N, v int32
	var O, P, Q, w, R, S, T, x, y, j int32
	var U int64
	_, _ = G, P
	z = m.G0
	e = z - 16
	m.G0 = e
	m.StepsLeft = a - 1
	Fn6010(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = k
	if l0 == k {
		goto e
	}
	m.StepsLeft = a - 1
	c = Fn5264(m, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, _consts[68]))
	if 0 < f {
		goto g
	}
h:
	s = 1524
i:
	t = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if t != 0 {
		goto j
	}
k:
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u != 0 {
		goto l
	}
m:
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if v != 0 {
		goto n
	}
o:
	w = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if w != 0 {
		goto p
	}
q:
	S = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[S].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = 0
	y = s
r:
	*(*int32)(unsafe.Add(b, uint32(l2))) = x
	j = y
c:
	m.G0 = e + 16
	m.StepsLeft = a
	return j
a:
	m.StepsLeft = a
	return 0
e:
	j = 115
	goto c
f:
	j = 2
	goto c
d:
	x = c
	y = 0
	goto r
g:
	d = f<<4 + 12717456
	l = f + 1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(d)))
	if g == 2876 {
		goto t
	}
	if g == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	H = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(d+4)))
	m.StepsLeft = a - 1
	p = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = p
	if p != 0 {
		U = *(*int64)(unsafe.Add(b, uint32(d+8)))
		*(*int64)(unsafe.Add(b, uint32(c)+4)) = U
		goto d
	}
b:
	q = 1
	r = l - q
	if uint32(q) < uint32(r) {
		d = d - 16
		l = r
		goto s
	}
	goto h
t:
	m.StepsLeft = a - 1
	h = Fn5271(m, l0, 0, e+12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 1524 {
		goto b
	}
	if h == 0 {
		goto u
	}
	i = h
v:
	if i != 0 {
		s = i
		goto i
	}
	goto d
u:
	D = *(*int32)(unsafe.Add(b, uint32(e)+12))
	*(*int32)(unsafe.Add(b, _consts[39])) = 52
	E = *(*int32)(unsafe.Add(b, _consts[39]))
	n = E - 2
	if uint32(n) <= 73 {
		goto w
	}
	o = 1500
x:
	m.StepsLeft = a - 1
	G = Fn10426(m, D)
	b = m.M
	a = m.StepsLeft
	i = o
	goto v
w:
	F = *(*int32)(unsafe.Add(b, uint32(n<<2)+uint32(_consts[69])))
	o = F
	goto x
j:
	m.StepsLeft = a - 1
	Fn5126(m, t)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 0
	goto k
l:
	m.StepsLeft = a - 1
	Fn5245(m, u)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto m
n:
	O = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	P = m.T0[v].(func(*base.Module, int32) int32)(m, O)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = a - 1
	Fn5126(m, w)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	goto q
}
func Fn5380(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bu, c, bv, an, ao, h, bw, bx, C, d, by, bz, bA, bB, ap, bC int32
	var bD, bE, i, bF, aq, j, k, l, bG, n, bH, ar, as, at, au, av int32
	var aw, ax, D, E, ay, az, aA, aB, o, F, aC, aD, aE, aF, G, H int32
	var aG, aH, I, J, K, aI, aJ, L, N, O, aK, bI, bJ, bK, f, aL int32
	var p, q, r, bL, s, bM, aM, aN, aO, aP, aQ, aR, aS, P, Q, aT int32
	var aU, aV, aW, t, R, aX, aY, aZ, a0, S, T, a1, a2, U, V, W int32
	var a3, a4, X, Y, Z, a5, bN, bO, bP, g, aa, ab, bQ, u, v, w int32
	var bR, x, bS, a6, a7, a8, a9, ba, bb, bc, ac, ad, bd, be, bf, bg int32
	var y, ae, bh, bi, bj, bk, af, ag, bl, bm, ah, ai, aj, bn, bo, ak int32
	var al, am, bp, bT, bU, bV, z, e, bW, bX, bY, bq, br, A, bZ, b0 int32
	var b1, bs, bt, B, b2, b3 int32
	_, _, _ = bw, bZ, b2
	bu = m.G0
	c = bu - 48
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bv != 10 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if an == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	d = Fn5385(m, an, c+44)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	if d == 0 {
		goto l
	}
	if C == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)+44))
	if aq != 0 {
		goto m
	}
n:
	aL = *(*int32)(unsafe.Add(a, uint32(C)+48))
	if aL == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(aL)+40))
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r = 0
	bL = m.G0
	s = bL - 16
	m.G0 = s
	if base.B2i32(p == r)|base.B2i32(d == r) != 0 {
		g = r
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bM == 0 {
		g = r
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aN = base.I32_rotl(aM, int32(15))
	aO = aM ^ 15104
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aP != 0 {
		goto o
	}
	aV = aN
	aW = aO
p:
	t = aW * 9
	R = base.I32_rotl(aV+t, int32(7)) * 5
	if q == 0 {
		U = R
		V = t
		goto h
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aX == 0 {
		U = R
		V = t
		goto h
	}
	aY = aX
	aZ = R
	a0 = t
	S = q + 1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = (a0 + aY&255) * 9
	a1 = base.I32_rotl(T+aZ, int32(7)) * 5
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if a2 != 0 {
		aY = a2
		aZ = a1
		a0 = T
		S = S + 1
		goto q
	}
	U = a1
	V = T
h:
	W = 0
	a3 = V * 9
	a4 = 5
	X = base.I32_rotl(U+a3, int32(7)) * a4
	Y = X ^ a3 + base.I32_rotl(X, int32(14))
	Z = Y ^ X + base.I32_rotl(Y, int32(26))
	a5 = Z ^ Y + base.I32_rotl(Z, a4)
	m.StepsLeft = b - 1
	bN = Fn5107(m, p, d, q, W, a5^Z+base.I32_rotl(a5, int32(24)), s+12)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bO == W {
		g = W
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	g = bP
d:
	m.G0 = s + 16
	if g != 0 {
		e = g
		goto c
	}
g:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ab == aa {
		e = aa
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bQ != 14 {
		e = aa
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	v = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = 0
	bR = m.G0
	x = bR - 16
	m.G0 = x
	if base.B2i32(u == w)|base.B2i32(d == w) != 0 {
		z = w
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bS == 0 {
		z = w
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a7 = base.I32_rotl(a6, int32(15))
	a8 = a6 ^ 15104
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a9 != 0 {
		goto r
	}
	bf = a7
	bg = a8
s:
	y = bg * 9
	ae = base.I32_rotl(bf+y, int32(7)) * 5
	if v == 0 {
		ah = ae
		ai = y
		goto i
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bh == 0 {
		ah = ae
		ai = y
		goto i
	}
	bi = bh
	bj = ae
	bk = y
	af = v + 1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = (bk + bi&255) * 9
	bl = base.I32_rotl(ag+bj, int32(7)) * 5
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bm != 0 {
		bi = bm
		bj = bl
		bk = ag
		af = af + 1
		goto t
	}
	ah = bl
	ai = ag
i:
	aj = 0
	bn = ai * 9
	bo = 5
	ak = base.I32_rotl(ah+bn, int32(7)) * bo
	al = ak ^ bn + base.I32_rotl(ak, int32(14))
	am = al ^ ak + base.I32_rotl(al, int32(26))
	bp = am ^ al + base.I32_rotl(am, bo)
	m.StepsLeft = b - 1
	bT = Fn5107(m, u, d, v, aj, bp^am+base.I32_rotl(bp, int32(24)), x+12)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bU == aj {
		z = aj
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	z = bV
e:
	m.G0 = x + 16
	e = z
c:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bX = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[bX].(func(*base.Module, int32))(m, bW)
	a = m.M
	b = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if e == 0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if b1 != 1 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bs
	m.StepsLeft = b - 1
	b2 = Fn5330(m, l1, B, 510, 2, bs, bt, B, B, 8733371, c+32)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return
k:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	h = 0
	m.StepsLeft = b - 1
	bw = Fn5330(m, l1, h, 1, 2, ao, h, h, h, 8736585, c)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
l:
	if l1 != 0 {
		goto v
	}
	i = 0
	m.StepsLeft = b - 1
	Fn5484(m, i, i, i, 23, i)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	goto a
v:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if bz&2 != 0 {
		goto w
	}
	ap = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn5484(m, ap, bC, bD, 23, ap)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	goto a
w:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6013(m, bA)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	goto a
m:
	j = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	l = 0
	bG = m.G0
	n = bG - 16
	m.G0 = n
	if base.B2i32(j == l)|base.B2i32(d == l) != 0 {
		f = l
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bH == 0 {
		f = l
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	as = base.I32_rotl(ar, int32(15))
	at = ar ^ 15104
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if au != 0 {
		goto x
	}
	aA = as
	aB = at
y:
	o = aB * 9
	F = base.I32_rotl(aA+o, int32(7)) * 5
	if k == 0 {
		I = F
		J = o
		goto j
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aC == 0 {
		I = F
		J = o
		goto j
	}
	aD = aC
	aE = F
	aF = o
	G = k + 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = (aF + aD&255) * 9
	aG = base.I32_rotl(H+aE, int32(7)) * 5
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aH != 0 {
		aD = aH
		aE = aG
		aF = H
		G = G + 1
		goto z
	}
	I = aG
	J = H
j:
	K = 0
	aI = J * 9
	aJ = 5
	L = base.I32_rotl(I+aI, int32(7)) * aJ
	N = L ^ aI + base.I32_rotl(L, int32(14))
	O = N ^ L + base.I32_rotl(N, int32(26))
	aK = O ^ N + base.I32_rotl(O, aJ)
	m.StepsLeft = b - 1
	bI = Fn5107(m, j, d, k, K, aK^O+base.I32_rotl(aK, int32(24)), n+12)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bJ == K {
		f = K
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	f = bK
f:
	m.G0 = n + 16
	if f != 0 {
		e = f
		goto c
	}
	goto n
x:
	av = au
	aw = as
	ax = at
	D = d + 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = (ax + av&255) * 9
	ay = base.I32_rotl(E+aw, int32(7)) * 5
	az = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if az != 0 {
		av = az
		aw = ay
		ax = E
		D = D + 1
		goto A
	}
	aA = ay
	aB = E
	goto y
o:
	aQ = aP
	aR = aN
	aS = aO
	P = d + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = (aS + aQ&255) * 9
	aT = base.I32_rotl(Q+aR, int32(7)) * 5
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aU != 0 {
		aQ = aU
		aR = aT
		aS = Q
		P = P + 1
		goto B
	}
	aV = aT
	aW = Q
	goto p
r:
	ba = a9
	bb = a7
	bc = a8
	ac = d + 1
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = (bc + ba&255) * 9
	bd = base.I32_rotl(ad+bb, int32(7)) * 5
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if be != 0 {
		ba = be
		bb = bd
		bc = ad
		ac = ac + 1
		goto C
	}
	bf = bd
	bg = ad
	goto s
u:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bq
	m.StepsLeft = b - 1
	bZ = Fn5330(m, l1, A, 534, 2, bq, br, A, A, 8733066, c+16)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, o, s, t, c, u, p, v, w, x, y, l, z, q, A int32
	var d, B, r, C, D, E, F, G, H, h, i, j, I, J, k int32
	var f, g int64
	e = 0
	if l2 == e {
		k = e
		goto b
	}
	if l0 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if n == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn5506(m, n, l2, -1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if o == 0 {
		k = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	c = m.T0[t].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		k = e
		goto b
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	if l3 == p {
		goto e
	}
	m.StepsLeft = b - 1
	v = Fn5403(m, l0, c, l3, -1)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto e
	}
	h = c
	i = 12486676
	j = e
c:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = j
b:
	m.StepsLeft = b
	return k
d:
	m.StepsLeft = b - 1
	l = Fn5022(m, l2)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l == 0 {
		k = e
		goto b
	}
	q = 12486676
	A = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	d = m.T0[A].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		h = l
		i = q
		j = e
		goto c
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	if l3 == r {
		goto f
	}
	m.StepsLeft = b - 1
	C = Fn5403(m, l0, d, l3, -1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 <= C {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		h = l
		i = q
		j = e
		goto c
	}
a:
	m.StepsLeft = b
	return 0
e:
	x = *(*int32)(unsafe.Add(a, _consts[71]))
	if x == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, _consts[72]))
	if y == 0 {
		goto h
	}
	h = c
	i = 12717928
	j = c
	goto c
g:
	m.StepsLeft = b
	return c
h:
	m.StepsLeft = b
	return c
f:
	G = *(*int32)(unsafe.Add(a, _consts[71]))
	if G == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, _consts[72]))
	if H == 0 {
		goto j
	}
	h = d
	i = 12717928
	j = d
	goto c
i:
	m.StepsLeft = b
	return d
j:
	m.StepsLeft = b
	return d
}
func Fn5746(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, l, n, x, y, z, d, A, o, B, p, C, D, E, c int32
	var q, F, r, g, s, G, h, H, I, J, i, K, L, j, N, t int32
	var O, u, v, P, w, Q, R, S int32
	var f, T, U, V int64
	k = 0
	if l1 == k {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l <= 0 {
		goto b
	}
	n = l - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x+n<<2)))
	c = y
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	U = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = V
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r <= 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g == 0 {
		goto h
	}
	if r <= q {
		j = g
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, _consts[73]))
	m.StepsLeft = b - 1
	i = m.T0[J].(func(*base.Module, int32, int32) int32)(m, g, I<<2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i == 0 {
		u = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	j = i
d:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = N << 2
	if t == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	base.MemoryCopy(m, j, O, t)
c:
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b
	return 0
b:
	z = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	d = m.T0[z].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	c = d
	goto g
a:
	m.StepsLeft = b
	return 0
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto j
	}
	p = k
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, o, p, D, 19, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = B
	goto k
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto l
	}
	w = u
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Q + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, v, w, R, 19, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b
	return c
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	G = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	h = m.T0[G].(func(*base.Module, int32) int32)(m, s<<2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	if h != 0 {
		j = h
		goto d
	}
	u = 0
	goto e
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = P
	goto m
}
func Fn5824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, c, S, T, U, V, W, n, X, w, Y, x, g, Z, aa, ab int32
	var h, ac, y, o, i, ad, z, A, p, B, q, C, D, r, s, e int32
	var ae, j, af, ag, E, ah, ai, f, aj, ak, al, am, an, ao, F, ap int32
	var aq, ar, G, H, as, at, au, t, k, I, av, aw, ax, ay, J, az int32
	var K, u, aA, aB, aC, aD, aE, L, aF, aG, aH, N, aI, aJ, aK, O int32
	var aL, aM, aN, v, l, aO, aP, aQ, aR, aS, aT, P, aU, Q, d int32
	R = m.G0
	c = R - 16
	m.G0 = c
	if l0 == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if S != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	T = Fn5022(m, 8723703)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn5036(m, T, 8403081)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn5036(m, V, 8756649)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = -1
	Y = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch Y - 1 {
	case 0:
		goto n
	case 1:
		x = 1818
		goto g
	default:
	}
o:
	if n == 0 {
		d = w
		goto b
	}
	aa = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[aa].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = w
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
f:
	if l3 == 0 {
		goto p
	}
	h = l3
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	y = ac - 9
	if base.B2i32(23 < uint32(y))|base.B2i32(int32(1)<<(uint(y)%32)&8388627 == 0) != 0 {
		goto r
	}
	h = h + 1
	goto q
a:
	m.StepsLeft = a
	return 0
g:
	g = 0
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, x, g, g, n, 8490484, g, g, g)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto o
n:
	x = 3069
	goto g
h:
	if s != 0 {
		d = s
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	m.StepsLeft = a - 1
	e = Fn5383(m, l3, c+12)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j != 0 {
		goto s
	}
	L = 0
	if l1 == L {
		goto t
	}
	if l3 == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	aG = Fn5025(m, L, aF)
	b = m.M
	a = m.StepsLeft
	if aG != 0 {
		goto v
	}
w:
	aI = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	m.StepsLeft = a - 1
	aJ = Fn5119(m, aI)
	b = m.M
	a = m.StepsLeft
	if aJ < 2 {
		goto x
	}
	aK = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	m.StepsLeft = a - 1
	O = Fn5112(m, aK, 8708092)
	b = m.M
	a = m.StepsLeft
	if O == 0 {
		v = 0
		goto i
	}
	aL = *(*int32)(unsafe.Add(b, uint32(O)+52))
	aM = *(*int32)(unsafe.Add(b, uint32(aL)+44))
	m.StepsLeft = a - 1
	aN = Fn5112(m, aM, l3)
	b = m.M
	a = m.StepsLeft
	v = aN
i:
	l = v
c:
	if l == 0 {
		goto j
	}
	if l5 != 0 {
		goto y
	}
	d = 0
	goto b
p:
	s = -1
	goto h
r:
	o = 1
	m.StepsLeft = a - 1
	i = Fn6067(m, h, -1, o)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(i == 0)|base.B2i32(h == i) != 0 {
		r = o
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ad == 58 {
		goto z
	}
	B = i
A:
	q = B
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	D = C - 9
	if base.B2i32(23 < uint32(D))|base.B2i32(int32(1)<<(uint(D)%32)&8388627 == 0) != 0 {
		goto C
	}
	q = q + 1
	goto B
d:
	s = r
	goto h
z:
	z = 1
	A = i + z
	m.StepsLeft = a - 1
	p = Fn6067(m, A, -1, z)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(p == 0)|base.B2i32(A == p) != 0 {
		r = o
		goto d
	}
	B = p
	goto A
C:
	r = base.B2i32(C&255 != 0)
	goto d
y:
	m.StepsLeft = a - 1
	aS = Fn5022(m, l3)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn5985(m, aS, 0)
	b = m.M
	a = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = P
	if P != 0 {
		goto D
	}
	Q = -1
E:
	d = Q
	goto b
j:
	d = 1
	goto b
k:
	aQ = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[aQ].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto j
F:
	aO = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[aO].(func(*base.Module, int32))(m, j)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto k
s:
	if l0 != 0 {
		goto G
	}
	if l2 == 0 {
		goto F
	}
	m.StepsLeft = a - 1
	E = Fn5465(m, l2, j)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if E == 0 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(b, uint32(E)+8))
	f = ai
I:
	if f != 0 {
		goto J
	}
H:
	aj = *(*int32)(unsafe.Add(b, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[ak].(func(*base.Module, int32))(m, aj)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto k
J:
	if l1 == 0 {
		goto K
	}
	if e == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	an = Fn5025(m, f, am)
	b = m.M
	a = m.StepsLeft
	if an != 0 {
		goto M
	}
N:
	ap = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	m.StepsLeft = a - 1
	aq = Fn5119(m, ap)
	b = m.M
	a = m.StepsLeft
	if aq < 2 {
		goto O
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if f != 0 {
		goto P
	}
	G = 8708092
Q:
	m.StepsLeft = a - 1
	H = Fn5112(m, ar, G)
	b = m.M
	a = m.StepsLeft
	if H == 0 {
		t = 0
		goto l
	}
	as = *(*int32)(unsafe.Add(b, uint32(H)+52))
	at = *(*int32)(unsafe.Add(b, uint32(as)+44))
	m.StepsLeft = a - 1
	au = Fn5112(m, at, e)
	b = m.M
	a = m.StepsLeft
	t = au
l:
	k = t
e:
	if k == 0 {
		u = 1
		goto m
	}
	I = 0
	if l5 == I {
		u = I
		goto m
	}
	m.StepsLeft = a - 1
	av = Fn5022(m, e)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ax = Fn5022(m, f)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn5985(m, av, ax)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = J
	if J != 0 {
		goto R
	}
	K = -1
S:
	u = K
m:
	aA = *(*int32)(unsafe.Add(b, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[aB].(func(*base.Module, int32))(m, aA)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[aD].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = u
	goto b
G:
	m.StepsLeft = a - 1
	af = Fn5825(m, l0, j)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = af
	goto I
K:
	k = 0
	goto e
L:
	k = 0
	goto e
M:
	ao = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	m.StepsLeft = a - 1
	F = Fn5112(m, ao, e)
	b = m.M
	a = m.StepsLeft
	if F != 0 {
		t = F
		goto l
	}
	goto N
O:
	k = 0
	goto e
P:
	G = f
	goto Q
R:
	K = 0
	goto S
t:
	l = 0
	goto c
u:
	l = 0
	goto c
v:
	aH = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	m.StepsLeft = a - 1
	N = Fn5112(m, aH, l3)
	b = m.M
	a = m.StepsLeft
	if N != 0 {
		v = N
		goto i
	}
	goto w
x:
	l = 0
	goto c
D:
	Q = 0
	goto E
}
func Fn5841(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, d, A, p, i, j, B, q, C, D, E, g, r, F, G int32
	var H, I, J, K, L, N, O, P, s, Q, t, R, k, l, S, u int32
	var T, U, V, W, X, Y, v, Z, w, aa, n, o, ab, x, ac, ad int32
	var e, f, ae, af int32
	var y, z int64
	_, _ = L, V
	h = m.G0
	c = h + -64
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn5441(m, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 1
	m.StepsLeft = b - 1
	i = Fn10729(m, d, p, p)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto d
	}
	if i <= 0 {
		e = d
		f = i
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn5983(m, 23)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	m.StepsLeft = b - 1
	Fn5832(m, h+-4, l0, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	v = Fn5036(m, Y, 8706575)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = v
	m.StepsLeft = b - 1
	w = Fn5036(m, v, 8756649)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = z
	n = 3037
	o = 0
	m.StepsLeft = b - 1
	Fn5839(m, l0, l1, n, 2, o, o, o, w, h+-32)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if x == 0 {
		e = d
		f = n
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = d
	f = n
b:
	if e != 0 {
		goto e
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
d:
	j = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if B == 2 {
		e = d
		f = j
		goto b
	}
	m.StepsLeft = b - 1
	q = Fn5990(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q != 0 {
		goto f
	}
	g = d
g:
	m.StepsLeft = b - 1
	r = Fn5346(m, l1, g)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r < 0 {
		goto h
	}
	if r != 0 {
		e = g
		f = j
		goto b
	}
	m.StepsLeft = b - 1
	L = Fn5983(m, 23)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	m.StepsLeft = b - 1
	Fn5832(m, h+-4, l0, l1)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	s = Fn5036(m, P, 8707375)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s
	m.StepsLeft = b - 1
	t = Fn5036(m, s, 8756649)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = y
	k = 3037
	l = 0
	m.StepsLeft = b - 1
	Fn5839(m, l0, l1, k, 2, l, l, l, t, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if u == 0 {
		e = g
		f = k
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = g
	f = k
	goto b
f:
	D = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = q
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, H, I, J, 16, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = g
	f = j
	goto b
e:
	ae = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, v, w, c, J, i, x, j, k, y, K, z, e, A, B, L int32
	var N, O, l, P, n, Q, R, S, d, f, C, o, p, D, E, q int32
	var r, s, F, g, G, t, H, T, I, U, V, W, X, Y, Z, h int32
	u = 0
	v = 1
	w = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if w == u {
		h = v
		goto b
	}
	c = w
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if J == 0 {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if A != 0 {
		c = A
		goto e
	}
	h = v
b:
	m.StepsLeft = a
	return h
h:
	m.StepsLeft = a - 1
	B = Fn5441(m, c)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if B == 0 {
		goto i
	}
	l = B
j:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	m.StepsLeft = a - 1
	n = Fn5506(m, P, l, -1)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, _consts[66]))
	m.StepsLeft = a - 1
	m.T0[R].(func(*base.Module, int32))(m, l)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if n != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 2
	V = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = V + 1
	W = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	X = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	Fn5484(m, W, X, Y, 16, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 1
f:
	i = *(*int32)(unsafe.Add(b, uint32(c)+8))
	x = 8437612
	if i == x {
		goto l
	}
	if i == 0 {
		goto m
	}
	j = i
	k = x
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if y != K {
		goto o
	}
	z = 1
	if y != 0 {
		j = j + z
		k = k + z
		goto n
	}
	e = 1
c:
	if e != 0 {
		goto h
	}
	goto g
l:
	e = 1
	goto c
m:
	e = 0
	goto c
o:
	e = 0
	goto c
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	N = Fn5022(m, 8762000)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = N
	goto j
k:
	d = n
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	switch f {
	case 0:
		goto d
	default:
	case 9, 10, 13, 32:
		goto q
	}
	if uint32((f-48)&255) <= 9 {
		goto r
	}
	F = d
	g = 0
	G = f
s:
	t = F + 1
	H = G
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch H {
	case 0:
		goto u
	default:
	case 9, 10, 13, 32:
		goto v
	}
d:
	I = 0
	m.StepsLeft = a - 1
	Fn5843(m, l0, 3037, c, I, l3, n, I)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = 1
	goto b
q:
	d = d + 1
	goto p
r:
	C = d
	o = f
	p = u
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p <= 214748364 {
		goto x
	}
	q = 2147483647
y:
	r = C + 1
	s = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if uint32((s-48)&255) < 10 {
		C = r
		o = s
		p = q
		goto w
	}
	F = r
	g = q
	G = s
	goto s
x:
	D = p * 10
	if -2147483601-o < D {
		goto z
	}
	E = o + D - 48
A:
	q = E
	goto y
z:
	E = 2147483647
	goto A
u:
	if g < 0 {
		goto d
	}
	if base.B2i32(l2 == -1)|base.B2i32(g <= l2) != 0 {
		h = g
		goto b
	}
	goto d
v:
	T = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	t = t + 1
	H = T
	goto t
}
func Fn5946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, O, c, d, P, t, i, e, Q, u, v, j, w, k, x, y int32
	var l, n, R, S, z, T, U, A, B, V, C, W, D, X, o, Y int32
	var Z, aa, ab, ac, ad, E, ae, af, ag, F, p, G, f, q, ah, H int32
	var ai, r, aj, ak, al, am, an, ao, ap, aq, I, ar, as, at, au, av int32
	var J, aw, K, ax, s, ay, L, az, aA, aB, aC, aD, aE, aF, g int32
	var N int64
	_ = as
	h = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	*(*int32)(unsafe.Add(a, uint32(l5))) = h
	if l3 == h {
		goto i
	}
	d = l3
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	t = P - 9
	if base.B2i32(23 < uint32(t))|base.B2i32(int32(1)<<(uint(t)%32)&8388627 == 0) != 0 {
		goto k
	}
	d = d + 1
	goto j
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
f:
	if 0 < n {
		goto l
	}
	if n < 0 {
		g = -1
		goto b
	}
	A = 58
	m.StepsLeft = b - 1
	B = Fn10588(m, l3, A)
	a = m.M
	b = m.StepsLeft
	V = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if V == A {
		goto m
	}
	C = 0
n:
	if C == 0 {
		goto o
	}
	F = c + 24
	p = 0
	if base.B2i32(l3 == p)|base.B2i32(F == p) != 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if G == 58 {
		goto c
	}
	f = p
	q = G
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 0 {
		goto g
	}
	if q != 58 {
		goto q
	}
	H = l3 + f + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ai == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	r = H
r:
	*(*int32)(unsafe.Add(a, uint32(l5))) = r
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	ak = Fn5506(m, aj, r, -1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ak
	am = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ao = Fn5506(m, am, l3, an)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	m.StepsLeft = b - 1
	I = Fn5465(m, aq, ao)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if I == 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	m.StepsLeft = b - 1
	aE = Fn5506(m, aC, aD, -1)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aE
t:
	g = 0
	goto b
i:
	n = -1
	goto f
k:
	i = 1
	m.StepsLeft = b - 1
	e = Fn6067(m, d, -1, i)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(e == 0)|base.B2i32(d == e) != 0 {
		l = i
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q == 58 {
		goto u
	}
	w = e
v:
	k = w
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = x - 9
	if base.B2i32(23 < uint32(y))|base.B2i32(int32(1)<<(uint(y)%32)&8388627 == 0) != 0 {
		goto x
	}
	k = k + 1
	goto w
d:
	n = l
	goto f
u:
	u = 1
	v = e + u
	m.StepsLeft = b - 1
	j = Fn6067(m, v, -1, u)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(j == 0)|base.B2i32(v == j) != 0 {
		l = i
		goto d
	}
	w = j
	goto v
x:
	l = base.B2i32(x&255 != 0)
	goto d
l:
	m.StepsLeft = b - 1
	R = Fn5983(m, 21)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = b - 1
	Fn5843(m, l0, 3037, l2, R, z, l3, z)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		*(*int32)(unsafe.Add(a, uint32(l5))) = l3
		U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = U
		goto b
	}
a:
	m.StepsLeft = b
	return 0
m:
	C = B
	goto n
o:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	m.StepsLeft = b - 1
	D = Fn5465(m, W, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if o == 0 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Y == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aa = Fn5506(m, Z, o, -1)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	E = aa
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = E
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	af = Fn5506(m, ae, l3, -1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = af
	goto t
e:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ac&2 == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	E = ad
	goto y
c:
	r = 0
	goto r
g:
	goto c
q:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f+(l3+1)))))
	f = f + 1
	q = ah
	goto p
s:
	m.StepsLeft = b - 1
	as = Fn5983(m, 21)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	m.StepsLeft = b - 1
	Fn5832(m, c+28, l0, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	J = Fn5036(m, av, 8549511)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	m.StepsLeft = b - 1
	K = Fn5036(m, J, 8756649)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	N = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = N
	s = 0
	m.StepsLeft = b - 1
	Fn5839(m, l0, l2, 3037, 2, s, s, s, K, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if L != 0 {
		goto A
	}
h:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = aB
	goto b
A:
	az = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn6037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, B, C, g, D, k, E, l, F, n, G, H, I, o int32
	var J, K, L, N, d, O, p, q, P, Q, R, f, r, S, s, t int32
	var i, T, u, U, v, w, x, y, z, V, W, A int32
	var h int64
	_ = H
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto d
	}
	A = e
e:
	m.StepsLeft = b
	return A
d:
	if l3&6 == 2 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	d = m.T0[N].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
h:
	f = 0
b:
	if f != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	s = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if t != 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if T == -554844497 {
		goto l
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(i)+88))
	v = 0
	w = U
m:
	x = v
	y = w
	z = 4
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	m.StepsLeft = b - 1
	Fn5484(m, x, y, V, 1, l0+384)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
o:
	A = r
	goto e
f:
	j = 0
	m.StepsLeft = b - 1
	c = Fn5264(m, j)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		f = j
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[70]))
	m.StepsLeft = b - 1
	g = m.T0[C].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2879
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2880
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	f = c
	goto b
a:
	m.StepsLeft = b
	return 0
p:
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k != 0 {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto s
	}
t:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n != 0 {
		goto u
	}
v:
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o != 0 {
		goto w
	}
x:
	K = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 0
	goto b
q:
	m.StepsLeft = b - 1
	Fn5126(m, k)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto r
s:
	m.StepsLeft = b - 1
	Fn5245(m, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto t
u:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	H = m.T0[n].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn5126(m, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto x
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	p = 1
	m.StepsLeft = b - 1
	q = Fn5124(m, l1, l2, int32(uint32(l3)>>(uint(p)%32))&p)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	if q != 0 {
		f = d
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	r = Fn6036(m, f, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if r != 0 {
		goto o
	}
	goto j
k:
	x = t
	y = e
	z = 500
	goto n
l:
	u = *(*int32)(unsafe.Add(a, uint32(i)+124))
	if u != 0 {
		v = u
		w = e
		goto m
	}
	goto c
	goto c
}
func Fn6126(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, n, e, o, p, q, G, r, s, H, I, t, J, K, L, N int32
	var O, d, P, Q, R, S, h, u, v, i, T, U, w, a, V, x int32
	var j, W, X, Y, y, k, z, f, A, B, C, Z, D, E, aa, ab int32
	var F, ac, ad, l int32
	_ = L
	g = 0
	if base.B2i32(l0 == g)|base.B2i32(l1 == g) == g {
		goto g
	}
	m.StepsLeft = c - 1
	Fn6018(m, l0, 115, 0)
	b = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
h:
	m.StepsLeft = c - 1
	Fn6032(m, l1)
	b = m.M
	c = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	l = 0
c:
	m.StepsLeft = c
	return l
g:
	n = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if 0 < n {
		goto i
	}
j:
	m.StepsLeft = c - 1
	J = Fn6055(m, l0, l1)
	b = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J < 0 {
		goto h
	}
	m.StepsLeft = c - 1
	L = Fn6112(m, l0)
	b = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = m.G0
	d = O - 16
	m.G0 = d
	if l0 != 0 {
		goto k
	}
	k = 0
l:
	m.G0 = d + 16
	z = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if z <= 0 {
		l = k
		goto c
	}
	f = z
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = 1
	B = f - A
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = B
	C = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if f != A {
		goto n
	}
	D = 0
o:
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = D
	E = C + B<<2
	aa = *(*int32)(unsafe.Add(b, uint32(E)))
	*(*int32)(unsafe.Add(b, uint32(E))) = 0
	m.StepsLeft = c - 1
	Fn6032(m, aa)
	b = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if 0 < F {
		f = F
		goto m
	}
	l = k
	goto c
i:
	e = n
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = 1
	p = e - o
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = p
	q = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if e != o {
		goto q
	}
	r = 0
r:
	*(*int32)(unsafe.Add(b, uint32(l0)+36)) = r
	s = q + p<<2
	H = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*int32)(unsafe.Add(b, uint32(s))) = 0
	m.StepsLeft = c - 1
	Fn6032(m, H)
	b = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if 0 < t {
		e = t
		goto p
	}
	goto j
q:
	G = *(*int32)(unsafe.Add(b, uint32(q+e<<2-8)))
	r = G
	goto r
b:
	m.StepsLeft = c
	return 0
k:
	P = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if P == 0 {
		goto s
	}
t:
	T = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	y = T
u:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	k = y
	goto l
d:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+84))
	if U == 0 {
		goto v
	}
w:
	X = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = c - 1
	Fn5402(m, X)
	b = m.M
	c = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	y = 0
	goto u
s:
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+288))
	if Q == 0 {
		goto x
	}
y:
	S = *(*int32)(unsafe.Add(b, uint32(l0)+396))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+388))
	if S != 3 {
		i = 0
		goto e
	}
	u = 1
	v = 2
	if base.B2i32(uint32(h-u) < uint32(v))|base.B2i32(uint32(h-115) < uint32(v)) != 0 {
		i = u
		goto e
	}
	i = base.B2i32(uint32(h-1500) < 100)
e:
	if i != 0 {
		goto d
	}
	goto t
x:
	R = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if R == 0 {
		goto d
	}
	goto y
v:
	switch int32(0) {
	case 0:
		goto z
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		w = 8536861
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 17:
		goto H
	case 18:
		goto I
	case 19:
		goto J
	case 20:
		goto K
	case 22:
		goto L
	case 23:
		goto M
	case 24:
		goto N
	case 31:
		goto O
	case 32:
		goto P
	case 33:
		goto Q
	case 35, 36:
		goto R
	case 37:
		goto S
	case 38:
		goto T
	case 42:
		goto U
	case 43:
		goto V
	case 45:
		goto W
	case 47:
		goto X
	case 48:
		goto Y
	case 49:
		goto Z
	case 50:
		goto aa
	case 51:
		goto ab
	case 53:
		goto ac
	case 54:
		goto ad
	case 55:
		goto ae
	case 56:
		goto af
	case 58:
		goto ag
	case 59:
		goto ah
	case 60:
		goto ai
	case 61:
		goto aj
	case 63:
		goto ak
	case 66:
		goto al
	case 68:
		goto am
	case 69:
		goto an
	case 70:
		goto ao
	case 72:
		goto ap
	case 73:
		goto aq
	case 74:
		goto ar
	case 77:
		goto as
	case 78:
		goto at
	case 79:
		goto au
	case 80:
		goto av
	case 81:
		goto aw
	case 82:
		goto ax
	case 83:
		goto ay
	case 84:
		goto az
	case 85:
		goto aA
	case 87:
		goto aB
	case 88:
		goto aC
	case 91:
		goto aD
	case 94:
		goto aE
	case 95:
		goto aF
	case 109:
		goto aG
	case 113:
		goto aH
	case 114:
		goto f
	case 115:
		goto aI
	case 116:
		goto aJ
	case 117:
		goto aK
	default:
	}
	switch int32(-1499) {
	case 0:
		goto aL
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
		goto aP
	case 5:
		goto aQ
	case 6:
		goto aR
	case 7:
		goto aS
	case 8:
		goto aT
	case 9:
		goto aU
	case 10:
		goto aV
	case 11:
		goto aW
	case 12:
		goto aX
	case 13:
		goto aY
	case 14:
		goto aZ
	case 15:
		goto f
	case 16:
		goto a0
	case 17:
		goto a1
	case 18:
		goto a2
	case 19:
		goto a3
	case 20:
		goto a4
	case 21:
		goto a5
	case 22:
		goto a6
	case 23:
		goto a7
	case 24:
		goto a8
	case 25:
		goto a9
	case 26:
		goto ba
	case 27:
		goto bb
	case 28:
		goto bc
	case 29:
		goto bd
	case 30:
		goto be
	case 31:
		goto bf
	case 32:
		goto bg
	case 33:
		goto bh
	case 34:
		goto bi
	case 35:
		goto bj
	case 36:
		goto bk
	case 37:
		goto bl
	case 38:
		goto bm
	case 39:
		goto bn
	case 40:
		goto bo
	case 41:
		goto bp
	case 42:
		goto bq
	case 43:
		goto br
	case 44:
		goto bs
	case 45:
		goto bt
	case 46:
		goto bu
	case 47:
		goto bv
	case 48:
		goto bw
	case 49:
		goto bx
	case 50:
		goto by
	case 51:
		goto bz
	case 52:
		goto bA
	case 53:
		goto bB
	case 54:
		goto bC
	case 55:
		goto bD
	case 56:
		goto bE
	case 57:
		goto bF
	default:
	}
A:
	w = 8561202
D:
	a = w
a:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 8465772
	*(*int32)(unsafe.Add(b, uint32(d))) = a
	if V != 0 {
		goto bG
	}
	x = 1
bH:
	j = 0
	m.StepsLeft = c - 1
	Fn6015(m, l0, x, 1, 3, 8465772, j, j, j, 8735623, d)
	b = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto w
bF:
	a = 8509094
	goto a
bE:
	a = 8395357
	goto a
bD:
	a = 8541695
	goto a
bC:
	a = 8541710
	goto a
bB:
	a = 8513568
	goto a
bA:
	a = 8587074
	goto a
bz:
	a = 8582616
	goto a
by:
	a = 8423195
	goto a
bx:
	a = 8466188
	goto a
bw:
	a = 8510071
	goto a
bv:
	a = 8404284
	goto a
bu:
	a = 8466202
	goto a
bt:
	a = 8466161
	goto a
bs:
	a = 8465729
	goto a
br:
	a = 8390632
	goto a
bq:
	a = 8514525
	goto a
bp:
	a = 8404418
	goto a
bo:
	a = 8435876
	goto a
bn:
	a = 8514844
	goto a
bm:
	a = 8506699
	goto a
bl:
	a = 8560064
	goto a
bk:
	a = 8549817
	goto a
bj:
	a = 8578995
	goto a
bi:
	a = 8435398
	goto a
bh:
	a = 8491011
	goto a
bg:
	a = 8580056
	goto a
bf:
	a = 8389756
	goto a
be:
	a = 8392452
	goto a
bd:
	a = 8581155
	goto a
bc:
	a = 8568055
	goto a
bb:
	a = 8569219
	goto a
ba:
	a = 8558029
	goto a
a9:
	a = 8465648
	goto a
a8:
	a = 8392282
	goto a
a7:
	a = 8568079
	goto a
a6:
	a = 8506626
	goto a
a5:
	a = 8523187
	goto a
a4:
	a = 8518534
	goto a
a3:
	a = 8444569
	goto a
a2:
	a = 8450232
	goto a
a1:
	a = 8392578
	goto a
a0:
	a = 8465629
	goto a
aZ:
	a = 8510521
	goto a
aY:
	a = 8435376
	goto a
aX:
	a = 8560187
	goto a
aW:
	a = 8435474
	goto a
aV:
	a = 8431040
	goto a
aU:
	a = 8465987
	goto a
aT:
	a = 8596379
	goto a
aS:
	a = 8448591
	goto a
aR:
	a = 8593569
	goto a
aQ:
	a = 8391779
	goto a
aP:
	a = 8561251
	goto a
aO:
	a = 8462345
	goto a
aN:
	a = 8557857
	goto a
aM:
	a = 8594437
	goto a
aL:
	a = 8466413
	goto a
G:
	a = 8470357
	goto a
O:
	a = 8529055
	goto a
aJ:
	a = 8390663
	goto a
aI:
	a = 8451822
	goto a
f:
	a = 8415225
	goto a
aH:
	a = 8596455
	goto a
av:
	a = 8528733
	goto a
aG:
	a = 8523205
	goto a
aF:
	a = 8494748
	goto a
aA:
	a = 8514176
	goto a
az:
	a = 8596998
	goto a
C:
	a = 8415494
	goto a
B:
	a = 8389776
	goto a
as:
	a = 8704950
	goto a
at:
	a = 8553600
	goto a
P:
	a = 8718239
	goto a
Q:
	a = 8707803
	goto a
ar:
	a = 8707440
	goto a
aq:
	a = 8572085
	goto a
ai:
	a = 8582693
	goto a
L:
	a = 8707457
	goto a
aw:
	a = 8550141
	goto a
af:
	a = 8582332
	goto a
ae:
	a = 8589205
	goto a
ag:
	a = 8588367
	goto a
aE:
	a = 8581964
	goto a
ah:
	a = 8422340
	goto a
aK:
	a = 8422480
	goto a
ax:
	a = 8582257
	goto a
ap:
	a = 8707427
	goto a
K:
	a = 8422419
	goto a
ad:
	a = 8582411
	goto a
ac:
	a = 8582449
	goto a
am:
	a = 8582294
	goto a
ab:
	a = 8582371
	goto a
aa:
	a = 8491178
	goto a
al:
	a = 8491138
	goto a
Z:
	a = 8491096
	goto a
aD:
	a = 8577371
	goto a
ay:
	a = 8589123
	goto a
Y:
	a = 8491580
	goto a
X:
	a = 8544582
	goto a
ak:
	a = 8553812
	goto a
W:
	a = 8553188
	goto a
au:
	a = 8690984
	goto a
ao:
	a = 8524269
	goto a
an:
	a = 8524420
	goto a
aj:
	a = 8412874
	goto a
V:
	a = 8582514
	goto a
U:
	a = 8582484
	goto a
S:
	a = 8447071
	goto a
T:
	a = 8582590
	goto a
aB:
	a = 8422377
	goto a
R:
	a = 8582561
	goto a
aC:
	a = 8478844
	goto a
N:
	a = 8707482
	goto a
M:
	a = 8553465
	goto a
J:
	a = 8522376
	goto a
I:
	a = 8522346
	goto a
H:
	a = 8415439
	goto a
z:
	a = 8466106
	goto a
F:
	a = 8537388
	goto a
E:
	a = 8536896
	goto a
bG:
	x = 5
	goto bH
n:
	Z = *(*int32)(unsafe.Add(b, uint32(C+f<<2-8)))
	D = Z
	goto o
}
func Fn6207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, r, e, s, t, g, u, v, f, h, w, i, x, j, y, c int32
	var k, z, l, n, A, o, p, d, q int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(l4 == 0)|base.B2i32(uint32(b) < 192) != 0 {
		c = b
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e = r & 63
	if b&32 == 0 {
		goto d
	}
	if b&16 == 0 {
		goto e
	}
	if b&8 == 0 {
		goto f
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	f = 63
	h = v & f
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	i = w & f
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	j = x & f
	if b&4 == 0 {
		goto g
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	c = y&63 | (b<<30&1073741824 | e<<24 | j<<18 | i<<12 | h<<6)
b:
	if l1 == 2 {
		goto h
	}
	n = 1
	switch c - 10 {
	case 0, 1, 2:
		d = n
		goto a
	case 3:
		goto i
	default:
	}
	if uint32(c-8232) < 2 {
		goto j
	}
	if c == 133 {
		goto k
	}
	return 0
d:
	c = b<<6&1984 | e
	goto b
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	c = s&63 | (b<<12&61440 | e<<6)
	goto b
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	g = 63
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	c = t&g | (b<<18&1835008 | e<<12 | u&g<<6)
	goto b
g:
	c = b<<24&50331648 | e<<18 | j<<12 | i<<6 | h
	goto b
c:
	return q
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	q = 1
	goto c
h:
	k = 1
	switch c - 10 {
	case 0:
		d = k
		goto a
	default:
		q = 0
		goto c
	case 3:
	}
	if uint32(l2-1) <= uint32(l0) {
		d = k
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if z == 10 {
		goto l
	}
	l = 1
m:
	d = l
	goto a
l:
	l = 2
	goto m
j:
	d = 3
	goto a
k:
	if l4 != 0 {
		goto n
	}
	p = 1
o:
	d = p
	goto a
i:
	if uint32(l2-1) <= uint32(l0) {
		d = n
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if A == 10 {
		goto p
	}
	o = 1
q:
	d = o
	goto a
p:
	o = 2
	goto q
n:
	p = 2
	goto o
}
func Fn6280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, H, c, e, I, x, J, K, h, y, L, N, i, o, p, f int32
	var O, z, P, Q, j, A, R, S, k, q, r, g, T, B, U, V int32
	var C, W, X, s, t, u, D, Y, l, n, E, F, G, Z, v, w int32
	var aa, ab int32
	d = 0
	H = m.G0
	c = H - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch I - 6 {
	case 0:
		i = l1
		o = e
		p = d
		goto b
	case 1:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = J
	if x&65280 != 0 {
		goto h
	}
i:
	h = c + 32
	m.StepsLeft = b - 1
	y = Fn702(m, h, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if y != 0 {
		i = h
		o = y
		p = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 26, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	E = h
	F = l2
	G = l3
j:
	m.StepsLeft = b - 1
	Fn4647(m, E)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = F
	w = G
k:
	if c+16 == v {
		goto l
	}
m:
	if w == c {
		goto n
	}
e:
	m.G0 = c + 48
	m.StepsLeft = b
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch O - 6 {
	case 0:
		k = l2
		q = f
		r = d
		goto c
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	if z&65280 != 0 {
		goto p
	}
q:
	j = c + 16
	m.StepsLeft = b - 1
	A = Fn702(m, j, 2)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if A != 0 {
		k = j
		q = A
		r = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn677(m, 2, 26, j)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	l = j
	n = l3
f:
	if i != c+32 {
		v = l
		w = n
		goto k
	}
	E = i
	F = l
	G = n
	goto j
g:
	i = l1
	o = 0
	p = e
	goto b
h:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
	goto i
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch T - 6 {
	case 0:
		s = l3
		t = g
		u = d
		goto d
	case 1:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	U = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	if B&65280 != 0 {
		goto s
	}
t:
	m.StepsLeft = b - 1
	C = Fn702(m, c, 3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if C != 0 {
		s = c
		t = C
		u = 0
		goto d
	}
	m.StepsLeft = b - 1
	Fn677(m, 3, 26, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = k
	n = c
	goto f
o:
	k = l2
	q = 0
	r = f
	goto c
p:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	goto q
d:
	D = 0
	m.StepsLeft = b - 1
	Fn6279(m, l0, p, o, r, q, u, t, -1, D, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = k
	n = s
	goto f
r:
	s = l3
	t = 0
	u = g
	goto d
s:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
	goto t
l:
	m.StepsLeft = b - 1
	Fn4647(m, v)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn4647(m, w)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn6352(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, c, s, t, u, h, v, w, k, x, y, l, z, A, B int32
	var C, n, o, D, p, E, F, G, H, I, e, J, K, L, f, g int32
	var N, q, r, O, P, Q int32
	var i int64
	_, _, _ = x, z, B
	j = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + -12
	m.StepsLeft = b - 1
	t = Fn709(m, s, 8508685, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn6353(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if w&1 != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, _consts[74]))
	if n == 0 {
		goto h
	}
	p = n
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	m.StepsLeft = b - 1
	H = Fn6355(m, p, d+-48)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if H != 0 {
		goto j
	}
	if e != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Q = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	if h != 15 {
		goto l
	}
	l = 1
	m.StepsLeft = b - 1
	z = Fn1359(m, 8540575, 25, l, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	B = Fn1359(m, 8529250, 21, 1, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto g
l:
	if h != 31 {
		goto c
	}
	k = 1
	m.StepsLeft = b - 1
	x = Fn1359(m, 8479297, 22, k, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
h:
	m.StepsLeft = b - 1
	o = Fn6354(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[74])) = o
	p = o
	goto i
j:
	if e == 0 {
		goto d
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if J&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn6356(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	f = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	q = g + 16
	if f != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(r)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if O&1 == r {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
m:
	base.MemoryCopy(m, q, e, f)
	goto n
}
func Fn6435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ad, D, E, F, G, H, v, e, ae, w, d, af, I, c, J, K int32
	var k, ag, h, ah, x, y, z, i, ai, L, N, O, A, aj, g, j int32
	var f, P, Q, ak, R, S, al, am, an, B, ao, l, n, T, o, U int32
	var ap, aq, ar, V, p, q, W, r, X, Y, as, at, au, s, t, Z int32
	var u, aa, av, aw, ax, C, ay, ab, ac int32
	_ = ak
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch ad - 43 {
	case 0, 2:
		goto e
	default:
		D = l1
	}
f:
	E = D - 1
	F = E
	G = E
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = 1
	v = G + H
	e = F + H
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if ae == 48 {
		F = e
		G = v
		goto g
	}
	w = e - 1
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = w + 1
	af = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((af-48)&255) < 10 {
		w = d
		goto h
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(l2 != d)&base.B2i32(I != 46) != 0 {
		goto b
	}
	if I == 46 {
		goto i
	}
	if l4 != 0 {
		goto j
	}
k:
	N = 0
	O = 0
l:
	g = 0
	j = N
	f = O
a:
	if v != g+d {
		goto m
	}
	C = *(*int32)(unsafe.Add(b, _consts[75]))
	ay = *(*int32)(unsafe.Add(b, uint32(C)+12))
	ab = 1
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = ay + ab
	*(*int32)(unsafe.Add(b, uint32(l0))) = C
	m.StepsLeft = a
	return ab
e:
	D = l1 + 1
	goto f
c:
	m.StepsLeft = a
	return ac
d:
	g = J
	j = c
	f = c
	goto a
b:
	A = *(*int32)(unsafe.Add(b, _consts[75]))
	aj = *(*int32)(unsafe.Add(b, uint32(A)+12))
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = aj + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = A
	ac = 0
	goto c
i:
	c = w + 2
	if l2 == c {
		goto n
	}
	K = c - 1
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = K + 1
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if uint32((ag-48)&255) < 10 {
		K = k
		goto o
	}
	if k != l2 {
		goto b
	}
	if l4 != 0 {
		goto p
	}
q:
	h = k - 1
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) <= uint32(h) {
		goto s
	}
t:
	x = h + 1
	y = x - c
	if l5|base.B2i32(uint32(y) <= uint32(l3)) != 0 {
		g = y
		j = c
		f = x
		goto a
	}
	z = x + (l3 - y)
	if l3 == 0 {
		N = c
		O = z
		goto l
	}
	i = z - 1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) <= uint32(i) {
		goto v
	}
w:
	L = i + 1
	g = l3 - z + L
	j = c
	f = L
	goto a
n:
	J = 0
	if l4 == J {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	goto d
p:
	*(*int32)(unsafe.Add(b, uint32(l4))) = l2 - c
	goto q
s:
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ah == 48 {
		h = h - 1
		goto r
	}
	goto t
v:
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ai == 48 {
		i = i - 1
		goto u
	}
	goto w
j:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	goto k
m:
	P = 1
	Q = d - v
	ak = base.B2i32(e == d)
	if e == d {
		goto x
	}
	R = Q
y:
	m.StepsLeft = a - 1
	S = Fn6400(m, R, g)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = S
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	*(*int32)(unsafe.Add(b, uint32(S)+16)) = base.B2i32(am == 45)
	an = *(*int32)(unsafe.Add(b, uint32(l0)))
	B = *(*int32)(unsafe.Add(b, uint32(an)+8))
	if e == d {
		goto A
	}
	V = Q + e
	p = B
	q = e
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = q + 4
	if uint32(V) < uint32(W) {
		goto C
	}
	au = *(*int32)(unsafe.Add(b, uint32(q)))
	*(*int32)(unsafe.Add(b, uint32(p))) = au ^ 808464432
	p = p + 4
	q = W
	goto B
x:
	R = P
	goto y
z:
	m.StepsLeft = a
	return 0
A:
	ao = 0
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(ao)
	l = B + 1
	n = j
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = n + 4
	if uint32(f) < uint32(T) {
		goto E
	}
	ar = *(*int32)(unsafe.Add(b, uint32(n)))
	*(*int32)(unsafe.Add(b, uint32(l))) = ar ^ 808464432
	l = l + 4
	n = T
	goto D
F:
	m.StepsLeft = a
	return 1
E:
	o = 0
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = n + o
	if !(uint32(U) < uint32(f)) {
		goto F
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	aq = ap ^ 48
	*(*uint8)(unsafe.Add(b, uint32(l+o))) = uint8(aq)
	o = o + 1
	goto G
H:
	if g == 0 {
		ac = P
		goto c
	}
	s = X
	t = j
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = t + 4
	if uint32(f) < uint32(Z) {
		goto J
	}
	ax = *(*int32)(unsafe.Add(b, uint32(t)))
	*(*int32)(unsafe.Add(b, uint32(s))) = ax ^ 808464432
	s = s + 4
	t = Z
	goto I
C:
	r = 0
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = p + r
	Y = q + r
	if !(uint32(Y) < uint32(V)) {
		goto H
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	at = as ^ 48
	*(*uint8)(unsafe.Add(b, uint32(X))) = uint8(at)
	r = r + 1
	goto K
L:
	m.StepsLeft = a
	return 1
J:
	u = 0
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = t + u
	if !(uint32(aa) < uint32(f)) {
		goto L
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	aw = av ^ 48
	*(*uint8)(unsafe.Add(b, uint32(s+u))) = uint8(aw)
	u = u + 1
	goto M
}
func Fn6485(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, J, c, r, s, K, L, i, j, N, O, k, t, P, Q, R int32
	var l, u, S, v, n, w, x, d, y, z, o, T, A, U, V, W int32
	var X, e, B, g, Y, Z, f, aa, C, D, ab, E, F, G, ac, p int32
	var ad, ae, H, q, I, af int32
	h = 0
	J = m.G0
	c = J - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(r) {
		goto g
	}
	if r == 0 {
		goto h
	}
	i = l0 + 48
	j = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch N - j {
	case 0:
		k = 0
		t = j
		goto c
	default:
	case 3:
		goto i
	}
	m.StepsLeft = b - 1
	P = Fn696(m, i, c+12, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		H = 9
		q = j
		I = i
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = R
	u = 0
j:
	if l < 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u != 0 {
		n = v
		goto e
	}
	x = v
	d = l
	y = 0
l:
	z = 8
	o = *(*int32)(unsafe.Add(a, uint32(x-z)))
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	A = c + z
	m.StepsLeft = b - 1
	U = Fn6434(m, A, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(d) < uint32(B) {
		goto n
	}
	g = B
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	if g == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	f = g - 1
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f+(Y+Z)))))
	if aa|base.B2i32(f == -1) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	f = f - 1
	goto p
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn672(m, H, q, 0, q, I)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
g:
	s = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		H = s
		q = h
		I = h
		goto d
	}
a:
	m.StepsLeft = b
	return
q:
	m.StepsLeft = b - 1
	Fn4474(m, 8560123, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if 2147483638 <= uint32(w) {
		goto q
	}
	x = n
	d = w + 10
	y = 1
	goto l
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = L
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	l = k
	u = t
	goto j
i:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	k = O
	t = 0
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	m.StepsLeft = b - 1
	Fn679(m, 1, 8604362, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn4474(m, 8679928, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6401(m, A)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
n:
	g = d
	goto o
r:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != 0 {
		goto s
	}
	G = d
t:
	ac = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	p = Fn6441(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p-12))) = G
	*(*int32)(unsafe.Add(a, uint32(p-8))) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	goto b
f:
	goto r
s:
	D = 10
	ab = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = d - ab
	if uint32(D) <= uint32(E) {
		goto u
	}
	F = E
v:
	G = d - F
	goto t
u:
	F = D
	goto v
}
func Fn6747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, n, o, p, q, r, s, t, u, g, v, w, x, h int32
	var y, z, e, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var i, O, P, Q, j, R, S, f, T, U, V, W, X, Y, Z, c int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d != 0 {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if D == 1 {
		goto e
	}
	m.StepsLeft = b - 1
	W = Fn6743(m, l0, 8719345, 3)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto c
	}
	c = l2
b:
	m.StepsLeft = b
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3421
	c = l1
	goto b
f:
	m.StepsLeft = b - 1
	Y = Fn6743(m, l0, 8719345, 3)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		c = l2
		goto b
	}
	goto c
d:
	if d != 62 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, n, l1, 17)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if t&16 == 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if v&1 != 0 {
		goto j
	}
	h = g
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, y)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto l
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C
	m.StepsLeft = b
	return l1 + 1
g:
	if d != 45 {
		goto f
	}
	m.StepsLeft = b - 1
	k = Fn6743(m, l0, 8719345, 3)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3424
	m.StepsLeft = b
	return l1 + 1
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = x
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if B != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn6730(m, E, F, 13)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if L&16 == 0 {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if O&1 != 0 {
		goto o
	}
	j = i
p:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if f == 0 {
		goto q
	}
	base.MemoryFill(m, f, int32(0), int32(48))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = V
	m.StepsLeft = b
	return l2
m:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = Q
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if U != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
}
func Fn6762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, p, q, f, r, s, t, g, u, v, w, h, x, y int32
	var d, z, A, B, i, C, D, E, F, G, j, H, I, J, k, K int32
	var L, e, N, O, P, Q, R, l, S int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 13 < uint32(c) {
		goto e
	}
	if int32(1)<<(uint(c)%32)&13824 != 0 {
		goto b
	}
	if c != 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if n != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn6730(m, o, p, 14)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = r | 4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if s&16 == 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if u&1 != 0 {
		goto h
	}
	h = g
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto j
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
c:
	m.StepsLeft = b
	return l2
b:
	m.StepsLeft = b
	return l1 + 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3440
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3439
	goto b
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, Q, l1, 26)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(a, uint32(l)+44))
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = S | 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3437
	m.StepsLeft = b
	return l1
e:
	switch c - 32 {
	case 0:
		goto b
	case 1:
		goto d
	case 2:
		goto l
	default:
	}
	if c == 39 {
		goto k
	}
	if c != 62 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = *(*int32)(unsafe.Add(a, uint32(i)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = C | 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, D, l1, 23)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if F&16 == 0 {
		goto m
	}
n:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if H&1 != 0 {
		goto o
	}
	k = j
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto q
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = P
	goto b
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = w
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto c
m:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = J
	goto p
q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto c
}
func Fn6765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, n, o, p, q, f, r, s, t, g, u, v, w, h, x, y int32
	var d, z, A, B, i, C, D, E, F, G, j, H, I, J, k, K int32
	var L, e, N, O, P, l, Q, R, S int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 13 < uint32(c) {
		goto e
	}
	if int32(1)<<(uint(c)%32)&13824 != 0 {
		goto b
	}
	if c != 0 {
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if n != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn6730(m, o, p, 14)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = r | 4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if s&16 == 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if u&1 != 0 {
		goto h
	}
	h = g
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	d = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto j
	}
	base.MemoryFill(m, d, int32(0), int32(48))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
c:
	m.StepsLeft = b
	return l2
b:
	m.StepsLeft = b
	return l1 + 1
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+44))
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = Q | 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3437
	R = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, R, l1, 27)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b
	return l1
e:
	switch c - 32 {
	case 0:
		goto b
	case 1:
		goto d
	case 2:
		goto k
	default:
	}
	if c == 39 {
		goto l
	}
	if c != 62 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = *(*int32)(unsafe.Add(a, uint32(i)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = C | 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, D, l1, 24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if F&16 == 0 {
		goto m
	}
n:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+44)))
	if H&1 != 0 {
		goto o
	}
	k = j
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, K)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e != 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto c
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = w
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto c
q:
	base.MemoryFill(m, e, int32(0), int32(48))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = P
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3443
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3442
	goto b
m:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = J
	goto p
}
func Fn6858(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, L, o, f, p, q, j, r, c, N, O, P, Q, g, y int32
	var R, S, T, U, V, W, X, z, k, l, s, Y, Z, d, A, h int32
	var aa, ab, ac, ad, ae, af, n, B, t, C, ag, ah, ai, aj, D, E int32
	var ak, e, F, i, u, v, G, H, I, al, J, am, K, an, ao int32
	_ = an
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	o = *(*int32)(unsafe.Add(a, uint32(x)+8))
	f = o - base.B2i32(o != w)
	p = o
	q = w
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 1 - p
	r = L - 4 + p<<2
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	if c == 12719044 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if N == O {
		goto f
	}
g:
	j = j + 1
	r = r - 4
	goto e
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 3 <= uint32(q) {
		goto i
	}
	K = i
j:
	m.StepsLeft = b - 1
	an = Fn2338(m, K, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto k
	}
	m.StepsLeft = b
	return
c:
	goto h
l:
	g = 0
	y = g - j
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if R != S {
		e = g
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if T != U {
		e = g
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if V != W {
		e = g
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	z = *(*int32)(unsafe.Add(a, uint32(c)+64))
	k = z
	l = X
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 0
	if base.B2i32(k == s)|base.B2i32(l == s) == s {
		goto n
	}
	if k|l != 0 {
		e = g
		goto a
	}
	d = z
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 0 {
		goto p
	}
	A = l1 - -64
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	if h == 0 {
		e = g
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa != ab {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ac != ad {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+56))
	af = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if ae != af {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+60))
	B = 0
	t = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if t == B {
		E = base.B2i32(n == B)
		goto r
	}
	if n == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if C != ag {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	aj = Fn10583(m, ah, ai, C)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		D = 1
		goto s
	}
b:
	D = 0
s:
	E = D
r:
	if E == 0 {
		A = h + 68
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+68))
	d = ak
	goto o
f:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if P == Q {
		goto l
	}
	goto g
a:
	if e != 0 {
		goto t
	}
	F = f
u:
	f = F
	p = y
	q = e + q
	goto d
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+68))
	k = Z
	l = Y
	goto m
p:
	e = 1
	goto a
t:
	F = y
	goto u
i:
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(f) < uint32(u) {
		goto v
	}
w:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = am
	goto j
v:
	v = f + 1
	if uint32(v) < uint32(u) {
		goto x
	}
	J = f
y:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	goto w
x:
	G = (u - v) << 2
	if G != 0 {
		goto z
	}
A:
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = al - 1
	goto y
z:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = 2
	base.MemoryCopy(m, H+f<<(uint(I)%32), H+v<<(uint(I)%32), G)
	goto A
k:
	m.StepsLeft = b
	return
}
func Fn6908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, e, I, J, q, K, L, r, s, f, N, c, O, j, P, Q int32
	var k, l, d, g, R, t, u, S, v, T, n, U, h, V, W, X int32
	var Y, Z, w, x, y, aa, ab, ac, ad, ae, af, o, z, ag, ah, ai int32
	var A, B, i, aj, C, D, ak, al, p, E, F, am, an, G int32
	_ = X
	H = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.StepsLeft = b - 1
	e = Fn6910(m, l0, H, l2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = J
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if q == 0 {
		goto i
	}
	r = q - -64
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 0
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	if f == s {
		E = s
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	c = Fn6661(m, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	j = 0
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Q
	k = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if k == j {
		i = j
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		i = j
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = *(*int32)(unsafe.Add(a, uint32(g)+80))
	t = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if t != 0 {
		goto l
	}
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if v == 0 {
		goto n
	}
	h = v
o:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if V == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+60))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(y-4)))
	if uint32(d) < uint32(aa) {
		o = y
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+88))
	m.StepsLeft = b - 1
	ac = Fn2571(m, x, ab, d+1)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+60))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	o = af
f:
	if d != 0 {
		goto q
	}
r:
	z = 0
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*uint8)(unsafe.Add(a, uint32(ah+d))) = uint8(z)
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = d
	A = z
s:
	B = A
t:
	i = B
e:
	if i != 0 {
		p = i
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C != 0 {
		goto u
	}
v:
	m.StepsLeft = b - 1
	Fn6673(m, e, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al == 0 {
		r = f + 68
		goto j
	}
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b
	return 0
g:
	if F != 0 {
		goto w
	}
	G = e
x:
	m.StepsLeft = b
	return G
i:
	m.StepsLeft = b - 1
	K = Fn6911(m, l0, e, l1, l2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	F = K
	goto g
d:
	F = E
	goto g
y:
	E = p
	goto d
c:
	goto y
k:
	p = 2
	goto c
b:
	B = 2
	goto t
l:
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, c, l, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if u != 0 {
		A = u
		goto s
	}
	goto m
n:
	T = *(*int32)(unsafe.Add(a, uint32(g)+84))
	m.StepsLeft = b - 1
	n = Fn2359(m, T, 8)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n
	if n == 0 {
		goto b
	}
	h = n
	goto o
p:
	W = *(*int32)(unsafe.Add(a, uint32(g)+88))
	m.StepsLeft = b - 1
	X = Fn2567(m, h, W, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	w = *(*int32)(unsafe.Add(a, uint32(Z)))
	if w == 0 {
		goto b
	}
	o = w
	goto f
q:
	base.MemoryCopy(m, o, l, d)
	goto r
u:
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, 0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if D != 0 {
		p = D
		goto c
	}
	goto v
w:
	m.StepsLeft = b - 1
	am = Fn6713(m, e)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	G = am
	goto x
}
func Fn6968(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aH, bu, aI, bv, aJ, w, aK, bw, bx, by, x, aL, i, bz, y, z int32
	var aM, aN, aO, aP, aQ, aR, bA, aS, bB, h, d, A, aT, B, C, D int32
	var j, aU, E, F, G, aV, H, I, J, k, aW, K, L, N, aX, O int32
	var P, Q, l, aY, R, S, T, aZ, U, V, W, n, a0, X, Y, Z int32
	var a1, aa, ab, ac, o, a2, ad, ae, af, a3, ag, ah, ai, p, a4, aj int32
	var ak, q, a5, al, a6, am, an, ao, r, a7, ap, aq, f, c, bC, bD int32
	var a8, bE, a9, ba, ar, bb, as, at, au, s, bc, av, aw, ax, bd, bF int32
	var bG, bH, ay, be, t, bI, az, aA, bf, bg, bh, bi, bj, bk, bJ, bl int32
	var bK, bL, g, bM, bN, bm, bO, bn, bo, aB, bp, aC, aD, aE, u, bq int32
	var aF, aG, v, br, bs, bt, e int32
	aH = 0
	bu = *(*int32)(unsafe.Add(b, _consts[77]))
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if aI == aH {
		goto q
	}
	m.StepsLeft = a - 1
	bv = Fn6525(m, aI, bu)
	b = m.M
	a = m.StepsLeft
	aJ = bv
r:
	if aJ == 0 {
		e = aH
		goto a
	}
	w = 0
	aK = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if aK == w {
		x = w
		goto e
	}
	bw = *(*int32)(unsafe.Add(b, uint32(aK)+4))
	if bw != 13 {
		x = w
		goto e
	}
	bx = *(*int32)(unsafe.Add(b, _consts[77]))
	m.StepsLeft = a - 1
	by = Fn6526(m, l0, bx)
	b = m.M
	a = m.StepsLeft
	x = by
e:
	if x != 0 {
		goto s
	}
	m.StepsLeft = a - 1
	aR = Fn5468(m, l0, 8593894)
	b = m.M
	a = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto f
	}
	if aR == 0 {
		goto c
	}
	aS = aR
t:
	bB = *(*int32)(unsafe.Add(b, uint32(aS)+36))
	if bB != 0 {
		goto c
	}
	h = 1
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	aT = int32(*(*uint8)(unsafe.Add(b, _consts[78])))
	if base.B2i32(A == 0)|base.B2i32(A != aT) != 0 {
		E = A
		F = aT
		goto g
	}
	B = d + 1
	C = 8484181
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if j == 0 {
		E = j
		F = D
		goto g
	}
	aU = 1
	if j == D {
		B = B + aU
		C = C + aU
		goto u
	}
	E = j
	F = D
g:
	if E-F == 0 {
		e = h
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	aV = int32(*(*uint8)(unsafe.Add(b, _consts[79])))
	if base.B2i32(G == 0)|base.B2i32(G != aV) != 0 {
		K = G
		L = aV
		goto h
	}
	H = d + 1
	I = 8404316
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if k == 0 {
		K = k
		L = J
		goto h
	}
	aW = 1
	if k == J {
		H = H + aW
		I = I + aW
		goto v
	}
	K = k
	L = J
h:
	if K-L == 0 {
		e = h
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	aX = int32(*(*uint8)(unsafe.Add(b, _consts[80])))
	if base.B2i32(N == 0)|base.B2i32(N != aX) != 0 {
		R = N
		S = aX
		goto i
	}
	O = d + 1
	P = 8424503
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if l == 0 {
		R = l
		S = Q
		goto i
	}
	aY = 1
	if l == Q {
		O = O + aY
		P = P + aY
		goto w
	}
	R = l
	S = Q
i:
	if R-S == 0 {
		e = h
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	aZ = int32(*(*uint8)(unsafe.Add(b, _consts[81])))
	if base.B2i32(T == 0)|base.B2i32(T != aZ) != 0 {
		X = T
		Y = aZ
		goto j
	}
	U = d + 1
	V = 8612937
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if n == 0 {
		X = n
		Y = W
		goto j
	}
	a0 = 1
	if n == W {
		U = U + a0
		V = V + a0
		goto x
	}
	X = n
	Y = W
j:
	if X-Y == 0 {
		e = h
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	a1 = int32(*(*uint8)(unsafe.Add(b, _consts[82])))
	if base.B2i32(Z == 0)|base.B2i32(Z != a1) != 0 {
		ad = Z
		ae = a1
		goto k
	}
	aa = d + 1
	ab = 8478209
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	if o == 0 {
		ad = o
		ae = ac
		goto k
	}
	a2 = 1
	if o == ac {
		aa = aa + a2
		ab = ab + a2
		goto y
	}
	ad = o
	ae = ac
k:
	if ad-ae == 0 {
		e = h
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	a3 = int32(*(*uint8)(unsafe.Add(b, _consts[83])))
	if base.B2i32(af == 0)|base.B2i32(af != a3) != 0 {
		aj = af
		ak = a3
		goto l
	}
	ag = d + 1
	ah = 8422315
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if p == 0 {
		aj = p
		ak = ai
		goto l
	}
	a4 = 1
	if p == ai {
		ag = ag + a4
		ah = ah + a4
		goto z
	}
	aj = p
	ak = ai
l:
	if aj-ak == 0 {
		e = h
		goto a
	}
c:
	q = 0
	a5 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(a5))))
	a6 = int32(*(*uint8)(unsafe.Add(b, _consts[83])))
	if base.B2i32(al == q)|base.B2i32(al != a6) != 0 {
		ap = al
		aq = a6
		goto m
	}
	am = a5 + 1
	an = 8422315
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	if r == 0 {
		ap = r
		aq = ao
		goto m
	}
	a7 = 1
	if r == ao {
		am = am + a7
		an = an + a7
		goto A
	}
	ap = r
	aq = ao
m:
	if ap-aq != 0 {
		e = q
		goto a
	}
	f = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if c == 0 {
		e = q
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if bC != 1 {
		e = q
		goto a
	}
	bD = *(*int32)(unsafe.Add(b, _consts[77]))
	a8 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if a8 == 0 {
		goto B
	}
	m.StepsLeft = a - 1
	bE = Fn6525(m, a8, bD)
	b = m.M
	a = m.StepsLeft
	a9 = bE
C:
	if a9 == 0 {
		f = c
		goto b
	}
	ba = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(ba))))
	bb = int32(*(*uint8)(unsafe.Add(b, _consts[83])))
	if base.B2i32(ar == 0)|base.B2i32(ar != bb) != 0 {
		av = ar
		aw = bb
		goto n
	}
	as = ba + 1
	at = 8422315
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	if s == 0 {
		av = s
		aw = au
		goto n
	}
	bc = 1
	if s == au {
		as = as + bc
		at = at + bc
		goto D
	}
	av = s
	aw = au
n:
	if av-aw != 0 {
		f = c
		goto b
	}
	ax = 0
	bd = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if bd == ax {
		ay = ax
		goto o
	}
	bF = *(*int32)(unsafe.Add(b, uint32(bd)+4))
	if bF != 13 {
		ay = ax
		goto o
	}
	bG = *(*int32)(unsafe.Add(b, _consts[77]))
	m.StepsLeft = a - 1
	bH = Fn6526(m, c, bG)
	b = m.M
	a = m.StepsLeft
	ay = bH
o:
	if ay != 0 {
		goto E
	}
	m.StepsLeft = a - 1
	bk = Fn5468(m, c, 8593894)
	b = m.M
	a = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto f
	}
	if bk == 0 {
		f = c
		goto b
	}
	bl = bk
F:
	bK = *(*int32)(unsafe.Add(b, uint32(bl)+36))
	if bK != 0 {
		f = c
		goto b
	}
	bL = *(*int32)(unsafe.Add(b, uint32(c)+12))
	g = bL
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bM = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if bM != 1 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(b, _consts[77]))
	bm = *(*int32)(unsafe.Add(b, uint32(g)+36))
	if bm == 0 {
		goto H
	}
	m.StepsLeft = a - 1
	bO = Fn6525(m, bm, bN)
	b = m.M
	a = m.StepsLeft
	bn = bO
I:
	if bn == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(b, uint32(g)+8))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	bp = int32(*(*uint8)(unsafe.Add(b, _consts[84])))
	if base.B2i32(aB == 0)|base.B2i32(aB != bp) != 0 {
		aF = aB
		aG = bp
		goto p
	}
	aC = bo + 1
	aD = 8574296
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	u = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	if u == 0 {
		aF = u
		aG = aE
		goto p
	}
	bq = 1
	if u == aE {
		aC = aC + bq
		aD = aD + bq
		goto J
	}
	aF = u
	aG = aE
p:
	if aF-aG != 0 {
		goto d
	}
	v = l0
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = base.B2i32(v != g)
	if v == g {
		e = br
		goto a
	}
	bs = *(*int32)(unsafe.Add(b, uint32(v)+20))
	if bs != 0 {
		v = bs
		goto K
	}
	e = br
a:
	m.StepsLeft = a
	return e
q:
	aJ = 0
	goto r
s:
	aL = l0 + 44
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(aL)))
	if i == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(b, uint32(i)+8))
	y = 8593894
	z = bz
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(aM)+uint32(_consts[85]))))
	aO = 0
	aP = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	if base.B2i32(aM == aO)|base.B2i32(aN != aP) == aO {
		goto N
	}
	if aP == aN {
		aS = i
		goto t
	}
	aL = i + 24
	goto L
N:
	aQ = 1
	y = y + aQ
	z = z + aQ
	goto M
f:
	m.StepsLeft = a
	return 0
B:
	a9 = 0
	goto C
E:
	be = c + 44
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(be)))
	if t == 0 {
		f = c
		goto b
	}
	bI = *(*int32)(unsafe.Add(b, uint32(t)+8))
	az = 8593894
	aA = bI
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(bf)+uint32(_consts[85]))))
	bh = 0
	bi = int32(*(*int8)(unsafe.Add(b, uint32(aA))))
	if base.B2i32(bf == bh)|base.B2i32(bg != bi) == bh {
		goto Q
	}
	if bi == bg {
		bl = t
		goto F
	}
	be = t + 24
	goto O
Q:
	bj = 1
	az = az + bj
	aA = aA + bj
	goto P
R:
	f = c
	goto b
d:
	bt = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if bt != 0 {
		g = bt
		goto G
	}
	goto R
H:
	bn = 0
	goto I
}
func Fn7379(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, c, x, y, z, i, j, k, A, B, C, D, g, l, n int32
	var E, o, F, p, G, H, q, I, J, K, e, L, N, r, s, O int32
	var P, Q, R, S, t, f, T, U, V, W, X, Y, Z, aa, ab, u int32
	var v, w, ac, ad, ae int32
	h = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + -16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + -20
	m.StepsLeft = b - 1
	y = Fn709(m, x, 8428240, d+-48)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i - 16
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	l = *(*int32)(unsafe.Add(a, uint32(c)+48))
	n = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if n != 0 {
		goto f
	}
	o = 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.StepsLeft = b - 1
	p = Fn7640(m, l+16, d+-24, d+-28, o, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p
	if p != 0 {
		f = g
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = 0
	m.StepsLeft = b - 1
	I = Fn10729(m, H, q, q)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 5
	f = g
c:
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	U = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+36))
	X = *(*int32)(unsafe.Add(a, _consts[66]))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if Z != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7586(m, f, l1, j)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(i)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = E
	goto g
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	e = Fn5414(m, D, 0, J, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if r == 0 {
		f = e
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn5466(m, e, r+16)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	R = Fn7643(m, e, P+16, d+-12, Q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = R
l:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = t
	f = e
	goto c
j:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	t = s
	goto l
i:
	m.StepsLeft = b - 1
	Fn5395(m, f)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+52))
	u = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if u != 0 {
		goto m
	}
d:
	w = 10786296
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(w)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, ab, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v != 0 {
		w = v
		goto n
	}
	goto d
	goto d
}
func Fn7398(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, c, D, E, F, g, j, G, H, I, e, f, k, l, n int32
	var o, p, q, r, J, K, L, s, N, t, u, v, O, P, Q, R int32
	var S, w, T, U, V, W, X, Y, x, Z, aa, y, z, A, ab, ac int32
	var ad, ae, af, ag, B, h, ah, C, ai int32
	_, _ = Q, Z
	i = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d + -8
	m.StepsLeft = b - 1
	E = Fn709(m, D, 8513350, d+-32)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if j == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	f = g - 12
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k != 0 {
		goto e
	}
f:
	n = 10786296
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if p != 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Z = 12717908
	aa = *(*int32)(unsafe.Add(a, _consts[86]))
	y = 2
	z = 1
	*(*int32)(unsafe.Add(a, _consts[86])) = int32(uint32(x)>>(uint(y)%32)) & z
	if o&z != 0 {
		goto i
	}
	A = 32
j:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, e, x&y|A, ab)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	B = aa
	h = af
k:
	*(*int32)(unsafe.Add(a, _consts[86])) = B
	if h == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l != 0 {
		n = l
		goto g
	}
	goto f
h:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q-16)))
	if r == 0 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	N = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if e != N {
		goto n
	}
	Q = 12717908
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	S = *(*int32)(unsafe.Add(a, uint32(c)+56))
	w = 1
	*(*int32)(unsafe.Add(a, _consts[86])) = int32(uint32(S)>>2) & w
	T = *(*int32)(unsafe.Add(a, uint32(e)+60))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, s, o&w, T)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	B = R
	h = X
	goto k
m:
	J = *(*int32)(unsafe.Add(a, uint32(q)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, d+-48)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t != 0 {
		goto o
	}
p:
	v = 10786296
q:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, 4, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u != 0 {
		v = u
		goto q
	}
	goto p
i:
	A = 33
	goto j
l:
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	if ah == 0 {
		goto r
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	C = 0
	m.StepsLeft = b - 1
	Fn10345(m, C, 2, 8415470, C)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, f, G, H, v, I, w, x, J, g, y, d, e, q, r, K int32
	var l, z, k, L, s, t, A, B, h, n, N, O, C, i, P, o int32
	var Q, R, S, T, U, V, W, X, Y, p, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, j int32
	var c, D, u, E float64
	F = m.G0
	f = F - 16
	m.G0 = f
	if l1 == 0 {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if w == 10 {
		goto h
	}
	g = l1
	y = w
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	switch y - 4 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	Fn4471(m, ac, g, l2)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	j = 0
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return j
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	v = 0
	m.StepsLeft = b - 1
	Fn4470(m, v, 8623062, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		j = v
		goto c
	}
a:
	m.StepsLeft = b
	return 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	g = x + 8
	y = J
	goto i
m:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32, int32, int32))(m, d, ae, l3)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = l3
	goto c
k:
	V = *(*int32)(unsafe.Add(a, uint32(d)+36))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c = *(*float64)(unsafe.Add(a, uint32(g)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(c)&9223372036854775807) {
		goto n
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto o
	}
	p = base.I32_trunc_sat_f64_s(c)
e:
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09))|base.F64_eq(c, base.F64_convert_i32_s(p)) == 0 {
		goto p
	}
f:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32, int32, int32))(m, d, p, l3)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	j = l3
	goto c
j:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+36))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32, int32, int32))(m, d, R, l3)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = l3
	goto c
l:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < q {
		o = e
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if q <= 47 {
		goto q
	}
r:
	l = e + 16
	z = f + 12
	k = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	s = base.B2i32(L == 45)
	t = int32(*(*int8)(unsafe.Add(a, uint32(l+s))))
	if base.B2i32(t == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		i = k
		goto b
	}
	A = r - s
	B = 10
	if base.B2i32(B < A)|base.B2i32(A == B)&base.B2i32(51 <= t) != 0 {
		i = k
		goto b
	}
	h = t - 48
	n = s + 1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	if r == n {
		goto t
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	C = (O - 48) & 255
	if 9 < uint32(C) {
		i = k
		goto b
	}
	h = h*10 + C
	n = n + 1
	goto s
d:
	m.StepsLeft = b - 1
	Fn6603(m, d, o, 0, l3)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = l3
	goto c
q:
	if q != 45 {
		o = e
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((K-58)&255) < 246 {
		o = e
		goto d
	}
	goto r
u:
	if i != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	o = P
	goto d
b:
	goto u
t:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if N == 45 {
		goto v
	}
	if h < 0 {
		i = k
		goto b
	}
w:
	i = 1
	goto b
v:
	if h-1 < 0 {
		i = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0 - h
	goto w
n:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	p = 0
	goto e
o:
	m.StepsLeft = b - 1
	Fn4656(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), D)), c)
	if base.F64_lt(u, float64(0)) != 0 {
		goto x
	}
	E = u
y:
	p = base.I32_trunc_sat_f64_u(E)
	goto e
x:
	E = base.F64_add(base.F64_ceil(u), D)
	goto y
p:
	m.StepsLeft = b - 1
	Fn4657(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7696(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, A, c, l, r, B, n, C, D, s, E, F, t, f, G, H int32
	var u, I, J, K, o, v, L, w, x, y, N, g, h, i, j, O int32
	var d, k, P, p, q, Q, z, R, S, T, U int32
	e = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 516
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-4) <= 4294967292 {
		goto i
	}
	n = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 4 {
		goto j
	}
	s = 1
	m.StepsLeft = b - 1
	E = Fn696(m, n, c+12, s)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto f
	}
	g = 9
	h = n
	i = 0
	j = s
d:
	m.StepsLeft = b - 1
	Fn672(m, g, j, 0, i, h)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	z = Fn7691(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	if S != 0 {
		goto b
	}
	if z == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn7697(m, z, q, T, l1, p)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
c:
	if o != 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if base.B2i32(uint32(k-512) < 12)|base.B2i32(k == 1024)|base.B2i32(uint32(k-256) < 22) != 0 {
		p = d
		q = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8604387, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	d = base.B2i32(y != 0)
	goto c
n:
	d = 0
	goto c
i:
	r = 1
	m.StepsLeft = b - 1
	Fn671(m, r, 3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		g = r
		h = e
		i = 0
		j = e
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	t = 1
	if l == t {
		p = t
		q = e
		goto e
	}
	f = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch G - 4 {
	case 0:
		goto o
	default:
	case 3:
		goto p
	}
	u = 2
	m.StepsLeft = b - 1
	I = Fn696(m, f, c+8, u)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto g
	}
	g = 9
	h = f
	i = 8
	j = u
	goto d
j:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	goto f
h:
	v = 1
	if l != 3 {
		d = v
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch L - 2 {
	case 0:
		goto n
	case 1:
		d = v
		goto c
	default:
	}
	w = 3
	x = l0 + 80
	m.StepsLeft = b - 1
	y = Fn693(m, x, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if y != 2 {
		goto m
	}
	g = 9
	h = x
	i = 2
	j = w
	goto d
g:
	o = 0
	goto h
o:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	goto g
p:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	o = H
	goto h
l:
	p = d
	q = o
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
}
func Fn7724(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var w, aa, f, ab, ac, g, h, ad, i, ae, af, x, ag, y, ah, d int32
	var z, A, B, C, D, E, p, ai, F, G, H, c, j, q, k, l int32
	var aj, ak, I, al, J, am, K, an, L, N, O, P, Q, R, S, T int32
	var r, U, V, n, s, t, u, v, ao, W, ap, e, X, o, aq, Y int32
	var ar, Z, as, at int32
	w = 0
	aa = m.G0
	f = aa - 1024
	m.G0 = f
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if ab != 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[87])))
		if ac != 0 {
		} else {
			g = w
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if g == 1024 {
					break
				}
				*(*int32)(unsafe.Add(a, uint32(g+f))) = -1
				g = g + 4
				continue
				break
			}
			h = w
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				if h < ad {
					i = 0
					for {
						b--
						if b < 0 {
							b = base.StepsOut(m, b)
						}
						ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						if i < ae {
							af = *(*int32)(unsafe.Add(a, uint32(l0)))
							x = 2
							ag = *(*int32)(unsafe.Add(a, uint32(af+h<<(uint(x)%32))))
							y = ag + i
							ah = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
							d = ah << (uint(x) % 32)
							z = f + d
							A = *(*int32)(unsafe.Add(a, uint32(z)))
							if A == -1 {
								B = *(*int32)(unsafe.Add(a, uint32(d+(l0+16))))
								C = *(*int32)(unsafe.Add(a, uint32(d+(l0+1040))))
								D = *(*int32)(unsafe.Add(a, uint32(d+(l0+2064))))
								E = *(*int32)(unsafe.Add(a, uint32(d+(l0+6200))))
								p = 0
								ai = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[87])))
								if ai == p {
									F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
									G = 0
									if G < F {
										H = F
									} else {
										H = G
									}
									c = l1 + 6200
									j = -1
									q = 1
									k = p
									l = p
									for {
										b--
										if b < 0 {
											b = base.StepsOut(m, b)
										}
										if k == H {
											r = j
											break
										}
										aj = *(*int32)(unsafe.Add(a, uint32(c-3112)))
										if aj == 0 {
											ak = *(*int32)(unsafe.Add(a, uint32(c-5160)))
											I = ak - C
											al = *(*int32)(unsafe.Add(a, uint32(c-6184)))
											J = al - B
											am = *(*int32)(unsafe.Add(a, uint32(c-4136)))
											K = am - D
											an = *(*int32)(unsafe.Add(a, uint32(c)))
											L = an - E
											N = I*I + J*J + K*K + L*L
											O = q | base.B2i32(N < l)
											if O != 0 {
												P = N
											} else {
												P = l
											}
											if O != 0 {
												Q = k
											} else {
												Q = j
											}
											R = Q
											S = 0
											T = P
										} else {
											R = j
											S = q
											T = l
										}
										c = c + 4
										j = R
										q = S
										k = k + 1
										l = T
										continue
										break
									}
								} else {
									r = C<<8 + B<<16 + D + E<<24
								}
								*(*int32)(unsafe.Add(a, uint32(z))) = r
								U = r
							} else {
								U = A
							}
							*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(U)
							i = i + 1
							continue
						}
						break
						break
					}
					h = h + 1
					continue
				}
				break
				break
			}
			V = 0
			n = V
			s = V
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
				if t <= s {
					break
				}
				e = l0 + n
				X = 16
				o = l1 + n
				aq = *(*int32)(unsafe.Add(a, uint32(o+X)))
				*(*int32)(unsafe.Add(a, uint32(e+X))) = aq
				Y = 2064
				ar = *(*int32)(unsafe.Add(a, uint32(o+Y)))
				*(*int32)(unsafe.Add(a, uint32(e+Y))) = ar
				Z = 1040
				as = *(*int32)(unsafe.Add(a, uint32(o+Z)))
				*(*int32)(unsafe.Add(a, uint32(e+Z))) = as
				at = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
				*(*int32)(unsafe.Add(a, uint32(e+3088))) = 0
				*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88]))) = at
				n = n + 4
				s = s + 1
				continue
				break
			}
			u = t
			v = l0 + t<<2 + 3088
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				if u < ao {
					W = 1
					*(*int32)(unsafe.Add(a, uint32(v))) = W
					u = u + W
					v = v + 4
					continue
				}
				break
				break
			}
			ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap
		}
	}
	m.G0 = f + 1024
	m.StepsLeft = b
	return
}
func Fn7741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a1, ad, a2, I, ae, af, c, ag, ah, ai, J, f, K, w, L, x int32
	var a3, a4, a5, a6, a7, a8, aj, a9, ba, bb, bc, bd, o, ak, y, i int32
	var be, z, bf, bg, bh, bi, bj, bk, al, bl, bm, bn, bo, bp, p, am int32
	var an, j, d, ao, A, bq, br, bs, bt, bu, bv, ap, bw, bx, by, bz int32
	var bA, q, N, aq, bB, ar, bC, O, as, at, g, au, av, aw, P, l int32
	var Q, B, R, bD, C, D, bE, bF, ax, ay, r, az, aA, aB, S, bG int32
	var aC, aD, aE, s, aF, aG, T, U, bH, aH, k, aI, e, E, bI, bJ int32
	var bK, bL, bM, bN, aJ, bO, bP, bQ, bR, bS, t, V, aK, bT, aL, bU int32
	var W, aM, aN, h, aO, aP, aQ, X, n, Y, F, Z, bV, G, H, bW int32
	var bX, aR, aS, u, aT, aU, aV, aa, bY, aW, aX, aY, v, aZ, a0, ab int32
	var ac int32
	if l3|l4 < 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if a1 == 0 {
		goto z
	}
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = I
	if I < l2 {
		goto B
	}
	ae = I
C:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2 < af {
		goto D
	}
	c = af - 1
E:
	ag = 0
	if ag < l1 {
		goto F
	}
	ah = ag
G:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 < ai {
		goto H
	}
	J = ai - 1
I:
	K = J
	L = -1
	f = K
	w = L
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f < 0 {
		goto k
	}
	x = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	if c < a3 {
		o = x
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if a4 < c {
		o = x
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if f < a5 {
		o = x
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	if a6 < f {
		o = x
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if a7 != 0 {
		goto K
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+c<<2)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+f))))
	o = bd
a:
	ak = o
L:
	if ak == l3 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7725(m, l0, f, c, l4)
	a = m.M
	b = m.StepsLeft
	K = f - 1
	L = f
	f = K
	w = L
	goto J
e:
	m.StepsLeft = b
	return
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(ad <= l4)|base.B2i32(ad <= l3) != 0 {
		goto e
	}
	goto A
B:
	ae = l2
	goto C
D:
	c = ae
	goto E
F:
	ah = l1
	goto G
H:
	J = ah
	goto I
M:
	if w == -1 {
		goto f
	}
	y = J
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = y + 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if be <= i {
		goto l
	}
	z = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	if c < bf {
		p = z
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if bg < c {
		p = z
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if i < bh {
		p = z
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	if bi < i {
		p = z
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if bj != 0 {
		goto O
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+c<<2)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo+i))))
	p = bp
b:
	am = p
P:
	if am == l3 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn7725(m, l0, i, c, l4)
	a = m.M
	b = m.StepsLeft
	y = i
	goto N
k:
	goto M
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	aj = 2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+c<<(uint(aj)%32))))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+f<<(uint(aj)%32))))
	ak = ba
	goto L
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = a2
	goto e
Q:
	if c <= 0 {
		goto m
	}
	an = 1
	j = c - an
	d = w
	ao = an
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y < d {
		goto m
	}
	A = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	if j < bq {
		q = A
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if br < j {
		q = A
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if d < bs {
		q = A
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	if bt < d {
		q = A
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if bu != 0 {
		goto S
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+j<<2)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz+d))))
	q = bA
c:
	N = q
T:
	aq = base.B2i32(N == l3) | base.B2i32(l4 == N)
	if ao != 0 {
		goto U
	}
	U = aq
n:
	d = d + 1
	ao = U
	goto R
l:
	goto Q
O:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	al = 2
	bl = *(*int32)(unsafe.Add(a, uint32(bk+c<<(uint(al)%32))))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+i<<(uint(al)%32))))
	am = bm
	goto P
m:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bH-1 <= c {
		goto f
	}
	aH = 1
	k = c + aH
	aI = aH
	e = w
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y < e {
		goto f
	}
	E = 0
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	if k < bI {
		t = E
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[91])))
	if bJ < k {
		t = E
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if e < bK {
		t = E
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	if bL < e {
		t = E
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if bM != 0 {
		goto W
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+k<<2)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+e))))
	t = bS
d:
	V = t
X:
	aK = base.B2i32(V == l3) | base.B2i32(l4 == V)
	if aI != 0 {
		goto Y
	}
	ac = aK
o:
	aI = ac
	e = e + 1
	goto V
S:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	ap = 2
	bw = *(*int32)(unsafe.Add(a, uint32(bv+j<<(uint(ap)%32))))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+d<<(uint(ap)%32))))
	N = bx
	goto T
U:
	if aq != 0 {
		U = 1
		goto n
	}
	if l3|l4 < 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if bB == 0 {
		goto Z
	}
aa:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = O
	if O < j {
		goto ab
	}
	as = O
ac:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < at {
		goto ad
	}
	g = at - 1
ae:
	au = 0
	if au < d {
		goto af
	}
	av = au
ag:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d < aw {
		goto ah
	}
	P = aw - 1
ai:
	Q = P
	R = -1
	l = Q
	B = R
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l < 0 {
		goto p
	}
	m.StepsLeft = b - 1
	bD = Fn7727(m, l0, l, g)
	a = m.M
	b = m.StepsLeft
	if bD == l3 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn7725(m, l0, l, g, l4)
	a = m.M
	b = m.StepsLeft
	Q = l - 1
	R = l
	l = Q
	B = R
	goto aj
ak:
	U = 0
	goto n
g:
	goto ak
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(ar <= l4)|base.B2i32(ar <= l3) != 0 {
		goto g
	}
	goto aa
ab:
	as = j
	goto ac
ad:
	g = as
	goto ae
af:
	av = d
	goto ag
ah:
	P = av
	goto ai
al:
	if B == -1 {
		goto h
	}
	C = P
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = C + 1
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bE <= D {
		goto q
	}
	m.StepsLeft = b - 1
	bF = Fn7727(m, l0, D, g)
	a = m.M
	b = m.StepsLeft
	if bF == l3 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn7725(m, l0, D, g, l4)
	a = m.M
	b = m.StepsLeft
	C = D
	goto am
p:
	goto al
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = bC
	goto g
an:
	if g <= 0 {
		goto r
	}
	ax = 1
	ay = g - ax
	r = B
	az = ax
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C < r {
		goto r
	}
	m.StepsLeft = b - 1
	aA = Fn7727(m, l0, r, ay)
	a = m.M
	b = m.StepsLeft
	aB = base.B2i32(aA == l3) | base.B2i32(l4 == aA)
	if az != 0 {
		goto ap
	}
	S = aB
s:
	r = r + 1
	az = S
	goto ao
q:
	goto an
r:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bG-1 <= g {
		goto h
	}
	aC = 1
	aD = g + aC
	aE = aC
	s = B
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C < s {
		goto h
	}
	m.StepsLeft = b - 1
	aF = Fn7727(m, l0, s, aD)
	a = m.M
	b = m.StepsLeft
	aG = base.B2i32(aF == l3) | base.B2i32(l4 == aF)
	if aE != 0 {
		goto ar
	}
	T = aG
t:
	aE = T
	s = s + 1
	goto aq
ap:
	if aB != 0 {
		S = 1
		goto s
	}
	m.StepsLeft = b - 1
	Fn7741(m, l0, r, ay, l3, l4)
	a = m.M
	b = m.StepsLeft
	S = 0
	goto s
ar:
	if aG != 0 {
		T = 1
		goto t
	}
	m.StepsLeft = b - 1
	Fn7741(m, l0, s, aD, l3, l4)
	a = m.M
	b = m.StepsLeft
	T = 0
	goto t
W:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94])))
	aJ = 2
	bO = *(*int32)(unsafe.Add(a, uint32(bN+k<<(uint(aJ)%32))))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+e<<(uint(aJ)%32))))
	V = bP
	goto X
Y:
	if aK != 0 {
		ac = 1
		goto o
	}
	if l3|l4 < 0 {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if bT == 0 {
		goto as
	}
at:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = W
	if W < k {
		goto au
	}
	aM = W
av:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k < aN {
		goto aw
	}
	h = aN - 1
ax:
	aO = 0
	if aO < e {
		goto ay
	}
	aP = aO
az:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e < aQ {
		goto aA
	}
	X = aQ - 1
aB:
	Y = X
	Z = -1
	n = Y
	F = Z
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n < 0 {
		goto u
	}
	m.StepsLeft = b - 1
	bV = Fn7727(m, l0, n, h)
	a = m.M
	b = m.StepsLeft
	if bV == l3 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn7725(m, l0, n, h, l4)
	a = m.M
	b = m.StepsLeft
	Y = n - 1
	Z = n
	n = Y
	F = Z
	goto aC
aD:
	ac = 0
	goto o
i:
	goto aD
as:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.B2i32(aL <= l4)|base.B2i32(aL <= l3) != 0 {
		goto i
	}
	goto at
au:
	aM = k
	goto av
aw:
	h = aM
	goto ax
ay:
	aP = e
	goto az
aA:
	X = aP
	goto aB
aE:
	if F == -1 {
		goto j
	}
	G = X
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = G + 1
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bW <= H {
		goto v
	}
	m.StepsLeft = b - 1
	bX = Fn7727(m, l0, H, h)
	a = m.M
	b = m.StepsLeft
	if bX == l3 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn7725(m, l0, H, h, l4)
	a = m.M
	b = m.StepsLeft
	G = H
	goto aF
u:
	goto aE
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = bU
	goto i
aG:
	if h <= 0 {
		goto w
	}
	aR = 1
	aS = h - aR
	u = F
	aT = aR
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G < u {
		goto w
	}
	m.StepsLeft = b - 1
	aU = Fn7727(m, l0, u, aS)
	a = m.M
	b = m.StepsLeft
	aV = base.B2i32(aU == l3) | base.B2i32(l4 == aU)
	if aT != 0 {
		goto aI
	}
	aa = aV
x:
	u = u + 1
	aT = aa
	goto aH
v:
	goto aG
w:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bY-1 <= h {
		goto j
	}
	aW = 1
	aX = h + aW
	aY = aW
	v = F
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G < v {
		goto j
	}
	m.StepsLeft = b - 1
	aZ = Fn7727(m, l0, v, aX)
	a = m.M
	b = m.StepsLeft
	a0 = base.B2i32(aZ == l3) | base.B2i32(l4 == aZ)
	if aY != 0 {
		goto aK
	}
	ab = a0
y:
	aY = ab
	v = v + 1
	goto aJ
aI:
	if aV != 0 {
		aa = 1
		goto x
	}
	m.StepsLeft = b - 1
	Fn7741(m, l0, u, aS, l3, l4)
	a = m.M
	b = m.StepsLeft
	aa = 0
	goto x
aK:
	if a0 != 0 {
		ab = 1
		goto y
	}
	m.StepsLeft = b - 1
	Fn7741(m, l0, v, aX, l3, l4)
	a = m.M
	b = m.StepsLeft
	ab = 0
	goto y
}
func Fn7749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var b, d, e, k, G, f, H, l, j, I, J, g, K, n, L, N int32
	var O, P, Q, o, h, R, i, S, T, p, U, V, W, X, Y, q int32
	var r, s, t, u, v, Z, aa, ab, w, ac, x, y, z, A, B, C int32
	var ad, ae, af, D, ag, E, F, c int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d <= b {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l4)))
		if e <= 0 {
			c = b
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l7)))
			if k <= 0 {
				c = b
			} else {
				G = *(*int32)(unsafe.Add(a, uint32(l8)))
				if G <= 0 {
					c = b
				} else {
					f = *(*int32)(unsafe.Add(a, uint32(l1)))
					H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
					if H <= f {
						c = b
					} else {
						l = 0
						j = *(*int32)(unsafe.Add(a, uint32(l2)))
						I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						if base.B2i32(f+d <= l)|base.B2i32(I <= j)|base.B2i32(j+e <= l) != 0 {
							c = b
						} else {
							if f < 0 {
								J = *(*int32)(unsafe.Add(a, uint32(l5)))
								g = 0
								K = base.I32_div_u_s(g-f*k, d)
								*(*int32)(unsafe.Add(a, uint32(l5))) = J + K
								n = *(*int32)(unsafe.Add(a, uint32(l7)))
								L = *(*int32)(unsafe.Add(a, uint32(l1)))
								N = base.I32_div_s(g-n*L, d)
								*(*int32)(unsafe.Add(a, uint32(l7))) = n - N
								O = *(*int32)(unsafe.Add(a, uint32(l3)))
								P = *(*int32)(unsafe.Add(a, uint32(l1)))
								*(*int32)(unsafe.Add(a, uint32(l3))) = O + P
								*(*int32)(unsafe.Add(a, uint32(l1))) = g
								Q = *(*int32)(unsafe.Add(a, uint32(l2)))
								o = g
								h = Q
							} else {
								o = f
								h = j
							}
							if h < 0 {
								R = *(*int32)(unsafe.Add(a, uint32(l6)))
								i = 0
								S = *(*int32)(unsafe.Add(a, uint32(l8)))
								T = base.I32_div_s(i-h*S, e)
								*(*int32)(unsafe.Add(a, uint32(l6))) = R + T
								p = *(*int32)(unsafe.Add(a, uint32(l8)))
								U = *(*int32)(unsafe.Add(a, uint32(l2)))
								V = base.I32_div_s(i-p*U, e)
								*(*int32)(unsafe.Add(a, uint32(l8))) = p - V
								W = *(*int32)(unsafe.Add(a, uint32(l4)))
								X = *(*int32)(unsafe.Add(a, uint32(l2)))
								*(*int32)(unsafe.Add(a, uint32(l4))) = W + X
								*(*int32)(unsafe.Add(a, uint32(l2))) = i
								Y = *(*int32)(unsafe.Add(a, uint32(l1)))
								q = i
								r = Y
							} else {
								q = h
								r = o
							}
							s = *(*int32)(unsafe.Add(a, uint32(l3)))
							t = r + s
							u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
							if u < t {
								v = *(*int32)(unsafe.Add(a, uint32(l7)))
								Z = base.I32_div_s(v*(t-u), d)
								*(*int32)(unsafe.Add(a, uint32(l7))) = v - Z
								aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
								ab = *(*int32)(unsafe.Add(a, uint32(l1)))
								w = aa - ab
								*(*int32)(unsafe.Add(a, uint32(l3))) = w
								ac = *(*int32)(unsafe.Add(a, uint32(l2)))
								x = w
								y = ac
							} else {
								x = s
								y = q
							}
							z = *(*int32)(unsafe.Add(a, uint32(l4)))
							A = y + z
							B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
							if B < A {
								C = *(*int32)(unsafe.Add(a, uint32(l8)))
								ad = base.I32_div_s(C*(A-B), e)
								*(*int32)(unsafe.Add(a, uint32(l8))) = C - ad
								ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
								af = *(*int32)(unsafe.Add(a, uint32(l2)))
								D = ae - af
								*(*int32)(unsafe.Add(a, uint32(l4))) = D
								ag = *(*int32)(unsafe.Add(a, uint32(l3)))
								E = D
								F = ag
							} else {
								E = z
								F = x
							}
							if F <= 0 {
								c = b
							} else {
								c = base.B2i32(0 < E)
							}
						}
					}
				}
			}
		}
	}
	return c
}
func Fn7819(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, q, r, s, t, u, v, w, x, y, z, d, g, k, c, f int32
	var A, B, C, D, E, h, i, F, G, H, I, l, J, K, L, n int32
	var e, o, N, O, P, Q, R, S, T, U, p, V, W, X int32
	j = 0
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn7785(m, l0, 8555700)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	if q&4 == 0 {
		goto h
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if r != 3 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	if s < t {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7789(m, l0, 8539105)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	if l1 != 0 {
		goto i
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = U | 8
	p = 0
	m.StepsLeft = b - 1
	Fn7822(m, l0, 1229278788, p, p)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		W = *(*int32)(unsafe.Add(a, uint32(l0)+216))
		*(*int32)(unsafe.Add(a, uint32(l0)+216)) = W | 16
		goto g
	}
a:
	m.StepsLeft = b
	return
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if v&2 == 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if w&2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn7831(m, l0, l1+100)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if 0 < y {
		goto k
	}
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if O&1 == 0 {
		goto e
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if P&64 != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	m.StepsLeft = b - 1
	Fn7827(m, l0, Q, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn7818(m, l0, l1, 8)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	d = j
	g = z
	k = j
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = d + g
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < f {
		goto n
	}
	if 0 <= f {
		goto o
	}
	if f != -1 {
		e = g
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	K = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn7828(m, l0, J, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(n+d))) = -3
	e = n
b:
	o = k + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if o < N {
		d = d + 28
		g = e
		k = o
		goto m
	}
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	B = *(*int32)(unsafe.Add(a, uint32(c+20)))
	C = *(*int32)(unsafe.Add(a, uint32(c+24)))
	D = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn7830(m, l0, f, A, B, C, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	i = h + d
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F != -1 {
		*(*int32)(unsafe.Add(a, uint32(i))) = -2
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = -3
	e = h
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn7829(m, l0, G, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(l+d))) = -2
	e = l
	goto b
}
func Fn7855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, n, o, D, E, F, i, j, p, G, d, f, H, q, r int32
	var I, s, J, K, L, N, O, g, h, t, u, v, P, k, Q, w int32
	var l, x, y, z, A, R, S, T, U, e, V, W, X, Y, B, Z int32
	var aa int32
	_, _ = N, W
	C = m.G0
	c = C - 1536
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if n&2 != 0 {
		goto e
	}
	if n&4 != 0 {
		e = 8569460
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if o&2 == 0 {
		goto f
	}
	D = base.I32_rem_u_s(l2, int32(3))
	if D|base.B2i32(768 < uint32(l2)) != 0 {
		e = 8575918
		goto b
	}
	if o != 3 {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	i = int32(1) << (uint(F) % 32)
h:
	j = 3
	p = c + 768
	G = base.I32_div_u_s(l2&65535, j)
	if uint32(i*j) < uint32(l2) {
		goto i
	}
	d = G
j:
	f = d * 3
	m.StepsLeft = b - 1
	Fn7833(m, l0, p, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	r = 768
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if I&32 != 0 {
		goto k
	}
	s = base.B2i32(q&2048 == 0)
l:
	if s == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	K = Fn2088(m, J, p, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = K
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	m.StepsLeft = b - 1
	N = Fn7840(m, l0, l2-f, base.B2i32(L != 3))
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	g = 0
	if d != 1 {
		goto m
	}
	x = g
	y = g
n:
	z = c + y*3
	A = c + 768 + x
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(A+1))))
	*(*uint16)(unsafe.Add(a, uint32(z)+1)) = uint16(S)
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = T | 2
	m.StepsLeft = b - 1
	Fn7803(m, l0, l1, c, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	B = j
o:
	m.G0 = c + 1536
	m.StepsLeft = b
	return B
p:
	m.StepsLeft = b - 1
	Fn7839(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7791(m, l0, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if V == 3 {
		goto p
	}
	m.StepsLeft = b - 1
	W = Fn7840(m, l0, l2, 1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7795(m, l0, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	B = 0
	goto o
e:
	e = 8541114
	goto b
f:
	e = 8639249
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if E&67108896 != 0 {
		e = 8569460
		goto b
	}
	i = 256
	goto h
i:
	d = i
	goto j
a:
	m.StepsLeft = b
	return 0
k:
	s = base.B2i32(q&r != r)
	goto l
m:
	h = g
	t = g
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = h + c
	v = c + 768 + h
	P = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(P)
	k = 2
	Q = *(*int32)(unsafe.Add(a, uint32(v+k)))
	*(*int32)(unsafe.Add(a, uint32(u+k))) = Q
	w = h + 6
	l = t + k
	if d&-2 != l {
		h = w
		t = l
		goto q
	}
	if d&1 == 0 {
		goto d
	}
	x = w
	y = l
	goto n
}
func Fn7897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, e, f, t, g, u, v, h, i, w, j, x, y, k, l, z int32
	var n, c, A, o, d, B, p, C, q, D, r, E, F, G, H, I int32
	var J, K, L, N int32
	if l1 != 0 {
		goto f
	}
	f = 8630942
g:
	m.StepsLeft = a - 1
	Fn7787(m, l0, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 1
h:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+780))
	if uint32(u) < uint32(l1) {
		goto i
	}
	h = g
j:
	if l2 != 0 {
		goto k
	}
	i = 8630913
l:
	m.StepsLeft = a - 1
	Fn7787(m, l0, i)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 1
m:
	x = *(*int32)(unsafe.Add(b, uint32(l0)+784))
	if uint32(x) < uint32(l2) {
		goto n
	}
	k = j
o:
	if l3&31 != 0 {
		goto p
	}
	l = 0
q:
	if l == 0 {
		goto r
	}
	n = k
s:
	c = l4 & -5
	if base.B2i32(c != 1)&base.B2i32(uint32(l4) <= 6) == 0 {
		goto t
	}
	o = n
u:
	d = 0
	if base.B2i32(base.B2i32(l4 == 3)&base.B2i32(9 <= l3) == d)&(base.B2i32(base.B2i32(l4 == 4)|base.B2i32(c == 2) == d)|base.B2i32(7 < l3)) == d {
		goto v
	}
	p = o
w:
	if 2 <= l5 {
		goto x
	}
	q = p
y:
	if l6 != 0 {
		goto z
	}
	r = q
A:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+217)))
	if E&16 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+744))
	if F == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8507258)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	if l7 == 0 {
		goto d
	}
	if l7 != 64 {
		goto e
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)+744))
	if base.B2i32(H&4 == 0)|base.B2i32(c != 2) != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(b, uint32(l0)+216))
	if I&4096 == 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8631100)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+217)))
	if K&16 == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8631130)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn7785(m, l0, 8610469)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l1 < 0 {
		goto B
	}
	e = 0
C:
	if uint32((l1+7)&-8) < 536870905 {
		g = e
		goto h
	}
	f = 8543474
	goto g
B:
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8631045)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		e = 1
		goto C
	}
a:
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8630845)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 1
	goto j
k:
	if 0 <= l2 {
		j = h
		goto m
	}
	i = 8630884
	goto l
n:
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8630805)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 1
	goto o
p:
	l = base.B2i32(base.I32_popcnt(l3) == 1)
	goto q
r:
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8631019)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 1
	goto s
t:
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8631073)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = 1
	goto u
v:
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8630970)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = 1
	goto w
x:
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8631195)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 1
	goto y
z:
	m.StepsLeft = a - 1
	Fn7787(m, l0, 8631160)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 1
	goto A
D:
	m.StepsLeft = a
	return
d:
	if r == 0 {
		goto D
	}
	goto b
	goto b
}
func Fn8050(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, R, c, S, B, T, i, d, U, V, j, W, C, D, u, v int32
	var E, F, X, Y, G, k, H, l, I, Z, w, J, aa, x, ab, n int32
	var o, p, q, r, ac, ad, K, ae, af, ag, s, ah, y, ai, aj, ak int32
	var f, z, g, L, al, am, h, an, ao, ap, N, aq, O, P, ar, Q int32
	var t, as, at, au, av, A, aw, ax, ay int32
	e = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != 2 {
		goto g
	}
	i = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[95]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 8 {
		goto h
	}
	w = d
i:
	J = 1
	if w == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	n = J
	o = i
	p = e
	q = aa + 16
	r = 3
b:
	m.StepsLeft = b - 1
	Fn672(m, r, n, q, p, o)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
k:
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	K = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if K == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	ag = *(*int32)(unsafe.Add(a, uint32(af-40)))
	m.StepsLeft = b - 1
	s = Fn4981(m, K, 4, 0)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	ai = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(y)+20))
	f = aj
	z = ak
	g = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 0 {
		goto n
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if L != 0 {
		goto o
	}
	N = g
p:
	f = f + (ai<<1&8 ^ 24)
	z = z - 1
	g = N
	goto m
g:
	B = 2
	m.StepsLeft = b - 1
	Fn671(m, B, B)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		n = 0
		o = e
		p = e
		q = e
		r = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	x = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 7 {
		goto k
	}
	n = 2
	o = x
	p = 6
	q = e
	r = 9
	goto b
h:
	if d == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if j == d {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if W&1 != 0 {
		goto q
	}
	G = j
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(k == d)
	if k == d {
		l = H
		goto e
	}
	if k != 0 {
		G = k
		goto r
	}
	l = H
e:
	I = l
s:
	if I != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[95]))
	w = Z
	goto i
q:
	C = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if C == 0 {
		goto t
	}
	D = C + 1
	u = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = D - 1
	E = 0
	F = base.B2i32(v != E)
	if v == E {
		l = F
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+288))
	Y = *(*int32)(unsafe.Add(a, uint32(X+u)))
	if Y != d {
		D = v
		u = u + 4
		goto u
	}
	l = F
	goto e
t:
	I = 0
	goto s
j:
	n = J
	o = i
	p = 18
	q = e
	r = 9
	goto b
l:
	m.StepsLeft = b - 1
	Fn684(m, 2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
n:
	m.StepsLeft = b - 1
	Fn7745(m, ag, s, g)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, s)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
v:
	m.StepsLeft = b - 1
	Fn4930(m, s)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if O == 10 {
		goto w
	}
	Q = h
	t = O
x:
	if t == 0 {
		goto y
	}
	if t == 8 {
		goto z
	}
	m.StepsLeft = b - 1
	av = Fn667(m, t)
	a = m.M
	b = m.StepsLeft
	A = av
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b - 1
	Fn678(m, 2, 8497544, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
o:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(al)
	if L == 10 {
		goto A
	}
	h = f
B:
	m.StepsLeft = b - 1
	an = Fn4654(m, h, c+15)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if ap != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s+g<<2))) = an
	N = g + 1
	goto p
A:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	h = am + 8
	goto B
w:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	Q = P + 8
	t = ar
	goto x
y:
	A = 8510066
	goto f
z:
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = au + 16
	goto f
}
func Fn8359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, h, c, u, v, w, x, y, q, z, f, d, A, B, C, D int32
	var E, F, G, k, H, I, J, K, L, N, O, P, r, e, Q, l int32
	var R, S, T, n, U, g, V, s, W, i, j, o, X, Y, p, Z int32
	var aa, ab, ac, ad int32
	_, _ = F, K
	t = m.G0
	h = t - 1024
	m.G0 = h
	m.StepsLeft = a - 1
	c = Fn8350(m, l1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	if l5 == 0 {
		f = 0
		goto c
	}
	m.StepsLeft = a - 1
	w = Fn10596(m, l2)
	b = m.M
	a = m.StepsLeft
	if w != l3 {
		goto f
	}
	y = *(*int32)(unsafe.Add(b, _consts[44]))
	m.StepsLeft = a - 1
	q = Fn3160(m, l2, 8608286, 8, 0, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if q != 0 {
		f = q
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
b:
	m.G0 = h + 1024
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn679(m, 1, 8506232, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
c:
	m.StepsLeft = a - 1
	d = Fn8360(m, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, d, l6)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, _consts[6]))
	if D != 0 {
		goto g
	}
	if l5 != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[O].(func(*base.Module, int32, int32, int32))(m, d, l2, l3)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	e = Fn4978(m, r&-8+24)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	l = e + 16
	R = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	m.T0[R].(func(*base.Module, int32, int32))(m, l, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8361(m, c, d)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if l4 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	g = Fn4981(m, n, 2, 24)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = n << 1
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	s = g + 16
	W = *(*int32)(unsafe.Add(b, uint32(c)+32))
	i = s
	j = l
	o = W
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o != 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(b, uint32(c)+32))
	ac = 0
	*(*uint8)(unsafe.Add(b, uint32(s+ab<<1))) = uint8(ac)
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	goto b
f:
	m.StepsLeft = a - 1
	Fn679(m, 2, 8447528, 0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	Fn8361(m, c, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	F = Fn3120(m, f, 3)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	k = Fn3126(m, f, h, 1024)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < k {
		goto l
	}
	m.StepsLeft = a - 1
	K = Fn3120(m, f, 3)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 0 <= k {
		goto h
	}
	m.StepsLeft = a - 1
	Fn8361(m, c, d)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 2
	goto b
l:
	I = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, d, h, k)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	U = 0
	*(*uint8)(unsafe.Add(b, uint32(n+l))) = uint8(U)
	goto b
k:
	X = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(X)>>4))+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(Y)
	p = 1
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z&15)+uint32(_consts[96]))))
	*(*uint8)(unsafe.Add(b, uint32(i+p))) = uint8(aa)
	i = i + 2
	j = j + p
	o = o - p
	goto j
}
func Fn8424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	k := m.StepsLeft
	b := m.M
	var r, s, t, f, a, c, d, l, e, o, u, v, w, n, x, g int32
	var y, p, z, A, q, B, h, i, j, C int32
	r = *(*int32)(unsafe.Add(b, uint32(l4)))
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	t = *(*int32)(unsafe.Add(b, uint32(l1)))
	f = s
	a = l2
	c = int32(uint32(r) >> 8)
	d = r & 255
	l = t
e:
	k--
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	if base.B2i32(l2+l3<<2-a < 9)|base.B2i32(uint32(s+t) <= uint32(f)) == 0 {
		goto f
	}
	if l == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = d&255 | c<<8
	n = a
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = l
	*(*int32)(unsafe.Add(b, uint32(l0))) = f
	m.StepsLeft = k
	return (n - l2) >> 2
a:
	C = 1
	f = f + C
	a = h
	c = i
	d = j
	l = l - C
	goto e
d:
	if o == 61 {
		h = a
		i = c
		j = d
		goto a
	}
	x = e - 65
	if uint32(x&255) <= 25 {
		g = x
		goto b
	}
	if uint32((e-97)&255) <= 25 {
		goto h
	}
	if uint32((e-48)&255) <= 9 {
		goto i
	}
	switch o - 43 {
	case 0:
		g = 62
		goto b
	default:
	case 4:
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = -1
	h = a + 4
	i = c
	j = d
	goto a
k:
	if int32(1)<<(uint(u)%32)&8388627 != 0 {
		h = a
		i = c
		j = d
		goto a
	}
	goto d
f:
	e = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	o = e & 255
	u = o - 9
	if uint32(u) <= 23 {
		goto k
	}
	goto d
g:
	if d == 12 {
		w = 4
		*(*int32)(unsafe.Add(b, uint32(a))) = int32(uint32(c)>>(uint(w)%32)) & 255
		n = a + w
		goto c
	}
	if d != 18 {
		n = a
		goto c
	}
	v = 255
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = int32(uint32(c)>>2) & v
	*(*int32)(unsafe.Add(b, uint32(a))) = int32(uint32(c)>>10) & v
	n = a + 8
	goto c
b:
	y = 6
	p = c << (uint(y) % 32)
	z = g | p
	A = d + y
	if A != 24 {
		h = a
		i = z
		j = A
		goto a
	}
	q = 255
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = z & q
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = int32(uint32(p)>>8) & q
	*(*int32)(unsafe.Add(b, uint32(a))) = int32(uint32(p)>>16) & q
	B = 0
	h = a + 12
	i = B
	j = B
	goto a
h:
	g = e - 71
	goto b
i:
	g = e + 4
	goto b
j:
	g = 63
	goto b
}
func Fn8444(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, q, r, s, t, u, k, v, w, x, y, z, A, B, C int32
	var D, g, E, F, G, H, I, J, K, L, N, O, P, Q, R, l int32
	var n, h, S, T, i, o, U, V, W, X, j, p, Y, Z, aa, ab int32
	var ac, ad, ae, af, e, d int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if f&255 == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	if c != 10 {
		goto f
	}
g:
	k = -1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, 13, v)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		d = k
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, 10, z)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 0 {
		d = k
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = D & -65281
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = e
h:
	d = 0
b:
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b
	return -1
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	e = f | 1
	goto c
i:
	if c == 13 {
		goto h
	}
	if 18177 <= uint32(f&63488) {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(c != 61)&base.B2i32(4294967168 < uint32(c-128)) == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	ad = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = af + 256
	goto c
f:
	if c == 0 {
		goto m
	}
	if base.B2i32(l0 == 10)|base.B2i32(c != 13) != 0 {
		goto i
	}
	goto g
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, 0, q)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = u & -65281
	goto c
a:
	m.StepsLeft = b
	return 0
j:
	g = -1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, 61, E)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 0 {
		d = g
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 13, I)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 0 {
		d = g
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, 10, N)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 0 {
		d = g
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = R & -65281
	goto k
l:
	h = -1
	m.StepsLeft = b - 1
	S = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 61, l)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S < 0 {
		d = h
		goto b
	}
	i = int32(uint32(c)>>4) & 15
	if uint32(i) < 10 {
		goto n
	}
	o = i + 55
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, o, U)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		d = h
		goto b
	}
	j = c & 15
	if uint32(j) < 10 {
		goto p
	}
	p = j + 55
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, p, Y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa < 0 {
		d = h
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	e = ac + 768
	goto c
n:
	o = i | 48
	goto o
p:
	p = j | 48
	goto q
}
func Fn8481(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	e := m.M
	var c, h, a, b, g, i, w, j, n, o, p, q, k, x, l, r int32
	var s, t, u, v, y, z, d int32
	c = 0
	h = l0 + l1
	a = l0
	b = c
b:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if uint32(h) <= uint32(a) {
		goto c
	}
	g = a + 1
	i = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	switch i - 14 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	if i != 27 {
		goto f
	}
	if base.B2i32(b == 5)|base.B2i32(h-g < 2) != 0 {
		d = c
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(e, uint32(a)+1)))
	switch w - 36 {
	case 0:
		goto g
	default:
		d = c
	case 4:
		goto h
	}
a:
	m.StepsLeft = f
	return d
c:
	d = base.B2i32(b == 0)
	goto a
f:
	l = base.I32_extend8_s(i)
	if base.B2i32(1 < uint32(b-3))|base.B2i32(93 < uint32((l-33)&255)) == 0 {
		goto i
	}
	if base.B2i32(uint32((l+95)&255) < 63)|base.B2i32(0 <= l) != 0 {
		a = g
		goto b
	}
	d = c
	goto a
e:
	if b == 5 {
		a = g
		b = 0
		goto b
	}
	d = c
	goto a
d:
	if b == 0 {
		a = g
		b = 5
		goto b
	}
	m.StepsLeft = f
	return 0
h:
	k = a + 3
	x = int32(*(*uint8)(unsafe.Add(e, uint32(a)+2)))
	switch x - 66 {
	case 0, 6:
		goto j
	default:
		d = c
		goto a
	case 7:
		goto k
	case 8:
		a = k
		b = 1
		goto b
	}
g:
	j = 3
	n = a + j
	o = int32(*(*uint8)(unsafe.Add(e, uint32(a)+2)))
	if o&253 == 64 {
		a = n
		b = j
		goto b
	}
	if base.B2i32(n == h)|base.B2i32(o != 40) != 0 {
		d = c
		goto a
	}
	p = a + 4
	q = int32(*(*uint8)(unsafe.Add(e, uint32(a)+3)))
	if q&253 == 64 {
		a = p
		b = j
		goto b
	}
	if q == 68 {
		a = p
		b = 4
		goto b
	}
	d = c
	goto a
j:
	a = k
	b = 0
	goto b
k:
	a = k
	b = 2
	goto b
i:
	if g == h {
		d = c
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(e, uint32(a)+1)))
	if 93 < uint32((r-33)&255) {
		d = c
		goto a
	}
	s = a + 2
	t = i*94 + r
	u = t - 3135
	v = t - 3102
	if b == 3 {
		goto l
	}
	if 7243 < uint32(v) {
		d = c
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(e, uint32(u<<1)+uint32(_consts[97]))))
	if z != 0 {
		a = s
		b = 4
		goto b
	}
	d = c
	goto a
l:
	if 7840 < uint32(v) {
		d = c
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(e, uint32(u<<1)+uint32(_consts[98]))))
	if y != 0 {
		a = s
		b = 3
		goto b
	}
	d = c
	goto a
}
func Fn8534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, y, n, z, h, A, r, s, c, t, q, e, B, o, C int32
	var i, D, u, v, p, f, j, E, w, F, G, H, I, g, k, J int32
	var x, K, L, N, O int32
	_, _ = A, D
	l = l0 + l1
	d = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l) <= uint32(d) {
		c = d
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if uint32((y+1)&255) <= 129 {
		goto f
	}
	n = l - d
	if n == 1 {
		c = d
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if uint32((z-48)&255) < 10 {
		goto g
	}
	h = 2
h:
	A = base.B2i32(uint32(h) <= uint32(n))
	if uint32(h) <= uint32(n) {
		goto i
	}
	r = 0
j:
	s = d + r
	if uint32(h) <= uint32(n) {
		d = s
		goto a
	}
	c = s
b:
	if uint32(l3) < uint32(l+l2) {
		goto k
	}
	t = l2
l:
	q = c + t
	if uint32(q) < uint32(l3) {
		goto m
	}
	g = l3 - c
	if 2 <= uint32(g) {
		goto n
	}
	if c == l3 {
		goto o
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	O = *(*int32)(unsafe.Add(b, uint32(N<<2)+uint32(_consts[12])))
	m.StepsLeft = a
	return O
f:
	d = d + 1
	goto a
g:
	h = 4
	goto h
i:
	r = h
	goto j
k:
	t = l3 - l
	goto l
m:
	e = c
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(q) <= uint32(e) {
		p = e
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if uint32((B+1)&255) <= 129 {
		goto p
	}
	o = q - e
	if o == 1 {
		p = e
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if uint32((C-48)&255) < 10 {
		goto q
	}
	i = 2
r:
	D = base.B2i32(uint32(i) <= uint32(o))
	if uint32(i) <= uint32(o) {
		goto s
	}
	u = 0
t:
	v = e + u
	if uint32(i) <= uint32(o) {
		e = v
		goto c
	}
	p = v
d:
	f = p - c
	if 2 <= uint32(f) {
		goto u
	}
	if c == p {
		goto v
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	I = *(*int32)(unsafe.Add(b, uint32(H<<2)+uint32(_consts[12])))
	m.StepsLeft = a
	return I
p:
	e = e + 1
	goto c
q:
	i = 4
	goto r
s:
	u = i
	goto t
u:
	m.StepsLeft = a - 1
	j = Fn4981(m, f, 1, 24)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(j))) = 94489280513
	w = j + 16
	if f != 0 {
		goto w
	}
x:
	F = 0
	*(*uint8)(unsafe.Add(b, uint32(f+w))) = uint8(F)
	m.StepsLeft = a
	return j
e:
	m.StepsLeft = a
	return 0
w:
	base.MemoryCopy(m, w, c, f)
	goto x
v:
	G = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a
	return G
n:
	m.StepsLeft = a - 1
	k = Fn4981(m, g, 1, 24)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = 94489280513
	x = k + 16
	if g != 0 {
		goto y
	}
z:
	K = 0
	*(*uint8)(unsafe.Add(b, uint32(g+x))) = uint8(K)
	m.StepsLeft = a
	return k
y:
	base.MemoryCopy(m, x, c, g)
	goto z
o:
	L = *(*int32)(unsafe.Add(b, _consts[13]))
	m.StepsLeft = a
	return L
}
func Fn8540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var p, b, q, r, s, t, i, f, d, g, e, h, j, u, v, w int32
	var x, y, z, A, l, B, C, n, o, D, k, E, F int32
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	m.StepsLeft = c - 1
	s = Fn8421(m, l2, b+12, b+8, l1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto c
	}
	i = l0
	f = l1 + 1
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if f != 1 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = F
c:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(d) <= 1105 {
		goto g
	}
	g = d << 1
	if uint32(d+-8192) <= 1602 {
		e = g + 11491168
		goto a
	}
	if uint32(d-12032) <= 1237 {
		e = g + 11486704
		goto a
	}
	if uint32(d-19712) <= 21156 {
		e = g + 11473824
		goto a
	}
	if uint32(d-64000) <= 13 {
		e = g + 11427568
		goto a
	}
	if 485 < uint32(d-65024) {
		goto h
	}
	e = g + 11425552
a:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if h != 0 {
		goto i
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = v
	m.StepsLeft = c - 1
	Fn8668(m, d, 4554, l2)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	m.StepsLeft = c - 1
	z = Fn8421(m, l2, b+12, b+8, f-2)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto c
	}
k:
	i = i + 4
	f = f - 1
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	goto k
i:
	if uint32(h) <= 128 {
		goto l
	}
	m.StepsLeft = c - 1
	B = Fn8421(m, l2, b+12, b+8, f)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = 8
	D = h<<(uint(o)%32) | int32(uint32(h)>>(uint(o)%32))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(D)
	k = n + 2
	goto d
g:
	e = d<<1 + 11505328
	goto a
j:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(u)
	k = j + 1
	goto d
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(h)
	k = l + 1
	goto d
}
func Fn8557(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, h, d, v, n, o, p, i, q, e, w, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, r, f, g, s, N, O int32
	var P, Q, R, S, T, U, V, t, j, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, k, u, ai, aj, ak, c int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if base.B2i32(h&15 != 1)|base.B2i32(24 < uint32(l)) != 0 {
		goto e
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[99]))))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(v)))
	if n != 30 {
		goto f
	}
	q = 128
	f = int32(uint32(d)>>8) | q
	g = d&127 | q
c:
	s = -1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, f, N)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 0 {
		c = s
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, g, R)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		c = s
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = V
g:
	if t&65280 != 0 {
		goto h
	}
d:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == k {
		c = k
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	aj = m.T0[u].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = aj
b:
	m.StepsLeft = b
	return c
e:
	t = h
	goto g
i:
	if h&65280 != 512 {
		goto j
	}
k:
	r = 127
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 512
	f = int32(uint32(d)>>8) & r
	g = d & r
	goto c
f:
	if n != 37 {
		goto i
	}
	o = 1
	p = (int32(uint32(d)>>8)-o)>>(uint(o)%32) + 113
	i = d & 255
	if d&256 != 0 {
		f = p
		g = i - base.B2i32(uint32(i) < 96) + 32
		goto c
	}
	f = p
	g = i + 126
	goto c
j:
	e = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, 27, w)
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
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, 36, A)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C < 0 {
		c = e
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, 40, E)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 0 {
		c = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 81, I)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 0 {
		c = e
		goto b
	}
	goto k
a:
	m.StepsLeft = b
	return 0
h:
	j = -1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, 27, W)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 0 {
		c = j
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, 40, aa)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 0 {
		c = j
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, 66, ae)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		c = j
		goto b
	}
	goto d
	goto d
}
func Fn8609(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, d, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, c int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	d = -1
	switch f - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
c:
	c = 0
a:
	m.StepsLeft = b
	return c
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>12)&63)+uint32(_consts[100]))))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac < 0 {
		c = d
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&63)+uint32(_consts[100]))))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, ae, af)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah < 0 {
		c = d
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e&63)+uint32(_consts[100]))))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, aj, ak)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am < 0 {
		c = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, 45, ao)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq < 0 {
		c = d
		goto a
	}
	goto c
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>14)&63)+uint32(_consts[100]))))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, A, B)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D < 0 {
		c = d
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>8)&63)+uint32(_consts[100]))))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, F, G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I < 0 {
		c = d
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>2)&63)+uint32(_consts[100]))))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, K, L)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O < 0 {
		c = d
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e<<4&48)+uint32(_consts[100]))))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, Q, R)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T < 0 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, 45, V)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if 0 <= X {
		goto c
	}
	c = d
	goto a
d:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&63)+uint32(_consts[100]))))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, g, h)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		c = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&63)+uint32(_consts[100]))))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l, n)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p < 0 {
		c = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e<<2&60)+uint32(_consts[100]))))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, r, s)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u < 0 {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, 45, w)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if 0 <= y {
		goto c
	}
	c = d
	goto a
b:
	m.StepsLeft = b
	return 0
}
func Fn8714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, T, n, U, V, r, W, X, Y, Z, d, f, o, e, s, F int32
	var t, aa, ab, c, p, ac, G, H, u, v, w, x, ad, ae, I, J int32
	var y, af, K, q, z, A, ag, B, C, ah, L, D, ai, N, aj, ak int32
	var al, O, am, P, Q, g, h, i, an, ao, R, ap, j, k, l, aq int32
	var S int32
	E = 0
	T = m.G0
	n = T - 16
	m.G0 = n
	U = *(*int32)(unsafe.Add(b, _consts[101]))
	V = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	r = Fn4986(m, U+V, 4)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = r
	f = Y
	o = E
	e = E
	s = Z
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if s != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = r
	*(*int32)(unsafe.Add(b, uint32(l2))) = e
	S = 0
j:
	m.G0 = n + 16
	m.StepsLeft = a
	return S
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4930(m, r)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	S = -1
	goto j
i:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if F != 6 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(b, uint32(f)))
	c = 0
	p = ab
l:
	ac = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if ac != 4 {
		goto d
	}
	G = p + 16
	H = 8481017
	if G == H {
		goto m
	}
	u = G
	v = H
	w = 4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == 0 {
		goto o
	}
	x = 1
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(ae)+uint32(_consts[85]))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(ad)+uint32(_consts[85]))))
	if I == J {
		u = u + x
		v = v + x
		w = w - x
		goto n
	}
	y = I - J
e:
	if y != 0 {
		goto d
	}
	if o != 0 {
		P = d
		Q = e
		goto f
	}
	af = *(*int32)(unsafe.Add(b, _consts[102]))
	K = *(*int32)(unsafe.Add(b, _consts[101]))
	q = d
	z = K
	A = af
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z == 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(b, uint32(A)))
	B = 12617728
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(B)))
	if C != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(b, uint32(q))) = C
	L = 4
	q = q + L
	z = z - 1
	A = A + L
	goto p
c:
	d = j
	f = f + (X<<1&8 ^ 24)
	o = k
	e = l
	s = s - 1
	goto h
k:
	if F == 0 {
		j = d
		k = o
		l = e
		goto c
	}
	m.StepsLeft = a - 1
	t = Fn4668(m, f)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if t != 0 {
		c = t
		p = t
		goto l
	}
	goto b
g:
	if c == 0 {
		j = g
		k = h
		l = i
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if an&64 != 0 {
		j = g
		k = h
		l = i
		goto c
	}
	ao = *(*int32)(unsafe.Add(b, uint32(c)))
	R = ao - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = R
	if R != 0 {
		j = g
		k = h
		l = i
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = g
	k = h
	l = i
	goto c
f:
	g = P
	h = 1
	i = Q
	goto g
q:
	P = q
	Q = e + K
	goto f
d:
	D = p + 16
	m.StepsLeft = a - 1
	ai = Fn10596(m, D)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	N = Fn8655(m, D, ai)
	b = m.M
	a = m.StepsLeft
	if N == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = N
	g = d + 4
	h = o
	i = e + 1
	goto g
m:
	y = 0
	goto e
o:
	y = 0
	goto e
s:
	ah = *(*int32)(unsafe.Add(b, uint32(C)))
	if ah != ag {
		B = B + 4
		goto r
	}
	goto t
u:
	*(*int32)(unsafe.Add(b, uint32(n))) = D
	m.StepsLeft = a - 1
	Fn679(m, l3, 8713215, n)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if ak&64 != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(b, uint32(c)))
	O = al - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = O
	if O != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8736(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, j, R, k, S, T, s, t, U, e, l, V, W, u, v, X int32
	var n, Y, w, x, y, Z, c, z, o, A, B, C, aa, ab, f, g int32
	var h, ac, D, E, ad, ae, F, af, ag, i, G, ah, H, ai, I, J int32
	var p, q, r, K, L, N, O, aj, P, ak, Q int32
	d = 0
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(j-5) <= 4294967292 {
		goto h
	}
	k = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if S == 6 {
		goto i
	}
	s = 1
	m.StepsLeft = a - 1
	t = Fn689(m, k, s)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if t == 0 {
		I = k
		J = s
		goto d
	}
	e = t
j:
	l = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if V == 6 {
		goto k
	}
	u = 2
	m.StepsLeft = a - 1
	v = Fn689(m, l, u)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if v == 0 {
		I = l
		J = u
		goto d
	}
	n = v
l:
	if j == 2 {
		f = d
		g = d
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch Y - 2 {
	case 0:
		goto m
	case 1:
		c = 1
		goto e
	default:
	}
	w = 3
	x = l0 + 80
	m.StepsLeft = a - 1
	y = Fn693(m, x, w)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if y == 2 {
		p = x
		q = 2
		r = w
		goto c
	}
	c = base.B2i32(y != 0)
e:
	z = 0
	if j != 4 {
		f = z
		g = c
		goto b
	}
	o = l0 + 96
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+104)))
	if A != 6 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(b, uint32(o)))
	f = ab
	g = c
b:
	m.StepsLeft = a - 1
	h = Fn8721(m, f, 4)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if h != 0 {
		goto o
	}
p:
	m.StepsLeft = a
	return
f:
	ak = *(*int32)(unsafe.Add(b, uint32(P)+4))
	if ak&64 != 0 {
		goto q
	}
	Q = 262
r:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = Q
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn672(m, O, N, 0, L, K)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn671(m, 2, 4)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		K = d
		L = d
		N = d
		O = 1
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	K = p
	L = q
	N = r
	O = 9
	goto g
d:
	p = I
	q = 4
	r = J
	goto c
i:
	T = *(*int32)(unsafe.Add(b, uint32(k)))
	e = T
	goto j
k:
	W = *(*int32)(unsafe.Add(b, uint32(l)))
	n = W
	goto l
m:
	c = 0
	goto e
n:
	if A == 1 {
		f = z
		g = c
		goto b
	}
	B = 4
	m.StepsLeft = a - 1
	C = Fn689(m, o, B)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if C != 0 {
		f = C
		g = c
		goto b
	}
	p = o
	q = 5
	r = B
	goto c
o:
	D = (l2 - 2) & -3
	if uint32(l2-3) <= 1 {
		goto s
	}
	F = 0
	m.StepsLeft = a - 1
	af = Fn8727(m, e, n, h, F, base.B2i32(D == F))
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	i = af
t:
	if uint32(i) <= 4294967279 {
		goto u
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto p
s:
	E = 0
	m.StepsLeft = a - 1
	ad = Fn8733(m, base.B2i32(D == E), e, n, E, h)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	i = ad
	goto t
u:
	if g != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	H = Fn8737(m, e, i, -1, h)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = H
	P = H
	goto f
v:
	m.StepsLeft = a - 1
	G = Fn8737(m, e, 0, i, h)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = G
	P = G
	goto f
q:
	Q = 6
	goto r
}
func Fn8920(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, i, g, l, n, B, C, D, o, E, F, f, G, p, q int32
	var r, H, j, s, I, h, J, d, K, e, L, c, N, O, k, P int32
	var Q, R, S, T, t, U, u, V, v, W, w, X, x, Y, y, Z int32
	var aa int64
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = i - 88
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l == 0 {
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i-76))))
	if C&4 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	d = Fn8917(m, g)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	e = Fn8914(m, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+80))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 == 0 {
		goto j
	}
k:
	k = 16
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn4499(m, e+k, P, d+k, Q, c+k, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&64 != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	u = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&64 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	w = W - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto c
	}
	if v&128 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto d
	}
	if x&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
g:
	n = 0
	m.StepsLeft = b - 1
	Fn4470(m, n, 8591515, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(i-84)))
	o = *(*int32)(unsafe.Add(a, uint32(l+D*40)))
	E = *(*int32)(unsafe.Add(a, uint32(o)+64))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	m.StepsLeft = b - 1
	f = m.T0[F].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
		m.StepsLeft = b
		return
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p&65280 == 0 {
		h = f
		goto e
	}
	if p&255 == 10 {
		goto o
	}
	j = f
p:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	h = j
e:
	aa = *(*int64)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l1))) = aa
	m.StepsLeft = b
	return
o:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = q + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if H == 0 {
		h = r
		goto e
	}
	j = r
	goto p
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	goto k
l:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
m:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto c
n:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn8921(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, x, h, i, k, l, y, z, n, A, o, B, C, D int32
	var E, g, F, G, H, I, e, f, J, d, K, L, j, N, O, P int32
	var Q, R, p, S, q, T, r, U, s, V, t, W, u, X, Y int32
	var Z int64
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = h - 88
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(h-84)))
	n = *(*int32)(unsafe.Add(a, uint32(k+z*40)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+64))
	o = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if o != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h-76))))
	if C&8 != 0 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E == 6 {
		goto l
	}
	m.StepsLeft = b - 1
	H = Fn4671(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
f:
	m.StepsLeft = b - 1
	f = Fn8914(m, i)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+80))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 == 0 {
		goto m
	}
n:
	j = 16
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Q = Fn4499(m, f+j, N, e+j, O, d+j, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p&64 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	q = S - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto b
	}
	if p&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	s = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto c
	}
	if r&128 != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&64 != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	u = W - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto d
	}
	if t&128 != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return
h:
	l = 0
	m.StepsLeft = b - 1
	Fn4470(m, l, 8591515, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
i:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, n, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto j
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	Z = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Z
	goto e
l:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if F&64 != 0 {
		e = g
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
	e = g
	goto f
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
	goto n
o:
	m.StepsLeft = b - 1
	Fn10608(m, e)
	a = m.M
	b = m.StepsLeft
	goto b
p:
	m.StepsLeft = b - 1
	Fn10608(m, f)
	a = m.M
	b = m.StepsLeft
	goto c
q:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn9078(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, y, S, T, U, g, V, h, W, z, A, p, q, B, C int32
	var X, Y, D, j, E, k, F, Z, aa, ab, ac, ad, l, ae, f, d int32
	var af, e, r, s, t, u, G, H, ag, n, I, ah, o, J, ai, aj int32
	var ak, K, L, al, am, i, v, w, an, N, ao, ap, aq, O, x, ar int32
	var as, P, at, Q, au int32
	R = m.G0
	c = R - 48
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	T = Fn709(m, S, 8719337, c+16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if g == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[103]))
	if g == h {
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if W&1 != 0 {
		goto g
	}
	D = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(j == h)
	if j == h {
		k = E
		goto e
	}
	if j != 0 {
		D = j
		goto h
	}
	k = E
e:
	F = k
i:
	if F != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ab = *(*int32)(unsafe.Add(a, _consts[103]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	m.StepsLeft = b - 1
	Fn678(m, 1, 8500473, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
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
	m.StepsLeft = b - 1
	l = Fn9047(m, y-4168)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if f != 0 {
		goto j
	}
k:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(f+e))) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if s == r {
		goto l
	}
	t = e + s
	u = r
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = u + (t - 1)
	if uint32(G) < uint32(e) {
		goto n
	}
	H = u - 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ag == 47 {
		u = H
		goto m
	}
	n = H
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = n + t
	if uint32(e) <= uint32(I) {
		goto p
	}
	aj = 46
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aj)
	i = 1
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	w = Fn9052(m, v)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	N = *(*int32)(unsafe.Add(a, uint32(v)+188))
	ao = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ap = *(*int32)(unsafe.Add(a, _consts[103]))
	if ao != ap {
		goto q
	}
	m.StepsLeft = b - 1
	Fn9056(m, w-4168, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P&64 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = at - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto b
	}
	if P&128 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
f:
	V = *(*int32)(unsafe.Add(a, uint32(y-4136)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	goto d
g:
	z = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if z == 0 {
		goto t
	}
	A = z + 1
	p = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = A - 1
	B = 0
	C = base.B2i32(q != B)
	if q == B {
		k = C
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+288))
	Y = *(*int32)(unsafe.Add(a, uint32(X+p)))
	if Y != h {
		A = q
		p = p + 4
		goto u
	}
	k = C
	goto e
t:
	F = 0
	goto i
j:
	base.MemoryCopy(m, e, l+16, f)
	goto k
l:
	i = 0
	goto c
n:
	am = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(am)
	i = 1
	goto c
v:
	K = s + o
	L = 1
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(e+K+L))) = uint8(al)
	i = K + L
	goto c
w:
	ak = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ak)
	i = 1
	goto c
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ah != 47 {
		n = n - 1
		goto o
	}
	o = n
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = o + t
	if uint32(J) < uint32(e) {
		goto w
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ai != 47 {
		goto v
	}
	o = o - 1
	goto x
q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aq&64 != 0 {
		goto y
	}
	O = 262
z:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = O
	x = 0
	m.StepsLeft = b - 1
	Fn3205(m, N, w, v, x, 1, c+32, x, x)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto r
y:
	O = 6
	goto z
s:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn9092(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, s, b, d, t, u, v, w, p, x, q, y, i, z, A, B int32
	var C, D, e, E, F, G, H, I, J, K, L, j, k, N, n, f int32
	var O, o, g, h, P, r, Q int32
	l = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	t = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(l)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 35
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	m.StepsLeft = c - 1
	v = Fn709(m, u, 8718432, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	p = d - 4128
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if x != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if z&64 == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d-4116))) = i
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d-4152))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(d-4120))) = C
	D = *(*int32)(unsafe.Add(a, _consts[105]))
	e = b + 24
	if e != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[106])) = D
	*(*int32)(unsafe.Add(a, _consts[107])) = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	m.StepsLeft = c - 1
	H = Fn9053(m, d-4168, G)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[107])) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, _consts[106])) = K
	if H == -1 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	j = *(*int32)(unsafe.Add(a, uint32(L)+96))
	m.StepsLeft = c - 1
	k = Fn10596(m, j)
	a = m.M
	c = m.StepsLeft
	if 2 <= uint32(k) {
		goto h
	}
	n = k
i:
	f = n
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 2 <= uint32(f) {
		goto k
	}
	o = base.B2i32(n != 0)
l:
	g = o - base.B2i32(o != 0)
	m.StepsLeft = c - 1
	h = Fn4978(m, g&-8+24)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	r = h + 16
	if g != 0 {
		goto m
	}
n:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(g+r))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(d-4160))) = h
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	q = 0
	m.StepsLeft = c - 1
	Fn4470(m, q, 8567953, q)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
d:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
	goto e
f:
	E = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	F = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	goto g
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k+j-1))))
	n = k - base.B2i32(N == 47)
	goto i
o:
	f = f - 1
	goto j
k:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f+j-1))))
	if O != 47 {
		goto o
	}
	o = f
	goto l
m:
	base.MemoryCopy(m, r, j, g)
	goto n
}
func Fn9093(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, g, q, r, s, t, j, u, k, e, v, w, x, y, z int32
	var A, f, B, C, D, d, h, E, F, G, H, i, I, J, K, L int32
	var N, l, O, n, P, o, Q, R int32
	var S, T int64
	p = m.G0
	c = p - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2097152
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	r = Fn709(m, q, 8508390, c+16)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(g-4128)))
	if t != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if k < 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	f = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 42949672960
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+26)) = uint8(C)
	T = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = T
	D = int32(*(*uint16)(unsafe.Add(a, _consts[109])))
	*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(D)
	d = f
d:
	*(*int32)(unsafe.Add(a, uint32(g-4152))) = d
	m.StepsLeft = b - 1
	h = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(F)
	G = 25207
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(G)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g-4116))) = h
	H = *(*int32)(unsafe.Add(a, _consts[105]))
	i = c + 20
	if i != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, _consts[106])) = H
	*(*int32)(unsafe.Add(a, _consts[107])) = 1
	m.StepsLeft = b - 1
	K = Fn9053(m, g-4168, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	n = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto b
	}
	if l&128 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	o = c + 20
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, _consts[107])) = Q
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, _consts[106])) = R
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8567953, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
f:
	m.StepsLeft = b - 1
	e = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(w)
	S = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = S
	x = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = x
	d = e
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	z = Fn4447(m, 0, 8603100, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto d
h:
	I = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	J = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J
	goto i
j:
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(g-4160))) = N
	goto k
l:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn9161(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, z, e, A, B, C, r, f, D, E, s, F, l, n, g int32
	var o, G, H, I, c, J, K, L, N, O, t, P, Q, R, S, T int32
	var U, u, V, W, X, Y, Z, v, aa, ab, ac, w, ad, ae, x, h int32
	var af, p, i, ag, ah, q, j, ai, aj, k, ak int32
	y = m.G0
	d = y - 16
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	B = Fn709(m, z, 8633190, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	r = -64
	f = e + r
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	s = e - 48
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	n = F
	o = 1
	l = n
	g = o
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(e-44)))
	if uint32(g-1) < uint32(G) {
		goto i
	}
	x = 0
	h = *(*int32)(unsafe.Add(a, uint32(f)+20))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if af&4 != 0 {
		goto j
	}
	q = 8
	j = x
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == h {
		k = h
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+q))))
	if aj != 0 {
		goto e
	}
	q = q + 24
	j = j + 1
	goto k
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if H == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	m.StepsLeft = b - 1
	K = Fn9162(m, E+r, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	if N != 0 {
		goto l
	}
	if K != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	S = Fn9155(m, f, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != -1 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	u = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W&-1008 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	if Y != 0 {
		goto b
	}
d:
	w = 1
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	ae = *(*int32)(unsafe.Add(a, uint32(e-56)))
	n = ad + (ae<<(uint(w)%32)&8^24)*g
	o = g + w
	l = n
	g = o
	goto h
l:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	t = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
f:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	v = Z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto g
o:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(e-20))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(e-40)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(e-16))) = k
	goto p
j:
	p = 8
	i = x
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == h {
		k = h
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+p))))
	if ah == 0 {
		p = p + 16
		i = i + 1
		goto q
	}
	k = i
	goto c
e:
	k = j
	goto c
	goto e
}
func Fn9241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, ai, c, aj, q, ak, B, C, D, E, al, F, am, an, G, r int32
	var ao, e, f, H, ap, s, I, J, aq, K, ar, L, N, i, j, O int32
	var t, P, Q, R, as, at, au, k, av, aw, ax, ay, S, az, h, aA int32
	var aB, T, aC, l, aD, U, aE, aF, g, V, W, aG, X, Y, Z, aH int32
	var d, aa, aI, aJ, u, v, aK, ab, w, ac, n, o, aL, ad, aM, aN int32
	var ae, x, af, y, z, aO, p, aP, ag, aQ int32
	var A, aR, aS int64
	_ = aI
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn4978(m, (ah-int32(uint32(ai^-1)>>30)&1)<<4+72)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	q = c + 24
	m.StepsLeft = b - 1
	Fn4356(m, q, l0)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C == B {
		goto b
	}
	D = c + 56
	E = C << 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if al&2 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if F == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, uint32(am+F)))
	G = an
h:
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ao != 1 {
		goto i
	}
	i = r
	j = D
	O = E
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(j))) = aS
	t = 16
	P = O - t
	if P != 0 {
		i = i + t
		j = j + t
		O = P
		goto j
	}
b:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	if l1 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	T = Fn9242(m)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	if l == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aD + 1
d:
	U = *(*int32)(unsafe.Add(a, _consts[113]))
	aE = *(*int32)(unsafe.Add(a, _consts[114]))
	aF = *(*int32)(unsafe.Add(a, _consts[115]))
	g = l0
	V = 1
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto m
	}
	X = 0
n:
	if V == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return q
a:
	m.StepsLeft = b
	return 0
c:
	G = l0 + 32
	goto h
i:
	e = r
	f = D
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 4
	ap = *(*int32)(unsafe.Add(a, uint32(e+H)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	I = 8
	J = *(*int32)(unsafe.Add(a, uint32(e+I)))
	*(*int32)(unsafe.Add(a, uint32(f+I))) = J
	*(*int32)(unsafe.Add(a, uint32(f+H))) = ap
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if J&65280 != 0 {
		goto r
	}
s:
	K = 12
	ar = *(*int32)(unsafe.Add(a, uint32(e+K)))
	*(*int32)(unsafe.Add(a, uint32(f+K))) = ar
	L = 16
	N = e + L
	if N != r+E {
		e = N
		f = f + L
		goto q
	}
	goto b
r:
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
	goto s
k:
	Q = l1 - 24
	if l2 != 0 {
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	h = az
u:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if h != 0 {
		goto v
	}
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	goto d
t:
	m.StepsLeft = b - 1
	R = Fn9242(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	k = au
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		ax = *(*int32)(unsafe.Add(a, uint32(c)))
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		h = ay
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	Fn9205(m, R, k+8)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = av
	goto x
v:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aA + 1
	goto w
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = aQ
	V = 0
	goto l
m:
	if g == aF {
		goto z
	}
	if g != aE {
		goto A
	}
	W = 4
B:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W | aG
A:
	if g != U {
		goto y
	}
	X = U
	goto n
z:
	W = 6
	goto B
o:
	Y = 0
	Z = l0 + 44
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	d = *(*int32)(unsafe.Add(a, uint32(aH)+304))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa == Y {
		goto C
	}
	u = aa
D:
	v = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(v+(aK|u)<<2)))
	if ab == -1 {
		goto e
	}
	w = ab + v
	ac = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if ac == d {
		y = w
		goto f
	}
	n = w
	o = ac
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if base.B2i32(o == 0)|base.B2i32(aL != u) != 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ad != aM {
		goto g
	}
	m.StepsLeft = b - 1
	aN = Fn10583(m, o+16, d+16, ad)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		y = n
		goto f
	}
g:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ae == -1 {
		goto e
	}
	x = ae + v
	af = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if af != d {
		n = x
		o = af
		goto E
	}
	y = x
f:
	z = y
F:
	if z != 0 {
		goto G
	}
	p = Y
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aP != X {
		goto I
	}
	ag = 0
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ag
	goto p
C:
	m.StepsLeft = b - 1
	aI = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = aJ
	goto D
e:
	z = 0
	goto F
G:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	p = aO
	goto H
I:
	ag = p
	goto J
}
func Fn9422(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, d, ad, ae, af, ag, ah, ai, aj, C, ak, al, D, E, k, l int32
	var am, an, F, f, G, H, I, J, n, g, o, h, p, K, ao, ap int32
	var q, L, N, O, r, s, aq, ar, as, P, e, at, au, t, Q, av int32
	var aw, ax, R, ay, u, az, aA, c, aB, aC, aD, S, T, aE, aF, v int32
	var w, aG, U, x, V, i, j, aH, W, aI, aJ, X, y, Y, z, A int32
	var Z, aK, aL, aM, B, aN, aO, aa, aP, aQ, ab int32
	_ = aE
	ac = m.G0
	d = ac - 16
	m.G0 = d
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if ad != 1 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[117]))
	af = *(*int32)(unsafe.Add(a, _consts[118]))
	if ae|af&8 == 0 {
		goto n
	}
o:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	ai = Fn704(m, ah, 8480821, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ak == 47 {
		goto a
	}
	m.StepsLeft = b - 1
	al = Fn10604(m, C, 8682406)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[119]))
	if D != 0 {
		goto p
	}
	E = 12716208
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	if k == 0 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != 0 {
		goto s
	}
t:
	E = k + 32
	goto q
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aN&64 != 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aO - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
f:
	if B == 0 {
		goto d
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(B)+106)))
	if aQ&8 != 0 {
		goto u
	}
	ab = 3
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	goto c
g:
	B = 0
	goto e
a:
	aL = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto c
n:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if ag&8 != 0 {
		goto a
	}
	goto o
b:
	m.StepsLeft = b
	return
h:
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(G) < 7 {
		goto a
	}
	H = f + 16
	I = 8682340
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if J != 0 {
		goto w
	}
	O = I
x:
	r = O
	s = 0
i:
	m.StepsLeft = b - 1
	aq = Fn10497(m, s)
	a = m.M
	b = m.StepsLeft
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	m.StepsLeft = b - 1
	as = Fn10497(m, ar)
	a = m.M
	b = m.StepsLeft
	if aq-as != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = b - 1
	e = Fn9564(m, H, G, P, 2, P)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = 0
	m.StepsLeft = b - 1
	Q = Fn9375(m, e+16, au, t, t, t)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aw&64 != 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	R = ax - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
j:
	if Q == 0 {
		goto d
	}
	u = Q + 36
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	c = Fn9562(m, az, aA, 1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aC == 47 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T == 0 {
		goto z
	}
	v = T
A:
	w = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	U = *(*int32)(unsafe.Add(a, uint32(w+(aG|v)<<2)))
	if U == -1 {
		goto k
	}
	x = U + w
	V = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if V == c {
		z = x
		goto l
	}
	i = x
	j = V
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(aH != v) != 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != aI {
		goto m
	}
	m.StepsLeft = b - 1
	aJ = Fn10583(m, j+16, c+16, W)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		z = i
		goto l
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if X == -1 {
		goto k
	}
	y = X + w
	Y = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if Y != c {
		i = y
		j = Y
		goto B
	}
	z = y
l:
	A = z
C:
	if A == 0 {
		goto g
	}
	Z = A
D:
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	B = aK
	goto e
p:
	F = D
E:
	f = F
	goto h
F:
	an = *(*int32)(unsafe.Add(a, uint32(l)+104))
	F = an
	goto E
r:
	f = 0
	goto h
s:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if am != 1 {
		goto F
	}
	goto t
w:
	n = f + 17
	g = I
	o = 6
	h = J
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	K = 0
	if base.B2i32(p == K)|base.B2i32(o == K) != 0 {
		r = g
		s = h
		goto i
	}
	if h != p {
		goto H
	}
I:
	q = 1
	L = g + q
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 0 {
		n = n + q
		g = L
		o = o - q
		h = N
		goto G
	}
	O = L
	goto x
H:
	m.StepsLeft = b - 1
	ao = Fn10497(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ap = Fn10497(m, p)
	a = m.M
	b = m.StepsLeft
	if ao != ap {
		r = g
		s = h
		goto i
	}
	goto I
y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn4501(m, u, c+17, aD-1)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		Z = S
		goto D
	}
	goto g
z:
	m.StepsLeft = b - 1
	aE = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aF
	goto A
k:
	A = 0
	goto C
u:
	ab = 2
	goto v
}
func Fn9423(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, d, ad, ae, af, ag, ah, ai, aj, C, ak, al, D, E, k, l int32
	var am, an, F, f, G, H, I, J, n, g, o, h, p, K, ao, ap int32
	var q, L, N, O, r, s, aq, ar, as, P, e, at, au, t, Q, av int32
	var aw, ax, R, ay, u, az, aA, c, aB, aC, aD, S, T, aE, aF, v int32
	var w, aG, U, x, V, i, j, aH, W, aI, aJ, X, y, Y, z, A int32
	var Z, aK, aL, aM, B, aN, aO, aa, aP, aQ, ab int32
	_ = aE
	ac = m.G0
	d = ac - 16
	m.G0 = d
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if ad != 1 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[117]))
	af = *(*int32)(unsafe.Add(a, _consts[118]))
	if ae|af&8 == 0 {
		goto n
	}
o:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	ai = Fn704(m, ah, 8480821, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ak == 47 {
		goto a
	}
	m.StepsLeft = b - 1
	al = Fn10604(m, C, 8682406)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[119]))
	if D != 0 {
		goto p
	}
	E = 12716208
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(E)))
	if k == 0 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != 0 {
		goto s
	}
t:
	E = k + 32
	goto q
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aN&64 != 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aO - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
f:
	if B == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)+92))
	if aQ != 0 {
		goto u
	}
	ab = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	goto c
g:
	B = 0
	goto e
a:
	aL = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto c
n:
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if ag&8 != 0 {
		goto a
	}
	goto o
b:
	m.StepsLeft = b
	return
h:
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(G) < 7 {
		goto a
	}
	H = f + 16
	I = 8682340
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if J != 0 {
		goto w
	}
	O = I
x:
	r = O
	s = 0
i:
	m.StepsLeft = b - 1
	aq = Fn10497(m, s)
	a = m.M
	b = m.StepsLeft
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	m.StepsLeft = b - 1
	as = Fn10497(m, ar)
	a = m.M
	b = m.StepsLeft
	if aq-as != 0 {
		goto a
	}
	P = 0
	m.StepsLeft = b - 1
	e = Fn9564(m, H, G, P, 2, P)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = 0
	m.StepsLeft = b - 1
	Q = Fn9375(m, e+16, au, t, t, t)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aw&64 != 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	R = ax - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
j:
	if Q == 0 {
		goto d
	}
	u = Q + 36
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	c = Fn9562(m, az, aA, 1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aC == 47 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T == 0 {
		goto z
	}
	v = T
A:
	w = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	U = *(*int32)(unsafe.Add(a, uint32(w+(aG|v)<<2)))
	if U == -1 {
		goto k
	}
	x = U + w
	V = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if V == c {
		z = x
		goto l
	}
	i = x
	j = V
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(j == 0)|base.B2i32(aH != v) != 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != aI {
		goto m
	}
	m.StepsLeft = b - 1
	aJ = Fn10583(m, j+16, c+16, W)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		z = i
		goto l
	}
m:
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if X == -1 {
		goto k
	}
	y = X + w
	Y = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if Y != c {
		i = y
		j = Y
		goto B
	}
	z = y
l:
	A = z
C:
	if A == 0 {
		goto g
	}
	Z = A
D:
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	B = aK
	goto e
p:
	F = D
E:
	f = F
	goto h
F:
	an = *(*int32)(unsafe.Add(a, uint32(l)+104))
	F = an
	goto E
r:
	f = 0
	goto h
s:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if am != 1 {
		goto F
	}
	goto t
w:
	n = f + 17
	g = I
	o = 6
	h = J
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	K = 0
	if base.B2i32(p == K)|base.B2i32(o == K) != 0 {
		r = g
		s = h
		goto i
	}
	if h != p {
		goto H
	}
I:
	q = 1
	L = g + q
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 0 {
		n = n + q
		g = L
		o = o - q
		h = N
		goto G
	}
	O = L
	goto x
H:
	m.StepsLeft = b - 1
	ao = Fn10497(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ap = Fn10497(m, p)
	a = m.M
	b = m.StepsLeft
	if ao != ap {
		r = g
		s = h
		goto i
	}
	goto I
y:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn4501(m, u, c+17, aD-1)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		Z = S
		goto D
	}
	goto g
z:
	m.StepsLeft = b - 1
	aE = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aF
	goto A
k:
	A = 0
	goto C
u:
	ab = 3
	goto v
}
func Fn9606(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, w, x, n, f, g, o, y, z, p, A, q, B, r, C int32
	var D, E, F, G, h, s, H, e, I, J, i, K, L, j, N, O int32
	var P, Q, d, t, R, S, k, l, u, T, U, V int32
	var W, X int64
	_ = E
	v = m.G0
	b = v - 48
	m.G0 = b
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if w&8 != 0 {
		goto e
	}
	n = 0
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if g == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f-24))))
	if B != 0 {
		goto h
	}
	h = g
i:
	if q != 0 {
		goto j
	}
	s = 0
k:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if H&4 == 0 {
		j = h
		goto c
	}
	m.StepsLeft = c - 1
	e = Fn4963(m)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, e, J, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if K&64 != 0 {
		j = e
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	j = e
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	Fn3205(m, j, N, O, b+8, q, s, n, 0)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Q != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t - 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	T = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if u&65280 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = X
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = x
	goto f
g:
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	if o != 0 {
		goto m
	}
n:
	p = 0
	m.StepsLeft = c - 1
	Fn4470(m, p, 8425164, p)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
m:
	y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	z = *(*int32)(unsafe.Add(a, _consts[123]))
	if y == z {
		goto d
	}
	goto n
a:
	m.StepsLeft = c
	return
h:
	r = *(*int32)(unsafe.Add(a, uint32(f-32)))
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+84))
	m.StepsLeft = c - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, b+36, b+28, b+40, 0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = G
	goto i
j:
	s = l0 + 48
	goto k
l:
	W = *(*int64)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	m.StepsLeft = c - 1
	Fn4974(m, d)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9607(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b, v, w, x, f, g, o, y, z, p, A, B, q, r, C int32
	var D, E, F, G, h, H, I, e, J, K, i, L, N, j, O, P int32
	var k, Q, R, d, s, S, T, l, n, t, U, V, W int32
	var X, Y int64
	_ = E
	u = m.G0
	b = u - 48
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	m.StepsLeft = c - 1
	w = Fn709(m, v, 8522058, b)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if g == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f-24))))
	if B != 0 {
		goto f
	}
	h = g
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if I&4 == 0 {
		j = h
		goto d
	}
	m.StepsLeft = c - 1
	e = Fn4963(m)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, e, K, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if L&64 != 0 {
		j = e
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	j = e
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	k = 0
	m.StepsLeft = c - 1
	Fn3205(m, j, O, P, b+8, k, k, H, k)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if R != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = s - 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if t&65280 == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Y
c:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	if o != 0 {
		goto i
	}
j:
	p = 0
	m.StepsLeft = c - 1
	Fn4470(m, p, 8425164, p)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
i:
	y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	z = *(*int32)(unsafe.Add(a, _consts[123]))
	if y == z {
		goto c
	}
	goto j
f:
	q = 32
	r = *(*int32)(unsafe.Add(a, uint32(f-q)))
	C = *(*int32)(unsafe.Add(a, uint32(r)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+84))
	m.StepsLeft = c - 1
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, b+q, b+24, b+36, 0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = G
	goto g
h:
	X = *(*int64)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	m.StepsLeft = c - 1
	Fn4974(m, d)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9653(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, x, i, j, y, z, k, A, B, C, D, l, E int32
	var F, G, H, n, I, o, J, K, e, g, f, L, N, d, O, P int32
	var Q, R, p, q, S, T, r, U, V, W, h, X, s, Y, t, Z int32
	var aa int32
	var ab int64
	_ = E
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(x-16)))
	if i == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	B = Fn9651(m, c, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if G != 11 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if g != 2 {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	ab = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ab
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(Q)
c:
	h = 262
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if X == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	t = Y - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, Z)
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
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	if j != 0 {
		goto k
	}
l:
	k = 0
	m.StepsLeft = b - 1
	Fn4470(m, k, 8425164, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
k:
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	z = *(*int32)(unsafe.Add(a, _consts[123]))
	if y == z {
		goto b
	}
	goto l
h:
	D = *(*int32)(unsafe.Add(a, _consts[123]))
	l = 0
	m.StepsLeft = b - 1
	E = Fn527(m, D, l, 8535992, l)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if H == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	o = I - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
m:
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = *(*int32)(unsafe.Add(a, uint32(R)+8))
	q = 16
	S = *(*int32)(unsafe.Add(a, uint32(p)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.StepsLeft = b - 1
	V = Fn4499(m, p+q, S, 8665129, 2, r+q, U)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto c
j:
	if g == 517 {
		goto m
	}
	if g != 65 {
		h = 1
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if L&64 != 0 {
		h = 6
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	goto c
}
func Fn9697(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, z, A, i, l, n, B, C, o, D, p, q, E, r, F int32
	var G, j, H, I, c, e, J, K, L, g, N, O, f, P, s, t int32
	var u, v, Q, R, k, S, h, T, w, x, U int32
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if l == 0 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+40)))
	if p != 0 {
		goto h
	}
	x = 0
	m.StepsLeft = b - 1
	Fn4470(m, x, 8490001, x)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	if n != 0 {
		goto i
	}
j:
	o = 0
	m.StepsLeft = b - 1
	Fn4470(m, o, 8425164, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(n)+16))
	C = *(*int32)(unsafe.Add(a, _consts[123]))
	if B == C {
		goto b
	}
	goto j
h:
	q = i + 32
	if p == 10 {
		goto k
	}
	r = q
l:
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	Fn9698(m, d+8, F, l, 8762000)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	h = S
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	T = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if T&64 != 0 {
		goto n
	}
	w = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
k:
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	r = E + 8
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(j+H)+16)) = uint8(I)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(J) <= uint32(e) {
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn4983(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O & -513
	k = g
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	h = k
	goto c
p:
	h = c
	goto c
d:
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(s) {
		goto q
	}
	t = s
r:
	u = t + 1
	if u != 0 {
		goto s
	}
t:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		k = f
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = R - 1
	k = f
	goto e
q:
	t = e
	goto r
s:
	v = 16
	base.MemoryCopy(m, f+v, c+v, u)
	goto t
n:
	w = 6
	goto o
}
func Fn9717(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, b, u, v, w, x, d, j, y, z, k, A, B, C, D, E int32
	var F, e, G, H, l, n, o, I, h, p, J, f, K, q, L, N int32
	var O, r, P, Q, R, S, T, g, i, U, s, V int32
	var W int64
	_, _ = D, S
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	m.StepsLeft = c - 1
	v = Fn709(m, u, 8389050, b+32)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == -1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(x-16)))
	if d == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	B = Fn714(m, d)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		goto a
	}
	D = 12716212
	E = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = d
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.StepsLeft = c - 1
	e = Fn4432(m, d, F, 3)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = E
	if e != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if r != 0 {
		g = r
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = c - 1
	S = Fn527(m, R, 0, 8405992, b)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c
	return
e:
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	if j != 0 {
		goto g
	}
h:
	k = 0
	m.StepsLeft = c - 1
	Fn4470(m, k, 8425164, k)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	z = *(*int32)(unsafe.Add(a, _consts[123]))
	if y == z {
		goto a
	}
	goto h
c:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if s&65280 == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	goto a
f:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if H != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q != 0 {
		g = q
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	m.StepsLeft = c - 1
	Fn4470(m, 0, 8490162, b+16)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l&65280 == 0 {
		f = e
		goto d
	}
	if l&255 == 10 {
		goto j
	}
	h = e
k:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J + 1
	f = h
d:
	W = *(*int64)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(l1))) = W
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = n + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if I == 0 {
		f = o
		goto d
	}
	h = o
	goto k
}
func Fn9777(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, af, d, z, ag, A, ah, B, e, C, f, D, h, ai, E, F int32
	var o, p, G, H, aj, ak, I, i, J, j, K, al, L, am, q, N int32
	var an, O, P, ao, r, s, t, u, v, ap, Q, R, S, T, aq, k int32
	var U, ar, as, at, au, c, av, aw, ax, ay, az, aA, g, V, aB, aC int32
	var W, aD, aE, X, Y, w, x, Z, aa, aF, aG, ab, l, ac, n, ad int32
	var ae int32
	_, _ = at, ay
	y = 0
	af = m.G0
	d = af - 32
	m.G0 = d
	z = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ag != z {
		goto j
	}
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto k
	}
	L = C
l:
	if L&255 == 6 {
		goto m
	}
	q = 1
	m.StepsLeft = b - 1
	N = Fn689(m, e, q)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if N != 0 {
		k = N
		goto c
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[127]))
	if P == O {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(P)+4))
	r = ao + 16
	s = 5
	t = e
	u = q
	v = 0
f:
	m.StepsLeft = b - 1
	Fn672(m, s, u, r, v, t)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
g:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if av&1 == 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(aA-16)))
	if g == 0 {
		goto p
	}
	if g != c {
		goto q
	}
r:
	ae = 3
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto b
c:
	m.StepsLeft = b - 1
	U = Fn3210(m, k)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if U != 0 {
		c = U
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	as = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	at = Fn527(m, as, 0, 8406276, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(R-16)))
	if S != 0 {
		c = S
		goto g
	}
	T = 0
	m.StepsLeft = b - 1
	Fn4470(m, T, 8425096, T)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q != 0 {
		R = Q
		goto h
	}
	k = 0
	goto c
j:
	A = 1
	m.StepsLeft = b - 1
	Fn671(m, A, A)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah == 0 {
		B = 0
		r = B
		s = z
		t = y
		u = y
		v = B
		goto f
	}
a:
	m.StepsLeft = b
	return
k:
	f = *(*int32)(unsafe.Add(a, _consts[127]))
	if f == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if h == f {
		R = D
		goto h
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if ai&1 != 0 {
		goto t
	}
	I = h
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(i == f)
	if i == f {
		j = J
		goto d
	}
	if i != 0 {
		I = i
		goto u
	}
	j = J
d:
	K = j
v:
	if K != 0 {
		goto i
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	L = al
	goto l
t:
	E = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if E == 0 {
		goto w
	}
	F = E + 1
	o = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = F - 1
	G = 0
	H = base.B2i32(p != G)
	if p == G {
		j = H
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+288))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+o)))
	if ak != f {
		F = p
		o = o + 4
		goto x
	}
	j = H
	goto d
w:
	K = 0
	goto v
m:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	k = am
	goto c
n:
	r = O
	s = 9
	t = e
	u = q
	v = 34
	goto f
o:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	ax = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	ay = Fn527(m, ax, 0, 8569585, d+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
p:
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	if V != 0 {
		goto y
	}
z:
	W = 0
	m.StepsLeft = b - 1
	Fn4470(m, W, 8425164, W)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
y:
	aB = *(*int32)(unsafe.Add(a, uint32(V)+16))
	aC = *(*int32)(unsafe.Add(a, _consts[123]))
	if aB == aC {
		goto b
	}
	goto z
q:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aE&1 != 0 {
		goto A
	}
	ab = g
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(l == c)
	if l == c {
		n = ac
		goto e
	}
	if l != 0 {
		ab = l
		goto B
	}
	n = ac
e:
	ad = n
C:
	if ad == 0 {
		ae = 2
		goto s
	}
	goto r
A:
	X = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if X == 0 {
		goto D
	}
	Y = X + 1
	w = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = Y - 1
	Z = 0
	aa = base.B2i32(x != Z)
	if x == Z {
		n = aa
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+288))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+w)))
	if aG != c {
		Y = x
		w = w + 4
		goto E
	}
	n = aa
	goto e
D:
	ad = 0
	goto C
}
func Fn9842(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, E, k, l, F, G, n, H, o, I, J, d, K int32
	var L, p, q, N, O, g, r, s, t, P, h, u, v, Q, f, e int32
	var R, i, j, w, x, y, z, S, T, A, U, V int32
	_ = S
	B = m.G0
	c = B - 32
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if k == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if o == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	I = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	d = o
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	p = L - 1
	if 2 < uint32(p&255) {
		goto g
	}
	q = p << 2 & 1020
	N = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128])))
	O = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
	g = N
	r = O
h:
	s = d + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		goto i
	}
	h = g
j:
	u = d + 8
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		goto k
	}
	f = h
l:
	m.StepsLeft = b - 1
	e = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	if j != 0 {
		goto m
	}
	w = 8762000
n:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if j != 0 {
		goto o
	}
	x = 8762000
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if i != 0 {
		goto q
	}
	y = 8762000
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	if i != 0 {
		goto s
	}
	z = 8762000
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	m.StepsLeft = b - 1
	S = Fn880(m, e+16, f+1, 8454344, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	U = Fn10596(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn725(m, l1, A, U, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = d + 16
	goto f
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	if l != 0 {
		goto u
	}
v:
	n = 0
	m.StepsLeft = b - 1
	Fn4470(m, n, 8425164, n)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
u:
	F = *(*int32)(unsafe.Add(a, uint32(l)+16))
	G = *(*int32)(unsafe.Add(a, _consts[123]))
	if F == G {
		goto b
	}
	goto v
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	goto b
g:
	g = 5
	r = 8467279
	goto h
i:
	m.StepsLeft = b - 1
	P = Fn10596(m, t)
	a = m.M
	b = m.StepsLeft
	h = P + g + 1
	goto j
k:
	m.StepsLeft = b - 1
	Q = Fn10596(m, v)
	a = m.M
	b = m.StepsLeft
	f = Q + h + 1
	goto l
m:
	w = j
	goto n
o:
	x = 8724185
	goto p
q:
	y = i
	goto r
s:
	z = 8724185
	goto t
}
func Fn9854(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, S, c, T, A, U, B, V, i, e, W, C, D, X, Y, o int32
	var p, q, r, Z, aa, d, ab, E, ac, ad, s, t, ae, F, u, G int32
	var j, k, af, H, ag, ah, I, v, J, w, K, L, g, ai, aj, ak int32
	var N, al, O, am, P, Q, l, an, ao, x, f, ap, aq, ar, as, y int32
	var at, au, av, aw, ax, ay, z, az, n, R, aA int32
	_, _, _ = ac, aq, ax
	h = 0
	S = m.G0
	c = S - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 2 {
		goto n
	}
	B = 9
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V != 7 {
		goto o
	}
	i = l0 - -64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch W - 4 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	}
	D = 2
	m.StepsLeft = b - 1
	X = Fn703(m, i, c+12, c+8, D)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto r
	}
	o = i
	p = B
	q = D
	r = 28
e:
	m.StepsLeft = b - 1
	Fn672(m, p, q, 0, r, o)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	if f == 0 {
		goto s
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if as != 10 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at != 1 {
		goto h
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if au != 7 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if av == e {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
i:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ai&4 != 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = O + (am|g)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == -1 {
		goto c
	}
	l = Q + O
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if g == an {
		goto v
	}
w:
	P = l + 12
	goto u
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	g = L
	goto i
j:
	if d == 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E == 0 {
		goto y
	}
	s = E
z:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(t+(ae|s)<<2)))
	if F == -1 {
		goto k
	}
	u = F + t
	G = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if G == d {
		w = u
		goto l
	}
	j = u
	k = G
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(af != s) != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H != ag {
		goto m
	}
	m.StepsLeft = b - 1
	ah = Fn10583(m, k+16, d+16, H)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		w = j
		goto l
	}
m:
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I == -1 {
		goto k
	}
	v = I + t
	J = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if J != d {
		j = v
		k = J
		goto A
	}
	w = v
l:
	K = w
B:
	f = K
	goto f
r:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = aa
	goto j
n:
	A = 2
	m.StepsLeft = b - 1
	Fn671(m, A, A)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		o = h
		p = 1
		q = h
		r = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
o:
	o = l0 + 48
	p = B
	q = 1
	r = 6
	goto e
q:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	d = C
	goto j
x:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = ab
	goto i
y:
	m.StepsLeft = b - 1
	ac = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = ad
	goto z
k:
	K = 0
	goto B
C:
	f = x
	goto f
d:
	goto C
c:
	x = 0
	goto d
t:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aj) <= uint32(g) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	N = ak + g<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if al != 0 {
		x = N
		goto d
	}
	goto c
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ao == 0 {
		x = l
		goto d
	}
	goto w
s:
	ap = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	aq = Fn506(m, ap, 8571939, 0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
h:
	aw = *(*int32)(unsafe.Add(a, _consts[130]))
	m.StepsLeft = b - 1
	ax = Fn718(m, l1, aw)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(n-24))) = R
	*(*int32)(unsafe.Add(a, uint32(n-28))) = az
	*(*int32)(unsafe.Add(a, uint32(n-32))) = z
	if R&65280 != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(n-8))) = 0
	goto b
D:
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
	goto E
}
func Fn9911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, c, G, q, H, I, J, h, r, s, t, K, j, u, k, v int32
	var w, x, d, y, z, L, l, A, N, B, O, P, Q, C, R, D int32
	var S, T, U, n, i, o, e, V, f, g, W, E, X, Y, Z, aa int32
	var p int32
	_ = Z
	F = m.G0
	c = F - 16
	m.G0 = c
	G = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if G == 0 {
		goto e
	}
	h = l1 + 16
f:
	r = 384
	s = 59
	m.StepsLeft = a - 1
	t = Fn10588(m, h, s)
	b = m.M
	a = m.StepsLeft
	K = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if K == s {
		goto g
	}
	j = 0
h:
	if j == 0 {
		goto i
	}
	u = j
	k = 0
	v = h
	w = c + 4
	x = 1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(w))) = v
	d = u + 1
	y = 59
	m.StepsLeft = a - 1
	z = Fn10588(m, d, y)
	b = m.M
	a = m.StepsLeft
	L = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if L == y {
		goto k
	}
	l = 0
l:
	if x == 0 {
		goto m
	}
	if l != 0 {
		u = l
		k = 1
		v = d
		w = c + 8
		x = 0
		goto j
	}
m:
	*(*int32)(unsafe.Add(b, uint32(c+4+k<<2)+4)) = d
	A = 0
	*(*int32)(unsafe.Add(b, _consts[39])) = A
	N = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	B = Fn10580(m, N, A, 10)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, _consts[39]))
	if P == 68 {
		goto n
	}
	if k&1 == 0 {
		n = B
		i = d
		o = r
		goto b
	}
	C = 0
	*(*int32)(unsafe.Add(b, _consts[39])) = C
	R = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	D = Fn10580(m, R, C, 8)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, _consts[39]))
	if base.B2i32(T != 68)&base.B2i32(uint32(D) < 4096) != 0 {
		n = B
		i = d
		o = D
		goto b
	}
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8575722, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
o:
	p = -1
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return p
e:
	m.StepsLeft = a - 1
	q = Fn10384(m)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn1424(m, q)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		h = q
		goto f
	}
	p = -1
	goto c
a:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	e = Fn4986(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = -1
	m.StepsLeft = a - 1
	f = Fn10596(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	g = Fn4978(m, f&-8+24)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	E = g + 16
	if f != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = g
	X = 0
	*(*uint8)(unsafe.Add(b, uint32(f+E))) = uint8(X)
	Y = *(*int32)(unsafe.Add(b, uint32(l0)))
	if Y != 0 {
		goto r
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	p = 0
	goto c
g:
	j = t
	goto h
i:
	n = 0
	i = h
	o = r
	goto b
k:
	l = z
	goto l
n:
	m.StepsLeft = a - 1
	Fn4464(m, 2, 8575670, 0)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
p:
	base.MemoryCopy(m, E, i, f)
	goto q
r:
	m.StepsLeft = a - 1
	Z = Fn9912(m, l0)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10067(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, x, b, y, z, A, B, C, k, D, E, F, G, h, H, I int32
	var J, K, L, N, O, l, P, Q, f, R, i, n, S, T, U, V int32
	var o, W, X, p, Y, q, r, d, Z, e, aa, ab, ac, s, ad, ae int32
	var t, g, af, u, v, ag, w int32
	_, _, _, _, _ = F, H, J, L, O
	j = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	z = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(j)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	m.StepsLeft = c - 1
	B = Fn709(m, A, 8608547, b)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k != 0 {
		goto d
	}
e:
	F = 12717888
	G = *(*int32)(unsafe.Add(a, _consts[132]))
	h = 0
	*(*int32)(unsafe.Add(a, _consts[132])) = h
	H = 12717876
	I = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[133])) = h
	J = 12717892
	K = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = h
	L = 12717896
	N = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, _consts[135])) = 0
	O = 12717884
	l = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, _consts[136])) = 1
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	f = Fn6127(m, P, Q)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = G
	*(*int32)(unsafe.Add(a, _consts[133])) = I
	*(*int32)(unsafe.Add(a, _consts[134])) = K
	*(*int32)(unsafe.Add(a, _consts[135])) = N
	*(*int32)(unsafe.Add(a, _consts[136])) = l
	if l == 0 {
		goto f
	}
g:
	if f != 0 {
		goto h
	}
	w = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c - 1
	D = Fn714(m, k)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, _consts[137])) = 1
	goto g
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i == 0 {
		goto j
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if S == 2 {
		goto k
	}
l:
	p = 0
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = p
	r = Y
n:
	m.StepsLeft = c - 1
	d = Fn10034(m, r, q)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa != 0 {
		goto o
	}
	s = 0
p:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ad
	m.StepsLeft = c - 1
	Fn6185(m, d, f)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t == 0 {
		goto c
	}
	g = t
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if af == 1 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if u != 0 {
		g = u
		goto q
	}
c:
	v = 0
s:
	m.StepsLeft = c - 1
	Fn6183(m, d, v, 0)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 72
	w = 776
	goto i
j:
	n = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	q = 0
	r = n
	goto n
k:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+304))
	m.StepsLeft = c - 1
	V = Fn4503(m, i+44, U)
	a = m.M
	c = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(o)+12))
	X = *(*int32)(unsafe.Add(a, _consts[131]))
	if W != X {
		p = o
		goto m
	}
	goto l
o:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ab&64 == 0 {
		goto t
	}
u:
	s = e
	goto p
t:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
	goto u
r:
	v = g
	goto s
}
func Fn10149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, x, d, l, n, g, y, o, z, c, A, j, p, e, q, r int32
	var s, B, t, C, D, u, v, E, F, G, H, h, I, J, f, K int32
	var w, L, N, i int32
	k = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	m.StepsLeft = b - 1
	l = Fn10665(m, l2, 11728736)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	g = Fn4978(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	o = g + 16
	if l1 != 0 {
		goto f
	}
g:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+o))) = uint8(z)
	i = g
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return i
h:
	m.StepsLeft = b - 1
	c = Fn4978(m, l1&-8+24)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	j = c + 16
	p = 0
	e = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p) < uint32(l1) {
		goto j
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e+j))) = uint8(F)
	if uint32(l1) <= uint32(e) {
		goto k
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn4983(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J & -513
	i = h
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n != 0 {
		goto h
	}
	goto e
a:
	m.StepsLeft = b
	return 0
f:
	base.MemoryCopy(m, o, l0, l1)
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	q = 63
	m.StepsLeft = b - 1
	r = Fn1266(m, 0, l0, l1, d+12, d+8)
	a = m.M
	b = m.StepsLeft
	if 255 < uint32(r) {
		goto l
	}
	s = r
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B == -1 {
		goto n
	}
	t = s
o:
	m.StepsLeft = b - 1
	C = m.T0[n].(func(*base.Module, int32) int32)(m, t&65535)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(j+u))) = uint8(C)
	v = u + 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = E
	e = v
	goto i
l:
	s = q
	goto m
n:
	t = q
	goto o
k:
	i = c
	goto b
c:
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	w = e + 1
	if w != 0 {
		goto p
	}
q:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&64 != 0 {
		i = f
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N - 1
	i = f
	goto b
p:
	base.MemoryCopy(m, f+16, j, w)
	goto q
}
func Fn10159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, y, z, A, B, C, D, E, h, F, d int32
	var G, H, e, I, J, f, K, L, g, N, O, i, P, j, Q, R int32
	var S, k, T, l, U, V, W, n, X, o, Y, Z, aa, p, ab, q int32
	var ac, ad, ae, r, af, s, ag, ah int32
	t = m.G0
	c = t - 96
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 280
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10156(m, l1, 0, v, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10156(m, l2, 0, x, c+32)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10156(m, l3, 0, z, c+48)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10156(m, l4, 0, B, c - -64)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10156(m, l5, 0, D, c+80)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if F&4 == 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	base.MemoryCopy(m, d, H, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if I&64 != 0 {
		f = d
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
	f = d
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	g = 0
	m.StepsLeft = b - 1
	Fn3205(m, f, K, L, g, 6, c, g, g)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if O == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	j = P - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4930(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if S == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	l = T - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4930(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if W == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	o = X - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4930(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if aa == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	q = ab - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4930(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+89)))
	if ae == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+80))
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	s = af - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+80))
	m.StepsLeft = b - 1
	Fn4930(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn10237(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, d, r, s, t, u, e, i, v, w, g, h, b, x, y, z int32
	var A, B, j, C, D, k, l, n, o, f, p, E int32
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 11
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	s = Fn709(m, r, 8608307, d)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if e == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	h = -1
	if e == 0 {
		f = h
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if b == 0 {
		f = h
		goto c
	}
	switch w - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
		f = h
	}
c:
	p = f
j:
	if p == -1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return
d:
	m.StepsLeft = c
	return
e:
	i = 0
	m.StepsLeft = c - 1
	Fn4470(m, i, 8609894, i)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	goto b
a:
	p = 0
	goto j
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if g != 0 {
		goto l
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = n & -3
	f = o
	goto c
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if g != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = k & -17
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if g != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = j & -9
	D = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = D & -5
	goto a
f:
	if g == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = A & -5
		B = *(*int32)(unsafe.Add(a, uint32(b)+276))
		*(*int32)(unsafe.Add(a, uint32(b)+276)) = B & -3
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 0 {
		f = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 2
	z = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = z | 4
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = j | 8
	C = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = C | 4
	goto a
m:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = k | 16
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = n | 2
	goto a
k:
	m.StepsLeft = c - 1
	Fn679(m, 1, 8389435, 0)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn10264(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, G, f, c, H, I, o, J, K, i, L, j, k, N, p, O int32
	var P, q, Q, r, R, S, s, T, t, g, U, n, V, W, e, X int32
	var Y, Z, aa, ab, ac, u, v, w, x, y, z, l, A, B, ad, ae int32
	var af, ag, C, D, E, ah, F, ai, d int32
	_, _, _ = H, X, aa
	h = 0
	G = m.G0
	f = G - 32
	m.G0 = f
	if l0 == h {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if o == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(b, uint32(o)))
	K = *(*int32)(unsafe.Add(b, uint32(J)))
	i = K
f:
	if i == 0 {
		g = h
		goto c
	}
	if i == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(b, uint32(i)+8))
	j = L
h:
	if j == 0 {
		g = h
		goto c
	}
	k = -1
	N = *(*int32)(unsafe.Add(b, uint32(j)+4))
	switch N {
	case 0, 3:
		g = h
		goto c
	case 1:
		goto i
	default:
		d = k
	}
a:
	m.G0 = f + 32
	m.StepsLeft = a
	return d
d:
	*(*int32)(unsafe.Add(b, uint32(f))) = 8760771
	c = 0
	m.StepsLeft = a - 1
	H = Fn5494(m, c, c, c, c, c, 25, 1, 3, c, c, c, c, c, 8461360, f)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		d = -1
		goto a
	}
b:
	m.StepsLeft = a
	return 0
c:
	U = *(*int32)(unsafe.Add(b, _consts[70]))
	m.StepsLeft = a - 1
	n = m.T0[U].(func(*base.Module, int32) int32)(m, 8)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(n))) = 68719476736
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	aa = Fn5323(m, Z, n)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if ac != 0 {
		goto k
	}
	E = g
l:
	ah = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	F = Fn5291(m, ah, 8686453)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if F < 0 {
		goto m
	}
	d = F + E
	goto a
e:
	i = 0
	goto f
g:
	j = 0
	goto h
i:
	m.StepsLeft = a - 1
	p = Fn10259(m, l0)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if p < 0 {
		d = k
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	q = Fn5291(m, P, 8664280)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if q < 0 {
		d = k
		goto a
	}
	r = p + q
	R = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if R != 0 {
		goto n
	}
	t = r
o:
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = 3
	g = t
	goto c
n:
	S = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	s = Fn5291(m, S, 8761975)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if s < 0 {
		d = k
		goto a
	}
	t = r + s
	goto o
j:
	W = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = 8759983
	e = 0
	m.StepsLeft = a - 1
	X = Fn5494(m, e, e, e, W, e, 25, 2, 3, e, e, e, e, e, 8461360, f+16)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	d = -1
	goto a
k:
	u = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if u == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(b, uint32(u)))
	w = v
	x = -1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = x + 1
	z = *(*int32)(unsafe.Add(b, uint32(w)))
	if z != v {
		w = z
		x = y
		goto q
	}
	l = y
r:
	if l <= 0 {
		goto s
	}
	if l != 1 {
		goto t
	}
	D = 0
u:
	E = g + D
	goto l
p:
	l = -1
	goto r
s:
	d = -1
	goto a
t:
	A = l - 1
	B = A
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l0)))
	ae = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	m.StepsLeft = a - 1
	af = Fn5291(m, ad, ae)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == -1 {
		d = -1
		goto a
	}
	C = B - 1
	if C != 0 {
		B = C
		goto v
	}
	D = A
	goto u
m:
	d = -1
	goto a
}
func Fn10272(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, q, Q, R, f, S, g, T, r, U, V, h, W, i, X int32
	var s, Y, t, Z, u, v, aa, ab, w, ac, x, ad, y, ae, l, n int32
	var af, z, A, B, C, D, E, j, F, G, ag, ah, ai, aj, H, k int32
	var o, p, I, J, ak, K, al, am, an, L, ao, ap, N, aq, O, ar int32
	var as, at, au, P, av, aw, c int32
	e = 0
	d = -1
	if l0 == e {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	f = R
i:
	if f == 0 {
		c = d
		goto a
	}
	if f == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = S
k:
	if g == 0 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch T - 1 {
	case 0:
		u = e
		goto e
	case 1:
		goto l
	case 2:
		goto m
	default:
		c = d
	}
a:
	m.StepsLeft = b
	return c
h:
	f = 0
	goto i
j:
	g = 0
	goto k
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	K = Fn5291(m, ak, 8680981)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if K < 0 {
		c = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	L = Fn5291(m, am, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if L < 0 {
		c = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	N = Fn5291(m, ap, 8664280)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if N < 0 {
		c = d
		goto a
	}
	O = K + I + L + N
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if ar != 0 {
		goto n
	}
	P = O
o:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5322(m, av)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	c = P
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	I = o
	J = p
	goto f
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if af == 0 {
		o = l
		p = n
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = A
	C = -1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = C + 1
	E = *(*int32)(unsafe.Add(a, uint32(B)))
	if E != A {
		B = E
		C = D
		goto q
	}
	j = D
r:
	if j <= 0 {
		goto s
	}
	if j == 1 {
		goto t
	}
	F = j - 1
	G = F
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	ai = Fn5291(m, ag, ah)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == -1 {
		k = -1
		goto d
	}
	H = G - 1
	if H != 0 {
		G = H
		goto u
	}
	k = F
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	I = k + l
	J = n
	goto f
m:
	y = l0 + 16
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		o = e
		p = y
		goto c
	}
	l = e
	n = y
	goto g
e:
	m.StepsLeft = b - 1
	v = Fn10259(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if v < 0 {
		c = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	w = Fn5291(m, ab, 8664280)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if w < 0 {
		c = d
		goto a
	}
	x = v + u + w
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	l = x
	n = l0 + 16
	goto g
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	h = V
x:
	if h == 0 {
		c = d
		goto a
	}
	if h == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = W
z:
	if i == 0 {
		c = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if X != 2 {
		c = d
		goto a
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	t = Fn5260(m, Y, s, l0+28)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if t < 0 {
		c = d
		goto a
	}
	u = t
	goto e
w:
	h = 0
	goto x
y:
	i = 0
	goto z
b:
	m.StepsLeft = b
	return 0
v:
	o = x
	p = l0 + 16
	goto c
p:
	j = -1
	goto r
s:
	k = -1
	goto d
t:
	k = 0
	goto d
n:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	at = Fn5291(m, as, 8761975)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	P = at + O
	goto o
}
func Fn10300(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, w, b, x, y, z, i, A, B, C, D, d, j, E, F, k int32
	var G, f, H, l, I, n, o, p, J, K, L, N, g, q, O, r int32
	var P, s, Q, t, R, e, u, v int32
	h = 0
	w = m.G0
	b = w - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	z = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 72
	if y == 8 {
		goto d
	}
	i = h
e:
	m.StepsLeft = c - 1
	A = Fn710(m, x, i, 8718321, b+16)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	d = *(*int32)(unsafe.Add(a, uint32(D-8)))
	if d == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	k = 0
	m.StepsLeft = c - 1
	G = Fn10729(m, F, k, k)
	a = m.M
	c = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if G != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto h
	}
	g = -1
	q = 0
	if base.B2i32(d == q)|base.B2i32(f == q) != 0 {
		e = g
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if O == 0 {
		e = g
		goto b
	}
	m.StepsLeft = c - 1
	r = Fn10271(m, d, o, f, n)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if r < 0 {
		e = g
		goto b
	}
	m.StepsLeft = c - 1
	s = Fn10266(m, d, p)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if s == -1 {
		e = g
		goto b
	}
	m.StepsLeft = c - 1
	t = Fn10255(m, d)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if t == -1 {
		e = g
		goto b
	}
	e = r + s + t
b:
	u = e
i:
	if u == -1 {
		goto j
	}
	v = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return
d:
	i = l0 + 16
	goto e
a:
	m.StepsLeft = c
	return
f:
	j = 0
	m.StepsLeft = c - 1
	Fn4470(m, j, 8424944, j)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = 8553041
	if H == 8 {
		goto l
	}
	l = 3
m:
	m.StepsLeft = c - 1
	Fn679(m, l, 8500683, b)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
l:
	l = 2
	goto m
h:
	m.StepsLeft = c - 1
	J = Fn10271(m, d, o, f, n)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		goto n
	}
	m.StepsLeft = c - 1
	L = Fn10255(m, d)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = L
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	v = 2
	goto k
}
func Fn10516(m *base.Module, l0 float64) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, y, h int64
	var c, l, n int32
	var z, A, B, o, p, q, C, D, d, i, E, F, G, H, I, j float64
	var r, k, s, e, t, u, v, w, x float64
	f = base.I64_reinterpret_f64(l0)
	c = base.I32_wrap_i64(int64(uint64(f)>>52)) & 2047
	if uint32(c-969) < 63 {
		goto b
	}
	if uint32(c) < 969 {
		goto c
	}
	if uint32(c) < 1033 {
		l = 0
		goto a
	}
	if f == -4503599627370496 {
		goto d
	}
	if c == 2047 {
		goto e
	}
	if f < 0 {
		goto f
	}
	m.StepsLeft = a - 1
	A = Fn10513(m, 0, float64(3.105036184601418e+231))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return A
a:
	B = *(*float64)(unsafe.Add(b, _consts[139]))
	o = *(*float64)(unsafe.Add(b, _consts[140]))
	p = base.F64_add(base.F64_mul(l0, B), o)
	q = base.F64_sub(p, o)
	C = *(*float64)(unsafe.Add(b, _consts[141]))
	D = *(*float64)(unsafe.Add(b, _consts[142]))
	d = base.F64_add(base.F64_mul(q, C), base.F64_add(base.F64_mul(q, D), l0))
	i = base.F64_mul(d, d)
	E = *(*float64)(unsafe.Add(b, _consts[143]))
	F = *(*float64)(unsafe.Add(b, _consts[144]))
	G = *(*float64)(unsafe.Add(b, _consts[145]))
	H = *(*float64)(unsafe.Add(b, _consts[146]))
	g = base.I64_reinterpret_f64(p)
	n = base.I32_wrap_i64(g) << 4 & 2032
	I = *(*float64)(unsafe.Add(b, uint32(n)+uint32(_consts[147])))
	j = base.F64_add(base.F64_mul(base.F64_mul(i, i), base.F64_add(base.F64_mul(d, E), F)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(d, G), H)), base.F64_add(I, d)))
	y = *(*int64)(unsafe.Add(b, uint32(n)+uint32(_consts[148])))
	h = y + g<<45
	if l == 0 {
		goto g
	}
	x = base.F64_reinterpret_i64(h)
	m.StepsLeft = a
	return base.F64_add(base.F64_mul(x, j), x)
b:
	l = c
	goto a
c:
	m.StepsLeft = a
	return float64(1)
d:
	m.StepsLeft = a
	return float64(0)
e:
	m.StepsLeft = a
	return base.F64_add(l0, float64(1))
f:
	m.StepsLeft = a - 1
	z = Fn10513(m, 0, float64(1.2882297539194267e-231))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return z
g:
	if g&2147483648 == 0 {
		goto h
	}
	k = base.F64_reinterpret_i64(h + 4602678819172646912)
	s = base.F64_mul(k, j)
	e = base.F64_add(s, k)
	if base.F64_lt(e, float64(1)) != 0 {
		goto i
	}
	v = e
j:
	w = base.F64_mul(v, float64(2.2250738585072014e-308))
k:
	m.StepsLeft = a
	return w
h:
	r = base.F64_reinterpret_i64(h - 4544132024016830464)
	w = base.F64_mul(base.F64_add(base.F64_mul(r, j), r), float64(5.486124068793689e+303))
	goto k
i:
	t = float64(1)
	u = base.F64_add(e, t)
	v = base.F64_add(base.F64_add(u, base.F64_add(base.F64_add(s, base.F64_sub(k, e)), base.F64_add(e, base.F64_sub(t, u)))), float64(-1))
	goto j
}
func Fn10595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, O, n, B, P, C, o, Q, R, p, D, S, E, q, T int32
	var r, F, G, H, s, U, V, W, c, d, j, e, ah, t, u, I int32
	var J, X, K, Y, Z, L, v, w, x, f, g, h, y, z, aa, ab int32
	var N, ac, ad, ae, A, k, ai, af, ag, aj int32
	if l2 == 0 {
		goto e
	}
	i = l2 - 1
	if (l0^l1)&3 != 0 {
		goto f
	}
	l = 0
	if base.B2i32(l1&3 == l)|base.B2i32(i == l) == l {
		goto g
	}
	c = l1
	d = i
	j = base.B2i32(i != l)
	e = l0
b:
	if j == 0 {
		A = c
		k = e
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if base.B2i32(ah == 0)|base.B2i32(uint32(d) < 4) != 0 {
		v = c
		w = e
		x = d
		goto d
	}
	t = c
	u = e
	I = d
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	X = -2139062144
	if (16843008-J|J)&X != X {
		f = t
		g = u
		h = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	K = 4
	Y = u + K
	Z = t + K
	L = I - K
	if 3 < uint32(L) {
		t = Z
		u = Y
		I = L
		goto h
	}
	v = Z
	w = Y
	x = L
d:
	if x == 0 {
		A = v
		k = w
		goto c
	}
	f = v
	g = w
	h = x
a:
	y = f
	z = g
	aa = h
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ab)
	if ab == 0 {
		A = y
		k = z
		goto c
	}
	N = 1
	ac = z + N
	ad = y + N
	ae = aa - N
	if ae != 0 {
		y = ad
		z = ac
		aa = ae
		goto i
	}
	A = ad
	k = ac
c:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ai)
	af = A
	ag = k
j:
	m.StepsLeft = b - 1
	aj = Fn10596(m, af)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return aj + (ag - l0)
e:
	af = l1
	ag = l0
	goto j
f:
	v = l1
	w = l0
	x = i
	goto d
g:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(O)
	if O == 0 {
		goto k
	}
	n = l2 - 2
	B = 0
	P = 1
	C = l0 + P
	o = l1 + P
	if base.B2i32(o&3 == B)|base.B2i32(n == B) != 0 {
		c = o
		d = n
		j = base.B2i32(n != B)
		e = C
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(Q)
	if Q == 0 {
		f = o
		g = C
		h = n
		goto a
	}
	R = 3
	p = l2 - R
	D = 0
	S = 2
	E = l0 + S
	q = l1 + S
	if base.B2i32(q&R == D)|base.B2i32(p == D) != 0 {
		c = q
		d = p
		j = base.B2i32(p != D)
		e = E
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(T)
	if T == 0 {
		f = q
		g = E
		h = p
		goto a
	}
	r = l2 - 4
	F = 0
	G = 3
	H = l0 + G
	s = l1 + G
	if base.B2i32(s&G == F)|base.B2i32(r == F) != 0 {
		c = s
		d = r
		j = base.B2i32(r != F)
		e = H
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(U)
	if U == 0 {
		f = s
		g = H
		h = r
		goto a
	}
	V = 4
	W = l2 - 5
	c = l1 + V
	d = W
	j = base.B2i32(W != 0)
	e = l0 + V
	goto b
k:
	f = l1
	g = l0
	h = i
	goto a
}
func Fn10717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, A, B, g, q, C, h, D, E, r, d, F, G int32
	var H, c, I, J, K, s, L, N, t, u, v, O, i, w, P, f int32
	var Q, x, R, S, e, y, T, U, j, k, V, z, W, X int32
	var Y, Z int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if p != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3270(m, n, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	g = 12715888
	q = B
g:
	if q&255 == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	h = Fn4668(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if h != 0 {
		r = h
		d = h
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 0
a:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return X + 28
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	m.StepsLeft = b - 1
	c = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, r, l2, 0, l0+F)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	s = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+N != c {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S != 10 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y - 1
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if z&65280 == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	goto a
f:
	g = o
	q = p
	goto g
b:
	m.StepsLeft = b
	return 0
h:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	r = C
	d = 0
	goto d
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&65280 == 0 {
		f = c
		goto e
	}
	if t&255 == 10 {
		goto k
	}
	i = c
l:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
	f = i
e:
	Y = *(*int64)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(x))) = Y
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if O == 0 {
		f = v
		goto e
	}
	i = v
	goto l
j:
	Z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto a
	goto a
}
