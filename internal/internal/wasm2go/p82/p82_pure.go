package p82

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p76"
	"unsafe"
)

func Fn425(m *base.Module, l0 int32, l1 int32) {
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
		n = 10629580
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
	Fn673(m, k, l, 0, i, j)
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
	y = 13689600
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
	Fn672(m, t, 2)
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
	Fn4461(m, c, X, e)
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
	Fn4505(m, 0, 8791659, d)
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
	Fn4505(m, 0, 8724265, d+16)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn451(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	A = Fn690(m, i, z)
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
	Fn673(m, v, w, 0, x, u)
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
	Fn672(m, 2, 3)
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
	E = Fn3245(m, ab)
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
	D = Fn694(m, C, B)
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
	F = 8653993
t:
	m.StepsLeft = a - 1
	Fn4499(m, 8192, F, 0)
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
	F = 8653926
	goto t
d:
	m.StepsLeft = a - 1
	d = Fn3244(m, e, 0, 128)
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
func Fn463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	r = Fn690(m, f, q)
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
	Fn673(m, h, k, 0, j, i)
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
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(O) <= uint32(int32(uint32(v-1)>>2)) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[2]))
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
	Fn672(m, p, 2)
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
	u = Fn694(m, t, s)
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
	W = Fn3245(m, c)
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
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if Q == 92 {
		goto s
	}
	m.StepsLeft = b - 1
	U = Fn4537(m, B, c)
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
	S = Fn4535(m, B, c+17, R-1)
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
func Fn480(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	m.StepsLeft = b - 1
	Fn4549(m, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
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
	Fn671(m)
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
	Fn4547(m, c)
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
func Fn638(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, b, K int64
	_, _, _, _, _, _ = i, j, k, n, o, s
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	i = 13595968
	E = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = E
	F = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = F
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	*(*int64)(unsafe.Add(a, _consts[13])) = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = 4
	G = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = G
	j = 13596004
	H = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = H
	*(*int32)(unsafe.Add(a, _consts[16])) = 0
	*(*int64)(unsafe.Add(a, _consts[17])) = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = 8
	k = 13596000
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l
	n = 13595992
	I = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = I
	o = 13595984
	J = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = J
	p = 0
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(p)
	b = 0
	*(*int64)(unsafe.Add(a, _consts[19])) = b
	*(*int64)(unsafe.Add(a, _consts[20])) = b
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = r
	s = 13688860
	K = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = base.I64_rotl(K, int64(32))
	t = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = t
	u = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = u
	v = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = v
	w = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = w
	x = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = x
	y = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = y
	z = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = z
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = A
	B = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = B
	C = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = C
	*(*int32)(unsafe.Add(a, _consts[23])) = 0
	D = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = D
	return
}
func Fn807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn18441(m, y, l1, l2, h)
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
	Fn3160(m, n, 7, p, p, p, Z, aa)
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
	w = Fn18392(m, d+8, 1, k)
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
	O = *(*int32)(unsafe.Add(a, _consts[35]))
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
	R = *(*int32)(unsafe.Add(a, _consts[35]))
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
func Fn854(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, j, f, d, e, l, k, n, q, r, s, t, g, u, v int32
	var h, w, x, i, y, o, z, A int32
	m.StepsLeft = b - 1
	c = Fn5017(m, 3, l1, 24)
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
	h = Fn5019(m, c, 1, g, 24)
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(s)
	f = l
	d = d + 3
	goto b
c:
	m.StepsLeft = b - 1
	i = Fn5014(m, g&-8+24)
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
func Fn855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	y = Fn5047(m, l0, j, 0)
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
	Fn4501(m, 1, 8905009, e)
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(E)
	f = u
	d = d + 3
	goto c
}
func Fn971(m *base.Module, l0 int32, l1 int32) {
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
	aC = 9423968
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
	aB = 9423968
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
		aB = 9423904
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
		aC = 9423904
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
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn3268(m, 8709354, l1+16)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	m.StepsLeft = a
	return 13689280
b:
	m.StepsLeft = a
	return l4
a:
	m.StepsLeft = a - 1
	aE = Fn4434(m, l0, l1, l2, l3, l4)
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
	an = Fn18572(m, l1+16, 8650110, 18)
	b = m.M
	a = m.StepsLeft
	e = base.B2i32(an == 0)
	goto f
l:
	y = 16
	m.StepsLeft = a - 1
	am = Fn18572(m, l1+y, 8650142, y)
	b = m.M
	a = m.StepsLeft
	c = base.B2i32(am == 0)
	goto c
k:
	m.StepsLeft = a - 1
	al = Fn18572(m, l1+16, 8499833, 11)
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
	ak = Fn18572(m, l1+16, 8713483, 3)
	b = m.M
	a = m.StepsLeft
	if ak == 0 {
		goto e
	}
	c = d
	goto c
i:
	m.StepsLeft = a - 1
	aj = Fn18572(m, l1+16, 8437804, 7)
	b = m.M
	a = m.StepsLeft
	if aj == 0 {
		goto e
	}
	c = d
	goto c
h:
	m.StepsLeft = a - 1
	ai = Fn18572(m, l1+16, 8430246, 5)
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
	w = 8650142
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
	t = 8650110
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
	q = 8499833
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
	Fn1246(m, ay, l4)
	b = m.M
	a = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	goto b
o:
	l = l1 + 16
	n = 8713483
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
	Fn1245(m, av, aw, l4)
	b = m.M
	a = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	goto b
q:
	i = l1 + 16
	j = 8437804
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
	Fn1245(m, as, at, l4)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	goto b
p:
	f = l1 + 16
	g = 8430246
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
	Fn1245(m, ap, aq, l4)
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
func Fn1311(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(a, _consts[37]))
	if f&1048576 != 0 {
		goto f
	}
	if f&2 != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[39]))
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
	s = Fn1312(m, 0)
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
	u = *(*int32)(unsafe.Add(a, _consts[38]))
	if u == g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[40]))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	if 2 <= h {
		goto k
	}
	w = 13596912
	i = *(*int32)(unsafe.Add(a, _consts[40]))
	if i <= 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, _consts[41]))
	y = *(*int32)(unsafe.Add(a, _consts[42]))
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
	A = Fn1314(m, j, b+12)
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
	Fn1308(m)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if F&2 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	I = *(*int32)(unsafe.Add(a, _consts[43]))
	m.StepsLeft = c - 1
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, G, H)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 13596944
	n = *(*int32)(unsafe.Add(a, _consts[37]))
	if n&1 != 0 {
		goto n
	}
	o = n
o:
	*(*int32)(unsafe.Add(a, _consts[37])) = o | 8
c:
	m.StepsLeft = c - 1
	Fn1315(m, b+12)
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
	Fn422(m, 0, 502, b+12)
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
	Fn1373(m)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[37]))
	o = O
	goto o
g:
	p = 0
	goto h
}
func Fn1360(m *base.Module) {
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
	G = 13597312
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(w)
	*(*int32)(unsafe.Add(a, _consts[45])) = 508
	*(*int32)(unsafe.Add(a, _consts[46])) = 8
	*(*int32)(unsafe.Add(a, _consts[47])) = w
	*(*int64)(unsafe.Add(a, _consts[48])) = 0
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(x)
	d = 0
	*(*int64)(unsafe.Add(a, _consts[50])) = d
	*(*int64)(unsafe.Add(a, _consts[51])) = d
	c = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = c
	*(*int32)(unsafe.Add(a, _consts[53])) = c
	*(*int64)(unsafe.Add(a, _consts[54])) = d
	*(*int32)(unsafe.Add(a, _consts[55])) = 1000
	*(*int32)(unsafe.Add(a, _consts[56])) = c
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(c)
	*(*int64)(unsafe.Add(a, _consts[58])) = d
	*(*uint16)(unsafe.Add(a, _consts[59])) = uint16(c)
	*(*int64)(unsafe.Add(a, _consts[60])) = d
	*(*int32)(unsafe.Add(a, _consts[61])) = c
	g = *(*int32)(unsafe.Add(a, _consts[62]))
	if g != 0 {
		goto f
	}
g:
	A = 0
h:
	o = 0
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(o)
	*(*int32)(unsafe.Add(a, _consts[64])) = o
	*(*uint8)(unsafe.Add(a, _consts[65])) = uint8(A)
	base.MemoryFill(m, int32(13597612), o, int32(40))
	B = *(*int32)(unsafe.Add(a, _consts[66]))
	if B != 0 {
		goto i
	}
j:
	J = *(*int32)(unsafe.Add(a, _consts[67]))
	if J != 0 {
		goto k
	}
l:
	E = *(*int32)(unsafe.Add(a, _consts[68]))
	if E != 0 {
		goto m
	}
n:
	F = *(*int32)(unsafe.Add(a, _consts[69]))
	if F != 0 {
		goto o
	}
c:
	m.StepsLeft = b
	return
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	y = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if base.B2i32(h == 0)|base.B2i32(h != y) != 0 {
		l = h
		n = y
		goto d
	}
	i = g + 1
	j = 8828319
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
	K = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if K != 1 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[72]))
	if L == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	if p == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if base.B2i32(q == 0)|base.B2i32(q != C) != 0 {
		u = q
		v = C
		goto e
	}
	r = p + 1
	s = 8784369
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
	Fn1356(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
r:
	O = *(*int32)(unsafe.Add(a, _consts[74]))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = P
	goto l
b:
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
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
func Fn1403(m *base.Module, l0 int32) {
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
	e = Fn1311(m, 8983505, 94)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn1311(m, 8851767, 43)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn1311(m, 8976962, 7)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1397(m, 8983452, 0)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn1311(m, 8952794, 69)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	o = Fn1311(m, 8952975, 41)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn1311(m, 8952612, 20)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	s = Fn1311(m, 8952864, 33)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	u = Fn1311(m, 8953271, 104)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	w = Fn1311(m, 8952763, 30)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn1311(m, 8952710, 52)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn1311(m, 8952567, 44)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn1311(m, 8952405, 93)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn1311(m, 8952633, 52)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn1311(m, 8953399, 22)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn1311(m, 8953376, 22)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	K = Fn1311(m, 8952898, 32)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	N = Fn1311(m, 8952931, 43)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	P = Fn1311(m, 8952686, 23)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	R = Fn1311(m, 8953106, 62)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn1311(m, 8953169, 48)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn1311(m, 8953017, 88)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	X = Fn1311(m, 8953218, 20)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn1311(m, 8953239, 31)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ab = Fn1311(m, 8952499, 67)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ad = Fn1311(m, 8389188, 140)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	af = Fn1311(m, 8953436, 341)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1397(m, 8976893, 0)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(c))) = 8891065
	m.StepsLeft = a - 1
	Fn1397(m, 8836676, c)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	aj = Fn1311(m, 8851577, 59)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	al = Fn1311(m, 8976970, 8)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	an = Fn1311(m, 8983477, 27)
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
func Fn1595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	af = int32(*(*uint8)(unsafe.Add(b, _consts[77])))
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
	n = Fn5014(m, e&-8+24)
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
	ap = *(*int32)(unsafe.Add(b, _consts[78]))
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
	G = *(*int32)(unsafe.Add(b, _consts[79]))
	if G != 0 {
		goto t
	}
	H = 30490640
	*(*int32)(unsafe.Add(b, _consts[79])) = H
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
	q = *(*int32)(unsafe.Add(b, uint32(J<<2)+uint32(_consts[80])))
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
	*(*int32)(unsafe.Add(b, _consts[35])) = 25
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
func Fn1641(m *base.Module, l0 int32, l1 int32) {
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
	I = Fn690(m, w, H)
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
	K = Fn690(m, x, J)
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
	ap = Fn1642(m, d, f, e, g)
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
	Fn673(m, Z, ab, 0, ac, aa)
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
	Fn672(m, 2, 3)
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
	Fn4683(m, j+8)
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
	Fn780(m, j, float64(0))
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
	Fn4683(m, n+8)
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
	Fn780(m, n, base.F64_div(base.F64_mul(base.F64_convert_i32_u(F), float64(200)), base.F64_convert_i32_u(y+z)))
	b = m.M
	a = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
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
	J = *(*int32)(unsafe.Add(a, _consts[81]))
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
	Fn673(m, q, s, p, t, r)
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
	ab = *(*int32)(unsafe.Add(a, _consts[82]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn790(m, ab, ac, 8668577, 6, c)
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
	Fn4665(m, f)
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
	Fn1685(m, O-16, aj)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto g
e:
	Y = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	Z = Fn719(m, c, Y)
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
	Fn672(m, x, w)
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
	d = *(*int32)(unsafe.Add(a, _consts[81]))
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
	Fn4404(m, f)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1855(m *base.Module, l0 int32, l1 int32) int32 {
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
		O = Fn18572(m, q, x, N)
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
func Fn1891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Y = Fn1560(m, B, C, K, L, l2)
	b = m.M
	a = m.StepsLeft
	m.G0 = c + 32
	m.StepsLeft = a
	return Y
}
func Fn1983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	q = 13689604
	f = *(*int32)(unsafe.Add(a, _consts[84]))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, _consts[84])) = s
	m.StepsLeft = b - 1
	c = Fn4989(m)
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
	u = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	v = int32(*(*uint16)(unsafe.Add(a, _consts[86])))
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
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[84])) = f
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
	Fn789(m, D, i, c, d)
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
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, _consts[84])) = f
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
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto c
f:
	m.StepsLeft = b - 1
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn2058(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[87])))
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
	de = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[87])))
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
	dr = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[87])))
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
	dE = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[87])))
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
func Fn2066(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn690(m, f, l)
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
	q = Fn690(m, g, p)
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
	Fn673(m, w, v, 0, t, u)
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
	i = Fn2065(m, o+16, c)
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
	Fn672(m, k, k)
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
	d = Fn4989(m)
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
func Fn2111(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, z, c, n, A, k, B, C, o, p, D, q, e, E, r, F int32
	var s, G, H, I, l, t, J, f, g, h, i, K, L, u, v, w int32
	var N, O, d, P, Q, x, R, S, y, T int32
	j = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto i
	}
	k = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto j
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn690(m, k, o)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p != 0 {
		q = p
		goto f
	}
	f = 4
	g = k
	h = o
	i = 9
c:
	m.StepsLeft = b - 1
	Fn673(m, i, h, 0, f, g)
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
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto k
	}
	if v != 0 {
		goto l
	}
	if 3 < uint32(w) {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[88])))
	d = O
d:
	if d == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	x = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, q, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto b
p:
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	u = L
	goto g
i:
	m.StepsLeft = b - 1
	Fn672(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		f = 0
		g = j
		h = j
		i = 1
		goto c
	}
a:
	m.StepsLeft = b
	return
f:
	e = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch E - 1 {
	case 0:
		goto q
	default:
	case 3:
		goto r
	case 5:
		goto s
	}
	s = 2
	m.StepsLeft = b - 1
	G = Fn704(m, e, c+12, c+8, s)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
	f = 29
	g = e
	h = s
	i = 9
	goto c
j:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	q = C
	goto f
e:
	if n == 2 {
		u = 0
		goto g
	}
	t = l0 + 80
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == 7 {
		goto p
	}
	f = 6
	g = t
	h = 3
	i = 9
	goto c
h:
	l = 0
	goto e
s:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	l = 1
	goto e
r:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	l = r
	goto e
k:
	d = 9629840
	goto d
l:
	m.StepsLeft = b - 1
	N = Fn2104(m, v)
	a = m.M
	b = m.StepsLeft
	d = N
	goto d
m:
	d = 0
	goto d
n:
	m.StepsLeft = b - 1
	Fn680(m, 2, 8592482, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
o:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if S != 0 {
		goto b
	}
	y = 0
	m.StepsLeft = b - 1
	Fn4505(m, y, 8556753, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = Fn18571(m, l0, i, p)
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
	G = Fn2154(m, c+16, l2, c)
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
	E = Fn2153(m, c+16, l2, c)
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
func Fn2216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn2209(m, h, l3, c+16)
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
	e = Fn18585(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f = Fn5014(m, e&-8+24)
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
	d = Fn4989(m)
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
	u = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	v = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	x = Fn3242(m, w, d, c - -64, 2, c+32)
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
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn4682(m, c+32)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4682(m, c+16)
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
	Fn4682(m, c - -64)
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
	Fn3092(m, l0, l3, 8, 2, 1, 39, 8944317, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
	goto c
}
func Fn2336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = Fn2314(m, l0)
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
	z = Fn2311(m, s, n, 2147483647, h+12)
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
	c = Fn5014(m, j&-8+24)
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
	B = Fn2311(m, k, n, j+1, o)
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
	Fn4966(m, c)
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
	i = Fn5019(m, c, 1, f, 24)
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
	g = Fn5014(m, f&-8+24)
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
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
}
func Fn2683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, e, u, v, l, n, w, f, x, i, y, z, o, A, k, B int32
	var c, g, C, D, E, j, F, G, h, H, p, q, r, s, I, J int32
	var K, d int32
	_ = v
	t = m.G0
	e = t - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	switch l1 - 1 {
	case 0, 2:
		goto d
	default:
	}
	m.StepsLeft = b - 1
	Fn2651(m, 0, l0, e+8, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, _consts[96]))
	if x != 0 {
		goto f
	}
	if f != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[78]))
	d = K
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
d:
	m.StepsLeft = b - 1
	Fn2651(m, 13684208, l0, e+8, l2)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		v = 13684208
		l = 0
		*(*int32)(unsafe.Add(a, _consts[91])) = l
		*(*uint16)(unsafe.Add(a, _consts[92])) = uint16(l)
		n = *(*int32)(unsafe.Add(a, _consts[93]))
		*(*int32)(unsafe.Add(a, _consts[94])) = n
		*(*int32)(unsafe.Add(a, _consts[95])) = n
		goto e
	}
b:
	m.StepsLeft = b
	return 0
