package p48

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p42"
	"unsafe"
)

func Fn359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, j, k, r, D, s, l, t, f, g, E, u, F, G, v int32
	var n, w, o, h, p, x, H, I, J, K, L, N, O, P, Q, q int32
	var R, i, S, T, d, y, z, U, e, V, W, X, Y, Z, aa, ab int32
	var A, ac, B, ad, ae, af, ag, ah, ai int32
	_, _ = J, ah
	C = m.G0
	c = C - 16
	m.G0 = c
	j = l2 + 44
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = *(*int32)(unsafe.Add(a, uint32(k+(r|D)<<2)))
	if s == -1 {
		goto d
	}
	l = s + k
	t = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if t == l0 {
		o = l
		goto e
	}
	f = l
	g = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(E != r) != 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u != F {
		goto f
	}
	m.StepsLeft = b - 1
	G = Fn10583(m, g+16, l0+16, u)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		o = f
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v == -1 {
		goto d
	}
	n = v + k
	w = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if w != l0 {
		f = n
		g = w
		goto g
	}
	o = n
e:
	h = o
h:
	if h != 0 {
		goto i
	}
	if l3 == 0 {
		goto j
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = N | 16
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if O == 1 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if q != 0 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		d = l1
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if S&64 != 0 {
		d = l1
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	d = l1
a:
	if l3 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	ah = Fn4539(m, j, l0, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	h = 0
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if p == l1 {
		goto q
	}
	x = 0
r:
	if x != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	J = Fn362(m, p, H, l1, I, l2, h, l4)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto c
q:
	x = l3
	goto r
b:
	m.StepsLeft = b
	return
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if L&64 == 0 {
		goto l
	}
	goto k
m:
	m.StepsLeft = b - 1
	P = Fn363(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	d = P
	goto a
n:
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
	goto o
p:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = y + 1
	z = y * 24
	U = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	e = z + U
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if V&64 != 0 {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	*(*int32)(unsafe.Add(a, uint32(l2)+52)) = W & -17
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if X&64 == 0 {
		goto t
	}
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		m.StepsLeft = b - 1
		ab = Fn4486(m, l0+16, aa)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	}
s:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	B = (A | ac) << 2
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	ae = *(*int32)(unsafe.Add(a, uint32(B+ad)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(af+B))) = z
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = ag + 1
	goto c
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y + 1
	goto u
}
func Fn424(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, s, t, J, u, v, w, K, f, x, L, i, j, k, l int32
	var N, O, n, y, o, p, z, P, e, q, Q, R, S, T, c, A int32
	var U, B, C, D, h, g, E, V, F, W, X, Y, G, Z, H, aa int32
	var ab, ac, ad, ae, af, ag, r int32
	I = m.G0
	d = I - 32
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s-3) <= 4294967293 {
		goto g
	}
	v = l0 + 48
	w = 9
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K != 8 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if s == 1 {
		n = 10397548
		goto d
	}
	x = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 7 {
		goto i
	}
	i = 6
	j = x
	k = w
	l = 2
e:
	m.StepsLeft = b - 1
	Fn672(m, k, l, 0, i, j)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
d:
	y = 12716208
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(y)))
	if o == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p != 0 {
		goto l
	}
m:
	y = o + 32
	goto j
i:
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	n = O
	goto d
g:
	t = 1
	m.StepsLeft = b - 1
	Fn671(m, t, 2)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		u = 0
		i = u
		j = 0
		k = t
		l = u
		goto e
	}
a:
	m.StepsLeft = b
	return
h:
	i = 18
	j = v
	k = w
	l = 1
	goto e
n:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R == 0 {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(q)+196))
	if c == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A&1 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U == e {
		goto c
	}
	if A&4 == 0 {
		goto p
	}
q:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4426(m, c, X, e)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
f:
	goto n
k:
	e = 0
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if z|base.B2i32(P != 1) != 0 {
		e = z
		goto f
	}
	goto m
o:
	S = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8622442, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
c:
	G = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if Z != 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G)+12))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = af
s:
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	goto b
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B != 0 {
		goto t
	}
	C = c
u:
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = D
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto w
	}
	if e != h {
		goto x
	}
	F = 1
y:
	if F != 0 {
		goto c
	}
	goto q
t:
	C = B
	goto u
x:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h = W
	goto v
w:
	g = e
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 0
	if base.B2i32(g == E)|base.B2i32(D == g) != 0 {
		F = base.B2i32(g != E)
		goto y
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = V
	goto z
r:
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if H == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	ac = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, f, e, n)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	r = ac
	goto s
A:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8579725, d+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn450(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, y, U, i, V, W, z, A, X, e, Y, B, C, D, Z, aa int32
	var ab, E, ac, ad, F, ae, af, ag, ah, c, j, k, ai, G, l, n int32
	var o, H, I, J, p, K, q, d, aj, r, ak, al, L, N, s, t int32
	var O, P, am, an, Q, f, R, g, S, T, u, v, w, x, ao int32
	h = 0
	y = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if y&-2 != 2 {
		goto l
	}
	i = l0 - -64
	V = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if V == 6 {
		goto m
	}
	z = 2
	m.StepsLeft = a - 1
	A = Fn689(m, i, z)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if A != 0 {
		e = A
		goto f
	}
	u = i
	v = 9
	w = z
	x = 4
g:
	m.StepsLeft = a - 1
	Fn672(m, v, w, 0, x, u)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
l:
	m.StepsLeft = a - 1
	Fn671(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		u = h
		v = 1
		w = h
		x = h
		goto g
	}
a:
	m.StepsLeft = a
	return
f:
	if y != 2 {
		goto n
	}
	if l2 == 0 {
		goto c
	}
h:
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aa != 6 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	m.StepsLeft = a - 1
	E = Fn3210(m, ab)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if E != 0 {
		c = E
		goto i
	}
	goto b
m:
	W = *(*int32)(unsafe.Add(b, uint32(i)))
	e = W
	goto f
j:
	m.StepsLeft = a
	return
i:
	if l2 != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if e != j {
		goto o
	}
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
c:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch ad - 6 {
	case 0:
		goto q
	default:
		goto b
	case 2:
		goto r
	}
n:
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	switch Y - 2 {
	case 0:
		goto c
	case 1:
		goto h
	default:
	}
	B = 3
	C = l0 + 80
	m.StepsLeft = a - 1
	D = Fn693(m, C, B)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	switch D {
	case 0:
		goto c
	default:
		goto h
	case 2:
		u = C
		v = 9
		w = B
		x = D
		goto g
	}
r:
	ag = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	ah = *(*int32)(unsafe.Add(b, uint32(ag)+16))
	c = ah
	goto i
q:
	if l2 != 0 {
		goto s
	}
	F = 8542317
t:
	m.StepsLeft = a - 1
	Fn4464(m, 8192, F, 0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(b, _consts[0]))
	if af != 0 {
		goto j
	}
	goto b
s:
	F = 8542250
	goto t
d:
	m.StepsLeft = a - 1
	d = Fn3209(m, e, 0, 128)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = 0
	ak = base.B2i32(c != d)
	if base.B2i32(d == r)|base.B2i32(ak|base.B2i32(l2 == r) == r) != 0 {
		goto b
	}
	if c != d {
		goto u
	}
v:
	T = 3
w:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = T
	goto j
o:
	k = *(*int32)(unsafe.Add(b, uint32(j)+12))
	ai = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if k != ai {
		goto d
	}
	G = 16
	l = 0
	if k == l {
		q = l
		goto k
	}
	n = j + G
	o = e + G
	H = k
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if I == J {
		goto y
	}
	q = I - J
k:
	if q != 0 {
		goto d
	}
	goto p
y:
	p = 1
	K = H - p
	if K != 0 {
		n = n + p
		o = o + p
		H = K
		goto x
	}
	q = l
	goto k
u:
	al = int32(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	if al&1 != 0 {
		goto z
	}
	Q = c
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	R = base.B2i32(f == d)
	if f == d {
		g = R
		goto e
	}
	if f != 0 {
		Q = f
		goto A
	}
	g = R
e:
	S = g
B:
	if S == 0 {
		T = 2
		goto w
	}
	goto v
z:
	L = *(*int32)(unsafe.Add(b, uint32(c)+272))
	if L == 0 {
		goto C
	}
	N = L + 1
	s = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = N - 1
	O = 0
	P = base.B2i32(t != O)
	if t == O {
		g = P
		goto e
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)+288))
	an = *(*int32)(unsafe.Add(b, uint32(am+s)))
	if an != d {
		N = t
		s = s + 4
		goto D
	}
	g = P
	goto e
C:
	S = 0
	goto B
}
func Fn456(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, N, c, v, O, w, P, f, x, y, z, Q, R, A, S, o int32
	var p, q, r, T, U, V, g, W, X, B, s, t, C, Y, h, Z int32
	var aa, i, u, ab, d, D, ac, E, F, G, j, e, H, ad, I, ae int32
	var k, af, ag, J, ah, ai, aj, K, ak, al, l, am, an, L, ao, ap int32
	var aq int32
	_, _ = ai, ap
	n = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	v = 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != v {
		goto h
	}
	f = l0 + 48
	x = 9
	y = 32
	z = 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch Q - 6 {
	case 0:
		goto i
	default:
		o = x
		p = f
		q = z
		r = y
	case 2:
		goto j
	}
c:
	m.StepsLeft = b - 1
	Fn672(m, o, q, 0, r, p)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	W = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	B = 12716208
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(B)))
	if s == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != 0 {
		goto m
	}
n:
	B = s + 32
	goto k
j:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	g = V
	goto e
h:
	w = 1
	m.StepsLeft = b - 1
	Fn671(m, w, w)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		o = v
		p = n
		q = n
		r = n
		goto c
	}
a:
	m.StepsLeft = b
	return
i:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	A = Fn3210(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if A != 0 {
		g = A
		goto e
	}
	o = x
	p = f
	q = z
	r = y
	goto c
o:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+64))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+60))
	i = aa
	u = Z * 24
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u != 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != ak {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, uint32(al)+100))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if am&64 != 0 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
	L = 262
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ap = Fn4552(m, ao, c)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
f:
	goto o
l:
	h = 0
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if C|base.B2i32(Y != 1) != 0 {
		h = C
		goto f
	}
	goto n
q:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if ab == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D&1 != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac == h {
		goto g
	}
	if D&4 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if E != 0 {
		goto t
	}
	F = d
u:
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	j = G
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto w
	}
	if h != j {
		goto x
	}
	I = 1
y:
	if I == 0 {
		goto b
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if af&64 != 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
	J = 262
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ai = Fn4552(m, ah, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	K = 24
	i = i + K
	u = u - K
	goto p
t:
	F = E
	goto u
x:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+8))
	j = ae
	goto v
w:
	e = h
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = 0
	if base.B2i32(e == H)|base.B2i32(G == e) != 0 {
		I = base.B2i32(e != H)
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e = ad
	goto B
z:
	J = 6
	goto A
r:
	L = 6
	goto s
}
func Fn462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, F, f, G, H, q, r, I, c, g, J, s, t, u int32
	var K, h, i, j, k, L, d, N, O, v, P, w, x, y, z, A int32
	var B, Q, R, S, T, U, V, W, X, e, C, D, E, l int32
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto h
	}
	f = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto i
	}
	q = 1
	m.StepsLeft = b - 1
	r = Fn689(m, f, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if r != 0 {
		c = r
		goto d
	}
	h = 9
	i = f
	j = 4
	k = q
e:
	m.StepsLeft = b - 1
	Fn672(m, h, k, 0, j, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&32 == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(O) <= uint32(int32(uint32(v-1)>>2)) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, uint32(P+v)))
	if w == 0 {
		goto c
	}
	x = 2
	y = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if y&l3 != 0 {
		goto j
	}
	z = 3
k:
	if y&l2 != l2 {
		goto l
	}
	A = z
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	m.StepsLeft = b
	return
n:
	d = base.B2i32(u != 0)
	goto b
o:
	d = 0
	goto b
h:
	p = 1
	m.StepsLeft = b - 1
	Fn671(m, p, 2)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		h = p
		i = n
		j = 0
		k = n
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	g = 1
	if o == g {
		d = g
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch J - 2 {
	case 0:
		goto o
	case 1:
		d = g
		goto b
	default:
	}
	s = 2
	t = l0 - -64
	m.StepsLeft = b - 1
	u = Fn693(m, t, s)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u != 2 {
		goto n
	}
	h = 9
	i = t
	j = s
	k = 2
	goto e
i:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	c = H
	goto d
c:
	if d == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	W = Fn3210(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = W
f:
	C = 2
	if e == 0 {
		l = C
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if D&l2 != l2 {
		l = C
		goto g
	}
	if D&l3 != 0 {
		goto q
	}
	E = 3
r:
	l = E
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	m.StepsLeft = b
	return
j:
	z = x
	goto k
l:
	A = x
	goto m
p:
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Q == 92 {
		goto s
	}
	m.StepsLeft = b - 1
	U = Fn4502(m, B, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = U
	goto f
s:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	S = Fn4500(m, B, c+17, R-1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
	goto f
q:
	E = 2
	goto r
}
func Fn479(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, y, o, z, A, p, B, c, C, q, D, k, f, d, e, r int32
	var s, t, E, g, F, G, H, I, J, K, L, h, u, l, N, O int32
	var n, P, Q, R, v, i, j, w int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	o = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b - 1
	Fn4514(m, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(p)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = *(*int32)(unsafe.Add(a, uint32(p)+16))
	k = B * 24
	f = D
	d = q
	e = C + q<<4
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	R = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R + (d - Q)
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn670(m)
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
a:
	w = 24
	k = k - w
	f = f + w
	d = i
	e = j
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	i = d + 1
	j = h + 16
	goto a
c:
	v = 6
	goto d
g:
	r = f + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s == 0 {
		i = d
		j = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if E&11 != l2 {
		i = d
		j = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if g == 0 {
		i = d
		j = e
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if F == 0 {
		i = d
		j = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(G) <= uint32(d) {
		goto h
	}
	h = e
	u = s
i:
	if u == 13 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if O&64 != 0 {
		goto c
	}
	n = g
k:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
	v = 262
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I + (d - H)
	m.StepsLeft = b - 1
	Fn4512(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = L + d<<4
	u = K
	goto i
j:
	l = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if N&64 == 0 {
		n = l
		goto k
	}
	goto c
	goto c
}
func Fn519(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, f, O, P, c, g, h, s, Q, R, d, t, S, i, u int32
	var j, T, k, U, V, v, W, w, x, y, X, Y, e, l, z, n int32
	var Z, o, aa, ab, A, ac, B, C, D, E, ad, p, F, q, ae, r int32
	var af, ag, G, ah, H, I, J, ai, aj, ak, K int32
	_, _, _ = U, aa, af
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if L != 7 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(f)+20))
	P = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = P
	g = 1
	h = O
	s = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Q&4 != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = R
	t = c + 24
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S != 0 {
		goto g
	}
	K = g
h:
	c = t
	g = K
	h = h - 1
	s = d
	goto d
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8397506, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	d = s
	t = c + 16
	goto f
g:
	if g&1 == 0 {
		goto i
	}
j:
	if d != 0 {
		goto k
	}
l:
	m.StepsLeft = b - 1
	Fn520(m, c, l1)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	K = 0
	goto h
i:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = u + 2
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(j) < uint32(T) {
		w = i
		x = j
		y = u
		goto n
	}
	k = j
o:
	m.StepsLeft = b - 1
	U = Fn5011(m, l1, k, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = v
	x = k
	y = W
n:
	X = 8236
	*(*uint16)(unsafe.Add(a, uint32(w+y)+16)) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = x
	goto j
m:
	k = 2
	goto o
k:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l != 0 {
		goto p
	}
	o = e
q:
	m.StepsLeft = b - 1
	aa = Fn5011(m, l1, o, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = o
	C = A
	D = ac
r:
	if e != 0 {
		goto s
	}
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = B
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = F + 2
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(q) < uint32(ae) {
		H = p
		I = q
		J = F
		goto v
	}
	r = q
w:
	m.StepsLeft = b - 1
	af = Fn5011(m, l1, r, 0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = G
	I = r
	J = ah
v:
	ai = 8250
	*(*uint16)(unsafe.Add(a, uint32(H+J)+16)) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = I
	goto l
p:
	z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = z + e
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(n) < uint32(Z) {
		B = n
		C = l
		D = z
		goto r
	}
	o = n
	goto q
s:
	E = 16
	base.MemoryCopy(m, C+D+E, d+E, e)
	goto t
u:
	r = 2
	goto w
}
func Fn526(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, c, d, aa, v, w, x, y, ab, z, ac, ad, A, o, ae, e int32
	var f, B, af, p, C, D, ag, E, ah, F, G, j, k, H, q, I int32
	var ai, J, aj, ak, K, r, al, L, am, N, an, ao, ap, aq, ar, g int32
	var O, s, h, i, as, P, Q, at, au, av, R, S, l, t, aw, n int32
	var ax, ay, az, aA, T, u, aB, U, V, aC, aD, W, aE, aF, aG, aH int32
	var X, Y, aI, aJ, aK int32
	var aL, aM int64
	Z = m.G0
	c = Z - 32
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn4362(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == v {
		goto c
	}
	x = d + 32
	y = w << 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ab&2 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if z == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+z)))
	A = ad
f:
	o = *(*int32)(unsafe.Add(a, uint32(A)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ae != 1 {
		goto g
	}
	j = o
	k = x
	H = y
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(k))) = aM
	q = 16
	I = H - q
	if I != 0 {
		j = j + q
		k = k + q
		H = I
		goto h
	}
c:
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	if ai != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10397548
j:
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	if K != r {
		goto k
	}
	N = r
l:
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+124))
	m.StepsLeft = b - 1
	Fn509(m, N, d, 5, ao, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	if aq != l0 {
		goto m
	}
n:
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	if g != 0 {
		goto o
	}
p:
	m.StepsLeft = b - 1
	O = Fn3197(m)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto q
	}
	s = 8614188
r:
	m.StepsLeft = b - 1
	h = Fn10596(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i = Fn4978(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	P = i + 16
	if h != 0 {
		goto s
	}
t:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(h+P))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	m.StepsLeft = b - 1
	Fn509(m, Q, d, 3, au, c+16)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	if R == -1 {
		goto u
	}
	U = R
v:
	V = U
w:
	X = V
x:
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	m.StepsLeft = b - 1
	Fn509(m, 0, d, Y, aJ, c+16)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK == 0 {
		m.G0 = c + 32
		m.StepsLeft = b
		return d
	}
a:
	m.StepsLeft = b
	return 0
d:
	A = l0 + 32
	goto f
g:
	e = o
	f = x
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 4
	af = *(*int32)(unsafe.Add(a, uint32(e+B)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	C = 8
	D = *(*int32)(unsafe.Add(a, uint32(e+C)))
	*(*int32)(unsafe.Add(a, uint32(f+C))) = D
	*(*int32)(unsafe.Add(a, uint32(f+B))) = af
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if D&65280 != 0 {
		goto z
	}
A:
	E = 12
	ah = *(*int32)(unsafe.Add(a, uint32(e+E)))
	*(*int32)(unsafe.Add(a, uint32(f+E))) = ah
	F = 16
	G = e + F
	if G != o+y {
		e = G
		f = f + F
		goto y
	}
	goto c
z:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
	goto A
i:
	J = 0
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	m.StepsLeft = b - 1
	Fn491(m, c, J, aj<<1&2, J)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b - 1
	al = Fn4717(m, K, r)
	a = m.M
	b = m.StepsLeft
	if al&1 != 0 {
		goto B
	}
	L = 12621812
C:
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	N = am
	goto l
B:
	L = 12621688
	goto C
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aC&64 != 0 {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aD + 1
	W = 262
E:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.StepsLeft = b - 1
	Fn509(m, 0, d, 3, aF, c+16)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	X = aH
	goto x
m:
	ar = *(*int32)(unsafe.Add(a, _consts[13]))
	if l0 != ar {
		goto p
	}
	goto n
q:
	s = O + 16
	goto r
s:
	base.MemoryCopy(m, P, s, h)
	goto t
u:
	S = 12716208
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(S)))
	if l == 0 {
		goto G
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if t != 0 {
		goto H
	}
I:
	S = l + 32
	goto F
J:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto K
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if ay == 0 {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if az != 149 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aA != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	if T != 0 {
		u = T
		goto e
	}
b:
	u = n
e:
	aB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	U = aB
	goto v
G:
	V = 0
	goto w
H:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aw != 1 {
		goto J
	}
	goto I
K:
	ax = *(*int32)(unsafe.Add(a, uint32(t)+68))
	u = ax
	goto e
D:
	W = 6
	goto E
}
func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, y, c, e, z, f, A, g, B, h, C, D, E, i, u, F int32
	var G, H, I, d, j, J, k, K, l, L, n, N, O, P, o, v int32
	var Q, R, S, T, w, U, p, V, q, W, r, X, Y, Z, s, x int32
	var aa, ab, ac int32
	_, _, _ = C, N, X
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
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if U&w != 0 {
		goto e
	}
f:
	m.StepsLeft = b - 1
	Fn619(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(J) <= uint32(d) {
		goto b
	}
	if d != 0 {
		goto h
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn609(m, l0, S, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn609(m, l0, H, l2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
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
	C = Fn5011(m, l0, h, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = h
	u = E
n:
	F = 124
	*(*uint8)(unsafe.Add(a, uint32(i+u+15))) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = i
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
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(L) {
		o = l
		v = k
		goto q
	}
	n = l
r:
	m.StepsLeft = b - 1
	N = Fn5011(m, l0, n, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = n
	v = P
q:
	Q = 38
	*(*uint8)(unsafe.Add(a, uint32(o+v+15))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = o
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
	X = Fn5011(m, l0, r, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = r
	x = Z
u:
	aa = 63
	*(*uint8)(unsafe.Add(a, uint32(s+x+15))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = s
	goto f
s:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) < uint32(W) {
		s = q
		x = p
		goto u
	}
	r = q
	goto t
}
func Fn637(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, b, K int64
	_, _, _, _, _, _ = i, j, k, n, o, s
	c = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	i = 12622576
	E = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = E
	F = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, _consts[23])) = 0
	*(*int64)(unsafe.Add(a, _consts[24])) = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = 4
	G = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = G
	j = 12622612
	H = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = H
	*(*int32)(unsafe.Add(a, _consts[27])) = 0
	*(*int64)(unsafe.Add(a, _consts[28])) = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = 8
	k = 12622608
	l = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l
	n = 12622600
	I = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = I
	o = 12622592
	J = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = J
	p = 0
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(p)
	b = 0
	*(*int64)(unsafe.Add(a, _consts[30])) = b
	*(*int64)(unsafe.Add(a, _consts[31])) = b
	q = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	r = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = r
	s = 12715468
	K = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = base.I64_rotl(K, int64(32))
	t = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = t
	u = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = u
	v = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = v
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = w
	x = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = x
	y = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = y
	z = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = z
	A = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = A
	B = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = B
	C = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = C
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	D = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = D
	return
}
func Fn802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn10458(m, y, l1, l2, h)
	a = m.M
	b = m.StepsLeft
	if i < h {
		goto h
	}
	if i == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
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
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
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
	Fn3125(m, n, 7, p, p, p, Z, aa)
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
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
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
	w = Fn10412(m, d+8, 1, k)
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
	O = *(*int32)(unsafe.Add(a, _consts[45]))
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
	R = *(*int32)(unsafe.Add(a, _consts[45]))
	if R == 6 {
		e = h
		goto b
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	T = S | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(T)
	goto a
i:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	V = U | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(V)
	e = h
	goto b
j:
	m.StepsLeft = b
	return 0
}
func Fn842(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, j, f, c, l, e, q, k, n, r, s, t, u, g, v int32
	var w, h, x, y, i, z, o, A, B int32
	m.StepsLeft = b - 1
	d = Fn4981(m, 3, l1, 24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1 * 3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	f = l0
	c = j
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(l0+l1) {
		goto e
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(u)
	g = c - j
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn4983(m, d, 1, g, 24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
		y = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = y & -513
		m.StepsLeft = b
		return h
	}
a:
	m.StepsLeft = b
	return 0
d:
	f = l
	c = c + 1
	goto b
e:
	l = f + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e == 32 {
		goto f
	}
	k = 255
	n = 0
	if base.B2i32(base.B2i32(uint32(e) < 48)&base.B2i32(uint32((e-47)&k) < 254)|base.B2i32(uint32((e-58)&k) < 7)|base.B2i32(122 < uint32(e)) == n)&(base.B2i32(e == 95)|base.B2i32(uint32((e-97)&k) < 250)) == n {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	goto d
f:
	q = 43
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(q)
	goto d
g:
	r = 37
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
	f = l
	c = c + 3
	goto b
c:
	m.StepsLeft = b - 1
	i = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	o = g + 1
	if o != 0 {
		goto h
	}
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&64 == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return i
h:
	base.MemoryCopy(m, i+16, j, o)
	goto i
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B - 1
	goto k
}
func Fn849(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, j, f, d, e, l, k, n, q, r, s, t, g, u, v int32
	var h, w, x, i, y, o, z, A int32
	m.StepsLeft = b - 1
	c = Fn4981(m, 3, l1, 24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1 * 3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	j = c + 16
	f = l0
	d = j
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(l0+l1) {
		goto d
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(t)
	g = d - j
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn4983(m, c, 1, g, 24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
		x = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = x & -513
		m.StepsLeft = b
		return h
	}
a:
	m.StepsLeft = b
	return 0
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	l = f + 1
	k = 255
	n = 0
	if base.B2i32(base.B2i32(e != 95)&base.B2i32(uint32((e-91)&k) < 6)|(base.B2i32(uint32(e) < 48)&base.B2i32(uint32((e-47)&k) < 254)|base.B2i32(uint32((e-58)&k) < 7)) == n)&(base.B2i32(e == 126)|base.B2i32(uint32(e) < 123)) != n {
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(e)
		f = l
		d = d + 1
		goto b
	}
	q = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(s)
	f = l
	d = d + 3
	goto b
c:
	m.StepsLeft = b - 1
	i = Fn4978(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	o = g + 1
	if o != 0 {
		goto e
	}
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return i
e:
	base.MemoryCopy(m, i+16, j, o)
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A - 1
	goto h
}
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, w, e, h, g, i, x, j, o, y, z, p, A, k, q, r int32
	var s, t, f, d, u, c, B, l, v, C, D, E, F, G int32
	_ = y
	n = 0
	w = m.G0
	e = w - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == n {
		goto e
	}
	if 1431655766 <= uint32(l2) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = g + l2*3
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(x) {
		k = h
		q = i
		r = g
		s = g
		goto f
	}
	j = i
	o = g
g:
	m.StepsLeft = b - 1
	y = Fn5011(m, l0, j, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(p)+12))
	k = p
	q = j
	r = A
	s = o
f:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	t = k + r + 16
	f = l1
	d = t
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) < uint32(l1+l2) {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = s - t + d
	m.G0 = e + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	m.StepsLeft = b - 1
	Fn4466(m, 1, 8688021, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 1431655765 < uint32(l2) {
		goto a
	}
	j = l2 * 3
	o = n
	goto g
b:
	m.StepsLeft = b
	return
d:
	f = u
	d = d + 1
	goto c
h:
	u = f + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l3|base.B2i32(c != 32) == 0 {
		goto i
	}
	l = 255
	v = 0
	if base.B2i32(base.B2i32(c != 95)&base.B2i32(uint32((c-91)&l) < 6)|(base.B2i32(uint32(c) < 48)&base.B2i32(uint32((c-47)&l) < 254)|base.B2i32(uint32((c-58)&l) < 7)) == v)&(l3&base.B2i32(c == 126)|base.B2i32(uint32(c) < 123)) == v {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c)
	goto d
i:
	B = 43
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(B)
	goto d
j:
	C = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(E)
	f = u
	d = d + 3
	goto c
}
func Fn860(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, h, n, z, A, B, C, o, d, D, j, p, k, E, l int32
	var F, G, q, H, r, s, t, e, I, J, K, u, L, N, f, O int32
	var P, v, Q, R, S, g, T, U, w, V, x, W int32
	var i int64
	_, _ = F, R
	y = m.G0
	c = y - 1056
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[47]))
	if h == 0 {
		goto a
	}
	n = 0
	m.StepsLeft = b - 1
	z = Fn3139(m, h, n, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1048)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+1040)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+1032)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+1024)) = i
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	B = Fn3128(m, h)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		goto c
	}
	o = 1024
	base.MemoryFill(m, c, int32(0), o)
	m.StepsLeft = b - 1
	d = Fn3126(m, h, c, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if d <= 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if j != 0 {
		goto f
	}
	l = d
g:
	m.StepsLeft = b - 1
	F = Fn5011(m, c+1024, l, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	H = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = q
	s = l
	t = H
h:
	if d != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	I = *(*int32)(unsafe.Add(a, _consts[48]))
	if I != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	L = Fn861(m, l1, c+1024, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto l
	}
	if d == 1024 {
		goto e
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if Q == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	R = Fn861(m, l1, c+1024, 1)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if g == 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if T&64 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	w = U - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
a:
	m.G0 = c + 1056
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn4930(m, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = p + d
	E = *(*int32)(unsafe.Add(a, uint32(c)+1028))
	if uint32(k) < uint32(E) {
		r = j
		s = k
		t = p
		goto h
	}
	l = k
	goto g
i:
	base.MemoryCopy(m, r+t+16, c, d)
	goto j
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if J&64 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	u = K - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	x = e
	goto d
l:
	f = *(*int32)(unsafe.Add(a, uint32(c)+1024))
	if f == 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if O&64 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	v = P - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v == 0 {
		x = f
		goto d
	}
	goto a
	goto a
}
func Fn966(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	a := m.M
	var P, h, u, aD, Q, R, aE, S, v, aF, aG, aH, aI, T, i, w int64
	var aJ, U, V, aK, W, x, aL, aM, aN, aO, X, j, y, aP, Y, Z int64
	var aQ, aa, z, aR, aS, aT, aU, ab, k, A, aV, ac, ad, aW, ae, B int64
	var aX, aY, aZ, a0, af, l, C, a1, ag, ah, a2, ai, D, a3, a4, a5 int64
	var a6, aj, r, E, a7, ak, al, a8, am, F, a9, ba, bb, bc, an, ao int64
	var ap, s, n, G, bd, be, aq, bf, bg, ar, H, as, I, at, J, bh int64
	var au, K, L, t, bi, av, bj, bk, aw, ax, o, N, bl, ay, az, bm int64
	var aA, O, bn, bo, bp, bq int64
	var p, c, d, e, g, b, br, q, aB, bs, bt, aC int32
	P = 0
	h = 1000000
	p = l1 + 48
	c = l1 + 40
	u = *(*int64)(unsafe.Add(a, uint32(p)))
	if u < P {
		goto b
	}
	v = u
c:
	if h <= v {
		goto d
	}
e:
	T = 0
	i = 60
	d = l1 + 32
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	if w < T {
		goto f
	}
	x = w
g:
	if i <= x {
		goto h
	}
i:
	X = 0
	j = 60
	e = l1 + 24
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	if y < X {
		goto j
	}
	z = y
k:
	if j <= z {
		goto l
	}
m:
	ab = 0
	k = 24
	g = l1 + 16
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	if A < ab {
		goto n
	}
	B = A
o:
	if k <= B {
		goto p
	}
q:
	af = 0
	l = 12
	b = l1 + 8
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	if C < af {
		goto r
	}
	D = C
s:
	if l <= D {
		goto t
	}
u:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aj = 1
	r = 12
	q = l0 + 8
	E = *(*int64)(unsafe.Add(a, uint32(q)))
	if E < aj {
		goto v
	}
	F = E
w:
	if 13 <= F {
		goto x
	}
y:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ap = *(*int64)(unsafe.Add(a, uint32(l0)))
	if br != 0 {
		goto z
	}
	I = ao
	at = ap
	J = an
A:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if 0 <= J {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = bh - au
	K = I - au
	bt = base.B2i32(K <= 0)
	if K <= 0 {
		goto B
	}
	L = K
C:
	t = at - base.I64_extend_i32_u(bt)
	if t&3 == 0 {
		goto D
	}
E:
	aC = 9192960
F:
	bk = int64(*(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(L)<<2+aC))))
	aw = J + bk
	*(*int64)(unsafe.Add(a, uint32(g))) = aw
	I = L
	at = t
	J = aw
	goto A
b:
	aD = *(*int64)(unsafe.Add(a, uint32(c)))
	Q = -1
	R = base.I64_div_s(P+(u^Q), h)
	*(*int64)(unsafe.Add(a, uint32(c))) = aD + (R ^ Q)
	aE = *(*int64)(unsafe.Add(a, uint32(p)))
	S = aE + (R+1)*h
	*(*int64)(unsafe.Add(a, uint32(p))) = S
	v = S
	goto c
d:
	aF = *(*int64)(unsafe.Add(a, uint32(c)))
	aG = base.I64_div_u_s(v, h)
	*(*int64)(unsafe.Add(a, uint32(c))) = aF + aG
	aH = *(*int64)(unsafe.Add(a, uint32(p)))
	aI = base.I64_rem_s(aH, h)
	*(*int64)(unsafe.Add(a, uint32(p))) = aI
	goto e
f:
	aJ = *(*int64)(unsafe.Add(a, uint32(d)))
	U = -1
	V = base.I64_div_s(T+(w^U), i)
	*(*int64)(unsafe.Add(a, uint32(d))) = aJ + (V ^ U)
	aK = *(*int64)(unsafe.Add(a, uint32(c)))
	W = aK + (V+1)*i
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	x = W
	goto g
h:
	aL = *(*int64)(unsafe.Add(a, uint32(d)))
	aM = base.I64_div_u_s(x, i)
	*(*int64)(unsafe.Add(a, uint32(d))) = aL + aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	aO = base.I64_rem_s(aN, i)
	*(*int64)(unsafe.Add(a, uint32(c))) = aO
	goto i
j:
	aP = *(*int64)(unsafe.Add(a, uint32(e)))
	Y = -1
	Z = base.I64_div_s(X+(y^Y), j)
	*(*int64)(unsafe.Add(a, uint32(e))) = aP + (Z ^ Y)
	aQ = *(*int64)(unsafe.Add(a, uint32(d)))
	aa = aQ + (Z+1)*j
	*(*int64)(unsafe.Add(a, uint32(d))) = aa
	z = aa
	goto k
l:
	aR = *(*int64)(unsafe.Add(a, uint32(e)))
	aS = base.I64_div_u_s(z, j)
	*(*int64)(unsafe.Add(a, uint32(e))) = aR + aS
	aT = *(*int64)(unsafe.Add(a, uint32(d)))
	aU = base.I64_rem_s(aT, j)
	*(*int64)(unsafe.Add(a, uint32(d))) = aU
	goto m
n:
	aV = *(*int64)(unsafe.Add(a, uint32(g)))
	ac = -1
	ad = base.I64_div_s(ab+(A^ac), k)
	*(*int64)(unsafe.Add(a, uint32(g))) = aV + (ad ^ ac)
	aW = *(*int64)(unsafe.Add(a, uint32(e)))
	ae = aW + (ad+1)*k
	*(*int64)(unsafe.Add(a, uint32(e))) = ae
	B = ae
	goto o
p:
	aX = *(*int64)(unsafe.Add(a, uint32(g)))
	aY = base.I64_div_u_s(B, k)
	*(*int64)(unsafe.Add(a, uint32(g))) = aX + aY
	aZ = *(*int64)(unsafe.Add(a, uint32(e)))
	a0 = base.I64_rem_s(aZ, k)
	*(*int64)(unsafe.Add(a, uint32(e))) = a0
	goto q
r:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	ag = -1
	ah = base.I64_div_s(af+(C^ag), l)
	*(*int64)(unsafe.Add(a, uint32(l1))) = a1 + (ah ^ ag)
	a2 = *(*int64)(unsafe.Add(a, uint32(b)))
	ai = a2 + (ah+1)*l
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	D = ai
	goto s
t:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a4 = base.I64_div_u_s(D, l)
	*(*int64)(unsafe.Add(a, uint32(l1))) = a3 + a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)))
	a6 = base.I64_rem_s(a5, l)
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	goto u
v:
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	ak = -1
	al = base.I64_div_s(aj+(E^ak), r)
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7 + (al ^ ak)
	a8 = *(*int64)(unsafe.Add(a, uint32(q)))
	am = a8 + (al+1)*r
	*(*int64)(unsafe.Add(a, uint32(q))) = am
	F = am
	goto w
x:
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	ba = base.I64_div_u_s(F, r)
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9 + ba
	bb = *(*int64)(unsafe.Add(a, uint32(q)))
	bc = base.I64_rem_s(bb, r)
	*(*int64)(unsafe.Add(a, uint32(q))) = bc
	goto y
a:
	ax = 0
	o = 12
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	if N < ax {
		goto G
	}
	O = N
H:
	if o <= O {
		goto I
	}
J:
	m.StepsLeft = f
	return
z:
	s = ao
	n = ap
	G = an
K:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if 0 <= G {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd - 1
	if n&3 == 0 {
		goto L
	}
M:
	aB = 9192960
N:
	bg = int64(*(*int32)(unsafe.Add(a, uint32(aB+base.I32_wrap_i64(s)<<2))))
	ar = G + bg
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	H = s + 1
	bs = base.B2i32(12 < H)
	if 12 < H {
		goto O
	}
	as = H
P:
	s = as
	n = n + base.I64_extend_i32_u(bs)
	G = ar
	goto K
L:
	be = base.I64_rem_s(n, int64(400))
	aq = 0
	bf = base.I64_rem_s(n, int64(100))
	if base.B2i32(be == aq)|base.B2i32(bf != aq) != 0 {
		aB = 9192896
		goto N
	}
	goto M
O:
	as = s - 11
	goto P
B:
	L = I + 11
	goto C
D:
	bi = base.I64_rem_s(t, int64(400))
	av = 0
	bj = base.I64_rem_s(t, int64(100))
	if base.B2i32(bi == av)|base.B2i32(bj != av) != 0 {
		aC = 9192896
		goto F
	}
	goto E
G:
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	ay = -1
	az = base.I64_div_s(ax+(N^ay), o)
	*(*int64)(unsafe.Add(a, uint32(l1))) = bl + (az ^ ay)
	bm = *(*int64)(unsafe.Add(a, uint32(b)))
	aA = bm + (az+1)*o
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	O = aA
	goto H
I:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	bo = base.I64_div_u_s(O, o)
	*(*int64)(unsafe.Add(a, uint32(l1))) = bn + bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)))
	bq = base.I64_rem_s(bp, o)
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	goto J
}
func Fn1203(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, T, c, t, l, u, U, n, V, W, v, w, X, x, o, Y int32
	var Z, y, aa, ab, p, ac, ad, z, ae, af, A, B, C, D, E, F int32
	var G, H, I, ag, q, J, ah, K, ai, aj, L, f, j, d, N, ak int32
	var O, P, Q, e, al, am, g, r, an, k, h, i, ao, R, ap int32
	var S, aq, ar float32
	s = 0
	T = m.G0
	c = T - 16
	m.G0 = c
	t = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-4) <= 4294967292 {
		goto h
	}
	n = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 6 {
		goto i
	}
	v = 1
	m.StepsLeft = b - 1
	w = Fn689(m, n, v)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if w != 0 {
		x = w
		goto d
	}
	C = n
	D = v
	E = 4
j:
	F = 9
	G = E
	H = C
	I = D
k:
	m.StepsLeft = b - 1
	Fn672(m, F, I, 0, G, H)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	q = x + 16
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = 9214528
	m.StepsLeft = b - 1
	ai = Fn986(m, 8604561, q)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		g = K
		goto b
	}
	m.StepsLeft = b - 1
	aj = Fn986(m, 8419337, q)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		g = K
		goto b
	}
	S = base.F32_convert_i32_s(J)
	L = 0
	f = L
	j = L
	d = 9194448
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N != 0 {
		goto m
	}
	if f != 0 {
		g = j
		goto b
	}
	e = 9214544
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if al == 0 {
		goto o
	}
	ar = *(*float32)(unsafe.Add(a, uint32(e+8)))
	if base.F32_eq(S, ar) != 0 {
		goto p
	}
q:
	e = e + 16
	goto n
h:
	u = 1
	m.StepsLeft = b - 1
	Fn671(m, u, 3)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		F = u
		G = 0
		H = s
		I = s
		goto k
	}
a:
	m.StepsLeft = b
	return
d:
	if l == 1 {
		goto c
	}
	o = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 4 {
		goto r
	}
	y = 2
	m.StepsLeft = b - 1
	aa = Fn696(m, o, c+12, y)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		A = o
		B = y
		goto s
	}
t:
	if l != 3 {
		goto c
	}
	p = l0 + 80
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ac == 4 {
		goto u
	}
	z = 3
	m.StepsLeft = b - 1
	ae = Fn696(m, p, c+8, z)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto c
	}
	A = p
	B = z
s:
	C = A
	D = B
	E = 0
	goto j
i:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	x = W
	goto d
r:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	goto t
u:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	goto c
f:
	if r != 0 {
		goto v
	}
	k = 0
w:
	if k != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
g:
	r = d
	goto f
b:
	r = g
	goto f
m:
	m.StepsLeft = b - 1
	ak = Fn986(m, q, N)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto y
	}
	P = f
	Q = j
z:
	f = P
	j = Q
	d = d + 16
	goto l
y:
	if base.B2i32(J == -1)&base.B2i32(f == 0) != 0 {
		goto g
	}
	aq = *(*float32)(unsafe.Add(a, uint32(d+8)))
	if base.F32_eq(aq, S) != 0 {
		goto g
	}
	if f != 0 {
		goto A
	}
	O = d
B:
	P = 1
	Q = O
	goto z
A:
	O = j
	goto B
o:
	g = 0
	goto b
p:
	am = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if am == ah {
		g = e
		goto b
	}
	goto q
v:
	an = *(*int32)(unsafe.Add(a, uint32(r)+12))
	k = an
	goto w
x:
	m.StepsLeft = b - 1
	h = Fn10596(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i = Fn4978(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	R = i + 16
	if h != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(h+R))) = uint8(ap)
	goto e
C:
	base.MemoryCopy(m, R, k, h)
	goto D
}
func Fn1282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, v, R, d, B, S, i, T, U, C, D, V, W, X, w, x int32
	var Y, Z, aa, ab, E, l, ac, o, ad, F, ae, af, p, G, q, H int32
	var ag, ah, I, j, ai, n, y, b, r, k, J, K, s, t, L, g int32
	var h, aj, e, ak, al, N, O, am, an, ao, z, A, ap, aq, ar, as int32
	var P, u, at, Q, au, av int32
	f = l1
	v = 0
	R = m.G0
	d = R - 80
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	B = d + 16
	base.MemoryFill(m, B, v, int32(33))
	S = 38
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(S)
	i = d - -64
	switch l2 {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto g
	default:
		E = v
	}
k:
	l = E
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ac == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if G != 0 {
		goto m
	}
n:
	I = 1
	j = d - -64 | l
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n = p + 20
	y = I
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ai) < uint32(y) {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(n-4)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if uint32(l2) < 2 {
		goto p
	}
	k = -1
	switch l2 - 1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		s = 127
		t = 9313872
		goto c
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8, 9, 10:
		goto x
	case 11, 12:
		goto y
	default:
		h = k
	}
b:
	if h == -1 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = aj
A:
	switch l2 {
	case 0:
		goto B
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto i
	default:
		P = 0
	}
C:
	u = P
e:
	if r != 0 {
		goto D
	}
E:
	Q = d + 16
	au = 59
	*(*uint8)(unsafe.Add(a, uint32(Q+r)+1)) = uint8(au)
	m.StepsLeft = c - 1
	Fn727(m, l3, d - -64, l+u, Q, r+2)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto f
	}
z:
	n = n + 12
	y = y + 1
	goto o
g:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(f)
	E = 1
	goto k
j:
	if uint32(f) <= 127 {
		goto g
	}
	if uint32(f) <= 2047 {
		goto F
	}
	if uint32(f) <= 65535 {
		goto G
	}
	w = 63
	x = 128
	Y = f&w | x
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(Y)
	Z = int32(uint32(f)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(Z)
	aa = int32(uint32(f)>>6)&w | x
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(aa)
	ab = int32(uint32(f)>>12)&w | x
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(ab)
	l = 4
	goto d
F:
	T = f&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(T)
	U = int32(uint32(f)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(U)
	l = 2
	goto d
G:
	C = 63
	D = 128
	V = f&C | D
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(V)
	W = int32(uint32(f)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(W)
	X = int32(uint32(f)>>6)&C | D
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(X)
	l = 3
	goto d
h:
	m.G0 = d + 80
	m.StepsLeft = c
	return
l:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if o != 0 {
		goto H
	}
I:
	F = d + 16
	ae = 59
	*(*uint8)(unsafe.Add(a, uint32(F+o)+1)) = uint8(ae)
	m.StepsLeft = c - 1
	Fn727(m, l3, d - -64, l, F, o+2)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	goto h
H:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, B|1, ad, o)
	goto I
f:
	m.StepsLeft = c
	return
m:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p)+8)))
	if q != 0 {
		goto J
	}
K:
	H = d + 16
	ag = 59
	*(*uint8)(unsafe.Add(a, uint32(H+q)+1)) = uint8(ag)
	m.StepsLeft = c - 1
	Fn727(m, l3, d - -64, l, H, q+2)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
	goto n
J:
	base.MemoryCopy(m, d+16|1, G, q)
	goto K
p:
	e = b
	goto A
a:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = g
	h = 0
	goto b
x:
	if 93 < uint32(b-32) {
		h = k
		goto b
	}
	g = b
	goto a
y:
	if b == 92 {
		h = k
		goto b
	}
	if 4294967202 <= uint32(b-126) {
		g = b
		goto a
	}
	h = k
	goto b
c:
	if uint32(b) < 128 {
		g = b
		goto a
	}
	m.StepsLeft = c - 1
	L = Fn1283(m, t, b, s)
	a = m.M
	c = m.StepsLeft
	if L != 0 {
		g = L
		goto a
	}
	h = k
	goto b
u:
	s = 128
	t = 9314896
	goto c
w:
	s = 128
	t = 9314384
	goto c
v:
	if b == 127 {
		h = k
		goto b
	}
	s = 128
	t = 9313360
	goto c
r:
	if base.B2i32(uint32(b) < 128)|base.B2i32(uint32(b-160) < 96) != 0 {
		g = b
		goto a
	}
	m.StepsLeft = c - 1
	K = Fn1283(m, 9313248, b, 27)
	a = m.M
	c = m.StepsLeft
	if K != 0 {
		g = K
		goto a
	}
	h = k
	goto b
s:
	if base.B2i32(uint32(b) < 164)|base.B2i32(uint32(b-191) < 65) != 0 {
		g = b
		goto a
	}
	m.StepsLeft = c - 1
	J = Fn1283(m, 9313136, b, 27)
	a = m.M
	c = m.StepsLeft
	if J != 0 {
		g = J
		goto a
	}
	h = k
	goto b
t:
	if base.B2i32(b == 173)|base.B2i32(uint32(b) < 161) != 0 {
		g = b
		goto a
	}
	if b == 8470 {
		goto L
	}
	if b == 167 {
		goto M
	}
	if base.B2i32(b == 1037)|base.B2i32(94 < uint32(b-1025))|(base.B2i32(b == 1104)|base.B2i32(b == 1117)) != 0 {
		h = k
		goto b
	}
	g = b - 864
	goto a
q:
	if uint32(b) <= 255 {
		g = b
		goto a
	}
	h = k
	goto b
L:
	g = 240
	goto a
M:
	g = 253
	goto a
i:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(e)
	P = 1
	goto C
B:
	if uint32(e) <= 127 {
		goto i
	}
	if uint32(e) <= 2047 {
		goto N
	}
	if uint32(e) <= 65535 {
		goto O
	}
	z = 63
	A = 128
	ap = e&z | A
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(ap)
	aq = int32(uint32(e)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aq)
	ar = int32(uint32(e)>>6)&z | A
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(ar)
	as = int32(uint32(e)>>12)&z | A
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(as)
	u = 4
	goto e
N:
	ak = e&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(ak)
	al = int32(uint32(e)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(al)
	u = 2
	goto e
O:
	N = 63
	O = 128
	am = e&N | O
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(am)
	an = int32(uint32(e)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(an)
	ao = int32(uint32(e)>>6)&N | O
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(ao)
	u = 3
	goto e
D:
	at = *(*int32)(unsafe.Add(a, uint32(n-8)))
	base.MemoryCopy(m, d+16|I, at, r)
	goto E
}
func Fn1306(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, r, b, s, t, g, u, h, v, w, i, x, y, e, j, z int32
	var A, B, k, l, C, D, E, F, G, H, I, J, K, L, n, N int32
	var O, o, P, Q, R, S, p int32
	var d, q int64
	_, _, _, _ = w, A, J, L
	f = *(*int32)(unsafe.Add(a, _consts[49]))
	if f&1048576 != 0 {
		goto f
	}
	if f&2 != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[51]))
	m.StepsLeft = c - 1
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = R
h:
	m.StepsLeft = c
	return p
f:
	r = m.G0
	b = r - 48
	m.G0 = b
	m.StepsLeft = c - 1
	s = Fn1307(m, 0)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
j:
	m.G0 = b + 48
	m.StepsLeft = c
	return l1
a:
	m.StepsLeft = c
	return 0
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	u = *(*int32)(unsafe.Add(a, _consts[50]))
	if u == g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[52]))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if 2 <= h {
		goto k
	}
	w = 12623520
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	if i <= 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, _consts[53]))
	y = *(*int32)(unsafe.Add(a, _consts[54]))
	e = x + y*(i-1)
m:
	if e == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if z&32 != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	A = Fn1309(m, j, b+12)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if D == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1303(m)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if F&2 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = c - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, G, H)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 12623552
	n = *(*int32)(unsafe.Add(a, _consts[49]))
	if n&1 != 0 {
		goto n
	}
	o = n
o:
	*(*int32)(unsafe.Add(a, _consts[49])) = o | 8
c:
	m.StepsLeft = c - 1
	Fn1310(m, b+12)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	goto b
k:
	m.StepsLeft = c - 1
	Fn421(m, 0, 502, b+12)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	k = b + 16
	q = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = q
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	goto b
l:
	e = 0
	goto m
n:
	m.StepsLeft = c - 1
	Fn1368(m)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[49]))
	o = O
	goto o
g:
	p = 0
	goto h
}
func Fn1398(m *base.Module, l0 int32) {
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
	e = Fn1306(m, 8753866, 94)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn1306(m, 8664208, 43)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn1306(m, 8747396, 7)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1392(m, 8753813, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn1306(m, 8724629, 69)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn1306(m, 8724810, 41)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn1306(m, 8724447, 20)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn1306(m, 8724699, 33)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn1306(m, 8725106, 104)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn1306(m, 8724598, 30)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn1306(m, 8724545, 52)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn1306(m, 8724402, 44)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn1306(m, 8724240, 93)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn1306(m, 8724468, 52)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn1306(m, 8725234, 22)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn1306(m, 8725211, 22)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn1306(m, 8724733, 32)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn1306(m, 8724766, 43)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn1306(m, 8724521, 23)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn1306(m, 8724941, 62)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn1306(m, 8725004, 48)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn1306(m, 8724852, 88)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn1306(m, 8725053, 20)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn1306(m, 8725074, 31)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn1306(m, 8724334, 67)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ad = Fn1306(m, 8388726, 140)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn1306(m, 8725271, 341)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1392(m, 8747327, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c))) = 8677773
	m.StepsLeft = a - 1
	Fn1392(m, 8649376, c)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aj = Fn1306(m, 8664018, 59)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	al = Fn1306(m, 8747404, 8)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	an = Fn1306(m, 8753838, 27)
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
func Fn1522(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, B, c, C, d, i, D, j, q, E, F, r, s, t, G, H int32
	var f, k, I, u, v, J, K, l, n, o, p, L, N, w, O, P int32
	var x, y, Q, R, S, T, U, V, g, h, z, A int32
	_ = T
	e = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(C-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(i) {
		goto h
	}
	if i == 0 {
		goto i
	}
	j = l0 + 48
	q = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch E - q {
	case 0:
		r = q
		s = e
		goto e
	default:
	case 3:
		goto j
	}
	t = 1
	m.StepsLeft = b - 1
	G = Fn696(m, j, c+12, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto k
	}
	f = 0
l:
	if i != 2 {
		goto m
	}
	k = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 4 {
		goto n
	}
	v = 2
	m.StepsLeft = b - 1
	J = Fn696(m, k, c+8, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto o
	}
	l = 0
	n = k
	o = v
	p = 9
f:
	m.StepsLeft = b - 1
	Fn672(m, p, o, 0, l, n)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	g = 1
	h = d + 12
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 624 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 624
	m.StepsLeft = b - 1
	Fn1516(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
c:
	m.StepsLeft = b - 1
	Q = Fn1513(m, c+12, 4, 1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != -1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[56]))
	m.StepsLeft = b - 1
	T = Fn506(m, S, 8595663, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
m:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	if f == y {
		goto b
	}
	goto c
g:
	switch w {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8632005, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
o:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = N
	goto g
h:
	m.StepsLeft = b - 1
	Fn671(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		l = 0
		n = e
		o = e
		p = 1
		goto f
	}
a:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	f = r
	goto l
j:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	r = 0
	s = F
	goto e
k:
	l = 1
	n = j
	o = t
	p = 9
	goto f
n:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	w = u
	goto g
r:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	if f == x {
		goto b
	}
	goto c
s:
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8586610, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	if f != 0 {
		goto c
	}
	goto b
q:
	z = 4
	A = *(*int32)(unsafe.Add(a, uint32(h-z)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g + (int32(uint32(A)>>30)^A)*1812433253
	g = g + 1
	h = h + z
	goto p
}
func Fn1592(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, ac, f, z, A, ad, q, ae, af, B, C, ag, k, D, r, ah int32
	var E, F, ai, aj, G, H, I, J, K, L, N, ak, al, h, g, d int32
	var am, c, an, s, O, t, u, P, Q, ao, l, R, ap, n, S, aq int32
	var ar, as, T, U, at, au, i, j, v, V, w, x, W, X, av, o int32
	var Y, aw, p, Z, ax, ay, az, aa, ab, aA, aB, e, aC, aD int32
	y = 0
	ac = m.G0
	f = ac - 16
	m.G0 = f
	z = 1
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = z
	A = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(A-3) <= 4294967293 {
		goto h
	}
	q = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ae == 6 {
		goto i
	}
	B = 1
	m.StepsLeft = a - 1
	C = Fn689(m, q, B)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if C != 0 {
		k = C
		goto e
	}
	G = q
	H = B
	I = 4
j:
	J = I
	K = G
	L = 9
	N = H
k:
	m.StepsLeft = a - 1
	Fn672(m, L, N, 0, J, K)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
f:
	m.G0 = f + 16
	m.StepsLeft = a
	return
d:
	g = *(*int32)(unsafe.Add(b, uint32(k)+12))
	m.StepsLeft = a - 1
	d = Fn4978(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	c = d + 16
	if g != 0 {
		goto l
	}
m:
	an = 0
	*(*uint8)(unsafe.Add(b, uint32(g+c))) = uint8(an)
	if h == 1 {
		goto n
	}
	if h <= 0 {
		goto o
	}
	j = g
	v = h - 1
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = 0
	if j == V {
		goto q
	}
	w = c + j
	x = V
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = x + (w - 1)
	if uint32(W) < uint32(c) {
		goto s
	}
	X = x - 1
	av = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if av == 47 {
		x = X
		goto r
	}
	o = X
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = o + w
	if uint32(c) <= uint32(Y) {
		goto u
	}
	ay = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(ay)
	e = 1
b:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = e
	if uint32(j) <= uint32(e) {
		goto g
	}
	if v != 0 {
		j = e
		v = v - 1
		goto p
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	goto f
v:
	al = *(*int32)(unsafe.Add(b, uint32(f)+12))
	h = al
	goto d
h:
	m.StepsLeft = a - 1
	Fn671(m, 1, 2)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		J = 0
		K = y
		L = z
		N = y
		goto k
	}
a:
	m.StepsLeft = a
	return
e:
	D = 1
	if A == D {
		h = D
		goto d
	}
	r = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if ah == 4 {
		goto w
	}
	F = 2
	m.StepsLeft = a - 1
	ai = Fn696(m, r, f+12, F)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto v
	}
	G = r
	H = F
	I = 0
	goto j
i:
	af = *(*int32)(unsafe.Add(b, uint32(q)))
	k = af
	goto e
w:
	E = *(*int32)(unsafe.Add(b, uint32(r)))
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = E
	h = E
	goto d
l:
	base.MemoryCopy(m, c, k+16, g)
	goto m
o:
	m.StepsLeft = a - 1
	Fn679(m, 2, 8677976, 0)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto f
n:
	s = *(*int32)(unsafe.Add(b, uint32(k)+12))
	O = 0
	if s == O {
		goto x
	}
	t = c + s
	u = O
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = u + (t - 1)
	if uint32(P) < uint32(c) {
		goto z
	}
	Q = u - 1
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if ao == 47 {
		u = Q
		goto y
	}
	l = Q
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = l + t
	if uint32(c) <= uint32(R) {
		goto B
	}
	ar = 46
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(ar)
	i = 1
c:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = i
	goto g
x:
	i = 0
	goto c
z:
	au = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(au)
	i = 1
	goto c
C:
	T = s + n
	U = 1
	at = 0
	*(*uint8)(unsafe.Add(b, uint32(c+T+U))) = uint8(at)
	i = T + U
	goto c
D:
	as = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(as)
	i = 1
	goto c
B:
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if ap != 47 {
		l = l - 1
		goto A
	}
	n = l
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	S = n + t
	if uint32(S) < uint32(c) {
		goto D
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if aq != 47 {
		goto C
	}
	n = n - 1
	goto E
q:
	e = 0
	goto b
s:
	aB = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(aB)
	e = 1
	goto b
F:
	aa = j + p
	ab = 1
	aA = 0
	*(*uint8)(unsafe.Add(b, uint32(c+aa+ab))) = uint8(aA)
	e = aa + ab
	goto b
G:
	az = 47
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(az)
	e = 1
	goto b
u:
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	if aw != 47 {
		o = o - 1
		goto t
	}
	p = o
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = p + w
	if uint32(Z) < uint32(c) {
		goto G
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if ax != 47 {
		goto F
	}
	p = p - 1
	goto H
}
func Fn1636(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, v, ad, w, ae, af, H, I, ag, o, x, ah, ai, J, K, aj int32
	var p, y, z, j, ak, al, am, L, d, q, e, r, A, N, O, s int32
	var c, k, f, g, B, t, l, C, D, u, h, P, Q, an, ao, R int32
	var S, T, U, ap, i, V, W, E, F, n, aq, ar, as, at, au, X int32
	var Y, Z, aa, ab, ac, av int32
	G = 0
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v&-2 != 2 {
		goto i
	}
	w = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if ae == 6 {
		goto j
	}
	H = 1
	m.StepsLeft = a - 1
	I = Fn689(m, w, H)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if I == 0 {
		X = w
		Y = H
		goto f
	}
	o = I
k:
	x = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if ah == 6 {
		goto l
	}
	J = 2
	m.StepsLeft = a - 1
	K = Fn689(m, x, J)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if K == 0 {
		X = x
		Y = J
		goto f
	}
	p = K
m:
	y = *(*int32)(unsafe.Add(b, uint32(o)+12))
	z = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if y == 0-z {
		goto n
	}
	L = 16
	d = o + L
	q = y
	e = p + L
	r = z
	A = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = e + r
	O = d + q
	s = 0
	c = s
	k = d
	f = s
	g = s
	B = s
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(k) < uint32(O) {
		goto q
	}
	if c == 0 {
		goto r
	}
	if f == 0 {
		i = c
		goto b
	}
	if g == 0 {
		i = c
		goto b
	}
	if uint32(B) < 2 {
		i = c
		goto b
	}
	m.StepsLeft = a - 1
	ap = Fn1637(m, d, f, e, g)
	b = m.M
	a = m.StepsLeft
	i = ap + c
b:
	V = c + f
	if uint32(q) <= uint32(V) {
		E = i
		goto c
	}
	W = c + g
	if uint32(r) <= uint32(W) {
		E = i
		goto c
	}
	d = d + f + c
	q = q - V
	e = e + g + c
	r = r - W
	A = i + A
	goto o
g:
	m.StepsLeft = a - 1
	Fn672(m, Z, ab, 0, ac, aa)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	Fn671(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		Z = 1
		aa = G
		ab = G
		ac = 0
		goto g
	}
a:
	m.StepsLeft = a
	return
f:
	Z = 9
	aa = X
	ab = Y
	ac = 4
	goto g
j:
	af = *(*int32)(unsafe.Add(b, uint32(w)))
	o = af
	goto k
l:
	ai = *(*int32)(unsafe.Add(b, uint32(x)))
	p = ai
	goto m
n:
	if uint32(v) < 3 {
		goto h
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	ak = *(*int32)(unsafe.Add(b, uint32(j)+24))
	if ak != 0 {
		goto s
	}
	m.StepsLeft = a - 1
	Fn4648(m, j+8)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+16)) = 5
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = 0
h:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	m.StepsLeft = a
	return
s:
	m.StepsLeft = a - 1
	Fn775(m, j, float64(0))
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto h
t:
	if uint32(v) < 3 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+80))
	aq = *(*int32)(unsafe.Add(b, uint32(n)+24))
	if aq != 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Fn4648(m, n+8)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(b, uint32(p)+12))
	au = *(*int32)(unsafe.Add(b, uint32(o)+12))
	*(*int32)(unsafe.Add(b, uint32(n)+16)) = 5
	*(*float64)(unsafe.Add(b, uint32(n)+8)) = base.F64_div(base.F64_mul(base.F64_convert_i32_u(F), float64(200)), base.F64_convert_i32_u(au+at))
d:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	m.StepsLeft = a
	return
v:
	F = E + A
	goto t
q:
	t = c
	l = e
	C = f
	D = g
	u = B
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(l) < uint32(N)) {
		c = t
		k = k + 1
		f = C
		g = D
		B = u
		goto p
	}
	h = 0
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = h + k
	if uint32(O) <= uint32(P) {
		goto e
	}
	Q = h + l
	if uint32(N) <= uint32(Q) {
		goto e
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if an != ao {
		goto e
	}
	h = h + 1
	goto x
y:
	if uint32(t) < uint32(h) {
		goto z
	}
	R = t
	S = C
	T = D
	U = u
A:
	t = R
	l = l + 1
	C = S
	D = T
	u = U
	goto w
e:
	goto y
z:
	R = h
	S = k - d
	T = l - e
	U = u + 1
	goto A
c:
	goto v
r:
	E = 0
	goto c
u:
	m.StepsLeft = a - 1
	Fn775(m, n, base.F64_div(base.F64_mul(base.F64_convert_i32_u(F), float64(200)), base.F64_convert_i32_u(y+z)))
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1679(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, L, c, v, w, x, N, O, g, y, k, d, h, P, z, A int32
	var l, n, B, C, Q, R, D, i, E, j, F, S, e, G, T, U int32
	var V, H, o, I, J, W, p, q, r, s, t, X, Y, Z, aa, ab int32
	var ac, ad, f, ae, K, af, ag, ah, ai, aj, ak int32
	_ = Z
	u = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(v) {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto e
	}
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto j
	}
	H = y
k:
	o = 1
	if H&255 == o {
		goto e
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[57]))
	if J == I {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p = W + 16
	q = 4
	r = g
	s = o
	t = 0
f:
	m.StepsLeft = b - 1
	Fn672(m, q, s, p, t, r)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	ab = *(*int32)(unsafe.Add(a, _consts[58]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn785(m, ab, ac, 8550581, 6, c)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	K = ae - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ag&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if ai != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1680(m, O-16, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto g
e:
	Y = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	Z = Fn718(m, c, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
i:
	w = 1
	x = 0
	m.StepsLeft = b - 1
	Fn671(m, x, w)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		p = x
		q = w
		r = u
		s = u
		t = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
j:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	d = *(*int32)(unsafe.Add(a, _consts[57]))
	if d == 0 {
		e = k
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if h == d {
		e = k
		goto h
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if P&1 != 0 {
		goto n
	}
	D = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(i == d)
	if i == d {
		j = E
		goto d
	}
	if i != 0 {
		D = i
		goto o
	}
	j = E
d:
	F = j
p:
	if F == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	e = S
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	if G&65280 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	goto b
q:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	H = V
	goto k
n:
	z = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if z == 0 {
		goto r
	}
	A = z + 1
	l = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = A - 1
	B = 0
	C = base.B2i32(n != B)
	if n == B {
		j = C
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+288))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	if R != d {
		A = n
		l = l + 4
		goto s
	}
	j = C
	goto d
r:
	F = 0
	goto p
l:
	p = I
	q = 9
	r = g
	s = o
	t = 19
	goto f
m:
	m.StepsLeft = b - 1
	Fn4369(m, f)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1756(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var Y, c, k, Z, D, l, E, f, n, F, G, aa, o, ab, ac, g int32
	var H, p, I, J, ad, q, r, d, s, ae, K, t, L, u, h, N int32
	var O, af, v, ag, ah, P, i, w, Q, R, ai, x, y, e, aj, S int32
	var z, A, B, C, ak, al, T, U, j, V, W, X int32
	Y = m.G0
	c = Y - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k != 0 {
		goto b
	}
	D = c + 31
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l < 0 {
		goto c
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(ac)
	g = l
	H = D
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = H - 1
	I = 10
	J = base.I32_div_u_s(g, I)
	ad = g - J*I | 48
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ad)
	if 9 < uint32(g) {
		g = J
		H = p
		goto d
	}
	q = p
e:
	r = q
	d = D - q
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if s != 0 {
		goto g
	}
	K = c + 19
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t < 0 {
		goto h
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ah)
	P = K
	i = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = P - 1
	Q = 10
	R = base.I32_div_u_s(i, Q)
	ai = i - R*Q | 48
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ai)
	if 9 < uint32(i) {
		P = w
		i = R
		goto i
	}
	x = w
j:
	y = x
	e = K - x
k:
	if r == y {
		goto l
	}
	aj = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto m
	}
	S = e
n:
	z = r
	A = y
	B = S
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto p
	}
	C = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[60]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[60]))))
	if T == U {
		z = z + C
		A = A + C
		B = B - C
		goto o
	}
	j = T - U
a:
	if j == 0 {
		goto q
	}
	X = j
r:
	m.G0 = c + 32
	m.StepsLeft = b
	return X
b:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r = k + 16
	d = Z
	goto f
c:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(E)
	f = E - l
	n = c + 30
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = 10
	G = base.I32_div_u_s(f, F)
	aa = f - G*F | 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aa)
	o = n - 1
	if 9 < uint32(f) {
		f = G
		n = o
		goto s
	}
	ab = 45
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ab)
	q = o
	goto e
g:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	y = s + 16
	e = ae
	goto k
h:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(L)
	u = c + 18
	h = L - t
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 10
	O = base.I32_div_u_s(h, N)
	af = h - O*N | 48
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(af)
	v = u - 1
	if 9 < uint32(h) {
		u = v
		h = O
		goto t
	}
	ag = 45
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ag)
	x = v
	goto j
l:
	j = 0
	goto a
m:
	S = d
	goto n
p:
	j = base.B2i32(uint32(e) < uint32(d)) - aj
	goto a
q:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = base.B2i32(uint32(W) < uint32(V)) - base.B2i32(uint32(V) < uint32(W))
	goto r
}
func Fn1757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var U, c, j, V, z, k, A, f, l, B, C, W, n, X, Y, g int32
	var D, o, E, F, Z, p, q, d, r, aa, G, s, H, t, h, I int32
	var J, ab, u, ac, ad, K, i, v, L, N, ae, w, x, e, af, O int32
	var P, Q, y, R, S, T int32
	U = m.G0
	c = U - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j != 0 {
		V = *(*int32)(unsafe.Add(b, uint32(j)+12))
		q = j + 16
		d = V
	} else {
		z = c + 31
		k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if k < 0 {
			A = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(A)
			f = A - k
			l = c + 30
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				B = 10
				C = base.I32_div_u_s(f, B)
				W = f - C*B | 48
				*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(W)
				n = l - 1
				if 9 < uint32(f) {
					f = C
					l = n
					continue
				}
				break
				break
			}
			X = 45
			*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(X)
			p = n
		} else {
			Y = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(Y)
			g = k
			D = z
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				o = D - 1
				E = 10
				F = base.I32_div_u_s(g, E)
				Z = g - F*E | 48
				*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(Z)
				if 9 < uint32(g) {
					g = F
					D = o
					continue
				}
				break
				break
			}
			p = o
		}
		q = p
		d = z - p
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if r != 0 {
		aa = *(*int32)(unsafe.Add(b, uint32(r)+12))
		x = r + 16
		e = aa
	} else {
		G = c + 19
		s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if s < 0 {
			H = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(H)
			t = c + 18
			h = H - s
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				I = 10
				J = base.I32_div_u_s(h, I)
				ab = h - J*I | 48
				*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(ab)
				u = t - 1
				if 9 < uint32(h) {
					t = u
					h = J
					continue
				}
				break
				break
			}
			ac = 45
			*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(ac)
			w = u
		} else {
			ad = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(ad)
			K = G
			i = s
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				v = K - 1
				L = 10
				N = base.I32_div_u_s(i, L)
				ae = i - N*L | 48
				*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(ae)
				if 9 < uint32(i) {
					K = v
					i = N
					continue
				}
				break
				break
			}
			w = v
		}
		x = w
		e = G - w
	}
	if q == x {
		y = 0
	} else {
		af = base.B2i32(uint32(d) < uint32(e))
		if uint32(d) < uint32(e) {
			O = d
		} else {
			O = e
		}
		m.StepsLeft = a - 1
		P = Fn10583(m, q, x, O)
		b = m.M
		a = m.StepsLeft
		if P != 0 {
			Q = P
		} else {
			Q = base.B2i32(uint32(e) < uint32(d)) - af
		}
		y = Q
	}
	if y == 0 {
		R = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		S = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		T = base.B2i32(uint32(S) < uint32(R)) - base.B2i32(uint32(R) < uint32(S))
	} else {
		T = y
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return T
}
func Fn1850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var R, c, j, S, y, k, z, l, f, A, B, T, n, U, V, C int32
	var g, o, D, E, W, p, q, d, r, X, F, s, G, h, t, H int32
	var I, Y, u, Z, aa, i, J, v, K, L, ab, w, x, e, ac, N int32
	var O, P, Q int32
	R = m.G0
	c = R - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if j != 0 {
		S = *(*int32)(unsafe.Add(b, uint32(j)+12))
		q = j + 16
		d = S
	} else {
		y = c + 31
		k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if k < 0 {
			z = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(z)
			l = c + 30
			f = z - k
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				A = 10
				B = base.I32_div_u_s(f, A)
				T = f - B*A | 48
				*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(T)
				n = l - 1
				if 9 < uint32(f) {
					l = n
					f = B
					continue
				}
				break
				break
			}
			U = 45
			*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(U)
			p = n
		} else {
			V = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(V)
			C = y
			g = k
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				o = C - 1
				D = 10
				E = base.I32_div_u_s(g, D)
				W = g - E*D | 48
				*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(W)
				if 9 < uint32(g) {
					C = o
					g = E
					continue
				}
				break
				break
			}
			p = o
		}
		q = p
		d = y - p
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if r != 0 {
		X = *(*int32)(unsafe.Add(b, uint32(r)+12))
		x = r + 16
		e = X
	} else {
		F = c + 19
		s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if s < 0 {
			G = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(G)
			h = G - s
			t = c + 18
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				H = 10
				I = base.I32_div_u_s(h, H)
				Y = h - I*H | 48
				*(*uint8)(unsafe.Add(b, uint32(t))) = uint8(Y)
				u = t - 1
				if 9 < uint32(h) {
					h = I
					t = u
					continue
				}
				break
				break
			}
			Z = 45
			*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(Z)
			w = u
		} else {
			aa = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(aa)
			i = s
			J = F
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				v = J - 1
				K = 10
				L = base.I32_div_u_s(i, K)
				ab = i - L*K | 48
				*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(ab)
				if 9 < uint32(i) {
					i = L
					J = v
					continue
				}
				break
				break
			}
			w = v
		}
		x = w
		e = F - w
	}
	if q == x {
		Q = 0
	} else {
		ac = base.B2i32(uint32(d) < uint32(e))
		if uint32(d) < uint32(e) {
			N = d
		} else {
			N = e
		}
		m.StepsLeft = a - 1
		O = Fn10583(m, q, x, N)
		b = m.M
		a = m.StepsLeft
		if O != 0 {
			P = O
		} else {
			P = base.B2i32(uint32(e) < uint32(d)) - ac
		}
		Q = P
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return Q
}
func Fn1886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var N, c, h, O, u, i, v, j, d, w, x, P, k, Q, R, y int32
	var e, l, z, A, S, n, B, C, o, T, D, p, E, f, q, F int32
	var G, U, r, V, W, g, H, s, I, J, X, t, K, L, Y int32
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if h != 0 {
		O = *(*int32)(unsafe.Add(b, uint32(h)+12))
		B = h + 16
		C = O
	} else {
		u = c + 31
		i = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if i < 0 {
			v = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(v)
			j = c + 30
			d = v - i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				w = 10
				x = base.I32_div_u_s(d, w)
				P = d - x*w | 48
				*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(P)
				k = j - 1
				if 9 < uint32(d) {
					j = k
					d = x
					continue
				}
				break
				break
			}
			Q = 45
			*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(Q)
			n = k
		} else {
			R = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(R)
			y = u
			e = i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				l = y - 1
				z = 10
				A = base.I32_div_u_s(e, z)
				S = e - A*z | 48
				*(*uint8)(unsafe.Add(b, uint32(l))) = uint8(S)
				if 9 < uint32(e) {
					y = l
					e = A
					continue
				}
				break
				break
			}
			n = l
		}
		B = n
		C = u - n
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if o != 0 {
		T = *(*int32)(unsafe.Add(b, uint32(o)+12))
		K = o + 16
		L = T
	} else {
		D = c + 19
		p = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if p < 0 {
			E = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(E)
			f = E - p
			q = c + 18
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				F = 10
				G = base.I32_div_u_s(f, F)
				U = f - G*F | 48
				*(*uint8)(unsafe.Add(b, uint32(q))) = uint8(U)
				r = q - 1
				if 9 < uint32(f) {
					f = G
					q = r
					continue
				}
				break
				break
			}
			V = 45
			*(*uint8)(unsafe.Add(b, uint32(r))) = uint8(V)
			t = r
		} else {
			W = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(W)
			g = p
			H = D
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				s = H - 1
				I = 10
				J = base.I32_div_u_s(g, I)
				X = g - J*I | 48
				*(*uint8)(unsafe.Add(b, uint32(s))) = uint8(X)
				if 9 < uint32(g) {
					g = J
					H = s
					continue
				}
				break
				break
			}
			t = s
		}
		K = t
		L = D - t
	}
	m.StepsLeft = a - 1
	Y = Fn1555(m, B, C, K, L, l2)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = a
	return Y
}
func Fn1978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, d, q, f, r, s, c, t, g, u, v, h, w, x, y, z int32
	var e, A, B, C, i, D, E, F, j, G, k, H, I, l, J, n int32
	var K, o int32
	_ = q
	p = m.G0
	d = p - 16
	m.G0 = d
	q = 12716212
	f = *(*int32)(unsafe.Add(a, _consts[61]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, _consts[61])) = s
	m.StepsLeft = b - 1
	c = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(g)
	u = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	v = int32(*(*uint16)(unsafe.Add(a, _consts[63])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(v)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(h)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+40))
	m.StepsLeft = b - 1
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, c, 2, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l&64 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	n = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto b
	}
	if l&128 != 0 {
		goto f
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
	*(*int32)(unsafe.Add(a, _consts[61])) = f
	o = 0
g:
	m.G0 = d + 16
	m.StepsLeft = b
	return o
a:
	m.StepsLeft = b
	return 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A < 0 {
		goto d
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	C = B | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(d))) = e
h:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn784(m, D, i, c, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if F != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto h
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I&-129 | l3
	o = -1
	goto g
j:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, _consts[61])) = f
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	k = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	if j&128 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
f:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn2053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var aN, aO, bQ, bR, cQ, cR, cS, cT, cU, cV, cW, cX, cY, V, W, X int64
	var Y, Z, aa, ab, ac, s, aP, t, aQ, u, aR, ad, aS, h, aT, aU int64
	var aV, aW, aX, i, aY, cZ, c0, bS, c1, c2, aZ, a0, c, bT, bU, bV int64
	var bW, bX, bY, bZ, c3, b0, b1, b2, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, ae, af, ag, ah, ai, aj, ak, al, v, a1, w, a2, x, a3, am int64
	var a4, j, a5, a6, a7, a8, a9, k, ba, dd, de, b3, df, dg, bb, bc int64
	var d, b4, b5, b6, b7, b8, b9, ca, cb, cc, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, an, ao, ap, aq, ar, as, at, au, y, bd, z, be, A int64
	var bf, av, bg, l, bh, bi, bj, bk, bl, n, bm, dq, dr, cd, ds, dt int64
	var bn, bo, e, ce, cf, cg, ch, ci, cj, ck, cl, cm, du, dv, dw, dx int64
	var dy, dz, dA, dB, dC, aw, ax, ay, az, aA, aB, aC, aD, B, bp, C int64
	var bq, D, br, aE, bs, o, bt, bu, bv, bw, bx, p, by, dD, dE, cn int64
	var dF, dG, bz, bA, f, co, cp, cq, cr, cs, ct, cu int64
	var aF, bB, cv, q, cw, dH, E, cx, bC, F, cy, aG, G, bD, H, cz int32
	var cA, r, g, cB, aH, bE, cC, dI, I, cD, bF, J, cE, aI, K, bG int32
	var L, cF, cG, bH, dJ, N, cH, bI, O, cI, aJ, P, bJ, Q, cJ, cK int32
	var bK, cL, aK, bL, cM, bM, dK, R, cN, bN, S, cO, aL, T, bO, U int32
	var cP, aM, bP int32
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	if base.B2i32(aN == 0) == 0 {
		goto d
	}
	r = l0
	g = l1
e:
	if 128 <= uint32(g) {
		goto f
	}
	cK = r
	bK = g
g:
	if bK != 0 {
		cL = cK
		aK = bK
		goto a
	}
h:
	m.StepsLeft = b
	return
d:
	aF = l2 + 88
	bB = base.I32_wrap_i64(aN)
	cv = 256 - bB
	if uint32(cv) < uint32(l1) {
		goto i
	}
	q = l1
j:
	if q != 0 {
		goto k
	}
l:
	aO = aN + base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = aO
	if uint64(aO) < 129 {
		goto b
	}
	cw = base.I32_wrap_i64(aO) & -128
	dH = m.G0
	E = dH - 640
	m.G0 = E
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	bR = bQ + base.I64_extend_i32_u(cw)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = bR
	if uint64(bR) < uint64(bQ) {
		goto m
	}
n:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	cX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	cx = aF
	V = cR
	W = cS
	X = cT
	Y = cU
	Z = cV
	aa = cW
	ab = cX
	ac = cY
	bC = int32(uint32(cw) >> 3)
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bC != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l2))) = ac
	m.G0 = E + 640
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	b0 = c3 & 127
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = b0
	cA = base.I32_wrap_i64(b0)
	if cA == 0 {
		goto b
	}
	base.MemoryCopy(m, aF, aF+(q+bB)&-128, cA)
b:
	r = l0 + q
	g = l1 - q
	goto e
i:
	q = cv
	goto j
k:
	base.MemoryCopy(m, aF+bB, l0, q)
	goto l
m:
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = cQ + 1
	goto n
p:
	F = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = cx + F
	if F != 128 {
		c = *(*int64)(unsafe.Add(a, uint32(cy)))
		bT = 56
		bU = 65280
		bV = 40
		bW = 16711680
		bX = 24
		bY = 4278190080
		bZ = 8
		*(*int64)(unsafe.Add(a, uint32(F+E))) = c<<(uint(bT)%64) | c&bU<<(uint(bV)%64) | (c&bW<<(uint(bX)%64) | c&bY<<(uint(bZ)%64)) | (int64(uint64(c)>>(uint(bZ)%64))&bY | int64(uint64(c)>>(uint(bX)%64))&bW | (int64(uint64(c)>>(uint(bV)%64))&bU | int64(uint64(c)>>(uint(bT)%64))))
		F = F + 8
		goto q
	}
	aG = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != 512 {
		H = aG + E
		c1 = *(*int64)(unsafe.Add(a, uint32(H)))
		c2 = *(*int64)(unsafe.Add(a, uint32(H+72)))
		aZ = *(*int64)(unsafe.Add(a, uint32(H+112)))
		cz = 8
		a0 = *(*int64)(unsafe.Add(a, uint32(H+cz)))
		*(*int64)(unsafe.Add(a, uint32(H+128))) = c1 + (c2 + (base.I64_rotl(aZ, int64(45)) ^ base.I64_rotl(aZ, int64(3)) ^ int64(uint64(aZ)>>6))) + (base.I64_rotl(a0, int64(63)) ^ base.I64_rotl(a0, int64(56)) ^ int64(uint64(a0)>>7))
		aG = aG + cz
		goto r
	}
	bD = 0
	aP = aa
	aQ = ab
	aR = W
	aS = X
	aT = Y
	aV = V
	aX = Z
	aY = ac
	G = bD
	s = aP
	t = aQ
	u = aR
	ad = aS
	h = aT
	aU = aV
	aW = aX
	i = aY
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 640 {
		cx = cy
		V = V + aU
		W = u + W
		X = ad + X
		Y = Y + h
		Z = Z + aW
		aa = s + aa
		ab = t + ab
		ac = ac + i
		bC = bC - 16
		goto o
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(G+E)))
	c0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[64])))
	bS = cZ + (c0 + ((u^ad)&h ^ u + aU + (base.I64_rotl(h, int64(50)) ^ base.I64_rotl(h, int64(46)) ^ base.I64_rotl(h, int64(23)))))
	bD = G + 8
	aP = t
	aQ = i
	aR = ad
	aS = h
	aT = bS + aW
	aV = u
	aX = s
	aY = base.I64_rotl(i, int64(36)) ^ base.I64_rotl(i, int64(30)) ^ base.I64_rotl(i, int64(25)) + (s&t ^ i&(s^t)) + bS
	G = bD
	s = aP
	t = aQ
	u = aR
	ad = aS
	h = aT
	aU = aV
	aW = aX
	i = aY
	goto s
a:
	bL = l2 + 88
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	if aK != 0 {
		goto t
	}
u:
	bM = aK + cM
	if uint32(bM) < 128 {
		bP = bM
		goto c
	}
	dK = m.G0
	R = dK - 640
	m.G0 = R
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	cm = cl + base.I64_extend_i32_u(int32(128))
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = cm
	if uint64(cm) < uint64(cl) {
		goto v
	}
w:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	cN = bL
	aw = dv
	ax = dw
	ay = dx
	az = dy
	aA = dz
	aB = dA
	aC = dB
	aD = dC
	bN = 16
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bN != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = aw
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = ax
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = aA
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l2))) = aD
	m.G0 = R + 640
	aM = bM - 128
	if aM == 0 {
		bP = aM
		goto c
	}
	base.MemoryCopy(m, bL, l2+216, aM)
	bP = aM
c:
	*(*int64)(unsafe.Add(a, uint32(l2)+80)) = base.I64_extend_i32_u(bP)
	goto h
z:
	cL = aH
	aK = g - (g-1)&-128
	goto a
f:
	if r&7 != 0 {
		goto A
	}
	bH = g & -128
	dJ = m.G0
	N = dJ - 640
	m.G0 = N
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	cc = cb + base.I64_extend_i32_u(bH)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = cc
	if uint64(cc) < uint64(cb) {
		goto B
	}
C:
	di = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	cH = r
	an = di
	ao = dj
	ap = dk
	aq = dl
	ar = dm
	as = dn
	at = do
	au = dp
	bI = int32(uint32(bH) >> 3)
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI != 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = an
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = ap
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(l2))) = au
	m.G0 = N + 640
	cK = r + bH
	bK = g & 127
	goto g
A:
	cB = l2 + 88
	aH = r
	bE = g
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bE) < 129 {
		goto z
	}
	cC = 128
	base.MemoryCopy(m, cB, aH, cC)
	dI = m.G0
	I = dI - 640
	m.G0 = I
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	b2 = b1 + base.I64_extend_i32_u(cC)
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = b2
	if uint64(b2) < uint64(b1) {
		goto G
	}
H:
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	da = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	db = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	cD = cB
	ae = c5
	af = c6
	ag = c7
	ah = c8
	ai = c9
	aj = da
	ak = db
	al = dc
	bF = 16
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF != 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+56)) = ae
	*(*int64)(unsafe.Add(a, uint32(l2)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = ag
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = ai
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(l2))) = al
	m.G0 = I + 640
	cG = 128
	aH = aH + cG
	bE = bE - cG
	goto F
G:
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = c4 + 1
	goto H
J:
	J = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = cD + J
	if J != 128 {
		d = *(*int64)(unsafe.Add(a, uint32(cE)))
		b4 = 56
		b5 = 65280
		b6 = 40
		b7 = 16711680
		b8 = 24
		b9 = 4278190080
		ca = 8
		*(*int64)(unsafe.Add(a, uint32(J+I))) = d<<(uint(b4)%64) | d&b5<<(uint(b6)%64) | (d&b7<<(uint(b8)%64) | d&b9<<(uint(ca)%64)) | (int64(uint64(d)>>(uint(ca)%64))&b9 | int64(uint64(d)>>(uint(b8)%64))&b7 | (int64(uint64(d)>>(uint(b6)%64))&b5 | int64(uint64(d)>>(uint(b4)%64))))
		J = J + 8
		goto K
	}
	aI = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aI != 512 {
		L = aI + I
		df = *(*int64)(unsafe.Add(a, uint32(L)))
		dg = *(*int64)(unsafe.Add(a, uint32(L+72)))
		bb = *(*int64)(unsafe.Add(a, uint32(L+112)))
		cF = 8
		bc = *(*int64)(unsafe.Add(a, uint32(L+cF)))
		*(*int64)(unsafe.Add(a, uint32(L+128))) = df + (dg + (base.I64_rotl(bb, int64(45)) ^ base.I64_rotl(bb, int64(3)) ^ int64(uint64(bb)>>6))) + (base.I64_rotl(bc, int64(63)) ^ base.I64_rotl(bc, int64(56)) ^ int64(uint64(bc)>>7))
		aI = aI + cF
		goto L
	}
	bG = 0
	a1 = aj
	a2 = ak
	a3 = af
	a4 = ag
	a5 = ah
	a7 = ae
	a9 = ai
	ba = al
	K = bG
	v = a1
	w = a2
	x = a3
	am = a4
	j = a5
	a6 = a7
	a8 = a9
	k = ba
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 640 {
		cD = cE
		ae = ae + a6
		af = x + af
		ag = am + ag
		ah = ah + j
		ai = ai + a8
		aj = v + aj
		ak = w + ak
		al = al + k
		bF = bF - 16
		goto I
	}
	dd = *(*int64)(unsafe.Add(a, uint32(K+I)))
	de = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[64])))
	b3 = dd + (de + ((x^am)&j ^ x + a6 + (base.I64_rotl(j, int64(50)) ^ base.I64_rotl(j, int64(46)) ^ base.I64_rotl(j, int64(23)))))
	bG = K + 8
	a1 = w
	a2 = k
	a3 = am
	a4 = j
	a5 = b3 + a8
	a7 = x
	a9 = v
	ba = base.I64_rotl(k, int64(36)) ^ base.I64_rotl(k, int64(30)) ^ base.I64_rotl(k, int64(25)) + (v&w ^ k&(v^w)) + b3
	K = bG
	v = a1
	w = a2
	x = a3
	am = a4
	j = a5
	a6 = a7
	a8 = a9
	k = ba
	goto M
B:
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = dh + 1
	goto C
E:
	O = 0
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = cH + O
	if O != 128 {
		e = *(*int64)(unsafe.Add(a, uint32(cI)))
		ce = 56
		cf = 65280
		cg = 40
		ch = 16711680
		ci = 24
		cj = 4278190080
		ck = 8
		*(*int64)(unsafe.Add(a, uint32(O+N))) = e<<(uint(ce)%64) | e&cf<<(uint(cg)%64) | (e&ch<<(uint(ci)%64) | e&cj<<(uint(ck)%64)) | (int64(uint64(e)>>(uint(ck)%64))&cj | int64(uint64(e)>>(uint(ci)%64))&ch | (int64(uint64(e)>>(uint(cg)%64))&cf | int64(uint64(e)>>(uint(ce)%64))))
		O = O + 8
		goto N
	}
	aJ = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ != 512 {
		Q = aJ + N
		ds = *(*int64)(unsafe.Add(a, uint32(Q)))
		dt = *(*int64)(unsafe.Add(a, uint32(Q+72)))
		bn = *(*int64)(unsafe.Add(a, uint32(Q+112)))
		cJ = 8
		bo = *(*int64)(unsafe.Add(a, uint32(Q+cJ)))
		*(*int64)(unsafe.Add(a, uint32(Q+128))) = ds + (dt + (base.I64_rotl(bn, int64(45)) ^ base.I64_rotl(bn, int64(3)) ^ int64(uint64(bn)>>6))) + (base.I64_rotl(bo, int64(63)) ^ base.I64_rotl(bo, int64(56)) ^ int64(uint64(bo)>>7))
		aJ = aJ + cJ
		goto O
	}
	bJ = 0
	bd = as
	be = at
	bf = ao
	bg = ap
	bh = aq
	bj = an
	bl = ar
	bm = au
	P = bJ
	y = bd
	z = be
	A = bf
	av = bg
	l = bh
	bi = bj
	bk = bl
	n = bm
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 640 {
		cH = cI
		an = an + bi
		ao = A + ao
		ap = av + ap
		aq = aq + l
		ar = ar + bk
		as = y + as
		at = z + at
		au = au + n
		bI = bI - 16
		goto D
	}
	dq = *(*int64)(unsafe.Add(a, uint32(P+N)))
	dr = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[64])))
	cd = dq + (dr + ((A^av)&l ^ A + bi + (base.I64_rotl(l, int64(50)) ^ base.I64_rotl(l, int64(46)) ^ base.I64_rotl(l, int64(23)))))
	bJ = P + 8
	bd = z
	be = n
	bf = av
	bg = l
	bh = cd + bk
	bj = A
	bl = y
	bm = base.I64_rotl(n, int64(36)) ^ base.I64_rotl(n, int64(30)) ^ base.I64_rotl(n, int64(25)) + (y&z ^ n&(y^z)) + cd
	P = bJ
	y = bd
	z = be
	A = bf
	av = bg
	l = bh
	bi = bj
	bk = bl
	n = bm
	goto P
t:
	base.MemoryCopy(m, bL+cM, cL, aK)
	goto u
v:
	du = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = du + 1
	goto w
y:
	S = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = cN + S
	if S != 128 {
		f = *(*int64)(unsafe.Add(a, uint32(cO)))
		co = 56
		cp = 65280
		cq = 40
		cr = 16711680
		cs = 24
		ct = 4278190080
		cu = 8
		*(*int64)(unsafe.Add(a, uint32(S+R))) = f<<(uint(co)%64) | f&cp<<(uint(cq)%64) | (f&cr<<(uint(cs)%64) | f&ct<<(uint(cu)%64)) | (int64(uint64(f)>>(uint(cu)%64))&ct | int64(uint64(f)>>(uint(cs)%64))&cr | (int64(uint64(f)>>(uint(cq)%64))&cp | int64(uint64(f)>>(uint(co)%64))))
		S = S + 8
		goto Q
	}
	aL = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aL != 512 {
		U = aL + R
		dF = *(*int64)(unsafe.Add(a, uint32(U)))
		dG = *(*int64)(unsafe.Add(a, uint32(U+72)))
		bz = *(*int64)(unsafe.Add(a, uint32(U+112)))
		cP = 8
		bA = *(*int64)(unsafe.Add(a, uint32(U+cP)))
		*(*int64)(unsafe.Add(a, uint32(U+128))) = dF + (dG + (base.I64_rotl(bz, int64(45)) ^ base.I64_rotl(bz, int64(3)) ^ int64(uint64(bz)>>6))) + (base.I64_rotl(bA, int64(63)) ^ base.I64_rotl(bA, int64(56)) ^ int64(uint64(bA)>>7))
		aL = aL + cP
		goto R
	}
	bO = 0
	bp = aB
	bq = aC
	br = ax
	bs = ay
	bt = az
	bv = aw
	bx = aA
	by = aD
	T = bO
	B = bp
	C = bq
	D = br
	aE = bs
	o = bt
	bu = bv
	bw = bx
	p = by
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 640 {
		cN = cO
		aw = aw + bu
		ax = D + ax
		ay = aE + ay
		az = az + o
		aA = aA + bw
		aB = B + aB
		aC = C + aC
		aD = aD + p
		bN = bN - 16
		goto x
	}
	dD = *(*int64)(unsafe.Add(a, uint32(T+R)))
	dE = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[64])))
	cn = dD + (dE + ((D^aE)&o ^ D + bu + (base.I64_rotl(o, int64(50)) ^ base.I64_rotl(o, int64(46)) ^ base.I64_rotl(o, int64(23)))))
	bO = T + 8
	bp = C
	bq = p
	br = aE
	bs = o
	bt = cn + bw
	bv = D
	bx = B
	by = base.I64_rotl(p, int64(36)) ^ base.I64_rotl(p, int64(30)) ^ base.I64_rotl(p, int64(25)) + (B&C ^ p&(B^C)) + cn
	T = bO
	B = bp
	C = bq
	D = br
	aE = bs
	o = bt
	bu = bv
	bw = bx
	p = by
	goto S
}
func Fn2061(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, B, c, C, k, D, f, E, F, l, n, G, o, g, H, I int32
	var p, q, J, r, s, t, u, v, w, K, h, x, y, z, e, L int32
	var i, N, O, P, d, Q, R, S, T, U, V, A int32
	j = 0
	B = m.G0
	c = B - 128
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 2 {
		goto d
	}
	f = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 6 {
		goto e
	}
	l = 1
	m.StepsLeft = b - 1
	n = Fn689(m, f, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n == 0 {
		r = f
		s = l
		goto f
	}
	o = n
g:
	g = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 6 {
		goto h
	}
	p = 2
	m.StepsLeft = b - 1
	q = Fn689(m, g, p)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q != 0 {
		h = q
		goto c
	}
	r = g
	s = p
f:
	t = 4
	u = r
	v = s
	w = 9
i:
	m.StepsLeft = b - 1
	Fn672(m, w, v, 0, t, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 128
	m.StepsLeft = b
	return
c:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+123)) = uint8(x)
	base.MemoryFill(m, c|1, int32(36), int32(122))
	z = 123
	if uint32(z) <= uint32(y) {
		goto j
	}
	e = y
k:
	if e != 0 {
		goto l
	}
m:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c))) = uint8(L)
	m.StepsLeft = b - 1
	i = Fn2060(m, o+16, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if i == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if V&64 != 0 {
		goto o
	}
	A = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	goto b
d:
	k = 2
	m.StepsLeft = b - 1
	Fn671(m, k, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		t = 0
		u = j
		v = j
		w = 1
		goto i
	}
a:
	m.StepsLeft = b
	return
e:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	o = F
	goto g
h:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	h = I
	goto c
j:
	e = z
	goto k
l:
	base.MemoryCopy(m, c, h+16, e)
	goto m
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	m.StepsLeft = b - 1
	d = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if base.B2i32(P != 42)|base.B2i32(O != 48) != 0 {
		T = 0
		*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(T)
		U = 12330
		*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(U)
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		goto b
	}
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(R)
	S = 12586
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto b
o:
	A = 6
	goto p
}
func Fn2076(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, x, c, l, y, j, z, A, n, o, B, p, d, C, q, D int32
	var r, E, F, G, k, s, H, e, f, g, h, I, J, t, K, L int32
	var u, N, O, P, v, Q, R, w, S int32
	i = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l&-2 != 2 {
		goto h
	}
	j = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto i
	}
	n = 1
	m.StepsLeft = b - 1
	o = Fn689(m, j, n)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto e
	}
	e = 4
	f = j
	g = n
	h = 9
c:
	m.StepsLeft = b - 1
	Fn672(m, h, g, 0, e, f)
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
f:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	u = Fn2074(m, K, L, k)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.StepsLeft = b - 1
	v = m.T0[P].(func(*base.Module, int32, int32) int32)(m, p, t)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto b
l:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	t = J
	goto f
h:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		e = 0
		f = i
		g = i
		h = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	d = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch C - 1 {
	case 0:
		goto m
	default:
	case 3:
		goto n
	case 5:
		goto o
	}
	r = 2
	m.StepsLeft = b - 1
	E = Fn703(m, d, c+12, c+8, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
	e = 29
	f = d
	g = r
	h = 9
	goto c
i:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	p = A
	goto e
d:
	if l == 2 {
		t = 0
		goto f
	}
	s = l0 + 80
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if H == 7 {
		goto l
	}
	e = 6
	f = s
	g = 3
	h = 9
	goto c
g:
	k = 0
	goto d
o:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	k = 1
	goto d
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	k = q
	goto d
j:
	m.StepsLeft = b - 1
	Fn679(m, 2, 8506189, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
k:
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if R != 0 {
		goto b
	}
	w = 0
	m.StepsLeft = b - 1
	Fn4470(m, w, 8484501, w)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, u, d, g, J, K, h, L, e, v, f, i, N, O, P int32
	var Q, w, R, x, S, T, U, V, j, y, z, W, k, X, Y, Z int32
	var aa, ab, ac, ad, l, A, B, ae, n, af, ag, ah, ai, o, C, aj int32
	var D, ak, al, am, an, p, E, F, ao, q, ap, aq, ar, as, at, au int32
	var av, r, G, H, aw, s, ax, ay, az, aA, t int32
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	c = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c == I {
		goto m
	}
	C = l0 + 102 + c<<1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if l1 != aj {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if l1 != ak {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al != 0 {
		goto n
	}
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+166)))
	p = l0 + 168
	E = an + 1
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = E - 1
	if F == 0 {
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = p + 12
	if ao != D {
		p = q
		E = F
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(q-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if as == 0 {
		goto c
	}
h:
	t = 0
i:
	m.StepsLeft = b
	return t
m:
	u = 1
	if l2 == 3 {
		t = u
		goto i
	}
	d = l0 + 54
	g = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if uint32(J) <= uint32(g) {
		t = u
		goto i
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if K == l1 {
		goto q
	}
r:
	d = d + 3
	g = g + 1
	goto p
q:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+101)))
	e = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == L {
		goto t
	}
	w = l0 + 102 + e<<1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if h != R {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if h != S {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T != 0 {
		goto u
	}
v:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+166)))
	j = l0 + 168
	y = V + 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = y - 1
	if z == 0 {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	k = j + 12
	if W != x {
		j = k
		y = z
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(k-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(k-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aa == 0 {
		goto d
	}
j:
	o = 0
k:
	if o == 0 {
		goto h
	}
	goto r
t:
	v = 1
	if l2+1 == 3 {
		o = v
		goto k
	}
	f = l0 + 54
	i = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if uint32(N) <= uint32(i) {
		o = v
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if O == h {
		goto y
	}
z:
	f = f + 3
	i = i + 1
	goto x
y:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f-1))))
	m.StepsLeft = b - 1
	Q = Fn2083(m, l0, P, l2+2)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto j
	}
	goto z
b:
	e = e + 1
	goto s
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	l = l0 + 265
	A = ad + 1
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = A - 1
	if B == 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = l + 3
	if ae != x {
		l = n
		A = B
		goto A
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n-2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ah == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ai != 0 {
		goto j
	}
	goto b
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ac != 0 {
		goto b
	}
	goto d
u:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if U != 0 {
		goto f
	}
	goto v
a:
	c = c + 1
	goto l
c:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+264)))
	r = l0 + 265
	G = av + 1
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = G - 1
	if H == 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = r + 3
	if aw != D {
		r = s
		G = H
		goto B
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s-2))))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if az == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aA != 0 {
		goto h
	}
	goto a
e:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if au != 0 {
		goto a
	}
	goto c
n:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		goto e
	}
	goto g
	goto g
}
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, c, i, p, q, r, s, t, u, v, j, f, k, w, d, g int32
	var l, x, n, o, y, z, A, B, h, D, E, F, G, H, e int32
	C = m.G0
	c = C - 8208
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = 0
	if l1&1 != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(l2)+16)) = 0
	*(*int32)(unsafe.Add(b, uint32(l2))) = 0
	if l1&2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2)+8)) = 0
c:
	i = 0
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = i
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = i
	*(*int32)(unsafe.Add(b, uint32(l2)+12)) = l1 & -257
	p = 4096
	m.StepsLeft = a - 1
	q = Fn10582(m, l0, i, p)
	b = m.M
	a = m.StepsLeft
	if q != 0 {
		goto d
	}
	r = p
e:
	if r == 4096 {
		e = -3
		goto a
	}
	s = -1
	t = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if 2147483646 < uint32(t) {
		e = s
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	v = 2147483646
	if base.B2i32(uint32(v) < uint32(u))|base.B2i32(uint32(v-t) <= uint32(u)) != 0 {
		e = s
		goto a
	}
	if l1&4096 != 0 {
		goto f
	}
	d = l0
	g = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = c + 16 + g
	if 8189 < uint32(g) {
		h = l
		goto b
	}
	x = d + 1
	n = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if n != 92 {
		goto h
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if o != 0 {
		goto i
	}
	y = x
j:
	if o != 0 {
		goto k
	}
	z = 92
l:
	A = y
	B = z | 16384
m:
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(B)
	d = A
	g = g + 2
	goto g
a:
	m.G0 = c + 8208
	m.StepsLeft = a
	return e
d:
	r = q - l0
	goto e
b:
	D = 0
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(D)
	if l1&128 != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	G = Fn2119(m, c+16, l2, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto o
	}
	e = G
	goto a
f:
	j = l0
	f = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = c + 16 + f
	if 8189 < uint32(f) {
		h = k
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if w == 0 {
		h = k
		goto b
	}
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(w)
	j = j + 1
	f = f + 2
	goto p
h:
	if n == 0 {
		h = l
		goto b
	}
	A = x
	B = n
	goto m
i:
	y = d + 2
	goto j
k:
	z = o
	goto l
n:
	m.StepsLeft = a - 1
	E = Fn2118(m, c+16, l2, c)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		e = E
		goto a
	}
o:
	m.StepsLeft = a
	return 0
}
func Fn2180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, h, p, q, e, f, r, i, s, j, d, t, u, v, w int32
	var x, y, z, A, B, k, C, D, E, F, G, H, l, g, I, n int32
	o = m.G0
	c = o - 96
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn2174(m, h, l4, c+16)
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
	i = f + 16
	if e != 0 {
		goto e
	}
f:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(s)
	j = 4
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	m.StepsLeft = b - 1
	d = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(u)
	v = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	w = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	y = Fn3207(m, x, d, c+80, 3, c+32)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if y == -1 {
		goto g
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if l&254 != 2 {
		g = 0
		goto c
	}
	g = base.B2i32(l == 3)
c:
	m.StepsLeft = b - 1
	Fn4647(m, c+80)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = g
h:
	m.G0 = c + 96
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
d:
	n = 0
	goto h
e:
	base.MemoryCopy(m, i, l1, e)
	goto f
g:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 16
	m.StepsLeft = b - 1
	Fn3057(m, l0, l4, 8, 2, 1, 39, 8718817, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	goto c
}
func Fn2181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, h, o, p, e, f, q, i, r, d, s, t, u, v, w int32
	var x, y, z, A, j, B, C, D, E, F, G, k, g, H, l int32
	n = m.G0
	c = n - 80
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn2174(m, h, l3, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if p == 0 {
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
	q = m.ExcPending
	if q != 0 {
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
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	m.StepsLeft = b - 1
	d = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	v = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	x = Fn3207(m, w, d, c - -64, 2, c+32)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	j = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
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
	m.StepsLeft = b - 1
	Fn4647(m, c+32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if x == -1 {
		goto g
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if k&254 != 2 {
		g = 0
		goto c
	}
	g = base.B2i32(k == 3)
c:
	m.StepsLeft = b - 1
	Fn4647(m, c - -64)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = g
h:
	m.G0 = c + 80
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
d:
	l = 0
	goto h
e:
	base.MemoryCopy(m, i, l1, e)
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 16
	m.StepsLeft = b - 1
	Fn3057(m, l0, l3, 8, 2, 1, 39, 8718787, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
	goto c
}
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, c, C, D, E, F, G, H, I, J, K, p, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, q, Z, aa, ab, ac, r, ad int32
	var ae, af, f, s, d, g, ag, h, ah, ai, i, j, k, aj, t, u int32
	var ak, al, am, an, v, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var e, l, aK, w, x, n, aL, y, o, z, A int64
	B = m.G0
	c = B - 128
	m.G0 = c
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	D = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	m.StepsLeft = a - 1
	E = Fn2649(m, C, D, l2)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	G = Fn2649(m, 8665135, 1, l2)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if I != 0 {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+64)))
	if am != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	if uint32(an) < 2 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if ao != 47 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(v)+1)))
	if ap != 47 {
		goto c
	}
	m.StepsLeft = a - 1
	aq = Fn2649(m, 8686387, 2, l2)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto b
	}
c:
	as = *(*int32)(unsafe.Add(b, uint32(l1)+52))
	at = *(*int32)(unsafe.Add(b, uint32(l1)+56))
	m.StepsLeft = a - 1
	au = Fn2649(m, as, at, l2)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	if aw != 0 {
		goto g
	}
d:
	if l3 != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(b, uint32(l1)+76))
	if aD == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aE = Fn2649(m, 8708107, 1, l2)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(b, uint32(l1)+76))
	aH = *(*int32)(unsafe.Add(b, uint32(l1)+80))
	m.StepsLeft = a - 1
	aI = Fn2649(m, aG, aH, l2)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
	}
b:
	m.G0 = c + 128
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	J = Fn2649(m, 8683448, 2, l2)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	if p == 0 {
		goto h
	}
i:
	N = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	O = Fn2649(m, N, p, l2)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if Q != 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	X = Fn2649(m, 8648268, 1, l2)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto b
	}
l:
	q = l1 + 12
	if l0 != 0 {
		goto m
	}
	m.StepsLeft = a - 1
	ab = Fn2618(m, q, l2)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = ab
n:
	if r != 0 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+50)))
	if ad != 1 {
		goto c
	}
	m.StepsLeft = a - 1
	ae = Fn2649(m, 8665135, 1, l2)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto b
	}
	e = int64(*(*uint16)(unsafe.Add(b, uint32(l1)+48)))
	f = 128
	if base.B2i32(e == 0) == 0 {
		goto o
	}
	ag = 48
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ag)
	u = 1
p:
	m.StepsLeft = a - 1
	ak = Fn2649(m, c, u, l2)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto c
	}
	goto b
h:
	L = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if L == 0 {
		goto l
	}
	goto i
j:
	m.StepsLeft = a - 1
	R = Fn2649(m, 8665135, 1, l2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	U = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	m.StepsLeft = a - 1
	V = Fn2649(m, T, U, l2)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto b
	}
	goto k
m:
	m.StepsLeft = a - 1
	Z = Fn2617(m, l0, q, l2)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = Z
	goto n
e:
	if e < 0 {
		goto q
	}
r:
	ai = 0
	*(*uint8)(unsafe.Add(b, uint32(c+h))) = uint8(ai)
	if uint32(f) < uint32(d) {
		goto s
	}
	i = d
t:
	o = y
	j = s - i
	k = c + i - 1
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j == 0 {
		u = h
		goto p
	}
	z = 10
	A = base.I64_div_u_s(o, z)
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(base.I32_wrap_i64(o-A*z))+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(aj)
	t = 1
	o = A
	j = j + t
	k = k - t
	goto u
v:
	w = e >> 63
	x = e ^ w - w
	if uint32(d) <= uint32(f) {
		goto w
	}
	n = x
	g = f
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == g {
		goto y
	}
	aL = base.I64_div_u_s(n, int64(10))
	n = aL
	g = g + 1
	goto x
o:
	s = base.I32_wrap_i64(int64(uint64(e) >> 63))
	l = e
	d = s
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l == 0 {
		goto v
	}
	aK = base.I64_div_s(l, int64(10))
	l = aK
	d = d + 1
	goto z
w:
	y = x
	h = d
	goto e
y:
	y = n
	h = f
	goto e
q:
	ah = 45
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(ah)
	goto r
s:
	i = f
	goto t
g:
	m.StepsLeft = a - 1
	ax = Fn2649(m, 8648743, 1, l2)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(b, uint32(l1)+68))
	aA = *(*int32)(unsafe.Add(b, uint32(l1)+72))
	m.StepsLeft = a - 1
	aB = Fn2649(m, az, aA, l2)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn2679(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, L, j, N, u, O, p, P, Q, v, w, R, x, k, c, S int32
	var T, l, U, y, z, q, r, A, B, V, W, C, n, D, o, E int32
	var X, s, F, G, H, I, J, Y, K, Z, e, f, g, h, i, aa int32
	var t, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	d = 0
	L = m.G0
	j = L - 16
	m.G0 = j
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 3 {
		goto h
	}
	p = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 6 {
		goto i
	}
	v = 1
	m.StepsLeft = b - 1
	w = Fn689(m, p, v)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if w != 0 {
		x = w
		goto g
	}
	e = p
	f = 4
	g = v
	h = d
	i = 9
b:
	m.StepsLeft = b - 1
	Fn672(m, i, g, h, f, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	m.G0 = j + 16
	m.StepsLeft = b
	return
d:
	ab = *(*int32)(unsafe.Add(a, _consts[70]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn790(m, ab, ac, 8403582, 7, x)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if ae != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[70]))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	m.StepsLeft = b - 1
	Fn784(m, af, ag, ai, k)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if ak != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	al = *(*int32)(unsafe.Add(a, _consts[70]))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn785(m, al, am, 8544047, 7, j)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
j:
	t = 2
	goto d
h:
	u = 3
	m.StepsLeft = b - 1
	Fn671(m, u, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		e = 0
		f = d
		g = d
		h = d
		i = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	k = l0 - -64
	c = *(*int32)(unsafe.Add(a, _consts[71]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 8 {
		goto k
	}
	s = c
l:
	F = 2
	if s != 0 {
		goto m
	}
	e = k
	f = 18
	g = F
	h = d
	i = 9
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	x = Q
	goto g
m:
	Z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = k
	f = 0
	g = F
	h = Z + 16
	i = 3
	goto b
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch G - 2 {
	case 0:
		goto j
	case 1:
		t = G
		goto d
	default:
	}
	H = 3
	I = l0 + 80
	m.StepsLeft = b - 1
	J = Fn693(m, I, H)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if J == 2 {
		goto n
	}
	if J != 0 {
		goto o
	}
	K = 2
p:
	t = K
	goto d
k:
	if c == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if l == c {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if U&1 != 0 {
		goto q
	}
	C = l
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(n == c)
	if n == c {
		o = D
		goto f
	}
	if n != 0 {
		C = n
		goto r
	}
	o = D
f:
	E = o
s:
	if E != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[71]))
	s = X
	goto l
q:
	y = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if y == 0 {
		goto t
	}
	z = y + 1
	q = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = z - 1
	A = 0
	B = base.B2i32(r != A)
	if r == A {
		o = B
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+288))
	W = *(*int32)(unsafe.Add(a, uint32(V+q)))
	if W != c {
		z = r
		q = q + 4
		goto u
	}
	o = B
	goto f
t:
	E = 0
	goto s
n:
	e = I
	f = 2
	g = H
	h = d
	i = 9
	goto b
o:
	K = 3
	goto p
}
func Fn2717(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn4385(m, g+h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn4533(m, n)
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
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+164))
	m.StepsLeft = b - 1
	at = Fn4537(m, d, as, c)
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
	Fn670(m)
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
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	m.StepsLeft = b - 1
	v = Fn4537(m, d, u, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
g:
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+144))
	m.StepsLeft = b - 1
	C = Fn4537(m, d, B, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+152))
	m.StepsLeft = b - 1
	J = Fn4537(m, d, I, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
k:
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+132))
	m.StepsLeft = b - 1
	R = Fn4537(m, d, Q, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
m:
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+136))
	m.StepsLeft = b - 1
	Y = Fn4537(m, d, X, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto n
o:
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+156))
	m.StepsLeft = b - 1
	af = Fn4537(m, d, ae, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+160))
	m.StepsLeft = b - 1
	am = Fn4537(m, d, al, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, o, p, q, r, s, t, u, v, J, K, L, N int64
	var O, c, w, x, y, P, Q, z, A, B, R, C, D, E, F, S int32
	var G, g, T, d, U, V, H, h, W, e, X, Y, I, i, Z, f int32
	var aa, ab, ac, ad, j, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar int32
	_, _, _ = U, X, aa
	k = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(w) {
		goto f
	}
	if w == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch Q - 2 {
	case 0:
		goto c
	case 1:
		goto g
	default:
	}
	z = 1
	A = l0 + 48
	m.StepsLeft = b - 1
	B = Fn693(m, A, z)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if B != 2 {
		goto h
	}
	C = A
	D = 9
	E = 2
	F = z
i:
	m.StepsLeft = b - 1
	Fn672(m, D, F, 0, E, C)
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
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	L = *(*int64)(unsafe.Add(a, uint32(c)+24))
	N = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_div(base.F64_convert_i64_s(L), float64(1e+06)), base.F64_convert_i64_s(N))
	goto b
e:
	if l2 != 0 {
		goto j
	}
	J = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(J)
	K = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_div(base.F64_convert_i64_s(K), float64(1e+06))
	m.StepsLeft = b - 1
	aq = Fn4447(m, 0, 8575356, c)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	goto b
h:
	I = 16
	i = c + I
	Z = m.G0
	f = Z - I
	m.G0 = f
	if i != 0 {
		goto k
	}
l:
	m.G0 = f + 16
	if B != 0 {
		goto d
	}
	goto e
c:
	H = 16
	h = c + H
	W = m.G0
	e = W - H
	m.G0 = e
	if h != 0 {
		goto m
	}
n:
	m.G0 = e + 16
	goto e
g:
	G = 16
	g = c + G
	T = m.G0
	d = T - G
	m.G0 = d
	if g != 0 {
		goto o
	}
p:
	m.G0 = d + 16
	goto d
f:
	x = 1
	y = 0
	m.StepsLeft = b - 1
	Fn671(m, y, x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		C = 0
		D = x
		E = y
		F = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
o:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b - 1
	U = Fn10427(m, 0, 1000, d+8)
	a = m.M
	b = m.StepsLeft
	l = *(*int64)(unsafe.Add(a, uint32(d)+8))
	n = 1000000000
	o = base.I64_div_u_s(l, n)
	*(*int64)(unsafe.Add(a, uint32(g))) = o
	V = base.I32_div_u_s(base.I32_wrap_i64(l-o*n), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(V)
	goto p
m:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	m.StepsLeft = b - 1
	X = Fn10427(m, 0, 1000, e+8)
	a = m.M
	b = m.StepsLeft
	p = *(*int64)(unsafe.Add(a, uint32(e)+8))
	q = 1000000000
	r = base.I64_div_u_s(p, q)
	*(*int64)(unsafe.Add(a, uint32(h))) = r
	Y = base.I32_div_u_s(base.I32_wrap_i64(p-r*q), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(Y)
	goto n
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	m.StepsLeft = b - 1
	aa = Fn10427(m, 0, 1000, f+8)
	a = m.M
	b = m.StepsLeft
	s = *(*int64)(unsafe.Add(a, uint32(f)+8))
	t = 1000000000
	u = base.I64_div_u_s(s, t)
	*(*int64)(unsafe.Add(a, uint32(i))) = u
	ab = base.I32_div_u_s(base.I32_wrap_i64(s-u*t), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(ab)
	goto l
j:
	v = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ac = Fn1101(m)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn948(m, v, ac)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	af = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	m.StepsLeft = b - 1
	Fn721(m, l1, 8606529, 3, base.I32_wrap_i64(v))
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8606484, 4, ai)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	al = base.I32_div_s(ak, int32(-60))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8407941, 11, al)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	Fn721(m, l1, 8551119, 7, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn981(m, j)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2916(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, C, c, n, D, o, E, F, e, G, H, I, J, p, q, r int32
	var s, f, t, K, L, u, N, O, g, P, v, w, Q, R, S, h int32
	var x, y, T, U, V, z, W, A, B, i, j, k, l, X int32
	var Y, Z int64
	d = 0
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto e
	}
	o = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 9 {
		goto f
	}
g:
	p = 1
	q = *(*int32)(unsafe.Add(a, _consts[0]))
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
	i = r
	j = o
	k = p
	l = s
b:
	m.StepsLeft = b - 1
	Fn672(m, i, k, 0, l, j)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
l:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 4 {
		goto m
	}
	u = 2
	m.StepsLeft = b - 1
	N = Fn696(m, f, c+28, u)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		A = f
		B = u
		goto d
	}
n:
	if n != 2 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	Z = int64(*(*int32)(unsafe.Add(a, uint32(c)+28)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z
p:
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn3129(m, t, 4, 0, c+8)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto q
	}
	z = 3
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	m.StepsLeft = b - 1
	Fn3053(m, t)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto l
f:
	F = *(*int32)(unsafe.Add(a, _consts[72]))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F == G {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if H == I {
		goto c
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
h:
	r = p
	goto i
j:
	s = 0
	goto k
d:
	i = 9
	j = A
	k = B
	l = 0
	goto b
m:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	goto n
o:
	g = l0 + 80
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if P == 4 {
		goto s
	}
	w = 3
	m.StepsLeft = b - 1
	Q = Fn696(m, g, c+24, w)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		A = g
		B = w
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h = S
t:
	Y = int64(*(*int32)(unsafe.Add(a, uint32(c)+28)))
	x = 1000000
	y = base.I32_div_s(h, x)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y + base.I64_extend_i32_s(y)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_s(h - y*x)
	goto p
s:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	h = v
	goto t
q:
	z = 2
	goto r
}
func Fn2953(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, g, p, q, r, s, t, u, d, v, w, h int32
	var x, y, z, A, B, e, C, D, i, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, j, R, f, S, T, U, V, W, X int32
	_, _, _, _, _ = t, A, H, O, W
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[74]))
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	q = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	t = Fn4539(m, g, s, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	h = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+112))
	m.StepsLeft = b - 1
	A = Fn4539(m, x, z, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if C&64 != 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
	i = 262
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	H = Fn4539(m, E, G, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	J = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	O = Fn4539(m, K, N, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if Q == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	R = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	f = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if j&65280 != 0 {
		goto h
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+124))
	m.StepsLeft = b - 1
	W = Fn4539(m, T, V, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	h = 6
	goto e
f:
	i = 6
	goto g
h:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
	goto i
}
func Fn2955(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, A, b, i, j, B, k, l, C, D, f, n, o, p, q, r int32
	var s, t, E, F, u, v, G, H, w, I, J, x, d, y, K, L int32
	var g, h, z, N, O, P int32
	var Q, R int64
	e = 0
	A = m.G0
	b = A - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if i == e {
		goto d
	}
	l = l0 + 48
	m.StepsLeft = c - 1
	C = Fn707(m, l, b+32, b+12, b+8)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto f
	}
	n = 12
g:
	if f != 0 {
		goto h
	}
	o = 9
i:
	p = o
	q = n
	r = f
	s = l
	t = 1
j:
	m.StepsLeft = c - 1
	Fn672(m, p, t, r, q, s)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	m.StepsLeft = c
	return
e:
	m.StepsLeft = c - 1
	Fn708(m, b+12)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = i - 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	if u != 0 {
		goto k
	}
	v = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if G&8 != 0 {
		goto m
	}
	w = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 80
	m.StepsLeft = c - 1
	I = Fn3203(m, b+32, b+12)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if x == 0 {
		goto c
	}
	if x != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y == 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y - 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	if z&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	R = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = R
	goto c
d:
	j = 1
	m.StepsLeft = c - 1
	Fn671(m, j, -1)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		k = 0
		p = j
		q = k
		r = e
		s = e
		t = k
		goto j
	}
a:
	m.StepsLeft = c
	return
f:
	n = 0
	goto g
h:
	o = 2
	goto i
k:
	v = l0 - -64
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = H
	goto n
o:
	Q = *(*int64)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	m.StepsLeft = c - 1
	Fn4974(m, d)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2956(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn707(m, q, b+32, b+12, b+8)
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
	Fn708(m, b+12)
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
	Fn672(m, k, h, j, g, i)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 80
	m.StepsLeft = c - 1
	H = Fn3203(m, b+32, b+12)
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
	Fn671(m, p, p)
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
	Fn4974(m, d)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2973(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, D, p, E, f, F, q, r, G, s, g, t, H, I, h int32
	var i, j, k, J, u, K, v, e, L, w, N, O, x, d, P, Q int32
	var l, c, R, S, T, U, V, W, y, X, z, Y, Z, A, aa, B int32
	var ab, ac, ad, C, ae int32
	var af int64
	n = 0
	o = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != o {
		goto h
	}
	f = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F != 6 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s != 0 {
		g = s
		goto c
	}
	u = 0
j:
	K = m.G0
	v = 16
	e = K - v
	m.G0 = e
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(L)
	m.StepsLeft = b - 1
	w = Fn323(m, 8519174, 12, e+15)
	a = m.M
	b = m.StepsLeft
	N = *(*int32)(unsafe.Add(a, _consts[81]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	m.G0 = e + v
	if w != 0 {
		goto k
	}
	x = N
l:
	if O != 0 {
		goto m
	}
	d = 0
n:
	if d == 0 {
		l = 2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 != 0 {
		l = 6
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
	l = 262
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	m.StepsLeft = b - 1
	c = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(S)
	af = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af
	T = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	m.StepsLeft = b - 1
	U = Fn319(m, c, u, 16)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = W & 64
	if U == -1 {
		goto o
	}
	if y != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ad - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn672(m, i, k, 0, h, j)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return
h:
	p = 1
	m.StepsLeft = b - 1
	Fn671(m, p, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		h = 0
		i = o
		j = n
		k = n
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	t = 16
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	I = Fn10596(m, g+t)
	a = m.M
	b = m.StepsLeft
	if H == I {
		u = g
		goto j
	}
	h = t
	i = 9
	j = f
	k = 1
	goto b
i:
	q = 1
	m.StepsLeft = b - 1
	r = Fn689(m, f, q)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if r != 0 {
		g = r
		goto c
	}
	h = 16
	i = 9
	j = f
	k = q
	goto b
k:
	x = w
	goto l
m:
	d = x
	goto n
o:
	if y != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	z = X - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if Z == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aa - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn4930(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
}
func Fn3043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, V, c, C, D, l, f, n, g, o, E, W, X, p, F, G int32
	var H, q, r, Y, Z, aa, I, h, ab, ac, ad, s, J, K, ae, af int32
	var t, L, N, O, u, P, ag, ah, i, ai, Q, aj, v, ak, w, x int32
	var R, al, y, S, T, am, an, j, U, ao, z, A, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, k, aB, aC, aD, aE, B, aF, e int32
	_, _, _ = ai, ao, at
	d = 0
	V = m.G0
	c = V - 352
	m.G0 = c
	C = 8682370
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
	Y = Fn10497(m, r)
	b = m.M
	a = m.StepsLeft
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	m.StepsLeft = a - 1
	aa = Fn10497(m, Z)
	b = m.M
	a = m.StepsLeft
	if Y-aa != 0 {
		goto h
	}
	I = 7
i:
	h = l1 + I
	m.StepsLeft = a - 1
	ab = Fn1424(m, h)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		e = d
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
	Fn4474(m, 8609205, c)
	b = m.M
	a = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = d
b:
	m.G0 = c + 352
	m.StepsLeft = a
	return e
f:
	l = l1 + 1
	f = C
	n = 6
	g = D
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	E = 0
	if base.B2i32(o == E)|base.B2i32(n == E) != 0 {
		q = f
		r = g
		goto d
	}
	if g != o {
		goto q
	}
r:
	p = 1
	F = f + p
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if G != 0 {
		l = l + p
		f = F
		n = n - p
		g = G
		goto p
	}
	H = F
	goto g
q:
	m.StepsLeft = a - 1
	W = Fn10497(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	X = Fn10497(m, o)
	b = m.M
	a = m.StepsLeft
	if W != X {
		q = f
		r = g
		goto d
	}
	goto r
h:
	I = d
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
	Fn2994(m, B, B, B)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = 1
	goto b
o:
	*(*int32)(unsafe.Add(b, _consts[45])) = 52
	k = -1
	goto c
n:
	az = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(c)+348)) = az
	*(*int32)(unsafe.Add(b, _consts[45])) = 52
	k = -1
	goto c
m:
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = l3
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, 8, 2, 1, 29, 8456267, c - -64)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	e = d
	goto b
l:
	ax = *(*int32)(unsafe.Add(b, uint32(l3)))
	*(*int32)(unsafe.Add(b, uint32(c)+348)) = ax
	*(*int32)(unsafe.Add(b, _consts[45])) = 52
	k = -1
	goto c
k:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = l3
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, 8, 2, 1, 29, 8456241, c+48)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = d
	goto b
j:
	ad = m.G0
	s = ad - 16
	m.G0 = s
	m.StepsLeft = a - 1
	J = Fn10440(m, h, s+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	K = -1
	if J == K {
		goto t
	}
	ae = *(*int32)(unsafe.Add(b, _consts[84]))
	af = m.G0
	t = af - 96
	m.G0 = t
	m.StepsLeft = a - 1
	L = Fn10432(m, J, 1, ae, t+32)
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
	av = Fn10451(m, h, l3)
	b = m.M
	a = m.StepsLeft
	k = av
	goto c
t:
	*(*int32)(unsafe.Add(b, _consts[45])) = 44
	O = K
	goto w
z:
	N = -1
	goto v
u:
	*(*int32)(unsafe.Add(b, _consts[45])) = L
	goto z
x:
	u = 8400948
	P = 0
	ag = int32(*(*int8)(unsafe.Add(b, _consts[85])))
	m.StepsLeft = a - 1
	ah = Fn10582(m, 8608688, ag, 4)
	b = m.M
	a = m.StepsLeft
	if ah == P {
		goto A
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[85])))
	ai = base.B2i32(i == 114)
	if i == 114 {
		goto B
	}
	Q = 268435456
C:
	m.StepsLeft = a - 1
	aj = Fn10587(m, u, 43)
	b = m.M
	a = m.StepsLeft
	if aj != 0 {
		goto D
	}
	v = Q
E:
	m.StepsLeft = a - 1
	ak = Fn10587(m, u, 120)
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
	S = Fn10440(m, h, y+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	T = -1
	if S == T {
		goto L
	}
	am = *(*int32)(unsafe.Add(b, _consts[84]))
	m.StepsLeft = a - 1
	an = Fn10436(m, S, am, R|base.B2i32(i == 97))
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
	U = Fn10536(m, j, u)
	b = m.M
	a = m.StepsLeft
	if U != 0 {
		z = U
		goto e
	}
	m.StepsLeft = a - 1
	ao = Fn10426(m, j)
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
	at = Fn10545(m, A)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto y
A:
	*(*int32)(unsafe.Add(b, _consts[45])) = 28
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
	*(*int32)(unsafe.Add(b, _consts[45])) = 44
	j = T
	goto M
O:
	ap = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	aq = Fn824(m, ap, c+80, 256)
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = aq
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = h
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, 8, 2, 1, 17, 8457437, c+32)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = d
	goto b
s:
	aB = *(*int32)(unsafe.Add(b, _consts[45]))
	m.StepsLeft = a - 1
	aC = Fn824(m, aB, c+80, 256)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = aC
	m.StepsLeft = a - 1
	Fn3057(m, l0, l4, 8, 2, 1, 29, 8459288, c+16)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = d
	goto b
}
func Fn3089(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, n, q, H, h, I, r, s, J, t, i, u, K, L, v, w int32
	var N, x, y, z, O, c, A, B, C, D, d, e, f, g, P, Q int32
	var R, S, j, E, F, T, k, o, U, p, V, W, X, Y, Z, G int32
	var aa int32
	_ = Y
	l = 0
	n = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(n-4) <= 4294967292 {
		goto g
	}
	h = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if I != 6 {
		goto h
	}
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	if t != 0 {
		i = t
		goto e
	}
	v = 0
i:
	w = 1
	if n == w {
		goto j
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	switch N - 2 {
	case 0:
		goto k
	case 1:
		c = w
		goto f
	default:
	}
	x = 2
	y = l0 - -64
	m.StepsLeft = a - 1
	z = Fn693(m, y, x)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if z == 2 {
		goto l
	}
	c = base.B2i32(z != 0)
f:
	A = 3
	if n != A {
		j = c
		goto c
	}
	B = l0 + 80
	C = 9
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if D == C {
		goto m
	}
	if D == 1 {
		j = c
		goto c
	}
	d = 15
	e = C
	f = B
	g = A
b:
	m.StepsLeft = a - 1
	Fn672(m, e, g, 0, d, f)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn3160(m, v+16, 8608286, o|8, 0, k)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if p != 0 {
		goto n
	}
	G = 2
o:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = G
	m.StepsLeft = a - 1
	Fn3051(m, k)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	E = *(*int32)(unsafe.Add(b, _consts[86]))
	if E != 0 {
		k = E
		o = j
		goto d
	}
	m.StepsLeft = a - 1
	F = Fn3163(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[86])) = F
	k = F
	o = j
	goto d
m:
	Q = *(*int32)(unsafe.Add(b, _consts[87]))
	m.StepsLeft = a - 1
	R = Fn85(m, B, 8403716, Q)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = R
	o = c
	goto d
g:
	q = 1
	m.StepsLeft = a - 1
	Fn671(m, q, 3)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		d = l
		e = q
		f = l
		g = l
		goto b
	}
a:
	m.StepsLeft = a
	return
e:
	u = 16
	K = *(*int32)(unsafe.Add(b, uint32(i)+12))
	m.StepsLeft = a - 1
	L = Fn10596(m, i+u)
	b = m.M
	a = m.StepsLeft
	if K == L {
		v = i
		goto i
	}
	d = u
	e = 9
	f = h
	g = 1
	goto b
h:
	r = 1
	m.StepsLeft = a - 1
	s = Fn689(m, h, r)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if s != 0 {
		i = s
		goto e
	}
	d = 16
	e = 9
	f = h
	g = r
	goto b
j:
	j = 0
	goto c
k:
	c = 0
	goto f
l:
	d = 2
	e = 9
	f = y
	g = x
	goto b
n:
	m.StepsLeft = a - 1
	W = Fn3144(m, p)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn3120(m, p, 3)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = W
	G = 4
	goto o
}
func Fn3126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, e, j, q, o, r, f, A, B, C, D, s, t, k, g, d int32
	var E, F, G, H, I, l, J, K, L, N, u, v, h, O, P, n int32
	var Q, R, w, x, p, S, y, c, T, U, V, z int32
	i = l1
	e = l2
	j = 0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		c = j
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if o < q {
		goto f
	}
	k = i
	g = e
	d = j
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E != 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if F&2 == 0 {
		goto h
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	l = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, g)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if 0 <= l {
		goto j
	}
	if d != 0 {
		c = d
		goto a
	}
	z = l
k:
	m.StepsLeft = b
	return z
l:
	if 0 < c {
		goto m
	}
n:
	z = c
	goto k
a:
	goto l
f:
	r = q - o
	if uint32(r) < uint32(e) {
		goto o
	}
	f = e
p:
	if f != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = B + f
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	D = C | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(D)
	s = f + j
	t = e - f
	if t == 0 {
		c = s
		goto a
	}
	k = i + f
	g = t
	d = s
	goto g
o:
	f = r
	goto p
q:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	base.MemoryCopy(m, i, A+o, f)
	goto r
e:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	R = Q | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(R)
	w = g - n
	x = k + n
	p = n + d
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if S == 12485824 {
		i = x
		e = w
		j = p
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(y == 8830608)|base.B2i32(y == 8830644) != 0 {
		i = x
		e = w
		j = p
		goto b
	}
	c = p
	goto a
j:
	if l == 0 {
		c = d
		goto a
	}
	n = l
	goto e
c:
	m.StepsLeft = b - 1
	K = Fn3124(m, l0, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if K != 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	v = N - u
	if uint32(v) < uint32(g) {
		goto t
	}
	h = g
u:
	if h <= 0 {
		c = d
		goto a
	}
	if h != 0 {
		goto v
	}
w:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = P + h
	n = h
	goto e
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if G != 1 {
		goto c
	}
	goto i
d:
	m.StepsLeft = b
	return 0
s:
	if d != 0 {
		c = d
		goto a
	}
	m.StepsLeft = b
	return -1
t:
	h = v
	goto u
v:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	base.MemoryCopy(m, k, O+u, h)
	goto w
m:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = T + c
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	V = U & 65407
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(V)
	goto n
}
func Fn3171(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, Y, d, B, C, Z, o, aa, ab, D, E, ac, p, F, ad, G int32
	var H, I, ae, q, r, s, t, af, u, b, k, e, v, J, ag, w int32
	var K, L, g, ah, x, h, ai, N, y, i, O, P, z, aj, Q, l int32
	var R, ak, al, S, T, U, V, W, am, an, ao, ap, n, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, f int32
	var aI, aJ, j, aK, X, aL int32
	var aM, aN int64
	_, _, _ = ah, ak, an
	A = 0
	Y = m.G0
	d = Y - 176
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(B-3) <= 4294967293 {
		goto h
	}
	o = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 6 {
		goto i
	}
	D = 1
	m.StepsLeft = c - 1
	E = Fn689(m, o, D)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if E != 0 {
		p = E
		goto d
	}
	q = 9
	r = o
	s = 4
	t = D
e:
	m.StepsLeft = c - 1
	Fn672(m, q, t, 0, s, r)
	a = m.M
	c = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	m.G0 = d + 176
	m.StepsLeft = c
	return
b:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	b = d + 24
	k = p + 16
	e = *(*int32)(unsafe.Add(a, uint32(p)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	J = (v + e) & 536870911
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag + base.B2i32(uint32(J) < uint32(v)) + int32(uint32(e)>>29)
	w = v & 63
	if w != 0 {
		goto j
	}
	x = k
	h = e
k:
	if uint32(h) < 64 {
		goto l
	}
	m.StepsLeft = c - 1
	ai = Fn3175(m, b, x, h&-64)
	a = m.M
	c = m.StepsLeft
	N = ai
	y = h & 63
m:
	if y == 0 {
		goto c
	}
	base.MemoryCopy(m, d+48, N, y)
c:
	i = d + 48
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = 63
	z = O & P
	aj = 128
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(aj)
	Q = z + 1
	l = z ^ P
	if 7 < uint32(l) {
		goto n
	}
	if l != 0 {
		goto o
	}
p:
	R = 64
	m.StepsLeft = c - 1
	ak = Fn3175(m, b, i, R)
	a = m.M
	c = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	S = 0
	T = R
	U = al
q:
	V = T - 8
	if V != 0 {
		goto r
	}
s:
	W = U << 3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	m.StepsLeft = c - 1
	an = Fn3175(m, b, i, 64)
	a = m.M
	c = m.StepsLeft
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = 8
	aq = int32(uint32(ap) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aq)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	av = int32(uint32(au) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(av)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = int32(uint32(az) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(aA)
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aF = int32(uint32(aE) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(aF)
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(aG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aH)
	m.StepsLeft = c - 1
	Fn10581(m, b, 152)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto t
	}
	m.StepsLeft = c - 1
	j = Fn4957(m)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	X = 16
	m.StepsLeft = c - 1
	Fn4487(m, j+X, d, X)
	a = m.M
	c = m.StepsLeft
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(j+48))) = uint8(aL)
	goto f
u:
	u = base.B2i32(I != 0)
	goto b
g:
	u = 0
	goto b
h:
	C = 1
	m.StepsLeft = c - 1
	Fn671(m, C, 2)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		q = C
		r = A
		s = 0
		t = A
		goto e
	}
a:
	m.StepsLeft = c
	return
d:
	F = 1
	if B == F {
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ad - 2 {
	case 0:
		goto g
	case 1:
		u = F
		goto b
	default:
	}
	G = 2
	H = l0 - -64
	m.StepsLeft = c - 1
	I = Fn693(m, H, G)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if I != 2 {
		goto u
	}
	q = 9
	r = H
	s = G
	t = 2
	goto e
i:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	p = ab
	goto d
j:
	K = d + 48
	L = K + w
	g = 64 - w
	if uint32(e) < uint32(g) {
		goto v
	}
	if g != 0 {
		goto w
	}
x:
	m.StepsLeft = c - 1
	ah = Fn3175(m, b, K, 64)
	a = m.M
	c = m.StepsLeft
	x = k + g
	h = e - g
	goto k
v:
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, L, k, e)
	goto c
w:
	base.MemoryCopy(m, L, k, g)
	goto x
l:
	N = x
	y = h
	goto m
n:
	S = Q
	T = l
	U = O
	goto q
o:
	base.MemoryFill(m, Q+i, int32(0), l)
	goto p
r:
	base.MemoryFill(m, S+i, int32(0), V)
	goto s
t:
	m.StepsLeft = c - 1
	f = Fn4955(m)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aN
	goto f
}
func Fn3231(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, c, q, j, K, L, N, O, d, r, k, P, e, Q, R, s int32
	var S, t, u, v, T, w, x, U, y, g, V, W, X, Y, h, i int32
	var l, z, n, Z, o, aa, ab, A, ac, B, p, C, D, E, ad, F int32
	var G, ae, af, H, ag, ah, ai, f, aj, ak, I, al int32
	_, _, _ = Q, aa, ah
	J = m.G0
	c = J - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	j = 8
	K = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if K != 0 {
		e = j
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if base.B2i32(q == 0)&base.B2i32(L == 6) != 0 {
		e = j
		goto b
	}
	m.StepsLeft = b - 1
	N = Fn5016(m, c+8, l0, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == 0 {
		goto e
	}
	if d == 0 {
		e = j
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = r + 8
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(k) < uint32(P) {
		t = d
		u = k
		v = r
		goto f
	}
	e = k
b:
	m.StepsLeft = b - 1
	Q = Fn5011(m, c+8, e, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = s
	u = e
	v = S
f:
	*(*int64)(unsafe.Add(a, uint32(t+v)+16)) = 2334395648803104367
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if w == 10 {
		goto g
	}
	y = l0
	g = w
h:
	if g == 0 {
		goto i
	}
	if g == 8 {
		goto j
	}
	m.StepsLeft = b - 1
	Y = Fn667(m, g)
	a = m.M
	b = m.StepsLeft
	h = Y
d:
	m.StepsLeft = b - 1
	i = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto k
	}
	o = i
l:
	m.StepsLeft = b - 1
	aa = Fn5011(m, c+8, o, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = A
	p = o
	C = ac
m:
	if i != 0 {
		goto n
	}
o:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = p
	F = D
	G = p
p:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(F+G)+16)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = af
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	ag = *(*int32)(unsafe.Add(a, _consts[89]))
	m.StepsLeft = b - 1
	ah = Fn527(m, ag, 0, 8624058, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f == 0 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aj&64 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	I = ak - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	E = 0
	if d == E {
		H = E
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = d
	G = ad
	goto p
a:
	m.StepsLeft = b
	return
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	y = x + 8
	g = U
	goto h
i:
	h = 8510066
	goto d
j:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h = X + 16
	goto d
k:
	z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = z + i
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(n) < uint32(Z) {
		B = l
		p = n
		C = z
		goto m
	}
	o = n
	goto l
n:
	base.MemoryCopy(m, B+C+16, h, i)
	goto o
}
func Fn3238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, o, S, T, w, U, d, V, W, X, Y, h, Z, aa, x, ab int32
	var y, ac, ad, ae, af, p, e, z, ag, A, B, q, r, C, D, ah int32
	var ai, E, i, F, j, G, aj, H, s, k, ak, al, I, am, J, an int32
	var ao, ap, aq, t, f, ar, K, L, u, v, N, O, as, at, P, l int32
	var Q, n, R, c int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if g&4194304 != 0 {
		goto f
	}
	if g&32768 != 0 {
		goto g
	}
	H = 0
h:
	if H != 0 {
		c = 1
		goto a
	}
	s = 0
	if g&16777216 == s {
		c = s
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(k)+4)))
	if ak&32 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	ap = Fn4350(m, k, l0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	t = ap
j:
	if t == 0 {
		c = s
		goto a
	}
	f = t
k:
	if l2 == f {
		c = 1
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	if ar&1 != 0 {
		goto l
	}
	P = l2
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(P)+8))
	Q = base.B2i32(l == f)
	if l == f {
		n = Q
		goto c
	}
	if l != 0 {
		P = l
		goto m
	}
	n = Q
c:
	R = n
n:
	c = R
a:
	m.StepsLeft = a
	return c
f:
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g&524288 != 0 {
		goto o
	}
	w = o + 4
	U = *(*int32)(unsafe.Add(b, uint32(o)))
	d = w
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(w+U<<3) {
		goto q
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+5)))
	m.StepsLeft = a
	return int32(uint32(aj)>>7) & base.B2i32(l0 == l2)
o:
	m.StepsLeft = a - 1
	S = Fn4349(m, l0, o, l2)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		m.StepsLeft = a
		return S
	}
b:
	m.StepsLeft = a
	return 0
q:
	V = int32(*(*uint8)(unsafe.Add(b, uint32(d+6))))
	if V&8 != 0 {
		goto r
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	if Z&32 != 0 {
		goto s
	}
	m.StepsLeft = a - 1
	ae = Fn4350(m, h, l0)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	p = ae
t:
	if p == 0 {
		goto e
	}
	e = p
u:
	z = 1
	if l2 == e {
		c = z
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if ag&1 != 0 {
		goto v
	}
	E = l2
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(E)+8))
	F = base.B2i32(i == e)
	if i == e {
		j = F
		goto d
	}
	if i != 0 {
		E = i
		goto w
	}
	j = F
d:
	G = j
x:
	if G != 0 {
		c = z
		goto a
	}
e:
	d = d + 8
	goto p
r:
	W = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	X = Fn4349(m, l0, W, l2)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		goto e
	}
	m.StepsLeft = a
	return 1
s:
	aa = *(*int32)(unsafe.Add(b, _consts[3]))
	x = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(int32(uint32(x-1)>>2)) < uint32(aa) {
		goto y
	}
z:
	m.StepsLeft = a - 1
	ac = Fn3209(m, h, 0, 128)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	p = ac
	goto t
y:
	ab = *(*int32)(unsafe.Add(b, _consts[4]))
	y = *(*int32)(unsafe.Add(b, uint32(ab+x)))
	if y != 0 {
		e = y
		goto u
	}
	goto z
v:
	A = *(*int32)(unsafe.Add(b, uint32(l2)+272))
	if A == 0 {
		goto A
	}
	B = A + 1
	q = 0
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = B - 1
	C = 0
	D = base.B2i32(r != C)
	if r == C {
		j = D
		goto d
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l2)+288))
	ai = *(*int32)(unsafe.Add(b, uint32(ah+q)))
	if ai != e {
		B = r
		q = q + 4
		goto B
	}
	j = D
	goto d
A:
	G = 0
	goto x
g:
	H = base.B2i32(l0 == l2)
	goto h
i:
	al = *(*int32)(unsafe.Add(b, _consts[3]))
	I = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(int32(uint32(I-1)>>2)) < uint32(al) {
		goto C
	}
D:
	m.StepsLeft = a - 1
	an = Fn3209(m, k, 0, 128)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	t = an
	goto j
C:
	am = *(*int32)(unsafe.Add(b, _consts[4]))
	J = *(*int32)(unsafe.Add(b, uint32(am+I)))
	if J != 0 {
		f = J
		goto k
	}
	goto D
l:
	K = *(*int32)(unsafe.Add(b, uint32(l2)+272))
	if K == 0 {
		goto E
	}
	L = K + 1
	u = 0
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = L - 1
	N = 0
	O = base.B2i32(v != N)
	if v == N {
		n = O
		goto c
	}
	as = *(*int32)(unsafe.Add(b, uint32(l2)+288))
	at = *(*int32)(unsafe.Add(b, uint32(as+u)))
	if at != f {
		L = v
		u = u + 4
		goto F
	}
	n = O
	goto c
E:
	R = 0
	goto n
}
func Fn3249(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, f, l, n, g, u, v, o, w, x, y, z, A, B, C int32
	var p, q, D, E, F, h, G, r, H, I, J, i, K, j, d, L int32
	var k, N, O, P, Q, R, s, S, t, T, U int32
	e = m.G0
	c = e + -64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, _consts[81]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n != 0 {
		goto d
	}
	j = l
	d = f
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if L == 1 {
		goto f
	}
	k = 512
g:
	if j != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn4464(m, k, 8620039, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&64 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	t = S - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto b
	}
	if s&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	Fn4647(m, e+-16)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = b - 1
	g = Fn244(m, n, 8570959, 9, 0)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		i = f
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if u == 0 {
		i = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[81]))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	w = *(*int32)(unsafe.Add(a, _consts[90]))
	m.StepsLeft = b - 1
	x = Fn246(m, e+-16, w, g, l, o)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, _consts[90]))
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+112))
	p = 0
	m.StepsLeft = b - 1
	q = Fn793(m, z, A, C, p, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if E == 6 {
		goto l
	}
	h = v
m:
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	if G != 0 {
		goto n
	}
	r = 8762000
o:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	m.StepsLeft = b - 1
	H = Fn4447(m, 0, 8619340, e+-32)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, e+-16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = H
c:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = K
	d = i
	goto e
a:
	m.StepsLeft = b
	return
l:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	h = F
	goto m
n:
	r = 8723887
	goto o
f:
	k = 2
	goto g
h:
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	m.StepsLeft = b - 1
	Fn4464(m, k, 8619927, e+-48)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
j:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3343(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, f, z, g, A, B, c, d, l, C, h, D, E, n, F, i int32
	var G, H, I, J, o, e, K, p, j, L, q, N, r, k, O, P int32
	var s, Q, R, t, S, T, U, V, u, v, w, x int32
	_ = T
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A != 6 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B != 6 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = l + n
	m.StepsLeft = b - 1
	e = Fn4978(m, o&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	p = e + 16
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != 0 {
		goto g
	}
h:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = L + 1
	if q != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I&J&512 | 22
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + N
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	k = r
c:
	v = k
	w = 262
k:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	x = l1
l:
	m.StepsLeft = b
	return x + 28
d:
	v = u
	w = 6
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if O == 0 {
		goto m
	}
	s = g
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if Q == 0 {
		goto o
	}
	t = f
p:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	T = Fn4694(m, l0+S, s, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = V
	goto l
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + C
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		u = h
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
	k = h
	goto c
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + F
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 != 0 {
		u = i
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	k = i
	goto c
a:
	m.StepsLeft = b
	return 0
g:
	base.MemoryCopy(m, p, d+16, j)
	goto h
i:
	base.MemoryCopy(m, p+j, c+16, q)
	goto j
m:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 12715888
	goto n
o:
	m.StepsLeft = b - 1
	Fn3263(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = 12715888
	goto p
}
func Fn3394(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, q, i, j, k, r, s, t, l, u, n, N, O, g, P int32
	var v, Q, w, R, S, T, x, U, y, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, o, p float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
b:
	m.StepsLeft = b - 1
	X = Fn3390(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b
	return X
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_eq(o, p) != 0 {
		goto c
	}
	goto d
l:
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
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if P == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4930(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if T == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	y = U - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
i:
	if g != 0 {
		goto c
	}
	goto d
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ab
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
	ae = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(H)
	p = ae
	goto e
r:
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	ad = *(*float64)(unsafe.Add(a, uint32(d)))
	o = ac
	p = ad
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
func Fn3411(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, d, B, C, D, E, F, G, H, I, e, f, J, K int32
	var h, L, q, i, j, k, r, s, t, l, u, n, N, O, g, P int32
	var v, Q, w, R, S, T, x, U, y, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, o, p float64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B - 4 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
b:
	m.StepsLeft = b - 1
	X = Fn3407(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = b
	return X
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
e:
	if base.F64_ne(o, p) != 0 {
		goto c
	}
	goto d
l:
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
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if P == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Q - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4930(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if T == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	y = U - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4930(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
i:
	if g == 0 {
		goto c
	}
	goto d
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G - 4 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C - 4 {
	case 0:
		goto s
	case 1:
	default:
		goto b
	}
	ab = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	o = ab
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
	ae = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.F64_convert_i32_s(H)
	p = ae
	goto e
r:
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	ad = *(*float64)(unsafe.Add(a, uint32(d)))
	o = ac
	p = ad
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
func Fn3446(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, e, y, i, z, A, c, h, q, B, C, j, D, E, F, G int32
	var H, r, I, k, J, d, l, K, s, L, g, n, N, O, o, t int32
	var P, f, Q, u, R, S, T, U, p, V, v, W, w, X, Y, Z int32
	x = m.G0
	e = x - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if z == 12 {
		goto f
	}
	c = i
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if B == q {
		d = c
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if C == 10 {
		goto h
	}
	k = c
i:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	d = k
c:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if s&65280 == 0 {
		g = d
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
	g = d
d:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + O
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if t&65280 != 0 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	u = Q - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if V == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	w = W - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	m.StepsLeft = b
	return Z + 28
f:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	c = A
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if D != 0 {
		goto m
	}
	r = j + 8
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if I == 0 {
		d = r
		goto c
	}
	k = r
	goto i
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	G = Fn3273(m, c, h, 1, int32(uint32(F)>>31), e+12)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		g = G
		goto d
	}
b:
	m.StepsLeft = b
	return 0
j:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
	goto k
l:
	m.StepsLeft = b - 1
	Fn4646(m, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3448(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, d, A, B, i, C, D, c, g, q, E, F, j, G, H, I int32
	var k, J, K, L, N, r, O, l, P, f, s, t, u, h, n, v int32
	var Q, o, R, e, S, w, T, U, V, W, p, X, x, Y, y, Z int32
	var aa, ab int32
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if C == 12 {
		goto e
	}
	c = i
f:
	g = l0 + A
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if E == q {
		f = c
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F == 10 {
		goto g
	}
	l = c
h:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	f = l
c:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	h = s
	n = u
	v = t
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	if n&65280 != 0 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	w = S - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
a:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if X == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Y - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn4646(m, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return ab + 28
e:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	c = D
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if G != 0 {
		goto m
	}
	r = j + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if O == 0 {
		f = r
		goto c
	}
	l = r
	goto h
m:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	k = Fn3273(m, c, g, 2, int32(uint32(I)>>31), d+12)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(k)+4))
		L = *(*int32)(unsafe.Add(a, uint32(k)+8))
		N = *(*int32)(unsafe.Add(a, uint32(k)))
		h = N
		n = L
		v = K
		goto i
	}
b:
	m.StepsLeft = b
	return 0
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
	goto k
l:
	m.StepsLeft = b - 1
	Fn4646(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3456(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, d, p, q, x, y, g, z, r, e, A, B, j, C, D, E int32
	var F, G, s, H, k, I, c, J, K, i, l, L, t, N, h, n int32
	var O, P, o, u, Q, f, R, v, S, T, U, V int32
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if x == 0 {
		goto e
	}
	g = q
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	e = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if A == r {
		c = e
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if B == 10 {
		goto g
	}
	k = e
h:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	c = k
c:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if J == 10 {
		goto i
	}
	i = g
j:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if t&65280 == 0 {
		h = c
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	h = c
d:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + P
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if u&65280 != 0 {
		goto k
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	v = R - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if T&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
a:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return V + 28
e:
	m.StepsLeft = b - 1
	Fn3270(m, p, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = 12715888
		goto f
	}
b:
	m.StepsLeft = b
	return 0
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if C != 0 {
		goto n
	}
	s = j + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if H == 0 {
		c = s
		goto c
	}
	k = s
	goto h
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.StepsLeft = b - 1
	F = Fn3273(m, e, g, 8, int32(uint32(E)>>31), d+12)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	h = F
	goto d
i:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	i = K + 8
	goto j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
	goto l
m:
	m.StepsLeft = b - 1
	Fn4646(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3503(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn4668(m, g)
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
	Fn4646(m, Z)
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
	Fn3270(m, k, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		e = 12715888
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
	Fn4930(m, c)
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
func Fn3614(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, h, p, q, r, s, t, i, u, c, v, w, j, k, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, e, N int32
	var O, l, P, Q, f, R int32
	var g, S, n float64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v - 3 {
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
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 2
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = K
p:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if N != 0 {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if O != 1 {
		f = e
		goto e
	}
	l = e
q:
	m.StepsLeft = b - 1
	P = Fn3293(m, l0, l)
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
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = 2
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r == 0 {
		goto r
	}
s:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if u == 1 {
		l = i
		goto q
	}
	f = i
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if t != 0 {
		goto d
	}
	goto s
c:
	m.StepsLeft = b
	return 0
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 3
	e = l1 + 28
	goto p
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 0 {
		goto a
	}
	goto b
l:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if H == 0 {
		goto b
	}
	goto a
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	c = F + 8
	goto h
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E != 0 {
		goto a
	}
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if A == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 0 {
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if x != 48 {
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
	Fn4663(m, 18)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	n = S
	goto u
}
func Fn3617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d, h, p, i, q, r, s, t, u, c, v, w, j, k, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, e, N int32
	var O, P, l, Q, R, f int32
	var g, S, n float64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + o
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == 3 {
		goto e
	}
	if uint32(h) <= 3 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = d
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v - 3 {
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
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 2
	e = l1 + 28
o:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if N != 0 {
		goto p
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if P != 1 {
		f = e
		goto d
	}
	l = e
q:
	m.StepsLeft = b - 1
	Q = Fn3293(m, l0, l)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	f = Q
d:
	m.StepsLeft = b
	return f
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if q == 1 {
		l = i
		goto q
	}
	f = i
	goto d
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s != 0 {
		m.StepsLeft = b
		return l1 + 28
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b
		return u + 28
	}
c:
	m.StepsLeft = b
	return 0
a:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 3
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = L
	goto o
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 0 {
		goto a
	}
	goto b
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if H == 0 {
		goto b
	}
	goto a
n:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	c = F + 8
	goto g
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E != 0 {
		goto a
	}
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if A == 17 {
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn4686(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 0 {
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if x != 48 {
		goto a
	}
	goto b
i:
	g = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(g, g) != 0 {
		goto r
	}
	n = g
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
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	n = S
	goto s
p:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return O
}
func Fn3664(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, g, h, t, e, i, k, u, v, w, x, l, y, z, A int32
	var n, o, B, C, f, j, p, D, E, F, q, G, r, s, H, I int32
	var J int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = m.G0
	b = d + -64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t == 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i != 0 {
		goto c
	}
	k = 12714048
d:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	A = *(*int32)(unsafe.Add(a, uint32(h)+104))
	*(*int32)(unsafe.Add(a, uint32(d+-16))) = A
	*(*int32)(unsafe.Add(a, uint32(d+-12))) = z
	if l == x {
		goto e
	}
	n = 8408348
f:
	*(*int32)(unsafe.Add(a, uint32(d+-8))) = n
	*(*int32)(unsafe.Add(a, uint32(d+-4))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if i != 0 {
		goto g
	}
	o = 8762000
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	B = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = c - 1
	Fn4470(m, B, 8582090, d+-32)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
i:
	m.G0 = b - -64
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c
	return J
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j != 0 {
		goto j
	}
	p = 12714048
k:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	G = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if q == G {
		goto l
	}
	r = 8408348
m:
	*(*int32)(unsafe.Add(a, uint32(d+-48))) = r
	*(*int32)(unsafe.Add(a, uint32(d+-44))) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if j != 0 {
		goto n
	}
	s = 8762000
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	H = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = c - 1
	Fn4470(m, H, 8582019, b)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto i
c:
	k = i + 4
	goto d
e:
	n = 8394277
	goto f
g:
	o = 8665129
	goto h
b:
	m.StepsLeft = c
	return 0
j:
	p = j + 4
	goto k
l:
	r = 8394277
	goto m
n:
	s = 8665129
	goto o
}
func Fn3706(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, w, g, i, x, l, y, d, n, o, z, h, A, B, C int32
	var j, D, p, E, q, F, G, e, H, r, I, J, k, K, s, L int32
	var c, N, O, P, Q, R, S, t, T, u, U, V, W int32
	var X, Y int64
	v = m.G0
	f = v - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + w
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if x&1 != 0 {
		goto d
	}
	if i != 10 {
		c = g
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	r = H - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r == 0 {
		goto e
	}
	k = e + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if K == 0 {
		c = k
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
	c = k
a:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	m.StepsLeft = b - 1
	P = Fn4551(m, O, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3260(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if S == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	u = T - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	m.StepsLeft = b
	return W + 28
d:
	if i == 12 {
		goto f
	}
	d = g
	n = i
g:
	if n == 10 {
		goto h
	}
	m.StepsLeft = b - 1
	h = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149698
	X = *(*int64)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = h
i:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if D == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = E - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		c = d
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn4646(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = d
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	d = l
	n = y
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
	goto i
b:
	m.StepsLeft = b
	return 0
e:
	Y = *(*int64)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(f))) = Y
	m.StepsLeft = b - 1
	Fn4974(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = f
	goto a
}
func Fn3894(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, u, d, v, w, g, i, x, y, o, z, e, j, c, A, B int32
	var k, C, D, E, f, F, G, h, H, I, J, K, p, q, L, N int32
	var r, O, P, l, Q, s, R, t, S, T, U int32
	var V int64
	n = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = l0 + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if x == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	o = Fn4671(m, i)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = o
	j = o
g:
	c = l0 + w
	A = *(*int32)(unsafe.Add(a, uint32(g)+20))
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	m.StepsLeft = b - 1
	k = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 5, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if p == 15 {
		goto i
	}
	if p != 0 {
		q = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
a:
	if e == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if L&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	r = N - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	t = R - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return U + 28
f:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	e = n
	j = y
	goto g
b:
	m.StepsLeft = b
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	m.StepsLeft = b - 1
	f = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 5, d, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == f {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if K == 0 {
		q = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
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
	V = *(*int64)(unsafe.Add(a, uint32(h)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	m.StepsLeft = b - 1
	Fn4974(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4037(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, v, c, w, f, n, o, x, y, e, p, q, z, r, g, A int32
	var B, C, D, h, E, F, G, i, d, H, I, j, J, K, L, N int32
	var k, O, s, t, P, Q, R, S, u, T, U int32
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
		goto e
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
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return U + 28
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
f:
	H = *(*int32)(unsafe.Add(a, uint32(g)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+36))
	m.StepsLeft = b - 1
	j = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4029(m, g, i, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	if d == 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if R&64 != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	u = S - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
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
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if F&6 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if A != 6 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	i = B
	d = 0
	goto f
i:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if z != 8 {
		goto c
	}
	r = q + 8
	goto e
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if K == 15 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto m
	}
	t = 0
n:
	m.StepsLeft = b - 1
	Fn3602(m, j, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 1
	goto d
m:
	O = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if O&33554431 != 0 {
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
func Fn4046(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, w, e, x, f, n, o, y, p, g, z, A, B, C, h int32
	var D, E, i, d, F, G, j, H, I, J, k, K, q, r, L, N int32
	var O, P, s, Q, R, l, S, t, T, u, U, V, W int32
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + x
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch n - 8 {
	case 0:
		p = f
		goto d
	case 1:
		goto c
	case 2:
		goto h
	default:
	}
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn3488(m, f, e, l1, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if S == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	u = T - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4646(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return W + 28
f:
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+36))
	m.StepsLeft = b - 1
	j = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, i, 2, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4039(m, g, i, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	if d == 0 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if O&64 != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	s = P - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
j:
	m.StepsLeft = b - 1
	h = Fn4668(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h != 0 {
		i = h
		d = h
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 0
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z != 6 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	i = A
	d = 0
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if y != 8 {
		goto c
	}
	p = o + 8
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if I == 15 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto l
	}
	r = 0
m:
	m.StepsLeft = b - 1
	Fn3604(m, j, r, l1, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
k:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 1
	goto g
l:
	K = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if K&33554431 != 0 {
		goto n
	}
	q = 0
o:
	r = q
	goto m
n:
	q = k
	goto o
}
func Fn4072(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, i, j, k, z, A, e, B, C, D, E, g, F, d, l, n int32
	var G, o, H, I, J, K, f, L, N, p, O, c, P, h, Q, q int32
	var R, r, S, T, U, V, s, W, t, u, X, v, Y, w, x, Z int32
	var aa int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + y
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + j
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if z == 0 {
		goto e
	}
	e = k
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if B != 8 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if D == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	g = Fn4668(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 0 {
		c = 0
		goto b
	}
	d = g
	l = g
i:
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = G & 1
	H = *(*int32)(unsafe.Add(a, uint32(n)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+40))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, l, o, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = J ^ o
	if d == 0 {
		c = f
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		c = f
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	p = N - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		c = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = f
b:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if Q == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	r = R - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn4646(m, S)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if U != 0 {
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if s != 18 {
		goto k
	}
	if c != 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	X = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if X != 1 {
		w = u
		goto d
	}
	x = u
m:
	m.StepsLeft = b - 1
	Z = Fn3293(m, l0, x)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = b
	return Z
e:
	m.StepsLeft = b - 1
	Fn3270(m, j, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		e = 12715888
		goto f
	}
a:
	m.StepsLeft = b
	return 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = C & 1
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	d = 0
	l = E
	goto i
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return V
d:
	m.StepsLeft = b
	return w
n:
	if c == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if Y == 1 {
		x = v
		goto m
	}
	w = v
	goto d
k:
	if s == 34 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto p
	}
	t = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = t
	m.StepsLeft = b
	return l1 + 28
p:
	t = 3
	goto q
l:
	m.StepsLeft = b
	return l1 + 56
o:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4078(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, g, i, j, y, z, e, A, k, B, l, C, D, E, F, h int32
	var G, d, n, o, H, p, I, J, K, L, f, N, O, q, P, c int32
	var Q, R, r, S, s, t, T, u, U, v, w, V, W int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + i
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if y == 0 {
		goto f
	}
	e = j
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch A - 8 {
	case 0:
		l = g
		goto c
	default:
	case 2:
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = F & 1
a:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if Q != 0 {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if r != 18 {
		goto j
	}
	if c != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if T != 1 {
		v = t
		goto d
	}
	w = t
l:
	m.StepsLeft = b - 1
	V = Fn3293(m, l0, w)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	m.StepsLeft = b
	return V
f:
	m.StepsLeft = b - 1
	Fn3270(m, i, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		e = 12715888
		goto g
	}
b:
	m.StepsLeft = b
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = H & 1
	I = *(*int32)(unsafe.Add(a, uint32(o)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+40))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, n, p, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K ^ p
	if d == 0 {
		c = f
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		c = f
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	q = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		c = f
		goto a
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = f
	goto a
m:
	m.StepsLeft = b - 1
	h = Fn4668(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if h == 0 {
		c = 0
		goto a
	}
	d = h
	n = h
	goto e
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = E & 1
	goto a
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C != 6 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	d = 0
	n = D
	goto e
h:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if B != 8 {
		goto n
	}
	l = k + 8
	goto c
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R
d:
	m.StepsLeft = b
	return v
o:
	if c == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if U == 1 {
		w = u
		goto l
	}
	v = u
	goto d
j:
	if r == 34 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto q
	}
	s = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = s
	m.StepsLeft = b
	return l1 + 28
q:
	s = 3
	goto r
k:
	m.StepsLeft = b
	return l1 + 56
p:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4089(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = *(*int32)(unsafe.Add(a, _consts[0]))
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if I != 1 {
		n = k
		goto c
	}
	o = k
q:
	m.StepsLeft = b - 1
	K = Fn3293(m, l0, o)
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
	if y == 17 {
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn4686(m, c)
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
	Fn4663(m, 18)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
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
func Fn4177(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, c, f, T, U, V, d, W, v, X, Y, Z, k, w, aa, x int32
	var y, l, n, z, ab, ac, A, ad, B, ae, e, C, af, ag, o, p int32
	var ah, D, q, E, g, h, ai, F, aj, ak, G, r, H, s, t, al int32
	var I, am, an, i, ao, ap, J, aq, ar, as, at, au, av, aw, K, ax int32
	var ay, L, N, az, O, u, aA, aB, aC, aD, P, j, Q, aE, aF, R int32
	var aG, aH int32
	_ = af
	S = m.G0
	c = S - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch T - 7 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if L == 10 {
		goto m
	}
	O = f
	u = L
n:
	switch u {
	case 0:
		P = 8510066
		goto d
	default:
	case 2:
		goto o
	case 3:
		goto p
	case 8:
		goto q
	}
	m.StepsLeft = b - 1
	aD = Fn667(m, u)
	a = m.M
	b = m.StepsLeft
	j = aD
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	if ay != 0 {
		goto r
	}
	Q = 8411465
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn4472(m, 8497114, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + aF
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 4
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(R))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 32
	m.StepsLeft = b
	return aH + 28
k:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	v = *(*int32)(unsafe.Add(a, uint32(W)+76))
	if v == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	X = m.T0[v].(func(*base.Module, int32, int32) int32)(m, d, c+28)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if Z == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
j:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = V
	goto b
e:
	k = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, _consts[93]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+272))
	if x == k {
		goto t
	}
	y = x + 1
	l = k
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = y - 1
	z = 0
	if n == z {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)+288))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+l)))
	if ac != aa {
		y = n
		l = l + 4
		goto u
	}
v:
	A = base.B2i32(n != z)
w:
	if A == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = ad + 44
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	e = *(*int32)(unsafe.Add(a, uint32(ae)+304))
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if C == 0 {
		goto x
	}
	o = C
y:
	p = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = *(*int32)(unsafe.Add(a, uint32(p+(ah|o)<<2)))
	if D == -1 {
		goto f
	}
	q = D + p
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if E == e {
		s = q
		goto g
	}
	g = q
	h = E
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ai != o) != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F != aj {
		goto h
	}
	m.StepsLeft = b - 1
	ak = Fn10583(m, h+16, e+16, F)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		s = g
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if G == -1 {
		goto f
	}
	r = G + p
	H = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if H != e {
		g = r
		h = H
		goto z
	}
	s = r
g:
	t = s
A:
	if t != 0 {
		goto B
	}
	I = k
C:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = 0
	m.StepsLeft = b - 1
	Fn3205(m, I, d, an, c+8, i, i, i, i)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	J = ap - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J == 0 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ar&-1008 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
i:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if at == 4 {
		goto E
	}
	m.StepsLeft = b - 1
	av = Fn4660(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = av
F:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	m.StepsLeft = b - 1
	Fn4647(m, c+8)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
t:
	A = 0
	goto w
x:
	m.StepsLeft = b - 1
	af = Fn4485(m, e)
	a = m.M
	b = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = ag
	goto y
f:
	t = 0
	goto A
B:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	I = al
	goto C
D:
	m.StepsLeft = b - 1
	Fn4369(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto i
E:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = au
	goto F
m:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	O = N + 8
	u = az
	goto n
d:
	j = P
	goto c
p:
	P = 8535465
	goto d
o:
	j = 8542427
	goto c
q:
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	j = aC + 16
	goto c
r:
	Q = 8530640
	goto s
}
func Fn4224(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, i, j, s, k, t, u, v, w, x, y, z, n, A, o int32
	var B, C, D, e, E, F, f, G, H, g, p, q, I, J, h, d int32
	var K, L, N, O, P, l int32
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k&65280 != 0 {
		goto f
	}
g:
	if k&255 != 11 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	x = Fn3201(m, c, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if z == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	o = A - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, B)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = D
e:
	m.G0 = c + 32
	m.StepsLeft = b
	return l
f:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2147483392
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if E&64 == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	m.StepsLeft = b - 1
	f = Fn403(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if p&6 != 0 {
		goto k
	}
	if p == 1 {
		goto l
	}
	q = l0 + g
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if I != 0 {
		h = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn3270(m, g, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 12715888
b:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	m.StepsLeft = b - 1
	N = Fn244(m, d, 8587030, 10, 0)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto o
	}
p:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = P + 56
	goto e
a:
	m.StepsLeft = b
	return 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	goto i
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = H + 56
	goto e
k:
	h = l0 + g
	goto b
l:
	h = g
	goto b
m:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
	goto n
o:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O | 4
	goto p
}
func Fn4530(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, e, s, l, n, F, t, G, u, H, v, w, I, f, x int32
	var J, K, y, z, L, g, A, N, O, i, B, P, C, Q, d, D int32
	var h, R, j, o, S, T, k, p, U, V, E, q, W int32
	var X int64
	r = *(*int32)(unsafe.Add(a, _consts[94]))
	c = r + l0*12
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l0 != s {
		goto f
	}
	i = e
g:
	if 4294967293 < uint32(i-1) {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	if B == 255 {
		goto c
	}
	P = B - 1
	*(*uint8)(unsafe.Add(a, uint32(i)+10)) = uint8(P)
c:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if C != 255 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(D) < uint32(d) {
		goto j
	}
	h = D
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if R&4 != 0 {
		goto l
	}
	k = d
	p = d*24 + 8
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == h {
		q = h
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+p))))
	if V != 0 {
		E = k
		goto d
	}
	k = k + 1
	p = p + 24
	goto m
a:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b
	return W
f:
	l = s
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 != l {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, _consts[94]))
	z = y + l0*12
	L = *(*int32)(unsafe.Add(a, uint32(z)+8))
	g = L
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 != g {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l0
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	i = O
	goto g
o:
	n = r + l*12
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if l1 != F {
		K = *(*int32)(unsafe.Add(a, uint32(n)+8))
		l = K
		goto n
	}
	if 4294967293 < uint32(e-1) {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if t == 255 {
		goto e
	}
	G = t - 1
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(G)
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if u != 255 {
		goto r
	}
s:
	X = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	v = *(*int32)(unsafe.Add(a, _consts[94]))
	w = v + l0*12
	I = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f = I
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 != f {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l0
	goto a
r:
	H = u + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(H)
	goto s
u:
	x = v + f*12
	J = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = f
	m.StepsLeft = b - 1
	Fn4535(m, f)
	a = m.M
	b = m.StepsLeft
	f = J
	goto t
q:
	A = y + g*12
	N = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	m.StepsLeft = b - 1
	Fn4535(m, g)
	a = m.M
	b = m.StepsLeft
	g = N
	goto p
h:
	Q = C + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(Q)
	goto i
j:
	h = d
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	goto a
d:
	q = E
	goto b
l:
	j = d
	o = d<<4 | 8
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == h {
		q = h
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+o))))
	if T != 0 {
		E = j
		goto d
	}
	j = j + 1
	o = o + 16
	goto v
}
func Fn4536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, J, p, K, L, f, q, N, r, g, s, t, d, h, O int32
	var i, P, j, k, l, u, v, w, n, x, o, y, z, A, Q, R int32
	var S, T, U, V, W, X, Y, B, C, Z, D, E, c, F, aa, G int32
	var ab, ac, e int32
	var ad int64
	_, _, _ = K, Q, U
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		goto g
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p&12 != 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(f+(q|N)<<2)))
	if r == -1 {
		goto a
	}
	g = 0
	s = r + f
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if t == l1 {
		e = g
		goto b
	}
	d = t
	h = s
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(d == 0)|base.B2i32(O != q) != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != P {
		goto d
	}
	j = 0
	if i == j {
		o = j
		goto e
	}
	k = d + 16
	l = l1 + 16
	u = i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v == w {
		goto l
	}
	o = v - w
e:
	if o == 0 {
		e = g
		goto b
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if y == -1 {
		goto a
	}
	z = y + f
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if A != l1 {
		d = A
		h = z
		goto j
	}
	e = g
b:
	m.StepsLeft = b
	return e
g:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	J = Fn4486(m, l1+16, I)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	goto h
c:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if W&64 == 0 {
		goto m
	}
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + C
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z + C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = B * 24
	c = D + E
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = D + (F|aa)<<2
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	e = c
	goto b
a:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(S) < uint32(T) {
		goto c
	}
	m.StepsLeft = b - 1
	U = Fn4540(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	goto c
o:
	m.StepsLeft = b - 1
	Q = Fn4518(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto f
	}
	goto a
i:
	if p&8 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	K = Fn4517(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		goto c
	}
f:
	m.StepsLeft = b
	return 0
l:
	n = 1
	x = u - n
	if x != 0 {
		k = k + n
		l = l + n
		u = x
		goto k
	}
	o = j
	goto e
m:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y & -17
	goto n
}
func Fn4547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, W, X, Y, Z, aa, ab, ac, ad, e, x, ae, k, y int32
	var af, z, l, ag, n, A, ah, B, o, ai, p, C, aj, D, E, ak int32
	var F, g, G, al, H, am, I, J, j, an, q, ao, r, s, t, K int32
	var L, N, u, O, v, ap, aq, ar, as, at, w, P, au, Q, R, av int32
	var aw, S, ax, ay, az, aA, f, h, T, aB, aC, aD, U, aE, aF, aG int32
	var V int32
	_ = as
	c = l1
	i = l2
	d = 5381
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 8 <= uint32(i) {
		goto n
	}
	switch i - 1 {
	case 0:
		goto o
	case 1:
		p = c
		C = d
		goto d
	case 2:
		goto p
	case 3:
		n = c
		A = d
		goto e
	case 4:
		goto q
	case 5:
		k = c
		y = d
		goto f
	case 6:
		goto r
	default:
		F = d
	}
s:
	g = F | -2147483648
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G&12 != 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = H + (am|g)<<2
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto g
	}
	j = J + H
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if an != g {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+20))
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
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if L == N {
		goto w
	}
	v = L - N
h:
	if v == 0 {
		V = j
		goto i
	}
b:
	I = j + 12
	goto u
n:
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
	i = i - x
	d = W + (X+(Y+(Z+(aa+(ab+(ac+(ad+d*e)*e)*e)*e)*e)*e)*e)*e
	goto m
j:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	F = ak + D*33
	goto s
d:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	D = aj + C*33
	E = p + 1
	goto j
k:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	C = ai + B*33
	goto d
e:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	B = ah + A*33
	o = n + 1
	goto k
l:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	A = ag + z*33
	goto e
f:
	af = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	z = af + y*33
	l = k + 1
	goto l
r:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	k = c + 1
	y = ae + d*33
	goto f
o:
	D = d
	E = c
	goto j
p:
	B = d
	o = c
	goto k
q:
	z = d
	l = c
	goto l
i:
	m.StepsLeft = b
	return V
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + P
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = au + P
	Q = 24
	R = l2&-8 + Q
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = aw & 128
	if S != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	az = Fn4978(m, R)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = az
y:
	h = w*Q + av
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S | 22
	T = f + 16
	if l2 != 0 {
		goto z
	}
A:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+T))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC & -17
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = (aD | g) << 2
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(U+aE)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aG+U))) = w * 24
	V = h
	goto i
g:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aq) < uint32(ar) {
		goto c
	}
	m.StepsLeft = b - 1
	as = Fn4540(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
B:
	m.StepsLeft = b - 1
	Fn4522(m, l0)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto g
t:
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
	u = 1
	O = K - u
	if O != 0 {
		s = s + u
		t = t + u
		K = O
		goto v
	}
	v = r
	goto h
x:
	m.StepsLeft = b - 1
	ax = Fn4928(m, R)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	f = ax
	goto y
z:
	base.MemoryCopy(m, T, l1, l2)
	goto A
}
func Fn4603(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, O, P, c, Q, R, S, t, T, u, U, v, w, g, V, W int32
	var h, x, d, X, Y, i, l, Z, y, e, aa, ab, ac, z, ad, A int32
	var ae, B, C, j, af, ag, n, D, ah, ai, aj, E, ak, al, o, am int32
	var an, ao, p, ap, F, aq, ar, as, G, at, H, au, I, J, k, av int32
	var aw, q, K, ax, ay, az, L, aA, aB, r, aC, aD, aE, s, aF, N int32
	var aG int32
	_ = P
	f = 12717112
	O = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[96])) = O
	P = 12717064
	c = int32(uint32(l0) >> 3)
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if Q&4 != 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, _consts[98]))
	U = *(*int32)(unsafe.Add(a, _consts[99]))
	v = u + (U|c)<<2
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == -1 {
		goto b
	}
	g = w + u
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c == V {
		goto l
	}
m:
	v = g + 12
	goto k
a:
	N = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	aG = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aG - N) >> 4
	m.StepsLeft = b
	return
n:
	if h == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	d = x & -4
	switch x&3 - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto a
	}
c:
	goto n
b:
	h = 0
	goto c
j:
	R = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(R) <= uint32(c) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[98]))
	t = S + c<<4
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if T != 0 {
		h = t
		goto c
	}
	goto b
l:
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if W == 0 {
		h = g
		goto c
	}
	goto m
o:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aq&4 != 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = H + (au|c)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == -1 {
		goto d
	}
	k = J + H
	av = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if c == av {
		goto s
	}
t:
	I = k + 12
	goto r
p:
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = Y
	l = X * 24
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if Z == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y&3 != 1 {
		goto e
	}
	e = y & -4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aa&4 != 0 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = A + (ae|c)<<2
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == -1 {
		goto f
	}
	j = C + A
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if c == af {
		goto x
	}
y:
	B = j + 12
	goto w
e:
	F = 24
	i = i + F
	l = l - F
	goto u
z:
	D = *(*int32)(unsafe.Add(a, _consts[96]))
	ah = *(*int32)(unsafe.Add(a, _consts[101]))
	if D == ah {
		goto A
	}
	E = D
B:
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	ak = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 13
	al = *(*int32)(unsafe.Add(a, _consts[96]))
	o = al + 16
	*(*int32)(unsafe.Add(a, _consts[96])) = o
	am = *(*int32)(unsafe.Add(a, _consts[101]))
	if am == o {
		goto C
	}
	p = o
D:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(p))) = e + 48
	ap = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = ap + 16
	goto e
g:
	goto z
f:
	n = 0
	goto g
v:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(ab) <= uint32(c) {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = ac + c<<4
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if ad != 0 {
		n = z
		goto g
	}
	goto f
x:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ag == 0 {
		n = j
		goto g
	}
	goto y
A:
	m.StepsLeft = b - 1
	Fn4643(m, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		aj = *(*int32)(unsafe.Add(a, _consts[96]))
		E = aj
		goto B
	}
h:
	m.StepsLeft = b
	return
C:
	m.StepsLeft = b - 1
	Fn4643(m, f)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, _consts[96]))
	p = ao
	goto D
E:
	K = *(*int32)(unsafe.Add(a, _consts[96]))
	ax = *(*int32)(unsafe.Add(a, _consts[101]))
	if K == ax {
		goto F
	}
	L = K
G:
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	aA = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 13
	aB = *(*int32)(unsafe.Add(a, _consts[96]))
	r = aB + 16
	*(*int32)(unsafe.Add(a, _consts[96])) = r
	aC = *(*int32)(unsafe.Add(a, _consts[101]))
	if aC == r {
		goto H
	}
	s = r
I:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = d + 48
	aF = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = aF + 16
	goto a
i:
	goto E
d:
	q = 0
	goto i
q:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ar) <= uint32(c) {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = as + c<<4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if at != 0 {
		q = G
		goto i
	}
	goto d
s:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aw == 0 {
		q = k
		goto i
	}
	goto t
F:
	m.StepsLeft = b - 1
	Fn4643(m, f)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, _consts[96]))
	L = az
	goto G
H:
	m.StepsLeft = b - 1
	Fn4643(m, f)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, _consts[96]))
	s = aE
	goto I
}
func Fn4679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, x, h, f, i, j, k, d, e, c, l, n, y, o, p, z int32
	var A, B, C, D, E, F, G, g, q int32
	var r, s, t int64
	var u, H, v, I, J, K, L, N, O, P, Q, R float64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	h = w | x<<4&240
	switch h - 68 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	switch h - 84 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		q = -1
	}
h:
	m.StepsLeft = b
	return q
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	q = 0
	goto h
a:
	g = 5
	goto c
f:
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	R = Fn4680(m, Q, base.F64_convert_i32_s(F))
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = R
	goto a
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	P = Fn4680(m, base.F64_convert_i32_s(D), O)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = P
	goto a
g:
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	N = Fn4680(m, K, L)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 <= f {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	J = Fn4680(m, base.F64_convert_i32_s(A), base.F64_convert_i32_s(f))
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	goto a
i:
	if f == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	g = 4
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = 4
	goto c
k:
	j = 1
	k = f
	d = i
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = k
	c = j
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e <= 0 {
		goto n
	}
	if e&1 == 0 {
		goto o
	}
	l = e - 1
	r = base.I64_extend_i32_s(c) * base.I64_extend_i32_s(d)
	n = base.I32_wrap_i64(r)
	if base.I32_wrap_i64(int64(uint64(r)>>32)) == n>>31 {
		e = l
		c = n
		goto m
	}
	u = base.F64_convert_i32_s(d)
	m.StepsLeft = b - 1
	H = Fn4680(m, u, base.F64_convert_i32_u(l))
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_mul(u, base.F64_convert_i32_s(c)), H)
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	g = 4
	goto c
p:
	v = base.F64_convert_i32_s(d)
	m.StepsLeft = b - 1
	I = Fn4680(m, base.F64_mul(v, v), base.F64_convert_i32_u(o))
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(I, base.F64_convert_i32_s(c))
	goto a
o:
	o = int32(uint32(e) >> 1)
	s = base.I64_extend_i32_s(d)
	t = s * s
	p = base.I32_wrap_i64(t)
	if base.I32_wrap_i64(int64(uint64(t)>>32)) == p>>31 {
		j = c
		k = o
		d = p
		goto l
	}
	goto p
b:
	m.StepsLeft = b
	return 0
}
func Fn4885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, x, c, p, f, y, q, z, A, s, B, C, i, D, E, F int32
	var G, e, H, j, g, t, I, J, u, K, L, N, O, P, Q, R int32
	var S, k, T, l, U, V, W, X, Y, Z, d, aa, n, h, v, ab int32
	var ac, w, ad, ae, af, ag, ah, ai, r, aj int32
	o = 0
	x = m.G0
	c = x - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if y != 256 {
		i = o
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if z != 64 {
		i = o
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if A != 6 {
		i = o
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+8))
	B = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if B != 7 {
		i = o
		goto e
	}
	m.StepsLeft = b - 1
	C = Fn10583(m, s+16, 8626981, 7)
	a = m.M
	b = m.StepsLeft
	i = base.B2i32(C == 0)
e:
	if i != 0 {
		goto i
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	Q = Fn4894(m, P)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	k = Fn4883(m, c+24, f, l2, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if l2 == 1 {
		goto l
	}
	switch l - 84 {
	case 0, 3:
		goto f
	case 1, 2:
		goto b
	default:
	}
	switch l - 93 {
	case 0, 3:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	Fn4846(m, c+24, f, l2)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if p == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4814(m, c, p)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
n:
	m.StepsLeft = b - 1
	d = Fn4889(m, l0, 81, c+24, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if n == 173 {
		goto o
	}
	h = 3
p:
	switch l2 - 1 {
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
	default:
	}
	v = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
c:
	if l3 != 0 {
		goto v
	}
w:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 1 {
		r = d
		goto g
	}
	m.StepsLeft = b - 1
	Fn4893(m, d, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	r = d
g:
	m.G0 = c + 48
	m.StepsLeft = b
	return r
x:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8626963, 0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if p == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn4814(m, c, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E != 1 {
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if F == 6 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn4664(m, c+8)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	e = Fn4889(m, l0, 80, c, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if j == 173 {
		goto y
	}
	g = 3
z:
	switch l2 - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	default:
	}
	t = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(t)
d:
	r = e
	goto g
a:
	m.StepsLeft = b
	return 0
y:
	g = 1
	goto z
E:
	O = g*5 + j
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(O)
	goto d
D:
	N = g<<2 + j
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(N)
	goto d
C:
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	L = K + g*3
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(L)
	goto d
B:
	J = g<<1 + j
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(J)
	goto d
A:
	I = g + j
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(I)
	goto d
j:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	S = R | 32768
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(S)
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 2
	goto b
l:
	switch l - 84 {
	case 0, 3, 9:
		goto f
	case 1:
		goto F
	case 2, 4, 5, 6, 7, 8:
		goto b
	default:
	}
	if l == 96 {
		goto f
	}
	if l != 174 {
		goto b
	}
F:
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U | 2
	goto b
m:
	switch l2 {
	case 0, 3:
		goto G
	default:
	case 5:
		goto H
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Y)
	goto n
H:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8523417, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8529462, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h = 1
	goto p
u:
	ag = h*5 + n
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ag)
	goto c
t:
	af = h<<2 + n
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(af)
	goto c
s:
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	ae = ad + h*3
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ae)
	goto c
r:
	ac = h<<1 + n
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ac)
	goto c
q:
	ab = h + n
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ab)
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	goto w
}
func Fn4900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, A, o, B, p, C, c, D, E, d, q, F, l, r, G int32
	var s, f, g, H, t, u, k, I, h, J, K, L, N, v, w, i int32
	var j, O, x, P, Q, R, y, z int32
	_, _ = L, Q
	n = 0
	m.StepsLeft = b - 1
	e = Fn4776(m, l0, 99, n, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	switch l3 {
	case 0, 3:
		goto b
	default:
	}
c:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+26)) = uint8(B)
	if l2 != 0 {
		goto d
	}
	p = 0
e:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	m.StepsLeft = b - 1
	D = Fn4811(m, c+12)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = d + 16
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	l = Fn10584(m, q, 92, F)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto f
	}
g:
	if l != 0 {
		goto h
	}
	v = d + 16
	w = d + 12
i:
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	j = Fn4978(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	x = j + 16
	if i != 0 {
		goto j
	}
k:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	m.StepsLeft = b - 1
	Q = Fn4811(m, c+8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	y = *(*int32)(unsafe.Add(a, _consts[102]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+56))
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = z + 4
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	o = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	goto c
d:
	p = 2048
	goto e
f:
	r = l + 1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = r
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + G - r
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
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
	t = 16
	u = d + t
	k = g + t
	if f != 0 {
		goto m
	}
n:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(k+f))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = k
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h) < uint32(k+(s+(u^-1))) {
		goto p
	}
	m.StepsLeft = b - 1
	L = Fn4811(m, c+8)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l2 != 0 {
		v = s
		w = c
		goto i
	}
	goto l
m:
	base.MemoryCopy(m, k, u, f)
	goto n
p:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[60]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(K)
	h = h + 1
	goto o
j:
	base.MemoryCopy(m, x, v, i)
	goto k
}
func Fn4903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, n, i, j, A, l, o, p, B, c, C, q, d, e, D int32
	var r, E, F, f, g, G, s, H, h, I, J, K, L, N, O, P int32
	var t, u, Q, k, R, S, T, U, V, v, w, x, W, X, Y, Z int32
	_, _ = W, Y
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y != 1 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if z != 6 {
		goto b
	}
	n = l1 + 8
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	j = i + 16
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = A
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto f
	}
	o = l - 1
	p = o + j
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if B != 58 {
		l = o
		goto e
	}
	c = p
g:
	if uint32(c) <= uint32(j) {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	if C != 58 {
		goto c
	}
	q = c - j
	d = q - 1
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
	r = e + 16
	if d != 0 {
		goto h
	}
i:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+r))) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = F + (q ^ -1)
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	s = g + 16
	if f != 0 {
		goto j
	}
k:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(f+s))) = uint8(H)
	m.StepsLeft = b - 1
	h = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 369
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(J)
	m.StepsLeft = b - 1
	K = Fn4862(m, e)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+26)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	m.StepsLeft = b - 1
	O = Fn4862(m, g)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	t = *(*int32)(unsafe.Add(a, _consts[102]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = u + 8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	m.StepsLeft = b - 1
	Fn4647(m, n)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Y = Fn4908(m, l0, l2, 0, l3, l4)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	x = 0
	m.StepsLeft = b - 1
	W = Fn4776(m, x, 128, x, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
c:
	m.StepsLeft = b - 1
	k = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+26)) = uint8(S)
	T = 59
	*(*uint8)(unsafe.Add(a, uint32(k)+24)) = uint8(T)
	m.StepsLeft = b - 1
	U = Fn4862(m, i)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = U
	v = *(*int32)(unsafe.Add(a, _consts[102]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = w + 4
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	goto d
f:
	c = 0
	goto g
a:
	m.StepsLeft = b
	return
h:
	base.MemoryCopy(m, r, j, d)
	goto i
j:
	base.MemoryCopy(m, s, c+1, f)
	goto k
}
func Fn5037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var C, c, l, t, u, f, D, E, v, F, j, G, n, H, g, I int32
	var J, K, L, N, O, e, h, w, x, y, P, Q, R, o, S, z int32
	var T, A, k, i, B, p, q, U, r, s, d int32
	_ = G
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	l = 1
	if l0 == 0 {
		d = l
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = t
	if l1 == t {
		d = l
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = u
	m.StepsLeft = a - 1
	f = Fn10568(m, c+11, 1, l1, u)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f <= 0 {
		goto f
	}
	j = 64000
	G = base.B2i32(uint32(f) < uint32(j))
	if uint32(f) < uint32(j) {
		goto g
	}
	n = j
h:
	H = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	g = m.T0[H].(func(*base.Module, int32) int32)(m, n)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	K = Fn10568(m, g, n, l1, J)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 0 <= K {
		goto j
	}
	N = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[N].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = l
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
c:
	*(*int32)(unsafe.Add(b, uint32(l0))) = r
	d = s
	goto b
d:
	i = A
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*int8)(unsafe.Add(b, uint32(i+k-1))))
	if 0 <= B {
		goto l
	}
	p = i - 1
	if uint32(i) < 2 {
		q = p
		goto e
	}
	if uint32(B) < 4294967232 {
		i = p
		goto k
	}
	q = p
e:
	U = 0
	*(*uint8)(unsafe.Add(b, uint32(q+k))) = uint8(U)
	r = k
	s = 1
	goto c
j:
	if uint32(f) < uint32(j) {
		r = g
		s = 0
		goto c
	}
	A = 63999
	k = g
	goto d
m:
	e = 32
	h = v
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = w
	x = e - 1
	m.StepsLeft = a - 1
	y = Fn10568(m, h, e, l1, w)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if base.B2i32(0 <= y)&base.B2i32(y < x) != 0 {
		r = h
		s = 0
		goto c
	}
	if 64000 <= uint32(e) {
		A = x
		k = h
		goto d
	}
	Q = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[Q].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 32000 < uint32(e) {
		goto o
	}
	o = e << 1
p:
	S = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	z = m.T0[S].(func(*base.Module, int32) int32)(m, o)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if z != 0 {
		e = o
		h = z
		goto n
	}
	d = -1
	goto b
a:
	m.StepsLeft = a
	return 0
f:
	E = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	v = m.T0[E].(func(*base.Module, int32) int32)(m, 32)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if v != 0 {
		goto m
	}
	d = -1
	goto b
g:
	n = f + 1
	goto h
i:
	d = -1
	goto b
o:
	o = 64000
	goto p
l:
	q = i
	goto e
}
func Fn5083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, q, f, r, c, s, i, t, u, v, w, k, j, n, x, h int32
	var y, z, o, A, B, l, p, C, D, E, F, G, H, I, J, K int32
	var L, g int32
	var d int64
	_ = C
	e = 0
	q = m.G0
	f = q - 224
	m.G0 = f
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		g = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	c = m.T0[r].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	if l3 != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	v = Fn5022(m, 8686645)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = v
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	p = f + 16
	m.StepsLeft = b - 1
	C = Fn10564(m, p, 199, 8455695, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+215)) = uint8(E)
	m.StepsLeft = b - 1
	F = Fn5022(m, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	m.StepsLeft = b - 1
	H = Fn5080(m, l0, l1, l2, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = K + 1
	if l2 != 0 {
		g = l2
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = L
b:
	m.G0 = f + 224
	m.StepsLeft = b
	return g
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	i = 0
	m.StepsLeft = b - 1
	Fn5484(m, i, i, i, 14, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = e
	goto b
h:
	m.StepsLeft = b - 1
	k = Fn10596(m, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j = Fn10596(m, 8686645)
	a = m.M
	b = m.StepsLeft
	n = k + j
	x = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	h = m.T0[x].(func(*base.Module, int32) int32)(m, n+2)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	if j != 0 {
		goto j
	}
k:
	o = h + j
	A = 124
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(A)
	if k != 0 {
		goto l
	}
m:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(h+n+1))) = uint8(B)
	l = h
	goto f
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if u != 0 {
		goto h
	}
	goto e
i:
	m.StepsLeft = b - 1
	Fn5066(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = e
	goto b
j:
	base.MemoryCopy(m, h, int32(8686645), j)
	goto k
l:
	base.MemoryCopy(m, o+1, l3, k)
	goto m
g:
	m.StepsLeft = b - 1
	Fn5066(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = e
	goto b
}
func Fn5167(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	b := m.M
	var u, r, C, D, l, s, e, c, n, f, E, v, o, w, h, x int32
	var F, G, y, t, g, i, p, z, H, I, j, k, q, A, d, J int32
	var B, K int32
	u = 0
	if l0 == u {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if r != 0 {
		goto g
	}
h:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a
	return
g:
	if r == 47 {
		goto i
	}
	l = l0
	s = r
j:
	if s == 0 {
		d = l
		goto a
	}
	e = l
	c = l
	n = s
	f = u
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch n - 46 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
d:
	t = f + 1
m:
	g = e
	i = c + 1
	p = n
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p != 0 {
		goto o
	}
	j = g
	k = i - 1
	q = t
b:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if A != 0 {
		e = j
		c = k
		n = A
		f = q
		goto c
	}
	d = j
a:
	if base.B2i32(l1 == 0)|base.B2i32(uint32(l0) < uint32(d)) != 0 {
		goto p
	}
	J = 46
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(J)
	B = d + 1
q:
	K = 0
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(K)
	goto h
i:
	C = 47
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	l = l0 + 1
	s = D
	goto j
k:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	switch v - 46 {
	case 0:
		goto r
	case 1:
		y = 2
		goto e
	default:
	}
	if v == 0 {
		d = e
		goto a
	}
	goto d
l:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	c = c + 1
	n = E
	goto c
e:
	j = e
	k = c + y
	q = f
	goto b
r:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if o != 0 {
		goto s
	}
	w = 0
t:
	if w != 0 {
		goto d
	}
	if 0 < f {
		goto u
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if G != 47 {
		t = f
		goto m
	}
	if o == 0 {
		d = e
		goto a
	}
	y = 3
	goto e
s:
	w = base.B2i32(o != 47)
	goto t
u:
	h = e - 2
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = h + 1
	if uint32(l0) < uint32(x) {
		goto w
	}
x:
	if o == 0 {
		goto y
	}
	j = x
	k = c + 3
	q = f - 1
	goto b
w:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if F != 47 {
		h = h - 1
		goto v
	}
	goto x
y:
	d = h + 1
	goto a
z:
	I = 47
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(I)
	j = g + 1
	k = i
	q = t
	goto b
o:
	if p == 47 {
		goto z
	}
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(p)
	z = 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	g = g + z
	i = i + z
	p = H
	goto n
p:
	B = d
	goto q
}
func Fn5273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, A, g, B, k, h, C, D, l, E, F, r, s, G, d, n int32
	var c, H, o, t, f, p, I, J, K, L, u, N, q, O, P, Q int32
	var R, S, v, T, w, x, U, y, V, W, z, i, j, X, Y int32
	var Z int64
	_, _ = P, V
	e = 0
	A = m.G0
	g = A - 16
	m.G0 = g
	m.StepsLeft = a - 1
	Fn6010(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	if l0 == k {
		i = k
		j = e
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn5163(m, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	d = l0
	n = e
h:
	m.StepsLeft = a - 1
	c = Fn5266(m, l1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	z = e
j:
	i = n
	j = z
c:
	X = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[X].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = g + 16
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
g:
	D = *(*int32)(unsafe.Add(b, uint32(h)))
	if D != 0 {
		r = l0
		s = e
		goto e
	}
	m.StepsLeft = a - 1
	l = Fn5160(m, l0, 0)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		r = l
		s = l
		goto e
	}
	m.StepsLeft = a - 1
	Fn5152(m, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = k
	j = e
	goto c
e:
	m.StepsLeft = a - 1
	Fn5152(m, h)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = r
	n = s
	goto h
i:
	o = *(*int32)(unsafe.Add(b, _consts[105]))
	if o <= 0 {
		goto d
	}
	t = o + 1
	f = o<<4 + 12717632
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	if p == 2876 {
		goto l
	}
	if p == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Q = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(b, uint32(f+4)))
	m.StepsLeft = a - 1
	v = m.T0[S].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	if v == 0 {
		goto b
	}
	Z = *(*int64)(unsafe.Add(b, uint32(f+8)))
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = Z
d:
	U = *(*int32)(unsafe.Add(b, uint32(c)))
	if U != 0 {
		goto m
	}
	y = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = y
	m.StepsLeft = a - 1
	V = Fn5267(m, c)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = y
	goto j
b:
	w = 1
	x = t - w
	if uint32(w) < uint32(x) {
		t = x
		f = f - 16
		goto k
	}
	goto d
l:
	I = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if I != 45 {
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if J != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[45])) = 52
	goto b
n:
	N = *(*int32)(unsafe.Add(b, _consts[103]))
	m.StepsLeft = a - 1
	q = m.T0[N].(func(*base.Module, int32) int32)(m, 4)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 2874
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 2877
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	*(*int32)(unsafe.Add(b, uint32(q))) = u
	goto d
f:
	m.StepsLeft = a - 1
	K = Fn5271(m, d, 1, g+12)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(g)+12))
	goto n
o:
	m.StepsLeft = a - 1
	P = Fn10426(m, u)
	b = m.M
	a = m.StepsLeft
	goto b
m:
	i = n
	j = c
	goto c
}
func Fn5339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bz, d, B, an, ao, bA, f, ap, aq, ar, as, F, at, G, bB, bC int32
	var H, u, I, au, av, aw, ax, bD, J, g, K, ay, az, h, bE, aA int32
	var aB, bF, i, aC, aD, aE, aF, L, aG, N, bG, bH, O, v, P, aH int32
	var aI, aJ, aK, bI, Q, j, D, bJ, aL, aM, bK, k, aN, aO, aP, aQ int32
	var R, aR, S, bL, bM, T, w, U, aS, aT, aU, aV, bN, V, s, bO int32
	var C, e, bP, aW, aX, aY, A, aZ, bQ, l, a0, a1, a2, a3, W, a4 int32
	var X, bR, bS, Y, x, Z, a5, a6, a7, a8, bT, aa, n, ab, a9, o int32
	var ba, bb, bc, bd, bU, p, be, bf, bg, bh, ac, bi, ad, bV, bW, ae int32
	var y, af, bj, bk, bl, bm, bX, ag, q, bn, bY, E, bZ, bo, ah, bp int32
	var b0, r, bq, br, bs, bt, ai, bu, aj, b1, b2, ak, z, al, bv, bw int32
	var bx, by, b3, am, t, b4, c int32
	if l0 != 0 {
		goto n
	}
	d = 0
o:
	switch l1 - 2 {
	case 0, 1, 3, 8:
		goto p
	case 2, 4:
		goto q
	case 5:
		goto r
	case 6, 7:
		goto s
	default:
		c = 1
	}
a:
	m.StepsLeft = a
	return c
n:
	bz = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	d = bz & 4
	goto o
t:
	m.StepsLeft = a
	return base.B2i32(a9 == 0)
r:
	E = 0
	if l2 == E {
		c = E
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if bZ == 0 {
		c = E
		goto a
	}
	bo = -1
	ah = d | 2
	bp = 0
	b0 = m.G0
	r = b0 - 16
	m.G0 = r
	bq = (bp - ah&1) & 58
	br = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	if br < bp {
		goto u
	}
	bt = br & 255
	if bq == bt {
		t = l2
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(r)+12)) = 1
	ai = bt
v:
	bu = 2
	aj = int32(uint32(ah)>>(uint(bu)%32)) & 1
	if ah&bu != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	b2 = Fn6069(m, ai, aj)
	b = m.M
	a = m.StepsLeft
	if b2 == 0 {
		t = l2
		goto b
	}
x:
	ak = *(*int32)(unsafe.Add(b, uint32(r)+12))
	if uint32(bo) < uint32(ak) {
		goto h
	}
	z = l2 + ak
	al = bo - ak
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bv = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	if 0 <= bv {
		goto z
	}
	*(*int32)(unsafe.Add(b, uint32(r)+12)) = 4
	m.StepsLeft = a - 1
	bx = Fn5039(m, z, r+12)
	b = m.M
	a = m.StepsLeft
	if bx < 0 {
		t = z
		goto b
	}
	by = bx
A:
	m.StepsLeft = a - 1
	b3 = Fn6068(m, by, aj)
	b = m.M
	a = m.StepsLeft
	if b3 == 0 {
		t = z
		goto b
	}
	am = *(*int32)(unsafe.Add(b, uint32(r)+12))
	if uint32(al) < uint32(am) {
		goto h
	}
	z = z + am
	al = al - am
	goto y
s:
	C = 0
	if l2 == C {
		c = C
		goto a
	}
	e = l2
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	aW = bP - 9
	aX = 0
	if base.B2i32(23 < uint32(aW))|base.B2i32(int32(1)<<(uint(aW)%32)&8388627 == aX) == aX {
		goto C
	}
	aY = -1
	A = d | 2
	aZ = 0
	bQ = m.G0
	l = bQ - 16
	m.G0 = l
	a0 = (aZ - A&1) & 58
	a1 = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if a1 < aZ {
		goto D
	}
	a3 = a1 & 255
	if a0 == a3 {
		n = e
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l)+12)) = 1
	W = a3
E:
	a4 = 2
	X = int32(uint32(A)>>(uint(a4)%32)) & 1
	if A&a4 != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	bS = Fn6069(m, W, X)
	b = m.M
	a = m.StepsLeft
	if bS == 0 {
		n = e
		goto c
	}
G:
	Y = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if uint32(aY) < uint32(Y) {
		goto i
	}
	x = e + Y
	Z = aY - Y
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*int8)(unsafe.Add(b, uint32(x))))
	if 0 <= a5 {
		goto I
	}
	*(*int32)(unsafe.Add(b, uint32(l)+12)) = 4
	m.StepsLeft = a - 1
	a7 = Fn5039(m, x, l+12)
	b = m.M
	a = m.StepsLeft
	if a7 < 0 {
		n = x
		goto c
	}
	a8 = a7
J:
	m.StepsLeft = a - 1
	bT = Fn6068(m, a8, X)
	b = m.M
	a = m.StepsLeft
	if bT == 0 {
		n = x
		goto c
	}
	aa = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if uint32(Z) < uint32(aa) {
		goto i
	}
	x = x + aa
	Z = Z - aa
	goto H
p:
	D = 0
	if l2 == D {
		c = D
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if bJ == 0 {
		c = D
		goto a
	}
	aL = -1
	aM = 0
	bK = m.G0
	k = bK - 16
	m.G0 = k
	aN = (aM - d&1) & 58
	aO = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	if aO < aM {
		goto K
	}
	aQ = aO & 255
	if aN == aQ {
		s = l2
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = 1
	R = aQ
L:
	aR = 2
	S = int32(uint32(d)>>(uint(aR)%32)) & 1
	if d&aR != 0 {
		goto M
	}
	m.StepsLeft = a - 1
	bM = Fn6069(m, R, S)
	b = m.M
	a = m.StepsLeft
	if bM == 0 {
		s = l2
		goto d
	}
N:
	T = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if uint32(aL) < uint32(T) {
		goto j
	}
	w = l2 + T
	U = aL - T
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = int32(*(*int8)(unsafe.Add(b, uint32(w))))
	if 0 <= aS {
		goto P
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = 4
	m.StepsLeft = a - 1
	aU = Fn5039(m, w, k+12)
	b = m.M
	a = m.StepsLeft
	if aU < 0 {
		s = w
		goto d
	}
	aV = aU
Q:
	m.StepsLeft = a - 1
	bN = Fn6068(m, aV, S)
	b = m.M
	a = m.StepsLeft
	if bN == 0 {
		s = w
		goto d
	}
	V = *(*int32)(unsafe.Add(b, uint32(k)+12))
	if uint32(U) < uint32(V) {
		goto j
	}
	w = w + V
	U = U - V
	goto O
q:
	B = 0
	if l2 == B {
		c = B
		goto a
	}
	an = -1
	ao = 0
	bA = m.G0
	f = bA - 16
	m.G0 = f
	ap = (ao - d&1) & 58
	aq = int32(*(*int8)(unsafe.Add(b, uint32(l2))))
	if aq < ao {
		goto R
	}
	as = aq & 255
	if ap == as {
		g = l2
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = 1
	F = as
S:
	at = 2
	G = int32(uint32(d)>>(uint(at)%32)) & 1
	if d&at != 0 {
		goto T
	}
	m.StepsLeft = a - 1
	bC = Fn6069(m, F, G)
	b = m.M
	a = m.StepsLeft
	if bC == 0 {
		g = l2
		goto e
	}
U:
	H = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if uint32(an) < uint32(H) {
		goto k
	}
	u = l2 + H
	I = an - H
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = int32(*(*int8)(unsafe.Add(b, uint32(u))))
	if 0 <= au {
		goto W
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = 4
	m.StepsLeft = a - 1
	aw = Fn5039(m, u, f+12)
	b = m.M
	a = m.StepsLeft
	if aw < 0 {
		g = u
		goto e
	}
	ax = aw
X:
	m.StepsLeft = a - 1
	bD = Fn6068(m, ax, G)
	b = m.M
	a = m.StepsLeft
	if bD == 0 {
		g = u
		goto e
	}
	J = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if uint32(I) < uint32(J) {
		goto k
	}
	u = u + J
	I = I - J
	goto V
Y:
	if base.B2i32(g == 0)|base.B2i32(g == l2) != 0 {
		c = B
		goto a
	}
	K = g
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if ay == 32 {
		goto aa
	}
	m.StepsLeft = a
	return base.B2i32(ay == 0)
e:
	m.G0 = f + 16
	goto Y
R:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = 4
	m.StepsLeft = a - 1
	ar = Fn5039(m, l2, f+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= ar {
		F = ar
		goto S
	}
	g = l2
	goto e
T:
	m.StepsLeft = a - 1
	bB = Fn6068(m, F, G)
	b = m.M
	a = m.StepsLeft
	if bB != 0 {
		goto U
	}
	g = l2
	goto e
k:
	g = 0
	goto e
W:
	av = au & 255
	if ap == av {
		g = u
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = 1
	ax = av
	goto X
aa:
	az = K
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = az + 1
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if bE == 32 {
		az = h
		goto ab
	}
	aA = -1
	aB = 0
	bF = m.G0
	i = bF - 16
	m.G0 = i
	aC = (aB - d&1) & 58
	aD = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	if aD < aB {
		goto ac
	}
	aF = aD & 255
	if aC == aF {
		j = h
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = 1
	L = aF
ad:
	aG = 2
	N = int32(uint32(d)>>(uint(aG)%32)) & 1
	if d&aG != 0 {
		goto ae
	}
	m.StepsLeft = a - 1
	bH = Fn6069(m, L, N)
	b = m.M
	a = m.StepsLeft
	if bH == 0 {
		j = h
		goto f
	}
af:
	O = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if uint32(aA) < uint32(O) {
		goto l
	}
	v = h + O
	P = aA - O
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*int8)(unsafe.Add(b, uint32(v))))
	if 0 <= aH {
		goto ah
	}
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = 4
	m.StepsLeft = a - 1
	aJ = Fn5039(m, v, i+12)
	b = m.M
	a = m.StepsLeft
	if aJ < 0 {
		j = v
		goto f
	}
	aK = aJ
ai:
	m.StepsLeft = a - 1
	bI = Fn6068(m, aK, N)
	b = m.M
	a = m.StepsLeft
	if bI == 0 {
		j = v
		goto f
	}
	Q = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if uint32(P) < uint32(Q) {
		goto l
	}
	v = v + Q
	P = P - Q
	goto ag
aj:
	if j == 0 {
		c = B
		goto a
	}
	if j != h {
		K = j
		goto Z
	}
	c = B
	goto a
f:
	m.G0 = i + 16
	goto aj
ac:
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = 4
	m.StepsLeft = a - 1
	aE = Fn5039(m, h, i+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= aE {
		L = aE
		goto ad
	}
	j = h
	goto f
ae:
	m.StepsLeft = a - 1
	bG = Fn6068(m, L, N)
	b = m.M
	a = m.StepsLeft
	if bG != 0 {
		goto af
	}
	j = h
	goto f
l:
	j = 0
	goto f
ah:
	aI = aH & 255
	if aC == aI {
		j = v
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = 1
	aK = aI
	goto ai
ak:
	if s == 0 {
		c = D
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	m.StepsLeft = a
	return base.B2i32(bO == 0)
d:
	m.G0 = k + 16
	goto ak
K:
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = 4
	m.StepsLeft = a - 1
	aP = Fn5039(m, l2, k+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= aP {
		R = aP
		goto L
	}
	s = l2
	goto d
M:
	m.StepsLeft = a - 1
	bL = Fn6068(m, R, S)
	b = m.M
	a = m.StepsLeft
	if bL != 0 {
		goto N
	}
	s = l2
	goto d
j:
	s = 0
	goto d
P:
	aT = aS & 255
	if aN == aT {
		s = w
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = 1
	aV = aT
	goto Q
C:
	e = e + 1
	goto B
al:
	if base.B2i32(n == 0)|base.B2i32(n == e) != 0 {
		c = C
		goto a
	}
	ab = n
am:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	if a9 != 32 {
		goto t
	}
	o = ab
	ba = 32
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = ba & 255
	if bb != 32 {
		goto ao
	}
	bn = o + 1
	bY = int32(*(*uint8)(unsafe.Add(b, uint32(bn))))
	o = bn
	ba = bY
	goto an
c:
	m.G0 = l + 16
	goto al
D:
	*(*int32)(unsafe.Add(b, uint32(l)+12)) = 4
	m.StepsLeft = a - 1
	a2 = Fn5039(m, e, l+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= a2 {
		W = a2
		goto E
	}
	n = e
	goto c
F:
	m.StepsLeft = a - 1
	bR = Fn6068(m, W, X)
	b = m.M
	a = m.StepsLeft
	if bR != 0 {
		goto G
	}
	n = e
	goto c
i:
	n = 0
	goto c
I:
	a6 = a5 & 255
	if a0 == a6 {
		n = x
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l)+12)) = 1
	a8 = a6
	goto J
ao:
	if bb == 0 {
		c = 1
		goto a
	}
	bc = -1
	bd = 0
	bU = m.G0
	p = bU - 16
	m.G0 = p
	be = (bd - A&1) & 58
	bf = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	if bf < bd {
		goto ap
	}
	bh = bf & 255
	if be == bh {
		q = o
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(p)+12)) = 1
	ac = bh
aq:
	bi = 2
	ad = int32(uint32(A)>>(uint(bi)%32)) & 1
	if A&bi != 0 {
		goto ar
	}
	m.StepsLeft = a - 1
	bW = Fn6069(m, ac, ad)
	b = m.M
	a = m.StepsLeft
	if bW == 0 {
		q = o
		goto g
	}
as:
	ae = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if uint32(bc) < uint32(ae) {
		goto m
	}
	y = o + ae
	af = bc - ae
at:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = int32(*(*int8)(unsafe.Add(b, uint32(y))))
	if 0 <= bj {
		goto au
	}
	*(*int32)(unsafe.Add(b, uint32(p)+12)) = 4
	m.StepsLeft = a - 1
	bl = Fn5039(m, y, p+12)
	b = m.M
	a = m.StepsLeft
	if bl < 0 {
		q = y
		goto g
	}
	bm = bl
av:
	m.StepsLeft = a - 1
	bX = Fn6068(m, bm, ad)
	b = m.M
	a = m.StepsLeft
	if bX == 0 {
		q = y
		goto g
	}
	ag = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if uint32(af) < uint32(ag) {
		goto m
	}
	y = y + ag
	af = af - ag
	goto at
aw:
	if q == 0 {
		c = C
		goto a
	}
	if o != q {
		ab = q
		goto am
	}
	c = C
	goto a
g:
	m.G0 = p + 16
	goto aw
ap:
	*(*int32)(unsafe.Add(b, uint32(p)+12)) = 4
	m.StepsLeft = a - 1
	bg = Fn5039(m, o, p+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= bg {
		ac = bg
		goto aq
	}
	q = o
	goto g
ar:
	m.StepsLeft = a - 1
	bV = Fn6068(m, ac, ad)
	b = m.M
	a = m.StepsLeft
	if bV != 0 {
		goto as
	}
	q = o
	goto g
m:
	q = 0
	goto g
au:
	bk = bj & 255
	if be == bk {
		q = y
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(p)+12)) = 1
	bm = bk
	goto av
ax:
	if t == 0 {
		c = E
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a
	return base.B2i32(b4 == 0)
b:
	m.G0 = r + 16
	goto ax
u:
	*(*int32)(unsafe.Add(b, uint32(r)+12)) = 4
	m.StepsLeft = a - 1
	bs = Fn5039(m, l2, r+12)
	b = m.M
	a = m.StepsLeft
	if 0 <= bs {
		ai = bs
		goto v
	}
	t = l2
	goto b
w:
	m.StepsLeft = a - 1
	b1 = Fn6068(m, ai, aj)
	b = m.M
	a = m.StepsLeft
	if b1 != 0 {
		goto x
	}
	t = l2
	goto b
h:
	t = 0
	goto b
z:
	bw = bv & 255
	if bq == bw {
		t = z
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(r)+12)) = 1
	by = bw
	goto A
}
func Fn5342(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, A, c, B, k, f, h, l, n, C, e, D, o, E, F, G int32
	var g, p, H, I, J, K, L, i, q, r, s, N, t, u, O, v int32
	var w, P, x, y, Q, z, R int32
	var d, S int64
	j = 0
	A = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	c = m.T0[A].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	z = 0
f:
	m.StepsLeft = b
	return z
b:
	m.StepsLeft = b - 1
	Fn5340(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16
	S = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = S
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k != 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if r != 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t != 0 {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != 0 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x != 0 {
		goto o
	}
c:
	z = c
	goto f
g:
	f = j
	h = k
	l = j
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	e = m.T0[C].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e != 0 {
		goto q
	}
r:
	if f != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i
	goto h
d:
	if f != 0 {
		goto v
	}
	i = e
w:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if q != 0 {
		f = i
		h = q
		l = e
		goto p
	}
	goto u
q:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	if n == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn5022(m, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	if o != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto r
s:
	g = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto x
	}
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	i = f
	goto w
i:
	m.StepsLeft = b - 1
	s = Fn5022(m, r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s
	if s == 0 {
		goto b
	}
	goto j
k:
	m.StepsLeft = b - 1
	u = Fn5022(m, t)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	if u == 0 {
		goto b
	}
	goto l
m:
	m.StepsLeft = b - 1
	w = Fn5022(m, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	if w == 0 {
		goto b
	}
	goto n
o:
	m.StepsLeft = b - 1
	y = Fn5022(m, x)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = y
	if y == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, R, h, S, i, j, u, v, k, w, l, T, x, y, q int32
	var z, A, U, V, W, X, r, B, d, n, Y, C, o, D, p, Z int32
	var E, F, s, G, aa, H, ab, I, f, ac, ad, ae, J, af, ag, t int32
	var K, L, N, ah, O, P, Q, ai, g, aj, ak, al, am int32
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c != 0 {
		goto k
	}
	h = e
l:
	if l1 != 0 {
		goto m
	}
	i = e
n:
	if base.B2i32(h == 0)|base.B2i32(h == i) != 0 {
		f = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		d = e
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(7 < uint32(u))|base.B2i32(int32(1)<<(uint(u)%32)&166 == 0) != 0 {
		d = e
		goto e
	}
	v = -1
	if j == 0 {
		q = v
		goto g
	}
	k = h
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		q = v
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if w != 0 {
		goto p
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if y != 0 {
		k = y
		goto o
	}
	q = 0
g:
	z = q
r:
	if z == 0 {
		d = e
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	W = Fn5022(m, A)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	r = W
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	if r != 0 {
		goto u
	}
	B = -1
v:
	d = B
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if n == 0 {
		f = d
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1 < uint32(Y-3) {
		f = d
		goto b
	}
	C = -1
	if n == 0 {
		s = C
		goto h
	}
	o = h
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		s = C
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if D != 0 {
		goto x
	}
y:
	F = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if F != 0 {
		o = F
		goto w
	}
	s = 0
h:
	G = s
z:
	if G == 0 {
		f = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	H = Fn5022(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = H
	if H != 0 {
		goto A
	}
	I = -1
B:
	f = I
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch ac - 2 {
	case 0:
		goto C
	default:
	case 3:
		goto D
	case 12:
		goto E
	case 15:
		goto F
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	m.StepsLeft = b
	return f
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	h = R
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	i = S
	goto n
p:
	l = w
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(j) < uint32(l+20) {
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if !(uint32(T) < uint32(j)) {
		z = 1
		goto r
	}
H:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x != 0 {
		l = x
		goto G
	}
	goto q
s:
	m.StepsLeft = b - 1
	U = Fn5506(m, i, A, -1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V == 0 {
		r = U
		goto t
	}
c:
	m.StepsLeft = b
	return 0
u:
	B = 0
	goto v
x:
	p = D
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) < uint32(p+20) {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if !(uint32(Z) < uint32(n)) {
		G = 1
		goto z
	}
J:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if E != 0 {
		p = E
		goto I
	}
	goto y
A:
	I = d
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	m.StepsLeft = b
	return f
F:
	m.StepsLeft = b - 1
	Fn5425(m, l0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	goto a
E:
	if c == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if l0 == ak {
		goto K
	}
L:
	al = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if al != l0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	goto f
D:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	if l1 == J {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if af == 0 {
		goto M
	}
N:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if K == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if L == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	N = Fn5112(m, L, t)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		g = N
		goto j
	}
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if ah == 1 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if O == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+48))
	if P == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Q = Fn5112(m, P, t)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		g = Q
		goto j
	}
d:
	m.StepsLeft = b - 1
	ai = Fn5176(m, t)
	a = m.M
	b = m.StepsLeft
	g = ai
j:
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	aj = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aj
	goto f
C:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ad == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5353(m, c, l0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	goto f
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ag == 0 {
		goto a
	}
	goto N
K:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto L
}
func Fn5432(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, q, r, D, s, E, c, t, u, v, g, w, h, F, x int32
	var y, i, z, G, j, H, I, d, J, K, L, N, O, P, Q, k int32
	var l, R, A, n, B, S, o, f, C, T, U, V int32
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) != 0 {
		f = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if base.B2i32(p == 18)|base.B2i32(l0 == l1) != 0 {
		f = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 18 {
		f = e
		goto a
	}
	if p == 3 {
		goto h
	}
	if q == 2 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = S
j:
	if l1 != o {
		C = o
		goto d
	}
	f = l1
a:
	m.StepsLeft = b
	return f
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	U = Fn5428(m, T, l1, l0, C, 0, 1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	m.StepsLeft = b
	return U
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if r != 0 {
		goto k
	}
l:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d != 0 {
		goto m
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if l != 0 {
		goto o
	}
p:
	if k != 0 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	m.StepsLeft = b - 1
	Fn5395(m, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	m.StepsLeft = b
	return l0
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	s = Fn5035(m, D, r, -1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if s == 0 {
		f = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if base.B2i32(c == 0)|base.B2i32(c == l0+44) != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t == 0 {
		j = c
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+80))
	if u == 0 {
		j = c
		goto f
	}
	v = -1
	if c == 0 {
		i = v
		goto g
	}
	g = u
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		i = v
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if w != 0 {
		goto t
	}
u:
	y = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if y != 0 {
		g = y
		goto s
	}
	i = 0
g:
	z = i
v:
	if z != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = G
f:
	H = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
	goto l
b:
	m.StepsLeft = b
	return 0
t:
	h = w
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(h+20) {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if !(uint32(F) < uint32(c)) {
		z = 1
		goto v
	}
x:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 0 {
		h = x
		goto w
	}
	goto u
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if J == 2 {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l1 == N {
		goto z
	}
A:
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if P != l1 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto n
y:
	K = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if K != l1 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = L
	goto c
z:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	goto A
o:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = k
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = l
	goto r
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if A == 0 {
		goto B
	}
	n = A
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if B != 0 {
		n = B
		goto C
	}
	o = n
	goto j
B:
	C = 0
	goto d
}
func Fn5533(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, d, x, l, n, o, p, g, y, z, q, A, B, h, C int32
	var D, c, E, r, s, F, t, u, G, H, I, J, i, v, K, w int32
	var L, e, N, O int32
	var j int64
	k = 0
	f = -1
	if base.B2i32(l0 == k)|base.B2i32(l1 == k) != 0 {
		e = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d <= x {
		goto g
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B == 18 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(L+w<<2))) = l1
j:
	e = 0
b:
	m.StepsLeft = b
	return e
d:
	N = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
g:
	if d <= 0 {
		goto k
	}
	if 9999999 < uint32(d) {
		e = f
		goto b
	}
	l = 10000000
	n = 1
	o = int32(uint32(d+n) >> (uint(n) % 32))
	if uint32(l-o) < uint32(d) {
		goto l
	}
	p = o + d
m:
	g = p
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, _consts[106]))
	m.StepsLeft = b - 1
	q = m.T0[z].(func(*base.Module, int32, int32) int32)(m, y, g<<2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if q == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	goto h
k:
	g = 10
	goto n
l:
	p = l
	goto m
a:
	m.StepsLeft = b
	return 0
i:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if C == 18 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	c = m.T0[D].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		e = f
		goto b
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	s = Fn5022(m, r)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	if s != 0 {
		goto e
	}
	goto d
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(K+v<<2))) = i
	goto j
o:
	i = l1
	goto c
p:
	i = l1
	goto c
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if t == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	u = Fn5022(m, t)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	if u != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	i = c
	goto c
}
func Fn5578(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, y, z, e, A, i, B, C, j, k, l int32
	var D, n, o, p, q, f, g, E, F, h, G, r, H, s, I, d int32
	var J, K, L, N, O int32
	t = m.G0
	c = t - 48
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	switch l1 {
	case 0:
		goto e
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8432232
	m.StepsLeft = b - 1
	Fn5521(m, l0, 12, 8736387, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e <= 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	switch B - 1 {
	case 0, 8:
		goto h
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8548389
	m.StepsLeft = b - 1
	Fn5521(m, l0, 11, 8736387, c+32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	x = Fn5572(m, l0, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, x)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	j = 1
	k = e - j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != j {
		goto i
	}
	n = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = l + k<<2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	f = 8762000
	g = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if g == q {
		d = f
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if E == 0 {
		d = f
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch G - 1 {
	case 0, 1, 6:
		goto k
	default:
		d = f
	case 17:
		goto l
	}
c:
	m.StepsLeft = b - 1
	J = Fn5552(m, l0, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5525(m, l0, J)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5526(m, N, p)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(l+e<<2-8)))
	n = D
	goto j
l:
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = I
	goto c
k:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if H == 32 {
		goto m
	}
	s = r
n:
	d = s
	goto c
m:
	s = 8762000
	goto n
}
func Fn5607(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, f, j, B, p, C, g, D, E, F, G, k, H, q, I, r int32
	var J, c, l, K, s, L, N, d, O, P, Q, R, S, T, n, U int32
	var V, e, t, u, W, v, X, Y, w, Z, h, x, aa, ab, y, ac int32
	var i, ad, ae, af, ag, o, z, ah, ai, aj, ak, al, am, an int32
	_ = al
	A = m.G0
	f = A - 16
	m.G0 = f
	if l0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+140))
	if B != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)+212))
	m.StepsLeft = b - 1
	Fn5603(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if F != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H < 2 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if q < 0 {
		goto e
	}
	if g != 0 {
		goto j
	}
	r = p
k:
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c = J + q*40
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	switch K - 10 {
	case 0:
		goto l
	case 1:
		goto f
	default:
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto m
	}
n:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != -1 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != -1 {
		goto q
	}
r:
	if e == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+212))
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = Y - 1
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w)+212)) = r
e:
	Z = m.G0
	h = Z - 16
	m.G0 = h
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if x == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa == 0 {
		goto s
	}
	o = x
t:
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if z < 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+212))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	al = Fn5608(m, l0, ak+z*40)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(an)+212)) = aj
d:
	m.G0 = h + 16
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
g:
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = p
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8493566
	m.StepsLeft = b - 1
	Fn5521(m, l0, 7, 8736387, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto c
j:
	I = *(*int32)(unsafe.Add(a, uint32(g)+212))
	r = I
	goto k
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s == -1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d = N + s*40
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if O != 10 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if P != 6 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Q != -1 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if R != 1 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = T - 4
	if base.B2i32(9 < uint32(n))|base.B2i32(int32(base.Ui32(int32(519))>>(uint(n)%32))&1 == 0) != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	V = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if 4999 < t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = t + 1
	goto n
o:
	W = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	Fn5604(m, l0, W+u*40)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	X = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	Fn5604(m, l0, X+v*40)
	a = m.M
	b = m.StepsLeft
	goto r
s:
	ab = *(*int32)(unsafe.Add(a, _consts[103]))
	m.StepsLeft = b - 1
	y = m.T0[ab].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	if y != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 10
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		o = ag
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+132))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+128))
	m.StepsLeft = b - 1
	Fn5484(m, ad, 0, ae, 12, i+136)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8466237
	m.StepsLeft = b - 1
	Fn5521(m, l0, 23, 8736387, h)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5619(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, d, n, u, o, g, D, c, E, F, f, p, h, i, j, G int32
	var H, I, v, J, q, K, w, L, N, x, O, y, P, r, e, z int32
	var Q, R, S, k, T, A, s, U, l, V, W, X, B, Y, Z, t int32
	C = m.G0
	d = C - 48
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch u - 34 {
	case 0:
		o = u
		goto e
	default:
	case 5:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8512637
	m.StepsLeft = b - 1
	Fn5521(m, l0, 3, 8736387, d)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
f:
	t = 0
g:
	m.G0 = d + 48
	m.StepsLeft = b
	return t
e:
	g = n + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if D != o {
		goto l
	}
	A = g
m:
	m.StepsLeft = b - 1
	s = Fn5021(m, g, A-g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if s != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)+132))
	W = *(*int32)(unsafe.Add(a, uint32(l)+128))
	m.StepsLeft = b - 1
	Fn5484(m, V, 0, W, 12, l+136)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if Y == 0 {
		t = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = B + 1
	t = s
	goto g
k:
	o = 39
	goto e
l:
	c = g
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E == 0 {
		goto o
	}
	f = d + 44
	p = 0
	if base.B2i32(c == p)|base.B2i32(f == p) == p {
		goto p
	}
	if f == 0 {
		goto q
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
q:
	r = -1
i:
	e = r
c:
	if e < 0 {
		goto j
	}
	if uint32(e) <= 255 {
		goto r
	}
	if base.B2i32(uint32(e) < 55296)|base.B2i32(uint32(e-57344) < 8190)|base.B2i32(uint32(e-65536) < 1048576) != 0 {
		goto d
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8560824
	m.StepsLeft = b - 1
	Fn5521(m, l0, 21, 8736387, d+32)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto f
s:
	A = k
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8512654
	m.StepsLeft = b - 1
	Fn5521(m, l0, 2, 8736387, d+16)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		goto f
	}
b:
	m.StepsLeft = b
	return 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+44))
	k = R + S
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if o != T {
		c = k
		goto n
	}
	goto s
p:
	h = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	i = h & 255
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= h {
		goto t
	}
	if j < 2 {
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -65 < G {
		goto a
	}
	if uint32(h) <= 4294967263 {
		goto u
	}
	if j == 2 {
		goto a
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < I {
		goto a
	}
	if uint32(h) <= 4294967279 {
		goto v
	}
	if uint32(j) < 4 {
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if -65 < L {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	x = i<<18&1835008 | N&63<<12
	if uint32(x-1114112) < 4293918720 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	y = 63
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = O&y | P&y<<6 | x
	goto c
t:
	if j <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	e = i
	goto c
u:
	if uint32(h) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	e = i<<6&1984 | H&63
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	v = i << 12 & 61440
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	q = v | J&63<<6
	if uint32(q) < 2048 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	w = q | K&63
	if uint32(q) < 55296 {
		r = w
		goto i
	}
	if uint32(v) < 57344 {
		goto a
	}
	r = w
	goto i
r:
	if int32(1)<<(uint(e)%32)&9728 != 0 {
		goto w
	}
	z = 0
x:
	if z != 0 {
		goto d
	}
	if uint32(e) <= 31 {
		goto j
	}
	goto d
w:
	z = base.B2i32(uint32(e) <= 13)
	goto x
}
func Fn5646(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, z, c, r, j, k, l, A, s, t, n, u, v, w, d, e int32
	var o, B, C, D, E, F, G, H, f, h, p, g, x, q, I, J int32
	var K, y int32
	i = 0
	z = m.G0
	c = z - 2000
	m.G0 = c
	r = 8665086
	if base.B2i32(l0 == r)|0 != 0 {
		goto c
	}
	if l0 == 0 {
		goto g
	}
	j = l0
	k = r
	l = 12
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	t = A - s
	if t != 0 {
		u = t
		goto i
	}
	if l == 0 {
		goto c
	}
	n = 1
	if s != 0 {
		j = j + n
		k = k + n
		l = l - n
		goto h
	}
c:
	u = 0
i:
	v = u
j:
	if v == 0 {
		goto k
	}
	y = i
l:
	m.G0 = c + 2000
	m.StepsLeft = a
	return y
g:
	v = -1
	goto j
k:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+13)))
	if w == 0 {
		q = i
		goto d
	}
	d = l0 + 13
	e = i
	o = w
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch o - 37 {
	case 0:
		goto n
	default:
	case 6:
		goto o
	case 21:
		goto p
	case 22:
		goto q
	}
	*(*uint8)(unsafe.Add(b, uint32(e+c))) = uint8(o)
	h = d + 1
b:
	p = h
	g = e + 1
r:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if x == 0 {
		q = g
		goto d
	}
	if uint32(g) <= 1996 {
		d = p
		e = g
		o = x
		goto m
	}
	q = g
d:
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(q+c))) = uint8(I)
	m.StepsLeft = a - 1
	J = Fn5022(m, c)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto s
	}
	y = J
	goto l
e:
	p = d + 1
	g = e + 2
	goto r
n:
	E = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	switch E - 50 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
f:
	H = 37
	*(*uint8)(unsafe.Add(b, uint32(e+c))) = uint8(H)
	h = d + 1
	goto b
q:
	D = 14906
	*(*uint16)(unsafe.Add(b, uint32(e+c))) = uint16(D)
	goto e
p:
	C = 12079
	*(*uint16)(unsafe.Add(b, uint32(e+c))) = uint16(C)
	goto e
o:
	B = 32
	*(*uint8)(unsafe.Add(b, uint32(e+c))) = uint8(B)
	h = d + 1
	goto b
a:
	*(*uint8)(unsafe.Add(b, uint32(e+c))) = uint8(f)
	h = d + 3
	goto b
v:
	f = 47
	goto a
w:
	f = 37
	goto a
x:
	f = 35
	goto a
y:
	f = 63
	goto a
z:
	f = 39
	goto a
u:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	switch G - 65 {
	case 0:
		f = 58
		goto a
	case 1:
		goto A
	default:
		goto f
	case 5:
		goto y
	}
t:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	switch F - 51 {
	case 0:
		goto x
	default:
		goto f
	case 2:
		goto w
	case 4:
		goto z
	case 15:
		f = 43
		goto a
	case 19:
		goto v
	}
A:
	f = 59
	goto a
s:
	m.StepsLeft = a
	return 0
}
func Fn5671(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, h, e, i, C, D, c, j, k, l, f, n, o, E, d, p int32
	var F, G, q, H, I, J, K, L, g, r, N, s, O, P, t, Q int32
	var R, S, u, T, v, w, U, x, V, W, y, X, Y, z, Z, aa int32
	var A, ab, ac, ad int32
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 7 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if i == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	m.T0[i].(func(*base.Module, int32, int32))(m, C, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 19 {
		goto g
	}
	v = c
	w = j
h:
	if w != 17 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5102(m, v, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != 0 {
		goto i
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y != 0 {
		goto k
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z != 0 {
		goto m
	}
n:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if A != 0 {
		goto o
	}
d:
	ac = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 0 {
		goto r
	}
s:
	R = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = u
	w = T
	goto h
p:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < l {
		goto t
	}
	s = k
u:
	O = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto q
t:
	f = 0
	n = l
	o = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(E+f)))
	if d != 0 {
		goto w
	}
	g = n
x:
	r = o + 1
	if r < g {
		f = f + 4
		n = g
		o = r
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = N
	goto u
w:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p != 0 {
		goto y
	}
z:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q != 0 {
		goto A
	}
B:
	J = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[J].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	g = L
	goto x
y:
	F = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto z
A:
	H = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto B
r:
	m.StepsLeft = b - 1
	Fn5102(m, t, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto s
i:
	V = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto j
k:
	X = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto l
m:
	Z = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5075(m, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5703(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, o, b, p, q, h, i, f, r, s, t, j, u, v, w, x int32
	var y, z, A, k, l, g, B, C, D, n, E, F, d int32
	e = 0
	o = m.G0
	b = o - 208
	m.G0 = b
	base.MemoryFill(m, b+8, e, int32(116))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch p - 2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2, 7:
		goto h
	default:
		d = e
	}
a:
	m.G0 = b + 208
	m.StepsLeft = c
	return d
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch A - 4 {
	case 0, 5:
		goto i
	default:
		d = e
		goto a
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = c - 1
	y = Fn5703(m, x, l1)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		d = e
		goto a
	}
	goto c
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = base.B2i32(w != 3)
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 3 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto k
	}
	i = 8761999
l:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
d:
	m.StepsLeft = c - 1
	s = Fn5741(m, b+8, l1, b+148)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		d = e
		goto a
	}
	m.StepsLeft = c - 1
	u = Fn5703(m, j, l1)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto c
	}
	d = e
	goto a
j:
	d = 1
	goto a
k:
	i = h
	goto l
m:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if r != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 124
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	goto d
b:
	m.StepsLeft = c
	return 0
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 0 {
		goto n
	}
	l = 8761999
o:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 124
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 8761999
e:
	m.StepsLeft = c - 1
	C = Fn5741(m, b+8, l0, b+148)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if n == 0 {
		d = e
		goto a
	}
	m.StepsLeft = c - 1
	E = Fn5703(m, n, l0)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	d = E
	goto a
n:
	l = k
	goto o
p:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if B != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	goto e
q:
	d = 1
	goto a
}
func Fn5721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, E, F, h, s, G, t, H, u, I, J, K, L, i, j int32
	var N, c, O, P, Q, R, S, T, v, U, V, W, f, g, k, l int32
	var w, X, x, e, Y, n, Z, aa, o, p, y, ab, ac, z, A, B int32
	var C, q, ad, D, ae int32
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) == d {
		goto e
	}
	D = -1
f:
	m.StepsLeft = b
	return D
c:
	m.StepsLeft = b - 1
	Fn5715(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E <= r {
		goto g
	}
	i = r
h:
	if 0 < i {
		goto i
	}
	q = i
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(ad+q<<2))) = l2
	D = 1
	goto f
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = 4
	m.StepsLeft = b - 1
	s = Fn5513(m, F, h, l1+h, h)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if s == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = L
	goto h
d:
	m.StepsLeft = b
	return 0
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto l
	}
	u = d
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, t, u, J, 19, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	m.StepsLeft = b
	return -1
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = H
	goto m
i:
	j = d
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(N+j<<2)))
	if c == 0 {
		goto a
	}
	if l2 == c {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if O != P {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q != R {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S != T {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != U {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if V != W {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f != g {
		goto o
	}
	n = v
p:
	if n <= 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	o = Z
	p = aa
	y = n
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if ab != ac {
		goto a
	}
	z = 4
	A = y - 1
	if A != 0 {
		o = o + z
		p = p + z
		y = A
		goto q
	}
	goto c
r:
	q = C
	goto j
a:
	B = j + 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B < C {
		j = B
		goto n
	}
	goto r
o:
	if f == g {
		goto s
	}
	if f == 0 {
		goto t
	}
	if g == 0 {
		goto u
	}
	k = f
	l = g
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if w != X {
		goto w
	}
	x = 1
	if w != 0 {
		k = k + x
		l = l + x
		goto v
	}
	e = 1
b:
	if e == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = Y
	goto p
s:
	e = 1
	goto b
t:
	e = 0
	goto b
u:
	e = 0
	goto b
w:
	e = 0
	goto b
}
func Fn5769(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, n, o, e, x, y, p, z, j, A, q, k, B, C, D, E int32
	var F, G, H, I, g, J, c, K, L, N, O, r, l, s, t, u int32
	var P, v, Q, h, R, S, f, w, T, i, U int32
	_ = N
	d = 0
	if l0 == d {
		f = d
		goto b
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if n == 0 {
		f = d
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if o != 0 {
		goto i
	}
	e = n
j:
	x = *(*int32)(unsafe.Add(b, uint32(e)+4))
	switch x - 1 {
	case 0:
		goto k
	default:
		f = d
	case 2, 3:
		goto d
	}
b:
	m.StepsLeft = a
	return f
l:
	w = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if w != 0 {
		goto m
	}
	i = 0
	m.StepsLeft = a - 1
	Fn5484(m, i, i, i, 1, i)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	g = Fn5123(m, 50)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	c = e
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch K - 1 {
	case 0:
		goto n
	default:
	case 2, 3:
		goto o
	}
g:
	if c != e {
		goto p
	}
q:
	m.StepsLeft = a - 1
	u = Fn5125(m, g)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u == 0 {
		goto r
	}
s:
	m.StepsLeft = a - 1
	Fn5126(m, g)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = u
	goto b
k:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if y == 0 {
		f = d
		goto b
	}
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(b, uint32(p)+212))
	if 1 < z {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if j == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(b, uint32(j)+24))
	if A != 0 {
		goto c
	}
	q = j
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(q)+20))
	if k == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(b, uint32(k)+24))
	if B == 0 {
		q = k
		goto u
	}
c:
	I = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if I == 0 {
		f = d
		goto b
	}
	goto d
i:
	e = o
	goto j
h:
	C = *(*int32)(unsafe.Add(b, uint32(p)+56))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if C < D {
		goto c
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	if E == 3 {
		goto c
	}
	m.StepsLeft = a - 1
	F = Fn5755(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 0 {
		goto v
	}
	H = *(*int32)(unsafe.Add(b, uint32(l0)))
	if H != 3 {
		goto t
	}
	goto c
a:
	m.StepsLeft = a
	return 0
v:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	m.StepsLeft = a
	return 0
n:
	r = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if r != 0 {
		c = r
		goto f
	}
	goto g
o:
	L = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	N = Fn5137(m, g, L)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto g
p:
	l = c
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(l)+24))
	if s != 0 {
		c = s
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(l)+20))
	if t != e {
		l = t
		goto w
	}
	goto q
r:
	v = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if v != 0 {
		goto x
	}
	h = 0
	m.StepsLeft = a - 1
	Fn5484(m, h, h, h, 1, h)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	goto s
x:
	m.StepsLeft = a - 1
	Fn6013(m, v)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto y
m:
	m.StepsLeft = a - 1
	Fn6013(m, w)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, at, c, h, au, O, e, P, s, Q, t, u, R, av, S, i int32
	var v, T, w, x, U, aw, V, j, y, W, z, A, X, ax, Y, k int32
	var B, Z, C, D, aa, ay, ab, l, az, ac, ad, f, aA, E, ae, F int32
	var G, af, aB, ag, n, ah, aC, aD, aE, aF, d, aG, H, ai, I, J int32
	var aj, aH, ak, o, aI, K, al, L, N, am, aJ, an, p, aK, aL, ao int32
	var q, ap, aM, aN, aq, ar, aO, as, aP, aQ, r int32
	_, _ = aC, aM
	g = 0
	at = m.G0
	c = at - 16
	m.G0 = c
	if l2 == g {
		r = g
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn5943(m, l0, l1, 21, l2)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if h == 0 {
		r = g
		goto c
	}
	O = *(*int32)(unsafe.Add(b, uint32(l2)+44))
	if O == 0 {
		goto d
	}
	e = O
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = *(*int32)(unsafe.Add(b, uint32(e)+36))
	if P == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(b, uint32(P)+8))
	Z = 8611803
	if B == Z {
		goto p
	}
	if B == 0 {
		goto q
	}
	C = B
	D = Z
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aa != ay {
		goto s
	}
	ab = 1
	if aa != 0 {
		C = C + ab
		D = D + ab
		goto r
	}
	l = 1
e:
	if l == 0 {
		goto b
	}
t:
	m.StepsLeft = a - 1
	Fn5846(m, l0, e)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	ac = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if ac != 0 {
		e = ac
		goto n
	}
	ad = *(*int32)(unsafe.Add(b, uint32(l2)+44))
	if ad == 0 {
		goto d
	}
	f = ad
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = *(*int32)(unsafe.Add(b, uint32(f)+36))
	if aA == 0 {
		goto v
	}
w:
	ah = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if ah != 0 {
		f = ah
		goto u
	}
d:
	m.StepsLeft = a - 1
	aE = Fn5944(m, l0, h, l2)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		r = g
		goto c
	}
	d = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	if d == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if aG == 0 {
		q = d
		goto g
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+8))
	ai = 8490473
	if H == ai {
		goto x
	}
	if H == 0 {
		goto y
	}
	I = H
	J = ai
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if aj != aH {
		goto A
	}
	ak = 1
	if aj != 0 {
		I = I + ak
		J = J + ak
		goto z
	}
	o = 1
h:
	if o == 0 {
		q = d
		goto g
	}
	aI = *(*int32)(unsafe.Add(b, uint32(d)+36))
	K = *(*int32)(unsafe.Add(b, uint32(aI)+8))
	al = 8611803
	if K == al {
		goto B
	}
	if K == 0 {
		goto C
	}
	L = K
	N = al
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if am != aJ {
		goto E
	}
	an = 1
	if am != 0 {
		L = L + an
		N = N + an
		goto D
	}
	p = 1
i:
	if p == 0 {
		q = d
		goto g
	}
	m.StepsLeft = a - 1
	aK = Fn5845(m, l0, d, 1)
	b = m.M
	a = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = aK
	ao = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if ao == 0 {
		goto f
	}
	q = ao
g:
	ap = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = ap
	m.StepsLeft = a - 1
	aM = Fn5831(m, c+12, ap, l2)
	b = m.M
	a = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aq = 8695456
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aq
	ar = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c))) = ar
	m.StepsLeft = a - 1
	Fn5839(m, l0, q, 3033, 2, ar, aq, 0, 8754587, c)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if as == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	m.T0[aP].(func(*base.Module, int32))(m, as)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
	r = h
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return r
a:
	m.StepsLeft = a
	return 0
o:
	s = *(*int32)(unsafe.Add(b, uint32(e)+8))
	Q = 8576377
	if s == Q {
		goto F
	}
	if s == 0 {
		goto G
	}
	t = s
	u = Q
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	av = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if R != av {
		goto I
	}
	S = 1
	if R != 0 {
		t = t + S
		u = u + S
		goto H
	}
	i = 1
j:
	if i != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)+8))
	T = 8568822
	if v == T {
		goto J
	}
	if v == 0 {
		goto K
	}
	w = v
	x = T
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if U != aw {
		goto M
	}
	V = 1
	if U != 0 {
		w = w + V
		x = x + V
		goto L
	}
	j = 1
k:
	if j != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(e)+8))
	W = 8431803
	if y == W {
		goto N
	}
	if y == 0 {
		goto O
	}
	z = y
	A = W
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if X != ax {
		goto Q
	}
	Y = 1
	if X != 0 {
		z = z + Y
		A = A + Y
		goto P
	}
	k = 1
l:
	if k == 0 {
		goto t
	}
	goto b
F:
	i = 1
	goto j
G:
	i = 0
	goto j
I:
	i = 0
	goto j
J:
	j = 1
	goto k
K:
	j = 0
	goto k
M:
	j = 0
	goto k
N:
	k = 1
	goto l
O:
	k = 0
	goto l
Q:
	k = 0
	goto l
p:
	l = 1
	goto e
q:
	l = 0
	goto e
s:
	l = 0
	goto e
R:
	m.StepsLeft = a - 1
	aC = Fn5841(m, l0, f)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto d
v:
	E = *(*int32)(unsafe.Add(b, uint32(f)+8))
	ae = 8576377
	if E == ae {
		goto S
	}
	if E == 0 {
		goto T
	}
	F = E
	G = ae
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if af != aB {
		goto V
	}
	ag = 1
	if af != 0 {
		F = F + ag
		G = G + ag
		goto U
	}
	n = 1
m:
	if n != 0 {
		goto R
	}
	goto w
S:
	n = 1
	goto m
T:
	n = 0
	goto m
V:
	n = 0
	goto m
x:
	o = 1
	goto h
y:
	o = 0
	goto h
A:
	o = 0
	goto h
B:
	p = 1
	goto i
C:
	p = 0
	goto i
E:
	p = 0
	goto i
}
func Fn5937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, t, u, d, J, k, v, l, n, w, K, x, i, y, e int32
	var z, L, N, O, P, Q, o, R, A, S, T, B, C, f, U, p int32
	var D, q, r, E, V, F, j, G, g, H, W, X, Y, Z, aa, s int32
	var ab, I, ac, ad int32
	_, _ = N, X
	h = m.G0
	c = h + -64
	m.G0 = c
	if base.B2i32(l2|l3 == 0)|base.B2i32(l3 == 1073741824) != 0 {
		goto b
	}
	if l3 == 0 {
		goto i
	}
	if uint32(l2) <= uint32(l3) {
		goto b
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if C == B {
		g = B
		goto e
	}
	f = C
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if U != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = 8437612
	if p == D {
		goto k
	}
	if p == 0 {
		goto l
	}
	q = p
	r = D
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if E != V {
		goto n
	}
	F = 1
	if E != 0 {
		q = q + F
		r = r + F
		goto m
	}
	j = 1
c:
	if j == 0 {
		goto f
	}
	g = f
e:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H
	W = *(*int32)(unsafe.Add(a, uint32(g)+20))
	m.StepsLeft = b - 1
	X = Fn5831(m, h+-4, H, W)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8702859
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	s = 0
	m.StepsLeft = b - 1
	Fn5839(m, l0, g, 3043, 2, s, s, s, 8754713, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if I == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
i:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if u == t {
		e = t
		goto g
	}
	d = u
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if J != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = 8437602
	if k == v {
		goto p
	}
	if k == 0 {
		goto q
	}
	l = k
	n = v
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w != K {
		goto s
	}
	x = 1
	if w != 0 {
		l = l + x
		n = n + x
		goto r
	}
	i = 1
d:
	if i == 0 {
		goto h
	}
	e = d
g:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	L = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	N = Fn5831(m, h+-4, z, L)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8677966
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	o = 0
	m.StepsLeft = b - 1
	Fn5839(m, l0, e, 3044, 2, o, o, o, 8754713, h+-32)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if A == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
t:
	e = 0
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if y != 0 {
		d = y
		goto o
	}
	goto t
p:
	i = 1
	goto d
q:
	i = 0
	goto d
s:
	i = 0
	goto d
a:
	m.StepsLeft = b
	return
u:
	g = 0
	goto e
f:
	G = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if G != 0 {
		f = G
		goto j
	}
	goto u
k:
	j = 1
	goto c
l:
	j = 0
	goto c
n:
	j = 0
	goto c
}
func Fn6007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var d, i, p, q, r, j, k, e, b, s, t, u, g, I, v, w int32
	var x, y, z, A, B, f, C, D, E, l, n, o, F, J, G, h int32
	var H int32
	d = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	p = i - 9
	if int32(1)<<(uint(p)%32)&8388627 != 0 {
		goto d
	}
	q = 0
e:
	if q != 0 {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if r != 0 {
		goto g
	}
	E = d
	l = i
h:
	n = 0
	if l == n {
		h = n
		goto a
	}
	o = E + 1
	F = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch F {
	case 0:
		h = n
		goto a
	default:
	case 9, 10, 13, 32:
		goto j
	}
	if l2 != 0 {
		goto k
	}
	G = -1
l:
	h = G
a:
	m.StepsLeft = a
	return h
m:
	if l2 != 0 {
		goto n
	}
	H = 1
o:
	m.StepsLeft = a
	return H
d:
	q = base.B2i32(uint32(p) <= 23)
	goto e
f:
	d = d + 1
	goto c
g:
	j = l0
	k = d
	e = i
	b = r
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch e {
	case 0:
		goto m
	default:
	case 9, 10, 13, 32:
		goto q
	}
	y = b - 9
	z = 0
	if base.B2i32(23 < uint32(y))|base.B2i32(int32(1)<<(uint(y)%32)&8388627 == z) == z {
		goto r
	}
	if uint32(b) < uint32(e) {
		goto s
	}
	if e != b {
		h = 1
		goto a
	}
	f = k + 1
b:
	C = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	D = int32(*(*uint8)(unsafe.Add(c, uint32(j)+1)))
	if D != 0 {
		j = j + 1
		k = f
		e = C
		b = D
		goto p
	}
	E = f
	l = C
	goto h
q:
	s = b - 9
	t = 0
	if base.B2i32(23 < uint32(s))|base.B2i32(int32(1)<<(uint(s)%32)&8388627 == t) == t {
		goto t
	}
	if uint32(b) <= 31 {
		goto u
	}
	if l2 != 0 {
		goto v
	}
	x = 1
w:
	m.StepsLeft = a
	return x
t:
	u = k
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = u + 1
	I = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	v = I - 9
	if 23 < uint32(v) {
		f = g
		goto b
	}
	if int32(1)<<(uint(v)%32)&8388627 != 0 {
		u = g
		goto x
	}
	f = g
	goto b
u:
	if l2 != 0 {
		goto y
	}
	w = -1
z:
	m.StepsLeft = a
	return w
y:
	w = 1
	goto z
v:
	x = -1
	goto w
r:
	if 33 <= uint32(e) {
		goto A
	}
	if l2 != 0 {
		goto B
	}
	B = 1
C:
	m.StepsLeft = a
	return B
A:
	if l2 != 0 {
		goto D
	}
	A = -1
E:
	m.StepsLeft = a
	return A
D:
	A = 1
	goto E
B:
	B = -1
	goto C
s:
	m.StepsLeft = a
	return -1
j:
	J = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	o = o + 1
	F = J
	goto i
k:
	G = 1
	goto l
n:
	H = -1
	goto o
}
func Fn6019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var V, j, o, f, k, p, W, C, d, D, l, q, X, E, w, x int32
	var F, G, r, Y, y, g, s, Z, H, h, c, i, I, J, aa, e int32
	var z, n, t, u, ab, ac, ad, K, ae, A, af, L, ag, ah, N, ai int32
	var O, aj, B, v, P, Q, R, S, T, U int32
	V = m.G0
	j = V - 16
	m.G0 = j
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(f) <= uint32(k) {
		d = f
		goto e
	}
	p = f
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch W - 10 {
	case 0, 3:
		goto i
	default:
		d = p
	}
e:
	D = 0
	if base.B2i32(o <= D)|base.B2i32(uint32(d) <= uint32(k)) == D {
		goto j
	}
	y = d
	g = d
f:
	if uint32(f) <= uint32(g) {
		h = g
		goto b
	}
	s = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if -65 < Z {
		h = s
		goto b
	}
	H = s + 1
	if H != f {
		s = H
		goto k
	}
	h = g + (f - y)
b:
	c = h
	i = 0
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if int32(1)<<(uint(I)%32)&9217 != 0 {
		goto m
	}
	J = 0
n:
	if J != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa - c
	e = j + 12
	z = 0
	if base.B2i32(c == z)|base.B2i32(e == z) == z {
		goto o
	}
	if e == 0 {
		goto p
	}
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
p:
	B = -1
g:
	v = B
d:
	if v < 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Q = P + i
	if o < Q {
		goto c
	}
	c = c + P
	i = Q
	goto l
q:
	d = k
	goto e
i:
	C = p - 1
	if uint32(k) < uint32(C) {
		p = C
		goto h
	}
	goto q
j:
	l = d
	q = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch X - 10 {
	case 0, 3:
		goto s
	default:
	}
	E = 1
	w = l - E
	x = q + E
	if base.B2i32(uint32(k) < uint32(w))&base.B2i32(x < o) != 0 {
		l = w
		q = x
		goto r
	}
	G = d - x
	r = w
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch Y - 10 {
	case 0, 3:
		goto u
	default:
		y = G
		g = r
		goto f
	}
s:
	F = d - q
	if q == 0 {
		y = F
		g = l
		goto f
	}
	G = F
	r = l
	goto t
u:
	h = r + 1
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	R = f - h
	S = o - 1
	if i < S {
		goto w
	}
	T = S
x:
	if R < i {
		goto y
	}
	U = T
z:
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	m.G0 = j + 16
	m.StepsLeft = b
	return
c:
	goto v
m:
	J = base.B2i32(uint32(I) <= 13)
	goto n
o:
	n = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	t = n & 255
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 <= n {
		goto A
	}
	if u < 2 {
		goto a
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -65 < ab {
		goto a
	}
	if uint32(n) <= 4294967263 {
		goto B
	}
	if u == 2 {
		goto a
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < ad {
		goto a
	}
	if uint32(n) <= 4294967279 {
		goto C
	}
	if uint32(u) < 4 {
		goto a
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if -65 < ag {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	N = t<<18&1835008 | ah&63<<12
	if uint32(N-1114112) < 4293918720 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	O = 63
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	v = ai&O | aj&O<<6 | N
	goto d
A:
	if u <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	v = t
	goto d
B:
	if uint32(n) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	v = t<<6&1984 | ac&63
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	K = t << 12 & 61440
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	A = K | ae&63<<6
	if uint32(A) < 2048 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	L = A | af&63
	if uint32(A) < 55296 {
		B = L
		goto g
	}
	if uint32(K) < 57344 {
		goto a
	}
	B = L
	goto g
w:
	T = i
	goto x
y:
	U = R
	goto z
}
func Fn6131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, d, u, v, w, x, y, z, f, A, B, h, C, D, E int32
	var F, G, H, i, I, J, K, L, N, O, j, P, Q, R, S, k int32
	var T, l, U, V, W, e, n, X, o int32
	var g, p, q, r, s int64
	_ = x
	t = m.G0
	c = t - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if u&64 != 0 {
		f = d
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 249 < v-w {
		f = d
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn6020(m, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	f = z
c:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = c + 24
	m.StepsLeft = b - 1
	Fn6132(m, h, l1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	p = int64(uint64(g) >> 32)
	if base.B2i32(p == 0) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if O != 58 {
		goto b
	}
d:
	m.StepsLeft = b - 1
	j = Fn6070(m, l1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if j != 0 {
		goto f
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = T + (B - A)
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	Fn5508(m, c+24, S, l, U-l)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	s = int64(uint64(r) >> 32)
	if s == 0 {
		goto h
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+356)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	n = base.I32_wrap_i64(s)
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	m.StepsLeft = b - 1
	Fn6015(m, l1, 3, 202, 2, n, e, e, e, 8757800, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = e
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = o
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(g)
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if F == 58 {
		goto j
	}
	i = 0
k:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if K == 58 {
		goto d
	}
	o = i
	goto i
j:
	m.StepsLeft = b - 1
	Fn6023(m, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6132(m, h, l1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	if uint64(q) < 4294967296 {
		goto d
	}
	i = base.I32_wrap_i64(p)
	goto k
f:
	Q = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto g
h:
	m.StepsLeft = b - 1
	Fn6013(m, l1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, x, c, i, y, z, o, A, j, B, C, D, k, d, p, f int32
	var E, F, G, q, g, r, s, t, l, H, I, u, e, n, J, K int32
	var v, L, N, O, P, Q, R, w, S, T int32
	_, _ = L, O
	h = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	if l5 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	m.StepsLeft = b - 1
	j = Fn4508(m, A)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	C = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	k = C
	d = D
	p = h
	f = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+8)))
	if E&4 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = G
	g = F
	r = f
	s = d + 24
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t != 6 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	u = I
	e = 0
j:
	m.StepsLeft = b - 1
	n = Fn6284(m, l1, l2, l3, l4, u, l7, c+28, l8)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if K&64 != 0 {
		goto k
	}
	v = 262
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if g != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	O = Fn4550(m, j, q, c+8)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	if e == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	w = R - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	k = k - 1
	d = s
	p = g
	f = r
	goto f
b:
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.G0 = c + 32
	m.StepsLeft = b
	return T
e:
	m.StepsLeft = b - 1
	i = Fn6284(m, l1, l2, l3, l4, l5, l7, c+28, l8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto b
a:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if z&64 != 0 {
		goto o
	}
	o = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	goto b
o:
	o = 6
	goto p
g:
	q = f
	g = p
	r = f + 1
	s = d + 16
	goto h
i:
	if t == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	l = Fn4668(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	u = l
	e = l
	goto j
k:
	v = 6
	goto l
m:
	m.StepsLeft = b - 1
	L = Fn4539(m, j, g, c+8)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, t, u, v, w, x, h, c, g, l, i, y, z, n, e int32
	var f, A, B, C, D, E, j, F, G, o, H, p, I, q, J, r int32
	var K, L, N, O, k int32
	if l0 != 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if t&64 == 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = x
	c = l4
	g = w
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		k = c
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if l != 6 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	n = z
	e = 0
k:
	m.StepsLeft = b - 1
	f = Fn6257(m, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B + 1
	m.StepsLeft = b - 1
	C = Fn6306(m, f, c, l2, l3, l5, l6, l7)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = E - 1
	j = C
m:
	if e == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if F&64 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p&64 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	q = I - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto d
	}
	if p&128 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	if j == 0 {
		goto e
	}
	r = j
o:
	h = h - 1
	c = r
	g = g + (v<<1&8 ^ 24)
	goto i
e:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return k
p:
	K = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = K + 1
	m.StepsLeft = b - 1
	L = Fn6306(m, d, l4, l2, l3, l5, l6, l7)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = O - 1
	k = L
	goto b
f:
	m.StepsLeft = b - 1
	d = Fn6257(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d != 0 {
		goto p
	}
	goto e
a:
	m.StepsLeft = b
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = u + 1
	goto h
j:
	if l == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	i = Fn4668(m, g)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		n = i
		e = i
		goto k
	}
	k = c
	goto b
q:
	r = c
	goto o
l:
	j = 0
	goto m
n:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn6490(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, P, c, r, Q, A, s, R, S, B, T, U, g, e, V, t int32
	var h, W, C, D, u, v, E, F, X, Y, G, i, H, j, I, Z int32
	var aa, w, J, ab, k, l, n, o, p, ac, x, K, L, ad, y, ae int32
	var N, af, ag, ah, ai, q, O, aj, ak, f, al, am, an, z, ao int32
	d = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(r) {
		goto i
	}
	A = 1
	if r == 0 {
		y = A
		goto b
	}
	s = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 4 {
		goto j
	}
	B = 1
	m.StepsLeft = b - 1
	T = Fn696(m, s, c+12, B)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto f
	}
	k = 0
	l = s
	n = B
	o = d
	p = 9
c:
	m.StepsLeft = b - 1
	Fn672(m, p, n, o, k, l)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	N = 8
	af = *(*int32)(unsafe.Add(a, uint32(ae-N)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	ah = Fn6439(m, af, ag, y, c+N)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if O == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	f = O - 1
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f+(aj+ak)))))
	if al|base.B2i32(f == -1) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
	f = f - 1
	goto k
d:
	K = 8
	L = *(*int32)(unsafe.Add(a, uint32(x-K)))
	if uint32(L-1) < uint32(K) {
		y = L
		goto b
	}
	m.StepsLeft = b - 1
	Fn679(m, 2, 8563343, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto g
i:
	m.StepsLeft = b - 1
	Fn671(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q == 0 {
		k = d
		l = d
		n = d
		o = d
		p = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	if r != 2 {
		y = A
		goto b
	}
	g = l0 - -64
	e = *(*int32)(unsafe.Add(a, _consts[108]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V == 8 {
		goto l
	}
	w = e
m:
	J = 2
	if w == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)+4))
	k = 0
	l = g
	n = J
	o = ab + 16
	p = 3
	goto c
j:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	goto f
l:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		x = t
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if h == e {
		x = t
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if W&1 != 0 {
		goto o
	}
	G = h
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(i == e)
	if i == e {
		j = H
		goto e
	}
	if i != 0 {
		G = i
		goto p
	}
	j = H
e:
	I = j
q:
	if I != 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, _consts[108]))
	w = aa
	goto m
o:
	C = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if C == 0 {
		goto s
	}
	D = C + 1
	u = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = D - 1
	E = 0
	F = base.B2i32(v != E)
	if v == E {
		j = F
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+288))
	Y = *(*int32)(unsafe.Add(a, uint32(X+u)))
	if Y != e {
		D = v
		u = u + 4
		goto t
	}
	j = F
	goto e
s:
	I = 0
	goto q
r:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	x = Z
	goto d
n:
	k = 18
	l = g
	n = J
	o = d
	p = 9
	goto c
u:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, _consts[109]))
	m.StepsLeft = b - 1
	z = Fn6441(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z-12))) = ah
	*(*int32)(unsafe.Add(a, uint32(z-8))) = am
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto g
h:
	goto u
}
func Fn6533(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, d, F, j, q, c, G, r, H, s, g, I, t, J, K, L int32
	var N, u, O, P, Q, R, S, v, h, w, T, i, U, V, W, X int32
	var Y, Z, x, e, aa, ab, y, ac, z, A, B, k, l, n, o, p int32
	var C, ad, D, f, ae int32
	_ = V
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if F != 1 {
		goto c
	}
	j = l1 + 44
	q = j
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c != 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if U == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6535(m, l0, l1, i)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	x = j
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if e == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aa == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[110]))
	y = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if y == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	ac = Fn6525(m, y, ab)
	a = m.M
	b = m.StepsLeft
	z = ac
l:
	if z != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+36))
	B = l1 + 48
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	if k != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn6535(m, l0, l1, A)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
d:
	x = e + 24
	goto j
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
h:
	G = *(*int32)(unsafe.Add(a, _consts[110]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if r == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	H = Fn6525(m, r, G)
	a = m.M
	b = m.StepsLeft
	s = H
p:
	if s == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn6534(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	t = Fn6188(m, c, d)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if K != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	L = Fn5022(m, t)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = L
r:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P != 0 {
		goto s
	}
	v = 0
t:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if w != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = h
v:
	if h == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = T
f:
	q = c + 24
	goto g
o:
	s = 0
	goto p
a:
	m.StepsLeft = b
	return
q:
	u = t
	goto r
s:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	R = Fn5022(m, Q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = R
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = h
	goto v
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	m.StepsLeft = b - 1
	V = Fn4550(m, l0, l1|1, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	X = Fn5465(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = X
	goto e
k:
	z = 0
	goto l
n:
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if l == n {
		goto w
	}
	if l == 0 {
		goto x
	}
	if n == 0 {
		goto y
	}
	o = l
	p = n
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if C != ad {
		goto A
	}
	D = 1
	if C != 0 {
		o = o + D
		p = p + D
		goto z
	}
	f = 1
b:
	if f == 0 {
		B = k
		goto m
	}
	goto d
w:
	f = 1
	goto b
x:
	f = 0
	goto b
y:
	f = 0
	goto b
A:
	f = 0
	goto b
}
func Fn6587(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, D, E, F, G, r, f, H, s, I, J, t, g, c, h, i int32
	var K, L, N, u, v, j, k, O, w, P, Q, x, R, S, y, d int32
	var l, n, o, T, p, z, U, A, V, B, q, W, e, X, Y, Z int32
	var aa, ab, ac int32
	_ = Z
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	E = Fn5469(m, D, 8437280, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = G + 1
	if r != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = H + 1
	if s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
c:
	if E == 0 {
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = t + 20
	c = 0
	h = J * 24
	i = t
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto j
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if K != 0 {
		goto k
	}
	v = c
l:
	j = 24
	g = g + j
	c = v
	h = h - j
	i = i + j
	goto i
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r
	goto f
d:
	m.StepsLeft = b
	return
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I == 0 {
		goto d
	}
	goto h
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	Z = Fn7647(m, Y, 0, 8437280, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn4930(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	goto d
j:
	if c == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	x = Fn4978(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = x
	l = S * 24
	n = y
	o = y + 20
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l != 0 {
		goto o
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(d-1))) = uint8(W)
	e = x
	goto b
p:
	k = 0
	m.StepsLeft = b - 1
	Fn4470(m, k, 8560081, k)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = k
	goto b
k:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	u = N + 1
	if uint32(-25-c) < uint32(u) {
		goto p
	}
	v = c + u
	goto l
m:
	m.StepsLeft = b - 1
	w = Fn4951(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(Q)
	e = w
	goto b
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if T != 0 {
		goto q
	}
	B = d
r:
	q = 24
	d = B
	l = l - q
	n = n + q
	o = o + q
	goto n
q:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if z != 0 {
		goto s
	}
t:
	U = *(*int32)(unsafe.Add(a, uint32(p)+12))
	A = d + U
	V = 32
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(V)
	B = A + 1
	goto r
s:
	base.MemoryCopy(m, d, p+16, z)
	goto t
}
func Fn6590(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, V, e, n, y, W, f, X, z, A, Y, B, g, C, Z, aa int32
	var c, D, E, ab, o, F, G, H, ac, p, q, r, I, J, K, L int32
	var ad, N, h, i, ae, af, ag, d, ah, O, ai, aj, s, t, ak, P int32
	var u, Q, j, k, al, R, am, an, S, v, T, w, x, ao, ap, aq int32
	var U, ar, as, at int32
	_, _ = ai, ar
	l = 0
	V = m.G0
	e = V - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto i
	}
	f = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 6 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B != 0 {
		g = B
		goto d
	}
	c = 0
k:
	D = 1
	if n == D {
		h = n
		i = D
		goto c
	}
	E = 3
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	o = (ab - 1) & 255
	if uint32(o) < uint32(E) {
		goto l
	}
	F = 2
	G = l0 - -64
	m.StepsLeft = b - 1
	H = Fn693(m, G, F)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if H != 2 {
		goto m
	}
	p = G
	q = F
	r = E
e:
	I = 9
	J = p
	K = q
	L = r
n:
	m.StepsLeft = b - 1
	Fn672(m, I, K, 0, L, J)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	ae = Fn6588(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = ag - 72
	m.StepsLeft = b - 1
	Fn6578(m, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto o
	}
	s = O
p:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(t+(ak|s)<<2)))
	if P == -1 {
		goto f
	}
	u = P + t
	Q = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Q == c {
		w = u
		goto g
	}
	j = u
	k = Q
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(k == 0)|base.B2i32(al != s) != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != am {
		goto h
	}
	m.StepsLeft = b - 1
	an = Fn10583(m, k+16, c+16, R)
	a = m.M
	b = m.StepsLeft
	if an == 0 {
		w = j
		goto g
	}
h:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if S == -1 {
		goto f
	}
	v = S + t
	T = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if T != c {
		j = v
		k = T
		goto q
	}
	w = v
g:
	x = w
r:
	if x != 0 {
		goto s
	}
	if (i|h)&1 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	N = 0
	h = base.B2i32(H != N)
	i = N
	goto c
l:
	h = base.B2i32(o == 2)
	i = base.B2i32(o == 0)
	goto c
i:
	y = 1
	m.StepsLeft = b - 1
	Fn671(m, y, 2)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		I = y
		J = l
		K = l
		L = l
		goto n
	}
a:
	m.StepsLeft = b
	return
d:
	C = 16
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	aa = Fn10596(m, g+C)
	a = m.M
	b = m.StepsLeft
	if Z == aa {
		c = g
		goto k
	}
	p = f
	q = 1
	r = C
	goto e
j:
	z = 1
	m.StepsLeft = b - 1
	A = Fn689(m, f, z)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if A != 0 {
		g = A
		goto d
	}
	p = f
	q = z
	r = 16
	goto e
o:
	m.StepsLeft = b - 1
	ai = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = aj
	goto p
f:
	x = 0
	goto r
s:
	if h&(i^1) != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	m.StepsLeft = b - 1
	Fn4558(m, d, x)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6587(m, d)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aq&64 != 0 {
		goto u
	}
	U = 262
v:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	m.StepsLeft = b - 1
	ar = Fn4536(m, d, c, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6587(m, d)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
u:
	U = 6
	goto v
}
func Fn6615(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, aE, p, aF, ah, aG, e, aH, aI, aJ, aK, ai, l, aL, q, aM int32
	var g, A, aN, B, C, aj, aO, ak, al, am, D, E, aP, F, an, G int32
	var H, ao, aQ, I, r, c, h, s, aR, J, aS, d, K, aT, aU, L int32
	var N, ap, aV, aq, ar, as, O, P, aW, Q, at, t, f, R, aX, aY int32
	var aZ, S, n, T, u, au, a0, a1, a2, av, a3, a4, o, U, i, a5 int32
	var V, v, a6, j, W, a7, X, Y, aw, a8, ax, ay, az, Z, aa, a9 int32
	var ab, aA, ac, ad, aB, ba, ae, bb, bc, af, k, bd, be, bf, aC, aD int32
	var bg, bh, bi, w int32
	var x, y, z int64
	ag = 0
	aE = m.G0
	p = aE - 16
	m.G0 = p
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aF != 1 {
		w = ag
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn5469(m, l1, 8437280, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if ah == 0 {
		w = ag
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn6188(m, ah, p+15)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+25)))
	ai = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+24))
	q = *(*int32)(unsafe.Add(a, _consts[111]))
	aM = m.G0
	g = aM - 32
	x = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(g))) = x
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if A == 0 {
		goto k
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if aN != 0 {
		goto l
	}
	H = 0
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = H + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+H))))
	if aQ == A {
		H = ao
		goto m
	}
	I = ao - 1
d:
	r = q
	c = I + e
	h = aL
	s = ai
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	J = 0
	if base.B2i32(aR == J)|base.B2i32(h == J) == J {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+16))
	af = bb * 24
	k = bc
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af != 0 {
		goto q
	}
	m.G0 = ai
	aD = base.B2i32(h == 0)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
	if bg != 1 {
		w = aD
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[bh].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	w = aD
b:
	m.G0 = p + 16
	m.StepsLeft = b
	return w
a:
	m.StepsLeft = b
	return 0
k:
	I = 0
	goto d
l:
	B = q + 1
	C = A
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = g + int32(uint32(C)>>3)&28
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = int32(int64(aO) | int64(ak<<(uint(C)%32)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if al != 0 {
		B = B + ak
		C = al
		goto r
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if am == 0 {
		G = e
		goto e
	}
	D = e
	E = am
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(E)>>3)&28)))
	if int32(uint32(aP)>>(uint(E)%32))&1 == 0 {
		G = D
		goto e
	}
	F = D + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if an != 0 {
		D = F
		E = an
		goto s
	}
	G = F
e:
	I = G - e
	goto d
o:
	aS = m.G0
	d = aS - 32
	m.G0 = d
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if K != 0 {
		goto t
	}
u:
	m.StepsLeft = b - 1
	aU = Fn10588(m, c, base.I32_extend8_s(K))
	a = m.M
	b = m.StepsLeft
	t = aU
c:
	m.G0 = d + 32
	f = t - c
	if aK<<8 == 256 {
		goto v
	}
	m.StepsLeft = b - 1
	a4 = Fn4501(m, l, c, f)
	a = m.M
	b = m.StepsLeft
	o = a4
	U = s
f:
	i = c + f
	if o == 0 {
		V = h
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a5 == 0 {
		V = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	V = h - 1
g:
	v = *(*int32)(unsafe.Add(a, _consts[111]))
	a6 = m.G0
	j = a6 - 32
	z = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(j))) = z
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if W == 0 {
		goto w
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if a7 != 0 {
		goto x
	}
	ad = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = ad + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i+ad))))
	if ba == W {
		ad = aB
		goto y
	}
	ae = aB - 1
h:
	r = v
	c = ae + i
	h = V
	s = U
	goto n
z:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(d))) = y
	L = r + 1
	N = K
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = d + int32(uint32(N)>>3)&28
	aV = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = int32(int64(aV) | int64(aq<<(uint(N)%32)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ar != 0 {
		L = L + aq
		N = ar
		goto A
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as == 0 {
		t = c
		goto c
	}
	O = c
	P = as
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(P)>>3)&28)))
	if int32(uint32(aW)>>(uint(P)%32))&1 != 0 {
		t = O
		goto c
	}
	Q = O + 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if at != 0 {
		O = Q
		P = at
		goto B
	}
	t = Q
	goto c
t:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if aT != 0 {
		goto z
	}
	goto u
v:
	R = f + 1
	aX = base.B2i32(uint32(R) < 32769)
	if aX == 0 {
		goto C
	}
	S = s - (f+16)&-16
	m.G0 = S
	n = S
	T = S
D:
	u = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = c + u
	if uint32(au) < uint32(c+f) {
		goto F
	}
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(n+f))) = uint8(a2)
	m.StepsLeft = b - 1
	av = Fn4501(m, l, n, f)
	a = m.M
	b = m.StepsLeft
	if uint32(R) < 32769 {
		o = av
		U = T
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	o = av
	U = T
	goto f
C:
	m.StepsLeft = b - 1
	aY = Fn4978(m, R)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	n = aY
	T = s
	goto D
F:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[60]))))
	*(*uint8)(unsafe.Add(a, uint32(n+u))) = uint8(a1)
	u = u + 1
	goto E
w:
	ae = 0
	goto h
x:
	X = v + 1
	Y = W
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = j + int32(uint32(Y)>>3)&28
	a8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = int32(int64(a8) | int64(ax<<(uint(Y)%32)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if ay != 0 {
		X = X + ax
		Y = ay
		goto G
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if az == 0 {
		ac = i
		goto i
	}
	Z = i
	aa = az
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(aa)>>3)&28)))
	if int32(uint32(a9)>>(uint(aa)%32))&1 == 0 {
		ac = Z
		goto i
	}
	ab = Z + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aA != 0 {
		Z = ab
		aa = aA
		goto H
	}
	ac = ab
i:
	ae = ac - i
	goto h
q:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if bd == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be != 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
j:
	aC = 24
	af = af - aC
	k = k + aC
	goto p
}
func Fn6632(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bs, aj, bt, ak, c, h, g, i, j, al, am, an, k, ao, ap, l int32
	var n, aq, ar, as, o, at, au, p, q, av, aw, ax, r, ay, az, s int32
	var t, aA, aB, aC, u, aD, aE, aF, v, w, aG, aH, aI, x, aJ, aK int32
	var y, z, aL, aM, aN, A, aO, aP, B, bu, bv, bw, f, C, D, aQ int32
	var aR, aS, E, aT, aU, F, G, aV, aW, aX, H, aY, aZ, e, I, J int32
	var K, a0, a1, a2, L, a3, N, O, P, Q, a4, a5, a6, R, a7, S int32
	var T, U, V, a8, a9, ba, W, bb, X, Y, Z, bc, bd, be, aa, bf int32
	var bg, ab, ac, bh, bi, bj, ad, bk, bl, bm, bn, ae, af, ag, bo, bp int32
	var bq, ah, br, ai, d int32
	var bx int64
	bs = *(*int32)(unsafe.Add(b, _consts[112]))
	aj = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if aj == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	bt = Fn6525(m, aj, bs)
	b = m.M
	a = m.StepsLeft
	ak = bt
i:
	if ak == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	h = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	switch h - 2 {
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
	}
b:
	d = 0
a:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a
	return 1
h:
	ak = 0
	goto i
q:
	bm = 1
	bn = h + bm
	ae = 0
	if bn == ae {
		ai = ae
		goto d
	}
	af = c
	ag = 8502467
	bo = bn
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(af))))
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(ag))))
	if bp == bq {
		goto s
	}
	ai = bp - bq
d:
	if ai == 0 {
		d = bm
		goto a
	}
	goto b
o:
	bx = *(*int64)(unsafe.Add(b, uint32(c)))
	if bx == 28268948331128674 {
		goto c
	}
	goto b
p:
	ab = c
	ac = 8411516
	bh = 9
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(ab))))
	bj = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if bi == bj {
		goto u
	}
	bl = bi - bj
v:
	if bl == 0 {
		goto c
	}
	goto b
n:
	Y = c
	Z = 8565864
	bc = 7
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if bd == be {
		goto x
	}
	bg = bd - be
y:
	if bg != 0 {
		goto q
	}
	goto c
m:
	f = 1
	C = c
	D = 8597037
	aQ = 6
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aR == aS {
		goto A
	}
	aU = aR - aS
B:
	if aU == 0 {
		d = f
		goto a
	}
	F = c
	G = 8404315
	aV = 6
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if aW == aX {
		goto D
	}
	aZ = aW - aX
E:
	if aZ == 0 {
		d = f
		goto a
	}
	e = h + 1
	I = 0
	if e == I {
		N = I
		goto e
	}
	J = c
	K = 8515311
	a0 = e
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if a1 == a2 {
		goto G
	}
	N = a1 - a2
e:
	if N == 0 {
		d = f
		goto a
	}
	O = 0
	if e == O {
		S = O
		goto f
	}
	P = c
	Q = 8551950
	a4 = e
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if a5 == a6 {
		goto I
	}
	S = a5 - a6
f:
	if S == 0 {
		d = f
		goto a
	}
	T = 0
	if e == T {
		X = T
		goto g
	}
	U = c
	V = 8507108
	a8 = e
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if a9 == ba {
		goto K
	}
	X = a9 - ba
g:
	if X != 0 {
		goto b
	}
	d = f
	goto a
k:
	B = 1
	bu = *(*int32)(unsafe.Add(b, uint32(c)))
	if bu == 7106403 {
		d = B
		goto a
	}
	bv = *(*int32)(unsafe.Add(b, uint32(c)))
	if bv == 6778217 {
		d = B
		goto a
	}
	bw = *(*int32)(unsafe.Add(b, uint32(c)))
	if bw != 7496311 {
		goto b
	}
	d = B
	goto a
j:
	aF = 1
	v = c
	w = 8475739
	aG = 3
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aH == aI {
		goto M
	}
	aK = aH - aI
N:
	if aK == 0 {
		d = aF
		goto a
	}
	y = c
	z = 8468117
	aL = 3
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aM == aN {
		goto P
	}
	aP = aM - aN
Q:
	if aP != 0 {
		goto b
	}
	d = aF
	goto a
l:
	g = 1
	i = c
	j = 8612940
	al = 5
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if am == an {
		goto S
	}
	ap = am - an
T:
	if ap == 0 {
		d = g
		goto a
	}
	l = c
	n = 8543029
	aq = 5
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	as = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ar == as {
		goto V
	}
	au = ar - as
W:
	if au == 0 {
		d = g
		goto a
	}
	p = c
	q = 8514534
	av = 5
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if aw == ax {
		goto Y
	}
	az = aw - ax
Z:
	if az == 0 {
		d = g
		goto a
	}
	s = c
	t = 8609020
	aA = 5
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aB == aC {
		goto ab
	}
	aE = aB - aC
ac:
	if aE != 0 {
		goto b
	}
	d = g
	goto a
S:
	k = 1
	ao = al - k
	if ao != 0 {
		i = i + k
		j = j + k
		al = ao
		goto R
	}
	ap = 0
	goto T
V:
	o = 1
	at = aq - o
	if at != 0 {
		l = l + o
		n = n + o
		aq = at
		goto U
	}
	au = 0
	goto W
Y:
	r = 1
	ay = av - r
	if ay != 0 {
		p = p + r
		q = q + r
		av = ay
		goto X
	}
	az = 0
	goto Z
ab:
	u = 1
	aD = aA - u
	if aD != 0 {
		s = s + u
		t = t + u
		aA = aD
		goto aa
	}
	aE = 0
	goto ac
M:
	x = 1
	aJ = aG - x
	if aJ != 0 {
		v = v + x
		w = w + x
		aG = aJ
		goto L
	}
	aK = 0
	goto N
P:
	A = 1
	aO = aL - A
	if aO != 0 {
		y = y + A
		z = z + A
		aL = aO
		goto O
	}
	aP = 0
	goto Q
A:
	E = 1
	aT = aQ - E
	if aT != 0 {
		C = C + E
		D = D + E
		aQ = aT
		goto z
	}
	aU = 0
	goto B
D:
	H = 1
	aY = aV - H
	if aY != 0 {
		F = F + H
		G = G + H
		aV = aY
		goto C
	}
	aZ = 0
	goto E
G:
	L = 1
	a3 = a0 - L
	if a3 != 0 {
		J = J + L
		K = K + L
		a0 = a3
		goto F
	}
	N = I
	goto e
I:
	R = 1
	a7 = a4 - R
	if a7 != 0 {
		P = P + R
		Q = Q + R
		a4 = a7
		goto H
	}
	S = O
	goto f
K:
	W = 1
	bb = a8 - W
	if bb != 0 {
		U = U + W
		V = V + W
		a8 = bb
		goto J
	}
	X = T
	goto g
x:
	aa = 1
	bf = bc - aa
	if bf != 0 {
		Y = Y + aa
		Z = Z + aa
		bc = bf
		goto w
	}
	bg = 0
	goto y
u:
	ad = 1
	bk = bh - ad
	if bk != 0 {
		ab = ab + ad
		ac = ac + ad
		bh = bk
		goto t
	}
	bl = 0
	goto v
s:
	ah = 1
	br = bo - ah
	if br != 0 {
		af = af + ah
		ag = ag + ah
		bo = br
		goto r
	}
	ai = ae
	goto d
}
func Fn6634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, f, y, e, n, z, A, o, p, t, B, u, v, w, q int32
	var r, C, s, x, j, d, k, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, g, h int32
	var l int64
	if l2 != 0 {
		goto f
	}
	i = 8663993
g:
	c = l1
	f = l1
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = m.G0
	e = y - 32
	m.G0 = e
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if n != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	A = Fn10588(m, f, base.I32_extend8_s(n))
	a = m.M
	b = m.StepsLeft
	j = A
e:
	m.G0 = e + 32
	d = j - f + f
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch k - 34 {
	case 0:
		goto k
	case 1, 2, 3:
		g = c
		h = d
		goto c
	case 4:
		goto l
	default:
	}
	switch k - 60 {
	case 0:
		goto m
	case 1:
		g = c
		h = d
		goto c
	case 2:
		goto n
	default:
	}
	if k == 194 {
		goto o
	}
	if k != 0 {
		g = c
		h = d
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, D, c, d-c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return F
f:
	i = 8708109
	goto g
p:
	m.StepsLeft = b
	return -1
b:
	goto p
c:
	c = g
	f = h + 1
	goto h
d:
	g = d + 1
	h = d
	goto c
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ap, c, d-c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, at, 8664622, 4)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto b
	}
	goto d
m:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ah, c, d-c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, al, 8664617, 4)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto d
	}
	goto b
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Z, c, d-c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ad, 8664610, 6)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto b
	}
	goto d
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if Q != 160 {
		g = c
		h = d
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, R, c, d-c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, V, 8664651, 6)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto b
	}
	g = d + 2
	h = d + 1
	goto c
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, H, c, d-c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, L, 8664658, 5)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	goto d
q:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	o = i + 1
	p = n
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = e + int32(uint32(p)>>3)&28
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = int32(int64(B) | int64(u<<(uint(p)%32)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if v != 0 {
		o = o + u
		p = v
		goto r
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w == 0 {
		j = f
		goto e
	}
	q = f
	r = w
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(r)>>3)&28)))
	if int32(uint32(C)>>(uint(r)%32))&1 != 0 {
		j = q
		goto e
	}
	s = q + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if x != 0 {
		q = s
		r = x
		goto s
	}
	j = s
	goto e
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if z != 0 {
		goto q
	}
	goto j
a:
	m.StepsLeft = b
	return 0
}
func Fn6740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, n, o, p, q, r, s, g, t, u, v, h, w, x int32
	var e, y, z, A, B, C, D, E, F, G, H, I, J, K, i, L int32
	var N, O, j, P, Q, f, R, S, T, U, V, c int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d != 0 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if B != 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn6730(m, C, D, 13)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if J&16 == 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if L&1 != 0 {
		goto g
	}
	j = i
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	f = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, P)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if f == 0 {
		goto i
	}
	base.MemoryFill(m, f, int32(0), int32(48))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = T
	m.StepsLeft = b
	return l2
b:
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b - 1
	U = Fn6743(m, l0, 8686459, 1)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3421
	c = l1
	goto b
d:
	if d != 62 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3420
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, k, l1, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if r&16 == 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if t&1 != 0 {
		goto m
	}
	h = g
n:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	e = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, l0, h, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto o
	}
	base.MemoryFill(m, e, int32(0), int32(48))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
	m.StepsLeft = b
	return l1 + 1
j:
	if d != 45 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3422
	m.StepsLeft = b
	return l1 + 1
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = v
	goto n
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if z != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
e:
	m.StepsLeft = b - 1
	Fn6845(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	Fn6846(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = O
	goto h
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if S != 0 {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	m.StepsLeft = b
	return l2
}
func Fn6781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, n, o, p, q, r, s, t, u, v, w, h, g, x, y int32
	var z, i, A, j, B, C, D, E, F, f, G, H, I, J, K, k int32
	var L, l, N, O, P, Q, R, e int32
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	c = l1
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c != l2 {
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto i
	}
	h = c
j:
	e = h
b:
	m.StepsLeft = b
	return e
k:
	m.StepsLeft = b - 1
	I = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		e = l2
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	l = Fn6665(m, K, k, L-k)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = *(*int32)(unsafe.Add(a, uint32(O)+28))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = l
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3458
	m.StepsLeft = b
	return c + 1
e:
	c = c + 1
	goto g
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn6730(m, G, c, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
d:
	m.StepsLeft = b - 1
	x = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		e = l2
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	j = Fn6665(m, z, i, A-i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = j
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(a, uint32(E)+28))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3455
	m.StepsLeft = b
	return c
f:
	g = 42
	switch d - 60 {
	case 0:
		f = g
		goto c
	case 1:
		goto k
	case 2:
		goto d
	default:
	}
	switch d - 32 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		f = g
		goto c
	default:
	}
	if d == 39 {
		f = g
		goto c
	}
	if d != 47 {
		goto e
	}
	goto d
h:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 13 < uint32(d) {
		goto f
	}
	if d != 0 {
		goto n
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if n == 1 {
		goto o
	}
	m.StepsLeft = b - 1
	r = Fn6744(m, l0, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c + 1
	m.StepsLeft = b - 1
	t = Fn6743(m, l0, 10324544, 3)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		e = l2
		goto b
	}
	f = 45
	goto c
n:
	if int32(1)<<(uint(d)%32)&13824 == 0 {
		goto f
	}
	goto d
o:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(o)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3455
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
i:
	h = l2
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	m.StepsLeft = b
	return l2
}
func Fn6872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, a2, K, L, N, a3, e, O, P, Q, f, R, S, T, a4, g int32
	var U, V, W, h, i, X, Y, a5, a6, j, k, Z, a7, l, aa, ab int32
	var a8, a9, ac, ad, ba, n, ae, af, ag, o, ah, ai, aj, bb, p, ak int32
	var al, bc, q, am, an, ao, r, ap, aq, ar, bd, s, as, at, au, t int32
	var u, av, aw, be, bf, v, w, ax, bg, x, ay, az, bh, bi, aA, aB int32
	var aC, aD, aE, y, z, aF, aG, bj, bk, A, B, aH, bl, C, aI, aJ int32
	var bm, bn, bo, aK, bp, bq, br, bs, aL, aM, aN, bt, D, aO, aP, aQ int32
	var E, aR, aS, aT, bu, d, bv, aU, aV, aW, F, G, aX, aY, bw, bx int32
	var H, I, aZ, by, J, a0, a1, bz, bA, bB, bC, bD int32
	_, _, _ = a9, bi, bA
	c = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	a2 = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+44)))
	if a2&1 != 0 {
		goto r
	}
	aA = c - 179
	if 10 < uint32(aA) {
		goto f
	}
	aB = int32(1) << (uint(aA) % 32)
	if aB&1185 != 0 {
		goto c
	}
	if aB&66 == 0 {
		goto f
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(b, uint32(aD)+8))
	y = base.B2i32(aE == aC)
	z = aC
	aF = aD
	aG = aE
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 0 {
		goto s
	}
	A = z
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(A)+4))
	aH = 0
	if base.B2i32(base.B2i32(B == 101)|base.B2i32(B == 189) == aH)&base.B2i32(B != 181) == aH {
		goto u
	}
v:
	m.StepsLeft = a - 1
	Fn6865(m, l0)
	b = m.M
	a = m.StepsLeft
	C = 0
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	aJ = *(*int32)(unsafe.Add(b, uint32(aI)+8))
	if aJ == C {
		A = C
		goto t
	}
	y = 0
	z = C
	aF = aI
	aG = aJ
	goto g
a:
	m.StepsLeft = a - 1
	Fn6904(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	m.StepsLeft = a
	return 1
d:
	m.StepsLeft = a - 1
	bB = Fn6876(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	m.StepsLeft = a
	return bB
h:
	if c == 101 {
		goto a
	}
	goto d
e:
	m.StepsLeft = a
	return 1
c:
	aM = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	aN = *(*int32)(unsafe.Add(b, uint32(aM)+8))
	bt = *(*int32)(unsafe.Add(b, uint32(aM)))
	D = bt + aN<<2 - 4
	aO = aN + 1
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = 0
	aQ = aO - 1
	if aQ == aP {
		d = aP
		goto i
	}
	E = *(*int32)(unsafe.Add(b, uint32(D)))
	aR = *(*int32)(unsafe.Add(b, uint32(E)+12))
	aS = *(*int32)(unsafe.Add(b, uint32(E)+4))
	if base.B2i32(189 == aS)&base.B2i32(aR == 2) != 0 {
		d = E
		goto i
	}
	aT = 0
	m.StepsLeft = a - 1
	bu = Fn6886(m, aS, aR, 64)
	b = m.M
	a = m.StepsLeft
	if bu == aT {
		D = D - 4
		aO = aQ
		goto w
	}
	d = aT
i:
	if d == 0 {
		goto x
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	aW = *(*int32)(unsafe.Add(b, uint32(aV)+8))
	F = base.B2i32(aW == aU)
	G = aU
	aX = aV
	aY = aW
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if F == 0 {
		goto y
	}
	H = G
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = *(*int32)(unsafe.Add(b, uint32(H)+4))
	aZ = 0
	if base.B2i32(base.B2i32(I == 101)|base.B2i32(I == 189) == aZ)&base.B2i32(I != 181) == aZ {
		goto A
	}
k:
	m.StepsLeft = a - 1
	Fn6865(m, l0)
	b = m.M
	a = m.StepsLeft
	J = 0
	a0 = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	a1 = *(*int32)(unsafe.Add(b, uint32(a0)+8))
	if a1 == J {
		H = J
		goto z
	}
	F = 0
	G = J
	aX = a0
	aY = a1
	goto j
r:
	switch c - 178 {
	case 0:
		goto c
	case 1, 6, 8:
		goto B
	case 2, 7:
		goto a
	case 3, 4, 5, 9, 10:
		goto d
	case 11:
		goto C
	default:
	}
	K = c - 31
	if !(uint32(K) <= 10) {
		goto h
	}
	if int32(1)<<(uint(K)%32)&1553 == 0 {
		goto h
	}
	goto a
B:
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(b, uint32(ac)+8))
	ba = *(*int32)(unsafe.Add(b, uint32(ac)))
	n = ba + ad<<2 - 4
	ae = ad + 1
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = 0
	ag = ae - 1
	if ag == af {
		p = af
		goto l
	}
	o = *(*int32)(unsafe.Add(b, uint32(n)))
	ah = *(*int32)(unsafe.Add(b, uint32(o)+12))
	ai = *(*int32)(unsafe.Add(b, uint32(o)+4))
	if base.B2i32(c == ai)&base.B2i32(ah == 2) != 0 {
		p = o
		goto l
	}
	aj = 0
	m.StepsLeft = a - 1
	bb = Fn6886(m, ai, ah, 64)
	b = m.M
	a = m.StepsLeft
	if bb == aj {
		n = n - 4
		ae = ag
		goto D
	}
	p = aj
l:
	if p == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(b, uint32(ak)+8))
	bc = *(*int32)(unsafe.Add(b, uint32(ak)))
	q = bc + al<<2 - 4
	am = al + 1
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = 0
	ao = am - 1
	if ao == an {
		s = an
		goto m
	}
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	ap = *(*int32)(unsafe.Add(b, uint32(r)+12))
	aq = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if base.B2i32(189 == aq)&base.B2i32(ap == 2) != 0 {
		s = r
		goto m
	}
	ar = 0
	m.StepsLeft = a - 1
	bd = Fn6886(m, aq, ap, 64)
	b = m.M
	a = m.StepsLeft
	if bd == ar {
		q = q - 4
		am = ao
		goto E
	}
	s = ar
m:
	if s == 0 {
		goto e
	}
	as = 0
	at = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(b, uint32(at)+8))
	t = base.B2i32(au == as)
	u = as
	av = at
	aw = au
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if t == 0 {
		goto F
	}
	v = u
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(v)+4))
	ax = 0
	if base.B2i32(base.B2i32(w == 101)|base.B2i32(w == 189) == ax)&base.B2i32(w != 181) == ax {
		goto H
	}
I:
	m.StepsLeft = a - 1
	Fn6865(m, l0)
	b = m.M
	a = m.StepsLeft
	x = 0
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(b, uint32(ay)+8))
	if az == x {
		v = x
		goto G
	}
	t = 0
	u = x
	av = ay
	aw = az
	goto n
C:
	L = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(b, uint32(L)+8))
	a3 = *(*int32)(unsafe.Add(b, uint32(L)))
	e = a3 + N<<2 - 4
	O = N + 1
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = 0
	Q = O - 1
	if Q == P {
		g = P
		goto o
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	R = *(*int32)(unsafe.Add(b, uint32(f)+12))
	S = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if base.B2i32(189 == S)&base.B2i32(R == 2) != 0 {
		g = f
		goto o
	}
	T = 0
	m.StepsLeft = a - 1
	a4 = Fn6886(m, S, R, 64)
	b = m.M
	a = m.StepsLeft
	if a4 == T {
		e = e - 4
		O = Q
		goto J
	}
	g = T
o:
	if g == 0 {
		goto a
	}
	U = 0
	V = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(b, uint32(V)+8))
	h = base.B2i32(W == U)
	i = U
	X = V
	Y = W
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto K
	}
	j = i
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(b, uint32(j)+4))
	Z = 0
	if base.B2i32(base.B2i32(k == 101)|base.B2i32(k == 189) == Z)&base.B2i32(k != 181) == Z {
		goto M
	}
N:
	m.StepsLeft = a - 1
	Fn6865(m, l0)
	b = m.M
	a = m.StepsLeft
	l = 0
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	if ab == l {
		j = l
		goto L
	}
	h = 0
	i = l
	X = aa
	Y = ab
	goto p
O:
	a8 = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	a9 = Fn2339(m, a8)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = 3520
	goto e
K:
	a5 = *(*int32)(unsafe.Add(b, uint32(X)))
	a6 = *(*int32)(unsafe.Add(b, uint32(a5+Y<<2-4)))
	h = 1
	i = a6
	goto p
M:
	a7 = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if a7 == 2 {
		goto O
	}
	goto N
P:
	bh = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	bi = Fn2339(m, bh)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = 3520
	m.StepsLeft = a
	return 0
F:
	be = *(*int32)(unsafe.Add(b, uint32(av)))
	bf = *(*int32)(unsafe.Add(b, uint32(be+aw<<2-4)))
	t = 1
	u = bf
	goto n
H:
	bg = *(*int32)(unsafe.Add(b, uint32(v)+12))
	if bg == 2 {
		goto P
	}
	goto I
f:
	aL = c - 35
	if base.B2i32(6 < uint32(aL))|base.B2i32(int32(1)<<(uint(aL)%32)&97 == 0) != 0 {
		goto d
	}
	goto c
Q:
	m.StepsLeft = a - 1
	bm = Fn6907(m, l0, l1, 2)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if bm == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = 3521
	bo = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	aK = Fn2338(m, bo, 12719044)
	b = m.M
	a = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = aK
	if aK == 0 {
		goto e
	}
S:
	bq = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	if bq == 0 {
		goto T
	}
U:
	br = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	*(*int32)(unsafe.Add(b, uint32(br)+8)) = 0
	bs = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(bs)+144)) = 3
	m.StepsLeft = a
	return 1
s:
	bj = *(*int32)(unsafe.Add(b, uint32(aF)))
	bk = *(*int32)(unsafe.Add(b, uint32(bj+aG<<2-4)))
	y = 1
	z = bk
	goto g
u:
	bl = *(*int32)(unsafe.Add(b, uint32(A)+12))
	if bl == 2 {
		goto Q
	}
	goto v
b:
	m.StepsLeft = a
	return 0
R:
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = 2
	goto S
T:
	*(*int32)(unsafe.Add(b, uint32(l0)+60)) = 16
	goto U
q:
	m.StepsLeft = a
	return base.B2i32(d == 0)
x:
	m.StepsLeft = a - 1
	Fn6904(m, l0, l1, 0)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	goto q
V:
	bz = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	bA = Fn2339(m, bz)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = 3520
	goto q
y:
	bw = *(*int32)(unsafe.Add(b, uint32(aX)))
	bx = *(*int32)(unsafe.Add(b, uint32(bw+aY<<2-4)))
	F = 1
	G = bx
	goto j
A:
	by = *(*int32)(unsafe.Add(b, uint32(H)+12))
	if by == 2 {
		goto V
	}
	goto k
	goto k
}
func Fn7232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, H, g, k, I, v, w, x, y, z, e, f, J, K, h, A int32
	var L, l, n, i, d, o, p, q, B, N, C, O, r, s, t, D int32
	var P, E, F, Q, u, G, R, S, T, U, V, c int32
	j = 0
	H = m.G0
	g = H - 16
	m.G0 = g
	if l0 == j {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if w != 0 {
		goto h
	}
	x = 8762000
i:
	y = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if y != 0 {
		goto j
	}
	z = 8762000
k:
	e = x
	f = z
l:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if J == 0 {
		goto m
	}
	h = j
n:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if A == 0 {
		c = h
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(l0)))
	l = L
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l <= 0 {
		c = h
		goto a
	}
	n = l
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = n - 1
	d = *(*int32)(unsafe.Add(b, uint32(A+i<<2)))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if f == o {
		goto c
	}
	if o == 0 {
		goto b
	}
	p = o
	q = f
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if B != N {
		goto r
	}
	C = 1
	if B != 0 {
		p = p + C
		q = q + C
		goto q
	}
c:
	r = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if e == r {
		u = d
		goto d
	}
	if r == 0 {
		F = d
		goto e
	}
	s = r
	t = e
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	P = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if D != P {
		goto t
	}
	E = 1
	if D != 0 {
		s = s + E
		t = t + E
		goto s
	}
	u = d
d:
	G = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if G == 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	S = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	T = *(*int32)(unsafe.Add(b, uint32(S+i<<2)))
	m.StepsLeft = a - 1
	U = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, R, u, T)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto v
	}
	c = U
a:
	m.G0 = g + 16
	m.StepsLeft = a
	return c
f:
	k = 0
	*(*int32)(unsafe.Add(b, uint32(g))) = k
	m.StepsLeft = a - 1
	Fn7224(m, l2, k, 115, k, 8728909, g)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		c = j
		goto a
	}
v:
	m.StepsLeft = a
	return 0
g:
	v = 8762000
	e = v
	f = v
	goto l
h:
	x = w
	goto i
j:
	z = y
	goto k
m:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	h = base.B2i32(K == 0)
	goto n
w:
	c = h
	goto a
r:
	if base.B2i32(n < 2) == 0 {
		n = i
		goto p
	}
	goto w
e:
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if Q == 0 {
		u = F
		goto d
	}
	c = 0
	goto a
b:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if O != 0 {
		l = i
		goto o
	}
	if d != 0 {
		goto c
	}
	F = 0
	goto e
t:
	c = 0
	goto a
u:
	c = 1
	goto a
}
func Fn7300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, U, V, W, X, s, t, u, v, az, aA, Y, Z, w, aB int32
	var aa, ab, ac, x, y, z, A, aC, aD, ad, ae, B, k, l, f, af int32
	var C, D, E, ag, aE, ah, g, aF, aG, ai, d, h, F, aj, G, ak int32
	var aH, aI, al, aJ, n, am, aK, o, an, H, I, ao, aL, ap, p, J int32
	var K, L, aq, aM, ar, i, N, as, O, P, at, aN, au, q, av, aw int32
	var aO, Q, R, aP, S, aQ, ax, r, aR, ay, T, e int32
	j = 0
	c = l0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch U - 9 {
	case 0, 4:
		goto o
	case 1, 3:
		goto j
	case 2, 5:
		e = j
		goto a
	default:
	}
	if U != 1 {
		goto j
	}
	if l1 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if V == 3 {
		goto p
	}
	aa = V
q:
	if aa != 5 {
		goto e
	}
	ab = l1 + 16
	ac = 8443007
	if ab == ac {
		goto r
	}
	x = ab
	y = ac
	z = 5
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z == 0 {
		goto t
	}
	A = 1
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(aD)+uint32(_consts[60]))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(aC)+uint32(_consts[60]))))
	if ad == ae {
		x = x + A
		y = y + A
		z = z - A
		goto s
	}
	B = ad - ae
k:
	if B != 0 {
		goto e
	}
	m.StepsLeft = a
	return 8680781
u:
	m.StepsLeft = a
	return e
a:
	goto u
o:
	if c == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if ax == 0 {
		goto l
	}
	r = ax
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aR = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if aR == 1 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(b, uint32(r)+24))
	if ay != 0 {
		r = ay
		goto v
	}
l:
	T = 0
x:
	if T != 0 {
		c = T
		goto i
	}
	e = j
	goto a
j:
	S = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if S == 0 {
		e = j
		goto a
	}
	aQ = *(*int32)(unsafe.Add(b, uint32(S)+4))
	if aQ == 1 {
		c = S
		goto i
	}
	e = j
	goto a
e:
	k = l1 + 16
	if l1 != 0 {
		goto y
	}
	l = 0
z:
	f = c
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int32)(unsafe.Add(b, uint32(f)+36))
	if af == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(b, uint32(af)+12))
	if C == l {
		goto B
	}
	if C == 0 {
		goto C
	}
	if l == 0 {
		goto D
	}
	D = C
	E = l
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if ag != aE {
		goto F
	}
	ah = 1
	if ag != 0 {
		D = D + ah
		E = E + ah
		goto E
	}
	g = 1
c:
	if g == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(b, uint32(f)+36))
	aG = *(*int32)(unsafe.Add(b, uint32(aF)+8))
	m.StepsLeft = a
	return aG
p:
	W = l1 + 16
	X = 8509289
	if W == X {
		goto G
	}
	s = W
	t = X
	u = 3
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == 0 {
		goto I
	}
	v = 1
	az = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(aA)+uint32(_consts[60]))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(az)+uint32(_consts[60]))))
	if Y == Z {
		s = s + v
		t = t + v
		u = u - v
		goto H
	}
	w = Y - Z
n:
	if w == 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	aa = aB
	goto q
G:
	w = 0
	goto n
I:
	w = 0
	goto n
J:
	m.StepsLeft = a
	return 8568525
r:
	B = 0
	goto k
t:
	B = 0
	goto k
y:
	l = k
	goto z
m:
	ai = f + 44
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(ai)))
	if d != 0 {
		goto L
	}
	Q = 0
	R = *(*int32)(unsafe.Add(b, uint32(f)+20))
	if R == Q {
		e = Q
		goto a
	}
	aP = *(*int32)(unsafe.Add(b, uint32(R)+4))
	if aP == 1 {
		f = R
		goto A
	}
	e = Q
	goto a
B:
	g = 1
	goto c
C:
	g = 0
	goto c
D:
	g = 0
	goto c
F:
	g = 0
	goto c
b:
	ai = d + 24
	goto K
L:
	h = *(*int32)(unsafe.Add(b, uint32(d)+36))
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, _consts[110]))
	aj = 0
	G = *(*int32)(unsafe.Add(b, uint32(h)+16))
	if F == G {
		goto M
	}
	if G&1 != 0 {
		goto N
	}
	ak = G
O:
	if ak != 0 {
		n = aj
		goto f
	}
	aH = *(*int32)(unsafe.Add(b, uint32(h)+8))
	m.StepsLeft = a - 1
	aI = Fn5025(m, aH, F)
	b = m.M
	a = m.StepsLeft
	if aI == 0 {
		n = aj
		goto f
	}
	al = 1
	aJ = *(*int32)(unsafe.Add(b, uint32(h)+16))
	if aJ != 0 {
		n = al
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = F
	n = al
f:
	am = n
P:
	if am == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(b, uint32(d)+36))
	o = *(*int32)(unsafe.Add(b, uint32(aK)+12))
	if l1 != 0 {
		goto Q
	}
	if o != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(b, uint32(d)+8))
	as = 8443007
	if N == as {
		goto R
	}
	if N == 0 {
		goto S
	}
	O = N
	P = as
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if at != aN {
		goto U
	}
	au = 1
	if at != 0 {
		O = O + au
		P = P + au
		goto T
	}
	q = 1
g:
	if q == 0 {
		goto b
	}
V:
	av = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if av != 0 {
		goto W
	}
X:
	m.StepsLeft = a
	return 0
M:
	am = 1
	goto P
N:
	ak = 0
	goto O
Q:
	an = 8443007
	if o == an {
		goto Y
	}
	if o == 0 {
		goto Z
	}
	H = o
	I = an
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if ao != aL {
		goto ab
	}
	ap = 1
	if ao != 0 {
		H = H + ap
		I = I + ap
		goto aa
	}
	p = 1
h:
	if p == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if J == k {
		goto ac
	}
	if J == 0 {
		goto ad
	}
	if k == 0 {
		goto ae
	}
	K = J
	L = k
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if aq != aM {
		goto ag
	}
	ar = 1
	if aq != 0 {
		K = K + ar
		L = L + ar
		goto af
	}
	i = 1
d:
	if i != 0 {
		goto V
	}
	goto b
Y:
	p = 1
	goto h
Z:
	p = 0
	goto h
ab:
	p = 0
	goto h
ac:
	i = 1
	goto d
ad:
	i = 0
	goto d
ae:
	i = 0
	goto d
ag:
	i = 0
	goto d
R:
	q = 1
	goto g
S:
	q = 0
	goto g
U:
	q = 0
	goto g
W:
	aw = *(*int32)(unsafe.Add(b, uint32(av)+40))
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	if aO != 0 {
		e = aw
		goto a
	}
	goto X
w:
	T = r
	goto x
}
func Fn7375(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, f, c, y, z, A, B, o, p, q, C, D, E, F, r, s int32
	var G, H, I, e, J, t, K, g, L, N, d, O, P, Q, R, u int32
	var i, S, v, j, T, U, l, V, W, w, X, Y, k, Z, aa, n int32
	var h, ab int32
	x = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(x)
	z = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f + -5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f + -4
	m.StepsLeft = b - 1
	A = Fn709(m, y, 8607211, f+-32)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = o - 16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	s = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if s == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch J - 9 {
	case 0, 4:
		goto i
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if g == L {
		goto j
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	m.StepsLeft = b - 1
	d = Fn7618(m, 0, e, g, N)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if P != 2 {
		h = d
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if Q == 0 {
		h = d
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if R != 0 {
		h = d
		goto c
	}
	if g == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if u == 0 {
		goto d
	}
	i = u
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if S == 1 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if v != 0 {
		i = v
		goto l
	}
d:
	j = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(e)+36))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	m.StepsLeft = b - 1
	l = Fn5466(m, j, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if l != 0 {
		goto o
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)+36))
	X = *(*int32)(unsafe.Add(a, uint32(w)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.StepsLeft = b - 1
	k = Fn7643(m, j, X, f+-12, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if j|base.B2i32(k == 0) != 0 {
		n = k
		goto f
	}
	m.StepsLeft = b - 1
	Fn6151(m, g, k)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = k
f:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	h = d
c:
	m.StepsLeft = b - 1
	Fn7586(m, h, l1, p)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(o)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(r)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8623891, f+-48)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	t = 0
	m.StepsLeft = b - 1
	Fn10345(m, t, 2, 8580396, t)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	h = e
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	j = i
	goto n
o:
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W != 0 {
		n = l
		goto f
	}
	goto e
	goto e
}
func Fn7545(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	S = Fn709(m, R, 8444063, d+-48)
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
	e = 8762000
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
	ad = Fn7534(m, s, ac, d+-16)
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
	af = Fn5041(m, e, 0, q)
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
	al = Fn5036(m, N, ak)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Q = Fn5036(m, al, n)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5458(m, u, Q)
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
	ar = *(*int32)(unsafe.Add(a, _consts[104]))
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
	Fn4470(m, 0, 8623891, c)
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
	K = 10786296
y:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	m.StepsLeft = b - 1
	Fn6548(m, 1, aa)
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
	ai = Fn5041(m, e, l+P, r)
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
	ap = *(*int32)(unsafe.Add(a, _consts[104]))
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
func Fn7565(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, x, c, y, z, A, B, C, D, E, F, G, i, H, j, I int32
	var e, J, k, f, K, l, g, n, o, p, q, L, N, O, P, Q int32
	var r, R, s, S, h, t, u, v, w, T, U, V, W, X int32
	d = 0
	x = m.G0
	c = x - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 40
	m.StepsLeft = b - 1
	z = Fn709(m, y, 8434863, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if B == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	H = Fn10604(m, i, 8679189)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	e = Fn5163(m, i)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn5022(m, k)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l == 0 {
		goto d
	}
	g = f
	n = l
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 58 == n {
		goto j
	}
	o = g + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p != 0 {
		g = o
		n = p
		goto i
	}
d:
	q = 0
k:
	if q == 0 {
		s = f
		goto e
	}
	m.StepsLeft = b - 1
	Fn6548(m, 14, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5152(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	j = 0
	m.StepsLeft = b - 1
	Fn10345(m, j, 2, 8448158, j)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	t = 0
	if F != 0 {
		goto l
	}
	u = t
m:
	if D != 0 {
		goto n
	}
	v = 0
o:
	m.StepsLeft = b - 1
	w = Fn5397(m, t, h, u, v)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[104]))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if w == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn7586(m, w, l1, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	Fn5152(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = s
	goto f
c:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	r = Fn5022(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if e == 0 {
		h = r
		goto f
	}
	s = r
	goto e
j:
	q = g
	goto k
l:
	u = G
	goto m
n:
	v = E
	goto o
p:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, e, C, g, Y, r, D, Z, aa, s, t, ab, E, u, F, h int32
	var i, ac, G, ad, ae, H, v, I, w, x, J, K, j, af, L, ag int32
	var ah, N, k, y, l, O, ai, P, aj, Q, ak, al, f, n, R, am int32
	var o, an, S, ao, ap, aq, ar, c, d, p, as, at, T, au, z, av int32
	var aw, ax, ay, az, A, aA, aB, aC, U, aD, V, aE, B, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, W, aO, q int32
	_, _ = Z, aM
	X = m.G0
	e = X - 16
	m.G0 = e
	C = l0 - 8
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	if g == 0 {
		goto h
	}
	if l3 == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Y != g {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if r != 0 {
		goto o
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		goto p
	}
	s = D
q:
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	E = *(*int32)(unsafe.Add(a, uint32(t+(ab|s)<<2)))
	if E == -1 {
		goto j
	}
	u = E + t
	F = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if F == l1 {
		w = u
		goto k
	}
	h = u
	i = F
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if base.B2i32(i == 0)|base.B2i32(ac != s) != 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if G != ad {
		goto l
	}
	m.StepsLeft = b - 1
	ae = Fn10583(m, i+16, l1+16, G)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		w = h
		goto k
	}
l:
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if H == -1 {
		goto j
	}
	v = H + t
	I = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if I != l1 {
		h = v
		i = I
		goto r
	}
	w = v
k:
	x = w
s:
	if x != 0 {
		goto t
	}
	K = 0
	if l3 == K {
		goto h
	}
	j = K
u:
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
	if j != 0 {
		k = j
		y = L
		goto c
	}
h:
	m.StepsLeft = b - 1
	ag = Fn4408(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	q = ag
d:
	m.G0 = e + 16
	m.StepsLeft = b
	return q
e:
	as = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if as == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aE
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if V&65280 != 0 {
		goto w
	}
x:
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.StepsLeft = b - 1
	aJ = Fn3237(m, d, e, int32(uint32(aI)>>31))
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	aM = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, l0-16, e)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	W = l2
z:
	m.StepsLeft = b - 1
	Fn4647(m, e)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	q = W
	goto d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = 0
	ai = m.G0
	P = ai - 16
	m.G0 = P
	aj = *(*int32)(unsafe.Add(a, uint32(l)+112))
	if aj != 0 {
		goto A
	}
B:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ak != 0 {
		c = O
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if al == 0 {
		c = O
		goto b
	}
	c = -1
b:
	m.G0 = P + 16
	if y != 0 {
		d = c
		p = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = c
	d = c
	p = k
	goto e
o:
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N != 0 {
		d = N
		p = r
		goto e
	}
	k = r
	y = 0
	goto c
p:
	m.StepsLeft = b - 1
	Z = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = aa
	goto q
j:
	x = 0
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if l3 != 0 {
		j = J
		goto u
	}
	k = J
	y = 1
	goto c
a:
	m.StepsLeft = b
	return 0
C:
	f = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if n&14 == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[61]))
	if R == 0 {
		goto D
	}
	o = R
E:
	an = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if an == o {
		goto f
	}
	if n&8 != 0 {
		goto F
	}
G:
	if n&4 != 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	m.StepsLeft = b - 1
	ar = Fn4392(m, aq, o)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto m
	}
f:
	c = f
	goto b
A:
	m.StepsLeft = b - 1
	Q = Fn4503(m, l+88, l1)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto C
	}
	goto B
m:
	c = -1
	goto b
D:
	m.StepsLeft = b - 1
	am = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	o = am
	goto E
F:
	m.StepsLeft = b - 1
	S = Fn4391(m, o, l, l1)
	a = m.M
	b = m.StepsLeft
	if S != 0 {
		goto I
	}
	if n&1 != 0 {
		goto f
	}
	goto G
I:
	c = S
	goto b
H:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ao != l {
		c = 0
		goto b
	}
	goto m
v:
	if d == 0 {
		goto g
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if at&28 == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, _consts[61]))
	if T == 0 {
		goto J
	}
	z = T
K:
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if z == av {
		goto L
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aw&8 == 0 {
		goto M
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	m.StepsLeft = b - 1
	az = Fn4392(m, ay, z)
	a = m.M
	b = m.StepsLeft
	A = az
n:
	if A != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3236(m, d, 8395848)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	q = 12715904
	goto d
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	U = 16
	m.StepsLeft = b - 1
	Fn3233(m, aC+U, l1+U)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	q = 12715904
	goto d
J:
	m.StepsLeft = b - 1
	au = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	z = au
	goto K
L:
	A = 1
	goto n
M:
	A = 0
	goto n
w:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aF + 1
	goto x
y:
	W = 12715904
	goto z
}
func Fn7845(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var p, v, c, w, d, e, x, U, V, f, W, y, X, Y, Z, z int32
	var A, aa, ab, ac, B, C, ad, ae, af, q, r, s, D, E, F, G int32
	var i, t, ag, ah, j, ai, H, I, J, k, l, K, L, N, g, n int32
	var aj, O, ak, al, h, am, P, an, ao, ap, aq, u, Q, R, S, o int32
	var T, ar, as, at, au int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	c = int32(uint32(v+7) >> 3)
	if c == 0 {
		k = l1
		l = l2
		goto a
	}
	w = c & 3
	if 25 <= uint32(v) {
		goto c
	}
	E = l1
	F = l2
d:
	G = w
	i = E
	t = F
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	j = 1
	ai = ag + int32(uint32(ah)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ai)
	H = i + j
	I = t + j
	J = G - j
	if J != 0 {
		G = J
		i = H
		t = I
		goto e
	}
	k = H
	l = I
a:
	if c == p {
		goto b
	}
	K = 0 - c
	if c+1 != p {
		goto f
	}
	o = k
	T = l
g:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o+K))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	au = ar + int32(uint32(as+at)>>1)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(au)
b:
	m.StepsLeft = b
	return
c:
	d = l1
	e = l2
	x = c & 60
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = 1
	W = U + int32(uint32(V)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(W)
	y = d + f
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	Z = X + int32(uint32(Y)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(Z)
	z = 2
	A = d + z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	ac = aa + int32(uint32(ab)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ac)
	B = 3
	C = d + B
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e+B))))
	af = ad + int32(uint32(ae)>>(uint(f)%32))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(af)
	q = 4
	r = e + q
	s = d + q
	D = x - q
	if D != 0 {
		d = s
		e = r
		x = D
		goto h
	}
	if w == 0 {
		k = s
		l = r
		goto a
	}
	E = s
	F = r
	goto d
f:
	L = p - c
	N = L & -2
	g = k
	n = l
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	O = g + K
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	h = 1
	am = aj + int32(uint32(ak+al)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(am)
	P = g + h
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(O+h))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n+h))))
	aq = an + int32(uint32(ao+ap)>>(uint(h)%32))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aq)
	u = 2
	Q = n + u
	R = g + u
	S = N - u
	if S != 0 {
		N = S
		g = R
		n = Q
		goto i
	}
	if L&1 == 0 {
		goto b
	}
	o = R
	T = Q
	goto g
}
func Fn7867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, j, k, w, x, g, y, l, z, A, n, B, C, D, h int32
	var f, d, E, F, G, o, p, H, I, J, q, K, r, L, N, O int32
	var P, Q, R, s, S, T, t, U, e, i int32
	var u int64
	v = m.G0
	c = v - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(l2) < uint32(j) {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if S == 0 {
		goto f
	}
g:
	i = -4
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return i
b:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+244)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+228)) = u
	i = e
	goto c
d:
	m.StepsLeft = b - 1
	Fn7779(m, l0, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = t
	goto b
e:
	k = j + (l2 ^ -1)
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(k) < uint32(w) {
		goto h
	}
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	m.StepsLeft = b - 1
	g = Fn7853(m, l0, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	if g == 1 {
		goto k
	}
	s = g
l:
	i = s
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	goto i
a:
	m.StepsLeft = b
	return 0
j:
	l = l1 - l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	z = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	m.StepsLeft = b - 1
	n = Fn7880(m, l0, z, A+l2, c+12, 0, l3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n != 1 {
		e = n
		goto b
	}
	m.StepsLeft = b - 1
	C = Fn2091(m, l0+232)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if Q == 0 {
		goto n
	}
o:
	e = -7
	goto b
m:
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = l2 + h + 1
	m.StepsLeft = b - 1
	d = Fn7782(m, l0, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if O == 0 {
		goto q
	}
r:
	e = -4
	goto b
p:
	if f != 0 {
		goto s
	}
t:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	o = l2 + d
	m.StepsLeft = b - 1
	p = Fn7880(m, l0, F, G+l2, c+12, o, l3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p != 1 {
		t = p
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h != I {
		t = -7
		goto d
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(h+o))) = uint8(J)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if l2 != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = d
	m.StepsLeft = b - 1
	Fn7779(m, l0, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = 1
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == L {
		e = r
		goto b
	}
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8610230)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = r
	goto b
s:
	base.MemoryFill(m, d, int32(0), f)
	goto t
u:
	base.MemoryCopy(m, d, q, l2)
	goto v
q:
	P = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = P
	goto r
n:
	R = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = R
	goto o
k:
	s = -7
	goto l
f:
	T = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = T
	goto g
}
func Fn7898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.StepsLeft
	h := m.M
	var j, i, a, c, n, b, k, d, l, e, f int32
	j = *(*int32)(unsafe.Add(h, uint32(l2)))
	i = *(*int32)(unsafe.Add(h, uint32(l3)))
	if uint32(l1) <= uint32(i) {
		e = j
		f = i
		goto b
	}
	a = j
	c = i
d:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	n = int32(*(*uint8)(unsafe.Add(h, uint32(l0+c))))
	switch n - 43 {
	case 0:
		b = 4
		goto c
	default:
		e = a
		f = c
	case 2:
		goto e
	case 3:
		goto f
	case 5:
		goto g
	case 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto h
	case 26, 58:
		goto i
	}
b:
	*(*int32)(unsafe.Add(h, uint32(l3))) = f
	*(*int32)(unsafe.Add(h, uint32(l2))) = e
	m.StepsLeft = g
	return int32(uint32(e)>>3) & 1
j:
	e = d
	f = l1
	goto b
c:
	switch b&60 | a&3 - 4 {
	case 0:
		goto k
	default:
		e = a
		f = c
		goto b
	case 2:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 12:
		goto p
	case 28:
		goto q
	case 29:
		goto r
	}
i:
	b = 32
	goto c
h:
	b = 264
	goto c
g:
	b = 8
	goto c
f:
	b = 16
	goto c
e:
	b = 132
	goto c
a:
	l = c + 1
	if l1 != l {
		a = d
		c = l
		goto d
	}
	goto j
o:
	d = a | 72
	goto a
l:
	if a&60 != 0 {
		e = a
		f = c
		goto b
	}
	d = a | 4
	goto a
r:
	if a&8 == 0 {
		e = a
		f = c
		goto b
	}
	d = a&448 | 2
	goto a
n:
	d = a | b | 64
	goto a
q:
	if a&8 == 0 {
		e = a
		f = c
		goto b
	}
	d = a&448 | 2
	goto a
m:
	if a&16 != 0 {
		goto s
	}
	k = a
t:
	d = k | b | 64
	goto a
p:
	if a&16 != 0 {
		e = a
		f = c
		goto b
	}
	if a&8 != 0 {
		d = a | b
		goto a
	}
	d = a&448 | b | 1
	goto a
k:
	if a&60 != 0 {
		e = a
		f = c
		goto b
	}
	d = a | b
	goto a
s:
	k = a&384 | 17
	goto t
}
func Fn7997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, d, e, i, s, t, u, v, w, j, x, y, z, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, f int32
	var T, U, k, g, V, l, n, o, c, p, W, X, q, Y, Z, aa int32
	var ab, ac, h int32
	r = m.G0
	d = r - 16
	m.G0 = d
	e = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)+11))
	if t != 3302503 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn7770(m, l4, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l4)))
	j = 1
	if uint32(j) < uint32(w-j) {
		goto a
	}
	m.StepsLeft = a - 1
	x = Fn7770(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn7770(m, l2, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	B = Fn7770(m, l3, l0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 1 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(l3)))
	if uint32(D-4097) < 4294963263 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn7770(m, l5, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(l5)))
	if 3 < uint32(G-1) {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn7770(m, l6, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H != 1 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn7770(m, l7, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(l5)))
	switch L - 2 {
	case 0, 2:
		goto g
	default:
		h = 1
	}
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return h
h:
	*(*int32)(unsafe.Add(b, uint32(l8))) = g
	h = 1
	goto c
a:
	h = 0
	goto c
f:
	m.StepsLeft = a - 1
	i = Fn7768(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if i == -1 {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(d+11+e))) = uint8(i)
	e = e + 1
	goto e
b:
	m.StepsLeft = a
	return 0
g:
	N = *(*int32)(unsafe.Add(b, uint32(l6)))
	O = *(*int32)(unsafe.Add(b, uint32(l7)))
	m.StepsLeft = a - 1
	P = Fn7704(m, N, O)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(b, uint32(l7)))
	S = *(*int32)(unsafe.Add(b, uint32(l6)))
	f = R * S
	m.StepsLeft = a - 1
	T = Fn7704(m, 8, f)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 0 {
		goto a
	}
	k = f << 3
	if k <= 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn4991(m, k, 1)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if g == 0 {
		h = 0
		goto c
	}
	l = 0
	if l < f {
		goto i
	}
	n = l
j:
	o = n + 1
	c = g
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = o - 1
	if p == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	W = Fn7772(m, c, l0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 1 {
		goto d
	}
	q = c + 4
	m.StepsLeft = a - 1
	Y = Fn7772(m, q, l0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 1 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(b, uint32(c)))
	if aa < 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(ab) <= 2147483646 {
		o = p
		c = c + 8
		goto k
	}
d:
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
i:
	n = f
	goto j
}
func Fn8112(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, K, c, L, v, N, k, e, O, P, l, Q, w, x, p, q int32
	var y, z, R, S, A, n, B, o, C, T, r, D, s, U, V, E int32
	var W, X, Y, t, Z, aa, F, ab, ac, u, G, ad, H, I, ae, af int32
	var f, g, h, i, j, ag, ah, J, ai, aj, ak, al int32
	d = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 4 {
		goto h
	}
	k = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[116]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 8 {
		goto i
	}
	r = e
j:
	D = 1
	if r != 0 {
		goto k
	}
	f = 18
	g = k
	h = D
	i = d
	j = 9
a:
	m.StepsLeft = b - 1
	Fn672(m, j, h, i, f, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai-40)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn7725(m, aj, ak, al, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto l
m:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = ah
	goto e
h:
	v = 4
	m.StepsLeft = b - 1
	Fn671(m, v, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		f = 0
		g = d
		h = d
		i = d
		j = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	t = l0 + 80
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Z == 4 {
		goto n
	}
	F = 3
	m.StepsLeft = b - 1
	ab = Fn696(m, t, c+8, F)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab != 0 {
		goto g
	}
	f = 0
	g = t
	h = F
	i = d
	j = 9
	goto a
k:
	Y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = 0
	g = k
	h = D
	i = Y + 16
	j = 3
	goto a
c:
	s = l0 - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U == 4 {
		goto o
	}
	E = 2
	m.StepsLeft = b - 1
	W = Fn696(m, s, c+12, E)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto f
	}
	f = 0
	g = s
	h = E
	i = d
	j = 9
	goto a
i:
	if e == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if l == e {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if Q&1 != 0 {
		goto p
	}
	A = l
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(n == e)
	if n == e {
		o = B
		goto d
	}
	if n != 0 {
		A = n
		goto q
	}
	o = B
d:
	C = o
r:
	if C != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[116]))
	r = T
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if w == 0 {
		goto s
	}
	x = w + 1
	p = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = x - 1
	y = 0
	z = base.B2i32(q != y)
	if q == y {
		o = z
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+288))
	S = *(*int32)(unsafe.Add(a, uint32(R+p)))
	if S != e {
		x = q
		p = p + 4
		goto t
	}
	o = z
	goto d
s:
	C = 0
	goto r
o:
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	goto f
g:
	u = l0 + 96
	G = 4
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ad == G {
		goto u
	}
	I = 4
	m.StepsLeft = b - 1
	ae = Fn696(m, u, c+I, I)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 0 {
		goto m
	}
	f = 0
	g = u
	h = G
	i = d
	j = 9
	goto a
n:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	goto g
u:
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	J = H
	goto e
}
func Fn8120(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, K, c, L, v, N, k, e, O, P, l, Q, w, x, p, q int32
	var y, z, R, S, A, n, B, o, C, T, r, D, s, U, V, E int32
	var W, X, Y, t, Z, aa, F, ab, ac, u, G, ad, H, I, ae, af int32
	var f, g, h, i, j, ag, ah, J, ai, aj, ak, al, am int32
	d = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != 4 {
		goto h
	}
	k = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[116]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O == 8 {
		goto i
	}
	r = e
j:
	D = 1
	if r != 0 {
		goto k
	}
	f = 18
	g = k
	h = D
	i = d
	j = 9
a:
	m.StepsLeft = b - 1
	Fn672(m, j, h, i, f, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai-40)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn7742(m, aj, ak, al, J)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto l
m:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = ah
	goto e
h:
	v = 4
	m.StepsLeft = b - 1
	Fn671(m, v, v)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N == 0 {
		f = 0
		g = d
		h = d
		i = d
		j = 1
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	t = l0 + 80
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Z == 4 {
		goto n
	}
	F = 3
	m.StepsLeft = b - 1
	ab = Fn696(m, t, c+8, F)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab != 0 {
		goto g
	}
	f = 0
	g = t
	h = F
	i = d
	j = 9
	goto a
k:
	Y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = 0
	g = k
	h = D
	i = Y + 16
	j = 3
	goto a
c:
	s = l0 - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if U == 4 {
		goto o
	}
	E = 2
	m.StepsLeft = b - 1
	W = Fn696(m, s, c+12, E)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto f
	}
	f = 0
	g = s
	h = E
	i = d
	j = 9
	goto a
i:
	if e == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if l == e {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if Q&1 != 0 {
		goto p
	}
	A = l
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(n == e)
	if n == e {
		o = B
		goto d
	}
	if n != 0 {
		A = n
		goto q
	}
	o = B
d:
	C = o
r:
	if C != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[116]))
	r = T
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if w == 0 {
		goto s
	}
	x = w + 1
	p = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = x - 1
	y = 0
	z = base.B2i32(q != y)
	if q == y {
		o = z
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+288))
	S = *(*int32)(unsafe.Add(a, uint32(R+p)))
	if S != e {
		x = q
		p = p + 4
		goto t
	}
	o = z
	goto d
s:
	C = 0
	goto r
o:
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	goto f
g:
	u = l0 + 96
	G = 4
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ad == G {
		goto u
	}
	I = 4
	m.StepsLeft = b - 1
	ae = Fn696(m, u, c+I, I)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 0 {
		goto m
	}
	f = 0
	g = u
	h = G
	i = d
	j = 9
	goto a
n:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	goto g
u:
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	J = H
	goto e
}
func Fn8201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var T, c, f, n, aL, o, p, U, V, q, W, X, Y, r, g, Z int32
	var aa, s, h, ab, ac, ad, t, u, v, w, ae, af, ag, aM, ah, aN int32
	var i, x, j, aO, y, ai, aj, z, ak, al, am, A, an, ao, ap, B int32
	var aq, ar, as, at, C, D, E, F, au, av, aP, G, H, d, I, aw int32
	var e, aQ, k, J, l, aR, K, ax, ay, L, az, aA, aB, N, aC, aD int32
	var aE, O, aF, aG, aH, aI, P, Q, R, S, aJ, aK, aS int32
	if l2 == 0 {
		T = int32(uint32(l3) >> 3)
		c = l0
		f = l1
		n = T - 1
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if 0 <= n {
				aL = *(*int32)(unsafe.Add(a, uint32(c)))
				o = *(*int32)(unsafe.Add(a, uint32(f)))
				p = 1
				U = 572662306
				V = 3
				q = (int32(uint32(o)>>(uint(p)%32))^o)&U*V ^ o
				W = 2
				X = 202116108
				Y = 5
				r = (int32(uint32(q)>>(uint(W)%32))^q)&X*Y ^ q
				g = 4
				Z = 15728880
				aa = 17
				s = (int32(uint32(r)>>(uint(g)%32))^r)&Z*aa ^ r
				h = 8
				ab = 65280
				ac = 257
				ad = (int32(uint32(s)>>(uint(h)%32))^s)&ab*ac ^ s
				t = *(*int32)(unsafe.Add(a, uint32(f+g)))
				u = (int32(uint32(t)>>(uint(p)%32))^t)&U*V ^ t
				v = (int32(uint32(u)>>(uint(W)%32))^u)&X*Y ^ u
				w = (int32(uint32(v)>>(uint(g)%32))^v)&Z*aa ^ v
				ae = (int32(uint32(w)>>(uint(h)%32))^w)&ab*ac ^ w
				af = 16
				*(*int32)(unsafe.Add(a, uint32(c))) = aL ^ (ad&65535 | ae<<(uint(af)%32))
				ag = c + g
				aM = *(*int32)(unsafe.Add(a, uint32(ag)))
				*(*int32)(unsafe.Add(a, uint32(ag))) = aM ^ (ae&-65536 | int32(uint32(ad)>>(uint(af)%32)))
				c = c + h
				f = f + h
				n = n - p
				continue
			}
			break
			break
		}
		ah = l3 & 7
		aN = m.G0
		i = aN - 16
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
		if ah != 0 {
			base.MemoryCopy(m, i+8, l1+l3&-8, ah)
		} else {
		}
		x = 3
		j = l0 + T<<(uint(x)%32)
		aO = *(*int32)(unsafe.Add(a, uint32(j)))
		y = *(*int32)(unsafe.Add(a, uint32(i)+8))
		ai = 1
		aj = 572662306
		z = (int32(uint32(y)>>(uint(ai)%32))^y)&aj*x ^ y
		ak = 2
		al = 202116108
		am = 5
		A = (int32(uint32(z)>>(uint(ak)%32))^z)&al*am ^ z
		an = 4
		ao = 15728880
		ap = 17
		B = (int32(uint32(A)>>(uint(an)%32))^A)&ao*ap ^ A
		aq = 8
		ar = 65280
		as = 257
		at = (int32(uint32(B)>>(uint(aq)%32))^B)&ar*as ^ B
		C = *(*int32)(unsafe.Add(a, uint32(i)+12))
		D = (int32(uint32(C)>>(uint(ai)%32))^C)&aj*x ^ C
		E = (int32(uint32(D)>>(uint(ak)%32))^D)&al*am ^ D
		F = (int32(uint32(E)>>(uint(an)%32))^E)&ao*ap ^ E
		au = (int32(uint32(F)>>(uint(aq)%32))^F)&ar*as ^ F
		av = 16
		*(*int32)(unsafe.Add(a, uint32(j))) = aO ^ (at&65535 | au<<(uint(av)%32))
		aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = aP ^ (au&-65536 | int32(uint32(at)>>(uint(av)%32)))
	} else {
		G = l1
		H = int32(uint32(l2) >> 3)
		d = l3
		I = l2 & 7
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if d == 0 {
				break
			}
			aw = 8 - I
			if uint32(aw) < uint32(d) {
				e = aw
			} else {
				e = d
			}
			aQ = m.G0
			k = aQ - 16
			*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
			if e != 0 {
				base.MemoryCopy(m, k+8+I, G, e)
			} else {
			}
			J = 3
			l = l0 + H<<(uint(J)%32)
			aR = *(*int32)(unsafe.Add(a, uint32(l)))
			K = *(*int32)(unsafe.Add(a, uint32(k)+8))
			ax = 1
			ay = 572662306
			L = (int32(uint32(K)>>(uint(ax)%32))^K)&ay*J ^ K
			az = 2
			aA = 202116108
			aB = 5
			N = (int32(uint32(L)>>(uint(az)%32))^L)&aA*aB ^ L
			aC = 4
			aD = 15728880
			aE = 17
			O = (int32(uint32(N)>>(uint(aC)%32))^N)&aD*aE ^ N
			aF = 8
			aG = 65280
			aH = 257
			aI = (int32(uint32(O)>>(uint(aF)%32))^O)&aG*aH ^ O
			P = *(*int32)(unsafe.Add(a, uint32(k)+12))
			Q = (int32(uint32(P)>>(uint(ax)%32))^P)&ay*J ^ P
			R = (int32(uint32(Q)>>(uint(az)%32))^Q)&aA*aB ^ Q
			S = (int32(uint32(R)>>(uint(aC)%32))^R)&aD*aE ^ R
			aJ = (int32(uint32(S)>>(uint(aF)%32))^S)&aG*aH ^ S
			aK = 16
			*(*int32)(unsafe.Add(a, uint32(l))) = aR ^ (aI&65535 | aJ<<(uint(aK)%32))
			aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
			*(*int32)(unsafe.Add(a, uint32(l)+4)) = aS ^ (aJ&-65536 | int32(uint32(aI)>>(uint(aK)%32)))
			G = G + e
			H = H + 1
			d = d - e
			I = 0
			continue
			break
		}
	}
	m.StepsLeft = b
	return
}
func Fn8203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var P, f, g, o, h, p, Q, R, i, c, S, T, U, V, W, X int32
	var q, Y, Z, aa, r, s, ab, ac, ad, ae, af, t, u, ag, aQ, v int32
	var w, x, ah, j, k, y, ai, aj, ak, al, am, an, ao, ap, z, aq int32
	var ar, as, A, at, au, av, aw, ax, B, C, D, E, d, F, ay, e int32
	var aR, G, H, I, az, l, n, J, aA, aB, aC, aD, aE, aF, aG, aH int32
	var K, aI, aJ, aK, L, aL, aM, aN, aO, aP, N, O int32
	if l2 == 0 {
		P = int32(uint32(l3) >> 3)
		f = l0
		g = l1
		o = P - 1
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if 0 <= o {
				h = 4
				p = *(*int32)(unsafe.Add(a, uint32(f)))
				Q = 16
				R = int32(uint32(p) >> (uint(Q) % 32))
				i = *(*int32)(unsafe.Add(a, uint32(f+h)))
				c = 8
				S = 65280
				T = (R ^ int32(uint32(i)>>(uint(c)%32))) & S
				U = T<<(uint(c)%32) ^ (i&-65536 | R)
				V = U ^ T
				W = 15728880
				X = 17
				q = (int32(uint32(V)>>(uint(h)%32))^U)&W*X ^ V
				Y = 2
				Z = 202116108
				aa = 5
				r = (int32(uint32(q)>>(uint(Y)%32))^q)&Z*aa ^ q
				s = 1
				ab = 572662306
				ac = 3
				*(*int32)(unsafe.Add(a, uint32(g+h))) = (int32(uint32(r)>>(uint(s)%32))^r)&ab*ac ^ r
				ad = (p ^ i<<(uint(c)%32)) & S
				ae = p&65535 | i<<(uint(Q)%32) ^ ad<<(uint(c)%32)
				af = ae ^ ad
				t = (int32(uint32(af)>>(uint(h)%32))^ae)&W*X ^ af
				u = (int32(uint32(t)>>(uint(Y)%32))^t)&Z*aa ^ t
				*(*int32)(unsafe.Add(a, uint32(g))) = (int32(uint32(u)>>(uint(s)%32))^u)&ab*ac ^ u
				f = f + c
				g = g + c
				o = o - s
				continue
			}
			break
			break
		}
		ag = l3 & 7
		aQ = m.G0
		v = 16
		w = aQ - v
		x = 3
		ah = l0 + P<<(uint(x)%32)
		j = *(*int32)(unsafe.Add(a, uint32(ah)+4))
		k = 8
		y = *(*int32)(unsafe.Add(a, uint32(ah)))
		ai = int32(uint32(y) >> (uint(v) % 32))
		aj = 65280
		ak = (int32(uint32(j)>>(uint(k)%32)) ^ ai) & aj
		al = ak<<(uint(k)%32) ^ (j&-65536 | ai)
		am = al ^ ak
		an = 4
		ao = 15728880
		ap = 17
		z = (int32(uint32(am)>>(uint(an)%32))^al)&ao*ap ^ am
		aq = 2
		ar = 202116108
		as = 5
		A = (int32(uint32(z)>>(uint(aq)%32))^z)&ar*as ^ z
		at = 1
		au = 572662306
		*(*int32)(unsafe.Add(a, uint32(w)+12)) = (int32(uint32(A)>>(uint(at)%32))^A)&au*x ^ A
		av = (y ^ j<<(uint(k)%32)) & aj
		aw = y&65535 | j<<(uint(v)%32) ^ av<<(uint(k)%32)
		ax = aw ^ av
		B = (int32(uint32(ax)>>(uint(an)%32))^aw)&ao*ap ^ ax
		C = (int32(uint32(B)>>(uint(aq)%32))^B)&ar*as ^ B
		*(*int32)(unsafe.Add(a, uint32(w)+8)) = (int32(uint32(C)>>(uint(at)%32))^C)&au*x ^ C
		if ag != 0 {
			base.MemoryCopy(m, l1+l3&-8, w+8, ag)
		} else {
		}
	} else {
		D = l1
		E = int32(uint32(l2) >> 3)
		d = l3
		F = l2 & 7
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if d == 0 {
				break
			}
			ay = 8 - F
			if uint32(ay) < uint32(d) {
				e = ay
			} else {
				e = d
			}
			aR = m.G0
			G = 16
			H = aR - G
			I = 3
			az = l0 + E<<(uint(I)%32)
			l = *(*int32)(unsafe.Add(a, uint32(az)+4))
			n = 8
			J = *(*int32)(unsafe.Add(a, uint32(az)))
			aA = int32(uint32(J) >> (uint(G) % 32))
			aB = 65280
			aC = (int32(uint32(l)>>(uint(n)%32)) ^ aA) & aB
			aD = aC<<(uint(n)%32) ^ (l&-65536 | aA)
			aE = aD ^ aC
			aF = 4
			aG = 15728880
			aH = 17
			K = (int32(uint32(aE)>>(uint(aF)%32))^aD)&aG*aH ^ aE
			aI = 2
			aJ = 202116108
			aK = 5
			L = (int32(uint32(K)>>(uint(aI)%32))^K)&aJ*aK ^ K
			aL = 1
			aM = 572662306
			*(*int32)(unsafe.Add(a, uint32(H)+12)) = (int32(uint32(L)>>(uint(aL)%32))^L)&aM*I ^ L
			aN = (J ^ l<<(uint(n)%32)) & aB
			aO = J&65535 | l<<(uint(G)%32) ^ aN<<(uint(n)%32)
			aP = aO ^ aN
			N = (int32(uint32(aP)>>(uint(aF)%32))^aO)&aG*aH ^ aP
			O = (int32(uint32(N)>>(uint(aI)%32))^N)&aJ*aK ^ N
			*(*int32)(unsafe.Add(a, uint32(H)+8)) = (int32(uint32(O)>>(uint(aL)%32))^O)&aM*I ^ O
			if e != 0 {
				base.MemoryCopy(m, D, H+8+F, e)
			} else {
			}
			D = D + e
			E = E + 1
			d = d - e
			F = 0
			continue
			break
		}
	}
	m.StepsLeft = b
	return
}
func Fn8319(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c, y, g, i, X, f, z, h, Y, Z, A, aa, ab, ac, x int32
	var B, ad, ae, af, l, j, C, D, E, ag, n, k, F, G, H, I int32
	var J int32
	var K, L, o, ah, ai, N, O, aj, ak, P, al, Q, p, am, an, R int64
	var S, ao, ap, T, aq, U, V, d, q, r, s, t, u, v, w, e int64
	_ = ab
	W = m.G0
	c = W - 80
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l1)+560))
	if y != 0 {
		g = y
	} else {
		g = l1 - -64
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)+528))
	if 241 <= uint64(K) {
		i = c + 16
		X = m.G0
		f = X + -64
		m.G0 = f
		z = 64
		base.MemoryCopy(m, i, l1, z)
		h = *(*int32)(unsafe.Add(a, uint32(l1)+512))
		if uint32(z) <= uint32(h) {
			Y = *(*int32)(unsafe.Add(a, uint32(l1)+520))
			*(*int32)(unsafe.Add(a, uint32(f))) = Y
			Z = *(*int32)(unsafe.Add(a, uint32(l1)+536))
			A = l1 + 256
			aa = *(*int32)(unsafe.Add(a, uint32(l1)+540))
			m.StepsLeft = b - 1
			ab = Fn8315(m, i, f, Z, A, int32(uint32(h-1)>>6), g, aa)
			a = m.M
			b = m.StepsLeft
			ac = *(*int32)(unsafe.Add(a, uint32(l1)+512))
			B = A + ac + -64
		} else {
			x = 64 - h
			if x != 0 {
				base.MemoryCopy(m, f, l1+h+448, x)
			} else {
			}
			if h != 0 {
				base.MemoryCopy(m, x+f, l1+256, h)
			} else {
			}
			B = f
		}
		ad = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		m.StepsLeft = b - 1
		Fn8322(m, i, B, g+ad-7)
		a = m.M
		b = m.StepsLeft
		m.G0 = f - -64
		ae = *(*int32)(unsafe.Add(a, uint32(l1)+540))
		L = *(*int64)(unsafe.Add(a, uint32(l1)+528))
		af = m.G0
		l = af - 16
		m.G0 = l
		o = L * -7046029288634856825
		j = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if j != 64 {
				C = g + 11 + j
				D = 8
				ah = *(*int64)(unsafe.Add(a, uint32(C+D)))
				E = i + j
				ai = *(*int64)(unsafe.Add(a, uint32(E+D)))
				N = ah ^ ai
				O = 0
				aj = *(*int64)(unsafe.Add(a, uint32(C)))
				ak = *(*int64)(unsafe.Add(a, uint32(E)))
				P = aj ^ ak
				m.StepsLeft = b - 1
				Fn10625(m, l, N, O, P, O)
				a = m.M
				b = m.StepsLeft
				al = *(*int64)(unsafe.Add(a, uint32(l)+8))
				o = al ^ N*P + o
				j = j + 16
				continue
			}
			break
			break
		}
		m.G0 = l + 16
		Q = (int64(uint64(o)>>37) ^ o) * 1609587791953885689
		*(*int64)(unsafe.Add(a, uint32(c))) = int64(uint64(Q)>>32) ^ Q
		ag = m.G0
		n = ag - 16
		m.G0 = n
		p = L*-4417276706812531889 ^ -1
		k = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if k != 64 {
				F = g + ae - 11 + k
				G = 8
				am = *(*int64)(unsafe.Add(a, uint32(F+G)))
				H = i + k
				an = *(*int64)(unsafe.Add(a, uint32(H+G)))
				R = am ^ an
				S = 0
				ao = *(*int64)(unsafe.Add(a, uint32(F)))
				ap = *(*int64)(unsafe.Add(a, uint32(H)))
				T = ao ^ ap
				m.StepsLeft = b - 1
				Fn10625(m, n, R, S, T, S)
				a = m.M
				b = m.StepsLeft
				aq = *(*int64)(unsafe.Add(a, uint32(n)+8))
				p = aq ^ R*T + p
				k = k + 16
				continue
			}
			break
			break
		}
		m.G0 = n + 16
		U = (int64(uint64(p)>>37) ^ p) * 1609587791953885689
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(U)>>32) ^ U
	} else {
		I = l1 + 256
		J = base.I32_wrap_i64(K)
		V = *(*int64)(unsafe.Add(a, uint32(l1)+544))
		if base.B2i32(V == 0) == 0 {
			m.StepsLeft = b - 1
			Fn8320(m, c, I, J, V, 10879296)
			a = m.M
			b = m.StepsLeft
		} else {
			m.StepsLeft = b - 1
			Fn8320(m, c, I, J, 0, g)
			a = m.M
			b = m.StepsLeft
		}
	}
	d = *(*int64)(unsafe.Add(a, uint32(c)))
	q = 56
	r = 65280
	s = 40
	t = 16711680
	u = 24
	v = 4278190080
	w = 8
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d<<(uint(q)%64) | d&r<<(uint(s)%64) | (d&t<<(uint(u)%64) | d&v<<(uint(w)%64)) | (int64(uint64(d)>>(uint(w)%64))&v | int64(uint64(d)>>(uint(u)%64))&t | (int64(uint64(d)>>(uint(s)%64))&r | int64(uint64(d)>>(uint(q)%64))))
	e = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e<<(uint(q)%64) | e&r<<(uint(s)%64) | (e&t<<(uint(u)%64) | e&v<<(uint(w)%64)) | (int64(uint64(e)>>(uint(w)%64))&v | int64(uint64(e)>>(uint(u)%64))&t | (int64(uint64(e)>>(uint(s)%64))&r | int64(uint64(e)>>(uint(q)%64))))
	m.G0 = c + 80
	m.StepsLeft = b
	return
}
func Fn8380(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, g, t, u, v, w, f, h, x, l, y, n, z, A, o int32
	var d, e, B, p, C, D, i, E, F, G, H, I, J, K, L, N int32
	var O, P, q, Q, r, R, S, T, j, U, V, W, X, Y, Z, k int32
	var aa, ab, ac, ad, ae int32
	_, _, _, _, _, _, _ = z, E, I, R, U, Y, ad
	s = m.G0
	c = s - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	v = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	f = g - 16
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if x != 0 {
		goto d
	}
	q = h
e:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	r = 0
	m.StepsLeft = b - 1
	R = Fn527(m, r, r, 8577000, c)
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
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = c + 8
	m.StepsLeft = b - 1
	U = Fn4551(m, T, j)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Y = Fn4551(m, X, j)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn4385(m, g)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ad = Fn4551(m, ac, j)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
d:
	l = g - 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y&1 != 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	d = Fn10596(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto h
	}
i:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = c + 8
	m.StepsLeft = b - 1
	E = Fn4551(m, D, i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	I = Fn4551(m, H, i)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	m.StepsLeft = b - 1
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, f, c+28, i)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	q = P
	goto e
g:
	n = 0
	m.StepsLeft = b - 1
	z = Fn506(m, n, 8576945, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	base.MemoryCopy(m, p, o, d)
	goto i
}
func Fn8668(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, H, g, l, I, s, h, t, u, v, w, n, J, K, x int32
	var y, L, o, N, i, d, j, p, z, A, O, B, C, e, k, q int32
	var D, E, P, F, r, f, Q int32
	G = m.G0
	c = G - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = H + 1
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if g == 4 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l0 == -1 {
		goto e
	}
	switch g - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
		f = c
	}
a:
	if base.B2i32(i == 63)|base.B2i32(g != 1) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
j:
	m.StepsLeft = b - 1
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32))(m, c, (f-c)>>2, l2, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = i
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l == I {
		goto k
	}
	o = l
l:
	N = 255
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l2))) = o + 1
	goto c
k:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	h = 1
	t = l - s - 16
	u = int32(uint32(t) >> (uint(h) % 32))
	if uint32(u) <= uint32(h) {
		goto m
	}
	v = u
n:
	w = v + t
	m.StepsLeft = b - 1
	n = Fn4995(m, s, h, w, 17)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if n == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = n
	x = 16
	y = n + x
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = w + y
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = L - K + y - x
	goto l
m:
	v = h
	goto n
b:
	m.StepsLeft = b
	return
e:
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = i
		f = c | 4
		goto a
	}
	f = c
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 120
	*(*int64)(unsafe.Add(a, uint32(c))) = 150323855398
	e = c | 12
	k = 28
	q = 0
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= k {
		goto p
	}
	if q&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 48
	r = e + 4
r:
	*(*int32)(unsafe.Add(a, uint32(r))) = 59
	f = r + 4
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(c))) = 184683593813
	d = c | 8
	j = 28
	p = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= j {
		goto t
	}
	if p&1 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 48
	C = d + 4
v:
	f = C
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	f = c | 4
	goto a
t:
	z = int32(uint32(l0)>>(uint(j)%32)) & 15
	A = base.B2i32(z != 0) | p
	if A&1 != 0 {
		goto w
	}
	B = d
x:
	d = B
	j = j - 4
	p = A
	goto s
w:
	O = int32(*(*int8)(unsafe.Add(a, uint32(z)+uint32(_consts[117]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	B = d + 4
	goto x
u:
	C = d
	goto v
p:
	D = int32(uint32(l0)>>(uint(k)%32)) & 15
	E = base.B2i32(D != 0) | q
	if E&1 != 0 {
		goto y
	}
	F = e
z:
	e = F
	k = k - 4
	q = E
	goto o
y:
	P = int32(*(*int8)(unsafe.Add(a, uint32(D)+uint32(_consts[117]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	F = e + 4
	goto z
q:
	r = e
	goto r
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 63
	goto j
}
func Fn8713(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, w, c, k, l, x, f, y, z, n, o, A, p, q, r, s int32
	var B, C, t, g, e, D, E, F, G, h, i, H, I, J, K, L int32
	var j, N, O, P, u, Q, R, S, v, T, U int32
	d = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(k) {
		goto h
	}
	if k == 0 {
		t = d
		goto d
	}
	f = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	switch y - 1 {
	case 0:
		g = 0
		e = d
		goto c
	default:
	case 5:
		goto i
	case 6:
		goto j
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn689(m, f, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if o != 0 {
		j = o
		goto e
	}
	p = 9
	q = n
	r = f
	s = 27
k:
	m.StepsLeft = a - 1
	Fn672(m, p, q, 0, s, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
f:
	u = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if u == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(b, _consts[118]))
	if v != 0 {
		goto m
	}
g:
	*(*int32)(unsafe.Add(b, _consts[119])) = u
	U = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[118])) = U
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
e:
	N = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	O = Fn8715(m, j+16, N, c+12, c+8, 0, 1)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		goto b
	}
	goto f
c:
	if g|e == 0 {
		goto n
	}
	if e == 0 {
		j = g
		goto e
	}
	m.StepsLeft = a - 1
	K = Fn8714(m, e, c+12, c+8, 1)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != -1 {
		goto f
	}
	goto b
d:
	g = 0
	e = t
	goto c
i:
	C = *(*int32)(unsafe.Add(b, uint32(f)))
	g = C
	e = d
	goto c
h:
	l = 1
	m.StepsLeft = a - 1
	Fn671(m, 0, l)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		p = l
		q = d
		r = d
		s = 0
		goto k
	}
a:
	m.StepsLeft = a
	return
j:
	z = *(*int32)(unsafe.Add(b, uint32(f)))
	t = z
	goto d
n:
	D = *(*int32)(unsafe.Add(b, _consts[118]))
	E = *(*int32)(unsafe.Add(b, _consts[119]))
	m.StepsLeft = a - 1
	F = Fn4505(m)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	h = E
	i = D
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, uint32(i)))
	I = *(*int32)(unsafe.Add(b, uint32(H)+4))
	m.StepsLeft = a - 1
	Fn735(m, l1, I)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = h - 1
	i = i + 4
	goto o
l:
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4930(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn679(m, 1, 8528882, 0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn4930(m, v)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn8775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, v, c, g, w, n, x, y, z, A, B, C, o, p, D int32
	var q, E, r, F, G, H, I, e, J, K, d, h, L, s, N, O int32
	var f, i, P, Q, R, S, T, t, U, u, V, j int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if k == 10 {
		goto h
	}
	c = l0
	g = k
i:
	switch g&255 - 6 {
	case 0:
		goto j
	case 1, 2:
		goto k
	default:
		j = 0
	}
b:
	m.StepsLeft = b
	return j
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	c = l + 8
	g = v
	goto i
a:
	m.StepsLeft = b
	return 0
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if C != 0 {
		goto l
	}
	q = g
m:
	switch q&255 - 7 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if T == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = U & -33
	goto a
j:
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = 2
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1+w<<(uint(n)%32)))) = x + 16
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(l2+y<<(uint(n)%32)))) = A
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = B + 1
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = V & -33
	j = 1
	goto b
d:
	if e == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = K
	h = J
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L&4 != 0 {
		goto r
	}
	s = d + 24
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if N != 12 {
		f = d
		i = s
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	f = O
	i = s
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if P == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Q = Fn8775(m, f, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto g
	}
	if Q == 0 {
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if S != 0 {
		goto p
	}
f:
	d = i
	h = h - 1
	goto q
o:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(r)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+56))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto g
	}
	e = H
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	e = E
	goto d
l:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p&32 != 0 {
		j = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p | 32
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	q = D
	goto m
g:
	m.StepsLeft = b
	return 0
r:
	f = d
	i = d + 16
	goto e
}
func Fn8831(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn4529(m, l0, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = s
	B = *(*int32)(unsafe.Add(b, _consts[94]))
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
	H = Fn8832(m, l1, l0)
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
func Fn8832(m *base.Module, l0 int32, l1 int32) int32 {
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
	au = *(*int32)(unsafe.Add(b, _consts[94]))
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
	l = aq - 56
	goto s
u:
	X = 1
	goto v
w:
	m.StepsLeft = a - 1
	Fn8831(m, l1, l0)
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
func Fn8886(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, f, n, o, d, aa, p, I, ab, ac, J, ad, A, h, B, ae int32
	var K, q, C, af, ag, r, D, ah, ai, s, L, i, aj, ak, c, al int32
	var am, an, ao, N, ap, aq, O, P, ar, as, E, j, F, at, Q, t int32
	var G, au, av, u, H, aw, ax, v, ay, R, S, az, aA, w, x, T int32
	var aB, U, aC, V, aD, aE, l, y, W, aF, z, aG, X, aH, aI, aJ int32
	var aK, e, aL, aM, aN, aO, aP, Y, aQ, k, aR, aS, aT, g int32
	var aU int64
	_ = ar
	Z = m.G0
	f = Z - 16
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	o = n - 56
	m.StepsLeft = b - 1
	d = Fn8817(m, o)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	p = n - 36
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if I == -1 {
		goto m
	}
	J = I
n:
	ad = *(*int32)(unsafe.Add(a, _consts[94]))
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	h = *(*int32)(unsafe.Add(a, uint32(ad+J*12+4)))
	if uint32(h) < uint32(A) {
		goto o
	}
	B = h
p:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = ae & 4
	if K != 0 {
		goto q
	}
	r = h
	D = h*24 + 8
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == B {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+D))))
	if ai != 0 {
		s = r
		goto j
	}
	r = r + 1
	D = D + 24
	goto r
b:
	m.StepsLeft = b
	return 0
m:
	m.StepsLeft = b - 1
	Fn8831(m, d, o)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	J = ac
	goto n
e:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if al != 1 {
		g = c
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if am == 10 {
		g = c
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n-48))))
	if an != 8 {
		g = c
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n-29))))
	if ao&3 != 0 {
		g = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N == -1 {
		goto s
	}
	O = N
t:
	P = 12
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[94]))
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	j = *(*int32)(unsafe.Add(a, uint32(as+O*P+4)))
	if uint32(j) < uint32(E) {
		goto u
	}
	F = j
v:
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = at & 4
	if Q != 0 {
		goto w
	}
	u = j
	H = j*24 + 8
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == F {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+H))))
	if ax != 0 {
		v = u
		goto k
	}
	u = u + 1
	H = H + 24
	goto x
g:
	if i == 0 {
		goto y
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aj != 12 {
		c = i
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	c = ak
	goto e
o:
	B = A
	goto p
d:
	i = 0
	goto g
j:
	if uint32(A) <= uint32(s) {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if K != 0 {
		goto z
	}
	i = L + s*24
	goto g
q:
	q = h
	C = h<<4 | 8
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == B {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+C))))
	if ag != 0 {
		s = q
		goto j
	}
	q = q + 1
	C = C + 16
	goto A
z:
	i = L + s<<4
	goto g
y:
	c = 0
	goto e
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
s:
	m.StepsLeft = b - 1
	Fn8831(m, d, o)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	O = aq
	goto t
h:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	w = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = 0
	aB = m.G0
	U = aB - 16
	m.G0 = U
	aC = *(*int32)(unsafe.Add(a, uint32(w)+112))
	if aC != 0 {
		goto B
	}
C:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if aD != 0 {
		e = T
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aE == 0 {
		e = T
		goto c
	}
	e = -1
c:
	m.G0 = U + 16
	if e == 0 {
		g = c
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aL&33554431 == 0 {
		g = c
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aM&128 != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	k = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 111669149697
	aU = *(*int64)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	m.StepsLeft = b - 1
	Fn3271(m, k+24, e)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	g = c
	goto a
u:
	F = E
	goto v
f:
	goto h
k:
	if uint32(E) <= uint32(v) {
		goto f
	}
	if Q != 0 {
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = ay + v*24
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if S != 0 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, 0)) = az
G:
	goto h
w:
	t = j
	G = j<<4 | 8
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == F {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+G))))
	if av != 0 {
		v = t
		goto k
	}
	t = t + 1
	G = G + 16
	goto H
E:
	*(*int32)(unsafe.Add(a, 0)) = v
	goto G
F:
	*(*int32)(unsafe.Add(a, uint32(f+P))) = S
	goto h
I:
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if y&14 == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, _consts[61]))
	if W == 0 {
		goto J
	}
	z = W
K:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aG == z {
		goto i
	}
	if y&8 != 0 {
		goto L
	}
M:
	if y&4 != 0 {
		goto N
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	m.StepsLeft = b - 1
	aK = Fn4392(m, aJ, z)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		goto l
	}
i:
	e = l
	goto c
B:
	m.StepsLeft = b - 1
	V = Fn4503(m, w+88, x)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto I
	}
	goto C
l:
	e = -1
	goto c
J:
	m.StepsLeft = b - 1
	aF = Fn3199(m)
	a = m.M
	b = m.StepsLeft
	z = aF
	goto K
L:
	m.StepsLeft = b - 1
	X = Fn4391(m, z, w, x)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto O
	}
	if y&1 != 0 {
		goto i
	}
	goto M
O:
	e = X
	goto c
N:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aH != w {
		e = 0
		goto c
	}
	goto l
D:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aP
	Y = 0
	m.StepsLeft = b - 1
	Fn4470(m, Y, 8620357, f)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	g = Y
	goto a
}
func Fn9017(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, r, j, s, t, u, g, v, w, x, y, z, k, A, B, l int32
	var h, C, e, D, E, n, F, G, f, H, c, I, o, J, K, L int32
	var N, d, O, p, P, Q, R, S int32
	var q int64
	i = l0 - 120
	m.StepsLeft = b - 1
	Fn8930(m, i)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0-96)))
	if j != 0 {
		goto g
	}
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0-112))))
	if t != 0 {
		goto i
	}
j:
	g = l0 - 48
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v != 7 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	m.StepsLeft = b - 1
	Fn99(m, w)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0-32))))
	if y == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0-40)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k&-2 == 2 {
		goto k
	}
	l = k
l:
	if l&-2 != 8 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if h != 0 {
		goto m
	}
n:
	e = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if e == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	n = E - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G&-2 != 10 {
		goto f
	}
	f = l0 - 40
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if c == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	o = I - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn708(m, f)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if d == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	p = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4630(m, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(f))) = q
f:
	m.StepsLeft = b - 1
	Fn4360(m, l0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn99(m, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	Fn4647(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn4647(m, l0-16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	l = B
	goto l
m:
	C = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C - 1
	goto n
o:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
p:
	m.StepsLeft = b - 1
	Fn4369(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9042(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, G, q, l, H, r, I, d, J, n, g, s, t, h, u, o int32
	var K, L, v, N, w, O, i, j, x, c, P, y, z, p, A, B int32
	var Q, k, e, f, R, C, S, T, U, D, V, W, X, E, Y, Z int32
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = q - 4152
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	d = Fn9027(m, q-4168)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = O
	j = w + 16
b:
	x = 0
	m.StepsLeft = b - 1
	c = Fn1590(m, j, i, x, x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = c + 16
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = z
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == 0 {
		goto i
	}
	A = p - 1
	B = A + y
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if Q != 46 {
		p = A
		goto h
	}
	k = B
j:
	if k != 0 {
		goto k
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	E = X - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	Z = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
d:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn670(m)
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
f:
	r = 0
	m.StepsLeft = b - 1
	Fn4470(m, r, 8576671, r)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	s = *(*int32)(unsafe.Add(a, uint32(n)+12))
	t = base.B2i32(g != 0) & base.B2i32(uint32(g) < uint32(s))
	if t != 0 {
		goto l
	}
	h = n + 16
m:
	if t != 0 {
		goto n
	}
	u = 0
o:
	o = s + u
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		i = o
		j = h
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	v = L - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		i = o
		j = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = o
	j = h
	goto b
l:
	h = n + g + 17
	goto m
n:
	u = g ^ -1
	goto o
i:
	k = 0
	goto j
k:
	e = z + (k - y ^ -1)
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	C = f + 16
	if e != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(e+C))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	D = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return
p:
	base.MemoryCopy(m, C, k+1, e)
	goto q
}
func Fn9116(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, d, b, f, p, q, r, s, t, g, u, h, v, i, w, x int32
	var y, j, k, z, A, B, l, C, n, D, E, F, G, o, H int32
	e = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f-4059))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f-4060))))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-48))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(d+-44))) = d + -24
	*(*int32)(unsafe.Add(a, uint32(d+-40))) = d + -28
	*(*int32)(unsafe.Add(a, uint32(b))) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + -8
	m.StepsLeft = c - 1
	s = Fn709(m, r, 8626182, b)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	g = f - 4128
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if i != 0 {
		goto d
	}
	j = q
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k != 0 {
		goto f
	}
	l = p
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m.StepsLeft = c - 1
	n = Fn9113(m, C, f-4168, 4)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if n == -500 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.StepsLeft = c - 1
	o = Fn3104(m, E, F, base.I32_extend8_s(j), base.I32_extend8_s(l), n, G)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if o < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	h = 0
	m.StepsLeft = c - 1
	Fn4470(m, h, 8576671, h)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 1 {
		y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		j = y
		goto e
	}
	m.StepsLeft = c - 1
	Fn679(m, 2, 8470330, 0)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if z == 1 {
		B = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		l = B
		goto g
	}
	m.StepsLeft = c - 1
	Fn679(m, 3, 8470330, 0)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn9126(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, J, c, n, o, p, K, e, L, N, q, r, O, f, g, h int32
	var i, P, Q, s, t, u, j, v, R, S, w, x, y, z, A, B int32
	var C, T, D, E, U, F, k, G, H, l, I, V int32
	d = 0
	J = m.G0
	c = J - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto h
	}
	e = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 6 {
		goto i
	}
	q = 1
	m.StepsLeft = b - 1
	r = Fn689(m, e, q)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if r != 0 {
		f = r
		goto c
	}
	w = e
	x = q
	y = 4
j:
	z = y
	A = w
	B = 9
	C = x
k:
	m.StepsLeft = b - 1
	Fn672(m, B, C, 0, z, A)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	I = Fn3130(m, H, f+16, l)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if I < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
e:
	if l != 0 {
		goto l
	}
	goto d
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k < 0 {
		goto d
	}
	if uint32(k) < uint32(h) {
		goto n
	}
	G = h
o:
	H = F
	l = G
	goto e
g:
	E = 0
	m.StepsLeft = b - 1
	Fn4470(m, E, 8576671, E)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
p:
	D = *(*int32)(unsafe.Add(a, uint32(n-4128)))
	if D != 0 {
		F = D
		goto f
	}
	goto g
h:
	p = 1
	m.StepsLeft = b - 1
	Fn671(m, p, 2)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		z = 0
		A = d
		B = p
		C = d
		goto k
	}
a:
	m.StepsLeft = b
	return
c:
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != g {
		goto q
	}
	u = g
r:
	j = *(*int32)(unsafe.Add(a, uint32(n-4128)))
	if j == 0 {
		goto g
	}
	if u != 0 {
		H = j
		l = h
		goto e
	}
	F = j
	goto f
i:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	f = N
	goto c
s:
	v = 2
	m.StepsLeft = b - 1
	R = Fn696(m, i, c+12, v)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto p
	}
	w = i
	x = v
	y = 1
	goto j
q:
	i = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch P - 1 {
	case 0:
		s = g
		t = 0
	default:
		goto s
	case 3:
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	u = s
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	s = 0
	t = Q
	goto u
n:
	G = k
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn9319(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, J, c, n, K, o, L, p, N, q, r, s, t, O, e, d int32
	var P, Q, R, u, S, T, j, U, V, W, v, X, w, Y, x, y int32
	var h, Z, aa, f, ab, ac, ad, z, ae, af, ag, ah, ai, aj, ak, A int32
	var al, am, k, an, ao, ap, B, aq, C, ar, D, E, i, as, at, g int32
	var au, av, aw, F, ax, ay, az, G, H, aA, aB, aC, aD, I, aE, aF int32
	var aG, aH, aI int32
	_, _, _, _, _, _ = S, ae, al, ax, aE, aH
	l = 0
	J = m.G0
	c = J - 80
	m.G0 = c
	n = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != n {
		goto g
	}
	p = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 7 {
		goto h
	}
	q = 9
	r = p
	s = 6
	t = 1
i:
	m.StepsLeft = b - 1
	Fn672(m, q, t, 0, s, r)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if P != 2 {
		goto j
	}
	j = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if U&4 != 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = w + (Y|j)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == -1 {
		goto c
	}
	h = y + w
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if j == Z {
		goto m
	}
n:
	x = h + 12
	goto l
g:
	o = 1
	m.StepsLeft = b - 1
	Fn671(m, o, o)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		q = n
		r = l
		s = l
		t = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
j:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = R
	u = 0
	m.StepsLeft = b - 1
	S = Fn527(m, u, u, 8425940, c - -64)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
o:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn717(m, e, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if ai != 0 {
		goto p
	}
	k = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if an&4 != 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = C + (ar|k)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == -1 {
		goto d
	}
	i = E + C
	as = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if k == as {
		goto s
	}
t:
	D = i + 12
	goto r
u:
	if f != 0 {
		goto v
	}
w:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	z = 0
	m.StepsLeft = b - 1
	ae = Fn527(m, z, z, 8425940, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
e:
	goto u
c:
	f = 0
	goto e
k:
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(V) <= uint32(j) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = W + 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if X != 0 {
		f = v
		goto e
	}
	goto c
m:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aa == 0 {
		f = h
		goto e
	}
	goto n
v:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ab == 7 {
		goto o
	}
	goto w
p:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ak
	A = 0
	m.StepsLeft = b - 1
	al = Fn527(m, A, A, 8425940, c+48)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
x:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	G = 16
	H = e - G
	m.StepsLeft = b - 1
	aA = Fn9320(m, az, H, l0+G, 1)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if aG != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	aH = Fn9289(m, H, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
z:
	if g != 0 {
		goto A
	}
B:
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	F = 0
	m.StepsLeft = b - 1
	ax = Fn527(m, F, F, 8425940, c+16)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
f:
	goto z
d:
	g = 0
	goto f
q:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ao) <= uint32(k) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = ap + 16
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if aq != 0 {
		g = B
		goto f
	}
	goto d
s:
	at = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if at == 0 {
		g = i
		goto f
	}
	goto t
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if au == 7 {
		goto x
	}
	goto B
y:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aD
	I = 0
	m.StepsLeft = b - 1
	aE = Fn527(m, I, I, 8425940, c+32)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9322(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, I, c, o, J, p, K, q, L, r, s, t, u, N, d, e int32
	var j, O, P, Q, R, S, v, T, U, k, V, W, X, w, Y, x int32
	var Z, y, z, h, aa, ab, f, ac, ad, ae, A, af, ag, ah, ai, aj int32
	var ak, al, B, am, an, l, ao, ap, aq, C, ar, D, as, E, F, i int32
	var at, au, g, av, aw, ax, G, ay, az, aA, aB, aC, aD, aE, H, aF int32
	var aG, aH, aI int32
	_, _, _, _, _, _ = T, af, am, ay, aF, aH
	n = 0
	I = m.G0
	c = I - 80
	m.G0 = c
	o = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != o {
		goto g
	}
	q = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 7 {
		goto h
	}
	r = 9
	s = q
	t = 6
	u = 1
i:
	m.StepsLeft = b - 1
	Fn672(m, r, u, 0, t, s)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
h:
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = e - 16
	m.StepsLeft = b - 1
	O = Fn9289(m, j, 1)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if Q != 2 {
		goto j
	}
	k = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if V&4 != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = x + (Z|k)<<2
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == -1 {
		goto c
	}
	h = z + x
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if k == aa {
		goto m
	}
n:
	y = h + 12
	goto l
g:
	p = 1
	m.StepsLeft = b - 1
	Fn671(m, p, p)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		r = o
		s = n
		t = n
		u = 0
		goto i
	}
a:
	m.StepsLeft = b
	return
j:
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = S
	v = 0
	m.StepsLeft = b - 1
	T = Fn527(m, v, v, 8425940, c - -64)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
o:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn717(m, e, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if aj != 0 {
		goto p
	}
	l = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ao&4 != 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = D + (as|l)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto d
	}
	i = F + D
	at = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if l == at {
		goto s
	}
t:
	E = i + 12
	goto r
u:
	if f != 0 {
		goto v
	}
w:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	A = 0
	m.StepsLeft = b - 1
	af = Fn527(m, A, A, 8425940, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
e:
	goto u
c:
	f = 0
	goto e
k:
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(W) <= uint32(k) {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = X + 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if Y != 0 {
		f = w
		goto e
	}
	goto c
m:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ab == 0 {
		f = h
		goto e
	}
	goto n
v:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ac == 7 {
		goto o
	}
	goto w
p:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = al
	B = 0
	m.StepsLeft = b - 1
	am = Fn527(m, B, B, 8425940, c+48)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
x:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	aB = Fn9320(m, aA, j, l0+16, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	aH = Fn9289(m, j, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
z:
	if g != 0 {
		goto A
	}
B:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ax
	G = 0
	m.StepsLeft = b - 1
	ay = Fn527(m, G, G, 8425940, c+16)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
f:
	goto z
d:
	g = 0
	goto f
q:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ap) <= uint32(l) {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = aq + 16
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ar != 0 {
		g = C
		goto f
	}
	goto d
s:
	au = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if au == 0 {
		g = i
		goto f
	}
	goto t
A:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if av == 7 {
		goto x
	}
	goto B
y:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	H = 0
	m.StepsLeft = b - 1
	aF = Fn527(m, H, H, 8425940, c+32)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9431(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, d, W, X, Y, Z, aa, w, ab, ac, i, ad, ae, af, ag, e int32
	var j, k, l, x, ah, y, z, f, g, A, B, n, o, C, D, E int32
	var p, F, G, q, r, H, I, J, s, K, L, t, u, N, O, P int32
	var v, Q, R, h, S, T, c, ai, U, aj, ak int32
	var al int64
	_ = aj
	V = m.G0
	d = V - 16
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	X = Fn709(m, W, 8613439, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == -1 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if w == 0 {
		goto e
	}
	if 4 < uint32(w) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn9559(m)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, _consts[120]))
	af = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+20))
	e = af
	j = ag
	k = ae
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if l != 0 {
		goto h
	}
	T = k
i:
	e = e + (ad<<1&8 ^ 24)
	j = j - 1
	k = T
	goto g
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
a:
	ai = *(*int32)(unsafe.Add(a, _consts[121]))
	U = 0
	m.StepsLeft = b - 1
	aj = Fn527(m, ai, U, c, U)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto c
e:
	c = 8642695
	goto a
f:
	c = 8642553
	goto a
h:
	if l == 10 {
		goto j
	}
	y = e
	z = l
k:
	if z != 6 {
		goto l
	}
	f = 8642974
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch A - 11 {
	case 0:
		goto m
	case 1, 2, 3:
		c = f
		goto a
	case 4:
		goto n
	default:
	}
	if A != 8 {
		c = f
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if al != 5065499905268664400 {
		c = f
		goto a
	}
	h = 1
d:
	S = h | k
	*(*int32)(unsafe.Add(a, _consts[120])) = S
	T = S
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	y = x + 8
	z = ah
	goto k
l:
	c = 8642831
	goto a
n:
	t = g + 16
	u = 8643311
	N = 15
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O == P {
		goto p
	}
	R = O - P
q:
	if R != 0 {
		c = f
		goto a
	}
	h = 8
	goto d
m:
	B = g + 16
	n = B
	o = 8637323
	C = 11
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if D == E {
		goto s
	}
	G = D - E
t:
	if G == 0 {
		h = 2
		goto d
	}
	q = B
	r = 8643102
	H = 11
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if I == J {
		goto v
	}
	L = I - J
w:
	if L != 0 {
		c = f
		goto a
	}
	h = 4
	goto d
s:
	p = 1
	F = C - p
	if F != 0 {
		n = n + p
		o = o + p
		C = F
		goto r
	}
	G = 0
	goto t
v:
	s = 1
	K = H - s
	if K != 0 {
		q = q + s
		r = r + s
		H = K
		goto u
	}
	L = 0
	goto w
p:
	v = 1
	Q = N - v
	if Q != 0 {
		t = t + v
		u = u + v
		N = Q
		goto o
	}
	R = 0
	goto q
}
func Fn9455(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, H, I, J, q, K, L, f, i, N, r, O, P, s, Q int32
	var R, t, S, T, U, V, u, W, X, Y, Z, v, w, d, x, aa int32
	var ab, j, k, ac, y, l, z, g, h, ad, A, ae, af, B, n, C int32
	var o, p, D, E, ag, ah, ai, aj, ak, F, al, am, an, ao, ap, G int32
	var aq, ar, as, at, au int32
	_, _, _, _, _, _, _ = O, S, Y, aa, ai, ao, ar
	e = m.G0
	c = e + -64
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e + -4
	m.StepsLeft = b - 1
	I = Fn709(m, H, 8632701, e+-16)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int32)(unsafe.Add(a, uint32(q)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	f = q - L
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto g
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(i)+236)))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if s&128|base.B2i32(Q != 1) == 0 {
		goto h
	}
	if s&256 == 0 {
		v = i
		goto c
	}
	m.StepsLeft = b - 1
	U = Fn9380(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if U != -1 {
		v = u
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	X = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	Y = Fn527(m, X, 0, 8539552, e+-32)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
g:
	N = *(*int32)(unsafe.Add(a, _consts[123]))
	r = 0
	m.StepsLeft = b - 1
	O = Fn527(m, N, r, 8424986, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
h:
	R = *(*int32)(unsafe.Add(a, _consts[124]))
	t = 0
	m.StepsLeft = b - 1
	S = Fn527(m, R, t, 8394831, t)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
c:
	w = v + 36
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x == 0 {
		goto i
	}
	j = x
j:
	k = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(k+(ac|j)<<2)))
	if y == -1 {
		goto d
	}
	l = y + k
	z = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if z == d {
		o = l
		goto e
	}
	g = l
	h = z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ad != j) != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A != ae {
		goto f
	}
	m.StepsLeft = b - 1
	af = Fn10583(m, h+16, d+16, A)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		o = g
		goto e
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B == -1 {
		goto d
	}
	n = B + k
	C = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if C != d {
		g = n
		h = C
		goto k
	}
	o = n
e:
	p = o
l:
	if p != 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	ai = Fn527(m, ah, 0, 8581555, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
n:
	ak = E | 6
	*(*uint16)(unsafe.Add(a, uint32(D)+106)) = uint16(ak)
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(F)+236)))
	am = al | 2
	*(*uint16)(unsafe.Add(a, uint32(F)+236)) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	ao = Fn9547(m, an, e+-8)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if G != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	m.StepsLeft = b - 1
	aa = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = ab
	goto j
d:
	p = 0
	goto l
m:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D)+106)))
	if E&4 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	aq = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	ar = Fn527(m, aq, 0, 8461360, e+-48)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn4930(m, at)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9508(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, h, t, u, f, d, v, i, w, x, y, z, A int32
	var B, C, D, E, j, F, G, e, H, I, k, J, K, L, N, O int32
	var P, Q, R, S, l, T, n, U, V, W, X, Y, Z, o, aa, ab int32
	var ac, g, ad, ae, p, af int32
	_, _, _, _, _ = w, D, P, Y, aa
	q = m.G0
	c = q - 48
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	f = h - u
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+106)))
	if y&8 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn9363(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	e = j
g:
	m.StepsLeft = b - 1
	H = Fn9382(m, e, c+44, 0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	l = Fn9365(m, e, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l == 0 {
		goto i
	}
	o = 0
	m.StepsLeft = b - 1
	aa = Fn9370(m, e, o, o)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	g = Fn3145(m, l, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if g != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	af = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	v = *(*int32)(unsafe.Add(a, _consts[123]))
	i = 0
	m.StepsLeft = b - 1
	w = Fn527(m, v, i, 8425037, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	z = *(*int32)(unsafe.Add(a, uint32(d)+88))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A
	C = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	D = Fn527(m, C, 0, 8392505, c+32)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	e = G
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(k)+88))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(k)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	N = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	O = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	P = Fn527(m, O, 0, 8460477, c+16)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn4930(m, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
i:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	U = *(*int32)(unsafe.Add(a, uint32(n)+88))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(n)+48))
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	X = *(*int32)(unsafe.Add(a, _consts[123]))
	m.StepsLeft = b - 1
	Y = Fn527(m, X, 0, 8715678, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ae&64 != 0 {
		goto k
	}
	p = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	goto b
k:
	p = 6
	goto l
}
func Fn9579(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, q, r, s, t, u, i, v, d, e, f, w, x, j, y, z int32
	var A, g, k, B, C, D, l, E, F, G, n, H, I, c, o, J int32
	var p, K, L int32
	_, _ = y, B
	h = 1
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(h)
	q = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if q == h {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, _consts[127]))
	if c != 0 {
		goto f
	}
g:
	L = 1
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(L)
	m.StepsLeft = b
	return 0
d:
	r = 0
	*(*uint8)(unsafe.Add(a, _consts[129])) = uint8(r)
	m.StepsLeft = b - 1
	Fn4563(m, 12724152)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = 8
	m.StepsLeft = b - 1
	Fn4563(m, 12724104)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = 8
	m.StepsLeft = b - 1
	Fn4563(m, 12724060)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = 8
	i = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = i
	v = *(*int32)(unsafe.Add(a, _consts[133]))
	if v == i {
		goto c
	}
	d = 0
	e = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, _consts[133]))
	w = *(*int32)(unsafe.Add(a, _consts[134]))
	if uint32(w) <= uint32(e) {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(f+d)))
	if j != 0 {
		goto j
	}
	g = f
k:
	k = *(*int32)(unsafe.Add(a, uint32(g+d+4)))
	if k != 0 {
		goto l
	}
	l = g
m:
	E = *(*int32)(unsafe.Add(a, uint32(l+d+8)))
	m.StepsLeft = b - 1
	Fn4930(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		d = d + 12
		e = e + 1
		goto h
	}
a:
	m.StepsLeft = b
	return 0
c:
	G = 0
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(G)
	n = *(*int32)(unsafe.Add(a, _consts[135]))
	if n != 0 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, _consts[135])) = 0
	I = 0
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(I)
	goto e
i:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = 0
	goto c
j:
	m.StepsLeft = b - 1
	y = Fn3120(m, j, 3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[133]))
	g = A
	goto k
l:
	m.StepsLeft = b - 1
	B = Fn3120(m, k, 3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[133]))
	l = D
	goto m
n:
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto o
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto p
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
	*(*int32)(unsafe.Add(a, _consts[127])) = 0
	goto g
p:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn9630(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, v, w, g, l, x, y, n, z, A, B, C, D, E int32
	var j, F, G, c, e, H, I, J, h, K, L, f, N, o, p, q int32
	var r, O, P, k, Q, i, R, s int32
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if g == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	m.StepsLeft = b - 1
	Fn9587(m, d+8, A, B, C, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, _consts[81]))
	i = Q
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R&64 != 0 {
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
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
	y = *(*int32)(unsafe.Add(a, _consts[137]))
	if x == y {
		goto b
	}
	goto l
h:
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(j+F)+16)) = uint8(G)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(H) <= uint32(e) {
		goto m
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn4983(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L & -513
	k = h
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	i = k
	goto c
m:
	i = c
	goto c
d:
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if O&64 != 0 {
		k = f
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = P - 1
	k = f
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
func Fn9668(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, d, v, w, k, l, n, x, y, o, z, A, B, i, C, D int32
	var c, e, E, F, G, g, H, I, f, J, p, q, r, s, K, L int32
	var j, N, h, O, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if l == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(k-12)))
	m.StepsLeft = b - 1
	Fn9586(m, d+8, l, A, 8762000)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, _consts[81]))
	h = N
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if O&64 != 0 {
		goto i
	}
	t = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
b:
	m.G0 = d + 16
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
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto k
	}
l:
	o = 0
	m.StepsLeft = b - 1
	Fn4470(m, o, 8425164, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(n)+16))
	y = *(*int32)(unsafe.Add(a, _consts[137]))
	if x == y {
		goto b
	}
	goto l
h:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(i+C)+16)) = uint8(D)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(E) <= uint32(e) {
		goto m
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn4983(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I & -513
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
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(p) {
		goto n
	}
	q = p
o:
	r = q + 1
	if r != 0 {
		goto p
	}
q:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		j = f
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L - 1
	j = f
	goto e
n:
	q = e
	goto o
p:
	s = 16
	base.MemoryCopy(m, f+s, c+s, r)
	goto q
i:
	t = 6
	goto j
}
func Fn9669(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, D, E, F, d, n, G, H, o, I, p, J, K, L int32
	var N, O, P, q, Q, r, R, s, e, f, S, t, u, j, k, v int32
	var w, T, U, x, h, y, i, z, V, A, W, g, l, X, Y, Z int32
	var aa, ab, ac, ad, ae int32
	_, _ = O, ad
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	D = Fn709(m, C, 8718456, c+16)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == -1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(F-16)))
	if d == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&64 != 0 {
		goto f
	}
	if p&16 != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if r == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	e = *(*int32)(unsafe.Add(a, uint32(s)+16))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != f {
		goto i
	}
	g = s
	l = e
j:
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if l != X {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if Y&4 == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto k
	}
l:
	o = 0
	m.StepsLeft = b - 1
	Fn4470(m, o, 8425164, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(n)+16))
	H = *(*int32)(unsafe.Add(a, _consts[137]))
	if G == H {
		goto a
	}
	goto l
f:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	N = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	O = Fn527(m, N, 0, 8701435, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn180(m, l1, d, q, q, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
h:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8452526, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
m:
	ac = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	ad = Fn506(m, ac, 8496700, 0)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if S&1 != 0 {
		goto n
	}
	x = e
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(h == f)
	if h == f {
		i = y
		goto c
	}
	if h != 0 {
		x = h
		goto o
	}
	i = y
c:
	z = i
p:
	if z == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(A)+16))
	g = A
	l = W
	goto j
n:
	t = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if t == 0 {
		goto q
	}
	u = t + 1
	j = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = u - 1
	v = 0
	w = base.B2i32(k != v)
	if k == v {
		i = w
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+288))
	U = *(*int32)(unsafe.Add(a, uint32(T+j)))
	if U != f {
		u = k
		j = j + 4
		goto r
	}
	i = w
	goto c
q:
	z = 0
	goto p
d:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn180(m, l1, d, aa, l, g)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn9722(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, w, x, i, l, n, y, z, o, A, B, C, p, D, j int32
	var E, F, c, e, G, H, I, g, J, K, f, L, q, r, s, t int32
	var N, O, k, P, h, Q, u int32
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if l == 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i-24))))
	if B != 0 {
		goto h
	}
	p = 0
i:
	m.StepsLeft = b - 1
	Fn9723(m, d+8, l, p, 8762000)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, _consts[81]))
	h = P
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Q&64 != 0 {
		goto k
	}
	u = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto m
	}
n:
	o = 0
	m.StepsLeft = b - 1
	Fn4470(m, o, 8425164, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(n)+16))
	z = *(*int32)(unsafe.Add(a, _consts[137]))
	if y == z {
		goto b
	}
	goto n
h:
	C = *(*int32)(unsafe.Add(a, uint32(i-32)))
	p = C
	goto i
j:
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(j+E)+16)) = uint8(F)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(G) <= uint32(e) {
		goto o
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
	g = Fn4983(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K & -513
	k = g
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	h = k
	goto c
o:
	h = c
	goto c
d:
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(q) {
		goto p
	}
	r = q
q:
	s = r + 1
	if s != 0 {
		goto r
	}
s:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if N&64 != 0 {
		k = f
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = O - 1
	k = f
	goto e
p:
	r = e
	goto q
r:
	t = 16
	base.MemoryCopy(m, f+t, c+t, s)
	goto s
k:
	u = 6
	goto l
}
func Fn9776(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ag, g, z, ah, A, ai, B, c, C, d, D, h, aj, E, F int32
	var o, p, G, H, ak, al, I, i, J, j, K, am, L, an, q, N int32
	var ao, O, P, ap, r, s, t, u, v, aq, Q, R, S, T, ar, k int32
	var U, as, at, au, av, e, aw, f, V, ax, ay, W, az, aA, X, Y int32
	var w, x, Z, aa, aB, aC, ab, l, ac, n, ad, ae, af int32
	_ = au
	y = 0
	ag = m.G0
	g = ag - 16
	m.G0 = g
	z = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah != z {
		goto j
	}
	c = l0 + 48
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
	N = Fn689(m, c, q)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if N != 0 {
		k = N
		goto c
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[138]))
	if P == O {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(P)+4))
	r = ap + 16
	s = 5
	t = c
	u = q
	v = 0
f:
	m.StepsLeft = b - 1
	Fn672(m, s, u, r, v, t)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
g:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(aw-16)))
	if f == 0 {
		goto o
	}
	if f == e {
		goto p
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aA&1 != 0 {
		goto q
	}
	ab = f
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(l == e)
	if l == e {
		n = ac
		goto d
	}
	if l != 0 {
		ab = l
		goto r
	}
	n = ac
d:
	ad = n
s:
	if ad != 0 {
		goto t
	}
	ae = 2
u:
	af = ae
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = af
	goto b
c:
	m.StepsLeft = b - 1
	U = Fn3210(m, k)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if U != 0 {
		e = U
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	at = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	au = Fn527(m, at, 0, 8406213, g)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(R-16)))
	if S != 0 {
		e = S
		goto g
	}
	T = 0
	m.StepsLeft = b - 1
	Fn4470(m, T, 8425096, T)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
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
	ai = m.ExcPending
	if ai == 0 {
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
	d = *(*int32)(unsafe.Add(a, _consts[138]))
	if d == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if h == d {
		R = D
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aj&1 != 0 {
		goto w
	}
	I = h
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(i == d)
	if i == d {
		j = J
		goto e
	}
	if i != 0 {
		I = i
		goto x
	}
	j = J
e:
	K = j
y:
	if K != 0 {
		goto i
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	L = am
	goto l
w:
	E = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if E == 0 {
		goto z
	}
	F = E + 1
	o = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = F - 1
	G = 0
	H = base.B2i32(p != G)
	if p == G {
		j = H
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+288))
	al = *(*int32)(unsafe.Add(a, uint32(ak+o)))
	if al != d {
		F = p
		o = o + 4
		goto A
	}
	j = H
	goto e
z:
	K = 0
	goto y
m:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	k = an
	goto c
n:
	r = O
	s = 9
	t = c
	u = q
	v = 34
	goto f
o:
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	if V != 0 {
		goto B
	}
C:
	W = 0
	m.StepsLeft = b - 1
	Fn4470(m, W, 8425164, W)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
B:
	ax = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ay = *(*int32)(unsafe.Add(a, _consts[137]))
	if ax == ay {
		goto b
	}
	goto C
p:
	af = 2
	goto v
q:
	X = *(*int32)(unsafe.Add(a, uint32(f)+272))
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
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)+288))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+w)))
	if aC != e {
		Y = x
		w = w + 4
		goto E
	}
	n = aa
	goto d
D:
	ad = 0
	goto s
t:
	ae = 3
	goto u
}
func Fn9787(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, v, w, i, l, x, y, n, z, A, B, C, j, D int32
	var E, c, e, F, G, H, g, I, J, f, K, o, p, q, r, L int32
	var N, k, O, h, P, s int32
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if i == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m.StepsLeft = b - 1
	Fn9724(m, d+8, A, B, 8762000)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[81]))
	h = O
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if P&64 != 0 {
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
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
	y = *(*int32)(unsafe.Add(a, _consts[137]))
	if x == y {
		goto b
	}
	goto l
h:
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(j+D)+16)) = uint8(E)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(F) <= uint32(e) {
		goto m
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn4983(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J & -513
	k = g
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	h = k
	goto c
m:
	h = c
	goto c
d:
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&64 != 0 {
		k = f
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N - 1
	k = f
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
func Fn9809(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, R, q, e, r, f, s, S, T, t, U, V, u, W, v, w int32
	var X, Y, g, x, d, Z, y, z, l, n, A, B, aa, ab, C, h int32
	var D, i, E, c, ac, ad, F, ae, G, af, ag, j, H, I, J, K int32
	var ah, L, ai, o, k, aj, ak, al, am, an, N, O, P, Q, ao int32
	_ = al
	p = 0
	R = m.G0
	q = 16
	e = R - q
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(r-q)))
	if f == p {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != 2 {
		goto j
	}
	w = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X != 8 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	x = r - 12
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	if g == d {
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if Z&1 != 0 {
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
		goto c
	}
	if h != 0 {
		C = h
		goto m
	}
	i = D
c:
	E = i
n:
	if E != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	c = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8584899, e)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F&64 != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	G = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto d
	}
	if F&128 != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if ag != 0 {
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if I == K {
		o = j
		goto f
	}
	if j != 0 {
		goto p
	}
q:
	m.StepsLeft = b - 1
	L = Fn4503(m, K+88, H)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	o = ai
f:
	k = o
s:
	if k == 0 {
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aj&16 == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, _consts[137]))
	m.StepsLeft = b - 1
	al = Fn506(m, ak, 8451016, 0)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if s != 0 {
		goto t
	}
u:
	t = 0
	m.StepsLeft = b - 1
	Fn4470(m, t, 8425164, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
t:
	S = *(*int32)(unsafe.Add(a, uint32(s)+16))
	T = *(*int32)(unsafe.Add(a, _consts[137]))
	if S == T {
		goto b
	}
	goto u
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn672(m, N, P, 0, O, Q)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
j:
	u = 2
	m.StepsLeft = b - 1
	Fn671(m, u, u)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	N = 1
	O = v
	P = v
	Q = p
	goto h
k:
	N = 9
	O = 18
	P = 1
	Q = w
	goto h
l:
	y = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if y == 0 {
		goto v
	}
	z = y + 1
	l = 0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = z - 1
	A = 0
	B = base.B2i32(n != A)
	if n == A {
		i = B
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+288))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+l)))
	if ab != d {
		z = n
		l = l + 4
		goto w
	}
	i = B
	goto c
v:
	E = 0
	goto n
o:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
g:
	m.StepsLeft = b - 1
	Fn9808(m, k, H, f+8, I, J, l0 - -64)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ah&4 != 0 {
		o = j
		goto f
	}
	goto q
r:
	k = 0
	goto s
}
func Fn9894(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, d, u, v, w, i, l, x, y, n, z, A, B, j, C, D int32
	var c, e, E, F, G, g, H, I, f, J, o, p, q, r, K, L int32
	var k, N, h, O, s int32
	t = m.G0
	d = t - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if i == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn9834(m, d+8, A, i, 8762000)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, _consts[81]))
	h = N
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if O&64 != 0 {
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
	l = *(*int32)(unsafe.Add(a, _consts[0]))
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
	y = *(*int32)(unsafe.Add(a, _consts[137]))
	if x == y {
		goto b
	}
	goto l
h:
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(j+C)+16)) = uint8(D)
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(E) <= uint32(e) {
		goto m
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	g = Fn4983(m, c, 1, e, 24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I & -513
	k = g
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	h = k
	goto c
m:
	h = c
	goto c
d:
	m.StepsLeft = b - 1
	f = Fn4978(m, e&-8+24)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		k = f
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L - 1
	k = f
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
func Fn9935(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, z, c, o, f, p, A, B, C, D, E, F, i, q, r, g int32
	var s, G, H, I, J, h, d, K, L, t, N, e, O, P, u, Q int32
	var R, S, v, w, j, x, k, y, T, l, U, V int32
	var W int64
	_, _ = E, I
	n = 0
	z = m.G0
	c = z - 192
	m.G0 = c
	o = -1
	f = n
	p = n
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o != 1 {
		goto e
	}
	g = f
	s = p
f:
	if s == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[139])) = g
	h = g
i:
	d = *(*int32)(unsafe.Add(a, _consts[140]))
	if d != 0 {
		goto j
	}
k:
	e = *(*int32)(unsafe.Add(a, _consts[141]))
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = h
	m.StepsLeft = b - 1
	Fn9937(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R == 0 {
		*(*int32)(unsafe.Add(a, _consts[142])) = 1
		m.G0 = c + 192
		m.StepsLeft = b
		return
	}
a:
	S = int32(m.ExcTag)
	W = int64(m.ExcVals[0])
	m.ExcPending = 0
	if S == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	m.StepsLeft = b
	return
e:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if A != 0 {
		goto p
	}
q:
	C = *(*int32)(unsafe.Add(a, _consts[144]))
	if C == 0 {
		goto r
	}
s:
	E = 12716144
	F = *(*int32)(unsafe.Add(a, _consts[139]))
	i = c + 16
	*(*int32)(unsafe.Add(a, _consts[139])) = i
	q = c + 12
	r = 0
	if 0|base.B2i32(q == r) == r {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = f
	m.StepsLeft = b - 1
	Fn4647(m, 12724976)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = 0
	goto q
r:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[145])))
	if D&1 == 0 {
		h = f
		goto i
	}
	goto s
u:
	g = F
	s = 0
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	goto u
g:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = g
	G = *(*int32)(unsafe.Add(a, _consts[146]))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	m.StepsLeft = b - 1
	I = m.T0[H].(func(*base.Module, int32) int32)(m, 12724756)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto h
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	t = L - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = h
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[140])) = 0
	goto k
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if O&64 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	u = P - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = h
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, _consts[141])) = 0
	goto m
n:
	v = int32(W)
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	x = c + 12
	k = 0
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if base.B2i32(y == k)|base.B2i32(x == k) == k {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if l != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn10404(m, j, w)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T == x {
		goto y
	}
	l = 0
z:
	goto w
y:
	l = y
	goto z
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)+188))
	o = l
	f = U
	p = w
	goto d
}
func Fn10133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, i, f, z, A, B, C, D, E, F, p, G, q, r, s, g int32
	var H, j, d, h, c, t, I, J, K, L, N, O, u, v, P, Q int32
	var R, S, k, l, T, U, e, w, V, W, X, n, o, Y, Z, x int32
	var aa, ab int32
	if l4 <= 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if y == 0 {
		goto b
	}
	i = l4
	f = l5
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(b, uint32(f)))
	B = *(*int32)(unsafe.Add(b, uint32(f+4)))
	C = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	m.StepsLeft = a - 1
	m.T0[C].(func(*base.Module, int32, int32, int32))(m, z, A, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = i - 1
	f = f + 8
	goto e
b:
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if E == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	p = Fn10134(m, l0, l1, l3)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l8 == 0 {
		goto g
	}
	r = 0
	if r < l6 {
		goto h
	}
	s = r
i:
	m.StepsLeft = a - 1
	g = Fn4981(m, l6, 8, 4)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = s
	d = g
	h = 2
	c = l8
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = 0
	e = g
	w = h - 2
l:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	W = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	m.T0[W].(func(*base.Module, int32, int32, int32))(m, V, p, e)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	n = e
	o = w
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		x = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(b, uint32(n)))
	m.StepsLeft = a - 1
	Fn4930(m, Y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z == 0 {
		n = n + 4
		o = o - 1
		goto m
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn10128(m, l0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4930(m, p)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn4930(m, x)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
g:
	q = 0
	e = q
	w = q
	goto l
h:
	s = l6
	goto i
k:
	t = *(*int32)(unsafe.Add(b, uint32(c)))
	I = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if I != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	N = Fn4987(m, t)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = N
o:
	*(*int32)(unsafe.Add(b, uint32(d))) = u
	v = *(*int32)(unsafe.Add(b, uint32(c+12)))
	P = *(*int32)(unsafe.Add(b, uint32(c+16)))
	m.StepsLeft = a - 1
	Q = Fn4988(m, v, P-v)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d+4))) = Q
	S = *(*int32)(unsafe.Add(b, _consts[48]))
	if S != 0 {
		goto p
	}
	j = j - 1
	d = d + 8
	h = h + 2
	c = c + 20
	goto j
n:
	J = *(*int32)(unsafe.Add(b, uint32(c+8)))
	m.StepsLeft = a - 1
	K = Fn10134(m, l0, t, J)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = K
	goto o
p:
	k = h
	l = g
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		x = g
		goto d
	}
	T = *(*int32)(unsafe.Add(b, uint32(l)))
	m.StepsLeft = a - 1
	Fn4930(m, T)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = k - 1
	l = l + 4
	goto q
}
func Fn10160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, v, w, x, y, z, A, h, B, d, C, D int32
	var e, E, F, f, G, H, g, I, J, i, K, j, L, N, O, k int32
	var P, l, Q, R, S, n, T, o, U, V, W, p, X, q, Y, Z int32
	r = m.G0
	c = r - 80
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 280
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10156(m, l1, 0, t, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10156(m, l2, 0, v, c+32)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10156(m, l3, 0, x, c+48)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10156(m, l4, 0, z, c - -64)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if B&4 == 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	base.MemoryCopy(m, d, D, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if E&64 != 0 {
		f = d
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	f = d
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	g = 0
	m.StepsLeft = b - 1
	Fn3205(m, f, G, H, g, 5, c, g, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if J == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	j = K - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4930(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if O == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	l = P - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn4930(m, Q)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if S == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	o = T - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn4930(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
f:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	if W == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+64))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	q = X - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+64))
	m.StepsLeft = b - 1
	Fn4930(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
}
func Fn10219(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ab, c, ac, ad, ae, af, ag, ah, ai, aj, g, H, e, r, d int32
	var s, h, ak, I, t, u, J, al, K, p, L, v, w, N, am, O int32
	var q, an, P, i, j, x, y, Q, ao, R, k, S, T, l, z, A int32
	var B, U, ap, V, n, W, C, D, E, X, aq, Y, o, Z, f, F int32
	var aa int32
	G = 0
	ab = m.G0
	c = ab - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 20
	m.StepsLeft = b - 1
	ad = Fn709(m, ac, 8437583, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto f
	}
	if ad == -1 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if af == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ah == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(aj-16)))
	if g == 0 {
		goto j
	}
	H = -1
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(e == r)|(base.B2i32(g == r)|base.B2i32(d == r)) != 0 {
		f = H
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if s == 0 {
		f = H
		goto a
	}
	h = 0
	ak = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ak != 1 {
		f = h
		goto a
	}
	I = 8680781
	if e == I {
		goto n
	}
	if e == 0 {
		goto o
	}
	t = e
	u = I
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if J != al {
		goto q
	}
	K = 1
	if J != 0 {
		t = t + K
		u = u + K
		goto p
	}
	p = 1
g:
	if p != 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)+44))
	if T == 0 {
		f = h
		goto a
	}
	l = T
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if z == d {
		goto t
	}
	if z == 0 {
		goto u
	}
	if d == 0 {
		goto v
	}
	A = z
	B = d
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if U != ap {
		goto x
	}
	V = 1
	if U != 0 {
		A = A + V
		B = B + V
		goto w
	}
	n = 1
c:
	if n == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if W == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if C == e {
		goto y
	}
	if C == 0 {
		goto z
	}
	if e == 0 {
		goto A
	}
	D = C
	E = e
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if X != aq {
		goto C
	}
	Y = 1
	if X != 0 {
		D = D + Y
		E = E + Y
		goto B
	}
	o = 1
d:
	if o != 0 {
		F = l
		goto h
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if Z != 0 {
		l = Z
		goto s
	}
	f = h
a:
	aa = f
D:
	if aa != 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn684(m, 1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto f
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn684(m, 2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto f
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = F
	aa = 1
	goto D
n:
	p = 1
	goto g
o:
	p = 0
	goto g
q:
	p = 0
	goto g
r:
	L = 8443007
	if d == L {
		goto E
	}
	if d == 0 {
		goto F
	}
	v = d
	w = L
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if N != am {
		goto H
	}
	O = 1
	if N != 0 {
		v = v + O
		w = w + O
		goto G
	}
	q = 1
i:
	an = *(*int32)(unsafe.Add(a, uint32(g)+64))
	P = *(*int32)(unsafe.Add(a, uint32(an)+48))
	if P == 0 {
		f = h
		goto a
	}
	i = P
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if q != 0 {
		goto J
	}
	if j == 0 {
		goto K
	}
L:
	if j == d {
		goto M
	}
	if j == 0 {
		goto N
	}
	if d == 0 {
		goto O
	}
	x = j
	y = d
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if Q != ao {
		goto Q
	}
	R = 1
	if Q != 0 {
		x = x + R
		y = y + R
		goto P
	}
	k = 1
e:
	if k != 0 {
		F = i
		goto h
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S != 0 {
		i = S
		goto I
	}
	f = h
	goto a
E:
	q = 1
	goto i
F:
	q = 0
	goto i
H:
	q = 0
	goto i
J:
	if j != 0 {
		goto L
	}
	F = i
	goto h
M:
	k = 1
	goto e
N:
	k = 0
	goto e
O:
	k = 0
	goto e
Q:
	k = 0
	goto e
t:
	n = 1
	goto c
u:
	n = 0
	goto c
v:
	n = 0
	goto c
x:
	n = 0
	goto c
y:
	o = 1
	goto d
z:
	o = 0
	goto d
A:
	o = 0
	goto d
C:
	o = 0
	goto d
}
func Fn10254(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, E, g, r, F, G, k, c, H, I, l, d, J, n, K, s int32
	var L, t, N, h, u, O, P, i, Q, o, R, S, v, T, U, V int32
	var w, W, x, X, e, y, Y, Z, p, j, aa, ab, z, ac, A, B int32
	var C, ad, D, f int32
	_ = H
	q = 0
	E = m.G0
	g = E - 16
	m.G0 = g
	if l0 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 8760727
	c = 0
	m.StepsLeft = b - 1
	H = Fn5494(m, c, c, c, c, c, 25, 1, 3, c, c, c, c, c, 8461360, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	f = -1
c:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
f:
	f = D + A
	goto c
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto h
	}
	A = j
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	C = Fn5268(m, B)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 0 <= C {
		D = C
		goto f
	}
	goto b
k:
	l = k
	d = q
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = J
n:
	if n == 0 {
		j = d
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	switch K - 1 {
	case 0, 1, 2:
		goto o
	case 3, 4:
		goto p
	case 5:
		goto q
	case 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto r
	case 15:
		goto s
	default:
		e = d
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	p = Z
u:
	if p != 0 {
		l = p
		d = e
		goto l
	}
	j = e
	goto e
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	k = G
w:
	if k != 0 {
		goto k
	}
	j = q
	goto e
v:
	k = 0
	goto w
a:
	m.StepsLeft = b
	return 0
m:
	n = 0
	goto n
s:
	m.StepsLeft = b - 1
	x = Fn10258(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if x < 0 {
		goto b
	}
	e = x + d
	goto d
r:
	m.StepsLeft = b - 1
	w = Fn10257(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if w < 0 {
		goto b
	}
	e = w + d
	goto d
q:
	h = -1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	i = P
y:
	if i == 0 {
		f = h
		goto c
	}
	if i == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	o = Q
A:
	if o == 0 {
		f = h
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if R != 6 {
		f = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	v = Fn5291(m, S, 8663976)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if v < 0 {
		f = h
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5322(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = d + v
	goto d
p:
	m.StepsLeft = b - 1
	t = Fn10256(m, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t < 0 {
		goto b
	}
	e = t + d
	goto d
o:
	m.StepsLeft = b - 1
	s = Fn10255(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s < 0 {
		goto b
	}
	e = s + d
	goto d
x:
	i = 0
	goto y
z:
	o = 0
	goto A
t:
	p = 0
	goto u
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	z = Fn5291(m, ab, 8761975)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if z < 0 {
		goto b
	}
	A = z + j
	goto i
j:
	D = 0
	goto f
}
func Fn10400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, p, q, r, s, e, i, g, h, w, c, x, j, y, z int32
	var t, k, A, d, B, l, u int32
	var f, v int64
	if l2&1327360 != 0 {
		goto b
	}
	n = 3
	o = l2 & n
	p = 0
	if l1&4 != 0 {
		goto e
	}
	q = l1
f:
	r = 0
	if l2&16|(base.B2i32(o == n)|base.B2i32(o == p))|(base.B2i32(q == r)|base.B2i32(l0 == r)) != 0 {
		goto b
	}
	s = l0 + 24
	if uint32(s) < uint32(l0) {
		goto g
	}
	m.StepsLeft = a - 1
	e = Fn10607(m, s)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = l0
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(e))) = l1
	i = e + 24
	if l2&32 == 0 {
		goto i
	}
	if l0 == 0 {
		goto a
	}
	base.MemoryFill(m, i, int32(0), l0)
a:
	m.StepsLeft = a
	return i
b:
	*(*int32)(unsafe.Add(b, _consts[45])) = 28
	m.StepsLeft = a
	return -1
e:
	q = p
	goto f
g:
	*(*int32)(unsafe.Add(b, _consts[45])) = 48
	m.StepsLeft = a
	return -1
h:
	*(*int32)(unsafe.Add(b, _consts[45])) = 48
	m.StepsLeft = a
	return -1
i:
	g = l0
	h = i
	f = l4
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = m.G0
	c = w - 48
	m.G0 = c
	if f < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = h
	m.StepsLeft = a - 1
	x = m.Wasi_snapshot_preview1.Fd_pread(m, l3, c+40, int32(1), f, c+36)
	b = m.M
	a = m.StepsLeft
	j = x & 65535
	if j != 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+36))
	d = A
c:
	m.G0 = c + 48
	if d < 0 {
		goto m
	}
	if d == 0 {
		goto a
	}
	l = g - d
	u = h + d
	v = f + base.I64_extend_i32_u(d)
n:
	if l != 0 {
		g = l
		h = u
		f = v
		goto j
	}
	goto a
k:
	*(*int32)(unsafe.Add(b, _consts[45])) = 28
	d = -1
	goto c
l:
	if j != 76 {
		k = j
		goto d
	}
	m.StepsLeft = a - 1
	y = Fn10428(m, l3, c+8)
	b = m.M
	a = m.StepsLeft
	if y != 0 {
		k = 76
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if z&2 != 0 {
		goto o
	}
	t = 8
p:
	k = t
d:
	*(*int32)(unsafe.Add(b, _consts[45])) = k
	d = -1
	goto c
o:
	t = 70
	goto p
m:
	B = *(*int32)(unsafe.Add(b, _consts[45]))
	if B == 27 {
		l = g
		u = h
		v = f
		goto n
	}
	m.StepsLeft = a
	return -1
}
func Fn10456(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, d, C, p, g, D, q, E, F, r, h, G, H, I, e, J int32
	var s, t, i, u, v, j, f, K, w, x, c, L, y, l, N, n int32
	var k, O, z, o int32
	var A int64
	B = m.G0
	d = B - 16
	m.G0 = d
	C = int32(*(*uint8)(unsafe.Add(b, _consts[147])))
	p = C & 1
	if p|p != 0 {
		goto b
	}
	g = 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	D = m.Wasi_snapshot_preview1.Fd_prestat_get(m, g, d+8)
	b = m.M
	a = m.StepsLeft
	q = D & 65535
	if q != 0 {
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d)+8)))
	if F == 0 {
		goto i
	}
j:
	g = g + 1
	goto g
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn10413(m, 70)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = a - 1
	Fn10413(m, 71)
	b = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto k
h:
	if q != 8 {
		goto d
	}
	E = 1
	*(*uint8)(unsafe.Add(b, _consts[147])) = uint8(E)
	goto b
i:
	r = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	h = Fn10607(m, r+1)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	G = m.Wasi_snapshot_preview1.Fd_prestat_dir_name(m, g, h, r)
	b = m.M
	a = m.StepsLeft
	if G&65535 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(b, uint32(d)+12))
	I = 0
	*(*uint8)(unsafe.Add(b, uint32(h+H))) = uint8(I)
	e = *(*int32)(unsafe.Add(b, _consts[148]))
	J = *(*int32)(unsafe.Add(b, _consts[149]))
	if e == J {
		goto l
	}
m:
	c = h
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch L - 46 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
p:
	l = 0
	m.StepsLeft = a - 1
	N = Fn10596(m, c)
	b = m.M
	a = m.StepsLeft
	n = N + 1
	m.StepsLeft = a - 1
	k = Fn10607(m, n)
	b = m.M
	a = m.StepsLeft
	if base.B2i32(k == l)|base.B2i32(n == l) == l {
		goto q
	}
r:
	if k == 0 {
		o = -1
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[148])) = e + 1
	O = *(*int32)(unsafe.Add(b, _consts[150]))
	z = O + e<<3
	*(*int32)(unsafe.Add(b, uint32(z)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(z))) = k
	o = 0
e:
	m.StepsLeft = a - 1
	Fn10608(m, h)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		goto c
	}
	goto j
l:
	s = *(*int32)(unsafe.Add(b, _consts[150]))
	t = 8
	if e != 0 {
		goto s
	}
	i = 4
t:
	A = base.I64_extend_i32_u(t) * base.I64_extend_i32_u(i)
	u = base.I32_wrap_i64(A)
	if uint32(t|i) < 65536 {
		j = u
		goto u
	}
	if base.I32_wrap_i64(int64(uint64(A)>>32)) != 0 {
		goto v
	}
	v = u
w:
	j = v
u:
	m.StepsLeft = a - 1
	f = Fn10607(m, j)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(f-4))))
	w = 0
	if base.B2i32(K&3 == w)|base.B2i32(j == w) != 0 {
		goto f
	}
	base.MemoryFill(m, f, int32(0), j)
f:
	if f == 0 {
		o = -1
		goto e
	}
	x = e << 3
	if x != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(b, _consts[149])) = i
	*(*int32)(unsafe.Add(b, _consts[150])) = f
	m.StepsLeft = a - 1
	Fn10608(m, s)
	b = m.M
	a = m.StepsLeft
	goto m
s:
	i = e << 1
	goto t
v:
	v = -1
	goto w
x:
	base.MemoryCopy(m, f, s, x)
	goto y
n:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if y == 0 {
		c = c + 1
		goto a
	}
	if y != 47 {
		goto p
	}
	c = c + 2
	goto a
o:
	c = c + 1
	goto a
q:
	base.MemoryCopy(m, k, c, n)
	goto r
}
func Fn10574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var I, d, k, v, l, n, g, w, x, J, o, K, L, N, O, p int32
	var P, Q, q, y, z, r, e, A, h, B, C, c, D, i, R, E int32
	var f, s, F, t, u, j, G, S, H int32
	_ = Q
	I = m.G0
	d = I - 496
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d))) = l0
	if l3 <= 1 {
		goto a
	}
	k = l3
	v = l0
	l = d | 4
	n = 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = v + (0 - l1)
	w = 2
	x = k - w
	J = *(*int32)(unsafe.Add(b, uint32(l4+x<<(uint(w)%32))))
	o = g - J
	m.StepsLeft = a - 1
	K = Fn10577(m, l0, o, l2)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if 0 <= K {
		goto d
	}
e:
	m.StepsLeft = a - 1
	p = Fn10577(m, o, g, l2)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = base.B2i32(0 <= p)
	if 0 <= p {
		goto f
	}
	q = g
g:
	*(*int32)(unsafe.Add(b, uint32(l))) = q
	y = 1
	z = n + y
	if 0 <= p {
		goto h
	}
	r = x
i:
	if 1 < r {
		k = r
		v = q
		l = l + 4
		n = z
		goto c
	}
	e = z
j:
	if uint32(e) < 2 {
		goto a
	}
	A = d + e<<2
	*(*int32)(unsafe.Add(b, uint32(A))) = d + 240
	if l1 == 0 {
		goto a
	}
	h = l1
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	C = 256
	if uint32(C) <= uint32(h) {
		goto l
	}
	c = h
m:
	D = 0
	i = base.B2i32(c == D)
	if i == D {
		goto n
	}
o:
	E = e & -2
	f = d
	s = B
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = f + 4
	t = *(*int32)(unsafe.Add(b, uint32(F)))
	if i == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(b, uint32(f))) = c + s
	u = f + 8
	j = *(*int32)(unsafe.Add(b, uint32(u)))
	if i == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(b, uint32(F))) = c + t
	G = E - 2
	if G != 0 {
		E = G
		f = u
		s = j
		goto p
	}
	if e&1 != 0 {
		goto u
	}
v:
	H = h - c
	if H != 0 {
		h = H
		goto k
	}
a:
	m.G0 = d + 496
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	N = Fn10577(m, l0, g, l2)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if 0 <= N {
		e = n
		goto j
	}
	goto e
f:
	q = o
	goto g
h:
	r = k - y
	goto i
l:
	c = C
	goto m
n:
	R = *(*int32)(unsafe.Add(b, uint32(A)))
	base.MemoryCopy(m, R, B, c)
	goto o
q:
	base.MemoryCopy(m, s, t, c)
	goto r
s:
	base.MemoryCopy(m, t, j, c)
	goto t
u:
	if i == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(b, uint32(u))) = c + j
	goto v
w:
	S = *(*int32)(unsafe.Add(b, uint32(f+12)))
	base.MemoryCopy(m, j, S, c)
	goto x
}
func Fn10588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, B, e, q, f, r, s, g, t, c, i, u, j, v, w int32
	var x, k, l, y, n, z, h, A, d int32
	o = l1 & 255
	if o != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return B + l0
a:
	m.StepsLeft = a
	return d
b:
	i = *(*int32)(unsafe.Add(b, uint32(c)))
	u = -2139062144
	if (16843008-i|i)&u != u {
		n = c
		goto c
	}
	j = c
	v = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = v ^ o*16843009
	x = -2139062144
	if (16843008-w|w)&x != x {
		n = j
		goto c
	}
	k = j + 4
	l = *(*int32)(unsafe.Add(b, uint32(k)))
	y = -2139062144
	if (16843008-l|l)&y == y {
		j = k
		v = l
		goto e
	}
	n = k
c:
	z = n - 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = z + 1
	A = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if A == 0 {
		d = h
		goto a
	}
	if A != l1&255 {
		z = h
		goto f
	}
	d = h
	goto a
g:
	e = l0 + 1
	if e&3 == 0 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(q == 0)|base.B2i32(q == l1&255) != 0 {
		d = e
		goto a
	}
	f = l0 + 2
	if f&3 == 0 {
		goto i
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(r == 0)|base.B2i32(r == l1&255) != 0 {
		d = f
		goto a
	}
	s = 3
	g = l0 + s
	if g&s == 0 {
		goto j
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(t == 0)|base.B2i32(t == l1&255) != 0 {
		d = g
		goto a
	}
	c = l0 + 4
	goto b
d:
	if l0&3 == 0 {
		c = l0
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if p == 0 {
		goto k
	}
	if p != l1&255 {
		goto g
	}
	m.StepsLeft = a
	return l0
k:
	m.StepsLeft = a
	return l0
h:
	c = e
	goto b
i:
	c = f
	goto b
j:
	c = g
	goto b
}
func Fn10675(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, v, W, q, X, Y, w, x, Z, y, i, z, aa, A, B, ab int32
	var C, ac, j, D, ad, E, F, r, k, G, c, ae, l, af, H, I int32
	var s, t, J, K, ag, ah, L, n, N, o, O, ai, P, Q, R, S int32
	var aj, d, e, f, g, h, ak, u, T, al, U, am, an, ao, V, ap int32
	var aq, ar int32
	p = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v&-2 != 2 {
		goto i
	}
	q = l0 + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if X == 6 {
		goto j
	}
	w = 1
	m.StepsLeft = b - 1
	x = Fn689(m, q, w)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if x != 0 {
		y = x
		goto g
	}
	d = 0
	e = q
	f = w
	g = 4
	h = 9
b:
	m.StepsLeft = b - 1
	Fn672(m, h, f, d, g, e)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if T != 0 {
		goto k
	}
	U = al
l:
	m.StepsLeft = b - 1
	am = Fn718(m, l1, U)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = 16
	m.StepsLeft = b - 1
	ap = Fn1124(m, ao-8, F+V, E, y+V, u, 2)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4647(m, l1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	u = k
	goto d
i:
	m.StepsLeft = b - 1
	Fn671(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		d = 0
		e = p
		f = p
		g = p
		h = 1
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	i = l0 - -64
	z = 16
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aa != 6 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if C != 0 {
		j = C
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, 12))
	E = ac
	F = 0
n:
	r = 0
	if v == 2 {
		u = r
		goto d
	}
	k = l0 + 80
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if G == 8 {
		goto o
	}
	P = G
p:
	if P == 1 {
		u = r
		goto d
	}
	Q = 0
	R = 3
	S = *(*int32)(unsafe.Add(a, _consts[151]))
	if S == Q {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d = aj + 16
	e = k
	f = R
	g = r
	h = 4
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	y = Y
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	ad = Fn10596(m, j+16)
	a = m.M
	b = m.StepsLeft
	if D == ad {
		E = D
		F = j
		goto n
	}
	d = 0
	e = i
	f = 2
	g = z
	h = 9
	goto b
m:
	A = 2
	m.StepsLeft = b - 1
	B = Fn689(m, i, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if B != 0 {
		j = B
		goto h
	}
	d = 0
	e = i
	f = A
	g = z
	h = 9
	goto b
o:
	c = *(*int32)(unsafe.Add(a, _consts[151]))
	if c == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if l == c {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if af&1 != 0 {
		goto r
	}
	L = l
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(n == c)
	if n == c {
		o = N
		goto f
	}
	if n != 0 {
		L = n
		goto s
	}
	o = N
f:
	O = o
t:
	if O != 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	P = ai
	goto p
r:
	H = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if H == 0 {
		goto u
	}
	I = H + 1
	s = 0
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = I - 1
	J = 0
	K = base.B2i32(t != J)
	if t == J {
		o = K
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)+288))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+s)))
	if ah != c {
		I = t
		s = s + 4
		goto v
	}
	o = K
	goto f
u:
	O = 0
	goto t
q:
	d = Q
	e = k
	f = R
	g = 19
	h = 9
	goto b
k:
	U = T
	goto l
}
func Fn10688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, A, d, q, r, B, s, o, t, u, C, D, c, E, f, F int32
	var v, G, H, I, J, K, h, p, L, w, x, N, O, P, i, y int32
	var z, e, Q, R, S, j, k, l, n, T int32
	g = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto e
	}
	s = l0 + 48
	o = 9
	t = 6
	u = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 10 {
		goto f
	}
	c = s
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 7 {
		j = c
		k = o
		l = t
		n = u
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 <= uint32(F) {
		goto h
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	h = K
j:
	if q == 1 {
		goto k
	}
	p = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 4 {
		goto l
	}
	x = 2
	m.StepsLeft = b - 1
	N = Fn696(m, p, d+12, x)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		j = p
		k = o
		l = 0
		n = x
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = P
m:
	switch i&-9 - 1 {
	case 0:
		e = l8
		goto c
	case 1:
		goto n
	default:
	case 4:
		goto o
	case 5:
		goto p
	}
k:
	e = l2
c:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(Q) <= 1 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4590(m, h, e, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
r:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn672(m, k, n, 0, l, j)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto r
e:
	r = 1
	m.StepsLeft = b - 1
	Fn671(m, r, 2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		j = g
		k = r
		l = g
		n = g
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	c = D + 8
	goto g
h:
	m.StepsLeft = b - 1
	v = Fn4533(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if H&64 != 0 {
		h = v
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I - 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if J != 7 {
		j = c
		k = o
		l = t
		n = u
		goto b
	}
	goto i
l:
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	i = w
	goto m
o:
	e = l3
	goto c
p:
	if i&8 != 0 {
		goto s
	}
	z = l4
t:
	e = z
	goto c
n:
	if i&8 != 0 {
		goto u
	}
	y = l6
v:
	e = y
	goto c
u:
	y = l7
	goto v
s:
	z = l5
	goto t
q:
	m.StepsLeft = b - 1
	Fn4588(m, h, 152, e, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, B, d, q, r, C, s, o, t, u, D, E, c, F, e, G int32
	var v, H, I, J, K, L, i, p, N, w, x, O, P, Q, f, y int32
	var z, A, g, R, S, T, j, k, l, n, U int32
	h = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto f
	}
	s = l0 + 48
	o = 9
	t = 6
	u = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 10 {
		goto g
	}
	c = s
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F != 7 {
		j = c
		k = o
		l = t
		n = u
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(G) {
		goto i
	}
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	i = L
k:
	if q == 1 {
		goto l
	}
	p = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 4 {
		goto m
	}
	x = 2
	m.StepsLeft = b - 1
	O = Fn696(m, p, d+12, x)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		j = p
		k = o
		l = 0
		n = x
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = Q
d:
	switch f&-9 - 1 {
	case 0:
		A = l9
		goto n
	case 1:
		goto o
	default:
	case 4:
		goto p
	case 5:
		goto q
	}
	A = l3
n:
	g = A
c:
	R = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(R) <= 1 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn4590(m, i, g, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
s:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn672(m, k, n, 0, l, j)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto s
f:
	r = 1
	m.StepsLeft = b - 1
	Fn671(m, r, 2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		j = h
		k = r
		l = h
		n = h
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	c = E + 8
	goto h
i:
	m.StepsLeft = b - 1
	v = Fn4533(m, e)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if I&64 != 0 {
		i = v
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J - 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if K != 7 {
		j = c
		k = o
		l = t
		n = u
		goto b
	}
	goto j
l:
	f = 0
	goto d
m:
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	f = w
	goto d
p:
	g = l4
	goto c
q:
	if f&8 != 0 {
		goto t
	}
	z = l5
u:
	g = z
	goto c
o:
	if f&8 != 0 {
		goto v
	}
	y = l7
w:
	g = y
	goto c
v:
	y = l8
	goto w
t:
	z = l6
	goto u
r:
	m.StepsLeft = b - 1
	Fn4588(m, i, 152, g, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
	goto e
}
