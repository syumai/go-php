package p56

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p50"
	"math"
	"unsafe"
)

func Fn85(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, g, d, h, x, V, y, W, z, A, i, B, X, C, j int32
	var Y, k, l, D, Z, n, aa, E, F, G, ab, o, H, ac, ad, p int32
	var e, q, I, ae, J, af, K, L, r, N, ag, O, s, ah, t, u int32
	var P, ai, v, aj, Q, R, S, ak, w, T, al, am, an, ao, f int32
	U = m.G0
	c = U - 48
	m.G0 = c
	if l0 == 0 {
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ad != 9 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	an = Fn84(m, am, l1, l2)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	f = an
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
m:
	g = 0
	if l1 == g {
		f = g
		goto a
	}
	d = c + 44
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V != 1 {
		goto p
	}
	A = x
q:
	i = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if d != 0 {
		goto r
	}
s:
	if i == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = X + 16
e:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l == k {
		o = k
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if Z == 1 {
		G = D
		goto g
	}
	m.StepsLeft = b - 1
	n = Fn3189(m, l)
	a = m.M
	b = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch aa - 1 {
	case 0:
		G = n
		goto g
	case 1:
		goto t
	default:
		o = k
	}
f:
	H = o
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4472(m, 8594499, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	f = g
	goto a
c:
	j = 8762000
	goto e
h:
	C = 8762000
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	j = C
	goto e
o:
	if d != 0 {
		goto h
	}
	goto c
v:
	if d == 0 {
		goto c
	}
	goto h
p:
	m.StepsLeft = b - 1
	y = Fn3189(m, h)
	a = m.M
	b = m.StepsLeft
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = 1
	if uint32(z) < uint32((W-z)&255) {
		goto v
	}
	A = y
	goto q
r:
	if i != 0 {
		goto w
	}
	B = 8762000
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	goto s
w:
	B = 8665129
	goto x
g:
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	o = ab + 16
	goto f
t:
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if E != 0 {
		goto y
	}
	F = 8496529
z:
	H = F
	goto u
y:
	F = E + 16
	goto z
b:
	m.StepsLeft = b
	return 0
n:
	p = 0
	if l1 == p {
		f = p
		goto a
	}
	e = c + 44
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q == 0 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ae != 1 {
		goto B
	}
	L = I
C:
	r = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if e != 0 {
		goto D
	}
E:
	if r == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = ag + 16
i:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u == t {
		w = t
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ai == 1 {
		S = P
		goto k
	}
	m.StepsLeft = b - 1
	v = Fn3189(m, u)
	a = m.M
	b = m.StepsLeft
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch aj - 1 {
	case 0:
		S = v
		goto k
	case 1:
		goto F
	default:
		w = t
	}
j:
	T = w
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	m.StepsLeft = b - 1
	Fn4472(m, 8565534, c+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	f = p
	goto a
d:
	s = 8762000
	goto i
l:
	O = 8762000
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	s = O
	goto i
A:
	if e != 0 {
		goto l
	}
	goto d
H:
	if e == 0 {
		goto d
	}
	goto l
B:
	m.StepsLeft = b - 1
	J = Fn3189(m, q)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = 1
	if uint32(K) < uint32((af-K)&255) {
		goto H
	}
	L = J
	goto C
D:
	if r != 0 {
		goto I
	}
	N = 8762000
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	goto E
I:
	N = 8665129
	goto J
k:
	ak = *(*int32)(unsafe.Add(a, uint32(S)+8))
	w = ak + 16
	goto j
F:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if Q != 0 {
		goto K
	}
	R = 8496529
L:
	T = R
	goto G
K:
	R = Q + 16
	goto L
}
func Fn86(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, g, d, h, x, V, y, W, z, A, i, B, X, C, j int32
	var Y, k, l, D, Z, n, aa, E, F, G, ab, o, H, ac, ad, p int32
	var e, q, I, ae, J, af, K, L, r, N, ag, O, s, ah, t, u int32
	var P, ai, v, aj, Q, R, S, ak, w, T, al, am, an, ao, f int32
	U = m.G0
	c = U - 48
	m.G0 = c
	if l0 == 0 {
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ad != 9 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	an = Fn83(m, am, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	f = an
a:
	m.G0 = c + 48
	m.StepsLeft = b
	return f
m:
	g = 0
	if l1 == g {
		f = g
		goto a
	}
	d = c + 44
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V != 1 {
		goto p
	}
	A = x
q:
	i = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if d != 0 {
		goto r
	}
s:
	if i == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = X + 16
e:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l == k {
		o = k
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if Z == 1 {
		G = D
		goto g
	}
	m.StepsLeft = b - 1
	n = Fn3189(m, l)
	a = m.M
	b = m.StepsLeft
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch aa - 1 {
	case 0:
		G = n
		goto g
	case 1:
		goto t
	default:
		o = k
	}
f:
	H = o
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn4472(m, 8594499, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	f = g
	goto a
c:
	j = 8762000
	goto e
h:
	C = 8762000
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	j = C
	goto e
o:
	if d != 0 {
		goto h
	}
	goto c
v:
	if d == 0 {
		goto c
	}
	goto h
p:
	m.StepsLeft = b - 1
	y = Fn3189(m, h)
	a = m.M
	b = m.StepsLeft
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = 1
	if uint32(z) < uint32((W-z)&255) {
		goto v
	}
	A = y
	goto q
r:
	if i != 0 {
		goto w
	}
	B = 8762000
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	goto s
w:
	B = 8665129
	goto x
g:
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	o = ab + 16
	goto f
t:
	E = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if E != 0 {
		goto y
	}
	F = 8496529
z:
	H = F
	goto u
y:
	F = E + 16
	goto z
b:
	m.StepsLeft = b
	return 0
n:
	p = 0
	if l1 == p {
		f = p
		goto a
	}
	e = c + 44
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q == 0 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ae != 1 {
		goto B
	}
	L = I
C:
	r = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if e != 0 {
		goto D
	}
E:
	if r == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = ag + 16
i:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+44))
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u == t {
		w = t
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ai == 1 {
		S = P
		goto k
	}
	m.StepsLeft = b - 1
	v = Fn3189(m, u)
	a = m.M
	b = m.StepsLeft
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	switch aj - 1 {
	case 0:
		S = v
		goto k
	case 1:
		goto F
	default:
		w = t
	}
j:
	T = w
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	m.StepsLeft = b - 1
	Fn4472(m, 8565534, c+16)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	f = p
	goto a
d:
	s = 8762000
	goto i
l:
	O = 8762000
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	s = O
	goto i
A:
	if e != 0 {
		goto l
	}
	goto d
H:
	if e == 0 {
		goto d
	}
	goto l
B:
	m.StepsLeft = b - 1
	J = Fn3189(m, q)
	a = m.M
	b = m.StepsLeft
	af = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = 1
	if uint32(K) < uint32((af-K)&255) {
		goto H
	}
	L = J
	goto C
D:
	if r != 0 {
		goto I
	}
	N = 8762000
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	goto E
I:
	N = 8665129
	goto J
k:
	ak = *(*int32)(unsafe.Add(a, uint32(S)+8))
	w = ak + 16
	goto j
F:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if Q != 0 {
		goto K
	}
	R = 8496529
L:
	T = R
	goto G
K:
	R = Q + 16
	goto L
}
func Fn121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, k, l, f, n, o, p, c, q, r, s, g, t, u, v int32
	var d, w, x, h, y, i int32
	var z, A int64
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if j == 0 {
		goto a
	}
	e = 12717112
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[2])) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if l != 0 {
		goto b
	}
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if s != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	i = (y - h) >> 4
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	m.StepsLeft = b
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 48
	i = 1
	goto f
b:
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if f == n {
		goto g
	}
	c = f
h:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = z
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = r + 16
	goto c
g:
	m.StepsLeft = b - 1
	Fn4643(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[2]))
		c = p
		goto h
	}
i:
	m.StepsLeft = b
	return 0
d:
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if g == t {
		goto j
	}
	d = g
k:
	A = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = x + 16
	goto e
j:
	m.StepsLeft = b - 1
	Fn4643(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	d = v
	goto k
}
func Fn122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, c, o, p, h, q, r, s, i, e, f, t, j, u, v int32
	var w, k, x, l, y, z, A, B, g, C int32
	_ = y
	d = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	m.StepsLeft = b - 1
	Fn3205(m, p, h, q, c+16, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if s != 8 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+256))
	if f == 0 {
		goto b
	}
	if f != 18 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != t {
		goto c
	}
b:
	j = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	if u != 0 {
		g = j
		goto d
	}
	if l0 != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	k = w
f:
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	l = 0
	m.StepsLeft = b - 1
	y = Fn527(m, l, l, 8464731, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = j
d:
	m.StepsLeft = b - 1
	Fn4647(m, c+16)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		m.G0 = c + 32
		m.StepsLeft = b
		return g
	}
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	A = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, e, c+16, l2)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
	goto d
e:
	k = l0
	goto f
}
func Fn137(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, d, p, q, r, i, j, k, f, g, l, s, t, n, u int32
	var v, h, w, x, y, z, A, B, C, D, e int32
	o = m.G0
	c = o - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+264))
	if p == 0 {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)+272))
	if j == i {
		goto f
	}
	k = j + 1
	f = i
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = k - 1
	l = 0
	if g == l {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+288))
	t = *(*int32)(unsafe.Add(a, uint32(s+f)))
	if t != r {
		k = g
		f = f + 4
		goto g
	}
h:
	n = base.B2i32(g != l)
i:
	if n == 0 {
		e = -1
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	if u == 0 {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if v == 0 {
		goto l
	}
m:
	h = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if w&64 != 0 {
		e = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	if x != 0 {
		goto n
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8687172, c+16)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if B == 0 {
		e = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	m.StepsLeft = b - 1
	Fn528(m, 8557001, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+268))
	if q == 0 {
		goto b
	}
	goto e
f:
	n = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+264)) = 28
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = 29
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	if y != 0 {
		e = h
		goto a
	}
	goto o
c:
	m.StepsLeft = b
	return 0
}
func Fn155(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, e, h, o, p, i, j, c, f, g, q, r, k, d, s, t int32
	var l, u int32
	var v int64
	n = m.G0
	e = n - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if h != 0 {
		goto c
	}
d:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	o = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if p&64 != 0 {
		goto e
	}
	i = 1
f:
	j = h - 20
	c = j
	f = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != o+i {
		goto h
	}
	m.StepsLeft = a - 1
	Fn10608(m, j)
	b = m.M
	a = m.StepsLeft
	goto d
e:
	i = 2
	goto f
h:
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	k = r - 1
	*(*int32)(unsafe.Add(b, uint32(g))) = k
	if k != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn10608(m, g)
	b = m.M
	a = m.StepsLeft
b:
	d = *(*int32)(unsafe.Add(b, uint32(c+12)))
	if d == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	l = t - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
a:
	v = *(*int64)(unsafe.Add(b, uint32(c+4)))
	*(*int64)(unsafe.Add(b, uint32(e)+8)) = v
	m.StepsLeft = a - 1
	Fn156(m, e+8, 1)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		c = c + 20
		f = f + 1
		goto g
	}
	m.StepsLeft = a
	return
}
func Fn156(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, g, e, h, l, f, n, o, c, i, p, j, q int32
	var r int64
	k = m.G0
	d = k - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if g&4194304 != 0 {
		goto c
	}
	if g&16777216 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	i = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if i&64 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	j = p - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	if j != 0 {
		goto a
	}
	if i&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = e + 4
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	f = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(f) < uint32(h+l<<3) {
		goto f
	}
	if g&1048576 != 0 {
		goto a
	}
	if l1 != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
f:
	r = *(*int64)(unsafe.Add(b, uint32(f)))
	*(*int64)(unsafe.Add(b, uint32(d)+8)) = r
	m.StepsLeft = a - 1
	Fn156(m, d+8, l1)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		f = f + 8
		goto e
	}
b:
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	goto a
d:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto a
}
func Fn168(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 1 {
	case 0:
		a = 51
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto b
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12, 13, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto m
	case 14:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	case 17, 47:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	case 20:
		goto t
	default:
	}
	if l0 == 53 {
		goto b
	}
	if l0 == 170 {
		goto u
	}
o:
	return 52
a:
	return a
c:
	a = 70
	goto a
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	return 69
k:
	return 68
j:
	return 67
i:
	return 66
u:
	return 65
t:
	return 64
s:
	return 63
r:
	return 62
q:
	return 61
p:
	return 60
b:
	return 59
h:
	return 58
g:
	return 57
f:
	return 56
e:
	return 55
l:
	return 54
d:
	return 53
}
func Fn169(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, o, p, i, j, k, c, l, q, r, s, d, t, f, u, v int32
	var g, w, x, e, y, z, n, A, B int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if o&8 != 0 {
		goto d
	}
	i = 0
e:
	if h != 0 {
		goto f
	}
	j = 0
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = c + 48
	q = *(*int32)(unsafe.Add(a, uint32(c)+204))
	r = *(*int32)(unsafe.Add(a, uint32(c)+208))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	if s&4 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	d = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.MemoryCopy(m, d, l, int32(156))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if u&64 != 0 {
		g = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
	g = d
b:
	m.StepsLeft = b - 1
	Fn3205(m, g, q, r, l1, h, j, i, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3932(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	n = z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	m.StepsLeft = b - 1
	Fn4930(m, k)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = p
	goto e
f:
	j = l0 + 48
	goto g
h:
	g = l
	goto b
a:
	m.StepsLeft = b
	return
}
func Fn188(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, e, w, x, f, y, z, A, B, d, C, D, E, F, G int32
	var H, I, J, K, L, g, h, i, N, p, j, k, l, q, r, s int32
	var n, t, o, c int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 8 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 8 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if x == z {
		goto d
	}
b:
	m.StepsLeft = b - 1
	A = Fn4434(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	m.StepsLeft = b
	return A
d:
	d = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	if C&128 == 0 {
		c = d
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	if D&128 == 0 {
		c = d
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+204))
	F = *(*int32)(unsafe.Add(a, uint32(f)+204))
	if E != F {
		c = d
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+208))
	H = *(*int32)(unsafe.Add(a, uint32(f)+208))
	if G != H {
		c = d
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	if I != J {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+60))
	L = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if K != L {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+56))
	h = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if g != h {
		goto f
	}
g:
	c = 0
a:
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b
	return 0
f:
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != N {
		c = d
		goto a
	}
	p = 16
	j = 0
	if i == j {
		o = j
		goto c
	}
	k = g + p
	l = h + p
	q = i
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if r == s {
		goto i
	}
	o = r - s
c:
	if o != 0 {
		c = d
		goto a
	}
	goto g
i:
	n = 1
	t = q - n
	if t != 0 {
		k = k + n
		l = l + n
		q = t
		goto h
	}
	o = j
	goto c
}
func Fn219(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, f, g, h, r, i, s, t, u int32
	var d, v, w, j, x, y, z, A, B int32
	_ = A
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	p = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	e = *(*int32)(unsafe.Add(a, uint32(o)+192))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		j = 6
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
e:
	j = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.StepsLeft = b - 1
	A = Fn4537(m, x, z, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = 16
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	t = Fn4499(m, g+h, r, 8665129, 2, i+h, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto e
}
func Fn242(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, h, i, u, j, e, f, k, l, v, n, o, p, q, w int32
	var r, g, x, s, d, y, z, A, B, C int32
	t = m.G0
	c = t - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto d
	}
	if h == 0 {
		d = 1
		goto a
	}
	e = l0 + 48
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f == 6 {
		goto e
	}
	k = 1
	if f == k {
		d = f
		goto a
	}
	m.StepsLeft = b - 1
	l = Fn689(m, e, 1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l != 0 {
		g = l
		goto c
	}
	n = 9
	o = e
	p = k
	q = 5
f:
	m.StepsLeft = b - 1
	Fn672(m, n, p, 0, q, o)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+112))
	m.StepsLeft = b - 1
	Fn784(m, y, z, B, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if x&64 != 0 {
		goto h
	}
	s = 262
i:
	d = s
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == 0 {
		d = 1
		goto a
	}
	g = r
	goto c
d:
	i = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		j = 0
		n = i
		o = j
		p = 0
		q = j
		goto f
	}
b:
	m.StepsLeft = b
	return
h:
	s = 6
	goto i
}
func Fn363(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, j, p, d, k, g, l, n, h, c, q, e, r, i, f, s int32
	var t int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 96 <= uint32(k-g) {
		goto c
	}
	l = 112
	n = k - d
	if uint32(n) <= uint32(l) {
		goto d
	}
	h = n
e:
	m.StepsLeft = b - 1
	c = Fn4978(m, h)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[8])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + h
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 112
	e = c + 16
g:
	base.MemoryCopy(m, e, l0, int32(92))
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r | 33554432
	i = e
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f == 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if s&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
a:
	m.StepsLeft = b
	return i
b:
	m.StepsLeft = b - 1
	j = Fn4928(m, 92)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		base.MemoryCopy(m, j, l0, int32(92))
		i = j
		goto h
	}
f:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 96
	e = g
	goto g
d:
	h = l
	goto e
}
func Fn433(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, e, l, f, n, o, p, c, q, r, s, g, t int32
	var h, u, v int32
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if l&1 == 0 {
		goto c
	}
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8402981, f)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+27)))
	if p&2 == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(e)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = v
		goto a
	}
	m.StepsLeft = b - 1
	c = Fn3192(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	m.StepsLeft = b - 1
	Fn4470(m, 0, 8395296, d)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn473(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, o, p, q, r, f, s, t, d, u, g int32
	var v, w, x, h, y, z, e, A, B, C int32
	var D, E int64
	_, _, _, _, _ = n, r, v, x, B
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if l != 0 {
		goto b
	}
c:
	q = *(*int32)(unsafe.Add(a, _consts[11]))
	if q == 0 {
		goto d
	}
	r = 12716432
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	if f <= 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	d = s + t*(f-1)
f:
	if d != 0 {
		goto g
	}
	g = -1
h:
	*(*int32)(unsafe.Add(a, _consts[15])) = g
	v = 12716432
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = w - 1
	x = 12716448
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	if h <= 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	z = *(*int32)(unsafe.Add(a, _consts[17]))
	e = y + z*(h-1)
j:
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[9])) = A
	*(*int64)(unsafe.Add(a, _consts[10])) = E
	B = 12716448
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = C - 1
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto l
	}
m:
	m.StepsLeft = b
	return
b:
	n = 12716408
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	D = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	m.StepsLeft = b - 1
	Fn4647(m, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto m
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	goto k
e:
	d = 0
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	g = u
	goto h
i:
	e = 0
	goto j
}
func Fn567(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, o, p, q, c, g, h, r, i, s, j, t, k, u, d, v int32
	var w, x, y, z, A, l, B, C, n, e, D, E, F, G, H, I int32
	f = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if o == f {
		n = f
		goto b
	}
	m.StepsLeft = a - 1
	p = Fn590(m, 128)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = l0 + 49
	g = p
	h = f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if uint32(r) <= uint32(h) {
		n = g
		goto b
	}
	i = c - 9
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if s != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	k = Fn578(m, i)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c-17)))
	if d != 0 {
		goto f
	}
	l = k
g:
	m.StepsLeft = a - 1
	B = Fn595(m, g, l)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = c + 24
	g = B
	h = h + 1
	goto c
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if D&64 == 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	F = Fn579(m, e)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn583(m, 546, F, n)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		m.StepsLeft = a
		return H
	}
a:
	m.StepsLeft = a
	return 0
d:
	j = *(*int32)(unsafe.Add(b, uint32(i)))
	t = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(j))) = t + 1
	goto e
f:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if v&64 == 0 {
		goto j
	}
k:
	m.StepsLeft = a - 1
	x = Fn579(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	z = Fn583(m, 549, x, k)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = z
	goto g
j:
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(d))) = w + 1
	goto k
h:
	E = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*int32)(unsafe.Add(b, uint32(e))) = E + 1
	goto i
}
func Fn586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, c, f, g, h, i, j, b, k int32
	e = l0
	m.StepsLeft = d - 1
	c = Fn576(m, 20)
	a = m.M
	d = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = d
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	if l1 != 0 {
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
		switch h + -64 {
		case 0:
			b = l1 + 20
		case 1:
			b = l1 + 20
		default:
			b = l1 + 4
		}
	} else {
		if l2 != 0 {
			i = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
			switch i + -64 {
			case 0:
				b = l2 + 20
			case 1:
				b = l2 + 20
			default:
				b = l2 + 4
			}
		} else {
			if l3 == 0 {
				b = 12715472
			} else {
				j = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
				switch j + -64 {
				case 0:
					b = l3 + 20
				case 1:
					b = l3 + 20
				default:
					b = l3 + 4
				}
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	m.StepsLeft = d
	return c
}
func Fn600(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, s, f, ag, K, L, g, t, u, N, d, v, h, ah, O, P int32
	var i, w, x, Q, ai, R, y, S, j, z, A, T, aj, U, k, V int32
	var B, W, l, C, D, X, e, E, n, ak, Y, Z, o, F, G, aa int32
	var al, ab, H, ac, p, I, J, ad, am, ae, q, af, r int32
	c = l0
	s = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
		if f != 3 {
			break
		}
		ag = *(*int32)(unsafe.Add(b, uint32(c)+16))
		c = ag
		s = s + 24
		continue
		break
	}
	switch f + -64 {
	case 0, 1:
		r = 24
	case 2:
		r = 12
	default:
		if f&128 != 0 {
			K = 12
			L = *(*int32)(unsafe.Add(b, uint32(c)+8))
			g = L<<2 + K
			t = L
			u = c + K
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if t == 0 {
					r = g
					break
				}
				N = *(*int32)(unsafe.Add(b, uint32(u)))
				if N != 0 {
					d = N
					v = 0
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						h = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
						if h != 3 {
							break
						}
						ah = *(*int32)(unsafe.Add(b, uint32(d)+16))
						d = ah
						v = v + 24
						continue
						break
					}
					switch h + -64 {
					case 0, 1:
						k = 24
					case 2:
						k = 12
					default:
						if h&128 != 0 {
							O = 12
							P = *(*int32)(unsafe.Add(b, uint32(d)+8))
							i = P<<2 + O
							w = P
							x = d + O
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if w == 0 {
									k = i
									break
								}
								Q = *(*int32)(unsafe.Add(b, uint32(x)))
								if Q != 0 {
									m.StepsLeft = a - 1
									ai = Fn600(m, Q)
									b = m.M
									a = m.StepsLeft
									R = ai + i
								} else {
									R = i
								}
								i = R
								w = w - 1
								x = x + 4
								continue
								break
							}
						} else {
							y = 8
							S = int32(uint32(h) >> (uint(y) % 32))
							j = S<<2 + y
							z = S
							A = d + y
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if z == 0 {
									k = j
									break
								}
								T = *(*int32)(unsafe.Add(b, uint32(A)))
								if T != 0 {
									m.StepsLeft = a - 1
									aj = Fn600(m, T)
									b = m.M
									a = m.StepsLeft
									U = aj + j
								} else {
									U = j
								}
								j = U
								z = z - 1
								A = A + 4
								continue
								break
							}
						}
					}
					V = k + v + g
				} else {
					V = g
				}
				g = V
				t = t - 1
				u = u + 4
				continue
				break
			}
		} else {
			B = 8
			W = int32(uint32(f) >> (uint(B) % 32))
			l = W<<2 + B
			C = W
			D = c + B
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if C == 0 {
					r = l
					break
				}
				X = *(*int32)(unsafe.Add(b, uint32(D)))
				if X != 0 {
					e = X
					E = 0
					for {
						a--
						if a < 0 {
							a = base.StepsOut(m, a)
						}
						n = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
						if n != 3 {
							break
						}
						ak = *(*int32)(unsafe.Add(b, uint32(e)+16))
						e = ak
						E = E + 24
						continue
						break
					}
					switch n + -64 {
					case 0, 1:
						q = 24
					case 2:
						q = 12
					default:
						if n&128 != 0 {
							Y = 12
							Z = *(*int32)(unsafe.Add(b, uint32(e)+8))
							o = Z<<2 + Y
							F = Z
							G = e + Y
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if F == 0 {
									q = o
									break
								}
								aa = *(*int32)(unsafe.Add(b, uint32(G)))
								if aa != 0 {
									m.StepsLeft = a - 1
									al = Fn600(m, aa)
									b = m.M
									a = m.StepsLeft
									ab = al + o
								} else {
									ab = o
								}
								o = ab
								F = F - 1
								G = G + 4
								continue
								break
							}
						} else {
							H = 8
							ac = int32(uint32(n) >> (uint(H) % 32))
							p = ac<<2 + H
							I = ac
							J = e + H
							for {
								a--
								if a < 0 {
									a = base.StepsOut(m, a)
								}
								if I == 0 {
									q = p
									break
								}
								ad = *(*int32)(unsafe.Add(b, uint32(J)))
								if ad != 0 {
									m.StepsLeft = a - 1
									am = Fn600(m, ad)
									b = m.M
									a = m.StepsLeft
									ae = am + p
								} else {
									ae = p
								}
								p = ae
								I = I - 1
								J = J + 4
								continue
								break
							}
						}
					}
					af = q + E + l
				} else {
					af = l
				}
				l = af
				C = C - 1
				D = D + 4
				continue
				break
			}
		}
	}
	m.StepsLeft = a
	return r + s
}
func Fn605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, d, s, t, j, u, v, k, w, e, f, l, g, x, h int32
	var y, z, n, A, i, o, p, q, B, C int32
	_, _ = s, y
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b - 1
	d = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn5011(m, c+8, d, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	k = 0
	m.StepsLeft = b - 1
	Fn606(m, c+8, l1, k, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn10596(m, l2)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto d
	}
	h = e
e:
	m.StepsLeft = b - 1
	y = Fn5011(m, c+8, h, 0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i = h
	o = n
	p = A
f:
	if e != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(q+i)+16)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = c + 16
	m.StepsLeft = b
	return C
a:
	m.StepsLeft = b
	return 0
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(j)+12))
	base.MemoryCopy(m, j+u+16, l0, d)
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = l + e
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(g) < uint32(x) {
		i = g
		o = f
		p = l
		goto f
	}
	h = g
	goto e
g:
	base.MemoryCopy(m, o+p+16, l2, e)
	goto h
}
func Fn621(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, o, c, p, d, q, e, r, s, t, f, l, u, v, w, g int32
	var x, h, y, i, z, A, B, j, n, C, D int32
	_, _ = r, z
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if base.B2i32(k != 256)&base.B2i32(k != 64) == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = p + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(q) {
		f = d
		l = c
		goto d
	}
	e = d
e:
	m.StepsLeft = b - 1
	r = Fn5011(m, l0, e, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = e
	l = t
d:
	u = 40
	*(*uint8)(unsafe.Add(a, uint32(f+l+15))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	m.StepsLeft = b - 1
	Fn606(m, l0, l1, 0, l2)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(y) {
		j = h
		n = g
		goto g
	}
	i = h
h:
	m.StepsLeft = b - 1
	z = Fn5011(m, l0, i, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = i
	n = B
g:
	C = 41
	*(*uint8)(unsafe.Add(a, uint32(j+n+15))) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn619(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	e = 1
	goto e
f:
	i = 1
	goto h
}
func Fn635(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, c, h, o, p, i, q, j, f, d, k, e, g, r, l, s int32
	var t, u, v, w int32
	_ = o
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	h = *(*int32)(unsafe.Add(b, _consts[18]))
	if h != 0 {
		goto d
	}
	j = l0
	f = l0 + l1
e:
	d = j
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(d) < uint32(f) {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, _consts[18]))
	if u != 0 {
		goto g
	}
c:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	o = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, c+12, c+8, l0, l1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(c)+12))
		q = *(*int32)(unsafe.Add(b, uint32(c)+8))
		j = i
		f = i + q
		goto e
	}
b:
	m.StepsLeft = a
	return
f:
	k = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	if k == 32 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn634(m, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = d + 1
	goto a
h:
	e = d + 1
	g = f - 1 - d
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn634(m, 32)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if g == 0 {
		goto j
	}
	l = 1
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if s == 32 {
		e = e + l
		g = g - l
		goto i
	}
	d = e
	goto a
j:
	d = e
	goto a
g:
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4930(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, j, k, l, h, n, o, d, p, i int32
	_ = k
	c = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1+c))))
	f = 255
	g = 0
	if base.B2i32(base.B2i32(uint32((e-97)&f) < 26)|base.B2i32(e == 95) == g)&base.B2i32(25 < uint32((e-65)&f)) == g {
		goto c
	}
	if c == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, _consts[20]))
	if h != 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	i = 0
	*(*uint8)(unsafe.Add(b, uint32(d+c+16))) = uint8(i)
	m.StepsLeft = a
	return i
c:
	c = c + 1
	goto b
d:
	j = *(*int32)(unsafe.Add(b, _consts[19]))
	m.StepsLeft = a - 1
	k = Fn506(m, j, 8472203, 0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
e:
	n = *(*int32)(unsafe.Add(b, _consts[21]))
	m.StepsLeft = a - 1
	m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 1, 262, 0, l1, c, n)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto f
g:
	base.MemoryCopy(m, d+16, l1, c)
	goto h
}
func Fn648(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, g, n, c, o, p, q, h, r, s, i, t, e, f, u int32
	var v, w, j, x, y, z, A, B, C int32
	var k int64
	_ = v
	l = m.G0
	d = l - 128
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, _consts[22]))
	n = *(*int32)(unsafe.Add(a, _consts[23]))
	m.StepsLeft = b - 1
	c = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn151(m, c, l0&255)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = c
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q | 67108864
	h = *(*int32)(unsafe.Add(a, _consts[24]))
	if h != 0 {
		goto b
	}
c:
	i = d + 60
	m.StepsLeft = b - 1
	Fn4743(m, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = d + 4
	f = 0
	u = 12715548
	base.MemoryCopy(m, e, u, int32(56))
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(f)
	*(*int64)(unsafe.Add(a, _consts[26])) = -1
	*(*int64)(unsafe.Add(a, _consts[27])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[28])) = 64
	*(*uint16)(unsafe.Add(a, _consts[29])) = uint16(f)
	k = 0
	*(*int64)(unsafe.Add(a, _consts[30])) = k
	*(*int64)(unsafe.Add(a, _consts[31])) = k
	*(*int32)(unsafe.Add(a, _consts[32])) = -1
	v = 12715552
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = c
	if w != 0 {
		goto d
	}
	j = f
e:
	*(*int32)(unsafe.Add(a, _consts[34])) = j
	x = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	Fn4801(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = g
	m.StepsLeft = b - 1
	Fn4774(m, base.B2i32(l0 == 2))
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 1
	m.StepsLeft = b - 1
	Fn164(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4742(m, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4744(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, _consts[23])) = n
		m.G0 = d + 128
		m.StepsLeft = b
		return c
	}
a:
	m.StepsLeft = b
	return 0
b:
	r = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
d:
	j = e
	goto e
}
func Fn688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var w, e, c, x, y, z, k, A, l, d, B, C, n, o, i, j int32
	var p, q, D, E, r, f, s, g, t, F, u, G, H, I, v, h int32
	w = m.G0
	e = w - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	switch x - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto g
	}
h:
	k = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	m.StepsLeft = a - 1
	Fn677(m, l2, 30, l0)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = k
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return h
d:
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn3210(m, l)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	if c != 0 {
		goto i
	}
	u = d
j:
	if u != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn677(m, l2, 30, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	goto b
g:
	m.StepsLeft = a - 1
	y = Fn689(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	goto h
a:
	m.StepsLeft = a
	return 0
e:
	h = 1
	goto b
f:
	H = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = l
	*(*int32)(unsafe.Add(b, uint32(e))) = H
	m.StepsLeft = a - 1
	Fn678(m, l2, 8501106, e)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = v
	h = v
	goto b
i:
	if d == 0 {
		goto f
	}
	if c == d {
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if C&1 != 0 {
		goto k
	}
	r = d
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(r)+8))
	s = base.B2i32(f == c)
	if f == c {
		g = s
		goto c
	}
	if f != 0 {
		r = f
		goto l
	}
	g = s
c:
	t = g
m:
	if t == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)))
	u = F
	goto j
k:
	n = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if n == 0 {
		goto n
	}
	o = n + 1
	i = 0
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = o - 1
	p = 0
	q = base.B2i32(j != p)
	if j == p {
		g = q
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(d)+288))
	E = *(*int32)(unsafe.Add(b, uint32(D+i)))
	if E != c {
		o = j
		i = i + 4
		goto o
	}
	g = q
	goto c
n:
	t = 0
	goto m
}
func Fn690(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, f, j, k, l, n, o, p, c, q, r, s, t, u, g int32
	var v, w, x, h, e int32
	var y int64
	i = m.G0
	d = i - 16
	m.G0 = d
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(f) <= 5 {
		goto e
	}
	if f != 8 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+72))
	m.StepsLeft = b - 1
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, c, d, 6)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		e = 0
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	g = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4630(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = y
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	e = h
c:
	m.G0 = d + 16
	m.StepsLeft = b
	return e
b:
	e = 0
	goto c
e:
	if f == 1 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn4664(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
i:
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = p
	goto c
g:
	m.StepsLeft = b - 1
	j = Fn692(m, 8526555, l1)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l == 6 {
		goto i
	}
	goto h
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn4369(m, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn698(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var h, d, e, i, j, f, k, l, n, o int32
	var p, g, b float64
	h = m.G0
	d = h - 16
	m.G0 = d
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+8)))
	switch e - 4 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	if uint32(e) <= 2 {
		goto e
	}
	if e == 3 {
		goto f
	}
	g = math.Float64frombits(uint64(0x7ff8000000000000))
g:
	b = g
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return b
d:
	j = *(*int32)(unsafe.Add(c, uint32(l0)))
	m.StepsLeft = a - 1
	f = Fn4720(m, j, d+12, d)
	c = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if f != 5 {
		goto h
	}
	p = *(*float64)(unsafe.Add(c, uint32(d)))
	b = p
	goto a
c:
	i = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = base.F64_convert_i32_s(i)
	goto a
b:
	m.StepsLeft = a
	return float64(0)
h:
	if f != 0 {
		l = *(*int32)(unsafe.Add(c, uint32(d)+12))
		b = base.F64_convert_i32_s(l)
		goto a
	}
	b = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
e:
	if e == 1 {
		goto i
	}
j:
	b = float64(0)
	goto a
i:
	m.StepsLeft = a - 1
	n = Fn692(m, 8427250, l1)
	c = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == 0 {
		b = math.Float64frombits(uint64(0x7ff8000000000000))
		goto a
	}
	goto j
f:
	g = float64(1)
	goto g
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, f, g, u, n, v, o, j, w, p, h, x, k, l, q int32
	var r, d, i, y, z, s, e, A, B, C, D, E int32
	_, _ = B, D
	t = m.G0
	c = t - 32
	m.G0 = c
	m.StepsLeft = b - 1
	f = Fn10596(m, l3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn4978(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	n = g + 16
	if f != 0 {
		goto e
	}
f:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < j {
		goto b
	}
	if j <= 47 {
		goto g
	}
h:
	p = c + 28
	h = 0
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	k = base.B2i32(x == 45)
	l = int32(*(*int8)(unsafe.Add(a, uint32(l1+k))))
	if base.B2i32(l == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = h
		goto a
	}
	q = l2 - k
	r = 10
	if base.B2i32(r < q)|base.B2i32(q == r)&base.B2i32(51 <= l) != 0 {
		e = h
		goto a
	}
	d = l - 48
	i = k + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	if l2 == i {
		goto j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	s = (z - 48) & 255
	if 9 < uint32(s) {
		e = h
		goto a
	}
	d = d*10 + s
	i = i + 1
	goto i
c:
	m.StepsLeft = b
	return
e:
	base.MemoryCopy(m, n, l3, f)
	goto f
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	D = Fn4544(m, o, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	goto d
g:
	if j != 45 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((w-58)&255) < 246 {
		goto b
	}
	goto h
k:
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	B = Fn4553(m, o, A, c+8)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto d
a:
	goto k
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y == 45 {
		goto l
	}
	if d < 0 {
		e = h
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0 - d
	goto m
}
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, f, t, l, u, n, i, v, o, g, w, j, k, p, q int32
	var d, h, x, y, r, e, z, A, B, C, D int32
	_, _ = A, C
	s = m.G0
	c = s - 32
	m.G0 = c
	m.StepsLeft = b - 1
	f = Fn4978(m, l4&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	l = f + 16
	if l4 != 0 {
		goto e
	}
f:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l4+l))) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 57 < i {
		goto b
	}
	if i <= 47 {
		goto g
	}
h:
	o = c + 28
	g = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = base.B2i32(w == 45)
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1+j))))
	if base.B2i32(k == 48)&base.B2i32(2 <= uint32(l2)) != 0 {
		e = g
		goto a
	}
	p = l2 - j
	q = 10
	if base.B2i32(q < p)|base.B2i32(p == q)&base.B2i32(51 <= k) != 0 {
		e = g
		goto a
	}
	d = k - 48
	h = j + 1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	if l2 == h {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	r = (y - 48) & 255
	if 9 < uint32(r) {
		e = g
		goto a
	}
	d = d*10 + r
	h = h + 1
	goto i
c:
	m.StepsLeft = b
	return
e:
	base.MemoryCopy(m, l, l3, l4)
	goto f
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	C = Fn4544(m, n, l1, l2, c+8)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto d
g:
	if i != 45 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((v-58)&255) < 246 {
		goto b
	}
	goto h
k:
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	A = Fn4553(m, n, z, c+8)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	goto d
a:
	goto k
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x == 45 {
		goto l
	}
	if d < 0 {
		e = g
		goto a
	}
m:
	e = 1
	goto a
l:
	if d-1 < 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0 - d
	goto m
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, C, D, i, d, j, k, E, F, l, G, H, I, J, K, L int32
	var aA, N, O, P, Q, n, e, o, p, R, S, q, T, U, V, W int32
	var X, Y, aB, Z, aa, ab, ac, r, f, s, t, ad, ae, u, af, ag int32
	var ah, ai, aj, ak, aC, al, am, an, ao, ap, v, g, w, x, aq, ar int32
	var y, as, at, au, av, aw, ax, aD, ay, h, aE, aF, aG, aH, c, aI int32
	var az, aJ, aK, z int32
	var A, aL int64
	B = 8480321
	if l1 == 0 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if C == 0 {
		goto e
	}
	D = 1
	i = l0 + D
	d = B
	j = l1 - D
	k = C
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 0
	F = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if base.B2i32(j == E)|(base.B2i32(k != F)|base.B2i32(F == E)) != 0 {
		I = d
		J = k
		goto g
	}
	l = 1
	G = d + l
	H = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if H != 0 {
		i = i + l
		d = G
		j = j - l
		k = H
		goto f
	}
	I = G
	J = 0
g:
	K = I
	L = J
h:
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	N = L - aA
i:
	if N == 0 {
		h = 8829680
		goto a
	}
	O = 8480317
	if l1 == 0 {
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if P == 0 {
		goto k
	}
	Q = 1
	n = l0 + Q
	e = O
	o = l1 - Q
	p = P
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 0
	S = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if base.B2i32(o == R)|(base.B2i32(p != S)|base.B2i32(S == R)) != 0 {
		V = e
		W = p
		goto m
	}
	q = 1
	T = e + q
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if U != 0 {
		n = n + q
		e = T
		o = o - q
		p = U
		goto l
	}
	V = T
	W = 0
m:
	X = V
	Y = W
n:
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	Z = Y - aB
o:
	if Z == 0 {
		h = 8829716
		goto a
	}
	aa = 8398832
	if l1 == 0 {
		goto p
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ab == 0 {
		goto q
	}
	ac = 1
	r = l0 + ac
	f = aa
	s = l1 - ac
	t = ab
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = 0
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if base.B2i32(s == ad)|(base.B2i32(t != ae)|base.B2i32(ae == ad)) != 0 {
		ah = f
		ai = t
		goto s
	}
	u = 1
	af = f + u
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ag != 0 {
		r = r + u
		f = af
		s = s - u
		t = ag
		goto r
	}
	ah = af
	ai = 0
s:
	aj = ah
	ak = ai
t:
	aC = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	al = ak - aC
u:
	if al == 0 {
		h = 8829752
		goto a
	}
	am = 0
	an = 8529906
	if l1 == am {
		goto v
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if ao == 0 {
		goto w
	}
	ap = 1
	v = l0 + ap
	g = an
	w = l1 - ap
	x = ao
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = 0
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if base.B2i32(w == aq)|(base.B2i32(x != ar)|base.B2i32(ar == aq)) != 0 {
		au = g
		av = x
		goto y
	}
	y = 1
	as = g + y
	at = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if at != 0 {
		v = v + y
		g = as
		w = w - y
		x = at
		goto x
	}
	au = as
	av = 0
y:
	aw = au
	ax = av
z:
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(aw))))
	ay = ax - aD
A:
	if ay != 0 {
		z = am
		goto c
	}
	h = 8829788
a:
	if l4 != 0 {
		goto B
	}
	m.StepsLeft = a - 1
	aG = Fn4954(m)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	c = aG
C:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(c))) = A
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = A
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = A
	aI = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(aI)
	aL = int64(*(*int32)(unsafe.Add(b, _consts[36])))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = aL
	*(*int32)(unsafe.Add(b, uint32(c))) = -1
	m.StepsLeft = a - 1
	az = Fn3118(m, h, c, l4, 8686480)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if az != 0 {
		z = az
		goto c
	}
	if l4 != 0 {
		goto D
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
E:
	z = 0
c:
	m.StepsLeft = a
	return z
d:
	N = 0
	goto i
e:
	K = B
	L = 0
	goto h
j:
	Z = 0
	goto o
k:
	X = O
	Y = 0
	goto n
p:
	al = 0
	goto u
q:
	aj = aa
	ak = 0
	goto t
v:
	ay = 0
	goto A
w:
	aw = an
	ax = 0
	goto z
B:
	m.StepsLeft = a - 1
	aE = Fn4928(m, 32)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF == 0 {
		c = aE
		goto C
	}
b:
	m.StepsLeft = a
	return 0
D:
	m.StepsLeft = a - 1
	Fn10608(m, c)
	b = m.M
	a = m.StepsLeft
	goto E
}
func Fn887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, i, j, e, g, k, r, l, s, t, n, u, v, w int32
	var o, h, x, p, q int32
	f = *(*int32)(unsafe.Add(b, uint32(l1)))
	d = f
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	i = 0
	if base.B2i32(c == i)|base.B2i32(c == l2&255) == i {
		goto b
	}
	if c == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	v = Fn4988(m, f, d-f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	o = d - 1
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = o + 1
	x = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if x == l2&255 {
		o = h
		goto e
	}
	p = v
	q = h
f:
	*(*int32)(unsafe.Add(b, uint32(l1))) = q
	m.StepsLeft = a
	return p
b:
	j = d + 1
	if base.B2i32(c != 39)&base.B2i32(c != 34) != 0 {
		d = j
		goto a
	}
	e = j
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	k = 0
	if base.B2i32(g == k)|base.B2i32(c == g) != k {
		d = e + base.B2i32(g != 0)
		goto a
	}
	if g == 92 {
		goto h
	}
i:
	l = 1
j:
	e = l + e
	goto g
h:
	r = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if r == c {
		l = 2
		goto j
	}
	goto i
c:
	m.StepsLeft = a - 1
	s = Fn4987(m, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		n = *(*int32)(unsafe.Add(b, uint32(l1)))
		m.StepsLeft = a - 1
		u = Fn10596(m, n)
		b = m.M
		a = m.StepsLeft
		p = s
		q = u + n
		goto f
	}
d:
	m.StepsLeft = a
	return 0
}
func Fn915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, j, k, l, f, n, c, o, d, g, h, p, q, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	return -1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	i = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	return i
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	q = p & 65015
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(q)
	return 0
b:
	g = l1 + d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	h = g
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if 0 < l1 {
		d = c
		goto b
	}
	if uint32(c) < uint32(0-l1) {
		goto a
	}
	d = c
	goto b
d:
	if l1 < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	h = l1
	goto c
e:
	if !(l1 < 0) {
		j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		k = j & 65015
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(k)
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = l + l1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(e) < uint32(0-l1) {
		goto a
	}
	d = e
	goto b
}
func Fn922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, l, g, h, n, o, i, p, d, q, j, r, k, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, f, G, H int32
	_, _, _ = u, x, D
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 8830608 {
		f = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+104))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l2+g) < uint32(n) {
		f = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	d = Fn3022(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.StepsLeft = b - 1
	u = Fn3130(m, d, i+16, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	x = Fn3119(m, w, 3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = l0
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	A = z | 16
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = B | 128
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	D = Fn3139(m, C, g, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	f = F
b:
	m.StepsLeft = b - 1
	G = Fn3130(m, f, l1, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = b
	return G
c:
	m.StepsLeft = b
	return -1
a:
	m.StepsLeft = b
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if j != 0 {
		goto e
	}
	k = 0
f:
	m.StepsLeft = b - 1
	Fn3057(m, 0, k, 8, 2, 1, 17, 8683460, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k = r
	goto f
}
func Fn927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, e, n, o, p, h, c, q, i, r, j, s, t, u, k int32
	var v, w, x, l, y, z, A, B, C, D, E, F, G, H, I, J int32
	var f int32
	_, _, _ = w, z, F
	g = -1
	if l1 == 4 {
		f = g
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		f = g
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 12485836 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	c = Fn3022(m, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	w = Fn3130(m, c, k+16, v)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(l)+104))
	m.StepsLeft = b - 1
	z = Fn3119(m, l, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c)+64)))
	C = B | 16
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = D | 128
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	F = Fn3139(m, E, y, 0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	I = Fn903(m, H, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = I
b:
	m.StepsLeft = b
	return f
c:
	m.StepsLeft = b - 1
	o = Fn903(m, e, l1, l2, 0)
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
d:
	if l1|l2 != 0 {
		goto f
	}
	h = 0
g:
	m.StepsLeft = b
	return h
f:
	h = -1
	goto g
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if i != 0 {
		goto h
	}
	j = 0
i:
	m.StepsLeft = b - 1
	Fn3057(m, 0, j, 8, 2, 1, 17, 8685419, 0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
h:
	r = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = r
	goto i
}
func Fn935(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	b := m.M
	var n, y, z, A, d, o, p, B, q, r, s, c int64
	var t, aa, C, D, E, e, F, G, u, f, H, I, J, ab, K, g int32
	var ac, L, h, N, O, v, i, P, Q, R, ad, S, j, ae, T, k int32
	var U, V, w, l, W, X, Y, af, Z, ag, x int32
	n = 0
	y = 4294967296
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	switch aa - 43 {
	case 0:
		z = y
		goto c
	default:
		D = t
		A = y
	case 2:
		goto d
	}
e:
	d = -9999999
	E = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = E + e
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if G != 48 {
		goto g
	}
	K = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = F + K
	e = e + K
	goto f
c:
	C = t + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = C
	D = C
	A = z
	goto e
d:
	z = -4294967296
	goto c
a:
	m.StepsLeft = a
	return c
h:
	if o == -9999999 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if ac != 58 {
		x = g
		r = n
		s = n
		goto b
	}
	L = g + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = L
	h = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = L + h
	O = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if O != 48 {
		goto j
	}
	S = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = N + S
	h = h + S
	goto i
g:
	u = 0
	f = e
	H = G
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = (H - 48) & 255
	if uint32(I) <= 9 {
		goto l
	}
	if f != 0 {
		goto m
	}
	o = -9999999
n:
	goto h
l:
	J = f + (E + 1)
	*(*int32)(unsafe.Add(b, uint32(l0))) = J
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	u = u*10 + I
	f = f + 1
	H = ab
	goto k
m:
	o = base.I64_extend_i32_s(u)
	goto n
b:
	if x == D {
		c = d
		goto a
	}
	c = A * (r + o*4294963696 - s) >> 32
	goto a
o:
	if p == -9999999 {
		c = d
		goto a
	}
	B = p * 4294967236
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ae != 58 {
		x = j
		r = B
		s = n
		goto b
	}
	T = j + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = T
	k = 0
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = T + k
	V = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	if V != 48 {
		goto q
	}
	Z = 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = U + Z
	k = k + Z
	goto p
j:
	v = 0
	i = h
	P = O
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = (P - 48) & 255
	if uint32(Q) <= 9 {
		goto s
	}
	if i != 0 {
		goto t
	}
	p = -9999999
u:
	goto o
s:
	R = i + (g + 2)
	*(*int32)(unsafe.Add(b, uint32(l0))) = R
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	v = v*10 + Q
	i = i + 1
	P = ad
	goto r
t:
	p = base.I64_extend_i32_s(v)
	goto u
v:
	if q == -9999999 {
		c = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l0)))
	x = ag
	r = B
	s = q
	goto b
q:
	w = 0
	l = k
	W = V
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = (W - 48) & 255
	if uint32(X) <= 9 {
		goto x
	}
	if l != 0 {
		goto y
	}
	q = -9999999
z:
	goto v
x:
	Y = l + (j + 2)
	*(*int32)(unsafe.Add(b, uint32(l0))) = Y
	af = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	w = w*10 + X
	l = l + 1
	W = af
	goto w
y:
	q = base.I64_extend_i32_s(w)
	goto z
}
func Fn946(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, n, e, o, f, p, g, q, h, r, i, s, j, t int32
	var k, u, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto c
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if g != 0 {
		goto k
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if h != 0 {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if i != 0 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto q
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if k != 0 {
		goto s
	}
b:
	m.StepsLeft = b - 1
	Fn4930(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto f
g:
	m.StepsLeft = b - 1
	Fn4930(m, e)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto h
i:
	m.StepsLeft = b - 1
	Fn4930(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto j
k:
	m.StepsLeft = b - 1
	Fn4930(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto l
m:
	m.StepsLeft = b - 1
	Fn4930(m, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto n
o:
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto p
q:
	m.StepsLeft = b - 1
	Fn4930(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto r
s:
	m.StepsLeft = b - 1
	Fn933(m, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1005(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, c, n, i, o, g, p, q, r, e, s, j, t, u int32
	var v, w int32
	var h, x, f int64
	d = *(*int32)(unsafe.Add(a, _consts[37]))
	if d == 0 {
		goto f
	}
	h = base.I64_extend_i32_u(l1)
	x = *(*int64)(unsafe.Add(a, uint32(d-16)))
	if h != x {
		f = h
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if k != l2 {
		f = h
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
d:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	c = Fn1006(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 9223372035 < uint64(f) {
		goto g
	}
	if 999999999 < uint32(l2) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	i = 0
	o = (base.B2i32(l2 != i) | base.B2i32(f != 0)) & 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(o)
	g = i
e:
	if g != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	q = Fn1007(m, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if e == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	j = s - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w + 1
	*(*int32)(unsafe.Add(a, _consts[37])) = c + 16
	goto d
f:
	f = base.I64_extend_i32_u(l1)
	goto c
a:
	m.StepsLeft = b
	return
g:
	g = 10
	goto e
h:
	g = 11
	goto e
i:
	m.StepsLeft = b - 1
	Fn1002(m, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn4369(m, e)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var G, i, j, k, H, l, n, o, p, W, X, I, J, q, r, s int32
	var t, K, u, v, w, x, Y, Z, L, N, y, O, e, g, c, h int32
	var z, A, P, B, C, D, E, aa, ab, Q, R, F, S, T, U, d int32
	var ac, ad, f int32
	var V, ae, af float32
	G = 9214528
	i = 8604561
	m.StepsLeft = a - 1
	j = Fn10596(m, i)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	k = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	if i == l0 {
		goto g
	}
	if uint32(j) < uint32(k) {
		goto h
	}
	H = k
i:
	l = i
	n = l0
	o = H
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto k
	}
	p = 1
	W = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	I = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[38]))))
	J = int32(*(*uint8)(unsafe.Add(b, uint32(W)+uint32(_consts[38]))))
	if I == J {
		l = l + p
		n = n + p
		o = o - p
		goto j
	}
	q = I - J
b:
	if q == 0 {
		f = G
		goto a
	}
	r = 8419337
	m.StepsLeft = a - 1
	s = Fn10596(m, r)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	t = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	if r == l0 {
		goto l
	}
	if uint32(s) < uint32(t) {
		goto m
	}
	K = t
n:
	u = r
	v = l0
	w = K
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w == 0 {
		goto p
	}
	x = 1
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	L = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[38]))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[38]))))
	if L == N {
		u = u + x
		v = v + x
		w = w - x
		goto o
	}
	y = L - N
c:
	if y == 0 {
		f = G
		goto a
	}
	V = base.F32_convert_i32_s(l1)
	O = 0
	e = O
	g = O
	c = 9194448
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	if h != 0 {
		goto r
	}
	if e != 0 {
		f = g
		goto a
	}
	d = 9214544
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ac = *(*int32)(unsafe.Add(b, uint32(d)))
	if ac == 0 {
		goto t
	}
	af = *(*float32)(unsafe.Add(b, uint32(d+8)))
	if base.F32_eq(V, af) != 0 {
		goto u
	}
d:
	d = d + 16
	goto s
e:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return f
g:
	q = 0
	goto b
h:
	H = j
	goto i
k:
	q = j - k
	goto b
l:
	y = 0
	goto c
m:
	K = s
	goto n
p:
	y = s - t
	goto c
r:
	m.StepsLeft = a - 1
	z = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	A = Fn10596(m, h)
	b = m.M
	a = m.StepsLeft
	if l0 == h {
		goto v
	}
	if uint32(z) < uint32(A) {
		goto w
	}
	P = A
x:
	B = l0
	C = h
	D = P
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if D == 0 {
		goto z
	}
	E = 1
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(ab)+uint32(_consts[38]))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[38]))))
	if Q == R {
		B = B + E
		C = C + E
		D = D - E
		goto y
	}
	F = Q - R
f:
	if F == 0 {
		goto A
	}
	T = e
	U = g
B:
	e = T
	g = U
	c = c + 16
	goto q
v:
	F = 0
	goto f
w:
	P = z
	goto x
z:
	F = z - A
	goto f
A:
	if base.B2i32(l1 == -1)&base.B2i32(e == 0) != 0 {
		goto e
	}
	ae = *(*float32)(unsafe.Add(b, uint32(c+8)))
	if base.F32_eq(ae, V) != 0 {
		goto e
	}
	if e != 0 {
		goto C
	}
	S = c
D:
	T = 1
	U = S
	goto B
C:
	S = g
	goto D
t:
	f = 0
	goto a
u:
	ad = *(*int32)(unsafe.Add(b, uint32(d+4)))
	if ad == l2 {
		f = d
		goto a
	}
	goto d
	goto d
}
func Fn1086(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, p, d, q, e, r, f, s, g, t, h, u, i, v int32
	var w, j, x, y, k, z, A, l, B, C int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	c = Fn1084(m, n)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4364(m, c, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0-d))))
	*(*uint8)(unsafe.Add(a, uint32(c-d))) = uint8(q)
	e = 12
	r = *(*int32)(unsafe.Add(a, uint32(l0-e)))
	*(*int32)(unsafe.Add(a, uint32(c-e))) = r
	f = 7
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0-f))))
	*(*uint8)(unsafe.Add(a, uint32(c-f))) = uint8(s)
	g = 6
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0-g))))
	*(*uint8)(unsafe.Add(a, uint32(c-g))) = uint8(t)
	h = 28
	u = *(*int32)(unsafe.Add(a, uint32(l0-h)))
	*(*int32)(unsafe.Add(a, uint32(c-h))) = u
	i = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	if i != 0 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if j != 0 {
		goto d
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	if k != 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if l != 0 {
		goto h
	}
i:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	v = Fn975(m, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-32))) = v
	goto c
d:
	m.StepsLeft = b - 1
	x = Fn975(m, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-24))) = x
	goto e
f:
	m.StepsLeft = b - 1
	z = Fn975(m, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-20))) = z
	goto g
h:
	m.StepsLeft = b - 1
	B = Fn978(m, l)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-16))) = B
	goto i
}
func Fn1097(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, i, e, o, p, q, r, s, t, j, u, f, v, g, d int32
	var w, k, x, y, z, A, h, l, B, C, D int32
	n = m.G0
	c = n - 80
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[39]))
	if i == 0 {
		goto d
	}
	e = i
e:
	m.StepsLeft = b - 1
	Fn1393(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8594288
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8408600
	m.StepsLeft = b - 1
	Fn1396(m, 2, c - -64)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8672240
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8494860
	m.StepsLeft = b - 1
	Fn1396(m, 2, c+48)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8494982
	m.StepsLeft = b - 1
	Fn1396(m, 2, c+32)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8542957
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	if t != 0 {
		goto f
	}
	j = 8512871
g:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	m.StepsLeft = b - 1
	Fn1396(m, 2, c+16)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[41]))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, _consts[42]))
	if g == 0 {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A != 0 {
		h = g
		goto c
	}
b:
	h = 8646866
c:
	l = h
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 8550057
	m.StepsLeft = b - 1
	Fn1396(m, 2, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1395(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1449(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = c + 80
	m.StepsLeft = b
	return
d:
	e = 9192484
	goto e
a:
	m.StepsLeft = b
	return
f:
	j = 8512800
	goto g
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if v != 0 {
		h = f
		goto c
	}
	goto i
j:
	m.StepsLeft = b - 1
	d = Fn4501(m, 12628508, 8550043, 14)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w != 6 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if x == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	y = Fn941(m, k+16, e)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	l = z + 16
	goto k
}
func Fn1175(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, h, b, i, j, k, f, g, l, n, o, p, q, r, s, t int32
	var u, e, v int32
	d = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	f = 16
	*(*int32)(unsafe.Add(a, uint32(b+f))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if j == 8 {
		goto b
	}
	g = d
c:
	m.StepsLeft = c - 1
	l = Fn710(m, i, g, 8509516, b)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto d
	}
e:
	m.G0 = b + 48
	m.StepsLeft = c
	return
b:
	g = l0 + f
	goto c
a:
	m.StepsLeft = c
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn1176(m, o, p, q, r, s)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto e
}
func Fn1189(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, g, c, r, s, t, h, u, v, w, i, j, d, x, y, z int32
	var A, B, f, e, k, l, n, C, D, E int32
	var o, F, p int64
	q = m.G0
	g = 16
	c = q - g
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if s == 8 {
		goto c
	}
	h = 0
d:
	m.StepsLeft = b - 1
	u = Fn710(m, r, h, 8633190, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	j = i - 8
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if z != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn970(m, d, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	f = B
g:
	e = c + 8
	o = *(*int64)(unsafe.Add(a, uint32(f)+176))
	if uint64(o-2147483648) <= 18446744069414584319 {
		goto h
	}
	if e != 0 {
		goto i
	}
	p = o
j:
	l = base.I32_wrap_i64(p)
k:
	n = l
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	h = l0 + g
	goto d
a:
	m.StepsLeft = b
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	m.StepsLeft = b - 1
	Fn1133(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	f = d
	goto g
h:
	k = 0
	if e == k {
		l = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	n = 0
	goto l
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	F = *(*int64)(unsafe.Add(a, uint32(f)+176))
	p = F
	goto j
m:
	D = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	Fn4470(m, D, 8472932, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1194(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, s, c, k, t, l, u, d, v, n, o, w, p, e, q, x int32
	var y, g, h, i, j, z, r, A, B, C, D, E, F, G, H, I int32
	_ = F
	f = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	k = 1
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != k {
		goto e
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v != 6 {
		goto f
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	if p != 0 {
		e = p
		goto c
	}
	r = 0
g:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	B = Fn1193(m, A-24, r, c+12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c))) = D
	E = *(*int32)(unsafe.Add(b, _consts[46]))
	m.StepsLeft = a - 1
	F = Fn527(m, E, 0, 8460257, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn4930(m, H)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn672(m, g, i, 0, j, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
e:
	l = 1
	m.StepsLeft = a - 1
	Fn671(m, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = k
		h = f
		i = f
		j = f
		goto b
	}
a:
	m.StepsLeft = a
	return
c:
	q = 16
	x = *(*int32)(unsafe.Add(b, uint32(e)+12))
	m.StepsLeft = a - 1
	y = Fn10596(m, e+q)
	b = m.M
	a = m.StepsLeft
	if x == y {
		r = e
		goto g
	}
	g = 9
	h = d
	i = 1
	j = q
	goto b
f:
	n = 1
	m.StepsLeft = a - 1
	o = Fn689(m, d, n)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if o != 0 {
		e = o
		goto c
	}
	g = 9
	h = d
	i = n
	j = 16
	goto b
}
func Fn1256(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, w, c, i, j, k, x, l, g, n, o, p, y, q, h, z int32
	var e, f, r, A, B, s, t, u, v, C int32
	_ = A
	d = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(i) {
		goto e
	}
	l = 0
	if i == l {
		e = d
		f = l
		goto a
	}
	g = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if n != 6 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)))
	if q != 0 {
		h = q
		goto c
	}
	e = d
	f = 0
a:
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	if e != 0 {
		goto g
	}
	r = 4
h:
	m.StepsLeft = a - 1
	A = Fn1360(m, r, c+4)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
i:
	m.G0 = c + 16
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn672(m, t, v, 0, s, u)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto i
e:
	j = 1
	k = 0
	m.StepsLeft = a - 1
	Fn671(m, k, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		s = 0
		t = j
		u = k
		v = d
		goto d
	}
b:
	m.StepsLeft = a
	return
c:
	z = *(*int32)(unsafe.Add(b, uint32(h)+12))
	e = h + 16
	f = z
	goto a
f:
	o = 1
	if n == o {
		e = d
		f = 0
		goto a
	}
	m.StepsLeft = a - 1
	p = Fn689(m, g, 1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if p != 0 {
		h = p
		goto c
	}
	s = 5
	t = 9
	u = g
	v = o
	goto d
g:
	r = 2
	goto h
}
func Fn1270(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, d, e, i, f, g, j, k, l, n, o, r, p, s, h int32
	q = m.G0
	c = q - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = base.B2i32(e|32 == 120)
	if i == 0 {
		goto e
	}
	f = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if i == 0 {
		goto a
	}
	if base.B2i32(uint32(g-48) < 10)|base.B2i32(uint32(g|32-97) < 6) == 0 {
		goto b
	}
	if e|32 != 120 {
		goto a
	}
	l = 16
	n = f
f:
	m.StepsLeft = b - 1
	o = Fn10580(m, n, c+12, l)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	s = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(s != 59)|base.B2i32(1114111 < o) != 0 {
		h = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	h = 0
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return h
b:
	h = -1
	goto c
d:
	if 9 < uint32((j-48)&255) {
		goto b
	}
	l = 10
	n = k
	goto f
e:
	j = e
	k = d
	goto d
a:
	j = g
	k = f
	goto d
g:
	m.StepsLeft = b
	return 0
}
func Fn1274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, h, i, e, f, j, k, l, c, d, n, o, p, q, g int32
	a = l2
	switch l1 {
	case 0:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto a
	default:
		g = 0
	}
c:
	return g
a:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	g = 1
	goto c
b:
	if uint32(a) <= 127 {
		goto a
	}
	if uint32(a) <= 2047 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	c = 63
	d = 128
	n = a&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(n)
	o = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	p = int32(uint32(a)>>6)&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12)&c | d
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(q)
	return 4
d:
	h = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(h)
	i = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(i)
	return 2
e:
	e = 63
	f = 128
	j = a&e | f
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(j)
	k = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(k)
	l = int32(uint32(a)>>6)&e | f
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(l)
	return 3
}
func Fn1308(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, q, r, s, i, t, u, v, j, k, w, e, x, l, f int32
	var n, y, z, g, A, o, p, d int32
	var B, C int64
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if q&32 == h {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != 0 {
		d = h
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = v
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j & k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = w&k | j&1
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return d
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f&1 == 0 {
		g = f
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		g = f
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = z
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	C = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = C
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = o & p
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = g&p | o&1
	d = l
	goto a
f:
	e = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == e {
		d = e
		goto a
	}
	l = e
	goto b
e:
	m.StepsLeft = b - 1
	r = Fn1309(m, c, l1)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	switch r - 1 {
	case 0:
	case 1:
		d = 1
		goto a
	default:
		goto f
	}
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		l = i
		goto b
	}
	d = i
	goto a
d:
	m.StepsLeft = b
	return 0
}
func Fn1430(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, h, l, n, d, i, e, g, o, f, j, k, p int32
	if l0 == 0 {
		goto c
	}
	c = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if h != 58 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if l != 47 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if n != 47 {
		goto a
	}
	d = c + 3
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if i == 0 {
		goto b
	}
	if i == 64 {
		goto g
	}
	d = d + 1
	goto f
c:
	m.StepsLeft = a
	return 8762000
a:
	c = c + 1
	goto d
b:
	m.StepsLeft = a
	return l0
e:
	if h == 0 {
		goto b
	}
	goto a
g:
	e = 3
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = c + e
	if base.B2i32(uint32(g) < uint32(d))&base.B2i32(uint32(e-3) <= 2) != 0 {
		goto i
	}
	f = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = f + g
	k = int32(*(*uint8)(unsafe.Add(b, uint32(f+d))))
	if k != 0 {
		goto k
	}
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(p)
	goto b
i:
	o = 46
	*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(o)
	e = e + 1
	goto h
k:
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(k)
	f = f + 1
	goto j
}
func Fn1464(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, f, p, g, q, h, d, r, i, s, t, j, k, l, n int32
	var u, v, e, w, x int32
	var y, z float64
	o = m.G0
	c = o - 16
	m.G0 = c
	f = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != f {
		goto d
	}
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r&254 == 4 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	s = Fn700(m, d, c+12, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	j = i
	k = d
	l = 9
	n = 22
g:
	m.StepsLeft = b - 1
	Fn672(m, l, j, 0, n, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w == 4 {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_ceil(z)
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = v
	goto c
d:
	g = 1
	m.StepsLeft = b - 1
	Fn671(m, g, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		h = 0
		j = h
		k = 0
		l = f
		n = h
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = d
	goto c
h:
	m.StepsLeft = b - 1
	y = Fn4670(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = y
	goto b
}
func Fn1465(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, c, f, p, g, q, h, d, r, i, s, t, j, k, l, n int32
	var u, v, e, w, x int32
	var y, z float64
	o = m.G0
	c = o - 16
	m.G0 = c
	f = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != f {
		goto d
	}
	d = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r&254 == 4 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	s = Fn700(m, d, c+12, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	j = i
	k = d
	l = 9
	n = 22
g:
	m.StepsLeft = b - 1
	Fn672(m, l, j, 0, n, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if w == 4 {
		goto h
	}
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_floor(z)
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = v
	goto c
d:
	g = 1
	m.StepsLeft = b - 1
	Fn671(m, g, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		h = 0
		j = h
		k = 0
		l = f
		n = h
		goto g
	}
a:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = d
	goto c
h:
	m.StepsLeft = b - 1
	y = Fn4670(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = y
	goto b
}
func Fn1504(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, d, n, i, o, p, q, r, f, e, c, s, j, g, h, t int32
	var k int32
	l = m.G0
	d = l - 16
	m.G0 = d
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if n == 4 {
		goto b
	}
	m.StepsLeft = a - 1
	o = Fn697(m, l1, d+12, 1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+12))
	f = r
d:
	if f != 0 {
		goto e
	}
	e = 1
f:
	m.StepsLeft = a - 1
	c = Fn4978(m, e&8+24)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	j = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(c))) = 94489280513
	*(*uint8)(unsafe.Add(b, uint32(e+c+16))) = uint8(j)
	g = f
	h = e + 15
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(g&15)+uint32(_consts[47]))))
	*(*uint8)(unsafe.Add(b, uint32(h+c))) = uint8(t)
	k = int32(uint32(g) >> 4)
	if k != 0 {
		g = k
		h = h - 1
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
h:
	m.G0 = d + 16
	m.StepsLeft = a
	return
b:
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = i
	f = i
	goto d
a:
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn677(m, 1, 0, l1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto h
e:
	e = int32(uint32(35-base.I32_clz(f)) >> 2)
	goto f
}
func Fn1523(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, g, o, p, q, r, s, h, d, t, i, j, f int32
	var u int32
	var v, e, w int64
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(g-4)))
	p = *(*int32)(unsafe.Add(a, uint32(g-8)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32, int32))(m, c, o)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	d = Fn4978(m, h&-8+24)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	j = d + 16
	f = j
	e = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == base.I64_extend_i32_u(i)<<3 {
		goto e
	}
	w = int64(uint64(v) >> (uint(e&4294967288) % 64))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
	f = f + 1
	e = e + 8
	goto d
a:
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
		goto a
	}
b:
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(i+j))) = uint8(u)
	goto a
	goto a
}
func Fn1526(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, f, l, n, o, g, p, q, e, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, h, G, H int32
	_, _ = y, G
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = d - 8
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 1073741824 <= uint32(l) {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g != 0 {
		e = g
		goto c
	}
	m.StepsLeft = b - 1
	p = Fn4383(m, d)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
c:
	m.StepsLeft = b - 1
	r = Fn4533(m, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	v = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn4543(m, x, 8448511, 8, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d-4)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, A, B)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	h = 0
	m.StepsLeft = b - 1
	G = Fn506(m, h, 8592613, h)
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
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	n = Fn4381(m, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
	goto c
}
func Fn1558(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, x, n, y, f, z, A, o, p, B, q, r, s, t, C int32
	var g, h, c, D, u, v, d, e, i, E, F, j, G, H, I, J int32
	var w int32
	k = 0
	l = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != l {
		goto c
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto d
	}
	o = 1
	m.StepsLeft = b - 1
	p = Fn689(m, f, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto b
	}
	q = f
	r = 9
	s = o
	t = 4
e:
	m.StepsLeft = b - 1
	Fn672(m, r, s, 0, t, q)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	c = Fn4981(m, h, 2, 24)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	u = h << 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	v = c + 16
	d = v
	e = g + 16
	i = h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto g
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(u+v))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J&64 != 0 {
		goto h
	}
	w = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	m.StepsLeft = b
	return
c:
	n = 1
	m.StepsLeft = b - 1
	Fn671(m, n, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		q = k
		r = l
		s = k
		t = 0
		goto e
	}
a:
	m.StepsLeft = b
	return
d:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	g = A
	goto b
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>4))+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	j = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G&15)+uint32(_consts[48]))))
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(H)
	d = d + 2
	e = e + j
	i = i - j
	goto f
h:
	w = 6
	goto i
}
func Fn1585(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, d, o, f, p, q, r, h, s, i, t, u, e, g, j int32
	var v, w, k, l, x int32
	n = m.G0
	b = n - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o == 6 {
		e = l1
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if f&65280 != 0 {
		goto c
	}
	h = f
d:
	if h&255 == 6 {
		goto e
	}
	m.StepsLeft = c - 1
	i = Fn702(m, b, 1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 0 {
		e = b
		g = i
		goto b
	}
	m.StepsLeft = c - 1
	Fn677(m, 1, 4, b)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = b
f:
	m.StepsLeft = c - 1
	Fn4647(m, l)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c - 1
	j = Fn4730(m, g)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if w&64 != 0 {
		goto h
	}
	k = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	if e != b {
		goto g
	}
	l = e
	goto f
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	h = r
	goto d
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	e = b
	g = s
	goto b
a:
	m.StepsLeft = c
	return
h:
	k = 6
	goto i
}
func Fn1587(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, b, d, o, f, p, q, r, h, s, i, t, u, e, g, j int32
	var v, w, k, l, x int32
	n = m.G0
	b = n - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if o == 6 {
		e = l1
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if f&65280 != 0 {
		goto c
	}
	h = f
d:
	if h&255 == 6 {
		goto e
	}
	m.StepsLeft = c - 1
	i = Fn702(m, b, 1)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i != 0 {
		e = b
		g = i
		goto b
	}
	m.StepsLeft = c - 1
	Fn677(m, 1, 4, b)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = b
f:
	m.StepsLeft = c - 1
	Fn4647(m, l)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	m.StepsLeft = c
	return
b:
	m.StepsLeft = c - 1
	j = Fn4729(m, g, 0)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if w&64 != 0 {
		goto h
	}
	k = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	if e != b {
		goto g
	}
	l = e
	goto f
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	h = r
	goto d
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	e = b
	g = s
	goto b
a:
	m.StepsLeft = c
	return
h:
	k = 6
	goto i
}
func Fn1691(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, v, i, w, j, k, x, l, n, o, p, y, c, z, e, g int32
	var A, B, C, q, D, r, E, s, t, f, F, G, d, H, I, J int32
	var K, L, N, O, P, Q, u, R, S int32
	_ = R
	h = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != h {
		goto f
	}
	k = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 7 {
		goto g
	}
	l = k
	n = 9
	o = 6
	p = 1
h:
	m.StepsLeft = b - 1
	Fn672(m, n, p, 0, o, l)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A&4 != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = r + (E|g)<<2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == -1 {
		goto c
	}
	f = t + r
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if g == F {
		goto k
	}
l:
	s = f + 12
	goto j
f:
	i = 1
	m.StepsLeft = b - 1
	Fn671(m, i, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		j = 0
		l = j
		n = h
		o = 0
		p = j
		goto h
	}
a:
	m.StepsLeft = b
	return
b:
	u = 0
	m.StepsLeft = b - 1
	R = Fn506(m, u, 8424888, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = b
	return
m:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn717(m, e, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	N = Fn794(m, L, e, 8550581, 6, 1, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	m.StepsLeft = b - 1
	Fn1680(m, e-16, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	if d != 0 {
		goto o
	}
e:
	goto b
d:
	goto n
c:
	d = 0
	goto d
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(B) <= uint32(g) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = C + 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if D != 0 {
		d = q
		goto d
	}
	goto c
k:
	G = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if G == 0 {
		d = f
		goto d
	}
	goto l
o:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if H == 7 {
		goto m
	}
	goto e
	goto e
}
func Fn1725(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, k, s, l, t, n, o, p, q, u, v, c, w, d, x, r int32
	var y, z, A, B, C, e, D, E, F, g, h, i, j, G int32
	f = 0
	k = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != k {
		goto d
	}
	n = l0 + 48
	o = 1
	p = 6
	q = 9
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 10 {
		goto e
	}
	c = n
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 7 {
		g = c
		h = q
		i = o
		j = p
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(x) {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	e = C
i:
	D = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(D) <= 1 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4590(m, e, l2, 0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn672(m, h, i, 0, j, g)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	l = 1
	m.StepsLeft = b - 1
	Fn671(m, l, l)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = f
		h = k
		i = f
		j = f
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	c = v + 8
	goto f
g:
	m.StepsLeft = b - 1
	r = Fn4533(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if z&64 != 0 {
		e = r
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A - 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B != 7 {
		g = c
		h = q
		i = o
		j = p
		goto b
	}
	goto h
j:
	m.StepsLeft = b - 1
	Fn4588(m, e, 152, l2, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1753(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, b, d, e, g, s, h, t, u, v, i, w, j, x, k, l int32
	var y, z, f, n, o, p, q int32
	r = m.G0
	b = r - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	t = Fn4703(m, e, d)
	a = m.M
	c = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = t
b:
	m.G0 = b + 32
	n = 0 - f
	if n != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = base.B2i32(uint32(p) < uint32(o)) - base.B2i32(uint32(o) < uint32(p))
g:
	m.StepsLeft = c
	return q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	m.StepsLeft = c - 1
	y = Fn4702(m, b+16, b)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w&64 != 0 {
		goto h
	}
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = x
	l = 4
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 != 0 {
		goto k
	}
	i = 262
l:
	k = d
	l = i
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if s < g {
		goto m
	}
	h = -1
n:
	f = h
	goto b
m:
	h = 1
	goto n
a:
	m.StepsLeft = c
	return 0
k:
	i = 6
	goto l
h:
	j = 6
	goto i
f:
	q = n
	goto g
}
func Fn1761(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, b, d, e, h, r, i, s, t, u, j, v, k, w, l, n int32
	var x, y, f, o, p, g int32
	q = m.G0
	b = q - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto d
	}
	if d == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	s = Fn4703(m, e, d)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
f:
	if f != 0 {
		g = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = base.B2i32(uint32(p) < uint32(o)) - base.B2i32(uint32(o) < uint32(p))
b:
	m.G0 = b + 32
	m.StepsLeft = c
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	x = Fn4702(m, b+16, b)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = w
	n = 4
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 != 0 {
		goto j
	}
	j = 262
k:
	l = d
	n = j
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r < h {
		goto l
	}
	i = -1
m:
	g = i
	goto b
l:
	i = 1
	goto m
a:
	m.StepsLeft = c
	return 0
j:
	j = 6
	goto k
g:
	k = 6
	goto h
}
func Fn1871(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var q, c, i, j, k, r, l, n, o, s, d, t, u, p, v, w int32
	var e, f, g, h, x, y, z, A, B int32
	var C int64
	_ = A
	q = m.G0
	c = q - 32
	m.G0 = c
	i = 1
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = i
	j = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto d
	}
	n = l0 + 48
	o = 9
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if s != 7 {
		e = i
		f = n
		g = o
		h = 6
		goto c
	}
	if j == 1 {
		goto b
	}
	d = l0 - -64
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if t == 4 {
		goto e
	}
	p = 2
	m.StepsLeft = a - 1
	v = Fn696(m, d, c+28, p)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	e = p
	f = d
	g = o
	h = 0
c:
	m.StepsLeft = a - 1
	Fn672(m, g, e, 0, h, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	Fn1802(m, c+20)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(c)+20))
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = C
	z = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	A = Fn1870(m, c+8, n, z, l1)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
d:
	k = 1
	m.StepsLeft = a - 1
	Fn671(m, k, 2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		l = 0
		e = l
		f = 0
		g = k
		h = l
		goto c
	}
a:
	m.StepsLeft = a
	return
e:
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = u
	goto b
}
func Fn2019(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, F, u, G, e, c, H, i, f, I, v, w, j, k, x int32
	var y, J, K, z, g, A, h, B, L, l, N, O, P, C, D, Q int32
	var n, E, R, o, p, q, r, s, S int32
	d = 0
	t = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != t {
		goto d
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[49]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto e
	}
	n = c
f:
	E = 1
	if n == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = 3
	p = E
	q = e
	r = R + 16
	s = 0
b:
	m.StepsLeft = b - 1
	Fn672(m, o, p, r, s, q)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto h
	}
	m.StepsLeft = b
	return
d:
	u = 1
	m.StepsLeft = b - 1
	Fn671(m, u, u)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G == 0 {
		o = t
		p = d
		q = d
		r = d
		s = 0
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		l = i
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f == c {
		l = i
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if I&1 != 0 {
		goto i
	}
	z = f
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = base.B2i32(g == c)
	if g == c {
		h = A
		goto a
	}
	if g != 0 {
		z = g
		goto j
	}
	h = A
a:
	B = h
k:
	if B == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	l = L
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N-48)))
	P = *(*int32)(unsafe.Add(a, uint32(l-8)))
	C = 1
	if int32(uint32(O)>>(uint(P-C)%32))&C != 0 {
		goto m
	}
	D = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	m.StepsLeft = b
	return
l:
	Q = *(*int32)(unsafe.Add(a, _consts[49]))
	n = Q
	goto f
i:
	v = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if v == 0 {
		goto o
	}
	w = v + 1
	j = 0
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = w - 1
	x = 0
	y = base.B2i32(k != x)
	if k == x {
		h = y
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+288))
	K = *(*int32)(unsafe.Add(a, uint32(J+j)))
	if K != c {
		w = k
		j = j + 4
		goto p
	}
	h = y
	goto a
o:
	B = 0
	goto k
m:
	D = 3
	goto n
g:
	o = 9
	p = E
	q = e
	r = d
	s = 18
	goto b
}
func Fn2036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, k, f, l, n, o, c, p, q, r, s, g, h, t, u int32
	var v, d, w, i, x int32
	e = 12717112
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[2])) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0-31))))
	if k != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	if g != 0 {
		goto c
	}
d:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (x - i) >> 4
	m.StepsLeft = b
	return 0
a:
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	if f == l {
		goto e
	}
	c = f
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0-36)))
	q = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	r = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = s + 16
	goto b
e:
	m.StepsLeft = b - 1
	Fn4643(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[2]))
		c = o
		goto f
	}
g:
	m.StepsLeft = b
	return 0
c:
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if h == t {
		goto h
	}
	d = h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 8
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = w + 16
	goto d
h:
	m.StepsLeft = b - 1
	Fn4643(m, e)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	d = v
	goto i
}
func Fn2039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, d, l, n, o, c, e, g, p, q, h, r, s, t, f int32
	var u, v, i, w int32
	var x int64
	j = 12717112
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[2])) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	if d == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = n
	e = o
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto a
	}
	g = c + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if q == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if h == r {
		goto d
	}
	f = h
e:
	x = *(*int64)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(f))) = x
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = v + 16
b:
	c = c + (l<<1&8 ^ 24)
	e = e - 1
	goto c
a:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (w - i) >> 4
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn4643(m, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[2]))
		f = t
		goto e
	}
	m.StepsLeft = b
	return 0
}
func Fn2111(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, n, o, i, p, c, q, r, s, t, u, v, w, x, y, z int32
	var A, e, B, C, D, E, f, j, d, g, F, G, H, I, J, K int32
	var k, l, L, N int32
	_, _, _, _ = r, t, H, J
	h = 0
	m.StepsLeft = a - 1
	n = Fn3132(m, l0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n&255 != 81 {
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn4986(m, 1, 24)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn2115(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn2115(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	v = Fn2112(m, l0)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = v
	m.StepsLeft = a - 1
	x = Fn2112(m, l0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = x
	m.StepsLeft = a - 1
	z = Fn3139(m, l0, 24, 1)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	e = Fn2115(m, l0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = e
	if e == 0 {
		goto d
	}
	f = e
e:
	if 256 < uint32(f) {
		goto b
	}
	j = f
	d = h
	g = h
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(g) < uint32(j) {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = d
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	i = 0
	m.StepsLeft = a - 1
	Fn10345(m, i, 2, 8695387, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	C = Fn3128(m, l0)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(c)+20))
	f = E
	goto e
g:
	m.StepsLeft = a - 1
	F = Fn3132(m, l0)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	H = Fn3132(m, l0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	J = Fn3132(m, l0)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = F + 1
	if k < d {
		goto h
	}
	l = k
i:
	L = *(*int32)(unsafe.Add(b, uint32(c)+20))
	j = L
	d = l
	g = g + 1
	goto f
h:
	l = d
	goto i
}
func Fn2135(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, h, v, i, c, j, k, w, d, x, y, z, A, B, l int32
	var n, o, p, q, r, s, C, e, t, D, u, E, F int32
	_ = E
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto f
	}
	c = 0
	if f == c {
		e = c
		goto b
	}
	j = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if k != 9 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, _consts[50]))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	x = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if w != x {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(b, uint32(d)+16))
	e = A
b:
	m.StepsLeft = a - 1
	t = Fn2132(m, e)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	u = 0
	m.StepsLeft = a - 1
	E = Fn3139(m, t, u, u)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn672(m, p, s, 0, q, r)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
f:
	g = 1
	h = 0
	m.StepsLeft = a - 1
	Fn671(m, h, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		i = 0
		p = g
		q = h
		r = i
		s = i
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	l = *(*int32)(unsafe.Add(b, _consts[4]))
	if l != 0 {
		goto j
	}
	n = 9
k:
	if l != 0 {
		goto l
	}
	o = 15
m:
	p = n
	q = o
	r = j
	s = 1
	goto d
g:
	if k != 1 {
		goto e
	}
	e = c
	goto b
n:
	m.StepsLeft = a - 1
	Fn678(m, 1, 8565644, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
h:
	y = *(*int32)(unsafe.Add(b, _consts[51]))
	z = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if y != z {
		goto n
	}
	goto i
j:
	n = 1
	goto k
l:
	o = 0
	goto m
}
func Fn2164(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, g, k, c, l, e, n, o, p, q, r, s, h, t, u int32
	var i, v, w, x, f, y int32
	var z int64
	j = m.G0
	d = j - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g | 128
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	c = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(e)
	z = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	o = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	p = Fn3207(m, o, c, d, e, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = u&-129 | g&128
	i = -1
	if p != 0 {
		f = i
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 0 {
		f = i
		goto c
	}
	m.StepsLeft = b - 1
	w = Fn4685(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w - 1
c:
	m.StepsLeft = b - 1
	Fn4647(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.G0 = d + 16
		m.StepsLeft = b
		return f
	}
a:
	m.StepsLeft = b
	return 0
}
func Fn2210(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l int64
	var n, o, p, d, q, r, s, t, u, v, c, w, e, f int32
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
	n = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if n != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	k = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
a:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = l
	f = 1
e:
	m.StepsLeft = b
	return f
c:
	o = 9406752
	p = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	d = m.T0[p].(func(*base.Module, int32, int32) int32)(m, o, 4)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	if d == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto a
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
d:
	u = 9406752
	v = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	c = m.T0[v].(func(*base.Module, int32, int32) int32)(m, u, 16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	if c == 0 {
		f = 0
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	i = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto a
}
func Fn2230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, t, g, h, u, v, w, x, y, i, l, z, A, B, k, n int32
	var d, c, C, D, E, o, f, F, p, G, H, I, J, q, K, r int32
	var L, N, s, e int32
	j = 0
	t = m.G0
	g = t - 16
	m.G0 = g
	if base.B2i32(l0 == j)|base.B2i32(base.B2i32(l1 == j) == base.B2i32(l2 != j)) != 0 {
		e = 2
		goto a
	}
	h = 0
	u = *(*int32)(unsafe.Add(a, _consts[54]))
	if u == h {
		i = h
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[55]))
	if v == 0 {
		i = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[56]))
	if w == 0 {
		i = h
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[57]))
	if x == 0 {
		i = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[58]))
	i = base.B2i32(y != 0)
c:
	if i != 1 {
		goto i
	}
	if l1 == 0 {
		goto e
	}
	if l0 == 0 {
		goto j
	}
	l = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z != 0 {
		k = l
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A != 0 {
		k = l
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = base.B2i32(B != 0)
f:
	n = k
k:
	if n == 0 {
		goto l
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		f = d
		goto b
	}
	c = l1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto n
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch C - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		o = c
		goto g
	default:
		f = d
	case 4:
		goto o
	}
b:
	if f != 0 {
		goto e
	}
	e = 1
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
i:
	e = 10
	goto a
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if F != 1 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == G {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32, int32))(m, 9406752, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto d
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	if l1 == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if J == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	r = 8
	m.StepsLeft = b - 1
	L = Fn2203(m, l0+r, g+r)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L != 0 {
		goto s
	}
	s = 3
t:
	e = s
	goto a
j:
	n = 0
	goto k
l:
	e = 12
	goto a
n:
	f = 1
	goto b
g:
	c = o + 1
	goto m
o:
	if l2-c < 3 {
		f = d
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch D - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		f = d
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch E - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		o = c + 2
		goto g
	default:
		f = d
		goto b
	}
d:
	m.StepsLeft = b
	return 0
p:
	e = 0
	goto a
q:
	m.StepsLeft = b - 1
	q = Fn2226(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if q != 0 {
		e = q
		goto a
	}
	goto r
s:
	s = 0
	goto t
}
func Fn2235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aj, o, h, p, c, ak, L, N, q, al, O, r, am, s, t int32
	var an, P, ao, i, ap, d, aq, ar, as, at, au, av, aw, ax, u, ay int32
	var Q, R, az, S, v, aA, T, U, w, aB, x, y, aC, V, aD, j int32
	var aE, e, aF, W, aG, aH, aI, aJ, aK, aL, aM, z, aN, X, Y, aO int32
	var Z, A, aP, aa, ab, B, aQ, C, D, aR, ac, aS, k, aT, f, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, E, a2, ad, ae, a3, af, F, a4, ag int32
	var ah, G, a5, H, I, a6, ai, a7, l, a8, n, a9, ba, bb, bc, bd int32
	var be, bf, J, bg, g int32
	K = 0
	aj = m.G0
	o = aj - 16
	m.G0 = o
	h = 1
	if base.B2i32(l0 == K)|base.B2i32(l1 == K)|base.B2i32(uint32(l2) <= uint32(l1)) != 0 {
		g = h
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(p)
	c = o + 12
	if uint32(l2) <= uint32(l1) {
		i = p
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	L = ak - 48
	switch L {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3, 4, 5, 6, 7, 8, 9:
		goto y
	default:
		i = p
	}
b:
	d = i
f:
	if base.B2i32(d == 0)|base.B2i32(uint32(l2) <= uint32(d)) != 0 {
		g = h
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aq != 46 {
		g = h
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ar - 1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
C:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ay)
	Q = d + 1
	R = 0
	if uint32(l2) <= uint32(Q) {
		j = R
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	S = az - 48
	switch S {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3, 4, 5, 6, 7, 8, 9:
		goto G
	default:
		j = R
	}
c:
	e = j
g:
	if base.B2i32(e == 0)|base.B2i32(uint32(l2) <= uint32(e)) != 0 {
		g = h
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aF != 46 {
		g = h
		goto a
	}
	W = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aG - W {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
K:
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aN)
	X = e + 1
	Y = 0
	if uint32(l2) <= uint32(X) {
		k = Y
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Z = aO - 48
	switch Z {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3, 4, 5, 6, 7, 8, 9:
		goto O
	default:
		k = Y
	}
d:
	f = k
h:
	if base.B2i32(f == 0)|base.B2i32(uint32(l2) <= uint32(f)) != 0 {
		g = h
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aU != 46 {
		g = h
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch aV - 1 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	default:
	}
S:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a2)
	ad = f + 1
	ae = 0
	if uint32(l2) <= uint32(ad) {
		l = ae
		goto e
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	af = a3 - 48
	switch af {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3, 4, 5, 6, 7, 8, 9:
		goto W
	default:
		l = ae
	}
e:
	n = l
i:
	if n != l2 {
		g = h
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch a9 - 1 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
aa:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bg)
	g = 0
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return g
n:
	m.StepsLeft = b - 1
	ap = Fn2237(m, c, l1+2, l2)
	a = m.M
	b = m.StepsLeft
	d = ap
	goto f
y:
	m.StepsLeft = b - 1
	Fn2234(m, c, L&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ao = Fn2237(m, c, l1+1, l2)
	a = m.M
	b = m.StepsLeft
	i = ao
	goto b
ab:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = am - 48
	switch s {
	case 0, 1, 2, 3, 4:
		goto ac
	case 5:
		goto ad
	case 6, 7, 8, 9:
		goto ae
	default:
		i = r
		goto b
	}
o:
	d = l2
	goto f
x:
	m.StepsLeft = b - 1
	Fn2234(m, c, 2)
	a = m.M
	b = m.StepsLeft
	r = l1 + 1
	if uint32(r) < uint32(l2) {
		goto ab
	}
	goto o
w:
	N = 1
	m.StepsLeft = b - 1
	Fn2234(m, c, N)
	a = m.M
	b = m.StepsLeft
	q = l1 + N
	if uint32(l2) <= uint32(q) {
		goto o
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	O = (al - 48) & 255
	if 9 < uint32(O) {
		i = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn2234(m, c, O)
	a = m.M
	b = m.StepsLeft
	goto n
v:
	m.StepsLeft = b - 1
	Fn2234(m, c, 0)
	a = m.M
	b = m.StepsLeft
	d = l1 + 1
	goto f
ae:
	m.StepsLeft = b - 1
	Fn2234(m, c, s&255)
	a = m.M
	b = m.StepsLeft
	d = l1 + 2
	goto f
ad:
	m.StepsLeft = b - 1
	Fn2234(m, c, 5)
	a = m.M
	b = m.StepsLeft
	t = l1 + 2
	if uint32(l2) <= uint32(t) {
		i = l2
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	P = (an - 48) & 255
	if 5 < uint32(P) {
		i = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn2234(m, c, P)
	a = m.M
	b = m.StepsLeft
	d = l1 + 3
	goto f
ac:
	m.StepsLeft = b - 1
	Fn2234(m, c, s&255)
	a = m.M
	b = m.StepsLeft
	goto n
j:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	goto C
B:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	u = av + (aw*10 + ax*100)
	goto j
A:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	u = at + au*10
	goto j
z:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	u = as
	goto j
p:
	m.StepsLeft = b - 1
	aE = Fn2237(m, c, d+3, l2)
	a = m.M
	b = m.StepsLeft
	e = aE
	goto g
G:
	m.StepsLeft = b - 1
	Fn2234(m, c, S&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aD = Fn2237(m, c, d+2, l2)
	a = m.M
	b = m.StepsLeft
	j = aD
	goto c
af:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	x = aB - 48
	switch x {
	case 0, 1, 2, 3, 4:
		goto ag
	case 5:
		goto ah
	case 6, 7, 8, 9:
		goto ai
	default:
		j = w
		goto c
	}
q:
	e = l2
	goto g
F:
	U = 2
	m.StepsLeft = b - 1
	Fn2234(m, c, U)
	a = m.M
	b = m.StepsLeft
	w = d + U
	if uint32(w) < uint32(l2) {
		goto af
	}
	goto q
E:
	m.StepsLeft = b - 1
	Fn2234(m, c, 1)
	a = m.M
	b = m.StepsLeft
	v = d + 2
	if uint32(l2) <= uint32(v) {
		goto q
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	T = (aA - 48) & 255
	if 9 < uint32(T) {
		j = v
		goto c
	}
	m.StepsLeft = b - 1
	Fn2234(m, c, T)
	a = m.M
	b = m.StepsLeft
	goto p
D:
	m.StepsLeft = b - 1
	Fn2234(m, c, 0)
	a = m.M
	b = m.StepsLeft
	e = d + 2
	goto g
ai:
	m.StepsLeft = b - 1
	Fn2234(m, c, x&255)
	a = m.M
	b = m.StepsLeft
	e = d + 3
	goto g
ah:
	m.StepsLeft = b - 1
	Fn2234(m, c, 5)
	a = m.M
	b = m.StepsLeft
	y = d + 3
	if uint32(l2) <= uint32(y) {
		j = l2
		goto c
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	V = (aC - 48) & 255
	if 5 < uint32(V) {
		j = y
		goto c
	}
	m.StepsLeft = b - 1
	Fn2234(m, c, V)
	a = m.M
	b = m.StepsLeft
	e = d + 4
	goto g
ag:
	m.StepsLeft = b - 1
	Fn2234(m, c, x&255)
	a = m.M
	b = m.StepsLeft
	goto p
k:
	*(*uint8)(unsafe.Add(a, uint32(l0+W))) = uint8(z)
	goto K
J:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = aK + (aL*10 + aM*100)
	goto k
I:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = aI + aJ*10
	goto k
H:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = aH
	goto k
r:
	m.StepsLeft = b - 1
	aT = Fn2237(m, c, e+3, l2)
	a = m.M
	b = m.StepsLeft
	f = aT
	goto h
O:
	m.StepsLeft = b - 1
	Fn2234(m, c, Z&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aS = Fn2237(m, c, e+2, l2)
	a = m.M
	b = m.StepsLeft
	k = aS
	goto d
aj:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = aQ - 48
	switch C {
	case 0, 1, 2, 3, 4:
		goto ak
	case 5:
		goto al
	case 6, 7, 8, 9:
		goto am
	default:
		k = B
		goto d
	}
s:
	f = l2
	goto h
N:
	ab = 2
	m.StepsLeft = b - 1
	Fn2234(m, c, ab)
	a = m.M
	b = m.StepsLeft
	B = e + ab
	if uint32(B) < uint32(l2) {
		goto aj
	}
	goto s
M:
	m.StepsLeft = b - 1
	Fn2234(m, c, 1)
	a = m.M
	b = m.StepsLeft
	A = e + 2
	if uint32(l2) <= uint32(A) {
		goto s
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aa = (aP - 48) & 255
	if 9 < uint32(aa) {
		k = A
		goto d
	}
	m.StepsLeft = b - 1
	Fn2234(m, c, aa)
	a = m.M
	b = m.StepsLeft
	goto r
L:
	m.StepsLeft = b - 1
	Fn2234(m, c, 0)
	a = m.M
	b = m.StepsLeft
	f = e + 2
	goto h
am:
	m.StepsLeft = b - 1
	Fn2234(m, c, C&255)
	a = m.M
	b = m.StepsLeft
	f = e + 3
	goto h
al:
	m.StepsLeft = b - 1
	Fn2234(m, c, 5)
	a = m.M
	b = m.StepsLeft
	D = e + 3
	if uint32(l2) <= uint32(D) {
		k = l2
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ac = (aR - 48) & 255
	if 5 < uint32(ac) {
		k = D
		goto d
	}
	m.StepsLeft = b - 1
	Fn2234(m, c, ac)
	a = m.M
	b = m.StepsLeft
	f = e + 4
	goto h
ak:
	m.StepsLeft = b - 1
	Fn2234(m, c, C&255)
	a = m.M
	b = m.StepsLeft
	goto r
l:
	*(*uint8)(unsafe.Add(a, uint32(l0+2))) = uint8(E)
	goto S
R:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = aZ + (a0*10 + a1*100)
	goto l
Q:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = aX + aY*10
	goto l
P:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	E = aW
	goto l
t:
	m.StepsLeft = b - 1
	a8 = Fn2237(m, c, f+3, l2)
	a = m.M
	b = m.StepsLeft
	n = a8
	goto i
W:
	m.StepsLeft = b - 1
	Fn2234(m, c, af&255)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn2237(m, c, f+2, l2)
	a = m.M
	b = m.StepsLeft
	l = a7
	goto e
an:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = a5 - 48
	switch H {
	case 0, 1, 2, 3, 4:
		goto ao
	case 5:
		goto ap
	case 6, 7, 8, 9:
		goto aq
	default:
		l = G
		goto e
	}
u:
	n = l2
	goto i
V:
	ah = 2
	m.StepsLeft = b - 1
	Fn2234(m, c, ah)
	a = m.M
	b = m.StepsLeft
	G = f + ah
	if uint32(G) < uint32(l2) {
		goto an
	}
	goto u
U:
	m.StepsLeft = b - 1
	Fn2234(m, c, 1)
	a = m.M
	b = m.StepsLeft
	F = f + 2
	if uint32(l2) <= uint32(F) {
		goto u
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ag = (a4 - 48) & 255
	if 9 < uint32(ag) {
		l = F
		goto e
	}
	m.StepsLeft = b - 1
	Fn2234(m, c, ag)
	a = m.M
	b = m.StepsLeft
	goto t
T:
	m.StepsLeft = b - 1
	Fn2234(m, c, 0)
	a = m.M
	b = m.StepsLeft
	n = f + 2
	goto i
aq:
	m.StepsLeft = b - 1
	Fn2234(m, c, H&255)
	a = m.M
	b = m.StepsLeft
	n = f + 3
	goto i
ap:
	m.StepsLeft = b - 1
	Fn2234(m, c, 5)
	a = m.M
	b = m.StepsLeft
	I = f + 3
	if uint32(l2) <= uint32(I) {
		l = l2
		goto e
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ai = (a6 - 48) & 255
	if 5 < uint32(ai) {
		l = I
		goto e
	}
	m.StepsLeft = b - 1
	Fn2234(m, c, ai)
	a = m.M
	b = m.StepsLeft
	n = f + 4
	goto i
ao:
	m.StepsLeft = b - 1
	Fn2234(m, c, H&255)
	a = m.M
	b = m.StepsLeft
	goto t
m:
	*(*uint8)(unsafe.Add(a, uint32(l0+3))) = uint8(J)
	goto aa
Z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	J = bd + (be*10 + bf*100)
	goto m
Y:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	J = bb + bc*10
	goto m
X:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	J = ba
	goto m
}
func Fn2239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h int32
	if uint32(l2) <= uint32(l1) {
		goto a
	}
	c = l2 - l1
	if c <= 1 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	switch d - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto d
	default:
	}
	m.StepsLeft = a - 1
	Fn2248(m, l0, l1+1)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a - 1
	Fn2248(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	goto c
d:
	if c == 2 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+2)))
	switch e - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto e
	default:
	}
	m.StepsLeft = a - 1
	Fn2248(m, l0, l1+2)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	goto c
e:
	m.StepsLeft = a
	return l1 + 3
b:
	m.StepsLeft = a
	return 0
}
func Fn2254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, f, g, d, h, i, j, e, k, l, n int32
	b = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l2) <= uint32(b) {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	switch g - 33 {
	case 0, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto e
	default:
	case 25:
		goto f
	case 31:
		goto g
	}
	m.StepsLeft = a - 1
	Fn2248(m, l0, b)
	c = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
g:
	i = *(*int32)(unsafe.Add(c, uint32(l0)))
	*(*int32)(unsafe.Add(c, uint32(i)+12)) = b
	j = *(*int32)(unsafe.Add(c, uint32(l0)))
	e = b + 1
	*(*int32)(unsafe.Add(c, uint32(j)+16)) = e
	m.StepsLeft = a - 1
	k = Fn2255(m, l0, e, l2)
	c = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a
	return k
d:
	m.StepsLeft = a - 1
	Fn2248(m, l0, l2)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f == 0 {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
f:
	b = b + 1
	goto c
e:
	m.StepsLeft = a - 1
	d = Fn2252(m, l0, b, l2)
	c = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto c
	}
	goto b
	goto b
}
func Fn2260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var b, f, c, g, d int32
	b = 0
	if base.B2i32(l0 == b)|base.B2i32(uint32(l1) <= uint32(l0)) != 0 {
		d = b
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	switch f - 65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto b
	default:
		d = b
	}
a:
	m.StepsLeft = a
	return d
b:
	c = l0 + 1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l1) <= uint32(c) {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
	switch g - 43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		goto e
	default:
		d = b
		goto a
	}
d:
	d = 1
	goto a
e:
	c = c + 1
	goto c
}
func Fn2261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, d, e, q, r, s, t, u, f, g, v, h, w, i, x int32
	var k, y, z, A, B, C, l, D, n, E, F, G, o, c int32
	j = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	if base.B2i32(l0 == j)|base.B2i32(base.B2i32(l1 == j) == base.B2i32(l2 != j)) != 0 {
		c = 2
		goto a
	}
	e = 0
	q = *(*int32)(unsafe.Add(a, _consts[54]))
	if q == e {
		f = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[55]))
	if r == 0 {
		f = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[56]))
	if s == 0 {
		f = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[57]))
	if t == 0 {
		f = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[58]))
	f = base.B2i32(u != 0)
b:
	if f != 1 {
		goto g
	}
	if l1 == 0 {
		goto e
	}
	g = 0
	if base.B2i32(l1 == g)|base.B2i32(uint32(l2) <= uint32(l1)) != 0 {
		i = g
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch v - 65 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto h
	default:
		i = g
	}
d:
	if i != 0 {
		goto e
	}
	c = 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
g:
	c = 10
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if x != 1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == y {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32, int32))(m, 9406752, k)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if l1 == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if D == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	F = Fn2203(m, l0, d+8)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != 0 {
		goto l
	}
	o = 3
m:
	c = o
	goto a
h:
	h = l1 + 1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(h) {
		goto o
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch w - 43 {
	case 0, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79:
		goto p
	default:
		i = g
		goto d
	}
o:
	i = 1
	goto d
p:
	h = h + 1
	goto n
c:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	B = Fn2211(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 1 {
		goto q
	}
	l = 0
r:
	c = l
	goto a
q:
	l = 3
	goto r
j:
	m.StepsLeft = b - 1
	n = Fn2226(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if n != 0 {
		c = n
		goto a
	}
	goto k
l:
	o = 0
	goto m
}
func Fn2269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, r, d, e, s, t, u, v, w, f, k, x, y, z, i, l int32
	var j, g, A, n, B, o, C, D, E, F, p, G, H, I, q, c int32
	h = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	if base.B2i32(l0 == h)|base.B2i32(base.B2i32(l1 == h) == base.B2i32(l2 != h)) != 0 {
		c = 2
		goto a
	}
	e = 0
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	if s == e {
		f = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	if t == 0 {
		f = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	if u == 0 {
		f = e
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[57]))
	if v == 0 {
		f = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	f = base.B2i32(w != 0)
b:
	if f != 1 {
		goto g
	}
	if l1 == 0 {
		goto d
	}
	if l0 == 0 {
		goto h
	}
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x != 0 {
		i = k
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y != 0 {
		i = k
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = base.B2i32(z != 0)
e:
	l = i
i:
	if l == 0 {
		goto j
	}
	j = 0
	if base.B2i32(l1 == j)|base.B2i32(l2 == j) == j {
		goto k
	}
l:
	n = 0
m:
	if n != 0 {
		goto d
	}
	c = 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
g:
	c = 10
	goto a
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if B != 1 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if o == C {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32, int32))(m, 9406752, o)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	if l1 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if F == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	m.StepsLeft = b - 1
	H = Fn2203(m, l0+40, d+8)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if H != 0 {
		goto q
	}
	q = 3
r:
	c = q
	goto a
h:
	l = 0
	goto i
j:
	c = 13
	goto a
k:
	g = l1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(g) {
		goto t
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((A-48)&255) < 10 {
		g = g + 1
		goto s
	}
	goto l
t:
	n = 1
	goto m
c:
	m.StepsLeft = b
	return 0
n:
	c = 0
	goto a
o:
	m.StepsLeft = b - 1
	p = Fn2226(m, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if p != 0 {
		c = p
		goto a
	}
	goto p
q:
	q = 0
	goto r
}
func Fn2273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, g, h, q, r, s, t, u, i, d, c, v, w, x, k int32
	var e, y, l, z, A, B, C, n, D, E, F, o, f int32
	j = 0
	p = m.G0
	g = p - 16
	m.G0 = g
	if base.B2i32(l0 == j)|base.B2i32(base.B2i32(l1 == j) == base.B2i32(l2 != j)) != 0 {
		f = 2
		goto a
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[54]))
	if q == h {
		i = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[55]))
	if r == 0 {
		i = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[56]))
	if s == 0 {
		i = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[57]))
	if t == 0 {
		i = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[58]))
	i = base.B2i32(u != 0)
c:
	if i != 1 {
		goto h
	}
	if l1 == 0 {
		goto e
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		e = d
		goto b
	}
	c = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch v - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		k = c
		goto f
	default:
		e = d
	case 4:
		goto k
	}
b:
	if e != 0 {
		goto e
	}
	f = 1
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
h:
	f = 10
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if y != 1 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, 9406752, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	if l1 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if C == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	m.StepsLeft = b - 1
	E = Fn2203(m, l0+56, g+8)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if E != 0 {
		goto o
	}
	o = 3
p:
	f = o
	goto a
j:
	e = 1
	goto b
f:
	c = k + 1
	goto i
k:
	if l2-c < 3 {
		e = d
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch w - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		e = d
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch x - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		k = c + 2
		goto f
	default:
		e = d
		goto b
	}
d:
	m.StepsLeft = b
	return 0
l:
	f = 0
	goto a
m:
	m.StepsLeft = b - 1
	n = Fn2226(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if n != 0 {
		f = n
		goto a
	}
	goto n
o:
	o = 0
	goto p
}
func Fn2274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, p, g, h, q, r, s, t, u, i, d, c, v, w, x, k int32
	var e, y, l, z, A, B, C, n, D, E, F, o, f int32
	j = 0
	p = m.G0
	g = p - 16
	m.G0 = g
	if base.B2i32(l0 == j)|base.B2i32(base.B2i32(l1 == j) == base.B2i32(l2 != j)) != 0 {
		f = 2
		goto a
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[54]))
	if q == h {
		i = h
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[55]))
	if r == 0 {
		i = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[56]))
	if s == 0 {
		i = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[57]))
	if t == 0 {
		i = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[58]))
	i = base.B2i32(u != 0)
c:
	if i != 1 {
		goto h
	}
	if l1 == 0 {
		goto e
	}
	d = 0
	if base.B2i32(l1 == d)|base.B2i32(l2 == d) != 0 {
		e = d
		goto b
	}
	c = l1
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l2) <= uint32(c) {
		goto j
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch v - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		k = c
		goto f
	default:
		e = d
	case 4:
		goto k
	}
b:
	if e != 0 {
		goto e
	}
	f = 1
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return f
h:
	f = 10
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if y != 1 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[58]))
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32, int32))(m, 9406752, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto d
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	if l1 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if C == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	m.StepsLeft = b - 1
	E = Fn2203(m, l0 - -64, g+8)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	if E != 0 {
		goto o
	}
	o = 3
p:
	f = o
	goto a
j:
	e = 1
	goto b
f:
	c = k + 1
	goto i
k:
	if l2-c < 3 {
		e = d
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch w - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
	default:
		e = d
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch x - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		k = c + 2
		goto f
	default:
		e = d
		goto b
	}
d:
	m.StepsLeft = b
	return 0
l:
	f = 0
	goto a
m:
	m.StepsLeft = b - 1
	n = Fn2226(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if n != 0 {
		f = n
		goto a
	}
	goto n
o:
	o = 0
	goto p
}
func Fn2288(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, c, l, e, i, n, o, w, j, x, y, f, p, k, q, r int32
	var z, d, g, A, s, h, B, t, C, D, E, u int32
	_ = D
	v = m.G0
	c = v - 16
	m.G0 = c
	if l0 < 0 {
		goto a
	}
	y = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(y)
	f = l0
	p = c + 15
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = p - 1
	q = 10
	r = base.I32_div_u_s(f, q)
	z = f - r*q | 48
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(z)
	if 9 < uint32(f) {
		f = r
		p = k
		goto b
	}
	d = k
c:
	g = 0
	m.StepsLeft = a - 1
	A = Fn10596(m, d)
	b = m.M
	a = m.StepsLeft
	s = A + d
	if base.B2i32(d == g)|base.B2i32(s == g) == g {
		goto d
	}
e:
	t = 0
f:
	if t == 0 {
		goto g
	}
	u = g
h:
	m.G0 = c + 16
	m.StepsLeft = a
	return u
a:
	l = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+15)) = uint8(l)
	e = l - l0
	i = c + 14
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = 10
	o = base.I32_div_u_s(e, n)
	w = e - o*n | 48
	*(*uint8)(unsafe.Add(b, uint32(i))) = uint8(w)
	j = i - 1
	if 9 < uint32(e) {
		e = o
		i = j
		goto i
	}
	x = 45
	*(*uint8)(unsafe.Add(b, uint32(j))) = uint8(x)
	d = j
	goto c
d:
	h = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(s) <= uint32(h) {
		goto k
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if uint32((B-48)&255) < 10 {
		h = h + 1
		goto j
	}
	goto e
k:
	t = 1
	goto f
g:
	*(*int32)(unsafe.Add(b, uint32(c))) = 8409511
	C = *(*int32)(unsafe.Add(b, _consts[59]))
	m.StepsLeft = a - 1
	D = Fn527(m, C, 0, 8591232, c)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		u = -1
		goto h
	}
	m.StepsLeft = a
	return 0
}
func Fn2370(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	if 194727 < uint32(l0) {
		a = 65535
		goto a
	}
	if uint32(l0) <= 65517 {
		goto c
	}
	if uint32(l0) < 131210 {
		a = 65535
		goto a
	}
	if uint32(l0) < 172369 {
		goto d
	}
	if uint32(l0) < 194708 {
		a = 65535
		goto a
	}
	if l0 == 194727 {
		a = 65535
		goto a
	}
	b = 12256704
	c = -389416
b:
	d = int32(*(*uint16)(unsafe.Add(e, uint32(c+(b+l0<<1)))))
	a = d
a:
	return a & 65535
c:
	if uint32(l0-167) < 939 {
		goto e
	}
	if uint32(l0) < 8211 {
		a = 65535
		goto a
	}
	if uint32(l0) < 40882 {
		goto f
	}
	if uint32(l0) <= 64011 {
		a = 65535
		goto a
	}
	b = 12171360
	c = -128024
	goto b
e:
	b = 12104128
	c = -334
	goto b
f:
	b = 12106016
	c = -16422
	goto b
d:
	b = 12174384
	c = -262420
	goto b
}
func Fn2465(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	f := m.M
	var n, c, b, d, s, a, g, h, t, o, p, q, i, r, j, k int32
	var u, l int32
	n = 0
	if base.B2i32(uint32(l0-39419) < 149581)|base.B2i32(1237575 < uint32(l0)) != 0 {
		l = 2097151
		goto b
	}
	if l0 == 7457 {
		l = 59335
		goto b
	}
	c = 207
	b = n
	d = n
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if uint32(c) <= uint32(d) {
		goto d
	}
	a = int32(uint32(c-d)>>1) + d
	g = *(*int32)(unsafe.Add(f, uint32(a<<3)+uint32(_consts[60])))
	if uint32(g) < uint32(l0) {
		goto e
	}
	if uint32(l0) < uint32(g) {
		goto f
	}
	o = a
	p = g
g:
	j = p
	k = o
c:
	u = *(*int32)(unsafe.Add(f, uint32(k<<3)+uint32(_consts[61])))
	l = u + l0 - j
b:
	m.StepsLeft = e
	return l
f:
	q = 0
	i = a - 1
	if i == q {
		c = q
		b = a
		goto a
	}
	r = *(*int32)(unsafe.Add(f, uint32(i<<3)+uint32(_consts[60])))
	if uint32(l0) < uint32(r) {
		c = i
		b = a
		goto a
	}
	j = r
	k = i
	goto c
d:
	s = *(*int32)(unsafe.Add(f, uint32(b<<3)+uint32(_consts[60])))
	o = b
	p = s
	goto g
e:
	h = a + 1
	if uint32(c) <= uint32(h) {
		b = a
		d = h
		goto a
	}
	t = *(*int32)(unsafe.Add(f, uint32(h<<3)+uint32(_consts[60])))
	if uint32(t) <= uint32(l0) {
		b = a
		d = h
		goto a
	}
	j = g
	k = a
	goto c
}
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, c, h, r, s, t, i, j, k, e, u, f, v, g, l, n int32
	var w, x, o, y, z, p, A, q int32
	d = 0
	c = l0 + 52
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if r == d {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = l2 + 2
	if uint32(j^-1) < uint32(i) {
		g = d
		goto a
	}
	k = i + j
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if uint32(k) <= uint32(u) {
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn2360(m, h, e, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	if f == 0 {
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	g = f
a:
	l = g
e:
	n = l
f:
	if n == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = w + x
	y = 47
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(y)
	if l2 != 0 {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = l2 + z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = p
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(A+p))) = uint8(q)
	m.StepsLeft = b
	return q
b:
	m.StepsLeft = b - 1
	s = Fn2567(m, c, h, l2+1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		n = s
		goto f
	}
d:
	m.StepsLeft = b
	return 0
c:
	l = e
	goto e
g:
	m.StepsLeft = b
	return 2
h:
	base.MemoryCopy(m, o+1, l1, l2)
	goto i
}
func Fn2622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	d := m.M
	var f, l, n, g, o, h, a int64
	var i, t, u, j, p, q, r, k, s, e, v, b int32
	f = 0
	if uint32(l1) <= uint32(l0) {
		goto c
	}
	i = l0 + 1
	if uint32(l1) <= uint32(i) {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	if t != 48 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(d, uint32(i))))
	if u|32 != 120 {
		goto d
	}
	j = l0 + 2
	l = 16
	p = 10324816
e:
	q = 20
	if uint32(l1) <= uint32(j) {
		b = q
		a = f
		goto a
	}
	r = j
	k = q
	s = p
	n = l
f:
	e = r
	g = f
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(l1) <= uint32(e) {
		b = k
		a = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(d, uint32(e))))
	o = int64(*(*uint8)(unsafe.Add(d, uint32(s+v))))
	if o == 255 {
		goto h
	}
	h = n*g + o
	if uint64(h) < 4294967296 {
		e = e + 1
		g = h
		goto g
	}
	b = k
	a = h
a:
	*(*int64)(unsafe.Add(d, uint32(l2))) = a
	m.StepsLeft = c
	return b
c:
	b = 1
	a = f
	goto a
b:
	r = l0
	k = 0
	s = 10324560
	n = 10
	goto f
d:
	j = i
	l = 8
	p = 10333632
	goto e
h:
	b = 1
	a = 0
	goto a
}
func Fn2690(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, v, c, h, w, i, x, d, j, k, l, y, n, o, p, q int32
	var z, r, e, A, s, t, u, B, C, f, D, E, F, G int32
	_ = F
	g = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	h = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != h {
		goto f
	}
	d = l0 + 48
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j == 6 {
		goto g
	}
	k = 1
	if j == k {
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn689(m, d, 1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto c
	}
	n = 9
	o = d
	p = k
	q = 5
h:
	m.StepsLeft = b - 1
	Fn672(m, n, p, 0, q, o)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(u)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.StepsLeft = b - 1
	f = m.T0[C].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	E = *(*int32)(unsafe.Add(a, uint32(f-4)))
	m.StepsLeft = b - 1
	F = Fn2280(m, E, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
b:
	t = 1
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		goto i
	}
	s = 262
j:
	t = s
	goto e
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		goto b
	}
	e = r
	goto c
f:
	i = 1
	m.StepsLeft = b - 1
	Fn671(m, i, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		n = h
		o = g
		p = g
		q = 0
		goto h
	}
a:
	m.StepsLeft = b
	return
i:
	s = 6
	goto j
}
func Fn2715(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, e, n, f, g, o, p, d, q, r, s, h, t int32
	var u, i, v, w, x, y, z, A, B, C int32
	_, _ = y, B
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(e-4)))
	f = 0
	g = e - 8
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	d = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, f, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&64 != 0 {
		goto e
	}
	h = 262
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	m.StepsLeft = b - 1
	t = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b - 1
	i = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.StepsLeft = b - 1
	Fn4546(m, i, 8516021, 3, c+16)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	y = Fn4551(m, x, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10397548
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	B = Fn4551(m, A, c)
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
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn2711(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	h = 6
	goto f
}
func Fn2736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, r, h, s, c, t, u, i, j, v, k, l, n, o, w int32
	var d, x, y, p, z, A, e, B, q, C int32
	f = 0
	g = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != g {
		goto d
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	j = Fn689(m, c, i)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto c
	}
	k = 9
	l = c
	n = i
	o = 4
f:
	m.StepsLeft = b - 1
	Fn672(m, k, n, 0, o, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	x = m.T0[l4].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	m.StepsLeft = b - 1
	Fn790(m, z, p, l2, l3, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if q&65280 == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	goto b
d:
	h = 1
	m.StepsLeft = b - 1
	Fn671(m, h, h)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		k = g
		l = f
		n = f
		o = 0
		goto f
	}
a:
	m.StepsLeft = b
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	d = u
	goto c
}
func Fn2844(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, s, c, t, l, u, e, v, w, n, o, x, f, p, y, g int32
	var h, i, j, z, A, B, q, C, D, k, E, F, G, r int32
	d = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if t != 2 {
		goto e
	}
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if v == 6 {
		goto f
	}
	n = 1
	m.StepsLeft = a - 1
	o = Fn689(m, e, n)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if o != 0 {
		f = o
		goto b
	}
	g = 4
	h = e
	i = n
	j = 9
c:
	m.StepsLeft = a - 1
	Fn672(m, j, i, 0, g, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = a
	return
g:
	A = *(*int32)(unsafe.Add(b, uint32(f)+12))
	B = *(*int32)(unsafe.Add(b, uint32(p)))
	m.StepsLeft = a - 1
	q = Fn2845(m, B, c+12)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	k = Fn2839(m, f+16, A, q, D, -1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, q)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	G = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if G&64 != 0 {
		goto h
	}
	r = 262
i:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = r
	goto d
e:
	l = 2
	m.StepsLeft = a - 1
	Fn671(m, l, l)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		g = d
		h = d
		i = d
		j = 1
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	p = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if y == 7 {
		goto g
	}
	g = 6
	h = p
	i = 2
	j = 9
	goto c
f:
	w = *(*int32)(unsafe.Add(b, uint32(e)))
	f = w
	goto b
h:
	r = 6
	goto i
}
func Fn2846(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, n, s, c, t, u, o, p, v, g, h, w, q, i, j int32
	var k, l, x, y, r, d, z, A, B, C, D int32
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if f == e {
		goto d
	}
	c = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 6 {
		goto e
	}
	o = 1
	m.StepsLeft = a - 1
	p = Fn689(m, c, o)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto b
	}
	i = 9
	j = o
	k = c
	l = 4
c:
	m.StepsLeft = a - 1
	Fn672(m, i, j, 0, l, k)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	y = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if h != 0 {
		goto g
	}
	r = 0
h:
	m.StepsLeft = a - 1
	d = Fn2839(m, g+16, y, r, h, 1)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return
d:
	n = 1
	m.StepsLeft = a - 1
	Fn671(m, n, -1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		i = n
		j = e
		k = e
		l = 0
		goto c
	}
a:
	m.StepsLeft = a
	return
b:
	h = f - 1
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+27)))
	if w&8 == 0 {
		goto f
	}
	if h != 0 {
		goto k
	}
	q = 1
l:
	i = 10
	j = q
	k = c
	l = 0
	goto c
e:
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	g = u
	goto b
k:
	q = f
	goto l
g:
	r = l0 - -64
	goto h
i:
	A = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.StepsLeft = a - 1
	B = Fn1306(m, d+16, A)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = B
	goto j
}
func Fn2931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, g, h, e, i, j, k, l, n, o, p, q, f, r, s, c int32
	var t, u, v, w, x int32
	_ = r
	d = *(*int32)(unsafe.Add(b, _consts[62]))
	if d != 0 {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(b, _consts[63]))
	if e != 0 {
		goto d
	}
e:
	m.StepsLeft = a - 1
	Fn4563(m, 12712068)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12712204)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3151(m, 8480241)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3151(m, 8478602)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3151(m, 8478607)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1926(m, 12635876, 1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, _consts[64]))
	if f != 0 {
		goto f
	}
g:
	m.StepsLeft = a - 1
	r = Fn1288(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = -48
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12710316)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4563(m, 12710360)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a - 1
	Fn4563(m, d)
	b = m.M
	a = m.StepsLeft
	g = m.ExcPending
	if g == 0 {
		h = *(*int32)(unsafe.Add(b, _consts[62]))
		m.StepsLeft = a - 1
		Fn10608(m, h)
		b = m.M
		a = m.StepsLeft
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn4563(m, e)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, _consts[63]))
	m.StepsLeft = a - 1
	Fn10608(m, j)
	b = m.M
	a = m.StepsLeft
	goto e
f:
	m.StepsLeft = a - 1
	Fn10608(m, f)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[64])) = 0
	goto g
i:
	t = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[65])))
	u = *(*int32)(unsafe.Add(b, uint32(t)+12))
	m.StepsLeft = a - 1
	Fn1374(m, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = c + 8
	goto h
}
func Fn2954(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, c, e, l, f, n, g, d, h, o, i, p, q int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[66]))
	if c == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, _consts[67])) = 0
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	if e&128 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	g = 0
	*(*int32)(unsafe.Add(a, _consts[66])) = g
	d = *(*int32)(unsafe.Add(a, _consts[68]))
	if d == g {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	i = o - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	if h&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
d:
	m.StepsLeft = b - 1
	Fn4647(m, 12716160)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
g:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto c
}
func Fn2962(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, f, g, i, n, o, d, p, j, q, r, s, t, e, u int32
	var k, v, w, x, y, z int32
	var l int64
	h = 0
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = h
	g = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+20))
	n = *(*int32)(unsafe.Add(b, uint32(c)+24))
	if uint32(n) <= uint32(f) {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4647(m, i+g)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = f + 1
	g = g + 16
	goto d
e:
	m.StepsLeft = a - 1
	Fn4930(m, i)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(d)))
	j = p - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = j
	if j == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if r&-1008 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn4630(m, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.StepsLeft = a - 1
	Fn708(m, c)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(e)))
	k = u - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = k
	if k == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if w&-1008 != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn4630(m, e)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(c))) = l
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn4369(m, d)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
g:
	m.StepsLeft = a - 1
	Fn4369(m, e)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2983(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, t, b, u, g, h, v, i, j, w, x, f, k, l, n, o int32
	var p, q, r, y, s, z, A int32
	var d int64
	e = 0
	t = m.G0
	b = t - 96
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(c, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(c, uint32(b)+64)) = d
	u = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = e
	g = 1
	if u != g {
		goto c
	}
	j = l0 + 48
	m.StepsLeft = a - 1
	w = Fn707(m, j, b+16, b - -64, b+12)
	c = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if f != 0 {
		goto e
	}
	k = 9
f:
	if f != 0 {
		goto g
	}
	l = 12
h:
	n = j
	o = k
	p = f
	q = 1
	r = l
i:
	m.StepsLeft = a - 1
	Fn672(m, o, q, p, r, n)
	c = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
j:
	m.G0 = b + 96
	m.StepsLeft = a
	return
d:
	s = *(*int32)(unsafe.Add(c, _consts[70]))
	if s != 0 {
		goto k
	}
b:
	m.StepsLeft = a - 1
	Fn708(m, b - -64)
	c = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
c:
	h = 1
	m.StepsLeft = a - 1
	Fn671(m, h, h)
	c = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		i = 0
		n = i
		o = g
		p = e
		q = e
		r = i
		goto i
	}
a:
	m.StepsLeft = a
	return
e:
	k = 2
	goto f
g:
	l = 0
	goto h
k:
	m.StepsLeft = a - 1
	Fn71(m, s, b - -64, 1148)
	c = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, g, v, w, o, e, j, k, x, h, p, f, y, l, n, q int32
	var r, c, i, z, A, s, d, B, C, D, E, F, G, t, H int32
	_, _ = C, E
	u = m.G0
	g = u - 16
	m.G0 = g
	if l3 == 2 {
		goto e
	}
	if l1 == 0 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if G != 0 {
		goto f
	}
	t = l4
g:
	m.StepsLeft = b - 1
	Fn2989(m, l0, l1, l2, l3, t)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
d:
	m.G0 = g + 16
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	v = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 775
	*(*int32)(unsafe.Add(a, _consts[72])) = v
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < j {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j <= 47 {
		goto h
	}
i:
	h = e + 16
	p = g + 12
	f = 0
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = base.B2i32(y == 45)
	n = int32(*(*int8)(unsafe.Add(a, uint32(h+l))))
	if base.B2i32(n == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		d = f
		goto a
	}
	q = k - l
	r = 10
	if base.B2i32(r < q)|base.B2i32(q == r)&base.B2i32(51 <= n) != 0 {
		d = f
		goto a
	}
	c = n - 48
	i = l + 1
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	if k == i {
		goto k
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
	s = (A - 48) & 255
	if 9 < uint32(s) {
		d = f
		goto a
	}
	c = c*10 + s
	i = i + 1
	goto j
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	E = Fn4537(m, o, e, 12711600)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto d
h:
	if j != 45 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((x-58)&255) < 246 {
		goto c
	}
	goto i
l:
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.StepsLeft = b - 1
	C = Fn4553(m, o, B, 12711600)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto d
a:
	goto l
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if z == 45 {
		goto m
	}
	if c < 0 {
		d = f
		goto a
	}
n:
	d = 1
	goto a
m:
	if c-1 < 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0 - c
	goto n
f:
	t = 12711600
	goto g
}
func Fn3024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, u, f, g, h, i, v, w, j, k, x, l, n, y int32
	var z, e, A, o, p, q, r, B, C, D, s, E, F, G int32
	var H int64
	_ = A
	m.StepsLeft = b - 1
	d = Fn3023(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if d == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u < 0 {
		goto b
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1|g&16 != 0 {
		goto d
	}
	h = f
e:
	if h == 0 {
		goto f
	}
	n = f
g:
	if n != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+56))
	e = z & 61440
	A = base.B2i32(e == 4096)
	if e == 4096 {
		goto h
	}
	o = 0
i:
	p = 0
	if e != 8192 {
		goto j
	}
	q = p
k:
	if e == 4096 {
		goto l
	}
	r = q
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y&-35 | o | r
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if B&32 == 0 {
		goto n
	}
	if l3 != 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	H = Fn10435(m, D)
	a = m.M
	b = m.StepsLeft
	s = base.I32_wrap_i64(H)
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = s
	if s != -1 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[73]))
	if E != 70 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = F | 1
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G & -33
a:
	m.StepsLeft = b
	return d
c:
	m.StepsLeft = b
	return 0
d:
	h = g & 4
	goto e
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = w
q:
	m.StepsLeft = b - 1
	k = Fn10416(m, j, c+32)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto r
	}
	l = 4
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x&-5 | l
	n = k
	goto g
p:
	m.StepsLeft = b - 1
	v = Fn10548(m, i)
	a = m.M
	b = m.StepsLeft
	j = v
	goto q
r:
	l = 0
	goto s
h:
	o = 2
	goto i
j:
	q = 32
	goto k
l:
	r = p
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = -1
	C = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = C | 1
	m.StepsLeft = b
	return d
o:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	m.StepsLeft = b
	return d
}
func Fn3056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, d, e, k, f, l, c, n, o, p, g, q, r, h, i, s int32
	j = l5
	d = *(*int32)(unsafe.Add(a, _consts[74]))
	if d == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	c = Fn4954(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if l1 != 0 {
		goto d
	}
	g = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if l3 != 0 {
		goto f
	}
	h = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
i:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s + 1
b:
	m.StepsLeft = b
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e&64 != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4930(m, l2)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn10608(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	o = Fn4987(m, l1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = o
	goto e
f:
	m.StepsLeft = b - 1
	q = Fn4987(m, l3)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = q
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	goto i
}
func Fn3080(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, e, s, f, g, t, u, c, v, w, x, y, h, i, j int32
	var k, l, n, o, z, p, A, q, B, C, D int32
	d = 1
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if r != d {
		goto c
	}
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(b, _consts[4]))
	if h != 0 {
		goto f
	}
	i = 14
g:
	if h != 0 {
		goto h
	}
	j = 9
i:
	k = i
	l = j
	n = g
	o = 1
j:
	m.StepsLeft = a - 1
	Fn672(m, l, o, 0, k, n)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn3050(m)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	q = Fn3132(m, p)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3053(m, p)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q == -1 {
		goto k
	}
	D = *(*int32)(unsafe.Add(b, uint32(q&255<<2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(b, uint32(l1))) = D
	m.StepsLeft = a
	return
c:
	e = 1
	m.StepsLeft = a - 1
	Fn671(m, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = a
	return
d:
	u = *(*int32)(unsafe.Add(b, _consts[50]))
	c = *(*int32)(unsafe.Add(b, uint32(g)))
	v = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, _consts[51]))
	x = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = a - 1
	Fn678(m, 1, 8565644, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	i = 0
	goto g
h:
	j = 1
	goto i
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
}
func Fn3085(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, r, e, s, f, g, t, u, c, v, w, x, y, h, i, j int32
	var k, l, n, o, z, p, A, q, B int32
	d = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != d {
		goto c
	}
	g = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if h != 0 {
		goto f
	}
	i = 9
g:
	if h != 0 {
		goto h
	}
	j = 14
i:
	k = j
	l = i
	n = g
	o = 1
j:
	m.StepsLeft = b - 1
	Fn672(m, l, o, 0, k, n)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn3050(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+104))
	m.StepsLeft = b - 1
	Fn3053(m, p)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if q == -1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	m.StepsLeft = b
	return
c:
	e = 1
	m.StepsLeft = b - 1
	Fn671(m, e, e)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = 0
		k = f
		l = d
		n = 0
		o = f
		goto j
	}
a:
	m.StepsLeft = b
	return
d:
	u = *(*int32)(unsafe.Add(a, _consts[50]))
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[51]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == x {
		goto b
	}
	m.StepsLeft = b - 1
	Fn678(m, 1, 8565644, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	i = 1
	goto g
h:
	j = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
}
func Fn3090(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, c, g, h, o, e, p, q, i, j, r, s, t, k, l int32
	var f, u int32
	d = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto e
	}
	if g == 0 {
		goto a
	}
	e = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch p - 1 {
	case 0:
		i = d
		goto b
	default:
	case 3:
		goto f
	}
	j = 1
	m.StepsLeft = b - 1
	r = Fn696(m, e, c+12, j)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r == 0 {
		k = 9
		l = e
		f = j
		goto d
	}
a:
	t = *(*int32)(unsafe.Add(a, _consts[76]))
	if t == -1 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 63
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn672(m, k, f, 0, f, l)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	goto i
e:
	h = 1
	m.StepsLeft = b - 1
	Fn671(m, 0, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		k = h
		l = 0
		f = d
		goto d
	}
c:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	i = q
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[76])) = 63
	goto h
}
func Fn3116(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, g, c, h, l, i, n, o, p, d, f, q, e, r, s, t int32
	var u, v, w, j, x int32
	m.StepsLeft = b - 1
	k = Fn10596(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	g = Fn4501(m, 12716348, l0, k)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, _consts[51]))
	if h != l {
		goto b
	}
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 2
b:
	m.StepsLeft = b
	return 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	n = *(*int32)(unsafe.Add(a, _consts[77]))
	o = *(*int32)(unsafe.Add(a, _consts[78]))
	p = *(*int32)(unsafe.Add(a, _consts[79]))
	d = o
	f = p
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	v = Fn82(m, u, h)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	j = v
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = j
	goto d
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if q == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if r == i {
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
		j = e
		goto h
	}
i:
	d = d + (n<<1&8 ^ 24)
	f = f - 1
	goto e
g:
	m.StepsLeft = b
	return 0
}
func Fn3172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	a := m.M
	var cC, cK, c5, cD, cL, cM, aq, c6, c7, c8, c9, b, cN, g, i, ar int32
	var cE, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, ca, j, k, cb, l, cc, n, o, p, q, r int32
	var s, t, u, v, w, aM, x, y, cd, z, ce, A, cf, B, C, D int32
	var E, F, G, H, I, J, K, L, aN, cg, cO, aO, aP, ch, aQ, aR int32
	var ci, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, d, cj int32
	var a5, ck, a6, cl, a7, cm, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var cn, cF, cP, cQ, cR, cS, cT, cU, cG, bi, da, db, dc, dd, c, cV int32
	var h, N, bj, cH, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, co, O, P, cp, Q, cq, R, S int32
	var T, U, V, W, X, Y, Z, aa, bE, ab, ac, cr, ad, cs, ae, ct int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, bF, cu, cW, bG, bH int32
	var cv, bI, bJ, cw, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, e, cx, bX, cy, bY, cz, bZ, cA, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, cB, cI, cX, cY, cZ, c0, c1, c2, c3, c4, cJ int32
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	cK = (cC + l2) & 536870911
	*(*int32)(unsafe.Add(a, uint32(l0))) = cK
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c5 + base.B2i32(uint32(cK) < uint32(cC)) + int32(uint32(l2)>>29)
	cD = cC & 63
	if cD != 0 {
		goto b
	}
	cG = l1
	bi = l2
c:
	if uint32(bi) < 64 {
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = cG
	cV = bi & -64
	h = dc
	N = db
	bj = da
	cH = dd
e:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bk
	bl = 4
	bm = *(*int32)(unsafe.Add(a, uint32(c+bl)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bn
	bo = 12
	bp = *(*int32)(unsafe.Add(a, uint32(c+bo)))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bp
	bq = 16
	br = *(*int32)(unsafe.Add(a, uint32(c+bq)))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = br
	bs = 20
	bt = *(*int32)(unsafe.Add(a, uint32(c+bs)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c+48)))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c+56)))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c+60)))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bD
	co = 7
	O = base.I32_rotl(bk+(cH+(h&(N^bj)^bj))-680876936, co) + h
	P = base.I32_rotl(bj+bm+(O&(h^N)^N)-389564586, bo) + O
	cp = 17
	Q = base.I32_rotl(N+bn+(P&(O^h)^h)+606105819, cp) + P
	cq = 22
	R = base.I32_rotl(h+bp+(Q&(O^P)^O)-1044525330, cq) + Q
	S = base.I32_rotl(O+br+(R&(P^Q)^P)-176418897, co) + R
	T = base.I32_rotl(P+bt+(S&(R^Q)^Q)+1200080426, bo) + S
	U = base.I32_rotl(bu+Q+(T&(R^S)^R)-1473231341, cp) + T
	V = base.I32_rotl(R+bv+(U&(S^T)^S)-45705983, cq) + U
	W = base.I32_rotl(S+bw+(V&(T^U)^T)+1770035416, co) + V
	X = base.I32_rotl(T+bx+(W&(V^U)^U)-1958414417, bo) + W
	Y = base.I32_rotl(by+U+(X&(V^W)^V)-42063, cp) + X
	Z = base.I32_rotl(V+bz+(Y&(W^X)^W)-1990404162, cq) + Y
	aa = base.I32_rotl(W+bA+(Z&(X^Y)^X)+1804603682, co) + Z
	bE = base.I32_rotl(X+bB+(aa&(Z^Y)^Y)-40341101, bo) + aa
	ab = base.I32_rotl(bC+Y+(bE&(Z^aa)^Z)-1502002290, cp) + bE
	ac = base.I32_rotl(Z+bD+(ab&(aa^bE)^aa)+1236535329, cq) + ab
	cr = 5
	ad = base.I32_rotl(aa+bm+((ac^ab)&bE^ab)-165796510, cr) + ac
	cs = 9
	ae = base.I32_rotl(bE+bu+((ad^ac)&ab^ac)-1069501632, cs) + ad
	ct = 14
	af = base.I32_rotl(bz+ab+((ae^ad)&ac^ad)+643717713, ct) + ae
	ag = base.I32_rotl(ac+bk+((ae^af)&ad^ae)-373897302, bs) + af
	ah = base.I32_rotl(ad+bt+((ag^af)&ae^af)-701558691, cr) + ag
	ai = base.I32_rotl(ae+by+((ah^ag)&af^ag)+38016083, cs) + ah
	aj = base.I32_rotl(bD+af+((ai^ah)&ag^ah)-660478335, ct) + ai
	ak = base.I32_rotl(ag+br+((ai^aj)&ah^ai)-405537848, bs) + aj
	al = base.I32_rotl(ah+bx+((ak^aj)&ai^aj)+568446438, cr) + ak
	am = base.I32_rotl(ai+bC+((al^ak)&aj^ak)-1019803690, cs) + al
	an = base.I32_rotl(bp+aj+((am^al)&ak^al)-187363961, ct) + am
	ao = base.I32_rotl(ak+bw+((am^an)&al^am)+1163531501, bs) + an
	ap = base.I32_rotl(al+bB+((ao^an)&am^an)-1444681467, cr) + ao
	bF = base.I32_rotl(am+bn+((ap^ao)&an^ao)-51403784, cs) + ap
	cu = base.I32_rotl(bv+an+((bF^ap)&ao^ap)+1735328473, ct) + bF
	cW = bF ^ cu
	bG = base.I32_rotl(ao+bA+(ap&cW^bF)-1926607734, bs) + cu
	bH = base.I32_rotl(ap+bt+(cW^bG)-378558, bl) + bG
	cv = 11
	bI = base.I32_rotl(bF+bw+(bG^cu^bH)-2022574463, cv) + bH
	bJ = base.I32_rotl(bz+cu+(bH^bG^bI)+1839030562, bq) + bI
	cw = 23
	bK = base.I32_rotl(bG+bC+(bH^bI^bJ)-35309556, cw) + bJ
	bL = base.I32_rotl(bH+bm+(bK^(bI^bJ))-1530992060, bl) + bK
	bM = base.I32_rotl(bI+br+(bK^bJ^bL)+1272893353, cv) + bL
	bN = base.I32_rotl(bv+bJ+(bL^bK^bM)-155497632, bq) + bM
	bO = base.I32_rotl(bK+by+(bL^bM^bN)-1094730640, cw) + bN
	bP = base.I32_rotl(bL+bB+(bO^(bM^bN))+681279174, bl) + bO
	bQ = base.I32_rotl(bM+bk+(bO^bN^bP)-358537222, cv) + bP
	bR = base.I32_rotl(bp+bN+(bP^bO^bQ)-722521979, bq) + bQ
	bS = base.I32_rotl(bO+bu+(bP^bQ^bR)+76029189, cw) + bR
	bT = base.I32_rotl(bP+bx+(bS^(bQ^bR))-640364487, bl) + bS
	bU = base.I32_rotl(bQ+bA+(bS^bR^bT)-421815835, cv) + bT
	bV = base.I32_rotl(bD+bR+(bT^bS^bU)+530742520, bq) + bU
	bW = base.I32_rotl(bS+bn+(bT^bU^bV)-995338651, cw) + bV
	e = -1
	cx = 6
	bX = base.I32_rotl(bT+bk+(bW|(bU^e)^bV)-198630844, cx) + bW
	cy = 10
	bY = base.I32_rotl(bU+bv+(bX|(bV^e)^bW)+1126891415, cy) + bX
	cz = 15
	bZ = base.I32_rotl(bC+bV+(bY|(bW^e)^bX)-1416354905, cz) + bY
	cA = 21
	b0 = base.I32_rotl(bW+bt+(bZ|(bX^e)^bY)-57434055, cA) + bZ
	b1 = base.I32_rotl(bX+bA+(b0|(bY^e)^bZ)+1700485571, cx) + b0
	b2 = base.I32_rotl(bY+bp+(b1|(bZ^e)^b0)-1894986606, cy) + b1
	b3 = base.I32_rotl(by+bZ+(b2|(b0^e)^b1)-1051523, cz) + b2
	b4 = base.I32_rotl(b0+bm+(b3|(b1^e)^b2)-2054922799, cA) + b3
	b5 = base.I32_rotl(b1+bw+(b4|(b2^e)^b3)+1873313359, cx) + b4
	b6 = base.I32_rotl(b2+bD+(b5|(b3^e)^b4)-30611744, cy) + b5
	b7 = base.I32_rotl(bu+b3+(b6|(b4^e)^b5)-1560198380, cz) + b6
	b8 = base.I32_rotl(b4+bB+(b7|(b5^e)^b6)+1309151649, cA) + b7
	b9 = base.I32_rotl(b5+br+(b8|(b6^e)^b7)-145523070, cx) + b8
	cB = base.I32_rotl(b6+bz+(b9|(b7^e)^b8)-1120210379, cy) + b9
	cI = base.I32_rotl(bn+b7+(cB|(b8^e)^b9)+718787259, cz) + cB
	cX = h + cI + base.I32_rotl(b8+bx+(cI|(b9^e)^cB)-343485551, cA)
	cY = cI + N
	cZ = cB + bj
	c0 = b9 + cH
	c1 = -64
	c2 = c - c1
	c3 = cV + c1
	if c3 != 0 {
		c = c2
		cV = c3
		h = cX
		N = cY
		bj = cZ
		cH = c0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cZ
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c0
	c4 = c2
	cJ = bi & 63
f:
	if cJ == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+24, c4, cJ)
a:
	m.StepsLeft = f
	return
b:
	cL = l0 + 24
	cM = cL + cD
	aq = 64 - cD
	if uint32(l2) < uint32(aq) {
		goto g
	}
	if aq != 0 {
		goto h
	}
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = cL
	cN = 64
	g = c8
	i = c7
	ar = c6
	cE = c9
j:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = as
	at = 4
	au = *(*int32)(unsafe.Add(a, uint32(b+at)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = au
	av = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = av
	aw = 12
	ax = *(*int32)(unsafe.Add(a, uint32(b+aw)))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ax
	ay = 16
	az = *(*int32)(unsafe.Add(a, uint32(b+ay)))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = az
	aA = 20
	aB = *(*int32)(unsafe.Add(a, uint32(b+aA)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(b+52)))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b+56)))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b+60)))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = aL
	ca = 7
	j = base.I32_rotl(as+(cE+(g&(i^ar)^ar))-680876936, ca) + g
	k = base.I32_rotl(ar+au+(j&(g^i)^i)-389564586, aw) + j
	cb = 17
	l = base.I32_rotl(i+av+(k&(j^g)^g)+606105819, cb) + k
	cc = 22
	n = base.I32_rotl(g+ax+(l&(j^k)^j)-1044525330, cc) + l
	o = base.I32_rotl(j+az+(n&(k^l)^k)-176418897, ca) + n
	p = base.I32_rotl(k+aB+(o&(n^l)^l)+1200080426, aw) + o
	q = base.I32_rotl(aC+l+(p&(n^o)^n)-1473231341, cb) + p
	r = base.I32_rotl(n+aD+(q&(o^p)^o)-45705983, cc) + q
	s = base.I32_rotl(o+aE+(r&(p^q)^p)+1770035416, ca) + r
	t = base.I32_rotl(p+aF+(s&(r^q)^q)-1958414417, aw) + s
	u = base.I32_rotl(aG+q+(t&(r^s)^r)-42063, cb) + t
	v = base.I32_rotl(r+aH+(u&(s^t)^s)-1990404162, cc) + u
	w = base.I32_rotl(s+aI+(v&(t^u)^t)+1804603682, ca) + v
	aM = base.I32_rotl(t+aJ+(w&(v^u)^u)-40341101, aw) + w
	x = base.I32_rotl(aK+u+(aM&(v^w)^v)-1502002290, cb) + aM
	y = base.I32_rotl(v+aL+(x&(w^aM)^w)+1236535329, cc) + x
	cd = 5
	z = base.I32_rotl(w+au+((y^x)&aM^x)-165796510, cd) + y
	ce = 9
	A = base.I32_rotl(aM+aC+((z^y)&x^y)-1069501632, ce) + z
	cf = 14
	B = base.I32_rotl(aH+x+((A^z)&y^z)+643717713, cf) + A
	C = base.I32_rotl(y+as+((A^B)&z^A)-373897302, aA) + B
	D = base.I32_rotl(z+aB+((C^B)&A^B)-701558691, cd) + C
	E = base.I32_rotl(A+aG+((D^C)&B^C)+38016083, ce) + D
	F = base.I32_rotl(aL+B+((E^D)&C^D)-660478335, cf) + E
	G = base.I32_rotl(C+az+((E^F)&D^E)-405537848, aA) + F
	H = base.I32_rotl(D+aF+((G^F)&E^F)+568446438, cd) + G
	I = base.I32_rotl(E+aK+((H^G)&F^G)-1019803690, ce) + H
	J = base.I32_rotl(ax+F+((I^H)&G^H)-187363961, cf) + I
	K = base.I32_rotl(G+aE+((I^J)&H^I)+1163531501, aA) + J
	L = base.I32_rotl(H+aJ+((K^J)&I^J)-1444681467, cd) + K
	aN = base.I32_rotl(I+av+((L^K)&J^K)-51403784, ce) + L
	cg = base.I32_rotl(aD+J+((aN^L)&K^L)+1735328473, cf) + aN
	cO = aN ^ cg
	aO = base.I32_rotl(K+aI+(L&cO^aN)-1926607734, aA) + cg
	aP = base.I32_rotl(L+aB+(cO^aO)-378558, at) + aO
	ch = 11
	aQ = base.I32_rotl(aN+aE+(aO^cg^aP)-2022574463, ch) + aP
	aR = base.I32_rotl(aH+cg+(aP^aO^aQ)+1839030562, ay) + aQ
	ci = 23
	aS = base.I32_rotl(aO+aK+(aP^aQ^aR)-35309556, ci) + aR
	aT = base.I32_rotl(aP+au+(aS^(aQ^aR))-1530992060, at) + aS
	aU = base.I32_rotl(aQ+az+(aS^aR^aT)+1272893353, ch) + aT
	aV = base.I32_rotl(aD+aR+(aT^aS^aU)-155497632, ay) + aU
	aW = base.I32_rotl(aS+aG+(aT^aU^aV)-1094730640, ci) + aV
	aX = base.I32_rotl(aT+aJ+(aW^(aU^aV))+681279174, at) + aW
	aY = base.I32_rotl(aU+as+(aW^aV^aX)-358537222, ch) + aX
	aZ = base.I32_rotl(ax+aV+(aX^aW^aY)-722521979, ay) + aY
	a0 = base.I32_rotl(aW+aC+(aX^aY^aZ)+76029189, ci) + aZ
	a1 = base.I32_rotl(aX+aF+(a0^(aY^aZ))-640364487, at) + a0
	a2 = base.I32_rotl(aY+aI+(a0^aZ^a1)-421815835, ch) + a1
	a3 = base.I32_rotl(aL+aZ+(a1^a0^a2)+530742520, ay) + a2
	a4 = base.I32_rotl(a0+av+(a1^a2^a3)-995338651, ci) + a3
	d = -1
	cj = 6
	a5 = base.I32_rotl(a1+as+(a4|(a2^d)^a3)-198630844, cj) + a4
	ck = 10
	a6 = base.I32_rotl(a2+aD+(a5|(a3^d)^a4)+1126891415, ck) + a5
	cl = 15
	a7 = base.I32_rotl(aK+a3+(a6|(a4^d)^a5)-1416354905, cl) + a6
	cm = 21
	a8 = base.I32_rotl(a4+aB+(a7|(a5^d)^a6)-57434055, cm) + a7
	a9 = base.I32_rotl(a5+aI+(a8|(a6^d)^a7)+1700485571, cj) + a8
	ba = base.I32_rotl(a6+ax+(a9|(a7^d)^a8)-1894986606, ck) + a9
	bb = base.I32_rotl(aG+a7+(ba|(a8^d)^a9)-1051523, cl) + ba
	bc = base.I32_rotl(a8+au+(bb|(a9^d)^ba)-2054922799, cm) + bb
	bd = base.I32_rotl(a9+aE+(bc|(ba^d)^bb)+1873313359, cj) + bc
	be = base.I32_rotl(ba+aL+(bd|(bb^d)^bc)-30611744, ck) + bd
	bf = base.I32_rotl(aC+bb+(be|(bc^d)^bd)-1560198380, cl) + be
	bg = base.I32_rotl(bc+aJ+(bf|(bd^d)^be)+1309151649, cm) + bf
	bh = base.I32_rotl(bd+az+(bg|(be^d)^bf)-145523070, cj) + bg
	cn = base.I32_rotl(be+aH+(bh|(bf^d)^bg)-1120210379, ck) + bh
	cF = base.I32_rotl(av+bf+(cn|(bg^d)^bh)+718787259, cl) + cn
	cP = g + cF + base.I32_rotl(bg+aF+(cF|(bh^d)^cn)-343485551, cm)
	cQ = cF + i
	cR = cn + ar
	cS = bh + cE
	cT = -64
	cU = cN + cT
	if cU != 0 {
		b = b - cT
		cN = cU
		g = cP
		i = cQ
		ar = cR
		cE = cS
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cR
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cS
	cG = l1 + aq
	bi = l2 - aq
	goto c
g:
	if l2 == 0 {
		goto a
	}
	base.MemoryCopy(m, cM, l1, l2)
	m.StepsLeft = f
	return
h:
	base.MemoryCopy(m, cM, l1, aq)
	goto i
d:
	c4 = cG
	cJ = bi
	goto f
}
func Fn3222(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, r, j, B, c, f, s, e, k, t, C, u, l, v, g, h int32
	var D, w, E, F, x, n, y, o, d, p, G, H, I, J, K, i int32
	var z, A int32
	var L, N int64
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+60))
	if r != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = *(*int32)(unsafe.Add(a, uint32(q)+80))
	c = l0 + 48
	f = B
	s = r << 2
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(t|C)<<2)))
	if u == -1 {
		goto a
	}
	l = u + k
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == e {
		o = l
		goto b
	}
	g = l
	h = v
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(D != t) != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w != E {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn10583(m, h+16, e+16, w)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		o = g
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == -1 {
		goto a
	}
	n = x + k
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != e {
		g = n
		h = y
		goto h
	}
	o = n
b:
	d = o
i:
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	J = Fn4539(m, j, I, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto k
	}
	i = J
d:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	z = 4
	A = s - z
	if A != 0 {
		c = c + 16
		f = f + z
		s = A
		goto g
	}
	goto f
a:
	d = 0
	goto i
j:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G != 12 {
		N = *(*int64)(unsafe.Add(a, uint32(d)+4))
		*(*int64)(unsafe.Add(a, uint32(c+4))) = N
		*(*int32)(unsafe.Add(a, uint32(c))) = p
		i = d
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(p)))
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = H
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	i = d
	goto d
k:
	m.StepsLeft = b
	return
}
func Fn3242(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, d, l, n, e, o, p, f, q, g, r, h, s, i int32
	var t int32
	j = m.G0
	c = j - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	m.StepsLeft = a - 1
	d = Fn3193(m, l0)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3228(m, l0, k-20, l1, c+28, c+24)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = d
	e = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e
	o = *(*int32)(unsafe.Add(b, uint32(c)+24))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = o
	m.StepsLeft = a - 1
	Fn4472(m, 8590445, c)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if f&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(e)))
	g = q - 1
	*(*int32)(unsafe.Add(b, uint32(e))) = g
	if g != 0 {
		goto b
	}
	if f&128 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn4930(m, e)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if h&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)))
	i = s - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = i
	if i != 0 {
		goto c
	}
	if h&128 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn10608(m, e)
	b = m.M
	a = m.StepsLeft
	goto b
e:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto c
}
func Fn3247(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, p, q, e, f, r, s, g, t, u, h, v int32
	var d, i, w, j, x int32
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	o = Fn3248(m, l, n, c+28)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if q == 1 {
		goto c
	}
	e = 16384
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	m.StepsLeft = b - 1
	Fn4464(m, e, 8619479, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = h
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	e = 8192
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	m.StepsLeft = b - 1
	Fn4464(m, e, 8619444, c+16)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = g
	goto f
g:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn3277(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, c, f, l, g, d, i, n, j, k, o, e, p, q, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h&1 == 0 {
		goto b
	}
	c = h & -2
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if f == 1 {
		goto c
	}
	g = c + 8
	d = g
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = d + 4
	if uint32(g+f<<2) <= uint32(d) {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1 != n {
		d = i
		goto d
	}
e:
	j = f - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = j
	k = 4
	o = *(*int32)(unsafe.Add(b, uint32(g+j<<2)))
	*(*int32)(unsafe.Add(b, uint32(i-k))) = o
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	if uint32(e) < uint32(k) {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if p != e<<2 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = e << 1
	m.StepsLeft = a - 1
	q = Fn4979(m, c, e<<3+8)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = q | 1
a:
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a
	return
c:
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(b, uint32(l0))) = 0
		m.StepsLeft = a
		return
	}
f:
	m.StepsLeft = a
	return
}
func Fn3293(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, k, l, d, n, o, c, p, e, f, q, r, s, t int32
	var u, g int32
	h = 0
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if i != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3204(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b
	return g
a:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	g = u | 1
	goto c
d:
	if e == 147 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(r+s)+8)) = 0
	goto a
f:
	if int32(1)<<(uint(f)%32)&262147 != 0 {
		goto a
	}
	goto d
e:
	j = *(*int32)(unsafe.Add(a, _consts[82]))
	if j != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, _consts[84]))
	if d == 0 {
		g = l1
		goto c
	}
	m.StepsLeft = b - 1
	m.T0[d].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	if o == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[83]))
	if c == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if p&6 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	f = e - 54
	if uint32(f) <= 18 {
		goto f
	}
	goto d
g:
	m.StepsLeft = b - 1
	Fn5007(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, _consts[83])) = 0
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.StepsLeft = b
		return l
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3377(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, n, o, p, c, q, r, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e != n {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn4708(m, d, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = o
a:
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if q != 0 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if c != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	v = Fn3293(m, l0, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return v
	}
c:
	m.StepsLeft = b
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return r
b:
	m.StepsLeft = b
	return k
h:
	if c == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if u == 1 {
		l = j
		goto g
	}
	k = j
	goto b
e:
	if g == 34 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto j
	}
	h = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = h
	m.StepsLeft = b
	return l1 + 28
j:
	h = 3
	goto k
f:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3383(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, e, f, n, o, p, c, q, r, g, s, h, i, t, j, u int32
	var k, l, v, w int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e != n {
		c = 1
		goto a
	}
	if uint32(e) < 4 {
		c = 0
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn4708(m, d, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	c = o ^ 1
a:
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if q != 0 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if c != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if t != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	v = Fn3293(m, l0, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return v
	}
c:
	m.StepsLeft = b
	return 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return r
b:
	m.StepsLeft = b
	return k
h:
	if c == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if u == 1 {
		l = j
		goto g
	}
	k = j
	goto b
e:
	if g == 34 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto j
	}
	h = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = h
	m.StepsLeft = b
	return l1 + 28
j:
	h = 3
	goto k
f:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b
	return l1 + 56
}
func Fn3425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3424(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_gt(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3426(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3424(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3293(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3427(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3424(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3293(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3428(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3424(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_gt(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3429(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3424(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3293(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3430(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3424(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3293(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n <= l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3431(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch i - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	q = Fn3424(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	m.StepsLeft = b
	return q
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_gt(e, f) != 0 {
		goto c
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch o - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch j - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = u
	f = base.F64_convert_i32_s(n)
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l <= k {
		goto d
	}
	goto c
h:
	x = *(*float64)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(p)
	f = x
	goto a
i:
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	e = v
	f = w
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3432(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3424(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3293(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o <= n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3433(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3424(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3293(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_gt(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o <= n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3436(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3435(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_ge(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3437(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3435(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3293(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3438(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3435(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3293(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3439(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3435(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	m.StepsLeft = b
	return p
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_ge(e, f) != 0 {
		goto c
	}
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch n - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch i - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	e = t
	f = base.F64_convert_i32_s(l)
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < j {
		goto d
	}
	goto c
h:
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(o)
	f = w
	goto a
i:
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	e = u
	f = v
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3435(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3293(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3441(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, j, k, l, n, o, p, q, r, s, g, t, u, v int32
	var h int32
	var w, x, y, z, e, f float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch j - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	r = Fn3435(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = r
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if t != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	u = Fn3293(m, l0, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	m.StepsLeft = b
	return u
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch p - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch k - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	e = w
	f = base.F64_convert_i32_s(o)
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < l {
		goto e
	}
	goto d
i:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(q)
	f = z
	goto a
j:
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	e = x
	f = y
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, d, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, f float64
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + h
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch i - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	m.StepsLeft = b - 1
	q = Fn3435(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	m.StepsLeft = b
	return q
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+s)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
a:
	if base.F64_ge(e, f) != 0 {
		goto c
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch o - 4 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch j - 4 {
	case 0:
		goto j
	case 1:
	default:
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	e = u
	f = base.F64_convert_i32_s(n)
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l < k {
		goto d
	}
	goto c
h:
	x = *(*float64)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(p)
	f = x
	goto a
i:
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	e = v
	f = w
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn3443(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3435(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	m.StepsLeft = b
	return l1 + 56
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3293(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o < n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3444(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, k, l, n, o, p, q, r, s, t, g, u, v int32
	var w, h int32
	var x, y, z, A, e, f float64
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + j
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch k - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	m.StepsLeft = b - 1
	s = Fn3435(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = s
h:
	m.StepsLeft = b
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if u != 1 {
		h = g
		goto h
	}
	m.StepsLeft = b - 1
	v = Fn3293(m, l0, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	m.StepsLeft = b
	return v
e:
	m.StepsLeft = b
	return l1 + 56
a:
	if base.F64_ge(e, f) != 0 {
		goto d
	}
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 4 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		goto b
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch l - 4 {
	case 0:
		goto k
	case 1:
	default:
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	e = x
	f = base.F64_convert_i32_s(p)
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o < n {
		goto e
	}
	goto d
i:
	A = *(*float64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	e = base.F64_convert_i32_s(r)
	f = A
	goto a
j:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	e = y
	f = z
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn3453(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, l, c, n, o, g, p, q, r, s, i, t, f, u, e int32
	var v, j, w, x, y, h, z, A int32
	var B, C int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if n == 0 {
		h = c
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o == 10 {
		goto d
	}
	f = c
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = B
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4630(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return A + 28
b:
	C = *(*int64)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = C
	goto a
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if p != 0 {
		goto g
	}
	i = g + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if t == 0 {
		h = i
		goto b
	}
	f = i
	goto e
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.StepsLeft = b - 1
	Fn3274(m, c, d, 2, int32(uint32(r)>>31))
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	Fn4646(m, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn3461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, c, j, k, l, n, o, p, q, r, g, s, t, e, u int32
	var v, w, h, x, y, z, f int32
	i = m.G0
	d = i - 16
	m.G0 = d
	c = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch j - 4 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 6:
		goto i
	}
	m.StepsLeft = a - 1
	o = Fn3266(m, l0, c, d+8, l2)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	switch o - 4 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	f = 0
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return f
c:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+8)))
	if u&4 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(v) <= uint32(e) {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = w + e<<4
	x = int32(*(*uint8)(unsafe.Add(b, uint32(h)+8)))
	if x != 0 {
		f = h
		goto b
	}
d:
	m.StepsLeft = a - 1
	y = Fn4555(m, l0, e)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
	goto b
e:
	m.StepsLeft = a - 1
	s = Fn4542(m, l0, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
	goto b
i:
	n = *(*int32)(unsafe.Add(b, uint32(c)))
	c = n + 8
	goto f
h:
	l = *(*int32)(unsafe.Add(b, uint32(c)))
	g = l
	goto e
g:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	e = k
	goto c
j:
	r = *(*int32)(unsafe.Add(b, uint32(d)+8))
	e = r
	goto c
k:
	q = *(*int32)(unsafe.Add(b, uint32(d)+8))
	g = q
	goto e
a:
	m.StepsLeft = a
	return 0
}
func Fn3523(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, o, f, l, p, q, d, r, s, t, u, e, v int32
	var g, w, x, h, n, y, z int32
	_ = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	l = f + 8
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p == 0 {
		d = l
		goto a
	}
	m.StepsLeft = b - 1
	Fn3520(m, f, i, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = l
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + x
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if n&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
a:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[85])))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, d, d, i)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	e = d
	goto e
d:
	if k != 0 {
		d = c
		goto a
	}
	m.StepsLeft = b - 1
	Fn3270(m, j, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
		d = c
		goto a
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn3566(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, r, s, g, h, i, t, u, j, v, d, w, x, k, y int32
	var z, e, A, l, B, n, C, D, E, f, F, o, G, p, H, I int32
	var J int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 12 {
		goto d
	}
	g = c
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + h
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if t != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3270(m, h, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 12715888
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w == 12 {
		goto h
	}
	k = d
i:
	m.StepsLeft = b - 1
	Fn3564(m, g, j, k, l1, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if A == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	n = B - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if F == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	p = G - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return J + 56
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s
	goto e
f:
	j = i
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	k = x
	goto i
}
func Fn3727(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, e, o, p, f, h, i, q, g, r, s, c, j, t, u int32
	var v, w, x, k, y, z, A, l, B, C int32
	_ = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if e != 6 {
		goto d
	}
	i = d
e:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	c = 0
	j = q
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if t&10 != 0 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if u&16 == 0 {
		goto h
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = x
i:
	m.StepsLeft = b - 1
	Fn4560(m, k, j)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return C + 28
j:
	m.StepsLeft = b - 1
	g = Fn4668(m, f)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g != 0 {
		c = g
		j = g
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
d:
	if e == 0 {
		goto k
	}
	f = d
	h = e
l:
	if h&255 != 6 {
		goto j
	}
	i = f
	goto e
k:
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		p = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
		f = 12715888
		h = p
		goto l
	}
a:
	m.StepsLeft = b
	return 0
g:
	k = 12716056
	goto i
h:
	m.StepsLeft = b - 1
	v = Fn3221(m)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, c, r, s, g, i, j, t, k, l, u, n, h, v, w int32
	var x, y, o, e, z, A, B, C, D, p, E, F, G, f int32
	var H int64
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 7 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 10 {
		goto f
	}
	n = c
	h = k
g:
	switch h {
	case 0:
		o = 8510066
		goto c
	default:
	case 2:
		goto h
	case 3:
		goto i
	case 8:
		goto j
	}
	m.StepsLeft = b - 1
	y = Fn667(m, h)
	a = m.M
	b = m.StepsLeft
	e = y
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	m.StepsLeft = b - 1
	Fn4464(m, 2, 8497988, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+12)) = -1
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	if C != 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if E != 1 {
		f = p
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn3293(m, l0, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	f = F
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
e:
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + s
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	if i&65280 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	f = l1 + 28
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	goto m
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	h = u
	goto g
c:
	e = o
	goto a
i:
	o = 8535465
	goto c
h:
	e = 8542427
	goto a
j:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = x + 16
	goto a
d:
	m.StepsLeft = b
	return 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = D
	goto b
}
func Fn3785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 12 {
		goto d
	}
	h = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3782(m, h, l0+p, 8, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4646(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3806(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 12 {
		goto d
	}
	h = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3803(m, h, l0+p, 8, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4646(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3886(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, n, o, h, p, q, r, i, s, e, t, j, u, c, v int32
	var f, g, w, k, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 12 {
		goto d
	}
	h = d
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3884(m, h, l0+p, 8, l1, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if s == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	j = t - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 12 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if k&65280 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
c:
	m.StepsLeft = b - 1
	Fn4646(m, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o
	goto e
a:
	m.StepsLeft = b
	return 0
}
func Fn3932(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, g, n, h, o, i, c, j, p, q, e, f, r, k, s int32
	var t int64
	if l1 == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g == 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n == 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+27)))
	if o != 2 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if base.B2i32(3 <= uint32(i-129))&base.B2i32(i != 60) != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j - 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if k&65280 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
a:
	m.StepsLeft = b
	return
b:
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	m.StepsLeft = b - 1
	Fn4974(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b
	return
}
func Fn3986(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, f, o, p, q, r, c, s, t, u, d, g, v, w, j, k int32
	var x, h, l, y, e, z, i int32
	var A int64
	n = m.G0
	f = n - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	m.StepsLeft = b - 1
	c = Fn3289(m, l0+4, p, f+12, q+r)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if g == 0 {
		goto e
	}
	if g&65280 == 0 {
		e = d
		goto b
	}
	if g&255 == 10 {
		goto f
	}
	h = d
g:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
	e = h
b:
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	i = l1 + 28
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return i
a:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = t
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = w + 28
	goto c
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	k = j + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if x == 0 {
		e = k
		goto b
	}
	h = k
	goto g
}
func Fn4058(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, e, n, b, o, d, p, q, f, r, s, g, h, t, i, j int32
	var k int32
	var u, v int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if n == 12 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0+i))) = v
	j = t
	k = i
b:
	*(*int32)(unsafe.Add(a, uint32(l0+k)+8)) = j
	m.StepsLeft = c
	return l1 + 28
a:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o != 10 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	g = s
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+h))) = g
	j = 778
	k = h
	goto b
c:
	m.StepsLeft = c - 1
	d = Fn4954(m)
	a = m.M
	c = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
		u = *(*int64)(unsafe.Add(a, uint32(b)))
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		g = d
		goto d
	}
	m.StepsLeft = c
	return 0
}
func Fn4059(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, b, g, e, k, h, l, n, d, o, p, f, q, i int32
	var r int64
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l + 1
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	f = n
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	m.StepsLeft = c
	return l1 + 28
c:
	m.StepsLeft = c - 1
	d = Fn4954(m)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	f = d
	goto a
b:
	if g != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	e = Fn4954(m)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
		*(*int64)(unsafe.Add(a, uint32(e))) = 111669149698
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
		f = e
		goto a
	}
d:
	m.StepsLeft = c
	return 0
}
func Fn4068(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, c, o, e, p, f, q, r, s, t, d, g, u, h, v int32
	var i, w, j, k, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + n
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if o == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn4646(m, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto c
	}
a:
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if s != 0 {
		goto d
	}
	d = l & 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if d != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if v != 1 {
		j = h
		goto b
	}
	k = h
g:
	m.StepsLeft = b - 1
	x = Fn3293(m, l0, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return x
	}
c:
	m.StepsLeft = b
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t
b:
	m.StepsLeft = b
	return j
h:
	if d == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if w == 1 {
		k = i
		goto g
	}
	j = i
	goto b
e:
	if g == 34 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = d | 2
	m.StepsLeft = b
	return l1 + 28
f:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4073(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, o, f, c, p, q, r, d, s, t, u, g, v, h, i int32
	var w, j, x, k, l, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = f & 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+40))
	m.StepsLeft = b - 1
	d = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, o, c, p+f&-2)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	if t != 0 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto d
	}
	if d != c {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if w != 1 {
		k = i
		goto a
	}
	l = i
f:
	m.StepsLeft = b - 1
	y = Fn3293(m, l0, l)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		m.StepsLeft = b
		return y
	}
b:
	m.StepsLeft = b
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return u
a:
	m.StepsLeft = b
	return k
g:
	if d == c {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if x == 1 {
		l = j
		goto f
	}
	k = j
	goto a
d:
	if g == 34 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == c {
		goto i
	}
	h = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = h
	m.StepsLeft = b
	return l1 + 28
i:
	h = 2
	goto j
e:
	m.StepsLeft = b
	return l1 + 56
h:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4088(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, d, e, l, n, f, g, o, p, h, i, q, r, c, j, s int32
	var t int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + k
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if uint32(e) < 2 {
		goto b
	}
	if e == 10 {
		goto c
	}
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 34 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if o != 1 {
		c = g
		goto a
	}
	j = g
f:
	m.StepsLeft = b - 1
	s = Fn3293(m, l0, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	m.StepsLeft = b
	return s
h:
	m.StepsLeft = b
	return l1 + 56
a:
	m.StepsLeft = b
	return c
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if h == 34 {
		goto h
	}
	if h == 18 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	c = l1 + 28
	goto a
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if n == 1 {
		goto b
	}
	goto d
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
e:
	if f != 18 {
		goto j
	}
	m.StepsLeft = b
	return l1 + 56
i:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if q == 1 {
		j = i
		goto f
	}
	c = i
	goto a
g:
	m.StepsLeft = b
	return 0
}
func Fn4113(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, j, k, l, n, o, d, e, p, f, q, r, g, h, s, t int32
	var u, i int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if j&2 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+56)
	a = m.M
	c = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn4647(m, b+72)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if f&65280 != 0 {
		goto d
	}
	g = f
e:
	if g&255 != 4 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if h <= s {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if t != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
c:
	m.StepsLeft = c - 1
	k = Fn4101(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = c
		return k
	}
a:
	m.StepsLeft = c
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	g = r
	goto e
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto g
}
func Fn4181(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, t, c, u, v, g, w, x, e, y, z, l, n, A, o int32
	var h, B, C, D, E, p, f, F, G, i, j, H, k, I, q, J int32
	var r, K, L, N int32
	s = m.G0
	d = s - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if u == 8 {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 10 {
		goto g
	}
	o = c
	h = l
h:
	switch h {
	case 0:
		p = 8510066
		goto b
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 8:
		goto k
	}
	m.StepsLeft = b - 1
	E = Fn667(m, h)
	a = m.M
	b = m.StepsLeft
	f = E
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4472(m, 8498046, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + G
	j = 0
d:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if I == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn4646(m, K)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto c
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return N + 28
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + v
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if y&64 != 0 {
		i = g
		j = 6
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	i = g
	j = 262
	goto d
g:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	h = A
	goto h
b:
	f = p
	goto a
j:
	p = 8535465
	goto b
i:
	f = 8542427
	goto a
k:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = D + 16
	goto a
c:
	m.StepsLeft = b
	return 0
}
func Fn4183(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, r, c, k, s, g, t, u, e, v, w, x, y, l, n int32
	var z, o, h, A, B, C, D, p, f, E, F, i, j, G int32
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch k - 8 {
	case 0:
		goto g
	case 1:
		goto b
	case 2:
		goto h
	default:
	}
	if k != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 10 {
		goto i
	}
	o = c
	h = l
j:
	switch h {
	case 0:
		p = 8510066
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
	D = Fn667(m, h)
	a = m.M
	b = m.StepsLeft
	f = D
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	m.StepsLeft = b - 1
	Fn4472(m, 8498046, d)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + F
	j = 0
e:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return G + 28
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	c = x + 8
	goto f
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + s
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	e = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v&64 != 0 {
		i = g
		j = 6
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	i = g
	j = 262
	goto e
c:
	m.StepsLeft = b
	return 0
i:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	h = z
	goto j
d:
	f = p
	goto a
l:
	p = 8535465
	goto d
k:
	f = 8542427
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f = C + 16
	goto a
}
func Fn4188(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, l, n, o, p, q, c, r, s, f, t, g, h, u, i int32
	var v, j, k, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l == 7 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4190(m, d, e, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
d:
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if r != 0 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 18 {
		goto f
	}
	if c != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if u != 1 {
		j = h
		goto b
	}
	k = h
h:
	m.StepsLeft = b - 1
	w = Fn3293(m, l0, k)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return w
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	o = Fn4189(m, n, e, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		c = o
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
b:
	m.StepsLeft = b
	return j
i:
	if c == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if v == 1 {
		k = i
		goto h
	}
	j = i
	goto b
f:
	if f == 34 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	g = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = g
	m.StepsLeft = b
	return l1 + 28
k:
	g = 3
	goto l
g:
	m.StepsLeft = b
	return l1 + 56
j:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4196(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, d, n, o, p, q, r, c, s, t, f, u, g, h, v int32
	var i, w, j, k, x, y int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + l
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 7 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4190(m, d, e, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
d:
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if s != 0 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if f != 18 {
		goto f
	}
	if c != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if v != 1 {
		j = h
		goto b
	}
	k = h
h:
	m.StepsLeft = b - 1
	x = Fn3293(m, l0, k)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b
	return x
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	p = Fn4189(m, o, e, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = p
		goto d
	}
a:
	m.StepsLeft = b
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return t
b:
	m.StepsLeft = b
	return j
i:
	if c == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if w == 1 {
		k = i
		goto h
	}
	j = i
	goto b
f:
	if f == 34 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto k
	}
	g = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = g
	m.StepsLeft = b
	return l1 + 28
k:
	g = 3
	goto l
g:
	m.StepsLeft = b
	return l1 + 56
j:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4200(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, I, c, e, s, d, t, J, K, j, k, L, u, l, v, f int32
	var g, N, w, O, P, x, n, y, o, z, Q, R, S, T, h, U int32
	var V, W, A, X, B, Y, C, D, i, Z, aa, p, q, ab, E, ac int32
	var ad, F, ae, G, af, ag, r int32
	_ = J
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	e = l0 + H
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch (s<<7 | int32(uint32(s)>>1)) & 255 {
	case 0:
		goto k
	default:
	case 2:
		goto l
	case 3:
		goto m
	case 5:
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = l1 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if ae != 1 {
		r = F
		goto d
	}
	G = F
p:
	m.StepsLeft = b - 1
	af = Fn3293(m, l0, G)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	r = af
d:
	m.StepsLeft = b
	return r
f:
	if q == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	E = l1 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if ac == 1 {
		G = E
		goto p
	}
	r = E
	goto d
l:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if U&4 != 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = B + (Y|h)<<2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == -1 {
		goto a
	}
	i = D + B
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if h == Z {
		goto s
	}
g:
	C = i + 12
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return T
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = b - 1
	Fn3264(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	if S == 0 {
		e = 12715888
		goto c
	}
	goto t
n:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	e = Q + 8
	goto c
m:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t == 0 {
		goto u
	}
	j = t
v:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(L|j)<<2)))
	if u == -1 {
		goto h
	}
	l = u + k
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == d {
		o = l
		goto i
	}
	f = l
	g = v
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(N != j) != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w != O {
		goto j
	}
	m.StepsLeft = b - 1
	P = Fn10583(m, g+16, d+16, w)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		o = f
		goto i
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x == -1 {
		goto h
	}
	n = x + k
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != d {
		f = n
		g = y
		goto w
	}
	o = n
i:
	z = o
x:
	q = z
	goto f
u:
	m.StepsLeft = b - 1
	J = Fn4485(m, d)
	a = m.M
	b = m.StepsLeft
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = K
	goto v
h:
	z = 0
	goto x
e:
	m.StepsLeft = b
	return 0
y:
	q = p
	goto f
b:
	goto y
a:
	p = 0
	goto b
q:
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(V) <= uint32(h) {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = W + h<<4
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if X != 0 {
		p = A
		goto b
	}
	goto a
s:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aa == 0 {
		p = i
		goto b
	}
	goto g
	goto g
}
func Fn4201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, e, f, o, p, q, c, r, s, g, t, h, i, u, j int32
	var v, k, l, w, x int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + n
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e != o {
		c = 0
		goto a
	}
	if uint32(e) < 4 {
		c = 1
		goto a
	}
	m.StepsLeft = b - 1
	p = Fn4708(m, d, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	c = p
a:
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if r != 0 {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if g != 18 {
		goto e
	}
	if c != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	u = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if u != 1 {
		k = i
		goto b
	}
	l = i
g:
	m.StepsLeft = b - 1
	w = Fn3293(m, l0, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		m.StepsLeft = b
		return w
	}
c:
	m.StepsLeft = b
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return s
b:
	m.StepsLeft = b
	return k
h:
	if c == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if v == 1 {
		l = j
		goto g
	}
	k = j
	goto b
e:
	if g == 34 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto j
	}
	h = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = h
	m.StepsLeft = b
	return l1 + 28
j:
	h = 3
	goto k
f:
	m.StepsLeft = b
	return l1 + 56
i:
	m.StepsLeft = b
	return l1 + 56
}
func Fn4389(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, W, A, X, B, C, Y, Z, n, o, aa, D, p, E, g, h int32
	var ab, F, ac, ad, G, q, H, r, s, ae, af, e, i, I, J, t int32
	var u, K, ag, L, c, ah, v, N, j, O, P, w, ai, aj, f, ak int32
	var al, x, Q, R, k, S, T, l, U, y, V, d int32
	_ = Y
	z = 0
	W = m.G0
	A = W - 16
	m.G0 = A
	X = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if X != 0 {
		goto k
	}
l:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ae != 0 {
		d = z
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if af == 0 {
		d = z
		goto a
	}
	d = -1
a:
	m.G0 = A + 16
	m.StepsLeft = b
	return d
m:
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i&14 == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[87]))
	if I == 0 {
		goto n
	}
	c = I
o:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ah == c {
		goto b
	}
	if i&8 != 0 {
		goto p
	}
q:
	if i&4 != 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+32))
	x = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if c == 0 {
		goto s
	}
	Q = 1
	if x == c {
		y = Q
		goto d
	}
	R = x
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if c != k {
		goto u
	}
	S = 0
v:
	if S != 0 {
		R = k
		goto t
	}
	if k != 0 {
		y = Q
		goto d
	}
	T = c
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if l != 0 {
		goto x
	}
	U = 0
y:
	if U != 0 {
		T = l
		goto w
	}
	y = base.B2i32(l != 0)
d:
	V = y
z:
	if V == 0 {
		goto e
	}
b:
	d = e
	goto a
k:
	B = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto A
	}
	n = C
B:
	o = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = *(*int32)(unsafe.Add(a, uint32(o+(aa|n)<<2)))
	if D == -1 {
		goto f
	}
	p = D + o
	E = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if E == l1 {
		r = p
		goto g
	}
	g = p
	h = E
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if base.B2i32(h == 0)|base.B2i32(ab != n) != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F != ac {
		goto h
	}
	m.StepsLeft = b - 1
	ad = Fn10583(m, h+16, l1+16, F)
	a = m.M
	b = m.StepsLeft
	if ad == 0 {
		r = g
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if G == -1 {
		goto f
	}
	q = G + o
	H = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if H != l1 {
		g = q
		h = H
		goto C
	}
	r = q
g:
	s = r
D:
	if s != 0 {
		goto m
	}
	goto l
A:
	m.StepsLeft = b - 1
	Y = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = Z
	goto B
f:
	s = 0
	goto D
e:
	d = -1
	goto a
n:
	J = 12716208
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if t == 0 {
		goto F
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u != 0 {
		goto G
	}
H:
	J = t + 32
	goto E
I:
	c = L
	goto o
i:
	goto I
F:
	L = 0
	goto i
G:
	K = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if K|base.B2i32(ag != 1) != 0 {
		L = K
		goto i
	}
	goto H
p:
	v = 0
	if base.B2i32(c == v)|base.B2i32(c == l0) != 0 {
		f = v
		goto c
	}
	N = l0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if c != j {
		goto K
	}
	O = 0
L:
	if O != 0 {
		N = j
		goto J
	}
	if j == 0 {
		f = v
		goto c
	}
	m.StepsLeft = b - 1
	P = Fn4503(m, c+88, l1)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(P)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if ai&4 == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if aj == c {
		f = w
		goto c
	}
j:
	f = 0
c:
	if f != 0 {
		goto M
	}
	if i&1 != 0 {
		goto b
	}
	goto q
K:
	O = j
	goto L
M:
	d = f
	goto a
r:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ak != l0 {
		d = 0
		goto a
	}
	goto e
s:
	V = 0
	goto z
u:
	S = k
	goto v
x:
	U = base.B2i32(x != l)
	goto y
}
func Fn4424(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, n, d, o, h, p, q, r, s, e, t, f, u, i, v int32
	var w, c, j, x, k, y, z, A int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+68))
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)+24))
	m.StepsLeft = b - 1
	e = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, q, l0+48, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if i&65280 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(w)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn4422(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.StepsLeft = b
	return
d:
	g = 1
	m.StepsLeft = b - 1
	Fn671(m, g, g)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	m.StepsLeft = b - 1
	Fn672(m, 1, d, d, d, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
}
func Fn4471(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, c, r, s, H, t, d, I, J, K, L, g, N, O, h, i int32
	var P, u, j, k, l, v, w, x, n, y, o, z, Q, A, B, R int32
	var C, e, S, T, U, V, p, W, D, E, X, F, f, Y, Z, aa int32
	var ab, q, ac int32
	G = m.G0
	c = G - 48
	m.G0 = c
	switch l2 - 3 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if D == 10 {
		goto j
	}
	F = l1
	f = D
k:
	if f == 0 {
		goto l
	}
	if f == 8 {
		goto m
	}
	m.StepsLeft = b - 1
	ab = Fn667(m, f)
	a = m.M
	b = m.StepsLeft
	q = ab
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	m.StepsLeft = b - 1
	Fn4472(m, 8623183, c)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
i:
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	h = *(*int32)(unsafe.Add(a, uint32(O)+120))
	if h != l0 {
		goto n
	}
o:
	z = 0
	m.StepsLeft = b - 1
	Fn4470(m, z, 8434307, z)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if r == 10 {
		goto p
	}
	t = l1
	d = r
q:
	if d == 0 {
		goto r
	}
	if d == 8 {
		goto s
	}
	m.StepsLeft = b - 1
	L = Fn667(m, d)
	a = m.M
	b = m.StepsLeft
	g = L
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	m.StepsLeft = b - 1
	Fn4472(m, 8389990, c+16)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	t = s + 8
	d = H
	goto q
r:
	g = 8510066
	goto d
s:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g = K + 16
	goto d
a:
	m.StepsLeft = b
	return
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A == 10 {
		goto t
	}
	C = l1
	e = A
u:
	if e == 0 {
		goto v
	}
	if e == 8 {
		goto w
	}
	m.StepsLeft = b - 1
	V = Fn667(m, e)
	a = m.M
	b = m.StepsLeft
	p = V
f:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	m.StepsLeft = b - 1
	Fn4472(m, 8623145, c+32)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != P {
		goto e
	}
	u = 16
	j = 0
	if i == j {
		o = j
		goto g
	}
	k = l0 + u
	l = h + u
	v = i
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if w == x {
		goto y
	}
	o = w - x
g:
	if o != 0 {
		goto e
	}
	goto o
y:
	n = 1
	y = v - n
	if y != 0 {
		k = k + n
		l = l + n
		v = y
		goto x
	}
	o = j
	goto g
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	e = R
	goto u
v:
	p = 8510066
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	p = U + 16
	goto f
j:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	F = E + 8
	f = X
	goto k
l:
	q = 8510066
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	q = aa + 16
	goto c
}
func Fn4517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, g, o, p, q, r, s, d, t, h, u, v, w, x, e int32
	var i, j, k, f, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	if n&128 != 0 {
		goto d
	}
	if c == 8 {
		goto e
	}
	h = c << 5
	if l1 != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	w = Fn4978(m, h)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
g:
	if e == 0 {
		goto b
	}
	i = e
h:
	j = 0
	k = j - c<<1
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = k
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 16
	f = c << 3
	l = i + f
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = l
	if f == j {
		goto c
	}
	base.MemoryFill(m, l+k<<2, int32(255), f)
c:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return -1
d:
	m.StepsLeft = a - 1
	g = Fn4928(m, c<<5)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		i = g
		goto h
	}
	goto b
a:
	m.StepsLeft = a
	return 0
e:
	if l1 != 0 {
		goto i
	}
	m.StepsLeft = a - 1
	r = Fn4966(m)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
j:
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = -16
	t = 16
	*(*uint8)(unsafe.Add(b, uint32(l0)+8)) = uint8(t)
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = d - -64
	base.MemoryFill(m, d, int32(255), int32(64))
	goto c
i:
	m.StepsLeft = a - 1
	p = Fn4990(m, 256)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = p
	goto j
f:
	m.StepsLeft = a - 1
	u = Fn4990(m, h)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
	goto g
}
func Fn4523(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, n, h, o, p, q, r, s, e, i, j, t, c, f, d int32
	var u, k, v, w, x int32
	var y int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = l<<4 | 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if o&128 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	r = Fn4978(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = r
c:
	i = n<<2 + h
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -2
	*(*int64)(unsafe.Add(a, uint32(e))) = -1
	j = e + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t | 20
	c = j
	f = 0
	d = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(f) < uint32(u) {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if w&128 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn4930(m, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	p = Fn4928(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		e = p
		goto c
	}
a:
	m.StepsLeft = b
	return
e:
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	k = 8
	v = *(*int32)(unsafe.Add(a, uint32(d+k)))
	*(*int32)(unsafe.Add(a, uint32(c+k))) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	c = c + 16
	f = f + 1
	d = d + 24
	goto d
f:
	m.StepsLeft = b - 1
	Fn10608(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn4581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var g, c, h, o, k, d, i, p, q, e, j, r, s, f, t, l int32
	var n, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(c) < uint32(g) {
		goto c
	}
	h = c
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = o & 4
	if k != 0 {
		goto e
	}
	e = c
	j = c*24 + 8
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == h {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+j))))
	if s != 0 {
		f = e
		goto b
	}
	e = e + 1
	j = j + 24
	goto f
c:
	h = g
	goto d
a:
	m.StepsLeft = b
	return 3
b:
	if uint32(g) <= uint32(f) {
		goto a
	}
	if k != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = t + f*24
	n = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if n != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
i:
	m.StepsLeft = b
	return 2
e:
	d = c
	i = c<<4 | 8
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == h {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+i))))
	if q != 0 {
		f = d
		goto b
	}
	d = d + 1
	i = i + 16
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	m.StepsLeft = b
	return 1
}
func Fn4595(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, d, j, k, e, l, n, f, o, g, p, q, r, s int32
	var t int32
	_, _, _ = l, q, s
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i | 128
	m.StepsLeft = b - 1
	d = Fn4555(m, 12717064, int32(uint32(l0)>>3))
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if k == 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e&3 == 2 {
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn4956(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = b - 1
	Fn4504(m, f, g, g, g)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	q = Fn4550(m, f, e, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	s = Fn4550(m, f, l1, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = f | 2
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	l = Fn4550(m, e&-4, l1, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4637(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, g, l, e, n, o, f, p, c, q, h, r, i, j, s int32
	var t int32
	_ = s
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	n = *(*int32)(unsafe.Add(a, _consts[92]))
	if e != n {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4631(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[91]))
	p = *(*int32)(unsafe.Add(a, _consts[92]))
	if f == p {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = f + 1
	c = f
a:
	q = *(*int32)(unsafe.Add(a, _consts[89]))
	h = 2
	*(*int32)(unsafe.Add(a, uint32(q+c<<(uint(h)%32)))) = l0 | h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 524288
	if uint32(i) <= uint32(c) {
		goto f
	}
	j = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r&1023 | j<<10
	s = 12715376
	t = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = t + 1
e:
	m.StepsLeft = b
	return
b:
	k = *(*int32)(unsafe.Add(a, _consts[89]))
	g = 2
	l = *(*int32)(unsafe.Add(a, uint32(k+d<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, _consts[88])) = int32(uint32(l) >> (uint(g) % 32))
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[91])) = e + 1
	c = e
	goto a
d:
	m.StepsLeft = b
	return
f:
	j = c&524287 | i
	goto g
}
func Fn4644(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, j, g, k, e, l, n, f, o, c, p, q, h, i, r, s int32
	_ = r
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	if d != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	l = *(*int32)(unsafe.Add(a, _consts[92]))
	if e != l {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4631(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[91]))
	o = *(*int32)(unsafe.Add(a, _consts[92]))
	if f == o {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = f + 1
	c = f
a:
	p = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(p+c<<2))) = l0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = 524288
	if uint32(h) <= uint32(c) {
		goto f
	}
	i = c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q&-1073740801 + i<<10
	r = 12715376
	s = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = s + 1
e:
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, _consts[89]))
	g = 2
	k = *(*int32)(unsafe.Add(a, uint32(j+d<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, _consts[88])) = int32(uint32(k) >> (uint(g) % 32))
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, _consts[91])) = e + 1
	c = e
	goto a
d:
	m.StepsLeft = b
	return
f:
	i = c&524287 | h
	goto g
}
func Fn4685(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, j, k, l, g, h, d, n, o, p, q, r, s, t, u, v int32
	var w, e, x int32
	var f, y, i float64
	c = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	switch j - 3 {
	case 0:
		goto a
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
	default:
	}
k:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a
	return 1
a:
	goto l
j:
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	c = x + 8
	goto c
b:
	m.StepsLeft = a
	return e
i:
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	w = *(*int32)(unsafe.Add(b, uint32(v)+8))
	e = base.B2i32(w != 0)
	goto b
h:
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	r = *(*int32)(unsafe.Add(b, uint32(q)+20))
	s = *(*int32)(unsafe.Add(b, uint32(r)+72))
	if s == 17 {
		goto a
	}
	m.StepsLeft = a - 1
	t = Fn4686(m, c)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto m
	}
	m.StepsLeft = a
	return t
g:
	o = *(*int32)(unsafe.Add(b, uint32(c)))
	p = *(*int32)(unsafe.Add(b, uint32(o)+24))
	m.StepsLeft = a
	return base.B2i32(p != 0)
f:
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	h = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if 1 < uint32(h) {
		goto a
	}
	d = 0
	if h == d {
		e = d
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g)+16)))
	if n == 48 {
		e = d
		goto b
	}
	goto a
e:
	f = *(*float64)(unsafe.Add(b, uint32(c)))
	if base.F64_ne(f, f) != 0 {
		goto n
	}
	i = f
o:
	if base.F64_ne(i, float64(0)) != 0 {
		goto a
	}
	goto k
d:
	k = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a
	return base.B2i32(k != 0)
n:
	m.StepsLeft = a - 1
	Fn4663(m, 18)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		y = *(*float64)(unsafe.Add(b, uint32(c)))
		i = y
		goto o
	}
m:
	m.StepsLeft = a
	return 0
}
func Fn4780(m *base.Module, l0 int32) {
	b := m.StepsLeft
	a := m.M
	var d, e, f, k, c, g, h, o, p, l, q, n, i, j, r int32
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(d)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == d {
	} else {
		f = 12
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if uint32(f) <= uint32(k) {
			c = f
		} else {
			c = k
		}
		g = e + 8
		h = d
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if h != c<<1 {
				o = *(*int32)(unsafe.Add(a, uint32(l0)))
				p = *(*int32)(unsafe.Add(a, uint32(g)))
				l = h + 2
				*(*int32)(unsafe.Add(a, uint32(l0))) = int32(int64(o) | int64(int32(uint32(p)>>19)&192<<(uint(l)%32)))
				g = g + 20
				h = l
				continue
			}
			break
			break
		}
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		if q&64 == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(e+c*20)+8))
			if n&100663296 == 0 {
			} else {
				i = c<<1 + 2
				j = f - c
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					if j == 0 {
						break
					}
					r = *(*int32)(unsafe.Add(a, uint32(l0)))
					*(*int32)(unsafe.Add(a, uint32(l0))) = int32(int64(r) | int64(int32(uint32(n)>>19)&192<<(uint(i)%32)))
					i = i + 2
					j = j - 1
					continue
					break
				}
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn4823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, u, v, w, x, y, z, A, B, C, d, D, E, F, G int32
	var H, j, I, g, h, k, l, n, i, o, p, J, q, f, e, r int32
	var K, L, s, N, O, P, Q int32
	t = m.G0
	c = t - 32
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn4814(m, c+8, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 1 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if x == 6 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4664(m, c+16)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	if l3 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	B = Fn4776(m, l0, 80, c+8, 0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = B
f:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if D != 1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	F = Fn4769(m, E)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		q = 2
		goto g
	}
	if l2 != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if H != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if I != 20 {
		goto b
	}
	g = j + 16
	h = 8473964
	k = 20
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if l == n {
		goto i
	}
	p = l - n
j:
	if p != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4464(m, 8192, 8601279, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	q = 4
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if f == 173 {
		goto k
	}
	e = 3
l:
	switch l2 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
	}
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b - 1
	z = Fn4889(m, l0, 80, c+8, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto f
i:
	i = 1
	o = k - i
	if o != 0 {
		g = g + i
		h = h + i
		k = o
		goto h
	}
	p = 0
	goto j
k:
	e = 1
	goto l
q:
	Q = e*5 + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(Q)
	goto c
p:
	P = e<<2 + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(P)
	goto c
o:
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	O = N + e*3
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(O)
	goto c
n:
	L = e<<1 + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(L)
	goto c
m:
	K = e + f
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(K)
	goto c
}
func Fn4859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, e, x, f, d, g, y, q, h, r, z, s, t, i, j int32
	var k, l, A, B, u, v, n, C, D, E, o, p int32
	w = m.G0
	c = w - 16
	m.G0 = c
	e = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if x&e != 0 {
		p = e
		goto a
	}
	if l2 == 0 {
		goto e
	}
	f = 0
	d = e
	g = l2 + 12
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(y) <= uint32(f) {
		p = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if h == 0 {
		o = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if z != 3 {
		goto c
	}
	s = r + 16
	t = 8422890
	if s == t {
		goto g
	}
	i = s
	j = t
	k = 3
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto i
	}
	l = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[93]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[93]))))
	if u == v {
		i = i + l
		j = j + l
		k = k - l
		goto h
	}
	n = u - v
d:
	if n != 0 {
		goto c
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if C == 287 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	m.StepsLeft = b - 1
	Fn4874(m, c+12, c+4)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E != 1 {
		o = d
		goto b
	}
j:
	o = 0
b:
	f = f + 1
	d = o
	g = g + 4
	goto f
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return p
e:
	p = 0
	goto a
g:
	n = 0
	goto d
i:
	n = 0
	goto d
k:
	m.StepsLeft = b
	return 0
}
func Fn4873(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c, l, n, e, f, u, v, w, d, o, x, p, g, h, i int32
	var j, y, z, q, r, k, A, B, C int32
	var D, E, s int64
	t = m.G0
	c = t - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l + 16
	e = l0 + 4
	f = 0
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(f) < uint32(u-1) {
		goto e
	}
	m.G0 = c + 48
	m.StepsLeft = b
	return
f:
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	m.StepsLeft = b - 1
	A = Fn4761(m, c+16, 0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	m.StepsLeft = b - 1
	Fn4466(m, 64, 8419203, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	if v&8 != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if d != x {
		goto b
	}
	p = o + 16
	if p == n {
		goto h
	}
	g = p
	h = n
	i = d
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto j
	}
	j = 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[93]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[93]))))
	if q == r {
		g = g + j
		h = h + j
		i = i - j
		goto i
	}
	k = q - r
c:
	if k == 0 {
		goto f
	}
b:
	e = e + 8
	f = f + 1
	goto d
g:
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	m.StepsLeft = b - 1
	Fn4871(m, c+32, c+24)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
h:
	k = 0
	goto c
j:
	k = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto c
}
func Fn4874(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, o, p, w, d, x, e, y, z, A, q, B, C, f, g, h int32
	var D, r, i, j, k, s, t, u, l, v, n, E, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((o-513)&65535) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if w != 256 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)+8))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if x != 64 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if y != 64 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if z != 6 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if A != 6 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if B != 4 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if C != 1936287860 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != g {
		goto d
	}
e:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(E)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
a:
	if o&64 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn604(m, c, 2812, l1)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != D {
		goto a
	}
	r = 16
	i = 0
	if h == i {
		n = i
		goto c
	}
	j = f + r
	k = g + r
	s = h
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if t == u {
		goto h
	}
	n = t - u
c:
	if n != 0 {
		goto a
	}
	goto e
h:
	l = 1
	v = s - l
	if v != 0 {
		j = j + l
		k = k + l
		s = v
		goto g
	}
	n = i
	goto c
f:
	m.StepsLeft = b
	return
}
func Fn4889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, o, p, b, q, d, e, r, s, t, f, g, h, u, v, w int32
	var i, j, x, y, z, k, A, B, l int32
	_, _ = x, z
	n = l1
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967295
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(n)
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(d)
	e = l2 + 8
	if d == 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	f = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l3 != 0 {
		goto d
	}
e:
	if l0 != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	x = Fn415(m, 12715740, b+4)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 12715740
	k = *(*int32)(unsafe.Add(a, _consts[94]))
	if k <= 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, _consts[95]))
	B = *(*int32)(unsafe.Add(a, _consts[96]))
	l = A + B*(k-1)
i:
	m.G0 = b + 32
	m.StepsLeft = c
	return l
b:
	m.StepsLeft = c - 1
	r = Fn4778(m, e)
	a = m.M
	c = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		f = r
		goto c
	}
a:
	m.StepsLeft = c
	return 0
d:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(g)
	h = l3 + 8
	if g == 1 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	i = w
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	goto e
j:
	m.StepsLeft = c - 1
	u = Fn4778(m, h)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = u
	goto k
f:
	j = 4
	m.StepsLeft = c - 1
	Fn10726(m, l0, b+j, j)
	a = m.M
	c = m.StepsLeft
	goto g
h:
	l = 0
	goto i
}
func Fn4895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, x, g, y, z, h, A, i, n, B, o, C, d, p, q, r int32
	var D, s, t, E, f, F, j, G, H, u, I, J, e, v, k, K int32
	var w, L, N, O, P, l int32
	c = 0
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if x != 256 {
		d = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if y != 64 {
		d = c
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if z != 6 {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, uint32(A)+88))
	if h == i {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n != B {
		d = c
		goto a
	}
	o = 16
	m.StepsLeft = b - 1
	C = Fn10583(m, h+o, i+o, n)
	a = m.M
	b = m.StepsLeft
	d = base.B2i32(C == 0)
a:
	p = d
f:
	if p != 0 {
		goto g
	}
	f = 0
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if F != 256 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if G != 64 {
		e = f
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if H != 6 {
		e = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	I = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if I != 7 {
		e = f
		goto b
	}
	m.StepsLeft = b - 1
	J = Fn10583(m, u+16, 8626981, 7)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(J == 0)
b:
	if e != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	L = Fn4816(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L != -1 {
		l = c
		goto d
	}
	m.StepsLeft = b - 1
	O = Fn4823(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	l = O
d:
	m.StepsLeft = b
	return l
e:
	p = 1
	goto f
g:
	q = 0
	m.StepsLeft = b - 1
	r = Fn4776(m, l0, 184, q, q)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	switch l2 {
	case 0, 3:
		goto i
	default:
	}
j:
	t = *(*int32)(unsafe.Add(a, _consts[23]))
	E = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = E | 131072
	m.StepsLeft = b
	return r
c:
	m.StepsLeft = b
	return 0
i:
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+27)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	goto j
h:
	v = 0
	m.StepsLeft = b - 1
	k = Fn4776(m, l0, 200, v, v)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	switch l2 {
	case 0, 3:
	default:
		l = k
		goto d
	}
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+27)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	m.StepsLeft = b
	return k
}
func Fn4921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, l, n, o, d, p, q, r, e, f, s, t, u, g, h int32
	var i, v, w, x, j int32
	m.StepsLeft = b - 1
	c = Fn4777(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	o = 55
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(o)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(d)
	if d == 1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
b:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(e)
	f = l2 + 8
	if e == 1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	g = u
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(h)
	i = l0 + 8
	if h == 1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	j = x
h:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	l = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	n = 54
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(n)
	goto b
d:
	m.StepsLeft = b - 1
	p = Fn4778(m, l0+8)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	goto b
e:
	m.StepsLeft = b - 1
	s = Fn4778(m, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = s
	goto f
g:
	m.StepsLeft = b - 1
	v = Fn4778(m, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = v
	goto h
}
func Fn5034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, k, c, l, n, f, i, g, j, o, d, p, q, h, r, s int32
	e = 0
	if l1 == e {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	if l2 < 0 {
		goto f
	}
	if l0 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	f = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	if l2^2147483647 < f {
		goto a
	}
	i = 0
	if i < f {
		goto h
	}
	g = i
i:
	j = g + l2
	o = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, j+1)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	if l2 != 0 {
		goto j
	}
k:
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(d+j))) = uint8(q)
	h = d
c:
	m.StepsLeft = a
	return h
d:
	m.StepsLeft = a
	return l0
e:
	m.StepsLeft = a
	return l0
a:
	r = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
f:
	if l0 == 0 {
		h = e
		goto c
	}
	goto a
g:
	k = *(*int32)(unsafe.Add(b, _consts[98]))
	m.StepsLeft = a - 1
	c = m.T0[k].(func(*base.Module, int32) int32)(m, l2+1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c == 0 {
		h = e
		goto c
	}
	if l2 != 0 {
		goto l
	}
m:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(c+l2))) = uint8(n)
	m.StepsLeft = a
	return c
b:
	m.StepsLeft = a
	return 0
l:
	base.MemoryCopy(m, c, l1, l2)
	goto m
h:
	g = f
	goto i
j:
	base.MemoryCopy(m, d+g, l1, l2)
	goto k
}
func Fn5036(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, n, e, o, p, h, k, i, l, q, f, r, s, j int32
	var t, u int32
	g = 0
	if l1 == g {
		goto d
	}
	if l0 != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	d = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	if d < 0 {
		j = g
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[98]))
	m.StepsLeft = a - 1
	e = m.T0[n].(func(*base.Module, int32) int32)(m, d+1)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e == 0 {
		j = g
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	p = 0
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(p)
	m.StepsLeft = a
	return e
d:
	m.StepsLeft = a
	return l0
c:
	t = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, l0)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return j
h:
	if c < 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn10596(m, l0)
	b = m.M
	a = m.StepsLeft
	if c^2147483647 < h {
		goto c
	}
	k = 0
	if k < h {
		goto i
	}
	i = k
j:
	l = i + c
	q = *(*int32)(unsafe.Add(b, _consts[99]))
	m.StepsLeft = a - 1
	f = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, l+1)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	if c != 0 {
		goto k
	}
l:
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(f+l))) = uint8(s)
	j = f
	goto a
e:
	m.StepsLeft = a - 1
	c = Fn10596(m, l1)
	b = m.M
	a = m.StepsLeft
	if c != 0 {
		goto h
	}
	m.StepsLeft = a
	return l0
b:
	m.StepsLeft = a
	return 0
f:
	base.MemoryCopy(m, e, l1, d)
	goto g
i:
	i = h
	goto j
k:
	base.MemoryCopy(m, f+i, l1, c)
	goto l
}
func Fn5079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, j, c, k, h, i, l, n, o, p, q, r, g, f, s int32
	var d int64
	e = 0
	if base.B2i32(l3 == e)|(base.B2i32(l0 == e)|base.B2i32(l1 == e)) != 0 {
		g = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	c = m.T0[j].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	m.StepsLeft = b - 1
	i = Fn5022(m, l3)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	if i == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	o = Fn5080(m, l0, l1, l2, c)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 0 {
		goto e
	}
	if l2 != 0 {
		g = l2
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = r
b:
	m.StepsLeft = b
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	f = 0
	m.StepsLeft = b - 1
	Fn5484(m, f, f, f, 14, f)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = b
		return 0
	}
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn5066(m, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = b - 1
	Fn5066(m, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
}
func Fn5156(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, o, e, D, p, q, f, h, E, i, r, s, t, u, v int32
	var w, d, j, F, k, x, y, z, A, G, H, I, g, B, J, K int32
	var L, N, O, l, n int32
	C = m.G0
	c = C - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if D == 47 {
		goto k
	}
	if l0 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if A != 0 {
		goto l
	}
	g = o
m:
	if g != e {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	n = 0
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return n
k:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + p
	q = c + 12
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	E = Fn5158(m, l0, f)
	a = m.M
	b = m.StepsLeft
	if E != 0 {
		goto a
	}
	i = h - 33
	if 31 < uint32(i) {
		goto b
	}
	if int32(1)<<(uint(i)%32)&-1778380823 != 0 {
		goto a
	}
	if i != 4 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((r-48)&255) < 10 {
		goto g
	}
	switch r - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto g
	default:
	}
b:
	z = 0
o:
	if z == 0 {
		goto j
	}
	n = p
	goto f
a:
	t = 0
	if h == t {
		goto b
	}
	u = f
	v = h
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 37 {
		goto q
	}
	w = 1
r:
	d = u + w
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	m.StepsLeft = b - 1
	F = Fn5158(m, l0, d)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto c
	}
	k = j - 33
	if 31 < uint32(k) {
		goto d
	}
	if int32(1)<<(uint(k)%32)&-1778380823 != 0 {
		goto c
	}
	if k != 4 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((x-48)&255) < 10 {
		goto h
	}
	switch x - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto h
	default:
	}
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	z = 0
	goto o
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((s-48)&255) < 10 {
		goto a
	}
	switch s - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto a
	default:
		goto b
	}
q:
	w = 3
	goto r
c:
	if t != j {
		u = d
		v = j
		goto p
	}
	goto d
h:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32((y-48)&255) < 10 {
		goto c
	}
	switch y - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto c
	default:
		goto d
	}
l:
	G = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(l1)))
		g = I
		goto m
	}
i:
	m.StepsLeft = b
	return 0
n:
	B = e - g
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if J&2 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	N = Fn5160(m, g, B)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto i
	}
	l = N
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if l != 0 {
		goto e
	}
	n = -1
	goto f
s:
	m.StepsLeft = b - 1
	K = Fn5021(m, g, B)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	l = K
	goto t
}
func Fn5191(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, R, h, S, d, T, U, V, W, X, Y, e, f, c, Z, aa int32
	var q, r, s, t, ab, u, v, w, ac, n, ad, x, y, z, ae, A int32
	var B, C, af, j, i, D, E, F, G, ag, H, I, J, ah, k, l int32
	var ai, aj, K, L, N, ak, O, P, Q, al, o, g int32
	p = 0
	R = m.G0
	h = R - 16
	m.G0 = h
	if l0 == p {
		g = p
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if S == 0 {
		goto q
	}
r:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Z != 1 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if aa == 2 {
		goto s
	}
	if c == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if x == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+48))
	if y == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	z = Fn5112(m, y, l1)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		j = z
		goto j
	}
i:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ae == 1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+48))
	if B == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	C = Fn5112(m, B, l1)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		j = C
		goto j
	}
c:
	m.StepsLeft = b - 1
	af = Fn5176(m, l1)
	a = m.M
	b = m.StepsLeft
	j = af
j:
	if j != 0 {
		g = j
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = D
	if i == D {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if E == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+48))
	if F == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	G = Fn5112(m, F, l1)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		k = G
		goto l
	}
k:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if ag == 1 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if H == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if I == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	J = Fn5112(m, I, l1)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		k = J
		goto l
	}
d:
	m.StepsLeft = b - 1
	ah = Fn5176(m, l1)
	a = m.M
	b = m.StepsLeft
	k = ah
l:
	if k != 0 {
		goto t
	}
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = 1
	g = k
b:
	m.G0 = h + 16
	m.StepsLeft = b
	return g
q:
	d = 0
	if l1 == d {
		e = d
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch T - 97 {
	case 0:
		goto v
	default:
		e = d
	case 6:
		goto w
	case 11:
		goto x
	case 16:
		goto y
	}
a:
	f = e
e:
	if f != 0 {
		g = f
		goto b
	}
	goto r
y:
	m.StepsLeft = b - 1
	Y = Fn5025(m, l1, 8410684)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		e = d
		goto a
	}
	e = 12486592
	goto a
v:
	m.StepsLeft = b - 1
	W = Fn5025(m, l1, 8479246)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	X = Fn5025(m, l1, 8441307)
	a = m.M
	b = m.StepsLeft
	if X == 0 {
		e = d
		goto a
	}
	f = 12486512
	goto e
w:
	m.StepsLeft = b - 1
	V = Fn5025(m, l1, 8421492)
	a = m.M
	b = m.StepsLeft
	if V == 0 {
		e = d
		goto a
	}
	f = 12486352
	goto e
x:
	m.StepsLeft = b - 1
	U = Fn5025(m, l1, 8419865)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		e = d
		goto a
	}
	f = 12486272
	goto e
z:
	f = 12486432
	goto e
h:
	if c == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if K == 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if L == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	N = Fn5112(m, L, l1)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		o = N
		goto n
	}
m:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ak == 1 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+48))
	if P == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Q = Fn5112(m, P, l1)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		o = Q
		goto n
	}
f:
	m.StepsLeft = b - 1
	al = Fn5176(m, l1)
	a = m.M
	b = m.StepsLeft
	o = al
n:
	g = o
	goto b
s:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	if c == q {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if r == 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if s == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	t = Fn5112(m, s, l1)
	a = m.M
	b = m.StepsLeft
	if t != 0 {
		n = t
		goto p
	}
o:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ab == 1 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if u == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if v == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	w = Fn5112(m, v, l1)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		n = w
		goto p
	}
g:
	m.StepsLeft = b - 1
	ac = Fn5176(m, l1)
	a = m.M
	b = m.StepsLeft
	n = ac
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+40)) = 1
	g = n
	goto b
t:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	m.StepsLeft = b - 1
	Fn6015(m, l0, 1, 103, 3, l1, l, l, l, 8729585, h)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		goto u
	}
	m.StepsLeft = b
	return 0
}
func Fn5198(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, g, e, n, f, o, p, c, q, r, s, t, u, d, v, h int32
	var w, i, j, k, x, y, z int32
	if l0 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	c = Fn5401(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if c == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = int32(uint32(r)>>15) & 4
	s = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if u == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	if d == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if w != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	k = Fn5172(m, j)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = k
	if k != 0 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	Fn6013(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto f
	}
	f = g
g:
	*(*int32)(unsafe.Add(a, uint32(f)+92)) = 128
	o = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = o
	goto c
f:
	m.StepsLeft = b - 1
	e = Fn5219(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if e == 0 {
		goto d
	}
	f = e
	goto g
b:
	m.StepsLeft = b
	return
	goto c
}
func Fn5229(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, c, g, w, h, x, i, j, y, k, l, z, n, A, o int32
	var p, B, q, r, C, d, s, t, u, D, e int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if v&8 != 0 {
		goto d
	}
	f = 50000
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch w - 34 {
	case 0:
		goto f
	default:
		e = 0
	case 5:
		goto g
	}
a:
	m.StepsLeft = b
	return e
d:
	f = 10000000
	goto e
b:
	u = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s + u
	D = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = D + u
	e = t
	goto a
g:
	n = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g + n
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A + n
	o = 0
	m.StepsLeft = b - 1
	p = Fn5226(m, l0, 10451276, o, o, f)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if C != 39 {
		e = p
		goto a
	}
	d = q
	s = r
	t = p
	goto b
f:
	h = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g + h
	x = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x + h
	i = 0
	m.StepsLeft = b - 1
	j = Fn5226(m, l0, 10451268, i, i, f)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z != 34 {
		e = j
		goto a
	}
	d = k
	s = l
	t = j
	goto b
c:
	m.StepsLeft = b
	return 0
}
func Fn5238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, k, l, u, v, d, e, n, w, c, f, g, h, x, y, o int32
	var z, p, q, r, i, A, B, s, C, t int32
	j = 0
	if l1 == j {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l1))) = 0
	if uint32(l0-32) < 4294967265 {
		goto e
	}
	if l0 != 1 {
		goto f
	}
g:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 115
e:
	m.StepsLeft = a
	return 32
f:
	k = l0 * 28
	l = int32(1) << (uint(l0) % 32)
	if l&3671025 == 0 {
		t = k + 10451296
		goto a
	}
	if l&385 != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(b, _consts[100]))
	if u == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(b, _consts[101]))
	if v <= 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(b, uint32(k)+uint32(_consts[102])))
	e = 0
	n = j
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, _consts[100]))
	c = *(*int32)(unsafe.Add(b, uint32(w+e)))
	f = *(*int32)(unsafe.Add(b, uint32(c)))
	if d != f {
		goto l
	}
m:
	r = 0
n:
	i = r
b:
	if i != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(b, uint32(c)+4))
	if A == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if B != 0 {
		t = c
		goto a
	}
c:
	s = n + 1
	C = *(*int32)(unsafe.Add(b, _consts[101]))
	if s < C {
		e = e + 4
		n = s
		goto k
	}
	m.StepsLeft = a
	return 32
a:
	*(*int32)(unsafe.Add(b, uint32(l1))) = t
	goto g
h:
	m.StepsLeft = a
	return 32
i:
	m.StepsLeft = a
	return 32
j:
	m.StepsLeft = a
	return 32
l:
	if d == 0 {
		goto o
	}
	if f == 0 {
		goto p
	}
	g = d
	h = f
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	y = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[103]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[103]))))
	p = y - z
	if p != 0 {
		r = p
		goto n
	}
	q = 1
	if o != 0 {
		g = g + q
		h = h + q
		goto q
	}
	goto m
o:
	i = -1
	goto b
p:
	i = 1
	goto b
}
func Fn5246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var c, i, t, j, e, a, f, u, k, v, g, h, l, n, o, p int32
	var q, r, s int32
	c = 0
	if base.B2i32(l4 == c)|base.B2i32(l2 == c)|(base.B2i32(l1 == c)|base.B2i32(l3 == c)) == c {
		goto b
	}
	s = -1
c:
	m.StepsLeft = d
	return s
b:
	i = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < i {
		goto d
	}
	l = l3
	n = l1
e:
	o = n - l1
	p = l
	q = o
	r = o
f:
	*(*int32)(unsafe.Add(b, uint32(l2))) = q
	*(*int32)(unsafe.Add(b, uint32(l4))) = p - l3
	s = r
	goto c
a:
	p = e
	q = a - l1
	r = -3
	goto f
d:
	t = *(*int32)(unsafe.Add(b, uint32(l2)))
	j = l1 + t
	e = l3
	a = l1
g:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if 0 <= f {
		goto h
	}
	if j-a < 2 {
		goto a
	}
	u = f & 191
	*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(u)
	k = 192
	v = int32(uint32(f&k)>>6) | k
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(v)
	g = a + 2
i:
	h = e + 1
	if uint32(h) < uint32(l3+i) {
		e = h
		a = g
		goto g
	}
	l = h
	n = g
	goto e
h:
	if uint32(j) <= uint32(a) {
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(f)
	g = a + 1
	goto i
}
func Fn5271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var W, v, d, w, e, f, g, X, Y, x, Z, y, h, z, A, B int32
	var i, j, k, aa, ab, C, ac, D, l, E, F, G, n, o, p, ad int32
	var ae, H, af, I, q, J, K, r, L, ag, c, N, O, ah, s, P int32
	var Q, ai, aj, t, R, S, T, ak, U, u, al, am, V int32
	W = m.G0
	v = 16
	d = W - v
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(l2))) = -1
	w = 8680763
	if base.B2i32(l0 == w)|0 != 0 {
		goto a
	}
	if l0 == 0 {
		goto h
	}
	e = l0
	f = w
	g = 16
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(X)+uint32(_consts[103]))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[103]))))
	y = Y - Z
	if y != 0 {
		z = y
		goto j
	}
	if g == 0 {
		goto a
	}
	h = 1
	if x != 0 {
		e = e + h
		f = f + h
		g = g - h
		goto i
	}
a:
	z = 0
j:
	A = z
k:
	if A == 0 {
		r = v
		goto b
	}
	B = 8683442
	if base.B2i32(l0 == B)|0 != 0 {
		goto c
	}
	if l0 == 0 {
		goto l
	}
	i = l0
	j = B
	k = 7
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa)+uint32(_consts[103]))))
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[103]))))
	D = ab - ac
	if D != 0 {
		E = D
		goto n
	}
	if k == 0 {
		goto c
	}
	l = 1
	if C != 0 {
		i = i + l
		j = j + l
		k = k - l
		goto m
	}
c:
	E = 0
n:
	F = E
o:
	if F == 0 {
		r = 7
		goto b
	}
	G = 8680984
	if base.B2i32(l0 == G)|0 != 0 {
		goto d
	}
	if l0 == 0 {
		goto p
	}
	n = l0
	o = G
	p = 5
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(ad)+uint32(_consts[103]))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(H)+uint32(_consts[103]))))
	I = ae - af
	if I != 0 {
		J = I
		goto r
	}
	if p == 0 {
		goto d
	}
	q = 1
	if H != 0 {
		n = n + q
		o = o + q
		p = p - q
		goto q
	}
d:
	J = 0
r:
	K = J
s:
	if K != 0 {
		c = 0
		goto e
	}
	r = 5
b:
	m.StepsLeft = a - 1
	L = Fn5160(m, r+l0, 0)
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto f
	}
	if L != 0 {
		c = L
		goto e
	}
	V = 2
t:
	m.G0 = d + 16
	m.StepsLeft = a
	return V
e:
	*(*int32)(unsafe.Add(b, uint32(d))) = 438
	if c != 0 {
		goto u
	}
	N = l0
v:
	if l1 != 0 {
		goto w
	}
	O = 67108864
x:
	ah = m.G0
	s = ah - 16
	m.G0 = s
	m.StepsLeft = a - 1
	P = Fn10440(m, N, s+12, 29503500, 29503504, 1)
	b = m.M
	a = m.StepsLeft
	Q = -1
	if P == Q {
		goto y
	}
	ai = *(*int32)(unsafe.Add(b, _consts[104]))
	m.StepsLeft = a - 1
	aj = Fn10436(m, P, ai, O)
	b = m.M
	a = m.StepsLeft
	t = aj
z:
	m.G0 = s + 16
	if t < 0 {
		goto A
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = t
	u = 0
g:
	al = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	m.T0[al].(func(*base.Module, int32))(m, c)
	b = m.M
	a = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	V = u
	goto t
h:
	A = -1
	goto k
l:
	F = -1
	goto o
p:
	K = -1
	goto s
f:
	m.StepsLeft = a
	return 0
u:
	N = c
	goto v
w:
	O = 268472320
	goto x
y:
	*(*int32)(unsafe.Add(b, _consts[73])) = 44
	t = Q
	goto z
A:
	R = *(*int32)(unsafe.Add(b, _consts[73]))
	S = R - 28
	if base.B2i32(S == 0)|base.B2i32(S == 16) != 0 {
		u = 1524
		goto g
	}
	T = R - 2
	if uint32(T) <= 73 {
		goto B
	}
	U = 1500
C:
	u = U
	goto g
B:
	ak = *(*int32)(unsafe.Add(b, uint32(T<<2)+uint32(_consts[105])))
	U = ak
	goto C
}
func Fn5294(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, l, h, n, o, d, i, e, f, j, p, k, c, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	_, _, _, _, _, _ = s, v, y, A, C, G
	g = 0
	if base.B2i32(l0 == g)|base.B2i32(l1 == g) != 0 {
		goto b
	}
	if l2 != 0 {
		goto f
	}
g:
	h = 3
h:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if n != 18 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if o == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	i = 8509289
	if d == i {
		goto i
	}
	if d == 0 {
		goto j
	}
	e = d
	f = i
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if j != p {
		goto l
	}
	k = 1
	if j != 0 {
		e = e + k
		f = f + k
		goto k
	}
	c = 1
c:
	if c != 0 {
		goto b
	}
	if l2 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l2)+20))
	if q != 2 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5295(m, l2, 2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
m:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if u != 0 {
		goto n
	}
	m.StepsLeft = a - 1
	A = Fn5260(m, l0, 5, 8443007)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	m.StepsLeft = a - 1
	C = Fn5260(m, l0, 2, 8716243)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	Fn5259(m, l0, E, -1, h)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	G = Fn5260(m, l0, 1, 8718297)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
f:
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	if l != 0 {
		h = 1
		goto h
	}
	goto g
i:
	c = 1
	goto c
j:
	c = 0
	goto c
l:
	c = 0
	goto c
d:
	m.StepsLeft = a - 1
	s = Fn5260(m, l0, 1, 8724185)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto m
	}
a:
	m.StepsLeft = a
	return
n:
	m.StepsLeft = a - 1
	v = Fn5260(m, l0, 6, 8664812)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	y = Fn5291(m, l0, x)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, e, k, l, n, g, d, o, p, q, r, s, t, u int32
	var v, h, w, x, y, f int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if j&2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l9
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn6016(m, e, l1, 23, l2, l3, l4, l5, l6, l7, l8, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if n == 2 {
		goto f
	}
	g = 0
g:
	f = g
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
a:
	f = -1
	goto d
c:
	d = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	r = Fn5487(m, d, o, p, d, l1, 23, l2, l3, d, d, l4, l5, l5, l7, d, l8, q)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if 0 <= r {
		f = d
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if t&2 != 0 {
		goto h
	}
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, h, w, x, 23, h)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l9
	goto c
b:
	m.StepsLeft = b
	return 0
f:
	g = -1
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn6013(m, u)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5345(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, c, o, d, e, p, f, g, q, h, i, r, j, s, t, k int32
	var u, v, l, w, x, y, z int32
	n = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	c = m.T0[n].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	i = Fn5022(m, h)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if i == 0 {
		goto c
	}
	m.StepsLeft = b
	return c
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k != 0 {
		goto l
	}
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto n
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
g:
	m.StepsLeft = b - 1
	e = Fn5022(m, d)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto b
	}
	goto h
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
i:
	m.StepsLeft = b - 1
	g = Fn5022(m, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	if g == 0 {
		goto c
	}
	goto j
k:
	m.StepsLeft = b
	return c
l:
	u = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto m
n:
	w = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5405(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, r, s, t, u, v, h, d, f, i, j, k, w, l, n int32
	var o, x, e, c, y, z, A, B, p, C, D, E, F, G int32
	_, _, _ = u, A, F
	g = 0
	if base.B2i32(l0 == g)|base.B2i32(l1 == g) != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	switch q - 1 {
	case 0, 8, 10, 12, 16:
		goto f
	case 1:
		goto g
	case 2, 3, 6, 7:
		goto h
	case 4:
		goto i
	default:
	case 17:
		goto j
	}
b:
	m.StepsLeft = a
	return
j:
	E = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	F = Fn5137(m, l0, E)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if h == 0 {
		goto k
	}
	c = h
l:
	y = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if y == 6 {
		goto m
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if p&8 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = p | 8
	m.StepsLeft = a - 1
	Fn5406(m, l0, c, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+72))
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = D & -9
	m.StepsLeft = a
	return
h:
	t = *(*int32)(unsafe.Add(b, uint32(l1)+40))
	m.StepsLeft = a - 1
	u = Fn5137(m, l0, t)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	Fn5406(m, l0, l1, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn5406(m, l0, l1, 0)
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
k:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(d)+44))
	if i == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(i)+48))
	if j == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	k = Fn5112(m, j, f)
	b = m.M
	a = m.StepsLeft
	if k != 0 {
		e = k
		goto e
	}
d:
	w = *(*int32)(unsafe.Add(b, uint32(d)+40))
	if w == 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+48))
	if n == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	o = Fn5112(m, n, f)
	b = m.M
	a = m.StepsLeft
	if o != 0 {
		e = o
		goto e
	}
c:
	m.StepsLeft = a - 1
	x = Fn5176(m, f)
	b = m.M
	a = m.StepsLeft
	e = x
e:
	if e == 0 {
		goto b
	}
	c = e
	goto l
m:
	z = *(*int32)(unsafe.Add(b, uint32(c)+40))
	m.StepsLeft = a - 1
	A = Fn5137(m, l0, z)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn5425(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, k, l, bX, r, s, g, at, au, av, aw, ax, ay, az, A, aA int32
	var B, aB, aC, C, aD, aE, aF, aG, D, E, F, G, aH, aI, H, aJ int32
	var aK, aL, c, I, aM, bY, aN, bZ, b0, b1, b2, b3, aO, J, K, aP int32
	var b4, n, b5, b6, b7, b8, t, u, h, aQ, aR, aS, aT, aU, aV, aW int32
	var L, aX, N, aY, aZ, O, a0, a1, a2, a3, P, Q, R, S, a4, a5 int32
	var T, a6, a7, a8, d, U, a9, b9, ba, ca, cb, cc, cd, ce, bb, V int32
	var W, bc, cf, o, cg, ch, ci, cj, v, w, i, bd, be, bf, bg, bh int32
	var bi, bj, X, bk, Y, bl, bm, Z, bn, bo, bp, bq, aa, ab, ac, ad int32
	var br, bs, ae, bt, bu, bv, e, af, bw, ck, bx, cl, cm, cn, co, cp int32
	var by, ag, ah, bz, cq, p, cr, cs, ct, cu, x, y, j, bA, bB, bC int32
	var bD, bE, bF, bG, ai, bH, aj, bI, bJ, ak, bK, bL, bM, bN, al, am int32
	var an, ao, bO, bP, ap, bQ, bR, bS, f, aq, bT, cv, bU, cw, cx, cy int32
	var cz, cA, bV, ar, as, bW, cB, q, cC, cD, cE, cF int32
	_, _, _, _ = b7, ci, ct, cE
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(z)+48))
	l = *(*int32)(unsafe.Add(a, uint32(z)+44))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	switch bX - 1 {
	case 0, 1, 2:
		goto u
	case 3, 4:
		goto v
	default:
	}
a:
	m.StepsLeft = b
	return
v:
	if l == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+60))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = 0
	if base.B2i32(v == i)|base.B2i32(w == i) != 0 {
		p = i
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bd == 0 {
		p = i
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bf = base.I32_rotl(be, int32(15))
	bg = be ^ 15104
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bh != 0 {
		goto w
	}
	Z = bg
	bn = bf
x:
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	bp = Z * 81
	bq = 7
	aa = 5
	ab = base.I32_rotl(bp+base.I32_rotl(bn+Z*9, bq)*aa, bq) * aa
	ac = ab ^ bp + base.I32_rotl(ab, int32(14))
	ad = ac ^ ab + base.I32_rotl(ac, int32(26))
	br = ad ^ ac + base.I32_rotl(ad, aa)
	bs = br ^ ad + base.I32_rotl(br, int32(24))
	ae = bd - 1
	bt = bs & ae
	bu = bo + bt*20
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == 0 {
		p = i
		goto b
	}
	e = bu
	af = 0
	bw = bv
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw != bs|-2147483648 {
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(ck == 0)|base.B2i32(bx != w) != 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cl != 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cm == 0 {
		goto m
	}
l:
	m.StepsLeft = b - 1
	cn = Fn10589(m, bx, w)
	a = m.M
	b = m.StepsLeft
	if cn != 0 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if co != 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cp == 0 {
		goto m
	}
g:
	by = af + (bt + 1)
	if by&ae != 0 {
		goto z
	}
	ag = bo
A:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == 0 {
		p = i
		goto b
	}
	bz = af + 1
	if uint32(bz) <= uint32((by-ah)&ae) {
		e = ag
		af = bz
		bw = ah
		goto y
	}
	p = i
b:
	if p != l0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l)+60))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	ct = Fn5120(m, cr, cs, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto f
	}
k:
	if k == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+60))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = 0
	if base.B2i32(x == j)|base.B2i32(y == j) != 0 {
		q = j
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bA == 0 {
		q = j
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bC = base.I32_rotl(bB, int32(15))
	bD = bB ^ 15104
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bE != 0 {
		goto B
	}
	ak = bD
	bK = bC
C:
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	bM = ak * 81
	bN = 7
	al = 5
	am = base.I32_rotl(bM+base.I32_rotl(bK+ak*9, bN)*al, bN) * al
	an = am ^ bM + base.I32_rotl(am, int32(14))
	ao = an ^ am + base.I32_rotl(an, int32(26))
	bO = ao ^ an + base.I32_rotl(ao, al)
	bP = bO ^ ao + base.I32_rotl(bO, int32(24))
	ap = bA - 1
	bQ = bP & ap
	bR = bL + bQ*20
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	if bS == 0 {
		q = j
		goto c
	}
	f = bR
	aq = 0
	bT = bS
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT != bP|-2147483648 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if base.B2i32(cv == 0)|base.B2i32(bU != y) != 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cw != 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cx == 0 {
		goto o
	}
n:
	m.StepsLeft = b - 1
	cy = Fn10589(m, bU, y)
	a = m.M
	b = m.StepsLeft
	if cy != 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cz != 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if cA == 0 {
		goto o
	}
h:
	bV = aq + (bQ + 1)
	if bV&ap != 0 {
		goto E
	}
	ar = bL
F:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 0 {
		q = j
		goto c
	}
	bW = aq + 1
	if uint32(bW) <= uint32((bV-as)&ap) {
		f = ar
		aq = bW
		bT = as
		goto D
	}
	q = j
c:
	if q != l0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)+60))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	cE = Fn5120(m, cC, cD, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto f
	}
	goto a
u:
	if l == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)+48))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 0
	if base.B2i32(r == g)|base.B2i32(s == g) != 0 {
		n = g
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if at == 0 {
		n = g
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+16))
	av = base.I32_rotl(au, int32(15))
	aw = au ^ 15104
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ax != 0 {
		goto G
	}
	C = aw
	aD = av
H:
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = C * 81
	aG = 7
	D = 5
	E = base.I32_rotl(aF+base.I32_rotl(aD+C*9, aG)*D, aG) * D
	F = E ^ aF + base.I32_rotl(E, int32(14))
	G = F ^ E + base.I32_rotl(F, int32(26))
	aH = G ^ F + base.I32_rotl(G, D)
	aI = aH ^ G + base.I32_rotl(aH, int32(24))
	H = at - 1
	aJ = aI & H
	aK = aE + aJ*20
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL == 0 {
		n = g
		goto d
	}
	c = aK
	I = 0
	aM = aL
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM != aI|-2147483648 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(bY == 0)|base.B2i32(aN != s) != 0 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ != 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b0 == 0 {
		goto r
	}
q:
	m.StepsLeft = b - 1
	b1 = Fn10589(m, aN, s)
	a = m.M
	b = m.StepsLeft
	if b1 != 0 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b2 != 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b3 == 0 {
		goto r
	}
i:
	aO = I + (aJ + 1)
	if aO&H != 0 {
		goto J
	}
	J = aE
K:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		n = g
		goto d
	}
	aP = I + 1
	if uint32(aP) <= uint32((aO-K)&H) {
		c = J
		I = aP
		aM = K
		goto I
	}
	n = g
d:
	if n != l0 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+48))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	b7 = Fn5120(m, b5, b6, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto f
	}
p:
	if k == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+48))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = 0
	if base.B2i32(t == h)|base.B2i32(u == h) != 0 {
		o = h
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aQ == 0 {
		o = h
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aS = base.I32_rotl(aR, int32(15))
	aT = aR ^ 15104
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aU != 0 {
		goto L
	}
	O = aT
	a0 = aS
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	a2 = O * 81
	a3 = 7
	P = 5
	Q = base.I32_rotl(a2+base.I32_rotl(a0+O*9, a3)*P, a3) * P
	R = Q ^ a2 + base.I32_rotl(Q, int32(14))
	S = R ^ Q + base.I32_rotl(R, int32(26))
	a4 = S ^ R + base.I32_rotl(S, P)
	a5 = a4 ^ S + base.I32_rotl(a4, int32(24))
	T = aQ - 1
	a6 = a5 & T
	a7 = a1 + a6*20
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 == 0 {
		o = h
		goto e
	}
	d = a7
	U = 0
	a9 = a8
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 != a5|-2147483648 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(b9 == 0)|base.B2i32(ba != u) != 0 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca != 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cb == 0 {
		goto t
	}
s:
	m.StepsLeft = b - 1
	cc = Fn10589(m, ba, u)
	a = m.M
	b = m.StepsLeft
	if cc != 0 {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cd != 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ce == 0 {
		goto t
	}
j:
	bb = U + (a6 + 1)
	if bb&T != 0 {
		goto O
	}
	V = a1
P:
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == 0 {
		o = h
		goto e
	}
	bc = U + 1
	if uint32(bc) <= uint32((bb-W)&T) {
		d = V
		U = bc
		a9 = W
		goto N
	}
	o = h
e:
	if o != l0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)+48))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	ci = Fn5120(m, cg, ch, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto f
	}
	m.StepsLeft = b
	return
G:
	ay = ax
	az = aw
	A = s + 1
	aA = av
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = (az + ay&255) * 9
	aB = base.I32_rotl(B+aA, int32(7)) * 5
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aC != 0 {
		ay = aC
		az = B
		A = A + 1
		aA = aB
		goto Q
	}
	C = B
	aD = aB
	goto H
R:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = b4
	goto d
r:
	goto R
J:
	J = c + 20
	goto K
f:
	m.StepsLeft = b
	return
L:
	aV = aU
	aW = aT
	L = u + 1
	aX = aS
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = (aW + aV&255) * 9
	aY = base.I32_rotl(N+aX, int32(7)) * 5
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aZ != 0 {
		aV = aZ
		aW = N
		L = L + 1
		aX = aY
		goto S
	}
	O = N
	a0 = aY
	goto M
T:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = cf
	goto e
t:
	goto T
O:
	V = d + 20
	goto P
w:
	bi = bh
	bj = bg
	X = w + 1
	bk = bf
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = (bj + bi&255) * 9
	bl = base.I32_rotl(Y+bk, int32(7)) * 5
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bm != 0 {
		bi = bm
		bj = Y
		X = X + 1
		bk = bl
		goto U
	}
	Z = Y
	bn = bl
	goto x
V:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = cq
	goto b
m:
	goto V
z:
	ag = e + 20
	goto A
B:
	bF = bE
	bG = bD
	ai = y + 1
	bH = bC
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = (bG + bF&255) * 9
	bI = base.I32_rotl(aj+bH, int32(7)) * 5
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bJ != 0 {
		bF = bJ
		bG = aj
		ai = ai + 1
		bH = bI
		goto W
	}
	ak = aj
	bK = bI
	goto C
X:
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = cB
	goto c
o:
	goto X
E:
	ar = f + 20
	goto F
}
func Fn5459(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, j, u, k, v, w, x, y, z, A, f, l, c, n, o, p int32
	var d, q, e, B, r, s, g, t, C, h, D, E int32
	if l0 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if 11 < uint32(i) {
		goto a
	}
	j = int32(1) << (uint(i) % 32)
	if j&408 == 0 {
		goto i
	}
	if l1 == 0 {
		goto j
	}
	if l2 < 0 {
		goto k
	}
	m.StepsLeft = a - 1
	z = Fn5021(m, l1, l2)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	f = z
l:
	if f != 0 {
		l = f
		goto c
	}
m:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if base.B2i32(c == 0)|base.B2i32(c == l0+44) != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if n == 0 {
		h = c
		goto e
	}
	o = *(*int32)(unsafe.Add(b, uint32(n)+80))
	if o == 0 {
		h = c
		goto e
	}
	p = -1
	if c == 0 {
		g = p
		goto f
	}
	d = o
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d == 0 {
		g = p
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if q != 0 {
		goto o
	}
g:
	s = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if s != 0 {
		d = s
		goto n
	}
	g = 0
f:
	t = g
p:
	if t != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	h = C
e:
	D = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	m.T0[D].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l0)+44)) = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+40)) = l
	goto a
i:
	if j&2054 == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if l2 < 0 {
		goto q
	}
	k = l2
r:
	m.StepsLeft = a - 1
	v = Fn5403(m, u, l0, l1, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if 0 <= v {
		goto a
	}
	goto m
q:
	k = -1
	goto r
b:
	m.StepsLeft = a
	return
j:
	l = 0
	goto c
k:
	m.StepsLeft = a - 1
	x = Fn5022(m, l1)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	f = x
	goto l
o:
	e = q
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < uint32(e+20) {
		goto t
	}
	B = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if !(uint32(B) < uint32(c)) {
		t = 1
		goto p
	}
t:
	r = *(*int32)(unsafe.Add(b, uint32(e)))
	if r != 0 {
		e = r
		goto s
	}
	goto g
	goto g
}
func Fn5473(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, q, l, b, r, f, g, h, n, s, o, e, p, d, t, u int32
	var v, w, x, y, z, i, j, A int32
	k = 0
	if base.B2i32(l0 == k)|base.B2i32(l1 == k) != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != 1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l == 0 {
		goto a
	}
	b = l
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r == 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		b = p
		goto d
	}
a:
	m.StepsLeft = c
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j != 0 {
		goto j
	}
k:
	if i != 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	m.StepsLeft = c - 1
	Fn5399(m, b)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto n
	}
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == l1 {
		goto o
	}
	if f == 0 {
		goto p
	}
	if l1 == 0 {
		goto q
	}
	g = f
	h = l1
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if n != s {
		goto s
	}
	o = 1
	if n != 0 {
		g = g + o
		h = h + o
		goto r
	}
	e = 1
b:
	if e != 0 {
		goto g
	}
	goto f
o:
	e = 1
	goto b
p:
	e = 0
	goto b
q:
	e = 0
	goto b
s:
	e = 0
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == 2 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == w {
		goto u
	}
v:
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if y != b {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto i
t:
	u = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if u != b {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	goto c
u:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	goto v
j:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = i
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = j
	goto m
n:
	m.StepsLeft = c
	return
}
func Fn5474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, l, e, n, i, f, g, o, j, p, h, q, r, s, t, u int32
	var k, v, w, x, y, d int32
	c = 0
	l = m.G0
	e = l - 16
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if n != 1 {
		d = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if i == 58 {
		goto c
	}
	f = 1
	g = i
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 0 {
		goto c
	}
	if g != 58 {
		goto e
	}
	j = l1 + f
	p = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if p == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	h = Fn5021(m, l1, f-1)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if h == 0 {
		d = c
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn5438(m, l0, h, e+12)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	m.T0[t].(func(*base.Module, int32))(m, h)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if r < 0 {
		d = c
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if k == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	v = Fn5452(m, l0, k, j, l2)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = v
a:
	m.G0 = e + 16
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	x = Fn5452(m, l0, 0, l1, l2)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	d = x
	goto a
e:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l1+f))))
	f = f + 1
	g = o
	goto d
b:
	m.StepsLeft = a
	return 0
}
func Fn5485(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, e, l, n, f, o, p, g, q, r, h, s, t int32
	var c int64
	i = *(*int32)(unsafe.Add(a, _consts[106]))
	if i != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	d = *(*int32)(unsafe.Add(a, _consts[107]))
	if d != 0 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, _consts[108]))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[109]))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, _consts[110]))
	if g != 0 {
		goto k
	}
l:
	h = *(*int32)(unsafe.Add(a, _consts[111]))
	if h != 0 {
		goto m
	}
b:
	*(*int32)(unsafe.Add(a, _consts[112])) = 0
	c = 0
	*(*int64)(unsafe.Add(a, _consts[113])) = c
	*(*int64)(unsafe.Add(a, _consts[111])) = c
	*(*int64)(unsafe.Add(a, _consts[109])) = c
	*(*int64)(unsafe.Add(a, _consts[108])) = c
	*(*int64)(unsafe.Add(a, _consts[107])) = c
	*(*int64)(unsafe.Add(a, _consts[114])) = c
	goto d
e:
	j = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	l = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[l].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto h
i:
	o = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto j
k:
	q = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto l
m:
	s = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5531(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, z, p, A, q, i, r, g, B, h, C, s, t, D, j, k int32
	var l, n, u, E, v, e, F, f, w, o, x, G, y, d int32
	c = 0
	if base.B2i32(l0 == c)|base.B2i32(l1 == c) != 0 {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z != 18 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q <= 0 {
		d = c
		goto a
	}
	i = c
	r = c
	g = q
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(B+i)))
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if C != 18 {
		f = g
		goto c
	}
	s = 1
	if l1 == h {
		d = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 0 {
		f = g
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D != t {
		f = g
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if j == k {
		goto f
	}
	if j == 0 {
		goto g
	}
	if k == 0 {
		goto h
	}
	l = j
	n = k
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if u != E {
		goto j
	}
	v = 1
	if u != 0 {
		l = l + v
		n = n + v
		goto i
	}
	e = 1
b:
	if e != 0 {
		d = s
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = F
c:
	w = r + 1
	if w < f {
		i = i + 4
		r = w
		g = f
		goto e
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return d
k:
	o = A
	x = p
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if l1 != G {
		goto m
	}
	d = 1
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p <= 0 {
		d = c
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	goto k
f:
	e = 1
	goto b
g:
	e = 0
	goto b
h:
	e = 0
	goto b
j:
	e = 0
	goto b
m:
	y = x - 1
	if y != 0 {
		o = o + 4
		x = y
		goto l
	}
	d = c
	goto a
}
func Fn5541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, n, i, d, o, j, p, q, e, r, f, s, k, t, l int32
	var u, v, w, x, y, c, z, A, B int32
	g = 0
	h = -1
	if base.B2i32(l0 == g)|base.B2i32(l1 == g) != 0 {
		c = h
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if n == 0 {
		c = h
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	if i != 0 {
		j = i
		goto c
	}
	m.StepsLeft = a - 1
	d = Fn5100(m, 10)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+88)) = d
	if d != 0 {
		j = d
		goto c
	}
d:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	A = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	m.StepsLeft = a - 1
	Fn5484(m, z, 0, A, 12, l0+136)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
b:
	m.StepsLeft = a
	return c
c:
	if l2 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	e = Fn5022(m, l2)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	f = 0
	s = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	k = Fn5105(m, s, l1, f, f, e, 2908, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k != 1 {
		goto f
	}
	l = 0
g:
	if 0 <= l {
		c = f
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)+132))
	v = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	m.StepsLeft = a - 1
	Fn5484(m, u, 0, v, 12, l0+136)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	m.T0[x].(func(*base.Module, int32))(m, e)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		c = -1
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	p = Fn5120(m, j, l1, 2908)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a
	return p
f:
	l = k
	goto g
}
func Fn5561(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, f, g, u, k, l, n, v, w, h, x, c, o, p, d, y int32
	var q, r, s, i, t, e int32
	j = 0
	if l0 == j {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w == 18 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h == 0 {
		c = l1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch x - 14 {
	case 0:
		goto f
	default:
		e = h
	case 3:
		c = l1
		goto c
	}
b:
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		e = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = u - 2
	if base.B2i32(k == 0)|base.B2i32(k == 16) != 0 {
		e = j
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == g {
		goto g
	}
	n = g
h:
	v = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.StepsLeft = b
	return v
g:
	n = l
	goto h
c:
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o == c {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if p != 0 {
		goto i
	}
	r = c
j:
	s = r
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if base.B2i32(i == 0)|base.B2i32(i == o) != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if t == 0 {
		s = i
		goto k
	}
	e = t
	goto b
f:
	c = h
	goto c
l:
	e = d
	goto b
i:
	d = p
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch y - 14 {
	case 0, 3:
		goto n
	default:
		goto l
	}
d:
	r = d
	goto j
n:
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if q != 0 {
		d = q
		goto m
	}
	goto d
	goto d
}
func Fn5562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, c, j, s, k, t, f, u, d, l, e, v, n, o, p, g int32
	var q, r, h int32
	if l0 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if i == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if l1 == 0 {
		goto e
	}
	if c == 0 {
		goto a
	}
	j = 0
	s = *(*int32)(unsafe.Add(b, uint32(c)+4))
	k = s - 2
	if base.B2i32(k == j)|base.B2i32(k == 16) != 0 {
		h = j
		goto c
	}
	t = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if t == 18 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if f == 0 {
		d = l1
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(f)+4))
	switch u - 14 {
	case 0:
		goto f
	default:
		h = f
	case 3:
		d = l1
		goto b
	}
c:
	m.StepsLeft = a
	return h
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a
	return c
b:
	if d == c {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+24))
	if l != 0 {
		goto g
	}
	o = d
h:
	p = o
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(p)+20))
	if base.B2i32(g == 0)|base.B2i32(g == c) != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if q == 0 {
		p = g
		goto i
	}
	r = q
j:
	h = r
	goto c
f:
	d = f
	goto b
g:
	e = l
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)+4))
	switch v - 14 {
	case 0, 3:
		goto l
	default:
		r = e
		goto j
	}
d:
	o = e
	goto h
l:
	n = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if n != 0 {
		e = n
		goto k
	}
	goto d
	goto d
}
func Fn5568(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var h, i, l, n, f, o, p, j, q, k, v, b, c, r, s, w int32
	var d, t, x, u, g int32
	if l0 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = o - 2
	if p != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if k == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = k
	c = v
b:
	if c == 9 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r != 0 {
		g = r
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	d = s
g:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if d == w {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if t != 0 {
		goto h
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if u != 0 {
		d = u
		goto g
	}
a:
	g = 0
c:
	m.StepsLeft = e
	return g
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = i - 2
	if base.B2i32(l == 0)|base.B2i32(l == 16) != 0 {
		b = l1
		c = i
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n == 0 {
		b = l1
		c = i
		goto b
	}
	g = n
	goto c
f:
	if p != 16 {
		b = f
		c = o
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if q != 18 {
		b = j
		c = q
		goto b
	}
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 9 {
		g = t
		goto c
	}
	goto d
	goto d
}
func Fn5581(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, e, f, i, j, k, c, l, n, o, g, p, q, r int32
	var d int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+200))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 4
		i = *(*int32)(unsafe.Add(a, uint32(f)+24))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
		*(*int32)(unsafe.Add(a, uint32(f)+24)) = l1
		j = *(*int32)(unsafe.Add(a, uint32(e)+16))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = j - 1
		m.StepsLeft = b
		return f
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	c = m.T0[k].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[n].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto e
	}
c:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	m.StepsLeft = b
	return c
e:
	p = *(*int32)(unsafe.Add(a, uint32(g)+132))
	q = *(*int32)(unsafe.Add(a, uint32(g)+128))
	m.StepsLeft = b - 1
	Fn5484(m, p, 0, q, 12, g+136)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5585(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, f, d, j, i, k, l, c, n, g, o, p, q int32
	var e int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+200))
	if f == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 2
		j = *(*int32)(unsafe.Add(a, uint32(d)+24))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
		i = 0
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(l1 != i)
		k = *(*int32)(unsafe.Add(a, uint32(f)+16))
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = k - 1
		m.StepsLeft = b
		return d
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	c = m.T0[l].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto e
	}
c:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 0
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(l1 != 0)
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	m.StepsLeft = b
	return c
e:
	o = *(*int32)(unsafe.Add(a, uint32(g)+132))
	p = *(*int32)(unsafe.Add(a, uint32(g)+128))
	m.StepsLeft = b - 1
	Fn5484(m, o, 0, p, 12, g+136)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var j, d, k, l, n, o, e, w, p, q, f, x, r, g, y, s int32
	var t, u, h, z, v, i, A, c int32
	if l0 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == 0 {
		goto a
	}
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(s-3) < 6 {
		goto c
	}
	t = 0
	u = s - 1
	if base.B2i32(u == t)|base.B2i32(u == 19) != 0 {
		goto c
	}
	c = t
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
e:
	d = *(*int32)(unsafe.Add(b, uint32(j)+4))
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if 13 < uint32(k) {
		goto a
	}
	l = int32(1) << (uint(k) % 32)
	if l&2146 == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if f == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if x == 1 {
		c = f
		goto b
	}
	r = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(r)+24))
	if g == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if y != 1 {
		r = g
		goto g
	}
	c = g
	goto b
f:
	n = 0
	if l&8704 == n {
		c = n
		goto b
	}
	if d == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if o == 0 {
		goto d
	}
	e = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if w == 1 {
		goto i
	}
	p = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if p != 0 {
		e = p
		goto h
	}
d:
	q = 0
j:
	m.StepsLeft = a
	return q
i:
	q = e
	goto j
c:
	h = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if h == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if z == 1 {
		c = h
		goto b
	}
	v = h
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(v)+24))
	if i == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if A != 1 {
		v = i
		goto k
	}
	c = i
	goto b
}
func Fn5632(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, d, l, e, n, o, f, p, q, g, r, s, h int32
	var t, u, v, w int32
	i = m.G0
	c = i - 32
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j == 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[115]))
	if k == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5633(m, 8727115, 0)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 0 {
		goto g
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != 0 {
		goto k
	}
d:
	v = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	m.StepsLeft = b - 1
	Fn5633(m, 8732607, c+16)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	m.StepsLeft = b - 1
	Fn5633(m, 8732607, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
g:
	p = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[p].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto h
i:
	r = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto j
k:
	t = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, e, p, q, r, s, f, t, g, h, u, d, v int32
	var w, i, j, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	if l2 == 2 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[116]))
	g = t
	h = 12717916
d:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	d = 0
	m.StepsLeft = b - 1
	v = Fn5494(m, f, g, u, l0, l1, 11, l2, 2, d, l4, d, d, d, l3, c)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	if v < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l2
	i = 1
	j = 2
	if base.B2i32(uint32(l2-i) < uint32(j))|base.B2i32(uint32(l2-115) < uint32(j)) != 0 {
		k = i
		goto g
	}
	k = base.B2i32(uint32(l2-1500) < 100)
g:
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 1
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = n + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	Fn5484(m, o, e, p, 11, e)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		goto a
	}
e:
	m.StepsLeft = b
	return
c:
	g = 0
	h = l0 + 80
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = 8589934593
	goto a
}
func Fn5674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, c, e, g, n, o, p, q, r, s, h, t, u, i, v int32
	var j, w, x, y, k, d int32
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	e = -1
	if base.B2i32(l5 == f)|(base.B2i32(l1 == f)|base.B2i32(l2 == f)) != 0 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn5988(m, l1, 8611803)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g == 0 {
		d = e
		goto b
	}
	if l4 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l4
d:
	m.StepsLeft = a - 1
	r = Fn5991(m, g, l5, c+8, l6)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if r != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	i = Fn6001(m, h, u)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l4 != j {
		goto f
	}
g:
	x = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5987(m, x)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == -2 {
		goto h
	}
	k = base.B2i32(i == 0)
i:
	d = k
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return d
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	o = Fn5991(m, g, l2, c+12, l3)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		d = e
		goto b
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if q != 0 {
		goto d
	}
	d = e
	goto b
e:
	if h == l4 {
		d = e
		goto b
	}
	m.StepsLeft = a - 1
	Fn5987(m, h)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = e
	goto b
f:
	m.StepsLeft = a - 1
	Fn5987(m, j)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
h:
	k = -1
	goto i
}
func Fn5677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, f, e, w, x, y, z, A, B, C, j, D, k, E, F, l int32
	var G, H, I, J, n, o, p, q, K, L, r, N, O, P, d, s int32
	var Q, V, R, W, X, Y, Z, aa, S, t, u, T, ab, g, ac, c int32
	var ad, h, ae, af, ag, ah, ai, aj, U, ak, al, am, an int32
	var v int64
	i = 0
	if base.B2i32(l0 == i)|(base.B2i32(l3 == i)|base.B2i32(l2 == i)) != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[117]))
	if f == 0 {
		goto c
	}
	e = 0
	if base.B2i32(f == e)|base.B2i32(l0 == e) != 0 {
		g = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == 0 {
		g = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = base.I32_rotl(x, int32(15))
	z = x ^ 15104
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A != 0 {
		goto h
	}
	l = z
	G = y
i:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = l * 81
	J = 7
	n = 5
	o = base.I32_rotl(I+base.I32_rotl(G+l*9, J)*n, J) * n
	p = o ^ I + base.I32_rotl(o, int32(14))
	q = p ^ o + base.I32_rotl(p, int32(26))
	K = q ^ p + base.I32_rotl(q, n)
	L = K ^ q + base.I32_rotl(K, int32(24))
	r = w - 1
	N = L & r
	O = H + N*20
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		g = e
		goto b
	}
	d = O
	s = 0
	Q = P
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q != L|-2147483648 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(V == 0)|base.B2i32(R != l0) != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if W != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X == 0 {
		goto f
	}
e:
	m.StepsLeft = b - 1
	Y = Fn10589(m, R, l0)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa == 0 {
		goto f
	}
d:
	S = s + (N + 1)
	if S&r != 0 {
		goto k
	}
	t = H
l:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		g = e
		goto b
	}
	T = s + 1
	if uint32(T) <= uint32((S-u)&r) {
		d = t
		s = T
		Q = u
		goto j
	}
	g = e
b:
	if g != 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	c = m.T0[ac].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	m.StepsLeft = b - 1
	af = Fn5022(m, l0)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	ah = *(*int32)(unsafe.Add(a, _consts[117]))
	m.StepsLeft = b - 1
	ai = Fn5109(m, ah, l0, c)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 <= ai {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U != 0 {
		goto n
	}
g:
	am = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[am].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
h:
	B = A
	C = z
	j = l0 + 1
	D = y
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = (C + B&255) * 9
	E = base.I32_rotl(k+D, int32(7)) * 5
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if F != 0 {
		B = F
		C = k
		j = j + 1
		D = E
		goto o
	}
	l = k
	G = E
	goto i
p:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = ab
	goto b
f:
	goto p
k:
	t = d + 20
	goto l
a:
	m.StepsLeft = b
	return
m:
	h = 0
	m.StepsLeft = b - 1
	Fn5484(m, h, h, h, 19, h)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b
	return
n:
	ak = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, i, u, j, v, w, f, g, k, x, y, l, n, e int32
	var z, A, h, o, B, p, C, D, q, r, s, E int32
	d = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != 0 {
		goto b
	}
	f = d
	g = d
	k = 0
c:
	if f|g == 0 {
		goto d
	}
	l = f
	n = k
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	e = 0
	m.StepsLeft = b - 1
	z = Fn5494(m, g, l, n, e, l1, 18, l2, 2, e, l4, l5, e, e, l3, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto f
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto h
	}
	j = d
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = j
	g = i
	k = w
	goto c
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = u
	goto i
d:
	x = *(*int32)(unsafe.Add(a, _consts[118]))
	y = *(*int32)(unsafe.Add(a, _consts[116]))
	l = y
	n = x
	goto e
a:
	m.StepsLeft = b
	return
f:
	h = 0
	if l0 != 0 {
		goto j
	}
	q = h
	r = h
	s = d
k:
	m.StepsLeft = b - 1
	Fn5484(m, s, r, q, 18, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto l
	}
	p = h
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = D
	r = p
	s = o
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = B
	goto m
}
func Fn5711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, t, c, i, u, j, v, w, f, g, k, x, y, l, n, e int32
	var z, A, h, o, B, p, C, D, q, r, s, E int32
	d = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != 0 {
		goto b
	}
	f = d
	g = d
	k = 0
c:
	if f|g == 0 {
		goto d
	}
	l = f
	n = k
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	e = 0
	m.StepsLeft = b - 1
	z = Fn5494(m, g, l, n, e, l1, 19, l2, 2, e, l4, l5, e, e, l3, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		goto f
	}
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto h
	}
	j = d
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = j
	g = i
	k = w
	goto c
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = u
	goto i
d:
	x = *(*int32)(unsafe.Add(a, _consts[118]))
	y = *(*int32)(unsafe.Add(a, _consts[116]))
	l = y
	n = x
	goto e
a:
	m.StepsLeft = b
	return
f:
	h = 0
	if l0 != 0 {
		goto j
	}
	q = h
	r = h
	s = d
k:
	m.StepsLeft = b - 1
	Fn5484(m, s, r, q, 19, 0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto l
	}
	p = h
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = D
	r = p
	s = o
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = B
	goto m
}
func Fn5715(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, q, i, r, s, t, u, c, j, k, v, e, f, w, l int32
	var n, x, o, y, z, A, B, p, g int32
	if l1 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	if l0 != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if i != 0 {
		goto g
	}
h:
	t = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[t].(func(*base.Module, int32))(m, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v <= k {
		goto i
	}
	p = j
	g = k
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(p+g<<2))) = l1
	goto d
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if h != 0 {
		c = h
		goto b
	}
	m.StepsLeft = b - 1
	d = Fn5722(m, l0, 40)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
	if d != 0 {
		c = d
		goto b
	}
	goto f
a:
	m.StepsLeft = b
	return
g:
	r = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[r].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	e = 4
	m.StepsLeft = b - 1
	f = Fn5513(m, j, e, c+e, e)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		B = *(*int32)(unsafe.Add(a, uint32(c)))
		p = f
		g = B
		goto j
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == l {
		goto k
	}
	o = l
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	Fn5484(m, n, o, z, 19, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = x
	goto l
}
func Fn5743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, o, s, t, u, J, af, K, i, j, v, ag, w, x, y, L int32
	var ah, N, k, p, ai, O, P, l, d, Q, aj, ak, z, A, al, am int32
	var an, q, ao, R, S, B, ap, T, U, C, aq, V, e, D, W, X int32
	var n, f, Y, ar, as, E, F, at, au, av, r, aw, Z, aa, G, ax int32
	var ab, ac, H, ay, ad, g, I, ae, h int32
	c = 0
	o = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if o == c {
		goto q
	}
	s = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if o == s {
		goto r
	}
	if o == 0 {
		goto s
	}
	if s == 0 {
		goto t
	}
	t = o
	u = s
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	if J != af {
		goto v
	}
	K = 1
	if J != 0 {
		t = t + K
		u = u + K
		goto u
	}
	i = 1
d:
	if i == 0 {
		m.StepsLeft = a
		return 0
	}
q:
	j = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if j == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if ag == 0 {
		goto w
	}
	if v == 0 {
		h = c
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(v)+8))
	if j == w {
		goto x
	}
	if j == 0 {
		goto y
	}
	if w == 0 {
		goto z
	}
	x = j
	y = w
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if L != ah {
		goto B
	}
	N = 1
	if L != 0 {
		x = x + N
		y = y + N
		goto A
	}
	k = 1
e:
	if k == 0 {
		h = c
		goto a
	}
i:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(b, uint32(p)))
	O = ai - 2
	if O != 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(b, uint32(p)+24))
	if P == 0 {
		goto f
	}
	l = P
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = 0
	Q = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if Q == d {
		goto j
	}
	aj = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	ak = Fn5025(m, Q, aj)
	b = m.M
	a = m.StepsLeft
	if ak != 0 {
		goto j
	}
	D = 0
k:
	if D != 0 {
		h = c
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(l)+32))
	if W != 0 {
		l = W
		goto D
	}
f:
	h = 1
a:
	m.StepsLeft = a
	return h
r:
	i = 1
	goto d
s:
	i = 0
	goto d
t:
	i = 0
	goto d
v:
	i = 0
	goto d
w:
	if v == 0 {
		goto i
	}
	m.StepsLeft = a
	return 0
x:
	k = 1
	goto e
y:
	k = 0
	goto e
z:
	k = 0
	goto e
B:
	k = 0
	goto e
E:
	X = *(*int32)(unsafe.Add(b, uint32(p)+40))
	if X == 0 {
		h = c
		goto a
	}
	n = X
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = 0
	Y = *(*int32)(unsafe.Add(b, uint32(n)+8))
	if Y == f {
		goto l
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	m.StepsLeft = a - 1
	as = Fn5025(m, Y, ar)
	b = m.M
	a = m.StepsLeft
	if as != 0 {
		goto l
	}
	I = 0
m:
	if I != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(b, uint32(n)+32))
	if ae != 0 {
		n = ae
		goto F
	}
	h = c
	goto a
C:
	if O == 15 {
		goto E
	}
	h = c
	goto a
j:
	z = *(*int32)(unsafe.Add(b, uint32(l)+12))
	if z == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if al == 0 {
		goto G
	}
	if A == 0 {
		e = d
		goto b
	}
	am = *(*int32)(unsafe.Add(b, uint32(A)+8))
	m.StepsLeft = a - 1
	an = Fn5025(m, z, am)
	b = m.M
	a = m.StepsLeft
	if an == 0 {
		e = d
		goto b
	}
n:
	q = *(*int32)(unsafe.Add(b, uint32(l)+40))
	if q == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(b, uint32(q)))
	R = ao - 2
	if R != 0 {
		goto H
	}
	S = *(*int32)(unsafe.Add(b, uint32(q)+24))
	if S == 0 {
		goto g
	}
	B = S
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ap = Fn5743(m, B, l1)
	b = m.M
	a = m.StepsLeft
	if ap != 0 {
		e = d
		goto b
	}
	T = *(*int32)(unsafe.Add(b, uint32(B)+32))
	if T != 0 {
		B = T
		goto I
	}
g:
	e = 1
b:
	D = e
	goto k
G:
	if A == 0 {
		goto n
	}
	D = 0
	goto k
J:
	U = *(*int32)(unsafe.Add(b, uint32(q)+40))
	if U == 0 {
		e = d
		goto b
	}
	C = U
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aq = Fn5743(m, C, l1)
	b = m.M
	a = m.StepsLeft
	if aq != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(b, uint32(C)+32))
	if V != 0 {
		C = V
		goto K
	}
	e = d
	goto b
H:
	if R == 15 {
		goto J
	}
	e = d
	goto b
l:
	E = *(*int32)(unsafe.Add(b, uint32(n)+12))
	if E == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	at = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if at == 0 {
		goto L
	}
	if F == 0 {
		g = f
		goto c
	}
	au = *(*int32)(unsafe.Add(b, uint32(F)+8))
	m.StepsLeft = a - 1
	av = Fn5025(m, E, au)
	b = m.M
	a = m.StepsLeft
	if av == 0 {
		g = f
		goto c
	}
o:
	r = *(*int32)(unsafe.Add(b, uint32(n)+40))
	if r == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(b, uint32(r)))
	Z = aw - 2
	if Z != 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(b, uint32(r)+24))
	if aa == 0 {
		goto h
	}
	G = aa
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ax = Fn5743(m, G, l1)
	b = m.M
	a = m.StepsLeft
	if ax != 0 {
		g = f
		goto c
	}
	ab = *(*int32)(unsafe.Add(b, uint32(G)+32))
	if ab != 0 {
		G = ab
		goto N
	}
h:
	g = 1
c:
	I = g
	goto m
L:
	if F == 0 {
		goto o
	}
	I = 0
	goto m
p:
	ac = *(*int32)(unsafe.Add(b, uint32(r)+40))
	if ac == 0 {
		g = f
		goto c
	}
	H = ac
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ay = Fn5743(m, H, l1)
	b = m.M
	a = m.StepsLeft
	if ay != 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(b, uint32(H)+32))
	if ad != 0 {
		H = ad
		goto O
	}
	g = f
	goto c
M:
	if Z == 15 {
		goto p
	}
	g = f
	goto c
	goto p
}
func Fn5765(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, q, k, l, r, s, t, f, n, o, g, h, u, v, w int32
	var x, i, c, d, p int32
	_, _ = r, w
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j != 2 {
		goto c
	}
	p = 0
d:
	m.StepsLeft = b
	return p
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e == 0 {
		goto e
	}
	if j != 4 {
		goto f
	}
	f = e
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if n != 0 {
		i = n
		goto b
	}
	o = 1
	g = 2
	h = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if h == 0 {
		c = o
		d = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if u == 9 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v - 1
	m.StepsLeft = b - 1
	w = Fn5765(m, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto i
	}
	c = o
	d = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	p = c
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	c = 1
	d = 0
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if k != 0 {
		i = k
		goto b
	}
	c = 0
	d = 2
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l != 0 {
		i = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	m.StepsLeft = b - 1
	r = Fn5754(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		f = t
		goto g
	}
i:
	m.StepsLeft = b
	return 0
h:
	c = 0
	d = g
	goto a
}
func Fn5791(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, h, i, e, q, r, s, j, t, k, u, f, v, l, n, w int32
	var o, x, p, y, g, z, c int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h == 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if i != 0 {
		goto d
	}
	e = h
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	switch q - 1 {
	case 0, 1:
		goto f
	default:
		c = d
	case 17:
		goto g
	}
a:
	m.StepsLeft = b
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	c = 0
	goto a
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if l == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n == 0 {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	o = Fn5506(m, w, n, -1)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if o != 0 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p != 0 {
		goto h
	}
	g = 0
	m.StepsLeft = b - 1
	Fn5484(m, g, g, g, 1, g)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	j = Fn5506(m, s, 8443007, -1)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if j != 0 {
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k != 0 {
		goto i
	}
	f = 0
	m.StepsLeft = b - 1
	Fn5484(m, f, f, f, 1, f)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto c
d:
	e = i
	goto e
b:
	m.StepsLeft = b
	return 0
i:
	m.StepsLeft = b - 1
	Fn6013(m, k)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto c
h:
	m.StepsLeft = b - 1
	Fn6013(m, p)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5792(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, h, i, g, q, r, j, s, k, t, e, u, l, n, v, o int32
	var w, p, x, f, y, c int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if h == 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	if i != 0 {
		goto d
	}
	g = h
e:
	q = *(*int32)(unsafe.Add(b, uint32(g)+4))
	switch q - 1 {
	case 0, 1:
		goto f
	default:
		c = d
	case 17:
		goto g
	}
a:
	m.StepsLeft = a
	return c
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	c = 0
	goto a
f:
	l = *(*int32)(unsafe.Add(b, uint32(g)+36))
	if l == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if n == 0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	o = Fn5506(m, v, n, -1)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if o != 0 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if p != 0 {
		goto h
	}
	f = 0
	m.StepsLeft = a - 1
	Fn5484(m, f, f, f, 1, f)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto c
g:
	r = *(*int32)(unsafe.Add(b, uint32(l0)+88))
	m.StepsLeft = a - 1
	j = Fn5506(m, r, 8680781, -1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if j != 0 {
		c = j
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if k != 0 {
		goto i
	}
	e = 0
	m.StepsLeft = a - 1
	Fn5484(m, e, e, e, 1, e)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto c
d:
	g = i
	goto e
b:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a - 1
	Fn6013(m, k)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
h:
	m.StepsLeft = a - 1
	Fn6013(m, p)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn5847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, d, l, t, n, g, u, o, e, v, h, i, j, p, w, q int32
	var f, r, k, x, y, c int32
	s = m.G0
	d = s - 16
	m.G0 = d
	if l3 == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(b, uint32(l3)))
	if t != 1 {
		goto f
	}
	if l2 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+44))
	if o == 0 {
		goto c
	}
	e = o
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)+36))
	if v == 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if r != 0 {
		e = r
		goto g
	}
c:
	k = 0
	if l4 == k {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	c = k
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
e:
	l = -1
	if l4 == 0 {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	c = l
	goto a
f:
	if l4 != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	m.StepsLeft = a - 1
	Fn5839(m, l0, l1, 3069, 2, n, g, g, 8755338, d)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	c = -1
	goto a
j:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 0
	goto k
d:
	m.StepsLeft = a
	return 0
l:
	m.StepsLeft = a - 1
	x = Fn5842(m, l0, e, l3, l4)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	c = x
	goto a
h:
	h = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if h == l2 {
		goto m
	}
	if h == 0 {
		goto n
	}
	if l2 == 0 {
		goto o
	}
	i = h
	j = l2
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	w = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if p != w {
		goto q
	}
	q = 1
	if p != 0 {
		i = i + q
		j = j + q
		goto p
	}
	f = 1
b:
	if f != 0 {
		goto l
	}
	goto i
m:
	f = 1
	goto b
n:
	f = 0
	goto b
o:
	f = 0
	goto b
q:
	f = 0
	goto b
}
func Fn5877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, h, c, q, d, r, i, e, s, j, k, g, l, t, u, n int32
	var o, p int32
	if l2 != 0 {
		goto d
	}
e:
	p = 0
f:
	m.StepsLeft = a
	return p
d:
	f = l2
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if h == 0 {
		goto a
	}
	c = h
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)))
	if q == 1 {
		goto a
	}
	if l1 == c {
		goto i
	}
	i = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if i&65664 == 128 {
		goto j
	}
b:
	n = *(*int32)(unsafe.Add(b, uint32(c)+64))
	if n != 0 {
		c = n
		goto h
	}
a:
	o = *(*int32)(unsafe.Add(b, uint32(f)))
	if o != 0 {
		f = o
		goto g
	}
	goto e
i:
	d = 0
	m.StepsLeft = a - 1
	Fn5848(m, l0, 3003, l1, d, 8476098, d, d, d)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		m.StepsLeft = a
		return 3003
	}
k:
	m.StepsLeft = a
	return 0
j:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = i | 65536
	e = c
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	if s != 4 {
		g = 0
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(e)+92))
	if j != 0 {
		g = j
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+64))
	if k != 0 {
		e = k
		goto l
	}
	g = 0
c:
	m.StepsLeft = a - 1
	l = Fn5877(m, l0, l1, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+48))
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = u ^ 65536
	if l != 0 {
		p = l
		goto f
	}
	goto b
	goto b
}
func Fn5943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, f, c, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x int32
	var d int64
	e = 0
	if base.B2i32(l0 == e)|base.B2i32(l1 == e) == e {
		goto b
	}
c:
	m.StepsLeft = b
	return 0
b:
	f = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	c = m.T0[f].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	m.StepsLeft = b - 1
	p = Fn5861(m, o+48, 10, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 0 <= p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, s, t, u, 16, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[97]))
	m.StepsLeft = b - 1
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		goto c
	}
a:
	m.StepsLeft = b
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5484(m, i, j, k, 16, 0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return c
}
func Fn5960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, l, c, n, o, p, e, q, r, s, f, t, g, u, v, w int32
	var h, i, x, j, y, k, z, A, B, C, D int32
	_ = n
	d = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d
	m.StepsLeft = a - 1
	n = Fn5831(m, c+8, l3, d)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	e = Fn5036(m, p, 8723887)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = e
	m.StepsLeft = a - 1
	r = Fn5831(m, c+12, l4, 0)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn5036(m, e, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f
	g = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if g != 0 {
		goto b
	}
	h = f
c:
	m.StepsLeft = a - 1
	i = Fn5036(m, h, 8723688)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = i
	m.StepsLeft = a - 1
	j = Fn5036(m, i, l5)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = j
	m.StepsLeft = a - 1
	k = Fn5036(m, j, 8756649)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	m.StepsLeft = a - 1
	Fn5823(m, l0, 2, l1, l2, 0, k, l6, l7, l8, l9)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+8))
	C = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	m.T0[C].(func(*base.Module, int32))(m, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		m.G0 = c + 16
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
b:
	u = *(*int32)(unsafe.Add(b, _consts[97]))
	m.StepsLeft = a - 1
	m.T0[u].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 0
	w = *(*int32)(unsafe.Add(b, uint32(c)+8))
	h = w
	goto c
}
func Fn6059(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, k, e, d, g, f, l, p, q, r, s, t, u, n, h int32
	var o, i, v, w, x int32
	_, _ = s, w
	j = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(b, uint32(c)+16))
	e = k
	d = j
	g = k
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if f == 32 {
		goto a
	}
	if 2 <= uint32((f-9)&255) {
		goto f
	}
	if f != 10 {
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = l
	p = *(*int32)(unsafe.Add(b, uint32(c)+28))
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = p + l
g:
	n = d + 1
	if n < d {
		goto h
	}
	h = n
i:
	o = 1
	i = e + o
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if v != 0 {
		e = i
		d = h
		g = g + o
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = i
	m.StepsLeft = a - 1
	w = Fn6020(m, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	j = h
	goto d
a:
	u = *(*int32)(unsafe.Add(b, uint32(c)+32))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = u + 1
	goto g
j:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = e
	if d < 5 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c)+52)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if 249 < r-g {
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn6020(m, l0)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	m.StepsLeft = a
	return d
f:
	if f != 13 {
		goto j
	}
	goto a
c:
	m.StepsLeft = a
	return 0
h:
	h = 2147483647
	goto i
}
func Fn6102(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, z, A, B, C, D, c, e, l, f, g, h, n, o, p int32
	var i, q, r, s, E, j, k, t, u, v, w, F, x, G int32
	_ = B
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if y&64 != 0 {
		c = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 249 < z-A {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	B = Fn6020(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = D
a:
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l != 0 {
		goto c
	}
	r = l1
	s = e
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	j = 0
	k = s
	t = E
e:
	if t == 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	w = Fn6062(m, l0)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if w == l1 {
		goto h
	}
	x = w
i:
	m.StepsLeft = b
	return x
b:
	m.StepsLeft = b
	return 0
c:
	f = l1
	g = l
	h = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g != n {
		j = g
		k = h
		t = n
		goto e
	}
	o = 1
	p = f + o
	i = h + o
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != 0 {
		f = p
		g = q
		h = i
		goto j
	}
	r = p
	s = i
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	G = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G + (k - e)
	m.StepsLeft = b
	return 1
f:
	u = j - 9
	if int32(1)<<(uint(u)%32)&8388627 != 0 {
		goto l
	}
	v = 0
m:
	if base.B2i32(j == 62)|v != 0 {
		goto k
	}
	goto g
l:
	v = base.B2i32(uint32(u) <= 23)
	goto m
h:
	x = 1
	goto i
}
func Fn6117(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, l, n, o, p, f, g, c, h, i, q, r, d, s, t int32
	var u, e, v, w, x, y, z, A, B int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if uint32(o) <= uint32(n) {
		goto b
	}
	p = o
c:
	f = l + p
	g = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(f) < uint32(g) {
		goto d
	}
	t = j
	u = f
e:
	e = u - l
	v = 0
	if v < e {
		goto f
	}
	w = v
g:
	x = 0
	if x <= e {
		goto h
	}
	y = x
i:
	z = y
	A = w
	B = int32(uint32(e) >> 31)
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = A
	m.StepsLeft = b
	return B
k:
	z = r
	A = 0
	B = 1
	goto j
b:
	p = n
	goto c
d:
	c = j
	h = f
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if c != 0 {
		goto m
	}
	r = 0
	switch i - 34 {
	case 0, 5:
		goto n
	default:
		d = r
	case 28:
		goto k
	}
a:
	s = h + 1
	if uint32(s) < uint32(g) {
		c = d
		h = s
		goto l
	}
	t = d
	u = g
	goto e
m:
	if i != c {
		goto o
	}
	q = 0
p:
	d = q
	goto a
o:
	q = c
	goto p
n:
	d = i
	goto a
f:
	w = e
	goto g
h:
	y = t
	goto i
}
func Fn6128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, o, p, g, q, r, h, d, i, s, j, k, l, t, u int32
	var v, n, w, f int32
	e = 0
	if l1 < e {
		f = e
		goto b
	}
	m.StepsLeft = c - 1
	b = Fn6045(m)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		f = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p != 0 {
		goto d
	}
	d = 1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2 & d
	i = int32(uint32(l2) >> (uint(d) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i & d
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = int32(uint32(l2)>>7) & d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = int32(uint32(l2)>>4) & d
	s = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = s&8087648 | l2&133921791
	j = 8
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = i&6 | int32(uint32(l2)>>24)&j
	k = l2 ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = int32(uint32(k)>>12) & d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = int32(uint32(k)>>(uint(j)%32)) & d
e:
	m.StepsLeft = c - 1
	l = Fn6037(m, b, l0, l1, 2)
	a = m.M
	c = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
	n = 0
g:
	m.StepsLeft = c - 1
	Fn6044(m, b)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = n
b:
	m.StepsLeft = c
	return f
a:
	m.StepsLeft = c
	return 0
d:
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 1
	g = l2 & 256
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = base.B2i32(int32(uint32(g)>>8) == 0)
	q = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = q&6889572 | l2&74000869
	if g != 0 {
		goto i
	}
j:
	if l2&524288 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if h == 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn5503(m, h, 0)
	a = m.M
	c = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
h:
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = 2855
	goto j
f:
	m.StepsLeft = c - 1
	u = Fn6126(m, b, l)
	a = m.M
	c = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = u
	goto g
}
func Fn6130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, n, e, o, p, f, c, g, q, h, i, j, r, s, t int32
	var k int32
	d = 0
	if base.B2i32(l0 == d)|base.B2i32(l2 < d) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6123(m, l0)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n != 0 {
		goto d
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = l3 & c
	g = int32(uint32(l3) >> (uint(c) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g & c
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = int32(uint32(l3)>>7) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = int32(uint32(l3)>>4) & c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = q&8087648 | l3&133921791
	h = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = g&6 | int32(uint32(l3)>>24)&h
	i = l3 ^ -1
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = int32(uint32(i)>>12) & c
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = int32(uint32(i)>>(uint(h)%32)) & c
e:
	m.StepsLeft = b - 1
	j = Fn6037(m, l0, l1, l2, 2)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	s = Fn6126(m, l0, j)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = s
g:
	m.StepsLeft = b
	return k
c:
	k = 0
	goto g
a:
	m.StepsLeft = b
	return 0
d:
	if l0 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	e = l3 & 256
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(e)>>8) == 0)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = o&6889572 | l3&74000869
	if e != 0 {
		goto i
	}
j:
	if l3&524288 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if f == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5503(m, f, 0)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
h:
	goto e
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = 2855
	goto j
f:
	m.StepsLeft = b
	return 0
}
func Fn6143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, s, g, t, c, u, j, k, l, v, n, o, h, p, i, w int32
	var x, q, y, d, r, z, A, B, e int32
	_ = A
	f = 0
	if l0 == f {
		e = f
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, _consts[119])))
	if s&1 != 0 {
		e = f
		goto b
	}
	m.StepsLeft = a - 1
	g = Fn6189(m, l0, 8608286, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g == 0 {
		e = f
		goto b
	}
	if l1 != 0 {
		d = l1
		goto c
	}
	m.StepsLeft = a - 1
	c = Fn6139(m, g)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	j = 0
	k = c + 16
	if k == j {
		h = j
		goto d
	}
	m.StepsLeft = a - 1
	l = Fn10573(m, k, 10452192, 157, 8, 2861)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l == 0 {
		h = -1
		goto d
	}
	n = *(*int32)(unsafe.Add(b, uint32(l)+4))
	if n == 23 {
		goto f
	}
	o = n
g:
	h = o
d:
	p = 0
	if p < h {
		goto h
	}
	i = p
i:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if w&64 != 0 {
		d = i
		goto c
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)))
	q = x - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = q
	if q != 0 {
		d = i
		goto c
	}
	m.StepsLeft = a - 1
	Fn4930(m, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = i
c:
	m.StepsLeft = a - 1
	r = Fn5283(m, 3028, 3029, g, d)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if r != 0 {
		e = r
		goto b
	}
	m.StepsLeft = a - 1
	A = Fn6168(m, g)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
b:
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a
	return 0
e:
	d = 0
	goto c
f:
	o = 2
	goto g
h:
	i = h
	goto i
}
func Fn6228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, j, k, f, g, h, i, b, c int32
	d = l0 - 6
	if 5 < uint32(d) {
		goto b
	}
	e = d << 2
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	f = j
	g = base.B2i32(k&l3 == 0)
c:
	if g != 0 {
		goto d
	}
	h = 0
e:
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	i = l1 + 4
	if 11 < uint32(l0) {
		c = i
		goto a
	}
	b = int32(1) << (uint(l0) % 32)
	if b&192 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 196621
	return l1 + 8
b:
	f = -2145910768
	g = 1
	goto c
d:
	h = l2 & 131072
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 - 2145910784
	return l1 + 4
a:
	return c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 458752
	c = l1 + 8
	goto a
g:
	if b&768 != 0 {
		goto h
	}
	if b&3072 == 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 589824
	return l1 + 8
}
func Fn6328(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, k, e, f, l, g, n, o, p, q, r, h, i, s, j int32
	var t int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	d = Fn10607(m, c<<1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn10607(m, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	g = 8
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	o = Fn6316(m, l0+112, l, g, 31, g, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		goto e
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if s == h {
		goto f
	}
g:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	Fn6326(m, l0, -4, 8393314)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	m.StepsLeft = b
	return -1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = e
	m.StepsLeft = b
	return e
d:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
b:
	m.StepsLeft = b
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	Fn10608(m, q)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	Fn10608(m, r)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	goto g
}
func Fn6438(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, d, p, c, q, r, j, s, t, k, u, v, w, e, f int32
	var x, l, y, g, z, A, B, h, C, D, n int32
	i = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	c = Fn6398(m, p, i, i)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto c
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u == l1^1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = v + w
	f = k
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if x == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	g = Fn6406(m, c, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = A
	m.StepsLeft = b - 1
	Fn6401(m, d+12)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	h = g
g:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	D = Fn6408(m, h, C)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != 0 {
		goto h
	}
i:
	m.G0 = d + 16
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, s, t, j)
	goto d
b:
	h = c
	goto g
f:
	l = 1
	e = e + l
	f = f - l
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	goto i
}
func Fn6448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, U, c, d, V, y, h, i, j, z, A, B, k, C, l, D int32
	var W, X, n, o, E, F, G, p, H, I, Y, e, Z, J, q, r int32
	var s, K, L, N, t, O, u, v, w, P, Q, R, x, S, T, f int32
	g = 1
	U = *(*int32)(unsafe.Add(b, _consts[6]))
	c = *(*int32)(unsafe.Add(b, uint32(U)+92))
	if l2 != g {
		goto a
	}
	if l1 != c {
		goto f
	}
g:
	D = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	W = *(*int32)(unsafe.Add(b, uint32(D)+4))
	m.StepsLeft = a - 1
	X = Fn6408(m, D, W)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return X ^ 1
a:
	if l1 == c {
		f = g
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if e == Z {
		goto h
	}
i:
	if e != 5 {
		f = 0
		goto b
	}
	v = l1 + 16
	w = 8559478
	P = 5
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if Q == R {
		goto k
	}
	T = Q - R
l:
	f = base.B2i32(T == 0)
b:
	m.StepsLeft = a
	return f
c:
	if d != 5 {
		goto a
	}
	n = l1 + 16
	o = 8559478
	E = 5
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	G = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if F == G {
		goto n
	}
	I = F - G
o:
	if I != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(l0-12)))
	m.StepsLeft = a
	return base.B2i32(Y != 0)
f:
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if d != V {
		goto c
	}
	y = 16
	h = 0
	if d == h {
		l = h
		goto d
	}
	i = l1 + y
	j = c + y
	z = d
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if A == B {
		goto q
	}
	l = A - B
d:
	if l != 0 {
		goto c
	}
	goto g
q:
	k = 1
	C = z - k
	if C != 0 {
		i = i + k
		j = j + k
		z = C
		goto p
	}
	l = h
	goto d
n:
	p = 1
	H = E - p
	if H != 0 {
		n = n + p
		o = o + p
		E = H
		goto m
	}
	I = 0
	goto o
h:
	J = 16
	q = 0
	if e == q {
		u = q
		goto e
	}
	r = l1 + J
	s = c + J
	K = e
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if L == N {
		goto s
	}
	u = L - N
e:
	if u == 0 {
		f = g
		goto b
	}
	goto i
s:
	t = 1
	O = K - t
	if O != 0 {
		r = r + t
		s = s + t
		K = O
		goto r
	}
	u = q
	goto e
k:
	x = 1
	S = P - x
	if S != 0 {
		v = v + x
		w = w + x
		P = S
		goto j
	}
	T = 0
	goto l
}
func Fn6450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, e, d, C, o, f, g, h, p, q, r, i, s, j, t, u int32
	var D, E, v, F, c, G, H, k, l, w, x, y, n, z, A, I int32
	var J, K int32
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	e = *(*int32)(unsafe.Add(a, uint32(B)+92))
	if e != l1 {
		goto d
	}
e:
	t = l0 - 16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto f
	}
	c = u
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 262
	m.StepsLeft = b
	return l4
a:
	if d != 5 {
		goto b
	}
	k = l1 + 16
	l = 8559478
	w = 5
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if x == y {
		goto j
	}
	A = x - y
k:
	if A != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = I
	m.StepsLeft = b
	return l4
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d != C {
		goto a
	}
	o = 16
	f = 0
	if d == f {
		j = f
		goto c
	}
	g = l1 + o
	h = e + o
	p = d
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if q == r {
		goto m
	}
	j = q - r
c:
	if j != 0 {
		goto a
	}
	goto e
m:
	i = 1
	s = p - i
	if s != 0 {
		g = g + i
		h = h + i
		p = s
		goto l
	}
	j = f
	goto c
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	E = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	m.StepsLeft = b - 1
	v = Fn6416(m, D, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(t))) = v
		c = v
		goto g
	}
n:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 6
	m.StepsLeft = b
	return l4
b:
	m.StepsLeft = b - 1
	J = Fn4399(m, l0, l1, l2, l3, l4)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto n
	}
	m.StepsLeft = b
	return J
j:
	n = 1
	z = w - n
	if z != 0 {
		k = k + n
		l = l + n
		w = z
		goto i
	}
	A = 0
	goto k
}
func Fn6516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d, s, h, c, C, D, i, E, t, F, G, j, k, H, u int32
	var l, v, f, g, I, w, J, K, x, n, y, o, p, L, N, e int32
	var O, P, z, A, Q, R, q int32
	var r int64
	_, _ = F, Q
	B = m.G0
	d = B - 32
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, _consts[123]))
	if l2 != 0 {
		goto f
	}
	h = s
g:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	if l1 != 0 {
		goto h
	}
	c = s
i:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == 0 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	i = Fn6518(m, l0, d+28)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t == 0 {
		goto l
	}
	j = t
m:
	k = *(*int32)(unsafe.Add(a, uint32(i)+16))
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = *(*int32)(unsafe.Add(a, uint32(k+(H|j)<<2)))
	if u == -1 {
		goto b
	}
	l = u + k
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v == c {
		o = l
		goto c
	}
	f = l
	g = v
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if base.B2i32(g == 0)|base.B2i32(I != j) != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != J {
		goto d
	}
	m.StepsLeft = b - 1
	K = Fn10583(m, g+16, c+16, w)
	a = m.M
	b = m.StepsLeft
	if K == 0 {
		o = f
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x == -1 {
		goto b
	}
	n = x + k
	y = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if y != c {
		f = n
		g = y
		goto n
	}
	o = n
c:
	p = o
o:
	if p != 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	e = Fn4953(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = r
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 18
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = 16
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N + z
	if P != 0 {
		goto q
	}
	A = 0
r:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	m.StepsLeft = b - 1
	Q = Fn4539(m, i, c, d+8)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = e
e:
	m.G0 = d + 32
	m.StepsLeft = b
	return q
f:
	h = l2
	goto g
h:
	c = l1
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D == 0 {
		q = 0
		goto e
	}
	goto k
a:
	m.StepsLeft = b
	return 0
l:
	m.StepsLeft = b - 1
	F = Fn4485(m, c)
	a = m.M
	b = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = G
	goto m
b:
	p = 0
	goto o
p:
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	q = L
	goto e
q:
	A = c + z
	goto r
}
func Fn6859(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, g, k, l, n, o, p, q, d, f, r, h, s, t, u int32
	var v, w, x, i, y, z, A, e int32
	j = m.G0
	c = j - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch g - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto a
	case 3:
		goto i
	case 4:
		goto d
	default:
	}
	if g != 101 {
		goto a
	}
d:
	m.StepsLeft = b - 1
	z = Fn6889(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	e = z
c:
	m.G0 = c + 48
	m.StepsLeft = b
	return e
e:
	e = 1
	goto c
a:
	i = 0
	m.StepsLeft = b - 1
	Fn6904(m, l0, l1, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3514
	e = i
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w == x {
		goto d
	}
	goto a
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if t == 0 {
		goto l
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+144)) = 3
	e = 1
	goto c
h:
	base.MemoryCopy(m, c, l1, int32(48))
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = d + q
	if uint32(p) <= uint32(f) {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	h = r - 9
	if base.B2i32(23 < uint32(h))|base.B2i32(int32(1)<<(uint(h)%32)&8388627 == 0) != 0 {
		goto f
	}
	d = d + 1
	goto n
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto e
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	l = Fn6915(m, l0, l1, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		goto k
	}
	goto e
b:
	m.StepsLeft = b
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s + d
	goto o
f:
	goto p
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto m
}
func Fn6953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, r, D, c, E, F, s, G, t, h, u, i, j, v, H, w int32
	var e, k, I, l, J, K, n, o, x, y, L, f, N, g, O, P int32
	var Q, z, p, R, q, A, S, B, T, U, V, W, C int32
	d = 0
	if l0 == d {
		c = d
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	if r == 0 {
		c = d
		goto c
	}
	D = *(*int32)(unsafe.Add(b, uint32(r)))
	c = D
c:
	if c == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(b, _consts[124]))
	s = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if s == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	G = Fn6525(m, s, F)
	b = m.M
	a = m.StepsLeft
	t = G
h:
	if t != 0 {
		goto i
	}
	k = d
j:
	I = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	l = Fn6951(m, l0, c, I, k)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l != 0 {
		goto k
	}
	C = -1
l:
	m.StepsLeft = a
	return C
f:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
g:
	t = 0
	goto h
i:
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	u = 8540506
	if h == u {
		goto m
	}
	if h == 0 {
		goto n
	}
	i = h
	j = u
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if v != H {
		goto p
	}
	w = 1
	if v != 0 {
		i = i + w
		j = j + w
		goto o
	}
	e = 1
b:
	k = base.B2i32(e != 0)
	goto j
m:
	e = 1
	goto b
n:
	e = 0
	goto b
p:
	e = 0
	goto b
k:
	if k == 0 {
		q = c
		goto d
	}
	K = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(b, uint32(K)+12))
	o = 0
	x = *(*int32)(unsafe.Add(b, uint32(n)+60))
	if x == o {
		f = o
		goto e
	}
	m.StepsLeft = a - 1
	y = Fn4575(m, x, base.I32_rotl(c, int32(29)))
	b = m.M
	a = m.StepsLeft
	if y == 0 {
		f = o
		goto e
	}
	L = *(*int32)(unsafe.Add(b, uint32(y)))
	f = L
e:
	if f == 0 {
		goto q
	}
	z = f
r:
	p = z
s:
	if p != 0 {
		q = p
		goto d
	}
	m.StepsLeft = a - 1
	Fn5395(m, l)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = a
	return -1
d:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(b, uint32(A)+8))
	B = S + 1
	if B != 0 {
		goto t
	}
u:
	m.StepsLeft = a - 1
	Fn7646(m, q)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	V = Fn7213(m, U, l, q, 0)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	C = V - 1
	goto l
q:
	N = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	g = Fn5417(m, N)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		p = 0
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(g)+20)) = c
	m.StepsLeft = a - 1
	Fn6546(m, n, c)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6544(m, n, c, g)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = g
	goto r
t:
	*(*int32)(unsafe.Add(b, uint32(A)+8)) = B
	goto u
}
func Fn7015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, i, j, d, k, e, l, n, o, p, q, r, s, c, t, u int32
	var v, w, h, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	switch i - 10 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	m.StepsLeft = b - 1
	u = Fn7107(m, l0, 3587, 3588, l2, 0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto g
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	h = 1
h:
	f = h
d:
	m.StepsLeft = b
	return f
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch d - 124 {
	case 0:
		goto i
	case 1:
		goto a
	case 2:
		goto j
	default:
	}
	if d == 62 {
		c = 2
		goto c
	}
	if d != 43 {
		goto a
	}
	c = 3
c:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
e:
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
		f = 1
		goto d
	}
b:
	m.StepsLeft = b
	return 0
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	e = Fn7106(m, k)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if q != 12 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r != 124 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = 5
	goto c
j:
	c = 4
	goto c
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+52))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = o
	f = 1
	goto d
g:
	h = 1
	goto h
}
func Fn7020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, c, F, G, H, I, h, p, g, f, q, r, s, t, J int32
	var K, u, k, v, L, i, w, j, N, x, O, y, P, z, Q, d int32
	var R, S, T, l, A, U, n, V, W, X, o, Y, Z, aa, B, C int32
	var ab, ac, D, ad int32
	_, _ = H, S
	E = m.G0
	e = E - 32
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if F == 27 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = 0
	if base.B2i32(h == p)|base.B2i32(l2 == h) == p {
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	i = l2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if w != 0 {
		i = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	if j != 0 {
		goto k
	}
	z = 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	if h == 0 {
		goto m
	}
n:
	m.G0 = e + 32
	m.StepsLeft = b
	return 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 10782932
	m.StepsLeft = b - 1
	H = Fn6990(m, G, 8488718, e+16)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	g = *(*int32)(unsafe.Add(a, uint32(h)+24))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	r = 511
	s = 261632
	t = 133955584
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == q {
		k = g&r + f&r | (g&s + f&s | (g&t + f&t | f&-134217728))
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K == 1 {
		k = f | g
		goto b
	}
	if uint32(f) < uint32(g) {
		goto o
	}
	u = f
p:
	k = u
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = k
	goto g
o:
	u = g
	goto p
h:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = v
	goto i
k:
	N = *(*int32)(unsafe.Add(a, uint32(j)+24))
	x = N * 36
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if O == 7 {
		goto q
	}
	y = x + 10782896
r:
	P = *(*int32)(unsafe.Add(a, uint32(y)+16))
	z = P
	goto l
q:
	y = x + 10782192
	goto r
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = 10782932
	m.StepsLeft = b - 1
	S = Fn6990(m, R, 8701718, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+44))
	A = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if A != 0 {
		goto s
	}
t:
	if l != 0 {
		goto u
	}
v:
	n = *(*int32)(unsafe.Add(a, uint32(d)+48))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == V {
		goto w
	}
	o = n
x:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if d == Y {
		goto y
	}
z:
	m.StepsLeft = b - 1
	Fn7038(m, d)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = B - 52
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(C) <= uint32(ab) {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(ac) <= uint32(C) {
		goto c
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(B-D))) = uint8(D)
c:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(ad)
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = l
	goto t
u:
	U = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = U
	goto v
w:
	W = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+48))
	o = X
	goto x
y:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Z
	goto z
}
func Fn7028(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, y, c, z, A, l, e, n, B, C, D, o, p, E, F, q int32
	var G, H, i, f, I, J, K, r, L, N, g, j, s, t, O, P int32
	var h, Q, k, u, R, S, T, U, V, W, v, X, w, x, Y, Z int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	c = Fn7037(m, y)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	o = 8
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = c + o
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	q = Fn6994(m, l1, p, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	w = q
h:
	m.StepsLeft = b
	return w
a:
	m.StepsLeft = b
	return 0
d:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	m.StepsLeft = b
	return 1
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if n != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e
	B = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = c
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = c
	goto j
c:
	x = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = x
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+51)) = uint8(Z)
	m.StepsLeft = b
	return x
g:
	H = 10781200
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i+f-1))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[125]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[125]))))
	L = *(*int32)(unsafe.Add(a, _consts[126]))
	N = base.I32_rem_u_s(J*(r*r)+f, L)
	g = N<<4 + 10781216
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 0
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == j {
		h = j
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f == t {
		goto l
	}
	if uint32(f) < uint32(t) {
		h = j
		goto b
	}
m:
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	g = H + P<<4
	goto k
n:
	if h != 0 {
		goto o
	}
	k = 0
p:
	if k == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(u-1) <= 11 {
		goto q
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = v
	goto h
b:
	goto n
l:
	m.StepsLeft = b - 1
	O = Fn2579(m, s, i, f)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto m
	}
	h = g
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = Q
	goto p
q:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	T = Fn6991(m, R, S)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto c
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	W = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.StepsLeft = b
	return W
}
func Fn7035(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, r, s, h, d, i, e, j, t, u, f, k, v, w, x int32
	var y, z, A, B, l, C, D, g, E, F, G, n, o, H, I, p int32
	var J, K int64
	m.StepsLeft = b - 1
	c = Fn7052(m, l0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if h != 12 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A != 42 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = K
	l = 2
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	g = Fn2358(m, D, l)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	if g == 0 {
		p = l
		goto c
	}
	F = 42
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 1
	m.StepsLeft = b
	return n
a:
	m.StepsLeft = b
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+52))
	m.StepsLeft = b
	return s
c:
	m.StepsLeft = b
	return p
b:
	o = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = o
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+51)) = uint8(I)
	p = o
	goto c
f:
	if h != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+24))
	j = e & -512
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t == 0 {
		f = j | (e&511 + 1)
		goto d
	}
	if uint32(e) < 512 {
		f = 1
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u != 1 {
		goto g
	}
	f = j | 1
d:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = f
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = J
	k = l1 + 8
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.StepsLeft = b - 1
	x = Fn6994(m, c, k, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7053(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b
	return x
}
func Fn7077(m *base.Module, l0 int32) int32 {
	var b, c, a int32
	if uint32(l0) <= 8256 {
		goto d
	}
	if uint32(l0) < 8304 {
		goto a
	}
	if uint32(l0) <= 55295 {
		goto e
	}
	if uint32(l0) < 63744 {
		goto a
	}
	if uint32(l0) <= 65533 {
		goto f
	}
	if uint32(l0-65536) < 1048576 {
		goto b
	}
a:
	a = 0
c:
	return a
b:
	return 1
d:
	if uint32(l0) <= 246 {
		goto g
	}
	if l0 == 247 {
		goto a
	}
	if uint32(l0) <= 8191 {
		goto h
	}
	if uint32(l0) < 8204 {
		goto a
	}
	if uint32(l0-8255) < 4294967247 {
		goto b
	}
	goto a
g:
	b = 1
	if l0 == 183 {
		a = b
		goto c
	}
	if base.B2i32(l0 == 215)|base.B2i32(uint32(l0) < 192) != 0 {
		goto a
	}
	a = b
	goto c
h:
	if l0 == 894 {
		goto a
	}
	goto b
e:
	c = 1
	if uint32(l0) < 8592 {
		a = c
		goto c
	}
	if base.B2i32(uint32(l0) < 11264)|base.B2i32(4294967279 <= uint32(l0-12289)) != 0 {
		goto a
	}
	a = c
	goto c
f:
	if uint32(l0-65008) < 4294967264 {
		goto b
	}
	goto a
	goto a
}
func Fn7087(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, d, e, q, i, j, f, k, l, z, A, r, s, t, g, n int32
	var o, B, u, C, v, D, p, w, x, h, c int32
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	if uint32(l1) <= uint32(l0) {
		goto d
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	q = base.I32_extend8_s(e)
	if 0 <= q {
		goto f
	}
	m.StepsLeft = b - 1
	u = Fn7067(m, d+12, l1)
	a = m.M
	b = m.StepsLeft
	if u != 2097151 {
		goto g
	}
	v = 1
h:
	c = v
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
d:
	c = 0
	goto a
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if D != 92 {
		h = 0
		goto b
	}
	p = 1
	w = l0 + p
	if uint32(l1) <= uint32(w) {
		h = p
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 13 < uint32(x) {
		h = p
		goto b
	}
	h = int32(base.Ui32(int32(3071)) >> (uint(x) % 32))
b:
	c = h & 1
	goto a
f:
	if e != 45 {
		goto j
	}
	i = l0 + 1
	if uint32(l1) <= uint32(i) {
		goto d
	}
	j = 0
	f = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = base.I32_extend8_s(f)
	if k < j {
		n = f
		o = j
		goto e
	}
	if k == 45 {
		goto k
	}
	l = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[127]))))
	if z == l {
		c = l
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if A != 92 {
		g = 0
		goto c
	}
	r = 1
	s = l0 + 2
	if uint32(l1) <= uint32(s) {
		g = r
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 13 < uint32(t) {
		g = r
		goto c
	}
	g = int32(base.Ui32(int32(3071)) >> (uint(t) % 32))
c:
	if g&1|base.B2i32(k == 0) != 0 {
		c = l
		goto a
	}
	n = f
	o = j
e:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[127]))))
	c = o | base.B2i32(B == 1)
	goto a
j:
	if e == 92 {
		goto i
	}
	n = e
	o = base.B2i32(q == 0)
	goto e
k:
	c = 1
	goto a
g:
	m.StepsLeft = b - 1
	C = Fn7077(m, u)
	a = m.M
	b = m.StepsLeft
	v = C
	goto h
}
func Fn7183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, c int32
	d = -1
	switch l0 - 1 {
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
b:
	c = l3
d:
	m.StepsLeft = a
	return c
e:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return -2
i:
	A = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if A == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	C = Fn7383(m, l3, l2, B)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	m.StepsLeft = a - 1
	H = Fn7213(m, E, l3, F, G)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto c
	}
	goto b
h:
	u = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	v = Fn7383(m, l3, l2, u)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = d
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	m.StepsLeft = a - 1
	y = Fn7213(m, x, l3, l1, 0)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	goto b
g:
	n = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	o = Fn7383(m, l3, l2, n)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		c = d
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	s = Fn7213(m, q, l3, l1, r)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+32))
	m.StepsLeft = a - 1
	g = Fn7383(m, l3, l2, f)
	b = m.M
	a = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto d
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	m.StepsLeft = a - 1
	k = Fn7213(m, i, l3, j, l1)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	goto c
a:
	m.StepsLeft = a
	return 0
j:
	m.StepsLeft = a
	return -1
}
func Fn7238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, i, h, n, o, p, j, q, r, s, d, t, k, u, g int32
	var l, v, e, w, x int32
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	c = Fn10596(m, f)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if i == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if h == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn10596(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	o = Fn7237(m, c, f, n, h)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = o
c:
	if l1 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return g
a:
	if c == 1 {
		goto f
	}
	m.StepsLeft = a - 1
	d = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto g
	}
h:
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(c+k))) = uint8(u)
	g = d
	goto c
b:
	m.StepsLeft = a
	return 0
f:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if l1 == 0 {
		s = *(*int32)(unsafe.Add(b, uint32(j<<2)+uint32(_consts[75])))
		m.StepsLeft = a
		return s
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(j)+uint32(_consts[128]))))
	r = *(*int32)(unsafe.Add(b, uint32(q<<2)+uint32(_consts[75])))
	m.StepsLeft = a
	return r
g:
	base.MemoryCopy(m, k, f, c)
	goto h
d:
	l = g + 16
	v = *(*int32)(unsafe.Add(b, uint32(g)+12))
	e = l
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(uint32(e) < uint32(l+v)) {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	x = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(x)
	e = e + 1
	goto i
}
func Fn7263(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, i, o, d, p, j, k, h, c, e, q, l, r, s, t, u int32
	var f, v, n int32
	g = 0
	if l0 == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		d = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	d = o
a:
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = 0
	if base.B2i32(18 < uint32(j))|base.B2i32(int32(1)<<(uint(j)%32)&262150 == k) == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
e:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = b
		return -1
	}
f:
	m.StepsLeft = b
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	c = Fn10596(m, h)
	a = m.M
	b = m.StepsLeft
	if 2 <= uint32(c) {
		goto g
	}
	if c == 0 {
		goto h
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[75])))
	f = u
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v&64 != 0 {
		goto i
	}
	n = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto e
g:
	m.StepsLeft = b - 1
	e = Fn4981(m, c, 1, 24)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if c != 0 {
		goto k
	}
l:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(r)
	f = e
	goto b
k:
	base.MemoryCopy(m, l, h, c)
	goto l
h:
	s = *(*int32)(unsafe.Add(a, _consts[123]))
	f = s
	goto b
i:
	n = 6
	goto j
}
func Fn7315(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, e, f, g, u, h, i, j, k, l, n, o, v, p, q int32
	var r, w, x, y, z, d, s, A int32
	t = m.G0
	c = t - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto d
	}
	if e == 0 {
		goto c
	}
	i = 7
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if base.B2i32(j == i)|base.B2i32(j == 1) != 0 {
		goto c
	}
	k = 9
	l = l0 + 48
	n = i
	o = 1
e:
	m.StepsLeft = a - 1
	Fn672(m, k, o, 0, n, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = p - 16
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(b, uint32(r)))
	d = z
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if s != 0 {
		d = s
		goto g
	}
	m.StepsLeft = a - 1
	Fn7586(m, d, l1, q)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	f = 1
	g = 0
	m.StepsLeft = a - 1
	Fn671(m, g, f)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u == 0 {
		h = 0
		k = f
		l = g
		n = h
		o = h
		goto e
	}
a:
	m.StepsLeft = a
	return
f:
	w = *(*int32)(unsafe.Add(b, uint32(p)+16))
	x = *(*int32)(unsafe.Add(b, uint32(w)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = x
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8623891, c)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7367(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, t, c, f, u, g, v, d, w, x, h, i, y, j, k, l int32
	var n, z, o, p, q, r, A, B, C, D, s, E, F, G int32
	e = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	f = 1
	u = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if u != f {
		goto d
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	h = 1
	m.StepsLeft = a - 1
	i = Fn689(m, d, h)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i != 0 {
		o = i
		goto c
	}
	j = 9
	k = d
	l = h
	n = 4
f:
	m.StepsLeft = a - 1
	Fn672(m, j, l, 0, n, k)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return
c:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = p - 16
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(b, uint32(r)))
	m.StepsLeft = a - 1
	s = Fn5404(m, D, o+16)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if s == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn7586(m, s, l1, q)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	g = 1
	m.StepsLeft = a - 1
	Fn671(m, g, g)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		j = f
		k = e
		l = e
		n = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	o = x
	goto c
g:
	A = *(*int32)(unsafe.Add(b, uint32(p)+16))
	B = *(*int32)(unsafe.Add(b, uint32(A)+4))
	*(*int32)(unsafe.Add(b, uint32(c))) = B
	m.StepsLeft = a - 1
	Fn4470(m, 0, 8623891, c)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7389(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, c, l, n, o, p, e, q, r, s, t, u, v, i, d int32
	var h, j, w, f, x, y, z, A, B, C int32
	_ = x
	g = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 20
	m.StepsLeft = b - 1
	n = Fn709(m, l, 8434864, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	e = Fn5401(m, p)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = i - 16
	h = 0
	if d == h {
		f = h
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		f = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	f = w
c:
	if f == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn6157(m, d)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	z = Fn6158(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(i-12))) = 0
	m.StepsLeft = b - 1
	Fn6185(m, d, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6183(m, d, e, d)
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
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn6548(m, 11, 1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	u = Fn5022(m, t)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = u
	goto g
}
func Fn7394(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, c, k, p, x, f, q, r, s, t, y, z, u, v, A int32
	var B, l, g, n, d, C, D, E, F, h, G, o, H, w, e int32
	_ = y
	i = 0
	if l2 == i {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = j - 16
	k = 0
	if c == k {
		f = k
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		f = k
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	f = x
c:
	if f == 0 {
		goto f
	}
	q = j - 12
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	m.StepsLeft = b - 1
	y = Fn6157(m, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	m.StepsLeft = b - 1
	A = Fn6158(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		l = t
		g = s
		n = v
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	l = t
	g = s
	n = v
d:
	d = j - 12
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b - 1
	Fn6185(m, c, l2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = n
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(E)+24)) = uint8(l)
	m.StepsLeft = b - 1
	Fn6183(m, c, l2, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 3
	if g == 0 {
		e = h
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		e = h
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+8))
	w = H + 1
	if w == 0 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	e = h
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	m.StepsLeft = b
	return
e:
	e = 2
	goto b
f:
	l = 1
	g = i
	n = i
	goto d
a:
	m.StepsLeft = b
	return
}
func Fn7438(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, q, e, g, f, h, r, d, s, i, t, u, v, j, k int32
	var w, x, y, z, A, l, B, n, C, o, D, E, F, G, H int32
	p = m.G0
	c = p - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2-16)))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 0
	if g == f {
		d = f
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		d = f
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	d = r
d:
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	i = l1 + 16
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+36))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	m.StepsLeft = b - 1
	m.T0[u].(func(*base.Module, int32, int32))(m, e, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	k = Fn5469(m, j, 8576377, 0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		goto e
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, _consts[124]))
	l = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if l == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	B = Fn6525(m, l, A)
	a = m.M
	b = m.StepsLeft
	n = B
h:
	if n == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	o = Fn5469(m, C, 8553823, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	E = Fn7336(m, o, i)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	x = Fn7336(m, k, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
	goto f
g:
	n = 0
	goto h
}
func Fn7495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, i, d, f, j, e, k, l int32
	g = m.G0
	b = g - 48
	m.G0 = b
	if l2 != 1 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if h != 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 4 {
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(f) <= 35 {
		goto c
	}
	e = 8465772
d:
	if uint32(l4) <= 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l3 + l4 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	m.StepsLeft = c - 1
	Fn6164(m, d, l2, l3, 8727594, b+16)
	a = m.M
	c = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto f
	}
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[129])))
	e = j
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	Fn6164(m, d, l2, l3, 8727693, b)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto b
	}
f:
	m.StepsLeft = c
	return
}
func Fn7496(m *base.Module, l0 int32) {
	a := m.M
	var f, c, b, g, h, d, i int32
	var e int64
	f = m.G0
	c = f - 16
	m.G0 = c
	b = 10328920
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = b
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 4096
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 96
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 3 <= uint32(h) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 3
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8388622
	} else {
	}
	d = 44
	base.MemoryFill(m, l0+d, int32(0), d)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 4096
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l0 + 4192
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 12
	}
	m.G0 = c + 16
	return
}
func Fn7525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, l, s, c, t, u, v, n, d, o, w, x, p, h, i, y int32
	var z, A, j, B, C, D, q, e, E, r, k, F, G, H, I, J int32
	var K, f int32
	_, _, _ = z, G, I
	g = 0
	if l0 == g {
		c = g
		goto e
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	if l == 0 {
		c = g
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(l)))
	c = s
e:
	if c == 0 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if u == 1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l1)))
	n = *(*int32)(unsafe.Add(b, uint32(v-16)))
	if n == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(b, uint32(n)))
	o = *(*int32)(unsafe.Add(b, uint32(d)+8))
	m.StepsLeft = a - 1
	w = Fn5025(m, o, 8396716)
	b = m.M
	a = m.StepsLeft
	if w != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	x = Fn5025(m, o, 8422268)
	b = m.M
	a = m.StepsLeft
	p = base.B2i32(x != 0)
i:
	if p == 0 {
		goto d
	}
	h = 0
	m.StepsLeft = a - 1
	i = Fn7520(m, c, 3665)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == d {
		f = h
		goto b
	}
	if i != 0 {
		goto j
	}
	if c == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if q == 0 {
		goto f
	}
	e = q
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = *(*int32)(unsafe.Add(b, uint32(e)+4))
	if E == 1 {
		goto l
	}
	r = *(*int32)(unsafe.Add(b, uint32(e)+24))
	if r != 0 {
		e = r
		goto k
	}
f:
	k = 0
m:
	if k == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	G = Fn7383(m, d, l0, c)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	I = Fn5432(m, k, d)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return f
c:
	f = -1
	goto b
g:
	m.StepsLeft = a - 1
	Fn6548(m, 11, 1)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a - 1
	Fn6547(m, 3, 8529998, 1)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
h:
	p = 1
	goto i
j:
	m.StepsLeft = a - 1
	z = Fn7383(m, d, l0, c)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	j = Fn5435(m, i, d)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		f = h
		goto b
	}
	C = *(*int32)(unsafe.Add(b, uint32(j)))
	if C != 0 {
		f = h
		goto b
	}
	m.StepsLeft = a - 1
	Fn6186(m, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
l:
	k = e
	goto m
n:
	m.StepsLeft = a - 1
	Fn6547(m, 3, 8417984, 1)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, c, p, q, r, j, g, s, t, k, u, h, l, n, o, e int32
	var f, d, v, w, x int32
	_ = s
	i = 0
	m.StepsLeft = a - 1
	c = Fn5448(m, l1, l2, i)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 0
b:
	m.StepsLeft = a
	return c
a:
	m.StepsLeft = a
	return 0
c:
	q = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = q
	r = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if r != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l1)+48))
	if j != 0 {
		goto e
	}
	n = i
f:
	o = l1 + 44
	e = n
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(b, uint32(o)))
	if f == 0 {
		goto b
	}
	m.StepsLeft = a - 1
	d = Fn5448(m, f, l2, 0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn5395(m, c)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
e:
	g = j
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	s = Fn6524(m, l0, c, g)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	if k != 0 {
		g = k
		goto i
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)+44))
	h = u
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(h)+24))
	if l != 0 {
		h = l
		goto j
	}
	n = h
	goto f
h:
	if e == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = d
l:
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = c
	w = *(*int32)(unsafe.Add(b, uint32(f)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = w
	o = f + 24
	e = d
	goto g
k:
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = d
	goto l
}
func Fn7683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, e, w, x, f, g, n, y, h, z, o, p, q, A, i int32
	var r, B, C, s, D, d, E, F, j, G, H, k, t, I, J, u int32
	var K, L, N, O, l int32
	var P int64
	v = m.G0
	c = v - 48
	m.G0 = c
	if l2 != 0 {
		goto f
	}
g:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g == f {
		i = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y == 1 {
		q = n
		goto c
	}
	m.StepsLeft = b - 1
	h = Fn3189(m, g)
	a = m.M
	b = m.StepsLeft
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch z - 1 {
	case 0:
		q = h
		goto c
	case 1:
		goto h
	default:
		i = f
	}
b:
	r = i
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn4472(m, 8515454, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	m.G0 = c + 48
	m.StepsLeft = b
	return 0
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s)+6)))
	if D&4 == 0 {
		k = s
		goto e
	}
	m.StepsLeft = b - 1
	d = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, d, F, int32(156))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if G&64 != 0 {
		k = d
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	k = d
e:
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = 0
	m.StepsLeft = b - 1
	Fn3205(m, k, I, J, c+32, t, l0, u, u)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if N == 0 {
		l = t
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	l = O
	goto d
f:
	e = 0
	m.StepsLeft = b - 1
	w = Fn769(m, l2, e, 2, e, c+12, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto j
	}
	goto g
a:
	m.StepsLeft = b
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(q)+8))
	i = A + 16
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o != 0 {
		goto k
	}
	p = 8496529
l:
	r = p
	goto i
k:
	p = o + 16
	goto l
}
func Fn7715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var g, y, i, j, k, a, d, h, e, f, z, A, l, B, n, C int32
	var o, D, p, q, r, s, t, u, v, w, x int32
	g = 0
	y = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[130])))
	if y == g {
		i = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		j = 0
		if j < i {
			k = i
		} else {
			k = j
		}
		a = l0 + 6200
		d = -1
		h = 1
		e = g
		f = g
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			if e == k {
				x = d
				break
			}
			z = *(*int32)(unsafe.Add(b, uint32(a-3112)))
			if z == 0 {
				A = *(*int32)(unsafe.Add(b, uint32(a-5160)))
				l = A - l2
				B = *(*int32)(unsafe.Add(b, uint32(a-6184)))
				n = B - l1
				C = *(*int32)(unsafe.Add(b, uint32(a-4136)))
				o = C - l3
				D = *(*int32)(unsafe.Add(b, uint32(a)))
				p = D - l4
				q = l*l + n*n + o*o + p*p
				r = h | base.B2i32(q < f)
				if r != 0 {
					s = q
				} else {
					s = f
				}
				if r != 0 {
					t = e
				} else {
					t = d
				}
				u = t
				v = 0
				w = s
			} else {
				u = d
				v = h
				w = f
			}
			a = a + 4
			d = u
			h = v
			e = e + 1
			f = w
			continue
			break
		}
	} else {
		x = l2<<8 + l1<<16 + l3 + l4<<24
	}
	m.StepsLeft = c
	return x
}
func Fn7801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, d, i, j, k, f, c, l, s, n, o, g, p, q, h, r int32
	e = l4
	d = l5
	i = l6
	j = l7
	k = l8
	f = 0
	if base.B2i32(l0 == f)|base.B2i32(l1 == f) == f {
		goto a
	}
b:
	m.StepsLeft = b
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(l1)+27)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(l1)+26)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	c = 255
	l = d & c
	m.StepsLeft = b - 1
	Fn7897(m, l0, l2, l3, e&c, l, i&c, j&c, k&c)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if l == 3 {
		goto d
	}
	n = d & 2
	o = n | 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(o)
	if d&4 == 0 {
		p = o
		goto e
	}
	g = n + 2
f:
	*(*uint8)(unsafe.Add(a, uint32(l1)+29)) = uint8(g)
	p = g
e:
	q = p * e
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(q)
	h = q & 255
	if 8 <= uint32(h) {
		goto g
	}
	r = int32(uint32(h*l2+7) >> 3)
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = r
	goto b
c:
	m.StepsLeft = b
	return
d:
	g = 1
	goto f
g:
	r = int32(uint32(h)>>3) * l2
	goto h
}
func Fn7842(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, e, l, f, c, n, o, p, q, d, r, s, t, u, v, g int32
	var h, w, i, x, y, j, z, A int32
	_, _ = s, z
	k = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+804))
	if e != 0 {
		goto d
	}
e:
	if uint32(l1) <= uint32(k) {
		goto f
	}
g:
	m.StepsLeft = b - 1
	s = Fn7840(m, l0, l1, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn7795(m, l0, 8434039)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	Fn7779(m, l0, e)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+804)) = 0
		goto e
	}
a:
	m.StepsLeft = b
	return 0
b:
	j = 0
	m.StepsLeft = b - 1
	z = Fn7840(m, l0, j, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return 1
h:
	m.StepsLeft = b - 1
	Fn7833(m, l0, d, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	h = 768
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if w&32 != 0 {
		goto i
	}
	i = base.B2i32(g&2048 == 0)
j:
	if i == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	m.StepsLeft = b - 1
	y = Fn2088(m, x, d, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = y
c:
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+808)) = l1
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+800)) = uint8(f)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*uint8)(unsafe.Add(a, uint32(l0)+799)) = uint8(c)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*uint8)(unsafe.Add(a, uint32(l0)+812)) = uint8(n)
	o = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+798)) = uint8(o)
	p = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l0)+797)) = uint8(p)
	q = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0)+796)) = uint8(q)
	if l1 == f {
		goto k
	}
	m.StepsLeft = b - 1
	d = Fn7784(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+804)) = d
	if d != 0 {
		goto h
	}
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+804)) = 0
	goto b
i:
	i = base.B2i32(g&h != h)
	goto j
}
func Fn7846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var e, j, c, d, k, z, A, B, l, n, C, D, E, o, p, F int32
	var G, H, q, r, I, J, K, g, s, t, u, v, w, x, f, h int32
	var L, N, O, i, y int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto a
	}
	j = e & 3
	if 4 <= uint32(e) {
		goto b
	}
	v = l1
	w = l2
c:
	x = j
	f = v
	h = w
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	O = L + N
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(O)
	i = 1
	y = x - i
	if y != 0 {
		x = y
		f = f + i
		h = h + i
		goto d
	}
a:
	m.StepsLeft = b
	return
b:
	c = l1
	d = l2
	k = e & -4
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	B = z + A
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
	l = 1
	n = c + l
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d+l))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = C + D
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(E)
	o = 2
	p = c + o
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+o))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	H = F + G
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(H)
	q = 3
	r = c + q
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+q))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	K = I + J
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(K)
	g = 4
	s = d + g
	t = c + g
	u = k - g
	if u != 0 {
		c = t
		d = s
		k = u
		goto e
	}
	if j == 0 {
		goto a
	}
	v = t
	w = s
	goto c
}
func Fn8024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, o, p, d, c, e, f, g, h, i, b, j, q, r, s int32
	var t, u, k int32
	if 2 <= uint32(l1-15) {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e = 31
	f = base.I32_div_u_s(int32(uint32(c)>>2)&e*255, e)
	if l2 != 0 {
		goto c
	}
	i = f << 16
d:
	b = 31
	j = 255
	q = base.I32_div_u_s(int32(uint32(d|c<<8)>>5)&b*j, b)
	r = base.I32_div_u_s(d&b*j, b)
	return i + q<<8 + r
a:
	return k
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	k = s | (t<<8 | u<<16)
	goto a
b:
	if l1 == 24 {
		goto e
	}
	if l1 != 32 {
		k = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	return l | ((n^-1)&254<<23 | o<<16 | p<<8)
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	g = 0
	if g <= base.I32_extend8_s(c) {
		goto f
	}
	h = g
g:
	i = f<<16 + h
	goto d
f:
	h = 2130706432
	goto g
}
func Fn8121(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, E, u, F, v, d, c, G, i, e, H, w, x, j, k int32
	var y, z, I, J, A, f, B, g, C, K, l, L, N, O, n, D int32
	var P, o, p, q, r, s, Q int32
	h = 0
	t = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != t {
		goto d
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[131]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto e
	}
	n = c
f:
	D = 1
	if n == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = D
	p = 3
	q = d
	r = P + 16
	s = 0
b:
	m.StepsLeft = b - 1
	Fn672(m, p, o, r, s, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
	m.StepsLeft = b
	return
d:
	u = 1
	m.StepsLeft = b - 1
	Fn671(m, u, u)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		v = 0
		o = v
		p = t
		q = h
		r = h
		s = v
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		l = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == c {
		l = i
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if H&1 != 0 {
		goto i
	}
	A = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(f == c)
	if f == c {
		g = B
		goto a
	}
	if f != 0 {
		A = f
		goto j
	}
	g = B
a:
	C = g
k:
	if C == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	l = K
c:
	L = *(*int32)(unsafe.Add(a, uint32(l-40)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	m.StepsLeft = b
	return
l:
	O = *(*int32)(unsafe.Add(a, _consts[131]))
	n = O
	goto f
i:
	w = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if w == 0 {
		goto m
	}
	x = w + 1
	j = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = x - 1
	y = 0
	z = base.B2i32(k != y)
	if k == y {
		g = z
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+288))
	J = *(*int32)(unsafe.Add(a, uint32(I+j)))
	if J != c {
		x = k
		j = j + 4
		goto n
	}
	g = z
	goto a
m:
	C = 0
	goto k
g:
	o = D
	p = 9
	q = d
	r = h
	s = 18
	goto b
}
func Fn8141(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, E, u, F, v, d, c, G, i, e, H, w, x, j, k int32
	var y, z, I, J, A, f, B, g, C, K, l, L, N, O, n, D int32
	var P, o, p, q, r, s, Q int32
	h = 0
	t = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != t {
		goto d
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[131]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto e
	}
	n = c
f:
	D = 1
	if n == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = D
	p = 3
	q = d
	r = P + 16
	s = 0
b:
	m.StepsLeft = b - 1
	Fn672(m, p, o, r, s, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
	m.StepsLeft = b
	return
d:
	u = 1
	m.StepsLeft = b - 1
	Fn671(m, u, u)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		v = 0
		o = v
		p = t
		q = h
		r = h
		s = v
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		l = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == c {
		l = i
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if H&1 != 0 {
		goto i
	}
	A = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(f == c)
	if f == c {
		g = B
		goto a
	}
	if f != 0 {
		A = f
		goto j
	}
	g = B
a:
	C = g
k:
	if C == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	l = K
c:
	L = *(*int32)(unsafe.Add(a, uint32(l-40)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	m.StepsLeft = b
	return
l:
	O = *(*int32)(unsafe.Add(a, _consts[131]))
	n = O
	goto f
i:
	w = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if w == 0 {
		goto m
	}
	x = w + 1
	j = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = x - 1
	y = 0
	z = base.B2i32(k != y)
	if k == y {
		g = z
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+288))
	J = *(*int32)(unsafe.Add(a, uint32(I+j)))
	if J != c {
		x = k
		j = j + 4
		goto n
	}
	g = z
	goto a
m:
	C = 0
	goto k
g:
	o = D
	p = 9
	q = d
	r = h
	s = 18
	goto b
}
func Fn8142(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, E, u, F, v, d, c, G, i, e, H, w, x, j, k int32
	var y, z, I, J, A, f, B, g, C, K, l, L, N, O, n, D int32
	var P, o, p, q, r, s, Q int32
	h = 0
	t = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != t {
		goto d
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[131]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto e
	}
	n = c
f:
	D = 1
	if n == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = D
	p = 3
	q = d
	r = P + 16
	s = 0
b:
	m.StepsLeft = b - 1
	Fn672(m, p, o, r, s, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
	m.StepsLeft = b
	return
d:
	u = 1
	m.StepsLeft = b - 1
	Fn671(m, u, u)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		v = 0
		o = v
		p = t
		q = h
		r = h
		s = v
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		l = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == c {
		l = i
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if H&1 != 0 {
		goto i
	}
	A = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(f == c)
	if f == c {
		g = B
		goto a
	}
	if f != 0 {
		A = f
		goto j
	}
	g = B
a:
	C = g
k:
	if C == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	l = K
c:
	L = *(*int32)(unsafe.Add(a, uint32(l-40)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	m.StepsLeft = b
	return
l:
	O = *(*int32)(unsafe.Add(a, _consts[131]))
	n = O
	goto f
i:
	w = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if w == 0 {
		goto m
	}
	x = w + 1
	j = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = x - 1
	y = 0
	z = base.B2i32(k != y)
	if k == y {
		g = z
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+288))
	J = *(*int32)(unsafe.Add(a, uint32(I+j)))
	if J != c {
		x = k
		j = j + 4
		goto n
	}
	g = z
	goto a
m:
	C = 0
	goto k
g:
	o = D
	p = 9
	q = d
	r = h
	s = 18
	goto b
}
func Fn8151(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, d, i, j, k, l, n, o, p, b, e, q, r, g int32
	var f int64
	h = m.G0
	d = h - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	j = Fn709(m, 1, 8633190, d)
	a = m.M
	c = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != -1 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = *(*int32)(unsafe.Add(a, uint32(n-40)))
	p = m.G0
	b = p - 48
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	e = -1082130432
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1082130432
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	m.StepsLeft = c - 1
	q = Fn8034(m, o, b, float32(1), float32(127))
	a = m.M
	c = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = b + 48
	if q == 1 {
		goto d
	}
	g = 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto c
d:
	g = 3
	goto e
}
func Fn8169(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, t, E, u, F, v, d, c, G, i, e, H, w, x, j, k int32
	var y, z, I, J, A, f, B, g, C, K, l, L, N, O, n, D int32
	var P, o, p, q, r, s, Q int32
	h = 0
	t = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != t {
		goto d
	}
	d = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[131]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto e
	}
	n = c
f:
	D = 1
	if n == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = D
	p = 3
	q = d
	r = P + 16
	s = 0
b:
	m.StepsLeft = b - 1
	Fn672(m, p, o, r, s, q)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
	m.StepsLeft = b
	return
d:
	u = 1
	m.StepsLeft = b - 1
	Fn671(m, u, u)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		v = 0
		o = v
		p = t
		q = h
		r = h
		s = v
		goto b
	}
h:
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		l = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == c {
		l = i
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if H&1 != 0 {
		goto i
	}
	A = e
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(f == c)
	if f == c {
		g = B
		goto a
	}
	if f != 0 {
		A = f
		goto j
	}
	g = B
a:
	C = g
k:
	if C == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	l = K
c:
	L = *(*int32)(unsafe.Add(a, uint32(l-40)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	m.StepsLeft = b
	return
l:
	O = *(*int32)(unsafe.Add(a, _consts[131]))
	n = O
	goto f
i:
	w = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if w == 0 {
		goto m
	}
	x = w + 1
	j = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = x - 1
	y = 0
	z = base.B2i32(k != y)
	if k == y {
		g = z
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+288))
	J = *(*int32)(unsafe.Add(a, uint32(I+j)))
	if J != c {
		x = k
		j = j + 4
		goto n
	}
	g = z
	goto a
m:
	C = 0
	goto k
g:
	o = D
	p = 9
	q = d
	r = h
	s = 18
	goto b
}
func Fn8179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	b := m.M
	var i, o, A, U, B, e, C, D, p, j, q, k, r, E, V, W int32
	var F, X, f, G, H, Y, Z, aa, I, s, J, ab, ac, ad, ae, t int32
	var u, c, d, K, g, L, N, v, l, w, n, x, O, af, ag, P int32
	var ah, h, Q, R, ai, aj, ak, S, y, T, al, am, z int32
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	if i != 0 {
		goto b
	}
	t = l1
c:
	u = l1 + l2
	c = u - t
	d = t
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = d + 16
	if uint32(K) <= uint32(u) {
		goto e
	}
	if uint32(u) <= uint32(d) {
		goto f
	}
	if c == 0 {
		z = c
		goto a
	}
	base.MemoryCopy(m, l0 - -64, d, c)
	z = c
a:
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(z)
f:
	m.StepsLeft = a
	return
b:
	o = l0 - -64
	A = o + i
	if uint32(l2+i) <= 15 {
		goto g
	}
	B = 16 - i
	if B != 0 {
		goto h
	}
i:
	e = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 16 {
		goto k
	}
	s = l0 + e
	J = int32(*(*uint8)(unsafe.Add(b, uint32(o+e))))
	*(*uint8)(unsafe.Add(b, uint32(s+16))) = uint8(J)
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	ac = J ^ ab
	*(*uint8)(unsafe.Add(b, uint32(s+32))) = uint8(ac)
	e = e + 1
	goto j
g:
	if l2 != 0 {
		goto l
	}
m:
	U = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	z = U + l2
	goto a
l:
	base.MemoryCopy(m, A, l1, l2)
	goto m
h:
	base.MemoryCopy(m, A, l1, B)
	goto i
n:
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
	ae = 0
	*(*uint8)(unsafe.Add(b, uint32(l0)+80)) = uint8(ae)
	t = l1 - ad + 16
	goto c
k:
	C = 0
	p = C
	q = C
	D = p
	j = q
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(j&255) <= 17 {
		goto p
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+63)))
	f = 0
	G = X
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f != 16 {
		goto r
	}
	goto n
p:
	k = 0
	r = D
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 48 {
		p = r + j
		q = j + 1
		D = p
		j = q
		goto o
	}
	E = l0 + k
	V = int32(*(*uint8)(unsafe.Add(b, uint32(r&255)+uint32(_consts[133]))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	F = V ^ W
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(F)
	k = k + 1
	r = F
	goto s
r:
	H = f + (l0 + 48)
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(o+f))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z^G&255)+uint32(_consts[133]))))
	I = Y ^ aa
	*(*uint8)(unsafe.Add(b, uint32(H))) = uint8(I)
	f = f + 1
	G = I
	goto q
e:
	g = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g == 16 {
		goto u
	}
	y = l0 + g
	T = int32(*(*uint8)(unsafe.Add(b, uint32(d+g))))
	*(*uint8)(unsafe.Add(b, uint32(y+16))) = uint8(T)
	al = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	am = T ^ al
	*(*uint8)(unsafe.Add(b, uint32(y+32))) = uint8(am)
	g = g + 1
	goto t
v:
	c = c - 16
	d = K
	goto d
u:
	L = 0
	v = L
	w = L
	N = v
	l = w
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(l&255) <= 17 {
		goto x
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+63)))
	h = 0
	Q = ah
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h != 16 {
		goto z
	}
	goto v
x:
	n = 0
	x = N
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 48 {
		v = x + l
		w = l + 1
		N = v
		l = w
		goto w
	}
	O = l0 + n
	af = int32(*(*uint8)(unsafe.Add(b, uint32(x&255)+uint32(_consts[133]))))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	P = af ^ ag
	*(*uint8)(unsafe.Add(b, uint32(O))) = uint8(P)
	n = n + 1
	x = P
	goto A
z:
	R = h + (l0 + 48)
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(d+h))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj^Q&255)+uint32(_consts[133]))))
	S = ai ^ ak
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(S)
	h = h + 1
	Q = S
	goto y
}
func Fn8205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aB, aC, c, d, f, g, u, h, l, T, i, n, v, aD, w, x int32
	var U, V, y, W, X, Y, z, o, Z, aa, A, p, ab, ac, ad, B int32
	var C, D, E, ae, af, ag, aE, ah, e, ai, j, q, F, aF, G, H int32
	var aj, ak, I, al, am, an, J, r, ao, ap, K, s, aq, ar, as, L int32
	var N, O, P, at, au, av, aG, Q, R, k, S, aw, t, aH, ax, ay int32
	var az, aA int32
	aB = *(*int32)(unsafe.Add(b, uint32(l0)+208))
	if aB != 0 {
		aA = 1
	} else {
		aC = *(*int32)(unsafe.Add(b, uint32(l0)+200))
		c = int32(uint32(aC) >> 3)
		d = l1
		f = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if uint32(l2) <= uint32(f) {
				aA = 0
				break
			}
			g = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			u = l2 - f
			if g|base.B2i32(uint32(u) < uint32(c)) == 0 {
				h = d
				l = 0 - f
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if uint32(c) <= uint32(l2+l) {
						T = int32(uint32(c) >> 3)
						i = l0
						n = h
						v = T - 1
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							if 0 <= v {
								aD = *(*int32)(unsafe.Add(b, uint32(i)))
								w = *(*int32)(unsafe.Add(b, uint32(n)))
								x = 1
								U = 572662306
								V = 3
								y = (int32(uint32(w)>>(uint(x)%32))^w)&U*V ^ w
								W = 2
								X = 202116108
								Y = 5
								z = (int32(uint32(y)>>(uint(W)%32))^y)&X*Y ^ y
								o = 4
								Z = 15728880
								aa = 17
								A = (int32(uint32(z)>>(uint(o)%32))^z)&Z*aa ^ z
								p = 8
								ab = 65280
								ac = 257
								ad = (int32(uint32(A)>>(uint(p)%32))^A)&ab*ac ^ A
								B = *(*int32)(unsafe.Add(b, uint32(n+o)))
								C = (int32(uint32(B)>>(uint(x)%32))^B)&U*V ^ B
								D = (int32(uint32(C)>>(uint(W)%32))^C)&X*Y ^ C
								E = (int32(uint32(D)>>(uint(o)%32))^D)&Z*aa ^ D
								ae = (int32(uint32(E)>>(uint(p)%32))^E)&ab*ac ^ E
								af = 16
								*(*int32)(unsafe.Add(b, uint32(i))) = aD ^ (ad&65535 | ae<<(uint(af)%32))
								ag = i + o
								aE = *(*int32)(unsafe.Add(b, uint32(ag)))
								*(*int32)(unsafe.Add(b, uint32(ag))) = aE ^ (ae&-65536 | int32(uint32(ad)>>(uint(af)%32)))
								i = i + p
								n = n + p
								v = v - x
								continue
							}
							break
							break
						}
						m.StepsLeft = a - 1
						Fn8200(m, l0, T, h+c&-8, 0, c&7)
						b = m.M
						a = m.StepsLeft
						m.StepsLeft = a - 1
						Fn8204(m, l0)
						b = m.M
						a = m.StepsLeft
						h = h + c
						l = l - c
						continue
					}
					break
					break
				}
				d = h
				f = 0 - l
				continue
			}
			ah = c - g
			if uint32(u) < uint32(ah) {
				e = u
			} else {
				e = ah
			}
			if g == 0 {
				ai = int32(uint32(e) >> 3)
				j = l0
				q = d
				F = ai - 1
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if 0 <= F {
						aF = *(*int32)(unsafe.Add(b, uint32(j)))
						G = *(*int32)(unsafe.Add(b, uint32(q)))
						H = 1
						aj = 572662306
						ak = 3
						I = (int32(uint32(G)>>(uint(H)%32))^G)&aj*ak ^ G
						al = 2
						am = 202116108
						an = 5
						J = (int32(uint32(I)>>(uint(al)%32))^I)&am*an ^ I
						r = 4
						ao = 15728880
						ap = 17
						K = (int32(uint32(J)>>(uint(r)%32))^J)&ao*ap ^ J
						s = 8
						aq = 65280
						ar = 257
						as = (int32(uint32(K)>>(uint(s)%32))^K)&aq*ar ^ K
						L = *(*int32)(unsafe.Add(b, uint32(q+r)))
						N = (int32(uint32(L)>>(uint(H)%32))^L)&aj*ak ^ L
						O = (int32(uint32(N)>>(uint(al)%32))^N)&am*an ^ N
						P = (int32(uint32(O)>>(uint(r)%32))^O)&ao*ap ^ O
						at = (int32(uint32(P)>>(uint(s)%32))^P)&aq*ar ^ P
						au = 16
						*(*int32)(unsafe.Add(b, uint32(j))) = aF ^ (as&65535 | at<<(uint(au)%32))
						av = j + r
						aG = *(*int32)(unsafe.Add(b, uint32(av)))
						*(*int32)(unsafe.Add(b, uint32(av))) = aG ^ (at&-65536 | int32(uint32(as)>>(uint(au)%32)))
						j = j + s
						q = q + s
						F = F - H
						continue
					}
					break
					break
				}
				m.StepsLeft = a - 1
				Fn8200(m, l0, ai, d+e&-8, 0, e&7)
				b = m.M
				a = m.StepsLeft
			} else {
				Q = d
				R = int32(uint32(g) >> 3)
				k = e
				S = g & 7
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if k == 0 {
						break
					}
					aw = 8 - S
					if uint32(aw) < uint32(k) {
						t = aw
					} else {
						t = k
					}
					m.StepsLeft = a - 1
					Fn8200(m, l0, R, Q, S, t)
					b = m.M
					a = m.StepsLeft
					Q = Q + t
					R = R + 1
					k = k - t
					S = 0
					continue
					break
				}
			}
			aH = *(*int32)(unsafe.Add(b, uint32(l0)+204))
			ax = aH + e
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = ax
			ay = d + e
			az = f + e
			if c != ax {
				d = ay
				f = az
				continue
			}
			m.StepsLeft = a - 1
			Fn8204(m, l0)
			b = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(b, uint32(l0)+204)) = 0
			d = ay
			f = az
			continue
			break
		}
	}
	m.StepsLeft = a
	return aA
}
func Fn8257(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, t, u, f, d, j, l, n, o, v, k, p, q, r, e int32
	var g, h, w, x, y, z, A int32
	var i, B, C, D, E, F int64
	s = m.G0
	c = s - 32
	m.G0 = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if t != 0 {
		u = m.G0
		f = u - 32
		m.G0 = f
		d = -32
		j = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if d != 0 {
				l = 32
				n = *(*int32)(unsafe.Add(a, uint32(l1+73+d+l)))
				*(*int32)(unsafe.Add(a, uint32(d+f+l))) = n
				o = l1 + d - -64
				v = *(*int32)(unsafe.Add(a, uint32(o)))
				k = v + j
				p = n + k
				*(*int32)(unsafe.Add(a, uint32(o))) = p
				if k != 0 {
					q = 0
				} else {
					q = j
				}
				if uint32(p) < uint32(k) {
					r = 1
				} else {
					r = q
				}
				d = d + 4
				j = r
				continue
			}
			break
			break
		}
		m.StepsLeft = b - 1
		Fn8256(m, l1, f)
		a = m.M
		b = m.StepsLeft
		m.G0 = f + 32
	} else {
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	m.StepsLeft = b - 1
	Fn8256(m, l1, c)
	a = m.M
	b = m.StepsLeft
	C = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = F
	m.StepsLeft = b - 1
	Fn8256(m, l1, c)
	a = m.M
	b = m.StepsLeft
	e = 0
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if e != 32 {
			g = l0 + e
			h = l1 + e
			w = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(w)
			x = *(*int32)(unsafe.Add(a, uint32(h)))
			y = int32(uint32(x) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(y)
			z = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
			*(*uint8)(unsafe.Add(a, uint32(g+2))) = uint8(z)
			A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
			*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(A)
			e = e + 4
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(112))
	m.G0 = c + 32
	m.StepsLeft = b
	return
}
func Fn8315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, q, r, h, s, t, e, i, j, k, c, u, v, l, w, f int32
	var d, x, y, n, o, p, z int32
	var B, A int64
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	q = l5 + g<<3
	r = l2 - g
	if uint32(l4) < uint32(r) {
		f = l3
		d = l4
		x = q
		y = g
	} else {
		h = l3
		s = l4
		t = q
		e = r
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = h
			j = t
			k = e
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if k != 0 {
					m.StepsLeft = a - 1
					Fn8322(m, l0, i, j)
					b = m.M
					a = m.StepsLeft
					i = i - -64
					j = j + 8
					k = k - 1
					continue
				}
				break
				break
			}
			c = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if c != 64 {
					u = l0 + c
					B = *(*int64)(unsafe.Add(b, uint32(l5+l6+c)))
					A = *(*int64)(unsafe.Add(b, uint32(u)))
					*(*int64)(unsafe.Add(b, uint32(u))) = (B ^ int64(uint64(A)>>47) ^ A) * 2654435761
					c = c + 8
					continue
				}
				break
				break
			}
			v = h + e<<6
			l = s - e
			if uint32(l2) <= uint32(l) {
				h = v
				s = l
				t = l5
				e = l2
				continue
			}
			break
			break
		}
		w = 0
		*(*int32)(unsafe.Add(b, uint32(l1))) = w
		f = v
		d = l
		x = l5
		y = w
	}
	if d != 0 {
		n = f
		o = x
		p = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if p != 0 {
				m.StepsLeft = a - 1
				Fn8322(m, l0, n, o)
				b = m.M
				a = m.StepsLeft
				n = n - -64
				o = o + 8
				p = p - 1
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(b, uint32(l1))) = d + y
		z = f + d<<6
	} else {
		z = f
	}
	m.StepsLeft = a
	return z
}
func Fn8389(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, i, c, n, j, d, e, f, g, o, p, q, r, k, h, s int32
	var t, u, v, w int32
	l = m.G0
	i = 2096
	c = l - i
	m.G0 = c
	n = *(*int32)(unsafe.Add(b, _consts[134]))
	j = *(*int32)(unsafe.Add(b, _consts[135]))
	d = c + 48
	e = n * 24
	f = j
	g = j + 20
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e != 0 {
		goto c
	}
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(s)
	m.StepsLeft = a - 1
	Fn1393(m)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = 8594288
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 8408561
	m.StepsLeft = a - 1
	Fn1396(m, 2, c+16)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 8449516
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = c + 48
	m.StepsLeft = a - 1
	Fn1396(m, 2, c)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn1395(m)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 2096
	m.StepsLeft = a
	return
c:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f)+8)))
	if o != 0 {
		goto d
	}
	k = d
e:
	h = 24
	d = k
	e = e - h
	f = f + h
	g = g + h
	goto b
d:
	p = *(*int32)(unsafe.Add(b, uint32(g)))
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = p + 16
	m.StepsLeft = a - 1
	q = Fn878(m, d, c+i-d, 8720422, c+32)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r == 0 {
		k = q + d
		goto e
	}
a:
	m.StepsLeft = a
	return
}
func Fn8453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var j, k, q, l, n, d, c, b, r, s, t, u, g, o, p, v int32
	var f, h, i, w int32
	j = l2 + l3<<2
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = q & -4
	n = k + l
	d = 0
	for {
		e--
		if e < 0 {
			e = base.StepsOut(m, e)
		}
		c = k + d
		b = l2 + d
		if base.B2i32(uint32(n) <= uint32(c))|base.B2i32(uint32(j) <= uint32(b)) == 0 {
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
			*(*int32)(unsafe.Add(a, uint32(b))) = r | (s<<16 | t<<24 | u<<8)
			d = d + 4
			continue
		}
		break
		break
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != l {
		f = c
		h = b
		i = g
	} else {
		o = 0
		if base.B2i32(g&3 == o)|base.B2i32(uint32(j) <= uint32(b)) == o {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			p = *(*int32)(unsafe.Add(a, uint32(l1)))
			v = *(*int32)(unsafe.Add(a, uint32(l0)))
			f = p + v
			h = b + 4
			i = p
		} else {
			f = n
			h = b
			i = g
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w - f + i
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.StepsLeft = e
	return (h - l2) >> 2
}
func Fn8472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, f, c, n, i, g, o, j, k, d, e, p, l, q, r, s int32
	var t int32
	h = l3 - (l0 + l1)
	if uint32(l2) < uint32(h) {
		goto a
	}
	f = h
b:
	if 2 <= uint32(f) {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(b, _consts[123]))
	m.StepsLeft = a
	return n
e:
	i = c + f&-2
	if uint32(l3) < uint32(i) {
		goto f
	}
	g = i
g:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g-1))))
	if o&252 == 216 {
		goto h
	}
	j = 0
i:
	k = g + j
	d = k - c
	if 2 <= uint32(d) {
		goto j
	}
	if c == k {
		goto k
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	t = *(*int32)(unsafe.Add(b, uint32(s<<2)+uint32(_consts[75])))
	m.StepsLeft = a
	return t
a:
	f = l2
	goto b
c:
	c = l0 + l1&-2
	if 1 < l3-c {
		goto e
	}
	goto d
f:
	g = l3
	goto g
h:
	j = -2
	goto i
j:
	m.StepsLeft = a - 1
	e = Fn4981(m, d, 1, 24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto m
	}
n:
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(d+l))) = uint8(q)
	m.StepsLeft = a
	return e
l:
	m.StepsLeft = a
	return 0
m:
	base.MemoryCopy(m, l, c, d)
	goto n
k:
	r = *(*int32)(unsafe.Add(b, _consts[123]))
	m.StepsLeft = a
	return r
}
func Fn8473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, f, c, n, j, g, k, o, h, d, e, p, l, q, r, s int32
	var t int32
	i = l3 - (l0 + l1)
	if uint32(l2) < uint32(i) {
		goto a
	}
	f = i
b:
	if 2 <= uint32(f) {
		goto c
	}
d:
	n = *(*int32)(unsafe.Add(b, _consts[123]))
	m.StepsLeft = a
	return n
e:
	j = c + f&-2
	if uint32(l3) < uint32(j) {
		goto f
	}
	g = j
g:
	k = g - 2
	o = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if o&252 == 216 {
		goto h
	}
	h = g
i:
	d = h - c
	if 2 <= uint32(d) {
		goto j
	}
	if c == h {
		goto k
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	t = *(*int32)(unsafe.Add(b, uint32(s<<2)+uint32(_consts[75])))
	m.StepsLeft = a
	return t
a:
	f = l2
	goto b
c:
	c = l0 + l1&-2
	if 1 < l3-c {
		goto e
	}
	goto d
f:
	g = l3
	goto g
h:
	h = k
	goto i
j:
	m.StepsLeft = a - 1
	e = Fn4981(m, d, 1, 24)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto m
	}
n:
	q = 0
	*(*uint8)(unsafe.Add(b, uint32(d+l))) = uint8(q)
	m.StepsLeft = a
	return e
l:
	m.StepsLeft = a
	return 0
m:
	base.MemoryCopy(m, l, c, d)
	goto n
k:
	r = *(*int32)(unsafe.Add(b, _consts[123]))
	m.StepsLeft = a
	return r
}
func Fn8602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var d, f, e, a, g, j, h, k, i int32
	d = l0
	f = int32(*(*uint16)(unsafe.Add(c, uint32(l2))))
	e = d & 64512
	a = l1
	g = base.B2i32(f == 0)
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto b
	}
	if e != 56320 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	m.StepsLeft = b
	return a + 4
b:
	if e == 56320 {
		h = 1023
		*(*int32)(unsafe.Add(c, uint32(l1))) = d&h | f&h<<10 + 65536
		k = 0
		*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(k)
		m.StepsLeft = b
		return l1 + 4
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	j = 0
	*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(j)
	a = a + 4
	g = 1
	goto a
d:
	i = a + 4
	if base.B2i32(d == 38)|base.B2i32(94 < uint32((d-32)&65535)) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = d
	m.StepsLeft = b
	return i
c:
	if e != 55296 {
		goto d
	}
	*(*uint16)(unsafe.Add(c, uint32(l2))) = uint16(d)
	m.StepsLeft = b
	return a
e:
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	m.StepsLeft = b
	return i
}
func Fn8672(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, i, c, j, k, l, n, o, d, p, g, f, q, r, s, h int32
	var t int32
	var u int64
	_ = l
	e = 0
	i = m.G0
	c = i - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[136])) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8707933
	j = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	u = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	k = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	l = Fn3139(m, k, e, e)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[139]))
	m.StepsLeft = b - 1
	d = Fn3145(m, o, -1)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	g = 0
d:
	m.StepsLeft = b - 1
	f = Fn8671(m, c+8, l1, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if r&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[140])) = f
	if f != 0 {
		goto e
	}
f:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	g = d + 16
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[136])) = f
	goto f
}
func Fn8723(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, x, e, y, z, i, j, A, k, f, l, n, o, B int32
	var p, q, r, s, t, u, v, C, D, d, w, E, F, G int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(g-3) <= 4294967293 {
		goto d
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn689(m, e, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 0 {
		k = j
		goto c
	}
	p = e
	q = i
	r = 4
f:
	s = 9
	t = p
	u = r
	v = q
g:
	m.StepsLeft = a - 1
	Fn672(m, s, v, 0, u, t)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	w = Fn8721(m, d, 2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return
j:
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	d = D
	goto b
d:
	h = 1
	m.StepsLeft = a - 1
	Fn671(m, h, 2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		s = h
		t = c
		u = c
		v = c
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	if g == 1 {
		d = c
		goto b
	}
	f = l0 - -64
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if l == 6 {
		goto j
	}
	if l == 1 {
		d = c
		goto b
	}
	n = 2
	m.StepsLeft = a - 1
	o = Fn689(m, f, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto b
	}
	p = f
	q = n
	r = 5
	goto f
e:
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	k = z
	goto c
h:
	m.StepsLeft = a - 1
	F = Fn8724(m, k, w)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	goto i
}
func Fn8745(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, g, h, x, e, y, z, i, j, A, k, f, l, n, o, B int32
	var p, q, r, s, t, u, v, C, D, d, w, E, F, G int32
	c = 0
	g = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(g-3) <= 4294967293 {
		goto d
	}
	e = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn689(m, e, i)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if j != 0 {
		k = j
		goto c
	}
	p = e
	q = i
	r = 4
f:
	s = 9
	t = p
	u = r
	v = q
g:
	m.StepsLeft = a - 1
	Fn672(m, s, v, 0, u, t)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a - 1
	w = Fn8721(m, d, 2)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if w != 0 {
		goto h
	}
i:
	m.StepsLeft = a
	return
j:
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	d = D
	goto b
d:
	h = 1
	m.StepsLeft = a - 1
	Fn671(m, h, 2)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x == 0 {
		s = h
		t = c
		u = c
		v = c
		goto g
	}
a:
	m.StepsLeft = a
	return
c:
	if g == 1 {
		d = c
		goto b
	}
	f = l0 - -64
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if l == 6 {
		goto j
	}
	if l == 1 {
		d = c
		goto b
	}
	n = 2
	m.StepsLeft = a - 1
	o = Fn689(m, f, n)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if o != 0 {
		d = o
		goto b
	}
	p = f
	q = n
	r = 5
	goto f
e:
	z = *(*int32)(unsafe.Add(b, uint32(e)))
	k = z
	goto c
h:
	m.StepsLeft = a - 1
	F = Fn8746(m, k, w)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = F
	goto i
}
func Fn8779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var l, c, f, n, g, o, p, q, r, h, d, e, s, t, u, v int32
	var w, j, x, k, i int32
	l = m.G0
	c = l - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l1))) = f
	if f&3 != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	g = Fn4981(m, f, 4, 0)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	h = r
	d = g
	e = q
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		i = g
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(e+8))))
	if s != 0 {
		goto e
	}
	k = d
f:
	h = h - 1
	d = k
	e = e + (p<<1&8 ^ 24)
	goto d
b:
	m.G0 = c + 16
	m.StepsLeft = a
	return i
c:
	m.StepsLeft = a - 1
	Fn679(m, 2, 8433016, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n == 0 {
		i = 0
		goto b
	}
a:
	m.StepsLeft = a
	return 0
e:
	m.StepsLeft = a - 1
	t = Fn4654(m, e, c+15)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c)+15)))
	if v != 1 {
		*(*int32)(unsafe.Add(b, uint32(d))) = t
		k = d + 4
		goto f
	}
	m.StepsLeft = a - 1
	Fn4930(m, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	m.StepsLeft = a - 1
	Fn679(m, 2, 8412594, j)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = j
	goto b
}
func Fn8912(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, n, o, f, p, g, d, h, q, i, r, e, s int32
	var t, u int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn709(m, l, 8625861, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 6 <= uint32(f) {
		goto d
	}
	g = k - 32
	d = *(*int32)(unsafe.Add(a, uint32(g+f<<2)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	i = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn4930(m, d)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 == 0 {
		goto f
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g+u<<2))) = e
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn679(m, 1, 8418816, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
e:
	m.StepsLeft = b - 1
	Fn10608(m, d)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	goto g
}
func Fn8995(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, o, p, d, g, q, h, r, s, t, u, i, v, w, c, x int32
	var e, y, j, z, A, f, k, B, C, D, E, l int32
	m.StepsLeft = b - 1
	Fn8930(m, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4647(m, l0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == d {
		goto b
	}
	m.StepsLeft = b - 1
	Fn99(m, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = *(*int32)(unsafe.Add(a, uint32(h)+64))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	l = -1
d:
	m.StepsLeft = b
	return l
a:
	m.StepsLeft = b
	return 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	v = *(*int32)(unsafe.Add(a, uint32(i)+64))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	m.StepsLeft = b - 1
	c = m.T0[w].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if j&65280 != 0 {
		goto e
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	k = 0
	B = *(*int32)(unsafe.Add(a, uint32(f)+256))
	m.StepsLeft = b - 1
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, f, c, k)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = C
	m.StepsLeft = b - 1
	Fn8928(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = k
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	goto f
}
func Fn9035(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, c, q, g, r, s, h, t, e, u, i, v, w, x, y int32
	var f, j, k, d, l, z, n, A int32
	o = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if o != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(b, uint32(c-4128)))
	if q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(b, uint32(c-4144)))
	h = c - 4120
	t = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(h))) = t + 1
	e = c - 4104
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn9032(m, c-4168)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if s&4096 == 0 {
		goto g
	}
	i = 0
	v = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if v != 46 {
		f = i
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if w == 0 {
		goto h
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if x != 46 {
		f = i
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	f = base.B2i32(y == 0)
c:
	j = f
i:
	if j != 0 {
		goto f
	}
g:
	k = c - 4152
	d = *(*int32)(unsafe.Add(b, uint32(k)))
	if d != 0 {
		goto j
	}
k:
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a - 1
	Fn670(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
e:
	g = 0
	m.StepsLeft = a - 1
	Fn4470(m, g, 8576671, g)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	j = 1
	goto i
j:
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if l&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(d)))
	n = z - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	if n != 0 {
		goto b
	}
	if l&128 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(b, uint32(k))) = 0
	goto k
l:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn9049(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, e, k, g, c, d, l, h, n, o, p, f, q, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(e-4144)))
	if k&3840 == 256 {
		goto c
	}
	m.StepsLeft = b - 1
	o = Fn9048(m, e-4168)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto d
	}
e:
	m.StepsLeft = b
	return
b:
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
c:
	g = e - 4104
	m.StepsLeft = b - 1
	c = Fn10596(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(n)
	m.StepsLeft = b
	return
f:
	base.MemoryCopy(m, h, g, c)
	goto g
d:
	f = *(*int32)(unsafe.Add(a, uint32(e-4152)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if q&64 == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	m.StepsLeft = b
	return
}
func Fn9088(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, k, l, g, f, h, n, o, d, e, p, i, q int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = g - 4104
	h = *(*int32)(unsafe.Add(a, uint32(g-4124)))
	if h != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn10596(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e = Fn4978(m, d&-8+24)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	i = e + 16
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(d+i))) = uint8(q)
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	m.StepsLeft = b - 1
	n = Fn4447(m, 0, 8454731, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	goto b
e:
	base.MemoryCopy(m, i, f, d)
	goto f
}
func Fn9160(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aa, d, ab, j, ac, ad, ae, R, i, af, S, c, k, T, l, ag int32
	var A, n, ah, ai, B, o, aj, ak, p, C, e, D, al, U, q, E int32
	var am, an, r, F, ao, ap, s, V, t, aq, ar, as, at, au, f, g int32
	var G, av, W, u, H, aw, ax, v, I, ay, az, h, J, K, X, aA int32
	var aB, L, N, Y, aC, aD, O, Z, w, aE, P, x, aF, aG, Q, y int32
	var aH, aI, z, aJ int32
	aa = m.G0
	d = aa - 16
	m.G0 = d
	ab = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(b, _consts[141]))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = ac
	*(*int32)(unsafe.Add(b, uint32(d))) = d + 12
	m.StepsLeft = a - 1
	ad = Fn709(m, ab, 8633190, d)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto h
	}
	if ad == -1 {
		goto c
	}
	R = -64
	i = j + R
	af = *(*int32)(unsafe.Add(b, uint32(d)+12))
	S = *(*int32)(unsafe.Add(b, uint32(af)))
	c = S + R
	k = S - 32
	T = 0
	l = *(*int32)(unsafe.Add(b, uint32(c)+20))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if ag&4 != 0 {
		goto o
	}
	B = 8
	o = T
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == l {
		p = l
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(aj+B))))
	if ak != 0 {
		goto q
	}
	B = B + 24
	o = o + 1
	goto p
c:
	m.G0 = d + 16
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a
	return
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = *(*int32)(unsafe.Add(b, uint32(c)+20))
	e = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(e) < uint32(C) {
		goto r
	}
	D = e
s:
	al = *(*int32)(unsafe.Add(b, uint32(c)+8))
	U = al & 4
	if U != 0 {
		goto t
	}
	r = e
	F = e*24 + 8
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == D {
		goto e
	}
	ao = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(ao+F))))
	if ap != 0 {
		s = r
		goto i
	}
	r = r + 1
	F = F + 24
	goto u
a:
	*(*int32)(unsafe.Add(b, uint32(k))) = p
	goto d
o:
	A = 8
	n = T
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == l {
		p = l
		goto a
	}
	ah = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(ah+A))))
	if ai == 0 {
		A = A + 16
		n = n + 1
		goto v
	}
	p = n
	goto a
q:
	p = o
	goto a
w:
	Z = 0
	w = *(*int32)(unsafe.Add(b, uint32(i)+20))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(i)+8)))
	if aE&4 != 0 {
		goto x
	}
	Q = 8
	y = Z
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == w {
		z = w
		goto b
	}
	aH = *(*int32)(unsafe.Add(b, uint32(i)+16))
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(aH+Q))))
	if aI != 0 {
		goto j
	}
	Q = Q + 24
	y = y + 1
	goto y
f:
	if t != 0 {
		goto z
	}
	goto w
r:
	D = C
	goto s
e:
	t = 0
	goto f
i:
	if uint32(C) <= uint32(s) {
		goto e
	}
	V = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if U != 0 {
		goto A
	}
	t = V + s*24
	goto f
t:
	q = e
	E = e<<4 | 8
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if q == D {
		goto e
	}
	am = *(*int32)(unsafe.Add(b, uint32(c)+16))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(am+E))))
	if an != 0 {
		s = q
		goto i
	}
	q = q + 1
	E = E + 16
	goto B
A:
	t = V + s<<4
	goto f
z:
	aq = *(*int32)(unsafe.Add(b, uint32(t)))
	ar = *(*int32)(unsafe.Add(b, uint32(aq)))
	m.StepsLeft = a - 1
	as = Fn9155(m, i, ar)
	b = m.M
	a = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto h
	}
	if as != -1 {
		goto d
	}
	au = *(*int32)(unsafe.Add(b, _consts[4]))
	if au != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+20))
	g = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(g) < uint32(f) {
		goto C
	}
	G = g
D:
	av = *(*int32)(unsafe.Add(b, uint32(c)+8))
	W = av & 4
	if W != 0 {
		goto E
	}
	v = g
	I = g*24 + 8
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if v == G {
		goto g
	}
	ay = *(*int32)(unsafe.Add(b, uint32(c)+16))
	az = int32(*(*uint8)(unsafe.Add(b, uint32(ay+I))))
	if az != 0 {
		h = v
		goto k
	}
	v = v + 1
	I = I + 24
	goto F
l:
	goto d
C:
	G = f
	goto D
g:
	goto l
k:
	if uint32(f) <= uint32(h) {
		goto g
	}
	if W != 0 {
		goto G
	}
	L = h
	N = h*24 + 32
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if L == f-1 {
		goto m
	}
	Y = L + 1
	aC = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(aC+N))))
	if aD == 0 {
		L = Y
		N = N + 24
		goto H
	}
	O = Y
n:
	*(*int32)(unsafe.Add(b, uint32(k))) = O
	goto l
E:
	u = g
	H = g<<4 | 8
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == G {
		goto g
	}
	aw = *(*int32)(unsafe.Add(b, uint32(c)+16))
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(aw+H))))
	if ax != 0 {
		h = u
		goto k
	}
	u = u + 1
	H = H + 16
	goto I
m:
	O = f
	goto n
G:
	J = h
	K = h<<4 + 24
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if J == f-1 {
		goto m
	}
	X = J + 1
	aA = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(aA+K))))
	if aB == 0 {
		J = X
		K = K + 16
		goto J
	}
	O = X
	goto n
K:
	*(*int32)(unsafe.Add(b, uint32(j-20))) = 0
	aJ = *(*int32)(unsafe.Add(b, uint32(j-40)))
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = aJ
	goto c
b:
	*(*int32)(unsafe.Add(b, uint32(j-16))) = z
	goto K
x:
	P = 8
	x = Z
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x == w {
		z = w
		goto b
	}
	aF = *(*int32)(unsafe.Add(b, uint32(i)+16))
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(aF+P))))
	if aG == 0 {
		P = P + 16
		x = x + 1
		goto L
	}
	z = x
	goto b
j:
	z = y
	goto b
	goto j
}
func Fn9198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, x, y, c, z, d, A, B, C, j, D, k, E, l, n int32
	var e, F, G, f, H, o, I, J, p, h, q, r, s, K, i, t int32
	var L, g, N, u int32
	var O int64
	_ = I
	if l1 == 0 {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if v != 8 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0-12))))
	if w&1 == 0 {
		goto g
	}
c:
	m.StepsLeft = b - 1
	x = Fn4412(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	m.StepsLeft = b
	return x
g:
	c = l0 + -64
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A&4 != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = k + (E|d)<<2
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == -1 {
		goto a
	}
	e = n + k
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d == F {
		goto j
	}
k:
	l = e + 12
	goto i
d:
	m.StepsLeft = b
	return 0
e:
	m.StepsLeft = b
	return u
l:
	if f == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	h = p + 8
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if q&65280 == 0 {
		g = h
		goto f
	}
	if q&255 == 10 {
		goto n
	}
	i = h
o:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
	g = i
f:
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(l3))) = O
	u = l3
	goto e
b:
	goto l
a:
	f = 0
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(B) <= uint32(d) {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = C + d<<4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if D != 0 {
		f = j
		goto b
	}
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if G == 0 {
		f = e
		goto b
	}
	goto k
m:
	if l2 == 3 {
		u = 12715888
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[142]))
	o = 0
	m.StepsLeft = b - 1
	I = Fn527(m, H, o, 8571959, o)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = r + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if K == 0 {
		g = s
		goto f
	}
	i = s
	goto o
}
func Fn9206(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, d, l, n, o, p, e, f, b, q, i, g, r, j, s, t int32
	var h, u int32
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = c - 1
	n = Fn709(m, l, 8389199, d)
	a = m.M
	c = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto b
	}
c:
	m.G0 = d + 16
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(p-24)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = c - 1
	b = Fn4953(m)
	a = m.M
	c = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if j&65280 != 0 {
		goto d
	}
	h = i
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u + 1
	goto c
d:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	h = t
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	goto g
}
func Fn9341(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, d, o, p, q, f, r, s, t, g, u int32
	var v, h, e, w, x, y, z int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 11
	m.StepsLeft = b - 1
	l = Fn709(m, k, 8607182, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch o - 6 {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	m.StepsLeft = b - 1
	Fn677(m, 1, 34, d)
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
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	u = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	h = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn9343(m, w, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = e
	goto f
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+16))
	g = t
	goto c
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	m.StepsLeft = b - 1
	f = Fn9342(m, p, q)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn9387(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, f, i, j, o, g, c, p, q, r, s, e, t, k, u, d int32
	var v, w, l, x, n, y int32
	h = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = h
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if f == 0 {
		goto f
	}
	i = f - 1
	j = i + l1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if o != 47 {
		f = i
		goto e
	}
	g = j
g:
	if g == 0 {
		goto c
	}
	c = g - l1
	if c == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+84)))
	if p&128 != 0 {
		goto h
	}
	m.StepsLeft = a - 1
	e = Fn4978(m, c&-8+24)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	k = e + 16
	if c != 0 {
		goto i
	}
j:
	u = 0
	*(*uint8)(unsafe.Add(b, uint32(c+k))) = uint8(u)
	d = e
k:
	m.StepsLeft = a - 1
	v = Fn4549(m, l0+80, d)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if l&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	n = x - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = n
	if n != 0 {
		goto b
	}
	if l&128 != 0 {
		goto l
	}
	m.StepsLeft = a - 1
	Fn4930(m, d)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	if v != 0 {
		h = c
		goto d
	}
c:
	m.StepsLeft = a
	return
f:
	g = 0
	goto g
h:
	q = *(*int32)(unsafe.Add(b, _consts[143]))
	m.StepsLeft = a - 1
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 1)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		d = r
		goto k
	}
a:
	m.StepsLeft = a
	return
i:
	base.MemoryCopy(m, k, l1, c)
	goto j
l:
	m.StepsLeft = a - 1
	Fn10608(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn9449(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, e, p, q, d, r, f, s, t, u, v, g int32
	var w, h, x, i, y, j, z, A int32
	_, _ = s, z
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	n = Fn709(m, l, 8513353, c)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	d = *(*int32)(unsafe.Add(a, uint32(e-q)))
	if d == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch u - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	y = *(*int32)(unsafe.Add(a, _consts[145]))
	j = 0
	m.StepsLeft = b - 1
	z = Fn527(m, y, j, 8594806, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
c:
	r = *(*int32)(unsafe.Add(a, _consts[144]))
	f = 0
	m.StepsLeft = b - 1
	s = Fn527(m, r, f, 8424986, f)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
d:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	if x&96 != 0 {
		goto g
	}
	i = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto a
f:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	if w&32 != 0 {
		goto i
	}
	h = 2
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
e:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	if v&64 != 0 {
		goto k
	}
	g = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto a
k:
	g = 3
	goto l
i:
	h = 3
	goto j
g:
	i = 2
	goto h
}
func Fn9462(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, e, o, p, f, d, q, g, r, s, h, t, u int32
	var i, v, w, x, y, z, A, j, B, C, D, E, F int32
	_, _, _, _ = r, v, z, C
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	f = e - p
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+236)))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if h&128|base.B2i32(t != 1) == 0 {
		goto e
	}
	x = h & 65519
	*(*uint16)(unsafe.Add(a, uint32(d)+236)) = uint16(x)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	z = Fn9547(m, y, c+12)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	B = *(*int32)(unsafe.Add(a, _consts[145]))
	m.StepsLeft = b - 1
	C = Fn527(m, B, 0, 8461360, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	Fn4930(m, E)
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
	q = *(*int32)(unsafe.Add(a, _consts[144]))
	g = 0
	m.StepsLeft = b - 1
	r = Fn527(m, q, g, 8424986, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, _consts[142]))
	i = 0
	m.StepsLeft = b - 1
	v = Fn527(m, u, i, 8394831, i)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9489(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f, t, g, h, i, u, j, k, l, n, v, w, o, p int32
	var x, y, q, z, r, A, B, c, C, D, s, E int32
	_ = A
	d = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if 2 <= uint32(d) {
		goto d
	}
	h = 0
	if d == h {
		o = h
		goto b
	}
	i = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == 7 {
		goto e
	}
	j = 9
	k = 1
	l = i
	n = 6
f:
	m.StepsLeft = a - 1
	Fn672(m, j, k, 0, n, l)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
b:
	p = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(b, uint32(p)+20))
	y = *(*int32)(unsafe.Add(b, uint32(x)))
	q = *(*int32)(unsafe.Add(b, uint32(p-y)))
	if q == 0 {
		goto g
	}
	c = q + 208
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if C != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+16))
	s = base.B2i32(D != 0)
i:
	if s != 0 {
		goto j
	}
c:
	m.StepsLeft = a
	return
e:
	w = *(*int32)(unsafe.Add(b, uint32(i)))
	o = w
	goto b
d:
	e = 1
	f = 0
	m.StepsLeft = a - 1
	Fn671(m, f, e)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = 0
		j = e
		k = f
		l = g
		n = g
		goto f
	}
a:
	m.StepsLeft = a
	return
g:
	z = *(*int32)(unsafe.Add(b, _consts[144]))
	r = 0
	m.StepsLeft = a - 1
	A = Fn527(m, z, r, 8424986, r)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	s = 1
	goto i
j:
	m.StepsLeft = a - 1
	Fn9550(m, c, l1, o, 8609462)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9540(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, f, g, l, n, o, p, c, h, i, j, q, r, s, t, d int32
	var u, e, v, w, x, y, z int32
	_ = s
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+237)))
	if k&1 != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	g = f - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = g
	if f <= 0 {
		goto g
	}
	if g != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[148])) = 0
	c = 0
	*(*int32)(unsafe.Add(a, _consts[149])) = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = base.B2i32(h == c)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if j == c {
		e = i
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+170)))
	if q&240 != 0 {
		goto h
	}
d:
	m.StepsLeft = b - 1
	s = Fn3120(m, j, 3)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	e = base.B2i32(base.B2i32(h == d)|u&15728640 != d)
c:
	if e == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if v&1 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	x = Fn4559(m, 12724104, w)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	Fn9538(m, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b
	return
g:
	l = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if l != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	o = Fn4559(m, 12724104, n)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o != 0 {
		goto e
	}
	goto a
b:
	m.StepsLeft = b
	return
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		e = i
		goto c
	}
	goto d
	goto d
}
func Fn9615(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, e, f, o, p, g, q, r, h, i, c, d, s, j int32
	var t int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if e == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if h != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
f:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if f != 0 {
		goto g
	}
h:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8425164, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = b
	return
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[151]))
	if o == p {
		goto f
	}
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	c = Fn10596(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(t)
	m.StepsLeft = b
	return
i:
	base.MemoryCopy(m, j, i, c)
	goto j
}
func Fn9622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, f, o, g, d, p, q, h, i, r, e, s, t int32
	var j int32
	_ = l
	k = *(*int32)(unsafe.Add(a, _consts[152]))
	m.StepsLeft = b - 1
	l = Fn718(m, l3, k)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		m.StepsLeft = b
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(c-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(c-16))) = l1
	*(*int32)(unsafe.Add(a, uint32(c-12))) = l0
	if l2 != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(l2)))
		o = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
		*(*int32)(unsafe.Add(a, uint32(c-24))) = 776
		*(*int32)(unsafe.Add(a, uint32(c-32))) = f
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if p&64 != 0 {
		h = 6
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
		h = 262
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = e
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 != 0 {
		j = 6
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
		j = 262
	}
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = j
	m.StepsLeft = b
	return
}
func Fn9766(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, H, c, k, I, J, l, K, n, L, o, N, p, g, O, q int32
	var r, d, P, s, t, h, i, u, v, Q, R, w, e, x, f, y int32
	var S, z, A, B, C, T, D, E, F, G, U int32
	j = 0
	H = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(b, uint32(H-16)))
	if c == j {
		goto f
	}
	n = 1
	L = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if L != n {
		goto g
	}
	g = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if O != 8 {
		goto c
	}
	q = 2
	r = *(*int32)(unsafe.Add(b, uint32(g)))
	d = *(*int32)(unsafe.Add(b, uint32(r)+16))
	if c != d {
		goto h
	}
	z = r
i:
	A = *(*int32)(unsafe.Add(b, uint32(z)+12))
	if 0 <= A {
		goto j
	}
	B = 3
k:
	if uint32(A) <= 1073741823 {
		goto l
	}
	C = B
m:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = C
	m.StepsLeft = a
	return
d:
	m.StepsLeft = a
	return
f:
	k = *(*int32)(unsafe.Add(b, _consts[4]))
	if k != 0 {
		goto n
	}
o:
	l = 0
	m.StepsLeft = a - 1
	Fn4470(m, l, 8425164, l)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = a
	return
n:
	I = *(*int32)(unsafe.Add(b, uint32(k)+16))
	J = *(*int32)(unsafe.Add(b, _consts[151]))
	if I == J {
		goto d
	}
	goto o
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn672(m, F, G, D, 0, E)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
g:
	o = 1
	m.StepsLeft = a - 1
	Fn671(m, o, o)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = 0
	D = p
	E = j
	F = n
	G = p
	goto e
c:
	T = *(*int32)(unsafe.Add(b, uint32(c)+4))
	D = T + 16
	E = g
	F = 3
	G = 1
	goto e
h:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	if P&1 != 0 {
		goto p
	}
	w = d
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(w)+8))
	x = base.B2i32(e == c)
	if e == c {
		f = x
		goto b
	}
	if e != 0 {
		w = e
		goto q
	}
	f = x
b:
	y = f
r:
	if y == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(b, uint32(g)))
	z = S
	goto i
p:
	s = *(*int32)(unsafe.Add(b, uint32(d)+272))
	if s == 0 {
		goto s
	}
	t = s + 1
	h = 0
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = t - 1
	u = 0
	v = base.B2i32(i != u)
	if i == u {
		f = v
		goto b
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d)+288))
	R = *(*int32)(unsafe.Add(b, uint32(Q+h)))
	if R != c {
		t = i
		h = h + 4
		goto t
	}
	f = v
	goto b
s:
	y = 0
	goto r
j:
	B = q
	goto k
l:
	C = q
	goto m
}
func Fn9770(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, j, k, l, c, g, n, o, h, p, q, r, s, e, f int32
	var t, u, v, w, x, y, z, A, B, C int32
	_ = B
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if c == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[151]))
	if n == o {
		goto a
	}
	goto g
e:
	m.StepsLeft = b - 1
	r = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	e = 0
	f = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if uint32(t) <= uint32(f) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+288))
	v = *(*int32)(unsafe.Add(a, uint32(u+e)))
	m.StepsLeft = b - 1
	Fn9581(m, v, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+288))
	z = *(*int32)(unsafe.Add(a, uint32(y+e)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	B = Fn4537(m, x, A, d)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = e + 4
	f = f + 1
	goto h
}
func Fn9771(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, c, g, l, n, h, o, p, q, r, e, f, s, t int32
	var u, d, v, w, x int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if p == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	q = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	e = 0
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if uint32(s) <= uint32(e) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+288))
	u = *(*int32)(unsafe.Add(a, uint32(t+f)))
	d = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn734(m, l1, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = e + 1
	f = f + 4
	goto f
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = *(*int32)(unsafe.Add(a, _consts[151]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	goto h
}
func Fn9773(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, c, g, l, n, h, o, p, q, r, e, f, s, t int32
	var d, u, v, w int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if c == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if p == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	q = Fn4505(m)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	e = 0
	f = 0
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if uint32(s) <= uint32(e) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+292))
	d = *(*int32)(unsafe.Add(a, uint32(t+f)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&64 == 0 {
		goto g
	}
h:
	m.StepsLeft = b - 1
	Fn734(m, l1, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = e + 1
	f = f + 8
	goto f
b:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = *(*int32)(unsafe.Add(a, _consts[151]))
	if l == n {
		goto b
	}
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10397548
	m.StepsLeft = b
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	goto h
}
func Fn9780(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, e, f, o, p, g, q, r, h, i, c, d, s, j int32
	var t int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if e == 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != 1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+324))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	c = Fn10596(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(t)
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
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
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if f != 0 {
		goto h
	}
i:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8425164, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b
	return
h:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[151]))
	if o == p {
		goto c
	}
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	base.MemoryCopy(m, j, i, c)
	goto g
}
func Fn9782(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, h, i, s, t, j, u, k, e, v, f, l, n, w int32
	var g, c, d, x, o, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = k + 16
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	l = f - 1
	n = l + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w != 92 {
		f = l
		goto d
	}
	g = n
f:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	z = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8425164, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[151]))
	if s == t {
		goto h
	}
	goto j
e:
	g = 0
	goto f
g:
	c = g - e
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(y)
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, o, e, c)
	goto l
}
func Fn9860(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, h, i, s, t, j, u, v, k, e, w, f, l, n int32
	var x, g, c, d, y, o, z, A int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	e = k + 16
	w = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = w
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	l = f - 1
	n = l + e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if x != 92 {
		f = l
		goto d
	}
	g = n
f:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8425164, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[151]))
	if s == t {
		goto h
	}
	goto j
e:
	g = 0
	goto f
g:
	c = g - e
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(z)
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, o, e, c)
	goto l
}
func Fn9872(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, f, g, n, o, h, p, e, d, q int32
	var r int64
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if f == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+308))
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	switch e - 13 {
	case 0:
		goto g
	default:
	case 3:
		goto h
	case 5:
		d = 12
		goto b
	}
	d = int32(1) << (uint(e) % 32)
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	m.StepsLeft = b - 1
	Fn9640(m, c, l1, 0)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto c
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
e:
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	m.StepsLeft = b - 1
	Fn4470(m, h, 8425164, h)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, _consts[151]))
	if n == o {
		goto a
	}
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
h:
	d = 1022
	goto b
g:
	d = 2097152
	goto b
}
func Fn9875(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, c, f, o, p, g, q, r, s, t, u, v, e, d int32
	var w, h, i, j, x, y int32
	_ = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if c == 0 {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 11 {
		goto e
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(e)+48))
	w = *(*int32)(unsafe.Add(a, uint32(e)+52))
	h = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if h&65280 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&15 != 8 {
		goto g
	}
	j = 0
h:
	if j == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn4651(m, l1)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l == 0 {
		m.StepsLeft = b
		return
	}
b:
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	if f != 0 {
		goto j
	}
k:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8425164, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b
	return
j:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[151]))
	if o == p {
		goto a
	}
	goto k
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	t = Fn3201(m, c, s)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	if v != 0 {
		goto a
	}
	goto f
g:
	j = i & 128
	goto h
i:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	m.StepsLeft = b
	return
}
func Fn9885(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, h, i, s, t, j, u, k, e, v, f, l, n, w int32
	var g, c, d, x, o, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if h == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = k + 16
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = v
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 0 {
		goto e
	}
	l = f - 1
	n = l + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w != 92 {
		f = l
		goto d
	}
	g = n
f:
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	z = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
h:
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if i != 0 {
		goto i
	}
j:
	j = 0
	m.StepsLeft = b - 1
	Fn4470(m, j, 8425164, j)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[151]))
	if s == t {
		goto h
	}
	goto j
e:
	g = 0
	goto f
g:
	c = g - e
	m.StepsLeft = b - 1
	d = Fn4978(m, c&-8+24)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	o = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(y)
	m.StepsLeft = b
	return
k:
	base.MemoryCopy(m, o, e, c)
	goto l
}
func Fn9897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, U, y, z, V, W, g, h, X, A, i, B, e, f, Y int32
	var C, Z, aa, D, j, E, k, F, G, l, c, ab, H, n, o, p int32
	var I, J, K, q, L, r, s, ac, N, t, u, v, O, P, Q, w int32
	var R, x, ad, ae, af, ag, ah, ai, aj, S int32
	_, _ = V, ag
	T = m.G0
	d = T - 16
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = U + 88
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto i
	}
	g = z
j:
	h = *(*int32)(unsafe.Add(a, uint32(y)+16))
	X = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(h+(X|g)<<2)))
	if A == -1 {
		goto c
	}
	i = A + h
	B = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if B == l1 {
		k = i
		goto d
	}
	e = i
	f = B
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(f == 0)|base.B2i32(Y != g) != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C != Z {
		goto e
	}
	m.StepsLeft = b - 1
	aa = Fn10583(m, f+16, l1+16, C)
	a = m.M
	b = m.StepsLeft
	if aa == 0 {
		k = e
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if D == -1 {
		goto c
	}
	j = D + h
	E = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if E != l1 {
		e = j
		f = E
		goto k
	}
	k = j
d:
	F = k
l:
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(G)+196))
	if l1 == l {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if c == ab {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if l1 == s {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if c != ac {
		goto a
	}
	N = 16
	t = 0
	if c == t {
		x = t
		goto f
	}
	u = l1 + N
	v = s + N
	O = c
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if P == Q {
		goto p
	}
	x = P - Q
f:
	if x != 0 {
		goto a
	}
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	af = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	ag = Fn527(m, af, 0, 8620413, d)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	S = 12715888
q:
	m.G0 = d + 16
	m.StepsLeft = b
	return S
a:
	m.StepsLeft = b - 1
	ai = Fn4408(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto g
	}
	S = ai
	goto q
i:
	m.StepsLeft = b - 1
	V = Fn4485(m, l1)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = W
	goto j
c:
	F = 0
	goto l
m:
	H = 16
	n = 0
	if c == n {
		r = n
		goto h
	}
	o = l1 + H
	p = l + H
	I = c
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if J == K {
		goto s
	}
	r = J - K
h:
	if r == 0 {
		goto b
	}
	goto n
s:
	q = 1
	L = I - q
	if L != 0 {
		o = o + q
		p = p + q
		I = L
		goto r
	}
	r = n
	goto h
p:
	w = 1
	R = O - w
	if R != 0 {
		u = u + w
		v = v + w
		O = R
		goto o
	}
	x = t
	goto f
g:
	m.StepsLeft = b
	return 0
}
func Fn9903(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, j, k, u, v, w, d, l, n, e, o, f, x, y, z int32
	var A, B, C, p, D, g, q, h, r, E, i, F, s int32
	var G int64
	_ = v
	t = m.G0
	c = t - 208
	m.G0 = c
	j = -1
	k = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j != 1 {
		goto c
	}
	e = k
d:
	o = 0
	f = c + 192
	m.StepsLeft = a - 1
	Fn9901(m, 12724840, o, o, f)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[153])) = e
	y = 0
	*(*uint8)(unsafe.Add(b, _consts[154])) = uint8(y)
	m.StepsLeft = a - 1
	z = Fn9902(m, f)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4647(m, f)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	s = z
e:
	m.G0 = c + 208
	m.StepsLeft = a
	return s
c:
	u = int32(*(*uint8)(unsafe.Add(b, _consts[154])))
	if u != 1 {
		goto f
	}
	v = 12716144
	w = *(*int32)(unsafe.Add(b, _consts[153]))
	d = c + 16
	*(*int32)(unsafe.Add(b, _consts[153])) = d
	l = c + 12
	n = 0
	if 0|base.B2i32(l == n) == n {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = 0
	goto e
h:
	e = w
	goto d
g:
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(d))) = l
	goto h
a:
	C = int32(m.ExcTag)
	G = int64(m.ExcVals[0])
	m.ExcPending = 0
	if C == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	m.StepsLeft = a
	return 0
i:
	p = int32(G)
	m.G0 = c
	D = *(*int32)(unsafe.Add(b, uint32(p+4)))
	g = *(*int32)(unsafe.Add(b, uint32(p)))
	q = c + 12
	h = 0
	r = *(*int32)(unsafe.Add(b, uint32(g)+4))
	if base.B2i32(r == h)|base.B2i32(q == h) == h {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if i == 0 {
		goto m
	}
	j = i
	k = e
	goto b
k:
	E = *(*int32)(unsafe.Add(b, uint32(g)))
	if E == q {
		goto n
	}
	i = 0
o:
	goto l
n:
	i = r
	goto o
m:
	m.StepsLeft = a - 1
	Fn10404(m, g, D)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c, A, i, j, B, k, l, n, o, p, C, D, E, F, G int32
	var q, H, I, r, J, K, d, f, s, L, g, N, h, t, u, v int32
	var w, x, O, P, Q, R, S, y, T, e int32
	var U int64
	_ = U
	z = m.G0
	c = z - 32
	m.G0 = c
	m.StepsLeft = b - 1
	Fn9915(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j < 0 {
		e = i
		goto b
	}
	m.StepsLeft = b - 1
	B = Fn10422(m, j, 0)
	a = m.M
	b = m.StepsLeft
	if B != 0 {
		goto c
	}
	q = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	U = Fn10423(m, H, 0, q)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = 16
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	K = m.G0
	d = K - r
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2 + r
	m.StepsLeft = b - 1
	f = Fn10431(m, I, d+8, 1, d+4)
	a = m.M
	b = m.StepsLeft
	if f != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = L
e:
	m.G0 = d + 16
	N = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if g == N {
		e = q
		goto b
	}
	h = -1
	if g == h {
		goto f
	}
	y = 0
	m.StepsLeft = b - 1
	Fn10345(m, y, 2, 8579249, y)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = h
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return e
a:
	m.StepsLeft = b
	return 0
c:
	k = *(*int32)(unsafe.Add(a, _consts[73]))
	l = *(*int32)(unsafe.Add(a, _consts[155]))
	if l == 0 {
		goto g
	}
	o = l
h:
	if uint32(k) <= 76 {
		goto i
	}
	p = 0
j:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[156]))))
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	m.StepsLeft = b - 1
	E = Fn10499(m, C+11740984, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	F = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8693424, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = i
	goto b
g:
	n = 29503808
	*(*int32)(unsafe.Add(a, _consts[155])) = n
	o = n
	goto h
i:
	p = k
	goto j
d:
	if f == 76 {
		goto k
	}
	s = f
l:
	*(*int32)(unsafe.Add(a, _consts[73])) = s
	g = -1
	goto e
k:
	s = 8
	goto l
f:
	t = *(*int32)(unsafe.Add(a, _consts[73]))
	u = *(*int32)(unsafe.Add(a, _consts[155]))
	if u == 0 {
		goto m
	}
	w = u
n:
	if uint32(t) <= 76 {
		goto o
	}
	x = 0
p:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[156]))))
	P = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.StepsLeft = b - 1
	Q = Fn10499(m, O+11740984, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	R = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	m.StepsLeft = b - 1
	Fn10345(m, 0, 2, 8693250, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = h
	goto b
m:
	v = 29503808
	*(*int32)(unsafe.Add(a, _consts[155])) = v
	w = v
	goto n
o:
	x = t
	goto p
}
func Fn9929(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, k, l, n, d, o, e, f, p, q, g, r, s, t int32
	var u, v, w, x, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	m.StepsLeft = b - 1
	k = Fn709(m, j, 8626356, c)
	a = m.M
	b = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[157]))
	if n != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[158]))
	if e == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if q == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, _consts[160]))
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, 12724756, s, t, u)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	h = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	d = 0
	m.StepsLeft = b - 1
	Fn4470(m, d, 8532919, d)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8471724, f)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	g = 0
	m.StepsLeft = b - 1
	Fn10345(m, g, 2, 8501832, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	h = 2
	goto g
}
func Fn9931(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, i, j, k, l, d, n, e, f, o, p, g, q, r, s int32
	var t, u, v int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	m.StepsLeft = b - 1
	j = Fn709(m, i, 8513353, c)
	a = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[157]))
	if l != 2 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[158]))
	if e == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if p == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, 12724756, r, c+8)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
c:
	d = 0
	m.StepsLeft = b - 1
	Fn4470(m, d, 8532919, d)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	f = 0
	m.StepsLeft = b - 1
	Fn4470(m, f, 8471724, f)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	g = 0
	m.StepsLeft = b - 1
	Fn10345(m, g, 2, 8501832, g)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn9963(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, v, c, j, k, l, w, x, e, n, o, p, d, y, z, A int32
	var B, C, D, q, E, F, G, r, s, f, t, g, u, H, h, I int32
	var J int64
	_ = w
	i = 0
	v = m.G0
	c = v - 192
	m.G0 = c
	j = i
	k = -1
	l = i
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k != 1 {
		goto c
	}
	p = j
	d = l
d:
	if p == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[153])) = d
	m.StepsLeft = a - 1
	Fn9982(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4455(m)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = 12716144
	x = *(*int32)(unsafe.Add(b, _consts[153]))
	e = c + 16
	*(*int32)(unsafe.Add(b, _consts[153])) = e
	n = c + 12
	o = 0
	if 0|base.B2i32(n == o) == o {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	p = 0
	d = x
	goto d
f:
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(b, uint32(e))) = n
	goto g
a:
	G = int32(m.ExcTag)
	J = int64(m.ExcVals[0])
	m.ExcPending = 0
	if G == 0 {
		goto h
	}
	m.ExcPending = 1
i:
	m.StepsLeft = a
	return 0
e:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(b, _consts[161]))
	A = *(*int32)(unsafe.Add(b, uint32(z)+8))
	m.StepsLeft = a - 1
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0+16, y)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != -1 {
		goto j
	}
	m.StepsLeft = a - 1
	Fn9982(m)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = -1
k:
	*(*int32)(unsafe.Add(b, _consts[153])) = d
	m.G0 = c + 192
	m.StepsLeft = a
	return q
j:
	q = 0
	goto k
h:
	r = int32(J)
	m.G0 = c
	s = *(*int32)(unsafe.Add(b, uint32(r+4)))
	f = *(*int32)(unsafe.Add(b, uint32(r)))
	t = c + 12
	g = 0
	u = *(*int32)(unsafe.Add(b, uint32(f)+4))
	if base.B2i32(u == g)|base.B2i32(t == g) == g {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if h == 0 {
		goto n
	}
	j = s
	k = h
	l = d
	goto b
l:
	H = *(*int32)(unsafe.Add(b, uint32(f)))
	if H == t {
		goto o
	}
	h = 0
p:
	goto m
o:
	h = u
	goto p
n:
	m.StepsLeft = a - 1
	Fn10404(m, f, s)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10000(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	var c int64
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+327)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+320)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+324)) = uint8(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+322)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+264)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+71)) = uint8(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+63)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 9385216
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l0 + 80
	*(*uint8)(unsafe.Add(a, uint32(l0)+326)) = uint8(b)
	return
}
func Fn10016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, d, k, f, l, n, o, p, q, g, r, h, i, s, c int32
	j = m.G0
	e = 16
	d = j - e
	m.G0 = d
	if l5 != e {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(b, _consts[162])))
	if k&1 == 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8503201, f)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
c:
	n = *(*int32)(unsafe.Add(b, _consts[157]))
	if n == 2 {
		goto f
	}
	if l5 == 8 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if p&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9954(m, 8414040)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		c = -1
		goto a
	}
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn9956(m, 2, 8533010)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = -1
	goto a
d:
	m.StepsLeft = a - 1
	g = Fn10665(m, l1+16, 12618608)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(b, _consts[164])))
	if r&1 == 0 {
		goto e
	}
	h = -1
	if l5 == 8 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = l1
	if l5 == 16 {
		goto g
	}
	i = 1
h:
	m.StepsLeft = a - 1
	Fn10345(m, 0, i, 8572543, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = h
	goto a
e:
	*(*int32)(unsafe.Add(b, _consts[161])) = g
	c = 0
	goto a
g:
	i = 2
	goto h
}
func Fn10018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, e, d, i, f, j, k, l, n, o, p, q, g, r, s, c int32
	h = m.G0
	e = 16
	d = h - e
	m.G0 = d
	if l5 != e {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(b, _consts[162])))
	if i&1 == 0 {
		goto c
	}
	f = 0
	m.StepsLeft = a - 1
	Fn4470(m, f, 8503201, f)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	c = -1
a:
	m.G0 = d + 16
	m.StepsLeft = a
	return c
c:
	k = *(*int32)(unsafe.Add(b, _consts[157]))
	if k == 2 {
		goto f
	}
	if l5 == 8 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(b, _consts[163])))
	if n&1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn9954(m, 8414040)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		c = -1
		goto a
	}
b:
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	Fn9956(m, 2, 8533010)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = -1
	goto a
d:
	if l1 == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	m.StepsLeft = a - 1
	q = Fn10596(m, l1+16)
	b = m.M
	a = m.StepsLeft
	if p == q {
		goto e
	}
	g = -1
	if l5 == 8 {
		c = g
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(d))) = r
	m.StepsLeft = a - 1
	Fn10345(m, 0, 2, 8447601, d)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = g
	goto a
e:
	*(*int32)(unsafe.Add(b, uint32(l2+l3))) = l1
	c = 0
	goto a
}
func Fn10032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, h, e, i, d, j, f, k, l, n, o, p, q, r, s, g int32
	var t int32
	var u int64
	_ = l
	m.StepsLeft = b - 1
	c = Fn4978(m, l2&-8+24)
	a = m.M
	b = m.StepsLeft
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if l2 != 0 {
		goto d
	}
e:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+e))) = uint8(i)
	m.StepsLeft = b - 1
	d = Fn4542(m, l0, c)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if f != 1 {
		goto f
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = u
b:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn4930(m, c)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
d:
	base.MemoryCopy(m, e, l1, l2)
	goto e
f:
	if f == 7 {
		goto g
	}
	m.StepsLeft = b - 1
	o = Fn4510(m, d, l3)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	l = Fn4552(m, k, l3)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10060(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, f, q, g, r, s, h, i, t, u, e, j, k, l, c int32
	var d, v, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f-32))))
	if q == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f-40)))
	h = *(*int32)(unsafe.Add(a, uint32(s-72)))
	if h == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if e == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	j = Fn10596(m, e)
	a = m.M
	b = m.StepsLeft
	k = 0
	if k < j {
		goto f
	}
	l = k
g:
	c = l
h:
	m.StepsLeft = b - 1
	d = Fn4992(m, c, 1, 24)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	n = d + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(x)
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b - 1
	Fn670(m)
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
c:
	g = 0
	m.StepsLeft = b - 1
	Fn4470(m, g, 8591054, g)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = b
	return
d:
	i = 0
	m.StepsLeft = b - 1
	Fn4470(m, i, 8591054, i)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.StepsLeft = b
	return
e:
	c = 0
	goto h
f:
	l = j
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	m.StepsLeft = b
	return
j:
	base.MemoryCopy(m, n, e, c)
	goto k
}
func Fn10158(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, h, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, i, y, j, z, A int32
	k = m.G0
	c = k - 32
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 280
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10156(m, l1, l2, n, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if p&4 == 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	base.MemoryCopy(m, d, r, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 != 0 {
		f = d
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	f = d
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	g = 0
	m.StepsLeft = b - 1
	Fn3205(m, f, u, v, g, 2, c, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if x == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4930(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
}
func Fn10163(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, l, n, o, h, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, i, y, j, z, A int32
	k = m.G0
	c = k - 32
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if l == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 280
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10156(m, l1, 0, n, c+16)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if p&4 == 0 {
		f = h
		goto c
	}
	m.StepsLeft = b - 1
	d = Fn4963(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	base.MemoryCopy(m, d, r, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 != 0 {
		f = d
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	f = d
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	g = 0
	m.StepsLeft = b - 1
	Fn3205(m, f, u, v, g, 2, c, g, g)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if x == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	Fn4930(m, z)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
}
func Fn10334(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, s, f, t, g, c, h, u, i, j, k, l, v, w, x, y int32
	var n, z, A, d, B, o, C, p, D, q, E, F, G, r, H, I int32
	_ = F
	e = 1
	s = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if s != e {
		goto b
	}
	c = l0 + 48
	h = 9
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if u == h {
		goto c
	}
	i = 14
	j = h
	k = c
	l = 1
d:
	m.StepsLeft = a - 1
	Fn672(m, j, l, 0, i, k)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	x = *(*int32)(unsafe.Add(b, _consts[50]))
	y = *(*int32)(unsafe.Add(b, _consts[51]))
	m.StepsLeft = a - 1
	n = Fn83(m, w, 8508221, x, y)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
f:
	m.StepsLeft = a
	return
b:
	f = 1
	m.StepsLeft = a - 1
	Fn671(m, f, f)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t == 0 {
		g = 0
		i = g
		j = e
		k = 0
		l = g
		goto d
	}
a:
	m.StepsLeft = a
	return
e:
	A = *(*int32)(unsafe.Add(b, uint32(n)+88))
	m.StepsLeft = a - 1
	d = Fn5277(m, 5973, 5974, A, 0)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(b, uint32(c)))
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	*(*int32)(unsafe.Add(b, uint32(p))) = D + 1
	m.StepsLeft = a - 1
	q = Fn10246(m, d)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn10329(m, l0, l1, q, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto f
g:
	o = 0
	m.StepsLeft = a - 1
	Fn4470(m, o, 8473233, o)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	F = Fn5267(m, d)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	m.StepsLeft = a - 1
	Fn4470(m, r, 8469339, r)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn10366(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, N, O, P, f, g, h, i, ax, ay, Q, R, j, az, k, S int32
	var T, l, n, o, p, aA, aB, U, V, q, aC, r, W, X, s, t int32
	var u, v, aD, aE, Y, Z, w, aF, aa, ab, ac, x, y, z, A, aG int32
	var aH, ad, ae, B, aI, af, ag, C, D, E, F, aJ, aK, ah, ai, G int32
	var H, e, I, aj, ak, al, aL, am, an, ao, ap, aq, J, ar, as, at int32
	var au, aM, av, K, L, aw, c int32
	d = 1
	if l0 == 0 {
		c = d
		goto a
	}
	N = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if N == 2 {
		goto i
	}
	k = N
j:
	if k == 3 {
		goto k
	}
	r = k
l:
	if r == 4 {
		goto m
	}
	aa = r
n:
	if aa != 6 {
		goto b
	}
	ab = l0 + 16
	ac = 8461749
	if ab == ac {
		goto o
	}
	x = ab
	y = ac
	z = 6
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z == 0 {
		goto q
	}
	A = 1
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(aH)+uint32(_consts[93]))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(aG)+uint32(_consts[93]))))
	if ad == ae {
		x = x + A
		y = y + A
		z = z - A
		goto p
	}
	B = ad - ae
c:
	if B == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if aI != 6 {
		goto b
	}
	af = l0 + 16
	ag = 8404401
	if af == ag {
		goto s
	}
	C = af
	D = ag
	E = 6
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if E == 0 {
		goto u
	}
	F = 1
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(aK)+uint32(_consts[93]))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(aJ)+uint32(_consts[93]))))
	if ah == ai {
		C = C + F
		D = D + F
		E = E - F
		goto t
	}
	G = ah - ai
d:
	if G == 0 {
		c = d
		goto a
	}
b:
	H = l0 + 16
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = H + 1
	I = int32(*(*int8)(unsafe.Add(b, uint32(H))))
	aj = I & 255
	if base.B2i32(aj == 32)|base.B2i32(4294967290 < uint32(I-14)) != 0 {
		H = e
		goto v
	}
	ak = 1
	switch aj - 43 {
	case 0:
		al = ak
		goto e
	default:
	case 2:
		goto w
	}
	am = e - 1
	an = I
	ao = ak
x:
	ap = 0
	aq = an - 48
	if uint32(aq) <= 9 {
		goto y
	}
	K = ap
z:
	if ao != 0 {
		goto A
	}
	L = K
B:
	if 2 < uint32(L&255) {
		goto C
	}
	aw = L
D:
	c = aw
a:
	m.StepsLeft = a
	return c & 255
i:
	O = l0 + 16
	P = 8495766
	if O == P {
		goto E
	}
	f = O
	g = P
	h = 2
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		goto G
	}
	i = 1
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(ay)+uint32(_consts[93]))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(ax)+uint32(_consts[93]))))
	if Q == R {
		f = f + i
		g = g + i
		h = h - i
		goto F
	}
	j = Q - R
f:
	if j == 0 {
		c = d
		goto a
	}
	az = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	k = az
	goto j
E:
	j = 0
	goto f
G:
	j = 0
	goto f
k:
	S = l0 + 16
	T = 8446402
	if S == T {
		goto H
	}
	l = S
	n = T
	o = 3
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if o == 0 {
		goto J
	}
	p = 1
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(aB)+uint32(_consts[93]))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(aA)+uint32(_consts[93]))))
	if U == V {
		l = l + p
		n = n + p
		o = o - p
		goto I
	}
	q = U - V
g:
	if q == 0 {
		c = d
		goto a
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	r = aC
	goto l
H:
	q = 0
	goto g
J:
	q = 0
	goto g
m:
	W = l0 + 16
	X = 8535465
	if W == X {
		goto K
	}
	s = W
	t = X
	u = 4
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if u == 0 {
		goto M
	}
	v = 1
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(aE)+uint32(_consts[93]))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(aD)+uint32(_consts[93]))))
	if Y == Z {
		s = s + v
		t = t + v
		u = u - v
		goto L
	}
	w = Y - Z
h:
	if w == 0 {
		c = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	aa = aF
	goto n
K:
	w = 0
	goto h
M:
	w = 0
	goto h
o:
	B = 0
	goto c
q:
	B = 0
	goto c
r:
	c = 2
	goto a
s:
	G = 0
	goto d
u:
	G = 0
	goto d
e:
	aL = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	am = e
	an = aL
	ao = al
	goto x
w:
	al = 0
	goto e
y:
	J = am + 1
	ar = aq
	as = ap
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = 10
	au = as*at - ar
	aM = int32(*(*int8)(unsafe.Add(b, uint32(J))))
	av = aM - 48
	if uint32(av) < uint32(at) {
		J = J + 1
		ar = av
		as = au
		goto N
	}
	K = au
	goto z
A:
	L = 0 - K
	goto B
C:
	aw = 1
	goto D
}
func Fn10396(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, g, p, h, q, e, r, s, i, j, t, k, l, n, o, u int32
	var c, v, w, d, x, y, z, A, B, C, D, E int32
	_ = C
	f = 0
	g = 1
	p = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if p != g {
		goto d
	}
	e = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if r == 6 {
		goto e
	}
	i = 1
	m.StepsLeft = a - 1
	j = Fn689(m, e, i)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j != 0 {
		c = j
		goto c
	}
	k = e
	l = 9
	n = i
	o = 4
f:
	m.StepsLeft = a - 1
	Fn672(m, l, n, 0, o, k)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a
	return
c:
	v = *(*int32)(unsafe.Add(b, _consts[139]))
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	d = Fn931(m, 0, w+1)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	z = Fn3130(m, d, c+16, y)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if z != B {
		goto g
	}
	*(*int32)(unsafe.Add(b, _consts[139])) = d
	E = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, _consts[165])) = E
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 3
	m.StepsLeft = a
	return
d:
	h = 1
	m.StepsLeft = a - 1
	Fn671(m, h, h)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q == 0 {
		k = f
		l = g
		n = f
		o = 0
		goto f
	}
a:
	m.StepsLeft = a
	return
e:
	s = *(*int32)(unsafe.Add(b, uint32(e)))
	c = s
	goto c
b:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	m.StepsLeft = a
	return
g:
	m.StepsLeft = a - 1
	C = Fn3120(m, d, 3)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10468(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, k, d, s, t, u, e, l, c, f, g, n int32
	var o, v, h, p, q, r int64
	i = 0
	o = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	v = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = v + base.I64_extend_i32_s(j-k)
	if base.B2i32(base.B2i32(o == 0) == i)&base.B2i32(o <= h) == i {
		goto b
	}
	e = j
	l = k
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = h + base.I64_extend_i32_s(l-e)
	m.StepsLeft = b
	return -1
d:
	p = h + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if q == 0 {
		g = f
		goto a
	}
	r = q - p
	if base.I64_extend_i32_s(f-c) <= r {
		g = f
		goto a
	}
	g = c + base.I32_wrap_i64(r)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = p + base.I64_extend_i32_s(n-c)
	if uint32(c) <= uint32(n) {
		goto e
	}
f:
	m.StepsLeft = b
	return d
b:
	m.StepsLeft = b - 1
	d = Fn10544(m, l0)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	if 0 <= d {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = t
	l = u
	goto c
g:
	m.StepsLeft = b
	return 0
e:
	*(*uint8)(unsafe.Add(a, uint32(c-1))) = uint8(d)
	goto f
}
func Fn10479(m *base.Module, l0 int32) int64 {
	j := m.StepsLeft
	a := m.M
	var z, e, b, aZ, k, l, A, Y, n, Z, B, f, C, D, aa, ab int32
	var ac, E, ad, c, a0, ae, h, i, F, G, af, ag, ah, H, ai, aj int32
	var I, J, K, L, a1, ak, al, a2, o, p, q, r, a3, am, an, a4 int32
	var d, ao, ap, aq, s, ar, a5, t, N, as, a6, u, O, at, a7, v int32
	var au, g, av, aw, P, ax, Q, ay, az, w, a8, R, aA, aB, aC, aD int32
	var aE, x, a9, aF, aG, ba, aH, S int32
	var aI, y, T, aJ, aK, U, aL, bb, bc, bd, aM, aN, aO, be, aP, aQ int64
	var aR, aS, V, aT, W, aU, aV, X, aW, aX, bf, bg, bh, bi, bj, bk int64
	var aY int64
	z = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	aZ = m.G0
	k = aZ - 16
	m.G0 = k
	aI = int64(*(*int32)(unsafe.Add(a, uint32(l0)+20)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 12 <= uint32(l) {
		goto f
	}
	B = l
	y = aI
g:
	f = k + 12
	if uint64(y-2) <= 136 {
		goto h
	}
	T = y - 100
	aJ = 400
	aK = base.I64_div_s(T, aJ)
	U = T - aK*aJ
	ad = base.I32_wrap_i64(U)
	if U < 0 {
		goto i
	}
	c = ad
j:
	if c != 0 {
		goto k
	}
	F = z
	G = 1
l:
	if f != 0 {
		H = G
		ai = F
		aj = z
		goto a
	}
	I = G
	J = F
	K = z
b:
	aL = T*31536000 + base.I64_extend_i32_s(K+(J*24+(base.I32_wrap_i64(U>>63)+base.I32_wrap_i64(aK))*97)-I)*86400 + 946771200
m:
	L = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[166])))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a1 != 0 {
		goto n
	}
	ak = L
o:
	if 1 < B {
		goto p
	}
	al = L
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	bc = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	bd = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	m.G0 = k + 16
	o = e + -16
	p = e + -12
	q = e + -52
	r = e + -8
	if o != 0 {
		goto r
	}
s:
	if p != 0 {
		goto t
	}
u:
	if q != 0 {
		goto v
	}
w:
	if r != 0 {
		goto x
	}
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an != a4 {
		goto z
	}
	aM = 0
A:
	if 0 <= an {
		goto B
	}
	aN = 0
C:
	aO = bd + (aL + base.I64_extend_i32_s(al) + base.I64_extend_i32_s(a2-1)*86400 + bb*3600 + bc*60) - (aN + base.I64_extend_i32_s(am))
	if o != 0 {
		goto D
	}
E:
	if p != 0 {
		goto F
	}
G:
	if q != 0 {
		goto H
	}
I:
	if r != 0 {
		goto J
	}
K:
	be = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	aP = aO + be
	d = e + -48
	ao = 0
	ap = -1
	if uint64(aP-67908586878892801) < 18310926899920143615 {
		S = ap
		goto c
	}
	aQ = aP - 951868800
	aR = 86400
	aS = base.I64_div_s(aQ, aR)
	V = aQ - aS*aR
	aT = 63
	W = V>>(uint(aT)%64) + aS
	aU = 146097
	aV = base.I64_div_s(W, aU)
	X = W - aV*aU
	aq = base.I32_wrap_i64(X)
	if X < 0 {
		goto L
	}
	s = aq
M:
	ar = 36524
	a5 = base.I32_div_u_s(s, ar)
	if uint32(s-146096) < uint32(ar) {
		goto N
	}
	t = a5
O:
	N = t*-36524 + s
	as = 1461
	a6 = base.I32_div_s(N, as)
	if uint32(N-36525) < uint32(as) {
		goto P
	}
	u = a6
Q:
	O = u*-1461 + N
	at = 365
	a7 = base.I32_div_s(O, at)
	if uint32(O-1460) < uint32(at) {
		goto R
	}
	v = a7
S:
	au = 31
	g = v*-365 + O
	if au <= g {
		goto T
	}
	az = g
	w = ao
U:
	a8 = base.B2i32(9 < uint32(w))
	aW = (X>>(uint(aT)%64)+aV)*400 + base.I64_extend_i32_s(u<<2+t*100+v) + base.I64_extend_i32_u(a8)
	if uint64(aW-2147483548) < 18446744069414584320 {
		S = ap
		goto c
	}
	R = 0
	aA = 306
	if g < aA {
		goto V
	}
	aB = g - aA
W:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aB
	aX = base.I64_rem_s(W+3, int64(7))
	aC = base.I32_wrap_i64(aX)
	if aX < 0 {
		goto X
	}
	aD = aC
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az + 1
	aE = base.I32_wrap_i64(V)
	if V < 0 {
		goto Z
	}
	x = aE
aa:
	a9 = base.I32_div_u_s(x, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_wrap_i64(aW) + 100
	aF = 60
	aG = base.I32_div_u_s(x, aF)
	ba = base.I32_rem_u_s(aG, aF)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ba
	if 9 < uint32(w) {
		goto ab
	}
	aH = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH + w
	*(*int32)(unsafe.Add(a, uint32(d))) = x - aG*60
	S = 0
c:
	if 0 <= S {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = 61
	aY = -1
ae:
	m.G0 = b - -64
	m.StepsLeft = j
	return aY
f:
	A = 12
	Y = base.I32_div_s(l, A)
	n = l - Y*A
	if n < 0 {
		goto af
	}
	Z = n
ag:
	B = Z
	y = base.I64_extend_i32_s(Y+n>>31) + aI
	goto g
af:
	Z = n + A
	goto ag
h:
	C = base.I32_wrap_i64(y)
	D = (C - 68) >> 2
	if C&3 == 0 {
		goto ah
	}
	if f == 0 {
		E = D
		goto d
	}
	ab = D
	ac = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	E = ab
d:
	aL = base.I64_extend_i32_s(C*31536000 + E*86400 + 2087447296)
	goto m
ah:
	aa = D - 1
	if f == 0 {
		E = aa
		goto d
	}
	ab = aa
	ac = 1
	goto ai
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	I = H
	J = ai
	K = aj
	goto b
aj:
	af = int32(uint32(i) >> 2)
	ag = 0
	ah = base.B2i32(i&3 == ag)
	if f == ag {
		I = ah
		J = h
		K = af
		goto b
	}
	H = ah
	ai = h
	aj = af
	goto a
i:
	c = ad + 400
	goto j
k:
	if 200 <= c {
		goto ak
	}
	a0 = base.B2i32(99 < c)
	if 99 < c {
		goto al
	}
	ae = c
am:
	h = a0
	i = ae
e:
	if i != 0 {
		goto aj
	}
	F = h
	G = 0
	goto l
ak:
	if !(300 <= uint32(c)) {
		h = 2
		i = c - 200
		goto e
	}
	h = 3
	i = c - 300
	goto e
al:
	ae = c - 100
	goto am
n:
	ak = L + 86400
	goto o
p:
	al = ak
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = 11742710
	goto y
z:
	aM = base.I64_extend_i32_s(a3 - am)
	goto A
B:
	aN = aM
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(r))) = 11742710
	goto K
L:
	s = aq + 146097
	goto M
N:
	t = 3
	goto O
P:
	u = 24
	goto Q
R:
	v = 3
	goto S
T:
	av = g
	aw = au
	P = ao
an:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	ax = P + 1
	Q = av - aw
	ay = int32(*(*int8)(unsafe.Add(a, uint32(P)+uint32(_consts[167]))))
	if ay <= Q {
		av = Q
		aw = ay
		P = ax
		goto an
	}
	az = Q
	w = ax
	goto U
V:
	aB = g + base.B2i32(v == R)&(base.B2i32(t == R)|base.B2i32(u != R)) + 59
	goto W
X:
	aD = aC + 7
	goto Y
Z:
	x = aE + 86400
	goto aa
ab:
	aH = -10
	goto ac
ad:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	aY = aO
	goto ae
}
func Fn10520(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, d, q, r, n, s, t, u, v, g, w, E, e, x, y, o int32
	var F, G, z, H, A int32
	var b, p, B, h, f, C, I, J, K, L, i, j, N, O, k, l int64
	D = m.G0
	d = D - 32
	m.G0 = d
	q = base.I32_wrap_i64(int64(uint64(l2) >> 48))
	r = 32767
	n = q & r
	if n == r {
		k = l1
		l = l2
		goto b
	}
	if n == 0 {
		goto d
	}
	A = 16382
	*(*int32)(unsafe.Add(a, uint32(l3))) = n - A
	k = l1
	l = l2&281474976710655 | base.I64_extend_i32_u(q&32768|A)<<48
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	m.G0 = d + 32
	m.StepsLeft = c
	return
d:
	b = 0
	p = l2 & 9223372036854775807
	B = 9223090561878065152
	if p == B {
		goto e
	}
	s = base.B2i32(uint64(B) < uint64(p))
f:
	if s != 0 {
		v = 1
		goto g
	}
	if l1|b|(p|0) == 0 {
		goto h
	}
	if 0 <= l2&b {
		goto i
	}
	if l2 == b {
		goto j
	}
	u = base.B2i32(b < l2)
k:
	if u != 0 {
		goto l
	}
	v = base.B2i32(l1^b|(l2^b) != 0)
g:
	g = v
a:
	if g == 0 {
		goto m
	}
	m.StepsLeft = c - 1
	Fn10620(m, d, l1, l2, 0, 4645181540655955968)
	a = m.M
	c = m.StepsLeft
	w = d + 16
	h = *(*int64)(unsafe.Add(a, uint32(d)))
	f = *(*int64)(unsafe.Add(a, uint32(d)+8))
	E = m.G0
	e = E - 32
	m.G0 = e
	x = base.I32_wrap_i64(int64(uint64(f) >> 48))
	y = 32767
	o = x & y
	if o == y {
		i = h
		j = f
		goto c
	}
	if o == 0 {
		goto n
	}
	z = 16382
	*(*int32)(unsafe.Add(a, uint32(l3))) = o - z
	i = h
	j = f&281474976710655 | base.I64_extend_i32_u(x&32768|z)<<48
c:
	*(*int64)(unsafe.Add(a, uint32(w))) = i
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = j
	m.G0 = e + 32
	N = *(*int64)(unsafe.Add(a, uint32(d)+24))
	O = *(*int64)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = H - 120
	k = O
	l = N
	goto b
e:
	s = base.B2i32(l1 != b)
	goto f
h:
	g = 0
	goto a
i:
	if l2 == b {
		goto o
	}
	t = base.B2i32(l2 < b)
p:
	if t != 0 {
		goto q
	}
	g = base.B2i32(l1^b|(l2^b) != 0)
	goto a
o:
	t = base.B2i32(uint64(l1) < uint64(b))
	goto p
q:
	g = -1
	goto a
j:
	u = base.B2i32(uint64(b) < uint64(l1))
	goto k
l:
	g = -1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	k = l1
	l = l2
	goto b
n:
	C = 0
	m.StepsLeft = c - 1
	F = Fn10613(m, h, f, C, C)
	a = m.M
	c = m.StepsLeft
	if F != 0 {
		m.StepsLeft = c - 1
		Fn10620(m, e, h, f, 0, 4645181540655955968)
		a = m.M
		c = m.StepsLeft
		I = *(*int64)(unsafe.Add(a, uint32(e)))
		J = *(*int64)(unsafe.Add(a, uint32(e)+8))
		m.StepsLeft = c - 1
		Fn10520(m, e+16, I, J, l3)
		a = m.M
		c = m.StepsLeft
		K = *(*int64)(unsafe.Add(a, uint32(e)+24))
		L = *(*int64)(unsafe.Add(a, uint32(e)+16))
		G = *(*int32)(unsafe.Add(a, uint32(l3)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = G - 120
		i = L
		j = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	i = h
	j = f
	goto c
}
func Fn10530(m *base.Module, l0 float64) float64 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	l := m.M
	var x, j, k, y int32
	var d, h, a, e, n, o, b, p, q, r, f, s, t, c, u, v float64
	var w, g float64
	x = m.G0
	j = x - 16
	m.G0 = j
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if uint32(k) <= 1072243195 {
		if uint32(k) < 1045430272 {
			g = l0
		} else {
			d = base.F64_mul(l0, l0)
			g = base.F64_add(base.F64_mul(base.F64_mul(l0, d), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(base.F64_mul(d, base.F64_mul(d, d)), base.F64_add(base.F64_mul(d, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), l0)
		}
	} else {
		if 2146435072 <= uint32(k) {
			g = base.F64_sub(l0, l0)
		} else {
			m.StepsLeft = i - 1
			y = Fn10509(m, l0, j)
			l = m.M
			i = m.StepsLeft
			h = *(*float64)(unsafe.Add(l, uint32(j)+8))
			a = *(*float64)(unsafe.Add(l, uint32(j)))
			switch y&3 - 1 {
			case 0:
				o = float64(1)
				b = base.F64_mul(a, a)
				p = base.F64_mul(b, float64(0.5))
				q = base.F64_sub(o, p)
				r = base.F64_mul(b, b)
				g = base.F64_add(q, base.F64_add(base.F64_sub(base.F64_sub(o, q), p), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(r, r), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			case 1:
				f = base.F64_mul(a, a)
				s = base.F64_mul(a, f)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(s, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(s, float64(0.16666666666666632)))))
			case 2:
				t = float64(1)
				c = base.F64_mul(a, a)
				u = base.F64_mul(c, float64(0.5))
				v = base.F64_sub(t, u)
				w = base.F64_mul(c, c)
				g = base.F64_neg(base.F64_add(v, base.F64_add(base.F64_sub(base.F64_sub(t, v), u), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(w, w), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			default:
				e = base.F64_mul(a, a)
				n = base.F64_mul(a, e)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(n, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(n, float64(0.16666666666666632))))
			}
		}
	}
	m.G0 = j + 16
	m.StepsLeft = i
	return g
}
func Fn10560(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, e, r, n, s, o, f, t, u, v, p, w, c, x int32
	var q, g, y, z, A, B, h, d, i, C int32
	_ = u
	j = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if j != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = k - 1 | k
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l&8 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = e
	r = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = e + r
	n = 0
e:
	if n != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	o = s
f:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(o-f) < uint32(l1) {
		goto g
	}
	p = 0
	w = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	if base.B2i32(l1 == p)|base.B2i32(w < p) != 0 {
		h = l0
		d = l1
		i = f
		goto b
	}
	c = 0
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+(l0+l1)-1))))
	if x == 10 {
		goto i
	}
	q = c - 1
	if l1+q != 0 {
		c = q
		goto h
	}
	h = l0
	d = l1
	i = f
b:
	if d != 0 {
		goto j
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = C + d
a:
	m.StepsLeft = b
	return
c:
	o = j
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l | 32
	n = -1
	goto e
g:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, l1)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v == 0 {
		m.StepsLeft = b
		return
	}
l:
	m.StepsLeft = b
	return
i:
	g = l1 + c
	y = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto l
	}
	if uint32(z) < uint32(g) {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	h = l0 + g
	d = 0 - c
	i = B
	goto b
j:
	base.MemoryCopy(m, i, h, d)
	goto k
}
func Fn10603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var t, c, e, u, f, g, n, v, o, p, q, h, i, w, j, r int32
	var k, l, s, x int32
	var d int64
	t = m.G0
	c = t - 32
	d = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(b, uint32(c))) = d
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if e == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if u != 0 {
		goto c
	}
	l = 0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = l + 1
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0+l))))
	if x == e {
		l = s
		goto d
	}
	m.StepsLeft = a
	return s - 1
b:
	m.StepsLeft = a
	return 0
c:
	f = l1 + 1
	g = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	n = c + int32(uint32(g)>>3)&28
	v = *(*int32)(unsafe.Add(b, uint32(n)))
	o = 1
	*(*int32)(unsafe.Add(b, uint32(n))) = int32(int64(v) | int64(o<<(uint(g)%32)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if p != 0 {
		f = f + o
		g = p
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if q == 0 {
		k = l0
		goto a
	}
	h = l0
	i = q
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(c+int32(uint32(i)>>3)&28)))
	if int32(uint32(w)>>(uint(i)%32))&1 == 0 {
		k = h
		goto a
	}
	j = h + 1
	r = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if r != 0 {
		h = j
		i = r
		goto f
	}
	k = j
a:
	m.StepsLeft = a
	return k - l0
}
func Fn10613(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var d, e, f, g, h, a int32
	var b, i, c, j int64
	d = 1
	b = l1 & 9223372036854775807
	i = 9223090561878065152
	if b == i {
		goto b
	}
	e = base.B2i32(uint64(i) < uint64(b))
c:
	if e != 0 {
		a = d
		goto a
	}
	c = l3 & 9223372036854775807
	j = 9223090561878065152
	if c == j {
		goto d
	}
	f = base.B2i32(uint64(j) < uint64(c))
e:
	if f != 0 {
		a = d
		goto a
	}
	if l0|l2|(b|c) == 0 {
		goto f
	}
	if 0 <= l1&l3 {
		goto g
	}
	if l1 == l3 {
		goto h
	}
	h = base.B2i32(l3 < l1)
i:
	if h != 0 {
		goto j
	}
	a = base.B2i32(l0^l2|(l1^l3) != 0)
a:
	return a
b:
	e = base.B2i32(l0 != 0)
	goto c
d:
	f = base.B2i32(l2 != 0)
	goto e
f:
	return 0
g:
	if l1 == l3 {
		goto k
	}
	g = base.B2i32(l1 < l3)
l:
	if g != 0 {
		goto m
	}
	return base.B2i32(l0^l2|(l1^l3) != 0)
k:
	g = base.B2i32(uint64(l0) < uint64(l2))
	goto l
m:
	return -1
h:
	h = base.B2i32(uint64(l2) < uint64(l0))
	goto i
j:
	return -1
}
func Fn10617(m *base.Module, l0 int32, l1 float64) {
	c := m.M
	var n, h, a, i, o, p, q, j, k, r, s, d, e, f int64
	var t, b, l, g int32
	n = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	h = base.I64_reinterpret_f64(l1)
	a = h & 4503599627370495
	i = int64(uint64(h)>>52) & 2047
	if base.B2i32(i == n) == 0 {
		if i != 2047 {
			d = i + 15360
			e = int64(uint64(a) >> 4)
			f = a << 60
		} else {
			d = 32767
			e = int64(uint64(a) >> 4)
			f = a << 60
		}
	} else {
		if a == 0 {
			o = 0
			d = o
			e = n
			f = o
		} else {
			p = 0
			l = base.I32_wrap_i64(base.I64_clz(a))
			g = l + 49
			if g&64 != 0 {
				j = 0
				k = a << (uint(base.I64_extend_i32_u(l+-15)) % 64)
			} else {
				if g == 0 {
					j = a
					k = p
				} else {
					q = base.I64_extend_i32_u(g)
					j = a << (uint(q) % 64)
					k = p<<(uint(q)%64) | int64(uint64(a)>>(uint(base.I64_extend_i32_u(64-g))%64))
				}
			}
			*(*int64)(unsafe.Add(c, uint32(b))) = j
			*(*int64)(unsafe.Add(c, uint32(b)+8)) = k
			r = *(*int64)(unsafe.Add(c, uint32(b)+8))
			s = *(*int64)(unsafe.Add(c, uint32(b)))
			d = base.I64_extend_i32_u(15372 - l)
			e = r ^ 281474976710656
			f = s
		}
	}
	*(*int64)(unsafe.Add(c, uint32(l0))) = f
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = h&int64(-9223372036854775807-1) | d<<48 | e
	m.G0 = b + 16
	return
}
func Fn10755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, i, j, k, l, n, o, p, g, h, d, q, r, s int32
	var t, u, v, w int32
	_ = i
	*(*int32)(unsafe.Add(b, uint32(l0)+76)) = l1
	c = l1
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != l2 {
		goto g
	}
	m.StepsLeft = a - 1
	i = Fn6744(m, l0, l2)
	b = m.M
	a = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	m.StepsLeft = a
	return l2
h:
	u = *(*int32)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[168])))
	if u == 255 {
		goto i
	}
	c = c + 1
	goto f
b:
	m.StepsLeft = a - 1
	k = Fn6744(m, l0, c)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	o = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	p = *(*int32)(unsafe.Add(b, uint32(l0)+100))
	g = o + p
	if n-g != 6 {
		goto d
	}
	h = 6
	d = 0
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if d != h {
		goto k
	}
l:
	if base.B2i32(uint32(h) <= uint32(d)) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l4
	m.StepsLeft = a
	return c
e:
	if e == 62 {
		goto b
	}
	if e != 47 {
		goto h
	}
	goto b
m:
	if int32(1)<<(uint(f)%32)&8388635 != 0 {
		goto b
	}
	goto e
g:
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	f = e - 9
	if uint32(f) <= 23 {
		goto m
	}
	goto e
a:
	m.StepsLeft = a
	return 0
d:
	*(*int32)(unsafe.Add(b, uint32(l0))) = l3
	m.StepsLeft = a
	return c
k:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g+d))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[125]))))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[169]))))
	t = int32(*(*uint8)(unsafe.Add(b, uint32(s)+uint32(_consts[125]))))
	if r == t {
		d = d + 1
		goto j
	}
	goto l
i:
	m.StepsLeft = a - 1
	v = Fn6744(m, l0, c)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = l3
	m.StepsLeft = a
	return c
}