f:
	i = 0
	if f == i {
		d = i
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if y&64 != 0 {
		d = i
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		d = i
		goto a
	}
	m.StepsLeft = b - 1
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = i
	goto a
g:
	k = 0
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(f+B)+16)) = uint8(k)
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == k {
		d = k
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(C) <= uint32(g) {
		goto h
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 1 {
		goto c
	}
	m.StepsLeft = b - 1
	j = Fn5019(m, c, 1, g, 24)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G & -513
	d = j
	goto a
h:
	d = c
	goto a
c:
	m.StepsLeft = b - 1
	h = Fn5014(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(g) < uint32(p) {
		goto i
	}
	q = p
j:
	r = q + 1
	if r != 0 {
		goto k
	}
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 != 0 {
		d = h
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J - 1
	d = h
	goto a
i:
	q = g
	goto j
k:
	s = 16
	base.MemoryCopy(m, h+s, c+s, r)
	goto l
}
func Fn2752(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn4420(m, g+h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn4568(m, n)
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
	ar = *(*int32)(unsafe.Add(a, _consts[97]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+164))
	m.StepsLeft = b - 1
	at = Fn4572(m, d, as, c)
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
	Fn671(m)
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
	t = *(*int32)(unsafe.Add(a, _consts[97]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+128))
	m.StepsLeft = b - 1
	v = Fn4572(m, d, u, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
g:
	A = *(*int32)(unsafe.Add(a, _consts[97]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+144))
	m.StepsLeft = b - 1
	C = Fn4572(m, d, B, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	H = *(*int32)(unsafe.Add(a, _consts[97]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+152))
	m.StepsLeft = b - 1
	J = Fn4572(m, d, I, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto j
k:
	P = *(*int32)(unsafe.Add(a, _consts[97]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+132))
	m.StepsLeft = b - 1
	R = Fn4572(m, d, Q, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
m:
	W = *(*int32)(unsafe.Add(a, _consts[97]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+136))
	m.StepsLeft = b - 1
	Y = Fn4572(m, d, X, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto n
o:
	ad = *(*int32)(unsafe.Add(a, _consts[97]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+156))
	m.StepsLeft = b - 1
	af = Fn4572(m, d, ae, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto p
q:
	ak = *(*int32)(unsafe.Add(a, _consts[97]))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+160))
	m.StepsLeft = b - 1
	am = Fn4572(m, d, al, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2866(m *base.Module, l0 int32, l1 int32) {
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
	fc = Fn18585(m, e)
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
	Fn673(m, aI, aK, 0, aL, aJ)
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
	*(*int32)(unsafe.Add(a, _consts[35])) = 5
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
	*(*int32)(unsafe.Add(a, _consts[35])) = 5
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
	Y = Fn18585(m, by)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	Z = Fn5014(m, Y&-8+24)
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
	Fn672(m, bA, bA)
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
	bC = Fn690(m, aa, bB)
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
	Fn18325(m, e4, 2, 8470346, e4)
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
func Fn2988(m *base.Module, l0 int32, l1 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn4540(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	q = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	r = *(*int32)(unsafe.Add(a, _consts[97]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	m.StepsLeft = b - 1
	t = Fn4574(m, g, s, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[98]))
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
	y = *(*int32)(unsafe.Add(a, _consts[97]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+112))
	m.StepsLeft = b - 1
	A = Fn4574(m, x, z, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[100]))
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
	F = *(*int32)(unsafe.Add(a, _consts[97]))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	H = Fn4574(m, E, G, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	J = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, _consts[97]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	O = Fn4574(m, K, N, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if Q == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	R = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	f = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if j&65280 != 0 {
		goto h
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, _consts[97]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+124))
	m.StepsLeft = b - 1
	W = Fn4574(m, T, V, c)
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
	Fn671(m)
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
func Fn2990(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn708(m, l, b+32, b+12, b+8)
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
	Fn673(m, p, t, r, q, s)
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
	Fn709(m, b+12)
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
	I = Fn3238(m, b+32, b+12)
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
	Fn672(m, j, -1)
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
	Fn5010(m, d)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2991(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn708(m, q, b+32, b+12, b+8)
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
	Fn709(m, b+12)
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
	Fn673(m, k, h, j, g, i)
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
	H = Fn3238(m, b+32, b+12)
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
	Fn672(m, p, p)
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
	Fn5010(m, d)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ab, c, D, E, n, g, o, h, p, F, ac, ad, q, G, H int32
	var I, r, s, ae, af, ag, J, i, ah, ai, aj, t, K, L, ak, al int32
	var u, N, O, P, v, Q, am, an, j, ao, R, ap, w, aq, x, y int32
	var S, ar, z, T, U, as, at, k, V, au, A, B, av, aw, ax, ay int32
	var az, aA, aB, d, W, X, aC, Y, aD, Z, aE, aF, aG, aH, aI, l int32
	var aJ, aK, aL, aM, C, aN, f int32
	var aa, aO, aP int64
	_, _, _ = ao, au, az
	e = 0
	ab = m.G0
	c = ab - 352
	m.G0 = c
	D = 8898623
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E != 0 {
		goto f
	}
	I = D
g:
	r = I
	s = 0
d:
	m.StepsLeft = b - 1
	ae = Fn18479(m, s)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	m.StepsLeft = b - 1
	ag = Fn18479(m, af)
	a = m.M
	b = m.StepsLeft
	if ae-ag != 0 {
		goto h
	}
	J = 7
i:
	i = l1 + J
	m.StepsLeft = b - 1
	ah = Fn1429(m, i)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		f = e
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
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b - 1
	Fn4509(m, 8769737, c)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = e
b:
	m.G0 = c + 352
	m.StepsLeft = b
	return f
f:
	n = l1 + 1
	g = D
	o = 6
	h = E
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	F = 0
	if base.B2i32(p == F)|base.B2i32(o == F) != 0 {
		r = g
		s = h
		goto d
	}
	if h != p {
		goto q
	}
r:
	q = 1
	G = g + q
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if H != 0 {
		n = n + q
		g = G
		o = o - q
		h = H
		goto p
	}
	I = G
	goto g
q:
	m.StepsLeft = b - 1
	ac = Fn18479(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ad = Fn18479(m, p)
	a = m.M
	b = m.StepsLeft
	if ac != ad {
		r = g
		s = h
		goto d
	}
	goto r
h:
	J = e
	goto i
a:
	m.StepsLeft = b
	return 0
c:
	if l == -1 {
		goto s
	}
	C = 0
	m.StepsLeft = b - 1
	Fn3029(m, C, C, C)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	f = 1
	goto b
o:
	*(*int32)(unsafe.Add(a, _consts[35])) = 52
	l = -1
	goto c
n:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = aH
	*(*int32)(unsafe.Add(a, _consts[35])) = 52
	l = -1
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	m.StepsLeft = b - 1
	Fn3092(m, l0, l4, 8, 2, 1, 29, 8507982, c - -64)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = e
	goto b
l:
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = aF
	*(*int32)(unsafe.Add(a, _consts[35])) = 52
	l = -1
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	m.StepsLeft = b - 1
	Fn3092(m, l0, l4, 8, 2, 1, 29, 8507956, c+48)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = e
	goto b
j:
	aj = m.G0
	t = aj - 16
	m.G0 = t
	m.StepsLeft = b - 1
	K = Fn18422(m, i, t+12, 30490332, 30490336, 1)
	a = m.M
	b = m.StepsLeft
	L = -1
	if K == L {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, _consts[105]))
	al = m.G0
	u = al - 96
	m.G0 = u
	m.StepsLeft = b - 1
	N = Fn18413(m, K, 1, ak, u+32)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		goto u
	}
	O = 0
v:
	m.G0 = u + 96
	P = O
w:
	m.G0 = t + 16
	if P != 0 {
		goto x
	}
y:
	aB = m.G0
	d = aB - 48
	m.G0 = d
	m.StepsLeft = b - 1
	W = Fn18422(m, i, d+44, 30490332, 30490336, 1)
	a = m.M
	b = m.StepsLeft
	X = -1
	if W == X {
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, _consts[105]))
	if l3 != 0 {
		goto A
	}
	Y = 0
B:
	m.StepsLeft = b - 1
	aD = Fn18420(m, W, aC, Y)
	a = m.M
	b = m.StepsLeft
	Z = aD
C:
	m.G0 = d + 48
	l = Z
	goto c
t:
	*(*int32)(unsafe.Add(a, _consts[35])) = 44
	P = L
	goto w
D:
	O = -1
	goto v
u:
	*(*int32)(unsafe.Add(a, _consts[35])) = N
	goto D
x:
	v = 8414968
	Q = 0
	am = int32(*(*int8)(unsafe.Add(a, _consts[106])))
	m.StepsLeft = b - 1
	an = Fn18571(m, 8768941, am, 4)
	a = m.M
	b = m.StepsLeft
	if an == Q {
		goto E
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	ao = base.B2i32(j == 114)
	if j == 114 {
		goto F
	}
	R = 268435456
G:
	m.StepsLeft = b - 1
	ap = Fn18576(m, v, 43)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		goto H
	}
	w = R
I:
	m.StepsLeft = b - 1
	aq = Fn18576(m, v, 120)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto J
	}
	x = w
K:
	if j == 114 {
		goto L
	}
	y = x | 4096
M:
	if j == 119 {
		goto N
	}
	S = y
O:
	ar = m.G0
	z = ar - 16
	m.G0 = z
	m.StepsLeft = b - 1
	T = Fn18422(m, i, z+12, 30490332, 30490336, 1)
	a = m.M
	b = m.StepsLeft
	U = -1
	if T == U {
		goto P
	}
	as = *(*int32)(unsafe.Add(a, _consts[105]))
	m.StepsLeft = b - 1
	at = Fn18417(m, T, as, S|base.B2i32(j == 97))
	a = m.M
	b = m.StepsLeft
	k = at
Q:
	m.G0 = z + 16
	if k < 0 {
		A = Q
		goto e
	}
	m.StepsLeft = b - 1
	V = Fn18523(m, k, v)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		A = V
		goto e
	}
	m.StepsLeft = b - 1
	au = Fn18407(m, k)
	a = m.M
	b = m.StepsLeft
	A = 0
e:
	B = A
R:
	if B == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	az = Fn18532(m, B)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto y
E:
	*(*int32)(unsafe.Add(a, _consts[35])) = 28
	B = 0
	goto R
F:
	R = 67108864
	goto G
H:
	w = 335544320
	goto I
J:
	x = w | 16384
	goto K
L:
	y = x
	goto M
N:
	S = y | 32768
	goto O
P:
	*(*int32)(unsafe.Add(a, _consts[35])) = 44
	k = U
	goto Q
S:
	av = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	aw = Fn829(m, av, c+80, 256)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	m.StepsLeft = b - 1
	Fn3092(m, l0, l4, 8, 2, 1, 17, 8509675, c+32)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	f = e
	goto b
z:
	*(*int32)(unsafe.Add(a, _consts[35])) = 44
	Z = X
	goto C
A:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aa
	aO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aP
	Y = d + 8
	goto B
s:
	aJ = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	aK = Fn829(m, aJ, c+80, 256)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	m.StepsLeft = b - 1
	Fn3092(m, l0, l4, 8, 2, 1, 29, 8513466, c+16)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	f = e
	goto b
}
func Fn3124(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn694(m, y, x)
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
	Fn673(m, e, g, 0, d, f)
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
	Fn3085(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn3195(m, v+16, 8766836, o|8, 0, k)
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
	Fn3086(m, k)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	E = *(*int32)(unsafe.Add(b, _consts[107]))
	if E != 0 {
		k = E
		o = j
		goto d
	}
	m.StepsLeft = a - 1
	F = Fn3198(m)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[107])) = F
	k = F
	o = j
	goto d
m:
	Q = *(*int32)(unsafe.Add(b, _consts[108]))
	m.StepsLeft = a - 1
	R = Fn85(m, B, 8419656, Q)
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
	Fn672(m, q, 3)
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
	L = Fn18585(m, i+u)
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
	s = Fn690(m, h, r)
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
	W = Fn3179(m, p)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn3155(m, p, 3)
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
func Fn3161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if S == 13187376 {
		i = x
		e = w
		j = p
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(y == 9061616)|base.B2i32(y == 9061652) != 0 {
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
	K = Fn3159(m, l0, g)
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
func Fn3266(m *base.Module, l0 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	j = 8
	K = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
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
	N = Fn5052(m, c+8, l0, q)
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
	Q = Fn5047(m, c+8, e, 0)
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
	Y = Fn668(m, g)
	a = m.M
	b = m.StepsLeft
	h = Y
d:
	m.StepsLeft = b - 1
	i = Fn18585(m, h)
	a = m.M
	b = m.StepsLeft
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto k
	}
	o = i
l:
	m.StepsLeft = b - 1
	aa = Fn5047(m, c+8, o, 0)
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
	ag = *(*int32)(unsafe.Add(a, _consts[111]))
	m.StepsLeft = b - 1
	ah = Fn528(m, ag, 0, 8793275, c)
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
	Fn4966(m, f)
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
	h = 8599186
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
func Fn3273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ap = Fn4385(m, k, l0)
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
	S = Fn4384(m, l0, o, l2)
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
	ae = Fn4385(m, h, l0)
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
	X = Fn4384(m, l0, W, l2)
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
	aa = *(*int32)(unsafe.Add(b, _consts[1]))
	x = *(*int32)(unsafe.Add(b, uint32(h)))
	if uint32(int32(uint32(x-1)>>2)) < uint32(aa) {
		goto y
	}
z:
	m.StepsLeft = a - 1
	ac = Fn3244(m, h, 0, 128)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	p = ac
	goto t
y:
	ab = *(*int32)(unsafe.Add(b, _consts[2]))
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
	al = *(*int32)(unsafe.Add(b, _consts[1]))
	I = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(int32(uint32(I-1)>>2)) < uint32(al) {
		goto C
	}
D:
	m.StepsLeft = a - 1
	an = Fn3244(m, k, 0, 128)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	t = an
	goto j
C:
	am = *(*int32)(unsafe.Add(b, _consts[2]))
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
func Fn3483(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4665(m, e)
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
	Fn4681(m, Z)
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
	k = Fn3308(m, c, g, 2, int32(uint32(I)>>31), d+12)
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
	Fn4681(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3491(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4665(m, f)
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
	Fn3305(m, p, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		g = 13689280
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
	F = Fn3308(m, e, g, 8, int32(uint32(E)>>31), d+12)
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
	Fn4681(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3538(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn4704(m, g)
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
	Fn4681(m, Z)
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
	Fn3305(m, k, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		e = 13689280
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
	Fn4966(m, c)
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
func Fn3699(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = 13687440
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
	n = 8427317
f:
	*(*int32)(unsafe.Add(a, uint32(d+-8))) = n
	*(*int32)(unsafe.Add(a, uint32(d+-4))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if i != 0 {
		goto g
	}
	o = 8993003
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	B = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = c - 1
	Fn4505(m, B, 8728051, d+-32)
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
	p = 13687440
k:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	G = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if q == G {
		goto l
	}
	r = 8427317
m:
	*(*int32)(unsafe.Add(a, uint32(d+-48))) = r
	*(*int32)(unsafe.Add(a, uint32(d+-44))) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if j != 0 {
		goto n
	}
	s = 8993003
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	H = *(*int32)(unsafe.Add(a, _consts[112]))
	m.StepsLeft = c - 1
	Fn4505(m, H, 8727980, b)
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
	n = 8398188
	goto f
g:
	o = 8853499
	goto h
b:
	m.StepsLeft = c
	return 0
j:
	p = j + 4
	goto k
l:
	r = 8398188
	goto m
n:
	s = 8853499
	goto o
}
func Fn3741(m *base.Module, l0 int32, l1 int32) int32 {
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
	P = Fn4586(m, O, c)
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
	Fn3295(m)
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
	Fn4681(m, U)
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
	h = Fn4990(m)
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
	Fn4681(m, F)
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
	Fn5010(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = f
	goto a
}
func Fn3929(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn4707(m, i)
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
	Fn4966(m, e)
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
	Fn4681(m, S)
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
	Fn5010(m, h)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn4072(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return U + 28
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
	Fn4064(m, g, i, c, l1, l0)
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
	Fn4966(m, d)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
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
	Fn3637(m, j, t, l1, l0)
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
func Fn4107(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn4704(m, e)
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
	Fn4966(m, d)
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
	Fn4681(m, S)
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
	X = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if X != 1 {
		w = u
		goto d
	}
	x = u
m:
	m.StepsLeft = b - 1
	Z = Fn3328(m, l0, x)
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
	Fn3305(m, j, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		e = 13689280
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
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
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
func Fn4113(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if T != 1 {
		v = t
		goto d
	}
	w = t
l:
	m.StepsLeft = b - 1
	V = Fn3328(m, l0, w)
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
	Fn3305(m, i, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		e = 13689280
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
	Fn4966(m, d)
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
	h = Fn4704(m, e)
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
	U = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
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
func Fn4124(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if I != 1 {
		n = k
		goto c
	}
	o = k
q:
	m.StepsLeft = b - 1
	K = Fn3328(m, l0, o)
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
	z = Fn4722(m, c)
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
	Fn4698(m, 18)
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
	J = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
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
func Fn4212(m *base.Module, l0 int32, l1 int32) int32 {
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
		P = 8599186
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
	aD = Fn668(m, u)
	a = m.M
	b = m.StepsLeft
	j = aD
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	if ay != 0 {
		goto r
	}
	Q = 8433222
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn4507(m, 8579745, c)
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
	aa = *(*int32)(unsafe.Add(a, _consts[114]))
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
	ae = *(*int32)(unsafe.Add(a, _consts[97]))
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
	ak = Fn18572(m, h+16, e+16, F)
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
	Fn3240(m, I, d, an, c+8, i, i, i, i)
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
	Fn4665(m, d)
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
	av = Fn4695(m, c+8, 0)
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
	Fn4682(m, c+8)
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
	af = Fn4520(m, e)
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
	Fn4404(m, d)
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
	P = 8641412
	goto d
o:
	j = 8654103
	goto c
q:
	aA = *(*int32)(unsafe.Add(a, uint32(O)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	j = aC + 16
	goto c
r:
	Q = 8633819
	goto s
}
func Fn4259(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn3236(m, c, w)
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
	Fn4681(m, B)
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
	f = Fn404(m, c)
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
	Fn3305(m, g, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 13689280
b:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	m.StepsLeft = b - 1
	N = Fn245(m, d, 8733425, 10, 0)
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
func Fn4565(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, e, s, l, n, F, t, G, u, H, v, w, I, f, x int32
	var J, K, y, z, L, g, A, N, O, i, B, P, C, Q, d, D int32
	var h, R, j, o, S, T, k, p, U, V, E, q, W int32
	var X int64
	r = *(*int32)(unsafe.Add(a, _consts[115]))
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
	y = *(*int32)(unsafe.Add(a, _consts[115]))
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
	v = *(*int32)(unsafe.Add(a, _consts[115]))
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
	Fn4570(m, f)
	a = m.M
	b = m.StepsLeft
	f = J
	goto t
q:
	A = y + g*12
	N = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	m.StepsLeft = b - 1
	Fn4570(m, g)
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
func Fn4571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	J = Fn4521(m, l1+16, I)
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
	U = Fn4575(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	goto c
o:
	m.StepsLeft = b - 1
	Q = Fn4553(m, l0, 0)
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
	K = Fn4552(m, l0, 0)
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
func Fn4715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	R = Fn4716(m, Q, base.F64_convert_i32_s(F))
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
	P = Fn4716(m, base.F64_convert_i32_s(D), O)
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
	N = Fn4716(m, K, L)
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
	J = Fn4716(m, base.F64_convert_i32_s(A), base.F64_convert_i32_s(f))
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
	H = Fn4716(m, u, base.F64_convert_i32_u(l))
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
	I = Fn4716(m, base.F64_mul(v, v), base.F64_convert_i32_u(o))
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
func Fn4936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	e = Fn4812(m, l0, 99, n, n)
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
	D = Fn4847(m, c+12)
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
	l = Fn18573(m, q, 92, F)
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
	j = Fn5014(m, i&-8+24)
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
	Q = Fn4847(m, c+8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
l:
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	y = *(*int32)(unsafe.Add(a, _consts[116]))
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
	g = Fn5014(m, f&-8+24)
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
	L = Fn4847(m, c+8)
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[117]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(K)
	h = h + 1
	goto o
j:
	base.MemoryCopy(m, x, v, i)
	goto k
}
func Fn5203(m *base.Module, l0 int32, l1 int32) {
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
func Fn5309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6046(m)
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
	h = Fn5199(m, l0)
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
	c = Fn5302(m, l1)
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
	X = *(*int32)(unsafe.Add(b, _consts[118]))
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
	l = Fn5196(m, l0, 0)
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
	Fn5188(m, h)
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
	Fn5188(m, h)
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
	o = *(*int32)(unsafe.Add(b, _consts[119]))
	if o <= 0 {
		goto d
	}
	t = o + 1
	f = o<<4 + 13691024
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	if p == 2883 {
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
	V = Fn5303(m, c)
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
	*(*int32)(unsafe.Add(b, _consts[35])) = 52
	goto b
n:
	N = *(*int32)(unsafe.Add(b, _consts[120]))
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
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 2881
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 2884
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	*(*int32)(unsafe.Add(b, uint32(q))) = u
	goto d
f:
	m.StepsLeft = a - 1
	K = Fn5307(m, d, 1, g+12)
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
	P = Fn18407(m, u)
	b = m.M
	a = m.StepsLeft
	goto b
m:
	i = n
	j = c
	goto c
}
func Fn5460(m *base.Module, l0 int32, l1 int32) int32 {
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
	W = Fn5058(m, A)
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
	H = Fn5058(m, aa)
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
	U = Fn5542(m, i, A, -1)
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
	Fn5461(m, l0)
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
	N = Fn5148(m, L, t)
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
	Q = Fn5148(m, P, t)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		g = Q
		goto j
	}
d:
	m.StepsLeft = b - 1
	ai = Fn5212(m, t)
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
	Fn5389(m, c, l0)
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
func Fn5468(m *base.Module, l0 int32, l1 int32) int32 {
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
	U = Fn5464(m, T, l1, l0, C, 0, 1)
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
	Fn5431(m, l1)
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
	s = Fn5071(m, D, r, -1)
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
	H = *(*int32)(unsafe.Add(a, _consts[118]))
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
func Fn5569(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = *(*int32)(unsafe.Add(a, _consts[118]))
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
	z = *(*int32)(unsafe.Add(a, _consts[121]))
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
	D = *(*int32)(unsafe.Add(a, _consts[120]))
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
	s = Fn5058(m, r)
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
	u = Fn5058(m, t)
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
	I = *(*int32)(unsafe.Add(a, _consts[118]))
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
func Fn5614(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8465204
	m.StepsLeft = b - 1
	Fn5557(m, l0, 12, 8965463, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8665353
	m.StepsLeft = b - 1
	Fn5557(m, l0, 11, 8965463, c+32)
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
	x = Fn5608(m, l0, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5561(m, l0, x)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8524777
	m.StepsLeft = b - 1
	Fn5557(m, l0, 23, 8965463, c+16)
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
	f = 8993003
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
	J = Fn5588(m, l0, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5561(m, l0, J)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5562(m, N, p)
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
	s = 8993003
	goto n
}
func Fn5707(m *base.Module, l0 int32) {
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
	Fn5138(m, v, 0)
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
	ac = *(*int32)(unsafe.Add(a, _consts[118]))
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
	R = *(*int32)(unsafe.Add(a, _consts[118]))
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
	O = *(*int32)(unsafe.Add(a, _consts[118]))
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
	J = *(*int32)(unsafe.Add(a, _consts[118]))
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
	F = *(*int32)(unsafe.Add(a, _consts[118]))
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
	H = *(*int32)(unsafe.Add(a, _consts[118]))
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
	Fn5138(m, t, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto s
i:
	V = *(*int32)(unsafe.Add(a, _consts[118]))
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
	X = *(*int32)(unsafe.Add(a, _consts[118]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[118]))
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
	Fn5111(m, A)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5739(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = Fn5739(m, x, l1)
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
	i = 8993002
l:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
d:
	m.StepsLeft = c - 1
	s = Fn5777(m, b+8, l1, b+148)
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
	u = Fn5739(m, j, l1)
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
	l = 8993002
o:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 124
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 8993002
e:
	m.StepsLeft = c - 1
	C = Fn5777(m, b+8, l0, b+148)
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
	E = Fn5739(m, n, l0)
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
func Fn5757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5751(m, l0, l2)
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
	s = Fn5549(m, F, h, l1+h, h)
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
	Fn5520(m, t, u, J, 19, 0)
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
func Fn6055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn6167(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	x = Fn6056(m, l1)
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
	Fn6168(m, h, l1)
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
	j = Fn6106(m, l1)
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
	Fn5544(m, c+24, S, l, U-l)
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
	Fn6051(m, l1, 3, 202, 2, n, e, e, e, 8988768, c)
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
	Fn6059(m, l1)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6168(m, h, l1)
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
	Q = *(*int32)(unsafe.Add(a, _consts[118]))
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
	Fn6049(m, l1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, J, i, k, K, L, N, y, O, z, P, A, B, C, Q, c int32
	var R, D, S, l, h, n, o, p, T, U, V, q, E, g, F, j int32
	var e, G, W, r, s, X, H, t, u, Y, Z, aa, v, w, x, ab int32
	var ac, ad, ae, I, af, f int32
	d = 0
	J = m.G0
	i = J - 48
	m.G0 = i
	m.StepsLeft = b - 1
	k = Fn11547(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if k == 0 {
		f = d
		goto b
	}
	if 18 <= uint32(l1) {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z == 0 {
		f = d
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if base.B2i32(P == 1) == 0 {
		f = d
		goto b
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l3))) = l0
	B = k + l1<<2
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == A {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	c = Q
j:
	R = base.B2i32(c <= 0)
	if c <= 0 {
		g = d
		goto c
	}
	if 10 <= uint32(c) {
		goto k
	}
	l = i
l:
	h = 0
	n = l
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(B+4)))
	p = 0
	if base.B2i32(o == p)|base.B2i32(h < p) != 0 {
		q = p
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if T <= h {
		q = 0
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U+h<<2)))
	q = V
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	E = h + 1
	if c != E {
		h = E
		n = n + 4
		goto m
	}
	g = l
c:
	if g|R == 0 {
		f = d
		goto b
	}
	F = 1
	if 0 < c {
		goto n
	}
o:
	if g == i {
		f = F
		goto b
	}
	m.StepsLeft = b - 1
	Fn11740(m, g, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = F
b:
	m.G0 = i + 48
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8607374)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = 0
	m.StepsLeft = b - 1
	Fn11734(m, 15, 524550, y, y)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = d
	goto b
i:
	c = -1
	goto j
k:
	m.StepsLeft = b - 1
	D = Fn11736(m, c<<2, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if D == 0 {
		g = d
		goto c
	}
	l = D
	goto l
n:
	j = g
	e = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if G == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if W == 0 {
		goto e
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if s == r {
		w = r
		goto f
	}
	if s == 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	H = X
r:
	if H <= e {
		w = r
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u = 0
	if base.B2i32(t == u)|base.B2i32(e < u) != 0 {
		v = u
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if Y <= e {
		v = 0
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+e<<2)))
	v = aa
g:
	w = v
f:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, w, l3, e, ab, ac)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	I = e + 1
	if c != I {
		j = j + 4
		e = I
		goto p
	}
	goto o
q:
	H = -1
	goto r
}
func Fn6462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, be, bf, aa, bg, bh, bi, ab, u, ac, v, w, ad, x int32
	var d, e, f, ae, y, af, ag, ah, ai, aj, ak, z, A, al, B, am int32
	var C, an, D, ao, E, ap, F, G, aq, ar, as, l, n, o, p, k int32
	var q, at, au, av, H, aw, ax, ay, I, az, r, s, t, J, aA, aB int32
	var aC, aD, K, aE, aF, aG, aH, aI, L, aJ, N, O, aK, aL, P, Q int32
	var R, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, S, aY, T int32
	var g, h, aZ, a0, a1, a2, a3, a4, a5, a6, U, a7, a8, V, a9, ba int32
	var bb, bc, W, X, Y, bj, bd, Z int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = i - c
	if j < 0 {
		goto e
	}
	m.StepsLeft = b - 1
	bh = Fn6502(m, l0, i)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto f
	}
	ab = 0
	if i == ab {
		Z = ab
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = c << 2
	v = u + ac
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = 0
	if c <= x {
		goto g
	}
	if 4 <= uint32(c) {
		goto h
	}
	n = u
	o = w
	p = ad
	k = c
	q = x
i:
	if k&1 != 0 {
		goto j
	}
	aw = n
	ax = o
	ay = p
	I = q
	az = k
k:
	if k == 1 {
		N = I
		goto c
	}
	r = aw
	s = ax
	t = ay
	J = I
	aA = az
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = aB - J
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aC - aD
	K = 4
	aE = *(*int32)(unsafe.Add(a, uint32(s+K)))
	aF = base.B2i32(uint32(aC) < uint32(aD)) + base.B2i32(uint32(aB) < uint32(J))
	aG = aE - aF
	aH = *(*int32)(unsafe.Add(a, uint32(t+K)))
	*(*int32)(unsafe.Add(a, uint32(r+K))) = aG - aH
	aI = base.B2i32(uint32(aG) < uint32(aH)) + base.B2i32(uint32(aE) < uint32(aF))
	L = 8
	aJ = aA - 2
	if aJ != 0 {
		r = r + L
		s = s + L
		t = t + L
		J = aI
		aA = aJ
		goto l
	}
	N = aI
c:
	O = N
m:
	if j == 0 {
		W = v
		goto d
	}
	aK = w + ac
	aL = j & 3
	if aL != 0 {
		goto n
	}
	aW = O
	aX = aK
	S = v
	aY = j
o:
	if 4294967292 < uint32(c-i) {
		W = S
		goto d
	}
	T = aW
	g = aX
	h = S
	aZ = aY
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a0 - T
	a1 = 4
	a2 = *(*int32)(unsafe.Add(a, uint32(g+a1)))
	a3 = 0
	a4 = base.B2i32(a0 == a3) & T
	*(*int32)(unsafe.Add(a, uint32(h+a1))) = a2 - a4
	a5 = 8
	a6 = *(*int32)(unsafe.Add(a, uint32(g+a5)))
	if a2 != 0 {
		goto q
	}
	U = a4
r:
	*(*int32)(unsafe.Add(a, uint32(h+a5))) = a6 - U
	a7 = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(g+a7)))
	if a6 != 0 {
		goto s
	}
	V = U
t:
	*(*int32)(unsafe.Add(a, uint32(h+a7))) = a8 - V
	if a8 != 0 {
		goto u
	}
	a9 = V
v:
	ba = 16
	bb = h + ba
	bc = aZ - 4
	if bc != 0 {
		T = a9
		g = g + ba
		h = bb
		aZ = bc
		goto p
	}
	W = bb
d:
	X = W - 4
	Y = i
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(X)))
	if bj != 0 {
		Z = Y
		goto b
	}
	bd = Y - 1
	if bd != 0 {
		X = X - 4
		Y = bd
		goto w
	}
	Z = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	m.StepsLeft = b
	return 1
e:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8765987)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aa = 0
	m.StepsLeft = b - 1
	Fn11734(m, 3, 100, aa, aa)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
g:
	O = 0
	goto m
h:
	d = u
	e = w
	f = ad
	ae = c
	y = x
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = af - y
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag - ah
	ai = 4
	aj = *(*int32)(unsafe.Add(a, uint32(e+ai)))
	if uint32(af) < uint32(y) {
		goto y
	}
	ak = 0
z:
	z = aj + (ak - base.B2i32(uint32(ag) < uint32(ah)))
	A = 4
	al = *(*int32)(unsafe.Add(a, uint32(f+A)))
	*(*int32)(unsafe.Add(a, uint32(d+ai))) = z - al
	B = 8
	am = *(*int32)(unsafe.Add(a, uint32(e+B)))
	C = am - base.B2i32(uint32(z) < uint32(al)) - base.B2i32(uint32(aj) < uint32(z))
	an = *(*int32)(unsafe.Add(a, uint32(f+B)))
	*(*int32)(unsafe.Add(a, uint32(d+B))) = C - an
	D = 12
	ao = *(*int32)(unsafe.Add(a, uint32(e+D)))
	E = ao - base.B2i32(uint32(C) < uint32(an)) - base.B2i32(uint32(am) < uint32(C))
	ap = *(*int32)(unsafe.Add(a, uint32(f+D)))
	*(*int32)(unsafe.Add(a, uint32(d+D))) = E - ap
	F = base.B2i32(uint32(ao) < uint32(E)) + base.B2i32(uint32(E) < uint32(ap))
	G = 16
	aq = d + G
	ar = f + G
	as = e + G
	l = ae - A
	if uint32(A) <= uint32(l) {
		d = aq
		e = as
		f = ar
		ae = l
		y = F
		goto x
	}
	if l == 0 {
		N = F
		goto c
	}
	n = aq
	o = as
	p = ar
	k = l
	q = F
	goto i
y:
	ak = -1
	goto z
j:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	au = at - q
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(n))) = au - av
	H = 4
	aw = n + H
	ax = o + H
	ay = p + H
	I = base.B2i32(uint32(au) < uint32(av)) + base.B2i32(uint32(at) < uint32(q))
	az = k - 1
	goto k
n:
	P = O
	Q = aK
	R = v
	aM = aL
	aN = j
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aO - P
	aP = 4
	aQ = R + aP
	aR = Q + aP
	aS = 1
	aT = aN - aS
	aU = base.B2i32(aO == 0) & P
	aV = aM - aS
	if aV != 0 {
		P = aU
		Q = aR
		R = aQ
		aM = aV
		aN = aT
		goto A
	}
	aW = aU
	aX = aR
	S = aQ
	aY = aT
	goto o
q:
	U = a3
	goto r
s:
	V = 0
	goto t
u:
	a9 = 0
	goto v
}
func Fn6552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, y, z, l, d, n, A, B, T, C, D, o, f, E, U int32
	var V, W, X, F, Y, G, c, H, Z, aa, ab, g, p, q, I, r int32
	var J, s, K, ac, L, ad, t, N, O, P, u, Q, ae, v, e, af int32
	var i, w, ag, R, x, S, ah, ai, aj, j int32
	h = 0
	if l1 == h {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if k == 0 {
		j = k
		goto c
	}
	if k == 45 {
		goto e
	}
	z = l1
	l = h
f:
	d = h
	n = 31
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = z + d
	B = int32(*(*int8)(unsafe.Add(b, uint32(A))))
	if uint32(B) <= 127 {
		goto h
	}
	C = 0
i:
	if C != 0 {
		goto j
	}
	if d == 0 {
		goto a
	}
	o = d + l
	if l0 == 0 {
		j = o
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(b, uint32(f)+16))
	if V&2 != 0 {
		goto l
	}
	G = 0
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = G
	c = f
m:
	if 536870904 < uint32(d) {
		goto d
	}
	H = int32(uint32(n) >> 5)
	Z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if Z < H {
		goto n
	}
o:
	g = d
	p = A
	q = h
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = 8
	if uint32(I) <= uint32(g) {
		goto q
	}
	r = g
r:
	J = 0
	s = p - r
	K = r + 1
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	L = (ac - 48) & 255
	if uint32(L) <= 54 {
		goto t
	}
	t = -1
u:
	N = 0
	if N < t {
		goto v
	}
	O = N
w:
	P = J<<4 | O
	u = 1
	Q = K - u
	if uint32(u) < uint32(Q) {
		J = P
		s = s + u
		K = Q
		goto s
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(ae+q<<2))) = P
	v = 8
	e = q + 1
	if v < g {
		g = g - v
		p = p - v
		q = e
		goto p
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if 0 < e {
		goto x
	}
	S = e
y:
	if S == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	ah = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if ah == 0 {
		j = o
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l
	m.StepsLeft = a
	return o
c:
	m.StepsLeft = a
	return j
a:
	j = 0
	goto c
e:
	y = 1
	z = l1 + y
	l = y
	goto f
h:
	T = int32(*(*uint16)(unsafe.Add(b, uint32(B<<1)+uint32(_consts[122]))))
	C = base.B2i32(16&T != 0)
	goto i
j:
	D = d + 1
	if D != 536870912 {
		d = D
		n = n + 4
		goto g
	}
	goto a
k:
	m.StepsLeft = a - 1
	E = Fn6253(m, 1)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if E != 0 {
		c = E
		goto m
	}
	goto a
b:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8586961)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11734(m, 3, 524550, F, F)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
d:
	ai = *(*int32)(unsafe.Add(b, uint32(l0)))
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6498(m, c)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto a
n:
	m.StepsLeft = a - 1
	aa = Fn6499(m, c, H)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		goto d
	}
	goto o
q:
	r = I
	goto r
t:
	ad = *(*int32)(unsafe.Add(b, uint32(L<<2)+uint32(_consts[123])))
	t = ad
	goto u
v:
	O = t
	goto w
x:
	af = *(*int32)(unsafe.Add(b, uint32(c)))
	i = e
	w = af + e<<2 - 4
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = *(*int32)(unsafe.Add(b, uint32(w)))
	if ag != 0 {
		x = i
		goto C
	}
	R = 1
	if R < i {
		i = i - R
		w = w - 4
		goto B
	}
	x = 0
C:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = x
	S = x
	goto y
z:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	goto A
}
func Fn6706(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, r, e, s, t, j, u, d, f, g, v, w, x, k, h, y int32
	var z, A, l, B, C, n, D, o, E, F, p, G, q, H, c int32
	i = 0
	r = m.G0
	e = r - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	if l0 == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d = 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == d {
		goto d
	}
	k = 0
	if base.B2i32(f != 2)|base.B2i32(l1 < k) == k {
		goto e
	}
	if f == 3 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	p = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, p, 8880679)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	q = 0
	m.StepsLeft = b - 1
	Fn11734(m, 15, 129, q, q)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = p
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return c
c:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8880679)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11734(m, 15, 786690, j, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = i
		goto a
	}
b:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch v - 4 {
	case 0:
		goto g
	default:
	case 4:
		goto h
	}
	m.StepsLeft = b - 1
	w = Fn6707(m, l0, e+12, 4)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = w
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_s(l1)
	c = d
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	c = d
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		c = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch y - 4 {
	case 0:
		goto i
	default:
	case 4:
		goto j
	}
	m.StepsLeft = b - 1
	z = Fn6707(m, l0, e+12, 4)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = z
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(l1)
	c = d
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	c = d
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		c = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B == 8 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	n = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, n, 8880679)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	o = 0
	m.StepsLeft = b - 1
	Fn11734(m, 15, 130, o, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = n
	goto a
k:
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_s(l1)
	c = d
	goto a
}
func Fn6814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, n, f, g, o, p, q, r, s, d, e int32
	var c int32
	if l1 <= 0 {
		goto c
	}
	h = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	b = h & 255
	if 0 <= h {
		d = b
		e = 1
		goto b
	}
	if b&224 == 192 {
		goto d
	}
	if b&240 == 224 {
		goto e
	}
	if b&248 != 240 {
		goto f
	}
	if uint32(l1) < 4 {
		goto g
	}
	g = -3
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if o&192 != 128 {
		c = g
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if -65 < p {
		c = g
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	if -65 < q {
		c = g
		goto a
	}
	r = o<<12&258048 | b<<18&1835008
	if uint32(r-1114112) < 4293918720 {
		goto h
	}
	s = 63
	d = q&s | p&s<<6 | r
	e = 4
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	c = e
a:
	return c
c:
	return 0
d:
	if l1 == 1 {
		goto i
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if i&192 != 128 {
		goto j
	}
	j = b << 6 & 1984
	if uint32(j) < 128 {
		goto k
	}
	d = i&63 | j
	e = 2
	goto b
i:
	return -1
j:
	return -3
k:
	return -4
e:
	if uint32(l1) < 3 {
		goto l
	}
	k = -3
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if l&192 != 128 {
		c = k
		goto a
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if -65 < n {
		c = k
		goto a
	}
	f = l<<6&4032 | b<<12&61440
	if uint32(f) < 2048 {
		goto m
	}
	if f&63488 != 55296 {
		goto n
	}
	return -2
l:
	return -1
m:
	return -4
n:
	d = f | n&63
	e = 3
	goto b
f:
	return -2
g:
	return -1
h:
	return -4
}
func Fn7071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, t, u, v, k, w, j, x, d, c, y, z, A, l, B int32
	var C, n, D, E, F, G, o, H, i, I, J, K, L, N, O, P int32
	var Q, R, p, S, T, U, V, W, X, Y, e, f, q, Z, aa, ab int32
	var ac, r, ad, s int32
	g = 0
	m.StepsLeft = a - 1
	h = Fn6587(m, 13251808)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	j = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = j
	m.StepsLeft = a - 1
	c = Fn6587(m, 13229696)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if l1 <= 0 {
		goto e
	}
	n = l1
f:
	m.StepsLeft = a - 1
	D = Fn6624(m, C, n)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	i = Fn11736(m, 8, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	J = Fn8522(m, l2, i, 8, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn6419(m, L, i, 8)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	O = Fn6649(m, c, 13229696, d+12)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn6639(m, c, 13229696)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	U = Fn6558(m, l0)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	X = Fn8025(m, h, U, 16, W)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		r = 1
		goto k
	}
	e = j
	f = g
b:
	q = 0
	m.StepsLeft = a - 1
	Fn11740(m, f, 8993003, q)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6639(m, e, 13229696)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	Fn6418(m, ab)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	r = q
k:
	m.G0 = d + 16
	if r != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn8024(m, h)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	s = 0
m:
	m.StepsLeft = a
	return s
a:
	m.StepsLeft = a
	return 0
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
	Fn11733(m, 8993003, 0, 8410980)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 524299, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8411092)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 524301, l, l)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = j
	f = g
	goto b
e:
	n = 2048
	goto f
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8411092)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 524301, o, o)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = c
	f = g
	goto b
h:
	e = c
	f = g
	goto b
i:
	e = c
	f = i
	goto b
j:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8411092)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 524301, p, p)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = c
	f = g
	goto b
l:
	s = h
	goto m
}
func Fn7077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, b, g, s, h, t, i, j, k, u, l, v, w, e, c, x int32
	var o, y, z, f, A, p, B, C, D, E, F, n int32
	var G, H, I, J, K, L, N, O, q, P, Q int64
	r = m.G0
	b = r - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	m.StepsLeft = d - 1
	g = Fn8574(m, l5)
	a = m.M
	d = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	if l0 == h {
		goto d
	}
	if l1 != -1 {
		i = l0
		j = l1
		goto b
	}
	m.StepsLeft = d - 1
	t = Fn18585(m, l0)
	a = m.M
	d = m.StepsLeft
	i = l0
	j = t
b:
	m.StepsLeft = d - 1
	k = Fn7018(m, l8, 8879648, l9)
	a = m.M
	d = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if k == 0 {
		n = h
		goto c
	}
	m.StepsLeft = d - 1
	l = Fn7014(m, k)
	a = m.M
	d = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn6756(m, k)
	a = m.M
	d = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l == 0 {
		n = h
		goto c
	}
	e = b + 32
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8471448
	c = b + 12
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 8866956
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	G = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = H
	if l2|l3 != 0 {
		goto e
	}
	o = 8993003
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = 8444684
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	I = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 8529805
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	K = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = L
	f = 0
	if base.B2i32(g == f)|f == f {
		goto g
	}
	p = f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8426843
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	N = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	P = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = Q
	m.StepsLeft = d - 1
	D = Fn7016(m, l, l7, l6, e)
	a = m.M
	d = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = d - 1
	Fn7015(m, l)
	a = m.M
	d = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = base.B2i32(D == 1)
c:
	m.G0 = b + 160
	m.StepsLeft = d
	return n
a:
	m.StepsLeft = d
	return 0
d:
	i = 8993003
	j = 0
	goto b
e:
	o = l2
	goto f
g:
	m.StepsLeft = d - 1
	A = Fn18585(m, g)
	a = m.M
	d = m.StepsLeft
	p = A
	goto h
}
func Fn7544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, x, l, y, n, o, g, e, h, z, A, B, f int32
	var C, D, i, E, F, G, H, I, j, J, K, L, N, O, P, k int32
	var Q, R, S, p, T, q, r, s, U, t, V, W, d int32
	_, _, _, _, _ = v, F, K, R, V
	u = m.G0
	c = u - 80
	m.G0 = c
	if l1 == 0 {
		d = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8993003
	m.StepsLeft = b - 1
	v = Fn6342(m, l0, 8984207, c - -64)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch x {
	case 0:
		goto e
	case 1:
		goto f
	default:
		d = 0
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8993003
	*(*int32)(unsafe.Add(a, uint32(c))) = l2 + 2
	m.StepsLeft = b - 1
	V = Fn6342(m, l0, 8957679, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = 1
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	n = y
h:
	if n <= 0 {
		d = 1
		goto b
	}
	o = l2 + 2
	g = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(h == e)|base.B2i32(g < e) != 0 {
		f = e
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z <= g {
		f = 0
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+g<<2)))
	f = B
c:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	switch C {
	case 0:
		goto j
	case 1:
		goto k
	default:
		d = e
		goto b
	}
g:
	n = -1
	goto h
l:
	d = q
	goto b
d:
	m.StepsLeft = b - 1
	Fn11740(m, p, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = 1
	r = g + q
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	t = U
n:
	if r < t {
		g = r
		goto i
	}
	goto l
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	j = Fn8480(m, 0, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8993003
	m.StepsLeft = b - 1
	K = Fn6342(m, l0, 8903139, c+48)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11740(m, j, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	k = Fn8480(m, 0, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if k == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	m.StepsLeft = b - 1
	R = Fn6342(m, l0, 8965463, c+32)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = k
	goto d
j:
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	i = Fn8480(m, 0, D)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i == 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8993003
	m.StepsLeft = b - 1
	F = Fn6342(m, l0, 8960753, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = i
	goto d
m:
	t = -1
	goto n
}
func Fn7597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, e, c, t, g, u, h, v, i, w, j, x, k, y, z, A int32
	var f, B, l, C, D, E, F, G, n, H, I, o, J, K, L, N int32
	var O, P, p, Q, R, S, q, r, T, U, V, W, X, Y, d int32
	_, _, _ = C, E, R
	s = m.G0
	e = s - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if c == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if i&2048 != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)))
	if z != 128 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if f == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(f)+84))
	if B == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if l1 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = i | 2048
	m.StepsLeft = a - 1
	E = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(b, uint32(l2)))
	n = G
j:
	H = *(*int32)(unsafe.Add(b, uint32(c)+24))
	I = *(*int32)(unsafe.Add(b, uint32(f)+84))
	m.StepsLeft = a - 1
	o = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, H, l1, l2, n, l3, l4)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 < o {
		goto e
	}
	m.StepsLeft = a - 1
	K = Fn6312(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8579348)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if l != 0 {
		goto k
	}
	p = 8993003
l:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(b, uint32(e))) = P
	m.StepsLeft = a - 1
	Fn11734(m, 6, 234, 8505607, e)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	R = Fn6313(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = o
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, g, 8579348)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 134, h, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		d = g
		goto b
	}
a:
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, j, 8579348)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 188, k, k)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = j
	goto b
d:
	if l1 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	V = Fn7594(m, l0, l3, l4)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 0 < V {
		goto f
	}
	d = 0
	goto b
c:
	q = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if q == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(q)+108))
	if r == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	T = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = T
	goto b
i:
	m.StepsLeft = a - 1
	C = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	goto j
k:
	p = l
	goto l
f:
	m.StepsLeft = a - 1
	X = Fn7596(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
	goto b
}
func Fn7699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, z, c, A, l, B, n, o, f, g, C, D, E, d, p, F int32
	var h, G, H, I, q, J, K, L, N, O, P, Q, R, S, T, r int32
	var U, V, s, i, j, W, X, Y, Z, aa, ab, t, ac, ad, u, ae int32
	var af, v, w, ag, x, y, ah, ai, e int32
	k = 0
	z = m.G0
	c = z - 48
	m.G0 = c
	if l1 == k {
		goto g
	}
	if l1 == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)))
	l = A
i:
	if l == 0 {
		goto j
	}
	if l1 == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = B
l:
	if n <= 0 {
		e = 1
		goto b
	}
	o = l3 + 4
	f = k
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 0
	if base.B2i32(l1 == g)|base.B2i32(f < g) != 0 {
		d = g
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	if C <= f {
		d = 0
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(b, uint32(D+f<<2)))
	d = E
d:
	m.StepsLeft = a - 1
	p = Fn7470(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	h = Fn6568(m, p)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l3 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = 8993003
	m.StepsLeft = a - 1
	H = Fn6342(m, l2, 8503683, c+32)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 < H {
		goto e
	}
	e = 0
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return e
f:
	m.StepsLeft = a - 1
	ah = Fn6342(m, l2, y, 0)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = base.B2i32(0 < ah)
	goto b
g:
	y = 8976463
	goto f
h:
	l = -1
	goto i
j:
	y = 8976443
	goto f
k:
	n = -1
	goto l
n:
	e = v
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	if h == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	O = Fn6561(m, h)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = O
	m.StepsLeft = a - 1
	Q = Fn6342(m, l2, 8984210, c+16)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if !(0 < Q) {
		e = 0
		goto b
	}
p:
	if d == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	T = Fn6265(m, S)
	b = m.M
	a = m.StepsLeft
	r = T
r:
	if r != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 8993003
	m.StepsLeft = a - 1
	ae = Fn6342(m, l2, 8976427, c)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 < ae {
		goto c
	}
	e = 0
	goto b
o:
	q = 0
	m.StepsLeft = a - 1
	J = Fn6545(m, l2, p)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		e = q
		goto b
	}
	m.StepsLeft = a - 1
	L = Fn6330(m, l2, 8984607)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		e = q
		goto b
	}
	goto p
c:
	v = 1
	w = f + v
	if l1 == 0 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l1)))
	x = ag
u:
	if w < x {
		f = w
		goto m
	}
	goto n
q:
	r = 0
	goto r
s:
	if d == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	V = Fn6265(m, U)
	b = m.M
	a = m.StepsLeft
	s = V
w:
	if s <= 0 {
		goto c
	}
	i = 0
	j = i
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	W = Fn7471(m, d, j)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn6883(m, l2, h, W, o)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y <= 0 {
		e = i
		goto b
	}
	m.StepsLeft = a - 1
	aa = Fn6330(m, l2, 8992977)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa <= 0 {
		e = i
		goto b
	}
	t = j + 1
	if d == 0 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(b, uint32(d)+4))
	m.StepsLeft = a - 1
	ad = Fn6265(m, ac)
	b = m.M
	a = m.StepsLeft
	u = ad
z:
	if t < u {
		j = t
		goto x
	}
	goto c
v:
	s = 0
	goto w
y:
	u = 0
	goto z
t:
	x = -1
	goto u
}
func Fn7711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, al, am, U, g, l, an, ao, ap, d, e, n, V, o, p, q int32
	var h, W, r, s, t, X, u, aq, ar, as, v, Y, w, x, y, i int32
	var Z, z, A, B, aa, C, at, au, av, D, ab, E, F, G, j, ac int32
	var H, I, J, ad, K, aw, ax, ay, L, ae, N, O, P, k, af, Q int32
	var R, S, ag, T, az, aA, aB, ah, aC, ai, aD, aE, aj, aF, c, aG int32
	var aH, ak, aI, aJ int32
	m.StepsLeft = a - 1
	f = Fn6587(m, 13240872)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if f != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8597583)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aj = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 524301, aj, aj)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8597583)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	ak = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, c, ak, ak)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn6639(m, f, 13240872)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		m.StepsLeft = a
		return 0
	}
b:
	m.StepsLeft = a
	return 0
i:
	if l2 == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(b, uint32(l2)))
	U = am
k:
	if 0 < U {
		goto l
	}
m:
	m.StepsLeft = a
	return f
j:
	U = -1
	goto k
l:
	g = 0
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(l2 == l)|base.B2i32(g < l) != 0 {
		d = l
		goto d
	}
	an = *(*int32)(unsafe.Add(b, uint32(l2)))
	if an <= g {
		d = 0
		goto d
	}
	ao = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	ap = *(*int32)(unsafe.Add(b, uint32(ao+g<<2)))
	d = ap
d:
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(b, uint32(d)+4))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	V = int32(*(*uint8)(unsafe.Add(b, _consts[124])))
	if base.B2i32(n == 0)|base.B2i32(n != V) != 0 {
		r = n
		s = V
		goto e
	}
	o = e + 1
	p = 8597758
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if h == 0 {
		r = h
		s = q
		goto e
	}
	W = 1
	if h == q {
		o = o + W
		p = p + W
		goto o
	}
	r = h
	s = q
e:
	if r-s == 0 {
		goto p
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	Y = int32(*(*uint8)(unsafe.Add(b, _consts[125])))
	if base.B2i32(v == 0)|base.B2i32(v != Y) != 0 {
		z = v
		A = Y
		goto f
	}
	w = e + 1
	x = 8597812
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if i == 0 {
		z = i
		A = y
		goto f
	}
	Z = 1
	if i == y {
		w = w + Z
		x = x + Z
		goto q
	}
	z = i
	A = y
f:
	if z-A == 0 {
		goto r
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	ab = int32(*(*uint8)(unsafe.Add(b, _consts[126])))
	if base.B2i32(D == 0)|base.B2i32(D != ab) != 0 {
		H = D
		I = ab
		goto g
	}
	E = e + 1
	F = 8429987
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if j == 0 {
		H = j
		I = G
		goto g
	}
	ac = 1
	if j == G {
		E = E + ac
		F = F + ac
		goto s
	}
	H = j
	I = G
g:
	if H-I == 0 {
		goto t
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	ae = int32(*(*uint8)(unsafe.Add(b, _consts[127])))
	if base.B2i32(L == 0)|base.B2i32(L != ae) != 0 {
		Q = L
		R = ae
		goto h
	}
	N = e + 1
	O = 8430000
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if k == 0 {
		Q = k
		R = P
		goto h
	}
	af = 1
	if k == P {
		N = N + af
		O = O + af
		goto u
	}
	Q = k
	R = P
h:
	if Q-R != 0 {
		goto v
	}
	S = 524301
	ag = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if ag == 0 {
		c = S
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if T == 0 {
		c = S
		goto a
	}
	m.StepsLeft = a - 1
	az = Fn18585(m, T)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	aA = Fn6415(m, ag, T, az)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA == 0 {
		c = S
		goto a
	}
c:
	ah = g + 1
	if l2 == 0 {
		goto w
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l2)))
	ai = aC
x:
	if ah < ai {
		g = ah
		goto n
	}
	goto m
p:
	t = 524301
	X = *(*int32)(unsafe.Add(b, uint32(f)))
	if X == 0 {
		c = t
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if u == 0 {
		c = t
		goto a
	}
	m.StepsLeft = a - 1
	aq = Fn18585(m, u)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ar = Fn6415(m, X, u, aq)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar == 0 {
		c = t
		goto a
	}
	goto c
r:
	B = 524301
	aa = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if aa == 0 {
		c = B
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if C == 0 {
		c = B
		goto a
	}
	m.StepsLeft = a - 1
	at = Fn18585(m, C)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	au = Fn6415(m, aa, C, at)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au == 0 {
		c = B
		goto a
	}
	goto c
t:
	J = 524301
	ad = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if ad == 0 {
		c = J
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if K == 0 {
		c = J
		goto a
	}
	m.StepsLeft = a - 1
	aw = Fn18585(m, K)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ax = Fn6415(m, ad, K, aw)
	b = m.M
	a = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax != 0 {
		goto c
	}
	c = J
	goto a
v:
	c = 524550
	goto a
w:
	ai = -1
	goto x
}
func Fn7715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, N, c, e, O, P, s, Q, t, R, u, S, f, l, T, U int32
	var V, d, v, W, g, h, n, X, o, Y, w, x, Z, y, i, p int32
	var aa, q, ab, z, A, ac, B, C, ad, D, ae, E, af, ag, F, ah int32
	var G, ai, aj, ak, al, H, j, am, an, ao, ap, aq, I, ar, J, as int32
	var at, K, au, L, av, aw, k int32
	r = 0
	N = m.G0
	c = N - 32
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn6253(m, r)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, t, 8821153)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 524303, u, u)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = t
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return k
g:
	f = r
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = 0
	if base.B2i32(l2 == l)|base.B2i32(f < l) != 0 {
		d = l
		goto d
	}
	T = *(*int32)(unsafe.Add(b, uint32(l2)))
	if T <= f {
		d = 0
		goto d
	}
	U = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	V = *(*int32)(unsafe.Add(b, uint32(U+f<<2)))
	d = V
d:
	v = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if v == 0 {
		goto i
	}
	g = v
j:
	h = g
	n = 8425690
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	o = Fn6282(m, X)
	b = m.M
	a = m.StepsLeft
	Y = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	w = Fn6282(m, Y)
	b = m.M
	a = m.StepsLeft
	if o != w {
		y = w
		goto l
	}
	x = 1
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if Z != 0 {
		h = h + x
		n = n + x
		goto k
	}
	y = o
l:
	if o-y != 0 {
		goto m
	}
	C = 13241152
n:
	ad = *(*int32)(unsafe.Add(b, uint32(C)))
	H = ad
o:
	m.StepsLeft = a - 1
	j = Fn6420(m, 2)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	an = Fn6624(m, j, H)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	ap = Fn6261(m, e, j)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap <= 0 {
		goto c
	}
	I = f + 1
	if l2 == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l2)))
	J = ar
q:
	if J <= I {
		k = e
		goto b
	}
	f = I
	goto h
a:
	m.StepsLeft = a
	return 0
f:
	if l2 == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(b, uint32(l2)))
	s = P
s:
	if s <= 0 {
		k = e
		goto b
	}
	goto g
r:
	s = -1
	goto s
e:
	m.StepsLeft = a - 1
	Fn6264(m, e, 3615)
	b = m.M
	a = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6418(m, L)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = 0
	goto b
t:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8821153)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 524301, K, K)
	b = m.M
	a = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	L = j
	goto e
i:
	W = *(*int32)(unsafe.Add(b, uint32(d)+4))
	g = W
	goto j
u:
	m.StepsLeft = a - 1
	D = Fn18569(m, g, c+28, 10)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+28))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if base.B2i32(af|base.B2i32(g == E) == 0)&base.B2i32(uint32(D) < 65536) != 0 {
		H = D
		goto o
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, F, 8821153)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	G = 0
	m.StepsLeft = a - 1
	Fn11734(m, 34, 143, G, G)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = ak
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 8852032
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = aj
	*(*int32)(unsafe.Add(b, uint32(c))) = 8852081
	m.StepsLeft = a - 1
	Fn11730(m, 4, c)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	L = F
	goto e
m:
	i = g
	p = 8878517
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	q = Fn6282(m, aa)
	b = m.M
	a = m.StepsLeft
	ab = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	z = Fn6282(m, ab)
	b = m.M
	a = m.StepsLeft
	if q != z {
		B = z
		goto w
	}
	A = 1
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ac != 0 {
		i = i + A
		p = p + A
		goto v
	}
	B = q
w:
	if q-B != 0 {
		goto u
	}
	C = 13241160
	goto n
c:
	goto t
p:
	J = -1
	goto q
}
func Fn7817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, ab, ac, ad, v, w, r, x, k, o, d, p, s, y, z int32
	var ae, af, A, ag, B, C, q, D, E, F, G, ah, ai, g, aj, H int32
	var ak, al, am, an, I, J, K, L, N, O, l, f, h, P, ao, i int32
	var ap, Q, aq, ar, as, R, S, T, U, t, V, W, n, X, Y, at int32
	var au, j, Z, u, aa int32
	e = 0
	if base.B2i32(l1 == e)|base.B2i32(l2 <= e) != 0 {
		j = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
		j = e
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ab == 0 {
		j = e
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ac & -16
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r = v + w
	x = ad - r
	if x < l2 {
		goto d
	}
	W = l1
	n = l2
	X = e
	Y = r
e:
	if n != 0 {
		goto f
	}
g:
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = au + n
	m.StepsLeft = b
	return n + X
b:
	if 0 < u {
		goto h
	}
	aa = Z
i:
	m.StepsLeft = b
	return aa
a:
	m.StepsLeft = b
	return j
d:
	k = l1
	o = l2
	d = x
	p = e
	s = w
	y = r
	z = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s != 0 {
		goto k
	}
	L = k
	N = o
	O = p
l:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	l = L
	f = N
	h = O
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P <= f {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	U = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = T + U
	V = P - t
	if V < f {
		k = l
		o = f
		d = V
		p = h
		s = U
		y = t
		z = T
		goto j
	}
	W = l
	n = f
	X = h
	Y = t
	goto e
k:
	if 0 < d {
		goto o
	}
	B = k
	C = o
	q = p
	D = s
	E = z
p:
	F = D
	G = E
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	g = Fn6326(m, ah, ai+G, F)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if g <= 0 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	I = an + g
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	K = J - g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	if g != J {
		F = K
		G = I
		goto q
	}
	L = B
	N = C
	O = q
	goto l
o:
	if d != 0 {
		goto s
	}
t:
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	A = af + d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	ag = *(*int32)(unsafe.Add(a, uint32(c)+28))
	B = k + d
	C = o - d
	q = d + p
	D = A
	E = ag
	goto p
s:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, ae+y, k, d)
	goto t
c:
	m.StepsLeft = b
	return 0
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ak = *(*int32)(unsafe.Add(a, uint32(H)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	am = *(*int32)(unsafe.Add(a, uint32(H)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = al | am&15
	if 0 <= g {
		j = q
		goto a
	}
	Z = g
	u = q
	goto b
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	i = Fn6326(m, ao, l, f)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	if i <= 0 {
		goto u
	}
	R = i + h
	S = f - i
	if S != 0 {
		l = l + i
		f = S
		h = R
		goto m
	}
	j = R
	goto a
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	as = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ar | as&15
	if 0 <= i {
		j = h
		goto a
	}
	Z = i
	u = h
	goto b
f:
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	base.MemoryCopy(m, at+Y, W, n)
	goto g
h:
	aa = u
	goto i
}
func Fn7910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, d, u, k, l, v, w, n, x, o, y, c, z, A, B, C int32
	var p, D, E, F, q, r, G, H, I, h, J, K, i, L, N, O int32
	var e, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, f, ac int32
	var ad, ae, af, ag, s, ah, j, ai, aj, g int32
	_, _, _, _, _, _ = E, N, R, U, aa, ad
	t = m.G0
	d = t - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = u
	if l1 != 0 {
		goto g
	}
h:
	m.StepsLeft = a - 1
	l = Fn8222(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto d
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, n, 8406702)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 524294, o, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = n
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return g
d:
	m.StepsLeft = a - 1
	z = Fn8223(m, c, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	E = Fn6310(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	r = *(*int32)(unsafe.Add(b, uint32(q)+96))
	if r != 0 {
		goto j
	}
	h = q
k:
	J = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if J == 0 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	i = Fn7883(m, d+12, l3)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if i == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	e = Fn7903(m, i, l4, l5)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7885(m, i)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if e == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn8226(m, c)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l1 != 0 {
		goto p
	}
q:
	m.StepsLeft = a - 1
	U = Fn6311(m)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	W = Fn8229(m, l0)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Y = Fn8235(m, e)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if W == Y {
		f = e
		goto e
	}
	j = e
r:
	if l1 != 0 {
		goto s
	}
f:
	m.StepsLeft = a - 1
	Fn8226(m, j)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
t:
	g = 0
	goto c
g:
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	if k != 0 {
		c = k
		goto d
	}
	goto h
a:
	m.StepsLeft = a
	return 0
b:
	j = c
	goto r
i:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8406702)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 163, p, p)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
u:
	m.StepsLeft = a - 1
	ad = Fn6313(m)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8406702)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11734(m, 13, 524301, s, s)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
e:
	ac = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(l2))) = ac
	if l1 == 0 {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	g = f
	goto c
v:
	m.StepsLeft = a - 1
	aa = Fn6313(m)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = c
	goto e
j:
	m.StepsLeft = a - 1
	G = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, d+12, l3)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = I
	goto k
l:
	K = *(*int32)(unsafe.Add(b, uint32(h)+160))
	if K == 0 {
		goto u
	}
	goto m
n:
	m.StepsLeft = a - 1
	N = Fn6313(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = a - 1
	R = Fn6313(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	goto q
s:
	ai = *(*int32)(unsafe.Add(b, uint32(l1)))
	if ai == j {
		goto t
	}
	goto f
	goto f
}
func Fn8061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, aj, ba, bb, bc, ak, al, bd, N, be, c, am, bf, p, f, bg int32
	var g, bh, h, bi, i, bj, j, bk, e, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, an, ao, O, q, bu, r, ap, s, aq, ar, bv, as, bw, at int32
	var au, t, P, av, aw, Q, u, bx, v, ax, w, ay, az, by, aA, bz int32
	var aB, aC, x, R, aD, aE, S, y, bA, z, aF, A, aG, aH, bB, aI int32
	var bC, aJ, aK, B, T, aL, aM, bD, bE, k, l, aN, aO, U, C, bF int32
	var D, aP, E, aQ, aR, bG, aS, bH, aT, aU, F, V, n, W, o, bI int32
	var bJ, aV, aW, X, G, bK, H, aX, I, aY, aZ, bL, a0, bM, a1, a2 int32
	var J, Y, d, a3, bN, a4, Z, bO, K, aa, L, ab, a5, ac, a6, bP int32
	var bQ, ad, ae, a7, af, bR, bS, ag, bT, bU, a8, a9, bV, ah int32
	ai = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if ba != bc {
		ah = ai
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if al == 0 {
		goto i
	}
	if ak != al {
		ah = ai
		goto c
	}
i:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bd&2 != 0 {
		goto s
	}
	if l2 != 0 {
		c = l2
		am = 0
		goto j
	}
	m.StepsLeft = b - 1
	N = Fn6428(m)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if N != 0 {
		c = N
		am = N
		goto j
	}
	m.StepsLeft = b
	return -1
c:
	m.StepsLeft = b
	return ah
s:
	m.StepsLeft = b
	return 0
j:
	m.StepsLeft = b - 1
	Fn6432(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	p = -1
	m.StepsLeft = b - 1
	f = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	i = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	j = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if e == 0 {
		d = p
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, g, h, c)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo == 0 {
		goto t
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	m.StepsLeft = b - 1
	bs = m.T0[br].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, i, j, e, c)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if bs == 0 {
		goto u
	}
	if i != 0 {
		goto v
	}
	an = 0
w:
	if an == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O != 0 {
		goto y
	}
	q = 1
z:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if O != bu {
		t = q
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ap < r {
		t = q
		goto d
	}
	if ap <= r {
		goto A
	}
B:
	if O != 0 {
		goto C
	}
	au = -1
D:
	t = au
d:
	P = t
k:
	if P != 0 {
		goto E
	}
	if j != 0 {
		goto F
	}
	av = 0
G:
	if av == 0 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Q != 0 {
		goto I
	}
	u = 1
J:
	bx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Q != bx {
		x = u
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ax < v {
		x = u
		goto e
	}
	if ax <= v {
		goto K
	}
L:
	if Q != 0 {
		goto M
	}
	aC = -1
N:
	x = aC
e:
	R = x
l:
	if R != 0 {
		goto O
	}
	if e != 0 {
		goto P
	}
	aD = 0
Q:
	if aD == 0 {
		goto R
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if S != 0 {
		goto S
	}
	y = 1
T:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S != bA {
		B = y
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aF < z {
		B = y
		goto f
	}
	if aF <= z {
		goto U
	}
V:
	if S != 0 {
		goto W
	}
	aK = -1
X:
	B = aK
f:
	T = B
m:
	if T != 0 {
		goto Y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aL == 0 {
		d = p
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aM == 0 {
		d = p
		goto a
	}
	m.StepsLeft = b - 1
	bD = Fn8062(m, l0, aL, aM, c)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	if bD != 0 {
		goto Z
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		d = p
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		d = p
		goto a
	}
	if l != 0 {
		goto aa
	}
	aN = 0
ab:
	if aN == 0 {
		goto ac
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if U != 0 {
		goto ad
	}
	C = 1
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if U != bF {
		F = C
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aP < D {
		F = C
		goto g
	}
	if aP <= D {
		goto af
	}
ag:
	if U != 0 {
		goto ah
	}
	aU = -1
ai:
	F = aU
g:
	V = F
n:
	if V != 0 {
		d = 1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bI == W {
		d = W
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bJ == 0 {
		d = W
		goto a
	}
	if n != 0 {
		goto aj
	}
	aV = 0
ak:
	if aV == 0 {
		goto al
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if X != 0 {
		goto am
	}
	G = 1
an:
	bK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if X != bK {
		J = G
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aX < H {
		J = G
		goto h
	}
	if aX <= H {
		goto ao
	}
ap:
	if X != 0 {
		goto aq
	}
	a2 = -1
ar:
	J = a2
h:
	Y = J
o:
	d = base.B2i32(Y != 0)
a:
	if c != 0 {
		goto as
	}
p:
	m.StepsLeft = b - 1
	Fn6431(m, am)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV == 0 {
		ah = d
		goto c
	}
b:
	m.StepsLeft = b
	return 0
t:
	d = 1
	goto a
u:
	d = 1
	goto a
v:
	an = f
	goto w
x:
	if f != 0 {
		goto at
	}
	ao = base.B2i32(i != 0)
au:
	P = ao
	goto k
at:
	ao = -1
	goto au
y:
	q = -1
	goto z
A:
	s = r<<2 - 4
	aq = r + 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = aq - 1
	if ar <= 0 {
		goto aw
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(bv+s)))
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(bw+s)))
	if uint32(at) < uint32(as) {
		t = q
		goto d
	}
	if uint32(at) <= uint32(as) {
		s = s - 4
		aq = ar
		goto av
	}
	goto B
aw:
	P = 0
	goto k
C:
	au = 1
	goto D
E:
	d = 1
	goto a
F:
	av = g
	goto G
H:
	if g != 0 {
		goto ax
	}
	aw = base.B2i32(j != 0)
ay:
	R = aw
	goto l
ax:
	aw = -1
	goto ay
I:
	u = -1
	goto J
K:
	w = v<<2 - 4
	ay = v + 1
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = ay - 1
	if az <= 0 {
		goto aA
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(by+w)))
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = *(*int32)(unsafe.Add(a, uint32(bz+w)))
	if uint32(aB) < uint32(aA) {
		x = u
		goto e
	}
	if uint32(aB) <= uint32(aA) {
		w = w - 4
		ay = az
		goto az
	}
	goto L
aA:
	R = 0
	goto l
M:
	aC = 1
	goto N
O:
	d = 1
	goto a
P:
	aD = h
	goto Q
R:
	if h != 0 {
		goto aB
	}
	aE = base.B2i32(e != 0)
aC:
	T = aE
	goto m
aB:
	aE = -1
	goto aC
S:
	y = -1
	goto T
U:
	A = z<<2 - 4
	aG = z + 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = aG - 1
	if aH <= 0 {
		goto aE
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(bB+A)))
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, uint32(bC+A)))
	if uint32(aJ) < uint32(aI) {
		B = y
		goto f
	}
	if uint32(aJ) <= uint32(aI) {
		A = A - 4
		aG = aH
		goto aD
	}
	goto V
aE:
	T = 0
	goto m
W:
	aK = 1
	goto X
Y:
	d = 1
	goto a
Z:
	d = 1
	goto a
aa:
	aN = k
	goto ab
ac:
	if k != 0 {
		goto aF
	}
	aO = base.B2i32(l != 0)
aG:
	V = aO
	goto n
aF:
	aO = -1
	goto aG
ad:
	C = -1
	goto ae
af:
	E = D<<2 - 4
	aQ = D + 1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = aQ - 1
	if aR <= 0 {
		goto aI
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = *(*int32)(unsafe.Add(a, uint32(bG+E)))
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	aT = *(*int32)(unsafe.Add(a, uint32(bH+E)))
	if uint32(aT) < uint32(aS) {
		F = C
		goto g
	}
	if uint32(aT) <= uint32(aS) {
		E = E - 4
		aQ = aR
		goto aH
	}
	goto ag
aI:
	V = 0
	goto n
ah:
	aU = 1
	goto ai
aj:
	aV = o
	goto ak
al:
	if o != 0 {
		goto aJ
	}
	aW = base.B2i32(n != 0)
aK:
	Y = aW
	goto o
aJ:
	aW = -1
	goto aK
am:
	G = -1
	goto an
ao:
	I = H<<2 - 4
	aY = H + 1
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = aY - 1
	if aZ <= 0 {
		goto aM
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = *(*int32)(unsafe.Add(a, uint32(bL+I)))
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = *(*int32)(unsafe.Add(a, uint32(bM+I)))
	if uint32(a1) < uint32(a0) {
		J = G
		goto h
	}
	if uint32(a1) <= uint32(a0) {
		I = I - 4
		aY = aZ
		goto aL
	}
	goto ap
aM:
	Y = 0
	goto o
aq:
	a2 = 1
	goto ar
as:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if a3 != 0 {
		goto aN
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = bN - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a4
	Z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = *(*int32)(unsafe.Add(a, uint32(bO+a4<<2)))
	if uint32(Z) <= uint32(K) {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = Z - K
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa - L
	ab = 1
	a5 = (aa - ab) & 15
	if L&ab == 0 {
		ad = L
		ae = a5
		goto r
	}
	ac = 1
	a6 = L - ac
	if aa&15 != ac {
		ad = a6
		ae = a5 - ac
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bQ
	ad = a6
	ae = 15
r:
	if Z == K+ab {
		goto q
	}
	a7 = ad
	af = ae
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 0 {
		goto aP
	}
	ag = af - 1
aQ:
	if ag != 0 {
		goto aR
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bU
	a8 = 15
aS:
	a9 = a7 - 2
	if a9 != 0 {
		a7 = a9
		af = a8
		goto aO
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	goto p
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a3 - 1
	goto p
aP:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bS
	ag = 15
	goto aQ
aR:
	a8 = ag - 1
	goto aS
}
func Fn8169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a9, l, ap, ba, y, bb, z, bc, bd, j, be, aq, c, A, ar, B int32
	var as, at, C, au, D, av, aw, E, ax, ay, F, az, aA, G, aB, d int32
	var g, e, k, bf, H, n, o, I, aC, J, aD, aE, K, p, L, q int32
	var aF, aG, aH, N, O, r, aI, P, aJ, aK, Q, f, h, bg, aL, bh int32
	var s, bi, aM, aN, aO, i, R, aP, S, T, U, t, aQ, V, W, X int32
	var aR, Y, Z, aa, u, aS, ab, ac, ad, aT, ae, af, ag, v, aU, ah int32
	var ai, aj, bj, ak, w, al, aV, aW, aX, bk, aY, aZ, a0, a1, a2, am int32
	var a3, a4, a5, a6, bl, a7, an, a8, ao, bm, x int32
	_ = bc
	a9 = m.G0
	l = a9 - 16
	m.G0 = l
	m.StepsLeft = b - 1
	ap = Fn8153(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	if ap <= 0 {
		x = ap
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l0 == 1 {
		goto m
	}
	if base.B2i32(l0 != 8)|base.B2i32(y != 1) != 0 {
		goto e
	}
n:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(z) <= 4294967292 {
		goto o
	}
	j = l2 + 40
	be = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[128])))
	aq = 3
	c = *(*int32)(unsafe.Add(a, uint32(be<<(uint(aq)%32))+uint32(_consts[129])))
	A = 49
	if (j^c)&aq != 0 {
		goto p
	}
	if c&3 == 0 {
		goto q
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ar)
	if ar == 0 {
		goto r
	}
	B = l2 + 41
	as = 48
	at = 0
	C = c + 1
	if base.B2i32(C&3 == at)|0 == at {
		goto s
	}
	d = as
	g = C
	e = B
	k = 1
b:
	if k == 0 {
		Q = e
		goto f
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bf == 0 {
		goto t
	}
	if uint32(d) < 4 {
		p = d
		L = g
		q = e
		goto g
	}
	H = d
	n = g
	o = e
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = -2139062144
	if (16843008-I|I)&aC != aC {
		aF = H
		aG = n
		aH = o
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	J = 4
	aD = o + J
	aE = n + J
	K = H - J
	if 3 < uint32(K) {
		H = K
		n = aE
		o = aD
		goto u
	}
	p = K
	L = aE
	q = aD
g:
	if p == 0 {
		Q = q
		goto f
	}
	aF = p
	aG = L
	aH = q
v:
	N = aF
	O = aG
	r = aH
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aI)
	if aI == 0 {
		goto x
	}
	P = 1
	aJ = r + P
	aK = N - P
	if aK != 0 {
		N = aK
		O = O + P
		r = aJ
		goto w
	}
	Q = aJ
f:
	f = 0
	h = Q
a:
	if f != 0 {
		goto y
	}
z:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+89)) = uint8(bg)
A:
	aL = l2 + 40
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aL
	m.StepsLeft = b - 1
	bh = Fn18585(m, aL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = bh
e:
	m.StepsLeft = b - 1
	s = Fn8152(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	if s <= 0 {
		x = s
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aN = 2
	if base.B2i32(base.B2i32(l0 == 7)&base.B2i32(aM == aN) == 0)&(base.B2i32(l0 != aN)|base.B2i32(aM != 1)) != 0 {
		x = s
		goto d
	}
	aO = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if base.B2i32(R == aO)|base.B2i32(R != aP) != 0 {
		V = R
		W = aP
		goto h
	}
	S = i + 1
	T = 8426844
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if t == 0 {
		V = t
		W = U
		goto h
	}
	aQ = 1
	if t == U {
		S = S + aQ
		T = T + aQ
		goto B
	}
	V = t
	W = U
h:
	if V-W == 0 {
		aj = aO
		goto i
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if base.B2i32(X == 0)|base.B2i32(X != aR) != 0 {
		ab = X
		ac = aR
		goto j
	}
	Y = i + 1
	Z = 8412409
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if u == 0 {
		ab = u
		ac = aa
		goto j
	}
	aS = 1
	if u == aa {
		Y = Y + aS
		Z = Z + aS
		goto C
	}
	ab = u
	ac = aa
j:
	if ab-ac == 0 {
		aj = 1
		goto i
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if base.B2i32(ad == 0)|base.B2i32(ad != aT) != 0 {
		ah = ad
		ai = aT
		goto k
	}
	ae = i + 1
	af = 8548784
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if v == 0 {
		ah = v
		ai = ag
		goto k
	}
	aU = 1
	if v == ag {
		ae = ae + aU
		af = af + aU
		goto D
	}
	ah = v
	ai = ag
k:
	if ah-ai != 0 {
		goto E
	}
	aj = 2
i:
	bj = *(*int32)(unsafe.Add(a, uint32(aj<<3)+uint32(_consts[133])))
	ao = bj
F:
	if l0 == 2 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ao
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	x = s
d:
	m.G0 = l + 16
	m.StepsLeft = b
	return x
c:
	m.StepsLeft = b
	return 0
m:
	if y == 1 {
		goto I
	}
	if y == 2 {
		goto n
	}
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 50
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bb
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 40
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	m.StepsLeft = b - 1
	bc = Fn6348(m, l2+40, 50, 8760288, l)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	goto A
p:
	p = A
	L = c
	q = j
	goto g
q:
	d = A
	g = c
	e = j
	k = 1
	goto b
r:
	f = A
	h = j
	goto a
s:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(au)
	if au == 0 {
		f = as
		h = B
		goto a
	}
	D = l2 + 42
	av = 47
	aw = 0
	E = c + 2
	if base.B2i32(E&3 == aw)|0 != aw {
		d = av
		g = E
		e = D
		k = 1
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ax)
	if ax == 0 {
		f = av
		h = D
		goto a
	}
	ay = 3
	F = l2 + 43
	az = 46
	aA = 0
	G = c + ay
	if base.B2i32(G&ay == aA)|0 != aA {
		d = az
		g = G
		e = F
		k = 1
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aB)
	if aB == 0 {
		f = az
		h = F
		goto a
	}
	d = 45
	g = c + 4
	e = l2 + 44
	k = 1
	goto b
t:
	f = d
	h = e
	goto a
x:
	f = N
	h = r
	goto a
y:
	base.MemoryFill(m, h, int32(0), f)
	goto z
E:
	ak = i
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = ak + 1
	al = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	aV = al & 255
	if base.B2i32(aV == 32)|base.B2i32(4294967290 < uint32(al-14)) != 0 {
		ak = w
		goto J
	}
	aW = 1
	switch aV - 43 {
	case 0:
		aX = aW
		goto l
	default:
	case 2:
		goto K
	}
	aY = w - 1
	aZ = al
	a0 = aW
L:
	a1 = 0
	a2 = aZ - 48
	if uint32(a2) <= 9 {
		goto M
	}
	an = a1
N:
	if a0 != 0 {
		goto O
	}
	a8 = an
P:
	ao = a8
	goto F
l:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	aY = w
	aZ = bk
	a0 = aX
	goto L
K:
	aX = 0
	goto l
M:
	am = aY + 1
	a3 = a2
	a4 = a1
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = 10
	a6 = a4*a5 - a3
	bl = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	a7 = bl - 48
	if uint32(a7) < uint32(a5) {
		am = am + 1
		a3 = a7
		a4 = a6
		goto Q
	}
	an = a6
	goto N
O:
	a8 = 0 - an
	goto P
G:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ao
	goto H
}
func Fn8236(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aD, d, e, r, aE, s, aF, Q, R, aG, S, aH, f, t, aI, u int32
	var aJ, T, U, aK, V, aL, g, v, aM, w, aN, W, X, aO, Y, aP int32
	var h, x, aQ, y, aR, Z, aa, aS, ab, aT, i, z, aU, A, aV, ac int32
	var ad, aW, ae, aX, j, B, aY, C, aZ, af, ag, a0, ah, a1, k, D int32
	var a2, E, a3, ai, aj, a4, ak, a5, l, F, a6, G, a7, al, am, a8 int32
	var an, a9, n, H, ba, I, bb, ao, ap, bc, aq, bd, o, J, be, K int32
	var bf, ar, as, bg, at, bh, p, L, bi, N, bj, au, av, bk, aw, bl int32
	var q, O, bm, P, bn, ax, ay, bo, az, bp, bq, br, aA, bs, aB, bt int32
	var bu, aC, bv, bw, c int32
	aD = m.G0
	d = aD - 16
	m.G0 = d
	e = l0
	r = 8832266
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	m.StepsLeft = a - 1
	s = Fn6282(m, aE)
	b = m.M
	a = m.StepsLeft
	aF = int32(*(*int8)(unsafe.Add(b, uint32(r))))
	m.StepsLeft = a - 1
	Q = Fn6282(m, aF)
	b = m.M
	a = m.StepsLeft
	if s != Q {
		S = Q
		goto d
	}
	R = 1
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if aG != 0 {
		e = e + R
		r = r + R
		goto c
	}
	S = s
d:
	if s-S == 0 {
		goto e
	}
	f = l0
	t = 8795922
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = int32(*(*int8)(unsafe.Add(b, uint32(f))))
	m.StepsLeft = a - 1
	u = Fn6282(m, aI)
	b = m.M
	a = m.StepsLeft
	aJ = int32(*(*int8)(unsafe.Add(b, uint32(t))))
	m.StepsLeft = a - 1
	T = Fn6282(m, aJ)
	b = m.M
	a = m.StepsLeft
	if u != T {
		V = T
		goto g
	}
	U = 1
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if aK != 0 {
		f = f + U
		t = t + U
		goto f
	}
	V = u
g:
	if u-V == 0 {
		goto h
	}
	g = l0
	v = 8829400
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	m.StepsLeft = a - 1
	w = Fn6282(m, aM)
	b = m.M
	a = m.StepsLeft
	aN = int32(*(*int8)(unsafe.Add(b, uint32(v))))
	m.StepsLeft = a - 1
	W = Fn6282(m, aN)
	b = m.M
	a = m.StepsLeft
	if w != W {
		Y = W
		goto j
	}
	X = 1
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if aO != 0 {
		g = g + X
		v = v + X
		goto i
	}
	Y = w
j:
	if w-Y == 0 {
		goto k
	}
	h = l0
	x = 8854311
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aQ = int32(*(*int8)(unsafe.Add(b, uint32(h))))
	m.StepsLeft = a - 1
	y = Fn6282(m, aQ)
	b = m.M
	a = m.StepsLeft
	aR = int32(*(*int8)(unsafe.Add(b, uint32(x))))
	m.StepsLeft = a - 1
	Z = Fn6282(m, aR)
	b = m.M
	a = m.StepsLeft
	if y != Z {
		ab = Z
		goto m
	}
	aa = 1
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if aS != 0 {
		h = h + aa
		x = x + aa
		goto l
	}
	ab = y
m:
	if y-ab == 0 {
		goto n
	}
	i = l0
	z = 8857172
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aU = int32(*(*int8)(unsafe.Add(b, uint32(i))))
	m.StepsLeft = a - 1
	A = Fn6282(m, aU)
	b = m.M
	a = m.StepsLeft
	aV = int32(*(*int8)(unsafe.Add(b, uint32(z))))
	m.StepsLeft = a - 1
	ac = Fn6282(m, aV)
	b = m.M
	a = m.StepsLeft
	if A != ac {
		ae = ac
		goto p
	}
	ad = 1
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if aW != 0 {
		i = i + ad
		z = z + ad
		goto o
	}
	ae = A
p:
	if A-ae == 0 {
		goto q
	}
	j = l0
	B = 8854288
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	m.StepsLeft = a - 1
	C = Fn6282(m, aY)
	b = m.M
	a = m.StepsLeft
	aZ = int32(*(*int8)(unsafe.Add(b, uint32(B))))
	m.StepsLeft = a - 1
	af = Fn6282(m, aZ)
	b = m.M
	a = m.StepsLeft
	if C != af {
		ah = af
		goto s
	}
	ag = 1
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if a0 != 0 {
		j = j + ag
		B = B + ag
		goto r
	}
	ah = C
s:
	if C-ah == 0 {
		goto t
	}
	k = l0
	D = 8857151
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = int32(*(*int8)(unsafe.Add(b, uint32(k))))
	m.StepsLeft = a - 1
	E = Fn6282(m, a2)
	b = m.M
	a = m.StepsLeft
	a3 = int32(*(*int8)(unsafe.Add(b, uint32(D))))
	m.StepsLeft = a - 1
	ai = Fn6282(m, a3)
	b = m.M
	a = m.StepsLeft
	if E != ai {
		ak = ai
		goto v
	}
	aj = 1
	a4 = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if a4 != 0 {
		k = k + aj
		D = D + aj
		goto u
	}
	ak = E
v:
	if E-ak == 0 {
		goto w
	}
	l = l0
	F = 8879633
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a6 = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	m.StepsLeft = a - 1
	G = Fn6282(m, a6)
	b = m.M
	a = m.StepsLeft
	a7 = int32(*(*int8)(unsafe.Add(b, uint32(F))))
	m.StepsLeft = a - 1
	al = Fn6282(m, a7)
	b = m.M
	a = m.StepsLeft
	if G != al {
		an = al
		goto y
	}
	am = 1
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if a8 != 0 {
		l = l + am
		F = F + am
		goto x
	}
	an = G
y:
	if G-an == 0 {
		goto z
	}
	n = l0
	H = 8816111
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	m.StepsLeft = a - 1
	I = Fn6282(m, ba)
	b = m.M
	a = m.StepsLeft
	bb = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	m.StepsLeft = a - 1
	ao = Fn6282(m, bb)
	b = m.M
	a = m.StepsLeft
	if I != ao {
		aq = ao
		goto B
	}
	ap = 1
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if bc != 0 {
		n = n + ap
		H = H + ap
		goto A
	}
	aq = I
B:
	if I-aq == 0 {
		goto C
	}
	o = l0
	J = 8816084
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = int32(*(*int8)(unsafe.Add(b, uint32(o))))
	m.StepsLeft = a - 1
	K = Fn6282(m, be)
	b = m.M
	a = m.StepsLeft
	bf = int32(*(*int8)(unsafe.Add(b, uint32(J))))
	m.StepsLeft = a - 1
	ar = Fn6282(m, bf)
	b = m.M
	a = m.StepsLeft
	if K != ar {
		at = ar
		goto E
	}
	as = 1
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if bg != 0 {
		o = o + as
		J = J + as
		goto D
	}
	at = K
E:
	if K-at == 0 {
		goto F
	}
	p = l0
	L = 8782140
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bi = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	m.StepsLeft = a - 1
	N = Fn6282(m, bi)
	b = m.M
	a = m.StepsLeft
	bj = int32(*(*int8)(unsafe.Add(b, uint32(L))))
	m.StepsLeft = a - 1
	au = Fn6282(m, bj)
	b = m.M
	a = m.StepsLeft
	if N != au {
		aw = au
		goto H
	}
	av = 1
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if bk != 0 {
		p = p + av
		L = L + av
		goto G
	}
	aw = N
H:
	if N-aw == 0 {
		goto I
	}
	q = l0
	O = 8832310
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*int8)(unsafe.Add(b, uint32(q))))
	m.StepsLeft = a - 1
	P = Fn6282(m, bm)
	b = m.M
	a = m.StepsLeft
	bn = int32(*(*int8)(unsafe.Add(b, uint32(O))))
	m.StepsLeft = a - 1
	ax = Fn6282(m, bn)
	b = m.M
	a = m.StepsLeft
	if P != ax {
		az = ax
		goto K
	}
	ay = 1
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if bo != 0 {
		q = q + ay
		O = O + ay
		goto J
	}
	az = P
K:
	if P-az == 0 {
		goto L
	}
	m.StepsLeft = a - 1
	bq = Fn6563(m, l0)
	b = m.M
	a = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aA = Fn8828(m, d+8, bq)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	if aA != 0 {
		goto M
	}
N:
	m.StepsLeft = a - 1
	bt = Fn6564(m, l0)
	b = m.M
	a = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	aC = Fn8828(m, d+12, bt)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if aC == 0 {
		goto O
	}
	bw = *(*int32)(unsafe.Add(b, uint32(aC)))
	c = bw
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
e:
	aH = *(*int32)(unsafe.Add(b, _consts[134]))
	c = aH
	goto a
h:
	aL = *(*int32)(unsafe.Add(b, _consts[135]))
	c = aL
	goto a
k:
	aP = *(*int32)(unsafe.Add(b, _consts[136]))
	c = aP
	goto a
n:
	aT = *(*int32)(unsafe.Add(b, _consts[137]))
	c = aT
	goto a
q:
	aX = *(*int32)(unsafe.Add(b, _consts[138]))
	c = aX
	goto a
t:
	a1 = *(*int32)(unsafe.Add(b, _consts[139]))
	c = a1
	goto a
w:
	a5 = *(*int32)(unsafe.Add(b, _consts[140]))
	c = a5
	goto a
z:
	a9 = *(*int32)(unsafe.Add(b, _consts[141]))
	c = a9
	goto a
C:
	bd = *(*int32)(unsafe.Add(b, _consts[142]))
	c = bd
	goto a
F:
	bh = *(*int32)(unsafe.Add(b, _consts[143]))
	c = bh
	goto a
I:
	bl = *(*int32)(unsafe.Add(b, _consts[144]))
	c = bl
	goto a
L:
	bp = *(*int32)(unsafe.Add(b, _consts[145]))
	c = bp
	goto a
b:
	m.StepsLeft = a
	return 0
M:
	aB = *(*int32)(unsafe.Add(b, uint32(aA)))
	if aB != 0 {
		c = aB
		goto a
	}
	goto N
O:
	c = 0
	goto a
}
func Fn8324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, g, A, d, B, C, h, D int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	e = 1
	switch l1 - e {
	case 0:
		goto g
	case 1:
		goto h
	case 2, 3, 5, 7, 8, 9, 11:
		goto e
	case 4, 6, 10:
		d = e
		goto c
	case 12:
		goto i
	default:
	}
	switch l1 - 4097 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
e:
	d = -2
c:
	m.StepsLeft = b
	return d
f:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8596849)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	h = 0
	m.StepsLeft = b - 1
	Fn11734(m, 10, 106, h, h)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8596849)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = b - 1
	Fn11734(m, 10, 150, g, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto e
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	m.StepsLeft = b
	return 1
g:
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l == 64 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n == 116 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o == 66 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p == 675 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q == 672 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r == 673 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s == 674 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t == 1096 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u == 1097 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v == 1098 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if w == 1099 {
		goto a
	}
	goto f
l:
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i == 64 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j == 675 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k == 672 {
		goto d
	}
	goto f
k:
	f = base.I32_rotl(l2, int32(27))
	if base.B2i32(8 < uint32(f))|base.B2i32(int32(1)<<(uint(f)%32)&417 == 0) != 0 {
		d = -2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	m.StepsLeft = b
	return 1
j:
	if l2 < 256 {
		d = -2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	m.StepsLeft = b
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	m.StepsLeft = b
	return 1
a:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	m.StepsLeft = b
	return 1
b:
	m.StepsLeft = b
	return 0
}
func Fn8553(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, u, j, v, w, x, y, z, k, d, A, B, C, D, E int32
	var l, F, G, H, g, I, n, h, J, o, i, p, K, c, q, L int32
	var N, O, P, Q, R, r, S, e, T, U, s, V int32
	_, _ = y, G
	if l1 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8397770)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 111, j, j)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
h:
	w = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if w != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	G = Fn8528(m, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.MemoryCopy(m, l0, l1, int32(156))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if I == 0 {
		c = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if n == 0 {
		c = g
		goto b
	}
	m.StepsLeft = b - 1
	h = Fn11736(m, n, 8993003, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = h
	if h == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if p == 0 {
		c = i
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	base.MemoryCopy(m, h, K, p)
	c = i
b:
	q = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if L&4 == 0 {
		e = q
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, 8, 0, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		e = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8397770)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 134, r, r)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = 0
c:
	m.StepsLeft = b
	return e
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto h
	}
	goto g
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8397770)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = b - 1
	Fn11734(m, 6, 190, s, s)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
i:
	x = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if x == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	y = Fn8528(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.MemoryCopy(m, l0, l1, int32(156))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = k
	d = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if d == k {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if A != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = B + 1
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+120))
	m.StepsLeft = b - 1
	l = m.T0[E].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = l
	if l != 0 {
		e = 1
		goto c
	}
	goto d
j:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	m.StepsLeft = b
	return o
}
func Fn8846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, y, g, z, h, q, A, B, r, i, C, D, E, s, j int32
	var F, c, G, H, I, J, e, K, L, N, t, O, P, Q, u, R int32
	var k, d, l, n, S, T, U, f, V, W, X, Y, v, Z, aa, ab int32
	var ac, ad, ae, af, ag, w, ah, ai, aj, x, ak int32
	_ = X
	o = 0
	m.StepsLeft = a - 1
	p = Fn11546(m, l0, o)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g = Fn6371(m, l0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	if base.B2i32(g == h)|base.B2i32(p == h) == h {
		goto f
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8497539)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 786691, w, w)
	b = m.M
	a = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
g:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8497539)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = a - 1
	Fn11734(m, 6, 786691, x, x)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	if l2 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	i = Fn11546(m, l0, 14)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		goto i
	}
d:
	s = 0
	m.StepsLeft = a - 1
	j = Fn6359(m, l0, l1, s, s)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
k:
	goto c
h:
	m.StepsLeft = a - 1
	q = Fn11546(m, l0, 14)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if q != 0 {
		goto l
	}
	r = 0
m:
	if r == 0 {
		goto d
	}
	goto g
l:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(q)+4)))
	r = B & 1
	goto m
i:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(i)+4)))
	E = D | 1
	*(*uint8)(unsafe.Add(b, uint32(i)+4)) = uint8(E)
	goto d
n:
	m.StepsLeft = a - 1
	H = Fn6359(m, l0, l1, c, j)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	e = Fn11546(m, l0, 1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(b, uint32(e)+16))
	Q = *(*int32)(unsafe.Add(b, uint32(P)))
	if base.B2i32(Q == 1) == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if u == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(b, uint32(u)))
	k = R
r:
	if 0 < k {
		goto s
	}
b:
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	Fn6271(m, aa)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = l1
	m.StepsLeft = a - 1
	ac = Fn6386(m, p)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7395(m, l0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = a
	return ac
j:
	m.StepsLeft = a - 1
	c = Fn11736(m, j, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	goto k
o:
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
p:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8658802)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11734(m, 15, 786691, t, t)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
q:
	k = -1
	goto r
s:
	d = o
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+8))
	n = 0
	if base.B2i32(l == n)|base.B2i32(d < n) != 0 {
		f = n
		goto e
	}
	S = *(*int32)(unsafe.Add(b, uint32(l)))
	if S <= d {
		f = 0
		goto e
	}
	T = *(*int32)(unsafe.Add(b, uint32(l)+4))
	U = *(*int32)(unsafe.Add(b, uint32(T+d<<2)))
	f = U
e:
	V = *(*int32)(unsafe.Add(b, uint32(f)+16))
	W = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	v = d + 1
	if k != v {
		d = v
		goto t
	}
	goto b
	goto b
}
func Fn9015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var K, b, L, h, i, j, N, O, P, Q, R, S, T, k, U, V int32
	var l, W, n, X, o, Y, p, Z, q, aa, r, ab, ac, ad, s, d int32
	var c, e, t, ae, u, f, af, v, ag, w, ah, x, ai, y, aj, z int32
	var ak, A, al, B, am, C, an, D, ao, E, ap, F, aq, G, ar, H int32
	var as, at, au, av, aw, ax, I int32
	var J, ay, az, aA, aB int64
	K = m.G0
	b = K - 80
	m.G0 = b
	if base.B2i32(uint32(l2-16) < 4294967281)|base.B2i32(uint32(l3-17) < 4294967280) == 0 {
		goto a
	}
	I = -1
b:
	m.G0 = b + 80
	m.StepsLeft = g
	return I
a:
	base.MemoryFill(m, l0+72, int32(0), int32(80))
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1)) = J
	L = l3 << 4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	h = b - l2
	if l2 != 0 {
		goto c
	}
d:
	i = 1
	j = h + 15
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	O = N | i
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(O)
	ay = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	Q = P & 192
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = g - 1
	m.T0[S].(func(*base.Module, int32, int32, int32))(m, b+48, b - -64, R)
	a = m.M
	g = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	V = k ^ U
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(V)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	W = k ^ l
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(W)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	X = l ^ n
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(X)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	Y = n ^ o
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(Y)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	Z = o ^ p
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(Z)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	aa = p ^ q
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(aa)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	ab = q ^ r
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	ad = r ^ ac
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(ad)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	d = b + 16 | int32(uint32(s&56)>>3)
	c = s & 7
	e = l0 + 120
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	ae = t << (uint(c) % 32)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(ae)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	f = 8 - c
	af = int32(int64(u<<(uint(c)%32)) | int64(int32(uint32(t)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(af)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	ag = int32(int64(v<<(uint(c)%32)) | int64(int32(uint32(u)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(ag)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	ah = int32(int64(w<<(uint(c)%32)) | int64(int32(uint32(v)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ah)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	ai = int32(int64(x<<(uint(c)%32)) | int64(int32(uint32(w)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(ai)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	aj = int32(int64(y<<(uint(c)%32)) | int64(int32(uint32(x)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(aj)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	ak = int32(int64(z<<(uint(c)%32)) | int64(int32(uint32(y)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(ak)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	al = int32(int64(A<<(uint(c)%32)) | int64(int32(uint32(z)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(al)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	am = int32(int64(B<<(uint(c)%32)) | int64(int32(uint32(A)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(am)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	an = int32(int64(C<<(uint(c)%32)) | int64(int32(uint32(B)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(an)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	ao = int32(int64(D<<(uint(c)%32)) | int64(int32(uint32(C)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(ao)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ap = int32(int64(E<<(uint(c)%32)) | int64(int32(uint32(D)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(ap)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	aq = int32(int64(F<<(uint(c)%32)) | int64(int32(uint32(E)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aq)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ar = int32(int64(G<<(uint(c)%32)) | int64(int32(uint32(F)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ar)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	as = int32(int64(H<<(uint(c)%32)) | int64(int32(uint32(G)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	au = int32(int64(at<<(uint(c)%32)) | int64(int32(uint32(H)>>(uint(f)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+135)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ax = av | int32(uint32(aw)>>(uint(8-c)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+135)) = uint8(ax)
	I = i
	goto b
c:
	base.MemoryCopy(m, h+16, l1, l2)
	goto d
e:
	m.StepsLeft = g
	return 0
}
func Fn9068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	a := m.M
	var F, g, j, k, G, l, n, e, o, p, H, I, q, r, s, t int32
	var u, v int32
	var J, K, h, i, L, w, d, N, f, O, b, P, x, Q, R, y int64
	var S, z, T, A, U, B, V, C, W, D, X, E, Y, Z, aa, ab int64
	var ac, ad, ae, af int64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	g = l2
	j = l3
	k = F
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
		l = G ^ k&255
		n = l1 + l&15<<4
		J = *(*int64)(unsafe.Add(a, uint32(n)+8))
		K = *(*int64)(unsafe.Add(a, uint32(n)))
		h = K
		i = J
		e = 14
		o = l
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			p = l1 + o&-16
			L = *(*int64)(unsafe.Add(a, uint32(p)))
			w = 4
			d = L ^ int64(uint64(h)>>(uint(w)%64))
			N = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i)&15<<2)+uint32(_consts[146]))))
			f = d ^ N<<32
			O = *(*int64)(unsafe.Add(a, uint32(p)+8))
			b = O ^ (h<<60 | int64(uint64(i)>>(uint(w)%64)))
			if e != -1 {
				H = int32(*(*uint8)(unsafe.Add(a, uint32(g+e))))
				I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
				q = H ^ I
				r = 15
				s = l1 + q&r<<4
				P = *(*int64)(unsafe.Add(a, uint32(s)+8))
				x = 4
				Q = *(*int64)(unsafe.Add(a, uint32(s)))
				R = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b)&r<<2)+uint32(_consts[146]))))
				h = Q ^ int64(uint64(f)>>(uint(x)%64)) ^ R<<32
				i = P ^ (d<<60 | int64(uint64(b)>>(uint(x)%64)))
				e = e - 1
				o = q
				continue
			}
			break
			break
		}
		*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(d)
		t = base.I32_wrap_i64(b)
		*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(t)
		y = 8
		S = int64(uint64(b) >> (uint(y) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(S)
		z = 16
		T = int64(uint64(b) >> (uint(z) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(T)
		A = 24
		U = int64(uint64(b) >> (uint(A) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(U)
		B = 32
		V = int64(uint64(b) >> (uint(B) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(V)
		C = 40
		W = int64(uint64(b) >> (uint(C) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(W)
		D = 48
		X = int64(uint64(b) >> (uint(D) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(X)
		E = 56
		Y = int64(uint64(b) >> (uint(E) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Y)
		Z = int64(uint64(d) >> (uint(y) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(Z)
		aa = int64(uint64(d) >> (uint(z) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(aa)
		ab = int64(uint64(d) >> (uint(A) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ab)
		ac = int64(uint64(f) >> (uint(B) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(ac)
		ad = int64(uint64(f) >> (uint(C) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(ad)
		ae = int64(uint64(f) >> (uint(D) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ae)
		af = int64(uint64(f) >> (uint(E) % 64))
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
		u = 16
		v = j - u
		if v != 0 {
			g = g + u
			j = v
			k = t
			continue
		}
		break
		break
	}
	m.StepsLeft = c
	return
}
func Fn9477(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, c, n, o, p, q, F, e, r, i, s, t, f, u, g, h int32
	var v, w, x, j, y, z, k, l, A, B, C, D, G, H int32
	var d, I, J, K, L, N int64
	E = m.G0
	c = E + -64
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = -1
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	n = l1 + 96
	o = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	q = 128 - p
	if q != 0 {
		goto c
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	m.StepsLeft = b - 1
	Fn9476(m, l1, n, F)
	a = m.M
	b = m.StepsLeft
	if o&7 != 0 {
		goto e
	}
	e = l0
f:
	r = o + 7
	i = int32(uint32(r) >> 3)
	if i == 0 {
		goto a
	}
	s = i & 3
	t = 0
	if 32 <= uint32(r) {
		goto g
	}
	y = t
h:
	z = y << 3
	k = e + z
	l = l1 + z
	A = s
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(k))) = N
	B = 8
	C = A - 1
	if C != 0 {
		k = k + B
		l = l + B
		A = C
		goto i
	}
a:
	if l0 != e {
		goto j
	}
k:
	m.StepsLeft = b - 1
	Fn6408(m, l1, 232)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	m.G0 = c - -64
	m.StepsLeft = b
	return 1
c:
	base.MemoryFill(m, n+p, int32(0), q)
	goto d
e:
	e = c
	goto f
g:
	f = 0
	u = t
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = f + e
	h = l1 + f
	I = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g))) = I
	v = 8
	J = *(*int64)(unsafe.Add(a, uint32(h+v)))
	*(*int64)(unsafe.Add(a, uint32(g+v))) = J
	w = 16
	K = *(*int64)(unsafe.Add(a, uint32(h+w)))
	*(*int64)(unsafe.Add(a, uint32(g+w))) = K
	x = 24
	L = *(*int64)(unsafe.Add(a, uint32(h+x)))
	*(*int64)(unsafe.Add(a, uint32(g+x))) = L
	j = u + 4
	if i&536870908 != j {
		f = f + 32
		u = j
		goto l
	}
	if s == 0 {
		goto a
	}
	y = j
	goto h
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	if D != 0 {
		goto m
	}
n:
	m.StepsLeft = b - 1
	Fn6408(m, e, 64)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto k
m:
	base.MemoryCopy(m, l0, e, D)
	goto n
b:
	m.StepsLeft = b
	return 0
}
func Fn9634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, o, f, j, p, h, q, r, s, t, u, e, v, w, k, x int32
	var g, y, z, l, A, B, C, n, D, E, F, G, H, I, J, i int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var c int32
	d = 0
	o = m.G0
	f = o + -64
	m.G0 = f
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	if j == d {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(j)+4))
	h = p
e:
	if l3 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, uint32(l3)))
	if q == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	r = Fn9635(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	t = Fn6736(m, l3, l0+60, l0 - -64, 32768)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		c = d
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if e == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	if l2 == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch E - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	F = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	G = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	H = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	i = Fn8576(m, e)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i <= 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	L = Fn9636(m, h, e, J, I, g, H, f, i)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	O = Fn9637(m, e, f, i, G, F, l1, l2)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, f, 64)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = O
b:
	m.G0 = f - -64
	m.StepsLeft = a
	return c
d:
	h = 0
	goto e
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640188)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 129, k, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = d
	goto b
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
	Fn11733(m, 8993003, 0, 8640188)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 128, l, l)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = d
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
	Fn11733(m, 8993003, 0, 8640188)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 105, n, n)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = d
	goto b
j:
	W = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	X = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	m.StepsLeft = a - 1
	Z = Fn9637(m, e, g, W, X, Y, l1, l2)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
	goto b
i:
	R = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	S = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	U = Fn9636(m, h, e, R, S, g, T, l1, l2)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = U
	goto b
}
func Fn9642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, r, g, s, t, d, u, v, o, w, x, p, y, i, z, A int32
	var B, C, D, j, E, q, e, F, k, l, G, H, h, I, J, K int32
	var L, N, O, P, n, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, c int32
	f = 0
	r = m.G0
	g = r - 128
	m.G0 = g
	m.StepsLeft = a - 1
	s = Fn9643(m, l0, l3)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = f
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if d == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch x - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = f
	}
b:
	m.G0 = g + 128
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8640352)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 129, o, o)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = f
	goto b
f:
	V = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	W = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	X = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	Z = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	aa = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	ac = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	m.StepsLeft = a - 1
	ad = Fn9644(m, d, V, W, X, Y, Z, aa, ab, ac, l1, l2)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = ad
	goto b
e:
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	if p == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(b, uint32(p)+4))
	i = y
h:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	B = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	D = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	E = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	e = Fn8576(m, d)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e <= 0 {
		c = f
		goto b
	}
	if j != 0 {
		goto i
	}
	k = e
j:
	if j != 0 {
		goto k
	}
	l = 10848064
l:
	if q == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	h = Fn8429(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	J = Fn8436(m, h, d, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		goto c
	}
	m.StepsLeft = a - 1
	L = Fn8439(m, h, g, 0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 < L {
		goto n
	}
c:
	m.StepsLeft = a - 1
	Fn8430(m, h)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = f
	goto b
g:
	i = 0
	goto h
i:
	k = D
	goto j
k:
	l = j
	goto l
m:
	m.StepsLeft = a - 1
	G = Fn9636(m, i, d, 10848064, e, l, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = G
	goto b
n:
	m.StepsLeft = a - 1
	Fn8430(m, h)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = g - -64
	m.StepsLeft = a - 1
	Q = Fn9644(m, d, q, E, C, B, A, z, g, e, n, e)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		c = f
		goto b
	}
	m.StepsLeft = a - 1
	S = Fn9636(m, i, d, n, e, l, k, l1, l2)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6408(m, n, e)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = S
	goto b
}
func Fn9995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, d, o, p, q, e, r, s, c, t, u, v, f, w int32
	var g, h, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, i, Z, aa int32
	var j int32
	if l0 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	d = Fn7354(m, k, l, 0, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if s&3 == 0 {
		i = d
		goto h
	}
	m.StepsLeft = b - 1
	c = Fn7356(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x&-2 == 2 {
		goto c
	}
	m.StepsLeft = b - 1
	y = Fn9965(m, d, c, g, h)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto f
	}
c:
	m.StepsLeft = b - 1
	Fn7355(m, d)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	i = 0
h:
	j = i
j:
	m.StepsLeft = b
	return j
b:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	aa = Z | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aa)
	j = d
	goto j
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8586732)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 524304, e, e)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
i:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8586732)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 524304, f, f)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch E {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
		goto b
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+72))
	m.StepsLeft = b - 1
	C = Fn8517(m, A, c, B, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C <= 0 {
		goto c
	}
	goto f
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	W = Fn7323(m, U, d+9, c, V)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto b
	}
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	S = Fn8350(m, Q, d+9, c, R)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	goto b
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	L = K & 252
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	O = N | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+55)) = uint8(O)
	m.StepsLeft = b - 1
	Fn7353(m, d+9, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = F & 248
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	I = H&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(I)
	m.StepsLeft = b - 1
	Fn7325(m, d+9, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10022(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var r, O, b, P, j, k, s, t, d, Q, l, e, u, v, w, x int32
	var f, n, g, y, h, i, z, A, B, o, C, D, E, F, G, p int32
	var H, I, J, q, K, L, N int32
	r = 0
	O = m.G0
	b = O - 16
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = P
	k = r
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(j) < 10 {
		N = r
		goto b
	}
	s = 10
	t = j - s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + s
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = 524288
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 1048575
	w = u & v
	x = e - w
	f = 31
	n = x >> (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	g = -1
	y = n ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	h = l0 + k
	i = 8904705
	*(*int32)(unsafe.Add(a, uint32(h))) = y&x | n&(i-w)
	z = 12
	A = l<<(uint(z)%32)&1044480 | int32(uint32(u)>>20)
	B = e - A
	o = B >> (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	C = o ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = 4
	*(*int32)(unsafe.Add(a, uint32(h+D))) = C&B | o&(i-A)
	E = 8
	F = int32(uint32(l)>>(uint(E)%32)) & v
	G = e - F
	p = G >> (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	H = p ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h+E))) = H&G | p&(i-F)
	I = Q<<(uint(D)%32) | int32(uint32(l)>>28)
	J = e - I
	q = J >> (uint(f) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	K = q ^ g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(h+z))) = K&J | q&(i-I)
	L = k + 16
	if L != 1024 {
		j = t
		k = L
		goto a
	}
	N = 1
b:
	m.StepsLeft = c
	return N
}
func Fn10023(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var r, K, b, L, k, d, s, t, e, N, l, f, u, v, w, x int32
	var g, n, h, y, i, j, z, A, o, B, C, D, E, p, F, G int32
	var H, q, I, J int32
	r = 0
	K = m.G0
	b = K - 16
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = L
	d = r
a:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(k) < 9 {
		J = r
		goto b
	}
	s = 9
	t = k - s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = t
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + s
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = 131072
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = 262143
	w = u & v
	x = f - w
	g = 31
	n = x >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	h = -1
	y = n ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	i = l0 + d
	j = 8511489
	*(*int32)(unsafe.Add(a, uint32(i))) = y&x | n&(j-w)
	z = l<<14&245760 | int32(uint32(u)>>18)
	A = f - z
	o = A >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	B = o ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = 4
	*(*int32)(unsafe.Add(a, uint32(i+C))) = B&A | o&(j-z)
	D = int32(uint32(l)>>(uint(C)%32)) & v
	E = f - D
	p = E >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	F = p ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(i+8))) = F&E | p&(j-D)
	G = N<<10 | int32(uint32(l)>>22)
	H = f - G
	q = H >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	I = q ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i+12))) = I&H | q&(j-G)
	if uint32(d) < 1008 {
		k = t
		d = d + 16
		goto a
	}
	J = 1
b:
	m.StepsLeft = c
	return J
}
func Fn10086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, u, c, v, w, x, h, y, z, A, B, i, C, j, D, k int32
	var l, E, F, G, H, I, J, K, n, e, d, o, L, N, p, O int32
	var P, q, r, s, Q, R, S, T, U, V, W, X, Y, t, Z, aa int32
	var f int32
	var ab int64
	g = 0
	if l0 == g {
		f = g
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	c = Fn11737(m, 36, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = u
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if z&3 != 0 {
		goto e
	}
f:
	f = c
b:
	m.StepsLeft = a
	return f
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8586775)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 524345, h, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
e:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if A == 0 {
		goto g
	}
	n = 16
	e = c + n
	d = l0 + n
	o = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if o != 0 {
		goto h
	}
	p = 0
i:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = p
	O = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = O
	P = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(e))) = P
	q = 1
j:
	if q == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn8873(m, d)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = ab
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 0
	goto f
g:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, i, 8586775)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 158, j, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(c)+4))
	l = 1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = k - l
	if l < k {
		f = i
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+8))
	F = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6426(m, E, F, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn11740(m, H, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8873(m, c+16)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
h:
	m.StepsLeft = a - 1
	L = Fn8534(m, o)
	b = m.M
	a = m.StepsLeft
	if L != 0 {
		N = *(*int32)(unsafe.Add(b, uint32(d)+4))
		p = N
		goto i
	}
	q = 0
	goto j
k:
	r = *(*int32)(unsafe.Add(b, uint32(c)+4))
	s = 1
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = r - s
	if r <= s {
		goto l
	}
c:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8586775)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 786691, t, t)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
l:
	Q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	R = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn6426(m, Q, R, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn11740(m, T, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8873(m, e)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11740(m, c, 8993003, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var L, c, d, f, q, N, O, P, r, e, g, h, s, t, Q, i int32
	var j, u, v, w, R, x, y, k, z, A, B, C, l, D, E, S int32
	var F, n, G, H, T, I, o, J, p, K, U int32
	var V, W, X, Y int64
	L = m.G0
	c = L - 48
	m.G0 = c
	V = *(*int64)(unsafe.Add(b, uint32(l3)+24))
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l3)+16))
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(c))) = Y
	d = l0
	f = l4
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	N = q + 1
	*(*uint8)(unsafe.Add(b, uint32(l2))) = uint8(N)
	*(*uint8)(unsafe.Add(b, uint32(c)+32)) = uint8(q)
	m.StepsLeft = a - 1
	O = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, c, l5, l6)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		goto c
	}
	r = 10849376
	e = 128
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = r
	h = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = g + 2
	t = h + e<<1
	Q = int32(*(*uint16)(unsafe.Add(b, uint32(g)+2)))
	i = t
	j = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = d + i
	v = d + j
	w = int32(*(*uint16)(unsafe.Add(b, uint32(v))))
	R = int32(*(*uint16)(unsafe.Add(b, uint32(u))))
	x = R * Q
	y = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(x)*5039)>>24))*62207 + x
	k = base.I32_extend16_s(y - 3329)
	z = 0
	if z < k {
		goto g
	}
	A = z
h:
	B = k>>15&y | A
	C = w - B
	l = base.I32_extend16_s(C)
	D = 0
	if D < l {
		goto i
	}
	E = D
j:
	S = int32(uint32(l)>>15)&(C+3329) | E
	*(*uint16)(unsafe.Add(b, uint32(u))) = uint16(S)
	F = B + w
	n = base.I32_extend16_s(F - 3329)
	G = 0
	if G < n {
		goto k
	}
	H = G
l:
	T = int32(uint32(n)>>15)&F | H
	*(*uint16)(unsafe.Add(b, uint32(v))) = uint16(T)
	I = 2
	o = i + I
	J = j + I
	if uint32(d+J) < uint32(d+t) {
		i = o
		j = J
		goto f
	}
	if o-2 < 510 {
		g = s
		h = o
		goto e
	}
	if 3 < uint32(e) {
		r = s
		e = int32(uint32(e) >> 1)
		goto d
	}
	p = 1
	if p < f {
		d = d + 512
		f = f - p
		goto a
	}
	K = p
m:
	m.StepsLeft = a - 1
	Fn6408(m, c, 33)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.G0 = c + 48
		m.StepsLeft = a
		return K
	}
b:
	m.StepsLeft = a
	return 0
c:
	K = 0
	goto m
g:
	A = k
	goto h
i:
	E = l
	goto j
k:
	H = n
	goto l
}
func Fn10139(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, w, x, b, y, n, e, o, z, p, A, B, f, C, D, E int32
	var F, G, d, H, I, g, q, r, s, t, J, K, L, h, N, O int32
	var i, P, Q, j, R, S, k, T, U, u int32
	var l int64
	v = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if w == 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	b = Fn6298(m, l0, 124)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == n {
		goto c
	}
	if l1&1 != 0 {
		goto g
	}
	o = l1
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if z != 0 {
		goto i
	}
	p = l1 & -2
j:
	switch p&3 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto d
	default:
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if N == 0 {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if P == 0 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if R == 0 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if T == 0 {
		goto s
	}
t:
	u = b
u:
	m.StepsLeft = c
	return u
a:
	u = 0
	goto u
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x != 0 {
		goto a
	}
	goto f
b:
	m.StepsLeft = c
	return 0
d:
	m.StepsLeft = c - 1
	Fn11740(m, b, 8993003, 0)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.StepsLeft = c - 1
	d = Fn6298(m, e, G)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if d != 0 {
		goto v
	}
w:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if J != 0 {
		goto x
	}
y:
	if d != 0 {
		goto c
	}
	goto d
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.StepsLeft = c - 1
	f = Fn6298(m, e, B)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if f == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 56
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + E<<9
	goto c
g:
	o = l1 & -3
	goto h
i:
	p = o
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 56
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(I)+40))
	q = 9
	r = g << (uint(q) % 32)
	s = d + r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	t = s + g*g<<(uint(q)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + r
	goto w
x:
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 32
	goto y
m:
	O = *(*int32)(unsafe.Add(a, uint32(h)+68))
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = O + 1
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = Q + 1
	goto p
q:
	S = *(*int32)(unsafe.Add(a, uint32(j)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = S + 1
	goto r
s:
	U = *(*int32)(unsafe.Add(a, uint32(k)+68))
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = U + 1
	goto t
}
func Fn10496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, w, e, f, x, y, n, z, h, A, B, o, C, g, p, D int32
	var E, F, G, H, q, I, J, r, K, L, N, s, O, i, j, k int32
	var l, t, P, Q, R, S, T, U, u, V, v, W, c int32
	d = 0
	w = m.G0
	e = w + -64
	m.G0 = e
	f = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if l1 == d {
		goto d
	}
	if uint32(l3) <= 113 {
		goto e
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)+68))
	if h == 0 {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+272)))
	p = g & 2
	if g&8 != 0 {
		goto g
	}
	if p == 0 {
		i = g
		j = l4
		k = l5
		l = h
		goto c
	}
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8579257)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 243, s, s)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = d
b:
	m.G0 = e - -64
	m.StepsLeft = a
	return c
d:
	*(*int32)(unsafe.Add(b, uint32(l2))) = 114
	c = 1
	goto b
e:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8579257)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 106, n, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		c = d
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, 0, 8579257)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 221, o, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = d
	goto b
c:
	t = 1
	P = *(*int32)(unsafe.Add(b, uint32(l0)))
	Q = *(*int32)(unsafe.Add(b, uint32(l0)+528))
	R = *(*int32)(unsafe.Add(b, uint32(f)+4))
	m.StepsLeft = a - 1
	S = Fn8348(m, P, l1, j, k, f+9, l, l0+273, Q, int32(uint32(i)>>3)&t, R)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 114
	c = t
	goto b
g:
	if p == 0 {
		goto i
	}
	q = 64
	if l5 == q {
		i = g
		j = l4
		k = q
		l = h
		goto c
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
	Fn11733(m, 8993003, 0, 8579257)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 166, r, r)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = d
	goto b
i:
	D = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	E = Fn10497(m, D, l4, l5, e)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		c = d
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+272)))
	H = *(*int32)(unsafe.Add(b, uint32(f)+68))
	i = G
	j = e
	k = 64
	l = H
	goto c
h:
	m.StepsLeft = a - 1
	Fn11732(m)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = 0
	m.StepsLeft = a - 1
	Fn11733(m, 8993003, u, 8579257)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	m.StepsLeft = a - 1
	Fn11734(m, 57, 175, v, v)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = u
	goto b
}
func Fn10679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, Z, aa, ab, d, ac, ad, C, ae, D, af, ag, E, ah, c, ai int32
	var aj, k, ak, f, al, am, an, ao, ap, aq, ar, as, at, au, av, F int32
	var G, aw, H, l, ax, g, n, h, o, I, p, J, ay, az, q, r int32
	var K, s, aA, aB, t, aC, aD, L, N, aE, aF, O, aG, P, aH, Q int32
	var aI, R, u, aJ, i, v, j, w, S, x, T, aK, aL, y, z, U int32
	var A, aM, aN, B, aO, aP, V, W, aQ, e, aR, aS, X, aT int32
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y != 0 {
		e = -2
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	m.StepsLeft = b - 1
	ab = Fn6495(m, aa)
	a = m.M
	b = m.StepsLeft
	d = base.I32_div_s(ab+7, int32(8))
	if l1 == 0 {
		goto k
	}
	if l2 == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(d) <= uint32(af) {
		goto d
	}
l:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8648441)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	X = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 217, X, X)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return e
k:
	if d == 0 {
		goto m
	}
	D = 0
	if l2|l4 == D {
		e = D
		goto b
	}
	if l2 != 0 {
		goto n
	}
o:
	if l4 == 0 {
		e = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	m.StepsLeft = b
	return 1
m:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8648441)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 158, C, C)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	goto o
d:
	if l4 == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	if !(uint32(d) <= uint32(ag)) {
		goto l
	}
p:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	c = Fn6429(m, ah)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if c != 0 {
		goto q
	}
r:
	e = 0
	goto b
q:
	m.StepsLeft = b - 1
	Fn6432(m, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6434(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)+20))
	m.StepsLeft = b - 1
	an = Fn6501(m, k, am)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ap = Fn6478(m, k, 3)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ar = Fn6908(m, f, k, c)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	at = Fn6477(m, f, 2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto c
	}
	if d < 0 {
		goto s
	}
	m.StepsLeft = b - 1
	av = Fn6509(m, f, l3, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	F = av
t:
	if c != 0 {
		goto u
	}
e:
	m.StepsLeft = b - 1
	Fn6431(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if d != F {
		e = 0
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	O = Fn7850(m, d, l3, l1, aF, 3)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	P = 0
	if base.B2i32(P < O)&base.B2i32(O == d) == P {
		goto v
	}
	if l2 != 0 {
		goto w
	}
x:
	if l4 == 0 {
		e = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	m.StepsLeft = b
	return 1
c:
	if c != 0 {
		goto y
	}
f:
	m.StepsLeft = b - 1
	Fn6431(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto r
s:
	F = -1
	goto t
u:
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if G != 0 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	l = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = *(*int32)(unsafe.Add(a, uint32(ax+H<<2)))
	if uint32(l) <= uint32(g) {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = l - g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n - h
	o = 1
	I = (n - o) & 15
	if h&o == 0 {
		q = h
		r = I
		goto h
	}
	p = 1
	J = h - p
	if n&15 != p {
		q = J
		r = I - p
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	q = J
	r = 15
h:
	if l == g+o {
		goto g
	}
	K = q
	s = r
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 0 {
		goto B
	}
	t = s - 1
C:
	if t != 0 {
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	L = 15
E:
	N = K - 2
	if N != 0 {
		K = N
		s = L
		goto A
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G - 1
	goto e
B:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB
	t = 15
	goto C
D:
	L = t - 1
	goto E
v:
	m.StepsLeft = b - 1
	Fn6408(m, l3, d)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	goto x
y:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Q != 0 {
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	R = aI - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	u = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = *(*int32)(unsafe.Add(a, uint32(aJ+R<<2)))
	if uint32(u) <= uint32(i) {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = u - i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v - j
	w = 1
	S = (v - w) & 15
	if j&w == 0 {
		y = j
		z = S
		goto j
	}
	x = 1
	T = j - x
	if v&15 != x {
		y = T
		z = S - x
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL
	y = T
	z = 15
j:
	if u == i+w {
		goto i
	}
	U = y
	A = z
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 0 {
		goto H
	}
	B = A - 1
I:
	if B != 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP
	V = 15
K:
	W = U - 2
	if W != 0 {
		U = W
		A = V
		goto G
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Q - 1
	goto f
H:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	B = 15
	goto I
J:
	V = B - 1
	goto K
}
func Fn10681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bW, bX, bY, bZ, U, b0, b1, at, b2, b3, b4, au, b5, b6, b7, b8 int32
	var av, b9, ca, aw, c, cb, f, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, ax, cm, d, v, w, cn, co, i, j, g, V, W, ay, az, n int32
	var o, aA, aB, X, aC, aD, Y, aE, aF, aG, aH, aI, Z, cp, aJ, aK int32
	var aa, aL, ab, aM, aN, aO, aP, aQ, x, aR, cq, y, aS, aT, ac, ad int32
	var z, aU, aV, cr, A, aW, aX, cs, B, aY, aZ, a0, a1, p, a2, ct int32
	var C, a3, ae, af, D, a4, a5, cu, E, a6, a7, cv, F, a8, a9, ba int32
	var q, ag, G, bb, bc, cw, e, H, I, cx, cy, k, l, h, ah, ai int32
	var bd, be, r, s, bf, bg, aj, bh, bi, ak, bj, bk, bl, bm, bn, al int32
	var cz, bo, bp, am, bq, an, br, bs, bt, bu, bv, J, bw, cA, K, bx int32
	var by, ao, ap, L, bz, bA, cB, N, bB, bC, cC, O, bD, bE, bF, bG int32
	var t, bH, cD, P, bI, aq, ar, Q, bJ, bK, cE, R, bL, bM, cF, S int32
	var bN, bO, bP, u, T, bQ, bR, bS, cG, cH, cI, cJ, bT, cK, cL, as int32
	var cM, bU, bV int32
	_ = cl
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bW != 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	m.StepsLeft = b - 1
	bZ = Fn6495(m, bY)
	a = m.M
	b = m.StepsLeft
	U = base.I32_div_s(bZ+7, int32(8))
	if l1 == 0 {
		goto k
	}
	if l4 != U {
		goto l
	}
	if l2 == 0 {
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l4) <= uint32(b6) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8528226)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	av = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 217, av, av)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
j:
	bV = -2
m:
	m.StepsLeft = b
	return bV
k:
	if U != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = U
		m.StepsLeft = b
		return 1
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8528226)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	at = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 158, at, at)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8528226)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	au = 0
	m.StepsLeft = b - 1
	Fn11734(m, 57, 142, au, au)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ca)+20))
	m.StepsLeft = b - 1
	c = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn6253(m, 1)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if base.B2i32(aw == 0)|base.B2i32(c == 0)|base.B2i32(f == 0) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	cd = Fn6506(m, l3, l4, c)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	cf = Fn6501(m, f, aw)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ch = Fn6478(m, f, 1)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto n
	}
d:
	m.StepsLeft = b - 1
	Fn6498(m, c)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6498(m, f)
	a = m.M
	b = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
n:
	cl = 13188376
	ax = 0
	if c == 0 {
		goto o
	}
	cm = m.G0
	d = cm - 16
	v = *(*int32)(unsafe.Add(a, _consts[147]))
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cn&4 == 0 {
		goto p
	}
q:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, _consts[148]))
	if i < j {
		goto r
	}
	g = j
s:
	if g <= 0 {
		x = ax
		goto t
	}
	V = w
	W = v
	ay = g
	az = ax
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(V)))
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	aA = n ^ o
	aB = 31
	X = (n - o ^ o | aA ^ n) >> (uint(aB) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	aC = -1
	aD = X ^ aC
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	Y = (o ^ (n ^ (o - n) | aA)) >> (uint(aB) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Y
	aE = Y ^ aC
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aE
	aF = 1
	aG = aE&(X|az&aD) | Y&aF
	aH = 4
	aI = ay - aF
	if aI != 0 {
		V = V + aH
		W = W + aH
		ay = aI
		az = aG
		goto u
	}
	x = aG
t:
	if i <= j {
		p = x
		goto f
	}
	aR = i - g
	if aR&1 != 0 {
		goto v
	}
	ac = x
	ad = g
w:
	if aR == 1 {
		p = ac
		goto f
	}
	z = w + ad<<2
	aU = i - ad
	aV = ac
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z)))
	if cr != 0 {
		goto y
	}
	A = -1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	aW = -1
	aX = A ^ aW
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	cs = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cs != 0 {
		goto A
	}
	B = aW
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	aY = B ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aY
	aZ = 1
	a0 = aY&aZ | B&(aX&aZ|aV&A)
	a1 = aU - 2
	if a1 != 0 {
		z = z + 8
		aU = a1
		aV = a0
		goto x
	}
	p = a0
