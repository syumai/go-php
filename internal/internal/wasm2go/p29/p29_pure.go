package p29

import (
	base "github.com/syumai/go-php/internal/internal/wasm2go/base"
	_ "github.com/syumai/go-php/internal/internal/wasm2go/p28"
	"unsafe"
)

func Fn214(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, B, c, e, C, j, f, k, l, D, E, F, n, g, o, p int32
	var G, H, q, r, I, s, h, J, t, u, K, L, N, O, P, Q int32
	var R, i, S, v, w, T, U, V, W, X, Y, x, y, z, A, Z int32
	_, _ = K, T
	d = 0
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e) < 3 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3420(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	x = 1
	y = d
	z = j
	A = j
h:
	m.StepsLeft = b - 1
	Fn3421(m, x, y, 0, z, A)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	m.G0 = c + 32
	m.StepsLeft = b
	return
g:
	if e == 0 {
		goto b
	}
	f = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == 6 {
		goto i
	}
	l = 1
	if k == l {
		n = 0
		goto d
	}
	m.StepsLeft = b - 1
	D = Fn3453(m, f, c+28, 1)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto e
	}
	q = l
	r = f
j:
	x = 9
	y = q
	z = 5
	A = r
	goto h
a:
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if h != 0 {
		goto k
	}
	u = 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(O)+108))
	m.StepsLeft = b - 1
	Fn3555(m, L, N, P, c+8)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if R != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i != 0 {
		goto m
	}
	w = 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+316))
	m.StepsLeft = b - 1
	Fn3555(m, U, V, X, c+8)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	goto b
o:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	s = I
	goto f
e:
	if e != 2 {
		goto b
	}
	g = l0 + 64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if o == 6 {
		goto o
	}
	if o == 1 {
		s = 0
		goto f
	}
	p = 2
	m.StepsLeft = b - 1
	G = Fn3453(m, g, c+24, p)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto b
	}
	q = p
	r = g
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	goto e
i:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	n = F
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if J&64 != 0 {
		goto p
	}
	t = 262
q:
	u = t
	goto l
p:
	t = 6
	goto q
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if S&64 != 0 {
		goto r
	}
	v = 262
s:
	w = v
	goto n
r:
	v = 6
	goto s
}
func Fn222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, f, e, w, x, y, z, A, i, l, B, n, C, D, E, F int32
	var c, o, p, G, g, q, H, I, J, K, d, r, s, t, L, j int32
	var N, O, k, h, P, Q, R, u int32
	_ = Q
	v = m.G0
	f = v - 16
	m.G0 = f
	e = l3 & 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		goto c
	}
	if e == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn5420(m, 44)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = x
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	l = 8
	m.StepsLeft = b - 1
	Fn5199(m, i, l, l, e)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	n = l2*24 + 32
	if e == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	C = Fn5420(m, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = C
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = o & 64
	if e != int32(uint32(o)>>7)&1 {
		goto h
	}
	if p != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G + 1
b:
	j = l1
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	N = Fn5184(m, j, e)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	k = l2
	h = c + 48
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	m.StepsLeft = b - 1
	Q = Fn5240(m, P, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = f + 16
	m.StepsLeft = b
	return c
d:
	m.StepsLeft = b - 1
	z = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		i = z
		goto e
	}
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	E = Fn5415(m, n)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
	goto g
l:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = g&-8 + 24
	if e == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	H = Fn5420(m, q)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
	r = 150
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	t = d + 16
	if g == s {
		goto o
	}
	base.MemoryCopy(m, t, l1+16, g)
o:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(t+g))) = uint8(L)
	j = d
	goto i
h:
	if p == 0 {
		goto l
	}
	goto b
m:
	m.StepsLeft = b - 1
	J = Fn5415(m, q)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J
	r = 22
	goto n
k:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(h+-16))) = u
	k = k + -1
	h = h + 24
	goto j
}
func Fn234(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, s, t, j, u, k, v, w, f, x, y, l, z, g, A, B int32
	var n, C, d, D, E, o, F, G, H, I, J, h, K, L, p, i int32
	var N, O, q, e, P, Q, r, R, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if s&1 != 0 {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if t == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	k = u + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5094(m, v)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if f == 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if x&64 != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	l = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if A&64 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	n = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&64 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	o = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5251(m, d)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&128 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn5097(m, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == 0 {
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if K&64 != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	p = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	if p == 0 {
		m.StepsLeft = b - 1
		Fn7239(m, h)
		a = m.M
		b = m.StepsLeft
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i == 0 {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if N&64 != 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	q = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q == 0 {
		m.StepsLeft = b - 1
		Fn7239(m, i)
		a = m.M
		b = m.StepsLeft
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e == 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if P&64 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5251(m, e)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&128 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn7239(m, e)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn384(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, l, u, v, n, L, N, w, O, x, P, g, h, o, p int32
	var i, j, d, k, e, f, Q, R, S, T, y, z, q, A, B, C int32
	var D, U, r, V, E, W, F, X, Y, Z, G, H, I, s, t, aa int32
	var J int32
	_ = Y
	K = m.G0
	c = K - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u != 0 {
		C = u
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if n&1 == 0 {
		w = n
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	N = *(*int32)(unsafe.Add(a, uint32(L+n)))
	w = N
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if O == 1 {
		goto f
	}
	x = 11164416
g:
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	g = 2
	h = w + P<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	o = h + l<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	p = 11164220
	i = 0
	j = o
	d = h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(p)))
	if k != 0 {
		goto h
	}
	e = o
	f = j + -4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(e) {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	e = e + 4
	f = f + -4
	goto i
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	D = 2
	U = *(*int32)(unsafe.Add(a, uint32(l1+l<<(uint(D)%32))))
	if U == D {
		H = C
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if V == 1 {
		goto l
	}
	E = r + 56
m:
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	F = 4
	X = *(*int32)(unsafe.Add(a, uint32(r)+44))
	Y = 332
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l0+W<<(uint(F)%32)+X<<(uint(F)%32)+32))) = Z
	*(*int32)(unsafe.Add(a, _consts[5])) = l0
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G == 2 {
		goto a
	}
	H = G
k:
	I = H
	s = l<<2 + -4
	t = l1 + 4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	if s == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if J != 0 {
		I = J
		s = s + -4
		t = t + 4
		goto n
	}
	goto a
f:
	x = 11164420
	goto g
j:
	if i&1 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B == 3 {
		goto a
	}
	C = B
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32, int32))(m, c+8, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		z = i
		q = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	z = 1
	q = d + 4
p:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == 0 {
		p = k
		i = z
		d = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	p = k
	i = 1
	j = j + 4
	d = q
	goto c
d:
	m.StepsLeft = b
	return
l:
	E = l0 + 28
	goto m
}
func Fn403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, c, ab, ac, ad, ae, B, af, ag, ah, C, d, ai, aj, ak, al int32
	var D, am, E, an, F, G, g, ao, ap, o, H, aq, ar, p, q, as int32
	var I, r, J, h, i, at, K, au, av, L, s, N, t, O, u, P int32
	var aw, ax, ay, az, v, aA, aB, Q, aC, R, S, aD, aE, j, e, T int32
	var aF, aG, w, x, aH, U, y, V, k, l, aI, W, aJ, aK, X, z int32
	var Y, A, Z, n, aL, aM, aN, aO, aP, f int32
	_, _ = aq, aF
	aa = m.G0
	c = aa - 32
	m.G0 = c
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ab != 2 {
		goto e
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	if ac&16 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	ad = Fn3467(m, l1)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		f = -1
		goto b
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if B == 0 {
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if af != 2 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+B)))
	C = ah + 12
o:
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	if d == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	if ai != 4 {
		goto q
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aj&4 == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(ak) <= uint32(l2) {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = al + l2<<4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if am != 0 {
		o = D
		goto h
	}
g:
	o = 0
h:
	u = o
s:
	if u != 0 {
		goto t
	}
p:
	if l4 == 0 {
		goto u
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	f = P
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
a:
	m.StepsLeft = b
	return 0
f:
	C = l1 + 308
	goto o
t:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if aB&1 == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if Q == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	R = *(*int32)(unsafe.Add(a, uint32(aC+Q)))
	if R == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if S != 0 {
		j = S
		goto j
	}
v:
	m.StepsLeft = b - 1
	aD = Fn3464(m, l1)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	j = aD
j:
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if T != 0 {
		w = T
		goto w
	}
	m.StepsLeft = b - 1
	aF = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = aG
w:
	x = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+12))
	U = *(*int32)(unsafe.Add(a, uint32(x+(aH|w)<<2)))
	if U == -1 {
		goto k
	}
	y = x + U
	V = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if V == e {
		A = y
		goto l
	}
	k = y
	l = V
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aI != w {
		goto c
	}
	if l == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if W != aJ {
		goto c
	}
	m.StepsLeft = b - 1
	aK = Fn7207(m, l+16, e+16, W)
	a = m.M
	b = m.StepsLeft
	if aK == 0 {
		A = k
		goto l
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if X == -1 {
		goto k
	}
	z = x + X
	Y = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if Y != e {
		k = z
		l = Y
		goto x
	}
	A = z
l:
	Z = A
y:
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if aL != 11 {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)+24))
	m.StepsLeft = b - 1
	aN = Fn4814(m, n, aM)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == -1 {
		f = -1
		goto b
	}
z:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP
	f = 0
	goto b
q:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H != 0 {
		p = H
		goto A
	}
	m.StepsLeft = b - 1
	aq = Fn5285(m, l3)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = ar
A:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	as = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(q+(as|p)<<2)))
	if I == -1 {
		goto m
	}
	r = q + I
	J = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if J == l3 {
		t = r
		goto n
	}
	h = r
	i = J
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if at != p {
		goto d
	}
	if i == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if K != au {
		goto d
	}
	m.StepsLeft = b - 1
	av = Fn7207(m, i+16, l3+16, K)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		t = h
		goto n
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L == -1 {
		goto m
	}
	s = q + L
	N = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if N != l3 {
		h = s
		i = N
		goto B
	}
	t = s
n:
	O = t
C:
	u = O
	goto s
r:
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = E + (an|l2)<<2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == -1 {
		goto g
	}
	g = E + G
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ao != l2 {
		goto E
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ap == 0 {
		o = g
		goto h
	}
E:
	F = g + 12
	goto D
m:
	O = 0
	goto C
u:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	if aw != 4 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax + 16
	m.StepsLeft = b - 1
	Fn5355(m, 8431328, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	f = -1
	goto b
F:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3 + v
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = az + v
	m.StepsLeft = b - 1
	Fn5355(m, 8431372, c+v)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = -1
	goto b
i:
	j = l1 + 128
	goto j
k:
	Z = 0
	goto y
}
func Fn412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, d, s, t, u, v, w, e, x, y, z, f, g, A, h, B int32
	var C, D, E, F, G, H, i, j, b, I, k, J, K, l, n, o int32
	var L, p, q, N, O int32
	var P int64
	_, _, _ = v, D, G
	r = m.G0
	d = r - 16
	m.G0 = d
	if l2 != 0 {
		goto d
	}
	i = 76
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 11
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = c - 1
	b = Fn5420(m, i)
	a = m.M
	c = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	k = 64
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 777
	*(*int64)(unsafe.Add(a, uint32(b))) = 940597837825
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 274877906944
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K&k != 0 {
		goto f
	}
	l = 262
g:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	if J&64 != 0 {
		goto h
	}
	n = 262
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	o = 0
	if l2 == o {
		p = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = P
	p = b + 76
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	m.StepsLeft = c - 1
	q = Fn3554(m, l0, l1, d, 1, 0)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = O | 64
	m.G0 = d + 16
	m.StepsLeft = c
	return
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if s != 6 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if u&64 != 0 {
		goto b
	}
	m.StepsLeft = c - 1
	v = Fn4884(m, l2)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if e == 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if x != 2 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, uint32(y+e)))
	f = z + 12
k:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A&64 != 0 {
		goto l
	}
	h = 262
m:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if B != 4 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	D = Fn5239(m, g, C, d)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
o:
	i = 100
	goto e
a:
	m.StepsLeft = c
	return
c:
	f = l0 + 308
	goto k
l:
	h = 6
	goto m
n:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = c - 1
	G = Fn5228(m, g, F, d)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto o
f:
	l = 6
	goto g
h:
	n = 6
	goto i
}
func Fn447(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, n, h, i, v, w, x, o, y, p, z, A, q, j, k int32
	var r, B, C, D, g, E, F, s, G, e, H, I, t, J, f, K int32
	var L, u, N, O, P, Q, R, S, T, U, V, l, W, X, Y int32
	c = l0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto b
	}
	d = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if uint32(d) < 256 {
		goto g
	}
	n = 8
	h = int32(uint32(d)>>(uint(n)%32)) + -1
	i = c + 12
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if h == 0 {
		l = c + n
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn447(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = h + -1
	i = i + 4
	goto h
b:
	m.StepsLeft = a
	return
i:
	X = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn3008(m, X)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
c:
	W = *(*int32)(unsafe.Add(b, uint32(l)))
	c = W
	goto f
g:
	if d != 64 {
		goto j
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c)+17)))
	if x == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(c)+8))
	y = *(*int32)(unsafe.Add(b, uint32(o)))
	p = y + -1
	*(*int32)(unsafe.Add(b, uint32(o))) = p
	if p != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5094(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		m.StepsLeft = a
		return
	}
a:
	m.StepsLeft = a
	return
j:
	if uint32(d) < 128 {
		goto k
	}
	q = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if q == 0 {
		goto b
	}
	j = c + 16
	k = 1
	r = q
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(r) <= uint32(k) {
		l = c + 12
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a - 1
	Fn447(m, B)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, uint32(c)+8))
	j = j + 4
	k = k + 1
	r = D
	goto l
k:
	switch d + -65 {
	case 0:
		goto m
	case 1:
		goto i
	default:
	}
	if uint32(d) < 68 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if e == 0 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if H&64 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(b, uint32(e)))
	t = I + -1
	*(*int32)(unsafe.Add(b, uint32(e))) = t
	if t != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if f == 0 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if K&64 != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(b, uint32(f)))
	u = L + -1
	*(*int32)(unsafe.Add(b, uint32(f))) = u
	if u != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn5416(m, f)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	O = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn447(m, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn447(m, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	Fn447(m, S)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	Fn447(m, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = c + 40
	goto c
m:
	g = *(*int32)(unsafe.Add(b, uint32(c)+8))
	E = int32(*(*uint8)(unsafe.Add(b, uint32(g)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(b, uint32(g)))
	s = F + -1
	*(*int32)(unsafe.Add(b, uint32(g))) = s
	if s != 0 {
		goto b
	}
	m.StepsLeft = a - 1
	Fn5416(m, g)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = a
	return
}
func Fn457(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, q, d, L, e, N, r, O, s, t, u, v, P, Q, R int32
	var S, T, U, f, w, g, V, h, W, x, X, y, z, A, B, Y int32
	var Z, aa, ab, ac, i, C, j, ad, k, ae, D, af, E, F, G, H int32
	var ag, ah, ai, aj, I, ak, al, am, l, an, n, ao, o, ap, aq, J int32
	var p, ar, as int32
	var at, au int64
	_, _ = P, ag
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if K == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto c
	}
	e = 9
d:
	m.StepsLeft = b - 1
	Fn5447(m, l0, e)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = r
	t = e
	u = O
e:
	v = s + u
	P = 0
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	*(*uint8)(unsafe.Add(a, uint32(v)+24)) = uint8(Q)
	at = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = at
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = t
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	Fn464(m, l0, S, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if U == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto g
	}
	h = 12
h:
	m.StepsLeft = b - 1
	Fn5447(m, l0, h)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = x
	z = h
	A = X
i:
	B = y + A
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = Z
	au = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = au
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = z
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	Fn451(m, l0, ab, Y, l2)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		goto j
	}
	k = 3
k:
	m.StepsLeft = b - 1
	Fn5447(m, l0, k)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = D
	F = k
	G = af
l:
	H = E + G
	ag = 0
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	*(*uint8)(unsafe.Add(a, uint32(H)+18)) = uint8(ah)
	ai = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = F
	I = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b - 1
	Fn455(m, l0, ak, l2+I)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn456(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		o = I
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = an + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(ao) {
		J = l
		p = n
		goto n
	}
	o = n
m:
	m.StepsLeft = b - 1
	Fn5447(m, l0, o)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = aq
	p = o
n:
	ar = 125
	*(*uint8)(unsafe.Add(a, uint32(J+p+15))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = p
	m.StepsLeft = b
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = q + 9
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) < uint32(L) {
		s = c
		t = d
		u = q
		goto e
	}
	e = d
	goto d
a:
	m.StepsLeft = b
	return
g:
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = w + 12
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(g) < uint32(V) {
		y = f
		z = g
		A = w
		goto i
	}
	h = g
	goto h
j:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = C + 3
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(ad) {
		E = i
		F = j
		G = C
		goto l
	}
	k = j
	goto k
}
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, E, k, f, n, o, h, p, c, q, r, g, i, j, s, t int32
	var d, u, v, F, w, x, G, y, H, I, z, J, A, K, L, B int32
	var N, O, l, C, P, Q, D int32
	m.StepsLeft = a - 1
	e = Fn5415(m, l1&-8+24)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = l1
	k = 0
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	f = e + 16
	n = l0
	o = l1
	h = k
	p = k
	c = k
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
	if j == 1 {
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if s != 61 {
		goto k
	}
	t = 1
	q = i + t
	r = 0 - j
	g = g + t
	goto h
d:
	m.StepsLeft = a
	return 0
e:
	D = 1
	i = i + D
	j = j + D
	goto i
b:
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = c
	Q = 0
	*(*uint8)(unsafe.Add(b, uint32(f+c))) = uint8(Q)
	m.StepsLeft = a
	return e
a:
	m.StepsLeft = a - 1
	Fn5416(m, e)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	m.StepsLeft = a
	return 0
j:
	if l2 == 0 {
		goto l
	}
	if h&3 == 1 {
		goto a
	}
l:
	if l2 == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	if 2 < uint32(g) {
		goto a
	}
	if (g+h)&3 == 0 {
		goto b
	}
	goto a
k:
	d = int32(*(*int16)(unsafe.Add(b, uint32(s<<1)+uint32(_consts[12]))))
	if l2 != 0 {
		goto m
	}
	if -1 < d {
		goto n
	}
	goto e
f:
	switch h & 3 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	}
	F = d << 2
	*(*uint8)(unsafe.Add(b, uint32(f+c))) = uint8(F)
	l = c
c:
	C = 1
	n = i + C
	o = 0 - j
	h = h + C
	p = v
	c = l
	goto g
n:
	v = g
	goto f
m:
	if d == -1 {
		goto e
	}
	if d == -2 {
		goto a
	}
	u = 0
	if g == u {
		v = u
		goto f
	}
	goto a
q:
	B = f + c
	N = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	O = N | d
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(O)
	l = c + 1
	goto c
p:
	z = c + 1
	J = d << 6
	*(*uint8)(unsafe.Add(b, uint32(f+z))) = uint8(J)
	A = f + c
	K = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	L = K | int32(uint32(d)>>2)
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(L)
	l = z
	goto c
o:
	w = c + 1
	x = 4
	G = d << (uint(x) % 32)
	*(*uint8)(unsafe.Add(b, uint32(f+w))) = uint8(G)
	y = f + c
	H = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	I = H | int32(uint32(d)>>(uint(x)%32))
	*(*uint8)(unsafe.Add(b, uint32(y))) = uint8(I)
	l = w
	goto c
}
func Fn638(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	a := m.M
	var R, h, u, aC, S, T, aD, U, v, aE, aF, aG, aH, V, i, w int64
	var aI, W, X, aJ, Y, x, aK, aL, aM, aN, Z, j, y, aO, aa, ab int64
	var aP, ac, z, aQ, aR, aS, aT, ad, k, A, aU, ae, af, aV, ag, B int64
	var aW, aX, aY, aZ, ah, l, C, a0, ai, aj, a1, ak, D, a2, a3, a4 int64
	var a5, al, r, E, a6, am, an, a7, ao, F, a8, a9, ba, bb, ap, aq int64
	var ar, G, s, n, bc, bd, be, bf, as, H, at, I, J, au, K, L int64
	var t, bg, bh, bi, bj, av, aw, o, N, bk, ax, ay, bl, az, O, bm int64
	var bn, bo, bp int64
	var p, c, d, e, g, b, bq, q, aA, P, br, bs, aB, Q int32
	R = 0
	h = 1000000
	p = l1 + 48
	c = l1 + 40
	u = *(*int64)(unsafe.Add(a, uint32(p)))
	if R <= u {
		v = u
		goto d
	}
	aC = *(*int64)(unsafe.Add(a, uint32(c)))
	S = -1
	T = base.I64_div_s(R+(u^S), h)
	*(*int64)(unsafe.Add(a, uint32(c))) = aC + (T ^ S)
	aD = *(*int64)(unsafe.Add(a, uint32(p)))
	U = (T+1)*h + aD
	*(*int64)(unsafe.Add(a, uint32(p))) = U
	v = U
d:
	if v < h {
		goto e
	}
	aE = *(*int64)(unsafe.Add(a, uint32(c)))
	aF = base.I64_div_u_s(v, h)
	*(*int64)(unsafe.Add(a, uint32(c))) = aE + aF
	aG = *(*int64)(unsafe.Add(a, uint32(p)))
	aH = base.I64_rem_s(aG, h)
	*(*int64)(unsafe.Add(a, uint32(p))) = aH
e:
	V = 0
	i = 60
	d = l1 + 32
	w = *(*int64)(unsafe.Add(a, uint32(c)))
	if V <= w {
		x = w
		goto f
	}
	aI = *(*int64)(unsafe.Add(a, uint32(d)))
	W = -1
	X = base.I64_div_s(V+(w^W), i)
	*(*int64)(unsafe.Add(a, uint32(d))) = aI + (X ^ W)
	aJ = *(*int64)(unsafe.Add(a, uint32(c)))
	Y = (X+1)*i + aJ
	*(*int64)(unsafe.Add(a, uint32(c))) = Y
	x = Y
f:
	if x < i {
		goto g
	}
	aK = *(*int64)(unsafe.Add(a, uint32(d)))
	aL = base.I64_div_u_s(x, i)
	*(*int64)(unsafe.Add(a, uint32(d))) = aK + aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)))
	aN = base.I64_rem_s(aM, i)
	*(*int64)(unsafe.Add(a, uint32(c))) = aN
g:
	Z = 0
	j = 60
	e = l1 + 24
	y = *(*int64)(unsafe.Add(a, uint32(d)))
	if Z <= y {
		z = y
		goto h
	}
	aO = *(*int64)(unsafe.Add(a, uint32(e)))
	aa = -1
	ab = base.I64_div_s(Z+(y^aa), j)
	*(*int64)(unsafe.Add(a, uint32(e))) = aO + (ab ^ aa)
	aP = *(*int64)(unsafe.Add(a, uint32(d)))
	ac = (ab+1)*j + aP
	*(*int64)(unsafe.Add(a, uint32(d))) = ac
	z = ac
h:
	if z < j {
		goto i
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(e)))
	aR = base.I64_div_u_s(z, j)
	*(*int64)(unsafe.Add(a, uint32(e))) = aQ + aR
	aS = *(*int64)(unsafe.Add(a, uint32(d)))
	aT = base.I64_rem_s(aS, j)
	*(*int64)(unsafe.Add(a, uint32(d))) = aT
i:
	ad = 0
	k = 24
	g = l1 + 16
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	if ad <= A {
		B = A
		goto j
	}
	aU = *(*int64)(unsafe.Add(a, uint32(g)))
	ae = -1
	af = base.I64_div_s(ad+(A^ae), k)
	*(*int64)(unsafe.Add(a, uint32(g))) = aU + (af ^ ae)
	aV = *(*int64)(unsafe.Add(a, uint32(e)))
	ag = (af+1)*k + aV
	*(*int64)(unsafe.Add(a, uint32(e))) = ag
	B = ag
j:
	if B < k {
		goto k
	}
	aW = *(*int64)(unsafe.Add(a, uint32(g)))
	aX = base.I64_div_u_s(B, k)
	*(*int64)(unsafe.Add(a, uint32(g))) = aW + aX
	aY = *(*int64)(unsafe.Add(a, uint32(e)))
	aZ = base.I64_rem_s(aY, k)
	*(*int64)(unsafe.Add(a, uint32(e))) = aZ
k:
	ah = 0
	l = 12
	b = l1 + 8
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	if ah <= C {
		D = C
		goto l
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	ai = -1
	aj = base.I64_div_s(ah+(C^ai), l)
	*(*int64)(unsafe.Add(a, uint32(l1))) = a0 + (aj ^ ai)
	a1 = *(*int64)(unsafe.Add(a, uint32(b)))
	ak = (aj+1)*l + a1
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	D = ak
l:
	if D < l {
		goto m
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a3 = base.I64_div_u_s(D, l)
	*(*int64)(unsafe.Add(a, uint32(l1))) = a2 + a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)))
	a5 = base.I64_rem_s(a4, l)
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
m:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	al = 1
	r = 12
	q = l0 + 8
	E = *(*int64)(unsafe.Add(a, uint32(q)))
	if al <= E {
		F = E
		goto n
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)))
	am = -1
	an = base.I64_div_s(al+(E^am), r)
	*(*int64)(unsafe.Add(a, uint32(l0))) = a6 + (an ^ am)
	a7 = *(*int64)(unsafe.Add(a, uint32(q)))
	ao = (an+1)*r + a7
	*(*int64)(unsafe.Add(a, uint32(q))) = ao
	F = ao
n:
	if F < 13 {
		goto o
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	a9 = base.I64_div_u_s(F, r)
	*(*int64)(unsafe.Add(a, uint32(l0))) = a8 + a9
	ba = *(*int64)(unsafe.Add(a, uint32(q)))
	bb = base.I64_rem_s(ba, r)
	*(*int64)(unsafe.Add(a, uint32(q))) = bb
o:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int64)(unsafe.Add(a, uint32(l0)))
	if bq == 0 {
		goto p
	}
	G = ap
	s = aq
	n = ar
q:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if -1 < G {
		goto a
	}
	if n&3 != 0 {
		goto r
	}
	bc = base.I64_rem_s(n, int64(400))
	aA = 9004320
	bd = base.I64_rem_s(n, int64(100))
	if bd != 0 {
		P = aA
		goto b
	}
	if bc == 0 {
		P = aA
		goto b
	}
r:
	P = 9004384
b:
	be = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = be + -1
	bf = int64(*(*int32)(unsafe.Add(a, uint32(P+base.I32_wrap_i64(s)<<2))))
	as = G + bf
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	H = s + 1
	br = base.B2i32(12 < H)
	if 12 < H {
		goto s
	}
	at = H
t:
	G = as
	s = at
	n = n + base.I64_extend_i32_u(br)
	goto q
a:
	aw = 0
	o = 12
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	if aw <= N {
		O = N
		goto u
	}
	bk = *(*int64)(unsafe.Add(a, uint32(l1)))
	ax = -1
	ay = base.I64_div_s(aw+(N^ax), o)
	*(*int64)(unsafe.Add(a, uint32(l1))) = bk + (ay ^ ax)
	bl = *(*int64)(unsafe.Add(a, uint32(b)))
	az = (ay+1)*o + bl
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	O = az
u:
	if O < o {
		goto v
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	bn = base.I64_div_u_s(O, o)
	*(*int64)(unsafe.Add(a, uint32(l1))) = bm + bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)))
	bp = base.I64_rem_s(bo, o)
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
v:
	m.StepsLeft = f
	return
p:
	I = ap
	J = aq
	au = ar
w:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if -1 < I {
		goto a
	}
	K = J + -1
	bs = base.B2i32(K < 1)
	if K < 1 {
		goto x
	}
	L = K
y:
	t = au - base.I64_extend_i32_u(bs)
	if t&3 != 0 {
		goto z
	}
	bg = base.I64_rem_s(t, int64(400))
	aB = 9004320
	bh = base.I64_rem_s(t, int64(100))
	if bh != 0 {
		Q = aB
		goto c
	}
	if bg == 0 {
		Q = aB
		goto c
	}
z:
	Q = 9004384
c:
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi + -1
	bj = int64(*(*int32)(unsafe.Add(a, uint32(Q+base.I32_wrap_i64(L)<<2))))
	av = I + bj
	*(*int64)(unsafe.Add(a, uint32(g))) = av
	I = av
	J = L
	au = t
	goto w
s:
	at = s + -11
	goto t
x:
	L = J + 11
	goto y
}
func Fn736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var t, c, i, h, d, u, e, J, K, L, N, O, P, Q, R, f int32
	var S, v, j, T, w, k, U, x, l, V, y, n, W, z, o, X int32
	var A, B, Y, C, Z, aa, ab, ac, g, D, ad, p, q, r, E, F int32
	var G, H, I, s, ae, af int32
	t = 0
	c = 5381
	i = t
	h = t
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l0 + i
	u = l1 + h
	if !(uint32(u) < 8) {
		e = 33
		J = int32(*(*int8)(unsafe.Add(a, uint32(d))))
		K = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
		L = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
		N = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
		O = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
		P = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
		Q = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
		R = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
		c = (((((((c*e+J)*e+K)*e+L)*e+N)*e+O)*e+P)*e+Q)*e + R
		i = i + 8
		h = h + -8
		goto h
	}
	f = l0 - h
	switch u {
	default:
		C = c
	case 1:
		goto i
	case 2:
		z = c
		o = f
		goto a
	case 3:
		goto j
	case 4:
		x = c
		l = f
		goto b
	case 5:
		goto k
	case 6:
		v = c
		j = f
		goto c
	case 7:
		goto l
	}
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = base.I32_rem_u_s(C|-2147483648, aa)
	ac = *(*int32)(unsafe.Add(a, uint32(Z+ab<<2)))
	g = ac
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D != 0 {
		goto o
	}
	m.StepsLeft = b
	return -1
d:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	C = A*33 + Y
	goto m
a:
	X = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	A = z*33 + X
	B = o + 1
	goto d
e:
	W = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	z = y*33 + W
	o = n + 1
	goto a
b:
	V = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	y = x*33 + V
	n = l + 1
	goto e
f:
	U = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	x = w*33 + U
	l = k + 1
	goto b
c:
	T = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	w = v*33 + T
	k = j + 1
	goto f
l:
	S = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	v = c*33 + S
	j = l0 - h + 1
	goto c
i:
	A = c
	B = f
	goto d
j:
	y = c
	n = f
	goto e
k:
	w = c
	k = f
	goto f
o:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(g+4))))
	if l1 != ad {
		goto p
	}
	p = 0
	if l1 == p {
		s = p
		goto g
	}
	q = l0
	r = D
	E = l1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if F != G {
		goto r
	}
	H = 1
	I = E + -1
	if I != 0 {
		q = q + H
		r = r + H
		E = I
		goto q
	}
	s = p
g:
	if s == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(g+8)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = ae
		af = *(*int32)(unsafe.Add(a, uint32(g+12)))
		*(*int32)(unsafe.Add(a, uint32(l4))) = af
		m.StepsLeft = b
		return 0
	}
p:
	g = g + 16
	goto n
r:
	s = F - G
	goto g
}
func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, v, Q, d, R, j, S, T, B, C, U, V, W, w, x, X int32
	var Y, Z, aa, D, l, ab, o, ac, E, ad, ae, p, F, q, G, af int32
	var ag, H, k, ah, n, y, b, r, f, I, J, s, t, K, e, g int32
	var ai, h, aj, ak, L, N, al, am, an, z, A, ao, ap, aq, ar, O int32
	var u, as, P, at, au int32
	i = l1
	v = 0
	Q = m.G0
	d = Q - 80
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	base.MemoryFill(m, d+16, v, int32(33))
	R = 38
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(R)
	j = d + 64
	switch l2 {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto g
	default:
		D = v
	}
j:
	l = D
d:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ab != 0 {
		goto k
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if o == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, d+16|1, ac, o)
l:
	E = d + 16
	ad = 59
	*(*uint8)(unsafe.Add(a, uint32(E+o)+1)) = uint8(ad)
	m.StepsLeft = c - 1
	Fn3482(m, l3, d+64, l, E, o+2)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
m:
	m.G0 = d + 80
	m.StepsLeft = c
	return
g:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(i)
	D = 1
	goto j
i:
	if uint32(i) <= 127 {
		goto g
	}
	if !(2047 < uint32(i)) {
		S = i&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(S)
		T = int32(uint32(i)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(T)
		l = 2
		goto d
	}
	if !(65535 < uint32(i)) {
		B = 63
		C = 128
		U = i&B | C
		*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(U)
		V = int32(uint32(i)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(V)
		W = int32(uint32(i)>>6)&B | C
		*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(W)
		l = 3
		goto d
	}
	w = 63
	x = 128
	X = i&w | x
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(X)
	Y = int32(uint32(i)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Y)
	Z = int32(uint32(i)>>6)&w | x
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(Z)
	aa = int32(uint32(i)>>12)&w | x
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(aa)
	l = 4
	goto d
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == 0 {
		goto n
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p)+8)))
	if q == 0 {
		goto o
	}
	base.MemoryCopy(m, d+16|1, F, q)
o:
	G = d + 16
	af = 59
	*(*uint8)(unsafe.Add(a, uint32(G+q)+1)) = uint8(af)
	m.StepsLeft = c - 1
	Fn3482(m, l3, d+64, l, G, q+2)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
n:
	H = 1
	k = d + 64 | l
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n = p + 20
	y = H
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ah) < uint32(y) {
		goto m
	}
	b = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if uint32(l2) < 2 {
		h = b
		goto q
	}
	f = -1
	switch l2 + f {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		s = 127
		t = 9097088
		goto c
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8, 9, 10:
		goto y
	case 11, 12:
		goto z
	default:
		g = f
	}
b:
	if g == -1 {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = ai
q:
	switch l2 {
	case 0:
		goto B
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto h
	default:
		O = 0
	}
C:
	u = O
f:
	if r == 0 {
		goto D
	}
	as = *(*int32)(unsafe.Add(a, uint32(n+-8)))
	base.MemoryCopy(m, d+16|H, as, r)
D:
	P = d + 16
	at = 59
	*(*uint8)(unsafe.Add(a, uint32(P+r)+1)) = uint8(at)
	m.StepsLeft = c - 1
	Fn3482(m, l3, d+64, u+l, P, r+2)
	a = m.M
	c = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto e
	}
A:
	n = n + 12
	y = y + 1
	goto p
e:
	m.StepsLeft = c
	return
a:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = e
	g = 0
	goto b
y:
	if 93 < uint32(b+-32) {
		g = f
		goto b
	}
	e = b
	goto a
z:
	if b == 92 {
		g = f
		goto b
	}
	if 4294967202 <= uint32(b+-126) {
		e = b
		goto a
	}
	g = f
	goto b
c:
	if uint32(b) < 128 {
		e = b
		goto a
	}
	m.StepsLeft = c - 1
	K = Fn748(m, t, b, s)
	a = m.M
	c = m.StepsLeft
	if K != 0 {
		e = K
		goto a
	}
	g = f
	goto b
v:
	s = 128
	t = 9098112
	goto c
x:
	s = 128
	t = 9097600
	goto c
w:
	if b == 127 {
		g = f
		goto b
	}
	s = 128
	t = 9096576
	goto c
s:
	if uint32(b) < 128 {
		e = b
		goto a
	}
	if uint32(b+-160) < 96 {
		e = b
		goto a
	}
	m.StepsLeft = c - 1
	J = Fn748(m, 9096464, b, 27)
	a = m.M
	c = m.StepsLeft
	if J != 0 {
		e = J
		goto a
	}
	g = f
	goto b
t:
	if uint32(b) < 164 {
		e = b
		goto a
	}
	if uint32(b+-191) < 65 {
		e = b
		goto a
	}
	m.StepsLeft = c - 1
	I = Fn748(m, 9096352, b, 27)
	a = m.M
	c = m.StepsLeft
	if I != 0 {
		e = I
		goto a
	}
	g = f
	goto b
u:
	if uint32(b) < 161 {
		e = b
		goto a
	}
	if b == 173 {
		e = b
		goto a
	}
	if b != 8470 {
		goto E
	}
	e = 240
	goto a
r:
	if uint32(b) <= 255 {
		e = b
		goto a
	}
	g = f
	goto b
E:
	if b == 167 {
		e = 253
		goto a
	}
	if 94 < uint32(b+-1025) {
		g = f
		goto b
	}
	if b == 1037 {
		g = f
		goto b
	}
	if b == 1104 {
		g = f
		goto b
	}
	if b == 1117 {
		g = f
		goto b
	}
	e = b + -864
	goto a
h:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(h)
	O = 1
	goto C
B:
	if uint32(h) <= 127 {
		goto h
	}
	if !(2047 < uint32(h)) {
		aj = h&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(aj)
		ak = int32(uint32(h)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ak)
		u = 2
		goto f
	}
	if !(65535 < uint32(h)) {
		L = 63
		N = 128
		al = h&L | N
		*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(al)
		am = int32(uint32(h)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(am)
		an = int32(uint32(h)>>6)&L | N
		*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(an)
		u = 3
		goto f
	}
	z = 63
	A = 128
	ao = h&z | A
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(ao)
	ap = int32(uint32(h)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ap)
	aq = int32(uint32(h)>>6)&z | A
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(aq)
	ar = int32(uint32(h)>>12)&z | A
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(ar)
	u = 4
	goto f
}
func Fn798(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) {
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
	c = Fn803(m, l0)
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
	switch j + -1 {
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
	if l4 != 0 {
		goto l
	}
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
l:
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
	if l4 != 0 {
		goto m
	}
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
m:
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
	Fn813(m, l3, D+72, l1, E)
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
	Fn813(m, l3, A+80, l1, B)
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
	Fn813(m, l3, x+88, l1, y)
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
	Fn813(m, l3, u+96, l1, v)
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
	Fn813(m, l3, r+104, l1, s)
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
	Fn813(m, l3, o+112, l1, p)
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
	Fn813(m, l3, k+120, l1, l)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = b
	return
}
func Fn976(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, e, aq, ar, c, as, p, at, q, au, F, r, av, x, f, G int32
	var H, I, J, y, K, L, N, z, O, P, aw, k, g, l, ax, Q int32
	var R, ay, az, A, S, h, aA, T, U, V, W, X, Y, aB, Z, aa int32
	var ab, aC, aD, d, aE, s, aF, t, aG, ac, u, aH, B, i, ad, ae int32
	var af, ag, C, ah, ai, aj, D, ak, al, aI, n, j, o, aJ, am, an int32
	var aK, E int32
	var v, w, ao int64
	_ = az
	ap = m.G0
	e = ap - 16
	m.G0 = e
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch aq + -1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
j:
	m.G0 = e + 16
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto j
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d&3 == 0 {
		i = d
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aE != 0 {
		goto k
	}
	j = d - d
l:
	m.StepsLeft = b - 1
	o = Fn5415(m, j&-8+24)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	am = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	an = o + 16
	if j == am {
		goto m
	}
	base.MemoryCopy(m, an, d, j)
m:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(an+j))) = uint8(aK)
	E = o
	goto f
g:
	v = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	w = base.I64_rem_s(v, int64(60))
	az = base.B2i32(w == 0)
	if w == 0 {
		goto n
	}
	A = 10
o:
	S = A + -1
	m.StepsLeft = b - 1
	h = Fn5415(m, S&8+24)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	T = base.I32_wrap_i64(w)
	U = 31
	V = T >> (uint(U) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T ^ V - V
	ao = base.I64_div_s(v, int64(3600))
	W = base.I32_wrap_i64(ao)
	X = W >> (uint(U) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = W ^ X - X
	if v < 0 {
		goto p
	}
	Y = 43
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	aB = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(v-ao*3600)), int32(60))
	Z = base.I32_extend16_s(aB)
	aa = Z >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z ^ aa - aa
	if w == 0 {
		goto r
	}
	ab = 8512565
s:
	m.StepsLeft = b - 1
	aC = Fn536(m, h+16, A, ab, e)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	E = h
	goto f
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(ar)))
	if c&3 == 0 {
		f = c
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as != 0 {
		goto t
	}
	g = c - c
u:
	m.StepsLeft = b - 1
	l = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	R = l + 16
	if g == Q {
		goto v
	}
	base.MemoryCopy(m, R, c, g)
v:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(R+g))) = uint8(ay)
	E = l
	goto f
c:
	g = k - c
	goto u
b:
	G = f + -5
	H = f + -4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 4
	J = G + I
	y = H + I
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = y
		goto w
	}
	N = J
	z = y
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = N + O
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aw != 0 {
		N = P
		z = z + O
		goto x
	}
	k = P
	goto c
t:
	p = c + 1
	if p&3 == 0 {
		f = p
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if at == 0 {
		k = p
		goto c
	}
	q = c + 2
	if q&3 == 0 {
		f = q
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if au == 0 {
		k = q
		goto c
	}
	F = 3
	r = c + F
	if r&F == 0 {
		f = r
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if av == 0 {
		k = r
		goto c
	}
	x = c + 4
	if x&3 != 0 {
		k = x
		goto c
	}
	f = x
	goto b
e:
	m.StepsLeft = b
	return
n:
	A = 7
	goto o
p:
	Y = 45
	goto q
r:
	ab = 8512553
	goto s
d:
	j = n - d
	goto l
a:
	ad = i + -5
	ae = i + -4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 4
	ag = ad + af
	C = ae + af
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	ai = -2139062144
	if (16843008-ah|ah)&ai == ai {
		ad = ag
		ae = C
		goto y
	}
	aj = ag
	D = C
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 1
	al = aj + ak
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aI != 0 {
		aj = al
		D = D + ak
		goto z
	}
	n = al
	goto d
k:
	s = d + 1
	if s&3 == 0 {
		i = s
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aF == 0 {
		n = s
		goto d
	}
	t = d + 2
	if t&3 == 0 {
		i = t
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aG == 0 {
		n = t
		goto d
	}
	ac = 3
	u = d + ac
	if u&ac == 0 {
		i = u
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aH == 0 {
		n = u
		goto d
	}
	B = d + 4
	if B&3 != 0 {
		n = B
		goto d
	}
	i = B
	goto a
}
func Fn979(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, c, u, l, v, w, Y, n, o, Z, aa, x, ab, ac, p, ad int32
	var ae, y, af, ag, q, ah, ai, z, aj, ak, A, B, C, D, E, F int32
	var G, H, I, al, am, an, ao, J, ap, d, aq, i, ar, j, as, K int32
	var k, at, r, e, L, N, O, P, s, Q, R, S, t, T, U, au int32
	var g, f, h, av, V, W, aw int32
	X = m.G0
	c = X - 16
	m.G0 = c
	u = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = -4
	if uint32(v) < uint32(l+v) {
		goto h
	}
	w = 1
	m.StepsLeft = b - 1
	Fn3420(m, w, 3)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = 0
	F = w
	G = n
	H = n
	I = n
i:
	m.StepsLeft = b - 1
	Fn3421(m, F, H, 0, G, I)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	J = Fn785(m, am+16, an, ao)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto j
	}
	d = 0
k:
	if d == 0 {
		goto l
	}
	if d&3 == 0 {
		e = d
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aq != 0 {
		goto m
	}
	f = d - d
n:
	m.StepsLeft = b - 1
	h = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	V = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	W = h + 16
	if f == V {
		goto o
	}
	base.MemoryCopy(m, W, d, f)
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(W+f))) = uint8(aw)
	goto e
h:
	o = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z != 6 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
q:
	if l == 1 {
		goto d
	}
	p = l0 + 64
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ad != 4 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
s:
	if l != 3 {
		goto d
	}
	q = l0 + 80
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ah != 4 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	goto d
a:
	m.StepsLeft = b
	return
f:
	F = 9
	G = C
	H = D
	I = E
	goto i
p:
	x = 1
	m.StepsLeft = b - 1
	ab = Fn3453(m, o, c+12, x)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto q
	}
	C = 4
	D = x
	E = o
	goto f
g:
	C = 0
	D = A
	E = B
	goto f
r:
	y = 2
	m.StepsLeft = b - 1
	af = Fn3446(m, p, c+8, y)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		A = y
		B = p
		goto g
	}
	goto s
t:
	z = 3
	m.StepsLeft = b - 1
	aj = Fn3446(m, q, c+4, z)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto d
	}
	A = z
	B = q
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
j:
	ap = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d = ap
	goto k
c:
	f = g - d
	goto n
b:
	L = e + -5
	N = e + -4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 4
	P = L + O
	s = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = s
		goto u
	}
	S = P
	t = s
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	U = S + T
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if au != 0 {
		S = U
		t = t + T
		goto v
	}
	g = U
	goto c
m:
	i = d + 1
	if i&3 == 0 {
		e = i
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ar == 0 {
		g = i
		goto c
	}
	j = d + 2
	if j&3 == 0 {
		e = j
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if as == 0 {
		g = j
		goto c
	}
	K = 3
	k = d + K
	if k&K == 0 {
		e = k
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if at == 0 {
		g = k
		goto c
	}
	r = d + 4
	if r&3 != 0 {
		g = r
		goto c
	}
	e = r
	goto b
}
func Fn990(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, y, c, i, z, j, A, k, f, B, l, n, C, D, o, p int32
	var q, r, E, F, g, G, s, t, d, H, u, I, h, v, J, K int32
	var L, w, N, O, P, Q, R, x, S, T, U, V, W, X int32
	e = 0
	y = m.G0
	c = y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	i = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z == i {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	Fn3420(m, j, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	o = k
	p = e
	q = i
	r = k
f:
	m.StepsLeft = b - 1
	Fn3421(m, q, p, 0, o, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	if s != 0 {
		t = s
		goto h
	}
	t = 9004296
h:
	m.StepsLeft = b - 1
	d = Fn786(m, g+16, G, c+24, t, 178)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if I < 1 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if v != 0 {
		goto j
	}
	w = 32
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_extend8_s(w)
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8434769, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.StepsLeft = b - 1
	Fn644(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn653(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = F
	goto c
e:
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	g = l
	goto c
a:
	m.StepsLeft = b
	return
m:
	n = 1
	m.StepsLeft = b - 1
	C = Fn3453(m, f, c+28, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto l
	}
	o = 4
	p = n
	q = 9
	r = f
	goto f
i:
	O = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if O != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if P != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if Q == 0 {
		goto n
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R + x
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8414140, c+x)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	w = v
	goto k
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn991(m, l1, d, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn992(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, y, c, i, z, j, A, k, f, B, l, n, C, D, o, p int32
	var q, r, E, F, g, G, s, t, d, H, u, I, h, v, J, K int32
	var L, w, N, O, P, Q, R, S, x, T, U, V, W, X, Y, Z int32
	e = 0
	y = m.G0
	c = y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	i = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z == i {
		goto e
	}
	j = 1
	m.StepsLeft = b - 1
	Fn3420(m, j, j)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	o = k
	p = e
	q = i
	r = k
f:
	m.StepsLeft = b - 1
	Fn3421(m, q, p, 0, o, r)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	if s != 0 {
		t = s
		goto h
	}
	t = 9004296
h:
	m.StepsLeft = b - 1
	d = Fn786(m, g+16, G, c+24, t, 178)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if I < 1 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if v != 0 {
		goto j
	}
	w = 32
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.I32_extend8_s(w)
	N = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	Fn5351(m, N, 8434769, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn644(m, d)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn653(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto g
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = F
	goto c
e:
	f = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	g = l
	goto c
a:
	m.StepsLeft = b
	return
m:
	n = 1
	m.StepsLeft = b - 1
	C = Fn3453(m, f, c+28, n)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto l
	}
	o = 4
	p = n
	q = 9
	r = f
	goto f
i:
	P = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if P != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if Q != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if R == 0 {
		goto n
	}
d:
	S = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S + x
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = b - 1
	Fn5351(m, T, 8414140, c+x)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
j:
	w = v
	goto k
n:
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn991(m, l1, d, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1092(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, c, u, v, w, S, j, k, T, x, U, V, l, W, y, X int32
	var Y, z, A, B, C, D, E, Z, aa, F, n, o, G, ab int32
	var ac, ad, ae, af, h, ag, ah, d, H, I, f, p, q, J, K, L float64
	var r, s, g, N, O, i, ai, aj, ak float64
	var e, P, Q, t int64
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = -3
	if uint32(v) < uint32(u+v) {
		goto h
	}
	w = 1
	m.StepsLeft = b - 1
	Fn3420(m, w, 2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	j = 0
	B = w
	C = j
	D = j
	E = j
i:
	m.StepsLeft = b - 1
	Fn3421(m, B, D, 0, C, E)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	ae = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	af = Fn7124(m, ae)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l1))) = af
	goto a
h:
	k = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T != 5 {
		goto k
	}
	ac = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ac
l:
	if u == 1 {
		goto c
	}
	l = l0 + 64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W != 5 {
		goto m
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(c))) = ad
	goto c
b:
	m.StepsLeft = b
	return
f:
	B = 9
	C = 20
	D = z
	E = A
	goto i
k:
	x = 1
	m.StepsLeft = b - 1
	U = Fn3449(m, k, c+8, x)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		z = x
		A = k
		goto f
	}
	goto l
m:
	y = 2
	m.StepsLeft = b - 1
	X = Fn3449(m, l, c, y)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		goto c
	}
	z = y
	A = l
	goto f
j:
	h = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(h, float64(2)) == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
		ag = *(*float64)(unsafe.Add(a, uint32(c)+8))
		m.StepsLeft = b - 1
		ah = Fn7127(m, ag)
		a = m.M
		b = m.StepsLeft
		*(*float64)(unsafe.Add(a, uint32(l1))) = ah
		goto a
	}
	if base.F64_ne(h, float64(10)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	d = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e = base.I64_reinterpret_f64(d)
	if 4503599627370495 < e {
		goto o
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto p
	}
	i = base.F64_div(float64(-1), base.F64_mul(d, d))
d:
	*(*float64)(unsafe.Add(a, uint32(l1))) = i
	goto a
n:
	if base.F64_ne(h, float64(1)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l1))) = 9221120237041090560
	goto a
g:
	i = O
	goto d
e:
	G = o + 614242
	H = base.F64_convert_i32_s(n + int32(uint32(G)>>20))
	I = base.F64_mul(H, float64(0.30102999566361177))
	f = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(G&1048575+1072079006)<<32|t&4294967295), float64(-1))
	p = base.F64_mul(f, base.F64_mul(f, float64(0.5)))
	q = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(f, p)) & -4294967296)
	J = float64(0.4342944818781689)
	K = base.F64_mul(q, J)
	L = base.F64_add(I, K)
	r = base.F64_div(f, base.F64_add(f, float64(2)))
	s = base.F64_mul(r, r)
	g = base.F64_mul(s, s)
	N = base.F64_add(base.F64_mul(r, base.F64_add(p, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(s, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(f, q), p))
	O = base.F64_add(L, base.F64_add(base.F64_add(K, base.F64_sub(I, L)), base.F64_add(base.F64_mul(N, J), base.F64_add(base.F64_mul(H, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(N, q), float64(2.5082946711645275e-11))))))
	goto g
r:
	Q = base.I64_reinterpret_f64(base.F64_mul(d, float64(1.8014398509481984e+16)))
	t = Q
	n = -1077
	o = base.I32_wrap_i64(int64(uint64(Q) >> 32))
	goto e
o:
	if 9218868437227405311 < uint64(e) {
		O = d
		goto g
	}
	F = -1023
	P = int64(uint64(e) >> 32)
	if P == 1072693248 {
		goto s
	}
	t = e
	n = F
	o = base.I32_wrap_i64(P)
	goto e
p:
	if -1 < e {
		goto r
	}
	i = base.F64_div(base.F64_sub(d, d), float64(0))
	goto d
s:
	if base.I32_wrap_i64(e) != 0 {
		t = e
		n = F
		o = 1072693248
		goto e
	}
	i = float64(0)
	goto d
q:
	if base.F64_le(h, float64(0)) == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	ai = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	aj = Fn7124(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ak = Fn7124(m, h)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_div(aj, ak)
	goto a
}
func Fn1132(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, A, c, B, d, h, C, q, i, D, E, r, s, t, F, G int32
	var e, j, H, u, v, I, J, k, l, n, o, K, L, w, N, O int32
	var x, y, P, Q, R, S, T, U, V, f, g, z int32
	_ = T
	p = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(B+-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h) < 3 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3420(m, 0, 2)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = 0
	k = 1
	l = p
	n = q
	o = q
e:
	m.StepsLeft = b - 1
	Fn3421(m, k, l, 0, n, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return
b:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = V
	f = 1
	g = d + 12
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 624 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f + (int32(uint32(z)>>30)^z)*1812433253
	f = f + 1
	g = g + 4
	goto j
c:
	m.StepsLeft = b - 1
	P = Fn1122(m, c+12, 4, 1)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != -1 {
		goto b
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	T = Fn3385(m, S, 8508147, R)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
l:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	if e == y {
		goto b
	}
	goto c
f:
	switch w {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8525810, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = L
	goto f
i:
	if h != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto c
a:
	m.StepsLeft = b
	return
p:
	i = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch D + -1 {
	case 0:
		r = 0
		s = 1
		goto g
	default:
	case 3:
		goto q
	}
	t = 1
	m.StepsLeft = b - 1
	F = Fn3446(m, i, c+12, t)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto r
	}
	k = 9
	l = t
	n = 1
	o = i
	goto e
h:
	if h != 2 {
		goto l
	}
	j = l0 + 64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H != 4 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	w = u
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	e = s
	goto h
q:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	r = E
	s = 0
	goto g
r:
	e = 0
	goto h
s:
	v = 2
	m.StepsLeft = b - 1
	I = Fn3446(m, j, c+8, v)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto o
	}
	k = 9
	l = v
	n = 0
	o = j
	goto e
m:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	if e == x {
		goto b
	}
	goto c
n:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8504277, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	if e != 0 {
		goto c
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 624
	m.StepsLeft = b - 1
	Fn1126(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
}
func Fn1135(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, c, n, J, o, K, k, p, L, q, r, s, t, N, e, d int32
	var O, P, Q, u, R, S, h, T, U, V, v, W, w, X, x, y int32
	var i, Y, Z, f, aa, ab, ac, z, ad, ae, af, ag, ah, ai, aj, A int32
	var ak, al, l, am, an, ao, B, ap, C, aq, D, E, j, ar, as, g int32
	var at, au, av, F, G, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, H int32
	var aG, aH int32
	_, _, _, _, _ = R, ad, ak, aw, aG
	I = m.G0
	c = I - 80
	m.G0 = c
	n = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J == n {
		goto g
	}
	o = 1
	m.StepsLeft = b - 1
	Fn3420(m, o, o)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	q = k
	r = n
	s = k
	t = k
h:
	m.StepsLeft = b - 1
	Fn3421(m, r, q, 0, s, t)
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
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if O == 2 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Q + 16
	u = 0
	m.StepsLeft = b - 1
	R = Fn3405(m, u, u, 8408612, c+64)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
g:
	p = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 7 {
		goto i
	}
	q = 1
	r = 9
	s = 6
	t = p
	goto h
a:
	m.StepsLeft = b
	return
j:
	h = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if T&4 == h {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(U) <= uint32(h) {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = V + 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if W != 0 {
		f = v
		goto d
	}
c:
	f = 0
d:
	if f == 0 {
		goto l
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aa == 7 {
		goto m
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 16
	z = 0
	m.StepsLeft = b - 1
	ad = Fn3405(m, z, z, 8408612, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
m:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn3471(m, e, af)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	if ah == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aj + 16
	A = 0
	m.StepsLeft = b - 1
	ak = Fn3405(m, A, A, 8408612, c+48)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = w + (X|h)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == -1 {
		goto c
	}
	i = w + y
	Y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if Y != h {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if Z == 0 {
		f = i
		goto d
	}
p:
	x = i + 12
	goto o
n:
	l = 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if am&4 == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(an) <= uint32(l) {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = ao + 16
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if ap != 0 {
		g = B
		goto f
	}
e:
	g = 0
f:
	if g == 0 {
		goto r
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if at == 7 {
		goto s
	}
r:
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	F = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av + F
	G = 0
	m.StepsLeft = b - 1
	aw = Fn3405(m, G, G, 8408612, c+F)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
s:
	ay = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = *(*int32)(unsafe.Add(a, uint32(e+-8)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	m.StepsLeft = b - 1
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, ay, az)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aF + 16
	H = 0
	m.StepsLeft = b - 1
	aG = Fn3405(m, H, H, 8408612, c+32)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
q:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = C + (aq|l)<<2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == -1 {
		goto e
	}
	j = C + E
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ar != l {
		goto u
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if as == 0 {
		g = j
		goto f
	}
u:
	D = j + 12
	goto t
}
func Fn1181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var Y, c, k, Z, C, l, D, f, n, E, F, aa, o, ab, ac, g int32
	var G, p, H, I, ad, q, r, d, s, ae, J, t, K, u, h, L int32
	var N, af, v, ag, ah, O, i, w, P, Q, ai, x, y, e, aj, R int32
	var z, A, B, ak, al, S, T, U, j, V, W, X int32
	Y = m.G0
	c = Y - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if k == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(b, uint32(k)+12))
	r = k + 16
	d = Z
c:
	s = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if s == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(b, uint32(s)+12))
	y = s + 16
	e = ae
e:
	if r != y {
		goto f
	}
	j = 0
a:
	if j != 0 {
		X = j
		goto g
	}
	V = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	X = base.B2i32(uint32(W) < uint32(V)) - base.B2i32(uint32(V) < uint32(W))
g:
	m.G0 = c + 32
	m.StepsLeft = a
	return X
b:
	C = c + 31
	l = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if -1 < l {
		goto h
	}
	D = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(D)
	f = D - l
	n = c + 30
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 10
	F = base.I32_div_u_s(f, E)
	aa = f - F*E | 48
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(aa)
	o = n + -1
	if 9 < uint32(f) {
		f = F
		n = o
		goto i
	}
	ab = 45
	*(*uint8)(unsafe.Add(b, uint32(o))) = uint8(ab)
	q = o
j:
	r = q
	d = C - q
	goto c
h:
	ac = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(ac)
	g = l
	G = C
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = G + -1
	H = 10
	I = base.I32_div_u_s(g, H)
	ad = g - I*H | 48
	*(*uint8)(unsafe.Add(b, uint32(p))) = uint8(ad)
	if 9 < uint32(g) {
		g = I
		G = p
		goto k
	}
	q = p
	goto j
d:
	J = c + 19
	t = *(*int32)(unsafe.Add(b, uint32(l1)+16))
	if -1 < t {
		goto l
	}
	K = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(K)
	u = c + 18
	h = K - t
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 10
	N = base.I32_div_u_s(h, L)
	af = h - N*L | 48
	*(*uint8)(unsafe.Add(b, uint32(u))) = uint8(af)
	v = u + -1
	if 9 < uint32(h) {
		u = v
		h = N
		goto m
	}
	ag = 45
	*(*uint8)(unsafe.Add(b, uint32(v))) = uint8(ag)
	x = v
n:
	y = x
	e = J - x
	goto e
l:
	ah = 0
	*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(ah)
	O = J
	i = t
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = O + -1
	P = 10
	Q = base.I32_div_u_s(i, P)
	ai = i - Q*P | 48
	*(*uint8)(unsafe.Add(b, uint32(w))) = uint8(ai)
	if 9 < uint32(i) {
		O = w
		i = Q
		goto o
	}
	x = w
	goto n
f:
	aj = base.B2i32(uint32(d) < uint32(e))
	if uint32(d) < uint32(e) {
		goto p
	}
	R = e
q:
	z = r
	A = y
	B = R
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if B == 0 {
		goto s
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	S = 1
	m.StepsLeft = a - 1
	T = Fn7086(m, ak)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	U = Fn7086(m, al)
	b = m.M
	a = m.StepsLeft
	if T == U {
		z = z + S
		A = A + S
		B = B + -1
		goto r
	}
	j = T - U
	goto a
p:
	R = d
	goto q
s:
	j = base.B2i32(uint32(e) < uint32(d)) - aj
	goto a
}
func Fn1183(m *base.Module, l0 int32, l1 int32) int32 {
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
	if j == 0 {
		z = c + 31
		k = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		if -1 < k {
			Y = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+31)) = uint8(Y)
			g = k
			D = z
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				o = D + -1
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
		} else {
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
				n = l + -1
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
		}
		q = p
		d = z - p
	} else {
		V = *(*int32)(unsafe.Add(b, uint32(j)+12))
		q = j + 16
		d = V
	}
	r = *(*int32)(unsafe.Add(b, uint32(l1)+20))
	if r == 0 {
		G = c + 19
		s = *(*int32)(unsafe.Add(b, uint32(l1)+16))
		if -1 < s {
			ad = 0
			*(*uint8)(unsafe.Add(b, uint32(c)+19)) = uint8(ad)
			K = G
			i = s
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				v = K + -1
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
		} else {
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
				u = t + -1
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
		}
		x = w
		e = G - w
	} else {
		aa = *(*int32)(unsafe.Add(b, uint32(r)+12))
		x = r + 16
		e = aa
	}
	if q != x {
		af = base.B2i32(uint32(d) < uint32(e))
		if uint32(d) < uint32(e) {
			O = d
		} else {
			O = e
		}
		m.StepsLeft = a - 1
		P = Fn7207(m, q, x, O)
		b = m.M
		a = m.StepsLeft
		if P != 0 {
			Q = P
		} else {
			Q = base.B2i32(uint32(e) < uint32(d)) - af
		}
		y = Q
	} else {
		y = 0
	}
	if y != 0 {
		T = y
	} else {
		R = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		S = *(*int32)(unsafe.Add(b, uint32(l1)+12))
		T = base.B2i32(uint32(S) < uint32(R)) - base.B2i32(uint32(R) < uint32(S))
	}
	m.G0 = c + 32
	m.StepsLeft = a
	return T
}
func Fn1267(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, B, C, D, E, n, F, o, G, j, d, h, e, p, q int32
	var H, f, k, I, J, K, r, s, t, L, N, u, l, c, O, P int32
	var i, v, w, x, Q, g, R, y, S, T, U, V, W, X, Y int32
	var Z int64
	_, _ = T, V
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if z&4 == 0 {
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&4 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	Fn5212(m, l0, B+C, 1)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = 4
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = E << (uint(n) % 32)
	d = o
	h = F + o<<(uint(n)%32)
	e = G
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if p == 0 {
		s = d
		t = h
		goto i
	}
	if p != 10 {
		f = e
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H != 1 {
		f = e
		goto e
	}
	f = q + 8
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if I == 0 {
		r = k
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	r = K
j:
	Z = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	s = d + 1
	t = h + 16
i:
	j = j + -16
	d = s
	h = t
	e = e + 16
	goto g
f:
	m.StepsLeft = b
	return 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d - X + Y
	goto f
d:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = 0
	l = L
	c = N
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if O&4 == 0 {
		goto l
	}
	i = u
	v = c + 16
m:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w == 10 {
		goto n
	}
	if w != 0 {
		g = c
		goto b
	}
c:
	u = i
	l = l + -1
	c = v
	goto k
a:
	m.StepsLeft = b
	return 0
l:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = P
	v = c + 24
	goto m
b:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if R == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
o:
	if i == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	T = Fn5226(m, l0, i, g)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q != 1 {
		g = c
		goto b
	}
	g = x + 8
	goto b
p:
	m.StepsLeft = b - 1
	V = Fn5241(m, l0, g)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1357(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, v, w, x, L, k, N, g, y, l, O, d, h, P, z int32
	var A, n, o, B, C, Q, R, D, i, E, j, F, S, e, G, T int32
	var U, V, H, p, W, I, X, q, r, s, t, u, Y, Z, aa, ab int32
	var ac, ad, ae, f, af, J, ag, ah, ai, aj, ak, al int32
	_ = aa
	K = m.G0
	c = K - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(v) < 2 {
		goto j
	}
	w = 1
	x = 0
	m.StepsLeft = b - 1
	Fn3420(m, x, w)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	q = x
	r = w
	s = k
	t = k
	u = k
e:
	m.StepsLeft = b - 1
	Fn3421(m, r, u, q, s, t)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	ac = *(*int32)(unsafe.Add(a, _consts[16]))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn3556(m, ac, ad, 8485304, 6, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	J = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3232(m, f)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	if aj != 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn1358(m, N+-16, ak)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
g:
	Z = *(*int32)(unsafe.Add(a, _consts[17]))
	m.StepsLeft = b - 1
	aa = Fn3473(m, c, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto g
	}
	g = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 8 {
		H = y
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	O = 0
	d = *(*int32)(unsafe.Add(a, _consts[18]))
	if d == O {
		e = l
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if h == d {
		e = l
		goto i
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if P&1 == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if z != 0 {
		goto m
	}
	F = 0
n:
	if F == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	e = S
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	if G&65280 == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
	goto c
a:
	m.StepsLeft = b
	return
h:
	p = 1
	if H&255 == p {
		goto g
	}
	W = 0
	I = *(*int32)(unsafe.Add(a, _consts[18]))
	if I != 0 {
		goto p
	}
	q = W
	r = 9
	s = 19
	t = g
	u = p
	goto e
o:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	H = V
	goto h
b:
	F = j
	goto n
l:
	D = h
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(i == d)
	if i == d {
		j = E
		goto b
	}
	if i != 0 {
		D = i
		goto q
	}
	j = E
	goto b
m:
	A = z + 1
	n = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = A + -1
	B = 0
	C = base.B2i32(o != B)
	if o == B {
		j = C
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+284))
	R = *(*int32)(unsafe.Add(a, uint32(Q+n)))
	if R != d {
		A = o
		n = n + 4
		goto r
	}
	j = C
	goto b
p:
	X = *(*int32)(unsafe.Add(a, uint32(I)+4))
	q = X + 16
	r = 4
	s = 0
	t = g
	u = p
	goto e
k:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ah&-1008 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5072(m, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ao, x, d, e, c, o, ap, a6, y, aq, ar, z, a7, A, as, at int32
	var B, a8, C, au, av, D, a9, aw, k, f, g, ba, R, aa, bb, ax int32
	var ay, az, ab, ac, S, r, s, T, aA, bc, aB, aC, ad, ae, aD, aE int32
	var aF, bd, h, p, l, aG, be, E, aH, aI, F, bf, G, aJ, aK, H int32
	var bg, I, aL, aM, aN, J, bh, aO, n, i, j, bi, U, af, bj, aP int32
	var aQ, aR, ag, ah, V, t, u, W, aS, bk, aT, v, bl, ai, aj, ak int32
	var aU, aV, aW, aX, aY, al, bm, K, X, am, Y, bn, aZ, q, L, bo int32
	var bp, bq, br, a0, an, Z, w, N, bs, a1, a2, bt, bu, O, P, bv int32
	var a3, a4, bw, a5, Q int32
	ao = 16
	x = l2 + ao
	d = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	e = l1 + ao
	c = *(*int32)(unsafe.Add(b, uint32(l2)+12))
	switch c {
	case 0:
		Z = e
		goto f
	case 1:
		goto r
	default:
	}
	ad = 2
	if uint32(d) < uint32(c) {
		Q = ad
		goto c
	}
	ae = e + d
	if uint32(c) < 9 {
		goto s
	}
	if 1023 < uint32(d) {
		goto t
	}
s:
	aD = c + -2
	aE = ae - c
	aF = c + -1
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(x+aF))))
	h = e
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aE) < uint32(h) {
		Q = ad
		goto c
	}
	p = int32(*(*int8)(unsafe.Add(b, uint32(x))))
	l = aE + 1 - h
	aG = 0
	if h&3 == aG {
		goto j
	}
	if l == 0 {
		goto j
	}
	be = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if be != p&255 {
		goto v
	}
	t = h
	u = l
d:
	W = t
	aS = u
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bk != p&255 {
		goto x
	}
	v = W
y:
	if v == 0 {
		Q = ad
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(b, uint32(v+aF))))
	if bd&255 != bl {
		goto z
	}
	ai = 0
	if aD == ai {
		al = ai
		goto k
	}
	aj = l2 + 17
	ak = v + 1
	aU = aD
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if aV != aW {
		goto B
	}
	aX = 1
	aY = aU + -1
	if aY != 0 {
		aj = aj + aX
		ak = ak + aX
		aU = aY
		goto A
	}
	al = ai
k:
	if al == 0 {
		Z = v
		goto f
	}
z:
	h = v + 1
	goto u
c:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = Q
	m.StepsLeft = a
	return
f:
	w = Z - e
	if l3 == 0 {
		goto C
	}
	m.StepsLeft = a - 1
	N = Fn5415(m, w&-8+24)
	b = m.M
	a = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(N)+12)) = w
	a1 = 0
	*(*int32)(unsafe.Add(b, uint32(N)+8)) = a1
	*(*int64)(unsafe.Add(b, uint32(N))) = 94489280513
	a2 = N + 16
	if w == a1 {
		goto D
	}
	base.MemoryCopy(m, a2, e, w)
D:
	bt = 0
	*(*uint8)(unsafe.Add(b, uint32(a2+w))) = uint8(bt)
	a5 = N
E:
	*(*int32)(unsafe.Add(b, uint32(l0))) = a5
	Q = 262
	goto c
m:
	if an != 0 {
		Z = an
		goto f
	}
	Q = 2
	goto c
r:
	o = int32(*(*int8)(unsafe.Add(b, uint32(x))))
	ap = 0
	if e&3 == ap {
		goto n
	}
	if d == 0 {
		goto n
	}
	a6 = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if a6 != o&255 {
		goto F
	}
	r = e
	s = d
e:
	T = r
	aA = s
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	if bc != o&255 {
		goto H
	}
	aC = T
I:
	an = aC
	goto m
g:
	aC = 0
	goto I
a:
	if k == 0 {
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if ba == o&255 {
		ac = f
		S = g
		goto o
	}
	if uint32(g) < 4 {
		ac = f
		S = g
		goto o
	}
	R = f
	aa = g
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bb = *(*int32)(unsafe.Add(b, uint32(R)))
	ax = bb ^ o&255*16843009
	ay = -2139062144
	if (16843008-ax|ax)&ay != ay {
		r = R
		s = aa
		goto e
	}
	az = R + 4
	ab = aa + -4
	if 3 < uint32(ab) {
		R = az
		aa = ab
		goto J
	}
	ac = az
	S = ab
o:
	if S == 0 {
		goto g
	}
	r = ac
	s = S
	goto e
n:
	k = base.B2i32(d != ap)
	f = e
	g = d
	goto a
F:
	y = d + -1
	aq = 0
	ar = base.B2i32(y != aq)
	z = l1 + 17
	if z&3 == aq {
		k = ar
		f = z
		g = y
		goto a
	}
	if y == 0 {
		k = ar
		f = z
		g = y
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if a7 == o&255 {
		r = z
		s = y
		goto e
	}
	A = d + -2
	as = 0
	at = base.B2i32(A != as)
	B = l1 + 18
	if B&3 == as {
		k = at
		f = B
		g = A
		goto a
	}
	if A == 0 {
		k = at
		f = B
		g = A
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if a8 == o&255 {
		r = B
		s = A
		goto e
	}
	C = d + -3
	au = 0
	av = base.B2i32(C != au)
	D = l1 + 19
	if D&3 == au {
		k = av
		f = D
		g = C
		goto a
	}
	if C == 0 {
		k = av
		f = D
		g = C
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if a9 == o&255 {
		r = D
		s = C
		goto e
	}
	aw = d + -4
	k = base.B2i32(aw != 0)
	f = l1 + 20
	g = aw
	goto a
H:
	aB = aA + -1
	if aB != 0 {
		T = T + 1
		aA = aB
		goto G
	}
	goto g
t:
	bm = m.G0
	K = bm - 1024
	m.G0 = K
	if uint32(ae-e) <= uint32(c+-1) {
		goto h
	}
	X = 0
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if X != 1024 {
		goto L
	}
	am = x
	Y = c
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if Y == 0 {
		goto N
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	*(*int32)(unsafe.Add(b, uint32(K+bn<<2))) = Y
	am = am + 1
	Y = Y + -1
	goto M
i:
	v = 0
	goto y
b:
	if n == 0 {
		goto i
	}
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if bi == p&255 {
		ah = i
		V = j
		goto p
	}
	if uint32(j) < 4 {
		ah = i
		V = j
		goto p
	}
	U = i
	af = j
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bj = *(*int32)(unsafe.Add(b, uint32(U)))
	aP = bj ^ p&255*16843009
	aQ = -2139062144
	if (16843008-aP|aP)&aQ != aQ {
		t = U
		u = af
		goto d
	}
	aR = U + 4
	ag = af + -4
	if 3 < uint32(ag) {
		U = aR
		af = ag
		goto O
	}
	ah = aR
	V = ag
p:
	if V == 0 {
		goto i
	}
	t = ah
	u = V
	goto d
j:
	n = base.B2i32(l != aG)
	i = h
	j = l
	goto b
v:
	E = l + -1
	aH = 0
	aI = base.B2i32(E != aH)
	F = h + 1
	if F&3 == aH {
		n = aI
		i = F
		j = E
		goto b
	}
	if E == 0 {
		n = aI
		i = F
		j = E
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if bf == p&255 {
		t = F
		u = E
		goto d
	}
	G = l + -2
	aJ = 0
	aK = base.B2i32(G != aJ)
	H = h + 2
	if H&3 == aJ {
		n = aK
		i = H
		j = G
		goto b
	}
	if G == 0 {
		n = aK
		i = H
		j = G
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if bg == p&255 {
		t = H
		u = G
		goto d
	}
	I = l + -3
	aL = 0
	aM = base.B2i32(I != aL)
	aN = 3
	J = h + aN
	if J&aN == aL {
		n = aM
		i = J
		j = I
		goto b
	}
	if I == 0 {
		n = aM
		i = J
		j = I
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	if bh == p&255 {
		t = J
		u = I
		goto d
	}
	aO = l + -4
	n = base.B2i32(aO != 0)
	i = h + 4
	j = aO
	goto b
x:
	aT = aS + -1
	if aT != 0 {
		W = W + 1
		aS = aT
		goto w
	}
	goto i
B:
	al = aV - aW
	goto k
P:
	an = a0
	goto m
q:
	m.G0 = K + 1024
	goto P
h:
	a0 = 0
	goto q
L:
	*(*int32)(unsafe.Add(b, uint32(K+X))) = c + 1
	X = X + 4
	goto K
N:
	aZ = ae - c
	q = e
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aZ) < uint32(q) {
		goto h
	}
	L = 0
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == L {
		a0 = q
		goto q
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(x+L))))
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(q+L))))
	if bo == bp {
		L = L + 1
		goto R
	}
	if q == aZ {
		goto h
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(q+c))))
	br = *(*int32)(unsafe.Add(b, uint32(K+bq<<2)))
	q = q + br
	goto Q
C:
	bu = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	O = bu - w
	m.StepsLeft = a - 1
	P = Fn5415(m, O&-8+24)
	b = m.M
	a = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(b, uint32(P)+12)) = O
	a3 = 0
	*(*int32)(unsafe.Add(b, uint32(P)+8)) = a3
	*(*int64)(unsafe.Add(b, uint32(P))) = 94489280513
	a4 = P + 16
	if O == a3 {
		goto S
	}
	base.MemoryCopy(m, a4, Z, O)
S:
	bw = 0
	*(*uint8)(unsafe.Add(b, uint32(a4+O))) = uint8(bw)
	a5 = P
	goto E
l:
	m.StepsLeft = a
	return
}
func Fn1446(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, e, w, f, x, y, z, n, A, o, p, q, B, C, D int32
	var g, d, E, h, F, G, H, r, s, I, J, K, i, j, L, N int32
	var O, k, t, u, P, l, Q int32
	v = m.G0
	b = v - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if w == 6 {
		o = l1
		p = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	if f&65280 == 0 {
		n = f
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	n = z
d:
	if n&255 != 6 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = b + 32
	p = A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	g = o
f:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if E != 6 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	i = l2
	j = d
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn1445(m, l0, L, j, 0)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = i
h:
	if g != b+32 {
		l = k
		goto i
	}
	t = g
	u = k
j:
	m.StepsLeft = c - 1
	Fn5095(m, t)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = u
i:
	if l != b+16 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn5095(m, l)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
k:
	m.G0 = b + 48
	m.StepsLeft = c
	return
e:
	q = b + 32
	m.StepsLeft = c - 1
	B = Fn3454(m, q, b+12, 1)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		g = q
		goto f
	}
	m.StepsLeft = c - 1
	Fn3429(m, 1, 4, b+32)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		t = b + 32
		u = l2
		goto j
	}
a:
	m.StepsLeft = c
	return
l:
	m.StepsLeft = c - 1
	Fn3429(m, 2, 4, b+16)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = b + 16
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	if h&65280 == 0 {
		r = h
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	r = H
m:
	if r&255 == 6 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
		i = b + 16
		j = s
		goto b
	}
	m.StepsLeft = c - 1
	I = Fn3454(m, b+16, b+8, 2)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = b + 16
	j = K
	goto b
}
func Fn1448(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var bb, k, bc, an, bd, Y, Z, be, bf, ao, bg, bh, aa, bi, ap, aq int32
	var bj, bk, bl, P, ar, y, s, j, d, c, p, as, bm, z, at, au int32
	var A, bn, B, av, aw, C, bo, D, ax, ay, E, bp, az, l, e, f int32
	var bq, Q, ab, br, aA, aB, aC, ac, ad, R, t, u, S, aD, bs, aE int32
	var aF, ae, aG, aH, aI, bt, g, q, n, aJ, bu, F, aK, aL, G, bv int32
	var H, aM, aN, I, bw, J, aO, aP, aQ, K, bx, aR, o, h, i, by int32
	var T, af, bz, aS, aT, aU, ag, ah, U, v, w, V, aV, bA, aW, x int32
	var bB, ai, aj, ak, aX, aY, aZ, a0, a1, al, bC, L, W, am, X, bD int32
	var a2, r, N, bE, bF, bG, bH, a3, O, a4, a5, a6, a7, a8, a9, ba int32
	var bI int32
	bb = m.G0
	k = bb - 16
	m.G0 = k
	bc = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if bc == 2 {
		goto r
	}
	an = 2
	m.StepsLeft = a - 1
	Fn3420(m, an, an)
	b = m.M
	a = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	Y = 0
	a7 = 1
	a8 = Y
	a9 = Y
	ba = Y
s:
	m.StepsLeft = a - 1
	Fn3421(m, a7, a8, 0, ba, a9)
	b = m.M
	a = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto f
	}
t:
	m.G0 = k + 16
	m.StepsLeft = a
	return
r:
	Z = l0 + 48
	be = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if be != 6 {
		goto u
	}
	bf = *(*int32)(unsafe.Add(b, uint32(Z)))
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = bf
v:
	aa = l0 + 64
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if bi != 6 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(b, uint32(aa)))
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = ap
	P = ap
x:
	ar = 16
	y = P + ar
	s = *(*int32)(unsafe.Add(b, uint32(k)+12))
	j = s + ar
	d = *(*int32)(unsafe.Add(b, uint32(s)+12))
	c = *(*int32)(unsafe.Add(b, uint32(P)+12))
	switch c {
	case 0:
		O = j
		goto c
	case 1:
		goto y
	default:
	}
	if uint32(d) < uint32(c) {
		goto g
	}
	ae = j + d
	if uint32(c) < 9 {
		goto z
	}
	if 1023 < uint32(d) {
		goto A
	}
z:
	aG = c + -2
	aH = ae - c
	aI = c + -1
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(y+aI))))
	g = j
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aH) < uint32(g) {
		goto g
	}
	q = int32(*(*int8)(unsafe.Add(b, uint32(y))))
	n = aH + 1 - g
	aJ = 0
	if g&3 == aJ {
		goto k
	}
	if n == 0 {
		goto k
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if bu != q&255 {
		goto C
	}
	v = g
	w = n
d:
	V = v
	aV = w
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	if bA != q&255 {
		goto E
	}
	x = V
F:
	if x == 0 {
		goto g
	}
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(x+aI))))
	if bt&255 != bB {
		goto G
	}
	ai = 0
	if aG == ai {
		al = ai
		goto l
	}
	aj = P + 17
	ak = x + 1
	aX = aG
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if aY != aZ {
		goto I
	}
	a0 = 1
	a1 = aX + -1
	if a1 != 0 {
		aj = aj + a0
		ak = ak + a0
		aX = a1
		goto H
	}
	al = ai
l:
	if al == 0 {
		O = x
		goto c
	}
G:
	g = x + 1
	goto B
f:
	m.StepsLeft = a
	return
m:
	a7 = 9
	a8 = a5
	a9 = a6
	ba = 4
	goto s
u:
	ao = 1
	m.StepsLeft = a - 1
	bg = Fn3453(m, Z, k+12, ao)
	b = m.M
	a = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto f
	}
	if bg == 0 {
		a5 = ao
		a6 = Z
		goto m
	}
	goto v
w:
	aq = 2
	m.StepsLeft = a - 1
	bj = Fn3453(m, aa, k+8, aq)
	b = m.M
	a = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto f
	}
	if bj == 0 {
		a5 = aq
		a6 = aa
		goto m
	}
	bl = *(*int32)(unsafe.Add(b, uint32(k)+8))
	P = bl
	goto x
c:
	if O != 0 {
		goto J
	}
	a4 = 2
K:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = a4
	goto t
y:
	p = int32(*(*int8)(unsafe.Add(b, uint32(y))))
	as = 0
	if j&3 == as {
		goto n
	}
	if d == 0 {
		goto n
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if bm != p&255 {
		goto L
	}
	t = j
	u = d
e:
	S = t
	aD = u
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(S))))
	if bs != p&255 {
		goto N
	}
	aF = S
O:
	O = aF
	goto c
h:
	aF = 0
	goto O
a:
	if l == 0 {
		goto h
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bq == p&255 {
		ad = e
		R = f
		goto o
	}
	if uint32(f) < 4 {
		ad = e
		R = f
		goto o
	}
	Q = e
	ab = f
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = *(*int32)(unsafe.Add(b, uint32(Q)))
	aA = br ^ p&255*16843009
	aB = -2139062144
	if (16843008-aA|aA)&aB != aB {
		t = Q
		u = ab
		goto e
	}
	aC = Q + 4
	ac = ab + -4
	if 3 < uint32(ac) {
		Q = aC
		ab = ac
		goto P
	}
	ad = aC
	R = ac
o:
	if R == 0 {
		goto h
	}
	t = ad
	u = R
	goto e
n:
	l = base.B2i32(d != as)
	e = j
	f = d
	goto a
L:
	z = d + -1
	at = 0
	au = base.B2i32(z != at)
	A = s + 17
	if A&3 == at {
		l = au
		e = A
		f = z
		goto a
	}
	if z == 0 {
		l = au
		e = A
		f = z
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if bn == p&255 {
		t = A
		u = z
		goto e
	}
	B = d + -2
	av = 0
	aw = base.B2i32(B != av)
	C = s + 18
	if C&3 == av {
		l = aw
		e = C
		f = B
		goto a
	}
	if B == 0 {
		l = aw
		e = C
		f = B
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if bo == p&255 {
		t = C
		u = B
		goto e
	}
	D = d + -3
	ax = 0
	ay = base.B2i32(D != ax)
	E = s + 19
	if E&3 == ax {
		l = ay
		e = E
		f = D
		goto a
	}
	if D == 0 {
		l = ay
		e = E
		f = D
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if bp == p&255 {
		t = E
		u = D
		goto e
	}
	az = d + -4
	l = base.B2i32(az != 0)
	e = s + 20
	f = az
	goto a
N:
	aE = aD + -1
	if aE != 0 {
		S = S + 1
		aD = aE
		goto M
	}
	goto h
g:
	O = 0
	goto c
A:
	bC = m.G0
	L = bC - 1024
	m.G0 = L
	if uint32(ae-j) <= uint32(c+-1) {
		goto i
	}
	W = 0
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W != 1024 {
		goto R
	}
	am = y
	X = c
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if X == 0 {
		goto T
	}
	bD = int32(*(*uint8)(unsafe.Add(b, uint32(am))))
	*(*int32)(unsafe.Add(b, uint32(L+bD<<2))) = X
	am = am + 1
	X = X + -1
	goto S
j:
	x = 0
	goto F
b:
	if o == 0 {
		goto j
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if by == q&255 {
		ah = h
		U = i
		goto p
	}
	if uint32(i) < 4 {
		ah = h
		U = i
		goto p
	}
	T = h
	af = i
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = *(*int32)(unsafe.Add(b, uint32(T)))
	aS = bz ^ q&255*16843009
	aT = -2139062144
	if (16843008-aS|aS)&aT != aT {
		v = T
		w = af
		goto d
	}
	aU = T + 4
	ag = af + -4
	if 3 < uint32(ag) {
		T = aU
		af = ag
		goto U
	}
	ah = aU
	U = ag
p:
	if U == 0 {
		goto j
	}
	v = ah
	w = U
	goto d
k:
	o = base.B2i32(n != aJ)
	h = g
	i = n
	goto b
C:
	F = n + -1
	aK = 0
	aL = base.B2i32(F != aK)
	G = g + 1
	if G&3 == aK {
		o = aL
		h = G
		i = F
		goto b
	}
	if F == 0 {
		o = aL
		h = G
		i = F
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bv == q&255 {
		v = G
		w = F
		goto d
	}
	H = n + -2
	aM = 0
	aN = base.B2i32(H != aM)
	I = g + 2
	if I&3 == aM {
		o = aN
		h = I
		i = H
		goto b
	}
	if H == 0 {
		o = aN
		h = I
		i = H
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if bw == q&255 {
		v = I
		w = H
		goto d
	}
	J = n + -3
	aO = 0
	aP = base.B2i32(J != aO)
	aQ = 3
	K = g + aQ
	if K&aQ == aO {
		o = aP
		h = K
		i = J
		goto b
	}
	if J == 0 {
		o = aP
		h = K
		i = J
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bx == q&255 {
		v = K
		w = J
		goto d
	}
	aR = n + -4
	o = base.B2i32(aR != 0)
	h = g + 4
	i = aR
	goto b
E:
	aW = aV + -1
	if aW != 0 {
		V = V + 1
		aV = aW
		goto D
	}
	goto j
I:
	al = aY - aZ
	goto l
V:
	O = a3
	goto c
q:
	m.G0 = L + 1024
	goto V
i:
	a3 = 0
	goto q
R:
	*(*int32)(unsafe.Add(b, uint32(L+W))) = c + 1
	W = W + 4
	goto Q
T:
	a2 = ae - c
	r = j
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(a2) < uint32(r) {
		goto i
	}
	N = 0
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == N {
		a3 = r
		goto q
	}
	bE = int32(*(*uint8)(unsafe.Add(b, uint32(y+N))))
	bF = int32(*(*uint8)(unsafe.Add(b, uint32(r+N))))
	if bE == bF {
		N = N + 1
		goto X
	}
	if r == a2 {
		goto i
	}
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(r+c))))
	bH = *(*int32)(unsafe.Add(b, uint32(L+bG<<2)))
	r = r + bH
	goto W
J:
	a4 = 3
	goto K
}
func Fn1455(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, b, e, w, f, x, y, z, n, A, o, p, q, B, C, D int32
	var g, d, E, h, F, G, H, r, s, I, J, K, i, j, L, N int32
	var O, k, t, u, P, l, Q int32
	v = m.G0
	b = v - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if w == 6 {
		o = l1
		p = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	if f&65280 == 0 {
		n = f
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	n = z
d:
	if n&255 != 6 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = b + 32
	p = A
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	g = o
f:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if E != 6 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	i = l2
	j = d
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	Fn1454(m, l0, L, j, 0)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = i
h:
	if g != b+32 {
		l = k
		goto i
	}
	t = g
	u = k
j:
	m.StepsLeft = c - 1
	Fn5095(m, t)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = u
i:
	if l != b+16 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn5095(m, l)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
k:
	m.G0 = b + 48
	m.StepsLeft = c
	return
e:
	q = b + 32
	m.StepsLeft = c - 1
	B = Fn3454(m, q, b+12, 1)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		g = q
		goto f
	}
	m.StepsLeft = c - 1
	Fn3429(m, 1, 4, b+32)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D == 0 {
		t = b + 32
		u = l2
		goto j
	}
a:
	m.StepsLeft = c
	return
l:
	m.StepsLeft = c - 1
	Fn3429(m, 2, 4, b+16)
	a = m.M
	c = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = b + 16
	goto h
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	if h&65280 == 0 {
		r = h
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	r = H
m:
	if r&255 == 6 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
		i = b + 16
		j = s
		goto b
	}
	m.StepsLeft = c - 1
	I = Fn3454(m, b+16, b+8, 2)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = b + 16
	j = K
	goto b
}
func Fn1496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var B, e, C, D, E, F, G, j, c, k, g, q, h, H, I, J int32
	var r, i, s, t, l, u, K, n, v, L, w, N, d, x, O, P int32
	var Q, R, y, S, z, A, T, U, V, W, o, X, Y, p, f, Z int32
	var aa, ab, ac int32
	_, _, _ = T, V, aa
	B = m.G0
	e = B - 16
	m.G0 = e
	if l2 == 0 {
		goto d
	}
	if l3 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	Fn3432(m, 2, 8472578, 0)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
d:
	if l5 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	D = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l0))) = D
	F = *(*int32)(unsafe.Add(b, uint32(l5)+20))
	G = *(*int32)(unsafe.Add(b, uint32(l5)+16))
	j = 0
	c = G
	k = F
	g = j
	q = j
	h = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		p = h
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(l5)+8)))
	if H&4 == 0 {
		goto i
	}
	r = g
	i = q
	s = g + 1
	t = c + 16
j:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c)+8)))
	if l == 0 {
		o = h
		goto f
	}
	if l != 10 {
		n = c
		v = l
		goto k
	}
	u = *(*int32)(unsafe.Add(b, uint32(c)))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(u)+16)))
	n = u + 8
	v = K
k:
	if v&255 != 6 {
		goto l
	}
	L = *(*int32)(unsafe.Add(b, uint32(n)))
	d = 0
	x = L
m:
	m.StepsLeft = a - 1
	O = Fn1498(m, l2, l1, l4, l3, x, e, l8)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(b, uint32(d)))
	y = R + -1
	*(*int32)(unsafe.Add(b, uint32(d))) = y
	if y != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn5416(m, d)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	z = O + h
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i == 0 {
		goto n
	}
	m.StepsLeft = a - 1
	T = Fn5228(m, A, i, e)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = z
f:
	c = t
	k = k + -1
	g = s
	q = i
	h = o
	goto h
a:
	m.StepsLeft = a
	return
e:
	if l7 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, uint32(l7)))
	Z = *(*int32)(unsafe.Add(b, uint32(f)+24))
	if Z == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	aa = Fn3545(m, f, p)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
g:
	m.StepsLeft = a - 1
	X = Fn1498(m, l2, l1, l4, l3, l6, l0, l8)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = X
	goto e
i:
	I = *(*int32)(unsafe.Add(b, uint32(c)+20))
	J = *(*int32)(unsafe.Add(b, uint32(c)+16))
	r = J
	i = I
	s = g
	t = c + 24
	goto j
l:
	m.StepsLeft = a - 1
	w = Fn5123(m, n)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = w
	x = w
	goto m
n:
	m.StepsLeft = a - 1
	V = Fn5239(m, A, r, e)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = z
	goto f
o:
	m.StepsLeft = a - 1
	Fn5096(m, f+8)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = 4
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = p
	goto b
}
func Fn1564(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, l, w, i, x, n, y, z, A, e, B, C, D, o int32
	var E, F, G, H, d, f, I, J, h, K, L, g, N, p, q, r int32
	var s, O, P, k, Q, j, R, t int32
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == 1 {
		goto f
	}
	l = 1
	m.StepsLeft = b - 1
	Fn3420(m, l, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	m.StepsLeft = b - 1
	Fn3421(m, 1, i, i, i, i)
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
f:
	m.StepsLeft = b - 1
	n = Fn1562(m)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	m.StepsLeft = b - 1
	Fn1554(m, c, l0+48, c+12)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1563(m, n)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	if B == 0 {
		goto g
	}
	if e == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if C&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	o = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	if e == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e+F)+16)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) < uint32(H) {
		goto i
	}
	j = d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if R&64 != 0 {
		goto j
	}
	t = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	goto b
h:
	Q = *(*int32)(unsafe.Add(a, _consts[19]))
	j = Q
	goto c
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if I&64 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J != 1 {
		goto d
	}
	m.StepsLeft = b - 1
	h = Fn5417(m, d, f&-8+24)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L & -513
	k = h
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	j = k
	goto c
d:
	m.StepsLeft = b - 1
	g = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) < uint32(p) {
		goto l
	}
	q = p
m:
	r = q + 1
	if r == 0 {
		goto n
	}
	s = 16
	base.MemoryCopy(m, g+s, d+s, r)
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if O&64 != 0 {
		k = g
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P + -1
	k = g
	goto e
l:
	q = f
	goto m
j:
	t = 6
	goto k
}
func Fn1647(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var T, C, c, U, V, d, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj, ak, al, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, r int64
	var s, t, u, v, w, x, y, g, D, h, E, F, G, i, H, z int64
	var I, J, K, j, L, k, N, aR, aS, am, O, aT, aU, P, e, an int64
	var ao, ap, aq, ar, as, at, f, au, av, aw, ax, ay, az, aA int64
	var Q, A, aB, aC, aD, aE, aV, l, aF, R, n, aG, B, o, S, p int32
	var aH, q int32
	T = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	C = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	c = T + C
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	if uint64(T) <= uint64(c) {
		d = U
	} else {
		V = U + 1
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = V
		d = V
	}
	Q = l0 + 88
	if 111 < uint64(C) {
		A = 240
	} else {
		A = 112
	}
	aB = base.I32_wrap_i64(C)
	aC = A - aB
	if aC == 0 {
	} else {
		base.MemoryCopy(m, Q+aB, int32(9200416), aC)
	}
	aD = Q + A
	W = 43
	X = 71776119061217280
	Y = 27
	Z = 280375465082880
	aa = 11
	ab = 1095216660480
	ac = 5
	ad = 4278190080
	ae = 21
	af = 16711680
	ag = 37
	ah = 65280
	*(*int64)(unsafe.Add(a, uint32(aD+8))) = c<<(uint(W)%64)&X | c<<59 | c<<(uint(Y)%64)&Z | c<<(uint(aa)%64)&ab | int64(uint64(c)>>(uint(ac)%64))&ad | int64(uint64(c)>>(uint(ae)%64))&af | int64(uint64(c)>>(uint(ag)%64))&ah | int64(uint64(c)>>53)&255
	ai = d << 3
	aj = 56
	*(*int64)(unsafe.Add(a, uint32(aD))) = d<<(uint(W)%64)&X | (ai|int64(uint64(c)>>61))<<(uint(aj)%64) | d<<(uint(Y)%64)&Z | d<<(uint(aa)%64)&ab | int64(uint64(d)>>(uint(ac)%64))&ad | int64(uint64(d)>>(uint(ae)%64))&af | int64(uint64(d)>>(uint(ag)%64))&ah | int64(uint64(ai)>>(uint(aj)%64))
	aE = A + 16
	aV = m.G0
	l = aV - 640
	m.G0 = l
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	al = ak + base.I64_extend_i32_u(aE)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = al
	if uint64(ak) <= uint64(al) {
	} else {
		aI = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aI + 1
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
	R = int32(uint32(aE) >> 3)
	r = aJ
	s = aK
	t = aL
	u = aM
	v = aN
	w = aO
	x = aP
	y = aQ
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if R == 0 {
			break
		}
		n = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			aG = aF + n
			if n != 128 {
				e = *(*int64)(unsafe.Add(a, uint32(aG)))
				an = 56
				ao = 65280
				ap = 40
				aq = 16711680
				ar = 24
				as = 4278190080
				at = 8
				*(*int64)(unsafe.Add(a, uint32(l+n))) = e<<(uint(an)%64) | e&ao<<(uint(ap)%64) | (e&aq<<(uint(ar)%64) | e&as<<(uint(at)%64)) | (int64(uint64(e)>>(uint(at)%64))&as | int64(uint64(e)>>(uint(ar)%64))&aq | (int64(uint64(e)>>(uint(ap)%64))&ao | int64(uint64(e)>>(uint(an)%64))))
				n = n + 8
				continue
			}
			break
			break
		}
		B = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if B != 512 {
				p = l + B
				O = *(*int64)(unsafe.Add(a, uint32(p+112)))
				aT = *(*int64)(unsafe.Add(a, uint32(p+72)))
				aU = *(*int64)(unsafe.Add(a, uint32(p)))
				aH = 8
				P = *(*int64)(unsafe.Add(a, uint32(p+aH)))
				*(*int64)(unsafe.Add(a, uint32(p+128))) = base.I64_rotl(O, int64(45)) ^ base.I64_rotl(O, int64(3)) ^ int64(uint64(O)>>6) + aT + aU + (base.I64_rotl(P, int64(63)) ^ base.I64_rotl(P, int64(56)) ^ int64(uint64(P)>>7))
				B = B + aH
				continue
			}
			break
			break
		}
		S = 0
		D = u
		E = y
		G = r
		H = s
		I = t
		K = v
		L = w
		N = x
		o = S
		g = D
		h = E
		F = G
		i = H
		z = I
		J = K
		j = L
		k = N
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if o == 640 {
				break
			}
			aR = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
			aS = *(*int64)(unsafe.Add(a, uint32(l+o)))
			am = (z^i)&g ^ i + F + (base.I64_rotl(g, int64(50)) ^ base.I64_rotl(g, int64(46)) ^ base.I64_rotl(g, int64(23))) + aR + aS
			S = o + 8
			D = am + J
			E = base.I64_rotl(h, int64(36)) ^ base.I64_rotl(h, int64(30)) ^ base.I64_rotl(h, int64(25)) + (k&j ^ h&(k^j)) + am
			G = i
			H = z
			I = g
			K = j
			L = k
			N = h
			o = S
			g = D
			h = E
			F = G
			i = H
			z = I
			J = K
			j = L
			k = N
			continue
			break
		}
		aF = aG
		R = R + -16
		r = F + r
		s = i + s
		t = z + t
		u = g + u
		v = J + v
		w = j + w
		x = k + x
		y = h + y
		continue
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
		if q == 64 {
			break
		}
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
		break
	}
	m.StepsLeft = b
	return l1
}
func Fn1671(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, z, c, k, A, l, e, B, C, n, D, E, d, F, o, G int32
	var p, H, I, J, f, q, K, g, h, i, r, s, t, u, L, N int32
	var v, O, P, w, Q, R, x, S, T, U, V, W, y int32
	j = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 == 2 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	r = 1
	s = j
	t = l
	u = l
h:
	m.StepsLeft = b - 1
	Fn3421(m, r, s, 0, t, u)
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
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	w = Fn1672(m, O, P, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	v = N
	goto d
g:
	e = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
l:
	d = l0 + 64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch F + -1 {
	case 0:
		goto m
	default:
	case 3:
		goto n
	case 5:
		goto o
	}
	p = 2
	m.StepsLeft = b - 1
	H = Fn3455(m, d, c+8, c+4, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto e
	}
	g = p
	h = 29
	i = d
f:
	r = 9
	s = g
	t = h
	u = i
	goto h
a:
	m.StepsLeft = b
	return
k:
	n = 1
	m.StepsLeft = b - 1
	D = Fn3453(m, e, c+12, n)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto l
	}
	g = n
	h = 4
	i = e
	goto f
c:
	if k != 2 {
		goto p
	}
	v = 0
	goto d
e:
	f = 0
	goto c
o:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	f = 1
	goto c
n:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	f = o
	goto c
p:
	q = l0 + 80
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if K == 7 {
		goto j
	}
	g = 3
	h = 6
	i = q
	goto f
i:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	x = Fn1669(m, R, 0)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if x != w {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = b - 1
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, T, v)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto q
	}
	y = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	goto b
q:
	y = 3
	goto r
}
func Fn1674(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, w, c, l, x, n, i, y, z, o, A, B, d, C, p, D int32
	var q, E, F, G, j, r, H, e, f, g, h, I, J, s, K, L int32
	var t, N, O, P, Q, u, R, S, v, T int32
	k = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l&-2 == 2 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	e = 1
	f = k
	g = n
	h = n
c:
	m.StepsLeft = b - 1
	Fn3421(m, e, f, 0, g, h)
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
e:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	t = Fn1672(m, K, L, j)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if t != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8461700, 0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
i:
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	s = J
	goto e
g:
	i = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 6 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
k:
	d = l0 + 64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch C + -1 {
	case 0:
		goto l
	default:
	case 3:
		goto m
	case 5:
		goto n
	}
	q = 2
	m.StepsLeft = b - 1
	E = Fn3455(m, d, c+8, c+4, q)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto f
	}
	e = 9
	f = q
	g = 29
	h = d
	goto c
a:
	m.StepsLeft = b
	return
j:
	o = 1
	m.StepsLeft = b - 1
	A = Fn3453(m, i, c+12, o)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto k
	}
	e = 9
	f = o
	g = 4
	h = i
	goto c
d:
	if l != 2 {
		goto o
	}
	s = 0
	goto e
f:
	j = 0
	goto d
n:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	j = 1
	goto d
m:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	j = p
	goto d
o:
	r = l0 + 80
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if H == 7 {
		goto i
	}
	e = 9
	f = 3
	g = 6
	h = r
	goto c
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.StepsLeft = b - 1
	u = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, P, s)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if u != 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	if S != 0 {
		goto b
	}
	v = 0
	m.StepsLeft = b - 1
	Fn5351(m, v, 8450682, v)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	goto b
}
func Fn1759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, g, j, k, l, d, r, s, t, u, v, w, x, y, n int32
	var z, e, o, A, B, C, D, E, F, G, H, h, I, J, K, L int32
	var p, N, O, P, Q, R, S, T, f, U, i, V int32
	var W int64
	q = m.G0
	c = q - 80
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = j | 128
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 4
	k = 3
	if l1 == k {
		goto e
	}
	l = 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	m.StepsLeft = b - 1
	d = Fn5391(m)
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
	W = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = W
	t = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = t
	u = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.StepsLeft = b - 1
	v = Fn4820(m, u, d, c+64, 1, c+48)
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
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	e = -1
	if v != e {
		goto g
	}
	o = -1
	if l2 == 0 {
		i = o
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8568283, c)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = o
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = V&-129 | j&128
	m.G0 = c + 80
	m.StepsLeft = b
	return i
e:
	l = k
	goto f
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	E = Fn5140(m, c+64)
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
	G = *(*int32)(unsafe.Add(a, _consts[23]))
	H = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	h = Fn4849(m, c+64, 8462775, G, H)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
	if l2 == 0 {
		f = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	p = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L + p
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8493324, c+p)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = e
b:
	m.StepsLeft = b - 1
	Fn5095(m, c+64)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	i = f
	goto d
h:
	if h != l0 {
		goto i
	}
	if l2 == 0 {
		f = e
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Q + 16
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8475834, c+32)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = e
	goto b
i:
	m.StepsLeft = b - 1
	S = Fn562(m, h, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = S
	goto b
}
func Fn1824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var av, y, J, K, z, g, A, k, L, N, O, P, p, q, Q, R int32
	var aw, e, ax, r, ay, s, az, t, aA, B, h, S, T, U, V, C int32
	var W, X, Y, D, Z, aa, aB, l, i, n, aC, ab, ac, aD, f, c int32
	var aE, aF, aG, aH, aI, aJ, ad, E, u, aK, aL, aM, aN, aO, ae, aP int32
	var af, aQ, ag, ah, aR, ai, d, aS, v, aT, w, aU, aj, x, aV, F int32
	var j, ak, al, am, an, G, ao, ap, aq, H, ar, as, aW, o, I, aX int32
	var aY, aZ, a0, a1, a2, at, a3, a4, a5, au int32
	av = m.G0
	y = av - 16
	m.G0 = y
	J = 8556304
	K = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if K != 0 {
		goto i
	}
	Q = J
	R = 0
j:
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	if R-aw != 0 {
		f = l1
		goto g
	}
	e = l1 + 7
	if l4 == 0 {
		f = e
		goto g
	}
	if e&3 == 0 {
		h = e
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if ax != 0 {
		goto k
	}
	i = e - e
l:
	m.StepsLeft = a - 1
	n = Fn5415(m, i&-8+24)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(n)+12)) = i
	ab = 0
	*(*int32)(unsafe.Add(b, uint32(n)+8)) = ab
	*(*int64)(unsafe.Add(b, uint32(n))) = 94489280513
	ac = n + 16
	if i == ab {
		goto m
	}
	base.MemoryCopy(m, ac, e, i)
m:
	*(*int32)(unsafe.Add(b, uint32(l4))) = n
	aD = 0
	*(*uint8)(unsafe.Add(b, uint32(ac+i))) = uint8(aD)
	f = e
g:
	m.StepsLeft = a - 1
	c = Fn5424(m, 1, 84)
	b = m.M
	a = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(b, uint32(c)+52))
	m.StepsLeft = a - 1
	aG = Fn1706(m, f, aF&-1073741825, 0, c)
	b = m.M
	a = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	switch aG + 3 {
	case 0, 3:
		goto n
	default:
	}
	m.StepsLeft = a - 1
	Fn5416(m, c)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	au = 0
o:
	m.G0 = y + 16
	m.StepsLeft = a
	return au
i:
	z = l1 + 1
	g = J
	A = 6
	k = K
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if k&255 != L {
		p = g
		q = k
		goto f
	}
	if L == 0 {
		p = g
		q = k
		goto f
	}
	if A == 0 {
		p = g
		q = k
		goto f
	}
	N = 1
	O = g + N
	P = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if P != 0 {
		z = z + N
		g = O
		A = A + -1
		k = P
		goto p
	}
	p = O
	q = 0
f:
	Q = p
	R = q & 255
	goto j
c:
	i = l - e
	goto l
b:
	S = h + -5
	T = h + -4
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 4
	V = S + U
	C = T + U
	W = *(*int32)(unsafe.Add(b, uint32(C)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = C
		goto q
	}
	Y = V
	D = C
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = 1
	aa = Y + Z
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if aB != 0 {
		Y = aa
		D = D + Z
		goto r
	}
	l = aa
	goto c
k:
	r = l1 + 8
	if r&3 == 0 {
		h = r
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if ay == 0 {
		l = r
		goto c
	}
	s = l1 + 9
	if s&3 == 0 {
		h = s
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if az == 0 {
		l = s
		goto c
	}
	t = l1 + 10
	if t&3 == 0 {
		h = t
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if aA == 0 {
		l = t
		goto c
	}
	B = l1 + 11
	if B&3 != 0 {
		l = B
		goto c
	}
	h = B
	goto b
a:
	m.StepsLeft = a
	return 0
n:
	if l3&1024 != 0 {
		goto h
	}
	aJ = 1
	*(*uint8)(unsafe.Add(b, uint32(c)+80)) = uint8(aJ)
	ad = 0
	E = ad
	u = ad
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = *(*int32)(unsafe.Add(b, uint32(c)))
	if uint32(aK) <= uint32(u) {
		goto h
	}
	aL = *(*int32)(unsafe.Add(b, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(b, uint32(aL+E)))
	m.StepsLeft = a - 1
	aN = Fn2810(m, aM, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(b, uint32(c)+72))
	if ae != 0 {
		ag = ae
		goto u
	}
	aP = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	af = Fn5419(m, aP, 4, 0)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+72)) = af
	ag = af
u:
	ah = *(*int32)(unsafe.Add(b, uint32(c)+76))
	*(*int32)(unsafe.Add(b, uint32(c)+76)) = ah + 1
	*(*int32)(unsafe.Add(b, uint32(ag+ah<<2))) = u
t:
	E = E + 4
	u = u + 1
	goto s
h:
	m.StepsLeft = a - 1
	aR = Fn7221(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	ai = Fn7208(m, f, 47, aR+1)
	b = m.M
	a = m.StepsLeft
	if ai != 0 {
		goto v
	}
	d = f
w:
	if d&3 == 0 {
		j = d
		goto d
	}
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aS != 0 {
		goto x
	}
	I = d - d
y:
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = I
	m.StepsLeft = a - 1
	aX = Fn5426(m, d, I)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = aX
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+52))
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = aZ | 1
	a0 = *(*int32)(unsafe.Add(b, uint32(c)))
	if a0 == 0 {
		at = f
		goto z
	}
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+16))
	a2 = *(*int32)(unsafe.Add(b, uint32(a1)))
	at = a2
z:
	m.StepsLeft = a - 1
	Fn1821(m, c, at, 1, y+12)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	a4 = Fn2922(m, 9205972, c, 0, l2)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	au = a4
	goto o
v:
	d = ai + 1
	goto w
e:
	I = o - d
	goto y
d:
	ak = j + -5
	al = j + -4
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = 4
	an = ak + am
	G = al + am
	ao = *(*int32)(unsafe.Add(b, uint32(G)))
	ap = -2139062144
	if (16843008-ao|ao)&ap == ap {
		ak = an
		al = G
		goto A
	}
	aq = an
	H = G
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = 1
	as = aq + ar
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if aW != 0 {
		aq = as
		H = H + ar
		goto B
	}
	o = as
	goto e
x:
	v = d + 1
	if v&3 == 0 {
		j = v
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if aT == 0 {
		o = v
		goto e
	}
	w = d + 2
	if w&3 == 0 {
		j = w
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if aU == 0 {
		o = w
		goto e
	}
	aj = 3
	x = d + aj
	if x&aj == 0 {
		j = x
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aV == 0 {
		o = x
		goto e
	}
	F = d + 4
	if F&3 != 0 {
		o = F
		goto e
	}
	j = F
	goto d
}
func Fn2015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var A, e, b, f, B, C, p, g, q, D, E, F, G, h, H, I int32
	var J, i, j, K, d, k, r, l, s, L, N, O, P, n, Q, t int32
	var R, u, v, w, S, x, T, y, o, U, V, W, z int32
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = A
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) < uint32(l2) {
		goto g
	}
	m.StepsLeft = c
	return 0
a:
	m.StepsLeft = c
	return 15
h:
	m.StepsLeft = c
	return 1
g:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if 127 < uint32(b) {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == B {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(C+f))) = uint8(b)
b:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = W + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	e = z
	goto f
d:
	goto h
i:
	if b == 8364 {
		goto j
	}
	if b != 58853 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(D) < uint32(g+q) {
		goto a
	}
	if g == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, E+q, p, g)
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + G
	goto b
k:
	if 65510 < uint32(b) {
		d = 65535
		goto c
	}
	if 40891 < uint32(b) {
		goto m
	}
	if 942 <= uint32(b+-164) {
		goto n
	}
	i = -328
	j = 11015600
e:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(j+b<<1+i))))
	d = K
c:
	k = d & 65535
	if k != 65535 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(L) < uint32(l+s) {
		goto a
	}
	if l == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, N+s, r, l)
p:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + P
	goto b
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == H {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = 128
	*(*uint8)(unsafe.Add(a, uint32(I+h))) = uint8(J)
	goto b
o:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Q) < uint32(n+2) {
		goto a
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + t
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = 65535
	v = 190
	w = base.I32_div_u_s(k&u, v)
	S = w + -127
	*(*uint8)(unsafe.Add(a, uint32(R+n))) = uint8(S)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + t
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = x + T
	o = k - w*v
	if 62 < uint32(o&u) {
		goto q
	}
	U = o | 64
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(U)
	goto b
m:
	if uint32(b) < 57344 {
		d = 65535
		goto c
	}
	if b == 65510 {
		d = 65535
		goto c
	}
	i = -114688
	j = 11083792
	goto e
n:
	if uint32(b) <= 7742 {
		d = 65535
		goto c
	}
	i = -15486
	j = 11017488
	goto e
q:
	V = o + 65
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(V)
	goto b
}
func Fn2153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, t, u, j, k, l, e, f, g, v, c, n, b, o, w, p int32
	var q, d, r, x, y, s, z, h int32
	_ = w
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	return k
a:
	return h
c:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = b + -64
	if uint32((b+95)&255) < 94 {
		goto g
	}
	if 62 < uint32(o) {
		goto b
	}
g:
	w = base.B2i32(uint32(b) < 127)
	if uint32(b) < 127 {
		goto h
	}
	p = -20351
i:
	if uint32(b) < 127 {
		goto j
	}
	q = b
k:
	d = c&255*157 + p + q
	switch d + -1133 {
	case 0:
		goto l
	case 1:
		goto d
	case 2:
		goto m
	default:
	}
	switch d + -1164 {
	case 0:
		goto n
	case 1:
		goto d
	case 2:
		goto o
	default:
	}
	if d == 0 {
		goto b
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	if r == 2097151 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	return y
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = i
	n = v
	goto c
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = l + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	g = base.I32_extend8_s(f)
	if !(g <= -1) {
		return f
	}
	if uint32((g+1)&255) < 130 {
		h = 2097151
		goto a
	}
	if uint32(e) < uint32(l2) {
		c = g
		n = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	return 3145727
b:
	s = 2097151
	if -1 < base.I32_extend8_s(b) {
		h = s
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	h = s
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 780
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c & 255
	return 234
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 772
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c & 255
	return 234
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 780
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c & 255
	return 202
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 772
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c & 255
	return 202
h:
	p = -20253
	goto i
j:
	q = o
	goto k
}
func Fn2239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var C, g, q, D, E, r, F, G, s, H, I, t, J, K, L, N int32
	var O, P, Q, R, S, T, u, d, i, j, v, b, w, f, l, U int32
	var x, y, V, W, z, X, Y, o, Z, aa, n, k, h, ab, p, ac int32
	var A, ad, B, ae, c int32
	_ = U
	C = m.G0
	g = C - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0
	if l2&4 == 0 {
		goto i
	}
	if l3 == 0 {
		goto j
	}
	if uint32(l1) < 5 {
		goto k
	}
	q = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if D == 45 {
		c = q
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E != 45 {
		goto e
	}
	c = q
a:
	m.G0 = g + 16
	m.StepsLeft = e
	return c
f:
	c = 0
	goto a
b:
	if l3 != 0 {
		goto l
	}
	u = 0
m:
	d = int32(int64(l0) + int64(l1<<(uint(u)%32)))
	i = l0
n:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	j = base.B2i32(uint32(d) <= uint32(i))
	if uint32(d) <= uint32(i) {
		c = j
		goto a
	}
	if l3 != 0 {
		goto o
	}
	v = g + 12
	b = *(*int32)(unsafe.Add(a, uint32(v)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	f = w & 255
	if w < 0 {
		goto p
	}
	l = 1
	U = base.B2i32(d-b < l)
	if d-b < l {
		goto q
	}
	x = b + l
r:
	if d-b < l {
		goto s
	}
	y = f
t:
	k = x
	h = y
c:
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	if h == 2097151 {
		c = j
		goto a
	}
	p = h
u:
	if p == 46 {
		c = j
		goto a
	}
	m.StepsLeft = e - 1
	ac = Fn2213(m, p)
	a = m.M
	e = m.StepsLeft
	A = int32(*(*uint16)(unsafe.Add(a, uint32(ac)+2)))
	if A != 0 {
		goto v
	}
	B = 2
w:
	switch B&255 + -1 {
	case 0:
		goto x
	default:
		c = j
		goto a
	case 4:
		goto g
	}
i:
	if uint32(l1) < 4 {
		goto b
	}
	if l3 == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L|32 != 120 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N|32 != 110 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O != 45 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P != 45 {
		goto b
	}
	goto f
j:
	if uint32(l1) < 5 {
		goto z
	}
	s = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if H == 45 {
		c = s
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if I != 45 {
		goto h
	}
	c = s
	goto a
e:
	r = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F == 45 {
		c = r
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2+-4)))
	if G == 45 {
		c = r
		goto a
	}
	goto b
k:
	if l1 == 0 {
		goto b
	}
	goto e
h:
	t = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J == 45 {
		c = t
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1))))
	if K == 45 {
		c = t
		goto a
	}
	goto b
z:
	if l1 == 0 {
		goto b
	}
	goto h
y:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q|32 != 120 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if R|32 != 110 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if S != 45 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if T == 45 {
		goto f
	}
	goto b
l:
	u = 2
	goto m
o:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i + 4
	p = ab
	goto u
p:
	if f&224 != 192 {
		goto A
	}
	if d-b < 2 {
		n = d
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	k = b + 2
	h = f<<6&1984 | V&127
	goto c
q:
	x = d
	goto r
s:
	y = 2097151
	goto t
d:
	k = n
	h = 2097151
	goto c
A:
	if f&240 != 224 {
		goto B
	}
	if d-b < 3 {
		n = d
		goto d
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	z = 127
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	k = b + 3
	h = W&z<<6 | f<<12&61440 | X&z
	goto c
B:
	if f&248 != 240 {
		goto C
	}
	if d-b < 4 {
		n = d
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	o = 127
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	k = b + 4
	h = Y&o<<12 | f<<18&1835008 | Z&o<<6 | aa&o
	goto c
C:
	n = b + 1
	goto d
g:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = ae
	goto n
x:
	if l2&32 != 0 {
		c = j
		goto a
	}
	goto g
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[26]))))
	B = ad
	goto w
}
func Fn2352(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, d, F, G, H, an, o, p, ao, I, J, ap, aq, ar, c, K int32
	var as, e, at, q, au, r, av, s, aw, x, f, L, N, O, P, y int32
	var Q, R, S, z, T, U, ax, h, V, t, W, ay, g, X, u, az int32
	var Y, Z, A, B, aa, ab, aA, aB, ac, v, ad, w, ae, aC, C, af int32
	var ag, aD, ah, aE, aF, ai, aj, aG, i, j, k, l, n, aH, ak, al int32
	var D, E, aI int32
	am = m.G0
	d = am - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = -3
	if uint32(G) < uint32(F+G) {
		goto j
	}
	H = 1
	m.StepsLeft = b - 1
	Fn3420(m, H, 2)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	o = 0
	i = o
	j = H
	k = o
	l = o
	n = o
d:
	m.StepsLeft = b - 1
	Fn3421(m, j, n, i, l, k)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
k:
	m.G0 = d + 16
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	Fn2349(m, l0, l1, E, D, l2, l2, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	goto k
g:
	D = ak + -8
	E = al
	goto f
j:
	p = l0 + 48
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ao != 6 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	c = I
m:
	if c == 0 {
		goto h
	}
	K = 16
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = c + K
	if e&3 == 0 {
		f = e
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if at != 0 {
		goto n
	}
	V = e - e
o:
	if as == V {
		goto h
	}
	i = 0
	j = 9
	k = p
	l = K
	n = 1
	goto d
c:
	m.StepsLeft = b
	return
l:
	J = 1
	m.StepsLeft = b - 1
	ap = Fn3453(m, p, d+12, J)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if ap == 0 {
		i = 0
		j = 9
		k = p
		l = 16
		n = J
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = ar
	goto m
h:
	if F == 1 {
		ag = c
		goto p
	}
	t = l0 + 64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W != 8 {
		ah = W
		goto i
	}
	ay = 0
	g = *(*int32)(unsafe.Add(a, _consts[27]))
	if g == ay {
		C = c
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if u == g {
		ak = X
		al = c
		goto g
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if az&1 == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)+268))
	if Y != 0 {
		goto s
	}
	ae = 0
t:
	if ae == 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = aC
q:
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if af != 0 {
		ak = af
		al = C
		goto g
	}
	ag = C
p:
	D = 0
	E = ag
	goto f
b:
	V = h - e
	goto o
a:
	L = f + -5
	N = f + -4
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 4
	P = L + O
	y = N + O
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = -2139062144
	if (16843008-Q|Q)&R == R {
		L = P
		N = y
		goto v
	}
	S = P
	z = y
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 1
	U = S + T
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ax != 0 {
		S = U
		z = z + T
		goto w
	}
	h = U
	goto b
n:
	q = c + 17
	if q&3 == 0 {
		f = q
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if au == 0 {
		h = q
		goto b
	}
	r = c + 18
	if r&3 == 0 {
		f = r
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if av == 0 {
		h = r
		goto b
	}
	s = c + 19
	if s&3 == 0 {
		f = s
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aw == 0 {
		h = s
		goto b
	}
	x = c + 20
	if x&3 != 0 {
		h = x
		goto b
	}
	f = x
	goto a
i:
	if ah&255 != 1 {
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = 0
	E = aE
	goto f
u:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	ah = aD
	goto i
e:
	ae = w
	goto t
r:
	ac = u
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = base.B2i32(v == g)
	if v == g {
		w = ad
		goto e
	}
	if v != 0 {
		ac = v
		goto y
	}
	w = ad
	goto e
s:
	Z = Y + 1
	A = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = Z + -1
	aa = 0
	ab = base.B2i32(B != aa)
	if B == aa {
		w = ab
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)+284))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+A)))
	if aB != g {
		Z = B
		A = A + 4
		goto z
	}
	w = ab
	goto e
x:
	aF = 0
	ai = 2
	aj = *(*int32)(unsafe.Add(a, _consts[27]))
	if aj == 0 {
		i = aF
		j = 9
		k = t
		l = 19
		n = ai
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	i = aG + 16
	j = 4
	k = t
	l = 0
	n = ai
	goto d
}
func Fn2357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, d, y, F, G, an, p, q, ao, H, I, ap, aq, ar, c, J int32
	var as, e, at, r, au, s, av, t, aw, z, f, K, L, N, O, A int32
	var P, Q, R, B, S, T, ax, h, U, V, u, W, C, ay, g, v int32
	var az, X, Y, D, E, Z, aa, aA, aB, ab, w, ac, x, ad, aC, aD int32
	var ae, aE, af, ag, aF, i, j, k, l, n, aG, o, ah, ai, aH, aj int32
	var ak, al, aI int32
	am = m.G0
	d = am - 16
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = -4
	if uint32(F) < uint32(y+F) {
		goto j
	}
	G = 1
	m.StepsLeft = b - 1
	Fn3420(m, G, 3)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	p = 0
	i = p
	j = G
	k = p
	l = p
	n = p
d:
	m.StepsLeft = b - 1
	Fn3421(m, j, n, i, l, k)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
k:
	m.G0 = d + 16
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	Fn2349(m, l0, l1, al, aj, l2, l2, ak)
	a = m.M
	b = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	goto k
e:
	if y == 3 {
		goto l
	}
	ah = 0
m:
	if o != 0 {
		goto n
	}
	ai = 0
o:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = ai
	ak = ah
	al = aH
	goto g
j:
	q = l0 + 48
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ao != 6 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H
	c = H
q:
	if c == 0 {
		goto h
	}
	J = 16
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = c + J
	if e&3 == 0 {
		f = e
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if at != 0 {
		goto r
	}
	U = e - e
s:
	if as == U {
		goto h
	}
	i = 0
	j = 9
	k = q
	l = J
	n = 1
	goto d
c:
	m.StepsLeft = b
	return
p:
	I = 1
	m.StepsLeft = b - 1
	ap = Fn3453(m, q, d+12, I)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if ap == 0 {
		i = 0
		j = 9
		k = q
		l = 16
		n = I
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = ar
	goto q
h:
	if y != 1 {
		goto t
	}
	V = 0
	aj = V
	ak = V
	al = c
	goto g
b:
	U = h - e
	goto s
a:
	K = f + -5
	L = f + -4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 4
	O = K + N
	A = L + N
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = A
		goto u
	}
	R = O
	B = A
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 1
	T = R + S
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ax != 0 {
		R = T
		B = B + S
		goto v
	}
	h = T
	goto b
r:
	r = c + 17
	if r&3 == 0 {
		f = r
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if au == 0 {
		h = r
		goto b
	}
	s = c + 18
	if s&3 == 0 {
		f = s
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if av == 0 {
		h = s
		goto b
	}
	t = c + 19
	if t&3 == 0 {
		f = t
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aw == 0 {
		h = t
		goto b
	}
	z = c + 20
	if z&3 != 0 {
		h = z
		goto b
	}
	f = z
	goto a
t:
	u = l0 + 64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if W != 8 {
		ae = W
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	ay = 0
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	if g == ay {
		o = C
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if v == g {
		o = C
		goto e
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if az&1 == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)+268))
	if X != 0 {
		goto x
	}
	ad = 0
y:
	if ad == 0 {
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	o = aC
	goto e
i:
	if ae&255 == 1 {
		o = 0
		goto e
	}
	aE = 0
	af = 2
	ag = *(*int32)(unsafe.Add(a, _consts[28]))
	if ag != 0 {
		goto A
	}
	i = aE
	j = 9
	k = u
	l = 19
	n = af
	goto d
z:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	ae = aD
	goto i
f:
	ad = x
	goto y
w:
	ab = v
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = base.B2i32(w == g)
	if w == g {
		x = ac
		goto f
	}
	if w != 0 {
		ab = w
		goto B
	}
	x = ac
	goto f
x:
	Y = X + 1
	D = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = Y + -1
	Z = 0
	aa = base.B2i32(E != Z)
	if E == Z {
		x = aa
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)+284))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+D)))
	if aB != g {
		Y = E
		D = D + 4
		goto C
	}
	x = aa
	goto f
A:
	aF = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i = aF + 16
	j = 4
	k = u
	l = 0
	n = af
	goto d
l:
	ah = l0 + 80
	goto m
n:
	ai = o + -8
	goto o
}
func Fn2394(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, h, i, d, j, e, f, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	_, _, _, _, _, _, _, _ = q, x, E, L, T, aa, ah, ao
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = b - 1
	h = Fn3115(m, l0+8)
	a = m.M
	b = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d = Fn5221(m, h)
	a = m.M
	b = m.StepsLeft
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	l = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+124))
	m.StepsLeft = b - 1
	q = Fn5226(m, d, p, c)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(f)+28))
	m.StepsLeft = b - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+140))
	m.StepsLeft = b - 1
	x = Fn5226(m, d, w, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+148))
	m.StepsLeft = b - 1
	E = Fn5226(m, d, D, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(f)+44))
	m.StepsLeft = b - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+128))
	m.StepsLeft = b - 1
	L = Fn5226(m, d, K, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(f)+52))
	m.StepsLeft = b - 1
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+132))
	m.StepsLeft = b - 1
	T = Fn5226(m, d, S, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	V = *(*int32)(unsafe.Add(a, uint32(f)+60))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+152))
	m.StepsLeft = b - 1
	aa = Fn5226(m, d, Z, c)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+68))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+156))
	m.StepsLeft = b - 1
	ah = Fn5226(m, d, ag, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
i:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+76))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, e, 0, c)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*int32)(unsafe.Add(a, uint32(am)+160))
	m.StepsLeft = b - 1
	ao = Fn5226(m, d, an, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
}
func Fn2421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, i, d, j, R, w, k, l, n, S, T, x, y, z, o int32
	var e, A, p, B, q, U, r, V, C, W, D, E, F, X, s, G int32
	var t, Y, u, Z, H, aa, I, J, K, ab, ac, f, v, L, N, g int32
	var O, P, Q, ad int32
	c = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if h == 9 {
		goto b
	}
	if h == 32 {
		goto b
	}
	i = h
	d = 1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = i & 255
	switch j + -10 {
	case 0, 3:
		goto c
	case 1, 2:
		goto k
	default:
	}
	if j == 0 {
		goto c
	}
	if j == 58 {
		goto l
	}
k:
	R = int32(*(*uint8)(unsafe.Add(b, uint32(c+d))))
	i = R
	d = d + 1
	goto j
b:
	c = c + 1
	goto a
d:
	g = L
	O = N
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = O & 255
	switch P + -10 {
	case 0, 3:
		goto n
	case 1, 2:
		c = g
		goto a
	default:
	}
	if P != 0 {
		c = g
		goto a
	}
	m.StepsLeft = a
	return -1
e:
	f = c + d
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	switch v + -10 {
	case 0, 3:
		goto p
	case 1, 2:
		goto f
	default:
	}
	if v != 0 {
		goto f
	}
p:
	L = f
	N = v
	goto d
c:
	L = c + d + -1
	N = i
	goto d
l:
	if d != 20 {
		goto e
	}
	w = 8550294
	if c != w {
		goto q
	}
	o = 0
g:
	if o != 0 {
		goto e
	}
	e = d
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c+e))))
	switch A + -10 {
	case 0, 3:
		goto h
	case 1, 2:
		goto s
	default:
	}
	if A == 0 {
		goto h
	}
s:
	e = e + 1
	goto r
q:
	k = c
	l = w
	n = 20
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if n == 0 {
		goto u
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	x = 1
	y = int32(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[29]))))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(S)+uint32(_consts[29]))))
	if y == z {
		k = k + x
		l = l + x
		n = n + -1
		goto t
	}
	o = y - z
	goto g
u:
	o = 0
	goto g
h:
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	if p == 0 {
		r = e
		goto v
	}
	B = *(*int32)(unsafe.Add(b, uint32(p)+12))
	q = B + e
	U = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(q) < uint32(U) {
		D = q
		E = p
		F = B
		goto w
	}
	r = q
v:
	m.StepsLeft = a - 1
	Fn5447(m, l1, r)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(b, uint32(l1)))
	W = *(*int32)(unsafe.Add(b, uint32(C)+12))
	D = r
	E = C
	F = W
w:
	if e == 0 {
		goto x
	}
	base.MemoryCopy(m, E+F+16, c, e)
x:
	X = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(X)+12)) = D
	s = *(*int32)(unsafe.Add(b, uint32(l1)))
	if s != 0 {
		goto y
	}
	u = 2
z:
	m.StepsLeft = a - 1
	Fn5447(m, l1, u)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(b, uint32(l1)))
	aa = *(*int32)(unsafe.Add(b, uint32(H)+12))
	I = u
	J = H
	K = aa
A:
	ab = 2573
	*(*uint16)(unsafe.Add(b, uint32(J+K)+16)) = uint16(ab)
	ac = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(ac)+12)) = I
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a
	return 0
y:
	G = *(*int32)(unsafe.Add(b, uint32(s)+12))
	t = G + 2
	Y = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(t) < uint32(Y) {
		I = t
		J = s
		K = G
		goto A
	}
	u = t
	goto z
f:
	f = f + 1
	goto o
n:
	Q = g + 1
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(Q))))
	g = Q
	O = ad
	goto m
}
func Fn2430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var x, c, y, z, A, B, C, D, o, E, F, p, e, j, f, k int32
	var g, q, r, G, h, H, I, l, J, K, L, i, n, s, t, u int32
	var N, O, v, w, P, d int32
	var Q, R int64
	_, _ = y, C
	x = m.G0
	c = x - 528
	m.G0 = c
	m.StepsLeft = a - 1
	y = Fn2934(m, l0, 8581207, 6)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	A = Fn2429(m, l0, c+16)
	b = m.M
	a = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 229 {
		goto f
	}
	m.StepsLeft = a - 1
	C = Fn2934(m, l0, 8581214, 6)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = 0
	m.StepsLeft = a - 1
	E = Fn2429(m, l0, c+16)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 227 {
		d = o
		goto b
	}
	p = c + 16 | 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = p + 1
	j = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if j == 0 {
		goto h
	}
	if uint32(base.I32_extend8_s(j)+-58) < 4294967286 {
		p = e
		goto g
	}
h:
	if j == 0 {
		d = o
		goto b
	}
	f = e
	k = 0
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 4 {
		goto j
	}
	g = f
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = g + 1
	r = int32(*(*int8)(unsafe.Add(b, uint32(g))))
	if uint32(r+-48) < 10 {
		g = q
		goto k
	}
	if r != 44 {
		goto c
	}
	G = 46
	*(*uint8)(unsafe.Add(b, uint32(g+0))) = uint8(G)
	f = q
	k = k + 1
	goto i
a:
	m.StepsLeft = a
	return 0
b:
	m.G0 = c + 528
	m.StepsLeft = a
	return d & 65535
c:
	d = 0
	goto b
d:
	P = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if P == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = v
	d = w
	goto b
f:
	i = c + 16 | 5
	n = 0
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(i+-1))))
	if s == 124 {
		goto m
	}
	if s != 0 {
		u = n
		goto e
	}
	goto c
j:
	h = 0
	*(*uint8)(unsafe.Add(b, uint32(f+-1))) = uint8(h)
	*(*uint8)(unsafe.Add(b, uint32(l1)+15)) = uint8(h)
	Q = *(*int64)(unsafe.Add(b, uint32(e)+7))
	*(*int64)(unsafe.Add(b, uint32(l1)+7)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(e)))
	*(*int64)(unsafe.Add(b, uint32(l1))) = R
	m.StepsLeft = a - 1
	H = Fn7203(m, f, c+12, 10)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if l == 0 {
		d = h
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if J != 44 {
		d = h
		goto b
	}
	m.StepsLeft = a - 1
	K = Fn7203(m, l+1, c+12, 10)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	v = l1
	w = K + H<<8
	goto d
n:
	m.StepsLeft = a - 1
	N = Fn7203(m, i, c+12, 10)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = 0
	w = N
	goto d
e:
	i = i + 1
	n = u
	goto l
m:
	t = n + 1
	if t == 3 {
		goto n
	}
	u = t
	goto e
}
func Fn2526(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var u, c, v, g, w, d, e, x, h, y, z, i, f, A, B, j int32
	var C, D, k, l, n, o, p, q, E, r, F, s, t, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa int32
	u = m.G0
	c = u - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if v == 2 {
		goto e
	}
	g = 2
	m.StepsLeft = a - 1
	Fn3420(m, g, g)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	n = d
	o = 1
	p = d
	q = d
f:
	m.StepsLeft = a - 1
	Fn3421(m, o, p, 0, n, q)
	b = m.M
	a = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = a
	return
c:
	F = *(*int32)(unsafe.Add(b, uint32(r)))
	base.MemoryFill(m, c, int32(0), int32(48))
	s = 16
	m.StepsLeft = a - 1
	t = Fn7070(m, A+s, F+s, c)
	b = m.M
	a = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if t != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
e:
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if x != 6 {
		goto h
	}
	i = e
i:
	f = l0 + 64
	A = *(*int32)(unsafe.Add(b, uint32(i)))
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if B != 6 {
		goto j
	}
	r = f
	goto c
a:
	m.StepsLeft = a
	return
d:
	n = 4
	o = 9
	p = k
	q = l
	goto f
h:
	h = 1
	m.StepsLeft = a - 1
	y = Fn3453(m, e, c, h)
	b = m.M
	a = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		k = h
		l = e
		goto d
	}
	i = c
	goto i
j:
	j = 2
	m.StepsLeft = a - 1
	C = Fn3453(m, f, c, j)
	b = m.M
	a = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		r = c
		goto c
	}
	k = j
	l = f
	goto d
g:
	m.StepsLeft = a - 1
	H = Fn5200(m)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(b, uint32(l1))) = H
	J = *(*int32)(unsafe.Add(b, uint32(c)))
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8515058, 6, J)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8456137, 6, L)
	b = m.M
	a = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8435535, 7, O)
	b = m.M
	a = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8394424, 7, Q)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(b, uint32(c)+16))
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8450925, 6, S)
	b = m.M
	a = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(b, uint32(c)+20))
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8445637, 7, U)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(b, uint32(c)+24))
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8394316, 7, W)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	Fn3476(m, l1, 8394308, 7, Y)
	b = m.M
	a = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3481(m, l1, 8504635, 8, t)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, c, h, i, y, j, z, k, l, n, A, B, o, p, q int32
	var r, C, e, D, d, E, F, G, H, I, f, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X int32
	var s, t, u, v, Y, Z, w, aa, ab int64
	_ = E
	g = 0
	s = 0
	x = m.G0
	c = x - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h) < 2 {
		goto e
	}
	i = 1
	m.StepsLeft = b - 1
	Fn3420(m, 0, i)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	o = j
	p = i
	q = g
	r = j
f:
	m.StepsLeft = b - 1
	Fn3421(m, p, q, 0, r, o)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	m.StepsLeft = b
	return
c:
	e = c + 24
	D = m.G0
	d = D - 16
	m.G0 = d
	if e == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b - 1
	E = Fn6949(m, 0, 1000, d+8)
	a = m.M
	b = m.StepsLeft
	t = *(*int64)(unsafe.Add(a, uint32(d)+8))
	u = 1000000000
	v = base.I64_div_u_s(t, u)
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	F = base.I32_div_u_s(base.I32_wrap_i64(t-v*u), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(F)
g:
	m.G0 = d + 16
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if G != 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	Y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	Z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_div(base.F64_convert_i64_s(Y), float64(1e+06)), base.F64_convert_i64_s(Z))
	goto b
e:
	if h == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch z + -2 {
	case 0:
		goto i
	case 1:
		k = 1
		goto d
	default:
	}
	l = 1
	n = l0 + 48
	m.StepsLeft = b - 1
	A = Fn3443(m, n, c+47, l)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	o = n
	p = 9
	q = l
	r = 2
	goto f
a:
	m.StepsLeft = b
	return
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(k)
	goto c
i:
	k = 0
	goto d
h:
	if l2 == 0 {
		goto j
	}
	w = *(*int64)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	H = Fn873(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn634(m, w, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8515061, 3, base.I32_wrap_i64(w))
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8515048, 4, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = base.I32_div_s(Q, int32(-60))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8400595, 11, R)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	Fn3476(m, l1, 8485739, 7, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn652(m, f)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
j:
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(aa)
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_div(base.F64_convert_i64_s(ab), float64(1e+06))
	m.StepsLeft = b - 1
	W = Fn5314(m, 0, 8498805, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	goto b
}
func Fn2624(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, e, E, t, o, p, h, j, k, u, F, q, l, v, w, x int32
	var c, f, y, G, r, z, H, n, I, A, B, J, K, L, N, O int32
	var P, d, i, g, Q, R, C, S, T, D, U, V, W, X, Y, Z int32
	var aa int32
	if l1 == 0 {
		goto c
	}
	s = base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_mul(base.F64_convert_i32_u(l1), float64(0.75))))
	m.StepsLeft = b - 1
	e = Fn5415(m, s&-8+24)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	t = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = l0 + l1
	p = e + 16
	h = l0
	j = p
	k = t
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(o) <= uint32(h) {
		d = h
		i = j
		g = k
		goto e
	}
	u = h + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = F & 63
	if q != 32 {
		goto h
	}
	d = u
	i = j
	g = k
e:
	if uint32(g) <= uint32(i-p) {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	C = 2
	S = int32(uint32(Q)>>4)&3 | R<<(uint(C)%32) ^ 130
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	if uint32(g) < uint32(C) {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	D = 2
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	V = int32(uint32(T)>>(uint(D)%32))&15 | U<<4 ^ 8
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(V)
	if g == D {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	Y = W&63 | X<<6 ^ 32
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(Y)
a:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(p+g))) = uint8(Z)
	m.StepsLeft = b
	return e
c:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	goto c
f:
	d = c + -1
	i = f
	g = x
	goto e
h:
	l = q ^ 32
	if uint32(l1) < uint32(l) {
		goto b
	}
	if q == 13 {
		goto i
	}
	v = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(base.F64_convert_i32_u(l), float64(1.33))))
j:
	w = u + v
	if uint32(o) < uint32(w) {
		goto b
	}
	x = k + l
	c = h + 2
	f = j
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = c + -1
	if uint32(w) <= uint32(y) {
		goto l
	}
	if uint32(o) < uint32(c+3) {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	r = 4
	z = 3
	H = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	n = 2
	I = int32(uint32(G)>>(uint(r)%32))&z | H<<(uint(n)%32) ^ 130
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(I)
	A = 1
	B = c + A
	J = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	L = int32(uint32(J)>>(uint(n)%32))&15 | K<<(uint(r)%32) ^ 8
	*(*uint8)(unsafe.Add(a, uint32(f+A))) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c+n))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	P = N&63 | O<<6 ^ 32
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(P)
	c = c + r
	f = f + z
	goto k
i:
	v = 60
	goto j
l:
	if 44 < uint32(l) {
		h = c
		j = f
		k = x
		goto g
	}
	goto f
	goto f
}
func Fn2647(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c, j, E, k, F, e, f, G, l, H, I, n, o, p, q int32
	var J, g, K, d, L, N, O, r, P, s, h, t, u, Q, R int32
	var S, i float64
	var v, w, x, y, T, U, z, A, B, C, V int64
	_ = L
	D = m.G0
	c = D - 64
	m.G0 = c
	j = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E == j {
		goto e
	}
	k = 1
	m.StepsLeft = b - 1
	Fn3420(m, k, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	n = e
	o = e
	p = j
	q = e
f:
	m.StepsLeft = b - 1
	Fn3421(m, p, n, 0, o, q)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = c + 64
	m.StepsLeft = b
	return
c:
	g = c + 40
	K = m.G0
	d = K - 16
	m.G0 = d
	if g == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b - 1
	L = Fn6949(m, 0, 1000, d+8)
	a = m.M
	b = m.StepsLeft
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	w = 1000000000
	x = base.I64_div_u_s(v, w)
	*(*int64)(unsafe.Add(a, uint32(g))) = x
	N = base.I32_div_u_s(base.I32_wrap_i64(v-x*w), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(N)
g:
	m.G0 = d + 16
	i = *(*float64)(unsafe.Add(a, uint32(c)+56))
	if base.F64_ge(i, float64(0)) == 0 {
		goto h
	}
	if base.F64_le(i, float64(1.8446744073e+10)) != 0 {
		goto i
	}
h:
	*(*int64)(unsafe.Add(a, uint32(c))) = 18446744073
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8397071, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
e:
	f = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 5 {
		goto j
	}
	S = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = S
	goto c
a:
	m.StepsLeft = b
	return
j:
	l = 1
	m.StepsLeft = b - 1
	H = Fn3449(m, f, c+56, l)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto c
	}
	n = l
	o = 20
	p = 9
	q = f
	goto f
i:
	y = base.I64_trunc_sat_f64_u(base.F64_mul(i, float64(1e+09)))
	T = *(*int64)(unsafe.Add(a, uint32(c)+48))
	U = *(*int64)(unsafe.Add(a, uint32(c)+40))
	z = T*1000 + U*1000000000
	if uint64(z) <= uint64(y) {
		goto k
	}
	r = 0
	m.StepsLeft = b - 1
	Fn6840(m, r, 2, 8486009, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	A = y - z
	B = 1000000000
	C = base.I64_div_u_s(A, B)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	s = base.I32_wrap_i64(A - C*B)
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	h = 0
	m.StepsLeft = b - 1
	t = Fn6933(m, 10413952, h, c+24, c+8)
	a = m.M
	b = m.StepsLeft
	if t == h {
		u = h
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = t
	u = -1
m:
	if u == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, _consts[30]))
	if Q != 27 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = R
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
	goto d
}
func Fn2650(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, x, c, y, z, l, d, i, p, A, B, C, q, r, f, s int32
	var D, n, e, t, g, E, F, G, H, h, I, u, v, J, K, L int32
	var N, O, P, Q, R, w, j, k, S, T, U, V, W int32
	_, _ = Q, V
	o = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = y
	d = z
	i = o
	p = o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A&4 == 0 {
		goto g
	}
	q = d + 16
	r = i + 1
	f = p
	s = i
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D + -6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
b:
	l = l + -1
	d = q
	i = r
	p = f
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if f == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn3484(m, l1, f+16, S, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
d:
	j = w
	k = e
	goto c
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = d + 24
	r = i
	f = B
	s = C
	goto h
j:
	m.StepsLeft = b - 1
	K = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn2650(m, N, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Q = Fn5226(m, P, f, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
i:
	n = 6
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if t&64 != 0 {
		w = n
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch g {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if t&128 != 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	w = 262
	goto d
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	G = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[31])))
	j = n
	k = G
	goto c
l:
	E = *(*int32)(unsafe.Add(a, _consts[19]))
	j = n
	k = E
	goto c
n:
	m.StepsLeft = b - 1
	h = Fn5415(m, g&-8+24)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	u = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	v = h + 16
	if g == u {
		goto o
	}
	base.MemoryCopy(m, v, e+16, g)
o:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(v+g))) = uint8(J)
	j = 262
	k = h
	goto c
a:
	m.StepsLeft = b
	return
k:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	V = Fn5242(m, U, s, c)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2653(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, o, p, g, q, r, s, t, u, v, d, h, w, x int32
	var i, y, z, A, B, C, e, D, E, j, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, k, S, f, T, U, V, W, X, Y int32
	_, _, _, _, _ = u, B, I, P, X
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
c:
	p = *(*int32)(unsafe.Add(a, _consts[32]))
	if p == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	r = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.StepsLeft = b - 1
	u = Fn5226(m, g, t, c)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	h = 6
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if w&64 != 0 {
		i = h
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	i = 262
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+108))
	m.StepsLeft = b - 1
	B = Fn5226(m, y, A, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if D&64 != 0 {
		j = h
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
	j = 262
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	I = Fn5226(m, F, H, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	K = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.StepsLeft = b - 1
	P = Fn5226(m, L, O, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if R == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	S = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	f = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if k&65280 == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
f:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+120))
	m.StepsLeft = b - 1
	X = Fn5226(m, U, W, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn2787(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, G, c, z, o, p, d, q, r, s, e, A, f, g, B, h int32
	var C, H, I, J, K, L, N, t, u, i, v, w, x, j, D, k int32
	var l, O, P, Q, R, E, S, T, F, U, V int32
	var n int64
	_, _, _, _ = G, H, S, U
	y = 0
	G = 11248812
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(y)
	*(*int32)(unsafe.Add(a, _consts[40])) = 1396
	*(*int32)(unsafe.Add(a, _consts[41])) = 8
	*(*int32)(unsafe.Add(a, _consts[42])) = y
	*(*int64)(unsafe.Add(a, _consts[43])) = 0
	c = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = c
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[45])) = uint8(z)
	n = 0
	*(*int64)(unsafe.Add(a, _consts[46])) = n
	*(*int32)(unsafe.Add(a, _consts[47])) = c
	*(*int64)(unsafe.Add(a, _consts[48])) = n
	*(*int32)(unsafe.Add(a, _consts[49])) = c
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(c)
	*(*int64)(unsafe.Add(a, _consts[51])) = n
	*(*int64)(unsafe.Add(a, _consts[52])) = n
	*(*int32)(unsafe.Add(a, _consts[53])) = 1000
	*(*uint16)(unsafe.Add(a, _consts[54])) = uint16(c)
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	if o == c {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if d == 0 {
		f = p
		g = d
		goto c
	}
	if d != p&255 {
		f = p
		g = d
		goto c
	}
	q = o + 1
	r = 8533464
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if e == 0 {
		f = s
		g = e
		goto c
	}
	A = 1
	if e == s&255 {
		q = q + A
		r = r + A
		goto f
	}
	f = s
	g = e
c:
	if g-f&255 == 0 {
		B = z
		goto g
	}
e:
	B = 0
g:
	h = 0
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(h)
	*(*int32)(unsafe.Add(a, _consts[58])) = h
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(B)
	base.MemoryFill(m, int32(11249136), h, int32(40))
	C = *(*int32)(unsafe.Add(a, _consts[60]))
	if C == h {
		goto h
	}
	m.StepsLeft = b - 1
	H = m.T0[C].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
h:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[61]))
	if K == J {
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if L != 1 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[63]))
	if N == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	if t == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if i == 0 {
		k = u
		l = i
		goto d
	}
	if i != u&255 {
		k = u
		l = i
		goto d
	}
	v = t + 1
	w = 8520320
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if j == 0 {
		k = x
		l = j
		goto d
	}
	D = 1
	if j == x&255 {
		v = v + D
		w = w + D
		goto j
	}
	k = x
	l = j
d:
	if l-k&255 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn2781(m)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
k:
	P = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = Q
i:
	E = *(*int32)(unsafe.Add(a, _consts[67]))
	if E == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	S = m.T0[E].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
l:
	F = *(*int32)(unsafe.Add(a, _consts[68]))
	if F == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	U = m.T0[F].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
m:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	goto k
}
func Fn2818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, ap, c, D, aq, i, ar, j, as, E, k, at, t, d, F, G int32
	var H, I, u, J, K, L, v, N, O, au, f, w, av, P, aw, x int32
	var Q, ax, ay, az, aA, R, l, aB, y, S, T, aC, aD, z, U, g int32
	var aE, aF, aG, V, W, aH, aI, aJ, aK, aL, n, aM, o, aN, X, p int32
	var aO, A, e, Y, Z, aa, ab, B, ac, ad, ae, C, af, ag, aP, h int32
	var ah, ai, aQ, aR, aS, aT, aj, ak, al, q, aU, aV, aW, aX, aY, aZ int32
	var am, an, a0, ao, r int32
	s = 0
	ap = m.G0
	c = ap - 4112
	m.G0 = c
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if D == s {
		r = s
		goto g
	}
	if l0&3 == 0 {
		d = l0
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if aq != 0 {
		goto l
	}
	w = l0 - l0
m:
	if D != 47 {
		goto n
	}
	av = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(av)
b:
	m.StepsLeft = a - 1
	aJ = Fn5425(m, c)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[70]))) = aJ
	if c&3 == 0 {
		e = c
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aL != 0 {
		goto o
	}
	ah = c - c
p:
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[71]))) = ah
	ai = 0
	m.StepsLeft = a - 1
	aQ = Fn267(m, c+4104, l0, ai, l4)
	b = m.M
	a = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if aQ == 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[70])))
	m.StepsLeft = a - 1
	Fn5416(m, aS)
	b = m.M
	a = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	r = ai
g:
	m.G0 = c + 4112
	m.StepsLeft = a
	return r
e:
	w = f - l0
	goto m
a:
	F = d + -5
	G = d + -4
r:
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
		goto r
	}
	L = I
	v = u
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = 1
	O = L + N
	au = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if au != 0 {
		L = O
		v = v + N
		goto s
	}
	f = O
	goto e
l:
	i = l0 + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if ar == 0 {
		f = i
		goto e
	}
	j = l0 + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if as == 0 {
		f = j
		goto e
	}
	E = 3
	k = l0 + E
	if k&E == 0 {
		d = k
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if at == 0 {
		f = k
		goto e
	}
	t = l0 + 4
	if t&3 != 0 {
		f = t
		goto e
	}
	d = t
	goto a
h:
	r = ao
	goto g
n:
	if l2 == 0 {
		goto t
	}
	if 4095 < uint32(l3) {
		r = s
		goto g
	}
	P = l3 + 1
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, c, l2, P)
	goto b
t:
	aw = *(*int32)(unsafe.Add(b, _consts[72]))
	x = *(*int32)(unsafe.Add(b, _consts[73]))
	if c != 0 {
		goto u
	}
	m.StepsLeft = a - 1
	Q = Fn7217(m, x)
	b = m.M
	a = m.StepsLeft
	if Q != 0 {
		R = Q
		goto i
	}
	ax = 0
	*(*int32)(unsafe.Add(b, _consts[30])) = 48
	l = ax
j:
	if l != 0 {
		goto k
	}
	if aw == l0 {
		goto k
	}
	aB = m.G0
	y = aB - 16
	m.G0 = y
	m.StepsLeft = a - 1
	S = Fn7001(m, l0, y+12, 28034728, 28034732, 1)
	b = m.M
	a = m.StepsLeft
	T = -1
	if S != T {
		goto v
	}
	*(*int32)(unsafe.Add(b, _consts[30])) = 44
	z = T
w:
	m.G0 = y + 16
	if z == -1 {
		goto x
	}
	U = 4095
	if uint32(w) < uint32(U) {
		goto y
	}
	g = U
z:
	if l1 == 0 {
		goto A
	}
	if g == 0 {
		goto B
	}
	base.MemoryCopy(m, l1, l0, g)
B:
	aE = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+g))) = uint8(aE)
	V = l1
C:
	m.StepsLeft = a - 1
	Fn7026(m)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	W = Fn6950(m, z)
	b = m.M
	a = m.StepsLeft
	if W != 0 {
		goto D
	}
E:
	ao = V
	goto h
k:
	if l != 0 {
		goto b
	}
	aI = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aI)
	goto b
i:
	l = R
	goto j
u:
	m.StepsLeft = a - 1
	ay = Fn7221(m, x)
	b = m.M
	a = m.StepsLeft
	if !(uint32(ay+1) <= 4096) {
		az = 0
		*(*int32)(unsafe.Add(b, _consts[30])) = 68
		l = az
		goto j
	}
	m.StepsLeft = a - 1
	aA = Fn7215(m, c, x)
	b = m.M
	a = m.StepsLeft
	R = aA
	goto i
x:
	aH = 0
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(aH)
	goto b
v:
	aC = *(*int32)(unsafe.Add(b, _consts[74]))
	m.StepsLeft = a - 1
	aD = Fn6984(m, S, aC, 67108864)
	b = m.M
	a = m.StepsLeft
	z = aD
	goto w
y:
	g = w
	goto z
A:
	m.StepsLeft = a - 1
	aF = Fn5426(m, l0, g)
	b = m.M
	a = m.StepsLeft
	aG = m.ExcPending
	if aG == 0 {
		V = aF
		goto C
	}
c:
	m.StepsLeft = a
	return 0
D:
	*(*int32)(unsafe.Add(b, _consts[30])) = W
	goto E
f:
	ah = h - c
	goto p
d:
	Y = e + -5
	Z = e + -4
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = 4
	ab = Y + aa
	B = Z + aa
	ac = *(*int32)(unsafe.Add(b, uint32(B)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = B
		goto F
	}
	ae = ab
	C = B
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = 1
	ag = ae + af
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aP != 0 {
		ae = ag
		C = C + af
		goto G
	}
	h = ag
	goto f
o:
	n = c + 1
	if n&3 == 0 {
		e = n
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if aM == 0 {
		h = n
		goto f
	}
	o = c + 2
	if o&3 == 0 {
		e = o
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if aN == 0 {
		h = o
		goto f
	}
	X = 3
	p = c + X
	if p&X == 0 {
		e = p
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if aO == 0 {
		h = p
		goto f
	}
	A = c + 4
	if A&3 != 0 {
		h = A
		goto f
	}
	e = A
	goto d
q:
	if l1 == 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[70])))
	ak = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[71])))
	al = 4095
	if uint32(ak) < uint32(al) {
		goto I
	}
	q = al
J:
	if q == 0 {
		goto K
	}
	base.MemoryCopy(m, l1, aj, q)
K:
	aU = 0
	*(*uint8)(unsafe.Add(b, uint32(l1+q))) = uint8(aU)
	am = aj
	an = l1
L:
	m.StepsLeft = a - 1
	Fn5416(m, am)
	b = m.M
	a = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	ao = an
	goto h
H:
	aV = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[70])))
	aW = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[71])))
	m.StepsLeft = a - 1
	aX = Fn5426(m, aV, aW)
	b = m.M
	a = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[70])))
	am = aZ
	an = aX
	goto L
I:
	q = ak
	goto J
}
func Fn2866(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, c, aq, C, ar, t, u, as, D, at, au, av, d, aw, g, ax int32
	var n, ay, o, az, p, aA, v, h, E, F, G, H, w, I, J, K int32
	var x, L, N, aB, k, O, y, aC, P, aD, aE, aF, e, aG, Q, i int32
	var aH, q, aI, r, aJ, s, aK, z, j, R, S, T, U, A, V, W int32
	var X, B, Y, Z, aL, l, aa, ab, ac, ad, ae, af, ag, aM, ah, ai int32
	var aj, f, aN, aO, aP, ak, aQ, al, am, aR, an, aS, aT, ao, aU int32
	ap = m.G0
	c = ap - 16
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aq == 2 {
		goto j
	}
	C = 2
	m.StepsLeft = b - 1
	Fn3420(m, C, C)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	t = 0
	ad = 1
	ae = t
	af = t
	ag = t
k:
	m.StepsLeft = b - 1
	Fn3421(m, ad, af, 0, ae, ag)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
f:
	m.G0 = c + 16
	m.StepsLeft = b
	return
g:
	ai = 16
	aj = 0
	m.StepsLeft = b - 1
	f = Fn1434(m, e+ai, ah, aj, aj)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(aO) < 64 {
		goto l
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+79)) = uint8(aP)
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	m.StepsLeft = b - 1
	ak = Fn2821(m, d+ai, f+16, c+4, 5)
	a = m.M
	b = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if ak < 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7026(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	al = Fn6950(m, ak)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		goto n
	}
o:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	aR = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if aR&64 != 0 {
		goto p
	}
	an = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = an
m:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aS&64 != 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto f
j:
	u = l0 + 48
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if as != 6 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	d = D
s:
	if d == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = d + 16
	if g&3 == 0 {
		h = g
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ax != 0 {
		goto t
	}
	O = g - g
u:
	if aw == O {
		goto h
	}
v:
	ab = 1
	ac = u
w:
	ad = 9
	ae = 16
	af = ab
	ag = ac
	goto k
a:
	m.StepsLeft = b
	return
h:
	y = l0 + 64
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aC != 6 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	e = P
y:
	if e != 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, 12))
	ah = aG
	goto g
r:
	m.StepsLeft = b - 1
	at = Fn3453(m, u, c+12, 1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = av
	goto s
c:
	O = k - g
	goto u
b:
	E = h + -5
	F = h + -4
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 4
	H = E + G
	w = F + G
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = w
		goto A
	}
	K = H
	x = w
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 1
	N = K + L
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aB != 0 {
		K = N
		x = x + L
		goto B
	}
	k = N
	goto c
t:
	n = d + 17
	if n&3 == 0 {
		h = n
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ay == 0 {
		k = n
		goto c
	}
	o = d + 18
	if o&3 == 0 {
		h = o
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if az == 0 {
		k = o
		goto c
	}
	p = d + 19
	if p&3 == 0 {
		h = p
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aA == 0 {
		k = p
		goto c
	}
	v = d + 20
	if v&3 != 0 {
		k = v
		goto c
	}
	h = v
	goto b
i:
	ab = 2
	ac = y
	goto w
x:
	m.StepsLeft = b - 1
	aD = Fn3453(m, y, c+8, 2)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = aF
	goto y
z:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = e + 16
	if i&3 == 0 {
		j = i
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aH != 0 {
		goto C
	}
	aa = i - i
D:
	if Q == aa {
		ah = Q
		goto g
	}
	goto i
e:
	aa = l - i
	goto D
d:
	R = j + -5
	S = j + -4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 4
	U = R + T
	A = S + T
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = A
		goto E
	}
	X = U
	B = A
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	Z = X + Y
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aL != 0 {
		X = Z
		B = B + Y
		goto F
	}
	l = Z
	goto e
C:
	q = e + 17
	if q&3 == 0 {
		j = q
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aI == 0 {
		l = q
		goto e
	}
	r = e + 18
	if r&3 == 0 {
		j = r
		goto d
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aJ == 0 {
		l = r
		goto e
	}
	s = e + 19
	if s&3 == 0 {
		j = s
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aK == 0 {
		l = s
		goto e
	}
	z = e + 20
	if z&3 != 0 {
		l = z
		goto e
	}
	j = z
	goto d
n:
	*(*int32)(unsafe.Add(a, _consts[30])) = al
	goto o
p:
	an = 6
	goto q
}
func Fn2887(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, d, x, y, z, Z, k, l, aa, A, ab, ac, ad, c, ae, e int32
	var af, h, ag, i, ah, j, ai, n, f, B, C, D, E, o, F, G int32
	var H, p, I, J, aj, g, K, L, N, O, q, r, s, t, ak, al int32
	var am, an, P, Q, ao, u, R, S, v, ap, w, T, aq, U, V, W int32
	var ar, as, at, X int32
	Y = m.G0
	d = Y - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = -3
	if uint32(y) < uint32(x+y) {
		goto i
	}
	z = 1
	m.StepsLeft = b - 1
	Fn3420(m, z, 2)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = 0
	q = k
	r = z
	s = k
	t = k
f:
	m.StepsLeft = b - 1
	Fn3421(m, r, t, 0, q, s)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return
e:
	R = c + 16
	S = 0
	m.StepsLeft = b - 1
	v = Fn2961(m, R, S, S)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		goto k
	}
j:
	T = 0
	m.StepsLeft = b - 1
	Fn6840(m, T, 2, 8442100, T)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
g:
	P = *(*int32)(unsafe.Add(a, _consts[75]))
	if P != 0 {
		u = P
		goto e
	}
	m.StepsLeft = b - 1
	Q = Fn2973(m)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = Q
	u = Q
	goto e
l:
	al = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	am = Fn4848(m, L, 8398149, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	u = am
	goto e
i:
	l = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa != 6 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	c = A
n:
	if c == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = c + 16
	if e&3 == 0 {
		f = e
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if af != 0 {
		goto o
	}
	K = e - e
p:
	if ae == K {
		goto h
	}
q:
	q = 16
	r = 9
	s = l
	t = 1
	goto f
a:
	m.StepsLeft = b
	return
h:
	if x == 1 {
		goto g
	}
	L = l0 + 64
	N = 9
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O == N {
		goto l
	}
	if O == 1 {
		goto g
	}
	q = 15
	r = N
	s = L
	t = 2
	goto f
m:
	m.StepsLeft = b - 1
	ab = Fn3453(m, l, d+12, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = ad
	goto n
c:
	K = g - e
	goto p
b:
	B = f + -5
	C = f + -4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = 4
	E = B + D
	o = C + D
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = o
		goto r
	}
	H = E
	p = o
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aj != 0 {
		H = J
		p = p + I
		goto s
	}
	g = J
	goto c
o:
	h = c + 17
	if h&3 == 0 {
		f = h
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ag == 0 {
		g = h
		goto c
	}
	i = c + 18
	if i&3 == 0 {
		f = i
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ah == 0 {
		g = i
		goto c
	}
	j = c + 19
	if j&3 == 0 {
		f = j
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ai == 0 {
		g = j
		goto c
	}
	n = c + 20
	if n&3 != 0 {
		g = n
		goto c
	}
	f = n
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if U != 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if V != 0 {
		goto u
	}
	W = 8442173
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	m.StepsLeft = b - 1
	Fn6840(m, 0, 2, 8473451, d)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
t:
	m.StepsLeft = b - 1
	as = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, R, 8, u)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto w
	}
	X = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	goto d
u:
	W = V
	goto v
w:
	X = 3
	goto x
}
func Fn3032(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, R, c, S, w, x, T, p, j, y, d, U, V, k, W, z int32
	var A, q, r, B, C, X, Y, D, l, E, n, F, Z, s, G, H int32
	var I, J, K, o, L, aa, N, ab, ac, ad, ae, e, f, g, h, i int32
	var af, O, ag, t, P, u, v, ah int32
	Q = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(S)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x&-2 == 2 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	p = 0
	e = p
	f = Q
	g = 1
	h = p
	i = p
b:
	m.StepsLeft = b - 1
	Fn3421(m, g, f, h, e, i)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
j:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	Fn3033(m, l1, j, K, u, v)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto j
f:
	u = 0
	v = P
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	P = t
	goto f
k:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	u = ag
	v = O
	goto d
i:
	j = l0 + 48
	y = 0
	d = *(*int32)(unsafe.Add(a, _consts[77]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U != 8 {
		s = d
		goto l
	}
	if d == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if k == d {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if W&1 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+268))
	if z != 0 {
		goto n
	}
	F = 0
o:
	if F != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[77]))
	s = Z
l:
	G = 1
	if s != 0 {
		goto p
	}
	e = 18
	f = G
	g = 9
	h = y
	i = j
	goto b
a:
	m.StepsLeft = b
	return
p:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = 0
	f = G
	g = 3
	h = ae + 16
	i = j
	goto b
e:
	H = l0 + 64
	I = 9
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 8 {
		K = H
		goto h
	}
	if J == 1 {
		goto q
	}
	e = 19
	f = 2
	g = I
	h = y
	i = H
	goto b
c:
	F = n
	goto o
m:
	D = k
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(l == d)
	if l == d {
		n = E
		goto c
	}
	if l != 0 {
		D = l
		goto r
	}
	n = E
	goto c
n:
	A = z + 1
	q = 0
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = A + -1
	B = 0
	C = base.B2i32(r != B)
	if r == B {
		n = C
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+284))
	Y = *(*int32)(unsafe.Add(a, uint32(X+q)))
	if Y != d {
		A = r
		q = q + 4
		goto s
	}
	n = C
	goto c
h:
	if x == 2 {
		P = w
		goto f
	}
	o = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch L + -6 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto k
	default:
	}
	if L == 1 {
		t = 0
		goto g
	}
u:
	N = 3
	m.StepsLeft = b - 1
	ab = Fn3453(m, o, c+12, N)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto v
	}
	e = 33
	f = N
	g = I
	h = 0
	i = o
	goto b
q:
	K = 0
	goto h
t:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	t = aa
	goto g
v:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = 0
	v = ad
	goto d
}
func Fn3065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, g, U, w, V, x, c, W, y, z, X, Y, k, l, Z, A int32
	var n, B, h, i, aa, C, ab, ac, D, o, E, p, q, ad, j, F int32
	var ae, G, af, ag, H, ah, d, ai, aj, I, J, ak, r, al, am, K int32
	var an, ao, ap, aq, ar, as, at, L, f, au, N, O, P, s, t, u int32
	var av, aw, Q, R, S, v, e int32
	_, _ = X, an
	T = m.G0
	g = T - 16
	m.G0 = g
	U = *(*int32)(unsafe.Add(a, _consts[78]))
	w = U & 32768
	V = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if V != 0 {
		goto f
	}
	if w != 0 {
		goto f
	}
	x = 0
	m.StepsLeft = b - 1
	c = Fn5184(m, l1, x)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[80]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != 0 {
		k = z
		goto k
	}
	m.StepsLeft = b - 1
	X = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = Y
k:
	l = *(*int32)(unsafe.Add(a, uint32(y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l+(Z|k)<<2)))
	if A == -1 {
		goto g
	}
	n = l + A
	B = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if B == c {
		p = n
		goto h
	}
	h = n
	i = B
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aa != k {
		goto c
	}
	if i == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != ab {
		goto c
	}
	m.StepsLeft = b - 1
	ac = Fn7207(m, i+16, c+16, C)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		p = h
		goto h
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D == -1 {
		goto g
	}
	o = l + D
	E = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if E != c {
		h = o
		i = E
		goto l
	}
	p = o
h:
	q = p
m:
	if q == 0 {
		j = x
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	j = ad
n:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F&64 != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	G = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto d
	}
	if F&128 == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
d:
	if l2 == 0 {
		e = j
		goto a
	}
	if j != 0 {
		e = j
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = 16
	*(*int32)(unsafe.Add(a, uint32(g))) = l1 + H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ag + H
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8431985, g)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = g + 16
	m.StepsLeft = b
	return e
f:
	m.StepsLeft = b - 1
	d = Fn4822(m, l1, 0, 1152)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if aj != 1 {
		goto p
	}
	if w == 0 {
		goto q
	}
p:
	if d != 0 {
		e = d
		goto a
	}
	if l2 == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[82]))
	if I != 0 {
		K = I
		goto r
	}
	m.StepsLeft = b - 1
	J = Fn5393(m)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = J
	r = 0
	m.StepsLeft = b - 1
	Fn5199(m, J, r, r, r)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[82]))
	K = am
r:
	m.StepsLeft = b - 1
	an = Fn5237(m, K, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
e:
	e = 0
	goto a
b:
	m.StepsLeft = b
	return 0
g:
	q = 0
	goto m
o:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto d
q:
	if d == 0 {
		goto i
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ap != 1 {
		goto s
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if aq&16 == 0 {
		e = d
		goto a
	}
i:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(L)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != au {
		goto e
	}
	N = 16
	O = L + N
	P = l1 + N
	if O != P {
		goto t
	}
	v = 0
j:
	if v == 0 {
		e = l0
		goto a
	}
	goto e
s:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if ar&32 == 0 {
		e = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+316))
	at = *(*int32)(unsafe.Add(a, _consts[84]))
	if as == at {
		e = d
		goto a
	}
	goto i
t:
	s = O
	t = P
	u = f
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 0 {
		goto v
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Q = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[29]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[29]))))
	if R == S {
		s = s + Q
		t = t + Q
		u = u + -1
		goto u
	}
	v = R - S
	goto j
v:
	v = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto j
}
func Fn3066(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, A, k, S, l, i, B, p, C, D, q, d, T, E, U, V int32
	var e, r, F, G, W, X, Y, Z, H, aa, f, ab, g, ac, ad, I int32
	var ae, c, h, af, J, K, L, ag, ah, s, t, ai, N, u, O, n int32
	var o, aj, P, ak, al, Q, v, R, w, x, y, am, an, ao, j, ap int32
	_ = ag
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if z == 0 {
		goto b
	}
	A = 2
	k = z << (uint(A) % 32)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S != A {
		goto j
	}
	l = (k + 7) & -8
	i = *(*int32)(unsafe.Add(a, _consts[85]))
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(B-p) < uint32(l) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + l
	e = p
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = e
	if k == 0 {
		goto l
	}
	base.MemoryFill(m, e, int32(0), k)
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if F == 0 {
		goto f
	}
	G = F << 2
	if G == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+180))
	base.MemoryCopy(m, e, W, G)
m:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if X == Z {
		goto b
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = H
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == H+aa*24 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ab == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ac != l0 {
		goto c
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if ad&528 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if ae&2 == 0 {
		j = I
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h = g
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+20))
	J = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if J == 0 {
		j = h
		goto a
	}
	K = J + 84
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != 0 {
		s = L
		goto p
	}
	m.StepsLeft = b - 1
	ag = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = ah
p:
	t = *(*int32)(unsafe.Add(a, uint32(K)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = *(*int32)(unsafe.Add(a, uint32(t+(ai|s)<<2)))
	if N == -1 {
		goto g
	}
	u = t + N
	O = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if O == c {
		w = u
		goto h
	}
	n = u
	o = O
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aj != s {
		goto d
	}
	if o == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P != ak {
		goto d
	}
	m.StepsLeft = b - 1
	al = Fn7207(m, o+16, c+16, P)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		w = n
		goto h
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Q == -1 {
		goto g
	}
	v = t + Q
	R = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if R != c {
		n = v
		o = R
		goto q
	}
	w = v
h:
	x = w
r:
	if x == 0 {
		j = h
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	am = *(*int32)(unsafe.Add(a, uint32(y)+32))
	an = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if am != an {
		j = h
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	if ao&2 == 0 {
		h = y
		goto o
	}
	j = h
a:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e+int32(uint32(ap+-32)>>2)&1073741820))) = g
c:
	f = f + 24
	goto n
b:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	U = Fn5420(m, k)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	e = U
	goto e
k:
	C = l + 16
	D = B - i
	if uint32(D) < uint32(C) {
		goto s
	}
	q = D
t:
	m.StepsLeft = b - 1
	d = Fn5415(m, q)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, _consts[85])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + q
	E = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = E + l
	e = E
	goto e
s:
	q = C
	goto t
i:
	m.StepsLeft = b
	return
g:
	x = 0
	goto r
}
func Fn3083(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, A, e, q, B, r, i, g, c, d, C, D, f, j, E, F int32
	var G, H, I, J, k, s, t, u, K, l, n, o, L, v, w, N int32
	var O, P, Q, p, x, y, R, S, T, z, U int32
	_ = H
	h = 0
	A = m.G0
	e = A - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == h {
		r = h
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)+268))
	r = B
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	g = h
	c = 0
	d = i
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c) < uint32(d) {
		goto f
	}
	if g&1 == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	f = D
	j = C * 24
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if E == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(f+20)))
	m.StepsLeft = b - 1
	H = Fn3073(m, l0, F, G)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
i:
	f = f + 24
	j = j + -24
	goto h
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T + z
	*(*int32)(unsafe.Add(a, uint32(e))) = S + z
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8433519, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
g:
	if uint32(i) <= uint32(d) {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	x = L
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = y + 1
	*(*int32)(unsafe.Add(a, uint32(x+y<<2))) = l1
	m.StepsLeft = b - 1
	Fn3084(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	k = J + c<<2
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if s != 0 {
		goto m
	}
	t = d + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = t
	u = (t - c) << 2
	if u == 0 {
		goto n
	}
	base.MemoryCopy(m, k, k+4, u)
n:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	l = g
	n = c + -1
	o = K
c:
	g = l
	c = n + 1
	d = o
	goto e
a:
	m.StepsLeft = b
	return
m:
	if s != l1 {
		l = g
		n = c
		o = d
		goto c
	}
	if uint32(r) <= uint32(c) {
		goto j
	}
	l = 1
	n = c
	o = d
	goto c
k:
	v = i<<2 + 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if N != 1 {
		goto o
	}
	m.StepsLeft = b - 1
	O = Fn7241(m, w, v)
	a = m.M
	b = m.StepsLeft
	p = O
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = p
	x = p
	goto l
o:
	m.StepsLeft = b - 1
	P = Fn5417(m, w, v)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = P
	goto p
}
func Fn3103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, d, z, e, A, j, B, k, g, h, i, C, D, l, E int32
	var F, G, n, o, f, H, p, q, I, J, K, r, s, t, L, N int32
	var O, u, P, Q, R, v, w, x, S, T, U int32
	y = m.G0
	c = y - 48
	m.G0 = c
	m.StepsLeft = b - 1
	d = Fn3106(m, l2, l3)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e = Fn3106(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	switch l4 + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	q = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I != 2 {
		r = q
		s = q
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	r = J
	s = K
e:
	t = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + t
	*(*int32)(unsafe.Add(a, uint32(c))) = e + t
	m.StepsLeft = b - 1
	Fn5339(m, 64, s, r, 8431653, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U == 0 {
		m.G0 = c + 48
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	O = Fn217(m, N, 8490998, 20, 0)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto b
	}
	u = 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if P != 2 {
		v = u
		w = u
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	v = Q
	w = R
f:
	x = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d + x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e + x
	m.StepsLeft = b - 1
	Fn5339(m, 8192, w, v, 8494795, c+32)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
c:
	j = *(*int32)(unsafe.Add(a, _consts[82]))
	B = *(*int32)(unsafe.Add(a, uint32(j)+20))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	g = B * 24
	h = k
	i = k + 20
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 0 {
		goto h
	}
	l = 0
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if E != 2 {
		n = 0
		o = 0
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	n = F
	o = G
j:
	f = 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l + f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d + f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + f
	m.StepsLeft = b - 1
	Fn5339(m, 64, o, n, 8489574, c+f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
k:
	p = 24
	g = g + -24
	h = h + p
	i = i + p
	goto g
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if C == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	l = D
	goto i
}
func Fn3118(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, f, j, s, t, u, g, v, k, e, l, w, x, h, i int32
	var n, y, z, A, o, p, B, C, D, E, q, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, d int32
	var S int64
	r = m.G0
	c = r - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if j != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(s) < 1073741824 {
		goto e
	}
	m.StepsLeft = b - 1
	t = Fn123(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+56))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
	goto b
d:
	g = 0
	m.StepsLeft = b - 1
	Fn4818(m, j, l0, f, c+16, g, g, g)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if k != 10 {
		o = k
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 1 {
		goto g
	}
	S = *(*int64)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	o = A
f:
	p = o & 255
	if p == 1 {
		goto h
	}
	if p != 7 {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if B != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	D = Fn5221(m, C)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		d = D
		goto b
	}
a:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = l + -1
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	n = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	if n&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	goto c
i:
	m.StepsLeft = b - 1
	Fn5345(m, 1, 8394065, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 16
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509495, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	m.StepsLeft = b - 1
	K = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
	goto b
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(1 < uint32(F)) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 1
		d = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	m.StepsLeft = b - 1
	Fn5095(m, c+16)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = H
	goto b
}
func Fn3158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, k, al, am, H, r, an, ao, I, f, J, s, K, L, N, l int32
	var O, ap, aq, ar, c, t, as, P, Q, at, au, u, v, av, R, w int32
	var S, n, o, aw, T, ax, ay, U, x, V, y, z, az, W, aA, aB int32
	var aC, e, aD, X, A, B, C, aE, d, aF, Y, Z, aa, p, ab, D int32
	var aG, aH, E, ac, ad, ae, af, ag, q, g, ah, aI, F, aJ, ai, aK int32
	var aL, aj, ak, aM, h, aN, aO, i, aP, j int32
	_ = at
	G = m.G0
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = al
	t = 0
p:
	as = *(*int32)(unsafe.Add(a, uint32(k)+16))
	P = as + 40
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != 0 {
		u = Q
		goto q
	}
	m.StepsLeft = b - 1
	at = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = au
q:
	v = *(*int32)(unsafe.Add(a, uint32(P)+16))
	av = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(v+(av|u)<<2)))
	if R == -1 {
		goto j
	}
	w = v + R
	S = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if S == c {
		y = w
		goto k
	}
	n = w
	o = S
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aw != u {
		goto e
	}
	if o == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != ax {
		goto e
	}
	m.StepsLeft = b - 1
	ay = Fn7207(m, o+16, c+16, T)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		y = n
		goto k
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if U == -1 {
		goto j
	}
	x = v + U
	V = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if V != c {
		n = x
		o = V
		goto r
	}
	y = x
k:
	z = y
s:
	if z != 0 {
		goto t
	}
	if l2 != 0 {
		goto l
	}
	if t == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
l:
	W = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(W)+212))
	if aA != 0 {
		goto u
	}
	j = 0
c:
	m.G0 = G
	m.StepsLeft = b
	return j
o:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = am & -8
	r = H + 24
	if uint32(r) < 32769 {
		goto v
	}
	m.StepsLeft = b - 1
	an = Fn5415(m, r)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = an
w:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	K = 16
	L = f + K
	N = l1 + K
	l = J
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = N + l
	if uint32(N+s) <= uint32(O) {
		goto y
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(L+l))) = uint8(aq)
	l = l + 1
	goto x
v:
	I = G - (H+39)&-16
	m.G0 = I
	f = I
	goto w
a:
	m.StepsLeft = b
	return 0
z:
	c = f
	t = base.B2i32(32768 < uint32(r))
	goto p
y:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(L+s))) = uint8(ar)
	goto z
t:
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aD&14 == 0 {
		goto d
	}
	X = 11252760
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(X)))
	if A != 0 {
		goto B
	}
	d = 0
m:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d == aF {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Y&8 == 0 {
		ad = Y
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if d == 0 {
		goto b
	}
	if d == Z {
		goto b
	}
	aa = Z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if p == 0 {
		goto E
	}
	if p != d {
		aa = p
		goto D
	}
E:
	if p == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	ab = Fn5198(m, d+40, c)
	a = m.M
	b = m.StepsLeft
	if ab == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(ab)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if aG&4 == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aH == d {
		E = D
		goto F
	}
b:
	E = 0
F:
	if E != 0 {
		h = E
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac&1 != 0 {
		goto d
	}
	ad = ac
C:
	if ad&4 != 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ae != 0 {
		goto G
	}
	af = e
H:
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	q = ag
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q != 0 {
		goto J
	}
	g = d
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = base.B2i32(g != 0)
	if g == ag {
		F = ah
		goto g
	}
	if g == 0 {
		F = ah
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = aI
	goto K
j:
	z = 0
	goto s
u:
	m.StepsLeft = b - 1
	aB = Fn3152(m, W, l1, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	j = aB
	goto c
h:
	if l2 != 0 {
		j = i
		goto c
	}
	if t == 0 {
		j = i
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	j = i
	goto c
i:
	i = 0
	goto h
f:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aN&64 != 0 {
		goto L
	}
	i = h
	goto h
d:
	h = e
	goto f
B:
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if B == 0 {
		goto M
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aE != 1 {
		d = C
		goto m
	}
	if C != 0 {
		d = C
		goto m
	}
M:
	X = A + 32
	goto A
n:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)+212))
	if aK != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn3156(m, e, l1, d)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto i
G:
	af = ae
	goto H
O:
	if F != 0 {
		goto d
	}
	goto n
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	q = aJ
	goto I
g:
	goto O
J:
	if q != d {
		goto P
	}
	F = 1
	goto g
N:
	aj = 0
	m.StepsLeft = b - 1
	ak = Fn3152(m, ai, l1, aj)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if ak == 0 {
		i = aj
		goto h
	}
	h = ak
	goto f
L:
	m.StepsLeft = b - 1
	Fn3157(m, h)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn3187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, f, O, c, P, Q, R, t, S, u, T, v, w, g, U, V int32
	var h, x, d, W, X, i, l, Y, y, e, Z, aa, ab, z, ac, A int32
	var ad, B, C, j, ae, af, n, D, ag, ah, ai, E, aj, ak, o, al int32
	var am, an, p, ao, ap, aq, ar, F, as, G, at, H, I, k, au, av int32
	var q, J, aw, ax, ay, K, az, aA, r, aB, aC, aD, s, aE, L, aF int32
	_ = O
	N = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[87])) = N
	f = 11253624
	O = 11253576
	c = int32(uint32(l0) >> 3)
	P = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if P&4 == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(Q) <= uint32(c) {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, _consts[90]))
	t = R + c<<4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if S != 0 {
		h = t
		goto d
	}
c:
	h = 0
d:
	if h == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	d = x & -4
	switch x&3 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	L = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	aF = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aF - L) >> 4
	m.StepsLeft = b
	return 0
j:
	u = *(*int32)(unsafe.Add(a, _consts[90]))
	T = *(*int32)(unsafe.Add(a, _consts[91]))
	v = u + (T|c)<<2
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == -1 {
		goto c
	}
	g = u + w
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if U != c {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if V == 0 {
		h = g
		goto d
	}
n:
	v = g + 12
	goto m
k:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ap&4 == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aq) <= uint32(c) {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+16))
	F = ar + c<<4
	as = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if as != 0 {
		q = F
		goto f
	}
e:
	q = 0
f:
	J = *(*int32)(unsafe.Add(a, _consts[87]))
	aw = *(*int32)(unsafe.Add(a, _consts[92]))
	if J != aw {
		K = J
		goto p
	}
	m.StepsLeft = b - 1
	Fn5088(m, f)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[87]))
	K = ay
p:
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	az = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 13
	aA = *(*int32)(unsafe.Add(a, _consts[87]))
	r = aA + 16
	*(*int32)(unsafe.Add(a, _consts[87])) = r
	aB = *(*int32)(unsafe.Add(a, _consts[92]))
	if r != aB {
		s = r
		goto q
	}
	m.StepsLeft = b - 1
	Fn5088(m, f)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[87]))
	s = aD
q:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = d + 48
	aE = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = aE + 16
	goto b
l:
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = X
	l = W * 24
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == 0 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if Y == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y&3 != 1 {
		goto g
	}
	e = y & -4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Z&4 == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(aa) <= uint32(c) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = ab + c<<4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if ac != 0 {
		n = z
		goto i
	}
h:
	n = 0
i:
	D = *(*int32)(unsafe.Add(a, _consts[87]))
	ag = *(*int32)(unsafe.Add(a, _consts[92]))
	if D != ag {
		E = D
		goto t
	}
	m.StepsLeft = b - 1
	Fn5088(m, f)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[87]))
	E = ai
t:
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	aj = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 13
	ak = *(*int32)(unsafe.Add(a, _consts[87]))
	o = ak + 16
	*(*int32)(unsafe.Add(a, _consts[87])) = o
	al = *(*int32)(unsafe.Add(a, _consts[92]))
	if o != al {
		p = o
		goto u
	}
	m.StepsLeft = b - 1
	Fn5088(m, f)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[87]))
	p = an
u:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(p))) = e + 48
	ao = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = ao + 16
g:
	i = i + 24
	l = l + -24
	goto r
s:
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = A + (ad|c)<<2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == -1 {
		goto h
	}
	j = A + C
	ae = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ae != c {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if af == 0 {
		n = j
		goto i
	}
w:
	B = j + 12
	goto v
a:
	m.StepsLeft = b
	return 0
o:
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = G + (at|c)<<2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == -1 {
		goto e
	}
	k = G + I
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if au != c {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if av == 0 {
		q = k
		goto f
	}
y:
	H = k + 12
	goto x
}
func Fn3238(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, C, p, D, E, F, e, G, H, I, q, J, K, L, f, N int32
	var O, P, r, Q, R, S, g, T, U, V, s, W, X, Y, h, Z int32
	var aa, t, u, c, i, v, j, w, k, ab, ac, ad, d, l, x, n int32
	var y, z, A, ae, af, ag, o, ah int32
	var ai, aj, ak, al int64
	B = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+65)))
	if C == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != D {
		e = p
		goto c
	}
	m.StepsLeft = b - 1
	Fn5088(m, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = F
c:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(e))) = ai
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H + 16
b:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	if I == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != J {
		f = q
		goto e
	}
	m.StepsLeft = b - 1
	Fn5088(m, l0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = L
e:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(f))) = aj
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + 16
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+97)))
	if P == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r != Q {
		g = r
		goto g
	}
	m.StepsLeft = b - 1
	Fn5088(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = S
g:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(g))) = ak
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 16
f:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+121)))
	if V == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s != W {
		h = s
		goto i
	}
	m.StepsLeft = b - 1
	Fn5088(m, l0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Y
i:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(h))) = al
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa + 16
h:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if u == t {
		k = t
		goto j
	}
	i = u
	j = 0
	c = i
	v = j
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	if w != 0 {
		i = w
		j = c
		c = i
		v = j
		goto k
	}
	k = c
j:
	m.StepsLeft = b - 1
	ab = Fn3654(m, B, k, l0, 1)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ad == 0 {
		goto l
	}
	l = k
	n = 0
	d = l
	x = n
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = x
	if y != 0 {
		l = y
		n = d
		d = l
		x = n
		goto m
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if z == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A != ae {
		o = A
		goto o
	}
	m.StepsLeft = b - 1
	Fn5088(m, l0)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = ag
o:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah + 16
n:
	m.StepsLeft = b
	return ab
a:
	m.StepsLeft = b
	return 0
}
func Fn3261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, w, x, c, h, y, z, A, B, i, C, D, p, d, E int32
	var F, G, H, j, I, J, q, e, K, L, N, O, k, P, Q, r int32
	var l, R, S, T, U, n, V, s, W, X, o, Y, Z, aa, ab, t int32
	var ac, f, g int32
	var ad, ae, af int64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	if w&64 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[87])) = x
	c = 11253624
	h = *(*int32)(unsafe.Add(a, _consts[87]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if y == 0 {
		d = h
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[92]))
	if h != z {
		i = h
		goto f
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[87]))
	i = B
f:
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(i))) = ad
	D = *(*int32)(unsafe.Add(a, _consts[87]))
	p = D + 16
	*(*int32)(unsafe.Add(a, _consts[87])) = p
	d = p
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+81)))
	if E == 0 {
		e = d
		goto g
	}
	F = *(*int32)(unsafe.Add(a, _consts[92]))
	if d != F {
		j = d
		goto h
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[87]))
	j = H
h:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(j))) = ae
	J = *(*int32)(unsafe.Add(a, _consts[87]))
	q = J + 16
	*(*int32)(unsafe.Add(a, _consts[87])) = q
	e = q
g:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	if K == 0 {
		l = e
		goto i
	}
	L = *(*int32)(unsafe.Add(a, _consts[92]))
	if e != L {
		k = e
		goto j
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[87]))
	k = O
j:
	af = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(k))) = af
	Q = *(*int32)(unsafe.Add(a, _consts[87]))
	r = Q + 16
	*(*int32)(unsafe.Add(a, _consts[87])) = r
	l = r
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	S = *(*int32)(unsafe.Add(a, _consts[92]))
	if l != S {
		n = l
		goto k
	}
	m.StepsLeft = b - 1
	Fn5088(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[87]))
	n = U
k:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = R + -48
	V = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = V + 16
	s = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	W = *(*int32)(unsafe.Add(a, _consts[87]))
	f = (W - s) >> 4
	g = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	m.StepsLeft = b
	return g
c:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if X&1 == 0 {
		goto l
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	f = o
	g = o
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 + 56
	f = 3
	g = 0
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	Y = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[87])) = Y
	Z = 11253624
	m.StepsLeft = b - 1
	aa = Fn3238(m, Z, l0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	ac = *(*int32)(unsafe.Add(a, _consts[87]))
	f = (ac - t) >> 4
	g = aa
	goto b
}
func Fn3301(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, d, w, x, y, L, i, z, A, N, f, B, O, j, k, l int32
	var n, P, Q, o, C, p, q, r, R, c, s, S, T, U, V, e int32
	var D, E, F, W, t, h, g, G, X, u, Y, Z, aa, H, ab, I int32
	var ac, J, ad, ae, af, ag, ah, ai, v int32
	K = m.G0
	d = K - 32
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = -3
	if uint32(x) < uint32(w+x) {
		goto j
	}
	y = 1
	m.StepsLeft = b - 1
	Fn3420(m, y, 2)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 0
	j = i
	k = y
	l = i
	n = i
e:
	m.StepsLeft = b - 1
	Fn3421(m, k, j, 0, n, l)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	m.StepsLeft = b
	return
f:
	C = 11252760
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(C)))
	if p != 0 {
		goto l
	}
	c = 0
g:
	s = *(*int32)(unsafe.Add(a, uint32(f)+16))
	S = *(*int32)(unsafe.Add(a, uint32(f)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if T != 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 16
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8429930, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
n:
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	o = Q
	goto f
j:
	z = l0 + 48
	A = 9
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 8 {
		goto o
	}
	j = 1
	k = A
	l = z
	n = 18
	goto e
a:
	m.StepsLeft = b
	return
o:
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	if w == 1 {
		o = 10170688
		goto f
	}
	B = l0 + 64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O == 7 {
		goto n
	}
	j = 2
	k = A
	l = B
	n = 6
	goto e
l:
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q == 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if R != 1 {
		c = r
		goto g
	}
	if r != 0 {
		c = r
		goto g
	}
p:
	C = p + 32
	goto k
m:
	e = *(*int32)(unsafe.Add(a, uint32(s)+192))
	if e == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D&1 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E == c {
		goto c
	}
	if D&4 != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if F == 0 {
		t = E
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(F)+12))
	t = W
q:
	h = t
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h != 0 {
		goto s
	}
	g = c
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = base.B2i32(g != 0)
	if g == t {
		u = G
		goto d
	}
	if g == 0 {
		u = G
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	g = X
	goto t
c:
	H = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if ab == 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if I != 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	J = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac + J
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8501216, d+J)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
h:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn3156(m, e, Z, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
w:
	if u != 0 {
		goto c
	}
	goto h
x:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h = Y
	goto r
d:
	goto w
s:
	if h != c {
		goto x
	}
	u = 1
	goto d
i:
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	goto b
u:
	ag = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m.StepsLeft = b - 1
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	v = ah
	goto i
v:
	m.StepsLeft = b - 1
	ae = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, c, o)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = ae
	goto i
}
func Fn3311(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, w, x, g, y, e, z, l, A, B, C, d, D, E int32
	var F, n, G, o, H, I, J, i, p, K, j, L, f, N, q, r int32
	var s, O, k, t, P, h, Q int32
	var R int64
	u = m.G0
	c = u - 32
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	m.StepsLeft = b - 1
	w = Fn3462(m, v, 8466404, c+16)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if -1 < g {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8555421, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	if z&1 == 0 {
		goto c
	}
	l = 0
	m.StepsLeft = b - 1
	Fn5351(m, l, 8484730, l)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
c:
	B = *(*int32)(unsafe.Add(a, _consts[93]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+27)))
	if C&2 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	d = Fn4805(m)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8391962, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	if n&128 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
f:
	I = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(g) < uint32(I) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3433(m, 1, 8452625, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
g:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
h:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(g) < uint32(p) {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+56))
	j = 4
	L = *(*int32)(unsafe.Add(a, uint32(i)+44))
	f = e + K<<(uint(j)%32) + L<<(uint(j)%32) + (g-p)<<(uint(j)%32) + 48
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if N == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q&65280 == 0 {
		h = f
		goto d
	}
	if q&255 != 10 {
		k = f
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	s = r + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if O == 0 {
		h = s
		goto d
	}
	k = s
k:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = P + 1
	h = k
d:
	R = *(*int64)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(l1))) = R
	goto a
i:
	f = e + g<<4 + 48
	goto j
}
func Fn3347(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, i, j, B, e, f, C, D, k, E, F, g, G, H, l int32
	var I, J, K, L, n, o, N, O, P, Q, p, d, R, h, S, q int32
	var T, U, V, W, X, Y, Z, r, s, t, u, v, w, x, y, z int32
	var aa int32
	A = m.G0
	c = A - 16
	m.G0 = c
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 == 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 3)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	w = e
	x = i
	y = e
	z = e
f:
	m.StepsLeft = b - 1
	Fn3421(m, x, y, 0, w, z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
e:
	f = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 6 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
h:
	g = l0 + 64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G != 6 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
j:
	if j == 2 {
		d = 0
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	switch K + -2 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	n = 3
	o = l0 + 80
	m.StepsLeft = b - 1
	N = Fn3443(m, o, c+7, n)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto m
	}
	t = 2
	u = n
	v = o
n:
	w = t
	x = 9
	y = u
	z = v
	goto f
a:
	m.StepsLeft = b
	return
d:
	t = 4
	u = r
	v = s
	goto n
g:
	k = 1
	m.StepsLeft = b - 1
	E = Fn3453(m, f, c+12, k)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		r = k
		s = f
		goto d
	}
	goto h
i:
	l = 2
	m.StepsLeft = b - 1
	I = Fn3453(m, g, c+8, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		r = l
		s = g
		goto d
	}
	goto j
b:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	h = Fn4822(m, R, 0, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if h == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(q)+12))
	m.StepsLeft = b - 1
	U = Fn3531(m, q+16, T, h, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if Q&1 != 0 {
		goto q
	}
	p = 128
r:
	d = p
	goto b
k:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(P)
	d = 128
	goto b
l:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(L)
	d = 0
	goto b
q:
	p = 0
	goto r
o:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 16
	m.StepsLeft = b - 1
	Fn5342(m, 2, 8496753, c)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3437(m, 2, W, h)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn3372(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, g, ay, az, aA, v, V, W, w, h, x, y, l, z, aB, aC int32
	var X, Y, Z, aa, n, o, aD, aE, aF, ab, aG, c, aH, ac, aI, aJ int32
	var A, B, aK, ad, C, ae, p, q, aL, af, aM, aN, ag, D, ah, E int32
	var F, aO, G, aP, aQ, ai, aR, aS, H, I, aj, e, d, k, ak, f int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, i, a1, al, J, a2, am, K, a3 int32
	var an, L, a4, ao, N, a5, ap, O, a6, aq, ar, a7, P, as, a8, at int32
	var au, r, a9, Q, ba, bb, R, bc, S, av, bd, be, aw, bf, bg, s int32
	var T, j, bh, U, bi, bj, bk, bl, t, bm, bn, bo, bp, u int32
	_, _, _, _ = aG, aI, aS, bo
	ax = m.G0
	g = ax - 16
	m.G0 = g
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 12
	m.StepsLeft = b - 1
	az = Fn3462(m, ay, 8523688, g)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	V = 8498167
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if W == 0 {
		aa = V
		goto q
	}
	w = v + 17
	h = V
	x = 4
	y = W
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = y & 255
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if z == 0 {
		n = h
		o = l
		goto c
	}
	if x == 0 {
		n = h
		o = l
		goto c
	}
	if y&255 == z {
		goto s
	}
	m.StepsLeft = b - 1
	aB = Fn7086(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aC = Fn7086(m, z)
	a = m.M
	b = m.StepsLeft
	if aB != aC {
		n = h
		o = l
		goto c
	}
s:
	X = 1
	Y = h + X
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if Z != 0 {
		w = w + X
		h = Y
		x = x + -1
		y = Z
		goto r
	}
	aa = Y
q:
	n = aa
	o = 0
c:
	m.StepsLeft = b - 1
	aD = Fn7086(m, o)
	a = m.M
	b = m.StepsLeft
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	m.StepsLeft = b - 1
	aF = Fn7086(m, aE)
	a = m.M
	b = m.StepsLeft
	if aD-aF == 0 {
		goto t
	}
	ab = 0
	aG = 11250896
	m.StepsLeft = b - 1
	c = Fn5184(m, v, ab)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac != 0 {
		A = ac
		goto u
	}
	m.StepsLeft = b - 1
	aI = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = aJ
u:
	B = *(*int32)(unsafe.Add(a, _consts[94]))
	aK = *(*int32)(unsafe.Add(a, _consts[95]))
	ad = *(*int32)(unsafe.Add(a, uint32(B+(aK|A)<<2)))
	if ad == -1 {
		goto g
	}
	C = B + ad
	ae = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ae == c {
		E = C
		goto h
	}
	p = C
	q = ae
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aL != A {
		goto d
	}
	if q == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != aM {
		goto d
	}
	m.StepsLeft = b - 1
	aN = Fn7207(m, q+16, c+16, af)
	a = m.M
	b = m.StepsLeft
	if aN == 0 {
		E = p
		goto h
	}
d:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ag == -1 {
		goto g
	}
	D = B + ag
	ah = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ah != c {
		p = D
		q = ah
		goto v
	}
	E = D
h:
	F = E
w:
	if F == 0 {
		G = ab
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aO
x:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aP&64 != 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
i:
	if G != 0 {
		S = G
		goto j
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
j:
	av = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if av == 0 {
		goto z
	}
	m.StepsLeft = b - 1
	bd = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bd
z:
	aw = *(*int32)(unsafe.Add(a, _consts[96]))
	bf = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	s = bg
	T = bf * 24
	j = base.B2i32(av != 0)
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 0 {
		goto B
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if bh == 0 {
		u = j
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bi != 1 {
		u = j
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if bj != S {
		u = j
		goto e
	}
	if j&1 != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	bk = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bk
C:
	t = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bm&64 != 0 {
		goto D
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bn + 1
D:
	m.StepsLeft = b - 1
	bo = Fn3492(m, l1, t)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	u = 1
e:
	s = s + 24
	T = T + -24
	j = u
	goto A
t:
	aS = 11250896
	H = 8482683
	I = 4
	aj = 0
	e = 5381
	d = aj
	k = aj
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = I + k
	if uint32(ak) < 8 {
		goto F
	}
	f = 33
	aT = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[97]))))
	aU = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[98]))))
	aV = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))))
	aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[101]))))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[103]))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[104]))))
	e = (((((((e*f+aT)*f+aU)*f+aV)*f+aW)*f+aX)*f+aY)*f+aZ)*f + a0
	d = d + 8
	k = k + -8
	goto E
g:
	F = 0
	goto w
G:
	if R == 0 {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	S = bc
	goto j
F:
	i = H - k
	switch ak {
	default:
		P = e
	case 1:
		goto H
	case 2:
		ap = e
		O = i
		goto k
	case 3:
		goto I
	case 4:
		an = e
		L = i
		goto l
	case 5:
		goto J
	case 6:
		al = e
		J = i
		goto m
	case 7:
		goto K
	}
L:
	as = *(*int32)(unsafe.Add(a, _consts[94]))
	a8 = *(*int32)(unsafe.Add(a, _consts[95]))
	at = as + (a8|P)<<2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au != -1 {
		goto N
	}
	R = 0
O:
	goto G
n:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	P = aq*33 + a7
	goto L
k:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aq = ap*33 + a6
	ar = O + 1
	goto n
o:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	ap = ao*33 + a5
	O = N + 1
	goto k
l:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ao = an*33 + a4
	N = L + 1
	goto o
p:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	an = am*33 + a3
	L = K + 1
	goto l
m:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	am = al*33 + a2
	K = J + 1
	goto p
K:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+uint32(_consts[97]))))
	al = e*33 + a1
	J = H - k + 1
	goto m
H:
	aq = e
	ar = i
	goto n
I:
	ao = e
	N = i
	goto o
J:
	am = e
	K = i
	goto p
N:
	r = as + au
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a9 != P|-2147483648 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if Q == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if ba != I {
		goto f
	}
	m.StepsLeft = b - 1
	bb = Fn7207(m, Q+16, H, I)
	a = m.M
	b = m.StepsLeft
	if bb == 0 {
		R = r
		goto O
	}
f:
	at = r + 12
	goto M
B:
	if j&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3379(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, t, f, u, v, w, x, y, g, h, z, A, i, j, B int32
	var k, C, l, c, n, D, o, E, p, e, F, q, G, r, H, I int32
	var J, K, L, N int32
	_, _ = H, J
	if l0 == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if d == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if s != 11250240 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = t + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
j:
	m.StepsLeft = b - 1
	Fn5345(m, 16, 8486335, 0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if F == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if q == 11250240 {
		goto c
	}
	if q == 11250568 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5356(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if r == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	H = Fn3380(m, r, 1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	m.StepsLeft = b
	return
k:
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if p == 0 {
		goto j
	}
	e = p
	goto d
e:
	B = 0
	k = *(*int32)(unsafe.Add(a, _consts[106]))
	if k == B {
		c = j
		goto l
	}
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32))(m, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[93]))
	if l == 0 {
		goto b
	}
	c = l
l:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if D == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if E == 149 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 11253092
	goto b
f:
	i = *(*int32)(unsafe.Add(a, _consts[93]))
	if i == 0 {
		goto k
	}
	j = i
	goto e
g:
	m.StepsLeft = b - 1
	Fn3374(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	g = *(*int32)(unsafe.Add(a, _consts[93]))
	if g != 0 {
		j = g
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, _consts[108]))
	if h == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[109]))
	if h != A {
		e = l0
		goto d
	}
	goto b
h:
	m.StepsLeft = b - 1
	Fn3374(m, l0, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = l0
	m.StepsLeft = b
	return
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	J = Fn3380(m, e, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5330(m, 8515324, 223)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3391(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, k, b, f, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, d, D, E, g, F, G, H, I, J, K, L int32
	var N, h, O, i, j, P, Q, R, S, T int32
	_ = w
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
	n = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 59
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	m.StepsLeft = c - 1
	o = Fn3462(m, l, 8568850, b)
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
	t = Fn3387(m, l0, b, q, r, s)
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
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[111]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+112))
	m.StepsLeft = c - 1
	Fn3555(m, x, y, A, b+40)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if C != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&64 != 0 {
		g = 6
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
	g = 262
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = c - 1
	Fn3388(m, F, G, 3, I, b+40)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	if K != 0 {
		goto b
	}
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	if L != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = N
f:
	j = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.StepsLeft = c - 1
	Fn3388(m, P, Q, j, S, b+40)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	m.StepsLeft = c
	return
a:
	m.StepsLeft = c
	return
e:
	h = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == h {
		goto b
	}
	i = h
	goto f
}
func Fn3404(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, c, e, ar, C, D, as, E, at, au, F, G, H, u, av, f int32
	var g, I, aw, v, J, K, ax, L, ay, N, O, n, P, o, Q, R int32
	var az, S, aA, aB, T, w, aC, U, aD, V, aE, aF, aG, aH, aI, j int32
	var W, d, aJ, p, aK, q, aL, X, r, aM, x, h, Y, Z, aa, ab int32
	var y, ac, ad, ae, z, af, ag, aN, k, i, l, aO, ah, ai, aj, aP int32
	var aQ, aR, ak, al, s, A, aS, t, aT, aU, aV, aW, am, B, aX, an int32
	var ao, aY, aZ, ap, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba int64
	aq = m.G0
	c = aq - 32
	m.G0 = c
	m.StepsLeft = b - 1
	e = Fn3221(m, l0)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D == C {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if as&2 == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if E == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	au = *(*int32)(unsafe.Add(a, uint32(at+E)))
	F = au
i:
	G = e + 32
	H = D << 4
	u = *(*int32)(unsafe.Add(a, uint32(F)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if av == 1 {
		goto j
	}
	f = u
	g = G
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 4
	aw = *(*int32)(unsafe.Add(a, uint32(f+I)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	J = 8
	K = *(*int32)(unsafe.Add(a, uint32(f+J)))
	*(*int32)(unsafe.Add(a, uint32(g+J))) = K
	*(*int32)(unsafe.Add(a, uint32(g+I))) = aw
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if K&65280 == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ax + 1
l:
	L = 12
	ay = *(*int32)(unsafe.Add(a, uint32(f+L)))
	*(*int32)(unsafe.Add(a, uint32(g+L))) = ay
	N = 16
	O = f + N
	if O != u+H {
		f = O
		g = g + N
		goto k
	}
e:
	az = *(*int32)(unsafe.Add(a, _consts[93]))
	if az == 0 {
		goto m
	}
	S = 0
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	m.StepsLeft = b - 1
	Fn3369(m, c, S, aA<<1&2, S)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
n:
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = *(*int32)(unsafe.Add(a, _consts[111]))
	if T == w {
		V = w
		goto o
	}
	m.StepsLeft = b - 1
	aC = Fn5173(m, T, w)
	a = m.M
	b = m.StepsLeft
	if aC&1 != 0 {
		goto p
	}
	U = 11250216
q:
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aD
o:
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+120))
	m.StepsLeft = b - 1
	Fn3388(m, V, e, 5, aF, c)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[108]))
	if l0 == aH {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, _consts[109]))
	if l0 != aI {
		goto s
	}
r:
	j = *(*int32)(unsafe.Add(a, _consts[84]))
	if j != 0 {
		goto t
	}
s:
	m.StepsLeft = b - 1
	W = Fn4810(m)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto u
	}
	d = 8519145
v:
	if d&3 == 0 {
		h = d
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aJ != 0 {
		goto w
	}
	i = d - d
x:
	m.StepsLeft = b - 1
	l = Fn5415(m, i&-8+24)
	a = m.M
	b = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	ai = l + 16
	if i == ah {
		goto y
	}
	base.MemoryCopy(m, ai, d, i)
y:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+i))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.StepsLeft = b - 1
	Fn3388(m, aj, e, 3, aQ, c+16)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[113]))
	if ak != -1 {
		an = ak
		goto g
	}
	al = 11252760
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(al)))
	if s != 0 {
		goto A
	}
	ao = 0
B:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
C:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	m.StepsLeft = b - 1
	Fn3388(m, a5, e, 4, a7, c+16)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 == 0 {
		m.G0 = c + 32
		m.StepsLeft = b
		return e
	}
a:
	m.StepsLeft = b
	return 0
f:
	F = l0 + 28
	goto i
j:
	n = u
	P = H
	o = G
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(o))) = ba
	Q = 16
	R = P + -16
	if R != 0 {
		n = n + Q
		P = R
		o = o + Q
		goto D
	}
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(c))) = 10170688
	goto n
p:
	U = 11250092
	goto q
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aY&64 != 0 {
		ap = 6
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ + 1
	ap = 262
E:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.StepsLeft = b - 1
	Fn3388(m, a0, e, 3, a2, c+16)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a4
	goto C
u:
	d = W + 16
	goto v
c:
	i = k - d
	goto x
b:
	Y = h + -5
	Z = h + -4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 4
	ab = Y + aa
	y = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = y
		goto F
	}
	ae = ab
	z = y
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = ae + af
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aN != 0 {
		ae = ag
		z = z + af
		goto G
	}
	k = ag
	goto c
w:
	p = d + 1
	if p&3 == 0 {
		h = p
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aK == 0 {
		k = p
		goto c
	}
	q = d + 2
	if q&3 == 0 {
		h = q
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aL == 0 {
		k = q
		goto c
	}
	X = 3
	r = d + X
	if r&X == 0 {
		h = r
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aM == 0 {
		k = r
		goto c
	}
	x = d + 4
	if x&3 != 0 {
		k = x
		goto c
	}
	h = x
	goto b
g:
	ao = an
	goto B
H:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)+64))
	B = aT
h:
	aX = *(*int32)(unsafe.Add(a, uint32(B)+20))
	an = aX
	goto g
A:
	A = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if A == 0 {
		goto J
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aS != 1 {
		goto H
	}
J:
	al = s + 32
	goto z
I:
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	if aU == 0 {
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(t)+24)))
	if aV != 149 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aW != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, _consts[107]))
	if am != 0 {
		B = am
		goto h
	}
d:
	B = t
	goto h
}
func Fn3531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, f, o, D, g, E, h, p, F, G, H, I, c, q, r, s int32
	var t, u, i, v, J, K, L, w, N, O, P, Q, d, x, y, z int32
	var j, A, R, S, T, l, U, V, e, W, X, Y, Z, aa, ab, B int32
	var ac, n, ad, ae, af, ag, k int32
	C = m.G0
	f = C - 16
	m.G0 = f
	if l3 == 0 {
		g = l3
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[115]))
	if o == 0 {
		g = l3
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+76)))
	g = base.B2i32(D != 2)
c:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if E != 92 {
		goto f
	}
	h = l1 + -1
	p = h&-8 + 24
	if g == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	F = Fn5420(m, p)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	q = 150
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	s = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = c + 16
	u = l0 + s
	i = r
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = u + i
	if uint32(u+h) <= uint32(v) {
		goto j
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(t+i))) = uint8(K)
	i = i + 1
	goto i
d:
	m.StepsLeft = b - 1
	Fn4867(m, l, 8426350)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[116]))
	m.StepsLeft = b - 1
	e = m.T0[V].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 14
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	X = *(*int32)(unsafe.Add(a, _consts[80]))
	m.StepsLeft = b - 1
	Y = Fn5225(m, X, e, f)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aa&64 != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	B = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	if Y != 0 {
		goto k
	}
	k = -1
b:
	m.G0 = f + 16
	m.StepsLeft = b
	return k
f:
	w = l1&-8 + 24
	if g == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	N = Fn5420(m, w)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
	x = 150
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	z = d + 16
	j = y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = l0 + j
	if uint32(l0+l1) <= uint32(A) {
		goto o
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(z+j))) = uint8(S)
	j = j + 1
	goto n
g:
	m.StepsLeft = b - 1
	H = Fn5415(m, p)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		c = H
		q = 22
		goto h
	}
a:
	m.StepsLeft = b
	return 0
p:
	l = c
	goto d
j:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(t+h))) = uint8(L)
	goto p
l:
	m.StepsLeft = b - 1
	P = Fn5415(m, w)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = P
	x = 22
	goto m
q:
	l = d
	goto d
o:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(z+l1))) = uint8(T)
	goto q
k:
	n = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ad != 2 {
		k = n
		goto b
	}
	ae = 0
	af = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if af&1 == ae {
		k = n
		goto b
	}
	m.StepsLeft = b - 1
	Fn393(m, l2, e)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = n
	goto b
}
func Fn3534(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, E, F, G, H, I, J, h, K, L, d, N, i, O, P, Q int32
	var s, R, t, S, u, v, l, T, U, e, V, W, f, j, q, X int32
	var Y, Z, w, aa, x, ab, y, z, n, ac, ad, g, ae, af, o, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, A int32
	var B, aw, p, ax, C, ay, az, aA, aB, k, aC, aD, D, aE, aF, aG int32
	var aH, aI, aJ, r int32
	c = l0
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch E + -6 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	case 4:
		goto n
	}
	m.StepsLeft = b - 1
	aI = Fn5123(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = aI
c:
	m.StepsLeft = b
	return r
n:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	c = aH + 8
	goto j
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aw = *(*int32)(unsafe.Add(a, _consts[77]))
	if B != aw {
		goto o
	}
	p = A + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	if ax&128 == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if C == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C)+4))
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	aA = Fn4892(m, ay, az)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = b
	return aA
l:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if N != 2 {
		goto b
	}
	i = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if O&4 == i {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(P) <= uint32(i) {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = Q + 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if R != 0 {
		e = s
		goto f
	}
e:
	e = 0
f:
	if e == 0 {
		f = i
		goto g
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if V == 10 {
		goto q
	}
	f = e
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	q = 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if X&4 == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(Y) <= uint32(q) {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = Z + 16
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aa != 0 {
		g = w
		goto i
	}
h:
	g = 0
i:
	if g == 0 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ae != 10 {
		o = g
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	o = af + 8
s:
	if f == 0 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if ag == 6 {
		goto t
	}
b:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+204))
	m.StepsLeft = b
	return ai
k:
	if l1 == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	I = Fn4892(m, G, H)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.StepsLeft = b
	return I
u:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if K&64 != 0 {
		r = h
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	m.StepsLeft = b
	return h
a:
	m.StepsLeft = b
	return 0
t:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch aj + -6 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+204))
	m.StepsLeft = b
	return av
p:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	u = t + (S|i)<<2
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == -1 {
		goto e
	}
	l = t + v
	T = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if T != i {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if U == 0 {
		e = l
		goto f
	}
y:
	u = l + 12
	goto x
q:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	f = W + 8
	goto g
r:
	x = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	y = x + (ab|q)<<2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == -1 {
		goto h
	}
	n = x + z
	ac = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ac != q {
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ad == 0 {
		g = n
		goto i
	}
A:
	y = n + 12
	goto z
w:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	as = Fn4892(m, aq, ar)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.StepsLeft = b
	return as
v:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	am = Fn4892(m, ak, al)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.StepsLeft = b
	return am
o:
	D = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	m.StepsLeft = b - 1
	aF = Fn5300(m, D+16, aE, 8490359, 10)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = b
	return aF
d:
	k = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aC&64 != 0 {
		r = k
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
	m.StepsLeft = b
	return k
}
func Fn3562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, w, x, y, z, A, e, B, k, C, l, D, n, E, F int32
	var o, G, H, I, p, q, J, f, K, L, i, N, r, O, P, s int32
	var Q, h, R, g, S, t, T, u, U, V, j, W, c int32
	var X, Y, Z int64
	_, _ = z, O
	v = m.G0
	d = v - 32
	m.G0 = d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if w&16 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn3467(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto c
	}
	c = -1
a:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
c:
	z = 324
	A = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, _consts[118])) = l0
	m.StepsLeft = b - 1
	e = Fn3162(m, l0, l1, 1, d+12)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = A
	k = -1
	if e == 0 {
		c = k
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if C == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if E&33554431 != 0 {
		goto h
	}
	f = l2
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if K == 0 {
		j = e
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L != 10 {
		h = e
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if N == 0 {
		goto j
	}
	r = 0
	m.StepsLeft = b - 1
	O = Fn3636(m, e, f, 2, r)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P == 0 {
		c = r
		goto a
	}
b:
	m.StepsLeft = b
	return 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X
	o = d + 16
	m.StepsLeft = b - 1
	G = Fn3590(m, n, o, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		f = o
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if I == 0 {
		c = k
		goto a
	}
	p = -1
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = J + p
	c = p
	goto a
f:
	c = 0
	goto a
d:
	Z = *(*int64)(unsafe.Add(a, uint32(f)))
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(j))) = Z
	goto f
e:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = Y
	g = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	t = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5094(m, g)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto f
j:
	s = i + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if Q == 0 {
		j = s
		goto d
	}
	h = s
	goto e
k:
	u = 0
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if U&-1008 != 0 {
		c = u
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	c = u
	goto a
}
func Fn3591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, o, R, S, w, T, d, U, V, W, X, h, Y, x, Z, aa int32
	var y, ab, ac, ad, ae, p, e, z, af, A, B, q, r, C, D, ag int32
	var ah, E, i, F, j, G, ai, s, k, aj, H, ak, al, I, am, an int32
	var ao, ap, t, f, aq, J, K, u, v, L, N, ar, as, O, l, P int32
	var n, Q, c int32
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if g&4194304 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if g&524288 == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	R = Fn4781(m, l0, o, l2)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	m.StepsLeft = a
	return R
a:
	m.StepsLeft = a
	return c
f:
	if l2 != l0 {
		goto h
	}
	if g&32768 != 0 {
		c = 1
		goto a
	}
h:
	s = 0
	if g&16777216 == s {
		c = s
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(k)+4)))
	if aj&32 == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(b, uint32(k)))
	ak = *(*int32)(unsafe.Add(b, _consts[119]))
	if uint32(ak) <= uint32(int32(uint32(H+-1)>>2)) {
		goto j
	}
	al = *(*int32)(unsafe.Add(b, _consts[4]))
	I = *(*int32)(unsafe.Add(b, uint32(al+H)))
	if I != 0 {
		f = I
		goto k
	}
j:
	m.StepsLeft = a - 1
	am = Fn4822(m, k, 0, 128)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	t = am
l:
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
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	if aq&1 == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(b, uint32(l2)+268))
	if J != 0 {
		goto n
	}
	Q = 0
o:
	c = Q
	goto a
g:
	w = o + 4
	T = *(*int32)(unsafe.Add(b, uint32(o)))
	d = w
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(w+T<<3) <= uint32(d) {
		goto q
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(d+6))))
	if U&8 == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	W = Fn4781(m, l0, V, l2)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto e
	}
	m.StepsLeft = a
	return 1
b:
	m.StepsLeft = a
	return 0
q:
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+5)))
	m.StepsLeft = a
	return base.B2i32(l2 == l0) & int32(uint32(ai)>>7)
e:
	d = d + 8
	goto p
r:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	if Y&32 == 0 {
		goto s
	}
	x = *(*int32)(unsafe.Add(b, uint32(h)))
	Z = *(*int32)(unsafe.Add(b, _consts[119]))
	if uint32(Z) <= uint32(int32(uint32(x+-1)>>2)) {
		goto t
	}
	aa = *(*int32)(unsafe.Add(b, _consts[4]))
	y = *(*int32)(unsafe.Add(b, uint32(aa+x)))
	if y != 0 {
		e = y
		goto u
	}
t:
	m.StepsLeft = a - 1
	ab = Fn4822(m, h, 0, 128)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	p = ab
v:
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
	af = int32(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
	if af&1 == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(b, uint32(l2)+268))
	if A != 0 {
		goto x
	}
	G = 0
y:
	if G != 0 {
		c = z
		goto a
	}
	goto e
s:
	m.StepsLeft = a - 1
	ad = Fn4782(m, h, l0)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	p = ad
	goto v
c:
	G = j
	goto y
w:
	E = l2
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = *(*int32)(unsafe.Add(b, uint32(E)+8))
	F = base.B2i32(i == e)
	if i == e {
		j = F
		goto c
	}
	if i != 0 {
		E = i
		goto z
	}
	j = F
	goto c
x:
	B = A + 1
	q = 0
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = B + -1
	C = 0
	D = base.B2i32(r != C)
	if r == C {
		j = D
		goto c
	}
	ag = *(*int32)(unsafe.Add(b, uint32(l2)+284))
	ah = *(*int32)(unsafe.Add(b, uint32(ag+q)))
	if ah != e {
		B = r
		q = q + 4
		goto A
	}
	j = D
	goto c
i:
	m.StepsLeft = a - 1
	ao = Fn4782(m, k, l0)
	b = m.M
	a = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	t = ao
	goto l
d:
	Q = n
	goto o
m:
	O = l2
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(O)+8))
	P = base.B2i32(l == f)
	if l == f {
		n = P
		goto d
	}
	if l != 0 {
		O = l
		goto B
	}
	n = P
	goto d
n:
	K = J + 1
	u = 0
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = K + -1
	L = 0
	N = base.B2i32(v != L)
	if v == L {
		n = N
		goto d
	}
	ar = *(*int32)(unsafe.Add(b, uint32(l2)+284))
	as = *(*int32)(unsafe.Add(b, uint32(ar+u)))
	if as != f {
		K = v
		u = u + 4
		goto C
	}
	n = N
	goto d
}
func Fn3593(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b, f, g, v, w, d, h, i, x, j, k, y, z, A, B int32
	var C, D, l, n, E, F, e, o, p, G, q, r, H, I, J, s int32
	var t, K int32
	u = m.G0
	b = u - 64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if v == 1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[120]))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		goto c
	}
	i = 8581403
	j = i
	k = i
d:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	B = *(*int32)(unsafe.Add(a, uint32(g)+100))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+20))
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b+60))) = l
	*(*int32)(unsafe.Add(a, uint32(b+52))) = D
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B + 16
	if l == A {
		goto e
	}
	n = 8400869
f:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y + 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	m.StepsLeft = c - 1
	Fn5351(m, w, 8502347, b+32)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
g:
	m.G0 = b + 64
	m.StepsLeft = c
	return
a:
	F = *(*int32)(unsafe.Add(a, _consts[120]))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != 0 {
		goto h
	}
	p = 8581403
	q = p
	r = p
i:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	if s == J {
		goto j
	}
	t = 8400869
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H + 16
	m.StepsLeft = c - 1
	Fn5351(m, F, 8502278, b)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto g
c:
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j = 8550478
	k = x + 16
	goto d
e:
	n = 8391458
	goto f
b:
	m.StepsLeft = c
	return
h:
	G = *(*int32)(unsafe.Add(a, uint32(o)+4))
	q = G + 16
	r = 8550478
	goto i
j:
	t = 8391458
	goto k
}
func Fn3603(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, v, c, e, l, n, f, w, o, x, y, z, A, p, B, C int32
	var D, E, q, F, G, H, g, I, r, J, K, L, h, N, d, i int32
	var O, j, P, Q, k, R, S, T, s, U, t, V, W int32
	u = 0
	v = m.G0
	c = v - 64
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if n == u {
		d = e
		i = l
		goto d
	}
	m.StepsLeft = b - 1
	f = Fn217(m, n, 8496188, 9, 0)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		h = e
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if w == 0 {
		h = e
		goto c
	}
	o = 0
	x = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	y = *(*int32)(unsafe.Add(a, _consts[121]))
	m.StepsLeft = b - 1
	z = Fn219(m, c+48, y, f, l, o)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto e
	}
	p = 0
	B = *(*int32)(unsafe.Add(a, _consts[121]))
	C = *(*int32)(unsafe.Add(a, uint32(c)+48))
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+108))
	m.StepsLeft = b - 1
	q = Fn3563(m, B, C, E, p, p)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if G != 6 {
		g = x
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	g = H
f:
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	if I != 0 {
		goto g
	}
	r = 8581403
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r
	m.StepsLeft = b - 1
	J = Fn5315(m, 0, 8523159, c+32)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = J
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = h
	i = N
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if O == 1 {
		goto i
	}
	j = 512
j:
	if i == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	k = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q + k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P + k
	m.StepsLeft = b - 1
	Fn5343(m, j, 8523325, c+k)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&64 != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	t = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto b
	}
	if s&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = c + 64
	m.StepsLeft = b
	return
e:
	m.StepsLeft = b - 1
	Fn5095(m, c+48)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
g:
	r = 8570457
	goto h
i:
	j = 2
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 16
	m.StepsLeft = b - 1
	Fn5343(m, j, 8523434, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, d, D, E, F, G, H, I, J, K, e, f, L, N int32
	var h, O, p, i, j, k, q, r, s, t, u, l, P, Q, g, R int32
	var v, S, w, T, U, V, x, W, y, X, Y, Z, aa, z, ab, ac int32
	var ad, A int32
	var ae, af, ag, ah, n, o float64
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D + -4 {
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
	Z = Fn3765(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = Z
m:
	m.StepsLeft = b
	return A
c:
	m.StepsLeft = b
	return l1 + 56
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if ab != 1 {
		A = z
		goto m
	}
	m.StepsLeft = b - 1
	ac = Fn3659(m, l0, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b
	return ac
e:
	if base.F64_eq(o, n) != 0 {
		goto c
	}
	goto d
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if K != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != f {
		goto n
	}
	g = 1
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if R == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	w = S + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5416(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if V == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	y = W + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	if g != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch I + -4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto b
	}
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch E + -4 {
	case 0:
		goto q
	case 1:
	default:
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	n = ae
	o = base.F64_convert_i32_s(H)
	goto e
q:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != G {
		goto d
	}
	goto c
o:
	ah = *(*float64)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(J)
	o = ah
	goto e
p:
	af = *(*float64)(unsafe.Add(a, uint32(c)))
	ag = *(*float64)(unsafe.Add(a, uint32(d)))
	n = af
	o = ag
	goto e
n:
	L = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < L {
		goto r
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if N < 58 {
		goto s
	}
r:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == O {
		goto t
	}
	g = 0
	goto f
s:
	m.StepsLeft = b - 1
	P = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto f
t:
	p = 16
	i = 0
	if h == i {
		l = i
		goto i
	}
	j = e + p
	k = f + p
	q = h
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto v
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto u
	}
	l = i
i:
	g = base.B2i32(l == 0)
	goto f
v:
	l = r - s
	goto i
a:
	m.StepsLeft = b
	return 0
}
func Fn3771(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, d, D, E, F, G, H, I, J, K, e, f, L, N int32
	var h, O, p, i, j, k, q, r, s, t, u, l, P, Q, g, R int32
	var v, S, w, T, U, V, x, W, y, X, Y, Z, aa, z, ab, ac int32
	var ad, A int32
	var ae, af, ag, ah, n, o float64
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D + -4 {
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
	Z = Fn3765(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = Z
m:
	m.StepsLeft = b
	return A
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if ab != 1 {
		A = z
		goto m
	}
	m.StepsLeft = b - 1
	ac = Fn3659(m, l0, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b
	return ac
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_eq(o, n) != 0 {
		goto c
	}
	goto d
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if K != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != f {
		goto n
	}
	g = 1
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if R == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	w = S + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5416(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if V == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	y = W + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	if g != 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch I + -4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto b
	}
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch E + -4 {
	case 0:
		goto q
	case 1:
	default:
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	n = ae
	o = base.F64_convert_i32_s(H)
	goto e
q:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != G {
		goto d
	}
	goto c
o:
	ah = *(*float64)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(J)
	o = ah
	goto e
p:
	af = *(*float64)(unsafe.Add(a, uint32(c)))
	ag = *(*float64)(unsafe.Add(a, uint32(d)))
	n = af
	o = ag
	goto e
n:
	L = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < L {
		goto r
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if N < 58 {
		goto s
	}
r:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == O {
		goto t
	}
	g = 0
	goto f
s:
	m.StepsLeft = b - 1
	P = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto f
t:
	p = 16
	i = 0
	if h == i {
		l = i
		goto i
	}
	j = e + p
	k = f + p
	q = h
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto v
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto u
	}
	l = i
i:
	g = base.B2i32(l == 0)
	goto f
v:
	l = r - s
	goto i
a:
	m.StepsLeft = b
	return 0
}
func Fn3787(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, d, D, E, F, G, H, I, J, K, e, f, L, N int32
	var h, O, p, i, j, k, q, r, s, t, u, l, P, Q, g, R int32
	var v, S, w, T, U, V, x, W, y, X, Y, Z, aa, z, ab, ac int32
	var ad, A int32
	var ae, af, ag, ah, n, o float64
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D + -4 {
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
	Z = Fn3782(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = Z
m:
	m.StepsLeft = b
	return A
c:
	m.StepsLeft = b
	return l1 + 56
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if ab != 1 {
		A = z
		goto m
	}
	m.StepsLeft = b - 1
	ac = Fn3659(m, l0, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b
	return ac
e:
	if base.F64_ne(o, n) != 0 {
		goto c
	}
	goto d
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if K != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != f {
		goto n
	}
	g = 1
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if R == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	w = S + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5416(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if V == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	y = W + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	if g == 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch I + -4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto b
	}
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch E + -4 {
	case 0:
		goto q
	case 1:
	default:
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	n = ae
	o = base.F64_convert_i32_s(H)
	goto e
q:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if F == G {
		goto d
	}
	goto c
o:
	ah = *(*float64)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(J)
	o = ah
	goto e
p:
	af = *(*float64)(unsafe.Add(a, uint32(c)))
	ag = *(*float64)(unsafe.Add(a, uint32(d)))
	n = af
	o = ag
	goto e
n:
	L = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < L {
		goto r
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if N < 58 {
		goto s
	}
r:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == O {
		goto t
	}
	g = 0
	goto f
s:
	m.StepsLeft = b - 1
	P = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto f
t:
	p = 16
	i = 0
	if h == i {
		l = i
		goto i
	}
	j = e + p
	k = f + p
	q = h
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto v
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto u
	}
	l = i
i:
	g = base.B2i32(l == 0)
	goto f
v:
	l = r - s
	goto i
a:
	m.StepsLeft = b
	return 0
}
func Fn3788(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, c, C, d, D, E, F, G, H, I, J, K, e, f, L, N int32
	var h, O, p, i, j, k, q, r, s, t, u, l, P, Q, g, R int32
	var v, S, w, T, U, V, x, W, y, X, Y, Z, aa, z, ab, ac int32
	var ad, A int32
	var ae, af, ag, ah, n, o float64
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch D + -4 {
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
	Z = Fn3782(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = Z
m:
	m.StepsLeft = b
	return A
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if ab != 1 {
		A = z
		goto m
	}
	m.StepsLeft = b - 1
	ac = Fn3659(m, l0, z)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b
	return ac
d:
	m.StepsLeft = b
	return l1 + 56
e:
	if base.F64_ne(o, n) != 0 {
		goto c
	}
	goto d
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if K != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != f {
		goto n
	}
	g = 1
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if R == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	w = S + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5416(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if V == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	y = W + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5416(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	if g == 0 {
		goto c
	}
	goto d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch I + -4 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto b
	}
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch E + -4 {
	case 0:
		goto q
	case 1:
	default:
		goto b
	}
	ae = *(*float64)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	n = ae
	o = base.F64_convert_i32_s(H)
	goto e
q:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if F == G {
		goto d
	}
	goto c
o:
	ah = *(*float64)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(J)
	o = ah
	goto e
p:
	af = *(*float64)(unsafe.Add(a, uint32(c)))
	ag = *(*float64)(unsafe.Add(a, uint32(d)))
	n = af
	o = ag
	goto e
n:
	L = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < L {
		goto r
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if N < 58 {
		goto s
	}
r:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == O {
		goto t
	}
	g = 0
	goto f
s:
	m.StepsLeft = b - 1
	P = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = P
	goto f
t:
	p = 16
	i = 0
	if h == i {
		l = i
		goto i
	}
	j = e + p
	k = f + p
	q = h
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r != s {
		goto v
	}
	t = 1
	u = q + -1
	if u != 0 {
		j = j + t
		k = k + t
		q = u
		goto u
	}
	l = i
i:
	g = base.B2i32(l == 0)
	goto f
v:
	l = r - s
	goto i
a:
	m.StepsLeft = b
	return 0
}
func Fn3826(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, x, y, c, z, j, A, B, d, C, D, k, E, F, G int32
	var H, I, r, J, e, K, L, g, f, l, N, s, O, P, t, Q int32
	var R, S, h, T, U, i, n, V, u, W, X, o, Y, v, Z, w int32
	var aa, ab, ac int32
	_ = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	x = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if x != 0 {
		c = q
		goto f
	}
	m.StepsLeft = b - 1
	Fn3627(m, p, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = 11252440
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if A != 12 {
		d = j
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	d = B
g:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if C == 0 {
		h = d
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if D != 10 {
		e = d
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if E == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = b - 1
	H = Fn3636(m, d, c, 8, int32(uint32(G)>>31))
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if Y == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Z + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ac + 28
b:
	m.StepsLeft = b
	return 0
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if T != 10 {
		i = c
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	i = U + 8
i:
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	if u&65280 == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
	goto a
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if K != 10 {
		g = c
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	g = L + 8
j:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if s&65280 == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
k:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	t = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5094(m, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
h:
	r = k + 8
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if J == 0 {
		h = r
		goto c
	}
	e = r
	goto d
l:
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5072(m, f)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3893(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, l, B, f, C, D, g, E, F, h, G, n, H, o, I, J int32
	var K, L, c, p, N, O, d, P, Q, R, q, S, T, r, s, t int32
	var U, i, u, V, e, W, v, X, Y, j, Z, w, aa, x, ab, ac int32
	var ad, k, ae, y, af, z, ag, ah, ai int32
	var aj int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if C != 6 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	p = D
i:
	N = *(*int32)(unsafe.Add(a, uint32(l)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	m.StepsLeft = b - 1
	d = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, p, l0+A, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q&64 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	q = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r&65280 == 0 {
		e = d
		goto e
	}
	if r&255 != 10 {
		i = d
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = s + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if U == 0 {
		e = t
		goto e
	}
	i = t
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = V + 1
	e = i
e:
	aj = *(*int64)(unsafe.Add(a, uint32(e)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + W
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(v))) = aj
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Z == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	x = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ae == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	z = af + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
f:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ai + 56
h:
	m.StepsLeft = b - 1
	g = Fn5118(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g != 0 {
		c = g
		p = g
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if G == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	o = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, I)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if K&6 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 0
	goto b
a:
	m.StepsLeft = b
	return 0
}
func Fn3897(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, k, l, n, o, C, D, f, p, E, g, F, G, h, H, q int32
	var I, r, J, K, L, N, c, s, O, P, d, Q, R, S, t, T int32
	var U, u, v, w, V, i, x, W, e, X, y, Y, Z, j, aa, z int32
	var ab, A, ac, ad, ae int32
	var af int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o != 0 {
		f = n
		p = o
		goto g
	}
	m.StepsLeft = b - 1
	Fn3627(m, l, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	f = 11252440
	p = D
g:
	if p&255 != 6 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	s = E
i:
	O = *(*int32)(unsafe.Add(a, uint32(k)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	m.StepsLeft = b - 1
	d = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, s, l0+B, 0)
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
	t = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u&65280 == 0 {
		e = d
		goto e
	}
	if u&255 != 10 {
		i = d
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = v + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if V == 0 {
		e = w
		goto e
	}
	i = w
j:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
	e = i
e:
	af = *(*int64)(unsafe.Add(a, uint32(e)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(y))) = af
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + Z
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if aa == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ab + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, ac)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ae + 56
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	g = Fn5118(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g != 0 {
		c = g
		s = g
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if H == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	r = I + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L&6 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+N)+8)) = 0
	goto b
}
func Fn3898(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, l, n, o, p, E, F, f, q, G, g, H, I, h, J, r int32
	var K, s, L, N, O, P, c, t, i, Q, R, u, S, T, d, U int32
	var V, W, v, X, Y, w, x, y, Z, j, z, aa, e, ab, A, ac int32
	var ad, k, ae, B, af, C, ag, ah, ai int32
	var aj int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if p != 0 {
		f = o
		q = p
		goto g
	}
	m.StepsLeft = b - 1
	Fn3627(m, n, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	f = 11252440
	q = F
g:
	if q&255 != 6 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	t = G
i:
	i = l0 + D
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if Q != 10 {
		u = i
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	u = R + 8
j:
	S = *(*int32)(unsafe.Add(a, uint32(l)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+24))
	m.StepsLeft = b - 1
	d = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, t, u, 0)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	v = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Y == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w&65280 == 0 {
		e = d
		goto e
	}
	if w&255 != 10 {
		j = d
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	y = x + 8
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if Z == 0 {
		e = y
		goto e
	}
	j = y
k:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
	e = j
e:
	aj = *(*int64)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(A))) = aj
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ae == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	C = af + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ai + 56
a:
	m.StepsLeft = b
	return 0
h:
	m.StepsLeft = b - 1
	g = Fn5118(m, f)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if g != 0 {
		c = g
		t = g
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if J == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	s = K + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, L)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if O&6 == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 0
	goto b
}
func Fn3904(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, B, e, C, k, D, l, n, E, g, F, G, h, H, I, J int32
	var K, L, N, c, o, O, P, p, Q, R, S, q, T, U, d, r int32
	var s, t, V, i, u, W, f, X, v, w, x, Y, j, Z, y, aa int32
	var z, ab, ac, ad int32
	var ae int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch C + -8 {
	case 0:
		l = e
		goto d
	default:
	case 2:
		goto h
	}
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn3875(m, e, l0+K, l1, l0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N == 0 {
		goto b
	}
	d = 11252440
j:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r&65280 == 0 {
		f = d
		goto e
	}
	if r&255 != 10 {
		i = d
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = s + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if V == 0 {
		f = t
		goto e
	}
	i = t
k:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
	f = i
e:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+v))) = ae
	w = v
	x = X
l:
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = x
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Z == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aa + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ad + 56
g:
	O = *(*int32)(unsafe.Add(a, uint32(n)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	m.StepsLeft = b - 1
	p = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, o, A, 0)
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
	q = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	d = p
	goto j
d:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if F != 6 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	o = G
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if D != 8 {
		goto i
	}
	l = k + 8
	goto d
m:
	m.StepsLeft = b - 1
	h = Fn5118(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h != 0 {
		c = h
		o = h
		goto g
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I&6 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = J
	x = 0
	goto l
a:
	m.StepsLeft = b
	return 0
}
func Fn3908(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, e, G, j, H, k, l, n, o, p, I, J, g, q, K int32
	var r, s, L, N, t, O, P, h, Q, R, S, c, u, T, U, v int32
	var V, W, X, w, Y, Z, d, x, y, z, aa, i, A, ab, f, ac int32
	var B, C, D, ad int32
	var ae int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch G + -8 {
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if L != 0 {
		t = s
		goto i
	}
	m.StepsLeft = b - 1
	Fn3627(m, r, l0)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = 11252440
i:
	m.StepsLeft = b - 1
	Fn3875(m, e, t, l1, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P == 0 {
		goto b
	}
	d = 11252440
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x&65280 == 0 {
		f = d
		goto e
	}
	if x&255 != 10 {
		i = d
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = y + 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if aa == 0 {
		f = z
		goto e
	}
	i = z
k:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
	f = i
e:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+B))) = ae
	C = B
	D = ac
l:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = D
b:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return ad + 56
f:
	T = *(*int32)(unsafe.Add(a, uint32(l)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	m.StepsLeft = b - 1
	v = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, u, E, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	w = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto b
	}
	if v == 0 {
		goto b
	}
	d = v
	goto j
m:
	m.StepsLeft = b - 1
	h = Fn5118(m, g)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if h != 0 {
		c = h
		u = h
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = S
	D = 0
	goto l
d:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if p != 0 {
		g = o
		q = p
		goto n
	}
	m.StepsLeft = b - 1
	Fn3627(m, n, l0)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	g = 11252440
	q = J
n:
	if q&255 != 6 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	u = K
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if H != 8 {
		goto h
	}
	k = j + 8
	goto d
a:
	m.StepsLeft = b
	return 0
}
func Fn3947(m *base.Module, l0 int32, l1 int32) int32 {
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
	if B != 12 {
		f = g
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	f = C
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if E == 12 {
		goto i
	}
	o = 0
	m.StepsLeft = b - 1
	Fn5351(m, o, 8409196, o)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 11252440
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L == 0 {
		goto d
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
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn5094(m, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if W == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	w = X + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	Fn5094(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ab == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ac + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return af + 28
i:
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if G != 1 {
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if H == 10 {
		goto g
	}
	m.StepsLeft = b - 1
	I = Fn3948(m, h, f, d+12, l0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J == 0 {
		e = I
		goto c
	}
a:
	m.StepsLeft = b
	return 0
g:
	m.StepsLeft = b - 1
	Fn3949(m, h, f, d+12)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = h
	goto c
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r != 26 {
		t = c
		u = r
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if S&2 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = s
	u = T
k:
	if u&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, t)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4019(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, A, d, B, C, D, E, F, G, H, I, e, f, J, K, g int32
	var L, p, h, i, j, q, r, s, t, u, k, N, O, P, Q, v int32
	var w, R, S, x, y, T, z, U, V, W, l int32
	var X, Y, Z, aa, n, o float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch B + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
c:
	m.StepsLeft = b - 1
	N = Fn4020(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	l = N
f:
	m.StepsLeft = b
	return l
l:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
g:
	m.StepsLeft = b - 1
	U = Fn3659(m, l0, z)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	m.StepsLeft = b
	return U
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x == 34 {
		goto m
	}
	if x != 18 {
		goto l
	}
	m.StepsLeft = b
	return l1 + 56
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v == 34 {
		goto n
	}
	if v != 18 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	R = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if R == 1 {
		z = w
		goto g
	}
	l = w
	goto f
p:
	m.StepsLeft = b - 1
	P = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	if P != 0 {
		goto a
	}
	goto b
e:
	if base.F64_eq(o, n) != 0 {
		goto a
	}
	goto b
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if I != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < J {
		goto q
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if K < 58 {
		goto p
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != L {
		goto b
	}
	p = 16
	h = 0
	if g == h {
		k = h
		goto h
	}
	i = e + p
	j = f + p
	q = g
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r != s {
		goto s
	}
	t = 1
	u = q + -1
	if u != 0 {
		i = i + t
		j = j + t
		q = u
		goto r
	}
	k = h
h:
	if k == 0 {
		goto a
	}
	goto b
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch G + -4 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto c
	}
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch C + -4 {
	case 0:
		goto v
	case 1:
	default:
		goto c
	}
	X = *(*float64)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	n = X
	o = base.F64_convert_i32_s(F)
	goto e
v:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != E {
		goto b
	}
	goto a
t:
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(H)
	o = aa
	goto e
u:
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	Z = *(*float64)(unsafe.Add(a, uint32(d)))
	n = Y
	o = Z
	goto e
s:
	k = r - s
	goto h
d:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b
	return l1 + 56
o:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if T != 1 {
		l = y
		goto f
	}
	z = y
	goto g
}
func Fn4022(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, c, B, d, C, D, E, F, G, H, I, J, e, f, K, L int32
	var g, N, p, h, i, j, q, r, s, t, u, k, O, P, Q, R int32
	var v, w, S, T, x, y, U, z, V, W, X, l int32
	var Y, Z, aa, ab, n, o float64
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch C + -4 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
c:
	m.StepsLeft = b - 1
	O = Fn4020(m, l0, l1, d, c)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	l = O
f:
	m.StepsLeft = b
	return l
l:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+X)+8)) = 3
	m.StepsLeft = b
	return l1 + 28
g:
	m.StepsLeft = b - 1
	V = Fn3659(m, l0, z)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	m.StepsLeft = b
	return V
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if x == 34 {
		goto m
	}
	if x != 18 {
		goto l
	}
	m.StepsLeft = b
	return l1 + 56
b:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v == 34 {
		goto n
	}
	if v != 18 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	S = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if S == 1 {
		z = w
		goto g
	}
	l = w
	goto f
p:
	m.StepsLeft = b - 1
	Q = Fn5190(m, e, f)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	if Q != 0 {
		goto a
	}
	goto b
e:
	if base.F64_eq(o, n) != 0 {
		goto a
	}
	goto b
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if J != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == f {
		goto a
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < K {
		goto q
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if L < 58 {
		goto p
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g != N {
		goto b
	}
	p = 16
	h = 0
	if g == h {
		k = h
		goto h
	}
	i = e + p
	j = f + p
	q = g
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r != s {
		goto s
	}
	t = 1
	u = q + -1
	if u != 0 {
		i = i + t
		j = j + t
		q = u
		goto r
	}
	k = h
h:
	if k == 0 {
		goto a
	}
	goto b
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch H + -4 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		goto c
	}
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch D + -4 {
	case 0:
		goto v
	case 1:
	default:
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Y
	o = base.F64_convert_i32_s(G)
	goto e
v:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != F {
		goto b
	}
	goto a
t:
	ab = *(*float64)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	n = base.F64_convert_i32_s(I)
	o = ab
	goto e
u:
	Z = *(*float64)(unsafe.Add(a, uint32(c)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)))
	n = Z
	o = aa
	goto e
s:
	k = r - s
	goto h
d:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b
	return l1 + 56
o:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 2
	m.StepsLeft = b
	return l1 + 28
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if U != 1 {
		l = y
		goto f
	}
	z = y
	goto g
}
func Fn4098(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, d, f, r, s, t, u, v, i, w, j, x, y, z, A, B int32
	var g, C, D, E, F, G, H, k, I, l, J, K, n, L, N, O int32
	var P, Q, e, R, S, T, U, V int32
	var c, o, h, p float64
	_, _ = P, T
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch r + -1 {
	case 0:
		goto g
	case 1:
		e = 0
		goto b
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		n = f
		goto d
	default:
	case 8:
		goto k
	}
	m.StepsLeft = b - 1
	Fn4125(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if H == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	l = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, J)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return V + 28
b:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	m.StepsLeft = b - 1
	T = Fn5242(m, S, e, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
d:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	m.StepsLeft = b - 1
	P = Fn5226(m, N, O, d)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = b - 1
	Fn3616(m, f)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	e = F
	goto b
j:
	c = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
e:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		e = g
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		e = g
		goto b
	}
	if base.F64_eq(c, base.F64_convert_i32_s(g)) != 0 {
		e = g
		goto b
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = g
	goto b
g:
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if u == 0 {
		n = 11253836
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	j = w + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn5094(m, x)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return z
h:
	e = 1
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	e = s
	goto b
a:
	m.StepsLeft = b
	return 0
l:
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto m
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) == 0 {
		goto n
	}
m:
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), o)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto o
	}
	p = h
p:
	g = base.I32_trunc_sat_f64_u(p)
	goto e
n:
	g = base.I32_trunc_sat_f64_s(c)
	goto e
o:
	p = base.F64_add(base.F64_ceil(h), o)
	goto p
}
func Fn4172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, h, o, S, i, T, w, x, U, y, V, z, W, A, c, f int32
	var X, Y, Z, aa, ab, ac, ad, ae, d, p, af, B, C, q, D, j int32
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
	switch T + -7 {
	case 0:
		A = i
		goto e
	default:
		y = i
	case 3:
		goto l
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if V == 1 {
		goto n
	}
	z = 0
o:
	m.StepsLeft = b - 1
	Fn4169(m, y, o+z, l1, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
p:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = h + 16
	m.StepsLeft = b
	return aw + 28
e:
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	f = o
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch X + -4 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	case 6:
		goto t
	}
	m.StepsLeft = b - 1
	ab = Fn3621(m, c, f, h+8, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	switch ab + -4 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
f:
	e = 11252440
b:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if L&65280 == 0 {
		n = e
		goto g
	}
	if L&255 != 10 {
		v = e
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = N + 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N)+17)))
	if as == 0 {
		n = O
		goto g
	}
	v = O
w:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = at + 1
	n = v
g:
	ax = *(*int64)(unsafe.Add(a, uint32(n)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + au
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(Q))) = ax
	goto p
l:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = w + 8
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if U == 7 {
		A = x
		goto e
	}
	y = x
	goto m
n:
	z = 16
	goto o
a:
	m.StepsLeft = b
	return 0
h:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ak&4 == 0 {
		goto x
	}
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
i:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(p+(af|B)<<2)))
	if C == -1 {
		goto j
	}
	q = p + C
	D = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if D == d {
		s = q
		goto k
	}
	j = q
	k = D
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ag != B {
		goto d
	}
	if k == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E != ah {
		goto d
	}
	m.StepsLeft = b - 1
	ai = Fn7207(m, k+16, d+16, E)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		s = j
		goto k
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if F == -1 {
		goto j
	}
	r = p + F
	G = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if G != d {
		j = r
		k = G
		goto y
	}
	s = r
k:
	t = s
z:
	if t != 0 {
		e = t
		goto b
	}
	m.StepsLeft = b - 1
	Fn3611(m, d)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto f
t:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	f = aa + 8
	goto q
s:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	d = Z
	goto i
r:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	g = Y
	goto h
u:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	g = ae
	goto h
v:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = ad
	goto i
j:
	t = 0
	goto z
c:
	m.StepsLeft = b - 1
	Fn3609(m, g)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto f
x:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = I + (ao|g)<<2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != -1 {
		goto B
	}
	u = 0
C:
	if u != 0 {
		e = u
		goto b
	}
	goto c
B:
	l = I + K
	ap = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ap != g {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aq == 0 {
		u = l
		goto C
	}
D:
	J = l + 12
	goto A
}
func Fn4183(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, B, C, g, q, D, h, E, F, d, r, s, G int32
	var H, I, c, J, K, L, t, N, O, u, v, w, P, i, x, Q int32
	var f, R, y, S, T, e, z, U, V, j, k, W, A, X, Y int32
	var Z, aa int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if p != 0 {
		g = o
		q = p
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, n, l0)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	g = 11252440
	q = C
e:
	if q&255 != 6 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	d = 0
	r = D
g:
	s = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	m.StepsLeft = b - 1
	c = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, r, s, s, l0+G)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&64 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	t = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+O {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u&65280 == 0 {
		f = c
		goto d
	}
	if u&255 != 10 {
		i = c
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = v + 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if P == 0 {
		f = w
		goto d
	}
	i = w
i:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
	f = i
d:
	Z = *(*int64)(unsafe.Add(a, uint32(f)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + R
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(y))) = Z
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Y + 28
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	h = Fn5118(m, g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h != 0 {
		d = h
		r = h
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	goto b
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if T != 10 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z != 1 {
		goto j
	}
	aa = *(*int64)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = z + -1
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	A = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if A&65280 == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	goto b
}
func Fn4203(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, v, c, w, x, y, g, i, z, A, q, B, e, j, d, C int32
	var D, k, E, F, G, f, H, I, h, J, K, L, N, O, l, r int32
	var n, P, Q, R, S, s, T, U, o, V, t, W, u, X, Y, Z int32
	var aa int64
	p = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = l0 + x
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if z != 6 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	e = p
	j = A
g:
	d = l0 + y
	C = *(*int32)(unsafe.Add(a, uint32(g)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+36))
	m.StepsLeft = b - 1
	k = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 1, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if k != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.StepsLeft = b - 1
	f = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 1, c, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if f != d {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if I != 10 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if J != 1 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	K = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(f))) = aa
	m.StepsLeft = b - 1
	Fn5410(m, h)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
a:
	if e == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if R&64 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	s = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
c:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if V == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	u = W + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn5094(m, X)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Z + 28
f:
	m.StepsLeft = b - 1
	q = Fn5123(m, i)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		e = q
		j = q
		goto g
	}
b:
	m.StepsLeft = b
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	r = w & 3
	if r == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if P&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3626(m, d, l, n, r)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if O != 15 {
		l = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
	goto a
i:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	if N == 0 {
		l = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
	goto a
}
func Fn4204(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, o, p, q, x, y, i, r, z, A, s, g, B, t, C int32
	var j, e, d, D, E, k, F, G, H, f, I, J, h, K, L, N int32
	var O, P, l, u, n, Q, R, S, T, v, U, V int32
	var W int64
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + o
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if q != 0 {
		i = p
		r = q
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, o, l0)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	i = 11252440
	r = y
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r&255 != 6 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	j = B
	e = s
g:
	d = l0 + A
	D = *(*int32)(unsafe.Add(a, uint32(g)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+36))
	m.StepsLeft = b - 1
	k = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 1, c)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if k != 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	m.StepsLeft = b - 1
	f = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 1, c, d)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if f != d {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if J != 10 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K != 1 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(h)+8))
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(f))) = W
	m.StepsLeft = b - 1
	Fn5410(m, h)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
a:
	if e == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	v = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return V + 28
b:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	t = Fn5123(m, i)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	j = t
	e = t
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	u = z & 3
	if u == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if Q&33554431 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3626(m, d, l, n, u)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if P != 15 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
	goto a
i:
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	if O == 0 {
		l = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 15
	goto a
}
func Fn4250(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, A, B, g, q, C, h, D, E, d, r, F, G int32
	var H, c, I, J, K, s, L, N, t, u, v, O, i, w, P, f int32
	var Q, x, R, S, e, y, T, U, j, k, V, z, W, X int32
	var Y, Z int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if p != 0 {
		g = o
		q = p
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, n, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	g = 11252440
	q = B
e:
	if q&255 != 6 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	d = 0
	r = C
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	m.StepsLeft = b - 1
	c = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l, r, 3, 0, l0+F)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if J&64 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	s = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == l0+N {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&65280 == 0 {
		f = c
		goto d
	}
	if t&255 != 10 {
		i = c
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u + 8
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if O == 0 {
		f = v
		goto d
	}
	i = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
	f = i
d:
	Y = *(*int64)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(x))) = Y
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return X + 28
a:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b - 1
	h = Fn5118(m, g)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h != 0 {
		d = h
		r = h
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 0
	goto b
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if S != 10 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 1 {
		goto j
	}
	Z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	m.StepsLeft = b - 1
	Fn5410(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = y + -1
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if z&65280 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	goto b
}
func Fn4308(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, d, w, j, n, o, x, y, g, z, c, p, q, A, r, h int32
	var B, C, D, s, E, k, e, F, G, l, H, I, J, f, K, L int32
	var i, N, O, P, Q, R, t, S, T, u, U, V int32
	var W int64
	v = m.G0
	d = v - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + w
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if x != 0 {
		g = o
		goto h
	}
	m.StepsLeft = b - 1
	Fn3627(m, n, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 11252440
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	c = l0 + z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch p + -8 {
	case 0:
		r = j
		goto e
	case 1:
		goto d
	case 2:
		goto i
	default:
	}
	if p != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3620(m, l0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	m.StepsLeft = b
	return V + 28
a:
	m.StepsLeft = b
	return 0
f:
	F = *(*int32)(unsafe.Add(a, uint32(h)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+36))
	m.StepsLeft = b - 1
	l = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, k, 5, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	m.StepsLeft = b - 1
	f = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, k, 5, d, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if f != c {
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if L != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N != 1 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(i)+8))
	O = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(f))) = W
	m.StepsLeft = b - 1
	Fn5410(m, i)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	if e == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	u = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
l:
	m.StepsLeft = b - 1
	s = Fn5123(m, g)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = s
	e = s
	goto f
e:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if B != 6 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	k = C
	e = 0
	goto f
i:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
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
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if R != 15 {
		t = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	if Q == 0 {
		t = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15
	goto b
}
func Fn4377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, K, L, N, f, O, P, Q, r, R, s, S, T, U, V int32
	var t, W, X, Y, u, Z, aa, e, j, ab, v, w, k, x, g, h int32
	var ac, y, ad, ae, z, l, A, n, B, af, ag, ah, ai, o, d, aj int32
	var ak, al, C, am, D, an, E, F, i, ao, ap, p int32
	var c, G, q, H float64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch I {
	case 0:
		goto n
	case 1:
		goto e
	case 2:
		d = 0
		goto b
	case 3:
		goto o
	default:
	case 5:
		goto p
	case 9:
		goto q
	}
	m.StepsLeft = b - 1
	Fn4789(m, l1)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
r:
	o = 0
f:
	m.StepsLeft = b
	return o
b:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aj&4 == 0 {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ak) <= uint32(d) {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = al + d<<4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if am != 0 {
		p = C
		goto h
	}
g:
	p = 0
h:
	m.StepsLeft = b
	return p
q:
	m.StepsLeft = b - 1
	Fn3616(m, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	d = ah
	goto b
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if U&64 != 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = V + 1
t:
	t = 0
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8509937, t)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if X&64 != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	if u != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5253(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	Fn3619(m, l2)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto e
o:
	d = 1
	goto b
p:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if J&64 != 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K + 1
u:
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I64_reinterpret_f64(c)&9223372036854775807 < 9218868437227405312 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn5104(m, c)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 0
j:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto c
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto c
	}
	if base.F64_eq(c, base.F64_convert_i32_s(f)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5105(m, c)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if P&64 != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if r != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5253(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto r
v:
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
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	G = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), G)), c)
	if base.F64_lt(q, float64(0)) != 0 {
		goto y
	}
	H = q
z:
	f = base.I32_trunc_sat_f64_u(H)
	goto j
a:
	m.StepsLeft = b
	return 0
x:
	f = base.I32_trunc_sat_f64_s(c)
	goto j
y:
	H = base.F64_add(base.F64_ceil(q), G)
	goto z
k:
	s = 0
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	if S == s {
		d = f
		goto b
	}
	o = s
	goto f
i:
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	if aa != 0 {
		o = t
		goto f
	}
	e = *(*int32)(unsafe.Add(a, _consts[19]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = *(*int32)(unsafe.Add(a, uint32(j+(ab|v)<<2)))
	if w == -1 {
		goto l
	}
	k = j + w
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x == e {
		n = k
		goto m
	}
	g = k
	h = x
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ac != v {
		goto d
	}
	if h == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != ad {
		goto d
	}
	m.StepsLeft = b - 1
	ae = Fn7207(m, h+16, e+16, y)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		n = g
		goto m
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if z == -1 {
		goto l
	}
	l = j + z
	A = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if A != e {
		g = l
		h = A
		goto A
	}
	n = l
m:
	B = n
B:
	m.StepsLeft = b
	return B
l:
	B = 0
	goto B
s:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = D + (an|d)<<2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == -1 {
		goto g
	}
	i = D + F
	ao = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ao != d {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ap == 0 {
		p = i
		goto h
	}
D:
	E = i + 12
	goto C
}
func Fn4444(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, g, w, x, e, n, o, y, z, f, A, p, B, q int32
	var h, C, D, i, E, F, G, H, d, j, I, J, k, K, L, N int32
	var O, P, Q, R, S, T, r, U, V, l, W, s, X, t, Y, Z int32
	var aa int32
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w != 12 {
		e = g
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	e = x
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if y != 0 {
		f = o
		goto h
	}
	m.StepsLeft = b - 1
	Fn3627(m, n, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 11252440
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch A + -8 {
	case 0:
		q = e
		goto d
	default:
	case 2:
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn3875(m, e, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if W == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	t = X + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return aa + 28
a:
	m.StepsLeft = b
	return 0
f:
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	m.StepsLeft = b - 1
	k = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if L != 15 {
		goto l
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 1
c:
	if d == 0 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	r = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if C != 6 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	d = 0
	j = D
	goto f
i:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if B != 8 {
		goto j
	}
	q = p + 8
	goto d
m:
	m.StepsLeft = b - 1
	i = Fn5118(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i != 0 {
		d = i
		j = i
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if F&6 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
	goto b
k:
	m.StepsLeft = b - 1
	Fn4442(m, h, j, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
l:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4003(m, k, P, l1, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, c, s, t, u, d, v, w, x, j, y, z, A, B, k, l int32
	var n, C, g, o, D, e, h, p, E, i, f, F, G, H, I, J int32
	var K, L, N, O, P, Q, q, R, S, T, U, V int32
	_, _, _ = H, J, O
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	m.StepsLeft = b - 1
	d = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2, c+16)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	if w == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = x + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if j != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l4+B)+8)) = 0
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k&65280 == 0 {
		e = d
		goto e
	}
	if k&255 != 10 {
		g = d
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = l + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if C == 0 {
		e = n
		goto e
	}
	g = n
h:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
	e = g
e:
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	i = l4 + E
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if h&65280 == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if G&1 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	H = Fn5175(m, c)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, c, l2)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3232(m, l0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn5095(m, c)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if d != c+16 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5095(m, d)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z&-1008 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
j:
	m.StepsLeft = b - 1
	J = Fn5177(m, c)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5072(m, l0)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4454(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, c, v, g, w, x, e, n, o, y, z, f, A, p, B, q int32
	var h, C, D, i, E, F, G, d, j, H, I, k, J, K, L, N int32
	var O, P, Q, R, r, S, T, l, U, s, V, t, W, X, Y int32
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w != 12 {
		e = g
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	e = x
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if y != 0 {
		f = o
		goto h
	}
	m.StepsLeft = b - 1
	Fn3627(m, n, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 11252440
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch A + -8 {
	case 0:
		q = e
		goto d
	default:
	case 2:
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn3875(m, e, f, l1, l0)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if U == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	t = V + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn5094(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	m.StepsLeft = b
	return Y + 28
a:
	m.StepsLeft = b
	return 0
f:
	H = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+36))
	m.StepsLeft = b - 1
	k = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, c)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if K != 15 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+L)+8)) = 1
c:
	if d == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	r = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if C != 6 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	d = 0
	j = D
	goto f
i:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if B != 8 {
		goto j
	}
	q = p + 8
	goto d
m:
	m.StepsLeft = b - 1
	i = Fn5118(m, f)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i != 0 {
		d = i
		j = i
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
	goto b
k:
	m.StepsLeft = b - 1
	Fn4452(m, h, j, c, l1, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn4005(m, k, N, l1, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4485(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, g, j, k, B, C, e, D, l, E, n, F, G, H, I, h int32
	var J, o, d, p, K, q, L, N, O, P, f, Q, R, r, S, c int32
	var T, i, U, s, V, t, W, X, Y, Z, u, aa, v, w, ab, x int32
	var ac, y, z, ad, ae int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + A
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + j
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if B != 0 {
		e = k
		goto h
	}
	m.StepsLeft = b - 1
	Fn3627(m, j, l0)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 11252440
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch D + -8 {
	case 0:
		n = g
		goto c
	default:
	case 2:
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = I & 1
b:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if U == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	t = V + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, W)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if Y == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return Z
a:
	m.StepsLeft = b
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = K & 1
	L = *(*int32)(unsafe.Add(a, uint32(p)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+40))
	m.StepsLeft = b - 1
	O = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, o, q, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = O ^ q
	if d == 0 {
		c = f
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q&64 != 0 {
		c = f
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	r = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		c = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = f
	goto b
k:
	m.StepsLeft = b - 1
	h = Fn5118(m, e)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if h == 0 {
		c = 0
		goto b
	}
	o = h
	d = h
	goto e
l:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = H & 1
	goto b
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if F != 6 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	o = G
	d = 0
	goto e
i:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if E != 8 {
		goto l
	}
	n = l + 8
	goto c
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if u == 18 {
		goto m
	}
	if u == 34 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto o
	}
	v = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = v
	m.StepsLeft = b
	return l1 + 28
f:
	m.StepsLeft = b - 1
	ad = Fn3659(m, l0, z)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.StepsLeft = b
	return ad
g:
	m.StepsLeft = b
	return y
n:
	if c != 0 {
		goto q
	}
	m.StepsLeft = b
	return l1 + 56
m:
	if c == 0 {
		goto r
	}
	m.StepsLeft = b
	return l1 + 56
o:
	v = 3
	goto p
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if ab != 1 {
		y = w
		goto g
	}
	z = w
	goto f
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if ac == 1 {
		z = x
		goto f
	}
	y = x
	goto g
}
func Fn4490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, z, f, A, j, B, k, g, C, D, E, F, h, G, d, l int32
	var n, H, o, I, J, K, L, e, N, O, p, P, c, Q, i, R int32
	var q, S, r, T, U, V, W, s, X, t, u, Y, v, Z, w, x int32
	var aa, ab int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch A + -8 {
	case 0:
		k = f
		goto c
	default:
	case 2:
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = F & 1
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if R == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	r = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn5094(m, T)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto b
	}
d:
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	if V == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return W
e:
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = H & 1
	I = *(*int32)(unsafe.Add(a, uint32(n)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+40))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, l, o, 0)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	e = K ^ o
	if d == 0 {
		c = e
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if N&64 != 0 {
		c = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	p = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = e
	goto a
j:
	m.StepsLeft = b - 1
	h = Fn5118(m, g)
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
	l = h
	goto e
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = E & 1
	goto a
c:
	g = l0 + y
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if C != 6 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	d = 0
	l = D
	goto e
h:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if B != 8 {
		goto k
	}
	k = j + 8
	goto c
b:
	m.StepsLeft = b
	return 0
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if s == 18 {
		goto l
	}
	if s == 34 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto n
	}
	t = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0+X)+8)) = t
	m.StepsLeft = b
	return l1 + 28
f:
	m.StepsLeft = b - 1
	aa = Fn3659(m, l0, x)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	m.StepsLeft = b
	return aa
g:
	m.StepsLeft = b
	return w
m:
	if c != 0 {
		goto p
	}
	m.StepsLeft = b
	return l1 + 56
l:
	if c == 0 {
		goto q
	}
	m.StepsLeft = b
	return l1 + 56
n:
	t = 3
	goto o
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if Y != 1 {
		w = u
		goto g
	}
	x = u
	goto f
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if Z == 1 {
		x = v
		goto f
	}
	w = v
	goto g
}
func Fn4498(m *base.Module, l0 int32, l1 int32) int32 {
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
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch v + -3 {
	case 0:
		goto b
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
o:
	d = 0
a:
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	if J == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if L == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	n = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	Fn5094(m, O)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto c
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R
b:
	d = 1
	goto a
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(I != 0)
	goto a
n:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	c = H + 8
	goto g
m:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d = base.B2i32(G != 0)
	goto a
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if C == 50 {
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	d = D
	goto a
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	d = base.B2i32(z != 0)
	goto a
j:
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
i:
	i = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(i, i) != 0 {
		t = i
		goto q
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	ac = *(*float64)(unsafe.Add(a, uint32(c)))
	t = ac
q:
	if base.F64_ne(t, float64(0)) != 0 {
		goto b
	}
	goto o
c:
	m.StepsLeft = b
	return 0
p:
	if d == 0 {
		goto r
	}
	ad = *(*int64)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + S
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(o))) = ad
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if U != 1 {
		s = p
		goto e
	}
	m.StepsLeft = b - 1
	V = Fn3659(m, l0, p)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	m.StepsLeft = b
	return V
e:
	m.StepsLeft = b
	return s
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if Y == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
f:
	s = l1 + 28
	goto e
}
func Fn4500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, n, v, w, f, o, x, e, c, y, z, p, q, g, A int32
	var B, C, D, E, F, G, H, I, J, K, L, d, N, O, P, h int32
	var Q, R, i, r, S, s, T, U, V, t int32
	var j, W, u float64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if n != 0 {
		f = l
		o = n
		goto e
	}
	m.StepsLeft = b - 1
	Fn3627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	f = 11252440
	o = w
e:
	if o&255 != 10 {
		e = f
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	e = x + 8
f:
	c = e
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch y + -3 {
	case 0:
		goto b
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
o:
	d = 0
a:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	if N == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return P
c:
	m.StepsLeft = b
	return 0
b:
	d = 1
	goto a
h:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(L != 0)
	goto a
n:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	c = K + 8
	goto g
m:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	d = base.B2i32(J != 0)
	goto a
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+72))
	if F == 50 {
		goto b
	}
	m.StepsLeft = b - 1
	G = Fn5141(m, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	d = G
	goto a
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	d = base.B2i32(C != 0)
	goto a
j:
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
i:
	j = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(j, j) != 0 {
		u = j
		goto q
	}
	m.StepsLeft = b - 1
	Fn5112(m, 18)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(c)))
	u = W
q:
	if base.F64_ne(u, float64(0)) != 0 {
		goto b
	}
	goto o
p:
	if d == 0 {
		goto r
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + R
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	if r&65280 == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if T != 1 {
		t = s
		goto d
	}
	m.StepsLeft = b - 1
	U = Fn3659(m, l0, s)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	m.StepsLeft = b
	return U
d:
	m.StepsLeft = b
	return t
r:
	t = l1 + 28
	goto d
}
func Fn4516(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, u, v, w, x, y, z, A, B, e, k, C, l, f, n, D int32
	var o, g, E, F, h, G, H, d, i, I, p, J, K, j, L, q int32
	var N, r, O, P, Q, s, R, S, T, t int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if u&2 == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	v = Fn4515(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = c
	return v
f:
	m.StepsLeft = c - 1
	Fn5095(m, b+56)
	a = m.M
	c = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b+72)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	if A&16 == 0 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn5342(m, 8, 8494328, 0)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	if l&65280 != 0 {
		g = k
		goto b
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if G != 10 {
		d = h
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	d = H + 8
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if p&65280 == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if L == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	r = N + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = c - 1
	Fn5094(m, O)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if Q != 4 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s <= R {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = l0 + T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
a:
	m.StepsLeft = c
	return 0
b:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
	goto c
g:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	if o&65280 == 0 {
		goto c
	}
	g = n
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto k
}
func Fn4518(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, w, x, y, z, A, B, C, D, e, k, E, l, f, n, F int32
	var o, g, G, p, q, r, H, I, h, s, J, d, i, K, j, L int32
	var N, t, u, O, P, Q, v int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if w&2 == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	x = Fn4515(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.StepsLeft = c
	return x
e:
	m.StepsLeft = c - 1
	Fn5095(m, b+56)
	a = m.M
	c = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn5095(m, b+72)
	a = m.M
	c = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if C&16 == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn5342(m, 8, 8494328, 0)
	a = m.M
	c = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	if l&65280 != 0 {
		g = k
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + p
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if r != 0 {
		h = q
		s = r
		goto g
	}
	m.StepsLeft = c - 1
	Fn3627(m, p, l0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	h = 11252440
	s = I
g:
	if s&255 != 10 {
		d = h
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	d = J + 8
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if j&65280 == 0 {
		t = j
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	t = N
i:
	if t&255 != 4 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u <= O {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if P == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + Q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.StepsLeft = c
	return 1
a:
	m.StepsLeft = c
	return 0
b:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
	goto c
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	if o&65280 == 0 {
		goto c
	}
	g = n
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto k
}
func Fn4567(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, n, A, B, C, D, o, g, f, E, F, G, H, I int32
	var J, K, L, N, p, O, P, e, d, Q, q, R, i, S, T, U int32
	var V, W, j, X, Y, k, Z, aa, r, s, t, ab, l, u, ac, h int32
	var ad, v, w, x, ae int32
	var af int64
	_ = J
	y = m.G0
	c = y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = z & -4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if A != 1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch B {
	case 0:
		goto i
	case 1:
		goto c
	default:
	}
b:
	m.StepsLeft = b - 1
	p = Fn3625(m, c+20, n, 2, l1, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e = P
	d = p
e:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if Q&28 == 0 {
		k = d
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[118]))
	if q != 0 {
		i = q
		goto j
	}
	m.StepsLeft = b - 1
	R = Fn4812(m)
	a = m.M
	b = m.StepsLeft
	i = R
j:
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if S != i {
		goto k
	}
	j = 1
g:
	if j != 0 {
		k = d
		goto f
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if X == 8 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3589(m, e, 8392362)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	k = 11252440
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z))) = k
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = aa
	x = 12
m:
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = x
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 32
	m.StepsLeft = b
	return ae + 28
l:
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r&65280 == 0 {
		h = d
		goto h
	}
	if r&255 != 10 {
		l = d
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = s + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if ab == 0 {
		h = t
		goto h
	}
	l = t
n:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ac + 1
	h = l
h:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0+v))) = af
	w = v
	x = ad
	goto m
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = D + n
	g = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if g == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(o+8)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if E != 0 {
		e = f
		d = g
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if F&33554431 == 0 {
		e = f
		d = g
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	J = Fn4906(m, I, c+28, c+24, 0)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 16
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	m.StepsLeft = b - 1
	Fn5351(m, 0, 8453426, c)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
i:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(C&15+-1) {
		goto b
	}
	goto c
a:
	m.StepsLeft = b
	return 0
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if T&8 == 0 {
		j = 0
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+32))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	m.StepsLeft = b - 1
	W = Fn3122(m, V, i)
	a = m.M
	b = m.StepsLeft
	j = W
	goto g
}
func Fn4595(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c, V, d, W, X, Y, f, Z, u, aa, ab, ac, ad, v, ae int32
	var w, x, j, k, y, af, ag, z, ah, A, ai, e, B, aj, ak, l int32
	var n, al, C, o, D, g, h, am, E, an, ao, F, p, G, q, r int32
	var ap, H, aq, s, ar, as, at, au, av, I, aw, ax, ay, J, K, az int32
	var L, N, O, aA, aB, aC, aD, P, i, Q, aE, aF, R, aG, aH, t int32
	var aI, S, aJ, T, aK, aL, aM int32
	_ = aj
	U = m.G0
	c = U - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + V
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch W + -7 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 3:
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J != 10 {
		L = d
		N = J
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	L = K + 8
	N = az
o:
	O = N & 255
	switch O {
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
	aD = Fn3416(m, O)
	a = m.M
	b = m.StepsLeft
	i = aD
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if ay != 0 {
		goto s
	}
	Q = 8402768
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	m.StepsLeft = b - 1
	Fn5353(m, 8457059, c)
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
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aI == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn5094(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
f:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 32
	m.StepsLeft = b
	return aM + 28
m:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	d = ax + 8
	goto j
l:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+20))
	u = *(*int32)(unsafe.Add(a, uint32(Z)+76))
	if u == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aa = m.T0[u].(func(*base.Module, int32, int32) int32)(m, f, c+28)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if ac == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
k:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Y
	goto b
g:
	ad = 0
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = *(*int32)(unsafe.Add(a, _consts[124]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+268))
	if w != 0 {
		goto u
	}
	z = 0
v:
	if z == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	A = ah + 40
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(ai)+300))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B != 0 {
		l = B
		goto w
	}
	m.StepsLeft = b - 1
	aj = Fn5285(m, e)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = ak
w:
	n = *(*int32)(unsafe.Add(a, uint32(A)+16))
	al = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(n+(al|l)<<2)))
	if C == -1 {
		goto h
	}
	o = n + C
	D = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if D == e {
		q = o
		goto i
	}
	g = o
	h = D
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if am != l {
		goto d
	}
	if h == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E != an {
		goto d
	}
	m.StepsLeft = b - 1
	ao = Fn7207(m, h+16, e+16, E)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		q = g
		goto i
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == -1 {
		goto h
	}
	p = n + F
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if G != e {
		g = p
		h = G
		goto x
	}
	q = p
i:
	r = q
y:
	if r == 0 {
		H = ad
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	H = ap
z:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	s = 0
	m.StepsLeft = b - 1
	Fn4818(m, H, f, aq, c+8, s, s, s)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if as != 4 {
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = at
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
u:
	x = w + 1
	j = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = x + -1
	y = 0
	if k == y {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)+284))
	ag = *(*int32)(unsafe.Add(a, uint32(af+j)))
	if ag != ae {
		x = k
		j = j + 4
		goto C
	}
D:
	z = base.B2i32(k != y)
	goto v
h:
	r = 0
	goto y
A:
	m.StepsLeft = b - 1
	au = Fn5109(m, c+8, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	I = au
	goto B
e:
	i = P
	goto c
q:
	P = 8477836
	goto e
p:
	i = 8481809
	goto c
r:
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	i = aC + 16
	goto c
s:
	Q = 8475133
	goto t
}
func Fn4641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, k, d, e, f, w, x, g, l, y, z, c, A, B, C, h int32
	var D, n, E, o, F, G, H, I, J, p, q, i, K, L, r, N int32
	var s, O, P, Q, R, S, T, U, V, j, W, t, X, u, Y, Z int32
	var aa int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if e&6 == 0 {
		goto e
	}
	if e != 2 {
		goto f
	}
	c = l0 + d
a:
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if A == 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if B&6 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if D == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	o = E + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn5094(m, F)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return H
e:
	if e == 8 {
		goto h
	}
	if e != 1 {
		c = 0
		goto a
	}
	c = d
	goto a
f:
	f = l0 + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if w != 10 {
		c = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	c = x + 8
	goto a
h:
	g = l0 + d
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if l == 0 {
		goto i
	}
	if l != 10 {
		c = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	c = y + 8
	goto a
i:
	m.StepsLeft = b - 1
	Fn4129(m, d, l0)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z == 0 {
		c = 11252440
		goto a
	}
b:
	m.StepsLeft = b
	return 0
g:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[125]))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(a, uint32(J+p<<2)))
	i = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if i&1 == I {
		r = i
		goto j
	}
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	L = *(*int32)(unsafe.Add(a, uint32(K+i)))
	r = L
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if N == 1 {
		goto k
	}
	s = 11164416
l:
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	P = *(*int32)(unsafe.Add(a, uint32(r+O<<2)))
	if P == 3 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3597(m, l0)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if U&6 == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if W == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	u = X + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn5094(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
d:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return aa + 28
m:
	R = *(*int32)(unsafe.Add(a, _consts[126]))
	S = *(*int32)(unsafe.Add(a, uint32(R+p<<2)))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32, int32))(m, k, c)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto n
k:
	s = 11164420
	goto l
}
func Fn4836(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, d, j, A, o, B, p, q, g, C, r, D, E, h, F, G int32
	var H, I, c, s, t, J, k, u, l, e, v, K, w, f, L, N int32
	var O, P, Q, R, S, x, T, U, y, V, W, X, z, i int32
	n = 11252760
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d != 0 {
		goto d
	}
	m.StepsLeft = b
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o&1048576 == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b
	return B
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 0 {
		goto g
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if A != 1 {
		goto e
	}
g:
	n = d + 32
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o | 1048576
	p = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(p) <= 11252472 {
		goto h
	}
	q = p + -4
	*(*int32)(unsafe.Add(a, _consts[127])) = q
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = g
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(C)+56))
	if r == 0 {
		i = g
		goto a
	}
	m.StepsLeft = b - 1
	Fn5212(m, g, r, 0)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	c = g
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if t == 0 {
		i = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+76))
	k = d + 48
	u = t << 2
	l = J
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v + 1
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = v * 24
	f = K + w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if L&64 != 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N & -17
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if O&64 != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
l:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Q == 0 {
		R = *(*int32)(unsafe.Add(a, uint32(e)+12))
		m.StepsLeft = b - 1
		S = Fn5286(m, e+16, R)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = (x | U) << 2
	V = *(*int32)(unsafe.Add(a, uint32(T+y)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(W+y))) = w
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X + 1
	z = u + -4
	if z != 0 {
		k = k + 16
		u = z
		l = l + 4
		goto j
	}
	i = c
a:
	m.StepsLeft = b
	return i
h:
	E = *(*int32)(unsafe.Add(a, uint32(j)+56))
	m.StepsLeft = b - 1
	h = Fn5201(m, E)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = h
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+56))
	if H == 0 {
		i = h
		goto a
	}
	m.StepsLeft = b - 1
	Fn5206(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I == 0 {
		c = h
		goto i
	}
b:
	m.StepsLeft = b
	return 0
}
func Fn5030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	C = Fn7207(m, s+16, 8522611, 7)
	a = m.M
	b = m.StepsLeft
	i = base.B2i32(C == 0)
e:
	if i == 0 {
		goto i
	}
	if p == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4960(m, c, p)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E != 1 {
		goto g
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if F&255 == 6 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5114(m, c+8)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	e = Fn5046(m, l0, 80, c, 0)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if j == 173 {
		goto k
	}
	g = 3
l:
	switch l2 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	}
	t = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(t)
c:
	r = e
h:
	m.G0 = c + 48
	m.StepsLeft = b
	return r
j:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8522593, 0)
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
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	m.StepsLeft = b - 1
	Q = Fn5049(m, P)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto r
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	S = R | 32768
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(S)
r:
	m.StepsLeft = b - 1
	k = Fn5028(m, c+24, f, l2, 0)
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
	if l2 != 1 {
		goto s
	}
	switch l + -84 {
	case 0, 3, 9:
		goto f
	case 1:
		goto t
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
t:
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U | 2
b:
	m.StepsLeft = b - 1
	Fn4990(m, c+24, f, l2)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if p != 0 {
		goto u
	}
	switch l2 {
	case 0, 3:
		goto v
	default:
	case 5:
		goto w
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Y)
x:
	m.StepsLeft = b - 1
	d = Fn5046(m, l0, 81, c+24, c)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if n == 173 {
		goto y
	}
	h = 3
z:
	switch l2 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	}
	v = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
d:
	if l3 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
F:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah != 1 {
		r = d
		goto h
	}
	m.StepsLeft = b - 1
	Fn5048(m, d, c)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai == 0 {
		r = d
		goto h
	}
a:
	m.StepsLeft = b
	return 0
k:
	g = 1
	goto l
q:
	O = g*5 + j
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(O)
	goto c
p:
	N = g<<2 + j
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(N)
	goto c
o:
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+27)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	L = K + g*3
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(L)
	goto c
n:
	J = g<<1 + j
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(J)
	goto c
m:
	I = g + j
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(I)
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 2
	goto b
s:
	switch l + -84 {
	case 0, 3:
		goto f
	case 1, 2:
		goto b
	default:
	}
	switch l + -93 {
	case 0, 3:
		goto f
	default:
		goto b
	}
u:
	m.StepsLeft = b - 1
	Fn4960(m, c, p)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto x
w:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8470958, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	Fn5345(m, 64, 8474265, 0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	h = 1
	goto z
E:
	ag = h*5 + n
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ag)
	goto d
D:
	af = h<<2 + n
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(af)
	goto d
C:
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	ae = ad + h*3
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ae)
	goto d
B:
	ac = h<<1 + n
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ac)
	goto d
A:
	ab = h + n
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ab)
	goto d
}
func Fn5044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var f, G, H, I, J, K, g, h, L, N, O, P, i, Q, R, S int32
	var T, j, k, l, n, U, V, W, o, X, Y, p, Z, aa, q, r int32
	var s, t, ab, ac, ad, u, ae, af, v, ag, w, d, x, e, c, ah int32
	var y, ai, z, aj, ak, al, am, an, ao, A, B, C, D, ap, aq, ar int32
	var E, as, at, F int32
	var au, av, aw, ax int64
	_, _ = H, ag
	switch l1 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = l1
	Z = 56
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(Z)
	aa = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+27)) = uint8(aa)
	q = *(*int32)(unsafe.Add(a, _consts[128]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+44))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = r + s
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = r
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(t)
	if t != s {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[128]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+120))
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	u = ac + ad<<4
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	aw = *(*int64)(unsafe.Add(a, uint32(u)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aw
	v = ae
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	ag = 28
	w = *(*int32)(unsafe.Add(a, _consts[128]))
	d = *(*int32)(unsafe.Add(a, uint32(w)+44))
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = d + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d
	x = *(*int32)(unsafe.Add(a, _consts[128]))
	e = int32(uint32(l1<<2+15) >> 4)
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 1 < uint32(e) {
		goto h
	}
	c = l3 + -24
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c+24 == l2 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	switch ah + -54 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
a:
	c = c + -28
	goto i
b:
	m.StepsLeft = b
	return
l:
	*(*uint8)(unsafe.Add(a, uint32(l3)+25)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 6
	al = 51
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(al)
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+26)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = an
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+27)) = uint8(ao)
	A = *(*int32)(unsafe.Add(a, _consts[128]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+44))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = B + C
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = B
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(D)
	if D != C {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, _consts[128]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+120))
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	E = aq + ar<<4
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	ax = *(*int64)(unsafe.Add(a, uint32(E)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ax
	F = as
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 0
	Q = 53
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+25)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = S
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+27)) = uint8(T)
	j = *(*int32)(unsafe.Add(a, _consts[128]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+44))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = k + l
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	if n != l {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, _consts[128]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+120))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	o = V + W<<4
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	av = *(*int64)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = av
	p = X
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = -1
	m.StepsLeft = b
	return
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+26)))
	if f != 1 {
		goto l
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	H = 28
	I = *(*int32)(unsafe.Add(a, _consts[128]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+120))
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g = 4
	h = J + K<<(uint(g)%32)
	au = *(*int64)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	N = *(*int32)(unsafe.Add(a, _consts[128]))
	O = *(*int32)(unsafe.Add(a, uint32(N)+120))
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(O+P<<(uint(g)%32))+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = -1
	m.StepsLeft = b
	return
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	p = Y
	goto p
e:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	v = af
	goto f
h:
	ak = *(*int32)(unsafe.Add(a, uint32(x)+44))
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = ak + 1
	e = e + -1
	goto g
j:
	z = c + 8
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if aj != -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	goto a
k:
	y = c + 8
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if ai != -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	goto a
m:
	at = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = at
	goto n
}
func Fn5057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, n, f, d, c, g, h, o, p, q, r, e, i, s, j, k int32
	if l2 != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, _consts[129]))
	if l != 0 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if n != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(l1)+60))
	if f == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 3 < uint32(d) {
		goto a
	}
	c = f
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(c+4)))
	if uint32(h) < uint32(d) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l1)+24))
	if uint32(d) < uint32(o) {
		goto b
	}
	if h == d {
		goto e
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if p&16384 != 0 {
		goto b
	}
e:
	q = 0
	r = *(*int32)(unsafe.Add(b, _consts[126]))
	e = q
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = r + e
	if i != 0 {
		goto g
	}
	j = -1
h:
	if j != -1 {
		k = c
		goto c
	}
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	goto i
c:
	m.StepsLeft = a
	return k
a:
	k = 0
	goto c
b:
	c = c + 8
	goto d
g:
	s = *(*int32)(unsafe.Add(b, uint32(i)))
	if s == g {
		j = e >> 2
		goto h
	}
	e = e + 4
	goto f
}
func Fn5190(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, E, b, t, F, G, u, f, H, I, v, J, w, k, K, x int32
	var d, L, N, O, P, Q, l, R, n, o, p, y, z, A, B, C int32
	var q, e int32
	var D int64
	var r, S, T, U, g, s, h, i float64
	_ = L
	j = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	t = l0 + 16
	F = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	if 57 < F {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = 0
	m.StepsLeft = c - 1
	f = Fn5102(m, t, G, b+20, b+8, u, b+28, u)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	if f == 0 {
		goto a
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < I {
		goto a
	}
	v = 16
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = 0
	m.StepsLeft = c - 1
	k = Fn5102(m, l1+v, J, b+v, b, w, b+24, w)
	a = m.M
	c = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	if k == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d == 0 {
		goto b
	}
	if d != x {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+8))
	S = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(base.F64_sub(r, S), float64(0)) != 0 {
		goto b
	}
	if d != 1 {
		goto h
	}
	if base.F64_gt(r, float64(9.007199254740991e+15)) != 0 {
		goto a
	}
h:
	if d != -1 {
		goto b
	}
	if base.F64_lt(r, float64(-9.007199254740991e+15)) != 0 {
		goto a
	}
b:
	L = base.B2i32(f == 5)
	if f == 5 {
		goto i
	}
	if k != 5 {
		goto j
	}
i:
	if f == 5 {
		goto k
	}
	if x != 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	h = base.F64_convert_i32_s(N)
	i = T
d:
	e = base.F64_eq(h, i)
c:
	m.G0 = b + 32
	m.StepsLeft = c
	return e
f:
	e = 0
	goto c
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != R {
		e = j
		goto c
	}
	n = 0
	if l == n {
		q = n
		goto g
	}
	o = t
	p = l1 + 16
	y = l
l:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if z != A {
		goto m
	}
	B = 1
	C = y + -1
	if C != 0 {
		o = o + B
		p = p + B
		y = C
		goto l
	}
	q = n
g:
	e = base.B2i32(q == 0)
	goto c
e:
	m.StepsLeft = c
	return 0
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = base.B2i32(P == Q)
	goto c
k:
	if k == 5 {
		goto n
	}
	if d != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*float64)(unsafe.Add(a, uint32(b)+8))
	h = U
	i = base.F64_convert_i32_s(O)
	goto d
n:
	g = *(*float64)(unsafe.Add(a, uint32(b)+8))
	s = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(g, s) != 0 {
		h = g
		i = s
		goto d
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		goto a
	}
	h = g
	i = s
	goto d
m:
	q = z - A
	goto g
}
func Fn5196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var v, c, i, g, d, w, e, O, P, Q, R, S, T, U, V, f int32
	var W, x, j, X, y, k, Y, z, l, Z, A, n, aa, B, o, ab int32
	var C, D, ac, p, E, ad, F, G, h, ae, q, af, r, s, t, H int32
	var I, J, K, L, u, N int32
	v = 0
	c = 5381
	i = v
	g = v
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = l1 + i
	w = l2 + g
	if !(uint32(w) < 8) {
		e = 33
		O = int32(*(*int8)(unsafe.Add(a, uint32(d))))
		P = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
		Q = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
		R = int32(*(*int8)(unsafe.Add(a, uint32(d+3))))
		S = int32(*(*int8)(unsafe.Add(a, uint32(d+4))))
		T = int32(*(*int8)(unsafe.Add(a, uint32(d+5))))
		U = int32(*(*int8)(unsafe.Add(a, uint32(d+6))))
		V = int32(*(*int8)(unsafe.Add(a, uint32(d+7))))
		c = (((((((c*e+O)*e+P)*e+Q)*e+R)*e+S)*e+T)*e+U)*e + V
		i = i + 8
		g = g + -8
		goto i
	}
	f = l1 - g
	switch w {
	default:
		p = c
	case 1:
		goto j
	case 2:
		B = c
		o = f
		goto b
	case 3:
		goto k
	case 4:
		z = c
		l = f
		goto c
	case 5:
		goto l
	case 6:
		x = c
		j = f
		goto d
	case 7:
		goto m
	}
n:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = E + (ad|p)<<2
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != -1 {
		goto p
	}
	N = 0
q:
	m.StepsLeft = b
	return N
e:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	p = C*33 + ac
	goto n
b:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	C = B*33 + ab
	D = o + 1
	goto e
f:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	B = A*33 + aa
	o = n + 1
	goto b
c:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	A = z*33 + Z
	n = l + 1
	goto f
g:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	z = y*33 + Y
	l = k + 1
	goto c
d:
	X = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	y = x*33 + X
	k = j + 1
	goto g
m:
	W = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	x = c*33 + W
	j = l1 - g + 1
	goto d
j:
	C = c
	D = f
	goto e
k:
	A = c
	n = f
	goto f
l:
	y = c
	k = f
	goto g
p:
	h = E + G
	ae = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ae != p|-2147483648 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if af != l2 {
		goto a
	}
	r = 0
	if l2 == r {
		u = r
		goto h
	}
	s = q + 16
	t = l1
	H = l2
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if I != J {
		goto s
	}
	K = 1
	L = H + -1
	if L != 0 {
		s = s + K
		t = t + K
		H = L
		goto r
	}
	u = r
h:
	if u == 0 {
		N = h
		goto q
	}
a:
	F = h + 12
	goto o
s:
	u = I - J
	goto h
}
func Fn5226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, L, N, q, O, h, P, r, s, i, t, e, f, Q, j, R int32
	var k, l, n, u, v, w, x, y, o, z, p, A, c, B, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, C, D, ad, E, F, d, G int32
	var ae, H, af, ag, ah, ai, I, J, g int32
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		m.StepsLeft = b - 1
		N = Fn5286(m, l1+16, L)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q&12 == 0 {
		goto g
	}
	if q&8 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aa&64 != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac & -17
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C + D
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad + D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = C * 24
	d = E + F
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = G
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = E + (G|ae)<<2
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	I = ag
	J = ah
	g = d
j:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	m.StepsLeft = b
	return g
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(X) < uint32(Y) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
h:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(h+(P|r)<<2)))
	if s == -1 {
		goto b
	}
	i = h + s
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == l1 {
		c = i
		goto e
	}
	e = i
	f = t
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Q != r {
		goto c
	}
	if f == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != R {
		goto c
	}
	k = 0
	if j == k {
		o = k
		goto f
	}
	l = f + 16
	n = l1 + 16
	u = j
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if v != w {
		goto m
	}
	x = 1
	y = u + -1
	if y != 0 {
		l = l + x
		n = n + x
		u = y
		goto l
	}
	o = k
f:
	if o == 0 {
		c = e
		goto e
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == -1 {
		goto b
	}
	p = h + z
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != l1 {
		e = p
		f = A
		goto k
	}
	c = p
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if B == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
n:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	I = T
	J = U
	g = c
	goto j
a:
	m.StepsLeft = b
	return 0
m:
	o = v - w
	goto f
}
func Fn5227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, N, O, r, P, i, Q, s, t, j, u, e, f, R, k, S int32
	var l, n, o, v, w, x, y, z, p, A, q, B, c, T, U, g int32
	var C, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, D, E, ag, F int32
	var G, d, H, ah, I, ai, aj, ak, al, J, K, h int32
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		m.StepsLeft = b - 1
		O = Fn5286(m, l1+16, N)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r&12 == 0 {
		goto g
	}
	if r&8 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if ad&64 != 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae + 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af & -17
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D + E
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ag + E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = D * 24
	d = F + G
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = F + (H|ah)<<2
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	J = aj
	K = ak
	h = d
j:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	m.StepsLeft = b
	return h
b:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aa) < uint32(ab) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto d
h:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(i+(Q|s)<<2)))
	if t == -1 {
		goto b
	}
	j = i + t
	u = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if u == l1 {
		c = j
		goto e
	}
	e = j
	f = u
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if R != s {
		goto c
	}
	if f == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != S {
		goto c
	}
	l = 0
	if k == l {
		p = l
		goto f
	}
	n = f + 16
	o = l1 + 16
	v = k
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if w != x {
		goto m
	}
	y = 1
	z = v + -1
	if z != 0 {
		n = n + y
		o = o + y
		v = z
		goto l
	}
	p = l
f:
	if p == 0 {
		c = e
		goto e
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A == -1 {
		goto b
	}
	q = i + A
	B = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if B != l1 {
		e = q
		f = B
		goto k
	}
	c = q
e:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if T != 12 {
		g = c
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	g = U
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
o:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	J = W
	K = X
	h = g
	goto j
a:
	m.StepsLeft = b
	return 0
m:
	p = w - x
	goto f
}
func Fn5231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, d, e, U, V, W, X, Y, Z, aa, ab, ac, j, w, ad int32
	var k, x, ae, l, y, af, n, z, ag, o, A, ah, B, C, ai, D int32
	var h, E, aj, F, ak, G, H, p, al, q, am, r, s, t, I, J int32
	var K, L, N, u, an, ao, ap, aq, v, O, ar, P, Q, as, at, au int32
	var av, aw, ax, f, R, g, S, ay, az, aA, aB, aC, T, aD, aE int32
	var aF int64
	c = l1
	i = l2
	d = 5381
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < 8 {
		goto m
	}
	e = 33
	U = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	V = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	W = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	X = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(c+7))))
	c = c + 8
	i = i + -8
	d = (((((((d*e+U)*e+V)*e+W)*e+X)*e+Y)*e+Z)*e+aa)*e + ab
	goto l
n:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E&12 == 0 {
		goto o
	}
	if E&8 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn5206(m, l0)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v + O
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ar + O
	P = 24
	Q = l2&-8 + P
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if at&128 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	au = Fn5420(m, Q)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = au
	R = 150
r:
	g = as + v*P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	S = f + 16
	if l2 == 0 {
		goto s
	}
	base.MemoryCopy(m, S, l1, l2)
s:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(S+l2))) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az & -17
	aF = *(*int64)(unsafe.Add(a, uint32(l3)))
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(g))) = aF
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	T = (aC | h) << 2
	aD = *(*int32)(unsafe.Add(a, uint32(aB+T)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aE+T))) = v * 24
	m.StepsLeft = b
	return g
m:
	switch i {
	default:
		D = d
	case 1:
		goto t
	case 2:
		o = c
		A = d
		goto d
	case 3:
		goto u
	case 4:
		l = c
		y = d
		goto e
	case 5:
		goto v
	case 6:
		j = c
		w = d
		goto f
	case 7:
		goto w
	}
x:
	h = D | -2147483648
	goto n
g:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	D = C*33 + ai
	goto x
d:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	B = o + 1
	C = A*33 + ah
	goto g
h:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	A = z*33 + ag
	goto d
e:
	af = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	z = y*33 + af
	goto h
i:
	ae = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	y = x*33 + ae
	goto e
f:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	x = w*33 + ad
	goto i
w:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	j = c + 1
	w = d*33 + ac
	goto f
t:
	B = c
	C = d
	goto g
u:
	n = c
	z = d
	goto h
v:
	k = c
	x = d
	goto i
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ao) < uint32(ap) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5229(m, l0)
	a = m.M
	b = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
p:
	m.StepsLeft = b - 1
	Fn5207(m, l0)
	a = m.M
	b = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto j
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = F + (ak|h)<<2
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == -1 {
		goto j
	}
	p = F + H
	al = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if al != h {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if q == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if am != l2 {
		goto b
	}
	r = 0
	if l2 == r {
		u = r
		goto k
	}
	s = q + 16
	t = l1
	I = l2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if J != K {
		goto A
	}
	L = 1
	N = I + -1
	if N != 0 {
		s = s + L
		t = t + L
		I = N
		goto z
	}
	u = r
k:
	if u != 0 {
		goto b
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
b:
	G = p + 12
	goto y
A:
	u = J - K
	goto k
q:
	m.StepsLeft = b - 1
	aw = Fn5415(m, Q)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	f = aw
	R = 22
	goto r
}
func Fn5327(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, r, s, t, u, v, w, f, x, y, g, z, A, B int32
	var C, D, E, F, G, H, I, c, d, J, h, e, K, L, i, j int32
	var N, k, l, n, O, P, Q, R, S, T int32
	_ = R
	m.StepsLeft = a - 1
	Fn4776(m)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn4855(m, 11252860)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn3506(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn259(m)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn257(m, 11159660, 11159648)
	b = m.M
	a = m.StepsLeft
	s = *(*int32)(unsafe.Add(b, _consts[130]))
	m.StepsLeft = a - 1
	Fn7238(m, s)
	b = m.M
	a = m.StepsLeft
	t = *(*int32)(unsafe.Add(b, _consts[96]))
	m.StepsLeft = a - 1
	Fn5251(m, t)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	Fn5256(m, v)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(b, _consts[131])) = f
	*(*int32)(unsafe.Add(b, _consts[132])) = f
	x = *(*int32)(unsafe.Add(b, _consts[125]))
	m.StepsLeft = a - 1
	Fn7239(m, x)
	b = m.M
	a = m.StepsLeft
	y = *(*int32)(unsafe.Add(b, _consts[126]))
	m.StepsLeft = a - 1
	Fn7239(m, y)
	b = m.M
	a = m.StepsLeft
	g = 0
	*(*int32)(unsafe.Add(b, _consts[126])) = g
	*(*int32)(unsafe.Add(b, _consts[125])) = g
	z = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	Fn5251(m, z)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, _consts[133]))
	m.StepsLeft = a - 1
	Fn7239(m, B)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn2996(m)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, _consts[134]))
	m.StepsLeft = a - 1
	Fn7239(m, D)
	b = m.M
	a = m.StepsLeft
	E = *(*int32)(unsafe.Add(b, _consts[96]))
	m.StepsLeft = a - 1
	Fn7239(m, E)
	b = m.M
	a = m.StepsLeft
	F = *(*int32)(unsafe.Add(b, _consts[80]))
	m.StepsLeft = a - 1
	Fn7239(m, F)
	b = m.M
	a = m.StepsLeft
	G = *(*int32)(unsafe.Add(b, _consts[135]))
	m.StepsLeft = a - 1
	Fn5251(m, G)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[135]))
	m.StepsLeft = a - 1
	Fn7239(m, I)
	b = m.M
	a = m.StepsLeft
	c = 0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c != 8 {
		goto c
	}
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, _consts[136]))
	if d == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, _consts[136])) = J
	m.StepsLeft = a - 1
	Fn7238(m, d)
	b = m.M
	a = m.StepsLeft
	goto d
a:
	m.StepsLeft = a
	return
e:
	m.StepsLeft = a - 1
	Fn233(m)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[137]))
	if i == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn7239(m, i)
	b = m.M
	a = m.StepsLeft
	j = 0
	*(*int32)(unsafe.Add(b, _consts[137])) = j
	*(*int32)(unsafe.Add(b, _consts[138])) = j
	N = *(*int32)(unsafe.Add(b, _consts[139]))
	*(*int32)(unsafe.Add(b, _consts[4])) = N<<2 + -1
f:
	k = *(*int32)(unsafe.Add(b, _consts[140]))
	if k == 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn7239(m, k)
	b = m.M
	a = m.StepsLeft
	*(*int64)(unsafe.Add(b, _consts[140])) = 0
g:
	l = *(*int32)(unsafe.Add(b, _consts[141]))
	if l == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn7239(m, l)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[141])) = 0
h:
	n = 0
	*(*int32)(unsafe.Add(b, _consts[139])) = n
	*(*int32)(unsafe.Add(b, _consts[142])) = n
	m.StepsLeft = a - 1
	Fn4863(m)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *(*int32)(unsafe.Add(b, _consts[143]))
	m.StepsLeft = a - 1
	Fn7238(m, Q)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, _consts[143])) = P
	m.StepsLeft = a - 1
	R = Fn5310(m)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	*(*uint8)(unsafe.Add(b, _consts[144])) = uint8(T)
	m.StepsLeft = a
	return
c:
	h = c << 2
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = *(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[145])))
	if e != 0 {
		K = *(*int32)(unsafe.Add(b, uint32(e)))
		*(*int32)(unsafe.Add(b, uint32(h)+uint32(_consts[145]))) = K
		m.StepsLeft = a - 1
		Fn7238(m, e)
		b = m.M
		a = m.StepsLeft
		goto i
	}
	c = c + 1
	goto b
}
func Fn5510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ac, r, E, ad, p, g, F, i, G, ae, H, b, s, t, af, ag int32
	var x, I, ah, ai, aj, ak, al, am, an, ao, J, ap, aq, ar, as, d int32
	var K, L, y, at, u, N, au, q, h, O, j, P, av, Q, e, f int32
	var R, S, z, v, T, A, U, V, k, l, aw, ax, W, ay, B, C int32
	var w, X, D, Y, Z, n, o, az, aA, aa, aB, ab int32
	ac = m.G0
	r = ac - 16
	m.G0 = r
	E = -2
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	p = l0
	g = E
	F = ad + 119
	i = 0
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = F & 255
	if 6 < uint32(G) {
		H = 0
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[146])))
	H = ae
p:
	b = p + H + 3
c:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch s + -118 {
	case 0, 27, 28, 29, 30, 31, 32:
		goto k
	case 1:
		goto q
	case 2, 3, 4, 5, 6, 7, 8, 9, 13, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 33, 34, 35, 37, 39, 41, 43, 45, 46, 47, 48, 50:
		goto f
	case 10, 11, 12, 14:
		goto r
	case 21, 26:
		goto s
	case 36, 38, 40, 42, 44:
		goto t
	case 49:
		goto u
	case 51, 52:
		goto k
	default:
	}
	if 2 <= uint32(s+-4) {
		goto f
	}
k:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[147]))))
	b = b + as
	goto c
l:
	m.G0 = r + 16
	m.StepsLeft = c
	return ab
a:
	ab = 0
	goto l
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	ab = o
	goto l
d:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	aa = p + az<<8 + aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aB == 120 {
		p = aa
		g = n
		F = 239
		i = o
		goto o
	}
	goto v
m:
	switch d + -48 {
	case 0, 1, 8:
		D = b
		goto i
	case 2, 3, 4, 5, 7:
		goto a
	case 6:
		goto w
	default:
	}
	if uint32(d+-35) < 2 {
		w = b
		goto g
	}
	if d == 29 {
		w = b
		goto g
	}
	if d == 30 {
		D = b
		goto i
	}
	if d == 41 {
		goto x
	}
	if d == 43 {
		w = b
		goto g
	}
	goto a
y:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	K = d + -127
	if 16 < uint32(K) {
		goto m
	}
	if int32(1)<<(uint(K)%32)&102353 == 0 {
		goto m
	}
	L = r + 12
	y = l2 + (base.B2i32(d == 127) | base.B2i32(d == 131))
	at = m.G0
	u = at - 16
	m.G0 = u
	N = -2
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = b
	h = N
	O = au + 119
	j = 0
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = O & 255
	if 6 < uint32(P) {
		Q = 0
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[146])))
	Q = av
A:
	m.StepsLeft = c - 1
	e = Fn5517(m, q+Q+3, 1)
	a = m.M
	c = m.StepsLeft
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	R = f + -127
	if 16 < uint32(R) {
		goto n
	}
	if int32(1)<<(uint(R)%32)&102353 == 0 {
		goto n
	}
	m.StepsLeft = c - 1
	S = Fn5510(m, e, u+12, y+(base.B2i32(f == 127)|base.B2i32(f == 131)))
	a = m.M
	c = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if 4294967293 < uint32(z) {
		goto b
	}
	if uint32(h) <= 4294967293 {
		goto B
	}
	k = z
	l = S
e:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	W = q + aw<<8 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ay == 120 {
		q = W
		h = k
		O = 239
		j = l
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	B = l
C:
	m.G0 = u + 16
	C = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if 4294967293 < uint32(C) {
		goto a
	}
	if uint32(g) <= 4294967293 {
		goto D
	}
	n = C
	o = B
	goto d
f:
	goto y
t:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[147]))))
	b = b + aq + ar
	goto c
s:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if am != 149 {
		goto f
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	J = b + an<<8 + ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ap != 121 {
		goto f
	}
	b = J + 3
	goto c
u:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	b = b + ak<<8 + al + 4
	goto c
q:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	b = b + ai<<8 + aj
	goto c
r:
	t = b
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	x = t + af<<8 + ag
	I = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if I == 120 {
		t = x
		goto E
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[147]))))
	b = x + ah
	goto c
b:
	B = 0
	goto C
n:
	switch f + -48 {
	case 0, 1, 8:
		A = e
		goto j
	case 2, 3, 4, 5, 7:
		goto b
	case 6:
		goto F
	default:
	}
	if uint32(f+-35) < 2 {
		v = e
		goto h
	}
	if f == 29 {
		v = e
		goto h
	}
	if f == 30 {
		A = e
		goto j
	}
	if f == 41 {
		goto G
	}
	if f == 43 {
		v = e
		goto h
	}
	goto b
B:
	if j != S {
		goto b
	}
	if h != z {
		goto b
	}
	k = h
	l = j
	goto e
H:
	if j != T {
		goto b
	}
	k = h
	l = j
	goto e
j:
	if y == 0 {
		goto b
	}
	U = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	if U < 0 {
		goto b
	}
	V = U & 255
	if uint32(h) <= 4294967293 {
		goto I
	}
	k = 1
	l = V
	goto e
F:
	A = e + 2
	goto j
h:
	if y == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if uint32(h) <= 4294967293 {
		goto H
	}
	k = 0
	l = T
	goto e
G:
	v = e + 2
	goto h
I:
	if j == V {
		k = h
		l = j
		goto e
	}
	goto b
D:
	if i != B {
		goto a
	}
	if g != C {
		goto a
	}
	n = g
	o = i
	goto d
J:
	if i != X {
		goto a
	}
	n = g
	o = i
	goto d
i:
	if l2 == 0 {
		goto a
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(D)+1)))
	if Y < 0 {
		goto a
	}
	Z = Y & 255
	if uint32(g) <= 4294967293 {
		goto K
	}
	n = 1
	o = Z
	goto d
w:
	D = b + 2
	goto i
g:
	if l2 == 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if uint32(g) <= 4294967293 {
		goto J
	}
	n = 0
	o = X
	goto d
x:
	w = b + 2
	goto g
K:
	if i == Z {
		n = g
		o = i
		goto d
	}
	goto a
	goto a
}
func Fn5551(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, b, e, y, g, z, A, B, o, C, p, q, r, D, E, F int32
	var h, G, i, H, j, I, J, s, t, K, L, N, k, O, u, P int32
	var d, Q, R, S, f, T, U, l, v, w, V, n, W int32
	x = m.G0
	b = x - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 6 {
		p = l1
		q = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if g&65280 == 0 {
		o = g
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	o = B
f:
	if o&255 != 6 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	p = b + 32
	q = C
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	h = p
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if G == 6 {
		k = l2
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if i&65280 == 0 {
		s = i
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	s = J
i:
	if s&255 == 6 {
		k = b + 16
		goto b
	}
	t = b + 16
	m.StepsLeft = c - 1
	K = Fn3454(m, t, b+8, 2)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		u = t
		goto c
	}
	m.StepsLeft = c - 1
	Fn3429(m, 2, 4, b+16)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = b + 16
j:
	if h != b+32 {
		n = l
		goto k
	}
	v = h
	w = l
l:
	m.StepsLeft = c - 1
	Fn5095(m, v)
	a = m.M
	c = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = w
k:
	if n != b+16 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn5095(m, n)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	m.G0 = b + 48
	m.StepsLeft = c
	return
g:
	r = b + 32
	m.StepsLeft = c - 1
	D = Fn3454(m, r, b+12, 1)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		h = r
		goto h
	}
	m.StepsLeft = c - 1
	Fn3429(m, 1, 4, b+32)
	a = m.M
	c = m.StepsLeft
	F = m.ExcPending
	if F == 0 {
		v = b + 32
		w = l2
		goto l
	}
a:
	m.StepsLeft = c
	return
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.StepsLeft = c - 1
	d = Fn5539(m, P)
	a = m.M
	c = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto d
b:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	u = k
	goto c
m:
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = 0
	m.StepsLeft = c - 1
	Fn5542(m, d, S, l0, f, f, f, f)
	a = m.M
	c = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U + -1
	l = u
	goto j
}
func Fn5562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, x, c, i, y, z, o, A, j, B, C, D, k, f, d, p int32
	var E, F, G, q, r, g, s, t, l, H, I, u, e, n, J, K int32
	var v, L, N, O, P, Q, R, w, S, T int32
	_, _ = L, O
	h = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	if l5 == h {
		goto e
	}
	m.StepsLeft = b - 1
	i = Fn5563(m, l1, l2, l3, l4, l5, l7, c+28, l8)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if z&64 != 0 {
		goto g
	}
	o = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
c:
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.G0 = c + 32
	m.StepsLeft = b
	return T
e:
	A = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	m.StepsLeft = b - 1
	j = Fn5201(m, A)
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
	f = h
	d = D
	p = 0
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+8)))
	if E&4 == 0 {
		goto j
	}
	q = f + 1
	r = d + 16
	g = p
	s = f
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t == 6 {
		goto l
	}
	if t == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	l = Fn5118(m, d)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	u = l
	e = l
m:
	m.StepsLeft = b - 1
	n = Fn5563(m, l1, l2, l3, l4, u, l7, c+28, l8)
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
		goto n
	}
	v = 262
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if g == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	L = Fn5228(m, j, g, c+8)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	if e == 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Q&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	w = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	k = k + -1
	f = q
	d = r
	p = g
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
a:
	m.StepsLeft = b
	return 0
g:
	o = 6
	goto h
j:
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = f
	r = d + 24
	g = F
	s = G
	goto k
l:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	u = I
	e = 0
	goto m
n:
	v = 6
	goto o
p:
	m.StepsLeft = b - 1
	O = Fn5239(m, j, s, c+8)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5566(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, B, c, e, C, k, f, D, E, l, F, G, g, H, I, n int32
	var J, K, h, L, N, o, O, P, i, Q, R, p, S, T, q, r int32
	var U, d, V, W, X, Y, Z, aa, ab, s, t, u, v, w, x, y int32
	var z, A, ac int32
	j = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4294967292 < uint32(e+-5) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3420(m, 2, 4)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	x = 1
	y = j
	z = k
	A = k
h:
	m.StepsLeft = b - 1
	Fn3421(m, x, y, 0, z, A)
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
g:
	f = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 6 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
j:
	g = l0 + 64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H != 6 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
l:
	if e == 2 {
		goto b
	}
	h = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L != 4 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
n:
	if e != 4 {
		goto b
	}
	i = l0 + 96
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Q != 4 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c))) = R
b:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	d = Fn5539(m, U)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if d != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
a:
	m.StepsLeft = b
	return
d:
	x = 9
	y = u
	z = v
	A = w
	goto h
e:
	u = s
	v = 4
	w = t
	goto d
i:
	l = 1
	m.StepsLeft = b - 1
	F = Fn3453(m, f, c+12, l)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		s = l
		t = f
		goto e
	}
	goto j
k:
	n = 2
	m.StepsLeft = b - 1
	J = Fn3453(m, g, c+8, n)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		s = n
		t = g
		goto e
	}
	goto l
f:
	u = q
	v = 0
	w = r
	goto d
m:
	o = 3
	m.StepsLeft = b - 1
	O = Fn3446(m, h, c+4, o)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		q = o
		r = h
		goto f
	}
	goto n
o:
	p = 4
	m.StepsLeft = b - 1
	S = Fn3446(m, i, c, p)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
	q = p
	r = i
	goto f
p:
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn5567(m, d, X, l1, Y, Z)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ab + -1
	goto c
}
func Fn5852(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, K, c, n, L, N, O, P, i, o, Q, u, R, v, S, T int32
	var d, U, j, V, k, W, w, l, X, p, e, x, y, z, A, q int32
	var B, C, D, r, E, F, Y, g, f, h, Z, G, H, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, I, an, J, ao, ap, aq int32
	var ar, as, at, au, av, aw, s, ax, ay, az, aA, aB int32
	_, _, _, _, _, _, _ = S, ac, ag, ao, ar, av, aA
	t = 0
	K = m.G0
	c = K - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L == t {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b - 1
	O = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	i = n + -16
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	Q = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if Q == 0 {
		I = o
		goto e
	}
	u = n + -8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if R&1 == 0 {
		goto g
	}
	v = 0
	m.StepsLeft = b - 1
	S = Fn3385(m, v, 8499735, v)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T == 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ar = Fn5240(m, aq, c+8)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	at = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	av = Fn5240(m, au, c+8)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn3115(m, n)
	a = m.M
	b = m.StepsLeft
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ay + 1
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	aA = Fn5240(m, az, c+8)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
e:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	J = 0
	m.StepsLeft = b - 1
	ao = Fn3405(m, J, J, 8499790, c)
	a = m.M
	b = m.StepsLeft
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
g:
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d&3 == 0 {
		e = d
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if U != 0 {
		goto i
	}
	f = d - d
j:
	m.StepsLeft = b - 1
	h = Fn5415(m, f&-8+24)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	G = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	H = h + 16
	if f == G {
		goto k
	}
	base.MemoryCopy(m, H, d, f)
k:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(H+f))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ac = Fn5240(m, ab, c+8)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ag = Fn5240(m, af, c+8)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	m.StepsLeft = b - 1
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, i, c+28, c+8)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	I = am
	goto e
c:
	f = g - d
	goto j
b:
	x = e + -5
	y = e + -4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = 4
	A = x + z
	q = y + z
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = q
		goto l
	}
	D = A
	r = q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = 1
	F = D + E
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Y != 0 {
		D = F
		r = r + E
		goto m
	}
	g = F
	goto c
i:
	j = d + 1
	if j&3 == 0 {
		e = j
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if V == 0 {
		g = j
		goto c
	}
	k = d + 2
	if k&3 == 0 {
		e = k
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if W == 0 {
		g = k
		goto c
	}
	w = 3
	l = d + w
	if l&w == 0 {
		e = l
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if X == 0 {
		g = l
		goto c
	}
	p = d + 4
	if p&3 != 0 {
		g = p
		goto c
	}
	e = p
	goto b
}
func Fn5897(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, J, c, d, k, l, K, n, e, L, o, p, N, O, q, r int32
	var s, t, f, P, Q, u, R, S, g, T, v, w, U, V, W, h int32
	var X, i, x, y, Y, Z, aa, z, A, B, C, D, E, F, G, H int32
	var I, ab int32
	j = 0
	J = m.G0
	c = J - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 512
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = -4
	if uint32(k) < uint32(d+k) {
		goto f
	}
	l = 1
	m.StepsLeft = b - 1
	Fn3420(m, l, 3)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = 0
	F = l
	G = j
	H = n
	I = n
g:
	m.StepsLeft = b - 1
	Fn3421(m, F, G, 0, H, I)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	e = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L != 6 {
		goto h
	}
	q = e
i:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = 0
	if d == 1 {
		i = t
		goto c
	}
	f = l0 + 64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P != 4 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
k:
	if d != 3 {
		i = t
		goto c
	}
	g = l0 + 80
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if T != 4 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	h = v
m:
	if h&-1048577 == 0 {
		i = h
		goto c
	}
	m.StepsLeft = b - 1
	Fn3433(m, 3, 8562080, 0)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
d:
	F = 9
	G = C
	H = D
	I = E
	goto g
h:
	o = c + 12
	p = 1
	m.StepsLeft = b - 1
	N = Fn3453(m, e, o, p)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		q = o
		goto i
	}
	C = p
	D = 4
	E = e
	goto d
e:
	C = A
	D = 0
	E = B
	goto d
c:
	if s != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	u = 2
	m.StepsLeft = b - 1
	R = Fn3446(m, f, c+8, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		A = u
		B = f
		goto e
	}
	goto k
l:
	w = 3
	m.StepsLeft = b - 1
	U = Fn3446(m, g, c+4, w)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		A = w
		B = g
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = W
	goto m
n:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x < y {
		goto o
	}
	m.StepsLeft = b - 1
	Fn3433(m, 2, 8555974, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
o:
	m.StepsLeft = b - 1
	Z = Fn5894(m, r+16, s, i, y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto p
	}
	z = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto b
p:
	z = 3
	goto q
}
func Fn6043(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, u, v, c, n, w, x, o, y, z, A, B, h, C, D, p int32
	var E, F, G, H, I, d, i, J, K, e, j, L, k, N, O, q int32
	var P, l, Q, R, f, r, S, T, g, U, s, V, W, X, Y int32
	_ = X
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	m.StepsLeft = b
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(v+-16)))
	if c != 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if n == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+16))
	x = *(*int32)(unsafe.Add(a, _consts[149]))
	if w == x {
		goto c
	}
h:
	o = 0
	m.StepsLeft = b - 1
	Fn5351(m, o, 8408976, o)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y == 0 {
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
g:
	m.StepsLeft = b - 1
	z = Fn3467(m, c)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if h&1 == 0 {
		p = h
		goto i
	}
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(C+h)))
	p = D
i:
	if p != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3161(m, c)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	m.StepsLeft = b - 1
	F = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	H = *(*int32)(unsafe.Add(a, uint32(c)+104))
	I = *(*int32)(unsafe.Add(a, uint32(c)+100))
	d = I
	i = H * 24
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if J == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+20)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j&4 == 0 {
		goto k
	}
	if j&16 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if L == c {
		goto d
	}
b:
	d = d + 24
	i = i + -24
	goto j
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if k&1 == 0 {
		q = k
		goto l
	}
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	O = *(*int32)(unsafe.Add(a, uint32(N+k)))
	q = O
l:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	l = q + P<<4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if Q != 12 {
		f = l
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	f = R
m:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	S = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if S&33554431 == 0 {
		goto n
	}
	if r&255 == 0 {
		goto b
	}
n:
	if r&255 != 10 {
		g = f
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	g = T + 8
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if U == 0 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = V + 1
p:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	X = Fn5226(m, W, K, g)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
k:
	if j&16 == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn6063(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, d, J, K, L, h, e, r, N, O, s, P, Q, c, R, t int32
	var S, u, T, U, i, V, v, W, X, Y, w, Z, aa, j, ab, ac int32
	var ad, x, ae, af, ag, y, z, ah, ai, k, l, aj, A, n, B, f int32
	var g, ak, C, al, am, D, o, E, p, q, an, ao, ap, aq, F, ar int32
	var as, at, au, G, av, H, aw int32
	var ax, ay int64
	_, _ = ah, at
	I = m.G0
	d = I - 48
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 28
	m.StepsLeft = b - 1
	K = Fn3462(m, J, 8523688, d+16)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(h+-16)))
	if e != 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if r == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)+16))
	O = *(*int32)(unsafe.Add(a, _consts[149]))
	if N == O {
		goto b
	}
l:
	s = 0
	m.StepsLeft = b - 1
	Fn5351(m, s, 8408976, s)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
k:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+28))
	m.StepsLeft = b - 1
	c = Fn5184(m, Q, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	t = h + -24
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if S == 0 {
		goto f
	}
	u = 0
	T = *(*int32)(unsafe.Add(a, _consts[77]))
	if e != T {
		i = u
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U != 8 {
		i = u
		goto g
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	i = base.B2i32(ax == 7308057374787985247)
g:
	if i == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(h+-32)))
	m.StepsLeft = b - 1
	v = Fn3039(m, V)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5949(m, e, v, 0, l1)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G&64 != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	H = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto b
	}
	if G&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
c:
	y = e + 40
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != 0 {
		k = z
		goto o
	}
	m.StepsLeft = b - 1
	ah = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = ai
o:
	l = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l+(aj|k)<<2)))
	if A == -1 {
		goto h
	}
	n = l + A
	B = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if B == c {
		p = n
		goto i
	}
	f = n
	g = B
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ak != k {
		goto e
	}
	if g == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != al {
		goto e
	}
	m.StepsLeft = b - 1
	am = Fn7207(m, g+16, c+16, C)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		p = f
		goto i
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if D == -1 {
		goto h
	}
	o = l + D
	E = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if E != c {
		f = o
		g = E
		goto p
	}
	p = o
i:
	q = p
q:
	if q == 0 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn5949(m, e, an, 0, l1)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
f:
	w = 0
	Z = *(*int32)(unsafe.Add(a, _consts[77]))
	if e != Z {
		j = w
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa != 8 {
		j = w
		goto j
	}
	ay = *(*int64)(unsafe.Add(a, uint32(c)+16))
	j = base.B2i32(ay == 7308057374787985247)
j:
	if j == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ab = Fn3473(m, d+32, e)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	x = Fn3039(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5949(m, e, x, 0, l1)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, d+32)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Y != 0 {
		goto c
	}
	goto f
r:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	F = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq + F
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + F
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[149]))
	m.StepsLeft = b - 1
	at = Fn3405(m, as, ar, 8399420, d)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
h:
	q = 0
	goto q
n:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6074(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, d, I, J, K, L, f, u, N, O, v, P, Q, w, R, x int32
	var y, S, T, e, U, V, g, k, W, l, X, Y, Z, aa, ab, c int32
	var z, ac, ad, n, o, ae, A, p, B, h, i, af, C, ag, ah, D int32
	var q, E, r, s, ai, t, j, aj, F, G, ak, al int32
	_ = ac
	H = m.G0
	d = H - 16
	m.G0 = d
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	m.StepsLeft = b - 1
	J = Fn3462(m, I, 8523688, d)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == -1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(L+-16)))
	if f != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if u == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+16))
	O = *(*int32)(unsafe.Add(a, _consts[149]))
	if N == O {
		goto a
	}
j:
	v = 0
	m.StepsLeft = b - 1
	Fn5351(m, v, 8408976, v)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
b:
	m.StepsLeft = b
	return
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if Q&1 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if w == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(R+w)))
	if x == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y != 0 {
		e = y
		goto e
	}
k:
	m.StepsLeft = b - 1
	S = Fn3464(m, f)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	e = S
e:
	U = *(*int32)(unsafe.Add(a, uint32(e)+20))
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = V
	k = U * 24
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto m
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if W == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if X != 11 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g+20)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+24))
	m.StepsLeft = b - 1
	aa = Fn3466(m, l, Y, Z)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa != 0 {
		goto a
	}
f:
	g = g + 24
	k = k + -24
	goto l
d:
	e = f + 128
	goto e
m:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != 0 {
		n = z
		goto n
	}
	m.StepsLeft = b - 1
	ac = Fn5285(m, c)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = ad
n:
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(o+(ae|n)<<2)))
	if A == -1 {
		goto g
	}
	p = o + A
	B = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if B == c {
		r = p
		goto h
	}
	h = p
	i = B
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if af != n {
		goto c
	}
	if i == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != ag {
		goto c
	}
	m.StepsLeft = b - 1
	ah = Fn7207(m, i+16, c+16, C)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		r = h
		goto h
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D == -1 {
		goto g
	}
	q = o + D
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if E != c {
		h = q
		i = E
		goto o
	}
	r = q
h:
	s = r
p:
	if s != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn5342(m, 8192, 8412542, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if F&65280 == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if G&128 == 0 {
		goto r
	}
	if G&15 != 8 {
		goto s
	}
r:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
	goto a
g:
	s = 0
	goto p
s:
	m.StepsLeft = b - 1
	Fn5099(m, l1)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, c, i, r, j, s, t, u, v, k, w, x, l, y, f, z int32
	var e, A, B, n, C, D, g, E, F, G, H, I, J, K, L, N int32
	var d, O, P, Q, o, R, S, h, p, T, U, V, W, X, Y, Z int32
	_, _, _, _ = t, E, T, X
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	i = l1 + -24
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r == 0 {
		goto c
	}
	if l2 != 0 {
		j = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	j = c
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	t = Fn349(m, l1, s, i, 8408114, 9, 0, 2, j, l3)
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-36))))
	if v == 0 {
		goto f
	}
	k = 0
	m.StepsLeft = b - 1
	Fn5351(m, k, 8502040, k)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if x == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
g:
	f = l1 + -64
	if l2 == 0 {
		goto h
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if z != 1 {
		goto i
	}
h:
	m.StepsLeft = b - 1
	e = Fn6236(m, f)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+-48)))
	if e == B {
		goto b
	}
	n = l1 + -35
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if C != 1 {
		g = 0
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	g = D
j:
	m.StepsLeft = b - 1
	E = Fn5240(m, e, l3)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if G != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	goto b
i:
	m.StepsLeft = b - 1
	H = Fn6237(m, c, f, l2)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != -1 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	Fn5352(m, K, l2, 1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, l3)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	m.StepsLeft = b - 1
	d = Fn6236(m, f)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+-48)))
	if d != P {
		goto l
	}
	m.StepsLeft = b - 1
	Fn6238(m, c)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
l:
	o = l1 + -35
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if R != 1 {
		h = 0
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	h = S
m:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	T = Fn5227(m, d, p, l3)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6238(m, c)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	if h == 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if Z != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	goto b
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	X = Fn5242(m, d, W, l3)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6307(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, e, l, n, d, R, o, D, S, T, E, U, v, g, w, V int32
	var F, p, x, W, X, q, y, Y, Z, r, G, h, aa, ab, c, ac int32
	var ad, ae, af, H, ag, ah, I, J, ai, aj, z, i, A, ak, K, s int32
	var B, al, am, t, C, an, ao, u, ap, L, N, aq, ar, as, at, k int32
	var au, av, aw, ax, ay, az, O, P, aA, j, aB, aC, aD, f int32
	var aE int64
	_ = ai
	Q = m.G0
	e = Q - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = l + -64
	m.StepsLeft = b - 1
	d = Fn6236(m, n)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	o = l + -44
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D != -1 {
		E = D
		goto j
	}
	m.StepsLeft = b - 1
	Fn6250(m, d, n)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	E = T
j:
	U = *(*int32)(unsafe.Add(a, _consts[150]))
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	g = *(*int32)(unsafe.Add(a, uint32(U+E*12+4)))
	if uint32(g) < uint32(v) {
		goto k
	}
	w = g
l:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = V & 4
	if F == 0 {
		goto m
	}
	p = g
	x = g<<4 | 8
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == p {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+x))))
	if X != 0 {
		r = p
		goto h
	}
	p = p + 1
	x = x + 16
	goto n
b:
	m.StepsLeft = b
	return 0
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac != 1 {
		f = c
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ad == 10 {
		f = c
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l+-56))))
	if ae != 8 {
		f = c
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l+-37))))
	if af&3 != 0 {
		f = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if H != -1 {
		I = H
		goto o
	}
	m.StepsLeft = b - 1
	Fn6250(m, d, n)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	I = ah
o:
	J = 12
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[150]))
	z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	i = *(*int32)(unsafe.Add(a, uint32(aj+I*J+4)))
	if uint32(i) < uint32(z) {
		goto p
	}
	A = i
q:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = ak & 4
	if K == 0 {
		goto r
	}
	s = i
	B = i<<4 | 8
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == s {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+B))))
	if am != 0 {
		u = s
		goto i
	}
	s = s + 1
	B = B + 16
	goto s
t:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aa != 12 {
		c = h
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	c = ab
	goto d
f:
	if h != 0 {
		goto t
	}
	c = 0
	goto d
k:
	w = v
	goto l
c:
	h = 0
	goto f
h:
	if uint32(v) <= uint32(r) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F == 0 {
		goto u
	}
	h = G + r<<4
	goto f
m:
	q = g
	y = g*24 + 8
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == q {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+y))))
	if Z != 0 {
		r = q
		goto h
	}
	q = q + 1
	y = y + 24
	goto v
u:
	h = G + r*24
	goto f
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
g:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	k = Fn3119(m, as, at, 1)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if k == 0 {
		f = c
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if av&33554431 == 0 {
		f = c
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aw&128 == 0 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az + O
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + O
	P = 0
	m.StepsLeft = b - 1
	Fn5351(m, P, 8427917, e)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	f = P
	goto a
p:
	A = z
	goto q
e:
	goto g
i:
	if uint32(z) <= uint32(u) {
		goto e
	}
	if K == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, 0)) = u
y:
	goto g
r:
	t = i
	C = i*24 + 8
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == t {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+C))))
	if ao != 0 {
		u = t
		goto i
	}
	t = t + 1
	C = C + 24
	goto z
x:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = ap + u*24
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if N != 0 {
		*(*int32)(unsafe.Add(a, uint32(e+J))) = N
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, 0)) = aq
	goto y
w:
	m.StepsLeft = b - 1
	j = Fn5391(m)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 111669149697
	aE = *(*int64)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	m.StepsLeft = b - 1
	Fn3630(m, j+24, k)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	f = c
	goto a
}
func Fn6396(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, e, p, q, c, r, k, s, f, t, u, v, w, x, y, g int32
	var z, h, A, B, l, i, C, j, D, E, n, d, F, G, H, I int32
	_ = x
	o = m.G0
	e = o - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3419(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c+-48)))
	if r != -1 {
		goto d
	}
	k = 0
	m.StepsLeft = b - 1
	Fn5351(m, k, 8507004, k)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(c+-40)))
	if f&15 != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 16
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[151]))
	m.StepsLeft = b - 1
	x = Fn3405(m, w, v, 8559061, e)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
e:
	if f&2 == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+-72)))
	z = *(*int32)(unsafe.Add(a, uint32(c+-68)))
	h = *(*int32)(unsafe.Add(a, uint32(c+-64)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if h&65280 == 0 {
		l = h
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	l = B
g:
	if l&255 == 6 {
		goto a
	}
h:
	m.StepsLeft = b - 1
	Fn5114(m, l1)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
f:
	if f&4 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+-88)))
	C = *(*int32)(unsafe.Add(a, uint32(c+-84)))
	j = *(*int32)(unsafe.Add(a, uint32(c+-80)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if j&65280 == 0 {
		n = j
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	n = E
j:
	if n&255 != 6 {
		goto h
	}
	goto a
i:
	d = *(*int32)(unsafe.Add(a, uint32(c+-36)))
	if d == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	H = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto a
l:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto a
}
func Fn6460(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, c, z, A, B, j, C, D, E, k, F, G, H, f, I, l int32
	var J, n, K, L, N, g, O, P, e, Q, h, i, o, p, q, r int32
	var s, t, u, R, S, d, v, T, w, U, V, x, W, X int32
	y = m.G0
	c = y - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l1 & 8190
	if l1&1 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 60
	m.StepsLeft = b - 1
	A = Fn3462(m, z, 8462888, c+32)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = A
f:
	if k == -1 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if G != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3436(m, 1)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = c + 64
	m.StepsLeft = b
	return
e:
	j = 16
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l1 | j
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 60
	m.StepsLeft = b - 1
	D = Fn3462(m, C, 8526395, c+j)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E == 0 {
		k = D
		goto f
	}
a:
	m.StepsLeft = b
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	if I == 0 {
		goto h
	}
	l = 0
	m.StepsLeft = b - 1
	Fn5351(m, l, 8499475, l)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
h:
	n = f + -4168
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153]))) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[154]))
	g = c + 48
	if g == L {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	P = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
i:
	*(*int32)(unsafe.Add(a, _consts[156])) = N
	*(*int32)(unsafe.Add(a, _consts[155])) = 1
	e = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if l1&2 == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(Q) < 7 {
		goto j
	}
	h = e + 16
	i = 8556304
	o = 7
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if p != q {
		goto l
	}
	r = 1
	s = o + -1
	if s != 0 {
		h = h + r
		i = i + r
		o = s
		goto k
	}
	t = 0
m:
	if t == 0 {
		goto d
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 16
	m.StepsLeft = b - 1
	u = Fn5314(m, 0, 8427412, c)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	m.StepsLeft = b - 1
	Fn6461(m, n, u)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+60))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v&64 != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	w = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto b
	}
	if v&128 == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
b:
	x = c + 48
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, _consts[155])) = W
	X = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, _consts[156])) = X
	goto c
d:
	m.StepsLeft = b - 1
	Fn6461(m, n, e)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
l:
	t = p - q
	goto m
n:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6559(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, N, c, k, l, n, o, O, p, d, P, q, r, Q, R, s int32
	var t, u, e, f, S, T, v, w, x, g, y, U, V, z, A, B int32
	var C, D, E, F, W, G, H, X, I, h, J, K, i, L, Y int32
	j = 0
	N = m.G0
	c = N - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = -3
	if uint32(n) < uint32(l+n) {
		goto i
	}
	o = 1
	m.StepsLeft = b - 1
	Fn3420(m, o, 2)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = 0
	C = p
	D = j
	E = o
	F = p
j:
	m.StepsLeft = b - 1
	Fn3421(m, E, D, 0, C, F)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return
k:
	m.StepsLeft = b - 1
	L = Fn2934(m, K, u+16, i)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if -1 < L {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
d:
	if i != 0 {
		goto k
	}
	goto c
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h < 0 {
		goto c
	}
	if uint32(h) < uint32(e) {
		goto m
	}
	J = e
n:
	K = I
	i = J
	goto d
f:
	H = 0
	m.StepsLeft = b - 1
	Fn5351(m, H, 8499515, H)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	if G != 0 {
		I = G
		goto e
	}
	goto f
i:
	d = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P != 6 {
		goto p
	}
	s = d
q:
	t = 1
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	e = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if l == t {
		x = t
		goto g
	}
	f = l0 + 64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch S + -1 {
	case 0:
		v = 1
		w = 0
		goto h
	default:
	case 3:
		goto r
	}
	y = 2
	m.StepsLeft = b - 1
	U = Fn3446(m, f, c+8, y)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto o
	}
	z = 1
	A = y
	B = f
s:
	C = z
	D = A
	E = 9
	F = B
	goto j
a:
	m.StepsLeft = b
	return
p:
	q = c + 12
	r = 1
	m.StepsLeft = b - 1
	Q = Fn3453(m, d, q, r)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		s = q
		goto q
	}
	z = 4
	A = r
	B = d
	goto s
g:
	g = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	if g == 0 {
		goto f
	}
	if x != 0 {
		K = g
		i = e
		goto d
	}
	I = g
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	x = v
	goto g
r:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	v = 0
	w = T
	goto h
m:
	J = h
	goto n
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	goto b
}
func Fn6568(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, v, w, c, k, x, l, y, d, n, z, o, A, B int32
	var e, p, C, q, D, f, r, E, s, F, g, t, G, u, H, I int32
	h = l0 + -4168
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[158])))
	if i == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[j].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn3219(m, l0)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[152])))
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	l = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	if k&128 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn7239(m, c)
	a = m.M
	b = m.StepsLeft
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[159])))
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	if n&128 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn7239(m, d)
	a = m.M
	b = m.StepsLeft
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[160])))
	switch B + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
e:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
h:
	m.StepsLeft = b - 1
	Fn5416(m, c)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
i:
	m.StepsLeft = b - 1
	Fn5416(m, d)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[162])))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r&64 != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	s = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto f
	}
	if r&128 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn7239(m, f)
	a = m.M
	b = m.StepsLeft
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[163])))
	if g == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	u = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto b
	}
	if t&128 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn7239(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.StepsLeft = b - 1
	Fn6527(m, h)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto e
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[161])))
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p&64 != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	q = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	if p&128 != 0 {
		m.StepsLeft = b - 1
		Fn7239(m, e)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b
		return
	}
	m.StepsLeft = b - 1
	Fn5416(m, e)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.StepsLeft = b
	return
l:
	m.StepsLeft = b - 1
	Fn5416(m, f)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
m:
	m.StepsLeft = b - 1
	Fn5416(m, g)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6694(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, g, x, y, z, e, A, B, h, C, D, E, p, i, j int32
	var F, G, d, q, k, H, I, f, r, J, l, K, L, N, n, s int32
	var O, P, Q, t, R, S, T, U, o, u, V, W, X, v, Y, Z int32
	var aa int32
	_ = T
	w = m.G0
	c = w - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	m.StepsLeft = b - 1
	y = Fn3462(m, x, 8470412, c)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto b
	}
	e = g + -16
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h = *(*int32)(unsafe.Add(a, uint32(B)+24))
	m.StepsLeft = b - 1
	Fn6690(m, e, h)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	D = Fn5200(m)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	i = g + -12
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	F = *(*int32)(unsafe.Add(a, uint32(j)+20))
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = G
	q = p
	k = F
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == 0 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if H&4 == 0 {
		goto f
	}
	f = q
	r = d + 16
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if J == 0 {
		goto c
	}
	if f != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	n = L + N<<4
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if s&65280 == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
i:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
c:
	d = r
	q = f
	k = k + -1
	goto d
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == h {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if o == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	V = Fn5417(m, u, o<<4)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = V
l:
	*(*int32)(unsafe.Add(a, uint32(i))) = v
j:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn3471(m, g, Y)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5095(m, c+8)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
f:
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = I
	r = d + 24
	goto g
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if Q == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	T = Fn5225(m, S, f, d)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
k:
	m.StepsLeft = b - 1
	Fn5416(m, u)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	goto l
}
func Fn6860(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var av, c, o, aw, e, H, ax, ay, i, I, p, A, q, J, K, az int32
	var aA, L, N, O, aB, aC, r, aD, f, P, aE, aF, j, Q, s, B int32
	var t, R, S, aG, aH, T, U, V, aI, aJ, u, aK, g, W, aL, aM int32
	var k, X, v, C, w, Y, Z, aN, aO, aa, aP, aQ, ab, aR, l, aS int32
	var ac, ad, aT, aU, ae, d, aV, aW, x, aX, y, aY, af, z, aZ, D int32
	var h, ag, ah, ai, aj, E, ak, al, am, F, an, ao, a0, n, ap, a1 int32
	var aq, ar, a2, a3, as, at, a4, a5, a6, a7, a8 int32
	var au, a9, ba, G, bb int64
	_, _, _, _ = aS, a2, a4, a7
	av = m.G0
	c = av - 4288
	m.G0 = c
	switch l0 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	case 5:
		goto n
	}
d:
	m.G0 = c + 4288
	m.StepsLeft = a
	return
n:
	ab = 0
	aR = m.G0
	l = aR - 16
	m.G0 = l
	*(*int64)(unsafe.Add(b, uint32(l)+8)) = 0
	au = 1000000000
	m.StepsLeft = a - 1
	aS = Fn6949(m, ab, au, l+8)
	b = m.M
	a = m.StepsLeft
	a9 = *(*int64)(unsafe.Add(b, uint32(l)+8))
	ba = base.I64_div_u_s(a9, au)
	if c+4232 == ab {
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[164]))) = ba
o:
	m.G0 = l + 16
	ac = c + 4240
	G = *(*int64)(unsafe.Add(b, uint32(c)+uint32(_consts[164])))
	if uint64(G+-67908586878892801) < 18310926899920143615 {
		goto p
	}
	ad = 0
	m.StepsLeft = a - 1
	Fn7058(m, G, ad, c+4272, c+4276, ad, c+4280)
	b = m.M
	a = m.StepsLeft
	bb = int64(*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[165]))))
	m.StepsLeft = a - 1
	aT = Fn7057(m, G+bb, ac)
	b = m.M
	a = m.StepsLeft
	if -1 < aT {
		ae = ac
		goto q
	}
p:
	aU = 0
	*(*int32)(unsafe.Add(b, _consts[30])) = 61
	ae = aU
q:
	m.StepsLeft = a - 1
	d = Fn7055(m, ae, c+4176)
	b = m.M
	a = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if d == 0 {
		goto r
	}
	if d&3 == 0 {
		h = d
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if aW != 0 {
		goto s
	}
	ap = d - d
t:
	a1 = 0
	*(*uint8)(unsafe.Add(b, uint32(d+ap+-1))) = uint8(a1)
	*(*int32)(unsafe.Add(b, uint32(c)+64)) = d
	aq = *(*int32)(unsafe.Add(b, _consts[72]))
	if aq != 0 {
		goto u
	}
	ar = 8558088
v:
	*(*int32)(unsafe.Add(b, uint32(c)+68)) = ar
	m.StepsLeft = a - 1
	a2 = Fn536(m, c+80, 4096, 8580732, c+64)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
w:
	a6 = *(*int32)(unsafe.Add(b, _consts[166]))
	m.StepsLeft = a - 1
	a7 = Fn7171(m, c+80, a6)
	b = m.M
	a = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto d
m:
	m.StepsLeft = a - 1
	u = Fn5425(m, l1)
	b = m.M
	a = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if u != 0 {
		goto x
	}
	aa = 8581403
y:
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = aa
	m.StepsLeft = a - 1
	Fn6840(m, 0, 2, 8471255, c+32)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, u)
	b = m.M
	a = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
l:
	m.StepsLeft = a - 1
	r = Fn5425(m, l1)
	b = m.M
	a = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if r != 0 {
		goto z
	}
	T = 8581403
A:
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = T
	U = *(*int32)(unsafe.Add(b, _consts[167]))
	if U != 0 {
		goto B
	}
	V = 8581403
C:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = V
	m.StepsLeft = a - 1
	Fn5351(m, 0, 8563778, c+16)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, r)
	b = m.M
	a = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
k:
	m.StepsLeft = a - 1
	o = Fn5425(m, l1)
	b = m.M
	a = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if o != 0 {
		goto D
	}
	L = 8581403
E:
	*(*int32)(unsafe.Add(b, uint32(c))) = L
	N = *(*int32)(unsafe.Add(b, _consts[167]))
	if N != 0 {
		goto F
	}
	O = 8581403
G:
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = O
	m.StepsLeft = a - 1
	Fn6840(m, 8491620, 2, 8563724, c)
	b = m.M
	a = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5416(m, o)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		goto d
	}
a:
	m.StepsLeft = a
	return
D:
	e = o
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if H == 58 {
		goto I
	}
	if H == 0 {
		goto e
	}
h:
	e = e + 1
	goto H
e:
	L = o
	goto E
I:
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	if ax != 47 {
		goto h
	}
	ay = int32(*(*uint8)(unsafe.Add(b, uint32(e)+2)))
	if ay != 47 {
		goto h
	}
	i = e + 3
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if I == 0 {
		goto e
	}
	if I != 64 {
		goto K
	}
	p = 3
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = e + p
	if 2 < uint32(p+-3) {
		goto M
	}
	if uint32(A) < uint32(i) {
		goto N
	}
M:
	q = 0
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = A + q
	K = int32(*(*uint8)(unsafe.Add(b, uint32(i+q))))
	if K == 0 {
		goto P
	}
	*(*uint8)(unsafe.Add(b, uint32(J))) = uint8(K)
	q = q + 1
	goto O
K:
	i = i + 1
	goto J
N:
	aA = 46
	*(*uint8)(unsafe.Add(b, uint32(A))) = uint8(aA)
	p = p + 1
	goto L
P:
	az = 0
	*(*uint8)(unsafe.Add(b, uint32(J))) = uint8(az)
	goto e
F:
	O = N
	goto G
z:
	f = r
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if P == 58 {
		goto R
	}
	if P == 0 {
		goto f
	}
i:
	f = f + 1
	goto Q
f:
	T = r
	goto A
R:
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(f)+1)))
	if aE != 47 {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(f)+2)))
	if aF != 47 {
		goto i
	}
	j = f + 3
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if Q == 0 {
		goto f
	}
	if Q != 64 {
		goto T
	}
	s = 3
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = f + s
	if 2 < uint32(s+-3) {
		goto V
	}
	if uint32(B) < uint32(j) {
		goto W
	}
V:
	t = 0
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = B + t
	S = int32(*(*uint8)(unsafe.Add(b, uint32(j+t))))
	if S == 0 {
		goto Y
	}
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(S)
	t = t + 1
	goto X
T:
	j = j + 1
	goto S
W:
	aH = 46
	*(*uint8)(unsafe.Add(b, uint32(B))) = uint8(aH)
	s = s + 1
	goto U
Y:
	aG = 0
	*(*uint8)(unsafe.Add(b, uint32(R))) = uint8(aG)
	goto f
B:
	V = U
	goto C
x:
	g = u
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if W == 58 {
		goto aa
	}
	if W == 0 {
		goto g
	}
j:
	g = g + 1
	goto Z
g:
	aa = u
	goto y
aa:
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(g)+1)))
	if aL != 47 {
		goto j
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(g)+2)))
	if aM != 47 {
		goto j
	}
	k = g + 3
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if X == 0 {
		goto g
	}
	if X != 64 {
		goto ac
	}
	v = 3
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	C = g + v
	if 2 < uint32(v+-3) {
		goto ae
	}
	if uint32(C) < uint32(k) {
		goto af
	}
ae:
	w = 0
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = C + w
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(k+w))))
	if Z == 0 {
		goto ah
	}
	*(*uint8)(unsafe.Add(b, uint32(Y))) = uint8(Z)
	w = w + 1
	goto ag
ac:
	k = k + 1
	goto ab
af:
	aO = 46
	*(*uint8)(unsafe.Add(b, uint32(C))) = uint8(aO)
	v = v + 1
	goto ad
ah:
	aN = 0
	*(*uint8)(unsafe.Add(b, uint32(Y))) = uint8(aN)
	goto g
r:
	as = *(*int32)(unsafe.Add(b, _consts[72]))
	if as != 0 {
		goto ai
	}
	at = 8558088
aj:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = at
	m.StepsLeft = a - 1
	a4 = Fn536(m, c+80, 4096, 8580753, c+48)
	b = m.M
	a = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto w
c:
	ap = n - d
	goto t
b:
	ag = h + -5
	ah = h + -4
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = 4
	aj = ag + ai
	E = ah + ai
	ak = *(*int32)(unsafe.Add(b, uint32(E)))
	al = -2139062144
	if (16843008-ak|ak)&al == al {
		ag = aj
		ah = E
		goto ak
	}
	am = aj
	F = E
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = 1
	ao = am + an
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if a0 != 0 {
		am = ao
		F = F + an
		goto al
	}
	n = ao
	goto c
s:
	x = d + 1
	if x&3 == 0 {
		h = x
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if aX == 0 {
		n = x
		goto c
	}
	y = d + 2
	if y&3 == 0 {
		h = y
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if aY == 0 {
		n = y
		goto c
	}
	af = 3
	z = d + af
	if z&af == 0 {
		h = z
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if aZ == 0 {
		n = z
		goto c
	}
	D = d + 4
	if D&3 != 0 {
		n = D
		goto c
	}
	h = D
	goto b
u:
	ar = aq
	goto v
ai:
	at = as
	goto aj
}
func Fn6896(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, c, i, j, d, x, y, k, z, l, n, o, A, B, p, q int32
	var C, D, r, s, e, t, u, E, f, F, G, H, v, I, g, h int32
	var J int64
	w = m.G0
	c = w - 208
	m.G0 = c
	i = -1
	j = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == 1 {
		o = j
		goto d
	}
	d = 1
	*(*int32)(unsafe.Add(a, _consts[168])) = d
	*(*int32)(unsafe.Add(a, _consts[169])) = 3797
	*(*int32)(unsafe.Add(a, _consts[170])) = 3798
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 7366768
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = c + 204
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = d
	m.StepsLeft = b - 1
	x = Fn6894(m, d, c+196)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	k = 0
	*(*uint8)(unsafe.Add(a, _consts[171])) = uint8(k)
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[172])) = uint8(z)
	*(*int32)(unsafe.Add(a, _consts[173])) = c + 16
	l = c + 16
	n = c + 12
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	o = k
d:
	if o != 0 {
		q = 2
		goto g
	}
	m.StepsLeft = b - 1
	A = Fn4828(m, l0, 0, 8461200, 1)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto h
	}
	p = 0
i:
	q = p
g:
	*(*int32)(unsafe.Add(a, _consts[173])) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = q
	m.StepsLeft = b - 1
	Fn6895(m)
	a = m.M
	b = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if G != 0 {
		v = 3
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+192))
	v = H
j:
	I = 0
	*(*int32)(unsafe.Add(a, _consts[175])) = v
	g = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, _consts[177])) = g
	h = *(*int32)(unsafe.Add(a, _consts[178]))
	if h == I {
		goto k
	}
	base.MemoryCopy(m, g+11257464, int32(19646080), h)
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + h + 8
	m.G0 = c + 208
	m.StepsLeft = b
	return 11257456
a:
	D = int32(m.ExcTag)
	J = int64(m.ExcVals[0])
	m.ExcPending = 0
	if D == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	m.StepsLeft = b
	return 0
f:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	p = 2
	goto i
l:
	r = int32(J)
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	t = c + 12
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u == 0 {
		goto b
	}
	if t == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E == t {
		goto n
	}
	f = 0
o:
	if f != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn6904(m, e, s)
	a = m.M
	b = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i = f
	j = s
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f = u
	goto o
}
func Fn7198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var E, d, j, k, l, u, g, v, F, n, G, H, I, J, o, K int32
	var L, p, w, q, e, x, h, y, z, c, N, O, A, r, f, B int32
	var s, t, i, C, P, D int32
	_, _ = L, N
	E = m.G0
	d = E - 496
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d))) = l0
	if l4 <= 1 {
		goto a
	}
	j = l4
	k = d | 4
	l = 1
	u = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = u + (0 - l1)
	v = j + -2
	F = *(*int32)(unsafe.Add(b, uint32(l5+v<<2)))
	n = g - F
	m.StepsLeft = a - 1
	G = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, n, l3)
	b = m.M
	a = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G < 0 {
		goto d
	}
	m.StepsLeft = a - 1
	I = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, l3)
	b = m.M
	a = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if -1 < I {
		e = l
		goto e
	}
d:
	m.StepsLeft = a - 1
	o = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, n, g, l3)
	b = m.M
	a = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = base.B2i32(-1 < o)
	if -1 < o {
		goto f
	}
	p = g
g:
	*(*int32)(unsafe.Add(b, uint32(k))) = p
	w = l + 1
	if -1 < o {
		goto h
	}
	q = v
i:
	if 1 < q {
		j = q
		k = k + 4
		l = w
		u = p
		goto c
	}
	e = w
e:
	if uint32(e) < 2 {
		goto a
	}
	x = d + e<<2
	*(*int32)(unsafe.Add(b, uint32(x))) = d + 240
	if l1 == 0 {
		goto a
	}
	h = l1
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	z = 256
	if uint32(h) < uint32(z) {
		goto k
	}
	c = z
l:
	N = base.B2i32(c == 0)
	if c == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(b, uint32(x)))
	base.MemoryCopy(m, O, y, c)
m:
	A = e & -2
	r = y
	f = d
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = f + 4
	s = *(*int32)(unsafe.Add(b, uint32(B)))
	if c == 0 {
		goto o
	}
	base.MemoryCopy(m, r, s, c)
o:
	*(*int32)(unsafe.Add(b, uint32(f))) = r + c
	t = f + 8
	i = *(*int32)(unsafe.Add(b, uint32(t)))
	if c == 0 {
		goto p
	}
	base.MemoryCopy(m, s, i, c)
p:
	*(*int32)(unsafe.Add(b, uint32(B))) = s + c
	C = A + -2
	if C != 0 {
		A = C
		r = i
		f = t
		goto n
	}
	if e&1 == 0 {
		goto q
	}
	if c == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(b, uint32(f+12)))
	base.MemoryCopy(m, i, P, c)
r:
	*(*int32)(unsafe.Add(b, uint32(t))) = i + c
q:
	D = h - c
	if D != 0 {
		h = D
		goto j
	}
a:
	m.G0 = d + 496
	m.StepsLeft = a
	return
b:
	m.StepsLeft = a
	return
f:
	p = n
	goto g
h:
	q = j + -1
	goto i
k:
	c = h
	goto l
}
func Fn7220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var l, R, S, T, y, n, U, V, o, W, X, z, p, Y, Z, q int32
	var aa, J, A, r, ab, ac, s, ad, ae, af, d, c, e, g, aC, B int32
	var C, K, L, ag, ah, ai, aj, N, t, u, v, h, i, j, D, E int32
	var ak, al, am, an, ao, ap, w, F, aD, aq, f, aE, G, aF, H, aG int32
	var ar, I, aH, O, k, as, at, au, av, P, aw, ax, ay, Q, az, aA int32
	var aI, x, aB int32
	if l2 != 0 {
		goto h
	}
	aq = l0
	f = l1
i:
	if f&3 == 0 {
		k = f
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aE != 0 {
		goto j
	}
	aB = f - f
k:
	m.StepsLeft = b
	return aq - l0 + aB
h:
	l = l2 + -1
	if (l1^l0)&3 == 0 {
		goto l
	}
	t = l0
	u = l1
	v = l
e:
	if v == 0 {
		w = t
		F = u
		goto f
	}
	h = t
	i = u
	j = v
c:
	D = h
	E = i
	ak = j
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(al)
	if al == 0 {
		w = D
		F = E
		goto f
	}
	am = 1
	an = D + am
	ao = E + am
	ap = ak + -1
	if ap != 0 {
		D = an
		E = ao
		ak = ap
		goto m
	}
	w = an
	F = ao
f:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aD)
	aq = w
	f = F
	goto i
l:
	R = 0
	if l1&3 == R {
		goto g
	}
	if l == 0 {
		goto g
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	if S != 0 {
		goto n
	}
	h = l0
	i = l1
	j = l
	goto c
a:
	if g == 0 {
		w = d
		F = c
		goto f
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aC == 0 {
		t = d
		u = c
		v = e
		goto e
	}
	if uint32(e) < 4 {
		t = d
		u = c
		v = e
		goto e
	}
	B = d
	C = c
	K = e
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = -2139062144
	if (16843008-L|L)&ag != ag {
		h = B
		i = C
		j = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L
	ah = 4
	ai = B + ah
	aj = C + ah
	N = K + -4
	if 3 < uint32(N) {
		B = ai
		C = aj
		K = N
		goto o
	}
	t = ai
	u = aj
	v = N
	goto e
g:
	d = l0
	c = l1
	e = l
	g = base.B2i32(l != R)
	goto a
n:
	T = 1
	y = l0 + T
	n = l2 + -2
	U = 0
	V = base.B2i32(n != U)
	o = l1 + T
	if o&3 == U {
		d = y
		c = o
		e = n
		g = V
		goto a
	}
	if n == 0 {
		d = y
		c = o
		e = n
		g = V
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(W)
	if W == 0 {
		h = y
		i = o
		j = n
		goto c
	}
	X = 2
	z = l0 + X
	p = l2 + -3
	Y = 0
	Z = base.B2i32(p != Y)
	q = l1 + X
	if q&3 == Y {
		d = z
		c = q
		e = p
		g = Z
		goto a
	}
	if p == 0 {
		d = z
		c = q
		e = p
		g = Z
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aa)
	if aa == 0 {
		h = z
		i = q
		j = p
		goto c
	}
	J = 3
	A = l0 + J
	r = l2 + -4
	ab = 0
	ac = base.B2i32(r != ab)
	s = l1 + J
	if s&J == ab {
		d = A
		c = s
		e = r
		g = ac
		goto a
	}
	if r == 0 {
		d = A
		c = s
		e = r
		g = ac
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ad)
	if ad == 0 {
		h = A
		i = s
		j = r
		goto c
	}
	ae = 4
	af = l2 + -5
	d = l0 + ae
	c = l1 + ae
	e = af
	g = base.B2i32(af != 0)
	goto a
d:
	aB = x - f
	goto k
b:
	as = k + -5
	at = k + -4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 4
	av = as + au
	P = at + au
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	ax = -2139062144
	if (16843008-aw|aw)&ax == ax {
		as = av
		at = P
		goto p
	}
	ay = av
	Q = P
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = 1
	aA = ay + az
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aI != 0 {
		ay = aA
		Q = Q + az
		goto q
	}
	x = aA
	goto d
j:
	G = f + 1
	if G&3 == 0 {
		k = G
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aF == 0 {
		x = G
		goto d
	}
	H = f + 2
	if H&3 == 0 {
		k = H
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aG == 0 {
		x = H
		goto d
	}
	ar = 3
	I = f + ar
	if I&ar == 0 {
		k = I
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aH == 0 {
		x = I
		goto d
	}
	O = f + 4
	if O&3 != 0 {
		x = O
		goto d
	}
	k = O
	goto b
}