f:
	if j <= i {
		q = p
		goto b
	}
	a2 = j - g
	if a2&1 != 0 {
		goto C
	}
	ae = g
	af = p
D:
	if a2 == 1 {
		q = af
		goto b
	}
	D = v + ae<<2
	a4 = j - ae
	a5 = af
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if cu != 0 {
		goto F
	}
	E = -1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	a6 = -1
	a7 = E ^ a6
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a7
	cv = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if cv != 0 {
		goto H
	}
	F = a6
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	a8 = F ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a8
	a9 = a8 | F&(a7|a5&E)
	ba = a4 - 2
	if ba != 0 {
		D = D + 8
		a4 = ba
		a5 = a9
		goto E
	}
	q = a9
b:
	ag = q
g:
	if ag <= 0 {
		goto J
	}
	G = 0
	if f != 0 {
		goto K
	}
	bb = G
L:
	if bb == 0 {
		goto M
	}
	cw = m.G0
	e = cw - 16
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cx&4 == 0 {
		goto N
	}
O:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if k < l {
		goto P
	}
	h = l
Q:
	if h <= 0 {
		J = G
		goto R
	}
	ah = I
	ai = H
	bd = h
	be = G
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(ah)))
	s = *(*int32)(unsafe.Add(a, uint32(ai)))
	bf = r ^ s
	bg = 31
	aj = (r - s ^ s | bf ^ r) >> (uint(bg) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	bh = -1
	bi = aj ^ bh
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bi
	ak = (s ^ (r ^ (s - r) | bf)) >> (uint(bg) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	bj = ak ^ bh
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bj
	bk = 1
	bl = bj&(aj|be&bi) | ak&bk
	bm = 4
	bn = bd - bk
	if bn != 0 {
		ah = ah + bm
		ai = ai + bm
		bd = bn
		be = bl
		goto S
	}
	J = bl
R:
	if k <= l {
		t = J
		goto h
	}
	bw = k - h
	if bw&1 != 0 {
		goto T
	}
	ao = J
	ap = h
U:
	if bw == 1 {
		t = ao
		goto h
	}
	L = I + ap<<2
	bz = k - ap
	bA = ao
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	if cB != 0 {
		goto W
	}
	N = -1
X:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	bB = -1
	bC = N ^ bB
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bC
	cC = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if cC != 0 {
		goto Y
	}
	O = bB
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	bD = O ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bD
	bE = 1
	bF = bD&bE | O&(bC&bE|bA&N)
	bG = bz - 2
	if bG != 0 {
		L = L + 8
		bz = bG
		bA = bF
		goto V
	}
	t = bF
h:
	if l <= k {
		u = t
		goto c
	}
	bH = l - h
	if bH&1 != 0 {
		goto aa
	}
	aq = h
	ar = t
ab:
	if bH == 1 {
		u = ar
		goto c
	}
	Q = H + aq<<2
	bJ = l - aq
	bK = ar
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cE != 0 {
		goto ad
	}
	R = -1
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	bL = -1
	bM = R ^ bL
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bM
	cF = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if cF != 0 {
		goto af
	}
	S = bL
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	bN = S ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bN
	bO = bN | S&(bM|bK&R)
	bP = bJ - 2
	if bP != 0 {
		Q = Q + 8
		bJ = bP
		bK = bO
		goto ac
	}
	u = bO
c:
	T = u
i:
	if 0 <= T {
		goto ah
	}
	bQ = G
ai:
	bR = bQ
	bS = int32(uint32(T) >> 31)
aj:
	m.StepsLeft = b - 1
	Fn6498(m, c)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6498(m, f)
	a = m.M
	b = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if bS == 0 {
		goto ak
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	as = Fn7852(m, l4, l3, l1, cL, 3)
	a = m.M
	b = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bU = 0
	if base.B2i32(l2 == 0)|base.B2i32(as <= bU) == bU {
		goto al
	}
am:
	bV = base.B2i32(0 < as)
	goto m
o:
	ag = 0 - base.B2i32(c == 0)
	goto g
an:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, _consts[148]))
	aJ = Z - cp
	if aJ != 0 {
		q = aJ
		goto b
	}
	aK = Z<<2 - 4
	aa = aK + v
	aL = Z + 1
	ab = w + aK
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = aL - 1
	if aM <= 0 {
		goto ap
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	aP = 4
	if aO == aN {
		aa = aa - aP
		aL = aM
		ab = ab - aP
		goto ao
	}
	if uint32(aN) < uint32(aO) {
		goto aq
	}
	aQ = -1
ar:
	q = aQ
	goto b
p:
	co = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if co&4 == 0 {
		goto an
	}
	goto q
r:
	g = i
	goto s
ap:
	ag = 0
	goto g
aq:
	aQ = 1
	goto ar
v:
	cq = *(*int32)(unsafe.Add(a, uint32(w+g<<2)))
	if cq != 0 {
		goto as
	}
	y = -1
at:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	aS = y ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS
	aT = 1
	ac = aS&aT | y&x
	ad = g + aT
	goto w
as:
	y = 0
	goto at
y:
	A = 0
	goto z
A:
	B = 0
	goto B
C:
	ct = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	if ct != 0 {
		goto au
	}
	C = -1
av:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	a3 = C ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a3
	ae = g + 1
	af = a3 | C&p
	goto D
au:
	C = 0
	goto av
F:
	E = 0
	goto G
H:
	F = 0
	goto I
J:
	bR = 111
	bS = 0
	goto aj
K:
	bb = c
	goto L
M:
	bc = 0
	T = base.B2i32(f == bc) - base.B2i32(c == bc)
	goto i
aw:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = al - cz
	if bo != 0 {
		u = bo
		goto c
	}
	bp = al<<2 - 4
	am = bp + H
	bq = al + 1
	an = I + bp
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = bq - 1
	if br <= 0 {
		goto ay
	}
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	bu = 4
	if bt == bs {
		am = am - bu
		bq = br
		an = an - bu
		goto ax
	}
	if uint32(bs) < uint32(bt) {
		goto az
	}
	bv = -1
aA:
	u = bv
	goto c
N:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if cy&4 == 0 {
		goto aw
	}
	goto O
P:
	h = k
	goto Q
ay:
	T = 0
	goto i
az:
	bv = 1
	goto aA
T:
	cA = *(*int32)(unsafe.Add(a, uint32(I+h<<2)))
	if cA != 0 {
		goto aB
	}
	K = -1
aC:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	bx = K ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bx
	by = 1
	ao = bx&by | K&J
	ap = h + by
	goto U
aB:
	K = 0
	goto aC
W:
	N = 0
	goto X
Y:
	O = 0
	goto Z
aa:
	cD = *(*int32)(unsafe.Add(a, uint32(H+h<<2)))
	if cD != 0 {
		goto aD
	}
	P = -1
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	bI = P ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bI
	aq = h + 1
	ar = bI | P&t
	goto ab
aD:
	P = 0
	goto aE
ad:
	R = 0
	goto ae
af:
	S = 0
	goto ag
ah:
	bQ = 132
	goto ai
ak:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8528226)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bT = 0
	m.StepsLeft = b - 1
	Fn11734(m, 4, bR, bT, bT)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
al:
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	goto am
}
func Fn11374(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var s, t, u, v, w, x, y, z, A, B, C, c, h, d, e, n int32
	var D, E, P, Q, R, f, o, g, S, i, j, p, q, F, G, H int32
	var I, J, r, K, k, l, T, U, L, V, N, W, O int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = 16
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = u
	w = s
	x = int32(uint32(u) >> (uint(t) % 32))
	y = l1 + 252
	z = int32(uint32(s) >> (uint(t) % 32))
	A = 3
	B = 5
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		C = 65535
		c = v & C
		h = w & C
		d = x
		e = y
		n = z
		D = B
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			E = 1
			P = *(*int32)(unsafe.Add(a, uint32(e-12)))
			Q = *(*int32)(unsafe.Add(a, uint32(e-4)))
			R = *(*int32)(unsafe.Add(a, uint32(e)))
			f = n<<11 | int32(uint32(n)>>5) - (R + ((c^d)&h ^ c))
			o = -1
			g = h<<13 | int32(uint32(h)>>3) - (Q + c&d + f&(d^o))
			S = *(*int32)(unsafe.Add(a, uint32(e-8)))
			i = d<<14 | int32(uint32(d)>>2) - (S + c&f + g&(c^o))
			j = 65535
			p = f & j
			q = c<<15 | int32(uint32(c)>>(uint(E)%32)) - (P + g&f + i&(p^o))
			F = q & j
			G = g & j
			H = i & j
			I = e - 16
			J = D - E
			if J != 0 {
				c = F
				h = G
				d = H
				e = I
				n = p
				D = J
				continue
			}
			break
			break
		}
		r = A - 1
		if r != 0 {
			if r == 2 {
				K = 6
			} else {
				K = 5
			}
			k = 63
			l = 2
			T = *(*int32)(unsafe.Add(a, uint32(l1+i&k<<(uint(l)%32))))
			U = *(*int32)(unsafe.Add(a, uint32(l1+q&k<<(uint(l)%32))))
			L = 65535
			V = *(*int32)(unsafe.Add(a, uint32(l1+g&k<<(uint(l)%32))))
			N = f - V
			W = *(*int32)(unsafe.Add(a, uint32(l1+N&k<<(uint(l)%32))))
			v = q - W
			w = g - T
			x = (i - U) & L
			y = I
			z = N & L
			A = r
			B = K
			continue
		}
		break
		break
	}
	O = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G | p<<(uint(O)%32)
	*(*int32)(unsafe.Add(a, uint32(l0))) = F | H<<(uint(O)%32)
	m.StepsLeft = b
	return
}
func Fn11760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, v, V, w, W, x, X, Y, y, Z, aa, ab, ac, ad, ae int32
	var af, ag, h, ah, ai, aj, z, ak, A, al, am, an, e, ao, o, d int32
	var ap, i, aq, ar, as, at, B, au, av, aw, ax, ay, C, az, D, aA int32
	var aB, aC, aD, E, aE, aF, aG, aH, F, aI, G, j, g, H, k, I int32
	var l, aJ, n, aK, J, aL, aM, K, aN, aO, L, aP, aQ, p, q, r int32
	var N, s, t, O, P, aR, aS, Q, u, R, S, T, f int32
	U = m.G0
	c = U - 80
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	y = c + 4
	if y != 0 {
		goto g
	}
h:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c != 0 {
		goto i
	}
j:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	ad = Fn6568(m, ac)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 162 {
		goto k
	}
	m.StepsLeft = b - 1
	aw = Fn11759(m, l0, l1, l2, c+16, c+12, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	C = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, C, 8764762)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	D = 0
	m.StepsLeft = b - 1
	Fn11734(m, 35, 109, D, D)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = C
c:
	m.G0 = c + 80
	m.StepsLeft = b
	return f
f:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, w, 8764762)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = 0
	m.StepsLeft = b - 1
	Fn11734(m, 35, 108, x, x)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		f = w
		goto c
	}
a:
	m.StepsLeft = b
	return 0
g:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Z
	goto h
i:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	goto j
e:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	E = c + 8
	if E != 0 {
		goto l
	}
m:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aG != aH {
		f = 0
		goto c
	}
	F = c + 16
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = 0
	if j == g {
		goto n
	}
	H = j & 3
	if 4 <= uint32(j) {
		goto o
	}
	r = g
	N = g
p:
	s = F + r
	t = G + r
	O = N
	P = H
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Q = aR ^ aS | O
	u = 1
	R = P - u
	if R != 0 {
		s = s + u
		t = t + u
		O = Q
		P = R
		goto q
	}
	S = Q
r:
	T = S & 255
s:
	f = base.B2i32(T == 0)
	goto c
t:
	m.StepsLeft = b - 1
	Fn7075(m, h)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto e
k:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	m.StepsLeft = b - 1
	h = Fn6656(m, 13229968, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if h == 0 {
		goto u
	}
	A = c + 8
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A != 0 {
		goto v
	}
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	e = Fn6568(m, an)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	o = 0
	if e <= 987 {
		goto x
	}
	switch e - 1102 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
	}
	switch e - 988 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	switch e - 1193 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		i = o
	}
d:
	m.StepsLeft = b - 1
	aq = Fn11759(m, l0, l1, l2, c+16, c+12, i)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8764762)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	B = 0
	m.StepsLeft = b - 1
	Fn11734(m, 35, 109, B, B)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7075(m, h)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = 0
	goto c
u:
	m.StepsLeft = b - 1
	Fn11732(m)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn11733(m, 8993003, 0, 8764762)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	z = 0
	m.StepsLeft = b - 1
	Fn11734(m, 35, 524556, z, z)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = 0
	goto c
v:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(A))) = am
	goto w
b:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	i = ap
	goto d
F:
	d = 10819440
	goto b
E:
	d = 10819432
	goto b
B:
	d = 10819424
	goto b
A:
	d = 10819416
	goto b
z:
	d = 10819408
	goto b
y:
	d = 10819400
	goto b
D:
	d = 10819392
	goto b
C:
	d = 10819384
	goto b
G:
	d = 10819376
	goto b
H:
	d = 10819368
	goto b
I:
	d = 10819360
	goto b
J:
	d = 10819352
	goto b
K:
	d = 10819344
	goto b
L:
	d = 10819336
	goto b
x:
	switch e - 797 {
	case 0:
		goto L
	case 1:
		goto K
	case 2:
		goto J
	case 3:
		goto I
	case 4:
		goto H
	case 5, 6, 7, 8, 9, 10, 11, 12:
		i = o
		goto d
	case 13:
		goto G
	default:
	}
	if e != 163 {
		i = o
		goto d
	}
	d = 10819328
	goto b
l:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(E))) = aE
	goto m
n:
	T = 0
	goto s
o:
	k = g
	I = g
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = F + k
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = G + k
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	J = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l+J))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(n+J))))
	K = 2
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l+K))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n+K))))
	L = 3
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l+L))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n+L))))
	p = I | (aJ ^ aK) | (aL ^ aM) | (aN ^ aO) | (aP ^ aQ)
	q = k + 4
	if j&-4 != q {
		k = q
		I = p
		goto M
	}
	if H == 0 {
		S = p
		goto r
	}
	r = q
	N = p
	goto p
}
func Fn11995(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, z, c, i, j, A, f, B, C, k, l, D, e, n, g, o int32
	var p, q, E, r, s, t, u, v, w, x, F, G, d, y, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	h = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto e
	}
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 6 {
		goto f
	}
	k = 1
	m.StepsLeft = b - 1
	l = Fn690(m, f, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto d
	}
	r = f
	s = k
	t = 4
g:
	u = 9
	v = t
	w = r
	x = s
h:
	m.StepsLeft = b - 1
	Fn673(m, u, x, 0, v, w)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y == 0 {
		goto i
	}
	if 257 <= uint32(y) {
		goto j
	}
	if d != 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, _consts[150]))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn795(m, S, T, 8605436, 3, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[150]))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn791(m, V, W, 8391299, 8)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
l:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	d = G
	goto c
e:
	j = 1
	m.StepsLeft = b - 1
	Fn672(m, j, 2)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		u = j
		v = 0
		w = h
		x = h
		goto h
	}
a:
	m.StepsLeft = b
	return
d:
	n = 0
	if i == 1 {
		d = n
		goto c
	}
	g = l0 - -64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if o == 6 {
		goto l
	}
	if o == 1 {
		d = n
		goto c
	}
	p = 2
	m.StepsLeft = b - 1
	q = Fn690(m, g, p)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto c
	}
	r = g
	s = p
	t = 5
	goto g
f:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	e = C
	goto d
i:
	m.StepsLeft = b - 1
	Fn685(m, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = 256
	m.StepsLeft = b - 1
	Fn680(m, 1, 8491914, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 129 <= uint32(J) {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, _consts[150]))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn795(m, L, N, 8605436, 3, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[150]))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn795(m, P, Q, 8391299, 8, d)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 128
	m.StepsLeft = b - 1
	Fn680(m, 2, 8491914, c+16)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12001(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, g, k, l, n, o, c, p, q, r, s, d, t, u int32
	var v, w, e, x, y, z, A, f, B, C, D, E int32
	_ = l
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if g == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	switch o - 769 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn671(m)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	l = Fn507(m, k, 8718682, 0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	f = Fn4989(m)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	D = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	E = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(f)+19)) = E
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	e = Fn4989(m)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	A = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(e)+19)) = A
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	d = Fn4989(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	v = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	w = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(d)+19)) = w
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	c = Fn4989(m)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	r = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	s = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(c)+19)) = s
	m.StepsLeft = b
	return
}
func Fn12027(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var z, c, A, B, C, D, i, E, u, F, j, d, e, k, v, w int32
	var G, l, H, n, I, J, o, K, L, N, p, O, P, q, Q, f int32
	var R, S, T, U, V, x, W, g, h, X, y, Y, Z, r, aa, s int32
	var t, ab, ac, ad int32
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(c))) = c + 24
	m.StepsLeft = a - 1
	B = Fn710(m, A, 8515951, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	D = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	i = Fn5014(m, D+1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+28))
	F = *(*int32)(unsafe.Add(b, uint32(c)+24))
	j = F
	d = i
	e = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	switch k - 10 {
	case 0, 3:
		goto g
	case 1, 2:
		goto h
	default:
	}
	if k == 0 {
		goto i
	}
h:
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(k)
	v = d + 1
	w = e
j:
	j = j + 1
	d = v
	e = w
	goto f
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn6340(m, s)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8226(m, t)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4966(m, i)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
k:
	if u == e {
		goto l
	}
	m.StepsLeft = a - 1
	n = Fn11982(m, i, u-e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if n == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(b, uint32(n)))
	N = *(*int32)(unsafe.Add(b, uint32(L)))
	m.StepsLeft = a - 1
	p = Fn7409(m, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	f = Fn6314(m, 13230068)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	S = Fn10805(m, f, p)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	U = Fn6329(m, f, 115, 0, c+20)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+20))
	W = *(*int32)(unsafe.Add(b, uint32(x)+4))
	g = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	h = Fn5014(m, g&-8+24)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = 94489280513
	y = h + 16
	if g != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = h
	Y = 0
	*(*uint8)(unsafe.Add(b, uint32(g+y))) = uint8(Y)
	r = f
e:
	m.StepsLeft = a - 1
	Fn7811(m, n)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = r
	t = p
	goto c
i:
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(G)
	goto k
g:
	v = d
	w = e + 1
	goto j
l:
	l = 0
	m.StepsLeft = a - 1
	Fn18325(m, l, 2, 8830439, l)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 0
	t = l
	goto c
m:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	Fn18325(m, o, 2, 8830453, o)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = o
	t = 0
	goto c
n:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 0
	m.StepsLeft = a - 1
	Fn18325(m, q, 2, 8404697, q)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = q
	goto e
d:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = f
	goto e
o:
	base.MemoryCopy(m, y, W, g)
	goto p
}
func Fn12045(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, x, y, R, d, z, s, e, g, S, A, B, t, u, C, D int32
	var T, U, E, h, F, i, G, V, W, H, X, v, I, Y, J, K int32
	var L, Z, j, f, N, aa, O, ab, ac, k, l, n, o, p, ad, w int32
	var ae, P, af, Q, q, ag, ah, ai, aj, ak, r, al, am, an, ao, ap int32
	var aq int32
	_ = al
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
	v = 1
	m.StepsLeft = a - 1
	I = Fn690(m, d, v)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	J = I
l:
	j = 0
	f = J
b:
	if x == 1 {
		goto c
	}
	N = 2
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aa&254 == N {
		goto c
	}
	O = l0 - -64
	m.StepsLeft = a - 1
	ab = Fn694(m, O, 2)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 2 {
		goto c
	}
	k = 0
	l = 9
	n = O
	o = N
	p = 2
d:
	m.StepsLeft = a - 1
	Fn673(m, l, p, k, o, n)
	b = m.M
	a = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	w = Fn11814(m, j, f)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if w == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	P = Fn7472(m, w)
	b = m.M
	a = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Q = 0
	m.StepsLeft = a - 1
	q = Fn6314(m, 13230068)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if q == 0 {
		r = Q
		goto f
	}
	m.StepsLeft = a - 1
	ah = Fn10805(m, q, P)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		r = Q
		goto f
	}
	m.StepsLeft = a - 1
	aj = Fn11976(m, q)
	b = m.M
	a = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = aj
f:
	m.StepsLeft = a - 1
	al = Fn6315(m, q)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8226(m, P)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
o:
	if r == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn11994(m, l1, r, 0)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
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
	R = m.ExcPending
	if R == 0 {
		k = 0
		l = y
		n = c
		o = c
		p = c
		goto d
	}
a:
	m.StepsLeft = a
	return
k:
	K = 0
	L = *(*int32)(unsafe.Add(b, _consts[160]))
	if L == K {
		goto q
	}
	Z = *(*int32)(unsafe.Add(b, uint32(L)+4))
	k = Z + 16
	l = 5
	n = d
	o = 0
	p = v
	goto d
h:
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	e = *(*int32)(unsafe.Add(b, _consts[160]))
	if e == 0 {
		j = s
		f = c
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(s)+16))
	if g == e {
		j = s
		f = c
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if S&1 != 0 {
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
	W = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	H = W
	goto i
r:
	A = *(*int32)(unsafe.Add(b, uint32(g)+272))
	if A == 0 {
		goto v
	}
	B = A + 1
	t = 0
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = B - 1
	C = 0
	D = base.B2i32(u != C)
	if u == C {
		i = D
		goto e
	}
	T = *(*int32)(unsafe.Add(b, uint32(g)+288))
	U = *(*int32)(unsafe.Add(b, uint32(T+t)))
	if U != e {
		B = u
		t = t + 4
		goto w
	}
	i = D
	goto e
v:
	G = 0
	goto t
u:
	V = *(*int32)(unsafe.Add(b, uint32(d)))
	j = V
	f = c
	goto b
j:
	X = *(*int32)(unsafe.Add(b, uint32(d)))
	J = X
	goto l
q:
	k = K
	l = 9
	n = d
	o = 34
	p = v
	goto d
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	Fn7460(m, w)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto o
p:
	m.StepsLeft = a - 1
	Fn12019(m)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn12174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	j = Fn4543(m, A)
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
	n = Fn12175(m, l1, l2, l3, l4, u, l7, c+28, l8)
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
	O = Fn4585(m, j, q, c+8)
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
	Fn4966(m, e)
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
	i = Fn12175(m, l1, l2, l3, l4, l5, l7, c+28, l8)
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
	l = Fn4704(m, d)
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
	L = Fn4574(m, j, g, c+8)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	f = Fn12148(m, n)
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
	C = Fn12197(m, f, c, l2, l3, l5, l6, l7)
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
	Fn4966(m, e)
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
	Fn4966(m, c)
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
	L = Fn12197(m, d, l4, l2, l3, l5, l6, l7)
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
	d = Fn12148(m, l0)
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
	i = Fn4704(m, g)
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
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn12381(m *base.Module, l0 int32, l1 int32) {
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
	T = Fn697(m, s, c+12, B)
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
	Fn673(m, p, n, o, k, l)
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
	ah = Fn12330(m, af, ag, y, c+N)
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
	Fn680(m, 2, 8688838, 0)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto g
i:
	m.StepsLeft = b - 1
	Fn672(m, 0, 2)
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
	e = *(*int32)(unsafe.Add(a, _consts[161]))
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
	aa = *(*int32)(unsafe.Add(a, _consts[161]))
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
	an = *(*int32)(unsafe.Add(a, _consts[162]))
	m.StepsLeft = b - 1
	z = Fn12332(m, an)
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
func Fn12424(m *base.Module, l0 int32, l1 int32) {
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
	Fn12426(m, l0, l1, i)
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
	ab = *(*int32)(unsafe.Add(a, _consts[163]))
	y = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if y == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	ac = Fn12416(m, y, ab)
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
	Fn12426(m, l0, l1, A)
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
	G = *(*int32)(unsafe.Add(a, _consts[163]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if r == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	H = Fn12416(m, r, G)
	a = m.M
	b = m.StepsLeft
	s = H
p:
	if s == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	g = Fn12425(m, l0, l1)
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
	t = Fn6224(m, c, d)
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
	L = Fn5058(m, t)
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
	R = Fn5058(m, Q)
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
	V = Fn4585(m, l0, l1|1, d)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	X = Fn5501(m, l1, 0)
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
func Fn12477(m *base.Module, l0 int32) {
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
	E = Fn5505(m, D, 8472813, 0)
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
	Z = Fn13537(m, Y, 0, 8472813, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn4966(m, ab)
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
	x = Fn5014(m, c)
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
	Fn4505(m, k, 8683378, k)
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
	w = Fn4987(m)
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
func Fn12480(m *base.Module, l0 int32, l1 int32) {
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
	H = Fn694(m, G, F)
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
	Fn673(m, I, K, 0, L, J)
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
	ae = Fn12478(m, c)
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
	Fn12468(m, d)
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
	an = Fn18572(m, k+16, c+16, R)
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
	Fn672(m, y, 2)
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
	aa = Fn18585(m, g+C)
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
	A = Fn690(m, f, z)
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
	ai = Fn4520(m, c)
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
	Fn4593(m, d, x)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12477(m, d)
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
	ar = Fn4571(m, d, c, e)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12477(m, d)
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
func Fn12524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = 8851502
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
	A = Fn18577(m, f, base.I32_extend8_s(n))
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
	i = 8932216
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
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, at, 8852262, 4)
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
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, al, 8852257, 4)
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
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ad, 8852217, 6)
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
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, V, 8852307, 6)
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
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, L, 8852314, 5)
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
func Fn12762(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn12755(m, l0)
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
	Fn12794(m, l0, l1, 1)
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
	bB = Fn12766(m, l0, l1)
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
	bu = Fn12776(m, aS, aR, 64)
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
	Fn12755(m, l0)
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
	bb = Fn12776(m, ai, ah, 64)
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
	bd = Fn12776(m, aq, ap, 64)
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
	Fn12755(m, l0)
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
	a4 = Fn12776(m, S, R, 64)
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
	Fn12755(m, l0)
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
	a9 = Fn2374(m, a8)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = 8244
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
	bi = Fn2374(m, bh)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = 8244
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
	bm = Fn12797(m, l0, l1, 2)
	b = m.M
	a = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if bm == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = 8245
	bo = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	m.StepsLeft = a - 1
	aK = Fn2373(m, bo, 13702812)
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
	Fn12794(m, l0, l1, 0)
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
	bA = Fn2374(m, bz)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = 8244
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
func Fn13190(m *base.Module, l0 int32, l1 int32) int32 {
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
	ac = 8482406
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
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(aD)+uint32(_consts[117]))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(aC)+uint32(_consts[117]))))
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
	return 8896995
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
	X = 8598245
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
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(aA)+uint32(_consts[117]))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(az)+uint32(_consts[117]))))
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
	return 8705941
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
	F = *(*int32)(unsafe.Add(b, _consts[163]))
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
	aI = Fn5061(m, aH, F)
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
	as = 8482406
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
	an = 8482406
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
func Fn13455(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn710(m, y, 8469402, c)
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
	H = Fn18593(m, i, 8895004)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	e = Fn5199(m, i)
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
	f = Fn5058(m, k)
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
	Fn12438(m, 14, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5188(m, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[118]))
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
	Fn685(m, 1)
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
	Fn18325(m, j, 2, 8492011, j)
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
	w = Fn5433(m, t, h, u, v)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[118]))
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
	Fn13476(m, w, l1, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
e:
	m.StepsLeft = b - 1
	Fn5188(m, e)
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
	r = Fn5058(m, Q)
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
	Fn12438(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ae = Fn18572(m, i+16, l1+16, G)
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
	ag = Fn4443(m, l0, l1, l2, l3)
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
	aG = *(*int32)(unsafe.Add(a, _consts[164]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	m.StepsLeft = b - 1
	aJ = Fn3272(m, d, e, int32(uint32(aI)>>31))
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
	Fn4682(m, e)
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
	Z = Fn4520(m, l1)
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
	R = *(*int32)(unsafe.Add(a, _consts[84]))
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
	ar = Fn4427(m, aq, o)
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
	Q = Fn4538(m, l+88, l1)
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
	am = Fn3234(m)
	a = m.M
	b = m.StepsLeft
	o = am
	goto E
F:
	m.StepsLeft = b - 1
	S = Fn4426(m, o, l, l1)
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
	T = *(*int32)(unsafe.Add(a, _consts[84]))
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
	az = Fn4427(m, ay, z)
	a = m.M
	b = m.StepsLeft
	A = az
n:
	if A != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3271(m, d, 8400970)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	q = 13689296
	goto d
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	U = 16
	m.StepsLeft = b - 1
	Fn3268(m, aC+U, l1+U)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	q = 13689296
	goto d
J:
	m.StepsLeft = b - 1
	au = Fn3234(m)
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
	W = 13689296
	goto z
}
func Fn13671(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var c, s, d, g, t, u, e, v, w, k, x, y, b, l, n, z int32
	var A, q, B, o, p, h, r, i, j, K, C, D, E, F, G, H int32
	var L, I, J int32
	c = *(*int32)(unsafe.Add(f, uint32(l0)+4))
	s = c >> 31
	d = c ^ s - s
	g = *(*int32)(unsafe.Add(f, uint32(l0)))
	if g == 0 {
		if c == 0 {
			m.StepsLeft = a
			return 0
		}
		if c < 0 {
			t = -65536
		} else {
			t = 65536
		}
		*(*int32)(unsafe.Add(f, uint32(l0)+4)) = t
		m.StepsLeft = a
		return d
	}
	u = g >> 31
	e = g ^ u - u
	if c == 0 {
		if g < 0 {
			v = -65536
		} else {
			v = 65536
		}
		*(*int32)(unsafe.Add(f, uint32(l0))) = v
		m.StepsLeft = a
		return e
	}
	w = 1
	if uint32(d) < uint32(e) {
		k = int32(uint32(d)>>(uint(w)%32)) + e
	} else {
		k = d + int32(uint32(e)>>(uint(w)%32))
	}
	x = base.I32_clz(k)
	if uint32(k) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(x)%32))) {
		y = -15
	} else {
		y = -16
	}
	b = y + x
	if 0 < b {
		l = e << (uint(b) % 32)
		n = d << (uint(b) % 32)
		z = 1
		if uint32(n) < uint32(l) {
			A = int32(int64(l) + int64(int32(uint32(n)>>(uint(z)%32))))
		} else {
			A = int32(int64(int32(uint32(l)>>(uint(z)%32))) + int64(n))
		}
		B = A
		o = n
		p = l
	} else {
		q = 0 - b
		B = int32(uint32(k) >> (uint(q) % 32))
		o = int32(uint32(d) >> (uint(q) % 32))
		p = int32(uint32(e) >> (uint(q) % 32))
	}
	h = 65536 - B
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		r = 16
		i = h*p>>(uint(r)%32) + p
		j = h*o>>(uint(r)%32) + o
		K = base.I32_div_s(i*i+j*j, int32(-512))
		C = K * ((h + 65536) >> 8)
		if 65535 < C {
			h = int32(uint32(C)>>(uint(r)%32)) + h
			continue
		}
		break
		break
	}
	D = 0
	if c < D {
		E = D - j
	} else {
		E = j
	}
	*(*int32)(unsafe.Add(f, uint32(l0)+4)) = E
	F = 0
	if g < F {
		G = F - i
	} else {
		G = i
	}
	*(*int32)(unsafe.Add(f, uint32(l0))) = G
	H = 65536
	L = base.I32_div_s(p*i+o*j, H)
	I = L + H
	if 0 < b {
		J = 1
		m.StepsLeft = a
		return int32(uint32(int32(int64(I)+int64(J<<(uint(b-J)%32)))) >> (uint(b) % 32))
	}
	m.StepsLeft = a
	return I << (uint(0-b) % 32)
}
func Fn13913(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, i, n, C, D, f, o, p, j, E, F, G, k, d int32
	var q, r, s, H, t, I, u, l, J, K, v, g, w, h, L, N int32
	var O, x, P, Q, R, y, S, T, z, e int32
	A = m.G0
	c = A - 208
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	n = 16
	C = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32, int32, int32, int32))(m, l1, c+n, n, c+12)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f < 0 {
		goto c
	}
	o = 3
	if uint32(f-17) < 4294967280 {
		e = o
		goto a
	}
	if i != 0 {
		goto d
	}
e:
	m.StepsLeft = b - 1
	j = Fn13910(m, l0, f, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	if j != 0 {
		e = j
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = G
	d = F
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if q == 0 {
		goto g
	}
	u = q
	l = k
h:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = u + l<<2
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l <= 0 {
		goto i
	}
	v = 0
	g = c + 16
	w = v
	h = v
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	N = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	m.StepsLeft = b - 1
	x = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(Q+h))) = x
	R = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(R+h))) = x
	y = w + 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y < S {
		g = g + 12
		w = y
		h = h + 4
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = T
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	e = z
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
	m.G0 = c + 208
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	e = 162
	goto a
l:
	if f != p {
		e = o
		goto a
	}
	k = f
	d = i
	goto f
d:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if p != 0 {
		goto l
	}
	goto e
g:
	r = 0
	m.StepsLeft = b - 1
	s = Fn13660(m, B, 4, r, k<<1, r, c+8)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		e = t
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = s
	l = I
	goto h
i:
	z = 0
	goto k
}
func Fn13931(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, co, e, cp, bl, bm, aq, bn, bo, ar, bp, cq, cr, cs, bq, J int32
	var br, bs, as, ct, bt, U, j, h, cu, cv, c, f, at, k, bu, l int32
	var au, V, cw, W, K, cx, cy, cz, cA, cB, cC, cD, bv, av, aw, ax int32
	var bw, cE, cF, bx, n, by, o, ay, X, cG, Y, L, cH, cI, cJ, cK int32
	var cL, cM, cN, bz, az, aA, aB, bA, cO, cP, bB, p, bC, q, aC, Z int32
	var cQ, aa, N, cR, cS, cT, cU, cV, cW, cX, bD, aD, aE, aF, bE, cY int32
	var cZ, bF, r, bG, s, aG, ab, c0, ac, O, c1, c2, c3, c4, c5, c6 int32
	var c7, bH, aH, aI, aJ, bI, c8, c9, bJ, da, db, dc, t, bK, u, aK int32
	var ad, dd, de, df, dg, bL, aL, aM, aN, bM, dh, bN, v, bO, w, aO int32
	var ae, di, dj, dk, dl, bP, aP, aQ, aR, bQ, dm, bR, dn, do, dp, dq int32
	var bS, dr, aS, bT, aT, aU, bU, d, g, aV, x, bV, y, aW, af, ds int32
	var ag, P, dt, du, dv, dw, dx, dy, dz, bW, aX, aY, aZ, bX, dA, dB int32
	var bY, z, bZ, A, a0, ah, dC, ai, Q, dD, dE, dF, dG, dH, dI, dJ int32
	var b0, a1, a2, a3, b1, dK, dL, b2, B, b3, C, a4, aj, dM, ak, R int32
	var dN, dO, dP, dQ, dR, dS, dT, b4, a5, a6, a7, b5, dU, dV, b6, D int32
	var b7, E, a8, al, dW, am, S, dX, dY, dZ, d0, d1, d2, d3, b8, a9 int32
	var ba, bb, b9, d4, d5, ca, d6, d7, d8, F, cb, G, bc, an, d9, ea int32
	var eb, ec, cc, bd, be, bf, cd, ed, ce, H, cf, I, bg, ao, ee, ef int32
	var eg, eh, cg, bh, bi, bj, ch, ei, ci, ej, ek, el, em, cj, en, ck int32
	var cl, bk, cm, ap, eo, ep, cn, eq, er, es, et, eu, T int32
	var ev, ew int64
	i = 0
	co = m.G0
	e = co - 208
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = i
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(cp)+760))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+3076))
	aq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if aq == i {
		goto r
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if bn == 0 {
		goto s
	}
	bo = aq + 20
	ar = bo
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	cq = *(*int32)(unsafe.Add(a, uint32(bp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	m.StepsLeft = b - 1
	cs = Fn18578(m, cr, 8529446)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		goto u
	}
	bq = ar + 4
	if uint32(bq) < uint32(bo+bn<<2) {
		ar = bq
		goto t
	}
	J = 0
c:
	br = 0
	if base.B2i32(J == br)|base.B2i32(bm == br) != 0 {
		T = i
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bs == 0 {
		T = i
		goto b
	}
	m.StepsLeft = b - 1
	as = m.T0[bs].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if as == 0 {
		T = i
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(bt)+760))
	j = *(*int32)(unsafe.Add(a, uint32(bt)+100))
	m.StepsLeft = b - 1
	h = Fn13602(m, j, 1028, e+204)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+204))
	if cv != 0 {
		goto d
	}
	c = U + 1372
	f = e + 8
	at = 0
	base.MemoryFill(m, f, at, int32(196))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+184)))
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(k)
	if k == at {
		goto e
	}
	bu = k & 3
	if 4 <= uint32(k) {
		goto v
	}
	av = at
w:
	aw = av<<2 + c + 188
	ax = av<<1 + f + 12
	bw = bu
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aw)))
	cF = int32(uint32(cE+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(cF)
	bx = bw - 1
	if bx != 0 {
		aw = aw + 4
		ax = ax + 2
		bw = bx
		goto x
	}
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+185)))
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(n)
	if n == 0 {
		goto f
	}
	by = n & 3
	if 4 <= uint32(n) {
		goto y
	}
	az = 0
z:
	aA = az<<2 + c + 244
	aB = az<<1 + f + 40
	bA = by
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aA)))
	cP = int32(uint32(cO+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(cP)
	bB = bA - 1
	if bB != 0 {
		aA = aA + 4
		aB = aB + 2
		bA = bB
		goto A
	}
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+186)))
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(p)
	if p == 0 {
		goto g
	}
	bC = p & 3
	if 4 <= uint32(p) {
		goto B
	}
	aD = 0
C:
	aE = aD<<2 + c + 284
	aF = aD<<1 + f + 60
	bE = bC
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aE)))
	cZ = int32(uint32(cY+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(cZ)
	bF = bE - 1
	if bF != 0 {
		aE = aE + 4
		aF = aF + 2
		bE = bF
		goto D
	}
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+187)))
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(r)
	if r == 0 {
		goto h
	}
	bG = r & 3
	if 4 <= uint32(r) {
		goto E
	}
	aH = 0
F:
	aI = aH<<2 + c + 340
	aJ = aH<<1 + f + 88
	bI = bG
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	c9 = int32(uint32(c8+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(c9)
	bJ = bI - 1
	if bJ != 0 {
		aI = aI + 4
		aJ = aJ + 2
		bI = bJ
		goto G
	}
h:
	da = *(*int32)(unsafe.Add(a, uint32(c)+380))
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = da
	ev = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = ev
	db = *(*int32)(unsafe.Add(a, uint32(c)+392))
	*(*uint16)(unsafe.Add(a, uint32(f)+120)) = uint16(db)
	dc = *(*int32)(unsafe.Add(a, uint32(c)+396))
	*(*uint16)(unsafe.Add(a, uint32(f)+122)) = uint16(dc)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	*(*uint8)(unsafe.Add(a, uint32(f)+124)) = uint8(t)
	if t == 0 {
		goto i
	}
	bK = t & 3
	if 4 <= uint32(t) {
		goto H
	}
	aL = 0
I:
	aM = aL<<2 + c + 404
	aN = aL<<1 + f + 128
	bM = bK
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(dh)
	bN = bM - 1
	if bN != 0 {
		aM = aM + 4
		aN = aN + 2
		bM = bN
		goto J
	}
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+401)))
	*(*uint8)(unsafe.Add(a, uint32(f)+125)) = uint8(v)
	if v == 0 {
		goto j
	}
	bO = v & 3
	if 4 <= uint32(v) {
		goto K
	}
	aP = 0
L:
	aQ = aP<<2 + c + 456
	aR = aP<<1 + f + 154
	bQ = bO
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(dm)
	bR = bQ - 1
	if bR != 0 {
		aQ = aQ + 4
		aR = aR + 2
		bQ = bR
		goto M
	}
j:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+508)))
	*(*uint8)(unsafe.Add(a, uint32(f)+126)) = uint8(dn)
	do = *(*int32)(unsafe.Add(a, uint32(c)+520))
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(c)+516))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	bS = m.T0[dq].(func(*base.Module, int32, int32, int32) int32)(m, j, f, h)
	a = m.M
	b = m.StepsLeft
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = bS
	if bS != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(U)+2020))
	if aS == 0 {
		goto N
	}
	bT = aS << 2
	aT = h + bT
	aU = bT + U + 2020
	bU = aS
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	g = e + 8
	aV = 0
	base.MemoryFill(m, g, aV, int32(196))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+184)))
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(x)
	if x == aV {
		goto k
	}
	bV = x & 3
	if 4 <= uint32(x) {
		goto P
	}
	aX = aV
Q:
	aY = aX<<2 + d + 188
	aZ = aX<<1 + g + 12
	bX = bV
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aY)))
	dB = int32(uint32(dA+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(dB)
	bY = bX - 1
	if bY != 0 {
		aY = aY + 4
		aZ = aZ + 2
		bX = bY
		goto R
	}
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+185)))
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(z)
	if z == 0 {
		goto l
	}
	bZ = z & 3
	if 4 <= uint32(z) {
		goto S
	}
	a1 = 0
T:
	a2 = a1<<2 + d + 244
	a3 = a1<<1 + g + 40
	b1 = bZ
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(a2)))
	dL = int32(uint32(dK+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(dL)
	b2 = b1 - 1
	if b2 != 0 {
		a2 = a2 + 4
		a3 = a3 + 2
		b1 = b2
		goto U
	}
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+186)))
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(B)
	if B == 0 {
		goto m
	}
	b3 = B & 3
	if 4 <= uint32(B) {
		goto V
	}
	a5 = 0
W:
	a6 = a5<<2 + d + 284
	a7 = a5<<1 + g + 60
	b5 = b3
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(a6)))
	dV = int32(uint32(dU+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(dV)
	b6 = b5 - 1
	if b6 != 0 {
		a6 = a6 + 4
		a7 = a7 + 2
		b5 = b6
		goto X
	}
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+187)))
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(D)
	if D == 0 {
		goto n
	}
	b7 = D & 3
	if 4 <= uint32(D) {
		goto Y
	}
	a9 = 0
Z:
	ba = a9<<2 + d + 340
	bb = a9<<1 + g + 88
	b9 = b7
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	d5 = int32(uint32(d4+32768) >> 16)
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(d5)
	ca = b9 - 1
	if ca != 0 {
		ba = ba + 4
		bb = bb + 2
		b9 = ca
		goto aa
	}
n:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+380))
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = d6
	ew = *(*int64)(unsafe.Add(a, uint32(d)+384))
	*(*int64)(unsafe.Add(a, uint32(g)+112)) = ew
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+392))
	*(*uint16)(unsafe.Add(a, uint32(g)+120)) = uint16(d7)
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+396))
	*(*uint16)(unsafe.Add(a, uint32(g)+122)) = uint16(d8)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+400)))
	*(*uint8)(unsafe.Add(a, uint32(g)+124)) = uint8(F)
	if F == 0 {
		goto o
	}
	cb = F & 3
	if 4 <= uint32(F) {
		goto ab
	}
	bd = 0
ac:
	be = bd<<2 + d + 404
	bf = bd<<1 + g + 128
	cd = cb
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(ed)
	ce = cd - 1
	if ce != 0 {
		be = be + 4
		bf = bf + 2
		cd = ce
		goto ad
	}
o:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+401)))
	*(*uint8)(unsafe.Add(a, uint32(g)+125)) = uint8(H)
	if H == 0 {
		goto p
	}
	cf = H & 3
	if 4 <= uint32(H) {
		goto ae
	}
	bh = 0
af:
	bi = bh<<2 + d + 456
	bj = bh<<1 + g + 154
	ch = cf
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(ei)
	ci = ch - 1
	if ci != 0 {
		bi = bi + 4
		bj = bj + 2
		ch = ci
		goto ag
	}
p:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d)+508)))
	*(*uint8)(unsafe.Add(a, uint32(g)+126)) = uint8(ej)
	ek = *(*int32)(unsafe.Add(a, uint32(d)+520))
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(d)+516))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = el
	em = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = b - 1
	cj = m.T0[em].(func(*base.Module, int32, int32, int32) int32)(m, j, g, aT)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+204)) = cj
	if cj != 0 {
		goto d
	}
	ck = 4
	cl = bU - 1
	if cl != 0 {
		aT = aT - ck
		aU = aU - ck
		bU = cl
		goto O
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = -1
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(eu))) = h
	T = i
b:
	m.G0 = e + 208
	m.StepsLeft = b
	return T
r:
	J = 0
	goto c
s:
	J = 0
	goto c
u:
	J = bp
	goto c
a:
	m.StepsLeft = b
	return 0
d:
	if h != 0 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	Fn13604(m, j, h)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(e)+204))
	T = et
	goto b
v:
	l = e + 26
	au = 0
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = c + au
	cw = *(*int32)(unsafe.Add(a, uint32(V+188)))
	W = 32768
	K = 16
	cx = int32(uint32(cw+W) >> (uint(K) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l-6))) = uint16(cx)
	cy = *(*int32)(unsafe.Add(a, uint32(V+192)))
	cz = int32(uint32(cy+W) >> (uint(K) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l-4))) = uint16(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(V+196)))
	cB = int32(uint32(cA+W) >> (uint(K) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l-2))) = uint16(cB)
	cC = *(*int32)(unsafe.Add(a, uint32(V+200)))
	cD = int32(uint32(cC+W) >> (uint(K) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(cD)
	bv = au + K
	if k<<2&1008 != bv {
		l = l + 8
		au = bv
		goto aj
	}
	if bu == 0 {
		goto e
	}
	av = k & 252
	goto w
y:
	o = e + 54
	ay = 0
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = c + ay
	cG = *(*int32)(unsafe.Add(a, uint32(X+244)))
	Y = 32768
	L = 16
	cH = int32(uint32(cG+Y) >> (uint(L) % 32))
	*(*uint16)(unsafe.Add(a, uint32(o-6))) = uint16(cH)
	cI = *(*int32)(unsafe.Add(a, uint32(X+248)))
	cJ = int32(uint32(cI+Y) >> (uint(L) % 32))
	*(*uint16)(unsafe.Add(a, uint32(o-4))) = uint16(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(X+252)))
	cL = int32(uint32(cK+Y) >> (uint(L) % 32))
	*(*uint16)(unsafe.Add(a, uint32(o-2))) = uint16(cL)
	cM = *(*int32)(unsafe.Add(a, uint32(X+256)))
	cN = int32(uint32(cM+Y) >> (uint(L) % 32))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(cN)
	bz = ay + L
	if n<<2&1008 != bz {
		o = o + 8
		ay = bz
		goto ak
	}
	if by == 0 {
		goto f
	}
	az = n & 252
	goto z
B:
	q = e + 74
	aC = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = c + aC
	cQ = *(*int32)(unsafe.Add(a, uint32(Z+284)))
	aa = 32768
	N = 16
	cR = int32(uint32(cQ+aa) >> (uint(N) % 32))
	*(*uint16)(unsafe.Add(a, uint32(q-6))) = uint16(cR)
	cS = *(*int32)(unsafe.Add(a, uint32(Z+288)))
	cT = int32(uint32(cS+aa) >> (uint(N) % 32))
	*(*uint16)(unsafe.Add(a, uint32(q-4))) = uint16(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(Z+292)))
	cV = int32(uint32(cU+aa) >> (uint(N) % 32))
	*(*uint16)(unsafe.Add(a, uint32(q-2))) = uint16(cV)
	cW = *(*int32)(unsafe.Add(a, uint32(Z+296)))
	cX = int32(uint32(cW+aa) >> (uint(N) % 32))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(cX)
	bD = aC + N
	if p<<2&1008 != bD {
		q = q + 8
		aC = bD
		goto al
	}
	if bC == 0 {
		goto g
	}
	aD = p & 252
	goto C
E:
	s = e + 102
	aG = 0
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = c + aG
	c0 = *(*int32)(unsafe.Add(a, uint32(ab+340)))
	ac = 32768
	O = 16
	c1 = int32(uint32(c0+ac) >> (uint(O) % 32))
	*(*uint16)(unsafe.Add(a, uint32(s-6))) = uint16(c1)
	c2 = *(*int32)(unsafe.Add(a, uint32(ab+344)))
	c3 = int32(uint32(c2+ac) >> (uint(O) % 32))
	*(*uint16)(unsafe.Add(a, uint32(s-4))) = uint16(c3)
	c4 = *(*int32)(unsafe.Add(a, uint32(ab+348)))
	c5 = int32(uint32(c4+ac) >> (uint(O) % 32))
	*(*uint16)(unsafe.Add(a, uint32(s-2))) = uint16(c5)
	c6 = *(*int32)(unsafe.Add(a, uint32(ab+352)))
	c7 = int32(uint32(c6+ac) >> (uint(O) % 32))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(c7)
	bH = aG + O
	if r<<2&1008 != bH {
		s = s + 8
		aG = bH
		goto am
	}
	if bG == 0 {
		goto h
	}
	aH = r & 252
	goto F
H:
	u = e + 142
	aK = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = c + aK
	dd = *(*int32)(unsafe.Add(a, uint32(ad+404)))
	*(*uint16)(unsafe.Add(a, uint32(u-6))) = uint16(dd)
	de = *(*int32)(unsafe.Add(a, uint32(ad+408)))
	*(*uint16)(unsafe.Add(a, uint32(u-4))) = uint16(de)
	df = *(*int32)(unsafe.Add(a, uint32(ad+412)))
	*(*uint16)(unsafe.Add(a, uint32(u-2))) = uint16(df)
	dg = *(*int32)(unsafe.Add(a, uint32(ad+416)))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(dg)
	bL = aK + 16
	if t<<2&1008 != bL {
		u = u + 8
		aK = bL
		goto an
	}
	if bK == 0 {
		goto i
	}
	aL = t & 252
	goto I
K:
	w = e + 168
	aO = 0
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = c + aO
	di = *(*int32)(unsafe.Add(a, uint32(ae+456)))
	*(*uint16)(unsafe.Add(a, uint32(w-6))) = uint16(di)
	dj = *(*int32)(unsafe.Add(a, uint32(ae+460)))
	*(*uint16)(unsafe.Add(a, uint32(w-4))) = uint16(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(ae+464)))
	*(*uint16)(unsafe.Add(a, uint32(w-2))) = uint16(dk)
	dl = *(*int32)(unsafe.Add(a, uint32(ae+468)))
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(dl)
	bP = aO + 16
	if v<<2&1008 != bP {
		w = w + 8
		aO = bP
		goto ao
	}
	if bO == 0 {
		goto j
	}
	aP = v & 252
	goto L
P:
	y = e + 26
	aW = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = d + aW
	ds = *(*int32)(unsafe.Add(a, uint32(af+188)))
	ag = 32768
	P = 16
	dt = int32(uint32(ds+ag) >> (uint(P) % 32))
	*(*uint16)(unsafe.Add(a, uint32(y-6))) = uint16(dt)
	du = *(*int32)(unsafe.Add(a, uint32(af+192)))
	dv = int32(uint32(du+ag) >> (uint(P) % 32))
	*(*uint16)(unsafe.Add(a, uint32(y-4))) = uint16(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(af+196)))
	dx = int32(uint32(dw+ag) >> (uint(P) % 32))
	*(*uint16)(unsafe.Add(a, uint32(y-2))) = uint16(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(af+200)))
	dz = int32(uint32(dy+ag) >> (uint(P) % 32))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(dz)
	bW = aW + P
	if x<<2&1008 != bW {
		y = y + 8
		aW = bW
		goto ap
	}
	if bV == 0 {
		goto k
	}
	aX = x & 252
	goto Q
S:
	A = e + 54
	a0 = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = d + a0
	dC = *(*int32)(unsafe.Add(a, uint32(ah+244)))
	ai = 32768
	Q = 16
	dD = int32(uint32(dC+ai) >> (uint(Q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(A-6))) = uint16(dD)
	dE = *(*int32)(unsafe.Add(a, uint32(ah+248)))
	dF = int32(uint32(dE+ai) >> (uint(Q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(A-4))) = uint16(dF)
	dG = *(*int32)(unsafe.Add(a, uint32(ah+252)))
	dH = int32(uint32(dG+ai) >> (uint(Q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(A-2))) = uint16(dH)
	dI = *(*int32)(unsafe.Add(a, uint32(ah+256)))
	dJ = int32(uint32(dI+ai) >> (uint(Q) % 32))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(dJ)
	b0 = a0 + Q
	if z<<2&1008 != b0 {
		A = A + 8
		a0 = b0
		goto aq
	}
	if bZ == 0 {
		goto l
	}
	a1 = z & 252
	goto T
V:
	C = e + 74
	a4 = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = d + a4
	dM = *(*int32)(unsafe.Add(a, uint32(aj+284)))
	ak = 32768
	R = 16
	dN = int32(uint32(dM+ak) >> (uint(R) % 32))
	*(*uint16)(unsafe.Add(a, uint32(C-6))) = uint16(dN)
	dO = *(*int32)(unsafe.Add(a, uint32(aj+288)))
	dP = int32(uint32(dO+ak) >> (uint(R) % 32))
	*(*uint16)(unsafe.Add(a, uint32(C-4))) = uint16(dP)
	dQ = *(*int32)(unsafe.Add(a, uint32(aj+292)))
	dR = int32(uint32(dQ+ak) >> (uint(R) % 32))
	*(*uint16)(unsafe.Add(a, uint32(C-2))) = uint16(dR)
	dS = *(*int32)(unsafe.Add(a, uint32(aj+296)))
	dT = int32(uint32(dS+ak) >> (uint(R) % 32))
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(dT)
	b4 = a4 + R
	if B<<2&1008 != b4 {
		C = C + 8
		a4 = b4
		goto ar
	}
	if b3 == 0 {
		goto m
	}
	a5 = B & 252
	goto W
Y:
	E = e + 102
	a8 = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = d + a8
	dW = *(*int32)(unsafe.Add(a, uint32(al+340)))
	am = 32768
	S = 16
	dX = int32(uint32(dW+am) >> (uint(S) % 32))
	*(*uint16)(unsafe.Add(a, uint32(E-6))) = uint16(dX)
	dY = *(*int32)(unsafe.Add(a, uint32(al+344)))
	dZ = int32(uint32(dY+am) >> (uint(S) % 32))
	*(*uint16)(unsafe.Add(a, uint32(E-4))) = uint16(dZ)
	d0 = *(*int32)(unsafe.Add(a, uint32(al+348)))
	d1 = int32(uint32(d0+am) >> (uint(S) % 32))
	*(*uint16)(unsafe.Add(a, uint32(E-2))) = uint16(d1)
	d2 = *(*int32)(unsafe.Add(a, uint32(al+352)))
	d3 = int32(uint32(d2+am) >> (uint(S) % 32))
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(d3)
	b8 = a8 + S
	if D<<2&1008 != b8 {
		E = E + 8
		a8 = b8
		goto as
	}
	if b7 == 0 {
		goto n
	}
	a9 = D & 252
	goto Z
ab:
	G = e + 142
	bc = 0
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = d + bc
	d9 = *(*int32)(unsafe.Add(a, uint32(an+404)))
	*(*uint16)(unsafe.Add(a, uint32(G-6))) = uint16(d9)
	ea = *(*int32)(unsafe.Add(a, uint32(an+408)))
	*(*uint16)(unsafe.Add(a, uint32(G-4))) = uint16(ea)
	eb = *(*int32)(unsafe.Add(a, uint32(an+412)))
	*(*uint16)(unsafe.Add(a, uint32(G-2))) = uint16(eb)
	ec = *(*int32)(unsafe.Add(a, uint32(an+416)))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(ec)
	cc = bc + 16
	if F<<2&1008 != cc {
		G = G + 8
		bc = cc
		goto at
	}
	if cb == 0 {
		goto o
	}
	bd = F & 252
	goto ac
ae:
	I = e + 168
	bg = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = d + bg
	ee = *(*int32)(unsafe.Add(a, uint32(ao+456)))
	*(*uint16)(unsafe.Add(a, uint32(I-6))) = uint16(ee)
	ef = *(*int32)(unsafe.Add(a, uint32(ao+460)))
	*(*uint16)(unsafe.Add(a, uint32(I-4))) = uint16(ef)
	eg = *(*int32)(unsafe.Add(a, uint32(ao+464)))
	*(*uint16)(unsafe.Add(a, uint32(I-2))) = uint16(eg)
	eh = *(*int32)(unsafe.Add(a, uint32(ao+468)))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(eh)
	cg = bg + 16
	if H<<2&1008 != cg {
		I = I + 8
		bg = cg
		goto au
	}
	if cf == 0 {
		goto p
	}
	bh = H & 252
	goto af
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(U)+2020))
	if bk != 0 {
		goto av
	}
q:
	eq = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn13604(m, j, eq)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto ai
av:
	cm = bk
	ap = h + bk<<2
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	Fn13604(m, j, eo)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	cn = cm - 1
	if cn != 0 {
		cm = cn
		ap = ap - 4
		goto aw
	}
	goto q
	goto q
}
func Fn14036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var A, d, j, b, B, n, f, e, o, p, C, k, D, E, l, q int32
	var r, g, s, h, t, u, v, F, G, w, x, H, I, y, z, J int32
	var K, L, N, O, i int32
	A = m.G0
	d = A - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	b = Fn13602(m, j, 24, d+12)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n != 0 {
		i = n
		goto b
	}
	f = l0 + 4
	if uint32(l1) < uint32(f) {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(e)
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1)))
	p = 8
	C = o<<(uint(p)%32) | int32(uint32(o)>>(uint(p)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(C)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(k)
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + f - E
	l = 1
	q = k & l
	if q != 0 {
		goto d
	}
	r = 3
e:
	g = int32(uint32(k)>>(uint(l)%32))&l + r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if uint32(l1) < uint32(f+g*e) {
		goto c
	}
	if e != 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn13604(m, j, b)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = N
b:
	m.G0 = d + 16
	m.StepsLeft = c
	return i
a:
	m.StepsLeft = c
	return 0
c:
	m.StepsLeft = c - 1
	Fn13604(m, j, b)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = 8
	goto b
d:
	r = 5
	goto e
f:
	if q != 0 {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F | G<<(uint(w)%32)
	x = f + (e-1)*g
	H = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	y = H<<(uint(w)%32) | I
h:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	J = *(*int32)(unsafe.Add(a, uint32(l2)+140))
	*(*int32)(unsafe.Add(a, uint32(J))) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+140)) = b
	K = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	*(*int32)(unsafe.Add(a, uint32(l2)+132)) = K + e
	i = z
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 16711935
	t = 8
	u = 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_rotr(s&h, t) | base.I32_rotr(s, u)&h
	v = *(*int32)(unsafe.Add(a, uint32(f+(e-1)*g)))
	y = base.I32_rotr(v&h, t) | base.I32_rotr(v, u)&h
	goto h
}
func Fn14075(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, u, E, F, G, H, I, d, J, K, v, w, x, L, i int32
	var j, N, O, e, P, k, Q, l, n, f, g, R, o, y, z, p int32
	var q, A, S, r, B, C, s, T, D, c int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(E) <= uint32(u) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(F) < uint32(G) {
		n = h
		f = u
		goto c
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(I) <= uint32(H) {
		goto d
	}
	w = h
e:
	if t != 0 {
		goto f
	}
	i = w
g:
	j = -1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N != 0 {
		c = j
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.StepsLeft = b - 1
	e = Fn13683(m, O, l0+8, i)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	k = e << 3
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e + Q
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = base.B2i32(uint32(e) < uint32(l))
	if uint32(k) <= uint32(l) {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k | 1 - l
	if e == 0 {
		c = j
		goto a
	}
	n = i
	f = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n + f
	g = l0 + int32(uint32(f)>>3)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	o = f & 7
	y = int32(uint32(R) >> (uint(o) % 32))
	z = 8
	p = z - o
	q = n - p
	if uint32(q) < uint32(z) {
		goto i
	}
	A = 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g+A)+1)))
	r = q - A
	B = g + 10
	C = 16 - o
	s = int32(int64(S<<(uint(p)%32)) | int64(y))
j:
	if r == 0 {
		c = s
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = -1
	c = int32(int64(T&int32(int64(D<<(uint(r)%32))^int64(D))<<(uint(C)%32)) | int64(s))
a:
	m.StepsLeft = b
	return c
d:
	d = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	if 16 < uint32(d) {
		c = -1
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(d) < uint32(J) {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = K + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = v
	w = d
	goto e
k:
	v = int32(1)<<(uint(d)%32) - 256
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 256
	x = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = x
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(L)
	i = x
	goto g
h:
	m.StepsLeft = b
	return 0
i:
	r = q
	B = g + 9
	C = p
	s = y
	goto j
}
func Fn14297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, p, d, q, r, D, E, F, e, k, G, H, s, I, J, f int32
	var t, u, g, v, w, c, h, x, l, K, y, L, n, N, z, i int32
	var O, P, Q, o, j, A, R, S, T, B int32
	C = m.G0
	p = 16
	d = C - p
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	e = r | (E<<(uint(p)%32) | F<<24 | D<<8)
	k = e + 1
	if uint32(k) <= uint32(q) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	s = Fn13660(m, l2, 4, q, k, H, d+12)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k
	f = s
e:
	if e == 0 {
		goto a
	}
	t = l1 + 4
	u = 0
	if e != 1 {
		goto f
	}
	j = t
	A = u
g:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(f+A<<2))) = R | (S<<8 | T<<16)
a:
	*(*int32)(unsafe.Add(a, uint32(f+e<<2))) = 0
	B = f
h:
	m.G0 = d + 16
	m.StepsLeft = b
	return B
d:
	B = 0
	goto h
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = G
	goto e
c:
	m.StepsLeft = b
	return 0
f:
	if l3 != 0 {
		goto i
	}
	g = 2
j:
	v = g + 3
	w = r & 1
	c = t
	h = f
	x = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = 2
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+l))))
	y = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c+y))))
	n = 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	z = 16
	*(*int32)(unsafe.Add(a, uint32(h))) = K | (L<<(uint(n)%32) | N<<(uint(z)%32))
	i = c + v
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i+y))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	*(*int32)(unsafe.Add(a, uint32(h+4))) = O<<(uint(n)%32) | P<<(uint(z)%32) | Q
	o = x + l
	if e-w != o {
		c = i + v
		h = h + n
		x = o
		goto k
	}
	if w == 0 {
		goto a
	}
	j = c + g + g + 6
	A = o
	goto g
i:
	g = 3
	goto j
}
func Fn14437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var r, f, j, c, n, l, s, t, u, v, w, x, o, y, z, k int32
	var d, A, B, C, p, b, D, q, E, g int32
	var h, F, G, i, H, I, J, K int64
	r = m.G0
	f = r - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != l {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s != t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = u
e:
	if n == o {
		goto f
	}
g:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	if j == k {
		g = k
		goto a
	}
	m.StepsLeft = e - 1
	d = Fn13649(m, j, 40, f+8)
	a = m.M
	e = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if B != 0 {
		g = k
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	F = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
h:
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	g = 0
a:
	m.G0 = f + 16
	m.StepsLeft = e
	return g
d:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	if j == p {
		goto i
	}
	m.StepsLeft = e - 1
	b = Fn13649(m, j, 40, f+12)
	a = m.M
	e = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != 0 {
		g = q
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	goto h
b:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l != v {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w != x {
		goto d
	}
	o = l
	goto e
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == z {
		g = 0
		goto a
	}
	goto g
c:
	m.StepsLeft = e
	return 0
i:
	g = 6
	goto a
}
func Fn14612(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn14972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn14974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn15090(m *base.Module, l0 int32, l1 int32) {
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
			ab = Fn15086(m, i, f, Z, A, int32(uint32(h-1)>>6), g, aa)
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
		Fn15093(m, i, B, g+ad-7)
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
				Fn18616(m, l, N, O, P, O)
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
				Fn18616(m, n, R, S, T, S)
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
			Fn15091(m, c, I, J, V, 11409984)
			a = m.M
			b = m.StepsLeft
		} else {
			m.StepsLeft = b - 1
			Fn15091(m, c, I, J, 0, g)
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
func Fn15484(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn690(m, f, n)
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
	Fn673(m, p, q, 0, s, r)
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
	v = *(*int32)(unsafe.Add(b, _consts[165]))
	if v != 0 {
		goto m
	}
g:
	*(*int32)(unsafe.Add(b, _consts[166])) = u
	U = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[165])) = U
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	goto b
e:
	N = *(*int32)(unsafe.Add(b, uint32(j)+12))
	m.StepsLeft = a - 1
	O = Fn15486(m, j+16, N, c+12, c+8, 0, 1)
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
	K = Fn15485(m, e, c+12, c+8, 1)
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
	Fn672(m, 0, l)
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
	D = *(*int32)(unsafe.Add(b, _consts[165]))
	E = *(*int32)(unsafe.Add(b, _consts[166]))
	m.StepsLeft = a - 1
	F = Fn4540(m)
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
	Fn738(m, l1, I)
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
	Fn4966(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn680(m, 1, 8630250, 0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn4966(m, v)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn15546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Q = Fn15546(m, f, l1, l2, l3)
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
func Fn15602(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn4564(m, l0, n)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = s
	B = *(*int32)(unsafe.Add(b, _consts[115]))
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
	H = Fn15603(m, l1, l0)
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
func Fn15603(m *base.Module, l0 int32, l1 int32) int32 {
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
	au = *(*int32)(unsafe.Add(b, _consts[115]))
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
	Fn15602(m, l1, l0)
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
func Fn15657(m *base.Module, l0 int32) int32 {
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
	d = Fn15588(m, o)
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
	ad = *(*int32)(unsafe.Add(a, _consts[115]))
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
	Fn15602(m, d, o)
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
	as = *(*int32)(unsafe.Add(a, _consts[115]))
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
	Fn15602(m, d, o)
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
	k = Fn4990(m)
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
	Fn3306(m, k+24, e)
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
	W = *(*int32)(unsafe.Add(a, _consts[84]))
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
	aK = Fn4427(m, aJ, z)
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
	V = Fn4538(m, w+88, x)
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
	aF = Fn3234(m)
	a = m.M
	b = m.StepsLeft
	z = aF
	goto K
L:
	m.StepsLeft = b - 1
	X = Fn4426(m, z, w, x)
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
	Fn4505(m, Y, 8789574, f)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	g = Y
	goto a
}
func Fn15788(m *base.Module, l0 int32) {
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
	Fn15701(m, i)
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
	Fn100(m, w)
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
	Fn4682(m, l0-40)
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
	Fn4966(m, e)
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
	Fn4665(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn709(m, f)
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
	Fn4665(m, d)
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
	Fn4395(m, l0)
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
	Fn100(m, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	m.StepsLeft = b - 1
	Fn4682(m, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto j
k:
	m.StepsLeft = b - 1
	Fn4682(m, l0-16)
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
	Fn4404(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
p:
	m.StepsLeft = b - 1
	Fn4404(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15887(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn710(m, r, 8795781, b)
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
	n = Fn15884(m, C, f-4168, 4)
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
	o = Fn3139(m, E, F, base.I32_extend8_s(j), base.I32_extend8_s(l), n, G)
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
	Fn4505(m, h, 8720000, h)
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
	Fn680(m, 2, 8531136, 0)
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
	Fn680(m, 3, 8531136, 0)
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
func Fn15897(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn690(m, e, q)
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
	Fn673(m, B, C, 0, z, A)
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
	I = Fn3165(m, H, f+16, l)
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
	Fn4505(m, E, 8720000, E)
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
	Fn672(m, p, 2)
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
	R = Fn697(m, i, c+12, v)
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
func Fn16090(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, q, t, 0, s, r)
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
	Fn672(m, o, o)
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
	S = Fn528(m, u, u, 8456311, c - -64)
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
	Fn718(m, e, ag)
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
	ae = Fn528(m, z, z, 8456311, c)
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
	al = Fn528(m, A, A, 8456311, c+48)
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
	aA = Fn16091(m, az, H, l0+G, 1)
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
	aH = Fn16060(m, H, 0)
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
	ax = Fn528(m, F, F, 8456311, c+16)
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
	aE = Fn528(m, I, I, 8456311, c+32)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16093(m *base.Module, l0 int32, l1 int32) {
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
	Fn673(m, r, u, 0, t, s)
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
	O = Fn16060(m, j, 1)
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
	Fn672(m, p, p)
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
	T = Fn528(m, v, v, 8456311, c - -64)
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
	Fn718(m, e, ah)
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
	af = Fn528(m, A, A, 8456311, c)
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
	am = Fn528(m, B, B, 8456311, c+48)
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
	aB = Fn16091(m, aA, j, l0+16, 0)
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
	aH = Fn16060(m, j, 0)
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
	ay = Fn528(m, G, G, 8456311, c+16)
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
	aF = Fn528(m, H, H, 8456311, c+32)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16228(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var p, c, q, i, r, s, t, u, v, j, k, w, x, e, y, z int32
	var f, A, B, g, C, D, h, E, F, G, H, d, l, n, I, o int32
	var J, K, L, N int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	if p != 0 {
		goto i
	}
j:
	if l1 != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if u&1 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	j = v - 1
	*(*int32)(unsafe.Add(b, uint32(l0)+48)) = j
	if j != 0 {
		goto k
	}
b:
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	if k != 0 {
		goto l
	}
m:
	e = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if y&1 != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	Fn4966(m, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if f == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if A&1 != 0 {
		goto o
	}
	m.StepsLeft = a - 1
	Fn4966(m, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if g == 0 {
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if C&1 != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn4966(m, g)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	h = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if h == 0 {
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if E&1 != 0 {
		goto q
	}
	m.StepsLeft = a - 1
	Fn4966(m, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if G != 0 {
		goto r
	}
s:
	d = 52
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != 60 {
		goto u
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if L&1 != 0 {
		goto v
	}
	m.StepsLeft = a - 1
	Fn4966(m, l0)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
k:
	m.StepsLeft = a
	return
i:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+92))
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	i = q - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = i
	if i == 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if s&-1008 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4665(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	*(*int64)(unsafe.Add(b, uint32(l0)+88)) = 0
	goto j
w:
	m.StepsLeft = a - 1
	Fn4404(m, c)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		goto g
	}
a:
	m.StepsLeft = a
	return
l:
	w = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	m.T0[w].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto m
n:
	m.StepsLeft = a - 1
	Fn18598(m, e)
	b = m.M
	a = m.StepsLeft
	goto c
o:
	m.StepsLeft = a - 1
	Fn18598(m, f)
	b = m.M
	a = m.StepsLeft
	goto d
p:
	m.StepsLeft = a - 1
	Fn18598(m, g)
	b = m.M
	a = m.StepsLeft
	goto e
q:
	m.StepsLeft = a - 1
	Fn18598(m, h)
	b = m.M
	a = m.StepsLeft
	goto f
r:
	m.StepsLeft = a - 1
	Fn4682(m, l0+72)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto s
u:
	l = l0 + d
	n = *(*int32)(unsafe.Add(b, uint32(l)))
	if n == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4598(m, n)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(l)))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+16)))
	if J&1 != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	Fn4966(m, o)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	d = d + 4
	goto t
x:
	m.StepsLeft = a - 1
	Fn18598(m, o)
	b = m.M
	a = m.StepsLeft
	goto h
v:
	m.StepsLeft = a - 1
	Fn18598(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn16377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, x, e, y, j, k, l, n, o, p, c, q, f, g int32
	var r, h, s, t, u, v, w, z, b int64
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	i = d & 255
	if 0 <= d {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		f = x&127<<7 | i
		g = 2
	} else {
		e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
		if 0 <= e {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
			f = e&255 | (i<<7&16256 | y&127<<14)
			g = 3
		} else {
			j = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
			r = base.I64_extend_i32_u(j) & 255
			if 0 <= j {
				b = r
				c = l0
			} else {
				k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
				h = 255
				s = base.I64_extend_i32_u(k)&h ^ (base.I64_extend_i32_u(d)&h<<14 ^ base.I64_extend_i32_u(e)&h<<7 ^ r<<21) ^ 270548992
				if 0 <= k {
					b = s
					c = l0 + 3
				} else {
					l = int32(*(*int8)(unsafe.Add(a, uint32(l0)+4)))
					t = base.I64_extend_i32_u(l)&255 ^ s<<7 ^ 16384
					if 0 <= l {
						b = t
						c = l0 + 4
					} else {
						n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+5)))
						u = base.I64_extend_i32_u(n)&255 ^ t<<7 ^ 16384
						if 0 <= n {
							b = u
							c = l0 + 5
						} else {
							o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+6)))
							v = base.I64_extend_i32_u(o)&255 ^ u<<7 ^ 16384
							if 0 <= o {
								b = v
								c = l0 + 6
							} else {
								p = int32(*(*int8)(unsafe.Add(a, uint32(l0)+7)))
								w = base.I64_extend_i32_u(p)&255 ^ v<<7 ^ 16384
								if 0 <= p {
									b = w
									c = l0 + 7
								} else {
									z = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
									b = z | w<<8 ^ 32768
									c = l0 + 8
								}
							}
						}
					}
				}
			}
			if 4294967296 <= uint64(b) {
				q = -1
			} else {
				q = base.I32_wrap_i64(b)
			}
			f = q
			g = c - l0 + 1
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return g & 255
}
func Fn16522(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, C, d, c, x, D, y, z, e, E, F, G, H, A, I int32
	var f, J, K int32
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	b = l1 + B
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	h = g & 255
	if 0 <= g {
		d = b
		c = h
	} else {
		i = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
		j = h<<7&16256 | i&127
		if 0 <= i {
			d = b + 1
			c = j
		} else {
			k = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
			l = k&127 | j<<7
			if 0 <= k {
				d = b + 2
				c = l
			} else {
				n = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
				o = n&127 | l<<7
				if 0 <= n {
					d = b + 3
					c = o
				} else {
					p = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
					q = p&127 | o<<7
					if 0 <= p {
						d = b + 4
						c = q
					} else {
						r = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
						s = r&127 | q<<7
						if 0 <= r {
							d = b + 5
							c = s
						} else {
							t = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
							u = t&127 | s<<7
							if 0 <= t {
								d = b + 6
								c = u
							} else {
								v = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
								w = v&127 | u<<7
								if 0 <= v {
									d = b + 7
									c = w
								} else {
									C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
									d = b + 8
									c = C&127 | w<<7
								}
							}
						}
					}
				}
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(c)
	x = d + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = x
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(c) <= uint32(D) {
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(c)
		y = x - l1 + c
		if y&65532 != 0 {
			z = y
		} else {
			z = 4
		}
		*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(z)
		return
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	G = *(*int32)(unsafe.Add(a, uint32(F)+40))
	H = base.I32_rem_u_s(E-e, G-4)
	A = e + H
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if I < A {
		f = e
	} else {
		f = A
	}
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(f)
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = J + f - l1 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(K)
	return
}
func Fn16550(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, f, D, g, E, F, G, H, e, h, i, I, J int32
	var K, L, N, O, P, Q, R, S int32
	var j int64
	_, _, _, _ = x, z, N, P
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if d == 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(l) <= uint32(d) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(n) <= uint32(d) {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if uint32(d) < uint32(p) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	D = Fn18585(m, f)
	a = m.M
	b = m.StepsLeft
	g = D + 1
	j = base.I64_extend_i32_u(g)
	if c != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	G = Fn16244(m, j)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
k:
	h = 0
	if base.B2i32(e == h)|base.B2i32(g == h) == h {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[167]))
	if I != 0 {
		goto n
	}
o:
	R = *(*int32)(unsafe.Add(a, _consts[168]))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto g
c:
	t = *(*int32)(unsafe.Add(a, _consts[167]))
	if t != 0 {
		goto p
	}
q:
	B = *(*int32)(unsafe.Add(a, _consts[168]))
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if r == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn16238(m, c, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(c)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = d
	goto b
a:
	m.StepsLeft = b
	return
p:
	u = *(*int32)(unsafe.Add(a, _consts[169]))
	m.StepsLeft = b - 1
	v = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 13710252
	y = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = y - v
	z = 13710288
	A = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = A - 1
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto e
j:
	m.StepsLeft = b - 1
	E = Fn16258(m, c, j)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
	goto k
l:
	base.MemoryCopy(m, e, f, g)
	goto m
n:
	J = *(*int32)(unsafe.Add(a, _consts[169]))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 13710252
	O = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = O - K
	P = 13710288
	Q = *(*int32)(unsafe.Add(a, _consts[171]))
	*(*int32)(unsafe.Add(a, _consts[171])) = Q - 1
	goto o
}
func Fn16632(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var n, ac, c, h, o, y, z, A, B, p, C, f, D, d, q, i int32
	var r, s, E, F, G, H, I, J, K, L, N, O, P, Q, j, t int32
	var u, R, g, S, e, v, k, w, x, T, U, V, W, ad, l, X int32
	var Y, Z, aa, ab int64
	n = 0
	ac = m.G0
	c = ac - 176
	m.G0 = c
	base.MemoryFill(m, c, n, int32(160))
	if l0 != 0 {
		goto b
	}
	Q = n
c:
	j = Q
	t = 1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = *(*int32)(unsafe.Add(b, uint32(c+t<<2)))
	if u == 0 {
		l = j
		goto a
	}
	if j == 0 {
		goto e
	}
	R = u
	g = j
	S = c + 160
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = *(*int64)(unsafe.Add(b, uint32(g)))
	v = R
	w = S
	e = v
	k = w
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ab = *(*int64)(unsafe.Add(b, uint32(e)))
	if aa <= ab {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = e
	U = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if U != 0 {
		v = U
		w = e
		e = v
		k = w
		goto g
	}
	V = g
	W = e
i:
	*(*int32)(unsafe.Add(b, uint32(W)+8)) = V
	ad = *(*int32)(unsafe.Add(b, uint32(c)+168))
	l = ad
a:
	X = t + 1
	if X != 40 {
		j = l
		t = X
		goto d
	}
	m.G0 = c + 176
	m.StepsLeft = a
	return l
b:
	h = l0
	o = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(h)+8))
	z = 0
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = z
	if o == z {
		goto k
	}
	A = h
	B = o
	p = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = A
	f = B
	D = c + 160
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = *(*int64)(unsafe.Add(b, uint32(f)))
	q = C
	r = D
	d = q
	i = r
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = *(*int64)(unsafe.Add(b, uint32(d)))
	if Y <= Z {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = d
	F = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if F != 0 {
		q = F
		r = d
		d = q
		i = r
		goto n
	}
	G = f
	H = d
p:
	*(*int32)(unsafe.Add(b, uint32(H)+8)) = G
	I = *(*int32)(unsafe.Add(b, uint32(c)+168))
	*(*int32)(unsafe.Add(b, uint32(c+p<<2))) = 0
	J = p + 1
	K = c + J<<2
	L = *(*int32)(unsafe.Add(b, uint32(K)))
	if L != 0 {
		A = I
		B = L
		p = J
		goto l
	}
	N = I
	O = K
q:
	*(*int32)(unsafe.Add(b, uint32(O))) = N
	P = *(*int32)(unsafe.Add(b, uint32(c)))
	if y != 0 {
		h = y
		o = P
		goto j
	}
	Q = P
	goto c
k:
	N = h
	O = c
	goto q
o:
	if Y < Z {
		goto r
	}
	s = i
s:
	E = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if E != 0 {
		C = d
		f = E
		D = s
		goto m
	}
	G = d
	H = s
	goto p
r:
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = f
	s = f
	goto s
e:
	l = u
	goto a
h:
	if aa < ab {
		goto t
	}
	x = k
u:
	T = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if T != 0 {
		R = e
		g = T
		S = x
		goto f
	}
	V = e
	W = x
	goto i
t:
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = g
	x = g
	goto u
}
func Fn16699(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, i, Q, R, j, S, T, z, U, V, W, c, p, e, A, q int32
	var X, r, k, B, Y, C, s, f, D, E, Z, F, l, aa, ab, ac int32
	var G, d, ad, ae, af, ag, ah, ai, aj, t, u, g, ak, v, al, w int32
	var x, H, I, n, am, h, y, J, K, L, an, o int32
	var ao, N, O int64
	P = m.G0
	i = P - 16
	m.G0 = i
	ao = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if int64(1)<<(uint(ao)%64)&281474976776193 == 0 {
		o = 0
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn16354(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if j&2 == 0 {
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if S != 1 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = T
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	A = e & 15
	if 12 < uint32(A) {
		goto a
	}
	q = int32(uint32(e) >> 4)
	if 192 <= uint32(e) {
		goto l
	}
	r = q
	k = 1
m:
	B = r & 255
	N = base.I64_extend_i32_u(k) + base.I64_extend_i32_u(r)&255
	if uint64(N) <= uint64(base.I64_extend_i32_u(c)) {
		h = B
		y = k
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint64(N) <= uint64(base.I64_extend_i32_u(c-Y)) {
		h = B
		y = k
		goto e
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	o = 0
c:
	m.G0 = i + 16
	m.StepsLeft = b
	return o
g:
	m.StepsLeft = b
	return 0
h:
	if j&16 != 0 {
		goto n
	}
	if j&1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	V = Fn16357(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto g
	}
	c = V
	goto d
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j&1024 == 0 {
		c = z
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = U + z
	goto d
e:
	if h != 0 {
		goto o
	}
	J = 0
p:
	if base.B2i32(h+y != c)|J != 0 {
		goto a
	}
	K = 1
	if base.B2i32(e&223 != 91)&base.B2i32(uint32((e-58)&255) < 246)|base.B2i32(7 < uint32(h)) != 0 {
		o = K
		goto c
	}
	L = 0
	m.StepsLeft = b - 1
	an = Fn16712(m, l1, L, c, 1)
	a = m.M
	b = m.StepsLeft
	if an == L {
		o = K
		goto c
	}
	goto a
q:
	C = 0
	s = i + 12
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch q - 13 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	G = 8
	if uint32(f) <= uint32(G) {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if ad != 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if ae != 0 {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if af != 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if ag != 0 {
		w = 0
		x = C
		goto i
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	t = ah<<16 | ai<<24 | aj<<8
	u = G + d
	g = 9
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = t | ak
	O = base.I64_extend_i32_u(g) + (base.I64_extend_i32_u(v) + base.I64_extend_i32_u(C))
	if uint64(O) <= uint64(base.I64_extend_i32_u(f)) {
		w = g
		x = v
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint64(base.I64_extend_i32_u(f-al)) < uint64(O) {
		goto f
	}
	w = g
	x = v
i:
	*(*int32)(unsafe.Add(a, uint32(s))) = x
	n = w
k:
	if n == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	h = am
	y = n
	goto e
l:
	if q != 12 {
		goto q
	}
	if c == 1 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	r = X
	k = 2
	goto m
b:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	n = I
	goto k
f:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	n = H
	goto k
s:
	F = 4
	if uint32(f) <= uint32(F) {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	t = aa<<16 | ab<<24 | ac<<8
	u = F + l
	g = 5
	goto j
r:
	D = 2
	if uint32(f) <= uint32(D) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	t = Z << 8
	u = D + E
	g = 3
	goto j
o:
	J = base.B2i32(uint32(A) <= 2)
	goto p
}
func Fn16721(m *base.Module, l0 int32, l1 int32) int32 {
	n := m.StepsLeft
	a := m.M
	var h, aw, d, e, Q, R, r, S, ax, s, o, T, ay, t, i, U int32
	var V, az, W, X, u, aA, aB, aC, Y, Z, f, aD, aE, aF, aG, aH int32
	var aI, aJ, v, w, j, aK, x, aL, y, z, aa, ab, A, aM, p, B int32
	var C, ac, ad, b, q, ae, D, af, aN, E, F, aO, ag, G, k, ah int32
	var ai, aP, aj, ak, H, aQ, aR, aS, al, am, g, aT, aU, aV, aW, aX int32
	var aY, aZ, I, J, l, a0, K, a1, L, N, an, ao, O, a2, ap, P int32
	var aq, ar, c int32
	var as, at, au, av int64
	h = 0
	aw = m.G0
	d = aw - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) <= uint32(l1) {
		c = h
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+l1))))
	r = int32(uint32(R) >> 4)
	if 192 <= uint32(R) {
		goto n
	}
	s = r
	o = 1
o:
	T = s & 255
	as = base.I64_extend_i32_u(o) + (base.I64_extend_i32_u(l1) + base.I64_extend_i32_u(s)&255)
	if uint64(as) <= uint64(base.I64_extend_i32_u(e)) {
		p = o
		B = T
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(as) <= uint64(base.I64_extend_i32_u(e-ay)) {
		p = o
		B = T
		goto d
	}
	c = h
a:
	m.G0 = d + 16
	m.StepsLeft = n
	return c
d:
	if p == 0 {
		c = h
		goto a
	}
	C = l1 + p
	ac = C + B
	if uint32(ac) <= uint32(C) {
		c = h
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = C
	q = 1
p:
	n--
	if n < 0 {
		n = base.StepsOut(m, n)
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+ad))))
	D = int32(uint32(ae) >> 4)
	if uint32(ae) < 192 {
		goto q
	}
	if D != 12 {
		goto r
	}
	af = b + 1
	if uint32(e) <= uint32(af) {
		c = q
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(af+ad))))
	E = aN
	F = 2
s:
	au = base.I64_extend_i32_u(F) + (base.I64_extend_i32_u(b) + base.I64_extend_i32_u(E)&255)
	if uint64(base.I64_extend_i32_u(e)) < uint64(au) {
		goto t
	}
u:
	ag = E & 255
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	ap = ag
	P = F
v:
	aq = q + 1
	if P != 0 {
		goto w
	}
g:
	c = aq - 1
	goto a
x:
	t = d + 12
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch r - 13 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	Y = l1 + 8
	if uint32(i) <= uint32(Y) {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Z + l1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if aD != 0 {
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if aE != 0 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	if aF != 0 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if aG != 0 {
		y = 0
		z = 0
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	v = aH<<16 | aI<<24 | aJ<<8
	w = Y + Z
	j = 9
i:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	x = v | aK
	at = base.I64_extend_i32_u(j) + (base.I64_extend_i32_u(x) + base.I64_extend_i32_u(l1))
	if uint64(at) <= uint64(base.I64_extend_i32_u(i)) {
		y = j
		z = x
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(i-aL)) < uint64(at) {
		goto e
	}
	y = j
	z = x
h:
	*(*int32)(unsafe.Add(a, uint32(t))) = z
	A = y
j:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = A
	B = aM
	goto d
n:
	if r != 12 {
		goto x
	}
	S = l1 + 1
	if uint32(e) <= uint32(S) {
		c = h
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(S+Q))))
	s = ax
	o = 2
	goto o
b:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	A = ab
	goto j
e:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	A = aa
	goto j
z:
	W = l1 + 4
	if uint32(i) <= uint32(W) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = X + l1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	v = aA<<16 | aB<<24 | aC<<8
	w = W + X
	j = 5
	goto i
y:
	U = l1 + 2
	if uint32(i) <= uint32(U) {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1+V+1))))
	v = az << 8
	w = U + V
	j = 3
	goto i
r:
	G = d + 12
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch D - 13 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	al = b + 8
	if uint32(k) <= uint32(al) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = am + b
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if aT != 0 {
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if aU != 0 {
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if aV != 0 {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if aW != 0 {
		L = 0
		N = 0
		goto k
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	I = aX<<16 | aY<<24 | aZ<<8
	J = al + am
	l = 9
l:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = I | a0
	av = base.I64_extend_i32_u(l) + (base.I64_extend_i32_u(K) + base.I64_extend_i32_u(b))
	if uint64(av) <= uint64(base.I64_extend_i32_u(k)) {
		L = l
		N = K
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(k-a1)) < uint64(av) {
		goto f
	}
	L = l
	N = K
k:
	*(*int32)(unsafe.Add(a, uint32(G))) = N
	O = L
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = a2
	P = O
	goto v
q:
	E = D
	F = 1
	goto s
t:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(e-aO)) < uint64(au) {
		c = q
		goto a
	}
	goto u
c:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = ao
	O = ao
	goto m
f:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = an
	O = an
	goto m
B:
	aj = b + 4
	if uint32(k) <= uint32(aj) {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = ak + b
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(H+3))))
	I = aQ<<16 | aR<<24 | aS<<8
	J = aj + ak
	l = 5
	goto l
A:
	ah = b + 2
	if uint32(k) <= uint32(ah) {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b+ai+1))))
	I = aP << 8
	J = ah + ai
	l = 3
	goto l
w:
	ar = b + P + ap
	if uint32(ar) < uint32(ac) {
		b = ar
		q = aq
		goto p
	}
	goto g
	goto g
}
func Fn16842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, b, j, k, d, e, l, n, o, p, f, q, r, s, t, g int32
	var u, v, w, x, h, y, z, A, B int32
	i = m.G0
	b = i - 160
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = *(*int32)(unsafe.Add(a, uint32(k+l1<<4)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	m.StepsLeft = c - 1
	e = Fn16264(m, 24, b+128, 8756819, b+112)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	o = Fn16404(m, n, e, d)
	a = m.M
	c = m.StepsLeft
	if o != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	m.StepsLeft = c - 1
	f = Fn16264(m, 24, e, 8756819, b+80)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	s = Fn16404(m, r, f, d)
	a = m.M
	c = m.StepsLeft
	if s != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	m.StepsLeft = c - 1
	g = Fn16264(m, 24, f, 8756819, b+48)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	w = Fn16404(m, v, g, d)
	a = m.M
	c = m.StepsLeft
	if w != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	m.StepsLeft = c - 1
	h = Fn16264(m, 24, g, 8756819, b+16)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = c - 1
	A = Fn16404(m, z, h, d)
	a = m.M
	c = m.StepsLeft
	if A != 0 {
		goto i
	}
b:
	m.G0 = b + 160
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	m.StepsLeft = c - 1
	Fn16825(m, l0, 8803878, b+96)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	m.StepsLeft = c - 1
	Fn16825(m, l0, 8803878, b - -64)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	m.StepsLeft = c - 1
	Fn16825(m, l0, 8803878, b+32)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	m.StepsLeft = c - 1
	Fn16825(m, l0, 8803878, b)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16843(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, h, E, u, v, c, w, F, G, i, x, d, j, f, H, k int32
	var I, l, y, n, o, p, z, J, K, A, e, B, g, L, N, O int32
	var P, Q, R, S, q, r, s, C, T, U, D int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t != 0 {
		goto d
	}
	h = l0
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+27)))
	if E&8 != 0 {
		goto f
	}
	c = 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	i = *(*int32)(unsafe.Add(a, uint32(G)+28))
	x = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if x != 0 {
		goto h
	}
	g = w
i:
	if c == 0 {
		goto j
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if L == 151 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if P == Q {
		goto c
	}
	m.StepsLeft = b
	return g
d:
	h = t
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if u != 0 {
		goto l
	}
	v = 0
m:
	c = v
	goto g
l:
	v = u + 8
	goto m
h:
	d = w
	j = x
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if H != 0 {
		e = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+28))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if k != I {
		e = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if y != 0 {
		goto o
	}
	if l|base.B2i32(i == k) != 0 {
		e = d
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = d
	e = f
a:
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B != 0 {
		d = e
		j = B
		goto n
	}
	g = e
	goto i
o:
	if l == 0 {
		e = d
		goto a
	}
	n = l
	o = y
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if p == z {
		goto r
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[172]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[172]))))
	if J != K {
		e = d
		goto a
	}
s:
	A = 1
	n = n + A
	o = o + A
	goto q
r:
	if p != 0 {
		goto s
	}
	if i != k {
		goto p
	}
	e = d
	goto a
j:
	m.StepsLeft = b
	return g
c:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = R
	r = S
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if s == C {
		goto u
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[172]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[172]))))
	if T == U {
		goto b
	}
	m.StepsLeft = b
	return g
k:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	goto c
b:
	D = 1
	q = q + D
	r = r + D
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	m.StepsLeft = b
	return c
u:
	if s == 0 {
		goto v
	}
	goto b
	goto b
}
func Fn16970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, l, g, C, n, o, p, h, q, D, r, s, t, E, F int32
	var c, G, u, v, w, i, x, H, j, I, f, y, z, k, J, K int32
	var L, N, A, O, P, Q, R, S, T, e, U int32
	B = m.G0
	d = B - 16
	m.G0 = d
	l = l1 + 52
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if C&1 != 0 {
		goto d
	}
	s = l
e:
	t = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	m.StepsLeft = b - 1
	c = Fn16392(m, l0, t, E, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		e = t
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if v == 0 {
		goto f
	}
	w = -1
	i = u + 12
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = w + 1
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if v != H {
		w = x
		i = i + 16
		goto g
	}
	j = x
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	I = *(*int32)(unsafe.Add(a, uint32(u+j<<4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = I
	f = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if y == 2 {
		goto i
	}
	z = f
j:
	if y == 1 {
		goto k
	}
	k = z
l:
	if k != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	L = Fn16964(m, l0, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		e = f
		goto b
	}
	if l4 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(A)+372))
	if O == 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(A)+201)))
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	S = Fn16809(m, l0, 26, Q, R, 0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		e = f
		goto b
	}
c:
	e = c
b:
	m.StepsLeft = b - 1
	Fn16639(m, g, l1)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		goto n
	}
	p = -1
	h = n + 12
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = p + 1
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D != o {
		p = q
		h = h + 16
		goto o
	}
	r = q
p:
	s = n + r<<4
	goto e
n:
	r = -32768
	goto p
a:
	m.StepsLeft = b
	return 0
f:
	j = -32768
	goto h
i:
	z = 8414880
	goto j
k:
	k = 8679642
	goto l
m:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = 8633895
	m.StepsLeft = b - 1
	Fn16295(m, l0, 8933353, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn16975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, c, e, z, f, o, A, B, p, C, q, D, r, E, s int32
	var i, j, F, k, G, t, h, d, H, I, J, K, u, L, v, N int32
	var w, x, g, O, y int32
	l = l3
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if n != 0 {
		goto e
	}
	c = l0
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < e {
		goto g
	}
	r = e<<4 + 16
	if e != 0 {
		goto h
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = s
	i = r
	j = s
b:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	k = Fn16558(m, F, j, base.I64_extend_i32_s(i))
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = k
	if k != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if I != 0 {
		goto a
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < K {
		goto j
	}
k:
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+316)) = uint16(u)
	L = *(*int32)(unsafe.Add(a, uint32(d)+312))
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = L + 1
	v = *(*int32)(unsafe.Add(a, uint32(d)+280))
	if v == u {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16295(m, v, 8395119, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+280))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 7
	x = *(*int32)(unsafe.Add(a, uint32(w)+164))
	if x == 0 {
		goto a
	}
	g = x
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 7
	O = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = O + 1
	y = *(*int32)(unsafe.Add(a, uint32(g)+164))
	if y != 0 {
		g = y
		goto l
	}
a:
	m.StepsLeft = b
	return
e:
	c = n
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)+200))
	f = z
	o = e
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A != l1 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if B != l2 {
		goto d
	}
	p = f + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(base.B2i32(C|l != 0))
	m.StepsLeft = b
	return
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)+200))
	i = e<<4 + 16
	j = D
	goto b
d:
	q = o - 1
	if q != 0 {
		f = f + 16
		o = q
		goto m
	}
	goto n
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)+200))
	i = r
	j = E
	goto b
c:
	m.StepsLeft = b
	return
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = t + 1
	h = k + t<<4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l4
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	m.StepsLeft = b
	return
j:
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = 1
	goto k
}
func Fn16999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, o, c, f, g, p, q, h, j, r, s, t, k, u, v, w int32
	var i, x, y, z, A, d, e, l, B, C, D int32
	m.StepsLeft = a - 1
	n = Fn16989(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n != 0 {
		goto e
	}
f:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	m.StepsLeft = a
	return base.B2i32(D != 122)
c:
	m.StepsLeft = a
	return 0
e:
	c = l1
	f = l4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = 0
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch p - 19 {
	case 0, 96:
		goto h
	default:
		d = g
	case 30:
		goto i
	case 31:
		goto j
	case 34, 35, 36, 37, 38, 39, 85, 86, 87, 88, 89, 93:
		goto k
	case 84, 90, 91, 92:
		i = f
		goto d
	case 95, 154, 155, 162:
		e = f
		goto a
	case 156:
		goto l
	}
b:
	m.StepsLeft = a
	return d
a:
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	B = Fn16989(m, l0, l, l2, l3)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 0 {
		c = l
		f = e
		goto g
	}
	goto f
h:
	e = 1
	goto a
l:
	if f != 0 {
		d = g
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if A == 45 {
		e = 1
		goto a
	}
	d = g
	goto b
d:
	x = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	y = Fn16999(m, l0, x, l2, l3, i)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == 0 {
		e = i
		goto a
	}
	m.StepsLeft = a
	return 1
k:
	i = 1
	goto d
i:
	if f != 0 {
		d = g
		goto b
	}
	h = 1
	j = *(*int32)(unsafe.Add(b, uint32(c)+20))
	r = *(*int32)(unsafe.Add(b, uint32(j)+8))
	m.StepsLeft = a - 1
	s = Fn16999(m, l0, r, l2, l3, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s != 0 {
		d = h
		goto b
	}
	k = 1
	u = *(*int32)(unsafe.Add(b, uint32(j)+24))
	m.StepsLeft = a - 1
	v = Fn16999(m, l0, u, l2, l3, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if v == 0 {
		e = k
		goto a
	}
	d = h
	goto b
j:
	if f == 0 {
		goto m
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+5)))
	if q&16 != 0 {
		d = g
		goto b
	}
	e = 1
	goto a
m:
	e = 1
	goto a
}
func Fn17038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, F, k, g, l, n, G, H, o, I, J, p, q, K, r int32
	var L, N, O, s, t, u, P, Q, R, S, T, U, h, i, V, v int32
	var w, j, x, W, d, X, y, Y, z, A, B, C, Z, c, D, aa int32
	var ab, ac int32
	var E int64
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	F = *(*int32)(unsafe.Add(b, uint32(f)))
	if e < F {
		goto f
	}
g:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+5)))
	if N&16 != 0 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if 58 < uint32(s) {
		goto i
	}
	E = base.I64_extend_i32_u(s)
	t = base.I32_wrap_i64(int64(base.Ui64(int64(576029743745859584)) >> (uint(E) % 64)))
	u = base.I32_wrap_i64(int64(base.Ui64(int64(7212796278210559)) >> (uint(E) % 64)))
j:
	P = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	Q = Fn17070(m, l0, P)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	m.StepsLeft = a - 1
	T = Fn17070(m, l0, S)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = Q | T
	i = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if i == 0 {
		c = h
		goto c
	}
	V = *(*int32)(unsafe.Add(b, uint32(i)))
	if V <= 0 {
		c = h
		goto c
	}
	v = h
	w = i
	j = 8
	x = e
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = *(*int32)(unsafe.Add(b, uint32(w+j)))
	m.StepsLeft = a - 1
	d = Fn17070(m, l0, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d&2 != 0 {
		goto l
	}
	y = d
m:
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if Y != 50 {
		goto n
	}
	z = y
o:
	A = v | z
	B = x + 1
	C = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	Z = *(*int32)(unsafe.Add(b, uint32(C)))
	if B < Z {
		v = A
		w = C
		j = j + 16
		x = B
		goto k
	}
	c = A
c:
	if c&1 == 0 {
		goto b
	}
	if t&1 != 0 {
		goto p
	}
	if c&2 == 0 {
		goto b
	}
q:
	aa = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+20)) = uint16(aa)
	m.StepsLeft = a
	return 2
f:
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	g = f + 8
	l = e
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = *(*int32)(unsafe.Add(b, uint32(g)))
	m.StepsLeft = a - 1
	G = Fn16989(m, 0, l1, n, -1)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 1 < uint32(G) {
		goto d
	}
	m.StepsLeft = a - 1
	o = Fn16431(m, k, n)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o != 0 {
		q = o
		goto e
	}
	J = *(*int32)(unsafe.Add(b, uint32(k)))
	p = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if p != 0 {
		q = p
		goto e
	}
	m.StepsLeft = a
	return 1
d:
	r = l + 1
	L = *(*int32)(unsafe.Add(b, uint32(f)))
	if r < L {
		g = g + 16
		l = r
		goto r
	}
	goto g
a:
	m.StepsLeft = a
	return 0
e:
	K = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if K != 10734 {
		goto d
	}
	m.StepsLeft = a
	return 1
h:
	O = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+20)) = uint16(O)
	m.StepsLeft = a
	return 2
i:
	t = 0
	u = 1
	goto j
l:
	y = d | 4
	goto m
n:
	z = d
	goto o
b:
	m.StepsLeft = a - 1
	ab = Fn16790(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = a
	return ab
p:
	D = 12
	if (u|base.B2i32(c&D != D))&1 == 0 {
		goto q
	}
	goto b
	goto b
}
func Fn17083(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, k, x, n, o, y, p, z, A, B, C, q, D, E, f, g int32
	var r, c, s, t, u, d, h, i, F, l, G, j, v, H, I, w int32
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	e = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 176 {
		goto h
	}
	n = k
i:
	o = n & 255
	if o != 177 {
		goto j
	}
	p = l0
k:
	z = *(*int32)(unsafe.Add(a, uint32(p)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A < 2 {
		f = l0
		goto d
	}
	if k != 139 {
		goto l
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = C
n:
	D = *(*int32)(unsafe.Add(a, uint32(q)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D+e<<4)+8))
	f = E
d:
	m.StepsLeft = b - 1
	g = Fn16909(m, f)
	a = m.M
	b = m.StepsLeft
	r = l2 + e
	c = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	s = 65
	if base.B2i32(c < s)|base.B2i32(g < s) == 0 {
		goto o
	}
	if g < 65 {
		goto p
	}
	u = g
q:
	if base.B2i32(u&-65 == 1)|base.B2i32(c == 65) != 0 {
		goto b
	}
r:
	d = f
	h = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 2 <= uint32(i-173) {
		goto t
	}
	if i == 174 {
		goto u
	}
	v = h
v:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d = H
	h = v
	goto s
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	n = x
	goto i
j:
	if o != 139 {
		f = l0
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = y
	goto k
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if B != 139 {
		q = l0
		goto n
	}
	goto m
a:
	w = e + 1
	if w != l1 {
		e = w
		goto g
	}
	goto f
b:
	I = 65
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(I)
	goto a
o:
	if c == 65 {
		goto b
	}
	t = 67
	if base.B2i32(uint32(c) < uint32(t))&base.B2i32(uint32(g) < uint32(t)) == 0 {
		goto r
	}
	goto b
p:
	u = c
	goto q
t:
	if i == 176 {
		goto w
	}
	l = i
x:
	switch l - 154 {
	case 0, 2:
		goto y
	case 1:
		goto z
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto a
	case 14:
		goto A
	default:
	}
	if l != 118 {
		goto a
	}
	j = base.B2i32(h == 0) & base.B2i32(c == 66)
c:
	if j == 0 {
		goto a
	}
	goto b
w:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	l = F
	goto x
A:
	if c < 67 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d)+32)))
	j = int32(uint32(G) >> 15)
	goto c
z:
	j = h ^ 1
	goto c
y:
	j = base.B2i32(66 < c)
	goto c
u:
	v = 1
	goto v
}
func Fn17145(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, q, r, e, f, s int64
	var c, d, t, u, v, o, h, w, x, y, z, p, A, B, C, j int32
	var D, E, F, k, G, H, I, J, i, K, L, N, O int32
	var l, P, Q, g float64
	_, _ = z, B
	n = 0
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d&63)+uint32(_consts[173]))))
	switch t - 1 {
	case 0:
		goto e
	default:
	case 4:
		goto f
	}
	if d&8 != 0 {
		goto g
	}
	if d&36 != 0 {
		goto h
	}
	if d&18 == 0 {
		g = float64(0)
		goto c
	}
	m.StepsLeft = b - 1
	Q = Fn16250(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = Q
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if K&144 != 0 {
		goto i
	}
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(N)
j:
	if base.F64_eq(g, g) != 0 {
		goto k
	}
l:
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if G&144 != 0 {
		goto m
	}
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(I)
	m.StepsLeft = b
	return
e:
	if d&36 != 0 {
		goto n
	}
	if d&8 != 0 {
		goto o
	}
	if d&18 == 0 {
		f = n
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 0 {
		f = n
		goto b
	}
	v = m.G0
	o = 16
	h = v - o
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	m.StepsLeft = b - 1
	z = Fn16391(m, w, h+8, x, y)
	a = m.M
	b = m.StepsLeft
	r = *(*int64)(unsafe.Add(a, uint32(h)+8))
	m.G0 = h + o
	e = r
d:
	if 0 <= e {
		f = e
		goto b
	}
	if e != int64(-9223372036854775807-1) {
		goto p
	}
q:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	B = Fn16299(m, A, 8413906, -1, p, -1)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if D&144 != 0 {
		goto r
	}
	F = 4
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(j))) = f
	m.StepsLeft = b
	return
p:
	f = 0 - e
	goto b
n:
	q = *(*int64)(unsafe.Add(a, uint32(c)))
	e = q
	goto d
o:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(l, float64(-9.223372036854775e+18)) != 0 {
		goto q
	}
	if base.F64_gt(l, float64(9.223372036854775e+18)) != 0 {
		f = 9223372036854775807
		goto b
	}
	e = base.I64_trunc_sat_f64_s(l)
	goto d
a:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	Fn16298(m, j, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	m.StepsLeft = b - 1
	Fn16300(m, k)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	g = P
	goto c
h:
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	g = base.F64_convert_i64_s(s)
	goto c
i:
	m.StepsLeft = b - 1
	Fn16300(m, i)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
k:
	O = 8
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(O)
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_abs(g)
	goto l
}
func Fn17243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, f, s, d, t, h, k, e, l, n, u, v, w, x, c, y int32
	var z, i, o, j, A, p, B, C, g, D, q, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T int32
	_, _, _ = F, L, O
	r = m.G0
	f = r - 16
	m.G0 = f
	if l1 <= 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(l2)))
	m.StepsLeft = a - 1
	d = Fn17244(m, l0, s, base.B2i32(l1 != 1))
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	if l1 == 1 {
		goto d
	}
	h = l2 + 4
	k = l1 - 1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(h)))
	if e == 0 {
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(b, uint32(e)+16)))
	n = 514
	if l&n != n {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(e)+18)))
	if u != 1 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)+8))
	c = v
g:
	if c == 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if y != 36 {
		goto h
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if z == 0 {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(b, uint32(d)+40)) = i
	o = 1
	*(*uint8)(unsafe.Add(b, uint32(d)+39)) = uint8(o)
	m.StepsLeft = a - 1
	j = Fn16703(m, d, i, c+o, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if base.B2i32(4294967291 <= uint32(j))&base.B2i32(j != -2) == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn16714(m, l0, c, j)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.StepsLeft = a - 1
	Fn16739(m, d)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	m.G0 = f + 16
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
h:
	*(*int32)(unsafe.Add(b, uint32(f))) = c
	m.StepsLeft = a - 1
	g = Fn16263(m, 8804201, f)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if g != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn16364(m, l0)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	m.StepsLeft = a - 1
	Fn17245(m, l0, d)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
e:
	if l&1 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	w = Fn16251(m, e, 1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto g
i:
	p = k - 1
	if p == 0 {
		goto d
	}
	h = h + 4
	k = p
	goto f
j:
	q = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = q
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	F = Fn16299(m, E, g, -1, q, -1)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, _consts[167]))
	if H != 0 {
		goto k
	}
l:
	Q = *(*int32)(unsafe.Add(b, _consts[168]))
	m.StepsLeft = a - 1
	m.T0[Q].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
k:
	I = *(*int32)(unsafe.Add(b, _consts[169]))
	m.StepsLeft = a - 1
	J = m.T0[I].(func(*base.Module, int32) int32)(m, g)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 13710252
	N = *(*int32)(unsafe.Add(b, _consts[170]))
	*(*int32)(unsafe.Add(b, _consts[170])) = N - J
	O = 13710288
	P = *(*int32)(unsafe.Add(b, _consts[171]))
	*(*int32)(unsafe.Add(b, _consts[171])) = P - 1
	goto l
}
func Fn17559(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*uint8)(unsafe.Add(a, _consts[174])) = uint8(h)
	q = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	if q == h {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, _consts[176]))
	if c != 0 {
		goto f
	}
g:
	L = 1
	*(*uint8)(unsafe.Add(a, _consts[177])) = uint8(L)
	m.StepsLeft = b
	return 0
d:
	r = 0
	*(*uint8)(unsafe.Add(a, _consts[178])) = uint8(r)
	m.StepsLeft = b - 1
	Fn4598(m, 13710980)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[179])) = 8
	m.StepsLeft = b - 1
	Fn4598(m, 13710932)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[180])) = 8
	m.StepsLeft = b - 1
	Fn4598(m, 13710888)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = 8
	i = 0
	*(*int32)(unsafe.Add(a, _consts[182])) = i
	v = *(*int32)(unsafe.Add(a, _consts[183]))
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
	f = *(*int32)(unsafe.Add(a, _consts[183]))
	w = *(*int32)(unsafe.Add(a, _consts[184]))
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
	Fn4966(m, E)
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
	*(*uint8)(unsafe.Add(a, _consts[175])) = uint8(G)
	n = *(*int32)(unsafe.Add(a, _consts[185]))
	if n != 0 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, _consts[185])) = 0
	I = 0
	*(*uint8)(unsafe.Add(a, _consts[186])) = uint8(I)
	goto e
i:
	m.StepsLeft = b - 1
	Fn4966(m, f)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = 0
	goto c
j:
	m.StepsLeft = b - 1
	y = Fn3155(m, j, 3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[183]))
	g = A
	goto k
l:
	m.StepsLeft = b - 1
	B = Fn3155(m, k, 3)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[183]))
	l = D
	goto m
n:
	m.StepsLeft = b - 1
	Fn4966(m, n)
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
	Fn4966(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[176])) = 0
	goto g
p:
	m.StepsLeft = b - 1
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn17565(m *base.Module, l0 int32, l1 int32) {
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
	Fn17566(m, d+8, k, 0, 8993003)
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
	L = *(*int32)(unsafe.Add(a, _consts[78]))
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
	Fn671(m)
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
	Fn4505(m, n, 8455441, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = *(*int32)(unsafe.Add(a, _consts[187]))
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
	g = Fn5019(m, c, 1, e, 24)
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
	f = Fn5014(m, e&-8+24)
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
func Fn17610(m *base.Module, l0 int32, l1 int32) {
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
	Fn17567(m, d+8, A, B, C, D)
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
	Q = *(*int32)(unsafe.Add(a, _consts[78]))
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
	Fn671(m)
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
	Fn4505(m, n, 8455441, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = *(*int32)(unsafe.Add(a, _consts[187]))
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
	h = Fn5019(m, c, 1, e, 24)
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
	f = Fn5014(m, e&-8+24)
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
func Fn17648(m *base.Module, l0 int32, l1 int32) {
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
	Fn17566(m, d+8, l, A, 8993003)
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
	N = *(*int32)(unsafe.Add(a, _consts[78]))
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
	Fn671(m)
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
	Fn4505(m, o, 8455441, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(n)+16))
	y = *(*int32)(unsafe.Add(a, _consts[187]))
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
	g = Fn5019(m, c, 1, e, 24)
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
	f = Fn5014(m, e&-8+24)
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
func Fn17649(m *base.Module, l0 int32, l1 int32) {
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
	D = Fn710(m, C, 8943698, c+16)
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
	X = *(*int32)(unsafe.Add(a, _consts[188]))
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
	Fn4505(m, o, 8455441, o)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(n)+16))
	H = *(*int32)(unsafe.Add(a, _consts[187]))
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
	N = *(*int32)(unsafe.Add(a, _consts[187]))
	m.StepsLeft = b - 1
	O = Fn528(m, N, 0, 8922866, c)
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
	Fn181(m, l1, d, q, q, 0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
h:
	m.StepsLeft = b - 1
	Fn680(m, 1, 8500780, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
m:
	ac = *(*int32)(unsafe.Add(a, _consts[187]))
	m.StepsLeft = b - 1
	ad = Fn507(m, ac, 8578770, 0)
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
	Fn181(m, l1, d, aa, l, g)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn17756(m *base.Module, l0 int32, l1 int32) {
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
	N = Fn690(m, c, q)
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
	P = *(*int32)(unsafe.Add(a, _consts[189]))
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
	Fn673(m, s, u, r, v, t)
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
	U = Fn3245(m, k)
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
	at = *(*int32)(unsafe.Add(a, _consts[187]))
	m.StepsLeft = b - 1
	au = Fn528(m, at, 0, 8423178, g)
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
	Fn4505(m, T, 8455373, T)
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
	Fn672(m, A, A)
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
	d = *(*int32)(unsafe.Add(a, _consts[189]))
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
	Fn4505(m, W, 8455441, W)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
B:
	ax = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ay = *(*int32)(unsafe.Add(a, _consts[187]))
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
func Fn17767(m *base.Module, l0 int32, l1 int32) {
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
	Fn17704(m, d+8, A, B, 8993003)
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
	O = *(*int32)(unsafe.Add(a, _consts[78]))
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
	Fn671(m)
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
	Fn4505(m, n, 8455441, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = *(*int32)(unsafe.Add(a, _consts[187]))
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
	g = Fn5019(m, c, 1, e, 24)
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
	f = Fn5014(m, e&-8+24)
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
func Fn17789(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn3227(m)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	m.StepsLeft = b - 1
	Fn4499(m, 8192, 8731155, e)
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
	Fn4966(m, c)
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
	L = Fn4538(m, K+88, H)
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
	ak = *(*int32)(unsafe.Add(a, _consts[187]))
	m.StepsLeft = b - 1
	al = Fn507(m, ak, 8497969, 0)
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
	Fn4505(m, t, 8455441, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
t:
	S = *(*int32)(unsafe.Add(a, uint32(s)+16))
	T = *(*int32)(unsafe.Add(a, _consts[187]))
	if S == T {
		goto b
	}
	goto u
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn673(m, N, P, 0, O, Q)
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
	Fn672(m, u, u)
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
	Fn18598(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
g:
	m.StepsLeft = b - 1
	Fn17788(m, k, H, f+8, I, J, l0 - -64)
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
func Fn17874(m *base.Module, l0 int32, l1 int32) {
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
	Fn17814(m, d+8, A, i, 8993003)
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
	N = *(*int32)(unsafe.Add(a, _consts[78]))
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
	Fn671(m)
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
	Fn4505(m, n, 8455441, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	y = *(*int32)(unsafe.Add(a, _consts[187]))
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
	g = Fn5019(m, c, 1, e, 24)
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
	f = Fn5014(m, e&-8+24)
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
func Fn18113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	p = Fn18114(m, l0, l1, l3)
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
	g = Fn5017(m, l6, 8, 4)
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
	Fn4966(m, Y)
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
	Fn18108(m, l0)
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
	Fn4966(m, p)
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
	Fn4966(m, x)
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
	N = Fn5023(m, t)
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
	Q = Fn5024(m, v, P-v)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d+4))) = Q
	S = *(*int32)(unsafe.Add(b, _consts[96]))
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
	K = Fn18114(m, l0, t, J)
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
	Fn4966(m, T)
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
func Fn18140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn18136(m, l1, 0, t, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn18136(m, l2, 0, v, c+32)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn18136(m, l3, 0, x, c+48)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn18136(m, l4, 0, z, c - -64)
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
	d = Fn4999(m)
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
	Fn3240(m, f, G, H, g, 5, c, g, g)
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
	Fn4966(m, L)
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
	Fn4966(m, Q)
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
	Fn4966(m, U)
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
	Fn4966(m, Y)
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
func Fn18199(m *base.Module, l0 int32, l1 int32) {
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
	ad = Fn710(m, ac, 8473312, c)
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
	I = 8896995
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
	Fn685(m, 1)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto f
	}
	goto b
m:
	m.StepsLeft = b - 1
	Fn685(m, 2)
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
	L = 8482406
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
func Fn18254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn5058(m, 8482406)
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
	q = Fn5352(m, L, d+4)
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
	R = *(*int32)(unsafe.Add(b, _consts[120]))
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
	v = Fn5058(m, l3)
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
	Z = Fn5359(m, Y, c)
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
	Fn18231(m, l0, 2, 8991166)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(b, _consts[118]))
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
	ag = *(*int32)(unsafe.Add(b, _consts[118]))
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
	ai = *(*int32)(unsafe.Add(b, _consts[118]))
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
	A = Fn5072(m, z, l2)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ap = Fn18245(m, l0, A)
	b = m.M
	a = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(b, _consts[118]))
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
	F = Fn5072(m, n, 8853619)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn5072(m, F, l1)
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
	O = *(*int32)(unsafe.Add(b, _consts[118]))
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
	Fn18231(m, l0, 2, 8991166)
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
	Fn18231(m, l0, 2, 8991166)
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
	ak = Fn5058(m, l1)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	am = Fn5072(m, ak, 8853619)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = am
	goto q
}
func Fn18380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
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
	e = Fn18597(m, s)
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
	*(*int32)(unsafe.Add(b, _consts[35])) = 28
	m.StepsLeft = a
	return -1
e:
	q = p
	goto f
g:
	*(*int32)(unsafe.Add(b, _consts[35])) = 48
	m.StepsLeft = a
	return -1
h:
	*(*int32)(unsafe.Add(b, _consts[35])) = 48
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
	*(*int32)(unsafe.Add(b, _consts[35])) = 28
	d = -1
	goto c
l:
	if j != 76 {
		k = j
		goto d
	}
	m.StepsLeft = a - 1
	y = Fn18409(m, l3, c+8)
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
	*(*int32)(unsafe.Add(b, _consts[35])) = k
	d = -1
	goto c
o:
	t = 70
	goto p
m:
	B = *(*int32)(unsafe.Add(b, _consts[35]))
	if B == 27 {
		l = g
		u = h
		v = f
		goto n
	}
	m.StepsLeft = a
	return -1
}
func Fn18523(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, e, X, d, Y, Z, aa, ab, ac, t, u, v, ad, i, k, ae int32
	var w, x, y, z, l, A, n, f, g, j, B, af, C, D, E, F int32
	var c, G, H, I, ag, J, o, p, K, L, ah, N, ai, aj, O, P int32
	var Q, ak, R, S, al, h, T, U, am, an, q, V, r, s int32
	_, _ = ai, ak
	W = m.G0
	e = W - 32
	m.G0 = e
	X = 8768941
	d = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[190])))
	if Y == d&255 {
		goto e
	}
	Z = 8768942
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[191])))
	if aa == d&255 {
		f = Z
		g = 3
		goto a
	}
	ab = 8768943
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[192])))
	if ac == d&255 {
		f = ab
		g = 2
		goto a
	}
	t = 1
	u = 8768944
	v = d & 255
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[193])))
	if base.B2i32(v == ad)|1 == 0 {
		goto f
	}
	A = u
	n = t
g:
	if n == 0 {
		goto h
	}
	f = A
	g = n
a:
	j = f
	B = g
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if d&255 == af {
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
	c = Fn18597(m, 1144)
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
	I = Fn18577(m, l1, H)
	a = m.M
	b = m.StepsLeft
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ag == H {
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
	L = Fn18577(m, l1, K)
	a = m.M
	b = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ah == K {
		goto q
	}
	N = 0
r:
	if N != 0 {
		goto s
	}
	O = d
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
	al = m.G0
	h = al - 32
	m.G0 = h
	m.StepsLeft = b - 1
	T = Fn18409(m, l0, h+8)
	a = m.M
	b = m.StepsLeft
	if T != 0 {
		q = T
		goto b
	}
	U = 59
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if am != 2 {
		q = U
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if an&36 != 0 {
		q = U
		goto b
	}
	V = 1
w:
	m.G0 = h + 32
	if V == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 10
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 11950
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 11951
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 11952
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11953
	r = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = r
	if r != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, _consts[194])) = c
	s = c
c:
	m.G0 = e + 32
	m.StepsLeft = b
	return s
e:
	f = X
	g = 4
	goto a
f:
	i = u
	k = t
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	w = ae ^ v*16843009
	x = -2139062144
	if (16843008-w|w)&x != x {
		f = i
		g = k
		goto a
	}
	y = 4
	z = i + y
	l = k - y
	if 3 < uint32(l) {
		i = z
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
	*(*int32)(unsafe.Add(a, _consts[35])) = 28
	s = 0
	goto c
m:
	J = I
	goto n
o:
	if d == 114 {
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
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	m.StepsLeft = b - 1
	ai = Fn18391(m, l0, 2, e+16)
	a = m.M
	b = m.StepsLeft
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = aj
	goto t
u:
	P = 0
	m.StepsLeft = b - 1
	Q = Fn18391(m, l0, 3, P)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = Q | 1
	m.StepsLeft = b - 1
	ak = Fn18391(m, l0, 4, e)
	a = m.M
	b = m.StepsLeft
	goto D
b:
	*(*int32)(unsafe.Add(a, _consts[35])) = q
	V = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = c
	goto y
}
func Fn18749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	N = Fn697(m, p, d+12, x)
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
	Fn4625(m, h, e, 0)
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
	Fn673(m, k, n, 0, l, j)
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
	Fn672(m, r, 2)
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
	v = Fn4568(m, f)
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
	Fn4623(m, h, 152, e, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
	goto d
}
